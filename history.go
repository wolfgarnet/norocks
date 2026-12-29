package main

import (
	"slices"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/productmanager/build"
	"github.com/wolfgarnet/productmanager/part"
	"github.com/wolfgarnet/productmanager/question"
)

const (
	// historyShown is how much of what was said shows at once; the rest is a
	// press away.
	historyShown = 40
	// historyPeek is how much of it shows over what a session has come to,
	// so one sees there is more above.
	historyPeek = 40
	// theirsRest is what the agent's cards leave free at the right.
	theirsRest = 48
)

// said is something said in a session: by the user, or by the agent as an
// answer or as text.
type said struct {
	you  string
	text string
	// turn is the answer's turn whose sections are shown, -1 for none.
	turn int
	// when is when the user said it; zero for not known.
	when time.Time
}

// history is all that was said in a session before what its screen shows
// now, the oldest first.
func (app *app) history(answer *question.Answer, stands stage) []said {
	turns := len(answer.Turns)
	switch stands {
	case thinking, noReply:
		turns-- // the screen says what was asked
	case answeredIt:
		turns = answeredTurn(answer)
	}
	log := app.logOf(answer, stands)
	var made []said
	logUntil := func(when time.Time) {
		for len(log) > 0 && (when.IsZero() || log[0].When.Before(when)) {
			if log[0].Kind == build.You {
				made = append(made, said{you: log[0].Text, turn: -1, when: log[0].When})
			} else {
				made = append(made, said{text: log[0].Text, turn: -1})
			}
			log = log[1:]
		}
	}
	for index := range turns {
		turn := &answer.Turns[index]
		if !turn.When.IsZero() {
			logUntil(turn.When)
		}
		made = append(made, said{you: turn.Asked, turn: -1, when: turn.When})
		planning := index == turns-1 && app.build(answer.Job()) == nil && stands != thinking && stands != noReply && stands != answeredIt
		switch {
		case len(turn.Sections) > 0:
			made = append(made, said{turn: index})
		case turn.Work && !planning:
			plan := turn.Plan
			if plan == "" {
				plan = "*Said what it would do, for you to settle.*"
			}
			made = append(made, said{text: plan, turn: -1})
		}
	}
	if stands == thinking || stands == noReply || stands == answeredIt {
		if len(answer.Turns) > turns && !answer.Turns[turns].When.IsZero() {
			logUntil(answer.Turns[turns].When)
			return made
		}
	}
	logUntil(time.Time{})
	return made
}

// answeredTurn is the last turn answered in words, when the work a later one
// led to is gone.
func answeredTurn(answer *question.Answer) int {
	index := len(answer.Turns) - 1
	for index > 0 && answer.Turns[index].Work {
		index--
	}
	return index
}

// logOf is what was said in the work of a session, but for the last where
// the screen shows it.
func (app *app) logOf(answer *question.Answer, stands stage) []build.Entry {
	var log []build.Entry
	for _, job := range answer.Jobs {
		made := app.build(job)
		if made == nil {
			continue
		}
		var entries []build.Entry
		for _, each := range made.Log {
			if each.Kind != build.Did {
				entries = append(entries, each)
			}
		}
		if job == answer.Job() {
			entries = withoutShown(entries, stands)
		}
		log = append(log, entries...)
	}
	return log
}

// withoutShown leaves out what the screen of some work shows itself: the
// last the agent said since it was spoken to, or else what went wrong.
func withoutShown(entries []build.Entry, stands stage) []build.Entry {
	switch stands {
	case atWork, stopped, finished, keptIt:
	default:
		return entries
	}
	last := len(entries) - 1
	for index := last; index >= 0 && entries[index].Kind != build.You; index-- {
		if entries[index].Kind == build.Says {
			return slices.Delete(entries, index, index+1)
		}
	}
	if stands != atWork && last >= 0 && entries[last].Kind == build.Problem {
		return entries[:last]
	}
	return entries
}

// addHistory puts what was said over what the session has come to.
func (page *sessionPage) addHistory(answer *question.Answer, stands stage) {
	app := page.app
	all := app.history(answer, stands)
	if page.historyOf != answer.ID {
		page.historyOf, page.historyFrom = answer.ID, max(0, len(all)-historyShown)
	}
	page.begins = nil
	if len(all) == 0 {
		return
	}
	from := min(page.historyFrom, len(all))
	if from > 0 {
		page.offers(page.content, app.kit.FlatButton("Show what was said before", counted(from, "message")+" more", func() {
			page.historyFrom = max(0, from-historyShown)
			app.refresh()
		}))
	}
	var theirs *widget.Container
	for _, each := range all[from:] {
		if each.you != "" {
			theirs = nil
			page.addYou(each.you, each.when)
			continue
		}
		if theirs == nil {
			theirs = page.addTheirs()
		}
		if each.turn < 0 {
			theirs.AddChild(app.markdown(each.text, &page.theirs)...)
			continue
		}
		for place := range answer.Turns[each.turn].Sections {
			path := []int{each.turn, place}
			page.addSection(theirs, &page.theirs, answer, answer.Section(path...), path)
		}
	}
	page.begins = app.column(0, app.kit.Insets(0, 0, 8, 8))
	line := widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(1, 1), widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
	))
	line.SetBackgroundImage(image.NewNineSliceColor(mix(app.palette.Dim, app.palette.Background, 0.7)))
	page.begins.AddChild(line)
	page.content.AddChild(page.begins)
}

// addYou is something the user said: a bubble at the right, in the app's own
// colour, and when.
func (page *sessionPage) addYou(text string, when time.Time) {
	app, theme := page.app, page.app.palette
	app.bubble(page.content, page.room(), shorten(text), theme.Accent, theme.OnKind, true)
	if when.IsZero() {
		return
	}
	shown := when.Local().Format("15:04")
	if now := app.now(); now.Local().YearDay() != when.Local().YearDay() || now.Year() != when.Year() {
		shown = when.Local().Format("2 Jan 15:04")
	}
	small := widget.NewText(widget.TextOpts.Text(shown, app.kit.TextFace(), theme.Dim))
	page.content.AddChild(app.ends(app.column(0, app.kit.InsetsSimple(0)), app.column(0, app.kit.InsetsSimple(0)), small))
}

// addTheirs is a card for what the agent said until the user spoke again: at
// the left, with its name in a colour of its own.
func (page *sessionPage) addTheirs() *widget.Container {
	app, theme := page.app, page.app.palette
	card := app.column(8, app.kit.Insets(16, 16, 10, 12))
	app.kit.Background(card, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Raised, theme.Border, int(14*scale), max(1, int(scale)))
	})
	size := int(10 * app.kit.Factor())
	dot := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(size, size), widget.WidgetOpts.LayoutData(widget.GridLayoutData{
		MaxWidth: size, MaxHeight: size, VerticalPosition: widget.GridLayoutPositionCenter,
	})))
	app.kit.Background(dot, func(scale float64) *image.NineSlice {
		return widgets.RoundedImage(theme.Iteration, nil, int(5*scale), 0)
	})
	card.AddChild(app.ends(dot, app.wrapped(app.kit, "Claude", theme.Iteration, &slot{}), app.column(0, app.kit.InsetsSimple(0))))
	holder := app.column(0, app.kit.Insets(0, theirsRest, 0, 0))
	holder.AddChild(card)
	page.content.AddChild(holder)
	return card
}

// room is how wide what is read is, before it is laid out too.
func (page *sessionPage) room() float64 {
	factor := page.app.kit.Factor()
	width := readingWidth * factor
	if rect := page.container.GetWidget().Rect; rect.Dx() > 0 {
		width = float64(middleOf(rect, factor).Dx())
	}
	// The content's sides, and the room its scrollbar takes.
	return width - (2*20+12)*factor
}

// toNow scrolls to what the session has come to, with a little of what was
// said before over it.
func (page *sessionPage) toNow() {
	page.scroll.ScrollBy(-toTheEnd)
	if page.begins == nil {
		return
	}
	at := page.begins.GetWidget().Rect.Min.Y - page.content.GetWidget().Rect.Min.Y
	page.scroll.ScrollBy(max(0, at-int(historyPeek*page.app.kit.Factor())))
}

// planText is what the agent would do and asks, as it is kept in what was
// said.
func planText(meaning string, work []part.Part) string {
	var out strings.Builder
	if meaning != "" {
		out.WriteString(meaning + "\n\n")
	}
	for _, each := range work {
		lead := ""
		switch each.Kind {
		case part.Question:
			lead = "**Asks:** "
		case part.Decision:
			lead = "**Suggests:** "
		case part.Risk:
			lead = "**Mind this:** "
		}
		out.WriteString("- " + lead + each.Title + "\n")
	}
	return strings.TrimSpace(out.String())
}
