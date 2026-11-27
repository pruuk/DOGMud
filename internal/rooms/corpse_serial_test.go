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
	require.Equal(t, ``, Corpse{}.ShorthandId(), "an unnumbered corpse has no id form")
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
func TestFindCorpseIndex_TheIdFormIsOnlyThisRoomsAndNeverAName(t *testing.T) {
	here, there := &Room{RoomId: 9003}, &Room{RoomId: 9004}
	here.AddCorpse(skeletonCorpse())
	there.AddCorpse(skeletonCorpse())
	require.Equal(t, -1, here.FindCorpseIndex(there.Corpses[0].ShorthandId(), nil))
	for _, bad := range []string{"corpse!", "corpse!0", "corpse!x", "corpse!-3", "corpse!1.5"} {
		require.Equal(t, -1, here.FindCorpseIndex(bad, nil), bad)
	}
	ref := here.Corpses[0].ShorthandId()
	here.Corpses[0].Prunable = true
	require.Equal(t, -1, here.FindCorpseIndex(ref, nil))
}
