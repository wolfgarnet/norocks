package prompt

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/part"
)

const oneSpot = `"code":[{"file":"./farm/a.go","first_line":3,"text":"a\r\nb\n","note":"It adds.\nThen it ends."}]`

func TestReadingTheCodeNamed(t *testing.T) {
	read := func(kind string, code string) []part.Spot {
		reply, err := Read(agent.Event{Done: true, Reply: json.RawMessage(`{"title":"x","parts":[{"kind":"` + kind + `","title":"A",` + code + `}]}`)})
		require.NoError(t, err)
		return reply.Parts[0].Code
	}
	want := []part.Spot{{File: "farm/a.go", First: 3, Text: "a\nb", Note: "It adds. Then it ends."}}
	assert.Equal(t, want, read("decision", oneSpot))
	assert.Equal(t, want, read("step", oneSpot))
	for name, code := range map[string]string{
		"of no kind":         `"code":"farm/a.go"`,
		"nothing":            `"code":null`,
		"outside":            `"code":[{"file":"../a.go","first_line":3,"text":"a","note":"x"}]`,
		"kept from an agent": `"code":[{"file":"app/.env","first_line":3,"text":"a","note":"x"}]`,
	} {
		t.Run(name, func(t *testing.T) { assert.Empty(t, read("decision", code), "the words stay") })
	}
	assert.Empty(t, read("requirement", oneSpot), "it says what, not where")

	suggested := read("decision", `"code":[{"file":"a.go","first_line":1,"text":"a","note":"x","instead":"b\n"},{"file":"a.go","first_line":1,"text":"a","note":"x","instead":""},{"file":"a.go","first_line":1,"text":"a","note":"x","instead":"a\n"}]`)
	require.Len(t, suggested, 3)
	assert.Equal(t, "b", *suggested[0].Instead)
	assert.Empty(t, *suggested[1].Instead)
	assert.Nil(t, suggested[2].Instead, "it changes nothing")

	example := read("step", `"code":[{"file":"new.go","first_line":7,"text":"a","note":"x","instead":"b","example":true}]`)
	assert.Equal(t, []part.Spot{{File: "new.go", Text: "a", Note: "x", Example: true}}, example, "it is nowhere, and changes nothing")

	sections, _, err := ReadQuestion(agent.Event{Done: true, Reply: json.RawMessage(`{"sections":[{"title":"How","body":"x",` + oneSpot + `}]}`)})
	require.NoError(t, err)
	assert.Equal(t, want, sections[0].Code)
}

func TestCodeIsAskedForWhereItCanBeShown(t *testing.T) {
	for _, schema := range []string{questionSchema, respondSchema, madeSchema, talkSchema, showSchema, roundSchema, promptSchema, piecesSchema, schemaOf(roundSchema, "one")} {
		assert.True(t, json.Valid([]byte(schema)))
		assert.Contains(t, schema, `"first_line"`)
	}
	reviewed := schemaOf(roundSchema, part.Review("one"))
	assert.True(t, json.Valid([]byte(reviewed)))
	assert.Contains(t, reviewed, `"first_line"`)
	for _, each := range []string{reviewed, reviewSystem} {
		assert.NotContains(t, each, `"instead"`, "it is told as it is")
		assert.NotContains(t, each, `"example": {`)
	}
}

func TestReadingWhatIsShownInTheCode(t *testing.T) {
	spots, _, err := ReadShown(agent.Event{Reply: json.RawMessage(`{` + oneSpot + `}`)})
	require.NoError(t, err)
	assert.Len(t, spots, 1)
	spots, whyNot, err := ReadShown(agent.Event{Reply: json.RawMessage(`{"code":[],"why_not":" It is planned. "}`)})
	require.NoError(t, err)
	assert.Empty(t, spots)
	assert.Equal(t, "It is planned.", whyNot)
	_, _, err = ReadShown(agent.Event{})
	assert.ErrorIs(t, err, ErrNoAnswer)
}

func TestImagesAreReadAmongTheCode(t *testing.T) {
	spots := readSpots([]byte(`[{"file":"art/cow.png","first_line":4,"text":"x","shows":" walk ","note":"It walks.","example":true},
		{"file":"a.go","first_line":1,"text":"a","shows":"walk","note":"Code."},{"file":"../cow.png","first_line":0,"text":"","note":"Outside."},{"file":"art/pig.gif","first_line":0,"text":"","note":""}]`))
	assert.Equal(t, []part.Spot{{File: "art/cow.png", Shows: "walk", Note: "It walks."}, {File: "a.go", First: 1, Text: "a", Note: "Code."}}, spots)
}
