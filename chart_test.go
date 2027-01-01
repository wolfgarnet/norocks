package main

import (
	"fmt"
	stdimage "image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/part"
)

func leads(ways ...any) []part.FigureNext {
	var made []part.FigureNext
	for index := 0; index < len(ways); index += 2 {
		made = append(made, part.FigureNext{When: ways[index].(string), To: ways[index+1].(int)})
	}
	return made
}

// charts are flow charts of every kind: straight, parted, joined, going back,
// and as large as can be.
func charts() map[string][]part.FigureRow {
	made := map[string][]part.FigureRow{
		"signing in": {
			{Name: "Someone opens the app", Next: leads("", 2)},
			{Name: "Signed in?", Next: leads("Yes", 6, "No", 3)},
			{Name: "Ask for the password", Note: "by mail or here", Next: leads("", 4)},
			{Name: "Is it right?", Next: leads("Yes", 6, "No", 5, "Too many times", 7)},
			{Name: "Say what was wrong", Next: leads("", 3)},
			{Name: "Show the front page"},
			{Name: "Lock the account for an hour"},
		},
		"a picture": {
			{Name: "A picture is needed", Next: leads("", 2)},
			{Name: "In memory?", Next: leads("Yes", 5, "No", 3)},
			{Name: "Room for it?", Next: leads("Yes", 4, "No", 6)},
			{Name: "Unpack it", Next: leads("", 5)},
			{Name: "Draw it"},
			{Name: "Drop the oldest", Next: leads("", 4)},
		},
		"the same in two cases": {{Name: "Reply?", Next: leads("Yes", 2, "Later", 2, "No", 3)}, {Name: "Note it"}, {Name: "Ask again", Next: leads("", 1)}},
		"moving pieces": {
			{Name: "Something happens in the game", Next: leads("", 2, "", 3)},
			{Name: "A piece moves or falls", Note: "the app notices itself", Next: leads("", 7)},
			{Name: "The rules ask for a movement", Next: leads("", 4)},
			{Name: "Are there pictures for it?", Next: leads("Yes", 5, "No", 6)},
			{Name: "Play it once", Note: "the game waits until it ends", Next: leads("", 7)},
			{Name: "Carry on as before", Next: leads("", 7)},
			{Name: "Is the character down?", Next: leads("Yes", 8, "No", 9)},
			{Name: "Lie still"},
			{Name: "Did it just move?", Note: "to a neighbouring square", Next: leads("Yes", 10, "No", 11)},
			{Name: "Walk", Next: leads("", 11)},
			{Name: "Stand and move gently"},
		},
		"straight":      {{Name: "One", Next: leads("", 2)}, {Name: "Two", Next: leads("", 3)}, {Name: "Three", Next: leads("", 1)}},
		"over and back": {{Name: "A?", Next: leads("x", 2, "y", 3, "z", 4)}, {Name: "B", Next: leads("", 4)}, {Name: "C?", Next: leads("again", 1, "on", 4)}, {Name: "D?", Next: leads("again", 1, "on", 5)}, {Name: "E"}},
	}
	var large []part.FigureRow
	for index := range 12 {
		row := part.FigureRow{Name: fmt.Sprintf("Extraordinarily longwinded denomination %d", index+1), Note: "with more to say about it than fits on a line"}
		for way := range 3 {
			if to := index*3 + way + 2; to <= 12 {
				row.Next = append(row.Next, part.FigureNext{To: to, When: fmt.Sprintf("When it is the case number %d", way)})
			}
		}
		if len(row.Next) == 0 && index%2 == 0 {
			row.Next = leads("", 1)
		}
		large = append(large, row)
	}
	made["the largest"] = large
	return made
}

func TestAFlowChartIsClear(t *testing.T) {
	app, screen := newTestApp(t), ebiten.NewImage(8, 8)
	for name, rows := range charts() {
		shown := &part.Figure{Shape: part.Chart, Rows: rows}
		require.True(t, shown.Fits(0), name)
		listed := 0
		for _, width := range []int{940, 640, 420, 300, 180} {
			place := fmt.Sprintf("%s, %d wide", name, width)
			made := app.chartFigure(shown, &slot{width: width})
			_, high := made.PreferredSize()
			within := stdimage.Rect(10, 20, 10+width, 20+high)
			made.SetLocation(within)
			made.Render(screen)
			layout := made.layout
			var words []stdimage.Rectangle
			if layout.listed {
				listed++
				for index := range rows {
					for _, each := range []*prose{layout.names[index], layout.notes[index], layout.ways[index]} {
						if each != nil && each.words != "" {
							words = append(words, each.widget.Rect)
						}
					}
				}
			} else {
				inside := stdimage.Rect(0, 0, width, high)
				for _, row := range layout.rows {
					for _, each := range row {
						if each.node < 0 && each.text == nil {
							continue
						}
						rect := stdimage.Rect(int(each.middle)-each.wide/2, each.top, int(each.middle)+each.wide/2, each.top+each.high)
						assert.True(t, rect.In(inside), "%s: %v in %v", place, rect, inside)
						words = append(words, rect)
					}
				}
				for _, line := range layout.lines {
					for index := range len(line) - 1 {
						for step := 1; step < 40; step++ {
							share := float64(step) / 40
							at := stdimage.Pt(int(line[index].across+share*(line[index+1].across-line[index].across)), int(line[index].down+share*(line[index+1].down-line[index].down)))
							assert.True(t, at.In(inside.Inset(-1)), "%s: %v in %v", place, at, inside)
							for _, rect := range words {
								assert.False(t, at.In(rect.Inset(2)), "%s: a way goes through %v at %v", place, rect, at)
							}
						}
					}
				}
			}
			for index, rect := range words {
				for _, other := range words[index+1:] {
					assert.True(t, rect.Intersect(other).Empty(), "%s: %v on %v", place, rect, other)
				}
			}
		}
		switch name {
		case "the largest":
			assert.Equal(t, 5, listed, "too wide to draw anywhere")
		case "signing in":
			assert.Equal(t, 2, listed, "a list where it is narrow")
		default:
			assert.Less(t, listed, 3, "%s: drawn where there is room", name)
		}
	}
}

func TestAChartMayBeginInSeveralPlaces(t *testing.T) {
	app := newTestApp(t)
	to := func(places ...int) []part.FigureNext {
		var made []part.FigureNext
		for _, each := range places {
			made = append(made, part.FigureNext{To: each})
		}
		return made
	}
	rows := []part.FigureRow{{Name: "One", Next: to(3)}, {Name: "Two", Next: to(1, 3)}, {Name: "Three", Next: to(4)}, {Name: "Four", Next: to(3)}, {Name: "Five", Next: to(6)}, {Name: "Six", Next: to(5)}}
	_, ranks := ranked(rows)
	assert.Equal(t, []int{1, 0, 2, 3, 0, 1}, ranks)
	for _, width := range []int{300, 700, 1200} {
		made := app.chartFigure(&part.Figure{Shape: part.Chart, Rows: rows}, &slot{width: width})
		made.layout.arrange(width)
		if made.layout.listed {
			assert.Equal(t, 300, width)
			continue
		}
		placed := 0
		for _, row := range made.layout.rows {
			for _, each := range row {
				if each.node >= 0 {
					placed++
				}
			}
		}
		assert.Equal(t, len(rows), placed, "%d", width)
	}
}
