package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/question"
)

// sameFile is an agent that writes the same file whatever it is asked, and
// settles it when both sides are in it.
const sameFile = starts + `
if grep -q '<<<<<<<' colour.txt 2>/dev/null; then echo 'both' > colour.txt; else basename "$PWD" > colour.txt; fi
echo '{"type":"assistant","message":{"content":[{"type":"text","text":"## Built\nIt is there."}]}}'
echo '{"type":"result","subtype":"success"}'
`

// keeps accepts the work of a session and commits it, then presses merge.
func keeps(t *testing.T, app *app, answer *question.Answer) {
	t.Helper()
	app.openSession(answer.ID)
	tick(t, app, 1280, 820)
	require.Equal(t, finished, app.stage(answer))
	press(t, app, app.session.foot, "Keep it")
	require.Nil(t, app.window.Asking())
	press(t, app, app.keeping.cards, "Commit 1 file")
	until(t, app, "the commit", still(app))
	tick(t, app, 1280, 820)
	require.Empty(t, app.keeping.trouble)
	press(t, app, app.keeping.cards, "Merge into "+app.keeping.stand.Into+"…")
	app.window.Answer(true)
	until(t, app, "the merge", still(app))
	tick(t, app, 1280, 820)
}

// clashing are two sessions that changed the same, the first of them merged
// and the second refused.
func clashing(t *testing.T) (*app, *question.Answer, string, string) {
	t.Helper()
	app, source, folder := buildable(t, sameFile)
	builder := app.settings
	first, second := plans(t, app, "Red"), plans(t, app, "Blue")
	for _, each := range []*question.Answer{first, second} {
		app.openSession(each.ID)
		app.settings = builder
		tick(t, app, 1280, 820)
		does(t, app, "Agree and start", fine)
	}
	until(t, app, "both", rested(app))
	keeps(t, app, first)
	require.Equal(t, keptIt, app.stage(first))
	keeps(t, app, second)
	require.Equal(t, []string{"colour.txt"}, app.keeping.conflict)
	require.NotEqual(t, keptIt, app.stage(second))
	app.settings = builder
	return app, second, source, folder
}

func TestTheAgentSettlesAConflict(t *testing.T) {
	app, answer, source, folder := clashing(t)
	buttons(app.keeping.cards)["Have Claude settle it"].Click()
	tickOnce(t, app)
	next(t, app, fine)
	assert.Equal(t, onSession, app.page)
	until(t, app, "it and its check", rested(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "said"), "Bring the two together")
	assert.Contains(t, contents(t, folder, "said"), "colour.txt")
	assert.True(t, app.build(answer.Job()).Approved.IsZero(), "it is another work now, to be seen first")
	assert.NotContains(t, contents(t, source, "colour.txt"), "both", "nothing there yet")

	keeps(t, app, answer)
	require.Empty(t, app.keeping.conflict)
	require.Empty(t, app.keeping.trouble)
	assert.Equal(t, "both\n", contents(t, source, "colour.txt"))
	assert.Equal(t, keptIt, app.stage(answer))
	assert.False(t, app.build(answer.Job()).Settling())
}

func TestBringingTogetherCanBeUndone(t *testing.T) {
	app, answer, source, _ := clashing(t)
	made := app.build(answer.Job())
	buttons(app.keeping.cards)["Have Claude settle it"].Click()
	tickOnce(t, app)
	next(t, app, fine)
	until(t, app, "it and its check", rested(app))
	require.True(t, made.Settling())
	app.unsettle(made)
	app.window.Answer(true)
	assert.False(t, made.Settling())
	assert.Equal(t, filepath.Base(made.Tree)+"\n", contents(t, made.Folder, "colour.txt"))
	assert.NotContains(t, contents(t, source, "colour.txt"), "both")
	assert.Equal(t, finished, app.stage(answer))
}
