package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/sample"
)

// stage is where something asked stands, and so what its screen shows: one
// thing at a time.
type stage int

const (
	// thinking waits for a reply, and noReply got none.
	thinking stage = iota
	noReply
	// answeredIt shows an answer.
	answeredIt
	// dividing asks whether what was asked for is part of the work there is.
	dividing
	// agreeing shows what the agent takes the work to mean, before anything
	// rests on it, and unbegun is a spec or a plan with nothing in it yet.
	agreeing
	unbegun
	// deciding asks the user something the work needs to know, telling shows
	// what they decided before it goes back, and planned what will be done.
	deciding
	telling
	planned
	// atWork is being done, and needsYou waits for a yes or an answer
	// meanwhile. stopped ended before it was done.
	atWork
	needsYou
	stopped
	// checking looks for what was decided without the user, reviewing asks
	// about it, and changing is what they want otherwise.
	checking
	reviewing
	changing
	// finished waits to be kept, and keptIt is.
	finished
	keptIt
	// exploringIt has ways on with an idea.
	exploringIt
)

// stage finds where an answer stands.
func (app *app) stage(answer *question.Answer) stage {
	switch {
	case app.answering[answer.ID] != nil:
		return thinking
	case answer.Held != nil:
		return dividing
	case answer.Waiting():
		return noReply
	case answer.Idea:
		return exploringIt
	}
	job := answer.Job()
	if app.board.Find(job) == nil || !answer.Last().Work && answer.Last().Led == "" && !app.onWork(answer) {
		return answeredIt
	}
	made := app.build(job)
	if made == nil {
		return app.planStage(job)
	}
	review := part.Review(job)
	switch {
	case app.building(job):
		if len(app.at(job).waiting) > 0 {
			return needsYou
		}
		return atWork
	case kept(made):
		return keptIt
	case slices.Contains(app.checkDue, job) || app.checking(job):
		return checking
	case app.left(made) != nil:
		return needsYou
	case !made.Ended:
		return stopped
	case len(app.toSettle(review)) > 0:
		return reviewing
	case len(app.toCarryOut(made)) > 0:
		return changing
	}
	return finished
}

// onWork says a session is at its work rather than at an answer given beside it:
// as chosen in the one on show, and otherwise by which of them came last.
func (app *app) onWork(answer *question.Answer) bool {
	if app.page == onHome || app.session.current != answer.ID {
		return app.workLast(answer)
	}
	return app.session.onWork
}

// workLast says something came of a session's work, or it was kept, after what was
// last asked in it.
func (app *app) workLast(answer *question.Answer) bool {
	made := app.build(answer.Job())
	if made == nil {
		return false
	}
	last := made.Started
	if count := len(made.Log); count > 0 {
		last = made.Log[count-1].When
	}
	for _, each := range []time.Time{made.Committed, made.Merged} {
		if each.After(last) {
			last = each
		}
	}
	return last.After(answer.Last().When)
}

// planStage is where work stands before it is begun.
func (app *app) planStage(job string) stage {
	found, steps := app.board.Find(job), len(app.board.Steps(job))
	asked := slices.ContainsFunc(app.board.Undecided(job), func(each *part.Part) bool { return each.ID == app.session.asksFirst })
	if !asked && found.Meaning != "" && !found.Agreed && (steps == 0 || len(app.board.Undecided(job)) > 0) {
		return agreeing // a plan with nothing to ask says it itself
	}
	if len(app.board.Undecided(job)) > 0 {
		return deciding
	}
	news := slices.ContainsFunc(app.board.JustDecided(job), func(each *part.Part) bool { return !each.AsProposed() })
	if news || steps == 0 {
		return telling
	}
	return planned
}

// toSettle are the parts found in work that wait for the user.
func (app *app) toSettle(review string) []*part.Part {
	return slices.DeleteFunc(slices.Clone(app.board.In(review).Parts), func(each *part.Part) bool {
		return !each.Asks() || each.Kind == part.Note
	})
}

// standing is how a session is told of in the list: in words, and as what
// kind of attention it wants.
type standing int

const (
	wantsYou standing = iota
	isWorking
	toReview
	isDone
	// isKept is work done and where it is to be.
	isKept
)

func (app *app) standing(answer *question.Answer) (string, standing) {
	switch app.stage(answer) {
	case thinking, atWork, checking:
		return "working", isWorking
	case noReply:
		return "got no reply", wantsYou
	case dividing:
		return "asks if this is the same work", wantsYou
	case agreeing:
		return "asks if it understood you", wantsYou
	case deciding, needsYou, reviewing:
		return "has a question for you", wantsYou
	case telling, planned, changing:
		return "ready to go on", wantsYou
	case stopped:
		return "stopped", wantsYou
	case finished:
		if made := app.build(answer.Job()); app.approved(made) {
			return "ready to keep", toReview
		}
		return "ready to review", toReview
	case keptIt:
		return "done", isKept
	case exploringIt:
		if app.unseen[answer.ID] {
			return "Claude replied", toReview
		}
		return "an idea", isDone
	}
	if app.unseen[answer.ID] {
		return "answered", toReview
	}
	if kept(app.build(answer.Job())) {
		return "done", isKept // whatever was asked since
	}
	return "answered", isDone
}

// entry is a line of the list of what can be continued.
type entry struct {
	title    string
	state    string
	standing standing
	when     time.Time
	open     func()
	// answer is the session it is of; nil for the spec.
	answer *question.Answer
}

// gone says it was discarded.
func (shown entry) gone() bool { return shown.answer != nil && shown.answer.Discarded }

// entries are what can be continued: what wants the user first, and then
// the last touched.
func (app *app) entries() []entry {
	made := app.sessionEntries(false)
	if spec, ok := app.specEntry(); ok {
		made = append(made, spec)
	}
	slices.SortStableFunc(made, func(first entry, second entry) int {
		if first.standing != second.standing && min(first.standing, second.standing) == wantsYou {
			return int(first.standing) - int(second.standing)
		}
		return second.when.Compare(first.when)
	})
	return made
}

// sessionEntries are the sessions as lines: those discarded, or all but those.
func (app *app) sessionEntries(discarded bool) []entry {
	var made []entry
	for _, each := range app.project.Answers {
		if each.Discarded != discarded {
			continue
		}
		state, stands := app.standing(each)
		if discarded {
			state, stands = "discarded", isDone
		}
		made = append(made, entry{
			title: each.Title, state: state, standing: stands, when: each.Touched(), answer: each,
			open: func() { app.openSession(each.ID) },
		})
	}
	return made
}

// atWorkOn says the agent is at something of a session.
func (app *app) atWorkOn(answer *question.Answer) bool {
	if app.answering[answer.ID] != nil {
		return true
	}
	return slices.ContainsFunc(answer.Jobs, func(job string) bool {
		return app.building(job) || app.checking(job) || slices.Contains(app.checkDue, job)
	})
}

// discard takes a session out of sight. All of it is kept, its work too.
func (app *app) discard(answer *question.Answer) {
	if app.atWorkOn(answer) {
		app.window.Notices.Notify("Claude is at work on it: stop it first")
		return
	}
	answer.Discarded = true
	delete(app.unseen, answer.ID)
	app.window.Notices.Notify("Discarded. It is kept under Discarded, at the end of the list on Start")
	if app.page == onSession && app.session.current == answer.ID {
		app.show(onHome)
		return
	}
	app.refresh()
}

// bringBack shows it among the others again.
func (app *app) bringBack(answer *question.Answer) {
	answer.Discarded = false
	app.refresh()
}

// entryItems are what can be done with a session in the list.
func (app *app) entryItems(shown entry) []menu.Item {
	answer := shown.answer
	if answer == nil {
		return nil
	}
	items := []menu.Item{{Name: "Open", Run: shown.open}, {Name: "Rename…", Run: func() { app.renameSession(answer) }}}
	if answer.Discarded {
		items = append(items, menu.Item{Name: "Bring it back", Run: func() { app.bringBack(answer) }})
	} else {
		items = append(items, menu.Item{Name: "Discard", Run: func() { app.discard(answer) }})
	}
	return append(items, menu.Item{Name: "Remove…", Run: func() { app.removeAnswer(answer) }})
}

// specSettled is how a spec with nothing open is told of.
const specSettled = "settled"

// specEntry is the project's spec, with its iterations; false for none yet.
func (app *app) specEntry() (entry, bool) {
	spec, iterations := app.board.In(""), app.board.In(part.Listed)
	if len(spec.Parts) == 0 && strings.TrimSpace(app.describe.editor.GetText()) == "" {
		return entry{}, false
	}
	made := entry{title: "The spec: " + app.project.SpecTitle(), state: specSettled, standing: isDone, when: app.project.Changed}
	made.open = func() { app.openSpec("") }
	open := len(spec.LeftOpen()) + len(iterations.LeftOpen())
	left := slices.IndexFunc(app.project.Builds, func(each *build.Build) bool { return !app.isJob(each.Iteration) && app.left(each) != nil })
	built := slices.IndexFunc(app.working, func(each *working) bool { return !app.isJob(each.build.Iteration) })
	switch {
	case built >= 0:
		id := app.working[built].build.Iteration
		made.state, made.standing, made.open = "working", isWorking, func() { app.showBuild(id) }
		if len(app.working[built].waiting) > 0 {
			made.state, made.standing = "has a question for you", wantsYou
		}
	case left >= 0:
		id := app.project.Builds[left].Iteration
		made.state, made.standing, made.open = "has a question for you", wantsYou, func() { app.showBuild(id) }
	case app.asking != nil && !app.isJob(strings.TrimPrefix(app.asking.scope, part.Review(""))):
		scope := app.asking.scope
		made.state, made.standing, made.open = "working", isWorking, func() { app.openSpec(scope) }
	case len(spec.Parts) == 0:
		made.state, made.standing, made.open = "described, not sent", isDone, func() { app.show(onDescribe) }
	case open > 0:
		made.state = counted(open, "card") + " open"
		if len(app.waitingIn("")) == 0 && len(app.waitingIn(part.Listed)) > 0 {
			made.open = func() { app.openSpec(part.Listed) }
		}
	}
	return made, true
}

// isJob says a part is something to do that was asked for outside the spec.
func (app *app) isJob(id string) bool {
	found := app.board.Find(id)
	return found != nil && found.Job()
}

// openSession shows something asked, where it stands.
func (app *app) openSession(id string) {
	answer := app.answer(id)
	if answer == nil {
		return
	}
	app.session.spec, app.session.looksBack = false, false
	if app.session.current != id {
		app.session.stop = ""
	}
	if app.session.current != id || app.page == onHome {
		app.session.onWork = app.workLast(answer)
	}
	if app.session.current != id {
		app.session.finds.drop()
		app.session.current, app.session.inFolder = id, false
		app.session.asksFirst, app.session.sought = "", ""
	}
	delete(app.unseen, id)
	app.lookAt(answer.Job())
	app.show(onSession)
}

// lookAt finds how the folder and the work of a job are, for its screen.
func (app *app) lookAt(job string) {
	if job == "" || app.board.Find(job) == nil {
		return
	}
	app.works.iteration = job
	app.works.look()
	app.examine(job)
}

// watching says the work with an ID is what the window shows, so its news
// needn't be told besides.
func (app *app) watching(id string) bool {
	if app.page == onSession {
		answer := app.answer(app.session.current)
		return answer != nil && answer.Job() == id
	}
	return app.page == onBuild && app.works.iteration == id
}

// respond takes what came back for something written freely: an answer, or
// what is to be done and decided.
func (app *app) respond(answer *question.Answer, last agent.Event) error {
	made, err := prompt.ReadResponse(last)
	if err != nil {
		return err
	}
	app.takeResponse(answer, made)
	return nil
}

func (app *app) takeResponse(answer *question.Answer, made prompt.Response) {
	title := brief(made.Title, 60)
	if title != "" && answer.Free && !answer.Named && len(answer.Turns) == 1 {
		answer.Title = title
	}
	app.putAside(answer, made.ForLater)
	turn := answer.Last()
	if len(made.Work) > 0 && !slices.ContainsFunc(made.Work, func(each part.Part) bool { return each.Kind != part.Note && each.Kind != part.Risk }) {
		// Nothing to do and nothing to decide: it is an answer.
		for _, each := range made.Work {
			made.Sections = append(made.Sections, question.Section{Title: each.Title, Body: each.Body, Figure: each.Figure, Code: each.Code})
		}
		made.Work = nil
	}
	if len(made.Work) == 0 {
		turn.Sections, turn.FollowUps = made.Sections, made.FollowUps
		return
	}
	job := app.openJob(answer)
	old := app.board.Keep(job) // before what is asked now is added to it
	if job != "" && made.Separate && !turn.Same {
		answer.Held = &question.Held{Title: cmp.Or(title, brief(turn.Asked, 60)), Meaning: made.Meaning, Large: made.Large, Aim: made.Aim, Parts: made.Work}
		return
	}
	if job == "" && app.board.Find(answer.Job()) != nil {
		// That work is begun: it can't take in more, and isn't to be hidden
		// by what comes after it.
		app.divide(answer, made)
		return
	}
	if job == "" {
		if title == "" {
			title = answer.Title
		}
		job = app.board.AddJob(title, turn.Asked)
		if len(answer.Jobs) > 0 {
			answer.Aim = nil // it was about the work before
		}
		answer.Jobs = append(answer.Jobs, job)
	} else if found := app.board.Find(job); !strings.Contains(found.Body, turn.Asked) {
		found.Body += "\n\n" + turn.Asked
	}
	if app.board.Loses(job, made.Work) {
		turn.Before, turn.Newer = old, false
	}
	before := app.idsIn(job)
	app.board.Replan(job, made.Work)
	app.askCrossings(job)
	app.board.Understood(job, made.Meaning)
	app.board.AimAt(job, made.Aim)
	turn.Work, answer.Large = true, made.Large
	turn.Plan, turn.Cards = planText(made.Meaning, made.Work), app.cameNew(job, before)
	// The plan rests on what came before, so there is no going back past it.
	app.steps.Clear()
	if app.session.current == answer.ID {
		app.session.onWork = true
		app.lookAt(job)
	}
}

// openJob is the work under way that more can be said about before it is
// begun; "" when what comes now is new work.
func (app *app) openJob(answer *question.Answer) string {
	job := answer.Job()
	if app.board.Find(job) == nil || app.build(job) != nil {
		return ""
	}
	return job
}

// responseRequest is the request for what was written last.
func (app *app) responseRequest(answer *question.Answer) agent.Request {
	job := app.openJob(answer)
	told := leaveOut(app.toldIn(job), answer.Goes)
	if answer.Goes.NoFolder {
		told.Folder = ""
	}
	after := ""
	if first := app.answer(answer.From); first != nil && app.board.Find(first.Job()) != nil {
		after = first.Job()
		told.Parts = slices.Concat(told.Parts, []*part.Part{app.board.Find(after)}, app.board.In(after).Parts)
	}
	request := prompt.Respond(told, answer, job, after)
	request.Prompt = prompt.Aim(request.Prompt, answer.Aim)
	return request
}

// tellDecided sends what the user decided, for what follows from it.
func (app *app) tellDecided(answer *question.Answer) {
	var said []string
	for _, each := range app.board.JustDecided(answer.Job()) {
		said = append(said, "- "+decided(each))
	}
	text := "Go on."
	if len(said) > 0 {
		text = "This is what I decided:\n" + strings.Join(said, "\n")
	}
	app.followUp(answer, text)
}

// decided says in a line how a question or a decision was settled.
func decided(shown *part.Part) string {
	switch {
	case shown.Rail != nil:
		return shown.Crossed()
	case shown.State == part.Dropped:
		return "Left out: " + shown.Title
	case shown.AsProposed() || shown.Outcome == "":
		return shown.Title
	}
	return strings.TrimRight(shown.Title, ".") + " → " + shown.Outcome
}

// doJob has the plan on show carried out: saying so is accepting it.
func (app *app) doJob(answer *question.Answer) {
	job := answer.Job()
	if app.demo {
		app.window.Notices.Notify("The demo builds nothing")
		return
	}
	for _, each := range app.board.In(job).Parts {
		if each.State == part.Open && (each.Kind == part.Step || each.Kind == part.Risk) {
			if err := app.board.Accept(each.ID); err != nil {
				app.window.Notices.Notify(sentence(err.Error()))
				return
			}
		}
	}
	app.board.Find(job).Agreed = true // the plan said how it is understood
	app.board.Told(job)
	app.steps.Clear()
	answer.Changed = app.now()
	app.startBuild(job, !app.session.inFolder)
}

// workEnded has work asked for outside the spec checked, once the agent has
// ended it and something came of it.
func (app *app) workEnded(made *build.Build) {
	if !app.isJob(made.Iteration) {
		return
	}
	for _, each := range app.project.Answers {
		if each.Job() == made.Iteration {
			each.Changed = app.now()
		}
	}
	if made.Ended && app.seen(made).problem == "" && len(app.seen(made).changes) > 0 && !app.checked(made) {
		app.checkSoon(made.Iteration)
	}
}

// checkSoon has work checked once the checks before it are done.
func (app *app) checkSoon(job string) {
	if !slices.Contains(app.checkDue, job) && !app.checking(job) {
		app.checkDue = append(app.checkDue, job)
	}
}

// pollCheck begins the first check that is due, once no other reply is on
// its way.
func (app *app) pollCheck() {
	if len(app.checkDue) == 0 || !app.settling() {
		return
	}
	job := app.checkDue[0]
	app.checkDue = slices.Clone(app.checkDue[1:])
	if made := app.build(job); made != nil && !made.Removed && !app.building(job) {
		app.startCheck(made)
	}
	app.refresh()
}

// skipCheck leaves work unchecked; that is told when it is accepted.
func (app *app) skipCheck(job string) {
	app.checkDue = slices.DeleteFunc(slices.Clone(app.checkDue), func(each string) bool { return each == job })
	if app.checking(job) {
		app.asking.cancel()
		app.asking = nil
		app.board.Sent(false)
	}
	app.refresh()
}

// needYou is how many pieces of work wait for the user, but for that on a
// job.
func (app *app) needYou(but string) int {
	count := 0
	for _, each := range app.working {
		if len(each.waiting) > 0 && each.build.Iteration != but {
			count++
		}
	}
	for _, each := range app.project.Builds {
		if each.Iteration != but && app.left(each) != nil {
			count++
		}
	}
	return count
}

// notKept are the titles of the work in copies that isn't in the application
// yet, but for that on a job.
func (app *app) notKept(but string) []string {
	var titles []string
	for _, each := range app.project.Builds {
		if each.Iteration != but && each.Tree != "" && !kept(each) {
			titles = append(titles, brief(strings.TrimSpace(app.board.ScopeName(each.Iteration)), 50))
		}
	}
	return titles
}

// demoResponse is the made-up reply to something written freely.
func (app *app) demoResponse(answer *question.Answer) {
	title, meaning, work := sample.Work(len(answer.Jobs) > 0)
	app.takeResponse(answer, prompt.Response{Title: title, Meaning: meaning, Aim: sample.WorkAim, Work: work})
}

// stopSession stops whatever the agent is at for an answer.
func (app *app) stopSession(answer *question.Answer) {
	switch app.stage(answer) {
	case thinking:
		app.stopAnswer(answer.ID)
	case atWork, needsYou:
		app.stopBuild(answer.Job(), "You stopped it")
		app.lookAt(answer.Job())
		app.refresh()
	case checking:
		app.skipCheck(answer.Job())
	}
}

// sessionProgress says what the agent is doing for an answer.
func (app *app) sessionProgress(answer *question.Answer) string {
	switch app.stage(answer) {
	case thinking:
		return app.answerProgress(app.answering[answer.ID])
	case atWork, needsYou:
		if working := app.at(answer.Job()); working != nil {
			return app.doing(working)
		}
	case checking:
		if app.checking(answer.Job()) {
			return fmt.Sprintf("Checking that nothing was decided without you… %d s", app.seconds(app.asking))
		}
		return "Waiting to be checked for decisions made without you…"
	}
	return ""
}
