package prompt

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/part"
)

func TestAPlanComesInShort(t *testing.T) {
	read, err := ReadResponse(agent.Event{Done: true, Reply: json.RawMessage(`{"title":"Clock","work":{"meaning":"Digits","goal":" One sees\nthe time. ","today":"Nothing shows","not_part_of_this":["","An alarm","a","b","c","d","e"],
		"parts":[{"kind":"step","title":"A window","name":"The window","icon":"Screen"},{"kind":"step","title":"It ticks","icon":"unicorn"},{"kind":"risk","title":"Slow","name":"no","icon":"speed"}]}}`)})
	require.NoError(t, err)
	assert.Equal(t, part.Aim{Goal: "One sees the time", Today: "Nothing shows", LeftOut: []string{"An alarm", "a", "b", "c", "d"}}, read.Aim)
	assert.Equal(t, "The window", read.Work[0].Name)
	assert.Equal(t, "screen", read.Work[0].Icon)
	assert.Empty(t, read.Work[1].Icon)
	assert.Empty(t, read.Work[2].Name, "only steps have one")

	round, err := ReadRound(agent.Event{Done: true, Reply: json.RawMessage(`{"title":"T","goal":"G","parts":[]}`)}, nil)
	require.NoError(t, err)
	assert.Equal(t, "G", round.Aim.Goal)
}

func TestOnlyPlansAreAskedForInShort(t *testing.T) {
	for _, schema := range []string{respondSchema, schemaOf(roundSchema, "part-1"), pictureSchema, schemaOf(piecesSchema, "part-1"), schemaOf(promptSchema, "part-1")} {
		assert.True(t, json.Valid([]byte(schema)), schema)
		assert.Contains(t, schema, `"icon"`)
	}
	assert.Contains(t, schemaOf(roundSchema, "part-1"), "not_part_of_this")
	for _, scope := range []string{"", part.Listed, part.Review("part-1")} {
		schema := schemaOf(roundSchema, scope)
		assert.True(t, json.Valid([]byte(schema)))
		assert.NotContains(t, schema, `"Steps only"`)
		assert.NotContains(t, schema, "not_part_of_this")
	}
}

func TestPuttingAPlanInShort(t *testing.T) {
	request := Picture(Project{Parts: []*part.Part{{ID: "part-1", Kind: part.Iteration, Title: "Clock", Aim: part.Aim{LeftOut: []string{"An alarm"}}}, {ID: "part-2", Kind: part.Step, Scope: "part-1", Title: "A window"}}}, "part-1")
	assert.Contains(t, request.Prompt, "An alarm")
	assert.Empty(t, request.Folder, "it needs no files")
	aim, labels, err := ReadPicture(agent.Event{Done: true, Reply: json.RawMessage(`{"goal":"G","steps":[{"id":"part-2","name":"Window","icon":"screen"}]}`)})
	require.NoError(t, err)
	assert.Equal(t, "G", aim.Goal)
	assert.Equal(t, map[string]part.Label{"part-2": {Name: "Window", Icon: "screen"}}, labels)
	_, _, err = ReadPicture(agent.Event{Done: true, Text: "No"})
	assert.ErrorIs(t, err, ErrNoAnswer)
}
