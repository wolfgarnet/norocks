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
