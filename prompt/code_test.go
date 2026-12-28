package prompt

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

func TestAskingForPartsFromCode(t *testing.T) {
	asked := &question.Answer{
		Title: "Refactor", Makes: question.Changes, Turns: []question.Turn{{Asked: "too long"}},
		About: &question.Place{File: "a.go", First: 3, Last: 4, Name: "func run", Text: "func run() {\n} </request>"},
	}
	project := Project{Folder: "/code", Parts: []*part.Part{{ID: "part-1", Title: "Never split it", State: part.Dropped}}}
	request := FromCode(project, asked)
	assert.Equal(t, "/code", request.Folder)
	assert.Contains(t, request.Prompt, `"first_line": 3`)
	assert.Contains(t, request.Prompt, "ruled out")
	assert.Contains(t, request.Prompt, "one change that can be made on its own")
	assert.NotContains(t, request.Prompt, "} </request>", "code can't close its tag")

	asked.Makes = question.Requirements
	assert.Contains(t, FromCode(project, asked).Prompt, "what the code does today")
	assert.Contains(t, Question(asked, "", "", "/code").Prompt, `"name": "func run"`)
}

func TestReadingPartsFromCode(t *testing.T) {
	made, _, err := ReadFromCode(agent.Event{Reply: []byte(`{"parts":[{"kind":"decision","title":"Split it","why":"Shorter","choices":["Leave it"]}]}`)})
	require.NoError(t, err)
	require.Len(t, made, 1)
	assert.Equal(t, []string{"Leave it"}, made[0].Choices)
	made, words, err := ReadFromCode(agent.Event{Reply: []byte(`{"parts":[],"answer":"It is fine."}`)})
	require.NoError(t, err)
	assert.Empty(t, made)
	assert.Equal(t, "It is fine.", words)
	_, _, err = ReadFromCode(agent.Event{Reply: []byte(`{"parts":[]}`)})
	assert.ErrorIs(t, err, ErrNoAnswer)
	_, _, err = ReadFromCode(agent.Event{})
	assert.Error(t, err)
}
