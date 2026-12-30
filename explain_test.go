package main

import (
	stdimage "image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/diff"

	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
)

// spots are three places in the application of browsing: one there is, one
// that would be otherwise, and one that is gone.
func spots() []part.Spot {
	instead := "\tfor _, basket := range baskets {\n\t\ttotal += basket.Kilos\n\t}"
	return []part.Spot{
		{File: "farm/harvest.go", First: 6, Text: "func Total(kilos []float64) float64 {", Note: "It takes bare numbers."},
		{File: "farm/harvest.go", First: 8, Text: "\tfor _, each := range kilos {\n\t\ttotal += each\n\t}", Note: "It would add baskets.", Instead: &instead},
		{File: "README.md", First: 9, Text: "# Barn", Note: "It names the barn."},
	}
}

func TestShowingWhatAPartMeansInTheCode(t *testing.T) {
	app, _ := browsing(t, cause)
	app.board.Add(part.Part{ID: "baskets", Kind: part.Decision, Title: "Let Total take baskets", Code: spots()})
	app.show(onSpecify)
	press(t, app, app.specify.cards, "Show the change in the code · 3 places")
	page := app.browser
	require.Equal(t, onCode, app.page)
	assert.True(t, shows(page.header, "1 of 3  ·  Let Total take baskets"))
	first, last, ok := page.view.Picked()
	assert.True(t, ok)
	assert.Equal(t, [2]int{5, 5}, [2]int{first, last})
	assert.Equal(t, harvest, page.view.Text())
	assert.Equal(t, "func Total · lines 5 to 12", labels(app)[0], "it can be asked about")

	press(t, app, page.header, "Next →")
	assert.Contains(t, page.view.Text(), "basket.Kilos")
	assert.Equal(t, harvest, page.view.TextOn(diff.Old))
	assert.True(t, shows(page.header, "Nothing is changed"))
	assert.Equal(t, []string{"The whole file", "All of the code"}, labels(app), "lines that aren't there aren't asked about")
	goTo(t, app, "README.md")
	press(t, app, page.header, "Back to the place")
	assert.Contains(t, page.view.Text(), "basket.Kilos")

	press(t, app, page.header, "Next →")
	assert.Equal(t, "README.md", page.browser.Shown())
	assert.True(t, shows(page.header, "the code has changed since"))
	assert.True(t, page.view.ShowNote("explained"), "what was said is there all the same")
	_, _, ok = page.view.Picked()
	assert.False(t, ok)
	press(t, app, page.header, "← Previous")
	press(t, app, page.header, "Next →")
	press(t, app, page.header, "Done")
	assert.Equal(t, onSpecify, app.page)

	app.show(onCode)
	page.goTo(question.Place{File: "farm/harvest.go"})
	tick(t, app, 1280, 820)
	assert.Equal(t, harvest, page.view.Text(), "the suggestion is gone with the explanation")
	assert.Nil(t, page.explained)
}

func TestLeavingAnExplanation(t *testing.T) {
	for name, leave := range map[string]func(t *testing.T, app *app){
		"by Escape":        func(t *testing.T, app *app) { assert.True(t, app.escape()) },
		"by another page":  func(_ *testing.T, app *app) { app.show(onDescribe) },
		"by another place": func(_ *testing.T, app *app) { app.browser.open(question.Place{File: "farm/harvest.go"}) },
		"by its folder":    func(t *testing.T, app *app) { app.useFolder(t.TempDir()); app.browser.enter() },
	} {
		t.Run(name, func(t *testing.T) {
			app, _ := browsing(t, cause)
			app.show(onSpecify)
			app.browser.explain("Baskets", spots()[1:2])
			tick(t, app, 1280, 820)
			require.Contains(t, app.browser.view.Text(), "basket.Kilos")
			leave(t, app)
			tick(t, app, 1280, 820)
			assert.Nil(t, app.browser.explained)
			assert.NotContains(t, app.browser.view.Text(), "basket.Kilos")
		})
	}
}

func TestAnExplanationLeavesTheCodeRoom(t *testing.T) {
	for name, size := range map[string][2]int{"usual": {1280, 820}, "narrow": {820, 600}} {
		t.Run(name, func(t *testing.T) {
			app, _ := browsing(t, cause)
			app.show(onSpecify)
			shown := spots()
			for index := range shown {
				shown[index].Note = strings.Repeat("It adds what was weighed. ", 18)
			}
			app.browser.explain(strings.Repeat("Let Total take baskets ", 6), shown)
			for at := range shown {
				app.browser.stepTo(at)
				tick(t, app, size[0], size[1])
				assert.True(t, app.browser.view.ShowNote("explained"))
				assert.Greater(t, app.browser.view.GetWidget().Rect.Dy(), size[1]/4)
				walk(app.browser.header, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
					assert.True(t, child.GetWidget().Rect.In(within), "%T is outside", child)
				})
			}
		})
	}
}

func TestCodeIsOfferedWhereThereIsSome(t *testing.T) {
	const label = "Show it in the code"
	app, _ := browsing(t, `{"title":"Why","sections":[{"title":"It adds","body":"Kilos.","code":[{"file":"farm/harvest.go","first_line":9,"text":"\t\ttotal += each","note":"Here."}]}]}`)
	app.askQuestion(app.questions.Starred()[0])
	app.box.editor.SetText("Why is it slow?")
	press(t, app, app.box.panel, "Ask")
	until(t, app, "the answer", answered(app))
	require.Equal(t, onSession, app.page)
	press(t, app, app.session.content, label)
	first, _, ok := app.browser.view.Picked()
	assert.True(t, ok)
	assert.Equal(t, 8, first)
	assert.True(t, app.escape())
	assert.Equal(t, onSession, app.page, "back in the session")

	app.useFolder("")
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(app.session.content)[label], "there is no code to show it in")
}

func TestAPlaceThatIsGoneIsNotGuessedAt(t *testing.T) {
	app, _ := browsing(t, cause)
	path := filepath.Join(app.project.Folder, "farm", "harvest.go")
	require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(harvest, "total += each", "total = total + each")), 0o600))
	app.browser.open(question.Place{File: "farm/harvest.go", First: 9, Last: 9, Text: "\t\ttotal += each"})
	tick(t, app, 1280, 820)
	assert.Equal(t, "farm/harvest.go", app.browser.browser.Shown())
	_, _, ok := app.browser.view.Picked()
	assert.False(t, ok, "other lines are there now")
	assert.Equal(t, []string{"The whole file", "All of the code"}, labels(app))
}
