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

func TestQualifiesRenewOffer(t *testing.T) {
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
	db, ok := QualifiesRenewOffer(u, events.EndedCondition{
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
	dbRally, ok := QualifiesRenewOffer(u, events.EndedCondition{
		ConditionId: condRally,
		Source:      "rally",
	})
	require.True(t, ok)
	require.Equal(t, "rally", dbRally.Line)

	dbWarcry, ok := QualifiesRenewOffer(u, events.EndedCondition{
		ConditionId: condWarcry,
		Source:      "warcry",
	})
	require.True(t, ok)
	require.Equal(t, "warcry", dbWarcry.Line)

	// Rejects: secret condition, harmful spell, unlearned spell, unknown spell,
	// non-spell/non-rhetoric potion, unknown condition.
	_, ok = QualifiesRenewOffer(u, events.EndedCondition{ConditionId: condSecret, SpellId: "test_db_ward"})
	require.False(t, ok, "secret condition must never qualify")

	_, ok = QualifiesRenewOffer(u, events.EndedCondition{ConditionId: condHidden, SpellId: "test_db_ward"})
	require.False(t, ok, "Hidden-flagged stealth condition (!Listed) must never qualify (CAR A-001)")

	_, ok = QualifiesRenewOffer(u, events.EndedCondition{ConditionId: condHarm, SpellId: "test_db_harm"})
	require.False(t, ok, "harmful spell must never qualify")

	_, ok = QualifiesRenewOffer(u, events.EndedCondition{ConditionId: condWard, SpellId: "test_db_unlearned"})
	require.False(t, ok, "unlearned spell must never qualify")

	_, ok = QualifiesRenewOffer(u, events.EndedCondition{ConditionId: condWard, SpellId: "no_such_spell"})
	require.False(t, ok, "unknown spell must never qualify")

	_, ok = QualifiesRenewOffer(u, events.EndedCondition{ConditionId: condPotion, Source: "potion"})
	require.False(t, ok, "potion must never qualify")

	_, ok = QualifiesRenewOffer(u, events.EndedCondition{ConditionId: 999999, SpellId: "test_db_ward"})
	require.False(t, ok, "unknown condition must never qualify")
}

func TestRenewOffers_RecordOverwritePruneClearAndForget(t *testing.T) {
	cfg := configs.GetConfig()
	cfg.Touch.RenewOfferRounds = 15
	configs.SetConfigForTest(t, cfg)

	const uid = 99302
	t.Cleanup(func() { Forget(uid) })

	// Record two buffs at rounds 10 and 12; newest-first ordering.
	RecordRenewOffer(uid, RenewOffer{ConditionId: 10, Name: "Old", Line: "cast old"}, 10)
	RecordRenewOffer(uid, RenewOffer{ConditionId: 20, Name: "New", Line: "cast new"}, 12)

	got := RenewOffers(uid, 20)
	require.Len(t, got, 2)
	require.Equal(t, 20, got[0].ConditionId)
	require.Equal(t, uint64(12), got[0].Round)
	require.Equal(t, 10, got[1].ConditionId)

	// Re-recording ConditionId 10 overwrites in place with new round.
	RecordRenewOffer(uid, RenewOffer{ConditionId: 10, Name: "Old Refreshed", Line: "cast old"}, 22)
	got = RenewOffers(uid, 22)
	require.Len(t, got, 2)
	require.Equal(t, 10, got[0].ConditionId)
	require.Equal(t, uint64(22), got[0].Round)

	// Boundary: ConditionId 20 (round 12) is active at round 26 (26-12=14 < 15)
	// and pruned at round 27 (27-12=15 >= 15).
	require.Len(t, RenewOffers(uid, 26), 2)
	got = RenewOffers(uid, 27)
	require.Len(t, got, 1)
	require.Equal(t, 10, got[0].ConditionId)

	// Write-side pruning: recording a new buff at round 40 prunes round-22 entry.
	RecordRenewOffer(uid, RenewOffer{ConditionId: 30, Name: "Fresh", Line: "rally"}, 40)
	got = RenewOffers(uid, 40)
	require.Len(t, got, 1)
	require.Equal(t, 30, got[0].ConditionId)

	// ClearDroppedBuff removes one.
	RecordRenewOffer(uid, RenewOffer{ConditionId: 31, Name: "Second", Line: "warcry"}, 40)
	ClearRenewOffer(uid, 30)
	got = RenewOffers(uid, 40)
	require.Len(t, got, 1)
	require.Equal(t, 31, got[0].ConditionId)

	// ClearDroppedBuffs removes all.
	ClearRenewOffers(uid)
	require.Empty(t, RenewOffers(uid, 40))

	// Forget clears all.
	RecordRenewOffer(uid, RenewOffer{ConditionId: 32, Name: "Third", Line: "rally"}, 40)
	Forget(uid)
	require.Empty(t, RenewOffers(uid, 40))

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
	RecordRenewOffer(uid, RenewOffer{ConditionId: wardLow, Name: "Ward", Line: "cast ward"}, 40)
	ClearRenewOffer(uid, wardHigh)
	require.Empty(t, RenewOffers(uid, 40), "applying a stronger ward must clear the dropped weaker ward offer")
}

func TestQualifiesActiveRenewOffer_RejectsPermanentAndDelegates(t *testing.T) {
	const (
		condWard  = 9321
		condRally = 9322
	)
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		condWard:  {ConditionId: condWard, Name: "Conviction Ward", TriggerCount: 5, RoundInterval: 1},
		condRally: {ConditionId: condRally, Name: "Rallied", TriggerCount: 5, RoundInterval: 1},
	}))
	t.Cleanup(spells.SeedSpellsForTest(map[string]*spells.SpellData{
		"test_act_ward": {
			SpellId:      "test_act_ward",
			Name:         "Conviction Ward",
			AttackType:   combatvocab.AttackNone,
			DamageType:   combatvocab.DamageNonHarm,
			Targeting:    combatvocab.TargetSingle,
			ConditionIds: []int{condWard},
		},
	}))

	u := users.NewTestUser(99321, "actuser", "ActUser", 99321)
	u.Character.SpellBook = map[string]int{"test_act_ward": 1}

	ro, ok := QualifiesActiveRenewOffer(u, condWard, "test_act_ward", "spell", false)
	require.True(t, ok)
	require.Equal(t, "cast test_act_ward", ro.Line)

	// Legacy saved spell condition (empty SpellId, Source "spell") resolves via known SpellBook.
	roLegacy, ok := QualifiesActiveRenewOffer(u, condWard, "", "spell", false)
	require.True(t, ok)
	require.Equal(t, "test_act_ward", roLegacy.SpellId)
	require.Equal(t, "cast test_act_ward", roLegacy.Line)

	_, ok = QualifiesActiveRenewOffer(u, condWard, "test_act_ward", "spell", true)
	require.False(t, ok, "permanent active conditions must never qualify as renewable")

	roRally, ok := QualifiesActiveRenewOffer(u, condRally, "", "rally", false)
	require.True(t, ok)
	require.Equal(t, "rally", roRally.Line)

	_, ok = QualifiesActiveRenewOffer(u, condRally, "", "rally", true)
	require.False(t, ok, "permanent rhetoric condition must not qualify")
}

func TestRenewTriggerSpec_BuildsServerOwnedBackQueuedTrigger(t *testing.T) {
	tr := RenewTriggerSpec(RenewOffer{
		ConditionId: 119,
		Name:        "Conviction Ward",
		SpellId:     "conviction_ward",
		Line:        "cast conviction_ward",
	})
	require.NotNil(t, tr)
	require.Equal(t, "condition-ended", tr.Source)
	require.Equal(t, "119", tr.Key)
	require.Equal(t, "Renew Conviction Ward", tr.Name)
	require.Equal(t, "cast conviction_ward", tr.ThenCmds)
	require.Equal(t, "back", tr.QueueMode)
	require.True(t, tr.Enabled)
}

func TestRecentRenewOffers_SessionScopedCapClearsAndLiveReverify(t *testing.T) {
	cfg := configs.GetConfig()
	cfg.Touch.RenewOfferRounds = 15
	configs.SetConfigForTest(t, cfg)

	const uid = 99325
	u := users.NewTestUser(uid, "recentuser", "RecentUser", uint64(uid))
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{uid: u}))
	t.Cleanup(func() { Forget(uid) })

	condSpecs := map[int]*conditions.ConditionSpec{}
	spellSpecs := map[string]*spells.SpellData{}
	u.Character.SpellBook = map[string]int{}
	for i := 1; i <= 10; i++ {
		cid := 9400 + i
		sid := "test_rec_spell_" + string(rune('a'+i-1))
		condSpecs[cid] = &conditions.ConditionSpec{ConditionId: cid, Name: "Effect " + string(rune('A'+i-1)), TriggerCount: 5, RoundInterval: 1}
		spellSpecs[sid] = &spells.SpellData{
			SpellId:    sid,
			Name:       "Effect " + string(rune('A'+i-1)),
			AttackType: combatvocab.AttackNone,
			DamageType: combatvocab.DamageNonHarm,
			Targeting:  combatvocab.TargetSingle,
		}
		u.Character.SpellBook[sid] = 1
	}
	t.Cleanup(conditions.SeedConditionsForTest(condSpecs))
	t.Cleanup(spells.SeedSpellsForTest(spellSpecs))

	// Record 10 offers across rounds 10..19.
	for i := 1; i <= 10; i++ {
		cid := 9400 + i
		sid := "test_rec_spell_" + string(rune('a'+i-1))
		RecordRenewOffer(uid, RenewOffer{ConditionId: cid, Name: condSpecs[cid].Name, SpellId: sid, Source: "spell", Line: "cast " + sid}, uint64(9+i))
	}

	// Past RenewOfferRounds (+50): touch deck RenewOffers is empty, but
	// RecentRenewOffers retains the 8 newest entries sorted newest-first.
	require.Empty(t, RenewOffers(uid, 70))
	recent := RecentRenewOffers(uid)
	require.Len(t, recent, RecentRenewOfferCap)
	require.Equal(t, 9410, recent[0].ConditionId)
	require.Equal(t, 9403, recent[len(recent)-1].ConditionId)

	// Unlearning a spell filters it out of RecentRenewOffers and prunes both maps (BAR A-003).
	delete(u.Character.SpellBook, "test_rec_spell_j") // cid 9410
	recent = RecentRenewOffers(uid)
	require.Len(t, recent, RecentRenewOfferCap-1)
	require.Equal(t, 9409, recent[0].ConditionId)

	// Re-applying condition 9409 filters it out and prunes both maps (BAR A-002).
	u.Character.Conditions.AddCondition(9409, false)
	recent = RecentRenewOffers(uid)
	require.Len(t, recent, RecentRenewOfferCap-2)
	require.Equal(t, 9408, recent[0].ConditionId)

	// ClearRenewOffer removes one; ClearRenewOffers clears all.
	ClearRenewOffer(uid, 9408)
	recent = RecentRenewOffers(uid)
	require.Len(t, recent, RecentRenewOfferCap-3)
	require.Equal(t, 9407, recent[0].ConditionId)

	ClearRenewOffers(uid)
	require.Empty(t, RecentRenewOffers(uid))
}
