package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/prompt"
	"github.com/wolfgarnet/productmanager/question"
)

// openSpec shows the spec, the list of iterations or a plan as anything
// asked is shown: one thing at a time. The page with every card is one step
// further.
func (app *app) openSpec(scope string) {
	page := app.session
	if !page.spec || page.scope != scope {
		page.current, page.onWork, page.later = "", false, nil
		page.looksBack, page.stop = false, ""
	}
	page.spec, page.scope = true, scope
	app.show(onSession)
}

// showsSpec says the screen of something asked shows the spec, or a part of
// it.
func (app *app) showsSpec() bool { return app.page == onSession && app.session.spec }

// specStage is where a scope of the spec stands, in the same words as
// something asked.
func (app *app) specStage(scope string) stage {
	within := app.board.In(scope)
	described := scope != "" || strings.TrimSpace(app.describe.editor.GetText()) != ""
	switch {
	case app.asking != nil && app.asking.scope == scope:
		return thinking
	case app.failure != "" && app.failedIn == scope:
		return noReply
	case scope == "" && app.project.Meaning != "" && !app.project.Agreed:
		return agreeing
	case len(app.waitingIn(scope)) > 0:
		return deciding
	case len(within.Parts) == 0:
		return unbegun
	case described && app.changes(scope) > 0:
		return telling
	}
	return planned
}

// waitingIn are the cards of a scope that wait for the user.
func (app *app) waitingIn(scope string) []*part.Part {
	return slices.DeleteFunc(slices.Clone(app.board.In(scope).Parts), func(each *part.Part) bool { return !each.Asks() })
}

// nextOpen is the card asked about now: the first the user hasn't put off,
// and then those they have.
func (page *sessionPage) nextOpen() *part.Part {
	open := page.app.waitingIn(page.scope)
	if len(open) == 0 {
		return nil
	}
	for _, each := range open {
		if !page.later[each.ID] {
			return each
		}
	}
	page.later = nil
	return open[0]
}

func (page *sessionPage) putOff(id string) {
	if page.later == nil {
		page.later = map[string]bool{}
	}
	page.later[id] = true
	page.app.refresh()
}

// askFirst asks about one of those that wait before the rest.
func (page *sessionPage) askFirst(id string) {
	page.later = map[string]bool{}
	for _, each := range page.app.waitingIn(page.scope) {
		page.later[each.ID] = each.ID != id
	}
	page.app.refresh()
}

// makeSpec is the screen for where the spec stands. It says what the screen
// is about, to tell it from the next.
func (page *sessionPage) makeSpec(back *widget.Button) string {
	app, theme := page.app, page.app.palette
	name := app.project.SpecTitle()
	if page.scope != "" {
		name = app.board.ScopeName(page.scope)
	}
	page.head.AddChild(app.ends(back, app.wrapped(app.kit, brief(name, 80), theme.Dim, &slot{}),
		app.menuButton("More ▼", "Everything else that can be done here", page.specItems)))
	if page.looksBack {
		return page.lookBack(page.scope)
	}
	switch app.specStage(page.scope) {
	case thinking:
		page.makeSpecWaiting()
	case noReply:
		page.large("No reply this time")
		page.say(app.failure, theme.Text)
		page.offers(page.foot, page.main("Try again", "", page.sendRound), page.other("Never mind", "Nothing was changed", func() {
			app.failure = ""
			app.refresh()
		}))
	case agreeing:
		page.makeMeaning(app.project.Meaning, func() { app.project.Agreed = true })
		page.write("meaning", "Or say what is wrong or missing")
		return "meaning"
	case deciding:
		shown := page.nextOpen()
		page.makeCard(shown)
		return shown.ID
	case unbegun:
		page.makeUnbegun()
	case telling:
		page.makeSettled()
	default:
		return page.makeSpecDone()
	}
	return ""
}

// makeMeaning is what the agent takes something to mean, for the user to
// agree to before anything rests on it.
func (page *sessionPage) makeMeaning(meaning string, agree func()) {
	page.large("This is how Claude understands it")
	page.say(meaning, page.app.palette.Text)
	page.offers(page.foot, page.main("Yes, that's it", "Claude goes by this from now on", func() {
		agree()
		page.app.refresh()
	}))
}

func (page *sessionPage) makeSpecWaiting() {
	app := page.app
	title := "Working on the spec"
	switch {
	case page.scope == part.Listed:
		title = "Working on what to build, and in which order"
	case page.scope != "":
		title = "Working on the plan"
	}
	page.large(title)
	holder := app.wrapped(app.kit, app.progress(), app.palette.Agent, &slot{})
	page.progress, _ = holder.Children()[0].(*widget.Text)
	page.content.AddChild(app.ends(app.dots(app.palette.Agent), holder, app.column(0, app.kit.InsetsSimple(0))))
	buttons := []widget.PreferredSizeLocateableWidget{page.other("Stop", "Nothing is changed", app.cancelAsking)}
	page.offers(page.foot, append(buttons, page.readsWith(app.asking.runs)...)...)
}

// makeCard asks about one card.
func (page *sessionPage) makeCard(shown *part.Part) {
	app := page.app
	if shown.Proposal != nil {
		page.makeProposal(shown, deciding)
		return
	}
	asks := posed{shown: shown, hint: "Or say what is wrong with it"}
	switch shown.Kind {
	case part.Question:
		asks.lead, asks.hint = "Claude needs to know", "Or answer in your own words"
	case part.Decision:
		asks.lead, asks.yes, asks.hint = "Claude suggests", "Yes, do that", "Or say what you want instead"
	case part.Risk:
		asks.lead, asks.yes, asks.hint = "Something to mind", "I know, go on", "Or say what should be done about it"
	case part.Iteration:
		asks.lead, asks.yes = "Something to build", "Yes, build that"
	case part.Step:
		asks.lead, asks.yes = "Something that will be done", "Yes, do that"
	default:
		asks.lead, asks.yes = "Is this right?", "Yes, that's right"
	}
	if left := len(app.waitingIn(page.scope)); left > 1 {
		asks.lead += fmt.Sprintf("  ·  %d left", left)
		asks.beside = page.other("Later", "Asks about the others first", func() { page.putOff(shown.ID) })
	}
	page.makeAsking(asks)
}

func (page *sessionPage) makeUnbegun() {
	app, theme := page.app, page.app.palette
	switch {
	case page.scope == "":
		page.large("There is no spec yet")
		page.say("Describe the app in your own words. Claude says how it understands it, and asks what it needs to know.", theme.Text)
		page.offers(page.foot, page.main("Describe the app", "", func() { app.show(onDescribe) }))
	case len(app.board.In("").Parts) == 0:
		page.large("There is no spec to build from yet")
		page.offers(page.foot, page.main("To the spec", "", func() { app.openSpec("") }))
	case page.scope == part.Listed:
		page.large("Cut the spec into parts to build one at a time")
		page.say("Each can be tried by itself before the next is begun. Claude suggests which, and in which order; you decide.", theme.Text)
		page.offers(page.foot, page.main("Suggest them", "", page.sendRound))
	case !app.accepted(page.scope):
		page.large("This isn't one you said yes to")
		page.offers(page.foot, page.main("What to build", "", func() { app.openSpec(part.Listed) }))
	default:
		page.large("Plan how it is built")
		page.say("Claude says what will be done, and asks where there is a choice.", theme.Text)
		page.offers(page.foot, page.main("Plan it", "", page.sendRound))
	}
}

// makeSettled is what the user settled since the agent last heard, to
// change or to send.
func (page *sessionPage) makeSettled() {
	app := page.app
	page.large("This is what you settled")
	if page.scope == "" && app.redescribed() {
		page.say("You changed the description of the app.", app.palette.Text)
	}
	for _, id := range app.board.In(page.scope).Changed() {
		page.addSettled(app.board.Find(id), app.board.Reopen)
	}
	page.offers(page.foot, page.main("Go on", "Claude says what follows from it", page.sendRound))
}

// addSettled is a line on how something was settled. again opens it anew; nil
// has it stay.
func (page *sessionPage) addSettled(shown *part.Part, again func(id string) error) {
	app := page.app
	text := decided(shown)
	if shown.State == part.Objected {
		text = strings.TrimRight(shown.Title, ".") + " → " + shown.Outcome
	}
	var change widget.PreferredSizeLocateableWidget = app.column(0, app.kit.InsetsSimple(0))
	if again != nil && shown.Allows(part.Reopen) {
		change = app.kit.FlatButton("Change", "Asks you again", func() { page.settle("Reopen", func() error { return again(shown.ID) }) })
	}
	padding := app.kit.InsetsSimple(0)
	if page.sought == shown.ID {
		padding = app.kit.Insets(8, 8, 4, 4)
	}
	row := app.column(0, padding)
	row.AddChild(app.ends(app.column(0, app.kit.InsetsSimple(0)), app.wrapped(app.kit, text, app.palette.Text, &slot{}), change))
	if page.sought == shown.ID {
		app.kit.Background(row, app.markedImage)
	} else {
		page.showSettled(row, shown)
	}
	if page.cards[shown.ID] == nil {
		page.cards[shown.ID] = row
	}
	page.content.AddChild(row)
}

func (page *sessionPage) makeSpecDone() string {
	app, theme := page.app, page.app.palette
	switch page.scope {
	case "":
		page.large("The spec is settled")
		page.say("Nothing in it waits for you. "+sentence(counted(len(app.board.In("").Parts), "card"))+" in all.", theme.Text)
		page.offers(page.foot,
			page.main("What to build first", "The spec cut into parts, each built by itself", func() { app.openSpec(part.Listed) }),
			page.other("Read it", "", page.readSpec),
			page.other("Write it to your app's folder…", "You see it first", func() { app.show(onReady) }))
		page.write("spec", "Say what else the app should do")
	case part.Listed:
		page.large("What is built, in this order")
		var next *part.Part
		for index, each := range app.toBuild() {
			made, label := app.build(each.ID), "Its plan"
			run := func() { app.openSpec(each.ID) }
			switch {
			case kept(made):
				label, run = "✓ Done", func() { app.showBuild(each.ID) }
			case made != nil:
				label, run = "Its work", func() { app.showBuild(each.ID) }
			}
			if next == nil && !kept(made) {
				next = each
			}
			page.content.AddChild(app.ends(app.column(0, app.kit.InsetsSimple(0)),
				app.wrapped(app.strong, fmt.Sprintf("%d.  %s", index+1, each.Title), theme.Strong, &slot{}), app.kit.FlatButton(label, "", run)))
		}
		if next != nil {
			run := func() { app.openSpec(next.ID) }
			if app.build(next.ID) != nil {
				run = func() { app.showBuild(next.ID) }
			}
			page.offers(page.foot, page.main("Go on with "+brief(next.Title, 40), "", run))
		}
	default:
		view := "text"
		if page.pictured {
			view = page.makePicture(page.scope, app.board.Reopen)
		} else {
			page.large(app.board.Find(page.scope).Title)
			page.addDecided(page.scope, app.board.Reopen)
			page.tellSteps(page.scope)
			page.addLeftOut(page.scope)
		}
		label := "Go on to building it"
		if app.build(page.scope) != nil {
			label = "To its work"
		}
		buttons := []widget.PreferredSizeLocateableWidget{page.main(label, "Nothing is begun before you say so there", func() { app.showBuild(page.scope) })}
		if !page.pictured {
			buttons = append(buttons, page.drawnButton())
		}
		page.offers(page.foot, buttons...)
		return view
	}
	return ""
}

// toBuild are the iterations the user said yes to, in order.
func (app *app) toBuild() []*part.Part {
	return slices.DeleteFunc(slices.Clone(app.board.Iterations()), func(each *part.Part) bool { return each.State != part.Accepted })
}

func (page *sessionPage) readSpec() {
	page.app.reader.open(read{title: page.app.project.SpecTitle(), lead: "What you accepted, answered and wrote", text: page.app.board.Spec(page.app.project.SpecTitle()), markdown: true})
}

// sendRound sends what was settled, for what follows from it.
func (page *sessionPage) sendRound() {
	app := page.app
	if !app.canSend() {
		return
	}
	if app.demo {
		app.sendDemo(page.scope)
		return
	}
	app.startRound(page.scope)
	app.refresh()
}

// canSend says, to the user too, whether a round can go now.
func (app *app) canSend() bool {
	switch {
	case !app.settling():
		app.window.Notices.Notify("The reply is still on its way")
	case len(app.asides) > 0:
		app.window.Notices.Notify("The agent is working on a part: wait for it, or cancel it")
	default:
		return true
	}
	return false
}

// submitSpec takes what was written on the spec's screen.
func (page *sessionPage) submitSpec(text string) {
	app := page.app
	switch app.specStage(page.scope) {
	case agreeing:
		page.describeMore(text)
	case planned:
		if page.scope == "" {
			page.describeMore(text)
		}
	case deciding:
		shown := page.nextOpen()
		page.editor.SetText("")
		page.settle("Answer", func() error { return app.inWords(shown, text) })
	}
}

// describeMore adds the user's words to the description and sends it: that
// is where what they say of the whole belongs.
func (page *sessionPage) describeMore(text string) {
	app := page.app
	if !app.canSend() {
		return
	}
	app.describe.editor.SetText(strings.TrimSpace(strings.TrimSpace(app.describe.editor.GetText()) + "\n\n" + text))
	page.editor.SetText("")
	page.sendRound()
}

// specItems are what else can be done with the spec, out of the way.
func (page *sessionPage) specItems() []menu.Item {
	app := page.app
	var items []menu.Item
	add := func(name string, run func()) { items = append(items, menu.Item{Name: name, Run: run}) }
	if app.specStage(page.scope) == deciding {
		items = append(page.cardItems(page.nextOpen()), menu.Separator)
	}
	if stands := app.specStage(page.scope); (stands == deciding || stands == telling) && page.scope != "" && page.scope != part.Listed && len(app.board.Steps(page.scope)) > 0 && !page.looksBack {
		add("The plan as a picture", page.lookAtPlan)
	}
	if len(app.board.In(page.scope).Parts) > 0 {
		add("All the cards", func() { app.showScope(page.scope) })
	}
	if len(app.board.In("").Parts) > 0 {
		add("Read the spec", page.readSpec)
		add("Check it, and write it to your app's folder…", func() { app.show(onReady) })
	}
	if !page.beside.shows() && !app.demo {
		items = append(items, menu.Item{Name: "What Claude goes by", Items: app.besideItems(page.beside)})
	}
	add("The description", func() { app.show(onDescribe) })
	if page.scope != "" {
		add("The spec", func() { app.openSpec("") })
	}
	return append(items, menu.Separator, menu.Item{Name: "Go to", Items: app.moreItems()})
}

// gather has the agent put what matters in an answer in the spec, open, for
// the user to settle there.
func (app *app) gather(answer *question.Answer, index int) {
	if !app.canSend() {
		return
	}
	turn := answer.Turns[index]
	var text strings.Builder
	for _, each := range turn.Sections {
		fmt.Fprintf(&text, "%s\n%s\n\n", each.Title, each.Body)
	}
	app.failure, app.failedIn = "", ""
	started, err := app.start(prompt.Gather(app.told(), turn.Asked, text.String()), app.project.Materials)
	if err != nil {
		app.window.Notices.Notify(sentence(err.Error()))
		return
	}
	started.gathers = true
	app.keepsFor(started, "", app.project.Folder)
	app.asking = started
	app.openSpec("")
}

// takeInto has the user pick what of a job's decisions goes into the spec.
func (app *app) takeInto(job string) {
	if !app.settling() {
		app.window.Notices.Notify("A round is on its way: wait for it, or cancel it")
		return
	}
	ids := map[string]string{}
	var choices []string
	for _, each := range app.board.ForSpec(job) {
		name := brief(decided(each), 90)
		for ids[name] != "" {
			name += "." // each needs a name of its own
		}
		ids[name] = each.ID
		choices = append(choices, name)
	}
	title := app.board.Find(job).Title
	app.forms.Open(form.Form{
		Title: "What goes into the spec?", Submit: "Add",
		Fields: []form.Field{{Name: "taken", Label: "Decided", Kind: form.Checklist, Choices: choices, Value: form.JoinPicked(choices...), Required: true}},
	}, func(values form.Values) {
		var taken []string
		for _, each := range values.Picked("taken") {
			taken = append(taken, ids[each])
		}
		err := app.change("Add to the spec", func() error {
			app.board.TakeIn(taken, title)
			return nil
		})
		if err != nil {
			app.window.Notices.Notify(sentence(err.Error()))
			return
		}
		app.window.Notices.Notify(sentence(counted(len(taken), "card")) + " added to the spec, settled as you decided")
		app.refresh()
	})
}
