package prompt

import (
	"strings"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/question"
)

const walkMode = `They want to be walked through it: one example, told from its beginning to its end as it would happen, to see whether the idea holds. This is how they find out what they haven't thought of, so what matters most is that you never cover up a gap.
- Put it in "walk". "title" says which example it is, as "One turn with three players". Take the one they name; else the most ordinary one, small but whole: for a game one turn of one player, for a screen one thing someone gets done.
- "steps" are 4 to 12 things that happen, in order, one sentence each. Be concrete: give people names, say what is rolled, drawn, pressed or chosen, and what it comes to. Work numbers out, and check them.
- Every step has "rests", with "by": "agreed" when something in "agreed" says it happens so, and "by" is the title of that word for word. "written" when they wrote it themselves, and "by" is their words, copied. "follows" when nothing new is needed: it follows from the steps before, and "by" is "". "assumed" when the idea doesn't say it and you filled it in, and "by" is then the rule you made up, as one sentence that holds for every case and that they could agree to. The window tests "agreed" and "written": what isn't there counts as assumed.
- Fill in only what hardly matters, and at most 3 times. When you come to something that matters and isn't said, or two things agreed on that can't both hold, stop there: that is what this is for. Say it in "stops", in one sentence, and give it as the first of "ways": a question with 2 to 4 choices. Don't go on as if it were answered.
- When you get to the end, "stops" is "".
- "ways" are the question you stopped at, and at most 2 weak spots or questions that the walk showed. Nothing else, and nothing the walk didn't show.
- "reply" says in 1 to 3 sentences what the walk showed: where it holds, where it doesn't, or what felt slow or empty in it. Don't tell the steps again.
- When "walked_before" is there and they ask to walk on, tell the same example with what they have answered since. Steps before where it stopped may be shortened to one or two, but for those that changed.
- "figure" of the walk is for when a drawing shows the example better than the steps alone: a flowchart of what happened and what could have, or amounts as they stood. Leave it out otherwise.
- This is thought through, and not tried: nothing was played or run. Don't say otherwise.`

var walkSchema = `"walk": {"type": "object", "additionalProperties": false, "required": ["title", "steps", "stops"], "properties": {
    "title": {"type": "string"},
    "steps": {"type": "array", "items": {"type": "object", "additionalProperties": false, "required": ["says", "rests", "by"], "properties": {
      "says": {"type": "string"},
      "rests": {"type": "string", "enum": ["agreed", "written", "follows", "assumed"]},
      "by": {"type": "string"}}}},
    "stops": {"type": "string"},
    ` + figureSchema + `}},
  `

// withWalk has an example told when that is how the agent takes part.
func withWalk(request agent.Request, mode question.Mode) agent.Request {
	if mode != question.Walks {
		return request
	}
	request.Schema = strings.Replace(request.Schema, `"idea", "ways"]`, `"idea", "walk", "ways"]`, 1)
	request.Schema = strings.Replace(request.Schema, waysSchema, walkSchema+waysSchema, 1)
	return request
}

// walkTold is a walk from before, as the agent is told of it.
type walkTold struct {
	Title string   `json:"example"`
	Steps []string `json:"steps"`
	Stops string   `json:"stopped_at,omitempty"`
}

func walkedBefore(answer *question.Answer) *walkTold {
	walk := answer.Walked()
	if walk == nil || answer.Last().Mode != question.Walks {
		return nil
	}
	told := &walkTold{Title: walk.Title, Stops: walk.Stops}
	for _, each := range walk.Steps {
		told.Steps = append(told.Steps, each.Says)
	}
	return told
}
