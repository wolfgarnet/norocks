package prompt

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/part"
)

func TestReadingLinksOfARound(t *testing.T) {
	parts := []*part.Part{{ID: "part-1", Kind: part.Decision, Title: "a"}, {ID: "part-2", Kind: part.Decision, Title: "b"}}
	reply, err := ReadRound(agent.Event{Done: true, Reply: json.RawMessage(`{"title":"T","parts":[
		{"kind":"decision","title":"a2","replaces":"part-1","ref":"new-1","links":[{"to":"new-3","kind":"depends_on","why":"w"}]},
		{"kind":"risk","title":"b in two","replaces":"part-2","ref":"new-2"},
		{"kind":"note","title":"c","ref":"new-3","links":[
			{"to":"new-1","kind":"comes_from","why":"x"},{"to":"new-2","kind":"conflicts_with","why":"y"},{"to":"part-2","kind":"likes","why":"z"}]}
	]}`)}, parts)
	require.NoError(t, err)
	assert.Equal(t, []part.Link{{To: "part-1", Why: "x"}, {Kind: part.Conflicts, To: "part-2", Why: "y"}}, reply.Parts[0].Links)
	assert.Equal(t, []part.Link{{Kind: part.DependsOn, To: "new-3", Why: "w"}}, reply.Changes["part-1"].Version.Links, "named once the new part has its ID")
}

func TestAskingForLinks(t *testing.T) {
	said := &part.Part{ID: "part-1", Kind: part.Note, Title: "a", Unlinked: []string{"part-2"}, Thread: []part.Exchange{{Asked: "A long talk"}}}
	request := Links(Project{Parts: []*part.Part{said, {ID: "part-2", Title: "b", Links: []part.Link{{To: "part-1", Mine: true}}}}})
	assert.True(t, json.Valid([]byte(request.Schema)))
	assert.Contains(t, request.Prompt, "links_removed_by_the_product_manager")
	assert.Contains(t, request.Prompt, `"kind": "comes_from"`)
	assert.NotContains(t, request.Prompt, "A long talk")
	assert.Len(t, said.Thread, 1)

	found, err := ReadLinks(agent.Event{Done: true, Reply: json.RawMessage(`{"links":[
		{"from":"part-1","to":"part-2","kind":"depends_on","why":" so "},{"from":"part-1","to":"","kind":"depends_on"},{"from":"part-2","to":"part-1","kind":"likes"}]}`)})
	require.NoError(t, err)
	assert.Equal(t, map[string][]part.Link{"part-1": {{Kind: part.DependsOn, To: "part-2", Why: "so"}}}, found)
	_, err = ReadLinks(agent.Event{Done: true, Text: "No"})
	assert.ErrorIs(t, err, ErrNoAnswer)
}
