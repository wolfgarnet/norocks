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
// now; "" for where there was or is none. Unlike Diff it is for showing:
// nothing is left out around the changes.
func (build *Build) Texts(change Change) (before string, after string, err error) {
	fail := func(err error) (string, string, error) {
		return "", "", fmt.Errorf("%s can't be shown: %w", change.Path, err)
	}
	if change.How != "new" {
		// Its kind and size first: what is too large isn't read. A link has
		// the mode 120000 and a repository in this one 160000.
		listed, err := git(build.Folder, "ls-tree", "-l", "-z", build.Base, "--", ":(literal)"+change.Path)
		if err != nil {
			return fail(err)
		}
		described, _, _ := strings.Cut(listed, "\t")
		fields := strings.Fields(described)
		var size int
		switch {
		case len(fields) != 4 || !strings.HasPrefix(fields[0], "100"):
			return fail(ErrNotPlain)
		default:
			if _, err := fmt.Sscan(fields[3], &size); err != nil {
				return fail(err)
			}
		}
		if size > textLimit {
			return fail(ErrLarge)
		}
		if before, err = git(build.Folder, "cat-file", "blob", fields[2]); err != nil {
			return fail(err)
		}
	}
	if change.How != "gone" {
		path := filepath.Join(build.Folder, filepath.FromSlash(change.Path))
		info, err := os.Lstat(path)
		switch {
		case err != nil:
			return fail(err)
		case !info.Mode().IsRegular():
			return fail(ErrNotPlain)
		case info.Size() > textLimit:
			return fail(ErrLarge)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return fail(err)
		}
		after = string(data)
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
