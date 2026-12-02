package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seedMoveSpecies seeds the bodies the MoveAvailable tests stand on, ids 7350
// onward so they never meet the drift test's 7300 to 7314. SpeciesId 0 stays
// unseeded: a body with no parts.
func seedMoveSpecies(t *testing.T) {
	t.Helper()
	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{
		7350: {SpeciesId: 7350, Name: "move-human", BodyParts: []string{"arms", "hands", "legs"}},
		7351: {SpeciesId: 7351, Name: "move-clawed", BodyParts: []string{"legs", "mouth"}, NaturalAttack: items.Claws,
			BeastMoves: []string{"rake", "pounce"}},
		7352: {SpeciesId: 7352, Name: "move-basher", BodyParts: []string{"arms", "legs"}, NaturalBash: true},
		7353: {SpeciesId: 7353, Name: "move-hands-clawed", BodyParts: []string{"arms", "hands", "legs"}, NaturalAttack: items.Claws,
			BeastMoves: []string{"rake"}},
	}))
}

// moveThrowable is a one-use throwable flask.
func moveThrowable(id int) items.Item {
	return items.Item{ItemId: id, Uses: 1, Spec: &items.ItemSpec{
		ItemId: id, Name: "test flask", Type: items.Object, Subtype: items.Throwable, Uses: 1,
	}}
}

// moveArrows is a bundle of arrows driftBow can chamber.
func moveArrows() items.Item {
	return items.Item{ItemId: 2, Uses: 10, Spec: &items.ItemSpec{
		ItemId: 2, Name: "arrows", Type: items.Ammo, AmmoTag: "arrows",
	}}
}

// K3: the table, pinned whole in K6's order with throw before the two
// mutations, so a new move or a changed button word is a deliberate change.
// Each word fits the deck's two lines of six characters; the client
// hyphenates Grapple and Throttle.
func TestPlayerMoves_TheTable(t *testing.T) {
	require.Equal(t, []PlayerMove{
		{Verb: `fire`, Label: `Fire`, Aim: MoveAimNamed},
		{Verb: `bash`, Label: `Bash`, Aim: MoveAimFoe},
		{Verb: `trip`, Label: `Trip`, Aim: MoveAimFoe},
		{Verb: `kick`, Label: `Kick`, Aim: MoveAimFoe},
		{Verb: `grapple`, Label: `Grapple`, Aim: MoveAimFoe},
		{Verb: `pounce`, Label: `Pounce`, Aim: MoveAimFoe},
		{Verb: `maul`, Label: `Maul`, Aim: MoveAimFoe},
		{Verb: `rake`, Label: `Rake`, Aim: MoveAimFoe},
		{Verb: `gore`, Label: `Gore`, Aim: MoveAimFoe},
		{Verb: `throttle`, Label: `Throttle`, Aim: MoveAimFoe},
		{Verb: `drain`, Label: `Drain`, Aim: MoveAimFoe},
		{Verb: `throw`, Label: `Throw`, Aim: MoveAimItem},
		{Verb: `venom-coat`, Label: `Venom coat`, Aim: MoveAimNone},
		{Verb: `cocoon`, Label: `Cocoon`, Aim: MoveAimNone},
	}, PlayerMoves)
}

// K3, K4, D13: PlayerMoveFor finds every move in the table and nothing
// else: no Rhetoric verb, and none of the variants Kick and Trip run.
func TestPlayerMoveFor_FindsEveryMoveAndNoOther(t *testing.T) {
	for _, m := range PlayerMoves {
		got, ok := PlayerMoveFor(m.Verb)
		require.True(t, ok, m.Verb)
		require.Equal(t, m, got)
	}
	for _, verb := range []string{`taunt`, `rally`, `warcry`, `stomp`, `knee`, `tailsweep`, `attack`, ``} {
		_, ok := PlayerMoveFor(verb)
		assert.False(t, ok, "%q is not a player special move", verb)
	}
}

// K5: every move in the table has an availability check, and so does every
// verb CommandIsReady gates except rally and warcry, whose only gates are
// state (the condition already held).
func TestMoveAvailable_EveryMoveAndReadinessVerbHasACheck(t *testing.T) {
	for _, m := range PlayerMoves {
		_, ok := moveAvailability[m.Verb]
		assert.True(t, ok, "PlayerMoves verb %q has no availability check", m.Verb)
	}
	for verb := range specialMoveVerbs {
		if verb == `rally` || verb == `warcry` {
			continue
		}
		_, ok := moveAvailability[verb]
		assert.True(t, ok, "CommandIsReady verb %q has no availability check", verb)
	}
}

// K5: availability is the body, the species, a ranged weapon with something
// to shoot, a throwable carried, a mutation owned, and (taunt) a voice.
func TestMoveAvailable_ReadsTheBodyTheGearAndTheMutations(t *testing.T) {
	seedMoveSpecies(t)
	t.Cleanup(seedConditionsForTest())
	asSpecies := func(id int) func(*mobs.Mob) { return func(m *mobs.Mob) { m.Character.SpeciesId = id } }
	cases := []struct {
		name  string
		verb  string
		setup func(*mobs.Mob)
		want  bool
	}{
		{"kick with legs", `kick`, asSpecies(7350), true},
		{"kick with no legs", `kick`, nil, false},
		{"trip with legs", `trip`, asSpecies(7350), true},
		{"grapple with arms", `grapple`, asSpecies(7350), true},
		{"grapple with no arms", `grapple`, asSpecies(7351), false},
		{"bash with no shield", `bash`, asSpecies(7350), false},
		{"bash by nature", `bash`, asSpecies(7352), true},
		{"rake for a listed handless beast", `rake`, asSpecies(7351), true},
		{"rake with hands", `rake`, asSpecies(7353), false},
		{"pounce for a listed legged beast", `pounce`, asSpecies(7351), true},
		{"maul not listed", `maul`, asSpecies(7351), false},
		{"drain not listed", `drain`, asSpecies(7351), false},
		{"fire with a loaded bow", `fire`, func(m *mobs.Mob) { m.Character.Equipment.Weapon = driftBow(true) }, true},
		{"fire with an empty bow and arrows", `fire`, func(m *mobs.Mob) {
			m.Character.Equipment.Weapon = driftBow(false)
			m.Character.Items = []items.Item{moveArrows()}
		}, true},
		{"fire with an empty bow and no arrows", `fire`, func(m *mobs.Mob) { m.Character.Equipment.Weapon = driftBow(false) }, false},
		{"fire with no bow", `fire`, nil, false},
		{"throw with a flask in the pack", `throw`, func(m *mobs.Mob) { m.Character.Items = []items.Item{moveThrowable(9301)} }, true},
		{"throw with a flask in the bandolier", `throw`, func(m *mobs.Mob) { m.Character.PotionItems = []items.Item{moveThrowable(9302)} }, true},
		{"throw with nothing to throw", `throw`, func(m *mobs.Mob) { m.Character.Items = []items.Item{moveArrows()} }, false},
		{"venom-coat owned", `venom-coat`, func(m *mobs.Mob) { m.Character.Mutations = map[string]int{`venom-coat`: 1} }, true},
		{"venom-coat not owned", `venom-coat`, nil, false},
		{"cocoon owned", `cocoon`, func(m *mobs.Mob) { m.Character.Mutations = map[string]int{`cocoon`: 1} }, true},
		{"cocoon not owned", `cocoon`, func(m *mobs.Mob) { m.Character.Mutations = map[string]int{`venom-coat`: 1} }, false},
		{"taunt with a voice", `taunt`, nil, true},
		{"taunt silenced", `taunt`, func(m *mobs.Mob) { _ = m.Character.AddCondition(readinessSilencedConditionId, true) }, false},
		{"a verb with no availability check (rally)", `rally`, nil, false},
		{"an unknown verb", `dance`, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestMob(t, tc.setup)
			assert.Equal(t, tc.want, MoveAvailable(&MobActor{Mob: m}, tc.verb))
		})
	}
	assert.False(t, MoveAvailable(nil, `kick`), "no actor, no move")
}

// K5: availability never reads the fight, the target, the cooldown or what
// the character is busy with. CommandIsReady still reads all four.
func TestMoveAvailable_IgnoresCombatCooldownAndActing(t *testing.T) {
	seedMoveSpecies(t)
	m := newTestMob(t, func(m *mobs.Mob) {
		m.Character.SpeciesId = 7350
		m.Character.EndAggro()
		m.Character.Cooldowns = characters.Cooldowns{"special-move": 3}
		setCraftingForTest(m)
	})
	actor := &MobActor{Mob: m}
	require.False(t, m.Character.IsInCombat(), "premise: out of combat")
	for _, verb := range []string{`kick`, `trip`, `grapple`} {
		assert.True(t, MoveAvailable(actor, verb), verb)
		assert.False(t, CommandIsReady(actor, verb), verb)
	}
}

// K5, one gate in one place: whatever CommandIsReady calls ready is
// available, for every verb both answer, on bodies that make most moves
// ready. A gate that drifted between the two would show here.
func TestMoveAvailable_EveryReadyMoveIsAvailable(t *testing.T) {
	seedMoveSpecies(t)
	t.Cleanup(seedConditionsForTest())
	t.Cleanup(func() { mobs.SetInstanceForTest(260, nil) })
	inFightAs := func(id int, more func(*mobs.Mob)) func(*mobs.Mob) {
		return func(m *mobs.Mob) {
			m.Character.SpeciesId = id
			setDriftAggroMobTarget(m, 260)
			if more != nil {
				more(m)
			}
		}
	}
	fixtures := map[string]func(*mobs.Mob){
		"no body":      inFightAs(0, nil),
		"human":        inFightAs(7350, nil),
		"clawed":       inFightAs(7351, nil),
		"basher":       inFightAs(7352, nil),
		"hands-clawed": inFightAs(7353, nil),
		"bowman":       inFightAs(7350, func(m *mobs.Mob) { m.Character.Equipment.Weapon = driftBow(true) }),
	}
	ready := 0
	for name, setup := range fixtures {
		for verb := range specialMoveVerbs {
			if _, ok := moveAvailability[verb]; !ok {
				continue // rally, warcry
			}
			m := newTestMob(t, setup)
			actor := &MobActor{Mob: m}
			if CommandIsReady(actor, verb) {
				ready++
				assert.True(t, MoveAvailable(actor, verb), "%s: %s is ready, so it must be available", name, verb)
			}
		}
	}
	require.Greater(t, ready, 8, "the fixtures must make enough moves ready for this check to mean something")
}
