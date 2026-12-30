package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdoptingWhatWasKeptUnderTheFormerName(t *testing.T) {
	home := t.TempDir()
	former, folder := filepath.Join(home, FormerName), filepath.Join(home, AppName)
	require.NoError(t, Adopt(former, folder))
	assert.NoDirExists(t, folder, "nothing to take over")

	kept := filepath.Join("projects", "one", "project.json")
	require.NoError(t, os.MkdirAll(filepath.Join(former, "projects", "one"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(former, kept), []byte("the plan"), 0o600))
	before, err := os.Stat(filepath.Join(former, kept))
	require.NoError(t, err)
	require.NoError(t, Adopt(former, folder))
	data, err := os.ReadFile(filepath.Join(folder, kept))
	require.NoError(t, err)
	assert.Equal(t, "the plan", string(data))
	after, err := os.Stat(filepath.Join(folder, kept))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), after.Mode().Perm(), "the user's alone")
	assert.True(t, before.ModTime().Equal(after.ModTime()))
	assert.FileExists(t, filepath.Join(former, kept), "it stays as it was")

	require.NoError(t, os.WriteFile(filepath.Join(folder, kept), []byte("a newer plan"), 0o600))
	require.NoError(t, Adopt(former, folder))
	data, err = os.ReadFile(filepath.Join(folder, kept))
	require.NoError(t, err)
	assert.Equal(t, "a newer plan", string(data), "once only")
	entries, err := os.ReadDir(home)
	require.NoError(t, err)
	assert.Len(t, entries, 2, "nothing half done is left")
}
