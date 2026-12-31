package question

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func idea() *Answer {
	way := func(kind WayKind, title string, choices ...string) Section {
		return Section{Title: title, Body: "More.", Way: &Way{Kind: kind, Choices: choices}}
	}
	return &Answer{Title: "Shopping", Idea: true, Turns: []Turn{{Asked: "A list", Gist: "A shared list", Sections: []Section{
		way(Shape, "It sorts itself"), way(Asks, "Who is it for?", "Families"), way(Scene, "Maria shops"), way(WeakSpot, "Shops change"),
	}}}}
}

func TestTheIdeaSoFar(t *testing.T) {
	answer := idea()
	ways := answer.Turns[0].Sections
	so := answer.SoFar()
	assert.Empty(t, so.Agreed, "nothing before the user says so")
	require.Len(t, so.Open, 1, "a question waits")
	assert.Len(t, so.Passed, 3)
	assert.Empty(t, answer.News())

	ways[0].Way.Stand = Agreed
	ways[1].Way.Stand, ways[1].Way.Said = Agreed, "Families"
	ways[2].Way.Deeper = true
	ways[3].Way.Stand = RuledOut
	assert.Equal(t, []string{"Agreed: It sorts itself", "Agreed: Who is it for? Families", "Go deeper: Maria shops", "No: Shops change"}, answer.News())
	answer.Tell()
	assert.Empty(t, answer.News(), "it is told once")
	so = answer.SoFar()
	require.Len(t, so.Open, 1)
	assert.Equal(t, []int{0, 2}, so.Open[0].Path, "what was gone into isn't settled by that")

	ways[0].Way.Stand = NoStand
	assert.Equal(t, []string{"Open again: It sorts itself"}, answer.News())
	ways[0].Way.Stand = Agreed
	assert.Empty(t, answer.News(), "as it was told")

	fresh := answer.Fresh([]Section{{Title: "shops  change."}, {Title: "It sorts itself"}, {Title: "Maria shops"}, {Title: "New"}})
	require.Len(t, fresh, 2)
	assert.Equal(t, "New", fresh[1].Title)
	assert.Equal(t, "# Shopping\n\nAn idea that is being explored. It began with: A list\n\nA shared list\n\n## Agreed\n\n- It sorts itself\n  More.\n- Who is it for? Families\n  More.\n\n## Open\n\n- Maria shops\n\n## Ruled out\n\n- Shops change\n", answer.Markdown())

	data, err := json.Marshal(answer)
	require.NoError(t, err)
	var read Answer
	require.NoError(t, json.Unmarshal(data, &read))
	assert.Equal(t, *answer, read, "it is as it was after a restart")
}
