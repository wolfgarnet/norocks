package prompt

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/guide"
)

const planned = "# Shop\n\n- [x] Write\nA line is written.\n- [ ] Send\nBy post."

func TestCardsHaveTheirWordsFromTheSpecItself(t *testing.T) {
	assert.Contains(t, Outline(planned).Prompt, "3: - [x] Write\n")
	assert.Empty(t, Outline(planned).Folder, "all it needs is given")
	made, err := ReadOutline(agent.Event{Reply: []byte(`{"title":"Shop","about":"A shop.","left_out":"Its history.","next_card":3,"undecided":[6,2,80],"cards":[
		{"title":"Writing","group":"Phone","short":"You write.","status":"done","status_line":3,"passages":[{"from":3,"to":4}]},
		{"title":"Sending","short":"It goes.","status":"not_begun","status_line":99,"passages":[{"from":5,"to":60}]},
		{"title":"Odd","short":"?","status":"finished","status_line":3,"passages":[{"from":1,"to":1}]},
		{"title":"Made up","short":"Not there.","passages":[{"from":40,"to":50}]},
		{"title":"Blank","short":"Nothing.","passages":[{"from":2,"to":2}]}]}`)}, planned)
	require.NoError(t, err)
	require.Len(t, made.Cards, 3, "what isn't in the spec has no card")
	assert.Equal(t, "- [x] Write\nA line is written.", made.Cards[0].Words())
	assert.Equal(t, guide.Done, made.Cards[0].Status)
	assert.Equal(t, "- [x] Write", made.Cards[0].Says)
	assert.Empty(t, made.Cards[1].Status, "it doesn't say where")
	assert.Equal(t, "- [ ] Send\nBy post.", made.Cards[1].Words(), "no further than the spec")
	assert.Empty(t, made.Cards[2].Status)
	assert.Equal(t, guide.Plain, made.Cards[0].Level)
	assert.Equal(t, guide.Sum(planned), made.Sum)
	assert.Equal(t, 3, made.NextAt)
	assert.Equal(t, []guide.Passage{{From: 6, To: 6, Text: "By post."}}, made.Undecided, "only lines with something on them")

	_, err = ReadOutline(agent.Event{Reply: []byte(`{"title":"x","about":"y","cards":[{"title":"a","short":"b","passages":[{"from":70,"to":80}]}]}`)}, planned)
	require.ErrorIs(t, err, ErrNoCards)
	_, err = ReadOutline(agent.Event{Text: "Here it is"}, planned)
	require.ErrorIs(t, err, ErrNoAnswer)
}

func TestACardIsAskedForAtItsLevel(t *testing.T) {
	card := &guide.Card{Title: "Sending", Short: "It goes.", Explained: guide.Explained{Level: guide.Plain}, Passages: []guide.Passage{{Text: "By post."}}}
	whole := &guide.Guide{Title: "Shop", About: "A shop.", Cards: []*guide.Card{{Title: "Writing", Short: "You write."}, card}}
	seen := map[string]bool{}
	for level := guide.Simplest; level.Within(); level++ {
		require.NotEmpty(t, levels[level], level)
		request := TellCard(whole, card, level)
		assert.Contains(t, request.Prompt, "By post.")
		assert.Contains(t, request.Prompt, "Writing: You write.")
		assert.NotContains(t, request.Prompt, "Sending: It goes.", "it isn't among the others")
		assert.NotContains(t, request.Prompt, "told_before\"")
		seen[request.Prompt] = true
	}
	assert.Len(t, seen, 4)
	card.Tell(guide.Plain, &guide.Telling{Text: "Like a letter."})
	assert.Contains(t, TellCard(whole, card, guide.Technical).Prompt, "Like a letter.", "it is the same told anew")
	card.Thread = []guide.Exchange{{Asked: "When?", Telling: guide.Telling{Text: "At five."}}}
	asked := AskCard(whole, card, "And at night?", "/farm")
	assert.Contains(t, asked.Prompt, "And at night?")
	assert.Contains(t, asked.Prompt, "At five.")
	assert.Equal(t, "/farm", asked.Folder)
}

func TestACardIsShownInEachWay(t *testing.T) {
	card := &guide.Card{Title: "Sending", Short: "It goes.", Passages: []guide.Passage{{Text: "By post."}}}
	whole := &guide.Guide{Title: "Shop", Cards: []*guide.Card{card}}
	replies := map[guide.Way]string{
		guide.Steps:    `{"figures":[{"about":1,"figure":{"shape":"flow","rows":[{"name":"a"},{"name":"b"}]}}]}`,
		guide.Compared: `{"figures":[{"about":1,"figure":{"shape":"bars","basis":"example","rows":[{"name":"a","value":2}]}}]}`,
		guide.Screen:   `{"title":"T","screens":[{"name":"List","wide":false,"items":[{"kind":"title","text":"Milk"}]}]}`,
		guide.Everyday: `{"text":"Like a letter."}`,
		guide.InCode:   `{"code":[{"file":"send.go","first_line":3,"text":"send()","note":"Here"}]}`,
		guide.Imaged:   `{"code":[{"file":"send.png","first_line":0,"text":"","note":"Here"},{"file":"send.go","first_line":3,"text":"send()","note":"Here"}]}`,
	}
	for _, way := range guide.Ways {
		assert.Contains(t, ShowCard(whole, card, way, "", "/farm").Prompt, "By post.", way)
		made, _, err := ReadCard(agent.Event{Reply: []byte(replies[way])}, way)
		require.NoError(t, err, way)
		assert.False(t, made.Empty(), way)
		assert.NotEmpty(t, way.String())
	}
	made, whyNot, err := ReadCard(agent.Event{Reply: []byte(`{"code":[],"why_not":"It isn't built."}`)}, guide.InCode)
	require.NoError(t, err)
	assert.True(t, made.Empty())
	assert.Equal(t, "It isn't built.", whyNot)
}

func TestACardIsLookedForInTheCode(t *testing.T) {
	card := &guide.Card{Title: "Sending", Passages: []guide.Passage{{Text: "By post."}}}
	asked := CheckCard(&guide.Guide{Title: "Shop", Cards: []*guide.Card{card}}, card, "/farm")
	assert.Equal(t, "/farm", asked.Folder)
	assert.Contains(t, asked.Prompt, "By post.")
	made, err := ReadCheck(agent.Event{Reply: []byte(`{"claims":[{"says":"It sends","found":"found","note":"Here.","code":[{"file":"a.go","first_line":1,"text":"x","note":"y"}]},{"says":"Odd","found":"surely","note":""},{"says":" ","found":"found","note":""}]}`)})
	require.NoError(t, err)
	require.Len(t, made.Claims, 2)
	assert.Len(t, made.Claims[0].Code, 1)
	assert.Equal(t, guide.Unsure, made.Claims[1].Found, "what isn't one of the four isn't known")
	_, err = ReadCheck(agent.Event{Reply: []byte(`{"claims":[]}`)})
	require.ErrorIs(t, err, ErrNoAnswer)
}
