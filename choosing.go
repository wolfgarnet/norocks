package main

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/seek"
)

// choose has a spec picked.
func (shown *guideWindow) choose() {
	shown.picked, shown.all = false, false
	shown.makeFind("")
	folder := shown.app.project.Folder
	if folder == "" {
		shown.files, shown.loading = nil, nil
		return
	}
	loading := make(chan []specFile, 1)
	shown.loading = loading
	go func() {
		files, _, err := codebase.Files(folder)
		if err != nil {
			files = nil // the page says that there are none
		}
		loading <- specFiles(folder, codebase.Documents(files))
	}()
}

// specFile is a document one can pick.
type specFile struct {
	path string
	// likely says it is named as specs are, and boxes are then what it says of how far it is.
	likely bool
	boxes  guide.Boxes
	when   time.Time
	// text is what is in it, to look in; read says it could be.
	text seek.Text
	read bool
}

// specsRead is the most documents that are looked into, and lettersRead the most letters in all.
const (
	specsRead   = 1000
	lettersRead = 32 << 20
)

// specFiles looks at the documents of a folder, those first that are named as specs are.
func specFiles(folder string, documents []string) []specFile {
	made := make([]specFile, 0, len(documents))
	for _, each := range documents {
		made = append(made, specFile{path: each, likely: isSpec(each), when: codebase.Changed(folder, each)})
	}
	slices.SortStableFunc(made, func(first specFile, second specFile) int {
		switch {
		case first.likely == second.likely:
			return 0
		case first.likely:
			return -1
		}
		return 1
	})
	letters := 0
	for index := range made[:min(len(made), specsRead)] {
		each := &made[index]
		text, err := codebase.Read(folder, each.path)
		if err != nil {
			continue // it is found by its name
		}
		if each.likely {
			each.boxes = guide.BoxesIn(text)
		}
		if letters += len(text); letters <= lettersRead {
			each.text, each.read = seek.Of(text), true
		}
	}
	return made
}

// isSpec says a document is named, or put, as specs are.
func isSpec(path string) bool {
	name := strings.ToLower(filepath.Base(path))
	return strings.Contains(strings.ToLower(path), "spec") ||
		slices.ContainsFunc([]string{"prd", "requirement", "plan", "design", "rfc", "proposal", "roadmap"}, func(word string) bool { return strings.Contains(name, word) })
}

// foldedOver is how many of a group are shown before it is folded.
const foldedOver = 5

// makeChoice lists the specs one can pick, those that were begun and not finished first.
func (shown *guideWindow) makeChoice() {
	app, theme := shown.app, shown.app.palette
	if query := seek.For(shown.sought); len(query) > 0 || app.sorted != inGroups && len(shown.files) > 0 {
		shown.makeFound(query)
		return
	}
	if shown.count != nil {
		shown.count.Label = ""
		if len(shown.files) > 0 {
			shown.count.Label = counted(len(shown.files), "document")
		}
	}
	heading := func(says string) {
		shown.body.AddChild(app.wrapped(app.kit, says, theme.Dim, &shown.inside))
	}
	var begun, unbegun, finished, untold, others []specFile
	listed := map[string]bool{}
	for _, each := range shown.files {
		switch {
		case each.boxes.Open > 0 && each.boxes.Done > 0:
			begun, listed[each.path] = append(begun, each), true
		case app.guideOf(each.path) != nil:
		case each.boxes.Open > 0:
			unbegun = append(unbegun, each)
		case each.boxes.Done > 0:
			finished = append(finished, each)
		case each.likely:
			untold = append(untold, each)
		default:
			others = append(others, each)
		}
	}
	group := func(name string, files []specFile) {
		if len(files) == 0 {
			return
		}
		slices.SortStableFunc(files, app.inOrder)
		folded, touched := shown.folds[name]
		if !touched {
			folded = len(files) > foldedOver
		}
		if len(files) > foldedOver || touched {
			label := fmt.Sprintf("%s · %d", name, len(files))
			tip := "Shows them"
			if !folded {
				tip = "Folds them away"
			}
			shown.body.AddChild(app.flow(&shown.inside, app.kit.FlatButton(label, tip, func() {
				shown.folds[name] = !folded
				shown.build()
			})))
		} else {
			heading(name)
		}
		if folded {
			return
		}
		for _, each := range files {
			shown.addSpec(specTitle(each.path), shown.howFar(each), "", each.path)
		}
	}
	if len(begun) > 0 {
		shown.folds[unfinishedName] = false // what one most likely came for
	}
	group(unfinishedName, begun)
	if app.specBegun() && app.guideOf("") == nil {
		heading("In this project")
		shown.addSpec(app.project.SpecTitle(), specName(""), "", "")
	}
	before := slices.DeleteFunc(slices.Clone(app.project.Guides), func(each *guide.Guide) bool { return listed[each.Path] })
	if app.reversed {
		slices.Reverse(before)
	}
	if len(before) > 0 {
		heading("Explained before")
		for _, each := range slices.Backward(before) {
			says := counted(len(each.Cards), "card")
			if done := each.Count(guide.Done); done > 0 {
				says += fmt.Sprintf(", %d done", done)
			}
			shown.addSpec(each.Title, specName(each.Path)+" · "+says, "", each.Path)
		}
	}
	switch {
	case app.project.Folder == "":
		shown.body.AddChild(app.wrapped(app.kit, "Connect your app's code to pick a spec from its folder.", theme.Text, &shown.inside),
			app.flow(&shown.inside, app.button("Choose its folder…", "Claude reads it, and changes nothing", theme.Button, theme.Text, app.chooseFolder)))
	case shown.loading != nil:
		heading("Looking for documents…")
	case len(shown.files) == 0:
		heading("There are no documents in " + shortPath(app.project.Folder))
	default:
		group("Not begun", unbegun)
		group("Without boxes to tick, so it can't be told how far they are", untold)
		group("Finished", finished)
		group("Other documents", others)
	}
}

const unfinishedName = "Unfinished"

// specTitle is what a document is called in the list: one named only as a spec, as
// docs/shop/spec.md, by its folder.
func specTitle(path string) string {
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if folder := filepath.Base(filepath.Dir(path)); folder != "." && slices.Contains([]string{"spec", "readme", "plan", "design", "index"}, strings.ToLower(name)) {
		return folder
	}
	return name
}

// howFar says in a line how far a spec is, by its boxes, and where it is.
func (shown *guideWindow) howFar(file specFile) string {
	var says []string
	if total := file.boxes.Done + file.boxes.Open; total > 0 {
		says = append(says, fmt.Sprintf("%d of %d done", file.boxes.Done, total))
	}
	if file.boxes.Next != "" {
		says = append(says, "next: "+brief(plainLine(file.boxes.Next), 60))
	}
	if !file.when.IsZero() {
		format := "2 Jan"
		if file.when.Year() != shown.app.now().Year() {
			format = "2 Jan 2006"
		}
		says = append(says, "changed "+file.when.Local().Format(format))
	}
	return strings.Join(append(says, file.path), " · ")
}

func (shown *guideWindow) addSpec(title string, says string, found string, path string) {
	app, theme := shown.app, shown.app.palette
	line := app.column(4, app.kit.Insets(12, 12, 8, 8))
	line.AddChild(app.wrapped(app.strong, title, theme.Strong, &shown.names))
	if says != "" {
		line.AddChild(app.wrapped(app.small, says, theme.Dim, &shown.names))
	}
	if found != "" {
		line.AddChild(app.wrapped(app.kit, "“"+found+"”", theme.Text, &shown.names))
	}
	shown.names.width = shown.inside.width - int(24*app.kit.Factor())
	app.pressed(line, func() { shown.pick(path) })
	shown.body.AddChild(line)
	if !shown.finds {
		shown.first, shown.finds = path, true
	}
}

// foundShown is how many of what is found are shown, and quoteShown how many letters of a line
// that words were found in.
const (
	foundShown = 40
	quoteShown = 130
)

// makeFind makes the field to look for a document in.
func (shown *guideWindow) makeFind(text string) {
	app := shown.app
	app.inDialog(func() {
		options := app.editorOptions("Search by name, or by words that are in it")
		options.MaxLines = 1
		options.Submit = func(string) { shown.openFirst() }
		shown.find = app.editor(options)
	})
	shown.find.SetText(text)
	shown.sought = text
}

// restyle takes a switch of theme: the field has fixed colours.
func (shown *guideWindow) restyle() {
	if shown.find != nil {
		shown.makeFind(shown.find.GetText())
	}
	if shown.sift != nil {
		shown.makeSift(shown.sift.GetText())
	}
}

// leaveChoice lets go of the field and of the texts that were read to look in.
func (shown *guideWindow) leaveChoice() {
	if shown.find != nil {
		shown.find.Focus(false)
	}
	if shown.sift != nil {
		shown.sift.Focus(false)
	}
	shown.files, shown.loading = nil, nil
}

// addFind puts the field over the list, with how many there are. It has the keys.
func (shown *guideWindow) addFind(header *widget.Container) {
	app := shown.app
	if app.project.Folder == "" && len(app.project.Guides) == 0 {
		return
	}
	shown.count = widget.NewText(widget.TextOpts.Text("", app.kit.TextFace(), app.palette.Dim))
	header.AddChild(shown.find)
	if app.project.Folder != "" {
		header.AddChild(app.ends(app.column(0, app.kit.InsetsSimple(0)), shown.count, app.smallMenu("Sort: "+app.sortSays()+" ▼", "How the documents are sorted, also those found", shown.sortItems)))
	} else {
		header.AddChild(shown.count)
	}
	app.focusSoon(shown.find)
}

// pollFind narrows the list as the user writes.
func (shown *guideWindow) pollFind() {
	if shown.picked || shown.find == nil || shown.find.GetText() == shown.sought {
		return
	}
	shown.sought = shown.find.GetText()
	shown.body.RemoveChildren()
	shown.app.inDialog(shown.makeChoice)
	shown.scroll.ScrollBy(-shown.scroll.Offset())
	shown.app.relayout()
}

// stopFinding empties the field; false when it was.
func (shown *guideWindow) stopFinding() bool {
	if shown.picked || shown.find == nil || shown.find.GetText() == "" {
		return false
	}
	shown.find.SetText("")
	return true
}

// openFirst opens the first that was found.
func (shown *guideWindow) openFirst() {
	shown.pollFind() // the key may have come with the last letter
	if len(seek.For(shown.sought)) > 0 && shown.finds {
		shown.pick(shown.first)
	}
}

// candidates are all that can be looked for: the documents, the spec made here, and what was
// explained of one that is gone.
func (shown *guideWindow) candidates() []specFile {
	app := shown.app
	made := slices.Clone(shown.files)
	if app.specBegun() {
		made = append(made, specFile{text: seek.Of(app.specText()), read: true})
	}
	for _, each := range app.project.Guides {
		if !slices.ContainsFunc(made, func(file specFile) bool { return file.path == each.Path }) {
			made = append(made, specFile{path: each.Path, text: seek.Of(each.Text), read: true})
		}
	}
	return made
}

// makeFound lists what has all the words: those that are called so first, and then those
// that have them in their text, with the line.
func (shown *guideWindow) makeFound(query seek.Query) {
	app, theme := shown.app, shown.app.palette
	shown.finds = false
	type found struct {
		file  specFile
		title string
		line  string
		rank  int
	}
	var named, within []found
	all, unread := shown.candidates(), 0
	for _, each := range all {
		one, explained := found{file: each, title: specTitle(each.path)}, ""
		if made := app.guideOf(each.path); made != nil {
			explained = made.Title
		}
		if each.path == "" {
			one.title = app.project.SpecTitle()
		}
		switch {
		case query.In(one.title):
			named = append(named, one)
		case query.In(one.title, explained, each.path):
			one.rank = 1
			named = append(named, one)
		default:
			if !each.read {
				unread++
			}
			if at, ok := query.Within(one.title+"\n"+explained+"\n"+each.path, each.text); ok {
				one.line = query.Around(plainLine(at.Line), quoteShown)
				within = append(within, one)
			}
		}
	}
	shown.count.Label = counted(len(all), "document")
	if len(query) > 0 {
		shown.count.Label = fmt.Sprintf("%d of %d", len(named)+len(within), len(all))
	}
	list := func(group []found) {
		slices.SortStableFunc(group, func(first found, second found) int {
			if app.sorted == inGroups {
				return cmp.Or(first.rank-second.rank, app.inOrder(first.file, second.file))
			}
			return app.inOrder(first.file, second.file)
		})
		most := foundShown
		if shown.all && len(query) == 0 {
			most = len(group)
		}
		for _, each := range group[:min(len(group), most)] {
			says := shown.howFar(each.file)
			if each.file.path == "" {
				says = specName("")
			}
			shown.addSpec(each.title, says, each.line, each.file.path)
		}
		switch more := len(group) - most; {
		case more <= 0:
		case len(query) == 0:
			shown.body.AddChild(app.flow(&shown.inside, app.kit.FlatButton(fmt.Sprintf("Show the other %d", more), "All of them, sorted the same", func() {
				shown.all = true
				shown.build()
			})))
		default:
			shown.body.AddChild(app.wrapped(app.kit, fmt.Sprintf("… and %d more: another word narrows it down", more), theme.Dim, &shown.inside))
		}
	}
	list(named)
	if len(within) > 0 {
		shown.body.AddChild(app.wrapped(app.kit, "In the text", theme.Dim, &shown.inside))
		list(within)
	}
	switch {
	case shown.loading != nil:
		shown.body.AddChild(app.wrapped(app.kit, "Looking for documents…", theme.Dim, &shown.inside))
	case len(named)+len(within) == 0:
		shown.body.AddChild(app.wrapped(app.kit, "Nothing has all of these words. Fewer of them, or a part of one, may find it.", theme.Dim, &shown.inside))
	}
	if unread > 0 {
		shown.body.AddChild(app.wrapped(app.small, counted(unread, "document")+" could be looked for by name only.", theme.Dim, &shown.inside))
	}
}

// sorting is a way to sort the documents.
type sorting struct {
	key     string
	name    string
	compare func(first specFile, second specFile) int
	// left says it goes by what is left: those with nothing left, or of which it can't be
	// told, are last whichever way round.
	left bool
}

// inGroups is the key of the groups, which the list comes with.
const inGroups = ""

func byChange(first specFile, second specFile) int { return second.when.Compare(first.when) }

var sortings = []sorting{
	{key: inGroups, name: "In groups", compare: byChange},
	{key: "changed", name: "Last changed", compare: byChange},
	{key: "left", name: "Most left to do", left: true, compare: func(first specFile, second specFile) int { return second.boxes.Open - first.boxes.Open }},
	{key: "nearly", name: "Nearly done", left: true, compare: func(first specFile, second specFile) int {
		return cmp.Or(first.boxes.Open-second.boxes.Open, second.boxes.Done-first.boxes.Done)
	}},
	{key: "name", name: "Name", compare: func(first specFile, second specFile) int {
		return strings.Compare(strings.ToLower(specTitle(first.path)), strings.ToLower(specTitle(second.path)))
	}},
}

// inOrder compares two documents as the user wants them sorted.
func (app *app) inOrder(first specFile, second specFile) int {
	sorted := app.sorting()
	order := sorted.compare(first, second)
	if none, others := first.boxes.Open == 0, second.boxes.Open == 0; sorted.left && (none || others) {
		switch {
		case !others:
			return 1
		case !none:
			return -1
		}
		order = 0 // the last changed first
	}
	if app.reversed {
		order = -order
	}
	return cmp.Or(order, byChange(first, second), cmp.Compare(first.path, second.path))
}

func (app *app) sortSays() string {
	if app.reversed {
		return app.sorting().name + ", reversed"
	}
	return app.sorting().name
}

// sorting is the one chosen.
func (app *app) sorting() sorting {
	return sortings[max(0, slices.IndexFunc(sortings, func(each sorting) bool { return each.key == app.sorted }))]
}

// sortItems are the ways to sort, the one chosen ticked. It is remembered.
func (shown *guideWindow) sortItems() []menu.Item {
	app := shown.app
	item := func(name string, ticked bool, choose func()) menu.Item {
		mark := "    "
		if ticked {
			mark = "✓ "
		}
		return menu.Item{Name: mark + name, Run: func() {
			choose()
			app.saveSizes()
			shown.at = "" // from the top
			shown.build()
		}}
	}
	var items []menu.Item
	for _, each := range sortings {
		items = append(items, item(each.name, each.key == app.sorted, func() {
			if app.sorted != each.key {
				app.sorted, app.reversed = each.key, false
			}
		}))
	}
	return append(items, menu.Separator, item("The other way round", app.reversed, func() { app.reversed = !app.reversed }))
}
