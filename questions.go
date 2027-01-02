package main

import (
	"bytes"
	"fmt"
	stdimage "image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/files"
	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/sample"
)

// answersWidth is the list of answers' width before it is dragged and
// scaled.
const answersWidth = 250

// What is asked is shown this far; a click shows the rest, as of a long
// error pasted.
const (
	askedLines   = 8
	askedLetters = 700
)

// loadQuestions reads the user's questions. One that can't be read is left
// as it is on disk, to be put right by hand.
func (app *app) loadQuestions(path string) {
	app.questions = &question.List{Templates: question.Defaults()}
	if path == "" || app.demo {
		return
	}
	list, err := question.Load(path)
	app.questions = list
	if err != nil {
		app.window.Notices.SetProblem(sentence(err.Error()) + ". Using the questions the app comes with; changes to them are not saved.")
		return
	}
	app.questionsPath = path
	app.questionsSaved, _ = list.Encode()
}

// saveQuestions writes the questions if they changed.
func (app *app) saveQuestions() error {
	app.editing.collect()
	if app.questionsPath == "" {
		return nil
	}
	data, err := app.questions.Encode()
	if err != nil || bytes.Equal(data, app.questionsSaved) {
		return err
	}
	if err := question.Write(app.questionsPath, data); err != nil {
		return err
	}
	app.questionsSaved = data
	return nil
}

// questionItems are the questions that stand alone, for a menu.
func (app *app) questionItems() []menu.Item {
	var items []menu.Item
	items = append(items, menu.Item{Name: exploring.Title + "…", Run: func() { app.askQuestion(exploring) }}, menu.Separator)
	starred := app.questions.Starred()
	for _, template := range app.questions.Alone() {
		key := ""
		if place := slices.Index(starred, template); place >= 0 && place < 9 {
			key = fmt.Sprintf("Alt+%d", place+1)
		}
		items = append(items, menu.Action(pixframe.Action{Name: template.Name() + "…", Key: key, Run: func() { app.askQuestion(template) }}))
	}
	if len(items) > 0 {
		items = append(items, menu.Separator)
	}
	items = append(items, menu.Item{Name: "Edit the questions…", Run: func() { app.show(onTemplates) }})
	return items
}

// readsText says what the agent can read.
func (app *app) readsText() string {
	if app.project.Folder == "" {
		return "Not connected to any code: the agent goes only by what you write."
	}
	return "Connected to " + shortPath(app.project.Folder) + ": the agent reads it, and changes nothing, to ask and answer. What it reads is sent to its provider. Common secret files, as .env, are left out."
}

// shortPath is a path with the home folder as ~.
func shortPath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if inside, err := filepath.Rel(home, path); err == nil && inside != ".." && !strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
		return filepath.Join("~", inside)
	}
	return path
}

// chooseFolder asks where the application's files are.
func (app *app) chooseFolder() {
	app.leaveEditors()
	app.picker.Open(files.Request{Kind: files.PickFolder, Title: "The application's folder: the agent may read all in it", Folder: app.project.Folder}, app.moveTo)
}

// newFolder makes the folder a new application will be built in: where it
// goes, then its name.
func (app *app) newFolder() {
	app.leaveEditors()
	app.picker.Open(files.Request{Kind: files.PickFolder, Title: "Where should the new application's folder be?"}, func(parent string) {
		app.forms.Open(form.Form{
			Title: "A folder in " + shortPath(parent), Submit: "Make it",
			Fields: []form.Field{{Name: "name", Label: "Name", Required: true, Check: folderProblem}},
		}, func(values form.Values) {
			path := filepath.Join(parent, values["name"])
			if err := os.Mkdir(path, 0o755); err != nil {
				app.window.Notices.Notify(sentence(err.Error()))
				return
			}
			app.moveTo(path)
		})
	})
}

// folderProblem says why a name can't be a folder's, or "".
func folderProblem(name string) string {
	if name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return "a name, not a path"
	}
	return ""
}

// What a project's folder can be changed for.
const (
	otherApp = "Another app: begin a new project for it"
	movedApp = "The same app, in a new place"
)

// moveTo connects the project to a folder. When it is about the application
// in another one, the user says whether this is a new project: all that was
// asked and settled belongs to the project, not to the folder.
func (app *app) moveTo(path string) {
	before := app.project.Folder
	if before == "" || before == path || holdsHome(path) || !app.hasContent() {
		app.useFolder(path)
		return
	}
	app.forms.Open(form.Form{
		Title: "Is " + filepath.Base(path) + " another app?", Submit: "Go on",
		Fields: []form.Field{{
			Name: "what", Label: "It is", Kind: form.Choice, Choices: []string{otherApp, movedApp}, Value: otherApp, Required: true,
			Description: cut(app.project.Name(), 40) + " keeps its description, spec, answers and builds, whichever you choose. In a new project you begin without them.",
		}},
	}, func(values form.Values) {
		if values["what"] == otherApp && !app.newProject() {
			return
		}
		app.useFolder(path)
	})
}

// hasContent says there is something in the project besides its folder.
func (app *app) hasContent() bool {
	return len(app.board.Parts)+len(app.project.Answers)+len(app.project.Builds)+len(app.project.Rails.Rails) > 0 || strings.TrimSpace(app.describe.editor.GetText()) != ""
}

// useFolder lets the agent read a folder; "" lets it read none.
func (app *app) useFolder(path string) {
	if path != "" && holdsHome(path) {
		app.window.Notices.Notify("Choose the application's own folder: that one holds all your files")
		return
	}
	app.project.Folder = path
	if app.box.isOpen() {
		app.box.connected()
	}
	app.describe.rebuild()
	if app.page == onCode {
		app.browser.enter()
	}
	app.refresh()
}

// folderButtons connect the project to code, or let it go.
func (app *app) folderButtons() []widget.PreferredSizeLocateableWidget {
	if app.project.Folder == "" {
		return []widget.PreferredSizeLocateableWidget{
			app.kit.FlatButton("Connect to its code…", "An application there is already: choose its folder", app.chooseFolder),
			app.kit.FlatButton("New app: make its folder…", "Where it will be built", app.newFolder),
		}
	}
	return []widget.PreferredSizeLocateableWidget{
		app.kit.FlatButton("Change the folder…", "", app.chooseFolder),
		app.kit.FlatButton("Disconnect", "The agent goes only by what you write", func() { app.useFolder("") }),
	}
}

// holdsHome says a folder is the user's home, or above it.
func holdsHome(path string) bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	inside, err := filepath.Rel(path, home)
	return err == nil && inside != ".." && !strings.HasPrefix(inside, ".."+string(filepath.Separator))
}

// askQuestion opens a template's box, and asks what is written in it.
func (app *app) askQuestion(template *question.Template) {
	if app.page == onHome {
		app.home.pick(template) // there is a box there already
		return
	}
	text := template.Input
	if text == "" {
		text = "What is it about?"
	}
	app.openQuestion(template, nil, boxed{title: template.Name(), text: text})
}

// ask shows a new answer, and asks for it.
func (app *app) ask(asked *question.Answer) {
	app.project.Answers = append(app.project.Answers, asked)
	if !asked.Idea {
		app.asked.pick(asked.ID)
	}
	app.openSession(asked.ID)
	app.askOrKeep(asked)
}

// askCode asks a template, or with none the user's own question, about
// code.
func (app *app) askCode(template *question.Template, place question.Place) {
	own := template == nil
	if own {
		template = &question.Template{Title: "About the code", Input: "What do you want to know about it?", FollowUps: []string{"Explain it more simply"}}
	}
	text := template.Input
	if text == "" {
		text = askAtOnce
	}
	app.openQuestion(template, &place, boxed{title: template.Name() + ": " + place.String(), text: text, optional: !own})
}

// askAtOnce is what a box says when nothing need be written in it.
const askAtOnce = "Enter asks at once. Write here if there is something it should look at."

// openQuestion opens the box of a question that gets an answer of its own.
func (app *app) openQuestion(template *question.Template, place *question.Place, asks boxed) {
	make := func(input string, choice material.Choice) *question.Answer {
		asked, _ := app.newAnswer(template, place, input, asks.optional)
		asked.Goes, asked.Kit = choice, asks.kit
		return asked
	}
	_, asks.along = app.newAnswer(template, place, "", asks.optional)
	asks.along.request = func(text string, choice material.Choice) agent.Request {
		return app.questionRequest(make(text, choice))
	}
	app.box.open(asks, func(input string, choice material.Choice) { app.ask(make(input, choice)) })
}

// newAnswer is something asked, from a template or for nil in the user's own
// words, and what can go along with it.
func (app *app) newAnswer(template *question.Template, place *question.Place, input string, optional bool) (*question.Answer, along) {
	goes := along{tells: true}
	if template == nil {
		asked := question.Ask(app.project.Answers, &question.Template{Title: brief(input, 48)}, input, app.now())
		asked.Free = true
		return asked, goes
	}
	if template == exploring {
		asked := question.Ask(app.project.Answers, &question.Template{Title: brief(input, 48)}, input, app.now())
		asked.Idea = true
		return asked, goes
	}
	if input == "" && optional {
		input = template.Name()
	}
	asked := question.Ask(app.project.Answers, template, input, app.now())
	if place == nil {
		return asked, goes
	}
	asked.About, asked.Makes = place, template.Makes
	goes.always, goes.about = []string{place.String()}, place.File+" "+place.Name+"\n"+codebase.Comments(place.Text)
	goes.place, goes.folderStays = place, place.Text == ""
	if template.Makes != question.Answers {
		// What there is already must be known, so it isn't proposed again.
		goes.tells = false
		goes.always = append(goes.always, "The description", counted(len(app.board.Parts), "part")+" of the spec")
	}
	return asked, goes
}

// questionRequest is the request for the last turn of an answer.
func (app *app) questionRequest(answer *question.Answer) agent.Request {
	goes := answer.Goes
	if answer.MakesParts() {
		told := app.told()
		if goes.NoFolder {
			told.Folder = ""
		}
		return prompt.FromCode(told, answer)
	}
	if answer.Responds() {
		return app.responseRequest(answer)
	}
	description, spec, folder := app.describe.editor.GetText(), app.board.Spec(app.project.SpecTitle()), app.project.Folder
	if goes.NoDescription {
		description = ""
	}
	if goes.NoSpec || !app.specBegun() {
		spec = ""
	}
	if goes.NoFolder {
		folder = ""
	}
	if answer.Paper != nil {
		return prompt.Paper(answer, description, spec, folder)
	}
	if answer.Idea {
		return prompt.Explore(answer, app.kitOf(answer), description, spec, folder)
	}
	return prompt.Question(answer, description, spec, folder)
}

// followWith opens a box to ask more about an answer.
func (app *app) followWith(answer *question.Answer) {
	app.box.open(boxed{title: "More about: " + answer.Title, text: "What do you want to know?", along: along{
		always: []string{"All that was asked and answered here"}, tells: true, before: &answer.Goes, not: answer,
		request: func(text string, choice material.Choice) agent.Request {
			next := *answer
			next.Goes, next.Turns = choice, append(slices.Clone(answer.Turns), question.Turn{Asked: text, When: app.now()})
			return app.questionRequest(&next)
		},
	}}, func(text string, choice material.Choice) {
		answer.Goes = choice
		app.followUp(answer, text)
	})
}

// followUp asks more about an answer.
func (app *app) followUp(answer *question.Answer, asked string) {
	if app.answering[answer.ID] != nil || answer.Waiting() {
		return
	}
	app.sayNext(answer, question.Turn{Asked: strings.TrimSpace(asked)})
}

// sayNext asks a turn, on the path of an idea that is on show.
func (app *app) sayNext(answer *question.Answer, turn question.Turn) {
	turn.When, turn.Path = app.now(), answer.At
	answer.Turns = append(answer.Turns, turn)
	app.askOrKeep(answer)
}

// askOrKeep asks, or while the agent has too much to do keeps what was
// written, to be asked again.
func (app *app) askOrKeep(answer *question.Answer) {
	if app.busy() {
		app.unanswered[answer.ID] = "The agent had too much to do."
		app.asked.toEnd()
		app.refresh()
		return
	}
	app.runQuestion(answer)
}

// runQuestion asks the agent the last turn of an answer.
func (app *app) runQuestion(answer *question.Answer) {
	delete(app.unanswered, answer.ID)
	answer.Discarded = false // it is gone on with
	app.asked.toEnd()
	if app.demo && answer.Idea {
		app.takeWays(answer, sample.Ways(len(answer.Turns), answer.Last().Mode))
		app.refresh()
		return
	}
	if app.demo && answer.Paper != nil {
		answer.Last().Sections, answer.Last().FollowUps = sample.Paper()
		app.refresh()
		return
	}
	if app.demo && answer.Free {
		app.demoResponse(answer)
		app.refresh()
		return
	}
	if app.demo {
		answer.Last().Sections, answer.Last().FollowUps = sample.Sections(answer.Title, answer.Last().Asked)
		app.refresh()
		return
	}
	request := app.questionRequest(answer)
	started, err := app.start(request, answer.Goes.Materials)
	if err != nil {
		app.unanswered[answer.ID] = sentence(err.Error())
	} else {
		started.id = answer.ID
		turn := len(answer.Turns) - 1
		answer.Turns[turn].Did = nil // asked again, it begins anew
		started.keep = func(look agent.Look) {
			made := lookIn(request.Folder, look)
			answer.Looked = answer.Looked.Add(made)
			if turn < len(answer.Turns) && len(answer.Turns[turn].Did) < deedsShown {
				answer.Turns[turn].Did = append(answer.Turns[turn].Did, made)
			}
		}
		app.answering[answer.ID] = started
	}
	app.refresh()
}

// answerProgress says how a question goes.
func (app *app) answerProgress(run *asking) string {
	doing := "Thinking"
	switch {
	case run.partial.Len() > 0:
		doing = "Writing the answer"
	case run.activity != "":
		doing = run.activity
	}
	return fmt.Sprintf("%s… %d s", doing, app.seconds(run))
}

// finishAnswer takes the end of a question.
func (app *app) finishAnswer(run *asking, last agent.Event) {
	delete(app.answering, run.id)
	answer := app.answer(run.id)
	if answer == nil {
		return
	}
	sections, next, err := []question.Section(nil), []string(nil), last.Err
	switch {
	case err != nil:
	case answer.Idea:
		err = app.explored(answer, last)
	case answer.MakesParts():
		sections, err = app.takeMade(answer, last)
	case answer.Responds():
		err = app.respond(answer, last)
	default:
		sections, next, err = prompt.ReadQuestion(last)
	}
	if err != nil {
		app.unanswered[run.id] = app.explain(err)
	} else {
		answer.Changed = app.now()
		if sections != nil {
			answer.Last().Sections, answer.Last().FollowUps = sections, next
		}
		if app.page != onQuestions && (app.page != onSession || app.session.current != answer.ID) && !answer.MakesParts() {
			app.unseen[answer.ID] = true
			says := "Answered: "
			if answer.Idea {
				says = "Claude replied on the idea: "
			}
			app.window.Notices.Notify(says + answer.Title)
		}
	}
	app.refresh()
}

// takeMade puts what came of code on the board, open, to settle as any
// other part. The answer says the same, each section with its part.
func (app *app) takeMade(answer *question.Answer, last agent.Event) ([]question.Section, error) {
	made, words, err := prompt.ReadFromCode(last)
	if err != nil {
		return nil, err
	}
	if len(made) == 0 {
		return []question.Section{{Title: "Nothing to add to the spec", Body: words}}, nil
	}
	var sections []question.Section
	err = app.change(answer.Title, func() error {
		for index := range made {
			made[index].Source = answer.Title
		}
		before := len(app.board.Parts)
		app.board.Add(made...)
		for index, each := range made {
			body := each.Body
			if each.Why != "" {
				body = strings.TrimSpace(body + "\n\n**Why:** " + each.Why)
			}
			sections = append(sections, question.Section{Title: each.Title, Body: body, Figure: each.Figure, Code: each.Code, Part: app.board.Parts[before+index].ID})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	app.window.Notices.Notify(counted(len(made), "part") + " to settle in the spec, from " + answer.Title)
	return sections, nil
}

// stopAnswer stops a question; it stays, to be asked again.
func (app *app) stopAnswer(id string) {
	if run := app.answering[id]; run != nil {
		run.cancel()
		delete(app.answering, id)
		app.unanswered[id] = "You stopped it."
		app.refresh()
	}
}

// answer is the project's answer with an ID; nil for none.
func (app *app) answer(id string) *question.Answer {
	for _, each := range app.project.Answers {
		if each.ID == id {
			return each
		}
	}
	return nil
}

// removeAnswer takes an answer away once the user is sure.
func (app *app) removeAnswer(answer *question.Answer) {
	for _, job := range answer.Jobs {
		if made := app.build(job); made != nil && !kept(made) {
			app.window.Notices.Notify("There is work here that isn't kept: keep it, or throw it away first")
			return
		}
	}
	app.window.Ask(widgets.Question{
		Title: "Remove this answer?", Text: "All that was asked and answered under it goes. Parts sent to the spec stay.",
		Yes: "Remove", No: "Keep", Risky: true,
	}, func() {
		if run := app.answering[answer.ID]; run != nil {
			run.cancel()
			delete(app.answering, answer.ID)
		}
		delete(app.unanswered, answer.ID)
		for key, run := range app.talks {
			if strings.HasPrefix(key, "section:"+answer.ID+"/") {
				run.cancel()
				delete(app.talks, key)
			}
		}
		app.talk.forget("section:" + answer.ID + "/")
		app.project.Answers = slices.DeleteFunc(app.project.Answers, func(each *question.Answer) bool { return each == answer })
		app.asked.picked = ""
		if app.page == onSession {
			app.show(onHome)
			return
		}
		app.refresh()
	})
}

// toSpec makes a part of a section, open, to settle as any other.
func (app *app) toSpec(section *question.Section, kind part.Kind) {
	if !app.settling() {
		app.window.Notices.Notify("A round is on its way: wait for it, or cancel it")
		return
	}
	err := app.change("Send to the spec", func() error {
		app.board.Add(part.Part{Kind: kind, Title: section.Title, Body: section.Body, Code: section.Code, Source: "An answer to a question of yours"})
		section.Part = app.board.Parts[len(app.board.Parts)-1].ID
		return nil
	})
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	app.window.Notices.Notify("Sent to the spec as a " + lower(kind) + ", for you to settle there")
	app.refresh()
}

// takeAway removes a conclusion under a section. Others then move up, so
// none under the answer can be talked about meanwhile.
func (app *app) takeAway(answer *question.Answer, path []int) {
	about := "section:" + answer.ID + "/"
	for key := range app.talks {
		if strings.HasPrefix(key, about) {
			app.window.Notices.Notify("The agent is replying about this answer: wait for it")
			return
		}
	}
	over, place := answer.Section(path[:len(path)-1]...), path[len(path)-1]
	if over == nil || place >= len(over.Under) {
		return
	}
	over.Under = slices.Delete(over.Under, place, place+1)
	app.talk.forget(about)
	app.refresh()
}

// questionsPage is the answers to quick questions: a list of them, and the
// one picked in sections.
type questionsPage struct {
	app       *app
	container *widget.Container
	list      *widget.Container
	header    *widget.Container
	cards     *widget.Container
	scroll    *widgets.Scroll
	footer    *widget.Container
	// picked is the answer on show; "" for the last.
	picked string
	// unfolded are the long questions shown whole, by answer and turn.
	unfolded map[string]bool
	progress *widget.Text
	// last is the last thing asked, and scrollWait counts down to showing
	// it from the top.
	last       *widget.Container
	scrollWait int

	names  slot
	bar    slot
	inside slot
	depths map[int]*slot
}

func newQuestionsPage(app *app) *questionsPage {
	page := &questionsPage{app: app, unfolded: map[string]bool{}, depths: map[int]*slot{}}
	kit := app.kit
	page.list = app.column(8, kit.Insets(20, 8, 12, 20))
	factor := kit.Factor()
	left := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
	)))
	left.AddChild(kit.Scroll(page.list))
	side := widgets.NewSideWidth(left, int(answersWidth*factor), int(8*factor), factor, kit.Theme)
	widgets.Keep(kit, side, func(target *widgets.SideWidth, scale float64) { target.Rescale(scale) })

	page.header = app.column(8, kit.Insets(12, 20, 12, 8))
	page.cards = app.column(12, kit.Insets(12, 12, 4, 20))
	page.scroll = kit.Scroll(page.cards)
	app.selects(page.cards, page.scroll)
	page.footer = app.column(8, kit.Insets(12, 20, 8, 12))
	right := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
	)))
	right.AddChild(page.header, page.scroll, page.footer)
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(kit.GridLayout(8, 0,
		widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{true}),
	)))
	page.container.AddChild(side, right)
	return page
}

// reset forgets what was picked, as for another project.
func (page *questionsPage) reset() {
	page.picked = ""
	clear(page.unfolded)
}

func (page *questionsPage) pick(id string) {
	page.picked = id
	page.toEnd()
}

// toEnd shows the last thing asked once the cards are in place.
func (page *questionsPage) toEnd() { page.scrollWait = scrollTicks }

// shown is the answer on show; nil when there are none.
func (page *questionsPage) shown() *question.Answer {
	if found := page.app.answer(page.picked); found != nil {
		return found
	}
	for _, each := range slices.Backward(page.app.project.Answers) {
		if !each.Idea {
			return each // an idea is on its own screen
		}
	}
	return nil
}

func (page *questionsPage) poll() {
	if page.scrollWait == 0 || page.app.page != onQuestions {
		return
	}
	if page.scrollWait--; page.scrollWait == 0 && page.last != nil {
		page.scroll.ScrollBy(page.last.GetWidget().Rect.Min.Y - page.scroll.GetWidget().Rect.Min.Y)
	}
}

// showProgress changes the text on a run in place, as specifyPage's does.
func (page *questionsPage) showProgress(id string, text string) {
	if shown := page.shown(); shown != nil && shown.ID == id && page.progress != nil && page.progress.Label != text {
		page.progress.Label = text
		page.app.relayout()
	}
}

// rebuild shows the answers as they are, the scroll kept.
func (page *questionsPage) rebuild() {
	app, theme := page.app, page.app.palette
	offset := page.scroll.Offset()
	for _, each := range []*widget.Container{page.list, page.header, page.cards, page.footer} {
		each.RemoveChildren()
	}
	page.progress, page.last = nil, nil
	page.list.AddChild(app.wrapped(app.kit, "Your answers", theme.Dim, &page.names))
	answer := page.shown()
	page.makeHeader(answer)
	if answer == nil {
		page.cards.AddChild(app.wrapped(app.kit, "Nothing asked yet. Pick a question at the top: the answer shows here in sections, apart from the spec, with what is natural to ask next.", theme.Dim, &page.bar))
		return
	}
	for _, each := range slices.Backward(app.project.Answers) {
		if each.Idea || each.Discarded && each != answer {
			continue
		}
		page.list.AddChild(page.makeName(each, each == answer))
	}
	for index := range answer.Turns {
		page.addTurn(answer, index)
	}
	page.scroll.ScrollBy(offset - page.scroll.Offset())
	page.makeFooter(answer)
}

// makeName is an answer in the list: a click shows it.
func (page *questionsPage) makeName(answer *question.Answer, lit bool) *widget.Container {
	app, theme := page.app, page.app.palette
	box := app.column(4, app.kit.Insets(12, 8, 8, 8))
	edge := color.Color(theme.Raised)
	if lit {
		edge = theme.Accent
	}
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Raised, edge, int(pieceRadius*scale), int(4*scale))
	})
	line, _, _ := strings.Cut(answer.Turns[0].Asked, "\n")
	state := answer.Asked.Local().Format("2 Jan 15:04")
	switch {
	case app.answering[answer.ID] != nil:
		state = "Working…"
	case answer.Waiting():
		state = "No reply"
	}
	if answer.About != nil {
		line = answer.About.String()
	}
	box.AddChild(
		app.wrapped(app.strong, answer.Title, theme.Strong, &page.names),
		app.wrapped(app.kit, cut(line, 60), theme.Text, &page.names),
		app.wrapped(app.kit, state, theme.Dim, &page.names),
	)
	box.GetWidget().MouseButtonClickedEvent.AddHandler(func(any) {
		page.pick(answer.ID)
		app.refresh()
	})
	return box
}

// cut is a text of at most so many letters.
func cut(value string, letters int) string {
	if runes := []rune(value); len(runes) > letters {
		return strings.TrimSpace(string(runes[:letters-1])) + "…"
	}
	return value
}

func (page *questionsPage) makeHeader(answer *question.Answer) {
	app, theme := page.app, page.app.palette
	title := "Quick questions"
	if answer != nil {
		title = answer.Title
	}
	page.header.AddChild(app.wrapped(app.large, title, theme.Strong, &page.bar))
	if app.demo {
		return
	}
	if answer != nil {
		page.header.AddChild(app.wrapped(app.kit, app.wentAlong(answer), theme.Dim, &page.bar))
	}
	page.header.AddChild(app.wrapped(app.kit, app.readsText(), theme.Dim, &page.bar))
	buttons := app.folderButtons()
	if answer != nil && answer.About != nil {
		buttons = append([]widget.PreferredSizeLocateableWidget{
			app.button(cut(answer.About.String(), 70), "Shows this code", theme.Button, theme.Text, func() { app.browser.open(*answer.About) }),
		}, buttons...)
	}
	if answer != nil {
		buttons = append(buttons, app.kit.FlatButton("Remove this answer…", "", func() { app.removeAnswer(answer) }))
	}
	page.header.AddChild(app.flow(&page.bar, buttons...))
}

// addTurn shows something asked and its sections, a card each.
func (page *questionsPage) addTurn(answer *question.Answer, index int) {
	app, theme := page.app, page.app.palette
	turn := &answer.Turns[index]
	asked := app.column(8, app.kit.Insets(12, 12, 8, 8))
	app.kit.Background(asked, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(mix(theme.Accent, theme.Background, 0.14), nil, int(cardRadius*scale), 0)
	})
	key := fmt.Sprintf("%s/%d", answer.ID, index)
	text := turn.Asked
	if !page.unfolded[key] {
		text = shorten(text)
	}
	asked.AddChild(app.readable(app.kit, "You: "+text, theme.Text, &page.inside))
	app.copies(asked, func() string { return turn.Asked })
	if text != turn.Asked {
		asked.AddChild(app.flow(&page.inside, app.kit.FlatButton("► Show all of it", "", func() {
			page.unfolded[key] = true
			app.refresh()
		})))
	}
	page.cards.AddChild(asked)
	page.last = asked
	for place := range turn.Sections {
		page.cards.AddChild(page.makeSection(answer, []int{index, place}))
	}
	became := turn.Work || turn.Led != "" || answer.Held != nil && index == len(answer.Turns)-1
	if became {
		page.cards.AddChild(app.flow(&page.bar, app.button("It became something to do", "Shows where it stands", theme.Button, theme.Text, func() { app.openSession(answer.ID) })))
	}
	if len(turn.Sections) > 0 || became {
		return
	}

	box := app.column(8, app.kit.InsetsSimple(12))
	page.cards.AddChild(box)
	edge := theme.Accent
	if run := app.answering[answer.ID]; run != nil {
		holder := app.wrapped(app.kit, app.answerProgress(run), theme.Text, &page.inside)
		page.progress, _ = holder.Children()[0].(*widget.Text)
		box.AddChild(holder, app.flow(&page.inside, app.button("Stop", "", theme.Button, theme.Text, func() { app.stopAnswer(answer.ID) })))
	} else {
		edge = theme.Risk
		reason := app.unanswered[answer.ID]
		if reason == "" {
			reason = "It was not answered."
		}
		buttons := []widget.PreferredSizeLocateableWidget{app.button("Ask it again", "", theme.Accent, theme.OnKind, func() {
			if !app.busy() {
				app.runQuestion(answer)
			}
		})}
		if index > 0 {
			buttons = append(buttons, app.button("Never mind", "Takes the question back", theme.Button, theme.Text, func() {
				answer.Turns = answer.Turns[:len(answer.Turns)-1]
				delete(app.unanswered, answer.ID)
				app.refresh()
			}))
		}
		box.AddChild(app.wrapped(app.kit, "No reply: "+reason, theme.Text, &page.inside), app.flow(&page.inside, buttons...))
	}
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Raised, edge, int(cardRadius*scale), int(5*scale))
	})
}

// shorten is a question as far as it is shown at first.
func shorten(text string) string {
	short := text
	if lines := strings.Split(text, "\n"); len(lines) > askedLines+2 {
		short = strings.Join(lines[:askedLines], "\n")
	}
	if short = cut(short, askedLetters); short != text && !strings.HasSuffix(short, "…") {
		short += "…"
	}
	return short
}

// depth is the width inside a section so far under another.
func (page *questionsPage) depth(steps int) *slot {
	if page.depths[steps] == nil {
		page.depths[steps] = &slot{}
	}
	return page.depths[steps]
}

// makeSection is a section's card, coloured by its place.
func (page *questionsPage) makeSection(answer *question.Answer, path []int) *widget.Container {
	app, theme := page.app, page.app.palette
	section, place := answer.Section(path...), path[len(path)-1]
	inside := page.depth(len(path))
	colour := theme.kind(part.Kinds[place%len(part.Kinds)])
	box := app.column(8, app.kit.Insets(20, 12, 12, 12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Raised, colour, int(cardRadius*scale), int(5*scale))
	})
	var below []*widget.Container
	app.talksOnDouble(box, sectionTopic(answer.ID, path), func() []*widget.Container { return below })
	onRightPress(box, func(point stdimage.Point) {
		for _, each := range below {
			if point.In(each.GetWidget().Rect) {
				return // the press is for the one under this
			}
		}
		app.popup.Open(page.sectionItems(section, sectionTopic(answer.ID, path)), point, app.root.GetWidget().Rect, false)
	})
	if section.Title != "" {
		box.AddChild(app.wrapped(app.kit, section.Title, colour, inside))
	}
	box.AddChild(app.markdown(section.Body, inside)...)
	app.addFigure(box, section.Figure, nil, inside)
	app.addCode(box, "", section.Title, section.Code, inside)
	key := sectionTopic(answer.ID, path)
	app.addWaiting(box, key, inside)
	buttons := []widget.PreferredSizeLocateableWidget{app.kit.FlatButton(app.talkLabel(key, section.Thread), "A conversation about this section alone", func() { app.talk.open(key) })}
	if app.board.Find(section.Part) != nil {
		buttons = append(buttons, app.kit.FlatButton("✓ In the spec", "Shows the part made of it", func() {
			app.goToPart(section.Part)
		}))
	} else {
		var send *widget.Button
		send = app.kit.FlatButton("To the spec ▼", "Makes a part of this, for you to settle", func() {
			rect := send.GetWidget().Rect
			app.popup.Open(page.specItems(section), stdimage.Pt(rect.Min.X, rect.Max.Y), app.root.GetWidget().Rect, false)
		})
		buttons = append(buttons, send)
	}
	buttons = append(buttons, app.kit.FlatButton("Copy", "", func() {
		app.kit.Copy(strings.TrimSpace(section.Title+"\n\n"+section.Body), &app.window.Notices)
	}))
	if count := len(section.Earlier); count > 0 {
		box.AddChild(app.wrapped(app.kit, "Before: "+section.Earlier[count-1].Title, theme.Dim, inside))
		buttons = append(buttons, app.kit.FlatButton("Put it back", "Says what it said before", func() {
			section.PutBack()
			app.refresh()
		}))
	}
	if len(path) > 2 {
		buttons = append(buttons, app.kit.FlatButton("Take it away", "Removes this conclusion, and the talk about it", func() { app.takeAway(answer, path) }))
	}
	box.AddChild(app.flow(inside, buttons...))
	for under := range section.Under {
		made := page.makeSection(answer, append(slices.Clone(path), under))
		below = append(below, made)
		box.AddChild(made)
	}
	return box
}

// specItems are the kinds of part a section can become.
func (page *questionsPage) specItems(section *question.Section) []menu.Item {
	var items []menu.Item
	for _, kind := range part.Kinds {
		items = append(items, menu.Item{Name: "As a " + lower(kind), Run: func() { page.app.toSpec(section, kind) }})
	}
	return items
}

// sectionItems are a section's menu, as a card's is.
func (page *questionsPage) sectionItems(section *question.Section, key string) []menu.Item {
	app := page.app
	items := append(app.starters(key, part.Note), menu.Separator)
	if app.board.Find(section.Part) == nil && section.Way == nil {
		items = append(items, menu.Item{Name: "To the spec", Items: page.specItems(section)})
	}
	return append(append(app.copyItems(section.Title+"\n\n"+section.Body), menu.Separator), items...)
}

// makeFooter is what is natural to ask next, once there is an answer.
func (page *questionsPage) makeFooter(answer *question.Answer) {
	app, theme := page.app, page.app.palette
	if answer.Waiting() {
		return
	}
	var next []widget.PreferredSizeLocateableWidget
	for index, each := range answer.Next() {
		tint := mix(theme.kind(part.Kinds[index%len(part.Kinds)]), theme.Background, 0.18)
		next = append(next, app.button(each, "", tint, theme.Text, func() { app.followUp(answer, each) }))
	}
	next = append(next, app.button("Ask something else…", "", theme.Accent, theme.OnKind, func() { app.followWith(answer) }))
	next = append(next, app.nextButtons(app.partsOf(answer))...)
	page.footer.AddChild(app.flow(&page.bar, next...))
}
