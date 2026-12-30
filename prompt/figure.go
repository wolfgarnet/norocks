package prompt

import (
	"encoding/json"
	"strings"

	"github.com/wolfgarnet/productmanager/part"
)

// The most letters of the texts in a figure.
const (
	figureName = 60
	figureNote = 50
)

// figureRules are when a figure is of use, and how it stays honest.
const figureRules = `

A question, decision, risk, note, section or reply in a conversation can have a "figure", which the window draws beside the words:
- Give one where it is seen quicker than read: choices or ways of doing something next to each other, amounts to compare, something close to a limit, what happens in which order. A plain fact has none, and a reply seldom needs more than two. When they ask for a chart, a graph or a picture of something, or to be shown it, give one. You can't give photos or other images. Never draw one with characters, in a code block or otherwise: it can't be read here. The words must say all of it without the figure.
- "shape" is bars (amounts, with a "limit" if there is one), pictograms (1 to 12 of something, each drawn as an icon), flow (2 to 6 things that happen in order), flowchart (3 to 12 steps where what happens depends on something) or levels (1 little, 2 some, 3 much, for what can't be counted).
- "basis" is where the numbers are from: counted or worked_out, with "from" saying in what or from what in a few words, or example for made-up ones that only show the idea. Never give a number you guessed: only levels may be an estimate.
- When it compares the choices, every row has a "choice", and every choice is there with the same things about it: 1 is the first. For a decision 1 is what you propose, and 2 the first of "choices". A section, risk, note or reply that compares ways of doing something names them in "options" first, and "choice" is their place there; a question or a decision has its own and leaves "options" out. Levels are always for choices or options. Draw no choice better than it is.
- In a flowchart the first row is where it begins, and "next" says where each leads, by its place: 1 is the first. A step with more than one way on is a question, as "Is it signed in?", with "when" on each way: "Yes", "No". Where all of the ways are taken, none has "when". A way may lead back. The last steps have no "next". Use it for how something is decided, what can go wrong and what then, and what someone goes through; use flow when nothing depends on anything.
- "name" is 1 to 5 words. In levels it is what is compared, the same for each choice, as "Hard to change later".`

const figureProperty = `"figure": {"type": "object", "additionalProperties": false, "required": ["shape", "rows"], "properties": {
      "shape": {"type": "string", "enum": ["bars", "pictograms", "flow", "flowchart", "levels"]},
      "title": {"type": "string", "description": "What it shows, in a few words"},
      "unit": {"type": "string", "description": "What is counted, as Pictures of 512 by 512 pixels"},
      "basis": {"type": "string", "enum": ["counted", "worked_out", "example", "estimate"]},
      "from": {"type": "string"},
      "options": {"type": "array", "items": {"type": "string"}, "description": "What is compared, 2 to 5 short names. Not for a question or a decision"},
      "limit": {"type": "object", "additionalProperties": false, "required": ["name", "value"], "properties": {"name": {"type": "string"}, "value": {"type": "number"}}},
      "rows": {"type": "array", "items": {"type": "object", "additionalProperties": false, "properties": {
        "name": {"type": "string"},
        "choice": {"type": "integer"},
        "value": {"type": "number", "description": "The amount, how many, or the level"},
        "near": {"type": "string", "enum": ["about", "over", "under"], "description": "When the value isn't exact"},
        "icon": {"type": "string", "description": "For pictograms and flow, one of: `

// figureSchema is a figure's shape in a reply.
var figureSchema = figureProperty + strings.Join(part.Icons, ", ") + `"},
        "note": {"type": "string", "description": "A few words more, for pictograms, flow and flowchart"},
        "next": {"type": "array", "description": "Flowchart only", "items": {"type": "object", "additionalProperties": false, "required": ["to"], "properties": {
          "to": {"type": "integer", "description": "The place of the row it leads to, 1 is the first"},
          "when": {"type": "string", "description": "1 to 4 words"}}}}}}}}}`

// readFigure reads a figure; nil for one that can't be drawn as it is. The
// words say it all, so the reply is good without it. options is how many
// choices there are, and names says the figure can name what it compares.
func readFigure(written json.RawMessage, options int, names bool) *part.Figure {
	var made *part.Figure
	if len(written) == 0 || json.Unmarshal(written, &made) != nil || made == nil {
		return nil
	}
	made.Title, made.Unit, made.From = brief(made.Title, figureName), brief(made.Unit, figureName), brief(made.From, figureName)
	if !names {
		made.Options = nil
	}
	for index := range made.Options {
		made.Options[index] = brief(made.Options[index], figureName)
	}
	if made.Limit != nil {
		made.Limit.Name = brief(made.Limit.Name, figureName)
	}
	for index := range made.Rows {
		row := &made.Rows[index]
		row.Name, row.Note, row.Icon = brief(row.Name, figureName), brief(row.Note, figureNote), part.IconNamed(row.Icon)
		if row.Near != "about" && row.Near != "over" && row.Near != "under" {
			row.Near = ""
		}
		for place := range row.Next {
			row.Next[place].When = brief(row.Next[place].When, figureNote)
		}
	}
	if !made.Fits(options) {
		return nil
	}
	return made
}
