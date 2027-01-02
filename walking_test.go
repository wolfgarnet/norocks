package main

import (
	stdimage "image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/question"
)

const walks = `{"title":"x","reply":"It holds until the milk.","idea":"A list a household shares.","walk":{"title":"Maria shops","stops":"Both see the milk is missing","steps":[
	{"says":"Apples are on top.","rests":"agreed","by":"It sorts itself by aisle"},
	{"says":"She writes milk.","rests":"written","by":"a shopping list"},
	{"says":"Jonas sees it.","rests":"assumed","by":"A tick is seen at once"},
	{"says":"He flies home.","rests":"agreed","by":"People can fly"},
	{"says":"So it is ticked.","rests":"follows","by":""}],
	"figure":{"shape":"flow","rows":[{"name":"Maria ticks"},{"name":"Jonas sees"}]}},
	"ways":[{"kind":"weak_spot","title":"Two in the shop","body":""}]}`

func TestAnIdeaIsWalkedThrough(t *testing.T) {
	app, answer, _ := ideaOn(t)
	app.stand(answer, []int{0, 0}, question.Agreed)
	folder := next(t, app, walks)
	pickItem(t, app.thinkItems(answer, func(string, question.Mode) {}), walkThrough+"…")
	require.True(t, app.forms.Submit(), "no example need be named")
	until(t, app, "the walk", answered(app))
	tick(t, app, 1280, 820)
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, "one example, told from its beginning")
	assert.NotContains(t, sent, `"walked_before": {`)
	content := app.session.content
	for _, words := range []string{"Claude, walking through it", "Maria shops", "Agreed: It sorts itself by aisle", "You wrote: a shopping list", "Claude filled in: A tick is seen at once",
		"The idea doesn't say so. Claude filled in: People can fly", "It stops here: Both see the milk is missing", "Maria ticks", "and not tried"} {
		assert.True(t, shows(content, words), words)
	}
	require.Len(t, answer.Last().Sections, 2)
	asks := answer.Last().Sections[0]
	assert.Equal(t, question.Asks, asks.Way.Kind, "what it stopped at is a question, also when Claude gave none")
	assert.Equal(t, "Both see the milk is missing", asks.Title)

	press(t, app, content, "Agree to this")
	assert.Len(t, answer.SoFar().Agreed, 2)
	app.stand(answer, []int{0, 0}, question.RuledOut)
	tick(t, app, 1280, 820)
	assert.True(t, shows(content, "Not agreed on: It sorts itself by aisle"), "it follows what the user makes of it")
	app.answerWay(answer, []int{1, 0}, "The first who ticks it")

	folder = next(t, app, justTalks)
	press(t, app, app.session.foot, "Walk on")
	until(t, app, "the walk", answered(app))
	tick(t, app, 1280, 820)
	sent = contents(t, folder, "prompt")
	assert.Contains(t, sent, `"stopped_at": "Both see the milk is missing"`)
	assert.Contains(t, sent, "The first who ticks it")
	assert.Nil(t, answer.Last().Walk, "words alone are a reply")
	assert.True(t, shows(content, "It stops here: Both see the milk is missing"), "the walk is above")
	assert.Contains(t, app.saidIn(answer), "Apples are on top.")
}

func TestAWalkFitsItsScreen(t *testing.T) {
	app, answer, _ := ideaOn(t)
	next(t, app, walks)
	app.walk(answer, "Maria on a Friday evening in a shop that is about to close, with a long list and little time")
	until(t, app, "the walk", answered(app))
	for _, width := range []int{1500, 1000, 640} {
		app.refresh()
		for range 3 {
			tick(t, app, width, 820)
		}
		bounds := app.session.content.GetWidget().Rect
		walk(app.session.content, func(each widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
			rect := each.GetWidget().Rect
			assert.LessOrEqual(t, rect.Max.X, bounds.Max.X, "%T at %d", each, width)
			assert.LessOrEqual(t, rect.Max.Y, within.Max.Y, "%T at %d is under what follows", each, width)
		})
	}
}

func TestADesignIsWalkedThrough(t *testing.T) {
	app, answer, _ := atDesign(t)
	folder := next(t, app, walks)
	press(t, app, app.session.beside.content, walkThrough+"…")
	require.True(t, app.forms.Submit())
	until(t, app, "the walk", answered(app))
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, `"kind_of_thing": "Board game"`)
	assert.Contains(t, sent, "one example, told from its beginning")
	assert.NotNil(t, answer.Last().Walk)
}
