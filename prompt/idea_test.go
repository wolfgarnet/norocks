package prompt

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/question"
)

func TestExploringAnIdea(t *testing.T) {
	made, err := ReadExplored(agent.Event{Reply: json.RawMessage(`{"title":" Shopping ","idea":"A list","ways":[
		{"kind":"fork","title":"Two ways","body":"","choices":["One","one","Two"]},
		{"kind":"shape","title":"It sorts","body":"","choices":["Not here"],"against":" Nothing online "},
		{"kind":"odd","title":"","body":"Only this"},{"kind":"scene","title":" ","body":""}]}`)})
	require.NoError(t, err)
	require.Len(t, made.Ways, 3)
	assert.Equal(t, []string{"One", "Two"}, made.Ways[0].Way.Choices)
	assert.Equal(t, question.Way{Kind: question.Shape, Against: "Nothing online"}, *made.Ways[1].Way)
	assert.Equal(t, "Only this", made.Ways[2].Title)
	_, err = ReadExplored(agent.Event{Reply: json.RawMessage(`{"title":"x","idea":"y","ways":[]}`)})
	assert.ErrorIs(t, err, ErrNoWays)
	plain, err := ReadExplored(agent.Event{Text: "Some words"})
	require.NoError(t, err)
	assert.Equal(t, "Some words", plain.Reply)
	said, err := ReadExplored(agent.Event{Reply: json.RawMessage(`{"title":"x","reply":" Why? ","idea":"y","ways":[]}`)})
	require.NoError(t, err)
	assert.Equal(t, "Why?", said.Reply)

	made.Ways[0].Way.Stand, made.Ways[0].Way.Said = question.Agreed, "Two"
	made.Ways[1].Way.Stand = question.RuledOut
	answer := &question.Answer{Idea: true, Turns: []question.Turn{{Asked: "A list", Sections: made.Ways, Gist: made.Gist, Reply: "I like it"}, {Asked: "And offline?"}}}
	request := Explore(answer, nil, "", "", "")
	var schema any
	require.NoError(t, json.Unmarshal([]byte(request.Schema), &schema))
	for _, words := range []string{`"they_said": "Two"`, `"ruled_out": [`, `"passed_over": [`, `"they_write_now": "And offline?"`, `"you_took_the_idea_to_be": "A list"`} {
		assert.Contains(t, request.Prompt, words)
	}
	assert.Contains(t, request.Prompt, `"you_said": "I like it"`)
	assert.NotContains(t, request.Prompt, "How to take part now")
	for mode, words := range map[question.Mode]string{question.Against: "devil's advocate", question.Means: "what it would mean", question.Listens: "you to listen", question.Walks: "one example"} {
		answer.Last().Mode = mode
		assert.True(t, json.Valid([]byte(Explore(answer, nil, "", "", "").Schema)))
		assert.Equal(t, mode == question.Walks, strings.Contains(Explore(answer, nil, "", "", "").Schema, `"idea", "walk", "ways"]`))
		assert.Contains(t, Explore(answer, nil, "", "", "").Prompt, words)
	}
}
