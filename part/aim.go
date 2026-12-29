package part

import (
	"slices"
	"strings"
)

// Aim is what a plan leads to, in few words, for a picture of it.
type Aim struct {
	Goal string `json:"goal,omitempty"`
	// Today is how it is before.
	Today string `json:"today,omitempty"`
	// LeftOut is what isn't part of the work. The product manager agrees to it
	// with the plan.
	LeftOut []string `json:"not_part_of_this,omitempty"`
}

// IsZero says nothing is said of it.
func (aim Aim) IsZero() bool { return aim.Goal == "" && aim.Today == "" && len(aim.LeftOut) == 0 }

// Icons are the names of the pictures a step can have. The app draws them.
var Icons = []string{
	"picture", "person", "people", "move", "walk", "rest", "list", "settings", "save", "send", "receive", "check", "speed", "lock",
	"message", "screen", "tool", "document", "search", "add", "remove", "change", "link", "time", "money", "sound", "game", "map",
	"code", "data", "bell", "star", "world",
}

// IconNamed is a name of an icon there is; "" for any other.
func IconNamed(name string) string {
	if name = strings.ToLower(strings.TrimSpace(name)); slices.Contains(Icons, name) {
		return name
	}
	return ""
}

// AimAt says what the plan of a part leads to, in place of what was said.
func (board *Board) AimAt(id string, aim Aim) {
	if found := board.Find(id); found != nil {
		found.Aim = aim
	}
}

// Label is what a step is called in a plan drawn.
type Label struct{ Name, Icon string }

// NameSteps gives the steps of a plan their short names and icons. What they
// say, and how they are settled, stays.
func (board *Board) NameSteps(scope string, labels map[string]Label) {
	for _, each := range board.Steps(scope) {
		if label := labels[each.ID]; label.Name != "" {
			each.Name, each.Icon = label.Name, label.Icon
		}
	}
}

// AboutSteps are what was decided and what to know in a plan, by the step they
// are linked with, and those that are with none.
func (board *Board) AboutSteps(scope string) (map[string][]*Part, []*Part) {
	byStep := map[string][]*Part{}
	var whole []*Part
	for _, each := range board.In(scope).Parts {
		if each.Kind == Step || !each.Stands() {
			continue
		}
		found := map[string]bool{}
		for _, relation := range board.Relations(each.ID) {
			if step := relation.Other; step.Kind == Step && step.Scope == scope && step.Stands() && !found[step.ID] {
				found[step.ID] = true
				byStep[step.ID] = append(byStep[step.ID], each)
			}
		}
		if len(found) == 0 {
			whole = append(whole, each)
		}
	}
	return byStep, whole
}
