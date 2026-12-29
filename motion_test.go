package main

import (
	stdimage "image"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/build"
	"github.com/wolfgarnet/productmanager/config"
)

// coming are what is on its way in, one in another counted too.
func coming(under *widget.Container) []*widgets.Entering {
	var found []*widgets.Entering
	walk(under, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		if entering, ok := each.(*widgets.Entering); ok {
			found = append(found, entering)
		}
	})
	return found
}

func inside(entering *widgets.Entering) *widget.Container {
	return entering.Children()[0].(*widget.Container)
}

func TestNewsAreToldFromWhatWasThere(t *testing.T) {
	var news news
	news.begin("one")
	assert.Zero(t, news.came("a"), "there when it opened")
	news.begin("one")
	assert.Zero(t, news.came("a"))
	came := news.came("b")
	assert.NotZero(t, came)
	assert.NotZero(t, news.came("a"), "said again")
	news.saw("c")
	assert.Zero(t, news.came("c"), "shown elsewhere before")
	news.begin("one")
	assert.Equal(t, came, news.came("b"), "it goes on where it was")
	news.begin("one")
	for index := range newsAtOnce + 3 {
		assert.Equal(t, index >= newsAtOnce, news.came(strings.Repeat("d", index+1)).IsZero())
	}
	news.begin("two")
	assert.Zero(t, news.came("e"), "another begins with all of it there")
}

func TestOnlyWhatIsNewComesIn(t *testing.T) {
	app, _, _ := toPlan(t, starts+"sleep 30\n")
	app.still = false
	time.Sleep(enterFor) // the plan has just come in
	app.refresh()
	assert.Empty(t, coming(app.session.content), "nothing is new")
	buttons(app.session.foot)["Agree and start"].Click()
	event.ExecuteDeferred()
	wide(t, app)
	require.Equal(t, atWork, current(app))
	time.Sleep(enterFor)
	made := app.build(app.answer(app.session.current).Job())
	say := func(text string) {
		made.Add(build.Entry{Kind: build.Says, Text: text, When: time.Now()})
		app.refresh()
	}
	say("I begin.")
	require.Len(t, coming(app.session.content), 1)
	time.Sleep(enterFor)
	say("Now the digits.")
	in := coming(app.session.content)
	require.Len(t, in, 1)
	assert.True(t, shows(inside(in[0]), "Now the digits."))
	assert.False(t, shows(inside(in[0]), "I begin."), "that is there")
	app.refresh()
	assert.Len(t, coming(app.session.content), 1, "made again, it goes on")
	height := app.session.content.GetWidget().Rect.Dy()
	tick(t, app, 1280, 820)
	height = app.session.content.GetWidget().Rect.Dy()
	time.Sleep(enterFor)
	app.refresh()
	assert.Empty(t, coming(app.session.content))
	tick(t, app, 1280, 820)
	assert.Equal(t, height, app.session.content.GetWidget().Rect.Dy(), "its room is its own from the start")

	app.show(onHome)
	say("While away.")
	app.openSession(app.session.current)
	assert.Empty(t, coming(app.session.content), "it is there when one comes back")
	app.still = true
	say("Still.")
	assert.Empty(t, coming(app.session.content))
}

func TestWhatWasSettledLightsUp(t *testing.T) {
	app, _ := atHome(t, unclear)
	writes(t, app, "Make it digital")
	app.still = false
	job := app.answer(app.session.current).Job()
	colour, second := app.board.Undecided(job)[0], app.board.Undecided(job)[1]
	app.refresh()
	press(t, app, app.session.content, "Red")
	require.NotNil(t, app.session.cards[colour.ID])
	assert.False(t, app.session.plainAt.IsZero(), "for a moment")
	assert.True(t, shows(app.session.content, second.Title), "what comes next doesn't wait for it")
	time.Sleep(settledFor)
	tick(t, app, 1280, 820)
	assert.True(t, app.session.plainAt.IsZero())

	app.still = true
	press(t, app, app.session.content, "Yes, do that")
	assert.True(t, app.session.plainAt.IsZero())
}

func TestWhatComesInCanBePressedAtOnce(t *testing.T) {
	app, _ := atHome(t, unclear)
	writes(t, app, "Make it digital")
	app.still = false
	app.refresh()
	press(t, app, app.session.content, "Red")
	app.refresh()
	button := buttons(app.session.content)["Yes, do that"]
	require.NotNil(t, button)
	button.Click()
	event.ExecuteDeferred()
	assert.Empty(t, app.board.Undecided(app.answer(app.session.current).Job()))
}

func TestTheDotsBeat(t *testing.T) {
	app := newTestApp(t)
	dots := app.dots(app.palette.Agent)
	at := time.UnixMilli(0)
	assert.Equal(t, 1.0, dots.strength(1, at), "still")
	app.still = false
	assert.InDelta(t, 1, dots.strength(0, at), 0.001)
	assert.Less(t, dots.strength(1, at), 1.0, "one after the other")
	assert.InDelta(t, 0.3, dots.strength(0, at.Add(beatFor/2)), 0.001, "never gone")
}

func TestMovementsAreTurnedOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sizes.json")
	app := started(t, options{sizesPath: path})
	app.still = false
	app.show(onSettings)
	press(t, app, app.setup.cards, "Off")
	assert.True(t, app.still)
	kept, err := config.LoadSizes(path)
	require.NoError(t, err)
	assert.True(t, kept.Still)
	press(t, app, app.setup.cards, "On")
	assert.False(t, app.still)
}

func TestAReplyComesInInAConversation(t *testing.T) {
	app := begun(t)
	app.still = false
	app.talk.open(partTopic("part-1"))
	assert.Empty(t, coming(app.talk.bubbles))
	fake := next(t, app, `{"answer":"Two are enough."}`)
	require.NotEmpty(t, fake)
	app.talk.start("Why two?")
	assert.Len(t, coming(app.talk.bubbles), 1, "what the user said")
	until(t, app, "the reply", func() bool { return len(app.talks) == 0 })
	assert.True(t, shows(app.talk.bubbles, "Two are enough."))
}
