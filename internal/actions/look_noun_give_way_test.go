package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// File: look_noun_give_way_test.go
//
// Touch slice 3n Task 4 (owner 2026-12-07, "Same rule as items"): a
// creature or player matched only by part of its name gives way to a room
// noun named in full; its name typed exactly, or a word no noun names in
// full, still resolves it. The noun is reached later in look's chain, so
// ResolveLook only has to let it through.

func TestResolveLook_ACreatureMatchedInPartGivesWay(t *testing.T) {
	t.Cleanup(keywords.SeedKeywordsForTest())
	s := newGateScene(t, gateLit)
	s.mob.Character.Name = "Neva the barmaid"
	s.room.Nouns = map[string]string{"bar": "A long oak bar."}
	me := s.actor("player")

	assert.NotEqual(t, LookCreature, ResolveLook(me, "bar").Kind, "look bar resolved the barmaid ahead of the bar")
	for _, typed := range []string{"neva the barmaid", "neva"} {
		res := ResolveLook(me, typed)
		require.Equal(t, LookCreature, res.Kind, typed)
		assert.False(t, res.Target.IsPlayer(), typed)
	}
	// The mob look follows the same rule: it calls ResolveLook too.
	s.user.Character.Name = "Bar Patron"
	assert.NotEqual(t, LookCreature, ResolveLook(s.actor("mob"), "bar").Kind, "a mob looker")
}

// A creature named exactly still wins over a noun of the same name: a mob
// named "Well" in a room with the noun "well" (the spec's own example).
func TestResolveLook_ACreatureNamedExactlyBeatsANounOfItsName(t *testing.T) {
	t.Cleanup(keywords.SeedKeywordsForTest())
	s := newGateScene(t, gateLit)
	s.mob.Character.Name = "Well"
	s.room.Nouns = map[string]string{"well": "A mossy well."}
	me := s.actor("player")

	res := ResolveLook(me, "well")
	require.Equal(t, LookCreature, res.Kind, "look well gave the mob named Well away to the noun")
	assert.False(t, res.Target.IsPlayer())
}

func TestResolveLook_APlayerMatchedInPartGivesWay(t *testing.T) {
	t.Cleanup(keywords.SeedKeywordsForTest())
	s := newGateScene(t, gateLit)
	const otherId = gateUserId + 100
	other := users.NewTestUser(otherId, "barnaby", "Barnaby", uint64(otherId))
	other.Character.RoomId = s.room.RoomId
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{gateUserId: s.user, otherId: other}))
	s.room.AddPlayer(otherId)
	s.room.Nouns = map[string]string{"barn": "A sagging barn."}
	me := s.actor("player")

	assert.NotEqual(t, LookCreature, ResolveLook(me, "barn").Kind, "look barn resolved Barnaby ahead of the barn")
	for _, typed := range []string{"barnaby", "barna"} {
		res := ResolveLook(me, typed)
		require.Equal(t, LookCreature, res.Kind, typed)
		assert.True(t, res.Target.IsPlayer(), typed)
		assert.Equal(t, otherId, res.Target.GetUserId(), typed)
	}
}
