package main

import (
	"image/color"
	"slices"
	"strings"

	stdimage "image"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/history"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
)

// exploring is picked on Start as a quick question is, for an idea to explore.
var exploring = &question.Template{Title: "Explore an idea", Input: "What is the idea? Half a sentence is enough."}

const exploringSays = "For what isn't a plan yet: Claude gives ways to go on, and you say what it becomes"

// surpriseMe is what asks for ways on that are further off.
const surpriseMe = "Surprise me"

// ideaShown is how many of each kind the list at the right has.
const ideaShown = 12

// explored takes what came back for an idea.
func (app *app) explored(answer *question.Answer, last agent.Event) error {
	made, err := prompt.ReadExplored(last)
	if err != nil {
		return err
	}
	if made.Ways = answer.Fresh(made.Ways); len(made.Ways) == 0 {
		return prompt.ErrNoWays
	}
	app.takeWays(answer, made)
	return nil
}

func (app *app) takeWays(answer *question.Answer, made prompt.Explored) {
	if title := brief(made.Title, 60); title != "" && !answer.Named && len(answer.Turns) == 1 {
		answer.Title = title
	}
	turn := answer.Last()
	turn.Sections, turn.Gist = made.Ways, made.Gist
}

// explore goes on with an idea: with what the user made of the ways on, and what
// they wrote.
func (app *app) explore(answer *question.Answer, text string) {
	if app.answering[answer.ID] != nil || answer.Waiting() {
		return
	}
	said := answer.News()
	if path := answer.Path(answer.At); path != nil && answer.LastOn(path.ID) < 0 {
		text = path.Begins + "\n" + text
	}
	if text = strings.TrimSpace(text); text != "" {
		if len(said) > 0 {
			said = append(said, "")
		}
		said = append(said, text)
	}
	if len(said) == 0 {
		said = []string{"More ways to go on"}
	}
	answer.Tell()
	app.followUp(answer, strings.Join(said, "\n"))
}

// settleWay changes what the user makes of a way on, so that it can be undone.
func (app *app) settleWay(answer *question.Answer, path []int, name string, change func(section *question.Section)) {
	section := answer.Section(path...)
	if section == nil || section.Way == nil {
		return
	}
	id, before := answer.ID, *section
	was := *section.Way
	change(section)
	after, now := *section, *section.Way
	put := func(from question.Section, way question.Way) func() {
		return func() {
			answer := app.answer(id)
			if answer == nil {
				return
			}
			if section := answer.Section(path...); section != nil && section.Way != nil {
				// What was shown of it since stays, as long as it says the same.
				if section.Title != from.Title || section.Body != from.Body {
					section.Title, section.Body, section.Figure, section.Code, section.Sketch, section.Earlier = from.Title, from.Body, from.Figure, from.Code, from.Sketch, from.Earlier
				}
				*section.Way = way
			}
			app.refresh()
		}
	}
	app.steps.Add(history.Step{Name: name, Undo: put(before, was), Redo: put(after, now)})
	app.refresh()
}

// stand has a way on agreed to, kept as a maybe or ruled out; the same again takes
// that back.
func (app *app) stand(answer *question.Answer, path []int, stand question.Stand) {
	app.settleWay(answer, path, "What you make of it", func(section *question.Section) {
		way := section.Way
		if way.Said = ""; way.Stand == stand {
			stand = question.NoStand
		}
		way.Stand = stand
	})
}

// answerWay agrees to a way on with an answer: one that was picked, or the user's own.
func (app *app) answerWay(answer *question.Answer, path []int, said string) {
	app.settleWay(answer, path, "Answer", func(section *question.Section) {
		way := section.Way
		if way.Stand == question.Agreed && way.Said == said {
			way.Stand, way.Said = question.NoStand, ""
			return
		}
		way.Stand, way.Said = question.Agreed, said
	})
}

func (app *app) deepen(answer *question.Answer, path []int) {
	app.settleWay(answer, path, "Go deeper", func(section *question.Section) { section.Way.Deeper = !section.Way.Deeper })
}

func (app *app) writeAnswerTo(answer *question.Answer, path []int) {
	section := answer.Section(path...)
	app.forms.Open(form.Form{
		Title: brief(section.Title, 70), Submit: "Answer",
		Fields: []form.Field{{Name: "said", Label: "Your answer", Value: section.Way.Said, Required: true}},
	}, func(values form.Values) { app.answerWay(answer, path, oneLine(values["said"])) })
}

// changeWay has the user say it in their own words, which they then agree to.
func (app *app) changeWay(answer *question.Answer, path []int) {
	section := answer.Section(path...)
	app.forms.Open(form.Form{
		Title: "Say it your way", Submit: "Agree to this",
		Fields: []form.Field{
			{Name: "title", Label: "In a sentence", Value: section.Title, Required: true},
			{Name: "body", Label: "More about it", Value: oneLine(section.Body)},
		},
	}, func(values form.Values) { app.reword(answer, path, values["title"], values["body"]) })
}

func (app *app) reword(answer *question.Answer, path []int, title string, body string) {
	app.settleWay(answer, path, "Say it your way", func(section *question.Section) {
		// Cut to its end, so that undoing doesn't share what is added to.
		section.Earlier = slices.Clip(section.Earlier)
		section.Rewrite(strings.TrimSpace(title), strings.TrimSpace(body))
		section.Way.Stand, section.Way.Said = question.Agreed, ""
	})
}

// writeDown has the user add something they have agreed with themselves on.
func (app *app) writeDown(answer *question.Answer) {
	app.forms.Open(form.Form{
		Title: "Write something down", Submit: "Agreed",
		Fields: []form.Field{{Name: "title", Label: "In a sentence", Required: true}, {Name: "body", Label: "More about it"}},
	}, func(values form.Values) { app.putDown(answer, values["title"], values["body"]) })
}

// putDown puts what the user wrote with the last ways on there are.
func (app *app) putDown(answer *question.Answer, title string, body string) {
	if title = strings.TrimSpace(title); title == "" {
		return
	}
	at := answer.LastOn(answer.At)
	if at >= 0 && len(answer.Turns[at].Sections) == 0 {
		at = -1
	}
	if at < 0 {
		app.window.Notices.Notify("Wait for the first ways on, or stop Claude")
		return
	}
	turn := &answer.Turns[at]
	turn.Sections = append(turn.Sections, question.Section{Title: title, Body: strings.TrimSpace(body), Way: &question.Way{Kind: question.Own}})
	app.stand(answer, []int{at, len(turn.Sections) - 1}, question.Agreed)
}

// wayColour tells the kinds apart, beside their names.
func (theme *colours) wayColour(kind question.WayKind) color.Color {
	switch kind {
	case question.Asks:
		return theme.Question
	case question.Fork:
		return theme.Decision
	case question.WeakSpot:
		return theme.Risk
	case question.Shape, question.Smallest, question.Join:
		return theme.Requirement
	case question.InApp:
		return theme.Step
	case question.Own:
		return theme.Accent
	}
	return theme.Iteration
}

// standSays is what the user made of a way on, "" for nothing.
func standSays(way *question.Way) string {
	switch {
	case way.Stand == question.Agreed:
		return "Agreed"
	case way.Stand == question.Maybe:
		return "Maybe"
	case way.Stand == question.RuledOut:
		return "Ruled out"
	case way.Deeper:
		return "Go deeper"
	}
	return ""
}

func (app *app) standLook(way *question.Way) (glyph, color.Color) {
	switch way.Stand {
	case question.Agreed:
		return markDone, app.palette.Done
	case question.Maybe:
		return markReview, app.palette.Text
	case question.RuledOut:
		return markLeftOut, app.palette.Dim
	}
	return markWaiting, app.palette.Waits
}

// makeWays is where an idea has come to: what it is taken to be, and the ways on.
func (page *sessionPage) makeWays(answer *question.Answer, turn int) {
	app := page.app
	page.lead("What I take it to be", false)
	if gist := answer.Turns[turn].Gist; gist != "" {
		page.content.AddChild(app.markdown(gist, &page.inside)...)
	}
	page.addView(answer)
	for place := range answer.Turns[turn].Sections {
		page.addWay(page.content, &page.ways, answer, []int{turn, place}, true)
	}
	if done := ofTurn(&answer.Turns[turn]); done.some() {
		page.offers(page.content, app.deedsButton(done, true))
	}
	label, tip := "More ways on", "Mark what you like first, or just go on"
	if news := len(answer.News()); news > 0 {
		label, tip = "Go on", "Claude is told what you made of these"
	}
	// What is written goes along with either.
	send := func(text string) {
		written := strings.TrimSpace(page.editor.GetText())
		page.editor.SetText("")
		app.explore(answer, strings.TrimSpace(text+"\n"+written))
	}
	buttons := []widget.PreferredSizeLocateableWidget{
		page.main(label, tip, func() { send("") }),
		page.other(surpriseMe, "Ways on that are further off", func() { send(surpriseMe) }),
		app.menuButton("Show it ▼", "In a few lines, as a chart, as a sketch of a screen or as code", func() []menu.Item { return app.viewItems(answer) }),
		app.menuButton("Make something of it ▼", "A spec, a piece of work or a document. The idea stays", func() []menu.Item { return app.makeItems(answer) }),
	}
	if !page.beside.shows() {
		buttons = append(buttons, app.menuButton("The idea so far ▼", "What is agreed on, maybe, open and ruled out", func() []menu.Item { return app.ideaItems(answer) }))
	}
	page.offers(page.foot, buttons...)
	page.write(answer.ID, "Or say it in your own words")
}

// addWay is a way on as a card. Those of earlier rounds have what can be made of
// them in a menu.
func (page *sessionPage) addWay(onto *widget.Container, inside *slot, answer *question.Answer, path []int, now bool) {
	app, theme := page.app, page.app.palette
	section, key := answer.Section(path...), sectionTopic(answer.ID, path)
	way := section.Way
	colour := theme.wayColour(way.Kind)
	box := app.column(8, app.kit.Insets(20, 12, 12, 12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		if page.sought == key {
			return widgets.EdgedImage(theme.Raised, theme.Accent, int(cardRadius*scale), max(2, int(2*scale)))
		}
		return widgets.RoundedImage(theme.Raised, colour, int(cardRadius*scale), int(5*scale))
	})
	page.cards[key] = box
	pills := []widget.PreferredSizeLocateableWidget{app.pill(way.Kind.String(), colour, theme.OnKind)}
	if says := standSays(way); says != "" {
		pills = append(pills, app.pill(says, mix(colour, theme.Raised, 0.15), theme.Text))
	}
	if !now {
		label := "Change ▼"
		if way.Stand == question.NoStand {
			label = "Take it up ▼"
		}
		pills = append(pills, app.smallMenu(label, "Agree to it, maybe, no, or go deeper", func() []menu.Item { return app.wayItems(answer, path) }))
	}
	if parted := app.partedItems(answer, path); len(parted) > 0 {
		pills = append(pills, app.smallMenu("Explored apart ▼", "The paths it has", func() []menu.Item { return parted }))
	}
	if way.Stand != question.RuledOut && len(app.showItems(key)) > 0 {
		pills = append(pills, app.smallMenu("Show it ▼", "As a chart, a sketch of a screen or code", func() []menu.Item { return app.showItems(key) }))
	}
	ink := color.Color(theme.Strong)
	if way.Stand == question.RuledOut {
		ink = theme.Dim
	}
	box.AddChild(app.flow(inside, pills...), app.readable(app.strong, section.Title, ink, inside))
	if way.Stand != question.RuledOut {
		if section.Body != "" {
			box.AddChild(app.markdown(section.Body, inside)...)
		}
		app.addFigure(box, section.Figure, nil, inside)
		app.addSketch(box, section.Sketch, inside, func() []menu.Item { return app.sketchedItems(answer, path) })
		app.addCode(box, "", section.Title, section.Code, inside)
		if way.Against != "" {
			box.AddChild(app.readable(app.kit, "Goes against: "+way.Against, theme.Risk, inside))
		}
	}
	if way.Said != "" && !(now && slices.Contains(way.Choices, way.Said)) {
		box.AddChild(app.readable(app.kit, "You: "+way.Said, theme.Accent, inside))
	}
	for _, each := range section.Under {
		box.AddChild(app.readable(app.kit, "Concluded: "+strings.TrimSpace(each.Title+"\n"+each.Body), theme.Text, inside))
	}
	app.addWaiting(box, key, inside)
	if now {
		page.addMarks(box, inside, answer, path)
	}
	app.talksOnDouble(box, key, nil)
	onRightPress(box, func(point stdimage.Point) {
		app.popup.Open(append(app.wayItems(answer, path), app.asked.sectionItems(section, key)...), point, app.root.GetWidget().Rect, false)
	})
	onto.AddChild(box)
}

// addMarks are the buttons that say what the user makes of a way on.
func (page *sessionPage) addMarks(box *widget.Container, inside *slot, answer *question.Answer, path []int) {
	app, theme := page.app, page.app.palette
	way := answer.Section(path...).Way
	button := func(label string, tip string, lit bool, run func()) widget.PreferredSizeLocateableWidget {
		if lit {
			return app.button("✓ "+label, "Press again to take it back", theme.Accent, theme.OnKind, run)
		}
		return app.button(label, tip, theme.Button, theme.Text, run)
	}
	if way.Picks() {
		var picks []widget.PreferredSizeLocateableWidget
		for _, each := range way.Choices {
			picks = append(picks, button(each, "Agrees to this one", way.Said == each, func() { app.answerWay(answer, path, each) }))
		}
		picks = append(picks, app.kit.FlatButton("My own answer…", "", func() { app.writeAnswerTo(answer, path) }))
		box.AddChild(app.flow(inside, picks...))
	}
	var marks []widget.PreferredSizeLocateableWidget
	if !way.Picks() {
		marks = append(marks, button("Keep", "It is part of the idea", way.Stand == question.Agreed, func() { app.stand(answer, path, question.Agreed) }))
	}
	marks = append(marks,
		button("Go deeper", "The next ways on take this further", way.Deeper, func() { app.deepen(answer, path) }),
		button("Maybe", "Kept in mind, and not agreed on", way.Stand == question.Maybe, func() { app.stand(answer, path, question.Maybe) }),
		button("No", "It isn't suggested again", way.Stand == question.RuledOut, func() { app.stand(answer, path, question.RuledOut) }),
	)
	if len(app.partedItems(answer, path)) == 0 {
		marks = append(marks, app.kit.FlatButton(apartLabel(way), apartSays, func() { app.partWay(answer, path) }))
	}
	box.AddChild(app.flow(inside, marks...))
}

const apartSays = "A path of its own, with ways on and an idea so far of its own. This one stays as it is"

func apartLabel(way *question.Way) string {
	if way.Kind == question.Fork && len(way.Choices) > 1 {
		return "Explore each apart"
	}
	return "Explore apart"
}

// wayItems are what can be made of a way on, wherever it is told of.
func (app *app) wayItems(answer *question.Answer, path []int) []menu.Item {
	way := answer.Section(path...).Way
	var items []menu.Item
	add := func(name string, on bool, run func()) {
		if on {
			name = "✓ " + name
		}
		items = append(items, menu.Item{Name: name, Run: run})
	}
	if way.Picks() {
		for _, each := range way.Choices {
			add(each, way.Said == each, func() { app.answerWay(answer, path, each) })
		}
		add("My own answer…", false, func() { app.writeAnswerTo(answer, path) })
	} else {
		add("Keep", way.Stand == question.Agreed, func() { app.stand(answer, path, question.Agreed) })
	}
	add("Go deeper", way.Deeper, func() { app.deepen(answer, path) })
	add("Maybe", way.Stand == question.Maybe, func() { app.stand(answer, path, question.Maybe) })
	add("No", way.Stand == question.RuledOut, func() { app.stand(answer, path, question.RuledOut) })
	if parted := app.partedItems(answer, path); len(parted) > 0 {
		items = append(items, parted...)
	} else {
		add(apartLabel(way), false, func() { app.partWay(answer, path) })
	}
	add("Say it your way…", false, func() { app.changeWay(answer, path) })
	return append(items, menu.Separator)
}

// soFarItems are what can be done with something in the idea so far.
func (app *app) soFarItems(answer *question.Answer, path []int) []menu.Item {
	key := sectionTopic(answer.ID, path)
	return append([]menu.Item{
		{Name: "Show where it came up", Run: func() { app.session.seek(key) }},
		{Name: "Talk about it…", Run: func() { app.talk.open(key) }},
		menu.Separator,
	}, app.wayItems(answer, path)...)
}

// soFarLists are the lists of the idea so far, by name.
func soFarLists(answer *question.Answer) []soFarList {
	so := answer.SoFar()
	return []soFarList{{"Agreed", so.Agreed}, {"Maybe", so.Maybe}, {"Open", so.Open}, {"Ruled out", so.RuledOut}}
}

type soFarList struct {
	name string
	ways []question.Placed
}

// ideaItems are the idea so far as a menu.
func (app *app) ideaItems(answer *question.Answer) []menu.Item {
	var items []menu.Item
	for _, list := range soFarLists(answer) {
		var inside []menu.Item
		for _, each := range slices.Backward(list.ways) {
			inside = append(inside, menu.Item{Name: brief(each.Section.Says(), 70), Items: app.soFarItems(answer, each.Path)})
		}
		if len(inside) > 0 {
			items = append(items, menu.Item{Name: list.name + " · " + counted(len(inside), "thing"), Items: inside})
		}
	}
	return append(items,
		menu.Item{Name: "Write something down…", Run: func() { app.writeDown(answer) }},
		menu.Item{Name: "Read all of the idea so far", Run: func() { app.readIdea(answer) }})
}

func (app *app) readIdea(answer *question.Answer) {
	app.reader.open(read{title: answer.Title, lead: "The idea so far", text: answer.Markdown()})
}

// addIdea is the idea so far, the latest of each kind first.
func (list *besideList) addIdea(answer *question.Answer) {
	app := list.app
	if len(answer.Paths) > 0 {
		for _, id := range answer.PathIDs() {
			says := strings.TrimRight(answer.PathName(id)+" · "+inWordsShort(answer, id), " ·")
			list.addMarked(nil, app.icon(markWaiting, app.palette.Iteration), says, "Goes to this path", id == answer.At, func() { app.goPath(answer, id) })
		}
		list.content.AddChild(app.flow(&list.inside, app.kit.FlatButton("The map", "All the paths, and what each came to", func() { app.showMap(answer) })))
	}
	for _, each := range soFarLists(answer) {
		if len(each.ways) == 0 {
			if each.name == "Agreed" {
				list.content.AddChild(app.wrapped(app.kit, "Nothing is agreed on yet. Keep what you like", app.palette.Dim, &list.inside))
			}
			continue
		}
		list.content.AddChild(app.wrapped(app.strong, each.name, app.palette.Text, &list.inside))
		shown := slices.Clone(each.ways)
		slices.Reverse(shown)
		for _, one := range shown[:min(len(shown), ideaShown)] {
			mark, ink := app.standLook(one.Section.Way)
			list.addMarked(nil, app.icon(mark, ink), one.Section.Says(), one.Section.Way.Kind.String(), app.session.sought == sectionTopic(answer.ID, one.Path), func() {
				app.popup.Open(app.soFarItems(answer, one.Path), stdimage.Pt(ebiten.CursorPosition()), app.root.GetWidget().Rect, false)
			})
		}
	}
	list.addViews(answer)
	list.addCame(answer)
	list.content.AddChild(app.flow(&list.inside,
		app.kit.FlatButton("Write something down…", "What you have made up your mind on", func() { app.writeDown(answer) }),
		app.kit.FlatButton("Read all of it", "", func() { app.readIdea(answer) }),
	))
}
