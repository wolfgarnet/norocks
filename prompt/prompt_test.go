package prompt

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/part"
)

func TestTheSchemaIsJSON(t *testing.T) { assert.True(t, json.Valid([]byte(schema))) }

func TestReadingAReply(t *testing.T) {
	reply, err := Read(agent.Event{Done: true, Reply: json.RawMessage(`{"title":" Clocks ","parts":[
		{"kind":"question","title":"Which cities?","choices":["Fixed"," ","fixed","Chosen"]},
		{"kind":"decision","title":"Use names","why":"Clearer","affects":"Search","choices":["Use names","Use codes"]},
		{"kind":"requirement","title":"","body":"Shows two clocks","topic":"Main screen","choices":["Dropped"]},
		{"kind":"poem","title":"Tick tock"},
		{"kind":"note","title":" "}
	]}`)})
	require.NoError(t, err)
	assert.Equal(t, Reply{Title: "Clocks", Parts: []part.Part{
		{Kind: part.Question, Title: "Which cities?", Choices: []string{"Fixed", "Chosen"}},
		{Kind: part.Decision, Title: "Use names", Why: "Clearer", Affects: "Search", Choices: []string{"Use codes"}},
		{Kind: part.Requirement, Title: "Shows two clocks", Topic: "Main screen"},
		{Kind: part.Note, Title: "Tick tock"},
	}}, reply)
}

func TestAReplyInPlainTextIsKept(t *testing.T) {
	reply, err := Read(agent.Event{Done: true, Text: "Hello.\n\n## Users\nWho are they?\n#hashtag\n\n### Screens\n"})
	require.NoError(t, err)
	assert.Equal(t, []part.Part{
		{Kind: part.Note, Title: "The reply came as plain text", Body: "Hello."},
		{Kind: part.Note, Title: "Users", Body: "Who are they?\n#hashtag"},
		{Kind: part.Note, Title: "Screens"},
	}, reply.Parts)
}

func TestAnEmptyReplyIsAFailure(t *testing.T) {
	for _, event := range []agent.Event{{Done: true}, {Done: true, Reply: json.RawMessage(`{"parts":[]}`)}} {
		_, err := Read(event)
		assert.ErrorIs(t, err, ErrNoParts)
	}
}

func TestTitlesOfAReplyBeingWritten(t *testing.T) {
	whole := `{"title":"Clocks","parts":[{"kind":"note","title":"One","choices":["title","x"]},{"title":"Two","body":"b"}]}`
	assert.Empty(t, Titles(whole[:20]))
	assert.Equal(t, []string{"One"}, Titles(whole[:80]))
	assert.Equal(t, []string{"One", "Two"}, Titles(whole))
	assert.Equal(t, []string{"One"}, Titles(whole+whole[:80]), "begun again")
	for end := range whole {
		Titles(whole[:end])
	}
}
