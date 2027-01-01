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
	"github.com/wolfgarnet/pixframe/history"
	"github.com/wolfgarnet/pixframe/keys"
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
	// listedStep is how far in the parts of a component are in the list, down to listedDeep.
	listedStep = 12
	listedDeep = 4
)

// componentsWindow shows what the application consists of, a component at a time, over the
// window.
type componentsWindow struct {
	errands

	app *app
	// steps are what the user changed here, to be undone here.
	steps  history.History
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
	// images says all images of what is on show are shown, and not only some.
	images bool
	// worked are the files of each component while the window is made: it asks for them often.
	worked map[*component.Component][]component.File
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
	// sums tell the files of what was told from what they were.
	sums map[string]string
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
	shown.steps.Clear()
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
	app.lookAtImages()
	shown.build()
}

func (shown *componentsWindow) close() { shown.shows = false }

func (shown *componentsWindow) load() {
	folder, loading := shown.app.project.Folder, make(chan *listedFiles, 1)
	shown.loading = loading
	var seen []string
	if made := shown.theMap(); made != nil {
		seen = made.SeenPaths()
	}
	go func() {
		paths, more, err := codebase.Files(folder)
		made := &listedFiles{more: more, err: err}
		sizes := codebase.Sizes(folder, paths)
		for index, each := range paths {
			made.files = append(made.files, component.File{Path: each, Size: sizes[index]})
		}
		made.sums = codebase.Sums(folder, seen)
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
	request := prompt.Components(app.describe.editor.GetText(), files, shown.listed.more, usersOwn(shown.theMap(), nil), folder)
	shown.ask(findingOf, "looking at the code to find what it consists of", request, func(last agent.Event) error {
		made, err := prompt.ReadComponents(last, files)
		if err != nil {
			return err
		}
		made.Folder, made.When = folder, app.now()
		shown.linger = 0
		delete(shown.failures, joinsRun(nil))
		if now := app.project.Components; now == nil || now.Folder != folder {
			shown.steps.Clear()
			made.Settled(files)
			if now != nil {
				made.LastID = now.LastID // sessions may be about those
			}
			made.Number()
			app.project.Components = made
		} else {
			back := now.Shape()
			outcome := shown.took(now, nil, made.Components)
			now.Settled(files) // Claude has seen them all
			if outcome == component.Replaced {
				now.About, now.Figure = made.About, made.Figure
				shown.canUndo("Look again", now, back)
			}
			now.When = made.When
		}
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
		if made := shown.theMap(); made != nil {
			made.Number() // for one from before they had any
			if made.Left == nil && shown.listed.err == nil {
				made.Settled(shown.known())
			}
		}
		shown.rebuild()
	default:
	}
	shown.pollRuns()
	made := shown.theMap()
	if !shown.shows || made == nil || shown.listed == nil {
		return
	}
	one := made.Component()
	tells := one != nil && one.Telling() == nil && !shown.isOn(componentRun(one, tellingOf(one.Level)))
	if !tells && !shown.joinsDue(made, one) {
		return
	}
	if shown.linger++; shown.linger < lingerTicks || shown.app.running() >= asideLimit {
		return
	}
	if tells {
		shown.tell(made, one)
	} else {
		shown.join(made, one)
	}
}

func (shown *componentsWindow) filesOf(made *component.Map, one *component.Component) []component.File {
	if shown.worked == nil {
		return made.Files(one, shown.known())
	}
	files, known := shown.worked[one]
	if !known {
		holder, beside := made.Beside(one)
		within := shown.known()
		if holder != nil {
			within = shown.filesOf(made, holder)
		}
		of := component.Among(beside, within)
		for _, each := range beside {
			shown.worked[each] = of[each]
		}
		files = of[one]
	}
	return files
}

// insideOf is what looking inside a component is called.
const insideOf = "inside"

// lookInside has a component divided into its parts. Those found before that come back are
// kept as they are.
func (shown *componentsWindow) lookInside(made *component.Map, one *component.Component) {
	files, folder := shown.filesOf(made, one), made.Folder
	shown.ask(componentRun(one, insideOf), "looking inside it", prompt.Inside(made, one, files, usersOwn(made, one)), func(last agent.Event) error {
		parts, why, err := prompt.ReadInside(last, one, files, func(file string, name string) bool { return codebase.Names(folder, file, name) })
		if err != nil {
			return err
		}
		if len(parts) == 0 {
			if one.Whole = why; len(one.Parts) > 0 {
				app := shown.app
				app.window.Notices.Notify("Claude finds no parts in it now. Those there are stay")
			}
			return nil
		}
		if back := made.Shape(); shown.took(made, one, parts) == component.Replaced {
			one.Whole = ""
			delete(shown.failures, joinsRun(one))
			shown.canUndo("Look inside", made, back)
		}
		return nil
	})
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
	shown.tellOf(made, one, false, nil)
}

// tellOf is tell, or has all told anew, with the files that changed since. What was told
// before stays until there is something in its place.
func (shown *componentsWindow) tellOf(made *component.Map, one *component.Component, anew bool, changed []string) {
	files := shown.filesOf(made, one)
	level, does := one.Level, "looking at its code to explain it"
	if one.Known(level) != nil {
		does = "telling it anew: " + strings.ToLower(level.String())
	}
	if anew {
		does = "looking at its code as it is now"
	}
	// As they are before Claude reads them: what is changed meanwhile is then seen.
	var seen chan map[string]string
	if folder := made.Folder; len(one.Told) == 0 || anew {
		seen = make(chan map[string]string, 1)
		go func() { seen <- codebase.Sums(folder, listPaths(files)) }()
	}
	shown.ask(componentRun(one, tellingOf(level)), does, prompt.TellComponent(made, one, level, files, anew, changed), func(last agent.Event) error {
		told, code, err := prompt.ReadComponent(last)
		if err != nil {
			return err
		}
		if anew {
			one.Anew()
		}
		if seen != nil {
			shown.saw(one, <-seen)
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
	if way == guide.Imaged {
		request = prompt.ShowImages(prompt.ComponentSaid(one), shown.app.imagesThere(), made.Folder)
	}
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
		func(way guide.Way) bool {
			return way == guide.Imaged && len(shown.app.imagesThere()) == 0 || shown.runs[componentRun(one, wayOf(way))] != nil
		},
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
		out.WriteString("- " + strings.Replace(each, "#", ": ", 1) + "\n")
	}
	asked := question.Ask(app.project.Answers, &question.Template{Title: one.Name}, strings.TrimSpace(out.String()), app.now())
	asked.Free, asked.Component = true, one.ID
	shown.close()
	app.ask(asked)
}

// goTo shows one of those beside the one on show: 1 is the first, and 0 what they are in.
func (shown *componentsWindow) goTo(at int) {
	made := shown.theMap()
	if made == nil {
		return
	}
	holder, beside := made.Beside(made.Component())
	switch {
	case at == 0:
		shown.goOn(made, holder)
	case at > 0 && at <= len(beside):
		shown.goOn(made, beside[at-1])
	}
}

// goOn shows a component, or for nil the whole.
func (shown *componentsWindow) goOn(made *component.Map, one *component.Component) {
	made.Show(one)
	shown.linger, shown.asked, shown.files, shown.images = 0, false, false, false
	shown.build()
}

// placeOf is where a component is among those beside it, and how many they are. The whole is
// before the first.
func placeOf(made *component.Map, one *component.Component) (int, int) {
	_, beside := made.Beside(one)
	return slices.Index(beside, one) + 1, len(beside)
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
	shown.worked = map[*component.Component][]component.File{}
	defer func() { shown.worked = nil }()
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
		at = "at"
		for _, each := range made.Way(made.Component()) {
			at += "\n" + each.Name
		}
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
	shown.list = app.column(0, app.kit.Insets(0, 12, 0, 0))
	now := made.Component()
	way := made.Way(now)
	add := func(one *component.Component, title string, icon glyph, deep int) {
		ink := theme.Dim
		if one == now {
			ink = theme.Accent
		}
		if one != nil && shown.since(made, one).Count() > 0 {
			icon, ink = markChanged, theme.Waits
		}
		in := float64(min(deep, listedDeep) * listedStep)
		names := &slot{width: int((guideList - 12 - 16 - markSize - 12 - in) * factor)}
		onto := app.column(0, app.kit.Insets(in, 0, 0, 0))
		app.addListed(onto, title, app.icon(icon, ink), one == now, names, func() { shown.goOn(made, one) })
		shown.list.AddChild(onto)
	}
	add(nil, "The whole", markSpec, 0)
	// Only what one is in is unfolded.
	var addAll func(all []*component.Component, deep int)
	addAll = func(all []*component.Component, deep int) {
		for _, each := range all {
			add(each, each.Name, markCode, deep)
			if slices.Contains(way, each) {
				addAll(each.Parts, deep+1)
			}
		}
	}
	addAll(made.Components, 0)
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(0, 0, widget.GridLayoutOpts.Columns(1), widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(int(guideList*factor), 1)),
	)
	holder.AddChild(app.kit.Scroll(shown.list))
	return holder
}

func (shown *componentsWindow) makeWhole(made *component.Map) {
	app := shown.app
	of, left := made.Divide(shown.known())
	shown.addSuggested(made, nil)
	shown.addNews(made, made.News(left))
	app.addFigure(shown.body, made.Figure, nil, &shown.inside)
	shown.body.AddChild(app.markdown(made.About, &shown.inside)...)
	shown.addJoins(made, nil)
	shown.addLines(made, made.Components, func(one *component.Component) int { return len(of[one]) })
	if len(left) > 0 {
		shown.addFiles("In no component: "+counted(len(left), "file"), "As documents and settings, or what was missed", made, nil, left)
	}
}

// addLines has components to go to, each with what it does.
func (shown *componentsWindow) addLines(made *component.Map, all []*component.Component, count func(one *component.Component) int) {
	app, theme := shown.app, shown.app.palette
	inside := &slot{width: shown.inside.width - int(24*app.kit.Factor())}
	for _, each := range all {
		line := app.column(4, app.kit.Insets(12, 12, 8, 8))
		line.AddChild(app.wrapped(app.strong, each.Name, theme.Strong, inside), app.wrapped(app.kit, each.Short, theme.Text, inside))
		if shown.listed != nil {
			says := "Its files are gone: look again"
			if files := count(each); files > 0 {
				says = counted(files, "file")
			}
			if len(each.Parts) > 0 {
				says += " · " + counted(len(each.Parts), "part") + " inside"
			}
			line.AddChild(app.wrapped(app.small, says, theme.Dim, inside))
			if shown.since(made, each).Count() > 0 {
				line.AddChild(app.wrapped(app.small, "The code has changed since this was explained", theme.Waits, inside))
			}
		}
		app.pressed(line, func() { shown.goOn(made, each) })
		shown.body.AddChild(line)
	}
}

// addWay is how one got to a component, each place to be pressed.
func (shown *componentsWindow) addWay(made *component.Map, one *component.Component) {
	app := shown.app
	row := []widget.PreferredSizeLocateableWidget{app.small.FlatButton("The whole", "", func() { shown.goOn(made, nil) })}
	way := made.Way(one)
	for _, each := range way[:len(way)-1] {
		row = append(row, app.small.FlatButton("›  "+brief(each.Name, 40), "", func() { shown.goOn(made, each) }))
	}
	at, count := placeOf(made, one)
	shown.body.AddChild(app.flow(&shown.inside, row...), app.wrapped(app.small, fmt.Sprintf("%d of %d", at, count), app.palette.Dim, &shown.inside))
}

// addInside is what was found inside a component, or why there is nothing.
func (shown *componentsWindow) addInside(made *component.Map, one *component.Component) {
	app, theme, name := shown.app, shown.app.palette, componentRun(one, insideOf)
	shown.addRun(shown.body, &shown.inside, name, func() { shown.lookInside(made, one) })
	switch {
	case len(one.Parts) > 0:
		shown.body.AddChild(app.wrapped(app.large, "Inside it", theme.Strong, &shown.inside))
		shown.addSuggested(made, one)
		shown.addJoins(made, one)
		shown.addLines(made, one.Parts, func(part *component.Component) int { return len(shown.filesOf(made, part)) })
		if left := made.Outside(one, shown.known()); len(left) > 0 {
			shown.body.AddChild(app.wrapped(app.small, counted(len(left), "file")+" of it in none of these: "+brief(strings.Join(listPaths(left), ", "), 200), theme.Dim, &shown.inside))
		}
		if !shown.isOn(name) {
			shown.body.AddChild(app.flow(&shown.inside, app.kit.FlatButton("Look inside again", "Its parts are found anew. Those that come back the same are kept", func() { shown.lookInside(made, one) })))
		}
	case one.Whole != "":
		shown.body.AddChild(app.readable(app.kit, "There are no parts in it worth telling apart. "+one.Whole, theme.Dim, &shown.inside))
	}
}

func listPaths(files []component.File) []string {
	var paths []string
	for _, each := range files {
		paths = append(paths, each.Path)
	}
	return paths
}

// addFiles is a button that lists files, each to be opened.
func (shown *componentsWindow) addFiles(label string, tip string, made *component.Map, one *component.Component, files []component.File) {
	app, theme := shown.app, shown.app.palette
	shown.body.AddChild(app.flow(&shown.inside, app.kit.FlatButton(label, tip, func() {
		shown.files = !shown.files
		shown.build()
	})))
	if !shown.files {
		return
	}
	rows := app.column(0, app.kit.InsetsSimple(0))
	shown.addFileLines(rows, made, one, files[:min(len(files), filesMost)])
	shown.body.AddChild(rows)
	if over := len(files) - filesMost; over > 0 {
		shown.body.AddChild(app.wrapped(app.small, "and "+counted(over, "file")+" more, on the Code page", theme.Dim, &shown.inside))
	}
}

// addFileLines has files that can be pressed, of a component or for nil in none.
func (shown *componentsWindow) addFileLines(onto *widget.Container, made *component.Map, one *component.Component, files []component.File) {
	app := shown.app
	inside := &slot{width: shown.inside.width - int(24*app.kit.Factor())}
	for _, each := range files {
		line := app.column(0, app.kit.Insets(12, 12, 4, 4))
		line.AddChild(app.wrapped(app.kit, each.Path, app.palette.Text, inside))
		app.pressed(line, func() { shown.openFileMenu(made, one, each) })
		onto.AddChild(line)
	}
}

func (shown *componentsWindow) makeComponent(made *component.Map, one *component.Component) {
	app, theme := shown.app, shown.app.palette
	shown.addWay(made, one)
	shown.body.AddChild(app.readable(app.large, one.Name, theme.Strong, &shown.inside), app.readable(app.strong, one.Short, theme.Text, &shown.inside))
	shown.addChanged(made, one)
	shown.addRun(shown.body, &shown.inside, componentRun(one, tellingOf(one.Level)), func() { shown.tellNow(made, one) })
	app.addFigure(shown.body, one.Flow, nil, &shown.inside)
	told := one.Telling()
	if told == nil {
		told = one.Known(one.Level)
	}
	if told != nil {
		app.addTelling(shown.body, told, &shown.inside)
	}
	app.addShown(shown.body, "", part.Imaged(one.Code), &shown.inside)
	shown.addUses(made, one)
	shown.addSessions(one)
	shown.addActions(made, one)
	shown.addInside(made, one)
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
	shown.addImages(made, one)
	if code := part.Coded(one.Code); len(code) > 0 {
		shown.body.AddChild(app.wrapped(app.strong, "Where to begin reading it", theme.Strong, &shown.inside))
		app.addCode(shown.body, "", one.Name, code, &shown.inside)
	}
	if files := shown.filesOf(made, one); len(files) > 0 {
		shown.addFiles("Its files · "+fmt.Sprint(len(files)), "Press one to open it, or to move it to another component", made, one, files)
	}
}

// addImages has the images among the files of a component, the first of them.
func (shown *componentsWindow) addImages(made *component.Map, one *component.Component) {
	app, files := shown.app, map[string]bool{}
	for _, each := range shown.filesOf(made, one) {
		files[each.Path] = true
	}
	images := app.imagesOf(files)
	if len(images) == 0 {
		return
	}
	most := min(len(images), componentShown)
	if shown.images {
		most = min(len(images), filesMost)
	}
	var row []widget.PreferredSizeLocateableWidget
	for _, each := range images[:most] {
		row = append(row, app.tile(each, nil))
	}
	shown.body.AddChild(app.wrapped(app.strong, fmt.Sprintf("Its images · %d", len(images)), app.palette.Strong, &shown.inside), app.flow(&shown.inside, row...))
	var ways []widget.PreferredSizeLocateableWidget
	if more := len(images) - most; more > 0 && !shown.images {
		ways = append(ways, app.kit.FlatButton(fmt.Sprintf("Show the other %d", more), "All images of this component", func() {
			shown.images = true
			shown.build()
		}))
	}
	shown.body.AddChild(app.flow(&shown.inside, append(ways, app.kit.FlatButton("All the project's images…", "By folder, and searched by name", app.gallery.open))...))
}

// addActions are what can be done with a component.
func (shown *componentsWindow) addActions(made *component.Map, one *component.Component) {
	app, theme := shown.app, shown.app.palette
	var actions []widget.PreferredSizeLocateableWidget
	if len(one.Parts) == 0 && one.Whole == "" && !shown.isOn(componentRun(one, insideOf)) && one.Divisible(shown.filesOf(made, one)) {
		actions = append(actions, app.button("Look inside", "Claude finds the parts it consists of", theme.Accent, theme.OnKind, func() { shown.lookInside(made, one) }))
	}
	actions = append(actions, app.levelButtons(&one.Explained, func(level guide.Level) { shown.level(made, one, level) })...)
	actions = append(actions,
		app.menuButton("Show it ▼", "Drawn, or as an example", func() []menu.Item { return shown.wayItems(made, one) }),
		app.button("Ask…", "What you want to know about it", theme.Button, theme.Text, func() { shown.question(made, one) }),
		app.menuButton("Change ▼", "Name it, join it or take it apart yourself", func() []menu.Item { return shown.changeItems(made, one) }),
		app.kit.FlatButton(talkAboutIt, "A session of its own. Nothing is planned or changed unless you ask for it", func() { shown.talkAbout(one) }))
	shown.body.AddChild(app.wrapped(app.small, "Told now: "+strings.ToLower(one.Level.String()), theme.Dim, &shown.inside), app.flow(&shown.inside, actions...))
}

// buttons are those at the foot.
func (shown *componentsWindow) buttons(made *component.Map, lists bool) []widget.PreferredSizeLocateableWidget {
	app, theme := shown.app, shown.app.palette
	var buttons []widget.PreferredSizeLocateableWidget
	if made != nil {
		at, count := placeOf(made, made.Component())
		if at > 0 {
			buttons = append(buttons, app.button("← Back", "The left arrow key", theme.Button, theme.Text, func() { shown.goTo(at - 1) }))
		}
		if at < count {
			label := "Next →"
			if at == 0 {
				label = "Begin →"
			}
			buttons = append(buttons, app.button(label, "The right arrow key", theme.Accent, theme.OnKind, func() { shown.goTo(at + 1) }))
		}
		if !lists {
			buttons = append(buttons, app.menuButton(fmt.Sprintf("%d of %d ▼", at, count), "All of them", func() []menu.Item { return shown.items(made) }))
		}
		if shown.runs[findingOf] == nil && len(shown.known()) > 0 {
			buttons = append(buttons, app.kit.FlatButton("Look again", "The components are found anew. What was told of one that comes back with the same name and files is kept", shown.find))
		}
	}
	if shown.steps.CanUndo() {
		buttons = append(buttons, app.kit.FlatButton("Undo", shown.steps.UndoName()+" (Ctrl+Z)", shown.steps.Undo))
	}
	return append(buttons, app.button("Close", "Escape", theme.Button, theme.Text, shown.close))
}

// items are the components beside the one on show, where there is no room for the list.
func (shown *componentsWindow) items(made *component.Map) []menu.Item {
	items := []menu.Item{{Name: "The whole", Run: func() { shown.goOn(made, nil) }}, menu.Separator}
	_, beside := made.Beside(made.Component())
	for _, each := range beside {
		items = append(items, menu.Item{Name: each.Name, Run: func() { shown.goOn(made, each) }})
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
	case keys.ControlPressed(ebiten.KeyZ) && ebiten.IsKeyPressed(ebiten.KeyShift), keys.ControlPressed(ebiten.KeyY):
		shown.steps.Redo()
	case keys.ControlPressed(ebiten.KeyZ):
		shown.steps.Undo()
	case made != nil && inpututil.IsKeyJustPressed(ebiten.KeyArrowRight):
		at, _ := placeOf(made, made.Component())
		shown.goTo(at + 1)
	case made != nil && inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft):
		at, _ := placeOf(made, made.Component())
		shown.goTo(at - 1)
	}
	if shown.app.window.Bounds() != shown.bounds {
		shown.build()
	}
	shown.ui.Update()
	shown.app.selection.update()
}
