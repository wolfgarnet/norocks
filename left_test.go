package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/build"
	"github.com/wolfgarnet/productmanager/part"
)

// asksTwo asks two questions and waits, and each time after only listens.
const asksTwo = starts + `
if [ ! -f "$folder/asked" ]; then touch "$folder/asked"
echo '{"type":"control_request","request_id":"r2","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","input":{"questions":[{"question":"Twelve or 24 hours?","options":[{"label":"24"},{"label":"12"}]},{"question":"Which days?","multiSelect":true,"options":[{"label":"Weekdays"},{"label":"Weekends"}]}]}}}'
fi
sleep 30`

// stoppedAt is a session whose agent asked, was answered once, and is gone, as
// it is once the project was read from the disk again.
func stoppedAt(t *testing.T) (*app, *build.Build, string) {
	t.Helper()
	app, _, folder := toPlan(t, asksTwo)
	press(t, app, app.session.foot, "Agree and start")
	until(t, app, "the question", asked(app))
	tick(t, app, 1280, 820)
	press(t, app, app.session.content, "24")
	require.True(t, shows(app.session.content, "Which days?"))
	session := app.session.current
	require.NoError(t, app.flush(), "all is on the disk before the computer stops")
	app.stopAll("The computer stopped")

	loaded, err := app.store.Load(app.project.ID)
	require.NoError(t, err)
	app.use(loaded, nil)
	app.openSession(session)
	wide(t, app)
	return app, app.build(app.answer(session).Job()), folder
}

func TestAQuestionOutlastsTheAgent(t *testing.T) {
	app, made, folder := stoppedAt(t)
	require.Empty(t, app.working)
	require.Equal(t, needsYou, current(app))
	assert.Equal(t, 1, app.needYou(""))
	assert.True(t, shows(app.session.content, "Which days?"), "the first is answered already")
	press(t, app, app.session.content, "Weekends")
	assert.NotNil(t, buttons(app.session.content)["✓ Weekends"], "what is picked is kept")
	press(t, app, app.session.content, "Answer with these")

	require.Len(t, app.working, 1, "it goes on")
	assert.Empty(t, made.Open)
	until(t, app, "it to be told", func() bool {
		return made.Begun && strings.Contains(contents(t, folder, "said"), "You asked me this before you were stopped")
	})
	assert.Contains(t, contents(t, folder, "said"), "Weekends")
	assert.Contains(t, contents(t, folder, "arguments"), "--resume", "in the same conversation")
	var outcomes []string
	for _, each := range app.board.In(made.Iteration).Parts {
		if each.Source == askedInWork && each.State == part.Answered {
			outcomes = append(outcomes, each.Outcome)
		}
	}
	assert.Equal(t, []string{"24", "Weekends"}, outcomes, "decided as any other")
}

func TestGoingOnWithoutAnAnswer(t *testing.T) {
	app, made, _ := stoppedAt(t)
	press(t, app, app.session.content, "Go on without an answer")
	assert.Empty(t, made.Open)
	assert.Equal(t, atWork, current(app))
	press(t, app, app.session.foot, "Stop")
	assert.Equal(t, stopped, current(app))
}

func TestStoppingItTakesTheQuestionAway(t *testing.T) {
	app, _, _ := toPlan(t, asksTwo)
	press(t, app, app.session.foot, "Agree and start")
	until(t, app, "the question", asked(app))
	tick(t, app, 1280, 820)
	app.stopSession(app.answer(app.session.current))
	tick(t, app, 1280, 820)
	assert.Equal(t, stopped, current(app))
	assert.Empty(t, app.project.Builds[0].Open)
}

func TestAQuestionLeftOnTheBuildPage(t *testing.T) {
	app, _, _ := buildable(t, asksTwo)
	app.startBuild("one", true)
	app.showBuild("one")
	until(t, app, "the question", asked(app))
	app.stopAll("The app was closed")
	app.refresh()
	tick(t, app, 1280, 820)
	assert.Equal(t, "The build · needs you", app.buildLabel("one"))
	press(t, app, app.works.cards, "12")
	app.works.editor.SetText("Every day")
	press(t, app, app.works.footer, "Answer with this")
	assert.Len(t, app.working, 1)
	made := app.build("one")
	assert.Equal(t, "Twelve or 24 hours?\n12\n\nWhich days?\nEvery day", made.Log[len(made.Log)-1].Text)
}
