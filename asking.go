package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/wolfgarnet/pixframe/history"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/sample"
)

// closeWait is how long closing waits for a stopped agent to be gone.
const closeWait = 2 * time.Second

// asideLimit is how many parts can be asked about at once.
const asideLimit = 4

// titlesShown is how many of the titles being written a round shows, as it
// shows them beside the parts there are.
const titlesShown = 3

// asking is a run of the agent under way: a round, or something asked
// about one part.
type asking struct {
	events  <-chan agent.Event
	cancel  context.CancelFunc
	started time.Time
	// partial is the reply so far, and titles its parts' as read from it.
	partial strings.Builder
	titles  []string
	// scope is what a round is about, as part.Part has it.
	scope string
	// sent is the description a round went with.
	sent string
	// activity is what the agent does before it writes, as reading a file.
	activity string
	// runs is the model and the effort it runs with, as far as is known.
	runs agent.Running
	// keep is given what the agent looks at; nil keeps none of it.
	keep func(look agent.Look)
	// tellModel is told of the model once the agent says it.
	tellModel func(model string)
	// id is the part, or the answer, asked about.
	id string
	about
	// check is what a check of the work was given; nil for anything else.
	check *check
	// gathers says a round takes an answer into the spec, and nothing of the
	// spec was sent for its own sake.
	gathers bool
	// idea is the idea it takes into the spec; "" for an answer.
	idea string
	// concludes says a conversation's conclusion is asked for.
	concludes bool
}

// about is something asked about a part: what for, and the words.
type about struct {
	action part.Action
	asked  string
	// explains says only an explanation is wanted, so the reply has no
	// place for a change; how is how to give it.
	explains bool
	how      string
	// choice is what goes with it; nil for what goes with everything.
	choice *material.Choice
}

// failed is something asked about a part with no reply, to try again.
type failed struct {
	about
	reason string
}

// start runs the agent on a request with the materials that go along, in
// the application's folder, or the project's own when it has none.
func (app *app) start(request agent.Request, materials []material.Material) (*asking, error) {
	request, err := app.compose(request, materials)
	if err != nil {
		return nil, err
	}
	if request, err = app.withOwn(request); err != nil {
		return nil, err
	}
	if request.Folder != "" {
		if info, err := os.Stat(request.Folder); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("the application's folder, %s, can't be read: choose where it is now", shortPath(request.Folder))
		}
	}
	folder := app.store.Path(app.project.ID)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, fmt.Errorf("making the project's folder: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	settings := app.agent()
	return &asking{
		events: agent.Run(ctx, settings, folder, request), cancel: cancel, started: app.now(),
		runs:      agent.Running{Model: settings.Model, Effort: settings.Effort},
		tellModel: func(model string) { app.models[fmt.Sprint(settings)] = model },
	}, nil
}

// told is the project as the agent is told of it for the spec's sake.
func (app *app) told() prompt.Project { return app.toldIn("") }

// toldIn is the project as the agent is told of it for a scope's sake: the
// spec, and for an iteration the others too, but not how they are planned.
func (app *app) toldIn(scope string) prompt.Project {
	made := prompt.Project{Meaning: app.project.Meaning, Agreed: app.project.Agreed, Description: app.describe.editor.GetText(), Parts: app.board.In("").Parts, Changed: app.board.In(scope).Changed(), Folder: app.project.Folder}
	id, reviewed := part.Reviewed(scope)
	if !reviewed {
		id = scope
	}
	if job := app.board.Find(id); job != nil && job.Job() {
		made.Parts = append(made.Parts, job)
	} else if scope != "" {
		made.Parts = append(made.Parts, app.board.In(part.Listed).Parts...)
	}
	if reviewed {
		made.Parts = append(made.Parts, app.board.In(id).Parts...)
		if built := app.build(id); built != nil && !built.Removed {
			made.Folder = built.Folder
		}
	}
	if scope != "" && scope != part.Listed {
		made.Parts = append(made.Parts, app.board.In(scope).Parts...)
	}
	for _, each := range app.project.Builds {
		if kept(each) {
			made.Built = append(made.Built, each.Iteration)
		}
	}
	if scope == "" && app.redescribed() {
		made.Before = app.project.Sent
	}
	return made
}

// redescribed says the description isn't the one the agent answered.
func (app *app) redescribed() bool {
	return app.project.Begun && app.project.Sent != "" &&
		strings.TrimSpace(app.describe.editor.GetText()) != strings.TrimSpace(app.project.Sent)
}

// changes is how much there is to send in a round of a scope.
func (app *app) changes(scope string) int {
	count := app.board.In(scope).Unsent()
	if scope == "" && app.redescribed() {
		count++
	}
	return count
}

// startRound sends the description, or all that changed in a scope since
// its last round.
func (app *app) startRound(scope string) {
	told, begun := app.toldIn(scope), len(app.board.In(scope).Parts) > 0
	var request agent.Request
	switch {
	case scope == "" && app.project.Begun:
		request = prompt.Round(told)
	case scope == "":
		request = prompt.First(told)
	case begun:
		request = prompt.RoundIn(told, scope)
	case scope == part.Listed:
		request = prompt.Iterations(told)
	default:
		request = prompt.Plan(told, scope)
	}
	app.failure, app.failedIn = "", scope
	started, err := app.start(request, app.project.Materials)
	if err != nil {
		app.failure = sentence(err.Error())
		return
	}
	started.sent, started.scope = app.describe.editor.GetText(), scope
	app.keepsFor(started, scope, request.Folder)
	app.asking = started
	app.board.Send(scope)
}

// askAbout asks something about a part: to explain it, a prompt, to divide
// it, or to propose an answer. The rest can be worked on meanwhile.
// False says it was not taken, and the user told why.
func (app *app) askAbout(id string, asked about) bool {
	found := app.board.Find(id)
	switch {
	case found == nil || !found.Allows(asked.action):
		app.window.Notices.Notify("Not possible for this part")
		return false
	case app.asking != nil:
		app.window.Notices.Notify("A round is on its way: wait for it, or cancel it")
		return false
	case app.asides[id] != nil:
		app.window.Notices.Notify("The agent is already working on this part")
		return false
	case app.busy():
		return false
	}
	delete(app.failures, id)
	if app.demo {
		app.answerDemo(found, asked)
		return true
	}
	materials := app.project.Materials
	if asked.choice != nil {
		materials = asked.choice.Materials
	}
	request := app.aboutPart(found, asked)
	started, err := app.start(request, materials)
	if err != nil {
		app.failures[id] = failed{about: asked, reason: sentence(err.Error())}
		return true
	}
	started.id, started.about = id, asked
	app.keepsFor(started, found.Scope, request.Folder)
	app.asides[id] = started
	return true
}

// aboutPart is the request for something asked about a part.
func (app *app) aboutPart(found *part.Part, asked about) agent.Request {
	told := app.toldIn(found.Scope)
	if asked.choice != nil && asked.choice.NoFolder {
		told.Folder = ""
	}
	switch {
	case asked.action == part.Divide:
		return prompt.Divide(told, found.ID)
	case asked.action == part.Delegate:
		return prompt.Propose(told, found.ID)
	case asked.explains || found.Replaced() || found.Proposal != nil:
		return prompt.Explain(told, found.ID, asked.asked, asked.how)
	}
	return prompt.Prompt(told, found.ID, asked.asked)
}

// running is how many things the agent works on beside a round.
func (app *app) running() int {
	count := len(app.asides) + len(app.answering) + len(app.talks)
	if app.linking != nil {
		count++
	}
	if app.naming != nil {
		count++
	}
	if app.suggesting != nil {
		count++
	}
	count += len(app.draws) + len(app.guides.runs) + len(app.components.runs) + len(app.making.runs)
	return count
}

// busy says, to the user too, that no more can be asked at once.
func (app *app) busy() bool {
	if app.running() < asideLimit {
		return false
	}
	app.window.Notices.Notify(fmt.Sprintf("The agent is working on %d things: wait for one", asideLimit))
	return true
}

// pollAgent takes what the agent has reported.
func (app *app) pollAgent() {
	if app.asking != nil {
		if last, ended := app.asking.poll(); ended {
			app.finishRound(last)
		} else {
			app.specify.showProgress("", app.progress())
		}
	}
	for id, aside := range app.asides {
		if last, ended := aside.poll(); ended {
			app.finishAside(aside, last)
		} else {
			app.specify.showProgress(id, app.asideProgress(aside))
		}
	}
	for key, run := range app.talks {
		if last, ended := run.poll(); ended {
			app.finishTalk(key, run, last)
		}
	}
	if app.linking != nil {
		if last, ended := app.linking.poll(); ended {
			app.finishLinks(last)
		} else {
			app.specify.showProgress(linksProgress, app.linkProgress())
		}
	}
	app.pollDrawings()
	app.guides.poll()
	app.components.poll()
	app.pollImages()
	app.making.pollRuns()
	app.pollSuggesting()
	if app.naming != nil {
		if last, ended := app.naming.poll(); ended {
			app.finishNaming(last)
		}
	}
	for id, run := range app.answering {
		if answer := app.answer(id); answer != nil && answer.MakesParts() && !app.settling() {
			// What it brings goes among the parts, which a round is at.
			app.asked.showProgress(id, "Waiting for the round to finish…")
			continue
		}
		if last, ended := run.poll(); ended {
			app.finishAnswer(run, last)
		} else {
			app.asked.showProgress(id, app.answerProgress(run))
		}
	}
}

// poll takes what a run has reported; true with its last event once it has
// ended.
func (asking *asking) poll() (agent.Event, bool) {
	for {
		select {
		case event, open := <-asking.events:
			switch {
			case !open:
				return agent.Event{Err: errors.New("the agent stopped without a reply")}, true
			case event.Done || event.Err != nil:
				asking.cancel()
				return event, true
			}
			if event.Model != "" {
				asking.runs.Model = event.Model
				asking.tellModel(event.Model)
				continue
			}
			if event.Looked != nil {
				if asking.keep != nil {
					asking.keep(*event.Looked)
				}
				continue
			}
			if event.Activity != "" {
				asking.activity = event.Activity
				continue
			}
			asking.partial.WriteString(event.Partial)
			asking.titles = prompt.Titles(asking.partial.String())
		default:
			return agent.Event{}, false
		}
	}
}

// seconds is how long a run has taken.
func (app *app) seconds(asking *asking) int { return int(app.now().Sub(asking.started).Seconds()) }

// progress says how a round goes: how long, and what has been written.
func (app *app) progress() string {
	seconds, titles := app.seconds(app.asking), app.asking.titles
	scope := app.asking.scope
	first := scope == "" && !app.project.Begun && !app.asking.gathers
	if len(titles) == 0 {
		if app.asking.activity != "" {
			return fmt.Sprintf("%s… %d s", app.asking.activity, seconds)
		}
		if app.asking.check != nil {
			return fmt.Sprintf("Comparing the work with what you approved… %d s", seconds)
		}
		if app.asking.gathers {
			read := "the answer"
			if app.asking.idea != "" {
				read = "the idea"
			}
			return fmt.Sprintf("Reading %s and the spec… %d s", read, seconds)
		}
		if first {
			return fmt.Sprintf("Reading your description… %d s", seconds)
		}
		if len(app.board.In(scope).Parts) == 0 {
			return fmt.Sprintf("Reading the spec… %d s", seconds)
		}
		return fmt.Sprintf("Reading what you settled… %d s", seconds)
	}
	lines := []string{fmt.Sprintf("Writing the parts… %d s", seconds)}
	if first {
		lines = append(lines, "")
	} else {
		titles = titles[max(0, len(titles)-titlesShown):]
	}
	for _, title := range titles {
		lines = append(lines, "·  "+title)
	}
	return strings.Join(lines, "\n")
}

// asideProgress says what is being done about a part.
func (app *app) asideProgress(aside *asking) string {
	doing := map[part.Action]string{part.Divide: "Dividing it", part.Delegate: "Working out a proposal"}[aside.action]
	if doing == "" {
		doing = "You: " + aside.asked + "\nThinking"
	}
	if aside.activity != "" && aside.partial.Len() == 0 {
		doing += " · " + aside.activity
	}
	return fmt.Sprintf("%s… %d s", doing, app.seconds(aside))
}

// finishRound takes the end of a round: the parts, or what went wrong. A
// failure leaves the project as it was, all of it still to send.
func (app *app) finishRound(last agent.Event) {
	sent, scope, gathers := app.asking.sent, app.asking.scope, app.asking.gathers
	first, given, idea := scope == "" && !app.project.Begun && !gathers, app.asking.check, app.asking.idea
	app.asking = nil
	reply, err := prompt.Reply{}, last.Err
	switch {
	case err != nil:
	case first:
		reply, err = prompt.Read(last)
	default:
		reply, err = prompt.ReadRound(last, app.toldIn(scope).Parts)
		if err == nil && given == nil && !gathers && len(app.board.In(scope).Parts) == 0 && len(reply.Parts) == 0 {
			err = prompt.ErrNoParts
		}
	}
	if !gathers {
		app.board.Sent(err == nil)
	}
	if err != nil && gathers {
		app.window.Notices.Notify("Nothing was added to the spec: " + app.explain(err))
		app.refresh()
		return
	}
	if err != nil {
		app.failure = app.explain(err)
		app.refresh()
		return
	}
	if gathers {
		reply.Meaning = "" // it is no new description
		if app.project.Title != "" {
			reply.Title = ""
		}
		app.tookIdea(idea, &reply)
		app.receive(reply, scope)
		return
	}
	if scope == "" {
		app.project.Sent, app.project.Begun = sent, true
	}
	if id, reviewed := part.Reviewed(scope); reviewed {
		app.finishCheck(id, given, reply)
		return
	}
	app.receive(reply, scope)
}

// explain is an agent's failure as the user can act on it.
func (app *app) explain(err error) string {
	text := sentence(err.Error())
	if errors.Is(err, agent.ErrNotFound) {
		text += ". Install Claude Code, or choose the program in the project's settings (Ctrl+,), or for all projects in " + app.settingsPath
	}
	if errors.Is(err, agent.ErrLimits) {
		text += ". Nothing was begun, as your guard rails would not have held. A newer Claude Code may help, or have them only remind"
	}
	return text
}

// receive puts a round's reply in the project; its parts then show one by
// one, and changes wait on the parts they are for. Undo reaches back to
// here: what came before is what the reply rests on.
func (app *app) receive(reply prompt.Reply, scope string) {
	id, _ := part.Reviewed(scope)
	if scope == "" && reply.Title != "" && !app.project.Named {
		app.project.Title = reply.Title
	}
	if scope == "" && reply.Meaning != "" && !part.SameWords(reply.Meaning, app.project.Meaning) {
		app.project.Meaning, app.project.Agreed = reply.Meaning, false
	}
	if found := app.board.Find(scope); found != nil && !reply.Aim.IsZero() {
		found.Aim = reply.Aim
	}
	named := app.board.AddTo(scope, reply.Parts...)
	elsewhere := ""
	for changed, change := range reply.Changes {
		if found := app.board.Find(changed); found != nil && found.Rail != nil {
			continue // what crosses a guard rail is for the user to settle
		}
		change.Name(named)
		if found := app.board.Find(changed); found != nil && found.Scope != scope {
			elsewhere = app.board.ScopeName(found.Scope)
		}
		if err := app.board.Propose(changed, change); err != nil {
			// The part went while the round ran; what was to take its
			// place is still worth seeing.
			app.window.Notices.Notify("A change was for a part that is gone")
		}
	}
	app.askCrossings(scope)
	if elsewhere != "" {
		app.window.Notices.Notify("A change is proposed elsewhere too, to settle there: " + elsewhere)
	}
	if len(reply.Parts) == 0 && len(reply.Changes) == 0 {
		nothing := "Nothing more follows from what you settled"
		if _, reviewed := part.Reviewed(scope); reviewed {
			nothing = "The check found nothing beyond what you approved"
		}
		if (app.page != onSession || app.showsSpec()) && !app.isJob(id) {
			app.window.Notices.Notify(nothing)
		}
	}
	app.steps.Clear()
	app.hidden, app.wait = len(reply.Parts), 0
	if app.page == onSession || app.isJob(id) {
		app.hidden = 0 // they are taken one at a time there
	}
	for _, each := range app.board.In(app.specify.scope).Parts {
		if each.Proposal != nil {
			// What answers the user's own objections comes first.
			app.specify.picked, app.specify.scrollWait = each.ID, scrollTicks
			break
		}
	}
	app.refresh()
}

// finishAside takes the end of something asked about a part.
func (app *app) finishAside(aside *asking, last agent.Event) {
	delete(app.asides, aside.id)
	found := app.board.Find(aside.id)
	if found == nil {
		app.window.Notices.Notify("The part asked about is gone")
		return
	}
	reply, err := prompt.Reply{}, last.Err
	if err == nil {
		reply, err = prompt.ReadAbout(last, found)
	}
	if err != nil {
		app.failures[aside.id] = failed{about: aside.about, reason: app.explain(err)}
		app.refresh()
		return
	}
	app.takeAside(found, aside.about, reply)
}

// asks are what dividing and proposing are called in a part's thread, when
// the agent answers in words.
var asks = map[part.Action]string{part.Divide: "Divide this", part.Delegate: "Propose an answer"}

// takeAside puts a reply about a part where it belongs: words in its
// thread, a change before the user, a proposed answer as a decision.
func (app *app) takeAside(found *part.Part, about about, reply prompt.Reply) {
	action, asked := about.action, about.asked
	if asked == "" {
		asked = asks[action]
	}
	var err error
	if reply.Answer != "" && (action == part.Ask || len(reply.Parts) == 0) {
		err = app.board.Ask(found.ID, asked, reply.Answer)
	}
	if len(reply.Parts) > 0 {
		switch {
		case action == part.Delegate:
			proposed := reply.Parts[0]
			proposed.Kind = part.Decision
			err = app.change("Agent's proposal", func() error { return app.board.Delegate(found.ID, proposed) })
			if errors.Is(err, part.ErrNotAllowed) {
				app.window.Notices.Notify("You settled it meanwhile, so the proposal was left out")
				err = nil
			}
		case found.Replaced() || found.State == part.Dropped:
			// Replaced or ruled out while the agent worked.
			app.window.Notices.Notify("You settled it meanwhile, so the change was left out")
		default:
			err = app.change("Agent's change", func() error { return app.board.Propose(found.ID, reply.Changes[found.ID]) })
		}
	}
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
	}
	app.specify.answered(found.ID)
	app.refresh()
}

// answerDemo answers with what was made up.
func (app *app) answerDemo(found *part.Part, asked about) {
	reply := prompt.Reply{Answer: sample.Reply(found.ID, asked.asked)}
	switch asked.action {
	case part.Divide:
		if pieces := sample.Pieces(found.ID); len(pieces) > 0 {
			reply.Parts = pieces
			reply.Changes = map[string]part.Proposal{found.ID: {Pieces: pieces}}
		}
	case part.Delegate:
		if proposed, ok := sample.Proposal(found.ID); ok {
			reply.Parts = []part.Part{proposed}
		}
	}
	app.takeAside(found, asked, reply)
}

// change makes a change to the board that can be undone, named as the menu
// says it.
func (app *app) change(name string, make func() error) error {
	before := app.board.Snapshot()
	if err := make(); err != nil {
		return err
	}
	after := app.board.Snapshot()
	app.steps.Add(history.Step{
		Name: name,
		Undo: func() { app.putBack(before) },
		Redo: func() { app.putBack(after) },
	})
	return nil
}

// putBack shows the board as it was at a step.
func (app *app) putBack(snapshot part.Snapshot) {
	app.leaveEditors()
	app.specify.writing = nil
	app.board.Return(snapshot)
	if app.board.Find(app.specify.picked) == nil {
		app.specify.pickNext()
	}
	app.refresh()
}

// cancelAsking stops the round; nothing it wrote is kept, and what went
// with it is still to send.
func (app *app) cancelAsking() {
	if app.asking == nil {
		return
	}
	scope := app.asking.scope
	app.asking.cancel()
	if !app.asking.gathers {
		app.board.Sent(false)
	}
	app.asking = nil
	app.window.Notices.Notify("Cancelled: nothing was changed")
	if app.showsSpec() {
		if len(app.board.In("").Parts) > 0 {
			app.refresh()
			return
		}
		app.back()
		return
	}
	if len(app.board.Parts) > 0 {
		app.showScope(scope)
	} else {
		app.show(onDescribe)
	}
}

// cancelAside stops what was asked about a part.
func (app *app) cancelAside(id string) {
	if aside := app.asides[id]; aside != nil {
		aside.cancel()
		delete(app.asides, id)
		app.refresh()
	}
}

// close stops the agent and saves, when the window has closed.
func (app *app) close() error {
	app.stopAll("The app was closed")
	app.keeping.close()
	var running []*asking
	if app.asking != nil {
		running = append(running, app.asking)
		app.asking = nil
		app.board.Sent(false)
	}
	for id, aside := range app.asides {
		running = append(running, aside)
		delete(app.asides, id)
	}
	for id, run := range app.answering {
		running = append(running, run)
		delete(app.answering, id)
	}
	for key, run := range app.talks {
		running = append(running, run)
		delete(app.talks, key)
	}
	if app.linking != nil {
		running = append(running, app.linking)
		app.linking = nil
	}
	if app.naming != nil {
		running = append(running, app.naming)
		app.naming = nil
	}
	if app.suggesting != nil {
		running = append(running, app.suggesting)
		app.suggesting = nil
	}
	for name, each := range app.draws {
		running = append(running, each.run)
		delete(app.draws, name)
	}
	for _, runs := range []map[string]*errand{app.guides.runs, app.components.runs, app.making.runs} {
		for name, each := range runs {
			running = append(running, each.run)
			delete(runs, name)
		}
	}
	for _, each := range running {
		each.cancel()
	}
	// The channels close once the agents are stopped; left early, they
	// would live on.
	timeout := time.After(closeWait)
	for _, each := range running {
		for open := true; open; {
			select {
			case _, open = <-each.events:
			case <-timeout:
				return app.finish()
			}
		}
	}
	return app.finish()
}

// finish writes what isn't on disk yet.
func (app *app) finish() error {
	return errors.Join(app.saveQuestions(), app.flush())
}
