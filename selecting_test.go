package main

import (
	stdimage "image"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/menu"
)

// clipped is a clipboard of the test's own.
type clipped struct{ value string }

func (clipped *clipped) Write(value string) error { clipped.value = value; return nil }

func (clipped *clipped) Read() (string, error) { return clipped.value, nil }

// clips gives an app a clipboard that isn't the user's.
func clips(app *app) *clipped {
	made := &clipped{}
	for _, each := range []*kits{app.pages, app.dialogs} {
		each.kit.Clipboard = made
	}
	return made
}

// textWith is the text on show that has some words.
func textWith(t *testing.T, region *readable, words string) *prose {
	t.Helper()
	for _, each := range region.texts() {
		if strings.Contains(each.words, words) {
			return each
		}
	}
	require.Fail(t, "no text with "+words)
	return nil
}

// where is the point of some words in a text.
func where(text *prose, words string) stdimage.Point {
	return text.pointOf(strings.Index(text.words, words))
}

func named(items []menu.Item) []string {
	var found []string
	for _, each := range items {
		if each.Name != "" {
			found = append(found, each.Name)
		}
	}
	return found
}

func TestSelectingAcrossMessages(t *testing.T) {
	app, _ := atHome(t, explained)
	clipboard := clips(app)
	writes(t, app, "Why is it slow?")
	region := &readable{within: app.session.content, scroll: app.session.scroll}
	mine, theirs := textWith(t, region, "Why is it slow?"), textWith(t, region, "It reads every file")
	app.selection.begin(region, where(mine, "slow"))
	require.True(t, app.selection.dragging)
	assert.False(t, app.selection.some(), "it is only pressed")
	app.selection.drag(where(theirs, "every"))
	assert.Equal(t, "slow?\n\nIt reads ", app.selection.text())
	app.selection.copy()
	assert.Equal(t, "slow?\n\nIt reads ", clipboard.value)
	assert.Contains(t, named(app.copyItems("All")), "Copy what is selected")

	// What is shown is made again, as when something else arrives.
	app.selection.dragging = false
	app.refresh()
	tick(t, app, 1280, 820)
	app.selection.mark()
	assert.Equal(t, "slow?\n\nIt reads ", app.selection.text())
	assert.NotZero(t, textWith(t, region, "Why is it slow?").to, "it is marked there too")

	// Upwards is the same.
	app.selection.begin(region, where(textWith(t, region, "It reads"), "every"))
	app.selection.drag(where(textWith(t, region, "Why is"), "slow"))
	assert.Equal(t, "slow?\n\nIt reads ", app.selection.text())

	app.selection.begin(region, stdimage.Pt(-5, -5))
	assert.False(t, app.selection.some(), "a press elsewhere lets go of it")
	assert.Equal(t, []string{"Copy"}, named(app.copyItems("All")))
}

func TestLettersAreFoundWhereTheyAre(t *testing.T) {
	app := newTestApp(t)
	long := "Use **bold words**, and `code` here, with æøå. It goes on for longer than fits on one line.\n\n- A point that goes on to another line, under its beginning"
	shown := app.markdown(long, &slot{width: 260})[0].(*widget.Container).Children()[0].(*prose)
	shown.SetLocation(stdimage.Rect(10, 20, 270, 400))
	require.Greater(t, len(shown.rows), 3)
	for at := range shown.words {
		if shown.words[at] == ' ' || shown.words[at] == '\n' {
			continue // the end of one row is the beginning of the next
		}
		assert.Equal(t, at, shown.letterAt(shown.pointOf(at).Add(stdimage.Pt(1, 0))), shown.words[at:])
	}
	assert.Equal(t, 0, shown.letterAt(stdimage.Pt(0, 0)))
	assert.Equal(t, len(shown.words), shown.letterAt(stdimage.Pt(900, 900)))

	shown.from, shown.to = 4, 30
	assert.NotPanics(t, func() { shown.Render(ebiten.NewImage(300, 400)) })
}

func TestATableIsCopiedAsOne(t *testing.T) {
	app := newTestApp(t)
	clips(app)
	within := app.column(8, app.kit.InsetsSimple(0))
	within.AddChild(app.markdown("| Name | Size |\n|---|---|\n| One | 1 |\n\n```\nfor each {\n    go\n}\n```", &slot{width: 300})...)
	region := &readable{within: within, scroll: app.kit.Scroll(within)}
	region.scroll.GetWidget().Rect = stdimage.Rect(0, 0, 300, 400)
	within.SetLocation(stdimage.Rect(0, 0, 300, 400))
	within.RequestRelayout()
	within.Render(ebiten.NewImage(300, 400))
	texts := region.texts()
	require.Len(t, texts, 5)
	app.selection.begin(region, texts[0].pointOf(0))
	require.NotNil(t, app.selection.in)
	app.selection.drag(stdimage.Pt(299, 399))
	assert.Equal(t, "Name\tSize\nOne\t1\n\nfor each {\n    go\n}", app.selection.text())
}

// pressRight presses the right button at a point, as the window has it: what
// holds something is told before what is in it.
func pressRight(under *widget.Container, point stdimage.Point) {
	press := func(target *widget.Widget) {
		target.MouseButtonPressedEvent.Fire(&widget.WidgetMouseButtonPressedEventArgs{
			Widget: target, Button: ebiten.MouseButtonRight, OffsetX: point.X - target.Rect.Min.X, OffsetY: point.Y - target.Rect.Min.Y,
		})
	}
	press(under.GetWidget())
	walk(under, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		if point.In(each.GetWidget().Rect) {
			press(each.GetWidget())
		}
	})
	event.ExecuteDeferred()
}

func TestCopyingAMessage(t *testing.T) {
	app, _ := atHome(t, explained)
	clipboard := clips(app)
	long := "Why is it slow?" + strings.Repeat("\nAnd this", 60)
	writes(t, app, long)
	assert.False(t, shows(app.session.content, long), "it is shown shorter")
	pressRight(app.session.content, where(textWith(t, &readable{within: app.session.content}, "Why is it slow?"), "slow"))
	require.True(t, app.popup.IsOpen())
	require.Equal(t, "Copy", app.popup.Items()[0].Name)
	app.popup.Items()[0].Run()
	assert.Equal(t, long, clipboard.value, "all of it is copied")
}

func TestDiscardingASession(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why is it slow?")
	answer := app.answer(app.session.current)
	assert.Contains(t, named(app.session.items(answer)), "Discard")
	app.discard(answer)
	tick(t, app, 1280, 820)
	assert.True(t, app.page == onHome)
	assert.Empty(t, app.entries(false))
	assert.False(t, shows(app.home.content, answer.Title))

	press(t, app, app.home.content, "Discarded · 1")
	assert.True(t, shows(app.home.content, answer.Title))
	app.openSession(answer.ID)
	tick(t, app, 1280, 820)
	assert.Contains(t, named(app.session.items(answer)), "Bring it back")
	app.bringBack(answer)
	assert.Len(t, app.entries(false), 1)

	// Going on with one brings it back by itself.
	app.discard(answer)
	app.openSession(answer.ID)
	tick(t, app, 1280, 820)
	writes(t, app, "And now?")
	assert.False(t, answer.Discarded)
}

func TestASessionAtWorkIsntDiscarded(t *testing.T) {
	app, _ := atHome(t, explained)
	app.home.editor.SetText("Why is it slow?")
	press(t, app, app.home.head, "Send")
	answer := app.project.Answers[0]
	if app.answering[answer.ID] == nil {
		t.Skip("it answered already")
	}
	app.discard(answer)
	assert.False(t, answer.Discarded)
	assert.Contains(t, app.window.Notices.Notice(), "at work")
	until(t, app, "the reply", answered(app))
}
