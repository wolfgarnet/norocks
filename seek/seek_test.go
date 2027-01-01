package seek

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAllTheWordsMustBeThere(t *testing.T) {
	assert.Equal(t, Query{"maps", "wave"}, For("  Maps\nWAVE "))
	assert.True(t, For("wave MAPS").In("Maps", "docs/wave/spec.md"))
	assert.False(t, For("wave maps").In("Maps"))
	assert.True(t, For("").In("anything"))
	assert.True(t, For("æble").In("ÆBLE"))
}

func TestTheLineWithMostOfThemIsFound(t *testing.T) {
	text := Of("# Waves\nA wave comes.\nEach WAVE is run on ten maps.\nmaps and waves")
	found, ok := For("maps wave").Within("balance", text)
	assert.True(t, ok)
	assert.Equal(t, Found{Number: 3, Line: "Each WAVE is run on ten maps."}, found)
	found, ok = For("balance comes").Within("Balance", text)
	assert.True(t, ok, "one word is in the name")
	assert.Equal(t, 2, found.Number)
	for _, each := range []string{"maps tower", "balance", ""} {
		_, ok = For(each).Within("balance", text)
		assert.False(t, ok, each)
	}
	assert.True(t, Of("").Empty())
}

func TestALineIsCutAroundTheWord(t *testing.T) {
	line := strings.Repeat("before ", 20) + "İzmir wave " + strings.Repeat("after ", 20)
	cut := For("wave").Around(line, 40)
	assert.Contains(t, cut, "wave")
	assert.True(t, strings.HasPrefix(cut, "…") && strings.HasSuffix(cut, "…"), cut)
	assert.LessOrEqual(t, len([]rune(cut)), 42)
	assert.Equal(t, "a wave", For("wave").Around("a wave", 40))
	assert.Contains(t, For("end").Around(strings.Repeat("x ", 50)+"end", 20), "end")
	assert.True(t, strings.HasPrefix(For("none").Around(line, 20), "before"))
}

func TestTheWordsAreShown(t *testing.T) {
	assert.Equal(t, []int{0, 1, 2, 5, 6, 7}, For("æbl abl").Places("ÆBLE ABLE"))
	assert.Empty(t, For("").Places("a"))
}

func TestAPhraseIsFound(t *testing.T) {
	text := "Æble, æBLE og able"
	var found []string
	for _, each := range Phrase(" æble ", text) {
		found = append(found, text[each[0]:each[1]])
	}
	assert.Equal(t, []string{"Æble", "æBLE"}, found)
	assert.Len(t, Phrase("aa", "aaaa"), 2)
	assert.Empty(t, Phrase("og  able", text), "as it was typed")
	assert.Empty(t, Phrase(" ", text))
}
