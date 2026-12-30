package agent

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func next(t *testing.T, session *Session) Step {
	t.Helper()
	select {
	case step, open := <-session.Steps:
		require.True(t, open, "it ended")
		return step
	case <-time.After(5 * time.Second):
		t.Fatal("nothing came")
	}
	return Step{}
}

func TestASessionAsksAndIsAnswered(t *testing.T) {
	folder := t.TempDir()
	script := `printf '%s\n' "$@" > arguments
read begin; read settings; read said; echo "$said" > said
echo '{"type":"system","subtype":"init","permissionMode":"default"}'
echo 'not json'
echo '{"type":"assistant","message":{"content":[{"type":"text","text":"I begin"},{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"go test ./...","description":"Run tests"}}]}}'
echo '{"type":"control_request","request_id":"r1","request":{"subtype":"can_use_tool","tool_name":"Bash","tool_use_id":"t1","input":{"command":"go test ./..."},"permission_suggestions":[{"type":"addRules","rules":[{"toolName":"Bash","ruleContent":"go test *"}],"behavior":"allow","destination":"localSettings"},{"type":"setMode","mode":"acceptEdits","destination":"session"},{"type":"odd"}]}}'
read answer; echo "$answer" > allowed
echo '{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":[{"type":"text","text":"ok"}]}]}}'
echo '{"type":"control_request","request_id":"r2","request":{"subtype":"can_use_tool","tool_name":"AskUserQuestion","input":{"questions":[{"question":"Which?","multiSelect":true,"options":[{"label":"A","description":"a"}]}]}}}'
read answer; echo "$answer" > answered
read mode; echo '{"type":"control_response","response":{"subtype":"error","request_id":"mode","error":"not for you"}}'
echo '{"type":"result","subtype":"success"}'
cat > rest`
	path := filepath.Join(folder, "agent.sh")
	require.NoError(t, os.WriteFile(path, []byte(script), 0o600))
	session, err := Begin(Settings{Command: []string{"sh", path}, Model: "large"}, Work{Folder: folder, Mode: Manual, Session: "one", Said: "Secret plan", Rules: "Ask"})
	require.NoError(t, err)
	assert.Equal(t, Manual, next(t, session).Mode)
	assert.Equal(t, "I begin", next(t, session).Says)
	assert.Equal(t, "Run: go test ./...", next(t, session).Did.Short)
	asked := next(t, session).Asks
	require.NotNil(t, asked)
	assert.Equal(t, []string{"Bash: go test *"}, asked.Lasting)
	assert.True(t, asked.Edits)
	session.Allow(asked, true)
	assert.Equal(t, Outcome{ID: "t1", Text: "ok"}, *next(t, session).Ended)
	wonders := next(t, session).Wonders
	require.NotNil(t, wonders)
	assert.True(t, wonders.List[0].Several)
	session.Answer(wonders, []string{"A, and mine"})
	session.SetMode("auto")
	assert.Equal(t, "not for you", next(t, session).Refused)
	assert.True(t, next(t, session).Done)
	for range session.Steps {
	}
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(folder, name))
		require.NoError(t, err)
		return string(data)
	}
	assert.Contains(t, read("said"), "Secret plan")
	assert.NotContains(t, read("arguments"), "Secret plan")
	assert.Contains(t, read("arguments"), "--session-id\none\n")
	assert.Contains(t, read("allowed"), `"destination":"session"`)
	assert.NotContains(t, read("allowed"), "setMode", "a mode is chosen, not slipped in")
	assert.NotContains(t, read("allowed"), "odd")
	assert.Contains(t, read("answered"), `"answers":{"Which?":"A, and mine"}`)
}

func TestASkillIsToldByItsName(t *testing.T) {
	made := describe("Skill", []byte(`{"skill":"docs:house-style","args":"the front page"}`))
	assert.Equal(t, Action{Short: "Use the skill docs:house-style", Detail: "docs:house-style\n\nthe front page", Skill: "docs:house-style"}, made)
	assert.Equal(t, "Skill", describe("Skill", []byte(`{}`)).Short)
}

func TestASessionThatFailsSaysWhy(t *testing.T) {
	session, err := Begin(Settings{Command: []string{"sh", "-c", "echo broken >&2; exit 3"}}, Work{Folder: t.TempDir(), Mode: Manual})
	require.NoError(t, err)
	assert.ErrorContains(t, next(t, session).Err, "broken")
	_, err = Begin(Settings{Command: []string{"no-such-agent"}}, Work{Folder: t.TempDir(), Mode: Manual})
	assert.ErrorIs(t, err, ErrNotFound)
	_, err = Begin(Settings{Command: []string{"sh"}}, Work{Mode: "bypassPermissions"})
	assert.Error(t, err, "not one to choose")
}

func TestStoppingASession(t *testing.T) {
	session, err := Begin(Settings{Command: []string{"sh", "-c", "sleep 60"}}, Work{Folder: t.TempDir(), Mode: Manual})
	require.NoError(t, err)
	session.Stop()
	select {
	case <-time.After(5 * time.Second):
		t.Fatal("it lives on")
	case <-drained(session):
	}
	for range 2 * lineRoom {
		session.SetMode("auto") // to no one, and never waits
	}
}

func drained(session *Session) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		for range session.Steps {
		}
		close(done)
	}()
	return done
}
