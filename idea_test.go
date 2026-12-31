package main

import (
	stdimage "image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent/agenttest"
	"github.com/wolfgarnet/norocks/question"
)

const (
	waysOn = `{"title":"Shopping together","idea":"A list a household shares.","ways":[
		{"kind":"shape","title":"It sorts itself by aisle","body":"One walk through the shop."},
		{"kind":"question","title":"Who is it for?","body":"","choices":["Families","Flats"]},
		{"kind":"weak_spot","title":"Shops move things","body":"Then it is wrong.","against":"Nothing online"},
		{"kind":"scene","title":"Maria shops at five","body":"She is out in ten minutes."}]}`
	moreWays = `{"title":"Other","idea":"A list for families, sorted by aisle.","ways":[
		{"kind":"shape","title":"Shops move things.","body":"Again."},
		{"kind":"smallest","title":"One list and two phones","body":"Nothing else."}]}`
)

// ideaOn is an app with an idea that has its first ways on.
func ideaOn(t *testing.T) (*app, *question.Answer, string) {
	t.Helper()
	app, folder := atHome(t, waysOn)
	begins(t, app, "A shopping list")
	return app, app.answer(app.session.current), folder
}

// begins has what is written on Start thought through as an idea.
func begins(t *testing.T, app *app, text string) {
	t.Helper()
	app.home.editor.SetText(text)
	press(t, app, app.home.container, "Think it through")
	until(t, app, "the reply", answered(app))
	tick(t, app, 1280, 820)
}

func TestAnIdeaIsExplored(t *testing.T) {
	app, answer, _ := ideaOn(t)
	require.True(t, answer.Idea)
	require.Equal(t, exploringIt, app.stage(answer))
	assert.Equal(t, "Shopping together", answer.Title)
	for _, words := range []string{"A list a household shares.", "Weak spot", "It sorts itself by aisle", "Goes against: Nothing online"} {
		assert.True(t, shows(app.session.content, words), words)
	}
	assert.Empty(t, answer.SoFar().Agreed)
	assert.NotNil(t, buttons(app.session.foot)["More ways on"])

	press(t, app, app.session.content, "Families")
	app.stand(answer, []int{0, 0}, question.Agreed)
	app.stand(answer, []int{0, 2}, question.RuledOut)
	app.deepen(answer, []int{0, 3})
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(app.session.foot)["Go on"])
	assert.False(t, shows(app.session.content, "Then it is wrong."), "what is ruled out is told in short")
	assert.Empty(t, app.board.Parts, "nothing of it is in the spec")

	fake, folder := agenttest.Replies(t, moreWays)
	app.settings = runs(fake)
	writes(t, app, "And without a phone?")
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, `Agreed: It sorts itself by aisle\nAgreed: Who is it for? Families\nNo: Shops move things\nGo deeper: Maria shops at five\n\nAnd without a phone?`)
	require.Len(t, answer.Turns, 2)
	require.Len(t, answer.Turns[1].Sections, 1, "what is ruled out isn't suggested again")
	assert.Equal(t, "Shopping together", answer.Title, "it keeps its name")
	assert.True(t, shows(app.session.content, "One list and two phones"))
	assert.True(t, shows(app.session.content, "It sorts itself by aisle"), "what was said is above")
}

func TestTheIdeaSoFarIsBeside(t *testing.T) {
	app, answer, _ := ideaOn(t)
	wide(t, app)
	assert.True(t, shows(app.session.beside.content, "The idea so far"))
	assert.True(t, shows(app.session.beside.content, "Nothing is agreed on yet. Keep what you like"))
	app.stand(answer, []int{0, 0}, question.Agreed)
	wide(t, app)
	assert.True(t, shows(app.session.beside.content, "Agreed"))
	line := buttons(app.session.beside.content)["It sorts itself by aisle"]
	require.NotNil(t, line)
	assert.NotPanics(t, func() { app.session.seek(sectionTopic(answer.ID, []int{0, 0})) })
	for range scrollTicks + 1 {
		wide(t, app)
	}
	assert.Equal(t, []string{"Show where it came up", "Talk about it…", "✓ Keep", "Go deeper", "Maybe", "No", "Explore apart", "Say it your way…", "Argue against this", "What would this mean?"}, named(app.soFarItems(answer, []int{0, 0})))
}

func TestWhatIsMadeOfAnIdeaCanBeUndone(t *testing.T) {
	app, answer, _ := ideaOn(t)
	way := func(place int) *question.Section { return answer.Section(0, place) }
	app.stand(answer, []int{0, 0}, question.Maybe)
	app.steps.Undo()
	assert.Equal(t, question.NoStand, way(0).Way.Stand)
	app.steps.Redo()
	assert.Equal(t, question.Maybe, way(0).Way.Stand)
	app.stand(answer, []int{0, 0}, question.Maybe)
	assert.Equal(t, question.NoStand, way(0).Way.Stand, "the same again takes it back")

	app.reword(answer, []int{0, 0}, "It knows my shop", "")
	assert.Equal(t, "It knows my shop", way(0).Title)
	assert.Len(t, answer.SoFar().Agreed, 1)
	app.steps.Undo()
	assert.Equal(t, "It sorts itself by aisle", way(0).Title)
	assert.Empty(t, way(0).Earlier)
	assert.Empty(t, answer.SoFar().Agreed)

	app.putDown(answer, "It is free", "")
	require.Len(t, answer.SoFar().Agreed, 1)
	assert.Equal(t, question.Own, answer.SoFar().Agreed[0].Section.Way.Kind)
	assert.Equal(t, []string{"Agreed: It is free"}, answer.News())
}

func TestAnIdeaThatBringsNothingNew(t *testing.T) {
	app, answer, _ := ideaOn(t)
	for place := range answer.Turns[0].Sections {
		app.stand(answer, []int{0, place}, question.RuledOut)
	}
	app.explore(answer, surpriseMe)
	until(t, app, "the reply", answered(app))
	tick(t, app, 1280, 820)
	assert.Equal(t, noReply, app.stage(answer))
	assert.True(t, shows(app.session.content, "The reply had nothing new in it"))
	press(t, app, app.session.foot, "Never mind")
	assert.Equal(t, exploringIt, app.stage(answer))
}

func TestAnIdeaIsNoAnswer(t *testing.T) {
	app, answer, _ := ideaOn(t)
	items := named(app.session.items(answer))
	assert.NotContains(t, items, "Everything said here")
	assert.Contains(t, items, "Write something down…")
	assert.NotContains(t, named(app.asked.sectionItems(answer.Section(0, 0), sectionTopic(answer.ID, []int{0, 0}))), "To the spec")
	app.show(onQuestions)
	tick(t, app, 1280, 820)
	assert.Nil(t, app.asked.shown())
	app.show(onHome)
	tick(t, app, 1280, 820)
	assert.Empty(t, paths(app), "it isn't among the work")
	assert.True(t, shows(app.home.content, "Idea"))
	require.Len(t, app.home.listed, 1)
	assert.Equal(t, "an idea", app.home.listed[0].state)
}

func TestAnIdeaWithoutAnAgent(t *testing.T) {
	app := started(t, options{demo: true})
	tick(t, app, 1280, 820)
	app.home.pick(exploring)
	app.home.editor.SetText("Shopping")
	app.home.submit()
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "Maria stands in the shop at five"))
	press(t, app, app.session.foot, "More ways on")
	assert.True(t, shows(app.session.content, "Shops move things around"))
}

func TestWaysOnFitTheirCards(t *testing.T) {
	app, answer, _ := ideaOn(t)
	app.answerWay(answer, []int{0, 1}, "Families")
	app.deepen(answer, []int{0, 3})
	for _, width := range []int{560, 760, 1500} {
		for range 4 {
			tick(t, app, width, 900)
		}
		for place := range answer.Turns[0].Sections {
			card := app.session.cards[sectionTopic(answer.ID, []int{0, place})]
			require.NotNil(t, card)
			outer := card.GetWidget().Rect
			assert.Positive(t, outer.Dy())
			bottom := outer.Min.Y
			for _, each := range card.Children() {
				rect := each.GetWidget().Rect
				assert.True(t, rect.In(outer), "%d: %v in %v", width, rect, outer)
				assert.GreaterOrEqual(t, rect.Min.Y, bottom, "one under the other")
				bottom = rect.Max.Y
			}
			walk(card, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
				if button, ok := each.(*widget.Button); ok {
					assert.True(t, button.GetWidget().Rect.In(outer), "%d: a button of %d", width, place)
				}
			})
		}
	}
}
