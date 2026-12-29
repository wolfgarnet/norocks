package main

import (
	stdimage "image"
	"image/color"
	"math"
	"time"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The sizes of the path and its stops, before scaling.
const (
	stopRoom  = 118 // the least a stop takes along a row
	stopSize  = 64
	goalSize  = 84
	stopWave  = 40 // how far every other stop is lower
	stopRise  = 50 // how far a path on one row climbs
	stopGap   = 8
	trailGap  = 20 // between rows
	trailWide = 26
	// turnRoom is the room at each side for the path to turn in, clear of the
	// names.
	turnRoom = 38
	dotEvery = 13
	dotSize  = 1.7
	// rowLeast is the fewest stops on a row; with room for fewer the path runs
	// straight down.
	rowLeast = 3
)

// trailFor is how long the path takes to be drawn.
const trailFor = 900 * time.Millisecond

// stop is a place on the path: what it looks like, its name, and what there is
// to know there.
type stop struct {
	look disc
	// number shows on the disc when there is no icon.
	number string
	name   string
	dim    bool
	warns  string
	press  func()
}

// trail is a path with stops, from today to the goal.
type trail struct {
	*widget.Container
	app    *app
	layout *trailLayout
	came   time.Time
}

// placedStop is a stop as widgets: the holder is what is pressed.
type placedStop struct {
	// shown is the holder, or what brings it in.
	shown  widget.PreferredSizeLocateableWidget
	disc   *widget.Graphic
	number *prose
	name   *prose
	pin    *widget.Container
	size   int
	// down has the name right of the disc.
	down bool
	// above is the room over the disc, which its row has in common.
	above int
	// gap is what is between the disc and the name.
	gap int
}

// trail makes the path. came is when it came to the screen, for it to be drawn
// from today on.
func (app *app) trail(stops []stop, came time.Time, slot *slot) *trail {
	layout := &trailLayout{app: app, slot: slot, width: slot.width}
	made := &trail{app: app, layout: layout, came: came, Container: widget.NewContainer(
		widget.ContainerOpts.Layout(layout),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)}
	for index, each := range stops {
		one := app.stop(each)
		if !app.still && time.Since(came) < trailFor+enterFor {
			at := came.Add(time.Duration(float64(trailFor) * float64(index) / float64(max(1, len(stops)-1))))
			one.shown = app.kit.Entering(one.shown, at, enterFor)
		}
		layout.stops = append(layout.stops, one)
		made.AddChild(one.shown)
	}
	return made
}

func (app *app) stop(given stop) *placedStop {
	ink := color.Color(app.palette.Strong)
	if given.dim {
		ink = app.palette.Dim
	}
	made := &placedStop{size: given.look.size, disc: app.disc(given.look), name: app.newProse(given.name, inks{plain: ink})}
	if !given.dim {
		made.name.embolden(app.strong.TextFace(), ink)
	}
	holder := widget.NewContainer(widget.ContainerOpts.Layout(made))
	holder.AddChild(made.disc, made.name)
	if given.number != "" && given.look.icon == "" {
		made.number = app.newProse(given.number, inks{plain: given.look.ink})
		made.number.embolden(app.large.TextFace(), given.look.ink)
		made.number.centred = true
		holder.AddChild(made.number)
	}
	if given.warns != "" {
		made.pin = app.pillIn(app.small, given.warns, app.palette.Note, app.palette.OnKind)
		holder.AddChild(made.pin)
	}
	if given.press != nil {
		over := given.look
		over.ground = mix(over.rim, over.ground, 0.18)
		if given.look.ground == given.look.rim {
			over.ground = given.look.ground
		}
		usual, lit := made.disc.Image, app.disc(over).Image
		about := holder.GetWidget()
		about.CursorHovered = input.CURSOR_POINTER
		about.CursorEnterEvent.AddHandler(func(any) { made.disc.Image = lit })
		about.CursorExitEvent.AddHandler(func(any) { made.disc.Image = usual })
		about.MouseButtonClickedEvent.AddHandler(func(any) { given.press() })
	}
	made.shown = holder
	return made
}

// PreferredSize isn't asked for: the trail says where a stop goes.
func (stop *placedStop) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	return stop.size, stop.size
}

// Layout places what a stop is made of in the room it has.
func (stop *placedStop) Layout(_ []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	put := func(child widget.PreferredSizeLocateableWidget, across int, down int, wide int, high int) {
		child.SetLocation(stdimage.Rect(across, down, across+wide, down+high))
	}
	pinWide, pinHigh := 0, 0
	if stop.pin != nil {
		pinWide, pinHigh = stop.pin.PreferredSize()
	}
	_, nameHigh := stop.name.PreferredSize()
	left, top := rect.Min.X+(rect.Dx()-stop.size)/2, rect.Min.Y+stop.above
	if stop.down {
		left = rect.Min.X + (stop.above-stop.size)/2
		top = rect.Min.Y + (rect.Dy()-stop.size)/2
		across := rect.Min.X + stop.above + stop.gap
		text := nameHigh + pinHigh
		put(stop.name, across, rect.Min.Y+(rect.Dy()-text)/2, rect.Max.X-across, nameHigh)
		if stop.pin != nil {
			put(stop.pin, across, rect.Min.Y+(rect.Dy()-text)/2+nameHigh, pinWide, pinHigh)
		}
	} else {
		put(stop.name, rect.Min.X+(rect.Dx()-stop.name.width)/2, top+stop.size+stop.gap, stop.name.width, nameHigh)
		if stop.pin != nil {
			put(stop.pin, rect.Min.X+(rect.Dx()-pinWide)/2, top-pinHigh-stop.gap/2, pinWide, pinHigh)
		}
	}
	put(stop.disc, left, top, stop.size, stop.size)
	if stop.number != nil {
		stop.number.wrap(stop.size)
		_, high := stop.number.PreferredSize()
		put(stop.number, left, top+(stop.size-high)/2, stop.size, high)
	}
}

// trailLayout puts the stops along a path that fits the width: on one row, on
// several that turn back and forth, or straight down.
type trailLayout struct {
	app   *app
	stops []*placedStop
	slot  *slot
	width int
	// path is the middle of the path, from the corner of the trail, and
	// length how long it is to each spot of it.
	path   []spot
	length []float64
}

// fit finds where each stop goes in a width, and how high it all is.
func (layout *trailLayout) fit(width int) ([]stdimage.Rectangle, int) {
	points := func(size float64) int { return int(size * layout.app.kit.Factor()) }
	count := len(layout.stops)
	perRow := min(count, width/points(stopRoom))
	if perRow < min(rowLeast, count) {
		return layout.fitDown(width)
	}
	rows, side := 1, 0
	if perRow < count {
		side = points(turnRoom)
		if perRow = (width - 2*side) / points(stopRoom); perRow < rowLeast {
			return layout.fitDown(width)
		}
		rows = (count + perRow - 1) / perRow
	}
	cell := (width - 2*side) / perRow
	rects := make([]stdimage.Rectangle, count)
	middles := make([]spot, count)
	top := 0
	for row := range rows {
		from, to := row*perRow, min(count, (row+1)*perRow)
		pins, name := 0, 0
		for _, each := range layout.stops[from:to] {
			if each.pin != nil {
				_, high := each.pin.PreferredSize()
				pins = max(pins, high+points(stopGap)/2)
			}
			each.name.centred, each.gap, each.down = true, points(stopGap), false
			each.name.wrap(cell - points(stopGap))
			_, high := each.name.PreferredSize()
			name = max(name, high)
		}
		lowest := 0
		for index := from; index < to; index++ {
			each, place := layout.stops[index], index-from
			if row%2 == 1 {
				place = perRow - 1 - place
			}
			// The middle of its disc, from the top of the row.
			middle := pins + points(goalSize)/2
			switch {
			case rows == 1:
				middle += points(stopRise) * (count - 1 - index) / max(1, count-1)
				if index%2 == 0 && index != count-1 {
					middle += points(stopWave)
				}
			case place%2 == 0:
				middle += points(stopWave)
			}
			each.above = pins
			high := pins + each.size + points(stopGap) + name
			rects[index] = stdimage.Rect(place*cell, 0, (place+1)*cell, high).Add(stdimage.Pt(side, top+middle-each.size/2-pins))
			middles[index] = spot{float64(side+place*cell) + float64(cell)/2, float64(top + middle)}
			lowest = max(lowest, rects[index].Max.Y)
		}
		top = lowest + points(trailGap)
	}
	layout.draw(middles, func(index int) float64 {
		if index/perRow == (index+1)/perRow {
			return 0
		}
		// Round the end of a row, inside of the edge: a curve reaches three
		// quarters of the way out to what pulls it.
		around := (float64(cell)/2 + float64(side) - float64(points(trailWide))/2) / 0.75
		if index/perRow%2 == 1 {
			return -around
		}
		return around
	})
	return rects, top - points(trailGap)
}

// fitDown has the stops under each other, their names beside them.
func (layout *trailLayout) fitDown(width int) ([]stdimage.Rectangle, int) {
	points := func(size float64) int { return int(size * layout.app.kit.Factor()) }
	column := points(goalSize)
	var rects []stdimage.Rectangle
	var middles []spot
	top := 0
	for _, each := range layout.stops {
		each.name.centred, each.gap, each.down, each.above = false, points(stopGap), true, column
		each.name.wrap(max(1, width-column-points(stopGap)))
		_, high := each.name.PreferredSize()
		if each.pin != nil {
			_, pin := each.pin.PreferredSize()
			high += pin
		}
		high = max(high, each.size)
		rects = append(rects, stdimage.Rect(0, top, width, top+high))
		middles = append(middles, spot{float64(column) / 2, float64(top) + float64(high)/2})
		top += high + points(trailGap)
	}
	layout.draw(middles, func(int) float64 { return 0 })
	return rects, top - points(trailGap)
}

// draw finds the path through the middles. around is how far out it swings
// between a stop and the next, when it turns back.
func (layout *trailLayout) draw(middles []spot, around func(index int) float64) {
	const pieces = 24
	layout.path, layout.length = nil, nil
	add := func(at spot) {
		length := 0.0
		if count := len(layout.path); count > 0 {
			last := layout.path[count-1]
			length = layout.length[count-1] + math.Hypot(at.across-last.across, at.down-last.down)
		}
		layout.path, layout.length = append(layout.path, at), append(layout.length, length)
	}
	for index, from := range middles {
		if index == len(middles)-1 {
			if index == 0 {
				add(from)
			}
			return
		}
		to := middles[index+1]
		first, second := spot{(from.across + to.across) / 2, from.down}, spot{(from.across + to.across) / 2, to.down}
		if out := around(index); out != 0 {
			first, second = spot{from.across + out, from.down}, spot{to.across + out, to.down}
		}
		for piece := range pieces + 1 {
			share := float64(piece) / pieces
			left := 1 - share
			mixed := func(a float64, b float64, c float64, d float64) float64 {
				return left*left*left*a + 3*left*left*share*b + 3*left*share*share*c + share*share*share*d
			}
			if piece > 0 || index == 0 {
				add(spot{mixed(from.across, first.across, second.across, to.across), mixed(from.down, first.down, second.down, to.down)})
			}
		}
	}
}

func (layout *trailLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	_, height := layout.fit(max(1, layout.width))
	return 1, height
}

func (layout *trailLayout) Layout(_ []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != layout.width {
		layout.width, layout.slot.width = rect.Dx(), rect.Dx()
		layout.app.relayout()
	}
	places, _ := layout.fit(max(1, rect.Dx()))
	for index, each := range layout.stops {
		each.shown.SetLocation(places[index].Add(rect.Min))
	}
}

// share is how much of the path is drawn, from 0 to 1.
func (trail *trail) share() float64 {
	if trail.app.still {
		return 1
	}
	return max(0, min(1, float64(time.Since(trail.came))/float64(trailFor)))
}

// Render draws the path under the stops.
func (trail *trail) Render(screen *ebiten.Image) {
	trail.drawPath(screen)
	trail.Container.Render(screen)
}

func (trail *trail) drawPath(screen *ebiten.Image) {
	layout, rect := trail.layout, trail.GetWidget().Rect
	if len(layout.path) < 2 || rect.Intersect(screen.Bounds()).Empty() {
		return
	}
	theme, factor := trail.app.palette, trail.app.kit.Factor()
	end := trail.share() * layout.length[len(layout.length)-1]
	left, top := float32(rect.Min.X), float32(rect.Min.Y)
	at := func(shown spot) (float32, float32) { return left + float32(shown.across), top + float32(shown.down) }

	var ground, dots vector.Path
	next := dotEvery * factor / 2
	for index, each := range layout.path {
		if layout.length[index] > end {
			break
		}
		across, down := at(each)
		if index == 0 {
			ground.MoveTo(across, down)
			continue
		}
		ground.LineTo(across, down)
		before, long := layout.path[index-1], layout.length[index]-layout.length[index-1]
		for ; next <= layout.length[index] && long > 0; next += dotEvery * factor {
			share := (next - layout.length[index-1]) / long
			across, down := at(spot{before.across + share*(each.across-before.across), before.down + share*(each.down-before.down)})
			radius := float32(dotSize * factor)
			dots.MoveTo(across+radius, down)
			dots.Arc(across, down, radius, 0, 2*math.Pi, vector.Clockwise)
			dots.Close()
		}
	}
	options := func(ink color.Color) *vector.DrawPathOptions {
		made := &vector.DrawPathOptions{AntiAlias: true}
		made.ColorScale.ScaleWithColor(ink)
		return made
	}
	vector.StrokePath(screen, &ground, &vector.StrokeOptions{Width: float32(trailWide * factor), LineCap: vector.LineCapRound, LineJoin: vector.LineJoinRound}, options(mix(theme.Accent, theme.Background, 0.13)))
	vector.FillPath(screen, &dots, nil, options(theme.Accent))
}
