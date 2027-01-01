package main

import (
	"fmt"
	stdimage "image"
	"slices"

	"github.com/ebitenui/ebitenui/image"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/history"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/component"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/question"
)

// change divides or names the components otherwise, so that it can be undone.
func (shown *componentsWindow) change(name string, run func(made *component.Map) error) {
	made := shown.theMap()
	if made == nil {
		return
	}
	back := made.Shape()
	_, before := made.Divide(shown.known())
	if err := run(made); err != nil {
		shown.app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	made.LeaveOut(before, shown.known())
	shown.canUndo(name, made, back)
	shown.linger, shown.files, shown.images = 0, false, false
	shown.rebuild()
}

// canUndo keeps a step that was done. back puts all as it was before.
func (shown *componentsWindow) canUndo(name string, made *component.Map, back func()) {
	put := func(shape func()) func() {
		return func() {
			if shown.theMap() == made {
				shape()
			}
			shown.rebuild()
		}
	}
	shown.steps.Add(history.Step{Name: name, Undo: put(back), Redo: put(made.Shape())})
}

// naming asks for a name and a line. taken says a name can't be had.
func (shown *componentsWindow) naming(title string, submit string, name string, short string, taken func(name string) bool, run func(name string, short string)) {
	shown.app.forms.Open(form.Form{
		Title: title, Submit: submit,
		Fields: []form.Field{
			{Name: "name", Label: "What it is called", Value: name, Required: true, Check: func(value string) string {
				if taken(value) {
					return "There is one of that name beside it"
				}
				return ""
			}},
			{Name: "short", Label: "What it does, in a line", Value: short},
		},
	}, func(values form.Values) { run(oneLine(values["name"]), oneLine(values["short"])) })
}

func (shown *componentsWindow) rename(one *component.Component) {
	made := shown.theMap()
	holder, _ := made.Beside(one)
	shown.naming("Rename it", "Rename", one.Name, one.Short, func(name string) bool { return made.Taken(holder, name, one) }, func(name string, short string) {
		shown.change("Rename it", func(made *component.Map) error { return made.Rename(one, name, short) })
	})
}

func (shown *componentsWindow) merge(one *component.Component, other *component.Component) {
	made := shown.theMap()
	holder, _ := made.Beside(one)
	shown.naming("Join "+brief(one.Name, 40)+" and "+brief(other.Name, 40), "Join them", one.Name, one.Short,
		func(name string) bool { return made.Taken(holder, name, one, other) }, func(name string, short string) {
			shown.change("Join them", func(made *component.Map) error {
				both, err := made.Merge(one, other, name, short)
				if err == nil {
					made.Show(both)
				}
				return err
			})
		})
}

func (shown *componentsWindow) takeOut(one *component.Component) {
	shown.change("Take it out", func(made *component.Map) error {
		if err := made.TakeOut(one, shown.known()); err != nil {
			return err
		}
		made.Show(one)
		return nil
	})
}

func (shown *componentsWindow) remove(one *component.Component) {
	shown.change("Remove it", func(made *component.Map) error {
		holder, _ := made.Beside(one)
		if err := made.Remove(one); err != nil {
			return err
		}
		made.Show(holder)
		shown.app.window.Notices.Notify("Removed: Ctrl+Z brings it back")
		return nil
	})
}

func (shown *componentsWindow) move(holder *component.Component, file component.File, to *component.Component) {
	shown.change("Move the file", func(made *component.Map) error { return made.Move(holder, file, to, shown.known()) })
}

// moveToNew makes a component of a file, in holder or for nil beside the large ones.
func (shown *componentsWindow) moveToNew(holder *component.Component, file component.File) {
	made := shown.theMap()
	shown.naming("A component of its own", "Make it", "", "", func(name string) bool { return made.Taken(holder, name) }, func(name string, short string) {
		one := &component.Component{Name: name, Short: short, Renamed: true, Explained: guide.Explained{Level: guide.Plain}}
		shown.move(holder, file, one)
	})
}

// changeItems are what the user can make of a component.
func (shown *componentsWindow) changeItems(made *component.Map, one *component.Component) []menu.Item {
	holder, beside := made.Beside(one)
	items := []menu.Item{{Name: "Rename it…", Run: func() { shown.rename(one) }}}
	var others []menu.Item
	for _, each := range beside {
		if each != one {
			others = append(others, menu.Item{Name: each.Name, Run: func() { shown.merge(one, each) }})
		}
	}
	if len(others) > 0 {
		items = append(items, menu.Item{Name: "Join it with", Items: others})
	}
	if holder != nil {
		items = append(items, menu.Item{Name: "Take it out of " + brief(holder.Name, 40), Run: func() { shown.takeOut(one) }})
	}
	if one.Telling() != nil {
		items = append(items, menu.Separator, menu.Item{Name: "Explain it anew", Run: func() { shown.tellNow(made, one) }})
	}
	return append(items, menu.Separator, menu.Item{Name: "Remove it", Run: func() { shown.remove(one) }})
}

// fileItems are what can be done with a file of a component, or for nil one that is in none.
func (shown *componentsWindow) fileItems(made *component.Map, one *component.Component, file component.File) []menu.Item {
	app := shown.app
	items := []menu.Item{{Name: "Open it on the Code page", Run: func() {
		shown.close()
		app.lookInto(func() { app.browser.open(question.Place{File: file.Path}) })
	}}, menu.Separator}
	to := func(label string, holder *component.Component, all []*component.Component) {
		var places []menu.Item
		for _, each := range all {
			if each != one {
				places = append(places, menu.Item{Name: each.Name, Run: func() { shown.move(holder, file, each) }})
			}
		}
		places = append(places, menu.Separator, menu.Item{Name: "A new one…", Run: func() { shown.moveToNew(holder, file) }})
		items = append(items, menu.Item{Name: label, Items: places})
	}
	if one == nil {
		to("Put it in", nil, made.Components)
		return items
	}
	holder, beside := made.Beside(one)
	to("Move it to", holder, beside)
	if len(one.Parts) > 0 {
		to("Put it in the part", one, one.Parts)
	}
	return items
}

func (shown *componentsWindow) openFileMenu(made *component.Map, one *component.Component, file component.File) {
	app := shown.app
	app.popup.Open(shown.fileItems(made, one, file), stdimage.Pt(ebiten.CursorPosition()), app.root.GetWidget().Rect, false)
}

// addSuggested is how Claude would divide what the user divided otherwise, for them to take.
func (shown *componentsWindow) addSuggested(made *component.Map, holder *component.Component) {
	suggested := made.SuggestedIn(holder)
	if len(suggested) == 0 {
		return
	}
	app, theme := shown.app, shown.app.palette
	box := app.column(8, app.kit.InsetsSimple(12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(theme.Raised, theme.Waits, int(pieceRadius*scale), max(1, int(scale)))
	})
	inside := &slot{width: shown.inside.width - int(24*app.kit.Factor())}
	box.AddChild(app.wrapped(app.strong, "Claude would divide it otherwise", theme.Strong, inside),
		app.wrapped(app.small, "It is as you made it until you take this. What was told of those that are as they were stays.", theme.Dim, inside))
	of := made.Split(holder, suggested, shown.known())
	for index, was := range made.Matched(holder, suggested) {
		each, says := suggested[index], "new"
		name := each.Name
		if was != nil {
			name, says = was.Name, "as it is"
		}
		box.AddChild(app.wrapped(app.kit, fmt.Sprintf("%s · %s, %s", name, counted(len(of[each]), "file"), says), theme.Text, inside))
	}
	box.AddChild(app.flow(inside,
		app.button("Take this", "It can be undone", theme.Accent, theme.OnKind, func() {
			shown.change("Take what Claude suggests", func(made *component.Map) error {
				made.Take(holder, suggested)
				return nil
			})
		}),
		app.kit.FlatButton("Keep mine", "", func() {
			shown.change("Keep mine", func(made *component.Map) error {
				made.Suggest(holder, nil)
				return nil
			})
		})))
	shown.body.AddChild(box)
}

// took says what came of looking again.
func (shown *componentsWindow) took(made *component.Map, holder *component.Component, found []*component.Component) component.Outcome {
	had := len(made.In(holder)) > 0
	outcome := made.Found(holder, found)
	if had {
		switch outcome {
		case component.AsItWas:
			shown.app.window.Notices.Notify("Claude finds the same as before")
		case component.OnlySuggested:
			shown.app.window.Notices.Notify("Claude would divide it otherwise: it is yours to take")
		}
	}
	return outcome
}

// usersOwn are those the user made as they are, for Claude to know of when it looks again.
func usersOwn(made *component.Map, holder *component.Component) []*component.Component {
	if made == nil {
		return nil
	}
	all := made.In(holder)
	if made.OwnIn(holder) || slices.ContainsFunc(all, func(each *component.Component) bool { return each.Renamed }) {
		return all
	}
	return nil
}
