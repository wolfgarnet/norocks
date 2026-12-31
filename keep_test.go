package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	stdimage "image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
)

// accepted is an app whose built work was accepted, built in a copy or in
// the application's folder.
func accepted(t *testing.T, copied bool) (*app, *build.Build) {
	t.Helper()
	app, source, _ := buildable(t, works)
	if !copied {
		require.NoError(t, os.WriteFile(filepath.Join(source, "main.go"), []byte("package main // mine\n"), 0o600))
	}
	app.board.AddTo(part.Listed, part.Part{ID: "two", Kind: part.Iteration, Title: "Two clocks", State: part.Accepted})
	app.showBuild("one")
	app.startBuild("one", copied)
	until(t, app, "the build", ended(app))
	made := app.build("one")
	app.approve(made, nil)
	require.NotNil(t, app.window.Asking(), "it wasn't checked")
	app.window.Answer(true)
	require.True(t, app.approved(made))
	tick(t, app, 1280, 820)
	return app, made
}

func gitSays(t *testing.T, folder string, arguments ...string) string {
	t.Helper()
	output, err := exec.Command("git", append([]string{"-C", folder}, arguments...)...).CombinedOutput()
	require.NoError(t, err, string(output))
	return strings.TrimSpace(string(output))
}

func still(app *app) func() bool { return func() bool { return app.keeping.doing == nil } }

func TestKeepingTheWork(t *testing.T) {
	app, made := accepted(t, true)
	source := made.Source
	far := filepath.Join(t.TempDir(), "far.git")
	gitSays(t, source, "init", "--quiet", "--bare", far)
	gitSays(t, source, "remote", "add", "origin", far)
	app.showReview("one")
	press(t, app, app.specify.heading, "Keep it")
	require.True(t, app.page == onKeep)
	assert.Equal(t, "Show the time\n\n- A window with digits", app.keeping.message.GetText())
	assert.Nil(t, buttons(app.keeping.cards)["Merge into "+made.Into+"…"], "there is nothing to merge yet")
	assert.NotNil(t, buttons(app.keeping.cards)[".env · new"], "left out")
	app.keeping.message.SetText("Show the time\n\nIn digits")
	press(t, app, app.keeping.cards, "Commit 2 files and the spec")
	require.Nil(t, app.window.Asking())
	until(t, app, "the commit", still(app))
	tick(t, app, 1280, 820)
	require.Empty(t, app.keeping.trouble)
	assert.Equal(t, "Show the time\n\nIn digits", gitSays(t, made.Folder, "log", "-1", "--format=%B"))
	assert.Equal(t, "clock.go\n"+app.specPath()+"\ngo.mod", gitSays(t, made.Folder, "show", "--format=", "--name-only"))
	assert.False(t, kept(made), "it is in no one's way yet")
	assert.NoFileExists(t, filepath.Join(source, "clock.go"))

	press(t, app, app.keeping.cards, "Merge into "+made.Into+"…")
	require.NotNil(t, app.window.Asking())
	assert.NoFileExists(t, filepath.Join(source, "clock.go"), "not before the yes")
	app.window.Answer(true)
	until(t, app, "the merge", still(app))
	tick(t, app, 1280, 820)
	require.Empty(t, app.keeping.trouble)
	assert.FileExists(t, filepath.Join(source, "clock.go"))
	assert.True(t, kept(made))
	assert.True(t, app.specWritten(), "the spec came along")
	assert.Equal(t, []string{"one"}, app.toldIn("two").Built)
	assert.Empty(t, gitSays(t, far, "for-each-ref"), "nothing is pushed by the rest")

	press(t, app, app.keeping.cards, "Push "+made.Into+" to origin…")
	require.NotNil(t, app.window.Asking())
	assert.Contains(t, app.window.Asking().Text, far)
	assert.Contains(t, app.window.Asking().Text, "Show the time")
	app.window.Answer(true)
	until(t, app, "the push", still(app))
	tick(t, app, 1280, 820)
	require.Empty(t, app.keeping.trouble)
	assert.Contains(t, gitSays(t, far, "for-each-ref"), "refs/heads/"+made.Into)

	// What was left out is only in the copy, so it stays.
	press(t, app, app.keeping.cards, "Remove the copy…")
	app.window.Answer(true)
	until(t, app, "the refusal", still(app))
	assert.NotEmpty(t, app.keeping.trouble)
	assert.FileExists(t, filepath.Join(made.Folder, ".env"))
	require.NoError(t, os.Remove(filepath.Join(made.Folder, ".env")))
	tick(t, app, 1280, 820)
	press(t, app, app.keeping.cards, "Remove the copy…")
	app.window.Answer(true)
	until(t, app, "the removal", still(app))
	require.Empty(t, app.keeping.trouble)
	assert.NoDirExists(t, made.Tree)
	assert.NotEmpty(t, app.canBuild("one"))
	assert.NotEmpty(t, made.Last)
	for name, on := range map[string]struct {
		show func()
		in   *widget.Container
	}{
		"kept":   {func() { app.showKeep("one") }, app.keeping.cards},
		"built":  {func() { app.showBuild("one") }, app.works.footer},
		"review": {func() { app.showReview("one") }, app.specify.heading},
	} {
		on.show()
		tick(t, app, 1280, 820)
		press(t, app, on.in, "What changed")
		window := app.changesShown
		require.True(t, window.isOpen(), name)
		until(t, app, "the files", func() bool { return window.browser.Shown() != "" })
		tick(t, app, 1280, 820)
		assert.True(t, shows(window.panel, "As the work was when its copy was removed"))
		assert.True(t, window.browser.Show("clock.go"))
		assert.Contains(t, window.browser.View.Text(), "package clock")
		window.close()
	}
	app.board.Add(part.Part{ID: "clock", Kind: part.Note, Title: "A clock", Scope: part.Review("one"), Code: []part.Spot{{File: "clock.go", First: 1, Text: "package clock", Note: "It is bare."}}})
	require.NoError(t, os.WriteFile(filepath.Join(source, "clock.go"), []byte("package later\n"), 0o600))
	app.showReview("one")
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.specify.cards, "clock.go · line 1"), "as the work had it")
	assert.NotNil(t, buttons(app.specify.cards)["Show it in what changed"])
	later := app.excerpt(part.Review("one"), part.Spot{File: "clock.go", First: 1, Text: "package later", Note: "Now."})
	assert.False(t, later.gone, "what is said since goes by the application as it is")
	for _, show := range []func(){func() { app.showBuild("one") }, func() { app.showReview("one") }, func() { app.showKeep("one") }} {
		show()
		tick(t, app, 1280, 820)
	}
	assert.Empty(t, app.examined["one"].problem)
	press(t, app, app.keeping.cards, "Plan it…")
	assert.Equal(t, "two", app.specify.scope)
}

func TestCommittingInTheUsersOwnFolder(t *testing.T) {
	app, made := accepted(t, false)
	assert.Equal(t, []string{"main.go"}, made.Mine)
	app.showKeep("one")
	tick(t, app, 1280, 820)
	require.NoError(t, os.WriteFile(filepath.Join(made.Folder, "clock.go"), []byte("package other\n"), 0o600))
	press(t, app, app.keeping.cards, "Commit 2 files and the spec")
	require.NotNil(t, app.window.Asking(), "it isn't what was accepted")
	assert.Empty(t, gitSays(t, made.Folder, "log", "--format=%s", made.Base+".."))
	app.window.Answer(true)
	until(t, app, "the commit", still(app))
	require.Empty(t, app.keeping.trouble)
	assert.True(t, kept(made))
	assert.True(t, app.specWritten())
	assert.Equal(t, "?? .env", strings.TrimPrefix(gitSays(t, made.Folder, "status", "--porcelain"), "M main.go\n"), "the user's own change is left")
}

func TestWorkNotAcceptedIsntKept(t *testing.T) {
	app, made := accepted(t, true)
	made.Approved = time.Time{}
	app.showKeep("one")
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(app.keeping.cards)["Commit 2 files and the spec"])
	app.keeping.commit()
	assert.Nil(t, app.keeping.doing)
	assert.Contains(t, app.window.Notices.Notice(), "Accept the work first")
}

func TestAMergeInConflictIsTold(t *testing.T) {
	app, made := accepted(t, true)
	app.showKeep("one")
	app.keeping.commit()
	until(t, app, "the commit", still(app))
	require.NoError(t, os.WriteFile(filepath.Join(made.Source, "clock.go"), []byte("package theirs\n"), 0o600))
	gitSays(t, made.Source, "add", "clock.go")
	gitSays(t, made.Source, "commit", "-q", "-m", "Theirs")
	app.keeping.merge()
	app.window.Answer(true)
	until(t, app, "the refusal", still(app))
	assert.Contains(t, app.keeping.trouble, "clock.go")
	assert.Empty(t, gitSays(t, made.Source, "status", "--porcelain"))
	assert.False(t, kept(made))
}

func TestKeepingFitsItsPage(t *testing.T) {
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "narrow": {X: 820, Y: 600}} {
		t.Run(name, func(t *testing.T) {
			app, _ := accepted(t, true)
			app.showKeep("one")
			for range 5 {
				tick(t, app, size.X, size.Y)
			}
			for _, each := range []*widget.Container{app.keeping.cards, app.strip} {
				walk(each, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
					rect := child.GetWidget().Rect
					assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
				})
			}
		})
	}
}
