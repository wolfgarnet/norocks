package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	stdimage "image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/material"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

// written is a file for the agent to go by.
func written(t *testing.T, name string, text string) material.Material {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	return material.OfFile(path)
}

func sentPrompt(t *testing.T, folder string) string {
	t.Helper()
	sent, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	return string(sent)
}

func TestChoosingWhatGoesAlong(t *testing.T) {
	app, folder := browsing(t, cause)
	app.describe.editor.SetText("Counts the harvest")
	app.project.NoPicking = true // only what the user chooses
	app.project.Materials = []material.Material{written(t, "rules.md", "Kilos only"), written(t, "brief.md", "The brief")}
	goTo(t, app, "farm/", "harvest.go", "func Total:4")
	press(t, app, app.browser.header, "What can go wrong?…")
	for _, label := range []string{"√ The description", "√ rules.md", "√ brief.md"} {
		assert.NotNil(t, buttons(app.box.beside)[label], label)
	}
	app.box.editor.SetText("Think of rain")
	press(t, app, app.box.beside, "√ brief.md")
	press(t, app, app.box.beside, "√ The description")
	assert.Equal(t, "Think of rain", app.box.editor.GetText(), "what is written stays")
	app.box.add(written(t, "secrets.pem", "x"))
	assert.Contains(t, app.box.problem, "secrets")
	app.box.add(written(t, "weather.md", "It rains\nin May"))
	assert.Empty(t, app.box.problem)

	press(t, app, app.box.beside, "See the whole prompt")
	require.True(t, app.reader.isOpen())
	assert.Contains(t, app.reader.shown.text, "It rains\nin May", "its lines as lines")
	assert.Contains(t, app.reader.shown.text, "Think of rain")
	assert.NotContains(t, app.reader.shown.text, "The brief")
	press(t, app, app.reader.panel, "Close")
	require.True(t, app.box.isOpen(), "back at the question")

	press(t, app, app.box.panel, "Ask")
	until(t, app, "the answer", answered(app))
	sent := sentPrompt(t, folder)
	for _, goes := range []string{"Kilos only", `It rains\nin May`, "Think of rain", "total += each"} {
		assert.Contains(t, sent, goes)
	}
	assert.NotContains(t, sent, "The brief")
	assert.NotContains(t, sent, "Counts the harvest")
	arguments, err := os.ReadFile(filepath.Join(folder, "arguments"))
	require.NoError(t, err)
	assert.NotContains(t, string(arguments), "Kilos only", "others can read the arguments")

	// The same goes with what is asked after it.
	answer := app.project.Answers[0]
	assert.Contains(t, app.wentAlong(answer), "rules.md, weather.md")
	app.followUp(answer, "Is it tested?")
	until(t, app, "the follow-up", answered(app))
	assert.Contains(t, sentPrompt(t, folder), "It rains")
	app.followWith(answer)
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(app.box.beside)["brief.md"], "left out, and there to take along")
	app.box.close()

	require.NoError(t, app.close())
	again := opened(t, options{store: app.store})
	assert.Len(t, again.project.Materials, 2)
	assert.Len(t, again.project.Answers[0].Goes.Materials, 2)
}

func TestEarlierAnswersAndCodeGoAlong(t *testing.T) {
	app, folder := browsing(t, cause)
	goTo(t, app, "farm/", "harvest.go", "func Total:4")
	app.project.Answers = []*question.Answer{{ID: "answer-1", Title: "Why", Turns: []question.Turn{{Asked: "rain", Sections: []question.Section{{Title: "Clouds", Body: "Grey"}}}}}}
	app.askQuestion(app.questions.Find("explain-error"))
	app.box.editor.SetText("panic")
	items := app.addItems(app.box.add, func(problem string) { app.box.problem = problem })
	require.Len(t, items, 4)
	assert.Contains(t, items[1].Name, "func Total")
	items[1].Run()
	items[2].Run()
	assert.Contains(t, app.box.problem, "clipboard")
	require.NoError(t, app.kit.Clipboard.Write("line one\nline two"))
	items[2].Run()
	items[3].Items[0].Run()
	app.box.submit()
	until(t, app, "the answer", answered(app))
	sent := sentPrompt(t, folder)
	for _, goes := range []string{"total += each", "line two", "Grey"} {
		assert.Contains(t, sent, goes)
	}
}

func TestDocumentsOfTheProjectGoWithARound(t *testing.T) {
	app := begun(t)
	rules := written(t, "rules.md", "Kilos only")
	app.project.Materials = []material.Material{rules}
	folder := next(t, app, `{"title":"Clocks","parts":[]}`)
	click(t, app, "part-2", "Accept")
	sends(app)
	until(t, app, "the round", app.settling)
	assert.Contains(t, sentPrompt(t, folder), "Kilos only")

	require.NoError(t, os.Remove(rules.Path))
	click(t, app, "part-3", "Accept")
	sends(app)
	tick(t, app, 1280, 820)
	assert.Nil(t, app.asking)
	assert.Contains(t, strings.ToLower(app.failure), "rules.md", "not sent without it unsaid")
	assert.Equal(t, 1, app.changes(""), "still to send")
	app.show(onDescribe)
	press(t, app, app.describe.container, "√ rules.md")
	assert.Empty(t, app.project.Materials)
}

func TestAcceptingWhatIsPresentedAndARecap(t *testing.T) {
	app := specified(t)
	var ids []string
	for _, each := range app.board.Parts {
		if each.Acceptable() {
			ids = append(ids, each.ID)
		}
	}
	require.NotEmpty(t, ids)
	open := app.board.Waiting(part.Question)
	require.NotZero(t, open)
	press(t, app, app.specify.footer, fmt.Sprintf("Accept what is presented · %d…", len(ids)))
	require.NotNil(t, app.window.Asking())
	assert.Contains(t, app.window.Asking().Text, cut(app.board.Find(ids[0]).Title, 80))
	assert.Equal(t, part.Open, app.board.Find(ids[0]).State, "only once the user says so")
	app.window.Answer(true)
	tick(t, app, 1280, 820)
	for _, id := range ids {
		assert.Equal(t, part.Accepted, app.board.Find(id).State)
	}
	assert.Equal(t, open, app.board.Waiting(part.Question), "it answers no question")
	app.recap()
	require.True(t, app.reader.isOpen())
	assert.Contains(t, app.reader.shown.text, "Needed from you")
	app.steps.Undo()
	assert.Equal(t, part.Open, app.board.Find(ids[0]).State)
}

func TestTheBoxHoldsWhatIsInIt(t *testing.T) {
	for name, size := range map[string][2]int{"usual": {1280, 820}, "narrow": {820, 600}} {
		t.Run(name, func(t *testing.T) {
			app, _ := browsing(t, cause)
			app.describe.editor.SetText("Counts")
			for range 5 {
				app.project.Materials = append(app.project.Materials, written(t, strings.Repeat("long", 20)+".md", "x"))
			}
			tick(t, app, size[0], size[1])
			app.askQuestion(app.questions.Find("explain-error"))
			app.box.editor.SetText(strings.Repeat("goroutine 1 [running]\n", 30))
			check := func(under *widget.Container) {
				for range 4 {
					tick(t, app, size[0], size[1])
				}
				walk(under, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
					rect := child.GetWidget().Rect
					assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
				})
			}
			check(app.box.panel)
			check(app.box.beside)
			assert.True(t, app.box.panel.GetWidget().Rect.In(stdimage.Rect(0, 0, size[0], size[1])))
			assert.True(t, buttons(app.box.panel)["Ask"].GetWidget().Rect.In(app.box.panel.GetWidget().Rect))
			assert.Greater(t, app.box.editor.GetWidget().Rect.Dy(), 80, "room to write")
			app.box.preview()
			for range 4 {
				tick(t, app, size[0], size[1])
			}
			assert.True(t, app.reader.panel.GetWidget().Rect.In(stdimage.Rect(0, 0, size[0], size[1])))
		})
	}
}
