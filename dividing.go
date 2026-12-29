package main

import (
	"fmt"
	"slices"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/productmanager/prompt"
	"github.com/wolfgarnet/productmanager/question"
)

// makeDividing asks whether what was asked for is part of the work there is.
// Until then nothing in its plan changes.
func (page *sessionPage) makeDividing(answer *question.Answer) {
	app, theme := page.app, page.app.palette
	held, last := answer.Held, answer.Last()
	page.addYou(last.Asked, last.When)
	page.large("Is this part of the same work?")
	page.say("Claude takes it to be something else than "+app.board.Find(answer.Job()).Title+":", theme.Text)
	page.say(held.Title, theme.Strong)
	if held.Meaning != "" {
		page.say(held.Meaning, theme.Text)
	}
	page.say("The plan you have stays as it is until you say.", theme.Dim)
	page.offers(page.foot,
		page.main("Its own piece of work", "It gets a session of its own, and the plan here stays as it is", func() {
			app.divide(answer, prompt.Response{Title: held.Title, Meaning: held.Meaning, Large: held.Large, Work: held.Parts})
			app.refresh()
		}),
		page.other("Part of this one", "Claude plans the two as one. The plan before is kept", func() {
			if app.busy() {
				app.window.Notices.Notify("Claude has too much to do now. Try again in a moment")
				return
			}
			answer.Held, last.Same = nil, true
			app.runQuestion(answer)
		}),
		page.other("Never mind", "Leaves it out", func() {
			answer.Held = nil
			answer.Turns = answer.Turns[:len(answer.Turns)-1]
			page.onWork = true
			app.refresh()
		}),
	)
}

// divide gives what was asked for last a session of its own, and shows it when
// the one it was asked in is on show.
func (app *app) divide(answer *question.Answer, work prompt.Response) {
	turn := answer.Last()
	made := question.Ask(app.project.Answers, &question.Template{Title: work.Title}, turn.Asked, app.now())
	if made.Title == "" {
		made.Title = brief(turn.Asked, 60)
	}
	made.Free, made.From, made.Changed = true, answer.ID, app.now()
	made.Goes, made.Looked = answer.Goes, slices.Clone(answer.Looked)
	made.Turns[0].When = turn.When
	app.project.Answers = append(app.project.Answers, made)
	answer.Held, turn.Led = nil, made.ID
	app.takeResponse(made, work)
	if app.page == onSession && !app.session.spec && app.session.current == answer.ID {
		app.openSession(made.ID)
		app.window.Notices.Notify("This is a piece of work of its own now")
		return
	}
	app.unseen[made.ID] = true
}

// addBecame tells what became of something asked for, where it was asked.
func (page *sessionPage) addBecame(onto *widget.Container, answer *question.Answer, turn *question.Turn) {
	app, theme := page.app, page.app.palette
	if turn.Led != "" {
		led := app.answer(turn.Led)
		if led == nil {
			onto.AddChild(app.wrapped(app.kit, "This became a piece of work of its own, which is removed since.", theme.Dim, &page.theirs))
			return
		}
		onto.AddChild(app.wrapped(app.kit, "This is a piece of work of its own.", theme.Text, &page.theirs))
		onto.AddChild(app.flow(&page.theirs, page.other("Go to "+brief(led.Title, 40), "Shows its session", func() { app.openSession(led.ID) })))
		return
	}
	steps, accepted := turn.Before.Steps()
	text, label := fmt.Sprintf("This took the place of a plan with %s", counted(steps, "step")), "Bring back the plan before"
	if turn.Newer {
		text, label = fmt.Sprintf("You brought back the plan before. The newer one has %s", counted(steps, "step")), "Bring back the newer plan"
	}
	if accepted > 0 {
		text += fmt.Sprintf(", %d of them accepted", accepted)
	}
	onto.AddChild(app.wrapped(app.small, text+".", theme.Dim, &page.theirs))
	if app.openJob(answer) == "" || app.answering[answer.ID] != nil || answer.Held != nil {
		return
	}
	onto.AddChild(app.flow(&page.theirs, app.small.FlatButton(label, "The two change places, so neither is lost", func() { app.swapPlans(answer, turn) })))
}

// swapPlans puts the plan a turn keeps in place of the one there is, which is
// kept there instead.
func (app *app) swapPlans(answer *question.Answer, turn *question.Turn) {
	job := app.openJob(answer)
	if job == "" {
		return
	}
	now := app.board.Keep(job)
	app.board.PutBack(job, turn.Before)
	turn.Before, turn.Newer = now, !turn.Newer
	app.steps.Clear() // what was done before was done to the other plan
	answer.Changed = app.now()
	app.session.onWork = true
	app.lookAt(job)
	app.refresh()
}
