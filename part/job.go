package part

import (
	"slices"
	"strings"
)

// Jobs is the scope of what the user asked to have done outside the spec.
// Each is planned in a scope of its own, as an iteration is.
const Jobs = "jobs"

// Job says a part is one.
func (part *Part) Job() bool { return part.Scope == Jobs }

// AddJob puts something to be done on the board and gives its ID. That it is
// wanted isn't asked: the user said so.
func (board *Board) AddJob(title string, asked string) string {
	return board.insert(len(board.Parts), Part{Kind: Iteration, Scope: Jobs, State: Accepted, Title: title, Body: asked, When: board.now()}).ID
}

// Undecided are the questions, choices and changes of a scope that wait for
// the user.
func (board *Board) Undecided(scope string) []*Part {
	var found []*Part
	for _, each := range board.Parts {
		if each.Scope == scope && (each.Proposal != nil || each.State == Open && (each.Kind == Question || each.Kind == Decision)) {
			found = append(found, each)
		}
	}
	return found
}

// JustDecided are those settled that the agent hasn't been told of.
func (board *Board) JustDecided(scope string) []*Part {
	var found []*Part
	for _, each := range board.Parts {
		if each.Scope == scope && board.unsent[each.ID] && each.Settled() && !each.Replaced() && (each.Kind == Question || each.Kind == Decision) {
			found = append(found, each)
		}
	}
	return found
}

// AsProposed says a decision was taken as the agent put it, so nothing new
// follows from it.
func (part *Part) AsProposed() bool {
	return part.Kind == Decision && part.State == Accepted && part.Outcome == part.Title && len(part.Concluded) == 0
}

// Instead settles a decision with the product manager's own words.
func (board *Board) Instead(id string, text string) error {
	found, err := board.allowed(id, Accept)
	if err != nil {
		return err
	}
	if found.Kind != Decision {
		return ErrNotAllowed
	}
	return board.write(id, Accept, Accepted, text)
}

// Replan puts a job's plan in place of the one before: what was settled
// stays, and the steps and what was still open go.
func (board *Board) Replan(id string, parts []Part) {
	board.remove(func(each *Part) bool {
		return each.Scope == id && (each.Kind == Step || each.State == Open || each.State == Objected)
	})
	board.AddTo(id, parts...)
	board.Told(id)
}

// Told notes that the agent knows of all that is settled in a scope.
func (board *Board) Told(scope string) {
	for _, each := range board.Parts {
		if each.Scope == scope {
			delete(board.unsent, each.ID)
		}
	}
}

// Steps are those of a scope that stand, in order.
func (board *Board) Steps(scope string) []*Part {
	return slices.DeleteFunc(slices.Clone(board.In(scope).Parts), func(each *Part) bool { return each.Kind != Step || !each.Stands() })
}

// Understood takes what the agent says a job means. It is to be agreed to
// again when it isn't what was agreed.
func (board *Board) Understood(id string, meaning string) {
	found := board.Find(id)
	if found == nil || meaning == "" || SameWords(found.Meaning, meaning) {
		return
	}
	found.Meaning, found.Agreed = meaning, false
}

// SameWords says two texts differ in spacing at most.
func SameWords(first string, second string) bool {
	return slices.Equal(strings.Fields(first), strings.Fields(second))
}

// ForSpec are what the user settled about a job that the spec hasn't got: in
// its plan, and in the review of the work.
func (board *Board) ForSpec(id string) []*Part {
	taken := map[string]bool{}
	for _, each := range board.Parts {
		taken[each.From] = true
	}
	var found []*Part
	for _, each := range board.Parts {
		if each.Scope != id && each.Scope != Review(id) || taken[each.ID] || each.Proposal != nil || each.Rail != nil {
			continue
		}
		if each.State == Answered || each.State == Accepted && (each.Kind == Decision || each.Kind == Step) {
			found = append(found, each)
		}
	}
	return found
}

// TakeIn puts parts of a job in the spec, settled as they are there.
func (board *Board) TakeIn(ids []string, source string) {
	for _, id := range ids {
		found := board.Find(id)
		if found == nil {
			continue
		}
		taken := Part{
			Kind: found.Kind, Topic: found.Topic, Title: found.Title, Body: found.Body, Why: found.Why, Affects: found.Affects, Choices: slices.Clone(found.Choices),
			State: found.State, Outcome: found.Outcome, When: found.When, Concluded: slices.Clone(found.Concluded), Source: source, From: id,
		}
		taken.fit("")
		board.mark(board.insert(len(board.Parts), taken).ID)
	}
}

// DecidedIn are the questions and choices of a scope that the user settled, as
// far as they aren't replaced.
func (board *Board) DecidedIn(scope string) []*Part {
	return slices.DeleteFunc(slices.Clone(board.In(scope).Parts), func(each *Part) bool {
		return each.Kind != Question && each.Kind != Decision || !each.Settled() || each.Replaced()
	})
}

// Rethink opens something a job's plan rests on again. The steps go: they
// followed from how it was settled.
func (board *Board) Rethink(id string) error {
	found := board.Find(id)
	if found == nil {
		return ErrNotAllowed
	}
	scope := found.Scope
	follows := found.Rail == nil || found.State != Accepted // a crossing allowed changed no step
	if err := board.Reopen(id); err != nil {
		return err
	}
	if follows {
		board.Remove(func(each *Part) bool { return each.Scope == scope && each.Kind == Step })
	}
	return nil
}
