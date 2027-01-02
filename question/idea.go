package question

import (
	"slices"
	"strings"

	"github.com/wolfgarnet/norocks/part"
)

// WayKind is how a way on takes an idea further.
type WayKind string

// The ways on there are.
const (
	Shape    WayKind = "shape"
	Asks     WayKind = "question"
	Fork     WayKind = "fork"
	Scene    WayKind = "scene"
	Around   WayKind = "turned_around"
	WeakSpot WayKind = "weak_spot"
	Smallest WayKind = "smallest"
	Like     WayKind = "like_something"
	InApp    WayKind = "in_your_app"
	Join     WayKind = "join"
	// Good is something the user said that is worth keeping, Objection the case
	// against something, and Implication what follows from it.
	Good        WayKind = "worth_keeping"
	Objection   WayKind = "objection"
	Implication WayKind = "implication"
	// Own is what the user wrote themselves.
	Own WayKind = "own"
)

// WayKinds are those the agent may give, in the order they are explained.
var WayKinds = []WayKind{Shape, Asks, Fork, Scene, Around, WeakSpot, Smallest, Like, InApp, Join, Good, Objection, Implication}

var wayNames = map[WayKind]string{
	Shape: "Shape", Asks: "Question", Fork: "Fork", Scene: "Scene", Around: "Turned around", WeakSpot: "Weak spot",
	Smallest: "Smallest version", Like: "Like something else", InApp: "In your app", Join: "Join", Own: "Yours",
	Good: "Worth keeping", Objection: "Objection", Implication: "What it means",
}

// String is the kind's name, as shown.
func (kind WayKind) String() string { return wayNames[kind] }

// Known says there is such a kind.
func (kind WayKind) Known() bool { return wayNames[kind] != "" }

// Reckons says it is nothing the idea has or does, but something to reckon with.
func (kind WayKind) Reckons() bool {
	return kind == Objection || kind == Implication || kind == WeakSpot
}

// Mode is how the agent takes part in a turn of an idea.
type Mode string

// The modes there are; none is as a partner who does what helps most.
const (
	Partner Mode = ""
	// Against makes the case against something, Means says what would follow from it,
	// and Listens only says it back and asks.
	Against Mode = "against"
	Means   Mode = "means"
	Listens Mode = "listens"
)

// Stand is what the user makes of a way on.
type Stand string

// The stands there are; none is a way on they said nothing of.
const (
	NoStand  Stand = ""
	Agreed   Stand = "agreed"
	Maybe    Stand = "maybe"
	RuledOut Stand = "ruled_out"
)

// Way is what makes a section a way on with an idea.
type Way struct {
	Kind WayKind `json:"kind"`
	// Choices are answers to pick from, or ways it could go.
	Choices []string `json:"choices,omitempty"`
	// Against is what agreed on, or what guard rail, it goes against.
	Against string `json:"against,omitempty"`
	// Takes is what it takes to make it with the kit the idea is for, and Basis the place
	// that shows it, where it is shown. About is what of that kit it settles.
	Takes Takes      `json:"takes,omitempty"`
	Basis *part.Spot `json:"basis,omitempty"`
	About string     `json:"about,omitempty"`
	Stand Stand      `json:"stand,omitempty"`
	// Said is what the user picked or answered.
	Said string `json:"said,omitempty"`
	// Deeper says they want more of it the next time the agent is asked, and
	// Deepened that they once did.
	Deeper   bool `json:"deeper,omitempty"`
	Deepened bool `json:"deepened,omitempty"`
	// Told is the stand the agent was last told of, and ToldSaid what was said.
	Told     Stand  `json:"told,omitempty"`
	ToldSaid string `json:"told_said,omitempty"`
}

// Picks says it is settled by picking or answering, not by a yes.
func (way *Way) Picks() bool { return len(way.Choices) > 0 || way.Kind == Asks }

// Forks says it has ways to go that can each be explored.
func (way *Way) Forks() bool { return way.Kind == Fork && len(way.Choices) > 1 }

// open says it waits for the user: it asks something, or is to be gone into.
func (way *Way) open() bool {
	return way.Stand == NoStand && (way.Picks() || way.Deeper || way.Deepened)
}

// news says the agent hasn't been told what the user makes of it now.
func (way *Way) news() bool { return way.Deeper || way.Stand != way.Told || way.Said != way.ToldSaid }

// Says is a section in a line: with what the user said to it.
func (section *Section) Says() string {
	title := section.Title
	if section.Way != nil && section.Way.Said != "" {
		if !strings.HasSuffix(title, "?") {
			title = strings.TrimRight(title, ".") + ":"
		}
		title += " " + section.Way.Said
	}
	if section.Way != nil && section.Way.Stand == Agreed && section.Way.Kind.Reckons() {
		// Not to be taken for something the idea is to do.
		title = "To reckon with: " + title
	}
	return title
}

// Placed is a way on and where it is in its idea.
type Placed struct {
	Path    []int
	Section *Section
}

// SoFar is what has come of an idea, the oldest first.
type SoFar struct {
	Agreed, Maybe, Open, RuledOut []Placed
	// Passed are those the user said nothing of.
	Passed []Placed
}

// ways are those on the path the user is on, with what it shares with others.
func (answer *Answer) ways() []Placed { return answer.waysIn(answer.Line(answer.At)) }

func (answer *Answer) waysIn(turns []int) []Placed {
	var made []Placed
	for _, turn := range turns {
		for place := range answer.Turns[turn].Sections {
			if section := &answer.Turns[turn].Sections[place]; section.Way != nil {
				made = append(made, Placed{Path: []int{turn, place}, Section: section})
			}
		}
	}
	return made
}

// SoFar sorts the ways on of the path the user is on by what the user makes of them.
func (answer *Answer) SoFar() SoFar { return sorted(answer.ways()) }

func sorted(ways []Placed) SoFar {
	var made SoFar
	for _, each := range ways {
		way := each.Section.Way
		onto := &made.Passed
		switch {
		case way.Stand == Agreed:
			onto = &made.Agreed
		case way.Stand == Maybe:
			onto = &made.Maybe
		case way.Stand == RuledOut:
			onto = &made.RuledOut
		case way.open():
			onto = &made.Open
		}
		*onto = append(*onto, each)
	}
	return made
}

// News is what the user did with the ways on since the agent was last told, a
// line each.
func (answer *Answer) News() []string {
	var lines []string
	for _, each := range answer.ways() {
		way := each.Section.Way
		if !way.news() {
			continue
		}
		says := map[Stand]string{NoStand: "Open again: ", Agreed: "Agreed: ", Maybe: "Maybe: ", RuledOut: "No: "}[way.Stand]
		if way.Deeper && way.Stand == NoStand {
			says = "Go deeper: "
		}
		line := says + each.Section.Says()
		if way.Deeper && way.Stand != NoStand {
			line += " (and go deeper)"
		}
		lines = append(lines, line)
	}
	return lines
}

// Tell says the agent is told of all there is.
func (answer *Answer) Tell() {
	for _, each := range answer.ways() {
		way := each.Section.Way
		way.Told, way.ToldSaid = way.Stand, way.Said
		way.Deeper, way.Deepened = false, way.Deepened || way.Deeper
	}
}

// Gist is what the agent last took the idea to be; "" for nothing yet.
func (answer *Answer) Gist() string {
	for _, index := range slices.Backward(answer.Line(answer.At)) {
		if gist := answer.Turns[index].Gist; gist != "" {
			return gist
		}
	}
	return ""
}

// Fresh leaves out what the user has settled already, said in the same words.
func (answer *Answer) Fresh(given []Section) []Section {
	so := answer.SoFar()
	settled := slices.Concat(so.Agreed, so.Maybe, so.RuledOut)
	return slices.DeleteFunc(slices.Clone(given), func(one Section) bool {
		return slices.ContainsFunc(settled, func(each Placed) bool { return sameTitle(each.Section.Title, one.Title) })
	})
}

func sameTitle(first string, second string) bool {
	plain := func(title string) string { return strings.TrimRight(strings.Join(strings.Fields(title), " "), ".!?") }
	return strings.EqualFold(plain(first), plain(second))
}

// ideaMarkdown is an idea as it stands, for people and agents to read.
func (answer *Answer) ideaMarkdown() string {
	var out strings.Builder
	out.WriteString("# " + answer.Title + "\n\nAn idea that is being explored. It began with: " + answer.Turns[0].Asked + "\n")
	for _, id := range answer.PathIDs() {
		level := "##"
		if path := answer.Path(id); path != nil {
			level = "###"
			out.WriteString("\n## A path of it: " + path.Name + "\n")
			var from []string
			for _, each := range path.From {
				from = append(from, answer.PathName(each.Path))
			}
			out.WriteString("\nFrom " + strings.Join(from, " and ") + ".")
			if path.Rests {
				out.WriteString(" It rests: the user left it for now.")
			}
			out.WriteString("\n")
		}
		if gist := answer.GistOn(id); gist != "" {
			out.WriteString("\n" + gist + "\n")
		}
		answer.Came(id).write(&out, level)
	}
	return out.String()
}

func (so SoFar) write(out *strings.Builder, level string) {
	for _, each := range []struct {
		name string
		ways []Placed
		body bool
	}{{"Agreed", so.Agreed, true}, {"Maybe", so.Maybe, true}, {"Open", so.Open, false}, {"Ruled out", so.RuledOut, false}} {
		if len(each.ways) == 0 {
			continue
		}
		out.WriteString("\n" + level + " " + each.name + "\n\n")
		for _, one := range each.ways {
			out.WriteString("- " + one.Section.Says() + "\n")
			if body := flat(one.Section.Body); each.body && body != "" {
				out.WriteString("  " + body + "\n")
			}
			for _, under := range one.Section.Under {
				out.WriteString("  - " + flat(under.Title+" "+under.Body) + "\n")
			}
		}
	}
}
