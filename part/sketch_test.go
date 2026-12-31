package part

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestASketchHasOnlyWhatCanBeDrawn(t *testing.T) {
	given := &Sketch{Title: " In  the shop ", Screens: []Screen{
		{Name: "Empty", Items: []SketchItem{{Kind: SketchRow}, {Kind: SketchLine}, {Kind: "video", Text: "x"}}},
		{Name: "The list", Items: []SketchItem{
			{Kind: "unknown", Text: "gone"},
			{Kind: SketchButton},
			{Kind: SketchBox},
			{Kind: SketchRow, In: 3},
			{Kind: SketchText, Text: "Milk", In: 4},
			{Kind: SketchText, Text: "of one that is gone", In: 1},
			{Kind: SketchText, Text: "of a later one", In: 9},
			{Kind: SketchPicture, Icon: "unicorn", In: 5},
			{Kind: SketchList, Lines: []string{" ", "a"}},
		}},
	}}
	made := given.Tidy()
	require.NotNil(t, made)
	assert.Equal(t, "In the shop", made.Title)
	require.Len(t, made.Screens, 1)
	screen := made.Screens[0]
	assert.Equal(t, []int{1, 4, 5, 6, 7}, screen.Inside(0))
	assert.Equal(t, []int{2}, screen.Inside(1))
	assert.Equal(t, []int{3}, screen.Inside(2))
	assert.Empty(t, screen.Items[5].Icon)
	assert.Equal(t, []string{"a"}, screen.Items[6].Lines)
	assert.Contains(t, made.Words(), "**The list**, on a phone\n\n- In a box:\n  - Beside each other:\n    - Milk\n- of one that is gone")

	assert.Nil(t, (&Sketch{Title: "x"}).Tidy())
	assert.Nil(t, (*Sketch)(nil).Tidy())
}

func TestASketchIsKeptSmall(t *testing.T) {
	row := []SketchItem{{Kind: SketchRow}}
	for range 40 {
		row = append(row, SketchItem{Kind: SketchText, Text: strings.Repeat("long ", 100), In: 1})
	}
	deep := []SketchItem{{Kind: SketchBox}}
	for index := range 6 {
		deep = append(deep, SketchItem{Kind: SketchBox, In: index + 1})
	}
	deep = append(deep, SketchItem{Kind: SketchText, Text: "deep", In: 7})
	made := (&Sketch{Screens: []Screen{{Items: row}, {Items: deep}, {Items: row}, {Items: row}}}).Tidy()
	require.Len(t, made.Screens, screensMost)
	assert.Len(t, made.Screens[0].Items, itemsMost)
	assert.Len(t, made.Screens[0].Inside(1), besideMost)
	assert.LessOrEqual(t, len([]rune(made.Screens[0].Items[1].Text)), wordsMost)
	assert.Len(t, made.Screens[1].Items, insideMost+1)
	assert.Contains(t, made.Words(), "- deep")
}
