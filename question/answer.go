package question

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
)

// Section is one matter of an answer.
type Section struct {
	Title string `json:"title"`
	// Body is Markdown.
	Body string `json:"body"`
	// Figure says some of it as a chart; nil for none.
	Figure *part.Figure `json:"figure,omitempty"`
	// Code is the code it is about, to be shown with what is said of it.
	Code []part.Spot `json:"code,omitempty"`
	// Sketch is a way on with an idea as a screen; nil for none.
	Sketch *part.Sketch `json:"sketch,omitempty"`
	// Part is the ID of the part made of it in the spec, if one was.
	Part string `json:"part,omitempty"`
	// Thread is what was said about it, Earlier what it said before a
	// conclusion took its place, and Under conclusions of their own.
	Thread  []part.Exchange `json:"thread,omitempty"`
	Earlier []part.Version  `json:"earlier,omitempty"`
	Under   []Section       `json:"under,omitempty"`
	// Way says it is a way on with an idea, and what the user makes of it; nil in
	// any other answer.
	Way *Way `json:"way,omitempty"`
}

// Rewrite has the section say what was concluded about it.
func (section *Section) Rewrite(title string, body string) {
	section.Earlier = append(section.Earlier, part.Version{Title: section.Title, Body: section.Body, Figure: section.Figure, Code: section.Code, Sketch: section.Sketch})
	section.Title, section.Body, section.Figure, section.Code, section.Sketch = title, body, nil, nil, nil
}

// PutBack has it say what it said before.
func (section *Section) PutBack() {
	if count := len(section.Earlier); count > 0 {
		before := section.Earlier[count-1]
		section.Title, section.Body, section.Figure, section.Code, section.Sketch = before.Title, before.Body, before.Figure, before.Code, before.Sketch
		section.Earlier = section.Earlier[:count-1]
	}
}

// Section is the one at a path: the turn, its place there, then places
// under it. Nil when there is none.
func (answer *Answer) Section(path ...int) *Section {
	if len(path) < 2 || path[0] < 0 || path[0] >= len(answer.Turns) {
		return nil
	}
	sections := answer.Turns[path[0]].Sections
	var found *Section
	for _, place := range path[1:] {
		if place < 0 || place >= len(sections) {
			return nil
		}
		found = &sections[place]
		sections = found.Under
	}
	return found
}

// Turn is something asked and what came back; no sections, no reply yet.
type Turn struct {
	Asked    string    `json:"asked"`
	Sections []Section `json:"sections,omitempty"`
	// FollowUps are what the agent suggests asking next.
	FollowUps []string `json:"follow_ups,omitempty"`
	// Work says that what came back is something to do, in the plan of the
	// answer's job.
	Work bool `json:"work,omitempty"`
	// Cards are the parts that came of it, Plan what was said beside them, and
	// When it was asked.
	Cards []string `json:"cards,omitempty"`
	Plan  string   `json:"plan,omitempty"`
	// Gist is what the agent took the idea to be, for a turn of one.
	Gist string `json:"gist,omitempty"`
	// Reply is what the agent said to the user then, as Markdown, and Mode how it took
	// part.
	Reply string `json:"reply,omitempty"`
	Mode  Mode   `json:"mode,omitempty"`
	// Walk is an example of an idea told step by step; nil for none.
	Walk *Walk `json:"walk,omitempty"`
	// Path is the path of an idea it is on.
	Path int       `json:"path,omitempty"`
	When time.Time `json:"when,omitzero"`
	// Did is what the agent looked at for it, in order.
	Did []material.Look `json:"did,omitempty"`
	// Led is the answer it became, as a piece of work of its own, and Same
	// says the user wants it as part of the work there was.
	Led  string `json:"led,omitempty"`
	Same bool   `json:"same,omitempty"`
	// Before is the plan it took the place of; with Newer, the one that had
	// taken its place, once that plan was brought back.
	Before *part.Kept `json:"before,omitempty"`
	Newer  bool       `json:"newer,omitempty"`
}

// Held is work the agent takes to be another than the one under way, until the
// user has said which it is.
type Held struct {
	Title   string      `json:"title"`
	Meaning string      `json:"meaning,omitempty"`
	Large   bool        `json:"large,omitempty"`
	Aim     part.Aim    `json:"aim,omitzero"`
	Parts   []part.Part `json:"parts"`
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
	// About is the code it was asked about, nil for none, and Makes what
	// was to come of the first turn.
	About *Place `json:"about,omitempty"`
	Makes Making `json:"makes,omitempty"`
	// Goes is what goes with it, and with what is asked after it.
	Goes material.Choice `json:"goes,omitzero"`
	// Free says it was written in the user's own words, from no template:
	// what comes back may be an answer or work. Named says the user gave the
	// title.
	Free bool `json:"free,omitempty"`
	// Idea says it is an idea that is explored: what comes back are ways on.
	Idea bool `json:"idea,omitempty"`
	// Listens says the agent is only to listen and ask, for now.
	Listens bool `json:"listens,omitempty"`
	// Paths are the directions and sides of an idea that are explored apart, and At
	// the one the user is on.
	Paths []*Path `json:"paths,omitempty"`
	At    int     `json:"at,omitempty"`
	// Views are an idea seen another way, the oldest first.
	Views []*View `json:"views,omitempty"`
	// ToSpec is when an idea was last taken into the spec, and Paper says it is a
	// document; nil for no document.
	ToSpec time.Time `json:"to_spec,omitzero"`
	Paper  *Paper    `json:"paper,omitempty"`
	Named  bool      `json:"named,omitempty"`
	// Jobs are the parts of the board that came of it as work, the last the
	// one under way, and Large says that one is too much for one go.
	Jobs  []string `json:"jobs,omitempty"`
	Large bool     `json:"large,omitempty"`
	// From is the answer it came of, when it was asked for there, and Held
	// what came back to its last turn, while the user is asked whose it is.
	From string `json:"from,omitempty"`
	// Step is the step of a spec it goes on with; nil for none.
	Step *Step `json:"step,omitempty"`
	// Kit is the ID of the kit an idea is designed with, "" for none.
	Kit string `json:"kit,omitempty"`
	// Component is the number of the application's component it is about, 0 for none.
	Component int   `json:"component,omitempty"`
	Held      *Held `json:"held,omitempty"`
	// Aim is what the user says it is about, over what its plan says; nil for
	// nothing. Asides are what came up beside that.
	Aim    *part.Aim `json:"aim,omitempty"`
	Asides []*Aside  `json:"asides,omitempty"`
	// Looked is what the agent looked at by itself for it.
	Looked material.Looks `json:"looked,omitempty"`
	// Discarded says the user is done with it: it is kept, and not shown among
	// what can be continued.
	Discarded bool `json:"discarded,omitempty"`
	// Changed is when something last came of it.
	Changed time.Time `json:"changed,omitzero"`
}

// Step is a step of a spec in the application's folder.
type Step struct {
	Spec  string `json:"spec"`
	Title string `json:"title"`
	// Line is the one with its box to tick, as it was; "" for none.
	Line string `json:"line,omitempty"`
}

// Job is the work under way, "" for none.
func (answer *Answer) Job() string {
	if len(answer.Jobs) == 0 {
		return ""
	}
	return answer.Jobs[len(answer.Jobs)-1]
}

// Responds says what is asked last may be answered with work: anything but
// the first question from a template.
func (answer *Answer) Responds() bool {
	return !answer.Idea && answer.Paper == nil && !answer.MakesParts() && (answer.Free || len(answer.Turns) > 1)
}

// Touched is the last time something came of it, or else when it was asked.
func (answer *Answer) Touched() time.Time {
	if answer.Changed.After(answer.Asked) {
		return answer.Changed
	}
	return answer.Asked
}

// Markdown is all that was asked and answered.
func (answer *Answer) Markdown() string {
	if answer.Idea {
		return answer.ideaMarkdown()
	}
	var out strings.Builder
	out.WriteString("# " + answer.Title + "\n")
	if answer.About != nil {
		out.WriteString("\nAbout " + answer.About.String() + "\n")
	}
	var write func(sections []Section, level string)
	write = func(sections []Section, level string) {
		for _, each := range sections {
			out.WriteString("\n" + level + " " + each.Title + "\n\n" + each.Body + "\n")
			write(each.Under, level+"#")
		}
	}
	for _, turn := range answer.Turns {
		out.WriteString("\nAsked: " + turn.Asked + "\n")
		write(turn.Sections, "##")
	}
	return out.String()
}

// MakesParts says the last turn brings parts for the spec: only the first
// does, what follows it are answers.
func (answer *Answer) MakesParts() bool { return answer.Makes != Answers && len(answer.Turns) == 1 }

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
		FollowUps: slices.Clone(template.FollowUps), Asked: now, Turns: []Turn{{Asked: strings.TrimSpace(input), When: now}},
	}
}

const idPrefix = "answer-"

// Last is the turn asked last.
func (answer *Answer) Last() *Turn { return &answer.Turns[len(answer.Turns)-1] }

// Waiting says the last turn has no reply.
func (answer *Answer) Waiting() bool {
	last := answer.Last()
	return len(last.Sections) == 0 && last.Reply == "" && !last.Work && last.Led == ""
}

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
