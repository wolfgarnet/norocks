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
	made.Components = Settle(made.Components, all, nil)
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
	made.Components = Settle(made.Components, all, nil)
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

func TestOneGoesDownAndUp(t *testing.T) {
	deep := &Component{Name: "Deep", Places: []string{"a/b/c.go"}}
	inner, other := &Component{Name: "Inner", Places: []string{"a/b/"}, Parts: []*Component{deep}}, &Component{Name: "Other", Places: []string{"a/d.go"}}
	outer := &Component{Name: "Outer", Places: []string{"a/"}, Parts: []*Component{other, inner}}
	made := &Map{Components: []*Component{{Name: "First"}, outer}}
	assert.Nil(t, made.Component())
	made.Show(deep)
	assert.Equal(t, 2, made.At)
	assert.Equal(t, 2, outer.At)
	assert.Same(t, deep, made.Component())
	assert.Equal(t, []*Component{outer, inner, deep}, made.Way(deep))
	holder, beside := made.Beside(inner)
	assert.Same(t, outer, holder)
	assert.Equal(t, []*Component{other, inner}, beside)
	made.Show(outer)
	assert.Same(t, outer, made.Component())
	holder, _ = made.Beside(outer)
	assert.Nil(t, holder)
	made.Show(nil)
	assert.Nil(t, made.Component())
	assert.Nil(t, made.Way(&Component{}))

	all := files("a/b/c.go", "a/b/e.go", "a/d.go", "a/f.go", "main.go")
	assert.Equal(t, files("a/b/c.go", "a/b/e.go"), made.Files(inner, all))
	assert.Equal(t, files("a/b/c.go"), made.Files(deep, all))
	assert.Equal(t, files("a/b/e.go"), made.Left(inner, all))
	assert.Equal(t, files("a/f.go"), made.Left(outer, all))
}

func TestALargeFileIsSharedByItsParts(t *testing.T) {
	all := files("big.go", "small.go")
	has := func(file string, name string) bool { return file == "big.go" && name != "gone" }
	found := Settle([]*Component{
		{Name: "Reading", Places: []string{"big.go#Read", "big.go#Scan", "big.go#gone"}},
		{Name: "Writing", Places: []string{"big.go#Write", "big.go#Read", "small.go"}},
		{Name: "Gone", Places: []string{"none.go#Read", "big.go#", "big.go#gone"}},
	}, all, has)
	require.Len(t, found, 2)
	assert.Equal(t, []string{"big.go#Read", "big.go#Scan"}, found[0].Places)
	assert.Equal(t, []string{"big.go#Write", "small.go"}, found[1].Places)
	of, left := divide(found, all)
	assert.Equal(t, files("big.go"), of[found[0]])
	assert.Equal(t, files("big.go", "small.go"), of[found[1]])
	assert.Empty(t, left)
}

func TestWhatIsSmallIsNotLookedInside(t *testing.T) {
	large := []File{{Path: "big.go", Size: smallest}}
	assert.True(t, (&Component{Places: []string{"big.go"}}).Divisible(large))
	assert.False(t, (&Component{Places: []string{"big.go#Read"}}).Divisible(large), "it is one thing")
	assert.True(t, (&Component{Places: []string{"big.go#Read", "big.go#Write"}}).Divisible(large))
	assert.False(t, (&Component{Places: []string{"a.go"}}).Divisible([]File{{Path: "a.go", Size: 90}}))
}

func TestWhatWasFoundInsideIsKept(t *testing.T) {
	part := &Component{Name: "Part", Places: []string{"a"}}
	old := &Component{Name: "Keeping", Places: []string{"a", "b"}, Parts: []*Component{part}, At: 1}
	before := &Map{At: 1, Components: []*Component{old}}
	made := &Map{Components: []*Component{{Name: "New", Places: []string{"c"}}, {Name: "Keeping", Short: "Anew.", Places: []string{"a", "b"}}}}
	made.Keep(before)
	assert.Same(t, old, made.Components[1], "what is under way for it still counts")
	assert.Equal(t, "Anew.", old.Short)
	assert.Same(t, part, made.Component())
}
