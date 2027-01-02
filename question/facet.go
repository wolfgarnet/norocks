package question

import "slices"

// Takes is what it takes to make something with a kit.
type Takes string

// What it can take; none is a way on that says nothing of it.
const (
	// AsShown is done in an example, and AsSaid is said in the guide: both count only with
	// the place where it stands.
	AsShown Takes = "example"
	AsSaid  Takes = "guide"
	// Likely is what nothing shows, and NewCode what the kit can't do.
	Likely  Takes = "likely"
	NewCode Takes = "new_code"
)

// AllTakes are those the agent may give.
var AllTakes = []Takes{AsShown, AsSaid, Likely, NewCode}

// String is how it is shown.
func (takes Takes) String() string {
	return map[Takes]string{AsShown: "Shown in an example", AsSaid: "Said in the guide", Likely: "Likely", NewCode: "Needs new code"}[takes]
}

// Facet is something a design has to settle, as it stands on the path the user is on.
type Facet struct {
	Name  string
	State FacetState
	// Ways are those about it that count for its state, the oldest first.
	Ways []Placed
}

// FacetState is how far something that is to be settled is.
type FacetState int

// The states there are. It follows from what the user made of the ways on, and never from
// what the agent thinks of it.
const (
	// Unsettled is what nothing is agreed on about, and Leaning has a maybe.
	Unsettled FacetState = iota
	Leaning
	Settled
	// Clashing has something agreed on that was said to go against something else.
	Clashing
)

// Facets are how far what is to be settled is.
func (answer *Answer) Facets(names []string) []Facet {
	so := answer.SoFar()
	about := func(ways []Placed, name string) []Placed {
		var made []Placed
		for _, each := range ways {
			if each.Section.Way.About == name {
				made = append(made, each)
			}
		}
		return made
	}
	var made []Facet
	for _, name := range names {
		one := Facet{Name: name}
		if agreed := about(so.Agreed, name); len(agreed) > 0 {
			one.State, one.Ways = Settled, agreed
			if slices.ContainsFunc(agreed, func(each Placed) bool { return each.Section.Way.Against != "" }) {
				one.State = Clashing
			}
		} else if maybe := about(so.Maybe, name); len(maybe) > 0 {
			one.State, one.Ways = Leaning, maybe
		}
		made = append(made, one)
	}
	return made
}

// Sort says what a way on that is called so is about, where nothing is said of that yet.
func (answer *Answer) Sort(title string, about string) {
	for _, each := range answer.ways() {
		if way := each.Section.Way; way.About == "" && sameTitle(each.Section.Title, title) {
			way.About = about
		}
	}
}
