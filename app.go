package main

import (
	"bytes"
	"fmt"
	stdimage "image"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/help"
	"github.com/wolfgarnet/pixframe/look"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/status"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/sample"
)

// textSize is the window's text before scaling, and largeText how much
// larger a page's title is.
const (
	textSize  = 15
	largeText = 1.7
)

// revealTicks is how long after one part of a reply the next shows, at 60
// ticks a second.
const revealTicks = 7

// focusTicks is how long an editor opened by a key waits for the keys: the
// key's own letter arrives a tick after its press.
const focusTicks = 3

// app is the window and the project it shows.
type app struct {
	window *pixframe.Window
	kit    widgets.Kit
	// large is the kit of titles.
	large *widgets.Zoom
	// palette is the colours theme reads: overwriting it switches the
	// window's.
	palette *colours
	theme   colours
	menus   *menu.Bar
	popup   *menu.Popup
	status  *status.Bar
	help    *help.Page

	root *widget.Container
	// strip is the project's steps, and body the page shown.
	strip    *widget.Container
	body     *widget.Container
	describe *describePage
	specify  *specifyPage
	// specifying says the Specify page is shown rather than Describe.
	specifying bool

	board *part.Board
	// rounds are the made-up replies not shown yet, and arriving the parts
	// of the last still to show, one by one.
	rounds   [][]part.Part
	arriving []part.Part
	wait     int

	// focusing gets the keys once focusWait ticks have gone.
	focusing  *editor.Editor
	focusWait int
}

// newApp builds the window at a scale, copying to and pasting from a
// clipboard: the system's, or a test's.
func newApp(scale float64, clipboard widgets.Clipboard) (*app, error) {
	palette := daylight
	result := &app{palette: &palette, board: &part.Board{}, rounds: sample.Rounds()}
	result.theme = look.Live(result.palette)

	source, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, fmt.Errorf("reading the window's font: %w", err)
	}
	scaling := widgets.NewScaling(scale, func(at float64) (text.Face, text.Face) {
		return &text.GoTextFace{Source: source, Size: textSize * at}, nil
	})
	chrome := result.theme.Chrome()
	result.kit = widgets.Kit{Theme: chrome, Scale: scale, Scaling: scaling, Clipboard: clipboard}
	result.large = widgets.NewZoom(result.kit)
	result.large.Set(largeText)
	result.window = &pixframe.Window{Theme: chrome, Face: result.kit.TextFace(), Scale: scale}
	result.window.Follow(scaling)
	result.window.Effect = func() look.Effect { return result.palette.Effect }
	result.window.SetTitle("Product manager")
	result.window.Unsaved = result.unsaved

	result.status = status.New(result.kit)
	result.status.Notices = &result.window.Notices
	result.status.Right = "Made-up replies: no agent yet · ? for help"
	result.popup = menu.NewPopup(result.kit)
	result.help = help.New(result.kit, keySections)
	result.menus = menu.New(result.kit, nil)

	result.strip = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
	)))
	result.body = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
	)))
	result.root = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(chrome.Background)),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, false, true, false}),
		)),
	)
	result.describe = newDescribePage(result)
	result.specify = newSpecifyPage(result)
	result.root.AddChild(result.menus, result.strip, result.body, result.status)
	result.window.UI = &ebitenui.UI{Container: result.root}

	result.menus.Register(result.window)
	result.popup.Register(result.window)
	result.help.Register(result.window)
	result.window.AddKeyTaker(func() bool { return result.focused() != nil })
	result.window.AddEscape(result.escape)
	result.window.AddOpener(result.keys)
	result.window.AddPoll(result.poll)
	result.show(false)
	return result, nil
}

// unsaved names what closing would lose: nothing is kept on disk yet.
func (app *app) unsaved() []string {
	written := strings.TrimSpace(app.describe.editor.GetText())
	if len(app.board.Parts) == 0 && (written == "" || written == strings.TrimSpace(sample.Description)) {
		return nil
	}
	return []string{"This project (saving comes in a later phase)"}
}

// show shows the Specify page, or Describe.
func (app *app) show(specifying bool) {
	app.leaveEditors()
	app.specifying = specifying
	app.body.RemoveChildren()
	if specifying {
		app.body.AddChild(app.specify.container)
	} else {
		app.body.AddChild(app.describe.container)
	}
	app.refresh()
}

// refresh shows the project as it is now.
func (app *app) refresh() {
	app.strip.RemoveChildren()
	app.strip.AddChild(app.makeStrip())
	app.specify.rebuild()
	app.menus.SetMenus(app.menuList())
	settled, total := app.board.Progress()
	switch {
	case total == 0:
		app.status.Left = "Nothing asked yet"
	case app.board.Ready() && len(app.arriving) == 0:
		app.status.Left = fmt.Sprintf("Every question and decision is settled · %d of %d parts", settled, total)
	default:
		app.status.Left = fmt.Sprintf("%d of %d settled · %s and %s open", settled, total,
			counted(app.board.Waiting(part.Question), "question"), counted(app.board.Waiting(part.Decision), "decision"))
	}
}

// counted is a count and its noun.
func counted(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}

// switchTheme changes between the light and the dark theme. What is made
// with fixed colours is made again.
func (app *app) switchTheme() {
	if app.palette.Background == daylight.Background {
		*app.palette = evening
	} else {
		*app.palette = daylight
	}
	app.describe.rebuild()
	app.specify.document.Restyle()
	app.refresh()
}

// send sends the description, or the round: here, the next made-up reply
// begins to arrive.
func (app *app) send() {
	switch {
	case len(app.arriving) > 0:
		app.window.Notices.Notify("The reply is still arriving")
		return
	case len(app.board.Parts) > 0 && !app.specifying:
		app.show(true)
		return
	case strings.TrimSpace(app.describe.editor.GetText()) == "":
		app.window.Notices.Notify("Write a few words first, or fill in the example")
		return
	case app.specifying && app.board.Unsent() == 0:
		app.window.Notices.Notify("Settle or change something first: there is nothing new to send")
		return
	}
	app.board.Sent()
	if len(app.rounds) == 0 {
		app.window.Notices.Notify("The made-up agent has nothing more to add")
	} else {
		app.arriving, app.rounds = app.rounds[0], app.rounds[1:]
	}
	app.show(true)
}

// restart begins the project again, asking first.
func (app *app) restart() {
	begin := func() {
		app.board, app.rounds, app.arriving = &part.Board{}, sample.Rounds(), nil
		app.specify.reset()
		app.describe.editor.SetText("")
		app.show(false)
	}
	if app.unsaved() == nil {
		begin()
		return
	}
	app.window.Ask(widgets.Question{
		Title: "Start again?", Text: "The description, the parts and the spec are cleared.",
		Yes: "Clear", No: "Keep", Risky: true,
	}, begin)
}

// poll runs every tick: parts arrive, an editor gets its keys, and one
// pressed outside gives them back.
func (app *app) poll() {
	if len(app.arriving) > 0 {
		if app.wait++; app.wait >= revealTicks {
			app.wait = 0
			app.board.Add(app.arriving[0])
			app.arriving = app.arriving[1:]
			app.specify.arrived()
			app.refresh()
		}
	}
	if app.focusing != nil {
		if app.focusWait--; app.focusWait <= 0 {
			app.focusing.Focus(true)
			app.focusing = nil
		}
	}
	if focused := app.focused(); focused != nil && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if point := stdimage.Pt(ebiten.CursorPosition()); !point.In(focused.GetWidget().Rect) {
			focused.Focus(false)
		}
	}
	app.specify.poll()
}

// focusSoon gives an editor the keys once the key that opened it has been
// typed.
func (app *app) focusSoon(target *editor.Editor) {
	app.focusing, app.focusWait = target, focusTicks
}

// focused is the editor that has the keys; nil for none.
func (app *app) focused() *editor.Editor {
	if app.describe.editor.IsFocused() {
		return app.describe.editor
	}
	if writing := app.specify.writing; writing != nil && writing.editor.IsFocused() {
		return writing.editor
	}
	return nil
}

func (app *app) leaveEditors() {
	app.focusing = nil
	if focused := app.focused(); focused != nil {
		focused.Focus(false)
	}
}

// escape closes one thing: what is being written on a part, else the
// describe editor's hold on the keys.
func (app *app) escape() bool {
	if app.specifying && app.specify.writing != nil {
		app.specify.cancel()
		return true
	}
	if app.focused() != nil {
		app.leaveEditors()
		return true
	}
	return false
}

// makeStrip is the project's steps, the one shown lit; the iterations are
// dim until they can be begun.
func (app *app) makeStrip() *widget.Container {
	theme := app.palette
	row := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(theme.HeaderBackground)),
		widget.ContainerOpts.Layout(app.kit.RowLayout(8,
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Padding(app.kit.Insets(16, 16, 8, 8)),
		)),
	)
	step := func(label string, tip string, lit bool, specifying bool) {
		fill, ink := theme.HeaderBackground, theme.Text
		if lit {
			fill, ink = theme.Accent, theme.OnKind
		}
		row.AddChild(app.button(label, tip, fill, ink, func() { app.show(specifying) }))
	}
	arrow := func() {
		row.AddChild(widget.NewText(
			widget.TextOpts.Text("→", app.kit.TextFace(), theme.Dim),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})),
		))
	}
	begun := len(app.board.Parts) > 0 || len(app.arriving) > 0
	describe, specify := "Describe", "Specify"
	if begun {
		describe = "√ Describe"
	}
	if app.board.Ready() && len(app.arriving) == 0 {
		specify = "√ Specify"
	}
	step(describe, "What the app is, in your words", !app.specifying, false)
	arrow()
	step(specify, "The reply in parts, and the spec that grows from them", app.specifying, true)
	for index, name := range sample.Iterations {
		arrow()
		row.AddChild(widget.NewText(
			widget.TextOpts.Text(fmt.Sprintf("%d  %s", index+1, name), app.kit.TextFace(), theme.Dim),
			widget.TextOpts.WidgetOpts(
				widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}),
				widget.WidgetOpts.ToolTip(app.kit.Tooltip("Iterations begin once the spec is ready. They come in a later phase.")),
			),
		))
	}
	return row
}
