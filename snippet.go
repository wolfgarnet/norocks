package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/code"
	"github.com/wolfgarnet/pixframe/diff"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
)

const (
	// linesShown is how many lines of a place are shown at first, and
	// placesShown how many places.
	linesShown  = 12
	placesShown = 3
	// linesAround is how many unchanged lines are beside a suggestion.
	linesAround = 2
	// excerptsKept is how many are kept worked out.
	excerptsKept = 300
)

// excerpt is code as it is shown where something is said of it.
type excerpt struct {
	code code.Excerpt
	// lead says what it is and where, and gone that the lines are not in the
	// file.
	lead string
	gone bool
	// stamp is what the file was when it was read.
	stamp string
}

// excerptOf works out what is shown of a place, from its file's text now; ""
// for one that can't be read. Only what is found there is said to be there.
// before gives its text before the work, nil when it is about none.
func excerptOf(spot part.Spot, source string, before func() string) excerpt {
	whole := func(text string) code.Excerpt {
		return code.ExcerptOf(spot.File, text, 0, strings.Count(text, "\n")).Unnumbered()
	}
	if spot.Example {
		return excerpt{code: whole(spot.Text), lead: "An example, not in your code · " + spot.File}
	}
	where := func(first int, count int) string {
		if count == 1 {
			return fmt.Sprintf("%s · line %d", spot.File, first+1)
		}
		return fmt.Sprintf("%s · lines %d to %d", spot.File, first+1, first+count)
	}
	if at, done := spot.Done(source); done {
		count := strings.Count(*spot.Instead, "\n") + 1
		return excerpt{code: code.ExcerptOf(spot.File, source, at, at+count-1), lead: "As it was suggested, and is now · " + where(at, count)}
	}
	at, found := spot.Find(source)
	if !found && before != nil {
		text := before()
		if was, there := spot.Find(text); there {
			return excerpt{code: code.ExcerptOf(spot.File, text, was, was+spot.Lines()-1), lead: "Taken away by the work · was " + where(was, spot.Lines())}
		}
	}
	switch made, suggested := spot.Change(source); {
	case suggested:
		return excerpt{code: code.ExcerptOfChange(diff.Between(spot.File, source, made), linesAround), lead: "A suggestion, nothing is changed · " + where(at, spot.Lines())}
	case found:
		return excerpt{code: code.ExcerptOf(spot.File, source, at, at+spot.Lines()-1), lead: where(at, spot.Lines())}
	case spot.Instead != nil:
		change := diff.Between(spot.File, spot.Text+"\n", *spot.Instead+"\n")
		return excerpt{code: code.ExcerptOfChange(change, spot.Lines()).Unnumbered(), gone: true, lead: "A suggestion for lines that are not in " + spot.File + " as it is now"}
	}
	return excerpt{code: whole(spot.Text), gone: true, lead: "These lines are not in " + spot.File + " as it is now"}
}

// spotKey tells a place from others.
func spotKey(spot part.Spot) string {
	instead := "none"
	if spot.Instead != nil {
		instead = fmt.Sprintf("%q", *spot.Instead)
	}
	return fmt.Sprintf("%q %d %q %s %t %q", spot.File, spot.First, spot.Text, instead, spot.Example, spot.Shows)
}

// excerpt is what is shown of a place. The file is read again only when it
// has changed: a page is made often. scope is where what is said belongs.
func (app *app) excerpt(scope string, spot part.Spot) excerpt {
	folder, stamp, made := app.codeFolder(scope), "", app.inReview(scope)
	if spot.IsImage() {
		return excerpt{gone: folder == "" || app.sight(folder, spot).gone != ""} // it has no lines
	}
	switch {
	case spot.Example:
	case made != nil && made.Past():
		stamp = made.Last + codebase.Stamp(folder, spot.File)
	default:
		stamp = codebase.Stamp(folder, spot.File)
	}
	key := folder + "\n" + spotKey(spot)
	var before func() string
	if made != nil {
		key = made.Base + "\n" + key
		before = func() string {
			// As if it were gone, only the text there was is read.
			text, _, _ := made.Texts(build.Change{Path: spot.File, How: "gone"})
			return text
		}
	}
	if kept, ok := app.excerpts[key]; ok && kept.stamp == stamp {
		return kept
	}
	source := ""
	if stamp != "" {
		// One that can't be read has none of the lines, and says so.
		if made != nil {
			source, _ = workText(made, spot.File)
		} else {
			source, _ = codebase.Read(folder, spot.File)
		}
	}
	worked := excerptOf(spot, source, before)
	if worked.gone && made != nil && made.Past() {
		// What is said once the copy is gone goes by the application as it is.
		if source, err := codebase.Read(folder, spot.File); err == nil {
			if now := excerptOf(spot, source, nil); !now.gone {
				worked = now
			}
		}
	}
	worked.stamp = stamp
	if len(app.excerpts) >= excerptsKept {
		clear(app.excerpts)
	}
	app.excerpts[key] = worked
	return worked
}

// addCode shows the code something is about, where it names any, and offers
// to show it in its file, or for a review in what changed. scope is where what
// is said belongs. Without a folder there are only examples.
func (app *app) addCode(onto *widget.Container, scope string, title string, spots []part.Spot, within *slot) {
	if app.codeFolder(scope) == "" {
		spots = slices.DeleteFunc(slices.Clone(spots), func(spot part.Spot) bool { return !spot.Example })
	}
	if spots = app.addShown(onto, scope, spots, within); len(spots) == 0 {
		return
	}
	var keys []string
	for _, each := range spots {
		keys = append(keys, spotKey(each))
	}
	all := "all " + strings.Join(keys, "\n")
	shown := spots
	if len(spots) > placesShown && !app.unfolded[all] {
		shown = spots[:placesShown]
	}
	for _, each := range shown {
		app.addSpot(onto, scope, each, within)
	}
	var buttons []widget.PreferredSizeLocateableWidget
	if left := len(spots) - len(shown); left > 0 {
		buttons = append(buttons, app.kit.FlatButton("Show "+counted(left, "more place"), "", func() { app.unfold(all) }))
	}
	places := slices.DeleteFunc(slices.Clone(spots), func(spot part.Spot) bool { return spot.Example })
	if len(places) > 0 {
		label, run := "Show it in the code", func() { app.browser.explain(title, places) }
		if slices.ContainsFunc(places, func(spot part.Spot) bool { return spot.Instead != nil }) {
			label = "Show the change in the code"
		}
		if made := app.inReview(scope); made != nil {
			label, run = "Show it in what changed", func() { app.changesShown.explain(made, title, places) }
		}
		if len(places) > 1 {
			label += " · " + counted(len(places), "place")
		}
		var files []string
		for _, each := range places {
			if !slices.Contains(files, each.File) {
				files = append(files, each.File)
			}
		}
		buttons = append(buttons, app.kit.FlatButton(label, strings.Join(files, "\n"), run))
	}
	if len(buttons) > 0 {
		onto.AddChild(app.flow(within, buttons...))
	}
}

func (app *app) unfold(key string) {
	app.unfolded[key] = true
	app.refresh()
}

// addSpot shows one place: what it is, its lines, and what is said of them.
func (app *app) addSpot(onto *widget.Container, scope string, spot part.Spot, within *slot) {
	theme, made := app.palette, app.excerpt(scope, spot)
	box := app.column(8, app.kit.InsetsSimple(12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(theme.Background, theme.Border, int(pieceRadius*scale), max(1, int(scale)))
	})
	inside := &slot{width: max(0, within.width-int(24*app.kit.Factor()))}
	ink := color.Color(theme.Dim)
	if made.gone {
		ink = theme.Risk
	}
	box.AddChild(app.wrapped(app.small, made.lead, ink, inside))
	lines, key := made.code, spotKey(spot)
	if !app.unfolded[key] {
		lines = lines.Cut(linesShown)
	}
	snippet := code.NewSnippet(app.kit, lines)
	snippet.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}
	box.AddChild(snippet, app.wrapped(app.kit, spot.Note, theme.Text, inside))
	if lines.Lines() < made.code.Lines() {
		box.AddChild(app.flow(inside, app.kit.FlatButton("Show all "+counted(made.code.Lines(), "line"), "", func() { app.unfold(key) })))
	}
	onto.AddChild(box)
}

// codeOf is what looking for the code of a topic is called.
func codeOf(key string) string { return "code " + key }

// inCode is a topic as it is to be shown in the code, or with images of the project; false for one that
// isn't, or that is already.
func (topic topic) inCode(images bool) (prompt.Drawable, bool) {
	has := func(spots []part.Spot) bool {
		return slices.ContainsFunc(spots, func(each part.Spot) bool { return each.IsImage() == images })
	}
	switch {
	case topic.said != nil:
		return prompt.Drawable{}, false
	case topic.section != nil:
		return prompt.Drawable{Title: topic.section.Title, Body: topic.section.Body}, !has(topic.section.Code)
	}
	shown := topic.part
	if shown == nil || shown.Proposal != nil || !shown.Stands() || has(shown.Code) || !slices.Contains([]part.Kind{part.Step, part.Decision, part.Risk, part.Note}, shown.Kind) {
		return prompt.Drawable{}, false
	}
	return prompt.Drawable{Title: shown.Title, Body: shown.Body, Why: shown.Why}, true
}

// canShowCode says something can be asked to be shown in the code.
func (app *app) canShowCode(key string) bool { return app.canShow(key, false) }

// canShowImages says the same of the project's images.
func (app *app) canShowImages(key string) bool {
	return app.canShow(key, true) && len(app.imagesThere()) > 0
}

func (app *app) canShow(key string, images bool) bool {
	about, ok := app.topic(key)
	if !ok || app.demo || app.codeFolder(about.scope()) == "" || app.draws[codeOf(key)] != nil {
		return false
	}
	_, ok = about.inCode(images)
	return ok
}

// showCode asks for the code something is about.
func (app *app) showCode(key string) { app.showPlaces(key, false) }

// showImages asks for images of the project that show it.
func (app *app) showImages(key string) { app.showPlaces(key, true) }

func (app *app) showPlaces(key string, images bool) {
	if !app.canShow(key, images) || app.busy() {
		return
	}
	about, _ := app.topic(key)
	said, _ := about.inCode(images)
	name := codeOf(key)
	delete(app.undrawn, name)
	request := prompt.ShowCode(said, app.codeFolder(about.scope()))
	if images {
		request = prompt.ShowImages(said, app.imagesThere(), app.codeFolder(about.scope()))
	}
	run, err := app.start(request, nil)
	if err != nil {
		app.undrawn[name] = sentence(err.Error())
	} else {
		app.draws[name] = &drawing{run: run, keys: []string{key}, said: []prompt.Drawable{said}, code: true, images: images}
	}
	app.refresh()
}

// finishCode takes the code that was found.
func (app *app) finishCode(name string, drawn *drawing, last agent.Event) {
	defer app.refresh()
	spots, whyNot, err := []part.Spot(nil), "", last.Err
	if err == nil {
		spots, whyNot, err = prompt.ReadShown(last)
	}
	sort := "code"
	if drawn.images {
		sort, spots = "images", part.Imaged(spots)
	} else {
		spots = part.Coded(spots)
	}
	if err != nil {
		app.undrawn[name] = app.explain(err)
		return
	}
	if len(spots) == 0 {
		app.undrawn[name] = "Claude found no " + sort + " that shows it. " + whyNot
		return
	}
	about, ok := app.topic(drawn.keys[0])
	if !ok {
		return
	}
	// What was changed meanwhile isn't what was looked for.
	now, ok := about.inCode(drawn.images)
	if !ok || now.Title != drawn.said[0].Title || now.Body != drawn.said[0].Body {
		app.undrawn[name] = "It was changed while that was looked for. Ask for it again."
		return
	}
	if about.section != nil {
		about.section.Code = append(slices.Clone(about.section.Code), spots...)
		return
	}
	spots = append(slices.Clone(about.part.Code), spots...) // beside what there was of the other
	if err := app.change("Show it with "+sort, func() error { return app.board.ShowCode(about.part.ID, spots) }); err != nil {
		app.undrawn[name] = sentence(err.Error())
	}
}
