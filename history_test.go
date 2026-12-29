package main

import (
	"fmt"
	stdimage "image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent/agenttest"
	"github.com/wolfgarnet/productmanager/build"
	"github.com/wolfgarnet/productmanager/question"
)

func TestTheWholeConversationIsAbove(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why is it slow?")
	assert.Nil(t, app.session.begins, "nothing came before")
	next(t, app, `{"title":"x","sections":[{"title":"Read them once","body":"And keep them."}]}`)
	writes(t, app, "What would help?")
	content := app.session.content
	for _, each := range []string{"Why is it slow?", "It reads every file", "What would help?", "Read them once"} {
		assert.True(t, shows(content, each), each)
	}

	slow, _ := agenttest.Script(t, "sleep 30")
	app.settings = runs(slow)
	app.session.editor.SetText("And then?")
	press(t, app, app.session.foot, "Send")
	assert.Equal(t, thinking, current(app))
	assert.True(t, shows(content, "Read them once"), "also while the next is on its way")
	app.stopSession(app.answer(app.session.current))
}

func TestTheWorkIsPartOfTheConversation(t *testing.T) {
	app, _, _ := toPlan(t, works)
	answer := app.answer(app.session.current)
	assert.True(t, shows(app.session.content, "Make it digital"))
	does(t, app, "Agree and start", fine)
	until(t, app, "the check", rested(app))
	app.refresh()
	texts := app.history(answer, app.stage(answer))
	require.GreaterOrEqual(t, len(texts), 2)
	assert.Equal(t, "Make it digital", texts[0].you)
	require.Len(t, texts[1].cards, 2, "what it said it would do")
	assert.Equal(t, "A window with orange digits", app.board.Find(texts[1].cards[0]).Title)
}

func TestALongConversationOpensOnTheLast(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why is it slow?")
	answer := app.answer(app.session.current)
	var turns []question.Turn
	for index := range 60 {
		turns = append(turns, question.Turn{Asked: fmt.Sprintf("Question %d.", index), Sections: []question.Section{{Title: fmt.Sprintf("Answer %d.", index), Body: "So it is."}}})
	}
	answer.Turns = append(turns, answer.Turns...)
	app.show(onHome)
	app.session.reset()
	app.openSession(answer.ID)
	for range 6 {
		tick(t, app, 1280, 820)
	}
	page := app.session
	view, now := page.scroll.GetWidget().Rect, page.begins.GetWidget().Rect
	assert.True(t, now.In(view), "what it came to is in sight: %v in %v", now, view)
	assert.Positive(t, page.scroll.Offset(), "with the rest above")
	assert.False(t, shows(page.content, "Question 3."))
	app.refresh()
	tick(t, app, 1280, 820)
	page.scroll.ScrollBy(-toTheEnd)
	app.refresh()
	tick(t, app, 1280, 820)
	assert.Zero(t, page.scroll.Offset(), "one who reads further up stays there")
	for range 2 {
		press(t, app, page.content, "Show what was said before")
	}
	assert.True(t, shows(page.content, "Question 3."))
	assert.Nil(t, buttons(page.content)["Show what was said before"])
}

func TestWhatTheScreenShowsIsNotSaidTwice(t *testing.T) {
	you, says, problem := build.Entry{Kind: build.You, Text: "Go on"}, build.Entry{Kind: build.Says, Text: "Done"}, build.Entry{Kind: build.Problem, Text: "No connection"}
	all := func() []build.Entry { return []build.Entry{says, you, says, problem} }
	assert.Equal(t, []build.Entry{says, you, problem}, withoutShown(all(), stopped), "the problem is told still")
	assert.Equal(t, []build.Entry{says, you}, withoutShown([]build.Entry{says, you, problem}, stopped))
	assert.Equal(t, []build.Entry{says, you}, withoutShown([]build.Entry{says, you}, atWork))
	assert.Equal(t, all(), withoutShown(all(), needsYou))
}

func TestWhoSaidWhatIsPlain(t *testing.T) {
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "narrow": {X: 640, Y: 560}} {
		t.Run(name, func(t *testing.T) {
			app, _ := atHome(t, explained)
			writes(t, app, "Why?")
			writes(t, app, "And why does it take so long to start when there are many files in the folder that it has to read, one after the other?")
			for range 6 {
				tick(t, app, size.X, size.Y)
			}
			page := app.session
			content := page.content.GetWidget().Rect
			first := page.content.Children()[0].(*widget.Container).Children()[0].GetWidget().Rect
			assert.Greater(t, first.Min.X, content.Min.X+content.Dx()/2, "a few words of the user's, at the right")
			assert.LessOrEqual(t, first.Max.X, content.Max.X)
			assert.True(t, shows(page.content, "Claude"))
			walk(page.content, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
				rect := child.GetWidget().Rect
				assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
			})
		})
	}
}
