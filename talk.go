package main

import (
	"fmt"
	stdimage "image"
	"image/color"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/textedit/editor"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/sample"
)

// The conversation's sizes before scaling: its own, the height until the
// window has one, and the room inside a bubble's sides together.
const (
	talkWidth  = 780
	talkHeight = 640
	talkInset  = 20
	bubbleRoom = 24
)

// bubbleShare is the most of the width a bubble takes.
const bubbleShare = 0.78

// toTheEnd is further than any conversation scrolls.
const toTheEnd = 1 << 24

// topic is what a conversation is about: a part, or a section of an
// answer.
type topic struct {
	part    *part.Part
	answer  *question.Answer
	section *question.Section
	// said is one thing said about it, where that is meant and not all of it.
	said *part.Exchange
}

// partTopic and sectionTopic name what a conversation is about. A section's is
// its place, as places in an answer don't move.
func partTopic(id string) string { return "part:" + id }

func sectionTopic(answer string, path []int) string {
	key := "section:" + answer
	for _, place := range path {
		key += "/" + strconv.Itoa(place)
	}
	return key
}

// topic finds what a key names; false when it is gone.
func (app *app) topic(key string) (topic, bool) {
	if whole, place, ok := strings.Cut(key, "#"); ok {
		about, found := app.topic(whole)
		count, err := strconv.Atoi(place)
		if !found || err != nil || count < 1 || count > len(about.thread()) {
			return topic{}, false
		}
		about.said = &about.thread()[count-1]
		return about, true
	}
	if id, ok := strings.CutPrefix(key, "part:"); ok {
		found := app.board.Find(id)
		return topic{part: found}, found != nil
	}
	words := strings.Split(strings.TrimPrefix(key, "section:"), "/")
	answer := app.answer(words[0])
	if answer == nil {
		return topic{}, false
	}
	var path []int
	for _, word := range words[1:] {
		place, err := strconv.Atoi(word)
		if err != nil {
			return topic{}, false
		}
		path = append(path, place)
	}
	section := answer.Section(path...)
	return topic{answer: answer, section: section}, section != nil
}

// saidTopic is a key for one thing said in a conversation, by its place.
func saidTopic(key string, place int) string { return key + "#" + strconv.Itoa(place+1) }

// scope is where what it is about belongs; "" for a section, as an answer goes
// by the application's own folder.
func (topic topic) scope() string {
	if topic.part != nil {
		return topic.part.Scope
	}
	return ""
}

func (topic topic) title() string {
	if topic.part != nil {
		return topic.part.Title
	}
	return topic.section.Title
}

func (topic topic) body() string {
	if topic.part != nil {
		return topic.part.Body
	}
	return topic.section.Body
}

func (topic topic) thread() []part.Exchange {
	if topic.part != nil {
		return topic.part.Thread
	}
	return topic.section.Thread
}

// stands says a conclusion can be taken back to it.
func (topic topic) stands() bool { return topic.part == nil || topic.part.Stands() }

// talkFailed is something said with no reply, to try again.
type talkFailed struct {
	said   string
	reason string
}

// talkWindow is a conversation about one thing, over the window.
type talkWindow struct {
	// news is what is new in the conversation.
	news news
	app  *app
	ui   *ebitenui.UI
	// key names what it is about; "" while it is closed.
	key     string
	header  *widget.Container
	bubbles *widget.Container
	scroll  *widgets.Scroll
	footer  *widget.Container
	editor  *editor.Editor
	// draft is the conclusion being edited; nil while there is none.
	draft *editor.Editor
	// drafts are conclusions not taken back yet, suggestions what the
	// agent thinks comes next, and failures what got no reply, by topic.
	drafts      map[string]string
	suggestions map[string][]string
	failures    map[string]talkFailed

	progress   *widget.Text
	bounds     stdimage.Rectangle
	scrollWait int
	// opening keeps the key that opened it from acting in it.
	opening bool
	// problem says why something wasn't sent or taken.
	problem string

	width slot
	half  slot
}

func newTalkWindow(app *app) *talkWindow {
	return &talkWindow{app: app, drafts: map[string]string{}, suggestions: map[string][]string{}, failures: map[string]talkFailed{}}
}

func (talk *talkWindow) register(window *pixframe.Window) {
	window.AddOverlay(pixframe.Overlay{
		Open:   talk.isOpen,
		Update: talk.update,
		Draw:   func(screen *ebiten.Image) { talk.ui.Draw(screen) },
		TextBox: func(point stdimage.Point) bool {
			for _, each := range talk.editors() {
				if point.In(each.GetWidget().Rect) {
					return true
				}
			}
			return false
		},
	})
}

func (talk *talkWindow) isOpen() bool { return talk.key != "" }

// editors are those on show.
func (talk *talkWindow) editors() []*editor.Editor {
	switch {
	case !talk.isOpen():
		return nil
	case talk.draft != nil:
		return []*editor.Editor{talk.draft}
	}
	return []*editor.Editor{talk.editor}
}

// reset closes it and forgets, as for another project.
func (talk *talkWindow) reset() {
	talk.key, talk.draft = "", nil
	clear(talk.drafts)
	clear(talk.suggestions)
	clear(talk.failures)
}

// waiting are the conclusions not taken back yet, the one being edited as it
// is now.
func (talk *talkWindow) waiting() map[string]string {
	conclusions := maps.Clone(talk.drafts)
	if talk.isOpen() && talk.draft != nil {
		conclusions[talk.key] = talk.draft.GetText()
	}
	return conclusions
}

// addWaiting says on a card that a conclusion about it isn't used yet, or that
// a chart of it is being made.
func (app *app) addWaiting(onto *widget.Container, key string, room *slot) {
	about, ok := app.topic(key)
	if _, waits := app.talk.drafts[key]; ok && waits && about.stands() {
		onto.AddChild(app.wrapped(app.kit, "Conclusion waiting: not used yet", app.palette.Requirement, room))
	}
	app.addDrawing(onto, key, room)
	app.addDrawing(onto, codeOf(key), room)
	app.addDrawing(onto, sketchOf(key), room)
}

// forget drops what is kept about topics whose keys begin so.
func (talk *talkWindow) forget(prefix string) {
	begins := func(key string) bool { return strings.HasPrefix(key, prefix) }
	maps.DeleteFunc(talk.drafts, func(key string, _ string) bool { return begins(key) })
	maps.DeleteFunc(talk.suggestions, func(key string, _ []string) bool { return begins(key) })
	maps.DeleteFunc(talk.failures, func(key string, _ talkFailed) bool { return begins(key) })
}

// open shows the conversation about something.
func (talk *talkWindow) open(key string) {
	app := talk.app
	if _, ok := app.topic(key); !ok {
		return
	}
	app.leaveEditors()
	talk.key, talk.draft, talk.problem, talk.opening = key, nil, "", true
	var options editor.Options
	app.inDialog(func() { options = app.editorOptions("Write to the agent. Enter sends, Shift+Enter adds a line.") })
	options.Submit = func(string) { talk.send() }
	options.MaxLines = 5
	app.inDialog(func() { talk.editor = app.editor(options) })
	talk.build()
	app.focusSoon(talk.editor)
}

// begin opens the conversation about something and says something in it.
func (talk *talkWindow) begin(key string, said string) {
	talk.open(key)
	if !talk.isOpen() {
		return
	}
	if _, held := talk.drafts[key]; held {
		talk.say("Take this conclusion back, or keep talking, and then ask: " + said)
		return
	}
	if !talk.start(said) {
		talk.editor.SetText(said) // to send once it can be
	}
}

// starters are the messages to begin a conversation about something with,
// the user's own questions about a part of the kind among them.
func (app *app) starters(key string, kind part.Kind) []menu.Item {
	var items []menu.Item
	for _, each := range question.Starters {
		items = append(items, menu.Item{Name: each, Run: func() { app.talk.begin(key, each) }})
	}
	if app.canDraw(key) {
		items = append(items, menu.Item{Name: "Show it as a chart", Run: func() { app.draw(key, key) }})
	}
	if app.canSketch(key) {
		items = append(items, menu.Item{Name: "Show it as a sketch of a screen", Run: func() { app.sketch(key, "") }})
	}
	if app.canShowCode(key) {
		items = append(items, menu.Item{Name: "Show me in the code", Run: func() { app.showCode(key) }})
	}
	if app.canShowImages(key) {
		items = append(items, menu.Item{Name: "Show me its images", Run: func() { app.showImages(key) }})
	}
	var own []menu.Item
	for _, each := range app.questions.For(kind) {
		if each.Input == "" {
			own = append(own, menu.Item{Name: each.Name(), Run: func() { app.talk.begin(key, each.Name()) }})
		}
	}
	if len(own) > 0 {
		items = append(items, menu.Item{Name: "Your questions", Items: own})
	}
	items = append(items, menu.Item{Name: "Write your own…", Run: func() { app.talk.open(key) }})
	return append(items, menu.Item{Name: "Make this a guard rail…", Run: func() { app.railFrom(key) }})
}

// onRightPress runs something with where a widget was pressed by the right
// button.
func onRightPress(target *widget.Container, run func(point stdimage.Point)) {
	target.GetWidget().MouseButtonPressedEvent.AddHandler(func(event any) {
		if pressed, ok := event.(*widget.WidgetMouseButtonPressedEventArgs); ok && pressed.Button == ebiten.MouseButtonRight {
			if point := target.GetWidget().Rect.Min.Add(stdimage.Pt(pressed.OffsetX, pressed.OffsetY)); !figureUnder(target, point) {
				run(point)
			}
		}
	})
}

// doubleSoon is how soon after a press another makes it a double one.
const doubleSoon = 400 * time.Millisecond

// pressed is what was last pressed, by what a conversation about it is called:
// a card can be made again between two presses.
type pressed struct {
	key  string
	when time.Time
}

// talksOnDouble opens the conversation about something when it is pressed
// twice. What it holds to press or write in keeps its own presses, as do the
// widgets in below.
func (app *app) talksOnDouble(target *widget.Container, key string, below func() []*widget.Container) {
	target.GetWidget().MouseButtonPressedEvent.AddHandler(func(event any) {
		press, ok := event.(*widget.WidgetMouseButtonPressedEventArgs)
		if !ok || press.Button != ebiten.MouseButtonLeft {
			return
		}
		point := target.GetWidget().Rect.Min.Add(stdimage.Pt(press.OffsetX, press.OffsetY))
		if takesPress(target, point) {
			app.lastPress = pressed{}
			return
		}
		if below != nil {
			for _, each := range below() {
				if point.In(each.GetWidget().Rect) {
					return
				}
			}
		}
		last := app.lastPress
		app.lastPress = pressed{key: key, when: app.now()}
		if last.key == key && app.now().Sub(last.when) < doubleSoon {
			app.lastPress = pressed{}
			app.talk.open(key)
		}
	})
}

// takesPress says something in a container that is pressed or written in is at
// a point.
func takesPress(within holder, point stdimage.Point) bool {
	for _, each := range within.Children() {
		if !point.In(each.GetWidget().Rect) {
			continue
		}
		switch each := each.(type) {
		case *widget.Button, *editor.Editor:
			return true
		case holder:
			if takesPress(each, point) {
				return true
			}
		}
	}
	return false
}

// holder is anything with widgets in it.
type holder interface {
	Children() []widget.PreferredSizeLocateableWidget
}

// close keeps the conversation as it is; nothing comes of it.
func (talk *talkWindow) close() {
	talk.app.leaveEditors()
	if talk.draft != nil {
		talk.drafts[talk.key] = talk.draft.GetText()
	}
	talk.key, talk.draft = "", nil
	talk.app.refresh()
}

// build makes the frame, as large as the window lets it be.
func (talk *talkWindow) build() { talk.app.inDialog(talk.make) }

func (talk *talkWindow) make() {
	app, theme := talk.app, talk.app.palette
	factor := app.kit.Factor()
	talk.bounds = app.window.Bounds()
	width, height := int(talkWidth*factor), int(talkHeight*factor)
	if !talk.bounds.Empty() {
		width = min(width, int(float64(talk.bounds.Dx())*modalRoom))
		height = int(float64(talk.bounds.Dy()) * modalRoom)
	}
	talk.width.width = width - int(2*talkInset*factor)
	panel := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(0, 8,
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
			widget.GridLayoutOpts.Padding(app.kit.InsetsSimple(talkInset)),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(width, height)),
	)
	app.kit.Background(panel, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Background, theme.Accent, int(cardRadius*scale), int(5*scale))
	})
	talk.header = app.column(8, app.kit.InsetsSimple(0))
	talk.bubbles = app.column(8, app.kit.Insets(0, 12, 4, 4))
	talk.scroll = app.kit.Scroll(talk.bubbles)
	app.selects(talk.bubbles, talk.scroll)
	talk.footer = app.column(8, app.kit.InsetsSimple(0))
	panel.AddChild(talk.header, talk.scroll, talk.footer)
	talk.ui = app.kit.WindowModal(panel)
	talk.rebuild()
	talk.scrollWait = scrollTicks
}

// update runs while it is the top overlay.
func (talk *talkWindow) update() {
	opening := talk.opening
	talk.opening = false
	if !opening && inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		talk.close()
		return
	}
	if talk.app.window.Bounds() != talk.bounds {
		talk.build()
	}
	talk.ui.Update()
	talk.app.selection.update()
	if talk.scrollWait > 0 {
		if talk.scrollWait--; talk.scrollWait == 0 {
			talk.scroll.ScrollBy(toTheEnd)
		}
	}
	if run := talk.app.talks[talk.key]; run != nil && talk.progress != nil {
		if now := talk.thinking(run); talk.progress.Label != now {
			talk.progress.Label = now
			talk.app.relayout()
		}
	}
}

func (talk *talkWindow) thinking(run *asking) string {
	doing := "Thinking"
	switch {
	case run.concludes:
		doing = "Writing what you came to"
	case run.partial.Len() > 0:
		doing = "Writing"
	case run.activity != "":
		doing = run.activity
	}
	return fmt.Sprintf("%s… %d s", doing, talk.app.seconds(run))
}

// rebuild shows the conversation as it is.
func (talk *talkWindow) rebuild() { talk.app.inDialog(talk.renew) }

func (talk *talkWindow) renew() {
	if !talk.isOpen() {
		talk.news.forget()
		return
	}
	talk.news.begin(talk.key)
	app, theme := talk.app, talk.app.palette
	about, ok := app.topic(talk.key)
	if !ok {
		talk.key, talk.draft = "", nil
		return
	}
	offset := talk.scroll.Offset()
	for _, each := range []*widget.Container{talk.header, talk.bubbles, talk.footer} {
		each.RemoveChildren()
	}
	talk.progress = nil

	colour, name := color.Color(theme.Accent), "Section"
	if about.part != nil {
		colour, name = theme.kind(about.part.Kind), about.part.Kind.String()
	}
	talk.header.AddChild(
		app.flow(&talk.width, app.pill(name, colour, theme.OnKind)),
		app.wrapped(app.strong, about.title(), theme.Strong, &talk.width),
	)

	if about.body() != "" {
		talk.bubble(about.body(), mix(theme.Raised, theme.Background, 0.5), theme.Dim, false)
	}
	if about.part != nil && about.part.Proposal != nil {
		talk.bubble(changeText(about.part), mix(theme.Agent, theme.Background, 0.12), theme.Text, false)
	}
	run := app.talks[talk.key]
	failure, failed := talk.failures[talk.key]
	if len(about.thread()) == 0 && run == nil && !failed {
		talk.bubbles.AddChild(app.wrapped(app.kit, "Ask, object, or think aloud. Nothing said here changes anything until you take a conclusion back.", theme.Dim, &talk.width))
	}
	for index := range about.thread() {
		talk.said(about.thread()[index].Asked)
		talk.reply(about, index)
	}
	switch {
	case run != nil:
		if !run.concludes {
			talk.said(run.asked)
		}
		holder := app.wrapped(app.kit, talk.thinking(run), theme.Dim, &talk.width)
		talk.progress, _ = holder.Children()[0].(*widget.Text)
		talk.bubbles.AddChild(app.ends(app.dots(theme.Agent), holder, app.column(0, app.kit.InsetsSimple(0))))
	case failed:
		if failure.said != "" {
			talk.said(failure.said)
		}
		talk.bubbles.AddChild(
			app.wrapped(app.kit, "No reply: "+failure.reason, theme.Risk, &talk.width),
			app.flow(&talk.width,
				app.button("Try again", "", theme.Accent, theme.OnKind, func() { talk.start(failure.said) }),
				app.button("Never mind", "", theme.Button, theme.Text, func() {
					delete(talk.failures, talk.key)
					talk.rebuild()
				}),
			),
		)
	}
	talk.scroll.ScrollBy(offset - talk.scroll.Offset())
	if text, ok := talk.drafts[talk.key]; ok && about.stands() {
		talk.makeConclusion(about, text)
		return
	}
	talk.makeFooter(about, run != nil)
}

// changeText is what a choice about a change is between, to have in sight while
// it is talked over.
func changeText(shown *part.Part) string {
	var out strings.Builder
	before := "It says now"
	if shown.Decided() {
		before = "You decided"
	}
	fmt.Fprintf(&out, "**%s:** %s\n\n", before, decided(shown))
	if version := shown.Proposal.Version; version != nil {
		fmt.Fprintf(&out, "**The change:** %s\n\n%s", version.Title, version.Body)
	}
	for _, piece := range shown.Proposal.Pieces {
		fmt.Fprintf(&out, "- %s\n", piece.Title)
	}
	return strings.TrimSpace(out.String())
}

// said is a bubble of the user's own.
func (talk *talkWindow) said(value string) {
	fill, ink := talk.app.yours(value)
	talk.bubble(value, fill, ink, true)
}

// reply is what the agent said, with its chart, or a way to get one.
func (talk *talkWindow) reply(about topic, place int) {
	app, each, key := talk.app, &about.thread()[place], saidTopic(talk.key, place)
	shown := each.Reply
	if each.Figure != nil {
		shown = withoutDrawings(shown)
	}
	talk.bubble(shown, app.palette.Raised, app.palette.Text, false)
	if len(each.Code) > 0 {
		app.comesIn(talk.bubbles, 12, talk.news.came("code "+key), func(onto *widget.Container) { app.addCode(onto, about.scope(), each.Asked, each.Code, &talk.width) })
	}
	if each.Figure != nil {
		inside := &slot{width: max(0, talk.width.width-int(12*app.kit.Factor()))}
		app.comesIn(talk.bubbles, 12, talk.news.came("chart "+key), func(onto *widget.Container) { app.addFigure(onto, each.Figure, nil, inside) })
		return
	}
	app.addDrawing(talk.bubbles, key, &talk.width)
	last := place == len(about.thread())-1 && app.talks[talk.key] == nil
	if app.canDraw(key) && (last || withoutDrawings(shown) != shown) {
		talk.bubbles.AddChild(app.flow(&talk.width, app.small.FlatButton("Show it as a chart", "Claude draws what is quicker to see than to read", func() { app.draw(key, key) })))
	}
}

// bubble adds a message to the conversation.
func (talk *talkWindow) bubble(value string, fill color.Color, ink color.Color, mine bool) {
	app := talk.app
	app.comesIn(talk.bubbles, 12, talk.news.came(fmt.Sprint(mine, value)), func(onto *widget.Container) {
		message := app.bubble(float64(talk.width.width)-12*app.kit.Factor(), value, fill, ink, mine)
		app.copies(message, func() string { return value })
		onto.AddChild(message)
	})
}

// makeFooter is what can be said, and how it can end.
func (talk *talkWindow) makeFooter(about topic, running bool) {
	app, theme := talk.app, talk.app.palette
	talk.draft = nil
	if suggested := talk.suggestions[talk.key]; len(suggested) > 0 && !running {
		var next []widget.PreferredSizeLocateableWidget
		for index, each := range suggested {
			tint := mix(theme.kind(part.Kinds[index%len(part.Kinds)]), theme.Background, 0.18)
			next = append(next, app.button(each, "Says this", tint, theme.Text, func() { talk.start(each) }))
		}
		talk.footer.AddChild(app.flow(&talk.width, next...))
	}
	talk.footer.AddChild(talk.editor)
	if talk.problem != "" {
		talk.footer.AddChild(app.wrapped(app.kit, talk.problem, theme.Risk, &talk.width))
	}
	concludes := false
	buttons := []widget.PreferredSizeLocateableWidget{app.button("Send", "Enter", theme.Accent, theme.OnKind, talk.send)}
	if running {
		buttons = []widget.PreferredSizeLocateableWidget{app.button("Stop", "", theme.Button, theme.Text, talk.stop)}
	} else if len(about.thread()) > 0 && about.stands() {
		concludes = true
		buttons = append(buttons, app.button("Write a conclusion…", "Claude writes what you came to, for you to edit", theme.Requirement, theme.OnKind, talk.conclude))
	}
	buttons = append(buttons, app.button("Close, change nothing", "Escape. The conversation is kept", theme.Button, theme.Text, talk.close))
	talk.footer.AddChild(app.flow(&talk.width, buttons...))
	if about.part != nil && about.part.Proposal != nil {
		talk.addAnswers(about.part)
	}
	if concludes {
		talk.footer.AddChild(app.wrapped(app.small, "With a conclusion, you choose what happens to the "+about.noun()+" afterwards.", theme.Dim, &talk.width))
	}
}

// addAnswers has a change settled from the conversation about it.
func (talk *talkWindow) addAnswers(shown *part.Part) {
	app, theme := talk.app, talk.app.palette
	settle := func(name string, make func() error) func() {
		return func() {
			if err := app.change(name, make); err != nil {
				talk.say(sentence(err.Error()))
				return
			}
			talk.close()
		}
	}
	yes, no := changeAnswers(shown)
	talk.footer.AddChild(
		app.wrapped(app.strong, "Or decide now", theme.Strong, &talk.width),
		app.flow(&talk.width,
			app.button(yes, "Takes the change, and closes this", theme.Button, theme.Text, settle("Use the change", func() error { return app.useChange(shown) })),
			app.button(no, "Turns the change down, and closes this. Claude is told", theme.Button, theme.Text, settle("Refuse the change", func() error { return app.board.Refuse(shown.ID) })),
		),
	)
}

// noun is what the user knows it as.
func (about topic) noun() string {
	if about.part != nil {
		return "card"
	}
	return "section"
}

// makeConclusion shows what the thing says now beside the conclusion, to
// edit and take back.
func (talk *talkWindow) makeConclusion(about topic, conclusion string) {
	app, theme := talk.app, talk.app.palette
	if talk.draft == nil {
		options := app.editorOptions("The conclusion. The first line is its title.")
		options.MaxLines = 9
		talk.draft = app.editor(options)
		talk.draft.SetText(conclusion)
		app.focusSoon(talk.draft)
	}
	now := app.column(8, app.kit.InsetsSimple(12))
	app.kit.Background(now, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Raised, theme.Dim, int(pieceRadius*scale), int(3*scale))
	})
	now.AddChild(
		app.wrapped(app.kit, "Now", theme.Dim, &talk.half),
		app.wrapped(app.strong, cut(about.title(), 160), theme.Strong, &talk.half),
	)
	if about.body() != "" {
		now.AddChild(app.wrapped(app.kit, cut(about.body(), 240), theme.Text, &talk.half))
	}
	instead := app.column(8, app.kit.InsetsSimple(12))
	instead.AddChild(app.wrapped(app.kit, "What you came to: edit it freely", theme.Requirement, &talk.half), talk.draft)
	sides := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(8, 0,
			widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{true, true}, []bool{true}),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	sides.AddChild(now, instead)
	talk.footer.AddChild(sides)
	if talk.problem != "" {
		talk.footer.AddChild(app.wrapped(app.kit, talk.problem, theme.Risk, &talk.width))
	}

	noun := about.noun()
	asks := "What should happen to the " + noun + "?"
	if about.part != nil && about.part.Allows(part.Answer) {
		asks += " Only “Use it as my answer” settles it."
	}
	talk.footer.AddChild(app.wrapped(app.strong, asks, theme.Strong, &talk.width))
	var buttons []widget.PreferredSizeLocateableWidget
	take := func(label string, tip string, how func(title string, body string) error) {
		fill, ink := theme.Button, theme.Text
		if len(buttons) == 0 {
			fill, ink = theme.Requirement, theme.OnKind
		}
		buttons = append(buttons, app.button(label, tip, fill, ink, func() { talk.takeBack(how) }))
	}
	if about.part != nil && about.part.Allows(part.Answer) {
		take("Use it as my answer", "Settles the question", func(title string, body string) error {
			return app.change("Answer", func() error { return app.board.Answer(about.part.ID, strings.TrimSpace(title+"\n"+body)) })
		})
	}
	if about.part != nil && about.part.Proposal != nil && insteadIn(about.part) {
		take("I want this instead", "Neither the change nor what there was: this is what you decide", func(title string, body string) error {
			return app.change("Answer", func() error { return app.inWords(about.part, strings.TrimSpace(title+"\n"+body)) })
		})
	}
	if about.part == nil || about.part.Proposal == nil {
		take("Change the "+noun+" to this", "What it said before is kept", func(title string, body string) error {
			if about.part == nil {
				about.section.Rewrite(title, body)
				return nil
			}
			return app.change("Take the conclusion", func() error { return app.board.Rewrite(about.part.ID, title, body) })
		})
	}
	take("Put it under the "+noun, "The "+noun+" stays as it is", func(title string, body string) error {
		if about.part == nil {
			about.section.Under = append(about.section.Under, question.Section{Title: title, Body: body})
			return nil
		}
		text := title
		if body != "" {
			text = strings.TrimRight(title, ".") + ": " + body
		}
		return app.change("Take the conclusion", func() error { return app.board.Conclude(about.part.ID, text) })
	})
	buttons = append(buttons, app.button("Keep talking", "Drops this conclusion", theme.Button, theme.Text, func() {
		app.leaveEditors()
		delete(talk.drafts, talk.key)
		talk.draft, talk.problem = nil, ""
		talk.rebuild()
		app.focusSoon(talk.editor)
	}), app.button("Decide later", "Escape. The conclusion waits on the "+noun, theme.Button, theme.Text, talk.close))
	talk.footer.AddChild(app.flow(&talk.width, buttons...))
}

// takeBack takes the conclusion to what the conversation is about, and
// closes it.
func (talk *talkWindow) takeBack(how func(title string, body string) error) {
	title, body, _ := strings.Cut(strings.TrimSpace(talk.draft.GetText()), "\n")
	if title = strings.TrimSpace(title); title == "" {
		talk.say("Write the conclusion first.")
		return
	}
	if err := how(title, strings.TrimSpace(body)); err != nil {
		talk.say(sentence(err.Error()))
		return
	}
	key := talk.key
	talk.close()
	delete(talk.drafts, key)
	if id, ok := strings.CutPrefix(key, "part:"); ok {
		talk.app.specify.picked, talk.app.specify.scrollWait = id, scrollTicks
	}
	talk.app.refresh()
}

// say shows why something couldn't be done.
func (talk *talkWindow) say(problem string) {
	if talk.draft != nil {
		talk.drafts[talk.key] = talk.draft.GetText()
	}
	talk.problem = problem
	talk.rebuild()
}

// send says what is written.
func (talk *talkWindow) send() {
	said := strings.TrimSpace(talk.editor.GetText())
	if said == "" || talk.app.talks[talk.key] != nil {
		return
	}
	if talk.start(said) {
		talk.editor.SetText("")
	}
}

// conclude asks for what the conversation came to.
func (talk *talkWindow) conclude() { talk.start("") }

// start asks the agent to reply to what is said, or, to nothing, to
// conclude. False says it wasn't taken.
func (talk *talkWindow) start(said string) bool {
	app := talk.app
	about, ok := app.topic(talk.key)
	if !ok || app.talks[talk.key] != nil {
		return false
	}
	if app.busy() {
		talk.say(fmt.Sprintf("The agent is working on %d things: wait for one.", asideLimit))
		return false
	}
	talk.problem = ""
	delete(talk.failures, talk.key)
	talk.scrollWait = scrollTicks
	if app.demo {
		if said == "" {
			talk.drafts[talk.key] = sample.Conclusion(about.title())
		} else {
			app.heard(talk.key, said, prompt.Said{Reply: sample.NoAgent, Next: sample.Suggestions})
		}
		talk.rebuild()
		return true
	}
	var subject prompt.Subject
	if about.part != nil {
		subject = prompt.OfPart(app.toldIn(about.part.Scope), about.part.ID)
	} else {
		subject = prompt.OfSection(about.answer, about.section, app.describe.editor.GetText(), app.board.Spec(app.project.SpecTitle()), app.project.Folder)
	}
	request := prompt.Conclude(subject)
	if said != "" {
		request = prompt.Talk(subject, said, app.questions.HowTo(said))
	}
	run, err := app.start(request, app.project.Materials)
	if err != nil {
		talk.failures[talk.key] = talkFailed{said: said, reason: sentence(err.Error())}
	} else {
		run.asked, run.concludes = said, said == ""
		app.talks[talk.key] = run
	}
	app.refresh()
	return true
}

func (talk *talkWindow) stop() {
	run := talk.app.talks[talk.key]
	if run == nil {
		return
	}
	run.cancel()
	delete(talk.app.talks, talk.key)
	if !run.concludes {
		talk.failures[talk.key] = talkFailed{said: run.asked, reason: "You stopped it."}
	}
	talk.app.refresh()
}

// heard adds something said and its reply to a conversation.
func (app *app) heard(key string, said string, reply prompt.Said) {
	about, ok := app.topic(key)
	if !ok {
		return
	}
	exchange := part.Exchange{Asked: said, Reply: reply.Reply, Figure: reply.Figure, Code: reply.Code}
	if about.part != nil {
		about.part.Thread = append(about.part.Thread[:len(about.part.Thread):len(about.part.Thread)], exchange)
	} else {
		about.section.Thread = append(about.section.Thread, exchange)
	}
	app.talk.suggestions[key] = reply.Next
	if reply.Spoiled {
		app.undrawn[saidTopic(key, max(0, len(about.thread())-1))] = "It came with a chart that can't be drawn. Ask for it again below."
	}
}

// finishTalk takes the agent's reply in a conversation, on show or not.
func (app *app) finishTalk(key string, run *asking, last agent.Event) {
	delete(app.talks, key)
	about, ok := app.topic(key)
	if !ok {
		app.window.Notices.Notify("What you talked about is gone")
		return
	}
	said, conclusion, err := prompt.Said{}, "", last.Err
	switch {
	case err != nil:
	case run.concludes:
		conclusion, err = prompt.ReadConclusion(last)
	default:
		said, err = prompt.ReadTalk(last)
	}
	switch {
	case err != nil:
		app.talk.failures[key] = talkFailed{said: run.asked, reason: app.explain(err)}
	case run.concludes:
		app.talk.drafts[key] = conclusion
	default:
		app.heard(key, run.asked, said)
	}
	if app.talk.key == key {
		app.talk.scrollWait = scrollTicks
	} else {
		app.window.Notices.Notify("A reply about: " + cut(about.title(), 60))
	}
	app.refresh()
}

// talkLabel is the button that opens a conversation: how much was said.
func (app *app) talkLabel(key string, thread []part.Exchange) string {
	switch {
	case app.talks[key] != nil:
		return "Discuss · replying…"
	case len(thread) > 0:
		return "Discuss · " + counted(2*len(thread), "message")
	}
	return "Discuss…"
}
