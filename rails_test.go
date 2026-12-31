package main

import (
	stdimage "image"
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent/agenttest"
	"github.com/wolfgarnet/norocks/project"
	"github.com/wolfgarnet/norocks/rail"
)

const railed = `{"rails":[
	{"group":"is_not","rail":"Nothing online","why":"The spec rules accounts out."},
	{"group":"hands_off","rail":"The save format","places":["save.go"]},
	{"group":"always","rail":"It works offline"}]}`

func TestGuardRailsFromSuggestingToSaying(t *testing.T) {
	app, folder := browsing(t, railed)
	app.show(onRails)
	press(t, app, app.rails.cards, "Suggest guard rails")
	assert.True(t, app.suggesting != nil || len(app.project.Rails.Suggested) > 0)
	until(t, app, "the suggestions", func() bool { return app.suggesting == nil })
	tick(t, app, 1280, 820)
	require.Len(t, app.project.Rails.Suggested, 3)
	assert.True(t, shows(app.rails.cards, "The spec rules accounts out."))
	require.Empty(t, app.project.Rails.Rails, "nothing counts before it is taken")

	app.show(onHome)
	writes(t, app, "Why is it slow?")
	assert.NotContains(t, contents(t, folder, "prompt"), "guard_rails")

	app.show(onRails)
	app.changeRails("Take", func(set *rail.Set) error { return set.Take("rail-1") })
	tick(t, app, 1280, 820)
	require.Len(t, app.project.Rails.Rails, 1)
	assert.Equal(t, rail.Ask, app.project.Rails.Rails[0].Firm)
	assert.Nil(t, buttons(app.rails.cards)["Never"], "an idea can't be refused")
	press(t, app, app.rails.cards, "Take it") // the last there is
	press(t, app, app.rails.cards, "Never")
	assert.Equal(t, rail.Never, app.project.Rails.Rails[1].Firm)
	assert.True(t, shows(app.rails.cards, "is stopped from changing the files"))
	app.steps.Undo()
	assert.Equal(t, rail.Ask, app.project.Rails.Rails[1].Firm)
	app.steps.Redo()
	assert.Equal(t, rail.Never, app.project.Rails.Rails[1].Firm)

	app.show(onHome)
	wide(t, app)
	assert.NotNil(t, buttons(app.home.beside.content)["Guard rails · 2"])
	writes(t, app, "Why is it slow?")
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, `"rail": "The save format"`)
	assert.Contains(t, sent, `"how_firm": "never cross it"`)
	assert.NotContains(t, sent, "It works offline", "it was only suggested")
	assert.NotContains(t, contents(t, folder, "arguments"), "save format", "others can read the arguments")
}

func TestEverythingAskedHasTheGuardRails(t *testing.T) {
	fake, folder := agenttest.Replies(t, clocks)
	store := project.Store{Folder: t.TempDir()}
	app := opened(t, options{store: store, settings: runs(fake)})
	require.NoError(t, app.project.Rails.Add(rail.Rail{Group: rail.Always, Text: "It works offline"}))
	app.describe.editor.SetText("Shows the time")
	app.send()
	until(t, app, "the first round", app.settling)
	assert.Contains(t, contents(t, folder, "prompt"), "It works offline")
	said, err := app.withDocuments("", nil)
	require.NoError(t, err)
	assert.Contains(t, said, "It works offline", "the work is told with this")
	require.NoError(t, app.close())
	read, err := store.Load(app.project.ID)
	require.NoError(t, err)
	assert.Equal(t, app.project.Rails, read.Rails)
}

func TestWritingAGuardRail(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why is it slow?")
	app.railFrom(sectionTopic(app.session.current, []int{0, 0}))
	require.True(t, app.forms.IsOpen())
	require.True(t, app.forms.Submit())
	require.Len(t, app.project.Rails.Rails, 1)
	assert.Equal(t, "It reads every file", app.project.Rails.Rails[0].Text)
	assert.Equal(t, rail.Always, app.project.Rails.Rails[0].Group)

	app.show(onRails)
	press(t, app, app.rails.cards, "Change…")
	require.True(t, app.forms.Submit())
	assert.Len(t, app.project.Rails.Rails, 1)
	press(t, app, app.rails.cards, "Remove")
	assert.Empty(t, app.project.Rails.Rails)
}

func TestTheGuardRailsInTheRepository(t *testing.T) {
	app, _ := browsing(t, railed)
	require.NoError(t, app.project.Rails.Add(rail.Rail{Text: "It works offline"}))
	app.show(onRails)
	rules := filepath.Join(app.project.Folder, "CLAUDE.md")
	require.NoError(t, os.WriteFile(rules, []byte("Mine\n"), 0o600))
	press(t, app, app.rails.cards, "Write the file")
	data, err := os.ReadFile(filepath.Join(app.project.Folder, "docs", "guard-rails.md"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "It works offline")
	assert.True(t, shows(app.rails.cards, "@docs/guard-rails.md"))
	assert.Equal(t, "Mine\n", contents(t, app.project.Folder, "CLAUDE.md"), "it is the user's to write in")
	assert.NotEmpty(t, railsProblem("CLAUDE.md"))

	require.NoError(t, os.WriteFile(rules, []byte("Mine\n@docs/guard-rails.md\n"), 0o600))
	app.refresh()
	assert.True(t, shows(app.rails.cards, "✓ CLAUDE.md points to it."))
	app.changeRails("Add", func(set *rail.Set) error { return set.Add(rail.Rail{Text: "It is quick"}) })
	assert.True(t, shows(app.rails.cards, "They have changed since."))
}

func TestTheGuardRailsFitTheirPage(t *testing.T) {
	app := newTestApp(t)
	app.show(onRails)
	app.takeSuggested(nil)
	app.describe.editor.SetText("Invoices")
	app.refresh()
	press(t, app, app.rails.cards, "Suggest guard rails")
	require.NoError(t, app.project.Rails.Take("rail-1"))
	require.NoError(t, app.project.Rails.Add(rail.Rail{Group: rail.HandsOff, Text: "A long one that goes on for more than a line, as the user has a lot to say about what isn't to be touched here", Places: []string{"a/very/long/path/to/a/file/that/is/not/to/be/touched.go", "b.go"}}))
	for _, width := range []int{1280, 640} {
		app.refresh()
		tick(t, app, width, 820)
		bounds := app.rails.scroll.GetWidget().Rect
		walk(app.rails.cards, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
			rect := each.GetWidget().Rect
			assert.LessOrEqual(t, rect.Max.X, bounds.Max.X, "%T at %d", each, width)
		})
	}
}
