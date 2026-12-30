package main

import (
	"fmt"
	stdimage "image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/build"
	"github.com/wolfgarnet/productmanager/part"
)

var threeChoices = []string{"Separate pictures, any number, each movement with a speed of its own", "A fixed number", "One large picture with a grid"}

// figures are one of each shape, short and long.
func figures() map[string]*part.Figure {
	long := "Extraordinarily longwinded denominations of a thing"
	made := map[string]*part.Figure{
		"one bar and a limit": {Shape: part.Bars, Title: "Memory", Unit: "Pictures", Basis: part.WorkedOut, From: "the code", Limit: &part.Limit{Name: "Fits at once", Value: 256}, Rows: []part.FigureRow{{Name: "A full cast", Value: 500, Near: "over"}}},
		"far under a limit":   {Shape: part.Bars, Basis: part.Example, Limit: &part.Limit{Name: "The most there can be of it at the same time", Value: 1e6}, Rows: []part.FigureRow{{Name: "A", Value: 1}, {Name: "B", Value: 0}, {Name: "C", Value: 950000}}},
		"a bar for a choice":  {Shape: part.Bars, Basis: part.Example, Rows: []part.FigureRow{{Choice: 1, Value: 3}, {Choice: 2, Value: 1e12}, {Choice: 3, Value: 4}}},
		"levels":              {Shape: part.Levels, Basis: part.Estimate},
		"pictograms":          {Shape: part.Pictograms, Basis: part.Example},
		"flow":                {Shape: part.Flow, Rows: []part.FigureRow{{Name: "The game's files", Icon: "document", Note: "name the pictures"}, {Name: "Checked"}}},
		"most of a flow":      {Shape: part.Flow},
		"most bars":           {Shape: part.Bars, Basis: part.Counted, From: "x"},
	}
	for choice := range 3 {
		for _, trait := range []string{"Work", long} {
			made["levels"].Rows = append(made["levels"].Rows, part.FigureRow{Name: trait, Choice: choice + 1, Value: float64(choice + 1)})
		}
		made["pictograms"].Rows = append(made["pictograms"].Rows, part.FigureRow{Name: "Breathing", Choice: choice + 1, Value: 4, Icon: "picture", Note: "slow"}, part.FigureRow{Name: long, Choice: choice + 1, Value: 12, Icon: "walk", Note: "as quick as each of them is said to be in the files"})
	}
	for index := range 8 {
		if index < 6 {
			made["most of a flow"].Rows = append(made["most of a flow"].Rows, part.FigureRow{Name: long, Icon: "walk", Note: long})
		}
		made["most bars"].Rows = append(made["most bars"].Rows, part.FigureRow{Name: fmt.Sprintf("%s %d", long, index), Value: float64(index * 1000)})
	}
	return made
}

// TestNothingOfAFigureIsOnTopOfAnything looks at each in every width.
func TestNothingOfAFigureIsOnTopOfAnything(t *testing.T) {
	app, screen := newTestApp(t), ebiten.NewImage(8, 8)
	for name, shown := range figures() {
		require.True(t, shown.Fits(3) || shown.Fits(0), name)
		for _, width := range []int{900, 640, 420, 300, 200} {
			place := fmt.Sprintf("%s, %d wide", name, width)
			holder := app.column(0, app.kit.InsetsSimple(0))
			options := threeChoices
			if !shown.Fits(3) {
				options = nil
			}
			app.addFigure(holder, shown, options, &slot{width: width})
			require.Len(t, holder.Children(), 1, place)
			_, height := holder.PreferredSize()
			within := stdimage.Rect(10, 10, 10+width, 10+height)
			holder.SetLocation(within)
			holder.Render(screen)
			_, again := holder.PreferredSize()
			assert.Equal(t, height, again, "%s: it is as high as it said", place)
			var taken []stdimage.Rectangle
			walk(holder, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
				rect := child.GetWidget().Rect
				assert.True(t, rect.In(within) || rect.Empty(), "%s: %T %v in %v", place, child, rect, within)
			})
			walk(holder, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
				rect := child.GetWidget().Rect
				switch child.(type) {
				case *prose, *widget.Graphic:
				default:
					return
				}
				for _, other := range taken {
					inside := rect.In(other) // a number in its disc
					assert.True(t, inside || rect.Intersect(other).Empty(), "%s: %v on %v", place, rect, other)
				}
				taken = append(taken, rect)
			})
			assert.NotEmpty(t, taken, place)
		}
	}
}

const weighed = `{"title":"Pictures","work":{"meaning":"They move.","parts":[
	{"kind":"step","title":"They walk"},
	{"kind":"decision","title":"Separate pictures","choices":["One large one"],"figure":{"shape":"levels","basis":"estimate","rows":[
		{"name":"Hard to change","choice":1,"value":1},{"name":"Hard to change","choice":2,"value":3}]}},
	{"kind":"risk","title":"Memory","figure":{"shape":"bars","basis":"worked_out","from":"the code","limit":{"name":"Fits","value":256},"rows":[{"name":"A full cast","value":500,"near":"over"}]}}]}}`

func hasFigure(under widget.PreferredSizeLocateableWidget) *figureBox {
	var found *figureBox
	walk(under, func(child widget.PreferredSizeLocateableWidget, _ stdimage.Rectangle) {
		if shown, ok := child.(*figureBox); ok {
			found = shown
		}
	})
	return found
}

func TestAChoiceIsSeenAsAFigure(t *testing.T) {
	app, _ := atHome(t, weighed)
	writes(t, app, "Make them walk")
	if current(app) == agreeing {
		press(t, app, app.session.foot, "Yes, that's it")
		tick(t, app, 1280, 820)
	}
	require.Equal(t, deciding, current(app))
	see := func(words string) { t.Helper(); assert.True(t, shows(app.session.content, words), words) }
	see("Hard to change")
	see("Claude's estimate")
	box := hasFigure(app.session.content)
	require.NotNil(t, box)
	middle := box.GetWidget().Rect.Min.Add(stdimage.Pt(3, 3))
	assert.True(t, figureUnder(app.session.content, middle), "its menu, not that of what it is in")
	assert.False(t, figureUnder(app.session.content, box.GetWidget().Rect.Max.Add(stdimage.Pt(3, 3))))

	shown := app.session.deciding(app.answer(app.session.current))
	app.figureItems(shown.Figure, part.Options(shown.Kind, shown.Version()))[0].Run()
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.reader.body, "One large one"))
	app.reader.close()

	lookAtPlan(t, app)
	see("over 500")
	see("Fits: 256")
	assert.True(t, app.escape())
	require.NoError(t, app.board.Accept(shown.ID))
	assert.Equal(t, part.Accepted, shown.State)
}

func TestAnAnswerHasAFigure(t *testing.T) {
	app, _ := atHome(t, `{"title":"How","sections":[{"title":"In order","body":"It goes so.","figure":{"shape":"flow","rows":[{"name":"First","icon":"walk"},{"name":"Then"}]}},{"title":"Wrong","body":"Words stay.","figure":{"shape":"pie","rows":[]}}]}`)
	writes(t, app, "How does it go?")
	assert.True(t, shows(app.session.content, "Then"))
	assert.True(t, shows(app.session.content, "Words stay."))
	answer := app.answer(app.session.current)
	section := answer.Section(0, 0)
	require.NotNil(t, section.Figure)
	assert.Nil(t, answer.Section(0, 1).Figure)
	section.Rewrite("Otherwise", "")
	assert.Nil(t, section.Figure)
	section.PutBack()
	assert.NotNil(t, section.Figure)
}

func TestWhereAChangeIs(t *testing.T) {
	app, source, _ := buildable(t, works)
	made := &build.Build{Folder: source, Base: "HEAD"}
	write := func(path string, lines int) {
		t.Helper()
		path = filepath.Join(source, path)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(strings.Repeat("line\n", lines)), 0o600))
	}
	write("app/board/one.go", 3)
	changes, err := made.Changes()
	require.NoError(t, err)
	assert.Nil(t, whereChanged(made, changes), "it is all in one place")
	write("app/board/deep/two.go", 4)
	write("app/client/three.go", 9)
	write("app/four.go", 1)
	require.NoError(t, os.WriteFile(filepath.Join(source, "app", "client", "picture.png"), []byte("a\x00b"), 0o600))
	changes, err = made.Changes()
	require.NoError(t, err)
	shown := whereChanged(made, changes)
	require.True(t, shown.Fits(0))
	assert.Equal(t, []part.FigureRow{{Name: "client", Value: 9}, {Name: "board", Value: 7}, {Name: "Beside these folders", Value: 1}}, shown.Rows)
	for index := range 6 {
		write(fmt.Sprintf("app/more%d/file.go", index), 1)
	}
	write("main.go", 2) // one line gone, two come
	changes, err = made.Changes()
	require.NoError(t, err)
	assert.Equal(t, []part.FigureRow{{Name: "app", Value: 23}, {Name: "Beside these folders", Value: 3}}, whereChanged(made, changes).Rows)
	app.showChanges(made)
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.reader.body, "Where the change is"))
}
