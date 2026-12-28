package question

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlacesAreNamed(t *testing.T) {
	assert.Equal(t, "All of the code", Place{}.String())
	assert.Equal(t, "The folder a/b", Place{File: "a/b/"}.String())
	assert.Equal(t, "a.go", Place{File: "a.go"}.String())
	assert.Equal(t, "a.go · Line 3", Place{File: "a.go", First: 3, Last: 3}.String())
	assert.Equal(t, "func run · lines 3 to 5", Place{File: "a.go", First: 3, Last: 5, Name: "func run"}.Label())
}

func TestAPlaceIsFoundWhereItMovedTo(t *testing.T) {
	place := Place{File: "a.go", First: 2, Last: 3, Text: "two\nthree"}
	for source, want := range map[string]int{"one\ntwo\nthree": 2, "zero\none\ntwo\nthree\n": 3, "two\nthree\nx\nx\nx\ntwo\nthree": 1} {
		at, same := place.Find(source)
		assert.True(t, same)
		assert.Equal(t, want, at, source)
	}
	at, same := place.Find("one")
	assert.False(t, same)
	assert.Equal(t, 2, at)
}

func TestQuestionsAboutCodeComeToAnEarlierFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "questions.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"version":1,"questions":[{"id":"mine","title":"Mine"}]}`), 0o600))
	list, err := Load(path)
	require.NoError(t, err)
	assert.Len(t, list.Alone(), 1)
	assert.Len(t, list.Code(), 5)

	for _, each := range list.Code() {
		list.Remove(each.ID)
	}
	data, err := list.Encode()
	require.NoError(t, err)
	require.NoError(t, Write(path, data))
	list, err = Load(path)
	require.NoError(t, err)
	assert.Empty(t, list.Code(), "what the user removed stays away")
}

func TestExplainAsksForReasonsInAnEarlierFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "questions.json")
	for instructions, want := range map[string]string{explainedBefore: explaining, "My own": "My own"} {
		data, err := json.Marshal(file{Version: 2, Questions: []*Template{{ID: "code-explain", Title: "Explain", Instructions: instructions}}})
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, data, 0o600))
		list, err := Load(path)
		require.NoError(t, err)
		assert.Equal(t, want, list.Find("code-explain").Instructions)
	}
}
