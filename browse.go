package main

import (
	"fmt"
	stdimage "image"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/code"
	"github.com/wolfgarnet/pixframe/code/browser"
	"github.com/wolfgarnet/pixframe/diff"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/syntax/units"
	"github.com/wolfgarnet/pixframe/textedit/editor"

	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/picture"
	"github.com/wolfgarnet/norocks/question"
)

const (
	// textLimit is how much of the lines asked about goes with a question;
	// the agent reads the rest itself.
	textLimit = 24 << 10
	// titleLetters is how much of a path the title shows.
	titleLetters = 60
)

// folder is where the browser's files come from: what codebase lists and
// reads.
type folder struct {
	path string
	// suggested is a file with what is suggested in it, nil for as it is.
	suggested func(path string, source string) *diff.File
}

func (folder folder) List() (browser.List, error) {
	files, more, err := codebase.Files(folder.path)
	if err != nil {
		return browser.List{}, err
	}
	list := browser.List{Top: filepath.Base(folder.path), More: more}
	for _, each := range files {
		list.Files = append(list.Files, browser.File{Path: each})
	}
	return list, nil
}

func (folder folder) Read(path string) (browser.Content, error) {
	switch {
	case picture.IsAseprite(path):
		return browser.Content{}, codebase.Unshown(path, picture.ErrAseprite)
	case picture.Is(path):
		// The image is shown over the place of the code.
		data, err := codebase.Bytes(folder.path, path, picture.FileMost)
		if err != nil {
			return browser.Content{}, err
		}
		if _, err := picture.Look(data); err != nil {
			return browser.Content{}, codebase.Unshown(path, err)
		}
		return browser.Content{}, nil
	}
	source, err := codebase.Read(folder.path, path)
	if err != nil {
		return browser.Content{}, err
	}
	return browser.Content{Text: source, Change: folder.suggested(path, source)}, nil
}

// codePage is the application's code to read, and to ask about: its files,
// and the one picked beside them.
type codePage struct {
	app *app
	// container has the browser, and the image over the place of the code.
	container *widget.Container
	browser   *browser.Browser
	view      *code.View
	image     *imageView
	// sized says how large the image is shown; nil for none.
	sized *widget.Text
	// move and playing are what the buttons were made for.
	move    int
	playing bool
	header  *widget.Container
	find    *editor.Editor
	found   *widget.Text
	footer  *widget.Container

	// folder is the one browsed.
	folder string
	// path is what is picked in the tree, a folder's with a / after it, ""
	// for nothing.
	path string
	// places are what can be asked about, and place the one picked.
	places []question.Place
	place  int
	// changed says the header no longer fits what is picked. It is made
	// again on the next tick, as the view tells of it while it is laid out.
	changed bool
	sought  string
	// explained is what is said of the code, place by place; nil for
	// nothing. pointing says its note is to be brought in sight, once the
	// code has its place on the screen.
	explained *explanation
	pointing  bool

	width slot
}

func newCodePage(app *app) *codePage {
	page := &codePage{app: app}
	kit := app.kit
	page.header = app.column(8, kit.Insets(12, 20, 12, 8))
	page.makeFind()
	page.footer = app.column(0, kit.Insets(12, 20, 8, 8))
	page.browser = browser.New(kit, browser.Layout{Above: page.header, Below: page.footer})
	page.browser.OnPick = page.picked
	page.browser.OnShow = func(path string) {
		page.path = path
		page.look()
		page.annotate()
		page.settle()
	}
	page.browser.OnList = func() { page.changed = true }
	page.view = page.browser.View
	page.image = newImageView(app, func() stdimage.Rectangle { return page.view.GetWidget().Rect })
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewStackedLayout()))
	page.container.AddChild(page.browser.Container, page.image)
	page.view.OnPick = func(int, int) { page.changed = true }
	page.view.OnMenu = func(_ int, point stdimage.Point) {
		page.settle()
		app.popup.Open(page.menuItems(), point, app.root.GetWidget().Rect, false)
	}
	return page
}

func (page *codePage) register(window *pixframe.Window) {
	page.browser.Register(window)
}

// makeFind makes the field to look for a text in.
func (page *codePage) makeFind() {
	options := page.app.editorOptions("Find in this file (Ctrl+F)")
	options.MaxLines = 1
	options.Submit = func(string) { page.next(1) }
	options.Intercept = func(key ebiten.Key, shift bool, _ bool) bool {
		if shift && (key == ebiten.KeyEnter || key == ebiten.KeyNumpadEnter) {
			page.next(-1)
			return true
		}
		return false
	}
	text := ""
	if page.find != nil {
		text = page.find.GetText()
	}
	page.find = page.app.editor(options)
	page.find.SetText(text)
}

// look shows the file on show as an image, if it is one.
func (page *codePage) look() {
	path := page.browser.Shown()
	if !picture.Is(path) || page.browser.Unread() != nil {
		page.image.open("", "")
		return
	}
	page.view.SetNotice(path, "") // no line to pick under it
	page.image.open(page.folder, path)
}

// onImage says an image is on show, or about to be.
func (page *codePage) onImage() bool { return page.image.path != "" }

// reset forgets the folder on show, as for another project.
func (page *codePage) reset() {
	page.folder, page.path, page.explained = "", "", nil
	page.browser.Open(nil)
	page.look()
	page.settle()
}

// enter is the page coming on show: what changed on disk is read.
func (page *codePage) enter() {
	opened := page.app.project.Folder
	if page.folder == opened {
		page.browser.Reload()
		page.look()
		return
	}
	page.reset()
	page.folder = opened
	if opened != "" {
		page.browser.Open(folder{path: opened, suggested: page.suggested})
	}
}

// leave is the page going from show.
func (page *codePage) leave() {
	page.forget()
	page.browser.Leave()
}

func (page *codePage) poll() {
	if page.app.page != onCode {
		return
	}
	if page.image.poll() {
		if page.image.problem != nil {
			page.view.SetNotice(page.path, sentence(page.image.problem.Error()))
		}
		page.changed = true
	}
	if page.app.window.TopOverlay() == nil {
		page.image.follow()
	}
	if player := &page.image.player; page.onImage() {
		player.tick(time.Now())
		// A frame can be pressed too, and not only a button.
		page.changed = page.changed || player.playing != page.playing || player.move != page.move
	}
	page.saySize()
	if sought := page.find.GetText(); sought != page.sought {
		page.sought = sought
		page.view.Find(sought)
		page.next(1)
	}
	if page.pointing && !page.view.GetWidget().Rect.Empty() {
		page.pointing = false
		page.view.ShowNote("explained")
	}
	if page.changed {
		page.settle()
		page.rebuild()
	}
}

// picked is told of what was picked in the tree. A folder has no text.
func (page *codePage) picked(pick browser.Pick) {
	page.path = pick.Path
	if pick.Folder {
		page.browser.Clear()
		page.look()
	}
	page.settle()
}

// open shows a place something was asked about.
func (page *codePage) open(place question.Place) {
	app := page.app
	if app.project.Folder == "" {
		app.window.Notices.Notify("Connect the project to its code first")
		return
	}
	app.show(onCode)
	page.forget()
	page.goTo(place)
	if place.First > 0 && page.browser.Unread() == nil {
		if first, same := place.Find(page.view.Text()); same {
			page.view.Pick(first-1, first-1+place.Last-place.First)
		} else {
			page.view.Unpick()
			app.window.Notices.Notify("The lines this was about are not in the file as they were: it has changed since")
		}
	}
	page.settle()
	app.refresh()
}

// goTo shows a place's file, or picks its folder.
func (page *codePage) goTo(place question.Place) {
	if place.File != "" && !place.IsFolder() {
		page.browser.Show(place.File)
		return
	}
	page.path = place.File
	page.browser.Files.Show(place.File)
	page.browser.Clear()
	page.look()
}

// settle works out what can be asked about, the likeliest first: the
// function a line is in rather than the line.
func (page *codePage) settle() {
	page.places, page.place = nil, 0
	whole := question.Place{File: page.path}
	if first, last, ok := page.view.Picked(); ok && page.path != "" && !page.onImage() && !whole.IsFolder() && page.browser.Unread() == nil && !page.suggests() {
		source := page.view.Text()
		marked := page.lines(first, last, "")
		unit, inside := units.Enclosing(page.path, source, first, code.DefaultTabWidth)
		switch {
		case !inside || unit.Last < last:
			page.places = append(page.places, marked)
		case unit.First == first && unit.Last == last:
			page.places = append(page.places, page.lines(first, last, unit.Name))
		case first == last:
			page.places = append(page.places, page.lines(unit.First, unit.Last, unit.Name), marked)
		default:
			page.places = append(page.places, marked, page.lines(unit.First, unit.Last, unit.Name))
		}
	}
	if page.path != "" && page.browser.Unread() == nil {
		page.places = append(page.places, whole)
	}
	page.places = append(page.places, question.Place{})
	page.changed = true
}

// lines is the place of lines of the file on show, given from 0.
func (page *codePage) lines(first int, last int, name string) question.Place {
	all := strings.Split(page.view.Text(), "\n")
	last = min(last, len(all)-1)
	text := strings.Join(all[first:last+1], "\n")
	if len(text) > textLimit {
		// Cut at a line, so it can still be found.
		text = text[:textLimit]
		if at := strings.LastIndex(text, "\n"); at > 0 {
			text = text[:at]
		}
	}
	return question.Place{File: page.path, First: first + 1, Last: last + 1, Name: name, Text: text}
}

// next goes to the next place found, and says which it is.
func (page *codePage) next(direction int) {
	which, count := page.view.Next(direction), len(page.view.Matches())
	page.found.Label = ""
	switch {
	case count > 0:
		page.found.Label = fmt.Sprintf("%d of %d", which, count)
	case page.find.GetText() != "":
		page.found.Label = "Not found"
	}
	page.app.relayout()
}

// stopFinding empties the field; false when it was.
func (page *codePage) stopFinding() bool {
	if page.find.GetText() == "" {
		return false
	}
	page.find.SetText("")
	return true
}

// asks are what can be asked about the place picked: the user's templates,
// and a question of their own.
func (page *codePage) asks(add func(name string, tip string, run func())) {
	place := page.places[page.place]
	add("Ask…", "A question of your own", func() { page.app.askCode(nil, place) })
	if picture.Is(place.File) {
		return // the rest are for code
	}
	for _, template := range page.app.questions.Code() {
		name, tip := template.Name(), map[question.Making]string{
			question.Answers:      "Answered in sections",
			question.Changes:      "The agent proposes changes, for you to settle in the spec; the code stays as it is",
			question.Requirements: "What it does today, as requirements for you to accept",
		}[template.Makes]
		add(name+"…", tip, func() { page.app.askCode(template, place) })
	}
}

func (page *codePage) menuItems() []menu.Item {
	items := []menu.Item{{Name: page.places[page.place].Label(), Off: true}, menu.Separator}
	page.asks(func(name string, _ string, run func()) { items = append(items, menu.Item{Name: name, Run: run}) })
	return items
}

// rebuild makes what is around the code.
func (page *codePage) rebuild() {
	app, theme := page.app, page.app.palette
	page.changed, page.sized = false, nil
	page.move, page.playing = page.image.player.move, page.image.player.playing
	page.header.RemoveChildren()
	page.footer.RemoveChildren()
	add := func(value string, large bool) {
		kit, colour := app.kit, theme.Dim
		if large {
			kit, colour = app.large, theme.Strong
		}
		page.header.AddChild(app.wrapped(kit, value, colour, &page.width))
	}
	page.found = widget.NewText(widget.TextOpts.Text("", app.kit.TextFace(), theme.Dim))
	switch {
	case app.demo:
		add("The code", true)
		add("The demo has no code. In a project of your own, connect it to the application's folder.", false)
		return
	case app.project.Folder == "":
		add("The code", true)
		add("Connect the project to its application's code to read it here, and to ask about what you pick in it.", false)
		page.header.AddChild(app.flow(&page.width, app.folderButtons()...))
		return
	}
	if len(page.places) == 0 {
		page.settle()
		page.changed = false
	}
	title := page.path
	if title == "" {
		title = shortPath(app.project.Folder)
	}
	if letters := []rune(title); len(letters) > titleLetters {
		// The end of a path says more than its beginning.
		title = "…" + string(letters[len(letters)-titleLetters+1:])
	}
	add(title, true)
	if page.explained != nil {
		page.addExplained()
		page.addFind()
		return
	}
	listed := page.browser.Files.List()
	switch {
	case page.onImage():
		add(page.imageSays(), false)
		page.addMoves()
	case page.browser.Problem() != nil || page.browser.Unread() != nil:
		// The browser says why, in the file's place.
	case page.browser.Listing() && len(listed.Files) == 0:
		add("Listing the files…", false)
	case len(listed.Files) == 0:
		add("There are no files yet.", false)
	case page.path == "" && listed.More:
		add("There are more files than are listed. Connect a folder further in to see the rest.", false)
	case page.path == "":
		add(counted(len(listed.Files), "file")+". Pick one at the left, then a line, a function or a type in it.", false)
		ways := []widget.PreferredSizeLocateableWidget{app.button(componentsName+"…", "The components the application consists of, explained", theme.Accent, theme.OnKind, app.components.open)}
		if len(app.imagesThere()) > 0 {
			ways = append(ways, app.button(galleryName+"…", "All of them by folder, and their animations", theme.Button, theme.Text, app.gallery.open))
		}
		page.header.AddChild(app.flow(&page.width, ways...))
	}

	var places []widget.PreferredSizeLocateableWidget
	for index, each := range page.places {
		fill, ink := theme.Button, theme.Text
		if index == page.place {
			fill, ink = theme.Accent, theme.OnKind
		}
		places = append(places, app.button(cut(each.Label(), 70), "What you ask is about this", fill, ink, func() {
			page.place = index
			page.rebuild()
		}))
	}
	page.header.AddChild(app.flow(&page.width, places...))
	var asks []widget.PreferredSizeLocateableWidget
	page.asks(func(name string, tip string, run func()) {
		tint := mix(theme.kind(part.Kinds[len(asks)%len(part.Kinds)]), theme.Background, 0.18)
		asks = append(asks, app.button(name, tip, tint, theme.Text, run))
	})
	page.header.AddChild(app.flow(&page.width, asks...))

	page.addFind()
}

// addFind puts the field to look for a text under a file.
func (page *codePage) addFind() {
	app, theme := page.app, page.app.palette
	if page.onImage() {
		page.addZooms()
		return
	}
	if page.path != "" && !strings.HasSuffix(page.path, "/") {
		row := widget.NewContainer(
			widget.ContainerOpts.Layout(app.kit.GridLayout(8, 0, widget.GridLayoutOpts.Columns(4), widget.GridLayoutOpts.Stretch([]bool{true, false, false, false}, nil))),
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
		)
		row.AddChild(page.find, page.found,
			app.button("▲", "The one before (Shift+Enter)", theme.Button, theme.Text, func() { page.next(-1) }),
			app.button("▼", "The next (Enter)", theme.Button, theme.Text, func() { page.next(1) }),
		)
		page.footer.AddChild(row)
	}
}

// imageSays is what the image on show is.
func (page *codePage) imageSays() string {
	image := page.image
	switch {
	case image.loading != nil:
		return "Reading the image…"
	case image.image == nil:
		return "An image"
	}
	says := fmt.Sprintf("%d x %d · %s", image.about.Width, image.about.Height, bytesSay(image.about.Bytes))
	if holds := image.player.holds(); holds != "" {
		says += " · " + holds
	}
	return says
}

// movesMost is how many animations have a button of their own.
const movesMost = 8

// addMoves puts what is in an image over it, to pick from.
func (page *codePage) addMoves() {
	app, theme, image := page.app, page.app.palette, page.image
	if image.wrong != nil {
		page.header.AddChild(app.wrapped(app.kit, "Its frames can't be shown: in "+filepath.Base(picture.SheetOf(page.path))+", "+image.wrong.Error()+".", theme.Risk, &page.width))
	}
	sheet := image.player.sheet
	if image.image == nil || sheet == nil {
		return
	}
	pick := func(move int) func() {
		return func() {
			image.pick(move)
			page.changed = true
		}
	}
	button := func(label string, tip string, move int) widget.PreferredSizeLocateableWidget {
		fill, ink := theme.Button, theme.Text
		if image.player.move == move {
			fill, ink = theme.Accent, theme.OnKind
		}
		return app.button(label, tip, fill, ink, pick(move))
	}
	var row []widget.PreferredSizeLocateableWidget
	if image.about.Kind != "gif" {
		row = append(row, button("The whole image", "Press a frame in it to see that", -1))
	}
	if len(sheet.Moves) <= movesMost {
		for index, each := range sheet.Moves {
			row = append(row, button(brief(each.Name, 40), counted(len(each.Steps), "frame"), index))
		}
	} else {
		label := "Pick one of " + fmt.Sprint(len(sheet.Moves)) + " ▼"
		if move := image.player.now(); move != nil {
			label = brief(move.Name, 40) + " ▼"
		}
		row = append(row, app.menuButton(label, "What is in the image", func() []menu.Item {
			var items []menu.Item
			for index, each := range sheet.Moves {
				items = append(items, menu.Item{Name: brief(each.Name, 60), Run: pick(index)})
			}
			return items
		}))
	}
	if len(sheet.Layers) > 0 && image.player.move >= 0 {
		row = append(row, app.menuButton("Layers ▼", "What is drawn over each other. Press one to leave it out", func() []menu.Item {
			var items []menu.Item
			for index, each := range slices.Backward(sheet.Layers) {
				mark := "✓ "
				if image.player.hidden[index] {
					mark = "    "
				}
				items = append(items, menu.Item{Name: mark + each, Run: func() { image.player.hidden[index] = !image.player.hidden[index] }})
			}
			return items
		}))
	}
	page.header.AddChild(app.flow(&page.width, row...))
}

// addZooms puts the sizes under an image, and how it plays.
func (page *codePage) addZooms() {
	app, theme, image := page.app, page.app.palette, page.image
	if image.image == nil {
		return
	}
	button := func(label string, tip string, run func()) widget.PreferredSizeLocateableWidget {
		return app.button(label, tip, theme.Button, theme.Text, func() {
			run()
			page.changed = true
		})
	}
	row := []widget.PreferredSizeLocateableWidget{
		button("−", "Smaller. The wheel does it too", func() { image.zoom(-1, image.centre()) }),
		button("+", "Larger. The wheel does it too", func() { image.zoom(1, image.centre()) }),
		button("Fit", "All of it", image.fit),
	}
	if player := &image.player; player.plays() {
		label, speed := "Play", "Half speed"
		if player.playing {
			label = "Pause"
		}
		if player.slow {
			speed = "Full speed"
		}
		row = append(row,
			button(label, "", func() { player.playing = !player.playing }),
			button("‹", "The frame before", func() { player.goBy(-1) }),
			button("›", "The next frame", func() { player.goBy(1) }),
			button(speed, "", func() { player.slow = !player.slow }))
	}
	words := widget.NewText(widget.TextOpts.Text("", app.small.TextFace(), theme.Dim))
	page.sized = words
	// The header's width is the footer's too, and known: a row that had to find its own would
	// for a moment leave another room for the image. The words have a line of their own, as
	// they change with every frame and aren't to push the buttons about.
	under := app.column(4, app.kit.InsetsSimple(0))
	under.AddChild(app.flow(&page.width, row...), words)
	page.footer.AddChild(under)
	page.saySize()
}

// saySize follows how the image is shown. Only the words are changed: making the page again
// can change the room for the image, and so its size, without end.
func (page *codePage) saySize() {
	if page.sized != nil && page.image.image != nil {
		page.sized.Label = page.image.says()
	}
}

// restyle takes a switch of theme: the field and the names have fixed
// colours.
func (page *codePage) restyle() {
	page.makeFind()
	page.browser.Files.Restyle()
	page.changed = true
}

// material is what is picked, to go along with a question; false for a
// folder, an image, as only text goes along, or nothing.
func (page *codePage) material() (material.Material, bool) {
	if page.app.project.Folder != page.folder || page.folder == "" || page.place >= len(page.places) {
		return material.Material{}, false
	}
	place := page.places[page.place]
	switch {
	case place.IsFolder() || picture.Is(place.File):
		return material.Material{}, false
	case place.First == 0:
		return material.Material{Name: place.File, Path: filepath.Join(page.folder, filepath.FromSlash(place.File))}, true
	}
	return material.Material{Name: place.String(), Text: place.Text}, true
}
