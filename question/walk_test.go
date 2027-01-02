package question

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAWalkIsCleaned(t *testing.T) {
	assert.Nil(t, (*Walk)(nil).Clean())
	assert.Nil(t, (&Walk{Title: "x", Steps: []Stride{{Says: " "}}}).Clean())
	made := (&Walk{Title: " One\nturn ", Stops: " What now? ", Steps: []Stride{{Says: "Anna rolls", Rests: OnAgreed, By: "Dice"}, {Says: "b", Rests: OnAgreed}, {Says: "c", Rests: "sure", By: "d"}, {Says: "e", Rests: Follows}}}).Clean()
	assert.Equal(t, &Walk{Title: "One turn", Stops: "What now?", Steps: []Stride{{"Anna rolls", OnAgreed, "Dice"}, {"b", Assumed, ""}, {"c", Assumed, "d"}, {"e", Follows, ""}}}, made)
	assert.Equal(t, "One turn\n\n1. Anna rolls\n2. b\n3. c\n4. e\n\nIt stops here: What now?", made.Words())
}

func TestWhatAStepRestsOnIsPutToTheTest(t *testing.T) {
	answer := &Answer{Turns: []Turn{{Asked: "A game where goats\nclimb a hill", Sections: []Section{
		{Title: "Two dice say how far.", Way: &Way{Kind: Shape, Stand: Agreed}},
		{Title: "Who begins?", Way: &Way{Kind: Asks, Stand: Agreed, Said: "The youngest"}},
		{Title: "Goats push", Way: &Way{Kind: Shape, Stand: Maybe}},
		{Title: "Goats bluff", Way: &Way{Kind: Shape}},
	}}}}
	for name, test := range map[string]struct {
		step Stride
		on   Rests
	}{
		"agreed":                      {Stride{"a", OnAgreed, "two dice say how far"}, OnAgreed},
		"an answer":                   {Stride{"a", OnAgreed, "Who begins?"}, OnAgreed},
		"an answer, with it":          {Stride{"a", OnAgreed, "Who begins? The youngest"}, OnAgreed},
		"a maybe said to be agreed":   {Stride{"a", OnAgreed, "Goats push"}, OnMaybe},
		"one nothing was said of":     {Stride{"a", OnAgreed, "Goats bluff"}, OnGone},
		"nothing there is":            {Stride{"a", OnAgreed, "Goats fly"}, Assumed},
		"written":                     {Stride{"a", OnWritten, "goats climb a hill"}, OnWritten},
		"not written":                 {Stride{"a", OnWritten, "goats climb a tree"}, Assumed},
		"follows":                     {Stride{"a", Follows, ""}, Follows},
		"made up":                     {Stride{"a", Assumed, "The hill is steep"}, Assumed},
		"made up, and agreed on then": {Stride{"a", Assumed, "Two dice say how far"}, OnAgreed},
	} {
		t.Run(name, func(t *testing.T) { assert.Equal(t, test.on, answer.RestsOn(test.step)) })
	}
}
