package main

import (
	"maps"
	"strings"

	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/component"
)

// saw keeps how the files of a component are that it is told of.
func (shown *componentsWindow) saw(one *component.Component, sums map[string]string) {
	one.Seen = sums
	if shown.listed == nil {
		return
	}
	if shown.listed.sums == nil {
		shown.listed.sums = map[string]string{}
	}
	maps.Copy(shown.listed.sums, sums)
}

// since is what changed in a component's files since it was told.
func (shown *componentsWindow) since(made *component.Map, one *component.Component) component.Change {
	if shown.listed == nil || shown.listed.err != nil {
		return component.Change{}
	}
	return one.Since(shown.filesOf(made, one), shown.listed.sums, !shown.listed.more)
}

// tellNow has a component told of its code as it is now: all of it anew where there was
// something before.
func (shown *componentsWindow) tellNow(made *component.Map, one *component.Component) {
	shown.tellOf(made, one, one.Telling() != nil, shown.since(made, one).Paths())
}

// stillFits takes what was told to hold of the code as it is now.
func (shown *componentsWindow) stillFits(made *component.Map, one *component.Component) {
	seen := map[string]string{}
	for _, each := range shown.filesOf(made, one) {
		if was, known := one.Seen[each.Path]; known {
			seen[each.Path] = was
		}
	}
	change := shown.since(made, one)
	maps.Copy(seen, codebase.Sums(made.Folder, append(change.Changed, change.New...)))
	shown.saw(one, seen)
	shown.build()
}

// addChanged says what of a component's code is otherwise since it was told.
func (shown *componentsWindow) addChanged(made *component.Map, one *component.Component) {
	change := shown.since(made, one)
	if change.Count() == 0 || shown.isOn(componentRun(one, tellingOf(one.Level))) {
		return
	}
	app, theme := shown.app, shown.app.palette
	var says []string
	for _, each := range []struct {
		what  string
		paths []string
	}{{"changed", change.Changed}, {"new", change.New}, {"gone", change.Gone}} {
		if len(each.paths) > 0 {
			says = append(says, counted(len(each.paths), "file")+" "+each.what+": "+brief(strings.Join(each.paths, ", "), 160))
		}
	}
	shown.body.AddChild(app.wrapped(app.strong, "The code has changed since this was explained", theme.Waits, &shown.inside),
		app.readable(app.small, strings.Join(says, "\n"), theme.Dim, &shown.inside),
		app.flow(&shown.inside,
			app.button("Look at it again", "This one only, of the code as it is now. What you asked stays", theme.Accent, theme.OnKind, func() { shown.tellNow(made, one) }),
			app.kit.FlatButton("What is here still fits", "Nothing is asked", func() { shown.stillFits(made, one) })))
}

// addNews says at the whole what is otherwise since, if anything.
func (shown *componentsWindow) addNews(made *component.Map, news []component.File) {
	app, theme := shown.app, shown.app.palette
	var says []string
	changed := 0
	for _, each := range made.Components {
		if shown.since(made, each).Count() > 0 {
			changed++
		}
	}
	if changed > 0 {
		says = append(says, counted(changed, "component")+" explained before the code changed")
	}
	if len(news) > 0 {
		says = append(says, counted(len(news), "new file")+" in no component")
	}
	if len(says) == 0 {
		return
	}
	shown.body.AddChild(app.wrapped(app.strong, "Since then: "+strings.Join(says, ", "), theme.Waits, &shown.inside))
	if len(news) > 0 {
		rows := app.column(0, app.kit.InsetsSimple(0))
		shown.addFileLines(rows, made, nil, news[:min(len(news), newsMost)])
		shown.body.AddChild(rows)
		if over := len(news) - newsMost; over > 0 {
			shown.body.AddChild(app.wrapped(app.small, "and "+counted(over, "file")+" more", theme.Dim, &shown.inside))
		}
		shown.body.AddChild(app.flow(&shown.inside, app.kit.FlatButton("They belong in none", "They aren't told of as new any more", func() {
			shown.change("They belong in none", func(made *component.Map) error {
				made.Settled(shown.known())
				return nil
			})
		})))
	}
}

// newsMost is how many new files are listed by themselves.
const newsMost = 8
