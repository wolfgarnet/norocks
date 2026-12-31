// Package part holds what an agent's reply is cut into: typed parts the
// product manager settles one by one, and the spec that grows from those
// accepted. It knows nothing of the UI or of any agent.
package part

import (
	"fmt"
	"slices"
	"time"
)

// Kind is what a part is, and so how it is settled.
type Kind int

const (
	// Question is something the agent needs to know.
	Question Kind = iota
	// Decision is a choice the agent wants to make, with its alternatives.
	Decision
	// Requirement is a statement for the spec.
	Requirement
	// Risk is something that may go wrong, or contradicts another part.
	Risk
	// Note is context: it needs nothing.
	Note
	// Iteration is a piece of the application to build at a time, and Step
	// something done in one.
	Iteration
	Step
)

// Kinds are those of the spec, in the order they are listed.
var Kinds = []Kind{Question, Decision, Requirement, Risk, Note}

// String is the kind's name, as shown.
func (kind Kind) String() string {
	return [...]string{"Question", "Decision", "Requirement", "Risk", "Note", "Iteration", "Step"}[kind]
}

// kindWords are the kinds as files and agents write them.
var kindWords = []string{"question", "decision", "requirement", "risk", "note", "iteration", "step"}

// MarshalText writes the kind as a word, so files don't rest on the order
// here.
func (kind Kind) MarshalText() ([]byte, error) { return marshal(int(kind), kindWords, "kind") }

// UnmarshalText reads the word.
func (kind *Kind) UnmarshalText(text []byte) error {
	index, err := unmarshal(string(text), kindWords, "kind")
	*kind = Kind(index)
	return err
}

func marshal(index int, words []string, what string) ([]byte, error) {
	if index < 0 || index >= len(words) {
		return nil, fmt.Errorf("no such %s: %d", what, index)
	}
	return []byte(words[index]), nil
}

func unmarshal(text string, words []string, what string) (int, error) {
	for index, word := range words {
		if word == text {
			return index, nil
		}
	}
	return 0, fmt.Errorf("no such %s: %q", what, text)
}

// State is how far a part has come.
type State int

const (
	// Open waits for the product manager.
	Open State = iota
	// Accepted is agreed to; a decision's Outcome is what was chosen.
	Accepted
	// Answered is a question with its answer in Outcome.
	Answered
	// Objected is sent back to the agent, the reason in Outcome.
	Objected
	// Delegated is a question the agent was asked to propose an answer to.
	Delegated
	// Divided is replaced by smaller parts.
	Divided
	// Dropped is ruled out.
	Dropped
)

// String is the state's name, as shown.
func (state State) String() string {
	return [...]string{"open", "accepted", "answered", "objected", "agent proposes", "divided", "dropped"}[state]
}

// stateWords are the states as files write them.
var stateWords = []string{"open", "accepted", "answered", "objected", "delegated", "divided", "dropped"}

// MarshalText writes the state as a word.
func (state State) MarshalText() ([]byte, error) { return marshal(int(state), stateWords, "state") }

// UnmarshalText reads the word.
func (state *State) UnmarshalText(text []byte) error {
	index, err := unmarshal(string(text), stateWords, "state")
	*state = State(index)
	return err
}

// Exchange is something asked about a part and what came back. It changes
// nothing in the part.
type Exchange struct {
	Asked string `json:"asked"`
	Reply string `json:"reply"`
	// Figure shows what the reply says; nil for none.
	Figure *Figure `json:"figure,omitempty"`
	// Code is the code the reply is about.
	Code []Spot `json:"code,omitempty"`
}

// Part is one piece of an agent's reply.
type Part struct {
	ID   string `json:"id"`
	Kind Kind   `json:"kind"`
	// Scope is where it belongs: "" for the spec, Listed, or an iteration.
	Scope string `json:"scope,omitempty"`
	// Topic groups requirements in the spec.
	Topic string `json:"topic,omitempty"`
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	// Why is a decision's reason, and Affects what it touches.
	Why     string `json:"why,omitempty"`
	Affects string `json:"affects,omitempty"`
	// Choices are a question's suggested answers, or a decision's
	// alternatives to what its title proposes.
	Choices []string `json:"choices,omitempty"`
	// Name is a step's in a few words, and Icon one of Icons, "" for none.
	Name string `json:"name,omitempty"`
	Icon string `json:"icon,omitempty"`
	// Figure says some of it as a chart; nil for none.
	Figure *Figure `json:"figure,omitempty"`
	// Code is the code it is about, to be shown with what is said of it.
	Code []Spot `json:"code,omitempty"`

	State   State      `json:"state"`
	Outcome string     `json:"outcome,omitempty"`
	Thread  []Exchange `json:"thread,omitempty"`
	// Parent is the part this one was divided from or proposed for.
	Parent string `json:"parent,omitempty"`
	// Source is the question outside the spec it came from, and When it was
	// settled.
	Source string    `json:"source,omitempty"`
	When   time.Time `json:"when,omitzero"`
	// Proposal is a change the agent wants to make, until it is used or
	// refused. The part stays as it is meanwhile.
	Proposal *Proposal `json:"proposal,omitempty"`
	// Earlier are the versions before this one, the oldest first, and
	// Refused those the product manager turned down.
	Earlier []Version `json:"earlier,omitempty"`
	Refused []Version `json:"refused,omitempty"`
	// Meaning is what the agent takes something asked for to mean, in a few
	// words, and Agreed says the product manager agrees that it does.
	Meaning string `json:"meaning,omitempty"`
	Agreed  bool   `json:"agreed,omitempty"`
	// Aim is what the plan of an iteration, or of work asked for, leads to.
	Aim Aim `json:"aim,omitzero"`
	// From is the part of work outside the spec that this one was taken
	// into the spec from.
	From string `json:"from,omitempty"`
	// Concluded is what the product manager took back from talking about
	// it, in their words, beside what the part says.
	Concluded []string `json:"concluded,omitempty"`
	// Links are how it relates to others, and Unlinked the others that the
	// product manager said it doesn't relate to.
	Links    []Link   `json:"links,omitempty"`
	Unlinked []string `json:"unlinked,omitempty"`
	// Crosses are the guard rails that doing it would cross, as the agent says,
	// and Rail the one the product manager is asked about; nil for any other part.
	Crosses []Crossing `json:"crosses,omitempty"`
	Rail    *Crossing  `json:"rail,omitempty"`
	// Ref names it to others in the reply it came in, until it is on the
	// board.
	Ref string `json:"ref,omitempty"`
}

// Version is what a part says, apart from how it was settled.
type Version struct {
	Title   string   `json:"title"`
	Body    string   `json:"body,omitempty"`
	Topic   string   `json:"topic,omitempty"`
	Why     string   `json:"why,omitempty"`
	Affects string   `json:"affects,omitempty"`
	Choices []string `json:"choices,omitempty"`
	Name    string   `json:"name,omitempty"`
	Icon    string   `json:"icon,omitempty"`
	Figure  *Figure  `json:"figure,omitempty"`
	Code    []Spot   `json:"code,omitempty"`
	Sketch  *Sketch  `json:"sketch,omitempty"` // of a way on with an idea only
	Links   []Link   `json:"links,omitempty"`

	Crosses []Crossing `json:"crosses,omitempty"`
}

// Proposal is a new version of a part, or the parts to take its place.
type Proposal struct {
	Version *Version `json:"version,omitempty"`
	Pieces  []Part   `json:"pieces,omitempty"`
}

// Asks says the part waits for the product manager: open, or with a change
// to settle. One objected to waits for the agent.
func (part *Part) Asks() bool {
	return part.Proposal != nil || part.Kind != Note && part.State == Open
}

// Replaced says other parts stand for this one, so it has no words of its
// own to change.
func (part *Part) Replaced() bool { return part.State == Divided || part.State == Delegated }

// Stands says the part can still be changed or added to: it is neither
// ruled out nor replaced.
func (part *Part) Stands() bool { return !part.Replaced() && part.State != Dropped }

// Version is what the part says now.
func (part *Part) Version() Version {
	return Version{Title: part.Title, Body: part.Body, Topic: part.Topic, Why: part.Why, Affects: part.Affects, Choices: part.Choices, Name: part.Name, Icon: part.Icon, Figure: part.Figure, Code: part.Code, Links: part.Links, Crosses: part.Crosses}
}

// worded is the version to look back at: its words, without the links.
func (part *Part) worded() Version {
	version := part.Version()
	version.Links = nil
	return version
}

// become makes the part say something else, what it said kept.
func (part *Part) become(version Version) {
	part.Earlier = append(slices.Clone(part.Earlier), part.worded())
	part.Title, part.Body, part.Topic = version.Title, version.Body, version.Topic
	part.Why, part.Affects, part.Choices = version.Why, version.Affects, version.Choices
	part.Name, part.Icon, part.Figure, part.Code = version.Name, version.Icon, version.Figure, version.Code
	part.Crosses = version.Crosses
}

// Settled says whether nothing more is asked of the product manager or the
// agent. A note asks nothing to begin with; a change proposed asks for a yes
// or a no, whatever it is proposed for.
func (part *Part) Settled() bool {
	if part.Proposal != nil {
		return false
	}
	return part.Kind == Note || part.Decided()
}

// Decided says the product manager has settled it, whatever change to it
// waits for them since.
func (part *Part) Decided() bool { return part.State != Open && part.State != Objected }
