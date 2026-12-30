package rail

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestARailIsNoFirmerThanItCanBeHeldTo(t *testing.T) {
	var set Set
	require.NoError(t, set.Add(Rail{Group: Isnt, Text: " Nothing online ", Places: []string{"net"}}))
	assert.Equal(t, Rail{ID: "rail-1", Group: Isnt, Text: "Nothing online", Firm: Ask}, set.Rails[0], "only what hands are kept off has places")
	assert.NotContains(t, set.Rails[0].Choices(), Never, "an idea can't be refused")

	require.NoError(t, set.Add(Rail{Group: HandsOff, Text: "The save format", Places: []string{" save.go", "", "save.go"}}))
	held := set.Rails[1]
	assert.Equal(t, []string{"save.go"}, held.Places)
	held.Firm = Never
	require.NoError(t, set.Change(held.ID, held))
	assert.Equal(t, Never, set.Rails[1].Firm)
	held.Places = nil
	require.NoError(t, set.Change(held.ID, held))
	assert.Equal(t, Ask, set.Rails[1].Firm)

	assert.ErrorIs(t, set.Add(Rail{Text: " "}), ErrEmpty)
	assert.ErrorIs(t, set.Remove("rail-9"), ErrGone)
}

func TestASuggestionCountsOnceItIsTaken(t *testing.T) {
	var set Set
	require.NoError(t, set.Add(Rail{Group: Is, Text: "For children"}))
	assert.Equal(t, 3, set.Suggest([]Rail{{Group: Is, Text: "for children."}, {Text: "Quiet"}, {Text: "Fast"}, {Text: "Small"}, {Text: " "}}))
	assert.Len(t, set.Rails, 1)
	require.NoError(t, set.Take("rail-2"))
	require.NoError(t, set.Refuse("rail-3"))
	require.NoError(t, set.Change("rail-4", Rail{Group: Always, Text: "Small enough for a phone"}))
	assert.Len(t, set.Rails, 3)
	assert.Empty(t, set.Suggested)
	assert.Zero(t, set.Suggest([]Rail{{Text: "Fast"}, {Text: "Quiet"}}), "not again what was turned down, or is there")
}

func TestRailsOnDisk(t *testing.T) {
	var set Set
	require.NoError(t, set.Add(Rail{Group: HandsOff, Text: "The save\nformat", Why: "Old games", Places: []string{"save.go"}}))
	data, err := json.Marshal(set)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"group":"hands_off"`)
	var read Set
	require.NoError(t, json.Unmarshal(data, &read))
	assert.Equal(t, set, read)
	assert.Contains(t, set.Markdown("Farm"), "## Hands off\n\n- The save format\n  Old games\n  Ask before crossing this.\n  This is about: `save.go`\n")
	assert.NotContains(t, set.Markdown("Farm"), "## Always")

	before := set.Clone()
	require.NoError(t, set.Remove("rail-1"))
	assert.Len(t, before.Rails, 1)
}
