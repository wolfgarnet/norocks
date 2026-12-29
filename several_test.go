package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/agent/agenttest"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

// asksFirst is an agent that asks before it writes a file of its own, named
// by the copy it is in.
const asksFirst = starts + `
echo '{"type":"control_request","request_id":"r1","request":{"subtype":"can_use_tool","tool_name":"Bash","tool_use_id":"t1","input":{"command":"date"}}}'
read answer; echo "$(basename "$PWD") $answer" >> "$folder/answers"
echo made > "$(basename "$PWD").txt"
echo '{"type":"assistant","message":{"content":[{"type":"text","text":"## Built\nIt is there."}]}}'
echo '{"type":"result","subtype":"success"}'
`

// plans asks for something and settles it, up to its plan.
func plans(t *testing.T, app *app, title string) *question.Answer {
	t.Helper()
	app.show(onHome)
	tick(t, app, 1280, 820)
	builder := app.settings
	next(t, app, `{"title":"`+title+`","work":{"parts":[{"kind":"step","title":"`+title+` is there"}]}}`)
	writes(t, app, "Make "+title)
	require.Equal(t, planned, current(app))
	app.settings = builder
	return app.answer(app.session.current)
}

// two are two pieces of work under way, both waiting for the user, and what
// checks them.
func two(t *testing.T) (*app, *question.Answer, *question.Answer, string, string) {
	t.Helper()
	app, source, folder := buildable(t, asksFirst)
	first := plans(t, app, "Red")
	second := plans(t, app, "Blue")
	builder := app.settings
	does(t, app, "Agree and start", fine)
	app.openSession(first.ID)
	app.settings = builder
	tick(t, app, 1280, 820)
	does(t, app, "Agree and start", fine)
	require.Len(t, app.working, 2)
	until(t, app, "both to ask", func() bool { return app.needYou("") == 2 })
	tick(t, app, 1280, 820)
	return app, first, second, source, folder
}

func rested(app *app) func() bool {
	return func() bool { return len(app.working) == 0 && len(app.checkDue) == 0 && app.settling() }
}

func TestTwoThingsAtOnce(t *testing.T) {
	app, first, second, source, folder := two(t)
	assert.Equal(t, needsYou, app.stage(first))
	assert.Equal(t, needsYou, app.stage(second))
	assert.NotNil(t, buttons(app.session.head)["← Back · 1 needs you"], "the other")
	assert.NotEqual(t, app.build(first.Job()).Tree, app.build(second.Job()).Tree)

	// An answer reaches the one that asked, and no other.
	press(t, app, app.session.foot, "Allow")
	until(t, app, "the first to end", func() bool { return app.at(first.Job()) == nil })
	assert.Contains(t, contents(t, folder, "answers"), filepath.Base(app.build(first.Job()).Tree))
	assert.NotContains(t, contents(t, folder, "answers"), filepath.Base(app.build(second.Job()).Tree))
	assert.Equal(t, needsYou, app.stage(second))
	until(t, app, "its check, while the other waits", func() bool { return app.stage(first) == finished })
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "Checked against what you decided"))

	app.show(onHome)
	require.GreaterOrEqual(t, len(app.home.listed), 2)
	assert.Equal(t, "Blue", app.home.listed[0].title, "it waits for them")
	app.openSession(second.ID)
	tick(t, app, 1280, 820)
	press(t, app, app.session.foot, "Allow")
	until(t, app, "the rest", rested(app))

	// Both are kept, one after the other.
	for _, each := range []*question.Answer{first, second} {
		made := app.build(each.Job())
		app.examine(made.Iteration)
		app.approve(made, func() { app.showKeep(made.Iteration) })
		require.Nil(t, app.window.Asking())
		tick(t, app, 1280, 820)
		press(t, app, app.keeping.cards, "Commit 1 file")
		until(t, app, "the commit", still(app))
		tick(t, app, 1280, 820)
		press(t, app, app.keeping.cards, "Merge into "+made.Into+"…")
		app.window.Answer(true)
		until(t, app, "the merge", still(app))
		require.Empty(t, app.keeping.trouble)
		assert.Equal(t, keptIt, app.stage(each))
		assert.FileExists(t, filepath.Join(source, filepath.Base(made.Tree)+".txt"))
	}
}

func TestStoppingOneLeavesTheOther(t *testing.T) {
	app, first, second, _, _ := two(t)
	app.stopSession(first)
	assert.Equal(t, stopped, app.stage(first))
	assert.Equal(t, needsYou, app.stage(second))
	app.setMode(app.build(second.Job()), agent.Manual)
	assert.False(t, app.newProject(), "the other goes on")

	began := time.Now()
	require.NoError(t, app.close())
	assert.Less(t, time.Since(began), 2*closeWait)
	assert.Empty(t, app.working)
	again := started(t, options{store: app.store})
	assert.Equal(t, stopped, again.stage(again.answer(second.ID)), "to go on from")
}

func TestOneAtATimeInTheAppsOwnFolder(t *testing.T) {
	app, _, _ := buildable(t, asksFirst)
	first, second := plans(t, app, "Red"), plans(t, app, "Blue")
	app.openSession(first.ID)
	app.session.inFolder = true
	app.refresh()
	tick(t, app, 1280, 820)
	press(t, app, app.session.foot, "Agree and start")
	require.Len(t, app.working, 1)
	require.Empty(t, app.working[0].build.Tree)

	app.openSession(second.ID)
	app.session.inFolder = true
	app.refresh()
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(app.session.foot)["Agree and start"])
	assert.True(t, shows(app.session.content, "own folder"))
	app.startBuild(second.Job(), false)
	assert.Len(t, app.working, 1)
	app.session.inFolder = false
	app.refresh()
	tick(t, app, 1280, 820)
	press(t, app, app.session.foot, "Agree and start")
	assert.Len(t, app.working, 2, "a copy is in no one's way")
}

func TestNoMoreThanCanBeFollowed(t *testing.T) {
	app, _, _ := buildable(t, starts+"sleep 30")
	for _, name := range []string{"Red", "Blue", "Green", "Black"} {
		plans(t, app, name)
		press(t, app, app.session.foot, "Agree and start")
	}
	require.Len(t, app.working, workLimit)
	plans(t, app, "White")
	assert.Nil(t, buttons(app.session.foot)["Agree and start"])
	assert.True(t, shows(app.session.content, "wait for one, or stop one"))
	app.stopSession(app.project.Answers[0])
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(app.session.foot)["Agree and start"])
}

func TestChecksWaitForEachOther(t *testing.T) {
	app, first, second, _, _ := two(t)
	slow, _ := agenttest.Script(t, "sleep 30")
	app.settings = runs(slow)
	for _, each := range []*question.Answer{first, second} {
		app.allow(app.at(each.Job()).waiting[0], false)
	}
	until(t, app, "both to end", func() bool { return len(app.working) == 0 && app.asking != nil })
	assert.Equal(t, checking, app.stage(first))
	assert.Equal(t, checking, app.stage(second))
	waits, runs := first, second
	if app.checking(first.Job()) {
		waits, runs = second, first
	}
	require.True(t, app.checking(runs.Job()))
	assert.Contains(t, app.sessionProgress(waits), "Waiting to be checked")
	app.stopSession(waits)
	assert.Equal(t, finished, app.stage(waits), "skipped, the other goes on")
	assert.True(t, app.checking(runs.Job()))
	app.stopSession(runs)
	assert.Equal(t, finished, app.stage(runs))
	assert.Empty(t, app.checkDue)
}

func TestWorkThatIsNotKeptIsToldOf(t *testing.T) {
	app, _, _, _, _ := two(t)
	plans(t, app, "Green")
	assert.True(t, shows(app.session.content, "without what isn't kept yet: Red, Blue") || shows(app.session.content, "without what isn't kept yet: Blue, Red"))
}

func TestNothingIsMergedUnderAnAgent(t *testing.T) {
	app, first, _, source, _ := two(t)
	app.allow(app.at(first.Job()).waiting[0], false)
	until(t, app, "its check", func() bool { return app.stage(first) == finished })
	made := app.build(first.Job())
	app.approve(made, func() { app.showKeep(made.Iteration) })
	tick(t, app, 1280, 820)
	press(t, app, app.keeping.cards, "Commit 1 file")
	until(t, app, "the commit", still(app))
	tick(t, app, 1280, 820)
	for _, each := range app.working {
		each.build.Tree = "" // as if it were in the app's own folder
	}
	press(t, app, app.keeping.cards, "Merge into "+made.Into+"…")
	assert.Nil(t, app.window.Asking())
	_, err := os.Stat(filepath.Join(source, filepath.Base(made.Tree)+".txt"))
	assert.ErrorIs(t, err, os.ErrNotExist)
	assert.Empty(t, app.board.In(part.Review(made.Iteration)).LeftOpen())
}
