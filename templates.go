package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

// templatesPage is where the user changes the questions. What is written is
// taken as it is written, and saved.
type templatesPage struct {
	app       *app
	container *widget.Container
	list      *widget.Container
	fields    *widget.Container
	// picked is the template on show, and names the buttons in the list.
	picked string
	names  map[string]*widget.Button

	title        *editor.Editor
	input        *editor.Editor
	instructions *editor.Editor
	followUps    *editor.Editor

	wait   int
	narrow slot
	width  slot
}

func newTemplatesPage(app *app) *templatesPage {
	page := &templatesPage{app: app, names: map[string]*widget.Button{}}
	kit := app.kit
	page.list = app.column(6, kit.Insets(16, 8, 14, 16))
	page.fields = app.column(8, kit.Insets(12, 24, 14, 20))
	fill := func(content *widget.Container) *widget.Container {
		holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
		)))
		holder.AddChild(kit.Scroll(content))
		return holder
	}
	factor := kit.Factor()
	side := widgets.NewSideWidth(fill(page.list), int(answersWidth*factor), int(8*factor), factor, kit.Theme)
	widgets.Keep(kit, side, func(target *widgets.SideWidth, scale float64) { target.Rescale(scale) })
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(kit.GridLayout(8, 0,
		widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{true}),
	)))
	page.container.AddChild(side, fill(page.fields))
	return page
}

// editors are the fields' editors, those there are.
func (page *templatesPage) editors() []*editor.Editor {
	if page.title == nil {
		return nil
	}
	made := []*editor.Editor{page.title, page.input, page.instructions}
	if page.followUps != nil {
		made = append(made, page.followUps)
	}
	return made
}

// collect puts what the fields hold in the template on show.
func (page *templatesPage) collect() {
	shown := page.app.questions.Find(page.picked)
	if shown == nil || page.title == nil {
		return
	}
	shown.Title = strings.TrimSpace(page.title.GetText())
	shown.Input = strings.TrimSpace(page.input.GetText())
	shown.Instructions = strings.TrimSpace(page.instructions.GetText())
	if page.followUps != nil {
		shown.FollowUps = nil
		for _, line := range strings.Split(page.followUps.GetText(), "\n") {
			if line = strings.TrimSpace(line); line != "" {
				shown.FollowUps = append(shown.FollowUps, line)
			}
		}
	}
	// A button has no text before it is first laid out.
	if button := page.names[shown.ID]; button != nil && button.Text() != nil {
		button.Text().Label = cut(shown.Name(), 30)
	}
}

// poll takes what is written, and saves it now and then.
func (page *templatesPage) poll() {
	app := page.app
	if app.page != onTemplates {
		return
	}
	page.collect()
	if page.wait++; page.wait < saveTicks {
		return
	}
	page.wait = 0
	if err := app.saveQuestions(); err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
	}
}

// again shows a change that isn't a text.
func (page *templatesPage) again(change func()) func() {
	return func() {
		page.collect()
		change()
		page.app.leaveEditors()
		page.rebuild()
		page.app.refresh()
	}
}

// rebuild makes the list and the fields of the template picked.
func (page *templatesPage) rebuild() {
	app, theme := page.app, page.app.palette
	list := app.questions
	if list.Find(page.picked) == nil {
		page.picked = ""
		if len(list.Templates) > 0 {
			page.picked = list.Templates[0].ID
		}
	}
	page.list.RemoveChildren()
	page.fields.RemoveChildren()
	clear(page.names)
	page.title, page.input, page.instructions, page.followUps = nil, nil, nil, nil

	for _, group := range []struct {
		name  string
		group question.Group
	}{{"On their own", question.Alone}, {"About a part: the Explain list", question.OnPart}, {"About code: the buttons over it", question.OnCode}} {
		page.list.AddChild(app.wrapped(app.kit, group.name, theme.Dim, &page.narrow))
		for _, each := range list.Templates {
			if each.Group() != group.group {
				continue
			}
			fill, ink := theme.Button, theme.Text
			if each.ID == page.picked {
				fill, ink = theme.Accent, theme.OnKind
			}
			button := app.button(cut(each.Name(), 30), "", fill, ink, page.again(func() { page.picked = each.ID }))
			page.names[each.ID] = button
			page.list.AddChild(app.flow(&page.narrow, button))
		}
		page.list.AddChild(app.flow(&page.narrow, app.kit.FlatButton("+ Add", "", page.again(func() {
			page.picked = list.Add(group.group).ID
		}))))
	}
	page.list.AddChild(app.flow(&page.narrow, app.kit.FlatButton("Bring back the first ones", "Adds those the app came with that are gone; yours stay", page.again(func() {
		app.window.Notices.Notify(counted(list.Restore(), "question") + " brought back")
	}))))

	page.fields.AddChild(app.wrapped(app.large.Kit(), "Your questions", theme.Strong, &page.width))
	if shown := list.Find(page.picked); shown != nil {
		page.makeFields(shown)
	} else {
		page.fields.AddChild(app.wrapped(app.kit, "There are none. Add one at the left.", theme.Dim, &page.width))
	}
}

func (page *templatesPage) makeFields(shown *question.Template) {
	app, theme := page.app, page.app.palette
	field := func(label string, value string, placeholder string, lines int) *editor.Editor {
		options := app.editorOptions(placeholder)
		options.MaxLines = lines
		if lines == 1 {
			options.Submit = func(string) {}
		}
		made := app.editor(options)
		made.SetText(value)
		page.fields.AddChild(app.wrapped(app.kit, label, theme.Dim, &page.width), made)
		return made
	}
	toggle := func(label string, tip string, on bool, change func()) widget.PreferredSizeLocateableWidget {
		fill, ink := theme.Button, theme.Text
		if on {
			label, fill, ink = "√ "+label, theme.Accent, theme.OnKind
		}
		return app.button(label, tip, fill, ink, page.again(change))
	}

	page.title = field("Title, as its button says it", shown.Title, "Explain error", 1)
	inputLabel := "What its box asks for"
	if shown.Group() != question.Alone {
		inputLabel += "; empty asks at once"
	}
	page.input = field(inputLabel, shown.Input, "Paste the error", 3)
	page.instructions = field("How the agent should answer: what to look up, and how to present it", shown.Instructions,
		"Find where the error comes from in the code. Begin with the cause, in plain words.", 14)

	if shown.AboutPart {
		page.fields.AddChild(app.wrapped(app.kit, "The parts it is asked about", theme.Dim, &page.width))
		var kinds []widget.PreferredSizeLocateableWidget
		for _, kind := range part.Kinds {
			kinds = append(kinds, toggle(kind.String()+"s", "", shown.Fits(kind), func() { flipKind(shown, kind) }))
		}
		page.fields.AddChild(app.flow(&page.width, kinds...))
	} else {
		page.followUps = field("What to offer after the answer, one a line", strings.Join(shown.FollowUps, "\n"), "How severe is it?\nHow do we solve it?", 8)
	}

	if shown.AboutCode {
		page.fields.AddChild(app.wrapped(app.kit, "What comes of it", theme.Dim, &page.width))
		var makes []widget.PreferredSizeLocateableWidget
		for _, each := range []struct {
			label  string
			tip    string
			making question.Making
		}{
			{"An answer", "In sections, on the answers page", question.Answers},
			{"Changes to settle", "Decisions in the spec; nothing in the code changes", question.Changes},
			{"Requirements", "What the code does today, to accept into the spec", question.Requirements},
		} {
			makes = append(makes, toggle(each.label, each.tip, shown.Makes == each.making, func() { shown.Makes = each.making }))
		}
		page.fields.AddChild(app.flow(&page.width, makes...))
	}

	var buttons []widget.PreferredSizeLocateableWidget
	if shown.Group() == question.Alone {
		buttons = append(buttons, toggle("Starred", "A button of its own at the top", shown.Starred, func() { shown.Starred = !shown.Starred }))
	}
	buttons = append(buttons,
		app.button("Move up", "", theme.Button, theme.Text, page.again(func() { moveUp(app.questions, shown) })),
		app.button("Remove", "", theme.Button, theme.Text, func() {
			app.window.Ask(widgets.Question{
				Title: fmt.Sprintf("Remove %q?", shown.Name()), Text: "Answers it already gave stay.", Yes: "Remove", No: "Keep", Risky: true,
			}, page.again(func() { app.questions.Remove(shown.ID) }))
		}),
	)
	if shown.Group() == question.Alone {
		buttons = append(buttons, app.button("Try it…", "", theme.Accent, theme.OnKind, func() {
			page.collect()
			app.askQuestion(shown)
		}))
	}
	page.fields.AddChild(app.flow(&page.width, buttons...))
}

// flipKind adds or takes a kind a question is asked about; none left means
// any.
func flipKind(template *question.Template, kind part.Kind) {
	var kinds []part.Kind
	for _, each := range part.Kinds {
		if template.Fits(each) != (each == kind) {
			kinds = append(kinds, each)
		}
	}
	if len(kinds) == len(part.Kinds) {
		kinds = nil
	}
	template.Kinds = kinds
}

// moveUp puts a template before the one above it in its group.
func moveUp(list *question.List, template *question.Template) {
	at := slices.Index(list.Templates, template)
	for above := at - 1; above >= 0; above-- {
		if list.Templates[above].Group() == template.Group() {
			list.Templates[at], list.Templates[above] = list.Templates[above], list.Templates[at]
			return
		}
	}
}
