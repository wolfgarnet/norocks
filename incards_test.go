package main

import (
	stdimage "image"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/part"
)

// clicksOn clicks a card of the conversation on its line.
func clicksOn(t *testing.T, app *app, id string) {
	t.Helper()
	tick(t, app, 1280, 820)
	box := app.session.cards[id]
	require.NotNil(t, box, "no card %s", id)
	box.GetWidget().MouseButtonClickedEvent.Fire(&widget.WidgetMouseButtonClickedEventArgs{
		Widget: box.GetWidget(), Button: ebiten.MouseButtonLeft, OffsetX: 5, OffsetY: 5,
	})
	event.ExecuteDeferred()
	tick(t, app, 1280, 820)
}

// decidedPlan is a session whose questions are settled and that is planned.
func decidedPlan(t *testing.T) (*app, string, string) {
	t.Helper()
	app, _ := atHome(t, unclear)
	writes(t, app, "Make it digital")
	job := app.answer(app.session.current).Job()
	colour := app.board.Undecided(job)[0].ID
	writes(t, app, "Orange")
	press(t, app, app.session.content, "Yes, do that")
	next(t, app, settled)
	press(t, app, app.session.foot, "Go on")
	until(t, app, "the plan", answered(app))
	tick(t, app, 1280, 820)
	require.Equal(t, planned, current(app))
	return app, job, colour
}

func TestWhatIsSettledStaysAsACard(t *testing.T) {
	app, _ := atHome(t, unclear)
	writes(t, app, "Make it digital")
	job := app.answer(app.session.current).Job()
	colour := app.board.Undecided(job)[0].ID
	assert.Nil(t, app.session.cards[colour], "asked about large, and only so")
	writes(t, app, "Orange")
	require.Equal(t, deciding, current(app))
	assert.NotNil(t, app.session.cards[colour])
	assert.True(t, shows(app.session.cards[colour], "Which colour? → Orange"))
	clicksOn(t, app, colour)
	assert.True(t, shows(app.session.cards[colour], "The choices: Red, Green"))
	press(t, app, app.session.cards[colour], "Change")
	assert.Equal(t, part.Open, app.board.Find(colour).State)
	assert.Equal(t, colour, app.session.deciding(app.answer(app.session.current)).ID)
}

func TestTheConversationHasTheCardsThemselves(t *testing.T) {
	app, _, colour := decidedPlan(t)
	box := app.session.cards[colour]
	require.NotNil(t, box, "where it came up")
	assert.True(t, shows(box, "→ Orange"))
	assert.False(t, shows(box, "The choices"))
	clicksOn(t, app, colour)
	press(t, app, app.session.cards[colour], "Change")
	assert.Equal(t, deciding, current(app))
	app.steps.Undo()
	tick(t, app, 1280, 820)
	assert.Equal(t, planned, current(app))

	box = app.session.cards[colour]
	presses(box, box)
	presses(box, box)
	assert.Equal(t, partTopic(colour), app.talk.key)
}

func TestTheStepsAreOneCard(t *testing.T) {
	app, _, _ := toPlan(t, works)
	answer := app.answer(app.session.current)
	does(t, app, "Agree and start", fine)
	until(t, app, "the check", rested(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "2 steps"))
	assert.False(t, shows(app.session.content, "The digits follow the time"))
	app.session.opened["steps/"+answer.Turns[0].Cards[0]] = true
	app.refresh()
	assert.True(t, shows(app.session.content, "The digits follow the time"))
}

func TestACardThatIsGoneIsSaidSo(t *testing.T) {
	app, job, colour := decidedPlan(t)
	app.board.Remove(func(each *part.Part) bool { return each.ID == colour })
	app.refresh()
	assert.True(t, shows(app.session.content, "planned again since"), "a card that is gone")
	assert.Len(t, app.decidedHere(app.answer(app.session.current)), 1)
	assert.NotEmpty(t, app.board.In(job).Parts)
}

func TestCardsOfWorkBegunCantBeChanged(t *testing.T) {
	app, _, _ := toPlan(t, works)
	step := app.board.Steps(app.answer(app.session.current).Job())[0]
	step.State = part.Accepted
	assert.NotNil(t, app.session.changes(step))
	does(t, app, "Agree and start", surprise)
	until(t, app, "the check", rested(app))
	assert.Nil(t, app.session.changes(step), "it would change nothing")
}

func TestWhatWasFoundInTheWorkBecomesACard(t *testing.T) {
	app, _, _ := toPlan(t, works)
	does(t, app, "Agree and start", surprise)
	until(t, app, "the check", rested(app))
	tick(t, app, 1280, 820)
	require.Equal(t, reviewing, current(app))
	found := app.session.deciding(app.answer(app.session.current))
	assert.Nil(t, app.session.cards[found.ID])
	press(t, app, app.session.content, "Keep it so")
	assert.NotNil(t, app.session.cards[found.ID])
	assert.Contains(t, app.decidedHere(app.answer(app.session.current)), found)
}

func TestDecidedHereGoesToTheCard(t *testing.T) {
	app, _, colour := decidedPlan(t)
	wide(t, app)
	list := app.session.beside.content
	require.True(t, shows(list, "Decided here"))
	assert.NotNil(t, buttons(list)["All cards"])
	app.session.seek(colour)
	for range 3 {
		tick(t, app, 1280, 820)
	}
	box, view := app.session.cards[colour].GetWidget().Rect, app.session.scroll.GetWidget().Rect
	assert.True(t, box.Min.In(view), "%v in %v", box, view)
	assert.True(t, app.session.opened[colour])
	press(t, app, list, "All cards")
	assert.Equal(t, onSpecify, app.page)
	app.back()
	assert.Equal(t, onSession, app.page)
}

func TestKeepingAPartOfAnAnswer(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why is it slow?")
	keep := buttons(app.session.content)["Keep as a card ▼"]
	require.NotNil(t, keep)
	assert.NotEqual(t, widget.Visibility_Show, keep.GetWidget().GetVisibility(), "only under the mouse")
	answer := app.answer(app.session.current)
	section := answer.Section(0, 0)
	app.toSpec(section, part.Requirement)
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(app.session.content)["Keep as a card ▼"])
	box := app.session.cards[section.Part]
	require.NotNil(t, box)
	assert.True(t, shows(box, "in the spec"))
	clicksOn(t, app, section.Part)
	press(t, app, app.session.cards[section.Part], "Settle it")
	assert.Equal(t, onSpecify, app.page)
}

func TestCardsFitInTheConversation(t *testing.T) {
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "narrow": {X: 640, Y: 560}} {
		t.Run(name, func(t *testing.T) {
			app, _, colour := decidedPlan(t)
			app.board.Find(colour).Outcome = "Orange as the sun when it goes down behind the hills on a warm evening in the late part of August"
			app.session.opened[colour] = true
			app.refresh()
			for range 4 {
				tick(t, app, size.X, size.Y)
			}
			walk(app.session.content, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
				rect := child.GetWidget().Rect
				assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
			})
		})
	}
}

func TestGoingToACardMarksIt(t *testing.T) {
	app, _, colour := decidedPlan(t)
	wide(t, app)
	page := app.session
	page.seek(colour)
	wide(t, app)
	assert.Equal(t, colour, page.sought)
	assert.True(t, shows(page.cards[colour], "The choices"))
	page.released()
	wide(t, app)
	assert.Empty(t, page.sought, "something else was clicked")
	assert.True(t, page.opened[colour], "it stays open")
	page.seek(colour)
	wide(t, app)
	page.released() // the click on the line itself
	page.seek(colour)
	wide(t, app)
	assert.False(t, page.opened[colour], "clicked again, it closes")
	assert.Empty(t, page.sought)
}

func TestOldCardsHaveAPlace(t *testing.T) {
	app, _, colour := decidedPlan(t)
	answer := app.answer(app.session.current)
	for index := range answer.Turns {
		answer.Turns[index].Cards = nil // as kept before
	}
	app.refresh()
	wide(t, app)
	box := app.session.cards[colour]
	require.NotNil(t, box)
	app.session.seek(colour)
	wide(t, app)
	assert.True(t, shows(app.session.cards[colour], "The choices"))
}

func TestACardOnlyInThePlanIsGoneToThere(t *testing.T) {
	app, _, colour := decidedPlan(t)
	answer := app.answer(app.session.current)
	answer.Turns = answer.Turns[1:]
	answer.Turns[0].Cards = nil
	app.refresh()
	wide(t, app)
	app.session.seek(colour)
	wide(t, app)
	box, view := app.session.cards[colour].GetWidget().Rect, app.session.scroll.GetWidget().Rect
	assert.True(t, box.Min.In(view), "%v in %v", box, view)
}

func TestGoingToWhatWaitsAsksAboutIt(t *testing.T) {
	app, _ := atHome(t, unclear)
	writes(t, app, "Make it digital")
	answer := app.answer(app.session.current)
	second := app.board.Undecided(answer.Job())[1]
	app.session.seek(second.ID)
	wide(t, app)
	assert.Equal(t, second, app.session.deciding(answer))
	app.session.released()
	wide(t, app)
	assert.Equal(t, second, app.session.deciding(answer), "clicking in the box to answer keeps it")
	press(t, app, app.session.content, "Yes, do that")
	assert.NotEqual(t, second, app.session.deciding(answer))
}

// TestAnOpenQuestionIsAlwaysReached tries the list from each screen a session
// can show while a question waits.
func TestAnOpenQuestionIsAlwaysReached(t *testing.T) {
	for _, name := range []string{"deciding", "agreeing", "asked something else", "opened again", "from before cards were kept"} {
		t.Run(name, func(t *testing.T) {
			app, _ := atHome(t, unclear)
			writes(t, app, "Make it digital")
			answer := app.answer(app.session.current)
			second := app.board.Undecided(answer.Job())[1]
			switch name {
			case "agreeing":
				app.board.Find(answer.Job()).Meaning = "Digits in place of hands"
				app.refresh()
				require.Equal(t, agreeing, current(app))
			case "asked something else", "opened again", "from before cards were kept":
				next(t, app, explained)
				app.followUp(answer, "Why?")
				until(t, app, "the answer", answered(app))
				app.session.onWork = false
				if name == "from before cards were kept" {
					answer.Turns[0].Cards = nil
				}
				if name == "opened again" {
					app.show(onHome)
					app.session.current = ""
					app.openSession(answer.ID)
				}
				app.refresh()
				require.Equal(t, answeredIt, current(app))
				wide(t, app)
				require.NotNil(t, app.session.cards[second.ID], "it is in the conversation")
				clicksOn(t, app, second.ID)
				assert.NotNil(t, buttons(app.session.cards[second.ID])["Answer it"])
			}
			app.session.seek(second.ID)
			wide(t, app)
			require.Equal(t, deciding, current(app))
			assert.Equal(t, second, app.session.deciding(answer))
			assert.True(t, shows(app.session.content, "Claude suggests"))
			press(t, app, app.session.content, "Yes, do that")
			assert.Equal(t, part.Accepted, second.State)
			if name == "agreeing" {
				assert.Equal(t, agreeing, current(app), "that is still to be agreed on")
			}
		})
	}
}
