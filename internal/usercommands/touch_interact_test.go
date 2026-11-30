package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/dialogue"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// interactCtx is user's deck context in room on the upright phone.
func interactCtx(user *users.UserRecord, room *rooms.Room) *buttons.Context {
	return &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
}

// interactItems is the Interact level at path, by item key.
func interactItems(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...string) map[string]buttons.Item {
	t.Helper()
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: path})
	require.True(t, ok, "the level at %v builds", path)
	out := map[string]buttons.Item{}
	for _, it := range lf.Items {
		out[it.Key] = it
	}
	return out
}

// keysOf lists a level's keys in its order.
func keysOf(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...string) []string {
	t.Helper()
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: path})
	require.True(t, ok)
	keys := []string{}
	for _, it := range lf.Items {
		keys = append(keys, it.Key)
	}
	return keys
}

// fight puts user in a fight with the Skeleton (mob 100).
func fight(t *testing.T, user *users.UserRecord) {
	t.Helper()
	require.NoError(t, user.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 100}}, state.TransitionReason{}))
	t.Cleanup(func() { user.Character.CombatPhase = combatphase.NewMachine() })
	require.True(t, user.Character.IsInCombat(), "premise: fighting")
}

// talkative gives each mob instance a dialogue file, keyed by its own
// template id and zone as dialogue.Load keys it (seedAllRegistries'
// Skeleton 100 has no Zone; addSkeleton's have "TestZone").
func talkative(t *testing.T, ids ...int) {
	t.Helper()
	for _, id := range ids {
		m := mobs.GetInstance(id)
		require.NotNil(t, m, "mob %d", id)
		t.Cleanup(dialogue.InstallForTest(&dialogue.DialogueFile{MobId: int(m.MobId), Zone: m.Zone}))
	}
}

// 7.1: in the NPC room the level offers Look (tap the room, long press what
// is here), Talk and Consider acting at once on the one creature, and
// Search, in the spec's order.
func TestInteract_TheNpcRoom(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	talkative(t, 100)
	// Empty hands, so Give (Task 8) stays out of this room's list.
	origItems := user.Character.Items
	user.Character.Items = nil
	t.Cleanup(func() { user.Character.Items = origItems })
	require.Equal(t, []string{"look", "talk", "consider", "search"}, keysOf(t, user, room))
	it := interactItems(t, user, room)
	require.Equal(t, "look", it["look"].Line)
	require.Equal(t, "look", it["look"].LongSub, "the long press opens what is here")
	require.Equal(t, "Look at the room", it["look"].Aria)
	require.Equal(t, "talk #100", it["talk"].Line, "one creature: Talk acts at once")
	require.Equal(t, "#100", it["talk"].Ref)
	require.Equal(t, messaging.SightFull, it["talk"].Need, "Talk needs the name (B10)")
	require.Equal(t, "consider #100", it["consider"].Line)
	require.Equal(t, messaging.SightShapes, it["consider"].Need)
	require.Equal(t, "search", it["search"].Line)

	here := interactItems(t, user, room, "look")
	require.Equal(t, "look #100", here["#100"].Line)
	require.Equal(t, "look @2", here["@2"].Line, "Bobrick")
}

// Blind review round 2: Look's corner mark promises a level, so Look has no
// long press when nothing is listed (a blinded player sees nothing here);
// its tap still looks at the room, and the long level does not apply.
func TestInteract_LookHasNoLongPressWhenNothingIsListed(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	require.NotEmpty(t, interactItems(t, user, room)["look"].LongSub, "premise: lit, the Skeleton and Bobrick are listed")
	blindForSpeechTest(t, user)
	look := interactItems(t, user, room)["look"]
	require.Equal(t, "look", look.Line)
	require.Empty(t, look.LongSub, "nothing listed: no long press, no corner mark")
	_, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"look"}})
	require.False(t, ok, "the long level does not apply")
}

// Review I2: Talk shows only for an NPC with something to say, by the rule
// the talk marker and talk itself read (conversation.TopicsFor): a dialogue
// file and not charmed. A mob with no file, or a charmed one, gets no Talk.
func TestInteract_TalkOnlyForAnNpcWithTopics(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	_, ok := interactItems(t, user, room)["talk"]
	require.False(t, ok, "no dialogue file: no Talk")
	talkative(t, 100)
	_, ok = interactItems(t, user, room)["talk"]
	require.True(t, ok, "premise: with a file, Talk")
	skel := mobs.GetInstance(100)
	skel.Character.Charm(user.UserId, 10, ``)
	t.Cleanup(func() { skel.Character.Charmed = nil })
	_, ok = interactItems(t, user, room)["talk"]
	require.False(t, ok, "charmed: no Talk, as the marker shows none")
}

// D24: a fight keeps Look, Consider and Search and hides Talk.
func TestInteract_AFightHidesTalk(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	talkative(t, 100)
	fight(t, user)
	require.Equal(t, []string{"look", "consider", "search"}, keysOf(t, user, room))
	_, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"talk"}})
	require.False(t, ok, "Talk's level does not apply in a fight")
}

// 7.1: two creatures open a pick level, each named as look names it (D19).
func TestInteract_TwoCreaturesOpenAPickLevel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	addSkeleton(t, room, 101)
	talkative(t, 100, 101)
	it := interactItems(t, user, room)
	require.True(t, it["talk"].Opens)
	require.Equal(t, "talk", it["talk"].Sub)
	pick := interactItems(t, user, room, "talk")
	require.Equal(t, "Skeleton #1", pick["#100"].Label)
	require.Equal(t, "Skeleton #2", pick["#101"].Label)
	require.Equal(t, "talk #101", pick["#101"].Line)
	require.Equal(t, "Talk to Skeleton #2", pick["#101"].Aria)
}

// The face is the same in every state that shows Interact, and reads
// nothing per round.
func TestInteract_TheFaceOpensTheLevel(t *testing.T) {
	face, ok := interactProvider{}.Face(nil)
	require.True(t, ok)
	require.Equal(t, buttons.Face{Label: "Interact", Opens: true}, face)
	_, pressable := interactProvider{}.Line(nil, false)
	require.False(t, pressable, "Interact only opens")
}

// addSkeleton puts another Skeleton (template 1) in room as instance id.
func addSkeleton(t *testing.T, room *rooms.Room, id int) {
	t.Helper()
	m := &mobs.Mob{MobId: 1, InstanceId: id, HomeRoomId: room.RoomId, Zone: "TestZone"}
	m.Character.Name = "Skeleton"
	m.Character.RoomId = room.RoomId
	mobs.SetInstanceForTest(id, m)
	room.AddMob(id)
	t.Cleanup(func() { room.RemoveMob(id); mobs.SetInstanceForTest(id, nil) })
}
