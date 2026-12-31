package part

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSettlingAGuardRailThatIsCrossed(t *testing.T) {
	board := &Board{}
	scope := Review("one")
	board.AddTo(scope, Part{ID: "crossed", Kind: Decision, Title: "Crossed", Why: "It is needed", Rail: &Crossing{Rail: "rail-1", Says: "Nothing online."}})
	crossed := board.Find("crossed")
	for _, action := range []Action{Object, Divide, Choose, Edit} {
		assert.False(t, crossed.Allows(action))
	}
	assert.Len(t, board.Crossings(scope, "rail-1"), 1)
	assert.Empty(t, board.Crossings(scope, "rail-2"))

	require.NoError(t, board.Accept("crossed"))
	assert.Empty(t, board.ToCarryOut(scope, true), "it stays as it is")
	entries := board.Log()
	require.Len(t, entries, 1)
	assert.Equal(t, "The guard rail “Nothing online” may be crossed, this once", entries[0].Decided)
	assert.Equal(t, "You allowed it", entries[0].By)
	assert.Contains(t, board.Document("Clock"), "| The product manager allowed it |")

	require.NoError(t, board.Reopen("crossed"))
	before := board.Snapshot()
	require.NoError(t, board.RailChanged("crossed", "Nothing online but the time"))
	assert.Equal(t, "The guard rail “Nothing online” was changed to “Nothing online but the time”", crossed.Crossed())
	assert.Empty(t, board.ToCarryOut(scope, true))
	board.Return(before)
	crossed = board.Find("crossed")
	assert.Empty(t, crossed.Rail.Now)

	require.NoError(t, board.KeepRail("crossed", " Ask the clock "))
	assert.Equal(t, "The guard rail “Nothing online” stays. Ask the clock", crossed.Crossed())
	assert.Len(t, board.ToCarryOut(scope, false), 1)
	assert.False(t, board.Log()[0].Out, "it is the rail that was kept")
	assert.ErrorIs(t, board.RailChanged("crossed", "Other"), ErrNotAllowed)
}
