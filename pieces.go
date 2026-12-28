package main

import (
	stdimage "image"
	"image/color"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"
)

// Sizes before scaling.
const (
	pieceRadius = 6
	flowGap     = 6
)

// slot is a place of one width that wrapped things are made again in, as
// the cards' insides. The width it last had is where the next one starts,
// so what is made again is as tall at once as it will be.
type slot struct{ width int }

// wrapLayout holds one text and wraps it to the width it is given. As
// widgets.FlowLayout, it answers for its height from its last width.
type wrapLayout struct {
	text     *widget.Text
	slot     *slot
	width    int
	relayout func()
}

func (layout *wrapLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	layout.text.MaxWidth = float64(layout.width)
	_, height := layout.text.PreferredSize()
	// A row layout leaves out what has no width, its height too.
	return 1, height
}

func (layout *wrapLayout) Layout(children []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != layout.width {
		layout.width, layout.slot.width = rect.Dx(), rect.Dx()
		layout.relayout()
	}
	layout.text.MaxWidth = float64(rect.Dx())
	for _, child := range children {
		child.SetLocation(rect)
	}
}

// relayout asks for the whole window to be laid out again.
func (app *app) relayout() {
	if app.root != nil {
		app.root.RequestRelayout()
	}
}

// wrapped is text that wraps to the width of what holds it.
func (app *app) wrapped(kit widgets.Kit, value string, colour color.Color, slot *slot) *widget.Container {
	text := widget.NewText(widget.TextOpts.Text(value, kit.TextFace(), colour))
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(&wrapLayout{text: text, slot: slot, width: slot.width, relayout: app.relayout}),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	holder.AddChild(text)
	return holder
}

// flow lays widgets along, wrapping onto more lines.
func (app *app) flow(slot *slot, children ...widget.PreferredSizeLocateableWidget) *widget.Container {
	layout := widgets.NewFlowLayout(int(flowGap*app.kit.Factor()), app.relayout)
	if slot.width > 0 {
		// Told the width it will have, it is as tall at once as it will be.
		layout.Layout(nil, stdimage.Rect(0, 0, slot.width, 0))
	}
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(layout),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	row.AddChild(children...)
	return row
}

// button is a rounded button in a fill, lighter or darker under the mouse.
func (app *app) button(label string, tip string, fill color.Color, ink color.Color, run func()) *widget.Button {
	theme := app.palette
	make := func(scale float64) *widget.ButtonImage {
		return widgets.RoundedButtonImage(fill, mix(theme.Text, fill, 0.12), mix(theme.Text, fill, 0.22), nil, int(pieceRadius*scale), 0)
	}
	button := widget.NewButton(
		widget.ButtonOpts.Text(label, app.kit.TextFace(), &widget.ButtonTextColor{Idle: ink, Hover: ink, Pressed: ink, Disabled: theme.Dim}),
		widget.ButtonOpts.TextPadding(app.kit.Insets(10, 10, 4, 4)),
		widget.ButtonOpts.Image(make(app.kit.Factor())),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { run() }),
	)
	app.kit.ButtonLook(button, make)
	if tip != "" {
		button.GetWidget().ToolTips = []*widget.ToolTip{app.kit.Tooltip(tip)}
	}
	return button
}

// pill is a short label on a colour.
func (app *app) pill(label string, fill color.Color, ink color.Color) *widget.Container {
	pill := widget.NewContainer(widget.ContainerOpts.Layout(app.kit.RowLayout(0,
		widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
		widget.RowLayoutOpts.Padding(app.kit.Insets(8, 8, 2, 2)),
	)))
	app.kit.Background(pill, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(fill, nil, int(8*scale), 0)
	})
	pill.AddChild(widget.NewText(widget.TextOpts.Text(label, app.kit.TextFace(), ink)))
	return pill
}

// column stacks widgets with a gap and room around them.
func (app *app) column(gap float64, padding *widget.Insets) *widget.Container {
	return widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.RowLayout(gap,
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(padding),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
}

// editorOptions are how an editor of the app looks and copies.
func (app *app) editorOptions(placeholder string) editor.Options {
	theme := app.theme
	return editor.Options{
		Face: *app.kit.MonoFace(),
		Colours: editor.Colours{
			Background: theme.Raised, Text: theme.Text, Placeholder: theme.Dim,
			Caret: theme.Accent, Selection: theme.Selection,
		},
		Padding:     int(8 * app.kit.Factor()),
		Placeholder: placeholder,
		MaxLines:    8,
		TabWidth:    4,
		Copy:        func(value string) { app.kit.Copy(value, nil) },
		Paste:       app.kit.Paste,
	}
}

// editor makes an editor that follows the window's scale and gives the
// window its keys back when something else is pressed.
func (app *app) editor(options editor.Options) *editor.Editor {
	made := editor.New(options)
	made.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}
	widgets.Keep(app.kit, made, func(target *editor.Editor, scale float64) {
		target.Rescale(*app.kit.MonoFace(), int(8*scale))
	})
	return made
}

// controlHeld says whether a shortcut is being pressed.
func controlHeld() bool {
	return ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta) || ebiten.IsKeyPressed(ebiten.KeyAlt)
}
