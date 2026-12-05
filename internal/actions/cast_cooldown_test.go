package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/stretchr/testify/assert"
)

// conjureShapedSpell seeds a spell shaped like the shipped conjure-fire: a
// corpse-free summon (SummonMobId set, SummonRequiresCorpse false).
func conjureShapedSpell(t *testing.T, id string) *spells.SpellData {
	t.Helper()
	sd, cleanup := seedTestSpell(id, combatvocab.NonHarm(combatvocab.TargetSelf), 4)
	t.Cleanup(cleanup)
	sd.SummonMobId = 313
	return sd
}

func castReadyFor(t *testing.T, sd *spells.SpellData, cooldowns characters.Cooldowns) ReadinessResult {
	t.Helper()
	actor, char, _ := newCastActor()
	char.SpellBook[sd.SpellId] = 1
	char.Conviction = 1000
	char.Cooldowns = cooldowns
	return ActionReadiness(actor, "cast "+sd.SpellId)
}

// A Conjure spell claims the `conjure` key in InitiateCast, so readiness must
// read that key: deferred while it runs, ready while only special-move runs
// (owner 2026-12-05 E4).
func TestCastReadiness_ConjureReadsItsOwnCooldown(t *testing.T) {
	sd := conjureShapedSpell(t, "conjure-fire")

	r := castReadyFor(t, sd, characters.Cooldowns{"conjure": 5})
	assert.Equal(t, ActionDeferred, r.Status)
	assert.Equal(t, "conjure cooldown", r.Reason)

	r = castReadyFor(t, sd, characters.Cooldowns{"special-move": 5})
	assert.Equal(t, ActionReady, r.Status, "special-move cooling must not defer a conjure")
}

func TestCastReadiness_RegularSpellStillReadsSpecialMove(t *testing.T) {
	sd, cleanup := seedTestSpell("conviction-spike", combatvocab.NonHarm(combatvocab.TargetSingle), 4)
	defer cleanup()

	r := castReadyFor(t, sd, characters.Cooldowns{"special-move": 5})
	assert.Equal(t, ActionDeferred, r.Status)
	assert.Equal(t, "special-move cooldown", r.Reason)

	r = castReadyFor(t, sd, characters.Cooldowns{"conjure": 5})
	assert.Equal(t, ActionReady, r.Status)
}

func TestCastCooldown_KeyPerSpellKind(t *testing.T) {
	conj := &spells.SpellData{SummonMobId: 313}
	raise := &spells.SpellData{SummonMobId: 313, SummonRequiresCorpse: true}
	plain := &spells.SpellData{}

	k, _ := CastCooldown(conj)
	assert.Equal(t, "conjure", k)
	k, _ = CastCooldown(raise)
	assert.Equal(t, SpecialMoveCooldownTag, k)
	k, _ = CastCooldown(plain)
	assert.Equal(t, SpecialMoveCooldownTag, k)
}
