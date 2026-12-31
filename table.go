package main

import (
	stdimage "image"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/markdown"
)

// underHeads is the row of dashes a table has under its headings.
var underHeads = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)

// stretch is a piece of Markdown: text, or the cells of a table by row, its
// headings first.
type stretch struct {
	text  string
	cells [][]string
}

// cutTables cuts Markdown without fenced blocks into its text and its tables.
// The framework draws a table for a face with letters all as wide.
func cutTables(source string) []stretch {
	var made []stretch
	var text []string
	flush := func() {
		if whole := strings.Trim(strings.Join(text, "\n"), "\n"); strings.TrimSpace(whole) != "" {
			made = append(made, stretch{text: whole})
		}
		text = nil
	}
	isRow := func(line string) bool { return strings.HasPrefix(strings.TrimSpace(line), "|") }
	lines := strings.Split(source, "\n")
	for index := 0; index < len(lines); index++ {
		if !isRow(lines[index]) || index+1 >= len(lines) || !underHeads.MatchString(lines[index+1]) {
			text = append(text, lines[index])
			continue
		}
		flush()
		cells := [][]string{cellsOf(lines[index])}
		for index += 2; index < len(lines) && isRow(lines[index]); index++ {
			cells = append(cells, cellsOf(lines[index]))
		}
		index--
		made = append(made, stretch{cells: cells})
	}
	flush()
	return made
}

// hasTable says Markdown has a table in it.
func hasTable(source string) bool {
	return slices.ContainsFunc(cutTables(source), func(each stretch) bool { return each.cells != nil })
}

// cellsOf cuts a row at its bars, but for those escaped or in code.
func cellsOf(row string) []string {
	row = strings.TrimPrefix(strings.TrimSpace(row), "|")
	var cells []string
	var cell strings.Builder
	inCode, escaped := false, false
	flush := func() {
		cells = append(cells, strings.TrimSpace(cell.String()))
		cell.Reset()
	}
	for _, letter := range row {
		switch {
		case escaped:
			if letter != '|' {
				cell.WriteRune('\\')
			}
			cell.WriteRune(letter)
			escaped = false
			continue
		case letter == '\\':
			escaped = true
			continue
		case letter == '`':
			inCode = !inCode
		case letter == '|' && !inCode:
			flush()
			continue
		}
		cell.WriteRune(letter)
	}
	if escaped {
		cell.WriteRune('\\')
	}
	if strings.TrimSpace(cell.String()) != "" {
		flush()
	}
	return cells
}

// table shows a table: columns under each other, each cell wrapped in its own.
func (app *app) table(cells [][]string, style markdown.Style, inks inks, slot *slot) *widget.Container {
	layout := &tableLayout{slot: slot, width: slot.width, relayout: app.relayout, factor: app.kit.Factor}
	columns := 0
	for _, row := range cells {
		columns = max(columns, len(row))
	}
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(layout),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	for index, row := range cells {
		var shown []*prose
		for column := range columns {
			value := ""
			if column < len(row) {
				value = lineBreak.ReplaceAllString(row[column], "\n")
			}
			cell := app.newProse(markdown.Render(value, style), inks)
			if index == 0 {
				cell.embolden(app.strong.TextFace(), app.palette.Strong)
			}
			cell.selectable()
			cell.cell = true
			shown = append(shown, cell)
			holder.AddChild(cell)
		}
		layout.rows = append(layout.rows, shown)
	}
	for range len(cells) - 1 {
		line := widget.NewContainer(widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(app.palette.Border)))
		layout.lines = append(layout.lines, line)
		holder.AddChild(line)
	}
	return holder
}

// lineBreak is the only way a cell can have more than one line.
var lineBreak = regexp.MustCompile(`(?i)<br\s*/?>`)

const (
	columnGap = 20
	rowGap    = 8
)

// tableLayout places the cells of a table. As proseLayout, it answers for its
// height from its last width.
type tableLayout struct {
	rows     [][]*prose
	lines    []*widget.Container
	slot     *slot
	width    int
	relayout func()
	factor   func() float64
}

// columns are how wide each is: as its widest cell when there is room, else
// those that need more than their share have what the others leave.
func (layout *tableLayout) columns() []int {
	wants := make([]int, len(layout.rows[0]))
	for _, row := range layout.rows {
		for column, cell := range row {
			wants[column] = max(wants[column], cell.natural())
		}
	}
	room := layout.width - (len(wants)-1)*int(columnGap*layout.factor())
	byWant := make([]int, len(wants))
	for column := range wants {
		byWant[column] = column
	}
	slices.SortStableFunc(byWant, func(one int, other int) int { return wants[one] - wants[other] })
	for index, column := range byWant {
		wants[column] = max(1, min(wants[column], room/(len(wants)-index)))
		room -= wants[column]
	}
	return wants
}

// place lays the cells out from a corner, and says how high they are.
func (layout *tableLayout) place(at stdimage.Point, put bool) int {
	columns := layout.columns()
	factor := layout.factor()
	gap, down := int(rowGap*factor), at.Y
	for index, row := range layout.rows {
		if index > 0 {
			down += gap
			if put {
				layout.lines[index-1].SetLocation(stdimage.Rect(at.X, down, at.X+layout.width, down+max(1, int(factor))))
			}
			down += max(1, int(factor)) + gap
		}
		height, across := 0, at.X
		for column, cell := range row {
			cell.wrap(columns[column])
			_, own := cell.PreferredSize()
			height = max(height, own)
			if put {
				cell.SetLocation(stdimage.Rect(across, down, across+columns[column], down+own))
			}
			across += columns[column] + int(columnGap*factor)
		}
		down += height
	}
	return down - at.Y
}

func (layout *tableLayout) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) {
	return 1, layout.place(stdimage.Point{}, false)
}

func (layout *tableLayout) Layout(_ []widget.PreferredSizeLocateableWidget, rect stdimage.Rectangle) {
	if rect.Dx() != layout.width {
		layout.width, layout.slot.width = rect.Dx(), rect.Dx()
		layout.relayout()
	}
	layout.place(rect.Min, true)
}

// natural is how wide prose is when nothing is wrapped.
func (prose *prose) natural() int {
	widest := 0.0
	for _, line := range prose.lines {
		wide := 0.0
		for _, each := range line {
			wide += advance(each.value, each.face)
		}
		widest = max(widest, wide)
	}
	return int(math.Ceil(widest)) + 1
}
