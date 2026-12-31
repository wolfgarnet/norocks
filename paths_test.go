package main

import (
	stdimage "image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/question"
)

const (
	forked = `{"title":"Shopping together","idea":"A list a household shares.","ways":[
		{"kind":"fork","title":"It could go two ways","body":"","choices":["Helps in the shop","Plans the week"]},
		{"kind":"shape","title":"It is shared","body":"By all."}]}`
	inShop  = `{"title":"x","idea":"It helps in the shop.","ways":[{"kind":"shape","title":"It sorts itself by aisle","body":""}]}`
	weekly  = `{"title":"x","idea":"It plans the week.","ways":[{"kind":"shape","title":"It knows the meals","body":""}]}`
	meeting = `{"title":"x","idea":"It plans, and helps.","ways":[{"kind":"question","title":"Sorted by aisle or by meal?","body":"","choices":["Aisle","Meal"]}]}`
)

// parted is an idea with a fork, both ways of which are explored.
func parted(t *testing.T) (*app, *question.Answer) {
	t.Helper()
	app, _ := atHome(t, forked)
	press(t, app, app.home.head, "Explore an idea")
	writes(t, app, "A shopping list")
	answer := app.answer(app.session.current)
	app.stand(answer, []int{0, 1}, question.Agreed)
	tick(t, app, 1280, 820)

	folder := next(t, app, inShop)
	press(t, app, app.session.content, "Explore each apart")
	until(t, app, "the first path", answered(app))
	tick(t, app, 1280, 820)
	require.Len(t, answer.Paths, 2)
	assert.Equal(t, answer.Paths[0].ID, answer.At)
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, `"path_they_are_on": "Helps in the shop"`)
	assert.Contains(t, sent, `Agreed: It is shared\n\nExplore this direction apart from the others: Helps in the shop (It could go two ways)`)
	app.stand(answer, []int{1, 0}, question.Agreed)

	app.goPath(answer, answer.Paths[1].ID)
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "Claude hasn't been asked about it yet. What was agreed on before it parted counts here too."))
	assert.True(t, shows(app.session.content, "It is shared"), "what came before is above")
	assert.False(t, shows(app.session.content, "It sorts itself by aisle"), "what is on another path isn't")
	folder = next(t, app, weekly)
	press(t, app, app.session.foot, "Explore it")
	until(t, app, "the second path", answered(app))
	tick(t, app, 1280, 820)
	sent = contents(t, folder, "prompt")
	assert.Contains(t, sent, `"other_paths": [`)
	assert.Contains(t, sent, `"what_it_is": "It helps in the shop."`)
	app.stand(answer, []int{2, 0}, question.Agreed)
	return app, answer
}

func TestAnIdeaPartsAndMeets(t *testing.T) {
	app, answer := parted(t)
	shop, week := answer.Paths[0].ID, answer.Paths[1].ID
	wide(t, app)
	assert.NotNil(t, buttons(app.session.head)["Path: Plans the week ▼"])
	assert.NotNil(t, buttons(app.session.beside.content)["The map"])
	assert.Len(t, answer.SoFar().Agreed, 2)

	folder := next(t, app, meeting)
	app.joinPaths(answer, week, shop)
	app.goPath(answer, shop)
	assert.NotEqual(t, shop, answer.At, "the reply on its way is for this one")
	until(t, app, "what they come to", answered(app))
	tick(t, app, 1280, 820)
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, `"it_brings_together": [`)
	assert.Contains(t, sent, `"on_the_path": "Helps in the shop"`)
	assert.Contains(t, sent, `"on_the_path": "Plans the week"`)
	assert.True(t, shows(app.session.content, "Sorted by aisle or by meal?"))
	assert.Len(t, answer.SoFar().Agreed, 3)
	assert.Len(t, answer.Came(shop).Agreed, 1, "neither path is lost")
}

func TestOneOfTwoPathsIsChosen(t *testing.T) {
	app, answer := parted(t)
	shop, week := answer.Paths[0], answer.Paths[1]
	press(t, app, app.session.head, "Compare")
	require.True(t, app.reader.isOpen())
	assert.Contains(t, app.reader.shown.text, "| Agreed | · It sorts itself by aisle | · It knows the meals |")
	assert.True(t, hasTable(app.reader.shown.text))
	button := buttons(app.reader.panel)["Go on with Helps in the shop"]
	require.NotNil(t, button)
	app.reader.leave()
	app.choosePath(answer, shop.ID, answer.Rivals(shop.ID))
	assert.True(t, week.Rests)
	assert.False(t, shop.Rests)
	assert.Equal(t, shop.ID, answer.At)
	fork := answer.Section(0, 0).Way
	assert.Equal(t, "Helps in the shop", fork.Said, "the fork is answered by it")
	app.steps.Undo()
	assert.False(t, week.Rests)
	assert.Equal(t, week.ID, answer.At)
	assert.Equal(t, question.NoStand, fork.Stand)
	app.steps.Redo()
	assert.True(t, week.Rests)

	app.goPath(answer, week.ID)
	assert.Contains(t, named(app.pathItems(answer)), "Take this path up again")
	app.restPath(answer, week.ID, false)
	assert.False(t, week.Rests)
}

func TestAWayOnIsExploredApart(t *testing.T) {
	app, answer, _ := ideaOn(t)
	next(t, app, moreWays)
	app.partWay(answer, []int{0, 0})
	until(t, app, "the ways on", answered(app))
	tick(t, app, 1280, 820)
	require.Len(t, answer.Paths, 1)
	assert.Equal(t, "It sorts itself by aisle", answer.Paths[0].Name)
	assert.Nil(t, answer.Rivals(answer.At), "a side of it rules nothing out")
	app.goPath(answer, 0)
	tick(t, app, 1280, 820)
	assert.Equal(t, 0, answer.At)
	assert.NotNil(t, buttons(app.session.content)["Explored apart ▼"])
	app.partWay(answer, []int{0, 0})
	assert.Len(t, answer.Paths, 1, "it has its path already")

	app.goPath(answer, 0)
	app.putDown(answer, "It is free", "")
	assert.Len(t, answer.Turns[0].Sections, 5, "with what is on this path")
}

func TestAPathThatGotNoReply(t *testing.T) {
	app, answer, _ := ideaOn(t)
	next(t, app, `{"title":"x","idea":"y","ways":[]}`)
	app.partWay(answer, []int{0, 0})
	until(t, app, "the reply", answered(app))
	tick(t, app, 1280, 820)
	assert.Equal(t, noReply, app.stage(answer))
	press(t, app, app.session.foot, "Never mind")
	assert.True(t, shows(app.session.content, "It sorts itself by aisle"))
	assert.NotNil(t, buttons(app.session.foot)["Explore it"])
}

func TestTheMapOfAnIdea(t *testing.T) {
	app, answer := parted(t)
	joins := answer.Join(answer.Paths[0].ID, answer.Paths[1].ID, app.now())
	answer.Join(0, joins.ID, app.now())
	app.showMap(answer)
	tick(t, app, 1280, 820)
	require.True(t, app.reader.isOpen())
	picked := -1
	for _, width := range []int{300, 700, 1000} {
		drawn := app.ideaMap(answer, &slot{width: width}, func(id int) { picked = id })
		shown := drawn.layout
		_, high := shown.PreferredSize(nil)
		drawn.SetLocation(stdimage.Rect(0, 0, width, high))
		shown.Layout(nil, stdimage.Rect(0, 0, width, high))
		assert.Equal(t, width == 300, shown.listed)
		for index, each := range shown.boxes {
			assert.True(t, each.rect.In(stdimage.Rect(0, 0, width, high)), "%d: %v", width, each.rect)
			for _, other := range shown.boxes[:index] {
				assert.False(t, each.rect.Overlaps(other.rect), "%d", width)
			}
			assert.Equal(t, each, drawn.at(each.rect.Min.Add(stdimage.Pt(3, 3))))
			if shown.listed {
				continue
			}
			for _, place := range each.from {
				assert.Less(t, shown.boxes[place].rect.Max.X, each.rect.Min.X, "from left to right")
			}
			for _, line := range shown.lines {
				for place := 1; place < len(line); place++ {
					across, down := (line[place-1].across+line[place].across)/2, (line[place-1].down+line[place].down)/2
					assert.False(t, stdimage.Pt(int(across), int(down)).In(each.rect.Inset(1)), "%d: a way runs through a box", width)
				}
			}
		}
		if !shown.listed {
			assert.Len(t, shown.lines, 6)
		}
	}
	assert.Equal(t, -1, picked)
}
