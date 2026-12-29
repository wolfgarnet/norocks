package build

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// inConflict is work committed in a copy, and the same line changed in the
// application's folder since, beside a file of its own.
func inConflict(t *testing.T) (*Build, string) {
	t.Helper()
	made, top := built(t)
	commit(t, made)
	write(t, filepath.Join(made.Folder, ".env"), "SECRET=1\n")
	write(t, filepath.Join(made.Source, "main.go"), "one\nzwei\n")
	write(t, filepath.Join(made.Source, "theirs.go"), "theirs\n")
	said(t, top, "add", "app/main.go", "app/theirs.go")
	said(t, top, "commit", "--quiet", "--message", "German")
	return made, top
}

func read(t *testing.T, folder string, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(folder, name))
	require.NoError(t, err)
	return string(data)
}

func TestSettlingWhatBothChanged(t *testing.T) {
	made, top := inConflict(t)
	head, base := Look(top).Head, made.Base
	files, err := made.Take(made.Into)
	require.NoError(t, err)
	assert.Equal(t, []string{"app/main.go"}, files)
	assert.True(t, made.Settling())
	assert.Equal(t, head, Look(top).Head, "the app's own is not touched")
	assert.Contains(t, read(t, made.Folder, "main.go"), "<<<<<<<")

	pending, err := made.Pending()
	require.NoError(t, err)
	assert.NotContains(t, paths(pending), "new theirs.go", "that isn't this work's")
	assert.ErrorIs(t, made.Commit(pending, "Both"), ErrUnsettled, "the marks are still there")

	write(t, filepath.Join(made.Folder, "main.go"), "one\n2 zwei\n")
	write(t, filepath.Join(made.Folder, "extra.go"), "extra\n")
	write(t, filepath.Join(made.Folder, "left.go"), "left\n")
	said(t, made.Folder, "add", "left.go") // as an agent may
	pending, err = made.Pending()
	require.NoError(t, err)
	var chosen []Change
	for _, each := range pending {
		if each.Path != "left.go" && each.Path != ".env" {
			chosen = append(chosen, each)
		}
	}
	hook := filepath.Join(top, ".git", "hooks", "pre-commit")
	write(t, hook, "#!/bin/sh\necho 'the tests fail' >&2\nexit 1\n")
	require.NoError(t, os.Chmod(hook, 0o700))
	before := said(t, made.Folder, "status", "--porcelain")
	assert.ErrorContains(t, made.Commit(chosen, "Both"), "the tests fail")
	assert.Equal(t, before, said(t, made.Folder, "status", "--porcelain"), "all is as it was")
	require.NoError(t, os.Remove(hook))

	stand, err := made.Stand()
	require.NoError(t, err)
	assert.True(t, stand.Settling)
	require.NoError(t, made.Commit(chosen, "Both"))
	assert.False(t, made.Settling())
	assert.NotEqual(t, base, made.Base)
	assert.Equal(t, "left\n", read(t, made.Folder, "left.go"))
	listed := said(t, made.Folder, "ls-files")
	assert.Contains(t, listed, "theirs.go")
	assert.Contains(t, listed, "extra.go")
	assert.NotContains(t, listed, "left.go")
	assert.NotContains(t, listed, ".env")

	require.NoError(t, made.Merge(made.Into, ""))
	assert.Equal(t, "one\n2 zwei\n", read(t, made.Source, "main.go"))
	assert.Equal(t, "theirs\n", read(t, made.Source, "theirs.go"))
}

func TestSettledAsTheOtherSideHasIt(t *testing.T) {
	made, _ := inConflict(t)
	_, err := made.Take(made.Into)
	require.NoError(t, err)
	write(t, filepath.Join(made.Folder, "main.go"), "one\nzwei\n")
	pending, err := made.Pending()
	require.NoError(t, err)
	assert.NotContains(t, paths(pending), "changed main.go", "nothing of this work is left in it")
	require.NoError(t, made.Commit(nil, "Theirs"))
	require.NoError(t, made.Merge(made.Into, ""))
	assert.Equal(t, "one\nzwei\n", read(t, made.Source, "main.go"))
	assert.NoFileExists(t, filepath.Join(made.Source, "old.go"), "the rest of the work is there")
}

func TestTakingItBack(t *testing.T) {
	made, _ := inConflict(t)
	base, before := made.Base, said(t, made.Folder, "status", "--porcelain")
	_, err := made.Take(made.Into)
	require.NoError(t, err)
	write(t, filepath.Join(made.Folder, "main.go"), "half done\n")
	require.NoError(t, made.Untake())
	assert.Equal(t, base, made.Base)
	assert.Equal(t, "one\n2\n", read(t, made.Folder, "main.go"))
	assert.Equal(t, before, said(t, made.Folder, "status", "--porcelain"))
	assert.Equal(t, "SECRET=1\n", read(t, made.Folder, ".env"))

	write(t, filepath.Join(made.Folder, "main.go"), "not committed\n")
	_, err = made.Take(made.Into)
	assert.ErrorIs(t, err, ErrPending)
	assert.Equal(t, "not committed\n", read(t, made.Folder, "main.go"))
	assert.False(t, made.Settling())
}
