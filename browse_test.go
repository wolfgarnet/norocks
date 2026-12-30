package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	stdimage "image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent/agenttest"
	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
)

const harvest = `package harvest

import "fmt"

// Total adds them.
func Total(kilos []float64) float64 {
	total := 0.0
	for _, each := range kilos {
		total += each
	}
	return total
}

func show() { fmt.Println(Total(nil)) }
`

const split = `{"parts":[{"kind":"decision","title":"Let Total take baskets","body":"Not bare numbers.","why":"It says what is added","choices":["Leave it"]},{"kind":"question","title":"Can kilos be negative?"}]}`

// browsing is an app on the Code page of an application of two files.
func browsing(t *testing.T, reply string) (*app, string) {
	t.Helper()
	app, folder := asker(t, reply)
	connected := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(connected, "farm"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(connected, "farm", "harvest.go"), []byte(harvest), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(connected, "README.md"), []byte("# Farm\n"), 0o600))
	app.useFolder(connected)
	app.show(onCode)
	until(t, app, "the files", func() bool { return len(app.browser.browser.Files.List().Files) == 2 })
	tick(t, app, 1280, 820)
	return app, folder
}

// goTo puts the tree's cursor on a row, as a click does.
func goTo(t *testing.T, app *app, path ...string) {
	t.Helper()
	row := app.browser.browser.Files.Tree.Find(append([]string{"."}, path...))
	require.NotNil(t, row, "%v", path)
	app.browser.browser.Files.Tree.SetCursor(row)
	tick(t, app, 1280, 820)
	tick(t, app, 1280, 820)
}

func labels(app *app) []string {
	var found []string
	for _, each := range app.browser.places {
		found = append(found, each.Label())
	}
	return found
}

func TestPickingWhatToAskAbout(t *testing.T) {
	app, _ := browsing(t, cause)
	assert.Equal(t, []string{"All of the code"}, labels(app))
	goTo(t, app, "farm/")
	assert.Equal(t, []string{"The folder farm", "All of the code"}, labels(app))
	goTo(t, app, "farm/", "harvest.go")
	assert.Equal(t, harvest, app.browser.view.Text())
	assert.Equal(t, []string{"The whole file", "All of the code"}, labels(app))

	goTo(t, app, "farm/", "harvest.go", "func Total:4")
	assert.Equal(t, "func Total · lines 5 to 12", labels(app)[0])
	app.browser.view.Pick(7, 7)
	tick(t, app, 1280, 820)
	assert.Equal(t, []string{"func Total · lines 5 to 12", "Line 8", "The whole file", "All of the code"}, labels(app))
	app.browser.view.Pick(6, 9)
	tick(t, app, 1280, 820)
	assert.Equal(t, "Lines 7 to 10", labels(app)[0])
	assert.Equal(t, "\ttotal := 0.0\n\tfor _, each := range kilos {\n\t\ttotal += each\n\t}", app.browser.places[0].Text)

	app.browser.find.SetText("total")
	tick(t, app, 1280, 820)
	assert.Equal(t, "1 of 6", app.browser.found.Label)
	assert.True(t, app.escape())
	assert.Equal(t, onCode, app.page)
	assert.True(t, app.escape())
	assert.Equal(t, onHome, app.page)
}

func TestAskingAboutCode(t *testing.T) {
	app, folder := browsing(t, cause)
	goTo(t, app, "farm/", "harvest.go", "func Total:4")
	press(t, app, app.browser.header, "Explain…")
	press(t, app, app.box.panel, "Ask")
	assert.Equal(t, onSession, app.page, "nothing need be written")
	until(t, app, "the answer", answered(app))
	tick(t, app, 1280, 820)
	sent, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	assert.Contains(t, string(sent), `"file": "farm/harvest.go"`)
	assert.Contains(t, string(sent), "total += each")
	assert.Empty(t, app.board.Parts, "an answer is no part")

	// The code moves; the way back to it finds it.
	path := filepath.Join(app.project.Folder, "farm", "harvest.go")
	require.NoError(t, os.WriteFile(path, []byte("// New.\n\n"+harvest), 0o600))
	app.show(onQuestions)
	press(t, app, app.asked.header, "farm/harvest.go · func Total · lines 5 to 12")
	assert.Equal(t, onCode, app.page)
	tick(t, app, 1280, 820)
	first, last, ok := app.browser.view.Picked()
	assert.True(t, ok)
	assert.Equal(t, [2]int{6, 13}, [2]int{first, last})
	assert.Equal(t, "func Total · lines 7 to 14", labels(app)[0])

	press(t, app, app.browser.header, "Ask…")
	press(t, app, app.box.panel, "Ask")
	assert.True(t, app.box.isOpen(), "the user's own question needs words")
	app.box.close()
	require.NoError(t, app.close())
	again := opened(t, options{store: app.store})
	assert.Equal(t, "func Total", again.project.Answers[0].About.Name)
}

func TestChangesProposedAreSettledInTheSpec(t *testing.T) {
	app, folder := browsing(t, split)
	goTo(t, app, "farm/", "harvest.go")
	press(t, app, app.browser.header, "Refactor…")
	press(t, app, app.box.panel, "Ask")
	assert.False(t, app.box.isOpen(), "nothing need be written")
	until(t, app, "the changes", answered(app))
	tick(t, app, 1280, 820)
	sent, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	assert.Contains(t, string(sent), "Nothing is changed now")

	require.Len(t, app.board.Parts, 2)
	assert.Equal(t, part.Decision, app.board.Parts[0].Kind)
	assert.Equal(t, part.Open, app.board.Parts[0].State, "the user decides")
	assert.Equal(t, []string{"Leave it"}, app.board.Parts[0].Choices)
	sections := app.project.Answers[0].Last().Sections
	require.Len(t, sections, 2)
	assert.Equal(t, app.board.Parts[0].ID, sections[0].Part)
	assert.Contains(t, sections[0].Body, "It says what is added")
	press(t, app, app.asked.cards, "✓ In the spec")
	assert.Equal(t, onSpecify, app.page)
	app.steps.Undo()
	assert.Empty(t, app.board.Parts)

	// What follows it is answered in words.
	next(t, app, cause)
	app.followUp(app.project.Answers[0], "How much work is it?")
	until(t, app, "the answer", answered(app))
	assert.Empty(t, app.board.Parts)
	assert.Len(t, app.project.Answers[0].Last().Sections, 2)
}

func TestPartsFromCodeWaitForARound(t *testing.T) {
	app, _ := browsing(t, split)
	slow, _ := agenttest.Script(t, "sleep 30")
	quick := app.settings
	app.describe.editor.SetText("A farm")
	app.settings = runs(slow)
	app.startRound("")
	require.NotNil(t, app.asking)
	app.settings = quick
	app.askCode(app.questions.Find("code-spec"), question.Place{})
	app.box.submit()
	for range 60 {
		tick(t, app, 1280, 820)
	}
	assert.Len(t, app.answering, 1)
	assert.Empty(t, app.board.Parts)
	app.cancelAsking()
	until(t, app, "the parts", answered(app))
	assert.Len(t, app.board.Parts, 2)
}

func TestWhatCantBeShownSaysWhy(t *testing.T) {
	app, _ := browsing(t, cause)
	require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, "README.md"), []byte{0, 1}, 0o600))
	goTo(t, app, "README.md")
	assert.ErrorIs(t, app.browser.browser.Unread(), codebase.ErrBinary)
	assert.Equal(t, []string{"All of the code"}, labels(app))
	app.browser.open(question.Place{File: "gone.go", First: 3, Last: 4, Text: "x"})
	tick(t, app, 1280, 820)
	assert.Error(t, app.browser.browser.Unread())

	app.useFolder("")
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(app.browser.header)["Connect to its code…"])
	assert.Empty(t, app.browser.browser.Files.List().Files)
	app.switchTheme()
	tick(t, app, 1280, 820)
}

func TestTheCodePageHoldsWhatIsOnIt(t *testing.T) {
	for name, size := range map[string][2]int{"usual": {1280, 820}, "narrow": {820, 600}} {
		t.Run(name, func(t *testing.T) {
			app, _ := browsing(t, cause)
			app.switchTheme()
			until(t, app, "the files", func() bool { return len(app.browser.browser.Files.List().Files) == 2 })
			long := strings.Repeat("long", 40) + ".go"
			require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, long), []byte(harvest), 0o600))
			app.browser.open(question.Place{File: long, First: 7, Last: 7, Text: "\ttotal := 0.0"})
			for range 4 {
				tick(t, app, size[0], size[1])
			}
			for _, under := range []*widget.Container{app.browser.header, app.browser.footer} {
				walk(under, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
					rect := child.GetWidget().Rect
					assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
				})
			}
			assert.Greater(t, app.browser.view.GetWidget().Rect.Dy(), size[1]/4, "the code has room")
		})
	}
}

func TestGoingBackOnTheCodePage(t *testing.T) {
	app, _ := browsing(t, cause)
	goTo(t, app, "README.md")
	goTo(t, app, "farm/")
	assert.Empty(t, app.browser.view.Text(), "a folder has no text")
	goTo(t, app, "farm/", "harvest.go")
	assert.True(t, app.browser.browser.Back())
	tick(t, app, 1280, 820)
	assert.Equal(t, "README.md", app.browser.path)
	assert.Equal(t, []string{"The whole file", "All of the code"}, labels(app))
	assert.True(t, app.browser.browser.Forward())
	assert.Equal(t, "farm/harvest.go", app.browser.path)
}
