package main

import (
	stdimage "image"
	"image/color"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/keys"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/part"
)

// read is something to read over the window.
type read struct {
	title string
	lead  string
	// text is shown as it is written, or as Markdown.
	text     string
	markdown bool
	// figure is shown over the text; nil for none.
	figure *part.Figure
	// lines are shown instead of the text, each to be pressed.
	lines []line
	// back is what is shown again when this is closed; nil for nothing.
	back *read
	// next is a button besides Close; none when it has no label.
	next    string
	nextRun func()
	// offers are more buttons, and fill puts something in place of the text.
	offers []readOffer
	fill   func(onto *widget.Container, inside *slot)
}

// readOffer is a button of something to read: it closes it.
type readOffer struct {
	label string
	run   func()
}

// line is one of a list to read: when it was, what it says, and more of it.
type line struct {
	when string
	text string
	warn string
	open func()
}

// reader shows a text over the window: a recap, or a prompt before it is
// sent.
type reader struct {
	app     *app
	ui      *ebitenui.UI
	panel   *widget.Container
	body    *widget.Container
	shown   *read
	bounds  stdimage.Rectangle
	opening bool
	width   slot
	region  *readable
	finds   *textFind
}

func newReader(app *app) *reader {
	reader := &reader{app: app}
	reader.finds = &textFind{app: app, region: func() *readable { return reader.region }, again: func() { reader.build() }}
	return reader
}

func (reader *reader) register(window *pixframe.Window) {
	window.AddOverlay(pixframe.Overlay{
		Open: reader.isOpen, Update: reader.update,
		Draw: func(screen *ebiten.Image) { reader.ui.Draw(screen) },
		TextBox: func(point stdimage.Point) bool {
			return reader.finds.isOpen() && point.In(reader.finds.field.GetWidget().Rect)
		},
	})
}

func (reader *reader) isOpen() bool { return reader.shown != nil }

func (reader *reader) open(shown read) {
	reader.app.leaveEditors()
	reader.finds.drop()
	reader.shown, reader.opening = &shown, true
	reader.build()
}

// close goes back to what this was opened from, where there is that.
func (reader *reader) close() {
	reader.finds.drop()
	back := reader.shown.back
	if reader.shown = nil; back != nil {
		reader.open(*back)
	}
}

// leave closes it, whatever it was opened from.
func (reader *reader) leave() {
	reader.finds.drop()
	reader.shown = nil
}

// addLines lists what can be read more of.
func (reader *reader) addLines(onto *widget.Container, inside *slot) {
	app, theme := reader.app, reader.app.palette
	for _, each := range reader.shown.lines {
		small := func(text string, ink color.Color) *widget.Text {
			return widget.NewText(widget.TextOpts.Text(text, app.small.TextFace(), ink), widget.TextOpts.WidgetOpts(
				widget.WidgetOpts.LayoutData(widget.GridLayoutData{VerticalPosition: widget.GridLayoutPositionCenter})))
		}
		text := app.cutTo(each.text, inside.width-int(170*app.kit.Factor()))
		row := widget.NewContainer(
			widget.ContainerOpts.Layout(app.kit.GridLayout(8, 0, widget.GridLayoutOpts.Columns(3), widget.GridLayoutOpts.Stretch([]bool{false, false, true}, []bool{false}))),
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
		)
		var said widget.PreferredSizeLocateableWidget
		if each.open != nil {
			said = app.kit.FlatButton(text, "All of it, and how it went", each.open)
		} else {
			said = widget.NewText(widget.TextOpts.Text(text, app.kit.TextFace(), theme.Text))
		}
		row.AddChild(small(each.when, theme.Dim), said, small(each.warn, theme.Risk))
		onto.AddChild(row)
	}
}

func (reader *reader) build() { reader.app.inDialog(reader.make) }

func (reader *reader) make() {
	app, theme, shown := reader.app, reader.app.palette, reader.shown
	factor := app.kit.Factor()
	reader.bounds = app.window.Bounds()
	width, height := int(talkWidth*factor), int(talkHeight*factor)
	if !reader.bounds.Empty() {
		width = min(width, int(float64(reader.bounds.Dx())*modalRoom))
		height = int(float64(reader.bounds.Dy()) * modalRoom)
	}
	reader.width.width = width - int(2*talkInset*factor)
	reader.panel = widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(0, 12,
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
			widget.GridLayoutOpts.Padding(app.kit.InsetsSimple(talkInset)),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(width, height)),
	)
	app.kit.Background(reader.panel, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Background, theme.Accent, int(cardRadius*scale), int(5*scale))
	})
	header := app.column(8, app.kit.InsetsSimple(0))
	header.AddChild(app.wrapped(app.large, shown.title, theme.Strong, &reader.width))
	if shown.lead != "" {
		header.AddChild(app.wrapped(app.kit, shown.lead, theme.Dim, &reader.width))
	}
	reader.finds.add(header)
	body := app.column(8, app.kit.Insets(0, 12, 4, 4))
	reader.body = body
	inside := &slot{width: reader.width.width - int(12*factor)}
	app.addFigure(body, shown.figure, nil, inside)
	if shown.fill != nil {
		shown.fill(body, inside)
	} else if len(shown.lines) > 0 {
		reader.addLines(body, inside)
	} else if shown.markdown {
		body.AddChild(app.markdown(shown.text, inside)...)
	} else {
		face := app.kit.MonoFace()
		body.AddChild(app.holdProse(plainProse(shown.text, face, theme.Text), inside))
	}
	var buttons []widget.PreferredSizeLocateableWidget
	if shown.next != "" {
		buttons = append(buttons, app.button(shown.next, "", theme.Accent, theme.OnKind, func() {
			reader.leave()
			shown.nextRun()
		}))
	}
	for _, each := range shown.offers {
		buttons = append(buttons, app.button(each.label, "", theme.Button, theme.Text, func() {
			reader.leave()
			each.run()
		}))
	}
	closes := "Close"
	if shown.back != nil {
		closes = "← Back"
	}
	buttons = append(buttons,
		app.button("Copy", "", theme.Button, theme.Text, func() { app.kit.Copy(shown.text, &app.window.Notices) }),
		app.button(closes, "Escape", theme.Button, theme.Text, reader.close),
	)
	scroll := app.kit.Scroll(body)
	reader.region = app.selects(body, scroll)
	reader.panel.AddChild(header, scroll, app.flow(&reader.width, buttons...))
	reader.ui = app.kit.WindowModal(reader.panel)
}

func (reader *reader) update() {
	opening := reader.opening
	reader.opening = false
	if !opening && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if !reader.finds.close() {
			reader.close()
			return
		}
	}
	if keys.ControlPressed(ebiten.KeyF) && len(reader.shown.lines) == 0 {
		reader.app.inDialog(reader.finds.open)
	}
	if reader.app.window.Bounds() != reader.bounds {
		reader.build()
	}
	reader.finds.poll()
	reader.ui.Update()
	reader.app.selection.update()
}
