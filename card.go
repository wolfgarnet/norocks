package main

import (
	"fmt"
	stdimage "image"
	"image/color"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
)

// placeholders say what is written for an action, in its empty editor.
var placeholders = map[part.Action]string{
	part.Answer: "Your answer. Enter sends it, Shift+Enter adds a line.",
	part.Object: "What is wrong, or what you want instead. The agent has to come back with something else.",
	part.Edit:   "In your own words",
	part.Ask:    "Ask or tell the agent something about this part only",
}

// submits name the button that takes what was written.
var submits = map[part.Action]string{
	part.Answer: "Answer", part.Object: "Object", part.Edit: "Use my words", part.Ask: "Ask",
}

// card shows a part. pixframe's card has no kind to be coloured by; once
// it has, this is what to replace.
type card struct {
	container *widget.Container
	paint     func()
}

// lower is a kind's name inside a sentence.
func lower(kind part.Kind) string { return strings.ToLower(kind.String()) }

// sentence is a text with its first letter large.
func sentence(text string) string {
	if text == "" {
		return ""
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

// makeCard makes a part's card: tinted by its kind while it is open, plain
// and short once settled.
func (page *specifyPage) makeCard(shown *part.Part) *card {
	app, theme := page.app, page.app.palette
	kind := theme.kind(shown.Kind)
	settled := shown.Settled() && shown.Kind != part.Note
	fill := mix(kind, theme.Raised, 0.10)
	if settled {
		fill = mix(theme.Raised, theme.Background, 0.6)
	}

	made := &card{}
	made.container = app.column(8, app.kit.Insets(20, 12, 12, 12))
	background := func(scale float64) *image.NineSlice {
		radius := int(10 * scale)
		if page.picked == shown.ID {
			return widgets.EdgedImage(fill, kind, radius, max(2, int(2*scale)))
		}
		return widgets.RoundedImage(fill, kind, radius, int(5*scale))
	}
	app.kit.Background(made.container, background)
	made.paint = func() { made.container.SetBackgroundImage(background(app.kit.Factor())) }
	made.container.GetWidget().MouseButtonPressedEvent.AddHandler(func(any) { page.pick(shown.ID) })
	if shown.Allows(part.Ask) {
		app.talksOnDouble(made.container, partTopic(shown.ID), nil)
	}
	onRightPress(made.container, func(point stdimage.Point) {
		app.popup.Open(page.cardItems(shown.ID), point, app.root.GetWidget().Rect, false)
	})

	name := shown.Kind.String()
	if number := app.board.Number(shown.ID); number > 0 {
		name += fmt.Sprintf(" %d", number)
	}
	pills := []widget.PreferredSizeLocateableWidget{app.pill(name, kind, theme.OnKind)}
	if shown.Kind != part.Note || shown.State != part.Open {
		pills = append(pills, app.pill(shown.State.String(), fill, theme.Dim))
	}
	made.container.AddChild(app.flow(&page.inside, pills...))

	ink := theme.Strong
	if shown.State == part.Dropped || shown.State == part.Divided {
		ink = theme.Dim
	}
	say := func(value string, colour color.Color) {
		if value != "" {
			made.container.AddChild(app.wrapped(app.kit, value, colour, &page.inside))
		}
	}
	if shown.Rail != nil && shown.Decided() {
		say(shown.Crossed(), ink)
	} else {
		say(shown.Title, ink)
	}
	if !settled && shown.Proposal == nil {
		say(shown.Body, theme.Text)
		if shown.Why != "" {
			say("Why: "+shown.Why, theme.Text)
		}
		if shown.Affects != "" {
			say("Affects: "+shown.Affects, theme.Dim)
		}
		app.addFigure(made.container, shown.Figure, part.Options(shown.Kind, shown.Version()), &page.inside)
		app.addCode(made.container, shown.Scope, shown.Title, shown.Code, &page.inside)
	}
	app.addCrosses(made.container, shown, &page.inside)
	_, reviewed := part.Reviewed(shown.Scope)
	if reviewed && !settled && shown.Source != "" {
		say(shown.Source+".", theme.Dim)
	}
	if settled && shown.State == part.Accepted && (shown.Kind == part.Iteration || shown.Kind == part.Step) {
		say(shown.Body, theme.Text) // what will be built is read again
		app.addCode(made.container, shown.Scope, shown.Title, shown.Code, &page.inside)
	}
	if shown.Outcome != "" && shown.Outcome != shown.Title && shown.Rail == nil {
		say(outcomeLead(shown)+shown.Outcome, kind)
	}
	if count := len(shown.Earlier); count > 0 && !settled && shown.Proposal == nil {
		say("Before: "+shown.Earlier[count-1].Title, theme.Dim)
	}
	if shown.Proposal != nil {
		page.addProposal(made.container, shown)
	}
	if shown.Allows(part.Choose) {
		page.addChoices(made.container, shown, fill)
	}
	page.addLinks(made.container, shown, fill, settled)
	for place, each := range shown.Concluded {
		say("You concluded: "+each, kind)
		if shown.Stands() && !settled {
			made.container.AddChild(app.flow(&page.inside, app.kit.FlatButton("Take it away", "Removes this conclusion", func() {
				page.done(shown.ID, "Take a conclusion away", func() error { return app.board.Unconclude(shown.ID, place) })
			})))
		}
	}
	app.addWaiting(made.container, partTopic(shown.ID), &page.inside)
	if count := len(shown.Thread); count > 0 && !settled {
		// The last is enough here: the whole is the conversation.
		made.container.AddChild(page.makeExchange(shown.Thread[count-1]))
	}
	page.addAside(made.container, shown)
	if page.writing != nil && page.writing.id == shown.ID {
		made.container.AddChild(page.writing.editor, app.flow(&page.inside,
			app.button(submits[page.writing.action], "Enter", kind, theme.OnKind, page.submit),
			app.button("Cancel", "Escape", theme.Button, theme.Text, page.cancel),
		))
	} else {
		made.container.AddChild(app.flow(&page.inside, page.actionButtons(shown, kind)...))
	}
	return made
}

// outcomeLead says whose words an outcome is.
func outcomeLead(shown *part.Part) string {
	switch shown.State {
	case part.Objected:
		return "You objected: "
	case part.Accepted:
		return "You chose: "
	}
	return "You answered: "
}

// addChoices adds a question's suggested answers, or a decision's
// alternatives, each a button that settles it.
func (page *specifyPage) addChoices(onto *widget.Container, shown *part.Part, fill color.Color) {
	app, theme := page.app, page.app.palette
	lead := "Pick one, or answer in your own words"
	if shown.Kind == part.Decision {
		lead = "Or instead"
	}
	onto.AddChild(app.wrapped(app.kit, lead, theme.Dim, &page.inside))
	var choices []widget.PreferredSizeLocateableWidget
	for _, choice := range shown.Choices {
		choices = append(choices, app.button(choice, "", mix(theme.kind(shown.Kind), fill, 0.18), theme.Text, func() {
			page.done(shown.ID, "Choose", func() error { return app.board.Choose(shown.ID, choice) })
		}))
	}
	onto.AddChild(app.flow(&page.inside, choices...))
}

// addProposal shows a change proposed: what the part says now beside what
// it would say.
func (page *specifyPage) addProposal(onto *widget.Container, shown *part.Part) {
	app, theme := page.app, page.app.palette
	sides := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(8, 0,
			widget.GridLayoutOpts.Columns(2),
			widget.GridLayoutOpts.Stretch([]bool{true, true}, []bool{true}),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	side := func(heading string, ink color.Color, versions ...part.Version) {
		box := app.column(8, app.kit.InsetsSimple(12))
		app.kit.Background(box, func(scale float64) *image.NineSlice {
			return widgets.RoundedImage(theme.Raised, ink, int(pieceRadius*scale), int(3*scale))
		})
		box.AddChild(app.wrapped(app.kit, heading, ink, &page.half))
		for _, version := range versions {
			box.AddChild(app.wrapped(app.strong, version.Title, theme.Strong, &page.half))
			for _, more := range versionLines(version) {
				box.AddChild(app.wrapped(app.kit, more, theme.Text, &page.half))
			}
			app.addCode(box, shown.Scope, version.Title, version.Code, &page.half)
		}
		sides.AddChild(box)
	}
	side("Now", theme.Dim, shown.Version())
	if version := shown.Proposal.Version; version != nil {
		side("Proposed", theme.Accent, *version)
	} else {
		var versions []part.Version
		for _, piece := range shown.Proposal.Pieces {
			version := piece.Version()
			version.Title = piece.Kind.String() + ": " + version.Title
			versions = append(versions, version)
		}
		side("Proposed in its place", theme.Accent, versions...)
	}
	onto.AddChild(sides)
}

// versionLines are what a version says after its title.
func versionLines(version part.Version) []string {
	var lines []string
	add := func(lead string, value string) {
		if value != "" {
			lines = append(lines, lead+value)
		}
	}
	add("", version.Body)
	add("Why: ", version.Why)
	add("Affects: ", version.Affects)
	add("Or: ", strings.Join(version.Choices, " · "))
	return lines
}

// addAside shows what is being asked about a part, or why it got no reply.
func (page *specifyPage) addAside(onto *widget.Container, shown *part.Part) {
	app, theme := page.app, page.app.palette
	if aside := app.asides[shown.ID]; aside != nil {
		holder := app.wrapped(app.kit, app.asideProgress(aside), theme.Dim, &page.inside)
		page.progress[shown.ID], _ = holder.Children()[0].(*widget.Text)
		onto.AddChild(holder, app.flow(&page.inside,
			app.button("Stop", "Nothing is changed", theme.Button, theme.Text, func() { app.cancelAside(shown.ID) })))
	}
	if failure, ok := app.failures[shown.ID]; ok {
		onto.AddChild(
			app.wrapped(app.kit, "No reply: "+failure.reason, theme.Risk, &page.inside),
			app.flow(&page.inside,
				app.button("Try again", "", theme.Accent, theme.OnKind, func() { page.ask(shown.ID, failure.about) }),
				app.button("Never mind", "", theme.Button, theme.Text, func() {
					delete(app.failures, shown.ID)
					app.refresh()
				}),
			),
		)
	}
}

// makeExchange is something asked about a part and its reply.
func (page *specifyPage) makeExchange(exchange part.Exchange) *widget.Container {
	app, theme := page.app, page.app.palette
	box := app.column(4, app.kit.Insets(12, 12, 8, 8))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Raised, nil, int(pieceRadius*scale), 0)
	})
	box.AddChild(
		app.wrapped(app.kit, "You: "+exchange.Asked, theme.Dim, &page.thread),
		app.wrapped(app.kit, exchange.Reply, theme.Text, &page.thread),
	)
	return box
}

// command is an action on a part as its card, the menu and the keys give
// it.
type command struct {
	action part.Action
	label  string
	tip    string
	key    ebiten.Key
	// keyName is the key as it is shown.
	keyName string
}

// mainCommand is what Enter does: settles the part the plain way.
func mainCommand(shown *part.Part) (command, bool) {
	made := command{key: ebiten.KeyEnter, keyName: "Enter"}
	switch {
	case shown.Allows(part.Use):
		made.action, made.label, made.tip = part.Use, "Use the change", "The part becomes what is proposed, for you to settle"
	case shown.Allows(part.Answer):
		made.action, made.label, made.tip = part.Answer, "Answer…", "Write your own answer"
	case shown.Allows(part.Accept) && shown.Kind == part.Risk:
		made.action, made.label, made.tip = part.Accept, "Accept as known", "Goes into the spec as a known risk"
	case shown.Allows(part.Accept):
		made.action, made.label, made.tip = part.Accept, "Accept", "Goes into the spec as it stands"
	default:
		return command{}, false
	}
	if _, reviewed := part.Reviewed(shown.Scope); reviewed && made.action == part.Accept {
		made.tip = "It stays in the work as it is"
	}
	return made, true
}

// otherCommands are the actions after the main one, in order.
var otherCommands = []command{
	{part.Refuse, "Keep it as it is", "The change is turned down, and not proposed again", ebiten.KeyK, "k"},
	{part.Delegate, "You propose", "The agent proposes an answer, as a decision for you to settle", ebiten.KeyY, "y"},
	{part.Edit, "Edit…", "Put it in your own words", ebiten.KeyE, "e"},
	{part.Object, "Object…", "Send it back with a reason", ebiten.KeyO, "o"},
	{part.Divide, "Divide", "Cut it into smaller parts", ebiten.KeyD, "d"},
	{part.Drop, "Drop", "Rule it out: it stays out of the spec", ebiten.KeyDelete, "Delete"},
	{part.Reopen, "Reopen", "Take back what you settled", ebiten.KeyR, "r"},
	{part.Ask, "Prompt…", "Your own question or instruction, about this part only", ebiten.KeyP, "p"},
}

// railCommands are the ways to settle a guard rail that is crossed.
var railCommands = []command{
	{part.Drop, "Keep the rail", "It isn't to be crossed: Claude finds another way, or leaves it out", ebiten.KeyEnter, "Enter"},
	{part.Accept, "Allow it once", "For this piece of work alone. It is in the decision log", ebiten.KeyA, "a"},
	{part.ChangeRail, "Change the rail…", "From now on it says something else", ebiten.KeyC, "c"},
}

// commandsOf are the actions that apply to a part now, the main one first.
func commandsOf(shown *part.Part) []command {
	var commands []command
	if shown.Allows(part.ChangeRail) {
		return append(slices.Clone(railCommands), otherCommands[len(otherCommands)-1]) // and to ask about it
	}
	if first, ok := mainCommand(shown); ok {
		commands = append(commands, first)
	}
	for _, each := range otherCommands {
		if shown.Allows(each.action) {
			commands = append(commands, each)
		}
	}
	return commands
}

func (page *specifyPage) actionButtons(shown *part.Part, kind color.Color) []widget.PreferredSizeLocateableWidget {
	app, theme := page.app, page.app.palette
	buttons := page.iterationButtons(shown, kind)
	for index, each := range commandsOf(shown) {
		run := func() { page.act(shown.ID, each.action) }
		tip := each.tip + " (" + each.keyName + ")"
		if index == 0 && each.key == ebiten.KeyEnter {
			buttons = append(buttons, app.button(each.label, tip, kind, theme.OnKind, run))
			continue
		}
		buttons = append(buttons, app.kit.FlatButton(each.label, tip, run))
	}
	var explain *widget.Button
	explain = app.kit.FlatButton("Explain ▼", "Changes nothing: the reply shows under the part (x)", func() {
		rect := explain.GetWidget().Rect
		page.openPrompts(shown.ID, stdimage.Pt(rect.Min.X, rect.Max.Y), false)
	})
	buttons = append(buttons, explain)
	var links *widget.Button
	links = app.kit.FlatButton("Links ▼", "What it relates to, and why: follow, remove or add a link (l)", func() {
		rect := links.GetWidget().Rect
		page.openLinks(shown.ID, stdimage.Pt(rect.Min.X, rect.Max.Y), false)
	})
	buttons = append(buttons, links)
	if shown.Allows(part.Ask) {
		key := partTopic(shown.ID)
		buttons = append(buttons, app.kit.FlatButton(app.talkLabel(key, shown.Thread), "A conversation about this alone (t)", func() {
			page.pick(shown.ID)
			app.talk.open(key)
		}))
	}
	return buttons
}

// cardItems are a card's menu: ways to begin talking about it, and what can
// be done with it.
func (page *specifyPage) cardItems(id string) []menu.Item {
	app := page.app
	found := app.board.Find(id)
	if found == nil {
		return nil
	}
	var items []menu.Item
	if found.Allows(part.Ask) {
		items = append(app.starters(partTopic(id), found.Kind), menu.Separator)
	}
	for _, each := range commandsOf(found) {
		items = append(items, menu.Item{Name: each.label, Run: func() { page.act(id, each.action) }})
	}
	items = append(items, menu.Separator, menu.Item{Name: "Links", Items: page.linkItems(id)})
	if found.Kind == part.Iteration {
		items = append(append(items, menu.Separator), page.iterationItems(id)...)
	}
	return items
}

// openPrompts lists what can be asked about a part.
func (page *specifyPage) openPrompts(id string, point stdimage.Point, byKeyboard bool) {
	page.pick(id)
	page.app.popup.Open(page.promptItems(id), point, page.app.root.GetWidget().Rect, byKeyboard)
}

// promptItems are the user's questions about a part of its kind.
func (page *specifyPage) promptItems(id string) []menu.Item {
	app := page.app
	found := app.board.Find(id)
	if found == nil {
		return nil
	}
	var items []menu.Item
	for _, template := range app.questions.For(found.Kind) {
		items = append(items, menu.Item{Name: template.Name(), Run: func() { page.askFrom(id, template) }})
	}
	return append(items, menu.Separator, menu.Item{Name: "Edit the questions…", Run: func() { app.show(onTemplates) }})
}

// askFrom asks a template's question about a part, once the user has seen
// what goes with it and said what more there is to say.
func (page *specifyPage) askFrom(id string, template *question.Template) {
	app := page.app
	found := app.board.Find(id)
	if found == nil {
		return
	}
	make := func(text string, choice material.Choice) about {
		asked := about{action: part.Ask, asked: template.Name(), explains: true, how: template.Instructions, choice: &choice}
		if text != "" {
			asked.asked += ": " + text
		}
		return asked
	}
	input := template.Input
	if input == "" {
		input = askAtOnce
	}
	app.box.open(boxed{
		title: template.Name() + ": " + cut(found.Title, 100), text: input, optional: template.Input == "",
		along: along{
			about:  found.Title + "\n" + found.Body,
			always: []string{"The description", "This part, and the rest of the spec's"},
			request: func(text string, choice material.Choice) agent.Request {
				return app.aboutPart(found, make(text, choice))
			},
		},
	}, func(text string, choice material.Choice) {
		if asked := make(text, choice); !page.ask(id, asked) && app.asides[id] == nil {
			// What was written stays, to ask when it can be.
			app.failures[id] = failed{about: asked, reason: "It could not be asked just then."}
			app.refresh()
		}
	})
}
