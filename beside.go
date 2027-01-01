package main

import (
	"cmp"
	"fmt"
	stdimage "image"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/component"
	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
)

const (
	// besideWidth is the least and besideMost the most the list at the right
	// takes, before scaling, and besideGap what is left between.
	besideWidth = 210
	besideMost  = 320
	besideGap   = 16
	// looksShown is how much of what was looked at is listed.
	looksShown = 12
)

// goesLine is a thing the agent goes by.
type goesLine struct {
	mark glyph
	name string
	tip  string
	on   bool
	// toggle leaves it out or takes it along; nil for what always goes.
	toggle func()
	// open shows what it says.
	open func()
}

// goesBy is all the agent goes by for what is on show.
type goesBy struct {
	// cards are what was decided in the session, above it all; all shows every
	// card, nil for a screen that has none.
	cards []*part.Part
	all   func()
	lines []goesLine
	// idea is the idea that is explored, whose state is above it all; nil for none.
	idea *question.Answer
	// add is what the menu to add more has; nil for none.
	add func() []menu.Item
	// looked is what it looked at by itself, and made the work it did that
	// in; nil for none.
	looked material.Looks
	made   *build.Build
	// step is the step of a spec it is for; nil for none.
	step *question.Step
	// component is the one it is about; nil for none.
	component *component.Component
}

// besideList is the list at the right of a calm screen.
type besideList struct {
	app *app
	by  func() goesBy
	// looked is what was looked at, told by itself as it is asked often; nil
	// for nothing.
	looked    func() material.Looks
	container *widget.Container
	content   *widget.Container
	scroll    *widgets.Scroll
	inside    slot
	// wide says there is room for it, as last measured.
	wide bool
	// known is what was looked at as last shown.
	known material.Looks
}

func newBesideList(app *app, by func() goesBy) *besideList {
	list := &besideList{app: app, by: by}
	list.content = app.column(4, app.kit.Insets(0, 8, 20, 12))
	list.scroll = app.kit.Scroll(list.content)
	list.container = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
	)))
	list.container.AddChild(list.scroll)
	return list
}

// shows says the list is on the screen.
func (list *besideList) shows() bool {
	return list.wide && list.app.wantsBeside()
}

// poll follows the window's width, and what the agent looks at. True says
// the screen has to be made again, as the list came or went.
func (list *besideList) poll(rect stdimage.Rectangle) bool {
	_, beside := list.app.places(rect, true)
	wide := !beside.Empty()
	if rect.Dx() > 0 && wide != list.wide {
		list.wide = wide
		return true
	}
	if list.shows() && list.looked != nil && !slices.Equal(list.known, list.looked()) {
		list.rebuild()
	}
	return false
}

func (list *besideList) rebuild() {
	offset := list.scroll.Offset()
	list.content.RemoveChildren()
	list.known = nil
	if !list.shows() {
		return
	}
	app, by := list.app, list.by()
	list.known = by.looked
	hide := app.kit.FlatButton("×", "Hide this. More ▼ brings it back", func() { app.hideBeside(true) })
	head := func(name string, last widget.PreferredSizeLocateableWidget) {
		list.content.AddChild(app.ends(app.column(0, app.kit.InsetsSimple(0)), app.wrapped(app.kit, name, app.palette.Dim, &slot{}), last))
	}
	if by.idea != nil {
		head("The idea so far", hide)
		list.addIdea(by.idea)
		head("\nClaude goes by", app.column(0, app.kit.InsetsSimple(0)))
	} else if by.all != nil {
		head("Decided here", hide)
		list.addCards(by)
		head("\nClaude goes by", app.column(0, app.kit.InsetsSimple(0)))
	} else {
		head("Claude goes by", hide)
	}
	for _, each := range by.lines {
		mark, tip := "✓", "Always goes along"
		if each.toggle != nil {
			tip = "Leave it out, from the next thing you send"
			if !each.on {
				mark, tip = "+", "Take it along, from the next thing you send"
			}
		}
		list.addLine(app.kit.FlatButton(mark, tip, each.toggle), each.mark, each.name, each.tip, each.open)
	}
	if len(by.lines) == 0 {
		list.content.AddChild(app.wrapped(app.kit, "Only your words", app.palette.Text, &list.inside))
	}
	if by.add != nil {
		list.content.AddChild(app.flow(&list.inside, app.menuButton("Add ▼", "Something more for Claude to go by", by.add)))
	}
	list.addStep(by.step)
	list.addComponent(by.component)
	list.addLooked(by)
	list.scroll.ScrollBy(offset - list.scroll.Offset())
	app.relayout()
}

// addCards are the cards of the session, each to go to.
func (list *besideList) addCards(by goesBy) {
	app := list.app
	for _, each := range by.cards[:min(len(by.cards), decidedShown)] {
		mark, ink, state := app.cardLook(each)
		tip := strings.TrimSpace("Shows it in the conversation\n" + state)
		list.addMarked(nil, app.icon(mark, ink), cardLine(each), tip, app.session.sought == each.ID, func() { app.session.seek(each.ID) })
	}
	all := "All cards"
	if more := len(by.cards) - decidedShown; more > 0 {
		all = fmt.Sprintf("All cards, %d more", more)
	}
	list.content.AddChild(app.flow(&list.inside, app.kit.FlatButton(all, "Every card of this, and how they relate", by.all)))
}

// addLine is a line: a mark to press, and a name to read what it stands
// for.
func (list *besideList) addLine(pressed *widget.Button, mark glyph, name string, tip string, open func()) {
	ink := list.app.palette.Dim
	if mark == markChanged {
		ink = list.app.palette.Agent
	}
	list.addMarked(pressed, list.app.icon(mark, ink), name, tip, false, open)
}

// addMarked is the same with an icon as it is. marked says the user is at it.
func (list *besideList) addMarked(pressed *widget.Button, icon *widget.Graphic, name string, tip string, marked bool, open func()) {
	app := list.app
	size := int(24 * app.kit.Factor())
	room := cmp.Or(list.inside.width, int(besideWidth*app.kit.Factor())) - 2*size - int(24*app.kit.Factor())
	line := []widget.PreferredSizeLocateableWidget{icon}
	if pressed != nil {
		pressed.GetWidget().MinWidth = size
		line = append([]widget.PreferredSizeLocateableWidget{pressed}, line...)
	}
	if marked {
		room -= int(20 * app.kit.Factor()) // its letters are heavier, with more beside them
	}
	shown := app.cutTo(name, room)
	if shown != name {
		tip = strings.TrimSpace(name + "\n" + tip)
	}
	row := widget.NewContainer(widget.ContainerOpts.Layout(app.kit.GridLayout(4, 0,
		widget.GridLayoutOpts.Columns(len(line)+1), widget.GridLayoutOpts.Stretch(make([]bool, len(line)+1), []bool{false}),
	)))
	button := app.kit.FlatButton(shown, tip, open)
	if marked {
		button = app.button(shown, tip, app.palette.Accent, app.palette.OnKind, open)
	}
	row.AddChild(append(line, button)...)
	list.content.AddChild(row)
}

func (app *app) widthOf(value string) int {
	length, _ := text.Measure(value, *app.kit.TextFace(), 0)
	return int(length)
}

// cutTo cuts a text to a width.
func (app *app) cutTo(value string, width int) string {
	face := *app.kit.TextFace()
	letters := []rune(value)
	for kept := len(letters); kept > 1; kept-- {
		shown := string(letters[:kept])
		if kept < len(letters) {
			shown += "…"
		}
		if length, _ := text.Measure(shown, face, 0); int(length) < width {
			return shown
		}
	}
	return value
}

// addLooked is what the agent looked at by itself.
func (list *besideList) addLooked(by goesBy) {
	app := list.app
	if len(by.looked) == 0 {
		return
	}
	list.content.AddChild(app.wrapped(app.kit, "\nIt has looked at", app.palette.Dim, &list.inside))
	for _, each := range by.looked[:min(len(by.looked), looksShown)] {
		switch {
		case each.Skill != "":
			list.addLine(nil, markSkill, "Used the skill "+each.Skill, "", nil)
		case each.Search != "":
			list.addLine(nil, markSearch, "Searched for "+each.Search, "", nil)
		case each.Changed:
			list.addLine(nil, markChanged, filepath.Base(each.Path), each.Path+"\nChanged: shows what", func() { app.showChanges(by.made) })
		default:
			list.addLine(nil, markDocument, filepath.Base(each.Path), each.Path, app.openerOf(each.Path))
		}
	}
	if more := len(by.looked) - looksShown; more > 0 {
		list.content.AddChild(app.flow(&list.inside, app.kit.FlatButton(fmt.Sprintf("… and %d more", more), "", func() {
			var out strings.Builder
			for _, each := range by.looked {
				switch {
				case each.Skill != "":
					out.WriteString("Used the skill " + each.Skill + "\n")
				case each.Search != "":
					out.WriteString("Searched for " + each.Search + "\n")
				case each.Changed:
					out.WriteString(each.Path + "  (changed)\n")
				default:
					out.WriteString(each.Path + "\n")
				}
			}
			app.reader.open(read{title: "It has looked at", lead: "The latest first", text: out.String()})
		})))
	}
}

// openerOf shows a file of the application; nil for one that isn't there.
func (app *app) openerOf(path string) func() {
	if app.project.Folder == "" || filepath.IsAbs(path) {
		return nil
	}
	return func() {
		app.lookInto(func() { app.browser.open(question.Place{File: filepath.ToSlash(path)}) })
	}
}

// lookInto goes to another page from a session, which going back returns
// to.
func (app *app) lookInto(run func()) {
	from := app.page
	run()
	app.returning = from == onSession && app.page != onSession
}

func (app *app) hideBeside(hide bool) {
	app.project.HideBeside = hide
	app.refresh()
}

// besideItems are the same as a menu, where the list isn't shown.
func (app *app) besideItems(list *besideList) []menu.Item {
	by := list.by()
	var items []menu.Item
	for _, each := range by.lines {
		name := cut(each.name, 60)
		if each.on {
			name = "✓ " + name
		}
		items = append(items, menu.Item{Name: name, Off: each.toggle == nil, Run: each.toggle})
	}
	if by.add != nil {
		items = append(items, menu.Item{Name: "Add", Items: by.add()})
	}
	if list.wide && app.project.HideBeside {
		items = append(items, menu.Separator, menu.Item{Name: "Show it at the right", Run: func() { app.hideBeside(false) }})
	}
	return items
}

// lineOf is an offer as a line. flip is what pressing its mark does.
func (app *app) lineOf(each *offer, flip func()) goesLine {
	line := goesLine{mark: markDocument, name: each.label, tip: each.tip, on: each.on, toggle: flip}
	switch {
	case each.material != nil:
		if each.picked {
			line.tip = strings.TrimSpace(line.tip + "\nPress the mark to leave it out")
		}
		shown := *each.material
		line.open = func() {
			text, err := shown.Read()
			if err != nil {
				app.window.Notices.Notify(sentence(err.Error()))
				return
			}
			app.reader.open(read{title: shown.Name, lead: shown.Path, text: text})
		}
	case each.short == "the description":
		line.mark = markWords
		line.open = func() {
			app.reader.open(read{title: "The description", lead: "What the app is, in your words", text: app.describe.editor.GetText()})
		}
	case each.short == "the spec":
		line.mark = markSpec
		line.name = fmt.Sprintf("The spec · %s", counted(len(app.board.In("").Parts), "card"))
		line.open = func() { app.session.readSpec() }
	default:
		line.mark = markCode
		line.name = "The code · " + filepath.Base(app.project.Folder)
		line.tip = app.project.Folder + "\nClaude looks up what it needs in it"
		line.open = func() { app.lookInto(func() { app.show(onCode) }) }
	}
	return line
}

// goesBy is what goes along with what is written on Start.
func (page *homePage) goesBy() goesBy {
	app := page.app
	var by goesBy
	for _, each := range page.goes.offers {
		by.lines = append(by.lines, app.lineOf(each, func() {
			each.on, each.picked = !each.on, false
			page.goes.show()
		}))
	}
	by.lines = append(append(by.lines, app.railLines()...), app.ownLines()...)
	by.add = page.goes.moreItems
	return by
}

// goesBy is what the session, or the spec, on show rests on.
func (page *sessionPage) goesBy() goesBy {
	app := page.app
	if page.spec {
		return page.specGoesBy()
	}
	answer := app.answer(page.current)
	if answer == nil {
		return goesBy{}
	}
	made := app.build(answer.Job())
	by := goesBy{looked: page.looked(), made: made, step: answer.Step, component: app.componentOf(answer)}
	if answer.Idea {
		by.idea = answer
	}
	if job := answer.Job(); app.board.Find(job) != nil {
		by.cards, by.all = app.decidedHere(answer), func() { app.showScope(job) }
	}
	offers := app.offers(along{tells: true, before: &answer.Goes})
	for _, each := range page.leftOut[answer.ID] {
		if !slices.ContainsFunc(offers, func(made *offer) bool { return made.material != nil && made.material.Same(each) }) {
			offers = append(offers, offerOf(each, false))
		}
	}
	for _, each := range offers {
		flip := func() {
			each.on = !each.on
			if each.material != nil && !each.on {
				page.leaveOut(answer.ID, *each.material)
			}
			answer.Goes = chosen(offers)
			page.beside.rebuild()
		}
		if made != nil && (each.material == nil || slices.ContainsFunc(made.Given, each.material.Same)) {
			flip = nil // the agent at work has it, and can't be made to forget it
			each.on = each.material != nil || each.on
		}
		by.lines = append(by.lines, app.lineOf(each, flip))
	}
	by.lines = append(append(by.lines, app.railLines()...), app.ownLines()...)
	by.add = func() []menu.Item {
		return app.addItems(func(added material.Material) {
			if _, err := added.Read(); err != nil {
				app.window.Notices.Notify(sentence(err.Error()))
				return
			}
			if !slices.ContainsFunc(answer.Goes.Materials, added.Same) {
				answer.Goes.Materials = append(slices.Clone(answer.Goes.Materials), added)
			}
			app.window.Notices.Notify("Goes along with the next thing you send here")
			page.beside.rebuild()
		}, func(problem string) { app.window.Notices.Notify(problem) })
	}
	return by
}

// looked is what the agent looked at for what is on show: in the work, once
// there is some.
func (page *sessionPage) looked() material.Looks {
	app := page.app
	if page.spec {
		return app.project.Looked[page.scope]
	}
	answer := app.answer(page.current)
	if answer == nil {
		return nil
	}
	if made := app.build(answer.Job()); made != nil {
		return app.lookedIn(made)
	}
	return answer.Looked
}

func (page *sessionPage) leaveOut(id string, left material.Material) {
	if page.leftOut == nil {
		page.leftOut = map[string][]material.Material{}
	}
	if !slices.ContainsFunc(page.leftOut[id], left.Same) {
		page.leftOut[id] = append(page.leftOut[id], left)
	}
}

// specGoesBy is what the spec rests on: what goes with everything in the
// project.
func (page *sessionPage) specGoesBy() goesBy {
	app := page.app
	by := goesBy{looked: page.looked()}
	for _, each := range app.offers(along{tells: true}) {
		var flip func()
		if each.material != nil {
			flip = func() { app.dropDocument(*each.material) }
		}
		by.lines = append(by.lines, app.lineOf(each, flip))
	}
	by.lines = append(append(by.lines, app.railLines()...), app.ownLines()...)
	by.add = func() []menu.Item {
		return []menu.Item{{Name: "A document, for everything in this project…", Run: func() { app.pickDocument(app.addDocument) }}}
	}
	return by
}

// lookedIn is what was looked at in work, with what it changed in other ways
// than by opening it, as with a command.
func (app *app) lookedIn(made *build.Build) material.Looks {
	looked := made.Looked
	for _, each := range app.seen(made).changes {
		if !slices.ContainsFunc(looked, func(look material.Look) bool { return look.Path == each.Path && look.Changed }) {
			looked = looked.Add(material.Look{Path: each.Path, Changed: true})
		}
	}
	return looked
}

// lookIn is a look of the agent's as it is kept: the file from the folder it
// worked in.
func lookIn(folder string, look agent.Look) material.Look {
	made := material.Look{Path: look.Path, Search: look.Search, Changed: look.Changed, Skill: look.Skill}
	if look.Path == "" || folder == "" {
		return made
	}
	for _, each := range []string{folder, resolved(folder)} {
		if inside, err := filepath.Rel(each, look.Path); err == nil && filepath.IsLocal(inside) {
			made.Path = inside
			break
		}
	}
	return made
}

func resolved(folder string) string {
	if real, err := filepath.EvalSymlinks(folder); err == nil {
		return real
	}
	return folder
}

// keepsFor has what the agent looks at in a run be kept where the run is
// about.
func (app *app) keepsFor(run *asking, scope string, folder string) {
	job := scope
	if id, reviewed := part.Reviewed(scope); reviewed {
		job = id
	}
	run.keep = func(look agent.Look) {
		kept := lookIn(folder, look)
		if made := app.build(job); made != nil {
			made.Looked = made.Looked.Add(kept)
			return
		}
		if answer := app.answerOf(job); answer != nil {
			answer.Looked = answer.Looked.Add(kept)
			return
		}
		if app.project.Looked == nil {
			app.project.Looked = map[string]material.Looks{}
		}
		app.project.Looked[scope] = app.project.Looked[scope].Add(kept)
	}
}

// answerOf is what a job was asked for in; nil for none.
func (app *app) answerOf(job string) *question.Answer {
	for _, each := range app.project.Answers {
		if job != "" && slices.Contains(each.Jobs, job) {
			return each
		}
	}
	return nil
}

// goesFor is what goes along with work: what the user chose where they asked
// for it, or what goes with everything.
func (app *app) goesFor(id string) material.Choice {
	if answer := app.answerOf(id); answer != nil {
		return answer.Goes
	}
	return material.Choice{Materials: app.project.Materials}
}

// leaveOut takes what the user left out from what the agent is told.
func leaveOut(told prompt.Project, goes material.Choice) prompt.Project {
	if goes.NoDescription {
		told.Description, told.Before = "", ""
	}
	if goes.NoSpec {
		told.Parts = slices.DeleteFunc(slices.Clone(told.Parts), func(each *part.Part) bool { return each.Scope == "" })
	}
	return told
}

// due are the documents the agent at work hasn't been given.
func (app *app) due(id string, given []material.Material) []material.Material {
	return slices.DeleteFunc(slices.Clone(app.goesFor(id).Materials), func(each material.Material) bool { return slices.ContainsFunc(given, each.Same) })
}

// withDocuments adds what documents say to what the agent at work is told.
func (app *app) withDocuments(said string, documents []material.Material) (string, error) {
	whole, err := app.compose(agent.Request{Prompt: said}, documents)
	if err != nil {
		return "", err
	}
	return whole.Prompt, nil
}
