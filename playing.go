package main

import (
	"fmt"
	stdimage "image"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/wolfgarnet/norocks/picture"
)

const (
	// thumbSize is how large the frames under an animation are at most, before scaling,
	// and thumbGap what is between them.
	thumbSize = 56
	thumbGap  = 8
	// lapse is the longest that passes at once: after the window stood still an animation
	// goes on where it was.
	lapse = 250 * time.Millisecond
)

// player shows what is in a sheet: one of its moves, as it plays.
type player struct {
	app   *app
	sheet *picture.Sheet
	// cuts are the frames, parts of the image or for a GIF each its own.
	cuts []*ebiten.Image
	// only is a move by itself, whatever else the sheet has; nil for those of the sheet.
	only *picture.Move
	// move is the one on show, -1 for the whole image, and step where it is.
	move    int
	step    int
	playing bool
	slow    bool
	// into is how long the step has been shown, and last when that was added to.
	into time.Duration
	last time.Time
	// hidden are the layers left out.
	hidden map[int]bool
}

// now is the move on show; nil for the whole image.
func (player *player) now() *picture.Move {
	if player.only != nil {
		return player.only
	}
	if player.sheet == nil || player.move < 0 || player.move >= len(player.sheet.Moves) {
		return nil
	}
	return &player.sheet.Moves[player.move]
}

// plays says the move on show has more than one step.
func (player *player) plays() bool { return player.now() != nil && len(player.now().Steps) > 1 }

// pick shows a move from its beginning, or for -1 the whole image.
func (player *player) pick(move int) {
	player.move, player.step, player.into, player.last = move, 0, 0, time.Time{}
	player.playing = player.plays() && !player.app.still
}

// tick has the time pass since the last one.
func (player *player) tick(now time.Time) {
	if !player.last.IsZero() {
		player.advance(max(0, min(lapse, now.Sub(player.last)))) // a clock can be set back
	}
	player.last = now
}

func (player *player) advance(passed time.Duration) {
	if !player.playing || !player.plays() {
		return
	}
	if player.slow {
		passed /= 2
	}
	player.into += passed
	steps := player.now().Steps
	for player.into >= steps[player.step].For {
		player.into -= steps[player.step].For
		player.step = (player.step + 1) % len(steps)
	}
}

// goBy stops it, some steps on or back.
func (player *player) goBy(steps int) {
	if player.plays() {
		count := len(player.now().Steps)
		player.stopAt(((player.step+steps)%count + count) % count)
	}
}

func (player *player) stopAt(step int) { player.step, player.into, player.playing = step, 0, false }

// draw draws a step with the corner of its picture at a place.
func (player *player) draw(screen *ebiten.Image, step picture.Step, across float64, down float64, size float64) {
	for layer, each := range step.Frames {
		if player.hidden[layer] && len(player.sheet.Layers) > 0 {
			continue
		}
		options, offset := &ebiten.DrawImageOptions{}, player.sheet.Frames[each].Offset
		options.GeoM.Scale(size, size)
		options.GeoM.Translate(across+float64(offset.X)*size, down+float64(offset.Y)*size)
		if size < 1 {
			options.Filter = ebiten.FilterLinear
		}
		screen.DrawImage(player.cuts[each], options)
	}
}

// strip is where the frames under an animation are; empty where there are none to see.
func (player *player) strip(rect stdimage.Rectangle) stdimage.Rectangle {
	high := int((thumbSize + 2*thumbGap) * player.app.kit.Factor())
	if !player.plays() || rect.Dy() < 3*high {
		return stdimage.Rectangle{}
	}
	return stdimage.Rect(rect.Min.X, rect.Max.Y-high, rect.Max.X, rect.Max.Y)
}

// thumbs are the places of the steps there is room for, the first of which is first. The
// one on show is among them.
func (player *player) thumbs(strip stdimage.Rectangle) (first int, places []stdimage.Rectangle) {
	if strip.Empty() {
		return 0, nil
	}
	gap := int(thumbGap * player.app.kit.Factor())
	side, count := strip.Dy()-2*gap, len(player.now().Steps)
	room := max(1, (strip.Dx()-gap)/(side+gap))
	shown := min(count, room)
	// By whole rows, so that they don't run along under the mouse.
	first = min(player.step/shown*shown, count-shown)
	left := strip.Min.X + (strip.Dx()-shown*(side+gap)+gap)/2
	for index := range shown {
		corner := stdimage.Pt(left+index*(side+gap), strip.Min.Y+gap)
		places = append(places, stdimage.Rectangle{Min: corner, Max: corner.Add(stdimage.Pt(side, side))})
	}
	return first, places
}

func (player *player) drawStrip(screen *ebiten.Image, strip stdimage.Rectangle) {
	first, places := player.thumbs(strip)
	if len(places) == 0 {
		return
	}
	theme, width := player.app.palette, float32(max(1, 2*player.app.kit.Factor()))
	whole := player.sheet.Whole(*player.now())
	for index, each := range places {
		size := min(float64(each.Dx())/float64(whole.X), float64(each.Dy())/float64(whole.Y))
		if size > 1 {
			size = float64(int(size))
		}
		on := screen.SubImage(each.Intersect(screen.Bounds())).(*ebiten.Image)
		on.Fill(theme.Raised)
		player.draw(on, player.now().Steps[first+index], float64(each.Min.X)+(float64(each.Dx())-float64(whole.X)*size)/2, float64(each.Min.Y)+(float64(each.Dy())-float64(whole.Y)*size)/2, size)
		if first+index == player.step {
			vector.StrokeRect(screen, float32(each.Min.X), float32(each.Min.Y), float32(each.Dx()), float32(each.Dy()), width, theme.Accent, false)
		}
	}
}

// pressStrip goes to the step that is pressed, and says whether one was.
func (player *player) pressStrip(strip stdimage.Rectangle, point stdimage.Point) bool {
	first, places := player.thumbs(strip)
	index := slices.IndexFunc(places, func(each stdimage.Rectangle) bool { return point.In(each) })
	if index >= 0 {
		player.stopAt(first + index)
	}
	return index >= 0
}

// says is where in the move it is.
func (player *player) says() string {
	if !player.plays() {
		return ""
	}
	steps := player.now().Steps
	return fmt.Sprintf("Frame %d of %d, %d ms", player.step+1, len(steps), steps[player.step].For.Milliseconds())
}

// holds is what the sheet has, in words.
func (player *player) holds() string {
	sheet := player.sheet
	if sheet == nil {
		return ""
	}
	if !sheet.Plays() {
		return counted(len(sheet.Frames), "frame")
	}
	says := counted(len(sheet.Frames), "frame") + ", " + counted(len(sheet.Moves), "animation")
	if len(sheet.Layers) > 0 {
		says += " in " + counted(len(sheet.Layers), "layer")
	}
	return says
}
