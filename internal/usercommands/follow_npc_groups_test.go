package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/mobcommands"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// An exit may share its name with a mob command: Thornwall's `portal`
// (468 to 5215). A mob sent the bare word ran its own `portal` command and
// stayed behind.
func TestFollowEngine_AMobFollowsThroughAnExitNamedLikeACommand(t *testing.T) {
	alice, _, _ := followEngineScene(t)
	r1 := rooms.LoadRoom(1)
	r1.Exits["portal"] = exit.RoomExit{RoomId: 3}
	m := mobs.GetInstance(100)
	m.Character.Charmed = characters.NewCharm(1, -1, "")
	m.Character.RoomId = 1
	r1.AddMob(100)
	events.DrainAllQueuedEventsForTest()

	_, err := TryCommand("go", "portal", alice.UserId, events.CmdTyped)
	require.NoError(t, err)
	pump(t)
	require.Equal(t, 3, alice.Character.RoomId, "fixture: the leader took the portal exit")
	require.Equal(t, 3, m.Character.RoomId, "the helper walked through it too")
}

// groupMob seeds a rested mob in room 1 of followEngineScene.
func groupMob(t *testing.T, id int, name string) *mobs.Mob {
	t.Helper()
	m := &mobs.Mob{MobId: 1, InstanceId: id, HomeRoomId: 1, MaxWander: -1, Character: characters.Character{
		Name: name, RoomId: 1, Zone: "TestZone", Health: 50, Conditions: conditions.New(), Cooldowns: map[string]int{},
	}}
	m.Character.HealthMax.Value = 50
	m.Character.StaminaMax.Value = 50
	m.Character.Stamina = 50
	mobs.SetInstanceForTest(id, m)
	t.Cleanup(func() { mobs.SetInstanceForTest(id, nil) })
	rooms.LoadRoom(1).AddMob(id)
	return m
}

// npcParty forms an NPC party led by leader.
func npcParty(t *testing.T, leader *mobs.Mob, members ...*mobs.Mob) {
	t.Helper()
	p := parties.NewByActor(&actions.MobActor{Mob: leader})
	require.NotNil(t, p)
	t.Cleanup(func() { p.Dissolve("test") })
	for _, m := range members {
		require.True(t, p.AddActor(&actions.MobActor{Mob: m}))
	}
}

// watchNextDoor stands u in room 2, to read who arrives.
func watchNextDoor(u *users.UserRecord) {
	rooms.LoadRoom(1).RemovePlayer(u.UserId)
	u.Character.RoomId = 2
	rooms.LoadRoom(2).AddPlayer(u.UserId)
}

// groupPathStep is one path step, back south out of room 2.
type groupPathStep struct{}

func (groupPathStep) ExitName() string { return "south" }
func (groupPathStep) RoomId() int      { return 1 }
func (groupPathStep) Waypoint() bool   { return true }

func mobTypes(t *testing.T, m *mobs.Mob, cmd, rest string) {
	t.Helper()
	_, err := mobcommands.TryCommand(cmd, rest, m.InstanceId)
	require.NoError(t, err)
}

// Spec 4.2 F4: an NPC party leader's walk steps its idle members once, by
// the engine alone, and a member in a fight stays.
func TestFollowEngine_AnNPCPartyWalksOneRoomOn(t *testing.T) {
	_, bob, _ := followEngineScene(t)
	watchNextDoor(bob)
	leader, guard, fighter := groupMob(t, 110, "Ketil"), groupMob(t, 111, "Marta"), groupMob(t, 112, "Lars")
	npcParty(t, leader, guard, fighter)
	helperFights(t, fighter)
	events.DrainAllQueuedEventsForTest()

	mobTypes(t, leader, "north", "")
	require.Empty(t, queuedInputsFor(111), "nothing steps a member inside the leader's move")
	runRoomChanges()
	require.Equal(t, []string{"go north"}, queuedInputsFor(111), "one step, from the engine")
	require.Empty(t, queuedInputsFor(112), "a fighting member is not stepped")
	told := pump(t)
	require.Equal(t, 2, leader.Character.RoomId)
	require.Equal(t, 2, guard.Character.RoomId, "the member ends one room on")
	require.Equal(t, 1, fighter.Character.RoomId, "the fighting member stays")
	require.False(t, follow.HasPendingStepForTest(follow.Who{MobInstanceId: 111}))
	require.False(t, follow.HasCatchUpForTest(follow.Who{MobInstanceId: 112}), "no catch-up behind a mob leader")
	require.Equal(t, 1, strings.Count(told[1], `Marta</ansi> leaves`), "one leave line: %q", told[1])
	require.Equal(t, 1, strings.Count(told[2], `Marta</ansi> enters`), "one arrive line: %q", told[2])
}

// A member met on its way back to its leader drops that route when it is
// stepped along, or the path walker would turn it round. A route of its own
// (a patrol, a help call) is kept.
func TestFollowEngine_AStepDropsAPartyMembersRouteToItsLeader(t *testing.T) {
	for _, foundOnly := range []bool{true, false} {
		followEngineScene(t)
		leader, guard := groupMob(t, 110, "Ketil"), groupMob(t, 111, "Marta")
		npcParty(t, leader, guard)
		guard.Path.SetPath([]mobs.PathRoom{groupPathStep{}}, foundOnly)
		events.DrainAllQueuedEventsForTest()

		mobTypes(t, leader, "north", "")
		pump(t)
		require.Equal(t, 2, guard.Character.RoomId, "fixture: the member walked along")
		want := 1
		if foundOnly {
			want = 0
		}
		require.Equal(t, want, guard.Path.Len(), "foundOnly=%v", foundOnly)
		parties.GetByMobInstanceId(110).Dissolve("test") // the next pass forms its own
	}
}

// Owner answer 1: no one is pulled along by a flee.
func TestFollowEngine_AnNPCPartyDoesNotFollowAFlee(t *testing.T) {
	followEngineScene(t)
	leader, guard := groupMob(t, 110, "Soren"), groupMob(t, 111, "Bandit")
	npcParty(t, leader, guard)
	events.DrainAllQueuedEventsForTest()

	actions.RelocateMob(leader, rooms.LoadRoom(1), "north", rooms.LoadRoom(2), false, events.CauseFlee)
	pump(t)
	require.Equal(t, 2, leader.Character.RoomId, "fixture: the leader fled")
	require.Equal(t, 1, guard.Character.RoomId, "the member stays")
}

// Spec 4.2 F4: a mob leader's `go <roomId>` to a room no exit reaches moves
// neither its party member nor its `follow` follower.
func TestFollowEngine_AMobLeadersGoToAFarRoomStepsNoGroup(t *testing.T) {
	followEngineScene(t)
	leader, guard, pup := groupMob(t, 110, "Ketil"), groupMob(t, 111, "Marta"), groupMob(t, 112, "Pup")
	npcParty(t, leader, guard)
	follow.StartFollowForTest(follow.Who{MobInstanceId: 110}, follow.Who{MobInstanceId: 112})
	require.Empty(t, rooms.LoadRoom(1).FindExitTo(3), "fixture: no exit from room 1 reaches room 3")
	events.DrainAllQueuedEventsForTest()

	mobTypes(t, leader, "go", "3")
	pump(t)
	require.Equal(t, 3, leader.Character.RoomId, "the leader ran off to room 3")
	require.Equal(t, 1, guard.Character.RoomId)
	require.Equal(t, 1, pup.Character.RoomId)
}
