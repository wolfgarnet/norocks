package prompt

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/kit"
)

func TestWhatCanBeMadeIsAskedFor(t *testing.T) {
	asked := Kits("A farm", kit.Set{Kits: []kit.Kit{{Name: "Field"}}, Suggested: []kit.Kit{{Name: "Crop"}}, Refused: []string{"Report"}}, "/farm")
	assert.Equal(t, "/farm", asked.Folder)
	assert.Contains(t, asked.Prompt, `["Field","Crop"]`)
	assert.Contains(t, asked.Prompt, `turned down, so leave them out, under other names too: ["Report"]`)
	assert.NotContains(t, Kits("", kit.Set{}, "/farm").Prompt, "turned down")

	made, err := ReadKits(agent.Event{Reply: []byte(`{"kits":[{"name":"Field","about":"A field.","guides":["a.md"],"examples":[],"home":"fields/<name>/","begins":"field.json","check":"farm check <file>","settles":["its crop"]}]}`)})
	require.NoError(t, err)
	assert.Equal(t, []kit.Kit{{Name: "Field", About: "A field.", Guides: []string{"a.md"}, Examples: []string{}, Home: "fields/<name>/", Begins: "field.json", Check: "farm check <file>", Settles: []string{"its crop"}}}, made)
	_, err = ReadKits(agent.Event{})
	assert.ErrorIs(t, err, ErrNoAnswer)
}
