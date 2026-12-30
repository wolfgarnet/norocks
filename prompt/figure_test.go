package prompt

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/part"
)

const twoBars = `"figure":{"shape":"bars","basis":"counted","from":"the code","rows":[{"choice":1,"value":3},{"choice":2,"value":5,"near":"roughly"}]}`

func TestReadingAFigure(t *testing.T) {
	read := func(parts string) []part.Part {
		reply, err := Read(agent.Event{Done: true, Reply: json.RawMessage(`{"title":"x","parts":[` + parts + `]}`)})
		require.NoError(t, err)
		return reply.Parts
	}
	made := read(`{"kind":"decision","title":"A","choices":["B"],` + twoBars + `},
		{"kind":"decision","title":"A","choices":["B","a"],` + twoBars + `},
		{"kind":"requirement","title":"A",` + twoBars + `},
		{"kind":"risk","title":"A","figure":{"shape":"bars","basis":"counted","from":"x","rows":[{"name":"a","value":"many"}]}},
		{"kind":"risk","title":"A","figure":"none"},
		{"kind":"risk","title":"A","figure":null}`)
	require.Len(t, made, 6)
	require.NotNil(t, made[0].Figure)
	assert.Empty(t, made[0].Figure.Rows[1].Near)
	for _, each := range made[1:] {
		assert.Nil(t, each.Figure, "the words stay")
	}
}

func TestReadingAFlowChart(t *testing.T) {
	read := func(next string) *part.Figure {
		return readFigure(json.RawMessage(`{"shape":"flowchart","rows":[{"name":"In?","next":`+next+`},{"name":"Front page"},{"name":"Password","next":[{"to":1}]}]}`), 0, true)
	}
	made := read(`[{"to":2,"when":"Yes"},{"to":3,"when":"No"}]`)
	require.NotNil(t, made)
	assert.Equal(t, []string{"Yes: go to Front page", "No: go to Password"}, made.Ways(made.Rows[0]))
	assert.Contains(t, made.Table(nil), "No: go to Password")
	assert.Nil(t, read(`[{"to":2,"when":"Yes"},{"to":9,"when":"No"}]`), "it leads nowhere")
}

func TestAnAnswersFigure(t *testing.T) {
	sections, _, err := ReadQuestion(agent.Event{Done: true, Reply: json.RawMessage(`{"sections":[
		{"title":"How","body":"x","figure":{"shape":"flow","rows":[{"name":"First","icon":"walk"},{"name":"Then","icon":"unheard of"}]}},
		{"title":"Not","body":"x",` + twoBars + `}]}`)})
	require.NoError(t, err)
	require.NotNil(t, sections[0].Figure)
	assert.Empty(t, sections[0].Figure.Rows[1].Icon)
	assert.Nil(t, sections[1].Figure, "there are no choices")
}

func TestFiguresAreAskedFor(t *testing.T) {
	for _, schema := range []string{questionSchema, respondSchema, madeSchema, roundSchema, promptSchema, piecesSchema} {
		assert.True(t, json.Valid([]byte(schema)))
		assert.Contains(t, schema, "pictograms")
	}
	for _, role := range []string{system, systemOf(part.Listed), systemOf("part-1"), respondSystem, questionSystem} {
		assert.Contains(t, role, "Never give a number you guessed")
	}
}

func TestReadingWhatWasDrawn(t *testing.T) {
	said := []Drawable{{Title: "Two ways"}, {Title: "Pick", Choices: []string{"A", "B"}}}
	assert.True(t, json.Valid([]byte(drawSchema)))
	asked := Draw(said, "/code")
	assert.Equal(t, "/code", asked.Folder)
	assert.Contains(t, asked.Prompt, "Two ways")
	read := func(reply string) (map[int]*part.Figure, string, error) {
		return ReadDrawn(agent.Event{Done: true, Reply: json.RawMessage(reply)}, said)
	}
	levels := `"shape":"levels","basis":"estimate","rows":[{"name":"Work","choice":1,"value":1},{"name":"Work","choice":2,"value":3}]`
	made, _, err := read(`{"figures":[{"about":1,"figure":{"options":["Pictures","Live"],` + levels + `}},{"about":2,"figure":{"options":["Else","Where"],` + levels + `}},{"about":7,"figure":{}}]}`)
	require.NoError(t, err)
	require.Len(t, made, 2)
	assert.Equal(t, []string{"Pictures", "Live"}, made[0].Options)
	assert.Empty(t, made[1].Options, "it goes by what there is to pick")
	_, _, err = read(`{"figures":[{"about":1,"figure":{` + levels + `}}]}`)
	require.ErrorIs(t, err, ErrNotDrawn, "nothing says what is compared")
	made, why, err := read(`{"figures":[],"why_not":"It is one fact."}`)
	require.NoError(t, err)
	assert.Empty(t, made)
	assert.Equal(t, "It is one fact.", why)
	_, _, err = read(`{"figures":[]}`)
	require.ErrorIs(t, err, ErrNotDrawn)
}
