package main

import (
	stdimage "image"
	"image/color"
	"slices"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/part"
)

// The sizes in a figure, before scaling.
const (
	barHigh   = 18
	countSize = 22
	levelSize = 12
	flowSize  = 48
	flowRoom  = 104 // the least each of a flow takes along a row
	flowArrow = 22
	// figureWide is the least width with names beside the bars, and nameWide
	// what they can take there at least.
	figureWide = 380
	nameWide   = 190
	lineGap    = 8
	groupGap   = 20
	limitOver  = 4 // how far the line of a limit sticks out of a bar
)

// figureBox is a figure in its frame.
type figureBox struct{ *widget.Container }

// addFigure shows what is said as a chart, if anything is. options are what the
// user can pick, for a figure that compares them. All are drawn alike: it isn't
// for the figure to say which is best.
func (app *app) addFigure(onto *widget.Container, shown *part.Figure, options []string, within *slot) {
	if !shown.Fits(len(options)) {
		return
	}
	options = shown.Compared(options)
	theme := app.palette
	box := app.column(8, app.kit.InsetsSimple(12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(theme.Raised, theme.Border, int(pieceRadius*scale), max(1, int(scale)))
	})
	inside := &slot{width: max(0, within.width-int(24*app.kit.Factor()))}
	if shown.Title != "" {
		box.AddChild(app.wrapped(app.strong, shown.Title, theme.Strong, inside))
	}
	switch shown.Shape {
	case part.Flow:
		box.AddChild(app.flowFigure(shown.Rows, inside))
	case part.Chart:
		box.AddChild(app.chartFigure(shown, inside))
	default:
		box.AddChild(app.rowsFigure(shown, options, inside))
	}
	if source := shown.Source(); source != "" {
		box.AddChild(app.wrapped(app.small, source, theme.Dim, inside))
	}
	onRightPress(box, func(point stdimage.Point) {
		app.popup.Open(app.figureItems(shown, options), point, app.root.GetWidget().Rect, false)
	})
	onto.AddChild(&figureBox{box})
}

// figureUnder says a press in a widget is on a figure in it, which has a menu
// of its own.
func figureUnder(holder widget.PreferredSizeLocateableWidget, point stdimage.Point) bool {
	parent, ok := holder.(interface {
		Children() []widget.PreferredSizeLocateableWidget
	})
	return ok && slices.ContainsFunc(parent.Children(), func(each widget.PreferredSizeLocateableWidget) bool {
		if _, ok := each.(*figureBox); ok {
			return point.In(each.GetWidget().Rect)
		}
		return figureUnder(each, point)
	})
}

// bare is a text of a figure, to be placed by its layout.
func (app *app) bare(text string, ink color.Color, heavy bool) *prose {
	made := app.newProse(text, inks{plain: ink})
	if heavy {
		made.embolden(app.strong.TextFace(), ink)
	}
	return made
}

// high is how high a text is in a width.
func (prose *prose) high(width int) int {
	prose.wrap(max(1, width))
	_, height := prose.PreferredSize()
	return height
}

func (app *app) block(fill color.Color) *widget.Container {
	return widget.NewContainer(widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(fill)))
}

// figureLine is a row of a figure, with a heading over it where one begins.
type figureLine struct {
	heading *prose
	name    *prose
	word    *prose
	marks   []*widget.Graphic
	// bar is as long as its share of the longest; nil for none.
	bar   *widget.Container
	share float64
	// ground and limit are the line of the limit, and what sets it off.
	ground *widget.Container
	limit  *widget.Container
}

// rowsLayout has the names, the marks and the words of a figure's rows under
// each other. With little room the names go over their marks.
type rowsLayout struct {
	app   *app
	slot  *slot
	width int
	lines []*figureLine
	// says is what the limit is, at limit of the way.
	says  *prose
	limit float64
}

// rowsFigure are bars, pictograms or levels.
func (app *app) rowsFigure(shown *part.Figure, options []string, within *slot) *widget.Container {
	theme := app.palette
	layout := &rowsLayout{app: app, slot: within, width: within.width}
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(layout),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	most := 0.0
	for _, each := range shown.Rows {
		most = max(most, each.Value)
	}
	if shown.Limit != nil {
		most = max(most, shown.Limit.Value)
		layout.limit = shown.Limit.Value / most
		layout.says = app.bare(shown.Limit.Name+": "+part.Amount(shown.Limit.Value), theme.Dim, false)
		holder.AddChild(layout.says)
	}
	points := func(size float64) int { return int(size * app.kit.Factor()) }
	for _, group := range shown.Groups(options) {
		for index, each := range group.Rows {
			line := &figureLine{}
			if index == 0 && group.Name != "" {
				line.heading = app.bare(group.Name, theme.Strong, true)
				holder.AddChild(line.heading)
			}
			if each.Name != "" {
				line.name = app.bare(each.Name, theme.Text, false)
				holder.AddChild(line.name)
			}
			switch shown.Shape {
			case part.Bars:
				line.share = each.Value / most
				line.bar = widget.NewContainer()
				app.kit.Background(line.bar, func(scale float64) *image.NineSlice {
					return widgets.RoundedImage(theme.Step, nil, int(4*scale), 0)
				})
				holder.AddChild(line.bar)
				if shown.Limit != nil {
					line.ground, line.limit = app.block(theme.Raised), app.block(theme.Strong)
					holder.AddChild(line.ground, line.limit)
				}
			case part.Pictograms:
				for range int(each.Value) {
					line.marks = append(line.marks, app.picture(part.IconNamed(each.Icon), countSize, theme.Step))
				}
			case part.Levels:
				for level := range 3 {
					look := disc{size: points(levelSize), ink: theme.Step, ground: theme.Raised, rim: theme.Step}
					if level < int(each.Value) {
						look.ground = theme.Step
					}
					line.marks = append(line.marks, app.disc(look))
				}
			}
			for _, mark := range line.marks {
				holder.AddChild(mark)
			}
			if word := shown.Says(each); word != "" {
				line.word = app.bare(word, theme.Text, shown.Shape == part.Bars)
				holder.AddChild(line.word)
			}
			layout.lines = append(layout.lines, line)
		}
	}
	return holder
}

// place finds where all of it goes in a width, puts it there if it is to, and
// gives how high it is.
func (layout *rowsLayout) place(at stdimage.Point, width int, put bool) int {
	points := func(size float64) int { return int(size * layout.app.kit.Factor()) }
	set := func(shown widget.PreferredSizeLocateableWidget, across int, down int, wide int, high int) {
		if put {
			shown.SetLocation(stdimage.Rect(0, 0, wide, high).Add(at).Add(stdimage.Pt(across, down)))
		}
	}
	gap, names, words := points(lineGap), 0, 0
	for _, each := range layout.lines {
		if each.name != nil {
			names = max(names, each.name.natural())
		}
		if each.word != nil && each.bar != nil {
			words = max(words, each.word.natural())
		}
	}
	over := width < points(figureWide)
	left := min(names, max(points(nameWide), width*9/20)) + gap
	if over || names == 0 {
		left = 0
	}
	words = min(words, (width-left)/2)
	longest := max(1, width-left-words-gap)
	down := 0
	if layout.says != nil {
		wide := min(width, layout.says.natural())
		high := layout.says.high(wide)
		set(layout.says, max(0, min(width-wide, left+int(layout.limit*float64(longest))-wide/2)), 0, wide, high)
		down = high + points(limitOver) + gap/2
	}
	for index, each := range layout.lines {
		if index > 0 {
			down += gap
			if each.heading != nil {
				down += points(groupGap) - gap
			}
		}
		if each.heading != nil {
			high := each.heading.high(width)
			set(each.heading, 0, down, width, high)
			down += high + gap/2
		}
		name := 0
		if each.name != nil {
			wide := width
			if !over {
				wide = left - gap
			}
			name = each.name.high(wide)
			if over {
				set(each.name, 0, down, wide, name)
				down += name + gap/2
				name = 0
			}
		}
		word, marks := 0, 0
		if each.bar != nil {
			marks = points(barHigh)
			if each.word != nil {
				word = each.word.high(words)
			}
		}
		// The marks, wrapped, and the word after them or under them.
		side, step := 0, 0
		if len(each.marks) > 0 {
			side = each.marks[0].Image.Bounds().Dx()
			step = side + max(2, side/6)
		}
		perRow := max(1, (width-left)/max(1, step))
		beside := min(len(each.marks), perRow)*step + gap
		if each.bar == nil {
			marks = (len(each.marks) + perRow - 1) / perRow * step
			if each.word != nil && beside+each.word.natural() <= width-left {
				word = each.word.high(each.word.natural())
			}
		}
		high := max(name, marks, word)
		if each.name != nil && !over {
			set(each.name, 0, down+(high-name)/2, left-gap, name)
		}
		top := down + (high-marks)/2
		if each.bar != nil {
			long := int(each.share * float64(longest))
			if each.share > 0 {
				long = max(points(2), long)
			}
			set(each.bar, left, top, long, marks)
			if each.word != nil {
				after := long
				if each.limit != nil && long < int(layout.limit*float64(longest)) {
					// Clear of the line of the limit, where it would be on it.
					if line := int(layout.limit * float64(longest)); long+gap+each.word.natural() > line-gap {
						after = line
					}
				}
				after = min(after, width-left-words-gap)
				set(each.word, left+after+gap, down+(high-word)/2, words, word)
			}
			if each.limit != nil {
				line := left + int(layout.limit*float64(longest))
				thick, out := max(1, points(2)), points(limitOver)
				set(each.ground, line-thick, top, 3*thick, marks)
				set(each.limit, line, top-out, thick, marks+2*out)
			}
			down += high
			continue
		}
		for place, mark := range each.marks {
			set(mark, left+place%perRow*step, top+place/perRow*step, side, side)
		}
		if each.word != nil {
			if word > 0 {
				set(each.word, left+beside, down+(high-word)/2, each.word.natural(), word)
			} else {
				under := each.word.high(width - left)
				set(each.word, left, down+high+gap/2, width-left, under)
				high += gap/2 + under
			}
		}
		down += high
	}
	return down
}

func (layout *rowsLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	return 1, layout.place(stdimage.Point{}, max(1, layout.width), false)
}

func (layout *rowsLayout) Layout(_ []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != layout.width {
		layout.width, layout.slot.width = rect.Dx(), rect.Dx()
		layout.app.relayout()
	}
	layout.place(rect.Min, max(1, rect.Dx()), true)
}

// flowLayout has what happens in order along a row, or down with little room.
type flowLayout struct {
	app    *app
	slot   *slot
	width  int
	stops  []flowStop
	arrows []*widget.Graphic
	// across and down are the arrows for either way.
	across *ebiten.Image
	down   *ebiten.Image
}

type flowStop struct {
	disc   *widget.Graphic
	number *prose
	name   *prose
	note   *prose
}

func (app *app) flowFigure(rows []part.FigureRow, within *slot) *widget.Container {
	theme := app.palette
	layout := &flowLayout{
		app: app, slot: within, width: within.width,
		across: app.picture(iconAcross, flowArrow, theme.Dim).Image, down: app.picture(iconDown, flowArrow, theme.Dim).Image,
	}
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(layout),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	for index, each := range rows {
		icon := part.IconNamed(each.Icon)
		one := flowStop{
			disc: app.disc(disc{icon: icon, size: int(flowSize * app.kit.Factor()), ink: theme.Step, ground: theme.Raised, rim: theme.Step}),
			name: app.bare(each.Name, theme.Strong, true),
		}
		holder.AddChild(one.disc, one.name)
		if icon == "" {
			one.number = app.bare(part.Amount(float64(index+1)), theme.Step, true)
			one.number.centred = true
			holder.AddChild(one.number)
		}
		if each.Note != "" {
			one.note = app.bare(each.Note, theme.Dim, false)
			holder.AddChild(one.note)
		}
		layout.stops = append(layout.stops, one)
		if index > 0 {
			arrow := graphic(layout.across)
			layout.arrows = append(layout.arrows, arrow)
			holder.AddChild(arrow)
		}
	}
	return holder
}

func (layout *flowLayout) place(at stdimage.Point, width int, put bool) int {
	points := func(size float64) int { return int(size * layout.app.kit.Factor()) }
	size, gap, side := points(flowSize), points(lineGap), layout.across.Bounds().Dx()
	set := func(shown widget.PreferredSizeLocateableWidget, across int, down int, wide int, high int) {
		if put {
			shown.SetLocation(stdimage.Rect(0, 0, wide, high).Add(at).Add(stdimage.Pt(across, down)))
		}
	}
	along := width/len(layout.stops) >= points(flowRoom)
	cell, down, most := width/len(layout.stops), 0, 0
	for index, each := range layout.stops {
		texts, wide := []*prose{each.name}, cell-gap
		if each.note != nil {
			texts = append(texts, each.note)
		}
		if !along {
			wide = max(1, width-size-gap)
		}
		high := 0
		for _, text := range texts {
			text.centred = along
			text.width = 0 // it breaks otherwise when it is centred
			high += text.high(wide)
		}
		left, top := index*cell+(cell-size)/2, 0
		if !along {
			if index > 0 {
				layout.turn(index-1, layout.down, put)
				set(layout.arrows[index-1], (size-side)/2, down, side, side)
				down += side
			}
			left, top = 0, down+max(0, (high-size)/2)
		} else if index > 0 {
			layout.turn(index-1, layout.across, put)
			set(layout.arrows[index-1], index*cell-side/2, (size-side)/2, side, side)
		}
		set(each.disc, left, top, size, size)
		if each.number != nil {
			number := each.number.high(size)
			set(each.number, left, top+(size-number)/2, size, number)
		}
		across, text := index*cell+gap/2, size+gap/2
		if !along {
			across, text = size+gap, down+max(0, (size-high)/2)
		}
		for _, each := range texts {
			tall := each.high(wide)
			set(each, across, text, wide, tall)
			text += tall
		}
		if along {
			most = max(most, text)
		} else {
			down += max(size, high)
		}
	}
	return max(most, down)
}

// turn has an arrow lead the way the flow goes.
func (layout *flowLayout) turn(index int, way *ebiten.Image, put bool) {
	if put {
		layout.arrows[index].Image = way
	}
}

func (layout *flowLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	return 1, layout.place(stdimage.Point{}, max(1, layout.width), false)
}

func (layout *flowLayout) Layout(_ []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != layout.width {
		layout.width, layout.slot.width = rect.Dx(), rect.Dx()
		layout.app.relayout()
	}
	layout.place(rect.Min, max(1, rect.Dx()), true)
}

func (app *app) figureItems(shown *part.Figure, options []string) []menu.Item {
	return []menu.Item{{Name: "Show it as a table", Run: func() {
		title := shown.Title
		if title == "" {
			title = "The figure as a table"
		}
		back := app.reader.shown
		app.reader.open(read{title: title, text: shown.Table(options), markdown: true, back: back})
	}}}
}
