package guide

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBoxesAreCounted(t *testing.T) {
	made := BoxesIn("# Shop\n- [x] Write\n* [X] Read\n```\n- [ ] an example\n```\n  - [ ] **Send.** By post\n- [ ] Pay\n- [link](x)")
	assert.Equal(t, Boxes{Done: 2, Open: 2, Next: "- [ ] **Send.** By post"}, made)
	assert.Zero(t, BoxesIn("Only words"))
}

func TestWhatComesNext(t *testing.T) {
	words := func(line int) []Passage { return []Passage{{From: line, To: line, Text: "x"}} }
	send := &Card{Title: "Send", Status: NotBegun, Says: "- [ ] Send", Passages: words(9)}
	pay := &Card{Title: "Pay", Status: NotBegun, Says: "- [ ] Pay", Passages: words(8)}
	write := &Card{Title: "Write", Status: Done, Says: "- [x] Write", Passages: words(7)}
	read := &Card{Title: "Read", Status: Done, Says: "- [x] Read", Passages: words(6)}
	made := &Guide{Text: "- [x] Write\n- [x] Read\n- [ ] Send\n- [ ] Pay", Cards: []*Card{pay, send, read, write, {Title: "Why"}}}
	assert.Equal(t, send, made.Next(), "the first in the spec, however the cards are laid out")
	assert.Equal(t, read, made.Last())
	made.NextAt = 1
	assert.Equal(t, pay, made.Next(), "the spec says so")
	pay.Status = Done
	assert.Equal(t, send, made.Next(), "it was ticked since")
	pay.Status = UnderWay
	made.NextAt = 0
	assert.Equal(t, pay, made.Next(), "what is under way comes first")
	pay.Status, send.Status = Done, Done
	assert.Nil(t, made.Next())
	assert.Nil(t, (&Guide{Cards: []*Card{{}}}).Last())
}

func TestTheBoxOfACard(t *testing.T) {
	assert.Equal(t, "- [ ] Send", (&Card{Says: "- [ ] Send"}).Box())
	assert.Equal(t, "- [ ] Send", (&Card{Says: "Not begun", Passages: []Passage{{Text: "# Send\n- [x] a\n- [ ] Send"}}}).Box())
	assert.Empty(t, (&Card{Passages: []Passage{{Text: "- [ ] a\n- [ ] b"}}}).Box(), "it could be either")
}

func TestAnOpenBoxIsFound(t *testing.T) {
	line, number, open := OpenBox("# Shop\n  - [ ] **Send.** By post, now\n- [ ] **Pay.**", "- [ ] **Send.** By post")
	assert.True(t, open)
	assert.Equal(t, 2, number)
	assert.Equal(t, "  - [ ] **Send.** By post, now", line)
	for name, text := range map[string]string{
		"ticked": "- [x] **Send.** So", "gone": "- [ ] **Pay.**", "twice": "- [ ] **Send.** a\n- [ ] **Send.** b", "an example": "```\n- [ ] **Send.** a\n```",
	} {
		_, _, open := OpenBox(text, "- [ ] **Send.** By post")
		assert.False(t, open, name)
	}
	_, _, open = OpenBox("Send", "Send")
	assert.False(t, open)
}
