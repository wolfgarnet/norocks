package question

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"time"

	"github.com/wolfgarnet/norocks/part"
)

// ViewKind is a way to see an idea.
type ViewKind string

// The ways there are.
const (
	InShort  ViewKind = "short"
	ForNew   ViewKind = "page"
	AsChart  ViewKind = "chart"
	AsSketch ViewKind = "sketch"
	AsCode   ViewKind = "code"
)

// ViewKinds are all of them, as they are offered.
var ViewKinds = []ViewKind{InShort, ForNew, AsChart, AsSketch, AsCode}

// String is what it is called, as in a menu.
func (kind ViewKind) String() string {
	return map[ViewKind]string{
		InShort: "In a few lines", ForNew: "For someone new to it", AsChart: "As a chart", AsSketch: "As a sketch of a screen", AsCode: "As code",
	}[kind]
}

// View is an idea, on one of its paths, seen another way. It is of the idea as it was
// then, and changes nothing in it.
type View struct {
	ID   int      `json:"id"`
	Kind ViewKind `json:"kind"`
	Path int      `json:"path,omitempty"`
	// Text is Markdown, for the kinds that are written.
	Text   string       `json:"text,omitempty"`
	Figure *part.Figure `json:"figure,omitempty"`
	Sketch *part.Sketch `json:"sketch,omitempty"`
	Code   []part.Spot  `json:"code,omitempty"`
	// Wish is what the user wanted different from the one before it.
	Wish string `json:"wish,omitempty"`
	// Settled is what was settled when it was asked for, and Turn the last turn there
	// was on its path.
	Settled string `json:"settled,omitempty"`
	Turn    int    `json:"turn"`
	// Away says the user is done looking at it. It stays in the list.
	Away bool      `json:"away,omitempty"`
	When time.Time `json:"when,omitzero"`
}

// Name is what a view is called among others.
func (view *View) Name() string {
	title := ""
	switch {
	case view.Sketch != nil:
		title = view.Sketch.Title
	case view.Figure != nil:
		title = view.Figure.Title
	}
	if title == "" {
		return view.Kind.String()
	}
	return view.Kind.String() + ": " + title
}

// Words is all of a view as text, to copy or to tell the agent of.
func (view *View) Words() string {
	switch {
	case view.Sketch != nil:
		return view.Sketch.Words()
	case view.Figure != nil:
		return strings.TrimSpace(view.Figure.Title + "\n\n" + view.Figure.Table(nil))
	case len(view.Code) > 0:
		var blocks []string
		for _, each := range view.Code {
			text := each.Text
			if each.Instead != nil {
				text += "\n\nInstead:\n" + *each.Instead
			}
			blocks = append(blocks, each.File+"\n\n"+text+"\n\n"+each.Note)
		}
		return strings.Join(blocks, "\n\n")
	}
	return view.Text
}

// NewView begins a view of the path the user is on; AddView keeps it once it is made.
func (answer *Answer) NewView(kind ViewKind, wish string) *View {
	return &View{Kind: kind, Path: answer.At, Wish: wish, Settled: answer.settled(answer.At), Turn: answer.LastOn(answer.At)}
}

// AddView keeps a view.
func (answer *Answer) AddView(view *View, now time.Time) {
	for _, each := range answer.Views {
		view.ID = max(view.ID, each.ID)
	}
	view.ID++
	view.When = now
	answer.Views = append(answer.Views, view)
}

// ViewsOn are those of a path, the latest first.
func (answer *Answer) ViewsOn(path int) []*View {
	var made []*View
	for _, each := range slices.Backward(answer.Views) {
		if each.Path == path {
			made = append(made, each)
		}
	}
	return made
}

// Viewed is the view the user is looking at on the path they are on: the latest, until
// they go on or put it away. Nil for none.
func (answer *Answer) Viewed() *View {
	if all := answer.ViewsOn(answer.At); len(all) > 0 && !all[0].Away && all[0].Turn == answer.LastOn(answer.At) {
		return all[0]
	}
	return nil
}

// Outdated says something was settled otherwise since a view was made.
func (answer *Answer) Outdated(view *View) bool { return view.Settled != answer.settled(view.Path) }

// settled stands for what the user has made up their mind on, on a path. What is only
// suggested isn't in it: that changes with every round.
func (answer *Answer) settled(path int) string {
	so := sorted(answer.waysIn(answer.Line(path)))
	var out strings.Builder
	SoFar{Agreed: so.Agreed, Maybe: so.Maybe, RuledOut: so.RuledOut}.write(&out, "##")
	sum := sha256.Sum256([]byte(out.String()))
	return hex.EncodeToString(sum[:8])
}

// Seen is the idea on the path the user is on as it is told to have it seen another
// way.
func (answer *Answer) Seen() string {
	var out strings.Builder
	out.WriteString("It began with: " + answer.Turns[0].Asked + "\n")
	if path := answer.Path(answer.At); path != nil {
		out.WriteString("\nThis is one path of it: " + path.Name + "\n")
	}
	if gist := answer.Gist(); gist != "" {
		out.WriteString("\n" + gist + "\n")
	}
	so := answer.SoFar()
	so.write(&out, "##")
	if len(so.Agreed)+len(so.Maybe) == 0 && len(so.Passed) > 0 {
		out.WriteString("\n## Only suggested, nothing is said of it yet\n\n")
		for _, each := range so.Passed {
			out.WriteString("- " + each.Section.Says() + "\n")
		}
	}
	return strings.TrimSpace(out.String())
}
