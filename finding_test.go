package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/question"
)

func TestWordsAreFoundInASession(t *testing.T) {
	app, _ := atHome(t, farmWay)
	answer := &question.Answer{ID: "one", Title: "Long", Asked: app.now()}
	for number := range 30 {
		answer.Turns = append(answer.Turns, question.Turn{Asked: fmt.Sprintf("Question %d", number), Sections: []question.Section{{Title: "So", Body: strings.Repeat("Some words of it. ", 20)}}})
	}
	answer.Turns[1].Sections[0].Body = "The **Lorry** is here"
	answer.Turns[20].Asked = strings.Repeat("A long tale\n", 60) + "of a lorry"
	app.project.Answers = []*question.Answer{answer}
	app.openSession("one")
	for range 5 {
		tick(t, app, 1280, 820)
	}
	page := app.session
	require.False(t, shows(page.content, "Question 1\n"))
	app.home.editor.Focus(false)
	page.find()
	for range 3 {
		tick(t, app, 1280, 820)
	}
	assert.True(t, page.finds.field.IsFocused())
	look := func(text string) {
		page.finds.field.SetText(text)
		for range 3 {
			tick(t, app, 1280, 820)
		}
	}
	look("LORRY")
	assert.Equal(t, "1 of 2", page.finds.count.Label, "further up, and in what is cut otherwise")
	assert.Equal(t, "Lorry", app.selection.text())
	inSight := func() {
		t.Helper()
		found := page.finds.spots()[page.finds.at]
		assert.True(t, found.prose.pointOf(found.place[0]).In(page.scroll.GetWidget().Rect))
	}
	inSight()
	page.finds.step(1)
	for range 3 {
		tick(t, app, 1280, 820)
	}
	assert.Equal(t, "2 of 2", page.finds.count.Label)
	assert.Equal(t, "lorry", app.selection.text())
	inSight()
	page.finds.step(1)
	assert.Equal(t, 0, page.finds.at, "round at the end")
	look("nowhere")
	assert.Equal(t, "Not found", page.finds.count.Label)
	assert.Empty(t, app.selection.text())
	app.refresh()
	tick(t, app, 1280, 820)
	assert.Equal(t, "Not found", page.finds.count.Label, "also when the page is made anew")
	assert.True(t, app.escape())
	assert.False(t, page.finds.isOpen())
	assert.Equal(t, onSession, app.page, "only the field is closed")
	page.find()
	app.show(onHome)
	assert.False(t, page.finds.isOpen(), "it is gone with the page")
}

func TestWordsAreFoundInWhatIsReadOverTheWindow(t *testing.T) {
	app, _ := atHome(t, farmWay)
	app.reader.open(read{title: "A prompt", text: strings.Repeat("line\n", 200) + "the lorry"})
	tick(t, app, 1280, 820)
	app.inDialog(app.reader.finds.open)
	app.reader.finds.field.SetText("lorry")
	for range 3 {
		tick(t, app, 1280, 820)
		app.reader.finds.poll()
		app.reader.ui.Update()
	}
	assert.Equal(t, "1 of 1", app.reader.finds.count.Label)
	assert.Equal(t, "lorry", app.selection.text())
	app.reader.close()
	assert.False(t, app.reader.finds.isOpen())
}

func TestTheCardsOfASpecAreNarrowed(t *testing.T) {
	app, made, _ := atGuide(t)
	window := app.guides
	tick(t, app, 1280, 820)
	require.NotNil(t, window.sift)
	write := func(text string) {
		window.sift.SetText(text)
		window.pollSift()
		tick(t, app, 1280, 820)
	}
	write("MARKET")
	assert.True(t, shows(window.list, "Selling it"), "by what the spec says on it")
	assert.False(t, shows(window.list, "The whole"))
	shown := 0
	for _, each := range made.Cards {
		if sifts([]string{"market"}, each) {
			shown++
		} else {
			assert.False(t, shows(window.list, each.Title), each.Title)
		}
	}
	assert.Less(t, shown, len(made.Cards))
	window.goToFirst()
	assert.True(t, sifts([]string{"market"}, made.Card()))
	tick(t, app, 1280, 820)
	assert.False(t, shows(window.list, "The whole"), "it stays narrowed")
	write("nowhere")
	assert.True(t, shows(window.list, "No card has all of these words."))
	assert.True(t, window.stopSifting())
	window.pollSift()
	assert.True(t, shows(window.list, "The whole"))
	assert.False(t, window.stopSifting(), "and then it closes the page")
	write("market")
	other := *made
	other.Path = "docs/other.md"
	app.project.Guides = append(app.project.Guides, &other)
	window.openAt(&other, 0)
	assert.Empty(t, window.sift.GetText(), "another spec begins with all of them")
}
