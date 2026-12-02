package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/assert"
)

// hostileGraceConditionId is a test condition carrying NoAggroTarget.
const hostileGraceConditionId = 9712

// hostileFixture builds a mob out of combat (newTestMob, then EndAggro) and
// player 41, an Elf, and lets each case shape them.
func hostileFixture(t *testing.T, mobSetup func(*mobs.Mob), userSetup func(*users.UserRecord)) (*mobs.Mob, *users.UserRecord) {
	t.Helper()
	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{7401: {SpeciesId: 7401, Name: "Elf"}}))
	// A TriggerCount of 0 would add the record already expired (TriggersLeft
	// 0), which HasFlag skips, so the grace would never hold.
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		hostileGraceConditionId: {ConditionId: hostileGraceConditionId, Name: "Test Grace", TriggerCount: 10,
			Flags: []conditions.Flag{conditions.NoAggroTarget}},
	}))
	m := newTestMob(t, func(m *mobs.Mob) { m.Character.EndAggro() })
	if mobSetup != nil {
		mobSetup(m)
	}
	u := users.NewTestUser(41, "hostile", "Hostilia", 0)
	u.Character.SpeciesId = 7401
	if userSetup != nil {
		userSetup(u)
	}
	return m, u
}

// K14: hostile to you is already fighting you, or the rule a mob uses to
// pick a fight with you (mobcommands.LookForTrouble).
func TestHostileTo(t *testing.T) {
	cases := []struct {
		name string
		mob  func(*mobs.Mob)
		user func(*users.UserRecord)
		want bool
	}{
		{"already fighting you, even with no grudge and no will to fight",
			func(m *mobs.Mob) { m.NonCombatant = true; m.Character.SetAggro(41, 0, characters.DefaultAttack) }, nil, true},
		{"fighting someone else, with no grudge against you",
			func(m *mobs.Mob) { m.Character.SetAggro(0, 999, characters.DefaultAttack) }, nil, false},
		{"fighting someone else, and would attack you on sight",
			func(m *mobs.Mob) { m.AutoAggro = true; m.Character.SetAggro(0, 999, characters.DefaultAttack) }, nil, true},
		{"attacks players on sight", func(m *mobs.Mob) { m.AutoAggro = true }, nil, true},
		{"hates your species", func(m *mobs.Mob) { m.Hates = []string{"elf"} }, nil, true},
		{"no reason to fight you", nil, nil, false},
		{"a non-combatant", func(m *mobs.Mob) { m.AutoAggro = true; m.NonCombatant = true }, nil, false},
		{"charmed", func(m *mobs.Mob) { m.AutoAggro = true; m.Character.Charmed = characters.NewCharm(41, -1, "") }, nil, false},
		{"you are under respawn grace", func(m *mobs.Mob) { m.AutoAggro = true },
			func(u *users.UserRecord) { _ = u.Character.AddCondition(hostileGraceConditionId, false) }, false},
		{"your species is unknown", func(m *mobs.Mob) { m.AutoAggro = true },
			func(u *users.UserRecord) { u.Character.SpeciesId = 7499 }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, u := hostileFixture(t, tc.mob, tc.user)
			assert.Equal(t, tc.want, HostileTo(m, u))
		})
	}
}

// K14: a faction at peace with you (TierWarm or better) never picks a fight;
// at neutral the same mob does.
func TestHostileTo_AFactionAtPeace(t *testing.T) {
	seedTheftFaction(t)
	m, u := hostileFixture(t, func(m *mobs.Mob) {
		m.AutoAggro = true
		m.Groups = []string{"thornwall_citizens"}
	}, nil)
	assert.True(t, HostileTo(m, u), "premise: at neutral the mob attacks")
	factions.SetRep("thornwall_citizens", u.UserId, 30)
	assert.False(t, HostileTo(m, u))
}

// No mob or no player is never hostile; a mob fighting another mob is not
// fighting a player record that has no id.
func TestHostileTo_Edges(t *testing.T) {
	m, u := hostileFixture(t, func(m *mobs.Mob) { m.Character.SetAggro(0, 999, characters.DefaultAttack) }, nil)
	assert.False(t, HostileTo(nil, u))
	assert.False(t, HostileTo(m, nil))
	u.UserId = 0
	assert.False(t, HostileTo(m, u))
}
