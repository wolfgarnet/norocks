package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/question"
)

func TestACardBecomesAPieceOfWork(t *testing.T) {
	app, made, _ := atGuide(t)
	window, card := app.guides, made.Cards[1]
	made.Undecided = []guide.Passage{{From: 6, To: 6, Text: "- Which market?"}}
	card.Tell(guide.Plain, &guide.Telling{Text: "It is sold."})
	card.Check = &guide.Check{Claims: []guide.Claim{{Says: "There is a stall", Found: guide.There, Note: "Here."}, {Says: "It is paid", Found: guide.Missing}}}
	made.Cards[0].Tell(guide.Plain, &guide.Telling{Text: "It drives."})
	window.goTo(1)
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(window.body)["Continue with this"], "it is done, and there")
	window.goTo(2)
	folder := next(t, app, unclear)
	press(t, app, window.body, "Continue with this")
	assert.False(t, window.isOpen())
	assert.Equal(t, onSession, app.page)
	answer := app.answer(app.session.current)
	assert.Equal(t, &question.Step{Spec: "docs/spec.md", Title: "Selling it", Line: "- [ ] Sell"}, answer.Step)
	until(t, app, "the reply", answered(app))
	for _, words := range []string{"and not the rest of the spec", "At the market.", "- Found: There is a stall. Here.", "- Not found: It is paid", "- Which market?"} {
		assert.Contains(t, answer.Turns[0].Asked, words)
	}
	assert.NotContains(t, answer.Turns[0].Asked, "The tractor drives.", "only this step")
	assert.Contains(t, contents(t, folder, "prompt"), "At the market.")
	assert.NotContains(t, contents(t, folder, "arguments"), "At the market.")
	assert.Empty(t, app.project.Builds, "nothing is built yet")

	wide(t, app)
	assert.True(t, shows(app.session.beside.content, "A step of a spec"))
	made.At = 0
	window.showStep(answer.Step)
	assert.Equal(t, 2, made.At)
	tick(t, app, 1280, 820)
	assert.True(t, shows(window.body, "There is work on it"))
	assert.Nil(t, buttons(window.body)["Continue with this"], "not twice")
	press(t, app, window.body, "Go to the work")
	assert.Equal(t, answer.ID, app.session.current)
	answer.Discarded = true
	assert.Nil(t, app.workOn(made, card))
}

func TestACardThatIsDoneIsTalkedAbout(t *testing.T) {
	app, made, _ := atGuide(t)
	window, card := app.guides, made.Cards[0]
	for _, each := range made.Cards {
		each.Tell(guide.Plain, &guide.Telling{Text: "It is told."})
	}
	window.goTo(2)
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(window.body)[talkAboutIt], "all was found, though the spec has it open")
	assert.Nil(t, buttons(window.body)["Continue with this"])
	window.goTo(1)
	tick(t, app, 1280, 820)
	next(t, app, `{"text":"It drives. What do you want to talk about?"}`)
	press(t, app, window.body, talkAboutIt)
	assert.False(t, window.isOpen())
	answer := app.answer(app.session.current)
	until(t, app, "the reply", answered(app))
	assert.Nil(t, answer.Step)
	assert.Nil(t, app.workOn(made, card), "it isn't work on it")
	assert.Contains(t, answer.Turns[0].Asked, "I want to talk about this part")
	assert.Contains(t, answer.Turns[0].Asked, "The tractor drives.")
	assert.NotContains(t, answer.Turns[0].Asked, "Do this step")
}

func TestWhetherACardIsDone(t *testing.T) {
	found := func(all ...guide.Found) *guide.Check {
		check := &guide.Check{}
		for _, each := range all {
			check.Claims = append(check.Claims, guide.Claim{Found: each})
		}
		return check
	}
	assert.True(t, cardDone(&guide.Card{Status: guide.Done}))
	assert.False(t, cardDone(&guide.Card{}))
	assert.True(t, cardDone(&guide.Card{Check: found(guide.There)}), "the spec doesn't say, and the code does")
	assert.False(t, cardDone(&guide.Card{Check: found(guide.There, guide.Unsure)}))
	assert.True(t, cardDone(&guide.Card{Status: guide.Done, Check: found(guide.There, guide.Unsure)}))
	assert.False(t, cardDone(&guide.Card{Status: guide.Done, Check: found(guide.There, guide.Partly)}))
}

// stepDone is accepted work on a step of a spec, in a copy of its own.
func stepDone(t *testing.T, spec string) (*app, *build.Build, string) {
	t.Helper()
	app, source, _ := buildable(t, works)
	require.NoError(t, os.WriteFile(filepath.Join(source, "plan.md"), []byte(spec), 0o600))
	gitSays(t, source, "add", ".")
	gitSays(t, source, "commit", "-q", "-m", "The plan")
	app.showBuild("one")
	app.startBuild("one", true)
	until(t, app, "the build", ended(app))
	made := app.build("one")
	asked := question.Ask(nil, &question.Template{Title: "Clock"}, "Go on", app.now())
	asked.Jobs, asked.Step = []string{"one"}, &question.Step{Spec: "plan.md", Title: "Clock", Line: "- [ ] **Clock.** So"}
	app.project.Answers = append(app.project.Answers, asked)
	_, open := app.tickable(made)
	assert.False(t, open, "it isn't accepted")
	app.approve(made, nil)
	app.window.Answer(true)
	require.True(t, app.approved(made))
	return app, made, source
}

func TestAStepIsTickedOffWithTheWork(t *testing.T) {
	const spec = "# Plan\r\n- [x] Begin\r\n- [ ] **Clock.** So it is\r\n- [ ] More\r\n"
	app, made, source := stepDone(t, spec)
	app.showKeep("one")
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.keeping.cards, "plan.md, line 3: Clock. So it is"))
	press(t, app, app.keeping.cards, "Tick it off…")
	require.NotNil(t, app.window.Asking())
	assert.Contains(t, app.window.Asking().Text, "- [ ] **Clock.** So it is")
	app.window.Answer(false)
	assert.Equal(t, spec, contents(t, made.Folder, "plan.md"), "not before the user says so")
	press(t, app, app.keeping.cards, "Tick it off…")
	app.window.Answer(true)
	assert.Equal(t, "# Plan\r\n- [x] Begin\r\n- [x] **Clock.** So it is\r\n- [ ] More\r\n", contents(t, made.Folder, "plan.md"), "only its box, and the line ends as they were")
	assert.Equal(t, spec, contents(t, source, "plan.md"), "it goes along with the work")
	app.examine("one")
	assert.True(t, app.approved(made), "what the app wrote doesn't undo the user's word")
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(app.keeping.cards)["Tick it off…"])
	assert.False(t, shows(app.keeping.cards, "The spec has it open still"))
	_, open := app.tickable(made)
	assert.False(t, open)

	app.keeping.commit()
	until(t, app, "the commit", func() bool { return !made.Committed.IsZero() })
	assert.Contains(t, gitSays(t, made.Folder, "show", "HEAD:plan.md"), "- [x] **Clock.**")
}

func TestAStepThatIsKeptIsTickedInTheFolder(t *testing.T) {
	app, made, source := stepDone(t, "- [ ] **Clock.** So it is\n")
	made.Committed = app.now()
	_, open := app.tickable(made)
	assert.False(t, open, "a change now would hold up the merge")
	made.Merged = app.now()
	at, open := app.tickable(made)
	require.True(t, open)
	assert.Equal(t, source, at.folder)
	app.tickOff(made)
	app.window.Answer(true)
	assert.Equal(t, "- [x] **Clock.** So it is\n", contents(t, source, "plan.md"))
}
