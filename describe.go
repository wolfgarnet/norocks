package main

import (
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/sample"
)

// headings are what a description is asked to say, each a button that
// writes its heading.
var headings = []string{"Who it is for", "What it must do", "What it must never do", "What it looks like when it works"}

// headingKinds colour the headings' buttons.
var headingKinds = []part.Kind{part.Question, part.Requirement, part.Risk, part.Decision}

// describePage is where the product manager writes what the app is.
type describePage struct {
	app       *app
	container *widget.Container
	editor    *editor.Editor
	// width is the width of the page inside its margins.
	width slot
}

func newDescribePage(app *app) *describePage {
	page := &describePage{app: app}
	options := app.editorOptions("An app that …\n\nWrite as you would tell a colleague. It needn't be complete: what is missing comes back as questions.")
	options.Fill = true
	options.Intercept = func(key ebiten.Key, _ bool, control bool) bool {
		if control && key == ebiten.KeyEnter {
			app.send()
			return true
		}
		return false
	}
	page.editor = app.editor(options)
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(app.kit.GridLayout(0, 12,
		widget.GridLayoutOpts.Columns(1),
		widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, false, true, false}),
		widget.GridLayoutOpts.Padding(app.kit.Insets(48, 48, 28, 24)),
	)))
	page.rebuild()
	return page
}

// rebuild makes all but the editor again, in the theme as it is.
func (page *describePage) rebuild() {
	app := page.app
	page.container.RemoveChildren()

	title := app.column(6, app.kit.InsetsSimple(0))
	title.AddChild(
		app.wrapped(app.large.Kit(), "What shall we build?", app.palette.Strong, &page.width),
		app.wrapped(app.kit, "Describe it in your own words. The reply comes back in parts, and nothing goes into the spec before you say so.", app.palette.Dim, &page.width),
	)

	var starters []widget.PreferredSizeLocateableWidget
	for index, heading := range headings {
		kind := app.palette.kind(headingKinds[index])
		starters = append(starters, app.button("+ "+heading, "Adds this heading to your text", mix(kind, app.palette.Background, 0.16), app.palette.Text, func() { page.addHeading(heading) }))
	}

	label := "Ask the agent"
	if app.project.Begun {
		label = "See the parts"
		if app.redescribed() {
			label = "Send the new description"
		}
	}
	actions := app.flow(&page.width,
		app.button(label, "Ctrl+Enter", app.palette.Accent, app.palette.OnKind, app.send),
		app.button("Fill in an example", "", app.palette.Button, app.palette.Text, page.useExample),
	)
	if !app.demo {
		title.AddChild(app.wrapped(app.kit, app.readsText(), app.palette.Text, &page.width), app.flow(&page.width, append(app.folderButtons(), app.kit.FlatButton("Settings…", "The account, the program and the model for this project (Ctrl+,)", func() { app.show(onSettings) }))...),
			app.wrapped(app.kit, "Documents that go with everything you ask, as notes, rules or a brief", app.palette.Dim, &page.width), app.flow(&page.width, app.documentButtons()...))
	}
	page.container.AddChild(title, app.flow(&page.width, starters...), page.editor, actions)
}

// addHeading writes a heading at the end of the text, ready to go on under.
func (page *describePage) addHeading(heading string) {
	text := strings.TrimRight(page.editor.GetText(), " \n")
	if text != "" {
		text += "\n\n"
	}
	page.editor.SetText(text + heading + "\n- ")
	page.app.focusSoon(page.editor)
}

// useExample fills in the made-up description, asking first when it would
// replace what was written.
func (page *describePage) useExample() {
	fill := func() { page.editor.SetText(sample.Description) }
	if text := strings.TrimSpace(page.editor.GetText()); text == "" || text == strings.TrimSpace(sample.Description) {
		fill()
		return
	}
	page.app.window.Ask(widgets.Question{
		Title: "Replace your text?", Text: "The example takes the place of what you have written.",
		Yes: "Replace", No: "Keep mine", Risky: true,
	}, fill)
}
