package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Plan 3b-1b Task 10 addendum B (owner 2026-12-14, "B please"): every wake
// gets a seated mob up, once, after the wake's own lines; a mob asleep on
// the floor stays down, and a player woken any way but wake or stand stays
// where they are.

const marnStandsUp = "Marn stands up."

// seatedMarn is shopScene with Marn a real instance (as a spawn makes one:
// IsMob and MobInstanceId set, so mobs.OnSleeperWoken finds him) in want,
// Sitting or Prone, asleep.
func seatedMarn(t *testing.T, want position.State) (*rooms.Room, *mobs.Mob, *users.UserRecord) {
	t.Helper()
	shop, marn, kesh := shopScene(t)
	marn.Character.IsMob = true
	marn.Character.MobInstanceId = marn.InstanceId
	marn.Character.Health = 10
	seatOrFloor(t, &marn.Character.Position, want)
	events.DrainQueuedMessagesForTest(kesh.UserId)
	return shop, marn, kesh
}

// standLines counts the stand lines in what kesh read, and checks that each
// comes after the first line naming the wake (wakeWord), when there is one.
func standLines(t *testing.T, told, wakeWord string) int {
	t.Helper()
	told = aimTagPattern.ReplaceAllString(told, ``)
	n := strings.Count(told, marnStandsUp)
	if n > 0 && wakeWord != `` {
		w := strings.Index(told, wakeWord)
		require.GreaterOrEqual(t, w, 0, "the wake line %q is missing: %q", wakeWord, told)
		require.Less(t, w, strings.Index(told, marnStandsUp), "the wake line comes first: %q", told)
	}
	return n
}

func TestEveryWakeStandsASeatedMob(t *testing.T) {
	for _, tc := range []struct {
		name, wakeWord string
		wake           func(shop *rooms.Room, marn *mobs.Mob, kesh *users.UserRecord)
	}{
		{"wake marn", "You wake", func(shop *rooms.Room, _ *mobs.Mob, kesh *users.UserRecord) {
			_, _ = Wake(`marn`, kesh, shop, 0)
		}},
		{"a customer walks in", "wakes as you come in", func(shop *rooms.Room, _ *mobs.Mob, kesh *users.UserRecord) {
			wakeKeepersOnEntry(shop, kesh)
		}},
		// The shouter reads no line of their own from actions.Shout; the
		// room's shout line goes out before wakeSleepers runs.
		{"a shout", "", func(_ *rooms.Room, _ *mobs.Mob, kesh *users.UserRecord) {
			actions.Shout(actions.NewUserActorInRoom(kesh, rooms.LoadRoom(kesh.Character.RoomId)), "hello")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shop, marn, kesh := seatedMarn(t, position.Sitting)
			tc.wake(shop, marn, kesh)
			told := hoodTestText(kesh.UserId)
			require.False(t, marn.Character.HasConditionFlag(conditions.Sleeping), "woken")
			require.True(t, marn.Character.IsStanding(), "seated, the woken mob gets up: %q", told)
			require.Equal(t, 1, standLines(t, told, tc.wakeWord), "one stand line: %q", told)

			shop, marn, kesh = seatedMarn(t, position.Prone)
			tc.wake(shop, marn, kesh)
			told = hoodTestText(kesh.UserId)
			require.True(t, marn.Character.IsProne(), "on the floor, the woken mob stays down")
			require.Zero(t, standLines(t, told, ``), "no stand line: %q", told)
		})
	}
}

// The shouter reads their own "You shout" before the woken mob stands up
// (review of addendum B): the typed command, the shouter as reader.
func TestShoutCommand_SelfLineBeforeTheStand(t *testing.T) {
	shop, marn, kesh := seatedMarn(t, position.Sitting)
	_, err := Shout(`hello`, kesh, shop, 0)
	require.NoError(t, err)
	told := aimTagPattern.ReplaceAllString(hoodTestText(kesh.UserId), ``)
	require.True(t, marn.Character.IsStanding(), "the shout got Marn up")
	require.Equal(t, 1, strings.Count(told, `You shout, "HELLO"`), "one self line: %q", told)
	require.Equal(t, 1, standLines(t, told, `You shout`), "one stand line, after the self line: %q", told)
}

// A player woken by a shout stays seated: only wake and stand get a player up.
func TestShoutLeavesASeatedPlayerSeated(t *testing.T) {
	shop, _, kesh := shopScene(t)
	ilsa := users.NewTestUser(9853, "ilsa", "Ilsa", 99853)
	ilsa.Character.RoomId = shop.RoomId
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{9852: kesh, 9853: ilsa}))
	shop.AddPlayer(9853)
	seatOrFloor(t, &ilsa.Character.Position, position.Sitting)
	require.True(t, ilsa.Character.Conditions.AddCondition(shopWakeSleepId, true), "premise: Ilsa asleep")
	actions.Shout(actions.NewUserActorInRoom(kesh, shop), "hello")
	require.False(t, ilsa.Character.HasConditionFlag(conditions.Sleeping), "the shout woke her")
	require.True(t, ilsa.Character.IsSitting(), "and left her seated")
	events.DrainQueuedMessagesForTest(9853)
}
