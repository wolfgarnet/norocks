package build

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestACopyIsBesideWhenItsNeighboursAreNeeded(t *testing.T) {
	for name, test := range map[string]struct {
		file, text string
		beside     bool
	}{
		"a module next to it":       {"app/go.mod", "module farm\n\nreplace example.com/barn => ../../barn\n", true},
		"a package next to it":      {"package.json", `{"dependencies": {"barn": "file:../barn"}}`, true},
		"one that isn't there":      {"app/go.mod", "replace example.com/gone => ../../gone\n", false},
		"one that isn't used":       {"app/go.mod", "//replace example.com/barn => ../../barn\n", false},
		"a folder in it":            {"app/go.mod", "replace example.com/tools => ../tools\n", false},
		"words, not what builds it": {"README.md", "See ../barn", false},
	} {
		t.Run(name, func(t *testing.T) {
			top := repository(t)
			require.NoError(t, os.Mkdir(filepath.Join(filepath.Dir(top), "barn"), 0o700))
			write(t, filepath.Join(top, "tools", "tool.go"), "tool\n")
			write(t, filepath.Join(top, filepath.FromSlash(test.file)), test.text)
			assert.False(t, hasNeighbours(top), "a copy has only what is committed")
			said(t, top, "add", "--all")
			said(t, top, "commit", "--quiet", "--message", "More")
			tree, _, _, err := Copy(filepath.Join(top, "app"), "count")
			require.NoError(t, err)
			if test.beside {
				assert.Equal(t, filepath.Join(filepath.Dir(top), "farm-count"), tree)
				assert.NoDirExists(t, filepath.Join(top, ".claude"))
			} else {
				assert.Equal(t, filepath.Join(top, ".claude", "worktrees", "count"), tree)
			}
			assert.Zero(t, Look(top).Uncommitted)
		})
	}
}

func TestTheUsersOwnFilesOfClaudeStay(t *testing.T) {
	top := repository(t)
	write(t, filepath.Join(top, ".claude", "settings.json"), "{}")
	tree, _, branch, err := Copy(top, "count")
	require.NoError(t, err)
	require.NoError(t, (&Build{Source: top, Tree: tree, Branch: branch}).Discard())
	assert.FileExists(t, filepath.Join(top, ".claude", "settings.json"))
	assert.NoDirExists(t, filepath.Join(top, ".claude", "worktrees"))
}
