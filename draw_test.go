package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/part"
)

const (
	twoWays   = `{"title":"In 3D","sections":[{"title":"A fact","body":"It is so."},{"title":"Two ways","body":"Pictures are easy. Live 3D is hard."}]}`
	drawnWays = `{"figures":[{"about":2,"figure":{"shape":"levels","basis":"estimate","options":["As pictures","Live 3D"],"rows":[{"name":"Work it takes","choice":1,"value":1},{"name":"Work it takes","choice":2,"value":3}]}}]}`
)

func TestAnAnswerIsShownAsAChart(t *testing.T) {
	app, _ := atHome(t, twoWays)
	writes(t, app, "What would 3D take?")
	next(t, app, drawnWays)
	press(t, app, app.session.foot, "Show it as a chart")
	until(t, app, "the chart", func() bool { return len(app.draws) == 0 })
	tick(t, app, 1280, 820)
	for _, words := range []string{"Work it takes", "Live 3D", "much", "Claude's estimate", "Pictures are easy. Live 3D is hard."} {
		assert.True(t, shows(app.session.content, words), words)
	}
	assert.Nil(t, buttons(app.session.foot)["Show it as a chart"])
	assert.Nil(t, app.answer(app.session.current).Section(0, 0).Figure)
}

func TestAChartNotMadeSaysWhy(t *testing.T) {
	app, _ := atHome(t, twoWays)
	writes(t, app, "What would 3D take?")
	for reply, says := range map[string]string{
		`{"figures":[],"why_not":"It is a single fact."}`:                                                            "It is a single fact.",
		`{"figures":[{"about":1,"figure":{"shape":"bars","basis":"estimate","rows":[{"name":"Days","value":12}]}}]}`: "needs a source",
	} {
		next(t, app, reply)
		press(t, app, app.session.foot, "Show it as a chart")
		until(t, app, "the end", func() bool { return len(app.draws) == 0 })
		tick(t, app, 1280, 820)
		assert.True(t, shows(app.session.content, says), says)
		assert.NotNil(t, buttons(app.session.foot)["Show it as a chart"], "to try again")
	}
}

func TestTheChoicesOfACardAreCompared(t *testing.T) {
	app, _ := atHome(t, unclear)
	writes(t, app, "Make it digital")
	if current(app) == agreeing {
		press(t, app, app.session.foot, "Yes, that's it")
		tick(t, app, 1280, 820)
	}
	shown := app.session.deciding(app.answer(app.session.current))
	require.NotNil(t, shown)
	require.Len(t, part.Options(shown.Kind, shown.Version()), 2)
	next(t, app, `{"figures":[{"about":1,"figure":{"shape":"levels","basis":"estimate","rows":[{"name":"Seen at night","choice":1,"value":3},{"name":"Seen at night","choice":2,"value":1}]}}]}`)
	press(t, app, app.session.content, "Compare in a chart")
	until(t, app, "the chart", func() bool { return len(app.draws) == 0 })
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "Seen at night"))
	assert.Equal(t, part.Open, app.board.Find(shown.ID).State, "nothing is decided")
	app.steps.Undo()
	assert.Nil(t, app.board.Find(shown.ID).Figure)
}

func TestAChartOfWhatWasChangedIsDropped(t *testing.T) {
	app, _ := atHome(t, twoWays)
	writes(t, app, "What would 3D take?")
	section := app.answer(app.session.current).Section(0, 1)
	next(t, app, drawnWays)
	press(t, app, app.session.foot, "Show it as a chart")
	section.Rewrite("One way", "")
	until(t, app, "the chart", func() bool { return len(app.draws) == 0 })
	assert.Nil(t, section.Figure)
}

func TestAChartIsStopped(t *testing.T) {
	app, _ := atHome(t, twoWays)
	writes(t, app, "What would 3D take?")
	key := sectionTopic(app.session.current, []int{0, 1})
	require.True(t, app.canDraw(key))
	app.draw(key, key)
	require.Len(t, app.draws, 1)
	assert.False(t, app.canDraw(key))
	tick(t, app, 1280, 820)
	app.stopDrawing(key)
	assert.Empty(t, app.draws)
	assert.True(t, app.canDraw(key))
}

const (
	crude    = "Here it is.\\n\\n```text\\n  It moves\\n     |\\n  +--+--+\\n  |     |\\n yes    no\\n```\\n\\nNothing is built."
	drawnWay = `{"shape":"flowchart","rows":[{"name":"Did it move?","next":[{"to":2,"when":"Yes"},{"to":3,"when":"No"}]},{"name":"Walk"},{"name":"Stand still"}]}`
)

// talksOf opens the conversation about a section, and says something in it.
func talksOf(t *testing.T, app *app, said string) string {
	t.Helper()
	key := sectionTopic(app.session.current, []int{0, 0})
	if !app.talk.isOpen() {
		app.talk.open(key)
	}
	require.True(t, app.talk.start(said))
	until(t, app, "the reply", func() bool { return len(app.talks) == 0 })
	tick(t, app, 1280, 820)
	return key
}

func TestAChartInAConversation(t *testing.T) {
	app, _ := atHome(t, twoWays)
	writes(t, app, "What would 3D take?")
	folder := next(t, app, `{"answer":"Here it is.","figure":`+drawnWay+`}`)
	key := talksOf(t, app, "Make a flow chart of it")
	sent, err := os.ReadFile(filepath.Join(folder, "arguments"))
	require.NoError(t, err)
	assert.Contains(t, string(sent), "flowchart", "it can be asked for")
	about, _ := app.topic(key)
	require.NotNil(t, about.thread()[0].Figure)
	for _, words := range []string{"Did it move?", "Yes", "Stand still"} {
		assert.True(t, shows(app.talk.bubbles, words), words)
	}
	assert.Nil(t, buttons(app.talk.bubbles)["Show it as a chart"])

	next(t, app, `{"answer":"Here.","figure":{"shape":"bars","basis":"estimate","rows":[{"name":"Days","value":12}]}}`)
	talksOf(t, app, "And how long it takes")
	assert.True(t, shows(app.talk.bubbles, "can't be drawn"), "it isn't lost without a word")
	assert.NotNil(t, buttons(app.talk.bubbles)["Show it as a chart"])
}

func TestWhatWasDrawnWithCharactersBecomesAChart(t *testing.T) {
	app, _ := atHome(t, twoWays)
	writes(t, app, "What would 3D take?")
	next(t, app, `{"answer":"`+crude+`"}`)
	key := talksOf(t, app, "Make a flow chart of it")
	next(t, app, `{"answer":"Yes."}`)
	talksOf(t, app, "Is that all?")
	require.NotNil(t, app.topicOf(t, saidTopic(key, 0)).said)
	assert.True(t, shows(app.talk.bubbles, "+--+--+"))

	next(t, app, `{"figures":[{"about":1,"figure":`+drawnWay+`}]}`)
	app.draw(saidTopic(key, 0), saidTopic(key, 0))
	require.Len(t, app.draws, 1)
	assert.True(t, shows(app.talk.bubbles, "Claude is making a chart"))
	until(t, app, "the chart", func() bool { return len(app.draws) == 0 })
	tick(t, app, 1280, 820)
	about := app.topicOf(t, key)
	require.NotNil(t, about.thread()[0].Figure)
	assert.Contains(t, about.thread()[0].Reply, "+--+--+", "what was said is kept")
	assert.False(t, shows(app.talk.bubbles, "+--+--+"), "and the chart shows in its place")
	assert.True(t, shows(app.talk.bubbles, "Nothing is built."))
	_, ok := app.topic(key + "#9")
	assert.False(t, ok)
}

func (app *app) topicOf(t *testing.T, key string) topic {
	t.Helper()
	about, ok := app.topic(key)
	require.True(t, ok)
	return about
}

func TestOnlyDrawingsAreLeftOut(t *testing.T) {
	for _, kept := range []string{"```go\na := b | c\n```", "```\nmake test\ngo vet ./...\n```", "| a | b |\n|---|---|\n| 1 | 2 |", "```text\nls | wc\n```"} {
		assert.Equal(t, kept, withoutDrawings(kept))
	}
	assert.Equal(t, "Before\n\nafter", withoutDrawings("Before\n\n```\n┌──┐\n│a │\n└──┘\n```\n\nafter"))
}
