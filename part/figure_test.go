package part

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOnlyAnHonestFigureFits(t *testing.T) {
	row := func(name string, choice int, value float64) FigureRow {
		return FigureRow{Name: name, Choice: choice, Value: value, Icon: "walk"}
	}
	bars := func(rows ...FigureRow) Figure {
		return Figure{Shape: Bars, Basis: Counted, From: "the code", Rows: rows}
	}
	with := func(figure Figure, change func(figure *Figure)) Figure {
		change(&figure)
		return figure
	}
	levels := Figure{Shape: Levels, Basis: Estimate, Rows: []FigureRow{row("Hard", 1, 1), row("Hard", 2, 3)}}
	flow := Figure{Shape: Flow, Rows: []FigureRow{{Name: "First"}, {Name: "Then"}}}
	for name, each := range map[string]struct {
		figure  Figure
		options int
		fits    bool
	}{
		"one bar":                    {bars(row("a", 0, 1)), 0, true},
		"with a zero":                {bars(row("a", 0, 1), row("b", 0, 0)), 0, true},
		"nothing but zeros":          {bars(row("a", 0, 0)), 0, false},
		"below zero":                 {bars(row("a", 0, -1)), 0, false},
		"no number":                  {bars(row("a", 0, math.NaN())), 0, false},
		"endless":                    {bars(row("a", 0, math.Inf(1))), 0, false},
		"no name":                    {bars(row("", 0, 1)), 0, false},
		"no rows":                    {bars(), 0, false},
		"too many":                   {bars(make([]FigureRow, 9)...), 0, false},
		"a limit of nothing":         {with(bars(row("a", 0, 1)), func(figure *Figure) { figure.Limit = &Limit{Name: "Most"} }), 0, false},
		"a limit":                    {with(bars(row("a", 0, 1)), func(figure *Figure) { figure.Limit = &Limit{Name: "Most", Value: 3} }), 0, true},
		"from nowhere":               {with(bars(row("a", 0, 1)), func(figure *Figure) { figure.From = "" }), 0, false},
		"no basis":                   {with(bars(row("a", 0, 1)), func(figure *Figure) { figure.Basis = "" }), 0, false},
		"numbers that are estimated": {with(bars(row("a", 0, 1)), func(figure *Figure) { figure.Basis = Estimate }), 0, false},
		"an example":                 {with(bars(row("a", 0, 1)), func(figure *Figure) { figure.Basis, figure.From = Example, "" }), 0, true},
		"for every choice":           {bars(row("", 1, 1), row("", 2, 4)), 2, true},
		"for some choices":           {bars(row("", 1, 1), row("", 2, 4)), 3, false},
		"for a choice not there":     {bars(row("", 1, 1), row("", 3, 4)), 2, false},
		"for a choice and not":       {bars(row("", 1, 1), row("a", 0, 4)), 2, false},
		"choices where none are":     {bars(row("", 1, 1)), 0, false},
		"levels":                     {levels, 2, true},
		"levels for one alone":       {with(levels, func(figure *Figure) { figure.Rows = append(figure.Rows, row("Dear", 1, 2)) }), 2, false},
		"a level between":            {with(levels, func(figure *Figure) { figure.Rows = []FigureRow{row("Hard", 1, 1.5), row("Hard", 2, 3)} }), 2, false},
		"levels said to be counted":  {with(levels, func(figure *Figure) { figure.Basis, figure.From = Counted, "x" }), 2, false},
		"levels of its own options":  {with(levels, func(figure *Figure) { figure.Options = []string{"One", "Two"} }), 0, true},
		"options that are the same":  {with(levels, func(figure *Figure) { figure.Options = []string{"One", "One"} }), 0, false},
		"fewer options than levels":  {with(levels, func(figure *Figure) { figure.Options = []string{"One"} }), 0, false},
		"flow":                       {flow, 0, true},
		"a way that parts":           {Figure{Shape: Chart, Rows: []FigureRow{{Name: "a", Next: []FigureNext{{To: 2, When: "Yes"}, {To: 3, When: "No"}}}, {Name: "b", Next: []FigureNext{{To: 1}}}, {Name: "c"}}}, 0, true},
		"parted without saying when": {Figure{Shape: Chart, Rows: []FigureRow{{Name: "a", Next: []FigureNext{{To: 2, When: "Yes"}, {To: 3}}}, {Name: "b"}, {Name: "c"}}}, 0, false},
		"both ways taken":            {Figure{Shape: Chart, Rows: []FigureRow{{Name: "a", Next: []FigureNext{{To: 2}, {To: 3}}}, {Name: "b"}, {Name: "c"}}}, 0, true},
		"the same way twice":         {Figure{Shape: Chart, Rows: []FigureRow{{Name: "a", Next: []FigureNext{{To: 2}, {To: 2}}}, {Name: "b", Next: []FigureNext{{To: 3}}}, {Name: "c"}}}, 0, false},
		"a way to nowhere":           {Figure{Shape: Chart, Rows: []FigureRow{{Name: "a", Next: []FigureNext{{To: 4}}}, {Name: "b"}, {Name: "c"}}}, 0, false},
		"a step never reached":       {Figure{Shape: Chart, Rows: []FigureRow{{Name: "a", Next: []FigureNext{{To: 2}}}, {Name: "b"}, {Name: "c"}}}, 0, false},
		"a way to itself":            {Figure{Shape: Chart, Rows: []FigureRow{{Name: "a", Next: []FigureNext{{To: 1}}}, {Name: "b"}, {Name: "c"}}}, 0, false},
		"flow of one":                {Figure{Shape: Flow, Rows: flow.Rows[:1]}, 0, false},
		"another shape":              {Figure{Shape: "pie", Basis: Example, Rows: flow.Rows}, 0, false},
		"half a pictogram":           {Figure{Shape: Pictograms, Basis: Example, Rows: []FigureRow{row("a", 0, 1.5)}}, 0, false},
		"pictograms":                 {Figure{Shape: Pictograms, Basis: Example, Rows: []FigureRow{row("a", 0, 12)}}, 0, true},
		"too many pictograms":        {Figure{Shape: Pictograms, Basis: Example, Rows: []FigureRow{row("a", 0, 13)}}, 0, false},
		"pictograms of nothing":      {Figure{Shape: Pictograms, Basis: Example, Rows: []FigureRow{{Name: "a", Value: 2}}}, 0, false},
	} {
		assert.Equal(t, each.fits, each.figure.Fits(each.options), name)
	}
	assert.False(t, (*Figure)(nil).Fits(0))
}

func TestAFigureAsATable(t *testing.T) {
	shown := Figure{Shape: Bars, Unit: "Pictures", Basis: WorkedOut, From: "the code", Limit: &Limit{Name: "Fits", Value: 256}, Rows: []FigureRow{{Choice: 2, Value: 1.25}, {Choice: 1, Value: 12000, Near: "over"}}}
	assert.Equal(t, "|  | Says |\n| --- | --- |\n| One / a | over 12,000 |\n| Two | 1.25 |\n| Fits | 256 |\n\nPictures · Worked out · the code", shown.Table([]string{"One | a", "Two"}))
	levels := Figure{Shape: Levels, Basis: Estimate, Rows: []FigureRow{{Name: "Hard", Choice: 2, Value: 3}, {Name: "Hard", Choice: 1, Value: 1}}}
	assert.Equal(t, "|  |  | Says |\n| --- | --- | --- |\n| Hard | One | little |\n| Hard | Two | much |\n\nClaude's estimate", levels.Table([]string{"One", "Two"}))
}

func TestAFigureGoesWithItsWords(t *testing.T) {
	board := &Board{}
	board.Add(Part{ID: "one", Kind: Decision, Title: "Blue", Figure: &Figure{Shape: Flow}})
	assert.NoError(t, board.Rewrite("one", "Green", ""))
	assert.Nil(t, board.Find("one").Figure)
	assert.NotNil(t, board.Find("one").Earlier[0].Figure)
}
