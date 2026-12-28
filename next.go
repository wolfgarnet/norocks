package main

import (
	"fmt"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

// namedAtMost is how many of the parts about to be accepted are named.
const namedAtMost = 14

// nextButtons are the ways to go on from what is presented: accept it, or
// see where things stand.
func (app *app) nextButtons(presented []*part.Part) []widget.PreferredSizeLocateableWidget {
	theme := app.palette
	var buttons []widget.PreferredSizeLocateableWidget
	var ids []string
	for _, each := range presented {
		if each.Acceptable() {
			ids = append(ids, each.ID)
		}
	}
	if len(ids) > 0 && app.settling() {
		buttons = append(buttons, app.button(fmt.Sprintf("Accept what is presented · %d…", len(ids)), "Lists what it will accept first", theme.Button, theme.Text, func() { app.acceptAll(ids) }))
	}
	if len(app.board.In(app.scope()).Parts) > 0 {
		buttons = append(buttons, app.kit.FlatButton("Recap", "What is agreed, and what is still needed (Ctrl+R)", app.recap))
	}
	return buttons
}

// acceptAll accepts parts once the user has seen which.
func (app *app) acceptAll(ids []string) {
	var lines []string
	for _, id := range ids {
		if found := app.board.Find(id); found != nil {
			lines = append(lines, "·  "+found.Kind.String()+": "+cut(found.Title, 80))
		}
	}
	if more := len(lines) - namedAtMost; more > 0 {
		lines = append(lines[:namedAtMost], fmt.Sprintf("… and %d more", more))
	}
	text := strings.Join(lines, "\n")
	if left := app.board.In(app.scope()).Waiting(part.Question); left > 0 {
		text += "\n\nNot answered by this: " + counted(left, "question") + "."
	}
	title := "Accept " + counted(len(ids), "part")
	if app.scope() == "" {
		title += " into the spec"
	}
	app.window.Ask(widgets.Question{Title: title + "?", Text: text, Yes: "Accept", No: "Not yet"}, func() {
		count := 0
		err := app.change("Accept what is presented", func() (err error) {
			count, err = app.board.AcceptAll(ids)
			return err
		})
		if err != nil {
			app.window.Notices.Notify(sentence(err.Error()))
		} else {
			app.window.Notices.Notify("Accepted " + counted(count, "part") + ". Ctrl+Z takes it back")
		}
		app.specify.pickNext()
		app.refresh()
	})
}

// recap shows what is agreed and what is needed.
func (app *app) recap() {
	within := app.board.In(app.scope())
	if len(within.Parts) == 0 {
		app.window.Notices.Notify("There is nothing to recap yet")
		return
	}
	shown := read{title: "Where we are", lead: app.board.ScopeName(app.scope()), text: within.Recap(), markdown: true}
	for _, each := range within.Parts {
		if each.Asks() {
			shown.next, shown.nextRun = "Go to the first that needs you", func() {
				app.goToPart(each.ID)
			}
			break
		}
	}
	app.reader.open(shown)
}

// partsOf are the parts of the spec made of an answer.
func (app *app) partsOf(answer *question.Answer) []*part.Part {
	var found []*part.Part
	var look func(sections []question.Section)
	look = func(sections []question.Section) {
		for _, each := range sections {
			if made := app.board.Find(each.Part); made != nil {
				found = append(found, made)
			}
			look(each.Under)
		}
	}
	for _, turn := range answer.Turns {
		look(turn.Sections)
	}
	return found
}
