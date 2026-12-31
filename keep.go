package main

import (
	"errors"
	"fmt"
	"image/color"
	"slices"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/project"
	"github.com/wolfgarnet/norocks/prompt"
)

const (
	// filesShown and commitsShown are how many of them a list shows.
	filesShown   = 60
	commitsShown = 6
	// gitCloseWait is how long closing waits for git to end what it is at.
	gitCloseWait = 10 * time.Second
)

// keepPage is accepted work being kept: committed, merged and pushed, each
// when the user says so, and what comes next.
type keepPage struct {
	app       *app
	container *widget.Container
	cards     *widget.Container
	scroll    *widgets.Scroll
	message   *editor.Editor

	iteration string
	// stand is how far the work is kept, and places where it can be pushed,
	// as last looked at.
	stand  build.Stand
	places []build.Destination
	// problem is why that isn't known, and trouble what went wrong last.
	problem string
	trouble string
	// conflict are the files both sides changed, when a merge was refused
	// for them.
	conflict []string
	// left are the files left out of the commit, and noSpec leaves out the
	// spec.
	left   map[string]bool
	noSpec bool
	// doing is git at work; nil for not.
	doing *doing

	width  slot
	inside slot
}

// doing is something git does meanwhile, and what follows.
type doing struct {
	what string
	done chan error
	then func(err error)
}

func newKeepPage(app *app) *keepPage {
	page := &keepPage{app: app, left: map[string]bool{}}
	page.cards = app.column(12, app.kit.Insets(32, 32, 20, 20))
	page.scroll = app.kit.Scroll(page.cards)
	page.message = app.editor(app.editorOptions("What the commit says: a line on what it does, then more if needed"))
	page.container = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
	)))
	page.container.AddChild(page.scroll)
	return page
}

func (page *keepPage) reset() {
	page.iteration, page.stand, page.places, page.problem, page.trouble, page.conflict = "", build.Stand{}, nil, "", "", nil
	page.message.SetText("")
}

// kept says an iteration's work is where it is to be: merged, or committed
// in the application's own folder.
func kept(made *build.Build) bool {
	return made != nil && (!made.Merged.IsZero() || made.Tree == "" && !made.Committed.IsZero())
}

// keepLabel says how far that is.
func (app *app) keepLabel(made *build.Build) string {
	if kept(made) {
		return "✓ Kept"
	}
	return "Keep it"
}

// showKeep shows how an iteration's work is kept, or for none that of the
// build last on show.
func (app *app) showKeep(id string) {
	page := app.keeping
	for _, each := range []string{page.iteration, app.works.iteration} {
		if id == "" && app.build(each) != nil {
			id = each
		}
	}
	if builds := app.project.Builds; id == "" && len(builds) > 0 {
		id = builds[len(builds)-1].Iteration
	}
	made := app.build(id)
	if made == nil {
		app.window.Notices.Notify("Nothing is built yet, so there is nothing to keep")
		return
	}
	if page.iteration != id {
		if page.doing != nil {
			app.window.Notices.Notify("Wait: " + page.doing.what)
			return
		}
		page.begin(made)
	}
	app.show(onKeep)
}

// begin sets out the commit of a build's work, for the user to change.
func (page *keepPage) begin(made *build.Build) {
	page.iteration, page.trouble, page.conflict, page.noSpec = made.Iteration, "", nil, page.app.isJob(made.Iteration)
	message := page.app.defaultMessage(made.Iteration)
	if made.Settling() {
		message = "Bring in what changed in " + made.Into + " meanwhile"
	}
	page.message.SetText(message)
	clear(page.left)
	pending, err := made.Pending()
	if made.Removed || err != nil {
		return // told when it is looked at
	}
	for _, each := range pending {
		if agent.Unread(each.Path) || slices.Contains(made.Mine, each.Path) {
			page.left[each.Path] = true
		}
	}
}

// defaultMessage is what a commit says unless the user has it say
// something else: what the iteration is, and its steps.
func (app *app) defaultMessage(id string) string {
	found := app.board.Find(id)
	if found == nil {
		return ""
	}
	message := strings.TrimRight(strings.Join(strings.Fields(found.Title), " "), ".") + "\n"
	for _, each := range app.board.In(id).Parts {
		if each.Kind == part.Step && each.State == part.Accepted {
			message += "\n- " + strings.Join(strings.Fields(each.Title), " ")
		}
	}
	return strings.TrimSpace(message)
}

// look finds how far the work is kept.
func (page *keepPage) look() {
	app := page.app
	page.stand, page.places, page.problem = build.Stand{}, nil, ""
	made := app.build(page.iteration)
	if made == nil || page.doing != nil {
		return
	}
	stand, err := made.Stand()
	if err != nil {
		page.problem = sentence(err.Error())
		return
	}
	page.stand = stand
	if stand.Merged && made.Merged.IsZero() {
		made.Merged = app.now() // done outside the app
	}
	branch := stand.Into
	if made.Tree != "" && !stand.Merged {
		branch = made.Branch
	}
	if branch == "" || made.Tree != "" && len(stand.Commits) == 0 && !stand.Merged {
		return
	}
	if page.places, err = build.Destinations(made.Source, branch); err != nil {
		page.problem = sentence(err.Error())
	}
}

// run has git do something beside the window, and goes on when it is done.
func (page *keepPage) run(what string, work func() error, then func(err error)) {
	page.trouble, page.conflict = "", nil
	page.doing = &doing{what: what, done: make(chan error, 1), then: then}
	done := page.doing.done
	go func() { done <- work() }()
	page.app.refresh()
}

func (page *keepPage) poll() {
	if page.doing == nil {
		return
	}
	select {
	case err := <-page.doing.done:
		page.end(err)
		page.app.refresh()
	default:
	}
}

func (page *keepPage) end(err error) {
	then := page.doing.then
	page.doing = nil
	if err != nil {
		page.trouble = sentence(err.Error())
	}
	then(err)
	page.look()
}

// close waits for git, so what it did is known the next time.
func (page *keepPage) close() {
	if page.doing == nil {
		return
	}
	select {
	case err := <-page.doing.done:
		page.end(err)
	case <-time.After(gitCloseWait):
	}
}

// chosen are the files a commit would take, the spec apart from them unless
// it is left out.
func (page *keepPage) chosen(pending []build.Change) []build.Change {
	spec := page.app.specPath()
	return slices.DeleteFunc(slices.Clone(pending), func(each build.Change) bool {
		return page.left[each.Path] || !page.noSpec && each.Path == spec
	})
}

// commit commits what is chosen, the spec written anew among it.
func (page *keepPage) commit() {
	app := page.app
	made := app.build(page.iteration)
	message := strings.TrimSpace(page.message.GetText())
	switch {
	case made == nil || page.doing != nil:
		return
	case message == "":
		app.window.Notices.Notify("Write what the commit says first")
		return
	case !page.free(made):
		return
	}
	app.examine(made.Iteration)
	found := app.seen(made)
	if found.problem != "" {
		app.window.Notices.Notify(found.problem)
		return
	}
	if found.print != made.Kept {
		app.window.Ask(widgets.Question{
			Title: "Commit it as it is now?", Yes: "Commit it", No: "Not yet", Risky: true,
			Text: "The files aren't as they were when you accepted the work. What was changed since hasn't been reviewed.",
		}, func() { page.writeAndCommit(made, message, false) })
		return
	}
	page.writeAndCommit(made, message, false)
}

// free says the work is accepted and nothing is at it, and tells the user
// when not.
func (page *keepPage) free(made *build.Build) bool {
	app := page.app
	problem := ""
	switch {
	case app.demo:
		problem = "The demo keeps nothing"
	case app.building(made.Iteration):
		problem = "The agent is still building: wait until it ends"
	case app.checking(made.Iteration):
		problem = "The work is being checked: wait for it"
	case made.Tree == "" && app.inPlace(made.Iteration):
		problem = workingInPlace
	default:
		// The files are looked at first: what was asked of them may be past.
		app.examine(made.Iteration)
		switch {
		case !app.railsSettled(made):
			problem = railsWait
		case !app.approved(made):
			problem = "Accept the work first, in its review"
		default:
			return true
		}
	}
	app.window.Notices.Notify(problem)
	app.refresh()
	return false
}

func (page *keepPage) writeAndCommit(made *build.Build, message string, replace bool) {
	app := page.app
	path, text := app.specPath(), app.specText()
	if !page.noSpec {
		left := app.project.Written.Sum
		if made.SpecPath == path && made.Spec != "" && made.Tree != "" {
			left = made.Spec
		}
		err := codebase.WriteFile(made.Folder, path, text, left, replace)
		if errors.Is(err, codebase.ErrOthers) {
			app.window.Ask(widgets.Question{
				Title: "Replace the spec that is there?", Yes: "Replace", No: "Keep it", Risky: true,
				Text: path + " isn't as this app left it. What was committed of it before stays in git's history; what wasn't is lost.",
			}, func() { page.writeAndCommit(made, message, true) })
			return
		}
		if err != nil {
			page.trouble = sentence(err.Error())
			app.refresh()
			return
		}
		made.Spec, made.SpecPath = codebase.Sum(text), path
		if made.Tree == "" {
			app.specIsWritten(made)
		}
		app.stillAccepted(made)
	}
	pending, err := made.Pending()
	if err != nil {
		page.trouble = sentence(err.Error())
		app.refresh()
		return
	}
	// Not what has come since the user saw the list.
	seen := page.stand.Pending
	files := slices.DeleteFunc(page.chosen(pending), func(each build.Change) bool {
		return !slices.ContainsFunc(seen, func(before build.Change) bool { return before.Path == each.Path })
	})
	if !page.noSpec {
		for _, each := range pending {
			if each.Path == path {
				files = append(files, each)
			}
		}
	}
	page.run("Committing…", func() error { return made.Commit(files, message) }, func(err error) {
		if err == nil {
			made.Committed = app.now()
			app.window.Notices.Notify("Committed")
		}
	})
}

// stillAccepted has what the app itself wrote into work be no change to what was accepted, or
// checked. The work was looked at right before.
func (app *app) stillAccepted(made *build.Build) {
	print, err := made.Print()
	if err != nil {
		return
	}
	before := app.seen(made).print
	if before == made.Kept {
		made.Kept = print
	}
	if before == made.Checked {
		made.Checked = print
	}
}

// specIsWritten notes that the application's folder has the spec that went
// along with a build.
func (app *app) specIsWritten(made *build.Build) {
	if made.Spec != "" {
		app.project.Written = project.Written{Path: made.SpecPath, Sum: made.Spec, Open: len(app.board.In("").LeftOpen()), When: app.now()}
	}
}

// merge takes the work into the branch it began from, once the user says
// so.
func (page *keepPage) merge() {
	app, into := page.app, page.stand.Into
	made := app.build(page.iteration)
	if made == nil || page.doing != nil || !page.free(made) {
		return
	}
	if app.inPlace("") {
		app.window.Notices.Notify(workingInPlace) // its files would change under it
		return
	}
	app.window.Ask(widgets.Question{
		Title: "Merge into " + into + "?", Yes: "Merge", No: "Not yet",
		Text: bulleted(page.stand.Commits, commitsShown) + "\n\nThe files in " + shortPath(made.Source) + " change with it. If something there is in the way, nothing is changed. Nothing is pushed.",
	}, func() {
		own := ""
		if written := app.project.Written; written.Path != "" && written.Path == made.SpecPath {
			// The spec there is the app's own, unless someone changed it.
			if there, err := codebase.SumOf(made.Source, written.Path); err == nil && there == written.Sum {
				own = written.Path
			}
		}
		page.run("Merging into "+into+"…", func() error { return made.Merge(into, own) }, func(err error) {
			var conflict *build.Conflict
			switch {
			case err == nil:
				made.Merged = app.now()
				app.specIsWritten(made)
				app.window.Notices.Notify("Merged into " + into)
			case errors.As(err, &conflict):
				page.conflict = conflict.Files
			}
		})
	})
}

// settleMerge has the agent bring its work together with what was merged
// meanwhile, in its copy.
func (app *app) settleMerge(made *build.Build, into string) {
	if problem := app.canBuild(made.Iteration); problem != "" {
		app.window.Notices.Notify(problem)
		return
	}
	files, err := made.Take(into)
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	made.Into = into
	app.tell(made, prompt.Settle(into, files), "Bring it together with what changed in "+into+" meanwhile")
	app.showWork(made.Iteration)
}

// unsettle gives a copy back as it was before that, once the user says so.
func (app *app) unsettle(made *build.Build) {
	app.window.Ask(widgets.Question{
		Title: "Undo bringing them together?", Yes: "Undo it", No: "Keep it", Risky: true,
		Text: "The copy goes back to this work as you last committed it. What Claude has done since to fit it with " + made.Into + " is lost.",
	}, func() {
		if app.building(made.Iteration) || app.checking(made.Iteration) || app.keeping.doing != nil {
			app.window.Notices.Notify("The agent is at work on it: stop it first")
			return
		}
		if err := made.Untake(); err != nil {
			app.window.Notices.Notify(sentence(err.Error()))
			return
		}
		made.Checked, made.Approved, made.Kept, made.Ended = "", time.Time{}, "", true
		app.keeping.reset()
		app.lookAt(made.Iteration)
		app.refresh()
	})
}

// showWork shows work under way where it belongs: in the session it was
// asked for in, or as an iteration's build.
func (app *app) showWork(id string) {
	for _, each := range app.project.Answers {
		if each.Job() == id {
			app.openSession(each.ID)
			return
		}
	}
	app.showBuild(id)
}

// removeCopy takes the copy away once its work is merged.
func (page *keepPage) removeCopy() {
	app, into := page.app, page.stand.Into
	made := app.build(page.iteration)
	if made == nil || page.doing != nil {
		return
	}
	app.window.Ask(widgets.Question{
		Title: "Remove the copy?", Yes: "Remove it", No: "Keep it",
		Text: "The folder " + shortPath(made.Tree) + " and the branch " + made.Branch + " go. The work is in " + into + ". Files git is told to ignore go with the folder. If there is anything else not committed in it, it stays.",
	}, func() {
		if app.building(made.Iteration) {
			return
		}
		end := ""
		remove := func() (err error) {
			end, err = made.RemoveCopy(into)
			return err
		}
		page.run("Removing the copy…", remove, func(err error) {
			if err == nil {
				made.Removed, made.Last = true, end
				app.examine(made.Iteration)
			}
		})
	})
}

// push sends a branch, once the user has seen what goes where.
func (page *keepPage) push(to build.Destination) {
	app := page.app
	made := app.build(page.iteration)
	if made == nil || page.doing != nil || !page.free(made) {
		return
	}
	text := "To " + to.Address + ", the branch " + to.Target
	if to.New {
		text += ", which is new there"
	}
	text += ":\n\n" + bulleted(to.Commits, commitsShown) + "\n\nOthers who can read it see it then."
	app.window.Ask(widgets.Question{Title: "Push " + to.Branch + " to " + to.Remote + "?", Yes: "Push", No: "Not yet", Text: text}, func() {
		page.run("Pushing "+to.Branch+" to "+to.Remote+"…", func() error { return build.Push(made.Source, to) }, func(err error) {
			if err == nil {
				app.window.Notices.Notify("Pushed to " + to.Remote)
			}
		})
	})
}

// bulleted is a list, a line each, cut short.
func bulleted(lines []string, most int) string {
	var out []string
	for _, each := range lines[:min(len(lines), most)] {
		out = append(out, "·  "+cut(each, 90))
	}
	if more := len(lines) - most; more > 0 {
		out = append(out, fmt.Sprintf("… and %d more", more))
	}
	return strings.Join(out, "\n")
}

func (page *keepPage) box(edge color.Color, title string) *widget.Container {
	app := page.app
	made := app.column(8, app.kit.Insets(20, 12, 12, 12))
	app.kit.Background(made, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(app.palette.Raised, edge, int(cardRadius*scale), int(5*scale))
	})
	made.AddChild(app.wrapped(app.strong, title, app.palette.Strong, &page.inside))
	page.cards.AddChild(made)
	return made
}

// say puts a text in a card.
func (page *keepPage) say(box *widget.Container, text string, ink color.Color) {
	box.AddChild(page.app.wrapped(page.app.kit, text, ink, &page.inside))
}

func (page *keepPage) rebuild() {
	app, theme := page.app, page.app.palette
	if app.page != onKeep {
		return
	}
	offset := page.scroll.Offset()
	page.cards.RemoveChildren()
	made := app.build(page.iteration)
	page.cards.AddChild(app.wrapped(app.large, app.board.ScopeName(page.iteration), theme.Strong, &page.width))
	switch {
	case made == nil:
		page.cards.AddChild(app.wrapped(app.kit, "The build is gone.", theme.Dim, &page.width))
		return
	case page.doing != nil:
		page.cards.AddChild(app.wrapped(app.kit, page.doing.what, theme.Accent, &page.width))
		return
	case page.problem != "":
		page.cards.AddChild(app.wrapped(app.kit, page.problem, theme.Risk, &page.width))
		return
	}
	if page.trouble != "" && len(page.conflict) == 0 {
		page.say(page.box(theme.Risk, "That didn't work"), page.trouble, theme.Risk)
	}
	if len(page.conflict) > 0 {
		box := page.box(theme.Risk, "Other work changed the same places")
		page.say(box, "It was merged into "+page.stand.Into+" after this began. Nothing was merged or changed now.\n"+bulleted(page.conflict, filesShown), theme.Text)
		page.say(box, "Claude can bring the two together in this work's own copy, and asks you where both can't stand. You see the result before it is merged.", theme.Dim)
		box.AddChild(app.flow(&page.inside, app.button("Have Claude settle it", "Your app's folder isn't touched", theme.Accent, theme.OnKind, func() { app.settleMerge(made, page.stand.Into) })))
	}
	if !app.approved(made) {
		box := page.box(theme.Question, "The work isn't accepted yet")
		page.say(box, "It is kept once you have gone through its review and accepted it.", theme.Text)
		box.AddChild(app.flow(&page.inside, app.button(app.reviewLabel(made), "Ctrl+8", theme.Accent, theme.OnKind, func() { app.showReview(made.Iteration) })))
	} else {
		page.addTick(made)
		page.addCommit(made)
		if made.Tree != "" {
			page.addMerge(made)
		}
		page.addPush()
	}
	if !app.isJob(made.Iteration) {
		page.addNext(made)
	}
	page.scroll.ScrollBy(offset - page.scroll.Offset())
}

func (page *keepPage) addCommit(made *build.Build) {
	app, theme, stand := page.app, page.app.palette, page.stand
	box := page.box(theme.Requirement, "1. Commit")
	if len(stand.Commits) > 0 {
		page.say(box, "✓ Committed since the build began:\n"+bulleted(stand.Commits, commitsShown), theme.Text)
	}
	switch {
	case made.Removed:
		page.say(box, "✓ Committed.", theme.Text)
		return
	case len(stand.Pending) == 0 && !stand.Settling:
		page.say(box, "Every change is committed.", theme.Dim)
		return
	}
	where := "In your own folder"
	if stand.On != "" {
		where += ", on the branch " + stand.On
	}
	if made.Tree != "" {
		where = "In the copy, on the branch " + made.Branch
	}
	if stand.Settling {
		page.say(box, "Brings what changed in "+stand.Into+" meanwhile into the copy, settled as you accepted it.", theme.Text)
	}
	page.say(box, where+". Press a file to leave it out or take it in.", theme.Dim)
	box.AddChild(page.message)

	spec, count := app.specPath(), len(page.chosen(stand.Pending))
	toggle := func(label string, tip string, in bool, run func()) *widget.Button {
		if in {
			return app.button("✓ "+label, tip, mix(theme.Requirement, theme.Raised, 0.22), theme.Text, run)
		}
		return app.button(label, tip, theme.Button, theme.Dim, run)
	}
	files := []widget.PreferredSizeLocateableWidget{toggle("The spec, "+cut(spec, 60), "Written anew, as it is now, with every decision", !page.noSpec, func() {
		page.noSpec = !page.noSpec
		app.refresh()
	})}
	secret, mine, more := 0, 0, 0
	for _, each := range stand.Pending {
		if each.Path == spec && !page.noSpec {
			continue
		}
		if agent.Unread(each.Path) {
			secret++
		}
		if slices.Contains(made.Mine, each.Path) {
			mine++
		}
		if len(files) > filesShown {
			more++
			continue
		}
		files = append(files, toggle(shortEnd(each.Path, 60)+" · "+each.How, each.Path, !page.left[each.Path], func() {
			page.left[each.Path] = !page.left[each.Path]
			app.refresh()
		}))
	}
	box.AddChild(app.flow(&page.inside, files...))
	if more > 0 {
		page.say(box, "… and "+counted(more, "file")+" more, which go along unless they tend to hold secrets or were yours before.", theme.Risk)
	}
	if secret > 0 {
		page.say(box, sentence(counted(secret, "file"))+" of a kind that tends to hold secrets, left out unless you take it in.", theme.Risk)
	}
	if mine > 0 {
		page.say(box, sentence(counted(mine, "file"))+" had changes of yours before the build, left out unless you take it in.", theme.Risk)
	}
	if stand.Outside > 0 {
		page.say(box, sentence(counted(stand.Outside, "file"))+" changed in the copy outside the app's folder. Not among these: commit it in a terminal if it is needed.", theme.Risk)
	}
	label := "Commit " + counted(count, "file")
	if !page.noSpec {
		label += " and the spec"
	}
	var buttons []widget.PreferredSizeLocateableWidget
	if count > 0 || !page.noSpec || stand.Settling {
		buttons = append(buttons, app.button(label, "Nothing is merged or pushed", theme.Requirement, theme.OnKind, page.commit))
	}
	box.AddChild(app.flow(&page.inside, append(buttons,
		app.button("What changed", "Every line", theme.Button, theme.Text, func() { app.showChanges(made) }),
		app.kit.FlatButton("Read the spec", "As it would be written", func() { app.reader.open(readSpec(app.specText())) }),
		page.lookAgain(),
	)...))
}

// shortEnd cuts a path at its beginning: its end says more.
func shortEnd(path string, most int) string {
	if letters := []rune(path); len(letters) > most {
		return "…" + string(letters[len(letters)-most+1:])
	}
	return path
}

func (page *keepPage) lookAgain() *widget.Button {
	return page.app.kit.FlatButton("Look again", "After changing something outside the app", func() {
		page.look()
		page.app.refresh()
	})
}

func (page *keepPage) addMerge(made *build.Build) {
	app, theme, stand := page.app, page.app.palette, page.stand
	box := page.box(theme.Iteration, "2. Merge")
	switch {
	case made.Removed:
		page.say(box, "✓ Merged into "+stand.Into+". The copy is removed.", theme.Text)
		if made.Readable() {
			box.AddChild(app.flow(&page.inside, app.button("What changed", "Every line", theme.Button, theme.Text, func() { app.showChanges(made) })))
		}
	case len(stand.Commits) == 0 || stand.Settling:
		page.say(box, "Commit first.", theme.Dim)
	case stand.Merged:
		page.say(box, "✓ Merged into "+stand.Into+".", theme.Text)
		box.AddChild(app.flow(&page.inside, app.button("Remove the copy…", shortPath(made.Tree), theme.Button, theme.Text, page.removeCopy)))
	case stand.Into == "":
		page.say(box, "The app's folder is on no branch, so there is none to merge into. Switch to one in a terminal, then look again.", theme.Risk)
		box.AddChild(app.flow(&page.inside, page.lookAgain()))
	case stand.On != stand.Into:
		on := stand.On
		if on == "" {
			on = "no branch"
		}
		page.say(box, "The work is for "+stand.Into+", and the app's folder is on "+on+" now. Switch it back in a terminal, then look again.", theme.Risk)
		box.AddChild(app.flow(&page.inside, page.lookAgain()))
	default:
		page.say(box, "Takes the work into "+stand.Into+", in "+shortPath(made.Source)+".", theme.Text)
		if count := len(stand.Pending); count > 0 {
			page.say(box, sentence(counted(count, "file"))+" not committed in the copy: not part of it.", theme.Note)
		}
		box.AddChild(app.flow(&page.inside, app.button("Merge into "+stand.Into+"…", "", theme.Iteration, theme.OnKind, page.merge)))
	}
}

func (page *keepPage) addPush() {
	app, theme := page.app, page.app.palette
	number := "3"
	if made := app.build(page.iteration); made.Tree == "" {
		number = "2"
	}
	box := page.box(theme.Decision, number+". Push")
	if len(page.places) == 0 {
		text := "Commit first."
		if len(page.stand.Commits) > 0 || page.stand.Merged {
			text = "The repository has no remote to push to."
		}
		page.say(box, text, theme.Dim)
		return
	}
	for _, each := range page.places {
		if len(each.Commits) == 0 && !each.New {
			page.say(box, "✓ "+each.Remote+" has "+each.Branch+" as it is, as far as is known here.", theme.Text)
			continue
		}
		page.say(box, sentence(counted(len(each.Commits), "commit"))+" of "+each.Branch+" not at "+each.Remote+", "+each.Address, theme.Text)
		box.AddChild(app.flow(&page.inside, app.button("Push "+cut(each.Branch, 40)+" to "+each.Remote+"…", "Shows what goes first", theme.Button, theme.Text, func() { page.push(each) })))
	}
}

// addNext is the iteration after this one.
func (page *keepPage) addNext(made *build.Build) {
	app, theme := page.app, page.app.palette
	var next *part.Part
	for _, each := range app.board.Iterations() {
		if each.ID != made.Iteration && each.State == part.Accepted && !kept(app.build(each.ID)) {
			next = each
			break
		}
	}
	box := page.box(theme.Accent, "What next")
	fill, ink := color.Color(theme.Button), color.Color(theme.Text)
	if kept(made) {
		fill, ink = theme.Accent, theme.OnKind
	} else {
		page.say(box, "What comes next is planned from the code in the app's folder, so keep this work first if it rests on it.", theme.Dim)
	}
	if next == nil {
		page.say(box, "No other iteration waits to be built.", theme.Text)
		box.AddChild(app.flow(&page.inside, app.button("The iterations", "Ctrl+6", fill, ink, func() { app.showScope(part.Listed) })))
		return
	}
	page.say(box, app.board.ScopeName(next.ID), theme.Text)
	box.AddChild(app.flow(&page.inside, app.button(app.planLabel(next.ID), "", fill, ink, func() { app.showScope(next.ID) })))
}
