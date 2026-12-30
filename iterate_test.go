package main

import (
	"slices"
	"testing"

	stdimage "image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

const (
	proposed = `{"title":"Other","parts":[{"kind":"iteration","title":"Show the time","body":"Digits only","why":"Of use at once"},{"kind":"iteration","title":"Ring at noon"}]}`
	plan     = `{"title":"Other","parts":[{"kind":"decision","title":"Draw with the system font","choices":["Bring a font"]},{"kind":"step","title":"A window with digits"}]}`
)

// iterating is a project whose iterations the fake agent has proposed.
func iterating(t *testing.T) (*app, string) {
	t.Helper()
	app := begun(t)
	folder := next(t, app, proposed)
	app.showScope(part.Listed)
	press(t, app, app.specify.cards, "Propose the iterations")
	until(t, app, "the iterations", app.settling)
	tick(t, app, 1280, 820)
	return app, folder
}

func TestIterationsAreProposedAndPlanned(t *testing.T) {
	app, folder := iterating(t)
	assert.Contains(t, sentPrompt(t, folder), "Propose the iterations that build")
	iterations := app.board.Iterations()
	require.Len(t, iterations, 2)
	assert.Equal(t, part.Listed, app.specify.scope)
	assert.NotEqual(t, "Other", app.project.Name(), "only the spec names the project")
	first, second := iterations[0].ID, iterations[1].ID

	app.showScope(first)
	sends(app)
	assert.Nil(t, app.asking, "not accepted, so not planned")
	app.showScope(part.Listed)
	click(t, app, second, "▲ Earlier")
	assert.Equal(t, 1, app.board.Number(second))
	app.steps.Undo()
	assert.Equal(t, 1, app.board.Number(first))
	click(t, app, first, "Accept")
	assert.Contains(t, app.specify.document.Source(), "1. **Show the time**: Digits only")

	folder = next(t, app, plan)
	click(t, app, first, "Plan it…")
	assert.Equal(t, first, app.specify.scope)
	press(t, app, app.specify.cards, "Plan it")
	until(t, app, "the plan", app.settling)
	tick(t, app, 1280, 820)
	assert.Contains(t, sentPrompt(t, folder), "Plan the iteration with the id "+first)
	parts := app.board.In(first).Parts
	require.Len(t, parts, 2)
	assert.Len(t, app.specify.shown, 2, "only the plan's own")
	assert.Equal(t, 1, app.changes(part.Listed), "the list's round is its own")

	click(t, app, parts[0].ID, "Accept")
	click(t, app, parts[1].ID, "Accept")
	assert.False(t, app.board.Planned(first))
	folder = next(t, app, `{"title":"x","parts":[]}`)
	press(t, app, app.specify.footer, "Send round · 2 changes")
	until(t, app, "the round", app.settling)
	assert.Contains(t, sentPrompt(t, folder), "the plan of the iteration with the id "+first)
	assert.True(t, app.board.Planned(first))
	assert.Contains(t, app.specText(), "| Iteration 1: Show the time | Draw with the system font |")

	require.NoError(t, app.close())
	again := opened(t, options{store: app.store})
	assert.True(t, again.board.Planned(first))
	assert.Equal(t, 1, again.changes(part.Listed))
	again.goToPart(parts[0].ID)
	assert.Equal(t, first, again.specify.scope)
}

func TestAnIterationsRoundFailsInItsPlace(t *testing.T) {
	app := begun(t)
	next(t, app, `{"title":"x","parts":[]}`)
	app.showScope(part.Listed)
	sends(app)
	until(t, app, "the reply", app.settling)
	tick(t, app, 1280, 820)
	assert.NotEmpty(t, app.failure)
	assert.NotNil(t, buttons(app.specify.cards)["Try again"])
	app.showScope("")
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(app.specify.footer)["Try again"], "the spec's round didn't fail")
}

// rightPress presses the right button at a point, as the window tells each
// container there.
func rightPress(t *testing.T, app *app, point stdimage.Point, targets ...*widget.Container) {
	t.Helper()
	for _, target := range targets {
		within := point.Sub(target.GetWidget().Rect.Min)
		target.GetWidget().MouseButtonPressedEvent.Fire(&widget.WidgetMouseButtonPressedEventArgs{
			Widget: target.GetWidget(), Button: ebiten.MouseButtonRight, OffsetX: within.X, OffsetY: within.Y,
		})
	}
	tick(t, app, 1280, 820)
}

func TestACardsMenuBeginsAConversation(t *testing.T) {
	app := begun(t)
	folder := next(t, app, `{"answer":"Like a wall clock.","suggestions":[]}`)
	card := app.specify.shown["part-2"].container
	rightPress(t, app, card.GetWidget().Rect.Min.Add(stdimage.Pt(5, 5)), card)
	require.True(t, app.popup.IsOpen())
	items := app.popup.Items()
	assert.Equal(t, question.Starters[0], items[0].Name)
	items[0].Run()
	require.True(t, app.talk.isOpen())
	until(t, app, "the reply", func() bool { return len(app.talks) == 0 })
	thread := app.board.Find("part-2").Thread
	require.Len(t, thread, 1)
	assert.Equal(t, "Explain it more simply", thread[0].Asked)
	assert.Contains(t, sentPrompt(t, folder), "Explain it more simply")

	app.talk.begin(partTopic("part-2"), "Explain simply")
	until(t, app, "the user's own", func() bool { return len(app.talks) == 0 })
	assert.Contains(t, sentPrompt(t, folder), "An everyday comparison helps", "its instructions go along")

	app.talk.close()
	app.talk.drafts[partTopic("part-2")] = "So be it"
	app.talk.begin(partTopic("part-2"), "Give me an example")
	assert.Empty(t, app.talks)
	assert.Contains(t, app.talk.problem, "Give me an example", "a conclusion is waiting")
}

func TestASectionsMenuIsForTheInnermost(t *testing.T) {
	app, _ := asker(t, cause)
	app.askQuestion(app.questions.Find("explain-error"))
	app.box.editor.SetText("panic")
	app.box.submit()
	until(t, app, "the answer", answered(app))
	answer := app.project.Answers[0]
	answer.Section(0, 0).Under = []question.Section{{Title: "Under it", Body: "More"}}
	app.show(onQuestions)
	tick(t, app, 1280, 820)
	outer := app.asked.cards.Children()[1].(*widget.Container)
	children := outer.Children()
	inner := children[len(children)-1].(*widget.Container)
	for _, each := range []struct {
		over *widget.Container
		path []int
	}{{outer, []int{0, 0}}, {inner, []int{0, 0, 0}}} {
		at := []*widget.Container{outer}
		if each.over == inner {
			at = []*widget.Container{inner, outer}
		}
		rightPress(t, app, each.over.GetWidget().Rect.Min.Add(stdimage.Pt(5, 5)), at...)
		require.True(t, app.popup.IsOpen())
		items := app.popup.Items()
		own := slices.IndexFunc(items, func(each menu.Item) bool { return each.Name == "Write your own…" })
		require.GreaterOrEqual(t, own, 0)
		items[own].Run()
		assert.Equal(t, sectionTopic(answer.ID, each.path), app.talk.key)
		app.popup.Close()
		app.talk.close()
		tick(t, app, 1280, 820)
	}
}

func TestIterationsFitTheirPage(t *testing.T) {
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "narrow": {X: 820, Y: 600}} {
		t.Run(name, func(t *testing.T) {
			app, _ := iterating(t)
			for range 5 {
				tick(t, app, size.X, size.Y)
			}
			for _, each := range []*widget.Container{app.specify.cards, app.specify.header, app.specify.footer} {
				walk(each, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
					rect := child.GetWidget().Rect
					assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
				})
			}
		})
	}
}

func TestTheDemoHasIterations(t *testing.T) {
	app := specified(t)
	app.showScope(part.Listed)
	sends(app)
	arrive(t, app)
	require.Len(t, app.board.Iterations(), 3)
	first := app.board.Iterations()[0].ID
	click(t, app, first, "Accept")
	app.showScope(first)
	sends(app)
	arrive(t, app)
	assert.Len(t, app.board.In(first).Parts, 3)
}
