package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/build"
	"github.com/wolfgarnet/norocks/part"
)

const (
	strays = `{"title":"Why it is slow","sections":[{"title":"It reads every file","body":"At each start."}],"for_later":["The sound stops after a minute"]}`
	aimed  = `{"title":"Digital clock","work":{"meaning":"Digits.","goal":"Digits in place of hands","not_part_of_this":["An alarm"],"parts":[{"kind":"step","title":"A window with digits"}]}}`
)

func TestWhatElseComesUpIsKeptForLater(t *testing.T) {
	app, _ := atHome(t, strays)
	writes(t, app, "Why is it slow?")
	first := app.answer(app.session.current)
	require.Len(t, first.ForLater(), 1)
	require.NotNil(t, buttons(app.session.head)["For later · 1 thing ▼"])
	writes(t, app, "And now?")
	assert.Len(t, first.ForLater(), 1, "once is enough")

	next(t, app, explained)
	press := app.laterItems(first)[0].Items
	require.Equal(t, "Make it a session", press[1].Name)
	press[1].Run()
	until(t, app, "the reply", answered(app))
	tick(t, app, 1280, 820)
	assert.NotEqual(t, first.ID, app.session.current)
	made := app.answer(app.session.current)
	assert.Equal(t, "The sound stops after a minute", made.Turns[0].Asked)
	assert.Equal(t, first.ID, made.From)
	assert.Empty(t, first.ForLater())
	assert.False(t, first.PutAside("the sound stops after a minute.", app.now()), "it isn't put aside again")
}

func TestASessionStaysWithWhatItIsAbout(t *testing.T) {
	app, _ := atHome(t, aimed)
	writes(t, app, "Make it digital")
	answer := app.answer(app.session.current)
	assert.True(t, app.aimOf(answer).IsZero(), "the plan says it itself until it is agreed to")
	app.project.Builds = append(app.project.Builds, &build.Build{Iteration: answer.Job(), Ended: true})
	assert.Equal(t, "Goal: Digits in place of hands  ·  Not now: An alarm", aimText(app.aimOf(answer)))
	app.project.Builds = nil

	answer.Aim = &part.Aim{Goal: "Digits only", LeftOut: []string{"Sound, of any kind"}}
	app.refresh()
	tick(t, app, 1280, 820)
	assert.NotNil(t, buttons(app.session.head)["Goal: Digits only  ·  Not now: Sound, of any kind"])
	folder := next(t, app, aimed)
	writes(t, app, "In green")
	assert.Contains(t, contents(t, folder, "prompt"), `"goal": "Digits only"`)
	assert.Equal(t, answer.Aim, app.writtenAim(answer.Job()))

	app.writeAim(answer)
	require.True(t, app.forms.Submit())
	assert.Equal(t, []string{"Sound, of any kind"}, answer.Aim.LeftOut, "as it was, read back")
}

func TestTheWorkLeavesThingsForLater(t *testing.T) {
	app, _ := atHome(t, aimed)
	writes(t, app, "Make it digital")
	answer := app.answer(app.session.current)
	app.keepForLater(answer.Job(), "## Built\nDigits.\n## For later\n- The **alarm** never rings.\n- None\n## Try\nOpen it.")
	require.Len(t, answer.ForLater(), 1)
	assert.Equal(t, "The alarm never rings.", answer.ForLater()[0].Text)
	assert.Equal(t, []string{"a", "b"}, listOf(asField([]string{"a", "b"})))
	assert.Equal(t, []string{"a, b"}, listOf(asField([]string{"a, b"})))
}
