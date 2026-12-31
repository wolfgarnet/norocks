package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/markdown/document"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/part"
)

// partsWidth is the parts' column before it is dragged and scaled.
const partsWidth = 680

// What the parts shown are.
const (
	showAll     = "all"
	showOpen    = "open"
	showSettled = "settled"
)

// scrollTicks is how long after a change the cards are in place, to scroll
// to the picked one.
const scrollTicks = 3

// writing is a text being written on a part: an answer, an objection, an
// edit or a prompt.
type writing struct {
	id     string
	action part.Action
	editor *editor.Editor
}

// specifyPage is the parts of a scope, the spec's or an iteration's, beside
// what grows from them.
type specifyPage struct {
	app       *app
	container *widget.Container
	// scope is whose parts are shown, as part.Part has it.
	scope  string
	header *widget.Container
	// heading says which scope it is, over the filter; nothing for the spec.
	heading  *widget.Container
	filter   *widgets.Segmented
	cards    *widget.Container
	scroll   *widgets.Scroll
	footer   *widget.Container
	document *document.Document
	// shown are the cards by part, as last made.
	shown map[string]*card
	// picked is the part the keys act on.
	picked  string
	writing *writing
	// scrollWait counts down to scrolling the picked card into view; 0
	// when there is nothing to scroll to.
	scrollWait int
	// inside is the width of a card's inside, and thread of a thread's.
	inside slot
	thread slot
	bar    slot
	notice slot
	// half is the width of a change's side, old or new.
	half slot
	// progress are the texts on how the agent's runs go, by the part they
	// are about, "" for a round.
	progress map[string]*widget.Text
}

func newSpecifyPage(app *app) *specifyPage {
	page := &specifyPage{app: app, shown: map[string]*card{}, progress: map[string]*widget.Text{}}
	kit := app.kit

	page.filter = kit.Segmented([]widgets.Choice{
		{Label: "All", Value: showAll}, {Label: "Open", Value: showOpen}, {Label: "Settled", Value: showSettled},
	}, showAll, func(string) { page.rebuild() })
	page.header = app.column(8, kit.Insets(20, 20, 12, 8))
	page.heading = app.column(8, kit.InsetsSimple(0))
	page.header.AddChild(page.heading, page.filter.Container())
	page.cards = app.column(12, kit.Insets(20, 12, 4, 20))
	page.scroll = kit.Scroll(page.cards)
	page.footer = app.column(8, kit.Insets(20, 20, 8, 12))

	left := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1),
		widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
	)))
	left.AddChild(page.header, page.scroll, page.footer)
	factor := kit.Factor()
	side := widgets.NewSideWidth(left, int(partsWidth*factor), int(8*factor), factor, kit.Theme)
	widgets.Keep(kit, side, func(target *widgets.SideWidth, scale float64) { target.Rescale(scale) })

	// The spec reads as prose: its text in the window's face.
	prose := kit
	prose.Mono = kit.TextFace()
	page.document = document.New(prose)

	page.container = widget.NewContainer(widget.ContainerOpts.Layout(kit.GridLayout(8, 0,
		widget.GridLayoutOpts.Columns(2),
		widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{true}),
	)))
	page.container.AddChild(side, page.document)
	return page
}

// reset forgets what was picked and written.
func (page *specifyPage) reset() {
	page.scope, page.picked, page.writing = "", "", nil
	page.filter.Show(showAll)
}

// visible are the parts the filter shows; the one written on stays.
func (page *specifyPage) visible() []*part.Part {
	var shown []*part.Part
	parts := page.app.board.Parts
	for _, each := range parts[:len(parts)-min(page.app.hidden, len(parts))] {
		if each.Scope != page.scope {
			continue
		}
		written := page.writing != nil && page.writing.id == each.ID
		switch page.filter.Value() {
		case showOpen:
			if each.Settled() && !written {
				continue
			}
		case showSettled:
			if !each.Settled() && !written {
				continue
			}
		}
		shown = append(shown, each)
	}
	return shown
}

// rebuild shows the parts and the spec as they are, the scroll kept.
func (page *specifyPage) rebuild() {
	app := page.app
	reviewed, isReview := part.Reviewed(page.scope)
	if isReview && app.build(reviewed) == nil || !isReview && page.scope != "" && page.scope != part.Listed && app.board.Find(page.scope) == nil {
		page.scope = part.Listed // undone, or taken away
	}
	page.makeHeading()
	offset := page.scroll.Offset()
	page.cards.RemoveChildren()
	clear(page.shown)
	clear(page.progress)
	visible := page.visible()
	for _, each := range visible {
		made := page.makeCard(each)
		page.shown[each.ID] = made
		page.cards.AddChild(made.container)
	}
	first, mine := len(page.parts()) == 0, app.asking == nil || app.asking.scope == page.scope
	switch {
	case first && app.asking != nil && mine:
		page.cards.AddChild(page.makeProgress(&page.inside))
	case first && app.failure != "" && app.failedIn == page.scope:
		page.cards.AddChild(page.makeFailure(&page.inside))
	case first && isReview:
		page.cards.AddChild(page.makeReviewBeginning(reviewed))
	case first && page.scope != "":
		page.cards.AddChild(page.makeBeginning())
	case len(visible) == 0:
		page.cards.AddChild(app.wrapped(app.kit, page.emptyText(), app.palette.Dim, &page.bar))
	}
	// The cards are as tall at once as they will be, so the place holds.
	page.scroll.ScrollBy(offset - page.scroll.Offset())
	page.makeFooter()

	spec := page.text()
	if spec != page.document.Source() {
		at := page.document.Offset()
		page.document.SetText(spec)
		page.document.ScrollBy(at - page.document.Offset())
	}
}

// makeProgress is a card on how the agent's run goes.
func (page *specifyPage) makeProgress(slot *slot) *widget.Container {
	app := page.app
	box := app.column(0, app.kit.InsetsSimple(20))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(app.palette.Raised, app.palette.Accent, int(cardRadius*scale), int(5*scale))
	})
	holder := app.wrapped(app.kit, app.progress(), app.palette.Text, slot)
	page.progress[""], _ = holder.Children()[0].(*widget.Text)
	box.AddChild(holder)
	return box
}

// showProgress changes the text on a run in place, so the rest of the page,
// and a press on Cancel, live on.
func (page *specifyPage) showProgress(id string, text string) {
	if shown := page.progress[id]; shown != nil && shown.Label != text {
		shown.Label = text
		page.app.relayout()
	}
}

// makeFailure says what went wrong, and offers to try again.
func (page *specifyPage) makeFailure(slot *slot) *widget.Container {
	app, theme := page.app, page.app.palette
	box := app.column(8, app.kit.InsetsSimple(20))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Raised, theme.Risk, int(cardRadius*scale), int(5*scale))
	})
	box.AddChild(
		app.wrapped(app.strong, "No reply this time. All you wrote and settled is safe.", theme.Strong, slot),
		app.wrapped(app.kit, app.failure, theme.Text, slot),
		app.flow(slot,
			app.button("Try again", "Ctrl+Enter", theme.Accent, theme.OnKind, app.send),
			app.button("Change the description", "Ctrl+1", theme.Button, theme.Text, func() { app.show(onDescribe) }),
		),
	)
	return box
}

// emptyText says why no part shows.
func (page *specifyPage) emptyText() string {
	switch {
	case len(page.parts()) == 0:
		return "Describe the app first: the reply shows here, in parts."
	case page.filter.Value() == showOpen:
		return "Nothing is open. Send the round to hear what follows from your answers."
	}
	return "Nothing is settled yet."
}

// makeFooter is what waits, by kind, and the button that sends the round.
func (page *specifyPage) makeFooter() {
	app, board := page.app, page.app.board.In(page.scope)
	theme := app.palette
	page.footer.RemoveChildren()
	if app.asking != nil {
		if len(board.Parts) > 0 || app.asking.scope != page.scope {
			page.footer.AddChild(page.makeProgress(&page.notice))
		}
		page.footer.AddChild(app.flow(&page.bar, app.button("Cancel", "Stops the agent; nothing is changed", theme.Button, theme.Text, app.cancelAsking)))
		return
	}
	if len(board.Parts) > 0 && app.failure != "" && app.failedIn == page.scope {
		page.footer.AddChild(page.makeFailure(&page.notice))
	}
	if page.scope != "" && len(board.Parts) == 0 {
		return
	}
	page.addLinkSearch()
	label, fill, ink := "Send round", color.Color(theme.Button), color.Color(theme.Dim)
	if page.scope != "" {
		label = "Check it against the spec"
	}
	if unsent := app.changes(page.scope); unsent > 0 && app.settling() {
		label, fill, ink = "Send round · "+counted(unsent, "change"), theme.Accent, theme.OnKind
	}
	var parts []widget.PreferredSizeLocateableWidget
	if id, reviewed := part.Reviewed(page.scope); reviewed {
		if button := page.reviewSend(id); button != nil {
			parts = append(parts, button)
		}
	} else {
		parts = append(parts, app.button(label, "Sends what you settled and changed together, so the agent sees it as a whole (Ctrl+Enter)", fill, ink, app.send))
	}
	for _, kind := range []part.Kind{part.Question, part.Decision, part.Requirement, part.Risk} {
		if waiting := board.Waiting(kind); waiting > 0 {
			parts = append(parts, app.kit.Chip(fmt.Sprintf("%s open", counted(waiting, lower(kind))), theme.kind(kind)))
		}
	}
	parts = append(parts, app.nextButtons(page.visible())...)
	if page.scope == "" && board.Ready() && app.settling() {
		parts = append(parts, app.button("The spec is ready…", "Check it, and write it to the repository (Ctrl+5)", theme.Requirement, theme.OnKind, func() { app.show(onReady) }))
	}
	page.footer.AddChild(app.flow(&page.bar, parts...))
}

// arrived picks the first part of a reply that asks something, when
// nothing is picked.
func (page *specifyPage) arrived() {
	if found := page.app.board.Find(page.picked); found == nil || found.Settled() {
		page.pickNext()
	}
}

// pickNext picks the next open part after the one picked, or the first; it
// stays when none is open.
func (page *specifyPage) pickNext() {
	parts := page.parts()
	start := 0
	for index, each := range parts {
		if each.ID == page.picked {
			start = index
		}
	}
	for step := range parts {
		if next := parts[(start+step)%len(parts)]; next.Asks() {
			page.picked = next.ID
			page.scrollWait = scrollTicks
			return
		}
	}
}

// pick makes a part the one the keys act on, without making the cards
// again: a button pressed on one must live until it is let go.
func (page *specifyPage) pick(id string) {
	if page.picked == id {
		return
	}
	before := page.shown[page.picked]
	page.picked = id
	for _, changed := range []*card{before, page.shown[id]} {
		if changed != nil {
			changed.paint()
		}
	}
	page.app.setMenus()
}

// step picks the part before or after the one picked.
func (page *specifyPage) step(direction int) {
	visible := page.visible()
	if len(visible) == 0 {
		return
	}
	at := -1
	for index, each := range visible {
		if each.ID == page.picked {
			at = index
		}
	}
	if at < 0 {
		at = 0
	} else {
		at = min(max(at+direction, 0), len(visible)-1)
	}
	page.pick(visible[at].ID)
	page.scrollWait = 1
}

// poll scrolls the picked card into view once the cards are in place.
func (page *specifyPage) poll() {
	if page.scrollWait == 0 {
		return
	}
	if page.scrollWait--; page.scrollWait > 0 {
		return
	}
	picked := page.shown[page.picked]
	if picked == nil {
		return
	}
	view, box := page.scroll.GetWidget().Rect, picked.container.GetWidget().Rect
	switch {
	case box.Min.Y < view.Min.Y || box.Dy() > view.Dy():
		page.scroll.ScrollBy(box.Min.Y - view.Min.Y)
	case box.Max.Y > view.Max.Y:
		page.scroll.ScrollBy(box.Max.Y - view.Max.Y)
	}
}

// done shows what an action did, or why it couldn't, and goes on to the
// next open part when the one acted on is settled.
func (page *specifyPage) done(id string, name string, make func() error) {
	if err := page.app.change(name, make); err != nil {
		page.app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	page.writing = nil
	page.picked = id
	if found := page.app.board.Find(id); found != nil && !found.Asks() {
		page.pickNext()
	}
	page.app.refresh()
}

// act runs an action that needs no text on a part.
func (page *specifyPage) act(id string, action part.Action) {
	board := page.app.board
	switch action {
	case part.Accept:
		page.done(id, "Accept", func() error { return board.Accept(id) })
	case part.Drop:
		page.done(id, "Drop", func() error { return board.Drop(id) })
	case part.ChangeRail:
		page.app.changeRailOf(id)
	case part.Reopen:
		page.done(id, "Reopen", func() error { return board.Reopen(id) })
	case part.Use:
		page.done(id, "Use the change", func() error { return board.Use(id) })
	case part.Refuse:
		page.done(id, "Keep it as it was", func() error { return board.Refuse(id) })
	case part.Divide, part.Delegate:
		page.ask(id, about{action: action})
	default:
		page.write(id, action)
	}
}

// ask asks the agent something about a part; what comes back shows on it.
func (page *specifyPage) ask(id string, asked about) bool {
	page.picked = id
	taken := page.app.askAbout(id, asked)
	page.scrollWait = scrollTicks
	page.app.refresh()
	return taken
}

// answered goes on to what came back about a part, unless the user has
// gone on to another.
func (page *specifyPage) answered(id string) {
	if page.picked != id || page.writing != nil {
		return
	}
	page.scrollWait = scrollTicks
	if found := page.app.board.Find(id); found != nil && !found.Asks() {
		page.pickNext()
	}
}

// write opens an editor on a part for an action that needs a text.
func (page *specifyPage) write(id string, action part.Action) {
	app := page.app
	found := app.board.Find(id)
	if found == nil || !found.Allows(action) {
		app.window.Notices.Notify("Not possible for this part")
		return
	}
	options := app.editorOptions(placeholders[action])
	options.Submit = func(string) { page.submit() }
	made := app.editor(options)
	if action == part.Edit {
		text := found.Title
		if found.Body != "" {
			text += "\n" + found.Body
		}
		made.SetText(text)
	}
	page.writing = &writing{id: id, action: action, editor: made}
	page.picked = id
	page.scrollWait = scrollTicks
	app.refresh()
	app.focusSoon(made)
}

// submit takes what was written.
func (page *specifyPage) submit() {
	written := page.writing
	if written == nil {
		return
	}
	board, text := page.app.board, written.editor.GetText()
	switch written.action {
	case part.Answer:
		page.done(written.id, "Answer", func() error { return board.Answer(written.id, text) })
	case part.Object:
		page.done(written.id, "Object", func() error { return board.Object(written.id, text) })
	case part.Edit:
		page.done(written.id, "Edit", func() error { return board.Edit(written.id, text) })
	case part.Ask:
		if strings.TrimSpace(text) == "" {
			page.app.window.Notices.Notify("Nothing was written")
			return
		}
		page.writing = nil
		if !page.ask(written.id, about{action: part.Ask, asked: text}) {
			// What was written stays, to send when it can be.
			page.writing = written
			page.app.refresh()
		}
	}
}

// cancel closes the editor, what was written gone.
func (page *specifyPage) cancel() {
	page.app.leaveEditors()
	page.writing = nil
	page.app.refresh()
}
