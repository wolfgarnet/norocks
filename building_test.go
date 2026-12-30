package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	stdimage "image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/part"
)

const (
	starts = `folder=$(dirname "$0")
printf '%s\n' "$@" >> "$folder/arguments"
read begin; read settings; read said; echo "$said" >> "$folder/said"
echo '{"type":"system","subtype":"init","permissionMode":"default"}'
`
	asksAll = starts + `
echo '{"type":"assistant","message":{"content":[{"type":"text","text":"I begin with the window."},{"type":"tool_use","id":"t1","name":"Write","input":{"file_path":"clock.go","content":"package clock"}}]}}'
echo '{"type":"control_request","request_id":"r1","request":{"subtype":"can_use_tool","tool_name":"Write","tool_use_id":"t1","input":{"file_path":"clock.go","content":"package clock"},"permission_suggestions":[{"type":"setMode","mode":"acceptEdits","destination":"session"}]}}'
read answer; echo "$answer" >> "$folder/answers"
read mode; echo "$mode" >> "$folder/answers"
echo '{"type":"system","subtype":"status","permissionMode":"acceptEdits"}'
echo 'package clock' > clock.go
echo '{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"written"}]}}'
echo '{"type":"control_request","request_id":"r2","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","input":{"questions":[{"question":"Twelve or 24 hours?","options":[{"label":"24","description":"As in most of Europe"},{"label":"12"}]},{"question":"Which days?","multiSelect":true,"options":[{"label":"Weekdays"},{"label":"Weekends"}]}]}}}'
read answer; echo "$answer" >> "$folder/answers"
echo '{"type":"control_request","request_id":"r3","request":{"subtype":"can_use_tool","tool_name":"Bash","tool_use_id":"t2","input":{"command":"rm -r docs"}}}'
read answer; echo "$answer" >> "$folder/answers"
echo '{"type":"assistant","message":{"content":[{"type":"text","text":"It shows the time."}]}}'
echo '{"type":"result","subtype":"success"}'
`
)

// buildable is a project with a settled plan, and an application in git.
func buildable(t *testing.T, script string) (*app, string, string) {
	t.Helper()
	for name, value := range map[string]string{
		"GIT_AUTHOR_NAME": "Tester", "GIT_AUTHOR_EMAIL": "tester@example.com", "GIT_COMMITTER_NAME": "Tester", "GIT_COMMITTER_EMAIL": "tester@example.com",
		"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_SYSTEM": os.DevNull,
	} {
		t.Setenv(name, value)
	}
	source := filepath.Join(t.TempDir(), "clocks")
	require.NoError(t, os.MkdirAll(source, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(source, "main.go"), []byte("package main\n"), 0o600))
	for _, arguments := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "First"}} {
		output, err := exec.Command("git", append([]string{"-C", source}, arguments...)...).CombinedOutput()
		require.NoError(t, err, string(output))
	}
	folder := t.TempDir()
	path := filepath.Join(folder, "agent.sh")
	require.NoError(t, os.WriteFile(path, []byte(script), 0o600))
	app := begun(t)
	app.settings = runs(agent.Settings{Command: []string{"sh", path}})
	app.project.Folder = source
	app.board.AddTo(part.Listed, part.Part{ID: "one", Kind: part.Iteration, Title: "Show the time", State: part.Accepted})
	app.board.AddTo("one", part.Part{ID: "step", Kind: part.Step, Title: "A window with digits", State: part.Accepted})
	require.True(t, app.board.Planned("one"))
	t.Cleanup(func() { app.stopAll("The test ended") })
	return app, source, folder
}

func asked(app *app) func() bool {
	return func() bool { return len(app.working) == 0 || len(app.working[0].waiting) > 0 }
}

func ended(app *app) func() bool { return func() bool { return len(app.working) == 0 } }

func contents(t *testing.T, folder string, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(folder, name))
	require.NoError(t, err)
	return string(data)
}

func TestBuildingAnIteration(t *testing.T) {
	app, source, folder := buildable(t, asksAll)
	app.showScope("one")
	tick(t, app, 1280, 820)
	press(t, app, app.specify.heading, "Build it…")
	assert.Equal(t, agent.Manual, app.works.modes.Value(), "a project begins so")
	press(t, app, app.works.cards, "Build it")
	made := app.build("one")
	require.NotNil(t, made)
	require.NotEmpty(t, made.Tree)
	assert.Equal(t, filepath.Join(source, ".claude", "worktrees"), filepath.Dir(made.Tree))

	until(t, app, "the first question", asked(app))
	tick(t, app, 1280, 820)
	require.NotEmpty(t, app.working)
	assert.NoFileExists(t, filepath.Join(made.Folder, "clock.go"), "not before a yes")
	assert.Equal(t, "The build · needs you", app.buildLabel("one"))
	assert.Nil(t, buttons(app.works.cards)["Allow from now on"], "there is no such yes here")
	press(t, app, app.works.cards, "Allow, and accept edits")

	until(t, app, "the agent's own question", asked(app))
	tick(t, app, 1280, 820)
	assert.Equal(t, agent.AcceptEdits, made.Mode)
	press(t, app, app.works.cards, "24")
	press(t, app, app.works.cards, "Weekends")
	press(t, app, app.works.cards, "Answer with these")
	until(t, app, "the command", asked(app))
	tick(t, app, 1280, 820)
	app.works.editor.SetText("The documents stay")
	press(t, app, app.works.cards, "No")
	until(t, app, "the end", ended(app))
	tick(t, app, 1280, 820)
	assert.True(t, made.Ended)

	answers := contents(t, folder, "answers")
	assert.Contains(t, answers, `"mode":"acceptEdits"`)
	assert.Contains(t, answers, `"answers":{"Twelve or 24 hours?":"24","Which days?":"Weekends"}`)
	assert.Contains(t, answers, "The product manager said no: The documents stay")
	assert.Contains(t, contents(t, folder, "said"), "Build the iteration with the id one")
	assert.NotContains(t, contents(t, folder, "arguments"), "A window with digits", "others can read the arguments")
	assert.NoFileExists(t, filepath.Join(source, "clock.go"), "the user's own folder is left alone")

	// What was answered is the user's decision, in the plan and the log.
	assert.Contains(t, app.board.PlanOf("one"), "**Twelve or 24 hours?**: 24")
	assert.Contains(t, app.specText(), "| Iteration 1: Show the time | 24 |")
	assert.True(t, app.board.Planned("one"))
	press(t, app, app.works.footer, "What changed · 1 file")
	require.True(t, app.changesShown.isOpen())
	assert.Equal(t, "clock.go", app.changesShown.browser.Shown())
	assert.Contains(t, app.changesShown.browser.View.Text(), "package clock")
	app.changesShown.close()

	require.NoError(t, app.close())
	again := opened(t, options{store: app.store})
	require.NotNil(t, again.build("one"))
	assert.Len(t, again.build("one").Log, len(made.Log))
}

func TestABuildIsStoppedAndGoneOnWith(t *testing.T) {
	app, _, folder := buildable(t, starts+"echo half > half.txt\nsleep 60\n")
	app.showBuild("one")
	app.startBuild("one", true)
	made := app.build("one")
	until(t, app, "the work", func() bool {
		_, err := os.Stat(filepath.Join(made.Folder, "half.txt"))
		return err == nil && made.Begun
	})
	tick(t, app, 1280, 820)
	assert.False(t, app.leave(), "it works in this project")
	press(t, app, app.works.footer, "Stop")
	assert.Empty(t, app.working)
	assert.Equal(t, "The build · stopped", app.buildLabel("one"))
	assert.FileExists(t, filepath.Join(made.Folder, "half.txt"))

	require.NoError(t, os.WriteFile(filepath.Join(folder, "agent.sh"), []byte(starts+`echo '{"type":"result","subtype":"success"}'`), 0o600))
	app.setMode(made, "auto")
	press(t, app, app.works.footer, "Go on")
	until(t, app, "the end", ended(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "arguments"), "--resume\n"+made.Session)
	assert.Contains(t, contents(t, folder, "arguments"), "--permission-mode\nauto\n")
	assert.True(t, made.Ended)
	app.works.editor.SetText("Make the digits larger")
	app.works.submit()
	until(t, app, "the end again", ended(app))
	assert.Contains(t, contents(t, folder, "said"), "Make the digits larger")

	tick(t, app, 1280, 820)
	press(t, app, app.works.footer, "Throw it away…")
	require.NotNil(t, app.window.Asking())
	assert.DirExists(t, made.Tree)
	app.window.Answer(true)
	assert.NoDirExists(t, made.Tree)
	assert.Nil(t, app.build("one"))
}

func TestABuildThatCantBegin(t *testing.T) {
	app, source, _ := buildable(t, "echo 'not signed in' >&2; exit 1")
	app.showBuild("one")
	app.startBuild("one", false)
	made := app.build("one")
	assert.Equal(t, source, made.Folder)
	until(t, app, "the end", ended(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, made.Log[len(made.Log)-1].Text, "not signed in")
	assert.NotNil(t, buttons(app.works.footer)["Go on"])

	require.NoError(t, app.board.Reopen("step"))
	assert.False(t, app.goOn(made, ""), "the plan is open")
	app.project.Builds = nil
	app.refresh()
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(app.works.cards)["Build it"])
}

func TestAFolderWithNoHistory(t *testing.T) {
	app, _, _ := buildable(t, starts)
	app.project.Folder = t.TempDir()
	app.showBuild("one")
	tick(t, app, 1280, 820)
	press(t, app, app.works.cards, "Begin a git history there…")
	app.window.Answer(true)
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(app.works.cards)["Build it"])
}

func TestTheBuildFitsItsPage(t *testing.T) {
	long := strings.Replace(asksAll, `"content":"package clock"},"perm`, `"content":"`+strings.Repeat(`a long line of code that goes on and on and on and on, well past the side of the window\\n`, 40)+`"},"perm`, 1)
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "narrow": {X: 820, Y: 600}} {
		t.Run(name, func(t *testing.T) {
			app, _, _ := buildable(t, long)
			app.showBuild("one")
			check := func(what string) {
				for range 5 {
					tick(t, app, size.X, size.Y)
				}
				for _, each := range []*widget.Container{app.works.header, app.works.cards, app.works.footer} {
					walk(each, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
						rect := child.GetWidget().Rect
						assert.True(t, rect.In(within), "%s: %T at %v is outside %v", what, child, rect, within)
					})
				}
			}
			check("the beginning")
			app.startBuild("one", true)
			until(t, app, "the permission", asked(app))
			check("a permission")
			assert.NotNil(t, buttons(app.works.cards)["Show all of it"])
			app.allow(app.working[0].waiting[0], false)
			app.setMode(app.build("one"), agent.AcceptEdits)
			until(t, app, "the question", asked(app))
			check("a question")
		})
	}
}

// tickOnce has a press take effect, and nothing more.
func tickOnce(t *testing.T, app *app) {
	t.Helper()
	event.ExecuteDeferred()
	require.NotEmpty(t, app.working)
}
