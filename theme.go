package main

import (
	"image/color"

	"github.com/wolfgarnet/pixframe/look"

	"github.com/wolfgarnet/productmanager/part"
)

// colours is the window's theme: pixframe's, and a colour for each kind of
// part.
type colours struct {
	look.Theme
	Question    color.Color
	Decision    color.Color
	Requirement color.Color
	Risk        color.Color
	Note        color.Color
	Iteration   color.Color
	Step        color.Color
	// Agent is the agent's colour, as Accent is the user's; Waits is on what
	// waits for the user, and Done on what is finished.
	Agent color.Color
	Waits color.Color
	Done  color.Color
	// OnKind is text on a kind's colour.
	OnKind color.Color
}

// Chrome is the part of the theme the framework draws with.
func (theme *colours) Chrome() *look.Theme { return &theme.Theme }

// kind is a kind's colour.
func (theme *colours) kind(kind part.Kind) color.Color {
	return [...]color.Color{theme.Question, theme.Decision, theme.Requirement, theme.Risk, theme.Note, theme.Iteration, theme.Step}[kind]
}

func hex(value uint32) color.NRGBA {
	return color.NRGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 0xff}
}

// daylight is the light theme: a pale lilac page, so the white of a
// settled card and the kinds' tints both stand out on it.
var daylight = func() colours {
	theme := colours{
		Theme:    look.Light,
		Question: hex(0x1769d2), Decision: hex(0x8a3fd1), Requirement: hex(0x0b7049),
		Risk: hex(0xb5391a), Note: hex(0x8a6200), Iteration: hex(0x0a6880), Step: hex(0x4b57a6), OnKind: hex(0xffffff),
	}
	theme.Background = hex(0xf7f5fc)
	theme.HeaderBackground = hex(0xebe6f8)
	theme.Text = hex(0x2a2440)
	theme.Strong = hex(0x17112b)
	theme.Dim = hex(0x665f7d)
	theme.Accent = hex(0x8a3fd1)
	theme.Highlight = hex(0x8a3fd1)
	theme.Raised = hex(0xffffff)
	theme.Border = hex(0xd9d2ea)
	theme.Button = hex(0xe6e0f5)
	theme.ButtonHover = hex(0xd9d0ef)
	theme.ButtonPressed = hex(0xcbbfe8)
	theme.Agent, theme.Waits, theme.Done = theme.Iteration, theme.Note, theme.Requirement
	return theme
}()

// evening is the dark theme.
var evening = func() colours {
	theme := colours{
		Theme:    look.Dark,
		Question: hex(0x6cb6ff), Decision: hex(0xc99bff), Requirement: hex(0x5fd6a2),
		Risk: hex(0xff9270), Note: hex(0xf2c95c), Iteration: hex(0x63d2e6), Step: hex(0xaab8ff), OnKind: hex(0x17112b),
	}
	theme.Background = hex(0x17132a)
	theme.HeaderBackground = hex(0x211b3b)
	theme.Text = hex(0xe9e5f7)
	theme.Dim = hex(0xa29bbd)
	theme.Accent = hex(0xc99bff)
	theme.Highlight = hex(0xc99bff)
	theme.Raised = hex(0x261f42)
	theme.Border = hex(0x3b3260)
	theme.Button = hex(0x352c58)
	theme.ButtonHover = hex(0x43386d)
	theme.ButtonPressed = hex(0x514582)
	theme.Agent, theme.Waits, theme.Done = theme.Iteration, theme.Note, theme.Requirement
	return theme
}()

// mix is amount of one colour over another, 0 to 1. The result is a fixed
// colour: what is made with it is made again when the theme switches.
func mix(over color.Color, under color.Color, amount float64) color.NRGBA {
	top, bottom := color.NRGBAModel.Convert(over).(color.NRGBA), color.NRGBAModel.Convert(under).(color.NRGBA)
	blend := func(first uint8, second uint8) uint8 {
		return uint8(float64(first)*amount + float64(second)*(1-amount) + 0.5)
	}
	return color.NRGBA{R: blend(top.R, bottom.R), G: blend(top.G, bottom.G), B: blend(top.B, bottom.B), A: 0xff}
}
