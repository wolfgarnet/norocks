package picture

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// row is frames of 10 by 10 beside each other, as a file tells of them.
func row(names []string, extra string) string {
	var out []string
	for index, each := range names {
		out = append(out, fmt.Sprintf(`%q:{"frame":{"x":%d,"y":0,"w":10,"h":10}%s}`, each, index*10, extra))
	}
	return "{" + strings.Join(out, ",") + "}"
}

func sheetOf(t *testing.T, frames string, meta string) (*Sheet, error) {
	t.Helper()
	return ReadSheet([]byte(`{"frames":`+frames+`,"meta":{`+meta+`}}`), "a/cow.png", About{Width: 60, Height: 10})
}

func framesIn(move Move) []int {
	var made []int
	for _, each := range move.Steps {
		made = append(made, each.Frames...)
	}
	return made
}

func TestAnimationsAreRead(t *testing.T) {
	const timed = `,"duration":120`
	frames := row([]string{"z", "b", "a", "y", "c", "d"}, timed)
	sheet, err := sheetOf(t, frames, `"image":"art\\cow.png","frameTags":[
		{"name":"walk","from":0,"to":2,"direction":"forward"},{"name":"back","from":0,"to":2,"direction":"reverse"},
		{"name":"sway","from":1,"to":4,"direction":"pingpong"},{"name":"yaws","from":1,"to":3,"direction":"pingpong_reverse"},{"name":"one","from":5,"to":5,"direction":"pingpong"}]`)
	require.NoError(t, err)
	assert.Equal(t, "z", sheet.Frames[0].Name, "in the order they are written")
	for index, want := range [][]int{{0, 1, 2}, {2, 1, 0}, {1, 2, 3, 4, 3, 2}, {3, 2, 1, 2}, {5}} {
		assert.Equal(t, want, framesIn(sheet.Moves[index]), sheet.Moves[index].Name)
	}
	assert.Equal(t, 120*time.Millisecond, sheet.Moves[0].Steps[0].For)
	assert.True(t, sheet.Plays())
	move, step := sheet.Of(4)
	assert.Equal(t, []int{2, 3}, []int{move, step})

	sheet, err = sheetOf(t, frames, "")
	require.NoError(t, err)
	assert.Equal(t, "All frames", sheet.Moves[0].Name)
	assert.Len(t, sheet.Moves[0].Steps, 6)
	sheet, err = sheetOf(t, row([]string{"tower", "box"}, ""), "")
	require.NoError(t, err)
	assert.Equal(t, []string{"tower", "box"}, []string{sheet.Moves[0].Name, sheet.Moves[1].Name}, "pictures of their own")
	assert.False(t, sheet.Plays())
}

func TestLayersAreDrawnOverEachOther(t *testing.T) {
	const layers = `"layers":[{"name":"legs"},{"name":"head"}],"frameTags":[{"name":"walk","from":0,"to":2}]`
	sheet, err := sheetOf(t, row([]string{"cow:legs:0", "cow:legs:1", "cow:legs:2", "cow:head:0", "cow:head:1", "cow:head:2"}, ""), layers)
	require.NoError(t, err)
	assert.Equal(t, []string{"legs", "head"}, sheet.Layers)
	require.Len(t, sheet.Moves[0].Steps, 3)
	assert.Equal(t, []int{1, 4}, sheet.Moves[0].Steps[1].Frames)
	sheet, err = sheetOf(t, row([]string{"cow 0", "cow 1", "cow 2", "cow 3"}, ""), layers)
	require.NoError(t, err)
	assert.Empty(t, sheet.Layers, "each frame is all of it, whatever layers it was drawn in")
	assert.Equal(t, []int{1}, sheet.Moves[0].Steps[1].Frames)
}

func TestWhatIsLeftOutAroundAFrameIsKept(t *testing.T) {
	const list = `[{"filename":"cut","frame":{"x":0,"y":0,"w":4,"h":5},"spriteSourceSize":{"x":3,"y":2,"w":4,"h":5},"sourceSize":{"w":10,"h":12}},
		{"filename":"odd","frame":{"x":4,"y":0,"w":4,"h":5},"spriteSourceSize":{"x":9,"y":2},"sourceSize":{"w":10,"h":12}}]`
	sheet, err := sheetOf(t, list, "")
	require.NoError(t, err)
	assert.Equal(t, image.Pt(3, 2), sheet.Frames[0].Offset)
	assert.Equal(t, image.Pt(10, 12), sheet.Whole(sheet.Moves[0]))
	assert.Equal(t, image.Pt(4, 5), sheet.Frames[1].Whole, "it would be outside its own picture")
}

func TestASheetThatDoesntHoldSaysSo(t *testing.T) {
	for name, each := range map[string][2]string{
		"is outside the image":   {`{"far":{"frame":{"x":55,"y":0,"w":10,"h":10}}}`, ""},
		"lies on its side":       {`{"far":{"rotated":true,"frame":{"x":0,"y":0,"w":10,"h":10}}}`, ""},
		"frames that aren't the": {row([]string{"a"}, ""), `"frameTags":[{"name":"walk","from":0,"to":1}]`},
	} {
		_, err := sheetOf(t, each[0], each[1])
		assert.ErrorContains(t, err, name)
	}
	for name, each := range map[string][2]string{
		"another's image": {row([]string{"a"}, ""), `"image":"pig.png"`}, "something else": {`[1,2]`, ""}, "a number": {`24`, ""}, "nothing": {`[]`, ""}, "no places": {`{"a":{"time":2}}`, ""},
	} {
		_, err := sheetOf(t, each[0], each[1])
		assert.ErrorIs(t, err, ErrNoSheet, name)
	}
	_, err := ReadSheet([]byte("x"), "cow.png", About{})
	assert.ErrorIs(t, err, ErrNoSheet)
}

func TestAGIFPlays(t *testing.T) {
	green := color.RGBA{G: 255, A: 255}
	dot := func(at int, ink color.Color) *image.Paletted {
		return image.NewPaletted(image.Rect(at, 0, at+1, 1), color.Palette{ink})
	}
	made := &gif.GIF{
		Image: []*image.Paletted{dot(0, red), dot(1, green), dot(2, red), dot(3, green)}, Delay: []int{5, 0, 20, 20},
		Disposal: []byte{gif.DisposalNone, gif.DisposalBackground, gif.DisposalPrevious, gif.DisposalNone}, Config: image.Config{Width: 4, Height: 1},
	}
	var out bytes.Buffer
	require.NoError(t, gif.EncodeAll(&out, made))
	assert.Equal(t, 4, countFrames(out.Bytes()))
	opened, err := Open("cow.gif", out.Bytes(), nil)
	require.NoError(t, err)
	require.Len(t, opened.Frames, 4)
	seen := ""
	for _, each := range opened.Frames {
		for across := range 4 {
			switch each.RGBAAt(across, 0) {
			case red:
				seen += "r"
			case green:
				seen += "g"
			default:
				seen += "."
			}
		}
		seen += " "
	}
	assert.Equal(t, "r... rg.. r.r. r..g ", seen)
	steps := opened.Sheet.Moves[0].Steps
	assert.Equal(t, []time.Duration{50 * time.Millisecond, usualTime, 200 * time.Millisecond}, []time.Duration{steps[0].For, steps[1].For, steps[2].For})
	frames, sheet := framesOf(out.Bytes(), About{Width: 8000, Height: 4000})
	assert.Nil(t, frames, "there is no room for them")
	assert.Nil(t, sheet)
	for cut := range out.Len() {
		countFrames(out.Bytes()[:cut]) // ends, whatever is missing
	}
}

func TestAnImageIsOpenedWithItsSheet(t *testing.T) {
	data := encoded(t, "png", 20, 10)
	opened, err := Open("cow.png", data, []byte(`{"frames":`+row([]string{"a", "b"}, "")+`}`))
	require.NoError(t, err)
	assert.Len(t, opened.Sheet.Moves, 2)
	opened, err = Open("cow.png", data, []byte(`{"frames":`+row([]string{"a", "b", "c"}, "")+`}`))
	require.NoError(t, err, "the image is shown still")
	assert.Nil(t, opened.Sheet)
	assert.ErrorContains(t, opened.Wrong, `"c"`)
	opened, err = Open("cow.png", data, []byte(`{"cows":2}`))
	require.NoError(t, err)
	assert.NoError(t, opened.Wrong)
	assert.Equal(t, "a/cow.json", SheetOf("a/cow.png"))
}
