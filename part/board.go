package part

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	// ErrNotFound is a part named that the board hasn't.
	ErrNotFound = errors.New("no such part")
	// ErrNotAllowed is an action the part's kind or state has no use for.
	ErrNotAllowed = errors.New("not possible for this part")
	// ErrEmpty is an answer, objection or edit with no text.
	ErrEmpty = errors.New("nothing was written")
)

// Action is something done to a part.
type Action int

const (
	Accept Action = iota
	Choose
	Answer
	Delegate
	Object
	Edit
	Divide
	Drop
	Reopen
	Ask
)

// Allows says whether an action applies to a part as it is now.
func (part *Part) Allows(action Action) bool {
	waiting := part.State == Open || part.State == Objected
	switch action {
	case Ask:
		return true
	case Reopen:
		return part.State != Open
	case Drop:
		return waiting
	case Divide:
		return waiting && part.Kind != Note
	case Accept:
		return waiting && (part.Kind == Decision || part.Kind == Requirement || part.Kind == Risk)
	case Choose, Answer:
		if action == Choose && len(part.Choices) == 0 {
			return false
		}
		return waiting && (part.Kind == Question || action == Choose && part.Kind == Decision)
	case Delegate:
		return waiting && part.Kind == Question
	case Object:
		return waiting && (part.Kind == Decision || part.Kind == Requirement || part.Kind == Risk)
	case Edit:
		return waiting && part.Kind == Requirement
	}
	return false
}

// Board is a project's parts, in the order they are shown.
type Board struct {
	Parts []*Part
	// unsent are the parts changed since the last round was sent.
	unsent map[string]bool
}

// Restore is a board of parts kept, and those of them not sent.
func Restore(parts []*Part, unsent []string) *Board {
	board := &Board{Parts: parts}
	for _, id := range unsent {
		if board.Find(id) != nil {
			board.mark(id)
		}
	}
	return board
}

// Changed are the parts changed since the last round, in order.
func (board *Board) Changed() []string {
	var changed []string
	for _, part := range board.Parts {
		if board.unsent[part.ID] {
			changed = append(changed, part.ID)
		}
	}
	return changed
}

// Add puts an agent's parts at the end, giving those without one an ID.
func (board *Board) Add(parts ...Part) {
	next := 1
	for _, added := range parts {
		for added.ID == "" {
			if id := fmt.Sprintf("part-%d", next); board.Find(id) == nil {
				added.ID = id
			}
			next++
		}
		board.Parts = append(board.Parts, &added)
	}
}

// Find is the part with an ID; nil for none.
func (board *Board) Find(id string) *Part {
	if at := board.index(id); at >= 0 {
		return board.Parts[at]
	}
	return nil
}

func (board *Board) index(id string) int {
	return slices.IndexFunc(board.Parts, func(part *Part) bool { return part.ID == id })
}

// allowed finds a part and checks the action applies to it.
func (board *Board) allowed(id string, action Action) (*Part, error) {
	found := board.Find(id)
	if found == nil {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	if !found.Allows(action) {
		return nil, fmt.Errorf("%w: %q is %s", ErrNotAllowed, found.Title, found.State)
	}
	return found, nil
}

// settle gives a part its state and outcome, to be sent with the next round.
func (board *Board) settle(id string, action Action, state State, outcome string) error {
	found, err := board.allowed(id, action)
	if err != nil {
		return err
	}
	found.State, found.Outcome = state, outcome
	board.mark(id)
	return nil
}

func (board *Board) mark(id string) {
	if board.unsent == nil {
		board.unsent = map[string]bool{}
	}
	board.unsent[id] = true
}

// Accept agrees to a part as it stands.
func (board *Board) Accept(id string) error {
	outcome := ""
	if found := board.Find(id); found != nil && found.Kind == Decision {
		outcome = found.Title
	}
	return board.settle(id, Accept, Accepted, outcome)
}

// Choose settles a question or a decision with one of its choices.
func (board *Board) Choose(id string, choice string) error {
	found, err := board.allowed(id, Choose)
	if err != nil {
		return err
	}
	if !slices.Contains(found.Choices, choice) {
		return fmt.Errorf("%w: %q is not among the choices", ErrNotAllowed, choice)
	}
	state := Accepted
	if found.Kind == Question {
		state = Answered
	}
	return board.settle(id, Choose, state, choice)
}

// Answer settles a question in the product manager's own words.
func (board *Board) Answer(id string, answer string) error {
	return board.write(id, Answer, Answered, answer)
}

// Object sends a part back to the agent, with the reason.
func (board *Board) Object(id string, reason string) error {
	return board.write(id, Object, Objected, reason)
}

func (board *Board) write(id string, action Action, state State, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return ErrEmpty
	}
	return board.settle(id, action, state, text)
}

// Edit rewrites a requirement, which accepts it: the words are now the
// product manager's own.
func (board *Board) Edit(id string, text string) error {
	found, err := board.allowed(id, Edit)
	if err != nil {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return ErrEmpty
	}
	found.Title, found.Body = text, ""
	return board.settle(id, Edit, Accepted, "")
}

// Drop rules a part out.
func (board *Board) Drop(id string) error { return board.settle(id, Drop, Dropped, "") }

// Divide replaces a part with smaller ones, put after it.
func (board *Board) Divide(id string, pieces []Part) error {
	return board.replace(id, Divide, Divided, pieces)
}

// Delegate leaves a question to the agent, whose proposal is a decision to
// settle like any other.
func (board *Board) Delegate(id string, proposal Part) error {
	return board.replace(id, Delegate, Delegated, []Part{proposal})
}

func (board *Board) replace(id string, action Action, state State, pieces []Part) error {
	if len(pieces) == 0 {
		return ErrEmpty
	}
	if err := board.settle(id, action, state, ""); err != nil {
		return err
	}
	at := board.index(id) + 1
	for offset, piece := range pieces {
		piece.Parent = id
		board.Parts = slices.Insert(board.Parts, at+offset, &piece)
	}
	return nil
}

// Reopen takes back what was settled. Parts that came of it, by dividing
// or proposing, go with it.
func (board *Board) Reopen(id string) error {
	if err := board.settle(id, Reopen, Open, ""); err != nil {
		return err
	}
	board.removeUnder(id)
	return nil
}

func (board *Board) removeUnder(id string) {
	for _, child := range slices.Clone(board.Parts) {
		if child.Parent != id {
			continue
		}
		board.removeUnder(child.ID)
		delete(board.unsent, child.ID)
		board.Parts = slices.Delete(board.Parts, board.index(child.ID), board.index(child.ID)+1)
	}
}

// Ask adds what was asked about a part and the reply to its thread; the
// part itself stays as it was.
func (board *Board) Ask(id string, asked string, reply string) error {
	found, err := board.allowed(id, Ask)
	if err != nil {
		return err
	}
	if strings.TrimSpace(asked) == "" {
		return ErrEmpty
	}
	found.Thread = append(found.Thread, Exchange{Asked: strings.TrimSpace(asked), Reply: reply})
	return nil
}

// Unsent is how many parts changed since the last round.
func (board *Board) Unsent() int { return len(board.unsent) }

// Sent begins a new round.
func (board *Board) Sent() { board.unsent = nil }

// Waiting is how many parts of a kind aren't settled.
func (board *Board) Waiting(kind Kind) int {
	count := 0
	for _, part := range board.Parts {
		if part.Kind == kind && !part.Settled() {
			count++
		}
	}
	return count
}

// Progress is how many of the parts that ask something are settled. One
// replaced by others counts through them.
func (board *Board) Progress() (settled int, total int) {
	for _, part := range board.Parts {
		if part.Kind == Note || part.State == Divided || part.State == Delegated {
			continue
		}
		total++
		if part.Settled() {
			settled++
		}
	}
	return settled, total
}

// Ready says whether there is a spec with no question or decision open.
func (board *Board) Ready() bool {
	return len(board.Parts) > 0 && board.Waiting(Question) == 0 && board.Waiting(Decision) == 0
}
