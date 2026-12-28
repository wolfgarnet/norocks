package part

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhatAReviewAsksToBeDifferent(t *testing.T) {
	scope := Review("one")
	board := &Board{}
	board.AddTo(Listed, Part{ID: "one", Kind: Iteration, Title: "The time"})
	board.AddTo("one", Part{ID: "step", Kind: Step, Title: "Digits", State: Accepted})
	for _, id := range []string{"agreed", "other", "gone", "wrong"} {
		board.AddTo(scope, Part{ID: id, Kind: Decision, Title: id, Choices: []string{"Another way"}})
	}
	board.AddTo(scope, Part{ID: "known", Kind: Risk, Title: "Slow"}, Part{ID: "stated", Kind: Requirement, Title: "Stated"})
	assert.Equal(t, Decision, board.Find("stated").Kind, "it has to be agreed to")
	require.NoError(t, board.Accept("agreed"))
	require.NoError(t, board.Choose("other", "Another way"))
	require.NoError(t, board.Drop("gone"))
	require.NoError(t, board.Object("wrong", "Too small"))
	require.NoError(t, board.Drop("known"))

	ids := func(again bool) []string {
		var found []string
		for _, each := range board.ToCarryOut(scope, again) {
			found = append(found, each.ID)
		}
		return found
	}
	assert.Equal(t, []string{"other", "gone", "wrong"}, ids(false))
	board.Send(scope)
	board.Sent(true)
	assert.Empty(t, ids(false))
	assert.Equal(t, []string{"wrong"}, ids(true), "it is still objected to")

	assert.True(t, board.Planned("one"), "the review leaves the plan settled")
	assert.Equal(t, "Iteration 1: The time · the work", board.ScopeName(scope))
	board.Remove(func(each *Part) bool { return each.ID == "one" })
	assert.Empty(t, board.Parts, "a review goes with its iteration")
}
