package project

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/part"
)

var noon = time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

func save(t *testing.T, store Store, saved *Project) {
	t.Helper()
	data, err := saved.Encode()
	require.NoError(t, err)
	require.NoError(t, store.Write(saved.ID, data))
}

func TestAProjectComesBackAsItWas(t *testing.T) {
	store := Store{Folder: filepath.Join(t.TempDir(), "projects")}
	made := store.New(noon)
	made.Title, made.Description, made.Unsent = "Clocks", "An app", []string{"one"}
	made.Parts = []*part.Part{
		{ID: "one", Kind: part.Decision, Title: "Use A", Choices: []string{"Use B"}, State: part.Accepted, Outcome: "Use B"},
		{ID: "two", Kind: part.Question, Title: "Who?", State: part.Delegated, Thread: []part.Exchange{{Asked: "Why?", Reply: "Because"}}},
	}
	save(t, store, made)
	loaded, err := store.Load(made.ID)
	require.NoError(t, err)
	assert.Equal(t, made, loaded)
	assert.NotEqual(t, made.ID, store.New(noon).ID, "an ID is never used again")

	info, err := os.Stat(filepath.Join(store.Path(made.ID), fileName))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestTheListHasTheLastChangedFirst(t *testing.T) {
	store := Store{Folder: filepath.Join(t.TempDir(), "projects")}
	none, err := store.List()
	require.NoError(t, err)
	assert.Empty(t, none)

	older, newer := store.New(noon), store.New(noon.Add(time.Minute))
	save(t, store, newer)
	save(t, store, older)
	broken := filepath.Join(store.Folder, "broken")
	require.NoError(t, os.MkdirAll(broken, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(broken, fileName), []byte(`{"parts":[{"kind":"poem"}]}`), 0o600))
	later := filepath.Join(store.Folder, "later")
	require.NoError(t, os.MkdirAll(later, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(later, fileName), []byte(`{"version":99}`), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(store.Folder, "empty"), 0o700))

	listed, err := store.List()
	assert.ErrorContains(t, err, "poem")
	assert.ErrorIs(t, err, ErrNewer)
	require.Len(t, listed, 2, "the others still open")
	assert.Equal(t, newer.ID, listed[0].ID)
}

func TestNames(t *testing.T) {
	assert.Equal(t, Untitled, (&Project{}).Name())
	assert.Equal(t, "An app", (&Project{Description: "\n An app\nthat…"}).Name())
	assert.Equal(t, "Clocks", (&Project{Title: "Clocks", Description: "An app"}).Name())
	connected := &Project{Title: "Livelier hands", Folder: "/code/clocks"}
	assert.Equal(t, "clocks", connected.Name(), "a request doesn't name what has a name")
	assert.Equal(t, "Livelier hands", connected.SpecTitle())
	connected.Named = true
	assert.Equal(t, "Livelier hands", connected.Name(), "the user's own word")
	assert.LessOrEqual(t, len([]rune((&Project{Description: "An application for people who write very long first lines"}).Name())), 48)
}

func TestAProjectOfAnEarlierVersionHasBegun(t *testing.T) {
	store := Store{Folder: t.TempDir()}
	require.NoError(t, store.Write("old", []byte(`{"version":2,"parts":[{"id":"a","kind":"risk","title":"Slow","state":"open"}],"answers":[{"id":"x"}]}`)))
	loaded, err := store.Load("old")
	require.NoError(t, err)
	assert.True(t, loaded.Begun)
	assert.Empty(t, loaded.Answers, "one with nothing asked can't be shown")
}
