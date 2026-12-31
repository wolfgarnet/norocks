package part

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Entry is something decided.
type Entry struct {
	ID string
	// Decided is what was chosen, and About the question or the proposal it
	// settled, when that says more.
	Decided string
	About   string
	// Instead are the alternatives that were turned down.
	Instead []string
	Why     string
	// By says who proposed it and who chose.
	By string
	// Source is the question it came from, "" for the spec's own rounds.
	Source string
	When   time.Time
	// Out says it was ruled out.
	Out bool
	// Scope is where it was decided.
	Scope string
	// Under are the parts that came of it, which go when it is reopened.
	Under []*Part
}

// Log is every decision made, in the order they were made: decisions
// accepted, changed or ruled out, and questions answered.
func (board *Board) Log() []Entry {
	var entries []Entry
	for _, part := range board.Parts {
		entry := Entry{ID: part.ID, Decided: part.Outcome, About: part.Title, Why: part.Why, Source: part.Source, When: part.When, Scope: part.Scope}
		switch {
		case part.Rail != nil && part.Kind == Decision && part.Decided():
			entry.Decided, entry.About = part.Crossed(), ""
			switch {
			case part.State == Dropped:
				entry.By = "You kept it"
			case part.Rail.Now != "":
				entry.By = "You changed it"
			default:
				entry.By = "You allowed it"
			}
		case part.Kind == Decision && part.State == Accepted:
			entry.By = "The agent proposed it, you accepted it"
			if part.Outcome != part.Title {
				entry.By, entry.Why = "You chose it over what the agent proposed", ""
				entry.Instead = append(entry.Instead, part.Title)
			} else {
				entry.About = ""
			}
		case part.Kind == Decision && part.State == Dropped:
			entry.Decided, entry.About, entry.Out = part.Title, "", true
			entry.By = "The agent proposed it, you ruled it out"
		case part.Kind == Question && part.State == Answered:
			entry.By = "You answered it"
			if slices.Contains(part.Choices, part.Outcome) {
				entry.By = "You picked it among the agent's answers"
			}
		default:
			continue
		}
		for _, choice := range part.Choices {
			if choice != part.Outcome && !entry.Out {
				entry.Instead = append(entry.Instead, choice)
			}
		}
		entry.Under = board.Under(part.ID)
		entries = append(entries, entry)
	}
	slices.SortStableFunc(entries, func(first Entry, second Entry) int { return first.When.Compare(second.When) })
	return entries
}

// Under are the parts that came of a part, by dividing it or proposing an
// answer, and what came of those.
func (board *Board) Under(id string) []*Part {
	var found []*Part
	for _, each := range board.Parts {
		if each.Parent == id {
			found = append(append(found, each), board.Under(each.ID)...)
		}
	}
	return found
}

// LeftOpen are the parts not settled.
func (board *Board) LeftOpen() []*Part {
	var open []*Part
	for _, each := range board.Parts {
		if !each.Settled() {
			open = append(open, each)
		}
	}
	return open
}

// Document is the spec as it is written to a repository: with what was left
// open, and the decision log.
func (board *Board) Document(title string) string {
	heading, body, _ := strings.Cut(board.Spec(title), "\n")
	open := board.In("").LeftOpen()
	status := "Every question and decision is settled."
	if len(open) > 0 {
		status = fmt.Sprintf("Written with %d still open: see Left open.", len(open))
	}
	var out strings.Builder
	out.WriteString(heading + "\n\n**Status:** " + status + "\n" + body)

	var left []string
	for _, each := range open {
		about := each.Kind.String()
		switch {
		case each.Proposal != nil:
			about = "A change to consider"
		case each.State == Objected:
			about += ", objected to"
		}
		left = append(left, item("**"+about+":** "+oneLine(each.Title), ""))
	}
	section(&out, "Left open", left)

	entries := board.Log()
	if len(entries) == 0 {
		return out.String()
	}
	out.WriteString("\n## Decision log\n\n| When | Where | Decided | About | Instead of | Who |\n|---|---|---|---|---|---|\n")
	for _, each := range entries {
		when, decided := "", each.Decided
		if !each.When.IsZero() {
			when = each.When.Local().Format(time.DateOnly)
		}
		if each.Out {
			decided = "Ruled out: " + decided
		}
		cells := []string{when, board.ScopeName(each.Scope), decided, each.About, strings.Join(each.Instead, "; "), strings.ReplaceAll(strings.ReplaceAll(each.By, "You", "The product manager"), "you", "the product manager")}
		for index, cell := range cells {
			cells[index] = strings.ReplaceAll(strings.ReplaceAll(oneLine(cell), `\`, `\\`), "|", `\|`)
		}
		out.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}
	return out.String()
}
