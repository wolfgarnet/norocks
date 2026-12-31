package build

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// said runs git and gives what it says.
func said(t *testing.T, folder string, arguments ...string) string {
	t.Helper()
	output, err := git(folder, arguments...)
	require.NoError(t, err)
	return output
}

func paths(changes []Change) []string {
	var found []string
	for _, each := range changes {
		found = append(found, each.How+" "+each.Path)
	}
	return found
}

// built is a build in a copy, with something done in it.
func built(t *testing.T) (*Build, string) {
	t.Helper()
	top := repository(t)
	folder := filepath.Join(top, "app")
	state := Look(folder)
	tree, inside, branch, err := Copy(folder, "count")
	require.NoError(t, err)
	made := &Build{Source: folder, Folder: inside, Tree: tree, Branch: branch, Base: state.Head, Into: state.Branch}
	write(t, filepath.Join(inside, "main.go"), "one\n2\n")
	write(t, filepath.Join(inside, "new [1].go"), "new\n")
	require.NoError(t, os.Remove(filepath.Join(inside, "old.go")))
	return made, top
}

func TestCommittingOnlyWhatIsChosen(t *testing.T) {
	made, _ := built(t)
	write(t, filepath.Join(made.Folder, "left.txt"), "left\n")
	write(t, filepath.Join(made.Folder, "staged.txt"), "staged\n")
	write(t, filepath.Join(made.Tree, "beside.txt"), "beside\n")
	said(t, made.Folder, "add", "staged.txt")
	pending, err := made.Pending()
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"changed main.go", "gone old.go", "new new [1].go", "new left.txt", "new staged.txt"}, paths(pending))

	var chosen []Change
	for _, each := range pending {
		if each.Path != "left.txt" && each.Path != "staged.txt" {
			chosen = append(chosen, each)
		}
	}
	hook := filepath.Join(made.Source, "..", ".git", "hooks", "pre-commit")
	write(t, hook, "#!/bin/sh\necho 'the tests fail' >&2\nexit 1\n")
	require.NoError(t, os.Chmod(hook, 0o700))
	before := said(t, made.Folder, "status", "--porcelain")
	assert.ErrorContains(t, made.Commit(chosen, "Count"), "the tests fail")
	assert.Equal(t, before, said(t, made.Folder, "status", "--porcelain"), "all is as it was")
	require.NoError(t, os.Remove(hook))

	require.NoError(t, made.Commit(chosen, "Count to two\n\n# not a comment"))
	assert.Equal(t, "Count to two\n\n# not a comment\n\n", said(t, made.Folder, "log", "-1", "--format=%B"))
	stand, err := made.Stand()
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"new left.txt", "new staged.txt"}, paths(stand.Pending))
	assert.Equal(t, 1, stand.Outside)
	require.Len(t, stand.Commits, 1)
	assert.Contains(t, stand.Commits[0], "Count to two")
	assert.False(t, stand.Merged)
	assert.Error(t, made.Commit(nil, "Nothing"))
}

func commit(t *testing.T, made *Build) {
	t.Helper()
	pending, err := made.Pending()
	require.NoError(t, err)
	require.NoError(t, made.Commit(pending, "Count"))
}

func TestMergingAndRemovingTheCopy(t *testing.T) {
	made, top := built(t)
	// The spec was written in both places; the user's own work stays.
	write(t, filepath.Join(made.Folder, "spec.md"), "after\n")
	write(t, filepath.Join(made.Source, "spec.md"), "before\n")
	commit(t, made)
	_, err := made.RemoveCopy(made.Into)
	assert.ErrorIs(t, err, ErrUnmerged)
	assert.ErrorIs(t, made.Merge("other", ""), ErrElsewhere)
	assert.Error(t, made.Merge(made.Into, ""), "a file is in the way")
	assert.FileExists(t, filepath.Join(made.Source, "old.go"))

	require.NoError(t, made.Merge(made.Into, "spec.md"))
	data, err := os.ReadFile(filepath.Join(made.Source, "spec.md"))
	require.NoError(t, err)
	assert.Equal(t, "after\n", string(data))
	assert.NoFileExists(t, filepath.Join(made.Source, "old.go"))
	assert.FileExists(t, filepath.Join(top, "mine.txt"))
	stand, err := made.Stand()
	require.NoError(t, err)
	assert.True(t, stand.Merged)

	write(t, filepath.Join(made.Folder, "late.txt"), "late\n")
	_, err = made.RemoveCopy(made.Into)
	assert.Error(t, err, "there is something in it that is nowhere else")
	assert.FileExists(t, filepath.Join(made.Folder, "late.txt"))
	require.NoError(t, os.Remove(filepath.Join(made.Folder, "late.txt")))
	before, err := made.Changes()
	require.NoError(t, err)
	spread, err := made.Lines(before)
	require.NoError(t, err)
	end, err := made.RemoveCopy(made.Into)
	require.NoError(t, err)
	assert.NoDirExists(t, made.Tree)
	assert.Empty(t, said(t, top, "branch", "--list", made.Branch))

	made.Removed = true
	assert.False(t, made.Readable(), "of one removed before its end was kept")
	made.Last = end
	require.True(t, made.Past())
	// What comes after it, committed or not, is not the work's.
	write(t, filepath.Join(made.Source, "main.go"), "other\n")
	said(t, top, "commit", "-q", "-am", "Later")
	write(t, filepath.Join(made.Source, "later.go"), "later\n")
	after, err := made.Changes()
	require.NoError(t, err)
	assert.Equal(t, paths(before), paths(after))
	again, err := made.Lines(after)
	require.NoError(t, err)
	assert.Equal(t, spread, again)
	want := map[string][2]string{"new new [1].go": {"", "new\n"}, "changed main.go": {"", "one\n2\n"}, "gone old.go": {"", ""}}
	for _, each := range after {
		was, is, err := made.Texts(each)
		require.NoError(t, err, each.Path)
		if texts, told := want[each.How+" "+each.Path]; told {
			assert.Equal(t, texts[1], is, each.Path)
			assert.Equal(t, each.How == "new", was == "", each.Path)
		}
	}
	text, err := made.AtLast("main.go")
	require.NoError(t, err)
	assert.Equal(t, "one\n2\n", text)
	_, err = made.AtLast("later.go")
	assert.ErrorIs(t, err, ErrNotPlain)
}

func TestAConflictChangesNothing(t *testing.T) {
	made, top := built(t)
	write(t, filepath.Join(made.Folder, "spec.md"), "after\n")
	commit(t, made)
	write(t, filepath.Join(made.Source, "main.go"), "one\nzwei\n")
	said(t, top, "commit", "--quiet", "--all", "--message", "German")
	write(t, filepath.Join(made.Source, "spec.md"), "before\n")
	head, status := Look(top).Head, said(t, top, "status", "--porcelain")
	var conflict *Conflict
	require.True(t, errors.As(made.Merge(made.Into, "spec.md"), &conflict))
	assert.Equal(t, []string{"main.go"}, conflict.Files)
	assert.Equal(t, head, Look(top).Head)
	assert.Equal(t, status, said(t, top, "status", "--porcelain"))
	assert.FileExists(t, filepath.Join(made.Source, "spec.md"))

	// The user's own work in the way of a merge that would go well.
	said(t, top, "reset", "--quiet", "--hard", "HEAD~1")
	write(t, filepath.Join(made.Source, "main.go"), "my own\n")
	write(t, filepath.Join(made.Source, "spec.md"), "before\n")
	assert.Error(t, made.Merge(made.Into, "spec.md"))
	for name, want := range map[string]string{"main.go": "my own\n", "spec.md": "before\n"} {
		data, err := os.ReadFile(filepath.Join(made.Source, name))
		require.NoError(t, err)
		assert.Equal(t, want, string(data))
	}
}

func TestPushingABranch(t *testing.T) {
	made, top := built(t)
	commit(t, made)
	found, err := Destinations(top, made.Branch)
	require.NoError(t, err)
	assert.Empty(t, found)
	far := filepath.Join(t.TempDir(), "far.git")
	said(t, top, "init", "--quiet", "--bare", far)
	said(t, top, "remote", "add", "origin", far)
	said(t, top, "tag", "mine")

	found, err = Destinations(top, made.Branch)
	require.NoError(t, err)
	require.Len(t, found, 1)
	assert.True(t, found[0].New)
	assert.Len(t, found[0].Commits, 2)
	require.NoError(t, Push(top, found[0]))
	assert.Equal(t, made.Branch, filepath.ToSlash(said(t, far, "for-each-ref", "--format=%(refname:lstrip=2)"))[:len(made.Branch)])
	assert.NotContains(t, said(t, far, "for-each-ref"), "mine", "only the branch goes")
	found, err = Destinations(top, made.Branch)
	require.NoError(t, err)
	assert.False(t, found[0].New)
	assert.Empty(t, found[0].Commits)

	// Another has pushed there meanwhile: theirs isn't written over.
	said(t, top, "push", "--quiet", "--force", "origin", "HEAD:refs/heads/"+made.Branch)
	write(t, filepath.Join(top, "theirs.txt"), "theirs\n")
	said(t, top, "add", "theirs.txt")
	said(t, top, "commit", "--quiet", "--message", "Theirs")
	said(t, top, "push", "--quiet", "--force", "origin", "HEAD:refs/heads/"+made.Branch)
	assert.Error(t, Push(top, found[0]))
}

func TestAnAddressIsShownWithoutSecrets(t *testing.T) {
	assert.Equal(t, "https://example.com/farm.git", withoutSecrets("https://me:secret@example.com/farm.git"))
	for _, each := range []string{"git@example.com:me/farm.git", "ssh://git@example.com/farm.git", "/srv/farm.git"} {
		assert.Equal(t, each, withoutSecrets(each))
	}
}
