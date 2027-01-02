package sample

import (
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/prompt"
	"github.com/wolfgarnet/norocks/question"
)

// Paper is a made-up document of an idea, and what could be changed in it.
func Paper() ([]question.Section, []string) {
	return []question.Section{
		{Title: "What it is", Body: "A shopping list that a household shares. *No agent here: this is made up.*"},
		{Title: "In the shop", Body: "The list follows the aisles, so that one walks through the shop once."},
		{Title: "Not settled yet", Body: "- Who it is for first: families or shared flats"},
	}, []string{"Make it shorter"}
}

// Ways are made-up ways on with an idea, for one of its rounds.
func Ways(round int, mode question.Mode) prompt.Explored {
	way := func(kind question.WayKind, title string, body string, choices ...string) question.Section {
		return question.Section{Title: title, Body: body, Way: &question.Way{Kind: kind, Choices: choices}}
	}
	switch mode {
	case question.Against:
		return prompt.Explored{Reply: "Here is the case against it: a note on the fridge does this already, and nobody has to learn anything. *No agent here: this is made up.*\n\nI would think otherwise if you told me how often something is bought twice.", Gist: "A list a household shares.", Ways: []question.Section{
			way(question.Objection, "A note on the fridge does the same", "It holds as long as one person does the shopping."),
		}}
	case question.Means:
		return prompt.Explored{Reply: "What matters most: once two people rely on it, it has to work without a connection too. *No agent here: this is made up.*", Gist: "A list a household shares.", Ways: []question.Section{
			way(question.Implication, "It has to work in a cellar shop", "Two lists that differ have to be brought together afterwards."),
			way(question.Implication, "Everybody at home needs it", "One who doesn't have it on their phone breaks the list for all."),
		}}
	case question.Walks:
		return prompt.Explored{Reply: "It holds until two people are in the shop at once. *No agent here: this is made up.*", Gist: "A list a household shares.",
			Walk: &question.Walk{Title: "Maria shops for her family", Stops: "Jonas is in another shop at the same time, and both see that milk is missing.", Steps: []question.Stride{
				{Says: "Maria opens the list at the door of the shop.", Rests: question.Follows},
				{Says: "Apples are on top, as the fruit is by the door.", Rests: question.OnAgreed, By: "The list sorts itself by aisle"},
				{Says: "She ticks them off, and Jonas sees it on his phone.", Rests: question.Assumed, By: "A tick is seen by everybody at once"},
			}},
			Ways: []question.Section{way(question.Asks, "Who takes the milk when two people shop at once?", "", "The first who ticks it", "They agree by themselves")}}
	case question.Listens:
		return prompt.Explored{Reply: "So what bothers you is the walking back and forth, not the forgetting. What happened the last time you did the shopping?", Gist: "A list a household shares."}
	}
	if round > 1 {
		return prompt.Explored{Title: "Shopping together", Reply: "Sharing it is the good part: it is what a note on the fridge can't do. I am less sure of the aisles.", Gist: "A list a household shares, that is quick to follow in the shop.", Ways: []question.Section{
			way(question.WeakSpot, "Shops move things around", "An order of aisles that was right in May may be wrong in June, and then the list is slower than none."),
			way(question.Smallest, "One list, two phones, and nothing else", "It would show whether sharing is what matters."),
			way(question.Asks, "What happens when two people shop at once?", "", "They see each other's ticks", "Each takes half"),
		}}
	}
	return prompt.Explored{Title: "Shopping together", Reply: "Shopping for several people is a real bother, so there is something in this. What is worst about it for you: forgetting things, or the time it takes?", Gist: "Something that makes shopping for a household easier. *No agent here: this is made up.*", Ways: []question.Section{
		way(question.Shape, "The list sorts itself by aisle", "One walks through the shop once, from the door to the till."),
		way(question.Asks, "Who is it for?", "A family and a shared flat shop in different ways.", "Families", "Shared flats", "One person"),
		way(question.Fork, "It could go two ways", "One helps while shopping. The other sees to it that one needs to shop less often.", "Helps in the shop", "Plans the week"),
		way(question.Scene, "Maria stands in the shop at five", "Her phone says what is missing at home. She walks one round, and is out in ten minutes. At home no one asks where the milk is."),
	}}
}

// View is a made-up view of the idea; nil for those there is none of.
func View(kind question.ViewKind) *question.View {
	switch kind {
	case question.InShort:
		return &question.View{Kind: kind, Text: "A shopping list that a household shares. It follows the aisles, so that one walks through the shop once. *No agent here: this is made up.*"}
	case question.AsSketch:
		return &question.View{Kind: kind, Sketch: &part.Sketch{Title: "In the shop", Screens: []part.Screen{
			{Name: "The list", Items: []part.SketchItem{
				{Kind: part.SketchTabs, Lines: []string{"To get", "In the basket"}},
				{Kind: part.SketchTitle, Text: "Fruit and vegetables"},
				{Kind: part.SketchChoice, Text: "Apples, 6", On: true},
				{Kind: part.SketchChoice, Text: "Carrots, a bag"},
				{Kind: part.SketchTitle, Text: "Dairy"},
				{Kind: part.SketchChoice, Text: "Milk, 2 litres"},
				{Kind: part.SketchRow},
				{Kind: part.SketchField, Note: "Something else…", In: 7},
				{Kind: part.SketchButton, Text: "Add", In: 7},
				{Kind: part.SketchButton, Text: "Done here", On: true},
			}},
			{Name: "At home", Items: []part.SketchItem{
				{Kind: part.SketchTitle, Text: "Someone is in the shop now"},
				{Kind: part.SketchPicture, Text: "Where on the round they are", Icon: "map"},
				{Kind: part.SketchList, Lines: []string{"Apples, 6", "Carrots, a bag", "Milk, 2 litres"}},
				{Kind: part.SketchButton, Text: "Ask for something more", On: true},
			}},
		}}}
	}
	return nil
}
