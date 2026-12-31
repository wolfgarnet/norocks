package question

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Path is a direction, or a side, of an idea that is explored by itself. The idea
// as a whole is where it begins, and has the number 0.
type Path struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	// From is where it leaves off: one place, or for a path that brings others
	// together one in each.
	From []Origin `json:"from"`
	// Of is the way on it began with, and Choice which of its choices; neither
	// for a path that brings others together.
	Of     []int  `json:"of,omitempty"`
	Choice string `json:"choice,omitempty"`
	// Begins is what is asked for first on it.
	Begins string `json:"begins"`
	// Rests says the user has left it for now. Nothing of it is lost.
	Rests bool      `json:"rests,omitempty"`
	When  time.Time `json:"when,omitzero"`
}

// Origin is a place on a path: after so many of the idea's turns.
type Origin struct {
	Path  int `json:"path"`
	Turns int `json:"turns"`
}

// Path finds one; nil for the idea as a whole, and for none.
func (answer *Answer) Path(id int) *Path {
	for _, each := range answer.Paths {
		if each.ID == id && id != 0 {
			return each
		}
	}
	return nil
}

// PathName is what a path is called.
func (answer *Answer) PathName(id int) string {
	if path := answer.Path(id); path != nil {
		return path.Name
	}
	return answer.Title
}

// PathIDs are all there are, the idea as a whole first.
func (answer *Answer) PathIDs() []int {
	made := []int{0}
	for _, each := range answer.Paths {
		made = append(made, each.ID)
	}
	return made
}

// Line are the turns that count on a path: what was said before it left off, and
// then its own.
func (answer *Answer) Line(id int) []int { return answer.lineUntil(id, len(answer.Turns)) }

func (answer *Answer) lineUntil(id int, until int) []int {
	var made []int
	if path := answer.Path(id); path != nil {
		for _, from := range path.From {
			if from.Path >= id {
				continue // a path is from an earlier one: a broken file isn't followed round
			}
			for _, index := range answer.lineUntil(from.Path, min(from.Turns, until)) {
				if !slices.Contains(made, index) {
					made = append(made, index)
				}
			}
		}
	}
	return append(made, answer.own(id, until)...)
}

func (answer *Answer) own(id int, until int) []int {
	var made []int
	for index := range min(until, len(answer.Turns)) {
		if answer.Turns[index].Path == id {
			made = append(made, index)
		}
	}
	return made
}

// LastOn is the last turn of a path's own; -1 for none yet.
func (answer *Answer) LastOn(id int) int {
	if own := answer.own(id, len(answer.Turns)); len(own) > 0 {
		return own[len(own)-1]
	}
	return -1
}

func (answer *Answer) addPath(path Path) *Path {
	for _, each := range answer.Paths {
		path.ID = max(path.ID, each.ID)
	}
	path.ID++
	for name, count := path.Name, 2; slices.ContainsFunc(answer.Paths, func(each *Path) bool { return each.Name == path.Name }); count++ {
		path.Name = name + " " + strconv.Itoa(count)
	}
	answer.Paths = append(answer.Paths, &path)
	return &path
}

// Part begins a path from the one the user is on, for a way on or one of its
// choices.
func (answer *Answer) Part(of []int, choice string, now time.Time) *Path {
	section := answer.Section(of...)
	if section == nil || section.Way == nil {
		return nil
	}
	name, begins := section.Title, "Explore this apart from the rest: "+section.Says()
	if choice != "" {
		name, begins = choice, fmt.Sprintf("Explore this direction apart from the others: %s (%s)", choice, section.Title)
	}
	return answer.addPath(Path{Name: name, Begins: begins, Of: slices.Clone(of), Choice: choice, From: []Origin{{answer.At, len(answer.Turns)}}, When: now})
}

// Parted finds the path a way on, or a choice of it, is explored on; nil for none.
func (answer *Answer) Parted(of []int, choice string) *Path {
	for _, each := range answer.Paths {
		if slices.Equal(each.Of, of) && each.Choice == choice {
			return each
		}
	}
	return nil
}

// Join begins a path that brings two together.
func (answer *Answer) Join(one int, other int, now time.Time) *Path {
	first, second := answer.PathName(one), answer.PathName(other)
	return answer.addPath(Path{
		Name:   first + " + " + second,
		Begins: fmt.Sprintf("Bring these two together: %q and %q", first, second),
		From:   []Origin{{one, len(answer.Turns)}, {other, len(answer.Turns)}}, When: now,
	})
}

// Rivals are the paths from the same fork as this one, itself among them; none when
// there is no other.
func (answer *Answer) Rivals(id int) []int {
	path := answer.Path(id)
	if path == nil || path.Choice == "" {
		return nil
	}
	var made []int
	for _, each := range answer.Paths {
		if each.Choice != "" && slices.Equal(each.Of, path.Of) {
			made = append(made, each.ID)
		}
	}
	if len(made) < 2 {
		return nil
	}
	return made
}

// Came is what came of a path by itself, without what it shares with others.
func (answer *Answer) Came(id int) SoFar {
	return sorted(answer.waysIn(answer.own(id, len(answer.Turns))))
}

// GistOn is what the agent last took a path to be; "" for nothing yet.
func (answer *Answer) GistOn(id int) string {
	for _, index := range slices.Backward(answer.own(id, len(answer.Turns))) {
		if gist := answer.Turns[index].Gist; gist != "" {
			return gist
		}
	}
	return ""
}

// Compared has paths side by side as a table, a column each.
func (answer *Answer) Compared(ids []int) string {
	cell := func(text string) string { return strings.ReplaceAll(flat(text), "|", "/") }
	row := func(name string, says func(id int) string) string {
		line := "| " + name + " |"
		for _, id := range ids {
			line += " " + says(id) + " |"
		}
		return line + "\n"
	}
	list := func(of func(so SoFar) []Placed) func(id int) string {
		return func(id int) string {
			var says []string
			for _, each := range of(answer.Came(id)) {
				says = append(says, "· "+cell(each.Section.Says()))
			}
			if len(says) == 0 {
				return "–"
			}
			return strings.Join(says, "<br>")
		}
	}
	return row(" ", func(id int) string { return "**" + cell(answer.PathName(id)) + "**" }) +
		"|" + strings.Repeat(" --- |", len(ids)+1) + "\n" +
		row("In short", func(id int) string {
			if gist := answer.GistOn(id); gist != "" {
				return cell(gist)
			}
			return "Not explored yet"
		}) +
		row("Agreed", list(func(so SoFar) []Placed { return so.Agreed })) +
		row("Maybe", list(func(so SoFar) []Placed { return so.Maybe })) +
		row("Open", list(func(so SoFar) []Placed { return so.Open })) +
		row("Ruled out", list(func(so SoFar) []Placed { return so.RuledOut }))
}
