package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/code"
	"github.com/wolfgarnet/pixframe/diff"

	"github.com/wolfgarnet/norocks/part"
)

// explanation is code shown to say what something means: places one after
// another, each with what is said of it.
type explanation struct {
	title string
	spots []part.Spot
	at    int
	// from is the page it was opened on, and gone says the lines are not in
	// the file any more.
	from page
	gone bool
}

func (shown *explanation) spot() part.Spot { return shown.spots[shown.at] }

// addCode offers to show the code something is about, where it names any.
func (app *app) addCode(onto *widget.Container, title string, spots []part.Spot, within *slot) {
	if len(spots) == 0 || app.project.Folder == "" {
		return
	}
	label := "Show it in the code"
	if slices.ContainsFunc(spots, func(spot part.Spot) bool { return spot.Instead != nil }) {
		label = "Show the change in the code"
	}
	if len(spots) > 1 {
		label += " · " + counted(len(spots), "place")
	}
	var files []string
	for _, each := range spots {
		if !slices.Contains(files, each.File) {
			files = append(files, each.File)
		}
	}
	onto.AddChild(app.flow(within, app.kit.FlatButton(label, strings.Join(files, "\n"), func() { app.browser.explain(title, spots) })))
}

// explain shows places in the code, one at a time.
func (page *codePage) explain(title string, spots []part.Spot) {
	from := page.app.page
	page.app.lookInto(func() { page.app.show(onCode) })
	page.explained = &explanation{title: title, spots: spots, from: from}
	page.stepTo(0)
}

// stepTo shows one of the places explained.
func (page *codePage) stepTo(at int) {
	page.explained.at = at
	page.browser.Show(page.explained.spot().File) // annotates it
	page.app.refresh()
}

// annotate puts what is said of the place explained under its lines, when its
// file is the one on show. Lines that are gone are not guessed at.
func (page *codePage) annotate() {
	shown := page.explained
	if shown == nil || page.browser.Shown() != shown.spot().File {
		return
	}
	spot := shown.spot()
	note := code.Note{
		Key: "explained", Open: true, Label: "Claude", Tone: code.ToneTalk,
		Summary: spot.Note, OpenSummary: brief(shown.title, 80), Body: spot.Note,
	}
	page.pointing = true
	first, found := spot.Find(page.view.TextOn(diff.Old))
	if shown.gone = !found || page.browser.Unread() != nil; shown.gone {
		note.Line = -1 // over the file: what was said is there to read all the same
		page.view.SetNotes([]code.Note{note})
		return
	}
	note.Scope, note.First, note.Line = true, first, first+spot.Lines()-1
	if spot.Instead != nil {
		if lines := strings.Count(*spot.Instead, "\n") + 1; *spot.Instead != "" {
			note.Line = first + lines - 1
		} else {
			note.Old = true
		}
	}
	page.view.SetNotes([]code.Note{note})
	if spot.Instead == nil {
		page.view.Pick(first, first+spot.Lines()-1)
	}
}

// suggested is a file with what is suggested at the place explained; nil when
// that is not in it.
func (page *codePage) suggested(path string, source string) *diff.File {
	if page.explained == nil || page.explained.spot().File != path {
		return nil
	}
	made, ok := page.explained.spot().Change(source)
	if !ok {
		return nil
	}
	return diff.Between(path, source, made)
}

// suggests says the file on show has a suggestion in it: its lines are not the
// file's, so nothing is asked about them.
func (page *codePage) suggests() bool {
	return page.explained != nil && !page.explained.gone && page.explained.spot().Instead != nil && page.explained.spot().File == page.path
}

// stopExplaining goes back to where the code was shown from; false when none
// is explained.
func (page *codePage) stopExplaining() bool {
	if page.explained == nil {
		return false
	}
	from := page.explained.from
	page.forget()
	page.app.show(from)
	return true
}

// forget ends an explanation where it is, and takes what it put in the file
// away.
func (page *codePage) forget() {
	if page.explained == nil {
		return
	}
	page.explained, page.pointing = nil, false
	page.view.SetNotes(nil)
	page.view.Unpick()
	page.browser.Refresh() // of what was suggested
	page.settle()
}

// addExplained says over the code what is explained, and goes on in it.
func (page *codePage) addExplained() {
	app, theme, shown := page.app, page.app.palette, page.explained
	say := func(text string, ink color.Color) { page.header.AddChild(app.wrapped(app.kit, text, ink, &page.width)) }
	spot := shown.spot()
	lead := brief(shown.title, 80)
	if len(shown.spots) > 1 {
		lead = fmt.Sprintf("%d of %d  ·  %s", shown.at+1, len(shown.spots), lead)
	}
	say(lead, theme.Text)
	switch {
	case shown.gone:
		say("The lines this is about are not in "+spot.File+" as they were: the code has changed since.", theme.Risk)
	case spot.Instead != nil:
		say("A suggestion: the lines with + would be new, those with - would go. Nothing is changed.", theme.Dim)
	}
	var buttons []widget.PreferredSizeLocateableWidget
	if page.path != spot.File {
		buttons = append(buttons, app.button("Back to the place", spot.File, theme.Button, theme.Text, func() { page.stepTo(shown.at) }))
	}
	if shown.at > 0 {
		buttons = append(buttons, app.button("← Previous", "", theme.Button, theme.Text, func() { page.stepTo(shown.at - 1) }))
	}
	last := shown.at == len(shown.spots)-1
	if !last {
		buttons = append(buttons, app.button("Next →", "", theme.Accent, theme.OnKind, func() { page.stepTo(shown.at + 1) }))
	}
	fill, ink := theme.Button, theme.Text
	if last {
		fill, ink = theme.Accent, theme.OnKind
	}
	buttons = append(buttons, app.button("Done", "Back to where you were (Escape)", fill, ink, func() { page.stopExplaining() }))
	page.header.AddChild(app.flow(&page.width, buttons...))
}
