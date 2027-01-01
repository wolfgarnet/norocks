package sample

import (
	"time"

	"github.com/wolfgarnet/norocks/guide"
	"github.com/wolfgarnet/norocks/part"
)

// Guide is a made-up spec, told a card at a time.
func Guide() *guide.Guide {
	words := func(line int, text string) []guide.Passage {
		return []guide.Passage{{From: line, To: line, Text: text}}
	}
	return &guide.Guide{
		Title: Title, When: time.Now(),
		About: "An app for the phone, for small workshops. The invoice is written while the customer is still there, and sent by itself once there is signal.",
		Figure: &part.Figure{Shape: part.Flow, Title: "From the work to the money", Rows: []part.FigureRow{
			{Name: "Write it", Note: "In under a minute"}, {Name: "It waits", Note: "While there is no signal"}, {Name: "It is sent"}, {Name: "It is paid"},
		}},
		Cards: []*guide.Card{
			{
				Title: "Writing an invoice", Group: "On the phone", Short: "An invoice is written on the spot, in under a minute.",
				Status: guide.Done, Says: "- [x] Write an invoice", Passages: words(4, "- [x] Write an invoice: one customer, any number of lines, kept on the phone."),
				Explained: guide.Explained{Level: guide.Plain, Told: map[guide.Level]*guide.Telling{
					guide.Simplest: {Text: "Like filling in a note on a clipboard, and tearing off a copy. You write who it is for and what you did, and it is there."},
					guide.Plain: {
						Text:  "Whoever did the work picks a customer, writes what was done and what it costs, and is finished. It is kept **on the phone itself**, so nothing is lost where there is no signal.",
						Terms: []guide.Term{{Name: "On the phone itself", Means: "It is there without the internet."}},
					},
					guide.Detailed: {Text: "An invoice has one customer and any number of lines. It is saved at every change, in a file of its own, so that one that is damaged takes no other with it. Sending isn't part of this step."},
				}},
			},
			{
				Title: "Sending without signal", Group: "On the phone", Short: "An invoice waits on the phone until it can be sent.",
				Status: guide.NotBegun, Says: "- [ ] Send it", Passages: words(5, "- [ ] Send it: by email, once there is signal, with a number of its own."),
				Explained: guide.Explained{Level: guide.Plain, Told: map[guide.Level]*guide.Telling{
					guide.Simplest: {Text: "Like a letter in the box: it goes with the next post, and you don't have to stand there and wait."},
					guide.Plain:    {Text: "One presses Send, also in a cellar. The invoice waits, and goes by itself when the phone has signal again. It gets its number then, so that the numbers have no holes."},
				},
					Pictures: []*guide.Picture{{Way: guide.Steps, Figure: &part.Figure{Shape: part.Chart, Title: "What happens at Send", Rows: []part.FigureRow{
						{Name: "Send is pressed", Next: []part.FigureNext{{To: 2}}},
						{Name: "Is there signal?", Next: []part.FigureNext{{To: 3, When: "Yes"}, {To: 4, When: "No"}}},
						{Name: "It gets a number and goes"},
						{Name: "It waits", Next: []part.FigureNext{{To: 2, When: "Later"}}},
					}}}}},
			},
		},
	}
}
