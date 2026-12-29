package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	stdimage "image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent/agenttest"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/project"
	"github.com/wolfgarnet/productmanager/question"
)

const cause = `{"sections":[{"title":"What happened","body":"It **stopped**."},{"title":"The cause","body":"No number."}],"follow_ups":["Who sees it?"]}`

// asker is an app with a fake that answers with a reply.
func asker(t *testing.T, reply string) (*app, string) {
	t.Helper()
	fake, folder := agenttest.Replies(t, reply)
	return opened(t, options{settings: runs(fake), store: project.Store{Folder: t.TempDir()}, questionsPath: filepath.Join(t.TempDir(), "questions.json")}), folder
}

// quickly is a starred question by its name.
func quickly(t *testing.T, app *app, name string) *question.Template {
	t.Helper()
	for _, each := range app.questions.Starred() {
		if each.Name() == name {
			return each
		}
	}
	t.Fatalf("no starred question %q", name)
	return nil
}

// fillIn writes in the box of a starred question and sends it.
func fillIn(t *testing.T, app *app, label string, text string) {
	t.Helper()
	app.askQuestion(quickly(t, app, label))
	require.True(t, app.box.isOpen())
	app.box.editor.SetText(text)
	press(t, app, app.box.panel, "Ask")
}

func press(t *testing.T, app *app, under widget.PreferredSizeLocateableWidget, label string) {
	t.Helper()
	tick(t, app, 1280, 820) // buttons have their labels once laid out
	button := buttons(under)[label]
	require.NotNil(t, button, "no button %q", label)
	button.Click()
	event.ExecuteDeferred()
	tick(t, app, 1280, 820)
}

func answered(app *app) func() bool { return func() bool { return len(app.answering) == 0 } }

func TestExplainingAnError(t *testing.T) {
	app, folder := asker(t, cause)
	code := t.TempDir()
	app.useFolder(code)
	tick(t, app, 1280, 820)

	app.askQuestion(quickly(t, app, "Explain error"))
	press(t, app, app.box.panel, "Ask")
	assert.True(t, app.box.isOpen(), "nothing written, nothing asked")
	assert.Empty(t, app.project.Answers)
	app.box.editor.SetText("panic: no number")
	press(t, app, app.box.panel, "Ask")
	assert.False(t, app.box.isOpen())
	assert.Equal(t, onSession, app.page)
	until(t, app, "the answer", answered(app))
	tick(t, app, 1280, 820)

	arguments, err := os.ReadFile(filepath.Join(folder, "arguments"))
	require.NoError(t, err)
	assert.Contains(t, string(arguments), "--restricted\n")
	assert.NotContains(t, string(arguments), "no number", "others can read the arguments")
	require.Len(t, app.project.Answers, 1)
	assert.Len(t, app.project.Answers[0].Last().Sections, 2)

	app.show(onQuestions)
	press(t, app, app.asked.footer, "How severe is it?")
	until(t, app, "the follow-up", answered(app))
	tick(t, app, 1280, 820)
	assert.Len(t, app.project.Answers[0].Turns, 2)
	assert.Nil(t, buttons(app.asked.footer)["How severe is it?"], "asked already")
	assert.NotNil(t, buttons(app.asked.footer)["Who sees it?"], "the agent's own")
	assert.Empty(t, app.board.Parts, "the spec is another matter")

	require.NoError(t, app.close())
	again := opened(t, options{store: app.store})
	assert.Equal(t, code, again.project.Folder)
	assert.Len(t, again.project.Answers, 1)
}

func TestASectionSentToTheSpecBeforeTheFirstRound(t *testing.T) {
	app, _ := asker(t, cause)
	app.describe.editor.SetText("Shows the time")
	fillIn(t, app, "Explain error", "panic")
	until(t, app, "the answer", answered(app))
	section := &app.project.Answers[0].Last().Sections[1]
	app.toSpec(section, part.Risk)
	require.Len(t, app.board.Parts, 1)
	assert.Equal(t, part.Open, app.board.Parts[0].State, "to be settled as any part")
	app.steps.Undo()
	assert.Empty(t, app.board.Parts)
	app.steps.Redo()

	folder := next(t, app, clocks)
	app.show(onSpecify)
	app.send()
	until(t, app, "the first round", app.settling)
	sent, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	assert.Contains(t, string(sent), "first description")
	assert.Contains(t, string(sent), "The cause")
	assert.Len(t, app.board.Parts, 4)
	assert.True(t, app.project.Begun)
}

func TestAQuestionWithNoReplyIsKept(t *testing.T) {
	app, _ := asker(t, cause)
	good := app.settings
	broken, _ := agenttest.Script(t, "echo offline >&2; exit 1")
	app.settings = runs(broken)
	fillIn(t, app, "Explain error", "panic")
	until(t, app, "the failure", answered(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, app.unanswered["answer-1"], "offline")

	slow, _ := agenttest.Script(t, "sleep 30")
	app.settings = runs(slow)
	press(t, app, app.asked.cards, "Ask it again")
	require.Len(t, app.answering, 1)
	assert.False(t, app.leave(), "the project is being worked on")
	press(t, app, app.asked.cards, "Stop")
	assert.Empty(t, app.answering)

	app.settings = good
	press(t, app, app.asked.cards, "Ask it again")
	until(t, app, "the answer", answered(app))
	assert.False(t, app.project.Answers[0].Waiting())

	app.useFolder(filepath.Join(t.TempDir(), "gone"))
	app.followUp(app.project.Answers[0], "And now?")
	tick(t, app, 1280, 820)
	assert.Contains(t, app.unanswered["answer-1"], "can't be read")
	press(t, app, app.asked.cards, "Never mind")
	assert.Len(t, app.project.Answers[0].Turns, 1)
}

func TestTheHomeFolderIsNotForReading(t *testing.T) {
	app, _ := asker(t, cause)
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	for _, folder := range []string{home, filepath.Dir(home), "/"} {
		app.useFolder(folder)
		assert.Empty(t, app.project.Folder, folder)
	}
}

func TestEditingTheQuestions(t *testing.T) {
	app, folder := asker(t, `{"answer":"The owner"}`)
	starred := len(app.questions.Starred())
	app.show(onTemplates)
	tick(t, app, 1280, 820)
	app.editing.title.SetText("Explain a crash")
	app.editing.followUps.SetText("How bad?\n\n Who? ")
	press(t, app, app.editing.fields, "√ Starred")
	assert.Len(t, app.questions.Starred(), starred-1)
	press(t, app, app.editing.fields, "Starred")
	assert.Len(t, app.questions.Starred(), starred)

	app.editing.again(func() { app.editing.picked = app.questions.Add(question.OnPart).ID })()
	app.editing.title.SetText("Who pays?")
	app.editing.instructions.SetText("Name one person")
	for _, kind := range []string{"√ Questions", "√ Risks", "√ Notes", "√ Requirements"} {
		press(t, app, app.editing.fields, kind)
	}
	app.show(onSpecify)
	require.NoError(t, app.saveQuestions())
	kept, err := question.Load(app.questionsPath)
	require.NoError(t, err)
	assert.Equal(t, []string{"How bad?", "Who?"}, kept.Templates[0].FollowUps)

	app.board.Add(part.Part{ID: "one", Kind: part.Decision, Title: "Pay"}, part.Part{ID: "two", Kind: part.Risk, Title: "Late"})
	mine := kept.Templates[len(kept.Templates)-1]
	assert.Contains(t, app.questions.For(part.Decision), app.questions.Find(mine.ID))
	assert.NotContains(t, app.questions.For(part.Risk), app.questions.Find(mine.ID))
	app.specify.askFrom("one", mine)
	app.box.submit()
	until(t, app, "the reply", idle(app))
	assert.Equal(t, []part.Exchange{{Asked: "Who pays?", Reply: "The owner"}}, app.board.Find("one").Thread)
	sent, err := os.ReadFile(filepath.Join(folder, "prompt"))
	require.NoError(t, err)
	assert.Contains(t, string(sent), "Name one person")
}

func TestAQuestionsFileThatCantBeReadIsLeftAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "questions.json")
	require.NoError(t, os.WriteFile(path, []byte("{mine"), 0o600))
	app := opened(t, options{questionsPath: path})
	app.show(onTemplates)
	app.editing.title.SetText("Changed")
	require.NoError(t, app.saveQuestions())
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "{mine", string(data))
}

// TestAnswersHoldWhatIsOnThem checks nothing runs out of its place, a long
// path in an error least of all.
func TestAnswersHoldWhatIsOnThem(t *testing.T) {
	for name, size := range map[string][2]int{"usual": {1280, 820}, "narrow": {820, 600}} {
		t.Run(name, func(t *testing.T) {
			app := newTestApp(t)
			fillIn(t, app, "Explain error", "panic at /"+strings.Repeat("folder/", 60)+"main.go\n"+strings.Repeat("goroutine 1 [running]\n", 30))
			answer := app.project.Answers[0]
			answer.Last().Sections = append(answer.Last().Sections, question.Section{Title: "Where", Body: "In `" + strings.Repeat("deep/", 60) + "x.go` and **" + strings.Repeat("long", 60) + "**\n\n```\n" + strings.Repeat("code", 80) + "\n```"})
			app.followUp(answer, "How severe is it?")
			for _, shown := range []page{onQuestions, onTemplates} {
				app.show(shown)
				tick(t, app, size[0], size[1])
				for _, under := range []*widget.Container{app.asked.cards, app.asked.list, app.asked.header, app.editing.fields, app.editing.list} {
					if (under == app.editing.fields || under == app.editing.list) != (shown == onTemplates) {
						continue
					}
					walk(under, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
						rect := child.GetWidget().Rect
						assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
						if text, ok := child.(*widget.Text); ok {
							width, height := text.PreferredSize()
							assert.LessOrEqual(t, width, rect.Dx()+1, "%.60q is wider than its place", text.Label)
							assert.LessOrEqual(t, height, rect.Dy()+1, "%.60q is taller than its place", text.Label)
						}
					})
				}
			}
		})
	}
}

func TestCuttingWords(t *testing.T) {
	measure := func(word string) float64 { return float64(len([]rune(word))) }
	assert.Equal(t, "ab abcd\nefgh\nij k", cutWords("ab abcdefghij k", 6, false, measure))
	assert.Equal(t, "[color=#fff]abcd\nef[/color] x", cutWords("[color=#fff]abcdef[/color] x", 6, true, measure))
}

func TestWhatIsWrittenIsKeptWhenTheAgentIsBusy(t *testing.T) {
	app, _ := asker(t, cause)
	app.board.Add(part.Part{ID: "one", Kind: part.Risk, Title: "Late"})
	slow, _ := agenttest.Script(t, "sleep 30")
	app.settings = runs(slow)
	for range asideLimit + 1 {
		fillIn(t, app, "Explain error", "panic")
	}
	assert.Len(t, app.answering, asideLimit)
	assert.Contains(t, app.unanswered["answer-5"], "too much")
	app.specify.write("one", part.Ask)
	app.specify.writing.editor.SetText("Why late?")
	app.specify.submit()
	require.NotNil(t, app.specify.writing)
	assert.Equal(t, "Why late?", app.specify.writing.editor.GetText())
	require.NoError(t, app.close())
	assert.Empty(t, app.answering)
}
