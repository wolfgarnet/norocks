package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/wolfgarnet/pixframe/keys"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/config"
	"github.com/wolfgarnet/norocks/lettering"
)

// The sizes of text, the window's before scaling and the others beside it.
const (
	textSize  = 15
	smallText = 0.87
	largeText = 1.5
)

// How far text is made smaller and larger, and by how much at a time.
const (
	leastZoom = 0.7
	mostZoom  = 2.0
	zoomStep  = 0.1
)

// kits are what a part of the window is made with: its text, the same small,
// heavy for names, and large for titles. They are resized together.
type kits struct {
	kit    widgets.Kit
	small  widgets.Kit
	strong widgets.Kit
	large  widgets.Kit
	zooms  [4]*widgets.Zoom
	factor float64
}

// lettered are a kit in the app's font, and one in its heavy weight that
// follows the same scale.
func lettered(kit widgets.Kit) (widgets.Kit, widgets.Kit, error) {
	if err := lettering.Read(); err != nil {
		return kit, kit, err
	}
	in := func(weight float32) *widgets.Scaling {
		return widgets.NewScaling(kit.Scale, func(at float64) (text.Face, text.Face) {
			return lettering.Face(weight, textSize*at), nil
		})
	}
	plain, heavy := kit, kit
	plain.Scaling, heavy.Scaling = in(lettering.Regular), in(lettering.Heavy)
	plain.OnRescale(func() { heavy.Scaling.Set(plain.Scaling.Scale()) })
	return plain, heavy, nil
}

func newKits(plain widgets.Kit, heavy widgets.Kit) *kits {
	made := &kits{zooms: [4]*widgets.Zoom{widgets.NewZoom(plain), widgets.NewZoom(plain), widgets.NewZoom(heavy), widgets.NewZoom(heavy)}}
	made.kit, made.small, made.strong, made.large = made.zooms[0].Kit(), made.zooms[1].Kit(), made.zooms[2].Kit(), made.zooms[3].Kit()
	made.resize(1)
	return made
}

func (kits *kits) resize(factor float64) {
	kits.factor = factor
	for index, share := range [4]float64{1, smallText, 1, largeText} {
		kits.zooms[index].Set(factor * share)
	}
}

// inDialog makes something that lies over the window, in the dialogs' size.
func (app *app) inDialog(make func()) {
	held := app.kits
	app.kits = app.dialogs
	defer func() { app.kits = held }()
	make()
}

// dialogOpen says something to read or write in lies over the window.
func (app *app) dialogOpen() bool {
	return app.talk.isOpen() || app.box.isOpen() || app.reader.isOpen() || app.changesShown.isOpen() || app.guides.isOpen() || app.components.isOpen() || app.gallery.isOpen() || app.search.isOpen() ||
		app.forms.IsOpen() || app.picker.IsOpen() || app.help.IsOpen()
}

// kitsOf are what the pages or the dialogs are made with.
func (app *app) kitsOf(dialogs bool) *kits {
	if dialogs {
		return app.dialogs
	}
	return app.pages
}

// zoomTo resizes the pages or the dialogs, says so, and remembers it.
func (app *app) zoomTo(dialogs bool, factor float64) {
	factor = max(leastZoom, min(mostZoom, math.Round(factor*10)/10))
	name := "Pages"
	if dialogs {
		name = "Dialogs"
	}
	app.window.Notices.Notify(fmt.Sprintf("%s: %.0f%%", name, factor*100))
	if target := app.kitsOf(dialogs); target.factor != factor {
		target.resize(factor)
		app.afterZoom(dialogs)
	}
	app.saveSizes()
}

// saveSizes remembers how the user has the window.
func (app *app) saveSizes() {
	if app.sizesPath == "" {
		return
	}
	if err := (config.Sizes{Pages: app.pages.factor, Dialogs: app.dialogs.factor, Still: app.still, Drawn: app.drawnPlans, Poster: app.posters, Sort: app.sorted, Reversed: app.reversed, Dark: app.isDark()}).Save(app.sizesPath); err != nil {
		app.window.Notices.SetProblem(sentence(err.Error()))
	}
}

// afterZoom makes again what keeps what it measured.
func (app *app) afterZoom(dialogs bool) {
	if !dialogs {
		app.describe.rebuild()
		app.editing.collect()
		app.editing.rebuild()
		app.refresh()
		widgets.Relayout(app.root)
		return
	}
	if app.talk.isOpen() {
		app.talk.build()
	}
	if app.box.isOpen() {
		app.box.build()
	}
	if app.reader.isOpen() {
		app.reader.build()
	}
	if app.changesShown.isOpen() {
		app.changesShown.build()
	}
	app.guides.rebuild()
	app.components.rebuild()
	app.gallery.restyle() // its field has a fixed size
	app.gallery.rebuild()
}

// loadSizes takes the sizes the user last had.
func (app *app) loadSizes(path string) {
	app.sizesPath = path
	if path == "" {
		return
	}
	sizes, err := config.LoadSizes(path)
	if err != nil {
		app.window.Notices.SetProblem(sentence(err.Error()))
	}
	fit := func(factor float64) float64 { return max(leastZoom, min(mostZoom, factor)) }
	app.pages.resize(fit(sizes.Pages))
	app.dialogs.resize(fit(sizes.Dialogs))
	app.still, app.drawnPlans, app.posters = sizes.Still, sizes.Drawn, sizes.Poster
	if sizes.Dark {
		*app.palette = evening // before anything is made with its colours
	}
	if slices.ContainsFunc(sortings, func(each sorting) bool { return each.key == sizes.Sort }) {
		app.sorted, app.reversed = sizes.Sort, sizes.Reversed
	}
}

// sizeItems are the ways to resize from a menu.
func (app *app) sizeItems() []menu.Item {
	var items []menu.Item
	for _, each := range []struct {
		name    string
		dialogs bool
	}{{"Pages", false}, {"Dialogs", true}} {
		by := func(steps float64) func() {
			return func() { app.zoomTo(each.dialogs, app.kitsOf(each.dialogs).factor+steps*zoomStep) }
		}
		if each.dialogs {
			items = append(items, menu.Separator)
		}
		items = append(items,
			menu.Item{Name: each.name + " larger", Run: by(1)},
			menu.Item{Name: each.name + " smaller", Run: by(-1)},
			menu.Item{Name: fmt.Sprintf("%s as they were (now %.0f%%)", each.name, app.kitsOf(each.dialogs).factor*100), Run: func() { app.zoomTo(each.dialogs, 1) }},
		)
	}
	return items
}

// pollZoom resizes what is on top by the wheel or the keys, while something is
// written too.
func (app *app) pollZoom() {
	dialogs := app.dialogOpen()
	steps := app.wheelSteps() + keySteps()
	switch {
	case keys.ControlPressed(ebiten.KeyDigit0), keys.ControlPressed(ebiten.KeyNumpad0):
		app.zoomTo(dialogs, 1)
	case steps != 0:
		app.zoomTo(dialogs, app.kitsOf(dialogs).factor+float64(steps)*zoomStep)
	}
}

// wheelSteps is how far the wheel was turned with Ctrl. What a touchpad gives
// is less than a step, and kept for the next.
func (app *app) wheelSteps() int {
	if !ebiten.IsKeyPressed(ebiten.KeyControl) && !ebiten.IsKeyPressed(ebiten.KeyMeta) {
		app.turned = 0
		return 0
	}
	_, wheel := ebiten.Wheel()
	app.turned += wheel
	steps := int(app.turned)
	app.turned -= float64(steps)
	return steps
}

// signKeys are where keyboards have + and −.
var signKeys = []ebiten.Key{ebiten.KeyEqual, ebiten.KeyMinus, ebiten.KeySlash, ebiten.KeyBracketRight, ebiten.KeyNumpadAdd, ebiten.KeyNumpadSubtract}

func keySteps() int {
	for _, key := range signKeys {
		if keys.ControlPressed(key) {
			return stepOf(key, ebiten.KeyName(key))
		}
	}
	return 0
}

// stepOf is what a key does by what is written on it: keyboards differ in
// where + is, and on a Danish one it is where others have −.
func stepOf(key ebiten.Key, name string) int {
	switch {
	case key == ebiten.KeyNumpadAdd, name == "+", name == "=":
		return 1
	case key == ebiten.KeyNumpadSubtract, name == "-":
		return -1
	case name != "":
		return 0
	case key == ebiten.KeyEqual:
		return 1
	case key == ebiten.KeyMinus:
		return -1
	}
	return 0
}
