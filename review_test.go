package main

import (
	"os"
	"path/filepath"
	"testing"

	stdimage "image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/config"
	"github.com/wolfgarnet/productmanager/part"
)

const works = starts + `
if [ -f clock.go ]; then echo '// 24 hours' >> clock.go; else
printf 'package clock\n' > clock.go
printf 'SECRET=1\n' > .env
printf 'module clock\n\nrequire example.com/fancy/v2 v2.0.0\n' > go.mod
fi
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"go test ./..."}}]}}'
echo '{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}'
printf '%s\n' '{"type":"assistant","message":{"content":[{"type":"text","text":"## Built\nA clock.\n\n## Differs\n- It shows seconds\n"}]}}'
echo '{"type":"result","subtype":"success"}'
`

// reviewable is an app with a finished build, and the settings of the agent
// that built it.
func reviewable(t *testing.T) (*app, config.Settings, string) {
	t.Helper()
	app, _, folder := buildable(t, works)
	builder := app.settings
	app.showBuild("one")
	app.startBuild("one", true)
	until(t, app, "the build", ended(app))
	require.True(t, app.build("one").Ended)
	tick(t, app, 1280, 820)
	return app, builder, folder
}

func titled(t *testing.T, app *app, title string) *part.Part {
	t.Helper()
	for _, each := range app.board.In(part.Review("one")).Parts {
		if each.Title == title {
			return each
		}
	}
	require.Fail(t, "no part "+title)
	return nil
}

func TestReviewingTheWork(t *testing.T) {
	app, builder, folder := reviewable(t)
	made := app.build("one")
	press(t, app, app.works.footer, "Review it…")
	assert.Contains(t, app.specify.document.Source(), "Not checked")
	checker := next(t, app, `{"title":"Clocks","parts":[{"kind":"decision","title":"It shows twelve hours","choices":["24 hours"]}]}`)
	press(t, app, app.specify.cards, "Check the work")
	until(t, app, "the check", idle(app))
	tick(t, app, 1280, 820)

	sent, arguments := contents(t, checker, "prompt"), contents(t, checker, "arguments")
	assert.Contains(t, sent, "package clock")
	assert.NotContains(t, sent, "SECRET=1")
	assert.NotContains(t, sent, "It shows seconds", "the check isn't told what the builder says")
	assert.Contains(t, arguments, "Read,Grep,Glob")
	source := app.specify.document.Source()
	assert.Contains(t, source, "as it is now")
	assert.Contains(t, source, "`go test ./...` went well")
	assert.Contains(t, source, "`example.com/fancy/v2`")
	assert.Contains(t, source, "`clock.go` new")
	assert.Contains(t, source, "secrets, are too long or no text: .env")

	hours, seconds := titled(t, app, "It shows twelve hours"), titled(t, app, "It shows seconds")
	library := titled(t, app, "The app uses the library example.com/fancy/v2")
	assert.Equal(t, part.Open, seconds.State)
	app.approve(made, nil)
	assert.True(t, made.Approved.IsZero(), "there is something open")
	click(t, app, seconds.ID, "Accept")
	click(t, app, library.ID, "Accept")
	require.NoError(t, app.change("Object", func() error { return app.board.Object(hours.ID, "Use 24") }))
	app.refresh()
	tick(t, app, 1280, 820)

	// Back to the builder, in the same session.
	app.settings = builder
	press(t, app, app.specify.footer, "Send it back · 1 change")
	require.True(t, app.page == onBuild)
	until(t, app, "the build again", ended(app))
	assert.Contains(t, contents(t, folder, "said"), "It shows twelve hours: no. Use 24")
	assert.Contains(t, contents(t, folder, "arguments"), "--resume\n"+made.Session)
	app.showReview("one")
	tick(t, app, 1280, 820)
	assert.False(t, app.checked(made))

	next(t, app, `{"title":"Clocks","parts":[{"kind":"decision","title":"It shows 24 hours","replaces":"`+hours.ID+`"}]}`)
	press(t, app, app.specify.footer, "Check it again")
	until(t, app, "the second check", idle(app))
	tick(t, app, 1280, 820)
	assert.Equal(t, "It shows twelve hours", app.board.Find(hours.ID).Title, "only proposed")
	click(t, app, hours.ID, "Use the change")
	click(t, app, hours.ID, "Accept")
	for _, each := range app.board.In(part.Review("one")).LeftOpen() {
		click(t, app, each.ID, "Accept") // what the builder said again
	}
	app.approve(made, nil)
	require.NotNil(t, app.window.Asking(), "the check wasn't given all")
	app.window.Answer(true)
	assert.True(t, app.approved(made))
	assert.Equal(t, "✓ Accepted", app.reviewLabel(made))
	assert.Contains(t, app.specText(), "| Iteration 1: Show the time · the work | It shows 24 hours |")

	require.NoError(t, os.WriteFile(filepath.Join(made.Folder, "clock.go"), []byte("package other\n"), 0o600))
	app.showReview("one")
	assert.NotEqual(t, made.Kept, app.examined["one"].print, "a change after the yes is seen")
	require.NoError(t, app.close())
	again := opened(t, options{store: app.store})
	assert.True(t, again.approved(again.build("one")))
}

func TestACheckThatFailsOrFindsNothing(t *testing.T) {
	app, _, _ := reviewable(t)
	made := app.build("one")
	app.showReview("one")
	app.settings = runs(agent.Settings{Command: []string{"sh", "-c", "echo offline >&2; exit 1"}})
	sends(app)
	until(t, app, "the failure", idle(app))
	assert.Contains(t, app.failure, "offline")
	assert.Empty(t, made.Checked)
	next(t, app, `{"title":"Clocks","parts":[]}`)
	sends(app)
	assert.NotEmpty(t, app.canBuild("one"), "the work stays as it is while it is checked")
	until(t, app, "the check", idle(app))
	assert.Empty(t, app.failure)
	assert.True(t, app.checked(made))

	app.works.discard(made)
	app.window.Answer(true)
	assert.Empty(t, app.board.In(part.Review("one")).Parts)
	tick(t, app, 1280, 820)
	assert.Equal(t, part.Listed, app.specify.scope)
}

func TestALibraryIsAskedAboutUnlessItWasSpokenOf(t *testing.T) {
	app := begun(t)
	app.board.AddTo("one", part.Part{Kind: part.Decision, Title: "Use Fancy for the digits", State: part.Accepted}, part.Part{Kind: part.Decision, Title: "Use dull", State: part.Dropped})
	found := app.unspoken("one", []string{"example.com/fancy/v2", "example.com/dull", "digit"})
	assert.Equal(t, []string{"example.com/dull", "digit"}, found)
}

func TestTheReviewFitsItsPage(t *testing.T) {
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "narrow": {X: 820, Y: 600}} {
		t.Run(name, func(t *testing.T) {
			app, _, _ := reviewable(t)
			check := func(what string) {
				for range 5 {
					tick(t, app, size.X, size.Y)
				}
				for _, each := range []*widget.Container{app.specify.header, app.specify.cards, app.specify.footer} {
					walk(each, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
						rect := child.GetWidget().Rect
						assert.True(t, rect.In(within), "%s: %T at %v is outside %v", what, child, rect, within)
					})
				}
			}
			app.showReview("one")
			check("the beginning")
			next(t, app, `{"title":"Clocks","parts":[{"kind":"decision","title":"It shows twelve hours, which is not what most people in the plan would expect of it","why":"It is what the library does","choices":["24 hours"]}]}`)
			sends(app)
			until(t, app, "the check", idle(app))
			check("the parts")
		})
	}
}
