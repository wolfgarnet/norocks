package prompt

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent"
)

func TestASketchIsAskedForAndRead(t *testing.T) {
	assert.True(t, json.Valid([]byte(sketchSchema)))
	assert.True(t, json.Valid([]byte(retellSchema)))
	request := Otherwise(Sketch(Drawable{Title: "It sorts itself"}, "A shop", ""), "- Button: Add", "On a computer")
	assert.Contains(t, request.Prompt, `"application": "A shop"`)
	assert.Contains(t, request.Prompt, `"title": "It sorts itself"`)
	assert.Contains(t, request.Prompt, `"what_they_want_different": "On a computer"`)

	made, _, err := ReadSketch(agent.Event{Reply: json.RawMessage(`{"title":"The shop","screens":[{"name":"List","wide":true,"items":[{"kind":"button","text":"Add","on":true}]}]}`)})
	require.NoError(t, err)
	assert.True(t, made.Screens[0].Wide)
	assert.True(t, made.Screens[0].Items[0].On)
	made, whyNot, err := ReadSketch(agent.Event{Reply: json.RawMessage(`{"title":"","screens":[],"why_not":"Nothing is seen."}`)})
	require.NoError(t, err)
	assert.Nil(t, made)
	assert.Equal(t, "Nothing is seen.", whyNot)
	_, _, err = ReadSketch(agent.Event{Reply: json.RawMessage(`{"title":"x","screens":[{"name":"","wide":false,"items":[{"kind":"button"}]}]}`)})
	require.ErrorIs(t, err, ErrNoSketch)
}

func TestAnIdeaIsToldAnew(t *testing.T) {
	assert.Empty(t, Retell("An idea", false).Folder)
	assert.NotEqual(t, Retell("An idea", false).Prompt, Retell("An idea", true).Prompt)
	text, err := ReadRetold(agent.Event{Reply: json.RawMessage(`{"text":" It is a list. "}`)})
	require.NoError(t, err)
	assert.Equal(t, "It is a list.", text)
	_, err = ReadRetold(agent.Event{Reply: json.RawMessage(`{"text":""}`)})
	require.ErrorIs(t, err, ErrNoAnswer)
	text, err = ReadRetold(agent.Event{Text: "Plain"})
	require.NoError(t, err)
	assert.Equal(t, "Plain", text)
}
