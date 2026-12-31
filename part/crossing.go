package part

import (
	"slices"
	"strings"
)

// Crossing is a guard rail that something crosses. The rail may be changed or
// removed later, so what it said is kept.
type Crossing struct {
	Rail string `json:"rail"`
	Says string `json:"says,omitempty"`
	Why  string `json:"why,omitempty"`
	// Files are those of the rail's that were changed.
	Files []string `json:"files,omitempty"`
	// Now is what the rail was changed to say because of it; "" when it wasn't.
	Now string `json:"now,omitempty"`
}

// Crossed is how it was settled, in a sentence; for one not settled yet, what it
// is about.
func (part *Part) Crossed() string {
	if part.Rail == nil {
		return ""
	}
	named := "The guard rail “" + strings.TrimRight(oneLine(part.Rail.Says), ".") + "”"
	switch {
	case part.State == Dropped:
		if part.Outcome != "" {
			return named + " stays. " + part.Outcome
		}
		return named + " stays"
	case part.State != Accepted:
		return named + " is crossed"
	case part.Rail.Now == "":
		return named + " may be crossed, this once"
	case SameWords(part.Rail.Now, part.Rail.Says):
		return named + " was changed"
	}
	return named + " was changed to “" + strings.TrimRight(oneLine(part.Rail.Now), ".") + "”"
}

// KeepRail has a guard rail stay as it is: what crosses it isn't to be. The words
// say what is to be done instead, "" for nothing in particular.
func (board *Board) KeepRail(id string, instead string) error {
	return board.settle(id, Drop, Dropped, strings.TrimSpace(instead))
}

// RailChanged settles a crossing by the guard rail having been changed.
func (board *Board) RailChanged(id string, now string) error {
	if _, err := board.allowed(id, ChangeRail); err != nil {
		return err
	}
	if err := board.Accept(id); err != nil {
		return err
	}
	found := board.Find(id)
	asked := *found.Rail
	asked.Now, found.Rail = now, &asked
	return nil
}

// Crossings are the parts of a scope that are about a guard rail.
func (board *Board) Crossings(scope string, rail string) []*Part {
	return slices.DeleteFunc(slices.Clone(board.In(scope).Parts), func(each *Part) bool { return each.Rail == nil || each.Rail.Rail != rail })
}

// Untold says how a part was settled is still to be said to the agent.
func (board *Board) Untold(id string) bool { return board.unsent[id] || board.sending[id] }
