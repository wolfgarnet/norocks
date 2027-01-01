package main

import (
	"fmt"
	stdimage "image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/picture"
)

// atGallery is the page of images of a project with some.
func atGallery(t *testing.T) *app {
	t.Helper()
	app, _ := browsing(t, cause)
	cowDrawn(t, app)
	require.NoError(t, os.MkdirAll(filepath.Join(app.project.Folder, "art", "fields"), 0o700))
	for index := range 30 {
		drawnImage(t, app, fmt.Sprintf("art/fields/a-field-with-a-long-name-%02d.png", index), 600, 300)
	}
	for path, text := range map[string]string{"art/pig.aseprite": "x", "art/broken.png": "x", "cow.aseprite": "x"} {
		require.NoError(t, os.WriteFile(filepath.Join(app.project.Folder, filepath.FromSlash(path)), []byte(text), 0o600))
	}
	app.gallery.open()
	until(t, app, "the images", func() bool { return app.shelf.loading == nil })
	tick(t, app, 1280, 820)
	return app
}

func searches(t *testing.T, app *app, text string) {
	t.Helper()
	app.gallery.find.SetText(text)
	tick(t, app, 1280, 820)
}

func TestAllImagesAreAPage(t *testing.T) {
	app := atGallery(t)
	shown := app.gallery
	assert.True(t, app.dialogOpen())
	assert.Equal(t, "33 images", shown.count.Label)
	for _, words := range []string{"Not in a folder · 1", "art · 2", "art/fields · 30", "80 x 24 · 5 frames", "pig.aseprite", "Aseprite's own files aren't read", "broken.png", "It isn't an image"} {
		assert.True(t, shows(shown.body, words), words)
	}
	assert.False(t, shows(shown.body, "cow.aseprite"), "what is exported from it is there")
	require.Len(t, imagesIn(shown.body), 1+folderShown, "those that can't be shown say so")
	for _, each := range imagesIn(shown.body) {
		rect := each.GetWidget().Rect
		assert.GreaterOrEqual(t, rect.Dx(), tileWide)
		assert.True(t, rect.Min.X >= shown.scroll.GetWidget().Rect.Min.X && rect.Max.X <= shown.scroll.GetWidget().Rect.Max.X)
	}
	press(t, app, shown.body, "Show the other 6")
	assert.Len(t, imagesIn(shown.body), 31)
}

func TestImagesAreSearched(t *testing.T) {
	app := atGallery(t)
	shown := app.gallery
	searches(t, app, "fields 07")
	assert.Equal(t, "1 found in 33 images", shown.count.Label)
	assert.Len(t, imagesIn(shown.body), 1)
	searches(t, app, "stand")
	images := imagesIn(shown.body)
	require.Len(t, images, 1)
	assert.Equal(t, "stand", images[0].seen.move.Name, "the animation that was looked for")
	assert.True(t, shows(shown.body, "cow · stand"))
	searches(t, app, "horse")
	assert.Equal(t, "0 found in 33 images", shown.count.Label)
	searches(t, app, "stand")
	app.openImage(part.Spot{File: "cow.png", Shows: "stand"})
	assert.False(t, shown.isOpen())
	until(t, app, "the image", func() bool { return app.browser.image.image != nil })
	assert.Equal(t, "stand", app.browser.image.player.now().Name)
	shown.open()
	assert.Equal(t, "stand", shown.find.GetText(), "one goes on where one was")
	app.useFolder("")
	assert.NotContains(t, named(app.moreItems()), galleryName+"…")
}

func TestManyImagesAreKeptSmall(t *testing.T) {
	app := atGallery(t)
	searches(t, app, "fields 01")
	seen := imagesIn(app.gallery.body)[0].seen
	require.Eventually(t, func() bool { return app.held(seen) != nil }, 5*time.Second, time.Millisecond)
	assert.Equal(t, stdimage.Pt(400, 200), app.held(seen).image.Bounds().Size())
	assert.Equal(t, 400*200, app.held(seen).pixels)
	searches(t, app, "cow.png")
	seen = imagesIn(app.gallery.body)[0].seen
	require.Eventually(t, func() bool { return app.held(seen) != nil }, 5*time.Second, time.Millisecond)
	assert.Len(t, app.held(seen).cuts, 5, "one with frames is whole")
}

func TestImagesAreLookedAtAgainWhenTheyChange(t *testing.T) {
	app := atGallery(t)
	before := app.shelf.images
	drawnImage(t, app, "cow.png", 160, 24)
	require.NoError(t, os.Remove(filepath.Join(app.project.Folder, "cow.json")))
	after := shelve(app.project.Folder, before)
	require.Len(t, after.images, len(before))
	assert.Equal(t, 160, after.images[0].about.Width)
	assert.Nil(t, after.images[0].sheet)
}

func TestAComponentHasItsImages(t *testing.T) {
	app, made := atComponents(t)
	pay := made.Components[1]
	pay.Tell(guide.Plain, &guide.Telling{Text: "It is told."})
	app.components.goTo(2)
	tick(t, app, 1280, 820)
	assert.False(t, shows(app.components.body, "Its images"))
	for index := range 8 {
		drawnImage(t, app, fmt.Sprintf("coin%d.png", index), 16, 16)
		pay.Places = append(pay.Places, fmt.Sprintf("coin%d.png", index))
	}
	drawnImage(t, app, "other.png", 16, 16)
	app.components.open()
	until(t, app, "the files", func() bool { return app.components.loading == nil && app.shelf.loading == nil })
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.components.body, "Its images · 8"))
	assert.Len(t, imagesIn(app.components.body), componentShown)
	press(t, app, app.components.body, "Show the other 2")
	assert.Len(t, imagesIn(app.components.body), 8)
	press(t, app, app.components.body, "All the project's images…")
	assert.True(t, app.gallery.isOpen())
	assert.False(t, app.components.isOpen())
}

func TestWhichFilesArePictured(t *testing.T) {
	assert.Equal(t, []string{"z.png", "a/b.GIF", "a/c.ase", "a/b/a.jpg"}, pictured([]string{"a/b/a.jpg", "a/c.ase", "a/b.GIF", "a/b.aseprite", "main.go", "z.png"}))
	assert.Nil(t, sighted{}.moving())
	assert.Nil(t, sighted{sheet: &picture.Sheet{}}.moving())
}
