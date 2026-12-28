package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui/event"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/agent/agenttest"
	"github.com/wolfgarnet/productmanager/config"
	"github.com/wolfgarnet/productmanager/project"
)

const clocks = `{"title":"Two clocks","parts":[
	{"kind":"question","title":"Which cities?","choices":["Fixed","Chosen"]},
	{"kind":"decision","title":"Use the names of cities","why":"Clearer","choices":["Use codes"]},
	{"kind":"requirement","title":"Two clocks show at once","topic":"Main screen"}]}`

// runs is how the app runs an agent of a test's.
func runs(fake agent.Settings) config.Settings {
	return config.Settings{Agent: config.AgentSettings{Command: fake.Command}}
}

// until runs the window until something holds.
func until(t *testing.T, app *app, what string, holds func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !holds() {
		require.True(t, time.Now().Before(deadline), "never: %s", what)
		require.NoError(t, app.window.Update())
		time.Sleep(time.Millisecond)
	}
}

func TestARealReplyBecomesPartsAndIsKept(t *testing.T) {
	fake, folder := agenttest.Replies(t, clocks)
	store := project.Store{Folder: t.TempDir()}
	app := opened(t, options{store: store, settings: runs(fake)})
	assert.False(t, app.page == onSpecify)
	app.describe.editor.SetText("Shows the time in two cities")
	app.send()
	require.NotNil(t, app.asking)
	until(t, app, "the reply", app.settling)
	tick(t, app, 1280, 820)

	sent, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	assert.Contains(t, string(sent), "Shows the time in two cities")
	assert.Len(t, app.specify.shown, 3)
	assert.Equal(t, "part-1", app.specify.picked)
	assert.Contains(t, app.specify.document.Source(), "# Two clocks\n")
	assert.NotContains(t, app.specify.document.Source(), "at once", "nothing enters by itself")

	click(t, app, "part-3", "Accept")
	click(t, app, "part-1", "Chosen")
	assert.Empty(t, app.unsaved())
	require.NoError(t, app.close())

	again := opened(t, options{store: store, settings: runs(fake)})
	assert.True(t, again.page == onSpecify, "the last project opens")
	assert.Equal(t, "Shows the time in two cities", again.describe.editor.GetText())
	assert.Equal(t, app.specify.document.Source(), again.specify.document.Source())
	assert.Equal(t, 2, again.board.Unsent())
	assert.Equal(t, "part-2", again.specify.picked, "the first still open")
}

func TestAFailureSaysWhyAndCanBeTriedAgain(t *testing.T) {
	broken, _ := agenttest.Script(t, "echo 'no connection' >&2; exit 1")
	app := opened(t, options{settings: runs(broken)})
	app.describe.editor.SetText("Shows the time")
	app.send()
	until(t, app, "the failure", func() bool { return app.asking == nil })
	tick(t, app, 1280, 820)
	assert.Contains(t, app.failure, "no connection")
	assert.Empty(t, app.board.Parts)
	assert.Equal(t, "Shows the time", app.describe.editor.GetText())

	works, _ := agenttest.Replies(t, clocks)
	app.settings = runs(works)
	again := buttons(app.specify.cards)["Try again"]
	require.NotNil(t, again)
	again.Click()
	event.ExecuteDeferred()
	until(t, app, "the reply", func() bool { return app.settling() && len(app.board.Parts) == 3 })
	assert.Empty(t, app.failure)
}

func TestAMissingAgentSaysWhatToDo(t *testing.T) {
	app := opened(t, options{settings: runs(agent.Settings{Command: []string{"no-such-agent-here"}}), settingsPath: "/somewhere/settings.json"})
	app.describe.editor.SetText("Shows the time")
	app.send()
	until(t, app, "the failure", func() bool { return app.asking == nil })
	assert.Contains(t, app.failure, "Install Claude Code")
	assert.Contains(t, app.failure, "/somewhere/settings.json")
}

func TestCancellingChangesNothing(t *testing.T) {
	slow, _ := agenttest.Script(t, agenttest.Lines(t, agenttest.Partial(`{"title":"T","parts":[{"title":"The first part"}`))+"sleep 30")
	app := opened(t, options{settings: runs(slow)})
	app.describe.editor.SetText("Shows the time")
	app.send()
	until(t, app, "a title", func() bool {
		return app.specify.progress[""] != nil && len(app.asking.titles) > 0
	})
	tick(t, app, 1280, 820)
	assert.Contains(t, app.specify.progress[""].Label, "The first part")
	app.send()
	app.newProject()
	assert.Equal(t, "Shows the time", app.describe.editor.GetText(), "a project being written to can't be left")

	cancel := buttons(app.specify.footer)["Cancel"]
	require.NotNil(t, cancel)
	cancel.Click()
	event.ExecuteDeferred()
	assert.Nil(t, app.asking)
	assert.False(t, app.page == onSpecify, "back at the description")
	assert.Empty(t, app.board.Parts)
}

func TestClosingStopsTheAgent(t *testing.T) {
	slow, _ := agenttest.Script(t, "sleep 30")
	app := opened(t, options{settings: runs(slow)})
	app.describe.editor.SetText("Shows the time")
	app.send()
	started := time.Now()
	require.NoError(t, app.close())
	assert.Less(t, time.Since(started), closeWait)
	kept, err := app.store.List()
	require.NoError(t, err)
	assert.Len(t, kept, 1, "the description is kept")
}

func TestSavingAsYouWork(t *testing.T) {
	app := opened(t, options{})
	for range 3 * saveTicks {
		app.poll()
	}
	kept, err := app.store.List()
	require.NoError(t, err)
	assert.Empty(t, kept, "an empty project isn't kept")

	app.describe.editor.SetText("First")
	until(t, app, "the save", func() bool { return app.saved != nil })
	first := app.project.ID
	app.newProject()
	assert.Empty(t, app.describe.editor.GetText())
	app.describe.editor.SetText("Second")
	app.open(first)
	assert.Equal(t, "First", app.describe.editor.GetText())
	require.Len(t, app.openItems(), 1)
	assert.Contains(t, app.openItems()[0].Name, "Second", "what was left is kept")
	changed := app.project.Changed
	require.NoError(t, app.flush())
	assert.Equal(t, changed, app.project.Changed, "opening isn't a change")
}

func TestAFailedSaveStaysOnShow(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	app := opened(t, options{store: project.Store{Folder: filepath.Join(t.TempDir(), "projects")}})
	good := app.store
	app.store = project.Store{Folder: file}
	app.describe.editor.SetText("First")
	require.Error(t, app.flush())
	assert.NotEmpty(t, app.window.Notices.Problem())
	assert.NotEmpty(t, app.unsaved(), "quitting asks")
	app.newProject()
	assert.Equal(t, "First", app.describe.editor.GetText(), "not left unsaved")
	app.store = good
	require.NoError(t, app.flush())
	assert.Empty(t, app.window.Notices.Problem())
	assert.Empty(t, app.unsaved())
}

func TestRenaming(t *testing.T) {
	fake, _ := agenttest.Replies(t, clocks)
	app := opened(t, options{settings: runs(fake)})
	app.rename()
	for _, character := range "Mine" {
		app.forms.Typed(character)
	}
	app.forms.Key(ebiten.KeyEnter, pixframe.Modifiers{})
	assert.Equal(t, "Mine", app.project.Title)
	app.describe.editor.SetText("Shows the time")
	app.send()
	until(t, app, "the reply", app.settling)
	assert.Equal(t, "Mine", app.project.Title, "a reply doesn't rename it")
}
