package main

import (
	"fmt"
	stdimage "image"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/files"
	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/help"
	"github.com/wolfgarnet/pixframe/history"
	"github.com/wolfgarnet/pixframe/look"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/status"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/config"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/project"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/sample"
)

// revealTicks is how long after one part of a reply the next shows, at 60
// ticks a second.
const revealTicks = 7

// focusTicks is how long an editor opened by a key waits for the keys: the
// key's own letter arrives a tick after its press.
const focusTicks = 3

// page is what the window shows.
type page int

const (
	// onHome is where one begins or goes on, and onSession something asked
	// and what it has come to.
	onHome page = iota
	onSession
	onDescribe
	onSpecify
	// onQuestions shows the answers to quick questions, and onTemplates
	// the questions themselves, to change.
	onQuestions
	onTemplates
	// onCode shows the application's code, to ask about.
	onCode
	// onReady checks the spec, writes it to the repository, and shows the
	// decisions made.
	onReady
	// onBuild is an iteration being built.
	onBuild
	// onSettings is what is chosen for the project.
	onSettings
	// onKeep is accepted work committed, merged and pushed.
	onKeep
	// onRails is what the agent stays within, in all of the project.
	onRails
	// onMaking is what can be made in the project without new code.
	onMaking
)

// app is the window and the project it shows.
type app struct {
	window *pixframe.Window
	// kits are what is made now is made with: the pages' own, or the
	// dialogs' while one of those is made.
	*kits
	pages   *kits
	dialogs *kits
	// sizesPath is where their sizes are kept, "" for nowhere, and turned the
	// wheel short of a step.
	sizesPath string
	turned    float64
	// drawn are the icons as drawn.
	drawn map[drawn]*ebiten.Image
	// palette is the colours theme reads: overwriting it switches the
	// window's.
	palette *colours
	theme   colours
	menus   *menu.Bar
	popup   *menu.Popup
	status  *status.Bar
	help    *help.Page

	root *widget.Container
	// strip is the project's steps, and body the page shown.
	strip    *widget.Container
	body     *widget.Container
	describe *describePage
	specify  *specifyPage
	asked    *questionsPage
	editing  *templatesPage
	browser  *codePage
	home     *homePage
	session  *sessionPage
	page     page
	// returning says the page on show was opened from a session, to go back
	// to.
	returning bool

	forms  *form.Modal
	picker *files.Dialog
	box    *askBox
	talk   *talkWindow
	reader *reader
	// changesShown shows what a build changed.
	changesShown *changesWindow
	// guides takes the user through a spec.
	guides *guideWindow
	// components shows what the application consists of.
	components *componentsWindow
	search     *searchBox
	ready      *readyPage
	works      *buildPage
	setup      *settingsPage
	rails      *railsPage
	// suggesting is the agent looking for guard rails to suggest, nil for not,
	// and suggestFailure why it last came to nothing.
	suggesting     *asking
	suggestFailure string
	// keeping is the page where accepted work is kept.
	keeping *keepPage
	// working is the work under way, each an agent of its own.
	working []*working
	// examined is work as it was last looked at, by what it is on.
	examined map[string]work
	// stripWidth is the width of the steps at the top.
	stripWidth slot
	// library is what documents are picked from.
	library library

	// settings are the user's, read from settingsPath.
	settings     config.Settings
	settingsPath string
	// demo shows made-up replies: no agent is asked and nothing is saved.
	demo bool

	// questions are the user's templates, kept at questionsPath, "" for
	// nowhere; questionsSaved is the file as last read or written.
	questions      *question.List
	questionsPath  string
	questionsSaved []byte

	store   project.Store
	project *project.Project
	board   *part.Board
	// projects are those on disk, as last listed.
	projects []*project.Project
	// saved is the project's file as last written, nil for none; saving is
	// a save under way, and saveFailed says the last one failed.
	saved      []byte
	saving     *saving
	saveWait   int
	saveFailed bool

	// asking is the agent's run under way; nil for none. failure is why
	// the last one failed, until the next.
	asking  *asking
	failure string
	// failedIn is the scope of the round that failed.
	failedIn string
	// asides are what is asked about parts, and failures what got no
	// reply, by the part's ID.
	asides   map[string]*asking
	failures map[string]failed
	// answering are the quick questions under way, and unanswered why
	// others got no reply, by the answer's ID.
	answering  map[string]*asking
	unanswered map[string]string
	// unseen are the answers that came while another page was on show.
	unseen map[string]bool
	// selection is the text selected by the mouse.
	selection *selection
	// models is the model the agent said it runs with, by its settings.
	models map[string]string
	// checkDue are the jobs whose work is to be checked, once the agent is
	// free; "" for none.
	checkDue []string
	// linking is the search for how the cards relate, linksSought that one
	// has been made, and linkFailure why the last one failed.
	linking     *asking
	linksSought bool
	linkFailure string
	// talks are the conversations the agent is replying in, by what they
	// are about.
	talks map[string]*asking
	// lastPress is what was last pressed, to know a double press by.
	lastPress pressed
	// steps are what the user did since the last round, to undo.
	steps history.History
	// rounds are the made-up replies not shown yet, in a demo.
	rounds [][]part.Part
	// hidden is how many of the last parts still wait to show, one by one.
	hidden int
	wait   int
	now    func() time.Time
	// still says the user wants nothing to move.
	still bool
	// drawnPlans has plans shown as a picture, and posters as a poster instead
	// of a path. naming has a plan put in short for that, and namingFailure is
	// why it wasn't.
	drawnPlans, posters bool
	// sorted is how documents are sorted, by the key of a sorting.
	sorted string
	// reversed has them the other way round.
	reversed      bool
	naming        *asking
	namingFailure string
	// draws are the charts being made, by what they are of, and undrawn why
	// there is none.
	draws   map[string]*drawing
	undrawn map[string]string
	// excerpts are the places in the code worked out to be shown, and unfolded
	// those the user wanted to see all of.
	excerpts map[string]excerpt
	// sightings are the images found to be shown beside words, images those that are
	// drawn, imageFiles all there are, and squares what is behind them.
	sightings  map[string]sighted
	images     map[string]*heldImage
	imageFiles imageList
	squares    squares
	// reading holds back how many images are read at a time.
	reading chan struct{}
	// making is the page of the project's kits.
	making *makingPage
	// shelf is what is known of all the project's images, and gallery shows them.
	shelf    shelf
	gallery  *gallery
	unfolded map[string]bool
	// asksStill are the questions left by work that was stopped, as shown.
	asksStill map[*build.Open]*waiting

	// focusing gets the keys once focusWait ticks have gone.
	focusing  *editor.Editor
	focusWait int
}

// options are what the window is built from.
type options struct {
	scale float64
	// clipboard is the system's, or a test's.
	clipboard    widgets.Clipboard
	store        project.Store
	settings     config.Settings
	settingsPath string
	// questionsPath is the file of the user's questions; "" keeps none.
	questionsPath string
	// sizesPath is the file of the sizes the user has it in; "" keeps none.
	sizesPath string
	demo      bool
}

// newApp builds the window, on the project last changed.
func newApp(given options) (*app, error) {
	palette := daylight
	result := &app{
		palette: &palette, board: &part.Board{}, now: time.Now,
		store: given.store, settings: given.settings, settingsPath: given.settingsPath, demo: given.demo,
	}
	result.project = &project.Project{}
	result.asides, result.failures = map[string]*asking{}, map[string]failed{}
	result.asksStill = map[*build.Open]*waiting{}
	result.draws, result.undrawn = map[string]*drawing{}, map[string]string{}
	result.excerpts, result.unfolded = map[string]excerpt{}, map[string]bool{}
	result.sightings, result.images = map[string]sighted{}, map[string]*heldImage{}
	result.reading = make(chan struct{}, lookedAtOnce)
	result.answering, result.unanswered = map[string]*asking{}, map[string]string{}
	result.selection = &selection{app: result}
	result.unseen, result.models = map[string]bool{}, map[string]string{}
	result.examined = map[string]work{}
	result.steps.OnChange = func() { result.setMenus() }
	if result.demo {
		result.rounds = sample.Rounds()
	}
	result.theme = look.Live(result.palette)
	scale := given.scale

	chrome := result.theme.Chrome()
	chromeKit, heavy, err := lettered(widgets.Kit{Theme: chrome, Scale: scale, Clipboard: given.clipboard})
	if err != nil {
		return nil, err
	}
	result.pages, result.dialogs = newKits(chromeKit, heavy), newKits(chromeKit, heavy)
	result.kits, result.drawn = result.pages, map[drawn]*ebiten.Image{}
	result.window = &pixframe.Window{Theme: chrome, Face: chromeKit.TextFace(), Scale: scale}
	result.window.Follow(chromeKit.Scaling)
	result.loadSizes(given.sizesPath)
	result.window.Effect = func() look.Effect { return result.palette.Effect }
	result.window.Unsaved = result.unsaved

	result.status = status.New(chromeKit)
	result.status.Notices = &result.window.Notices
	result.popup = menu.NewPopup(chromeKit)
	result.forms = form.New(result.dialogs.kit)
	result.help = help.New(result.dialogs.kit, keySections)
	result.menus = menu.New(chromeKit, nil)

	result.strip = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, nil),
	)))
	result.body = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
	)))
	result.root = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(chrome.Background)),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, false, true, false}),
		)),
	)
	result.loadQuestions(given.questionsPath)
	result.describe = newDescribePage(result)
	result.asked = newQuestionsPage(result)
	result.home, result.session = newHomePage(result), newSessionPage(result)
	result.editing = newTemplatesPage(result)
	result.browser, result.ready = newCodePage(result), newReadyPage(result)
	result.works = newBuildPage(result)
	result.setup = newSettingsPage(result)
	result.rails, result.making = newRailsPage(result), newMakingPage(result)
	result.keeping = newKeepPage(result)
	result.box, result.reader = &askBox{app: result}, newReader(result)
	result.changesShown, result.guides = newChangesWindow(result), newGuideWindow(result)
	result.components, result.gallery = newComponentsWindow(result), newGallery(result)
	result.talks, result.talk = map[string]*asking{}, newTalkWindow(result)
	result.picker = files.New(result.dialogs.kit)
	result.specify = newSpecifyPage(result)
	result.window.UI = &ebitenui.UI{Container: result.root}

	result.menus.Register(result.window)
	result.help.Register(result.window)
	result.guides.register(result.window) // what is asked and read from it goes over it
	result.components.register(result.window)
	result.gallery.register(result.window)
	result.forms.Register(result.window)
	result.talk.register(result.window)
	result.box.register(result.window)
	result.changesShown.register(result.window)
	result.reader.register(result.window) // opened from what changed too
	result.popup.Register(result.window)  // opened from the box too
	result.picker.Register(result.window) // opened from the box too
	result.search = newSearchBox(result)
	result.search.register(result.window) // over all the others
	result.window.AddKeyTaker(func() bool { return result.focused() != nil })
	result.window.AddEscape(result.escape)
	result.window.AddOpener(result.keys)
	result.window.AddOpener(result.search.watchShift)
	result.window.AddPoll(result.poll)
	result.steps.Register(result.window)
	result.browser.register(result.window)
	if !result.demo {
		result.list()
		if len(result.projects) > 0 {
			result.open(result.projects[0].ID)
			return result, nil
		}
		result.project = result.store.New(result.now())
	}
	result.show(onHome)
	result.focusSoon(result.home.editor)
	return result, nil
}

// unsaved names what closing would lose: all of a demo, and otherwise only
// what couldn't be saved.
func (app *app) unsaved() []string {
	if app.saveFailed {
		return []string{app.project.Name()}
	}
	written := strings.TrimSpace(app.describe.editor.GetText())
	if !app.demo || len(app.board.Parts) == 0 && (written == "" || written == strings.TrimSpace(sample.Description)) {
		return nil
	}
	return []string{"This demo"}
}

// settling says the reply is whole and shown: its parts can be judged.
func (app *app) settling() bool { return app.asking == nil && app.hidden == 0 }

// show shows a page.
func (app *app) show(page page) {
	app.leaveEditors()
	app.editing.collect()
	if app.page == onCode && page != onCode {
		app.browser.leave()
	}
	app.page, app.returning = page, false
	app.imagesThere() // so that it is known when something is to be shown with them
	app.root.RemoveChildren()
	if app.calm() {
		// Nothing in place of the menus and the strip: the third row is the
		// one that takes the room.
		app.root.AddChild(widget.NewContainer(), widget.NewContainer(), app.body, app.status)
	} else {
		app.root.AddChild(app.menus, app.strip, app.body, app.status)
	}
	app.body.RemoveChildren()
	switch page {
	case onHome:
		app.readLibrary()
		app.home.goes.pickSoon = 1 // there may be more answers
		app.body.AddChild(app.home.container)
	case onSession:
		app.body.AddChild(app.session.container)
	case onDescribe:
		app.describe.rebuild()
		app.body.AddChild(app.describe.container)
	case onSpecify:
		app.body.AddChild(app.specify.container)
	case onQuestions:
		app.body.AddChild(app.asked.container)
	case onTemplates:
		app.editing.rebuild()
		app.body.AddChild(app.editing.container)
	case onCode:
		app.browser.enter()
		app.body.AddChild(app.browser.container)
	case onReady:
		app.body.AddChild(app.ready.container)
	case onBuild:
		app.works.look()
		app.body.AddChild(app.works.container)
	case onSettings:
		app.setup.look()
		app.body.AddChild(app.setup.container)
	case onKeep:
		app.keeping.look()
		app.body.AddChild(app.keeping.container)
	case onRails:
		app.body.AddChild(app.rails.container)
	case onMaking:
		app.body.AddChild(app.making.container)
	}
	app.refresh()
}

// calm says the screen has one thing on it, and nothing around it.
func (app *app) calm() bool { return app.page == onHome || app.page == onSession }

// back leaves a page for the session it belongs to, or for the beginning.
func (app *app) back() {
	if app.returning {
		app.show(onSession)
		app.refresh()
		return
	}
	if app.session.spec && (app.page == onSpecify && app.specify.scope == app.session.scope || app.page == onReady || app.page == onDescribe) {
		app.openSpec(app.session.scope)
		return
	}
	if app.inSession() {
		app.openSession(app.session.current)
		return
	}
	app.show(onHome)
}

// inSession says the page on show is about the session last open.
func (app *app) inSession() bool {
	answer := app.answer(app.session.current)
	if answer == nil {
		return false
	}
	if app.returning {
		return true
	}
	job := answer.Job()
	switch app.page {
	case onSpecify:
		id, _ := part.Reviewed(app.specify.scope)
		return job != "" && id == job
	case onBuild:
		return app.works.iteration == job
	case onKeep:
		return app.keeping.iteration == job
	case onQuestions:
		return app.asked.picked == answer.ID
	}
	return false
}

// refresh shows the project as it is now.
func (app *app) refresh() {
	app.strip.RemoveChildren()
	if !app.calm() {
		app.strip.AddChild(app.makeStrip())
	}
	app.home.rebuild()
	app.session.rebuild()
	app.specify.rebuild()
	app.asked.rebuild()
	app.browser.rebuild()
	app.ready.rebuild()
	app.works.rebuild()
	app.setup.rebuild()
	app.keeping.rebuild()
	app.rails.rebuild()
	app.making.rebuild()
	app.talk.rebuild()
	app.guides.rebuild()
	app.components.rebuild()
	app.gallery.rebuild()
	app.setMenus()
	app.window.SetTitle(app.project.Name() + " — No Rocks")
	within := app.board.In(app.scope())
	settled, total := within.Progress()
	app.status.Right = "Saved as you work · ? for help"
	if app.demo {
		app.status.Right = "Demo: made-up replies, nothing saved · ? for help"
	}
	switch {
	case app.calm():
		app.status.Left = ""
		if !app.demo {
			app.status.Right = ""
		}
	case app.asking != nil:
		app.status.Left = "The agent is working"
	case total == 0:
		app.status.Left = "Nothing asked yet"
	case within.Ready() && app.settling():
		app.status.Left = fmt.Sprintf("Every question and decision is settled · %d of %d parts", settled, total)
	default:
		app.status.Left = fmt.Sprintf("%d of %d settled · %s and %s open", settled, total,
			counted(within.Waiting(part.Question), "question"), counted(within.Waiting(part.Decision), "decision"))
	}
}

// setMenus gives the menu bar its menus; none where it isn't shown, as its
// keys would open them all the same.
func (app *app) setMenus() {
	if app.calm() {
		app.menus.SetMenus(nil)
		return
	}
	app.menus.SetMenus(app.menuList())
}

// counted is a count and its noun.
func counted(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}

func (app *app) isDark() bool { return app.palette.Background == evening.Background }

// switchTheme changes between the light and the dark theme, and remembers it. What is
// made with fixed colours is made again.
func (app *app) switchTheme() {
	if app.isDark() {
		*app.palette = daylight
	} else {
		*app.palette = evening
	}
	app.saveSizes()
	app.describe.rebuild()
	app.specify.document.Restyle()
	app.browser.restyle()
	app.guides.restyle()
	app.gallery.restyle()
	app.search.make()
	app.session.finds.restyle()
	app.changesShown.browser.Files.Restyle()
	app.editing.collect()
	app.editing.rebuild()
	app.refresh()
}

// send sends the description, or the round.
func (app *app) send() {
	switch app.page {
	case onHome:
		app.home.submit()
		return
	case onSession:
		app.session.submit()
		return
	}
	begun, scope := app.project.Begun, app.scope()
	reviewed, isReview := part.Reviewed(scope)
	switch {
	case !app.settling():
		app.window.Notices.Notify("The reply is still on its way")
	case strings.TrimSpace(app.describe.editor.GetText()) == "":
		app.window.Notices.Notify("Write a few words first, or fill in the example")
	case begun && app.page != onSpecify && !app.redescribed():
		app.openSpec("")
	case scope != "" && len(app.board.In("").Parts) == 0:
		app.window.Notices.Notify("There is no spec to build from yet")
	case scope != "" && scope != part.Listed && !isReview && !app.accepted(scope):
		app.window.Notices.Notify("Accept the iteration first: then it can be planned")
	case scope == "" && begun && app.changes("") == 0:
		app.window.Notices.Notify("Settle or change something first: there is nothing new to send")
	case app.specify.writing != nil:
		app.window.Notices.Notify("Finish what you are writing first, or press Escape")
	case len(app.asides) > 0:
		app.window.Notices.Notify("The agent is working on a part: wait for it, or cancel it")
	case isReview:
		app.sendReview(reviewed)
	case app.demo:
		app.sendDemo(scope)
	default:
		app.startRound(scope)
		app.showRound(scope)
	}
}

// showRound shows how a round goes and what comes of it: on the page with
// every card when it was sent from there.
func (app *app) showRound(scope string) {
	if app.page == onSpecify {
		app.showScope(scope)
		return
	}
	app.openSpec(scope)
}

// addWorkSteps are the steps of the iteration on show: its plan, build,
// review and keeping, as far as they are reached.
func (app *app) addWorkSteps(step func(label string, tip string, lit bool, run func())) {
	id, reviewed := part.Reviewed(app.specify.scope)
	planned := false
	switch {
	case app.page == onBuild:
		id, reviewed = app.works.iteration, false
	case app.page == onKeep:
		id, reviewed = app.keeping.iteration, false
	case app.page != onSpecify || app.specify.scope == "" || app.specify.scope == part.Listed:
		return
	case !reviewed:
		id, planned = app.specify.scope, true
	}
	step(cut(app.board.ScopeName(id), 30), "Its plan", planned, func() { app.showScope(id) })
	made := app.build(id)
	if app.page == onBuild || made != nil && !app.building(id) {
		step(app.buildLabel(id), "What the agent did (Ctrl+7)", app.page == onBuild, func() { app.showBuild(id) })
	}
	if made == nil {
		return
	}
	step(app.reviewLabel(made), "What was decided in the work without you (Ctrl+8)", app.page == onSpecify && reviewed, func() { app.showReview(id) })
	if app.approved(made) || app.page == onKeep {
		step(app.keepLabel(made), "Commit, merge and push, each when you say so (Ctrl+9)", app.page == onKeep, func() { app.showKeep(id) })
	}
}

// sendDemo shows the next made-up reply.
func (app *app) sendDemo(scope string) {
	app.board.Send(scope)
	app.board.Sent(true)
	if scope != "" {
		reply := prompt.Reply{}
		if len(app.board.In(scope).Parts) == 0 {
			reply.Parts = sample.Iterations()
			if scope != part.Listed {
				reply.Parts = sample.Plan(scope)
			}
		}
		app.receive(reply, scope)
		return
	}
	app.project.Sent, app.project.Begun = app.describe.editor.GetText(), true
	app.showRound("")
	reply := prompt.Reply{Title: sample.Title, Meaning: sample.Meaning}
	if len(app.rounds) > 0 {
		reply.Parts = app.rounds[0]
		app.rounds = app.rounds[1:]
	}
	app.receive(reply, "")
}

// poll runs every tick: parts arrive, an editor gets its keys, and one
// pressed outside gives them back.
func (app *app) poll() {
	app.pollZoom()
	app.search.poll()
	app.pollAgent()
	if app.hidden > 0 {
		if app.wait++; app.wait >= revealTicks {
			app.wait = 0
			app.hidden--
			app.specify.arrived()
			app.refresh()
		}
	}
	app.pollSaving()
	if app.focusing != nil {
		if app.focusWait--; app.focusWait <= 0 {
			app.focusing.Focus(true)
			app.focusing = nil
		}
	}
	if focused := app.focused(); focused != nil && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if point := stdimage.Pt(ebiten.CursorPosition()); !point.In(focused.GetWidget().Rect) {
			focused.Focus(false)
		}
	}
	app.selection.update()
	app.specify.poll()
	app.asked.poll()
	app.editing.poll()
	app.browser.poll()
	app.pollBuild()
	app.pollCheck()
	if !app.box.isOpen() {
		// The box picks again by itself once they are there.
		if app.pollLibrary() {
			app.home.goes.pickSoon = 1
		}
		if app.page == onHome {
			app.home.goes.poll()
			app.home.pollLanes()
			if app.home.beside.poll(app.home.container.GetWidget().Rect) {
				app.refresh()
			}
		}
	}
	app.session.poll()
	app.works.poll()
	app.setup.poll()
	app.keeping.poll()
}

// focusSoon gives an editor the keys once the key that opened it has been
// typed.
func (app *app) focusSoon(target *editor.Editor) {
	app.focusing, app.focusWait = target, focusTicks
}

// focused is the editor that has the keys; nil for none.
func (app *app) focused() *editor.Editor {
	if app.home.editor.IsFocused() {
		return app.home.editor
	}
	if app.session.editor.IsFocused() {
		return app.session.editor
	}
	if app.describe.editor.IsFocused() {
		return app.describe.editor
	}
	if app.works.editor.IsFocused() {
		return app.works.editor
	}
	if app.keeping.message.IsFocused() {
		return app.keeping.message
	}
	if app.box.editor != nil && app.box.editor.IsFocused() {
		return app.box.editor
	}
	for _, each := range []*editor.Editor{app.guides.find, app.guides.sift, app.session.finds.field, app.reader.finds.field} {
		if each != nil && each.IsFocused() {
			return each
		}
	}
	if app.browser.find.IsFocused() {
		return app.browser.find
	}
	for _, each := range app.talk.editors() {
		if each.IsFocused() {
			return each
		}
	}
	for _, each := range app.editing.editors() {
		if each.IsFocused() {
			return each
		}
	}
	if writing := app.specify.writing; writing != nil && writing.editor.IsFocused() {
		return writing.editor
	}
	return nil
}

func (app *app) leaveEditors() {
	app.focusing = nil
	if focused := app.focused(); focused != nil {
		focused.Focus(false)
	}
}

// escape closes one thing: what is being written on a part, else the
// describe editor's hold on the keys.
func (app *app) escape() bool {
	if app.page == onSession && app.session.finds.close() {
		return true
	}
	if app.selection.some() {
		app.selection.clear()
		return true
	}
	if app.page == onSpecify && app.specify.writing != nil {
		app.specify.cancel()
		return true
	}
	if app.focused() != nil {
		app.leaveEditors()
		return true
	}
	if app.page == onCode && (app.browser.stopFinding() || app.browser.stopExplaining()) {
		return true
	}
	if app.page == onSession && app.session.looksBack {
		app.session.stopLooking()
		return true
	}
	if app.page == onHome {
		if app.home.picked != nil {
			app.home.pick(nil)
			return true
		}
		return false
	}
	app.back()
	return true
}

// makeStrip is the project's steps, the one shown lit.
func (app *app) makeStrip() *widget.Container {
	theme := app.palette
	row := app.column(0, app.kit.Insets(20, 20, 8, 8))
	row.SetBackgroundImage(image.NewNineSliceColor(theme.HeaderBackground))
	var steps []widget.PreferredSizeLocateableWidget
	step := func(label string, tip string, lit bool, run func()) {
		fill, ink := theme.HeaderBackground, theme.Text
		if lit {
			fill, ink = theme.Accent, theme.OnKind
		}
		steps = append(steps, app.button(label, tip, fill, ink, run))
	}
	back := "← Home"
	if app.inSession() {
		back = "← " + brief(app.answer(app.session.current).Title, 60)
	}
	steps = append(steps, app.kit.FlatButton(back, "Escape", app.back))
	if app.root != nil {
		// Told how wide it will be, it is as tall at once as it will be.
		app.stripWidth.width = max(0, app.root.GetWidget().Rect.Dx()-int(40*app.kit.Factor()))
	}
	switch app.page {
	case onCode, onQuestions, onTemplates, onSettings, onRails, onMaking:
		row.AddChild(app.flow(&app.stripWidth, steps...))
		return row
	}
	if app.inSession() {
		row.AddChild(app.flow(&app.stripWidth, steps...))
		return row
	}
	arrow := func() {
		// As tall as a button, so it stands in their middle.
		label := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(app.kit.Insets(0, 0, 4, 4)))))
		label.AddChild(widget.NewText(widget.TextOpts.Text("→", app.kit.TextFace(), theme.Dim)))
		steps = append(steps, label)
	}
	begun := app.project.Begun
	describe, specify := "Describe", "Specify"
	if begun {
		describe = "✓ Describe"
	}
	if app.board.In("").Ready() && app.settling() {
		specify = "✓ Specify"
	}
	step(describe, "What the app is, in your words", app.page == onDescribe, func() { app.show(onDescribe) })
	arrow()
	step(specify, "The reply in parts, and the spec that grows from them", app.page == onSpecify && app.specify.scope == "", func() { app.showScope("") })
	ready := "Ready"
	if app.specWritten() {
		ready = "✓ Ready"
	}
	arrow()
	step(ready, "What is still open, the spec in the repository, and every decision made (Ctrl+5)", app.page == onReady, func() { app.show(onReady) })
	arrow()
	scope, iterations := app.specify.scope, app.board.Iterations()
	planned := len(iterations) > 0
	for _, each := range iterations {
		planned = planned && app.board.Planned(each.ID)
	}
	name := "Iterations"
	if planned {
		name = "✓ Iterations"
	}
	step(name, "What is built, and in which order, each planned before it is built (Ctrl+6)", app.page == onSpecify && scope == part.Listed, func() { app.showScope(part.Listed) })
	if len(app.working) > 0 && app.page != onBuild {
		arrow()
		id := app.working[0].build.Iteration
		step(app.buildLabel(id), "What is being built (Ctrl+7)", len(app.working[0].waiting) > 0, func() { app.showBuild(id) })
	}
	app.addWorkSteps(func(label string, tip string, lit bool, run func()) {
		arrow()
		step(label, tip, lit, run)
	})
	row.AddChild(app.flow(&app.stripWidth, steps...))
	return row
}
