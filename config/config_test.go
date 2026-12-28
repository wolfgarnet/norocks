package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	settings, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, Defaults(), settings, "no file")

	require.NoError(t, os.WriteFile(path, []byte(`{"agent":{"model":"opus","environment":{"CLAUDE_CONFIG_DIR":"~/.claude-work"}}}`), 0o600))
	settings, err = Load(path)
	require.NoError(t, err)
	assert.Equal(t, []string{"claude"}, settings.Agent.Command)
	assert.Equal(t, "opus", settings.Agent.Run().Model)
	assert.Equal(t, "~/.claude-work", settings.Agent.Run().Environment["CLAUDE_CONFIG_DIR"])

	require.NoError(t, os.WriteFile(path, []byte(`{"agent":{"modle":"opus"}}`), 0o600))
	settings, err = Load(path)
	assert.ErrorContains(t, err, "modle")
	assert.Equal(t, Defaults(), settings)
}
