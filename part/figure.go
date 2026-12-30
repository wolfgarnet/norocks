package part

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// Shape is how a figure is drawn.
type Shape string

const (
	// Bars compare amounts, against a limit if there is one.
	Bars Shape = "bars"
	// Pictograms are a few of something, each an icon.
	Pictograms Shape = "pictograms"
	// Flow is what happens, in order.
	Flow Shape = "flow"
	// Chart is what happens where it depends on something, in ways that part.
	Chart Shape = "flowchart"
	// Levels are little, some or much, for each choice.
	Levels Shape = "levels"
)

// Basis is where the numbers of a figure are from.
type Basis string

const (
	Counted   Basis = "counted"
	WorkedOut Basis = "worked_out"
	Example   Basis = "example"
	Estimate  Basis = "estimate"
)

// The most a figure can have, to be read at a glance.
const (
	rowsMost     = 8
	flowMost     = 6
	countMost    = 12
	traitsMost   = 4
	comparedMost = 5
	valueMost    = 1e12
)

// Figure is what a part or a section says as a chart, beside its words.
type Figure struct {
	Shape Shape  `json:"shape"`
	Title string `json:"title,omitempty"`
	// Unit is what is counted.
	Unit  string `json:"unit,omitempty"`
	Basis Basis  `json:"basis,omitempty"`
	// From is what they were counted in, or worked out from.
	From  string      `json:"from,omitempty"`
	Limit *Limit      `json:"limit,omitempty"`
	Rows  []FigureRow `json:"rows"`
	// Options name what is compared, where there is nothing to pick from.
	Options []string `json:"options,omitempty"`
}

// Limit is what bars are seen against.
type Limit struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// FigureRow is one thing in it.
type FigureRow struct {
	Name string `json:"name,omitempty"`
	// Choice is the choice it is for: 1 is the first, 0 is none.
	Choice int     `json:"choice,omitempty"`
	Value  float64 `json:"value,omitempty"`
	// Near is "about", "over" or "under", when the value isn't exact.
	Near string `json:"near,omitempty"`
	Icon string `json:"icon,omitempty"`
	Note string `json:"note,omitempty"`
	// Next are the ways on from it, in a flow chart.
	Next []FigureNext `json:"next,omitempty"`
}

// Options are what the user can pick for a part, in the order a figure names
// them: what is proposed, then the others.
func Options(kind Kind, version Version) []string {
	switch kind {
	case Question:
		return version.Choices
	case Decision:
		return append([]string{version.Title}, version.Choices...)
	}
	return nil
}

// Fits says a figure can be drawn, and says no more than is known. options is
// how many choices there are; what is for the choices has to be for them all,
// for none to look better by being the only one drawn.
func (figure *Figure) Fits(options int) bool {
	if figure == nil || len(figure.Rows) == 0 {
		return false
	}
	if options == 0 {
		for index, each := range figure.Options {
			if each == "" || slices.Contains(figure.Options[:index], each) {
				return false
			}
		}
		if options = len(figure.Options); options > comparedMost {
			return false
		}
	}
	covered := map[int]bool{}
	for _, each := range figure.Rows {
		if each.Choice < 0 || each.Choice > options || each.Choice == 0 && each.Name == "" {
			return false
		}
		if math.IsNaN(each.Value) || each.Value < 0 || each.Value > valueMost {
			return false
		}
		covered[each.Choice] = true
	}
	chooses := !covered[0]
	if !chooses && len(covered) > 1 || chooses && (options < 2 || len(covered) != options) {
		return false
	}
	return figure.sourced() && figure.shaped(chooses, options)
}

// sourced says where its numbers are from is told. An estimate is no number.
func (figure *Figure) sourced() bool {
	switch figure.Basis {
	case Counted, WorkedOut:
		return figure.From != ""
	case Example:
		return true
	case Estimate:
		return figure.Shape == Levels
	}
	return figure.Shape == Flow || figure.Shape == Chart
}

func (figure *Figure) shaped(chooses bool, options int) bool {
	whole := func(least float64, most float64) bool {
		return !slices.ContainsFunc(figure.Rows, func(each FigureRow) bool {
			return each.Value != math.Trunc(each.Value) || each.Value < least || each.Value > most
		})
	}
	switch figure.Shape {
	case Bars:
		return len(figure.Rows) <= rowsMost && (figure.Limit == nil || figure.Limit.Name != "" && figure.Limit.Value > 0 && figure.Limit.Value <= valueMost) &&
			(figure.Limit != nil || slices.ContainsFunc(figure.Rows, func(each FigureRow) bool { return each.Value > 0 }))
	case Pictograms:
		return len(figure.Rows) <= rowsMost && whole(0, countMost) && slices.ContainsFunc(figure.Rows, func(each FigureRow) bool { return each.Value > 0 }) &&
			!slices.ContainsFunc(figure.Rows, func(each FigureRow) bool { return IconNamed(each.Icon) == "" })
	case Flow:
		return !chooses && len(figure.Rows) >= 2 && len(figure.Rows) <= flowMost
	case Chart:
		return !chooses && figure.chart()
	case Levels:
		return chooses && figure.Basis == Estimate && whole(1, 3) && figure.grid(options)
	}
	return false
}

// grid says each trait has a level for every choice, once.
func (figure *Figure) grid(options int) bool {
	traits := map[string]map[int]bool{}
	for _, each := range figure.Rows {
		if traits[each.Name] == nil {
			traits[each.Name] = map[int]bool{}
		}
		if each.Name == "" || traits[each.Name][each.Choice] {
			return false
		}
		traits[each.Name][each.Choice] = true
	}
	for _, each := range traits {
		if len(each) != options {
			return false
		}
	}
	return len(traits) <= traitsMost
}

// FigureGroup is rows under one heading; "" is none.
type FigureGroup struct {
	Name string
	Rows []FigureRow
}

// Compared are the names of what is compared: what the user can pick, or else
// what the figure names itself.
func (figure *Figure) Compared(options []string) []string {
	if len(options) > 0 {
		return options
	}
	return figure.Options
}

// Groups are its rows as they are read: levels by what is compared, and what
// is for the choices by the choice, in the order of the choices.
func (figure *Figure) Groups(options []string) []FigureGroup {
	options = figure.Compared(options)
	rows := slices.Clone(figure.Rows)
	slices.SortStableFunc(rows, func(one FigureRow, other FigureRow) int { return one.Choice - other.Choice })
	named := func(each FigureRow) string {
		if each.Choice > 0 && each.Choice <= len(options) {
			return options[each.Choice-1]
		}
		return ""
	}
	// One bar for each choice needs no heading: it goes by the choice's name.
	single := figure.Shape == Bars && len(rows) == len(options) && rows[0].Choice > 0
	var groups []FigureGroup
	for _, each := range rows {
		group := named(each)
		switch {
		case figure.Shape == Levels:
			group, each.Name = each.Name, group
		case single:
			group, each.Name = "", group
		}
		index := slices.IndexFunc(groups, func(other FigureGroup) bool { return other.Name == group })
		if index < 0 {
			groups, index = append(groups, FigureGroup{Name: group}), len(groups)
		}
		groups[index].Rows = append(groups[index].Rows, each)
	}
	return groups
}

// Says is a row's value in words.
func (figure *Figure) Says(row FigureRow) string {
	switch figure.Shape {
	case Flow:
		return row.Note
	case Chart:
		return strings.Join(figure.Ways(row), "; ")
	case Levels:
		return []string{"", "little", "some", "much"}[int(row.Value)]
	case Pictograms:
		return row.Note
	}
	return strings.TrimSpace(row.Near + " " + Amount(row.Value))
}

// Amount is a number to read: 12,000 or 1.25.
func Amount(value float64) string {
	text := strconv.FormatFloat(math.Round(value*100)/100, 'f', -1, 64)
	whole, rest, broken := strings.Cut(text, ".")
	for at := len(whole) - 3; at > 0; at -= 3 {
		whole = whole[:at] + "," + whole[at:]
	}
	if broken {
		return whole + "." + rest
	}
	return whole
}

// Source is the line under it: what is counted, and where that is from.
func (figure *Figure) Source() string {
	says := map[Basis]string{Counted: "Counted", WorkedOut: "Worked out", Example: "An example", Estimate: "Claude's estimate"}[figure.Basis]
	var lines []string
	for _, each := range []string{figure.Unit, says, figure.From} {
		if each != "" {
			lines = append(lines, each)
		}
	}
	return strings.Join(lines, " · ")
}

// Table is all of it as a Markdown table, for those who would rather read it.
func (figure *Figure) Table(options []string) string {
	cell := func(value string) string {
		return strings.ReplaceAll(strings.Join(strings.Fields(value), " "), "|", "/")
	}
	var out strings.Builder
	row := func(cells ...string) {
		for _, each := range cells {
			out.WriteString("| " + cell(each) + " ")
		}
		out.WriteString("|\n")
	}
	groups := figure.Groups(options)
	grouped := groups[0].Name != ""
	head := []string{"", "Says"}
	if figure.Shape == Pictograms {
		head = []string{"", "How many", ""}
	}
	if grouped {
		head = append([]string{""}, head...)
	}
	row(head...)
	row(slices.Repeat([]string{"---"}, len(head))...)
	for _, group := range groups {
		for _, each := range group.Rows {
			cells := []string{each.Name, figure.Says(each)}
			if figure.Shape == Pictograms {
				cells = []string{each.Name, Amount(each.Value), each.Note}
			}
			if grouped {
				cells = append([]string{group.Name}, cells...)
			}
			row(cells...)
		}
	}
	if figure.Limit != nil {
		row(figure.Limit.Name, Amount(figure.Limit.Value))
	}
	return out.String() + "\n" + figure.Source()
}
