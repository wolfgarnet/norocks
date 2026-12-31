package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/question"
)

const (
	justTalks = `{"title":"x","reply":"So it is the **walking back** that bothers you. When did it last happen?","idea":"A list a household shares.","ways":[]}`
	argues    = `{"title":"x","reply":"A note on the fridge does this.","idea":"A list a household shares.","ways":[{"kind":"objection","title":"A note on the fridge does the same","body":"With one shopper."}]}`
	compares  = `{"title":"x","reply":"It asks more of everyone.","idea":"A list a household shares.","ways":[{"kind":"implication","title":"Everybody needs it","body":"","figure":{"shape":"flow","rows":[{"name":"One has no phone"},{"name":"The list is wrong"}]}}]}`
)

func TestClaudeTalksAndMayOnlyTalk(t *testing.T) {
	app, answer, _ := ideaOn(t)
	folder := next(t, app, justTalks)
	writes(t, app, "I hate walking back")
	require.Equal(t, exploringIt, app.stage(answer), "words alone are a reply")
	assert.True(t, shows(app.session.content, "When did it last happen?"))
	assert.NotNil(t, buttons(app.session.foot)["More ways on"])
	app.putDown(answer, "No walking back", "")
	assert.Len(t, answer.SoFar().Agreed, 1)

	folder = next(t, app, argues)
	writes(t, app, "On Friday")
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, `"you_said": "So it is the **walking back** that bothers you. When did it last happen?"`)
	assert.NotContains(t, sent, "How to take part now")
	assert.True(t, shows(app.session.content, "When did it last happen?"), "what was said is above")
}

func TestClaudeArguesAgainstAnIdea(t *testing.T) {
	app, answer, _ := ideaOn(t)
	folder := next(t, app, argues)
	app.challenge(answer, []int{0, 0}, question.Against)
	until(t, app, "the case", answered(app))
	tick(t, app, 1280, 820)
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, "Argue against this: It sorts itself by aisle")
	assert.Contains(t, sent, "How to take part now: They want the devil's advocate.")
	assert.True(t, shows(app.session.content, "Claude, arguing against it"))
	press(t, app, app.session.content, "Fair point")
	require.Len(t, answer.SoFar().Agreed, 1)
	assert.Equal(t, "To reckon with: A note on the fridge does the same", answer.SoFar().Agreed[0].Section.Says())

	folder = next(t, app, compares)
	send := app.thinkItems(answer, func(text string, mode question.Mode) { app.exploreAs(answer, text, mode) })
	assert.Equal(t, []string{"Argue against it", "What would it mean?", whatIsMissing, surpriseMe, "Only listen, and ask me"}, named(send))
	send[1].Run()
	until(t, app, "what it means", answered(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "prompt"), "They want to know what it would mean")
	assert.True(t, shows(app.session.content, "Claude, on what it would mean"))
	assert.True(t, shows(app.session.content, "The list is wrong"), "it comes with its chart")
}

func TestClaudeOnlyListens(t *testing.T) {
	app, answer, _ := ideaOn(t)
	app.listen(answer, true)
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.head, "Claude only listens"))
	folder := next(t, app, justTalks)
	writes(t, app, "I hate walking back")
	assert.Contains(t, contents(t, folder, "prompt"), "you to listen")
	assert.True(t, shows(app.session.content, "Claude, listening"))

	folder = next(t, app, moreWays)
	press(t, app, app.session.foot, "More ways on")
	until(t, app, "the ways on", answered(app))
	tick(t, app, 1280, 820)
	assert.NotContains(t, contents(t, folder, "prompt"), "How to take part now", "ways on are asked for")
	app.listen(answer, false)
	assert.False(t, answer.Listens)
}

func TestIdeasHaveAPlaceApart(t *testing.T) {
	app, answer, _ := ideaOn(t)
	assert.True(t, shows(app.session.head, "Thinking together"))
	press(t, app, app.session.head, "← Back")
	assert.True(t, app.home.thinks(), "back to where it was opened")
	assert.True(t, shows(app.home.content, "Your ideas"))
	require.Len(t, app.home.listed, 1)
	press(t, app, app.home.head, "← Back to the work")
	assert.Empty(t, app.home.listed)
	app.unseen[answer.ID] = true
	app.refresh()
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.home.head, "Claude has something for you on an idea"))

	next(t, app, explained)
	writes(t, app, "Why is it slow?")
	press(t, app, app.session.head, "← Back")
	assert.False(t, app.home.thinks())
	assert.Len(t, app.home.listed, 1)
	for _, width := range []int{560, 760, 1500} {
		for _, ideas := range []bool{false, true} {
			app.home.face(ideas)
			app.refresh()
			for range 4 {
				tick(t, app, width, 900)
			}
			inside := app.home.head.GetWidget().Rect
			for label, each := range buttons(app.home.head) {
				assert.True(t, each.GetWidget().Rect.In(inside), "%d: %s", width, label)
			}
		}
	}
}
