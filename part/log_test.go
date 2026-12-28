package part

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheDecisionLog(t *testing.T) {
	board := newBoard()
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.Local)
	board.Now = func() time.Time { now = now.Add(time.Minute); return now }
	board.Add(Part{ID: "second", Kind: Decision, Title: "Store in a file | or two"}, Part{ID: "third", Kind: Decision, Title: "Sell it"})
	assert.Empty(t, board.Log())
	assert.Len(t, board.LeftOpen(), 6)

	require.NoError(t, board.Accept("second"))
	require.NoError(t, board.Choose("decision", "Use B"))
	require.NoError(t, board.Choose("question", "Owner"))
	require.NoError(t, board.Drop("third"))
	entries := board.Log()
	require.Len(t, entries, 4)
	assert.Equal(t, []string{"second", "decision", "question", "third"}, []string{entries[0].ID, entries[1].ID, entries[2].ID, entries[3].ID}, "as they were made")
	assert.Equal(t, []string{"Use A"}, entries[1].Instead)
	assert.Empty(t, entries[1].Why, "the reason was for the other")
	assert.Contains(t, entries[2].By, "picked")
	assert.True(t, entries[3].Out)

	document := board.Document("App")
	assert.Contains(t, document, "# App\n\n**Status:** Written with 2 still open: see Left open.\n")
	assert.Contains(t, document, "## Left open\n\n- **Requirement:** It is quick\n- **Risk:** It may break\n")
	assert.Contains(t, document, `| 2026-12-28 | The spec | Store in a file \| or two |  |  | The agent proposed it, the product manager accepted it |`)
	assert.Contains(t, document, "Ruled out: Sell it")

	require.NoError(t, board.Reopen("second"))
	assert.True(t, board.Find("second").When.IsZero())
	assert.Len(t, board.Log(), 3)
}

func TestWhatCameOfAPart(t *testing.T) {
	board := newBoard()
	require.NoError(t, board.Delegate("question", Part{ID: "proposed", Kind: Decision, Title: "The owner"}))
	require.NoError(t, board.Divide("proposed", []Part{{ID: "one", Kind: Decision, Title: "One"}}))
	assert.Len(t, board.Under("question"), 2)
	assert.NotContains(t, board.Document("App"), "Decision log")
}
