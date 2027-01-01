package main

import (
	stdimage "image"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/config"
)

func TestZoomingThePagesAndTheDialogs(t *testing.T) {
	sizes := filepath.Join(t.TempDir(), "sizes.json")
	app := opened(t, options{sizesPath: sizes})
	tick(t, app, 1280, 820)
	text := app.pages.kit.TextFace()
	before, title := advance("Continue", text), advance("Continue", app.pages.large.TextFace())
	app.zoomTo(false, 1.3)
	tick(t, app, 1280, 820)
	assert.InDelta(t, before*1.3, advance("Continue", text), 4)
	assert.InDelta(t, title*1.3, advance("Continue", app.pages.large.TextFace()), 6)
	assert.InDelta(t, 1, app.dialogs.factor, 0.001, "the dialogs are as they were")

	app.reader.open(read{title: "A document", lead: "Where it is", text: "Some words\n\nand more", markdown: true})
	tick(t, app, 1280, 820)
	lead := func() int { return app.reader.panel.Children()[0].GetWidget().Rect.Dy() }
	small := lead()
	app.zoomTo(true, 1.4)
	tick(t, app, 1280, 820)
	assert.Greater(t, lead(), small)
	assert.InDelta(t, 1.3, app.kit.Factor(), 0.001, "the page under it keeps its own")
	app.zoomTo(true, 9)
	assert.InDelta(t, mostZoom, app.dialogs.factor, 0.001)
	tick(t, app, 640, 560)
	assert.True(t, app.reader.panel.GetWidget().Rect.In(stdimage.Rect(0, 0, 640, 560)), "it stays in the window")

	kept, err := config.LoadSizes(sizes)
	require.NoError(t, err)
	assert.Equal(t, config.Sizes{Pages: 1.3, Dialogs: mostZoom, Still: app.still}, kept)
	again := opened(t, options{sizesPath: sizes})
	assert.InDelta(t, 1.3, again.pages.factor, 0.001)
	assert.InDelta(t, mostZoom, again.dialogs.factor, 0.001)
}

func TestTheScreensFitWhenLarge(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why does it take so long to start?")
	for _, factor := range []float64{leastZoom, 1.5, mostZoom} {
		app.zoomTo(false, factor)
		for _, page := range []page{onHome, onSession} {
			app.show(page)
			for range 3 {
				tick(t, app, 1280, 820)
			}
			for _, each := range []*widget.Container{app.home.container, app.session.container} {
				if page == onHome == (each == app.home.container) {
					walk(each, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
						rect := child.GetWidget().Rect
						assert.LessOrEqual(t, rect.Max.X, 1280, "%v: %T", factor, child)
						assert.LessOrEqual(t, rect.Dx(), within.Dx(), "%v: %T is wider than what holds it", factor, child)
					})
				}
			}
		}
	}
}

func TestDialogsZoomWhileOpen(t *testing.T) {
	app := begun(t)
	click(t, app, "part-1", "Discuss…")
	app.talk.editor.SetText("Half written")
	app.zoomTo(true, 1.5)
	tick(t, app, 1280, 820)
	assert.True(t, app.talk.isOpen())
	assert.Equal(t, "Half written", app.talk.editor.GetText())
	assert.True(t, app.talk.footer.GetWidget().Rect.In(stdimage.Rect(0, 0, 1280, 820)))
	assert.Greater(t, app.talk.scroll.GetWidget().Rect.Dy(), 100, "there is room to read")
	assert.Same(t, app.pages, app.kits)
}

func TestPlusAndMinusWhereTheyAre(t *testing.T) {
	assert.Equal(t, 1, stepOf(ebiten.KeyEqual, "="))
	assert.Equal(t, -1, stepOf(ebiten.KeyMinus, "-"))
	assert.Equal(t, 1, stepOf(ebiten.KeyMinus, "+"), "a Danish keyboard")
	assert.Equal(t, -1, stepOf(ebiten.KeySlash, "-"), "a Danish keyboard")
	assert.Equal(t, 0, stepOf(ebiten.KeySlash, "/"))
	assert.Equal(t, 1, stepOf(ebiten.KeyNumpadAdd, ""))
	assert.Equal(t, -1, stepOf(ebiten.KeyMinus, ""))
}

func TestProse(t *testing.T) {
	app := newTestApp(t)
	app.markdown("x", &slot{width: 300})
	holder := app.markdown("Use **bold words**, and `code` here. It goes on for longer than fits on one line.\n\n- A point that is long enough to go on to another line, under its own beginning", &slot{width: 300})[0].(*widget.Container)
	shown := holder.Children()[0].(*prose)
	assert.Contains(t, shown.words, "Use bold words, and code here.")
	require.Greater(t, len(shown.rows), 4)
	faces := map[any]bool{}
	point := 0
	for index, row := range shown.rows {
		for _, each := range row {
			faces[each.face] = true
			assert.LessOrEqual(t, each.across+advance(strings.TrimRight(each.value, " "), each.face), 301.0, each.value)
		}
		if len(row) > 0 && strings.HasPrefix(row[0].value, "•") {
			point = index
		}
	}
	assert.Len(t, faces, 3, "plain, heavy and code")
	assert.Positive(t, shown.rows[point+1][0].across, "what follows a point is right of it")
	_, height := shown.PreferredSize()
	shown.wrap(150)
	_, taller := shown.PreferredSize()
	assert.Greater(t, taller, height)

	shown = app.newProse("[color=#000000]"+strings.Repeat("a", 200)+"[/color]", inks{plain: color.Black})
	shown.wrap(100)
	assert.Greater(t, len(shown.rows), 5, "a word too long is cut")
}

func TestEveryMarkIsDrawn(t *testing.T) {
	for shown := markClaude; shown <= markLeftOut; shown++ {
		made := drawMark(shown, 18, color.Black)
		covered := 0
		for index := 3; index < len(made.Pix); index += 4 {
			covered += int(made.Pix[index])
		}
		share := float64(covered) / 255 / (18 * 18)
		assert.Greater(t, share, 0.03, "%d", shown)
		assert.Less(t, share, 0.6, "%d", shown)
	}
}

// TestGapsAreFromOneScale keeps every gap one of a few, so the pages breathe
// alike.
func TestGapsAreFromOneScale(t *testing.T) {
	gaps := map[string]bool{"0": true, "4": true, "8": true, "12": true, "20": true, "32": true}
	calls := regexp.MustCompile(`app\.column\(\d+|kit\.(?:Insets|InsetsSimple)\([\d., ]+\)|kit\.GridLayout\(\d+, \d+`)
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		data, err := os.ReadFile(file)
		require.NoError(t, err)
		for _, call := range calls.FindAllString(string(data), -1) {
			for _, number := range regexp.MustCompile(`\d+`).FindAllString(call, -1) {
				assert.True(t, gaps[number], "%s: %s", file, call)
			}
		}
	}
}

func TestTheThemeIsRemembered(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sizes.json")
	app := started(t, options{sizesPath: path})
	assert.False(t, app.isDark())
	app.switchTheme()
	again := started(t, options{sizesPath: path})
	assert.Equal(t, evening, *again.palette)
	again.zoomTo(false, 1.2)
	assert.True(t, started(t, options{sizesPath: path}).isDark(), "another choice keeps it")
	again.switchTheme()
	assert.False(t, started(t, options{sizesPath: path}).isDark())
}
