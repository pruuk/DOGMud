package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)

// File: feature_named_by_test.go
//
// Touch slice 3n Task 4: the unknown-verb nudge names the feature look
// reaches (BAR round 8: look, search and read disagreed in room 4161). A
// found hidden noun named in full beats a word of a visible noun.
func TestFeatureNamedBy_FollowsLook(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	room := &rooms.Room{
		RoomId:      997161,
		Nouns:       map[string]string{"root tangle": "a", "loose stone wall": "b"},
		HiddenNouns: map[string]rooms.HiddenNoun{"root-gap": {Description: "c"}, "loose stone": {Description: "d"}},
	}
	// A fresh map: AddDiscovery writes into the one it finds.
	oldFound := user.Character.Discoveries
	user.Character.Discoveries = nil
	t.Cleanup(func() { user.Character.Discoveries = oldFound })

	require.Equal(t, "", featureNamedBy(user, room, "root-gap"), "before the find: strict, and gap is no word of root tangle")
	require.Equal(t, "loose stone wall", featureNamedBy(user, room, "loose stone"), "before the find")

	user.Character.AddDiscovery(room.RoomId, "root-gap")
	user.Character.AddDiscovery(room.RoomId, "loose stone")
	require.Equal(t, "root-gap", featureNamedBy(user, room, "root-gap"))
	require.Equal(t, "loose stone", featureNamedBy(user, room, "loose stone"))
	require.Equal(t, "", featureNamedBy(user, room, "i found the loose stone"), "a sentence names nothing")
}
