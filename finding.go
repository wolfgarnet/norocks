package main

import (
	"fmt"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/textedit/editor"

	"github.com/wolfgarnet/norocks/seek"
)

// textFind finds words in what is read, with Ctrl+F. What it is at is selected, so it can
// be copied too.
type textFind struct {
	app *app
	// region is what is looked in, and again makes the page or the dialog anew, with the
	// field or without.
	region func() *readable
	again  func()
	// field is nil while nothing is looked for.
	field  *editor.Editor
	count  *widget.Text
	sought string
	at     int
	// pointing says the place it is at is to be brought in sight, once it has its place on
	// the screen, and stale that the page was made anew since they were counted.
	pointing bool
	stale    bool
}

func (find *textFind) isOpen() bool { return find.field != nil }

// open shows the field, or has the keys go to it.
func (find *textFind) open() {
	if !find.isOpen() {
		find.sought, find.at = "", 0
		find.make("")
		find.again()
	}
	find.app.focusSoon(find.field)
}

func (find *textFind) make(text string) {
	options := find.app.editorOptions("Find in what is said")
	options.MaxLines = 1
	options.Submit = func(string) { find.step(1) }
	options.Intercept = func(key ebiten.Key, shift bool, _ bool) bool {
		if shift && (key == ebiten.KeyEnter || key == ebiten.KeyNumpadEnter) {
			find.step(-1)
			return true
		}
		return false
	}
	find.field = find.app.editor(options)
	find.field.SetText(text)
}

// close takes the field away; false when there was none.
func (find *textFind) close() bool {
	if !find.isOpen() {
		return false
	}
	find.drop()
	find.again()
	return true
}

// drop lets go of it without making the page anew.
func (find *textFind) drop() {
	if find.isOpen() {
		find.field.Focus(false)
		find.app.selection.clear()
		find.field = nil
	}
}

// restyle takes a switch of theme: the field has fixed colours.
func (find *textFind) restyle() {
	if find.isOpen() {
		find.make(find.field.GetText())
	}
}

// add puts the field where the page has it.
func (find *textFind) add(onto *widget.Container) {
	if !find.isOpen() {
		return
	}
	app, theme := find.app, find.app.palette
	find.count = widget.NewText(widget.TextOpts.Text("", app.kit.TextFace(), theme.Dim), widget.TextOpts.WidgetOpts(
		widget.WidgetOpts.LayoutData(widget.GridLayoutData{VerticalPosition: widget.GridLayoutPositionCenter})))
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(8, 0, widget.GridLayoutOpts.Columns(5), widget.GridLayoutOpts.Stretch([]bool{true, false, false, false, false}, nil))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	row.AddChild(find.field, find.count,
		app.button("▲", "The one before (Shift+Enter)", theme.Button, theme.Text, func() { find.step(-1) }),
		app.button("▼", "The next (Enter)", theme.Button, theme.Text, func() { find.step(1) }),
		app.kit.FlatButton("×", "Escape", func() { find.close() }))
	onto.AddChild(row)
	find.stale = true
}

// match is a place the words are at: in which text, and from where to where.
type match struct {
	text  int
	prose *prose
	place [2]int
}

func (find *textFind) spots() []match {
	var found []match
	for index, each := range find.region().texts() {
		for _, place := range seek.Phrase(find.sought, each.words) {
			found = append(found, match{index, each, place})
		}
	}
	return found
}

// step goes to the next, or the one before; round at the ends.
func (find *textFind) step(by int) {
	find.poll() // the key may have come with the last letter
	if count := len(find.spots()); count > 0 {
		find.at = (find.at + by + count) % count
		find.pointing = true
	}
}

// poll follows what is written, and brings what it is at in sight.
func (find *textFind) poll() {
	if !find.isOpen() {
		return
	}
	if text := find.field.GetText(); text != find.sought {
		find.sought, find.at, find.pointing = text, 0, true
	}
	if !find.pointing && !find.stale {
		return
	}
	found := find.spots()
	find.at = max(0, min(find.at, len(found)-1))
	says := ""
	switch {
	case len(found) > 0:
		says = fmt.Sprintf("%d of %d", find.at+1, len(found))
	case find.sought != "":
		says = "Not found"
	}
	if find.stale = false; find.count.Label != says {
		find.count.Label = says
		find.app.relayout()
	}
	if !find.pointing {
		return
	}
	if len(found) == 0 {
		find.pointing = false
		find.app.selection.clear()
		return
	}
	at, region := found[find.at], find.region()
	view := region.scroll.GetWidget().Rect
	if at.prose.GetWidget().Rect.Empty() || view.Empty() {
		return // it is laid out next
	}
	find.pointing = false
	find.app.selection.take(region, at)
	if place := at.prose.pointOf(at.place[0]); place.Y < view.Min.Y+view.Dy()/8 || place.Y > view.Max.Y-view.Dy()/8 {
		region.scroll.ScrollBy(place.Y - view.Min.Y - view.Dy()/3)
	}
}

// take has it be a place that was found.
func (selection *selection) take(region *readable, at match) {
	selection.clear()
	selection.in, selection.from, selection.to = region, letter{at.text, at.place[0]}, letter{at.text, at.place[1]}
	selection.words = [2]string{at.prose.words, at.prose.words}
	selection.mark()
}
