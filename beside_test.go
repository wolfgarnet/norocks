package main

import (
	stdimage "image"
	"path/filepath"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/productmanager/agent/agenttest"
	"github.com/wolfgarnet/productmanager/material"
)

// looks are the lines of an agent that opens a file and searches, before a
// reply.
func looks(t *testing.T, path string, reply string) string {
	t.Helper()
	return agenttest.Lines(t,
		map[string]any{"type": "assistant", "message": map[string]any{"content": []any{
			map[string]any{"type": "tool_use", "id": "t1", "name": "Read", "input": map[string]any{"file_path": path}},
			map[string]any{"type": "tool_use", "id": "t2", "name": "Grep", "input": map[string]any{"pattern": "frost"}}}}},
		map[string]any{"type": "user", "message": map[string]any{"content": []any{
			map[string]any{"type": "tool_result", "tool_use_id": "t1", "content": "x"},
			map[string]any{"type": "tool_result", "tool_use_id": "t2", "content": "x"}}}},
		agenttest.Result(reply))
}

// wide draws a window with room for the list.
func wide(t *testing.T, app *app) {
	t.Helper()
	for range 4 {
		tick(t, app, 1280, 820)
	}
}

func TestTheListComesAndGoesWithTheRoom(t *testing.T) {
	app, _ := browsing(t, explained)
	app.show(onHome)
	wide(t, app)
	list := app.home.beside
	assert.True(t, shows(list.content, "Claude goes by"))
	assert.Nil(t, buttons(app.home.head)["With: your code ▼"], "it is told once")
	for range 4 {
		tick(t, app, 800, 700)
	}
	assert.Empty(t, list.content.Children())
	assert.NotNil(t, buttons(app.home.head)["With: your code ▼"])
	wide(t, app)
	press(t, app, list.content, "×")
	assert.Empty(t, list.content.Children())
	button := app.home.goes.items()
	assert.Equal(t, "Show it at the right", button[len(button)-1].Name)
	button[len(button)-1].Run()
	wide(t, app)
	assert.True(t, shows(list.content, "Claude goes by"))
}

func TestWhatASessionGoesByCanBeChanged(t *testing.T) {
	app, _ := browsing(t, explained)
	app.project.NoPicking = true
	app.project.Materials = []material.Material{written(t, "rules.md", "Kilos only")}
	app.describe.editor.SetText("Counts the harvest")
	app.show(onHome)
	wide(t, app)
	path := filepath.Join(app.project.Folder, "harvest.go")
	script, _ := agenttest.Script(t, looks(t, path, explained))
	app.settings = runs(script)
	writes(t, app, "Why is it slow?")
	wide(t, app)
	list := app.session.beside
	for _, each := range []string{"The description", "rules.md", "harvest.go", "Searched for frost"} {
		assert.NotNil(t, buttons(list.content)[each], each)
	}
	assert.Equal(t, material.Looks{{Search: "frost"}, {Path: "harvest.go"}}, app.project.Answers[0].Looked)

	press(t, app, list.content, "rules.md")
	assert.Equal(t, "Kilos only", app.reader.shown.text)
	app.reader.close()
	for _, each := range list.by().lines {
		if each.name == "rules.md" {
			each.toggle()
		}
	}
	wide(t, app)
	assert.NotNil(t, buttons(list.content)["rules.md"], "to be taken along again")
	assert.NotNil(t, buttons(list.content)["+"])
	folder := next(t, app, explained)
	writes(t, app, "And in frost?")
	assert.NotContains(t, contents(t, folder, "prompt"), "Kilos only")

	press(t, app, list.content, "harvest.go")
	assert.Equal(t, onCode, app.page)
	assert.Equal(t, "harvest.go", app.browser.path)
	assert.True(t, app.escape())
	assert.Equal(t, onSession, app.page, "back to where one was")
}

func TestDocumentsGoWithTheWork(t *testing.T) {
	app, _, folder := toPlan(t, starts+`
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Write","input":{"file_path":"'"$PWD"'/digits.go","content":"x"}}]}}'
echo x > digits.go
echo '{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}'
echo '{"type":"result","subtype":"success"}'
`)
	answer := app.answer(app.session.current)
	answer.Goes.Materials = []material.Material{written(t, "rules.md", "Orange only")}
	does(t, app, "Agree and start", fine)
	until(t, app, "the check", rested(app))
	wide(t, app)
	assert.Contains(t, contents(t, folder, "said"), "Orange only")
	made := app.build(answer.Job())
	assert.Equal(t, material.Looks{{Path: "digits.go", Changed: true}}, app.lookedIn(made))
	assert.NotNil(t, buttons(app.session.beside.content)["digits.go"])
	assert.Empty(t, app.due(made.Iteration, made.Given), "it has them already")
	for _, each := range app.session.goesBy().lines {
		assert.Nil(t, each.toggle, "it can't be made to forget: "+each.name)
	}
	answer.Goes.Materials = append(answer.Goes.Materials, written(t, "more.md", "Large"))
	assert.Len(t, app.due(made.Iteration, made.Given), 1, "what is new goes with the next thing said")
}

func TestWorkWithADocumentGoneIsNotBegun(t *testing.T) {
	app, _, _ := toPlan(t, works)
	answer := app.answer(app.session.current)
	answer.Goes.Materials = []material.Material{material.OfFile(filepath.Join(t.TempDir(), "gone.md"))}
	press(t, app, app.session.foot, "Agree and start")
	assert.Nil(t, app.build(answer.Job()), "no copy is made for it")
	assert.Contains(t, app.window.Notices.Notice(), "gone.md")
}

func TestTheListFitsBesideTheRest(t *testing.T) {
	for name, size := range map[string]stdimage.Point{"usual": {X: 1280, Y: 820}, "low": {X: 1280, Y: 500}, "large": {X: 2200, Y: 1200}} {
		t.Run(name, func(t *testing.T) {
			app, _ := browsing(t, explained)
			app.project.Materials = []material.Material{written(t, "a-very-long-name-of-a-document-about-the-harvest.md", "x")}
			app.show(onHome)
			for range 6 {
				tick(t, app, size.X, size.Y)
			}
			writes(t, app, "Why?")
			app.project.Answers[0].Looked = material.Looks{{Search: "a long thing that was searched for in every file"}, {Path: "harvest.go"}}
			for range 6 {
				tick(t, app, size.X, size.Y)
			}
			list := app.session.beside
			require.True(t, list.shows())
			area, middle := list.container.GetWidget().Rect, app.session.content.GetWidget().Rect
			assert.GreaterOrEqual(t, area.Min.X, middle.Max.X, "nothing lies over what is read")
			assert.LessOrEqual(t, area.Max.X, size.X)
			walk(list.content, func(child widget.PreferredSizeLocateableWidget, within stdimage.Rectangle) {
				rect := child.GetWidget().Rect
				assert.True(t, rect.In(within), "%T at %v is outside %v", child, rect, within)
			})
		})
	}
}

func TestTheListStaysWhenTextIsLarger(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why?")
	for _, factor := range []float64{1, 1.1, 1.3, 1.5} {
		app.zoomTo(false, factor)
		app.show(onHome)
		wide(t, app)
		assert.True(t, app.home.beside.shows(), "%v", factor)
		app.home.listed[0].open()
		wide(t, app)
		assert.True(t, shows(app.session.beside.content, "Claude goes by"), "%v", factor)
		area, middle := app.session.beside.container.GetWidget().Rect, app.session.content.GetWidget().Rect
		assert.GreaterOrEqual(t, area.Min.X, middle.Max.X, "%v", factor)
		assert.LessOrEqual(t, area.Max.X, 1280, "%v", factor)
		assert.GreaterOrEqual(t, middle.Dx(), int(500*factor), "%v: room to read", factor)
	}
	app.hideBeside(true)
	wide(t, app)
	rows := app.session.head.GetWidget().Rect
	assert.InDelta(t, 640, (rows.Min.X+rows.Max.X)/2, 2, "in the middle again")
}

func TestASessionLightsUpUnderTheMouse(t *testing.T) {
	app, _ := atHome(t, explained)
	writes(t, app, "Why?")
	app.show(onHome)
	tick(t, app, 1280, 820)
	lines := app.home.content.Children()
	line := lines[len(lines)-1].(*widget.Container)
	assert.NotEmpty(t, line.GetWidget().CursorHovered)
	for _, each := range []*event.Event{line.GetWidget().CursorEnterEvent, line.GetWidget().CursorExitEvent} {
		each.Fire(nil)
		event.ExecuteDeferred()
		tick(t, app, 1280, 820)
	}
	fill, edge := app.lineColours(true)
	plain, none := app.lineColours(false)
	assert.NotEqual(t, plain, fill)
	assert.NotEqual(t, none, edge)
}
