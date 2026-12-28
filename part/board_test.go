package part

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newBoard() *Board {
	board := &Board{}
	board.Add(
		Part{ID: "note", Kind: Note, Title: "A note"},
		Part{ID: "question", Kind: Question, Title: "Who?", Choices: []string{"Owner"}},
		Part{ID: "decision", Kind: Decision, Title: "Use A", Why: "A is fast", Choices: []string{"Use B"}},
		Part{ID: "requirement", Kind: Requirement, Topic: "Writing", Title: "It is quick"},
		Part{ID: "risk", Kind: Risk, Title: "It may break"},
	)
	return board
}

func TestOnlyWhatIsAgreedToEntersTheSpec(t *testing.T) {
	board := newBoard()
	assert.Equal(t, "# App\n", board.Spec("App"), "nothing enters by itself")

	require.NoError(t, board.Answer("question", "The owner,\n- and nobody else"))
	require.NoError(t, board.Choose("decision", "Use B"))
	require.NoError(t, board.Accept("requirement"))
	require.NoError(t, board.Drop("risk"))
	assert.Equal(t, `# App

## Writing

- It is quick

## Answers

- **Who?**: The owner, - and nobody else

## Decisions

- **Use B**: Chosen over: Use A
`, board.Spec("App"))
	assert.True(t, board.Ready())
}

func TestObjectingKeepsAPartOpenAndOutOfTheSpec(t *testing.T) {
	board := newBoard()
	require.NoError(t, board.Object("decision", "Too costly"))
	assert.False(t, board.Find("decision").Settled())
	assert.Equal(t, 1, board.Waiting(Decision))
	assert.NotContains(t, board.Spec("App"), "Use A")
	require.NoError(t, board.Accept("decision"), "a mind can change")
	assert.Contains(t, board.Spec("App"), "**Use A**: A is fast")
}

func TestDividingAndReopening(t *testing.T) {
	board := newBoard()
	require.NoError(t, board.Divide("requirement", []Part{
		{ID: "one", Kind: Requirement, Title: "One"}, {ID: "two", Kind: Requirement, Title: "Two"},
	}))
	var order []string
	for _, each := range board.Parts {
		order = append(order, each.ID)
	}
	assert.Equal(t, []string{"note", "question", "decision", "requirement", "one", "two", "risk"}, order)
	require.NoError(t, board.Divide("one", []Part{{ID: "deeper", Kind: Requirement, Title: "Deeper"}}))
	require.NoError(t, board.Accept("deeper"))

	require.NoError(t, board.Reopen("requirement"))
	assert.Len(t, board.Parts, 5, "the pieces and theirs go")
	assert.Equal(t, Open, board.Find("requirement").State)
	assert.Equal(t, 1, board.Unsent(), "pieces gone aren't sent")
}

func TestADelegatedQuestionWaitsAsADecision(t *testing.T) {
	board := newBoard()
	require.NoError(t, board.Accept("decision"))
	require.NoError(t, board.Delegate("question", Part{ID: "proposal", Kind: Decision, Title: "The owner"}))
	assert.False(t, board.Ready(), "the proposal is still to settle")
	require.NoError(t, board.Accept("proposal"))
	assert.True(t, board.Ready())
}

func TestAskingChangesNothing(t *testing.T) {
	board := newBoard()
	before := board.Spec("App")
	require.NoError(t, board.Ask("decision", "Why?", "Because"))
	assert.Equal(t, before, board.Spec("App"))
	assert.Equal(t, Open, board.Find("decision").State)
	assert.Zero(t, board.Unsent())
}

func TestWhatIsRefused(t *testing.T) {
	board := newBoard()
	require.NoError(t, board.Drop("risk"))
	for name, test := range map[string]struct {
		err  error
		want error
	}{
		"no such part":              {board.Accept("missing"), ErrNotFound},
		"accepting a question":      {board.Accept("question"), ErrNotAllowed},
		"accepting what is dropped": {board.Accept("risk"), ErrNotAllowed},
		"a choice not offered":      {board.Choose("question", "Anyone"), ErrNotAllowed},
		"an empty answer":           {board.Answer("question", " \n"), ErrEmpty},
		"an empty edit":             {board.Edit("requirement", ""), ErrEmpty},
		"no pieces":                 {board.Divide("requirement", nil), ErrEmpty},
	} {
		t.Run(name, func(t *testing.T) { assert.ErrorIs(t, test.err, test.want) })
	}
	assert.Equal(t, 1, board.Unsent(), "what was refused changed nothing")
}

func TestAChangeIsOnlyProposed(t *testing.T) {
	board := newBoard()
	require.NoError(t, board.Accept("requirement"))
	require.NoError(t, board.Object("decision", "Too costly"))
	board.Send("")
	board.Sent(true)
	before := board.Spec("App")
	require.NoError(t, board.Propose("requirement", Proposal{Version: &Version{Title: "It is slow", Topic: "Writing"}}))
	require.NoError(t, board.Propose("decision", Proposal{Version: &Version{Title: "Use C"}}))
	assert.Equal(t, before, board.Spec("App"), "what was accepted stands")
	assert.Equal(t, 1, board.Waiting(Requirement), "but asks again")
	assert.ErrorIs(t, board.Accept("decision"), ErrNotAllowed, "the change is settled first")

	require.NoError(t, board.Use("requirement"))
	found := board.Find("requirement")
	assert.Equal(t, "It is slow", found.Title)
	assert.Equal(t, Open, found.State, "using a change doesn't accept it")
	assert.Equal(t, "It is quick", found.Earlier[0].Title)
	assert.NotContains(t, board.Spec("App"), "slow")

	require.NoError(t, board.Refuse("decision"))
	found = board.Find("decision")
	assert.Equal(t, "Use A", found.Title)
	assert.Equal(t, Open, found.State)
	assert.Equal(t, "Use C", found.Refused[0].Title)
	assert.Equal(t, []string{"decision", "requirement"}, board.Changed(), "the agent is told")
}

func TestPiecesProposedTakeThePlace(t *testing.T) {
	board := newBoard()
	require.NoError(t, board.Accept("requirement"))
	require.NoError(t, board.Propose("requirement", Proposal{Pieces: []Part{{Kind: Requirement, Title: "One"}, {Kind: Requirement, Title: "Two"}}}))
	assert.Len(t, board.Parts, 5)
	require.NoError(t, board.Use("requirement"))
	assert.Len(t, board.Parts, 7)
	assert.Equal(t, "part-1", board.Parts[4].ID)
	assert.Equal(t, "requirement", board.Parts[5].Parent)
	require.NoError(t, board.Reopen("requirement"))
	board.Add(Part{Title: "Three"})
	assert.Equal(t, "part-3", board.Parts[5].ID, "an ID isn't given twice")
}

func TestWhatWentWithARoundThatFailedWaitsAgain(t *testing.T) {
	board := newBoard()
	require.NoError(t, board.Accept("decision"))
	board.Send("")
	require.NoError(t, board.Accept("risk"))
	assert.Equal(t, 2, board.Unsent(), "kept, should the app close")
	board.Sent(false)
	assert.Equal(t, []string{"decision", "risk"}, board.Changed())
	board.Send("")
	require.NoError(t, board.Accept("requirement"))
	board.Sent(true)
	assert.Equal(t, []string{"requirement"}, board.Changed(), "settled while it ran")
}

func TestGoingBackKeepsWhatWasAsked(t *testing.T) {
	board := newBoard()
	before := board.Snapshot()
	require.NoError(t, board.Edit("requirement", "Mine"))
	require.NoError(t, board.Divide("risk", []Part{{ID: "piece", Title: "Piece"}}))
	require.NoError(t, board.Ask("risk", "Why?", "Because"))
	after := board.Snapshot()
	board.Return(before)
	assert.Equal(t, "It is quick", board.Find("requirement").Title)
	assert.Nil(t, board.Find("piece"))
	assert.Len(t, board.Find("risk").Thread, 1)
	assert.Zero(t, board.Unsent())
	board.Return(after)
	assert.Equal(t, "Mine", board.Find("requirement").Title)
	assert.NotNil(t, board.Find("piece"))
	require.NoError(t, board.Drop("piece"))
	board.Return(after)
	assert.Equal(t, Open, board.Find("piece").State, "a snapshot isn't changed by what follows")
}
