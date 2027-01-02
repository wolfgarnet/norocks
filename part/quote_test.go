package part

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAQuoteIsFoundInItsLines(t *testing.T) {
	const source = "# Dice\n\nA die can have any sides. It is\nrolled by an effect.\n\n{ \"a\": 1, \"b\": 2 }\nA die again: rolled by hand.\n"
	for name, test := range map[string]struct {
		text  string
		first int
		lines string
		found bool
	}{
		"a sentence":         {"die can have any sides.", 1, "A die can have any sides. It is", true},
		"over a line break":  {"It is rolled  by an effect", 3, "A die can have any sides. It is\nrolled by an effect.", true},
		"a value":            {"\"b\": 2", 1, "{ \"a\": 1, \"b\": 2 }", true},
		"the nearest":        {"rolled by", 7, "A die again: rolled by hand.", true},
		"over an empty line": {"Dice A die", 1, "# Dice\n\nA die can have any sides. It is", true},
		"not there":          {"A die can't", 1, "", false},
		"nothing":            {" \n", 1, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			made, found := Spot{File: "a.md", First: test.first, Text: test.text, Note: "x"}.Quoted(source)
			assert.Equal(t, test.found, found)
			if found {
				assert.Equal(t, test.lines, made.Text)
				at, ok := made.Find(source)
				assert.True(t, ok)
				assert.Equal(t, made.First-1, at)
			}
		})
	}
}
