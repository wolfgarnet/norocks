package component

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/wolfgarnet/norocks/guide"
)

func TestAComponentKnowsWhatChangedSince(t *testing.T) {
	one := &Component{Seen: map[string]string{"a": "1", "b": "1", "c": "1"}}
	sums := map[string]string{"a": "1", "b": "2"}
	assert.Zero(t, one.Since(files("a", "b"), sums, true).Count(), "it wasn't told")
	one.Tell(guide.Plain, &guide.Telling{Text: "x"})
	change := one.Since(files("a", "b", "d"), sums, true)
	assert.Equal(t, Change{Changed: []string{"b"}, New: []string{"d"}, Gone: []string{"c"}}, change)
	assert.Equal(t, []string{"b", "d", "c"}, change.Paths())
	assert.Empty(t, one.Since(files("a"), sums, false).Gone, "the list isn't whole")
	assert.Zero(t, one.Since(files("a", "b", "c"), nil, true).Count(), "nothing is known of them yet")
	one.Thread = []guide.Exchange{{Asked: "Why?"}}
	one.Anew()
	assert.Nil(t, one.Telling())
	assert.Len(t, one.Thread, 1)
}

func TestNewFilesAreToldFromThoseLeftOut(t *testing.T) {
	deep := &Component{Places: []string{"a.go"}, Seen: map[string]string{"a.go": "1"}}
	made := &Map{Components: []*Component{{Places: []string{"a.go"}, Parts: []*Component{deep}, Seen: map[string]string{"a.go": "1", "z.go": "1"}}}}
	assert.Equal(t, []string{"a.go", "z.go"}, made.SeenPaths())
	assert.Nil(t, made.News(files("x.go")), "nothing was remembered")
	made.Settled(files("a.go", "README.md"))
	assert.Equal(t, []string{"README.md"}, made.Left)
	assert.Equal(t, files("x.go"), made.News(files("README.md", "x.go")))
	all := files("README.md", "a.go", "x.go")
	_, before := made.Divide(all)
	made.Components = nil
	made.LeaveOut(before, all)
	_, left := made.Divide(all)
	assert.Equal(t, files("x.go"), made.News(left), "what the user took out is no news")
}
