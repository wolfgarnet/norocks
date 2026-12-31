package main

import (
	stdimage "image"
	"image/color"
	"slices"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/question"
)

// The stops of a lane: what a piece of work goes through.
const (
	atUnderstand = iota
	atPlan
	atBuild
	atCheck
	atKeep
)

var (
	workStops   = []string{"Understand", "Plan", "Build", "Check", "Keep"}
	answerStops = []string{"Asked", "Answered"}
	specStops   = []string{"Described", "Settled"}
)

// The sizes of a lane, before scaling.
const (
	laneStop  = 7 // the radius of a stop, and of the one it is at
	laneHere  = 11
	laneSmall = 4
	laneStep  = 22 // between the stops of a small one
	laneDeeds = 3  // how much of what was done last is told
	laneState = 220
)

// lanePoll is how many ticks go by between looks at what was done.
const lanePoll = 15

// lane is where a piece of work is on its way.
type lane struct {
	stops []string
	at    int
	// ended says it is through: it is on show only until the user has seen it.
	ended bool
	ink   color.Color
	// works says Claude is at it now.
	works bool
}

// laneOf finds how far something is.
func (app *app) laneOf(shown entry) lane {
	made := lane{ink: app.colourOf(shown.standing), works: shown.standing == isWorking}
	answer := shown.answer
	if answer == nil {
		made.stops = specStops
		if shown.state == specSettled {
			made.at, made.ended = 1, true
		}
		return made
	}
	stands := app.stage(answer)
	if app.board.Find(answer.Job()) == nil && stands != dividing {
		// Whether it is a question or work is known once Claude has replied.
		made.stops = answerStops
		if stands == answeredIt {
			made.at, made.ended = 1, true
		}
		return made
	}
	made.stops = workStops
	made.at, made.ended = app.stopOf(answer, stands)
	return made
}

// stopOf is the stop work is at, and whether it is through.
func (app *app) stopOf(answer *question.Answer, stands stage) (int, bool) {
	switch stands {
	case dividing, agreeing:
		return atUnderstand, false
	case unbegun, deciding, telling, planned:
		return atPlan, false
	case atWork, needsYou, stopped:
		return atBuild, false
	case checking, reviewing, changing:
		return atCheck, false
	case keptIt:
		return atKeep, true
	}
	// Something was asked beside the work: it is where it was.
	made := app.build(answer.Job())
	switch {
	case made == nil && app.planStage(answer.Job()) == agreeing:
		return atUnderstand, false
	case made == nil:
		return atPlan, false
	case kept(made):
		return atKeep, true
	case app.building(answer.Job()) || !made.Ended:
		return atBuild, false
	case app.approved(made):
		return atKeep, false
	}
	return atCheck, false
}

// underWay says something isn't through: it waits, Claude is at it, or there is work in
// it that isn't kept. An idea has no way to go: it is listed with the rest.
func (app *app) underWay(shown entry) bool {
	if shown.answer != nil && shown.answer.Idea {
		return false
	}
	if shown.standing != isDone && shown.standing != isKept {
		return true
	}
	return !app.laneOf(shown).ended
}

// atNow says Claude is at something now, or was and is held up by a question. Only that is
// shown large: what merely can be gone on with is a line.
func (app *app) atNow(shown entry) bool {
	if shown.answer == nil {
		return shown.standing == isWorking
	}
	return !shown.answer.Idea && app.atWorkOn(shown.answer)
}

// inFront sorts what Start has: what is shown large, if anything, then the rest that is under
// way or has something new, and then the others. It gives how many are large, none or one,
// and how many are under way with it.
func (app *app) inFront(all []entry) ([]entry, int, int) {
	var ahead, through []entry
	for _, each := range all {
		if each.standing != isDone && each.standing != isKept || app.underWay(each) {
			ahead = append(ahead, each)
		} else {
			through = append(through, each)
		}
	}
	large := slices.IndexFunc(ahead, func(each entry) bool { return app.atNow(each) && each.standing == wantsYou })
	if large < 0 {
		large = slices.IndexFunc(ahead, app.atNow)
	}
	if large < 0 {
		return append(ahead, through...), 0, len(ahead)
	}
	first := ahead[large]
	ahead = slices.Insert(slices.Delete(ahead, large, large+1), 0, first)
	return append(ahead, through...), 1, len(ahead)
}

// lanePath draws a lane: what is behind is filled, where it is now is large, and what is
// ahead an outline.
type lanePath struct {
	*widget.Container
	app    *app
	shown  lane
	small  bool
	layout *laneLayout
}

// laneLayout has the names under their stops. A small lane has none.
type laneLayout struct {
	app   *app
	names []*prose
	slot  *slot
	width int
}

func (app *app) lanePath(shown lane, small bool, within *slot) *lanePath {
	made := &lanePath{app: app, shown: shown, small: small}
	if small {
		// As wide for each, so that what is beside them is in line.
		made.Container = widget.NewContainer(widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(int((float64(len(workStops)-1)*laneStep+6*laneSmall)*app.kit.Factor()), int(markSize*app.kit.Factor())),
			widget.WidgetOpts.LayoutData(widget.GridLayoutData{VerticalPosition: widget.GridLayoutPositionCenter}),
		))
		return made
	}
	made.layout = &laneLayout{app: app, slot: within, width: within.width}
	made.Container = widget.NewContainer(widget.ContainerOpts.Layout(made.layout),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})))
	for index, each := range shown.stops {
		ink := color.Color(app.palette.Dim)
		if index == shown.at {
			ink = app.palette.Strong
		}
		name := app.bare(each, ink, index == shown.at)
		name.centred = true
		made.layout.names = append(made.layout.names, name)
		made.AddChild(name)
	}
	return made
}

func (layout *laneLayout) top() int { return int(2 * (laneHere + 4) * layout.app.kit.Factor()) }

func (layout *laneLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	high := 0
	for _, each := range layout.names {
		high = max(high, each.high(max(1, layout.width)/len(layout.names)))
	}
	return 1, layout.top() + high
}

func (layout *laneLayout) Layout(_ []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != layout.width {
		layout.width, layout.slot.width = rect.Dx(), rect.Dx()
		layout.app.relayout()
	}
	wide := max(1, rect.Dx()/len(layout.names))
	for index, each := range layout.names {
		each.SetLocation(stdimage.Rect(0, 0, wide, each.high(wide)).Add(rect.Min).Add(stdimage.Pt(index*wide, layout.top())))
	}
}

// stopAt is the middle of a stop.
func (path *lanePath) stopAt(index int) (float32, float32) {
	rect, factor := path.GetWidget().Rect, path.app.kit.Factor()
	if path.small {
		return float32(rect.Min.X) + float32((3*laneSmall+float64(index)*laneStep)*factor), float32(rect.Min.Y+rect.Max.Y) / 2
	}
	wide := float64(rect.Dx() / len(path.shown.stops))
	return float32(float64(rect.Min.X) + (float64(index)+0.5)*wide), float32(rect.Min.Y) + float32((laneHere+4)*factor)
}

// Render draws the way and its stops under the names.
func (path *lanePath) Render(screen *ebiten.Image) {
	path.draw(screen)
	path.Container.Render(screen)
}

func (path *lanePath) draw(screen *ebiten.Image) {
	if path.GetWidget().Rect.Intersect(screen.Bounds()).Empty() {
		return
	}
	theme, factor, shown := path.app.palette, float32(path.app.kit.Factor()), path.shown
	plain, here, thick := float32(laneStop), float32(laneHere), float32(3)
	if path.small {
		plain, here, thick = laneSmall, laneSmall+2, 2
	}
	ahead := mix(theme.Dim, theme.Background, 0.45)
	behind := mix(theme.Done, theme.Background, 0.8)
	for index := 1; index < len(shown.stops); index++ {
		from, down := path.stopAt(index - 1)
		to, _ := path.stopAt(index)
		ink := ahead
		if index <= shown.at {
			ink = behind
		}
		vector.StrokeLine(screen, from, down, to, down, thick*factor, ink, true)
	}
	for index := range shown.stops {
		across, down := path.stopAt(index)
		switch {
		case index < shown.at:
			vector.FillCircle(screen, across, down, plain*factor, behind, true)
		case index == shown.at:
			ink := color.Color(shown.ink)
			if shown.works {
				beat := (&dots{app: path.app}).strength(0, time.Now())
				vector.FillCircle(screen, across, down, (here+3)*factor, mix(shown.ink, theme.Raised, 0.35*beat), true)
			}
			vector.FillCircle(screen, across, down, here*factor, ink, true)
			vector.FillCircle(screen, across, down, here*factor*0.4, theme.Raised, true)
		default:
			vector.FillCircle(screen, across, down, plain*factor, theme.Raised, true)
			vector.StrokeCircle(screen, across, down, plain*factor, 1.5*factor, ahead, true)
		}
	}
}

// asksNow is the question Claude is held up by; "" for none.
func (app *app) asksNow(shown entry) string {
	if shown.answer == nil || shown.standing != wantsYou {
		return ""
	}
	asked := app.firstAsked(shown.answer.Job())
	switch {
	case asked == nil:
		return "Claude has a question for you"
	case asked.permission != nil:
		return "Claude asks to do this: " + brief(asked.permission.Short, 160)
	case len(asked.answers) < len(asked.questions.List):
		return brief(asked.questions.List[len(asked.answers)].Text, 160)
	}
	return "Claude has a question for you"
}

// doneLast is what Claude did last for something, the latest last.
func (app *app) doneLast(shown entry) []string {
	if shown.answer == nil {
		return nil
	}
	done := app.lastStint(shown.answer)
	if !done.some() {
		return nil
	}
	var made []string
	for _, each := range slices.Backward(done.deeds) {
		text := brief(each.text, 90)
		if strings.HasPrefix(text, "Searched") {
			text = "Searched the code" // what for is a pattern nobody reads
		}
		if each.failed {
			text += " · didn't work"
		}
		if !slices.Contains(made, text) {
			made = append(made, text)
		}
		if len(made) == laneDeeds {
			break
		}
	}
	slices.Reverse(made)
	return made
}

// makeLane is the piece of work Claude is at, shown large: its way, what Claude did last and
// does now, and what it waits for.
func (page *homePage) makeLane(shown entry) *widget.Container {
	app, theme := page.app, page.app.palette
	box := app.column(8, app.kit.Insets(20, 20, 12, 12))
	at := app.laneOf(shown)
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		edge := color.Color(theme.Border)
		if shown.standing == wantsYou {
			edge = theme.Waits
		}
		return widgets.EdgedImage(theme.Raised, edge, int(cardRadius*scale), max(1, int(scale)))
	})
	box.AddChild(app.wrapped(app.large, brief(shown.title, 90), theme.Strong, &page.lane), app.lanePath(at, false, &page.lane))
	for _, each := range app.doneLast(shown) {
		box.AddChild(app.wrapped(app.small, each, theme.Dim, &page.lane))
	}
	if shown.standing == isWorking {
		page.follow(box, shown, app.kit, laneState*3)
	}
	if says := app.asksNow(shown); says != "" {
		box.AddChild(app.wrapped(app.strong, says, theme.Waits, &page.lane), app.flow(&page.lane, app.button("Answer", "Opens it", theme.Accent, theme.OnKind, shown.open)))
	}
	box.GetWidget().CursorHovered = input.CURSOR_POINTER
	page.opens(box, shown)
	return box
}

// follow adds how something goes, told anew as it does. wide is the room for it, before
// scaling.
func (page *homePage) follow(onto *widget.Container, shown entry, kit widgets.Kit, wide float64) {
	app := page.app
	label := widget.NewText(widget.TextOpts.Text(page.goingOn(shown, wide), kit.TextFace(), app.palette.Agent))
	onto.AddChild(label)
	page.followed = append(page.followed, followed{shown: shown, label: label, wide: wide})
}

// followed is a text on Start that says how something goes.
type followed struct {
	shown entry
	label *widget.Text
	wide  float64
}

func (page *homePage) goingOn(shown entry, wide float64) string {
	says := shown.state
	if shown.answer != nil {
		if now := page.app.sessionProgress(shown.answer); now != "" {
			says = now
		}
	}
	room := int(wide * page.app.kit.Factor())
	if page.lane.width > 0 {
		room = min(room, page.lane.width)
	}
	return page.app.cutTo(oneLine(says), room)
}

// lanesSay is what Start shows of the work but for how long it took, to make it again when
// that is something else.
func (page *homePage) lanesSay() string {
	app := page.app
	all, large, _ := app.inFront(app.entries())
	var says []string
	for index, each := range all {
		at := app.laneOf(each)
		says = append(says, each.title, each.state, at.stops[at.at])
		if index < large {
			says = append(append(says, app.asksNow(each)), app.doneLast(each)...)
		}
	}
	return strings.Join(says, "\n")
}

// pollLanes tells how the work goes while Start is on show.
func (page *homePage) pollLanes() {
	app := page.app
	for _, each := range page.followed {
		if now := page.goingOn(each.shown, each.wide); now != each.label.Label {
			each.label.Label = now
			app.relayout()
		}
	}
	if page.lookSoon--; page.lookSoon > 0 {
		return
	}
	page.lookSoon = lanePoll
	if page.lanesSay() != page.says {
		app.refresh()
	}
}
