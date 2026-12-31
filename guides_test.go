package main

import (
	stdimage "image"
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/project"
	"github.com/wolfgarnet/norocks/sample"
)

const (
	farmSpec = "# Farm\n\n- [x] Harvest\nThe tractor drives.\n- [ ] Sell\nAt the market."
	farmWay  = `{"title":"The farm","about":"It grows and sells.","left_out":"Its history.","cards":[
		{"title":"Bringing it in","group":"Field","short":"The tractor does it.","status":"done","status_line":3,"passages":[{"from":3,"to":4}]},
		{"title":"Selling it","group":"Town","short":"It is sold.","status":"not_begun","status_line":5,"passages":[{"from":5,"to":6}]}]}`
	farmTold = `{"text":"A **tractor** goes over the field.","terms":[{"name":"Tractor","means":"It pulls."}],"figure":{"shape":"flow","rows":[{"name":"Drive"},{"name":"Unload"}]}}`
)

func guided(app *app) func() bool { return func() bool { return len(app.guides.runs) == 0 } }

// atGuide has a spec in the folder told as far as its cards.
func atGuide(t *testing.T) (*app, *guide.Guide, string) {
	t.Helper()
	app, folder := atHome(t, farmWay)
	connected := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(connected, "docs"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(connected, "README.md"), []byte("# Farm"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(connected, "docs", "spec.md"), []byte(farmSpec), 0o600))
	app.useFolder(connected)
	app.guides.open()
	until(t, app, "the files", func() bool { return app.guides.loading == nil })
	assert.Equal(t, []string{"docs/spec.md", "README.md"}, app.guides.files, "a spec is first")
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.guides.body, "docs/spec.md"))
	app.guides.pick("docs/spec.md")
	assert.True(t, shows(app.guides.body, "Claude is reading docs/spec.md"))
	until(t, app, "the cards", guided(app))
	require.NotNil(t, app.guides.guide(), app.guides.failures)
	assert.Contains(t, contents(t, folder, "prompt"), "4: The tractor drives.")
	assert.NotContains(t, contents(t, folder, "arguments"), "The tractor drives.")
	return app, app.guides.guide(), connected
}

func TestASpecIsExplainedACardAtATime(t *testing.T) {
	app, made, _ := atGuide(t)
	tick(t, app, 1280, 820)
	window := app.guides
	for _, words := range []string{"It grows and sells.", "How far it is", "Not in the cards: Its history."} {
		assert.True(t, shows(window.body, words), words)
	}
	require.NotNil(t, window.list)
	assert.True(t, shows(window.list, "Town"))

	next(t, app, farmTold)
	assert.NotNil(t, buttons(window.panel)["Begin →"])
	window.goTo(1)
	assert.True(t, shows(window.body, "Done, says the spec"))
	assert.True(t, shows(window.body, "“Harvest”"))
	assert.True(t, shows(window.body, "The tractor does it"), "in short until it is told")
	until(t, app, "it is told", func() bool { return made.Cards[0].Telling() != nil })
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "goes over the field"))
	assert.True(t, shows(window.body, "Words to know"))
	assert.Nil(t, made.Cards[1].Telling(), "only what one gets to is told")

	folder := next(t, app, `{"text":"Like a comb."}`)
	press(t, app, window.body, "Simpler")
	until(t, app, "it is simpler", guided(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "Like a comb."))
	assert.Contains(t, contents(t, folder, "prompt"), "goes over the field", "the same told anew")
	assert.Nil(t, buttons(window.body)["Simpler"], "it can't be simpler")
	press(t, app, window.body, "More technical")
	assert.Empty(t, window.runs, "it was told already")
	assert.Equal(t, guide.Plain, made.Cards[0].Level)

	press(t, app, window.body, "The spec's words")
	assert.True(t, app.reader.isOpen())
	assert.Equal(t, "- [x] Harvest\nThe tractor drives.", app.reader.shown.text)
	app.reader.close()
	assert.True(t, window.isOpen(), "back to the card")
}

func TestGoingPastACardAsksForNothing(t *testing.T) {
	app, made, _ := atGuide(t)
	window := app.guides
	for range 5 {
		window.goTo(1)
		tick(t, app, 1280, 820)
		window.goTo(2)
		tick(t, app, 1280, 820)
	}
	assert.Empty(t, window.runs)
	window.goTo(9)
	assert.Equal(t, 2, made.At)
	window.close()
	for range 6 {
		tick(t, app, 1280, 820)
	}
	assert.Empty(t, window.runs, "nor while it is closed")
	window.open()
	assert.Equal(t, 2, window.guide().At, "where one was")
}

func TestACardIsShownAndAskedAbout(t *testing.T) {
	app, made, _ := atGuide(t)
	window, card := app.guides, made.Cards[0]
	card.Tell(guide.Plain, &guide.Telling{Text: "It drives."})
	window.goTo(1)
	assert.Equal(t, []string{"Step by step", "Side by side, or in numbers", "As a sketch of a screen", "As an everyday example", "In the code"}, named(window.wayItems(made, card)))
	next(t, app, `{"text":"Like mowing a lawn."}`)
	window.show(made, card, guide.Everyday)
	assert.NotContains(t, named(window.wayItems(made, card)), "As an everyday example", "it is under way")
	until(t, app, "the example", guided(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "Like mowing a lawn."))
	assert.Contains(t, named(window.wayItems(made, card)), "As an everyday example, made again")

	next(t, app, `{"code":[],"why_not":"It isn't built."}`)
	window.show(made, card, guide.InCode)
	until(t, app, "no code", guided(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "It isn't built."))

	next(t, app, `{"text":"The spec doesn't say."}`)
	window.askAbout(made, card, "In rain?")
	until(t, app, "the answer", guided(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "You asked: In rain?"))
	assert.True(t, shows(window.body, "The spec doesn't say."))
	press(t, app, window.body, "Remove it")
	assert.Empty(t, card.Pictures)
}

func TestASpecThatWasChangedIsReadAnew(t *testing.T) {
	app, made, connected := atGuide(t)
	window := app.guides
	assert.False(t, window.changed)
	made.Cards[0].Tell(guide.Plain, &guide.Telling{Text: "It drives."})
	made.Cards[1].Tell(guide.Plain, &guide.Telling{Text: "It is sold."})
	require.NoError(t, os.WriteFile(filepath.Join(connected, "docs", "spec.md"), []byte(farmSpec+" On Sundays."), 0o600))
	window.close()
	window.open()
	tick(t, app, 1280, 820)
	assert.True(t, window.changed)
	next(t, app, farmWay)
	press(t, app, window.panel, "Read it anew")
	until(t, app, "the cards", guided(app))
	now := window.guide()
	assert.NotSame(t, made, now)
	assert.Len(t, app.project.Guides, 1)
	assert.False(t, window.changed)
	assert.Equal(t, "It drives.", now.Cards[0].Telling().Text)
	assert.Nil(t, now.Cards[1].Telling(), "its words are others now")
}

func TestWhatFailsCanBeTriedAgain(t *testing.T) {
	app, made, _ := atGuide(t)
	window := app.guides
	next(t, app, `{"text":""}`)
	window.goTo(1)
	until(t, app, "it failed", func() bool { return len(window.failures) > 0 })
	for range 6 {
		tick(t, app, 1280, 820)
	}
	assert.Empty(t, window.runs, "not over and over by itself")
	next(t, app, farmTold)
	press(t, app, window.body, "Try again")
	until(t, app, "it is told", guided(app))
	assert.NotNil(t, made.Cards[0].Telling())
	assert.Empty(t, window.failures)
	window.reset()
	assert.False(t, window.isOpen())
}

func TestAGuideIsKeptInTheProject(t *testing.T) {
	app, made, _ := atGuide(t)
	made.Cards[0].Tell(guide.Simplest, &guide.Telling{Text: "Like a comb."})
	require.NoError(t, app.finish())
	data, err := os.ReadFile(filepath.Join(app.store.Path(app.project.ID), "project.json"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "Like a comb.")
	loaded, err := project.Store{Folder: app.store.Folder}.Load(app.project.ID)
	require.NoError(t, err)
	assert.Equal(t, "Like a comb.", loaded.Guides[0].Cards[0].Told[guide.Simplest].Text)
}

func TestTheGuideFitsWhereItIs(t *testing.T) {
	app := newTestApp(t)
	app.guides.open()
	window := app.guides
	made := window.guide()
	for _, figure := range []bool{made.Figure.Fits(0), made.Progress().Fits(0), sample.Guide().Cards[1].Pictures[0].Figure.Fits(0)} {
		assert.True(t, figure, "the made-up ones can be drawn")
	}
	made.Cards[0].Title = "A title that goes on for longer than there is room for in the list at the left"
	for _, width := range []int{560, 900, 1500} {
		for at := range len(made.Cards) + 1 {
			window.goTo(at)
			for range 3 {
				tick(t, app, width, 800)
			}
			panel := window.panel.GetWidget().Rect
			assert.True(t, panel.In(stdimage.Rect(0, 0, width, 800)), "%d: %v", width, panel)
			assert.Equal(t, width > 900, window.list != nil, "%d: the list is there where there is room", width)
			assert.Greater(t, window.scroll.GetWidget().Rect.Dx(), 380, "%d: room to read", width)
			if at > 0 {
				assert.NotNil(t, buttons(window.body)["The spec's words"], "%d", width)
			}
			for label, each := range buttons(window.panel) {
				assert.LessOrEqual(t, each.GetWidget().Rect.Max.X, panel.Max.X, "%d: %s", width, label)
			}
			walk(window.body, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
				assert.LessOrEqual(t, each.GetWidget().Rect.Max.X, window.scroll.GetWidget().Rect.Max.X, "%d at %d", width, at)
			})
			if window.list != nil {
				assert.LessOrEqual(t, window.list.GetWidget().Rect.Max.X, window.scroll.GetWidget().Rect.Min.X, "%d", width)
			}
		}
	}
}
