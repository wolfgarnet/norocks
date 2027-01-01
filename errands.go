package main

import (
	"fmt"
	stdimage "image"
	"image/color"
	"slices"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/guide"
)

// errands are what Claude does for a window that explains something, and why what came to
// nothing did, by name.
type errands struct {
	app      *app
	runs     map[string]*errand
	failures map[string]string
	// changed is told when there is something else to show.
	changed func()
}

type errand struct {
	run   *asking
	does  string
	take  func(last agent.Event) error
	label *widget.Text
	// after is run once what came was taken; nil for nothing.
	after func()
}

func newErrands(app *app, changed func()) errands {
	return errands{app: app, runs: map[string]*errand{}, failures: map[string]string{}, changed: changed}
}

func (errands *errands) stopAll() {
	for _, each := range errands.runs {
		each.run.cancel()
	}
	clear(errands.runs)
	clear(errands.failures)
}

// ask has Claude do something. take is given its reply.
func (errands *errands) ask(name string, does string, request agent.Request, take func(last agent.Event) error) {
	app := errands.app
	if app.demo || errands.runs[name] != nil || app.busy() {
		return
	}
	delete(errands.failures, name)
	run, err := app.start(request, nil)
	if err != nil {
		errands.failures[name] = sentence(err.Error())
	} else {
		errands.runs[name] = &errand{run: run, does: does, take: take}
	}
	errands.changed()
}

// pollRuns takes what Claude has done.
func (errands *errands) pollRuns() {
	app := errands.app
	for name, each := range errands.runs {
		last, ended := each.run.poll()
		if !ended {
			if now := app.errandProgress(each); each.label != nil && each.label.Label != now {
				each.label.Label = now
				app.relayout()
			}
			continue
		}
		delete(errands.runs, name)
		err := last.Err
		if err == nil {
			err = each.take(last)
			if err == nil && each.after != nil {
				each.after()
			}
		}
		if err != nil {
			errands.failures[name] = app.explain(err)
		}
		errands.changed()
	}
}

// isOn says something is under way, or came to nothing.
func (errands *errands) isOn(name string) bool {
	return errands.runs[name] != nil || errands.failures[name] != ""
}

// unlabel lets go of what said how each goes, before the window is made again.
func (errands *errands) unlabel() {
	for _, each := range errands.runs {
		each.label = nil
	}
}

func (app *app) errandProgress(each *errand) string {
	return fmt.Sprintf("Claude is %s… %d s", each.does, app.seconds(each.run))
}

// addRun says how something goes, or why it came to nothing, with a way to try again.
func (errands *errands) addRun(onto *widget.Container, within *slot, name string, again func()) {
	app := errands.app
	if each := errands.runs[name]; each != nil {
		holder := app.wrapped(app.kit, app.errandProgress(each), app.palette.Agent, within)
		each.label, _ = holder.Children()[0].(*widget.Text)
		onto.AddChild(holder, app.flow(within, app.kit.FlatButton("Stop", "Nothing is changed", func() {
			each.run.cancel()
			delete(errands.runs, name)
			errands.failures[name] = "You stopped it."
			errands.changed()
		})))
	}
	if failure := errands.failures[name]; failure != "" {
		onto.AddChild(app.readable(app.kit, failure, app.palette.Waits, within), app.flow(within, app.kit.FlatButton("Try again", "", func() {
			delete(errands.failures, name)
			again()
		})))
	}
}

// overPanel is the ground of a large window over the window, and how wide it is.
func (app *app) overPanel(bounds stdimage.Rectangle) (*widget.Container, int) {
	factor, theme := app.kit.Factor(), app.palette
	width, height := int(talkWidth*factor), int(talkHeight*factor)
	if !bounds.Empty() {
		width = min(int(guideWidth*factor), int(float64(bounds.Dx())*modalRoom))
		height = int(float64(bounds.Dy()) * modalRoom)
	}
	panel := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(0, 12,
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true, false}),
			widget.GridLayoutOpts.Padding(app.kit.InsetsSimple(talkInset)),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(width, height)),
	)
	app.kit.Background(panel, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Background, theme.Accent, int(cardRadius*scale), int(5*scale))
	})
	return panel, width
}

// addListed puts a line in the list at the left of such a window.
func (app *app) addListed(onto *widget.Container, title string, icon widget.PreferredSizeLocateableWidget, here bool, names *slot, run func()) {
	theme, kit, ink := app.palette, app.kit, color.Color(app.palette.Text)
	if here {
		kit, ink = app.strong, theme.Strong
	}
	line := app.column(0, app.kit.Insets(8, 8, 4, 4))
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(12, 0, widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{false}))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	row.AddChild(icon, app.wrapped(kit, title, ink, names))
	line.AddChild(row)
	app.pressed(line, run)
	if here {
		app.kit.Background(line, func(scale float64) *image.NineSlice {
			return widgets.EdgedImage(theme.Raised, theme.Accent, int(pieceRadius*scale), max(1, int(scale)))
		})
	}
	onto.AddChild(line)
}

// levelButtons tell something more simply, or more technically.
func (app *app) levelButtons(said *guide.Explained, to func(level guide.Level)) []widget.PreferredSizeLocateableWidget {
	theme := app.palette
	var made []widget.PreferredSizeLocateableWidget
	add := func(label string, level guide.Level) {
		if level.Within() && (!app.demo || said.Told[level] != nil) {
			made = append(made, app.button(label, level.String(), theme.Button, theme.Text, func() { to(level) }))
		}
	}
	add("Simpler", said.Level-1)
	add("More technical", said.Level+1)
	return made
}

func (app *app) addTelling(onto *widget.Container, told *guide.Telling, within *slot) {
	theme := app.palette
	text := told.Text
	if told.Figure != nil {
		text = withoutDrawings(text)
	}
	onto.AddChild(app.markdown(text, within)...)
	app.addFigure(onto, told.Figure, nil, within)
	if len(told.Terms) == 0 {
		return
	}
	box := app.column(4, app.kit.InsetsSimple(12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(theme.Raised, theme.Border, int(pieceRadius*scale), max(1, int(scale)))
	})
	inside := &slot{width: within.width - int(24*app.kit.Factor())}
	box.AddChild(app.wrapped(app.small, "Words to know", theme.Dim, inside))
	for _, each := range told.Terms {
		box.AddChild(app.markdown("**"+plainLine(each.Name)+":** "+each.Means, inside)...)
	}
	onto.AddChild(box)
}

// addPictures are the ways something was shown in, the latest first.
func (app *app) addPictures(onto *widget.Container, said *guide.Explained, within *slot, changed func()) {
	for _, each := range slices.Backward(said.Pictures) {
		onto.AddChild(app.wrapped(app.strong, each.Way.String(), app.palette.Strong, within))
		if each.Text != "" {
			onto.AddChild(app.markdown(each.Text, within)...)
		}
		app.addFigure(onto, each.Figure, nil, within)
		app.addSketch(onto, each.Sketch, within, nil)
		for _, spot := range app.addShown(onto, "", each.Code, within) {
			app.addSpot(onto, "", spot, within)
		}
		onto.AddChild(app.flow(within, app.kit.FlatButton("Remove it", "It can be made again", func() {
			said.Hide(each.Way)
			changed()
		})))
	}
}

// wayItems are the ways something can be shown in, but for those under way.
func wayItems(said *guide.Explained, ways []guide.Way, underWay func(way guide.Way) bool, show func(way guide.Way)) []menu.Item {
	var items []menu.Item
	for _, way := range ways {
		if underWay(way) {
			continue
		}
		label := way.String()
		if slices.ContainsFunc(said.Pictures, func(each *guide.Picture) bool { return each.Way == way }) {
			label += ", made again"
		}
		items = append(items, menu.Item{Name: label, Run: func() { show(way) }})
	}
	return items
}

// addThread is what was asked about it, the latest first.
func (app *app) addThread(onto *widget.Container, said *guide.Explained, within *slot) {
	for _, each := range slices.Backward(said.Thread) {
		onto.AddChild(app.readable(app.strong, "You asked: "+each.Asked, app.palette.Strong, within))
		app.addTelling(onto, &each.Telling, within)
		for _, spot := range app.addShown(onto, "", each.Code, within) {
			app.addSpot(onto, "", spot, within)
		}
	}
}
