package part

import (
	"fmt"
	"slices"
	"strings"
)

// Listed is the scope of the list of iterations. The spec's own is "", and
// that of an iteration's plan its ID.
const Listed = "iterations"

// In is the parts of a scope, as a board to look at: what is changed is
// changed through the whole one.
func (board *Board) In(scope string) *Board {
	within := &Board{Now: board.Now}
	for _, each := range board.Parts {
		if each.Scope != scope {
			continue
		}
		within.Parts = append(within.Parts, each)
		if board.unsent[each.ID] || board.sending[each.ID] {
			within.mark(each.ID)
		}
	}
	return within
}

// Iterations are those that stand, in the order they are to be built.
func (board *Board) Iterations() []*Part {
	var found []*Part
	for _, each := range board.Parts {
		if each.Kind == Iteration && each.Scope == Listed && each.Stands() {
			found = append(found, each)
		}
	}
	return found
}

// Number is an iteration's place among those that stand, from 1; 0 for
// one that doesn't.
func (board *Board) Number(id string) int {
	return slices.IndexFunc(board.Iterations(), func(each *Part) bool { return each.ID == id }) + 1
}

// ScopeName says where a scope's parts are.
func (board *Board) ScopeName(scope string) string {
	if id, reviewed := Reviewed(scope); reviewed {
		return board.ScopeName(id) + " · the work"
	}
	switch found := board.Find(scope); {
	case scope == "":
		return "The spec"
	case scope == Listed:
		return "The iterations"
	case scope == Jobs:
		return "What you asked for"
	case found == nil:
		return "An iteration that is gone"
	case found.Job():
		return found.Title
	case board.Number(scope) == 0:
		return "Iteration: " + found.Title
	default:
		return fmt.Sprintf("Iteration %d: %s", board.Number(scope), found.Title)
	}
}

// Planned says an iteration's plan is settled, all of it, and the agent has
// answered what was settled.
func (board *Board) Planned(id string) bool {
	plan, steps := board.In(id), 0
	for _, each := range plan.Parts {
		if each.Kind == Step && each.State == Accepted {
			steps++
		}
	}
	return steps > 0 && len(plan.LeftOpen()) == 0 && plan.Unsent() == 0
}

// Move puts an iteration before the one ahead of it, or after the next.
func (board *Board) Move(id string, direction int) error {
	if _, err := board.allowed(id, Move); err != nil {
		return err
	}
	iterations := board.Iterations()
	to := board.Number(id) - 1 + direction
	if to < 0 || to >= len(iterations) {
		return fmt.Errorf("%w: it is at the end already", ErrNotAllowed)
	}
	moved, at := board.Find(id), board.index(id)
	board.Parts = slices.Delete(slices.Clone(board.Parts), at, at+1)
	place := board.index(iterations[to].ID)
	if direction > 0 {
		place++
	}
	board.Parts = slices.Insert(board.Parts, place, moved)
	board.mark(id)
	return nil
}

// fit has a part belong to a scope, as a kind the scope has: what says
// something is to be done is an iteration in the list, a step in a plan and
// a requirement in the spec.
func (part *Part) fit(scope string) {
	part.Scope = scope
	_, reviewed := Reviewed(scope)
	switch part.Kind {
	case Iteration, Step, Requirement:
		if reviewed {
			part.Kind = Decision // what is there is to be agreed to
			return
		}
		switch scope {
		case "":
			part.Kind = Requirement
		case Listed:
			part.Kind = Iteration
		default:
			part.Kind = Step
		}
	}
}

// AddTo puts an agent's parts at the end, in a scope, as Add does.
func (board *Board) AddTo(scope string, parts ...Part) map[string]string {
	parts = slices.Clone(parts)
	for index := range parts {
		parts[index].fit(scope)
	}
	return board.Add(parts...)
}

// Plan is the iterations as Markdown: those accepted, with the steps
// accepted under each. "" when there are none.
func (board *Board) Plan() string {
	var out strings.Builder
	for index, each := range board.Iterations() {
		if each.State != Accepted {
			continue
		}
		line := strings.TrimPrefix(item("**"+oneLine(each.Title)+"**", each.Body), "- ")
		fmt.Fprintf(&out, "%d. %s\n", index+1, line)
		for _, conclusion := range each.Concluded {
			out.WriteString("   - " + oneLine(conclusion) + "\n")
		}
		for _, step := range board.In(each.ID).Parts {
			if step.Kind == Step && step.State == Accepted {
				out.WriteString("   " + item(step.Title, step.Body) + "\n")
			}
		}
	}
	return out.String()
}
