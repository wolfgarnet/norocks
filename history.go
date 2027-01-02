package main

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/menu"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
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
	// cards are the parts it brought.
	cards []string
	// stint is the work it was said in; nil for none known.
	stint *stint
	// about is a turn to tell what became of: it is work of its own now, or
	// took the place of a plan that is kept.
	about *question.Turn
	// when is when the user said it; zero for not known.
	when time.Time
}

// history is all that was said in a session before what its screen shows
// now, the oldest first.
func (app *app) history(answer *question.Answer, stands stage) []said {
	turns := len(answer.Turns)
	switch stands {
	case thinking, noReply, dividing:
		turns-- // the screen says what was asked
	case answeredIt:
		turns = answeredTurn(answer)
	case exploringIt:
		turns--
	}
	before := stands == thinking || stands == noReply || stands == dividing || stands == answeredIt || stands == exploringIt
	log := app.happenings(answer, stands)
	var made []said
	logUntil := func(when time.Time) {
		for len(log) > 0 && (when.IsZero() || log[0].when.Before(when)) {
			made = append(made, log[0].said)
			log = log[1:]
		}
	}
	adrift, last := app.adrift(answer), -1
	if stands == deciding {
		// The one asked about is large; the others wait their turn.
		adrift = slices.DeleteFunc(adrift, func(id string) bool { return app.board.Find(id).Asks() })
	}
	planned := turns - 1
	for planned > 0 && answer.Turns[planned].Led != "" {
		planned-- // that is told elsewhere
	}
	for _, index := range app.toldTurns(answer, stands, turns) {
		turn := &answer.Turns[index]
		if !turn.When.IsZero() {
			logUntil(turn.When)
		}
		made = append(made, said{you: turn.Asked, turn: -1, when: turn.When})
		planning := index == planned && app.build(answer.Job()) == nil && !before
		switch {
		case len(turn.Sections) > 0 || turn.Reply != "":
			made = append(made, said{turn: index, stint: ofTurn(turn)})
		case turn.Work && !planning:
			plan := turn.Plan
			if plan == "" && len(turn.Cards) == 0 {
				plan = "*Said what it would do, for you to settle.*"
			}
			last = len(made)
			made = append(made, said{text: plan, turn: -1, cards: turn.Cards, stint: ofTurn(turn)})
		}
		if turn.Led != "" || turn.Before != nil && app.build(answer.Job()) == nil {
			made = append(made, said{turn: -1, about: turn})
		}
	}
	if last >= 0 {
		made[last].cards = slices.Concat(made[last].cards, adrift)
	}
	if before {
		if len(answer.Turns) > turns && !answer.Turns[turns].When.IsZero() {
			logUntil(answer.Turns[turns].When)
			return made
		}
	}
	logUntil(time.Time{})
	return made
}

// toldTurns are the turns that are told of, of the first so many: all, or of an
// idea those of the path on show, but for the one its screen has.
func (app *app) toldTurns(answer *question.Answer, stands stage, turns int) []int {
	if !answer.Idea {
		made := make([]int, turns)
		for index := range made {
			made[index] = index
		}
		return made
	}
	last := len(answer.Turns) - 1
	if stands == exploringIt {
		last = answer.LastOn(answer.At)
	}
	return slices.DeleteFunc(answer.Line(answer.At), func(index int) bool { return index == last })
}

// adrift are a session's questions and choices that no turn is known to have
// brought, as from before that was kept. They go with its latest plan.
func (app *app) adrift(answer *question.Answer) []string {
	var made []string
	for _, each := range app.decidedHere(answer) {
		known := slices.ContainsFunc(answer.Turns, func(turn question.Turn) bool { return slices.Contains(turn.Cards, each.ID) })
		if !known && !isReview(each) {
			made = append(made, each.ID)
		}
	}
	return made
}

// answeredTurn is the last turn answered in words, when the work a later one
// led to is gone.
func answeredTurn(answer *question.Answer) int {
	index := len(answer.Turns) - 1
	for index > 0 && (answer.Turns[index].Work || answer.Turns[index].Led != "") {
		index--
	}
	return index
}

// happenings are what came up during a session's work, in order: what was said,
// and what was found in it and settled.
func (app *app) happenings(answer *question.Answer, stands stage) []happened {
	var made []happened
	stints := app.stints(answer)
	for _, each := range app.logOf(answer, stands) {
		entry := said{text: each.Text, turn: -1, stint: stintAt(stints, each.When)}
		if each.Kind == build.You {
			entry = said{you: each.Text, turn: -1, when: each.When}
		}
		made = append(made, happened{when: each.When, said: entry})
	}
	for _, each := range app.reviewed(answer, stands) {
		at := slices.IndexFunc(made, func(before happened) bool { return before.when.After(each.When) })
		if at < 0 {
			at = len(made)
		}
		made = slices.Insert(made, at, happened{when: each.When, said: said{turn: -1, cards: []string{each.ID}}})
	}
	return made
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
	case stopped, finished, keptIt:
	default:
		return entries
	}
	last := len(entries) - 1
	for index := last; index >= 0 && entries[index].Kind != build.You; index-- {
		if entries[index].Kind == build.Says {
			return slices.Delete(entries, index, index+1)
		}
	}
	if last >= 0 && entries[last].Kind == build.Problem {
		return entries[:last]
	}
	return entries
}

// addHistory puts what was said over what the session has come to.
func (page *sessionPage) addHistory(answer *question.Answer, stands stage) {
	app := page.app
	all := app.history(answer, stands)
	if first := app.answer(answer.From); first != nil {
		page.offers(page.content, app.small.FlatButton("← Asked for in: "+brief(first.Title, 60), "Shows that session", func() { app.openSession(first.ID) }))
	}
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
			page.news.forget()
			page.historyFrom = max(0, from-historyShown)
			app.refresh()
		}))
	}
	told := lastSaid(all, stands)
	for shown := all[from:]; len(shown) > 0; {
		if shown[0].you != "" {
			page.addYou(shown[0].you, shown[0].when)
			shown = shown[1:]
			continue
		}
		// What the agent said until the user spoke again is one card.
		until := slices.IndexFunc(shown, func(each said) bool { return each.you != "" })
		if until < 0 {
			until = len(shown)
		}
		page.addSaid(answer, shown[:until], told)
		shown = shown[until:]
	}
	if stands.waits() {
		return // what is said next goes right on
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
	page.app.comesIn(page.content, 12, page.news.came("you/"+text), func(onto *widget.Container) { page.putYou(onto, text, when) })
}

func (page *sessionPage) putYou(onto *widget.Container, text string, when time.Time) {
	app, theme := page.app, page.app.palette
	whole := text
	if !page.finds.isOpen() {
		text = shorten(text) // all of it is looked in otherwise
	}
	fill, ink := app.yours(text)
	bubble := app.bubble(page.room(), text, fill, ink, true)
	app.copies(bubble, func() string { return whole })
	onto.AddChild(bubble)
	if when.IsZero() {
		return
	}
	shown := when.Local().Format("15:04")
	if now := app.now(); now.Local().YearDay() != when.Local().YearDay() || now.Year() != when.Year() {
		shown = when.Local().Format("2 Jan 15:04")
	}
	small := widget.NewText(widget.TextOpts.Text(shown, app.small.TextFace(), theme.Dim))
	onto.AddChild(app.ends(app.column(0, app.kit.InsetsSimple(0)), app.column(0, app.kit.InsetsSimple(0)), small))
}

// name tells something said from the rest.
func (each said) name() string {
	switch {
	case each.about != nil:
		return "became/" + each.about.Asked
	case each.turn >= 0:
		return "answer/" + strconv.Itoa(each.turn)
	case each.text == "" && len(each.cards) > 0:
		return "card/" + each.cards[0]
	}
	return "said/" + each.text
}

// addSaid is a card with all the agent said in a row. What is new in it comes
// in by itself, and a new one as a whole.
func (page *sessionPage) addSaid(answer *question.Answer, all []said, told map[*stint]*said) {
	app := page.app
	came := make([]time.Time, len(all))
	for index, each := range all {
		came[index] = page.news.came(each.name())
	}
	done, shows := (*stint)(nil), false
	for index := range all {
		if each := all[index].stint; each != nil {
			done, shows = each, told[each] == &all[index]
		}
	}
	page.addTheirs(came[0], app.wordsOf(answer, all), done, shows, func(theirs *widget.Container) {
		for index, each := range all {
			if came[index].Equal(came[0]) {
				came[index] = time.Time{}
			}
			app.comesIn(theirs, 8, came[index], func(onto *widget.Container) { page.addOne(onto, answer, each) })
		}
	})
}

func (page *sessionPage) addOne(onto *widget.Container, answer *question.Answer, each said) {
	app := page.app
	switch {
	case each.about != nil:
		page.addBecame(onto, answer, each.about)
	case each.turn < 0:
		if each.text != "" {
			onto.AddChild(app.markdown(each.text, &page.theirs)...)
		}
		if len(each.cards) > 0 {
			page.addCards(onto, &page.theirs, each.cards)
		}
	default:
		if reply := answer.Turns[each.turn].Reply; reply != "" {
			onto.AddChild(app.markdown(reply, &page.theirs)...)
		} else if gist := answer.Turns[each.turn].Gist; gist != "" {
			onto.AddChild(app.markdown(gist, &page.theirs)...)
		}
		app.addWalk(onto, &page.theirs, answer, answer.Turns[each.turn].Walk, false)
		for place := range answer.Turns[each.turn].Sections {
			path := []int{each.turn, place}
			if answer.Section(path...).Way != nil {
				page.addWay(onto, &page.waysBefore, answer, path, false)
				continue
			}
			page.addSection(onto, &page.theirs, answer, answer.Section(path...), path)
		}
	}
}

// wordsOf is all the agent said in a row, as text.
func (app *app) wordsOf(answer *question.Answer, all []said) string {
	var words []string
	add := func(text string) {
		if text = strings.TrimSpace(text); text != "" {
			words = append(words, text)
		}
	}
	for _, each := range all {
		switch {
		case each.about != nil:
		case each.turn < 0:
			add(each.text)
			for _, id := range each.cards {
				if shown := app.board.Find(id); shown != nil {
					add(cardText(shown))
				}
			}
		default:
			add(answer.Turns[each.turn].Reply)
			add(answer.Turns[each.turn].Gist)
			add(answer.Turns[each.turn].Walk.Words())
			for _, section := range answer.Turns[each.turn].Sections {
				add(section.Title + "\n\n" + section.Body)
			}
		}
	}
	return strings.Join(words, "\n\n")
}

// addTheirs is a card for what the agent said until the user spoke again: at
// the left, with its name in a colour of its own. fill puts it in. What was done for it is under
// a right click, and where it shows on a button too.
func (page *sessionPage) addTheirs(came time.Time, whole string, done *stint, shows bool, fill func(theirs *widget.Container)) {
	app, theme := page.app, page.app.palette
	card := app.column(8, app.kit.Insets(20, 20, 12, 12))
	app.kit.Background(card, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(theme.Raised, theme.Border, int(cardRadius*scale), max(1, int(scale)))
	})
	card.AddChild(app.ends(app.icon(markClaude, theme.Agent), app.wrapped(app.strong, "Claude", theme.Agent, &slot{}), app.deedsButton(done, shows)))
	var more []menu.Item
	if done.some() {
		more = app.deedItems(done)
	}
	app.copies(card, func() string { return whole }, more...)
	fill(card)
	app.comesIn(page.content, 12, came, func(onto *widget.Container) {
		holder := app.column(0, app.kit.Insets(0, theirsRest, 0, 0))
		holder.AddChild(card)
		onto.AddChild(holder)
	})
}

// room is how wide what is read is, before it is laid out too.
func (page *sessionPage) room() float64 {
	factor := page.app.kit.Factor()
	width := readingWidth * factor
	if rect := page.container.GetWidget().Rect; rect.Dx() > 0 {
		middle, _ := page.app.places(rect, page.app.wantsBeside())
		width = float64(middle.Dx())
	}
	// The content's sides, and the room its scrollbar takes.
	return width - (2*20+12)*factor
}

// toNow scrolls to what the session has come to, with a little of what was
// said before over it.
func (page *sessionPage) toNow() {
	page.scroll.ScrollBy(-toTheEnd)
	if page.begins != nil {
		page.scrollTo(page.begins)
	}
}

// planText is what the agent said beside its cards: how it understands it, and
// its notes.
func planText(meaning string, work []part.Part) string {
	var out strings.Builder
	out.WriteString(meaning)
	for _, each := range work {
		if each.Kind == part.Note {
			out.WriteString("\n\n**" + each.Title + "**\n\n" + each.Body)
		}
	}
	return strings.TrimSpace(out.String())
}
