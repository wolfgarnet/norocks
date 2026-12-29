package main

import (
	stdimage "image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent/agenttest"
	"github.com/wolfgarnet/productmanager/part"
)

const (
	understood = `{"title":"Digital clock","work":{"meaning":"The clock shows digits in place of hands.","parts":[
		{"kind":"question","title":"Which colour?","choices":["Red","Green"]},
		{"kind":"step","title":"A window with digits"}]}}`
	understoodPlan = `{"title":"Digital clock","work":{"meaning":"The clock shows  digits in place of hands.","parts":[
		{"kind":"step","title":"A window with red digits"}]}}`
	otherwise = `{"title":"Digital clock","work":{"meaning":"The clock shows digits beside its hands.","parts":[
		{"kind":"question","title":"Which colour?","choices":["Red","Green"]}]}}`
	meant = `{"title":"Two clocks","meaning":"An app that shows the time in two towns.","parts":[
		{"kind":"question","title":"Which towns?"},
		{"kind":"requirement","title":"Both show at once"}]}`
)

func TestAgreeingOnWhatIsMeant(t *testing.T) {
	app, _ := atHome(t, understood)
	writes(t, app, "Make it digital")
	require.Equal(t, agreeing, current(app))
	assert.True(t, shows(app.session.content, "digits in place of hands"))
	assert.False(t, shows(app.session.content, "Which colour?"), "nothing rests on it yet")

	next(t, app, otherwise)
	writes(t, app, "Keep the hands")
	require.Equal(t, agreeing, current(app), "it is put right first")
	assert.True(t, shows(app.session.content, "beside its hands"))
	press(t, app, app.session.foot, "Yes, that's it")
	require.Equal(t, deciding, current(app))
	press(t, app, app.session.content, "Red")

	folder := next(t, app, otherwise)
	press(t, app, app.session.foot, "Go on")
	until(t, app, "the reply", answered(app))
	assert.Contains(t, contents(t, folder, "prompt"), `"the_product_manager_agrees_with_that": true`)
	assert.Equal(t, deciding, current(app), "the same words need no new yes")
}

func TestAPlanSaysHowItIsUnderstood(t *testing.T) {
	app, _ := atHome(t, understoodPlan)
	writes(t, app, "Make it digital")
	require.Equal(t, planned, current(app), "one yes for both")
	assert.True(t, shows(app.session.content, "in place of hands"))
}

// calmSpec is the spec's screen after its description was sent.
func calmSpec(t *testing.T) *app {
	t.Helper()
	app, _ := atHome(t, meant)
	app.show(onDescribe)
	app.describe.editor.SetText("Shows the time")
	app.send()
	until(t, app, "the first round", app.settling)
	tick(t, app, 1280, 820)
	require.True(t, app.showsSpec())
	return app
}

func TestTheSpecOneCardAtATime(t *testing.T) {
	app := calmSpec(t)
	page := app.session
	require.Equal(t, agreeing, app.specStage(""))
	assert.True(t, shows(page.content, "the time in two towns"))
	press(t, app, page.foot, "Yes, that's it")
	require.Equal(t, deciding, app.specStage(""))
	assert.True(t, shows(page.content, "Which towns?"))
	assert.False(t, shows(page.content, "Both show at once"))
	press(t, app, page.content, "Later")
	assert.True(t, shows(page.content, "Both show at once"))
	press(t, app, page.content, "Yes, that's right")
	assert.True(t, shows(page.content, "Which towns?"), "what was put off comes back")
	page.editor.SetText("Oslo and Rome")
	press(t, app, page.foot, "Send")
	require.Equal(t, telling, app.specStage(""))
	assert.True(t, shows(page.content, "Which towns? → Oslo and Rome"))

	folder := next(t, app, `{"title":"Two clocks","parts":[]}`)
	press(t, app, page.foot, "Go on")
	until(t, app, "the round", app.settling)
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "prompt"), "Oslo and Rome")
	require.Equal(t, planned, app.specStage(""))
	assert.True(t, shows(page.content, "The spec is settled"))

	press(t, app, page.foot, "What to build first")
	next(t, app, `{"title":"x","parts":[{"kind":"iteration","title":"One town"}]}`)
	press(t, app, page.foot, "Suggest them")
	until(t, app, "the iterations", app.settling)
	tick(t, app, 1280, 820)
	press(t, app, page.content, "Yes, build that")
	assert.Equal(t, telling, app.specStage(part.Listed))

	app.showScope(part.Listed)
	assert.Equal(t, onSpecify, app.page, "all the cards, for those who want them")
	assert.True(t, app.escape())
	assert.True(t, app.showsSpec(), "back to where one was")
	assert.True(t, app.escape())
	assert.Equal(t, onHome, app.page)
}

func TestPuttingRightWhatTheAppIsTakenFor(t *testing.T) {
	app := calmSpec(t)
	folder := next(t, app, `{"title":"Two clocks","meaning":"An app that shows the time in three towns.","parts":[]}`)
	app.session.editor.SetText("Three towns")
	press(t, app, app.session.foot, "Send")
	until(t, app, "the round", app.settling)
	tick(t, app, 1280, 820)
	assert.Contains(t, app.describe.editor.GetText(), "Three towns")
	assert.Contains(t, contents(t, folder, "prompt"), "Three towns")
	assert.Equal(t, agreeing, app.specStage(""))
	assert.True(t, shows(app.session.content, "three towns"))
}

func TestARoundThatFailsOnTheCalmScreen(t *testing.T) {
	app := calmSpec(t)
	app.project.Agreed = true
	app.failure, app.failedIn = "No connection", ""
	app.refresh()
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "No connection"))
	press(t, app, app.session.foot, "Never mind")
	assert.Equal(t, deciding, app.specStage(""))
}

func TestAnAnswerGoesOnToWorkOrTheSpec(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why is it slow?")
	folder := next(t, app, `{"title":"Ignored","meaning":"Ignored","parts":[{"kind":"requirement","title":"It starts at once"}]}`)
	press(t, app, app.session.foot, "Add to the spec")
	until(t, app, "the cards", app.settling)
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "prompt"), "At each start.")
	assert.False(t, app.project.Begun, "the app isn't described by it")
	assert.Empty(t, app.project.Meaning)
	require.Equal(t, deciding, app.specStage(""))
	press(t, app, app.session.content, "Yes, that's right")
	assert.Equal(t, planned, app.specStage(""), "with no description there is nothing to send")

	app.openSession(app.project.Answers[0].ID)
	tick(t, app, 1280, 820)
	next(t, app, settled)
	press(t, app, app.session.foot, "Have it done")
	until(t, app, "the plan", answered(app))
	assert.Equal(t, planned, current(app))
}

func TestAnAnswerThatCantBeAddedChangesNothing(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why is it slow?")
	broken, _ := agenttest.Script(t, "echo 'no connection' >&2; exit 1")
	app.settings = runs(broken)
	press(t, app, app.session.foot, "Add to the spec")
	until(t, app, "the failure", app.settling)
	assert.Empty(t, app.board.Parts)
	assert.Empty(t, app.failure, "trying again would send something else")
}

func TestWhatWasDecidedGoesIntoTheSpec(t *testing.T) {
	app, _, _ := toPlan(t, works)
	job := app.answer(app.session.current).Job()
	app.board.AddTo(job, part.Part{ID: "colour", Kind: part.Question, Title: "Which colour?"})
	require.NoError(t, app.board.Answer("colour", "Red"))
	app.board.Told(job)
	does(t, app, "Agree and start", fine)
	until(t, app, "the check", rested(app))
	made := app.build(job)
	made.Merged = app.now()
	app.board.Add(part.Part{Kind: part.Requirement, Title: "It tells the time", State: part.Accepted})
	app.refresh()
	tick(t, app, 1280, 820)
	require.Equal(t, keptIt, current(app))
	press(t, app, app.session.foot, "Add it to the spec…")
	require.True(t, app.forms.IsOpen())
	app.forms.Submit()
	tick(t, app, 1280, 820)
	spec := app.board.Spec("Clock")
	assert.Contains(t, spec, "Which colour?")
	assert.Contains(t, spec, "A window with orange digits")
	assert.Empty(t, app.board.ForSpec(job), "it is there now")
	assert.Nil(t, buttons(app.session.foot)["Add it to the spec…"])
	assert.Equal(t, 3, app.board.In("").Unsent(), "the agent is to hear of it")
}

func TestTheSpecScreensFit(t *testing.T) {
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "narrow": {X: 640, Y: 560}} {
		t.Run(name, func(t *testing.T) {
			app := calmSpec(t)
			fits := func() {
				t.Helper()
				for range 5 {
					tick(t, app, size.X, size.Y)
				}
				for _, each := range []*widget.Container{app.session.head, app.session.content, app.session.foot} {
					walk(each, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
						rect := child.GetWidget().Rect
						assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
					})
				}
			}
			fits()
			app.project.Agreed = true
			app.refresh()
			fits()
			for _, each := range app.board.Parts {
				each.State = part.Accepted
			}
			app.refresh()
			fits()
		})
	}
}
