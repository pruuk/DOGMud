package gmcp

import (
	"encoding/json"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func seedConditionsPanelFixtures(t *testing.T) (condWard, condRally, condBleed int) {
	t.Helper()
	condWard = 9501
	condRally = 9502
	condBleed = 9503
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		condWard:  {ConditionId: condWard, Name: "Conviction Ward", Description: "A ward of steadfast resolve.", TriggerCount: 10, RoundInterval: 1, Family: conditions.FamilyWard},
		condRally: {ConditionId: condRally, Name: "Rallied", Description: "Steeled for battle.", TriggerCount: 10, RoundInterval: 1},
		condBleed: {ConditionId: condBleed, Name: "Bleeding", Description: "Losing blood.", TriggerCount: 5, RoundInterval: 1},
	}))
	t.Cleanup(spells.SeedSpellsForTest(map[string]*spells.SpellData{
		"test_cp_ward": {
			SpellId:    "test_cp_ward",
			Name:       "Conviction Ward",
			AttackType: combatvocab.AttackNone,
			DamageType: combatvocab.DamageNonHarm,
			Targeting:  combatvocab.TargetSingle,
		},
	}))
	return condWard, condRally, condBleed
}

func TestBuildConditionsPayload_RenewabilityAndNilGuards(t *testing.T) {
	condWard, condRally, condBleed := seedConditionsPanelFixtures(t)

	const uid = 99511
	u := users.NewTestUser(uid, "cpuser", "CPUser", uint64(uid))
	u.Character.SpellBook = map[string]int{"test_cp_ward": 1}

	// Active non-permanent known spell.
	require.True(t, u.Character.Conditions.AddCondition(condWard, false))
	for _, c := range u.Character.GetConditions() {
		if c.ConditionId == condWard {
			c.SpellId = "test_cp_ward"
			c.Source = "spell"
		}
	}
	// Active non-permanent rally.
	require.True(t, u.Character.Conditions.AddCondition(condRally, false))
	for _, c := range u.Character.GetConditions() {
		if c.ConditionId == condRally {
			c.Source = "rally"
		}
	}
	// Active debuff (not renewable).
	require.True(t, u.Character.Conditions.AddCondition(condBleed, false))

	got := buildConditionsPayload(u.Character, u)
	require.Equal(t, condWard, got["Conviction Ward"].Id)
	require.True(t, got["Conviction Ward"].Renewable)
	require.Equal(t, "cast test_cp_ward", got["Conviction Ward"].RenewCmd)

	require.Equal(t, condRally, got["Rallied"].Id)
	require.True(t, got["Rallied"].Renewable)
	require.Equal(t, "rally", got["Rallied"].RenewCmd)

	require.Equal(t, condBleed, got["Bleeding"].Id)
	require.False(t, got["Bleeding"].Renewable)
	require.Empty(t, got["Bleeding"].RenewCmd)

	// Permanent condition must NOT be marked renewable.
	for _, c := range u.Character.GetConditions() {
		if c.ConditionId == condWard {
			c.Permanent = true
		}
	}
	gotPerm := buildConditionsPayload(u.Character, u)
	require.Equal(t, condWard, gotPerm["Conviction Ward"].Id)
	require.False(t, gotPerm["Conviction Ward"].Renewable)
	require.Empty(t, gotPerm["Conviction Ward"].RenewCmd)

	// Nil user skips renew qualification without panicking.
	gotNilUser := buildConditionsPayload(u.Character, nil)
	require.Equal(t, condRally, gotNilUser["Rallied"].Id)
	require.False(t, gotNilUser["Rallied"].Renewable)

	// Nil character returns empty map without panicking.
	require.Empty(t, buildConditionsPayload(nil, u))
}

func TestBuildRecentConditionsPayload_NewestFirstEmptySliceAndUnlearned(t *testing.T) {
	condWard, condRally, _ := seedConditionsPanelFixtures(t)
	const uid = 99512
	u := users.NewTestUser(uid, "cpuser2", "CPUser2", uint64(uid))
	u.Character.SpellBook = map[string]int{"test_cp_ward": 1}
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{uid: u}))
	t.Cleanup(func() { buttons.Forget(uid) })

	// Empty state marshals as JSON [] (never null), standalone and on full Char.
	empty := buildRecentConditionsPayload(u)
	require.NotNil(t, empty)
	b, err := json.Marshal(empty)
	require.NoError(t, err)
	require.Equal(t, "[]", string(b))

	full := GMCPCharModule_Payload{RecentConditions: &empty}
	fb, err := json.Marshal(full)
	require.NoError(t, err)
	require.Contains(t, string(fb), `"RecentConditions":[]`)

	buttons.RecordRenewOffer(uid, buttons.RenewOffer{
		ConditionId: condWard, Name: "Conviction Ward", SpellId: "test_cp_ward", Source: "spell", Line: "cast test_cp_ward",
	}, 10)
	buttons.RecordRenewOffer(uid, buttons.RenewOffer{
		ConditionId: condRally, Name: "Rallied", Source: "rally", Line: "rally",
	}, 12)

	recent := buildRecentConditionsPayload(u)
	require.Len(t, recent, 2)
	require.Equal(t, condRally, recent[0].Id)
	require.Equal(t, "Steeled for battle.", recent[0].Description)
	require.Equal(t, "rally", recent[0].RenewCmd)
	require.Equal(t, condWard, recent[1].Id)
	require.Equal(t, "A ward of steadfast resolve.", recent[1].Description)
	require.Equal(t, "cast test_cp_ward", recent[1].RenewCmd)

	// Unlearning the spell omits it from RecentConditions (BAR A-003).
	delete(u.Character.SpellBook, "test_cp_ward")
	recent = buildRecentConditionsPayload(u)
	require.Len(t, recent, 1)
	require.Equal(t, condRally, recent[0].Id)
}

func TestCharConditionsRenewTrigger_ActiveRecentAndGuards(t *testing.T) {
	condWard, condRally, condBleed := seedConditionsPanelFixtures(t)
	cfg := configs.GetConfig()
	cfg.Network.MaxAutomationTriggers = 10
	configs.SetConfigForTest(t, cfg)

	const uid = 99513
	u := users.NewTestUser(uid, "cpuser3", "CPUser3", uint64(uid))
	u.Character.SpellBook = map[string]int{"test_cp_ward": 1}
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{uid: u}))
	t.Cleanup(func() { buttons.Forget(uid) })

	// Stacked mixed-source active condition: first instance non-qualifying,
	// second instance qualifying -> must accept the qualifying instance.
	u.Character.Conditions.List = append(u.Character.Conditions.List,
		&conditions.Condition{ConditionId: condWard, Source: "potion", TriggersLeft: 5},
		&conditions.Condition{ConditionId: condWard, SpellId: "test_cp_ward", Source: "spell", TriggersLeft: 5},
	)

	mod := &GMCPModule{}
	sendOp := func(condId int) {
		payload, _ := json.Marshal(map[string]int{"condition_id": condId})
		mod.handleCharOp(GMCPCharOp{
			ConnectionId: u.ConnectionId(),
			Command:      `Char.Conditions.RenewTrigger`,
			Payload:      payload,
		})
	}

	// Active renewable creates server-owned back-queued trigger.
	sendOp(condWard)
	require.Len(t, u.Triggers, 1)
	require.Equal(t, "condition-ended", u.Triggers[0].Source)
	require.Equal(t, "9501", u.Triggers[0].Key)
	require.Equal(t, "cast test_cp_ward", u.Triggers[0].ThenCmds)
	require.Equal(t, "back", u.Triggers[0].QueueMode)

	// Repeat deduplicates (no second trigger).
	sendOp(condWard)
	require.Len(t, u.Triggers, 1)

	// Recently expired condition (not active) falls back to RecentRenewOffers.
	buttons.RecordRenewOffer(uid, buttons.RenewOffer{
		ConditionId: condRally, Name: "Rallied", Source: "rally", Line: "rally",
	}, 20)
	sendOp(condRally)
	require.Len(t, u.Triggers, 2)
	require.Equal(t, "9502", u.Triggers[1].Key)
	require.Equal(t, "rally", u.Triggers[1].ThenCmds)

	// Non-renewable debuff and unheld/invalid IDs are refused cleanly.
	require.True(t, u.Character.Conditions.AddCondition(condBleed, false))
	sendOp(condBleed)
	sendOp(999999)
	sendOp(0)
	require.Len(t, u.Triggers, 2)
}

func TestRecentConditionsPush_FreshPayloadOnExpiryAndClear(t *testing.T) {
	condWard, _, _ := seedConditionsPanelFixtures(t)
	const uid = 99514
	u := users.NewTestUser(uid, "cpuser4", "CPUser4", uint64(uid))
	u.Character.SpellBook = map[string]int{"test_cp_ward": 1}
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{uid: u}))
	t.Cleanup(func() { buttons.Forget(uid) })

	g := &GMCPCharModule{}

	// Post-mutation expiry: RecordRenewOffer precedes ConditionsEnded.
	buttons.RecordRenewOffer(uid, buttons.RenewOffer{
		ConditionId: condWard, Name: "Conviction Ward", SpellId: "test_cp_ward", Source: "spell", Line: "cast test_cp_ward",
	}, 30)
	raw, name := g.GetCharNode(u, `Char.RecentConditions`)
	require.Equal(t, `Char.RecentConditions`, name)
	b, err := json.Marshal(raw)
	require.NoError(t, err)
	require.Contains(t, string(b), `"renew_cmd":"cast test_cp_ward"`)

	// After ClearRenewOffer (re-cast / NoRenew) or ClearRenewOffers (death),
	// Char.RecentConditions marshals as empty [].
	buttons.ClearRenewOffer(uid, condWard)
	raw2, _ := g.GetCharNode(u, `Char.RecentConditions`)
	b2, err := json.Marshal(raw2)
	require.NoError(t, err)
	require.Equal(t, "[]", string(b2))

	// End-to-end buildAndSendGMCPPayload must preserve canonical
	// "Char.RecentConditions" module casing (CAR A-001).
	gmcpModule.cache.Add(u.ConnectionId(), GMCPSettings{GMCPAccepted: true, HelloReceived: true})
	t.Cleanup(func() { gmcpModule.cache.Remove(u.ConnectionId()) })
	buttons.RecordRenewOffer(uid, buttons.RenewOffer{
		ConditionId: condWard, Name: "Conviction Ward", SpellId: "test_cp_ward", Source: "spell", Line: "cast test_cp_ward",
	}, 31)
	events.DrainQueuedByTypeForTest(`GMCPOut`)
	g.buildAndSendGMCPPayload(GMCPCharUpdate{
		UserId:     uid,
		Identifier: `Char.Conditions, Char.RecentConditions`,
	})
	outs := events.DrainQueuedByTypeForTest(`GMCPOut`)
	var sawRecent bool
	for _, ev := range outs {
		out, ok := ev.(GMCPOut)
		if !ok || out.UserId != uid {
			continue
		}
		if out.Module == `Char.RecentConditions` {
			sawRecent = true
			mb, merr := json.Marshal(out.Payload)
			require.NoError(t, merr)
			require.Contains(t, string(mb), `"renew_cmd":"cast test_cp_ward"`)
		}
	}
	require.True(t, sawRecent, "buildAndSendGMCPPayload must emit canonical Char.RecentConditions module")
}
