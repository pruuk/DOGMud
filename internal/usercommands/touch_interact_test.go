package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/conversation"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/dialogue"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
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

// interactItemsOn is Interact's action level on ctx, by item key.
func interactItemsOn(t *testing.T, ctx *buttons.Context) map[string]buttons.Item {
	t.Helper()
	lf, ok := interactProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleInteract})
	require.True(t, ok)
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

// fight puts user in a fight with the Skeleton (mob 100). Its cleanup ends
// the fight and the deck's fight record (plan 3c K19), so no later test reads
// this test's settled moves or contextual slots.
func fight(t *testing.T, user *users.UserRecord) {
	t.Helper()
	fightWith(t, user, state.ActorRef{MobInstanceId: 100})
}

// fightWith puts user in a fight aimed at target, a creature or a player.
// Its cleanup ends the fight and the deck's fight record (plan 3c K19).
func fightWith(t *testing.T, user *users.UserRecord, target state.ActorRef) {
	t.Helper()
	require.NoError(t, user.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: target}, state.TransitionReason{}))
	t.Cleanup(func() {
		user.Character.CombatPhase = combatphase.NewMachine()
		buttons.EndFight(user.UserId)
	})
	require.True(t, user.Character.IsInCombat(), "premise: fighting")
	require.Equal(t, target, user.Character.CurrentCombatTarget(), "premise: the fight's target")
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

// Spec 3b section 2 (D8): Look's long level starts with Scout (owner
// 2026-12-12: "Scout", not "Look around"), which opens Scan and Track; what
// is here follows. The level is never empty, so Look always has its long
// press. Blinded, the level is Scout alone.
func TestInteract_LookAroundOpensScanAndTrack(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	ctx := interactCtx(user, room)
	lf, ok := interactProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"look"}})
	require.True(t, ok)
	require.Equal(t, lookAroundStep, lf.Items[0].Key, "Scout first")
	require.Equal(t, "Scout", lf.Items[0].Label)
	require.Greater(t, len(lf.Items), 1, "then the Skeleton and Bobrick")
	around, ok := interactProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"look", lookAroundStep}})
	require.True(t, ok)
	require.Len(t, around.Items, 2)
	require.Equal(t, "scan", around.Items[0].Line)
	require.Equal(t, "track", around.Items[1].Line)
	for _, it := range append(around.Items, lf.Items[0]) {
		require.NotEmpty(t, it.Aria)
	}

	blindForSpeechTest(t, user)
	blind, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"look"}})
	require.True(t, ok)
	require.Len(t, blind.Items, 1)
	require.Equal(t, lookAroundStep, blind.Items[0].Key)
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

// Talk refuses a sleeper (actions.RefuseMobIfAsleep), so a sleeping NPC with
// topics gets no Talk; awake again, it does (plan 3d Task 4's talkable).
func TestInteract_TalkSkipsASleepingNpc(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	talkative(t, 100)
	_, ok := interactItems(t, user, room)["talk"]
	require.True(t, ok, "premise: awake with topics, Talk")
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		wakeSightSleepId: {ConditionId: wakeSightSleepId, Name: "Test Sleep", RoundInterval: 1, TriggerCount: 100,
			Flags: []conditions.Flag{conditions.Sleeping}}}))
	skel := mobs.GetInstance(100)
	putToSleep(t, &skel.Character)
	t.Cleanup(func() { skel.Character.RemoveCondition(wakeSightSleepId) })
	require.True(t, actions.TargetAsleep(&skel.Character), "premise: asleep")
	require.NotNil(t, conversation.TopicsFor(skel), "premise: still has topics")
	require.True(t, interactScanOf(interactCtx(user, room)).seen().Sees(`#100`, messaging.SightFull), "premise: still seen clearly")
	_, ok = interactItems(t, user, room)["talk"]
	require.False(t, ok, "asleep: no Talk")
	_, ok = interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"talk"}})
	require.False(t, ok, "asleep: no Talk level")
	skel.Character.RemoveCondition(wakeSightSleepId)
	_, ok = interactItems(t, user, room)["talk"]
	require.True(t, ok, "awake again: Talk")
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

// Owner 2026-11-30: Consider's button reads "Cons" so it fits one line,
// and a screen reader still hears the whole word, with one creature (it
// acts at once) and with two (it opens a pick).
func TestInteract_ConsiderReadsConsAndSaysConsider(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	one := interactItems(t, user, room)["consider"]
	require.Equal(t, "Cons", one.Label)
	require.Equal(t, "consider #100", one.Line, "premise: one creature acts at once")
	require.Contains(t, one.Aria, "Consider")
	addSkeleton(t, room, 101)
	two := interactItems(t, user, room)["consider"]
	require.True(t, two.Opens, "premise: two creatures open a pick")
	require.Equal(t, "Cons", two.Label)
	require.Equal(t, "Consider", two.Aria)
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

// 7.1: one floor item is taken at once; several open a stay level with All.
func TestInteract_GetTakesOneAtOnceOrPicksWithAll(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	a, b := items.New(10001), items.New(10001)
	room.AddItem(a, false)
	t.Cleanup(func() { room.RemoveItem(a, false); room.RemoveItem(b, false) })
	it := interactItems(t, user, room)
	require.Equal(t, "get "+a.ShorthandId(), it["get"].Line)
	room.AddItem(b, false)
	require.True(t, interactItems(t, user, room)["get"].Opens)
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"get"}})
	require.True(t, ok)
	require.True(t, lf.Stay, "Get's pick stays open (7.1)")
	got := interactItems(t, user, room, "get")
	require.Equal(t, "get "+b.ShorthandId(), got[b.ShorthandId()].Line)
	require.Equal(t, "get all", got["all"].Line)
}

// D1: Loot shows for a creature corpse you may loot that holds something;
// Corpse opens Assess and Salvage; a player corpse gets Assess only; in a
// fight Corpse is Assess only (D24).
func TestInteract_LootAndCorpse(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	orig := room.Corpses
	t.Cleanup(func() { room.Corpses = orig })
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 5}})
	ref := room.Corpses[len(room.Corpses)-1].ShorthandId()
	it := interactItems(t, user, room)
	require.Equal(t, "loot "+ref, it["loot"].Line)
	require.True(t, it["corpse"].Opens)
	acts := interactItems(t, user, room, "corpse")
	require.Equal(t, "assess "+ref, acts["assess"].Line)
	require.Equal(t, "salvage "+ref, acts["salvage"].Line)
	require.True(t, acts["salvage"].Dim, "Salvage dims while the corpse holds loot (B20)")

	room.Corpses[len(room.Corpses)-1].Loot = rooms.Container{}
	_, hasLoot := interactItems(t, user, room)["loot"]
	require.False(t, hasLoot, "an empty corpse has no Loot (D1)")

	room.AddCorpse(rooms.Corpse{UserId: 2, Character: characters.Character{Name: "Bobrick"}, Loot: rooms.Container{Gold: 5}})
	pc := room.Corpses[len(room.Corpses)-1].ShorthandId()
	_, hasLoot = interactItems(t, user, room)["loot"]
	require.False(t, hasLoot, "a player corpse seen clearly has no Loot, though it holds gold and no one owns it (D1)")
	acts = interactItems(t, user, room, "corpse", pc)
	require.Contains(t, acts, "assess")
	require.NotContains(t, acts, "salvage", "a player corpse: Assess only (D1)")

	fight(t, user)
	acts = interactItems(t, user, room, "corpse", ref)
	require.NotContains(t, acts, "salvage", "a fight: Assess only (D24)")
}

// P13: an unlocked container opens Look in and its contents (stay); a
// locked one has no Container row.
func TestInteract_Container(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	orig := room.Containers
	t.Cleanup(func() { room.Containers = orig })
	sword := items.New(10001)
	room.Containers = map[string]rooms.Container{"chest": {Items: []items.Item{sword}}}
	it := interactItems(t, user, room)
	require.Equal(t, "Chest", it["container"].Label)
	in := interactItems(t, user, room, "container")
	require.Equal(t, "look in chest", in["look in"].Line)
	require.Equal(t, "get "+sword.ShorthandId()+" from chest", in[sword.ShorthandId()].Line)
	require.Equal(t, "chest", in[sword.ShorthandId()].Ref, "bound to the container")
	ctx := interactCtx(user, room)
	require.True(t, in[sword.ShorthandId()].Holds(ctx), "and to the item: it is there")
	room.Containers = map[string]rooms.Container{"chest": {}}
	require.False(t, in[sword.ShorthandId()].Holds(ctx), "taken since the build: the press is stale (M9)")

	room.Containers = map[string]rooms.Container{"chest": {Lock: gamelock.Lock{Difficulty: 5}, Items: []items.Item{sword}}}
	require.NotContains(t, interactItems(t, user, room), "container", "a locked container is Open's")

	// Review M6: two containers open a pick, named in the same case as the
	// one-container row.
	room.Containers = map[string]rooms.Container{"chest": {}, "barrel": {}}
	require.Equal(t, "Containers", interactItems(t, user, room)["container"].Label)
	pick := interactItems(t, user, room, "container")
	require.Equal(t, "Chest", pick["chest"].Label)
	require.Equal(t, "Barrel", pick["barrel"].Label)
}

// An item with no spec is not there to take: typed `look in` skips it (and
// clears it, look.go), so the container's level offers no Take for it.
func TestInteract_ContainerSkipsAnInvalidItem(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	orig := room.Containers
	t.Cleanup(func() { room.Containers = orig })
	sword, ghost := items.New(10001), items.Item{ItemId: 99999999}
	require.False(t, ghost.IsValid(), "premise: no spec")
	room.Containers = map[string]rooms.Container{"chest": {Items: []items.Item{sword, ghost}}}
	in := interactItems(t, user, room, "container")
	require.Contains(t, in, sword.ShorthandId())
	require.NotContains(t, in, ghost.ShorthandId(), "an invalid item gets no Take row")
}

// P25, B14, B15: Open shows with a key, or Skullduggery 1 and lockpicks; a
// key held for one lock unlocks at once; a thief with lockpicks picks;
// Defuse needs rank 3 and a disarm kit and shows on any locked lock; each
// gate is the command's own (review M3); two-word names are quoted for
// unlock and picklock only.
func TestInteract_Open(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	orig, origItems := room.Containers, user.Character.Items
	t.Cleanup(func() { room.Containers, user.Character.Items = orig, origItems })
	user.Character.Items = nil
	room.Containers = map[string]rooms.Container{"iron chest": {Lock: gamelock.Lock{Difficulty: 5}}}
	require.NotContains(t, interactItems(t, user, room), "open", "no key, no Skullduggery: no Open (P25)")

	user.Character.SetKey("key-1-iron chest", "1")
	t.Cleanup(func() { user.Character.SetKey("key-1-iron chest", "") })
	require.True(t, interactItems(t, user, room)["open"].Group, "one lock: its menu only groups actions, so the deck shows a lone one (TestRollUp_OneLock)")
	require.Equal(t, []string{"unlock"}, keysOf(t, user, room, "open"), "one key, one lock: Unlock alone")
	require.Equal(t, `unlock "iron chest"`, interactItems(t, user, room, "open")["unlock"].Line)

	user.Character.SetSkill(string(skills.Skullduggery), 3)
	t.Cleanup(func() { user.Character.SetSkill(string(skills.Skullduggery), 0) })
	require.Equal(t, []string{"unlock"}, keysOf(t, user, room, "open"),
		"rank 3 with no lockpicks and no kit: picklock and defuse would refuse, so still only Unlock")

	picks := items.Item{ItemId: 90001, Spec: &items.ItemSpec{ItemId: 90001, Name: "lockpicks", Type: items.Lockpicks}}
	kit := items.Item{ItemId: 90002, Spec: &items.ItemSpec{ItemId: 90002, Name: "Basic Disarm Kit", Type: items.Object}}
	user.Character.Items = []items.Item{picks, kit}
	require.True(t, interactItems(t, user, room)["open"].Opens, "several actions: a level")
	acts := interactItems(t, user, room, "open")
	require.Equal(t, []string{"unlock", "picklock", "defuse"}, keysOf(t, user, room, "open"), "one lock: its actions at once")
	require.Equal(t, `unlock "iron chest"`, acts["unlock"].Line)
	require.Equal(t, `picklock "iron chest"`, acts["picklock"].Line)
	require.Equal(t, `defuse iron chest`, acts["defuse"].Line, "defuse reads the whole phrase")
	require.Equal(t, "iron chest", acts["unlock"].Ref)
	require.Equal(t, "Pick lock", acts["picklock"].Label, "the verb alone on the button (B5)")
	require.Equal(t, "Pick the lock on the iron chest", acts["picklock"].Aria)

	// Two locks: the lock first, then its actions (the Corpse pattern, B5).
	room.Containers["strongbox"] = rooms.Container{Lock: gamelock.Lock{Difficulty: 5}}
	require.Equal(t, []string{"iron chest", "strongbox"}, keysOf(t, user, room, "open"))
	pick := interactItems(t, user, room, "open")
	require.Equal(t, "Iron chest", pick["iron chest"].Label)
	require.True(t, pick["strongbox"].Opens)
	box := interactItems(t, user, room, "open", "strongbox")
	require.Equal(t, `picklock strongbox`, box["picklock"].Line)
	require.NotContains(t, box, "unlock", "the key is the iron chest's")
}

// 7.1: Give picks an item, then whom, each labelled by name with the full
// sentence in aria (B21); never in a fight.
func TestInteract_Give(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	sword := items.New(10001)
	user.Character.StoreItem(sword)
	t.Cleanup(func() { user.Character.RemoveItem(sword) })
	require.True(t, interactItems(t, user, room)["give"].Opens)
	what := interactItems(t, user, room, "give")
	key, ref := pileOf(user, sword)
	require.True(t, what[key].Opens)
	whom := interactItems(t, user, room, "give", key)
	require.Equal(t, "give "+ref+" #100", whom["#100"].Line)
	require.Equal(t, "give "+ref+" @2", whom["@2"].Line)
	require.Contains(t, whom["#100"].Aria, "Give ")
	require.Contains(t, whom["#100"].Aria, " to Skeleton")
	require.Equal(t, "Skeleton", whom["#100"].Label, "the person's name on the button (B21)")
	ctx := interactCtx(user, room)
	require.True(t, whom["#100"].Holds(ctx), "the item is still carried")
	user.Character.RemoveItem(sword)
	require.False(t, whom["#100"].Holds(ctx), "gone from the pack: the press is stale (M9)")
	user.Character.StoreItem(sword)
	fight(t, user)
	require.NotContains(t, interactItems(t, user, room), "give")
}

// 7.1: Steal and Plant need Skullduggery 1; Steal picks a creature, Plant a
// creature then an item.
func TestInteract_StealAndPlant(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	sword := items.New(10001)
	user.Character.StoreItem(sword)
	t.Cleanup(func() { user.Character.RemoveItem(sword) })
	require.NotContains(t, interactItems(t, user, room), "steal")
	user.Character.SetSkill(string(skills.Skullduggery), 1)
	t.Cleanup(func() { user.Character.SetSkill(string(skills.Skullduggery), 0) })
	require.Equal(t, "steal #100", interactItems(t, user, room, "steal")["#100"].Line)
	require.True(t, interactItems(t, user, room, "plant")["#100"].Opens)
	key, ref := pileOf(user, sword)
	require.Equal(t, "plant "+ref+" #100", interactItems(t, user, room, "plant", "#100")[key].Line)
}

// shopkeeper puts a merchant mob named name in room as instance id, selling
// item 10001.
func shopkeeper(t *testing.T, room *rooms.Room, id int, name string) *mobs.Mob {
	t.Helper()
	m := &mobs.Mob{MobId: 2, InstanceId: id, HomeRoomId: room.RoomId, Zone: "TestZone"}
	m.Character.Name = name
	m.Character.RoomId = room.RoomId
	m.Character.Shop = characters.Shop{{ItemId: 10001, Quantity: 3}}
	mobs.SetInstanceForTest(id, m)
	room.AddMob(id)
	t.Cleanup(func() { room.RemoveMob(id); mobs.SetInstanceForTest(id, nil) })
	return m
}

// R23, B11, B13: Shop shows with the room's merchant (no room holds two,
// owner ruling R23, held by the content guard of Task 9) and acts on that
// merchant as typing does: Buy lines name no merchant. Sell sits in the top
// row (D36); item buttons hold only while the item is carried (M9).
func TestInteract_Shop(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	sword := items.New(10001)
	user.Character.StoreItem(sword)
	t.Cleanup(func() { user.Character.RemoveItem(sword) })
	require.NotContains(t, interactItems(t, user, room), "shop")
	shopkeeper(t, room, 102, "Ana")
	require.Contains(t, interactItems(t, user, room), "shop")
	require.Equal(t, []string{"list", "sell", "buy", "appraise", "offer"}, keysOf(t, user, room, "shop"))
	shop := interactItems(t, user, room, "shop")
	require.Equal(t, "Buy", shop["buy"].Label)
	require.Equal(t, "#102", shop["buy"].Ref, "bound to the merchant, seen clearly at the press")
	buy := interactItems(t, user, room, "shop", "buy")
	require.Len(t, buy, 1)
	for _, it := range buy {
		require.Equal(t, "buy Iron Sword", it.Line, "as typed: buy deals with the room's merchant")
	}
	key, ref := pileOf(user, sword)
	sell := interactItems(t, user, room, "shop", "sell")[key]
	require.Equal(t, "sell "+ref, sell.Line)
	ctx := interactCtx(user, room)
	require.True(t, sell.Holds(ctx))
	user.Character.RemoveItem(sword)
	require.False(t, sell.Holds(ctx), "sold or dropped since the build: stale (M9)")
	user.Character.StoreItem(sword)
}

// Review C2 (R23 section): MerchantHere ignores light and perception
// (internal/actions/shop_sight.go:33-46), so Shop also needs every merchant
// here seen clearly (Visible.Sees at SightFull). A hidden merchant yields no
// Shop, so the deck never shows that a merchant hides here.
func TestInteract_AHiddenMerchantYieldsNoShop(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	ana := shopkeeper(t, room, 102, "Ana")
	require.Contains(t, interactItems(t, user, room), "shop", "premise: seen, Shop")
	hideForAmbushTest(t, &ana.Character)
	require.NotContains(t, interactItems(t, user, room), "shop", "hidden: no Shop")
}

// P25, B16: Bank's tap runs bank; Storage opens List and Stow; neither in a
// fight.
func TestInteract_BankAndStorage(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { room.IsBank, room.IsStorage = false, false })
	room.IsBank, room.IsStorage = true, true
	it := interactItems(t, user, room)
	require.Equal(t, "bank", it["bank"].Line)
	st := interactItems(t, user, room, "storage")
	require.Equal(t, "storage", st["list"].Line)
	require.Equal(t, "stow", st["stow"].Line)
	fight(t, user)
	require.NotContains(t, interactItems(t, user, room), "bank")
}

// D14, P14, B17: at a forge Craft opens the known recipes the station allows,
// dimmed when materials are missing; with Walking Chrysalis and no station
// it shows too; craft lines carry no slot.
func TestInteract_Craft(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{RecipeId: "t-bar", Name: "Test Bar", Skill: "smithing", Station: "forge",
		Ingredients: []crafting.RecipeIngredient{{ItemTag: "ore", Quantity: 1}}, Output: crafting.RecipeOutput{ItemId: 10001, Quantity: 1}})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest("t-bar") })
	origRecipes, origMutations := user.Character.KnownRecipes, user.Character.Mutations
	t.Cleanup(func() { user.Character.KnownRecipes, user.Character.Mutations = origRecipes, origMutations })
	user.Character.KnownRecipes = map[string]int{"t-bar": 1}
	require.NotContains(t, interactItems(t, user, room), "craft", "no station")
	room.Station = "forge"
	t.Cleanup(func() { room.Station = "" })
	rec := interactItems(t, user, room, "craft")
	require.Equal(t, "craft Test Bar", rec["t-bar"].Line)
	require.True(t, rec["t-bar"].Dim, "no ore: dimmed (P6 presses and is refused as typed)")
	ctx := interactCtx(user, room)
	require.True(t, rec["t-bar"].Holds(ctx), "known, lit, not locked: the press may run")

	room.Station = ""
	t.Cleanup(mutations.SeedMutationsForTest(map[string]*mutations.MutationSpec{
		"walking-chrysalis": {Pros: []mutations.MutationEffect{{Type: "flag", Target: "portable-workshop"}}}}))
	user.Character.Mutations = map[string]int{"walking-chrysalis": 1}
	require.Contains(t, interactItems(t, user, room), "craft", "Walking Chrysalis crafts anywhere (D14)")

	// M3: craft's own sight gate (actions.TooDarkToCraft): blinded, no Craft
	// even with Walking Chrysalis, and a recipe button built before the
	// blinding is stale (M9). blindForSpeechTest restores the sight.
	blindForSpeechTest(t, user)
	require.NotContains(t, interactItems(t, user, room), "craft", "too dark to craft: no Craft")
	require.False(t, rec["t-bar"].Holds(interactCtx(user, room)), "blinded since the build: stale")
}

// P12, D14: at an enchanting circle Craft shows for an enchanted item alone
// (no recipe known), opens Disenchant, and Disenchant's item buttons run
// disenchant on the item and hold only while it is carried (M9).
func TestInteract_CraftDisenchant(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	origRecipes := user.Character.KnownRecipes
	t.Cleanup(func() { user.Character.KnownRecipes = origRecipes })
	user.Character.KnownRecipes = map[string]int{}
	room.Station = enchantingCircle
	t.Cleanup(func() { room.Station = "" })
	require.NotContains(t, interactItems(t, user, room), "craft", "no recipe, nothing enchanted: no Craft")

	plain := items.New(10001)
	require.Empty(t, plain.EnchantType, "premise: not enchanted")
	require.True(t, user.Character.StoreItem(plain))
	t.Cleanup(func() { user.Character.RemoveItem(plain) })
	require.NotContains(t, interactItems(t, user, room), "craft", "an unenchanted item at a circle: no Craft")

	sword := items.New(10001)
	sword.EnchantType = "fire"
	require.True(t, user.Character.StoreItem(sword))
	t.Cleanup(func() { user.Character.RemoveItem(sword) })
	require.Contains(t, interactItems(t, user, room), "craft", "an enchanted item alone shows Craft")
	require.Equal(t, []string{"disenchant"}, keysOf(t, user, room, "craft"))
	pick := interactItems(t, user, room, "craft", "disenchant")
	require.Len(t, pick, 1)
	it := pick[sword.ShorthandId()]
	require.Equal(t, "disenchant "+sword.ShorthandId(), it.Line)
	ctx := interactCtx(user, room)
	require.True(t, it.Holds(ctx), "still carried")
	user.Character.RemoveItem(sword)
	require.False(t, it.Holds(ctx), "gone from the pack: the press is stale (M9)")
}

// 7.1: Forage shows in a foraging biome while off cooldown.
func TestInteract_Forage(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	require.NotContains(t, interactItems(t, user, room), "forage")
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"forest": {BiomeId: "forest"}}))
	origBiome := room.Biome
	t.Cleanup(func() { room.Biome = origBiome })
	room.Biome = "forest"
	require.Equal(t, "forage", interactItems(t, user, room)["forage"].Line)
	user.Character.TryCooldown("forage", "6 rounds")
	require.NotContains(t, interactItems(t, user, room), "forage", "cooling down")
}
