package prompt

import (
	"encoding/json"
	"path"
	"strings"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/part"
)

// spotNote is the most letters of what is said of a spot.
const spotNote = 500

// spotRules are when code is shown, and how it can be found again.
const spotRules = `

A step, decision, risk, note or section can have "code": places in the code there is now, which the window shows one after another, each with your note under its lines:
- Give them when seeing the code says where something happens, what a step changes or why something is a problem: 1 to 5 places, in the order they are best read. What isn't about code has none, and new files have no place yet. The words must say all of it without them.
- "note" says in one to three plain sentences what the lines do today, and what is to be different or what to notice. The reader may not read code.
- "first_line" and "text" are the lines just as the file has them, from having read it: 1 to 30 whole lines, as few as show it, without the line numbers. They are how the place is found again: one that isn't there word for word can't be shown. Never write them from memory.
- "instead" is what those lines would become, whole. Give it only where a few lines say a change better than words do. It is shown as a suggestion, and nothing is changed by it.`

// spotSchema is its shape in a reply.
const spotSchema = `"code": {"type": "array", "items": {"type": "object", "additionalProperties": false, "required": ["file", "first_line", "text", "note"], "properties": {
      "file": {"type": "string", "description": "The path from your working folder"},
      "first_line": {"type": "integer"},
      "text": {"type": "string", "description": "The lines, as the file has them"},
      "note": {"type": "string"},
      "instead": {"type": "string", "description": "The lines as they would be, \"\" when they would go. Left out for no suggestion"}}}}`

// readSpots reads the code named. One that can't be looked for is left out,
// and so is a file kept from the agent: the words say it all.
func readSpots(written json.RawMessage) []part.Spot {
	var given []part.Spot
	if len(written) == 0 || json.Unmarshal(written, &given) != nil {
		return nil
	}
	plain := func(text string) string {
		return strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	}
	var made []part.Spot
	for _, each := range given {
		if each.File == "" || agent.Unread(each.File) {
			continue
		}
		each.File = path.Clean(each.File)
		each.Text, each.Note = plain(each.Text), strings.Join(strings.Fields(each.Note), " ")
		if letters := []rune(each.Note); len(letters) > spotNote {
			each.Note = strings.TrimSpace(string(letters[:spotNote-1])) + "…"
		}
		if each.Instead != nil {
			instead := plain(*each.Instead)
			if each.Instead = &instead; instead == each.Text {
				each.Instead = nil
			}
		}
		made = append(made, each)
	}
	return part.Spots(made)
}
