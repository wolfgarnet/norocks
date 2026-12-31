package question

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTheOutlineOfAnIdea(t *testing.T) {
	answer := idea()
	ways := answer.Turns[0].Sections
	ways[0].Way.Stand, ways[3].Way.Stand = Agreed, RuledOut
	ways[0].Under = []Section{{Title: "Per shop"}}
	so := answer.SoFar()
	assert.Equal(t, "It began with: A list\n\nAgreed on:\n- It sorts itself\n  More.\n  - Per shop\n\nStill open:\n- Who is it for?\n\nNot part of it:\n- Shops change", answer.Outline(true, so.Agreed, so.Open, so.RuledOut))
	assert.Empty(t, answer.Outline(false, nil, nil, nil))
}

func TestADocumentIsItsLastTurn(t *testing.T) {
	answer := &Answer{Title: "Shopping", Free: true, Paper: &Paper{}, Turns: []Turn{
		{Asked: "Write it", Sections: []Section{{Title: "Old", Body: "Before."}}},
		{Asked: "Shorter", Sections: []Section{{Title: "What it is", Body: "A list.", Under: []Section{{Title: "For whom", Body: "Families."}}}}},
		{Asked: "On its way"},
	}}
	assert.Equal(t, "# Shopping\n\n## What it is\n\nA list.\n\n### For whom\n\nFamilies.\n", answer.PaperText())
	assert.False(t, answer.Responds(), "it is never taken for work")
	assert.Empty(t, (&Answer{Turns: []Turn{{Asked: "Write it"}}}).PaperText())
}
