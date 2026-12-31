package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/rail"
)

const online = `{"title":"Exact time","work":{"meaning":"The clock is exact.","parts":[
	{"kind":"step","title":"It asks a server for the time","crosses":[{"rail":"rail-1","why":"No clock is exact by itself"},{"rail":"rail-9","why":"There is none"}]},
	{"kind":"step","title":"It rings","crosses":[{"rail":"rail-2","why":"It makes a sound"}]}]}}`

const offline = `{"title":"Exact time","work":{"meaning":"The clock is exact.","parts":[{"kind":"step","title":"One sets it by hand"}]}}`

// railedOff gives an app two rails: one to ask about, and one to remind of.
func railedOff(t *testing.T, app *app) {
	t.Helper()
	require.NoError(t, app.project.Rails.Add(rail.Rail{Group: rail.Isnt, Text: "Nothing online"}))
	require.NoError(t, app.project.Rails.Add(rail.Rail{Group: rail.Always, Text: "It is quiet"}))
}

// crossingPlan is a session with a plan that crosses both.
func crossingPlan(t *testing.T) (*app, string, string) {
	t.Helper()
	app, folder := browsing(t, online)
	railedOff(t, app)
	app.show(onHome)
	writes(t, app, "Make it exact")
	job := app.answer(app.session.current).Job()
	if app.stage(app.answer(app.session.current)) == agreeing {
		app.board.Find(job).Agreed = true
		app.refresh()
		tick(t, app, 1280, 820)
	}
	return app, job, folder
}

func TestAPlanThatCrossesAGuardRailIsAskedAboutFirst(t *testing.T) {
	app, job, folder := crossingPlan(t)
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, `"id": "rail-1"`)
	assert.Contains(t, sent, `name it in that part's "crosses"`)
	assert.Contains(t, contents(t, folder, "arguments"), `"crosses": {`)

	answer := app.answer(app.session.current)
	require.Equal(t, deciding, app.stage(answer), "before the plan")
	waits := app.board.Undecided(job)
	require.Len(t, waits, 1, "one is only a reminder, and one there isn't")
	assert.Equal(t, "Nothing online", waits[0].Rail.Says)
	for _, words := range []string{"This crosses a guard rail", "The guard rail “Nothing online” is crossed", "It asks a server for the time", "No clock is exact by itself"} {
		assert.True(t, shows(app.session.content, words), words)
	}

	press(t, app, app.session.content, "Allow it once")
	tick(t, app, 1280, 820)
	require.Equal(t, planned, app.stage(answer), "nothing new follows from it")
	assert.True(t, shows(app.session.content, "Crosses the guard rail “Nothing online”, as you allowed"))
	assert.True(t, shows(app.session.content, "Crosses the guard rail “It is quiet”: It makes a sound"))
	assert.Equal(t, "You allowed it", app.board.Log()[0].By)
	assert.Empty(t, app.board.ForSpec(job), "it is no decision about the app")
	app.askCrossings(job)
	assert.Empty(t, app.board.Undecided(job), "it isn't asked twice")

	require.NoError(t, app.board.Rethink(waits[0].ID))
	assert.Len(t, app.board.Steps(job), 2)
	assert.Equal(t, deciding, app.stage(answer))
}

func TestKeepingAGuardRailPlansItAgain(t *testing.T) {
	app, job, _ := crossingPlan(t)
	answer := app.answer(app.session.current)
	require.NoError(t, app.inWords(app.board.Undecided(job)[0], "Let one set it"))
	app.refresh()
	tick(t, app, 1280, 820)
	require.Equal(t, telling, app.stage(answer))
	folder := next(t, app, offline)
	app.tellDecided(answer)
	until(t, app, "the plan again", answered(app))
	assert.Contains(t, contents(t, folder, "prompt"), "The guard rail “Nothing online” stays. Let one set it")
	assert.Empty(t, app.board.Undecided(job))
	require.Len(t, app.board.Steps(job), 1)

	// One that crosses it all the same is asked about again.
	next(t, app, online)
	app.followUp(answer, "Go on")
	until(t, app, "the third plan", answered(app))
	assert.Len(t, app.board.Undecided(job), 1)
}

func TestChangingTheGuardRailThatIsCrossed(t *testing.T) {
	app, job, _ := crossingPlan(t)
	asked := app.board.Undecided(job)[0].ID
	press(t, app, app.session.content, "Change the rail…")
	require.True(t, app.forms.IsOpen())
	app.forms.Submit()
	assert.Len(t, app.board.Undecided(job), 1, "nothing was changed")

	held := app.project.Rails.Rails[0]
	other := held
	other.Text = "Nothing online but the time"
	app.changeCrossed(asked, held, other)
	require.Empty(t, app.board.Undecided(job))
	assert.Equal(t, "Nothing online but the time", app.project.Rails.Rails[0].Text)
	assert.Contains(t, app.board.Find(asked).Crossed(), "was changed to")
	app.steps.Undo()
	assert.Equal(t, "Nothing online", app.project.Rails.Rails[0].Text)
	assert.Len(t, app.board.Undecided(job), 1, "the two go together")
	app.steps.Redo()
	assert.Empty(t, app.board.Undecided(job))
	assert.Equal(t, "Nothing online but the time", app.project.Rails.Rails[0].Text)
}

// touching is an app with work on a file that is never to be touched.
func touching(t *testing.T) (*app, *build.Build) {
	t.Helper()
	app, _, _ := reviewable(t)
	held := rail.Rail{Group: rail.HandsOff, Text: "The clockwork", Places: []string{"clock.go"}}
	require.NoError(t, app.project.Rails.Add(held))
	held.Firm = rail.Never
	require.NoError(t, app.project.Rails.Change("rail-1", held))
	require.Equal(t, rail.Never, app.project.Rails.Rails[0].Firm)
	return app, app.build("one")
}

func TestWorkOnWhatIsNeverTouchedIsntKept(t *testing.T) {
	app, made := touching(t)
	scope := part.Review("one")
	app.showReview("one")
	app.approve(made, nil) // unchecked, as one may
	assert.Nil(t, app.window.Asking())
	assert.True(t, made.Approved.IsZero())
	asked := app.board.Crossings(scope, "rail-1")
	require.Len(t, asked, 1, "found without a check")
	assert.Equal(t, []string{"clock.go"}, asked[0].Rail.Files)
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.specify.cards, "The app found it in the files"))
	press(t, app, app.specify.cards, "Keep the rail")
	app.approve(made, nil)
	assert.True(t, made.Approved.IsZero(), "it is still in the work")
	assert.Len(t, app.toCarryOut(made), 1)

	// The agent was told, and it is there all the same.
	app.board.Told(scope)
	app.approve(made, nil)
	assert.True(t, made.Approved.IsZero())
	asked = app.board.Crossings(scope, "rail-1")
	require.Len(t, asked, 2)
	require.NoError(t, app.board.Accept(asked[1].ID))
	app.approve(made, nil)
	require.NotNil(t, app.window.Asking(), "it wasn't checked")
	app.window.Answer(true)
	require.False(t, made.Approved.IsZero())
	assert.True(t, app.keeping.free(made))

	// Another of its files, after that.
	held := app.project.Rails.Rails[0]
	held.Places = append(held.Places, "main.go")
	require.NoError(t, app.project.Rails.Change(held.ID, held))
	require.NoError(t, os.WriteFile(filepath.Join(made.Folder, "main.go"), []byte("package other\n"), 0o600))
	app.showKeep("one")
	app.keeping.commit()
	assert.Nil(t, app.keeping.doing)
	assert.Nil(t, app.window.Asking())
	assert.Contains(t, app.window.Notices.Notice(), "crosses a guard rail")
	assert.Len(t, app.board.Crossings(scope, "rail-1"), 3)

	// Given back as it was, there is nothing to ask.
	require.NoError(t, os.WriteFile(filepath.Join(made.Folder, "main.go"), []byte("package main\n"), 0o600))
	assert.True(t, app.keeping.free(made))
	assert.Empty(t, app.board.Undecided(scope))
}

func TestTheReviewTellsOfGuardRails(t *testing.T) {
	app, made := touching(t)
	railedOff(t, app) // rail-2 and rail-3
	app.showReview("one")
	folder := next(t, app, `{"title":"Clocks","parts":[
		{"kind":"risk","title":"The clockwork is another","crosses":[{"rail":"rail-1","why":"It was slow"}]},
		{"kind":"risk","title":"It asks a server","body":"In clock.go.","crosses":[{"rail":"Nothing online","why":"To be exact"}]},
		{"kind":"risk","title":"It ticks","crosses":[{"rail":"rail-3","why":"It is a clock"}]},
		{"kind":"risk","title":"It may stop","crosses":[{"rail":"none","why":"-"}]}]}`)
	app.startCheck(made)
	until(t, app, "the check", idle(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "arguments"), `"crosses": {`)
	scope := part.Review("one")
	byFiles, read, reminded := app.board.Crossings(scope, "rail-1"), app.board.Crossings(scope, "rail-2"), app.board.Crossings(scope, "rail-3")
	require.Len(t, byFiles, 1, "told once, whoever found it")
	assert.Equal(t, foundByApp, byFiles[0].Source)
	assert.Contains(t, byFiles[0].Body, "The clockwork is another")
	require.Len(t, read, 1)
	assert.Equal(t, readByAgent, read[0].Source)
	assert.True(t, shows(app.specify.cards, "Claude's reading of the work, so it may be wrong"))
	require.Len(t, reminded, 1)
	assert.Equal(t, part.Note, reminded[0].Kind, "a reminder asks nothing")
	assert.False(t, reminded[0].Allows(part.Drop))
	assert.Nil(t, titled(t, app, "It may stop").Rail)

	press(t, app, app.specify.cards, "Keep the rail")
	assert.NotEmpty(t, app.toCarryOut(made))
}

func TestWhatThePlanWasAllowedIsOnlyTold(t *testing.T) {
	app, made := touching(t)
	app.board.AddTo("one", part.Part{ID: "yes", Kind: part.Decision, Title: "Crossed", Rail: &part.Crossing{Rail: "rail-1", Says: "The clockwork"}})
	require.NoError(t, app.board.Accept("yes"))
	app.examine("one")
	assert.True(t, app.railsSettled(made))
	told := app.board.Crossings(part.Review("one"), "rail-1")
	require.Len(t, told, 1)
	assert.Equal(t, part.Note, told[0].Kind)
	assert.Contains(t, told[0].Title, "as you allowed")
	assert.True(t, app.railsSettled(made))
	assert.Len(t, app.board.Crossings(part.Review("one"), "rail-1"), 1, "and once")
}
