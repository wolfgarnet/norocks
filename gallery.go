package main

import (
	"fmt"
	stdimage "image"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/keys"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/picture"
	"github.com/wolfgarnet/norocks/seek"
)

const (
	// galleryName is what the page with all images is called where it is opened.
	galleryName = "Its images"
	// tileWide and tileHigh are how large an image in a row of many is, before scaling, and
	// tileSide how many pixels of it are kept at most.
	tileWide = 150
	tileHigh = 96
	tileSide = 400
	// folderShown is how many of a folder are shown before all are asked for, tilesMost how
	// many at most, and componentShown how many of a component.
	folderShown    = 24
	tilesMost      = 400
	componentShown = 6
	// lookedMost is the most images that are looked at, by lookedAtOnce.
	lookedMost   = 2000
	lookedAtOnce = 4
)

// shelf is what was found out about all images in the application's folder.
type shelf struct {
	folder string
	// images are by folder and name; nil before they are looked at.
	images []sighted
	// over is how many more there are.
	over int
	// wrong is why the files couldn't be listed.
	wrong   error
	loading chan *shelf
}

// lookAtImages looks at the project's images in the background, those that changed anew.
func (app *app) lookAtImages() {
	folder := app.project.Folder
	if app.shelf.folder != folder {
		app.shelf = shelf{folder: folder}
	}
	if folder == "" || app.shelf.loading != nil {
		return
	}
	before, loading := app.shelf.images, make(chan *shelf, 1)
	app.shelf.loading = loading
	go func() { loading <- shelve(folder, before) }()
}

// pollImages takes them when they are looked at, and has what shows them made again.
func (app *app) pollImages() {
	select {
	case found := <-app.shelf.loading:
		app.shelf = *found
		app.gallery.rebuild()
		app.components.rebuild()
	default:
	}
}

// shelve looks at the images of a folder. What was known of one that is as it was holds.
func shelve(folder string, before []sighted) *shelf {
	made := &shelf{folder: folder}
	files, _, err := codebase.Files(folder)
	if err != nil {
		made.wrong = err
		return made
	}
	paths := pictured(files)
	if made.over = len(paths) - lookedMost; made.over > 0 {
		paths = paths[:lookedMost]
	}
	made.over = max(0, made.over)
	known := map[string]sighted{}
	for _, each := range before {
		known[each.path] = each
	}
	made.images = make([]sighted, len(paths))
	places := make(chan int)
	var working sync.WaitGroup
	for range lookedAtOnce {
		working.Go(func() {
			for index := range places {
				stamp := stampOf(folder, paths[index])
				seen, ok := known[paths[index]]
				if !ok || seen.stamp != stamp {
					seen = sightOf(folder, part.Spot{File: paths[index]})
					seen.stamp = stamp
				}
				made.images[index] = seen
			}
		})
	}
	for index := range paths {
		places <- index
	}
	close(places)
	working.Wait()
	return made
}

// pictured are the images among files, by folder. One of Aseprite's own is among them, to be
// said that it can't be shown, when there is no image exported from it beside it.
func pictured(files []string) []string {
	bare := func(name string) string { return strings.TrimSuffix(name, path.Ext(name)) }
	exported := map[string]bool{}
	for _, each := range files {
		if picture.Is(each) {
			exported[bare(each)] = true
		}
	}
	var made []string
	for _, each := range files {
		if picture.Is(each) || picture.IsAseprite(each) && !exported[bare(each)] {
			made = append(made, each)
		}
	}
	slices.SortFunc(made, func(first string, second string) int {
		if order := strings.Compare(path.Dir(first), path.Dir(second)); order != 0 {
			return order
		}
		return strings.Compare(path.Base(first), path.Base(second))
	})
	return made
}

// moving is the first animation in an image that moves; nil when none does.
func (seen sighted) moving() *picture.Move {
	if seen.sheet == nil {
		return nil
	}
	for index := range seen.sheet.Moves {
		if len(seen.sheet.Moves[index].Steps) > 1 {
			return &seen.sheet.Moves[index]
		}
	}
	return nil
}

// sizeSays is how large it is and what is in it, in a few words.
func (seen sighted) sizeSays() string {
	says := fmt.Sprintf("%d x %d", seen.about.Width, seen.about.Height)
	if seen.sheet == nil {
		return says
	}
	moves := 0
	for _, each := range seen.sheet.Moves {
		if len(each.Steps) > 1 {
			moves++
		}
	}
	if moves > 1 {
		return says + " · " + counted(moves, "animation")
	}
	return says + " · " + counted(len(seen.sheet.Frames), "frame")
}

// tile is an image among many: small, with its name, and opened when it is pressed. shows is
// the animation in it that was looked for, nil for the first that moves.
func (app *app) tile(seen sighted, shows *picture.Move) *widget.Container {
	theme, factor := app.palette, app.kit.Factor()
	wide, high := int(tileWide*factor), int(tileHigh*factor)
	inside := &slot{width: wide}
	box := app.column(4, app.kit.InsetsSimple(8))
	name := strings.TrimSuffix(path.Base(seen.path), path.Ext(seen.path))
	spot := part.Spot{File: seen.path}
	if seen.gone != "" {
		// As high as an image, so that the row is even.
		holder := widget.NewContainer(widget.ContainerOpts.Layout(app.kit.RowLayout(0, widget.RowLayoutOpts.Direction(widget.DirectionVertical))),
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(wide, high)))
		holder.AddChild(app.wrapped(app.small, cut(seen.why, 90), theme.Dim, inside))
		box.AddChild(holder, app.wrapped(app.small, path.Base(seen.path), theme.Text, inside))
		return box
	}
	small := seen
	if small.most = tileSide; shows != nil {
		small.move, spot.Shows, name = shows, shows.Name, name+" · "+shows.Name
	} else if move := seen.moving(); move != nil {
		small.move, spot.Shows = move, move.Name
	}
	box.AddChild(app.newShownImage(small, wide, high), app.wrapped(app.small, name, theme.Text, inside), app.wrapped(app.small, seen.sizeSays(), theme.Dim, inside))
	app.pressed(box, func() { app.openImage(spot) })
	return box
}

// imagesOf are those of some files that are images, as they were found.
func (app *app) imagesOf(files map[string]bool) []sighted {
	if app.shelf.folder != app.project.Folder {
		return nil
	}
	var made []sighted
	for _, each := range app.shelf.images {
		if files[each.path] {
			made = append(made, each)
		}
	}
	return made
}

// gallery shows all images of the project by folder, over the window.
type gallery struct {
	app    *app
	ui     *ebitenui.UI
	panel  *widget.Container
	body   *widget.Container
	scroll *widgets.Scroll
	count  *widget.Text
	shows  bool
	// find is where a name is looked for, and sought what was written in it last.
	find   *editor.Editor
	sought string
	// whole are the folders of which all images are shown.
	whole   map[string]bool
	bounds  stdimage.Rectangle
	opening bool
	width   slot
	inside  slot
}

func newGallery(app *app) *gallery { return &gallery{app: app, whole: map[string]bool{}} }

func (shown *gallery) register(window *pixframe.Window) {
	window.AddOverlay(pixframe.Overlay{
		Open: shown.isOpen, Update: shown.update,
		Draw: func(screen *ebiten.Image) { shown.ui.Draw(screen) },
		TextBox: func(point stdimage.Point) bool {
			return shown.find != nil && point.In(shown.find.GetWidget().Rect)
		},
	})
}

func (shown *gallery) isOpen() bool { return shown.shows }

// reset closes it, as for another project.
func (shown *gallery) reset() {
	shown.shows, shown.find, shown.scroll, shown.sought = false, nil, nil, ""
	clear(shown.whole)
}

// open goes on where the user was, as they go back and forth between it and an image.
func (shown *gallery) open() {
	app := shown.app
	if app.project.Folder == "" {
		app.window.Notices.Notify("Connect the project to its code first")
		return
	}
	app.leaveEditors()
	app.components.close()
	shown.shows, shown.opening = true, true
	if shown.find == nil {
		shown.makeFind("")
	}
	app.lookAtImages()
	shown.build()
}

func (shown *gallery) close() {
	shown.shows = false
	if shown.find != nil {
		shown.find.Focus(false)
	}
}

func (shown *gallery) makeFind(text string) {
	app := shown.app
	app.inDialog(func() {
		options := app.editorOptions("Search by the name of an image, a folder or an animation")
		options.MaxLines = 1
		shown.find = app.editor(options)
	})
	shown.find.SetText(text)
	shown.sought = text
}

// restyle takes a switch of theme: the field has fixed colours.
func (shown *gallery) restyle() {
	if shown.find != nil {
		shown.makeFind(shown.find.GetText())
	}
}

func (shown *gallery) rebuild() {
	if shown.shows {
		shown.build()
	}
}

func (shown *gallery) build() { shown.app.inDialog(shown.make) }

func (shown *gallery) make() {
	app, theme := shown.app, shown.app.palette
	factor := app.kit.Factor()
	shown.bounds = app.window.Bounds()
	width := 0
	shown.panel, width = app.overPanel(shown.bounds)
	shown.width.width = width - int(2*talkInset*factor)
	shown.inside.width = shown.width.width - int(12*factor)
	shown.body = app.column(12, app.kit.Insets(0, 12, 4, 12))
	shown.count = widget.NewText(widget.TextOpts.Text("", app.kit.TextFace(), theme.Dim))
	header := app.column(4, app.kit.InsetsSimple(0))
	header.AddChild(app.wrapped(app.large, galleryName, theme.Strong, &shown.width), shown.find, shown.count)
	app.focusSoon(shown.find)
	shown.fill()
	offset := 0
	if shown.scroll != nil {
		offset = shown.scroll.Offset()
	}
	shown.scroll = app.kit.Scroll(shown.body)
	shown.scroll.ScrollBy(offset)
	shown.panel.AddChild(header, shown.scroll, app.flow(&shown.width, app.button("Close", "Escape", theme.Button, theme.Text, shown.close)))
	shown.ui = app.kit.WindowModal(shown.panel)
}

// found is an image that is to be shown, with the animation in it that was looked for.
type foundImage struct {
	seen sighted
	move *picture.Move
}

// matches are the images that have all the words in their path, or an animation that has
// them together with it.
func matches(images []sighted, query seek.Query) []foundImage {
	var made []foundImage
	for _, each := range images {
		if query.In(each.path) {
			made = append(made, foundImage{seen: each})
			continue
		}
		if each.sheet == nil {
			continue
		}
		for index := range each.sheet.Moves {
			if move := &each.sheet.Moves[index]; query.In(each.path, move.Name) {
				made = append(made, foundImage{each, move})
			}
		}
	}
	return made
}

// fill has the images by folder, those that are looked for.
func (shown *gallery) fill() {
	app, theme, shelf := shown.app, shown.app.palette, &shown.app.shelf
	say := func(text string) {
		shown.body.AddChild(app.wrapped(app.kit, text, theme.Dim, &shown.inside))
	}
	shown.count.Label = ""
	switch {
	case shelf.images == nil && shelf.loading != nil:
		say("Looking at the images…")
		return
	case shelf.wrong != nil:
		shown.body.AddChild(app.readable(app.kit, sentence(shelf.wrong.Error())+".", theme.Waits, &shown.inside))
		return
	case len(shelf.images) == 0:
		say("There are no images in " + shortPath(app.project.Folder))
		return
	}
	query := seek.For(shown.sought)
	found := matches(shelf.images, query)
	shown.count.Label = counted(len(shelf.images), "image")
	if shelf.over > 0 {
		shown.count.Label = fmt.Sprintf("The first %s, and %d more on the Code page", shown.count.Label, shelf.over)
	}
	if len(query) > 0 {
		shown.count.Label = fmt.Sprintf("%d found in %s", len(found), counted(len(shelf.images), "image"))
	}
	room := tilesMost
	for len(found) > 0 {
		folder := path.Dir(found[0].seen.path)
		end := slices.IndexFunc(found, func(each foundImage) bool { return path.Dir(each.seen.path) != folder })
		if end < 0 {
			end = len(found)
		}
		within := found[:end]
		found = found[end:]
		if room <= 0 {
			say(fmt.Sprintf("… and %d more: a word above narrows it down", len(within)+len(found)))
			return
		}
		room -= shown.addFolder(folder, within, room)
	}
}

// addFolder has the images of a folder, and says how many it showed.
func (shown *gallery) addFolder(folder string, images []foundImage, room int) int {
	app := shown.app
	name := folder
	if name == "." {
		name = "Not in a folder"
	}
	shown.body.AddChild(app.wrapped(app.strong, fmt.Sprintf("%s · %d", name, len(images)), app.palette.Strong, &shown.inside))
	most := min(room, folderShown)
	if shown.whole[folder] {
		most = room
	}
	most = min(most, len(images))
	var row []widget.PreferredSizeLocateableWidget
	for _, each := range images[:most] {
		row = append(row, app.tile(each.seen, each.move))
	}
	shown.body.AddChild(app.flow(&shown.inside, row...))
	switch more := len(images) - most; {
	case more == 0:
	case shown.whole[folder] || most == room:
		shown.body.AddChild(app.wrapped(app.kit, fmt.Sprintf("… and %d more: a word above narrows it down", more), app.palette.Dim, &shown.inside))
	default:
		shown.body.AddChild(app.flow(&shown.inside, app.kit.FlatButton(fmt.Sprintf("Show the other %d", more), "All in "+name, func() {
			shown.whole[folder] = true
			shown.build()
		})))
	}
	return most
}

// poll narrows what is shown as the user writes.
func (shown *gallery) poll() {
	if shown.find.GetText() == shown.sought {
		return
	}
	shown.sought = shown.find.GetText()
	shown.body.RemoveChildren()
	shown.app.inDialog(shown.fill)
	shown.scroll.ScrollBy(-shown.scroll.Offset())
	shown.app.relayout()
}

func (shown *gallery) update() {
	opening := shown.opening
	shown.opening = false
	switch {
	case !opening && inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		if shown.find.GetText() == "" {
			shown.close()
			return
		}
		shown.find.SetText("")
	case keys.ControlPressed(ebiten.KeyF):
		shown.app.focusSoon(shown.find)
	}
	if shown.app.window.Bounds() != shown.bounds {
		shown.build()
	}
	shown.poll()
	shown.ui.Update()
}
