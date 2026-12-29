package main

import (
	stdimage "image"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const compared = "It differs:\n\n| | As it stands | **The change** |\n|---|:--|---|\n| Host | Headline says they aren't told why, though your outcome says to tell them | A banner names `a|b` who was dropped |\n| Newcomer | Not mentioned |\n\nThat is all."

func TestTablesAreCutFromText(t *testing.T) {
	made := cutTables(compared)
	require.Len(t, made, 3)
	assert.Equal(t, "It differs:", made[0].text)
	assert.Equal(t, []string{"", "As it stands", "**The change**"}, made[1].cells[0])
	assert.Equal(t, "A banner names `a|b` who was dropped", made[1].cells[1][2])
	assert.Len(t, made[1].cells, 3)
	assert.Equal(t, "That is all.", made[2].text)
	assert.False(t, hasTable("| only a bar\nand more"))
	assert.Equal(t, []string{"a|b", `c\d`}, cellsOf(`| a\|b | c\d |`))
}

func TestATableHasItsColumnsUnderEachOther(t *testing.T) {
	app := newTestApp(t)
	for _, width := range []int{1200, 500, 200} {
		made := app.markdown(compared, &slot{width: width})
		require.Len(t, made, 3)
		holder := made[1].(*widget.Container)
		_, height := holder.PreferredSize()
		holder.SetLocation(stdimage.Rect(10, 20, 10+width, 20+height))
		holder.Render(ebiten.NewImage(20+width, 40+height))
		var cells []*prose
		for _, each := range holder.Children() {
			if cell, ok := each.(*prose); ok {
				cells = append(cells, cell)
				for _, row := range cell.rows {
					for _, letters := range row {
						end := letters.across + advance(strings.TrimRight(letters.value, " "), letters.face)
						assert.LessOrEqual(t, end, float64(cell.width)+1, "%d: %q", width, letters.value)
					}
				}
				assert.True(t, cell.GetWidget().Rect.In(stdimage.Rect(10, 20, 10+width, 21+height)), "%d: %q", width, cell.words)
			}
		}
		require.Len(t, cells, 9)
		for index := 3; index < 9; index++ {
			assert.Equal(t, cells[index-3].GetWidget().Rect.Min.X, cells[index].GetWidget().Rect.Min.X)
			assert.Greater(t, cells[index].GetWidget().Rect.Min.Y, cells[index-3].GetWidget().Rect.Max.Y)
		}
		if width == 1200 {
			assert.Len(t, cells[4].rows, 1, "there is room for it")
		}
	}
}

func TestNoLettersTheFontLacks(t *testing.T) {
	app := newTestApp(t)
	made := app.markdown("> Quoted\n\n---\n\n✅ Works\n\n- [ ] Later", &slot{width: 400})[0].(*widget.Container).Children()[0].(*prose)
	assert.NotContains(t, made.words, "─")
	for _, line := range made.lines {
		for _, each := range line {
			assert.False(t, strings.ContainsAny(each.value, "│─☐✅"), each.value)
		}
	}
	assert.Contains(t, made.words, "✓ Works")
}
