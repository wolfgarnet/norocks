package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheTextsOfAChange(t *testing.T) {
	folder := filepath.Join(repository(t), "app")
	made := &Build{Folder: folder, Base: Look(folder).Head}
	write(t, filepath.Join(folder, "main.go"), "one\n2\n")
	write(t, filepath.Join(folder, "new [1].go"), "new\n")
	write(t, filepath.Join(folder, "empty"), "")
	write(t, filepath.Join(folder, "picture"), "a\x00b")
	write(t, filepath.Join(folder, "large"), strings.Repeat("x", textLimit+1))
	require.NoError(t, os.Symlink("main.go", filepath.Join(folder, "link")))
	for name, each := range map[string]struct {
		change Change
		before string
		after  string
		err    error
	}{
		"changed":              {Change{Path: "main.go", How: "changed"}, "one\ntwo\n", "one\n2\n", nil},
		"one git doesn't know": {Change{Path: "new [1].go", How: "new"}, "", "new\n", nil},
		"gone":                 {Change{Path: "main.go", How: "gone"}, "one\ntwo\n", "", nil},
		"empty":                {Change{Path: "empty", How: "new"}, "", "", ErrEmpty},
		"no text":              {Change{Path: "picture", How: "new"}, "", "", ErrBinary},
		"too large":            {Change{Path: "large", How: "new"}, "", "", ErrLarge},
		"a link":               {Change{Path: "link", How: "new"}, "", "", ErrNotPlain},
		"as it was":            {Change{Path: "old.go", How: "changed"}, "", "", ErrUnchanged},
	} {
		t.Run(name, func(t *testing.T) {
			before, after, err := made.Texts(each.change)
			require.ErrorIs(t, err, each.err)
			assert.Equal(t, each.before, before)
			assert.Equal(t, each.after, after)
		})
	}
}
