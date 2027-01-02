package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"unicode"

	stdimage "image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/kit"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
)

// basisLetters is how many letters a place has at least that shows something.
const basisLetters = 6

// settlesNothing is what is picked when a way on is about nothing a kit has to be settled.
const settlesNothing = "None of these"

// kitOf is the kit an idea is designed with; nil for none, also when it is gone.
func (app *app) kitOf(answer *question.Answer) *kit.Kit {
	if answer == nil || !answer.Idea || answer.Kit == "" {
		return nil
	}
	return app.project.Kits.Find(answer.Kit)
}

// design opens the box for an idea of something to make with a kit.
func (app *app) design(made kit.Kit) {
	app.openQuestion(exploring, nil, boxed{
		title: "Design: " + made.Name, kit: made.ID,
		text: "What is the idea? Half a sentence is enough. Claude goes by the kit's guide and examples.",
	})
}

// designWith has an idea go by a kit from now on, or with "" by none.
func (app *app) designWith(answer *question.Answer, id string) {
	answer.Kit = id
	if id != "" {
		app.window.Notices.Notify("Claude goes by this kit from the next thing you send")
	}
	app.refresh()
}

// taken puts to the test what is said of what it takes, and what each way on is about. Only
// where the app finds the place, in what the kit goes by, is something shown or said.
func (app *app) taken(answer *question.Answer, made *prompt.Explored) {
	kit := app.kitOf(answer)
	for index := range made.Ways {
		way := made.Ways[index].Way
		if kit == nil {
			way.Takes, way.Basis, way.About = "", nil, ""
			continue
		}
		if way.About = kitSettles(kit, way.About); way.Takes != question.AsShown && way.Takes != question.AsSaid {
			way.Basis = nil
			continue
		}
		guide, example := false, false
		if basis, ok := app.found(way.Basis); ok {
			way.Basis = &basis
			guide, example = kit.Shows(basis.File)
		}
		switch {
		case guide:
			way.Takes = question.AsSaid
		case example:
			way.Takes = question.AsShown
		default:
			way.Takes, way.Basis = question.Likely, nil
		}
	}
	if kit == nil {
		return
	}
	for title, about := range made.Sorted {
		if about = kitSettles(kit, about); about != "" {
			answer.Sort(title, about)
		}
	}
}

// found looks for a place that is to show something; false when it isn't there, or shows
// nothing. It gets the whole lines its words are in.
func (app *app) found(place *part.Spot) (part.Spot, bool) {
	if place == nil || app.project.Folder == "" || !tellsSomething(*place) {
		return part.Spot{}, false
	}
	if place.IsImage() {
		return *place, !app.excerpt("", *place).gone
	}
	source, err := codebase.Read(app.project.Folder, place.File)
	if err != nil {
		return part.Spot{}, false
	}
	return place.Quoted(source)
}

// tellsSomething says a place can show anything: a bracket by itself is found everywhere.
func tellsSomething(place part.Spot) bool {
	letters := 0
	for _, each := range place.Text {
		if unicode.IsLetter(each) || unicode.IsDigit(each) {
			letters++
		}
	}
	return place.IsImage() || letters >= basisLetters
}

// kitSettles is what of a kit's is meant; "" for none of it.
func kitSettles(kit *kit.Kit, said string) string {
	for _, each := range kit.Settles {
		if strings.EqualFold(each, strings.TrimSpace(said)) {
			return each
		}
	}
	return ""
}

func (theme *colours) takesColour(takes question.Takes) color.Color {
	switch takes {
	case question.AsShown, question.AsSaid:
		return theme.Done
	case question.NewCode:
		return theme.Risk
	}
	return theme.Note
}

// takesPills are what a way on takes, with where that stands, and what it settles.
func (app *app) takesPills(section *question.Section) []widget.PreferredSizeLocateableWidget {
	way := section.Way
	var pills []widget.PreferredSizeLocateableWidget
	if way.Takes != "" {
		pills = append(pills, app.pill(way.Takes.String(), mix(app.palette.takesColour(way.Takes), app.palette.Raised, 0.25), app.palette.Text))
	}
	if way.Basis != nil {
		basis := *way.Basis
		pills = append(pills, app.small.FlatButton("Where…", "Shows it in "+basis.File, func() { app.showBasis(section.Title, basis) }))
	}
	if way.About != "" {
		pills = append(pills, app.pill("Settles: "+way.About, mix(app.palette.Accent, app.palette.Raised, 0.15), app.palette.Text))
	}
	return pills
}

func (app *app) showBasis(title string, basis part.Spot) {
	if basis.IsImage() {
		app.openImage(basis)
		return
	}
	app.browser.explain(title, []part.Spot{basis})
}

// takesItems are what can be done about a way on that needs new code.
func (app *app) takesItems(answer *question.Answer, path []int) []menu.Item {
	section := answer.Section(path...)
	if kit := app.kitOf(answer); kit == nil || section.Way.Takes != question.NewCode {
		return nil
	}
	return []menu.Item{
		{Name: "Another way, without new code", Run: func() {
			if app.canPart(answer) {
				app.exploreAs(answer, "Find another way to do this, one that needs no new code: "+section.Says(), question.Partner)
			}
		}},
		{Name: "Have the new code made…", Run: func() { app.askForCode(answer, path) }},
	}
}

// askForCode has what the kit can't do made as work of its own, once the user has seen how it
// is asked for.
func (app *app) askForCode(answer *question.Answer, path []int) {
	section, kit := answer.Section(path...), app.kitOf(answer)
	if section == nil || kit == nil {
		return
	}
	says := strings.TrimRight(oneLine(section.Title+" "+section.Body), ".")
	app.forms.Open(form.Form{
		Title: "New code for it", Submit: "Ask for it",
		Fields: []form.Field{{Name: "asks", Label: "What should be possible", Value: says, Required: true, Description: "A session of its own, with a plan first. The idea stays as it is."}},
	}, func(values form.Values) {
		app.workOf(answer, fmt.Sprintf("It should be possible to make this with what the project calls a %s, and it can't be done without new code:\n\n%s\n\nMake it possible in general, and not for one alone. Don't make the thing itself.", kit.Name, values["asks"]))
	})
}

// settleItems say what a way on settles, for the user to put right.
func (app *app) settleItems(answer *question.Answer, path []int) []menu.Item {
	kit := app.kitOf(answer)
	if kit == nil || len(kit.Settles) == 0 {
		return nil
	}
	way := answer.Section(path...).Way
	var items []menu.Item
	for _, each := range append(slices.Clone(kit.Settles), settlesNothing) {
		about := each
		if each == settlesNothing {
			about = ""
		}
		name := each
		if way.About == about {
			name = "✓ " + name
		}
		items = append(items, menu.Item{Name: name, Run: func() {
			app.settleWay(answer, path, "What it settles", func(section *question.Section) { section.Way.About = about })
		}})
	}
	return []menu.Item{{Name: "It settles", Items: items}}
}

var facetSays = map[question.FacetState]string{
	question.Unsettled: "Nothing is agreed on about it yet",
	question.Leaning:   "There is a maybe",
	question.Settled:   "Something is agreed on",
	question.Clashing:  "What is agreed on was said to go against something else",
}

func (app *app) facetLook(state question.FacetState) (glyph, color.Color) {
	switch state {
	case question.Settled:
		return markDone, app.palette.Done
	case question.Clashing:
		return markChanged, app.palette.Risk
	case question.Leaning:
		return markReview, app.palette.Text
	}
	return markWaiting, app.palette.Dim
}

// facetItems are what can be done about something that is to be settled.
func (app *app) facetItems(answer *question.Answer, facet question.Facet) []menu.Item {
	items := []menu.Item{{Name: "Think about this", Run: func() {
		if app.canPart(answer) {
			app.exploreAs(answer, "Let us settle this: "+facet.Name, question.Partner)
		}
	}}}
	for index, each := range facet.Ways {
		if index == 0 {
			items = append(items, menu.Separator)
		}
		items = append(items, menu.Item{Name: brief(each.Section.Says(), 70), Items: app.soFarItems(answer, each.Path)})
	}
	return items
}

// kitItems are the kits an idea can go by.
func (app *app) kitItems(answer *question.Answer) []menu.Item {
	var items []menu.Item
	now := app.kitOf(answer)
	for _, each := range app.project.Kits.Kits {
		name := each.Name
		if now != nil && now.ID == each.ID {
			name = "✓ " + name
		}
		items = append(items, menu.Item{Name: name, Run: func() { app.designWith(answer, each.ID) }})
	}
	if now != nil {
		items = append(items, menu.Item{Name: "Without a kit", Run: func() { app.designWith(answer, "") }})
	}
	if len(items) > 0 {
		items = append(items, menu.Separator, menu.Item{Name: "Show the kits", Run: func() { app.lookInto(func() { app.show(onMaking) }) }})
	}
	return items
}

// designItems are the same and what is to be settled, where there is no room for the list.
func (app *app) designItems(answer *question.Answer) []menu.Item {
	kits := app.kitItems(answer)
	if len(kits) == 0 {
		return nil
	}
	now := app.kitOf(answer)
	if now == nil {
		return []menu.Item{{Name: "Design it with a kit", Items: kits}, menu.Separator}
	}
	items := []menu.Item{{Name: "Kit: " + now.Name, Items: kits}}
	if facets := answer.Facets(now.Settles); len(facets) > 0 {
		var inside []menu.Item
		for _, each := range facets {
			inside = append(inside, menu.Item{Name: each.Name + ": " + strings.ToLower(facetSays[each.State]), Items: app.facetItems(answer, each)})
		}
		items = append(items, menu.Item{Name: "To settle", Items: inside})
	}
	return append(items, menu.Separator)
}

// addDesign is the kit an idea goes by and how far what it has to settle is.
func (list *besideList) addDesign(answer *question.Answer) {
	app := list.app
	kits := app.kitItems(answer)
	if len(kits) == 0 {
		return
	}
	now := app.kitOf(answer)
	label := "Design it with a kit ▼"
	if now != nil {
		label = "Kit: " + brief(now.Name, 24) + " ▼"
	}
	list.content.AddChild(app.flow(&list.inside, app.smallMenu(label, "What the project can make without new code: Claude then goes by its guide and examples", func() []menu.Item { return app.kitItems(answer) })))
	if now == nil {
		return
	}
	list.content.AddChild(app.flow(&list.inside, app.kit.FlatButton(walkThrough+"…", "One example from begin to end, to see where the idea doesn't say what happens", func() { app.askWalk(answer) })))
	if len(now.Settles) == 0 {
		return
	}
	facets := answer.Facets(now.Settles)
	done := 0
	for _, each := range facets {
		if each.State == question.Settled {
			done++
		}
	}
	list.content.AddChild(app.wrapped(app.strong, fmt.Sprintf("To settle · %d of %d", done, len(facets)), app.palette.Text, &list.inside))
	for _, each := range facets {
		mark, ink := app.facetLook(each.State)
		list.addMarked(nil, app.icon(mark, ink), each.Name, facetSays[each.State], false, func() {
			app.popup.Open(app.facetItems(answer, each), stdimage.Pt(ebiten.CursorPosition()), app.root.GetWidget().Rect, false)
		})
	}
}
