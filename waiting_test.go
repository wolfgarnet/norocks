package main

import (
	stdimage "image"
	"strings"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/build"
)

// TestNothingJumpsWhileTheAgentWorks follows where things are as it says
// something short, then long, then short again.
func TestNothingJumpsWhileTheAgentWorks(t *testing.T) {
	app, _, _ := toPlan(t, starts+"sleep 30\n")
	buttons(app.session.foot)["Agree and start"].Click()
	event.ExecuteDeferred()
	wide(t, app)
	page := app.session
	require.Equal(t, atWork, current(app))
	made := app.build(app.answer(page.current).Job())
	say := func(text string) {
		made.Add(build.Entry{Kind: build.Says, Text: text, When: time.Now()})
		app.refresh()
	}
	// first is how far into what is read the first thing said is.
	first := func() int {
		var at int
		walk(page.content, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
			if text, ok := child.(*widget.Text); ok && text.Label == "Make it digital" {
				at = text.GetWidget().Rect.Min.Y - page.content.GetWidget().Rect.Min.Y
			}
		})
		return at
	}
	line, begins := page.progress.GetWidget().Rect, first()
	height := 0
	for _, text := range []string{"Short.", strings.Repeat("It says a lot about what it does. ", 80), "Short again.", strings.Repeat("And more. ", 300), "Done with that."} {
		say(text)
		tick(t, app, 1280, 820)
		assert.Equal(t, line.Min, page.progress.GetWidget().Rect.Min, "the line on how it goes stays")
		assert.Equal(t, begins, first(), "what was said stays where it is among the rest")
		assert.Greater(t, page.content.GetWidget().Rect.Dy(), height, "more is only added")
		height = page.content.GetWidget().Rect.Dy()
		assert.True(t, page.atEnd(), "the newest is in sight")
	}

	app.at(made.Iteration).doing = "Running " + strings.Repeat("a long command ", 20)
	tick(t, app, 1280, 820)
	assert.Equal(t, line.Min, page.progress.GetWidget().Rect.Min)
	assert.Equal(t, line.Dy(), page.progress.GetWidget().Rect.Dy(), "one line")
	assert.Contains(t, page.progress.Label, " s")
	assert.True(t, page.progress.GetWidget().Rect.In(page.foot.GetWidget().Rect))

	page.scroll.ScrollBy(-400)
	offset := page.scroll.Offset()
	say(strings.Repeat("While you read. ", 100))
	tick(t, app, 1280, 820)
	assert.InDelta(t, offset, page.scroll.Offset(), 1, "what one reads stays")
	page.scroll.ScrollBy(toTheEnd)
	say("The last.")
	tick(t, app, 1280, 820)
	assert.True(t, page.atEnd(), "at the end again, it follows again")
}

// TestWorkStoppedByClosingIsWhereTheSessionOpens has an answer given after the
// plan, then the work begun, and the app closed.
func TestWorkStoppedByClosingIsWhereTheSessionOpens(t *testing.T) {
	app, _, _ := toPlan(t, starts+"sleep 30\n")
	answer, builder := app.answer(app.session.current), app.settings
	next(t, app, explained)
	app.session.onWork = false // as when it is written in the box
	app.followUp(answer, "Why?")
	until(t, app, "the answer", answered(app))
	wide(t, app)
	require.Equal(t, answeredIt, current(app))
	app.settings = builder
	press(t, app, app.session.foot, "Go on with Digital clock")
	buttons(app.session.foot)["Agree and start"].Click()
	event.ExecuteDeferred()
	wide(t, app)
	require.Equal(t, atWork, current(app))
	require.NoError(t, app.close())

	loaded, err := app.store.Load(app.project.ID)
	require.NoError(t, err)
	app.use(loaded, nil)
	answer = app.answer(answer.ID)
	state, stands := app.standing(answer)
	assert.Equal(t, "stopped", state)
	assert.Equal(t, wantsYou, stands)
	app.openSession(answer.ID)
	wide(t, app)
	assert.Equal(t, stopped, current(app))
	assert.NotNil(t, buttons(app.session.foot)["Go on"])

	next(t, app, explained)
	app.followUp(answer, "And why else?")
	until(t, app, "the answer", answered(app))
	app.session.onWork = false
	app.show(onHome)
	app.openSession(answer.ID)
	assert.Equal(t, answeredIt, current(app), "asked since, so that is what one comes back to")
}
