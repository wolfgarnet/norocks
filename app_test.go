package main

import (
	stdimage "image"
	"image/color"
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/fonts"

	"github.com/wolfgarnet/norocks/lettering"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/sample"
)

// recorder is a clipboard of the test's own: the real one is never touched.
type recorder struct{ text string }

func (clipboard *recorder) Write(value string) error { clipboard.text = value; return nil }
func (clipboard *recorder) Read() (string, error)    { return clipboard.text, nil }

func newTestApp(t *testing.T) *app {
	t.Helper()
	return opened(t, options{demo: true})
}

// opened makes the app, its projects in a folder of the test's own, and goes
// to the page the spec is at.
func opened(t *testing.T, given options) *app {
	t.Helper()
	made := started(t, given)
	if len(made.board.Parts) > 0 {
		made.show(onSpecify)
	} else {
		made.show(onDescribe)
	}
	return made
}

// started is the app as it opens.
func started(t *testing.T, given options) *app {
	t.Helper()
	given.scale, given.clipboard = 1, &recorder{}
	if given.store.Folder == "" {
		given.store.Folder = t.TempDir()
	}
	made, err := newApp(given)
	require.NoError(t, err)
	// The size of what is on show is not to depend on the screen of who tests.
	made.window.Follow(nil)
	made.still = true // the tests of movement turn it on
	return made
}

// tick runs the window and draws it, which lays it out, until it settles.
func tick(t *testing.T, app *app, width int, height int) {
	t.Helper()
	screen := ebiten.NewImage(width, height)
	for range 12 {
		app.window.Layout(width, height)
		require.NoError(t, app.window.Update())
		app.window.Draw(screen)
	}
}

// specified is an app whose first made-up reply has arrived.
func specified(t *testing.T) *app {
	t.Helper()
	app := newTestApp(t)
	app.describe.editor.SetText(sample.Description)
	sends(app)
	arrive(t, app)
	return app
}

func arrive(t *testing.T, app *app) {
	t.Helper()
	for range 1000 {
		if app.settling() {
			tick(t, app, 1280, 820)
			return
		}
		app.poll()
	}
	t.Fatal("the reply never arrived")
}

// buttons are the buttons under a widget, by label.
func buttons(under widget.PreferredSizeLocateableWidget) map[string]*widget.Button {
	found := map[string]*widget.Button{}
	walk(under, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		if button, ok := each.(*widget.Button); ok {
			found[button.Text().Label] = button
		}
	})
	return found
}

// walk visits the widgets in containers, each with its parent's place.
func walk(from widget.PreferredSizeLocateableWidget, visit func(each widget.PreferredSizeLocateableWidget, within stdimage.Rectangle)) {
	parent, ok := from.(interface {
		Children() []widget.PreferredSizeLocateableWidget
	})
	if !ok {
		return
	}
	for _, child := range parent.Children() {
		visit(child, from.GetWidget().Rect)
		walk(child, visit)
	}
}

func click(t *testing.T, app *app, id string, label string) {
	t.Helper()
	button := buttons(app.specify.shown[id].container)[label]
	require.NotNil(t, button, "no button %q on %s", label, id)
	button.Click()
	event.ExecuteDeferred()
	tick(t, app, 1280, 820)
}

func TestTheReplyArrivesInParts(t *testing.T) {
	app := newTestApp(t)
	sends(app)
	assert.False(t, app.page == onSpecify, "nothing written, nothing sent")
	app.describe.editor.SetText("An app")
	sends(app)
	assert.True(t, app.page == onSpecify)
	assert.Empty(t, app.specify.shown, "one by one")
	arrive(t, app)
	assert.Len(t, app.specify.shown, len(sample.Rounds()[0]))
	assert.Equal(t, "question-approve", app.specify.picked, "the first that asks something")
	assert.Contains(t, app.specify.document.Source(), "The spec grows here")
}

func TestSettlingByButtons(t *testing.T) {
	app := specified(t)
	click(t, app, "decision-offline", "Accept")
	assert.Contains(t, app.specify.document.Source(), "Keep every invoice on the phone first")
	click(t, app, "question-approve", "No, the owner approves")
	assert.Contains(t, app.specify.document.Source(), "No, the owner approves")
	click(t, app, "requirement-customers", "Divide")
	assert.Nil(t, app.board.Find("requirement-work"), "only proposed")
	click(t, app, "requirement-customers", "Use the change")
	assert.NotNil(t, app.board.Find("requirement-work"))
	click(t, app, "question-paid", "You propose")
	assert.Equal(t, part.Decision, app.board.Find("decision-paid").Kind)
	click(t, app, "question-paid", "Reopen")
	assert.Nil(t, app.board.Find("decision-paid"))
}

func TestWritingOnAPart(t *testing.T) {
	app := specified(t)
	app.specify.pick("requirement-minute")
	app.partKey(ebiten.KeyE)
	writing := app.specify.writing
	require.NotNil(t, writing)
	assert.False(t, writing.editor.IsFocused(), "the key's own letter must not land in it")
	tick(t, app, 1280, 820)
	assert.True(t, writing.editor.IsFocused())
	assert.True(t, app.window.TakesKeys())
	writing.editor.SetText("Written in 30 seconds")
	click(t, app, "requirement-minute", "Use my words")
	assert.Contains(t, app.specify.document.Source(), "- Written in 30 seconds\n")

	app.specify.write("risk-lost", part.Object)
	tick(t, app, 1280, 820)
	assert.True(t, app.escape())
	assert.Nil(t, app.specify.writing)
	assert.Equal(t, part.Open, app.board.Find("risk-lost").State)

	app.specify.write("risk-lost", part.Object)
	app.specify.submit()
	assert.NotNil(t, app.specify.writing, "an empty objection stays open")
}

func TestExplainingChangesNothing(t *testing.T) {
	app := specified(t)
	before := app.specify.document.Source()
	app.specify.pick("decision-offline")
	app.partKey(ebiten.KeyX)
	require.True(t, app.popup.IsOpen())
	require.Len(t, app.popup.Items(), len(app.questions.For(part.Decision))+2)
	app.popup.Items()[1].Run()
	app.box.submit()
	thread := app.board.Find("decision-offline").Thread
	require.Len(t, thread, 1)
	assert.Contains(t, thread[0].Reply, "paper pad")
	assert.Equal(t, before, app.specify.document.Source())
	assert.Equal(t, "decision-offline", app.specify.picked)
}

func TestTheNextRoundFollowsASend(t *testing.T) {
	app := specified(t)
	first := len(app.board.Parts)
	sends(app)
	assert.Len(t, app.board.Parts, first, "nothing changed, nothing sent")
	click(t, app, "decision-offline", "Accept")
	sends(app)
	arrive(t, app)
	assert.Greater(t, len(app.board.Parts), first)
	assert.Zero(t, app.board.Unsent())
}

func TestTheFilter(t *testing.T) {
	app := specified(t)
	click(t, app, "decision-offline", "Accept")
	app.specify.filter.Pick(showSettled)
	event.ExecuteDeferred()
	assert.Contains(t, app.specify.shown, "decision-offline")
	assert.NotContains(t, app.specify.shown, "decision-numbers")
	app.specify.filter.Pick(showOpen)
	event.ExecuteDeferred()
	assert.NotContains(t, app.specify.shown, "decision-offline")
}

// TestCardsHoldWhatIsOnThem checks no text or button runs out of its card
// or over another, in narrow and wide windows and at a larger scale.
func TestCardsHoldWhatIsOnThem(t *testing.T) {
	for name, size := range map[string][2]int{"wide": {1600, 1000}, "usual": {1280, 820}, "narrow": {820, 600}} {
		t.Run(name, func(t *testing.T) {
			app := specified(t)
			app.specify.askFrom("decision-offline", explain(app, 0))
			app.box.submit()
			require.NoError(t, app.board.Propose("decision-numbers", part.Proposal{Version: &part.Version{Title: "Number invoices per phone, with the phone's letter first", Why: "No signal is needed, and two phones can never collide"}}))
			require.NoError(t, app.board.Propose("requirement-customers", part.Proposal{Pieces: sample.Pieces("requirement-customers")}))
			app.failures["risk-lost"] = failed{about: about{action: part.Ask, asked: "Why?"}, reason: "There was no connection to the agent, which can happen on a train"}
			app.specify.write("question-approve", part.Answer)
			tick(t, app, size[0], size[1])
			bottom := 0
			for _, each := range app.board.Parts {
				container := app.specify.shown[each.ID].container
				box := container.GetWidget().Rect
				require.False(t, box.Empty(), each.ID)
				assert.GreaterOrEqual(t, box.Min.Y, bottom, "%s lies over the card before", each.ID)
				bottom = box.Max.Y
				walk(container, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
					rect := child.GetWidget().Rect
					assert.True(t, rect.In(within), "%s: %T at %v is outside %v", each.ID, child, rect, within)
					if text, ok := child.(*widget.Text); ok {
						width, height := text.PreferredSize()
						assert.LessOrEqual(t, width, rect.Dx()+1, "%s: %q is wider than its place", each.ID, text.Label)
						assert.LessOrEqual(t, height, rect.Dy()+1, "%s: %q is taller than its place", each.ID, text.Label)
					}
				})
			}
		})
	}
}

func TestSwitchingThemeKeepsTheWork(t *testing.T) {
	app := specified(t)
	click(t, app, "decision-offline", "Accept")
	app.switchTheme()
	tick(t, app, 1280, 820)
	assert.Equal(t, evening.Background, app.palette.Background)
	assert.Equal(t, sample.Description, app.describe.editor.GetText())
	assert.Equal(t, part.Accepted, app.board.Find("decision-offline").State)
}

func TestUnsavedWorkIsNamed(t *testing.T) {
	app := newTestApp(t)
	assert.Empty(t, app.unsaved())
	app.describe.editor.SetText("An app")
	assert.NotEmpty(t, app.unsaved(), "a demo is never saved")
}

// TestColoursRead checks text against what it is drawn on, by the WCAG
// contrast for text.
func TestColoursRead(t *testing.T) {
	for name, theme := range map[string]colours{"daylight": daylight, "evening": evening} {
		assert.GreaterOrEqual(t, contrast(theme.Text, theme.Background), 4.5, name)
		assert.GreaterOrEqual(t, contrast(theme.Dim, theme.Background), 4.5, name)
		assert.GreaterOrEqual(t, contrast(theme.OnKind, theme.Accent), 4.5, name)
		assert.GreaterOrEqual(t, contrast(theme.Text, mix(theme.Accent, theme.Background, 0.16)), 4.5, "%s: long words", name)
		marked := mix(theme.Accent, theme.Raised, 0.28)
		assert.GreaterOrEqual(t, contrast(theme.Text, marked), 4.5, "%s: a card the user was led to", name)
		for _, icon := range []color.Color{theme.Done, theme.Agent, theme.Waits, theme.Risk} {
			assert.GreaterOrEqual(t, contrast(icon, marked), 3.0, "%s: its icon", name)
		}
		assert.GreaterOrEqual(t, contrast(theme.Waits, mix(theme.Accent, theme.Raised, 0.10)), 4.5, "%s: a session under the mouse", name)
		for _, ink := range []color.Color{theme.Agent, theme.Waits, theme.Done, theme.Risk} {
			assert.GreaterOrEqual(t, contrast(ink, theme.Background), 4.5, name)
			assert.GreaterOrEqual(t, contrast(ink, theme.Raised), 4.5, name)
		}
		for _, kind := range append(slices.Clone(part.Kinds), part.Iteration, part.Step) {
			fill := mix(theme.kind(kind), theme.Raised, 0.10)
			assert.GreaterOrEqual(t, contrast(theme.OnKind, theme.kind(kind)), 4.5, "%s: on %s", name, kind)
			assert.GreaterOrEqual(t, contrast(theme.kind(kind), fill), 4.5, "%s: %s on its card", name, kind)
			assert.GreaterOrEqual(t, contrast(theme.Dim, fill), 4.5, "%s: dim on %s", name, kind)
		}
	}
}

func TestTheFontHasEveryCharacter(t *testing.T) {
	missing, err := fonts.MissingFrom(lettering.Inter, "✓→←▼·…’×≤•")
	require.NoError(t, err)
	assert.Empty(t, string(missing))
}

// explain is a question about a part, as the app comes with them.
func explain(app *app, place int) *question.Template {
	return app.questions.For(part.Decision)[place]
}

// sends sends what there is, with every card on show.
func sends(app *app) {
	if app.page == onDescribe && app.describe.editor.GetText() != "" {
		app.showScope("")
	}
	app.send()
}
