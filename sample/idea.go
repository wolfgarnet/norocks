package sample

import (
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
func Ways(round int) prompt.Explored {
	way := func(kind question.WayKind, title string, body string, choices ...string) question.Section {
		return question.Section{Title: title, Body: body, Way: &question.Way{Kind: kind, Choices: choices}}
	}
	if round > 1 {
		return prompt.Explored{Title: "Shopping together", Gist: "A list a household shares, that is quick to follow in the shop.", Ways: []question.Section{
			way(question.WeakSpot, "Shops move things around", "An order of aisles that was right in May may be wrong in June, and then the list is slower than none."),
			way(question.Smallest, "One list, two phones, and nothing else", "It would show whether sharing is what matters."),
			way(question.Asks, "What happens when two people shop at once?", "", "They see each other's ticks", "Each takes half"),
		}}
	}
	return prompt.Explored{Title: "Shopping together", Gist: "Something that makes shopping for a household easier. *No agent here: this is made up.*", Ways: []question.Section{
		way(question.Shape, "The list sorts itself by aisle", "One walks through the shop once, from the door to the till."),
		way(question.Asks, "Who is it for?", "A family and a shared flat shop in different ways.", "Families", "Shared flats", "One person"),
		way(question.Fork, "It could go two ways", "One helps while shopping. The other sees to it that one needs to shop less often.", "Helps in the shop", "Plans the week"),
		way(question.Scene, "Maria stands in the shop at five", "Her phone says what is missing at home. She walks one round, and is out in ten minutes. At home no one asks where the milk is."),
	}}
}
