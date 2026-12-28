// Package agenttest stands in for a real agent in tests: a shell script
// that writes what Claude Code would.
package agenttest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wolfgarnet/productmanager/agent"
)

// Script is an agent that runs a shell script. Its arguments and prompt are
// left in the files "arguments" and "prompt" of the folder given back.
func Script(t *testing.T, script string) (agent.Settings, string) {
	t.Helper()
	folder := t.TempDir()
	path := filepath.Join(folder, "agent.sh")
	whole := "folder='" + folder + "'\nprintf '%s\\n' \"$@\" > \"$folder/arguments\"\ncat > \"$folder/prompt\"\n" + script + "\n"
	if err := os.WriteFile(path, []byte(whole), 0o600); err != nil {
		t.Fatal(err)
	}
	return agent.Settings{Command: []string{"sh", path}}, folder
}

// Replies is an agent that answers with a reply's JSON, streamed in two
// halves.
func Replies(t *testing.T, reply string) (agent.Settings, string) {
	t.Helper()
	half := len(reply) / 2
	return Script(t, Lines(t, Partial(reply[:half]), Partial(reply[half:]), Result(reply)))
}

// Partial is a line with more of a reply.
func Partial(text string) any {
	return map[string]any{"type": "stream_event", "event": map[string]any{
		"type": "content_block_delta", "delta": map[string]any{"type": "input_json_delta", "partial_json": text},
	}}
}

// Result is the last line of a run that went well.
func Result(reply string) any {
	return map[string]any{"type": "result", "subtype": "success", "is_error": false, "result": reply, "structured_output": json.RawMessage(reply)}
}

// Lines is a script that writes messages, a line each.
func Lines(t *testing.T, messages ...any) string {
	t.Helper()
	var script strings.Builder
	script.WriteString("cat <<'END_OF_LINES'\n")
	for _, message := range messages {
		data, err := json.Marshal(message)
		if err != nil {
			t.Fatal(err)
		}
		script.Write(data)
		script.WriteString("\n")
	}
	script.WriteString("END_OF_LINES\n")
	return script.String()
}
