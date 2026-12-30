package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// repository is one with a commit, a folder under it, and work not
// committed.
func repository(t *testing.T) string {
	t.Helper()
	for name, value := range map[string]string{
		"GIT_AUTHOR_NAME": "Tester", "GIT_AUTHOR_EMAIL": "tester@example.com", "GIT_COMMITTER_NAME": "Tester", "GIT_COMMITTER_EMAIL": "tester@example.com",
		"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_SYSTEM": os.DevNull,
	} {
		t.Setenv(name, value)
	}
	top := filepath.Join(t.TempDir(), "farm")
	write(t, filepath.Join(top, "app", "main.go"), "one\ntwo\n")
	write(t, filepath.Join(top, "app", "old.go"), "old\n")
	for _, arguments := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "First"}} {
		output, err := exec.Command("git", append([]string{"-C", top}, arguments...)...).CombinedOutput()
		require.NoError(t, err, string(output))
	}
	write(t, filepath.Join(top, "mine.txt"), "mine\n")
	return top
}

func write(t *testing.T, path string, text string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
}

func TestACopyIsApart(t *testing.T) {
	top := repository(t)
	folder := filepath.Join(top, "app")
	state := Look(folder)
	assert.Equal(t, 1, state.Uncommitted)
	require.NotEmpty(t, state.Head)

	tree, inside, branch, err := Copy(folder, "count")
	require.NoError(t, err)
	assert.Equal(t, "iteration/count", branch)
	assert.Equal(t, filepath.Join(top, ".claude", "worktrees", "count"), tree)
	assert.Equal(t, 1, Look(folder).Uncommitted, "git isn't told of it as the user's")
	assert.Equal(t, filepath.Join(tree, "app"), inside)
	assert.NoFileExists(t, filepath.Join(tree, "mine.txt"))
	other, _, second, err := Copy(folder, "count")
	require.NoError(t, err)
	assert.Equal(t, "iteration/count-2", second)

	made := &Build{Source: folder, Folder: inside, Tree: tree, Branch: branch, Base: state.Head}
	write(t, filepath.Join(inside, "main.go"), "one\n2\n")
	write(t, filepath.Join(inside, "new.go"), "new\n")
	require.NoError(t, os.Remove(filepath.Join(inside, "old.go")))
	changes, err := made.Changes()
	require.NoError(t, err)
	assert.Equal(t, []Change{{Path: "main.go", How: "changed"}, {Path: "old.go", How: "gone"}, {Path: "new.go", How: "new"}}, changes)
	diff, err := made.Diff(changes[0])
	require.NoError(t, err)
	assert.Contains(t, diff, "-two\n+2\n")
	diff, err = made.Diff(changes[2])
	require.NoError(t, err)
	assert.Equal(t, "+new\n", diff)

	require.NoError(t, made.Discard())
	assert.NoDirExists(t, tree)
	assert.DirExists(t, other, "only its own")
	assert.FileExists(t, filepath.Join(top, "mine.txt"))
	assert.FileExists(t, filepath.Join(folder, "old.go"))
	require.NoError(t, made.Discard(), "once is enough")
	require.NoError(t, (&Build{Source: folder, Tree: other, Branch: second}).Discard())
	assert.NoDirExists(t, filepath.Join(top, ".claude"), "nothing is left of them")
	excluded, err := os.ReadFile(filepath.Join(top, ".git", "info", "exclude"))
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(string(excluded), "/.claude/worktrees/\n"), "said once")

	inPlace := &Build{Source: folder, Folder: folder, Base: state.Head}
	require.NoError(t, inPlace.Discard())
	assert.FileExists(t, filepath.Join(folder, "main.go"))
}

func TestBeginningARepository(t *testing.T) {
	repository(t) // for the names git needs
	folder := t.TempDir()
	write(t, filepath.Join(folder, "mine.txt"), "mine")
	assert.False(t, Look(folder).Repository)
	_, _, _, err := Copy(folder, "x")
	assert.Error(t, err)
	require.NoError(t, Found(folder))
	state := Look(folder)
	assert.NotEmpty(t, state.Head)
	assert.Equal(t, 1, state.Uncommitted, "the user's files are theirs to commit")
}

func TestTheLogKeepsWhatIsOfUse(t *testing.T) {
	made := &Build{}
	made.Add(Entry{Kind: Did, ID: "a", Text: "Run: go test"})
	made.Add(Entry{Kind: Says, Text: "Fine"})
	made.End("a", true, strings.Repeat("x", 2*detailLimit))
	assert.True(t, made.Log[0].Failed)
	assert.Less(t, len(made.Log[0].Result), detailLimit+100)
	made.End("gone", true, "")
	assert.False(t, made.Log[1].Failed)
}
