package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/history"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/project"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/rail"
	"github.com/wolfgarnet/norocks/sample"
)

// railsPage is the project's guard rails: what the agent stays within.
type railsPage struct {
	app       *app
	container *widget.Container
	cards     *widget.Container
	scroll    *widgets.Scroll
	progress  *widget.Text
	width     slot
	inside    slot
	within    slot
}

func newRailsPage(app *app) *railsPage {
	page := &railsPage{app: app}
	page.cards = app.column(12, app.kit.Insets(32, 32, 20, 20))
	page.scroll = app.kit.Scroll(page.cards)
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
	)))
	page.container.AddChild(page.scroll)
	return page
}

// groupSays is what a group is for, and an example of it.
var groupSays = map[rail.Group][2]string{
	rail.Is:       {"What it is for, and for whom", "A pixel art editor for children"},
	rail.Isnt:     {"What is left out on purpose", "No accounts, nothing online"},
	rail.Always:   {"What must hold for everything that is made", "Everything works without a mouse"},
	rail.HandsOff: {"Files, folders or commands that aren't to be touched", "The save format, as old drawings must open"},
}

// firmSays is what each firmness comes to now. What isn't enforced says so.
var firmSays = map[rail.Firmness]string{
	rail.Remind: "Claude is told to keep to it",
	rail.Ask:    "Claude is told to ask you before it crosses it. A plan or work that does is put to you, and in the work it has to ask before it changes the files or runs the commands named here",
	rail.Never:  "Claude is stopped from changing the files and running the commands named here. A command run for something else could still change a file: the review finds that, and the work can't be kept until you have settled it",
}

func (app *app) groupColour(group rail.Group) color.Color {
	theme := app.palette
	return [...]color.Color{theme.Requirement, theme.Question, theme.Decision, theme.Risk}[group]
}

// changeRails changes the guard rails, so that it can be undone.
func (app *app) changeRails(name string, make func(set *rail.Set) error) {
	before, after := app.project.Rails.Clone(), app.project.Rails.Clone()
	if err := make(&after); err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	put := func(set rail.Set) func() {
		return func() {
			app.project.Rails = set.Clone()
			app.refresh()
		}
	}
	put(after)()
	app.steps.Add(history.Step{Name: name, Undo: put(before), Redo: put(after)})
}

func (page *railsPage) box(onto *widget.Container, edge color.Color, fill color.Color) *widget.Container {
	app := page.app
	made := app.column(8, app.kit.Insets(20, 12, 12, 12))
	app.kit.Background(made, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(fill, edge, int(cardRadius*scale), int(5*scale))
	})
	onto.AddChild(made)
	return made
}

func (page *railsPage) rebuild() {
	app, theme := page.app, page.app.palette
	if app.page != onRails {
		return
	}
	offset := page.scroll.Offset()
	page.cards.RemoveChildren()
	page.progress = nil
	page.cards.AddChild(
		app.wrapped(app.large, "Guard rails for "+app.project.Name(), theme.Strong, &page.width),
		app.wrapped(app.kit, "What Claude stays within, whatever it is asked. They go along with everything from the next thing you send. Only you change them.", theme.Dim, &page.width),
	)
	page.addSuggesting()
	if count := len(app.project.Rails.Rails); count > rail.Many {
		page.cards.AddChild(app.wrapped(app.kit, fmt.Sprintf("There are %d. The more there are, the less each is followed: keep those that matter most.", count), theme.Note, &page.width))
	}
	for _, group := range rail.Groups {
		page.addGroup(group)
	}
	page.addWriting()
	page.scroll.ScrollBy(offset - page.scroll.Offset())
}

// addSuggesting is the way to have some suggested, and how that goes.
func (page *railsPage) addSuggesting() {
	app, theme := page.app, page.app.palette
	if app.suggesting != nil {
		holder := app.wrapped(app.kit, app.suggestProgress(), theme.Agent, &page.width)
		page.progress, _ = holder.Children()[0].(*widget.Text)
		page.cards.AddChild(holder, app.flow(&page.width, app.button("Stop", "Nothing is changed", theme.Button, theme.Text, app.stopSuggesting)))
		return
	}
	if app.suggestFailure != "" {
		page.cards.AddChild(app.wrapped(app.kit, app.suggestFailure, theme.Risk, &page.width))
	}
	if app.project.Folder == "" && !app.hasContent() {
		page.cards.AddChild(app.wrapped(app.kit, "Claude can suggest some once it has something to go by: your app's code, or a description. You can add your own at once.", theme.Dim, &page.width))
		return
	}
	fill, ink := color.Color(theme.Button), color.Color(theme.Text)
	if app.project.Rails.IsZero() {
		fill, ink = theme.Accent, theme.OnKind
	}
	page.cards.AddChild(app.flow(&page.width, app.button("Suggest guard rails", "Claude reads your code, the spec and what you decided, and suggests some. Nothing counts before you take it", fill, ink, app.suggestRails)))
}

func (page *railsPage) addGroup(group rail.Group) {
	app, theme, set := page.app, page.app.palette, page.app.project.Rails
	edge := app.groupColour(group)
	add := app.button("Add…", "Another, in your own words", theme.Button, theme.Text, func() { app.writeRail(rail.Rail{Group: group}, "") })
	page.cards.AddChild(app.ends(app.pillIn(app.strong, group.String(), edge, theme.OnKind), app.wrapped(app.kit, groupSays[group][0], theme.Dim, &slot{}), add))
	for _, each := range set.In(group) {
		page.addRail(each, edge)
	}
	for _, each := range set.SuggestedIn(group) {
		page.addSuggested(each, edge)
	}
	if len(set.In(group))+len(set.SuggestedIn(group)) == 0 {
		page.cards.AddChild(app.wrapped(app.kit, "For example: "+groupSays[group][1], theme.Dim, &page.width))
	}
}

// addWords is what a rail says, on its card.
func (page *railsPage) addWords(box *widget.Container, shown rail.Rail) {
	app, theme := page.app, page.app.palette
	box.AddChild(app.wrapped(app.strong, shown.Text, theme.Strong, &page.inside))
	if shown.Why != "" {
		box.AddChild(app.wrapped(app.kit, shown.Why, theme.Text, &page.inside))
	}
	if len(shown.Places) > 0 {
		box.AddChild(app.wrapped(app.kit, "About: "+strings.Join(shown.Places, "  ·  "), theme.Text, &page.inside))
	}
}

func (page *railsPage) addRail(shown rail.Rail, edge color.Color) {
	app, theme := page.app, page.app.palette
	box := page.box(page.cards, edge, theme.Raised)
	page.addWords(box, shown)
	var buttons []widget.PreferredSizeLocateableWidget
	for _, firm := range shown.Choices() {
		label, fill, ink := firm.String(), color.Color(theme.Button), color.Color(theme.Text)
		if firm == shown.Firm {
			label, fill, ink = "✓ "+label, theme.Accent, theme.OnKind
		}
		buttons = append(buttons, app.button(label, firmSays[firm], fill, ink, func() {
			next := shown
			next.Firm = firm
			app.changeRails("How firm it is", func(set *rail.Set) error { return set.Change(shown.ID, next) })
		}))
	}
	buttons = append(buttons,
		app.kit.FlatButton("Change…", "", func() { app.writeRail(shown, shown.ID) }),
		app.kit.FlatButton("Remove", "Ctrl+Z brings it back", func() {
			app.changeRails("Remove a guard rail", func(set *rail.Set) error { return set.Remove(shown.ID) })
		}),
	)
	box.AddChild(app.wrapped(app.small, firmSays[shown.Firm]+".", theme.Dim, &page.within), app.flow(&page.inside, buttons...))
}

func (page *railsPage) addSuggested(shown rail.Rail, edge color.Color) {
	app, theme := page.app, page.app.palette
	box := page.box(page.cards, edge, mix(theme.Agent, theme.Raised, 0.10))
	box.AddChild(app.ends(app.icon(markClaude, theme.Agent), app.wrapped(app.kit, "Claude suggests", theme.Text, &slot{}), app.column(0, app.kit.InsetsSimple(0))))
	page.addWords(box, shown)
	box.AddChild(app.flow(&page.inside,
		app.button("Take it", "It counts from the next thing you send", theme.Accent, theme.OnKind, func() {
			app.changeRails("Take a guard rail", func(set *rail.Set) error { return set.Take(shown.ID) })
		}),
		app.button("Change it…", "Then it counts as you wrote it", theme.Button, theme.Text, func() { app.writeRail(shown, shown.ID) }),
		app.button("No", "It isn't suggested again", theme.Button, theme.Text, func() {
			app.changeRails("Turn down a guard rail", func(set *rail.Set) error { return set.Refuse(shown.ID) })
		}),
	))
}

// writeRail asks for a rail's words: a new one's, or with an ID those of one
// that is there.
func (app *app) writeRail(from rail.Rail, id string) {
	app.railForm(from, id != "", func(made rail.Rail) {
		if id != "" {
			app.changeRails("Change a guard rail", func(set *rail.Set) error { return set.Change(id, made) })
			return
		}
		app.changeRails("Add a guard rail", func(set *rail.Set) error { return set.Add(made) })
		if app.page != onRails {
			app.window.Notices.Notify("A guard rail now: it goes along with everything you send")
		}
	})
}

// railForm has a rail written, a new one or one that is there, and gives it on.
func (app *app) railForm(from rail.Rail, there bool, then func(made rail.Rail)) {
	title, submit := "A guard rail", "Add it"
	if there {
		title, submit = "Change the guard rail", "Use it"
	}
	var groups []string
	for _, each := range rail.Groups {
		groups = append(groups, each.String())
	}
	app.forms.Open(form.Form{
		Title: title, Submit: submit,
		Fields: []form.Field{
			{Name: "text", Label: "In your words", Value: oneLine(from.Text), Hint: groupSays[from.Group][1], Required: true},
			{Name: "group", Label: "It says", Kind: form.Choice, Choices: groups, Value: from.Group.String(), Required: true},
			{Name: "why", Label: "Why", Value: oneLine(from.Why), Description: "Not needed, but Claude keeps better to what it knows the reason for."},
			{Name: "places", Label: "Files, folders, commands", Value: asField(from.Places), Hint: "save.go, assets/", Description: "For Hands off only: what is not to be touched, with commas between."},
		},
	}, func(values form.Values) {
		then(rail.Rail{Group: rail.GroupNamed(values["group"]), Text: values["text"], Why: values["why"], Places: listOf(values["places"]), Firm: from.Firm})
	})
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// railFrom makes a guard rail of what a card, or a part of an answer, says, once
// the user has seen how.
func (app *app) railFrom(key string) {
	about, ok := app.topic(key)
	if !ok {
		return
	}
	made := rail.Rail{Group: rail.Always}
	switch {
	case about.part != nil:
		made.Text, made.Why = about.part.Title, about.part.Why
		if about.part.State == part.Dropped {
			made.Group = rail.Isnt
		} else if about.part.Outcome != "" {
			made.Text = decided(about.part)
		}
	case about.section != nil:
		if made.Text = about.section.Title; made.Text == "" {
			made.Text = brief(about.section.Body, 160)
		}
	}
	app.writeRail(made, "")
}

// railLines are the guard rails in the list of what the agent goes by.
func (app *app) railLines() []goesLine {
	count := len(app.project.Rails.Rails)
	if count == 0 {
		return nil
	}
	return []goesLine{{
		mark: markRail, name: fmt.Sprintf("Guard rails · %d", count), tip: "They always go along. Shows them", on: true,
		open: func() { app.lookInto(func() { app.show(onRails) }) },
	}}
}

// suggestRails has the agent suggest guard rails.
func (app *app) suggestRails() {
	if app.suggesting != nil {
		return
	}
	if app.demo {
		app.takeSuggested(sample.Rails())
		return
	}
	if app.busy() {
		return
	}
	app.suggestFailure = ""
	told := app.told()
	for _, each := range app.project.Answers {
		// What was decided in sessions tells of the app as the spec does.
		if job := app.board.Find(each.Job()); job != nil {
			told.Parts = append(told.Parts, job)
			told.Parts = append(told.Parts, app.board.DecidedIn(job.ID)...)
		}
	}
	started, err := app.start(prompt.SuggestRails(told, app.project.Rails.Refused), app.project.Materials)
	if err != nil {
		app.suggestFailure = sentence(err.Error())
	} else {
		app.suggesting = started
	}
	app.refresh()
}

func (app *app) suggestProgress() string {
	doing := "Looking for what matters here"
	if app.suggesting.activity != "" {
		doing = app.suggesting.activity
	}
	return fmt.Sprintf("%s… %d s", doing, app.seconds(app.suggesting))
}

func (app *app) stopSuggesting() {
	if app.suggesting != nil {
		app.suggesting.cancel()
		app.suggesting = nil
		app.refresh()
	}
}

// pollSuggesting takes what is suggested, or says how it goes.
func (app *app) pollSuggesting() {
	if app.suggesting == nil {
		return
	}
	last, ended := app.suggesting.poll()
	if !ended {
		if page := app.rails; app.page == onRails && page.progress != nil {
			if now := app.suggestProgress(); page.progress.Label != now {
				page.progress.Label = now
				app.relayout()
			}
		}
		return
	}
	app.suggesting = nil
	made, err := []rail.Rail(nil), last.Err
	if err == nil {
		made, err = prompt.ReadRails(last)
	}
	if err != nil {
		app.suggestFailure = app.explain(err)
		app.refresh()
		return
	}
	app.takeSuggested(made)
}

func (app *app) takeSuggested(made []rail.Rail) {
	// Not to be undone: nothing counts by it, and what the user did stays theirs
	// to undo.
	count := app.project.Rails.Suggest(made)
	switch {
	case count == 0:
		app.window.Notices.Notify("Claude found nothing more to suggest")
	case app.page != onRails:
		app.window.Notices.Notify(sentence(counted(count, "guard rail")) + " suggested, under More")
	}
	app.refresh()
}

// railsPath is where the guard rails go in the repository.
func (app *app) railsPath() string {
	if app.project.RailsWritten.Path != "" {
		return app.project.RailsWritten.Path
	}
	return "docs/guard-rails.md"
}

// addWriting is the guard rails in the repository, for the agent where this app
// isn't.
func (page *railsPage) addWriting() {
	app, theme := page.app, page.app.palette
	if app.demo || app.project.Folder == "" || len(app.project.Rails.Rails) == 0 {
		return
	}
	box := page.box(page.cards, theme.Accent, theme.Raised)
	say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
	path, text, written := app.railsPath(), app.project.Rails.Markdown(app.project.Name()), app.project.RailsWritten
	box.AddChild(app.wrapped(app.strong, "In the repository too", theme.Strong, &page.inside))
	say("In this app they count already. Written to a file, they count for Claude Code in a terminal as well.", theme.Dim)
	there, err := codebase.SumOf(app.project.Folder, path)
	current := there != "" && there == codebase.Sum(text)
	when := written.When.Local().Format("2 Jan 15:04")
	switch {
	case err != nil:
		say(sentence(err.Error()), theme.Risk)
	case current:
		say("✓ "+path+" has them as they are now.", theme.Requirement)
	case there == "" && written.Sum != "":
		say(path+" was written, and is gone since.", theme.Risk)
	case there == "":
		say("Not written yet. It would be "+path+".", theme.Text)
	case there != written.Sum:
		say(path+" isn't as this app left it.", theme.Risk)
	default:
		say(path+" was written on "+when+". They have changed since.", theme.Note)
	}
	var buttons []widget.PreferredSizeLocateableWidget
	if !current && err == nil {
		buttons = append(buttons, app.button("Write the file", "", theme.Requirement, theme.OnKind, app.putRails))
	}
	buttons = append(buttons,
		app.kit.FlatButton("Read it first", "The file as it would be written", func() {
			app.reader.open(read{title: "The guard rails, as they would be written", text: text, markdown: true})
		}),
		app.kit.FlatButton("Where…", "", app.placeRails),
	)
	if there != "" {
		pointer := "@" + path
		if rules, err := codebase.Read(app.project.Folder, "CLAUDE.md"); err == nil && strings.Contains(rules, path) {
			say("✓ CLAUDE.md points to it.", theme.Requirement)
		} else {
			say("Claude Code reads it once this line is in your app's CLAUDE.md. The app doesn't write in that file: put it in yourself.", theme.Text)
			say(pointer, theme.Strong)
			buttons = append(buttons, app.button("Copy the line", "", theme.Button, theme.Text, func() { app.kit.Copy(pointer, &app.window.Notices) }))
		}
	}
	box.AddChild(app.flow(&page.inside, buttons...))
}

// placeRails asks where the file goes.
func (app *app) placeRails() {
	app.forms.Open(form.Form{
		Title: "Where the guard rails go", Submit: "Use it",
		Fields: []form.Field{{Name: "path", Label: "From " + shortPath(app.project.Folder), Value: app.railsPath(), Required: true, Check: railsProblem}},
	}, func(values form.Values) {
		if values["path"] != app.project.RailsWritten.Path {
			app.project.RailsWritten = project.Written{Path: values["path"]}
		}
		app.refresh()
	})
}

// railsProblem says why the file can't be there, or "". The user's own rules
// aren't written over, even when asked.
func railsProblem(path string) string {
	if name := path[strings.LastIndexAny(path, `/\`)+1:]; strings.EqualFold(name, "CLAUDE.md") {
		return "a file of its own: CLAUDE.md is yours"
	}
	return codebase.SpecProblem(path)
}

func (app *app) putRails() {
	path, text := app.railsPath(), app.project.Rails.Markdown(app.project.Name())
	app.putFile(path, text, app.project.RailsWritten.Sum, false, func() {
		app.project.RailsWritten = project.Written{Path: path, Sum: codebase.Sum(text), When: app.now()}
	})
}
