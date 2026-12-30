package main

import (
	stdimage "image"
	"strings"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/build"
	"github.com/wolfgarnet/productmanager/material"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

// atItsWork is a session with work under way, and what adds to its log.
func atItsWork(t *testing.T) (*app, *question.Answer, func(kind build.Kind, text string, within bool)) {
	t.Helper()
	app, _, _ := toPlan(t, starts+"sleep 30\n")
	buttons(app.session.foot)["Agree and start"].Click()
	event.ExecuteDeferred()
	wide(t, app)
	require.Equal(t, atWork, current(app))
	answer := app.answer(app.session.current)
	made := app.build(answer.Job())
	made.Log = nil
	at := made.Started
	return app, answer, func(kind build.Kind, text string, within bool) {
		at = at.Add(time.Second)
		made.Add(build.Entry{Kind: kind, Text: text, When: at, Within: within, Detail: "all of " + text, Result: "it went"})
	}
}

func TestWhatIsDoneIsToldByWhatTheUserAsked(t *testing.T) {
	app, answer, add := atItsWork(t)
	made := app.build(answer.Job())
	add(build.Did, "Run: cd "+made.Folder+" && ls", false)
	add(build.You, "Allowed: Run: go test", false) // as kept before
	add(build.Did, "Run: go test", false)
	app.board.AddTo(answer.Job(), part.Part{Kind: part.Question, Title: "Twelve or 24?", State: part.Answered, Outcome: "24", Source: askedInWork})
	add(build.You, "Twelve or 24?\n24", false)
	add(build.Did, "Write clock.go", false)
	add(build.You, "Something else entirely", true)
	add(build.Says, "The clock is there.", false)
	add(build.You, "Make it larger", false)
	add(build.Did, "Edit clock.go", false)
	add(build.Says, "It is larger.", false)

	stints := app.stints(answer)
	require.Len(t, stints, 2, "what was allowed or answered meanwhile is within one")
	require.Len(t, stints[0].deeds, 3)
	assert.Equal(t, "Run: ls", stints[0].deeds[0].text, "without its folder")
	assert.Len(t, stints[1].deeds, 1)
	assert.Equal(t, "You: Make it larger", app.lastStint(answer).asked)

	app.refresh()
	wide(t, app)
	assert.NotNil(t, buttons(app.session.content)["3 actions"], "on the last said in the first")
	assert.Nil(t, buttons(app.session.content)["1 action"], "that is still going on")
	press(t, app, app.session.foot, "1 action")
	assert.True(t, app.reader.isOpen())
	app.reader.close()

	press(t, app, app.session.content, "3 actions")
	list := app.reader.shown
	require.Len(t, list.lines, 3)
	assert.Contains(t, list.lead, "3 actions")
	press(t, app, app.reader.body, "Run: go test")
	assert.Contains(t, app.reader.shown.text, "all of Run: go test")
	assert.Contains(t, app.reader.shown.text, "it went")
	press(t, app, app.reader.panel, "← Back")
	assert.Equal(t, "What Claude did", app.reader.shown.title)
	press(t, app, app.reader.panel, "Close")
	assert.False(t, app.reader.isOpen())
}

func TestSkillsAreAmongWhatWasDone(t *testing.T) {
	app, answer, _ := atItsWork(t)
	working := app.at(answer.Job())
	require.NotNil(t, working)
	for _, id := range []string{"s1", "s2", "s3"} {
		skill := map[string]string{"s1": "house-style", "s2": "house-style", "s3": "broken"}[id]
		app.takeStep(working, agent.Step{Did: &agent.Action{ID: id, Short: "Use the skill " + skill, Detail: skill, Skill: skill}})
		app.takeStep(working, agent.Step{Ended: &agent.Outcome{ID: id, Failed: id == "s3"}})
	}
	done := app.lastStint(answer)
	assert.Len(t, done.deeds, 3)
	app.showDeeds(done)
	assert.Contains(t, app.reader.shown.lead, "3 actions, 1 of them failed. Skills used: house-style")
	assert.NotContains(t, app.reader.shown.lead, "broken")
	assert.Contains(t, app.reader.shown.text, "Use the skill house-style")
}

func TestARightPressLeadsToWhatWasDone(t *testing.T) {
	app, _, add := atItsWork(t)
	add(build.Did, "Run: go test", false)
	add(build.Says, "It works.", false)
	app.refresh()
	wide(t, app)
	opened := 0
	walk(app.session.content, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		holder, ok := each.(*widget.Container)
		if !ok || !shows(holder, "It works.") {
			return
		}
		holder.GetWidget().MouseButtonPressedEvent.Fire(&widget.WidgetMouseButtonPressedEventArgs{Widget: holder.GetWidget(), Button: ebiten.MouseButtonRight, OffsetX: 5, OffsetY: 5})
		event.ExecuteDeferred()
		if app.popup.IsOpen() {
			opened++
			app.popup.Close()
		}
	})
	assert.Equal(t, 1, opened)
	assert.Equal(t, "What Claude did · 1 action", app.deedItems(app.lastStint(app.answer(app.session.current)))[0].Name)
}

func TestWhatWasReadForAnAnswer(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why is it slow?")
	answer := app.answer(app.session.current)
	assert.False(t, app.lastStint(answer).some())
	answer.Turns[0].Did = []material.Look{{Path: "clock.go"}, {Search: "time.Now"}}
	app.refresh()
	press(t, app, app.session.content, "2 actions")
	assert.Equal(t, "Read clock.go\nSearched for time.Now\n", app.reader.shown.text)
}

func TestALongListFits(t *testing.T) {
	app, answer, add := atItsWork(t)
	for range deedsShown + 20 {
		add(build.Did, "Run: "+strings.Repeat("a long command ", 30), false)
	}
	app.showDeeds(app.lastStint(answer))
	assert.Len(t, app.reader.shown.lines, deedsShown)
	assert.Contains(t, app.reader.shown.lead, "The last 300 are shown")
	for range 2 {
		tick(t, app, 640, 560)
	}
	panel := app.reader.panel.GetWidget().Rect
	require.NotEmpty(t, buttons(app.reader.body))
	walk(app.reader.body, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		rect := child.GetWidget().Rect
		assert.True(t, rect.Min.X >= panel.Min.X && rect.Max.X <= panel.Max.X, "%T %v in %v", child, rect, panel)
	})
	for _, button := range buttons(app.reader.panel) {
		rect := button.GetWidget().Rect
		assert.True(t, rect.Min.X >= panel.Min.X && rect.Max.X <= panel.Max.X, "%v in %v", rect, panel)
	}
	for range 2 {
		tick(t, app, 640, 560)
	}
	foot := app.session.foot.GetWidget().Rect
	for label, button := range buttons(app.session.foot) {
		assert.True(t, button.GetWidget().Rect.In(foot), label)
	}
}
