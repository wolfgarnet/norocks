package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/pixframe/menu"

	"github.com/wolfgarnet/productmanager/agent/agenttest"
	"github.com/wolfgarnet/productmanager/part"
)

func sought(app *app) func() bool { return func() bool { return app.linking == nil } }

// item finds an entry of a menu; its under it for one.
func item(t *testing.T, items []menu.Item, names ...string) menu.Item {
	t.Helper()
	for _, each := range items {
		if each.Name == names[0] {
			if len(names) == 1 {
				return each
			}
			return item(t, each.Items, names[1:]...)
		}
	}
	t.Fatalf("no entry %q", names[0])
	return menu.Item{}
}

func TestFindingTheLinks(t *testing.T) {
	app := begun(t)
	broken, _ := agenttest.Script(t, "echo offline >&2; exit 1")
	app.settings = runs(broken)
	press(t, app, app.specify.footer, "Find the links")
	until(t, app, "the failure", sought(app))
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.specify.footer, "The links were not found"))

	next(t, app, `{"links":[{"from":"part-2","to":"part-1","kind":"depends_on","why":"It names them"},{"from":"part-3","to":"part-2","kind":"conflicts_with","why":"No room"}]}`)
	press(t, app, app.specify.footer, "Try again")
	until(t, app, "the links", sought(app))
	tick(t, app, 1280, 820)
	assert.Nil(t, buttons(app.specify.footer)["Find the links"])
	assert.True(t, shows(app.specify.shown["part-1"].container, "Shapes"))
	assert.True(t, shows(app.specify.shown["part-3"].container, "Conflicts with"))
	assert.Zero(t, app.changes(""), "nothing to send")

	click(t, app, "part-1", "► "+app.board.Find("part-2").Title)
	assert.Equal(t, "part-2", app.specify.picked)
	click(t, app, "part-2", "Accept")
	assert.NotNil(t, buttons(app.specify.shown["part-2"].container)["Linked to 2 cards ▼"], "settled, it is short")

	name := "Conflicts with: " + app.board.Find("part-3").Title
	item(t, app.specify.linkItems("part-2"), name, "Remove this link").Run()
	assert.Empty(t, app.board.Relations("part-3"))
	assert.Equal(t, part.Accepted, app.board.Find("part-2").State)
	app.steps.Undo()
	assert.Len(t, app.board.Relations("part-3"), 1)

	slow, _ := agenttest.Script(t, "sleep 30")
	app.settings = runs(slow)
	app.findLinks()
	assert.False(t, app.leave(), "the agent is at it")
	press(t, app, app.specify.footer, "Stop")
	assert.Nil(t, app.linking)

	next(t, app, `{"links":[]}`)
	app.findLinks()
	until(t, app, "the search", sought(app))
	app.steps.Undo()
	assert.Equal(t, part.Open, app.board.Find("part-2").State, "finding nothing is no step")
}

func TestAddingALink(t *testing.T) {
	app := begun(t)
	names, ids := app.linkable(app.board.Find("part-1"))
	require.Equal(t, []string{"part-2", "part-3"}, ids)
	assert.Contains(t, names[0], "Decision: ")
	item(t, app.specify.linkItems("part-1"), "Add a link…").Run()
	require.True(t, app.forms.IsOpen())
	app.forms.Submit()
	tick(t, app, 1280, 820)
	require.Len(t, app.board.Find("part-1").Links, 1)
	assert.Equal(t, part.Link{Kind: part.DependsOn, To: "part-2", Mine: true}, app.board.Find("part-1").Links[0])

	require.NoError(t, app.close())
	again := opened(t, options{store: app.store})
	assert.Len(t, again.board.Relations("part-2"), 1, "kept with the project")
}
