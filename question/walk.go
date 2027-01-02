package question

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wolfgarnet/norocks/part"
)

// Walks is how the agent takes part when it tells one example of the idea from begin to
// end, to see whether it holds.
const Walks Mode = "walks"

// Walk is that example, as far as the idea says what happens.
type Walk struct {
	Title  string       `json:"title"`
	Figure *part.Figure `json:"figure,omitempty"`
	Steps  []Stride     `json:"steps"`
	// Stops is what it came to that the idea doesn't say; "" when it got to its end.
	Stops string `json:"stops,omitempty"`
}

// Stride is one thing that happens in it.
type Stride struct {
	Says string `json:"says"`
	// Rests is why it happens so, and By what says it: the title of something agreed on,
	// the words the user wrote, or the rule the agent made up.
	Rests Rests  `json:"rests"`
	By    string `json:"by,omitempty"`
}

// Rests is what a step rests on.
type Rests string

// What a step can rest on.
const (
	// OnAgreed is a way on, OnWritten something the user wrote, and Follows the steps
	// before. Assumed is what the idea doesn't say.
	OnAgreed  Rests = "agreed"
	OnWritten Rests = "written"
	Follows   Rests = "follows"
	Assumed   Rests = "assumed"
	// OnMaybe and OnGone are a way on that isn't agreed on, or not any more.
	OnMaybe Rests = "maybe"
	OnGone  Rests = "gone"
)

// strides is how many steps are kept of a walk.
const strides = 14

// Clean is a walk with only what can be shown; nil for none.
func (walk *Walk) Clean() *Walk {
	if walk == nil {
		return nil
	}
	made := &Walk{Title: flat(walk.Title), Figure: walk.Figure, Stops: flat(walk.Stops)}
	for _, each := range walk.Steps {
		each.Says, each.By = flat(each.Says), flat(each.By)
		if each.Says == "" || len(made.Steps) == strides {
			continue
		}
		if !slices.Contains([]Rests{OnAgreed, OnWritten, Follows}, each.Rests) || each.Rests != Follows && each.By == "" {
			each.Rests = Assumed
		}
		made.Steps = append(made.Steps, each)
	}
	if len(made.Steps) == 0 {
		return nil
	}
	return made
}

// RestsOn is what a step rests on as things are now: it follows what the user has made of
// the ways on since. What is said to be agreed on or written, and isn't, is assumed.
func (answer *Answer) RestsOn(step Stride) Rests {
	if step.Rests == Follows {
		return Follows
	}
	found := OnGone
	known := false
	for _, each := range answer.ways() {
		if section := each.Section; !sameTitle(section.Title, step.By) && !sameTitle(section.Says(), step.By) {
			continue
		}
		known = true
		switch each.Section.Way.Stand {
		case Agreed:
			return OnAgreed
		case Maybe:
			found = OnMaybe
		}
	}
	if known && (found == OnMaybe || step.Rests == OnAgreed) {
		return found
	}
	if step.Rests == OnWritten && step.By != "" {
		for _, index := range answer.Line(answer.At) {
			if strings.Contains(strings.ToLower(flat(answer.Turns[index].Asked)), strings.ToLower(step.By)) {
				return OnWritten
			}
		}
	}
	return Assumed
}

// Words is a walk as text.
func (walk *Walk) Words() string {
	if walk == nil {
		return ""
	}
	lines := []string{walk.Title, ""}
	for index, each := range walk.Steps {
		lines = append(lines, fmt.Sprintf("%d. %s", index+1, each.Says))
	}
	if walk.Stops != "" {
		lines = append(lines, "", "It stops here: "+walk.Stops)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// Walked is the last walk on the path the user is on; nil for none.
func (answer *Answer) Walked() *Walk {
	for _, index := range slices.Backward(answer.Line(answer.At)) {
		if walk := answer.Turns[index].Walk; walk != nil {
			return walk
		}
	}
	return nil
}
