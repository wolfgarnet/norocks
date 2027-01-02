package main

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/project"
)

// saveTicks is how often what changed is saved: twice a second.
const saveTicks = 30

// openLimit is how many projects the menu lists, the last changed first.
const openLimit = 20

// saving is a save under way: what is written, and how it ended.
type saving struct {
	data []byte
	done chan error
}

// collect puts what the window holds in the project.
func (app *app) collect() {
	app.project.Description = app.describe.editor.GetText()
	app.project.Parts = app.board.Parts
	app.project.Unsent, app.project.LastPart = app.board.Changed(), app.board.Last()
	app.project.Conclusions = app.talk.waiting()
}

// changed is the project as it is to be written; nil when the disk has it.
func (app *app) changed() ([]byte, error) {
	if app.demo {
		return nil, nil
	}
	app.collect()
	if app.project.Empty() && app.saved == nil {
		return nil, nil
	}
	data, err := app.project.Encode()
	if err != nil || bytes.Equal(data, app.saved) {
		return nil, err
	}
	app.project.Changed = app.now()
	return app.project.Encode()
}

// pollSaving saves what changed, off the window's goroutine, one save at a
// time.
func (app *app) pollSaving() {
	if app.saving != nil {
		select {
		case err := <-app.saving.done:
			app.wrote(app.saving.data, err)
			app.saving = nil
		default:
		}
		return
	}
	if app.saveWait++; app.saveWait < saveTicks {
		return
	}
	app.saveWait = 0
	data, err := app.changed()
	if err != nil {
		app.wrote(nil, err)
		return
	}
	if data == nil {
		return
	}
	started := &saving{data: data, done: make(chan error, 1)}
	app.saving = started
	store, id := app.store, app.project.ID
	go func() { started.done <- store.Write(id, data) }()
}

// wrote takes how a save ended. A failed one stays on show, and is tried
// again.
func (app *app) wrote(data []byte, err error) {
	if err != nil {
		app.saveFailed = true
		app.window.Notices.SetProblem(sentence(err.Error()))
		return
	}
	if app.saveFailed {
		app.saveFailed = false
		app.window.Notices.SetProblem("")
	}
	app.saved = data
}

// flush saves at once and waits, as before another project is opened.
func (app *app) flush() error {
	if app.saving != nil {
		app.wrote(app.saving.data, <-app.saving.done)
		app.saving = nil
	}
	data, err := app.changed()
	if err == nil && data != nil {
		err = app.store.Write(app.project.ID, data)
	}
	if data != nil || err != nil {
		app.wrote(data, err)
	}
	return err
}

// use shows a project; saved is its file as it is on disk, nil for none.
func (app *app) use(opened *project.Project, saved []byte) {
	app.project, app.saved = opened, saved
	app.board = part.Restore(opened.Parts, opened.Unsent)
	app.board.Used("part-" + strconv.Itoa(opened.LastPart))
	for _, answer := range opened.Answers { // from before the last was kept
		for _, turn := range answer.Turns {
			for _, id := range turn.Cards {
				app.board.Used(id)
			}
		}
	}
	app.hidden, app.failure = 0, ""
	clear(app.failures)
	clear(app.unanswered)
	app.asked.reset()
	app.home.reset()
	app.session.reset()
	clear(app.unseen)
	app.checkDue = nil
	app.linkFailure, app.linksSought, app.namingFailure = "", false, ""
	app.suggestFailure = ""
	clear(app.undrawn)
	app.guides.reset()
	app.components.reset()
	app.gallery.reset()
	app.making.stopAll()
	clear(app.excerpts)
	clear(app.unfolded)
	clear(app.asksStill)
	app.talk.reset()
	for key, conclusion := range opened.Conclusions {
		if _, ok := app.topic(key); ok {
			app.talk.drafts[key] = conclusion
		}
	}
	app.browser.reset()
	app.works.reset()
	app.keeping.reset()
	clear(app.examined)
	for _, answer := range opened.Answers {
		for _, turn := range answer.Turns {
			for index := range turn.Sections {
				// Undone or removed since: its ID may go to another.
				if section := &turn.Sections[index]; app.board.Find(section.Part) == nil {
					section.Part = ""
				}
			}
		}
	}
	app.steps.Clear()
	app.describe.editor.SetText(opened.Description)
	app.specify.reset()
	app.specify.pickNext()
	app.readLibrary()
	app.show(onHome)
	app.focusSoon(app.home.editor)
}

// leave makes sure the project on show can be left: saved, and no agent
// writing to it.
func (app *app) leave() bool {
	if len(app.working) > 0 {
		app.window.Notices.Notify("Claude is at work in this project: stop it first, or wait")
		return false
	}
	if app.keeping.doing != nil {
		app.window.Notices.Notify("Wait: " + app.keeping.doing.what)
		return false
	}
	if app.asking != nil || app.running() > 0 {
		app.window.Notices.Notify("The agent is working on this project: cancel it first")
		return false
	}
	return app.flush() == nil
}

// newProject begins another project; the one on show is kept. False says it
// can't be left now, and the user is told why.
func (app *app) newProject() bool {
	if !app.leave() {
		return false
	}
	app.list()
	app.use(app.store.New(app.now()), nil)
	app.focusSoon(app.home.editor)
	return true
}

// open shows a project kept.
func (app *app) open(id string) {
	if !app.leave() {
		return
	}
	opened, err := app.store.Load(id)
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	saved, err := opened.Encode()
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	app.list()
	app.use(opened, saved)
}

// list reads which projects there are, for the menu.
func (app *app) list() {
	projects, err := app.store.List()
	if err != nil {
		app.window.Notices.Notify("Some projects can't be read: " + err.Error())
	}
	app.projects = projects
}

// openItems are the other projects, for the menu.
func (app *app) openItems() []menu.Item {
	var items []menu.Item
	for _, each := range app.projects {
		if each.ID == app.project.ID || len(items) == openLimit {
			continue
		}
		name := each.Name()
		if title := each.SpecTitle(); title != name && app.sharesName(each) {
			name += "  ·  " + brief(title, 40)
		}
		name = fmt.Sprintf("%s  ·  %s", name, each.Changed.Local().Format("2 Jan 15:04"))
		items = append(items, menu.Item{Name: name, Run: func() { app.open(each.ID) }})
	}
	if len(items) == 0 {
		return []menu.Item{{Name: "No other projects", Off: true}}
	}
	return items
}

// sharesName says another project is called the same, as two on one folder
// are.
func (app *app) sharesName(asked *project.Project) bool {
	return app.project.Name() == asked.Name() || slices.ContainsFunc(app.projects, func(each *project.Project) bool {
		return each.ID != asked.ID && each.Name() == asked.Name()
	})
}

// projectItems are what can be done with projects, for the button that names
// the one on show.
func (app *app) projectItems() []menu.Item {
	if app.demo {
		return []menu.Item{{Name: "The demo keeps no projects", Off: true}}
	}
	items := append(app.openItems(), menu.Separator,
		menu.Item{Name: "New project", Run: func() { app.newProject() }},
		menu.Item{Name: "Rename…", Run: app.rename},
		menu.Item{Name: "Settings…", Run: func() { app.show(onSettings) }})
	return items
}

// rename asks for the project's title.
func (app *app) rename() {
	name := app.project.Name()
	if name == project.Untitled {
		name = ""
	}
	app.forms.Open(form.Form{
		Title: "Name the project", Submit: "Rename",
		Fields: []form.Field{{Name: "title", Label: "Name", Value: name, Required: true}},
	}, func(values form.Values) {
		app.project.Title, app.project.Named = values["title"], true
		app.refresh()
	})
}
