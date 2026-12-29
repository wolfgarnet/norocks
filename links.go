package main

import (
	"errors"
	"fmt"
	stdimage "image"
	"image/color"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/prompt"
)

// linksProgress keys the text on the search for links among those on runs.
const linksProgress = "links"

// linksShown is how many links of a kind a card names; its menu has all.
const linksShown = 3

// linkableFrom is how many parts there are before their links are offered to
// be found.
const linkableFrom = 3

// errNoLinks is a search that found nothing new.
var errNoLinks = errors.New("no links beside those there are")

// addLinks shows what a part relates to, by how: each is a way to go there.
// One settled only says how many there are.
func (page *specifyPage) addLinks(onto *widget.Container, shown *part.Part, fill color.Color, settled bool) {
	app, theme := page.app, page.app.palette
	relations := app.board.Relations(shown.ID)
	if len(relations) == 0 {
		return
	}
	if settled {
		var count *widget.Button
		count = app.kit.FlatButton("Linked to "+counted(len(relations), "card")+" ▼", "What it relates to, and why (l)", func() {
			rect := count.GetWidget().Rect
			page.openLinks(shown.ID, stdimage.Pt(rect.Min.X, rect.Max.Y), false)
		})
		onto.AddChild(app.flow(&page.inside, count))
		return
	}
	for len(relations) > 0 {
		label := relations[0].Label(shown)
		count := 1
		for count < len(relations) && relations[count].Label(shown) == label {
			count++
		}
		same := relations[:count]
		relations = relations[count:]
		pill := app.pill(label, fill, theme.Dim)
		if same[0].Kind == part.Conflicts {
			pill = app.pill(label, theme.Risk, theme.OnKind)
		}
		row := []widget.PreferredSizeLocateableWidget{pill}
		for _, each := range same[:min(len(same), linksShown)] {
			row = append(row, app.kit.FlatButton("► "+brief(each.Other.Title, 44), linkTip(each), func() { app.goToPart(each.Other.ID) }))
		}
		if more := len(same) - linksShown; more > 0 {
			var rest *widget.Button
			rest = app.kit.FlatButton(fmt.Sprintf("%d more ▼", more), "All its links", func() {
				rect := rest.GetWidget().Rect
				page.openLinks(shown.ID, stdimage.Pt(rect.Min.X, rect.Max.Y), false)
			})
			row = append(row, rest)
		}
		onto.AddChild(app.flow(&page.inside, row...))
	}
}

// brief is a title on one line, of at most so many letters.
func brief(title string, letters int) string {
	return cut(strings.Join(strings.Fields(title), " "), letters)
}

// linkTip says why a link is there, and what is at its other end.
func linkTip(relation part.Relation) string {
	about := relation.Other.Kind.String() + ", " + relation.Other.State.String()
	if relation.Why == "" {
		return about
	}
	return relation.Why + " (" + about + ")"
}

// openLinks lists a part's links, and what can be done with them.
func (page *specifyPage) openLinks(id string, point stdimage.Point, byKeyboard bool) {
	page.pick(id)
	page.app.popup.Open(page.linkItems(id), point, page.app.root.GetWidget().Rect, byKeyboard)
}

func (page *specifyPage) linkItems(id string) []menu.Item {
	app := page.app
	shown := app.board.Find(id)
	if shown == nil {
		return nil
	}
	var items []menu.Item
	for _, each := range app.board.Relations(id) {
		under := []menu.Item{
			{Name: cut(linkTip(each), 120), Off: true},
			{Name: "Go to it", Run: func() { app.goToPart(each.Other.ID) }},
		}
		if !each.Fixed {
			under = append(under, menu.Item{Name: "Remove this link", Run: func() {
				page.relink(id, "Remove a link", func() error { return app.board.Unlink(id, each.Other.ID) })
			}})
		}
		items = append(items, menu.Item{Name: each.Label(shown) + ": " + brief(each.Other.Title, 60), Items: under})
	}
	if len(items) == 0 {
		items = append(items, menu.Item{Name: "Not linked to any card", Off: true})
	}
	items = append(items, menu.Separator, menu.Item{Name: "Add a link…", Run: func() { page.addLink(id) }})
	if !app.demo {
		items = append(items, menu.Item{Name: "Find the links of all cards", Run: app.findLinks})
	}
	return items
}

// relink changes a link, the part staying the one picked: how it is settled
// is as before.
func (page *specifyPage) relink(id string, name string, make func() error) {
	if err := page.app.change(name, make); err != nil {
		page.app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	page.picked = id
	page.app.refresh()
}

// The ways to link a part to another, as the user picks them.
const (
	linkComes     = "It comes from the other"
	linkDepends   = "It depends on the other"
	linkConflicts = "They conflict"
	linkShapes    = "The other depends on it"
)

// addLink asks what a part relates to, and how.
func (page *specifyPage) addLink(id string) {
	app := page.app
	shown := app.board.Find(id)
	if shown == nil {
		return
	}
	names, ids := app.linkable(shown)
	if len(names) == 0 {
		app.window.Notices.Notify("There is no other card to link it to")
		return
	}
	app.forms.Open(form.Form{
		Title: "Link: " + cut(shown.Title, 80), Submit: "Link",
		Fields: []form.Field{
			{Name: "how", Label: "How", Kind: form.Choice, Choices: []string{linkComes, linkDepends, linkConflicts, linkShapes}, Value: linkDepends, Required: true},
			{Name: "other", Label: "The other", Kind: form.Choice, Choices: names, Value: names[0], Required: true, Description: "A link there is between the two is replaced."},
			{Name: "why", Label: "Why", Hint: "In a few words, if you like"},
		},
	}, func(values form.Values) {
		other := ids[slices.Index(names, values["other"])]
		from, link := id, part.Link{Kind: part.DependsOn, To: other, Why: values["why"]}
		switch values["how"] {
		case linkComes:
			link.Kind = part.ComesFrom
		case linkConflicts:
			link.Kind = part.Conflicts
		case linkShapes:
			from, link.To = other, id
		}
		page.relink(id, "Add a link", func() error { return app.board.Link(from, link) })
	})
}

// linkable are the parts another can be linked to, those of its own scope
// first, each by a name of its own.
func (app *app) linkable(shown *part.Part) (names []string, ids []string) {
	add := func(near bool) {
		for _, each := range app.board.Parts {
			if (each.Scope == shown.Scope) != near || each == shown || each.State == part.Dropped || each.Parent == shown.ID || shown.Parent == each.ID {
				continue
			}
			plain := each.Kind.String() + ": " + brief(each.Title, 70)
			name := plain
			for count := 2; slices.Contains(names, name); count++ {
				name = fmt.Sprintf("%s (%d)", plain, count)
			}
			names, ids = append(names, name), append(ids, each.ID)
		}
	}
	add(true)
	add(false)
	return names, ids
}

// findLinks asks the agent how all the cards relate.
func (app *app) findLinks() {
	switch {
	case app.linking != nil:
		app.window.Notices.Notify("The agent is looking for the links already")
		return
	case !app.settling():
		app.window.Notices.Notify("The reply is still on its way")
		return
	case len(app.board.Parts) < 2:
		app.window.Notices.Notify("There are no cards to link yet")
		return
	case app.busy():
		return
	}
	told := app.toldIn("")
	told.Parts = app.board.Parts
	app.linkFailure = ""
	started, err := app.start(prompt.Links(told), nil)
	if err != nil {
		app.linkFailure = sentence(err.Error())
	} else {
		app.linking = started
	}
	app.refresh()
}

func (app *app) linkProgress() string {
	return fmt.Sprintf("Finding how the cards relate… %d s", app.seconds(app.linking))
}

func (app *app) stopLinks() {
	if app.linking != nil {
		app.linking.cancel()
		app.linking = nil
		app.refresh()
	}
}

// finishLinks puts the links found on the cards, all in one step to undo.
func (app *app) finishLinks(last agent.Event) {
	app.linking = nil
	found, err := map[string][]part.Link(nil), last.Err
	if err == nil {
		found, err = prompt.ReadLinks(last)
	}
	if err != nil {
		app.linkFailure = app.explain(err)
		app.refresh()
		return
	}
	app.linksSought = true
	count := 0
	err = app.change("Find the links", func() error {
		if count = app.board.LinkAll(found); count == 0 {
			return errNoLinks
		}
		return nil
	})
	if err != nil {
		app.window.Notices.Notify("Found no links beside those there are")
	} else {
		app.window.Notices.Notify("Found " + counted(count, "link") + ": remove one that is wrong from its card")
	}
	app.refresh()
}

// addLinkSearch offers to find the links while the cards have none, and says
// how the search goes.
func (page *specifyPage) addLinkSearch() {
	app, theme := page.app, page.app.palette
	switch {
	case app.linking != nil:
		holder := app.wrapped(app.kit, app.linkProgress(), theme.Dim, &page.bar)
		page.progress[linksProgress], _ = holder.Children()[0].(*widget.Text)
		page.footer.AddChild(holder, app.flow(&page.bar, app.button("Stop", "Nothing is changed", theme.Button, theme.Text, app.stopLinks)))
	case app.linkFailure != "":
		page.footer.AddChild(
			app.wrapped(app.kit, "The links were not found: "+app.linkFailure, theme.Risk, &page.bar),
			app.flow(&page.bar,
				app.button("Try again", "", theme.Accent, theme.OnKind, app.findLinks),
				app.button("Never mind", "", theme.Button, theme.Text, func() {
					app.linkFailure = ""
					app.refresh()
				}),
			))
	case !app.demo && !app.linksSought && app.settling() && len(app.board.Parts) >= linkableFrom && !app.board.Linked():
		page.footer.AddChild(app.flow(&page.bar, app.button("Find the links", "The agent reads the cards and says how they relate. You can remove what is wrong", theme.Button, theme.Text, app.findLinks)))
	}
}
