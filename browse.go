package main

import (
	"fmt"
	stdimage "image"
	"path/filepath"
	"strings"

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
	source, err := codebase.Read(folder.path, path)
	if err != nil {
		return browser.Content{}, err
	}
	return browser.Content{Text: source, Change: folder.suggested(path, source)}, nil
}

// codePage is the application's code to read, and to ask about: its files,
// and the one picked beside them.
type codePage struct {
	app     *app
	browser *browser.Browser
	view    *code.View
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
	foot  slot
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
		page.annotate()
		page.settle()
	}
	page.browser.OnList = func() { page.changed = true }
	page.view = page.browser.View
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

// reset forgets the folder on show, as for another project.
func (page *codePage) reset() {
	page.folder, page.path, page.explained = "", "", nil
	page.browser.Open(nil)
	page.settle()
}

// enter is the page coming on show: what changed on disk is read.
func (page *codePage) enter() {
	opened := page.app.project.Folder
	if page.folder == opened {
		page.browser.Reload()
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
}

// settle works out what can be asked about, the likeliest first: the
// function a line is in rather than the line.
func (page *codePage) settle() {
	page.places, page.place = nil, 0
	whole := question.Place{File: page.path}
	if first, last, ok := page.view.Picked(); ok && page.path != "" && !whole.IsFolder() && page.browser.Unread() == nil && !page.suggests() {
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
	page.changed = false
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
		page.header.AddChild(app.flow(&page.width, app.button(componentsName+"…", "The components the application consists of, explained", theme.Accent, theme.OnKind, app.components.open)))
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

// restyle takes a switch of theme: the field and the names have fixed
// colours.
func (page *codePage) restyle() {
	page.makeFind()
	page.browser.Files.Restyle()
	page.changed = true
}

// material is what is picked, to go along with a question; false for a
// folder, or nothing.
func (page *codePage) material() (material.Material, bool) {
	if page.app.project.Folder != page.folder || page.folder == "" || page.place >= len(page.places) {
		return material.Material{}, false
	}
	place := page.places[page.place]
	switch {
	case place.IsFolder():
		return material.Material{}, false
	case place.First == 0:
		return material.Material{Name: place.File, Path: filepath.Join(page.folder, filepath.FromSlash(place.File))}, true
	}
	return material.Material{Name: place.String(), Text: place.Text}, true
}
