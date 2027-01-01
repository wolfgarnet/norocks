package main

import (
	"fmt"

	"github.com/wolfgarnet/pixframe/code"
	"github.com/wolfgarnet/pixframe/diff"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/codebase"
	"github.com/wolfgarnet/norocks/part"
)

// finding is something said of the work, at one place in what changed.
type finding struct {
	title string
	label string
	tone  code.Tone
	spot  part.Spot
}

func (found finding) key() string { return found.title + "\n" + spotKey(found.spot) }

// inReview is the build whose files the code named in a scope is in: a
// review's, unless its copy is gone and what changed can't be read. Nil says it
// is the application's own.
func (app *app) inReview(scope string) *build.Build {
	id, reviewed := part.Reviewed(scope)
	if !reviewed {
		return nil
	}
	if made := app.build(id); made != nil && made.Readable() {
		return made
	}
	return nil
}

// codeFolder is where the code of a scope can be looked through.
func (app *app) codeFolder(scope string) string {
	if made := app.inReview(scope); made != nil && !made.Removed {
		return made.Folder
	}
	return app.project.Folder
}

// findings are what the review of a build says of places in it, in its order.
func (app *app) findings(made *build.Build) []finding {
	var found []finding
	for _, each := range app.board.In(part.Review(made.Iteration)).Parts {
		if !each.Stands() {
			continue
		}
		tone := code.ToneTalk
		switch {
		case each.Settled():
			tone = code.ToneDone
		case each.Kind == part.Risk:
			tone = code.ToneWarning
		}
		found = append(found, findingsOf(each.Title, each.Kind.String(), tone, part.Coded(each.Code))...)
	}
	return found
}

func findingsOf(title string, label string, tone code.Tone, spots []part.Spot) []finding {
	var found []finding
	for _, each := range spots {
		if !each.Example { // that is nowhere
			found = append(found, finding{title: title, label: label, tone: tone, spot: each})
		}
	}
	return found
}

// explain shows what changed at the places something is said of. What was
// said in a conversation comes after what the review has.
func (shown *changesWindow) explain(made *build.Build, title string, spots []part.Spot) {
	app, talk := shown.app, ""
	if app.talk.isOpen() {
		talk = app.talk.key
		app.talk.close()
	}
	shown.open(made)
	if !shown.isOpen() {
		return // it said why
	}
	shown.talk = talk
	asked := findingsOf(title, "Claude", code.ToneTalk, spots)
	if len(asked) == 0 {
		return
	}
	for index, each := range shown.findings {
		if each.key() == asked[0].key() {
			shown.stepTo(index)
			return
		}
	}
	shown.findings = append(shown.findings, asked...)
	shown.stepTo(len(shown.findings) - len(asked))
}

// step goes to the finding after the one on show, or before it with -1,
// round at the ends.
func (shown *changesWindow) step(direction int) {
	count := len(shown.findings)
	if shown.at < 0 && direction < 0 {
		shown.at = 0
	}
	shown.stepTo((shown.at + direction + count) % count)
}

func (shown *changesWindow) stepTo(at int) {
	shown.at, shown.pointing = at, true
	shown.browser.Show(shown.findings[at].spot.File) // annotates it
	shown.build()
}

// annotate puts what is said of a file under its lines: those there are, or
// those there were. Of lines that are neither it is said over the file.
func (shown *changesWindow) annotate(path string) {
	view := shown.browser.View
	var notes []code.Note
	for index, each := range shown.findings {
		if each.spot.File != path {
			continue
		}
		note := code.Note{Key: each.key(), Line: -1, Label: each.label, Tone: each.tone, Summary: each.title, Body: each.spot.Note, Open: index == shown.at}
		first, found := 0, false
		if shown.browser.Unread() == nil {
			if first, found = each.spot.Find(view.TextOn(diff.New)); !found {
				first, found = each.spot.Find(view.TextOn(diff.Old))
				note.Old = found
			}
		}
		if found {
			note.Scope, note.First, note.Line = true, first, first+each.spot.Lines()-1
		} else {
			note.Body += "\n\nThe lines this is about are not in the file as it is now."
		}
		notes = append(notes, note)
	}
	view.SetNotes(notes)
}

// where says which finding is on show, or how many there are.
func (shown *changesWindow) where() string {
	if shown.at < 0 {
		return counted(len(shown.findings), "place") + " explained from the review, under the lines."
	}
	return fmt.Sprintf("%d of %d  ·  %s", shown.at+1, len(shown.findings), brief(shown.findings[shown.at].title, 80))
}

// workText is a file as a build's work has it, or had when its copy went.
func workText(made *build.Build, path string) (string, error) {
	if made.Past() {
		return made.AtLast(path)
	}
	return codebase.Read(made.Folder, path)
}
