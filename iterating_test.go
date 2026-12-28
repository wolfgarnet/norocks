package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent/agenttest"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/project"
)

// begun is an app whose first round, clocks, has arrived from a fake.
func begun(t *testing.T) *app {
	t.Helper()
	fake, _ := agenttest.Replies(t, clocks)
	app := opened(t, options{settings: runs(fake), store: project.Store{Folder: t.TempDir()}})
	app.describe.editor.SetText("Shows the time")
	app.send()
	until(t, app, "the first round", app.settling)
	tick(t, app, 1280, 820)
	return app
}

// next has the fake answer with a reply from now on; its folder is given.
func next(t *testing.T, app *app, reply string) string {
	t.Helper()
	fake, folder := agenttest.Replies(t, reply)
	app.settings = runs(fake)
	return folder
}

func idle(app *app) func() bool {
	return func() bool { return app.settling() && len(app.asides) == 0 }
}

func TestARoundCarriesWhatWasSettled(t *testing.T) {
	app := begun(t)
	click(t, app, "part-3", "Accept")
	require.NoError(t, app.change("Object", func() error { return app.board.Object("part-2", "People type codes") }))
	folder := next(t, app, `{"title":"Two clocks","parts":[
		{"kind":"decision","title":"Use names and codes","replaces":"part-2"},
		{"kind":"risk","title":"Codes change"}]}`)
	app.send()
	until(t, app, "the round", idle(app))
	tick(t, app, 1280, 820)
	sent, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	assert.Contains(t, string(sent), "People type codes")
	assert.Zero(t, app.changes(""))
	assert.Equal(t, "Use the names of cities", app.board.Find("part-2").Title, "only proposed")
	assert.Equal(t, "part-2", app.specify.picked)
	assert.NotNil(t, app.board.Find("part-4"))
	assert.False(t, app.steps.CanUndo(), "a reply rests on what came before")

	click(t, app, "part-2", "Use the change")
	assert.Equal(t, "Use names and codes", app.board.Find("part-2").Title)
	assert.Equal(t, 1, app.changes(""))
	app.steps.Undo()
	assert.NotNil(t, app.board.Find("part-2").Proposal)
	click(t, app, "part-2", "Keep it as it is")
	assert.Equal(t, part.Open, app.board.Find("part-2").State)
}

func TestARoundThatFailsKeepsWhatWasToBeSent(t *testing.T) {
	app := begun(t)
	click(t, app, "part-3", "Accept")
	broken, _ := agenttest.Script(t, "echo offline >&2; exit 1")
	app.settings = runs(broken)
	app.send()
	until(t, app, "the failure", idle(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, app.failure, "offline")
	assert.Equal(t, 1, app.changes(""))
	assert.Len(t, app.specify.shown, 3, "the parts stay on show")
	assert.NotNil(t, buttons(app.specify.footer)["Try again"])
}

func TestNothingMoreIsAnAnswer(t *testing.T) {
	app := begun(t)
	click(t, app, "part-3", "Accept")
	next(t, app, `{"title":"Two clocks","parts":[]}`)
	app.send()
	until(t, app, "the round", idle(app))
	assert.Empty(t, app.failure)
	assert.Contains(t, app.window.Notices.Notice(), "Nothing more")
	assert.Zero(t, app.changes(""))
}

func TestAChangedDescriptionIsARound(t *testing.T) {
	app := begun(t)
	assert.Zero(t, app.changes(""))
	app.show(onDescribe)
	app.describe.editor.SetText("Shows the time and the weather")
	assert.Equal(t, 1, app.changes(""))
	folder := next(t, app, `{"title":"Two clocks","parts":[{"kind":"question","title":"Which weather?"}]}`)
	app.send()
	until(t, app, "the round", idle(app))
	sent, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	assert.Contains(t, string(sent), `"description_before": "Shows the time"`)
	assert.Zero(t, app.changes(""))
}

func TestExplainingAPart(t *testing.T) {
	app := begun(t)
	spec := app.specify.document.Source()
	next(t, app, `{"answer":"Like two wall clocks","change":{"kind":"decision","title":"Sneaky"}}`)
	app.specify.askFrom("part-2", explain(app, 0))
	app.box.submit()
	require.NotNil(t, app.asides["part-2"])
	click(t, app, "part-3", "Accept")
	assert.NotEqual(t, spec, app.specify.document.Source(), "the rest goes on meanwhile")
	until(t, app, "the answer", idle(app))
	assert.Equal(t, []part.Exchange{{Asked: "Explain in depth", Reply: "Like two wall clocks"}}, app.board.Find("part-2").Thread)
	app.steps.Undo()
	app.steps.Undo()
	assert.Len(t, app.board.Find("part-2").Thread, 1, "an answer isn't undone")
}

func TestAPromptCanProposeAChange(t *testing.T) {
	app := begun(t)
	next(t, app, `{"answer":"Shorter now","change":{"kind":"decision","title":"Use names"}}`)
	app.specify.write("part-2", part.Ask)
	app.specify.writing.editor.SetText("Make it shorter")
	app.specify.submit()
	until(t, app, "the change", idle(app))
	found := app.board.Find("part-2")
	require.NotNil(t, found.Proposal)
	assert.Equal(t, "Use names", found.Proposal.Version.Title)
	assert.Equal(t, "Shorter now", found.Thread[0].Reply)
	assert.Equal(t, "Use the names of cities", found.Title)
}

func TestDividingAndProposingByTheAgent(t *testing.T) {
	app := begun(t)
	next(t, app, `{"parts":[{"kind":"requirement","title":"One clock"},{"kind":"requirement","title":"Another clock"}]}`)
	click(t, app, "part-3", "Divide")
	until(t, app, "the pieces", idle(app))
	tick(t, app, 1280, 820)
	assert.Len(t, app.board.Parts, 3)
	click(t, app, "part-3", "Use the change")
	require.Len(t, app.board.Parts, 5)
	assert.Equal(t, "Main screen", app.board.Parts[3].Topic)

	next(t, app, `{"parts":[],"answer":"It is one matter"}`)
	click(t, app, "part-2", "Divide")
	until(t, app, "the answer", idle(app))
	assert.Equal(t, "It is one matter", app.board.Find("part-2").Thread[0].Reply)

	next(t, app, `{"parts":[{"kind":"requirement","title":"The user chooses the cities"}]}`)
	click(t, app, "part-1", "You propose")
	until(t, app, "the proposal", idle(app))
	assert.Equal(t, part.Delegated, app.board.Find("part-1").State)
	assert.Equal(t, part.Decision, app.board.Parts[1].Kind, "whatever it is called, it is to be settled")
	assert.Equal(t, part.Open, app.board.Parts[1].State)
}

func TestAProposalForWhatWasSettledMeanwhileIsLeftOut(t *testing.T) {
	app := begun(t)
	next(t, app, `{"parts":[{"kind":"decision","title":"The user chooses"}]}`)
	app.specify.act("part-1", part.Delegate)
	click(t, app, "part-1", "Fixed")
	until(t, app, "the proposal", idle(app))
	assert.Equal(t, part.Answered, app.board.Find("part-1").State)
	assert.Len(t, app.board.Parts, 3)
}

func TestAFailedQuestionCanBeAskedAgainOrStopped(t *testing.T) {
	app := begun(t)
	broken, _ := agenttest.Script(t, "echo offline >&2; exit 1")
	app.settings = runs(broken)
	app.specify.askFrom("part-2", explain(app, 1))
	app.box.submit()
	until(t, app, "the failure", idle(app))
	tick(t, app, 1280, 820)
	next(t, app, `{"answer":"Simple"}`)
	click(t, app, "part-2", "Try again")
	until(t, app, "the answer", idle(app))
	assert.Equal(t, "Simple", app.board.Find("part-2").Thread[0].Reply)
	assert.Empty(t, app.failures)

	slow, _ := agenttest.Script(t, "sleep 30")
	app.settings = runs(slow)
	click(t, app, "part-3", "Accept")
	app.specify.askFrom("part-2", explain(app, 1))
	app.box.submit()
	tick(t, app, 1280, 820)
	app.send()
	assert.Nil(t, app.asking, "a round waits for what is asked")
	click(t, app, "part-2", "Stop")
	assert.Empty(t, app.asides)
}

func TestUndoingWhatWasSettled(t *testing.T) {
	app := begun(t)
	click(t, app, "part-3", "Accept")
	click(t, app, "part-2", "Drop")
	app.steps.Undo()
	app.steps.Undo()
	assert.Equal(t, part.Open, app.board.Find("part-3").State)
	assert.Zero(t, app.changes(""))
	app.steps.Redo()
	assert.Equal(t, part.Accepted, app.board.Find("part-3").State)
}
