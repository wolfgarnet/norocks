package main

import (
	"fmt"
	stdimage "image"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/code"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/syntax/units"
	"github.com/wolfgarnet/pixframe/table"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/tree"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/codebase"
	"github.com/wolfgarnet/productmanager/material"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

const (
	// filesWidth is the list of files' width before it is dragged and
	// scaled.
	filesWidth = 300
	// textLimit is how much of the lines asked about goes with a question;
	// the agent reads the rest itself.
	textLimit = 24 << 10
	// titleLetters is how much of a path the title shows.
	titleLetters = 60
)

// outlined are the files whose functions and types are listed under them.
var outlined = []string{".go", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".css", ".scss", ".less"}

// listing is the files being listed.
type listing struct {
	folder string
	done   chan listed
}

type listed struct {
	files []string
	more  bool
	err   error
}

// node is what a row of the tree stands for.
type node struct {
	path string
	unit *units.Unit
}

// codePage is the application's code to read, and to ask about: its files,
// and the one picked beside them.
type codePage struct {
	app       *app
	container *widget.Container
	header    *widget.Container
	tree      *tree.Tree
	view      *code.View
	find      *editor.Editor
	found     *widget.Text
	footer    *widget.Container

	// folder is the one listed, and files what is in it; listing is a list
	// on its way, and problem why there is none.
	folder  string
	files   []string
	more    bool
	listing *listing
	problem string
	// path is what is picked in the tree, a folder's with a / after it, ""
	// for nothing. unread is why a file isn't shown.
	path   string
	unread string
	// places are what can be asked about, and place the one picked.
	places []question.Place
	place  int
	// expected is the row the page put the tree's cursor on itself, which
	// the tree tells of on its next tick.
	expected *tree.Row
	// changed says the header no longer fits what is picked. It is made
	// again on the next tick, as the view tells of it while it is laid out.
	changed bool
	sought  string

	width slot
	foot  slot
}

func newCodePage(app *app) *codePage {
	page := &codePage{app: app}
	kit := app.kit
	page.tree = tree.New(kit, []table.Column{{Name: "Files"}})
	page.tree.FoldersFirst = true
	page.tree.Children = page.outline
	page.tree.OnCursor = page.picked
	page.view = code.New(kit)
	page.view.OnPick = func(int, int) { page.changed = true }
	page.view.OnMenu = func(_ int, point stdimage.Point) {
		page.settle()
		app.popup.Open(page.menuItems(), point, app.root.GetWidget().Rect, false)
	}
	page.tree.Keys = func() bool { return !page.view.HasKeys() }

	factor := kit.Factor()
	filled := func(child widget.PreferredSizeLocateableWidget) *widget.Container {
		holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
		)))
		holder.AddChild(child)
		return holder
	}
	side := widgets.NewSideWidth(filled(page.tree), int(filesWidth*factor), int(8*factor), factor, kit.Theme)
	widgets.Keep(kit, side, func(target *widgets.SideWidth, scale float64) { target.Rescale(scale) })

	page.header = app.column(8, kit.Insets(12, 16, 12, 8))
	page.makeFind()
	page.footer = app.column(0, kit.Insets(12, 16, 6, 6))
	right := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
	)))
	right.AddChild(page.header, page.view, page.footer)
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(kit.GridLayout(8, 0,
		widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{true}),
	)))
	page.container.AddChild(side, right)
	return page
}

func (page *codePage) register(window *pixframe.Window) {
	page.tree.Register(window)
	page.view.Register(window)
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
	page.folder, page.files, page.more, page.listing, page.problem = "", nil, false, nil, ""
	page.tree.SetState(tree.State{Sort: -1})
	page.tree.SetRows(nil)
	page.show("")
}

// enter is the page coming on show: what changed on disk is read.
func (page *codePage) enter() {
	folder := page.app.project.Folder
	if page.folder != folder {
		page.reset()
		page.folder = folder
	}
	if folder == "" {
		return
	}
	page.list()
	if page.path != "" && !strings.HasSuffix(page.path, "/") {
		if source, err := codebase.Read(folder, page.path); err != nil || source != page.view.Text() {
			page.show(page.path)
		}
	}
}

// leave is the page going from show: the tree, with no place, takes neither
// the mouse nor Escape.
func (page *codePage) leave() {
	page.tree.Escape()
	page.tree.SetLocation(stdimage.Rectangle{})
	page.view.SetLocation(stdimage.Rectangle{})
}

// list has the files listed, which can take a while in a large folder.
func (page *codePage) list() {
	if page.listing != nil && page.listing.folder == page.folder {
		return
	}
	started := &listing{folder: page.folder, done: make(chan listed, 1)}
	page.listing = started
	go func() {
		files, more, err := codebase.Files(started.folder)
		started.done <- listed{files: files, more: more, err: err}
	}()
}

func (page *codePage) poll() {
	if page.listing != nil {
		select {
		case done := <-page.listing.done:
			page.listing = nil
			page.take(done)
		default:
		}
	}
	if page.app.page != onCode {
		return
	}
	if sought := page.find.GetText(); sought != page.sought {
		page.sought = sought
		page.view.Find(sought)
		page.next(1)
	}
	if page.changed {
		page.settle()
		page.rebuild()
	}
}

// take shows the files listed, the tree open as it was.
func (page *codePage) take(done listed) {
	page.problem, page.changed = "", true
	if done.err != nil {
		page.problem = sentence(done.err.Error())
		return
	}
	page.more = done.more
	if len(page.files) > 0 && slices.Equal(page.files, done.files) {
		return
	}
	page.files = done.files
	state := page.tree.State()
	top := rowsOf(page.folder, done.files)
	page.tree.SetRows([]*tree.Row{top})
	page.tree.SetState(state)
	page.tree.Open(top, true)
	page.reveal()
}

// topKey names the row of the application's folder, over all others.
const topKey = "."

// rowsOf are the files as rows under their folders, all under one for the
// application's.
func rowsOf(name string, files []string) *tree.Row {
	top := &tree.Row{Cells: []table.Cell{table.TextCell(filepath.Base(name))}, Key: topKey, Folder: true, Value: node{}}
	folders := map[string]*tree.Row{".": top}
	var folder func(name string) *tree.Row
	folder = func(name string) *tree.Row {
		if found := folders[name]; found != nil {
			return found
		}
		made := &tree.Row{Cells: []table.Cell{table.TextCell(path.Base(name))}, Key: path.Base(name) + "/", Folder: true, Value: node{path: name + "/"}}
		folders[name] = made
		over := folder(path.Dir(name))
		over.Children = append(over.Children, made)
		return made
	}
	for _, each := range files {
		over := folder(path.Dir(each))
		over.Children = append(over.Children, &tree.Row{
			Cells: []table.Cell{table.TextCell(path.Base(each))}, Key: path.Base(each),
			Lazy: slices.Contains(outlined, path.Ext(each)), Value: node{path: each},
		})
	}
	foldersFirst(top)
	return top
}

// foldersFirst has the folders over the files at every depth, each in the
// order they came.
func foldersFirst(row *tree.Row) {
	slices.SortStableFunc(row.Children, func(first *tree.Row, second *tree.Row) int {
		switch {
		case first.Folder == second.Folder:
			return 0
		case first.Folder:
			return -1
		}
		return 1
	})
	for _, each := range row.Children {
		foldersFirst(each)
	}
}

// outline are a file's functions and types, as rows under it.
func (page *codePage) outline(row *tree.Row) []*tree.Row {
	file, ok := row.Value.(node)
	if !ok {
		return nil
	}
	source, err := codebase.Read(page.folder, file.path)
	if err != nil {
		return nil // picking the file says why
	}
	var rows []*tree.Row
	for _, each := range units.Outline(file.path, source) {
		rows = append(rows, &tree.Row{
			Cells: []table.Cell{table.TextCell(each.Name)}, Key: fmt.Sprintf("%s:%d", each.Name, each.First),
			Colour: page.app.palette.Accent, Value: node{path: file.path, unit: &each},
		})
	}
	return rows
}

// picked is told of a row picked in the tree.
func (page *codePage) picked(row *tree.Row) {
	expected := page.expected
	page.expected = nil
	if row == nil || row == expected {
		return
	}
	picked, ok := row.Value.(node)
	if !ok {
		return
	}
	if picked.path != page.path {
		page.show(picked.path)
	}
	if picked.unit == nil {
		page.view.Unpick()
	} else if first, last, ok := page.now(*picked.unit); ok {
		page.view.Pick(first, last)
	}
	page.changed = true
}

// now is where a unit listed is in the file on show, which may have changed
// since.
func (page *codePage) now(listed units.Unit) (int, int, bool) {
	first, last, found := 0, 0, false
	for _, each := range units.Outline(page.path, page.view.Text()) {
		if each.Name == listed.Name && (!found || each.First <= listed.First) {
			first, last, found = each.First, each.Last, true
		}
	}
	return first, last, found
}

// show shows a file, or a folder, which has no text.
func (page *codePage) show(picked string) {
	page.path, page.unread = picked, ""
	source := ""
	if picked != "" && !strings.HasSuffix(picked, "/") {
		var err error
		if source, err = codebase.Read(page.folder, picked); err != nil {
			page.unread = sentence(err.Error())
		}
	}
	page.view.SetText(picked, source)
	page.changed = true
	page.settle()
}

// reveal puts the tree's cursor on what is on show.
func (page *codePage) reveal() {
	keys := []string{topKey}
	for each := range strings.SplitAfterSeq(page.path, "/") {
		if each != "" {
			keys = append(keys, each)
		}
	}
	page.tree.SetCursor(page.tree.Find(keys))
	page.expected = page.tree.Cursor()
}

// open shows a place something was asked about.
func (page *codePage) open(place question.Place) {
	app := page.app
	if app.project.Folder == "" {
		app.window.Notices.Notify("Connect the project to its code first")
		return
	}
	app.show(onCode)
	page.show(place.File)
	page.reveal()
	if place.First > 0 && page.unread == "" {
		first, same := place.Find(page.view.Text())
		page.view.Pick(first-1, first-1+place.Last-place.First)
		if !same {
			app.window.Notices.Notify("This code has changed since: these are the lines it was at")
		}
	}
	page.settle()
	app.refresh()
}

// settle works out what can be asked about, the likeliest first: the
// function a line is in rather than the line.
func (page *codePage) settle() {
	page.places, page.place = nil, 0
	whole := question.Place{File: page.path}
	if first, last, ok := page.view.Picked(); ok && page.path != "" && !whole.IsFolder() && page.unread == "" {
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
	if page.path != "" && page.unread == "" {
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
			kit, colour = app.large.Kit(), theme.Strong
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
	switch {
	case page.problem != "":
		add(page.problem, false)
	case page.unread != "":
		add(page.unread, false)
	case page.listing != nil && len(page.files) == 0:
		add("Listing the files…", false)
	case len(page.files) == 0:
		add("There are no files yet.", false)
	case page.path == "" && page.more:
		add("There are more files than are listed. Connect a folder further in to see the rest.", false)
	case page.path == "":
		add(counted(len(page.files), "file")+". Pick one at the left, then a line, a function or a type in it.", false)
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
	page.files = nil
	page.enter()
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
