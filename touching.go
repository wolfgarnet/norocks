package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/component"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/seek"
)

// touched is a component that files were changed of.
type touched struct {
	one   *component.Component
	count int
	// parts are the names of those inside it that were.
	parts []string
}

// touches says which of the large components some changes are in, the most first, and how
// many of the files are in none. Files that are new go by the folder they are in.
func (app *app) touches(changes []build.Change) ([]touched, int) {
	made := app.components.theMap()
	if made == nil || len(changes) == 0 {
		return nil, 0
	}
	var files []component.File
	for _, each := range changes {
		files = append(files, component.File{Path: each.Path})
	}
	of, left := made.Divide(files)
	var all []touched
	for _, each := range made.Components {
		if len(of[each]) == 0 {
			continue
		}
		one := touched{one: each, count: len(of[each])}
		inside := component.Among(each.Parts, of[each])
		for _, part := range each.Parts {
			if len(inside[part]) > 0 {
				one.parts = append(one.parts, part.Name)
			}
		}
		all = append(all, one)
	}
	slices.SortStableFunc(all, func(one touched, other touched) int { return other.count - one.count })
	return all, len(left)
}

// addTouched names the components some changes are in, each to go to. before is run when
// one is pressed.
func (app *app) addTouched(onto *widget.Container, changes []build.Change, within *slot, before func()) {
	all, left := app.touches(changes)
	if len(all) == 0 {
		return
	}
	row := []widget.PreferredSizeLocateableWidget{app.besideWords("In the components")}
	for _, each := range all {
		tip := "Shows it"
		if len(each.parts) > 0 {
			tip = "In it: " + strings.Join(each.parts, ", ")
		}
		row = append(row, app.kit.FlatButton(fmt.Sprintf("%s · %s", brief(each.one.Name, 40), counted(each.count, "file")), tip, func() {
			before()
			app.components.openAt(each.one)
		}))
	}
	if left > 0 {
		row = append(row, app.besideWords("and "+counted(left, "file")+" in none"))
	}
	onto.AddChild(app.flow(within, row...))
}

// openAt shows a component.
func (shown *componentsWindow) openAt(one *component.Component) {
	if made := shown.theMap(); made != nil {
		made.Show(one)
		shown.files, shown.images, shown.asked = false, false, false
		shown.open()
	}
}

// sessionsMost is how many of the sessions about a component are named with it.
const sessionsMost = 4

// addSessions leads to the sessions about a component, the latest first.
func (shown *componentsWindow) addSessions(one *component.Component) {
	app := shown.app
	row := []widget.PreferredSizeLocateableWidget{app.besideWords("Talked about in")}
	for _, each := range slices.Backward(app.project.Answers) {
		if each.Component != one.ID || one.ID == 0 || each.Discarded || len(row) > sessionsMost {
			continue
		}
		state, _ := app.standing(each)
		row = append(row, app.kit.FlatButton(brief(each.Title, 50), "Goes to the session: "+state, func() {
			shown.close()
			app.openSession(each.ID)
		}))
	}
	if len(row) > 1 {
		shown.body.AddChild(app.flow(&shown.inside, row...))
	}
}

// componentOf is the component a session is about; nil for none, or one that is gone.
func (app *app) componentOf(answer *question.Answer) *component.Component {
	if made := app.components.theMap(); made != nil && answer.Component != 0 {
		return made.Find(answer.Component)
	}
	return nil
}

// addComponent leads from a session to the component it is about.
func (list *besideList) addComponent(one *component.Component) {
	if one == nil {
		return
	}
	app := list.app
	list.content.AddChild(app.wrapped(app.strong, "A component", app.palette.Text, &list.inside))
	list.addMarked(nil, app.icon(markCode, app.palette.Accent), one.Name, "Shows it", false, func() { app.components.openAt(one) })
}

// components are what the application is made of, as far as it was looked inside.
func (box *searchBox) components() []thing {
	app, made := box.app, box.app.components.theMap()
	if made == nil {
		return nil
	}
	var things []thing
	var add func(within []*component.Component, holder string)
	add = func(within []*component.Component, holder string) {
		for _, each := range within {
			text := []string{each.Short}
			for level := guide.Simplest; level <= guide.Technical; level++ {
				if told := each.Told[level]; told != nil {
					text = append(text, told.Text)
				}
			}
			for _, asked := range each.Thread {
				text = append(text, asked.Asked, asked.Text)
			}
			hint := "component"
			if holder != "" {
				hint = "part of " + brief(holder, 30)
			}
			things = append(things, thing{name: each.Name, hint: hint, text: seek.Of(strings.Join(text, "\n")), open: func(seek.Found) { app.components.openAt(each) }})
			add(each.Parts, each.Name)
		}
	}
	add(made.Components, "")
	return things
}
