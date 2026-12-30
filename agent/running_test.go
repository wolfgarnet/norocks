package agent

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTheNameOfAModel(t *testing.T) {
	for model, name := range map[string]string{
		"claude-opus-5-6": "Opus 5.6", "opus": "Opus", "claude-haiku-5-20261001": "Haiku 5",
		"claude-opus-5-6[1m]": "Opus 5.6[1m]", "gpt-something-9": "gpt-something-9", "": "",
	} {
		assert.Equal(t, name, ModelName(model))
	}
}

func TestWhatItRunsWithIsRead(t *testing.T) {
	event, ends := (&reader{}).read([]byte(`{"type":"system","subtype":"init","model":"claude-opus-5-6"}`))
	assert.False(t, ends)
	assert.Equal(t, "claude-opus-5-6", event.Model)

	assert.Equal(t, []Step{{Runs: &Running{Model: "claude-opus-5-6", Effort: "medium"}}},
		readStep([]byte(`{"type":"control_response","response":{"subtype":"success","request_id":"settings","response":{"effective":{"env":{"KEY":"secret"}},"applied":{"model":"claude-opus-5-6","effort":"medium"}}}}`)))
	assert.Equal(t, []Step{{Runs: &Running{Model: "claude-haiku-5-5"}}},
		readStep([]byte(`{"type":"control_response","response":{"subtype":"success","request_id":"settings","response":{"applied":{"model":"claude-haiku-5-5","effort":null}}}}`)))
	assert.Empty(t, readStep([]byte(`{"type":"control_response","response":{"subtype":"error","request_id":"settings","error":"unknown"}}`)), "an older program can't say")
}

func TestTheEffortChosenIsAskedFor(t *testing.T) {
	settings := Settings{Command: []string{"claude"}, Effort: "high"}
	assert.Contains(t, settings.arguments(Request{}, ""), "--effort")
	assert.Contains(t, settings.workArguments(Work{}), "--effort")
	settings.Effort = ""
	assert.NotContains(t, settings.arguments(Request{}, ""), "--effort")
}
