package main

import (
	stdimage "image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/seek"
)

// cowDrawn puts an image of five frames with its sheet in the project.
func cowDrawn(t *testing.T, app *app) {
	t.Helper()
	drawnImage(t, app, "cow.png", 80, 24)
	var frames []string
	for index, each := range cowNames {
		frames = append(frames, `"`+each+`":{"frame":{"x":`+[]string{"0", "16", "32", "48", "64"}[index]+`,"y":0,"w":16,"h":24},"duration":100}`)
	}
	require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, "cow.json"), []byte(`{"frames":{`+strings.Join(frames, ",")+`},"meta":{`+cowMoves+`}}`), 0o600))
}

func imagesIn(under widget.PreferredSizeLocateableWidget) []*shownImage {
	var found []*shownImage
	walk(under, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		if each, ok := child.(*shownImage); ok {
			found = append(found, each)
		}
	})
	return found
}

func TestAnImageIsFoundByItsName(t *testing.T) {
	app, _ := browsing(t, cause)
	cowDrawn(t, app)
	sight := func(shows string) sighted {
		return app.sight(app.project.Folder, part.Spot{File: "cow.png", Shows: shows, Note: "x"})
	}
	assert.Equal(t, stdimage.Pt(80, 24), sight("").extent(), "all of it")
	assert.Len(t, sight("Walk").move.Steps, 3)
	assert.Equal(t, stdimage.Pt(16, 24), sight("walk").extent())
	assert.Equal(t, []int{4}, framesOfMove(sight("e")), "a frame by itself")
	assert.Equal(t, "There is no “fly” in cow.png", sight("fly").gone)
	assert.Contains(t, app.sight(app.project.Folder, part.Spot{File: "pig.png"}).gone, "pig.png isn't there")
	assert.Contains(t, app.sight(app.project.Folder, part.Spot{File: "../cow.png"}).gone, "isn't there", "nothing outside the folder")
	assert.False(t, app.excerpt("", part.Spot{File: "cow.png", Shows: "walk"}).gone)
	assert.True(t, app.excerpt("", part.Spot{File: "cow.png", Shows: "fly"}).gone)
	require.NoError(t, os.Remove(filepath.Join(app.project.Folder, "cow.json")))
	assert.NotEmpty(t, sight("walk").gone, "it is looked at again when its sheet has changed")
}

func framesOfMove(seen sighted) []int {
	var made []int
	for _, each := range seen.move.Steps {
		made = append(made, each.Frames...)
	}
	return made
}

func TestImagesAreShownWithTheirWords(t *testing.T) {
	app, _ := browsing(t, cause)
	cowDrawn(t, app)
	spots := []part.Spot{
		{File: "cow.png", Shows: "walk", Note: "It walks."}, {File: "farm/harvest.go", First: 9, Text: "\t\ttotal += each", Note: "It adds."},
		{File: "cow.png", Note: "All of it."}, {File: "cow.png", Shows: "fly", Note: "It would fly."},
	}
	for _, width := range []int{900, 420, 200} {
		onto := app.column(8, app.kit.InsetsSimple(0))
		app.addCode(onto, "", "A cow", spots, &slot{width: width})
		_, high := onto.PreferredSize()
		within, screen := stdimage.Rect(0, 0, width, high), ebiten.NewImage(width, max(1, high))
		for range 4 {
			onto.SetLocation(within)
			onto.Render(screen)
		}
		images := imagesIn(onto)
		require.Len(t, images, 2)
		for _, each := range images {
			rect := each.GetWidget().Rect
			assert.True(t, rect.In(within), "%v in %v", rect, within)
			assert.Greater(t, rect.Dx(), 100)
		}
		for _, words := range []string{"It walks.", "All of it.", "There is no “fly” in cow.png", "It would fly."} {
			assert.True(t, shows(onto, words), "%s, %d wide", words, width)
		}
		assert.Len(t, snippets(onto), 1, "the code is beside them still")
		assert.Contains(t, buttons(onto), "Show it in the code", "that is of the code alone")
	}
	app.useFolder("")
	onto := app.column(8, app.kit.InsetsSimple(0))
	app.addCode(onto, "", "A cow", spots, &slot{width: 400})
	assert.Empty(t, onto.Children())
}

func TestAnImagePlaysUnderTheMouse(t *testing.T) {
	app, _ := browsing(t, cause)
	cowDrawn(t, app)
	app.still = false
	made := app.newShownImage(app.sight(app.project.Folder, part.Spot{File: "cow.png", Shows: "walk"}), 200, 100)
	now := time.Now()
	made.follow(true, now)
	made.follow(true, now.Add(150*time.Millisecond))
	assert.Equal(t, 1, made.player.step)
	made.follow(false, now.Add(160*time.Millisecond))
	assert.Zero(t, made.player.step)
	app.still = true
	made.follow(true, now)
	made.follow(true, now.Add(150*time.Millisecond))
	assert.Zero(t, made.player.step, "the user wants nothing to move")
}

func TestImagesAreLetGoOf(t *testing.T) {
	app, _ := browsing(t, cause)
	cowDrawn(t, app)
	seen := app.sight(app.project.Folder, part.Spot{File: "cow.png"})
	require.Eventually(t, func() bool { return app.held(seen) != nil }, 5*time.Second, time.Millisecond)
	assert.Len(t, app.held(seen).cuts, 5)
	app.makeRoom(heldMost)
	assert.Len(t, app.images, 1, "it is on show")
	for _, each := range app.images {
		each.used = time.Now().Add(-time.Minute)
	}
	app.makeRoom(heldMost)
	assert.Empty(t, app.images)
	require.Eventually(t, func() bool { return app.held(seen) != nil }, 5*time.Second, time.Millisecond, "it is read again")
}

func TestAnImageIsOpenedWhereItWasShown(t *testing.T) {
	app, made := atComponents(t)
	cowDrawn(t, app)
	pay := made.Components[1]
	pay.Code = []part.Spot{{File: "cow.png", Shows: "stand", Note: "It pays."}, {File: "pay.go", First: 3, Text: "func pay() {}", Note: "Here."}}
	pay.Tell(guide.Plain, &guide.Telling{Text: "It is told."})
	app.components.goTo(2)
	tick(t, app, 1280, 820)
	assert.Len(t, imagesIn(app.components.body), 1)
	press(t, app, app.components.body, "stand · cow.png")
	assert.False(t, app.components.isOpen())
	assert.Equal(t, onCode, app.page)
	image := app.browser.image
	until(t, app, "the image", func() bool { return image.image != nil })
	assert.Equal(t, "stand", image.player.now().Name)
	app.openImage(part.Spot{File: "cow.png", Shows: "c"})
	assert.Equal(t, []int{1, 1}, []int{image.player.move, image.player.step}, "the animation its frame is in")
	app.openFile("pay.go", seek.Found{})
	app.openFile("cow.png", seek.Found{})
	until(t, app, "the image", func() bool { return image.image != nil })
	assert.Equal(t, "walk", image.player.now().Name, "nothing is sought any more")
}

const cowShown = `{"code":[{"file":"cow.png","first_line":0,"text":"","shows":"walk","note":"It walks."},{"file":"pay.go","first_line":3,"text":"func pay() {}","note":"No image."}]}`

func TestSomethingIsShownWithItsImages(t *testing.T) {
	app, made := atComponents(t)
	pay := made.Components[1]
	pay.Tell(guide.Plain, &guide.Telling{Text: "It is told."})
	until(t, app, "the list", func() bool { app.imagesThere(); return app.imageFiles.loading == nil })
	assert.NotContains(t, named(app.components.wayItems(made, pay)), "With its images", "the project has none")
	cowDrawn(t, app)
	app.imageFiles.when = time.Time{}
	until(t, app, "the images", func() bool { return len(app.imagesThere()) == 1 })
	app.components.goTo(2)
	folder := next(t, app, cowShown)
	pickItem(t, app.components.wayItems(made, pay), "With its images")
	until(t, app, "it is shown", foundAll(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "prompt"), "<images>\ncow.png\n</images>")
	require.Len(t, pay.Pictures, 1)
	assert.Len(t, pay.Pictures[0].Code, 1, "images only")
	assert.Len(t, imagesIn(app.components.body), 1)
}

func TestASectionIsShownWithImagesBesideItsCode(t *testing.T) {
	app, _ := atComponents(t)
	cowDrawn(t, app)
	app.components.close()
	app.imageFiles.when = time.Time{}
	until(t, app, "the images", func() bool { return len(app.imagesThere()) == 1 })
	code := part.Spot{File: "pay.go", First: 3, Text: "func pay() {}", Note: "Here."}
	app.project.Answers = append(app.project.Answers, &question.Answer{ID: "said", Title: "Cows", Asked: app.now(), Turns: []question.Turn{{Asked: "How?", Sections: []question.Section{{Title: "They walk", Body: "On legs.", Code: []part.Spot{code}}}}}})
	section := &app.project.Answers[len(app.project.Answers)-1].Turns[0].Sections[0]
	key := sectionTopic("said", []int{0, 0})
	assert.False(t, app.canShowCode(key), "it has that")
	require.True(t, app.canShowImages(key))
	next(t, app, cowShown)
	app.showImages(key)
	until(t, app, "it is shown", func() bool { return len(app.draws) == 0 })
	require.Len(t, section.Code, 2, app.undrawn)
	assert.Equal(t, []string{"pay.go", "cow.png"}, []string{section.Code[0].File, section.Code[1].File})
	assert.False(t, app.canShowImages(key))
}

func TestImagesAreAskedForByTheirNames(t *testing.T) {
	request := prompt.ShowImages(prompt.Drawable{Title: "Cows"}, []string{"a.png", "b.gif"}, "/there")
	assert.Contains(t, request.Prompt, "<images>\na.png\nb.gif\n</images>")
	assert.NotContains(t, request.Prompt, "Show this in the code.")
}
