package main

import (
	"fmt"
	stdimage "image"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/config"
	"github.com/wolfgarnet/norocks/guide"
)

// choosing is the list of specs of a folder with some documents.
func choosing(t *testing.T, documents map[string]string) *app {
	t.Helper()
	app, _ := atHome(t, farmWay)
	connected := t.TempDir()
	for path, text := range documents {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(connected, path)), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(connected, path), []byte(text), 0o600))
	}
	app.useFolder(connected)
	app.guides.open()
	until(t, app, "the files", func() bool { return app.guides.loading == nil })
	tick(t, app, 1280, 820)
	return app
}

func seeks(t *testing.T, app *app, text string) {
	t.Helper()
	app.guides.find.SetText(text)
	tick(t, app, 1280, 820)
}

func TestADocumentIsFoundByItsNameAndItsText(t *testing.T) {
	documents := map[string]string{
		"docs/maps/spec.md":    "- [x] Draw\n- [ ] **Waves.** Later",
		"docs/balance/spec.md": "# Balance\n\n- Each **wave** is run on ten maps.",
		"notes.md":             "Nothing of it.",
		".env.md":              "wave",
	}
	for number := range 8 {
		documents[fmt.Sprintf("docs/done%d/spec.md", number)] = "- [x] All"
	}
	app := choosing(t, documents)
	window := app.guides
	assert.True(t, window.find.IsFocused(), "one can write at once")
	assert.Equal(t, fmt.Sprintf("%d documents", len(window.files)), window.count.Label)
	assert.False(t, shows(window.body, "done3"), "folded")
	seeks(t, app, "DONE3")
	assert.True(t, shows(window.body, "done3"), "nothing is folded while one looks")
	assert.Equal(t, fmt.Sprintf("1 of %d", len(window.files)), window.count.Label)
	assert.True(t, window.find.IsFocused(), "still writing")

	seeks(t, app, "maps")
	assert.True(t, shows(window.body, "1 of 2 done"), "how far it is stays")
	assert.True(t, shows(window.body, "In the text"))
	assert.True(t, shows(window.body, "“Each wave is run on ten maps.”"))
	assert.Equal(t, "docs/maps/spec.md", window.first, "what is called so is first")
	app.refresh()
	tick(t, app, 1280, 820)
	assert.Equal(t, "maps", window.find.GetText(), "what is written stays")
	assert.True(t, window.find.IsFocused())
	assert.True(t, shows(window.body, "In the text"))

	seeks(t, app, "maps nowhere")
	assert.True(t, shows(window.body, "Nothing has all of these words"))
	window.openFirst()
	assert.False(t, window.picked, "there is none to open")
	assert.True(t, window.stopFinding(), "Escape empties it first")
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(window.body)["Unfinished · 1"], "the groups are there again")
	assert.False(t, window.stopFinding(), "and then it closes the page")
	assert.Empty(t, window.runs, "Claude is asked nothing")
}

func TestEnterOpensTheFirst(t *testing.T) {
	app := choosing(t, map[string]string{"docs/maps/spec.md": "- [x] Draw", "docs/other/spec.md": "maps"})
	window := app.guides
	window.openFirst()
	assert.False(t, window.picked, "nothing was written")
	window.find.SetText("maps")
	window.openFirst()
	assert.True(t, window.picked)
	assert.Equal(t, "docs/maps/spec.md", window.path)
	assert.Nil(t, window.files, "the texts aren't held on to")
	assert.False(t, window.find.IsFocused())
	until(t, app, "the reply", guided(app))
}

func TestWhatWasExplainedIsFoundByItsTitle(t *testing.T) {
	app := choosing(t, map[string]string{"docs/maps/spec.md": "- [x] Draw"})
	app.project.Guides = []*guide.Guide{
		{Path: "docs/maps/spec.md", Title: "Places to play"}, {Path: "docs/gone/spec.md", Title: "The old harbour", Text: "Ships"},
	}
	seeks(t, app, "play")
	assert.Equal(t, "docs/maps/spec.md", app.guides.first)
	seeks(t, app, "harbour")
	assert.Equal(t, "docs/gone/spec.md", app.guides.first, "also when its document is gone")
	assert.Equal(t, "1 of 2", app.guides.count.Label)
}

func TestTheListOfDocumentsFits(t *testing.T) {
	app := choosing(t, map[string]string{"docs/a-name-that-goes-on-for-longer-than-most-do-and-then-some/spec.md": "- [ ] wave " + fmt.Sprint(make([]int, 200))})
	window := app.guides
	window.find.SetText("wave")
	for _, width := range []int{560, 1500} {
		for range 3 {
			tick(t, app, width, 800)
		}
		panel := window.panel.GetWidget().Rect
		field := window.find.GetWidget().Rect
		assert.True(t, field.In(panel), "%d", width)
		assert.Greater(t, field.Dx(), panel.Dx()/2, "%d", width)
		assert.LessOrEqual(t, window.count.GetWidget().Rect.Max.X, panel.Max.X, "%d", width)
		assert.LessOrEqual(t, field.Max.Y, window.scroll.GetWidget().Rect.Min.Y, "%d", width)
		for _, line := range window.body.Children() {
			assert.LessOrEqual(t, line.GetWidget().Rect.Max.X, window.scroll.GetWidget().Rect.Max.X, "%d", width)
		}
	}
}

func TestTheDocumentsAreSortedAsTheUserWants(t *testing.T) {
	documents := map[string]string{
		"docs/alpha/spec.md": "- [x] a\n- [ ] wave\n- [ ] c\n- [ ] d", "docs/Beta/spec.md": "- [x] a\n- [ ] wave", "docs/gamma/spec.md": "- [x] wave", "zeta.md": "none",
	}
	app := choosing(t, documents)
	window := app.guides
	app.sizesPath = filepath.Join(t.TempDir(), "sizes.json")
	for name, hours := range map[string]int{"docs/alpha/spec.md": 3, "docs/Beta/spec.md": 4, "docs/gamma/spec.md": 1, "zeta.md": 2} {
		when := time.Now().Add(-time.Duration(hours) * time.Hour)
		require.NoError(t, os.Chtimes(filepath.Join(app.project.Folder, name), when, when))
	}
	window.files = specFiles(app.project.Folder, slices.Collect(maps.Keys(documents)))
	sortedBy := func(name string) []string {
		for _, each := range window.sortItems() {
			if strings.TrimLeft(each.Name, " ✓") == name {
				each.Run()
			}
		}
		tick(t, app, 1280, 820)
		var titles []string
		walk(window.body, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
			if text, ok := child.(*widget.Text); ok && slices.Contains([]string{"alpha", "Beta", "gamma", "zeta"}, text.Label) {
				titles = append(titles, text.Label)
			}
		})
		return titles
	}
	assert.Equal(t, []string{"gamma", "zeta", "alpha", "Beta"}, sortedBy("Last changed"))
	assert.Equal(t, []string{"alpha", "Beta", "gamma", "zeta"}, sortedBy("Most left to do"))
	assert.Equal(t, []string{"Beta", "alpha", "gamma", "zeta"}, sortedBy("Nearly done"))
	assert.Equal(t, []string{"alpha", "Beta", "gamma", "zeta"}, sortedBy("Name"))
	assert.Equal(t, "4 documents", window.count.Label)
	assert.Equal(t, []string{"zeta", "gamma", "Beta", "alpha"}, sortedBy("The other way round"))
	assert.True(t, app.reversed)
	kept, err := config.LoadSizes(app.sizesPath)
	require.NoError(t, err)
	assert.True(t, kept.Reversed, "it is remembered")
	assert.Equal(t, []string{"Beta", "alpha", "gamma", "zeta"}, sortedBy("Nearly done"), "another begins the usual way")
	assert.Equal(t, []string{"alpha", "Beta", "gamma", "zeta"}, sortedBy("The other way round"), "with nothing left they stay last")
	sortedBy("The other way round")
	sortedBy("Nearly done")
	seeks(t, app, "wave")
	assert.Equal(t, "docs/Beta/spec.md", window.first, "what is found is sorted too")
	kept, err = config.LoadSizes(app.sizesPath)
	require.NoError(t, err)
	assert.Equal(t, "nearly", kept.Sort, "it is remembered")
	seeks(t, app, "")
	sortedBy("In groups")
	assert.True(t, shows(window.body, "Unfinished") || buttons(window.body)["Unfinished · 2"] != nil)
}

func TestALongSortedListIsCut(t *testing.T) {
	documents := map[string]string{}
	for number := range foundShown + 3 {
		documents[fmt.Sprintf("docs/done%02d/spec.md", number)] = "- [x] All"
	}
	app := choosing(t, documents)
	app.sorted = "name"
	app.guides.build()
	tick(t, app, 1280, 820)
	assert.False(t, shows(app.guides.body, "done42"))
	press(t, app, app.guides.body, "Show the other 3")
	assert.True(t, shows(app.guides.body, "done42"))
}
