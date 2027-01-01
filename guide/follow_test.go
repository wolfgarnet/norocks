package guide

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/part"
)

// shop is a spec whose cards are its three things. How far they are stands in a list
// outside of them.
func shop() *Guide {
	text := "# Shop\n- [x] **Phase 1: Write.** So.\n- [ ] **Phase 2: Send.** So.\n\n## Write\nA line.\nAnother.\n\n## Send\nBy post.\n"
	return &Guide{Text: text, Sum: Sum(text), Cards: []*Card{
		{Title: "Write", Status: Done, Says: "- [x] **Phase 1: Write.** So.", Passages: []Passage{{From: 5, To: 7, Text: "## Write\nA line.\nAnother."}}, Explained: Explained{Told: map[Level]*Telling{Plain: {Text: "w"}}}},
		{Title: "Send", Status: NotBegun, Says: "- [ ] **Phase 2: Send.** So.", Passages: []Passage{{From: 9, To: 10, Text: "## Send\nBy post."}}, Explained: Explained{Told: map[Level]*Telling{Plain: {Text: "s"}}}},
	}}
}

func TestCardsFollowTheSpec(t *testing.T) {
	for name, each := range map[string]struct {
		old, new     string
		write, send  string
		wrote, sent  string // what they were told of, "" when it is the same
		fresh        string
		changedCards int
	}{
		"moved":                {old: "# Shop\n", new: "# Shop\nFor all.\n", write: "## Write\nA line.\nAnother.", send: "## Send\nBy post.", fresh: "For all."},
		"a line changed":       {old: "Another.", new: "Two more.", write: "## Write\nA line.\nTwo more.", send: "## Send\nBy post.", wrote: "## Write\nA line.\nAnother.", changedCards: 1},
		"a line between":       {old: "A line.\n", new: "A line.\nOr none.\n", write: "## Write\nA line.\nOr none.\nAnother.", send: "## Send\nBy post.", wrote: "## Write\nA line.\nAnother.", changedCards: 1},
		"a new part between":   {old: "## Send\n", new: "## Read\nAloud.\n\n## Send\n", write: "## Write\nA line.\nAnother.", send: "## Send\nBy post.", fresh: "## Read\nAloud."},
		"both changed at once": {old: "Another.\n\n## Send\nBy", new: "Two.\n----\n## Post\nWith", write: "## Write\nA line.\nTwo.", send: "## Post\nWith post.", wrote: "## Write\nA line.\nAnother.", sent: "## Send\nBy post.", fresh: "----", changedCards: 2},
		"taken away":           {old: "## Send\nBy post.\n", new: "", write: "## Write\nA line.\nAnother.", send: "", sent: "## Send\nBy post.", changedCards: 1},
	} {
		t.Run(name, func(t *testing.T) {
			made := shop()
			now := strings.Replace(made.Text, each.old, each.new, 1)
			require.NotEqual(t, now, made.Text)
			require.True(t, made.Follow(now))
			assert.Equal(t, each.write, made.Cards[0].Words())
			assert.Equal(t, each.send, made.Cards[1].Words())
			assert.Equal(t, each.wrote, made.Cards[0].Was)
			assert.Equal(t, each.sent, made.Cards[1].Was)
			assert.Equal(t, each.fresh, made.Fresh)
			assert.Equal(t, each.changedCards, made.Changed())
			lines := strings.Split(now, "\n")
			for _, card := range made.Cards {
				for _, passage := range card.Passages {
					assert.Equal(t, passage.Text, strings.Join(lines[passage.From-1:passage.To], "\n"), "its lines are where it says")
				}
			}
		})
	}
}

func TestABoxThatWasTickedIsSeen(t *testing.T) {
	made := shop()
	require.True(t, made.Follow(strings.Replace(made.Text, "- [ ] **Phase 2: Send.** So.", "- [x] **Phase 2: Send.** So it is.", 1)))
	assert.Equal(t, Done, made.Cards[1].Status)
	assert.Equal(t, "- [x] **Phase 2: Send.** So it is.", made.Cards[1].Says)
	assert.Empty(t, made.Cards[1].Was, "its own words are the same")
	require.True(t, made.Follow(strings.Replace(made.Text, "- [x] **Phase 1: Write.** So.\n", "", 1)))
	assert.Empty(t, made.Cards[0].Status, "nothing says it any more")
}

func TestWhatWasToldIsKeptUntilItIsToldAnew(t *testing.T) {
	made := shop()
	first := made.Text
	write := made.Cards[0]
	require.True(t, made.Follow(strings.Replace(first, "Another.", "Two.", 1)))
	require.True(t, made.Follow(strings.Replace(first, "Another.", "Three.", 1)))
	assert.Equal(t, "## Write\nA line.\nAnother.", write.Was, "all that is new since it was told")
	require.True(t, made.Follow(first))
	assert.Empty(t, write.Was, "it is as it was again")
	require.True(t, made.Follow(strings.Replace(first, "Another.", "Two.", 1)))
	write.Thread = []Exchange{{Asked: "Why?"}}
	write.Anew()
	assert.Nil(t, write.Telling())
	assert.Len(t, write.Thread, 1)
	assert.Zero(t, made.Changed())
}

func TestAnotherSpecCantBeFollowed(t *testing.T) {
	made := shop()
	before := *made
	assert.False(t, made.Follow(strings.Repeat("Something else.\n", followMost+1)))
	assert.Equal(t, before, *made)
	made.Text = ""
	assert.False(t, made.Follow("x"), "made before the text was kept")
}

func TestOnlyWhatIsThereIsFound(t *testing.T) {
	better := "better"
	check := &Check{Claims: []Claim{
		{Says: "a", Found: There, Code: []part.Spot{{File: "a.go", Instead: &better}, {File: "gone.go"}}},
		{Says: "b", Found: Partly, Code: []part.Spot{{File: "a.go", Example: true}}},
		{Says: "c", Found: Missing},
	}}
	check.Prove(func(spot part.Spot) bool { return spot.File == "a.go" })
	assert.Len(t, check.Claims[0].Code, 1)
	assert.Nil(t, check.Claims[0].Code[0].Instead, "nothing is suggested")
	assert.Equal(t, 1, check.Count(There))
	assert.Equal(t, 1, check.Count(Unsure))
	assert.Equal(t, 1, check.Count(Missing))
}
