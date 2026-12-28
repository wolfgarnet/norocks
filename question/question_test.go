package question

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/part"
)

func TestTheListIsKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "folder", "questions.json")
	list, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, Defaults(), list.Templates, "before there is a file")

	list.Remove("skip")
	added := list.Add(OnPart)
	added.Title, added.Kinds = "Who pays?", []part.Kind{part.Decision}
	data, err := list.Encode()
	require.NoError(t, err)
	assert.Contains(t, string(data), `"decision"`)
	require.NoError(t, Write(path, data))
	again, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, list, again)
	assert.Equal(t, 1, again.Restore())
	assert.NotNil(t, again.Find("skip"))
	assert.NotNil(t, again.Find(added.ID), "the user's own stay")
}

func TestAFileThatCantBeReadGivesTheDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "questions.json")
	for text, says := range map[string]string{"{": "reading", `{"version":9}`: "newer"} {
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
		list, err := Load(path)
		assert.ErrorContains(t, err, says)
		assert.Len(t, list.Templates, len(Defaults()))
	}
	require.NoError(t, os.WriteFile(path, []byte(`{"questions":[{"title":"By hand"},null,{"title":"Too"}]}`), 0o600))
	list, err := Load(path)
	require.NoError(t, err)
	require.Len(t, list.Templates, 2)
	assert.NotEqual(t, list.Templates[0].ID, list.Templates[1].ID)
}

func TestWhatFits(t *testing.T) {
	list := &List{Templates: []*Template{
		{ID: "a", Starred: true}, {ID: "b"}, {ID: "c", AboutPart: true, Starred: true}, {ID: "d", AboutPart: true, Kinds: []part.Kind{part.Risk}},
	}}
	assert.Len(t, list.Alone(), 2)
	assert.Len(t, list.Starred(), 1)
	assert.Len(t, list.For(part.Risk), 2)
	assert.Len(t, list.For(part.Note), 1)
}

func TestWhatToAskNext(t *testing.T) {
	template := &Template{Title: "Explain error", FollowUps: []string{"How severe?", "How to solve it?"}}
	answer := Ask([]*Answer{{ID: "answer-4"}}, template, " panic \n", time.Time{})
	assert.Equal(t, "answer-5", answer.ID)
	assert.Equal(t, "panic", answer.Last().Asked)
	assert.True(t, answer.Waiting())
	answer.Last().Sections = []Section{{Title: "Cause"}}
	answer.Turns = append(answer.Turns, Turn{Asked: "How severe?", Sections: []Section{{Title: "Very"}}, FollowUps: []string{"how to solve it?", "Who sees it?", " "}})
	assert.Equal(t, []string{"How to solve it?", "Who sees it?"}, answer.Next())
	template.FollowUps[0] = "Changed"
	assert.Equal(t, "How severe?", answer.FollowUps[0], "the answer has its own")
}
