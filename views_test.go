package main

import (
	stdimage "image"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"

	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/sample"
)

const (
	sketchedShop = `{"title":"In the shop","screens":[{"name":"The list","wide":false,"items":[{"kind":"title","text":"Dairy"},{"kind":"choice","text":"Milk, 2 litres"},{"kind":"button","text":"Done here","on":true}]}]}`
	flowOfIdea   = `{"figures":[{"about":1,"figure":{"shape":"flow","rows":[{"name":"Write it down"},{"name":"Walk one round"}]}}]}`
)

func drawnAll(app *app) func() bool { return func() bool { return len(app.draws) == 0 } }

func TestAnIdeaIsSeenAnotherWay(t *testing.T) {
	app, answer, _ := ideaOn(t)
	app.stand(answer, []int{0, 0}, question.Agreed)
	assert.Equal(t, []string{"In a few lines", "For someone new to it", "As a chart", "As a sketch of a screen", "As code"}, named(app.viewItems(answer)))
	folder := next(t, app, sketchedShop)
	app.makeView(answer, question.AsSketch, nil, "")
	assert.NotContains(t, named(app.viewItems(answer)), "As a chart", "one at a time")
	tick(t, app, 1280, 820)
	until(t, app, "the sketch", drawnAll(app))
	wide(t, app)
	for _, words := range []string{"In the shop", "The list", "Milk, 2 litres", "Done here", sketchSays} {
		assert.True(t, shows(app.session.content, words), words)
	}
	assert.True(t, shows(app.session.beside.content, "Seen another way"))
	assert.Contains(t, contents(t, folder, "prompt"), `## Agreed\n\n- It sorts itself by aisle`)
	assert.Len(t, answer.SoFar().Agreed, 1, "nothing is agreed on by it")
	view := answer.Views[0]

	folder = next(t, app, sketchedShop)
	app.makeView(answer, question.AsSketch, view, "With prices")
	until(t, app, "the other", drawnAll(app))
	wide(t, app)
	assert.Contains(t, contents(t, folder, "prompt"), `"what_they_want_different": "With prices"`)
	assert.Len(t, answer.Views, 2, "the one before is kept")
	assert.True(t, shows(app.session.content, "you wanted: With prices"))

	app.stand(answer, []int{0, 3}, question.Agreed)
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "you have settled more since"))
	press(t, app, app.session.content, "Put it away")
	assert.False(t, shows(app.session.content, "Milk, 2 litres"))
	app.readView(answer, view)
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.reader.body, "Milk, 2 litres"))
	press(t, app, app.reader.panel, "Remove it")
	assert.Len(t, answer.Views, 1)
	app.steps.Undo()
	assert.Len(t, answer.Views, 2)
}

func TestEachWayToSeeAnIdea(t *testing.T) {
	app, answer, _ := ideaOn(t)
	for _, each := range []struct {
		kind  question.ViewKind
		reply string
		shows string
	}{
		{question.InShort, `{"text":"A list for a household."}`, "A list for a household."},
		{question.ForNew, `{"text":"Nobody likes to walk back."}`, "Nobody likes to walk back."},
		{question.AsChart, flowOfIdea, "Walk one round"},
		{question.AsCode, `{"code":[{"file":"list.go","first_line":3,"text":"not there","note":"n"},{"file":"list.go","first_line":0,"text":"sortByAisle()","note":"It would sort here","example":true}]}`, "It would sort here"},
	} {
		next(t, app, each.reply)
		app.makeView(answer, each.kind, nil, "")
		until(t, app, string(each.kind), drawnAll(app))
		tick(t, app, 1280, 820)
		assert.True(t, shows(app.session.content, each.shows), each.kind)
		assert.NotEmpty(t, answer.Viewed().Words())
	}
	assert.Len(t, answer.Views[3].Code, 1, "without a folder there are only examples")

	next(t, app, `{"title":"","screens":[],"why_not":"Nothing is seen."}`)
	app.makeView(answer, question.AsSketch, nil, "")
	until(t, app, "the end", drawnAll(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "Claude found nothing to show it with. Nothing is seen."))
	assert.Len(t, answer.Views, 4)
}

func TestAWayOnIsShown(t *testing.T) {
	app, answer, _ := ideaOn(t)
	key := sectionTopic(answer.ID, []int{0, 0})
	assert.Equal(t, []string{"As a chart", "As a sketch of a screen"}, named(app.showItems(key)))
	next(t, app, flowOfIdea)
	app.draw(key, key)
	until(t, app, "the chart", drawnAll(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.cards[key], "Walk one round"), "a chart asked for is on its card")

	app.stand(answer, []int{0, 0}, question.Agreed)
	next(t, app, sketchedShop)
	app.sketch(key, "")
	until(t, app, "the sketch", drawnAll(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.cards[key], "Milk, 2 litres"))
	assert.Empty(t, app.showItems(key))
	app.steps.Undo()
	assert.Equal(t, question.NoStand, answer.Section(0, 0).Way.Stand)
	assert.NotNil(t, answer.Section(0, 0).Sketch, "what was shown of it stays")

	app.setSketch(answer, key, nil)
	assert.Nil(t, answer.Section(0, 0).Sketch)
	app.steps.Undo()
	assert.NotNil(t, answer.Section(0, 0).Sketch)
	app.reword(answer, []int{0, 0}, "It knows my shop", "")
	assert.Nil(t, answer.Section(0, 0).Sketch, "it says something else now")
	app.steps.Undo()
	assert.NotNil(t, answer.Section(0, 0).Sketch)
	assert.Equal(t, []string{"A sketch: It sorts itself by aisle"}, sketchesOf(answer).names)
}

func TestASketchGoesAlongOnlyWhenTicked(t *testing.T) {
	app, answer, _ := ideaOn(t)
	answer.Section(0, 0).Sketch = &part.Sketch{Screens: []part.Screen{{Items: []part.SketchItem{{Kind: part.SketchButton, Text: "Done here"}}}}}
	app.makeOf(answer, toWork)
	tick(t, app, 1280, 820)
	folder := next(t, app, `{"answer":[{"title":"x","body":"y"}]}`)
	assert.True(t, app.forms.Submit())
	until(t, app, "the reply", answered(app))
	assert.NotContains(t, contents(t, folder, "prompt"), "Done here")
}

func TestAViewInTheDemo(t *testing.T) {
	app := started(t, options{demo: true})
	tick(t, app, 1280, 820)
	app.home.pick(exploring)
	app.home.editor.SetText("Shopping")
	app.home.submit()
	tick(t, app, 1280, 820)
	answer := app.answer(app.session.current)
	assert.Equal(t, []string{"In a few lines", "As a sketch of a screen"}, named(app.viewItems(answer)))
	app.makeView(answer, question.AsSketch, nil, "")
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "Someone is in the shop now"))
}

// hard is a sketch with something of every kind, and words that don't fit.
func hard() *part.Sketch {
	long := strings.Repeat("a very long line of words ", 5)
	return (&part.Sketch{Title: "All", Screens: []part.Screen{
		{Name: "All of it", Wide: true, Items: []part.SketchItem{
			{Kind: part.SketchTabs, Lines: []string{"One", "Another one", "A third with a longer name", "Four", "Five and more"}},
			{Kind: part.SketchRow},
			{Kind: part.SketchPicture, Text: long, In: 2},
			{Kind: part.SketchBox, In: 2},
			{Kind: part.SketchField, Text: "Name", Note: long, In: 4},
			{Kind: part.SketchRow, In: 4},
			{Kind: part.SketchButton, Text: "Cancel", In: 6},
			{Kind: part.SketchButton, Text: "Save it all now", On: true, In: 6},
			{Kind: part.SketchLine},
			{Kind: part.SketchChoice, Text: long, On: true},
			{Kind: part.SketchList, Lines: []string{"a", long}},
			{Kind: part.SketchButton, Text: long},
			{Kind: part.SketchBox},
		}},
		{Name: long, Items: []part.SketchItem{{Kind: part.SketchText, Text: long}}},
	}}).Tidy()
}

func TestSketchesFitWhereTheyAre(t *testing.T) {
	app := started(t, options{demo: true})
	for name, shown := range map[string]*part.Sketch{"hard": hard(), "sample": sample.View(question.AsSketch).Sketch} {
		for _, width := range []int{180, 300, 620, 1100} {
			holder := app.sketchScreens(shown, &slot{width: width})
			layout := &sketchLayout{app: app, slot: &slot{width: width}, width: width}
			_, high := holder.PreferredSize()
			whole := stdimage.Rect(10, 20, 10+width, 20+high)
			holder.SetLocation(whole)
			for _, each := range holder.Children() {
				rect := each.GetWidget().Rect
				assert.True(t, rect.In(whole), "%s in %d: %v in %v", name, width, rect, whole)
			}
			checkScreens(t, app, shown, layout, name)
		}
	}
}

// checkScreens looks at where each thing went: none on another, all in its frame.
func checkScreens(t *testing.T, app *app, shown *part.Sketch, layout *sketchLayout, name string) {
	t.Helper()
	holder := widget.NewContainer()
	for index := range shown.Screens {
		screen := &shown.Screens[index]
		wide := phoneWide
		if screen.Wide {
			wide = deskWide
		}
		layout.screens = append(layout.screens, &sketchedScreen{wide: float64(wide), frame: app.framed(app.palette.Raised, app.palette.Dim, 4), items: app.sketchItems(holder, screen, 0)})
	}
	layout.place(stdimage.Point{}, layout.width, true)
	var texts []*prose
	var gather func(items []*sketched, within stdimage.Rectangle)
	gather = func(items []*sketched, within stdimage.Rectangle) {
		for _, item := range items {
			for _, each := range item.texts {
				if strings.TrimSpace(each.words) == "" {
					continue
				}
				assert.True(t, each.widget.Rect.In(within), "%s in %d: %q", name, layout.width, each.words)
				for _, row := range each.rows {
					if len(row) > 0 {
						last := row[len(row)-1]
						assert.LessOrEqual(t, last.across+advance(strings.TrimRight(last.value, " "), last.face), float64(each.widget.Rect.Dx())+1, "%s in %d: %q", name, layout.width, each.words)
					}
				}
				texts = append(texts, each)
			}
			inner := within
			if item.kind == part.SketchBox && len(item.inside) > 0 {
				inner = item.ground.GetWidget().Rect
			}
			gather(item.inside, inner)
		}
	}
	for index, screen := range layout.screens {
		frame := screen.frame.GetWidget().Rect
		gather(screen.items, frame)
		for _, other := range layout.screens[:index] {
			assert.False(t, frame.Overlaps(other.frame.GetWidget().Rect))
		}
	}
	for index, each := range texts {
		for _, other := range texts[:index] {
			assert.False(t, each.widget.Rect.Overlaps(other.widget.Rect), "%s in %d: %q on %q", name, layout.width, each.words, other.words)
		}
	}
}
