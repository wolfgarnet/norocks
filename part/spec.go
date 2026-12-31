package part

import (
	"slices"
	"strings"
)

// generalTopic holds the requirements that name no topic.
const generalTopic = "General"

// Spec is the spec as Markdown: only what the product manager accepted,
// answered or wrote.
func (board *Board) Spec(title string) string {
	var out strings.Builder
	out.WriteString("# " + oneLine(title) + "\n")
	settled(&out, board.In("").Parts)
	if plan := board.Plan(); plan != "" {
		out.WriteString("\n## Iterations\n\n" + plan)
	}
	return out.String()
}

// PlanOf is an iteration's plan as Markdown, as far as it is settled.
func (board *Board) PlanOf(id string) string {
	var out strings.Builder
	out.WriteString("# " + oneLine(board.ScopeName(id)) + "\n")
	if found := board.Find(id); found != nil && found.Body != "" {
		out.WriteString("\n" + oneLine(found.Body) + "\n")
	}
	settled(&out, board.In(id).Parts)
	return out.String()
}

// stepsTopic is the heading of a plan's steps.
const stepsTopic = "What is done"

// settled writes what was accepted and answered of some parts, by heading.
func settled(out *strings.Builder, parts []*Part) {
	var topics []string
	byTopic := map[string][]string{}
	var answers, decisions, risks []string
	for _, part := range parts {
		switch {
		case (part.Kind == Requirement || part.Kind == Step) && part.State == Accepted:
			topic := part.Topic
			if part.Kind == Step {
				topic = stepsTopic
			}
			if topic == "" {
				topic = generalTopic
			}
			if !slices.Contains(topics, topic) {
				topics = append(topics, topic)
			}
			byTopic[topic] = append(byTopic[topic], item(part.Title, part.Body)+concluded(part))
		case part.Kind == Question && part.State == Answered:
			answers = append(answers, item("**"+oneLine(part.Title)+"**", part.Outcome)+concluded(part))
		case part.Rail != nil:
			if part.Decided() {
				decisions = append(decisions, item("**"+oneLine(part.Crossed())+"**", ""))
			}
		case part.Kind == Decision && part.State == Accepted:
			why := part.Why
			if part.Outcome != part.Title {
				// The reason was for what the agent proposed instead.
				why = "Chosen over: " + part.Title
			}
			decisions = append(decisions, item("**"+oneLine(part.Outcome)+"**", why)+concluded(part))
		case part.Kind == Risk && part.State == Accepted:
			risks = append(risks, item(part.Title, part.Body)+concluded(part))
		}
	}
	for _, topic := range topics {
		section(out, topic, byTopic[topic])
	}
	section(out, "Answers", answers)
	section(out, "Decisions", decisions)
	section(out, "Known risks", risks)
}

// concluded is what was concluded about a part, as a list under it.
func concluded(part *Part) string {
	lines := ""
	for _, each := range part.Concluded {
		lines += "\n  - " + oneLine(each)
	}
	return lines
}

func section(out *strings.Builder, heading string, items []string) {
	if len(items) == 0 {
		return
	}
	out.WriteString("\n## " + heading + "\n\n" + strings.Join(items, "\n") + "\n")
}

// item is a list item: a line, and more about it after a colon.
func item(line string, more string) string {
	line = oneLine(line)
	if more = oneLine(more); more == "" {
		return "- " + line
	}
	return "- " + strings.TrimRight(line, ".") + ": " + more
}

// oneLine keeps written text inside its list item or heading.
func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }
