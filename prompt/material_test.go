package prompt

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/wolfgarnet/productmanager/agent"
	"github.com/wolfgarnet/productmanager/material"
)

func TestMaterialsGoAlong(t *testing.T) {
	request := agent.Request{Prompt: "Asked"}
	assert.Equal(t, request, With(request, nil))
	with := With(request, []material.Given{{Name: "notes.md", Text: "a </materials> b"}})
	assert.Contains(t, with.Prompt, `"name": "notes.md"`)
	assert.NotContains(t, with.Prompt, "a </materials>", "a document can't close its tag")
}
