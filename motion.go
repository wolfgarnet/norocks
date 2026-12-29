package main

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/part"
)

const (
	// enterFor is how long something new takes to come in, and settledFor how
	// long a card shows that it was just settled. Neither is waited for.
	enterFor   = 180 * time.Millisecond
	settledFor = 700 * time.Millisecond
	// beatFor is how long the dots take from one beat to the next.
	beatFor = 1200 * time.Millisecond
	// newsAtOnce is how much comes in at a time; more is just there.
	newsAtOnce = 4
)

// news tells what is new on a screen from what was there. The screen is made
// again at every change, so what it shows is known by name.
type news struct {
	// of is what the screen shows; another begins with all of it known.
	of    string
	seen  map[string]time.Time
	first bool
	now   time.Time
	// named counts the names met as the screen is made, for what is said twice,
	// and fresh how much of it is new.
	named map[string]int
	fresh int
}

// begin is called as a screen is about to be made.
func (news *news) begin(of string) {
	news.first = news.of != of
	if news.first {
		news.of, news.seen = of, map[string]time.Time{}
	}
	news.now, news.named, news.fresh = time.Now(), map[string]int{}, 0
}

// forget has what shows next be there at once, as when one goes elsewhere or
// has more of what was said shown.
func (news *news) forget() { news.of = "" }

// came is when something came to the screen; zero for from the start.
func (news *news) came(name string) time.Time {
	key := fmt.Sprintf("%s#%d", name, news.named[name])
	news.named[name]++
	if when, known := news.seen[key]; known {
		return when
	}
	when := news.now
	if news.fresh++; news.first || news.fresh > newsAtOnce {
		when = time.Time{}
	}
	news.seen[key] = when
	return when
}

// saw notes something that shows in another way, so it isn't new when it shows
// here.
func (news *news) saw(name string) {
	if key := name + "#0"; news.seen[key].IsZero() {
		news.seen[key] = time.Time{}
	}
}

// entering says something that came then is still on its way in.
func (app *app) entering(came time.Time) bool { return !app.still && time.Since(came) < enterFor }

// comesIn adds what make makes, on its way in when it just came.
func (app *app) comesIn(onto *widget.Container, gap float64, came time.Time, make func(onto *widget.Container)) {
	if !app.entering(came) {
		make(onto)
		return
	}
	inside := app.column(gap, app.kit.InsetsSimple(0))
	make(inside)
	onto.AddChild(app.kit.Entering(inside, came, enterFor))
}

// newScreen adds what make puts on the content. It gives the name of what it
// showed, which comes in when it wasn't there before.
func (page *sessionPage) newScreen(make func() string) string {
	app, whole := page.app, page.content
	inside := app.column(12, app.kit.InsetsSimple(0))
	page.content = inside
	name := make()
	page.content = whole
	came := page.news.came("screen/" + name)
	switch {
	case len(inside.Children()) == 0:
	case app.entering(came):
		whole.AddChild(app.kit.Entering(inside, came, enterFor))
	default:
		whole.AddChild(inside)
	}
	return name
}

// showSettled marks a card that was settled a moment ago, so one sees what
// became of the answer however fast the next question comes.
func (page *sessionPage) showSettled(box *widget.Container, shown *part.Part) {
	app := page.app
	since := time.Since(shown.When)
	if app.still || !shown.Settled() || shown.State == part.Dropped || since < 0 || since >= settledFor {
		return
	}
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(app.settledFill(), app.palette.Done, int(pieceRadius*scale), max(1, int(2*scale)))
	})
	page.plainAt = shown.When.Add(settledFor)
}

func (app *app) settledFill() color.Color { return mix(app.palette.Done, app.palette.Background, 0.22) }

// pollSettled makes the screen again once nothing on it was just settled.
func (page *sessionPage) pollSettled() {
	if !page.plainAt.IsZero() && time.Now().After(page.plainAt) {
		page.plainAt = time.Time{}
		page.app.refresh()
	}
}

// dots beat while the agent is at it, in the place of an icon.
type dots struct {
	*widget.Container
	app *app
	ink color.Color
}

func (app *app) dots(ink color.Color) *dots {
	size := int(markSize * app.kit.Factor())
	return &dots{app: app, ink: ink, Container: widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(size, size),
		widget.WidgetOpts.LayoutData(widget.GridLayoutData{MaxWidth: size, MaxHeight: size, VerticalPosition: widget.GridLayoutPositionCenter}),
	))}
}

// strength is how strong a dot is at a time, from 0 to 1: each a little after
// the one before it.
func (dots *dots) strength(index int, at time.Time) float64 {
	if dots.app.still {
		return 1
	}
	turn := float64(at.UnixMilli()%beatFor.Milliseconds())/float64(beatFor.Milliseconds()) - float64(index)/5
	return 0.65 + 0.35*math.Cos(2*math.Pi*turn)
}

// Render draws them over the container's own.
func (dots *dots) Render(screen *ebiten.Image) {
	dots.Container.Render(screen)
	rect, now := dots.GetWidget().Rect, time.Now()
	step := float64(rect.Dx()) / markGrid
	for index := range 3 {
		ink := mix(dots.ink, dots.app.palette.Background, dots.strength(index, now))
		across := float64(rect.Min.X) + (5+7*float64(index))*step
		vector.FillCircle(screen, float32(across), float32(rect.Min.Y)+float32(rect.Dy())/2, float32(2*step), ink, true)
	}
}

// setStill turns the movements off or on, for every project.
func (app *app) setStill(still bool) {
	app.still = still
	app.saveSizes()
	app.refresh()
}
