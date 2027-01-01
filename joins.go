package main

import (
	"fmt"
	stdimage "image"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/component"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
)

// joinsRun is the name of finding how all that is in a component is joined, or for nil the
// large ones.
func joinsRun(holder *component.Component) string {
	if holder == nil {
		return "joins"
	}
	return componentRun(holder, "joins")
}

// joinsDue says it can be looked at, and wasn't.
func (shown *componentsWindow) joinsDue(made *component.Map, holder *component.Component) bool {
	return len(made.In(holder)) > 1 && made.JoinsOf(holder) == nil && !shown.isOn(joinsRun(holder)) &&
		!shown.isOn(findingOf) && (holder == nil || !shown.isOn(componentRun(holder, insideOf)))
}

// join has Claude find which of the components makes use of which.
func (shown *componentsWindow) join(made *component.Map, holder *component.Component) {
	among, names := made.In(holder), namesOf(made.In(holder))
	files := func(one *component.Component) []component.File { return shown.filesOf(made, one) }
	shown.ask(joinsRun(holder), "finding what uses what", prompt.Joins(made, holder, files), func(last agent.Event) error {
		if !component.Same(among, made.In(holder)) || !slices.Equal(names, namesOf(among)) {
			return nil // it is of parts that are others now, and is looked at again
		}
		joins, err := prompt.ReadJoins(last, among, files, func(spot part.Spot) bool { return !shown.app.excerpt("", spot).gone })
		if err != nil {
			return err
		}
		made.Join(holder, joins)
		return nil
	})
}

func namesOf(all []*component.Component) []string {
	var names []string
	for _, each := range all {
		names = append(names, each.Name)
	}
	return names
}

// addJoins draws how all that is in a component is joined, each to be pressed to go there.
func (shown *componentsWindow) addJoins(made *component.Map, holder *component.Component) {
	app, theme := shown.app, shown.app.palette
	shown.addRun(shown.body, &shown.inside, joinsRun(holder), func() { shown.join(made, holder) })
	joins := made.JoinsOf(holder)
	if joins == nil {
		return
	}
	among := made.In(holder)
	say := func(text string) {
		shown.body.AddChild(app.wrapped(app.small, text, theme.Dim, &shown.inside))
	}
	figure, alone := joins.Figure(among)
	if figure == nil {
		say("Claude found nothing that shows one of these using another.")
	} else {
		shown.body.AddChild(app.wrapped(app.strong, "What uses what", theme.Strong, &shown.inside), app.joinsChart(figure, &shown.inside, func(name string) {
			for _, each := range among {
				if each.Name == name {
					shown.goOn(made, each)
					return
				}
			}
		}))
		say("An arrow leads from one that uses another to the one it uses. Press one to go to it.")
	}
	if len(alone) > 0 {
		say("Joined with none of the others: " + strings.Join(alone, ", ") + ".")
	}
	if joins.Unshown > 0 {
		say(counted(joins.Unshown, "more use") + " named by Claude, but not drawn: the code for it wasn't found.")
	}
	stale := 0
	for _, each := range joins.Uses {
		if app.excerpt("", each.Code).gone {
			stale++
		}
	}
	if stale > 0 && !shown.isOn(joinsRun(holder)) {
		shown.body.AddChild(app.wrapped(app.kit, "The code behind "+counted(stale, "arrow")+" has changed since.", theme.Waits, &shown.inside),
			app.flow(&shown.inside, app.button("Look at the arrows again", "These stay until then", theme.Button, theme.Text, func() { shown.join(made, holder) })))
	}
	var places []part.Spot
	for _, each := range joins.Uses {
		place := each.Code
		place.Note = useSays(each)
		places = append(places, place)
	}
	if len(places) > 0 {
		shown.body.AddChild(app.flow(&shown.inside, app.kit.FlatButton("Show it in the code · "+counted(len(places), "place"), "The line behind each arrow, one after another", func() {
			app.browser.explain("What uses what", places)
		})))
	}
}

// useSays is a use in words.
func useSays(use component.Use) string {
	return fmt.Sprintf("%s uses %s: %s", use.From, use.To, use.Says)
}

// joinsChart is the components and what they use, drawn.
func (app *app) joinsChart(figure *part.Figure, within *slot, picked func(name string)) *chart {
	made := app.chartFigure(figure, within)
	made.layout.plain = true
	made.GetWidget().MouseButtonClickedEvent.AddHandler(func(given any) {
		click, ok := given.(*widget.WidgetMouseButtonClickedEventArgs)
		if !ok || click.Button != ebiten.MouseButtonLeft {
			return
		}
		if at := made.stepAt(stdimage.Pt(ebiten.CursorPosition())); at >= 0 {
			picked(figure.Rows[at].Name)
		}
	})
	return made
}

// addUses says what a component uses of those beside it, and what uses it.
func (shown *componentsWindow) addUses(made *component.Map, one *component.Component) {
	app := shown.app
	holder, beside := made.Beside(one)
	uses, used := made.JoinsOf(holder).Of(one.Name)
	add := func(label string, all []component.Use, other func(use component.Use) string) {
		if len(all) == 0 {
			return
		}
		row := []widget.PreferredSizeLocateableWidget{app.wrapped(app.small, label, app.palette.Dim, &slot{})}
		for _, use := range all {
			for _, each := range beside {
				if each.Name == other(use) {
					row = append(row, app.kit.FlatButton(each.Name, useSays(use), func() { shown.goOn(made, each) }))
				}
			}
		}
		shown.body.AddChild(app.flow(&shown.inside, row...))
	}
	add("Uses", uses, func(use component.Use) string { return use.To })
	add("Used by", used, func(use component.Use) string { return use.From })
}
