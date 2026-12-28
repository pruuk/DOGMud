package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Spec: wake <name> wakes a sleeping NPC in the room.
func TestWakeByNameWakesTheSleeper(t *testing.T) {
	shop, marn, kesh := shopScene(t)
	_, err := Wake(`marn`, kesh, shop, 0)
	require.NoError(t, err)
	require.False(t, marn.Character.HasConditionFlag(conditions.Sleeping))
}

// Bare wake never touches anyone else: Marn sleeps on.
func TestBareWakeIsHarmless(t *testing.T) {
	shop, marn, kesh := shopScene(t)
	_, err := Wake(``, kesh, shop, 0)
	require.NoError(t, err)
	require.True(t, marn.Character.HasConditionFlag(conditions.Sleeping))
}

// A name that matches nobody in the room changes nothing.
func TestWakeUnknownNameChangesNothing(t *testing.T) {
	shop, marn, kesh := shopScene(t)
	_, err := Wake(`nobody`, kesh, shop, 0)
	require.NoError(t, err)
	require.True(t, marn.Character.HasConditionFlag(conditions.Sleeping))
}

// seatOrFloor gives c a position machine in want: Sitting or Prone.
func seatOrFloor(t *testing.T, m **position.Machine, want position.State) {
	t.Helper()
	*m = position.NewMachine()
	r := state.TransitionReason{Trigger: "test"}
	switch want {
	case position.Sitting:
		require.NoError(t, (*m).TransitionToSitting(r))
	case position.Prone:
		require.NoError(t, (*m).TransitionToProne(position.ProneData{}, r))
	}
}

// Waking someone by name gets a sitter up, free (owner 2026-12-14); a body
// asleep on the floor stays down, as standing from there costs stamina that
// is theirs to spend.
func TestWakeByName_SitterStandsTheFloorStaysDown(t *testing.T) {
	shop, marn, kesh := seatedMarn(t, position.Sitting)
	_, _ = Wake(`marn`, kesh, shop, 0)
	require.False(t, marn.Character.HasConditionFlag(conditions.Sleeping))
	require.True(t, marn.Character.IsStanding(), "a mob woken seated gets up")

	shop, marn, kesh = seatedMarn(t, position.Prone)
	_, _ = Wake(`marn`, kesh, shop, 0)
	require.False(t, marn.Character.HasConditionFlag(conditions.Sleeping))
	require.True(t, marn.Character.IsProne(), "a mob woken on the floor stays down")

	shop, _, kesh = shopScene(t)
	ilsa := users.NewTestUser(9853, "ilsa", "Ilsa", 99853)
	ilsa.Character.RoomId = shop.RoomId
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{9852: kesh, 9853: ilsa}))
	shop.AddPlayer(9853)
	for _, want := range []position.State{position.Sitting, position.Prone} {
		seatOrFloor(t, &ilsa.Character.Position, want)
		require.True(t, ilsa.Character.Conditions.AddCondition(shopWakeSleepId, true), "premise: Ilsa asleep")
		_, _ = Wake(`ilsa`, kesh, shop, 0)
		require.False(t, ilsa.Character.HasConditionFlag(conditions.Sleeping), "%v: woken", want)
		if want == position.Sitting {
			require.True(t, ilsa.Character.IsStanding(), "a player woken seated gets up")
		} else {
			require.True(t, ilsa.Character.IsProne(), "a player woken on the floor stays down")
		}
	}
	events.DrainQueuedMessagesForTest(9853)
}

// Bare wake runs stand (owner 2026-12-14): a sleeper sitting is woken and
// stands free; awake on the floor, wake stands them as stand does.
func TestBareWake_GetsYouUp(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, room := getTestUserAndRoom(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })

	seatOrFloor(t, &c.Position, position.Sitting)
	fallAsleep(t, user)
	_, _ = Wake(``, user, room, 0)
	require.False(t, c.HasConditionFlag(conditions.Sleeping), "woken")
	require.True(t, c.IsStanding(), "from sitting, standing")

	seatOrFloor(t, &c.Position, position.Prone)
	c.Stamina = c.EffectivePoolMax(characters.PoolStamina)
	_, _ = Wake(``, user, room, 0)
	require.True(t, c.IsStanding(), "from prone, standing")

	stamina := c.Stamina
	n := len(runLine(t, user, "wake"))
	require.True(t, c.IsStanding())
	require.Equal(t, stamina, c.Stamina, "awake and standing, wake costs nothing")
	require.Zero(t, n, "awake and standing, wake says nothing, as before")
}

// #1046: typing an action command (such as eat) while asleep must emit the
// wake line ("You stir and wake.") BEFORE the command's own output, and leave
// no expired Sleeping record for a later prune to duplicate.
func TestWakeOnAction_PrintsWakeBeforeEatAndPrunesCleanly(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	const sleepId = 9875
	const breadId = 9876
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		sleepId: {
			ConditionId:   sleepId,
			Name:          "Sleeping",
			RoundInterval: 1,
			TriggerCount:  100000,
			EndUserText:   "You stir and wake.",
			Flags:         []conditions.Flag{conditions.Sleeping, conditions.CancelOnAction, conditions.CancelOnDamage},
		},
	}))
	items.RegisterTestItemSpec(&items.ItemSpec{
		ItemId:     breadId,
		Name:       "Energy Bread",
		NameSimple: "bread",
		Type:       items.Food,
		Subtype:    items.Edible,
		Uses:       1,
	})
	user, _ := getTestUserAndRoom(t)
	c := user.Character
	origItems := c.Items
	t.Cleanup(func() { c.Items = origItems; c.Conditions.Discard(sleepId) })
	c.Items = []items.Item{items.New(breadId)}
	require.True(t, c.Conditions.AddCondition(sleepId, false), "premise: asleep")

	lines := runLine(t, user, "eat bread")
	joined := strings.Join(lines, "\n")
	wakeIdx := strings.Index(joined, "You stir and wake.")
	eatIdx := strings.Index(joined, "You eat the")
	require.GreaterOrEqual(t, wakeIdx, 0, "wake line must appear: %q", joined)
	require.GreaterOrEqual(t, eatIdx, 0, "eat line must appear: %q", joined)
	require.Less(t, wakeIdx, eatIdx, "wake line must precede eat line: %q", joined)
	require.False(t, c.HasConditionFlag(conditions.Sleeping), "no longer asleep")
	require.Empty(t, c.Conditions.Prune(), "sleeping record discarded synchronously, not left for next-turn prune")
}
