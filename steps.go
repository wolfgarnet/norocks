package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/question"
)

// goesOnWith is what the agent is asked for a step of a spec.
func goesOnWith(made *guide.Guide, card *guide.Card) string {
	var out strings.Builder
	fmt.Fprintf(&out, "Go on with this step of the spec in %s: %s\n\n", made.Path, card.Title)
	out.WriteString("Do this step, and not the rest of the spec. What there is of it already stays, and isn't built again. Leave the boxes in the spec as they are: they are ticked once I have accepted the work.\n")
	addKnown(&out, card)
	if len(made.Undecided) > 0 {
		out.WriteString("\nThe spec leaves these open. Ask me about those that matter to this step:\n\n")
		for _, each := range made.Undecided {
			out.WriteString("- " + plainLine(each.Text) + "\n")
		}
	}
	return strings.TrimSpace(out.String())
}

// talksAbout is what the agent is asked for a card that is done.
func talksAbout(made *guide.Guide, card *guide.Card) string {
	var out strings.Builder
	fmt.Fprintf(&out, "I want to talk about this part of the spec in %s: %s\n\n", made.Path, card.Title)
	out.WriteString("It seems to be done, so don't plan or change anything unless I ask for it. Say in short what it does and how it stands now, and then ask me what I want to talk about.\n")
	addKnown(&out, card)
	return strings.TrimSpace(out.String())
}

// addKnown adds what the spec says of a card, and what was found of it in the code.
func addKnown(out *strings.Builder, card *guide.Card) {
	fmt.Fprintf(out, "\nWhat the spec says of it:\n\n%s\n", card.Words())
	check := card.Check
	if check == nil {
		return
	}
	fmt.Fprintf(out, "\nWhat was found when it was looked for in the code, on %s:\n\n", check.When.Local().Format("2 Jan 2006"))
	for _, each := range check.Claims {
		fmt.Fprintf(out, "- %s: %s", each.Found, each.Says)
		if each.Note != "" {
			out.WriteString(". " + each.Note)
		}
		for _, spot := range each.Code {
			fmt.Fprintf(out, " (%s, line %d)", spot.File, spot.First)
		}
		out.WriteString("\n")
	}
}

// workOn is the session that goes on with a card, the latest; nil for none.
func (app *app) workOn(made *guide.Guide, card *guide.Card) *question.Answer {
	for _, each := range slices.Backward(app.project.Answers) {
		if step := each.Step; step != nil && !each.Discarded && step.Spec == made.Path && (step.Title == card.Title || step.Line != "" && step.Line == card.Box()) {
			return each
		}
	}
	return nil
}

// canBegin says a session can begin from a card. The spec made here has its own way of
// being built.
func (app *app) canBegin(made *guide.Guide, card *guide.Card) bool {
	return !app.demo && made.Path != "" && app.project.Folder != "" && !card.Gone()
}

// cardDone says nothing is known to be left of a card. What was found in the code counts
// before what the spec says, which may only not be ticked off.
func cardDone(card *guide.Card) bool {
	check := card.Check
	if check == nil || len(check.Claims) == 0 {
		return card.Status == guide.Done
	}
	if card.Status == guide.Done {
		return check.Count(guide.Missing)+check.Count(guide.Partly) == 0
	}
	return check.Count(guide.There) == len(check.Claims)
}

// goOnWith makes a card a piece of work. Claude says first what it takes it to be, and
// nothing is built before the user has seen a plan.
func (app *app) goOnWith(made *guide.Guide, card *guide.Card) {
	asked := question.Ask(app.project.Answers, &question.Template{Title: card.Title}, goesOnWith(made, card), app.now())
	asked.Free, asked.Step = true, &question.Step{Spec: made.Path, Title: card.Title, Line: card.Box()}
	app.guides.close()
	app.ask(asked)
}

// talkAbout begins a conversation about a card that is done. It is no step: it isn't work
// on the card, and has no box to tick.
func (app *app) talkAbout(made *guide.Guide, card *guide.Card) {
	asked := question.Ask(app.project.Answers, &question.Template{Title: card.Title}, talksAbout(made, card), app.now())
	asked.Free = true
	app.guides.close()
	app.ask(asked)
}

// addGoOn is the way from a card to work on it, or to the work there is, and to talk about
// it when it is done.
func (shown *guideWindow) addGoOn(made *guide.Guide, card *guide.Card) {
	app, theme := shown.app, shown.app.palette
	if work := app.workOn(made, card); work != nil {
		state, _ := app.standing(work)
		shown.body.AddChild(app.wrapped(app.kit, "There is work on it: "+state, theme.Text, &shown.inside))
		going := app.button("Go to the work", "The session it is in", theme.Accent, theme.OnKind, func() {
			shown.close()
			app.openSession(work.ID)
		})
		ways := []widget.PreferredSizeLocateableWidget{going}
		switch {
		case app.stage(work) != keptIt || !app.canBegin(made, card):
		case cardDone(card):
			ways = append(ways, app.kit.FlatButton(talkAboutIt, talkAboutSays, func() { app.talkAbout(made, card) }))
		default:
			ways = append(ways, app.kit.FlatButton("Continue with what is left", continueSays, func() { app.goOnWith(made, card) }))
		}
		shown.body.AddChild(app.flow(&shown.inside, ways...))
		return
	}
	switch {
	case !app.canBegin(made, card):
	case cardDone(card):
		shown.body.AddChild(app.flow(&shown.inside, app.button(talkAboutIt, talkAboutSays, theme.Button, theme.Text, func() { app.talkAbout(made, card) })))
	default:
		shown.body.AddChild(app.flow(&shown.inside, app.button("Continue with this", continueSays, theme.Accent, theme.OnKind, func() { app.goOnWith(made, card) })))
	}
}

const (
	talkAboutIt   = "Start a conversation about this"
	talkAboutSays = "It seems to be done. Claude says how it stands, and you say what you want to talk about"
)

const continueSays = "Claude says what it understands first, then there is a plan. Nothing is built before you say so"

// stepOf is the step of a spec that a build is for; nil for none.
func (app *app) stepOf(made *build.Build) *question.Step {
	for _, each := range app.project.Answers {
		if each.Step != nil && each.Job() == made.Iteration {
			return each.Step
		}
	}
	return nil
}

// toTick is a line whose box can be ticked, and where.
type toTick struct {
	folder string
	path   string
	line   string
	number int
}

// tickable finds the line of the step that accepted work was for, while its box is open:
// in the work's own copy until it is committed, so that it goes along, and once it is kept
// in the application's folder. Between the two it waits, as a change now would hold up
// the merge.
func (app *app) tickable(made *build.Build) (toTick, bool) {
	step := app.stepOf(made)
	if app.demo || step == nil || step.Line == "" || !app.approved(made) || codebase.SpecProblem(step.Spec) != "" {
		return toTick{}, false
	}
	folder := ""
	switch {
	case kept(made):
		folder = app.project.Folder
	case !made.Removed && made.Committed.IsZero():
		folder = made.Folder
	}
	if folder == "" {
		return toTick{}, false
	}
	text, err := codebase.Read(folder, step.Spec)
	if err != nil {
		return toTick{}, false // a copy has only what was committed
	}
	line, number, open := guide.OpenBox(text, step.Line)
	return toTick{folder: folder, path: step.Spec, line: line, number: number}, open
}

// tickOff ticks the box once the user has seen the line.
func (app *app) tickOff(made *build.Build) {
	at, open := app.tickable(made)
	if !open {
		app.window.Notices.Notify("It is ticked off already")
		app.refresh()
		return
	}
	along := "It goes along when the work is committed."
	if kept(made) {
		along = "The work is in your app already, so this is a change of its own in your folder, to commit when you like."
	}
	app.window.Ask(widgets.Question{
		Title: "Tick it off in the spec?", Yes: "Tick it off", No: "Not yet",
		Text: fmt.Sprintf("Line %d of %s:\n\n%s\n\nOnly its box is ticked, nothing else is changed. %s", at.number, at.path, brief(strings.TrimSpace(at.line), 200), along),
	}, func() {
		app.examine(made.Iteration)
		if !app.approved(made) {
			app.window.Notices.Notify("The work was changed since you accepted it")
			app.refresh()
			return
		}
		if err := codebase.Tick(at.folder, at.path, at.number, at.line); err != nil {
			app.window.Notices.Notify(sentence(err.Error()))
			app.refresh()
			return
		}
		if at.folder == made.Folder && !made.Removed {
			app.stillAccepted(made)
			app.examine(made.Iteration)
		}
		if app.page == onKeep {
			app.keeping.look()
		}
		app.window.Notices.Notify("Ticked off in " + at.path)
		app.refresh()
	})
}

// addTick offers it where the work is kept.
func (page *keepPage) addTick(made *build.Build) {
	app, theme := page.app, page.app.palette
	at, open := app.tickable(made)
	if !open {
		return
	}
	box := page.box(theme.Iteration, "The spec has it open still")
	page.say(box, at.path+", line "+fmt.Sprint(at.number)+": "+brief(plainLine(at.line), 160), theme.Text)
	box.AddChild(app.flow(&page.inside, app.button("Tick it off…", "You see the line first", theme.Button, theme.Text, func() { app.tickOff(made) })))
}

// addStep leads from a session to the step of the spec it is for.
func (list *besideList) addStep(step *question.Step) {
	if step == nil {
		return
	}
	app := list.app
	list.content.AddChild(app.wrapped(app.strong, "A step of a spec", app.palette.Text, &list.inside))
	list.addMarked(nil, app.icon(markSpec, app.palette.Accent), step.Title+" · "+step.Spec, "Shows its card", false, func() { app.guides.showStep(step) })
}

// showStep shows the card of a step, or the whole when it has none any more.
func (shown *guideWindow) showStep(step *question.Step) {
	app := shown.app
	made := app.guideOf(step.Spec)
	if made == nil {
		app.window.Notices.Notify("What was explained of " + step.Spec + " is gone")
		return
	}
	at := slices.IndexFunc(made.Cards, func(card *guide.Card) bool { return card.Title == step.Title })
	if at < 0 && step.Line != "" {
		at = slices.IndexFunc(made.Cards, func(card *guide.Card) bool { return card.Box() == step.Line })
	}
	made.At = at + 1
	shown.picked, shown.path, shown.linger = true, step.Spec, 0
	shown.open()
}
