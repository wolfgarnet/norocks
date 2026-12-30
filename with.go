package main

import (
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/material"
)

// goesAlong is what goes with what is written on Start, told on a button
// beside Send, whose menu changes it.
type goesAlong struct {
	offered
	page   *homePage
	button *widget.Button
	// known are the documents of the project offered so far, so one that is
	// new is told from one the user left out.
	known []material.Material
	// pickedFor and pickSoon are as the box over the window has them.
	pickedFor string
	pickSoon  int
}

func (goes *goesAlong) reset() {
	goes.offers, goes.known, goes.pickedFor, goes.pickSoon = nil, nil, "", 1
}

// renew offers what the project has now, each as the user left it.
func (goes *goesAlong) renew() {
	app := goes.page.app
	// One taken away from what goes with everything goes from here too.
	before := slices.DeleteFunc(goes.offers, func(each *offer) bool {
		return each.material != nil && slices.ContainsFunc(goes.known, each.material.Same) && !slices.ContainsFunc(app.project.Materials, each.material.Same)
	})
	choice := chosen(before)
	for _, each := range app.project.Materials {
		if !slices.ContainsFunc(goes.known, each.Same) && !slices.ContainsFunc(choice.Materials, each.Same) {
			choice.Materials = append(choice.Materials, each)
		}
	}
	goes.known = slices.Clone(app.project.Materials)
	goes.offers = app.offers(along{tells: true, before: &choice})
	for _, each := range before {
		if each.material == nil {
			continue
		}
		place := slices.IndexFunc(goes.offers, func(made *offer) bool { return made.material != nil && made.material.Same(*each.material) })
		if place >= 0 {
			goes.offers[place] = each
		} else {
			goes.offers = append(goes.offers, each)
		}
	}
}

// poll picks for the text as it is written.
func (goes *goesAlong) poll() {
	if text := goes.page.editor.GetText(); text != goes.pickedFor {
		goes.pickedFor, goes.pickSoon = text, pickTicks
	}
	if goes.pickSoon == 0 {
		return
	}
	if goes.pickSoon--; goes.pickSoon == 0 && goes.pickFor(goes.page.app, goes.pickedFor, nil) {
		goes.show()
	}
}

// show tells it on the button. The page isn't made again for it, as the
// user may be writing.
func (goes *goesAlong) show() {
	goes.page.beside.rebuild()
	if goes.button == nil || goes.button.Text() == nil {
		return
	}
	goes.button.Text().Label = goes.label()
	goes.page.app.relayout()
}

// label says in a few words what goes along.
func (goes *goesAlong) label() string {
	var names []string
	var documents, texts []string
	for _, each := range goes.offers {
		switch {
		case !each.on:
		case each.short != "":
			names = append(names, each.short)
		case each.material.Path != "":
			documents = append(documents, each.label)
		default:
			texts = append(texts, each.label)
		}
	}
	if len(documents) > 0 {
		names = append(names, counted(len(documents), "document"))
	}
	if len(texts) > 0 {
		names = append(names, counted(len(texts), "other text"))
	}
	if len(names) == 0 {
		return "With: only your words ▼"
	}
	return "With: " + strings.Join(names, ", ") + " ▼"
}

func mark(name string, on bool) string {
	if on {
		return "✓ " + name
	}
	return name
}

// items turn each thing on or off, and add to them.
func (goes *goesAlong) items() []menu.Item {
	app := goes.page.app
	var items []menu.Item
	for _, each := range goes.offers {
		name := cut(each.label, 60)
		if each.picked {
			name += " · picked for you"
		}
		items = append(items, menu.Item{Name: mark(name, each.on), Run: func() {
			each.on, each.picked = !each.on, false
			goes.show()
		}})
	}
	if len(items) > 0 {
		items = append(items, menu.Separator)
	}
	items = append(items, goes.moreItems()...)
	if goes.page.beside.wide {
		items = append(items, menu.Item{Name: "Show it at the right", Run: func() { app.hideBeside(false) }})
	}
	return items
}

// moreItems add to what goes along, and read it as a whole.
func (goes *goesAlong) moreItems() []menu.Item {
	app := goes.page.app
	add := func(added material.Material) {
		if err := goes.take(added); err != nil {
			app.window.Notices.Notify(sentence(err.Error()))
			return
		}
		goes.show()
	}
	return append(app.addItems(add, func(problem string) { app.window.Notices.Notify(problem) }),
		menu.Separator, menu.Item{Name: mark("Pick documents for me", !app.project.NoPicking), Run: func() {
			app.project.NoPicking = !app.project.NoPicking
			goes.pickFor(app, goes.page.editor.GetText(), nil)
			goes.show()
		}},
		menu.Item{Name: "Read the whole prompt…", Run: goes.preview})
}

// preview shows what would be sent as it stands.
func (goes *goesAlong) preview() {
	app, text := goes.page.app, strings.TrimSpace(goes.page.editor.GetText())
	goes.pickFor(app, text, nil)
	goes.show()
	choice := chosen(goes.offers)
	asked, _ := app.newAnswer(goes.page.picked, nil, text, false)
	asked.Goes = choice
	if err := app.showPrompt(app.questionRequest(asked), choice.Materials); err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
	}
}

// showPrompt shows a request with its materials, as it would be sent.
func (app *app) showPrompt(request agent.Request, materials []material.Material) error {
	whole, err := app.compose(request, materials)
	if err != nil {
		return err
	}
	if whole, err = app.withOwn(whole); err != nil {
		return err
	}
	app.reader.open(read{title: "The whole prompt", lead: "Just what would be sent, with line breaks shown as such.", text: legible(whole)})
	return nil
}
