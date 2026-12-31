package main

import (
	"path/filepath"
	"strings"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/rail"
	"github.com/wolfgarnet/norocks/reads"
)

// passedSays is put after what the app allowed by itself.
const passedSays = " · allowed by the app"

// limits are the files, folders and commands of the guard rails that some work is
// held back from. What the user allowed with its plan isn't among them. What came
// up in its review is only asked about: they may have allowed it, or it may be the
// agent that has to put it back.
func (app *app) limits(made *build.Build) agent.Limits {
	var limits agent.Limits
	for _, held := range app.project.Rails.Rails {
		if held.Firm == rail.Remind || app.allowedFor(made.Iteration, held.ID) {
			continue
		}
		if held.Firm == rail.Never && len(app.board.Crossings(part.Review(made.Iteration), held.ID)) == 0 {
			limits.Never = append(limits.Never, held.Places...)
			continue
		}
		limits.Ask = append(limits.Ask, held.Places...)
	}
	return limits
}

// reads tells the commands that some work may run without asking; nil when the
// user wants to be asked about all. It is used beside the window.
func (app *app) reads(made *build.Build) func(command string) bool {
	if app.project.Agent.AskAll {
		return nil
	}
	folder := made.Folder
	return func(command string) bool { return reads.Only(command, folder, agent.Unread) }
}

// limitedBy says which guard rail has something asked about; "" for none.
func (app *app) limitedBy(asked *waiting) string {
	permission, working := asked.permission, app.askedBy(asked)
	if working == nil || !permission.Limited {
		return ""
	}
	var said []string
	for _, held := range app.project.Rails.Rails {
		about := permission.Ran != "" && held.Named(permission.Ran)
		if permission.Look != nil && permission.Look.Path != "" {
			path := permission.Look.Path
			if from, err := filepath.Rel(working.build.Folder, path); err == nil && filepath.IsAbs(path) {
				path = from
			}
			about = len(held.Touched([]string{filepath.ToSlash(path)})) > 0
		}
		if about && held.Firm != rail.Remind {
			said = append(said, "“"+strings.TrimRight(held.Text, ".")+"”")
		}
	}
	if len(said) == 0 {
		return "A guard rail of yours is about this"
	}
	return "This is about your guard rail " + strings.Join(said, " and ")
}

// addReads is where commands that only read are let through or not.
func (page *settingsPage) addReads() {
	app, theme := page.app, page.app.palette
	box := page.box(theme.Requirement, "Commands that only read, in the work")
	box.AddChild(app.wrapped(app.kit, "Such as listing files, searching in them and looking at the git history. They run without asking you, when all they name is in the folder of the work and none of it tends to hold secrets. What a guard rail is about is still asked.", theme.Dim, &page.inside))
	use := func(ask bool) func() {
		return func() {
			app.project.Agent.AskAll = ask
			page.changed()
		}
	}
	box.AddChild(app.flow(&page.inside,
		page.choice("Run them", "", !app.project.Agent.AskAll, use(false)),
		page.choice("Ask me", "As for any other command, where the mode asks", app.project.Agent.AskAll, use(true)),
	))
}
