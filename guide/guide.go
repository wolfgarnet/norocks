// Package guide is a spec told to a person: what it is about, and a card for each thing in
// it, told as simply or as technically as they want. It changes nothing in the spec.
package guide

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/wolfgarnet/norocks/part"
)

// Status is how far something is, as the spec has it; "" when it doesn't say.
type Status string

// The states there are.
const (
	Done     Status = "done"
	UnderWay Status = "under_way"
	NotBegun Status = "not_begun"
)

// Statuses are all of them, the furthest first.
var Statuses = []Status{Done, UnderWay, NotBegun}

// String is a status in words.
func (status Status) String() string {
	return map[Status]string{Done: "Done", UnderWay: "Under way", NotBegun: "Not begun"}[status]
}

// Level is how technical a card is told.
type Level int

// The levels, the simplest first. Plain is where a card begins.
const (
	Simplest Level = iota
	Plain
	Detailed
	Technical
)

// String is a level in words.
func (level Level) String() string {
	return [...]string{"Very simple", "In plain words", "With more detail", "Technical"}[level]
}

// Within says there is such a level.
func (level Level) Within() bool { return level >= Simplest && level <= Technical }

// Way is a way to show what a card is about.
type Way string

// The ways there are.
const (
	Steps    Way = "steps"
	Compared Way = "compared"
	Screen   Way = "screen"
	Everyday Way = "everyday"
	InCode   Way = "code"
)

// Ways are all of them, as they are offered.
var Ways = []Way{Steps, Compared, Screen, Everyday, InCode}

// String is what a way is called, as in a menu.
func (way Way) String() string {
	return map[Way]string{
		Steps: "Step by step", Compared: "Side by side, or in numbers", Screen: "As a sketch of a screen", Everyday: "As an everyday example", InCode: "In the code",
	}[way]
}

// Passage is a piece of the spec, as it was when it was read. Lines count from 1.
type Passage struct {
	From int    `json:"from"`
	To   int    `json:"to"`
	Text string `json:"text"`
}

// Term is a word one needs to know, and what it means.
type Term struct {
	Name  string `json:"name"`
	Means string `json:"means"`
}

// Telling is something told: Markdown, a figure where it helps, and the words to know.
type Telling struct {
	Text   string       `json:"text"`
	Figure *part.Figure `json:"figure,omitempty"`
	Terms  []Term       `json:"terms,omitempty"`
}

// Picture is a card shown in one of the ways.
type Picture struct {
	Way    Way          `json:"way"`
	Text   string       `json:"text,omitempty"`
	Figure *part.Figure `json:"figure,omitempty"`
	Sketch *part.Sketch `json:"sketch,omitempty"`
	Code   []part.Spot  `json:"code,omitempty"`
}

// Empty says there is nothing in it to see.
func (picture *Picture) Empty() bool {
	return picture.Text == "" && picture.Figure == nil && picture.Sketch == nil && len(picture.Code) == 0
}

// Exchange is something asked about a card, and the answer.
type Exchange struct {
	Asked string `json:"asked"`
	Telling
}

// Card is one thing in the spec.
type Card struct {
	Title string `json:"title"`
	// Group is what it stands under in the list, "" for nothing.
	Group string `json:"group,omitempty"`
	// Short says in a line what it is.
	Short  string `json:"short"`
	Status Status `json:"status,omitempty"`
	// Says is the line of the spec that the status is from.
	Says     string    `json:"says,omitempty"`
	Passages []Passage `json:"passages"`
	// Level is the one it is told at, and Told what was told, by level.
	Level    Level              `json:"level"`
	Told     map[Level]*Telling `json:"told,omitempty"`
	Pictures []*Picture         `json:"pictures,omitempty"`
	Thread   []Exchange         `json:"thread,omitempty"`
	// Check is it looked for in the code; nil for not yet.
	Check *Check `json:"check,omitempty"`
	// Was is its words as they were when it was told, while they are others now.
	Was string `json:"was,omitempty"`
}

// Telling is what is told at the card's level; nil for nothing yet.
func (card *Card) Telling() *Telling { return card.Told[card.Level] }

// Tell keeps what was told at a level.
func (card *Card) Tell(level Level, told *Telling) {
	if card.Told == nil {
		card.Told = map[Level]*Telling{}
	}
	card.Told[level] = told
}

// Known is what was told that is nearest to a level, to tell the same anew; nil for nothing.
func (card *Card) Known(level Level) *Telling {
	for away := range Technical + 1 {
		for _, each := range []Level{level - away, level + away} {
			if told := card.Told[each]; told != nil {
				return told
			}
		}
	}
	return nil
}

// Show keeps a picture, in the place of one made in the same way.
func (card *Card) Show(picture *Picture) {
	card.Hide(picture.Way)
	card.Pictures = append(card.Pictures, picture)
}

// Hide removes the picture made in a way.
func (card *Card) Hide(way Way) {
	card.Pictures = slices.DeleteFunc(card.Pictures, func(each *Picture) bool { return each.Way == way })
}

// Words are the spec's own on it.
func (card *Card) Words() string {
	var texts []string
	for _, each := range card.Passages {
		texts = append(texts, each.Text)
	}
	return strings.Join(texts, "\n\n")
}

// Lines says where in the spec its words are.
func (card *Card) Lines() string {
	var places []string
	for _, each := range card.Passages {
		if each.From == each.To {
			places = append(places, fmt.Sprint(each.From))
			continue
		}
		places = append(places, fmt.Sprintf("%d to %d", each.From, each.To))
	}
	if len(places) == 1 && card.Passages[0].From == card.Passages[0].To {
		return "Line " + places[0]
	}
	return "Lines " + strings.Join(places, ", ")
}

// Guide is a spec, told.
type Guide struct {
	// Path is where the spec is in the application's folder; "" for the project's own.
	Path  string `json:"path"`
	Title string `json:"title"`
	// About is what the whole is about, in Markdown.
	About  string       `json:"about"`
	Figure *part.Figure `json:"figure,omitempty"`
	// LeftOut says what of the spec has no card.
	LeftOut string  `json:"left_out,omitempty"`
	Cards   []*Card `json:"cards"`
	// NextAt is the card the spec says comes next: 1 is the first, and 0 is for none said.
	NextAt int `json:"next_at,omitempty"`
	// Undecided are the lines that say something is still open.
	Undecided []Passage `json:"undecided,omitempty"`
	// At is the card the user is at: 1 is the first, and 0 the whole.
	At int `json:"at,omitempty"`
	// Sum tells the text it was made of.
	Sum string `json:"sum"`
	// Text is that text, to find what is new in it later, and Fresh what is new in it
	// and in no card.
	Text  string    `json:"text,omitempty"`
	Fresh string    `json:"fresh,omitempty"`
	When  time.Time `json:"when"`
}

// Sum stands for a text.
func Sum(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:8])
}

// Card is the one the user is at; nil at the whole.
func (guide *Guide) Card() *Card {
	if guide.At < 1 || guide.At > len(guide.Cards) {
		return nil
	}
	return guide.Cards[guide.At-1]
}

// Count is how many cards have a status.
func (guide *Guide) Count(status Status) int {
	count := 0
	for _, each := range guide.Cards {
		if each.Status == status {
			count++
		}
	}
	return count
}

// Progress is how much is done as a figure, counted here; nil when the spec says nothing
// of it.
func (guide *Guide) Progress() *part.Figure {
	made := &part.Figure{Shape: part.Bars, Title: "How far it is", Unit: "Cards", Basis: part.Counted, From: "what the spec says itself"}
	told := 0
	for _, each := range Statuses {
		count := guide.Count(each)
		told += count
		made.Rows = append(made.Rows, part.FigureRow{Name: each.String(), Value: float64(count)})
	}
	if told == 0 {
		return nil
	}
	if left := len(guide.Cards) - told; left > 0 {
		made.Rows = append(made.Rows, part.FigureRow{Name: "No status in the spec", Value: float64(left)})
	}
	return made
}

// Keep takes over from the guide before it what was told of cards whose words are the
// same still, and where the user was.
func (guide *Guide) Keep(before *Guide) {
	if before == nil {
		return
	}
	at := before.Card()
	for index, each := range guide.Cards {
		place := slices.IndexFunc(before.Cards, func(old *Card) bool { return old.Title == each.Title && old.Words() == each.Words() })
		if place < 0 {
			continue
		}
		old := before.Cards[place]
		each.Level, each.Told, each.Pictures, each.Thread = old.Level, old.Told, old.Pictures, old.Thread
		each.Check, each.Was = old.Check, old.Was
		if old == at {
			guide.At = index + 1
		}
	}
}
