package main

import (
	stdimage "image"
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/kit"
)

const kitted = `{"kits":[
	{"name":"Board game","about":"A game for the table.","guides":["docs/games.md","docs/none.md"],"examples":["games/pig/"],"starts":[],"home":"games/<name>/","begins":"game.json","check":"farm check <file>","measure":"","open":"farm play <file>","settles":["the aim","how it ends"],"beyond":"New rules need code."},
	{"name":"Crop","about":"Made up.","guides":["docs/crops.md"],"examples":[],"home":"crops/","settles":[]},
	{"name":"Field","about":"A field.","guides":[],"examples":["farm/harvest.go"],"home":"fields/<name>/","settles":[]}]}`

// withGames puts a guide and an example in the project.
func withGames(t *testing.T, app *app) {
	t.Helper()
	for _, each := range []string{"docs/games.md", "games/pig/game.json"} {
		path := filepath.Join(app.project.Folder, filepath.FromSlash(each))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
	}
}

func TestKitsFromFindingToTaking(t *testing.T) {
	app, _ := browsing(t, kitted)
	withGames(t, app)
	pickItem(t, app.moreItems(), makingName)
	page := app.making
	assert.Empty(t, page.runs, "nothing is asked before the user presses for it")
	press(t, app, page.cards, "Find what can be made")
	until(t, app, "the kits", func() bool { return len(page.runs) == 0 })
	tick(t, app, 1280, 820)
	require.Empty(t, page.failures)
	set := &app.project.Kits
	require.Len(t, set.Suggested, 2, "one of which nothing is there isn't suggested")
	assert.Equal(t, []string{"docs/games.md"}, set.Suggested[0].Guides, "and what isn't there isn't named")
	assert.Empty(t, set.Suggested[1].Home)
	assert.Empty(t, set.Kits, "nothing counts before it is taken")
	assert.True(t, shows(page.cards, "the aim  ·  how it ends"))
	assert.True(t, shows(page.cards, "games/<name>/, beginning with game.json"))
	assert.True(t, shows(page.cards, "farm check <file>"))

	require.True(t, app.changeKits("Take", func(set *kit.Set) error { return set.Take("kit-1") }))
	tick(t, app, 1280, 820)
	press(t, app, page.cards, "No")
	assert.Empty(t, set.Suggested)
	assert.Equal(t, []string{"Field"}, set.Refused)
	app.steps.Undo()
	assert.Len(t, set.Suggested, 1)
	app.steps.Redo()

	require.NoError(t, os.RemoveAll(filepath.Join(app.project.Folder, "games")))
	app.refresh()
	assert.True(t, shows(page.cards, "games/pig/ isn't there"))
	assert.True(t, shows(page.cards, "games/ isn't there"))
	press(t, app, page.cards, "docs/games.md")
	assert.Equal(t, onCode, app.page)
	assert.Equal(t, "docs/games.md", app.browser.path)
}

func TestAKitIsWritten(t *testing.T) {
	app, _ := browsing(t, kitted)
	withGames(t, app)
	app.show(onMaking)
	press(t, app, app.making.cards, "Write one yourself…")
	require.True(t, app.forms.IsOpen())
	app.forms.Close()

	app.keepKit(kit.Kit{Name: "Game", Guides: []string{"../games.md"}}, "", func() { app.writeKit(kit.Kit{Name: "Game"}, "") })
	assert.Empty(t, app.project.Kits.Kits)
	assert.True(t, app.forms.IsOpen(), "what was written isn't lost")
	app.forms.Close()

	app.keepKit(kit.Kit{Name: "Game", Guides: []string{"docs/games.md"}, Settles: []string{"the aim"}, Check: "farm check"}, "", nil)
	tick(t, app, 1280, 820)
	press(t, app, app.making.cards, "Change…")
	require.True(t, app.forms.Submit())
	press(t, app, app.making.cards, "Places and commands…")
	require.True(t, app.forms.Submit())
	assert.Equal(t, []kit.Kit{{ID: "kit-1", Name: "Game", Guides: []string{"docs/games.md"}, Settles: []string{"the aim"}, Check: "farm check"}}, app.project.Kits.Kits, "as it was, when nothing is changed")
	press(t, app, app.making.cards, "Remove")
	assert.Empty(t, app.project.Kits.Kits)
}

func TestKitsFitTheirPage(t *testing.T) {
	app, _ := browsing(t, kitted)
	withGames(t, app)
	app.show(onMaking)
	require.NoError(t, app.project.Kits.Add(kit.Kit{
		Name: "Board game", About: "A game for the table, described in one document that says what lies on it and what one can do in a turn", Guides: []string{"docs/games.md", "docs/a/long/path/to/a/guide/that/is/gone/since/it/was/found.md"},
		Examples: []string{"games/pig/", "farm/harvest.go", "farm/", "docs/", "games/"}, Home: "games/<name>/", Check: "go run ./cmd/boardgame simulate -games 500 -players 4 -scenario cellar <file>",
		Settles: []string{"the aim", "a turn", "what is scarce", "how players meet", "how it ends"}, Beyond: "New kinds of rules need work on the engine, which is a piece of work of its own",
	}))
	for _, width := range []int{1280, 640} {
		app.refresh()
		for range 3 {
			tick(t, app, width, 820)
		}
		bounds := app.making.scroll.GetWidget().Rect
		walk(app.making.cards, func(each widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
			rect := each.GetWidget().Rect
			assert.LessOrEqual(t, rect.Max.X, bounds.Max.X, "%T at %d", each, width)
			assert.LessOrEqual(t, rect.Max.Y, within.Max.Y, "%T at %d is under what follows", each, width)
		})
	}
	app.useFolder("")
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.making.cards, "Connect the project to its code first."))
	assert.NotContains(t, named(app.moreItems()), makingName)
}
