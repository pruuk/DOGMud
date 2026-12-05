package guards

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/stretchr/testify/require"
)

// Guard 3 (spec section 11, data lists; plan 3e task 15): the lists the
// touch deck builds from data hold together. Craft lists a recipe at the
// station a room carries (rooms.Room.Station, actions.StationSatisfied), so
// a recipe whose station no room carries could never be crafted from the
// deck (V39). Cast groups a player's spells by their first school under the
// five school buttons (decision M1), so a spell naming any other school
// would sit under no button. The combat half is
// touch_combat_move_order_guard_test.go. Each player spell's button word is
// held by spell_button_words_guard_test.go and its icon by
// spell_art_guard_test.go; this file does not repeat them.

// deckSchools are the five spell schools Cast lists, as the deck's own list
// (usercommands castSchools) names them.
var deckSchools = []string{spells.SchoolElemental, spells.SchoolEnhancement, spells.SchoolManifestation,
	spells.SchoolMental, spells.SchoolVital}

// recipeStationProblems names each recipe whose station no room carries,
// and each recipe with no station (every shipped recipe names its
// discipline's one, V39), in a stable order.
func recipeStationProblems(recipes map[string]*crafting.RecipeSpec, carried map[string]bool) []string {
	var out []string
	for _, id := range slices.Sorted(maps.Keys(recipes)) {
		r := recipes[id]
		switch {
		case r.Station == ``:
			out = append(out, fmt.Sprintf(`recipe %s names no station`, id))
		case !carried[r.Station]:
			out = append(out, fmt.Sprintf(`recipe %s needs station %q, which no room carries`, id, r.Station))
		}
	}
	return out
}

// spellSchoolProblems names each player spell (not MobOnly) with no school
// or a school outside the five the deck lists, in a stable order.
func spellSchoolProblems(all map[string]*spells.SpellData) []string {
	var out []string
	for _, id := range slices.Sorted(maps.Keys(all)) {
		s := all[id]
		if s.MobOnly {
			continue
		}
		if len(s.Schools) == 0 {
			out = append(out, fmt.Sprintf(`spell %s names no school`, id))
			continue
		}
		for _, sc := range s.Schools {
			if !slices.Contains(deckSchools, sc) {
				out = append(out, fmt.Sprintf(`spell %s names school %q, not one of the five`, id, sc))
			}
		}
	}
	return out
}

// shippedStations is every station some shipped room carries, with the
// count of rooms that carry one, so an empty load cannot pass.
func shippedStations(t *testing.T) (map[string]bool, int) {
	t.Helper()
	loadWorldRooms(t)
	ids := rooms.GetAllRoomIds()
	require.Greater(t, len(ids), 1000, "the walk is not seeing the world")
	carried, n := map[string]bool{}, 0
	for _, id := range ids {
		r := rooms.LoadRoom(id)
		require.NotNil(t, r, "room %d", id)
		if r.Station != `` {
			carried[r.Station] = true
			n++
		}
	}
	return carried, n
}

// Guard 3: every shipped recipe's station is carried by at least one
// shipped room.
func TestTouchDataLists_EveryRecipeStationIsInSomeRoom(t *testing.T) {
	carried, n := shippedStations(t)
	require.Greater(t, n, 20, "only %d rooms carry a station: the reader is not seeing them", n)
	recipes := loadShippedRecipes(t)
	require.Greater(t, len(recipes), 50, "the reader is not seeing the recipes")
	require.Empty(t, recipeStationProblems(recipes, carried))
}

// Guard 3: every player spell's school is one of the five Cast lists.
func TestTouchDataLists_EveryPlayerSpellHasADeckSchool(t *testing.T) {
	all := shippedSpells(t)
	require.Greater(t, len(all), 50, "the reader is not seeing the spells")
	require.Empty(t, spellSchoolProblems(all))
}

// Guard 3 can fail: a station no room carries, a recipe with none, a spell
// with no school and one with a sixth are each named; a mob-only spell is
// not a player's.
func TestTouchDataLists_CanFail(t *testing.T) {
	require.Equal(t, []string{
		`recipe a names no station`,
		`recipe b needs station "kiln", which no room carries`,
	}, recipeStationProblems(map[string]*crafting.RecipeSpec{
		"a": {}, "b": {Station: "kiln"}, "c": {Station: "forge"}},
		map[string]bool{"forge": true}))
	require.Equal(t, []string{
		`spell a names no school`,
		`spell b names school "necromancy", not one of the five`,
	}, spellSchoolProblems(map[string]*spells.SpellData{
		"a": {}, "b": {Schools: []string{"necromancy"}}, "c": {Schools: []string{spells.SchoolVital}},
		"d": {MobOnly: true}}))
}
