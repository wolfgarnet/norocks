package part

import "slices"

// Kept is a job's plan as it was before another took its place.
type Kept struct {
	Asked   string `json:"asked,omitempty"`
	Meaning string `json:"meaning,omitempty"`
	Agreed  bool   `json:"agreed,omitempty"`
	Aim     Aim    `json:"aim,omitzero"`
	Parts   []Part `json:"parts"`
}

// Keep is a job's plan as it is now.
func (board *Board) Keep(id string) *Kept {
	job := board.Find(id)
	if job == nil {
		return nil
	}
	kept := &Kept{Asked: job.Body, Meaning: job.Meaning, Agreed: job.Agreed, Aim: job.Aim}
	for _, each := range board.Parts {
		if each.Scope == id {
			kept.Parts = append(kept.Parts, each.copied())
		}
	}
	return kept
}

// PutBack puts a plan kept in place of the one there is.
func (board *Board) PutBack(id string, kept *Kept) {
	job := board.Find(id)
	if job == nil {
		return
	}
	board.remove(func(each *Part) bool { return each.Scope == id })
	job.Body, job.Meaning, job.Agreed, job.Aim = kept.Asked, kept.Meaning, kept.Agreed, kept.Aim
	for _, each := range kept.Parts {
		board.insert(len(board.Parts), each.copied())
	}
	board.Told(id)
}

// Loses says parts leave out a step of a job's plan, or say it otherwise.
func (board *Board) Loses(id string, parts []Part) bool {
	return slices.ContainsFunc(board.Steps(id), func(step *Part) bool {
		return !slices.ContainsFunc(parts, func(each Part) bool { return each.Kind == Step && SameWords(each.Title, step.Title) })
	})
}

// Steps are how many steps the plan has, and how many of them were accepted.
func (kept *Kept) Steps() (int, int) {
	steps, accepted := 0, 0
	for _, each := range kept.Parts {
		if each.Kind != Step || !each.Stands() {
			continue
		}
		if steps++; each.State == Accepted {
			accepted++
		}
	}
	return steps, accepted
}

// copied has lists of its own where the board changes them in place.
func (part Part) copied() Part {
	part.Links, part.Unlinked = slices.Clone(part.Links), slices.Clone(part.Unlinked)
	return part
}
