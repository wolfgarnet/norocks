package agent_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/agent/agenttest"
)

var request = agent.Request{System: "Be brief", Prompt: "An app", Schema: "{}"}

// collect is what a run reported: the partial text, and the last event.
func collect(t *testing.T, settings agent.Settings) (string, agent.Event) {
	t.Helper()
	partial, last := "", agent.Event{}
	for event := range agent.Run(t.Context(), settings, t.TempDir(), request) {
		partial += event.Partial
		last = event
	}
	return partial, last
}

func TestAReplyStreamsAndEnds(t *testing.T) {
	settings, folder := agenttest.Replies(t, `{"parts":[1,2]}`)
	settings.Model = "opus"
	partial, last := collect(t, settings)
	assert.Equal(t, `{"parts":[1,2]}`, partial)
	require.NoError(t, last.Err)
	assert.True(t, last.Done)
	assert.JSONEq(t, `{"parts":[1,2]}`, string(last.Reply))

	arguments, err := os.ReadFile(filepath.Join(folder, "arguments"))
	require.NoError(t, err)
	assert.Contains(t, string(arguments), "--safe-mode\n--strict-mcp-config\n", "nothing of the user's")
	assert.Contains(t, string(arguments), "--tools\n\n", "no tools")
	assert.Contains(t, string(arguments), "--model\nopus\n")
	assert.NotContains(t, string(arguments), "An app", "other users can read a command line")
	prompt, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	assert.Equal(t, "An app", string(prompt))
}

func TestFailures(t *testing.T) {
	for name, test := range map[string]struct {
		script string
		says   string
	}{
		"said by the agent":  {agenttest.Lines(t, map[string]any{"type": "result", "subtype": "success", "is_error": true, "result": "Not logged in"}) + "exit 1", "Not logged in"},
		"with only a kind":   {agenttest.Lines(t, map[string]any{"type": "result", "subtype": "error_max_turns"}), "error max turns"},
		"on standard error":  {"echo 'unknown option' >&2; exit 2", "unknown option"},
		"silence":            {"exit 0", "without a reply"},
		"lines of other use": {"echo 'not json'", "without a reply"},
	} {
		t.Run(name, func(t *testing.T) {
			settings, _ := agenttest.Script(t, test.script)
			_, last := collect(t, settings)
			assert.ErrorContains(t, last.Err, test.says)
			assert.False(t, last.Done)
		})
	}
	_, last := collect(t, agent.Settings{Command: []string{"no-such-agent-here"}})
	assert.ErrorIs(t, last.Err, agent.ErrNotFound)
}

func TestCancellingStopsWhatTheAgentStarted(t *testing.T) {
	settings, _ := agenttest.Script(t, "sleep 30 &\nsleep 30")
	ctx, cancel := context.WithCancel(t.Context())
	events := agent.Run(ctx, settings, t.TempDir(), request)
	time.AfterFunc(50*time.Millisecond, cancel)
	select {
	case event, open := <-events:
		assert.False(t, open, "a cancelled run reports nothing: %v", event)
	case <-time.After(5 * time.Second):
		t.Fatal("the agent wasn't stopped")
	}
}

func TestTheEnvironmentIsSet(t *testing.T) {
	t.Setenv("HOME", "/home/someone")
	settings, folder := agenttest.Script(t, `printf '%s' "$CLAUDE_CONFIG_DIR" > "$folder/account"`)
	settings.Environment = map[string]string{"CLAUDE_CONFIG_DIR": "~/.claude-other"}
	collect(t, settings)
	account, err := os.ReadFile(filepath.Join(folder, "account"))
	require.NoError(t, err)
	assert.Equal(t, "/home/someone/.claude-other", string(account))
}

func TestReadingIsKeptToAFolder(t *testing.T) {
	settings, folder := agenttest.Script(t, `pwd > "$folder/where"`+"\n"+agenttest.Lines(t,
		map[string]any{"type": "stream_event", "event": map[string]any{"type": "content_block_start", "content_block": map[string]any{"type": "tool_use", "name": "Read"}}},
		agenttest.Partial(`{"file_path":"/x/main.go"}`),
		map[string]any{"type": "assistant", "message": map[string]any{"content": []any{map[string]any{"type": "tool_use", "name": "Read", "id": "t1", "input": map[string]any{"file_path": "/x/main.go"}}, map[string]any{"type": "tool_use", "name": "Read", "id": "t2", "input": map[string]any{"file_path": "/x/gone.go"}}}}},
		map[string]any{"type": "user", "message": map[string]any{"content": []any{map[string]any{"type": "tool_result", "tool_use_id": "t1"}, map[string]any{"type": "tool_result", "tool_use_id": "t2", "is_error": true}}}},
		map[string]any{"type": "stream_event", "event": map[string]any{"type": "content_block_start", "content_block": map[string]any{"type": "tool_use", "name": "StructuredOutput"}}},
		agenttest.Partial(`{}`), agenttest.Result(`{}`)))
	code := t.TempDir()
	partial, activity := "", ""
	var looked []agent.Look
	for event := range agent.Run(t.Context(), settings, t.TempDir(), agent.Request{Folder: code, Schema: "{}"}) {
		partial += event.Partial
		activity += event.Activity
		if event.Looked != nil {
			looked = append(looked, *event.Looked)
		}
	}
	assert.Equal(t, "{}", partial, "what a tool is given is no part of the reply")
	assert.Equal(t, "Reading gone.go", activity)
	assert.Equal(t, []agent.Look{{Path: "/x/main.go"}}, looked, "what it didn't get to see isn't told")
	where, err := os.ReadFile(filepath.Join(folder, "where"))
	require.NoError(t, err)
	assert.Equal(t, code+"\n", string(where))
	arguments, err := os.ReadFile(filepath.Join(folder, "arguments"))
	require.NoError(t, err)
	assert.Contains(t, string(arguments), "--restricted\n--tools\nRead,Grep,Glob\n--disallowedTools\nRead(**/.env)\n")
}
