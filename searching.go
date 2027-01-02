package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe"
	finder "github.com/wolfgarnet/pixframe/command"
	"github.com/wolfgarnet/pixframe/keys"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/seek"
)

// The kinds of what is found, in the order they are listed.
const (
	inSessions   = "Sessions"
	inIdeas      = "Ideas"
	inCards      = "Cards"
	inGuides     = "Specs, explained"
	inComponents = "Components"
	inDocuments  = "Documents"
	inFiles      = "Files"
	toDo         = "Do"
)

const (
	// latestShown is how many sessions are offered before anything is written.
	latestShown = 5
	// nameShown is how many letters of a name are shown before a line of its text.
	nameShown = 50
)

// searchBox is the one search for all there is in the project. Nothing is asked of Claude.
type searchBox struct {
	app  *app
	line *finder.Line
	taps shiftTaps
	// things are what can be found, by kind, gathered when it opens.
	things map[string][]thing
	// loading gives the documents and the files once they are read.
	loading chan map[string][]thing
}

// thing is something that can be found.
type thing struct {
	name string
	hint string
	text seek.Text
	// open goes to it: to the line its words were found in, when they were in its text.
	open func(at seek.Found)
}

func newSearchBox(app *app) *searchBox {
	box := &searchBox{app: app}
	box.make()
	return box
}

// make makes the box, whose colours are fixed.
func (box *searchBox) make() {
	sources := make([]finder.Source, 0, 8)
	for _, kind := range []string{inSessions, inIdeas, inCards, inGuides, inComponents, inDocuments, inFiles, toDo} {
		sources = append(sources, finder.Source{Name: kind, Entries: func(typed string) []finder.Entry { return box.find(kind, seek.For(typed)) }})
	}
	sources[0].Closed = func() { box.things, box.loading = nil, nil } // the texts aren't held on to
	box.line = finder.New(box.app.dialogs.kit, box.app.window, finder.Options{
		Placeholder: "Search in all of the project", Sources: sources,
	})
}

func (box *searchBox) register(window *pixframe.Window) {
	over := func() pixframe.Overlay { return box.line.Overlay() }
	window.AddOverlay(pixframe.Overlay{
		Open:    box.isOpen,
		Update:  func() { over().Update() },
		Draw:    func(screen *ebiten.Image) { over().Draw(screen) },
		TextBox: over().TextBox, Cursor: over().Cursor,
	})
}

func (box *searchBox) isOpen() bool { return box.line.IsOpen() }

// open gathers what there is and has the keys. It doesn't go over something that waits for
// an answer, or that is being written in.
func (box *searchBox) open() {
	app := box.app
	if app.window.Asking() != nil || app.talk.isOpen() || app.box.isOpen() || app.forms.IsOpen() || app.picker.IsOpen() || app.help.IsOpen() || app.popup.IsOpen() {
		return
	}
	box.things = map[string][]thing{inCards: box.cards(), inGuides: box.explained(), inComponents: box.components(), toDo: box.deeds()}
	box.things[inSessions], box.things[inIdeas] = box.sessions()
	box.read()
	box.line.Open()
}

// poll opens it by its keys, also while something is written on a page, and takes the
// documents once they are read.
func (box *searchBox) poll() {
	if keys.ControlPressed(ebiten.KeyP) && !box.isOpen() {
		box.open()
	}
	select {
	case read := <-box.loading:
		box.loading = nil
		for kind, things := range read {
			box.things[kind] = things
		}
		box.line.Refresh()
	default:
	}
}

// find lists what has all the words: those with them in their name first.
func (box *searchBox) find(kind string, query seek.Query) []finder.Entry {
	things := box.things[kind]
	if len(query) == 0 {
		switch kind {
		case inSessions, inIdeas:
			things = things[:min(len(things), latestShown)]
		case toDo:
		default:
			return nil
		}
	}
	var named, within []finder.Entry
	for _, each := range things {
		if query.In(each.name) {
			named = append(named, finder.Entry{
				Label: each.name, Hint: each.hint, Positions: query.Places(each.name), Fit: fitOf(kind),
				Run: func() { box.goTo(each, seek.Found{}) },
			})
			continue
		}
		at, ok := query.Within(each.name, each.text)
		if !ok {
			continue
		}
		name := cut(each.name, nameShown) + "  "
		label := name + "“" + query.Around(plainLine(at.Line), quoteShown) + "”"
		within = append(within, finder.Entry{
			Label: label, Hint: each.hint, Positions: query.Places(label), Fit: finder.FitMatch, Prefix: len([]rune(name)),
			Detail: each.name, Run: func() { box.goTo(each, at) },
		})
	}
	return append(named, within...)
}

// fitOf keeps the end of a path in sight.
func fitOf(kind string) finder.Fit {
	if kind == inDocuments || kind == inFiles {
		return finder.FitStart
	}
	return finder.FitEnd
}

// goTo opens what was found, in place of what lies over the window.
func (box *searchBox) goTo(found thing, at seek.Found) {
	app := box.app
	if app.guides.isOpen() {
		app.guides.close()
	}
	app.components.close()
	app.gallery.close()
	if app.changesShown.isOpen() {
		app.changesShown.talk = "" // not back to where it was opened from
		app.changesShown.close()
	}
	app.reader.leave()
	found.open(at)
}

// sessions are what was asked and the ideas, with all that was said, the latest first.
func (box *searchBox) sessions() (sessions []thing, ideas []thing) {
	app := box.app
	for _, discarded := range []bool{false, true} {
		made := app.sessionEntries(discarded)
		slices.SortStableFunc(made, func(first entry, second entry) int { return second.when.Compare(first.when) })
		for _, each := range made {
			one := thing{
				name: each.title, hint: each.state + " · " + box.day(each.when), text: seek.Of(app.saidIn(each.answer)),
				open: func(seek.Found) { each.open() },
			}
			if each.answer.Idea {
				ideas = append(ideas, one)
			} else {
				sessions = append(sessions, one)
			}
		}
	}
	return sessions, ideas
}

// day is a date in short.
func (box *searchBox) day(when time.Time) string {
	if when.Year() != box.app.now().Year() {
		return when.Local().Format("2 Jan 2006")
	}
	return when.Local().Format("2 Jan")
}

// saidIn is all that was said in a session, on both sides, and in its work.
func (app *app) saidIn(answer *question.Answer) string {
	var out []string
	var add func(sections []question.Section)
	add = func(sections []question.Section) {
		for _, each := range sections {
			out = append(out, each.Title, each.Body)
			for _, said := range each.Thread {
				out = append(out, said.Asked, said.Reply)
			}
			add(each.Under)
		}
	}
	for _, turn := range answer.Turns {
		out = append(out, turn.Asked, turn.Gist, turn.Reply, turn.Walk.Words(), turn.Plan)
		add(turn.Sections)
	}
	for _, job := range answer.Jobs {
		if made := app.build(job); made != nil {
			for _, each := range made.Log {
				if each.Kind == build.Says || each.Kind == build.You {
					out = append(out, each.Text)
				}
			}
		}
	}
	return strings.Join(out, "\n")
}

// cards are the parts of the spec, the iterations and the plans.
func (box *searchBox) cards() []thing {
	app := box.app
	var made []thing
	for index := range app.board.Parts {
		each := app.board.Parts[index]
		if each.Job() {
			continue // it is found as its session
		}
		where := "the spec"
		if each.Scope != "" {
			where = "the iterations"
			if of := app.board.Find(each.Scope); of != nil {
				where = brief(of.Title, 30)
			}
		}
		text := append([]string{each.Body, each.Why, each.Outcome}, each.Choices...)
		made = append(made, thing{
			name: each.Kind.String() + ": " + each.Title, hint: where, text: seek.Of(strings.Join(text, "\n")),
			open: func(seek.Found) { app.goToPart(each.ID) },
		})
	}
	return made
}

// explained are the specs that were explained, and their cards.
func (box *searchBox) explained() []thing {
	app := box.app
	var made []thing
	for _, each := range app.project.Guides {
		made = append(made, thing{
			name: each.Title, hint: counted(len(each.Cards), "card"), text: seek.Of(each.About),
			open: func(seek.Found) { app.guides.openAt(each, 0) },
		})
		for index, card := range each.Cards {
			text := []string{card.Short}
			for _, passage := range card.Passages {
				text = append(text, passage.Text)
			}
			for level := guide.Simplest; level <= guide.Technical; level++ {
				if told := card.Told[level]; told != nil {
					text = append(text, told.Text)
				}
			}
			made = append(made, thing{
				name: each.Title + ": " + card.Title, hint: fmt.Sprintf("card %d", index+1), text: seek.Of(strings.Join(text, "\n")),
				open: func(seek.Found) { app.guides.openAt(each, index+1) },
			})
		}
	}
	return made
}

// openAt shows one that was explained, at a card; 0 is the whole.
func (shown *guideWindow) openAt(made *guide.Guide, at int) {
	made.At = at
	shown.picked, shown.path, shown.linger = true, made.Path, 0
	shown.open()
}

// read has the documents and the names of the files read, without holding up what is written.
func (box *searchBox) read() {
	app, folder := box.app, box.app.project.Folder
	box.loading = nil
	if folder == "" {
		return
	}
	loading := make(chan map[string][]thing, 1)
	box.loading = loading
	go func() {
		files, _, err := codebase.Files(folder)
		if err != nil {
			files = nil // the rest is found still
		}
		names := codebase.Documents(files)
		documents := specFiles(folder, names)
		slices.SortStableFunc(documents, func(first specFile, second specFile) int { return second.when.Compare(first.when) })
		read := map[string][]thing{}
		for _, each := range documents {
			hint := ""
			if total := each.boxes.Done + each.boxes.Open; total > 0 {
				hint = fmt.Sprintf("%d of %d done", each.boxes.Done, total)
			}
			read[inDocuments] = append(read[inDocuments], thing{name: each.path, hint: hint, text: each.text, open: func(at seek.Found) { app.openFile(each.path, at) }})
		}
		known := map[string]bool{}
		for _, each := range names {
			known[each] = true
		}
		for _, each := range files {
			if !known[each] {
				read[inFiles] = append(read[inFiles], thing{name: each, open: func(at seek.Found) { app.openFile(each, at) }})
			}
		}
		loading <- read
	}()
}

// openFile shows a file of the application as it is, at a line. A document isn't
// explained at once: that asks Claude, which is the user's to do.
func (app *app) openFile(path string, at seek.Found) {
	place := question.Place{File: path}
	if at.Number > 0 {
		place.First, place.Last, place.Text = at.Number, at.Number, at.Line
	}
	app.browser.open(place)
}

// deeds are what can be done in the app.
func (box *searchBox) deeds() []thing {
	app := box.app
	var made []thing
	var add func(before string, items []menu.Item)
	add = func(before string, items []menu.Item) {
		for _, each := range items {
			switch {
			case each.Off || each.Name == "" || each.Name == searchName:
			case each.Items != nil:
				add(before+each.Name+": ", each.Items)
			case each.Run != nil:
				made = append(made, thing{name: before + each.Name, hint: each.Key, open: func(seek.Found) { each.Run() }})
			}
		}
	}
	items := []menu.Item{{Name: "Start", Key: "Ctrl+H", Run: func() { app.show(onHome) }}}
	if !app.demo {
		items = append(items,
			menu.Item{Name: "New project", Key: "Ctrl+N", Run: func() { app.newProject() }},
			menu.Item{Name: "Open project", Items: app.openItems()},
			menu.Item{Name: "Rename the project…", Run: app.rename},
			menu.Item{Name: "The app's folder…", Run: app.chooseFolder})
	}
	add("", append(items, app.moreItems()...))
	return made
}

const searchName = "Search…"
