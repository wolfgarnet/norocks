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
