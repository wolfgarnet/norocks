package main

import (
	stdimage "image"
	"image/color"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/part"
)

// The sizes in a sketch, before scaling.
const (
	phoneWide   = 270
	deskWide    = 520
	screenInset = 12
	screenGap   = 20 // between two screens
	itemGap     = 8
	itemInset   = 8
	pictureHigh = 84
	pictureIcon = 28
	tickSize    = 14
	shareLeast  = 56 // the least of a row each can have beside others
)

const sketchSays = "A sketch of how it could look. Nothing in it works, and nothing is agreed on by it"

// addSketch shows a sketch in its frame, if there is one. items is what can be done
// with it.
func (app *app) addSketch(onto *widget.Container, shown *part.Sketch, within *slot, items func() []menu.Item) {
	if shown == nil {
		return
	}
	theme := app.palette
	box := app.column(8, app.kit.InsetsSimple(12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(theme.Raised, theme.Border, int(pieceRadius*scale), max(1, int(scale)))
	})
	inside := &slot{width: max(0, within.width-int(24*app.kit.Factor()))}
	if shown.Title != "" {
		box.AddChild(app.wrapped(app.strong, shown.Title, theme.Strong, inside))
	}
	box.AddChild(app.sketchScreens(shown, inside), app.wrapped(app.small, sketchSays, theme.Dim, inside))
	onRightPress(box, func(point stdimage.Point) {
		all := []menu.Item{{Name: "Read it as words", Run: func() { app.readSketch(shown) }}}
		if items != nil {
			all = append(all, items()...)
		}
		app.popup.Open(all, point, app.root.GetWidget().Rect, false)
	})
	onto.AddChild(&figureBox{box}) // its menu is its own, not that of the card it is in
}

func (app *app) readSketch(shown *part.Sketch) {
	title := shown.Title
	if title == "" {
		title = "The sketch as words"
	}
	back := app.reader.shown
	app.reader.open(read{title: title, text: shown.Words(), markdown: true, back: back})
}

// sketched is something on a screen, as it is drawn.
type sketched struct {
	kind part.ItemKind
	// ground is what is behind it: a frame, a button, a line.
	ground *widget.Container
	texts  []*prose
	icon   *widget.Graphic
	// marks are the lines between those of a list, or under the open tab.
	marks  []*widget.Container
	inside []*sketched
}

// sketchedScreen is one screen: its name, its frame and what is in it.
type sketchedScreen struct {
	name  *prose
	frame *widget.Container
	wide  float64
	items []*sketched
}

// sketchLayout has the screens beside each other as far as there is room.
type sketchLayout struct {
	app     *app
	slot    *slot
	width   int
	screens []*sketchedScreen
}

func (app *app) sketchScreens(shown *part.Sketch, within *slot) *widget.Container {
	layout := &sketchLayout{app: app, slot: within, width: within.width}
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(layout),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	theme := app.palette
	for index := range shown.Screens {
		given := &shown.Screens[index]
		screen := &sketchedScreen{wide: phoneWide, frame: app.framed(theme.Background, theme.Dim, cardRadius)}
		if given.Wide {
			screen.wide = deskWide
		}
		if given.Name != "" {
			screen.name = app.bare(given.Name, theme.Dim, false)
			holder.AddChild(screen.name)
		}
		holder.AddChild(screen.frame)
		screen.items = app.sketchItems(holder, given, 0)
		layout.screens = append(layout.screens, screen)
	}
	return holder
}

// framed is a ground with an edge around it.
func (app *app) framed(fill color.Color, edge color.Color, radius float64) *widget.Container {
	made := widget.NewContainer()
	app.kit.Background(made, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(fill, edge, int(radius*scale), max(1, int(scale)))
	})
	return made
}

// sketchItems makes what is in a row or a box, or on the screen itself. What is
// behind is added before what is on it.
func (app *app) sketchItems(holder *widget.Container, screen *part.Screen, place int) []*sketched {
	theme := app.palette
	var made []*sketched
	for _, at := range screen.Inside(place) {
		item := &screen.Items[at-1]
		one := &sketched{kind: item.Kind}
		text := func(value string, ink color.Color, heavy bool) {
			if value != "" {
				one.texts = append(one.texts, app.bare(value, ink, heavy))
			}
		}
		switch item.Kind {
		case part.SketchTitle:
			text(item.Text, theme.Strong, true)
		case part.SketchText:
			text(item.Text, theme.Text, false)
		case part.SketchButton:
			fill, edge, ink := color.Color(theme.Raised), color.Color(theme.Dim), color.Color(theme.Text)
			if item.On {
				fill, edge, ink = theme.Step, theme.Step, theme.OnKind
			}
			one.ground = app.framed(fill, edge, itemInset)
			text(item.Text, ink, item.On)
		case part.SketchField:
			one.ground = app.framed(theme.Raised, theme.Border, 4)
			// The name first, "" for none, and then what stands in it.
			one.texts = []*prose{app.bare(item.Text, theme.Dim, false), app.bare(item.Note, theme.Text, false)}
		case part.SketchChoice:
			fill := color.Color(theme.Raised)
			if item.On {
				fill = theme.Step
			}
			one.ground = app.framed(fill, theme.Step, 4)
			text(item.Text, theme.Text, false)
		case part.SketchList:
			one.ground = app.framed(theme.Raised, theme.Border, 4)
			for index, line := range item.Lines {
				text(line, theme.Text, false)
				if index > 0 {
					one.marks = append(one.marks, app.block(theme.Border))
				}
			}
		case part.SketchPicture:
			one.ground = app.framed(mix(theme.Step, theme.Raised, 0.12), theme.Border, 4)
			icon := item.Icon
			if icon == "" {
				icon = "picture"
			}
			one.icon = app.picture(icon, pictureIcon, theme.Step)
			text(item.Text, theme.Dim, false)
		case part.SketchTabs:
			for index, line := range item.Lines {
				ink := theme.Dim
				if index == 0 {
					ink = theme.Strong
				}
				text(line, ink, index == 0)
			}
			one.marks = []*widget.Container{app.block(theme.Step)}
		case part.SketchLine:
			one.ground = app.block(theme.Border)
		case part.SketchBox:
			one.ground = app.framed(theme.Raised, theme.Border, itemInset)
		}
		if one.ground != nil {
			holder.AddChild(one.ground)
		}
		for _, each := range one.marks {
			holder.AddChild(each)
		}
		for _, each := range one.texts {
			holder.AddChild(each)
		}
		if one.icon != nil {
			holder.AddChild(one.icon)
		}
		one.inside = app.sketchItems(holder, screen, at)
		made = append(made, one)
	}
	return made
}

func (layout *sketchLayout) points(size float64) int { return int(size * layout.app.kit.Factor()) }

// placing puts what is drawn where it goes, or only finds how much room it takes.
type placing struct {
	layout *sketchLayout
	put    bool
}

func (placing placing) set(shown widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if placing.put {
		shown.SetLocation(rect)
	}
}

// text puts a text in a width, and gives how high it is.
func (placing placing) text(shown *prose, at stdimage.Point, wide int) int {
	high := shown.high(wide)
	placing.set(shown, stdimage.Rect(0, 0, max(1, wide), high).Add(at))
	return high
}

// natural is how wide something is by itself in a row; 0 for what takes what is left.
func (placing placing) natural(item *sketched) int {
	inset := placing.layout.points(itemInset)
	switch item.kind {
	case part.SketchButton:
		return item.texts[0].natural() + 4*inset
	case part.SketchChoice:
		return placing.layout.points(tickSize) + inset + item.texts[0].natural()
	}
	return 0
}

// column puts things under each other, and gives how high they are.
func (placing placing) column(items []*sketched, at stdimage.Point, wide int) int {
	down := 0
	for _, each := range items {
		gap := 0
		if down > 0 {
			gap = placing.layout.points(itemGap)
		}
		if high := placing.item(each, at.Add(stdimage.Pt(0, down+gap)), wide); high > 0 {
			down += gap + high
		}
	}
	return down
}

// row puts things beside each other: what has a width of its own has that, and the
// rest share what is left. Without room for that they are under each other.
func (placing placing) row(items []*sketched, at stdimage.Point, wide int) int {
	if len(items) == 0 {
		return 0
	}
	gap, left, shares := placing.layout.points(itemGap), wide, 0
	widths := make([]int, len(items))
	for index, each := range items {
		if widths[index] = placing.natural(each); widths[index] == 0 {
			shares++
		}
		left -= widths[index]
	}
	left -= gap * (len(items) - 1)
	if left < shares*placing.layout.points(shareLeast) {
		return placing.column(items, at, wide)
	}
	measure := placing
	measure.put = false
	most, highs := 0, make([]int, len(items))
	for index, each := range items {
		if widths[index] == 0 {
			widths[index] = left / shares
		}
		highs[index] = measure.item(each, at, widths[index])
		most = max(most, highs[index])
	}
	across := 0
	for index, each := range items {
		placing.item(each, at.Add(stdimage.Pt(across, (most-highs[index])/2)), widths[index])
		across += widths[index] + gap
	}
	return most
}

// item puts one thing, with what is in it, and gives how high it is.
func (placing placing) item(item *sketched, at stdimage.Point, wide int) int {
	points := placing.layout.points
	inset := points(itemInset)
	ground := func(across int, wide int, high int) {
		placing.set(item.ground, stdimage.Rect(0, 0, wide, high).Add(at).Add(stdimage.Pt(across, 0)))
	}
	switch item.kind {
	case part.SketchTitle, part.SketchText:
		return placing.text(item.texts[0], at, wide)
	case part.SketchButton:
		whole := min(wide, placing.natural(item))
		inside := whole - 4*inset
		high := placing.text(item.texts[0], at.Add(stdimage.Pt(2*inset, inset)), inside) + 2*inset
		ground(0, whole, high)
		return high
	case part.SketchField:
		down := 0
		if item.texts[0].words != "" {
			down = placing.text(item.texts[0], at, wide)
		} else {
			placing.text(item.texts[0], at, wide)
		}
		high := placing.text(item.texts[1], at.Add(stdimage.Pt(inset, down+inset)), wide-2*inset) + 2*inset
		placing.set(item.ground, stdimage.Rect(0, down, wide, down+high).Add(at))
		return down + high
	case part.SketchChoice:
		side := points(tickSize)
		high := max(side, placing.text(item.texts[0], at.Add(stdimage.Pt(side+inset, 0)), wide-side-inset))
		first := min(high, int(item.texts[0].rowHeight()))
		placing.set(item.ground, stdimage.Rect(0, 0, side, side).Add(at).Add(stdimage.Pt(0, max(0, (first-side)/2))))
		return high
	case part.SketchList:
		down := 0
		for index, each := range item.texts {
			if index > 0 {
				placing.set(item.marks[index-1], stdimage.Rect(0, down, wide, down+max(1, points(1))).Add(at))
			}
			down += placing.text(each, at.Add(stdimage.Pt(inset, down+inset)), wide-2*inset) + 2*inset
		}
		ground(0, wide, down)
		return down
	case part.SketchPicture:
		side, words := item.icon.Image.Bounds().Dx(), 0
		for _, each := range item.texts {
			words = each.high(wide-2*inset) + inset/2
		}
		high := max(points(pictureHigh), side+words+2*inset)
		top := (high - side - words) / 2
		placing.set(item.icon, stdimage.Rect(0, 0, side, side).Add(at).Add(stdimage.Pt((wide-side)/2, top)))
		for _, each := range item.texts {
			inside := min(wide-2*inset, each.natural())
			placing.text(each, at.Add(stdimage.Pt((wide-inside)/2, top+side+inset/2)), inside)
		}
		ground(0, wide, high)
		return high
	case part.SketchTabs:
		across, down, row := 0, 0, 0
		under := max(2, points(2))
		for index, each := range item.texts {
			own := min(wide, each.natural())
			if across > 0 && across+own > wide {
				across, down = 0, down+row+2*under
				row = 0
			}
			row = max(row, placing.text(each, at.Add(stdimage.Pt(across, down)), own))
			if index == 0 {
				placing.set(item.marks[0], stdimage.Rect(0, row+under/2, own, row+under/2+under).Add(at))
			}
			across += own + 2*inset
		}
		return down + row + 2*under
	case part.SketchLine:
		high := max(1, points(1))
		ground(0, wide, high)
		return high
	case part.SketchRow:
		return placing.row(item.inside, at, wide)
	case part.SketchBox:
		if len(item.inside) == 0 {
			ground(0, 0, 0)
			return 0
		}
		high := placing.column(item.inside, at.Add(stdimage.Pt(inset, inset)), wide-2*inset) + 2*inset
		ground(0, wide, high)
		return high
	}
	return 0
}

// place finds where the screens go in a width, puts them there if they are to, and
// gives how high all is.
func (layout *sketchLayout) place(at stdimage.Point, width int, put bool) int {
	placing := placing{layout: layout, put: put}
	gap, inset := layout.points(screenGap), layout.points(screenInset)
	across, down, row := 0, 0, 0
	for _, each := range layout.screens {
		wide := min(width, layout.points(each.wide))
		if across > 0 && across+wide > width {
			across, down, row = 0, down+row+gap, 0
		}
		corner, name := at.Add(stdimage.Pt(across, down)), 0
		if each.name != nil {
			name = placing.text(each.name, corner, wide) + layout.points(4)
		}
		high := placing.column(each.items, corner.Add(stdimage.Pt(inset, name+inset)), wide-2*inset) + 2*inset
		placing.set(each.frame, stdimage.Rect(0, name, wide, name+high).Add(corner))
		row = max(row, name+high)
		across += wide + gap
	}
	return down + row
}

func (layout *sketchLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	return 1, layout.place(stdimage.Point{}, max(1, layout.width), false)
}

func (layout *sketchLayout) Layout(_ []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != layout.width {
		layout.width, layout.slot.width = rect.Dx(), rect.Dx()
		layout.app.relayout()
	}
	layout.place(rect.Min, max(1, rect.Dx()), true)
}
