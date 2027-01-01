package main

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
)

// drawing is something said being put as a chart, or shown in the code,
// because the user asked.
type drawing struct {
	run *asking
	// keys are the topics it is about, and said what they said then.
	keys []string
	said []prompt.Drawable
	// code says it is to be shown in the code, and sketch as a screen.
	code, sketch bool
	// view is an idea seen another way, when it is that, and idea the idea.
	view *question.View
	idea string
	// label says how it goes, where it was last shown.
	label *widget.Text
	// images says it is the project's images that are looked for, as code is.
	images bool
}

// answerDrawn is what the drawing of a whole answer is called.
func answerDrawn(answer *question.Answer, turn int) string {
	return fmt.Sprintf("answer:%s/%d", answer.ID, turn)
}

// drawable is a topic as it is to be drawn; false for one that isn't.
func (topic topic) drawable() (prompt.Drawable, bool) {
	if topic.said != nil {
		return prompt.Drawable{Title: topic.said.Asked, Body: topic.said.Reply}, true
	}
	if topic.section != nil {
		made := prompt.Drawable{Title: topic.section.Title, Body: topic.section.Body}
		if way := topic.section.Way; way != nil {
			made.Choices = way.Choices // its chart is seen beside them
		}
		return made, true
	}
	shown := topic.part
	if shown == nil || shown.Proposal != nil || !shown.Stands() || !slices.Contains([]part.Kind{part.Question, part.Decision, part.Risk, part.Note}, shown.Kind) {
		return prompt.Drawable{}, false
	}
	return prompt.Drawable{Title: shown.Title, Body: shown.Body, Why: shown.Why, Choices: part.Options(shown.Kind, shown.Version())}, true
}

// canDraw says something can be asked to be shown as a chart.
func (app *app) canDraw(key string) bool {
	about, ok := app.topic(key)
	if !ok || app.demo || app.draws[key] != nil {
		return false
	}
	_, ok = about.drawable()
	return ok
}

// draw asks for what is said to be shown as a chart. name is what it goes by:
// the topic's own key, or an answer's for all of its sections.
func (app *app) draw(name string, keys ...string) {
	if app.draws[name] != nil || app.busy() {
		return
	}
	made, folder := &drawing{}, app.project.Folder
	for _, key := range keys {
		if about, ok := app.topic(key); ok {
			if one, ok := about.drawable(); ok {
				made.keys, made.said = append(made.keys, key), append(made.said, one)
				if about.answer != nil {
					folder = app.folderFor(about.answer)
				}
			}
		}
	}
	if len(made.keys) == 0 {
		return
	}
	delete(app.undrawn, name)
	run, err := app.start(prompt.Draw(made.said, folder), nil)
	if err != nil {
		app.undrawn[name] = sentence(err.Error())
	} else {
		made.run = run
		app.draws[name] = made
	}
	app.refresh()
}

// pollDrawings takes what is drawn, and says how the rest goes.
func (app *app) pollDrawings() {
	for name, each := range app.draws {
		if last, ended := each.run.poll(); ended {
			delete(app.draws, name)
			app.finishDrawing(name, each, last)
			continue
		}
		if now := app.drawingProgress(each); each.label != nil && each.label.Label != now {
			each.label.Label = now
			app.relayout()
		}
	}
}

func (app *app) drawingProgress(shown *drawing) string {
	does := "making a chart of it"
	switch {
	case shown.view != nil:
		does = seenHow[shown.view.Kind]
	case shown.code:
		does = "looking for it in the code"
	case shown.sketch:
		does = seenHow[question.AsSketch]
	}
	return fmt.Sprintf("Claude is %s… %d s", does, app.seconds(shown.run))
}

func (app *app) finishDrawing(name string, drawn *drawing, last agent.Event) {
	switch {
	case drawn.view != nil:
		app.finishView(name, drawn, last)
		return
	case drawn.code:
		app.finishCode(name, drawn, last)
		return
	case drawn.sketch:
		app.finishSketch(name, drawn, last)
		return
	}
	figures, whyNot, err := map[int]*part.Figure(nil), "", last.Err
	if err == nil {
		figures, whyNot, err = prompt.ReadDrawn(last, drawn.said)
	}
	switch {
	case err != nil:
		app.undrawn[name] = app.explain(err)
	case len(figures) == 0:
		app.undrawn[name] = "Claude found no chart that would say more than the words. " + whyNot
	}
	for index, figure := range figures {
		about, ok := app.topic(drawn.keys[index])
		if !ok {
			continue
		}
		// What was changed meanwhile isn't what was drawn.
		now, ok := about.drawable()
		if !ok || now.Title != drawn.said[index].Title || now.Body != drawn.said[index].Body || !slices.Equal(now.Choices, drawn.said[index].Choices) {
			app.undrawn[name] = "It was changed while the chart was made. Ask for it again."
			continue
		}
		if about.said != nil {
			about.said.Figure = figure
			continue
		}
		if about.section != nil {
			about.section.Figure = figure
			continue
		}
		if err := app.change("Show it as a chart", func() error { return app.board.Draw(about.part.ID, figure) }); err != nil {
			app.undrawn[name] = sentence(err.Error())
		}
	}
	app.refresh()
}

// codeBlock is a block of plain code, and strokes what is drawn with characters in one.
var (
	codeBlock = regexp.MustCompile("(?ms)^```(?:text|txt|ascii|)[ \\t]*\n(.*?)^```[ \\t]*\n*")
	strokes   = regexp.MustCompile(`[─-╿▲►▼◄]|\+--|--+>|(?m)^[ \t|]*\|[ \t|]*$`)
)

// withoutDrawings leaves out what was drawn with characters, for where there
// is a chart of it, or to know that there should be.
func withoutDrawings(said string) string {
	return strings.TrimSpace(codeBlock.ReplaceAllStringFunc(said, func(block string) string {
		if len(strokes.FindAllString(block, 3)) < 3 {
			return block
		}
		return ""
	}))
}

func (app *app) stopDrawing(name string) {
	if shown := app.draws[name]; shown != nil {
		shown.run.cancel()
		delete(app.draws, name)
		app.refresh()
	}
}

// addDrawing says that a chart is being made, or why there is none.
func (app *app) addDrawing(onto *widget.Container, name string, room *slot) {
	if shown := app.draws[name]; shown != nil {
		holder := app.wrapped(app.kit, app.drawingProgress(shown), app.palette.Agent, room)
		shown.label, _ = holder.Children()[0].(*widget.Text)
		onto.AddChild(holder, app.flow(room, app.kit.FlatButton("Stop", "Nothing is changed", func() { app.stopDrawing(name) })))
	}
	if failure := app.undrawn[name]; failure != "" {
		onto.AddChild(app.wrapped(app.kit, strings.TrimSpace(failure), app.palette.Dim, room))
	}
}

// drawAnswer is the button that has an answer shown as a chart; nil when it is,
// or can't be.
func (page *sessionPage) drawAnswer(answer *question.Answer, turn int) widget.PreferredSizeLocateableWidget {
	app, name := page.app, answerDrawn(answer, turn)
	var keys []string
	for place := range answer.Turns[turn].Sections {
		if answer.Turns[turn].Sections[place].Figure != nil {
			return nil
		}
		keys = append(keys, sectionTopic(answer.ID, []int{turn, place}))
	}
	if app.demo || app.draws[name] != nil || len(keys) == 0 {
		return nil
	}
	return page.other("Show it as a chart", "Claude draws what is quicker to see than to read", func() { app.draw(name, keys...) })
}
