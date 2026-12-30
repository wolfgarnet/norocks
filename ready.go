package main

import (
	"errors"
	"image/color"
	"strings"
	"unicode"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/project"
)

// readyPage is what is still open, the spec written to the repository, and
// every decision made.
type readyPage struct {
	app       *app
	container *widget.Container
	cards     *widget.Container
	scroll    *widgets.Scroll
	width     slot
	inside    slot
}

func newReadyPage(app *app) *readyPage {
	page := &readyPage{app: app}
	page.cards = app.column(12, app.kit.Insets(32, 32, 20, 20))
	page.scroll = app.kit.Scroll(page.cards)
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
	)))
	page.container.AddChild(page.scroll)
	return page
}

// specText is the spec as it would be written now.
func (app *app) specText() string { return app.board.Document(app.project.SpecTitle()) }

// specWritten says the spec was written as it is now.
func (app *app) specWritten() bool {
	return app.project.Written.Sum != "" && app.project.Written.Sum == codebase.Sum(app.specText())
}

// specPath is where the spec goes: where it was put, or a folder of its own
// named by the project.
func (app *app) specPath() string {
	if app.project.Written.Path != "" {
		return app.project.Written.Path
	}
	return "docs/" + folderName(app.project.SpecTitle()) + "/spec.md"
}

// folderName is a title as a folder is named: small letters, digits and
// dashes.
func folderName(title string) string {
	var out strings.Builder
	for _, letter := range strings.ToLower(title) {
		switch {
		case unicode.IsLetter(letter) || unicode.IsDigit(letter):
			out.WriteRune(letter)
		case out.Len() > 0 && !strings.HasSuffix(out.String(), "-"):
			out.WriteByte('-')
		}
	}
	if name := strings.Trim(out.String(), "-"); name != "" {
		return name
	}
	return "app"
}

// box is a card on the page, its edge in a colour.
func (page *readyPage) box(edge color.Color) *widget.Container {
	app := page.app
	made := app.column(8, app.kit.Insets(20, 12, 12, 12))
	app.kit.Background(made, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(app.palette.Raised, edge, int(cardRadius*scale), int(5*scale))
	})
	page.cards.AddChild(made)
	return made
}

func (page *readyPage) rebuild() {
	app, theme := page.app, page.app.palette
	if app.page != onReady {
		return
	}
	offset := page.scroll.Offset()
	page.cards.RemoveChildren()
	title := "The spec is ready"
	switch {
	case len(app.board.In("").Parts) == 0:
		title = "There is no spec yet"
	case !app.board.In("").Ready():
		title = "Not ready yet"
	}
	page.cards.AddChild(app.wrapped(app.large, title, theme.Strong, &page.width))
	if len(app.board.In("").Parts) > 0 {
		page.addCheck()
		page.addWriting()
	} else {
		page.cards.AddChild(app.wrapped(app.kit, "Describe the app first, and settle the parts that come back.", theme.Dim, &page.width))
	}
	page.addLog()
	page.scroll.ScrollBy(offset - page.scroll.Offset())
}

// addCheck says what is still open.
func (page *readyPage) addCheck() {
	app, theme := page.app, page.app.palette
	edge := theme.Requirement
	if !app.board.In("").Ready() {
		edge = theme.Question
	}
	box := page.box(edge)
	say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
	say("The check", theme.Dim)
	for _, kind := range []part.Kind{part.Question, part.Decision, part.Requirement, part.Risk} {
		open, name := app.board.In("").Waiting(kind), kind.String()+"s"
		if open == 0 {
			say("✓ "+name+": all settled", theme.Text)
			continue
		}
		say(name+": "+counted(open, lower(kind))+" open", theme.kind(kind))
	}
	unsent := app.changes("")
	if unsent > 0 {
		say(sentence(counted(unsent, "change"))+" not sent to the agent: something may still follow from what you settled.", theme.Note)
	}
	if app.asking != nil {
		say("A round is on its way.", theme.Note)
	}
	var buttons []widget.PreferredSizeLocateableWidget
	for _, each := range app.board.In("").Parts {
		if each.Asks() {
			buttons = append(buttons, app.button("Go to the first that needs you", "", theme.Accent, theme.OnKind, func() { app.goToPart(each.ID) }))
			break
		}
	}
	if unsent > 0 && app.settling() {
		buttons = append(buttons, app.button("Send round · "+counted(unsent, "change"), "Shows the reply on the Specify page", theme.Button, theme.Text, func() {
			app.showScope("")
			app.send()
		}))
	}
	if app.board.In("").Ready() {
		buttons = append(buttons, app.button("The iterations…", "What is built, and in which order (Ctrl+6)", theme.Iteration, theme.OnKind, func() { app.showScope(part.Listed) }))
	}
	box.AddChild(app.flow(&page.inside, append(buttons, app.kit.FlatButton("Recap", "", app.recap))...))
}

// goToPart shows a part among the others.
func (app *app) goToPart(id string) {
	found := app.board.Find(id)
	if found == nil {
		app.window.Notices.Notify("It is gone")
		return
	}
	app.showScope(found.Scope)
	app.specify.filter.Show(showAll)
	app.specify.picked, app.specify.scrollWait = id, scrollTicks
	app.refresh()
}

// addWriting is the spec in the repository: where, whether it is as it is
// here, and the button that writes it.
func (page *readyPage) addWriting() {
	app, theme := page.app, page.app.palette
	box := page.box(theme.Accent)
	say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
	say("In the repository", theme.Dim)
	read := app.kit.FlatButton("Read it first", "The file as it would be written", func() {
		app.reader.open(readSpec(app.specText()))
	})
	if app.demo {
		say("The demo writes no files.", theme.Text)
		box.AddChild(app.flow(&page.inside, read))
		return
	}
	if app.project.Folder == "" {
		say("Connect the project to its application's folder, and the spec can be written there, for people and agents to read.", theme.Text)
		box.AddChild(app.flow(&page.inside, append(app.folderButtons(), read)...))
		return
	}
	path, written := app.specPath(), app.project.Written
	say(path, theme.Strong)
	there, err := codebase.SumOf(app.project.Folder, path)
	current := app.specWritten() && there == written.Sum
	switch {
	case err != nil:
		say(sentence(err.Error()), theme.Risk)
	case written.Sum == "" && there != "":
		say("There is a file here already, which this app didn't write.", theme.Risk)
	case written.Sum == "":
		say("Not written yet, in "+shortPath(app.project.Folder)+".", theme.Text)
	case there == "":
		say("It was written, and is gone since.", theme.Risk)
	case there != written.Sum:
		say("The file was changed by someone else since it was written on "+written.When.Local().Format("2 Jan 15:04")+".", theme.Risk)
	case current:
		say("✓ Written on "+written.When.Local().Format("2 Jan 15:04")+", and nothing has changed since.", theme.Requirement)
	default:
		say("Written on "+written.When.Local().Format("2 Jan 15:04")+". The spec has changed since.", theme.Note)
	}
	label, fill, ink := "Write the spec", color.Color(theme.Requirement), color.Color(theme.OnKind)
	if open := len(app.board.In("").LeftOpen()); open > 0 {
		label, fill, ink = "Write it with "+counted(open, "part")+" open…", theme.Button, theme.Text
	}
	var buttons []widget.PreferredSizeLocateableWidget
	if !current {
		buttons = append(buttons, app.button(label, "", fill, ink, app.writeSpec))
	}
	box.AddChild(app.flow(&page.inside, append(buttons, read, app.kit.FlatButton("Where…", "", app.placeSpec))...))
}

func readSpec(text string) read {
	return read{title: "The spec, as it would be written", text: text, markdown: true}
}

// placeSpec asks where the spec goes.
func (app *app) placeSpec() {
	app.forms.Open(form.Form{
		Title: "Where the spec goes", Submit: "Use it",
		Fields: []form.Field{{Name: "path", Label: "From " + shortPath(app.project.Folder), Value: app.specPath(), Required: true, Check: codebase.SpecProblem}},
	}, func(values form.Values) {
		if values["path"] != app.project.Written.Path {
			// Another file: what is there, if anything, isn't this app's.
			app.project.Written = project.Written{Path: values["path"]}
		}
		app.refresh()
	})
}

// writeSpec writes the spec, asking first when something is left open.
func (app *app) writeSpec() {
	open := app.board.In("").LeftOpen()
	if len(open) == 0 {
		app.putSpec()
		return
	}
	var lines []string
	for _, each := range open[:min(len(open), namedAtMost)] {
		lines = append(lines, "·  "+each.Kind.String()+": "+cut(each.Title, 80))
	}
	if more := len(open) - namedAtMost; more > 0 {
		lines = append(lines, "… and "+counted(more, "other"))
	}
	app.window.Ask(widgets.Question{
		Title: "Write the spec with " + counted(len(open), "part") + " open?", Yes: "Write it", No: "Not yet",
		Text: strings.Join(lines, "\n") + "\n\nThe file lists them as left open. Nothing is decided for you.",
	}, func() { app.putSpec() })
}

// putSpec writes the file.
func (app *app) putSpec() {
	path, text := app.specPath(), app.specText()
	app.putFile(path, text, app.project.Written.Sum, false, func() {
		app.project.Written = project.Written{Path: path, Sum: codebase.Sum(text), Open: len(app.board.In("").LeftOpen()), When: app.now()}
	})
}

// putFile writes a file the user asked for in the application's folder, and
// runs written once it is there. One that isn't as this app left it is replaced
// only when the user says so.
func (app *app) putFile(path string, text string, left string, replace bool, written func()) {
	err := codebase.WriteFile(app.project.Folder, path, text, left, replace)
	if errors.Is(err, codebase.ErrOthers) {
		app.window.Ask(widgets.Question{
			Title: "Replace the file that is there?", Yes: "Replace", No: "Keep it", Risky: true,
			Text: path + " isn't as this app left it: someone else wrote or changed it. Replacing it loses what they wrote.",
		}, func() { app.putFile(path, text, left, true, written) })
		return
	}
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	written()
	app.window.Notices.Notify("Written to " + path)
	app.refresh()
}

// addLog lists the decisions, the latest first.
func (page *readyPage) addLog() {
	app, theme := page.app, page.app.palette
	entries := app.board.Log()
	page.cards.AddChild(app.wrapped(app.large, "Decisions", theme.Strong, &page.width))
	if len(entries) == 0 {
		page.cards.AddChild(app.wrapped(app.kit, "None made yet. Every decision you accept, change or rule out is listed here, and every question you answer.", theme.Dim, &page.width))
		return
	}
	for index := len(entries) - 1; index >= 0; index-- {
		each := entries[index]
		edge, lead := theme.Decision, ""
		switch {
		case each.Out:
			edge, lead = theme.Dim, "Ruled out: "
		case app.board.Find(each.ID).Kind == part.Question:
			edge = theme.Question
		}
		box := page.box(edge)
		say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
		say(lead+each.Decided, theme.Strong)
		if each.About != "" {
			say("About: "+each.About, theme.Text)
		}
		if len(each.Instead) > 0 {
			say("Instead of: "+strings.Join(each.Instead, " · "), theme.Text)
		}
		if each.Why != "" {
			say("Why: "+each.Why, theme.Text)
		}
		by := each.By
		if !each.When.IsZero() {
			by += " · " + each.When.Local().Format("2 Jan 2006 15:04")
		}
		if each.Source != "" {
			by += " · From: " + each.Source
		}
		if each.Scope != "" {
			by += " · " + app.board.ScopeName(each.Scope)
		}
		say(by, theme.Dim)
		for _, under := range each.Under {
			say("Came of it: "+under.Title, theme.Dim)
		}
		box.AddChild(app.flow(&page.inside,
			app.kit.FlatButton("Show the part", "", func() { app.goToPart(each.ID) }),
			app.kit.FlatButton("Reopen…", "Decide it again", func() { app.reopen(each) }),
		))
	}
}

// reopen takes a decision back, once the user has seen what goes with it.
func (app *app) reopen(entry part.Entry) {
	text := "It is open again, to settle as before, and leaves the spec meanwhile."
	if len(entry.Under) > 0 {
		var lines []string
		for _, each := range entry.Under {
			lines = append(lines, "·  "+cut(each.Title, 80))
		}
		text += "\n\nThese came of it, and go:\n" + strings.Join(lines, "\n")
	}
	text += "\n\nOther parts may rest on it too. The next round asks the agent what follows."
	app.window.Ask(widgets.Question{Title: "Reopen “" + cut(entry.Decided, 60) + "”?", Text: text, Yes: "Reopen", No: "Leave it"}, func() {
		if err := app.change("Reopen", func() error { return app.board.Reopen(entry.ID) }); err != nil {
			app.window.Notices.Notify(sentence(err.Error()))
			return
		}
		app.goToPart(entry.ID)
	})
}
