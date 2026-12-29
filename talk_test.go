package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	stdimage "image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent/agenttest"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

func quiet(app *app) func() bool { return func() bool { return len(app.talks) == 0 } }

// says writes something in the conversation on show and waits for a reply.
func says(t *testing.T, app *app, text string, reply string) string {
	t.Helper()
	folder := next(t, app, reply)
	app.talk.editor.SetText(text)
	press(t, app, app.talk.footer, "Send")
	until(t, app, "the reply", quiet(app))
	tick(t, app, 1280, 820)
	return folder
}

// concludes asks for a conclusion and waits for it.
func concludes(t *testing.T, app *app, reply string) {
	t.Helper()
	next(t, app, reply)
	press(t, app, app.talk.footer, "Write a conclusion…")
	until(t, app, "the conclusion", quiet(app))
	tick(t, app, 1280, 820)
	require.NotNil(t, app.talk.draft)
}

func TestTalkingAboutACardAndChangingIt(t *testing.T) {
	app := begun(t)
	click(t, app, "part-2", "Accept")
	before := app.board.Spec("")
	click(t, app, "part-2", "Discuss…")
	require.True(t, app.talk.isOpen())
	assert.Nil(t, buttons(app.talk.footer)["Write a conclusion…"], "nothing said yet")
	says(t, app, "Why not codes?", `{"answer":"Codes are for **pilots**.","suggestions":["Both?"]}`)
	assert.Empty(t, app.talk.editor.GetText())
	folder := next(t, app, `{"answer":"Then both."}`)
	press(t, app, app.talk.footer, "Both?")
	until(t, app, "the reply", quiet(app))
	sent, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	assert.Contains(t, string(sent), "Why not codes?", "the agent is told what was said")
	assert.Len(t, app.board.Find("part-2").Thread, 2)
	assert.Equal(t, before, app.board.Spec(""), "talk changes nothing")

	concludes(t, app, `{"title":"Use names, with codes after","body":"Both are searched."}`)
	app.talk.draft.SetText("Use names, codes after\nBoth are searched.")
	press(t, app, app.talk.footer, "Change the card to this")
	assert.False(t, app.talk.isOpen())
	found := app.board.Find("part-2")
	assert.Equal(t, "Use names, codes after", found.Title)
	assert.Equal(t, "Clearer", found.Why)
	assert.Equal(t, part.Open, found.State, "to be settled again")
	app.steps.Undo()
	assert.Equal(t, part.Accepted, app.board.Find("part-2").State)
	assert.Len(t, app.board.Find("part-2").Thread, 2, "what was said stays")
}

func TestAConclusionUnderACardAndAsAnAnswer(t *testing.T) {
	app := begun(t)
	click(t, app, "part-3", "Discuss…")
	says(t, app, "On all phones?", `{"answer":"Yes?"}`)
	concludes(t, app, `{"title":"Small phones too"}`)
	press(t, app, app.talk.footer, "Put it under the card")
	click(t, app, "part-3", "Accept")
	assert.Contains(t, app.specify.document.Source(), "- Two clocks show at once\n  - Small phones too\n")
	app.steps.Undo()
	tick(t, app, 1280, 820)
	click(t, app, "part-3", "Take it away")
	assert.Empty(t, app.board.Find("part-3").Concluded)

	click(t, app, "part-1", "Discuss…")
	says(t, app, "Two are enough", `{"answer":"Fixed, then?"}`)
	concludes(t, app, `{"title":"Fixed ones"}`)
	app.talk.close()
	assert.Equal(t, part.Open, app.board.Find("part-1").State, "closing takes nothing back")
	app.talk.open(partTopic("part-1"))
	tick(t, app, 1280, 820)
	require.NotNil(t, app.talk.draft, "the conclusion is kept")
	assert.True(t, shows(app.talk.footer, "Only “Use it as my answer” settles it"))
	press(t, app, app.talk.footer, "Use it as my answer")
	assert.Equal(t, "Fixed ones", app.board.Find("part-1").Outcome)
}

// shows says a text is somewhere in what a container holds.
func shows(under *widget.Container, words string) bool {
	found := false
	walk(under, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		if text, ok := child.(*widget.Text); ok && strings.Contains(text.Label, words) {
			found = true
		}
		if text, ok := child.(*prose); ok && strings.Contains(text.words, words) {
			found = true
		}
	})
	return found
}

func TestAConclusionWaitsUntilItIsUsed(t *testing.T) {
	const waits = "Conclusion waiting"
	app := begun(t)
	assert.False(t, shows(app.specify.cards, waits))
	click(t, app, "part-1", "Discuss…")
	says(t, app, "Two are enough", `{"answer":"Fixed, then?"}`)
	concludes(t, app, `{"title":"Fixed ones"}`)
	app.talk.draft.SetText("Two fixed ones")
	require.NoError(t, app.close(), "the window is closed while it is edited")

	loaded, err := app.store.Load(app.project.ID)
	require.NoError(t, err)
	loaded.Conclusions["part:gone"] = "About nothing"
	again := opened(t, options{store: app.store})
	again.use(loaded, nil)
	tick(t, again, 1280, 820)
	assert.Len(t, again.talk.drafts, 1, "one about something gone is dropped")
	assert.True(t, shows(again.specify.cards, waits))
	again.talk.open(partTopic("part-1"))
	tick(t, again, 1280, 820)
	press(t, again, again.talk.footer, "Use it as my answer")
	tick(t, again, 1280, 820)
	assert.Equal(t, "Two fixed ones", again.board.Find("part-1").Outcome)
	assert.False(t, shows(again.specify.cards, waits))
	again.collect()
	assert.Empty(t, again.project.Conclusions)
}

func TestTalkingAboutASection(t *testing.T) {
	app, _ := asker(t, cause)
	fillIn(t, app, "Explain error", "panic")
	until(t, app, "the answer", answered(app))
	tick(t, app, 1280, 820)
	press(t, app, app.asked.cards, "Discuss…") // the last section's
	says(t, app, "Which number?", `{"answer":"The invoice's."}`)
	concludes(t, app, `{"title":"The invoice has no number","body":"Until there is signal."}`)
	press(t, app, app.talk.footer, "Put it under the section")
	answer := app.project.Answers[0]
	under := answer.Section(0, 1, 0)
	require.NotNil(t, under)
	assert.Equal(t, "Until there is signal.", under.Body)

	app.talk.open(sectionTopic(answer.ID, []int{0, 1, 0}))
	says(t, app, "Shorter", `{"answer":"No signal, no number?"}`)
	concludes(t, app, `{"title":"No signal, no number"}`)
	press(t, app, app.talk.footer, "Change the section to this")
	assert.Equal(t, "No signal, no number", answer.Section(0, 1, 0).Title)
	press(t, app, app.asked.cards, "Put it back")
	assert.Equal(t, "The invoice has no number", answer.Section(0, 1, 0).Title)
	press(t, app, app.asked.cards, "Take it away")
	assert.Nil(t, answer.Section(0, 1, 0))

	require.NoError(t, app.close())
	again := opened(t, options{store: app.store})
	assert.Len(t, again.project.Answers[0].Section(0, 1).Thread, 1)
}

func TestAReplyArrivesAfterTheWindowIsClosed(t *testing.T) {
	app := begun(t)
	broken, _ := agenttest.Script(t, "echo offline >&2; exit 1")
	app.settings = runs(broken)
	app.talk.open(partTopic("part-2"))
	app.talk.editor.SetText("Why?")
	app.talk.send()
	assert.True(t, app.escape() || app.talk.isOpen())
	app.talk.close()
	until(t, app, "the failure", quiet(app))
	app.talk.open(partTopic("part-2"))
	tick(t, app, 1280, 820)
	next(t, app, `{"answer":"Because"}`)
	press(t, app, app.talk.bubbles, "Try again")
	until(t, app, "the reply", quiet(app))
	assert.Equal(t, []part.Exchange{{Asked: "Why?", Reply: "Because"}}, app.board.Find("part-2").Thread)

	slow, _ := agenttest.Script(t, "sleep 30")
	app.settings = runs(slow)
	app.talk.editor.SetText("And?")
	press(t, app, app.talk.footer, "Send")
	assert.False(t, app.leave())
	press(t, app, app.talk.footer, "Stop")
	assert.Empty(t, app.talks)
}

func TestEverythingAskedCanReadTheCode(t *testing.T) {
	app := begun(t)
	code := t.TempDir()
	app.useFolder(code)
	reads := func(folder string) {
		t.Helper()
		arguments, err := os.ReadFile(filepath.Join(folder, "arguments"))
		require.NoError(t, err)
		assert.Contains(t, string(arguments), "--restricted\n--tools\nRead,Grep,Glob\n")
	}
	folder := next(t, app, `{"answer":"Yes"}`)
	app.specify.askFrom("part-2", explain(app, 0))
	app.box.submit()
	until(t, app, "the reply", idle(app))
	reads(folder)
	app.talk.open(partTopic("part-2"))
	reads(says(t, app, "Is it built?", `{"answer":"No"}`))
	app.talk.close()
	click(t, app, "part-2", "Accept")
	folder = next(t, app, `{"title":"Clocks","parts":[]}`)
	sends(app)
	until(t, app, "the round", idle(app))
	reads(folder)

	require.NoError(t, os.Remove(code))
	click(t, app, "part-3", "Accept")
	sends(app)
	assert.Contains(t, app.failure, "can't be read")
	assert.Equal(t, 1, app.changes(""))
}

func TestAFolderForANewApp(t *testing.T) {
	app := newTestApp(t)
	for name, fine := range map[string]bool{"clocks": true, "..": false, "a/b": false} {
		assert.Equal(t, fine, folderProblem(name) == "", name)
	}
	assert.False(t, app.talk.isOpen())
}

// TestAConversationHoldsWhatIsInIt checks bubbles and footer stay inside
// the window, whatever is said.
func TestAConversationHoldsWhatIsInIt(t *testing.T) {
	for name, size := range map[string][2]int{"usual": {1280, 820}, "narrow": {760, 560}} {
		t.Run(name, func(t *testing.T) {
			app := specified(t)
			tick(t, app, size[0], size[1])
			found := app.board.Find("decision-offline")
			found.Kind = part.Question // its conclusion has the most under it
			found.Thread = []part.Exchange{
				{Asked: "Why?", Reply: "Because:\n\n- one\n- two\n\n```\n" + strings.Repeat("code", 70) + "\n```"},
				{Asked: strings.Repeat("path/", 80) + " " + strings.Repeat("and some words ", 40), Reply: "Yes"},
			}
			app.talk.suggestions[partTopic(found.ID)] = []string{"Say it more simply", "What would you do instead of this, if it were yours?"}
			for _, draft := range []bool{false, true} {
				if draft {
					app.talk.drafts[partTopic(found.ID)] = "Keep it\n" + strings.Repeat("since it matters ", 30)
				}
				app.talk.open(partTopic(found.ID))
				tick(t, app, size[0], size[1])
				window := stdimage.Rect(0, 0, size[0], size[1])
				assert.True(t, app.talk.footer.GetWidget().Rect.In(window), "the footer is at %v", app.talk.footer.GetWidget().Rect)
				assert.Greater(t, app.talk.scroll.GetWidget().Rect.Dy(), 60, "there is room to read")
				for _, under := range []*widget.Container{app.talk.header, app.talk.bubbles, app.talk.footer} {
					walk(under, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
						rect := child.GetWidget().Rect
						assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
						if text, ok := child.(*widget.Text); ok {
							width, height := text.PreferredSize()
							assert.LessOrEqual(t, width, rect.Dx()+1, "%.60q", text.Label)
							assert.LessOrEqual(t, height, rect.Dy()+1, "%.60q", text.Label)
						}
					})
				}
				app.talk.close()
			}
		})
	}
}

func TestSectionsUnderSections(t *testing.T) {
	answer := &question.Answer{Turns: []question.Turn{{Sections: []question.Section{{Title: "a", Under: []question.Section{{Title: "b"}}}}}}}
	assert.Equal(t, "b", answer.Section(0, 0, 0).Title)
	for _, path := range [][]int{nil, {0}, {1, 0}, {0, 1}, {0, 0, 1}, {0, -1}} {
		assert.Nil(t, answer.Section(path...), "%v", path)
	}
}

func TestTheConversationSaysHowItEnds(t *testing.T) {
	app := begun(t)
	click(t, app, "part-1", "Discuss…")
	assert.NotNil(t, buttons(app.talk.footer)["Close, change nothing"])
	says(t, app, "Two are enough", `{"answer":"Fixed, then?"}`)
	assert.True(t, shows(app.talk.footer, "you choose what happens to the card"))
	concludes(t, app, `{"title":"Fixed ones"}`)
	assert.True(t, shows(app.talk.footer, "What should happen to the card?"))
	press(t, app, app.talk.footer, "Decide later")
	assert.False(t, app.talk.isOpen())
	assert.True(t, shows(app.specify.cards, "Conclusion waiting"))
	assert.Equal(t, 1, len(app.talk.drafts))
}

// presses presses something with the left button, in its middle or on a widget
// in it.
func presses(target *widget.Container, on widget.PreferredSizeLocateableWidget) {
	rect := on.GetWidget().Rect
	within := rect.Min.Add(stdimage.Pt(rect.Dx()/2, rect.Dy()/2)).Sub(target.GetWidget().Rect.Min)
	target.GetWidget().MouseButtonPressedEvent.Fire(&widget.WidgetMouseButtonPressedEventArgs{
		Widget: target.GetWidget(), Button: ebiten.MouseButtonLeft, OffsetX: within.X, OffsetY: within.Y,
	})
	event.ExecuteDeferred()
}

func TestADoublePressOpensTheConversation(t *testing.T) {
	app := begun(t)
	at := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	app.now = func() time.Time { return at }
	card := func(id string) *widget.Container {
		tick(t, app, 1280, 820)
		return app.specify.shown[id].container
	}
	twice := func(first string, second string, after time.Duration) {
		presses(card(first), card(first).Children()[0])
		at = at.Add(after)
		presses(card(second), card(second).Children()[0])
	}
	twice("part-1", "part-1", time.Second)
	assert.False(t, app.talk.isOpen(), "too slow")
	at = at.Add(time.Second)
	twice("part-1", "part-2", 100*time.Millisecond)
	assert.False(t, app.talk.isOpen(), "two cards")
	at = at.Add(time.Second)
	accept := buttons(card("part-1"))["Discuss…"]
	presses(card("part-1"), accept)
	presses(card("part-1"), accept)
	assert.False(t, app.talk.isOpen(), "a button keeps its presses")
	twice("part-1", "part-1", 100*time.Millisecond)
	assert.True(t, app.talk.isOpen())
	assert.Equal(t, partTopic("part-1"), app.talk.key)
}

func TestADoublePressInASession(t *testing.T) {
	app, _ := atHome(t, unclear)
	writes(t, app, "Make it digital")
	require.Equal(t, deciding, current(app))
	tick(t, app, 1280, 820)
	shown := app.session.deciding(app.answer(app.session.current))
	var holders []*widget.Container
	walk(app.session.content, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		if holder, ok := each.(*widget.Container); ok && shows(holder, shown.Title) {
			holders = append(holders, holder)
		}
	})
	for _, each := range holders {
		presses(each, each)
		presses(each, each)
	}
	assert.True(t, app.talk.isOpen())
	assert.Equal(t, partTopic(shown.ID), app.talk.key)
}
