package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	stdimage "image"
	"image/color"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
)

// decidedShown is how many cards the list at the right has; the page with every
// card has the rest.
const decidedShown = 8

// cameNew are the cards of a scope that weren't there before, but for notes,
// which are read as text.
func (app *app) cameNew(scope string, before []string) []string {
	var made []string
	for _, each := range app.board.In(scope).Parts {
		if each.Kind != part.Note && !slices.Contains(before, each.ID) {
			made = append(made, each.ID)
		}
	}
	return made
}

// idsIn are the cards of a scope, by name.
func (app *app) idsIn(scope string) []string {
	var made []string
	for _, each := range app.board.In(scope).Parts {
		made = append(made, each.ID)
	}
	return made
}

// cardLook is how a card stands: its icon and the icon's colour, and in a word
// or two what isn't plain from what it says.
func (app *app) cardLook(shown *part.Part) (glyph, color.Color, string) {
	theme := app.palette
	in := ""
	if shown.Scope == "" {
		in = "in the spec"
	}
	switch {
	case shown.Kind == part.Risk && shown.State == part.Open && shown.Scope != "" && !isReview(shown):
		return markWarning, theme.Risk, "" // to mind, with nothing to press
	case shown.Asks():
		return markWaiting, theme.Waits, strings.TrimSpace("waits for you " + in)
	case shown.State == part.Dropped:
		return markDone, theme.Dim, in
	case shown.State == part.Objected:
		return markWorking, theme.Agent, "Claude is told"
	case shown.Kind == part.Risk:
		return markWarning, theme.Dim, in
	}
	return markDone, theme.Done, in
}

func isReview(shown *part.Part) bool {
	_, review := part.Reviewed(shown.Scope)
	return review
}

// cardLine is what a card says in a line.
func cardLine(shown *part.Part) string {
	if shown.State == part.Objected {
		return strings.TrimRight(shown.Title, ".") + " → " + shown.Outcome
	}
	return decided(shown)
}

// changes is what asks the user about a card again; nil when that would change
// nothing, as in work that is begun.
func (page *sessionPage) changes(shown *part.Part) func(id string) error {
	app := page.app
	if !shown.Allows(part.Reopen) {
		return nil
	}
	if shown.Scope == "" {
		return app.board.Reopen
	}
	answer := app.answer(page.current)
	if answer == nil {
		return nil
	}
	job := answer.Job()
	stands := app.stage(answer)
	again := app.board.Reopen
	switch {
	case shown.Scope == part.Review(job) && (stands == reviewing || stands == changing):
	case shown.Scope == job && app.build(job) == nil && stands != thinking && stands != noReply && stands != dividing:
		if stands != deciding && stands != telling {
			again = app.board.Rethink
		}
	default:
		return nil
	}
	return func(id string) error {
		page.onWork = true
		return again(id)
	}
}

// addCards puts cards in what is said, small, each opened where it is by
// pressing it. The steps are one card, so a long plan stays short.
func (page *sessionPage) addCards(onto *widget.Container, inside *slot, ids []string) {
	app := page.app
	var steps []*part.Part
	gone := 0
	for _, id := range ids {
		found := app.board.Find(id)
		switch {
		case found == nil:
			gone++
		case found.Kind == part.Step && found.Scope != "":
			steps = append(steps, found)
		default:
			page.addCard(onto, inside, found)
		}
	}
	if len(steps) > 0 {
		page.addSteps(onto, inside, ids[0], steps)
	}
	if gone > 0 {
		onto.AddChild(app.wrapped(app.small, "Some of it was planned again since.", app.palette.Dim, inside))
	}
}

// addCard is one card, and where it is.
func (page *sessionPage) addCard(onto *widget.Container, inside *slot, shown *part.Part) {
	app, theme := page.app, page.app.palette
	mark, ink, state := app.cardLook(shown)
	box := page.cardBox(onto, shown.ID, mark, ink, cardLine(shown), state)
	page.cards[shown.ID] = box
	if page.sought != shown.ID {
		page.showSettled(box, shown)
	}
	app.talksOnDouble(box, partTopic(shown.ID), nil)
	onRightPress(box, func(point stdimage.Point) {
		items := append(app.copyItems(cardText(shown)), menu.Separator)
		app.popup.Open(append(items, app.starters(partTopic(shown.ID), shown.Kind)...), point, app.root.GetWidget().Rect, false)
	})
	app.addWaiting(box, partTopic(shown.ID), &page.within)
	if !page.opened[shown.ID] {
		return
	}
	dim := color.Color(theme.Dim)
	if page.sought == shown.ID {
		dim = theme.Text
	}
	say := func(text string, ink color.Color) {
		if text != "" {
			box.AddChild(app.wrapped(app.kit, text, ink, &page.within))
		}
	}
	say(shown.Body, theme.Text)
	say(shown.Why, theme.Text)
	say(shown.Affects, dim)
	app.addFigure(box, shown.Figure, part.Options(shown.Kind, shown.Version()), &page.within)
	app.addCode(box, shown.Scope, shown.Title, shown.Code, &page.within)
	if len(shown.Choices) > 0 {
		say("The choices: "+strings.Join(shown.Choices, ", "), dim)
	}
	for _, each := range shown.Concluded {
		say("You concluded: "+each, theme.Text)
	}
	var buttons []widget.PreferredSizeLocateableWidget
	if again := page.changes(shown); again != nil {
		buttons = append(buttons, page.other("Change", "Asks you again", func() {
			delete(page.opened, shown.ID)
			page.settle("Reopen", func() error { return again(shown.ID) })
		}))
	} else if shown.Scope != "" && shown.Settled() && app.build(shown.Scope) != nil {
		say("The work rests on it. To have it otherwise now, say so below.", dim)
	}
	switch {
	case !shown.Asks():
	case shown.Scope == "":
		buttons = append(buttons, page.other("Settle it", "Shows it in the spec", func() { app.goToPart(shown.ID) }))
	case page.canAsk(shown):
		buttons = append(buttons, page.main("Answer it", "Asks you about it now", func() { page.askNow(shown.ID) }))
	}
	buttons = append(buttons, page.other(app.talkLabel(partTopic(shown.ID), shown.Thread), "A conversation about this alone. A double click does the same", func() { app.talk.open(partTopic(shown.ID)) }))
	box.AddChild(app.flow(&page.within, buttons...))
}

// addSteps is what the agent would do, as one card. first tells it from others.
func (page *sessionPage) addSteps(onto *widget.Container, inside *slot, first string, steps []*part.Part) {
	app, theme := page.app, page.app.palette
	key := "steps/" + first
	box := page.cardBox(onto, key, markSpec, theme.Agent, counted(len(steps), "step"), "")
	if !page.opened[key] {
		return
	}
	for index, each := range steps {
		box.AddChild(app.wrapped(app.strong, fmt.Sprintf("%d.  %s", index+1, each.Title), theme.Strong, &page.within))
		if each.Body != "" {
			box.AddChild(app.wrapped(app.kit, each.Body, theme.Text, &page.within))
		}
		app.addCrosses(box, each, &page.within)
		app.addCode(box, each.Scope, each.Title, each.Code, &page.within)
	}
}

// cardBox is a card's frame and its line. Pressing it opens and closes it.
func (page *sessionPage) cardBox(onto *widget.Container, key string, mark glyph, ink color.Color, line string, state string) *widget.Container {
	app, theme := page.app, page.app.palette
	box := app.column(8, app.kit.Insets(12, 12, 8, 8))
	app.lightsUp(box, func(over bool) (color.Color, color.Color) {
		if over {
			return app.lineColours(true)
		}
		return theme.Background, theme.Border
	})
	stateInk := ink
	if page.sought == key {
		stateInk = theme.Text
		app.kit.Background(box, app.markedImage)
		box.GetWidget().CursorEnterEvent, box.GetWidget().CursorExitEvent = &event.Event{}, &event.Event{} // it stays so under the mouse
	}
	small := widget.NewText(widget.TextOpts.Text(state, app.small.TextFace(), stateInk))
	kit := app.kit
	if page.sought == key {
		kit = app.strong
	}
	box.AddChild(app.ends(app.icon(mark, ink), app.wrapped(kit, line, theme.Text, &page.lines), small))
	box.GetWidget().MouseButtonClickedEvent.AddHandler(func(fired any) {
		click, ok := fired.(*widget.WidgetMouseButtonClickedEventArgs)
		if !ok || click.Button != ebiten.MouseButtonLeft || app.talk.isOpen() ||
			takesPress(box, box.GetWidget().Rect.Min.Add(stdimage.Pt(click.OffsetX, click.OffsetY))) {
			return
		}
		page.opened[key] = !page.opened[key]
		app.refresh()
	})
	onto.AddChild(box)
	return box
}

// lightsUp gives something to press its colours, and others under the mouse.
func (app *app) lightsUp(target *widget.Container, colours func(over bool) (color.Color, color.Color)) {
	background := func(over bool) func(scale float64) *image.NineSlice {
		return func(scale float64) *image.NineSlice {
			fill, edge := colours(over)
			return widgets.EdgedImage(fill, edge, int(pieceRadius*scale), max(1, int(scale)))
		}
	}
	app.kit.Background(target, background(false))
	factor := app.kit.Factor()
	target.GetWidget().CursorHovered = input.CURSOR_POINTER
	target.GetWidget().CursorEnterEvent.AddHandler(func(any) { target.SetBackgroundImage(background(true)(factor)) })
	target.GetWidget().CursorExitEvent.AddHandler(func(any) { target.SetBackgroundImage(background(false)(factor)) })
}

// keepButton makes a card of a part of an answer. It shows while the mouse is
// over that, and has its room all along, so nothing moves.
func (page *sessionPage) keepButton(over *widget.Container, section *question.Section) *widget.Button {
	app := page.app
	button := app.smallMenu("Keep as a card ▼", "Puts it in the spec, for you to settle", func() []menu.Item { return app.asked.specItems(section) })
	button.GetWidget().SetVisibility(widget.Visibility_Hide_Blocking)
	over.GetWidget().CursorEnterEvent.AddHandler(func(any) { button.GetWidget().SetVisibility(widget.Visibility_Show) })
	over.GetWidget().CursorExitEvent.AddHandler(func(any) { button.GetWidget().SetVisibility(widget.Visibility_Hide_Blocking) })
	return button
}

// reviewed are the cards found in a session's work and settled, but for those
// the screen shows itself.
func (app *app) reviewed(answer *question.Answer, stands stage) []*part.Part {
	var made []*part.Part
	for _, job := range answer.Jobs {
		var shown []*part.Part
		if job == answer.Job() && stands == changing {
			shown = app.toCarryOut(app.build(job))
		}
		for _, each := range app.board.In(part.Review(job)).Parts {
			if each.Kind != part.Note && each.Settled() && !slices.Contains(shown, each) {
				made = append(made, each)
			}
		}
	}
	slices.SortStableFunc(made, func(first *part.Part, second *part.Part) int { return first.When.Compare(second.When) })
	return made
}

// decidedHere are a session's questions and choices, those that wait first.
func (app *app) decidedHere(answer *question.Answer) []*part.Part {
	var waits, settled []*part.Part
	for _, job := range answer.Jobs {
		for _, scope := range []string{job, part.Review(job)} {
			for _, each := range app.board.In(scope).Parts {
				switch {
				case each.Kind != part.Question && each.Kind != part.Decision && each.Proposal == nil || each.Replaced():
				case each.Asks():
					waits = append(waits, each)
				default:
					settled = append(settled, each)
				}
			}
		}
	}
	return append(waits, settled...)
}

// canAsk says a card of the session can be asked about now: the agent isn't at
// something that comes first.
func (page *sessionPage) canAsk(shown *part.Part) bool {
	app := page.app
	answer := app.answer(page.current)
	if answer == nil || !shown.Asks() || shown.Kind == part.Risk && !isReview(shown) || shown.Kind == part.Step {
		return false
	}
	job, stands := answer.Job(), app.stage(answer)
	if shown.Scope == part.Review(job) {
		return stands == reviewing || stands == answeredIt && !app.building(job)
	}
	return shown.Scope == job && app.build(job) == nil && stands != thinking && stands != noReply && stands != dividing
}

// askNow asks about a card at once, whatever the session was showing.
func (page *sessionPage) askNow(id string) {
	page.onWork, page.asksFirst = true, id
	page.sought, page.shown = "", "" // the screen begins from what is asked
	page.app.refresh()
}

// seek goes to a card in the conversation, opens it and marks it. One that
// waits is asked about now. Sought again, it closes.
func (page *sessionPage) seek(id string) {
	page.unmarkSoon = 0
	if found := page.app.board.Find(id); found != nil && page.canAsk(found) {
		page.askNow(id)
		return
	}
	if page.sought == id {
		page.sought = ""
		delete(page.opened, id)
		page.app.refresh()
		return
	}
	page.opened[id] = true
	if page.cards[id] == nil {
		page.news.forget()
		page.historyFrom = 0 // it may be further back than what shows
	}
	page.sought, page.soughtSoon = id, scrollTicks
	page.app.refresh()
}

// released unmarks the card sought once something else is clicked. It waits a
// little: what is clicked has to hear of it before it is made again.
func (page *sessionPage) released() {
	if page.sought != "" && page.soughtSoon == 0 {
		page.unmarkSoon = scrollTicks
	}
}

func (page *sessionPage) pollMark() {
	if page.unmarkSoon == 0 {
		return
	}
	if page.unmarkSoon--; page.unmarkSoon == 0 {
		page.sought = ""
		page.app.refresh()
	}
}

// pollSeek scrolls there once it is laid out.
func (page *sessionPage) pollSeek() {
	if page.soughtSoon == 0 {
		return
	}
	if page.soughtSoon--; page.soughtSoon > 0 {
		return
	}
	box := page.cards[page.sought]
	if box == nil {
		page.app.window.Notices.Notify("It is asked about once Claude is done with this")
		page.toNow()
		return
	}
	page.scrollTo(box)
}

// scrollTo shows something that is read, with a little of what is over it.
func (page *sessionPage) scrollTo(target *widget.Container) {
	page.scroll.ScrollBy(-toTheEnd)
	at := target.GetWidget().Rect.Min.Y - page.content.GetWidget().Rect.Min.Y
	page.scroll.ScrollBy(max(0, at-int(historyPeek*page.app.kit.Factor())))
}

// addSoFar shows what was just settled over what is asked next, so it is seen
// to have become a card.
func (page *sessionPage) addSoFar(answer *question.Answer) {
	app := page.app
	parts := app.board.JustDecided(answer.Job())
	if len(parts) == 0 {
		return
	}
	whole := page.news.came("so far")
	var words []string
	for _, each := range parts {
		words = append(words, cardText(each))
	}
	page.addTheirs(whole, strings.Join(words, "\n\n"), nil, false, func(theirs *widget.Container) {
		for _, each := range parts {
			came := page.news.came("settled/" + each.ID)
			if came.Equal(whole) {
				came = time.Time{} // it comes in with the rest
			}
			app.comesIn(theirs, 8, came, func(onto *widget.Container) { page.addCard(onto, &page.theirs, each) })
		}
	})
}

// cardItemsHere is the list at the right as a menu.
func (page *sessionPage) cardItemsHere(answer *question.Answer) []menu.Item {
	app := page.app
	var items []menu.Item
	for _, each := range app.decidedHere(answer) {
		items = append(items, menu.Item{Name: brief(cardLine(each), 70), Run: func() { page.seek(each.ID) }})
	}
	if len(items) > 0 {
		items = append(items, menu.Separator)
	}
	return append(items, menu.Item{Name: "All cards", Run: func() { app.showScope(answer.Job()) }})
}

// happened is something that came up during the work: said, or found and settled.
type happened struct {
	when time.Time
	said said
}
