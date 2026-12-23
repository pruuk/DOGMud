package hooks

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/life"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

func seedConditionEndedFixture(t *testing.T, roomId, userId int) (*rooms.Room, *users.UserRecord) {
	t.Helper()
	room, cleanupRoom := seedHookRoom(t, roomId)
	t.Cleanup(cleanupRoom)

	u := users.NewTestUser(userId, "condended", "CondEnded", 1001)
	u.Character.RoomId = roomId
	u.Character.Health = 100
	u.Character.HealthMax.Value = 100
	restoreUsers := users.SeedUsersForTest(map[int]*users.UserRecord{userId: u})
	t.Cleanup(restoreUsers)
	require.NoError(t, rooms.MoveToRoom(userId, roomId))
	t.Cleanup(func() { room.RemovePlayer(userId) })
	return room, u
}

func captureConditionsEnded(t *testing.T) *[]events.ConditionsEnded {
	t.Helper()
	var got []events.ConditionsEnded
	lid := events.RegisterListener(events.ConditionsEnded{}, func(e events.Event) events.ListenerReturn {
		if ce, ok := e.(events.ConditionsEnded); ok {
			got = append(got, ce)
		}
		return events.Continue
	})
	t.Cleanup(func() { events.UnregisterListener(events.ConditionsEnded{}, lid) })
	return &got
}

func captureCorpseCreated(t *testing.T) *[]events.CorpseCreated {
	t.Helper()
	var got []events.CorpseCreated
	lid := events.RegisterListener(events.CorpseCreated{}, func(e events.Event) events.ListenerReturn {
		if cc, ok := e.(events.CorpseCreated); ok {
			got = append(got, cc)
		}
		return events.Continue
	})
	t.Cleanup(func() { events.UnregisterListener(events.CorpseCreated{}, lid) })
	return &got
}

func TestSpellDoors_StampSpellIdAcrossAllFourDoors(t *testing.T) {
	const (
		condEffectId = 9201
		condHealId   = 9202
		condShieldId = 9203
		condDotId    = 9204
	)
	restoreConds := conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		condEffectId: {ConditionId: condEffectId, Name: "Test Effect", TriggerCount: 5, RoundInterval: 1},
		condHealId:   {ConditionId: condHealId, Name: "Test Heal", TriggerCount: 5, RoundInterval: 1, Family: "heal"},
		condShieldId: {ConditionId: condShieldId, Name: "Test Ward", TriggerCount: 5, RoundInterval: 1, Family: "ward"},
		condDotId:    {ConditionId: condDotId, Name: "Test Burn", TriggerCount: 5, RoundInterval: 1},
	})
	t.Cleanup(restoreConds)

	room, u := seedConditionEndedFixture(t, 99201, 99201)
	actor := actions.NewUserActorInRoom(u, room)

	// 1. applySpellCondition
	spCond := &spells.SpellData{
		SpellId:      "test_cond_spell",
		Name:         "Test Cond",
		AttackType:   combatvocab.AttackNone,
		DamageType:   combatvocab.DamageNonHarm,
		Targeting:    combatvocab.TargetSingle,
		EffectType:   "condition",
		ConditionIds: []int{condEffectId},
	}
	applySpellCondition(spellConditionTargetOf(actor), spCond, u.Character, condEffectId, state.ActorRef{UserId: u.UserId}, false, false)
	landQueuedConditions()
	gotEffect := u.Character.GetConditions(condEffectId)
	require.Len(t, gotEffect, 1)
	require.Equal(t, "test_cond_spell", gotEffect[0].SpellId)

	// 2. applySpellHeal
	spHeal := &spells.SpellData{
		SpellId:      "test_heal_spell",
		Name:         "Test Heal",
		AttackType:   combatvocab.AttackNone,
		DamageType:   combatvocab.DamageNonHarm,
		Targeting:    combatvocab.TargetSingle,
		EffectType:   "heal",
		ConditionIds: []int{condHealId},
		BaseFolds:    2,
	}
	applySpellHeal(spellEffectCtx{
		spell:      spHeal,
		casterChar: u.Character,
		caster:     actor,
		target:     actor,
		room:       room,
		magnitude:  2,
	})
	landQueuedConditions()
	gotHeal := u.Character.GetConditions(condHealId)
	require.Len(t, gotHeal, 1)
	require.Equal(t, "test_heal_spell", gotHeal[0].SpellId)

	// 3. applySpellShield
	spShield := &spells.SpellData{
		SpellId:      "test_ward_spell",
		Name:         "Test Ward",
		AttackType:   combatvocab.AttackNone,
		DamageType:   combatvocab.DamageNonHarm,
		Targeting:    combatvocab.TargetSingle,
		EffectType:   "shield",
		ConditionIds: []int{condShieldId},
		BaseFolds:    2,
	}
	applySpellShield(spellEffectCtx{
		spell:      spShield,
		casterChar: u.Character,
		caster:     actor,
		target:     actor,
		room:       room,
		magnitude:  100,
	})
	landQueuedConditions()
	gotShield := u.Character.GetConditions(condShieldId)
	require.Len(t, gotShield, 1)
	require.Equal(t, "test_ward_spell", gotShield[0].SpellId)

	// 4. applySpellDot
	spDot := &spells.SpellData{
		SpellId:        "test_dot_spell",
		Name:           "Test Dot",
		AttackType:     combatvocab.AttackNone,
		DamageType:     combatvocab.DamageNonHarm,
		Targeting:      combatvocab.TargetSingle,
		EffectType:     "dot",
		ConditionIds:   []int{condDotId},
		EffectDuration: 3,
	}
	applySpellDot(spellEffectCtx{
		spell:      spDot,
		casterChar: u.Character,
		caster:     actor,
		target:     actor,
		room:       room,
		magnitude:  5,
	})
	gotDot := u.Character.GetConditions(condDotId)
	require.Len(t, gotDot, 1)
	require.Equal(t, "test_dot_spell", gotDot[0].SpellId)
}

func TestConditionsEnded_NaturalExpiryAndDispelEmit_CuresAndRemovalsSuppress(t *testing.T) {
	const (
		condNatural  = 9210
		condDispel   = 9211
		condRemoved  = 9212
		condPoison   = 9213
		condFamilyA  = 9214
		condFamilyB  = 9215
		condStacking = 9216
		condReapply  = 9217
	)
	restoreConds := conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		condNatural:  {ConditionId: condNatural, Name: "Natural Effect", TriggerCount: 1, RoundInterval: 1},
		condDispel:   {ConditionId: condDispel, Name: "Dispel Effect", TriggerCount: 5, RoundInterval: 1},
		condRemoved:  {ConditionId: condRemoved, Name: "Removed Effect", TriggerCount: 5, RoundInterval: 1},
		condPoison:   {ConditionId: condPoison, Name: "Test Poison", TriggerCount: 5, RoundInterval: 1, Flags: []conditions.Flag{conditions.Poison}},
		condFamilyA:  {ConditionId: condFamilyA, Name: "Ward A", TriggerCount: 5, RoundInterval: 1, Family: "ward"},
		condFamilyB:  {ConditionId: condFamilyB, Name: "Ward B", TriggerCount: 5, RoundInterval: 1, Family: "ward"},
		condStacking: {ConditionId: condStacking, Name: "Stacking Effect", TriggerCount: 5, RoundInterval: 1, Flags: []conditions.Flag{conditions.Stacking}},
		condReapply:  {ConditionId: condReapply, Name: "Reapply Effect", TriggerCount: 5, RoundInterval: 1},
	})
	t.Cleanup(restoreConds)

	_, u := seedConditionEndedFixture(t, 99210, 99210)
	endedLog := captureConditionsEnded(t)

	// 1. Natural expiry emits ConditionsEnded with SpellId + Source.
	require.NoError(t, u.Character.AddCondition(condNatural, false))
	u.Character.Conditions.Stamp(condNatural, "spell", "natural_spell", state.ActorRef{UserId: u.UserId})
	u.Character.Conditions.Trigger() // TriggersLeft 1 -> 0
	PruneConditions(events.NewTurn{})
	events.ProcessEvents()
	require.Len(t, *endedLog, 1)
	require.Equal(t, u.UserId, (*endedLog)[0].UserId)
	require.Len(t, (*endedLog)[0].Ended, 1)
	require.Equal(t, condNatural, (*endedLog)[0].Ended[0].ConditionId)
	require.Equal(t, "natural_spell", (*endedLog)[0].Ended[0].SpellId)
	require.Equal(t, "spell", (*endedLog)[0].Ended[0].Source)

	*endedLog = nil

	// 2. DispelCondition emits ConditionsEnded.
	require.NoError(t, u.Character.AddCondition(condDispel, false))
	u.Character.Conditions.Stamp(condDispel, "spell", "dispel_spell", state.ActorRef{UserId: u.UserId})
	u.Character.DispelCondition(condDispel)
	PruneConditions(events.NewTurn{})
	events.ProcessEvents()
	require.Len(t, *endedLog, 1)
	require.Equal(t, condDispel, (*endedLog)[0].Ended[0].ConditionId)
	require.Equal(t, "dispel_spell", (*endedLog)[0].Ended[0].SpellId)

	*endedLog = nil

	// 3. RemoveCondition, purgeAfflictions (CancelConditionsWithFlag(Poison)),
	// DiscardCondition, family replacement, and same-turn remove-then-reapply
	// do NOT emit ConditionsEnded.
	require.NoError(t, u.Character.AddCondition(condRemoved, false))
	u.Character.RemoveCondition(condRemoved)

	require.NoError(t, u.Character.AddCondition(condPoison, false))
	purgeAfflictions(u.Character)

	require.NoError(t, u.Character.AddCondition(condFamilyA, false))
	require.NoError(t, u.Character.AddCondition(condFamilyB, false)) // replaces condFamilyA via Discard
	u.Character.DiscardCondition(condFamilyB)

	require.NoError(t, u.Character.AddCondition(condReapply, false))
	u.Character.RemoveCondition(condReapply)
	require.NoError(t, u.Character.AddCondition(condReapply, false)) // revived before Prune

	PruneConditions(events.NewTurn{})
	events.ProcessEvents()
	require.Empty(t, *endedLog, "cures, removals, discards, family replacements, and same-turn revivals must not emit ConditionsEnded")

	// 4. Stacked condition (P21): 1 stack expiring while another remains does NOT emit;
	// final stack expiring DOES emit.
	require.NoError(t, u.Character.AddConditionMagnitude(condStacking, 1, 1.0, "rally"))
	require.NoError(t, u.Character.AddConditionMagnitude(condStacking, 2, 1.0, "rally"))
	u.Character.Conditions.Trigger() // stack 1 expires, stack 2 remains (1 round left)
	PruneConditions(events.NewTurn{})
	events.ProcessEvents()
	require.Empty(t, *endedLog, "expiring one stack while another remains must not emit ConditionsEnded")

	u.Character.Conditions.Trigger() // final stack expires
	PruneConditions(events.NewTurn{})
	events.ProcessEvents()
	require.Len(t, *endedLog, 1)
	require.Equal(t, condStacking, (*endedLog)[0].Ended[0].ConditionId)
	require.Equal(t, "rally", (*endedLog)[0].Ended[0].Source)
}

func TestCorpseCreated_MobCorpseEmits_PlayerCorpseDoesNot(t *testing.T) {
	cfg := configs.GetConfig()
	cfg.GamePlay.Death.CorpsesEnabled = true
	configs.SetConfigForTest(t, cfg)

	room, u := seedConditionEndedFixture(t, 99220, 99220)
	corpseLog := captureCorpseCreated(t)

	// Creature corpse emits CorpseCreated with the assigned serial and KillerUserIds.
	mob := &mobs.Mob{
		MobId:      4242,
		InstanceId: 88220,
		Character:  *characters.New(),
		CorpseName: "a goblin husk",
	}
	mob.Character.Name = "Goblin"
	mob.Character.RoomId = room.RoomId
	mob.Character.PlayerDamage = map[int]int{u.UserId: 25}

	dropMobLootAndSetCorpse(mob, room)
	events.ProcessEvents()

	require.Len(t, *corpseLog, 1)
	require.Equal(t, room.RoomId, (*corpseLog)[0].RoomId)
	require.NotZero(t, (*corpseLog)[0].Serial)
	require.Equal(t, room.Corpses[len(room.Corpses)-1].Serial, (*corpseLog)[0].Serial)
	require.Equal(t, 4242, (*corpseLog)[0].MobId)
	require.Equal(t, "a goblin husk", (*corpseLog)[0].CorpseName)
	require.Equal(t, "Goblin", (*corpseLog)[0].CharacterName)
	require.Equal(t, []int{u.UserId}, (*corpseLog)[0].KillerUserIds)

	// Player corpse (P23) does NOT emit CorpseCreated.
	*corpseLog = nil
	room.AddCorpse(rooms.Corpse{
		UserId:    u.UserId,
		Character: *u.Character,
	})
	events.ProcessEvents()
	require.Empty(t, *corpseLog)
}

func TestRenewOffers_HooksLifecycle_PruneRenewDeathAndReconnect(t *testing.T) {
	const condWard = 9230
	restoreConds := conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		condWard:                    {ConditionId: condWard, Name: "Ward", TriggerCount: 1, RoundInterval: 1},
		conditions.ConditionIdRally: {ConditionId: conditions.ConditionIdRally, Name: "Rallied", TriggerCount: 1, RoundInterval: 1},
	})
	t.Cleanup(restoreConds)

	restoreSpell := spells.SeedSpellsForTest(map[string]*spells.SpellData{
		"test_hook_ward": {
			SpellId:    "test_hook_ward",
			Name:       "Ward",
			AttackType: combatvocab.AttackNone,
			DamageType: combatvocab.DamageNonHarm,
			Targeting:  combatvocab.TargetSingle,
		},
	})
	t.Cleanup(restoreSpell)

	_, u := seedConditionEndedFixture(t, 99230, 99230)
	t.Cleanup(func() { buttons.Forget(u.UserId) })
	u.Character.SpellBook = map[string]int{"test_hook_ward": 1}

	// Verify synchronous recording BEFORE ConditionsEnded listeners run (A-003).
	var sawRecordedInListener bool
	var sawRenewableFlag bool
	lid := events.RegisterListener(events.ConditionsEnded{}, func(e events.Event) events.ListenerReturn {
		if ce, ok := e.(events.ConditionsEnded); ok && ce.UserId == u.UserId {
			for _, ec := range ce.Ended {
				if ec.ConditionId == condWard {
					sawRenewableFlag = ec.Renewable
					got := buttons.RenewOffers(u.UserId, ce.Round)
					sawRecordedInListener = len(got) > 0 && got[0].ConditionId == condWard
				}
			}
		}
		return events.Continue
	})
	t.Cleanup(func() { events.UnregisterListener(events.ConditionsEnded{}, lid) })

	// 1. Natural expiry records dropped buff synchronously and sets DroppedBuff=true.
	require.NoError(t, u.Character.AddCondition(condWard, false))
	u.Character.Conditions.Stamp(condWard, "spell", "test_hook_ward", state.ActorRef{UserId: u.UserId})
	u.Character.Conditions.Trigger()
	PruneConditions(events.NewTurn{})
	// Already recorded BEFORE events.ProcessEvents() runs listeners.
	require.Len(t, buttons.RenewOffers(u.UserId, util.GetRoundCount()), 1)
	events.ProcessEvents()
	require.True(t, sawRenewableFlag)
	require.True(t, sawRecordedInListener)

	// 2. Renewing via Condition_ApplyConditions clears that dropped buff (D6).
	ApplyConditions(events.Condition{
		UserId:      u.UserId,
		ConditionId: condWard,
		Source:      "spell",
		SpellId:     "test_hook_ward",
		LifeEpoch:   u.Character.LifeEpoch,
	})
	require.Empty(t, buttons.RenewOffers(u.UserId, util.GetRoundCount()))

	// 3. End-to-end Rhetoric (ApplyRallyEffect) expires -> recorded -> renewed -> cleared.
	// Remove condWard first so its 1-round duration doesn't also expire in step 3.
	u.Character.RemoveCondition(condWard)
	PruneConditions(events.NewTurn{})
	events.ProcessEvents()
	actions.ApplyRallyEffect(u.Character)
	for _, c := range u.Character.Conditions.List {
		if c.ConditionId == conditions.ConditionIdRally {
			c.TriggersLeft = 1
		}
	}
	u.Character.Conditions.Trigger()
	PruneConditions(events.NewTurn{})
	events.ProcessEvents()
	gotRally := buttons.RenewOffers(u.UserId, util.GetRoundCount())
	require.Len(t, gotRally, 1)
	require.Equal(t, "rally", gotRally[0].Line)
	actions.ApplyRallyEffect(u.Character)
	require.Empty(t, buttons.RenewOffers(u.UserId, util.GetRoundCount()))

	// 4. Death cascade (Life_Cascades Alive -> Dead) clears all dropped buffs (D6/D40).
	buttons.RecordRenewOffer(u.UserId, buttons.RenewOffer{ConditionId: condWard, Name: "Ward", SpellId: "test_hook_ward", Source: "spell", Line: "cast test_hook_ward"}, util.GetRoundCount())
	require.Len(t, buttons.RenewOffers(u.UserId, util.GetRoundCount()), 1)
	require.NoError(t, u.Character.Life.TransitionToDead(life.DeadData{}, state.TransitionReason{Trigger: "test"}))
	require.Empty(t, buttons.RenewOffers(u.UserId, util.GetRoundCount()))

	// 5. Login / reconnect (HandleJoin on PlayerSpawn) clears all dropped buffs (D6/D40).
	buttons.RecordRenewOffer(u.UserId, buttons.RenewOffer{ConditionId: condWard, Name: "Ward", SpellId: "test_hook_ward", Source: "spell", Line: "cast test_hook_ward"}, util.GetRoundCount())
	require.Len(t, buttons.RenewOffers(u.UserId, util.GetRoundCount()), 1)
	HandleJoin(events.PlayerSpawn{UserId: u.UserId, ConnectionId: u.ConnectionId(), RoomId: u.Character.RoomId})
	require.Empty(t, buttons.RenewOffers(u.UserId, util.GetRoundCount()))
}

func TestCARRegressions_HiddenStealth_FamilyUpgrade_NoRenewResurrection(t *testing.T) {
	const (
		condShroud = 9240
		condWardA  = 9241
		condWardB  = 9242
	)
	restoreConds := conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		condShroud:                  {ConditionId: condShroud, Name: "Empathic Shroud", TriggerCount: 1, RoundInterval: 1, Flags: []conditions.Flag{conditions.Hidden}},
		condWardA:                   {ConditionId: condWardA, Name: "Ward A", TriggerCount: 1, RoundInterval: 1, Family: conditions.FamilyWard},
		condWardB:                   {ConditionId: condWardB, Name: "Bulwark B", TriggerCount: 5, RoundInterval: 1, Family: conditions.FamilyWard},
		conditions.ConditionIdRally: {ConditionId: conditions.ConditionIdRally, Name: "Rallied", TriggerCount: 1, RoundInterval: 1},
	})
	t.Cleanup(restoreConds)

	restoreSpells := spells.SeedSpellsForTest(map[string]*spells.SpellData{
		"test_shroud": {SpellId: "test_shroud", Name: "Shroud", AttackType: combatvocab.AttackNone, DamageType: combatvocab.DamageNonHarm, Targeting: combatvocab.TargetSingle},
		"test_ward_a": {SpellId: "test_ward_a", Name: "Ward A", AttackType: combatvocab.AttackNone, DamageType: combatvocab.DamageNonHarm, Targeting: combatvocab.TargetSingle},
	})
	t.Cleanup(restoreSpells)

	_, u := seedConditionEndedFixture(t, 99240, 99240)
	t.Cleanup(func() { buttons.Forget(u.UserId) })
	u.Character.SpellBook = map[string]int{"test_shroud": 1, "test_ward_a": 1}
	endedLog := captureConditionsEnded(t)

	// 1. CAR A-001: Hidden-flagged spell condition (Empathic Shroud) must NOT
	// emit ConditionsEnded or record a dropped buff on natural expiry.
	require.NoError(t, u.Character.AddCondition(condShroud, false))
	u.Character.Conditions.Stamp(condShroud, "spell", "test_shroud", state.ActorRef{UserId: u.UserId})
	u.Character.Conditions.Trigger()
	PruneConditions(events.NewTurn{})
	events.ProcessEvents()
	require.Empty(t, *endedLog, "Hidden-flagged stealth condition must not emit ConditionsEnded")
	require.Empty(t, buttons.RenewOffers(u.UserId, util.GetRoundCount()), "Hidden-flagged stealth condition must not record renew offer")

	// 2. CAR A-004 Scenario B: same-turn ward upgrade (Ward A expires, Bulwark B
	// is applied before Prune) must NOT emit ConditionsEnded or record Ward A.
	require.NoError(t, u.Character.AddCondition(condWardA, false))
	u.Character.Conditions.Stamp(condWardA, "spell", "test_ward_a", state.ActorRef{UserId: u.UserId})
	u.Character.Conditions.Trigger() // Ward A now expired, unpruned
	require.NoError(t, u.Character.AddCondition(condWardB, false))
	PruneConditions(events.NewTurn{})
	events.ProcessEvents()
	require.Empty(t, *endedLog, "superseded ward must not emit ConditionsEnded when stronger ward is active")
	require.Empty(t, buttons.RenewOffers(u.UserId, util.GetRoundCount()))

	// 3. CAR A-005: synchronous rally renewal followed by NoRenew removal
	// without an intervening DroppedBuffs() read must NOT resurrect stale offer.
	buttons.RecordRenewOffer(u.UserId, buttons.RenewOffer{ConditionId: conditions.ConditionIdRally, Name: "Rallied", Line: "rally"}, util.GetRoundCount())
	actions.ApplyRallyEffect(u.Character)
	u.Character.RemoveCondition(conditions.ConditionIdRally) // NoRenew = true
	PruneConditions(events.NewTurn{})
	events.ProcessEvents()
	require.Empty(t, buttons.RenewOffers(u.UserId, util.GetRoundCount()), "NoRenew prune must clear stale renew offer")
}
