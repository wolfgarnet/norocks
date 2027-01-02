package kit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func game() Kit {
	return Kit{Name: " Board  game ", Guides: []string{"docs/./games.md", "docs/games.md"}, Examples: []string{"games/pig/"}, Home: "games/<name>", Begins: "game.json", Settles: []string{"the aim", "", "the aim"}}
}

func TestAKitIsTakenChangedAndRemoved(t *testing.T) {
	var set Set
	assert.True(t, set.IsZero())
	assert.Equal(t, 1, set.Suggest([]Kit{game(), game(), {Name: "Empty"}, {Guides: []string{"a.md"}}}), "once each, and none without a name or something to go by")
	assert.Empty(t, set.Kits)
	before := set.Clone()
	require.NoError(t, set.Take("kit-1"))
	assert.Len(t, before.Suggested, 1)
	require.Len(t, set.Kits, 1)
	assert.Equal(t, Kit{ID: "kit-1", Name: "Board game", Guides: []string{"docs/games.md"}, Examples: []string{"games/pig/"}, Home: "games/<name>/", Begins: "game.json", Settles: []string{"the aim"}}, set.Kits[0])
	assert.Zero(t, set.Suggest([]Kit{game()}), "it is there")
	assert.ErrorIs(t, set.Add(game()), ErrTwice)

	changed := set.Kits[0]
	changed.Name = "Game"
	require.NoError(t, set.Change("kit-1", changed))
	require.NoError(t, set.Add(game()))
	assert.ErrorIs(t, set.Change("kit-1", game()), ErrTwice)
	require.NoError(t, set.Remove("kit-1"))
	assert.ErrorIs(t, set.Remove("kit-1"), ErrGone)
	assert.ErrorIs(t, set.Take("kit-1"), ErrGone)

	require.Equal(t, 1, set.Suggest([]Kit{{Name: "Level", Examples: []string{"a/"}}}))
	require.NoError(t, set.Refuse(set.Suggested[0].ID))
	assert.Zero(t, set.Suggest([]Kit{{Name: "level", Examples: []string{"a/"}}}), "it was turned down")
}

func TestAKitStaysInTheFolder(t *testing.T) {
	var set Set
	for _, each := range []string{"../a.md", "a/../../b.md", "/etc/passwd", `..\a.md`} {
		assert.ErrorIs(t, set.Add(Kit{Name: "A", Guides: []string{each}}), ErrOutside, each)
		assert.ErrorIs(t, set.Add(Kit{Name: "A", Guides: []string{"a.md"}, Home: each}), ErrOutside, each)
	}
	assert.ErrorIs(t, set.Add(Kit{Guides: []string{"a.md"}}), ErrNameless)
	assert.ErrorIs(t, set.Add(Kit{Name: "A", Starts: []string{"a"}}), ErrNothing)
}

func TestOnlyWhatIsThereIsSuggested(t *testing.T) {
	there := func(places ...string) func(string) bool {
		return func(place string) bool {
			for _, each := range places {
				if each == place {
					return true
				}
			}
			return false
		}
	}
	found, ok := game().Found(there("games/pig/"))
	assert.True(t, ok)
	assert.Empty(t, found.Guides)
	assert.Empty(t, found.Home, "its folder isn't there")
	found, ok = game().Found(there("docs/games.md", "games/"))
	assert.True(t, ok)
	assert.Equal(t, "games/<name>/", found.Home)
	_, ok = game().Found(there("games/"))
	assert.False(t, ok)
	assert.Equal(t, "", Kit{Home: "<name>/"}.Within())
	assert.Equal(t, "levels/", Kit{Home: "levels/level-<name>/"}.Within())
	assert.Equal(t, "levels/", Kit{Home: "levels/"}.Within())
}

func TestWhatAFileIsToAKit(t *testing.T) {
	kit := Kit{Guides: []string{"docs/games.md"}, Examples: []string{"old/pig/"}, Starts: []string{"templates/dice"}, Home: "games/<name>/"}
	for file, says := range map[string][2]bool{
		"docs/games.md": {true, false}, "docs/games.md.old": {false, false}, "old/pig/game.json": {false, true}, "old/pigs/game.json": {false, false},
		"templates/dice/a.json": {false, true}, "games/new/game.json": {false, true}, "main.go": {false, false},
	} {
		guide, example := kit.Shows(file)
		assert.Equal(t, says, [2]bool{guide, example}, file)
	}
	_, example := Kit{Home: "<name>/"}.Shows("main.go")
	assert.False(t, example, "all of the folder shows nothing")
	set := Set{Kits: []Kit{{ID: "kit-1"}}}
	assert.NotNil(t, set.Find("kit-1"))
	assert.Nil(t, set.Find(""))
}
