package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/wolfgarnet/pixframe/form"
	"github.com/wolfgarnet/pixframe/widgets"

	"github.com/wolfgarnet/norocks/question"
)

// walkThrough has one example of an idea told from begin to end.
const walkThrough = "Walk me through it"

// walkNumber is how wide the number of a step is, before scaling.
const walkNumber = 24

// askWalk asks which example, and has it told.
func (app *app) askWalk(answer *question.Answer) {
	if !app.canPart(answer) {
		return
	}
	app.forms.Open(form.Form{
		Title: walkThrough, Submit: "Walk",
		Fields: []form.Field{{Name: "example", Label: "Which example?", Hint: "One turn with three players, near the end", Description: "Can be left empty: then it is the most ordinary one. Claude tells it step by step, and stops where the idea doesn't say what happens."}},
	}, func(values form.Values) { app.walk(answer, oneLine(values["example"])) })
}

func (app *app) walk(answer *question.Answer, example string) {
	asks := walkThrough
	if example != "" {
		asks += ": " + example
	}
	app.exploreAs(answer, asks, question.Walks)
}

// walked puts a walk with the turn it was asked for in. What it stopped at is a question to
// answer, also when Claude gave none.
func (app *app) walked(answer *question.Answer, walk *question.Walk) {
	turn := answer.Last()
	if turn.Walk = nil; turn.Mode != question.Walks || walk == nil {
		return
	}
	turn.Walk = walk
	if walk.Stops == "" {
		return
	}
	for _, each := range turn.Sections {
		if each.Way != nil && each.Way.Picks() {
			return
		}
	}
	turn.Sections = append([]question.Section{{Title: walk.Stops, Way: &question.Way{Kind: question.Asks}}}, turn.Sections...)
}

// restsSays is what a step rests on, and its colour.
func (app *app) restsSays(rests question.Rests, by string) (string, color.Color) {
	theme := app.palette
	switch rests {
	case question.OnAgreed:
		return "Agreed: " + by, theme.Dim
	case question.OnWritten:
		return "You wrote: " + by, theme.Dim
	case question.OnMaybe:
		return "Only a maybe: " + by, theme.Waits
	case question.OnGone:
		return "Not agreed on: " + by, theme.Waits
	case question.Assumed:
		if by == "" {
			return "The idea doesn't say so", theme.Waits
		}
		return "The idea doesn't say so. Claude filled in: " + by, theme.Waits
	}
	return "", theme.Dim
}

// addWalk is an example step by step, each with what it rests on. What was filled in can be
// agreed to while the walk is the last that was said.
func (app *app) addWalk(onto *widget.Container, inside *slot, answer *question.Answer, walk *question.Walk, now bool) {
	if walk == nil {
		return
	}
	theme, factor := app.palette, app.kit.Factor()
	box := app.column(8, app.kit.Insets(20, 20, 12, 12))
	app.kit.Background(box, func(scale float64) *image.NineSlice {
		return widgets.EdgedImage(theme.Raised, theme.Border, int(cardRadius*scale), max(1, int(scale)))
	})
	onto.AddChild(box)
	within := &slot{width: max(0, inside.width-int(40*factor))}
	beside := &slot{width: max(0, within.width-int((walkNumber+12)*factor))}
	box.AddChild(app.readable(app.strong, walk.Title, theme.Strong, within))
	app.addFigure(box, walk.Figure, nil, within)
	assumed := 0
	for index, each := range walk.Steps {
		step := app.column(4, app.kit.InsetsSimple(0))
		step.AddChild(app.readable(app.kit, each.Says, theme.Text, beside))
		rests := answer.RestsOn(each)
		if says, ink := app.restsSays(rests, each.By); says != "" {
			step.AddChild(app.readable(app.small, says, ink, beside))
		}
		if rests == question.Assumed {
			assumed++
			if now && each.By != "" {
				step.AddChild(app.flow(beside, app.small.FlatButton("Agree to this", "It is part of the idea then", func() { app.putDown(answer, each.By, "") })))
			}
		}
		box.AddChild(app.numbered(fmt.Sprintf("%d.", index+1), step))
	}
	if walk.Stops != "" {
		box.AddChild(app.readable(app.kit, "It stops here: "+walk.Stops, theme.Risk, within))
	}
	says := "Thought through by Claude, and not tried."
	if walk.Stops == "" && assumed == 0 {
		says = "It gets to its end with what the idea says. " + says
	}
	box.AddChild(app.wrapped(app.small, says, theme.Dim, within))
}

// numbered is something with its number at the left.
func (app *app) numbered(number string, says *widget.Container) *widget.Container {
	wide := int(walkNumber * app.kit.Factor())
	row := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.GridLayout(12, 0, widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch([]bool{false, true}, []bool{false}))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	holder := widget.NewContainer(
		widget.ContainerOpts.Layout(app.kit.RowLayout(0, widget.RowLayoutOpts.Direction(widget.DirectionVertical))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(wide, 0)),
	)
	holder.AddChild(app.wrapped(app.kit, number, app.palette.Dim, &slot{width: wide}))
	row.AddChild(holder, says)
	return row
}

// walkLabel is what walking is called: further when it stopped.
func walkLabel(answer *question.Answer) string {
	if walk := answer.Walked(); walk != nil && strings.TrimSpace(walk.Stops) != "" {
		return "Walk on"
	}
	return "Walk again"
}
