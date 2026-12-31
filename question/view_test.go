package question

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestAViewIsOfTheIdeaAsItWas(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	answer := &Answer{Idea: true, Title: "Shopping", Turns: []Turn{{Asked: "A list", Gist: "A shared list.", Sections: []Section{
		{Title: "It is shared", Body: "By all.", Way: &Way{Kind: Shape}},
		{Title: "It costs", Way: &Way{Kind: Shape, Stand: RuledOut}},
	}}}}
	assert.Contains(t, answer.Seen(), "## Only suggested, nothing is said of it yet\n\n- It is shared")
	assert.Nil(t, answer.Viewed())

	view := answer.NewView(InShort, "")
	view.Text = "It is short"
	answer.AddView(view, now)
	assert.Equal(t, view, answer.Viewed())
	assert.False(t, answer.Outdated(view))

	answer.Turns = append(answer.Turns, Turn{Asked: "More", Gist: "Other words.", Sections: []Section{{Title: "New", Way: &Way{Kind: Shape}}}})
	assert.Nil(t, answer.Viewed(), "they went on")
	assert.False(t, answer.Outdated(view), "only suggestions came")
	answer.Turns[0].Sections[0].Way.Stand = Agreed
	assert.True(t, answer.Outdated(view))
	assert.NotContains(t, answer.Seen(), "Only suggested")
	assert.Contains(t, answer.Seen(), "## Agreed\n\n- It is shared\n  By all.")

	other := answer.NewView(AsSketch, "wider")
	answer.AddView(other, now)
	assert.Equal(t, 2, other.ID)
	assert.Equal(t, []*View{other, view}, answer.ViewsOn(0))
	other.Away = true
	assert.Nil(t, answer.Viewed(), "one put away brings back no older one")

	path := answer.Part([]int{0, 0}, "", now)
	answer.At = path.ID
	assert.Nil(t, answer.Viewed())
	assert.Empty(t, answer.ViewsOn(path.ID))
	assert.Contains(t, answer.Seen(), "This is one path of it: It is shared")
}
