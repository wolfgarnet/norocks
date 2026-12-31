package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLimitsAsRules(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "a [b]")
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "store"), 0o700))
	root := "Edit(/" + strings.NewReplacer("[", `\[`, "]", `\]`).Replace(folder)
	for place, want := range map[string][]string{
		"save.go":     {root + "/**/save.go)", "Bash(save.go)", "Bash(save.go *)"},
		"store":       {root + "/**/store)"},
		"store/":      {root + "/**/store)"},
		"/save.go":    {root + "/save.go)", "Bash(/save.go)", "Bash(/save.go *)"},
		"docs/a/**":   {root + "/docs/a)", "Bash(docs/a/**)"},
		"*.png":       {root + "/**/*.png)"},
		".":           {root + "/**)"},
		"*":           {root + "/**)"},
		"npm install": {root + "/**/npm install)", "Bash(npm install)", "Bash(npm install *)"},
		"git push *":  {root + "/**/git push *)", "Bash(git push *)"},
		"[":           {root + `/**/\[)`, "Bash([)", "Bash([ *)"},
	} {
		assert.Equal(t, want, rulesFor([]string{place}, folder), place)
	}
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(folder, link))
	assert.Len(t, rulesFor([]string{"store"}, link), 2, "by either name")
	assert.True(t, Limits{}.rules(folder).none())
}

// held is an agent that says it runs with some rules, once it was given any.
func held(t *testing.T, applied string, effective string, rest string) (Settings, string) {
	t.Helper()
	folder := t.TempDir()
	script := `folder=$(dirname "$0"); printf '%s\n' "$@" > "$folder/arguments"; env > "$folder/environment"
read begin; read limits; echo "$limits" > "$folder/limits"; read settings
echo '{"type":"control_response","response":{"request_id":"limits",` + applied + `}}'
echo '{"type":"control_response","response":{"subtype":"success","request_id":"settings","response":{"effective":{"permissions":` + effective + `},"applied":{"model":"large"}}}}'
read said || exit; echo "$said" > "$folder/said"
` + rest
	path := filepath.Join(folder, "agent.sh")
	require.NoError(t, os.WriteFile(path, []byte(script), 0o600))
	return Settings{Command: []string{"sh", path}}, folder
}

func TestNothingIsSaidBeforeTheLimitsHold(t *testing.T) {
	where := t.TempDir()
	work := Work{Folder: where, Mode: "auto", Session: "one", Said: "Build", Limits: Limits{Never: []string{"*.sav"}}}
	rule := `"Edit(/` + where + `/**/*.sav)"`

	settings, folder := held(t, `"subtype":"success"`, `{"deny":["Read(x)",`+rule+`]}`, `echo '{"type":"result","subtype":"success"}'`)
	session, err := Begin(settings, work)
	require.NoError(t, err)
	assert.Equal(t, "large", next(t, session).Runs.Model)
	assert.True(t, next(t, session).Done)
	for range session.Steps {
	}
	given, err := os.ReadFile(filepath.Join(folder, "limits"))
	require.NoError(t, err)
	assert.Contains(t, string(given), `"deny":[`+rule+`]`)
	arguments, err := os.ReadFile(filepath.Join(folder, "arguments"))
	require.NoError(t, err)
	assert.NotContains(t, string(arguments), ".sav")

	for name, each := range map[string][2]string{
		"refused":  {`"subtype":"error","error":"unknown request"`, `{}`},
		"left out": {`"subtype":"success"`, `{"ask":[` + rule + `]}`},
	} {
		settings, folder := held(t, each[0], each[1], "")
		session, err := Begin(settings, work)
		require.NoError(t, err)
		assert.ErrorIs(t, next(t, session).Err, ErrLimits, name)
		session.Stop()
		for range session.Steps {
		}
		assert.NoFileExists(t, filepath.Join(folder, "said"), name)
	}
}

func TestWhatOnlyReadsPasses(t *testing.T) {
	ask := func(more string, input string) string {
		return `echo '{"type":"control_request","request_id":"r","request":{"subtype":"can_use_tool","tool_name":"Bash","tool_use_id":"t"` + more + `,"input":{"command":"ls"` + input + `}}}'; read answer; echo "$answer" >> answers` + "\n"
	}
	begin := func(mode string, asks string, reads func(string) bool) Step {
		folder := t.TempDir()
		path := filepath.Join(folder, "agent.sh")
		require.NoError(t, os.WriteFile(path, []byte("read begin; read settings; read said\n"+asks), 0o600))
		session, err := Begin(Settings{Command: []string{"sh", path}}, Work{Folder: folder, Mode: mode, Reads: reads})
		require.NoError(t, err)
		defer session.Stop()
		return next(t, session)
	}
	yes := func(command string) bool { return command == "ls" }
	assert.Equal(t, "t", begin(Manual, ask("", ""), yes).Passed)
	assert.Equal(t, "t", begin(AcceptEdits, ask(`,"decision_reason_type":"other"`, `,"description":"List"`), yes).Passed)
	for name, step := range map[string]Step{
		"off":           begin(Manual, ask("", ""), nil),
		"does more":     begin(Manual, ask("", ""), func(string) bool { return false }),
		"auto":          begin("auto", ask("", ""), yes),
		"a hook":        begin(Manual, ask(`,"decision_reason_type":"hook"`, ""), yes),
		"their rule":    begin(Manual, ask(`,"decision_reason_type":"rule","decision_reason_rule_source":"userSettings"`, ""), yes),
		"no sandbox":    begin(Manual, ask("", `,"dangerouslyDisableSandbox":true`), yes),
		"in background": begin(Manual, ask("", `,"run_in_background":true`), yes),
	} {
		require.NotNil(t, step.Asks, name)
		assert.False(t, step.Asks.Limited, name)
	}
	ours := begin(Manual, ask(`,"decision_reason_type":"rule","decision_reason_rule_source":"flagSettings"`, ""), yes)
	require.NotNil(t, ours.Asks)
	assert.True(t, ours.Asks.Limited, "a limit counts over what only reads")
}

func TestAnAgentThatSaysNothingOfItsLimits(t *testing.T) {
	before := limitsWait
	limitsWait = 50 * time.Millisecond
	defer func() { limitsWait = before }()
	path := filepath.Join(t.TempDir(), "agent.sh")
	require.NoError(t, os.WriteFile(path, []byte("exec sleep 30"), 0o600))
	session, err := Begin(Settings{Command: []string{"sh", path}}, Work{Folder: t.TempDir(), Mode: Manual, Limits: Limits{Never: []string{"a"}}})
	require.NoError(t, err)
	assert.ErrorIs(t, next(t, session).Err, ErrLimits)
}
