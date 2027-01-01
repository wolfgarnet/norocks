package main

import (
	"fmt"
	stdimage "image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/seek"
)

// withSheet puts an image of frames of 16 by 24 beside each other in the project, and opens it.
func withSheet(t *testing.T, app *app, names []string, meta string) *codePage {
	t.Helper()
	drawnImage(t, app, "cow.png", 16*len(names), 24)
	var frames []string
	for index, each := range names {
		frames = append(frames, fmt.Sprintf(`%q:{"frame":{"x":%d,"y":0,"w":16,"h":24},"duration":100}`, each, index*16))
	}
	text := `{"frames":{` + strings.Join(frames, ",") + `},"meta":{` + meta + `}}`
	require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, "cow.json"), []byte(text), 0o600))
	app.openFile("cow.png", seek.Found{})
	until(t, app, "the image", func() bool { return app.browser.image.image != nil })
	tick(t, app, 1280, 820)
	return app.browser
}

var cowNames = []string{"a", "b", "c", "d", "e"}

const cowMoves = `"frameTags":[{"name":"stand","from":0,"to":0},{"name":"walk","from":1,"to":3}]`

func TestAnAnimationIsPlayed(t *testing.T) {
	app, _ := browsing(t, cause)
	page := withSheet(t, app, cowNames, cowMoves)
	player := &page.image.player
	assert.True(t, shows(page.header, "5 frames, 2 animations"))
	assert.Equal(t, "walk", player.now().Name, "the first that moves")
	assert.False(t, player.playing, "the user wants nothing to move by itself")
	assert.True(t, shows(page.footer, "Frame 1 of 3, 100 ms"))

	press(t, app, page.footer, "Play")
	assert.True(t, player.playing)
	player.stopAt(0)
	player.playing = true
	for _, each := range []struct {
		passed time.Duration
		step   int
	}{{99, 0}, {1, 1}, {100, 2}, {150, 0}, {50, 1}, {250, 0}} {
		player.advance(each.passed * time.Millisecond)
		assert.Equal(t, each.step, player.step, "%v", each)
	}
	player.stopAt(0)
	player.playing, player.slow = true, true
	player.advance(150 * time.Millisecond)
	assert.Zero(t, player.step)
	player.advance(50 * time.Millisecond)
	assert.Equal(t, 1, player.step)
	player.tick(time.Unix(1000, 0))
	player.tick(time.Unix(9000, 0))
	assert.Equal(t, 2, player.step, "it goes on where it was when the window stood still")

	press(t, app, page.footer, "‹")
	assert.False(t, player.playing)
	now := player.step
	press(t, app, page.footer, "›")
	press(t, app, page.footer, "›")
	press(t, app, page.footer, "›")
	assert.Equal(t, now, player.step, "round")

	press(t, app, page.header, "stand")
	assert.Nil(t, buttons(page.footer)["Play"], "one frame doesn't play")
	press(t, app, page.header, "The whole image")
	assert.Nil(t, player.now())
	corner, size := page.image.place().Min, page.image.size()
	at := func(frame int) stdimage.Point {
		return corner.Add(stdimage.Pt(int((float64(frame)*16+8)*size), int(12*size)))
	}
	assert.False(t, page.image.press(at(4)), "it is in no animation")
	assert.True(t, page.image.press(at(2)))
	tick(t, app, 1280, 820)
	assert.Equal(t, []int{1, 1}, []int{player.move, player.step})
	assert.NotNil(t, buttons(page.footer)["Play"], "the buttons follow")

	app.still = false
	press(t, app, page.header, "walk")
	assert.True(t, player.playing, "it plays by itself")
	app.openFile("farm/harvest.go", seek.Found{})
	tick(t, app, 1280, 820)
	assert.Nil(t, player.sheet)
	app.openFile("cow.png", seek.Found{})
	until(t, app, "the image", func() bool { return page.image.image != nil })
	assert.True(t, player.playing)
}

func TestTheFramesUnderAnAnimation(t *testing.T) {
	app, _ := browsing(t, cause)
	page := withSheet(t, app, strings.Split(strings.Repeat("x", 40), ""), "")
	// Forty of one name are one: an object has each name once.
	assert.NotNil(t, page.image.player.sheet)
	var names []string
	for index := range 40 {
		names = append(names, fmt.Sprint("cow ", index))
	}
	page = withSheet(t, app, names, "")
	until(t, app, "the new ones", func() bool { return page.image.image != nil && page.image.player.plays() })
	player := &page.image.player
	rect := page.image.over()
	strip := player.strip(rect)
	require.False(t, strip.Empty())
	assert.True(t, page.image.place().Intersect(strip).Empty(), "the animation is over them")
	for step := range 40 {
		player.stopAt(step)
		first, places := player.thumbs(strip)
		assert.True(t, step >= first && step < first+len(places), "the one on show is among them")
		for _, each := range places {
			assert.True(t, each.In(strip))
		}
	}
	first, places := player.thumbs(strip)
	require.True(t, player.pressStrip(strip, places[2].Min.Add(stdimage.Pt(3, 3))))
	assert.Equal(t, first+2, player.step)
	assert.False(t, player.pressStrip(strip, strip.Min))
	assert.True(t, player.strip(stdimage.Rect(0, 0, 300, 100)).Empty(), "no room")
}

func TestLayersAreLeftOut(t *testing.T) {
	app, _ := browsing(t, cause)
	page := withSheet(t, app, []string{"cow:legs:0", "cow:legs:1", "cow:head:0", "cow:head:1"}, `"layers":[{"name":"legs"},{"name":"head"}],"frameTags":[{"name":"walk","from":0,"to":1}]`)
	assert.True(t, shows(page.header, "4 frames, 1 animation in 2 layers"))
	assert.NotNil(t, buttons(page.header)["Layers ▼"])
	page.image.player.hidden[1] = true
	tick(t, app, 1280, 820)
}

func TestManyAnimationsAreInAMenuAndWrongOnesSaid(t *testing.T) {
	app, _ := browsing(t, cause)
	var tags []string
	for index := range movesMost + 1 {
		tags = append(tags, fmt.Sprintf(`{"name":"way %d","from":0,"to":1}`, index))
	}
	page := withSheet(t, app, cowNames, `"frameTags":[`+strings.Join(tags, ",")+`]`)
	assert.NotNil(t, buttons(page.header)["way 0 ▼"])
	assert.Nil(t, buttons(page.header)["way 1"])
	page = withSheet(t, app, cowNames, `"frameTags":[{"name":"far","from":0,"to":90}]`)
	until(t, app, "it is wrong", func() bool { return page.image.wrong != nil })
	tick(t, app, 1280, 820)
	assert.True(t, shows(page.header, `Its frames can't be shown: in cow.json, the animation "far" has frames that aren't there.`))
	assert.NotNil(t, page.image.image, "the image is there still")
}

// TestPlayingMovesNothingElse: what is said of each frame is not to push the image about.
func TestPlayingMovesNothingElse(t *testing.T) {
	app, _ := browsing(t, cause)
	page := withSheet(t, app, cowNames, cowMoves)
	for _, width := range []int{820, 1000, 1280} {
		for height := 520; height < 900; height += 40 {
			screen := ebiten.NewImage(width, height)
			var was stdimage.Rectangle
			for round := range 20 {
				page.image.player.stopAt(round % 3)
				app.window.Layout(width, height)
				require.NoError(t, app.window.Update())
				app.window.Draw(screen)
				if round == 8 {
					was = page.image.place()
				}
				if round > 8 {
					assert.Equal(t, was, page.image.place(), "%d x %d", width, height)
				}
			}
			screen.Deallocate()
		}
	}
}
