package main

import (
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/part"
)

// changedInWork is finished work in which something decided in the review
// before has become something else.
func changedInWork(t *testing.T) (*app, *part.Part) {
	t.Helper()
	app, _, _ := toPlan(t, works)
	does(t, app, "Agree and start", surprise)
	until(t, app, "the check", rested(app))
	tick(t, app, 1280, 820)
	require.Equal(t, reviewing, current(app))
	shown := app.session.deciding(app.answer(app.session.current))
	require.NoError(t, app.board.Instead(shown.ID, "Leave them out"))
	for _, each := range app.board.In(shown.Scope).Parts {
		if each.Acceptable() {
			require.NoError(t, app.board.Accept(each.ID))
		}
	}
	app.board.Told(shown.Scope)
	shown.Proposal = &part.Proposal{Version: &part.Version{Title: "It shows seconds for 10 seconds", Body: "Then they go."}}
	app.refresh()
	tick(t, app, 1280, 820)
	require.Equal(t, reviewing, current(app))
	return app, shown
}

func TestAChangeIsShownBesideWhatWasDecided(t *testing.T) {
	app, _ := changedInWork(t)
	for _, each := range []string{"Changed in the work", "You decided", "Leave them out", "It is now", "It shows seconds for 10 seconds", "Then they go."} {
		assert.True(t, shows(app.session.content, each), each)
	}
	for range 3 {
		tick(t, app, 640, 560)
	}
	shown := buttons(app.session.foot)
	for _, each := range []string{"Accept change", "Go back to what I decided", "Explain the difference", "Discuss…"} {
		if assert.NotNil(t, shown[each], each) {
			assert.True(t, shown[each].GetWidget().Rect.In(app.session.foot.GetWidget().Rect), each)
		}
	}
}

func TestAChangeIsTalkedOver(t *testing.T) {
	app, shown := changedInWork(t)
	folder := next(t, app, `{"answer":"Before, no seconds. Now, for a while."}`)
	press(t, app, app.session.foot, "Explain the difference")
	require.True(t, app.talk.isOpen())
	assert.True(t, shows(app.talk.bubbles, "You decided:"))
	until(t, app, "the reply", func() bool { return len(app.talks) == 0 })
	asked := given(t, folder)
	assert.Contains(t, asked, "change_waiting_for_their_yes_or_no")
	assert.Contains(t, asked, "It shows seconds for 10 seconds")
	assert.Contains(t, asked, "they choose between")
	assert.NotNil(t, shown.Proposal, "nothing is decided by asking")

	concludes(t, app, `{"title":"Seconds only when it rings"}`)
	press(t, app, app.talk.footer, "I want this instead")
	assert.False(t, app.talk.isOpen())
	assert.Nil(t, shown.Proposal)
	assert.Equal(t, part.Accepted, shown.State)
	assert.Equal(t, "Seconds only when it rings", shown.Outcome)
	assert.Equal(t, changing, current(app), "Claude is to be told")
}

func TestSayingWhatIsWantedInsteadOfAChange(t *testing.T) {
	app, shown := changedInWork(t)
	app.session.editor.SetText("Only at night")
	app.session.submit()
	event.ExecuteDeferred()
	assert.Equal(t, "Only at night", shown.Outcome)
	assert.Len(t, shown.Refused, 1)

	app, shown = changedInWork(t)
	press(t, app, app.session.foot, "Go back to what I decided")
	assert.Equal(t, "Leave them out", shown.Outcome)
	assert.Equal(t, changing, current(app))
}

func TestAStepChangedInTheUsersWords(t *testing.T) {
	app, _ := atHome(t, settled)
	writes(t, app, "Make it digital")
	step := app.board.Steps(app.answer(app.session.current).Job())[0]
	step.Proposal = &part.Proposal{Version: &part.Version{Title: "A window with red digits"}}
	app.refresh()
	tick(t, app, 1280, 820)
	app.session.editor.SetText("A window with blue digits")
	app.session.submit()
	assert.Equal(t, "A window with blue digits", step.Title)
	assert.Equal(t, planned, current(app))
}

func TestWhatIsAskedCanBeTalkedOver(t *testing.T) {
	app, _ := atHome(t, unclear)
	writes(t, app, "Make it digital")
	shown := app.session.deciding(app.answer(app.session.current))
	press(t, app, app.session.content, "Discuss…")
	assert.Equal(t, partTopic(shown.ID), app.talk.key)
}

func TestAChangeIsSettledWhereItIsTalkedOver(t *testing.T) {
	for label, becomes := range map[string]string{"Accept change": "It shows seconds for 10 seconds", "Go back to what I decided": "Leave them out"} {
		t.Run(label, func(t *testing.T) {
			app, shown := changedInWork(t)
			press(t, app, app.session.foot, "Discuss…")
			for range 3 {
				tick(t, app, 640, 560)
			}
			assert.True(t, buttons(app.talk.footer)[label].GetWidget().Rect.In(app.talk.footer.GetWidget().Rect))
			assert.Greater(t, app.talk.scroll.GetWidget().Rect.Dy(), 60, "there is room to read")
			press(t, app, app.talk.footer, label)
			assert.False(t, app.talk.isOpen())
			assert.Nil(t, shown.Proposal)
			assert.Equal(t, part.Accepted, shown.State)
			assert.Equal(t, becomes, shown.Outcome)
		})
	}
}
