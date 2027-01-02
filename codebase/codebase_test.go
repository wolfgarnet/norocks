package codebase

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func write(t *testing.T, folder string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(folder, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	}
}

var some = map[string]string{
	"main.go": "package main\r\n", "sub/deep/a.go": "a", ".env": "SECRET=1", "sub/.env.local": "SECRET=1", "server.PEM": "x",
	"node_modules/x/index.js": "x", "ignored.log": "x", ".gitignore": "ignored.log\nnode_modules\n",
}

func TestFilesWithoutGit(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, some)
	files, more, err := Files(folder)
	require.NoError(t, err)
	assert.False(t, more)
	assert.Equal(t, []string{".gitignore", "ignored.log", "main.go", "sub/deep/a.go"}, files)

	_, _, err = Files(filepath.Join(folder, "gone"))
	assert.Error(t, err)
}

func TestFilesAsGitHasThem(t *testing.T) {
	folder := t.TempDir()
	write(t, folder, some)
	require.NoError(t, exec.Command("git", "-C", folder, "init", "-q").Run())
	files, _, err := Files(folder)
	require.NoError(t, err)
	assert.Equal(t, []string{".gitignore", "main.go", "sub/deep/a.go"}, files, "what git ignores is left out")
	files, _, err = Files(filepath.Join(folder, "sub"))
	require.NoError(t, err)
	assert.Equal(t, []string{"deep/a.go"}, files, "from the folder connected")
}

func TestReadStaysInTheFolder(t *testing.T) {
	outside, folder := t.TempDir(), t.TempDir()
	write(t, outside, map[string]string{"other.txt": "other"})
	write(t, folder, some)
	write(t, folder, map[string]string{"image.png": "\x89PNG\x00", "large.txt": strings.Repeat("x", sizeLimit+1)})
	require.NoError(t, os.Symlink(filepath.Join(outside, "other.txt"), filepath.Join(folder, "link.txt")))
	require.NoError(t, os.Symlink(".env", filepath.Join(folder, "settings.txt")))
	require.NoError(t, os.Symlink(outside, filepath.Join(folder, "elsewhere")))

	text, err := Read(folder, "main.go")
	require.NoError(t, err)
	assert.Equal(t, "package main\n", text)
	for _, path := range []string{"../" + filepath.Base(outside) + "/other.txt", "link.txt", "settings.txt", "elsewhere/other.txt", "sub", "gone"} {
		_, err := Read(folder, path)
		assert.Error(t, err, path)
	}
	for path, want := range map[string]error{"image.png": ErrBinary, "large.txt": ErrLarge, ".env": ErrUnread, "sub/.env.local": ErrUnread} {
		_, err := Read(folder, path)
		assert.ErrorIs(t, err, want, path)
	}
	files, _, err := Files(folder)
	require.NoError(t, err)
	assert.NotContains(t, files, "link.txt")
	assert.NotContains(t, files, "settings.txt")
}

func TestAStampFollowsTheFile(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "a.go")
	require.NoError(t, os.WriteFile(path, []byte("one"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(folder, ".env"), []byte("key"), 0o600))
	before := Stamp(folder, "a.go")
	assert.NotEmpty(t, before)
	assert.Equal(t, before, Stamp(folder, "a.go"))
	require.NoError(t, os.WriteFile(path, []byte("other"), 0o600))
	assert.NotEqual(t, before, Stamp(folder, "a.go"))
	for _, each := range []string{".env", "gone.go", "../a.go", "."} {
		assert.Empty(t, Stamp(folder, each), each)
	}
}

func TestWhatIsThere(t *testing.T) {
	folder := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(folder, "games"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(folder, "a.md"), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(folder, ".env"), nil, 0o600))
	for path, there := range map[string]bool{"a.md": true, "games/": true, "games": true, "a.md/": false, "b.md": false, "": false, "../": false, "/": false, ".env": false} {
		assert.Equal(t, there, There(folder, path), path)
	}
}
