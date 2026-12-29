package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/project"
	"github.com/wolfgarnet/productmanager/question"
)

const (
	another = `{"title":"Ringing","work":{"separate":true,"meaning":"It rings at a time you set.","parts":[
		{"kind":"decision","title":"One alarm at a time","ref":"new-1"},
		{"kind":"step","title":"It rings","links":[{"to":"new-1","kind":"depends_on"}]}]}}`
	merged = `{"title":"Clock","work":{"separate":true,"meaning":"A clock that rings.","parts":[
		{"kind":"step","title":"A window that rings"}]}}`
)

// asksForAnother is a session with an accepted plan where something else is
// asked for.
func asksForAnother(t *testing.T) (*app, *question.Answer, []string) {
	t.Helper()
	app, _ := atHome(t, settled)
	writes(t, app, "Make it digital")
	answer := app.answer(app.session.current)
	for _, step := range app.board.Steps(answer.Job()) {
		require.NoError(t, app.board.Accept(step.ID))
	}
	ids := app.idsIn(answer.Job())
	next(t, app, another)
	writes(t, app, "Have it ring as the next piece of work")
	wide(t, app)
	require.Equal(t, dividing, current(app))
	assert.Equal(t, ids, app.idsIn(answer.Job()), "nothing changes before the user says so")
	assert.True(t, shows(app.session.content, "Is this part of the same work?"))
	assert.True(t, shows(app.session.content, "It rings at a time you set."))
	state, stands := app.standing(answer)
	assert.Equal(t, "asks if this is the same work", state)
	assert.Equal(t, wantsYou, stands)
	return app, answer, ids
}

func TestAnotherPieceOfWorkGetsItsOwnSession(t *testing.T) {
	app, answer, ids := asksForAnother(t)
	press(t, app, app.session.foot, "Its own piece of work")
	made := app.answer(app.session.current)
	require.NotEqual(t, answer.ID, made.ID)
	assert.Equal(t, "Ringing", made.Title)
	assert.Equal(t, answer.ID, made.From)
	assert.Nil(t, answer.Held)
	assert.Len(t, app.board.Steps(made.Job()), 1)
	assert.Len(t, app.board.Steps(made.Job())[0].Links, 1, "its cards still relate")
	assert.Equal(t, "Digital clock", app.board.Find(answer.Job()).Title)
	assert.NotContains(t, app.board.Find(answer.Job()).Body, "ring")

	press(t, app, app.session.content, "← Asked for in: Digital clock")
	assert.Equal(t, answer.ID, app.session.current)
	assert.Equal(t, planned, current(app))
	assert.Equal(t, ids, app.idsIn(answer.Job()))
	for _, step := range app.board.Steps(answer.Job()) {
		assert.Equal(t, part.Accepted, step.State)
	}
	press(t, app, app.session.content, "Go to Ringing")
	assert.Equal(t, made.ID, app.session.current)

	folder := next(t, app, settled)
	writes(t, app, "Loudly")
	asked := given(t, folder)
	assert.Contains(t, asked, "It was asked for beside the work with the id "+answer.Job())
}

func TestPartOfTheSameWorkKeepsThePlanBefore(t *testing.T) {
	app, answer, ids := asksForAnother(t)
	folder := next(t, app, merged)
	press(t, app, app.session.foot, "Part of this one")
	until(t, app, "the plan", answered(app))
	wide(t, app)
	assert.Contains(t, given(t, folder), "It isn't separate")
	require.Len(t, app.project.Answers, 1, "said once is enough")
	require.NotEqual(t, dividing, current(app))
	assert.Equal(t, "A window that rings", app.board.Steps(answer.Job())[0].Title)
	newer := app.idsIn(answer.Job())
	assert.True(t, shows(app.session.content, "This took the place of a plan with 2 steps, 2 of them accepted."))

	press(t, app, app.session.content, "Bring back the plan before")
	assert.Equal(t, ids, app.idsIn(answer.Job()))
	assert.Equal(t, part.Accepted, app.board.Steps(answer.Job())[0].State)
	press(t, app, app.session.content, "Bring back the newer plan")
	assert.Equal(t, newer, app.idsIn(answer.Job()))
}

func TestNeverMindLeavesThePlan(t *testing.T) {
	app, answer, ids := asksForAnother(t)
	press(t, app, app.session.foot, "Never mind")
	assert.Equal(t, planned, current(app))
	assert.Len(t, answer.Turns, 1)
	assert.Equal(t, ids, app.idsIn(answer.Job()))
}

func TestWhatIsHeldIsKeptOverARestart(t *testing.T) {
	app, answer, _ := asksForAnother(t)
	require.NoError(t, app.flush())
	loaded, err := app.store.Load(app.project.ID)
	require.NoError(t, err)
	app.use(loaded, nil)
	app.openSession(answer.ID)
	wide(t, app)
	require.Equal(t, dividing, current(app))
	press(t, app, app.session.foot, "Its own piece of work")
	made := app.answer(app.session.current)
	assert.Len(t, app.board.Steps(made.Job())[0].Links, 1)
}

func TestIDsInTheConversationAreNotGivenAgain(t *testing.T) {
	app, _ := atHome(t, settled)
	app.use(&project.Project{ID: "old", Answers: []*question.Answer{{ID: "answer-1", Turns: []question.Turn{{Asked: "x", Work: true, Cards: []string{"part-9"}}}}}}, nil)
	assert.Equal(t, "part-10", app.board.AddJob("New", ""))
}

func TestAskingWhoseWorkItIsFits(t *testing.T) {
	app, _, _ := asksForAnother(t)
	for range 4 {
		tick(t, app, 640, 560)
	}
	for label, button := range buttons(app.session.foot) {
		assert.True(t, button.GetWidget().Rect.In(app.session.foot.GetWidget().Rect), label)
	}
}

// given is what the agent was asked last.
func given(t *testing.T, folder string) string {
	t.Helper()
	sent, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	return string(sent)
}
