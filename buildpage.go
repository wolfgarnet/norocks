package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
)

// entriesShown is how many of the last entries a build shows, and
// detailLines how much of what is asked for.
const (
	entriesShown = 150
	detailLines  = 24
)

// buildPage is an iteration being built: what the agent says and does, and
// what it asks.
type buildPage struct {
	app       *app
	container *widget.Container
	header    *widget.Container
	cards     *widget.Container
	scroll    *widgets.Scroll
	footer    *widget.Container
	editor    *editor.Editor
	modes     *widgets.Segmented
	places    *widgets.Segmented
	progress  *widget.Text

	iteration string
	// state is how the application's folder stands, and changes what the
	// build changed, both as last looked at.
	state   build.State
	changes []build.Change
	problem string

	scrollWait int
	bar        slot
	width      slot
	inside     slot
}

// Where a build works.
const (
	inCopy   = "copy"
	inFolder = "folder"
)

func newBuildPage(app *app) *buildPage {
	page := &buildPage{app: app}
	kit := app.kit
	page.header = app.column(8, kit.Insets(20, 20, 12, 8))
	page.cards = app.column(8, kit.Insets(20, 20, 4, 20))
	page.scroll = kit.Scroll(page.cards)
	app.selects(page.cards, page.scroll)
	page.footer = app.column(8, kit.Insets(20, 20, 8, 12))
	options := app.editorOptions("Say something to the agent about the build. Enter sends, Shift+Enter adds a line.")
	options.MaxLines = 5
	options.Submit = func(string) { page.submit() }
	page.editor = app.editor(options)
	var modes []widgets.Choice
	for _, each := range agent.Modes {
		modes = append(modes, widgets.Choice{Label: each.Name, Value: each.ID})
	}
	page.modes = kit.Segmented(modes, agent.Manual, func(mode string) { app.setMode(app.build(page.iteration), mode) })
	page.places = kit.Segmented([]widgets.Choice{{Label: "A copy of its own", Value: inCopy}, {Label: "The app's folder", Value: inFolder}}, inCopy, func(string) { app.refresh() })
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
	)))
	page.container.AddChild(page.header, page.scroll, page.footer)
	return page
}

func (page *buildPage) reset() {
	page.iteration, page.changes, page.problem, page.state = "", nil, "", build.State{}
	page.editor.SetText("")
	page.places.Show(inCopy)
}

// showBuild shows an iteration's build, or for none the one under way, else
// the last.
func (app *app) showBuild(id string) {
	switch builds := app.project.Builds; {
	case id != "":
	case len(app.working) > 0:
		id = app.working[0].build.Iteration
	case app.build(app.works.iteration) != nil:
		id = app.works.iteration
	case len(builds) > 0:
		id = builds[len(builds)-1].Iteration
	default:
		app.window.Notices.Notify("Nothing is built yet: settle the plan of an iteration first")
		return
	}
	if app.works.iteration != id {
		app.works.iteration = id
		app.works.editor.SetText("")
	}
	app.works.toEnd()
	app.show(onBuild)
}

// look finds how the folder stands and what the build changed.
func (page *buildPage) look() {
	app := page.app
	page.problem, page.changes = "", nil
	made := app.build(page.iteration)
	if made == nil {
		if app.project.Folder != "" {
			page.state = build.Look(app.project.Folder)
		}
		return
	}
	if made.Removed {
		return
	}
	changes, err := made.Changes()
	if err != nil {
		page.problem = sentence(err.Error())
		return
	}
	page.changes = changes
}

// toEnd shows the last entry once it is in place.
func (page *buildPage) toEnd() { page.scrollWait = scrollTicks }

func (page *buildPage) poll() {
	if page.scrollWait == 0 || page.app.page != onBuild {
		return
	}
	if page.scrollWait--; page.scrollWait == 0 {
		page.scroll.ScrollBy(toTheEnd)
	}
}

// doing says what the agent is at.
func (app *app) doing(working *working) string {
	seconds := int(app.now().Sub(working.started).Seconds())
	if len(working.waiting) > 0 {
		return fmt.Sprintf("Waiting for you… %d s", seconds)
	}
	if working.doing != "" {
		return fmt.Sprintf("%s… %d s", cut(working.doing, 90), seconds)
	}
	return fmt.Sprintf("Thinking… %d s", seconds)
}

func (page *buildPage) showProgress() {
	if page.app.page != onBuild || page.progress == nil || !page.running() {
		return
	}
	if now := page.app.doing(page.app.at(page.iteration)); page.progress.Label != now {
		page.progress.Label = now
		page.app.relayout()
	}
}

// running says the build on show is under way.
func (page *buildPage) running() bool {
	return page.app.building(page.iteration)
}

func (page *buildPage) rebuild() {
	app, theme := page.app, page.app.palette
	if app.page != onBuild {
		return
	}
	offset := page.scroll.Offset()
	for _, each := range []*widget.Container{page.header, page.cards, page.footer} {
		each.RemoveChildren()
	}
	page.progress = nil
	made := app.build(page.iteration)
	mode := app.mode()
	if made != nil {
		mode = made.Mode
	}
	page.modes.Show(mode)
	page.header.AddChild(app.wrapped(app.large, app.board.ScopeName(page.iteration), theme.Strong, &page.bar), page.modes.Container())
	for _, each := range agent.Modes {
		if each.ID == mode {
			page.header.AddChild(app.wrapped(app.kit, each.Name+": "+each.Says, theme.Dim, &page.bar))
		}
	}
	if made == nil {
		page.makeBeginning()
		return
	}
	where := "Built in the application's folder, " + shortPath(made.Folder)
	if made.Removed {
		where = "Built in a copy, which is merged and removed"
	} else if made.Tree != "" {
		where = "Built in a copy, " + shortPath(made.Tree) + ", on the branch " + made.Branch
	}
	page.header.AddChild(app.wrapped(app.kit, where, theme.Dim, &page.bar))
	page.addLog(made)
	if working := app.at(page.iteration); working != nil {
		if waiting := working.waiting; len(waiting) > 0 {
			page.addAsked(waiting[0], len(waiting)-1)
		}
	} else if left := app.left(made); left != nil {
		page.addAsked(left, 0)
	}
	page.scroll.ScrollBy(offset - page.scroll.Offset())
	page.makeFooter(made)
}

// box is a card with an edge in a colour.
func (page *buildPage) box(edge color.Color) *widget.Container {
	app := page.app
	made := app.column(8, app.kit.Insets(20, 12, 12, 12))
	app.kit.Background(made, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(app.palette.Raised, edge, int(cardRadius*scale), int(5*scale))
	})
	page.cards.AddChild(made)
	return made
}

// makeBeginning is what is chosen before a build begins.
func (page *buildPage) makeBeginning() {
	app, theme := page.app, page.app.palette
	box := page.box(theme.Accent)
	say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
	if problem := app.canBuild(page.iteration); problem != "" {
		say(problem+".", theme.Text)
		box.AddChild(app.flow(&page.inside, app.button("The plan", "", theme.Button, theme.Text, func() { app.showScope(page.iteration) })))
		return
	}
	if app.project.Folder == "" {
		say("Choose where the app's code is, or a folder for a new app. That is where it is built.", theme.Text)
		box.AddChild(app.flow(&page.inside, app.folderButtons()...))
		return
	}
	if page.state.Head == "" {
		say("The app's folder has no git history yet. A build needs one, so that what it changes can be seen and taken back.", theme.Text)
		box.AddChild(app.flow(&page.inside, app.button("Begin a git history there…", shortPath(app.project.Folder), theme.Accent, theme.OnKind, page.found)))
		return
	}
	say("The agent does the steps of the plan. It asks when something comes up that the plan doesn't settle, whatever the mode. Nothing is committed.", theme.Text)
	say("Where it is built", theme.Dim)
	box.AddChild(page.places.Container())
	copied := page.places.Value() == inCopy
	if copied {
		say("In a new folder beside the app's own, on a branch of its own, from the last commit. Your files aren't touched.", theme.Dim)
		if count := page.state.Uncommitted; count > 0 {
			say(sentence(counted(count, "file"))+" in the app's folder not committed: the copy is without that work. Commit it first if the build needs it.", theme.Risk)
		}
	} else {
		say("In "+shortPath(app.project.Folder)+", on "+page.branchName()+", among your own files.", theme.Dim)
		if count := page.state.Uncommitted; count > 0 {
			say(sentence(counted(count, "file"))+" not committed there: what the agent changes in them can't be told from yours, or taken back alone.", theme.Risk)
		}
	}
	say("With the account in "+shortPath(app.agent().Folder())+". Its Claude Code settings apply, and those in the app's folder, as in a terminal.", theme.Dim)
	box.AddChild(app.flow(&page.inside,
		app.button("Build it", "", theme.Accent, theme.OnKind, func() { app.startBuild(page.iteration, copied) }),
		app.kit.FlatButton("The plan", "", func() { app.showScope(page.iteration) }),
		app.kit.FlatButton("Another account…", "The project's settings (Ctrl+,)", func() { app.show(onSettings) }),
	))
}

func (page *buildPage) branchName() string {
	if page.state.Branch == "" {
		return "no branch"
	}
	return "the branch " + page.state.Branch
}

// found begins a git history in the app's folder, once the user says so.
func (page *buildPage) found() {
	app := page.app
	app.window.Ask(widgets.Question{
		Title: "Begin a git history?", Yes: "Begin", No: "Not now",
		Text: "In " + shortPath(app.project.Folder) + ", with a first commit that is empty. The files there, if any, are left for you to commit.",
	}, func() {
		if err := build.Found(app.project.Folder); err != nil {
			app.window.Notices.Notify(sentence(err.Error()))
		}
		page.look()
		app.refresh()
	})
}

// addLog shows the log. What was only read or looked for is told on one
// line; the rest can be opened.
func (page *buildPage) addLog(made *build.Build) {
	app, theme := page.app, page.app.palette
	log := made.Log
	if over := len(log) - entriesShown; over > 0 {
		page.cards.AddChild(app.wrapped(app.kit, sentence(counted(over, "earlier step"))+" not shown.", theme.Dim, &page.width))
		log = log[over:]
	}
	for _, each := range log {
		switch each.Kind {
		case build.Says:
			box := page.box(theme.Raised)
			box.AddChild(app.markdown(each.Text, &page.inside)...)
			app.copies(box, func() string { return each.Text })
		case build.You:
			said := app.readable(app.kit, "You: "+each.Text, theme.Accent, &page.width)
			app.copies(said, func() string { return each.Text })
			page.cards.AddChild(said)
		case build.Problem:
			page.cards.AddChild(app.wrapped(app.kit, each.Text, theme.Risk, &page.width))
		case build.Did:
			label, ink := "·  "+cut(each.Text, 110), theme.Dim
			if each.Failed {
				label, ink = "×  "+cut(each.Text, 100)+": failed", theme.Risk
			}
			if each.Passed {
				label += passedSays
			}
			page.cards.AddChild(app.flow(&page.width, app.wrapped(app.kit, label, ink, &slot{width: max(0, page.width.width-int(90*app.kit.Factor()))}),
				app.kit.FlatButton("Show", "All of it, and how it went", func() { page.showEntry(each) })))
		}
	}
}

func (page *buildPage) showEntry(entry build.Entry) { page.app.reader.open(page.app.entryText(entry)) }

// entryText is all of something done, and how it went.
func (app *app) entryText(entry build.Entry) read {
	text := entry.Detail
	if entry.Passed {
		text += "\n\nThe app allowed it without asking you, as it only reads. That can be changed in Settings."
	}
	if entry.Result != "" {
		text += "\n\nHOW IT WENT\n\n" + entry.Result
	}
	return read{title: cut(entry.Text, 120), text: spaced(text)}
}

// spaced is a text with its tabs as spaces, which the reader has no width
// for.
func spaced(text string) string { return strings.ReplaceAll(text, "\t", "    ") }

// addAsked shows what the agent waits for.
func (page *buildPage) addAsked(asked *waiting, more int) {
	app, theme := page.app, page.app.palette
	edge := theme.Note
	if asked.questions != nil {
		edge = theme.Question
	}
	box := page.box(edge)
	say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
	if more > 0 {
		defer say(sentence(counted(more, "more thing"))+" asked after this.", theme.Dim)
	}
	if asked.permission != nil {
		page.addPermission(box, asked)
		return
	}
	question := asked.questions.List[len(asked.answers)]
	lead := "The agent asks you to decide"
	if count := len(asked.questions.List); count > 1 {
		lead += fmt.Sprintf(" · %d of %d", len(asked.answers)+1, count)
	}
	say(lead, theme.Question)
	say(question.Text, theme.Strong)
	var buttons []widget.PreferredSizeLocateableWidget
	for _, option := range question.Options {
		if option.Says != "" {
			say(option.Label+": "+option.Says, theme.Text)
		}
		label, fill, ink := option.Label, color.Color(mix(theme.Question, theme.Raised, 0.18)), color.Color(theme.Text)
		run := func() { app.answerNext(asked, option.Label) }
		if question.Several {
			if asked.picked[option.Label] {
				label, fill, ink = "✓ "+label, theme.Question, theme.OnKind
			}
			run = func() {
				asked.picked[option.Label] = !asked.picked[option.Label]
				app.refresh()
			}
		}
		buttons = append(buttons, app.button(label, option.Says, fill, ink, run))
	}
	if question.Several {
		buttons = append(buttons, app.button("Answer with these", "", theme.Question, theme.OnKind, func() {
			app.answerNext(asked, asked.chosen(question))
		}))
	}
	box.AddChild(app.flow(&page.inside, buttons...))
	say("Or write your own answer below. It goes into the plan and the decision log.", theme.Dim)
}

func (page *buildPage) addPermission(box *widget.Container, asked *waiting) {
	app, theme, permission := page.app, page.app.palette, asked.permission
	say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
	say("The agent asks to do this", theme.Note)
	say(cut(permission.Short, 200), theme.Strong)
	if why := app.limitedBy(asked); why != "" {
		say(why, theme.Risk)
	}
	detail, whole := spaced(permission.Detail), true
	if lines := strings.Split(detail, "\n"); len(lines) > detailLines {
		detail, whole = strings.Join(lines[:detailLines], "\n"), false
	}
	face := app.kit.MonoFace()
	box.AddChild(app.hold(widget.NewText(widget.TextOpts.Text(detail, face, theme.Text)), face, &page.inside))
	buttons := []widget.PreferredSizeLocateableWidget{
		app.button("Allow", "This once", theme.Requirement, theme.OnKind, func() { app.allow(asked, false) }),
	}
	if len(permission.Lasting) > 0 {
		say("Allow from now on covers, until this turn ends: "+strings.Join(permission.Lasting, " · "), theme.Dim)
		buttons = append(buttons, app.button("Allow from now on", "Until the agent ends this turn", theme.Button, theme.Text, func() { app.allow(asked, true) }))
	}
	if made := app.build(page.iteration); permission.Edits && made.Mode == agent.Manual {
		buttons = append(buttons, app.button("Allow, and accept edits", "Changes the mode to Accept edits", theme.Button, theme.Text, func() {
			app.allow(asked, false)
			app.setMode(made, agent.AcceptEdits)
		}))
	}
	buttons = append(buttons, app.button("No", "With what is written below as the reason, if anything is", theme.Button, theme.Text, func() { page.refuse(asked) }))
	if !whole {
		say("There is more of it.", theme.Risk)
		buttons = append(buttons, app.kit.FlatButton("Show all of it", "", func() {
			app.reader.open(read{title: cut(permission.Short, 120), text: spaced(permission.Detail)})
		}))
	}
	box.AddChild(app.flow(&page.inside, buttons...))
}

func (page *buildPage) refuse(asked *waiting) {
	why := strings.TrimSpace(page.editor.GetText())
	page.editor.SetText("")
	page.app.refuse(asked, why)
}

// submit takes what was written: an answer, a no with its reason, or what is
// said once the agent has ended.
func (page *buildPage) submit() {
	app, text := page.app, strings.TrimSpace(page.editor.GetText())
	made := app.build(page.iteration)
	if text == "" || made == nil {
		return
	}
	working := app.at(page.iteration)
	if left := app.left(made); left != nil {
		page.editor.SetText("")
		app.answerNext(left, text)
		return
	}
	if working == nil {
		if app.goOn(made, text) {
			page.editor.SetText("")
		}
		return
	}
	if len(working.waiting) == 0 {
		app.window.Notices.Notify("The agent is working: stop it to say something, or wait until it ends")
		return
	}
	first := working.waiting[0]
	if first.permission != nil {
		page.refuse(first)
		return
	}
	page.editor.SetText("")
	app.answerNext(first, text)
}

// makeFooter is how it goes, and what can be done.
func (page *buildPage) makeFooter(made *build.Build) {
	app, theme := page.app, page.app.palette
	var buttons []widget.PreferredSizeLocateableWidget
	if working := app.at(page.iteration); working != nil {
		holder := app.wrapped(app.kit, app.doing(working), theme.Dim, &page.bar)
		page.progress, _ = holder.Children()[0].(*widget.Text)
		page.footer.AddChild(holder)
		if waiting := working.waiting; len(waiting) > 0 {
			page.footer.AddChild(page.editor)
			label := "Answer with this"
			if waiting[0].permission != nil {
				label = "Say no, with this reason"
			}
			buttons = append(buttons, app.button(label, "Enter", theme.Accent, theme.OnKind, page.submit))
		}
		buttons = append(buttons, app.button("Stop", "What is done stays, to go on from", theme.Button, theme.Text, func() {
			app.stopBuild(made.Iteration, "You stopped it")
			page.look()
			app.refresh()
		}))
		page.footer.AddChild(app.flow(&page.bar, buttons...))
		return
	}
	if page.problem != "" {
		page.footer.AddChild(app.wrapped(app.kit, page.problem, theme.Risk, &page.bar))
	}
	if made.Removed {
		buttons := []widget.PreferredSizeLocateableWidget{
			app.button(app.reviewLabel(made), "Ctrl+8", theme.Button, theme.Text, func() { app.showReview(made.Iteration) }),
			app.button(app.keepLabel(made), "Ctrl+9", theme.Button, theme.Text, func() { app.showKeep(made.Iteration) }),
		}
		if made.Readable() {
			buttons = append(buttons, app.button("What changed", "Every line", theme.Button, theme.Text, func() { app.showChanges(made) }))
		}
		page.footer.AddChild(app.flow(&page.bar, buttons...))
		return
	}
	page.footer.AddChild(page.editor)
	send, tip := "Send", "Enter. The agent goes on, with this"
	if app.left(made) != nil {
		send, tip = "Answer with this", "Enter. The agent goes on once all is answered"
	}
	buttons = append(buttons, app.button(send, tip, theme.Accent, theme.OnKind, page.submit))
	if !made.Ended {
		buttons = append(buttons, app.button("Go on", "From where it stopped", theme.Accent, theme.OnKind, func() { app.goOn(made, "") }))
	}
	fill, ink := color.Color(theme.Button), color.Color(theme.Text)
	if made.Ended && !app.approved(made) {
		fill, ink = theme.Requirement, theme.OnKind
	}
	buttons = append(buttons, app.button(app.reviewLabel(made), "What was decided in the work without you (Ctrl+8)", fill, ink, func() { app.showReview(made.Iteration) }))
	if len(page.changes) > 0 {
		buttons = append(buttons, app.button("What changed · "+counted(len(page.changes), "file"), "", theme.Button, theme.Text, func() { app.showChanges(made) }))
	}
	buttons = append(buttons, app.kit.FlatButton("The plan", "", func() { app.showScope(page.iteration) }),
		app.kit.FlatButton("Throw it away…", "", func() { page.discard(made) }))
	if made.Settling() {
		buttons = append(buttons, app.kit.FlatButton("Undo bringing them together…", "", func() { app.unsettle(made) }))
	}
	page.footer.AddChild(app.flow(&page.bar, buttons...))
}

// discard forgets a build, and removes its copy, once the user says so.
func (page *buildPage) discard(made *build.Build) {
	app := page.app
	text := "The folder " + shortPath(made.Tree) + " and the branch " + made.Branch + " are removed, with everything in them, committed or not. It can't be undone. Your own folder isn't touched."
	if made.Tree == "" {
		text = "Only the log goes. What was changed in " + shortPath(made.Folder) + " stays there: take it back with git if you don't want it."
	}
	app.window.Ask(widgets.Question{Title: "Throw this build away?", Text: text + "\n\nWhat you answered on the way stays in the plan. The review goes.", Yes: "Throw it away", No: "Keep it", Risky: true}, func() {
		if page.running() || app.keeping.doing != nil || app.checking(made.Iteration) {
			app.window.Notices.Notify("The agent is at work on it: stop it first")
			return
		}
		if err := made.Discard(); err != nil {
			app.window.Notices.Notify(sentence(err.Error()))
			return
		}
		app.project.Builds = slices.DeleteFunc(app.project.Builds, func(each *build.Build) bool { return each == made })
		app.board.Remove(func(each *part.Part) bool { return each.Scope == part.Review(made.Iteration) })
		app.steps.Clear() // its steps would bring the review back
		page.look()
		app.refresh()
	})
}
