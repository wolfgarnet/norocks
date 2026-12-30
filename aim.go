package main

import (
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
)

// aimOf is what a session is about: what the user wrote of it, or else what the
// plan they agreed to leads to. A plan not agreed to yet says it itself.
func (app *app) aimOf(answer *question.Answer) part.Aim {
	if answer.Aim != nil {
		return *answer.Aim
	}
	job := app.board.Find(answer.Job())
	if job == nil || app.build(job.ID) == nil {
		return part.Aim{}
	}
	return part.Aim{Goal: job.Aim.Goal, LeftOut: job.Aim.LeftOut}
}

// addAim is the line over a session on what it is about, and what is for later;
// nothing while there is neither.
func (page *sessionPage) addAim(answer *question.Answer) {
	app, aim := page.app, page.app.aimOf(answer)
	var shown []widget.PreferredSizeLocateableWidget
	later := answer.ForLater()
	label := "For later · " + counted(len(later), "thing") + " ▼"
	if says := aimText(aim); says != "" {
		room := int(page.room() - 40*app.kit.Factor())
		if len(later) > 0 {
			room -= app.widthOf(label) + int(32*app.kit.Factor())
		}
		shown = append(shown, app.small.FlatButton(app.cutTo(says, room), says+"\nPress to change it", func() { app.writeAim(answer) }))
	}
	if len(later) > 0 {
		shown = append(shown, app.smallMenu(label, "What came up here and isn't what this is about", func() []menu.Item { return app.laterItems(answer) }))
	}
	if len(shown) > 0 {
		page.head.AddChild(app.flow(&page.bar, shown...))
	}
}

func aimText(aim part.Aim) string {
	var says []string
	if aim.Goal != "" {
		says = append(says, "Goal: "+strings.TrimRight(aim.Goal, "."))
	}
	if len(aim.LeftOut) > 0 {
		says = append(says, "Not now: "+strings.Join(aim.LeftOut, ", "))
	}
	return strings.Join(says, "  ·  ")
}

// writeAim has the user say what a session is about.
func (app *app) writeAim(answer *question.Answer) {
	aim := app.aimOf(answer)
	app.forms.Open(form.Form{
		Title: "What is this session about?", Submit: "Use it",
		Fields: []form.Field{
			{Name: "goal", Label: "Goal", Value: aim.Goal, Hint: "What it is to lead to", Description: "Claude stays with it, from the next thing you send. What else comes up is put aside for later. With nothing written, the plan's own goal counts."},
			{Name: "left", Label: "Not for now", Value: asField(aim.LeftOut), Hint: "Export, sound", Description: "With commas between, or semicolons where one has a comma in it."},
		},
	}, func(values form.Values) {
		made := part.Aim{Goal: strings.TrimSpace(values["goal"]), LeftOut: listOf(values["left"])}
		answer.Aim = &made
		if made.IsZero() {
			answer.Aim = nil
		}
		app.refresh()
	})
}

// asField and listOf are a list as it is written in a field, and back.
func asField(list []string) string {
	if strings.Contains(strings.Join(list, ""), ",") {
		return strings.Join(list, "; ") + strings.Repeat(";", max(0, 2-len(list)))
	}
	return strings.Join(list, ", ")
}

func listOf(text string) []string {
	between := ","
	if strings.Contains(text, ";") {
		between = ";"
	}
	var list []string
	for each := range strings.SplitSeq(text, between) {
		if each = strings.TrimSpace(each); each != "" {
			list = append(list, each)
		}
	}
	return list
}

// putAside keeps what came up beside a session's topic, and tells the user.
func (app *app) putAside(answer *question.Answer, texts []string) {
	count := 0
	for _, each := range texts {
		if answer.PutAside(each, app.now()) {
			count++
		}
	}
	if count > 0 {
		app.window.Notices.Notify("Put aside for later: " + counted(count, "thing"))
	}
}

// keepForLater does so with what a session's work left for later.
func (app *app) keepForLater(job string, report string) {
	for _, each := range app.project.Answers {
		if each.Job() == job {
			app.putAside(each, prompt.ForLater(report))
		}
	}
}

func (app *app) laterItems(answer *question.Answer) []menu.Item {
	var items []menu.Item
	for _, each := range answer.ForLater() {
		items = append(items, menu.Item{Name: brief(each.Text, 70), Items: []menu.Item{
			{Name: "Read it", Run: func() {
				app.reader.open(read{title: "For later", lead: "It came up in " + answer.Title, text: each.Text})
			}},
			{Name: "Make it a session", Run: func() { app.beginAside(answer, each) }},
			{Name: "Drop it", Run: func() {
				each.Dropped = true
				app.refresh()
			}},
		}})
	}
	return items
}

// beginAside asks for something put aside, in a session of its own.
func (app *app) beginAside(answer *question.Answer, aside *question.Aside) {
	asked, _ := app.newAnswer(nil, nil, aside.Text, false)
	asked.From, asked.Goes = answer.ID, answer.Goes
	aside.Became = asked.ID
	app.ask(asked)
}

// writtenAim is what the user wrote of the session a piece of work is from; nil
// for nothing.
func (app *app) writtenAim(job string) *part.Aim {
	for _, each := range app.project.Answers {
		if each.Job() == job {
			return each.Aim
		}
	}
	return nil
}
