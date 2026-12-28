package prompt

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

// code is the code something is asked about, as the agent reads it.
type code struct {
	Where string `json:"where"`
	File  string `json:"file,omitempty"`
	First int    `json:"first_line,omitempty"`
	Last  int    `json:"last_line,omitempty"`
	Name  string `json:"name,omitempty"`
	Text  string `json:"text_when_asked,omitempty"`
}

func codeOf(place *question.Place) *code {
	if place == nil {
		return nil
	}
	return &code{Where: place.String(), File: place.File, First: place.First, Last: place.Last, Name: place.Name, Text: place.Text}
}

const madeSchema = `{"type": "object", "additionalProperties": false, "required": ["parts"], "properties": {
  "parts": {"type": "array", "items": ` + partSchema + `},
  "answer": {"type": "string", "description": "Why there are no parts, when there are none"}}}`

// making is what is asked for, by what is to come of it.
var making = map[question.Making]string{
	question.Changes: `
Reply with the changes to the code you would propose, as 1 to 6 parts, the one worth most first. Each is a decision about one change that can be made on its own:
- "title" says what to change, as a statement that names the code.
- "body" says how, in one to three sentences.
- "why" says what is better for it, in plain words.
- "affects" names the files and functions touched, and what a user may notice.
- "choices" are the real alternatives, leaving it as it is among them.
Nothing is changed now: what the product manager accepts is built later. Look at what uses the code before you propose. If something must be known first, make it a question. If nothing is worth changing, reply with no parts and say so in "answer".
`,
	question.Requirements: `
Reply with what the code does today as the parts of a spec, about 3 to 14 of them:
- Requirements say what it does, not how: a statement a product manager can say yes or no to. Give each a topic, reusing the topics of the parts there are.
- What the code does that may not be meant is a question. What looks like a mistake is a risk. Say in "body" where you saw it.
- Add nothing the code doesn't do. If there is nothing to say, reply with no parts and say so in "answer".
`,
}

// FromCode asks for parts that come of code: changes to it, or what it does.
func FromCode(project Project, answer *question.Answer) agent.Request {
	data, err := json.MarshalIndent(struct {
		Kind  string `json:"asked_for"`
		Asked string `json:"in_the_product_managers_words"`
		How   string `json:"how_to_go_about_it,omitempty"`
		Code  *code  `json:"about_this_code"`
	}{answer.Title, answer.Last().Asked, strings.TrimSpace(answer.Instructions), codeOf(answer.About)}, "", " ")
	if err != nil {
		// Strings of our own: it can't fail.
		panic(fmt.Errorf("writing a question about code for the agent: %w", err))
	}
	return reading(agent.Request{System: system, Schema: madeSchema, Prompt: project.write() + `
The product manager is reading the application's code, and asks for something about the code named below. Keep to that code. Don't repeat parts there are, and never bring back what is ruled out.

<request>
` + string(data) + "\n</request>\n" + making[answer.Makes]}, project.Folder)
}

// ReadFromCode reads the parts, or why there are none.
func ReadFromCode(done agent.Event) ([]part.Part, string, error) {
	reply, err := ReadRound(done, nil)
	if err != nil {
		return nil, "", err
	}
	if len(reply.Parts) > 0 {
		return reply.Parts, "", nil
	}
	read, err := decode(done)
	if err != nil || strings.TrimSpace(read.Answer) == "" {
		return nil, "", ErrNoAnswer
	}
	return nil, strings.TrimSpace(read.Answer), nil
}
