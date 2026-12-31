package build

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// textLimit is the largest file whose text is read to be shown, in bytes.
const textLimit = 2 << 20

// Why the lines of a change can't be shown.
var (
	ErrLarge     = errors.New("it is too large to show")
	ErrBinary    = errors.New("it isn't text")
	ErrNotPlain  = errors.New("it is no plain file")
	ErrEmpty     = errors.New("there is nothing in it")
	ErrUnchanged = errors.New("its text is as it was")
)

// Texts are a changed file whole, as it was when the build began and as it is
// now, or was when the work ended if its copy is gone; "" for where there was or is none. Unlike Diff it is for showing:
// nothing is left out around the changes.
func (build *Build) Texts(change Change) (before string, after string, err error) {
	fail := func(err error) (string, string, error) {
		return "", "", fmt.Errorf("%s can't be shown: %w", change.Path, err)
	}
	if change.How != "new" {
		if before, err = build.blob(build.Base, change.Path); err != nil {
			return fail(err)
		}
	}
	if change.How != "gone" {
		if build.Past() {
			after, err = build.blob(build.Last, change.Path)
		} else {
			after, err = build.now(change.Path)
		}
		if err != nil {
			return fail(err)
		}
	}
	switch {
	case bytes.IndexByte([]byte(before), 0) >= 0 || bytes.IndexByte([]byte(after), 0) >= 0:
		return fail(ErrBinary)
	case before == "" && after == "":
		return fail(ErrEmpty)
	case before == after:
		return fail(ErrUnchanged)
	}
	return strings.ToValidUTF8(before, "?"), strings.ToValidUTF8(after, "?"), nil
}

// blob is a file's text in a commit. Its kind and size come first: what is too
// large isn't read.
func (build *Build) blob(commit string, path string) (string, error) {
	folder, _ := build.since()
	// A link has the mode 120000 and a repository in this one 160000.
	listed, err := git(folder, "ls-tree", "-l", "-z", commit, "--", ":(literal)"+path)
	if err != nil {
		return "", err
	}
	described, _, _ := strings.Cut(listed, "\t")
	fields := strings.Fields(described)
	if len(fields) != 4 || !strings.HasPrefix(fields[0], "100") {
		return "", ErrNotPlain
	}
	var size int
	if _, err := fmt.Sscan(fields[3], &size); err != nil {
		return "", err
	}
	if size > textLimit {
		return "", ErrLarge
	}
	return git(folder, "cat-file", "blob", fields[2])
}

// now is a file's text in the build's folder.
func (build *Build) now(path string) (string, error) {
	path = filepath.Join(build.Folder, filepath.FromSlash(path))
	info, err := os.Lstat(path)
	switch {
	case err != nil:
		return "", err
	case !info.Mode().IsRegular():
		return "", ErrNotPlain
	case info.Size() > textLimit:
		return "", ErrLarge
	}
	data, err := os.ReadFile(path)
	return string(data), err
}

// AtLast is a file's text at the commit the work ended at, for work whose copy
// is gone.
func (build *Build) AtLast(path string) (string, error) {
	text, err := build.blob(build.Last, path)
	if err == nil && strings.IndexByte(text, 0) >= 0 {
		err = ErrBinary
	}
	if err != nil {
		return "", fmt.Errorf("%s can't be shown: %w", path, err)
	}
	return strings.ReplaceAll(strings.ToValidUTF8(text, "?"), "\r\n", "\n"), nil
}
