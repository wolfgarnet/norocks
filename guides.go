package main

import (
	"fmt"
	stdimage "image"
	"image/color"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/code"
	"github.com/wolfgarnet/pixframe/diff"
	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/keys"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/sample"
	"github.com/wolfgarnet/norocks/seek"
)

// The sizes of the page, before scaling.
const (
	guideWidth = 1160
	// guideList is the width of the list of cards, which is a menu when the page is
	// narrower than guideBoth.
	guideList = 270
	guideBoth = 820
)

const (
	// specMost is the most letters of a spec that is read.
	specMost = 600_000
	// lingerTicks is how long one is at a card before it is told, so that going past one
	// asks for nothing.
	lingerTicks = 40
)

// guideWindow takes the user through a spec, a card at a time, over the window.
type guideWindow struct {
	app    *app
	ui     *ebitenui.UI
	panel  *widget.Container
	list   *widget.Container
	body   *widget.Container
	scroll *widgets.Scroll
	shows  bool
	// picked says a spec is picked, and path which: "" is the project's own.
	picked bool
	path   string
	// lost says why the cards can't be followed into the spec as it is now, "" when they are.
	lost string
	// files are the documents to pick from, and loading brings them.
	files   []specFile
	loading chan []specFile
	// folds are the groups of them the user opened or closed.
	folds map[string]bool
	// find is the field to look for one in, sought what was last looked for, and first the
	// first that was found, with finds saying there is one. count says how many.
	find   *editor.Editor
	sought string
	first  string
	finds  bool
	count  *widget.Text
	// sift is the field that narrows the list of cards, of the spec siftsIn.
	sift    *editor.Editor
	siftsIn string
	sifted  string
	// all shows every document of a sorted list, which is cut otherwise.
	all bool
	errands
	// linger counts how long the user has been at the card, and asked says the last that
	// came was the answer to a question.
	linger int
	asked  bool
	// at is what the body shows, to keep its scroll while it is the same.
	at      string
	bounds  stdimage.Rectangle
	opening bool
	width   slot
	inside  slot
	names   slot
}

func newGuideWindow(app *app) *guideWindow {
	shown := &guideWindow{app: app, folds: map[string]bool{}}
	shown.errands = newErrands(app, shown.rebuild)
	return shown
}

func (shown *guideWindow) register(window *pixframe.Window) {
	window.AddOverlay(pixframe.Overlay{
		Open: shown.isOpen, Update: shown.update,
		Draw: func(screen *ebiten.Image) { shown.ui.Draw(screen) },
		TextBox: func(point stdimage.Point) bool {
			field := shown.find
			if shown.picked {
				if field = shown.sift; shown.list == nil {
					return false
				}
			}
			return field != nil && point.In(field.GetWidget().Rect)
		},
	})
}

func (shown *guideWindow) isOpen() bool { return shown.shows }

// reset closes it and stops what it was at, as for another project.
func (shown *guideWindow) reset() {
	shown.stopAll()
	shown.shows, shown.picked, shown.files, shown.loading = false, false, nil, nil
}

// open goes on with the spec it was at, or has one picked.
func (shown *guideWindow) open() {
	app := shown.app
	app.leaveEditors()
	shown.shows, shown.opening, shown.at = true, true, ""
	if app.demo && len(app.project.Guides) == 0 {
		app.project.Guides = []*guide.Guide{sample.Guide()}
		shown.picked = true
	}
	if shown.picked {
		shown.look()
	} else {
		shown.choose()
	}
	shown.build()
}

func (shown *guideWindow) close() {
	shown.shows = false
	shown.leaveChoice()
}

// guide is the one of the spec picked; nil while there is none.
func (shown *guideWindow) guide() *guide.Guide { return shown.app.guideOf(shown.path) }

func (app *app) guideOf(path string) *guide.Guide {
	for _, each := range app.project.Guides {
		if each.Path == path {
			return each
		}
	}
	return nil
}

// pick shows a spec, and has it read when it wasn't before.
func (shown *guideWindow) pick(path string) {
	shown.picked, shown.path, shown.at, shown.linger = true, path, "", 0
	shown.leaveChoice()
	if shown.guide() == nil && shown.failures[outlineOf(path)] == "" {
		shown.read()
	} else {
		shown.look()
	}
	shown.build()
}

// text is the spec as it is now.
func (shown *guideWindow) text(path string) (string, error) {
	if path == "" {
		return shown.app.specText(), nil
	}
	return codebase.Read(shown.app.project.Folder, path)
}

// look has the cards follow the spec as it is now.
func (shown *guideWindow) look() {
	shown.lost = ""
	made := shown.guide()
	if made == nil || shown.app.demo {
		return
	}
	text, err := shown.text(made.Path)
	switch {
	case err != nil:
		shown.lost = sentence(err.Error()) + ". What is here is of the spec as it was."
	case !made.Follow(text):
		shown.lost = "The spec has changed too much to say what is new in it. What is here is of the spec as it was."
	}
}

// specName is what a spec is called by where it is.
func specName(path string) string {
	if path == "" {
		return "the spec made here"
	}
	return path
}

func outlineOf(path string) string { return "outline " + path }

// read has the cards of the spec made. What was told of those that are as they were is
// kept.
func (shown *guideWindow) read() {
	app, path, name := shown.app, shown.path, outlineOf(shown.path)
	text, err := shown.text(path)
	switch {
	case err != nil:
		shown.failures[name] = sentence(err.Error())
	case strings.TrimSpace(text) == "":
		shown.failures[name] = "There is nothing in it to explain."
	case len(text) > specMost:
		shown.failures[name] = fmt.Sprintf("It is too long to be read in one go: %d thousand letters, and %d thousand is the most.", len(text)/1000, specMost/1000)
	default:
		shown.ask(name, "reading "+specName(path)+" to find what is in it", prompt.Outline(text), func(last agent.Event) error {
			made, err := prompt.ReadOutline(last, text)
			if err != nil {
				return err
			}
			before := app.guideOf(path)
			made.Path, made.When = path, app.now()
			made.Keep(before)
			app.project.Guides = append(slices.DeleteFunc(app.project.Guides, func(each *guide.Guide) bool { return each == before }), made)
			shown.look()
			if !shown.shows {
				app.window.Notices.Notify("The way through " + made.Title + " is ready: More, Understand a spec")
			}
			return nil
		})
	}
	shown.build()
}

// askOn is ask, for a card.
func (shown *guideWindow) askOn(made *guide.Guide, card *guide.Card, what string, does string, request agent.Request, take func(last agent.Event) error) {
	name := cardRun(made, card, what)
	before := shown.runs[name]
	shown.ask(name, does, request, take)
	if begun := shown.runs[name]; begun != nil && begun != before {
		words := card.Words() // they may be others once it is done
		begun.after = func() { card.MadeOf(words) }
	}
}

// poll takes what Claude has done, brings the files to pick from, and has the card told
// that the user stays at.
func (shown *guideWindow) poll() {
	app := shown.app
	select {
	case shown.files = <-shown.loading:
		shown.loading = nil
		shown.rebuild()
	default:
	}
	shown.pollRuns()
	if !shown.shows || !shown.picked || app.demo {
		return
	}
	made := shown.guide()
	if made == nil {
		return
	}
	card := made.Card()
	if made.At == 0 {
		shown.lookWhereItStopped(made)
		return
	}
	if card == nil || card.Gone() || card.Telling() != nil || shown.busyWith(made, card, tellingOf(card.Level)) {
		return
	}
	// With as much under way as there may be it waits, and says nothing of it.
	if shown.linger++; shown.linger >= lingerTicks && app.running() < asideLimit {
		shown.tell(made, card)
	}
}

// lookWhereItStopped has the two cards checked that a spec stopped between, once the user
// stays at the whole of it. That is where a spec and what is there most often differ.
func (shown *guideWindow) lookWhereItStopped(made *guide.Guide) {
	next := made.Next()
	if next == nil || shown.app.project.Folder == "" {
		return
	}
	for _, card := range []*guide.Card{next, made.Last()} {
		if card == nil || card.Check != nil || shown.busyWith(made, card, checkingOf) {
			continue
		}
		if shown.linger++; shown.linger >= lingerTicks && shown.app.running() < asideLimit {
			shown.check(made, card)
		}
		return // what comes next is looked for first
	}
}

// The names of what is done for a card.
func tellingOf(level guide.Level) string { return fmt.Sprintf("tell %d", level) }
func wayOf(way guide.Way) string         { return "show " + string(way) }

const (
	askingOf   = "ask"
	checkingOf = "check"
)

func cardRun(made *guide.Guide, card *guide.Card, what string) string {
	return fmt.Sprintf("card %s\n%d\n%s\n%s", made.Path, slices.Index(made.Cards, card), card.Title, what)
}

// busyWith says something is under way for a card, or came to nothing.
func (shown *guideWindow) busyWith(made *guide.Guide, card *guide.Card, what string) bool {
	return shown.isOn(cardRun(made, card, what))
}

// tell has a card told at its level.
func (shown *guideWindow) tell(made *guide.Guide, card *guide.Card) {
	level := card.Level
	does := "explaining it"
	if card.Known(level) != nil {
		does = "telling it anew: " + strings.ToLower(level.String())
	}
	shown.askOn(made, card, tellingOf(level), does, prompt.TellCard(made, card, level), func(last agent.Event) error {
		told, err := prompt.ReadTelling(last)
		if err == nil {
			card.Tell(level, told)
		}
		return err
	})
}

// level tells a card more simply, or more technically.
func (shown *guideWindow) level(made *guide.Guide, card *guide.Card, to guide.Level) {
	if !to.Within() {
		return
	}
	card.Level = to
	if card.Telling() == nil && shown.runs[cardRun(made, card, tellingOf(to))] == nil {
		delete(shown.failures, cardRun(made, card, tellingOf(to)))
		shown.tell(made, card)
	}
	shown.build()
}

// drawnHow is what Claude is doing while a card is made to be seen.
var drawnHow = map[guide.Way]string{
	guide.Steps: "drawing it step by step", guide.Compared: "finding what to put side by side", guide.Screen: "sketching a screen of it",
	guide.Everyday: "finding an everyday example", guide.InCode: "looking for it in the code",
	guide.Imaged: "looking for images of it",
}

func (shown *guideWindow) show(made *guide.Guide, card *guide.Card, way guide.Way) {
	app := shown.app
	request := prompt.ShowCard(made, card, way, app.describe.editor.GetText(), app.project.Folder)
	if way == guide.Imaged {
		request = prompt.ShowImages(prompt.CardSaid(made, card), app.imagesThere(), app.project.Folder)
	}
	shown.askOn(made, card, wayOf(way), drawnHow[way], request, func(last agent.Event) error {
		picture, whyNot, err := prompt.ReadCard(last, way)
		if err != nil {
			return err
		}
		if picture.Empty() {
			shown.failures[cardRun(made, card, wayOf(way))] = strings.TrimSpace("Claude found nothing to show it with. " + whyNot)
			return nil
		}
		card.Show(picture)
		shown.asked = false
		return nil
	})
}

// wayItems are the ways a card can be shown in.
func (shown *guideWindow) wayItems(made *guide.Guide, card *guide.Card) []menu.Item {
	return wayItems(&card.Explained, guide.Ways, func(way guide.Way) bool {
		return way == guide.InCode && shown.app.project.Folder == "" || way == guide.Imaged && len(shown.app.imagesThere()) == 0 || shown.runs[cardRun(made, card, wayOf(way))] != nil
	}, func(way guide.Way) { shown.show(made, card, way) })
}

func (shown *guideWindow) question(made *guide.Guide, card *guide.Card) {
	shown.app.forms.Open(form.Form{
		Title: "Ask about: " + card.Title, Submit: "Ask",
		Fields: []form.Field{{Name: "asked", Label: "What do you want to know?", Hint: "As: what happens if there is no signal?", Required: true}},
	}, func(values form.Values) { shown.askAbout(made, card, oneLine(values["asked"])) })
}

func (shown *guideWindow) askAbout(made *guide.Guide, card *guide.Card, asked string) {
	shown.askOn(made, card, askingOf, "answering: "+brief(asked, 60), prompt.AskCard(made, card, asked, shown.app.project.Folder), func(last agent.Event) error {
		told, err := prompt.ReadTelling(last)
		if err == nil {
			card.Thread = append(card.Thread, guide.Exchange{Asked: asked, Telling: *told})
			shown.asked = true
		}
		return err
	})
}

// check has a card looked for in the code. Only code that is there counts as found, and the
// spec itself is no proof of what it says.
func (shown *guideWindow) check(made *guide.Guide, card *guide.Card) {
	app := shown.app
	shown.askOn(made, card, checkingOf, "looking for it in the code", prompt.CheckCard(made, card, app.project.Folder), func(last agent.Event) error {
		found, err := prompt.ReadCheck(last)
		if err != nil {
			return err
		}
		found.Prove(func(spot part.Spot) bool {
			return spot.File != made.Path && !spot.IsImage() && !app.excerpt("", spot).gone
		})
		found.When = app.now()
		card.Check = found
		return nil
	})
}

// anew has a card told again, of the spec as it is now.
func (shown *guideWindow) anew(made *guide.Guide, card *guide.Card) {
	card.Anew()
	shown.tell(made, card)
	shown.build()
}

// words shows what the spec itself says on a card.
func (shown *guideWindow) words(made *guide.Guide, card *guide.Card) {
	lead := card.Lines() + " of " + specName(made.Path) + ", word for word"
	if shown.lost != "" {
		lead += ", as it was when Claude read it"
	}
	shown.app.reader.open(read{title: card.Title, lead: lead + ".", text: card.Words(), markdown: true})
}

// goTo shows a card: 0 is the whole.
func (shown *guideWindow) goTo(at int) {
	made := shown.guide()
	if made == nil || at < 0 || at > len(made.Cards) {
		return
	}
	made.At, shown.linger, shown.asked = at, 0, false
	shown.build()
}

func (shown *guideWindow) rebuild() {
	if shown.shows {
		shown.build()
	}
}

func (shown *guideWindow) build() { shown.app.inDialog(shown.make) }

func (shown *guideWindow) make() {
	app, theme, made := shown.app, shown.app.palette, shown.guide()
	factor := app.kit.Factor()
	shown.unlabel()
	shown.bounds = app.window.Bounds()
	width := 0
	shown.panel, width = app.overPanel(shown.bounds)
	shown.width.width = width - int(2*talkInset*factor)
	guided := shown.picked && made != nil
	lists := guided && width >= int(guideBoth*factor)
	room := shown.width.width
	if lists {
		room -= int((guideList + 20) * factor)
	}
	shown.inside.width = room - int(12*factor)
	shown.body = app.column(12, app.kit.Insets(0, 12, 4, 12))

	header, at := app.column(4, app.kit.InsetsSimple(0)), "choose"
	switch {
	case !shown.picked:
		header.AddChild(app.wrapped(app.large, "Understand a spec", theme.Strong, &shown.width),
			app.wrapped(app.kit, "Claude reads it and takes you through it, a card at a time, as simply or as technically as you want. Nothing in it is changed.", theme.Dim, &shown.width))
		shown.addFind(header)
		shown.makeChoice()
	case made == nil:
		at = "reading " + shown.path
		header.AddChild(app.wrapped(app.large, "Understand a spec", theme.Strong, &shown.width), app.wrapped(app.kit, specName(shown.path), theme.Dim, &shown.width))
		shown.addRun(shown.body, &shown.inside, outlineOf(shown.path), shown.read)
	default:
		at = fmt.Sprintf("%s\n%d", made.Path, made.At)
		shown.makeHeader(header, made)
		if card := made.Card(); card != nil {
			shown.makeCard(made, card)
		} else {
			shown.makeWhole(made)
		}
	}
	offset := 0
	if shown.at == at && shown.scroll != nil {
		offset = shown.scroll.Offset()
	}
	shown.at, shown.scroll = at, app.kit.Scroll(shown.body)
	app.selects(shown.body, shown.scroll)
	shown.scroll.ScrollBy(offset)
	var middle widget.PreferredSizeLocateableWidget = shown.scroll
	shown.list = nil
	if lists {
		both := widget.NewContainer(widget.ContainerOpts.Layout(app.kit.GridLayout(20, 0,
			widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{true}))))
		both.AddChild(shown.makeList(made), shown.scroll)
		middle = both
	}
	shown.panel.AddChild(header, middle, app.flow(&shown.width, shown.buttons(made, guided, lists)...))
	shown.ui = app.kit.WindowModal(shown.panel)
}

// buttons are those at the foot.
func (shown *guideWindow) buttons(made *guide.Guide, guided bool, lists bool) []widget.PreferredSizeLocateableWidget {
	app, theme := shown.app, shown.app.palette
	var buttons []widget.PreferredSizeLocateableWidget
	if guided {
		if made.At > 0 {
			buttons = append(buttons, app.button("← Back", "The left arrow key", theme.Button, theme.Text, func() { shown.goTo(made.At - 1) }))
		}
		if made.At < len(made.Cards) {
			label := "Next →"
			if made.At == 0 {
				label = "Begin →"
			}
			buttons = append(buttons, app.button(label, "The right arrow key", theme.Accent, theme.OnKind, func() { shown.goTo(made.At + 1) }))
		}
		if !lists {
			buttons = append(buttons, app.menuButton(fmt.Sprintf("Card %d of %d ▼", made.At, len(made.Cards)), "All of them", func() []menu.Item { return shown.cardItems(made) }))
		}
	}
	if shown.picked && !app.demo {
		buttons = append(buttons, app.kit.FlatButton("Another spec…", "This one is kept", func() {
			shown.choose()
			shown.build()
		}))
	}
	return append(buttons, app.button("Close", "Escape", theme.Button, theme.Text, shown.close))
}

// cardItems is the list of cards where there is no room for it.
func (shown *guideWindow) cardItems(made *guide.Guide) []menu.Item {
	items := []menu.Item{{Name: "The whole", Run: func() { shown.goTo(0) }}}
	group := ""
	for index, each := range made.Cards {
		if each.Group != group || index == 0 {
			items, group = append(items, menu.Separator), each.Group
		}
		label := each.Title
		if each.Status != "" {
			label += " · " + strings.ToLower(each.Status.String())
		}
		items = append(items, menu.Item{Name: label, Run: func() { shown.goTo(index + 1) }})
	}
	return items
}

// pressed has a line light up under the mouse, and do something when it is pressed.
func (app *app) pressed(line *widget.Container, run func()) {
	app.lightsUp(line, app.lineColours)
	line.GetWidget().MouseButtonClickedEvent.AddHandler(func(event any) {
		if click, ok := event.(*widget.WidgetMouseButtonClickedEventArgs); ok && click.Button == ebiten.MouseButtonLeft {
			run()
		}
	})
}

func (shown *guideWindow) makeHeader(header *widget.Container, made *guide.Guide) {
	app, theme := shown.app, shown.app.palette
	header.AddChild(app.wrapped(app.large, made.Title, theme.Strong, &shown.width),
		app.wrapped(app.small, "Explained by Claude from "+specName(made.Path)+", "+made.When.Local().Format("2 Jan 15:04"), theme.Dim, &shown.width))
	name := outlineOf(made.Path)
	switch {
	case shown.runs[name] != nil:
		header.AddChild(app.wrapped(app.kit, "Claude is reading it anew. What is here stays until then.", theme.Agent, &shown.width))
	case shown.failures[name] != "":
		header.AddChild(app.wrapped(app.kit, "It couldn't be read anew. "+shown.failures[name], theme.Waits, &shown.width))
	}
	if shown.runs[name] != nil {
		return
	}
	again := app.button("Read it anew", "The cards are found again. Those whose words are as they were are kept as they are", theme.Button, theme.Text, shown.read)
	switch changed := made.Changed(); {
	case shown.lost != "":
		header.AddChild(app.wrapped(app.kit, shown.lost, theme.Waits, &shown.width), app.flow(&shown.width, again))
	case made.At > 0: // the card says it itself, and the list which others
	case changed > 0 || made.Fresh != "":
		says := "The spec has changed"
		if changed > 0 {
			says += ": " + counted(changed, "card")
		}
		if made.Fresh != "" {
			says += ", and there is something new that is in none of them"
		}
		buttons := []widget.PreferredSizeLocateableWidget{again}
		if made.Fresh != "" {
			buttons = append(buttons, app.kit.FlatButton("What is in no card", "In the spec's own words", func() {
				app.reader.open(read{title: "New in the spec, and in no card", lead: "Word for word, from " + specName(made.Path) + ".", text: made.Fresh, markdown: true})
			}))
		}
		header.AddChild(app.wrapped(app.kit, says+".", theme.Waits, &shown.width), app.flow(&shown.width, buttons...))
	}
}

// cardMark is what the list has at a card: what wants a look first, or how far it is.
func (app *app) cardMark(card *guide.Card) (glyph, color.Color) {
	switch {
	case card.Gone():
		return markLeftOut, app.palette.Dim
	case card.Was != "":
		return markChanged, app.palette.Waits
	case card.Check != nil && card.Status == guide.Done && card.Check.Count(guide.Missing)+card.Check.Count(guide.Partly) > 0:
		return markWarning, app.palette.Waits
	}
	return app.statusMark(card.Status)
}

// statusMark is the mark of how far something is, and its colour.
func (app *app) statusMark(status guide.Status) (glyph, color.Color) {
	switch status {
	case guide.Done:
		return markDone, app.palette.Done
	case guide.UnderWay:
		return markHalf, app.palette.Agent
	case guide.NotBegun:
		return markOpen, app.palette.Dim
	}
	return markUnsaid, app.palette.Dim
}

// makeList is every card by its group, with how far it is.
func (shown *guideWindow) makeList(made *guide.Guide) widget.PreferredSizeLocateableWidget {
	app := shown.app
	factor := app.kit.Factor()
	shown.list = app.column(4, app.kit.Insets(0, 12, 4, 4))
	if shown.sift == nil || shown.siftsIn != made.Path {
		shown.makeSift("")
		shown.siftsIn = made.Path
	}
	shown.fillList(made)
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(0, 8, widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true}))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(int(guideList*factor), 1)),
	)
	holder.AddChild(shown.sift, app.kit.Scroll(shown.list))
	return holder
}

// makeSift makes the field that narrows the list of cards.
func (shown *guideWindow) makeSift(text string) {
	app := shown.app
	app.inDialog(func() {
		options := app.editorOptions("Find a card")
		options.MaxLines = 1
		options.Submit = func(string) { shown.goToFirst() }
		shown.sift = app.editor(options)
	})
	shown.sift.SetText(text)
	shown.sifted = text
}

// pollSift narrows the list as the user writes.
func (shown *guideWindow) pollSift() {
	made := shown.guide()
	if !shown.picked || made == nil || shown.list == nil || shown.sift == nil || shown.sift.GetText() == shown.sifted {
		return
	}
	shown.sifted = shown.sift.GetText()
	shown.list.RemoveChildren()
	shown.app.inDialog(func() { shown.fillList(made) })
	shown.app.relayout()
}

// stopSifting empties the field and lets go of it; false when there was nothing to.
func (shown *guideWindow) stopSifting() bool {
	if !shown.picked || shown.sift == nil || shown.sift.GetText() == "" && !shown.sift.IsFocused() {
		return false
	}
	shown.sift.SetText("")
	shown.sift.Focus(false)
	return true
}

// goToFirst goes to the first card of those left.
func (shown *guideWindow) goToFirst() {
	shown.pollSift()
	made, query := shown.guide(), seek.For(shown.sifted)
	if made == nil || len(query) == 0 {
		return
	}
	if at := slices.IndexFunc(made.Cards, func(card *guide.Card) bool { return sifts(query, card) }); at >= 0 {
		shown.sift.Focus(false) // the arrows go from card to card again
		shown.goTo(at + 1)
	}
}

// sifts says a card has all the words, in its name or in what the spec says on it.
func sifts(query seek.Query, card *guide.Card) bool {
	texts := []string{card.Title, card.Group, card.Short}
	for _, each := range card.Passages {
		texts = append(texts, each.Text)
	}
	return query.In(texts...)
}

// fillList puts the cards in it that are not narrowed away.
func (shown *guideWindow) fillList(made *guide.Guide) {
	app, theme := shown.app, shown.app.palette
	factor, query := app.kit.Factor(), seek.For(shown.sifted)
	names := &slot{width: int((guideList - 12 - 16 - markSize - 12) * factor)}
	add := func(at int, title string, icon widget.PreferredSizeLocateableWidget) {
		app.addListed(shown.list, title, icon, at == made.At, names, func() { shown.goTo(at) })
	}
	if len(query) == 0 {
		add(0, "The whole", app.icon(markSpec, theme.Dim))
	}
	group, some := "", false
	for index, each := range made.Cards {
		if !sifts(query, each) {
			continue
		}
		some = true
		if each.Group != group {
			group = each.Group
			shown.list.AddChild(app.wrapped(app.small, group, theme.Dim, &slot{width: names.width}))
		}
		mark, ink := app.cardMark(each)
		add(index+1, each.Title, app.icon(mark, ink))
	}
	if !some {
		shown.list.AddChild(app.wrapped(app.kit, "No card has all of these words.", theme.Dim, names))
	}
}

func (shown *guideWindow) makeWhole(made *guide.Guide) {
	app, theme := shown.app, shown.app.palette
	shown.body.AddChild(app.markdown(made.About, &shown.inside)...)
	shown.addPickUp(made)
	app.addFigure(shown.body, made.Figure, nil, &shown.inside)
	app.addFigure(shown.body, made.Progress(), nil, &shown.inside)
	if says := checkedSays(made); says != "" {
		shown.body.AddChild(app.wrapped(app.kit, says, theme.Text, &shown.inside))
	}
	if made.LeftOut != "" {
		shown.body.AddChild(app.readable(app.small, "Not in the cards: "+made.LeftOut, theme.Dim, &shown.inside))
	}
}

// addPickUp says where a spec stopped: what comes next, what was finished last, each with what
// the code says of it, and what nobody has decided. A spec with nothing left has none.
func (shown *guideWindow) addPickUp(made *guide.Guide) {
	app, theme := shown.app, shown.app.palette
	next := made.Next()
	if next == nil {
		return
	}
	shown.body.AddChild(app.wrapped(app.large, "Pick up here", theme.Strong, &shown.inside))
	add := func(says string, card *guide.Card, found string) {
		line := app.column(4, app.kit.Insets(12, 12, 8, 8))
		inside := &slot{width: shown.inside.width - int(24*app.kit.Factor())}
		line.AddChild(app.wrapped(app.small, says, theme.Dim, inside), app.wrapped(app.strong, card.Title, theme.Strong, inside), app.wrapped(app.kit, card.Short, theme.Text, inside))
		if found != "" {
			ink := theme.Dim
			if card.Check != nil && (card.Status == guide.Done) != (card.Check.Count(guide.There) == len(card.Check.Claims)) {
				ink = theme.Waits // the spec and the code don't say the same
			}
			line.AddChild(app.wrapped(app.kit, found, ink, inside))
		}
		app.pressed(line, func() { shown.goTo(slices.Index(made.Cards, card) + 1) })
		shown.body.AddChild(line)
		shown.addRun(shown.body, &shown.inside, cardRun(made, card, checkingOf), func() { shown.check(made, card) })
	}
	says := "Comes next"
	if next.Status == guide.UnderWay {
		says = "Under way, says the spec"
	}
	add(says, next, nextSays(next.Check))
	shown.addGoOn(made, next)
	if last := made.Last(); last != nil {
		add("Finished last, says the spec", last, lastSays(last.Check))
	}
	if len(made.Undecided) > 0 {
		shown.body.AddChild(app.wrapped(app.strong, "Not decided yet, says the spec", theme.Strong, &shown.inside))
		for _, each := range made.Undecided {
			shown.body.AddChild(app.readable(app.kit, "“"+plainLine(each.Text)+"”", theme.Text, &shown.inside))
		}
	}
}

// nextSays is what the code says of what comes next; "" for not looked for.
func nextSays(check *guide.Check) string {
	if check == nil {
		return ""
	}
	there, partly := check.Count(guide.There), check.Count(guide.Partly)
	switch {
	case there == len(check.Claims):
		return "All of it was found in the code: it may be done, and only not ticked off."
	case there+partly > 0:
		return "It is begun in the code: " + foundSays(check) + "."
	case check.Count(guide.Unsure) > 0:
		return "Nothing of it is certain to be in the code yet: " + foundSays(check) + "."
	}
	return "Nothing of it was found in the code: it isn't begun."
}

// lastSays is the same of what is called done.
func lastSays(check *guide.Check) string {
	switch {
	case check == nil:
		return ""
	case check.Count(guide.There) == len(check.Claims):
		return "All of it was found in the code."
	}
	return "Not all of it was found in the code: " + foundSays(check) + "."
}

// checkedSays is how much was looked for in the code, "" for nothing.
func checkedSays(made *guide.Guide) string {
	checked, lacks := 0, 0
	for _, each := range made.Cards {
		if each.Check == nil {
			continue
		}
		if checked++; each.Check.Count(guide.Missing)+each.Check.Count(guide.Partly) > 0 {
			lacks++
		}
	}
	if checked == 0 {
		return ""
	}
	says := fmt.Sprintf("%d of %s looked for in the code", checked, counted(len(made.Cards), "card"))
	if lacks > 0 {
		says += fmt.Sprintf(". In %d of them something isn't there, or only partly", lacks)
	}
	return says + "."
}

// foundSays is what came of looking for a card in the code.
func foundSays(check *guide.Check) string {
	says := fmt.Sprintf("%d of %s found in the code", check.Count(guide.There), counted(len(check.Claims), "thing"))
	for _, each := range []struct {
		found guide.Found
		words string
	}{{guide.Partly, "partly there"}, {guide.Missing, "not found"}, {guide.Unsure, "not certain"}} {
		if count := check.Count(each.found); count > 0 {
			says += fmt.Sprintf(", %d %s", count, each.words)
		}
	}
	return says
}

// foundMark is the mark of what was found, and its colour.
func (app *app) foundMark(found guide.Found) (glyph, color.Color) {
	switch found {
	case guide.There:
		return markDone, app.palette.Done
	case guide.Partly:
		return markHalf, app.palette.Waits
	case guide.Missing:
		return markWarning, app.palette.Waits
	}
	return markUnsaid, app.palette.Dim
}

// addCheck shows what the spec says there is, each with what was found of it.
func (shown *guideWindow) addCheck(card *guide.Card) {
	app, theme := shown.app, shown.app.palette
	if card.Check == nil {
		return
	}
	shown.body.AddChild(app.wrapped(app.strong, "Looked for in the code", theme.Strong, &shown.inside),
		app.wrapped(app.small, "By Claude, "+card.Check.When.Local().Format("2 Jan 15:04")+". It read the code, and didn't try it out", theme.Dim, &shown.inside))
	factor := app.kit.Factor()
	for _, each := range card.Check.Claims {
		mark, ink := app.foundMark(each.Found)
		names := &slot{width: shown.inside.width - int((markSize+12)*factor)}
		says := app.column(4, app.kit.InsetsSimple(0))
		says.AddChild(app.readable(app.strong, each.Says, theme.Text, names))
		line := each.Found.String()
		if each.Note != "" {
			line += ". " + each.Note
		}
		says.AddChild(app.readable(app.kit, line, theme.Dim, names))
		row := widget.NewContainer(
			widget.ContainerOpts.Layout(app.kit.GridLayout(12, 0, widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{false}))),
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
		)
		row.AddChild(app.icon(mark, ink), says)
		shown.body.AddChild(row)
		for _, spot := range each.Code {
			app.addSpot(shown.body, "", spot, &shown.inside)
		}
	}
}

// addChanged shows what is new in the spec since a card was told.
func (shown *guideWindow) addChanged(made *guide.Guide, card *guide.Card) {
	app, theme := shown.app, shown.app.palette
	if card.Was == "" {
		return
	}
	change := code.ExcerptOfChange(diff.Between("spec.md", card.Was+"\n", card.Words()+"\n"), linesAround).Unnumbered()
	key := "guide " + made.Path + "\n" + card.Title + "\n" + guide.Sum(card.Was+"\n"+card.Words())
	lines := change
	if !app.unfolded[key] {
		lines = lines.Cut(linesShown)
	}
	snippet := code.NewSnippet(app.kit, lines)
	snippet.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}
	buttons := []widget.PreferredSizeLocateableWidget{
		app.button("Explain it anew", "Of the spec as it is now. What you asked stays", theme.Accent, theme.OnKind, func() { shown.anew(made, card) }),
		app.kit.FlatButton("What is here still fits", "Nothing is asked", func() {
			card.Fits()
			shown.build()
		}),
	}
	if lines.Lines() < change.Lines() {
		buttons = append(buttons, app.kit.FlatButton("Show all "+counted(change.Lines(), "line"), "", func() { app.unfold(key) }))
	}
	shown.body.AddChild(app.wrapped(app.strong, "The spec has changed here since", theme.Waits, &shown.inside),
		app.wrapped(app.small, "Lines with + are new, with - gone. What is below is of the spec as it was", theme.Dim, &shown.inside), snippet, app.flow(&shown.inside, buttons...))
}

// plainLine is a line of Markdown without its signs.
func plainLine(line string) string {
	line = strings.NewReplacer("*", "", "`", "", "[x]", "", "[X]", "", "[ ]", "").Replace(line)
	return oneLine(strings.TrimLeft(line, "-#> \t"))
}

func (shown *guideWindow) makeCard(made *guide.Guide, card *guide.Card) {
	app, theme := shown.app, shown.app.palette
	place := fmt.Sprintf("%d of %d", made.At, len(made.Cards))
	if card.Group != "" {
		place = card.Group + " · " + place
	}
	shown.body.AddChild(app.wrapped(app.small, place, theme.Dim, &shown.inside), app.readable(app.large, card.Title, theme.Strong, &shown.inside))
	if card.Status != "" {
		_, ink := app.statusMark(card.Status)
		shown.body.AddChild(app.wrapped(app.strong, card.Status.String()+", says the spec", ink, &shown.inside),
			app.readable(app.small, "“"+brief(plainLine(card.Says), 160)+"”", theme.Dim, &shown.inside))
	}
	if card.Check != nil {
		ink := theme.Done
		if card.Check.Count(guide.There) < len(card.Check.Claims) {
			ink = theme.Waits
		}
		shown.body.AddChild(app.wrapped(app.strong, foundSays(card.Check), ink, &shown.inside))
	}
	if card.Gone() {
		shown.body.AddChild(app.wrapped(app.strong, "This isn't in the spec any more", theme.Waits, &shown.inside))
	}
	shown.addChanged(made, card)
	told, name := card.Telling(), cardRun(made, card, tellingOf(card.Level))
	if told == nil {
		shown.body.AddChild(app.readable(app.strong, card.Short, theme.Text, &shown.inside))
		shown.addRun(shown.body, &shown.inside, name, func() { shown.tell(made, card) })
		told = card.Known(card.Level)
	}
	if told != nil {
		app.addTelling(shown.body, told, &shown.inside)
	}
	shown.addActions(made, card)
	shown.addRun(shown.body, &shown.inside, cardRun(made, card, checkingOf), func() { shown.check(made, card) })
	for _, way := range guide.Ways {
		shown.addRun(shown.body, &shown.inside, cardRun(made, card, wayOf(way)), func() { shown.show(made, card, way) })
	}
	shown.addRun(shown.body, &shown.inside, cardRun(made, card, askingOf), func() { shown.question(made, card) })
	shown.addCheck(card)
	adds := []func(){func() { app.addPictures(shown.body, &card.Explained, &shown.inside, shown.build) }, func() { app.addThread(shown.body, &card.Explained, &shown.inside) }}
	if shown.asked {
		slices.Reverse(adds) // what came last is nearest
	}
	for _, add := range adds {
		add()
	}
}

// addActions are what can be done with a card.
func (shown *guideWindow) addActions(made *guide.Guide, card *guide.Card) {
	if card.Gone() {
		return // there is nothing to go by
	}
	shown.addGoOn(made, card)
	app, theme := shown.app, shown.app.palette
	actions := app.levelButtons(&card.Explained, func(level guide.Level) { shown.level(made, card, level) })
	if !app.demo && app.project.Folder != "" && shown.runs[cardRun(made, card, checkingOf)] == nil {
		label := "Check it in the code"
		if card.Check != nil {
			label = "Check it again"
		}
		actions = append(actions, app.button(label, "Claude looks for what the spec says is there", theme.Button, theme.Text, func() { shown.check(made, card) }))
	}
	if !app.demo {
		actions = append(actions,
			app.menuButton("Show it ▼", "Drawn, or as an example", func() []menu.Item { return shown.wayItems(made, card) }),
			app.kit.FlatButton("Ask…", "What you want to know about this card", func() { shown.question(made, card) }))
	}
	actions = append(actions, app.kit.FlatButton("The spec's words", card.Lines(), func() { shown.words(made, card) }))
	shown.body.AddChild(app.wrapped(app.small, "Told now: "+strings.ToLower(card.Level.String()), theme.Dim, &shown.inside), app.flow(&shown.inside, actions...))
}

func (shown *guideWindow) update() {
	opening := shown.opening
	shown.opening = false
	made := shown.guide()
	switch {
	case !opening && inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		if !shown.stopFinding() && !shown.stopSifting() {
			shown.close()
			return
		}
	case shown.picked && shown.sift != nil && shown.list != nil && keys.ControlPressed(ebiten.KeyF):
		shown.app.focusSoon(shown.sift)
	case shown.sift != nil && shown.sift.IsFocused():
		// the arrows are for what is written
	case shown.picked && made != nil && inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
		shown.goTo(made.At + 1)
	case shown.picked && made != nil && inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
		shown.goTo(made.At - 1)
	}
	if shown.app.window.Bounds() != shown.bounds {
		shown.build()
	}
	shown.pollFind()
	shown.pollSift()
	shown.ui.Update()
	shown.app.selection.update()
}
