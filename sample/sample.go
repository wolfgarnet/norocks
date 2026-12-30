// Package sample is a made-up project with made-up replies, for judging
// the window before an agent is behind it.
package sample

import (
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
	"github.com/wolfgarnet/norocks/rail"
)

// Title is the made-up project's name.
const Title = "Invoices for small workshops"

// Description is what a product manager might write first.
const Description = `An app for small workshops (a bike mechanic, a carpenter) to write and send
invoices from a phone, on the spot, while the customer is still there.

Who it is for
- The owner, who does the work and the paperwork.
- One or two employees, who should be able to write an invoice too.

What it must do
- Write an invoice in under a minute.
- Send it by email, and see which ones are paid.

What it must never do
- Lose an invoice because the phone had no signal.
`

// Meaning is how the made-up agent understands it.
const Meaning = "An app on the phone for small workshops. The owner or an employee writes an invoice on the spot, in under a minute, and sends it by email, also when there was no signal. It shows which invoices are paid; it isn't bookkeeping."

const workMeaning = "Whoever wrote an invoice can save it as a PDF on the phone, to print or pass on. Sending it stays as it is."

// Iterations are the made-up list of what to build, in order.
func Iterations() []part.Part {
	return []part.Part{
		{ID: "iteration-write", Kind: part.Iteration, Title: "Write an invoice", Body: "One customer, any number of lines, kept on the phone. Sending comes later.", Why: "It is of use by itself: the invoice can be shown to the customer.", Affects: "Writing an invoice", Links: []part.Link{{Kind: part.ComesFrom, To: "requirement-minute", Why: "It is where the minute is spent."}}},
		{ID: "iteration-send", Kind: part.Iteration, Title: "Send it", Body: "By email, once there is signal, with a number of its own.", Why: "Rests on invoices being there.", Affects: "Sending, invoice numbers", Links: []part.Link{{Kind: part.ComesFrom, To: "decision-numbers", Why: "A number is given as it is sent."}}},
		{ID: "iteration-paid", Kind: part.Iteration, Title: "See what is paid", Body: "A list of what was sent, and a mark for what is paid.", Why: "Needs sent invoices to follow.", Affects: "Payment", Links: []part.Link{{Kind: part.ComesFrom, To: "requirement-overview", Why: "This is that screen."}}},
	}
}

// Plan is the made-up plan of any iteration.
func Plan(id string) []part.Part {
	return []part.Part{
		{ID: id + "-store", Kind: part.Decision, Title: "Keep invoices in one file each", Why: "One that is damaged takes no other with it.", Affects: "Everything that reads invoices", Choices: []string{"One database on the phone"}},
		{ID: id + "-screen", Kind: part.Step, Title: "A screen to do it on", Body: "It opens in under a second."},
		{ID: id + "-check", Kind: part.Step, Title: "Try it without signal", Body: "Nothing is lost when the phone is turned off halfway."},
	}
}

// NoAgent is the reply where nothing was made up.
const NoAgent = "There is no agent behind this window yet, so nothing answers here. The agent's reply will show in this place, and the part above stays as it is until you change it."

// Rounds are the agent's made-up replies, one a round.
func Rounds() [][]part.Part {
	return [][]part.Part{{
		{
			ID: "note-shape", Kind: part.Note, Title: "How I read it",
			Body: "Speed on the spot matters most, and an invoice must survive having no signal. I have two questions, and three choices I would like your word on before going further.",
		},
		{
			ID: "question-approve", Kind: part.Question, Title: "May an employee send an invoice without the owner seeing it?",
			Body:    "It decides whether there is a waiting step between writing and sending, which costs time while the customer waits.",
			Choices: []string{"Yes, always", "Only below an amount", "No, the owner approves"},
		},
		{
			ID: "decision-offline", Kind: part.Decision, Title: "Keep every invoice on the phone first, and send it when there is signal",
			Why:     "You said an invoice must never be lost. Writing to the phone first makes that true even in a basement.",
			Affects: "Sending, invoice numbers, and what happens when a phone is lost.",
			Choices: []string{"Need signal to finish an invoice", "Keep drafts only on the phone"},
		},
		{
			ID: "requirement-minute", Kind: part.Requirement, Topic: "Writing an invoice", Title: "An invoice with one customer and three lines can be written in under a minute",
			Body: "Measured from opening the app, for a customer who is already known.",
		},
		{
			ID: "requirement-customers", Kind: part.Requirement, Topic: "Writing an invoice", Title: "Customers and common work are remembered, suggested while typing, and can be corrected afterwards",
		},
		{
			ID: "decision-numbers", Kind: part.Decision, Title: "Give an invoice its number when it is sent, not when it is written",
			Why:     "Two phones without signal could otherwise give two invoices the same number.",
			Affects: "Offline work, and what the customer sees before sending.",
			Links:   []part.Link{{Kind: part.DependsOn, To: "decision-offline", Why: "Numbers can only clash when invoices are written without signal."}},
			Choices: []string{"A number series per phone"},
		},
		{
			ID: "risk-lost", Kind: part.Risk, Title: "A phone lost before it had signal takes its invoices with it",
			Body:  "Keeping invoices on the phone first protects against no signal, but not against a lost phone. The window is short, but it is there.",
			Links: []part.Link{{Kind: part.ComesFrom, To: "decision-offline", Why: "Until it is sent, the phone has the only copy."}},
		},
		{
			ID: "question-paid", Kind: part.Question, Title: "How does the app learn that an invoice is paid?",
			Body:    "Your text says you want to see which are paid, but not where that comes from.",
			Choices: []string{"Someone marks it by hand", "From the bank"},
		},
	}, {
		{
			ID: "note-second", Kind: part.Note, Title: "Thank you, that settles the shape",
			Body: "One thing follows from your answers, and one requirement was missing.",
		},
		{
			ID: "decision-reminders", Kind: part.Decision, Title: "Leave payment reminders out of the first version",
			Why:     "You did not ask for them, and they need rules for when and how often. I would rather ask than add them.",
			Affects: "What an unpaid invoice shows.",
			Links:   []part.Link{{Kind: part.DependsOn, To: "question-paid", Why: "A reminder needs to know what is unpaid."}},
			Choices: []string{"One reminder, sent by hand", "Automatic reminders"},
		},
		{
			ID: "requirement-overview", Kind: part.Requirement, Topic: "Getting paid", Title: "The first screen shows unpaid invoices, the oldest first",
			Links: []part.Link{{Kind: part.DependsOn, To: "question-paid", Why: "Someone or something has to say which are paid."}},
		},
	}}
}

// Replies are the made-up answers to something asked about a part, by the
// part's ID and the question asked.
var replies = map[string]map[string]string{
	"decision-offline": {
		"Explain in depth": "Finishing an invoice saves it in the phone's own storage, and the screen says \"Saved\". A queue then sends it as soon as there is signal, trying again until the server confirms it. The invoice shows \"Waiting to send\" until then, so nobody believes a customer has it before they do. The price is that two phones can briefly disagree about what exists.",
		"Explain simply":   "The phone writes it down first, like a paper pad. It posts it later, when it can.",
	},
	"decision-numbers": {
		"Explain simply": "It is like taking a queue ticket at the counter, not at home: nobody else can have the same one.",
	},
	"question-approve": {
		"Explain simply": "Should the boss say yes before a customer gets the bill?",
	},
}

// Reply is the made-up answer to what was asked about a part.
func Reply(id string, asked string) string {
	if reply, ok := replies[id][asked]; ok {
		return reply
	}
	return NoAgent
}

// Sections are the made-up answer to a quick question, and what to ask next.
func Sections(title string, asked string) ([]question.Section, []string) {
	switch {
	case title != "Explain error":
	case asked == "How severe is it?":
		return []question.Section{{Title: "Serious, but nothing is lost", Body: "The invoice **is saved** on the phone. What fails is sending it, and it is not tried again, so the customer waits for an email that never comes.", Figure: &part.Figure{
			Shape: part.Chart, Title: "What happens to an invoice", Rows: []part.FigureRow{
				{Name: "Send is pressed", Next: []part.FigureNext{{To: 2}}},
				{Name: "Saved on the phone", Next: []part.FigureNext{{To: 3}}},
				{Name: "Is there a connection?", Next: []part.FigureNext{{To: 4, When: "Yes"}, {To: 5, When: "No"}}},
				{Name: "The customer gets it"},
				{Name: "It stays on the phone", Note: "and is not tried again"},
			}}}}, nil
	default:
		return []question.Section{
			{Title: "What happened", Body: "The app tried to send an invoice before it had got its number, and gave up."},
			{Title: "The cause", Body: "In `send.go`, line 42, the number is read without checking that it is there:\n\n```go\nsubject := \"Invoice \" + invoice.Number.String()\n```\n\nAn invoice written without signal has no number yet."},
			{Title: "When it happens", Body: "- The invoice was written without signal\n- and *Send* was pressed again as the signal came back"},
		}, []string{"Has it happened before?"}
	}
	return []question.Section{{Title: "No agent here", Body: NoAgent}}, nil
}

// Suggestions are the made-up next things to say in a conversation.
var Suggestions = []string{"Say it more simply", "What would you do?"}

// Conclusion is the made-up end of a conversation.
func Conclusion(title string) string {
	return title + "\nWith what you agreed on in the conversation added here."
}

// Pieces are the smaller parts a part divides into; none when none were
// made up.
func Pieces(id string) []part.Part {
	if id != "requirement-customers" {
		return nil
	}
	return []part.Part{
		{ID: "requirement-remember", Kind: part.Requirement, Topic: "Writing an invoice", Title: "Customers are remembered and suggested while typing"},
		{ID: "requirement-work", Kind: part.Requirement, Topic: "Writing an invoice", Title: "Common work is remembered with its price, and suggested while typing"},
		{ID: "requirement-correct", Kind: part.Requirement, Topic: "Writing an invoice", Title: "A remembered customer or price can be corrected without changing invoices already sent"},
	}
}

// Proposal is the decision the agent proposes for a question left to it;
// false when none was made up.
func Proposal(id string) (part.Part, bool) {
	switch id {
	case "question-approve":
		return part.Part{
			ID: "decision-approve", Kind: part.Decision, Title: "Employees send without approval, and the owner sees every invoice sent",
			Why:     "Waiting for approval breaks the one minute you asked for. Seeing them afterwards still catches mistakes the same day.",
			Affects: "Sending, and what the owner's first screen shows.",
			Choices: []string{"The owner approves above an amount", "The owner approves all"},
		}, true
	case "question-paid":
		return part.Part{
			ID: "decision-paid", Kind: part.Decision, Title: "Mark invoices paid by hand in the first version",
			Why:     "A bank connection needs an agreement and a sign-in per workshop. By hand is one tap, and the bank can come later.",
			Affects: "The invoice list.",
			Choices: []string{"Connect to the bank from the start"},
		}, true
	}
	return part.Part{}, false
}

// WorkAim is what that work leads to.
var WorkAim = part.Aim{Goal: "An invoice can be saved as a PDF", Today: "It can only be sent", LeftOut: []string{"The workshop's logo", "Changing how invoices are sent"}}

// Work is the made-up reply to something wanted done: what to decide first,
// and then what will be done.
func Work(again bool) (string, string, []part.Part) {
	steps := []part.Part{
		{Kind: part.Step, Title: "A button under the invoice saves it as a PDF", Body: "The file is named after the customer and the number.", Name: "The button", Icon: "save"},
		{Kind: part.Step, Title: "A PDF saved without signal is there when the phone is opened again", Name: "Without signal", Icon: "document"},
	}
	if again {
		return "Save as PDF", workMeaning, steps
	}
	return "Save as PDF", workMeaning, append([]part.Part{
		{Kind: part.Question, Title: "Which paper size should it have?", Choices: []string{"A4", "Letter", "The user chooses"}},
		{Kind: part.Decision, Title: "Leave the workshop's logo out for now", Why: "There is nowhere to upload one yet.", Choices: []string{"Add a place to upload it"},
			Figure: &part.Figure{Shape: part.Levels, Basis: part.Estimate, Rows: []part.FigureRow{
				{Name: "Work it takes", Choice: 1, Value: 1}, {Name: "Work it takes", Choice: 2, Value: 2},
				{Name: "Looks like the workshop's own", Choice: 1, Value: 1}, {Name: "Looks like the workshop's own", Choice: 2, Value: 3},
			}}},
	}, steps...)
}

// Rails are the made-up guard rails suggested.
func Rails() []rail.Rail {
	return []rail.Rail{
		{Group: rail.Is, Text: "An invoice app for small workshops, used on the spot", Why: "The description begins with it."},
		{Group: rail.Isnt, Text: "It isn't bookkeeping", Why: "You agreed that it only shows what is paid."},
		{Group: rail.Always, Text: "Everything works without a signal", Why: "The description says an invoice must never be lost for that."},
		{Group: rail.HandsOff, Text: "The numbers of invoices already sent", Why: "The customer has them on paper."},
	}
}
