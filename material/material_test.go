package material

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhatCanGoAlong(t *testing.T) {
	folder := t.TempDir()
	file := func(name string, text string) Material {
		path := filepath.Join(folder, name)
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
		return OfFile(path)
	}
	notes := file("notes.md", "# Notes")
	given, err := Gather([]Material{notes, {Name: "Pasted", Text: "words"}})
	require.NoError(t, err)
	assert.Equal(t, []Given{{Name: "notes.md", Path: notes.Path, Text: "# Notes"}, {Name: "Pasted", Text: "words"}}, given)

	file("notes.md", "changed")
	text, err := notes.Read()
	require.NoError(t, err)
	assert.Equal(t, "changed", text, "read when it is sent")

	secret := file(".env", "KEY=1")
	link := filepath.Join(folder, "innocent.txt")
	require.NoError(t, os.Symlink(secret.Path, link))
	for want, each := range map[error]Material{
		ErrSecret: secret, ErrBinary: file("a.pdf", "%PDF-1.7"), ErrLarge: file("large.txt", strings.Repeat("x", oneLimit+1)),
	} {
		_, err := each.Read()
		assert.ErrorIs(t, err, want)
	}
	_, err = OfFile(link).Read()
	assert.ErrorIs(t, err, ErrSecret)
	_, err = OfFile(folder).Read()
	assert.Error(t, err)
	_, err = Gather([]Material{OfFile(filepath.Join(folder, "gone.md"))})
	assert.ErrorContains(t, err, "gone.md")
	half := Material{Name: "x", Text: strings.Repeat("x", oneLimit)}
	_, err = Gather([]Material{half, half, half})
	assert.ErrorIs(t, err, ErrTotal)
}
