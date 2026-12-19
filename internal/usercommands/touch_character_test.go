package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// withLeaderboardCommand registers `leaderboard` as the leaderboards module
// does at boot (modules/leaderboards: allowed when downed, not in a fight);
// plugins never load in a test binary.
func withLeaderboardCommand(t *testing.T) {
	t.Helper()
	orig, had := userCommands[`leaderboard`]
	t.Cleanup(func() {
		if had {
			userCommands[`leaderboard`] = orig
			return
		}
		delete(userCommands, `leaderboard`)
	})
	userCommands[`leaderboard`] = CommandAccess{
		Func:              func(string, *users.UserRecord, *rooms.Room, events.EventFlag) (bool, error) { return true, nil },
		AllowedWhenDowned: true,
	}
}

// Plan 3b-2a: More > Character runs the player's own screens, one tap each,
// each label whole in the narrowest cell.
func TestCharacter_EachScreenIsOneTap(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	withLeaderboardCommand(t)
	user, room := getTestUserAndRoom(t)
	got := map[string]string{}
	labels := []string{}
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupCharacter) {
		require.False(t, it.Opens, it.Label)
		require.NotEmpty(t, it.Aria, it.Label)
		require.NotContains(t, buttons.ShortLabel(it.Label, buttons.NarrowestCellChars), buttons.LabelEllipsis, it.Label)
		got[it.Label] = it.Line
		labels = append(labels, it.Label)
	}
	require.Equal(t, []string{"Status", "Skills", "Cooldowns", "Mutations", "Kill stats", "Bounties", "Leaderboard"}, labels)
	require.Equal(t, map[string]string{
		"Status": "status", "Skills": "skills", "Cooldowns": "cooldowns", "Mutations": "mutations",
		"Kill stats": "killstats", "Bounties": "bounty list", "Leaderboard": "leaderboard",
	}, got)
}

// Leaderboard shows only where `leaderboard` would run: not in a fight, as
// typed, and not with its module off. A sleeper keeps every screen.
func TestCharacter_LeaderboardFollowsItsCommand(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	require.NotContains(t, moreKeys(t, user, room, buttons.GroupCharacter), "leaderboard", "the module is off")

	withLeaderboardCommand(t)
	in := func(state string) []string {
		out := []string{}
		ctx := &buttons.Context{User: user, Room: room, State: state, Deck: uprightDeck}
		for _, it := range moreLevel(t, ctx, buttons.GroupCharacter) {
			out = append(out, it.Key)
		}
		return out
	}
	require.Len(t, in(buttons.StateFree), 7)
	require.Equal(t, []string{"status", "skills", "cooldowns", "mutations", "killstats", "bounties"}, in(buttons.StateCombat))
	require.Len(t, in(buttons.StateAsleep), 7)
}
