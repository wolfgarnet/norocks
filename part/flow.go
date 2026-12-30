package part

import "slices"

// The most a flow chart has, to be followed at a glance.
const (
	chartMost = 12
	waysMost  = 3
)

// FigureNext is a way on in a flow chart.
type FigureNext struct {
	// To is the place of the row it leads to: 1 is the first.
	To int `json:"to"`
	// When says what has to be so, where there are several.
	When string `json:"when,omitempty"`
}

// chart says the rows are a flow chart that can be followed: all of it is
// reached from the first, and where the ways part, each says when it is taken, or
// none does, for all being taken.
func (figure *Figure) chart() bool {
	if len(figure.Rows) < 3 || len(figure.Rows) > chartMost {
		return false
	}
	for index, each := range figure.Rows {
		if len(each.Next) > waysMost {
			return false
		}
		for place, way := range each.Next {
			if way.To < 1 || way.To > len(figure.Rows) || way.To == index+1 || (way.When == "") != (each.Next[0].When == "") {
				return false
			}
			if slices.ContainsFunc(each.Next[:place], func(other FigureNext) bool {
				return other.To == way.To && way.When == "" || other.When == way.When && way.When != ""
			}) {
				return false
			}
		}
	}
	reached := map[int]bool{0: true}
	for waits := []int{0}; len(waits) > 0; waits = waits[1:] {
		for _, way := range figure.Rows[waits[0]].Next {
			if !reached[way.To-1] {
				reached[way.To-1] = true
				waits = append(waits, way.To-1)
			}
		}
	}
	return len(reached) == len(figure.Rows)
}

// Ways are a row's ways on in words: "Yes: go to Send it".
func (figure *Figure) Ways(row FigureRow) []string {
	var made []string
	for _, each := range row.Next {
		text := "go to " + figure.Rows[each.To-1].Name
		if each.When != "" {
			text = each.When + ": " + text
		}
		made = append(made, text)
	}
	return made
}
