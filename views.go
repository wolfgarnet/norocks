package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/history"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/sample"
)

// seenHow is what Claude is doing while an idea is made to be seen.
var seenHow = map[question.ViewKind]string{
	question.InShort: "telling it in a few lines", question.ForNew: "writing it for someone new to it", question.AsChart: "making a chart of it",
	question.AsSketch: "sketching a screen of it", question.AsCode: "looking at it as code",
}

// viewsShown is how many views the list at the right has.
const viewsShown = 6

// viewOf is what the making of a view of an idea is called: one at a time.
func viewOf(answer *question.Answer) string { return "view " + answer.ID }

// viewItems are the ways to see an idea, and those made of the path on show.
func (app *app) viewItems(answer *question.Answer) []menu.Item {
	var items []menu.Item
	if app.stage(answer) == exploringIt && answer.LastOn(answer.At) >= 0 && app.draws[viewOf(answer)] == nil {
		for _, kind := range question.ViewKinds {
			if app.demo && sample.View(kind) == nil {
				continue
			}
			items = append(items, menu.Item{Name: kind.String(), Run: func() { app.makeView(answer, kind, nil, "") }})
		}
	}
	if made := answer.ViewsOn(answer.At); len(made) > 0 {
		var inside []menu.Item
		for _, each := range made {
			inside = append(inside, menu.Item{Name: app.viewLine(answer, each), Run: func() { app.readView(answer, each) }})
		}
		items = append(items, menu.Separator, menu.Item{Name: "Shown before", Items: inside})
	}
	return items
}

// viewLine is a view in a line: when it was made, and whether it still holds.
func (app *app) viewLine(answer *question.Answer, view *question.View) string {
	line := brief(view.Name(), 60) + " · " + view.When.Format("15:04")
	if answer.Outdated(view) {
		line += " · changed since"
	}
	return line
}

// makeView has the idea, on the path on show, seen another way. was is the one that
// was there, when the user wants it different.
func (app *app) makeView(answer *question.Answer, kind question.ViewKind, was *question.View, wish string) {
	name := viewOf(answer)
	if app.draws[name] != nil || app.stage(answer) != exploringIt || answer.LastOn(answer.At) < 0 {
		app.window.Notices.Notify("Claude is at this idea now: wait for it, or stop it")
		return
	}
	view := answer.NewView(kind, wish)
	if app.demo {
		if made := sample.View(kind); made != nil {
			view.Text, view.Sketch = made.Text, made.Sketch
			answer.AddView(view, app.now())
		}
		app.refresh()
		return
	}
	if app.busy() {
		return
	}
	delete(app.undrawn, name)
	request := app.viewRequest(answer, kind)
	if was != nil {
		request = prompt.Otherwise(request, was.Words(), wish)
	}
	run, err := app.start(request, answer.Goes.Materials)
	if err != nil {
		app.undrawn[name] = sentence(err.Error())
	} else {
		app.draws[name] = &drawing{run: run, view: view, idea: answer.ID}
	}
	app.refresh()
}

// folderFor is where the agent may read for an answer or an idea; "" for nowhere.
func (app *app) folderFor(answer *question.Answer) string {
	if answer.Goes.NoFolder {
		return ""
	}
	return app.project.Folder
}

func (app *app) viewRequest(answer *question.Answer, kind question.ViewKind) agent.Request {
	said, folder := prompt.Drawable{Title: answer.PathName(answer.At), Body: answer.Seen()}, app.folderFor(answer)
	switch kind {
	case question.AsChart:
		return prompt.Draw([]prompt.Drawable{said}, folder)
	case question.AsSketch:
		return prompt.Sketch(said, app.describe.editor.GetText(), folder)
	case question.AsCode:
		return prompt.ShowIdea(said, folder)
	}
	return prompt.Retell(said.Title+"\n\n"+said.Body, kind == question.ForNew)
}

// finishView takes the view that was made. The user may be elsewhere by then: it is kept
// for the path it was asked on.
func (app *app) finishView(name string, drawn *drawing, last agent.Event) {
	defer app.refresh()
	answer, view := app.answer(drawn.idea), drawn.view
	if answer == nil {
		return
	}
	whyNot, err := "", last.Err
	if err == nil {
		switch view.Kind {
		case question.AsChart:
			var figures map[int]*part.Figure
			figures, whyNot, err = prompt.ReadDrawn(last, []prompt.Drawable{{}})
			view.Figure = figures[0]
		case question.AsSketch:
			view.Sketch, whyNot, err = prompt.ReadSketch(last)
		case question.AsCode:
			view.Code, whyNot, err = prompt.ReadShown(last)
			if app.folderFor(answer) == "" {
				view.Code = slices.DeleteFunc(view.Code, func(spot part.Spot) bool { return !spot.Example })
			}
		default:
			view.Text, err = prompt.ReadRetold(last)
		}
	}
	switch {
	case err != nil:
		app.undrawn[name] = app.explain(err)
	case view.Text == "" && view.Figure == nil && view.Sketch == nil && len(view.Code) == 0:
		app.undrawn[name] = strings.TrimSpace("Claude found nothing to show it with. " + whyNot)
	default:
		answer.AddView(view, app.now())
		if app.page != onSession || app.session.current != answer.ID || answer.At != view.Path {
			app.window.Notices.Notify(brief(answer.PathName(view.Path), 40) + " can be seen now: " + strings.ToLower(view.Kind.String()))
		}
	}
}

// addView shows the idea seen another way under what it is taken to be, or that this is
// being made.
func (page *sessionPage) addView(answer *question.Answer) {
	app := page.app
	app.addDrawing(page.content, viewOf(answer), &page.inside)
	view := answer.Viewed()
	if view == nil || app.draws[viewOf(answer)] != nil {
		return
	}
	app.comesIn(page.content, 12, page.news.came(fmt.Sprintf("view/%d", view.ID)), func(onto *widget.Container) {
		app.putView(onto, answer, view, &page.inside)
		onto.AddChild(app.flow(&page.inside,
			app.kit.FlatButton("Say what should be different…", "It is made again, and this one is kept", func() { app.changeView(answer, view) }),
			app.kit.FlatButton("Look at it large", "", func() { app.readView(answer, view) }),
			app.kit.FlatButton("Put it away", "It stays in the list", func() {
				view.Away = true
				app.refresh()
			}),
		))
	})
}

// putView is what a view shows, with a line that says what it is.
func (app *app) putView(onto *widget.Container, answer *question.Answer, view *question.View, inside *slot) {
	theme := app.palette
	says, ink := view.Kind.String(), theme.Dim
	if view.Wish != "" {
		says += " · you wanted: " + brief(view.Wish, 80)
	}
	if answer.Outdated(view) {
		says, ink = says+" · you have settled more since", theme.Waits
	}
	onto.AddChild(app.wrapped(app.small, says, ink, inside))
	if view.Text != "" {
		onto.AddChild(app.markdown(view.Text, inside)...)
	}
	app.addFigure(onto, view.Figure, nil, inside)
	app.addSketch(onto, view.Sketch, inside, nil)
	app.addCode(onto, "", answer.PathName(view.Path), view.Code, inside)
}

// readView shows one over the window, whenever it was made.
func (app *app) readView(answer *question.Answer, view *question.View) {
	offers := []readOffer{{label: "Remove it", run: func() { app.dropView(answer, view) }}}
	if app.stage(answer) == exploringIt && answer.At == view.Path {
		offers = append([]readOffer{
			{label: "Make it again", run: func() { app.makeView(answer, view.Kind, nil, "") }},
			{label: "Say what should be different…", run: func() { app.changeView(answer, view) }},
		}, offers...)
	}
	app.reader.open(read{title: answer.PathName(view.Path), text: view.Words(), offers: offers, fill: func(onto *widget.Container, inside *slot) {
		app.putView(onto, answer, view, inside)
	}})
}

func (app *app) changeView(answer *question.Answer, view *question.View) {
	app.askWish(func(wish string) { app.makeView(answer, view.Kind, view, wish) })
}

// askWish asks what is to be different in something that is made again.
func (app *app) askWish(take func(wish string)) {
	app.forms.Open(form.Form{
		Title: "Make it again", Submit: "Make it",
		Fields: []form.Field{{Name: "wish", Label: "What should be different?", Hint: "As: on a computer, with the prices beside", Required: true}},
	}, func(values form.Values) { take(oneLine(values["wish"])) })
}

// dropView removes a view, which can be undone.
func (app *app) dropView(answer *question.Answer, view *question.View) {
	id, before := answer.ID, answer.Views
	put := func(views []*question.View) func() {
		return func() {
			if answer := app.answer(id); answer != nil {
				answer.Views = views
			}
			app.refresh()
		}
	}
	after := slices.DeleteFunc(slices.Clone(before), func(each *question.View) bool { return each == view })
	app.steps.Add(history.Step{Name: "Remove it", Undo: put(before), Redo: put(after)})
	put(after)()
}

// addViews are the views of the path on show, at the right.
func (list *besideList) addViews(answer *question.Answer) {
	app, made := list.app, answer.ViewsOn(answer.At)
	if len(made) == 0 {
		return
	}
	list.content.AddChild(app.wrapped(app.strong, "Seen another way", app.palette.Text, &list.inside))
	for _, each := range made[:min(len(made), viewsShown)] {
		list.addMarked(nil, app.icon(markDocument, app.palette.Iteration), app.viewLine(answer, each), "Shows it", false, func() { app.readView(answer, each) })
	}
}

// showItems are the ways to see one way on that it isn't shown in yet.
func (app *app) showItems(key string) []menu.Item {
	var items []menu.Item
	if about, ok := app.topic(key); !ok || about.section == nil {
		return nil
	} else if about.section.Figure == nil && app.canDraw(key) {
		items = append(items, menu.Item{Name: question.AsChart.String(), Run: func() { app.draw(key, key) }})
	}
	if app.canSketch(key) {
		items = append(items, menu.Item{Name: question.AsSketch.String(), Run: func() { app.sketch(key, "") }})
	}
	if app.canShowCode(key) {
		items = append(items, menu.Item{Name: "In the code", Run: func() { app.showCode(key) }})
	}
	if app.canShowImages(key) {
		items = append(items, menu.Item{Name: "With its images", Run: func() { app.showImages(key) }})
	}
	return items
}

// sketchOf is what the sketching of a topic is called.
func sketchOf(key string) string { return "sketch " + key }

// sketchable is a way on as it is to be sketched; false for anything else.
func (topic topic) sketchable() (prompt.Drawable, bool) {
	if topic.said != nil || topic.section == nil || topic.section.Way == nil {
		return prompt.Drawable{}, false
	}
	return prompt.Drawable{Title: topic.section.Says(), Body: topic.section.Body}, true
}

// canSketch says a way on has no sketch, and can be asked for one.
func (app *app) canSketch(key string) bool {
	about, ok := app.topic(key)
	if !ok || app.demo || app.draws[sketchOf(key)] != nil {
		return false
	}
	_, ok = about.sketchable()
	return ok && about.section.Sketch == nil
}

// sketch asks for a way on as a sketch of a screen, or for its sketch to be different.
func (app *app) sketch(key string, wish string) {
	name := sketchOf(key)
	about, ok := app.topic(key)
	if !ok || app.draws[name] != nil || app.busy() {
		return
	}
	said, ok := about.sketchable()
	if !ok {
		return
	}
	delete(app.undrawn, name)
	whole := said
	whole.Why = "It is part of this idea: " + about.answer.Gist()
	request := prompt.Sketch(whole, app.describe.editor.GetText(), app.folderFor(about.answer))
	if was := about.section.Sketch; was != nil {
		request = prompt.Otherwise(request, was.Words(), wish)
	}
	run, err := app.start(request, about.answer.Goes.Materials)
	if err != nil {
		app.undrawn[name] = sentence(err.Error())
	} else {
		app.draws[name] = &drawing{run: run, keys: []string{key}, said: []prompt.Drawable{said}, sketch: true}
	}
	app.refresh()
}

func (app *app) finishSketch(name string, drawn *drawing, last agent.Event) {
	defer app.refresh()
	sketch, whyNot, err := (*part.Sketch)(nil), "", last.Err
	if err == nil {
		sketch, whyNot, err = prompt.ReadSketch(last)
	}
	if err != nil {
		app.undrawn[name] = app.explain(err)
		return
	}
	if sketch == nil {
		app.undrawn[name] = "Claude found nothing in it to see on a screen. " + whyNot
		return
	}
	about, ok := app.topic(drawn.keys[0])
	if !ok {
		return
	}
	// What was changed meanwhile isn't what was sketched.
	if now, ok := about.sketchable(); !ok || now.Title != drawn.said[0].Title || now.Body != drawn.said[0].Body {
		app.undrawn[name] = "It was changed while the sketch was made. Ask for it again."
		return
	}
	app.setSketch(about.answer, drawn.keys[0], sketch)
}

// setSketch gives a way on a sketch, or takes it away with nil. The one before can be
// had back.
func (app *app) setSketch(answer *question.Answer, key string, sketch *part.Sketch) {
	about, ok := app.topic(key)
	if !ok || about.section == nil {
		return
	}
	was := about.section.Sketch
	put := func(sketch *part.Sketch) func() {
		return func() {
			if about, ok := app.topic(key); ok && about.section != nil {
				about.section.Sketch = sketch
			}
			app.refresh()
		}
	}
	if was != nil {
		app.steps.Add(history.Step{Name: "The sketch", Undo: put(was), Redo: put(sketch)})
	}
	put(sketch)()
}

// sketchedItems are what can be done with the sketch on a way on.
func (app *app) sketchedItems(answer *question.Answer, path []int) []menu.Item {
	key := sectionTopic(answer.ID, path)
	items := []menu.Item{{Name: "Take it away", Run: func() { app.setSketch(answer, key, nil) }}}
	if app.demo || app.draws[sketchOf(key)] != nil {
		return items
	}
	return append([]menu.Item{{Name: "Say what should be different…", Run: func() { app.askWish(func(wish string) { app.sketch(key, wish) }) }}}, items...)
}

// sketches are those of an idea, by what they are called where one ticks them.
type sketches struct {
	names []string
	named map[string]*part.Sketch
}

// sketchesOf are those on the path on show: of the ways on that aren't ruled out, and of
// the whole.
func sketchesOf(answer *question.Answer) sketches {
	made := sketches{named: map[string]*part.Sketch{}}
	add := func(of string, sketch *part.Sketch) {
		if sketch == nil {
			return
		}
		name := brief("A sketch: "+of, 90)
		for made.named[name] != nil {
			name += "."
		}
		made.names, made.named[name] = append(made.names, name), sketch
	}
	so := answer.SoFar()
	for _, each := range slices.Concat(so.Agreed, so.Maybe, so.Open, so.Passed) {
		add(each.Section.Title, each.Section.Sketch)
	}
	for _, each := range answer.ViewsOn(answer.At) {
		add(answer.PathName(each.Path)+", "+each.When.Format("15:04"), each.Sketch)
	}
	return made
}
