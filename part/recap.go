package part

import (
	"fmt"
	"strings"
)

// Recap is what is agreed and what is still needed, as Markdown.
func (board *Board) Recap() string {
	var agreed, needed, waiting, ruled []string
	for _, part := range board.Parts {
		line := oneLine(part.Title)
		switch {
		case part.Proposal != nil:
			needed = append(needed, "- **A change** to use or refuse: "+line)
		case part.Kind == Note || part.Replaced():
		case part.State == Open:
			needed = append(needed, "- **"+part.Kind.String()+":** "+line)
		case part.State == Objected:
			waiting = append(waiting, "- "+line+"  \n  You objected: "+oneLine(part.Outcome))
		case part.State == Dropped:
			ruled = append(ruled, "- "+line)
		case part.Kind == Question:
			agreed = append(agreed, item(line, part.Outcome))
		case part.Kind == Decision:
			agreed = append(agreed, "- "+oneLine(part.Outcome))
		case part.Kind == Risk:
			agreed = append(agreed, "- Known risk: "+line)
		default:
			agreed = append(agreed, "- "+line)
		}
	}
	var out strings.Builder
	list := func(heading string, items []string, none string) {
		if len(items) == 0 && none == "" {
			return
		}
		if len(items) == 0 {
			items = []string{none}
		}
		out.WriteString("## " + heading + "\n\n" + strings.Join(items, "\n") + "\n\n")
	}
	list(fmt.Sprintf("Needed from you · %d", len(needed)), needed, "Nothing: every part is settled.")
	list(fmt.Sprintf("With the agent · %d", len(waiting)), waiting, "")
	list(fmt.Sprintf("Agreed · %d", len(agreed)), agreed, "Nothing yet.")
	list(fmt.Sprintf("Ruled out · %d", len(ruled)), ruled, "")
	if unsent := board.Unsent(); unsent > 0 {
		out.WriteString(fmt.Sprintf("Settled or changed since the last round, and not sent yet: %d.\n", unsent))
	}
	return strings.TrimSpace(out.String()) + "\n"
}

// Acceptable says the part can be accepted as it is presented: it waits for
// the product manager, and asks for no answer.
func (part *Part) Acceptable() bool { return part.State == Open && part.Allows(Accept) }

// AcceptAll accepts those of the parts that still can be, and says how many.
func (board *Board) AcceptAll(ids []string) (int, error) {
	count := 0
	for _, id := range ids {
		if found := board.Find(id); found == nil || !found.Acceptable() {
			continue
		}
		if err := board.Accept(id); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}
