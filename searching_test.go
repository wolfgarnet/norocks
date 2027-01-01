package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/seek"
)

// searched is a project with something of each kind, the search open over it.
func searched(t *testing.T) *app {
	t.Helper()
	app, _ := atHome(t, farmWay)
	connected := t.TempDir()
	for path, text := range map[string]string{
		"docs/shop/spec.md": "# Shop\n\n- [x] Begin\n- [ ] Send the **parcel** by post", "parcel.go": "package parcel", "main.go": "package main // parcel", ".env": "parcel=1",
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(connected, path)), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(connected, path), []byte(text), 0o600))
	}
	app.useFolder(connected)
	said := &question.Answer{ID: "one", Title: "Save an invoice", Asked: app.now(), Jobs: []string{"job"}, Turns: []question.Turn{
		{Asked: "How?", Sections: []question.Section{{Title: "By post", Body: "First\nIt goes as a parcel.", Under: []question.Section{{Body: "With a stamp."}}}}},
	}}
	idea := &question.Answer{ID: "two", Title: "Parcel together", Idea: true, Asked: app.now(), Turns: []question.Turn{{Asked: "Together", Reply: "Who carries it?"}}}
	gone := &question.Answer{ID: "three", Title: "Old parcel", Discarded: true, Asked: app.now(), Turns: []question.Turn{{Asked: "Old"}}}
	app.project.Answers = []*question.Answer{said, idea, gone}
	app.project.Builds = []*build.Build{{Iteration: "job", Log: []build.Entry{{Kind: build.Says, Text: "The lorry is ready"}, {Kind: build.Did, Text: "Ran a lorry"}}}}
	app.board.AddTo("", part.Part{ID: "card", Kind: part.Decision, Title: "One file each", Body: "For every parcel", State: part.Accepted})
	app.project.Guides = []*guide.Guide{{Path: "docs/gone/spec.md", Title: "Harbour", Cards: []*guide.Card{
		{Title: "Ships"}, {Title: "Cranes", Explained: guide.Explained{Told: map[guide.Level]*guide.Telling{guide.Plain: {Text: "They lift a parcel."}}}},
	}}}
	app.search.open()
	until(t, app, "the documents", func() bool { return app.search.loading == nil })
	return app
}

// foundIn is what is found of a kind.
func foundIn(app *app, kind string, typed string) []string {
	var found []string
	for _, each := range app.search.find(kind, seek.For(typed)) {
		found = append(found, each.Label)
	}
	return found
}

func TestEverythingInTheProjectIsFound(t *testing.T) {
	app := searched(t)
	require.True(t, app.search.isOpen())
	for kind, want := range map[string][]string{
		inSessions:  {"Old parcel", "Save an invoice  “It goes as a parcel.”"},
		inIdeas:     {"Parcel together"},
		inCards:     {"Decision: One file each  “For every parcel”"},
		inGuides:    {"Harbour: Cranes  “They lift a parcel.”"},
		inDocuments: {"docs/shop/spec.md  “Send the parcel by post”"},
		inFiles:     {"parcel.go"},
		toDo:        nil,
	} {
		assert.Equal(t, want, foundIn(app, kind, "PARCEL"), kind)
	}
	assert.Equal(t, []string{"Save an invoice  “With a stamp.”"}, foundIn(app, inSessions, "invoice stamp"), "one word in its name, one in what was said")
	assert.Len(t, foundIn(app, inSessions, "lorry ready"), 1, "what was said at work too")
	assert.Empty(t, foundIn(app, inSessions, "ran"), "and not what was done")
	assert.Empty(t, foundIn(app, inFiles, "env"), "what may hold secrets isn't named")
	old := app.search.find(inSessions, seek.For("old"))[0]
	assert.True(t, strings.HasPrefix(old.Hint, "discarded"), old.Hint)
	assert.Equal(t, []int{0, 1, 2}, old.Positions)
	assert.Equal(t, []string{"Guard rails"}, foundIn(app, toDo, "guard"))
	assert.NotContains(t, foundIn(app, toDo, ""), searchName)
	assert.Empty(t, foundIn(app, inDocuments, ""), "nothing was written")
	assert.Len(t, foundIn(app, inIdeas, ""), 1)
}

func TestWhatIsFoundIsGoneTo(t *testing.T) {
	app := searched(t)
	pick := func(text string, label string) {
		t.Helper()
		app.search.open()
		until(t, app, "the documents", func() bool { return app.search.loading == nil })
		app.search.line.SetQuery(text)
		require.Equal(t, label, app.search.line.Selected())
		app.search.line.RunSelected()
		assert.False(t, app.search.isOpen())
		assert.Nil(t, app.search.things, "the texts aren't held on to")
		tick(t, app, 1280, 820)
	}
	pick("save invoice", "Save an invoice")
	assert.Equal(t, onSession, app.page)
	assert.Equal(t, "one", app.session.current)
	pick("harbour cranes", "Harbour: Cranes")
	assert.True(t, app.guides.isOpen())
	assert.Equal(t, 2, app.guides.guide().At)
	pick("send post", "docs/shop/spec.md  “Send the parcel by post”")
	assert.False(t, app.guides.isOpen(), "it lies over the window no more")
	assert.Equal(t, onCode, app.page)
	assert.Equal(t, "docs/shop/spec.md", app.browser.path)
	assert.Empty(t, app.guides.runs, "Claude is asked nothing")
	pick("decision file", "Decision: One file each")
	assert.Equal(t, "card", app.specify.picked)
	pick("guard", "Guard rails")
	assert.Equal(t, onRails, app.page)
}

func TestTheSearchLeavesWhatIsWritten(t *testing.T) {
	app := searched(t)
	app.search.line.Close()
	app.show(onHome)
	app.home.editor.SetText("Half a thought")
	app.home.editor.Focus(true)
	app.search.open()
	assert.True(t, app.search.isOpen())
	assert.True(t, app.dialogOpen())
	tick(t, app, 1280, 820)
	app.search.line.Close()
	assert.Equal(t, "Half a thought", app.home.editor.GetText())
	assert.True(t, app.home.editor.IsFocused(), "one goes on writing")
	app.switchTheme()
	app.rename()
	app.search.open()
	assert.False(t, app.search.isOpen(), "not over something that waits for an answer")
}
