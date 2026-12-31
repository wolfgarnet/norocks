package main

import (
	stdimage "image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/material"
)

// paths are the lanes drawn on Start.
func paths(app *app) []*lanePath {
	var found []*lanePath
	walk(app.home.content, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		if path, ok := each.(*lanePath); ok {
			found = append(found, path)
		}
	})
	return found
}

func TestOnlyWhatClaudeIsAtIsLarge(t *testing.T) {
	app, first, second, _, _ := two(t)
	app.show(onHome)
	tick(t, app, 1280, 820)
	drawn := paths(app)
	require.Len(t, drawn, 2)
	assert.False(t, drawn[0].small, "one is large")
	assert.True(t, drawn[1].small)
	for _, each := range drawn {
		assert.Equal(t, atBuild, each.shown.at)
		assert.False(t, each.shown.ended)
	}
	assert.True(t, shows(app.home.content, "Claude asks to do this: "))
	large := app.home.listed[0].answer
	press(t, app, app.home.content, "Answer")
	assert.Equal(t, large.ID, app.session.current)

	press(t, app, app.session.foot, "Allow")
	app.show(onHome)
	until(t, app, "it is done", func() bool { return app.stage(large) == finished })
	for range 2 {
		tick(t, app, 1280, 820)
	}
	other := first
	if large == first {
		other = second
	}
	assert.Equal(t, other, app.home.listed[0].answer, "the one Claude is held up at")
	drawn = paths(app)
	require.Len(t, drawn, 2)
	assert.Equal(t, atBuild, drawn[0].shown.at)
	assert.Equal(t, atCheck, drawn[1].shown.at)

	app.stopSession(other)
	tick(t, app, 1280, 820)
	for _, each := range paths(app) {
		assert.True(t, each.small, "nothing is under way, so nothing fills the screen")
	}
}

func TestWhatCanBeGoneOnWithIsALine(t *testing.T) {
	app, _, _ := toPlan(t, asksAll)
	answer := app.answer(app.session.current)
	app.show(onHome)
	tick(t, app, 1280, 820)
	drawn := paths(app)
	require.Len(t, drawn, 1)
	assert.True(t, drawn[0].small)
	assert.Equal(t, atPlan, drawn[0].shown.at)
	assert.True(t, shows(app.home.content, "ready to go on"))
	assert.False(t, shows(app.home.content, "The plan is ready"), "its details are in the session")
	at, ended := app.stopOf(answer, thinking)
	assert.Equal(t, atPlan, at, "while something is asked beside it, it is where it was")
	assert.False(t, ended)
	at, _ = app.stopOf(answer, agreeing)
	assert.Equal(t, atUnderstand, at)
	at, ended = app.stopOf(answer, keptIt)
	assert.Equal(t, atKeep, at)
	assert.True(t, ended)
}

func TestAQuestionIsLargeUntilItIsAnswered(t *testing.T) {
	app, _ := atHome(t, explained)
	assert.Empty(t, paths(app))
	assert.NotNil(t, buttons(app.home.head)["Send"], "with nothing else it is further up")
	app.home.editor.SetText("Why?")
	app.home.submit()
	app.show(onHome)
	app.refresh()
	drawn := paths(app) // before the reply can be there
	require.Len(t, drawn, 1)
	assert.Equal(t, answerStops, drawn[0].shown.stops)
	assert.False(t, drawn[0].small)
	assert.NotNil(t, buttons(app.home.foot)["Send"], "under the work")
	until(t, app, "the reply", answered(app))
	tick(t, app, 1280, 820)
	assert.Empty(t, paths(app))
	assert.True(t, shows(app.home.content, "answered"))
}

func TestWhatWasDoneIsToldPlainly(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why?")
	answer := app.answer(app.session.current)
	answer.Last().Did = []material.Look{{Path: "a.go"}, {Search: `^type \w+ struct`}, {Path: "b.go"}, {Search: "x|y"}}
	assert.Equal(t, []string{"Read a.go", "Read b.go", "Searched the code"}, app.doneLast(entry{answer: answer}))
}

func TestLanesFitWhereTheyAre(t *testing.T) {
	app, _, _, _, _ := two(t)
	app.show(onHome)
	for _, width := range []int{560, 760, 1500} {
		for range 4 {
			tick(t, app, width, 900)
		}
		drawn := paths(app)
		require.Len(t, drawn, 2)
		for _, path := range drawn {
			rect := path.GetWidget().Rect
			last, _ := path.stopAt(len(path.shown.stops) - 1)
			assert.Less(t, int(last)+laneHere, rect.Max.X, "%d", width)
			if path.small {
				continue
			}
			for index, name := range path.layout.names {
				assert.True(t, name.widget.Rect.In(rect), "%d: %s", width, name.words)
				assert.Len(t, name.rows, 1, "%d: %s is on one line", width, name.words)
				across, _ := path.stopAt(index)
				assert.InDelta(t, (name.widget.Rect.Min.X+name.widget.Rect.Max.X)/2, across, 2, "its name is under it")
			}
		}
		inside := app.home.content.GetWidget().Rect
		for _, line := range app.home.content.Children() {
			assert.LessOrEqual(t, line.GetWidget().Rect.Max.X, inside.Max.X, "%d", width)
			walk(line.(*widget.Container), func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
				assert.LessOrEqual(t, each.GetWidget().Rect.Max.X, line.GetWidget().Rect.Max.X, "%d", width)
			})
		}
	}
}

func TestAnOpenSpecIsNeverFoldedAway(t *testing.T) {
	app := specified(t)
	app.show(onHome)
	tick(t, app, 1280, 820)
	assert.Empty(t, paths(app))
	assert.True(t, app.underWay(entry{state: "3 cards open", standing: isDone}))
	assert.False(t, app.underWay(entry{state: specSettled, standing: isDone}))
}
