// Package part holds what an agent's reply is cut into: typed parts the
// product manager settles one by one, and the spec that grows from those
// accepted. It knows nothing of the UI or of any agent.
package part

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

// Exchange is something asked about a part and what came back. It changes
// nothing in the part.
type Exchange struct {
	Asked string
	Reply string
}

// Part is one piece of an agent's reply.
type Part struct {
	ID   string
	Kind Kind
	// Topic groups requirements in the spec.
	Topic string
	Title string
	Body  string
	// Why is a decision's reason, and Affects what it touches.
	Why     string
	Affects string
	// Choices are a question's suggested answers, or a decision's
	// alternatives to what its title proposes.
	Choices []string

	State   State
	Outcome string
	Thread  []Exchange
	// Parent is the part this one was divided from or proposed for.
	Parent string
}

// Settled says whether nothing more is asked of the product manager or the
// agent. A note asks nothing to begin with.
func (part *Part) Settled() bool {
	if part.Kind == Note {
		return true
	}
	return part.State != Open && part.State != Objected
}
