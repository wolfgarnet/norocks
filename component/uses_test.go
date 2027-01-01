package component

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/part"
)

func TestHowComponentsAreJoinedIsAChart(t *testing.T) {
	among := []*Component{{Name: "A"}, {Name: "Alone"}, {Name: "B"}, {Name: "C"}}
	joins := &Joins{Uses: []Use{{From: "A", To: "C"}, {From: "B", To: "C"}, {From: "C", To: "A"}}}
	made, alone := joins.Figure(among)
	require.NotNil(t, made)
	assert.Equal(t, []string{"Alone"}, alone)
	assert.Equal(t, []part.FigureRow{{Name: "A", Next: []part.FigureNext{{To: 3}}}, {Name: "B", Next: []part.FigureNext{{To: 3}}}, {Name: "C", Next: []part.FigureNext{{To: 1}}}}, made.Rows)
	uses, used := joins.Of("C")
	assert.Len(t, uses, 1)
	assert.Len(t, used, 2)
	made, _ = (&Joins{}).Figure(among)
	assert.Nil(t, made)
	made, _ = (*Joins)(nil).Figure(among)
	assert.Nil(t, made)
}

func TestJoinsGoWithTheSameComponents(t *testing.T) {
	one, other := &Component{Name: "A", Places: []string{"a"}}, &Component{Name: "B", Places: []string{"b"}}
	assert.True(t, Same([]*Component{one, other}, []*Component{other, one}))
	assert.False(t, Same([]*Component{one}, []*Component{other}))
	before := &Map{Components: []*Component{one, other}, Joins: &Joins{}}
	made := &Map{Components: []*Component{{Name: "B", Places: []string{"b"}}, {Name: "A", Places: []string{"a"}}}}
	made.Keep(before)
	assert.Same(t, before.Joins, made.Joins)
	made = &Map{Components: []*Component{{Name: "A", Places: []string{"a"}}, {Name: "C", Places: []string{"c"}}}}
	made.Keep(before)
	assert.Nil(t, made.Joins, "they are others now")
}
