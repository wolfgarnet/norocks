package part

import "slices"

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
