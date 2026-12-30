package main

import (
	stdimage "image"
	"image/color"
	"regexp"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/wolfgarnet/pixframe/look"
)

// lineRoom is the height of a line of prose, in the size of its text.
const lineRoom = 1.45

// piece is some letters in one face and colour.
type piece struct {
	value string
	ink   color.Color
	face  *text.Face
}

// placed is a piece where its line has it.
type placed struct {
	piece
	across float64
}

// prose is text to read, wrapped to its width: with names really heavier and
// code in the code's face, which the framework's text can't have in one.
type prose struct {
	widget *widget.Widget
	// words are its letters without the marks.
	words string
	// lines are its own, before wrapping, and rows as they are shown.
	lines [][]piece
	rows  [][]placed
	plain *text.Face
	// width and face are what it was wrapped for.
	width int
	face  text.Face
	// centred has each row in the middle.
	centred bool
}

// inks are what a colour in marked text stands for.
type inks struct {
	heading string
	code    string
	plain   color.Color
}

// proseMark is a mark in what Markdown is rendered to.
var proseMark = regexp.MustCompile(`\[color=(#[0-9a-fA-F]{6})\]|\[/color\]`)

// lacking are letters Inter doesn't have, which would show as a box each, and
// what says the same.
var lacking = strings.NewReplacer("│", "›", "─", "–", "☐", "[ ]", "☑", "[x]", "✅", "✓", "✔", "✓", "❌", "✗", "\ufe0f", "")

// embolden has what isn't code in a heavier face.
func (prose *prose) embolden(face *text.Face, ink color.Color) {
	for _, line := range prose.lines {
		for index := range line {
			if line[index].face == prose.plain {
				line[index].face, line[index].ink = face, ink
			}
		}
	}
}

// newProse makes prose of rendered Markdown.
func (kits *kits) newProse(rendered string, inks inks) *prose {
	made := &prose{widget: widget.NewWidget(), plain: kits.kit.TextFace()}
	var words []string
	for line := range strings.SplitSeq(rendered, "\n") {
		bare := proseMark.ReplaceAllString(line, "")
		if bare != "" && strings.Trim(bare, "═") == "" {
			continue // a title stands out by its weight
		}
		if bare != "" && strings.Trim(bare, "─") == "" {
			line = strings.Replace(line, bare, "·  ·  ·", 1)
		}
		pieces := kits.pieces(line, inks)
		made.lines = append(made.lines, pieces)
		var whole strings.Builder
		for _, each := range pieces {
			whole.WriteString(each.value)
		}
		words = append(words, whole.String())
	}
	made.words = strings.Join(words, "\n")
	return made
}

func (kits *kits) pieces(line string, inks inks) []piece {
	var made []piece
	usual := piece{ink: inks.plain, face: kits.kit.TextFace()}
	now := []piece{usual}
	add := func(value string) {
		if value != "" {
			last := now[len(now)-1]
			if last.value = value; last.face != kits.kit.MonoFace() {
				last.value = lacking.Replace(value)
			}
			made = append(made, last)
		}
	}
	for {
		at := proseMark.FindStringSubmatchIndex(line)
		if at == nil {
			add(line)
			return made
		}
		add(line[:at[0]])
		switch {
		case at[2] >= 0:
			next := usual
			name := line[at[2]:at[3]]
			if ink, err := look.ParseColour(name); err == nil {
				next.ink = ink
			}
			switch name {
			case inks.heading:
				next.face = kits.strong.TextFace()
			case inks.code:
				next.face = kits.kit.MonoFace()
			}
			now = append(now, next)
		case len(now) > 1:
			now = now[:len(now)-1]
		}
		line = line[at[1]:]
	}
}

// advance is how wide letters are.
func advance(value string, face *text.Face) float64 { return text.Advance(value, *face) }

// wrap lays the lines out in a width, unless they are.
func (prose *prose) wrap(width int) {
	if prose.width == width && prose.face == *prose.plain && prose.rows != nil {
		return
	}
	prose.width, prose.face = width, *prose.plain
	prose.rows = [][]placed{}
	for _, line := range prose.lines {
		prose.rows = append(prose.rows, wrapLine(line, float64(width), !prose.centred)...)
	}
}

// itemLead is what a line of a list begins with: what follows is kept right of
// it.
var itemLead = regexp.MustCompile(`^\s*(?:•|☐|☑|\d+[.)]|\[[ xX]\])\s+`)

// wrapLine breaks a line between words, and a word too long for a line inside
// it. hangs keeps the rest of a list's item right of where it begins.
func wrapLine(line []piece, width float64, hangs bool) [][]placed {
	var whole strings.Builder
	for _, each := range line {
		whole.WriteString(each.value)
	}
	hang := 0.0
	if lead := itemLead.FindString(whole.String()); hangs && lead != "" && len(line) > 0 {
		if hang = advance(lead, line[len(line)-1].face); hang > width/3 {
			hang = 0
		}
	}
	rows := [][]placed{nil}
	across := 0.0
	put := func(value string, from piece, wide float64) {
		row := &rows[len(rows)-1]
		from.value = value
		// Letters beside others of the same kind are drawn as one.
		if last := len(*row) - 1; last >= 0 && (*row)[last].face == from.face && (*row)[last].ink == from.ink {
			(*row)[last].value += value
		} else {
			*row = append(*row, placed{piece: from, across: across})
		}
		across += wide
	}
	next := func() {
		rows = append(rows, nil)
		across = hang
	}
	for _, word := range wordsOf(line) {
		wide, bare := 0.0, 0.0
		for _, each := range word {
			wide += advance(each.value, each.face)
			bare += advance(strings.TrimRight(each.value, " "), each.face)
		}
		if across > hang && across+bare > width {
			next()
		}
		for _, each := range word {
			if across+bare <= width {
				put(each.value, each, advance(each.value, each.face))
				continue
			}
			for _, letter := range each.value {
				own := advance(string(letter), each.face)
				if across+own > width && across > hang && letter != ' ' {
					next()
				}
				put(string(letter), each, own)
			}
		}
	}
	return rows
}

// wordsOf cuts a line after its spaces. A word can have several pieces, as one
// in bold with a comma after it.
func wordsOf(line []piece) [][]piece {
	var words [][]piece
	var word []piece
	for _, each := range line {
		for _, part := range strings.SplitAfter(each.value, " ") {
			if part == "" {
				continue
			}
			if len(word) > 0 && strings.HasSuffix(word[len(word)-1].value, " ") {
				words, word = append(words, word), nil
			}
			cut := each
			cut.value = part
			word = append(word, cut)
		}
	}
	if len(word) > 0 {
		words = append(words, word)
	}
	return words
}

// rowHeight is the height of a line as shown.
func (prose *prose) rowHeight() float64 {
	metrics := (*prose.plain).Metrics()
	return (metrics.HAscent + metrics.HDescent) / 1.21 * lineRoom
}

func (prose *prose) GetWidget() *widget.Widget { return prose.widget }

func (prose *prose) Validate() {}

func (prose *prose) SetLocation(rect stdimage.Rectangle) {
	prose.widget.Rect = rect
	prose.wrap(rect.Dx())
}

// PreferredSize is for the width it last had.
func (prose *prose) PreferredSize() (int, int) {
	prose.wrap(prose.width)
	return 1, int(float64(len(prose.rows))*prose.rowHeight() + 0.5)
}

func (prose *prose) Update(update *widget.UpdateObject) { prose.widget.Update(update) }

func (prose *prose) Render(screen *ebiten.Image) {
	if prose.widget.GetVisibility() == widget.Visibility_Hide {
		return
	}
	prose.widget.Render(screen)
	height, rect, seen := prose.rowHeight(), prose.widget.Rect, screen.Bounds()
	metrics := (*prose.plain).Metrics()
	down := float64(rect.Min.Y) + (height-metrics.HAscent-metrics.HDescent)/2
	for _, row := range prose.rows {
		if down > float64(seen.Max.Y) {
			return
		}
		if down+height > float64(seen.Min.Y) {
			aside := 0.0
			if prose.centred && len(row) > 0 {
				last := row[len(row)-1]
				aside = max(0, (float64(rect.Dx())-last.across-advance(strings.TrimRight(last.value, " "), last.face))/2)
			}
			for _, each := range row {
				options := &text.DrawOptions{}
				// On one line whatever the face.
				options.GeoM.Translate(float64(rect.Min.X)+aside+each.across, down+metrics.HAscent-(*each.face).Metrics().HAscent)
				options.ColorScale.ScaleWithColor(each.ink)
				text.Draw(screen, each.value, *each.face, options)
			}
		}
		down += height
	}
}

// proseLayout holds prose, wrapped to the width it is given; as wrapLayout, it
// answers for its height from its last.
type proseLayout struct {
	prose    *prose
	slot     *slot
	relayout func()
}

func (layout *proseLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	return layout.prose.PreferredSize()
}

func (layout *proseLayout) Layout(children []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != layout.prose.width {
		layout.slot.width = rect.Dx()
		layout.prose.wrap(rect.Dx())
		layout.relayout()
	}
	for _, child := range children {
		child.SetLocation(rect)
	}
}
