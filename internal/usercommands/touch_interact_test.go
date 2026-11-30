package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/dialogue"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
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
	it := interactItems(t, user, room)
	require.Equal(t, `unlock "iron chest"`, it["open"].Line, "one key, one lock: at once")

	user.Character.SetSkill(string(skills.Skullduggery), 3)
	t.Cleanup(func() { user.Character.SetSkill(string(skills.Skullduggery), 0) })
	require.Equal(t, `unlock "iron chest"`, interactItems(t, user, room)["open"].Line,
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
	require.True(t, what[sword.ShorthandId()].Opens)
	whom := interactItems(t, user, room, "give", sword.ShorthandId())
	require.Equal(t, "give "+sword.ShorthandId()+" #100", whom["#100"].Line)
	require.Equal(t, "give "+sword.ShorthandId()+" @2", whom["@2"].Line)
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
	require.Equal(t, "plant "+sword.ShorthandId()+" #100", interactItems(t, user, room, "plant", "#100")[sword.ShorthandId()].Line)
}
