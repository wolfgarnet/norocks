package main

import (
	"image/color"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/part"
)

// scope is whose parts are worked on: those on show, else the spec's.
func (app *app) scope() string {
	if app.page == onSpecify {
		return app.specify.scope
	}
	if app.showsSpec() {
		return app.session.scope
	}
	return ""
}

// showScope shows the parts of a scope.
func (app *app) showScope(scope string) {
	page := app.specify
	if id, reviewed := part.Reviewed(scope); reviewed && (app.examined[id].build == nil || app.examined[id].build != app.build(id)) {
		app.examine(id)
	}
	if page.scope != scope {
		app.leaveEditors()
		page.scope, page.picked, page.writing = scope, "", nil
		page.filter.Show(showAll)
		page.pickNext()
	}
	app.show(onSpecify)
}

// accepted says an iteration is one to build.
func (app *app) accepted(id string) bool {
	found := app.board.Find(id)
	return found != nil && found.State == part.Accepted
}

// parts are those of the scope, whatever the filter shows.
func (page *specifyPage) parts() []*part.Part { return page.app.board.In(page.scope).Parts }

// text is what grows from the parts, as Markdown.
func (page *specifyPage) text() string {
	board, name := page.app.board, page.app.project.SpecTitle()
	spec := board.In("").Spec(name)
	switch page.scope {
	case "":
		if spec == (&part.Board{}).Spec(name) {
			spec += "\nThe spec grows here, from what you accept, answer and write. Nothing else gets in.\n"
		}
		return spec
	case part.Listed:
		plan := board.Plan()
		if plan == "" {
			plan = "The iterations you accept are listed here, in order.\n"
		}
		return "# The iterations\n\n" + plan + "\n" + spec
	}
	if id, reviewed := part.Reviewed(page.scope); reviewed {
		return page.app.reviewText(id)
	}
	plan := board.PlanOf(page.scope)
	if len(board.In(page.scope).Parts) == 0 {
		plan += "\nThe plan grows here, from what you accept, answer and write.\n"
	}
	return plan
}

// makeHeading says whose parts are shown, when they aren't the spec's.
func (page *specifyPage) makeHeading() {
	app, theme := page.app, page.app.palette
	page.heading.RemoveChildren()
	if page.scope == "" {
		return
	}
	page.heading.AddChild(app.wrapped(app.large, app.board.ScopeName(page.scope), theme.Strong, &page.bar))
	if page.scope == part.Listed {
		return
	}
	if id, reviewed := part.Reviewed(page.scope); reviewed {
		page.makeReviewHeading(id)
		return
	}
	if app.board.Planned(page.scope) {
		page.heading.AddChild(app.wrapped(app.kit, "✓ The plan is settled: it can be built.", theme.Requirement, &page.bar))
	}
	var buttons []widget.PreferredSizeLocateableWidget
	if app.board.Planned(page.scope) || app.build(page.scope) != nil {
		buttons = append(buttons, app.button(app.buildLabel(page.scope), "Ctrl+7", theme.Accent, theme.OnKind, func() { app.showBuild(page.scope) }))
	}
	page.heading.AddChild(app.flow(&page.bar, append(buttons, app.kit.FlatButton("← All iterations", "Ctrl+6", func() { app.showScope(part.Listed) }))...))
}

// makeBeginning is what an empty scope shows: what comes here, and the
// button that asks for it.
func (page *specifyPage) makeBeginning() *widget.Container {
	app, theme := page.app, page.app.palette
	box := app.column(8, app.kit.InsetsSimple(20))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Raised, theme.Iteration, int(cardRadius*scale), int(5*scale))
	})
	say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
	ask := func(label string) {
		if app.settling() {
			box.AddChild(app.flow(&page.inside, app.button(label, "Ctrl+Enter. The agent reads, and changes nothing", theme.Iteration, theme.OnKind, app.send)))
		}
	}
	spec := app.board.In("")
	switch {
	case page.scope == part.Listed && len(spec.Parts) == 0:
		say("The iterations come from the spec, and there is none yet. Describe the app first.", theme.Text)
	case page.scope == part.Listed:
		say("The agent proposes what to build first, and what after that. You accept, change, divide and reorder.", theme.Text)
		if open := len(spec.LeftOpen()); open > 0 {
			say(sentence(counted(open, "part"))+" of the spec still open. You can go on anyway: the agent builds on what is settled, and asks where the rest matters.", theme.Note)
		}
		ask("Propose the iterations")
	case !app.accepted(page.scope):
		say("Accept the iteration first: then it can be planned.", theme.Text)
	default:
		say("The agent plans what will be done, and asks you for every decision it takes. Nothing is built.", theme.Text)
		ask("Plan it")
	}
	return box
}

// planLabel is the button that opens an iteration's plan: how far it is.
func (app *app) planLabel(id string) string {
	plan := app.board.In(id)
	switch open := len(plan.LeftOpen()); {
	case app.asking != nil && app.asking.scope == id:
		return "Its plan · on its way…"
	case len(plan.Parts) == 0:
		return "Plan it…"
	case app.board.Planned(id):
		return "✓ Its plan"
	case open > 0:
		return "Its plan · " + counted(open, "part") + " open"
	}
	return "Its plan · to send"
}

// iterationButtons are what an iteration has besides the actions of any
// part.
func (page *specifyPage) iterationButtons(shown *part.Part, kind color.Color) []widget.PreferredSizeLocateableWidget {
	app := page.app
	var buttons []widget.PreferredSizeLocateableWidget
	if shown.Kind == part.Iteration && (shown.State == part.Accepted || len(app.board.In(shown.ID).Parts) > 0) {
		buttons = append(buttons, app.button(app.planLabel(shown.ID), "What is done in it, and the decisions it takes", kind, app.palette.OnKind, func() { app.showScope(shown.ID) }))
	}
	if made := app.build(shown.ID); shown.Kind == part.Iteration && made != nil {
		buttons = append(buttons, app.kit.FlatButton(app.reviewLabel(made), "What was decided in the work without you", func() { app.showReview(shown.ID) }), app.kit.FlatButton(app.buildLabel(shown.ID), "What the agent did, and where", func() { app.showBuild(shown.ID) }))
	}
	if made := app.build(shown.ID); shown.Kind == part.Iteration && made != nil && app.approved(made) {
		buttons = append(buttons, app.kit.FlatButton(app.keepLabel(made), "Commit, merge and push, each when you say so", func() { app.showKeep(shown.ID) }))
	}
	if !shown.Allows(part.Move) {
		return buttons
	}
	number := app.board.Number(shown.ID)
	if number > 1 {
		buttons = append(buttons, app.kit.FlatButton("▲ Earlier", "Build it before the one ahead of it", func() { page.move(shown.ID, -1) }))
	}
	if number < len(app.board.Iterations()) {
		buttons = append(buttons, app.kit.FlatButton("▼ Later", "Build it after the next one", func() { page.move(shown.ID, 1) }))
	}
	return buttons
}

// iterationItems are the same, for the menu.
func (page *specifyPage) iterationItems(id string) []menu.Item {
	return []menu.Item{
		{Name: "Its plan…", Run: func() { page.app.showScope(id) }},
		{Name: "Earlier", Run: func() { page.move(id, -1) }},
		{Name: "Later", Run: func() { page.move(id, 1) }},
	}
}

// move changes an iteration's place among the others.
func (page *specifyPage) move(id string, direction int) {
	app := page.app
	if !app.settling() {
		app.window.Notices.Notify("The reply is still on its way")
		return
	}
	if err := app.change("Move", func() error { return app.board.Move(id, direction) }); err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	page.picked, page.scrollWait = id, scrollTicks
	app.refresh()
}
