package part

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTakingWorkIntoTheSpec(t *testing.T) {
	board := &Board{}
	job := board.AddJob("Digital", "Make it digital")
	board.Understood(job, "Digits in place of hands")
	board.Find(job).Agreed = true
	board.Understood(job, "Digits  in place of\nhands")
	assert.True(t, board.Find(job).Agreed, "the same words")
	board.Understood(job, "")
	assert.True(t, board.Find(job).Agreed)
	board.Understood(job, "Digits beside the hands")
	assert.False(t, board.Find(job).Agreed)

	board.AddTo(job,
		Part{ID: "colour", Kind: Question, Title: "Which colour?", State: Answered, Outcome: "Red"},
		Part{ID: "window", Kind: Step, Title: "A window with digits", State: Accepted},
		Part{ID: "size", Kind: Decision, Title: "It is large"},
		Part{ID: "sound", Kind: Question, Title: "Does it tick?", State: Dropped})
	board.AddTo(Review(job), Part{ID: "seconds", Kind: Decision, Title: "It shows seconds", State: Accepted, Outcome: "It shows seconds"})
	var ids []string
	for _, each := range board.ForSpec(job) {
		ids = append(ids, each.ID)
	}
	assert.Equal(t, []string{"colour", "window", "seconds"}, ids, "only what is settled and stands")

	board.TakeIn([]string{"colour", "window"}, "Digital")
	spec := board.In("").Parts
	require.Len(t, spec, 2)
	assert.Equal(t, Answered, spec[0].State)
	assert.Equal(t, Requirement, spec[1].Kind)
	assert.Equal(t, "Digital", spec[1].Source)
	assert.Len(t, board.ForSpec(job), 1, "the rest is still to be had")
	assert.Equal(t, Step, board.Find("window").Kind, "the work keeps its own")
}
