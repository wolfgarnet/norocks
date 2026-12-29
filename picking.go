package main

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/wolfgarnet/productmanager/codebase"
	"github.com/wolfgarnet/productmanager/material"
	"github.com/wolfgarnet/productmanager/question"
)

const (
	// pickedAtMost is how many materials are picked for a question.
	pickedAtMost = 3
	// documentsRead is how many of the application's documents are looked
	// in, and pickedSize the largest one picked, in bytes.
	documentsRead = 400
	pickedSize    = 40 << 10
	// pickTicks is how long after a change to a question it is picked for
	// again.
	pickTicks = 20
)

// library is the application's documents, read to pick from.
type library struct {
	folder  string
	sources []material.Source
	loading chan []material.Source
}

// readLibrary has the documents read; those read before serve meanwhile.
func (app *app) readLibrary() {
	folder := app.project.Folder
	if app.library.folder != folder {
		app.library = library{folder: folder}
	}
	if folder == "" || app.library.loading != nil {
		return
	}
	loading := make(chan []material.Source, 1)
	app.library.loading = loading
	go func() {
		files, _, err := codebase.Files(folder)
		if err != nil {
			loading <- nil // picked from nothing: the user can still add
			return
		}
		documents := codebase.Documents(files)
		var sources []material.Source
		for _, name := range documents[:min(len(documents), documentsRead)] {
			text, err := codebase.Read(folder, name)
			if err != nil || len(text) > pickedSize {
				continue
			}
			sources = append(sources, material.NewSource(material.Material{Name: name, Path: filepath.Join(folder, filepath.FromSlash(name))}, text))
		}
		loading <- sources
	}()
}

// pollLibrary takes the documents once they are read; true then.
func (app *app) pollLibrary() bool {
	select {
	case app.library.sources = <-app.library.loading:
		app.library.loading = nil
		return true
	default:
		return false
	}
}

// answerMaterial is an answer, to go along with another question.
func answerMaterial(answer *question.Answer) material.Material {
	line, _, _ := strings.Cut(answer.Turns[0].Asked, "\n")
	return material.Material{Name: answer.Title + ": " + cut(line, 40), Text: answer.Markdown()}
}

// pollPicks picks for the question as it is written.
func (box *askBox) pollPicks() {
	app := box.app
	if app.pollLibrary() {
		box.pickSoon = 1
	}
	if box.finding != nil {
		select {
		case found := <-box.finding:
			box.finding = nil
			box.offers = append(box.offers, found...)
			box.build()
		default:
		}
	}
	if text := box.editor.GetText(); text != box.pickedFor {
		box.pickedFor, box.pickSoon = text, pickTicks
	}
	if box.pickSoon == 0 {
		return
	}
	if box.pickSoon--; box.pickSoon == 0 {
		box.pick()
	}
}

// pick picks for the question as it is now.
func (box *askBox) pick() {
	if box.pickFor(box.app, box.asks.along.about+"\n"+box.editor.GetText(), box.asks.along.not) {
		box.build()
	}
}

// picksFor are the documents and earlier answers that share a question's
// words, but for those offered already and the answer it goes on from.
func (app *app) picksFor(words string, not *question.Answer, offers []*offer) []material.Material {
	if app.project.NoPicking {
		return nil
	}
	sources := slices.Clone(app.library.sources)
	for _, each := range app.project.Answers {
		if each.Waiting() || each == not {
			continue
		}
		if made := answerMaterial(each); len(made.Text) <= pickedSize {
			sources = append(sources, material.NewSource(made, made.Text))
		}
	}
	sources = slices.DeleteFunc(sources, func(source material.Source) bool {
		own := source.Path != "" && app.project.Written.Path != "" && source.Name == app.project.Written.Path
		return own || slices.ContainsFunc(offers, func(each *offer) bool {
			return !each.picked && each.material != nil && each.material.Same(source.Material)
		})
	})
	return material.Pick(sources, words, pickedAtMost)
}

// find looks for where the code asked about is used, and what its commits
// say of why. Both are offered, on unless the app isn't to pick.
func (box *askBox) find() {
	box.finding = nil
	app, place := box.app, box.asks.along.place
	folder, on := app.project.Folder, !app.project.NoPicking
	if place == nil || place.IsFolder() || folder == "" {
		return
	}
	asked, finding := *place, make(chan []*offer, 1)
	box.finding = finding
	go func() {
		var found []*offer
		add := func(name string, tip string, text string) {
			made := offerOf(material.Material{Name: name, Text: text}, on)
			made.tip = tip
			found = append(found, made)
		}
		if name := codebase.NameOf(asked.Name); name != "" {
			if files, _, err := codebase.Files(folder); err == nil {
				if uses := codebase.Uses(folder, files, name, asked.File, asked.First, asked.Last); uses.Count > 0 {
					add("Where "+name+" is used · "+counted(uses.Count, "place"), "The lines that name it, found by the app", uses.Text)
				}
			}
		}
		if history := codebase.History(folder, asked.File, asked.First, asked.Last); history.Count > 0 {
			add("Why it was changed · "+counted(history.Count, "commit"), "What the commits say that made it what it is", history.Text)
		}
		finding <- found
	}()
}
