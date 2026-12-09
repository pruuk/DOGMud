package usercommands

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// knowsShippedSpells loads the shipped spells and gives user the ones
// named, with spellcasting and manifestation trained and conviction to
// spare, so CastReadiness reads each Ready. Everything is put back at
// cleanup.
func knowsShippedSpells(t *testing.T, user *users.UserRecord, ids ...string) {
	t.Helper()
	t.Cleanup(spells.SeedSpellsForTest(nil))
	cfg := configs.GetConfig()
	cfg.FilePaths.DataFiles = configs.ConfigString(tier5World)
	configs.SetConfigForTest(t, cfg)
	spells.LoadSpellFiles()
	c := user.Character
	book, sk, conv, cool := c.SpellBook, c.Skills, c.Conviction, c.Cooldowns
	t.Cleanup(func() { c.SpellBook, c.Skills, c.Conviction, c.Cooldowns = book, sk, conv, cool })
	c.SpellBook = map[string]int{}
	for _, id := range ids {
		require.NotNil(t, spells.GetSpell(id), "premise: %s ships", id)
		c.SpellBook[id] = 1
	}
	c.Skills = map[string]int{string(skills.Spellcasting): 5, string(skills.Manifestation): 5}
	c.Conviction = 10000
	c.Cooldowns = characters.Cooldowns{}
}

// castLevel is Cast's level on ctx: the tap's (long false) or the long
// press's, at path.
func castLevel(t *testing.T, ctx *buttons.Context, long bool, path ...string) []buttons.Item {
	t.Helper()
	lf, ok := castProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleCast, Long: long, Path: path})
	require.True(t, ok, "the level at %v builds", path)
	return lf.Items
}

// keysIn are items' keys in their order.
func keysIn(items []buttons.Item) []string {
	out := []string{}
	for _, it := range items {
		out = append(out, it.Key)
	}
	return out
}

// sitDown seats user and stands them up again at cleanup.
func sitDown(t *testing.T, user *users.UserRecord) {
	t.Helper()
	c := user.Character
	orig := c.Position
	c.Position = position.NewMachine()
	t.Cleanup(func() { c.Position = orig })
	require.NoError(t, c.Position.TransitionToSitting(state.TransitionReason{Trigger: "test"}))
}

// M1: a player who knows no castable spell, with every Rhetoric move greyed
// (both shouts on, silenced), sees Cast dimmed. Rally and Warcry stay
// listed (owner ruling 2026-12-05, "Grey while active"), so its tap still
// opens the schools: Rhetoric alone.
func TestCast_FaceIsDimWithNoSpell(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user)
	noRhetoric(t, user)
	face, ok := castProvider{}.Face(interactCtx(user, room))
	require.True(t, ok)
	require.Equal(t, buttons.Face{Label: "Cast", Dim: true, Opens: true}, face)
	require.Equal(t, []string{"rhetoric"}, keysIn(castLevel(t, interactCtx(user, room), false)))
}

// M1: a spell CastReadiness rejects (no skill to cast it) is not castable,
// so it neither lists nor lights the face.
func TestCast_ASpellWithoutItsSkillIsLeftOut(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	noRhetoric(t, user)
	user.Character.Skills = map[string]int{}
	face, _ := castProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Dim)
}

// M1, M2, E2: the schools level lists only the schools in which the player
// knows a castable spell, in the deck's order, each a short word over its
// glyph with the full name for a screen reader.
func TestCast_TheSchoolsLeaveOutASchoolWithNoSpell(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "heal", "conviction-spike", "mind-spike")
	schools := castLevel(t, interactCtx(user, room), true)
	require.Equal(t, []string{"elemental", "mental", "vital", "rhetoric"}, keysIn(schools))
	el := byKey(schools)["elemental"]
	require.Equal(t, "Elem", el.Label)
	require.Equal(t, "Elemental", el.Aria)
	require.Equal(t, "art:schools/elemental", el.Icon)
	require.True(t, el.Opens)
	require.Equal(t, "elemental", el.Sub)
}

// E2, E5: Elemental lists Spike by its word over its glyph, its full name
// for a screen reader.
func TestCast_ElementalShowsSpike(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike", "sparks", "heal")
	spells := castLevel(t, interactCtx(user, room), true, "elemental")
	require.Equal(t, []string{"sparks", "conviction-spike"}, keysIn(spells), "by name: Conviction Sparks, then Conviction Spike")
	spike := byKey(spells)["conviction-spike"]
	require.Equal(t, "Spike", spike.Label)
	require.Equal(t, "Conviction Spike", spike.Aria)
	require.Equal(t, "art:spells/conviction-spike", spike.Icon)
	require.False(t, spike.Dim)
	require.NotNil(t, spike.Holds)
	require.True(t, spike.Holds(interactCtx(user, room)))
}

// Readiness: a spell whose cooldown runs is dim; a forgotten one is stale.
func TestCast_ASpellCoolingIsDimAndAForgottenOneIsStale(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	user.Character.Cooldowns = characters.Cooldowns{actions.SpecialMoveCooldownTag: 3}
	spike := byKey(castLevel(t, interactCtx(user, room), true, "elemental"))["conviction-spike"]
	require.True(t, spike.Dim, "Deferred: dim")
	delete(user.Character.SpellBook, "conviction-spike")
	require.False(t, spike.Holds(interactCtx(user, room)), "forgotten: the press is stale")
}

// E8: the face wears the hazard edge while sitting puts a cast at risk, and
// not while standing.
func TestCast_TheFaceWarnsWhileSitting(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	face, _ := castProvider{}.Face(interactCtx(user, room))
	require.Equal(t, "", face.Warn, "standing: no hazard")
	sitDown(t, user)
	face, _ = castProvider{}.Face(interactCtx(user, room))
	require.Equal(t, "position", face.Warn)
}

// M6: with no cast started the tap opens the schools, and the face has no
// corner mark (the long press would open the same level).
func TestCast_WithNoRecordTheTapOpensTheSchools(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	face, _ := castProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens)
	require.False(t, face.Long)
	require.False(t, face.Dim)
	_, acts := castProvider{}.Line(interactCtx(user, room), false)
	require.False(t, acts)
	require.Equal(t, []string{"elemental", "rhetoric"}, keysIn(castLevel(t, interactCtx(user, room), false)))
}

// E3, M6: the tap repeats the last cast started at its target while that
// target is here and legal; the long press opens the schools.
func TestCast_TheTapRepeatsARecordedCast(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	makeHostile(t, 100, false) // so Attack's tap rule would name no one
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "conviction-spike", Target: "#100"})
	face, _ := castProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Opens, "the tap acts")
	require.True(t, face.Long)
	require.True(t, face.LongOpens)
	line, ok := castProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "cast conviction-spike #100", line)
}

// M6: a target no longer here makes the tap do what the spell's own tap
// does: with one hostile creature here, cast at it. With none (a calm
// creature in the list), where the spell's tap would open its list, the
// repeat sends the bare cast and the face keeps its shape (owner ruling
// 2026-12-05, "A is the right move").
func TestCast_AStaleTargetFallsBackToTheSpellsTap(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "conviction-spike", Target: "#999"})
	line, ok := castProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "cast conviction-spike #100", line, "the Skeleton is the one hostile creature")

	makeHostile(t, 100, false)
	face, _ := castProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Opens, "no hostile creature: the repeat stays, its tap the bare cast")
	require.True(t, face.Long)
	line, ok = castProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "cast conviction-spike", line)
}

// M6: an area spell repeats with no target; a forgotten spell repeats
// nothing and the tap opens the schools.
func TestCast_AnAreaSpellRepeatsBareAndAForgottenOneOpens(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "sparks", "conviction-spike")
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "sparks"})
	line, ok := castProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "cast sparks", line)

	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "heal"})
	face, _ := castProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens)
	require.False(t, face.Long)
}

// M14, D30: on a screen reader the face has no corner mark, its tap opens
// the schools, and that level starts with the repeat.
func TestCast_AScreenReaderRepeatsFromTheTapLevel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	ctx := func() *buttons.Context {
		c := interactCtx(user, room)
		c.ScreenReader = true
		return c
	}
	face, _ := castProvider{}.Face(ctx())
	require.True(t, face.Opens)
	require.False(t, face.Long)
	require.Equal(t, []string{"elemental", "rhetoric"}, keysIn(castLevel(t, ctx(), false)), "no record: no repeat item")

	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "conviction-spike", Target: "#100"})
	face, _ = castProvider{}.Face(ctx())
	require.True(t, face.Opens)
	require.False(t, face.Long)
	_, acts := castProvider{}.Line(ctx(), false)
	require.False(t, acts, "a screen reader's tap opens")
	items := castLevel(t, ctx(), false)
	require.Equal(t, []string{"repeat", "elemental", "rhetoric"}, keysIn(items))
	rep := items[0]
	require.Equal(t, "Repeat Conviction Spike", rep.Aria)
	require.Equal(t, "cast conviction-spike #100", rep.Line)
	require.Equal(t, "#100", rep.Ref)
	require.Equal(t, messaging.SightShapes, rep.Need)
}

// ── Targeting (task 11) ────────────────────────────────────────────────────

// spellItemIn is the spell id's item in its school's level.
func spellItemIn(t *testing.T, user *users.UserRecord, room *rooms.Room, school, id string) buttons.Item {
	t.Helper()
	it, ok := byKey(castLevel(t, interactCtx(user, room), true, school))[id]
	require.True(t, ok, "%s lists %s", school, id)
	return it
}

// M12: an area spell taps bare and has no target list.
func TestCast_SparksTapsBare(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "sparks")
	it := spellItemIn(t, user, room, "elemental", "sparks")
	require.Equal(t, "cast sparks", it.Line)
	require.Equal(t, "", it.LongSub)
	require.False(t, it.Opens)
}

// E5: in a fight a harmful spell's tap casts at the foe (the game aims it);
// its long press lists Attack's pick, and has no mark while that pick holds
// only the foe the tap already aims at.
func TestCast_SpikeInAFightTapsBare(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	fight(t, user)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateCombat, ctx.State, "premise")
	it := byKey(castLevel(t, ctx, true, "elemental"))["conviction-spike"]
	require.Equal(t, "cast conviction-spike", it.Line)
	require.Equal(t, "", it.Ref)
	require.Equal(t, "", it.LongSub, "the pick holds only the foe")
	addSkeleton(t, room, 101)
	it = byKey(castLevel(t, interactCtx(user, room), true, "elemental"))["conviction-spike"]
	require.Equal(t, "conviction-spike", it.LongSub, "a second creature to aim at")

	// M6: a repeat whose target is gone falls back to the spell's own tap,
	// which in a fight always casts, so the face needs no room scan.
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "conviction-spike", Target: "#999"})
	face, _ := castProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Opens)
	line, ok := castProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "cast conviction-spike", line)
}

// E6: out of a fight a harmful spell's tap follows Attack's tap rule: one
// hostile creature is cast at; two open the list; only a creature that is
// not hostile opens the list; nothing here dims the spell.
func TestCast_SpikeOutOfAFightFollowsAttacksRule(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")

	it := spellItemIn(t, user, room, "elemental", "conviction-spike")
	require.Equal(t, "cast conviction-spike #100", it.Line, "one hostile creature")
	require.Equal(t, "#100", it.Ref)
	require.Equal(t, "", it.LongSub, "the list would hold only the creature the tap casts at")
	targets := castLevel(t, interactCtx(user, room), true, "elemental", "conviction-spike")
	require.Equal(t, "cast conviction-spike #100", byRef(targets)["#100"].Line)
	require.Equal(t, "Conviction Spike at Skeleton", byRef(targets)["#100"].Aria)

	shopkeeper(t, room, 102, "Ana")
	it = spellItemIn(t, user, room, "elemental", "conviction-spike")
	require.Equal(t, "cast conviction-spike #100", it.Line, "still the one hostile creature")
	require.Equal(t, "conviction-spike", it.LongSub, "a shopkeeper too: the list offers more")
	room.RemoveMob(102)

	addSkeleton(t, room, 101)
	makeHostile(t, 101, true)
	it = spellItemIn(t, user, room, "elemental", "conviction-spike")
	require.True(t, it.Opens, "two hostile creatures: the list")
	require.Equal(t, "conviction-spike", it.Sub)
	require.Equal(t, "", it.Line)
	require.Equal(t, []string{"#100", "#101"}, keysIn(castLevel(t, interactCtx(user, room), true, "elemental", "conviction-spike")))

	makeHostile(t, 101, false)
	makeHostile(t, 100, false)
	it = spellItemIn(t, user, room, "elemental", "conviction-spike")
	require.True(t, it.Opens, "no hostile creature: the list")

	room.RemoveMob(100)
	room.RemoveMob(101)
	t.Cleanup(func() { room.AddMob(100) })
	it = spellItemIn(t, user, room, "elemental", "conviction-spike")
	require.True(t, it.Dim, "nothing to cast at: dim (E6)")
	require.False(t, it.Opens)
	require.Equal(t, "", it.LongSub)
}

// E5, M12: a helpful spell taps at the player; its list holds the player,
// a player seen and a companion, never a hostile creature.
func TestCast_MendFleshTapsYouAndListsYourSide(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "heal")
	addSkeleton(t, room, 101)
	pet := mobOf("#101")
	pet.Character.Charm(user.UserId, 10, "")
	t.Cleanup(func() { pet.Character.Charmed = nil })

	it := spellItemIn(t, user, room, "vital", "heal")
	require.Equal(t, "Mend", it.Label)
	require.Equal(t, "cast heal", it.Line)
	require.Equal(t, "heal", it.LongSub)
	targets := castLevel(t, interactCtx(user, room), true, "vital", "heal")
	require.Equal(t, []string{"self", "@2", "#101"}, keysIn(targets), "you, Bobrick, your companion; never the Skeleton")
	require.Equal(t, "cast heal", targets[0].Line)
	require.Equal(t, "Mend Flesh on yourself", targets[0].Aria)
	require.Equal(t, "cast heal @2", targets[1].Line)
	require.Equal(t, "cast heal #101", targets[2].Line)
}

// E7: in the dark a spell's list holds every shape, as Attack's pick does,
// players too; the game refuses an illegal one.
func TestCast_InTheDarkSpikeListsEveryShape(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike", "heal")
	shopkeeper(t, room, 102, "Ana")
	setLamp(t, user, room, 30, messaging.SightShapes)
	targets := byRef(castLevel(t, interactCtx(user, room), true, "elemental", "conviction-spike"))
	require.Len(t, targets, 3)
	for _, ref := range []string{"@2", "#100", "#102"} {
		require.Equal(t, "cast conviction-spike "+ref, targets[ref].Line, ref)
		require.Equal(t, messaging.SightShapes, targets[ref].Need, ref)
	}
	it := spellItemIn(t, user, room, "elemental", "conviction-spike")
	require.True(t, it.Opens, "a shape is never the tap's target")
	require.Len(t, castLevel(t, interactCtx(user, room), true, "vital", "heal"), 4, "you, then every shape")
}

// M12: the two `single` summons and the fold pair aim at no one: a bare
// tap and no target list.
func TestCast_SummonsAndTheFoldPairAimAtNoOne(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "summon-hive-swarm", "summon-steppe-spirit", "fold-anchor", "fold-recall")
	require.Equal(t, []string{"enhancement", "rhetoric"}, keysIn(castLevel(t, interactCtx(user, room), true)),
		"a summon missing its component is rejected, so left out")
	c := user.Character
	origItems := c.Items
	t.Cleanup(func() { c.Items = origItems })
	c.Items = []items.Item{{ItemId: 40011}, {ItemId: 40031}} // the two summons' components
	for school, ids := range map[string][]string{
		"manifestation": {"summon-hive-swarm", "summon-steppe-spirit"},
		"enhancement":   {"fold-anchor", "fold-recall"},
	} {
		for _, id := range ids {
			it := spellItemIn(t, user, room, school, id)
			require.Equal(t, "cast "+id, it.Line, id)
			require.Equal(t, "", it.LongSub, id)
		}
	}
}

// M12, P15: a raise taps the one raisable corpse by its ref, opens the
// list of several, and is dim with none; a corpse still holding loot is
// never listed.
func TestCast_RaiseTakesTheOneRaisableCorpse(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	// No Rhetoric move, so a dim repeat is all Cast holds and keeps the tap
	// (owner ruling 2026-12-08). First: a condition caps conviction.
	noRhetoric(t, user)
	knowsShippedSpells(t, user, "raise-skeleton")
	orig := room.Corpses
	t.Cleanup(func() { room.Corpses = orig })
	room.Corpses = nil
	corpse := func(gold int) string {
		c := rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: gold}}
		c.Character.Stats.Strength.Training = 1000
		room.AddCorpse(c)
		return room.Corpses[len(room.Corpses)-1].ShorthandId()
	}

	it := spellItemIn(t, user, room, "manifestation", "raise-skeleton")
	require.True(t, it.Dim, "no corpse: dim")

	looted := corpse(5)
	it = spellItemIn(t, user, room, "manifestation", "raise-skeleton")
	require.True(t, it.Dim, "a corpse still holding loot is not raisable")

	empty := corpse(0)
	it = spellItemIn(t, user, room, "manifestation", "raise-skeleton")
	require.False(t, it.Dim)
	require.Equal(t, "cast raise-skeleton "+empty, it.Line)
	require.Equal(t, empty, it.Ref)
	require.Equal(t, "", it.LongSub, "the list would hold only the corpse the tap raises")
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "raise-skeleton"})
	face, _ := castProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Opens, "the repeat raises the one corpse")
	line, _ := castProvider{}.Line(interactCtx(user, room), false)
	require.Equal(t, "cast raise-skeleton "+empty, line)

	// The recorded corpse is listed but raise refuses it (it holds loot):
	// legalTarget's raise check fails it, so the repeat is the spell's own
	// tap, which raises the one raisable corpse.
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "raise-skeleton", Target: looted})
	face, _ = castProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Opens, "a refused recorded corpse, one raisable here: the repeat raises that one")
	require.False(t, face.Dim)
	line, _ = castProvider{}.Line(interactCtx(user, room), false)
	require.Equal(t, "cast raise-skeleton "+empty, line, "never the corpse raise refuses")
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "raise-skeleton"})

	second := corpse(0)
	it = spellItemIn(t, user, room, "manifestation", "raise-skeleton")
	require.True(t, it.Opens)
	targets := castLevel(t, interactCtx(user, room), true, "manifestation", "raise-skeleton")
	require.Equal(t, []string{empty, second}, keysIn(targets))
	require.NotContains(t, keysIn(targets), looted)
	face, _ = castProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens, "two corpses and none recorded: the repeat opens the list")
	require.Equal(t, []string{empty, second}, keysIn(castLevel(t, interactCtx(user, room), false)))

	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "raise-skeleton", Target: second})
	face, _ = castProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Opens, "the recorded corpse is still raisable: the repeat raises it")
	line, _ = castProvider{}.Line(interactCtx(user, room), false)
	require.Equal(t, "cast raise-skeleton "+second, line)

	// The recorded corpse listed but refused, two raisable here: the spell's
	// own tap would open the list, so the repeat sends the bare cast, as for
	// a corpse that is gone.
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "raise-skeleton", Target: looted})
	face, _ = castProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Opens, "a refused recorded corpse: the face keeps its shape")
	require.False(t, face.Dim)
	line, _ = castProvider{}.Line(interactCtx(user, room), false)
	require.Equal(t, "cast raise-skeleton", line, "never the corpse raise refuses")
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "raise-skeleton", Target: second})

	// Owner ruling 2026-12-05 ("A is the right move"): the recorded corpse
	// gone, two others here: the repeat sends the bare cast, not the list.
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "raise-skeleton", Target: "corpse!999999"})
	face, _ = castProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Opens, "the recorded corpse gone: the face keeps its shape")
	require.False(t, face.Dim)
	line, _ = castProvider{}.Line(interactCtx(user, room), false)
	require.Equal(t, "cast raise-skeleton", line)
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "raise-skeleton", Target: second})

	setLamp(t, user, room, 0, messaging.SightNone)
	face, _ = castProvider{}.Face(interactCtx(user, room))
	// Plan Q3: a stale repeat does what the spell's own tap does, dim.
	require.False(t, face.Opens, "in the dark no corpse is made out: the repeat stays, its tap the spell's own")
	require.True(t, face.Dim, "the spell's own tap is dim")
	require.True(t, face.Long)
	line, _ = castProvider{}.Line(interactCtx(user, room), false)
	require.Equal(t, "cast raise-skeleton", line, "the spell's own dim tap: the bare cast, refused by the game")
}

// M12: identify opens the items the player carries and wears, each cast at
// by its ref and checked at the press with identify's own lookup.
func TestCast_IdentifyOpensTheCarriedItems(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	// No Rhetoric move, so a dim repeat is all Cast holds and keeps the tap
	// (owner ruling 2026-12-08). First: a condition caps conviction.
	noRhetoric(t, user)
	knowsShippedSpells(t, user, "identify")
	c := user.Character
	origItems, origPotions := c.Items, c.PotionItems
	t.Cleanup(func() { c.Items, c.PotionItems = origItems, origPotions })
	c.Items, c.PotionItems = nil, nil
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "identify"})

	it := spellItemIn(t, user, room, "mental", "identify")
	require.True(t, it.Dim, "nothing carried: dim")
	face, _ := castProvider{}.Face(interactCtx(user, room))
	// Plan Q3: the repeat stays, its tap identify's own (dim, refused at once).
	require.True(t, face.Long, "a repeat of identify with nothing to read stays a repeat")
	require.True(t, face.Dim, "its tap, identify's own, is dim")
	require.False(t, face.Opens)

	c.PotionItems = []items.Item{items.New(30001)}
	potion := c.PotionItems[0].ShorthandId()
	it = spellItemIn(t, user, room, "mental", "identify")
	require.True(t, it.Opens, "a potion in the bandolier is something to read (FindItem searches it)")
	face, _ = castProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens)
	require.True(t, face.Long, "the repeat opens the items")

	c.Items = []items.Item{items.New(10001)}
	ref := c.Items[0].ShorthandId()
	targets := castLevel(t, interactCtx(user, room), true, "mental", "identify")
	require.Equal(t, []string{ref, potion}, keysIn(targets), "the backpack, then the bandolier, in FindItem's order")
	byRefs := byKey(targets)
	require.Equal(t, "cast identify "+ref, byRefs[ref].Line)
	require.True(t, byRefs[potion].Holds(interactCtx(user, room)), "FindItem finds the potion by its ref")
	require.True(t, byRefs[ref].Holds(interactCtx(user, room)))
	c.Items = nil
	require.False(t, byRefs[ref].Holds(interactCtx(user, room)), "gone: stale")

	// Owner ruling 2026-12-05: a component-bag item is read by its ref too.
	origBag := c.ComponentItems
	t.Cleanup(func() { c.ComponentItems = origBag })
	c.ComponentItems = []items.Item{items.New(10001)}
	bagged := c.ComponentItems[0].ShorthandId()
	byRefs = byKey(castLevel(t, interactCtx(user, room), true, "mental", "identify"))
	require.Equal(t, "cast identify "+bagged, byRefs[bagged].Line)
	require.True(t, byRefs[bagged].Holds(interactCtx(user, room)), "identify finds the bag item by its ref: the press holds")
}

// Plan 3d Task 6: a spell's tap (spellTap, read on the face through the
// iterator) and its selection (spellRule, read by the item's long press
// through offersMore) agree on the one default in every touch scene: the tap
// names a target exactly when the selection has that default, and casts
// bare exactly when the selection is bare.
func TestCast_TheSpellTapAndItsSelectionShareOneDefault(t *testing.T) {
	named, bare := 0, 0
	for _, sc := range touchScenes {
		t.Run(sc.name, func(t *testing.T) {
			user, room := startScene(t, sc)
			ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck, ScreenReader: sc.sr}
			s := castScanOf(ctx)
			for _, cs := range s.all() {
				sel, ok := s.targets(cs.spell)
				if !ok {
					continue
				}
				tap := s.spellTap(cs)
				id := cs.spell.SpellId
				if tap.ref != `` {
					named++
					require.NotNil(t, sel.def, "%s: the tap names %s, the selection has no default", id, tap.ref)
					require.Equal(t, tap.ref, sel.def.ref, "%s: one default", id)
				} else {
					require.Nil(t, sel.def, "%s: the selection names %v, the tap no one", id, sel.def)
				}
				tapBare := !tap.dim && !tap.opens && tap.ref == ``
				if tapBare {
					bare++
				}
				require.Equal(t, tapBare, sel.bare, "%s: bare on the tap exactly when bare in the selection", id)
			}
		})
	}
	require.NotZero(t, named, "premise: some scene's tap names a target")
	require.NotZero(t, bare, "premise: some scene's tap casts bare")
}

// Plan 3d Task 6: identify's targets are carried items, which legalTarget
// never holds, so a recorded identify cast never repeats at its item, even
// one still carried: Cast's tap does identify's own tap (it opens the items)
// and names no target, on the face, at the press and on a screen reader's
// Repeat.
func TestCast_IdentifyNeverRepeatsATarget(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "identify")
	emptyHanded(t, user)
	carry(t, user, items.New(10001))
	ref := user.Character.Items[0].ShorthandId()
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "identify", Target: ref})

	s := castScanOf(interactCtx(user, room))
	sp := spells.GetSpell("identify")
	require.NotNil(t, sp)
	require.False(t, s.legalTarget(sp, ref), "a carried item is never a repeat's target")
	rep, ok := s.repeat()
	require.True(t, ok, "premise: identify is castable")
	require.Empty(t, rep.ref)
	require.True(t, rep.opens, "identify's own tap opens the items")
	require.NotContains(t, rep.line, ref)

	face, _ := castProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens, "the face's tap opens the items")
	line, ok := castProvider{}.Line(interactCtx(user, room), false)
	require.False(t, ok, "the press opens instead of casting")
	require.Empty(t, line)

	srCtx := interactCtx(user, room)
	srCtx.ScreenReader = true
	repeat := byKey(castLevel(t, srCtx, false))[castRepeatStep]
	require.Empty(t, repeat.Ref, "a screen reader's Repeat names no item")
	require.True(t, repeat.Opens)
}

// Review: a summon whose component the player lacks stays hidden whether
// the special-move cooldown runs or not; CastReadiness checks components
// after the transient gates, so the deck checks them first.
func TestCast_ASummonWithoutItsComponentStaysHidden(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "summon-hive-swarm", "fold-anchor")
	c := user.Character
	origItems := c.Items
	t.Cleanup(func() { c.Items = origItems })
	c.Items = nil
	key, _ := actions.CastCooldown(spells.GetSpell("summon-hive-swarm"))
	for _, cooling := range []bool{false, true} {
		c.Cooldowns = characters.Cooldowns{}
		if cooling {
			c.Cooldowns[key] = 3
			require.False(t, c.CooldownReady(key), "premise: the summon's cooldown runs")
		}
		require.Equal(t, []string{"enhancement", "rhetoric"}, keysIn(castLevel(t, interactCtx(user, room), true)), "cooling %v", cooling)
	}
	c.Items = []items.Item{{ItemId: 40011}}
	require.Equal(t, []string{"enhancement", "manifestation", "rhetoric"}, keysIn(castLevel(t, interactCtx(user, room), true)))
}

// K15 at full sight: a harmful spell's list leaves out a creature players
// may not attack and a companion, as Attack's pick does (CheckPlayerHarm,
// the policy cast's rejectHarmTarget applies).
func TestCast_SpikeNeverListsAProtectedCreature(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	addSkeleton(t, room, 101)
	mobOf("#101").PlayerAttackImmune = true
	addSkeleton(t, room, 103)
	pet := mobOf("#103")
	pet.Character.Charm(user.UserId, 10, "")
	t.Cleanup(func() { pet.Character.Charmed = nil })
	shopkeeper(t, room, 102, "Ana")
	require.Equal(t, messaging.SightFull, messaging.ParticipantSight(user.Character, room), "premise")
	targets := castLevel(t, interactCtx(user, room), true, "elemental", "conviction-spike")
	require.Equal(t, []string{"#100", "#102"}, keysIn(targets), "never the immune #101 nor the companion #103, never a player")
}

// castCasterOnly states a fact about hooks/spell_resolution.go: each id is
// a shipped helpful `single` spell (else the exception is moot) that
// resolveSpell's Go hook switch on cs.SpellId handles itself. Read from the
// source, so the deck's list and the hook cannot drift apart.
func TestCast_TheCasterOnlySpellsAreTheHookSwitchs(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	knowsShippedSpells(t, user)
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "../hooks/spell_resolution.go", nil, 0)
	require.NoError(t, err)
	handled := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		sw, ok := n.(*ast.SwitchStmt)
		if !ok {
			return true
		}
		if sel, ok := sw.Tag.(*ast.SelectorExpr); !ok || sel.Sel.Name != "SpellId" {
			return true
		}
		for _, st := range sw.Body.List {
			for _, e := range st.(*ast.CaseClause).List {
				if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					id, err := strconv.Unquote(lit.Value)
					require.NoError(t, err)
					handled[id] = true
				}
			}
		}
		return true
	})
	require.NotEmpty(t, handled, "premise: the hook switch was found")
	require.NotEmpty(t, castCasterOnly)
	for id := range castCasterOnly {
		require.True(t, handled[id], "%s is not handled by resolveSpell's hook switch", id)
		sp := spells.GetSpell(id)
		require.NotNil(t, sp, "%s ships", id)
		require.False(t, sp.IsHarm(), id)
		require.Equal(t, combatvocab.TargetSingle, sp.Targeting, "%s: only a single spell needs the exception", id)
	}
}

// M14: the screen reader's Repeat item is checked at the press as a spell
// item is: a spell forgotten since the level was built is stale.
func TestCast_TheRepeatItemIsCheckedAtThePress(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "sparks", "conviction-spike")
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "sparks"})
	ctx := interactCtx(user, room)
	ctx.ScreenReader = true
	rep := castLevel(t, ctx, false)[0]
	require.Equal(t, "repeat", rep.Key)
	require.NotNil(t, rep.Holds)
	require.True(t, rep.Holds(interactCtx(user, room)))
	delete(user.Character.SpellBook, "sparks")
	require.False(t, rep.Holds(interactCtx(user, room)), "forgotten: stale")
}

// Guard 7, labels (plan 3e M2, M4): the schools level's words and the
// Rhetoric level's are read from the deck's own lists; each is drawn as one
// line under its icon, so it fits six columns unshortened, and no two of
// one level read alike once shortened. The spell words are held from data
// by internal/guards (TestTouchLabels_EverySpellWordFitsOneLine).
func TestCast_SchoolAndRhetoricWordsFitOneLine(t *testing.T) {
	const cellChars = buttons.NarrowestCellChars // the web client's cell line (touchdeck.js cellCharsFor)
	schools := []string{rhetoricSchool.word}
	for _, sc := range castSchools {
		schools = append(schools, sc.word)
	}
	var rhetoric []string
	for _, m := range rhetoricMoves {
		rhetoric = append(rhetoric, m.label)
	}
	require.Len(t, schools, 6, "premise: five schools and Rhetoric")
	for _, level := range [][]string{schools, rhetoric} {
		seen := map[string]bool{}
		for _, w := range level {
			s := buttons.ShortLabel(w, cellChars)
			require.Equal(t, w, s, "%q must fit one line unshortened", w)
			require.LessOrEqual(t, util.VisibleWidth(s), cellChars, w)
			require.False(t, seen[s], "two words of one level read %q", s)
			seen[s] = true
		}
	}
}

// castFace is Cast's face on a fresh build.
func castFace(t *testing.T, user *users.UserRecord, room *rooms.Room) buttons.Face {
	t.Helper()
	f, ok := castProvider{}.Face(interactCtx(user, room))
	require.True(t, ok)
	return f
}

// castHeal has user cast heal for real (the cast command), which starts the
// cast, takes the special-move timer and records the repeat. The activity
// machine is put back at cleanup.
func castHeal(t *testing.T, user *users.UserRecord, room *rooms.Room) {
	t.Helper()
	c := user.Character
	orig := c.Activity
	c.Activity = activity.NewMachine()
	t.Cleanup(func() { c.Activity = orig })
	handled, err := Cast("heal", user, room, 0)
	require.NoError(t, err)
	require.True(t, handled)
	require.True(t, c.IsCasting(), "premise: the cast began")
	require.False(t, actions.SpecialMoveReady(c), "premise: the cast took the special-move timer")
}

// endCast finishes user's cast as the casting round does (the machine back
// to free); the special-move timer keeps running.
func endCast(t *testing.T, user *users.UserRecord) {
	t.Helper()
	require.NoError(t, user.Character.Activity.TransitionToFree(state.TransitionReason{Trigger: "test"}))
	require.False(t, user.Character.IsCasting(), "premise: the cast is over")
}

// runOutTimer ticks user's cooldowns round by round until the special-move
// timer has run out.
func runOutTimer(t *testing.T, user *users.UserRecord) {
	t.Helper()
	c := user.Character
	for i := 0; !actions.SpecialMoveReady(c); i++ {
		require.Less(t, i, 100, "the timer runs out")
		c.Cooldowns.RoundTick()
		c.Cooldowns.Prune()
	}
}

// Owner 2026-12-05 ("cast should grey out if you can't use it, just like
// other buttons for cooldown skills"), read by owner ruling 2026-12-08 ("If
// you can cast at all ... you should have a lit up cast button"), with a
// repeat: after a cast nothing under Cast can go while the cast runs and
// through the recovery timer (every spell deferred, the Rhetoric moves dim
// on the same timer), so the face is dim, in and out of a fight. It still
// presses (P6): the tap sends the repeat, and the game refuses it with its
// recovery line; the long press still opens the schools. The face lights
// when the timer runs out.
func TestCast_TheFaceGreysWhileTheRepeatCannotCast(t *testing.T) {
	for _, inFight := range []bool{false, true} {
		name := "out of a fight"
		if inFight {
			name = "in a fight"
		}
		t.Run(name, func(t *testing.T) {
			t.Cleanup(seedAllRegistries())
			user, room := getTestUserAndRoom(t)
			forgetDeck(t, user)
			knowsShippedSpells(t, user, "heal", "conviction-spike")
			if inFight {
				fight(t, user)
				require.Equal(t, buttons.StateCombat, interactCtx(user, room).State, "premise")
			}
			require.False(t, castFace(t, user, room).Dim, "before the cast: lit")

			castHeal(t, user, room)
			f := castFace(t, user, room)
			require.True(t, f.Dim, "casting: dim")
			require.True(t, f.Long && f.LongOpens, "the long press still opens the schools")

			endCast(t, user)
			f = castFace(t, user, room)
			require.True(t, f.Dim, "recovering: dim")
			require.False(t, f.Opens, "the tap still repeats")
			line, ok := castProvider{}.Line(interactCtx(user, room), false)
			require.True(t, ok, "a dim Cast still presses (P6)")
			require.Equal(t, "cast heal", line)
			events.DrainQueuedMessagesForTest(user.UserId)
			_, err := Cast("heal", user, room, 0)
			require.NoError(t, err)
			require.Contains(t, refusalRaw(user.UserId), refusal.CooldownText("cast"), "the game's recovery line")
			require.NotEmpty(t, castLevel(t, interactCtx(user, room), true), "the long press opens the schools")

			runOutTimer(t, user)
			require.False(t, castFace(t, user, room).Dim, "the timer has run out: lit")
		})
	}
}

// Owner ruling 2026-12-08 ("If you can cast at all ... you should have a lit
// up cast button"): the last cast was Spike, and no one here may be struck,
// so the repeat cannot go; Chrysalis Glow is known and ready. The face is
// lit, its tap opens the schools instead of sending the refused repeat, and
// the long press opens them too. Under the schools Spike's item is dim and
// Glow's lit. A screen reader's Repeat item stays dim, first in the list.
func TestCast_TheFaceLightsWhenAnotherSpellCanGoThoughTheRepeatCannot(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	noRhetoric(t, user) // first: adding a condition caps conviction at its pool
	knowsShippedSpells(t, user, "conviction-spike", "chrysalis-glow")
	pvpSetTo(t, configs.PVPDisabled)
	room.RemoveMob(100)
	t.Cleanup(func() { room.AddMob(100) })
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "conviction-spike", Target: "#100"})
	require.True(t, spellItemIn(t, user, room, "elemental", "conviction-spike").Dim, "premise: no one to strike, Spike dim")
	require.False(t, spellItemIn(t, user, room, "mental", "chrysalis-glow").Dim, "premise: Glow ready, lit")

	f := castFace(t, user, room)
	require.False(t, f.Dim, "Glow can be cast: lit")
	require.True(t, f.Opens, "the tap opens the schools")
	require.True(t, f.Long && f.LongOpens, "the long press opens the schools")
	_, ok := castProvider{}.Line(interactCtx(user, room), false)
	require.False(t, ok, "the tap sends no repeat")
	schools := []string{"elemental", "mental", "rhetoric"} // Rhetoric listed, every move greyed
	require.Equal(t, schools, keysIn(castLevel(t, interactCtx(user, room), false)), "the tap's level is the schools")
	require.Equal(t, schools, keysIn(castLevel(t, interactCtx(user, room), true)))
	cast := topByCell(t, user, room, uprightDeck, buttons.RoleCast)[buttons.RoleCast]
	require.True(t, cast.Opens)
	require.False(t, buttons.Press(interactCtx(user, room), cast.Id, false).OK, "a tap on an opening face presses nothing")

	sr := interactCtx(user, room)
	sr.ScreenReader = true
	srFace, _ := castProvider{}.Face(sr)
	require.False(t, srFace.Dim, "a screen reader's face is lit too")
	items := castLevel(t, sr, false)
	require.Equal(t, castRepeatStep, items[0].Key, "the Repeat item first")
	require.True(t, items[0].Dim, "the Repeat item stays dim")
}

// The same record, Spike, with someone to strike but the special-move timer
// running and nothing else under Cast: nothing can be cast, so the face is
// dim, and its tap still sends the repeat for the game to refuse (P6).
func TestCast_TheFaceGreysWhenTheRepeatCoolsAndNothingElseCanGo(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	noRhetoric(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	pvpSetTo(t, configs.PVPDisabled)
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "conviction-spike", Target: "#100"})
	require.False(t, castFace(t, user, room).Dim, "premise: the Skeleton is here, lit")

	require.True(t, actions.ClaimSpecialMove(user.Character), "premise: the timer was free")
	require.True(t, spellItemIn(t, user, room, "elemental", "conviction-spike").Dim, "premise: Spike cooling, dim")
	f := castFace(t, user, room)
	require.True(t, f.Dim, "nothing can be cast: dim")
	require.False(t, f.Opens, "the tap still repeats")
	line, ok := castProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok, "a dim Cast still presses (P6)")
	require.Equal(t, "cast conviction-spike #100", line)
}

// The same with no repeat (none recorded): the face is dim while nothing
// under Cast is ready, every spell deferred and the Rhetoric moves dim on
// the same timer; its tap still opens the schools (P6). It lights when the
// timer runs out.
func TestCast_WithNoRepeatTheFaceGreysWhileNothingIsReady(t *testing.T) {
	for _, inFight := range []bool{false, true} {
		name := "out of a fight"
		if inFight {
			name = "in a fight"
		}
		t.Run(name, func(t *testing.T) {
			t.Cleanup(seedAllRegistries())
			user, room := getTestUserAndRoom(t)
			forgetDeck(t, user)
			knowsShippedSpells(t, user, "heal", "conviction-spike")
			if inFight {
				fight(t, user)
			}
			castHeal(t, user, room)
			endCast(t, user)
			buttons.Forget(user.UserId)
			_, repeats := buttons.LastCastOf(user.UserId)
			require.False(t, repeats, "premise: no repeat")

			f := castFace(t, user, room)
			require.True(t, f.Dim, "recovering: dim")
			require.True(t, f.Opens, "the tap still opens the schools")
			require.False(t, f.Long)
			require.Contains(t, keysIn(castLevel(t, interactCtx(user, room), false)), "rhetoric",
				"premise: a Rhetoric move is listed, dim on the timer")

			runOutTimer(t, user)
			f = castFace(t, user, room)
			require.False(t, f.Dim, "the timer has run out: lit")
			require.True(t, f.Opens)
		})
	}
}

// A spell with no cooldown left but too little conviction is deferred too,
// so the repeat cannot go. Owner ruling 2026-12-08 ("If you can cast at all
// ... you should have a lit up cast button"): while a Rhetoric move is
// ready the face stays lit and its tap opens the schools; with no Rhetoric
// move the face is dim and its tap still sends the repeat (P6). Without a
// repeat one ready Rhetoric move keeps the face lit.
func TestCast_LowConvictionDimsTheRepeat(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "heal")
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "heal"})
	require.False(t, castFace(t, user, room).Dim, "premise: conviction to spare, lit")
	user.Character.Conviction = 0
	f := castFace(t, user, room)
	require.False(t, f.Dim, "too little conviction, a Rhetoric move ready: lit")
	require.True(t, f.Opens, "the tap opens the schools, not the refused repeat")
	_, ok := castProvider{}.Line(interactCtx(user, room), false)
	require.False(t, ok)

	noRhetoric(t, user)
	f = castFace(t, user, room)
	require.True(t, f.Dim, "too little conviction, no Rhetoric move: dim")
	require.False(t, f.Opens, "the tap repeats")
	line, ok := castProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "cast heal", line)

	buttons.Forget(user.UserId)
	require.True(t, castFace(t, user, room).Dim, "no repeat, no Rhetoric, the one spell short: dim")
}

// Without a repeat one ready Rhetoric move keeps the face lit; with none
// and the one spell short of conviction the face is dim.
func TestCast_LowConvictionWithNoRepeat(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "heal")
	user.Character.Conviction = 0
	_, repeats := buttons.LastCastOf(user.UserId)
	require.False(t, repeats, "premise: no repeat")
	require.False(t, castFace(t, user, room).Dim, "no repeat: Rhetoric is ready, lit")
	noRhetoric(t, user)
	require.True(t, castFace(t, user, room).Dim, "no repeat, no Rhetoric, the one spell short: dim")
}

// emptyHanded takes away everything identify could read (the backpack,
// what is worn, the bandolier, the component bag), put back at cleanup.
func emptyHanded(t *testing.T, user *users.UserRecord) {
	t.Helper()
	c := user.Character
	it, po, co, eq := c.Items, c.PotionItems, c.ComponentItems, c.Equipment
	t.Cleanup(func() { c.Items, c.PotionItems, c.ComponentItems, c.Equipment = it, po, co, eq })
	c.Items, c.PotionItems, c.ComponentItems, c.Equipment = nil, nil, nil, characters.Worn{}
}

// Owner ruling 2026-12-05 ("yes on cast identify refusing when you have
// nothing. The identify button should also be greyed out"): with nothing
// identify could read, the Identify item is dim, and its press (or a typed
// cast identify) is refused at once: no cast starts, the special-move timer
// stays free and no conviction moves. With one item worn the cast starts.
func TestCast_IdentifyWithNothingToReadRefusesBeforeTheCastStarts(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "identify")
	emptyHanded(t, user)
	c := user.Character
	orig := c.Activity
	c.Activity = activity.NewMachine()
	t.Cleanup(func() { c.Activity = orig })

	it := spellItemIn(t, user, room, "mental", "identify")
	require.True(t, it.Dim, "nothing to read: dim")
	require.Equal(t, "cast identify", it.Line, "the dim item still presses (P6)")
	for _, typed := range []string{"identify", "identify sword"} {
		events.DrainQueuedMessagesForTest(user.UserId)
		conv := c.Conviction
		handled, err := Cast(typed, user, room, 0)
		require.NoError(t, err)
		require.True(t, handled)
		require.Contains(t, refusalRaw(user.UserId), refusal.NothingToIdentifyLine, typed)
		require.False(t, c.IsCasting(), "%s: no cast starts", typed)
		require.True(t, actions.SpecialMoveReady(c), "%s: the timer is not taken", typed)
		require.Equal(t, conv, c.Conviction, "%s: no conviction moves", typed)
	}

	c.Equipment.Head = items.New(10001)
	require.True(t, c.Equipment.Head.IsValid(), "premise: the item ships")
	require.False(t, spellItemIn(t, user, room, "mental", "identify").Dim, "an item worn: lit")
	events.DrainQueuedMessagesForTest(user.UserId)
	_, err := Cast("identify", user, room, 0)
	require.NoError(t, err)
	require.NotContains(t, refusalRaw(user.UserId), refusal.NothingToIdentifyLine)
	require.True(t, c.IsCasting(), "something to read: the cast starts")
}

// Owner ruling 2026-12-05 ("spells that can't have a legal target ... should
// be greyed out"): out of a fight a harmful single-target spell is dim with
// no creature here, and with only creatures it may not be cast at (one
// immune to players, the player's own companion: CheckPlayerHarm); a
// creature it may be cast at lights it.
func TestCast_SpikeIsDimWithNoLegalTargetHere(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	require.False(t, spellItemIn(t, user, room, "elemental", "conviction-spike").Dim, "premise: the Skeleton is here, lit")

	room.RemoveMob(100)
	t.Cleanup(func() { room.AddMob(100) })
	require.True(t, spellItemIn(t, user, room, "elemental", "conviction-spike").Dim, "no creature here: dim")

	addSkeleton(t, room, 101)
	mobOf("#101").PlayerAttackImmune = true
	addSkeleton(t, room, 103)
	pet := mobOf("#103")
	pet.Character.Charm(user.UserId, 10, "")
	t.Cleanup(func() { pet.Character.Charmed = nil })
	require.True(t, spellItemIn(t, user, room, "elemental", "conviction-spike").Dim,
		"only an immune creature and the player's companion: dim")

	mobOf("#101").PlayerAttackImmune = false
	require.False(t, spellItemIn(t, user, room, "elemental", "conviction-spike").Dim, "a legal target: lit")
}

// Owner ruling ("cast should grey out if you can't use it"), review: with
// no repeat the face is dim while every item under it is: the one spell,
// Sparks, with no one to strike (its item dim for want of a target, not
// readiness) and no Rhetoric move listed. Its tap still opens the schools
// (P6). Someone to strike lights both.
func TestCast_WithNoRepeatTheFaceGreysWhenNoSpellHasATarget(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	noRhetoric(t, user) // first: adding a condition caps conviction at its pool
	knowsShippedSpells(t, user, "sparks")
	pvpSetTo(t, configs.PVPDisabled)
	require.False(t, castFace(t, user, room).Dim, "premise: the Skeleton is here, lit")

	room.RemoveMob(100)
	t.Cleanup(func() { room.AddMob(100) })
	require.True(t, spellItemIn(t, user, room, "elemental", "sparks").Dim, "premise: Sparks' item is dim")
	f := castFace(t, user, room)
	require.True(t, f.Dim, "every item under Cast dim: the face is dim")
	require.True(t, f.Opens, "its tap still opens the schools")

	addSkeleton(t, room, 101)
	require.False(t, castFace(t, user, room).Dim, "someone to strike: lit")
}

// Plan Q3 ("a stale repeat does what the spell's own tap does"): a fight
// with a Spike record at its foe; the foe dies and the fight ends. The face
// built before stays a repeat, so its press is not stale: with no one here
// it sends the spell's own dim tap, the bare cast, and the game refuses it;
// with one other hostile creature here it casts at that one (Attack's tap
// rule, E6). No Rhetoric move is ready, so the dim repeat is all Cast
// holds and keeps the tap (owner ruling 2026-12-08).
func TestCast_AStaleRepeatPressesTheSpellsOwnTap(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	noRhetoric(t, user) // first: a condition caps conviction
	knowsShippedSpells(t, user, "conviction-spike")
	pvpSetTo(t, configs.PVPDisabled)
	c := user.Character
	orig := c.Activity
	c.Activity = activity.NewMachine()
	t.Cleanup(func() { c.Activity = orig })
	fight(t, user)
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "conviction-spike", Target: "#100"})
	old := topByCell(t, user, room, uprightDeck, buttons.RoleCast)[buttons.RoleCast]
	require.Equal(t, "Cast", old.Label, "premise: Cast is on the deck")
	require.False(t, old.Opens, "premise: the face repeats")

	room.RemoveMob(100) // the foe dies
	t.Cleanup(func() { room.AddMob(100) })
	c.CombatPhase = combatphase.NewMachine()
	buttons.EndFight(user.UserId)
	require.False(t, c.IsInCombat(), "premise: the fight is over")

	f := castFace(t, user, room)
	require.False(t, f.Opens, "the face stays a repeat")
	require.True(t, f.Long, "its long press still opens the schools")
	require.True(t, f.Dim, "the spell's own tap is dim: no one here")
	res := buttons.Press(interactCtx(user, room), old.Id, false)
	require.True(t, res.OK, "the old face's press is not stale")
	require.Equal(t, "cast conviction-spike", res.Line, "the spell's own tap: the bare cast")
	events.DrainQueuedMessagesForTest(user.UserId)
	_, err := Cast("conviction-spike", user, room, 0)
	require.NoError(t, err)
	require.Contains(t, refusalRaw(user.UserId), "You have no target.")
	require.False(t, c.IsCasting())

	addSkeleton(t, room, 101)
	makeHostile(t, 101, true)
	require.False(t, castFace(t, user, room).Dim, "one hostile creature here: lit")
	res = buttons.Press(interactCtx(user, room), old.Id, false)
	require.True(t, res.OK, "still not stale")
	require.Equal(t, "cast conviction-spike #101", res.Line, "Attack's tap rule: the one hostile creature")
}

// Owner ruling 2026-12-05 ("A is the right move"): a fight with a Spike
// record at #100 and two other hostile creatures here; #100 dies and the
// fight ends. Spike's own tap would now open the list, but the repeat sends
// the bare cast for the game to aim or refuse, so the face keeps its shape
// and the old face's press is not stale.
func TestCast_ARepeatWhoseTargetIsGoneSendsTheBareCast(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	pvpSetTo(t, configs.PVPDisabled)
	c := user.Character
	orig := c.Activity
	c.Activity = activity.NewMachine()
	t.Cleanup(func() { c.Activity = orig })
	addSkeleton(t, room, 101)
	makeHostile(t, 101, true)
	addSkeleton(t, room, 102)
	makeHostile(t, 102, true)
	fight(t, user)
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "conviction-spike", Target: "#100"})
	old := topByCell(t, user, room, uprightDeck, buttons.RoleCast)[buttons.RoleCast]
	require.False(t, old.Opens, "premise: the face repeats")
	require.True(t, old.Long)

	room.RemoveMob(100) // the foe dies
	t.Cleanup(func() { room.AddMob(100) })
	c.CombatPhase = combatphase.NewMachine()
	buttons.EndFight(user.UserId)
	require.True(t, spellItemIn(t, user, room, "elemental", "conviction-spike").Opens,
		"premise: two hostile creatures here, Spike's own tap opens the list")

	f := castFace(t, user, room)
	require.False(t, f.Opens, "the face keeps its shape")
	require.True(t, f.Long, "and its long mark")
	require.False(t, f.Dim, "creatures to aim at: lit")
	res := buttons.Press(interactCtx(user, room), old.Id, false)
	require.True(t, res.OK, "the old face's press is not stale")
	require.Equal(t, "cast conviction-spike", res.Line, "the bare cast, for the game to aim or refuse")
}

// Owner ruling 2026-12-05 ("After a kill: Do what it does now: The press
// runs as the same button would now, like your stale-repeat ruling: Spike
// sends the cast and the game says \"You have no target.\""): Spike's item,
// pressed from a school level opened in a fight that has since ended, runs
// as the item does now.
func TestCast_ASpellPressedAfterTheFightEndsRunsAsItDoesNow(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	pvpSetTo(t, configs.PVPDisabled)
	c := user.Character
	orig := c.Activity
	c.Activity = activity.NewMachine()
	t.Cleanup(func() { c.Activity = orig })
	t.Cleanup(func() { buttons.ExpireLevel(user.UserId) })
	fight(t, user)

	schools := buttons.Open(interactCtx(user, room), buttons.RoleId(user.UserId, buttons.RoleCast), 1, false).Level
	var elemental string
	for _, b := range schools.Items {
		if b.Aria == "Elemental" {
			elemental = b.Id
		}
	}
	require.NotEmpty(t, elemental, "premise: the Elemental school is listed")
	var spike buttons.Button
	for _, b := range buttons.Open(interactCtx(user, room), elemental, 2, false).Level.Items {
		if strings.Contains(b.Aria, "Spike") {
			spike = b
		}
	}
	require.NotEmpty(t, spike.Id, "premise: Spike is listed")
	res := buttons.Press(interactCtx(user, room), spike.Id, false)
	require.Equal(t, "cast conviction-spike", res.Line, "premise: in the fight the game aims it")

	room.RemoveMob(100) // the foe dies
	t.Cleanup(func() { room.AddMob(100) })
	c.CombatPhase = combatphase.NewMachine()
	buttons.EndFight(user.UserId)
	require.True(t, buttons.ExpireLevel(user.UserId), "the state change expires the level")

	res = buttons.Press(interactCtx(user, room), spike.Id, false)
	require.True(t, res.OK, "not stale: Spike's item as it is now")
	require.Equal(t, "cast conviction-spike", res.Line, "no one here: its own dim tap, the bare cast")
	events.DrainQueuedMessagesForTest(user.UserId)
	_, err := Cast("conviction-spike", user, room, 0)
	require.NoError(t, err)
	require.Contains(t, refusalRaw(user.UserId), "You have no target.")
}

// pvpSetTo sets GamePlay.PVP for the test (test binaries default to
// enabled; config.yaml ships disabled).
func pvpSetTo(t *testing.T, pvp string) {
	t.Helper()
	cfg := configs.GetConfig()
	cfg.GamePlay.PVP = configs.ConfigString(pvp)
	configs.SetConfigForTest(t, cfg)
}

// Owner ruling 2026-12-05 ("spells that can't have a legal target ... should
// be greyed out"), for a harmful area spell: Sparks is dim while
// actions.AreaHarmTargets, the list the cast refuses by, holds no one, in
// and out of a fight; a dim Sparks still presses (P6) and the game refuses
// it before the cast starts. Creatures the player may not harm (immune, the
// player's companion) are no one; another player counts only where PvP
// allows. With Sparks the last cast and no one to strike there is no
// repeat: the face's tap opens the schools, as for a dim foe spell. No
// Rhetoric move is ready, so Cast's face follows the spells alone (owner
// ruling 2026-12-08).
func TestCast_AnAreaSpellIsDimWithNoOneToStrike(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	noRhetoric(t, user) // first: a condition caps conviction
	knowsShippedSpells(t, user, "sparks")
	pvpSetTo(t, configs.PVPDisabled)
	c := user.Character
	orig := c.Activity
	c.Activity = activity.NewMachine()
	t.Cleanup(func() { c.Activity = orig })
	sparks := func() buttons.Item { return spellItemIn(t, user, room, "elemental", "sparks") }

	require.False(t, sparks().Dim, "the Skeleton is here: lit")

	// Owner ruling 2026-12-05, "Grey like Spike": in pitch dark out of a
	// fight Sparks is dim with the Skeleton still here, as Spike is; at
	// shapes it lights. A press still casts, and goes off at the Skeleton.
	setLamp(t, user, room, 0, messaging.SightNone)
	knowsShippedSpells(t, user, "sparks", "conviction-spike")
	require.True(t, spellItemIn(t, user, room, "elemental", "conviction-spike").Dim, "premise: Spike is dim in pitch dark")
	require.True(t, sparks().Dim, "pitch dark: dim, the Skeleton here or not")
	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "sparks"})
	require.True(t, castFace(t, user, room).Dim, "Cast's repeat face follows Sparks' item")
	require.Equal(t, "cast sparks", sparks().Line, "the dim item still presses (P6)")
	events.DrainQueuedMessagesForTest(user.UserId)
	_, err := Cast("sparks", user, room, 0)
	require.NoError(t, err)
	require.True(t, c.IsCasting(), "a creature is there: the cast goes off anyway")
	endCast(t, user)
	buttons.SetLastCast(user.UserId, buttons.LastCast{})
	knowsShippedSpells(t, user, "sparks") // the cast's timer and conviction reset
	setLamp(t, user, room, 30, messaging.SightShapes)
	require.False(t, sparks().Dim, "shapes: lit, as before")

	room.RemoveMob(100)
	t.Cleanup(func() { room.AddMob(100) })
	require.Contains(t, room.GetPlayers(), 2, "premise: another player stands here")
	require.True(t, sparks().Dim, "PvP disabled, no creature: dim")

	addSkeleton(t, room, 101)
	mobOf("#101").PlayerAttackImmune = true
	addSkeleton(t, room, 103)
	pet := mobOf("#103")
	pet.Character.Charm(user.UserId, 10, "")
	t.Cleanup(func() { pet.Character.Charmed = nil })
	require.True(t, sparks().Dim, "only an immune creature and the player's companion: dim")

	buttons.SetLastCast(user.UserId, buttons.LastCast{SpellId: "sparks"})
	f := castFace(t, user, room)
	require.False(t, f.Opens, "no one to strike: the repeat stays, its tap Sparks' own (plan Q3)")
	require.True(t, f.Dim, "Sparks' own tap is dim")
	require.True(t, f.Long)

	it := sparks()
	require.Equal(t, "cast sparks", it.Line, "a dim Sparks still presses (P6)")
	events.DrainQueuedMessagesForTest(user.UserId)
	_, err = Cast("sparks", user, room, 0)
	require.NoError(t, err)
	require.Contains(t, refusalRaw(user.UserId), "There is nothing here for that spell to strike.")
	require.False(t, c.IsCasting(), "refused before the cast starts")

	pvpSetTo(t, configs.PVPEnabled)
	require.False(t, sparks().Dim, "PvP enabled: the other player is someone to strike")
	pvpSetTo(t, configs.PVPDisabled)

	fight(t, user)
	require.True(t, sparks().Dim, "in a fight with no one it may strike: dim")
	mobOf("#101").PlayerAttackImmune = false
	require.False(t, sparks().Dim, "a creature it may strike: lit")
	require.False(t, castFace(t, user, room).Opens, "the repeat casts again")
}
