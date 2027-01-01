package main

import (
	stdimage "image"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/pixframe/keys"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/part"
)

// letter is a place in what is read: a text of it, and how far into that.
type letter struct{ text, at int }

// before says it comes before another.
func (place letter) before(other letter) bool {
	return place.text < other.text || place.text == other.text && place.at < other.at
}

// readable is where text is read, and can be selected across all it holds.
type readable struct {
	within *widget.Container
	scroll *widgets.Scroll
}

// selection is the text selected by the mouse; one at a time in the window.
type selection struct {
	app *app
	in  *readable
	// from is where it began, and to where the mouse has come to.
	from, to letter
	// words are the texts it begins and ends in. What is read is made again
	// often, and the selection goes when they are no longer there.
	words    [2]string
	dragging bool
}

// selects lets what is read in a scroll be selected.
func (app *app) selects(within *widget.Container, scroll *widgets.Scroll) *readable {
	region := &readable{within: within, scroll: scroll}
	within.GetWidget().MouseButtonPressedEvent.AddHandler(func(event any) {
		if press, ok := event.(*widget.WidgetMouseButtonPressedEventArgs); ok && press.Button == ebiten.MouseButtonLeft {
			app.selection.begin(region, within.GetWidget().Rect.Min.Add(stdimage.Pt(press.OffsetX, press.OffsetY)))
		}
	})
	return region
}

// texts are those that can be selected, in the order they are read.
func (region *readable) texts() []*prose {
	var found []*prose
	var look func(from widget.PreferredSizeLocateableWidget)
	look = func(from widget.PreferredSizeLocateableWidget) {
		if _, drawn := from.(*figureBox); drawn {
			return
		}
		if text, ok := from.(*prose); ok && text.read {
			found = append(found, text)
		}
		if parent, ok := from.(holder); ok {
			for _, each := range parent.Children() {
				look(each)
			}
		}
	}
	look(region.within)
	return found
}

// begin starts anew where text is pressed. A press anywhere else lets go of what
// was selected.
func (selection *selection) begin(region *readable, point stdimage.Point) {
	selection.clear()
	if !point.In(region.scroll.GetWidget().Rect) || takesPress(region.within, point) {
		return
	}
	for index, each := range region.texts() {
		if point.In(each.GetWidget().Rect) {
			place := letter{index, each.letterAt(point)}
			selection.in, selection.from, selection.to, selection.dragging = region, place, place, true
			selection.words = [2]string{each.words, each.words}
			return
		}
	}
}

// drag has it reach to a point: in the text there, or the nearest above it.
func (selection *selection) drag(point stdimage.Point) {
	texts := selection.in.texts()
	if !selection.stands(texts) {
		selection.clear()
		return
	}
	to := 0
	for index, each := range texts {
		rect := each.GetWidget().Rect
		if rect.Min.Y > point.Y {
			break
		}
		// Cells of a table lie beside each other.
		if rect.Min.X <= point.X || rect.Min.Y > texts[to].GetWidget().Rect.Min.Y {
			to = index
		}
	}
	selection.to = letter{to, texts[to].letterAt(point)}
	selection.words[1] = texts[to].words
}

// stands says the texts it is in are still where they were.
func (selection *selection) stands(texts []*prose) bool {
	for index, place := range []letter{selection.from, selection.to} {
		if place.text >= len(texts) || texts[place.text].words != selection.words[index] {
			return false
		}
	}
	return true
}

func (selection *selection) clear() {
	if selection.in == nil {
		return
	}
	for _, each := range selection.in.texts() {
		each.from, each.to = 0, 0
	}
	selection.in, selection.dragging = nil, false
}

// some says there is text selected.
func (selection *selection) some() bool { return selection.in != nil && selection.from != selection.to }

// ends are its first letter and the one after its last.
func (selection *selection) ends() (letter, letter) {
	if selection.to.before(selection.from) {
		return selection.to, selection.from
	}
	return selection.from, selection.to
}

// mark shows it in the texts there are now.
func (selection *selection) mark() {
	if selection.in == nil {
		return
	}
	texts := selection.in.texts()
	if !selection.stands(texts) {
		selection.clear()
		return
	}
	first, last := selection.ends()
	for index, each := range texts {
		each.from, each.to = 0, 0
		if index < first.text || index > last.text {
			continue
		}
		if each.to = len(each.words); index == last.text {
			each.to = last.at
		}
		if index == first.text {
			each.from = first.at
		}
	}
}

// text is what is selected: the cells of a table's row with tabs between.
func (selection *selection) text() string {
	if !selection.some() {
		return ""
	}
	selection.mark()
	var out strings.Builder
	var last *prose
	if selection.in == nil {
		return ""
	}
	for _, each := range selection.in.texts() {
		if each.from == each.to {
			continue
		}
		if last != nil {
			switch {
			case each.cell && last.cell && each.GetWidget().Rect.Min.Y == last.GetWidget().Rect.Min.Y:
				out.WriteString("\t")
			case each.cell && last.cell:
				out.WriteString("\n")
			default:
				out.WriteString("\n\n")
			}
		}
		out.WriteString(each.words[each.from:each.to])
		last = each
	}
	return out.String()
}

func (selection *selection) copy() {
	selection.app.kit.Copy(selection.text(), &selection.app.window.Notices)
}

// scrollsBy is how far a tick scrolls while the mouse is held past the edge,
// before scaling.
const scrollsBy = 8

// update follows the mouse and the keys, from whatever is on top.
func (selection *selection) update() {
	if selection.in == nil {
		return
	}
	point, view := stdimage.Pt(ebiten.CursorPosition()), selection.in.scroll.GetWidget().Rect
	switch {
	case selection.dragging && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft):
		step := int(scrollsBy * selection.app.kit.Factor())
		if point.Y < view.Min.Y {
			selection.in.scroll.ScrollBy(-step)
		} else if point.Y >= view.Max.Y {
			selection.in.scroll.ScrollBy(step)
		}
		if selection.drag(point); selection.in == nil {
			return
		}
	case selection.dragging:
		if selection.dragging = false; !selection.some() {
			selection.clear() // it was only a press
			return
		}
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && !point.In(view):
		selection.clear()
		return
	}
	if selection.mark(); selection.some() && keys.ControlPressed(ebiten.KeyC) {
		selection.copy()
	}
}

// copyItems are the ways to copy a message, or what is selected in it.
func (app *app) copyItems(whole string) []menu.Item {
	var items []menu.Item
	if app.selection.some() {
		items = append(items, menu.Item{Name: "Copy what is selected", Key: "Ctrl+C", Run: app.selection.copy})
	}
	if whole = strings.TrimSpace(whole); whole != "" {
		items = append(items, menu.Item{Name: "Copy", Run: func() { app.kit.Copy(whole, &app.window.Notices) }})
	}
	return items
}

// copies puts the ways to copy a message under a right press on it, after what
// else there is to do with it.
func (app *app) copies(message *widget.Container, whole func() string, more ...menu.Item) {
	onRightPress(message, func(point stdimage.Point) {
		app.popup.Open(append(app.copyItems(whole()), more...), point, app.root.GetWidget().Rect, false)
	})
}

// cardText is what a card says, to copy.
func cardText(shown *part.Part) string {
	lines := []string{shown.Title}
	if said := decided(shown); said != shown.Title && shown.Decided() {
		lines = append(lines, said)
	}
	for _, each := range []string{shown.Body, shown.Why} {
		if each != "" {
			lines = append(lines, each)
		}
	}
	return strings.Join(lines, "\n\n")
}
