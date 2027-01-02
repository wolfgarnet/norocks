package prompt

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/kit"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
)

func TestWhatCanBeMadeIsAskedFor(t *testing.T) {
	asked := Kits("A farm", kit.Set{Kits: []kit.Kit{{Name: "Field"}}, Suggested: []kit.Kit{{Name: "Crop"}}, Refused: []string{"Report"}}, "/farm")
	assert.Equal(t, "/farm", asked.Folder)
	assert.Contains(t, asked.Prompt, `["Field","Crop"]`)
	assert.Contains(t, asked.Prompt, `turned down, so leave them out, under other names too: ["Report"]`)
	assert.NotContains(t, Kits("", kit.Set{}, "/farm").Prompt, "turned down")

	made, err := ReadKits(agent.Event{Reply: []byte(`{"kits":[{"name":"Field","about":"A field.","guides":["a.md"],"examples":[],"home":"fields/<name>/","begins":"field.json","check":"farm check <file>","settles":["its crop"]}]}`)})
	require.NoError(t, err)
	assert.Equal(t, []kit.Kit{{Name: "Field", About: "A field.", Guides: []string{"a.md"}, Examples: []string{}, Home: "fields/<name>/", Begins: "field.json", Check: "farm check <file>", Settles: []string{"its crop"}}}, made)
	_, err = ReadKits(agent.Event{})
	assert.ErrorIs(t, err, ErrNoAnswer)
}

func TestAnIdeaIsExploredWithAKit(t *testing.T) {
	answer := &question.Answer{Idea: true, Turns: []question.Turn{
		{Asked: "A game", Sections: []question.Section{{Title: "Dice decide", Way: &question.Way{Kind: question.Shape, Stand: question.Agreed, About: "a turn", Takes: question.AsShown}}}}, {Asked: "On"}}}
	plain := Explore(answer, nil, "", "", "/farm")
	assert.NotContains(t, plain.Schema, "shown_in")
	assert.NotContains(t, plain.System, "<kit>")
	asked := Explore(answer, &kit.Kit{Name: "Board game", Guides: []string{"docs/games.md"}, Settles: []string{"a turn"}}, "", "", "/farm")
	assert.Contains(t, asked.Prompt, `"kind_of_thing": "Board game"`)
	assert.Contains(t, asked.Prompt, `"settles": "a turn"`)
	assert.Contains(t, asked.System, "new_code")
	assert.Contains(t, asked.Schema, `"shown_in"`)
	assert.Contains(t, asked.Schema, `"sorted"`)
	assert.True(t, json.Valid([]byte(asked.Schema)))

	made, err := ReadExplored(agent.Event{Reply: []byte(`{"title":"T","reply":"R","idea":"I","sorted":[{"title":"Dice decide","settles":"a turn"}],"ways":[
		{"kind":"shape","title":"A","body":"","takes":"guide","shown_in":{"file":"docs/games.md","first_line":3,"text":"Dice roll."},"settles":" a turn "},
		{"kind":"shape","title":"B","body":"","takes":"surely","shown_in":{"file":"../x","first_line":3,"text":"x"}}]}`)})
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"Dice decide": "a turn"}, made.Sorted)
	way := made.Ways[0].Way
	assert.Equal(t, question.AsSaid, way.Takes)
	assert.Equal(t, "a turn", way.About)
	assert.Equal(t, &part.Spot{File: "docs/games.md", First: 3, Text: "Dice roll.", Note: "A"}, way.Basis)
	assert.Empty(t, made.Ways[1].Way.Takes)
	assert.Nil(t, made.Ways[1].Way.Basis, "nothing outside the folder")
}
