package component

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/guide"
)

func files(paths ...string) []File {
	var made []File
	for _, each := range paths {
		made = append(made, File{Path: each})
	}
	return made
}

func TestAFileHasOneHome(t *testing.T) {
	all := files("README.md", "main.go", "store/disk.go", "store/old/disk.go", "web/page.go")
	made := &Map{Components: []*Component{
		{Name: "Keeping", Places: []string{"store", "gone.go", "../secret"}},
		{Name: "Old", Places: []string{"./store/old/", "main.go"}},
		{Name: "Again", Places: []string{"main.go"}},
		{Name: "Nowhere", Places: []string{"nothing/"}},
		{Name: "All", Places: []string{"."}},
	}}
	made.Settle(all)
	require.Len(t, made.Components, 2, "one without a file of its own is none")
	assert.Equal(t, []string{"store/"}, made.Components[0].Places)
	of, left := made.Divide(all)
	assert.Equal(t, files("store/disk.go"), of[made.Components[0]], "the nearest folder has it")
	assert.Equal(t, files("main.go", "store/old/disk.go"), of[made.Components[1]])
	assert.Equal(t, files("README.md", "web/page.go"), left)
}

func TestAFolderWhoseFilesAreOthersIsNoComponent(t *testing.T) {
	all := files("store/disk.go")
	made := &Map{Components: []*Component{{Name: "Folder", Places: []string{"store/"}}, {Name: "File", Places: []string{"store/disk.go"}}}}
	made.Settle(all)
	require.Len(t, made.Components, 1)
	assert.Equal(t, "File", made.Components[0].Name)
}

func TestWhatWasToldIsKept(t *testing.T) {
	said := guide.Explained{Told: map[guide.Level]*guide.Telling{guide.Plain: {Text: "kept"}}}
	before := &Map{Folder: "/a", At: 1, Components: []*Component{{Name: "Keeping", Places: []string{"a", "b"}, Explained: said}, {Name: "Other", Places: []string{"c"}, Explained: said}}}
	now := func(folder string) *Map {
		made := &Map{Folder: folder, Components: []*Component{{Name: "Other", Places: []string{"d"}}, {Name: "Keeping", Places: []string{"b", "a"}}}}
		made.Keep(before)
		return made
	}
	made := now("/a")
	assert.Nil(t, made.Components[0].Told, "it is of other files")
	assert.NotNil(t, made.Components[1].Told)
	assert.Equal(t, 2, made.At)
	assert.Nil(t, now("/b").Components[1].Told, "another application")
	made.At = 7
	assert.Nil(t, made.Component())
}
