package main

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/files"
	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
)

// whatIsMissing has the agent look for holes in an idea.
const whatIsMissing = "What is missing?"

// outcome is something an idea can become.
type outcome int

const (
	toSpec outcome = iota
	toWork
	toPaper
)

// makeItems are what can be made of an idea, whenever the user likes.
func (app *app) makeItems(answer *question.Answer) []menu.Item {
	spec := "A spec…"
	if app.specBegun() {
		spec = "Cards in the spec…"
	}
	items := []menu.Item{
		{Name: spec, Run: func() { app.makeOf(answer, toSpec) }},
		{Name: "A piece of work…", Run: func() { app.makeOf(answer, toWork) }},
		{Name: "A document…", Run: func() { app.makeOf(answer, toPaper) }},
	}
	if app.stage(answer) == exploringIt {
		items = append(items, menu.Separator, menu.Item{Name: whatIsMissing, Run: func() { app.explore(answer, whatIsMissing) }})
	}
	return items
}

// picks are ways on to choose among, each under a name of its own.
type picks struct {
	names []string
	ways  map[string]question.Placed
}

func (picks *picks) add(way question.Placed, says string) {
	name := brief(says, 90)
	for slices.Contains(picks.names, name) {
		name += "."
	}
	if picks.ways == nil {
		picks.ways = map[string]question.Placed{}
	}
	picks.names = append(picks.names, name)
	picks.ways[name] = way
}

func (picks *picks) of(names []string) []question.Placed {
	var made []question.Placed
	for _, each := range names {
		if way, ok := picks.ways[each]; ok {
			made = append(made, way)
		}
	}
	return made
}

// makeOf shows what goes along, for the user to change, and then makes it.
func (app *app) makeOf(answer *question.Answer, into outcome) {
	so := answer.SoFar()
	began := brief("It began with: "+answer.Turns[0].Asked, 90)
	along, open, left := picks{names: []string{began}}, picks{}, picks{}
	for _, each := range so.Agreed {
		along.add(each, each.Section.Says())
	}
	in := slices.Clone(along.names) // the maybes are out until the user says so
	for _, each := range so.Maybe {
		along.add(each, "Maybe: "+each.Section.Says())
	}
	for _, each := range so.Open {
		open.add(each, each.Section.Says())
	}
	for _, each := range so.RuledOut {
		left.add(each, each.Section.Says())
	}
	sketches := sketchesOf(answer) // out until the user says so: what is in one isn't agreed on
	along.names = append(along.names, sketches.names...)
	fields := []form.Field{{Name: "along", Label: "Goes along", Kind: form.Checklist, Choices: along.names, Value: form.JoinPicked(in...), Required: true}}
	add := func(name string, label string, from picks) {
		if len(from.names) > 0 {
			fields = append(fields, form.Field{Name: name, Label: label, Kind: form.Checklist, Choices: from.names, Value: form.JoinPicked(from.names...)})
		}
	}
	add("open", "Still open, told as open", open)
	add("left", "Ruled out, told as left out", left)
	title, submit := "A spec of it", "Make the spec"
	switch {
	case into == toWork:
		title, submit = "A piece of work of it", "Ask for it"
	case into == toPaper:
		title, submit = "A document of it", "Write it"
		fields = append(fields, form.Field{Name: "reader", Label: "Who reads it?", Hint: "As: the board, a new developer"})
	case app.specBegun():
		title, submit = "Cards in the spec of it", "Make the cards"
	}
	if len(answer.Paths) > 0 {
		title += ", on the path " + brief(answer.PathName(answer.At), 50)
	}
	app.forms.Open(form.Form{Title: title, Submit: submit, Fields: fields}, func(values form.Values) {
		taken := values.Picked("along")
		text := answer.Outline(slices.Contains(taken, began), along.of(taken), open.of(values.Picked("open")), left.of(values.Picked("left")))
		for _, each := range taken {
			if sketch := sketches.named[each]; sketch != nil {
				text += "\n\nA sketch of how it could look, which they want along:\n\n" + sketch.Words()
			}
		}
		switch into {
		case toSpec:
			app.specOf(answer, text)
		case toWork:
			app.workOf(answer, text)
		case toPaper:
			app.paperOf(answer, text, oneLine(values["reader"]))
		}
	})
}

// specOf begins a spec with an idea, in the description for the user to read and
// send, or has cards made of it in the spec there is.
func (app *app) specOf(answer *question.Answer, text string) {
	if !app.canSend() {
		return
	}
	if !app.specBegun() {
		if there := strings.TrimSpace(app.describe.editor.GetText()); there != "" {
			text = there + "\n\n" + text
		}
		app.describe.editor.SetText(text)
		answer.ToSpec = app.now()
		app.show(onDescribe)
		app.window.Notices.Notify("Read it through, then send it: the spec grows from it")
		return
	}
	if app.demo {
		app.window.Notices.Notify("There is no agent here to make cards of it")
		return
	}
	told := app.told()
	if answer.Goes.NoFolder {
		told.Folder = ""
	}
	app.failure, app.failedIn = "", ""
	started, err := app.start(prompt.GatherIdea(told, answer.Title, text), answer.Goes.Materials)
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	started.gathers, started.idea = true, answer.ID
	app.keepsFor(started, "", told.Folder)
	app.asking = started
	app.openSpec("")
}

// tookIdea keeps that an idea is in the spec, and marks the cards that came of it.
func (app *app) tookIdea(id string, reply *prompt.Reply) {
	answer := app.answer(id)
	if answer == nil || len(reply.Parts) == 0 && len(reply.Changes) == 0 {
		return
	}
	answer.ToSpec = app.now()
	for index := range reply.Parts {
		reply.Parts[index].Source = answer.Title
	}
}

// madeOf is a session that comes of an idea.
func (app *app) madeOf(answer *question.Answer, text string) *question.Answer {
	made := question.Ask(app.project.Answers, &question.Template{Title: answer.PathName(answer.At)}, text, app.now())
	made.From, made.Goes = answer.ID, answer.Goes
	return made
}

func (app *app) workOf(answer *question.Answer, text string) {
	made := app.madeOf(answer, "I want this done. It comes from an idea I explored: "+answer.PathName(answer.At)+"\n\n"+text)
	made.Free = true
	app.ask(made)
}

func (app *app) paperOf(answer *question.Answer, text string, reader string) {
	asks := "Write a document about this."
	if reader != "" {
		asks = "Write a document about this, to be read by: " + reader
	}
	made := app.madeOf(answer, asks+"\n\n"+text)
	made.Paper = &question.Paper{}
	app.ask(made)
}

// cameItems lead to what came of an idea.
func (app *app) cameItems(answer *question.Answer) []menu.Item {
	var items []menu.Item
	if !answer.ToSpec.IsZero() {
		items = append(items, menu.Item{Name: "The spec", Run: func() {
			if app.specBegun() {
				app.openSpec("")
				return
			}
			app.show(onDescribe)
		}})
	}
	for _, each := range app.project.Answers {
		if each.From != answer.ID {
			continue
		}
		kind := "Work: "
		if each.Paper != nil {
			kind = "Document: "
		}
		items = append(items, menu.Item{Name: kind + brief(each.Title, 60), Run: func() { app.openSession(each.ID) }})
	}
	return items
}

// addCame is what came of an idea, under the idea so far.
func (list *besideList) addCame(answer *question.Answer) {
	items := list.app.cameItems(answer)
	if len(items) == 0 {
		return
	}
	list.content.AddChild(list.app.wrapped(list.app.strong, "What came of it", list.app.palette.Text, &list.inside))
	for _, each := range items {
		list.addMarked(nil, list.app.icon(markDocument, list.app.palette.Accent), each.Name, "Shows it", false, each.Run)
	}
}

// offerPaper is what can be done with a document that is written.
func (page *sessionPage) offerPaper(answer *question.Answer) {
	app, paper := page.app, answer.Paper
	save, tip := "Save it…", "As a Markdown file, where you say"
	if paper.Path != "" {
		says := "✓ Saved in " + shortPath(paper.Path)
		if paper.Text != answer.PaperText() {
			says = "Changed since it was saved in " + shortPath(paper.Path)
			save = "Save it again…"
		}
		page.say(says, app.palette.Dim)
	}
	buttons := []widget.PreferredSizeLocateableWidget{
		page.main(save, tip, func() { app.savePaper(answer) }),
		page.other("Read it whole", "As it would be saved", func() { app.readPaper(answer) }),
	}
	for _, each := range answer.Next()[:min(len(answer.Next()), followUpsShown)] {
		buttons = append(buttons, page.other(each, "", func() { app.followUp(answer, each) }))
	}
	page.offers(page.foot, buttons...)
	page.write(answer.ID, "Say what should be different")
}

func (app *app) readPaper(answer *question.Answer) {
	app.reader.open(read{title: answer.Title, lead: "The document, as it would be saved", text: answer.PaperText(), markdown: true})
}

// savePaper asks where a document goes. The dialog asks before it is one that is
// there.
func (app *app) savePaper(answer *question.Answer) {
	if app.demo {
		app.window.Notices.Notify("The demo writes no files")
		return
	}
	folder, name := app.project.Folder, folderName(answer.Title)+".md"
	if path := answer.Paper.Path; path != "" {
		folder, name = filepath.Dir(path), filepath.Base(path)
	}
	app.picker.Open(files.Request{Kind: files.SaveFile, Title: "Save the document", Folder: folder, Name: name, Extensions: []string{".md"}}, func(path string) {
		app.writePaper(answer, path)
	})
}

func (app *app) writePaper(answer *question.Answer, path string) {
	text := answer.PaperText()
	if err := codebase.WriteDocument(path, text); err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	answer.Paper.Path, answer.Paper.Text, answer.Paper.When = path, text, app.now()
	app.window.Notices.Notify("Saved in " + shortPath(path))
	app.refresh()
}
