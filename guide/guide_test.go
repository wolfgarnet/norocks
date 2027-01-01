package guide

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/wolfgarnet/norocks/part"
)

func TestTheNearestTellingIsKnown(t *testing.T) {
	card := &Card{Explained: Explained{Level: Plain}}
	assert.Nil(t, card.Known(Plain))
	assert.Nil(t, card.Telling())
	simple, technical := &Telling{Text: "s"}, &Telling{Text: "t"}
	card.Tell(Simplest, simple)
	card.Tell(Technical, technical)
	assert.Equal(t, simple, card.Known(Plain))
	assert.Equal(t, technical, card.Known(Detailed))
	assert.Nil(t, card.Telling())
	assert.False(t, (Technical + 1).Within())
	assert.False(t, (Simplest - 1).Within())
}

func TestAPictureTakesThePlaceOfTheOneBefore(t *testing.T) {
	card := &Card{}
	card.Show(&Picture{Way: Everyday, Text: "a"})
	card.Show(&Picture{Way: InCode, Code: []part.Spot{{}}})
	card.Show(&Picture{Way: Everyday, Text: "b"})
	assert.Len(t, card.Pictures, 2)
	assert.Equal(t, "b", card.Pictures[1].Text)
	card.Hide(Everyday)
	assert.Len(t, card.Pictures, 1)
	assert.True(t, (&Picture{Way: Steps}).Empty())
}

func TestProgressIsCounted(t *testing.T) {
	made := &Guide{Cards: []*Card{{Status: Done}, {Status: Done}, {Status: NotBegun}, {}}}
	figure := made.Progress()
	assert.True(t, figure.Fits(0))
	assert.Equal(t, []part.FigureRow{{Name: "Done", Value: 2}, {Name: "Under way"}, {Name: "Not begun", Value: 1}, {Name: "No status in the spec", Value: 1}}, figure.Rows)
	assert.Nil(t, (&Guide{Cards: []*Card{{}}}).Progress(), "nothing is said of it")
}

func TestWhereItsWordsAre(t *testing.T) {
	assert.Equal(t, "Line 4", (&Card{Passages: []Passage{{From: 4, To: 4}}}).Lines())
	assert.Equal(t, "Lines 4 to 9, 12", (&Card{Passages: []Passage{{From: 4, To: 9}, {From: 12, To: 12}}}).Lines())
}

func TestWhatIsAsItWasIsKept(t *testing.T) {
	words := func(text string) []Passage { return []Passage{{From: 1, To: 1, Text: text}} }
	before := &Guide{At: 2, Cards: []*Card{
		{Title: "Send", Passages: words("by post"), Explained: Explained{Told: map[Level]*Telling{Plain: {Text: "old"}}}},
		{Title: "Write", Passages: words("a line"), Explained: Explained{Level: Technical, Told: map[Level]*Telling{Technical: {Text: "kept"}}, Thread: []Exchange{{Asked: "Why?"}}}},
	}}
	now := &Guide{Cards: []*Card{{Title: "New"}, {Title: "Send", Passages: words("by mail")}, {Title: "Other"}, {Title: "Write", Passages: words("a line")}}}
	now.Keep(before)
	assert.Nil(t, now.Cards[1].Told, "its words were changed")
	assert.Equal(t, "kept", now.Cards[3].Telling().Text)
	assert.Len(t, now.Cards[3].Thread, 1)
	assert.Equal(t, 4, now.At, "still at the same card")
	now.Keep(nil)
}
