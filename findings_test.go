package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/code"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
)

// found is an app with work that takes a file's line away and adds another,
// and a review of it that names both, a file that is as it was, and lines
// there never were.
func found(t *testing.T) (*app, *build.Build) {
	t.Helper()
	app, _, _ := reviewable(t)
	made := app.build("one")
	require.NotEqual(t, app.project.Folder, made.Folder)
	require.NoError(t, os.WriteFile(filepath.Join(made.Folder, "main.go"), []byte("package clock\n\nvar hours = 12\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(made.Folder, "same.txt"), []byte("one\ntwo\n"), 0o600))
	scope := part.Review("one")
	app.board.Add(
		part.Part{ID: "hours", Kind: part.Decision, Title: "It shows twelve hours", Scope: scope, Code: []part.Spot{
			{File: "main.go", First: 3, Text: "var hours = 12", Note: "Twelve."},
			{File: "main.go", First: 1, Text: "package main", Note: "It ran by itself."},
		}},
		part.Part{ID: "lost", Kind: part.Risk, Title: "It may stop", Scope: scope, Code: []part.Spot{{File: "clock.go", First: 9, Text: "stop()", Note: "Here."}}},
	)
	app.showReview("one")
	tick(t, app, 1280, 820)
	return app, made
}

func TestWhatIsFoundIsShownInTheWork(t *testing.T) {
	app, made := found(t)
	cards := app.specify.cards
	assert.Equal(t, []string{"var hours = 12", "package main", "stop()"}, snippets(cards))
	for _, words := range []string{"main.go · line 3", "Taken away by the work · was main.go · line 1", "These lines are not in clock.go as it is now"} {
		assert.True(t, shows(cards, words), words)
	}
	assert.Nil(t, buttons(cards)["Show it in the code"], "the Code page has another folder")

	press(t, app, cards, "Show it in what changed · 2 places")
	window := app.changesShown
	require.True(t, window.isOpen())
	tick(t, app, 1280, 820)
	assert.Equal(t, "main.go", window.browser.Shown())
	assert.True(t, shows(window.panel, "1 of 3  ·  It shows twelve hours"))
	notes := window.browser.View.Notes()
	require.Len(t, notes, 2)
	assert.Equal(t, [2]int{2, 2}, [2]int{notes[0].First, notes[0].Line})
	assert.False(t, notes[0].Old)
	assert.True(t, notes[0].Open)
	assert.Equal(t, code.ToneTalk, notes[0].Tone)
	assert.True(t, notes[1].Old, "it is said of the line that was")
	assert.Equal(t, 0, notes[1].Line)

	press(t, app, window.panel, "Next finding →")
	assert.Equal(t, "main.go", window.browser.Shown())
	press(t, app, window.panel, "Next finding →")
	assert.Equal(t, "clock.go", window.browser.Shown())
	gone := window.browser.View.Notes()
	require.Len(t, gone, 1)
	assert.Equal(t, -1, gone[0].Line, "no other lines are pointed at")
	assert.Contains(t, gone[0].Body, "not in the file as it is now")
	assert.Equal(t, code.ToneWarning, gone[0].Tone)
	press(t, app, window.panel, "Next finding →")
	assert.Equal(t, 0, window.at, "round again")
	press(t, app, window.panel, "← Previous finding")
	assert.Equal(t, 2, window.at)
	press(t, app, window.panel, "Close")

	app.showChanges(made)
	until(t, app, "the files", func() bool { return window.browser.Shown() != "" })
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.panel, "3 places explained from the review"))
	press(t, app, window.panel, "← Previous finding")
	assert.Equal(t, 2, window.at, "the last")
	for name, size := range map[string][2]int{"usual": {1280, 820}, "narrow": {820, 600}} {
		tick(t, app, size[0], size[1])
		assert.Greater(t, window.browser.View.GetWidget().Rect.Dy(), size[1]/4, name)
	}
}

func TestWhatIsSaidOfAFileThatIsAsItWas(t *testing.T) {
	app, made := found(t)
	app.changesShown.explain(made, "It counts", []part.Spot{{File: "same.txt", First: 2, Text: "two", Note: "Two."}, {File: "new.txt", Text: "x", Note: "So.", Example: true}})
	tick(t, app, 1280, 820)
	window := app.changesShown
	require.Len(t, window.findings, 4, "an example is nowhere")
	assert.Equal(t, 3, window.at)
	assert.Equal(t, "same.txt", window.browser.Shown())
	assert.Equal(t, 1, window.browser.View.Notes()[0].Line)
	text, err := changedSource{build: made}.Read("same.txt")
	require.NoError(t, err)
	assert.Equal(t, "one\ntwo\n", text.Text)
}

func TestAConversationAboutWhatWasFound(t *testing.T) {
	app, _ := found(t)
	next(t, app, `{"answer":"Here.","code":[{"file":"main.go","first_line":3,"text":"var hours = 12","note":"It is set."}]}`)
	key := partTopic("lost")
	app.talk.open(key)
	require.True(t, app.talk.start("Where?"))
	until(t, app, "the reply", func() bool { return len(app.talks) == 0 })
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.talk.bubbles, "main.go · line 3"))
	press(t, app, app.talk.bubbles, "Show it in what changed")
	assert.False(t, app.talk.isOpen())
	require.True(t, app.changesShown.isOpen())
	assert.Equal(t, 3, app.changesShown.at)
	tick(t, app, 1280, 820)
	press(t, app, app.changesShown.panel, "Close")
	assert.Equal(t, key, app.talk.key, "back in the conversation")
}

func TestACheckNamesPlaces(t *testing.T) {
	app, _, _ := reviewable(t)
	app.showReview("one")
	tick(t, app, 1280, 820)
	next(t, app, `{"title":"Clocks","parts":[{"kind":"risk","title":"It is bare","code":[{"file":"clock.go","first_line":1,"text":"package clock","note":"Nothing more."}]}]}`)
	press(t, app, app.specify.cards, "Check the work")
	until(t, app, "the check", idle(app))
	tick(t, app, 1280, 820)
	assert.Equal(t, []string{"package clock"}, snippets(app.specify.cards))
	assert.True(t, app.canShowCode(partTopic(titled(t, app, "It shows seconds").ID)), "it can be asked for")

	app.build("one").Removed = true
	app.refresh()
	assert.True(t, shows(app.specify.cards, "These lines are not in clock.go"), "it isn't in the application's own folder")
	assert.NotNil(t, buttons(app.specify.cards)["Show it in the code"])
	app.showChanges(app.build("one"))
	assert.False(t, app.changesShown.isOpen(), "where it ended wasn't kept")
}
