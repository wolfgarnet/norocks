package part

import "strings"

// reviewPrefix begins the scope of what is found in an iteration's work.
const reviewPrefix = "review:"

// Review is the scope of what is found in the work on an iteration, beside
// its plan.
func Review(id string) string { return reviewPrefix + id }

// Reviewed is the iteration a scope is the review of; false for any other
// scope.
func Reviewed(scope string) (string, bool) { return strings.CutPrefix(scope, reviewPrefix) }

// demands says that how the part was settled asks for the work to be
// different from what it is.
func (part *Part) demands() bool {
	switch {
	case part.Replaced() || part.Proposal != nil:
		return false
	case part.State == Objected || part.State == Answered || len(part.Concluded) > 0:
		return true
	case part.Kind == Decision:
		return part.State == Dropped || part.State == Accepted && part.Outcome != part.Title
	}
	return false
}

// ToCarryOut are the parts of a scope that ask for the work to be different,
// and that the agent hasn't been told of. Those objected to are among them
// also when told, if again says so.
func (board *Board) ToCarryOut(scope string, again bool) []*Part {
	var found []*Part
	for _, each := range board.Parts {
		if each.Scope == scope && each.demands() && (board.unsent[each.ID] || again && each.State == Objected) {
			found = append(found, each)
		}
	}
	return found
}

// Remove takes parts away, with all that came of them.
func (board *Board) Remove(goes func(each *Part) bool) { board.remove(goes) }

// Decided is what was settled in a scope, as Markdown.
func (board *Board) Decided(scope string) string {
	var out strings.Builder
	settled(&out, board.In(scope).Parts)
	return out.String()
}
