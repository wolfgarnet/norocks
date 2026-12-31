package main

import (
	stdimage "image"
	"image/color"
	"math"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// glyph is an icon, drawn here so all of them have one hand.
type glyph int

const (
	markClaude glyph = iota
	markWaiting
	markWorking
	markReview
	markDone
	markWarning
	markWords
	markDocument
	markSpec
	markCode
	markSearch
	markChanged
	markLeftOut
	markSkill
	markRail
	markOpen
	markHalf
	markUnsaid
)

// The marks are drawn on a square of markGrid, in lines of markLine.
const (
	markGrid = 24.0
	markLine = 2.0
	markSize = 18
)

type spot struct{ across, down float64 }

// ring is part of a circle as a line, from one angle to another in quarters.
func ring(across float64, down float64, radius float64, from float64, to float64) []spot {
	const pieces = 32
	made := make([]spot, 0, pieces+1)
	for index := range pieces + 1 {
		angle := (from + (to-from)*float64(index)/pieces) * math.Pi / 2
		made = append(made, spot{across + radius*math.Cos(angle), down + radius*math.Sin(angle)})
	}
	return made
}

// sheet is a page with its corner cut, as documents and the spec are.
func sheet() []spot {
	return []spot{{6, 3}, {14, 3}, {19, 8}, {19, 21}, {6, 21}, {6, 3}}
}

// markLines are the lines each is drawn with; a line of one spot is a dot.
var markLines = map[glyph][][]spot{
	markClaude: {
		{{12, 3}, {12, 21}}, {{3, 12}, {21, 12}}, {{5.8, 5.8}, {18.2, 18.2}}, {{18.2, 5.8}, {5.8, 18.2}},
	},
	markWaiting:  {ring(12, 12, 9, 0, 4), {{12, 7}, {12, 12.5}}, {{12, 16.5}}},
	markWorking:  {{{5, 12}}, {{12, 12}}, {{19, 12}}},
	markReview:   {ring(12, 17.5, 12, 2.52, 3.48), ring(12, 6.5, 12, 0.52, 1.48), ring(12, 12, 2.5, 0, 4)},
	markDone:     {ring(12, 12, 9, 0, 4), {{8, 12.5}, {11, 15.5}, {16.5, 9}}},
	markOpen:     {ring(12, 12, 9, 0, 4)},
	markHalf:     {ring(12, 12, 9, 0, 4), ring(12, 12, 3, 0, 4), {{12, 12}}},
	markUnsaid:   {{{8, 12}, {16, 12}}},
	markWarning:  {{{12, 3.5}, {22, 20.5}, {2, 20.5}, {12, 3.5}}, {{12, 10}, {12, 14}}, {{12, 17.3}}},
	markWords:    {{{4, 5}, {20, 5}, {20, 16}, {12, 16}, {7, 20.5}, {7, 16}, {4, 16}, {4, 5}}},
	markDocument: {sheet(), {{14, 3}, {14, 8}, {19, 8}}},
	markSpec:     {sheet(), {{9.5, 11}, {15.5, 11}}, {{9.5, 15.5}, {15.5, 15.5}}},
	markCode:     {{{8, 6}, {2.5, 12}, {8, 18}}, {{16, 6}, {21.5, 12}, {16, 18}}},
	markSkill:    {{{12, 3}, {14.5, 9.5}, {21, 12}, {14.5, 14.5}, {12, 21}, {9.5, 14.5}, {3, 12}, {9.5, 9.5}, {12, 3}}},
	markRail:     {{{3, 9}, {21, 9}}, {{3, 15}, {21, 15}}, {{7, 4}, {7, 20}}, {{17, 4}, {17, 20}}},
	markSearch:   {ring(10.5, 10.5, 6.5, 0, 4), {{15.5, 15.5}, {21, 21}}},
	markLeftOut:  {ring(12, 12, 9, 0, 4), {{6, 6}, {18, 18}}},
	markChanged:  {{{4, 20}, {5, 15.5}, {16, 4.5}, {19.5, 8}, {8.5, 19}, {4, 20}}},
}

// away is how far a spot is from a line's nearest.
func away(from spot, line []spot) float64 {
	if len(line) == 1 {
		// A dot, a little larger than the lines are wide.
		return math.Hypot(from.across-line[0].across, from.down-line[0].down) - 0.6
	}
	nearest := math.Inf(1)
	for index := 1; index < len(line); index++ {
		start, end := line[index-1], line[index]
		across, down := end.across-start.across, end.down-start.down
		share := ((from.across-start.across)*across + (from.down-start.down)*down) / max(across*across+down*down, 1e-9)
		share = max(0, min(1, share))
		nearest = min(nearest, math.Hypot(from.across-start.across-share*across, from.down-start.down-share*down))
	}
	return nearest
}

// drawMark is a mark in a colour, size pixels each way, with smooth edges.
func drawMark(shown glyph, size int, colour color.Color) *stdimage.NRGBA {
	return drawLines(markLines[shown], size, colour)
}

func drawLines(lines [][]spot, size int, colour color.Color) *stdimage.NRGBA {
	made := stdimage.NewNRGBA(stdimage.Rect(0, 0, size, size))
	ink := color.NRGBAModel.Convert(colour).(color.NRGBA)
	step := markGrid / float64(size)
	for down := range size {
		for across := range size {
			at := spot{(float64(across) + 0.5) * step, (float64(down) + 0.5) * step}
			nearest := math.Inf(1)
			for _, line := range lines {
				nearest = min(nearest, away(at, line))
			}
			covered := max(0, min(1, (markLine/2-nearest)/step+0.5))
			made.SetNRGBA(across, down, color.NRGBA{R: ink.R, G: ink.G, B: ink.B, A: uint8(covered*float64(ink.A) + 0.5)})
		}
	}
	return made
}

// drawn is a mark as it was drawn, to be used again.
type drawn struct {
	mark   glyph
	size   int
	colour color.NRGBA
	// icon is a step's instead of a mark, and the others are of a disc.
	icon        string
	ground, rim color.NRGBA
	dashed      bool
}

// icon is a mark beside text, in the middle of its line.
func (app *app) icon(shown glyph, colour color.Color) *widget.Graphic {
	key := drawn{mark: shown, size: int(markSize * app.kit.Factor()), colour: color.NRGBAModel.Convert(colour).(color.NRGBA)}
	made := app.drawn[key]
	if made == nil {
		made = ebiten.NewImageFromImage(drawMark(shown, key.size, key.colour))
		app.drawn[key] = made
	}
	return graphic(made)
}
