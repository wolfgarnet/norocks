package part

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhatBelongsToAStep(t *testing.T) {
	board := &Board{}
	board.AddTo("job",
		Part{ID: "one", Kind: Step, Title: "First"}, Part{ID: "two", Kind: Step, Title: "Second", Links: []Link{{To: "choice"}}},
		Part{ID: "choice", Kind: Decision, Title: "Blue"},
		Part{ID: "risk", Kind: Risk, Title: "Slow", Links: []Link{{To: "one"}, {To: "two"}}},
		Part{ID: "all", Kind: Note, Title: "Of it all"},
		Part{ID: "gone", Kind: Risk, Title: "Not any more", State: Dropped, Links: []Link{{To: "one"}}},
	)
	byStep, whole := board.AboutSteps("job")
	require.Len(t, byStep["one"], 1)
	assert.Equal(t, "risk", byStep["one"][0].ID)
	assert.Len(t, byStep["two"], 2, "a link either way")
	require.Len(t, whole, 1)
	assert.Equal(t, "all", whole[0].ID)
}

func TestNamingSteps(t *testing.T) {
	board := &Board{}
	board.AddTo("job", Part{ID: "one", Kind: Step, Title: "First", State: Accepted}, Part{ID: "two", Kind: Step, Title: "Second"})
	board.Told("job")
	board.NameSteps("job", map[string]Label{"one": {Name: "Begin", Icon: "walk"}, "gone": {Name: "No"}})
	assert.Equal(t, "Begin", board.Find("one").Name)
	assert.Equal(t, Accepted, board.Find("one").State)
	assert.Empty(t, board.Find("two").Name)
	assert.Zero(t, board.Unsent(), "the agent needn't hear of it")

	require.NoError(t, board.Edit("two", "Something else"))
	board.Find("two").Name = "Old"
	require.NoError(t, board.Reopen("two"))
	require.NoError(t, board.Edit("two", "Another thing"))
	assert.Empty(t, board.Find("two").Name, "it named what it said before")

	assert.Equal(t, "walk", IconNamed(" Walk "))
	assert.Empty(t, IconNamed("unicorn"))
	data, err := json.Marshal(Part{Title: "a"})
	require.NoError(t, err)
	assert.NotContains(t, string(data), "aim")
}

func TestAPlanKeptHasItsAim(t *testing.T) {
	board := &Board{}
	job := board.AddJob("Clock", "Make a clock")
	board.AimAt(job, Aim{Goal: "One sees the time"})
	kept := board.Keep(job)
	board.AimAt(job, Aim{Goal: "It rings"})
	board.PutBack(job, kept)
	assert.Equal(t, "One sees the time", board.Find(job).Aim.Goal)
}
