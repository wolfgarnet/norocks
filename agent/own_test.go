package agent_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/agent/agenttest"
)

// put writes a file and the folders it is in.
func put(t *testing.T, text string, parts ...string) string {
	t.Helper()
	path := filepath.Join(parts...)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	return path
}

func TestTheUsersOwnAreFound(t *testing.T) {
	account, over := t.TempDir(), t.TempDir()
	repository := filepath.Join(over, "repository")
	folder := filepath.Join(repository, "app")
	require.NoError(t, os.MkdirAll(filepath.Join(repository, ".git"), 0o700))
	put(t, "not theirs", over, "CLAUDE.md")
	rules := []string{put(t, "a", account, "CLAUDE.md"), put(t, "b", repository, "CLAUDE.md"), put(t, "c", folder, ".claude", "CLAUDE.md")}
	put(t, "---\nname: style\ndescription: \"How we write\"\n---\ndescription: not this", account, "skills", "style", "SKILL.md")
	put(t, "---\ndescription: >\n  Long and\n  folded\nother: x\n  no\n---\n", account, "skills", "synced", "one", "deep", "SKILL.md")
	put(t, "gone", account, "skills", ".trash", "SKILL.md")
	put(t, "---\ndescription: another\n---\n", folder, ".claude", "skills", "style", "SKILL.md")
	put(t, "no head", folder, ".claude", "skills", "ours", "SKILL.md")

	settings := agent.Settings{Account: account}
	assert.Equal(t, rules, settings.Instructions(folder))
	assert.Equal(t, rules[:1], settings.Instructions(""))
	assert.Equal(t, []agent.Skill{
		{Name: "deep", Says: "Long and folded", Folder: filepath.Join(account, "skills", "synced", "one", "deep")},
		{Name: "ours", Folder: filepath.Join(folder, ".claude", "skills", "ours")},
		{Name: "style", Says: "How we write", Folder: filepath.Join(account, "skills", "style")},
	}, settings.Skills(folder))
}

func TestSkillsAreHandedOverAndNothingElse(t *testing.T) {
	home := t.TempDir()
	put(t, "Write briefly", home, "style", "SKILL.md")
	skills := []agent.Skill{{Name: "style", Folder: filepath.Join(home, "style")}}
	settings, folder := agenttest.Script(t, `for each in "$@"; do
if [ "$before" = --plugin-dir ]; then echo "$each" > "$folder/carried"; cat "$each/skills/style/SKILL.md" > "$folder/skill"; ls "$each" > "$folder/beside"; fi
before="$each"; done
`+agenttest.Lines(t,
		map[string]any{"type": "assistant", "message": map[string]any{"content": []any{map[string]any{"type": "tool_use", "name": "Skill", "id": "t1", "input": map[string]any{"skill": "yours:style"}}}}},
		map[string]any{"type": "user", "message": map[string]any{"content": []any{map[string]any{"type": "tool_result", "tool_use_id": "t1"}}}},
		agenttest.Result(`{}`)))
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(folder, name))
		require.NoError(t, err)
		return string(data)
	}
	for _, code := range []string{"", t.TempDir()} {
		var looked []agent.Look
		activity := ""
		for event := range agent.Run(t.Context(), settings, t.TempDir(), agent.Request{Folder: code, Schema: "{}", Skills: skills}) {
			require.NoError(t, event.Err)
			activity += event.Activity
			if event.Looked != nil {
				looked = append(looked, *event.Looked)
			}
		}
		assert.Equal(t, []agent.Look{{Skill: "style"}}, looked)
		assert.Equal(t, "Using the skill style", activity)
		assert.Equal(t, "Write briefly", read("skill"))
		assert.Equal(t, "skills\n", read("beside"))
		arguments := read("arguments")
		assert.Equal(t, 1, strings.Count(arguments, "--restricted\n"), "whatever it may read")
		assert.NotContains(t, arguments, "--safe-mode")
		assert.Contains(t, arguments, `"disableSkillShellExecution":true,"disableAllHooks":true`)
		if code == "" {
			assert.Contains(t, arguments, "--tools\nSkill\n")
			assert.NotContains(t, arguments, "--add-dir")
		} else {
			assert.Contains(t, arguments, "--tools\nRead,Grep,Glob,Skill\n--disallowedTools\nRead(**/.env)\n")
			assert.Contains(t, arguments, "--add-dir\n"+strings.TrimSpace(read("carried"))+"/skills/style\n")
		}
		assert.NoDirExists(t, strings.TrimSpace(read("carried")))
		assert.FileExists(t, filepath.Join(home, "style", "SKILL.md"), "only the links go")
	}
}
