package main

import (
	"bytes"
	stdimage "image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/picture"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/seek"
)

func drawnImage(t *testing.T, app *app, path string, width int, height int) {
	t.Helper()
	made := stdimage.NewRGBA(stdimage.Rect(0, 0, width, height))
	made.Set(0, 0, color.White)
	var out bytes.Buffer
	require.NoError(t, png.Encode(&out, made))
	require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, path), out.Bytes(), 0o600))
}

func TestAnImageIsShownInPlaceOfCode(t *testing.T) {
	app, folder := browsing(t, cause)
	drawnImage(t, app, "farm/cow.png", 32, 16)
	app.openFile("farm/cow.png", seek.Found{})
	page := app.browser
	read := func() bool { return page.image.image != nil }
	until(t, app, "the image", read)
	tick(t, app, 1280, 820)
	require.NoError(t, page.browser.Unread())
	assert.True(t, shows(page.header, "32 x 16 · "))
	assert.True(t, shows(page.footer, "Shown x16. Drag"), "enlarged by a whole number, and no more than that by itself")
	assert.False(t, page.view.GetWidget().Rect.Empty())
	assert.True(t, page.image.place().In(page.view.GetWidget().Rect))
	assert.Contains(t, buttons(page.header), "Ask…")
	assert.NotContains(t, buttons(page.header), "Spec from code…", "that is for code")
	_, along := page.material()
	assert.False(t, along, "only text goes along")
	page.view.Pick(0, 0)
	page.settle()
	assert.Equal(t, []string{"farm/cow.png", "All of the code"}, []string{page.places[0].File, page.places[1].Label()}, "there are no lines to pick")

	press(t, app, page.footer, "+")
	assert.True(t, shows(page.footer, "Shown x24."))
	press(t, app, page.footer, "−")
	press(t, app, page.footer, "−")
	assert.True(t, shows(page.footer, "Shown x12."))
	press(t, app, page.footer, "Fit")
	assert.True(t, shows(page.footer, "Shown x16."))

	was := page.image.image
	page.enter()
	assert.Same(t, was, page.image.image, "it is as it was")
	drawnImage(t, app, "farm/cow.png", 4000, 200)
	page.enter()
	until(t, app, "the new one", read)
	tick(t, app, 1280, 820)
	assert.True(t, shows(page.header, "4000 x 200 · "))
	assert.True(t, shows(page.footer, "%. Drag"), "a large one is made smaller")
	assert.True(t, page.image.place().In(page.view.GetWidget().Rect))

	page.askOwn(t, app, folder)
	app.show(onCode)
	app.openFile("farm/harvest.go", seek.Found{})
	assert.False(t, page.onImage())
	assert.Contains(t, page.view.Text(), "package harvest")
	assert.Nil(t, page.image.image)
	app.openFile("farm/cow.png", seek.Found{})
	page.open(question.Place{File: "farm/"})
	tick(t, app, 1280, 820)
	assert.False(t, page.onImage(), "a folder has none")
}

// askOwn asks something of what is on show.
func (page *codePage) askOwn(t *testing.T, app *app, folder string) {
	t.Helper()
	press(t, app, page.header, "Ask…")
	app.box.editor.SetText("What is it for?")
	app.box.submit()
	until(t, app, "the answer", answered(app))
	assert.Contains(t, contents(t, folder, "prompt"), "farm/cow.png")
}

func TestAnImageThatCantBeShownSaysWhy(t *testing.T) {
	app, _ := browsing(t, cause)
	page := app.browser
	write := func(path string, data []byte) {
		require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, path), data, 0o600))
	}
	write("text.png", []byte("no image"))
	app.browser.open(question.Place{File: "text.png"})
	tick(t, app, 1280, 820)
	assert.ErrorIs(t, page.browser.Unread(), picture.ErrKind)
	assert.False(t, page.onImage())
	write("cow.aseprite", []byte{0, 1})
	app.browser.open(question.Place{File: "cow.aseprite"})
	assert.ErrorIs(t, page.browser.Unread(), picture.ErrAseprite)

	// One whose end is missing says what it is, and is found out when it is read.
	drawnImage(t, app, "cut.png", 300, 300)
	whole, err := os.ReadFile(filepath.Join(app.project.Folder, "cut.png"))
	require.NoError(t, err)
	write("cut.png", whole[:len(whole)-40])
	app.browser.open(question.Place{File: "cut.png"})
	until(t, app, "it is read", func() bool { return page.image.loading == nil })
	tick(t, app, 1280, 820)
	assert.ErrorIs(t, page.image.problem, picture.ErrKind)
	assert.Empty(t, buttons(page.footer))
}

func TestZoomingKeepsThePlaceUnderTheMouse(t *testing.T) {
	app := newTestApp(t)
	rect := stdimage.Rect(100, 50, 700, 450)
	view := newImageView(app, func() stdimage.Rectangle { return rect })
	folder := t.TempDir()
	app.project.Folder = folder
	drawnImage(t, app, "map.png", 100, 100)
	view.open(folder, "map.png")
	require.Eventually(t, view.poll, 5e9, 1e6)
	assert.InDelta(t, 3, view.size(), 0)
	mouse := stdimage.Pt(460, 200)
	under := func() [2]float64 {
		corner := view.place().Min
		return [2]float64{float64(mouse.X-corner.X) / view.size(), float64(mouse.Y-corner.Y) / view.size()}
	}
	before := under()
	for _, steps := range []int{1, 2, -1, -3, 4} {
		view.zoom(steps, mouse)
		after := under()
		assert.InDelta(t, before[0], after[0], 1.1/view.size()+0.01, "%v", steps)
		assert.InDelta(t, before[1], after[1], 1.1/view.size()+0.01, "%v", steps)
	}
	view.move(1e6, -1e6)
	assert.Equal(t, [2]float64{100, 0}, view.middle, "it is never lost from sight")
	view.zoom(100, mouse)
	assert.InDelta(t, zooms[len(zooms)-1], view.size(), 0)
	view.fit()
	assert.InDelta(t, 3, view.size(), 0)
}
