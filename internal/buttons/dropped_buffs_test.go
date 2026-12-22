package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func TestQualifiesDroppedBuff(t *testing.T) {
	const (
		condWard   = 9301
		condSecret = 9302
		condHarm   = 9303
		condRally  = 9304
		condWarcry = 9305
		condPotion = 9306
		condHidden = 9307
	)
	restoreConds := conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		condWard:   {ConditionId: condWard, Name: "Conviction Ward", TriggerCount: 5, RoundInterval: 1, Family: conditions.FamilyWard},
		condSecret: {ConditionId: condSecret, Name: "Hidden Mark", Secret: true, TriggerCount: 5, RoundInterval: 1},
		condHarm:   {ConditionId: condHarm, Name: "Burn", TriggerCount: 5, RoundInterval: 1},
		condRally:  {ConditionId: condRally, Name: "Rallied", TriggerCount: 5, RoundInterval: 1},
		condWarcry: {ConditionId: condWarcry, Name: "Warcried", TriggerCount: 5, RoundInterval: 1},
		condPotion: {ConditionId: condPotion, Name: "Salve", TriggerCount: 5, RoundInterval: 1},
		condHidden: {ConditionId: condHidden, Name: "Empathic Shroud", TriggerCount: 5, RoundInterval: 1, Flags: []conditions.Flag{conditions.Hidden}},
	})
	t.Cleanup(restoreConds)

	restoreSpells := spells.SeedSpellsForTest(map[string]*spells.SpellData{
		"test_db_ward": {
			SpellId:    "test_db_ward",
			Name:       "Conviction Ward",
			AttackType: combatvocab.AttackNone,
			DamageType: combatvocab.DamageNonHarm,
			Targeting:  combatvocab.TargetSingle,
		},
		"test_db_unlearned": {
			SpellId:    "test_db_unlearned",
			Name:       "Unlearned Ward",
			AttackType: combatvocab.AttackNone,
			DamageType: combatvocab.DamageNonHarm,
			Targeting:  combatvocab.TargetSingle,
		},
		"test_db_harm": {
			SpellId:    "test_db_harm",
			Name:       "Firebolt",
			AttackType: combatvocab.AttackSpell,
			DamageType: combatvocab.DamagePhysical,
			Targeting:  combatvocab.TargetSingle,
		},
	})
	t.Cleanup(restoreSpells)

	u := users.NewTestUser(99301, "dbuser", "DBUser", 1001)
	u.Character.SpellBook = map[string]int{
		"test_db_ward": 1,
		"test_db_harm": 1,
	}

	// Known non-harmful spell qualifies with bare "cast <SpellId>".
	db, ok := QualifiesDroppedBuff(u, events.EndedCondition{
		ConditionId: condWard,
		SpellId:     "test_db_ward",
		Source:      "spell",
	})
	require.True(t, ok)
	require.Equal(t, condWard, db.ConditionId)
	require.Equal(t, "Conviction Ward", db.Name)
	require.Equal(t, "test_db_ward", db.SpellId)
	require.Equal(t, "cast test_db_ward", db.Line)

	// Rhetoric buffs qualify (P21).
	dbRally, ok := QualifiesDroppedBuff(u, events.EndedCondition{
		ConditionId: condRally,
		Source:      "rally",
	})
	require.True(t, ok)
	require.Equal(t, "rally", dbRally.Line)

	dbWarcry, ok := QualifiesDroppedBuff(u, events.EndedCondition{
		ConditionId: condWarcry,
		Source:      "warcry",
	})
	require.True(t, ok)
	require.Equal(t, "warcry", dbWarcry.Line)

	// Rejects: secret condition, harmful spell, unlearned spell, unknown spell,
	// non-spell/non-rhetoric potion, unknown condition.
	_, ok = QualifiesDroppedBuff(u, events.EndedCondition{ConditionId: condSecret, SpellId: "test_db_ward"})
	require.False(t, ok, "secret condition must never qualify")

	_, ok = QualifiesDroppedBuff(u, events.EndedCondition{ConditionId: condHidden, SpellId: "test_db_ward"})
	require.False(t, ok, "Hidden-flagged stealth condition (!Listed) must never qualify (CAR A-001)")

	_, ok = QualifiesDroppedBuff(u, events.EndedCondition{ConditionId: condHarm, SpellId: "test_db_harm"})
	require.False(t, ok, "harmful spell must never qualify")

	_, ok = QualifiesDroppedBuff(u, events.EndedCondition{ConditionId: condWard, SpellId: "test_db_unlearned"})
	require.False(t, ok, "unlearned spell must never qualify")

	_, ok = QualifiesDroppedBuff(u, events.EndedCondition{ConditionId: condWard, SpellId: "no_such_spell"})
	require.False(t, ok, "unknown spell must never qualify")

	_, ok = QualifiesDroppedBuff(u, events.EndedCondition{ConditionId: condPotion, Source: "potion"})
	require.False(t, ok, "potion must never qualify")

	_, ok = QualifiesDroppedBuff(u, events.EndedCondition{ConditionId: 999999, SpellId: "test_db_ward"})
	require.False(t, ok, "unknown condition must never qualify")
}

func TestDroppedBuffs_RecordOverwritePruneClearAndForget(t *testing.T) {
	cfg := configs.GetConfig()
	cfg.Touch.RenewOfferRounds = 15
	configs.SetConfigForTest(t, cfg)

	const uid = 99302
	t.Cleanup(func() { Forget(uid) })

	// Record two buffs at rounds 10 and 12; newest-first ordering.
	RecordDroppedBuff(uid, DroppedBuff{ConditionId: 10, Name: "Old", Line: "cast old"}, 10)
	RecordDroppedBuff(uid, DroppedBuff{ConditionId: 20, Name: "New", Line: "cast new"}, 12)

	got := DroppedBuffs(uid, 20)
	require.Len(t, got, 2)
	require.Equal(t, 20, got[0].ConditionId)
	require.Equal(t, uint64(12), got[0].Round)
	require.Equal(t, 10, got[1].ConditionId)

	// Re-recording ConditionId 10 overwrites in place with new round.
	RecordDroppedBuff(uid, DroppedBuff{ConditionId: 10, Name: "Old Refreshed", Line: "cast old"}, 22)
	got = DroppedBuffs(uid, 22)
	require.Len(t, got, 2)
	require.Equal(t, 10, got[0].ConditionId)
	require.Equal(t, uint64(22), got[0].Round)

	// Boundary: ConditionId 20 (round 12) is active at round 26 (26-12=14 < 15)
	// and pruned at round 27 (27-12=15 >= 15).
	require.Len(t, DroppedBuffs(uid, 26), 2)
	got = DroppedBuffs(uid, 27)
	require.Len(t, got, 1)
	require.Equal(t, 10, got[0].ConditionId)

	// Write-side pruning: recording a new buff at round 40 prunes round-22 entry.
	RecordDroppedBuff(uid, DroppedBuff{ConditionId: 30, Name: "Fresh", Line: "rally"}, 40)
	got = DroppedBuffs(uid, 40)
	require.Len(t, got, 1)
	require.Equal(t, 30, got[0].ConditionId)

	// ClearDroppedBuff removes one.
	RecordDroppedBuff(uid, DroppedBuff{ConditionId: 31, Name: "Second", Line: "warcry"}, 40)
	ClearDroppedBuff(uid, 30)
	got = DroppedBuffs(uid, 40)
	require.Len(t, got, 1)
	require.Equal(t, 31, got[0].ConditionId)

	// ClearDroppedBuffs removes all.
	ClearDroppedBuffs(uid)
	require.Empty(t, DroppedBuffs(uid, 40))

	// Forget clears all.
	RecordDroppedBuff(uid, DroppedBuff{ConditionId: 32, Name: "Third", Line: "rally"}, 40)
	Forget(uid)
	require.Empty(t, DroppedBuffs(uid, 40))

	// CAR A-004: ClearDroppedBuff also evicts same-family rivals (FamilyWard).
	const (
		wardLow  = 9310
		wardHigh = 9311
	)
	restoreFam := conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		wardLow:  {ConditionId: wardLow, Name: "Ward", TriggerCount: 5, RoundInterval: 1, Family: conditions.FamilyWard},
		wardHigh: {ConditionId: wardHigh, Name: "Bulwark", TriggerCount: 5, RoundInterval: 1, Family: conditions.FamilyWard},
	})
	t.Cleanup(restoreFam)
	RecordDroppedBuff(uid, DroppedBuff{ConditionId: wardLow, Name: "Ward", Line: "cast ward"}, 40)
	ClearDroppedBuff(uid, wardHigh)
	require.Empty(t, DroppedBuffs(uid, 40), "applying a stronger ward must clear the dropped weaker ward offer")
}
