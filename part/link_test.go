package part

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// labels are a part's links as they show, with what they lead to.
func labels(board *Board, id string) []string {
	var found []string
	for _, each := range board.Relations(id) {
		found = append(found, each.Label(board.Find(id))+" "+each.Other.ID)
	}
	return found
}

func TestPartsOfAReplyLinkToEachOther(t *testing.T) {
	board := &Board{}
	named := board.Add(
		Part{Kind: Requirement, Title: "Works offline", Links: []Link{
			{Kind: ComesFrom, To: "new-2"}, {Kind: DependsOn, To: "new-2"}, {To: "new-1"}, {To: "nothing"},
		}, Ref: "new-1"},
		Part{Kind: Question, Title: "Is there signal?", Ref: "new-2", Links: []Link{{To: "new-1"}}},
		Part{Kind: Risk, Title: "A phone is lost", Links: []Link{{Kind: Conflicts, To: "new-1", Why: "One copy"}}},
	)
	assert.Equal(t, map[string]string{"new-1": "part-1", "new-2": "part-2"}, named)
	assert.Equal(t, []string{"Comes from part-2", "Conflicts with part-3"}, labels(board, "part-1"), "one between the same two, and none to itself")
	assert.Equal(t, []string{"Shapes part-1"}, labels(board, "part-2"))
	assert.Empty(t, board.Find("part-1").Ref)
	require.NoError(t, board.Drop("part-3"))
	assert.Equal(t, []string{"Comes from part-2"}, labels(board, "part-1"), "what is ruled out weighs nothing")

	board.AddTo(Listed, Part{Kind: Iteration, Title: "Writing", Links: []Link{{Kind: ComesFrom, To: "part-1"}}})
	assert.Equal(t, []string{"Builds part-1"}, labels(board, "part-4"))
	assert.Contains(t, labels(board, "part-1"), "Built by part-4")
}

func TestTheProductManagersLinksStand(t *testing.T) {
	board := &Board{}
	board.Add(Part{Kind: Decision, Title: "a"}, Part{Kind: Decision, Title: "b", Links: []Link{{To: "part-1"}}}, Part{Kind: Decision, Title: "c"})
	before := board.Snapshot()
	require.NoError(t, board.Unlink("part-1", "part-2"), "from either end")
	assert.Empty(t, board.Relations("part-2"))
	assert.Zero(t, board.LinkAll(map[string][]Link{"part-2": {{To: "part-1"}}}), "not brought back")
	require.NoError(t, board.Link("part-2", Link{Kind: DependsOn, To: "part-1", Why: " mine "}))
	require.NoError(t, board.Link("part-2", Link{Kind: DependsOn, To: "part-3"}))
	assert.Equal(t, Link{Kind: DependsOn, To: "part-1", Why: "mine", Mine: true}, board.Find("part-2").Links[0])
	assert.Zero(t, board.Unsent(), "a link settles nothing")

	require.NoError(t, board.Unlink("part-2", "part-3"))
	require.NoError(t, board.Propose("part-2", Proposal{Version: &Version{Title: "b2", Links: []Link{{To: "part-1"}, {To: "part-3"}, {To: "gone"}}}}))
	require.NoError(t, board.Use("part-2"))
	assert.Equal(t, []string{"Depends on part-1"}, labels(board, "part-2"), "a new version keeps them")
	assert.Empty(t, board.Find("part-2").Earlier[0].Links)

	require.ErrorIs(t, board.Link("part-1", Link{To: "part-1"}), ErrNotAllowed)
	require.ErrorIs(t, board.Link("part-1", Link{To: "gone"}), ErrNotFound)
	require.ErrorIs(t, board.Unlink("part-1", "part-3"), ErrNotFound)
	board.Return(before)
	assert.Equal(t, []string{"Comes from part-1"}, labels(board, "part-2"))
}

func TestANewVersionsLinks(t *testing.T) {
	board := &Board{}
	board.Add(Part{Kind: Decision, Title: "a"}, Part{Kind: Decision, Title: "b", Links: []Link{{To: "part-1"}}}, Part{Kind: Decision, Title: "c"})
	require.NoError(t, board.Rewrite("part-2", "b2", ""))
	assert.Equal(t, []string{"Comes from part-1"}, labels(board, "part-2"), "other words relate as before")
	require.NoError(t, board.Propose("part-2", Proposal{Version: &Version{Title: "b3"}}))
	require.NoError(t, board.Use("part-2"))
	assert.Equal(t, []string{"Comes from part-1"}, labels(board, "part-2"), "none said is no change")
	require.NoError(t, board.Propose("part-2", Proposal{Version: &Version{Title: "b4", Links: []Link{{Kind: Conflicts, To: "part-3"}}}}))
	require.NoError(t, board.Use("part-2"))
	assert.Equal(t, []string{"Conflicts with part-3"}, labels(board, "part-2"))
}

func TestWhatCameOfAPartIsLinkedToIt(t *testing.T) {
	board := &Board{}
	board.Add(Part{Kind: Requirement, Title: "a and b"}, Part{Kind: Question, Title: "c?"})
	require.NoError(t, board.Divide("part-1", []Part{
		{Title: "a", Kind: Requirement, Ref: "x"}, {Title: "b", Kind: Requirement, Links: []Link{{Kind: DependsOn, To: "x"}, {To: "part-1"}}},
	}))
	assert.Equal(t, []string{"Shapes part-3", "Shapes part-4"}, labels(board, "part-1"))
	assert.Equal(t, []string{"Comes from part-1", "Depends on part-3"}, labels(board, "part-4"))
	assert.ErrorIs(t, board.Unlink("part-4", "part-1"), ErrNotFound)
	assert.ErrorIs(t, board.Link("part-4", Link{To: "part-1"}), ErrNotAllowed)
}

func TestLinksToPartsGoneAreDroppedWhenRead(t *testing.T) {
	data := []byte(`[{"id":"part-1","kind":"note","state":"open","title":"a","links":[{"kind":"conflicts_with","to":"part-2"},{"kind":"depends_on","to":"part-9"}],"unlinked":["part-8"]},{"id":"part-2","kind":"note","state":"open","title":"b"}]`)
	var parts []*Part
	require.NoError(t, json.Unmarshal(data, &parts))
	board := Restore(parts, nil)
	assert.Equal(t, []Link{{Kind: Conflicts, To: "part-2"}}, board.Find("part-1").Links)
	assert.Empty(t, board.Find("part-1").Unlinked)
	assert.True(t, board.Linked())
}
