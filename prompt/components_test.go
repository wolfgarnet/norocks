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
	"github.com/wolfgarnet/norocks/part"
)

func TestManyFilesAreToldByTheirFolders(t *testing.T) {
	few := []component.File{{Path: "a/b.go", Size: 2048}, {Path: "main.go", Size: 7}}
	request := Components("A shop.", few, false, nil, "/code")
	assert.Contains(t, request.Prompt, "a/b.go (2 kB)\nmain.go (7 bytes)\n")
	assert.Contains(t, request.Prompt, "A shop.")
	assert.Equal(t, "/code", request.Folder)
	assert.NotContains(t, request.Prompt, "There are more files than these")
	var many []component.File
	for index := range listedMost + 1 {
		many = append(many, component.File{Path: fmt.Sprintf("a/%d.go", index), Size: 1024})
	}
	request = Components("", many, true, nil, "/code")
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
	request := TellComponent(whole, one, guide.Plain, files, false, nil)
	assert.Contains(t, request.Prompt, "a flow chart of what happens in it")
	assert.Contains(t, request.Prompt, `"files_not_named_here": 2`)
	assert.Contains(t, request.Prompt, "Sending: It goes.")
	one.Tell(guide.Plain, &guide.Telling{Text: "It takes money."})
	request = TellComponent(whole, one, guide.Technical, files, false, nil)
	assert.Contains(t, request.Prompt, "are shown already")
	assert.NotContains(t, request.Prompt, "the spec gives")
	request = TellComponent(whole, one, guide.Plain, files, true, []string{"a.go"})
	assert.Contains(t, request.Prompt, "changed_since")
	assert.NotContains(t, TellComponent(whole, one, guide.Plain, files, true, nil).Prompt, "told_before", "as if it were the first time")
	assert.Contains(t, request.Prompt, "It takes money.")
	assert.Contains(t, request.Prompt, "a flow chart of what happens in it")
}

func TestAComponentIsLookedInside(t *testing.T) {
	one := &component.Component{Name: "Paying", Short: "Money.", Explained: guide.Explained{Level: guide.Plain}, Places: []string{"pay.go"}}
	whole := &component.Map{Folder: "/code", Components: []*component.Component{one}}
	files := []component.File{{Path: "pay.go"}, {Path: "back.go"}}
	has := func(_ string, name string) bool { return name == "Take" }
	assert.Contains(t, Inside(whole, one, files, nil).Prompt, `"back.go"`)
	assert.True(t, json.Valid([]byte(insideSchema)))
	assert.NotContains(t, Inside(whole, one, files, nil).Prompt, "divided_by_the_user")
	assert.Contains(t, Inside(whole, one, files, []*component.Component{{Name: "Mine"}}).Prompt, `"name": "Mine"`)
	read := func(reply string) ([]*component.Component, string, error) {
		return ReadInside(agent.Event{Reply: json.RawMessage(reply)}, one, files, has)
	}
	parts, _, err := read(`{"parts":[{"name":"Taking","short":"It takes.","places":["pay.go#Take"]},{"name":"Giving back","short":"It gives.","places":["back.go"]},{"name":"Elsewhere","short":"x","places":["main.go"]}]}`)
	require.NoError(t, err)
	require.Len(t, parts, 2)
	assert.Equal(t, guide.Detailed, parts[0].Level, "a little closer")
	one.Parts = parts
	request := TellComponent(whole, parts[0], guide.Plain, files, false, nil)
	assert.Contains(t, request.Prompt, "Paying: Money.")
	assert.Contains(t, request.Prompt, "Giving back: It gives")
	assert.Contains(t, request.Prompt, `"pay.go#Take"`)
	one.Level = guide.Technical
	parts, _, err = read(`{"parts":[{"name":"A","places":["pay.go"]},{"name":"B","places":["back.go"]}]}`)
	require.NoError(t, err)
	assert.Equal(t, guide.Technical, parts[0].Level)

	_, why, err := read(`{"parts":[],"why_whole":"It only takes money."}`)
	require.NoError(t, err)
	assert.Equal(t, "It only takes money.", why)
	_, _, err = read(`{"parts":[{"name":"A","places":["x"]},{"name":"B","places":["pay.go"]}]}`)
	require.ErrorIs(t, err, ErrUndivided)
}

func TestOnlyUsesShownByCodeAreRead(t *testing.T) {
	pay, keep := &component.Component{Name: "Paying", Short: "Money.", Places: []string{"pay.go"}}, &component.Component{Name: "Keeping", Places: []string{"disk.go"}}
	whole := &component.Map{Folder: "/code", Components: []*component.Component{pay, keep}}
	files := func(one *component.Component) []component.File { return []component.File{{Path: one.Places[0]}} }
	assert.True(t, json.Valid([]byte(joinsSchema)))
	request := Joins(whole, nil, files)
	assert.Contains(t, request.Prompt, `"disk.go"`)
	assert.Equal(t, "/code", request.Folder)
	use := func(from string, to string, file string, text string) string {
		return fmt.Sprintf(`{"from":%q,"to":%q,"says":"keeps it there","code":[{"file":%q,"first_line":1,"text":%q,"note":"Here."}]}`, from, to, file, text)
	}
	reply := `{"uses":[` + use("paying", "Keeping", "pay.go", "save()") + "," + use("Paying", "Keeping", "pay.go", "save()") + "," +
		use("Keeping", "Paying", "pay.go", "save()") + "," + use("Keeping", "Paying", "disk.go", "gone()") + "," + use("Paying", "Paying", "pay.go", "save()") + "," + use("Paying", "Nothing", "pay.go", "save()") + `]}`
	made, err := ReadJoins(agent.Event{Reply: json.RawMessage(reply)}, whole.Components, files, func(spot part.Spot) bool { return spot.Text == "save()" })
	require.NoError(t, err)
	require.Len(t, made.Uses, 1)
	assert.Equal(t, "Paying", made.Uses[0].From)
	assert.Equal(t, "keeps it there", made.Uses[0].Says)
	assert.Equal(t, 2, made.Unshown, "one in another's file, and one that isn't there")
}
