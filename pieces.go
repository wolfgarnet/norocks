package main

import (
	stdimage "image"
	"image/color"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/wolfgarnet/pixframe/look"
	"github.com/wolfgarnet/pixframe/markdown"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"
)

// Sizes before scaling.
const (
	pieceRadius = 8
	cardRadius  = 12
	flowGap     = 8
	codeInset   = 32
)

// slot is a place of one width that wrapped things are made again in, as
// the cards' insides. The width it last had is where the next one starts,
// so what is made again is as tall at once as it will be.
type slot struct{ width int }

// narrower is one inside another, with room at a side.
func (outer *slot) narrower(by int) *slot { return &slot{width: max(0, outer.width-by)} }

// wrapLayout holds one text and wraps it to the width it is given. As
// widgets.FlowLayout, it answers for its height from its last width.
type wrapLayout struct {
	text     *widget.Text
	slot     *slot
	width    int
	relayout func()
	// source is the text as given, and fitted as shown: words too long
	// for the width, as paths in an error, cut.
	source string
	fitted string
	cutAt  int
	// face is the text's; its size changes with the window's scale.
	face    *text.Face
	cutWith text.Face
}

// fit cuts what is too long for a line, when the text or the width is new.
func (layout *wrapLayout) fit(width int) {
	layout.text.MaxWidth = float64(width)
	if layout.text.Label != layout.fitted {
		layout.source = layout.text.Label
	} else if layout.cutAt == width && layout.cutWith == *layout.face {
		return
	}
	layout.cutAt, layout.cutWith = width, *layout.face
	layout.fitted = cutWords(layout.source, float64(width), layout.text.ProcessBBCode, func(word string) float64 {
		length, _ := text.Measure(word, *layout.face, 0)
		return length
	})
	layout.text.Label = layout.fitted
}

// tags are the marks Markdown's colours are given with, which take no room.
var tags = regexp.MustCompile(`\[/?(?:color|link)[^\]\s]*\]`)

// cutWords breaks the words of a text that are wider than width.
func cutWords(value string, width float64, tagged bool, measure func(word string) float64) string {
	// A little under, as the text wraps at the width itself.
	if width -= 2; width <= 0 {
		return value
	}
	var out strings.Builder
	for len(value) > 0 {
		end := strings.IndexAny(value, " \n")
		if end < 0 {
			end = len(value)
		}
		word, rest := value[:end], value[end:]
		if len(rest) > 0 {
			word, rest = value[:end+1], value[end+1:]
		}
		value = rest
		bare := strings.TrimRight(word, " \n")
		if tagged {
			bare = tags.ReplaceAllString(bare, "")
		}
		if length := measure(bare); length > width {
			word = cutWord(word, width, tagged, measure)
		}
		out.WriteString(word)
	}
	return out.String()
}

func cutWord(word string, width float64, tagged bool, measure func(word string) float64) string {
	var out strings.Builder
	line := ""
	for len(word) > 0 {
		if tagged {
			if at := tags.FindStringIndex(word); at != nil && at[0] == 0 {
				out.WriteString(word[:at[1]])
				word = word[at[1]:]
				continue
			}
		}
		letter, size := utf8.DecodeRuneInString(word)
		if line != "" && letter != '\n' && letter != ' ' && measure(line+string(letter)) > width {
			out.WriteString("\n")
			line = ""
		}
		line += string(letter)
		out.WriteString(word[:size])
		word = word[size:]
	}
	return out.String()
}

func (layout *wrapLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	layout.fit(layout.width)
	_, height := layout.text.PreferredSize()
	// A row layout leaves out what has no width, its height too.
	return 1, height
}

func (layout *wrapLayout) Layout(children []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != layout.width {
		layout.width, layout.slot.width = rect.Dx(), rect.Dx()
		layout.relayout()
	}
	layout.fit(rect.Dx())
	for _, child := range children {
		child.SetLocation(rect)
	}
}

// modalRoom is the share of the window a modal can take, each way.
const modalRoom = 1 - 2*widgets.ModalMargin

// relayout asks for the whole window to be laid out again.
func (app *app) relayout() {
	if app.root != nil {
		app.root.RequestRelayout()
	}
	// What lies over the window is laid out by itself.
	if app.talk != nil && app.talk.isOpen() {
		widgets.RelayoutUI(app.talk.ui)
	}
	if app.box != nil && app.box.isOpen() && app.box.ui != nil {
		widgets.RelayoutUI(app.box.ui)
	}
	if app.reader != nil && app.reader.isOpen() && app.reader.ui != nil {
		widgets.RelayoutUI(app.reader.ui)
	}
	if app.changesShown != nil && app.changesShown.isOpen() && app.changesShown.ui != nil {
		widgets.RelayoutUI(app.changesShown.ui)
	}
	if app.guides != nil && app.guides.isOpen() && app.guides.ui != nil {
		widgets.RelayoutUI(app.guides.ui)
	}
	if app.components != nil && app.components.isOpen() && app.components.ui != nil {
		widgets.RelayoutUI(app.components.ui)
	}
	if app.gallery != nil && app.gallery.isOpen() && app.gallery.ui != nil {
		widgets.RelayoutUI(app.gallery.ui)
	}
}

// wrapped is text that wraps to the width of what holds it.
func (app *app) wrapped(kit widgets.Kit, value string, colour color.Color, slot *slot) *widget.Container {
	return app.hold(widget.NewText(widget.TextOpts.Text(value, kit.TextFace(), colour)), kit.TextFace(), slot)
}

// readable is text as wrapped has it, that can be selected.
func (app *app) readable(kit widgets.Kit, value string, colour color.Color, slot *slot) *widget.Container {
	return app.holdProse(plainProse(value, kit.TextFace(), colour), slot)
}

// markdown is Markdown that wraps to the width of what holds it.
func (app *app) markdown(source string, slot *slot) []widget.PreferredSizeLocateableWidget {
	theme := app.palette
	colour := func(value color.Color) string { return look.Format(value)[:7] }
	style := markdown.Style{
		Heading: colour(theme.Strong), Strong: colour(theme.Strong), Emphasis: colour(theme.Strong),
		Code: colour(theme.Agent), Link: colour(theme.Link), Dim: colour(theme.Dim),
	}
	var made []widget.PreferredSizeLocateableWidget
	for _, block := range markdown.Blocks(source) {
		if block.Kind == markdown.TextBlock {
			inks := inks{heading: colour(theme.Strong), code: colour(theme.Agent), plain: theme.Text}
			for _, each := range cutTables(block.Source) {
				if each.cells != nil {
					made = append(made, app.table(each.cells, style, inks, slot))
					continue
				}
				shown := app.newProse(markdown.Render(each.text, style), inks)
				shown.selectable()
				made = append(made, app.holdProse(shown, slot))
			}
			continue
		}
		shown := block.Source
		if block.Kind == markdown.DiagramBlock {
			shown = "```\n" + shown + "\n```"
		}
		inset := app.column(0, app.kit.Insets(codeInset, 0, 0, 0))
		inner := slot.narrower(int(codeInset * app.kit.Factor()))
		inset.AddChild(app.holdProse(app.newCode(markdown.Render(shown, style), theme.Text), inner))
		made = append(made, inset)
	}
	return made
}

// hold wraps a text to the width of what holds it.
func (app *app) hold(label *widget.Text, face *text.Face, slot *slot) *widget.Container {
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(&wrapLayout{text: label, face: face, slot: slot, width: slot.width, relayout: app.relayout}),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	holder.AddChild(label)
	return holder
}

// holdProse wraps prose to the width of what holds it.
func (app *app) holdProse(shown *prose, slot *slot) *widget.Container {
	shown.wrap(slot.width)
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(&proseLayout{prose: shown, slot: slot, relayout: app.relayout}),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	holder.AddChild(shown)
	return holder
}

// wrappingFlow is pixframe's, but a button too wide for it has its words on more
// lines, as what the agent suggests to say can be long.
type wrappingFlow struct {
	*widgets.FlowLayout
	face *text.Face
	// width is the last it had, and whole the labels that were cut.
	width int
	whole map[*widget.Text]cutLabel
}

// cutLabel is a label as given, and with its longest words cut.
type cutLabel struct{ given, shown string }

// fit has each button be no wider than the layout.
func (layout *wrappingFlow) fit(children []widget.PreferredSizeLocateableWidget) {
	if layout.width <= 0 {
		return
	}
	for _, child := range children {
		button, ok := child.(*widget.Button)
		if !ok || button.Text() == nil {
			continue
		}
		label := button.Text()
		if cut, known := layout.whole[label]; known && label.Label == cut.shown {
			label.Label = cut.given
		}
		delete(layout.whole, label)
		position := widget.TextPositionCenter
		label.MaxWidth = 0
		if wide, _ := button.PreferredSize(); wide > layout.width {
			words, _ := label.PreferredSize()
			room := float64(max(1, layout.width-(wide-words)))
			cut := cutLabel{given: label.Label, shown: cutWords(label.Label, room, false, func(word string) float64 {
				length, _ := text.Measure(word, *layout.face, 0)
				return length
			})}
			if cut.shown != cut.given {
				layout.whole[label] = cut
				label.Label = cut.shown
			}
			label.MaxWidth, position = room, widget.TextPositionStart
		}
		label.SetPosition(&widget.TextPositioning{HTextPosition: position, VTextPosition: widget.TextPositionCenter})
	}
}

func (layout *wrappingFlow) PreferredSize(children []widget.PreferredSizeLocateableWidget) (int, int) {
	layout.fit(children)
	return layout.FlowLayout.PreferredSize(children)
}

func (layout *wrappingFlow) Layout(children []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	layout.width = rect.Dx()
	layout.fit(children)
	layout.FlowLayout.Layout(children, rect)
}

// flow lays widgets along, wrapping onto more lines.
func (app *app) flow(slot *slot, children ...widget.PreferredSizeLocateableWidget) *widget.Container {
	layout := &wrappingFlow{
		FlowLayout: widgets.NewFlowLayout(int(flowGap*app.kit.Factor()), app.relayout),
		face:       app.strong.TextFace(), whole: map[*widget.Text]cutLabel{}, // the widest a button has
	}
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

// besideWords is a label among the buttons of a flow, in the small size and level with their
// words. It has the width of its own words: wrapped text has none until it is given one, which
// a flow doesn't do, and the buttons would lie over it.
func (app *app) besideWords(value string) *widget.Container {
	_, tall := text.Measure("x", *app.kit.TextFace(), 0)
	_, low := text.Measure("x", *app.small.TextFace(), 0)
	top := 2*app.kit.Factor() + (tall-low)/2 // a flat button's own, and what its words are taller
	holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Padding(&widget.Insets{Top: int(top)}),
	)))
	holder.AddChild(widget.NewText(widget.TextOpts.Text(value, app.small.TextFace(), app.palette.Dim)))
	return holder
}

// button is a rounded button in a fill, lighter or darker under the mouse.
func (app *app) button(label string, tip string, fill color.Color, ink color.Color, run func()) *widget.Button {
	theme, face := app.palette, app.kit.TextFace()
	if fill == color.Color(theme.Accent) {
		face = app.strong.TextFace() // the way on
	}
	make := func(scale float64) *widget.ButtonImage {
		return widgets.RoundedButtonImage(fill, mix(theme.Text, fill, 0.12), mix(theme.Text, fill, 0.22), nil, int(pieceRadius*scale), 0)
	}
	button := widget.NewButton(
		widget.ButtonOpts.Text(label, face, &widget.ButtonTextColor{Idle: ink, Hover: ink, Pressed: ink, Disabled: theme.Dim}),
		widget.ButtonOpts.TextPadding(app.kit.Insets(12, 12, 4, 4)),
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
	return app.pillIn(app.kit, label, fill, ink)
}

func (app *app) pillIn(kit widgets.Kit, label string, fill color.Color, ink color.Color) *widget.Container {
	pill := widget.NewContainer(widget.ContainerOpts.Layout(app.kit.RowLayout(0,
		widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
		widget.RowLayoutOpts.Padding(app.kit.Insets(8, 8, 4, 4)),
	)))
	app.kit.Background(pill, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(fill, nil, int(pieceRadius*scale), 0)
	})
	pill.AddChild(widget.NewText(widget.TextOpts.Text(label, kit.TextFace(), ink)))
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
	kit, made := app.kit, editor.New(options)
	made.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}
	widgets.Keep(kit, made, func(target *editor.Editor, scale float64) {
		target.Rescale(*kit.MonoFace(), int(8*scale))
	})
	return made
}

// controlHeld says whether a shortcut is being pressed.
func controlHeld() bool {
	return ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta) || ebiten.IsKeyPressed(ebiten.KeyAlt)
}
