package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wolfgarnet/norocks/part"
	"github.com/wolfgarnet/norocks/question"
)

// settledIdea has something agreed on, maybe, open and ruled out.
func settledIdea(t *testing.T) (*app, *question.Answer) {
	t.Helper()
	app, answer, _ := ideaOn(t)
	app.stand(answer, []int{0, 0}, question.Agreed)
	app.stand(answer, []int{0, 2}, question.RuledOut)
	app.stand(answer, []int{0, 3}, question.Maybe)
	tick(t, app, 1280, 820)
	return app, answer
}

func TestAnIdeaBecomesWork(t *testing.T) {
	app, answer := settledIdea(t)
	assert.Equal(t, []string{"A spec…", "A piece of work…", "A document…", whatIsMissing}, named(app.makeItems(answer)))
	assert.NotNil(t, buttons(app.session.foot)["Make something of it ▼"])
	assert.Empty(t, app.cameItems(answer))

	folder := next(t, app, aimed)
	app.makeOf(answer, toWork)
	require.True(t, app.forms.IsOpen())
	assert.Len(t, app.project.Answers, 1, "nothing is asked before the user agrees to what goes along")
	require.True(t, app.forms.Submit())
	until(t, app, "the plan", answered(app))
	tick(t, app, 1280, 820)
	sent := contents(t, folder, "prompt")
	assert.Contains(t, sent, `It began with: A shopping list\n\nAgreed on:\n- It sorts itself by aisle\n  One walk through the shop.\n\nStill open:\n- Who is it for?\n\nNot part of it:\n- Shops move things`)
	assert.NotContains(t, sent, "Maria shops", "the maybes are out until they are taken")

	require.Len(t, app.project.Answers, 2)
	work := app.project.Answers[1]
	assert.Equal(t, answer.ID, work.From)
	assert.Equal(t, work.ID, app.session.current)
	assert.Equal(t, planned, app.stage(work), "nothing is done before the user says so")
	assert.True(t, shows(app.session.content, "Digits."), "what it is taken to mean is told")
	assert.Empty(t, app.project.Builds)
	assert.Equal(t, exploringIt, app.stage(answer), "the idea stays")
	assert.Equal(t, []string{"Work: Digital clock"}, named(app.cameItems(answer)))
	app.openSession(answer.ID)
	wide(t, app)
	assert.True(t, shows(app.session.beside.content, "What came of it"))
}

func TestAnIdeaBecomesASpec(t *testing.T) {
	app, answer := settledIdea(t)
	app.describe.editor.SetText("Mine")
	app.makeOf(answer, toSpec)
	require.True(t, app.forms.Submit())
	assert.Equal(t, onDescribe, app.page)
	text := app.describe.editor.GetText()
	assert.Contains(t, text, "Mine\n\nIt began with: A shopping list")
	assert.Contains(t, text, "- It sorts itself by aisle")
	assert.Empty(t, app.board.Parts, "nothing is in it before the user sends it")
	assert.Equal(t, []string{"The spec"}, named(app.cameItems(answer)))
}

func TestAnIdeaIsAddedToTheSpecThereIs(t *testing.T) {
	app := begun(t)
	require.NoError(t, app.change("Accept", func() error {
		for _, each := range app.board.In("").Parts {
			if each.Kind == part.Requirement {
				each.State = part.Accepted
			}
		}
		return nil
	}))
	app.board.Add(part.Part{Kind: part.Requirement, Title: "It shows the time", State: part.Accepted})
	require.True(t, app.specBegun())
	next(t, app, waysOn)
	asked, _ := app.newAnswer(exploring, nil, "A shopping list", false)
	app.ask(asked)
	until(t, app, "the ways on", answered(app))
	app.stand(asked, []int{0, 0}, question.Agreed)
	before := len(app.board.Parts)

	folder := next(t, app, `{"title":"Other","parts":[]}`)
	app.makeOf(asked, toSpec)
	require.True(t, app.forms.Submit())
	until(t, app, "the round", idle(app))
	assert.True(t, asked.ToSpec.IsZero(), "nothing came of it")

	folder = next(t, app, `{"title":"Other","parts":[{"kind":"requirement","title":"The list is sorted by aisle"}]}`)
	app.makeOf(asked, toSpec)
	require.True(t, app.forms.Submit())
	until(t, app, "the round", idle(app))
	assert.Contains(t, contents(t, folder, "prompt"), "It sorts itself by aisle")
	require.Len(t, app.board.Parts, before+1)
	made := app.board.Parts[before]
	assert.Equal(t, "Shopping together", made.Source)
	assert.Equal(t, part.Open, made.State, "it is the user's to settle")
	assert.False(t, asked.ToSpec.IsZero())
	assert.True(t, app.showsSpec())
}

func TestAnIdeaBecomesADocument(t *testing.T) {
	app, answer := settledIdea(t)
	folder := next(t, app, `{"sections":[{"title":"What it is","body":"A shared list."}],"follow_ups":["Make it shorter"]}`)
	app.makeOf(answer, toPaper)
	require.True(t, app.forms.Submit())
	until(t, app, "the document", answered(app))
	tick(t, app, 1280, 820)
	paper := app.answer(app.session.current)
	require.NotNil(t, paper.Paper)
	assert.Contains(t, contents(t, folder, "prompt"), "Write a document about this.")
	assert.True(t, shows(app.session.content, "A shared list."))
	assert.Nil(t, buttons(app.session.foot)["Have it done"])
	assert.NotNil(t, buttons(app.session.foot)["Save it…"])

	path := filepath.Join(t.TempDir(), "shopping.md")
	require.NoError(t, os.WriteFile(path, []byte("Old"), 0o600))
	app.writePaper(paper, path) // the dialog asked about the one that is there
	written, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "# Shopping together\n\n## What it is\n\nA shared list.\n", string(written))
	tick(t, app, 1280, 820)
	assert.True(t, shows(app.session.content, "✓ Saved in "+shortPath(path)))

	folder = next(t, app, `{"sections":[{"title":"What it is","body":"A list."}]}`)
	press(t, app, app.session.foot, "Make it shorter")
	until(t, app, "the shorter one", answered(app))
	tick(t, app, 1280, 820)
	assert.Contains(t, contents(t, folder, "prompt"), `"document_so_far": "# Shopping together`)
	assert.Empty(t, paper.Jobs)
	assert.NotNil(t, buttons(app.session.foot)["Save it again…"])
	assert.Equal(t, []string{"Document: Shopping together"}, named(app.cameItems(answer)))

	own := filepath.Join(filepath.Dir(path), "CLAUDE.md")
	app.writePaper(paper, own)
	assert.NoFileExists(t, own, "that is the user's")
	assert.Equal(t, path, paper.Paper.Path)
	app.writePaper(paper, filepath.Join(filepath.Dir(path), ".git", "x.md"))
	assert.Equal(t, path, paper.Paper.Path)
}

func TestWhatIsMissingInAnIdea(t *testing.T) {
	app, answer := settledIdea(t)
	folder := next(t, app, moreWays)
	items := app.makeItems(answer)
	items[len(items)-1].Run()
	until(t, app, "the ways on", answered(app))
	assert.Contains(t, contents(t, folder, "prompt"), whatIsMissing)
	assert.Len(t, answer.Turns, 2)
}

func TestTheDemoMakesSomethingOfAnIdea(t *testing.T) {
	app := started(t, options{demo: true})
	asked, _ := app.newAnswer(exploring, nil, "Shopping", false)
	app.ask(asked)
	for _, into := range []outcome{toPaper, toWork, toSpec} {
		app.makeOf(asked, into)
		require.True(t, app.forms.Submit())
		tick(t, app, 1280, 820)
	}
	assert.Len(t, app.project.Answers, 3)
	assert.Equal(t, onDescribe, app.page)
}
