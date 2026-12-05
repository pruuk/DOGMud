package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Plan 3e E3 and M7: a cast is remembered the moment it starts and a craft
// the moment it starts at its station, for the deck's Cast and Craft taps.

// lastActionCaster readies Aliceia to cast the given spells and clears her
// last-action records.
func lastActionCaster(t *testing.T, defs map[string]*spells.SpellData) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	alice, _, room := speechWrapperScene(t)
	t.Cleanup(spells.SeedSpellsForTest(defs))
	alice.Character.Activity = activity.NewMachine()
	alice.Character.ConvictionMax.Value, alice.Character.Conviction = 4000, 4000
	alice.Character.Skills = map[string]int{"manifestation": 5}
	alice.Character.SpellBook = map[string]int{}
	for id := range defs {
		alice.Character.SpellBook[id] = 1
	}
	buttons.Forget(alice.UserId)
	t.Cleanup(func() { buttons.Forget(alice.UserId) })
	return alice, room
}

func TestCast_StartRecordsSpellAndTarget(t *testing.T) {
	alice, room := lastActionCaster(t, map[string]*spells.SpellData{
		"testlast-bolt": {
			SpellId: "testlast-bolt", Name: "Test Last Bolt",
			AttackType: combatvocab.AttackSpell, DamageType: combatvocab.DamagePhysical,
			Targeting: combatvocab.TargetSingle,
			Schools:   []string{spells.SchoolManifestation},
			BaseFolds: 4, Cost: 5,
		},
		"testlast-self": {
			SpellId: "testlast-self", Name: "Test Last Self",
			AttackType: combatvocab.AttackNone, DamageType: combatvocab.DamageNonHarm,
			Targeting: combatvocab.TargetSelf,
			Schools:   []string{spells.SchoolManifestation},
			BaseFolds: 4, Cost: 5,
		},
		"testlast-burst": {
			SpellId: "testlast-burst", Name: "Test Last Burst",
			AttackType: combatvocab.AttackNone, DamageType: combatvocab.DamageNonHarm,
			Targeting: combatvocab.TargetArea,
			Schools:   []string{spells.SchoolManifestation},
			BaseFolds: 4, Cost: 5,
		},
	})
	mob := mobs.GetInstance(100)
	require.NotNil(t, mob)
	mob.Character.RoomId = room.RoomId
	room.AddMob(100)
	t.Cleanup(func() { room.RemoveMob(100) })

	_, ok := buttons.LastCastOf(alice.UserId)
	require.False(t, ok, "premise: no record yet")

	_, err := Cast("testlast-bolt #100", alice, room, 0)
	require.NoError(t, err)
	require.True(t, alice.Character.Activity.IsCasting(), "premise: the cast began")
	got, ok := buttons.LastCastOf(alice.UserId)
	require.True(t, ok)
	require.Equal(t, buttons.LastCast{SpellId: "testlast-bolt", Target: "#100"}, got)

	// Interrupted: the record is made at the start, so it stays.
	require.NoError(t, alice.Character.Activity.TransitionToFree(state.TransitionReason{Trigger: "test-interrupt"}))
	alice.Character.Cooldowns = characters.Cooldowns{}
	got, ok = buttons.LastCastOf(alice.UserId)
	require.True(t, ok, "a cast that breaks is still remembered")
	require.Equal(t, "testlast-bolt", got.SpellId)

	_, err = Cast("testlast-burst", alice, room, 0)
	require.NoError(t, err)
	require.True(t, alice.Character.Activity.IsCasting(), "premise: the area cast began: %v", events.DrainQueuedMessagesForTest(alice.UserId))
	got, _ = buttons.LastCastOf(alice.UserId)
	require.Equal(t, buttons.LastCast{SpellId: "testlast-burst", Target: ""}, got, "an area spell names no target")
	require.NoError(t, alice.Character.Activity.TransitionToFree(state.TransitionReason{Trigger: "test-interrupt"}))
	alice.Character.Cooldowns = characters.Cooldowns{}

	_, err = Cast("testlast-self", alice, room, 0)
	require.NoError(t, err)
	got, _ = buttons.LastCastOf(alice.UserId)
	require.Equal(t, buttons.LastCast{SpellId: "testlast-self", Target: ""}, got, "a self spell names no target")
}

func TestCast_RefusedCastRecordsNothing(t *testing.T) {
	alice, room := lastActionCaster(t, map[string]*spells.SpellData{
		"testlast-self": {
			SpellId: "testlast-self", Name: "Test Last Self",
			AttackType: combatvocab.AttackNone, DamageType: combatvocab.DamageNonHarm,
			Targeting: combatvocab.TargetSelf,
			Schools:   []string{spells.SchoolManifestation},
			BaseFolds: 4, Cost: 5,
		},
	})
	alice.Character.Conviction = 0
	_, err := Cast("testlast-self", alice, room, 0)
	require.NoError(t, err)
	require.False(t, alice.Character.Activity.IsCasting(), "premise: refused")
	_, ok := buttons.LastCastOf(alice.UserId)
	require.False(t, ok, "a cast that never started is not remembered")
}

func TestLastCastRef_RaiseNamesTheChosenCorpse(t *testing.T) {
	raise := &spells.SpellData{SummonRequiresCorpse: true, Targeting: combatvocab.TargetSelf}
	require.Equal(t, "corpse!7", lastCastRef(raise, activity.CastingData{}, 1, "corpse!7"))
	require.Equal(t, "", lastCastRef(raise, activity.CastingData{}, 1, ""), "a corpse with no serial gives none")
	single := &spells.SpellData{Targeting: combatvocab.TargetSingle}
	require.Equal(t, "@5", lastCastRef(single, activity.CastingData{TargetUserIds: []int{1, 5}}, 1, ""), "the caster is skipped")
	require.Equal(t, "#9", lastCastRef(single, activity.CastingData{TargetMobInstanceIds: []int{9}, TargetUserIds: []int{5}}, 1, ""), "a mob comes first")
}

// craftLastActionRecipe is a timed recipe with no ingredients and no skill
// floor, so Craft starts it as soon as the room's station matches.
func craftLastActionRecipe(id, station string) *crafting.RecipeSpec {
	return &crafting.RecipeSpec{
		RecipeId: id, Name: id, Skill: "test-craft-hiding-skill", Station: station,
		TimeRounds: 3, Output: crafting.RecipeOutput{ItemId: 10001, Quantity: 1},
		SuccessMessage: "You finish your work.",
	}
}

func TestCraft_StartRecordsTheRecipeAtItsStation(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	room.Lamp = rooms.LampPtr(90)
	seedCraftHidingMessages(t)
	buttons.Forget(user.UserId)
	t.Cleanup(func() { buttons.Forget(user.UserId); room.Station = "" })
	room.Station = ""
	user.Character.Activity = activity.NewMachine()

	plain := craftLastActionRecipe("test-last-plain", "")
	crafting.RegisterRecipeForTest(plain)
	t.Cleanup(func() { crafting.UnregisterRecipeForTest(plain.RecipeId) })
	user.Character.KnownRecipes = map[string]int{plain.RecipeId: 1}

	_, err := Craft(plain.Name, user, room, 0)
	require.NoError(t, err)
	require.True(t, user.Character.IsCrafting(), "premise: the craft began")
	got, ok := buttons.LastCraftOf(user.UserId, "")
	require.True(t, ok)
	require.Equal(t, plain.RecipeId, got)
	_, ok = buttons.LastCraftOf(user.UserId, "forge")
	require.False(t, ok, "another station has none")

	require.NoError(t, user.Character.Activity.TransitionToFree(state.TransitionReason{Trigger: "test-done"}))
	room.Station = "forge"
	forged := craftLastActionRecipe("test-last-forged", "forge")
	crafting.RegisterRecipeForTest(forged)
	t.Cleanup(func() { crafting.UnregisterRecipeForTest(forged.RecipeId) })
	user.Character.KnownRecipes[forged.RecipeId] = 1
	_, err = Craft(forged.Name, user, room, 0)
	require.NoError(t, err)
	require.True(t, user.Character.IsCrafting(), "premise: the forge craft began")
	got, ok = buttons.LastCraftOf(user.UserId, "forge")
	require.True(t, ok)
	require.Equal(t, forged.RecipeId, got)
	got, _ = buttons.LastCraftOf(user.UserId, "")
	require.Equal(t, plain.RecipeId, got, "the stationless record is untouched")
}

func TestCraft_EnchantStartIsNeverRecorded(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	room.Lamp = rooms.LampPtr(90)
	seedCraftHidingMessages(t)
	buttons.Forget(user.UserId)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	room.Station = ""
	user.Character.Activity = activity.NewMachine()

	ench := craftLastActionRecipe("test-last-enchant", "")
	ench.EnchantType, ench.TargetType = "fire", "weapon"
	crafting.RegisterRecipeForTest(ench)
	t.Cleanup(func() { crafting.UnregisterRecipeForTest(ench.RecipeId) })
	user.Character.KnownRecipes = map[string]int{ench.RecipeId: 1}
	prev := user.Character.Equipment.Weapon
	user.Character.Equipment.Weapon = items.Item{ItemId: 96021, Spec: &items.ItemSpec{ItemId: 96021, Name: "test blade", Type: items.Weapon, Subtype: items.Slashing, Hands: 1}}
	t.Cleanup(func() { user.Character.Equipment.Weapon = prev })

	_, err := Craft(ench.Name, user, room, 0)
	require.NoError(t, err)
	require.True(t, user.Character.IsCrafting(), "premise: the enchant began")
	_, ok := buttons.LastCraftOf(user.UserId, "")
	require.False(t, ok, "an enchant is never the craft the tap repeats")
}
