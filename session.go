package main

import (
	"fmt"
	stdimage "image"
	"image/color"
	"slices"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/keys"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/material"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
)

// followUpsShown is how many things to say next are offered.
const followUpsShown = 2

// sessionPage is something asked, and the one thing it has come to: an
// answer, a question for the user, what will be done, or what was.
type sessionPage struct {
	calm
	// current is the answer on show, and onWork says its work is shown
	// though the last thing said was answered in words.
	current string
	onWork  bool
	// spec says it shows the spec instead, and scope which part of it. later
	// are the cards the user put off.
	spec  bool
	scope string
	later map[string]bool
	// leftOut are documents of a session's own the user left out, to take
	// along again.
	leftOut map[string][]material.Material
	// historyOf is the session whose history shows from historyFrom on, and
	// begins is where it ends and what the session has come to begins; nil
	// for no history.
	historyOf   string
	historyFrom int
	begins      *widget.Container
	theirs      slot
	// drawnFor is the room it was last made for: a bubble is as wide as it
	// needs, so it is made again for another.
	drawnFor float64
	// cards are those in the conversation, by ID, and opened those pressed
	// open. sought is the one gone to
	// from the list: marked, and scrolled to soon.
	cards      map[string]*widget.Container
	opened     map[string]bool
	sought     string
	soughtSoon int
	unmarkSoon int
	// asksFirst is a card to ask about before the others that wait.
	asksFirst string
	// within is the width inside a card, and lines that of its line.
	within slot
	lines  slot
	titles slot
	// ways and waysBefore are the widths inside a way on, now and further up.
	ways       slot
	waysBefore slot
	// inFolder has the work done in the application's own folder.
	inFolder bool

	editor *editor.Editor
	// writing names what the editor is for, and drafts keep what was
	// written for others.
	writing  string
	drafts   map[string]string
	progress *widget.Text
	// told is what was last heard of the model a reply comes from.
	told agent.Running
	// shown is the last screen, to begin a new one from its top.
	shown string
	top   int
	// waited says that screen was of the agent at it.
	waited bool
	// pictured says a plan shows as a picture, looksBack that it does so though
	// its work is begun, and stop is the step looked at in it, "" for none.
	pictured  bool
	looksBack bool
	stop      string
	naming    *widget.Text
	// news is what is new on it, and plainAt when what was just settled is to
	// look as the rest again.
	news    news
	plainAt time.Time
	// finds looks for words in all that was said.
	finds *textFind
}

func newSessionPage(app *app) *sessionPage {
	page := &sessionPage{drafts: map[string]string{}, opened: map[string]bool{}, cards: map[string]*widget.Container{}}
	page.calm = newCalm(app, page.goesBy)
	page.beside.looked = page.looked
	page.editor = app.editor(app.editorOptions(""))
	region := app.selects(page.content, page.scroll)
	page.finds = &textFind{app: app, region: func() *readable { return region }, again: app.refresh}
	app.copies(page.content, page.saysNow)
	return page
}

// pollFind opens the field by its keys, also while something is written.
func (page *sessionPage) pollFind() {
	app := page.app
	if keys.ControlPressed(ebiten.KeyF) && !app.dialogOpen() && !app.popup.IsOpen() && app.window.Asking() == nil {
		page.find()
	}
	page.finds.poll()
}

// find looks in all that was said, from the first of it.
func (page *sessionPage) find() {
	if page.spec || page.looksBack || page.app.answer(page.current) == nil {
		return // there is nothing said on it
	}
	if page.historyOf != page.current || page.historyFrom > 0 {
		page.historyOf, page.historyFrom = page.current, 0
		page.news.forget() // what was said before is not new
		if page.finds.isOpen() {
			page.app.refresh()
		}
	}
	page.finds.open()
}

func (page *sessionPage) reset() {
	page.finds.drop()
	page.current, page.onWork, page.inFolder, page.writing, page.shown = "", false, false, "", ""
	page.spec, page.scope, page.later = false, "", nil
	page.looksBack, page.stop = false, ""
	page.leftOut = nil
	page.sought, page.asksFirst, page.soughtSoon, page.unmarkSoon = "", "", 0, 0
	clear(page.opened)
	page.historyOf, page.begins = "", nil
	clear(page.drafts)
}

func (page *sessionPage) poll() {
	app := page.app
	if app.page != onSession {
		return
	}
	if page.beside.poll(page.container.GetWidget().Rect) || page.drawnFor != page.room() {
		app.refresh()
		return
	}
	if page.top > 0 {
		if page.top--; page.top == 0 {
			page.toNow()
		}
	}
	page.pollFind()
	page.pollSeek()
	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		page.released()
	}
	page.pollMark()
	page.pollSettled()
	page.pollNaming()
	if page.spec {
		if app.asking != nil && page.progress != nil {
			if app.asking.runs != page.told {
				page.told = app.asking.runs
				app.refresh()
				return
			}
			if now := app.progress(); page.progress.Label != now {
				page.progress.Label = now
				app.relayout()
			}
		}
		return
	}
	if answer := app.answer(page.current); answer != nil && page.progress != nil {
		if asking := app.askingOf(answer, app.stage(answer)); asking != nil && asking.runs != page.told {
			page.told = asking.runs
			app.refresh()
			return
		}
		if now := page.inALine(app.sessionProgress(answer)); now != "" && page.progress.Label != now {
			page.progress.Label = now
			app.relayout()
		}
	}
}

func (page *sessionPage) say(text string, ink color.Color) {
	kit := page.app.kit
	if ink == page.app.palette.Strong {
		kit = page.app.strong // a name
	}
	page.content.AddChild(page.app.readable(kit, text, ink, &page.inside))
}

func (page *sessionPage) large(text string) {
	page.content.AddChild(page.app.readable(page.app.large, text, page.app.palette.Strong, &page.inside))
}

// lead says who speaks: the agent, or that something may go wrong.
func (page *sessionPage) lead(text string, warns bool) {
	app := page.app
	shown, ink := markClaude, app.palette.Agent
	if warns {
		shown, ink = markWarning, app.palette.Risk
	}
	page.content.AddChild(app.ends(app.icon(shown, ink), app.wrapped(app.strong, text, ink, &slot{}), app.column(0, app.kit.InsetsSimple(0))))
}

// offers puts what can be done under what is read, the first the plain way
// on.
func (page *sessionPage) offers(onto *widget.Container, buttons ...widget.PreferredSizeLocateableWidget) {
	width := &page.bar
	if onto == page.content {
		width = &page.inside
	}
	onto.AddChild(page.app.flow(width, buttons...))
}

func (page *sessionPage) main(label string, tip string, run func()) *widget.Button {
	return page.app.button(label, tip, page.app.palette.Accent, page.app.palette.OnKind, run)
}

func (page *sessionPage) other(label string, tip string, run func()) *widget.Button {
	return page.app.button(label, tip, page.app.palette.Button, page.app.palette.Text, run)
}

// write puts a place to write under what is read. What was begun for one
// thing isn't sent for another.
func (page *sessionPage) write(about string, hint string, buttons ...widget.PreferredSizeLocateableWidget) {
	app := page.app
	if page.writing != about {
		if text := page.editor.GetText(); page.writing != "" && strings.TrimSpace(text) != "" {
			page.drafts[page.writing] = text
		}
		held := page.editor.IsFocused()
		if held {
			app.leaveEditors()
		}
		options := app.editorOptions(hint)
		options.MaxLines = 6
		options.Submit = func(string) { page.submit() }
		page.editor, page.writing = app.editor(options), about
		page.editor.SetText(page.drafts[about])
		delete(page.drafts, about)
		app.focusSoon(page.editor)
	}
	page.foot.AddChild(app.writing(page.editor, page.submit, 0))
	if len(buttons) > 0 {
		page.offers(page.foot, buttons...)
	}
}

func (page *sessionPage) rebuild() {
	app, theme := page.app, page.app.palette
	if app.page != onSession || page.spec || page.looksBack {
		page.finds.drop()
	}
	if app.page != onSession {
		page.news.forget()
		return
	}
	offset, reading := page.scroll.Offset(), page.waited && !page.atEnd()
	page.waited = false
	page.clear()
	page.lookPictured()
	page.begins, page.drawnFor = nil, page.room()
	clear(page.cards)
	page.beside.rebuild()
	page.progress = nil
	answer := app.answer(page.current)
	label := "← Back"
	if answer != nil {
		if count := app.needYou(answer.Job()); count > 0 {
			label = fmt.Sprintf("← Back · %d need you", count)
			if count == 1 {
				label = "← Back · 1 needs you"
			}
		}
	}
	back := app.kit.FlatButton(label, "Escape. Everything here is kept, and what is under way goes on", func() { app.show(onHome) })
	if page.spec {
		page.news.begin("spec/" + page.scope)
		about := ""
		page.newScreen(func() string {
			about = page.makeSpec(back)
			return fmt.Sprintf("%d/%s", app.specStage(page.scope), about)
		})
		page.settleScroll(fmt.Sprintf("spec/%s/%d/%s", page.scope, app.specStage(page.scope), about), offset)
		return
	}
	if answer == nil {
		page.head.AddChild(app.flow(&page.bar, back))
		page.say("This is gone.", theme.Dim)
		return
	}
	page.head.AddChild(app.ends(back, app.wrapped(app.kit, brief(answer.Title, 80), theme.Dim, &slot{}),
		app.menuButton("More ▼", "Everything else that can be done here", func() []menu.Item { return page.items(answer) })))

	page.finds.add(page.head)
	page.addAim(answer)
	page.addPath(answer)
	if page.looksBack {
		page.news.begin(answer.ID + "/plan")
		name := page.newScreen(func() string { return page.lookBack(answer.Job()) })
		page.settleScroll(answer.ID+"/"+name, offset)
		return
	}
	page.news.begin(answer.ID)
	stands, about := app.stage(answer), ""
	page.addHistory(answer, stands)
	switch stands {
	case thinking, atWork, checking:
		page.makeWaiting(answer, stands)
	case noReply:
		page.makeFailed(answer)
	case answeredIt:
		index := answeredTurn(answer)
		page.addYou(answer.Turns[index].Asked, answer.Turns[index].When)
		page.news.saw(said{turn: index}.name())
		page.newScreen(func() string { page.makeAnswer(answer); return fmt.Sprintf("answer/%d", index) })
	case exploringIt:
		index := answer.LastOn(answer.At)
		about = fmt.Sprintf("path/%d/%d", answer.At, index)
		if index < 0 {
			page.newScreen(func() string { page.beginPath(answer); return about })
			break
		}
		page.addYou(answer.Turns[index].Asked, answer.Turns[index].When)
		page.news.saw(said{turn: index}.name())
		page.newScreen(func() string { page.makeWays(answer, index); return about })
	case dividing:
		page.addYou(answer.Last().Asked, answer.Last().When)
		page.newScreen(func() string { page.makeDividing(answer); return fmt.Sprintf("dividing/%d", len(answer.Turns)) })
	default:
		if stands == deciding {
			page.addSoFar(answer)
		}
		if turn := answer.Last(); turn.Work {
			page.news.saw(said{turn: -1, text: turn.Plan, cards: turn.Cards}.name())
		}
		page.newScreen(func() string {
			about = page.makeStage(answer, stands)
			return fmt.Sprintf("%d/%d/%s", len(answer.Turns), stands, about)
		})
	}
	shown := fmt.Sprintf("%s/%d/%d/%s", answer.ID, len(answer.Turns), stands, about)
	if stands.waits() {
		page.waited = true
		page.follow(shown, offset, reading && strings.HasPrefix(page.shown, answer.ID+"/"))
		return
	}
	page.settleScroll(shown, offset)
}

// makeStage is what a session's work has come to. It gives what it is about,
// where that is one of several.
func (page *sessionPage) makeStage(answer *question.Answer, stands stage) string {
	app := page.app
	switch stands {
	case agreeing:
		job := app.board.Find(answer.Job())
		page.makeMeaning(job.Meaning, func() {
			page.settle("Agree", func() error {
				job.Agreed = true
				return nil
			})
		})
		page.write(answer.ID, "Or say what is wrong or missing")
	case deciding, reviewing:
		return page.makeDecision(answer, stands)
	case telling, changing:
		page.makeDecided(answer, stands)
	case planned:
		return page.makePlan(answer)
	case needsYou:
		return page.makeAsked(app.firstAsked(answer.Job()))
	case stopped, finished, keptIt:
		page.makeResult(answer, stands)
	}
	return ""
}

// settleScroll begins a new screen from its top, and keeps the place on one
// that was there.
func (page *sessionPage) settleScroll(shown string, offset int) {
	if page.shown != shown {
		page.shown, page.top = shown, scrollTicks
		return
	}
	page.scroll.ScrollBy(offset - page.scroll.Offset())
}

// waits says a screen shows the agent at it: all that was said, to which more is
// only added at its end.
func (stage stage) waits() bool { return stage == thinking || stage == atWork || stage == checking }

// atEnd says the last of what is read is in sight.
func (page *sessionPage) atEnd() bool {
	offset := page.scroll.Offset()
	page.scroll.ScrollBy(toTheEnd)
	end := page.scroll.Offset()
	page.scroll.ScrollBy(offset - end)
	return end-offset <= int(4*page.app.kit.Factor())
}

// follow keeps the end in sight as more is said, unless the user has scrolled
// up to read: then what they read stays where it is.
func (page *sessionPage) follow(shown string, offset int, reading bool) {
	page.shown, page.top = shown, 0
	if reading {
		page.scroll.ScrollBy(offset - page.scroll.Offset())
		return
	}
	page.scroll.ScrollBy(toTheEnd)
}

// inALine cuts how it goes to one line, so nothing moves as it changes. The time
// at its end stays.
func (page *sessionPage) inALine(progress string) string {
	app := page.app
	room := int(page.room() - 180*app.kit.Factor()) // its icon, what was done, and the gaps
	at := strings.LastIndex(progress, "… ")
	if at < 0 {
		return app.cutTo(progress, room)
	}
	return strings.TrimSuffix(app.cutTo(progress[:at], room-app.widthOf(progress[at:])), "…") + progress[at:]
}

// makeWaiting is the agent at it: what was said is over it, and at the foot is
// one line on how it goes, and a way to stop it.
func (page *sessionPage) makeWaiting(answer *question.Answer, stands stage) {
	app, theme := page.app, page.app.palette
	if stands == thinking {
		page.addYou(answer.Last().Asked, answer.Last().When)
	}
	page.progress = widget.NewText(widget.TextOpts.Text(page.inALine(app.sessionProgress(answer)), app.kit.TextFace(), theme.Agent))
	page.foot.AddChild(app.ends(app.dots(theme.Agent), page.progress, page.deedsNow(answer)))
	label, tip := "Stop", "What is done stays"
	if stands == checking {
		label, tip = "Skip the check", "It compares the work with what you decided. You can check it later"
	}
	buttons := []widget.PreferredSizeLocateableWidget{page.other(label, tip, func() { app.stopSession(answer) })}
	page.offers(page.foot, append(buttons, page.runsWith(answer, stands)...)...)
}

// runsWith is the mode, the model and the effort of what is under way, each
// a menu to change it. What the agent doesn't have or say is left out.
func (page *sessionPage) runsWith(answer *question.Answer, stands stage) []widget.PreferredSizeLocateableWidget {
	app := page.app
	if app.demo {
		return nil
	}
	var made []widget.PreferredSizeLocateableWidget
	var runs agent.Running
	if stands == atWork {
		working := app.at(answer.Job())
		under := working.build
		runs = working.runs
		made = append(made, app.smallMenu("Mode: "+modeName(under.Mode)+" ▼", "How much Claude does without asking. Changes at once", func() []menu.Item { return app.modeItems(under) }))
	} else {
		if asking := app.askingOf(answer, stands); asking != nil {
			runs = asking.runs
		}
		return page.readsWith(runs)
	}
	if runs.Model != "" {
		made = append(made, app.modelButton(agent.ModelName(runs.Model)))
	}
	if runs.Effort != "" {
		made = append(made, app.effortButton(runs.Effort))
	}
	return made
}

// readsWith is the same for what only reads.
func (page *sessionPage) readsWith(runs agent.Running) []widget.PreferredSizeLocateableWidget {
	app := page.app
	if app.demo {
		return nil
	}
	made := []widget.PreferredSizeLocateableWidget{app.small.FlatButton("Mode: only reads", "It can't change anything while it does this", nil)}
	if runs.Model == "" {
		return made
	}
	effort := runs.Effort
	if effort == "" {
		effort = "its default" // it doesn't say which while it only reads
	}
	return append(made, app.modelButton(agent.ModelName(runs.Model)), app.effortButton(effort))
}

func (app *app) modelButton(model string) *widget.Button {
	return app.smallMenu("Model: "+model+" ▼", "Another counts from the next thing asked", app.modelItems)
}

func (app *app) effortButton(effort string) *widget.Button {
	return app.smallMenu("Effort: "+effort+" ▼", "How much it thinks. Another counts from the next thing asked", app.effortItems)
}

// willRunWith is the mode, the model and the effort of what is asked next.
func (app *app) willRunWith() []widget.PreferredSizeLocateableWidget {
	settings := app.agent()
	model, effort := settings.Model, settings.Effort
	if heard := app.models[fmt.Sprint(settings)]; heard != "" {
		model = heard // which one the default, or a short name, turned out to be
	}
	if model = agent.ModelName(model); model == "" {
		model = "its default"
	}
	if effort == "" {
		effort = "its default"
	}
	return []widget.PreferredSizeLocateableWidget{
		app.smallMenu("Mode: "+modeName(app.mode())+" ▼", "How much Claude does without asking, once you have it do something", func() []menu.Item { return app.modeItems(nil) }),
		app.modelButton(model), app.effortButton(effort),
	}
}

// askingOf is the run under way for an answer; nil before its check begins.
func (app *app) askingOf(answer *question.Answer, stands stage) *asking {
	if stands == checking {
		if !app.checking(answer.Job()) {
			return nil // others are checked first
		}
		return app.asking
	}
	return app.answering[answer.ID]
}

func (app *app) modelItems() []menu.Item {
	return app.chooseItems(agent.Models, agent.ModelName, app.project.Agent.Model, func(model string) { app.project.Agent.Model = model })
}

func (app *app) effortItems() []menu.Item {
	return app.chooseItems(agent.Efforts, sentence, app.project.Agent.Effort, func(effort string) { app.project.Agent.Effort = effort })
}

// chooseItems are the ways to set something for the project, for what is
// asked next.
func (app *app) chooseItems(all []string, name func(string) string, chosen string, use func(string)) []menu.Item {
	item := func(value string, label string) menu.Item {
		if value == chosen {
			label = "✓ " + label
		}
		return menu.Item{Name: label, Run: func() {
			use(value)
			app.window.Notices.Notify("Counts from the next thing asked")
			app.refresh()
		}}
	}
	items := []menu.Item{item("", "As the app has it")}
	if chosen != "" && !slices.Contains(all, chosen) {
		items = append(items, item(chosen, chosen))
	}
	for _, each := range all {
		items = append(items, item(each, name(each)))
	}
	return items
}

func (page *sessionPage) makeFailed(answer *question.Answer) {
	app, theme := page.app, page.app.palette
	page.large("No reply this time")
	reason := app.unanswered[answer.ID]
	if reason == "" {
		reason = "It was not answered."
	}
	page.say(reason, theme.Text)
	page.addYou(answer.Last().Asked, answer.Last().When)
	buttons := []widget.PreferredSizeLocateableWidget{page.main("Ask again", "", func() {
		if !app.busy() {
			app.runQuestion(answer)
		}
	})}
	if len(answer.Turns) > 1 {
		buttons = append(buttons, page.other("Never mind", "Back to what it was", func() {
			answer.Turns = answer.Turns[:len(answer.Turns)-1]
			delete(app.unanswered, answer.ID)
			app.refresh()
		}))
	}
	page.offers(page.foot, buttons...)
}

// makeAnswer is an answer to read, and what is natural to say next.
func (page *sessionPage) makeAnswer(answer *question.Answer) {
	app := page.app
	index := answeredTurn(answer)
	made := 0
	for place := range answer.Turns[index].Sections {
		path := []int{index, place}
		section := answer.Section(path...)
		if app.board.Find(section.Part) != nil {
			made++
		}
		page.addSection(page.content, &page.inside, answer, section, path)
	}
	if done := ofTurn(&answer.Turns[index]); done.some() {
		page.offers(page.content, app.deedsButton(done, true))
	}
	if answer.Paper != nil {
		page.offerPaper(answer)
		return
	}
	app.addDrawing(page.content, answerDrawn(answer, index), &page.inside)
	var next []widget.PreferredSizeLocateableWidget
	if job := app.board.Find(answer.Job()); job != nil && !kept(app.build(job.ID)) {
		next = append(next, page.main("Go on with "+brief(job.Title, 40), "The work under way here", func() {
			page.onWork = true
			app.lookAt(job.ID)
			app.refresh()
		}))
	} else {
		next = append(next, page.other("Have it done", "Claude says what it would do. Nothing is changed before you say so", func() { app.followUp(answer, "Have this done.") }))
	}
	if draws := page.drawAnswer(answer, index); draws != nil {
		next = append(next, draws)
	}
	if made == 0 && !app.demo {
		next = append(next, page.other("Add to the spec", "What matters in it becomes cards, for you to settle", func() { app.gather(answer, index) }))
	}
	if made > 0 {
		next = append(next, page.main("Settle "+counted(made, "card"), "They are in the spec now, open", func() { app.openSpec("") }))
	}
	for _, each := range answer.Next()[:min(len(answer.Next()), followUpsShown)] {
		next = append(next, page.other(each, "", func() { app.followUp(answer, each) }))
	}
	if len(next) > 0 {
		page.offers(page.foot, next...)
	}
	page.write(answer.ID, "Ask more, or say what you want done")
}

// saysNow is what the session has come to, in words, to copy.
func (page *sessionPage) saysNow() string {
	from := 0
	if page.begins != nil {
		from = page.begins.GetWidget().Rect.Max.Y
	}
	var said []string
	for _, each := range (&readable{within: page.content}).texts() {
		if each.GetWidget().Rect.Min.Y >= from {
			said = append(said, each.words)
		}
	}
	return strings.Join(said, "\n\n")
}

// addSection is a matter of an answer as plain text. What can be done with
// it is in its menu.
func (page *sessionPage) addSection(onto *widget.Container, inside *slot, answer *question.Answer, section *question.Section, path []int) {
	app, theme := page.app, page.app.palette
	box := app.column(8, app.kit.Insets(0, 0, 4, 8))
	kept := app.board.Find(section.Part)
	nothing := app.column(0, app.kit.InsetsSimple(0))
	switch {
	case kept != nil && section.Title != "":
		box.AddChild(app.readable(app.strong, section.Title, theme.Strong, inside))
	case kept == nil && section.Title != "":
		box.AddChild(app.ends(nothing, app.readable(app.strong, section.Title, theme.Strong, &page.titles), page.keepButton(box, section)))
	case kept == nil:
		box.AddChild(app.ends(nothing, app.column(0, app.kit.InsetsSimple(0)), page.keepButton(box, section)))
	}
	box.AddChild(app.markdown(section.Body, inside)...)
	app.addFigure(box, section.Figure, nil, inside)
	if kept == nil {
		app.addCode(box, "", section.Title, section.Code, inside) // its card has it otherwise
	}
	key := sectionTopic(answer.ID, path)
	app.addWaiting(box, key, inside)
	var below []*widget.Container
	if kept != nil {
		page.addCard(box, inside, kept)
		below = append(below, page.cards[kept.ID])
	}
	app.talksOnDouble(box, key, func() []*widget.Container { return below })
	onRightPress(box, func(point stdimage.Point) {
		if len(below) > 0 && point.In(below[0].GetWidget().Rect) {
			return // the press is for the card
		}
		items := app.asked.sectionItems(section, key)
		if turn := (said{turn: path[0]}); len(answer.Turns[path[0]].Sections) > 1 {
			items = append([]menu.Item{{Name: "Copy the whole answer", Run: func() {
				app.kit.Copy(app.wordsOf(answer, []said{turn}), &app.window.Notices)
			}}}, items...)
		}
		app.popup.Open(items, point, app.root.GetWidget().Rect, false)
	})
	onto.AddChild(box)
	for under := range section.Under {
		page.addSection(onto, inside, answer, &section.Under[under], append(slices.Clone(path), under))
	}
}

// deciding is the part a session asks about now; nil for none.
func (page *sessionPage) deciding(answer *question.Answer) *part.Part {
	app := page.app
	switch app.stage(answer) {
	case deciding:
		return page.first(app.board.Undecided(answer.Job()))
	case reviewing:
		return page.first(app.toSettle(part.Review(answer.Job())))
	}
	return nil
}

// first is what is asked about first of what waits: what the user went to, or
// else the first.
func (page *sessionPage) first(waits []*part.Part) *part.Part {
	for _, each := range waits {
		if each.ID == page.asksFirst {
			return each
		}
	}
	return waits[0]
}

// makeDecision asks the user one thing: a question, a choice the agent
// wants to make, or something it did without asking.
func (page *sessionPage) makeDecision(answer *question.Answer, stands stage) string {
	app := page.app
	shown := page.deciding(answer)
	if shown.Proposal != nil {
		page.makeProposal(shown, stands)
		return shown.ID
	}
	left, before := len(app.board.Undecided(answer.Job())), len(app.board.JustDecided(answer.Job()))
	lead, hint := "Claude needs to know", "Or answer in your own words"
	yes := ""
	switch {
	case stands == reviewing && shown.Kind == part.Risk:
		lead, hint, yes = "Found in the work", "Or say what should be different", "It is fine"
	case stands == reviewing:
		lead, hint, yes = "Decided in the work without you", "Or say what you want instead", "Keep it so"
	case shown.Kind == part.Decision:
		lead, hint, yes = "Claude suggests", "Or say what you want instead", "Yes, do that"
	}
	if shown.Rail != nil {
		lead = "This crosses a guard rail"
	}
	if stands == reviewing {
		left, before = len(app.toSettle(part.Review(answer.Job()))), 0
	}
	if total := left + before; total > 1 {
		lead += fmt.Sprintf("  ·  %d of %d", before+1, total)
	}
	if stands == deciding && before == 0 {
		page.addNotes(answer.Job())
	}
	asks := posed{shown: shown, lead: lead, hint: hint, yes: yes, review: stands == reviewing}
	if shown.Rail != nil {
		asks.hint, asks.offers = "Or keep the rail, and say what to do instead", page.railOffers(shown)
	}
	page.makeAsking(asks)
	return shown.ID
}

// posed is one thing the user is asked: how it is put, and what saying yes
// is called, "" when there is nothing to say yes to.
type posed struct {
	shown  *part.Part
	lead   string
	hint   string
	yes    string
	review bool
	// offers are what to press in place of yes and the choices; nil for those.
	offers []widget.PreferredSizeLocateableWidget
	// beside is one more thing to press; nil for none.
	beside widget.PreferredSizeLocateableWidget
}

// talksFrom has what was put on the screen about a card since it held so many
// widgets open the conversation about it.
func (page *sessionPage) talksFrom(from int, shown *part.Part) {
	if !shown.Allows(part.Ask) {
		return
	}
	for _, each := range page.content.Children()[from:] {
		if holder, ok := each.(*widget.Container); ok {
			page.app.talksOnDouble(holder, partTopic(shown.ID), nil)
		}
	}
}

func (page *sessionPage) makeAsking(asks posed) {
	app, theme, shown := page.app, page.app.palette, asks.shown
	defer page.talksFrom(len(page.content.Children()), shown)
	page.lead(asks.lead, shown.Kind == part.Risk)
	page.large(shown.Title)
	if shown.Body != "" {
		page.say(shown.Body, theme.Text)
	}
	if shown.Why != "" {
		page.say(shown.Why, theme.Text)
	}
	if shown.Rail != nil && shown.Source != "" {
		page.say(shown.Source+".", theme.Dim)
	}
	if shown.Affects != "" && asks.review {
		page.say(shown.Affects, theme.Dim)
	}
	app.addFigure(page.content, shown.Figure, part.Options(shown.Kind, shown.Version()), &page.inside)
	app.addCode(page.content, shown.Scope, shown.Title, shown.Code, &page.inside)
	for _, each := range shown.Concluded {
		page.say("You concluded: "+each, theme.Text)
	}
	app.addWaiting(page.content, partTopic(shown.ID), &page.inside)
	if aside := app.asides[shown.ID]; aside != nil {
		page.say(app.asideProgress(aside), theme.Agent)
		page.offers(page.content, page.other("Stop", "Nothing is changed", func() { app.cancelAside(shown.ID) }))
		return
	}
	if failure, ok := app.failures[shown.ID]; ok {
		page.say("No reply: "+failure.reason, theme.Risk)
	}
	choices := asks.offers
	if asks.yes != "" && choices == nil {
		choices = append(choices, page.main(asks.yes, "", func() { page.settle("Accept", func() error { return app.board.Accept(shown.ID) }) }))
	}
	if shown.Allows(part.Choose) {
		for _, choice := range shown.Choices {
			choices = append(choices, page.other(choice, "", func() { page.settle("Choose", func() error { return app.board.Choose(shown.ID, choice) }) }))
		}
	}
	if asks.beside != nil {
		choices = append(choices, asks.beside)
	}
	choices = append(choices, page.discuss(shown))
	if key := partTopic(shown.ID); shown.Figure == nil && len(part.Options(shown.Kind, shown.Version())) > 1 && app.canDraw(key) {
		choices = append(choices, app.kit.FlatButton("Compare in a chart", "Shows the choices next to each other. Nothing is decided by it", func() { app.draw(key, key) }))
	}
	page.offers(page.content, choices...)
	page.write(shown.ID, asks.hint)
}

// addNotes is what the agent wants known along with a plan.
func (page *sessionPage) addNotes(job string) {
	for _, each := range page.app.board.In(job).Parts {
		if each.Kind == part.Note {
			page.say(each.Title, page.app.palette.Strong)
			if each.Body != "" {
				page.say(each.Body, page.app.palette.Text)
			}
			page.app.addFigure(page.content, each.Figure, nil, &page.inside)
			page.app.addCode(page.content, each.Scope, each.Title, each.Code, &page.inside)
		}
	}
}

// whatDiffers is asked for the user, who chooses between two things.
const whatDiffers = "What is the difference between the two, and what follows from each?"

// makeProposal asks about a change to something settled or said before: what
// there is beside what it would be, or in finished work has become.
func (page *sessionPage) makeProposal(shown *part.Part, stands stage) {
	app, theme := page.app, page.app.palette
	defer page.talksFrom(len(page.content.Children()), shown)
	lead, instead := "Claude suggests a change", "Claude suggests instead"
	if stands == reviewing {
		lead, instead = "Changed in the work", "It is now"
	}
	before := "It says now"
	if shown.Decided() {
		before = "You decided"
	}
	page.lead(lead, false)
	page.say(before, theme.Dim)
	page.say(decided(shown), theme.Text)
	page.say(instead, theme.Dim)
	if version := shown.Proposal.Version; version != nil {
		page.large(version.Title)
		for _, each := range []string{version.Body, version.Why, version.Affects} {
			if each != "" {
				page.say(each, theme.Text)
			}
		}
		app.addFigure(page.content, version.Figure, part.Options(shown.Kind, *version), &page.inside)
		app.addCode(page.content, shown.Scope, version.Title, version.Code, &page.inside)
	}
	for _, piece := range shown.Proposal.Pieces {
		page.say("- "+piece.Title, theme.Strong)
	}
	app.addWaiting(page.content, partTopic(shown.ID), &page.inside)
	yes, no := changeAnswers(shown)
	page.offers(page.foot, page.main(yes, "", func() {
		page.settle("Use the change", func() error { return app.useChange(shown) })
	}), page.other(no, "Claude is told", func() {
		page.settle("Refuse the change", func() error { return app.board.Refuse(shown.ID) })
	}), page.other("Explain the difference", "Opens a conversation about it. Nothing is decided", func() {
		app.talk.begin(partTopic(shown.ID), whatDiffers)
	}), page.discuss(shown))
	if insteadIn(shown) {
		page.write(shown.ID, "Or say what you want instead")
	}
}

// changeAnswers are what yes and no to a change are called.
func changeAnswers(shown *part.Part) (string, string) {
	// Each names what it does: a bare yes or no can mean either.
	yes, no := "Accept change", "Keep it as it was"
	if shown.Decided() {
		no = "Keep what I decided"
	}
	if isReview(shown) {
		no = "Change it back"
		if shown.Decided() {
			no = "Go back to what I decided"
		}
	}
	return yes, no
}

// useChange takes a change, which settles what it is to.
func (app *app) useChange(shown *part.Part) error {
	if err := app.board.Use(shown.ID); err != nil || shown.Replaced() || !shown.Acceptable() {
		return err
	}
	return app.board.Accept(shown.ID)
}

// discuss opens the conversation about what is asked.
func (page *sessionPage) discuss(shown *part.Part) *widget.Button {
	app := page.app
	return app.kit.FlatButton(app.talkLabel(partTopic(shown.ID), shown.Thread), "Ask about it, or talk it over. Nothing is decided by it", func() { app.talk.open(partTopic(shown.ID)) })
}

// insteadIn says the user can say in their own words what is to be instead of
// a change. What only tells of something in a plan has no place for them.
func insteadIn(shown *part.Part) bool {
	return shown.Kind != part.Note && (shown.Kind != part.Risk || isReview(shown) || shown.Scope == "")
}

// settle settles what is asked, and shows what comes next.
func (page *sessionPage) settle(name string, make func() error) {
	app := page.app
	if err := app.change(name, make); err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
	}
	app.refresh()
}

// makeDecided shows what the user decided before it goes to the agent, to
// change or to send.
func (page *sessionPage) makeDecided(answer *question.Answer, stands stage) {
	app := page.app
	job := answer.Job()
	parts, title := app.board.JustDecided(job), "This is what you decided"
	if stands == changing {
		parts, title = app.toCarryOut(app.build(job)), "This is what you want different"
	}
	if len(parts) == 0 {
		title = "That is settled"
	}
	page.large(title)
	for _, each := range parts {
		page.addSettled(each, app.board.Reopen)
	}
	if stands == changing {
		page.offers(page.foot, page.main("Have it changed", "The agent goes on, with this", func() { app.sendBack(app.build(job)) }))
		return
	}
	page.offers(page.foot, page.main("Go on", "The agent plans with this. Nothing is changed yet", func() { app.tellDecided(answer) }))
}

// modeName is a mode in a word or two, for the plan's own button.
func modeName(mode string) string {
	for _, each := range agent.Modes {
		if each.ID == mode {
			return each.Name
		}
	}
	return mode
}

func (app *app) modeItems(made *build.Build) []menu.Item {
	var items []menu.Item
	for _, each := range agent.Modes {
		items = append(items, menu.Item{Name: each.Name + ": " + cut(each.Says, 90), Run: func() { app.setMode(made, each.ID) }})
	}
	return items
}

// startTip says what agreeing to a plan sets off.
const startTip = "Claude begins at once. Nothing is committed or merged before you say so"

// addDecided lists what the user decided for a plan, each to be asked about
// again.
func (page *sessionPage) addDecided(scope string, again func(id string) error) {
	parts := page.app.board.DecidedIn(scope)
	if len(parts) == 0 {
		return
	}
	page.say("You decided", page.app.palette.Dim)
	for _, each := range parts {
		page.addSettled(each, again)
	}
}

// tellPlan is a plan in words.
func (page *sessionPage) tellPlan(job string) {
	app, theme := page.app, page.app.palette
	page.large(app.board.Find(job).Title)
	if found := app.board.Find(job); found.Meaning != "" {
		page.say(found.Meaning, theme.Text)
	}
	page.addNotes(job)
	page.addDecided(job, app.board.Rethink)
	page.tellSteps(job)
	for _, each := range app.board.In(job).Parts {
		if each.Kind == part.Risk && each.Stands() {
			page.say("Mind this: "+each.Title, theme.Risk)
			if each.Body != "" {
				page.say(each.Body, theme.Text)
			}
			app.addCode(page.content, each.Scope, each.Title, each.Code, &page.inside)
		}
	}
	page.addLeftOut(job)
}

// makePlan is all that is agreed on: how it is understood, what the user
// decided and what will be done, for them to say yes to.
func (page *sessionPage) makePlan(answer *question.Answer) string {
	app, theme := page.app, page.app.palette
	job, view := answer.Job(), "text"
	if page.pictured {
		view = page.makePicture(job, app.board.Rethink)
	} else {
		page.tellPlan(job)
	}
	var buttons []widget.PreferredSizeLocateableWidget
	state := app.works.state
	copied := !page.inFolder
	do := func() { app.doJob(answer) }
	switch {
	case app.project.Folder == "" && !app.demo:
		page.say("Choose where your app's code is, or make a folder for a new app: that is where it is done.", theme.Note)
		buttons = append(buttons, app.menuButton("Where is your app? ▼", "", app.connectItems))
	case state.Head == "" && !app.demo:
		page.say("Your app's folder has no git history yet. One is needed, so that what is changed can be seen and taken back.", theme.Note)
		buttons = append(buttons, page.main("Begin a git history…", shortPath(app.project.Folder), app.works.found))
	case len(app.working) >= workLimit:
		page.say(sentence(app.canBuild(job))+". This waits here.", theme.Note)
	case page.inFolder && app.inPlace(job):
		page.say(workingInPlace+". Or have it done in a copy, under More.", theme.Note)
	default:
		if answer.Large {
			page.say("This is a lot for one go. With a spec, you settle it piece by piece and have it built in parts you can try.", theme.Note)
			buttons = append(buttons, page.main("Write a spec first", "What you wrote here begins it", func() { app.specFrom(answer) }), page.other("Agree and do it all now", startTip, do))
		} else {
			buttons = append(buttons, page.main("Agree and start", startTip, do))
		}
		if count := state.Uncommitted; count > 0 {
			text := sentence(counted(count, "file")) + " in your app's folder not committed. The work is done in a copy, without them."
			if !copied {
				text = sentence(counted(count, "file")) + " in your app's folder not committed: what Claude changes in them can't be told from your own."
			}
			page.say(text, theme.Note)
		}
		if copied {
			if others := app.notKept(job); len(others) > 0 {
				page.say("It begins from your app as it is, without what isn't kept yet: "+strings.Join(others, ", ")+". If it builds on that, keep that first.", theme.Dim)
			}
		}
		buttons = append(buttons, app.smallMenu("Mode: "+modeName(app.mode())+" ▼", "How much Claude does without asking. It never decides for you, whatever the mode", func() []menu.Item { return app.modeItems(nil) }))
	}
	if !page.pictured {
		buttons = append(buttons, page.drawnButton())
	}
	page.offers(page.foot, buttons...)
	page.write(answer.ID, "Or say what should be different")
	return view
}

// specFrom begins a spec with what was asked, or adds it to the one there
// is.
func (app *app) specFrom(answer *question.Answer) {
	text := strings.TrimSpace(app.describe.editor.GetText())
	asked := app.board.Find(answer.Job()).Body
	if text != "" {
		asked = text + "\n\n" + asked
	}
	app.describe.editor.SetText(asked)
	app.show(onDescribe)
	app.window.Notices.Notify("Read it through, then send it: the spec grows from it")
}

// makeAsked is what the agent waits for in the middle of its work.
func (page *sessionPage) makeAsked(asked *waiting) string {
	app, theme := page.app, page.app.palette
	if asked.permission != nil {
		page.makePermission(asked)
		return asked.id()
	}
	place := len(asked.answers)
	shown := asked.questions.List[place]
	lead := "Claude needs to know"
	if count := len(asked.questions.List); count > 1 {
		lead += fmt.Sprintf("  ·  %d of %d", place+1, count)
	}
	page.lead(lead, false)
	page.large(shown.Text)
	var choices []widget.PreferredSizeLocateableWidget
	for _, option := range shown.Options {
		if option.Says != "" {
			page.say(option.Label+": "+option.Says, theme.Text)
		}
		switch {
		case !shown.Several:
			choices = append(choices, page.other(option.Label, "", func() { app.answerNext(asked, option.Label) }))
		default:
			label, make := option.Label, page.other
			if asked.picked[option.Label] {
				label, make = "✓ "+label, page.main
			}
			choices = append(choices, make(label, "", func() {
				asked.picked[option.Label] = !asked.picked[option.Label]
				app.refresh()
			}))
		}
	}
	if shown.Several {
		choices = append(choices, page.main("Answer with these", "", func() { app.answerNext(asked, asked.chosen(shown)) }))
	}
	page.offers(page.content, choices...)
	if asked.build != nil {
		page.say("Claude was stopped while it waited for this. It goes on once you have answered.", theme.Dim)
		page.offers(page.content, app.small.FlatButton("Go on without an answer", "Claude doesn't decide it: it may ask again", func() { app.goOn(asked.build, "") }))
	}
	about := fmt.Sprintf("%s/%d", asked.id(), place)
	page.write(about, "Or answer in your own words")
	return about
}

func (page *sessionPage) makePermission(asked *waiting) {
	app, theme, permission := page.app, page.app.palette, asked.permission
	page.lead("Claude asks to do this", false)
	page.large(cut(permission.Short, 160))
	if why := app.limitedBy(asked); why != "" {
		page.say(why, app.palette.Risk)
	}
	detail, whole := spaced(permission.Detail), true
	if lines := strings.Split(detail, "\n"); len(lines) > detailLines {
		detail, whole = strings.Join(lines[:detailLines], "\n"), false
	}
	face := app.kit.MonoFace()
	box := app.column(0, app.kit.InsetsSimple(12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Raised, nil, int(pieceRadius*scale), 0)
	})
	box.AddChild(app.hold(widget.NewText(widget.TextOpts.Text(detail, face, theme.Text)), face, &slot{}))
	page.content.AddChild(box)
	if !whole {
		page.say("There is more of it.", theme.Risk)
		page.offers(page.content, app.kit.FlatButton("Show all of it", "", func() {
			app.reader.open(read{title: cut(permission.Short, 120), text: spaced(permission.Detail)})
		}))
	}
	buttons := []widget.PreferredSizeLocateableWidget{page.main("Allow", "This once", func() { app.allow(asked, false) })}
	switch {
	case permission.Edits && app.askedBy(asked).build.Mode == agent.Manual:
		made := app.askedBy(asked).build
		buttons = append(buttons, page.other("Allow all edits", "Changes the mode to Accept edits: other things are still asked", func() {
			app.allow(asked, false)
			app.setMode(made, agent.AcceptEdits)
		}))
	case len(permission.Lasting) > 0:
		buttons = append(buttons, page.other("Allow from now on", "Until this turn ends: "+strings.Join(permission.Lasting, " · "), func() { app.allow(asked, true) }))
	}
	buttons = append(buttons, page.other("No", "With what is written below as the reason, if anything is", func() { page.refuse(asked) }))
	page.offers(page.foot, buttons...)
	page.foot.AddChild(page.reasonEditor(asked.id()))
}

// reasonEditor is a place to say why not. Enter there says no.
func (page *sessionPage) reasonEditor(about string) *editor.Editor {
	page.write(about, "Why not, or what to do instead: Enter says no with it")
	children := page.foot.Children()
	page.foot.RemoveChildren()
	page.foot.AddChild(children[0]) // the buttons are Allow and No here, not Send
	return page.editor
}

func (page *sessionPage) refuse(asked *waiting) {
	why := strings.TrimSpace(page.editor.GetText())
	page.editor.SetText("")
	page.app.refuse(asked, why)
}

// makeResult is what came of the work, and what to do with it.
func (page *sessionPage) makeResult(answer *question.Answer, stands stage) {
	app, theme := page.app, page.app.palette
	job := answer.Job()
	made, title := app.build(job), app.board.Find(job).Title
	switch stands {
	case stopped:
		title += ": stopped before it was done"
	case keptIt:
		title = "✓ " + title
	}
	page.large(title)
	if last := made.LastSaid(); last != "" {
		page.content.AddChild(app.markdown(last, &page.inside)...)
	} else if count := len(made.Log); count > 0 && made.Log[count-1].Kind == build.Problem {
		page.say(made.Log[count-1].Text, theme.Text)
	}
	if app.seen(made).problem != "" && !made.Removed {
		page.say(app.seen(made).problem, theme.Risk)
	}
	if last := app.lastStint(app.answer(page.current)); last.some() {
		page.offers(page.content, app.deedsButton(last, true))
	}
	app.addTouched(page.content, app.seen(made).changes, &page.inside, func() {})
	changes := len(app.seen(made).changes)
	see := page.other("See the changes · "+counted(changes, "file"), "Every line", func() { app.showChanges(made) })
	var buttons []widget.PreferredSizeLocateableWidget
	hint := "Say what should be different"
	switch stands {
	case stopped:
		buttons = append(buttons, page.main("Go on", "From where it stopped", func() { app.goOn(made, "") }))
	case keptIt:
		page.say(app.keptText(made), theme.Requirement)
		hint = "Ask about it, or say what you want done next"
		if at, open := app.tickable(made); open {
			page.say(at.path+" has this step open still.", theme.Dim)
			buttons = append(buttons, page.main("Tick it off in the spec…", "You see the line first", func() { app.tickOff(made) }))
		}
		if count := len(app.board.ForSpec(job)); count > 0 && len(app.board.In("").Parts) > 0 {
			page.say("Your spec doesn't have what you decided here.", theme.Dim)
			buttons = append(buttons, page.main("Add it to the spec…", "You pick what", func() { app.takeInto(job) }))
		}
	default:
		page.sayChecked(made, changes)
		if changes > 0 || app.approved(made) {
			buttons = append(buttons, page.main("Keep it", "Commit it, and merge it into your app: you see each first", func() {
				app.approve(made, func() { app.showKeep(job) })
			}))
		}
	}
	if changes > 0 {
		buttons = append(buttons, see)
	}
	if len(buttons) > 0 {
		page.offers(page.foot, buttons...)
	}
	page.write(answer.ID, hint)
}

// sayChecked says what is known of decisions made without the user.
func (page *sessionPage) sayChecked(made *build.Build, changes int) {
	app, theme := page.app, page.app.palette
	switch {
	case changes == 0:
		page.say("No file was changed.", theme.Dim)
	case app.failure != "" && app.failedIn == part.Review(made.Iteration):
		page.say("It wasn't checked for decisions made without you: "+app.failure, theme.Risk)
	case app.checked(made):
		page.say("✓ Checked against what you decided", theme.Requirement)
	default:
		page.say("Not checked for decisions made without you, as it is now. More ▼ has the check.", theme.Risk)
	}
}

// keptText says where work is.
func (app *app) keptText(made *build.Build) string {
	if made.Tree == "" {
		return "✓ Committed in your app's folder"
	}
	if made.Into == "" {
		return "✓ Merged into your app"
	}
	return "✓ Merged into " + made.Into
}

// submit takes what was written, for whatever is on show.
func (page *sessionPage) submit() {
	app, text := page.app, strings.TrimSpace(page.editor.GetText())
	if page.spec {
		if text != "" {
			page.submitSpec(text)
		}
		return
	}
	answer := app.answer(page.current)
	if answer == nil || text == "" {
		return
	}
	made := app.build(answer.Job())
	taken := true
	switch app.stage(answer) {
	case exploringIt:
		app.explore(answer, text)
	case answeredIt, agreeing, planned, keptIt:
		page.onWork = false
		app.followUp(answer, text)
	case deciding, reviewing:
		shown := page.deciding(answer)
		page.editor.SetText("")
		page.settle("Answer", func() error { return app.inWords(shown, text) })
		return
	case needsYou:
		first := app.firstAsked(answer.Job())
		if first.permission != nil {
			page.refuse(first)
			return
		}
		page.editor.SetText("")
		app.answerNext(first, text)
		return
	case stopped, finished:
		taken = app.goOn(made, text)
	default:
		return
	}
	if taken {
		page.editor.SetText("")
	}
}

// inWords settles a card with what the user wrote.
func (app *app) inWords(shown *part.Part, text string) error {
	if shown.Rail != nil {
		return app.board.KeepRail(shown.ID, text)
	}
	if shown.Proposal != nil {
		// Neither the change nor what there was, but this.
		if err := app.board.Refuse(shown.ID); err != nil {
			return err
		}
		if shown.State != part.Open {
			if err := app.board.Reopen(shown.ID); err != nil {
				return err
			}
		}
		if shown.Allows(part.Edit) {
			return app.board.Edit(shown.ID, text)
		}
	}
	switch shown.Kind {
	case part.Question:
		return app.board.Answer(shown.ID, text)
	case part.Decision:
		// Said once is enough: it isn't an objection to be met first.
		return app.board.Instead(shown.ID, text)
	}
	return app.board.Object(shown.ID, text)
}

// cardItems are what else can be done with what is asked about.
func (page *sessionPage) cardItems(shown *part.Part) []menu.Item {
	app := page.app
	items := app.starters(partTopic(shown.ID), shown.Kind)
	add := func(name string, run func()) { items = append(items, menu.Item{Name: name, Run: run}) }
	if shown.Allows(part.Delegate) {
		add("What would you do?", func() {
			app.askAbout(shown.ID, about{action: part.Delegate})
			app.refresh()
		})
	}
	if shown.Allows(part.Drop) && shown.Rail == nil {
		add("Leave it out", func() { page.settle("Drop", func() error { return app.board.Drop(shown.ID) }) })
	}
	return items
}

// items are what else can be done with a session, out of the way.
func (page *sessionPage) items(answer *question.Answer) []menu.Item {
	app := page.app
	job := answer.Job()
	made, stands := app.build(job), app.stage(answer)
	var items []menu.Item
	add := func(name string, run func()) { items = append(items, menu.Item{Name: name, Run: run}) }
	if shown := page.deciding(answer); shown != nil {
		items = append(page.cardItems(shown), menu.Separator)
	}
	if !page.looksBack {
		items = append(items, menu.Item{Name: "Find in what was said…", Key: "Ctrl+F", Run: page.find})
	}
	if last := app.lastStint(answer); last.some() {
		items = append(items, app.deedItems(last)...)
	}
	if stands == answeredIt {
		// The same as a right click on a section gives.
		var sections []menu.Item
		index := answeredTurn(answer)
		for place := range answer.Turns[index].Sections {
			path := []int{index, place}
			section := answer.Section(path...)
			sections = append(sections, menu.Item{Name: brief(section.Title+" "+section.Body, 60), Items: app.asked.sectionItems(section, sectionTopic(answer.ID, path))})
		}
		items = append(items, menu.Item{Name: "Discuss", Items: sections})
	}
	if app.board.Find(job) != nil && !kept(made) {
		items = append(items, menu.Item{Name: "How much Claude does without asking", Items: app.modeItems(made)})
	}
	if made == nil && stands == planned {
		name := "Work in the app's own folder, not a copy"
		if page.inFolder {
			name = "Work in a copy, not the app's own folder"
		}
		add(name, func() {
			page.inFolder = !page.inFolder
			app.refresh()
		})
		if !answer.Large {
			add("Write a spec first", func() { app.specFrom(answer) })
		}
	}
	if app.board.Find(job) != nil && !page.beside.shows() {
		items = append(items, menu.Item{Name: "Decided here", Items: page.cardItemsHere(answer)})
	}
	if (made != nil || slices.Contains([]stage{agreeing, deciding, telling}, stands)) && len(app.board.Steps(job)) > 0 && !page.looksBack {
		add("The plan as a picture", page.lookAtPlan)
	}
	if made != nil {
		add("Everything Claude did", func() { app.showBuild(job) })
		if made.Readable() {
			add("What changed", func() { app.showChanges(made) })
		}
		if !made.Removed && made.Ended && !app.building(job) {
			add("Check it for decisions made without you", func() {
				app.checkSoon(job)
				app.refresh()
			})
		}
		add("Its review", func() { app.showReview(job) })
		if app.approved(made) {
			add("Commit, merge, push", func() { app.showKeep(job) })
		}
	}
	if answer.Idea {
		items = append(items, app.ideaItems(answer)...)
		if len(answer.Paths) > 0 {
			items = append(items, menu.Item{Name: "Paths", Items: app.pathItems(answer)})
		}
		if views := app.viewItems(answer); len(views) > 0 {
			items = append(items, menu.Item{Name: "Show it", Items: views})
		}
		items = append(items, menu.Item{Name: "Make something of it", Items: app.makeItems(answer)})
		if came := app.cameItems(answer); len(came) > 0 {
			items = append(items, menu.Item{Name: "What came of it", Items: came})
		}
	}
	if answer.Paper != nil && answer.PaperText() != "" {
		add("Read it whole", func() { app.readPaper(answer) })
		add("Save it…", func() { app.savePaper(answer) })
	}
	items = append(items, menu.Separator)
	if !answer.Idea {
		add("Everything said here", func() {
			app.asked.pick(answer.ID)
			app.show(onQuestions)
		})
	}
	if !page.beside.shows() && !app.demo {
		items = append(items, menu.Item{Name: "What Claude goes by", Items: app.besideItems(page.beside)})
	}
	if !answer.Idea {
		add("What this session is about…", func() { app.writeAim(answer) })
	}
	add("Rename…", func() { app.renameSession(answer) })
	if made != nil && !made.Removed && !app.building(job) {
		if made.Settling() {
			add("Undo bringing them together…", func() { app.unsettle(made) })
		}
		add("Throw the work away…", func() {
			app.lookAt(job)
			app.works.discard(made)
		})
	}
	if answer.Discarded {
		add("Bring it back", func() { app.bringBack(answer) })
	} else {
		add("Discard", func() { app.discard(answer) })
	}
	add("Remove…", func() { app.removeAnswer(answer) })
	return append(items, menu.Separator, menu.Item{Name: "Go to", Items: app.moreItems()})
}

func (app *app) renameSession(answer *question.Answer) {
	app.forms.Open(form.Form{
		Title: "Name it", Submit: "Rename",
		Fields: []form.Field{{Name: "title", Label: "Name", Value: answer.Title, Required: true}},
	}, func(values form.Values) {
		answer.Title, answer.Named = values["title"], true
		app.refresh()
	})
}
