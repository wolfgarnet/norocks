package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/history"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/question"
)

// canPart says an idea can take another path now, and tells the user when not: a
// reply on its way belongs to the path it was asked on.
func (app *app) canPart(answer *question.Answer) bool {
	if app.stage(answer) == exploringIt {
		return true
	}
	app.window.Notices.Notify("Claude is at this path now: wait for it, or stop it")
	return false
}

// goPath shows another path of an idea.
func (app *app) goPath(answer *question.Answer, id int) {
	if app.session.current != answer.ID {
		app.openSession(answer.ID)
	}
	if answer.At == id || !app.canPart(answer) {
		return
	}
	answer.At = id
	page := app.session
	page.historyOf, page.sought = "", ""
	page.news.forget()
	app.refresh()
}

// partWay explores a way on apart from the rest, or where it has ways to go, each
// of these. The first is begun at once, the others when the user goes there.
func (app *app) partWay(answer *question.Answer, path []int) {
	section := answer.Section(path...)
	if section == nil || section.Way == nil || !app.canPart(answer) {
		return
	}
	choices := []string{""}
	if section.Way.Kind == question.Fork && len(section.Way.Choices) > 0 {
		choices = section.Way.Choices
	}
	first := 0
	for _, each := range choices {
		made := answer.Parted(path, each)
		if made == nil {
			made = answer.Part(path, each, app.now())
		}
		if first == 0 {
			first = made.ID
		}
	}
	app.goPath(answer, first)
	if answer.LastOn(first) < 0 {
		app.explore(answer, "")
	}
}

// joinPaths begins a path that brings two together.
func (app *app) joinPaths(answer *question.Answer, one int, other int) {
	if !app.canPart(answer) {
		return
	}
	made := answer.Join(one, other, app.now())
	app.goPath(answer, made.ID)
	app.explore(answer, "")
}

// pathStep does something with an idea's paths that can be undone.
func (app *app) pathStep(answer *question.Answer, name string, change func()) {
	type state struct {
		at    int
		rests map[int]bool
		ways  map[int]question.Way
	}
	id := answer.ID
	take := func() state {
		made := state{at: answer.At, rests: map[int]bool{}, ways: map[int]question.Way{}}
		for _, each := range answer.Paths {
			made.rests[each.ID] = each.Rests
			if section := answer.Section(each.Of...); section != nil && section.Way != nil {
				made.ways[each.ID] = *section.Way
			}
		}
		return made
	}
	put := func(shown state) func() {
		return func() {
			answer := app.answer(id)
			if answer == nil {
				return
			}
			for _, each := range answer.Paths {
				rests, known := shown.rests[each.ID]
				if !known {
					continue // it is newer
				}
				each.Rests = rests
				if section := answer.Section(each.Of...); section != nil && section.Way != nil {
					*section.Way = shown.ways[each.ID]
				}
			}
			if app.stage(answer) == exploringIt {
				answer.At = shown.at
			}
			app.session.news.forget()
			app.refresh()
		}
	}
	before := take()
	change()
	app.steps.Add(history.Step{Name: name, Undo: put(before), Redo: put(take())})
	app.refresh()
}

func (app *app) restPath(answer *question.Answer, id int, rests bool) {
	path := answer.Path(id)
	if path == nil {
		return
	}
	app.pathStep(answer, "Let a path rest", func() { path.Rests = rests })
}

// choosePath goes on with one of several, and lets the others rest. A fork they
// are from is answered by that.
func (app *app) choosePath(answer *question.Answer, id int, among []int) {
	if !app.canPart(answer) {
		return
	}
	app.pathStep(answer, "Go on with a path", func() {
		for _, each := range among {
			if path := answer.Path(each); path != nil {
				path.Rests = each != id
			}
		}
		if chosen := answer.Path(id); chosen != nil && slices.Equal(answer.Rivals(id), among) {
			if section := answer.Section(chosen.Of...); section != nil && section.Way != nil {
				section.Way.Stand, section.Way.Said = question.Agreed, chosen.Choice
			}
		}
		app.goPath(answer, id)
	})
}

// comparePaths shows paths side by side, to go on with one or bring two together.
func (app *app) comparePaths(answer *question.Answer, ids []int) {
	shown := read{title: "Side by side", lead: "What came of each by itself. What they share isn't here", text: answer.Compared(ids), markdown: true}
	for _, each := range ids {
		shown.offers = append(shown.offers, readOffer{"Go on with " + brief(answer.PathName(each), 28), func() { app.choosePath(answer, each, ids) }})
	}
	if len(ids) == 2 {
		shown.offers = append(shown.offers, readOffer{"Bring them together", func() { app.joinPaths(answer, ids[0], ids[1]) }})
	}
	app.reader.open(shown)
}

func (app *app) renamePath(answer *question.Answer, id int) {
	path := answer.Path(id)
	if path == nil {
		return
	}
	app.forms.Open(form.Form{
		Title: "Name the path", Submit: "Rename",
		Fields: []form.Field{{Name: "name", Label: "Name", Value: path.Name, Required: true}},
	}, func(values form.Values) {
		path.Name = values["name"]
		app.refresh()
	})
}

// pathItems are what can be done with the paths of an idea, from the one on show.
func (app *app) pathItems(answer *question.Answer) []menu.Item {
	var items, compared, joined []menu.Item
	for _, id := range answer.PathIDs() {
		name := brief(answer.PathName(id), 60)
		if path := answer.Path(id); path != nil && path.Rests {
			name += "  ·  rests"
		}
		if id == answer.At {
			items = append(items, menu.Item{Name: "✓ " + name, Run: func() {}})
			continue
		}
		items = append(items, menu.Item{Name: name, Run: func() { app.goPath(answer, id) }})
		if id != 0 && answer.At != 0 {
			compared = append(compared, menu.Item{Name: name, Run: func() { app.comparePaths(answer, []int{answer.At, id}) }})
		}
		joined = append(joined, menu.Item{Name: name, Run: func() { app.joinPaths(answer, answer.At, id) }})
	}
	items = append(items, menu.Separator, menu.Item{Name: "The map", Run: func() { app.showMap(answer) }})
	if rivals := answer.Rivals(answer.At); len(rivals) > 2 {
		compared = append([]menu.Item{{Name: "All of this fork", Run: func() { app.comparePaths(answer, rivals) }}}, compared...)
	}
	if len(compared) > 0 {
		items = append(items, menu.Item{Name: "Compare with", Items: compared})
	}
	if len(joined) > 0 {
		items = append(items, menu.Item{Name: "Bring together with", Items: joined})
	}
	if path := answer.Path(answer.At); path != nil {
		rests := "Let this path rest"
		if path.Rests {
			rests = "Take this path up again"
		}
		items = append(items,
			menu.Item{Name: rests, Run: func() { app.restPath(answer, path.ID, !path.Rests) }},
			menu.Item{Name: "Rename this path…", Run: func() { app.renamePath(answer, path.ID) }})
	}
	return items
}

// addPath says which path of an idea is on show, over it all.
func (page *sessionPage) addPath(answer *question.Answer) {
	app := page.app
	if !answer.Idea {
		return
	}
	says := "Thinking together"
	if answer.Listens {
		says = "Claude only listens"
	}
	shown := []widget.PreferredSizeLocateableWidget{app.pillIn(app.small, says, app.palette.Iteration, app.palette.OnKind)}
	if len(answer.Paths) == 0 {
		page.head.AddChild(app.flow(&page.bar, append(shown, app.wrapped(app.small, "Nothing is planned or built here", app.palette.Dim, &slot{}))...))
		return
	}
	shown = append(shown,
		app.smallMenu("Path: "+brief(answer.PathName(answer.At), 50)+" ▼", "The other paths, and what can be done with them", func() []menu.Item { return app.pathItems(answer) }),
		app.small.FlatButton("The map", "All the paths, and what each came to", func() { app.showMap(answer) }),
	)
	if rivals := answer.Rivals(answer.At); rivals != nil {
		shown = append(shown, app.small.FlatButton("Compare", "Side by side with the others of the same fork", func() { app.comparePaths(answer, rivals) }))
	}
	page.head.AddChild(app.flow(&page.bar, shown...))
}

// beginPath is a path nothing was asked on yet.
func (page *sessionPage) beginPath(answer *question.Answer) {
	app, path := page.app, answer.Path(answer.At)
	if path == nil {
		return
	}
	page.lead("A path of its own", false)
	page.large(path.Name)
	page.say("Claude hasn't been asked about it yet. What was agreed on before it parted counts here too.", app.palette.Text)
	page.offers(page.foot, page.main("Explore it", "Claude gives ways to go on along this path", func() {
		written := page.editor.GetText()
		page.editor.SetText("")
		app.explore(answer, written)
	}))
	page.write(answer.ID, "Or say what you want of it first")
}

// partedItems lead to the paths a way on is explored on.
func (app *app) partedItems(answer *question.Answer, path []int) []menu.Item {
	var items []menu.Item
	for _, each := range answer.Paths {
		if slices.Equal(each.Of, path) {
			items = append(items, menu.Item{Name: "→ " + brief(each.Name, 50), Run: func() { app.goPath(answer, each.ID) }})
		}
	}
	return items
}

// inWordsShort is what came of a path, in a few words.
func inWordsShort(answer *question.Answer, id int) string {
	came, says := answer.Came(id), []string(nil)
	for _, each := range []struct {
		count int
		name  string
	}{{len(came.Agreed), "agreed"}, {len(came.Maybe), "maybe"}, {len(came.Open), "open"}} {
		if each.count > 0 {
			says = append(says, fmt.Sprintf("%d %s", each.count, each.name))
		}
	}
	if answer.LastOn(id) < 0 {
		says = []string{"not begun"}
	}
	if path := answer.Path(id); path != nil && path.Rests {
		says = append([]string{"rests"}, says...)
	}
	return strings.Join(says, " · ")
}
