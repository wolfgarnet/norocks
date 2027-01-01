package main

import (
	"fmt"
	stdimage "image"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/wolfgarnet/pixframe"
	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/component"
	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
)

const (
	// componentsName is what the window is called where it is opened.
	componentsName = "What it is made of"
	// filesMost is how many files of a component are listed at most.
	filesMost = 200
	// findingOf is what finding the components is called.
	findingOf = "components"
)

// componentsWindow shows what the application consists of, a component at a time, over the
// window.
type componentsWindow struct {
	errands

	app    *app
	ui     *ebitenui.UI
	panel  *widget.Container
	list   *widget.Container
	body   *widget.Container
	scroll *widgets.Scroll
	shows  bool
	// listed are the application's files, and loading brings them.
	listed  *listedFiles
	loading chan *listedFiles
	// files says they are listed for what is on show.
	files bool
	// linger counts how long the user has been at a component, and asked says the last that
	// came was the answer to a question.
	linger int
	asked  bool
	// at is what the body shows, to keep its scroll while it is the same.
	at      string
	bounds  stdimage.Rectangle
	opening bool
	width   slot
	inside  slot
}

type listedFiles struct {
	files []component.File
	more  bool
	err   error
}

func newComponentsWindow(app *app) *componentsWindow {
	shown := &componentsWindow{app: app}
	shown.errands = newErrands(app, shown.rebuild)
	return shown
}

func (shown *componentsWindow) register(window *pixframe.Window) {
	window.AddOverlay(pixframe.Overlay{
		Open: shown.isOpen, Update: shown.update,
		Draw: func(screen *ebiten.Image) { shown.ui.Draw(screen) },
	})
}

func (shown *componentsWindow) isOpen() bool { return shown.shows }

// reset closes it and stops what it was at, as for another project.
func (shown *componentsWindow) reset() {
	shown.stopAll()
	shown.shows, shown.listed, shown.loading, shown.files = false, nil, nil, false
}

// open goes on where the user was. The files are listed anew: they may be others now.
func (shown *componentsWindow) open() {
	app := shown.app
	if app.project.Folder == "" {
		app.window.Notices.Notify("Connect the project to its code first")
		return
	}
	app.leaveEditors()
	shown.shows, shown.opening, shown.at, shown.linger = true, true, "", 0
	shown.load()
	shown.build()
}

func (shown *componentsWindow) close() { shown.shows = false }

func (shown *componentsWindow) load() {
	folder, loading := shown.app.project.Folder, make(chan *listedFiles, 1)
	shown.loading = loading
	go func() {
		paths, more, err := codebase.Files(folder)
		made := &listedFiles{more: more, err: err}
		sizes := codebase.Sizes(folder, paths)
		for index, each := range paths {
			made.files = append(made.files, component.File{Path: each, Size: sizes[index]})
		}
		loading <- made
	}()
}

// theMap is what was found; nil for nothing, or when that was of another folder.
func (shown *componentsWindow) theMap() *component.Map {
	project := shown.app.project
	if project.Components == nil || project.Components.Folder != project.Folder {
		return nil
	}
	return project.Components
}

// known are the files listed last.
func (shown *componentsWindow) known() []component.File {
	if shown.listed == nil {
		return nil
	}
	return shown.listed.files
}

// find has Claude find the components. What was told of those that are as they were is kept.
func (shown *componentsWindow) find() {
	app, files, folder := shown.app, shown.known(), shown.app.project.Folder
	if len(files) == 0 {
		return
	}
	request := prompt.Components(app.describe.editor.GetText(), files, shown.listed.more, folder)
	shown.ask(findingOf, "looking at the code to find what it consists of", request, func(last agent.Event) error {
		made, err := prompt.ReadComponents(last, files)
		if err != nil {
			return err
		}
		made.Folder, made.When = folder, app.now()
		made.Keep(app.project.Components)
		app.project.Components, shown.linger = made, 0
		if !shown.shows {
			app.window.Notices.Notify("What the application consists of is found: More, " + componentsName)
		}
		return nil
	})
}

// componentRun is the name of something done for a component.
func componentRun(one *component.Component, what string) string {
	return "component " + one.Name + "\n" + strings.Join(one.Places, "\n") + "\n" + what
}

// poll takes what Claude has done and the files listed, and has the component told that
// the user stays at.
func (shown *componentsWindow) poll() {
	select {
	case shown.listed = <-shown.loading:
		shown.loading = nil
		shown.rebuild()
	default:
	}
	shown.pollRuns()
	made := shown.theMap()
	if !shown.shows || made == nil || shown.listed == nil {
		return
	}
	one := made.Component()
	if one == nil || one.Telling() != nil || shown.isOn(componentRun(one, tellingOf(one.Level))) {
		return
	}
	if shown.linger++; shown.linger >= lingerTicks && shown.app.running() < asideLimit {
		shown.tell(made, one)
	}
}

func (shown *componentsWindow) filesOf(made *component.Map, one *component.Component) []component.File {
	of, _ := made.Divide(shown.known())
	return of[one]
}

// real keeps the code that is there word for word.
func (shown *componentsWindow) real(spots []part.Spot) []part.Spot {
	var made []part.Spot
	for _, each := range spots {
		if !each.Example && !shown.app.excerpt("", each).gone {
			each.Instead = nil
			made = append(made, each)
		}
	}
	return made
}

// tell has a component told at its level. Its flow chart and its code come the first time.
func (shown *componentsWindow) tell(made *component.Map, one *component.Component) {
	level, does := one.Level, "looking at its code to explain it"
	if one.Known(level) != nil {
		does = "telling it anew: " + strings.ToLower(level.String())
	}
	shown.ask(componentRun(one, tellingOf(level)), does, prompt.TellComponent(made, one, level, shown.filesOf(made, one)), func(last agent.Event) error {
		told, code, err := prompt.ReadComponent(last)
		if err != nil {
			return err
		}
		if one.Flow == nil {
			one.Flow = told.Figure
		}
		told.Figure = nil // it is over the words, whatever the level
		if len(one.Code) == 0 {
			one.Code = shown.real(code)
		}
		one.Tell(level, told)
		return nil
	})
}

func (shown *componentsWindow) level(made *component.Map, one *component.Component, to guide.Level) {
	one.Level = to
	if name := componentRun(one, tellingOf(to)); one.Telling() == nil && shown.runs[name] == nil {
		delete(shown.failures, name)
		shown.tell(made, one)
	}
	shown.build()
}

func (shown *componentsWindow) show(made *component.Map, one *component.Component, way guide.Way) {
	name := componentRun(one, wayOf(way))
	request := prompt.ShowComponent(made, one, way, shown.app.describe.editor.GetText(), shown.filesOf(made, one))
	shown.ask(name, drawnHow[way], request, func(last agent.Event) error {
		picture, whyNot, err := prompt.ReadCard(last, way)
		if err != nil {
			return err
		}
		if picture.Empty() {
			shown.failures[name] = strings.TrimSpace("Claude found nothing to show it with. " + whyNot)
			return nil
		}
		one.Show(picture)
		shown.asked = false
		return nil
	})
}

func (shown *componentsWindow) wayItems(made *component.Map, one *component.Component) []menu.Item {
	return wayItems(&one.Explained, prompt.ComponentWays,
		func(way guide.Way) bool { return shown.runs[componentRun(one, wayOf(way))] != nil },
		func(way guide.Way) { shown.show(made, one, way) })
}

func (shown *componentsWindow) question(made *component.Map, one *component.Component) {
	shown.app.forms.Open(form.Form{
		Title: "Ask about: " + one.Name, Submit: "Ask",
		Fields: []form.Field{{Name: "asked", Label: "What do you want to know?", Hint: "As: what happens if there is no signal?", Required: true}},
	}, func(values form.Values) { shown.askAbout(made, one, oneLine(values["asked"])) })
}

func (shown *componentsWindow) askAbout(made *component.Map, one *component.Component, asked string) {
	request := prompt.AskComponent(made, one, asked, shown.filesOf(made, one))
	shown.ask(componentRun(one, askingOf), "answering: "+brief(asked, 60), request, func(last agent.Event) error {
		told, code, err := prompt.ReadComponent(last)
		if err != nil {
			return err
		}
		one.Thread = append(one.Thread, guide.Exchange{Asked: asked, Telling: *told, Code: shown.real(code)})
		shown.asked = true
		return nil
	})
}

// talkAbout begins a session about a component.
func (shown *componentsWindow) talkAbout(one *component.Component) {
	app := shown.app
	var out strings.Builder
	fmt.Fprintf(&out, "I want to talk about this component of the application: %s\n\n%s\n\n", one.Name, one.Short)
	out.WriteString("Don't plan or change anything unless I ask for it. Say in short what it does, and then ask me what I want to talk about.\n\nIt is made of:\n\n")
	for _, each := range one.Places {
		out.WriteString("- " + each + "\n")
	}
	asked := question.Ask(app.project.Answers, &question.Template{Title: one.Name}, strings.TrimSpace(out.String()), app.now())
	asked.Free = true
	shown.close()
	app.ask(asked)
}

// goTo shows a component: 0 is the whole.
func (shown *componentsWindow) goTo(at int) {
	made := shown.theMap()
	if made == nil || at < 0 || at > len(made.Components) {
		return
	}
	made.At, shown.linger, shown.asked, shown.files = at, 0, false, false
	shown.build()
}

func (shown *componentsWindow) rebuild() {
	if shown.shows {
		shown.build()
	}
}

func (shown *componentsWindow) build() { shown.app.inDialog(shown.make) }

func (shown *componentsWindow) make() {
	app, theme, made := shown.app, shown.app.palette, shown.theMap()
	factor := app.kit.Factor()
	shown.unlabel()
	shown.bounds = app.window.Bounds()
	width := 0
	shown.panel, width = app.overPanel(shown.bounds)
	shown.width.width = width - int(2*talkInset*factor)
	lists := made != nil && width >= int(guideBoth*factor)
	room := shown.width.width
	if lists {
		room -= int((guideList + 20) * factor)
	}
	shown.inside.width = room - int(12*factor)
	shown.body = app.column(12, app.kit.Insets(0, 12, 4, 12))

	header, at := app.column(4, app.kit.InsetsSimple(0)), "nothing"
	header.AddChild(app.wrapped(app.large, componentsName, theme.Strong, &shown.width))
	if made == nil {
		header.AddChild(app.wrapped(app.kit, "Claude looks at the application's code and finds the large components it consists of. Then you go through them one at a time, as simply or as technically as you want. Nothing is changed.", theme.Dim, &shown.width))
		shown.makeNothing()
	} else {
		at = fmt.Sprint("at ", made.At)
		shown.makeHeader(header, made)
		if one := made.Component(); one != nil {
			shown.makeComponent(made, one)
		} else {
			shown.makeWhole(made)
		}
	}
	offset := 0
	if shown.at == at && shown.scroll != nil {
		offset = shown.scroll.Offset()
	}
	shown.at, shown.scroll = at, app.kit.Scroll(shown.body)
	app.selects(shown.body, shown.scroll)
	shown.scroll.ScrollBy(offset)
	var middle widget.PreferredSizeLocateableWidget = shown.scroll
	shown.list = nil
	if lists {
		both := widget.NewContainer(widget.ContainerOpts.Layout(app.kit.GridLayout(20, 0,
			widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{true}))))
		both.AddChild(shown.makeList(made), shown.scroll)
		middle = both
	}
	shown.panel.AddChild(header, middle, app.flow(&shown.width, shown.buttons(made, lists)...))
	shown.ui = app.kit.WindowModal(shown.panel)
}

// makeNothing is what there is before the components are found.
func (shown *componentsWindow) makeNothing() {
	app, theme := shown.app, shown.app.palette
	say := func(text string) {
		shown.body.AddChild(app.wrapped(app.kit, text, theme.Dim, &shown.inside))
	}
	switch {
	case shown.listed == nil:
		say("Listing the files…")
		return
	case shown.listed.err != nil:
		shown.body.AddChild(app.readable(app.kit, sentence(shown.listed.err.Error())+".", theme.Waits, &shown.inside))
		return
	case len(shown.listed.files) == 0:
		say("There are no files yet.")
		return
	}
	shown.addRun(shown.body, &shown.inside, findingOf, shown.find)
	if shown.isOn(findingOf) {
		return
	}
	if app.project.Components != nil {
		say("The components found before are of another folder.")
	}
	count := counted(len(shown.listed.files), "file")
	if shown.listed.more {
		count = "more than " + count
	}
	say("There are " + count + " in " + shortPath(app.project.Folder) + ". It can take a few minutes, and you can close this meanwhile.")
	shown.body.AddChild(app.flow(&shown.inside, app.button("Find the components", "Claude only reads", theme.Accent, theme.OnKind, shown.find)))
}

func (shown *componentsWindow) makeHeader(header *widget.Container, made *component.Map) {
	app, theme := shown.app, shown.app.palette
	header.AddChild(app.wrapped(app.small, "Found by Claude in "+shortPath(made.Folder)+", "+made.When.Local().Format("2 Jan 15:04"), theme.Dim, &shown.width))
	switch {
	case shown.runs[findingOf] != nil:
		header.AddChild(app.wrapped(app.kit, "Claude is looking again. What is here stays until then.", theme.Agent, &shown.width))
	case shown.failures[findingOf] != "":
		header.AddChild(app.wrapped(app.kit, "It couldn't be looked at again. "+shown.failures[findingOf], theme.Waits, &shown.width))
	}
}

func (shown *componentsWindow) makeList(made *component.Map) widget.PreferredSizeLocateableWidget {
	app, theme := shown.app, shown.app.palette
	factor := app.kit.Factor()
	names := &slot{width: int((guideList - 12 - 16 - markSize - 12) * factor)}
	shown.list = app.column(0, app.kit.Insets(0, 12, 0, 0))
	add := func(at int, title string, icon glyph) {
		ink := theme.Dim
		if at == made.At {
			ink = theme.Accent
		}
		app.addListed(shown.list, title, app.icon(icon, ink), at == made.At, names, func() { shown.goTo(at) })
	}
	add(0, "The whole", markSpec)
	for index, each := range made.Components {
		add(index+1, each.Name, markCode)
	}
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(0, 0, widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(int(guideList*factor), 1)),
	)
	holder.AddChild(app.kit.Scroll(shown.list))
	return holder
}

func (shown *componentsWindow) makeWhole(made *component.Map) {
	app, theme := shown.app, shown.app.palette
	app.addFigure(shown.body, made.Figure, nil, &shown.inside)
	shown.body.AddChild(app.markdown(made.About, &shown.inside)...)
	of, left := made.Divide(shown.known())
	inside := &slot{width: shown.inside.width - int(24*app.kit.Factor())}
	for index, each := range made.Components {
		line := app.column(4, app.kit.Insets(12, 12, 8, 8))
		line.AddChild(app.wrapped(app.strong, each.Name, theme.Strong, inside), app.wrapped(app.kit, each.Short, theme.Text, inside))
		if shown.listed != nil {
			says := counted(len(of[each]), "file")
			if len(of[each]) == 0 {
				says = "Its files are gone: look again"
			}
			line.AddChild(app.wrapped(app.small, says, theme.Dim, inside))
		}
		app.pressed(line, func() { shown.goTo(index + 1) })
		shown.body.AddChild(line)
	}
	if len(left) > 0 {
		shown.addFiles("In no component: "+counted(len(left), "file"), "As documents and settings, or what was missed", left)
	}
}

// addFiles is a button that lists files, each to be opened.
func (shown *componentsWindow) addFiles(label string, tip string, files []component.File) {
	app, theme := shown.app, shown.app.palette
	shown.body.AddChild(app.flow(&shown.inside, app.kit.FlatButton(label, tip, func() {
		shown.files = !shown.files
		shown.build()
	})))
	if !shown.files {
		return
	}
	rows := app.column(0, app.kit.InsetsSimple(0))
	inside := &slot{width: shown.inside.width - int(24*app.kit.Factor())}
	for _, each := range files[:min(len(files), filesMost)] {
		line := app.column(0, app.kit.Insets(12, 12, 4, 4))
		line.AddChild(app.wrapped(app.kit, each.Path, theme.Text, inside))
		app.pressed(line, func() {
			shown.close()
			app.lookInto(func() { app.browser.open(question.Place{File: each.Path}) })
		})
		rows.AddChild(line)
	}
	shown.body.AddChild(rows)
	if over := len(files) - filesMost; over > 0 {
		shown.body.AddChild(app.wrapped(app.small, "and "+counted(over, "file")+" more, on the Code page", theme.Dim, &shown.inside))
	}
}

func (shown *componentsWindow) makeComponent(made *component.Map, one *component.Component) {
	app, theme := shown.app, shown.app.palette
	shown.body.AddChild(app.wrapped(app.small, fmt.Sprintf("%d of %d", made.At, len(made.Components)), theme.Dim, &shown.inside),
		app.readable(app.large, one.Name, theme.Strong, &shown.inside), app.readable(app.strong, one.Short, theme.Text, &shown.inside))
	app.addFigure(shown.body, one.Flow, nil, &shown.inside)
	told := one.Telling()
	if told == nil {
		shown.addRun(shown.body, &shown.inside, componentRun(one, tellingOf(one.Level)), func() { shown.tell(made, one) })
		told = one.Known(one.Level)
	}
	if told != nil {
		app.addTelling(shown.body, told, &shown.inside)
	}
	shown.addActions(made, one)
	for _, way := range prompt.ComponentWays {
		shown.addRun(shown.body, &shown.inside, componentRun(one, wayOf(way)), func() { shown.show(made, one, way) })
	}
	shown.addRun(shown.body, &shown.inside, componentRun(one, askingOf), func() { shown.question(made, one) })
	adds := []func(){
		func() { app.addPictures(shown.body, &one.Explained, &shown.inside, shown.build) },
		func() { app.addThread(shown.body, &one.Explained, &shown.inside) },
	}
	if shown.asked {
		slices.Reverse(adds) // what came last is nearest
	}
	for _, add := range adds {
		add()
	}
	if len(one.Code) > 0 {
		shown.body.AddChild(app.wrapped(app.strong, "Where to begin reading it", theme.Strong, &shown.inside))
		app.addCode(shown.body, "", one.Name, one.Code, &shown.inside)
	}
	if files := shown.filesOf(made, one); len(files) > 0 {
		shown.addFiles("Its files · "+fmt.Sprint(len(files)), "Each can be opened on the Code page", files)
	}
}

// addActions are what can be done with a component.
func (shown *componentsWindow) addActions(made *component.Map, one *component.Component) {
	app, theme := shown.app, shown.app.palette
	actions := app.levelButtons(&one.Explained, func(level guide.Level) { shown.level(made, one, level) })
	actions = append(actions,
		app.menuButton("Show it ▼", "Drawn, or as an example", func() []menu.Item { return shown.wayItems(made, one) }),
		app.button("Ask…", "What you want to know about it", theme.Button, theme.Text, func() { shown.question(made, one) }),
		app.kit.FlatButton(talkAboutIt, "A session of its own. Nothing is planned or changed unless you ask for it", func() { shown.talkAbout(one) }))
	shown.body.AddChild(app.wrapped(app.small, "Told now: "+strings.ToLower(one.Level.String()), theme.Dim, &shown.inside), app.flow(&shown.inside, actions...))
}

// buttons are those at the foot.
func (shown *componentsWindow) buttons(made *component.Map, lists bool) []widget.PreferredSizeLocateableWidget {
	app, theme := shown.app, shown.app.palette
	var buttons []widget.PreferredSizeLocateableWidget
	if made != nil {
		if made.At > 0 {
			buttons = append(buttons, app.button("← Back", "The left arrow key", theme.Button, theme.Text, func() { shown.goTo(made.At - 1) }))
		}
		if made.At < len(made.Components) {
			label := "Next →"
			if made.At == 0 {
				label = "Begin →"
			}
			buttons = append(buttons, app.button(label, "The right arrow key", theme.Accent, theme.OnKind, func() { shown.goTo(made.At + 1) }))
		}
		if !lists {
			buttons = append(buttons, app.menuButton(fmt.Sprintf("%d of %d ▼", made.At, len(made.Components)), "All of them", func() []menu.Item { return shown.items(made) }))
		}
		if shown.runs[findingOf] == nil && len(shown.known()) > 0 {
			buttons = append(buttons, app.kit.FlatButton("Look again", "The components are found anew. What was told of one that comes back with the same name and files is kept", shown.find))
		}
	}
	return append(buttons, app.button("Close", "Escape", theme.Button, theme.Text, shown.close))
}

// items is the list of components where there is no room for it.
func (shown *componentsWindow) items(made *component.Map) []menu.Item {
	items := []menu.Item{{Name: "The whole", Run: func() { shown.goTo(0) }}, menu.Separator}
	for index, each := range made.Components {
		items = append(items, menu.Item{Name: each.Name, Run: func() { shown.goTo(index + 1) }})
	}
	return items
}

func (shown *componentsWindow) update() {
	opening, made := shown.opening, shown.theMap()
	shown.opening = false
	switch {
	case !opening && inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		shown.close()
		return
	case made != nil && inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
		shown.goTo(made.At + 1)
	case made != nil && inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
		shown.goTo(made.At - 1)
	}
	if shown.app.window.Bounds() != shown.bounds {
		shown.build()
	}
	shown.ui.Update()
	shown.app.selection.update()
}
