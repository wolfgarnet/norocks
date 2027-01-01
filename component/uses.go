package component

import (
	"slices"

	"github.com/wolfgarnet/norocks/part"
)

// Use is one component making use of another beside it, both by their names.
type Use struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Says is what for, and Code the place that shows it.
	Says string    `json:"says"`
	Code part.Spot `json:"code"`
}

// Joins are how components beside each other are joined.
type Joins struct {
	Uses []Use `json:"uses,omitempty"`
	// Unshown is how many were named whose code wasn't found.
	Unshown int `json:"unshown,omitempty"`
}

// Of are the uses a component makes of others, and those others make of it.
func (joins *Joins) Of(name string) (uses []Use, used []Use) {
	if joins == nil {
		return nil, nil
	}
	for _, each := range joins.Uses {
		switch name {
		case each.From:
			uses = append(uses, each)
		case each.To:
			used = append(used, each)
		}
	}
	return uses, used
}

// Figure is them as a flow chart, and the names in its rows. alone are those that are
// joined with none, which aren't in it. Nil when nothing is joined.
func (joins *Joins) Figure(among []*Component) (made *part.Figure, alone []string) {
	if joins == nil || len(joins.Uses) == 0 {
		return nil, nil
	}
	made = &part.Figure{Shape: part.Chart}
	places := map[string]int{}
	for _, each := range among {
		if uses, used := joins.Of(each.Name); len(uses)+len(used) == 0 {
			alone = append(alone, each.Name)
			continue
		}
		made.Rows = append(made.Rows, part.FigureRow{Name: each.Name})
		places[each.Name] = len(made.Rows)
	}
	for _, each := range joins.Uses {
		from, to := places[each.From], places[each.To]
		if from > 0 && to > 0 {
			made.Rows[from-1].Next = append(made.Rows[from-1].Next, part.FigureNext{To: to})
		}
	}
	return made, alone
}

// Same says two lists have the same components, in any order.
func Same(some []*Component, others []*Component) bool {
	return len(some) == len(others) && !slices.ContainsFunc(some, func(each *Component) bool { return !slices.Contains(others, each) })
}

// JoinsOf is how all that is in a component is joined, or for nil the large ones; nil while
// it wasn't looked at.
func (made *Map) JoinsOf(holder *Component) *Joins {
	if holder == nil {
		return made.Joins
	}
	return holder.Joins
}

// Join keeps it.
func (made *Map) Join(holder *Component, joins *Joins) {
	if holder == nil {
		made.Joins = joins
		return
	}
	holder.Joins = joins
}

// In is all that is in a component, or for nil the large ones.
func (made *Map) In(holder *Component) []*Component {
	if holder == nil {
		return made.Components
	}
	return holder.Parts
}
