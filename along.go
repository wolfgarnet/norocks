package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/files"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
)

const (
	// previewLetters is how much of a prompt is shown; Copy takes no more.
	previewLetters = 40000
	// answersOffered is how many earlier answers are offered to go along.
	answersOffered = 12
)

// compose is a request with the materials that go along, as they are now.
func (app *app) compose(request agent.Request, materials []material.Material) (agent.Request, error) {
	given, err := material.Gather(materials)
	if err != nil {
		return agent.Request{}, err
	}
	// Here, as all that is asked passes here: nothing goes without them.
	return prompt.Rails(prompt.With(request, given), app.project.Rails.Rails), nil
}

// along is what goes with a question being written: what always does, what
// can be left out, and what the user adds.
type along struct {
	// always is what the agent is told whatever is chosen.
	always []string
	// tells says the description and the spec can be left out.
	tells bool
	// folderStays says the code must be readable, as it is what is asked
	// about.
	folderStays bool
	// before is what went with it the last time; nil offers what goes with
	// everything in the project.
	before *material.Choice
	// about is what the question is about, to pick documents by, and not
	// the answer it goes on from, which goes along anyway.
	about string
	not   *question.Answer
	// place is the code it is about, to find its uses and reasons; nil for
	// none, or when they went along before.
	place *question.Place
	// request is what would be sent, to show it.
	request func(text string, choice material.Choice) agent.Request
}

// offer is a thing that can go along, on or off.
type offer struct {
	label string
	// short is what it is called in a few words; "" for a material.
	short    string
	tip      string
	on       bool
	material *material.Material
	// picked says the app picked it, and the user hasn't touched it.
	picked bool
	// leave notes in the choice that it is left out.
	leave func(choice *material.Choice)
}

// offered are the things that can go along with something being written.
type offered struct {
	offers []*offer
}

// pickFor offers what shares some words, on until it is left out, in place
// of what was picked before; true when that changed. What the user added, or
// clicked, stays as they have it.
func (offered *offered) pickFor(app *app, words string, not *question.Answer) bool {
	picked := app.picksFor(words, not, offered.offers)
	var before []material.Material
	for _, each := range offered.offers {
		if each.picked {
			before = append(before, *each.material)
		}
	}
	if slices.Equal(before, picked) {
		return false
	}
	offered.offers = slices.DeleteFunc(offered.offers, func(each *offer) bool { return each.picked })
	for _, each := range picked {
		made := offerOf(each, true)
		made.picked = true
		made.tip = strings.TrimSpace(each.Path + "\nPicked for the words it shares with your question")
		offered.offers = append(offered.offers, made)
	}
	return true
}

// take has something the user adds go along, unless it can't be read.
func (offered *offered) take(added material.Material) error {
	if _, err := added.Read(); err != nil {
		return err
	}
	for _, each := range offered.offers {
		if each.material != nil && each.material.Same(added) {
			each.on, each.picked = true, false
			return nil
		}
	}
	offered.offers = append(offered.offers, offerOf(added, true))
	return nil
}

// offers are the things to choose from as a box opens.
func (app *app) offers(along along) []*offer {
	before := material.Choice{Materials: app.project.Materials}
	if along.before != nil {
		before = *along.before
	}
	var made []*offer
	if along.tells && strings.TrimSpace(app.describe.editor.GetText()) != "" {
		made = append(made, &offer{label: "The description", short: "the description", on: !before.NoDescription, leave: func(choice *material.Choice) { choice.NoDescription = true }})
	}
	if along.tells && app.specBegun() {
		made = append(made, &offer{label: "The spec", short: "the spec", tip: "What you accepted and answered so far", on: !before.NoSpec, leave: func(choice *material.Choice) { choice.NoSpec = true }})
	}
	if app.project.Folder != "" && !along.folderStays {
		made = append(made, &offer{
			label: "The code in " + shortPath(app.project.Folder), short: "your code", tip: "The agent looks up what it needs in it", on: !before.NoFolder,
			leave: func(choice *material.Choice) { choice.NoFolder = true },
		})
	}
	for _, each := range before.Materials {
		made = append(made, offerOf(each, true))
	}
	for _, each := range app.project.Materials {
		if !slices.ContainsFunc(before.Materials, each.Same) {
			made = append(made, offerOf(each, false))
		}
	}
	return made
}

func offerOf(material material.Material, on bool) *offer {
	return &offer{label: material.Name, tip: material.Path, on: on, material: &material}
}

// chosen is the choice the offers stand at.
func chosen(offers []*offer) material.Choice {
	var choice material.Choice
	for _, each := range offers {
		switch {
		case each.on && each.material != nil:
			choice.Materials = append(choice.Materials, *each.material)
		case !each.on && each.leave != nil:
			each.leave(&choice)
		}
	}
	return choice
}

// specBegun says something is accepted, answered or written.
func (app *app) specBegun() bool { return app.board.Spec("") != (&part.Board{}).Spec("") }

// wentAlong says what went with an answer.
func (app *app) wentAlong(answer *question.Answer) string {
	var names []string
	add := func(name string, goes bool) {
		if goes {
			names = append(names, name)
		}
	}
	tells := answer.Makes != question.Answers
	add("the description", tells || !answer.Goes.NoDescription && strings.TrimSpace(app.describe.editor.GetText()) != "")
	add("the parts of the spec", tells && len(app.board.Parts) > 0)
	add("the spec", !tells && !answer.Goes.NoSpec && app.specBegun())
	add("the code", app.project.Folder != "" && !answer.Goes.NoFolder)
	for _, each := range answer.Goes.Materials {
		names = append(names, each.Name)
	}
	if len(names) == 0 {
		return "Nothing goes along with what you ask here."
	}
	return "Goes along with what you ask here: " + strings.Join(names, ", ") + "."
}

// makeAlong is the part of the box on what goes with the question.
func (box *askBox) makeAlong() []widget.PreferredSizeLocateableWidget {
	app, theme := box.app, box.app.palette
	var chips []widget.PreferredSizeLocateableWidget
	for _, each := range box.asks.along.always {
		chips = append(chips, app.pill(cut(each, 70), mix(theme.Accent, theme.Background, 0.18), theme.Text))
	}
	for _, each := range box.offers {
		name := cut(each.label, 60)
		if each.picked {
			name += " · picked"
		}
		label, fill, ink, tip := name, theme.Button, theme.Dim, "Click to take it along"
		if each.on {
			label, fill, ink, tip = "✓ "+name, theme.Accent, theme.OnKind, "Click to leave it out"
		}
		if each.tip != "" {
			tip = each.tip + "\n" + tip
		}
		chips = append(chips, app.button(label, tip, fill, ink, func() {
			box.again(func() { each.on, each.picked = !each.on, false })
		}))
	}
	if box.finding != nil {
		chips = append(chips, app.pill("Looking for uses and reasons…", theme.Raised, theme.Dim))
	}
	picks := "✓ Picks documents for me"
	if app.project.NoPicking {
		picks = "Pick documents for me"
	}
	var add *widget.Button
	add = app.kit.FlatButton("Add ▼", "A document, code or an earlier answer for the agent to go by", func() {
		rect := add.GetWidget().Rect
		app.popup.Open(app.addItems(box.add, func(problem string) { box.again(func() { box.problem = problem }) }), rect.Min.Add(rect.Size()), app.root.GetWidget().Rect, false)
	})
	chips = append(chips, add, app.kit.FlatButton(picks, "Documents and earlier answers that share the question's words, and for code where it is used and what its commits say", func() {
		box.again(func() { app.project.NoPicking = !app.project.NoPicking })
		box.pick()
	}), app.kit.FlatButton("See the whole prompt", "Just what would be sent", box.preview))
	return []widget.PreferredSizeLocateableWidget{
		app.wrapped(app.kit, "What goes along with it", theme.Dim, &box.goes),
		app.flow(&box.goes, chips...),
	}
}

// again changes the box around what is written in it.
func (box *askBox) again(change func()) {
	box.problem = ""
	change()
	box.build()
	box.app.focusSoon(box.editor)
}

// addItems are what can be added to go along; fail is told what is wrong.
func (app *app) addItems(add func(material.Material), fail func(problem string)) []menu.Item {
	items := []menu.Item{{Name: "A document…", Run: func() { app.pickDocument(add) }}}
	if picked, ok := app.browser.material(); ok {
		items = append(items, menu.Item{Name: "Picked in the code: " + cut(picked.Name, 60), Run: func() { add(picked) }})
	}
	items = append(items, menu.Item{Name: "The text on the clipboard", Run: func() {
		text := strings.TrimSpace(app.kit.Paste())
		if text == "" {
			fail("There is no text on the clipboard")
			return
		}
		line, _, _ := strings.Cut(text, "\n")
		add(material.Material{Name: "Pasted: " + cut(line, 30), Text: text})
	}})
	var answers []menu.Item
	for _, each := range slices.Backward(app.project.Answers) {
		if each.Waiting() || len(answers) == answersOffered {
			continue
		}
		made := answerMaterial(each)
		answers = append(answers, menu.Item{Name: made.Name, Run: func() { add(made) }})
	}
	if len(answers) > 0 {
		items = append(items, menu.Item{Name: "An earlier answer", Items: answers})
	}
	return items
}

// add takes a material along, or says why it can't be.
func (box *askBox) add(added material.Material) {
	if !box.isOpen() {
		return
	}
	box.again(func() {
		if err := box.take(added); err != nil {
			box.problem = sentence(err.Error())
		}
	})
}

// preview shows what would be sent as it stands.
func (box *askBox) preview() {
	choice := chosen(box.offers)
	if err := box.app.showPrompt(box.asks.along.request(strings.TrimSpace(box.editor.GetText()), choice), choice.Materials); err != nil {
		box.again(func() { box.problem = sentence(err.Error()) })
	}
}

// legible is a request to read: what stands in it as JSON has its marks
// put back.
func legible(request agent.Request) string {
	text := "WHO THE AGENT IS\n\n" + request.System + "\n\nWHAT IT IS ASKED\n\n" +
		strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\t`, "  ", `\"`, `"`, `\u003c`, "<", `\u003e`, ">", `\u0026`, "&").Replace(request.Prompt)
	text = strings.ReplaceAll(text, "\t", "  ")
	if letters := []rune(text); len(letters) > previewLetters {
		text = string(letters[:previewLetters]) + fmt.Sprintf("\n\n… and %d letters more, not shown here", len(letters)-previewLetters)
	}
	return text
}

// pickDocument asks for a file to go along.
func (app *app) pickDocument(take func(material.Material)) {
	app.leaveEditors()
	app.picker.Open(files.Request{Kind: files.PickFile, Title: "A document for the agent to go by", Folder: app.project.Folder}, func(path string) {
		take(material.OfFile(path))
	})
}

// documentButtons are what goes with everything asked in the project.
func (app *app) documentButtons() []widget.PreferredSizeLocateableWidget {
	theme := app.palette
	var buttons []widget.PreferredSizeLocateableWidget
	for _, each := range app.project.Materials {
		buttons = append(buttons, app.button("✓ "+cut(each.Name, 50), each.Path+"\nClick to take it away", theme.Button, theme.Text, func() {
			app.dropDocument(each)
		}))
	}
	return append(buttons, app.kit.FlatButton("Add a document…", "Goes with everything you ask in this project", func() {
		app.pickDocument(app.addDocument)
	}))
}

// addDocument has a document go with everything asked in the project.
func (app *app) addDocument(added material.Material) {
	if _, err := added.Read(); err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	if !slices.ContainsFunc(app.project.Materials, added.Same) {
		app.project.Materials = append(slices.Clone(app.project.Materials), added)
	}
	app.describe.rebuild()
	app.refresh()
}

func (app *app) dropDocument(dropped material.Material) {
	app.project.Materials = slices.DeleteFunc(slices.Clone(app.project.Materials), dropped.Same)
	app.describe.rebuild()
	app.refresh()
}

// connected takes up code the project was connected to from the box, the
// rest as it was chosen.
func (box *askBox) connected() {
	choice := chosen(box.offers)
	choice.NoFolder = false
	asks := box.asks.along
	asks.before = &choice
	box.app.readLibrary()
	box.again(func() { box.offers = box.app.offers(asks) })
}
