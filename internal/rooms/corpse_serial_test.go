package rooms

import (
	"strconv"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/stretchr/testify/require"
)

func skeletonCorpse() Corpse {
	return Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}}
}

// D16: AddCorpse numbers each corpse once, from one counter, and the id form
// is "corpse!<serial>".
func TestAddCorpse_NumbersEachCorpseOnce(t *testing.T) {
	r := &Room{RoomId: 9001}
	r.AddCorpse(skeletonCorpse())
	r.AddCorpse(skeletonCorpse())
	a, b := r.Corpses[0], r.Corpses[1]
	require.NotZero(t, a.Serial)
	require.Greater(t, b.Serial, a.Serial)
	require.Equal(t, CorpseRefPrefix+strconv.FormatUint(a.Serial, 10), a.ShorthandId())
	require.Equal(t, ``, (&Corpse{}).ShorthandId(), "an unnumbered corpse has no id form")
}

// D16, F18: two corpses of one stem, the older removed by slice index as
// consume and the companion summon remove them. The survivor keeps its id
// through the index shift; the removed one's id names nothing. Names still
// find the newest, as before.
func TestFindCorpseIndex_TheIdFormNamesOneCorpseThroughARemoval(t *testing.T) {
	r := &Room{RoomId: 9002}
	r.AddCorpse(skeletonCorpse())
	r.AddCorpse(skeletonCorpse())
	older, newer := r.Corpses[0].ShorthandId(), r.Corpses[1].ShorthandId()
	require.Equal(t, 0, r.FindCorpseIndex(older, nil))
	require.Equal(t, 1, r.FindCorpseIndex(newer, nil))

	r.Corpses = append(r.Corpses[:0], r.Corpses[1:]...)
	require.Equal(t, 0, r.FindCorpseIndex(newer, nil), "the survivor keeps its id after the shift")
	require.Equal(t, -1, r.FindCorpseIndex(older, nil), "a removed corpse's id names nothing")
	require.Equal(t, 0, r.FindCorpseIndex("skeleton", nil), "a name still finds the newest")
}

// A serial from another room is not here; a bad or zero serial names no
// corpse and never falls through to a name match (decision A12); a corpse
// gone to dust is gone for the id form too.
//
// The viewer is below full sight (detailsCorpseRoom's, in the dark), so this
// covers the serial lookup there: a valid id form finds its corpse and the
// bad forms find nothing. It cannot catch a bad form falling through to a
// name match, since no "corpse!..." text prefix-matches the word "corpse";
// TestFindCorpseIndex_ABadIdFormNeverFallsThroughToAFullSightName is the
// fall-through test.
func TestFindCorpseIndex_TheIdFormIsOnlyThisRoomsAndNeverAName(t *testing.T) {
	here, viewer := detailsCorpseRoom(t)
	here.Corpses = nil
	here.AddCorpse(skeletonCorpse())
	there := &Room{RoomId: 9004}
	there.AddCorpse(skeletonCorpse())

	require.Equal(t, 0, here.FindCorpseIndex("corpse", viewer.Character), "precondition: the word finds the corpse")
	require.Equal(t, 0, here.FindCorpseIndex(here.Corpses[0].ShorthandId(), viewer.Character))
	require.Equal(t, -1, here.FindCorpseIndex(there.Corpses[0].ShorthandId(), viewer.Character))
	for _, bad := range []string{"corpse!", "corpse!0", "corpse!x", "corpse!-3", "corpse!1.5"} {
		require.Equal(t, -1, here.FindCorpseIndex(bad, viewer.Character), bad)
	}
	ref := here.Corpses[0].ShorthandId()
	here.Corpses[0].Prunable = true
	require.Equal(t, -1, here.FindCorpseIndex(ref, viewer.Character))
}

// Below full sight a name matches by prefix of the word "corpse", so no text
// starting "corpse!" can match there by accident. At full sight a corpse
// whose own stem is "corpse!x" would match the text "corpse!x" by name; the
// id form must still claim it first and name nothing (decision A12).
func TestFindCorpseIndex_ABadIdFormNeverFallsThroughToAFullSightName(t *testing.T) {
	r := &Room{RoomId: 9006}
	odd := Corpse{MobId: 1, Character: characters.Character{Name: "corpse!x"}}
	r.AddCorpse(odd)
	require.Equal(t, 0, r.FindCorpseIndex("corpse", nil), "precondition: this corpse answers to a name search")
	for _, bad := range []string{"corpse!x", "corpse!"} {
		require.Equal(t, -1, r.FindCorpseIndex(bad, nil), bad)
	}
}

// D16: RemoveCorpse with a numbered corpse removes that corpse, not the first
// twin sharing its mob, user, name and round.
func TestRemoveCorpse_ASerialRemovesTheSecondSameRoundTwin(t *testing.T) {
	r := &Room{RoomId: 9007}
	twin := Corpse{MobId: 1, RoundCreated: 3, Character: characters.Character{Name: "Skeleton"}}
	r.AddCorpse(twin)
	r.AddCorpse(twin)
	first, second := r.Corpses[0], r.Corpses[1]
	require.True(t, r.RemoveCorpse(second))
	require.Len(t, r.Corpses, 1)
	require.Equal(t, first.Serial, r.Corpses[0].Serial)
	require.False(t, r.RemoveCorpse(second), "a removed serial names nothing")
	// An unnumbered corpse keeps the old key.
	twin.Serial = 0
	require.True(t, r.RemoveCorpse(twin))
	require.Empty(t, r.Corpses)
}

// Serial 0 means unnumbered (a corpse built without AddCorpse). No id form
// names it, so "corpse!0" finds nothing even though a corpse has Serial 0.
func TestFindCorpseIndex_SerialZeroNamesNothing(t *testing.T) {
	r := &Room{RoomId: 9005}
	r.Corpses = []Corpse{{}}
	require.Equal(t, -1, r.FindCorpseIndex("corpse!0", nil))
}
