package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/diff"

	"github.com/wolfgarnet/norocks/build"
)

func TestReadingWhatChanged(t *testing.T) {
	app, source, _ := buildable(t, works)
	made := &build.Build{Source: source, Folder: source, Base: "HEAD"}
	write := func(path string, text string) {
		t.Helper()
		path = filepath.Join(source, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	}
	write("main.go", "package main\n\nfunc main() {}\n")
	write("clock/face.go", "package clock\n")
	write("clock/face.png", "a\x00b")
	app.showChanges(made)
	shown := app.changesShown
	until(t, app, "the files", func() bool { return shown.browser.Shown() != "" })
	for name, size := range map[string][2]int{"usual": {1280, 820}, "narrow": {820, 600}} {
		t.Run(name, func(t *testing.T) {
			tick(t, app, size[0], size[1])
			assert.Greater(t, shown.browser.View.GetWidget().Rect.Dy(), size[1]/4, "the code has room")
			assert.True(t, shown.panel.GetWidget().Rect.In(app.window.Bounds()))
		})
	}
	assert.True(t, app.dialogOpen())
	assert.True(t, shows(shown.panel, "What changed · 3 files"))
	assert.True(t, shows(shown.panel, "Your own changes in the folder"))
	assert.Equal(t, "main.go", shown.browser.Shown())
	assert.Equal(t, "package main\n", shown.browser.View.TextOn(diff.Old))

	assert.True(t, shown.browser.Show("clock/face.go"))
	assert.Empty(t, shown.browser.View.TextOn(diff.Old), "git doesn't know it")
	assert.False(t, shown.browser.Show("clock/face.png"))
	assert.ErrorIs(t, shown.browser.Unread(), build.ErrBinary)

	tick(t, app, 1280, 820) // the panel is another in another size
	press(t, app, shown.panel, "Side by side")
	assert.True(t, shown.browser.View.Split())
	press(t, app, shown.panel, "Next change")
	app.zoomTo(true, 1.2)
	app.switchTheme()
	tick(t, app, 1280, 820)
	assert.True(t, shown.browser.View.Split(), "as it was before")
	press(t, app, shown.panel, "Close")
	assert.False(t, shown.isOpen())
	assert.False(t, app.dialogOpen())

	made.Folder = filepath.Join(source, "none")
	app.showChanges(made)
	assert.False(t, shown.isOpen(), "it says why instead")
}
