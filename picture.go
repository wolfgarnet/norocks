package main

import (
	"fmt"
	"image/color"
	"slices"
	"strconv"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
)

const (
	// tileRoom is the least a tile of a poster takes, and boxRoom a box.
	tileRoom = 160
	boxRoom  = 240
	// bannerIcons is how many steps have their icon on the banner.
	bannerIcons = 3
)

// showsPicture says a plan as a picture is on show, which takes the whole
// width.
func (app *app) showsPicture() bool {
	return app.page == onSession && app.session != nil && app.session.pictured
}

// drawnScope is the plan that would show as a picture now; "" for none.
func (page *sessionPage) drawnScope() string {
	app := page.app
	if page.spec {
		if page.scope != "" && page.scope != part.Listed && (page.looksBack || app.specStage(page.scope) == planned) {
			return page.scope
		}
		return ""
	}
	if answer := app.answer(page.current); answer != nil && (page.looksBack || app.stage(answer) == planned) {
		return answer.Job()
	}
	return ""
}

// lookPictured finds whether a plan is to be drawn on the screen being made.
func (page *sessionPage) lookPictured() {
	app := page.app
	scope := page.drawnScope()
	pictured := scope != "" && (app.drawnPlans || page.looksBack) && len(app.board.Steps(scope)) > 0
	page.looksBack = page.looksBack && pictured // the steps may have gone
	if page.naming = nil; pictured != page.pictured {
		page.pictured = pictured
		page.container.RequestRelayout()
	}
}

// draws shows plans in another way, from now on.
func (page *sessionPage) draws(drawn bool, poster bool) {
	app := page.app
	app.drawnPlans = drawn
	if drawn {
		app.posters = poster
	}
	page.stop = ""
	app.saveSizes()
	app.refresh()
}

func (page *sessionPage) drawnButton() widget.PreferredSizeLocateableWidget {
	return page.other("Show as a picture", "The goal, the steps to it, and what to know", func() { page.draws(true, page.app.posters) })
}

// tellSteps tells what will be done.
func (page *sessionPage) tellSteps(scope string) {
	page.say("Claude will", page.app.palette.Dim)
	for index, each := range page.app.board.Steps(scope) {
		page.say(fmt.Sprintf("%d.  %s", index+1, each.Title), page.app.palette.Strong)
		if each.Body != "" {
			page.say(each.Body, page.app.palette.Text)
		}
		page.app.addCrosses(page.content, each, &page.inside)
		page.app.addCode(page.content, each.Scope, each.Title, each.Code, &page.inside)
	}
}

// addLeftOut tells what isn't part of a plan: it is agreed to with the rest.
func (page *sessionPage) addLeftOut(scope string) {
	points := page.app.board.Find(scope).Aim.LeftOut
	if len(points) == 0 {
		return
	}
	page.say("Not part of this", page.app.palette.Dim)
	for _, each := range points {
		page.say("•  "+each, page.app.palette.Text)
	}
}

// makePicture shows a plan as a picture, and gives the name of which. again
// opens something decided anew.
func (page *sessionPage) makePicture(scope string, again func(id string) error) string {
	app := page.app
	job, steps := app.board.Find(scope), app.board.Steps(scope)
	if !slices.ContainsFunc(steps, func(each *part.Part) bool { return each.ID == page.stop }) {
		page.stop = ""
	}
	name := "journey"
	if app.posters {
		name = "poster"
	}
	page.addViews()
	about, whole := app.board.AboutSteps(scope)
	if app.posters {
		page.makePoster(job, steps)
	} else {
		if page.stop == "" {
			page.stop = steps[0].ID
		}
		page.makeJourney(job, steps, about)
	}
	for index, each := range steps {
		if each.ID == page.stop {
			page.addStep(index, each, about[each.ID], again)
		}
	}
	if app.posters {
		page.addBoxes(scope)
	} else {
		page.addRest(job, whole)
	}
	page.addNaming(scope, job, steps)
	return name
}

// addViews are the ways to see a plan, the one on show lit.
func (page *sessionPage) addViews() {
	app := page.app
	view := func(label string, tip string, lit bool, run func()) widget.PreferredSizeLocateableWidget {
		if lit {
			return page.main(label, tip, run)
		}
		return page.other(label, tip, run)
	}
	views := []widget.PreferredSizeLocateableWidget{
		view("Journey", "The way from today to the goal", !app.posters, func() { page.draws(true, false) }),
		view("Poster", "All of it at a glance", app.posters, func() { page.draws(true, true) }),
	}
	if !page.looksBack {
		views = append(views, view("Text", "All of it in words", false, func() { page.draws(false, false) }))
	}
	page.offers(page.content, views...)
}

// goalOf is what a plan leads to in few words, or else what it is called.
func goalOf(job *part.Part) string {
	if job.Aim.Goal != "" {
		return job.Aim.Goal
	}
	return job.Title
}

func nameOf(step *part.Part) string {
	if step.Name != "" {
		return step.Name
	}
	return brief(step.Title, 40)
}

// makeJourney is the way from today to the goal, with a stop for each step.
func (page *sessionPage) makeJourney(job *part.Part, steps []*part.Part, about map[string][]*part.Part) {
	app, theme := page.app, page.app.palette
	points := func(size float64) int { return int(size * app.kit.Factor()) }
	page.large(goalOf(job))
	if job.Meaning != "" {
		page.say(job.Meaning, theme.Text)
	}
	today := "Today"
	if job.Aim.Today != "" {
		today += "\n" + job.Aim.Today
	}
	stops := []stop{{look: disc{icon: iconToday, size: points(stopSize), ink: theme.Dim, ground: theme.Raised, rim: theme.Dim, dashed: true}, name: today, dim: true}}
	for index, each := range steps {
		look := disc{icon: iconOf(each), size: points(stopSize), ink: theme.Step, ground: theme.Raised, rim: theme.Step}
		if each.ID == page.stop {
			look.ink, look.ground = theme.OnKind, theme.Step
		}
		warns := ""
		known, open := 0, 0
		for _, other := range append([]*part.Part{each}, about[each.ID]...) {
			switch {
			case page.open(other):
				open++
			case toKnow(other):
				known++
			}
		}
		if known > 0 {
			warns = counted(known, "thing") + " to know"
		}
		if open > 0 {
			warns = fmt.Sprintf("%d to decide", open) // comes first
		}
		stops = append(stops, stop{
			look: look, number: strconv.Itoa(index + 1), name: fmt.Sprintf("%d. %s", index+1, nameOf(each)), warns: warns,
			press: func() { page.look(each.ID) },
		})
	}
	stops = append(stops, stop{look: disc{icon: iconGoal, size: points(goalSize), ink: theme.OnKind, ground: theme.Accent, rim: theme.Accent}, name: "The goal"})
	came := page.news.came("trail/" + job.ID + "/" + goalOf(job))
	page.content.AddChild(app.trail(stops, came, &page.inside))
}

// look shows a step in the picture; on a poster pressed again, it is put away.
func (page *sessionPage) look(id string) {
	if page.app.posters && page.stop == id {
		id = ""
	}
	page.stop = id
	page.app.refresh()
}

// step goes to the step before or after the one looked at.
func (page *sessionPage) step(by int) {
	steps := page.app.board.Steps(page.drawnScope())
	if len(steps) == 0 {
		return
	}
	at := slices.IndexFunc(steps, func(each *part.Part) bool { return each.ID == page.stop })
	if at < 0 && by < 0 {
		at = 1 // to the first, whichever way
	}
	page.stop = steps[max(0, min(len(steps)-1, at+by))].ID
	page.app.refresh()
}

// toKnow says something in a plan is a remark: it was not for the user to
// decide.
func toKnow(shown *part.Part) bool { return shown.Kind == part.Risk || shown.Kind == part.Note }

// boxed is a box of its own on the picture.
func (page *sessionPage) boxed(edge color.Color) *widget.Container {
	app := page.app
	box := app.column(8, app.kit.InsetsSimple(20))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		if edge == nil {
			return widgets.RoundedImage(app.palette.Raised, nil, int(cardRadius*scale), 0)
		}
		return widgets.EdgedImage(app.palette.Raised, edge, int(cardRadius*scale), max(1, int(scale)))
	})
	return box
}

// addStep shows all of a step, with what was decided for it and what to know.
func (page *sessionPage) addStep(index int, step *part.Part, about []*part.Part, again func(id string) error) {
	app, theme := page.app, page.app.palette
	whole, box := page.content, page.boxed(theme.Border)
	box.AddChild(
		app.wrapped(app.small, fmt.Sprintf("Step %d", index+1), theme.Step, &page.within),
		app.wrapped(app.strong, step.Title, theme.Strong, &page.within),
	)
	if step.Body != "" {
		box.AddChild(app.wrapped(app.kit, step.Body, theme.Text, &page.within))
	}
	app.addCode(box, step.Scope, step.Title, step.Code, &page.within)
	page.content = box
	for _, each := range append([]*part.Part{step}, about...) {
		if page.open(each) {
			page.addOpen(box, each)
		}
	}
	for _, each := range about {
		if !toKnow(each) && !page.open(each) {
			page.addSettled(each, again)
		}
	}
	for _, each := range about {
		if toKnow(each) && !page.open(each) {
			app.addRemark(box, each)
		}
	}
	page.content = whole
	box.AddChild(app.flow(&page.within, page.discuss(step)))
	whole.AddChild(box)
}

// addPoint is a line with an icon before it.
func (app *app) addPoint(onto *widget.Container, mark glyph, ink color.Color, text string, more string) {
	words := app.column(4, app.kit.InsetsSimple(0))
	words.AddChild(app.wrapped(app.kit, text, app.palette.Text, &slot{}))
	if more != "" {
		words.AddChild(app.wrapped(app.kit, more, app.palette.Dim, &slot{}))
	}
	icon := app.icon(mark, ink)
	size := icon.Image.Bounds().Dx()
	// Beside the first line, however many there are.
	icon.GetWidget().LayoutData = widget.GridLayoutData{MaxWidth: size, MaxHeight: size, VerticalPosition: widget.GridLayoutPositionStart}
	onto.AddChild(app.ends(icon, words, app.column(0, app.kit.InsetsSimple(0))))
}

func (app *app) addRemark(onto *widget.Container, shown *part.Part) {
	mark, ink := markWarning, app.palette.Note
	if shown.Kind == part.Note {
		mark = markWords
	}
	app.addPoint(onto, mark, ink, shown.Title, shown.Body)
	app.addFigure(onto, shown.Figure, nil, &slot{})
	app.addCode(onto, shown.Scope, shown.Title, shown.Code, &slot{})
}

// besideEachOther puts boxes next to each other as far as there is room.
func (page *sessionPage) besideEachOther(boxes []*widget.Container) {
	app := page.app
	if len(boxes) == 0 {
		return
	}
	columns := max(1, min(len(boxes), int(page.room()/app.kit.Factor())/boxRoom))
	stretch := slices.Repeat([]bool{true}, columns)
	grid := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(12, 12, widget.GridLayoutOpts.Columns(columns), widget.GridLayoutOpts.Stretch(stretch, nil))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	for _, each := range boxes {
		grid.AddChild(each)
	}
	page.content.AddChild(grid)
}

// listed is a box with a title and what add puts under it.
func (page *sessionPage) listed(title string, add func(box *widget.Container)) *widget.Container {
	box := page.boxed(nil)
	box.AddChild(page.app.wrapped(page.app.strong, title, page.app.palette.Strong, &slot{}))
	add(box)
	return box
}

func (page *sessionPage) leftOutBox(job *part.Part) *widget.Container {
	return page.listed("Not part of this", func(box *widget.Container) {
		for _, each := range job.Aim.LeftOut {
			page.app.addPoint(box, markLeftOut, page.app.palette.Dim, each, "")
		}
	})
}

// addRest is what belongs to no single step, under the path.
func (page *sessionPage) addRest(job *part.Part, whole []*part.Part) {
	app := page.app
	var boxes []*widget.Container
	if len(whole) > 0 {
		boxes = append(boxes, page.listed("Goes for all of it", func(box *widget.Container) {
			for _, each := range whole {
				if page.open(each) {
					page.addOpen(box, each)
				} else if toKnow(each) {
					app.addRemark(box, each)
				} else {
					app.addPoint(box, markDone, app.palette.Done, decided(each), "")
				}
			}
		}))
	}
	if len(job.Aim.LeftOut) > 0 {
		boxes = append(boxes, page.leftOutBox(job))
	}
	page.besideEachOther(boxes)
}

// makePoster is the goal on a banner, and a tile for each step.
func (page *sessionPage) makePoster(job *part.Part, steps []*part.Part) {
	app, theme := page.app, page.app.palette
	banner := app.column(0, app.kit.InsetsSimple(32))
	app.kit.Background(banner, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Accent, nil, int(cardRadius*scale), 0)
	})
	words := app.column(8, app.kit.InsetsSimple(0))
	words.AddChild(app.wrapped(app.large, goalOf(job), theme.OnKind, &slot{}))
	if job.Meaning != "" {
		words.AddChild(app.wrapped(app.kit, job.Meaning, theme.OnKind, &slot{}))
	}
	icons := widget.NewContainer(widget.ContainerOpts.Layout(app.kit.RowLayout(20, widget.RowLayoutOpts.Direction(widget.DirectionHorizontal))))
	if room := page.room() / app.kit.Factor(); room >= 3*boxRoom {
		for _, each := range steps {
			if icon := iconOf(each); icon != "" && len(icons.Children()) < bannerIcons {
				icons.AddChild(app.picture(icon, 56, theme.OnKind))
			}
		}
	}
	banner.AddChild(app.ends(app.column(0, app.kit.InsetsSimple(0)), words, icons))
	page.content.AddChild(banner)

	columns := max(1, min(len(steps), int(page.room()/app.kit.Factor())/tileRoom))
	tiles := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(12, 12, widget.GridLayoutOpts.Columns(columns), widget.GridLayoutOpts.Stretch(slices.Repeat([]bool{true}, columns), nil))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	for index, each := range steps {
		tiles.AddChild(page.tile(index, each))
	}
	page.content.AddChild(tiles)
}

// tile is a step on a poster, to press for all of it.
func (page *sessionPage) tile(index int, step *part.Part) *widget.Container {
	app, theme := page.app, page.app.palette
	tile := app.column(8, app.kit.Insets(12, 12, 12, 12))
	app.lightsUp(tile, func(over bool) (color.Color, color.Color) {
		if step.ID == page.stop {
			return mix(theme.Step, theme.Raised, 0.16), theme.Step
		}
		if over {
			return mix(theme.Step, theme.Raised, 0.08), theme.Step
		}
		return theme.Raised, theme.Raised
	})
	tile.GetWidget().MouseButtonClickedEvent.AddHandler(func(any) { page.look(step.ID) })
	number := app.wrapped(app.strong, strconv.Itoa(index+1), theme.Step, &slot{})
	if icon := iconOf(step); icon != "" {
		tile.AddChild(app.ends(app.picture(icon, 40, theme.Step), number, app.column(0, app.kit.InsetsSimple(0))))
	} else {
		tile.AddChild(number)
	}
	tile.AddChild(app.wrapped(app.strong, nameOf(step), theme.Strong, &slot{}))
	return tile
}

// addBoxes are what was decided, what to know and what isn't part of it.
func (page *sessionPage) addBoxes(scope string) {
	app := page.app
	var boxes []*widget.Container
	if open := page.toDecide(scope); len(open) > 0 {
		boxes = append(boxes, page.listed("Left to decide", func(box *widget.Container) {
			for _, each := range open {
				page.addOpen(box, each)
			}
		}))
	}
	if chosen := app.board.DecidedIn(scope); len(chosen) > 0 {
		boxes = append(boxes, page.listed("You chose", func(box *widget.Container) {
			for _, each := range chosen {
				app.addPoint(box, markDone, app.palette.Done, decided(each), "")
			}
		}))
	}
	if known := slices.DeleteFunc(slices.Clone(app.board.In(scope).Parts), func(each *part.Part) bool { return !toKnow(each) || !each.Stands() || page.open(each) }); len(known) > 0 {
		boxes = append(boxes, page.listed("Good to know", func(box *widget.Container) {
			for _, each := range known {
				app.addRemark(box, each)
			}
		}))
	}
	if job := app.board.Find(scope); len(job.Aim.LeftOut) > 0 {
		boxes = append(boxes, page.leftOutBox(job))
	}
	page.besideEachOther(boxes)
}

// lookBack shows a plan apart from where the session stands: that of work
// that is begun, or one with things left to decide.
func (page *sessionPage) lookBack(scope string) string {
	app := page.app
	says, back := "This is the plan. It doesn't say how far the work is.", "Back to the work"
	if app.build(scope) == nil {
		says, back = "This is the plan so far. What you decide may change it.", "Back"
		if count := len(page.toDecide(scope)); count > 0 {
			says, back = "This is the plan so far, with "+counted(count, "thing")+" left to decide. What you decide may change it.", "Back to the questions"
		}
	}
	page.say(says, app.palette.Dim)
	name := "plan/" + page.makePicture(scope, nil)
	page.offers(page.foot, page.main(back, "Escape", page.stopLooking))
	return name
}

func (page *sessionPage) lookAtPlan() {
	page.app.leaveEditors() // there is nothing to write in there
	page.looksBack = true
	page.app.refresh()
}

// toDecide is what of a plan waits for the user.
func (page *sessionPage) toDecide(scope string) []*part.Part {
	return slices.DeleteFunc(slices.Clone(page.app.board.In(scope).Parts), func(each *part.Part) bool { return !page.open(each) })
}

// open says something in a plan is still the user's to decide. In a session a
// risk is only told of; in the spec it is settled as the rest.
func (page *sessionPage) open(shown *part.Part) bool {
	return shown.Asks() && (page.spec || shown.Proposal != nil || shown.Kind == part.Question || shown.Kind == part.Decision)
}

// addOpen is a line on something not decided yet, with the way to decide it.
func (page *sessionPage) addOpen(onto *widget.Container, shown *part.Part) {
	page.app.addPoint(onto, markWaiting, page.app.palette.Waits, "To decide: "+shown.Title, "")
	onto.AddChild(page.app.flow(&slot{}, page.other("Decide it", "Asks you about it now", func() {
		page.looksBack, page.stop = false, ""
		if page.spec {
			page.askFirst(shown.ID)
			return
		}
		page.askNow(shown.ID)
	})))
}

func (page *sessionPage) stopLooking() {
	page.looksBack, page.stop = false, ""
	page.app.refresh()
}

// addNaming offers to have a plan from before put in short, while what is new
// in it can still be agreed to.
func (page *sessionPage) addNaming(scope string, job *part.Part, steps []*part.Part) {
	app := page.app
	lacks := job.Aim.Goal == "" || slices.ContainsFunc(steps, func(each *part.Part) bool { return each.Name == "" })
	switch {
	case app.naming != nil && app.naming.scope == scope:
		holder := app.wrapped(app.kit, app.namingProgress(), app.palette.Dim, &page.inside)
		page.naming, _ = holder.Children()[0].(*widget.Text)
		page.content.AddChild(holder)
		page.offers(page.content, page.other("Stop naming", "Nothing is changed", app.stopNaming))
	case !lacks || app.demo || app.build(scope) != nil:
	default:
		if app.namingFailure != "" {
			page.say("The steps were not named: "+app.namingFailure, app.palette.Risk)
		}
		page.offers(page.content, page.other("Have Claude name the steps", "Short names, icons and the goal in a few words. No step is changed", func() { app.nameSteps(scope) }))
	}
}

// nameSteps has the agent put a plan in short.
func (app *app) nameSteps(scope string) {
	if app.naming != nil {
		app.window.Notices.Notify("Claude is naming the steps of another plan: wait for it")
		return
	}
	if app.busy() {
		return
	}
	app.namingFailure = ""
	started, err := app.start(prompt.Picture(app.toldIn(scope), scope), nil)
	if err != nil {
		app.namingFailure = sentence(err.Error())
	} else {
		started.scope = scope
		app.naming = started
	}
	app.refresh()
}

func (app *app) namingProgress() string {
	return fmt.Sprintf("Claude is naming the steps… %d s", app.seconds(app.naming))
}

func (page *sessionPage) pollNaming() {
	if app := page.app; app.naming != nil && page.naming != nil {
		if now := app.namingProgress(); page.naming.Label != now {
			page.naming.Label = now
			app.relayout()
		}
	}
}

func (app *app) stopNaming() {
	if app.naming != nil {
		app.naming.cancel()
		app.naming = nil
		app.refresh()
	}
}

// finishNaming puts the names on the steps, unless the work was begun
// meanwhile: what is left out is agreed to before that.
func (app *app) finishNaming(last agent.Event) {
	scope := app.naming.scope
	app.naming = nil
	aim, labels, err := part.Aim{}, map[string]part.Label(nil), last.Err
	if err == nil {
		aim, labels, err = prompt.ReadPicture(last)
	}
	switch {
	case err != nil:
		app.namingFailure = app.explain(err)
	case app.board.Find(scope) != nil && app.build(scope) == nil:
		if err := app.change("Name the steps", func() error {
			app.board.NameSteps(scope, labels)
			app.board.AimAt(scope, aim)
			return nil
		}); err != nil {
			app.namingFailure = sentence(err.Error())
		}
	}
	app.refresh()
}
