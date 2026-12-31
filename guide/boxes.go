package guide

import (
	"slices"
	"strings"
)

// Boxes are the lines of a text with a box to tick, as many specs have for their phases.
type Boxes struct {
	Done int
	Open int
	// Next is the first line that is open, "" for none.
	Next string
}

// BoxesIn counts them. Those in a block of code are only shown as an example.
func BoxesIn(text string) Boxes {
	var made Boxes
	fenced := false
	for line := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
		}
		box := ticked.FindStringSubmatch(line)
		switch {
		case fenced || box == nil:
		case box[1] != " ":
			made.Done++
		default:
			if made.Open++; made.Open == 1 {
				made.Next = strings.TrimSpace(line)
			}
		}
	}
	return made
}

// place is where in the spec it is said how far a card is, or else where its words begin.
func (guide *Guide) place(card *Card) int {
	if card.Says != "" {
		if at := slices.Index(trimmed(guide.Text), strings.TrimSpace(card.Says)); at >= 0 {
			return at + 1
		}
	}
	if card.Gone() {
		return 0
	}
	return card.Passages[0].From
}

// Next is what there is to go on with: what the spec names as next, or what is under way,
// or the first in the spec that isn't begun. Nil when nothing is said to be left.
func (guide *Guide) Next() *Card {
	left := func(card *Card) bool {
		return !card.Gone() && (card.Status == UnderWay || card.Status == NotBegun)
	}
	if at := guide.NextAt; at >= 1 && at <= len(guide.Cards) && left(guide.Cards[at-1]) {
		return guide.Cards[at-1]
	}
	var next *Card
	for _, each := range guide.Cards {
		switch {
		case !left(each):
		case next == nil, each.Status == UnderWay && next.Status != UnderWay,
			each.Status == next.Status && guide.place(each) < guide.place(next):
			next = each
		}
	}
	return next
}

// Last is what the spec calls done furthest down in it; nil for nothing.
func (guide *Guide) Last() *Card {
	var last *Card
	for _, each := range guide.Cards {
		if each.Status == Done && !each.Gone() && (last == nil || guide.place(each) > guide.place(last)) {
			last = each
		}
	}
	return last
}

// Box is the line of the spec with the box of a card; "" for none, or for more than one
// that it could be.
func (card *Card) Box() string {
	if ticked.MatchString(card.Says) {
		return card.Says
	}
	var open []string
	for line := range strings.SplitSeq(card.Words(), "\n") {
		if box := ticked.FindStringSubmatch(line); box != nil && box[1] == " " {
			open = append(open, strings.TrimSpace(line))
		}
	}
	if len(open) == 1 {
		return open[0]
	}
	return ""
}

// OpenBox finds a line with a box in a text that may have changed since, and gives it as it
// is now with its number, from 1. False when it is ticked, is gone, or could be several.
func OpenBox(text string, line string) (string, int, bool) {
	said := ticked.FindStringSubmatch(line)
	if said == nil {
		return "", 0, false
	}
	found, at, fenced := "", 0, false
	for index, each := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(each), "```") {
			fenced = !fenced
		}
		box := ticked.FindStringSubmatch(each)
		if fenced || box == nil || lineName(box[2]) != lineName(said[2]) {
			continue
		}
		if at != 0 || box[1] != " " {
			return "", 0, false
		}
		found, at = each, index+1
	}
	return found, at, at != 0
}
