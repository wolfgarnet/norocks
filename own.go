package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/material"
	"github.com/wolfgarnet/productmanager/prompt"
)

// withOwn is a request with the user's own CLAUDE.md and skills, where the
// project has them used for answers and plans too.
func (app *app) withOwn(request agent.Request) (agent.Request, error) {
	if !app.project.Agent.Own {
		return request, nil
	}
	settings, folder := app.agent(), app.project.Folder
	var files []material.Material
	for _, each := range settings.Instructions(folder) {
		files = append(files, material.Material{Name: app.shortOwn(each), Path: each})
	}
	rules, err := material.Gather(files)
	if err != nil {
		return agent.Request{}, err
	}
	request.Skills = settings.Skills(folder)
	return prompt.Own(request, rules), nil
}

// shortOwn is a file of the user's from the application's folder, or whole.
func (app *app) shortOwn(path string) string {
	if inside, err := filepath.Rel(app.project.Folder, path); err == nil && filepath.IsLocal(inside) {
		return inside
	}
	return shortPath(path)
}

// ownLines are the same in the list of what the agent goes by.
func (app *app) ownLines() []goesLine {
	if !app.project.Agent.Own {
		return nil
	}
	settings, folder := app.agent(), app.project.Folder
	var lines []goesLine
	for _, each := range settings.Instructions(folder) {
		lines = append(lines, goesLine{mark: markWords, name: "Your " + app.shortOwn(each), tip: each + "\nTurned off in Settings", on: true, open: func() {
			text, err := material.OfFile(each).Read()
			if err != nil {
				app.window.Notices.Notify(sentence(err.Error()))
				return
			}
			app.reader.open(read{title: filepath.Base(each), lead: each, text: text})
		}})
	}
	if skills := settings.Skills(folder); len(skills) > 0 {
		lines = append(lines, goesLine{mark: markSkill, name: fmt.Sprintf("Your skills · %d", len(skills)), tip: "Used when one fits what is asked\nTurned off in Settings", on: true, open: func() { app.reader.open(skillsText(skills)) }})
	}
	return lines
}

func skillsText(skills []agent.Skill) read {
	var text strings.Builder
	for _, each := range skills {
		text.WriteString(strings.TrimSpace(each.Name+"\n"+each.Says) + "\n\n")
	}
	return read{title: "Your skills", lead: "Claude uses one when it fits what is asked. In answers and plans it can only read, so what one would run is left out", text: strings.TrimSpace(text.String())}
}

// addOwn is where that is chosen, with what there is to use.
func (page *settingsPage) addOwn() {
	app, theme := page.app, page.app.palette
	box := page.box(theme.Decision, "Your skills and CLAUDE.md, in answers and plans too")
	settings, folder := app.agent(), app.project.Folder
	var there []string
	for _, each := range settings.Instructions(folder) {
		there = append(there, app.shortOwn(each))
	}
	skills := settings.Skills(folder)
	if len(skills) > 0 {
		there = append(there, counted(len(skills), "skill"))
	}
	found := "Found: " + strings.Join(there, ", ")
	if len(there) == 0 {
		found = "None are found in this account or the application's folder"
	}
	box.AddChild(
		app.wrapped(app.kit, "The work itself always uses them. On, answers and plans follow them as well, and still only read: nothing a skill holds is run. Each thing asked then takes a little more to send. Skills of plugins are not included.", theme.Dim, &page.inside),
		app.wrapped(app.kit, found, theme.Text, &page.inside),
	)
	use := func(own bool) func() {
		return func() {
			app.project.Agent.Own = own
			page.changed()
		}
	}
	box.AddChild(app.flow(&page.inside,
		page.choice("On", "", app.project.Agent.Own, use(true)),
		page.choice("Off", "Only the work uses them", !app.project.Agent.Own, use(false)),
	))
	if len(skills) > 0 {
		box.AddChild(app.flow(&page.inside, app.small.FlatButton("Show the skills", "", func() { app.reader.open(skillsText(skills)) })))
	}
}
