package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
)

// workLimit is how many pieces of work go on at once: each is an agent of its
// own, and asks for the user's attention.
const workLimit = 4

// at is the work under way on an iteration or a job; nil for none.
func (app *app) at(id string) *working {
	for _, each := range app.working {
		if each.build.Iteration == id {
			return each
		}
	}
	return nil
}

// askedBy is the work under way that asked something; nil when it no longer
// waits.
func (app *app) askedBy(asked *waiting) *working {
	for _, each := range app.working {
		if slices.Contains(each.waiting, asked) {
			return each
		}
	}
	return nil
}

// inPlace says work goes on in the application's own folder, but for that on
// an iteration or a job. Two there would write in each other's files.
func (app *app) inPlace(but string) bool {
	return slices.ContainsFunc(app.working, func(each *working) bool { return each.build.Tree == "" && each.build.Iteration != but })
}

// workingInPlace is why something else can't be done in that folder.
const workingInPlace = "Claude is at work on something else in your app's own folder: wait for it, or stop it"

// working is a build under way.
type working struct {
	build   *build.Build
	session *agent.Session
	started time.Time
	// doing is the last thing the agent set out to do.
	doing string
	// looks are the files and searches it has yet to see the result of, by
	// what it does.
	looks map[string]*agent.Look
	// runs is the model and the effort it runs with, as far as is known.
	runs agent.Running
	// waiting is what the agent has asked and waits for, the first first.
	waiting []*waiting
}

// waiting is something asked: a permission, or questions with the answers
// given so far.
type waiting struct {
	permission *agent.Permission
	questions  *agent.Questions
	answers    []string
	// picked are the options on for a question that takes several.
	picked map[string]bool
	// build is where it was left, for a question of work that was stopped.
	build *build.Build
}

// left is a question a build was stopped at, for the user to answer still; nil
// for none. The agent is told once it goes on.
func (app *app) left(made *build.Build) *waiting {
	if made == nil || made.Ended || made.Removed || len(made.Open) == 0 || app.building(made.Iteration) {
		return nil
	}
	open := made.Open[0]
	if app.asksStill[open] == nil {
		// Kept, for what is picked in it.
		app.asksStill[open] = &waiting{build: made, questions: &agent.Questions{ID: open.ID, List: open.List}, answers: slices.Clone(open.Answers), picked: map[string]bool{}}
	}
	return app.asksStill[open]
}

// firstAsked is what the user is asked first in work, under way or stopped; nil
// for nothing.
func (app *app) firstAsked(id string) *waiting {
	if working := app.at(id); working != nil {
		if len(working.waiting) == 0 {
			return nil
		}
		return working.waiting[0]
	}
	return app.left(app.build(id))
}

// chosen are the options picked for a question that takes several.
func (waiting *waiting) chosen(shown agent.Question) string {
	var picked []string
	for _, option := range shown.Options {
		if waiting.picked[option.Label] {
			picked = append(picked, option.Label)
		}
	}
	return strings.Join(picked, ", ")
}

func (waiting *waiting) id() string {
	if waiting.permission != nil {
		return waiting.permission.ID
	}
	return waiting.questions.ID
}

// build is an iteration's; nil when it has none.
func (app *app) build(id string) *build.Build {
	for _, each := range app.project.Builds {
		if each.Iteration == id {
			return each
		}
	}
	return nil
}

// mode is how much the agent does without asking, for a new build.
func (app *app) mode() string {
	if app.project.Mode == "" {
		return agent.Manual
	}
	return app.project.Mode
}

// buildLabel says how far an iteration's build is.
func (app *app) buildLabel(id string) string {
	made, working := app.build(id), app.at(id)
	switch {
	case made == nil:
		return "Build it…"
	case app.left(made) != nil:
		return "The build · needs you"
	case working == nil:
		if made.Ended {
			if app.approved(made) {
				return "✓ Built"
			}
			return "The build"
		}
		return "The build · stopped"
	case len(working.waiting) > 0:
		return "The build · needs you"
	}
	return "The build · working"
}

// canBuild says why a build can't go on now, or "".
func (app *app) canBuild(id string) string {
	switch {
	case app.demo:
		return "The demo builds nothing"
	case app.building(id):
		return "The agent is at work on this already"
	case len(app.working) >= workLimit:
		return fmt.Sprintf("Claude is at work on %d things: wait for one, or stop one", workLimit)
	case app.build(id) != nil && app.build(id).Tree == "" && app.inPlace(id):
		return workingInPlace
	case app.asking != nil && app.asking.scope == id:
		return "A round on the plan is on its way: wait for it"
	case app.checking(id):
		return "The work is being checked: wait for it"
	case app.keeping.doing != nil:
		return "Wait: " + app.keeping.doing.what
	case app.build(id) != nil && app.build(id).Removed:
		return "The work is merged and its copy removed: plan another iteration for more"
	case !app.board.Planned(id):
		return "The plan isn't settled: settle it, and send its round"
	}
	return ""
}

// startBuild begins an iteration's build, in a copy or in the application's
// own folder.
func (app *app) startBuild(id string, copied bool) {
	if problem := app.canBuild(id); problem != "" {
		app.window.Notices.Notify(problem)
		return
	}
	if !copied && app.inPlace(id) {
		app.window.Notices.Notify(workingInPlace)
		return
	}
	state := build.Look(app.project.Folder)
	if app.project.Folder == "" || state.Head == "" || app.build(id) != nil {
		app.works.look()
		app.refresh()
		return
	}
	documents, err := app.withDocuments("", app.goesFor(id).Materials)
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	made := &build.Build{
		Iteration: id, Source: app.project.Folder, Folder: app.project.Folder, Base: state.Head,
		Mode: app.mode(), Session: sessionID(), Started: app.now(), Account: app.agent().Folder(), Into: state.Branch,
	}
	if copied {
		tree, inside, branch, err := build.Copy(app.project.Folder, cutName(folderName(app.board.Find(id).Title)))
		if err != nil {
			app.window.Notices.Notify(sentence(err.Error()))
			return
		}
		made.Tree, made.Folder, made.Branch = tree, inside, branch
	} else {
		pending, err := build.Pending(made.Folder)
		if err != nil {
			app.window.Notices.Notify(sentence(err.Error()))
			return
		}
		for _, each := range pending {
			made.Mine = append(made.Mine, each.Path)
		}
	}
	app.project.Builds = append(app.project.Builds, made)
	app.work(made, prompt.Build(app.toldToBuild(id), id)+documents, app.goesFor(id).Materials)
}

// cutName keeps a name of a folder short.
func cutName(name string) string {
	if letters := []rune(name); len(letters) > 32 {
		name = strings.Trim(string(letters[:32]), "-")
	}
	return name
}

// sessionID is a name for a conversation, as the agent wants them.
func sessionID() string {
	var bytes [16]byte
	_, _ = rand.Read(bytes[:]) // it never fails: it ends the program instead
	bytes[6], bytes[8] = bytes[6]&0x0f|0x40, bytes[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:])
}

// toldToBuild is the project as the builder is told of it: with what was
// said of the work before.
func (app *app) toldToBuild(id string) prompt.Project {
	return leaveOut(app.toldIn(part.Review(id)), app.goesFor(id))
}

// goOn goes on with a build, with something said or from where it stopped.
// False says it wasn't taken.
func (app *app) goOn(made *build.Build, said string) bool {
	switch {
	case said == "" && made.Settling():
		return app.tell(made, prompt.Settle(made.Into, nil), "Go on")
	case said == "":
		return app.tell(made, "", "Go on")
	}
	return app.tell(made, said, said)
}

// tell goes on with a build with something said, shown in the log in its own
// words.
func (app *app) tell(made *build.Build, said string, shown string) bool {
	if problem := app.canBuild(made.Iteration); problem != "" {
		app.window.Notices.Notify(problem)
		return false
	}
	account := app.agent().Folder()
	moved := made.Begun && made.Account != "" && made.Account != account
	due := app.due(made.Iteration, made.Given)
	if moved || !made.Begun {
		due = app.goesFor(made.Iteration).Materials // it begins anew
	}
	documents, err := app.withDocuments("", due)
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return false
	}
	if moved {
		// The conversation is kept in the other account, where this one
		// can't reach it.
		made.Session, made.Begun = sessionID(), false
	}
	made.Account = account
	text := prompt.GoOn(app.toldToBuild(made.Iteration), made.Iteration, said)
	if !made.Begun {
		text = prompt.Build(app.toldToBuild(made.Iteration), made.Iteration)
		if said != "" || made.Worked() {
			text = prompt.TakeOver(app.toldToBuild(made.Iteration), made.Iteration, said)
		}
	}
	if moved {
		shown += "\n(With the account in " + shortPath(account) + ": it begins a new conversation, told the plan and shown the files.)"
	}
	made.Add(build.Entry{Kind: build.You, Text: shown, When: app.now()})
	return app.work(made, text+documents, due)
}

func (app *app) work(made *build.Build, said string, documents []material.Material) bool {
	made.Ended, made.Open = false, nil
	if answer := app.answerOf(made.Iteration); answer != nil {
		answer.Discarded = false
	}
	// They were for the work as it was.
	made.Approved, made.Kept, made.Committed, made.Merged = time.Time{}, "", time.Time{}, time.Time{}
	if app.keeping.iteration == made.Iteration {
		app.keeping.reset()
	}
	settings := app.agent()
	session, err := agent.Begin(settings, agent.Work{
		Folder: made.Folder, Mode: made.Mode, Session: made.Session, Resume: made.Begun, Rules: prompt.BuildRules, Said: prompt.Aim(said, app.writtenAim(made.Iteration)),
		Limits: app.limits(made), Reads: app.reads(made),
	})
	if err != nil {
		made.Add(build.Entry{Kind: build.Problem, Text: app.explain(err), When: app.now()})
		app.refresh()
		return false
	}
	for _, each := range documents {
		if !slices.ContainsFunc(made.Given, each.Same) {
			made.Given = append(made.Given, each)
		}
	}
	app.working = append(app.working, &working{looks: map[string]*agent.Look{}, build: made, session: session, started: app.now(), runs: agent.Running{Model: settings.Model, Effort: settings.Effort}})
	app.works.toEnd()
	app.refresh()
	return true
}

// pollBuild takes what the agents at work have reported.
func (app *app) pollBuild() {
	changed := false
	for _, each := range slices.Clone(app.working) {
		changed = app.takeSteps(each) || changed
	}
	if changed {
		app.refresh()
	} else {
		app.works.showProgress()
	}
}

// takeSteps takes what one has reported; true when that shows.
func (app *app) takeSteps(working *working) bool {
	shows := false
	for slices.Contains(app.working, working) {
		select {
		case step, open := <-working.session.Steps:
			if !open {
				step = agent.Step{Err: fmt.Errorf("the agent stopped without ending its work")}
			}
			app.takeStep(working, step)
			// What it says and does shows only where it is watched.
			said := step.Says != "" || step.Did != nil || step.Ended != nil
			shows = shows || !said || app.watching(working.build.Iteration)
			continue
		default:
		}
		break
	}
	return shows
}

func (app *app) takeStep(working *working, step agent.Step) {
	made, now := working.build, app.now()
	toEnd := func() {
		if app.works.iteration == made.Iteration {
			app.works.toEnd()
		}
	}
	needs := func(what string) {
		if !app.watching(made.Iteration) {
			app.window.Notices.Notify("Claude needs you, on " + cut(app.board.ScopeName(made.Iteration), 40) + ": " + what)
		}
		toEnd()
	}
	switch {
	case step.Mode != "":
		// It is told first of all, so the conversation is there to resume.
		made.Mode, made.Begun = step.Mode, true
	case step.Runs != nil:
		working.runs = *step.Runs
	case step.Refused != "":
		app.window.Notices.Notify("The mode stays as it was: " + step.Refused)
	case step.Says != "":
		made.Add(build.Entry{Kind: build.Says, Text: step.Says, When: now})
		toEnd()
	case step.Did != nil:
		working.doing = step.Did.Short
		if step.Did.Look != nil {
			working.looks[step.Did.ID] = step.Did.Look
		}
		made.Add(build.Entry{Kind: build.Did, ID: step.Did.ID, Ran: step.Did.Ran, Skill: step.Did.Skill, Text: step.Did.Short, Detail: step.Did.Detail, When: now})
		toEnd()
	case step.Ended != nil:
		made.End(step.Ended.ID, step.Ended.Failed, step.Ended.Text)
		if look := working.looks[step.Ended.ID]; look != nil && !step.Ended.Failed {
			made.Looked = made.Looked.Add(lookIn(made.Folder, *look))
		}
		delete(working.looks, step.Ended.ID)
		working.doing = ""
	case step.Passed != "":
		for index := range slices.Backward(made.Log) {
			if made.Log[index].ID == step.Passed {
				made.Log[index].Passed = true
				break
			}
		}
	case step.Asks != nil:
		working.waiting = append(working.waiting, &waiting{permission: step.Asks})
		needs(step.Asks.Short)
	case step.Wonders != nil:
		made.Open = append(made.Open, &build.Open{ID: step.Wonders.ID, List: step.Wonders.List})
		working.waiting = append(working.waiting, &waiting{questions: step.Wonders, picked: map[string]bool{}})
		needs(step.Wonders.List[0].Text)
	case step.Withdrawn != "":
		working.waiting = slices.DeleteFunc(working.waiting, func(each *waiting) bool { return each.id() == step.Withdrawn })
		made.Settled(step.Withdrawn)
	case step.Done, step.Err != nil:
		app.dropWork(working)
		if made.Ended = step.Done; step.Done {
			made.Open = nil
			app.keepForLater(made.Iteration, made.LastSaid())
		}
		if step.Err != nil {
			working.session.Stop()
			made.Add(build.Entry{Kind: build.Problem, Text: app.explain(step.Err), When: now})
		}
		toEnd()
		if app.works.iteration == made.Iteration {
			app.works.look()
		}
		app.examine(made.Iteration)
		if !app.watching(made.Iteration) {
			app.window.Notices.Notify("The work ended: " + app.board.ScopeName(made.Iteration))
		}
		app.workEnded(made)
	}
}

// dropWork takes work off the list of what is under way.
func (app *app) dropWork(ended *working) {
	app.working = slices.DeleteFunc(slices.Clone(app.working), func(each *working) bool { return each == ended })
}

// answered takes what was asked first off the list.
func (working *working) answered(asked *waiting) bool {
	before := len(working.waiting)
	working.waiting = slices.DeleteFunc(working.waiting, func(each *waiting) bool { return each == asked })
	return len(working.waiting) < before
}

// askedInWork is the source of what the agent asked while it built.
const askedInWork = "Asked while building"

// allow lets the agent do what it asked for, once or for the session.
func (app *app) allow(asked *waiting, lasting bool) {
	working := app.askedBy(asked)
	if working == nil || !working.answered(asked) {
		return
	}
	working.session.Allow(asked.permission, lasting)
	text := "Allowed: " + asked.permission.Short
	if lasting {
		text = "Allowed from now on in this turn: " + strings.Join(asked.permission.Lasting, ", ")
	}
	working.build.Add(build.Entry{Kind: build.You, Text: text, When: app.now(), Within: true})
	app.refresh()
}

// refuse says no to it, with the reason if there is one.
func (app *app) refuse(asked *waiting, why string) {
	working := app.askedBy(asked)
	if working == nil || !working.answered(asked) {
		return
	}
	working.session.Refuse(asked.permission, why)
	text := "Refused: " + asked.permission.Short
	if why != "" {
		text += "\n" + why
	}
	working.build.Add(build.Entry{Kind: build.You, Text: text, When: app.now(), Within: true})
	app.refresh()
}

// answerNext answers the first question not answered yet. Once all are, the
// agent gets them, and they are in the plan as what the user decided.
func (app *app) answerNext(asked *waiting, answer string) {
	working, made := app.askedBy(asked), asked.build
	if working != nil {
		made = working.build
	}
	if answer = strings.TrimSpace(answer); answer == "" || made == nil || working == nil && app.left(made) != asked {
		return
	}
	last := len(asked.answers)+1 == len(asked.questions.List)
	if working == nil && last {
		if problem := app.canBuild(made.Iteration); problem != "" {
			app.window.Notices.Notify(problem) // asked still
			return
		}
	}
	asked.answers = append(asked.answers, answer)
	clear(asked.picked)
	if open := made.Asked(asked.id()); open != nil {
		open.Answers = slices.Clone(asked.answers)
	}
	if !last {
		app.refresh()
		return
	}
	made.Settled(asked.id())
	if working != nil {
		working.answered(asked)
		working.session.Answer(asked.questions, asked.answers)
	}
	var said []string
	for index, each := range asked.questions.List {
		var choices []string
		for _, option := range each.Options {
			choices = append(choices, option.Label)
		}
		app.board.AddTo(made.Iteration, part.Part{
			Kind: part.Question, Title: each.Text, Choices: choices, State: part.Answered, Outcome: asked.answers[index],
			Source: askedInWork, When: app.now(),
		})
		said = append(said, each.Text+"\n"+asked.answers[index])
		if working != nil {
			made.Add(build.Entry{Kind: build.You, Text: said[index], When: app.now(), Within: true})
		}
	}
	// Undone, it would be gone from the plan while the agent goes by it.
	app.steps.Clear()
	if working == nil {
		app.tell(made, "You asked me this before you were stopped, and I answer now. Go on from where you were.\n\n"+strings.Join(said, "\n\n"), strings.Join(said, "\n\n"))
	}
	app.refresh()
}

// setMode chooses how much the agent does without asking: at once in a
// build under way, and for those to come.
func (app *app) setMode(made *build.Build, mode string) {
	app.project.Mode = mode
	switch {
	case made == nil:
	case app.building(made.Iteration):
		app.at(made.Iteration).session.SetMode(mode) // told once it has
	default:
		made.Mode = mode
	}
	app.refresh()
}

// stopBuild stops the work on an iteration or a job. What is done stays.
func (app *app) stopBuild(id string, why string) {
	if made := app.build(id); made != nil {
		made.Open = nil // they chose to stop it there
	}
	if found := app.at(id); found != nil {
		app.stopWork([]*working{found}, why)
	}
}

// stopAll stops all work under way.
func (app *app) stopAll(why string) { app.stopWork(app.working, why) }

func (app *app) stopWork(stopped []*working, why string) {
	for _, each := range stopped {
		app.dropWork(each)
		each.session.Stop()
	}
	// Their programs must be gone before the files are looked at, or the app
	// ends.
	timeout, cancel := context.WithTimeout(context.Background(), closeWait)
	defer cancel()
	for _, each := range stopped {
		each.build.Add(build.Entry{Kind: build.Problem, Text: why, When: app.now()})
		each.wait(timeout.Done())
	}
}

// wait takes what is still reported until the program is gone.
func (working *working) wait(timeout <-chan struct{}) {
	for {
		select {
		case _, open := <-working.session.Steps:
			if !open {
				return
			}
		case <-timeout:
			return
		}
	}
}
