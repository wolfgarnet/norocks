package main

import (
	"os"
	"path/filepath"
	"testing"

	stdimage "image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
)

// accounts gives the user two accounts and a program that knows them; its
// path, and the folder of the second, are given back.
func accounts(t *testing.T) (program string, work string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	for _, name := range []string{".claude", ".claude-work"} {
		require.NoError(t, os.Mkdir(filepath.Join(home, name), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(home, name, ".claude.json"), []byte("{}"), 0o600))
	}
	program = filepath.Join(home, "claude")
	require.NoError(t, os.WriteFile(program, []byte(`#!/bin/sh
if [ "$1" = --version ]; then echo "9.9 (Claude Code)"; exit; fi
case "$CLAUDE_CONFIG_DIR" in *-work) echo '{"loggedIn":true,"authMethod":"claude.ai","email":"work@example.com"}'; exit;; esac
echo '{"loggedIn":false}'; exit 1
`), 0o700))
	return program, filepath.Join(home, ".claude-work")
}

func allKnown(app *app) func() bool { return func() bool { return len(app.setup.awaited) == 0 } }

func TestChoosingTheAccountAndTheProgram(t *testing.T) {
	program, work := accounts(t)
	app := begun(t)
	app.settings = runs(agent.Settings{Command: []string{"no-such-agent-here"}})
	app.show(onSettings)
	until(t, app, "the answers", allKnown(app))
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(app.setup.cards)["√ As the app has it"])

	app.setup.useProgram(program)
	until(t, app, "the answers", allKnown(app))
	tick(t, app, 1280, 820)
	text, _ := app.setup.who(app.setup.with(work))
	assert.Equal(t, "work@example.com", text)
	assert.NotNil(t, buttons(app.setup.cards)["Copy the command"], "nobody is signed in to the usual one")
	press(t, app, app.setup.cards, "~/.claude-work")
	press(t, app, app.setup.cards, "Opus")
	assert.Equal(t, agent.Settings{Command: []string{program}, Account: work, Model: "opus"}, app.agent())
	assert.Nil(t, buttons(app.setup.cards)["Copy the command"])

	require.NoError(t, app.close())
	again := opened(t, options{store: app.store})
	assert.Equal(t, app.project.Agent, again.project.Agent)
	again.newProject()
	assert.Zero(t, again.project.Agent, "another project has its own")
}

func TestAProgramHasToBeThere(t *testing.T) {
	program, _ := accounts(t)
	assert.Empty(t, programProblem(program))
	assert.Empty(t, programProblem("~/claude"))
	assert.Empty(t, programProblem("sh"))
	for _, each := range []string{"no-such-agent-here", "./claude", "/no/such/agent", filepath.Dir(program)} {
		assert.NotEmpty(t, programProblem(each), each)
	}
}

func TestABuildGoesOnInAnotherAccount(t *testing.T) {
	_, work := accounts(t)
	app, _, folder := buildable(t, `case "$1" in --version|auth) exit 1;; esac
`+starts+`echo "$CLAUDE_CONFIG_DIR" >> "$folder/account"
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Read","input":{"file_path":"main.go"}}]}}'
echo '{"type":"result","subtype":"success"}'`)
	app.showBuild("one")
	app.startBuild("one", true)
	until(t, app, "the build", ended(app))
	made := app.build("one")
	before := made.Session
	made.Account = "" // as one built before it was kept
	app.setup.useAccount(work)
	require.True(t, app.goOn(made, "Larger digits"))
	until(t, app, "the end", ended(app))
	assert.NotEqual(t, before, made.Session)
	assert.Equal(t, work, made.Account)
	assert.NotContains(t, contents(t, folder, "arguments"), "--resume", "the other account doesn't know it")
	assert.Contains(t, contents(t, folder, "said"), "you take over")
	assert.Contains(t, contents(t, folder, "said"), "Larger digits")
	assert.Equal(t, "\n"+work+"\n", contents(t, folder, "account"))

	require.True(t, app.goOn(made, "More"))
	until(t, app, "the end", ended(app))
	assert.Contains(t, contents(t, folder, "arguments"), "--resume\n"+made.Session)
}

func TestTheSettingsFitTheirPage(t *testing.T) {
	program, _ := accounts(t)
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "narrow": {X: 820, Y: 600}} {
		t.Run(name, func(t *testing.T) {
			app := begun(t)
			app.project.Agent.Program = program
			app.show(onSettings)
			until(t, app, "the answers", allKnown(app))
			for range 5 {
				tick(t, app, size.X, size.Y)
			}
			walk(app.setup.cards, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
				rect := child.GetWidget().Rect
				assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
			})
		})
	}
}
