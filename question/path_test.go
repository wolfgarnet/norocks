package question

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func titles(ways []Placed) []string {
	var made []string
	for _, each := range ways {
		made = append(made, each.Section.Title)
	}
	return made
}

func TestPathsOfAnIdea(t *testing.T) {
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	kept := func(path int, title string) Turn {
		return Turn{Asked: title, Path: path, Gist: "Gist of " + title, Sections: []Section{{Title: title, Way: &Way{Kind: Shape, Stand: Agreed}}}}
	}
	answer := &Answer{Title: "Shopping", Idea: true, Turns: []Turn{kept(0, "Shared")}}
	answer.Turns[0].Sections = append(answer.Turns[0].Sections, Section{Title: "Which way?", Way: &Way{Kind: Fork, Choices: []string{"Shop", "Plan"}}})
	shop := answer.Part([]int{0, 1}, "Shop", now)
	plan := answer.Part([]int{0, 1}, "Plan", now)
	assert.Equal(t, []int{shop.ID, plan.ID}, answer.Rivals(plan.ID))
	assert.Nil(t, answer.Rivals(0))
	assert.Equal(t, shop, answer.Parted([]int{0, 1}, "Shop"))
	assert.Equal(t, -1, answer.LastOn(shop.ID))

	answer.Turns = append(answer.Turns, kept(shop.ID, "Aisles"), kept(0, "Later"), kept(plan.ID, "Weeks"))
	answer.At = shop.ID
	assert.Equal(t, []string{"Shared", "Aisles"}, titles(answer.SoFar().Agreed), "not what was agreed on elsewhere, or after")
	assert.Equal(t, "Gist of Aisles", answer.Gist())
	assert.Equal(t, []string{"Aisles"}, titles(answer.Came(shop.ID).Agreed))
	answer.At = 0
	assert.Equal(t, []string{"Shared", "Later"}, titles(answer.SoFar().Agreed))

	both := answer.Join(shop.ID, plan.ID, now)
	assert.Equal(t, "Shop + Plan", both.Name)
	answer.Turns = append(answer.Turns, kept(shop.ID, "After"), kept(both.ID, "As one"))
	assert.Equal(t, []int{0, 1, 3, 5}, answer.Line(both.ID), "each once, and nothing from after they met")
	assert.Equal(t, "Shop + Plan 2", answer.Join(shop.ID, plan.ID, now).Name)

	table := answer.Compared([]int{shop.ID, plan.ID})
	assert.Contains(t, table, "| Agreed | · Aisles<br>· After | · Weeks |\n")
	assert.NotContains(t, table, "Shared")
	assert.Contains(t, answer.Markdown(), "## A path of it: Shop + Plan\n\nFrom Shop and Plan.\n\nGist of As one\n\n### Agreed\n\n- As one\n")

	data, err := json.Marshal(answer)
	require.NoError(t, err)
	var read Answer
	require.NoError(t, json.Unmarshal(data, &read))
	assert.Equal(t, *answer, read, "it is as it was after a restart")
	read.Paths[0].From[0].Path = read.Paths[0].ID
	assert.NotPanics(t, func() { read.Line(read.Paths[0].ID) }, "a broken file isn't followed round")
}
