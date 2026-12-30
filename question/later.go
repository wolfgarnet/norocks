package question

import (
	"strings"
	"time"
)

// Aside is something that came up in a session and isn't what it is about, kept
// so the topic can go on.
type Aside struct {
	Text string    `json:"text"`
	When time.Time `json:"when,omitzero"`
	// Became is the answer it was made a session as, and Dropped says the user
	// doesn't want it. Kept, so it isn't put aside again.
	Became  string `json:"became,omitempty"`
	Dropped bool   `json:"dropped,omitempty"`
}

// PutAside keeps something for later, unless it is or was; false for that.
func (answer *Answer) PutAside(text string, now time.Time) bool {
	text = strings.TrimSpace(text)
	if text == "" {
		return false
	}
	for _, each := range answer.Asides {
		if key(strings.TrimRight(each.Text, ".")) == key(strings.TrimRight(text, ".")) {
			return false
		}
	}
	answer.Asides = append(answer.Asides, &Aside{Text: text, When: now})
	return true
}

// ForLater are those still waiting.
func (answer *Answer) ForLater() []*Aside {
	var waiting []*Aside
	for _, each := range answer.Asides {
		if each != nil && each.Became == "" && !each.Dropped {
			waiting = append(waiting, each)
		}
	}
	return waiting
}
