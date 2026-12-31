package main

import (
	"fmt"
	stdimage "image"
	"image/color"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
)

const (
	// readingWidth is the most the calm screens take of the window's width,
	// before scaling: a longer line is hard to read.
	readingWidth = 760
	// readingLeast is the least they take while there is a list beside them.
	readingLeast = 600
	// pictureWidth is the same of a plan as a picture.
	pictureWidth = 1000
	// continueShown is how many of what can be continued is listed at first.
	continueShown = 5
	// quickShown is how many quick questions show; a menu has the rest.
	quickShown = 4
)

// centred gives its first child the middle of the room, no wider than reads
// well, and the other what is right of it.
type centred struct{ app *app }

// places are where what is read goes on a calm screen, and, where it is wanted,
// the list right of it, which is empty when there is no room for it. The middle
// moves over for the list, and gives it some of its width, before the list goes:
// larger text would otherwise be enough to lose it.
func (app *app) places(rect stdimage.Rectangle, wanted bool) (stdimage.Rectangle, stdimage.Rectangle) {
	points := func(size float64) int { return int(size * app.kit.Factor()) }
	most := readingWidth
	if app.showsPicture() {
		most, wanted = pictureWidth, false
	}
	width := min(rect.Dx(), points(float64(most)))
	from := rect.Min.X + (rect.Dx()-width)/2
	middle := stdimage.Rect(from, rect.Min.Y, from+width, rect.Max.Y)
	gap, least := points(besideGap), points(besideWidth)
	if room := rect.Dx() - gap - least; !wanted || room < min(width, points(readingLeast)) {
		return middle, stdimage.Rectangle{}
	}
	if over := middle.Max.X + gap + least - rect.Max.X; over > 0 {
		middle.Min.X, middle.Max.X = max(rect.Min.X, middle.Min.X-over), middle.Max.X-over
	}
	left := middle.Max.X + gap
	return middle, stdimage.Rect(left, rect.Min.Y, min(rect.Max.X, left+points(besideMost)), rect.Max.Y)
}

// wantsBeside says the user hasn't hidden the list, and nothing needs its room.
func (app *app) wantsBeside() bool {
	return !app.project.HideBeside && !app.demo && !app.showsPicture()
}

func (layout centred) PreferredSize(children []widget.PreferredSizeLocateableWidget) (int, int) {
	if len(children) == 0 {
		return 0, 0
	}
	_, height := children[0].PreferredSize()
	return 1, height
}

func (layout centred) Layout(children []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	middle, beside := layout.app.places(rect, layout.app.wantsBeside())
	children[0].SetLocation(middle)
	children[1].SetLocation(beside)
}

// calm is a screen with one thing on it: a head, what is read, and what can
// be done, in the middle of the window.
type calm struct {
	app       *app
	container *widget.Container
	head      *widget.Container
	content   *widget.Container
	scroll    *widgets.Scroll
	foot      *widget.Container
	// beside is what the agent goes by, right of it all.
	beside *besideList
	// bar is the width of the head and the foot, and inside of the content.
	bar    slot
	inside slot
}

func newCalm(app *app, by func() goesBy) calm {
	made := calm{app: app, beside: newBesideList(app, by)}
	made.head = app.column(12, app.kit.Insets(20, 20, 20, 12))
	made.content = app.column(12, app.kit.Insets(20, 20, 8, 12))
	made.scroll = app.kit.Scroll(made.content)
	made.foot = app.column(12, app.kit.Insets(20, 20, 8, 20))
	rows := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
	)))
	rows.AddChild(made.head, made.scroll, made.foot)
	made.container = widget.NewContainer(widget.ContainerOpts.Layout(centred{app: app}))
	made.container.AddChild(rows, made.beside.container)
	return made
}

func (calm *calm) clear() {
	for _, each := range []*widget.Container{calm.head, calm.content, calm.foot} {
		each.RemoveChildren()
	}
}

// ends is a row with something at its left, a text that takes the room, and
// something at its right.
func (app *app) ends(left widget.PreferredSizeLocateableWidget, middle widget.PreferredSizeLocateableWidget, right widget.PreferredSizeLocateableWidget) *widget.Container {
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(12, 0,
			widget.GridLayoutOpts.Columns(3), widget.GridLayoutOpts.Stretch([]bool{false, true, false}, []bool{false}),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	row.AddChild(left, middle, right)
	return row
}

// menuButton is a quiet button that opens a menu under it.
func (app *app) menuButton(label string, tip string, items func() []menu.Item) *widget.Button {
	return app.menuIn(app.kit, label, tip, items)
}

// smallMenu is the same in small, for what is seldom changed.
func (app *app) smallMenu(label string, tip string, items func() []menu.Item) *widget.Button {
	return app.menuIn(app.small, label, tip, items)
}

func (app *app) menuIn(kit widgets.Kit, label string, tip string, items func() []menu.Item) *widget.Button {
	var button *widget.Button
	button = kit.FlatButton(label, tip, func() {
		rect := button.GetWidget().Rect
		app.popup.Open(items(), stdimage.Pt(rect.Min.X, rect.Max.Y), app.root.GetWidget().Rect, false)
	})
	return button
}

// homePage is where one begins: what can be asked at once, a place to write,
// and what can be continued.
type homePage struct {
	calm
	editor *editor.Editor
	// picked is the quick question what is written is for; nil for the
	// user's own words.
	picked *question.Template
	// goes is what goes along with it.
	goes goesAlong
	// all shows everything there is to continue.
	all bool
	// discarded shows the sessions that were discarded too.
	discarded bool
	// listed are the lines on show.
	listed []entry
	names  slot
	// saysIdeas and thinking are the widths of the texts about ideas.
	saysIdeas slot
	thinking  slot
}

func newHomePage(app *app) *homePage {
	page := &homePage{}
	page.calm = newCalm(app, page.goesBy)
	page.goes.page = page
	page.goes.reset()
	page.makeEditor("")
	return page
}

// makeEditor makes the place to write for what is picked.
func (page *homePage) makeEditor(text string) {
	hint := "What do you want to do? Ask, or say what you want changed or made."
	if page.picked != nil {
		if hint = page.picked.Input; hint == "" {
			hint = "What is it about?"
		}
	}
	options := page.app.editorOptions(hint)
	options.MaxLines = 8
	options.Submit = func(string) { page.submit() }
	page.editor = page.app.editor(options)
	page.editor.SetText(text)
}

func (page *homePage) reset() {
	page.picked, page.all, page.discarded = nil, false, false
	page.goes.reset()
	page.makeEditor("")
}

// pick has what is written be for a quick question, or, picked again, not.
func (page *homePage) pick(template *question.Template) {
	if page.picked == template {
		template = nil
	}
	page.picked = template
	page.app.leaveEditors()
	page.makeEditor(page.editor.GetText())
	page.app.refresh()
	page.app.focusSoon(page.editor)
}

// thinks says Start shows the ideas, a place apart from the work.
func (page *homePage) thinks() bool { return page.picked == exploring }

// face turns Start to the ideas, or back to the work.
func (page *homePage) face(ideas bool) {
	if page.thinks() == ideas {
		return
	}
	page.picked, page.all, page.discarded = nil, false, false
	if ideas {
		page.picked = exploring
	}
	page.makeEditor(page.editor.GetText())
}

func (page *homePage) submit() {
	text := strings.TrimSpace(page.editor.GetText())
	if text == "" {
		page.app.window.Notices.Notify("Write a few words first")
		return
	}
	page.goes.pickFor(page.app, text, nil) // sent sooner than it is picked for
	asked, _ := page.app.newAnswer(page.picked, nil, text, false)
	asked.Goes = chosen(page.goes.offers)
	page.reset()
	page.app.ask(asked)
}

func (page *homePage) rebuild() {
	app, theme := page.app, page.app.palette
	if app.page != onHome {
		return
	}
	offset := page.scroll.Offset()
	page.clear()
	page.goes.renew()
	page.head.AddChild(app.ends(
		app.menuButton(brief(app.project.Name(), 40)+" ▼", "The project on show: another, or a new one", app.projectItems),
		app.column(0, app.kit.InsetsSimple(0)),
		app.menuButton("More ▼", "The spec, the code, settings and the rest", app.moreItems),
	))

	page.listed = app.entries(page.thinks())
	if says := waitingSays(page.listed); says != "" {
		page.head.AddChild(app.ends(app.icon(markWaiting, theme.Waits), app.wrapped(app.strong, says, theme.Waits, &slot{}), app.column(0, app.kit.InsetsSimple(0))))
	}

	if page.thinks() {
		page.addThinking()
	} else {
		page.addQuick()
	}

	var actions []widget.PreferredSizeLocateableWidget
	if !app.demo {
		page.goes.button = nil
		if !page.beside.shows() {
			page.goes.button = app.smallMenu(page.goes.label(), "What Claude gets to go by besides your words", page.goes.items)
			actions = append(actions, page.goes.button)
		}
		actions = append(actions, app.willRunWith()...)
	}
	if app.project.Folder == "" && !app.demo {
		actions = append(actions, app.smallMenu("Connect your app's code ▼", "Claude goes only by what you write until then", app.connectItems))
	}
	if len(actions) > 0 {
		page.head.AddChild(app.flow(&page.bar, actions...))
	}
	page.beside.rebuild()
	total := len(page.listed)
	if !page.all {
		page.listed = page.listed[:min(len(page.listed), continueShown)]
	}
	if total > 0 {
		says := "Continue"
		if page.thinks() {
			says = "Your ideas"
		}
		page.content.AddChild(app.wrapped(app.kit, says, theme.Dim, &page.inside))
	}
	for _, each := range page.listed {
		page.content.AddChild(page.makeEntry(each))
	}
	if page.all && total > continueShown {
		page.content.AddChild(app.flow(&page.inside, app.kit.FlatButton("Show fewer", "", func() { page.showAll(false) })))
	} else if total > len(page.listed) {
		page.content.AddChild(app.flow(&page.inside, app.kit.FlatButton("Show all", counted(total, map[bool]string{true: "idea", false: "session"}[page.thinks()]), func() { page.showAll(true) })))
	}
	page.addDiscarded()
	page.scroll.ScrollBy(offset - page.scroll.Offset())
}

// addQuick is where one asks for something: the quick questions, and a place to write.
// Over it is the way to the ideas.
func (page *homePage) addQuick() {
	app, theme := page.app, page.app.palette
	page.head.AddChild(page.toIdeas())
	starred := app.questions.Starred()
	shown := starred[:min(len(starred), quickShown)]
	if page.picked != nil && !slices.Contains(shown, page.picked) {
		shown = append(slices.Clone(shown), page.picked)
	}
	var quick []widget.PreferredSizeLocateableWidget
	for _, each := range shown {
		fill, ink := color.Color(theme.Button), color.Color(theme.Text)
		if each == page.picked {
			fill, ink = theme.Accent, theme.OnKind
		}
		quick = append(quick, app.button(each.Name(), each.Input, fill, ink, func() { page.pick(each) }))
	}
	quick = append(quick, app.menuButton("Quick questions ▼", "Every quick question, and where to change them", app.questionItems))
	page.head.AddChild(app.flow(&page.bar, quick...), app.writing(page.editor, page.submit, startRoom))
}

// toIdeas is the way to the ideas, with how many there are.
func (page *homePage) toIdeas() *widget.Container {
	app, theme := page.app, page.app.palette
	ideas := app.entries(true)
	says := "Not sure yet what it should be? Think it through with Claude first"
	news := slices.ContainsFunc(ideas, func(each entry) bool { return each.standing == wantsYou || each.standing == toReview })
	switch {
	case news:
		says = "Claude has something for you on an idea"
	case len(ideas) > 0:
		says = counted(len(ideas), "idea") + " you think through with Claude"
	}
	box := app.column(0, app.kit.Insets(20, 12, 8, 8))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(app.thinkingFill(), theme.Iteration, int(cardRadius*scale), max(1, int(scale)))
	})
	// Room for the icon, the button and what is around them.
	box.AddChild(app.ends(app.icon(markClaude, theme.Iteration), app.wrapped(app.kit, says, theme.Text, &page.saysIdeas),
		app.button(exploring.Title, exploringSays, theme.Iteration, theme.OnKind, func() { page.pick(exploring) })))
	return box
}

// thinkingFill is behind what belongs to ideas, so that they are told from work.
func (app *app) thinkingFill() color.Color {
	return mix(app.palette.Iteration, app.palette.Background, 0.12)
}

// addThinking is where one begins an idea.
func (page *homePage) addThinking() {
	app, theme := page.app, page.app.palette
	box := app.column(8, app.kit.Insets(20, 20, 12, 20))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(app.thinkingFill(), theme.Iteration, int(cardRadius*scale), max(1, int(scale)))
	})
	box.AddChild(
		app.wrapped(app.large, "Think something through", theme.Strong, &page.thinking),
		app.wrapped(app.kit, "Say what is on your mind. Claude tells you what it thinks, argues against it when it should, and says so when it is good. Nothing is planned or built.", theme.Text, &page.thinking),
		app.writing(page.editor, page.submit, startRoom),
	)
	page.head.AddChild(app.flow(&page.bar, app.kit.FlatButton("← Back to the work", "Escape", func() { page.pick(nil) })), box)
}

// addDiscarded is the way to the sessions out of sight, at the end.
func (page *homePage) addDiscarded() {
	app := page.app
	gone := app.sessionEntries(true, page.thinks())
	if len(gone) == 0 {
		return
	}
	label := fmt.Sprintf("Discarded · %d", len(gone))
	if page.discarded {
		label = "Hide what is discarded"
	}
	page.content.AddChild(app.flow(&page.inside, app.kit.FlatButton(label, "What you are done with. Right click on one to bring it back", func() {
		page.discarded = !page.discarded
		app.refresh()
	})))
	if page.discarded {
		for _, each := range slices.Backward(gone) {
			page.content.AddChild(page.makeEntry(each))
		}
	}
}

func (page *homePage) showAll(all bool) {
	page.all = all
	page.app.refresh()
}

// colourOf is how a session's state is marked.
func (app *app) colourOf(standing standing) color.Color {
	theme := app.palette
	return [...]color.Color{theme.Waits, theme.Agent, theme.Done, mix(theme.Dim, theme.Background, 0.4), theme.Done}[standing]
}

// markOf is the icon of a session's state.
func markOf(standing standing) glyph {
	return [...]glyph{markWaiting, markWorking, markReview, markDone, markDone}[standing]
}

// waitingSays is how much waits for the user; "" for nothing.
func waitingSays(entries []entry) string {
	count := 0
	for _, each := range entries {
		if each.standing == wantsYou {
			count++
		}
	}
	switch count {
	case 0:
		return ""
	case 1:
		return "1 thing needs you"
	}
	return fmt.Sprintf("%d things need you", count)
}

// startRoom is the room under what is written on Start, before scaling.
const startRoom = 32

// writing is a place to write in with the way to send it inside. spare is room
// under the text.
func (app *app) writing(editor *editor.Editor, send func(), spare int) *widget.Container {
	theme := app.palette
	box := app.column(4, app.kit.Insets(4, 8, 4, 8))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(theme.Raised, theme.Border, int(cardRadius*scale), max(1, int(scale)))
	})
	box.AddChild(editor)
	nothing := func() *widget.Container { return app.column(0, app.kit.InsetsSimple(0)) }
	room := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(1, int(float64(spare)*app.kit.Factor()))))
	box.AddChild(app.ends(room, nothing(), app.button("Send", "Enter. Shift+Enter adds a line", theme.Accent, theme.OnKind, send)))
	return box
}

// lineColours are a line's own and its edge's: lit under the mouse.
func (app *app) lineColours(over bool) (color.Color, color.Color) {
	theme := app.palette
	if over {
		return mix(theme.Accent, theme.Raised, 0.10), theme.Accent
	}
	return theme.Raised, theme.Raised
}

// markedImage is behind what the user was led to: plain to see among the rest.
// Text on it is in the text's own colour, as the dim ones don't read there.
func (app *app) markedImage(scale float64) *image.NineSlice {
	return widgets.EdgedImage(app.markedFill(), app.palette.Accent, int(pieceRadius*scale), max(2, int(3*scale)))
}

func (app *app) markedFill() color.Color {
	return mix(app.palette.Accent, app.palette.Raised, 0.28)
}

// makeEntry is a line to continue from: pressed anywhere, it opens.
func (page *homePage) makeEntry(shown entry) *widget.Container {
	app, theme := page.app, page.app.palette
	ink := color.Color(theme.Dim)
	switch shown.standing {
	case wantsYou:
		ink = theme.Waits
	case isKept:
		ink = theme.Done
	}
	state := widget.NewText(widget.TextOpts.Text(shown.state, app.small.TextFace(), ink))
	row := app.ends(app.icon(markOf(shown.standing), app.colourOf(shown.standing)), app.wrapped(app.strong, brief(shown.title, 70), theme.Strong, &page.names), state)
	line := app.column(0, app.kit.Insets(12, 12, 8, 8))
	line.AddChild(row)
	app.lightsUp(line, app.lineColours)
	line.GetWidget().MouseButtonClickedEvent.AddHandler(func(event any) {
		if click, ok := event.(*widget.WidgetMouseButtonClickedEventArgs); ok && click.Button == ebiten.MouseButtonRight {
			return // that is for its menu
		}
		shown.open()
	})
	if shown.answer != nil {
		onRightPress(line, func(point stdimage.Point) {
			app.popup.Open(app.entryItems(shown), point, app.root.GetWidget().Rect, false)
		})
	}
	return line
}

// connectItems are the ways to give the project its code.
func (app *app) connectItems() []menu.Item {
	return []menu.Item{
		{Name: "It is there already: choose its folder…", Run: app.chooseFolder},
		{Name: "It is new: make a folder for it…", Run: app.newFolder},
	}
}

// moreItems are the places the calm screens don't show.
func (app *app) moreItems() []menu.Item {
	spec := "Write a spec…"
	run := func() { app.show(onDescribe) }
	if len(app.board.In("").Parts) > 0 {
		spec, run = "The spec", func() { app.openSpec("") }
	}
	items := []menu.Item{{Name: spec, Run: run}}
	if len(app.board.In("").Parts) > 0 {
		items = append(items, menu.Item{Name: "What to build", Run: func() { app.openSpec(part.Listed) }})
	}
	if app.project.Folder != "" {
		items = append(items, menu.Item{Name: "The code", Run: func() { app.show(onCode) }})
	}
	items = append(items, menu.Item{Name: "Guard rails", Run: func() { app.show(onRails) }})
	if len(app.project.Answers) > 0 {
		items = append(items, menu.Item{Name: "Every answer", Run: func() { app.show(onQuestions) }})
	}
	items = append(items, menu.Separator, menu.Item{Name: "Quick questions…", Run: func() { app.show(onTemplates) }})
	if !app.demo {
		items = append(items, menu.Item{Name: "Settings…", Key: "Ctrl+,", Run: func() { app.show(onSettings) }})
	}
	return append(items,
		menu.Item{Name: "Size", Items: app.sizeItems()},
		menu.Item{Name: "Light or dark", Key: "Ctrl+T", Run: app.switchTheme},
		menu.Item{Name: "Keys", Key: "?", Run: app.help.Open},
		menu.Separator, menu.Item{Name: "Quit", Key: "Ctrl+Q", Run: app.window.Quit})
}
