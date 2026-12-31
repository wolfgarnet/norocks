package main

import (
	stdimage "image"
	"image/color"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/wolfgarnet/norocks/question"
)

// The sizes in the map of an idea, before scaling.
const (
	mapMost  = 230 // a box, and the least it can be
	mapLeast = 130
	mapApart = 44 // between the columns, for the ways
	mapDrop  = 16
	mapStep  = 20 // how far in each is where they are a list
)

// mapBox is a path on the map.
type mapBox struct {
	id     int
	from   []int // places of the boxes it is from
	column int
	name   *prose
	note   *prose
	rect   stdimage.Rectangle // from the corner of the map
	rests  bool
	here   bool
}

// ideaMap has the paths of an idea from left to right, each after those it is
// from. With too little room they are a list.
type ideaMap struct {
	*widget.Container
	layout *mapLayout
}

// mapLayout finds where all of it goes.
type mapLayout struct {
	app    *app
	slot   *slot
	width  int
	boxes  []*mapBox
	listed bool
	lines  [][]spot
}

func (app *app) ideaMap(answer *question.Answer, within *slot, picked func(id int)) *ideaMap {
	theme := app.palette
	layout := &mapLayout{app: app, slot: within, width: within.width}
	made := &ideaMap{layout: layout}
	made.Container = widget.NewContainer(widget.ContainerOpts.Layout(layout),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})))
	places := map[int]int{}
	for index, id := range answer.PathIDs() {
		places[id] = index
		box := &mapBox{id: id, here: id == answer.At}
		if path := answer.Path(id); path != nil {
			box.rests = path.Rests
			for _, each := range path.From {
				if place, known := places[each.Path]; known && place != index {
					box.from = append(box.from, place)
					box.column = max(box.column, layout.boxes[place].column+1)
				}
			}
		}
		ink := theme.Strong
		if box.rests {
			ink = theme.Dim
		}
		says := []string{inWordsShort(answer, id)}
		if gist := answer.GistOn(id); gist != "" {
			says = append(says, brief(gist, 90))
		}
		box.name = app.bare(brief(answer.PathName(id), 60), ink, true)
		box.note = app.bare(strings.TrimSpace(strings.Join(says, "\n")), theme.Dim, false)
		made.AddChild(box.name, box.note)
		layout.boxes = append(layout.boxes, box)
	}
	made.GetWidget().MouseButtonPressedEvent.AddHandler(func(given any) {
		pressed, ok := given.(*widget.WidgetMouseButtonPressedEventArgs)
		if !ok || pressed.Button != ebiten.MouseButtonLeft {
			return
		}
		if box := made.at(stdimage.Pt(ebiten.CursorPosition())); box != nil {
			picked(box.id)
		}
	})
	return made
}

// at is the box at a point of the window; nil for none.
func (shown *ideaMap) at(point stdimage.Point) *mapBox {
	point = point.Sub(shown.GetWidget().Rect.Min)
	for _, each := range shown.layout.boxes {
		if point.In(each.rect) {
			return each
		}
	}
	return nil
}

func (shown *mapLayout) points(size float64) int { return int(size * shown.app.kit.Factor()) }

// arrange finds where each box is in a width, and gives how high all is.
func (shown *mapLayout) arrange(width int) int {
	columns := 0
	for _, each := range shown.boxes {
		columns = max(columns, each.column+1)
	}
	apart, drop, inset := shown.points(mapApart), shown.points(mapDrop), shown.points(boxInset)
	wide := min((width-(columns-1)*apart)/columns, shown.points(mapMost))
	shown.listed, shown.lines = wide < shown.points(mapLeast), nil
	size := func(each *mapBox, wide int) int {
		return each.name.high(wide-2*inset) + each.note.high(wide-2*inset) + 2*shown.points(8)
	}
	if shown.listed {
		down := 0
		for _, each := range shown.boxes {
			in := min(each.column*shown.points(mapStep), width/3)
			high := size(each, width-in)
			each.rect = stdimage.Rect(in, down, width, down+high)
			down += high + drop
		}
		return down - drop
	}
	// Room over and under, for a way that passes by.
	pad := drop / 2
	tall, most := make([]int, columns), 0
	for _, each := range shown.boxes {
		high := size(each, wide)
		across := each.column * (wide + apart)
		if tall[each.column] > 0 {
			tall[each.column] += drop
		}
		each.rect = stdimage.Rect(across, tall[each.column], across+wide, tall[each.column]+high)
		tall[each.column] += high
		most = max(most, tall[each.column])
	}
	for _, each := range shown.boxes {
		// Each column is in the middle of the highest.
		each.rect = each.rect.Add(stdimage.Pt(0, pad+(most-tall[each.column])/2))
	}
	for _, each := range shown.boxes {
		for _, place := range each.from {
			shown.lead(shown.boxes[place], each)
		}
	}
	return most + 2*pad
}

// lead is the way from a box to one it leads to. Past columns between, it runs
// under them all, where no box is in its way.
func (shown *mapLayout) lead(from *mapBox, to *mapBox) {
	middle := func(box *mapBox) float64 { return float64(box.rect.Min.Y+box.rect.Max.Y) / 2 }
	half := float64(shown.points(mapApart)) / 2
	begins, ends := float64(from.rect.Max.X), float64(to.rect.Min.X)
	line := []spot{{begins, middle(from)}, {ends - half, middle(from)}, {ends - half, middle(to)}, {ends, middle(to)}}
	if to.column > from.column+1 {
		clear := shown.between(from, to, middle(from))
		line = []spot{{begins, middle(from)}, {begins + half, middle(from)}, {begins + half, clear}, {ends - half, clear}, {ends - half, middle(to)}, {ends, middle(to)}}
	}
	shown.lines = append(shown.lines, line)
}

// between is the height nearest to a wanted one where a way passes the columns
// between two boxes without crossing a box.
func (shown *mapLayout) between(from *mapBox, to *mapBox, wanted float64) float64 {
	gap := float64(shown.points(mapDrop)) / 2
	tries := []float64{wanted}
	var passed []*mapBox
	for _, each := range shown.boxes {
		if each.column > from.column && each.column < to.column {
			passed = append(passed, each)
			tries = append(tries, float64(each.rect.Min.Y)-gap, float64(each.rect.Max.Y)+gap)
		}
	}
	best, found := wanted, false
	for _, height := range tries {
		free := !slices.ContainsFunc(passed, func(each *mapBox) bool {
			return height > float64(each.rect.Min.Y)-1 && height < float64(each.rect.Max.Y)+1
		})
		if free && (!found || max(height-wanted, wanted-height) < max(best-wanted, wanted-best)) {
			best, found = height, true
		}
	}
	return best
}

func (shown *mapLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	return 1, shown.arrange(max(1, shown.width))
}

func (shown *mapLayout) Layout(_ []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != shown.width {
		shown.width, shown.slot.width = rect.Dx(), rect.Dx()
		shown.app.relayout()
	}
	shown.arrange(max(1, rect.Dx()))
	inset, over := shown.points(boxInset), shown.points(8)
	for _, each := range shown.boxes {
		wide := each.rect.Dx() - 2*inset
		at := rect.Min.Add(each.rect.Min).Add(stdimage.Pt(inset, over))
		high := each.name.high(wide)
		each.name.SetLocation(stdimage.Rect(0, 0, wide, high).Add(at))
		each.note.SetLocation(stdimage.Rect(0, 0, wide, each.note.high(wide)).Add(at).Add(stdimage.Pt(0, high)))
	}
}

// Render draws the ways and the boxes under the words.
func (shown *ideaMap) Render(screen *ebiten.Image) {
	shown.draw(screen)
	shown.Container.Render(screen)
}

func (shown *ideaMap) draw(screen *ebiten.Image) {
	rect := shown.GetWidget().Rect
	if rect.Intersect(screen.Bounds()).Empty() {
		return
	}
	theme, factor := shown.layout.app.palette, float32(shown.layout.app.kit.Factor())
	left, top := float32(rect.Min.X), float32(rect.Min.Y)
	paint := func(ink color.Color) *vector.DrawPathOptions {
		made := &vector.DrawPathOptions{AntiAlias: true}
		made.ColorScale.ScaleWithColor(ink)
		return made
	}
	stroke := &vector.StrokeOptions{Width: 1.5 * factor, LineJoin: vector.LineJoinRound}
	var ways vector.Path
	for _, line := range shown.layout.lines {
		bent(&ways, line, left, top, 2*bendMost*factor)
	}
	vector.StrokePath(screen, &ways, stroke, paint(theme.Dim))
	for _, each := range shown.layout.boxes {
		edge, fill := color.Color(theme.Iteration), color.Color(theme.Raised)
		switch {
		case each.here:
			edge = theme.Accent
			fill = mix(edge, theme.Raised, 0.14)
		case each.rests:
			edge = theme.Border
		}
		var box vector.Path
		corners(&box, &chartItem{middle: float64(each.rect.Min.X+each.rect.Max.X) / 2, wide: each.rect.Dx(), top: each.rect.Min.Y, high: each.rect.Dy()}, false, left, top, factor)
		vector.FillPath(screen, &box, nil, paint(fill))
		vector.StrokePath(screen, &box, stroke, paint(edge))
	}
}

// showMap shows all the paths of an idea, to go to one.
func (app *app) showMap(answer *question.Answer) {
	var lines []string
	for _, id := range answer.PathIDs() {
		lines = append(lines, "- "+answer.PathName(id)+": "+inWordsShort(answer, id))
	}
	app.reader.open(read{title: "The map", lead: "Press a path to go there", text: strings.Join(lines, "\n"), fill: func(onto *widget.Container, inside *slot) {
		onto.AddChild(app.ideaMap(answer, inside, func(id int) {
			app.reader.leave()
			app.goPath(answer, id)
		}))
	}})
}
