package part

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindingASpot(t *testing.T) {
	const source = "a\n\tif x {\n\t}\nb\n\tif x {\n\t}\nc\n"
	for name, each := range map[string]struct {
		first int
		text  string
		at    int
		found bool
	}{
		"where it was":            {2, "\tif x {\n\t}", 1, true},
		"the nearest":             {6, "\tif x {\n\t}", 4, true},
		"with other blanks":       {2, "  if x {\n  }", 1, true},
		"gone":                    {2, "\tif y {\n\t}", 0, false},
		"past the end":            {90, "c", 6, true},
		"longer than what is now": {1, strings.Repeat("a\n", 40), 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			at, found := Spot{First: each.first, Text: each.text}.Find(source)
			assert.Equal(t, each.found, found)
			assert.Equal(t, each.at, at)
		})
	}
}

func TestWhatASpotWouldBe(t *testing.T) {
	const source = "a\nb\nc\n"
	text := func(value string) *string { return &value }
	for name, each := range map[string]struct {
		instead *string
		made    string
		changes bool
	}{
		"other lines": {text("x\ny"), "a\nx\ny\nc\n", true},
		"no lines":    {text(""), "a\nc\n", true},
		"nothing":     {nil, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			made, changes := Spot{First: 2, Text: "b", Instead: each.instead}.Change(source)
			assert.Equal(t, each.changes, changes)
			assert.Equal(t, each.made, made)
		})
	}
	_, changes := Spot{First: 2, Text: "gone", Instead: text("x")}.Change(source)
	assert.False(t, changes)
}

func TestSpotsThatFit(t *testing.T) {
	good := Spot{File: "farm/harvest.go", First: 1, Text: "a", Note: "It adds."}
	but := func(change func(spot *Spot)) Spot {
		made := good
		change(&made)
		return made
	}
	long := strings.Repeat("a\n", spotLinesMost)
	assert.Equal(t, []Spot{good}, Spots([]Spot{
		but(func(spot *Spot) { spot.File = "../secret" }), but(func(spot *Spot) { spot.File = "/etc/passwd" }),
		but(func(spot *Spot) { spot.File = "" }), but(func(spot *Spot) { spot.File = "farm/" }),
		but(func(spot *Spot) { spot.First = 0 }), but(func(spot *Spot) { spot.Text = " \n" }),
		but(func(spot *Spot) { spot.Text = long }), but(func(spot *Spot) { spot.Note = "" }),
		but(func(spot *Spot) { spot.Instead = &long }), good,
	}))
	example := Spot{File: "new.go", Text: "a", Note: "x", Example: true}
	assert.True(t, example.Fits(), "it is on no line")
	example.Instead = &long
	assert.False(t, example.Fits())
	assert.Len(t, Spots(make([]Spot, 3)), 0)
	many := make([]Spot, 20)
	for index := range many {
		many[index] = good
	}
	assert.Len(t, Spots(many), spotsMost)
}

func TestASuggestionThatIsCarriedOut(t *testing.T) {
	text := func(value string) *string { return &value }
	for name, each := range map[string]struct {
		source  string
		text    string
		instead *string
		at      int
		done    bool
	}{
		"not yet":                          {"a\nb\n", "b", text("x"), 0, false},
		"done":                             {"a\nx\n", "b", text("x"), 1, true},
		"lines added":                      {"a\nb\nc\n", "b", text("b\nc"), 1, true},
		"lines to add":                     {"a\nb\n", "b", text("b\nc"), 0, false},
		"some to go, not yet":              {"a\nb\nc\n", "b\nc", text("b"), 0, false},
		"done elsewhere, and still here":   {"x\na\nb\n", "b", text("x"), 0, false},
		"lines to go, which can't be told": {"a\n", "b", text(""), 0, false},
		"nothing suggested":                {"a\n", "a", nil, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			at, done := Spot{First: 2, Text: each.text, Instead: each.instead}.Done(each.source)
			assert.Equal(t, each.done, done)
			assert.Equal(t, each.at, at)
		})
	}
}
