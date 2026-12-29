package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSizes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sizes.json")
	usual, err := LoadSizes(path)
	require.NoError(t, err)
	assert.Equal(t, Sizes{Pages: 1, Dialogs: 1}, usual)

	require.NoError(t, Sizes{Pages: 1.2, Dialogs: 0.8, Still: true}.Save(path))
	kept, err := LoadSizes(path)
	require.NoError(t, err)
	assert.Equal(t, Sizes{Pages: 1.2, Dialogs: 0.8, Still: true}, kept)

	require.NoError(t, os.WriteFile(path, []byte(`{"pages":-1}`), 0o600))
	kept, err = LoadSizes(path)
	require.NoError(t, err)
	assert.Equal(t, usual, kept)
	require.NoError(t, os.WriteFile(path, []byte(`{`), 0o600))
	kept, err = LoadSizes(path)
	require.Error(t, err)
	assert.Equal(t, usual, kept)
}
