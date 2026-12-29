package main

import (
	"os"
	"path/filepath"
	"testing"

	stdimage "image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe"
)

func TestAnotherFolderMayBeAnotherApp(t *testing.T) {
	app := begun(t)
	first, second := t.TempDir(), t.TempDir()
	app.moveTo(first)
	assert.False(t, app.forms.IsOpen(), "it had none yet")
	before := app.project.ID
	app.moveTo(second)
	require.True(t, app.forms.IsOpen())
	assert.Equal(t, first, app.project.Folder, "nothing is changed before the answer")
	app.forms.Key(ebiten.KeyEscape, pixframe.Modifiers{})
	assert.Equal(t, first, app.project.Folder)

	app.moveTo(second)
	require.True(t, app.forms.Submit())
	assert.NotEqual(t, before, app.project.ID)
	assert.Equal(t, second, app.project.Folder)
	assert.Empty(t, app.board.Parts)
	app.moveTo(first)
	assert.False(t, app.forms.IsOpen(), "a project with nothing in it can just be moved")
	app.open(before)
	assert.Equal(t, first, app.project.Folder)
	assert.NotEmpty(t, app.board.Parts)

	app.moveTo(second)
	require.True(t, app.forms.IsOpen())
	app.forms.OpenList()
	require.True(t, app.forms.ListOpen())
	app.forms.Key(ebiten.KeyArrowDown, pixframe.Modifiers{})
	app.forms.Key(ebiten.KeyEnter, pixframe.Modifiers{})
	require.Equal(t, movedApp, app.forms.Text(0))
	require.True(t, app.forms.Submit())
	assert.Equal(t, before, app.project.ID)
	assert.Equal(t, second, app.project.Folder)
	assert.NotEmpty(t, app.board.Parts)
}

func TestTheProjectIsNamedAtTheTop(t *testing.T) {
	app := begun(t)
	app.show(onHome)
	press(t, app, app.home.head, "Two clocks ▼")
	items := app.popup.Items()
	require.NotEmpty(t, items)
	before := app.project.ID
	for _, each := range items {
		if each.Name == "New project" {
			each.Run()
		}
	}
	assert.NotEqual(t, before, app.project.ID)
	assert.Contains(t, app.projectItems()[0].Name, "Two clocks")
}

func TestTheTopFitsANarrowWindow(t *testing.T) {
	app, _, _ := reviewable(t)
	app.showReview("one")
	for range 5 {
		tick(t, app, 820, 600)
	}
	walk(app.strip, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
		rect := child.GetWidget().Rect
		assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
	})
}

func TestTwoProjectsOnOneFolderAreToldApart(t *testing.T) {
	app := begun(t)
	folder := filepath.Join(t.TempDir(), "pixels")
	require.NoError(t, os.MkdirAll(folder, 0o700))
	app.project.Folder = folder
	assert.Equal(t, "pixels", app.project.Name())
	assert.Contains(t, app.specText(), "# Two clocks", "the spec keeps its title")
	require.True(t, app.newProject())
	app.project.Folder = folder
	assert.Contains(t, app.openItems()[0].Name, "pixels  ·  Two clocks")
	app.project.Folder = ""
	assert.NotContains(t, app.openItems()[0].Name, "Two clocks", "one name says it")
}
