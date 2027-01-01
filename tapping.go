package main

import (
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// tapTicks is how long Shift is held at most in a tap, and how long there is between two, in
// ticks: as in pixframe's command line.
const tapTicks = 18

// shiftTaps tells two quick taps of Shift from Shift held for a capital or a selection.
type shiftTaps struct {
	// taps is how many were made, since how many ticks Shift is as it is, and clean says
	// nothing else was pressed while it was down.
	taps  int
	since int
	down  bool
	clean bool
}

// update takes whether Shift is down in a tick, and whether anything else spoils a tap. It
// says true as the second one ends.
func (made *shiftTaps) update(down bool, spoiled bool) bool {
	was, since := made.down, made.since
	made.since++
	if down != was {
		made.down, made.since = down, 1
	}
	if spoiled {
		made.taps, made.clean = 0, false
		return false
	}
	switch {
	case down && !was:
		made.clean = true
		if since > tapTicks {
			made.taps = 0 // too long after the one before
		}
	case !down && was:
		if !made.clean || since > tapTicks {
			made.taps = 0
			return false
		}
		if made.taps++; made.taps == 2 {
			made.taps = 0
			return true
		}
	}
	return false
}

// watchShift opens the search by Shift twice. It is asked only while nothing is open over the
// window, and while one writes Shift is for capitals.
func (box *searchBox) watchShift(typing bool) {
	if box.taps.update(ebiten.IsKeyPressed(ebiten.KeyShift), typing || otherHeld()) {
		box.open()
	}
}

// otherHeld says a key other than Shift, or a mouse button, is held.
func otherHeld() bool {
	shifts := []ebiten.Key{ebiten.KeyShift, ebiten.KeyShiftLeft, ebiten.KeyShiftRight}
	return slices.ContainsFunc(inpututil.AppendPressedKeys(nil), func(key ebiten.Key) bool { return !slices.Contains(shifts, key) }) ||
		slices.ContainsFunc([]ebiten.MouseButton{ebiten.MouseButtonLeft, ebiten.MouseButtonRight, ebiten.MouseButtonMiddle}, ebiten.IsMouseButtonPressed)
}
