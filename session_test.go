package main

import (
	stdimage "image"
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/agent/agenttest"
	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/project"
)

const (
	unclear = `{"title":"Digital clock","work":{"parts":[
		{"kind":"question","title":"Which colour?","choices":["Red","Green"]},
		{"kind":"decision","title":"It shows 24 hours","why":"Shorter","choices":["12 hours"]},
		{"kind":"step","title":"A window with digits"}]}}`
	settled = `{"title":"Digital clock","work":{"parts":[
		{"kind":"step","title":"A window with orange digits","body":"Open it and look"},
		{"kind":"step","title":"The digits follow the time"}]}}`
	explained = `{"title":"Why it is slow","sections":[{"title":"It reads every file","body":"At each start."}],"follow_ups":["What would help?"]}`
	fine      = `{"title":"Digital clock","parts":[]}`
	surprise  = `{"title":"Digital clock","parts":[{"kind":"decision","title":"It shows seconds","choices":["Leave them out"]}]}`
)

// atHome is an app as it opens, with an agent that gives a reply.
func atHome(t *testing.T, reply string) (*app, string) {
	t.Helper()
	fake, folder := agenttest.Replies(t, reply)
	app := started(t, options{settings: runs(fake), questionsPath: filepath.Join(t.TempDir(), "questions.json")})
	tick(t, app, 1280, 820)
	return app, folder
}

// writes sends something from the page on show and waits for the reply.
func writes(t *testing.T, app *app, text string) {
	t.Helper()
	if app.page == onHome {
		app.home.editor.SetText(text)
		press(t, app, app.home.container, "Send")
	} else {
		app.session.editor.SetText(text)
		press(t, app, app.session.foot, "Send")
	}
	until(t, app, "the reply", answered(app))
	tick(t, app, 1280, 820)
}

// does has the work done, and what checks it reply so. The one that builds
// is begun before the other takes its place, however quick it is.
func does(t *testing.T, app *app, label string, reply string) {
	t.Helper()
	button := buttons(app.session.foot)[label]
	require.NotNil(t, button)
	button.Click()
	event.ExecuteDeferred()
	require.NotEmpty(t, app.working)
	next(t, app, reply)
	tick(t, app, 1280, 820)
}

func current(app *app) stage { return app.stage(app.answer(app.session.current)) }

func TestTheAppOpensOnOnePlaceToWrite(t *testing.T) {
	app, _ := atHome(t, explained)
	assert.Equal(t, onHome, app.page)
	assert.Empty(t, app.home.listed, "nothing to go on with yet")
	assert.False(t, shows(app.home.content, "Continue"))
	assert.NotContains(t, app.root.Children(), widget.PreferredSizeLocateableWidget(app.strip))
	assert.NotContains(t, app.root.Children(), widget.PreferredSizeLocateableWidget(app.menus))
	app.show(onSettings)
	assert.Contains(t, app.root.Children(), widget.PreferredSizeLocateableWidget(app.strip))
	assert.True(t, app.escape())
	assert.Equal(t, onHome, app.page)
	assert.False(t, app.escape(), "there is nothing further back")
}

func TestAQuestionInTheUsersOwnWords(t *testing.T) {
	app, folder := atHome(t, explained)
	press(t, app, app.home.container, "Send")
	assert.Empty(t, app.project.Answers, "nothing written, nothing asked")
	writes(t, app, "Why does it start so slowly?")
	require.Equal(t, onSession, app.page)
	assert.Equal(t, answeredIt, current(app))
	assert.True(t, shows(app.session.content, "It reads every file"))
	assert.Equal(t, "Why it is slow", app.project.Answers[0].Title)
	assert.Contains(t, contents(t, folder, "prompt"), "Why does it start so slowly?")
	assert.NotContains(t, contents(t, folder, "arguments"), "slowly", "others can read the arguments")
	assert.Empty(t, app.board.Parts)

	press(t, app, app.session.foot, "What would help?")
	until(t, app, "the follow-up", answered(app))
	tick(t, app, 1280, 820)
	assert.Len(t, app.project.Answers[0].Turns, 2)

	press(t, app, app.session.head, "← Back")
	require.Len(t, app.home.listed, 1)
	assert.Equal(t, "Why it is slow", app.home.listed[0].title)
	assert.Equal(t, "answered", app.home.listed[0].state)
	assert.Empty(t, app.home.editor.GetText())
	app.home.listed[0].open()
	assert.Equal(t, onSession, app.page)
}

func TestAnAnswerThatCameMeanwhileIsMarked(t *testing.T) {
	app, _ := atHome(t, explained)
	app.home.editor.SetText("Why?")
	app.home.submit()
	app.show(onHome)
	assert.Equal(t, isWorking, app.home.listed[0].standing)
	until(t, app, "the reply", answered(app))
	assert.Equal(t, toReview, app.home.listed[0].standing)
	app.home.listed[0].open()
	app.show(onHome)
	assert.Equal(t, isDone, app.home.listed[0].standing, "it is read")
}

func TestAQuickQuestionTakesTheSameBox(t *testing.T) {
	app, folder := atHome(t, cause)
	app.home.editor.SetText("panic: no number")
	press(t, app, app.home.container, "Explain error")
	assert.Equal(t, "Explain error", app.home.picked.Name())
	assert.Equal(t, "panic: no number", app.home.editor.GetText(), "what is written stays")
	writes(t, app, "panic: no number")
	assert.Equal(t, "explain-error", app.home.app.questions.Find("explain-error").ID)
	assert.False(t, app.project.Answers[0].Free)
	assert.Contains(t, contents(t, folder, "prompt"), "panic: no number")
	assert.True(t, shows(app.session.content, "The cause"))
	app.back()
	assert.Nil(t, app.home.picked)
}

func TestNoReplyCanBeAskedForAgain(t *testing.T) {
	broken, _ := agenttest.Script(t, "echo 'no connection' >&2; exit 1")
	app := started(t, options{settings: runs(broken)})
	tick(t, app, 1280, 820)
	writes(t, app, "Why?")
	assert.Equal(t, noReply, current(app))
	assert.True(t, shows(app.session.content, "no connection"))
	next(t, app, explained)
	press(t, app, app.session.foot, "Ask again")
	until(t, app, "the reply", answered(app))
	assert.Equal(t, answeredIt, current(app))
}

func TestStoppingWhatIsAsked(t *testing.T) {
	slow, _ := agenttest.Script(t, "sleep 30")
	app := started(t, options{settings: runs(slow)})
	tick(t, app, 1280, 820)
	app.home.editor.SetText("Make a clock")
	press(t, app, app.home.container, "Send")
	assert.Equal(t, thinking, current(app))
	assert.True(t, shows(app.session.content, "Make a clock"))
	assert.Nil(t, buttons(app.session.foot)["Send"], "one thing at a time")
	press(t, app, app.session.foot, "Stop")
	assert.Equal(t, noReply, current(app))
}

// toPlan asks for work in an application of its own and settles it.
func toPlan(t *testing.T, script string) (*app, string, string) {
	t.Helper()
	app, source, folder := buildable(t, script)
	builder := app.settings
	app.show(onHome)
	tick(t, app, 1280, 820)
	next(t, app, settled)
	writes(t, app, "Make it digital")
	require.Equal(t, planned, current(app))
	app.settings = builder
	return app, source, folder
}

func TestDecidingOneThingAtATime(t *testing.T) {
	app, _ := atHome(t, unclear)
	writes(t, app, "Make it digital")
	require.Equal(t, deciding, current(app))
	job := app.answer(app.session.current).Job()
	assert.True(t, shows(app.session.content, "1 of 2"))
	assert.True(t, shows(app.session.content, "Which colour?"))
	assert.False(t, shows(app.session.content, "It shows 24 hours"), "one at a time")
	assert.False(t, shows(app.session.content, "A window with digits"), "no plan before it is settled")

	writes(t, app, "Orange")
	assert.True(t, shows(app.session.content, "2 of 2"))
	assert.Empty(t, app.session.editor.GetText())
	press(t, app, app.session.content, "Yes, do that")
	require.Equal(t, telling, current(app))
	assert.True(t, shows(app.session.content, "Which colour? → Orange"))
	press(t, app, app.session.content, "Change")
	require.Equal(t, deciding, current(app), "it can be changed until it is sent")
	writes(t, app, "Orange")
	if current(app) == deciding {
		press(t, app, app.session.content, "Yes, do that")
	}

	folder := next(t, app, settled)
	press(t, app, app.session.foot, "Go on")
	until(t, app, "the plan", answered(app))
	tick(t, app, 1280, 820)
	require.Equal(t, planned, current(app))
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, "Which colour? → Orange")
	assert.Contains(t, sent, "the part with the id "+job)
	assert.True(t, shows(app.session.content, "orange digits"))
	assert.Len(t, app.board.Steps(job), 2, "the earlier steps are gone")
	assert.Empty(t, app.board.Iterations(), "it is no part of the spec's iterations")
	assert.Empty(t, app.board.In("").Parts)
	assert.NotNil(t, buttons(app.session.foot)["Where is your app? ▼"], "there is nowhere to do it")

	// Saying more plans it anew, as the same work.
	next(t, app, unclear)
	writes(t, app, "And make it round")
	assert.Equal(t, job, app.answer(app.session.current).Job())
	assert.Equal(t, deciding, current(app))

	require.NoError(t, app.close())
	again := started(t, options{store: app.store})
	assert.Equal(t, onHome, again.page)
	require.Len(t, again.home.listed, 1)
	assert.Equal(t, wantsYou, again.home.listed[0].standing)
	again.home.listed[0].open()
	assert.Equal(t, deciding, current(again))
}

func TestWorkFromAskingToKeeping(t *testing.T) {
	app, source, folder := toPlan(t, works)
	builder := app.settings
	does(t, app, "Agree and start", surprise)
	job := app.answer(app.session.current).Job()
	made := app.build(job)
	require.NotNil(t, made)
	assert.NotEmpty(t, made.Tree, "a copy, unless they say otherwise")
	until(t, app, "the check", func() bool { return len(app.working) == 0 && len(app.checkDue) == 0 && app.settling() })
	tick(t, app, 1280, 820)
	assert.Equal(t, onSession, app.page, "the check takes them nowhere else")
	assert.Contains(t, contents(t, folder, "said"), "orange digits")
	require.Equal(t, reviewing, current(app))
	assert.True(t, shows(app.session.content, "It shows seconds"))

	// They want it otherwise, and it is done again and checked again.
	writes(t, app, "No seconds")
	for current(app) == reviewing { // what the app itself found, as the package
		press(t, app, app.session.content, "Keep it so")
	}
	require.Equal(t, changing, current(app))
	app.settings = builder
	does(t, app, "Have it changed", fine)
	until(t, app, "the second check", func() bool { return len(app.working) == 0 && len(app.checkDue) == 0 && app.settling() })
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "said"), "No seconds")
	require.Equal(t, reviewing, current(app), "this builder says it did so again")
	press(t, app, app.session.content, "Keep it so")
	require.Equal(t, finished, current(app))
	assert.True(t, shows(app.session.content, "Checked against what you decided"))
	state, stands := app.standing(app.answer(app.session.current))
	assert.Equal(t, "ready to review", state)
	assert.Equal(t, toReview, stands)

	press(t, app, app.session.foot, "Keep it")
	if app.window.Asking() != nil {
		app.window.Answer(true)
		tick(t, app, 1280, 820)
	}
	require.Equal(t, onKeep, app.page)
	press(t, app, app.keeping.cards, "Commit 2 files")
	until(t, app, "the commit", still(app))
	tick(t, app, 1280, 820)
	require.Empty(t, app.keeping.trouble)
	press(t, app, app.keeping.cards, "Merge into "+made.Into+"…")
	app.window.Answer(true)
	until(t, app, "the merge", still(app))
	tick(t, app, 1280, 820)
	require.Empty(t, app.keeping.trouble)
	assert.FileExists(t, filepath.Join(source, "clock.go"))
	assert.NoFileExists(t, filepath.Join(source, app.specPath()), "it wasn't about the spec")

	assert.True(t, app.escape())
	assert.Equal(t, onSession, app.page, "back to what it belongs to")
	tick(t, app, 1280, 820)
	require.Equal(t, keptIt, current(app))
	first := app.answer(app.session.current)
	listsDone(t, app, first.ID)
	assert.NotEqual(t, app.colourOf(isDone), app.colourOf(isKept), "not as an answer that was read")
	require.NoError(t, app.close())
	loaded, err := app.store.Load(app.project.ID)
	require.NoError(t, err)
	again := opened(t, options{store: app.store})
	again.use(loaded, nil)
	listsDone(t, again, first.ID)
	again.openSession(first.ID)
	assert.Equal(t, keptIt, current(again), "after the app was closed too")
	app.openSession(first.ID)
	next(t, app, explained)
	writes(t, app, "Why is it orange?")
	assert.Equal(t, answeredIt, current(app))
	listsDone(t, app, first.ID)
	app.openSession(first.ID)
	next(t, app, settled)
	writes(t, app, "Now make it ring")
	assert.Equal(t, planned, current(app))
	later := app.answer(app.session.current)
	assert.NotEqual(t, job, later.Job(), "new work")
	assert.NotEmpty(t, later.From, "in a session of its own")
	assert.Equal(t, []string{job}, app.answer(later.From).Jobs)
	app.openSession(later.From)
	assert.Equal(t, keptIt, current(app), "the first is as it was")
}

// listsDone looks for work that is kept in the list on Start.
func listsDone(t *testing.T, app *app, id string) {
	t.Helper()
	app.show(onHome)
	tick(t, app, 1280, 820)
	_, state := app.standing(app.answer(id))
	assert.Equal(t, isKept, state)
	assert.True(t, shows(app.home.content, "done"))
}

func TestTheRestIsAmongAll(t *testing.T) {
	app, _ := atHome(t, explained)
	for range continueShown + 2 {
		app.show(onHome)
		tick(t, app, 1280, 820)
		writes(t, app, "Why?")
	}
	app.show(onHome)
	tick(t, app, 1280, 820)
	assert.Len(t, app.home.listed, continueShown)
	press(t, app, app.home.content, "Show all")
	assert.Len(t, app.home.listed, continueShown+2)
}

func TestTheAgentAsksInTheMiddleOfTheWork(t *testing.T) {
	app, _, folder := toPlan(t, asksAll)
	does(t, app, "Agree and start", fine)
	until(t, app, "the first question", asked(app))
	tick(t, app, 1280, 820)
	require.Equal(t, needsYou, current(app))
	assert.True(t, shows(app.session.content, "package clock"))
	press(t, app, app.session.foot, "Allow all edits")
	until(t, app, "the agent's own question", asked(app))
	tick(t, app, 1280, 820)
	assert.Equal(t, agent.AcceptEdits, app.working[0].build.Mode)
	writes(t, app, "Both") // in their own words
	press(t, app, app.session.content, "Weekends")
	press(t, app, app.session.content, "Answer with these")
	until(t, app, "the command", asked(app))
	tick(t, app, 1280, 820)
	app.session.editor.SetText("The documents stay")
	press(t, app, app.session.foot, "No")
	until(t, app, "the end", ended(app))
	answers := contents(t, folder, "answers")
	assert.Contains(t, answers, `"Twelve or 24 hours?":"Both","Which days?":"Weekends"`)
	assert.Contains(t, answers, "The documents stay")
	assert.Contains(t, answers, `"mode":"acceptEdits"`)
}

func TestStoppingTheWork(t *testing.T) {
	app, _, _ := toPlan(t, starts+"sleep 30")
	press(t, app, app.session.foot, "Agree and start")
	assert.Equal(t, atWork, current(app))
	press(t, app, app.session.foot, "Stop")
	assert.Equal(t, stopped, current(app))
	assert.Empty(t, app.checkDue, "there is nothing to check")
	assert.NotNil(t, buttons(app.session.foot)["Go on"])
	app.removeAnswer(app.answer(app.session.current))
	assert.Nil(t, app.window.Asking(), "its work would be lost sight of")
}

func TestTheSpecIsOneToGoOnWith(t *testing.T) {
	app := begun(t)
	app.show(onHome)
	require.Len(t, app.home.listed, 1)
	assert.Equal(t, "The spec: Two clocks", app.home.listed[0].title)
	assert.Equal(t, "3 cards open", app.home.listed[0].state)
	app.home.listed[0].open()
	assert.Equal(t, onSession, app.page)
	assert.True(t, app.showsSpec())
}

func TestTheDemoGoesThroughTheScreens(t *testing.T) {
	app := started(t, options{demo: true})
	tick(t, app, 1280, 820)
	writes(t, app, "Save invoices as PDF")
	require.Equal(t, agreeing, current(app))
	press(t, app, app.session.foot, "Yes, that's it")
	require.Equal(t, deciding, current(app))
	press(t, app, app.session.content, "A4")
	press(t, app, app.session.content, "Yes, do that")
	press(t, app, app.session.foot, "Go on")
	require.Equal(t, planned, current(app))
	press(t, app, app.session.foot, "Agree and start")
	assert.Equal(t, planned, current(app), "it builds nothing")
}

func TestTheScreensFit(t *testing.T) {
	const long = "Every invoice that was made in the workshop last year and hasn't been paid for yet should be shown in a list of its own"
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "narrow": {X: 640, Y: 560}} {
		t.Run(name, func(t *testing.T) {
			fits := func(app *app, screen *calm) {
				t.Helper()
				for range 5 {
					tick(t, app, size.X, size.Y)
				}
				for _, each := range []*widget.Container{screen.head, screen.content, screen.foot} {
					walk(each, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
						rect := child.GetWidget().Rect
						assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
					})
				}
				assert.True(t, screen.foot.GetWidget().Rect.In(app.root.GetWidget().Rect), "the way on is in the window")
				read, on := screen.scroll.GetWidget().Rect, screen.foot.GetWidget().Rect
				assert.Greater(t, read.Dy(), 100, "there is room to read")
				assert.LessOrEqual(t, read.Max.Y, on.Min.Y, "nothing lies over the buttons")
				assert.Less(t, app.status.GetWidget().Rect.Min.Y-on.Max.Y, 10, "the way on is at the bottom")
			}
			app, _ := atHome(t, unclear)
			app.home.editor.SetText(long)
			app.home.submit()
			until(t, app, "the reply", answered(app))
			app.board.In(app.answer(app.session.current).Job()).Parts[0].Title = long
			app.answer(app.session.current).Title = long
			app.refresh()
			fits(app, &app.session.calm)
			app.show(onHome)
			fits(app, &app.home.calm)
			assert.InDelta(t, size.X/2, app.home.head.GetWidget().Rect.Min.X+app.home.head.GetWidget().Rect.Dx()/2, 2, "in the middle")
		})
	}
}

func TestAnotherProjectBeginsAtHome(t *testing.T) {
	slow, _ := agenttest.Script(t, "sleep 30")
	app := started(t, options{settings: runs(slow), store: project.Store{Folder: t.TempDir()}})
	app.home.editor.SetText("Why?")
	app.home.submit()
	require.Equal(t, onSession, app.page)
	assert.False(t, app.newProject(), "the reply would be lost")
	app.stopSession(app.answer(app.session.current))
	assert.True(t, app.newProject())
	assert.Equal(t, onHome, app.page)
	assert.Empty(t, app.project.Answers)
	assert.Empty(t, app.session.current)
}

func TestTheReviewIsAPartOfTheSession(t *testing.T) {
	app, _, _ := toPlan(t, works)
	does(t, app, "Agree and start", surprise)
	until(t, app, "the check", func() bool { return len(app.working) == 0 && len(app.checkDue) == 0 && app.settling() })
	job := app.answer(app.session.current).Job()
	app.showReview(job)
	assert.Equal(t, part.Review(job), app.specify.scope)
	tick(t, app, 1280, 820)
	press(t, app, app.strip, "← Digital clock")
	assert.Equal(t, onSession, app.page)
}

func TestNothingToDoIsAnAnswer(t *testing.T) {
	app, _ := atHome(t, `{"title":"Subject","work":{"parts":[{"kind":"note","title":"It does so already","body":"In send.go."}]}}`)
	writes(t, app, "Put the number in the subject")
	assert.Equal(t, answeredIt, current(app))
	assert.True(t, shows(app.session.content, "It does so already"))
	assert.Empty(t, app.board.Parts)
}

func TestWhatTheAgentWantsKnownIsShown(t *testing.T) {
	app, _ := atHome(t, `{"title":"Subject","work":{"parts":[{"kind":"note","title":"It does so already"},{"kind":"step","title":"One waits"},{"kind":"risk","title":"It may be forgotten"}]}}`)
	writes(t, app, "Put the number in the subject")
	assert.Equal(t, planned, current(app))
	assert.True(t, shows(app.session.content, "It does so already"))
	assert.True(t, shows(app.session.content, "Mind this: It may be forgotten"))
}

func TestAChangeToSomethingIsAskedAbout(t *testing.T) {
	app, _ := atHome(t, settled)
	writes(t, app, "Make it digital")
	step := app.board.Steps(app.answer(app.session.current).Job())[0]
	step.Proposal = &part.Proposal{Version: &part.Version{Title: "A window with red digits"}}
	app.refresh()
	tick(t, app, 1280, 820)
	require.Equal(t, deciding, current(app))
	assert.True(t, shows(app.session.content, "It says now"))
	assert.True(t, shows(app.session.content, "A window with orange digits"))
	press(t, app, app.session.foot, "Accept change")
	assert.Equal(t, "A window with red digits", step.Title)
	assert.Equal(t, planned, current(app))
}

func TestWhatRunsIsBesideStop(t *testing.T) {
	app, _, folder := toPlan(t, `folder=$(dirname "$0")
printf '%s\n' "$@" > "$folder/arguments"
read begin; read settings; read said
echo '{"type":"control_response","response":{"subtype":"success","request_id":"settings","response":{"applied":{"model":"claude-opus-5-6","effort":"medium"}}}}'
echo '{"type":"system","subtype":"init","model":"claude-opus-5-6","permissionMode":"default"}'
sleep 30`)
	press(t, app, app.session.foot, "Agree and start")
	until(t, app, "the model", func() bool { return app.build(app.answer(app.session.current).Job()).Begun })
	tick(t, app, 1280, 820)
	shown := buttons(app.session.foot)
	for _, each := range []string{"Stop", "Mode: Manual ▼", "Model: Opus 5.6 ▼", "Effort: medium ▼"} {
		assert.NotNil(t, shown[each], each)
	}
	app.effortItems()[3].Run()
	app.modelItems()[3].Run()
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(app.session.foot)["Effort: medium ▼"], "what runs goes on as it began")
	press(t, app, app.session.foot, "Stop")
	press(t, app, app.session.foot, "Go on")
	until(t, app, "it to begin", func() bool { return len(app.working) > 0 && app.working[0].runs.Model == "claude-opus-5-6" })
	assert.Contains(t, contents(t, folder, "arguments"), "--model\nsonnet\n--effort\nhigh\n")
}

func TestWhileItOnlyReads(t *testing.T) {
	slow, _ := agenttest.Script(t, `echo '{"type":"system","subtype":"init","model":"claude-opus-5-6"}'; sleep 30`)
	app := started(t, options{settings: runs(slow)})
	tick(t, app, 1280, 820)
	app.home.editor.SetText("Why?")
	press(t, app, app.home.container, "Send")
	id := app.session.current
	until(t, app, "the model", func() bool { return app.answering[id].runs.Model != "" })
	tick(t, app, 1280, 820)
	shown := buttons(app.session.foot)
	for _, each := range []string{"Stop", "Mode: only reads", "Model: Opus 5.6 ▼", "Effort: its default ▼"} {
		assert.NotNil(t, shown[each], each)
	}
	app.stopSession(app.answer(id))
}

func TestWhatWillRunIsBesideSend(t *testing.T) {
	fake, folder := agenttest.Script(t, `echo '{"type":"system","subtype":"init","model":"claude-opus-5-6"}'`+"\n"+agenttest.Lines(t, agenttest.Result(explained)))
	app := started(t, options{settings: runs(fake)})
	tick(t, app, 1280, 820)
	shown := buttons(app.home.container)
	for _, each := range []string{"Send", "Mode: Manual ▼", "Model: its default ▼", "Effort: its default ▼"} {
		assert.NotNil(t, shown[each], each)
	}
	app.home.editor.SetText("Why?")
	app.effortItems()[3].Run()
	app.modeItems(nil)[1].Run()
	tick(t, app, 1280, 820)
	assert.Equal(t, "Why?", app.home.editor.GetText(), "what is written stays")
	assert.NotNil(t, buttons(app.home.container)["Effort: high ▼"])
	assert.NotNil(t, buttons(app.home.container)["Mode: Accept edits ▼"])
	writes(t, app, "Why?")
	assert.Contains(t, contents(t, folder, "arguments"), "--effort\nhigh\n")
	app.back()
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(app.home.container)["Model: Opus 5.6 ▼"], "the default is known now")
}

func TestWhatGoesAlongIsBesideSend(t *testing.T) {
	app, folder := browsing(t, explained)
	weather := filepath.Join(app.project.Folder, "weather.md")
	require.NoError(t, os.WriteFile(weather, []byte("# Weather\n\nRain and frost stop the tractor."), 0o600))
	app.project.HideBeside = true // it tells the same
	app.show(onHome)
	tick(t, app, 1280, 820)
	require.NotNil(t, buttons(app.home.container)["With: your code ▼"])
	app.home.editor.SetText("The tractor fails in frost and rain")
	app.focusSoon(app.home.editor)
	until(t, app, "the pick", func() bool { return app.home.goes.label() == "With: your code, 1 document ▼" })
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(app.home.container)["With: your code, 1 document ▼"], "told as it is written")
	assert.True(t, app.home.editor.IsFocused(), "still writing")
	app.refresh()
	tick(t, app, 1280, 820)
	assert.True(t, app.home.editor.IsFocused(), "nor does anything else take it away")

	toggle := func(name string) {
		t.Helper()
		for _, each := range app.home.goes.items() {
			if each.Name == name {
				each.Run()
				tick(t, app, 1280, 820)
				return
			}
		}
		require.Fail(t, "no item "+name)
	}
	toggle("✓ weather.md · picked for you")
	toggle("✓ " + app.home.goes.offers[0].label)
	assert.NotNil(t, buttons(app.home.container)["With: only your words ▼"])
	app.show(onSettings)
	app.show(onHome)
	app.home.editor.SetText("The tractor fails in frost and rain again")
	for range 3 {
		tick(t, app, 1280, 820)
	}
	assert.NotNil(t, buttons(app.home.container)["With: only your words ▼"], "left out stays out")

	notes := filepath.Join(t.TempDir(), "notes.md")
	require.NoError(t, os.WriteFile(notes, []byte("Barley too"), 0o600))
	require.NoError(t, app.home.goes.take(material.OfFile(notes)))
	require.Error(t, app.home.goes.take(material.OfFile(notes+".gone")))
	toggle("Read the whole prompt…")
	assert.Contains(t, app.reader.shown.text, "Barley too")
	assert.Contains(t, app.reader.shown.text, "in frost and rain again")
	app.reader.close()
	writes(t, app, "The tractor fails in frost and rain again")
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, "Barley too")
	assert.NotContains(t, sent, "stop the tractor")
	assert.NotContains(t, contents(t, folder, "arguments"), "Read,Grep", "the code was left out")
	app.back()
	tick(t, app, 1280, 820)
	assert.NotContains(t, app.home.goes.label(), "only your words", "each begins anew")
}

func TestSentAtOnceItIsPickedForAllTheSame(t *testing.T) {
	app, folder := browsing(t, explained)
	require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, "weather.md"), []byte("# Weather\n\nRain and frost stop the tractor."), 0o600))
	app.show(onHome)
	until(t, app, "the documents", func() bool { return len(app.library.sources) == 2 })
	app.home.editor.SetText("The tractor fails in frost and rain")
	app.home.submit()
	until(t, app, "the reply", answered(app))
	assert.Contains(t, contents(t, folder, "prompt"), "stop the tractor")
}

func TestAnyQuickQuestionUsesTheBoxOnStart(t *testing.T) {
	app, _ := atHome(t, cause)
	app.askQuestion(app.questions.Find("explain-error"))
	assert.False(t, app.box.isOpen(), "there is a box already")
	assert.Equal(t, "explain-error", app.home.picked.ID)
}

func TestAPlanIsTheWholeAgreement(t *testing.T) {
	app, _ := atHome(t, unclear)
	writes(t, app, "Make it digital")
	writes(t, app, "Orange")
	press(t, app, app.session.content, "Yes, do that")
	next(t, app, settled)
	press(t, app, app.session.foot, "Go on")
	until(t, app, "the plan", answered(app))
	tick(t, app, 1280, 820)
	require.Equal(t, planned, current(app))
	job := app.answer(app.session.current).Job()
	for _, each := range []string{"You decided", "Which colour? → Orange", "It shows 24 hours", "Claude will", "orange digits"} {
		assert.True(t, shows(app.session.content, each), each)
	}

	press(t, app, app.session.content, "Change")
	require.Equal(t, deciding, current(app))
	assert.Empty(t, app.board.Steps(job), "they followed from the answer")
	app.steps.Undo()
	app.refresh()
	assert.Equal(t, planned, current(app), "and it can be taken back")
	require.NoError(t, app.board.Rethink(app.board.DecidedIn(job)[1].ID))
	app.refresh()
	tick(t, app, 1280, 820)
	press(t, app, app.session.content, "Yes, do that")
	assert.Equal(t, telling, current(app), "it is planned again before anything starts")
}
