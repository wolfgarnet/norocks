package main

import (
	"cmp"
	stdimage "image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/wolfgarnet/norocks/part"
)

// The sizes in a flow chart, before scaling.
const (
	chartBox   = 190 // the most a box takes along, and boxLeast the least
	boxLeast   = 104
	boxInset   = 14
	chartApart = 16 // between what is next to each other
	chartDrop  = 20 // from a row to the next
	laneRoom   = 16 // what a way back takes at the side
	chartArrow = 5
	bendMost   = 6
)

// chartItem is a place in a row of the chart: a step, what says when a way is
// taken, or where a way only goes through.
type chartItem struct {
	node int // -1 for no step
	text *prose
	wide int
	high int
	// before and after are the items it is joined with, in the rows over and
	// under it.
	before []*chartItem
	after  []*chartItem
	middle float64
	top    int
	order  float64
}

// chartBack is a way that leads up again: from its item, round the side, to a
// step.
type chartBack struct {
	from *chartItem
	row  int
	to   int
}

// chartLayout has the steps of a flow chart in rows, each under what leads to
// it. With too little room they are a list, that says where each goes on.
type chartLayout struct {
	app   *app
	slot  *slot
	width int
	names []*prose
	notes []*prose
	// ways are the same in words, for the list.
	ways  []*prose
	rows  [][]*chartItem
	backs []chartBack
	steps []*chartItem
	// asks are the steps where the ways part, and ends those with none on.
	asks []bool
	ends []bool
	// lines are the ways as placed, from the corner of it, and tips their ends.
	lines  [][]spot
	tips   []spot
	listed bool
	// plain says none of them is an end: it is what things are joined with, and not what
	// happens.
	plain bool
}

// chart is a flow chart: its lines are under what it holds.
type chart struct {
	*widget.Container
	app    *app
	layout *chartLayout
}

func (app *app) chartFigure(shown *part.Figure, within *slot) *chart {
	theme := app.palette
	layout := &chartLayout{app: app, slot: within, width: within.width}
	made := &chart{app: app, layout: layout, Container: widget.NewContainer(
		widget.ContainerOpts.Layout(layout),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)}
	for index, each := range shown.Rows {
		name := app.bare(each.Name, theme.Strong, true)
		made.AddChild(name)
		var note *prose
		if each.Note != "" {
			note = app.bare(each.Note, theme.Dim, false)
			made.AddChild(note)
		}
		ways := app.bare(strings.Join(shown.Ways(each), "\n"), theme.Dim, false)
		made.AddChild(ways)
		layout.names, layout.notes, layout.ways = append(layout.names, name), append(layout.notes, note), append(layout.ways, ways)
		layout.asks, layout.ends = append(layout.asks, len(each.Next) > 1 && each.Next[0].When != ""), append(layout.ends, len(each.Next) == 0)
		layout.steps = append(layout.steps, &chartItem{node: index})
	}
	layout.join(shown.Rows, func(when string) *prose {
		text := app.bare(when, theme.Text, false)
		text.centred = true
		made.AddChild(text)
		return text
	})
	return made
}

// join puts the steps in rows: those of steps on the even ones, what says when
// a way is taken on the odd ones between.
func (layout *chartLayout) join(rows []part.FigureRow, says func(when string) *prose) {
	back, ranks := ranked(rows)
	most := slices.Max(ranks)
	layout.rows = make([][]*chartItem, 2*most+2)
	var seen []int
	var visit func(at int)
	visit = func(at int) {
		if slices.Contains(seen, at) {
			return
		}
		seen = append(seen, at)
		layout.rows[2*ranks[at]] = append(layout.rows[2*ranks[at]], layout.steps[at])
		for place, way := range rows[at].Next {
			last := layout.steps[at]
			add := func(row int, text *prose) {
				item := &chartItem{node: -1, text: text, before: []*chartItem{last}}
				last.after = append(last.after, item)
				layout.rows[row] = append(layout.rows[row], item)
				last = item
			}
			var text *prose
			if way.When != "" {
				text = says(way.When)
			}
			add(2*ranks[at]+1, text)
			if back[[2]int{at, place}] {
				layout.backs = append(layout.backs, chartBack{from: last, row: 2*ranks[at] + 1, to: way.To - 1})
				continue
			}
			for row := 2*ranks[at] + 2; row < 2*ranks[way.To-1]; row++ {
				add(row, nil)
			}
			target := layout.steps[way.To-1]
			last.after, target.before = append(last.after, target), append(target.before, last)
			visit(way.To - 1)
		}
	}
	for _, at := range firsts(rows) {
		visit(at)
	}
	layout.sort()
}

// firsts are the steps in the order to begin from: the first, those nothing leads to, and the
// rest. What happens all follows from the first; what things are joined with may not.
func firsts(rows []part.FigureRow) []int {
	led := make([]bool, len(rows))
	for _, each := range rows {
		for _, way := range each.Next {
			led[way.To-1] = true
		}
	}
	order := []int{0}
	for _, wanted := range []bool{false, true} {
		for at := 1; at < len(rows); at++ {
			if led[at] == wanted {
				order = append(order, at)
			}
		}
	}
	return order
}

// ranked is how far down each step is: under all that lead to it, but for the
// ways that lead back, which are named by their step and place.
func ranked(rows []part.FigureRow) (map[[2]int]bool, []int) {
	back := map[[2]int]bool{}
	var after []int
	state := make([]int, len(rows))
	var visit func(at int)
	visit = func(at int) {
		state[at] = 1
		for place, way := range rows[at].Next {
			switch state[way.To-1] {
			case 0:
				visit(way.To - 1)
			case 1:
				back[[2]int{at, place}] = true
			}
		}
		state[at] = 2
		after = append(after, at)
	}
	for _, at := range firsts(rows) {
		if state[at] == 0 {
			visit(at)
		}
	}
	ranks := make([]int, len(rows))
	for _, at := range slices.Backward(after) {
		for place, way := range rows[at].Next {
			if !back[[2]int{at, place}] {
				ranks[way.To-1] = max(ranks[way.To-1], ranks[at]+1)
			}
		}
	}
	return back, ranks
}

// sort orders each row by what it is joined with, for few ways to cross.
func (layout *chartLayout) sort() {
	number := func() {
		for _, row := range layout.rows {
			for index, each := range row {
				each.order = float64(index)
			}
		}
	}
	by := func(row []*chartItem, joined func(each *chartItem) []*chartItem) {
		wants := map[*chartItem]float64{}
		for _, each := range row {
			wants[each] = each.order
			if others := joined(each); len(others) > 0 {
				sum := 0.0
				for _, other := range others {
					sum += other.order
				}
				wants[each] = sum / float64(len(others))
			}
		}
		slices.SortStableFunc(row, func(one *chartItem, other *chartItem) int { return cmp.Compare(wants[one], wants[other]) })
		for index, each := range row {
			each.order = float64(index)
		}
	}
	number()
	for range 4 {
		for _, row := range layout.rows {
			by(row, func(each *chartItem) []*chartItem { return each.before })
		}
		for _, row := range slices.Backward(layout.rows) {
			by(row, func(each *chartItem) []*chartItem { return each.after })
		}
	}
	for _, row := range layout.rows {
		by(row, func(each *chartItem) []*chartItem { return each.before })
	}
}

func (layout *chartLayout) points(size float64) int { return int(size * layout.app.kit.Factor()) }

// measure finds how wide the boxes can be, and how high all is then; false when
// there isn't room.
func (layout *chartLayout) measure(width int) bool {
	apart, box := layout.points(chartApart), layout.points(chartBox)
	for _, row := range layout.rows {
		steps, taken := 0, -apart
		for _, each := range row {
			taken += apart
			switch {
			case each.node >= 0:
				steps++
			case each.text != nil:
				each.wide = min(each.text.natural(), layout.points(boxLeast))
				each.high = each.text.high(each.wide)
				taken += each.wide
			default:
				each.wide, each.high = layout.points(2), 0
				taken += each.wide
			}
		}
		if taken > width {
			return false
		}
		if steps > 0 {
			box = min(box, (width-taken)/steps)
		}
	}
	if box < layout.points(boxLeast) {
		return false
	}
	for index, each := range layout.steps {
		inside := box - 2*layout.points(boxInset)
		each.wide, each.high = box, layout.names[index].high(inside)+2*layout.points(8)
		if note := layout.notes[index]; note != nil {
			each.high += note.high(inside)
		}
	}
	return true
}

// spread puts a row as near to where it would like to be as there is room for.
// Those that would be on each other share the way they have to move.
func (layout *chartLayout) spread(row []*chartItem, width int, wants func(each *chartItem) float64) {
	type group struct {
		sum   float64
		count int
	}
	apart, taken := float64(layout.points(chartApart)), 0.0
	starts := make([]float64, len(row))
	var groups []group
	for index, each := range row {
		starts[index] = taken + float64(each.wide)/2
		taken += float64(each.wide) + apart
		groups = append(groups, group{wants(each) - starts[index], 1})
		for last := len(groups) - 1; last > 0 && groups[last-1].sum/float64(groups[last-1].count) > groups[last].sum/float64(groups[last].count); last-- {
			groups[last-1].sum += groups[last].sum
			groups[last-1].count += groups[last].count
			groups = groups[:last]
		}
	}
	index, most := 0, float64(width)-(taken-apart)
	for _, each := range groups {
		for range each.count {
			row[index].middle = starts[index] + min(max(0, each.sum/float64(each.count)), most)
			index++
		}
	}
}

func middleOf(joined []*chartItem, usual float64) float64 {
	if len(joined) == 0 {
		return usual
	}
	least, most := math.Inf(1), math.Inf(-1)
	for _, each := range joined {
		least, most = min(least, each.middle), max(most, each.middle)
	}
	return (least + most) / 2
}

// arrange finds where all of it goes in a width, and gives how high it is.
func (layout *chartLayout) arrange(width int) int {
	layout.lines, layout.tips = nil, nil
	lanes := len(layout.backs) * layout.points(laneRoom)
	room := width - lanes
	if layout.listed = !layout.measure(room); layout.listed {
		return 0
	}
	for _, row := range layout.rows {
		taken := -layout.points(chartApart)
		for _, each := range row {
			taken += each.wide + layout.points(chartApart)
		}
		from := (room - taken) / 2
		for _, each := range row {
			each.middle = float64(from) + float64(each.wide)/2
			from += each.wide + layout.points(chartApart)
		}
	}
	for range 6 {
		for _, row := range slices.Backward(layout.rows) {
			layout.spread(row, room, func(each *chartItem) float64 { return middleOf(each.after, each.middle) })
		}
		for _, row := range layout.rows {
			layout.spread(row, room, func(each *chartItem) float64 { return middleOf(each.before, each.middle) })
		}
	}
	drop, down := layout.points(chartDrop), 0
	if slices.ContainsFunc(layout.backs, func(each chartBack) bool { return slices.Contains(layout.rows[0], layout.steps[each.to]) }) {
		down = drop // for a way back to the first
	}
	bottoms := make([]int, len(layout.rows))
	for index, row := range layout.rows {
		high := 0
		for _, each := range row {
			high = max(high, each.high)
		}
		for _, each := range row {
			each.top = down + (high-each.high)/2
		}
		bottoms[index] = down + high
		if down += high; len(row) > 0 {
			down += drop
		}
	}
	high := down - drop
	for index, row := range layout.rows {
		// Each that turns does so at a height of its own, not to run into others.
		turns := func(each *chartItem) bool {
			return slices.ContainsFunc(each.after, func(next *chartItem) bool { return math.Abs(each.middle-next.middle) > 1 })
		}
		count, turned := 1, 1
		for _, each := range row {
			if turns(each) {
				count++
			}
		}
		for _, each := range row {
			for _, next := range each.after {
				layout.lead(each, next, float64(bottoms[index])+float64(drop*turned)/float64(count))
			}
			if turns(each) {
				turned++
			}
		}
	}
	for index, each := range layout.backs {
		// Under its row, out to a lane of its own, up, and in over the step.
		target := layout.steps[each.to]
		lane := float64(room) + (float64(index)+0.6)*float64(layout.points(laneRoom))
		over := float64(bottoms[each.row] + drop/2)
		row := slices.IndexFunc(layout.rows, func(row []*chartItem) bool { return slices.Contains(row, target) })
		least := target.top
		for _, other := range layout.rows[row] {
			least = min(least, other.top)
		}
		under := float64(least - drop/2)
		aside := target.middle + float64(target.wide)/4
		layout.lines = append(layout.lines, []spot{
			{each.from.middle, float64(each.from.top + each.from.high)}, {each.from.middle, over}, {lane, over}, {lane, under}, {aside, under}, {aside, float64(target.top)},
		})
		layout.tips = append(layout.tips, spot{aside, float64(target.top)})
		high = max(high, int(over)+layout.points(2))
	}
	return high
}

// lead draws the way from an item to the next: down, across at turn between the
// rows, and down.
func (layout *chartLayout) lead(from *chartItem, to *chartItem, turn float64) {
	line := []spot{{from.middle, float64(from.top + from.high)}}
	if from.text == nil && from.node < 0 {
		line[0].down = float64(from.top)
	}
	if math.Abs(from.middle-to.middle) > 1 {
		line = append(line, spot{from.middle, turn}, spot{to.middle, turn})
	}
	line = append(line, spot{to.middle, float64(to.top)})
	layout.lines = append(layout.lines, line)
	if to.node >= 0 {
		layout.tips = append(layout.tips, spot{to.middle, float64(to.top)})
	}
}

func (layout *chartLayout) show(shown *prose, visible bool) {
	if shown == nil {
		return
	}
	if visible {
		shown.widget.SetVisibility(widget.Visibility_Show)
	} else {
		shown.widget.SetVisibility(widget.Visibility_Hide)
	}
}

func (layout *chartLayout) place(at stdimage.Point, width int, put bool) int {
	high := layout.arrange(width)
	set := func(shown *prose, across int, down int, wide int, high int) {
		if put {
			shown.SetLocation(stdimage.Rect(0, 0, wide, high).Add(at).Add(stdimage.Pt(across, down)))
		}
	}
	if layout.listed {
		down := 0
		for index, name := range layout.names {
			for _, each := range []*prose{name, layout.notes[index], layout.ways[index]} {
				if each == nil || each == layout.ways[index] && layout.ends[index] {
					continue
				}
				each.centred, each.width = false, 0
				tall := each.high(width)
				set(each, 0, down, width, tall)
				down += tall
			}
			down += layout.points(lineGap)
		}
		high = down - layout.points(lineGap)
	}
	if put {
		for index := range layout.ways {
			layout.show(layout.ways[index], layout.listed && !layout.ends[index])
		}
		for _, row := range layout.rows {
			for _, each := range row {
				layout.show(each.text, !layout.listed)
			}
		}
	}
	if layout.listed {
		return high
	}
	for _, row := range layout.rows {
		for _, each := range row {
			across := int(each.middle) - each.wide/2
			switch {
			case each.node >= 0:
				inside := each.wide - 2*layout.points(boxInset)
				down := each.top + layout.points(8)
				for _, text := range []*prose{layout.names[each.node], layout.notes[each.node]} {
					if text != nil {
						text.centred, text.width = true, 0
						tall := text.high(inside)
						set(text, across+layout.points(boxInset), down, inside, tall)
						down += tall
					}
				}
			case each.text != nil:
				set(each.text, across, each.top, each.wide, each.high)
			}
		}
	}
	return high
}

func (layout *chartLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	return 1, layout.place(stdimage.Point{}, max(1, layout.width), false)
}

func (layout *chartLayout) Layout(_ []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != layout.width {
		layout.width, layout.slot.width = rect.Dx(), rect.Dx()
		layout.app.relayout()
	}
	layout.place(rect.Min, max(1, rect.Dx()), true)
}

// stepAt is the step at a point of the window, -1 for none.
func (chart *chart) stepAt(point stdimage.Point) int {
	layout, corner := chart.layout, chart.GetWidget().Rect.Min
	return slices.IndexFunc(layout.steps, func(each *chartItem) bool {
		if layout.listed {
			return point.In(layout.names[each.node].widget.Rect)
		}
		across := int(each.middle) - each.wide/2
		return point.In(stdimage.Rect(across, each.top, across+each.wide, each.top+each.high).Add(corner))
	})
}

// Render draws the ways and the boxes under the words.
func (chart *chart) Render(screen *ebiten.Image) {
	chart.draw(screen)
	chart.Container.Render(screen)
}

func (chart *chart) draw(screen *ebiten.Image) {
	layout, rect := chart.layout, chart.GetWidget().Rect
	if layout.listed || rect.Intersect(screen.Bounds()).Empty() {
		return
	}
	theme, factor := chart.app.palette, float32(chart.app.kit.Factor())
	left, top := float32(rect.Min.X), float32(rect.Min.Y)
	paint := func(ink color.Color) *vector.DrawPathOptions {
		made := &vector.DrawPathOptions{AntiAlias: true}
		made.ColorScale.ScaleWithColor(ink)
		return made
	}
	var ways, tips vector.Path
	for _, line := range layout.lines {
		bent(&ways, line, left, top, bendMost*factor)
	}
	for _, each := range layout.tips {
		across, down, size := left+float32(each.across), top+float32(each.down), chartArrow*factor
		tips.MoveTo(across, down)
		tips.LineTo(across-size, down-1.5*size)
		tips.LineTo(across+size, down-1.5*size)
		tips.Close()
	}
	vector.StrokePath(screen, &ways, &vector.StrokeOptions{Width: 1.5 * factor, LineJoin: vector.LineJoinRound}, paint(theme.Dim))
	vector.FillPath(screen, &tips, nil, paint(theme.Dim))
	for index, each := range layout.steps {
		var box vector.Path
		corners(&box, each, layout.asks[index], left, top, factor)
		edge, fill := color.Color(theme.Step), color.Color(theme.Raised)
		switch {
		case layout.asks[index]:
			edge = theme.Question
			fill = mix(edge, theme.Raised, 0.1)
		case layout.ends[index] && !layout.plain:
			fill = mix(edge, theme.Raised, 0.14)
		}
		vector.FillPath(screen, &box, nil, paint(fill))
		vector.StrokePath(screen, &box, &vector.StrokeOptions{Width: 1.5 * factor, LineJoin: vector.LineJoinRound}, paint(edge))
	}
}

// bent is a line with its corners rounded.
func bent(path *vector.Path, line []spot, left float32, top float32, most float32) {
	at := func(shown spot) (float32, float32) { return left + float32(shown.across), top + float32(shown.down) }
	path.MoveTo(at(line[0]))
	for index := 1; index < len(line)-1; index++ {
		before, here, after := line[index-1], line[index], line[index+1]
		around := min(most, float32(math.Hypot(here.across-before.across, here.down-before.down))/2, float32(math.Hypot(after.across-here.across, after.down-here.down))/2)
		across, down := at(here)
		further, lower := at(after)
		path.ArcTo(across, down, further, lower, around)
	}
	path.LineTo(at(line[len(line)-1]))
}

// corners is the outline of a step: pointed at the sides where it asks.
func corners(path *vector.Path, item *chartItem, asks bool, left float32, top float32, factor float32) {
	from, to := left+float32(item.middle)-float32(item.wide)/2, left+float32(item.middle)+float32(item.wide)/2
	over, under := top+float32(item.top), top+float32(item.top+item.high)
	if asks {
		point := boxInset * factor * 0.8
		path.MoveTo(from+point, over)
		path.LineTo(to-point, over)
		path.LineTo(to, (over+under)/2)
		path.LineTo(to-point, under)
		path.LineTo(from+point, under)
		path.LineTo(from, (over+under)/2)
		path.Close()
		return
	}
	round := pieceRadius * factor
	path.MoveTo(from+round, over)
	path.ArcTo(to, over, to, under, round)
	path.ArcTo(to, under, from, under, round)
	path.ArcTo(from, under, from, over, round)
	path.ArcTo(from, over, to, over, round)
	path.Close()
}
