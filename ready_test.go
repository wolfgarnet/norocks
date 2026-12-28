package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	stdimage "image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

// pickedNames are the materials the box has on because the app picked them.
func pickedNames(app *app) []string {
	var names []string
	for _, each := range app.box.offers {
		if each.picked && each.on {
			names = append(names, each.material.Name)
		}
	}
	return names
}

func TestDocumentsArePickedForAQuestion(t *testing.T) {
	app, sentTo := browsing(t, cause)
	folder := app.project.Folder
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "docs"), 0o700))
	for name, text := range map[string]string{
		"docs/weather.md": "# Weather\n\nRain and frost stop the tractor.",
		"docs/prices.md":  "# Prices\n\nWheat is sold by the tonne.",
		"docs/barn.md":    "# Barn\n\nWhere the hay is.",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(folder, name), []byte(text), 0o600))
	}
	app.project.Answers = []*question.Answer{{ID: "answer-1", Title: "Frost", Turns: []question.Turn{{Asked: "frost damage", Sections: []question.Section{{Title: "Frost", Body: "Harms the wheat"}}}}}}
	app.askQuestion(app.questions.Find("explain-error"))
	app.box.editor.SetText("The tractor fails in frost and rain")
	until(t, app, "the pick", func() bool { return len(pickedNames(app)) > 0 })
	assert.Contains(t, pickedNames(app), "docs/weather.md")
	assert.NotContains(t, pickedNames(app), "docs/barn.md")
	assert.True(t, app.box.editor.IsFocused(), "still writing")

	press(t, app, app.box.beside, "√ docs/weather.md · picked")
	app.box.editor.SetText("The tractor fails in frost and rain, again")
	for range 3 * pickTicks {
		tick(t, app, 1280, 820)
	}
	assert.NotContains(t, pickedNames(app), "docs/weather.md", "left out stays out")
	app.box.editor.SetText("What are the prices, by the tonne?")
	until(t, app, "another pick", func() bool { return len(pickedNames(app)) == 1 && pickedNames(app)[0] == "docs/prices.md" })
	app.box.submit()
	until(t, app, "the answer", answered(app))
	sent := sentPrompt(t, sentTo)
	assert.Contains(t, sent, "Wheat is sold")
	assert.NotContains(t, sent, "stop the tractor")
	assert.Contains(t, app.wentAlong(app.project.Answers[len(app.project.Answers)-1]), "docs/prices.md")

	app.askQuestion(app.questions.Find("explain-error"))
	press(t, app, app.box.beside, "√ Picks documents for me")
	app.box.editor.SetText("The tractor fails in frost and rain")
	for range 3 * pickTicks {
		tick(t, app, 1280, 820)
	}
	assert.Empty(t, pickedNames(app), "turned off")
}

func TestWritingTheSpec(t *testing.T) {
	app := begun(t)
	folder := t.TempDir()
	app.project.Folder = folder
	app.show(onReady)
	tick(t, app, 1280, 820)
	open := len(app.board.LeftOpen())
	require.NotZero(t, open)
	press(t, app, app.ready.cards, "Write it with "+counted(open, "part")+" open…")
	require.NotNil(t, app.window.Asking(), "something is open")
	path := filepath.Join(folder, filepath.FromSlash(app.specPath()))
	assert.NoFileExists(t, path)
	app.window.Answer(false)
	assert.NoFileExists(t, path)
	app.writeSpec()
	app.window.Answer(true)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(data), "## Left open")
	assert.Equal(t, app.specText(), string(data))
	assert.True(t, app.specWritten())
	assert.Equal(t, open, app.project.Written.Open)
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(app.ready.cards)["Write it with "+counted(open, "part")+" open…"], "written as it is")

	require.NoError(t, os.WriteFile(path, []byte("mine"), 0o600))
	app.writeSpec()
	app.window.Answer(true)
	require.NotNil(t, app.window.Asking(), "changed by hand")
	assert.True(t, app.window.Asking().Risky)
	app.window.Answer(false)
	data, err = os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "mine", string(data))

	require.NoError(t, app.close())
	again := opened(t, options{store: app.store})
	assert.Equal(t, app.project.Written.Sum, again.project.Written.Sum)
}

func TestReopeningADecision(t *testing.T) {
	app := specified(t)
	require.NoError(t, app.change("Accept", func() error { return app.board.Accept("decision-offline") }))
	app.show(onReady)
	tick(t, app, 1280, 820)
	entries := app.board.Log()
	require.Len(t, entries, 1)
	assert.False(t, entries[0].When.IsZero())
	app.reopen(entries[0])
	require.NotNil(t, app.window.Asking())
	assert.Equal(t, part.Accepted, app.board.Find("decision-offline").State)
	app.window.Answer(true)
	assert.Equal(t, part.Open, app.board.Find("decision-offline").State)
	assert.Equal(t, onSpecify, app.page)
	assert.Equal(t, "decision-offline", app.specify.picked)
	app.steps.Undo()
	assert.Len(t, app.board.Log(), 1)
}

func TestTheReadyPageHoldsWhatIsInIt(t *testing.T) {
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "narrow": {X: 820, Y: 600}} {
		t.Run(name, func(t *testing.T) {
			app := begun(t)
			app.project.Folder = t.TempDir()
			for _, each := range app.board.Parts {
				if each.Acceptable() {
					require.NoError(t, app.board.Accept(each.ID))
				}
			}
			app.show(onReady)
			for range 5 {
				tick(t, app, size.X, size.Y)
			}
			assert.NotNil(t, buttons(app.ready.cards)["Where…"])
			walk(app.ready.cards, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
				rect := child.GetWidget().Rect
				assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
			})
		})
	}
}

func TestExplainTakesUsesAndReasonsAlong(t *testing.T) {
	app, sentTo := browsing(t, cause)
	folder := app.project.Folder
	require.NoError(t, os.WriteFile(filepath.Join(folder, "why.md"), []byte("Total adds the kilos, as the scale can't."), 0o600))
	for _, arguments := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "Add up at last"}} {
		command := exec.Command("git", append([]string{"-C", folder, "-c", "user.name=Tester", "-c", "user.email=tester@example.com", "-c", "commit.gpgsign=false"}, arguments...)...)
		output, err := command.CombinedOutput()
		require.NoError(t, err, string(output))
	}
	goTo(t, app, "farm/", "harvest.go", "func Total:4")
	press(t, app, app.browser.header, "Explain…")
	until(t, app, "uses, reasons and documents", func() bool { return app.box.finding == nil && len(pickedNames(app)) > 0 })
	assert.Equal(t, []string{"why.md"}, pickedNames(app), "with nothing written")
	press(t, app, app.box.panel, "Ask")
	until(t, app, "the answer", answered(app))
	sent := sentPrompt(t, sentTo)
	for _, goes := range []string{"Add up at last", "fmt.Println(Total(nil))", "as the scale can't", "Never guess a reason"} {
		assert.Contains(t, sent, goes)
	}
	assert.Contains(t, app.wentAlong(app.project.Answers[0]), "Where Total is used · 1 place")
}
