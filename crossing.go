package main

import (
	"reflect"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/history"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/rail"
)

// readByAgent marks a guard rail said to be crossed by the agent's reading alone.
const readByAgent = "This is Claude's reading of the work, so it may be wrong"

// askCrossings puts the guard rails that a plan's steps cross to the user, before
// the plan is shown. One that is only to be reminded of is told on its step.
func (app *app) askCrossings(scope string) {
	if _, reviewed := part.Reviewed(scope); reviewed || scope == "" || scope == part.Listed {
		return
	}
	type wanted struct {
		rail  rail.Rail
		why   string
		steps []string
	}
	var asks []*wanted
	for _, step := range app.board.In(scope).Parts {
		if step.Rail != nil || !step.Stands() {
			continue
		}
		step.Crosses = app.knownCrossings(step.Crosses)
		crosses, title := step.Crosses, step.Title
		if step.Proposal != nil && step.Proposal.Version != nil {
			step.Proposal.Version.Crosses = app.knownCrossings(step.Proposal.Version.Crosses)
			crosses, title = step.Proposal.Version.Crosses, step.Proposal.Version.Title
		}
		for _, each := range crosses {
			held, there := app.project.Rails.Find(each.Rail)
			if !there || held.Firm == rail.Remind || app.crossingSettled(scope, each) {
				continue
			}
			at := slices.IndexFunc(asks, func(one *wanted) bool { return one.rail.ID == held.ID })
			if at < 0 {
				at = len(asks)
				asks = append(asks, &wanted{rail: held, why: each.Why})
			}
			asks[at].steps = append(asks[at].steps, title)
		}
	}
	for _, each := range asks {
		app.board.AddTo(scope, crossingPart(part.Crossing{Rail: each.rail.ID, Says: each.rail.Text, Why: each.why}, "The plan has this:\n"+bulleted(each.steps, 6)))
	}
}

func crossingPart(crossing part.Crossing, body string) part.Part {
	made := part.Part{Kind: part.Decision, Body: body, Why: crossing.Why, Rail: &crossing}
	made.Title = made.Crossed()
	return made
}

// knownCrossings are those of rails there are, with what each says. What the rail
// said when it was crossed stays.
func (app *app) knownCrossings(given []part.Crossing) []part.Crossing {
	var known []part.Crossing
	for _, each := range given {
		if each.Says == "" {
			held, there := app.project.Rails.Find(each.Rail)
			if !there {
				continue
			}
			each.Rail, each.Says = held.ID, held.Text
		}
		known = append(known, each)
	}
	return known
}

// crossingSettled says a plan's crossing needn't be asked about: it is asked
// already, was allowed, or is kept and the agent not told yet.
func (app *app) crossingSettled(scope string, crossing part.Crossing) bool {
	return slices.ContainsFunc(app.board.Crossings(scope, crossing.Rail), func(each *part.Part) bool {
		switch each.State {
		case part.Accepted:
			return each.Rail.Now == "" || each.Rail.Says == crossing.Says
		case part.Dropped:
			return app.board.Untold(each.ID)
		}
		return true
	})
}

// allowedFor says the user let a piece of work cross a rail when it was planned.
func (app *app) allowedFor(job string, id string) bool {
	return slices.ContainsFunc(app.board.Crossings(job, id), func(each *part.Part) bool { return each.State == part.Accepted && each.Rail.Now == "" })
}

// crossedByFiles are the rails whose files a build changed, as git tells, that
// the user hasn't been asked about: parts for its review. What it was asked of
// before is brought up to date.
func (app *app) crossedByFiles(made *build.Build) []part.Part {
	found := app.seen(made)
	if found.problem != "" || found.build == nil || made.Removed {
		return nil
	}
	var files []string
	for _, each := range found.changes {
		if made.SpecPath != "" && each.Path == made.SpecPath {
			continue // the app writes it, when the user commits
		}
		files = append(files, each.Path)
	}
	var parts []part.Part
	scope := part.Review(made.Iteration)
	for _, held := range app.project.Rails.Rails {
		touched := held.Touched(files)
		asked := app.board.Crossings(scope, held.ID)
		known := slices.ContainsFunc(asked, func(each *part.Part) bool {
			return each.Source == foundByApp && each.State == part.Accepted &&
				!slices.ContainsFunc(touched, func(file string) bool { return !slices.Contains(each.Rail.Files, file) })
		})
		var past []string
		for _, each := range asked {
			if each.Source != foundByApp {
				continue
			}
			switch {
			case each.State == part.Open && (len(touched) == 0 || known && each.Kind != part.Note):
				past = append(past, each.ID)
			case each.State == part.Open:
				now := *each.Rail
				now.Files = touched
				each.Rail, each.Body = &now, touchedText(touched)
				known = true
			case each.State != part.Accepted:
				known = known || app.board.Untold(each.ID)
			}
		}
		if len(past) > 0 {
			app.board.Remove(func(each *part.Part) bool { return slices.Contains(past, each.ID) })
		}
		if known || len(touched) == 0 {
			continue
		}
		one := crossingPart(part.Crossing{Rail: held.ID, Says: held.Text, Files: touched}, touchedText(touched))
		one.Source = foundByApp
		parts = append(parts, app.asNote(one, made.Iteration, held))
	}
	return parts
}

// asNote has a crossing told of only, where the user allowed it with the plan, or
// wants no more than a reminder.
func (app *app) asNote(crossing part.Part, job string, held rail.Rail) part.Part {
	switch {
	case app.allowedFor(job, held.ID):
		crossing.Title += ", as you allowed"
	case held.Firm != rail.Remind:
		return crossing
	}
	crossing.Kind = part.Note
	return crossing
}

func touchedText(files []string) string {
	return "These were changed:\n" + bulleted(files, 12)
}

// crossingsFound are the parts for the guard rails that work crosses: told from
// its files, and read by the agent. rest is what else was found.
func (app *app) crossingsFound(made *build.Build, said []part.Part) (crossings []part.Part, rest []part.Part) {
	crossings = app.crossedByFiles(made)
	scope := part.Review(made.Iteration)
	for _, each := range said {
		known := app.knownCrossings(each.Crosses)
		if each.Crosses = nil; len(known) == 0 {
			rest = append(rest, each)
			continue
		}
		about := strings.TrimSpace(each.Title + "\n" + each.Body)
		for _, crossing := range known {
			held, there := app.project.Rails.Find(crossing.Rail)
			same := func(one part.Part) bool { return one.Rail.Rail == crossing.Rail }
			if at := slices.IndexFunc(crossings, same); at >= 0 {
				// The same rail, with what was done to it beside its files.
				crossings[at].Body += "\n\n" + about
				crossings[at].Code = append(crossings[at].Code, each.Code...)
				continue
			}
			if !there || app.askedInReview(scope, crossing.Rail) {
				continue
			}
			one := crossingPart(crossing, about)
			one.Code, one.Source = each.Code, readByAgent
			crossings = append(crossings, app.asNote(one, made.Iteration, held))
		}
	}
	return crossings, rest
}

// askedInReview says a crossing the agent read needn't be asked about again.
func (app *app) askedInReview(scope string, id string) bool {
	return slices.ContainsFunc(app.board.Crossings(scope, id), func(each *part.Part) bool {
		return each.State != part.Dropped || app.board.Untold(each.ID)
	})
}

// railsSettled looks at the files of work before it is accepted or kept, whether
// they were checked or not, and says that no guard rail waits for the user. One
// newly found is put in the review.
func (app *app) railsSettled(made *build.Build) bool {
	if made.Removed || !made.Merged.IsZero() {
		return true
	}
	scope := part.Review(made.Iteration)
	app.board.AddTo(scope, app.crossedByFiles(made)...)
	for _, each := range app.board.In(scope).Parts {
		if each.Rail != nil && each.Kind != part.Note && (!each.Settled() || each.State == part.Dropped && app.board.Untold(each.ID)) {
			return false
		}
	}
	return true
}

// railsWait is what the user is told when they don't.
const railsWait = "The work crosses a guard rail: settle that in its review, or send it back to be changed"

// addCrosses says on a step which guard rails it crosses, and why.
func (app *app) addCrosses(onto *widget.Container, shown *part.Part, inside *slot) {
	for _, each := range shown.Crosses {
		if each.Says == "" {
			continue
		}
		text := "Crosses the guard rail “" + strings.TrimRight(each.Says, ".") + "”"
		if app.allowedFor(shown.Scope, each.Rail) {
			text += ", as you allowed"
		}
		if each.Why != "" {
			text += ": " + each.Why
		}
		onto.AddChild(app.wrapped(app.kit, text, app.palette.Risk, inside))
	}
}

// changeRailOf has the user change the rail that is crossed, which settles it.
func (app *app) changeRailOf(id string) {
	asked := app.board.Find(id)
	if asked == nil || !asked.Allows(part.ChangeRail) {
		return
	}
	held, there := app.project.Rails.Find(asked.Rail.Rail)
	if !there {
		app.window.Notices.Notify("This guard rail is gone. Allow it, or have the work changed")
		return
	}
	app.railForm(held, true, func(made rail.Rail) { app.changeCrossed(id, held, made) })
}

// changeCrossed takes a rail as it was changed. That and what it settles are
// undone together.
func (app *app) changeCrossed(id string, held rail.Rail, made rail.Rail) {
	rails, board := app.project.Rails.Clone(), app.board.Snapshot()
	changed := rails.Clone()
	if err := changed.Change(held.ID, made); err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	now, _ := changed.Find(held.ID)
	if reflect.DeepEqual(now, held) {
		app.window.Notices.Notify("The guard rail is as it was, so this is still to settle")
		return
	}
	if err := app.board.RailChanged(id, now.Text); err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	app.project.Rails = changed
	after := app.board.Snapshot()
	app.steps.Add(history.Step{
		Name: "Change the guard rail",
		Undo: func() {
			app.project.Rails = rails.Clone()
			app.putBack(board)
		},
		Redo: func() {
			app.project.Rails = changed.Clone()
			app.putBack(after)
		},
	})
	if app.specify.picked == id {
		app.specify.pickNext()
	}
	app.refresh()
}

// railOffers are the ways to settle a guard rail that is crossed.
func (page *sessionPage) railOffers(shown *part.Part) []widget.PreferredSizeLocateableWidget {
	app := page.app
	var offers []widget.PreferredSizeLocateableWidget
	for index, each := range railCommands {
		run := func() { app.changeRailOf(shown.ID) }
		switch each.action {
		case part.Drop:
			run = func() { page.settle(each.label, func() error { return app.board.KeepRail(shown.ID, "") }) }
		case part.Accept:
			run = func() { page.settle(each.label, func() error { return app.board.Accept(shown.ID) }) }
		}
		if index == 0 {
			offers = append(offers, page.main(each.label, each.tip, run))
			continue
		}
		offers = append(offers, page.other(each.label, each.tip, run))
	}
	return offers
}
