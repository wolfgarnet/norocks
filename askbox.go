package main

import (
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	stdimage "image"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/material"
)

// The box's size before scaling; a smaller window makes it smaller.
const (
	boxWidth  = 720
	boxHeight = 600
)

// boxLetters is how much is shown of what a box asks for.
const boxLetters = 240

// boxed is what a box asks for.
type boxed struct {
	title string
	text  string
	// along is what goes with it.
	along along
	// optional says nothing need be written.
	optional bool
	// kit is the one an idea is for, "" for none.
	kit string
}

// askBox is a box over the window to write or paste a question in.
type askBox struct {
	app   *app
	ui    *ebitenui.UI
	panel *widget.Container
	// beside is what goes with it, scrolled.
	beside *widget.Container
	editor *editor.Editor
	asks   boxed
	taken  func(text string, choice material.Choice)
	offered
	// problem says why it wasn't taken.
	problem string
	// opening keeps the key that opened it from acting in it.
	opening bool
	// pickedFor is the text documents were last picked for, and pickSoon
	// counts down to picking again.
	pickedFor string
	pickSoon  int
	// finding brings what is found out about the code; nil when not looking.
	finding chan []*offer
	width   slot
	// goes is the width inside what goes with it.
	goes   slot
	bounds stdimage.Rectangle
}

func (box *askBox) register(window *pixframe.Window) {
	window.AddOverlay(pixframe.Overlay{
		Open:    box.isOpen,
		Update:  box.update,
		Draw:    func(screen *ebiten.Image) { box.ui.Draw(screen) },
		TextBox: func(point stdimage.Point) bool { return point.In(box.editor.GetWidget().Rect) },
	})
}

func (box *askBox) isOpen() bool { return box.editor != nil }

// open shows the box; take gets what was written.
func (box *askBox) open(asks boxed, take func(text string, choice material.Choice)) {
	app := box.app
	app.leaveEditors()
	var options editor.Options
	app.inDialog(func() { options = app.editorOptions(asks.text) })
	options.Fill = true
	options.Submit = func(string) { box.submit() }
	box.asks, box.taken, box.problem, box.opening = asks, take, "", true
	box.offers = app.offers(asks.along)
	app.inDialog(func() { box.editor = app.editor(options) })
	box.pickedFor, box.pickSoon = "", 1
	app.readLibrary()
	box.find()
	box.build()
	app.focusSoon(box.editor)
}

// build makes the box around its editor. What is written and what goes with
// it share the room, each scrolled on its own.
func (box *askBox) build() { box.app.inDialog(box.make) }

func (box *askBox) make() {
	app, theme := box.app, box.app.palette
	factor := app.kit.Factor()
	box.bounds = app.window.Bounds()
	width, height := int(boxWidth*factor), int(boxHeight*factor)
	if !box.bounds.Empty() {
		width = min(width, int(float64(box.bounds.Dx())*modalRoom))
		height = min(height, int(float64(box.bounds.Dy())*modalRoom))
	}
	box.width.width = width - int(40*factor)
	box.panel = widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(0, 12,
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, true, false}),
			widget.GridLayoutOpts.Padding(app.kit.InsetsSimple(20)),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(width, height)),
	)
	app.kit.Background(box.panel, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Background, theme.Accent, int(cardRadius*scale), int(5*scale))
	})
	header := app.column(8, app.kit.InsetsSimple(0))
	header.AddChild(app.wrapped(app.strong, cut(box.asks.title, 160), theme.Strong, &box.width))
	if box.asks.text != "" {
		header.AddChild(app.wrapped(app.kit, cut(box.asks.text, boxLetters), theme.Dim, &box.width))
	}
	box.beside = app.column(8, app.kit.Insets(0, 12, 0, 0))
	box.beside.AddChild(box.makeAlong()...)

	footer := app.column(8, app.kit.InsetsSimple(0))
	if box.problem != "" {
		footer.AddChild(app.wrapped(app.kit, box.problem, theme.Risk, &box.width))
	}
	buttons := []widget.PreferredSizeLocateableWidget{
		app.button("Ask", "Enter; Shift+Enter adds a line", theme.Accent, theme.OnKind, box.submit),
		app.button("Cancel", "Escape", theme.Button, theme.Text, box.close),
	}
	if !app.demo {
		reads := app.readsText()
		if app.project.Folder == "" {
			buttons = append(buttons, app.button("Connect to the code…", "Lets the agent read the code to answer", theme.Button, theme.Text, app.chooseFolder))
		} else if chosen(box.offers).NoFolder {
			reads = "The agent reads no code for this."
		}
		box.beside.AddChild(app.wrapped(app.kit, reads, theme.Dim, &box.goes))
	}
	footer.AddChild(app.flow(&box.width, buttons...))
	box.panel.AddChild(header, box.editor, app.kit.Scroll(box.beside), footer)
	box.ui = app.kit.WindowModal(box.panel)
}

// update runs while the box is the top overlay.
func (box *askBox) update() {
	opening := box.opening
	box.opening = false
	if !opening && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		box.close()
		return
	}
	if box.app.window.Bounds() != box.bounds {
		box.build()
	}
	box.pollPicks()
	box.ui.Update()
}

func (box *askBox) submit() {
	text := strings.TrimSpace(box.editor.GetText())
	if text == "" && !box.asks.optional {
		box.problem = "Write or paste something first."
		box.build()
		box.app.focusSoon(box.editor)
		return
	}
	take, choice := box.taken, chosen(box.offers)
	box.close()
	take(text, choice)
}

func (box *askBox) close() {
	box.app.leaveEditors()
	box.editor = nil
}
