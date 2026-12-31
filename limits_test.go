package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/agent"
	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/rail"
)

func asksFor(id string, tool string, input string, more string) string {
	return `echo '{"type":"assistant","message":{"content":[{"type":"tool_use","id":"` + id + `","name":"` + tool + `","input":` + input + `}]}}'
echo '{"type":"control_request","request_id":"` + id + `","request":{"subtype":"can_use_tool","tool_name":"` + tool + `","tool_use_id":"` + id + `","input":` + input + more + `}}'
read answer; echo "$answer" >> "$folder/answers"
`
}

const byLimit = `,"decision_reason_type":"rule","decision_reason_rule_source":"flagSettings"`

func handsOff(t *testing.T, app *app, text string, firm rail.Firmness, places ...string) rail.Rail {
	t.Helper()
	require.NoError(t, app.project.Rails.Add(rail.Rail{Group: rail.HandsOff, Text: text, Places: places}))
	made := app.project.Rails.Rails[len(app.project.Rails.Rails)-1]
	made.Firm = firm
	require.NoError(t, app.project.Rails.Change(made.ID, made))
	return made
}

func TestACommandThatOnlyReadsIsntAsked(t *testing.T) {
	app, _, folder := buildable(t, starts+
		asksFor("t1", "Bash", `{"command":"cat main.go"}`, "")+
		asksFor("t2", "Bash", `{"command":"cat main.go > copy.go"}`, "")+
		`echo '{"type":"result","subtype":"success"}'`)
	app.startBuild("one", true)
	until(t, app, "something asked", asked(app))
	require.NotEmpty(t, app.working)
	made := app.build("one")
	assert.Equal(t, "t2", app.working[0].waiting[0].id(), "the first went by itself")
	assert.Contains(t, contents(t, folder, "answers"), `"behavior":"allow"`)
	assert.True(t, made.Log[0].Passed)
	assert.False(t, made.Log[1].Passed)
	app.showBuild("one")
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.works.cards, "·  Run: cat main.go · allowed by the app"))
	app.refuse(app.working[0].waiting[0], "")
	until(t, app, "the end", ended(app))

	app.project.Agent.AskAll = true
	assert.Nil(t, app.reads(made))
	app.show(onSettings)
	tick(t, app, 1280, 820)
	press(t, app, app.setup.cards, "Run them")
	assert.False(t, app.project.Agent.AskAll)
}

func TestWhatWorkIsHeldBackFrom(t *testing.T) {
	app, _, _ := buildable(t, starts)
	handsOff(t, app, "The logo", rail.Remind, "logo.png")
	asks := handsOff(t, app, "The shop", rail.Ask, "shop/", "npm publish")
	never := handsOff(t, app, "The save format", rail.Never, "save.go")
	made := &build.Build{Iteration: "one"}
	assert.Equal(t, agent.Limits{Ask: []string{"shop/", "npm publish"}, Never: []string{"save.go"}}, app.limits(made))

	app.board.AddTo(part.Review("one"), crossingPart(part.Crossing{Rail: never.ID, Says: never.Text}, ""))
	assert.Equal(t, agent.Limits{Ask: []string{"shop/", "npm publish", "save.go"}}, app.limits(made), "it may have to be put back")

	app.board.AddTo("one", crossingPart(part.Crossing{Rail: asks.ID, Says: asks.Text}, ""))
	assert.Len(t, app.limits(made).Ask, 3, "it is only asked about yet")
	require.NoError(t, app.board.Accept(app.board.Crossings("one", asks.ID)[0].ID))
	assert.Equal(t, agent.Limits{Ask: []string{"save.go"}}, app.limits(made), "the user allowed it for this work")
}

func TestAGuardRailAsksInTheWork(t *testing.T) {
	limited := `folder=$(dirname "$0")
read begin; read limits; echo "$limits" > "$folder/limits"; read settings
rules=$(echo "$limits" | sed 's/.*"permissions"://; s/}},"subtype".*/}/')
echo '{"type":"control_response","response":{"subtype":"success","request_id":"limits"}}'
printf '%s\n' '{"type":"control_response","response":{"subtype":"success","request_id":"settings","response":{"effective":{"permissions":'"$rules"'}}}}'
read said
`
	app, _, folder := buildable(t, limited+
		asksFor("t1", "Write", `{"file_path":"'$PWD'/store/save.go","content":"x"}`, byLimit)+
		asksFor("t2", "Bash", `{"command":"npm publish --dry-run"}`, byLimit)+
		`echo '{"type":"result","subtype":"success"}'`)
	handsOff(t, app, "The save format.", rail.Ask, "save.go")
	handsOff(t, app, "Nothing is published", rail.Ask, "npm publish")
	app.startBuild("one", true)
	for _, words := range []string{"This is about your guard rail “The save format”", "This is about your guard rail “Nothing is published”"} {
		until(t, app, "something asked", asked(app))
		require.NotEmpty(t, app.working, strings.Join(logged(app.build("one")), "\n"))
		app.showBuild("one")
		tick(t, app, 1280, 820)
		assert.True(t, shows(app.works.cards, words), words)
		app.refuse(app.working[0].waiting[0], "")
		until(t, app, "the answer taken", func() bool { return len(app.working) == 0 || len(app.working[0].waiting) == 0 })
	}
	until(t, app, "the end", ended(app))
	assert.Contains(t, contents(t, folder, "limits"), "/**/save.go)")
	assert.Contains(t, contents(t, folder, "limits"), "Bash(npm publish *)")
}

func TestWorkDoesntBeginWithoutItsLimits(t *testing.T) {
	app, _, _ := buildable(t, `read begin; read limits; read settings
echo '{"type":"control_response","response":{"subtype":"error","request_id":"limits","error":"unknown"}}'
read said; echo '{"type":"assistant","message":{"content":[{"type":"text","text":"I began"}]}}'`)
	handsOff(t, app, "The save format", rail.Never, "save.go")
	app.startBuild("one", true)
	until(t, app, "the end", ended(app))
	said := strings.Join(logged(app.build("one")), "\n")
	assert.Contains(t, said, "Nothing was begun, as your guard rails would not have held")
	assert.NotContains(t, said, "I began")
}

func logged(made *build.Build) []string {
	var said []string
	for _, each := range made.Log {
		said = append(said, each.Text)
	}
	return said
}
