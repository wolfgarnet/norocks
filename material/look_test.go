package material

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLooksAreKeptOnceTheLatestFirst(t *testing.T) {
	var looks Looks
	for _, each := range []Look{{Path: "a.go"}, {Search: "frost"}, {Path: "b.go", Changed: true}, {Path: "a.go"}, {Path: "b.go"}} {
		looks = looks.Add(each)
	}
	assert.Equal(t, Looks{{Path: "b.go", Changed: true}, {Path: "a.go"}, {Search: "frost"}}, looks)
	for range 2 * looksKept {
		looks = looks.Add(Look{Path: "x" + looks[0].Path})
	}
	assert.Len(t, looks, looksKept)
}
