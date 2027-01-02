package question

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWhatIsSettledFollowsFromTheUser(t *testing.T) {
	way := func(title string, about string, stand Stand) Section {
		return Section{Title: title, Way: &Way{Kind: Shape, About: about, Stand: stand}}
	}
	answer := &Answer{Turns: []Turn{{Sections: []Section{way("A", "aim", Agreed), way("B", "turn", Maybe), way("C", "end", NoStand), way("D", "end", RuledOut), way("E", "", Agreed)}}}}
	states := func() []FacetState {
		var made []FacetState
		for _, each := range answer.Facets([]string{"aim", "turn", "end"}) {
			made = append(made, each.State)
		}
		return made
	}
	assert.Equal(t, []FacetState{Settled, Leaning, Unsettled}, states())
	answer.Sort("e.", "end")
	answer.Sort("A", "end")
	assert.Equal(t, []FacetState{Settled, Leaning, Settled}, states(), "what is sorted already stays")
	answer.Turns[0].Sections[0].Way.Against = "E"
	assert.Equal(t, []FacetState{Clashing, Leaning, Settled}, states())
	assert.Len(t, answer.Facets([]string{"turn"})[0].Ways, 1)
}
