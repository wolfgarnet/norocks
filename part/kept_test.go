package part

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPlanIsKeptAndPutBack(t *testing.T) {
	board := &Board{}
	job := board.AddJob("Pictures", "Larger ones")
	board.AddTo(job, Part{Kind: Step, Title: "They are checked"}, Part{Kind: Decision, Title: "4 MB each"})
	step, choice := board.In(job).Parts[0].ID, board.In(job).Parts[1].ID
	require.NoError(t, board.Accept(step))
	require.NoError(t, board.Accept(choice))
	board.Understood(job, "Larger pictures")

	same := []Part{{Kind: Step, Title: "They  are checked"}, {Kind: Step, Title: "And more"}}
	assert.False(t, board.Loses(job, same))
	other := []Part{{Kind: Step, Title: "They move"}}
	assert.True(t, board.Loses(job, other))

	kept := board.Keep(job)
	board.Replan(job, other)
	board.Understood(job, "They move")
	steps, accepted := kept.Steps()
	assert.Equal(t, []int{1, 1}, []int{steps, accepted})

	board.PutBack(job, kept)
	assert.Equal(t, Accepted, board.Find(step).State)
	assert.Equal(t, Accepted, board.Find(choice).State)
	assert.Len(t, board.In(job).Parts, 2)
	assert.Equal(t, "Larger pictures", board.Find(job).Meaning)
	assert.Equal(t, "Larger ones", board.Find(job).Body)
}

func TestAnIDGoneIsNotGivenAgain(t *testing.T) {
	board := &Board{}
	board.Add(Part{Kind: Note, Title: "one"}, Part{Kind: Note, Title: "two"})
	board.Remove(func(each *Part) bool { return each.ID == "part-2" })
	again := Restore(board.Parts, nil)
	again.Used("part-2")
	again.Add(Part{Kind: Note, Title: "three"})
	assert.NotNil(t, again.Find("part-3"))
	assert.Equal(t, 3, again.Last())
}
