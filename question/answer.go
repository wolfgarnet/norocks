package question

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// Section is one matter of an answer.
type Section struct {
	Title string `json:"title"`
	// Body is Markdown.
	Body string `json:"body"`
	// Part is the ID of the part made of it in the spec, if one was.
	Part string `json:"part,omitempty"`
}

// Turn is something asked and what came back; no sections, no reply yet.
type Turn struct {
	Asked    string    `json:"asked"`
	Sections []Section `json:"sections,omitempty"`
	// FollowUps are what the agent suggests asking next.
	FollowUps []string `json:"follow_ups,omitempty"`
}

// Answer is a question asked from a template, and all that followed. It
// keeps what it needs of the template, which may change or go.
type Answer struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Instructions string    `json:"instructions,omitempty"`
	FollowUps    []string  `json:"follow_ups,omitempty"`
	Asked        time.Time `json:"asked"`
	Turns        []Turn    `json:"turns"`
}

// Ask begins an answer: what was written in a template's box.
func Ask(answers []*Answer, template *Template, input string, now time.Time) *Answer {
	last := 0
	for _, each := range answers {
		if number, err := strconv.Atoi(strings.TrimPrefix(each.ID, idPrefix)); err == nil {
			last = max(last, number)
		}
	}
	return &Answer{
		ID: idPrefix + strconv.Itoa(last+1), Title: template.Name(), Instructions: template.Instructions,
		FollowUps: slices.Clone(template.FollowUps), Asked: now, Turns: []Turn{{Asked: strings.TrimSpace(input)}},
	}
}

const idPrefix = "answer-"

// Last is the turn asked last.
func (answer *Answer) Last() *Turn { return &answer.Turns[len(answer.Turns)-1] }

// Waiting says the last turn has no reply.
func (answer *Answer) Waiting() bool { return len(answer.Last().Sections) == 0 }

// Next are what is natural to ask now: the template's follow-ups, then the
// agent's, without those asked.
func (answer *Answer) Next() []string {
	seen := map[string]bool{}
	for _, turn := range answer.Turns {
		seen[key(turn.Asked)] = true
	}
	var next []string
	for _, each := range slices.Concat(answer.FollowUps, answer.Last().FollowUps) {
		if key(each) == "" || seen[key(each)] {
			continue
		}
		seen[key(each)] = true
		next = append(next, strings.TrimSpace(each))
	}
	return next
}

func key(text string) string { return strings.ToLower(strings.TrimSpace(text)) }
