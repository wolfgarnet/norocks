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
)

// boxWidth is the box's width before scaling, and boxLines how many lines
// it shows before it scrolls.
const (
	boxWidth = 680
	boxLines = 14
)

// boxed is what a box asks for.
type boxed struct {
	title string
	text  string
	// reads says the agent looks in the project's folder to answer.
	reads bool
	// optional says nothing need be written.
	optional bool
}

// askBox is a box over the window to write or paste a question in.
type askBox struct {
	app    *app
	ui     *ebitenui.UI
	panel  *widget.Container
	editor *editor.Editor
	asks   boxed
	take   func(text string)
	// problem says why it wasn't taken.
	problem string
	// opening keeps the key that opened it from acting in it.
	opening bool
	width   slot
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
func (box *askBox) open(asks boxed, take func(text string)) {
	app := box.app
	app.leaveEditors()
	options := app.editorOptions(asks.text)
	options.MaxLines = boxLines
	options.Submit = func(string) { box.submit() }
	box.asks, box.take, box.problem, box.opening = asks, take, "", true
	box.editor = app.editor(options)
	box.build()
	app.focusSoon(box.editor)
}

// build makes the box around its editor.
func (box *askBox) build() {
	app, theme := box.app, box.app.palette
	factor := app.kit.Factor()
	width := int(boxWidth * factor)
	if bounds := app.window.Bounds(); !bounds.Empty() {
		width = min(width, int(float64(bounds.Dx())*modalRoom))
	}
	box.width.width = width - int(36*factor)
	box.panel = widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.RowLayout(12,
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(app.kit.InsetsSimple(18)),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(width, 0)),
	)
	app.kit.Background(box.panel, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Background, theme.Accent, int(10*scale), int(5*scale))
	})
	box.panel.AddChild(app.wrapped(app.kit, box.asks.title, theme.Strong, &box.width))
	if box.asks.text != "" {
		box.panel.AddChild(app.wrapped(app.kit, box.asks.text, theme.Dim, &box.width))
	}
	box.panel.AddChild(box.editor)
	if box.problem != "" {
		box.panel.AddChild(app.wrapped(app.kit, box.problem, theme.Risk, &box.width))
	}
	buttons := []widget.PreferredSizeLocateableWidget{
		app.button("Ask", "Enter; Shift+Enter adds a line", theme.Accent, theme.OnKind, box.submit),
		app.button("Cancel", "Escape", theme.Button, theme.Text, box.close),
	}
	if box.asks.reads {
		box.panel.AddChild(app.wrapped(app.kit, app.readsText(), theme.Dim, &box.width))
		if app.project.Folder == "" && !app.demo {
			buttons = append(buttons, app.button("Connect to the code…", "Lets the agent read the code to answer", theme.Button, theme.Text, app.chooseFolder))
		}
	}
	box.panel.AddChild(app.flow(&box.width, buttons...))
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
	take := box.take
	box.close()
	take(text)
}

func (box *askBox) close() {
	box.app.leaveEditors()
	box.editor = nil
}
