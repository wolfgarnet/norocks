package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/build"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/prompt"
)

// checkLimit is how much of the changes goes with a check, in bytes.
const checkLimit = 150_000

// foundByApp marks the parts the app itself brings to a review.
const foundByApp = "The app found it in the files"

// check is what a check under way was given.
type check struct {
	print  string
	unseen []string
	// parts are those that need no agent: the builder's report, and the
	// libraries no one spoke of.
	parts []part.Part
}

// work is what a build came to, as last looked at.
type work struct {
	build     *build.Build
	print     string
	changes   []build.Change
	libraries []string
	problem   string
}

// examine looks at an iteration's work as it is on disk.
func (app *app) examine(id string) {
	made := app.build(id)
	found := work{build: made}
	defer func() { app.examined[id] = found }()
	if made == nil || made.Removed {
		return
	}
	var err error
	if found.print, err = made.Print(); err == nil {
		found.changes, err = made.Changes()
	}
	if err == nil {
		found.libraries, err = made.Libraries()
	}
	if err != nil {
		found.problem = sentence(err.Error())
	}
}

// seen is an iteration's work as it was last looked at.
func (app *app) seen(made *build.Build) work {
	if found := app.examined[made.Iteration]; found.build == made {
		return found
	}
	return work{}
}

// checking says an iteration's work is being checked.
func (app *app) checking(id string) bool {
	return app.asking != nil && app.asking.scope == part.Review(id)
}

// checked says the check saw the work as it was when last looked at.
func (app *app) checked(made *build.Build) bool {
	return made.Checked != "" && app.seen(made).print == made.Checked
}

// approved says the work was accepted, and nothing in its review was opened
// since.
func (app *app) approved(made *build.Build) bool {
	return !made.Approved.IsZero() && len(app.board.In(part.Review(made.Iteration)).LeftOpen()) == 0
}

// showReview shows the review of an iteration's work, or for none that of
// the build last on show.
func (app *app) showReview(id string) {
	if id == "" {
		id = app.works.iteration
		if builds := app.project.Builds; app.build(id) == nil && len(builds) > 0 {
			id = builds[len(builds)-1].Iteration
		}
	}
	if app.build(id) == nil {
		app.window.Notices.Notify("Nothing is built yet, so there is nothing to review")
		return
	}
	app.examine(id)
	app.showScope(part.Review(id))
}

// toCarryOut are the parts of a review the builder is to be told of. Those
// it was told of and that a check still finds are told again.
func (app *app) toCarryOut(made *build.Build) []*part.Part {
	return app.board.ToCarryOut(part.Review(made.Iteration), app.checked(made))
}

// sendReview is what sending means in a review: back to the builder with
// what is to be different, else another check.
func (app *app) sendReview(id string) {
	made := app.build(id)
	switch {
	case made == nil:
		app.window.Notices.Notify("The build is gone")
	case app.demo:
		app.window.Notices.Notify("The demo builds nothing")
	case made.Removed || app.keeping.doing != nil:
		app.window.Notices.Notify("The work is being kept, or is merged and its copy removed")
	case app.building(id):
		app.window.Notices.Notify("The agent is still building: wait until it ends")
	case len(app.toCarryOut(made)) > 0:
		app.sendBack(made)
	default:
		app.startCheck(made)
	}
}

// building says an iteration's build is under way.
func (app *app) building(id string) bool {
	return app.at(id) != nil
}

// startCheck has the work compared with what was approved, by a run that
// can only read and isn't told what the builder says.
func (app *app) startCheck(made *build.Build) {
	scope := part.Review(made.Iteration)
	app.failure, app.failedIn = "", scope
	app.examine(made.Iteration)
	show := func() {
		if app.page == onSession || app.isJob(made.Iteration) {
			app.refresh()
			return
		}
		app.showScope(scope)
	}
	fail := func(reason string) {
		app.failure = reason
		show()
	}
	found := app.seen(made)
	if found.problem != "" {
		fail(found.problem)
		return
	}
	shown, unseen, err := made.Show(checkLimit, agent.Unread)
	if err != nil {
		fail(sentence(err.Error()))
		return
	}
	given := &check{print: found.print, unseen: unseen}
	if last := made.LastSaid(); made.Ended && last != "" {
		given.parts = prompt.Report(last)
	}
	fresh := app.unspoken(made.Iteration, found.libraries)
	for _, name := range fresh {
		given.parts = append(given.parts, part.Part{Kind: part.Decision, Title: "The app uses the library " + name, Body: "The files name it now, and didn't before.", Source: foundByApp})
	}
	request := prompt.Check(app.toldIn(scope), made.Iteration, prompt.Work{Changes: shown, Unseen: unseen, Libraries: fresh})
	started, err := app.start(request, app.goesFor(made.Iteration).Materials)
	if err != nil {
		fail(sentence(err.Error()))
		return
	}
	started.scope, started.check = scope, given
	app.keepsFor(started, scope, request.Folder)
	app.asking = started
	show()
}

// unspoken are the libraries that nothing settled in the spec, the plan or
// the review names.
func (app *app) unspoken(id string, libraries []string) []string {
	var spoken strings.Builder
	for _, each := range app.board.Parts {
		mine := each.Scope == "" || each.Scope == part.Listed || each.Scope == id
		if mine && each.Settled() && each.Stands() || each.Scope == part.Review(id) && each.Source == foundByApp {
			spoken.WriteString(strings.ToLower(strings.Join(append([]string{each.Title, each.Body, each.Outcome}, each.Concluded...), "\n")) + "\n")
		}
	}
	return slices.DeleteFunc(slices.Clone(libraries), func(name string) bool {
		name = strings.ToLower(name)
		return names(spoken.String(), name) || names(spoken.String(), shortName(name))
	})
}

// shortName is what a library is called: the end of its path, without the
// version.
func shortName(name string) string {
	pieces := strings.Split(name, "/")
	last := pieces[len(pieces)-1]
	if len(pieces) > 1 && len(last) > 1 && last[0] == 'v' && strings.Trim(last[1:], "0123456789") == "" {
		last = pieces[len(pieces)-2]
	}
	return last
}

// names says a text has a name in it as a word of its own.
func names(text string, name string) bool {
	inWord := func(letter byte) bool {
		return letter >= 'a' && letter <= 'z' || letter >= '0' && letter <= '9' || strings.IndexByte("-_/@", letter) >= 0
	}
	for from := 0; ; {
		at := strings.Index(text[from:], name)
		if at < 0 {
			return false
		}
		start, end := from+at, from+at+len(name)
		if (start == 0 || !inWord(text[start-1])) && (end == len(text) || !inWord(text[end])) {
			return true
		}
		from = start + 1
	}
}

// finishCheck takes what a check found, with what needed none.
func (app *app) finishCheck(id string, given *check, reply prompt.Reply) {
	made, scope := app.build(id), part.Review(id)
	if made == nil {
		app.window.Notices.Notify("The build is gone")
		app.refresh()
		return
	}
	// What the builder said last time was about the work as it was. What was
	// settled of it stays.
	app.board.Remove(func(each *part.Part) bool {
		return each.Scope == scope && each.Source == prompt.Reported && (each.Kind == part.Note || each.State == part.Open)
	})
	made.Checked, made.Unseen = given.print, given.unseen
	app.examine(id) // it may have changed meanwhile
	reply.Parts = append(slices.Clone(given.parts), reply.Parts...)
	app.receive(reply, scope)
}

// sendBack has the builder go on with what is to be different.
func (app *app) sendBack(made *build.Build) {
	scope, parts := part.Review(made.Iteration), app.toCarryOut(made)
	if !app.goOn(made, prompt.SendBack(parts)) {
		return
	}
	app.board.Told(scope)
	made.Checked = ""
	// The agent has it now: it can't be undone.
	app.steps.Clear()
	if app.page == onSession {
		app.refresh()
		return
	}
	app.showBuild(made.Iteration)
}

// approve accepts the work, once all found in it is settled. What speaks
// against it otherwise is told, and the user decides. Then says what follows,
// nil for nothing.
func (app *app) approve(made *build.Build, then func()) {
	id := made.Iteration
	if made.Removed || app.keeping.doing != nil {
		return
	}
	app.examine(id)
	review := app.board.In(part.Review(id))
	switch open := len(review.LeftOpen()); {
	case app.building(id):
		app.window.Notices.Notify("The agent is still building: wait until it ends")
		return
	case app.checking(id):
		app.window.Notices.Notify("The reply is still on its way")
		return
	case app.seen(made).problem != "":
		app.window.Notices.Notify(app.seen(made).problem)
		return
	case open > 0:
		app.window.Notices.Notify("Settle the rest first: " + counted(open, "part") + " open")
		app.refresh()
		return
	case len(app.toCarryOut(made)) > 0:
		app.window.Notices.Notify("What you want different isn't in the work yet: send it back first")
		app.refresh()
		return
	}
	var against []string
	if !app.checked(made) {
		against = append(against, "The work as it is now hasn't been checked for decisions you didn't approve.")
	} else if len(made.Unseen) > 0 {
		against = append(against, "The check wasn't given the changes in "+counted(len(made.Unseen), "file")+": see the list beside the parts.")
	}
	if !made.Ended {
		against = append(against, "The agent was stopped before it ended its work.")
	}
	for _, each := range made.Checks() {
		if each.Failed {
			against = append(against, "This failed the last time the agent ran it: "+cut(each.Command, 80))
		}
	}
	print := app.seen(made).print
	accept := func() {
		made.Approved, made.Kept = app.now(), print
		app.refresh()
		if then != nil {
			then()
		}
	}
	if len(against) == 0 {
		accept()
		return
	}
	app.window.Ask(widgets.Question{Title: "Accept the work anyway?", Text: strings.Join(against, "\n\n"), Yes: "Accept it", No: "Not yet", Risky: true}, accept)
}

// reviewLabel says how far the review of an iteration's work is.
func (app *app) reviewLabel(made *build.Build) string {
	review := app.board.In(part.Review(made.Iteration))
	switch open := len(review.LeftOpen()); {
	case app.checking(made.Iteration):
		return "The review · checking…"
	case app.approved(made):
		return "✓ Accepted"
	case open > 0:
		return "The review · " + counted(open, "part") + " open"
	case made.Checked == "":
		return "Review it…"
	}
	return "The review"
}

// makeReviewHeading says how the work stands, and what can be done with it.
func (page *specifyPage) makeReviewHeading(id string) {
	app, theme := page.app, page.app.palette
	made := app.build(id)
	if made == nil {
		return
	}
	buttons := []widget.PreferredSizeLocateableWidget{}
	switch {
	case app.approved(made):
		page.heading.AddChild(app.wrapped(app.kit, "✓ You accepted the work on "+made.Approved.Local().Format(time.DateOnly)+".", theme.Requirement, &page.bar))
		if app.seen(made).build == made && app.seen(made).print != made.Kept && !made.Removed && made.Committed.IsZero() {
			page.heading.AddChild(app.wrapped(app.kit, "The files have changed since.", theme.Risk, &page.bar))
		}
		buttons = append(buttons, app.button(app.keepLabel(made), "Commit, merge and push, each when you say so (Ctrl+9)", theme.Requirement, theme.OnKind, func() { app.showKeep(id) }))
		if made.Removed {
			break
		}
		buttons = append(buttons, app.kit.FlatButton("Take it back", "The work is not accepted then", func() {
			made.Approved, made.Kept = time.Time{}, ""
			app.refresh()
		}))
	case app.building(id):
		page.heading.AddChild(app.wrapped(app.kit, "The agent is at work on it.", theme.Note, &page.bar))
	case !app.checking(id) && made.Checked != "" && !app.checked(made):
		page.heading.AddChild(app.wrapped(app.kit, "The files have changed since the check.", theme.Risk, &page.bar))
	}
	if !app.approved(made) && !app.building(id) && !app.checking(id) {
		fill, ink := color.Color(theme.Button), color.Color(theme.Text)
		if app.checked(made) && len(app.board.In(page.scope).LeftOpen()) == 0 && len(app.toCarryOut(made)) == 0 {
			fill, ink = theme.Requirement, theme.OnKind
		}
		buttons = append(buttons, app.button("Accept the work", "Once all found in it is settled", fill, ink, func() { app.approve(made, nil) }))
	}
	if count := len(app.seen(made).changes); count > 0 {
		buttons = append(buttons, app.button("What changed · "+counted(count, "file"), "Every line", theme.Button, theme.Text, func() { app.showChanges(made) }))
	}
	buttons = append(buttons, app.kit.FlatButton(app.buildLabel(id), "What the agent did (Ctrl+7)", func() { app.showBuild(id) }))
	page.heading.AddChild(app.flow(&page.bar, buttons...))
}

// makeReviewBeginning is what a review with no parts shows.
func (page *specifyPage) makeReviewBeginning(id string) *widget.Container {
	app, theme := page.app, page.app.palette
	box := app.column(8, app.kit.InsetsSimple(20))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Raised, theme.Accent, int(cardRadius*scale), int(5*scale))
	})
	made := app.build(id)
	say := func(text string, ink color.Color) { box.AddChild(app.wrapped(app.kit, text, ink, &page.inside)) }
	switch {
	case made == nil:
		say("The build is gone.", theme.Text)
	case app.building(id):
		say("The agent is still building. The work is reviewed once it ends.", theme.Text)
	case app.checked(made):
		say("The check found nothing beyond what you approved. It can miss something: the changes are there to read.", theme.Text)
	default:
		say("Another run of the agent compares what changed with the plan and your decisions, and brings you what was decided without you. It only reads, and isn't told what the builder says.", theme.Text)
		if !made.Ended {
			say("The build was stopped before it ended: it will find what is missing too.", theme.Note)
		}
		if app.settling() {
			box.AddChild(app.flow(&page.inside, app.button("Check the work", "Ctrl+Enter", theme.Accent, theme.OnKind, app.send)))
		}
	}
	return box
}

// reviewSend is the button that sends, in a review.
func (page *specifyPage) reviewSend(id string) widget.PreferredSizeLocateableWidget {
	app, theme := page.app, page.app.palette
	made := app.build(id)
	if made == nil {
		return nil
	}
	if count := len(app.toCarryOut(made)); count > 0 {
		return app.button("Send it back · "+counted(count, "change"), "The agent goes on building, with what you want different (Ctrl+Enter)", theme.Accent, theme.OnKind, app.send)
	}
	fill, ink := color.Color(theme.Accent), color.Color(theme.OnKind)
	if app.checked(made) || app.building(id) {
		fill, ink = theme.Button, theme.Dim
	}
	return app.button("Check it again", "Compares the work with the plan and your decisions (Ctrl+Enter)", fill, ink, app.send)
}

// reviewText is what is known of the work, beside what was found in it. The
// agent's word isn't taken for any of it.
func (app *app) reviewText(id string) string {
	made, found := app.build(id), app.examined[id]
	var out strings.Builder
	out.WriteString("# The work\n\n")
	if made == nil || found.build != made {
		return out.String()
	}
	line := func(text string) { out.WriteString("- " + strings.Join(strings.Fields(text), " ") + "\n") }
	code := func(text string) string { return "`" + strings.ReplaceAll(text, "`", "'") + "`" }
	switch {
	case found.problem != "":
		line(found.problem)
	case made.Removed:
		line("Merged, and the copy it was built in removed. What changed is in git's history.")
		out.WriteString(app.board.Decided(part.Review(id)))
		return out.String()
	case made.Checked == "":
		line("Not checked for decisions you didn't approve.")
	case !app.checked(made):
		line("Changed since it was checked.")
	default:
		line("Checked for decisions you didn't approve, as it is now.")
	}
	if len(made.Unseen) > 0 {
		line("The check wasn't given the changes in these, as they may hold secrets, are too long or no text: " + strings.Join(made.Unseen, ", "))
	}
	if made.Tree == "" {
		line("Built in your own folder, so your own changes there are among these.")
	}
	out.WriteString(app.board.Decided(part.Review(id)))
	out.WriteString("\n## Checks the agent ran\n\n")
	checks := made.Checks()
	if len(checks) == 0 {
		line("None that the app knows as such.")
	}
	for _, each := range checks {
		result := "went well"
		if each.Failed {
			result = "**failed**"
		}
		line(code(each.Command) + " " + result)
	}
	out.WriteString("\n## New libraries\n\n")
	if len(found.libraries) == 0 {
		line("None in the files the app can read for it.")
	}
	for _, each := range found.libraries {
		line(code(each))
	}
	fmt.Fprintf(&out, "\n## Files changed · %d\n\n", len(found.changes))
	for _, each := range found.changes {
		line(code(each.Path) + " " + each.How)
	}
	return out.String()
}

// showChanges shows the files a build changed, and the lines.
func (app *app) showChanges(made *build.Build) {
	changes, err := made.Changes()
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	var out strings.Builder
	for _, each := range changes {
		fmt.Fprintf(&out, "%-8s %s\n", each.How, each.Path)
	}
	for _, each := range changes {
		if out.Len() > changesShown {
			out.WriteString("\n… the rest is too long to show here: see the files themselves\n")
			break
		}
		diff, err := made.Diff(each)
		if err != nil {
			diff = sentence(err.Error()) + "\n"
		}
		out.WriteString("\n═══ " + each.Path + " · " + each.How + "\n\n" + diff)
	}
	text := []rune(out.String())
	if len(text) > 2*changesShown {
		text = append(text[:2*changesShown], []rune("\n… cut here: see the files themselves")...)
	}
	lead := "Since the build began. Lines with + are new, with - gone."
	if made.Tree == "" {
		lead += " Your own changes in the folder are among them."
	}
	app.reader.open(read{title: "What changed", lead: lead, figure: whereChanged(made, changes), text: spaced(string(text))})
}

// foldersShown is how many folders a change is shown spread over; the rest are
// one.
const foldersShown = 5

// whereChanged is how a change is spread, counted by the app; nil when it is
// all in one place, or can't be counted: the files are listed all the same.
func whereChanged(made *build.Build, changes []build.Change) *part.Figure {
	spread, err := made.Lines(changes)
	if err != nil || len(spread) < 2 {
		return nil
	}
	shown := &part.Figure{Shape: part.Bars, Title: "Where the change is", Unit: "Lines added or taken away", Basis: part.Counted, From: "by this app"}
	rest := 0
	for index, each := range spread {
		if index >= foldersShown && len(spread) > foldersShown+1 {
			rest += each.Lines
			continue
		}
		name := each.Folder
		if name == "" {
			name = "Beside these folders"
		}
		shown.Rows = append(shown.Rows, part.FigureRow{Name: name, Value: float64(each.Lines)})
	}
	if rest > 0 {
		shown.Rows = append(shown.Rows, part.FigureRow{Name: counted(len(spread)-foldersShown, "other folder"), Value: float64(rest)})
	}
	return shown
}
