package part

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func iterated() *Board {
	board := &Board{}
	board.Add(Part{ID: "need", Kind: Requirement, Title: "It counts"}, Part{ID: "ask", Kind: Question, Title: "Who?"})
	board.AddTo(Listed, Part{ID: "one", Kind: Iteration, Title: "Count", Body: "By hand"}, Part{ID: "two", Kind: Requirement, Title: "Print"}, Part{ID: "three", Kind: Iteration, Title: "Send"})
	board.AddTo("one", Part{ID: "step", Kind: Step, Title: "Add a button"}, Part{ID: "how", Kind: Decision, Title: "Use files"})
	return board
}

func titles(parts []*Part) []string {
	var all []string
	for _, each := range parts {
		all = append(all, each.Title)
	}
	return all
}

func TestScopesAreApart(t *testing.T) {
	board := iterated()
	assert.Equal(t, Iteration, board.Find("two").Kind, "the list has iterations")
	assert.Len(t, board.In("").Parts, 2)
	require.NoError(t, board.Accept("need"))
	require.NoError(t, board.Accept("one"))
	assert.Equal(t, 1, board.In("").Unsent())
	board.Send("")
	assert.Equal(t, 1, board.In(Listed).Unsent(), "waits for its own round")
	board.Sent(true)
	assert.Equal(t, []string{"one"}, board.Changed())

	require.NoError(t, board.Divide("two", []Part{{Title: "Print one", Kind: Requirement}, {Title: "Print all", Kind: Question}}))
	assert.Equal(t, []string{"Count", "Print one", "Send"}, titles(board.Iterations()))
	assert.Equal(t, Listed, board.In(Listed).Parts[2].Scope)
	assert.Equal(t, 3, board.Number("three"))
}

func TestMovingAnIteration(t *testing.T) {
	board := iterated()
	require.NoError(t, board.Move("three", -1))
	assert.Equal(t, []string{"Count", "Send", "Print"}, titles(board.Iterations()))
	require.NoError(t, board.Move("one", 1))
	assert.Equal(t, []string{"Send", "Count", "Print"}, titles(board.Iterations()))
	assert.Error(t, board.Move("three", -1))
	assert.Error(t, board.Move("need", 1))
	assert.Len(t, board.Parts, 7)
}

func TestAPlanIsSettledByTheProductManager(t *testing.T) {
	board := iterated()
	assert.False(t, board.Planned("one"))
	assert.NotContains(t, board.Spec("App"), "Iterations")
	require.NoError(t, board.Accept("one"))
	require.NoError(t, board.Accept("step"))
	require.NoError(t, board.Accept("how"))
	assert.False(t, board.Planned("one"), "the agent hasn't answered it")
	board.Send("one")
	board.Sent(true)
	assert.True(t, board.Planned("one"))
	assert.Equal(t, "# App\n\n## Iterations\n\n1. **Count**: By hand\n   - Add a button\n", board.Spec("App"), "how it is built is for the log")
	assert.Contains(t, board.Document("App"), "| Iteration 1: Count | Use files |")
	assert.Contains(t, board.Document("App"), "Written with 2 still open", "the spec's own")

	require.NoError(t, board.Reopen("one"))
	require.NoError(t, board.Edit("one", "Count well\nAnd quickly"))
	assert.Equal(t, "Count well", board.Find("one").Title)
	assert.Equal(t, "And quickly", board.Find("one").Body)
}
