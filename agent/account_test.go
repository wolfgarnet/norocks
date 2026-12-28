package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// home is a user's home with two accounts, and a folder that is none.
func home(t *testing.T) string {
	t.Helper()
	folder := t.TempDir()
	t.Setenv("HOME", folder)
	t.Setenv(accountVariable, "")
	for _, name := range []string{".claude", ".claude-work", ".claude-none", ".claudette"} {
		require.NoError(t, os.Mkdir(filepath.Join(folder, name), 0o700))
		if name != ".claude-none" {
			require.NoError(t, os.WriteFile(filepath.Join(folder, name, ".claude.json"), []byte("{}"), 0o600))
		}
	}
	return folder
}

func TestWhichAccountIsUsed(t *testing.T) {
	folder := home(t)
	usual, work := filepath.Join(folder, ".claude"), filepath.Join(folder, ".claude-work")
	assert.Equal(t, []string{usual, work}, Accounts())
	assert.Equal(t, usual, Settings{}.Folder())
	t.Setenv(accountVariable, "/started/with")
	assert.Equal(t, "/started/with", Settings{}.Folder())
	set := Settings{Environment: map[string]string{accountVariable: "~/.claude-work"}}
	assert.Equal(t, work, set.Folder())
	set.Account = "/chosen"
	assert.Equal(t, "/chosen", set.Folder())
	assert.Contains(t, set.environment(), accountVariable+"=/chosen")
	assert.NotContains(t, set.environment(), accountVariable+"="+work)
	set.Account = usual
	assert.Equal(t, usual, set.Folder())
	for _, each := range set.environment() {
		assert.NotContains(t, each, accountVariable, "the usual one goes unnamed")
	}
}

func TestSigningInNamesTheAccount(t *testing.T) {
	folder := home(t)
	assert.Equal(t, "env -u CLAUDE_CONFIG_DIR claude auth login", Settings{Command: []string{"claude"}}.SignIn())
	assert.Equal(t, `CLAUDE_CONFIG_DIR='/my work/it'\''s' /bin/claude auth login`, Settings{Command: []string{"/bin/claude"}, Account: "/my work/it's"}.SignIn())
	assert.NotEmpty(t, folder)
}

func TestAskingWhoIsSignedIn(t *testing.T) {
	folder := home(t)
	path := filepath.Join(folder, "claude")
	require.NoError(t, os.WriteFile(path, []byte(`#!/bin/sh
if [ "$1" = --version ]; then echo "9.9 (Claude Code)"; exit; fi
if [ "$CLAUDE_CONFIG_DIR" = /work ]; then echo '{"loggedIn":true,"authMethod":"claude.ai","email":"a@example.com","subscriptionType":"max"}'; exit; fi
echo '{"loggedIn":false,"authMethod":"none"}'; exit 1
`), 0o700))
	settings := Settings{Command: []string{path}, Account: "/work"}
	status, err := settings.Ask(context.Background())
	require.NoError(t, err)
	assert.Equal(t, Status{Version: "9.9 (Claude Code)", SignedIn: true, Email: "a@example.com", Plan: "max"}, status)
	settings.Account = "/other"
	status, err = settings.Ask(context.Background())
	require.NoError(t, err, "signed out is an answer")
	assert.False(t, status.SignedIn)

	_, err = Settings{Command: []string{filepath.Join(folder, "gone")}}.Ask(context.Background())
	assert.ErrorIs(t, err, ErrNotFound)
	status, err = Settings{Command: []string{"echo"}}.Ask(context.Background())
	assert.Error(t, err, "it is no Claude Code")
	assert.NotEmpty(t, status.Version)
}
