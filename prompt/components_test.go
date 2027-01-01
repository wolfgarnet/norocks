package prompt

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/component"
	"github.com/wolfgarnet/norocks/guide"
)

func TestManyFilesAreToldByTheirFolders(t *testing.T) {
	few := []component.File{{Path: "a/b.go", Size: 2048}, {Path: "main.go", Size: 7}}
	request := Components("A shop.", few, false, "/code")
	assert.Contains(t, request.Prompt, "a/b.go (2 kB)\nmain.go (7 bytes)\n")
	assert.Contains(t, request.Prompt, "A shop.")
	assert.Equal(t, "/code", request.Folder)
	assert.NotContains(t, request.Prompt, "There are more files than these")
	var many []component.File
	for index := range listedMost + 1 {
		many = append(many, component.File{Path: fmt.Sprintf("a/%d.go", index), Size: 1024})
	}
	request = Components("", many, true, "/code")
	assert.Contains(t, request.Prompt, "a/ (2501 files, 2501 kB)")
	assert.NotContains(t, request.Prompt, "a/7.go")
	assert.Contains(t, request.Prompt, "There are more files than these")
}

func TestComponentSchemasAreJSON(t *testing.T) {
	for _, each := range []string{componentsSchema, tellComponentSchema} {
		assert.True(t, json.Valid([]byte(each)))
	}
}

func TestOnlyComponentsWithFilesAreRead(t *testing.T) {
	files := []component.File{{Path: "main.go"}}
	_, err := ReadComponents(agent.Event{}, files)
	require.ErrorIs(t, err, ErrNoAnswer)
	_, err = ReadComponents(agent.Event{Reply: json.RawMessage(`{"components":[{"name":"A","places":["b.go"]}]}`)}, files)
	require.ErrorIs(t, err, ErrNoComponents)
	made, err := ReadComponents(agent.Event{Reply: json.RawMessage(`{"about":" x ","components":[{"name":"","places":["main.go"]},{"name":"A","places":["main.go"]}]}`)}, files)
	require.NoError(t, err)
	assert.Len(t, made.Components, 1)
	assert.Equal(t, guide.Plain, made.Components[0].Level)
}

func TestTheFlowChartIsAskedForOnce(t *testing.T) {
	one := &component.Component{Name: "Paying", Explained: guide.Explained{Level: guide.Plain}}
	whole := &component.Map{Folder: "/code", Components: []*component.Component{one, {Name: "Sending", Short: "It goes."}}}
	var files []component.File
	for range filesTold + 2 {
		files = append(files, component.File{Path: "a.go"})
	}
	request := TellComponent(whole, one, guide.Plain, files)
	assert.Contains(t, request.Prompt, "a flow chart of what happens in it")
	assert.Contains(t, request.Prompt, `"files_not_named_here": 2`)
	assert.Contains(t, request.Prompt, "Sending: It goes.")
	one.Tell(guide.Plain, &guide.Telling{Text: "It takes money."})
	request = TellComponent(whole, one, guide.Technical, files)
	assert.Contains(t, request.Prompt, "are shown already")
	assert.NotContains(t, request.Prompt, "the spec gives")
}
