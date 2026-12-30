package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/material"
	"github.com/wolfgarnet/productmanager/question"
)

func TestTheUsersOwnCountInAnswersWhenChosen(t *testing.T) {
	_, account := accounts(t)
	write := func(text string, parts ...string) {
		path := filepath.Join(parts...)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	}
	write("Always write tests first", account, "CLAUDE.md")
	write("---\ndescription: How we write\n---\n", account, "skills", "house-style", "SKILL.md")

	app, folder := browsing(t, explained)
	app.project.Agent.Account = account
	write("Keep the farm small", app.project.Folder, "CLAUDE.md")
	sent := func(name string) string {
		data, err := os.ReadFile(filepath.Join(folder, name))
		require.NoError(t, err)
		return string(data)
	}
	app.show(onHome)
	writes(t, app, "Why is it slow?")
	assert.Contains(t, sent("arguments"), "--safe-mode")
	assert.NotContains(t, sent("prompt"), "tests first", "off from the start")

	app.show(onSettings)
	wide(t, app)
	assert.True(t, shows(app.setup.cards, "Found: ~/.claude-work/CLAUDE.md, CLAUDE.md, 1 skill"))
	press(t, app, app.setup.cards, "Show the skills")
	assert.Contains(t, app.reader.shown.text, "house-style\nHow we write")
	app.reader.close()
	app.project.Agent.Own = true

	app.show(onHome)
	wide(t, app)
	assert.NotNil(t, buttons(app.home.beside.content)["Your skills · 1"])
	assert.NotNil(t, buttons(app.home.beside.content)["Your CLAUDE.md"])
	writes(t, app, "Why is it slow?")
	assert.Contains(t, sent("arguments"), "--plugin-dir")
	assert.NotContains(t, sent("arguments"), "tests first", "others can read a command line")
	assert.Contains(t, sent("prompt"), "Always write tests first")
	assert.Contains(t, sent("prompt"), "Keep the farm small")

	write(string(make([]byte, 300<<10)), app.project.Folder, "CLAUDE.md")
	_, err := app.withOwn(app.questionRequest(app.answer(app.session.current)))
	assert.ErrorContains(t, err, "CLAUDE.md can't go along")
}

func TestASkillUsedForAnAnswerIsToldOf(t *testing.T) {
	stint := ofTurn(&question.Turn{Asked: "How?", Did: []material.Look{{Skill: "house-style"}, {Path: "clock.go"}}})
	assert.Equal(t, "Use the skill house-style", stint.deeds[0].text)
	assert.Equal(t, []string{"house-style"}, stint.skills())
}
