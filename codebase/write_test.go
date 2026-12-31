package codebase

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWritingASpec(t *testing.T) {
	folder := t.TempDir()
	const place = "docs/clock/spec.md"
	read := func() string {
		data, err := os.ReadFile(filepath.Join(folder, place))
		require.NoError(t, err)
		return string(data)
	}
	require.NoError(t, WriteFile(folder, place, "first", "", false))
	assert.Equal(t, "first", read())
	require.NoError(t, WriteFile(folder, place, "second", Sum("first"), false), "as this app left it")

	require.NoError(t, os.WriteFile(filepath.Join(folder, place), []byte("by hand"), 0o600))
	require.NoError(t, os.Chmod(filepath.Join(folder, place), 0o600))
	assert.ErrorIs(t, WriteFile(folder, place, "third", Sum("second"), false), ErrOthers)
	assert.Equal(t, "by hand", read())
	require.NoError(t, WriteFile(folder, place, "third", Sum("second"), true))
	assert.Equal(t, "third", read())
	info, err := os.Stat(filepath.Join(folder, place))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "its mode kept")
	entries, err := os.ReadDir(filepath.Join(folder, "docs", "clock"))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "nothing left beside it")

	sum, err := SumOf(folder, place)
	require.NoError(t, err)
	assert.Equal(t, Sum("third"), sum)
	sum, err = SumOf(folder, "gone.md")
	require.NoError(t, err)
	assert.Empty(t, sum)
}

func TestASpecStaysInTheFolder(t *testing.T) {
	folder, outside := t.TempDir(), t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(folder, "docs")))
	require.NoError(t, os.WriteFile(filepath.Join(outside, "mine.md"), []byte("mine"), 0o600))
	require.NoError(t, os.Symlink(filepath.Join(outside, "mine.md"), filepath.Join(folder, "link.md")))
	for _, place := range []string{"../spec.md", "/tmp/spec.md", "docs/spec.md", "link.md", "spec.go", ".git/spec.md", ""} {
		assert.Error(t, WriteFile(folder, place, "x", "", true), place)
	}
	entries, err := os.ReadDir(outside)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
	data, err := os.ReadFile(filepath.Join(outside, "mine.md"))
	require.NoError(t, err)
	assert.Equal(t, "mine", string(data))
}

func TestOnlyOneBoxIsTicked(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "plan.md")
	require.NoError(t, os.WriteFile(path, []byte("- [ ] a [ ]\r\n- [ ] b"), 0o600))
	require.NoError(t, Tick(folder, "plan.md", 1, "- [ ] a [ ]"))
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "- [x] a [ ]\r\n- [ ] b", string(data))
	for name, failure := range map[string]error{
		"another line": Tick(folder, "plan.md", 2, "- [ ] c"), "ticked": Tick(folder, "plan.md", 1, "- [x] a [ ]"), "no such line": Tick(folder, "plan.md", 9, "- [ ] b"),
		"outside": Tick(folder, "../plan.md", 2, "- [ ] b"), "none there": Tick(folder, "other.md", 1, "- [ ] b"),
	} {
		require.Error(t, failure, name)
	}
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, data, after)
}
