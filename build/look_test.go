package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestThePrintFollowsTheWork(t *testing.T) {
	top := repository(t)
	folder := filepath.Join(top, "app")
	made := &Build{Source: folder, Folder: folder, Base: Look(folder).Head}
	print := func() string {
		found, err := made.Print()
		require.NoError(t, err)
		return found
	}
	seen := map[string]bool{print(): true}
	fresh := func(what string) {
		now := print()
		assert.False(t, seen[now], what)
		assert.Equal(t, now, print())
		seen[now] = true
	}
	write(t, filepath.Join(folder, "new.go"), "new\n")
	fresh("a new file")
	write(t, filepath.Join(folder, "new.go"), "now\n")
	fresh("other words in it, as long")
	require.NoError(t, os.Chmod(filepath.Join(folder, "new.go"), 0o700))
	fresh("a file that can be run")
	require.NoError(t, os.Remove(filepath.Join(folder, "old.go")))
	fresh("a file gone")
	require.NoError(t, os.Symlink("nowhere", filepath.Join(folder, "link")))
	fresh("a link")
}

func TestShowingChangesLeavesOutWhatItMust(t *testing.T) {
	top := repository(t)
	folder := filepath.Join(top, "app")
	made := &Build{Folder: folder, Base: Look(folder).Head}
	write(t, filepath.Join(folder, ".env"), "SECRET=1\n")
	write(t, filepath.Join(folder, "image.bin"), "a\x00b")
	write(t, filepath.Join(folder, "long.txt"), strings.Repeat("long\n", 100))
	write(t, filepath.Join(folder, "main.go"), "one\n2\n")
	shown, out, err := made.Show(300, func(path string) bool { return path == ".env" })
	require.NoError(t, err)
	require.Len(t, shown, 1)
	assert.Equal(t, "main.go", shown[0].Path)
	assert.Contains(t, shown[0].Diff, "+2")
	assert.ElementsMatch(t, []string{".env", "image.bin", "long.txt"}, out)
}

func TestNewLibraries(t *testing.T) {
	top := repository(t)
	folder := filepath.Join(top, "app")
	write(t, filepath.Join(folder, "go.mod"), "module farm\n\ngo 1.26\n\nrequire example.com/old v1.0.0\n")
	_, err := git(folder, "add", ".")
	require.NoError(t, err)
	_, err = git(folder, "commit", "-q", "-m", "Second")
	require.NoError(t, err)
	made := &Build{Folder: folder, Base: Look(folder).Head}
	write(t, filepath.Join(folder, "go.mod"), "module farm\n\ngo 1.26\n\nrequire (\n\texample.com/old v1.2.0\n\texample.com/new/v2 v2.0.0\n\texample.com/brought v1.0.0 // indirect\n)\n")
	write(t, filepath.Join(folder, "web", "package.json"), `{"name":"web","dependencies":{"left-pad":"1"},"devDependencies":{"@types/node":"2"}}`)
	found, err := made.Libraries()
	require.NoError(t, err)
	assert.Equal(t, []string{"@types/node", "example.com/new/v2", "left-pad"}, found)

	assert.Equal(t, []string{"flask", "requests"}, requirements("# web\nFlask==3\n-r other.txt\nrequests[socks]>=2\n"))
	assert.Equal(t, []string{"serde", "tokio"}, tables("[package]\nname = \"farm\"\n[dependencies]\nserde = \"1\"\n[dependencies.tokio]\nversion = \"1\"\n[profile.release]\nlto = true\n"))
	assert.Equal(t, []string{"httpx", "rich"}, tables("[project]\nname = \"farm\"\ndependencies = [\n  \"httpx[http2]>=1\",\n  \"rich\",\n]\nreadme = \"x\"\n"))
}

func TestChecksAreAsTheyWentLast(t *testing.T) {
	made := &Build{}
	for _, each := range []struct {
		command string
		failed  bool
	}{{"go test ./...", true}, {"ls", false}, {"go vet ./...", false}, {"go test ./...", false}, {"cat latest.txt", true}} {
		made.Add(Entry{Kind: Did, ID: each.command, Ran: each.command})
		made.End(each.command, each.failed, "")
	}
	assert.Equal(t, []Check{{Command: "go vet ./..."}, {Command: "go test ./..."}}, made.Checks())
	assert.Empty(t, made.LastSaid())
	made.Add(Entry{Kind: Says, Text: "Done"})
	assert.Equal(t, "Done", made.LastSaid())
	made.Add(Entry{Kind: You, Text: "More"})
	assert.Empty(t, made.LastSaid(), "it was about the work before")
}
