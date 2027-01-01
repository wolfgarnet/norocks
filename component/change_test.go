package component

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/part"
)

// shop is a small application, divided.
func shop() (*Map, []File) {
	pay := &Component{Name: "Paying", Places: []string{"pay/"}}
	pay.Parts = []*Component{{Name: "Taking", Places: []string{"pay/take.go"}}, {Name: "Giving back", Places: []string{"pay/back.go"}}}
	pay.Joins = &Joins{Uses: []Use{{From: "Taking", To: "Giving back"}}}
	made := &Map{Components: []*Component{pay, {Name: "Keeping", Places: []string{"disk.go", "old.go"}}, {Name: "Showing", Places: []string{"web/"}}}}
	made.Joins = &Joins{Uses: []Use{{From: "Showing", To: "Paying", Code: part.Spot{File: "web/page.go"}}, {From: "Paying", To: "Keeping", Code: part.Spot{File: "pay/take.go"}}, {From: "Showing", To: "Keeping", Code: part.Spot{File: "web/page.go"}}}}
	return made, files("disk.go", "old.go", "pay/back.go", "pay/take.go", "web/page.go")
}

func TestTheUsersNameStays(t *testing.T) {
	made, _ := shop()
	pay := made.Components[0]
	back := made.Shape()
	require.ErrorIs(t, made.Rename(pay, "keeping", ""), ErrNamed)
	require.NoError(t, made.Rename(pay, "Money", "All of it."))
	assert.Equal(t, "Money", made.Joins.Uses[0].To, "what joins it follows")
	assert.Equal(t, AsItWas, made.Found(nil, []*Component{{Name: "Paying", Places: []string{"pay/"}}, {Name: "Keeping", Places: []string{"old.go", "disk.go"}}, {Name: "Showing", Places: []string{"web/"}}}))
	assert.Equal(t, "Money", pay.Name)
	assert.Equal(t, Replaced, made.Found(nil, []*Component{{Name: "Paying", Short: "x", Places: []string{"pay/"}}, {Name: "The rest", Places: []string{"web/"}}}))
	assert.Equal(t, "All of it.", made.Components[0].Short)
	back()
	assert.Equal(t, "Paying", pay.Name)
	assert.Len(t, made.Components, 3)
	assert.Equal(t, "Paying", made.Joins.Uses[0].To)
}

func TestTwoAreJoined(t *testing.T) {
	made, all := shop()
	pay, keep := made.Components[0], made.Components[1]
	_, err := made.Merge(pay, keep, "Showing", "")
	require.ErrorIs(t, err, ErrNamed)
	back := made.Shape()
	both, err := made.Merge(pay, keep, "Paying", "Money, kept.")
	require.NoError(t, err)
	assert.Equal(t, []*Component{pay, keep}, both.Parts, "what was told of them stays")
	assert.Len(t, made.Files(both, all), 4)
	assert.Len(t, made.Files(keep, all), 2)
	assert.Len(t, both.Joins.Uses, 1)
	require.Len(t, made.Joins.Uses, 1, "each pair is joined once")
	assert.Equal(t, "Paying", made.Joins.Uses[0].To)
	assert.True(t, made.Own)
	back()
	assert.Len(t, made.Components, 3)
	assert.False(t, made.Own)
}

func TestAPartIsTakenOut(t *testing.T) {
	made, all := shop()
	pay := made.Components[0]
	part := pay.Parts[1]
	require.NoError(t, made.TakeOut(part, all))
	assert.Same(t, part, made.Components[1], "beside what it was in")
	assert.Equal(t, files("pay/back.go"), made.Files(part, all))
	assert.Equal(t, files("pay/take.go"), made.Files(pay, all))
	assert.Nil(t, made.Joins, "what it uses there isn't known")
	assert.Empty(t, pay.Joins.Uses)

	// A folder within one that names its files singly takes them along.
	one := &Component{Name: "All", Places: []string{"a/b.go", "c.go"}, Parts: []*Component{{Name: "Inner", Places: []string{"a/"}}}}
	made = &Map{Components: []*Component{one}}
	require.NoError(t, made.TakeOut(one.Parts[0], files("a/b.go", "c.go")))
	assert.Equal(t, files("a/b.go"), made.Files(made.Components[1], files("a/b.go", "c.go")))

	one = &Component{Name: "All", Places: []string{"c.go"}, Parts: []*Component{{Name: "Inner", Places: []string{"c.go"}}}}
	made = &Map{Components: []*Component{one}}
	require.ErrorContains(t, made.TakeOut(one.Parts[0], files("c.go")), "nothing left")
	assert.Len(t, one.Parts, 1, "all is as it was")
	assert.Equal(t, []string{"c.go"}, one.Places)
}

func TestAFileIsMoved(t *testing.T) {
	made, all := shop()
	pay, keep := made.Components[0], made.Components[1]
	require.NoError(t, made.Move(nil, File{Path: "pay/take.go"}, keep, all))
	assert.Len(t, made.Files(keep, all), 3)
	assert.Equal(t, files("pay/back.go"), made.Files(pay, all), "out of its folder")
	assert.Len(t, made.Joins.Uses, 2, "what the file showed is of another now")
	require.NoError(t, made.Move(nil, File{Path: "pay/take.go"}, pay, all))
	assert.Equal(t, []string{"pay/"}, pay.Places, "back in its folder it needs no name")
	require.ErrorContains(t, made.Move(nil, File{Path: "web/page.go"}, keep, all), "nothing left")
	assert.Len(t, made.Files(made.Components[2], all), 1)

	require.ErrorIs(t, made.Move(nil, File{Path: "old.go"}, &Component{Name: "Paying"}, all), ErrNamed)
	old := &Component{Name: "Old"}
	require.NoError(t, made.Move(nil, File{Path: "old.go"}, old, all))
	assert.Equal(t, files("old.go"), made.Files(old, all))
	require.NoError(t, made.Move(pay, File{Path: "pay/take.go"}, &Component{Name: "New"}, files("pay/take.go", "pay/back.go")[:0]), "nothing is known of files that aren't listed")
}

func TestWhatIsRemovedIsInNone(t *testing.T) {
	made, all := shop()
	keep := made.Components[1]
	require.NoError(t, made.Remove(keep))
	require.ErrorIs(t, made.Remove(keep), ErrGone)
	_, left := made.Divide(all)
	assert.Equal(t, files("disk.go", "old.go"), left)
	assert.Len(t, made.Joins.Uses, 1)
}

func TestClaudeOnlySuggestsToChangeWhatIsTheUsers(t *testing.T) {
	made, all := shop()
	require.NoError(t, made.Remove(made.Components[1]))
	pay := made.Components[0]
	found := []*Component{{Name: "Paying", Places: []string{"pay/"}}, {Name: "Everything", Places: []string{"web/", "disk.go"}}}
	assert.Equal(t, OnlySuggested, made.Found(nil, found))
	assert.Len(t, made.Components, 2)
	assert.Equal(t, []*Component{pay, nil}, made.Matched(nil, made.SuggestedIn(nil)))
	assert.Len(t, made.Split(nil, found, all)[found[1]], 2)
	made.Take(nil, made.SuggestedIn(nil))
	assert.Same(t, pay, made.Components[0])
	assert.Equal(t, "Everything", made.Components[1].Name)
	assert.False(t, made.Own)
	assert.Empty(t, made.Suggested)
	assert.Nil(t, made.Joins)
}

func TestANumberStaysWithItsComponent(t *testing.T) {
	made, _ := shop()
	made.Number()
	pay := made.Components[0]
	id, last := pay.ID, made.LastID
	assert.Equal(t, 5, last)
	assert.Same(t, pay.Parts[1], made.Find(pay.Parts[1].ID))
	require.NoError(t, made.Rename(pay, "Money", ""))
	made.Found(nil, []*Component{{Name: "Paying", Places: []string{"pay/"}}, {Name: "The rest", Places: []string{"web/"}}})
	assert.Same(t, pay, made.Find(id))
	assert.Equal(t, last+1, made.Components[1].ID, "a number isn't given again")
	assert.Nil(t, made.Find(99))
}
