package part

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAcceptingAllAnswersNothing(t *testing.T) {
	board := &Board{}
	board.Add(
		Part{ID: "question", Kind: Question, Title: "Who?"}, Part{ID: "decision", Kind: Decision, Title: "In one file"},
		Part{ID: "requirement", Kind: Requirement, Title: "It prints"}, Part{ID: "changed", Kind: Requirement, Title: "It saves"},
		Part{ID: "objected", Kind: Risk, Title: "It burns"}, Part{ID: "dropped", Kind: Risk, Title: "It rains"}, Part{ID: "note", Kind: Note, Title: "Hello"},
	)
	require.NoError(t, board.Propose("changed", Proposal{Version: &Version{Title: "It saves twice"}}))
	require.NoError(t, board.Object("objected", "no"))
	require.NoError(t, board.Drop("dropped"))
	var ids []string
	for _, each := range board.Parts {
		ids = append(ids, each.ID)
	}
	count, err := board.AcceptAll(append(ids, "gone"))
	require.NoError(t, err)
	assert.Equal(t, 2, count)
	assert.Equal(t, Open, board.Find("question").State)
	assert.Equal(t, Objected, board.Find("objected").State)
	assert.NotNil(t, board.Find("changed").Proposal)

	recap := board.Recap()
	assert.Contains(t, recap, "## Needed from you · 2\n\n- **Question:** Who?\n- **A change** to use or refuse: It saves\n")
	assert.Contains(t, recap, "## Agreed · 2\n\n- In one file\n- It prints\n")
	assert.Contains(t, recap, "You objected: no")
	assert.Contains(t, recap, "## Ruled out · 1")
	assert.NotContains(t, recap, "Hello")
	assert.Contains(t, (&Board{}).Recap(), "Nothing yet.")
}
