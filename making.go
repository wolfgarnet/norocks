package main

import (
	"image/color"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/history"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/kit"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
)

const (
	// makingName is what the page is called where it is opened.
	makingName = "What can be made here"
	// kitsRun is what looking for kits is called.
	kitsRun = "kits"
	// kitLabel is how wide what a line of a kit is about is, before scaling.
	kitLabel = 100
)

// makingPage is what the project can make without new code: its kits.
type makingPage struct {
	errands

	app       *app
	container *widget.Container
	cards     *widget.Container
	scroll    *widgets.Scroll
	width     slot
	inside    slot
	beside    slot
}

func newMakingPage(app *app) *makingPage {
	page := &makingPage{app: app}
	page.errands = newErrands(app, app.refresh)
	page.cards = app.column(12, app.kit.Insets(32, 32, 20, 20))
	page.scroll = app.kit.Scroll(page.cards)
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
	)))
	page.container.AddChild(page.scroll)
	return page
}

// changeKits changes the kits, so that it can be undone; false when it can't be done, which
// the user is told.
func (app *app) changeKits(name string, make func(set *kit.Set) error) bool {
	before, after := app.project.Kits.Clone(), app.project.Kits.Clone()
	if err := make(&after); err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return false
	}
	put := func(set kit.Set) func() {
		return func() {
			app.project.Kits = set.Clone()
			app.refresh()
		}
	}
	put(after)()
	app.steps.Add(history.Step{Name: name, Undo: put(before), Redo: put(after)})
	return true
}

// find has Claude look for what can be made here.
func (page *makingPage) find() {
	app, folder := page.app, page.app.project.Folder
	page.ask(kitsRun, "looking for what can be made here", prompt.Kits(app.describe.editor.GetText(), app.project.Kits, folder), func(last agent.Event) error {
		found, err := prompt.ReadKits(last)
		if err != nil {
			return err
		}
		var made []kit.Kit
		for _, each := range found {
			// What isn't there isn't suggested: Claude may have it wrong.
			if each, ok := each.Found(func(place string) bool { return codebase.There(folder, place) }); ok {
				made = append(made, each)
			}
		}
		// Not to be undone: nothing counts by it, as with guard rails.
		switch count := app.project.Kits.Suggest(made); {
		case count == 0:
			app.window.Notices.Notify("Claude found nothing more that can be made without new code")
		case app.page != onMaking:
			app.window.Notices.Notify(sentence(counted(count, "kit")) + " suggested: More, " + makingName)
		}
		return nil
	})
}

func (page *makingPage) rebuild() {
	app, theme := page.app, page.app.palette
	if app.page != onMaking {
		return
	}
	offset := page.scroll.Offset()
	page.unlabel()
	page.cards.RemoveChildren()
	page.cards.AddChild(
		app.wrapped(app.large, makingName, theme.Strong, &page.width),
		app.wrapped(app.kit, "Some projects can make new things without new code, as a game, a level or a report. A kit says what it takes: what to go by, where it goes, and how it is tried. Claude finds them, and you decide which count.", theme.Dim, &page.width),
	)
	if app.project.Folder == "" {
		page.cards.AddChild(app.wrapped(app.kit, "Connect the project to its code first.", theme.Text, &page.width), app.flow(&page.width, app.folderButtons()...))
		return
	}
	page.addFinding()
	for _, each := range app.project.Kits.Suggested {
		page.addKit(each, true)
	}
	for _, each := range app.project.Kits.Kits {
		page.addKit(each, false)
	}
	page.scroll.ScrollBy(offset - page.scroll.Offset())
}

// addFinding is the way to have kits found or to write one, and how the finding goes.
func (page *makingPage) addFinding() {
	app, theme, set := page.app, page.app.palette, page.app.project.Kits
	page.addRun(page.cards, &page.width, kitsRun, page.find)
	var buttons []widget.PreferredSizeLocateableWidget
	if !page.isOn(kitsRun) {
		label, fill, ink := "Find what can be made", color.Color(theme.Accent), color.Color(theme.OnKind)
		if len(set.Kits)+len(set.Suggested) > 0 {
			label, fill, ink = "Look for more", theme.Button, theme.Text
		}
		buttons = append(buttons, app.button(label, "Claude looks for guides, for folders with things of one kind, and for how they are tried. It only reads", fill, ink, page.find))
	}
	buttons = append(buttons, app.kit.FlatButton("Write one yourself…", "", func() { app.writeKit(kit.Kit{}, "") }))
	page.cards.AddChild(app.flow(&page.width, buttons...))
}

// addKit is a kit on its card. What it names and isn't there is said to be gone.
func (page *makingPage) addKit(shown kit.Kit, suggested bool) {
	app, theme := page.app, page.app.palette
	fill := color.Color(theme.Raised)
	if suggested {
		fill = mix(theme.Agent, theme.Raised, 0.10)
	}
	box := app.column(8, app.kit.Insets(20, 12, 12, 12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(fill, theme.Accent, int(cardRadius*scale), int(5*scale))
	})
	page.cards.AddChild(box)
	if suggested {
		box.AddChild(app.ends(app.icon(markClaude, theme.Agent), app.wrapped(app.kit, "Claude suggests", theme.Text, &slot{}), app.column(0, app.kit.InsetsSimple(0))))
	}
	box.AddChild(app.wrapped(app.strong, shown.Name, theme.Strong, &page.inside))
	if shown.About != "" {
		box.AddChild(app.wrapped(app.kit, shown.About, theme.Text, &page.inside))
	}
	page.addPlaces(box, "Go by", shown.Guides)
	page.addPlaces(box, "Examples", shown.Examples)
	page.addPlaces(box, "Begin from", shown.Starts)
	if shown.Home != "" {
		says := shown.Home
		if shown.Begins != "" {
			says += ", beginning with " + shown.Begins
		}
		page.addLine(box, "Lives in", app.wrapped(app.kit, says, theme.Text, &page.beside))
		if within := shown.Within(); within != "" && !codebase.There(app.project.Folder, within) {
			page.addLine(box, "", app.wrapped(app.kit, within+" isn't there", theme.Risk, &page.beside))
		}
	}
	tried := false
	for _, each := range [][2]string{{"Check", shown.Check}, {"Measure", shown.Measure}, {"Open", shown.Open}} {
		if each[1] != "" {
			tried = true
			page.addLine(box, each[0], app.wrapped(app.kit, each[1], theme.Text, &page.beside))
		}
	}
	if tried {
		page.addLine(box, "", app.wrapped(app.small, "Commands, as they are written. They aren't run from here yet.", theme.Dim, &page.beside))
	}
	if len(shown.Settles) > 0 {
		page.addLine(box, "Settle", app.wrapped(app.kit, strings.Join(shown.Settles, "  ·  "), theme.Text, &page.beside))
	}
	if shown.Beyond != "" {
		page.addLine(box, "Beyond it", app.wrapped(app.kit, shown.Beyond, theme.Text, &page.beside))
	}
	box.AddChild(app.flow(&page.inside, page.kitButtons(shown, suggested)...))
}

func (page *makingPage) kitButtons(shown kit.Kit, suggested bool) []widget.PreferredSizeLocateableWidget {
	app, theme := page.app, page.app.palette
	if suggested {
		return []widget.PreferredSizeLocateableWidget{
			app.button("Take it", "", theme.Accent, theme.OnKind, func() {
				app.changeKits("Take a kit", func(set *kit.Set) error { return set.Take(shown.ID) })
			}),
			app.button("Change it…", "Then it counts as you wrote it", theme.Button, theme.Text, func() { app.writeKit(shown, shown.ID) }),
			app.button("No", "It isn't suggested again", theme.Button, theme.Text, func() {
				app.changeKits("Turn down a kit", func(set *kit.Set) error { return set.Refuse(shown.ID) })
			}),
		}
	}
	return []widget.PreferredSizeLocateableWidget{
		app.button("Design one…", "An idea is thought through with Claude, who goes by this kit", theme.Accent, theme.OnKind, func() { app.design(shown) }),
		app.button("Change…", "What it is called, what to go by, and what to settle", theme.Button, theme.Text, func() { app.writeKit(shown, shown.ID) }),
		app.button("Places and commands…", "Where new ones go, and how they are tried", theme.Button, theme.Text, func() { app.placeKit(shown) }),
		app.kit.FlatButton("Remove", "Ctrl+Z brings it back. Nothing in your app's folder is touched", func() {
			app.changeKits("Remove a kit", func(set *kit.Set) error { return set.Remove(shown.ID) })
		}),
	}
}

// addLine is something a kit says, beside what it is about.
func (page *makingPage) addLine(box *widget.Container, label string, says widget.PreferredSizeLocateableWidget) {
	app := page.app
	wide := int(kitLabel * app.kit.Factor())
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(12, 0, widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{false}))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	name := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.RowLayout(0, widget.RowLayoutOpts.Direction(widget.DirectionVertical))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(wide, 0)),
	)
	name.AddChild(app.wrapped(app.kit, label, app.palette.Dim, &slot{width: wide}))
	row.AddChild(name, says)
	box.AddChild(row)
}

// addPlaces are files and folders, each to be opened, or said to be gone.
func (page *makingPage) addPlaces(box *widget.Container, label string, places []string) {
	app, theme := page.app, page.app.palette
	if len(places) == 0 {
		return
	}
	var there []widget.PreferredSizeLocateableWidget
	var gone []string
	for _, each := range places {
		if !codebase.There(app.project.Folder, each) {
			gone = append(gone, each)
			continue
		}
		there = append(there, app.small.FlatButton(each, "Shows it on the Code page", func() {
			app.lookInto(func() { app.browser.open(question.Place{File: each}) })
		}))
	}
	if len(there) > 0 {
		page.addLine(box, label, app.flow(&page.beside, there...))
		label = ""
	}
	if len(gone) > 0 {
		says := " isn't there"
		if len(gone) > 1 {
			says = " aren't there"
		}
		page.addLine(box, label, app.wrapped(app.kit, strings.Join(gone, ", ")+says, theme.Risk, &page.beside))
	}
}

// keepKit puts in what was written, or has it written again when it can't be a kit.
func (app *app) keepKit(made kit.Kit, id string, again func()) {
	name, change := "Change a kit", func(set *kit.Set) error { return set.Change(id, made) }
	if id == "" {
		name, change = "Add a kit", func(set *kit.Set) error { return set.Add(made) }
	}
	if !app.changeKits(name, change) {
		again()
	}
}

// writeKit asks for what a kit is: a new one's, or with an ID that of one that is there.
func (app *app) writeKit(from kit.Kit, id string) {
	title, submit := "A kit", "Add it"
	if id != "" {
		title, submit = "Change the kit", "Use it"
	}
	app.forms.Open(form.Form{
		Title: title, Submit: submit,
		Fields: []form.Field{
			{Name: "name", Label: "What one is called", Value: from.Name, Hint: "Board game", Required: true},
			{Name: "about", Label: "In a sentence", Value: from.About, Hint: "A game for the table, described in one document"},
			{Name: "guides", Label: "Go by", Value: asField(from.Guides), Hint: "docs/making-games.md", Description: "Documents that say how it is done, with commas between. A guide or an example is needed."},
			{Name: "examples", Label: "Examples", Value: asField(from.Examples), Hint: "games/pig/, games/salvage/"},
			{Name: "settles", Label: "To settle", Value: asField(from.Settles), Hint: "the aim, a turn, how it ends", Description: "What has to be decided for each. Claude reminds you of them, and nothing must be filled in."},
			{Name: "beyond", Label: "Beyond it", Value: from.Beyond, Hint: "New kinds of rules need code"},
		},
	}, func(values form.Values) {
		made := from
		made.Name, made.About, made.Beyond = values["name"], values["about"], values["beyond"]
		made.Guides, made.Examples, made.Settles = listOf(values["guides"]), listOf(values["examples"]), listOf(values["settles"])
		app.keepKit(made, id, func() { app.writeKit(made, id) })
	})
}

// placeKit asks where new ones go and how they are tried.
func (app *app) placeKit(from kit.Kit) {
	differs := "With " + kit.File + ", " + kit.Folder + " or " + kit.Named + " for what differs. Nothing is run from here yet."
	app.forms.Open(form.Form{
		Title: from.Name + ": places and commands", Submit: "Use them",
		Fields: []form.Field{
			{Name: "home", Label: "A new one goes in", Value: from.Home, Hint: "games/" + kit.Named + "/"},
			{Name: "begins", Label: "Beginning with", Value: from.Begins, Hint: "game.json", Description: "The file in it that is read first."},
			{Name: "starts", Label: "Begin from", Value: asField(from.Starts), Hint: "templates/dice/", Description: "What can be copied to begin with, with commas between."},
			{Name: "check", Label: "Check", Value: from.Check, Hint: "make check FILE=" + kit.File, Description: differs},
			{Name: "measure", Label: "Measure", Value: from.Measure},
			{Name: "open", Label: "Open", Value: from.Open},
		},
	}, func(values form.Values) {
		made := from
		made.Home, made.Begins, made.Starts = values["home"], values["begins"], listOf(values["starts"])
		made.Check, made.Measure, made.Open = values["check"], values["measure"], values["open"]
		app.keepKit(made, from.ID, func() { app.placeKit(made) })
	})
}
