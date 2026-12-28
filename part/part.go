// Package part holds what an agent's reply is cut into: typed parts the
// product manager settles one by one, and the spec that grows from those
// accepted. It knows nothing of the UI or of any agent.
package part

import "fmt"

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
)

// Kinds are every kind, in the order they are listed.
var Kinds = []Kind{Question, Decision, Requirement, Risk, Note}

// String is the kind's name, as shown.
func (kind Kind) String() string {
	return [...]string{"Question", "Decision", "Requirement", "Risk", "Note"}[kind]
}

// kindWords are the kinds as files and agents write them.
var kindWords = []string{"question", "decision", "requirement", "risk", "note"}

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
}

// Part is one piece of an agent's reply.
type Part struct {
	ID   string `json:"id"`
	Kind Kind   `json:"kind"`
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

	State   State      `json:"state"`
	Outcome string     `json:"outcome,omitempty"`
	Thread  []Exchange `json:"thread,omitempty"`
	// Parent is the part this one was divided from or proposed for.
	Parent string `json:"parent,omitempty"`
}

// Settled says whether nothing more is asked of the product manager or the
// agent. A note asks nothing to begin with.
func (part *Part) Settled() bool {
	if part.Kind == Note {
		return true
	}
	return part.State != Open && part.State != Objected
}
