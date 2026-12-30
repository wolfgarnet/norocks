package main

import (
	stdimage "image"
	"image/color"
	"math"
	"slices"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/productmanager/part"
)

// oval is part of an ellipse as a line, as ring is of a circle.
func oval(across float64, down float64, wide float64, high float64, from float64, to float64) []spot {
	made := ring(0, 0, 1, from, to)
	for index, each := range made {
		made[index] = spot{across + wide*each.across, down + high*each.down}
	}
	return made
}

// joined is lines as one.
func joined(lines ...[]spot) []spot { return slices.Concat(lines...) }

// starred is a star of five points.
func starred() []spot {
	var made []spot
	for index := range 11 {
		away := 9.5
		if index%2 == 1 {
			away = 4.2
		}
		angle := (float64(index)/5 - 0.5) * math.Pi
		made = append(made, spot{12 + away*math.Cos(angle), 12.5 + away*math.Sin(angle)})
	}
	return made
}

// iconLines are the icons a step can have, by the names the agent picks from.
var iconLines = map[string][][]spot{
	"picture":  {{{3, 4.5}, {21, 4.5}, {21, 19.5}, {3, 19.5}, {3, 4.5}}, {{3, 17}, {9, 11}, {14, 16}, {16.5, 13.5}, {21, 17.5}}, {{16, 8.5}}},
	"person":   {ring(12, 7.5, 3.8, 0, 4), joined([]spot{{5, 21}}, ring(12, 21, 7, 2, 4))},
	"people":   {ring(8, 8.5, 3.2, 0, 4), ring(8, 20.5, 6, 2, 4), ring(15.7, 7.5, 2.8, 2.6, 5.2), ring(15.7, 19.5, 6, 3, 4)},
	"move":     {{{3, 12}, {20.5, 12}}, {{14, 5.5}, {20.5, 12}, {14, 18.5}}},
	"walk":     {ring(13.5, 4.3, 2, 0, 4), {{13, 9}, {12, 14.5}, {15.5, 17.5}, {16, 21.5}}, {{12, 14.5}, {7.5, 21}}, {{8, 13}, {9, 10}, {13, 9}, {14.5, 12}, {18, 13}}},
	"rest":     {ring(6, 13, 2.2, 0, 4), {{10.5, 15.5}, {20, 15.5}}, {{2.5, 19.5}, {21.5, 19.5}}, {{14.5, 4.5}, {19.5, 4.5}, {14.5, 10}, {19.5, 10}}},
	"list":     {{{9, 6}, {20.5, 6}}, {{9, 12}, {20.5, 12}}, {{9, 18}, {20.5, 18}}, {{4, 6}}, {{4, 12}}, {{4, 18}}},
	"settings": {{{3, 7}, {6, 7}}, ring(8.7, 7, 2.7, 0, 4), {{11.4, 7}, {21, 7}}, {{3, 17}, {12.6, 17}}, ring(15.3, 17, 2.7, 0, 4), {{18, 17}, {21, 17}}},
	"save":     {{{12, 3}, {12, 14.5}}, {{7, 10}, {12, 14.8}, {17, 10}}, {{4, 15.5}, {4, 20.5}, {20, 20.5}, {20, 15.5}}},
	"send":     {{{3, 11}, {21, 3}, {14, 21}, {10.8, 13.2}, {3, 11}}, {{10.8, 13.2}, {21, 3}}},
	"receive":  {{{3, 13}, {6, 5}, {18, 5}, {21, 13}, {21, 19.5}, {3, 19.5}, {3, 13}}, {{3, 13}, {8, 13}, {9.5, 16}, {14.5, 16}, {16, 13}, {21, 13}}},
	"check":    {{{4, 12.5}, {9.5, 18}, {20, 6}}},
	"speed":    {ring(12, 17, 9.5, 2, 4), {{12, 17}, {16.5, 10.5}}, {{12, 17}}},
	"lock":     {{{5, 11}, {19, 11}, {19, 20.5}, {5, 20.5}, {5, 11}}, joined([]spot{{8, 11}}, ring(12, 7.5, 4, 2, 4), []spot{{16, 11}}), {{12, 15.7}}},
	"message":  markLines[markWords],
	"screen":   {{{3, 4}, {21, 4}, {21, 16}, {3, 16}, {3, 4}}, {{12, 16}, {12, 20.5}}, {{7.5, 20.5}, {16.5, 20.5}}},
	"tool":     {{{4, 20}, {13.5, 10.5}}, {{9.5, 6.5}, {17.5, 14.5}, {20.5, 11.5}, {15.5, 6.5}, {12.5, 3.5}, {9.5, 6.5}}},
	"document": markLines[markDocument],
	"search":   markLines[markSearch],
	"add":      {{{12, 4}, {12, 20}}, {{4, 12}, {20, 12}}},
	"remove":   {{{4, 6.5}, {20, 6.5}}, {{9, 6.5}, {9, 3.5}, {15, 3.5}, {15, 6.5}}, {{6, 6.5}, {7, 20.5}, {17, 20.5}, {18, 6.5}}, {{12, 10.5}, {12, 16.5}}},
	"change":   markLines[markChanged],
	"link":     {ring(8, 12, 5, 0, 4), ring(16, 12, 5, 0, 4)},
	"time":     {ring(12, 12, 9, 0, 4), {{12, 6.5}, {12, 12}, {16, 14.5}}},
	"money":    {{{3, 5.5}, {21, 5.5}, {21, 18.5}, {3, 18.5}, {3, 5.5}}, {{3, 10}, {21, 10}}, {{6.5, 14.5}, {10.5, 14.5}}},
	"sound":    {{{3, 9}, {7, 9}, {12, 4.5}, {12, 19.5}, {7, 15}, {3, 15}, {3, 9}}, ring(12, 12, 4.5, -0.5, 0.5), ring(12, 12, 9, -0.5, 0.5)},
	"game":     {{{4, 4}, {20, 4}, {20, 20}, {4, 20}, {4, 4}}, {{8.3, 8.3}}, {{12, 12}}, {{15.7, 15.7}}, {{15.7, 8.3}}, {{8.3, 15.7}}},
	"map":      {joined([]spot{{12, 21.5}}, ring(12, 9.5, 6.8, 1.65, 4.35), []spot{{12, 21.5}}), ring(12, 9.5, 2.3, 0, 4)},
	"code":     markLines[markCode],
	"data":     {oval(12, 6, 8, 3, 0, 4), joined([]spot{{4, 6}}, oval(12, 18, 8, 3, 2, 0), []spot{{20, 6}}), oval(12, 12, 8, 3, 0, 2)},
	"bell":     {joined([]spot{{6, 17}}, ring(12, 9.5, 6, 2, 4), []spot{{18, 17}}), {{3.5, 17}, {20.5, 17}}, {{12, 20.7}}},
	"star":     {starred()},
	"world":    {ring(12, 12, 9, 0, 4), {{3, 12}, {21, 12}}, oval(12, 12, 4, 9, 0, 4)},
	// The two ends of a plan drawn. The agent isn't told of them.
	iconGoal:  {{{6, 21.5}, {6, 3}}, {{6, 4}, {19, 4}, {15.5, 8.7}, {19, 13.5}, {6, 13.5}}},
	iconToday: {ring(12, 12, 3.5, 0, 4)},
	// The arrows between what happens in order.
	iconAcross: {{{4, 12}, {19.5, 12}}, {{14, 6.5}, {19.5, 12}, {14, 17.5}}},
	iconDown:   {{{12, 4}, {12, 19.5}}, {{6.5, 14}, {12, 19.5}, {17.5, 14}}},
}

const (
	iconGoal   = "goal"
	iconToday  = "today"
	iconAcross = "across"
	iconDown   = "down"
)

// disc is an icon on a round ground with an edge.
type disc struct {
	icon             string
	size             int
	ink, ground, rim color.Color
	// dashed is the rim of what isn't a step.
	dashed bool
}

// drawDisc draws it, with smooth edges.
func drawDisc(shown disc) *stdimage.NRGBA {
	made := stdimage.NewNRGBA(stdimage.Rect(0, 0, shown.size, shown.size))
	middle := float64(shown.size) / 2
	rim := max(1.2, middle/11) // a small one keeps an edge that is seen
	inside := shown.size * 14 / 25
	var drawing *stdimage.NRGBA
	if shown.icon != "" {
		drawing = drawLines(iconLines[shown.icon], inside, shown.ink)
	}
	from := (shown.size - inside) / 2
	for down := range shown.size {
		for across := range shown.size {
			aside, below := float64(across)+0.5-middle, float64(down)+0.5-middle
			away := math.Hypot(aside, below)
			outer, inner := max(0, min(1, middle-away)), max(0, min(1, middle-rim-away))
			edge := shown.rim
			if shown.dashed && int(math.Floor((math.Atan2(below, aside)+math.Pi)/math.Pi*12))%2 == 1 {
				edge = shown.ground
			}
			ink := mix(shown.ground, edge, inner)
			if drawing != nil {
				if over := drawing.NRGBAAt(across-from, down-from); over.A > 0 {
					ink = mix(shown.ink, ink, float64(over.A)/255)
				}
			}
			ink.A = uint8(outer*255 + 0.5)
			made.SetNRGBA(across, down, ink)
		}
	}
	return made
}

// graphic shows an image as it is, no larger or smaller.
func graphic(shown *ebiten.Image) *widget.Graphic {
	size := shown.Bounds().Size()
	return widget.NewGraphic(widget.GraphicOpts.Image(shown), widget.GraphicOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(size.X, size.Y),
		widget.WidgetOpts.LayoutData(widget.GridLayoutData{MaxWidth: size.X, MaxHeight: size.Y, VerticalPosition: widget.GridLayoutPositionCenter}),
	))
}

// disc is one drawn, or the one drawn before.
func (app *app) disc(shown disc) *widget.Graphic {
	key := drawn{
		icon: shown.icon, size: shown.size, dashed: shown.dashed, colour: color.NRGBAModel.Convert(shown.ink).(color.NRGBA),
		ground: color.NRGBAModel.Convert(shown.ground).(color.NRGBA), rim: color.NRGBAModel.Convert(shown.rim).(color.NRGBA),
	}
	if app.drawn[key] == nil {
		app.drawn[key] = ebiten.NewImageFromImage(drawDisc(shown))
	}
	return graphic(app.drawn[key])
}

// picture is an icon by itself, size points each way.
func (app *app) picture(icon string, size float64, ink color.Color) *widget.Graphic {
	key := drawn{icon: icon, size: int(size * app.kit.Factor()), colour: color.NRGBAModel.Convert(ink).(color.NRGBA)}
	if app.drawn[key] == nil {
		app.drawn[key] = ebiten.NewImageFromImage(drawLines(iconLines[icon], key.size, key.colour))
	}
	return graphic(app.drawn[key])
}

// iconOf is a step's icon; "" for none.
func iconOf(step *part.Part) string { return part.IconNamed(step.Icon) }
