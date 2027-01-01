package main

import (
	stdimage "image"
	"path/filepath"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/code/browser"
	"github.com/wolfgarnet/pixframe/diff"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
)

const (
	// changedFiles is the width of the list of files, before scaling.
	changedFiles = 260
	// spreadHeight is the least height of the window, before scaling, that
	// leaves the code room under where the change is.
	spreadHeight = 760
)

// signs are how the browser marks what became of a file.
var signs = map[string]browser.Change{"new": browser.Added, "changed": browser.Changed, "gone": browser.Gone}

// changedSource is what a build changed, for the browser.
type changedSource struct {
	build   *build.Build
	changes []build.Change
}

func (source changedSource) List() (browser.List, error) {
	list := browser.List{Top: filepath.Base(source.build.Source), Open: true}
	for _, each := range source.changes {
		list.Files = append(list.Files, browser.File{Path: each.Path, Change: signs[each.How]})
	}
	return list, nil
}

func (source changedSource) Read(path string) (browser.Content, error) {
	for _, each := range source.changes {
		if each.Path == path {
			before, after, err := source.build.Texts(each)
			if err != nil {
				return browser.Content{}, err
			}
			return browser.Content{Change: diff.Between(path, before, after)}, nil
		}
	}
	// Something can be said of a file that is as it was.
	text, err := workText(source.build, path)
	return browser.Content{Text: text}, err
}

// changesWindow shows what a build changed: its files, and the lines of the
// one picked, with what the review says of them. It is read; what is found in
// it is settled in the review.
type changesWindow struct {
	app     *app
	ui      *ebitenui.UI
	panel   *widget.Container
	browser *browser.Browser
	// made is the build on show, nil while it is closed.
	made    *build.Build
	changes []build.Change
	// spread is where the change is; nil when it is all in one place. It is
	// shown from the start where there is room, and when asked for.
	spread  *part.Figure
	spreads bool
	bounds  stdimage.Rectangle
	opening bool
	// findings are what is said of places in it, and at the one gone to, -1 for
	// none. pointing says it is to be brought in sight, once the code has its
	// place on the screen.
	findings []finding
	at       int
	pointing bool
	// talk is the conversation it was opened from, "" for none.
	talk  string
	width slot
}

func newChangesWindow(app *app) *changesWindow {
	shown := &changesWindow{app: app}
	app.inDialog(func() { shown.browser = browser.New(app.kit, browser.Layout{Width: changedFiles}) })
	shown.browser.Files.Tree.PressOpens = true
	shown.browser.OnShow = shown.annotate
	shown.browser.OnList = func() {
		if shown.isOpen() && shown.browser.Shown() == "" && len(shown.changes) > 0 {
			shown.browser.Show(shown.changes[0].Path)
		}
	}
	return shown
}

func (shown *changesWindow) register(window *pixframe.Window) {
	shown.browser.RegisterOver(window)
	window.AddOverlay(pixframe.Overlay{
		Open: shown.isOpen, Update: shown.update, Cursor: shown.browser.CursorAt,
		Draw: func(screen *ebiten.Image) { shown.ui.Draw(screen) },
	})
}

func (shown *changesWindow) isOpen() bool { return shown.made != nil }

// open shows what is changed now.
func (shown *changesWindow) open(made *build.Build) {
	app := shown.app
	if !made.Readable() {
		app.window.Notices.Notify("The copy is gone, and where the work ended wasn't kept then")
		return
	}
	changes, err := made.Changes()
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	app.leaveEditors()
	shown.made, shown.changes, shown.opening = made, changes, true
	shown.findings, shown.at, shown.pointing, shown.talk = app.findings(made), -1, false, ""
	shown.spread = whereChanged(made, changes)
	shown.spreads = float64(app.window.Bounds().Dy()) >= spreadHeight*app.dialogs.factor
	shown.browser.Open(changedSource{build: made, changes: changes})
	shown.build()
}

func (shown *changesWindow) close() {
	shown.made, shown.changes, shown.spread = nil, nil, nil
	shown.findings = nil
	shown.browser.Open(nil) // the texts are not kept
	if talk := shown.talk; talk != "" {
		shown.talk = ""
		shown.app.talk.open(talk)
	}
}

func (shown *changesWindow) build() { shown.app.inDialog(shown.make) }

func (shown *changesWindow) make() {
	app, theme := shown.app, shown.app.palette
	factor := app.kit.Factor()
	shown.bounds = app.window.Bounds()
	width, height := int(talkWidth*factor), int(talkHeight*factor)
	if !shown.bounds.Empty() {
		width, height = int(float64(shown.bounds.Dx())*modalRoom), int(float64(shown.bounds.Dy())*modalRoom)
	}
	shown.width.width = width - int(2*talkInset*factor)
	if shown.panel != nil {
		shown.panel.RemoveChildren() // the browser goes on in the new one
	}
	shown.panel = widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(0, 12,
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
			widget.GridLayoutOpts.Padding(app.kit.InsetsSimple(talkInset)),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(width, height)),
	)
	app.kit.Background(shown.panel, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Background, theme.Accent, int(cardRadius*scale), int(5*scale))
	})

	header := app.column(8, app.kit.InsetsSimple(0))
	header.AddChild(app.wrapped(app.large, "What changed · "+counted(len(shown.changes), "file"), theme.Strong, &shown.width))
	lead := "Since the build began. Lines with + are new, with - gone."
	if shown.made.Past() {
		lead = "As the work was when its copy was removed. Lines with + were new, with - gone."
	}
	if shown.made.Tree == "" {
		lead += " Your own changes in the folder are among them."
	}
	header.AddChild(app.wrapped(app.kit, lead, theme.Dim, &shown.width))
	app.addTouched(header, shown.changes, &shown.width, func() {
		shown.talk = "" // not back to where it was opened from
		shown.close()
	})
	if len(shown.findings) > 0 {
		header.AddChild(app.wrapped(app.kit, shown.where(), theme.Text, &shown.width))
	}
	if shown.spreads {
		app.addFigure(header, shown.spread, nil, &shown.width)
	}

	var buttons []widget.PreferredSizeLocateableWidget
	if len(shown.findings) > 0 {
		if len(shown.findings) > 1 {
			buttons = append(buttons, app.button("← Previous finding", "What the review says, place by place", theme.Button, theme.Text, func() { shown.step(-1) }))
		}
		buttons = append(buttons, app.button("Next finding →", "What the review says, place by place", theme.Accent, theme.OnKind, func() { shown.step(1) }))
	}
	if shown.spread != nil {
		label := "Show where the change is"
		if shown.spreads {
			label = "Hide where the change is"
		}
		buttons = append(buttons, app.button(label, "How it is spread over the folders", theme.Button, theme.Text, func() {
			shown.spreads = !shown.spreads
			shown.build()
		}))
	}
	view := shown.browser.View
	sides := "Side by side"
	if view.Split() {
		sides = "In one column"
	}
	buttons = append(buttons,
		app.button(sides, "How it was and how it is, where there is room for both", theme.Button, theme.Text, func() {
			view.SetSplit(!view.Split())
			shown.build()
		}),
		app.button("Previous change", "In this file", theme.Button, theme.Text, func() { view.NextChange(-1) }),
		app.button("Next change", "In this file", theme.Button, theme.Text, func() { view.NextChange(1) }),
		app.button("Close", "Escape", theme.Button, theme.Text, shown.close),
	)
	shown.panel.AddChild(header, shown.browser.Container, app.flow(&shown.width, buttons...))
	shown.ui = app.kit.WindowModal(shown.panel)
}

func (shown *changesWindow) update() {
	opening := shown.opening
	shown.opening = false
	if !opening && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if !shown.browser.Escape() {
			shown.close()
		}
		return
	}
	if shown.app.window.Bounds() != shown.bounds {
		shown.build()
	}
	shown.ui.Update()
	if shown.pointing && shown.isOpen() && !shown.browser.View.GetWidget().Rect.Empty() {
		shown.pointing = false
		shown.browser.View.ShowNote(shown.findings[shown.at].key())
	}
}
