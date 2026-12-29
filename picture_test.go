package main

import (
	"fmt"
	stdimage "image"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/productmanager/config"
	"github.com/wolfgarnet/productmanager/part"
)

const inShort = `{"title":"Digital clock","work":{"meaning":"The clock shows digits.","goal":"One reads the time at a glance","today":"Hands and no numbers","not_part_of_this":["An alarm"],"parts":[
	{"kind":"step","ref":"window","title":"A window with orange digits","body":"Open it and look","name":"The window","icon":"screen"},
	{"kind":"step","ref":"follow","title":"The digits follow the time","name":"Keeping time","icon":"time"},
	{"kind":"risk","title":"It may be slow","body":"On old computers.","links":[{"to":"follow","kind":"comes_from","why":"w"}]},
	{"kind":"note","title":"It is only for Linux"}]}}`

// drawnPlan is a plan shown as a picture.
func drawnPlan(t *testing.T, reply string) *app {
	t.Helper()
	app, _ := atHome(t, reply)
	writes(t, app, "Make it digital")
	require.Equal(t, planned, current(app))
	assert.False(t, app.session.pictured, "in words to begin with")
	press(t, app, app.session.foot, "Show as a picture")
	tick(t, app, 1280, 820)
	require.True(t, app.showsPicture())
	return app
}

func trailIn(under *widget.Container) *trail {
	var found *trail
	walk(under, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		if shown, ok := child.(*trail); ok {
			found = shown
		}
	})
	return found
}

func TestAPlanIsSeenInThreeWays(t *testing.T) {
	app := drawnPlan(t, inShort)
	content := app.session.content
	all := []string{"The clock shows digits.", "It may be slow", "On old computers.", "It is only for Linux", "An alarm"}
	see := func(words ...string) {
		t.Helper()
		for _, each := range words {
			assert.True(t, shows(app.session.content, each), each)
		}
	}
	require.NotNil(t, trailIn(content))
	see("One reads the time at a glance", "Hands and no numbers", "1. The window", "2. Keeping time", "1 thing to know", "Goes for all of it", "Not part of this")
	see("A window with orange digits", "Open it and look") // the first is looked at
	app.session.step(1)
	tick(t, app, 1280, 820)
	see("The digits follow the time")
	see(all...)
	app.session.step(1)
	app.session.step(-1)
	assert.Equal(t, app.board.Steps(app.session.drawnScope())[0].ID, app.session.stop)

	press(t, app, app.session.content, "Poster")
	tick(t, app, 1280, 820)
	assert.Nil(t, trailIn(app.session.content))
	see("One reads the time at a glance", "The window", "Keeping time", "Good to know")
	see(all...)
	assert.False(t, shows(app.session.content, "Open it and look"), "until its tile is pressed")
	app.session.look(app.board.Steps(app.session.drawnScope())[0].ID)
	see("Open it and look")
	app.session.look(app.session.stop)
	assert.False(t, shows(app.session.content, "Open it and look"))

	press(t, app, app.session.content, "Text")
	tick(t, app, 1280, 820)
	assert.False(t, app.session.pictured)
	see("A window with orange digits", "Open it and look", "The digits follow the time")
	see(all...)
	press(t, app, app.session.foot, "Show as a picture")
	assert.Nil(t, trailIn(app.session.content), "the one seen last")
}

func TestHowPlansAreSeenIsKept(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sizes.json")
	app := started(t, options{sizesPath: path})
	app.session.draws(true, true)
	kept, err := config.LoadSizes(path)
	require.NoError(t, err)
	assert.True(t, kept.Drawn && kept.Poster)
	again := started(t, options{sizesPath: path})
	assert.True(t, again.drawnPlans && again.posters)
	again.session.draws(false, false)
	assert.True(t, again.posters, "for when it is drawn again")
}

func manySteps(count int, long bool) string {
	var steps []string
	for index := range count {
		name, icon := fmt.Sprintf("Step %d", index+1), part.Icons[index%len(part.Icons)]
		if long {
			name, icon = "Extraordinarily longwinded denominations", ""
		}
		steps = append(steps, fmt.Sprintf(`{"kind":"step","ref":"s%d","title":"Something is done, number %d","name":"%s","icon":"%s"}`, index, index, name, icon),
			fmt.Sprintf(`{"kind":"risk","title":"Mind %d","links":[{"to":"s%d","kind":"comes_from","why":"w"}]}`, index, index))
	}
	return `{"title":"Many","work":{"meaning":"Many things.","goal":"All is done","parts":[` + strings.Join(steps, ",") + `]}}`
}

// TestNothingOfThePathIsOnTopOfAnything looks at plans of every length in
// windows of every width.
func TestNothingOfThePathIsOnTopOfAnything(t *testing.T) {
	for _, long := range []bool{false, true} {
		app := newTestApp(t)
		for _, count := range []int{1, 5, 6, 7, 15} {
			var stops []stop
			for index := range count + 2 {
				made := stop{look: disc{icon: "walk", size: stopSize, ink: app.palette.Step, ground: app.palette.Raised, rim: app.palette.Step}, name: "Step", warns: "1 thing to know"}
				if long {
					made.name = "Extraordinarily longwinded denominations of a step"
				}
				if index == count+1 {
					made.look.size, made.warns = goalSize, ""
				}
				stops = append(stops, made)
			}
			for _, width := range []int{960, 700, 400, 260} {
				name := fmt.Sprintf("%d steps, %d wide, long %v", count, width, long)
				made := app.trail(stops, time.Time{}, &slot{width: width})
				_, height := made.PreferredSize()
				within := stdimage.Rect(20, 30, 20+width, 30+height)
				made.layout.Layout(nil, within)
				var taken []stdimage.Rectangle
				for _, each := range made.layout.stops {
					each.Layout(nil, each.shown.GetWidget().Rect)
					each.disc.GetWidget().Rect = each.disc.GetWidget().Rect.Canon()
					parts := []stdimage.Rectangle{each.disc.GetWidget().Rect, each.name.GetWidget().Rect}
					if each.pin != nil {
						parts = append(parts, each.pin.GetWidget().Rect)
					}
					for _, rect := range parts {
						assert.False(t, rect.Empty(), name)
						assert.True(t, rect.In(within), "%s: %v in %v", name, rect, within)
						for _, other := range taken {
							assert.True(t, rect.Intersect(other).Empty(), "%s: %v on %v", name, rect, other)
						}
						taken = append(taken, rect)
					}
				}
				for _, each := range made.layout.path {
					at := stdimage.Pt(int(each.across), int(each.down)).Add(within.Min)
					for _, other := range made.layout.stops {
						assert.False(t, at.In(other.name.GetWidget().Rect), "%s: the path goes through a name", name)
					}
					assert.True(t, each.across >= trailWide/2-1 && each.across <= float64(width-trailWide/2+1), "%s: %v", name, each)
				}
				if count == 6 && width == 960 {
					assert.Less(t, height, 300, "all on one row")
				}
			}
		}
	}
}

func TestThePictureFitsAnyWindow(t *testing.T) {
	app := drawnPlan(t, manySteps(7, true))
	for _, poster := range []bool{false, true} {
		app.session.draws(true, poster)
		for _, width := range []int{1400, 900, 560} {
			for range 4 {
				tick(t, app, width, 700)
			}
			content := app.session.content.GetWidget().Rect
			walk(app.session.content, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
				rect := child.GetWidget().Rect
				assert.True(t, rect.Empty() || rect.Min.X >= content.Min.X && rect.Max.X <= content.Max.X, "%d: %v in %v", width, rect, content)
			})
			var apart func(under widget.PreferredSizeLocateableWidget)
			apart = func(under widget.PreferredSizeLocateableWidget) {
				parent, ok := under.(interface {
					Children() []widget.PreferredSizeLocateableWidget
				})
				if !ok {
					return
				}
				if _, stop := under.(*trail); stop {
					return // looked at by itself
				}
				children := parent.Children()
				for index, each := range children {
					rect := each.GetWidget().Rect
					assert.True(t, rect.In(under.GetWidget().Rect) || rect.Empty(), "%d, poster %v: %v sticks out of %v", width, poster, rect, under.GetWidget().Rect)
					for _, other := range children[index+1:] {
						assert.True(t, rect.Intersect(other.GetWidget().Rect).Empty(), "%d, poster %v: %v on %v", width, poster, rect, other.GetWidget().Rect)
					}
					apart(each)
				}
			}
			apart(app.session.content)
			assert.False(t, app.session.beside.shows(), "it needs the room")
		}
	}
	app.show(onHome)
	tick(t, app, 1280, 820)
	assert.False(t, app.showsPicture())
}

func TestAPlanFromBeforeIsNamed(t *testing.T) {
	app := drawnPlan(t, settled)
	assert.True(t, shows(app.session.content, "1. A window with orange digits"))
	steps := app.board.Steps(app.session.drawnScope())
	next(t, app, fmt.Sprintf(`{"goal":"One reads the time","not_part_of_this":["An alarm"],"steps":[{"id":"%s","name":"The window","icon":"screen"},{"id":"%s","name":"Ticking","icon":"time"}]}`, steps[0].ID, steps[1].ID))
	press(t, app, app.session.content, "Have Claude name the steps")
	until(t, app, "the names", func() bool { return app.naming == nil })
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "2. Ticking"))
	assert.True(t, shows(app.session.content, "One reads the time"))
	assert.Nil(t, buttons(app.session.content)["Have Claude name the steps"])
	assert.Equal(t, "The digits follow the time", steps[1].Title)
	assert.Equal(t, planned, current(app))
}

func TestNamingThatFailsChangesNothing(t *testing.T) {
	app := drawnPlan(t, settled)
	next(t, app, `{"goal":"No steps","steps":[]}`)
	press(t, app, app.session.content, "Have Claude name the steps")
	until(t, app, "the end", func() bool { return app.naming == nil })
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "The steps were not named"))
	assert.NotNil(t, buttons(app.session.content)["Have Claude name the steps"])
	assert.Empty(t, app.board.Find(app.session.drawnScope()).Aim.Goal)
}

func TestThePlanOfWorkBegunIsLookedAt(t *testing.T) {
	app, _, _ := toPlan(t, works)
	does(t, app, "Agree and start", fine)
	until(t, app, "the check", rested(app))
	tick(t, app, 1280, 820)
	require.NotEqual(t, planned, current(app))
	assert.False(t, app.session.pictured)
	var found bool
	for _, each := range app.session.items(app.answer(app.session.current)) {
		if each.Name == "The plan as a picture" {
			found = true
			each.Run()
		}
	}
	require.True(t, found)
	tick(t, app, 1280, 820)
	assert.NotNil(t, trailIn(app.session.content))
	assert.Nil(t, buttons(app.session.content)["Have Claude name the steps"], "it was agreed to as it is")
	assert.Nil(t, buttons(app.session.foot)["Agree and start"])
	assert.True(t, app.escape())
	tick(t, app, 1280, 820)
	assert.Equal(t, onSession, app.page)
	assert.False(t, app.session.pictured)
}

func TestThePathIsDrawnOnce(t *testing.T) {
	app := drawnPlan(t, inShort)
	app.still = false
	app.session.draws(true, true)
	app.session.news.forget()
	app.session.draws(true, true)
	app.session.draws(true, false)
	made := trailIn(app.session.content)
	require.NotNil(t, made)
	assert.Less(t, made.share(), 1.0)
	made.came = time.Now().Add(-trailFor)
	assert.InDelta(t, 1.0, made.share(), 1e-9)
	app.still = true
	made.came = time.Now()
	assert.InDelta(t, 1.0, made.share(), 1e-9)
}

func TestThePictureOfAnIterationsPlan(t *testing.T) {
	app, _, _ := buildable(t, works)
	app.board.Told("one")
	app.drawnPlans = true
	app.openSpec("one")
	tick(t, app, 1280, 820)
	require.Equal(t, planned, app.specStage("one"))
	assert.NotNil(t, trailIn(app.session.content))
	assert.NotNil(t, buttons(app.session.foot)["Go on to building it"])
}

const halfDecided = `{"title":"Digital clock","work":{"meaning":"The clock shows digits.","goal":"At a glance","not_part_of_this":["An alarm"],"parts":[
	{"kind":"step","ref":"window","title":"A window with digits","name":"The window","icon":"screen"},
	{"kind":"step","ref":"follow","title":"The digits follow the time","name":"Keeping time","icon":"time"},
	{"kind":"question","title":"Which colour?","choices":["Orange"]},
	{"kind":"decision","title":"It ticks each second","choices":["Each minute"],"links":[{"to":"follow","kind":"comes_from","why":"w"}]},
	{"kind":"risk","title":"It may be slow"}]}}`

// lookAtPlan opens the picture by the More menu.
func lookAtPlan(t *testing.T, app *app) {
	t.Helper()
	items := app.session.specItems
	if !app.session.spec {
		items = func() []menu.Item { return app.session.items(app.answer(app.session.current)) }
	}
	for _, each := range items() {
		if each.Name == "The plan as a picture" {
			each.Run()
			tick(t, app, 1280, 820)
			require.True(t, app.showsPicture())
			return
		}
	}
	require.Fail(t, "no picture under More")
}

func TestAPlanIsSeenWhileDeciding(t *testing.T) {
	app, _ := atHome(t, halfDecided)
	writes(t, app, "Make it digital")
	if current(app) == agreeing {
		lookAtPlan(t, app)
		assert.True(t, app.escape())
		tick(t, app, 1280, 820)
		press(t, app, app.session.foot, "Yes, that's it")
	}
	require.Equal(t, deciding, current(app))
	require.True(t, shows(app.session.content, "Which colour?"))
	lookAtPlan(t, app)
	see := func(words string) { t.Helper(); assert.True(t, shows(app.session.content, words), words) }
	see("2 things left to decide")
	see("1 to decide")
	see("To decide: Which colour?") // belongs to no step
	see("It may be slow")
	assert.Nil(t, buttons(app.session.foot)["Agree and start"])
	press(t, app, app.session.content, "Poster")
	tick(t, app, 1280, 820)
	see("Left to decide")
	see("To decide: It ticks each second")
	press(t, app, app.session.content, "Journey")
	app.session.step(1)
	tick(t, app, 1280, 820)
	see("To decide: It ticks each second")

	assert.True(t, app.escape())
	tick(t, app, 1280, 820)
	assert.Equal(t, deciding, current(app))
	see("Which colour?")
	assert.False(t, shows(app.session.content, "To decide:"))
}

func TestTheRightThingIsAskedFromThePicture(t *testing.T) {
	app, _ := atHome(t, halfDecided)
	writes(t, app, "Make it digital")
	lookAtPlan(t, app)
	app.session.step(1)
	tick(t, app, 1280, 820)
	var first *widget.Button // the step's own; the other is under what goes for all
	walk(app.session.content, func(each widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		if button, ok := each.(*widget.Button); ok && first == nil && button.Text().Label == "Decide it" {
			first = button
		}
	})
	require.NotNil(t, first)
	first.Click()
	tick(t, app, 1280, 820)
	assert.False(t, app.showsPicture())
	require.NotNil(t, app.session.deciding(app.answer(app.session.current)))
	assert.Equal(t, "It ticks each second", app.session.deciding(app.answer(app.session.current)).Title)
}

func TestAnIterationsPlanIsSeenWhileDeciding(t *testing.T) {
	app, _, _ := buildable(t, works)
	app.board.AddTo("one", part.Part{ID: "first", Kind: part.Decision, Title: "First"}, part.Part{ID: "second", Kind: part.Decision, Title: "Second"})
	app.openSpec("one")
	tick(t, app, 1280, 820)
	require.Equal(t, deciding, app.specStage("one"))
	lookAtPlan(t, app)
	assert.True(t, shows(app.session.content, "To decide: Second"))
	app.session.looksBack = false
	app.session.askFirst("second")
	assert.Equal(t, "second", app.session.nextOpen().ID)
	assert.False(t, app.showsPicture())
	lookAtPlan(t, app)
	assert.True(t, app.escape())
	assert.False(t, app.showsPicture())
}
