package usercommands

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// The target selector's tests (#779 plan 3d, Task 3): one per default rule,
// the scan cache, the rule-name clash, and the face reads. Each uses a
// test-local rule literal: Task 3 declares no rule a later task moves a row
// onto.

// targetsScan is a fresh scan of user's view of room, on its own context,
// so a change to the room is read again.
func targetsScan(user *users.UserRecord, room *rooms.Room) *interactScan {
	return interactScanOf(interactCtx(user, room))
}

// refsOf lists a selection's candidates by ref ("" for the player's "You").
func refsOf(sel selection) []string {
	out := []string{}
	for _, c := range sel.list {
		out = append(out, c.ref)
	}
	return out
}

// addCalmSkeleton puts Skeleton id in room, a creature not hostile to user.
func addCalmSkeleton(t *testing.T, user *users.UserRecord, room *rooms.Room, id int) {
	t.Helper()
	addSkeleton(t, room, id)
	require.False(t, actions.HostileTo(mobs.GetInstance(id), user), "premise: Skeleton %d is calm", id)
}

// hideHere hides each ref from room for the rest of t, putting the room back
// when t ends.
func hideHere(t *testing.T, room *rooms.Room, refs ...string) {
	t.Helper()
	keepRoom(t, room)
	for _, ref := range refs {
		hideRef(t, room)(ref)
	}
}

// dfOnlyOne: one floor item is the default and the tap acts on it; two leave
// no default and the tap opens.
func TestTargets_OnlyOne(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	r := &targetRule{name: `t-only`, verb: `Take`, kind: tkFloorItem, deflt: dfOnlyOne, line: lineFor(`get`)}
	a, b := items.New(10001), items.New(10001)
	room.AddItem(a, false)
	t.Cleanup(func() { room.RemoveItem(a, false); room.RemoveItem(b, false) })

	s := targetsScan(user, room)
	sel := s.selectFor(r)
	require.NotNil(t, sel.def)
	require.Equal(t, a.ShorthandId(), sel.def.ref)
	it, ok := s.selTapItem(sel, `get`, `Get`, r.verb)
	require.True(t, ok)
	require.Equal(t, `get `+a.ShorthandId(), it.Line)
	require.Equal(t, `get`, it.Key, "the row keeps its own key")
	require.Equal(t, a.ShorthandId(), it.Ref, "bound to the item")
	require.Equal(t, messaging.SightFull, it.Need)
	require.Empty(t, it.LongSub, "one thing: no other choice")
	require.False(t, it.Opens)

	room.AddItem(b, false)
	s = targetsScan(user, room)
	sel = s.selectFor(r)
	require.Nil(t, sel.def, "two: no default")
	require.False(t, sel.bare)
	it, ok = s.selTapItem(sel, `get`, `Get`, r.verb)
	require.True(t, ok)
	require.True(t, it.Opens)
	require.Equal(t, `get`, it.Sub)
	lf, ok := s.selPickLevel(nil, sel, r.verb)
	require.True(t, ok)
	require.Len(t, lf.Items, 2)
	require.Equal(t, `get `+b.ShorthandId(), lf.Items[1].Line)
	require.Equal(t, `Take `+lf.Items[1].Label, lf.Items[1].Aria)
}

// dfOneHostile: the one creature hostile to the player is the default, its
// tap carrying the long press while another is listed; two hostile leave
// none.
func TestTargets_OneHostile(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	require.True(t, actions.HostileTo(mobs.GetInstance(100), user), "premise: the Skeleton attacks on sight")
	addCalmSkeleton(t, user, room, 101)
	r := &targetRule{name: `t-one-hostile`, verb: `Attack`, kind: tkFoe, need: messaging.SightShapes, deflt: dfOneHostile, line: lineFor(`attack`)}

	s := targetsScan(user, room)
	sel := s.selectFor(r)
	require.Equal(t, []string{`#100`, `#101`}, refsOf(sel), "hostile first, never a player at full sight")
	require.NotNil(t, sel.def)
	require.Equal(t, `#100`, sel.def.ref)
	it, ok := s.selTapItem(sel, `attack`, `Attack`, r.verb)
	require.True(t, ok)
	require.Equal(t, `attack #100`, it.Line)
	require.Equal(t, `attack`, it.LongSub, "another creature is listed")

	makeHostile(t, 101, true)
	sel = targetsScan(user, room).selectFor(r)
	require.Nil(t, sel.def, "two hostile: no default")
	require.False(t, sel.bare)
}

// dfFoeElseOneHostile: in a fight the tap sends the bare line (the game
// aims at the foe), the long press listing anyone else; with only the foe
// listed there is no long press.
func TestTargets_FoeElseOneHostile(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	fight(t, user)
	addCalmSkeleton(t, user, room, 101)
	r := &targetRule{name: `t-foe-else`, verb: `Spike at`, kind: tkFoe, need: messaging.SightShapes, deflt: dfFoeElseOneHostile, line: lineFor(`cast conviction-spike`)}

	s := targetsScan(user, room)
	sel := s.selectFor(r)
	require.True(t, sel.bare)
	require.Equal(t, `#100`, sel.bareRef)
	it, ok := s.selTapItem(sel, `spike`, `Spike`, r.verb)
	require.True(t, ok)
	require.Equal(t, `cast conviction-spike`, it.Line, "the bare line, trimmed")
	require.Empty(t, it.Ref)
	require.Equal(t, `spike`, it.LongSub, "the other Skeleton is another choice")

	hideHere(t, room, `#101`)
	s = targetsScan(user, room)
	sel = s.selectFor(r)
	require.Equal(t, []string{`#100`}, refsOf(sel))
	it, ok = s.selTapItem(sel, `spike`, `Spike`, r.verb)
	require.True(t, ok)
	require.Empty(t, it.LongSub, "only the foe: the tap already acts on it")
}

// dfGameAims: bare in a fight, no default out of one.
func TestTargets_GameAims(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	addCalmSkeleton(t, user, room, 101)
	r := &targetRule{name: `t-aims`, verb: `Bash`, kind: tkFoe, need: messaging.SightShapes, deflt: dfGameAims, line: lineFor(`bash`)}

	s := targetsScan(user, room)
	sel := s.selectFor(r)
	require.Nil(t, sel.def)
	require.False(t, sel.bare, "out of a fight the game aims at no one")
	it, ok := s.selTapItem(sel, `bash`, `Bash`, r.verb)
	require.True(t, ok)
	require.True(t, it.Opens)

	fight(t, user)
	sel = targetsScan(user, room).selectFor(r)
	require.True(t, sel.bare)
	require.Equal(t, `#100`, sel.bareRef)
}

// dfCombatTargetNamed: in a fight the default names the combat target, even
// a player the list never holds.
func TestTargets_CombatTargetNamed(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	r := &targetRule{name: `t-named`, verb: `Fire at`, kind: tkFoe, need: messaging.SightFull, deflt: dfCombatTargetNamed, line: lineFor(`fire`)}

	require.Nil(t, targetsScan(user, room).selectFor(r).def, "out of a fight: no default")

	t.Run(`the Skeleton`, func(t *testing.T) {
		fight(t, user)
		sel := targetsScan(user, room).selectFor(r)
		require.NotNil(t, sel.def)
		require.Equal(t, `#100`, sel.def.ref)
		require.Equal(t, messaging.SightFull, sel.def.need)
		require.True(t, sel.def.room)
		require.NotNil(t, sel.def.thing, "listed: its thing is the scan's")
	})
	t.Run(`a player`, func(t *testing.T) {
		fightWith(t, user, state.ActorRef{UserId: 2})
		s := targetsScan(user, room)
		sel := s.selectFor(r)
		require.NotContains(t, refsOf(sel), `@2`, "a player at full sight is never in tkFoe")
		require.NotNil(t, sel.def)
		require.Equal(t, `@2`, sel.def.ref)
		it, ok := s.selTapItem(sel, `fire`, `Fire`, r.verb)
		require.True(t, ok)
		require.Equal(t, `fire @2`, it.Line)
		require.Equal(t, `@2`, it.Ref)
		require.Equal(t, messaging.SightFull, it.Need)
	})
}

// dfSelf: the bare line lands on the player, listed first as "You"; the
// long press only while someone else is listed.
func TestTargets_Self(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	line := func(ref string) string { return strings.TrimSpace(`cast heal ` + ref) }
	r := &targetRule{name: `t-self`, verb: `Heal on`, kind: tkAlly, need: messaging.SightShapes, deflt: dfSelf, line: line}

	t.Run(`alone`, func(t *testing.T) {
		hideHere(t, room, `@2`)
		s := targetsScan(user, room)
		sel := s.selectFor(r)
		require.True(t, sel.bare)
		require.Empty(t, sel.bareRef)
		require.Equal(t, []string{``}, refsOf(sel), "the player alone (the hostile Skeleton is not helped)")
		you := s.targetItem(r, sel.list[0], r.verb)
		require.Equal(t, buttons.Item{Key: `self`, Label: `You`, Aria: `Heal on yourself`, Line: `cast heal`}, you)
		it, ok := s.selTapItem(sel, `heal`, `Heal`, `Heal`)
		require.True(t, ok)
		require.Equal(t, `cast heal`, it.Line)
		require.Empty(t, it.LongSub)
	})
	t.Run(`with Bobrick`, func(t *testing.T) {
		s := targetsScan(user, room)
		sel := s.selectFor(r)
		require.Equal(t, []string{``, `@2`}, refsOf(sel))
		it, ok := s.selTapItem(sel, `heal`, `Heal`, `Heal`)
		require.True(t, ok)
		require.Equal(t, `heal`, it.LongSub)
	})
}

// dfBareIfOnly: with exactly one candidate the bare line, the command picking
// it itself; with two the list opens. The selector is kind-blind, so the
// backpack stands in for Task 9's worn slots.
func TestTargets_BareIfOnly(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	r := &targetRule{name: `t-bare-if-only`, verb: `Enchant`, kind: tkCarried, deflt: dfBareIfOnly, line: lineFor(`craft Test`)}
	orig := user.Character.Items
	t.Cleanup(func() { user.Character.Items = orig })
	a, b := items.New(10001), items.New(10001)

	user.Character.Items = []items.Item{a}
	s := targetsScan(user, room)
	sel := s.selectFor(r)
	require.True(t, sel.bare)
	require.Equal(t, a.ShorthandId(), sel.bareRef)
	it, ok := s.selTapItem(sel, `craft`, `Craft`, r.verb)
	require.True(t, ok)
	require.Equal(t, `craft Test`, it.Line)
	require.Empty(t, it.LongSub, "the one candidate is the one the bare line reaches")

	user.Character.Items = []items.Item{a, b}
	s = targetsScan(user, room)
	sel = s.selectFor(r)
	require.False(t, sel.bare)
	require.Nil(t, sel.def)
	it, ok = s.selTapItem(sel, `craft`, `Craft`, r.verb)
	require.True(t, ok)
	require.True(t, it.Opens)
	its := s.selPickItems(sel, r.verb)
	require.Len(t, its, 2)
	require.Equal(t, a.ShorthandId(), its[0].Key, "a carried item is keyed by its ref")
	require.Empty(t, its[0].Ref, "a carried item is no room object")
	require.NotNil(t, its[0].Holds, "bound by carries")
}

// dfNone: never a default; with nothing listed the row does not apply.
func TestTargets_None(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	addCalmSkeleton(t, user, room, 101)
	r := &targetRule{name: `t-none`, verb: `Steal from`, kind: tkCreature, need: messaging.SightFull, deflt: dfNone, line: lineFor(`steal`)}

	s := targetsScan(user, room)
	sel := s.selectFor(r)
	require.Len(t, sel.list, 2)
	require.Nil(t, sel.def)
	require.False(t, sel.bare)
	it, ok := s.selTapItem(sel, `steal`, `Steal`, r.verb)
	require.True(t, ok)
	require.True(t, it.Opens)

	hideHere(t, room, `#101`)
	s = targetsScan(user, room)
	sel = s.selectFor(r)
	require.Len(t, sel.list, 1)
	require.Nil(t, sel.def, "one is still no default: a theft never runs from one tap")
	it, ok = s.selTapItem(sel, `steal`, `Steal`, r.verb)
	require.True(t, ok)
	require.True(t, it.Opens)

	hideHere(t, room, `#100`)
	s = targetsScan(user, room)
	_, ok = s.selTapItem(s.selectFor(r), `steal`, `Steal`, r.verb)
	require.False(t, ok, "nothing to act on")
	_, ok = s.selPickLevel(nil, s.selectFor(r), r.verb)
	require.False(t, ok)
}

// declaredRules are the rules the package declares, with a constructor's
// rules for two sample ids; each later task of plan 3d adds the rules it
// declares.
func declaredRules() []*targetRule {
	out := []*targetRule{
		ruleBackpack,
		containerContentRule(`wooden chest`), containerContentRule(`iron box`),
		// Interact's rows (Task 4).
		ruleTalk, ruleConsider, ruleLook, ruleGet, ruleLoot, ruleCorpse, ruleContainer, ruleLock,
		ruleRecipient, ruleMark, ruleShadow, ruleDisenchant,
		// More > People (plan 3b-1c-2).
		ruleFollow, ruleInvite,
		// Items' list (plan 3b-2c).
		ruleWorn, ruleHeld,
		// Attack, Taunt's level and the moves (Task 5).
		ruleAttack, ruleSwitch, ruleTaunt,
		// The enchant slot pick (Task 9), for two recipes.
		enchantRule(&crafting.RecipeSpec{RecipeId: `t-bond`, Name: `Test Bond`, TargetType: `ring`}),
		enchantRule(&crafting.RecipeSpec{RecipeId: `t-aegis`, Name: `Test Aegis`, TargetType: `offhand`}),
	}
	for _, m := range actions.PlayerMoves {
		if r := moveRule(m); r != nil {
			out = append(out, r)
		}
	}
	return out
}

// spellRuleSamples are shipped spells by aim, two of each aim that has a
// rule (identify is the only shipped identify spell), and one of each that
// has none: TestTargets_RuleNamesAreUnique adds their rules (spellRule).
var spellRuleSamples = map[spellAim][]string{
	aimsFoe:    {`conviction-spike`, `mind-spike`},
	aimsAlly:   {`heal`, `purge-affliction`},
	aimsCorpse: {`raise-skeleton`, `raise-zombie`},
	aimsItem:   {`identify`},
	aimsArea:   {`sparks`},
	aimsNone:   {`fold-anchor`},
}

// Every declared rule has its own name: the selection memo is keyed by name
// (P5), so two rules of one name would serve one's list to the other.
func TestTargets_RuleNamesAreUnique(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	knowsShippedSpells(t, user)
	rules := declaredRules()
	for aim, ids := range spellRuleSamples {
		for _, id := range ids {
			sp := spells.GetSpell(id)
			require.NotNil(t, sp, "premise: %s ships", id)
			require.Equal(t, aim, spellAimOf(sp), "premise: %s's aim", id)
			r := spellRule(sp)
			if aim == aimsNone || aim == aimsArea {
				require.Nil(t, r, "%s takes no target, so it has no rule", id)
				continue
			}
			require.NotNil(t, r, "%s takes a target", id)
			rules = append(rules, r)
		}
	}
	seen := map[string]bool{}
	for _, r := range rules {
		require.NotEmpty(t, r.name)
		require.False(t, seen[r.name], "two rules are named %q", r.name)
		seen[r.name] = true
	}
}

// A move that aims at nothing has no rule and always runs bare (U23): out of
// a fight with two creatures to aim at, venom-coat still sends its bare
// verb and opens no pick.
func TestTargets_MoveAimNoneRunsBare(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	addCalmSkeleton(t, user, room, 101)
	m, ok := actions.PlayerMoveFor(`venom-coat`)
	require.True(t, ok)
	require.Equal(t, actions.MoveAimNone, m.Aim, "premise: venom-coat aims at nothing")
	s := attackScanOf(interactCtx(user, room))
	require.False(t, s.combat, "premise: out of a fight")
	require.Equal(t, 2, s.countOf(foeKey), "premise: two creatures a move could aim at")

	require.Nil(t, moveRule(m))
	it := s.moveItem(m, false)
	require.Equal(t, `venom-coat`, it.Line)
	require.False(t, it.Opens)
	require.Empty(t, it.Sub)
	require.Empty(t, it.Ref)
}

// canBeBare reports whether a rule's default can send the bare line.
func canBeBare(r *targetRule) bool {
	switch r.deflt {
	case dfSelf, dfFoeElseOneHostile, dfGameAims, dfBareIfOnly:
		return true
	}
	return false
}

// A rule whose tap can send the bare line has a line to send; and a bare
// selection of a rule with none builds an item with no line, never a panic.
func TestTargets_BareRulesHaveALine(t *testing.T) {
	for _, r := range declaredRules() {
		require.False(t, canBeBare(r) && r.line == nil, "rule %q can be bare and has no line", r.name)
	}
	require.True(t, canBeBare(&targetRule{deflt: dfSelf}), "premise: the check can fail")
	s := &interactScan{}
	it, ok := s.selTapItem(selection{rule: &targetRule{name: `t-no-line`, deflt: dfSelf}, bare: true}, `k`, `K`, `K`)
	require.True(t, ok)
	require.Empty(t, it.Line)
}

// One scan per kind, need and parameter: three rules of one key, each with
// its own name and default, scan the room once.
func TestTargets_OneScanPerKind(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	s := targetsScan(user, room)
	before := s.scans
	for _, r := range []*targetRule{
		{name: `t-a`, kind: tkFoe, need: messaging.SightShapes, deflt: dfOneHostile, line: lineFor(`a`)},
		{name: `t-b`, kind: tkFoe, need: messaging.SightShapes, deflt: dfNone, line: lineFor(`b`)},
		{name: `t-c`, kind: tkFoe, need: messaging.SightShapes, deflt: dfGameAims, line: lineFor(`c`)},
	} {
		s.selectFor(r)
	}
	require.Equal(t, before+1, s.scans)
	s.selectFor(&targetRule{name: `t-d`, kind: tkFoe, need: messaging.SightFull, deflt: dfNone})
	require.Equal(t, before+2, s.scans, "another need is another scan")
}

// A memo hit by a rule's name with another kind is a clash: a panic in a
// test binary (P5).
func TestTargets_RuleNameClash(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	s := targetsScan(user, room)
	s.selectFor(&targetRule{name: `t-clash`, kind: tkFoe, need: messaging.SightShapes, deflt: dfNone})
	require.NotPanics(t, func() {
		s.selectFor(&targetRule{name: `t-clash`, kind: tkFoe, need: messaging.SightShapes, deflt: dfNone})
	}, "a second rule of one name and one shape is a memo hit")
	require.Panics(t, func() {
		s.selectFor(&targetRule{name: `t-clash`, kind: tkCreature, need: messaging.SightShapes, deflt: dfNone})
	})
}

// The face reads (P4) agree with the selection and build none: counted
// through the iterator, with the selection memo left empty, in the scenes of
// TestTargets_OneHostile; and after a real top build in every touch scene.
func TestTargets_FaceCounts(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	addCalmSkeleton(t, user, room, 101)
	k := candKey{kind: tkFoe, need: messaging.SightShapes}
	r := &targetRule{name: `t-face`, kind: tkFoe, need: messaging.SightShapes, deflt: dfOneHostile, line: lineFor(`attack`)}
	check := func(t *testing.T, wantHostile int) {
		t.Helper()
		s := targetsScan(user, room)
		count := s.countOf(k)
		listed, unlisted := s.listed(k, `#101`), s.listed(k, `@2`)
		one, oneOk := s.oneHostileRef()
		require.Empty(t, s.sels, "the face reads build no selection")
		sel := s.selectFor(r)
		n := 0
		for _, c := range sel.list {
			if c.hostile {
				n++
			}
		}
		require.Equal(t, wantHostile, n)
		require.Equal(t, wantHostile == 1, oneOk, "oneHostileRef names one exactly when one is hostile")
		require.Equal(t, len(sel.list), count)
		require.True(t, listed)
		require.False(t, unlisted, "a player at full sight is never listed")
		require.Equal(t, sel.def != nil, oneOk)
		if oneOk {
			require.Equal(t, sel.def.ref, one.Ref)
		}
	}
	t.Run(`one hostile`, func(t *testing.T) { check(t, 1) })
	t.Run(`two hostile`, func(t *testing.T) {
		makeHostile(t, 101, true)
		check(t, 2)
	})

	for _, sc := range touchScenes {
		for _, d := range goldenDecks {
			t.Run(sc.name+`/`+d.name, func(t *testing.T) {
				user, room := startScene(t, sc)
				ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: d.deck, ScreenReader: sc.sr}
				buttons.BuildTop(ctx)
				require.Empty(t, interactScanOf(ctx).sels, "the top build made a selection")
			})
		}
	}
}

// The enchant slot pick (#779 plan 3d Task 9, spec 4.3): Craft's enchant
// recipe item asks which ring (wrist, weapon, shield) when two are worn, and
// crafts at once with one, as typed craft picks the only one itself.

// enchanter is twoRingScene for t: an enchanter at an enchanting circle with
// Test Bond (a ring enchant) known and its material carried, wearing a copper
// ring and a silver ring.
func enchanter(t *testing.T) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	return startScene(t, touchScene{name: `an enchanter`, setup: twoRingScene})
}

// craftLevelAt is the Craft level at path below Craft, built afresh, its
// items in order; ok false when it does not build.
func craftLevelAt(user *users.UserRecord, room *rooms.Room, path ...string) ([]buttons.Item, bool) {
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: append([]string{`craft`}, path...)})
	return lf.Items, ok
}

// recipeItem is the Craft level's item for the recipe id.
func recipeItem(t *testing.T, user *users.UserRecord, room *rooms.Room, id string) buttons.Item {
	t.Helper()
	its, ok := craftLevelAt(user, room)
	require.True(t, ok, "premise: the Craft level builds")
	for _, it := range its {
		if it.Key == id {
			return it
		}
	}
	t.Fatalf("premise: the Craft level lists %s", id)
	return buttons.Item{}
}

// openSlotPick opens, on ctx through the real deck, Interact, then Craft,
// then the recipe whose aria starts with "Craft <recipe>", and returns the
// slot level it opens.
func openSlotPick(t *testing.T, ctx *buttons.Context, recipe string) buttons.Level {
	t.Helper()
	byAria := func(lv buttons.Level, prefix string) string {
		for _, b := range lv.Items {
			if strings.HasPrefix(b.Aria, prefix) {
				return b.Id
			}
		}
		t.Fatalf("premise: a button reads %q", prefix)
		return ``
	}
	top := buttons.Open(ctx.Fresh(), buttons.RoleId(ctx.User.UserId, buttons.RoleInteract), 1, false).Level
	craft := buttons.Open(ctx.Fresh(), byAria(top, `Craft`), 2, false).Level
	pick := buttons.Open(ctx.Fresh(), byAria(craft, `Craft `+recipe), 3, false)
	require.False(t, pick.Reset, "the recipe opens its slot pick")
	return pick.Level
}

// One ring: the recipe item crafts at once, as typed craft picks the only
// ring itself.
func TestEnchant_OneRingCraftsAtOnce(t *testing.T) {
	user, room := enchanter(t)
	user.Character.Equipment.Ring2 = items.Item{}
	it := recipeItem(t, user, room, `t-bond`)
	require.Equal(t, `craft Test Bond`, it.Line)
	require.False(t, it.Opens)
	require.Empty(t, it.LongSub)
	_, ok := craftLevelAt(user, room, `t-bond`)
	require.False(t, ok, "one ring has no slot pick")
}

// Two rings: the recipe item opens the pick, which lists each ring by name in
// typed craft's order, keyed by its UUID, its line naming its slot as typing
// does; the second's line starts the enchant on the second ring.
func TestEnchant_TwoRingsAskWhichRing(t *testing.T) {
	user, room := enchanter(t)
	eq := &user.Character.Equipment
	it := recipeItem(t, user, room, `t-bond`)
	require.True(t, it.Opens)
	require.Equal(t, `t-bond`, it.Sub)
	require.Empty(t, it.Line)

	its, ok := craftLevelAt(user, room, `t-bond`)
	require.True(t, ok)
	require.Len(t, its, 2)
	copper, silver := eq.Ring.DisplayNameFor(user.UserId), eq.Ring2.DisplayNameFor(user.UserId)
	require.Equal(t, []string{copper, silver}, []string{its[0].Label, its[1].Label}, "the copper ring, then the silver")
	require.Equal(t, []string{eq.Ring.UUID.String(), eq.Ring2.UUID.String()}, []string{its[0].Key, its[1].Key})
	require.Equal(t, []string{`craft Test Bond ring#1`, `craft Test Bond ring#2`}, []string{its[0].Line, its[1].Line})
	require.Equal(t, `Test Bond on your `+silver, its[1].Aria)
	require.Empty(t, its[1].Ref, "a worn item is no room object")

	ctx := interactCtx(user, room)
	pick := openSlotPick(t, ctx, `Test Bond`)
	require.Len(t, pick.Items, 2)
	res := buttons.Press(ctx.Fresh(), pick.Items[1].Id, false)
	require.True(t, res.OK)
	require.Equal(t, `craft Test Bond ring#2`, res.Line)
	runLine(t, user, res.Line)
	cd, busy := user.Character.Activity.CraftingData()
	require.True(t, busy, "the enchant began")
	require.Equal(t, `worn - ring2`, cd.TargetSlot)
}

// A ring swapped for another after the pick opened: its item is stale.
func TestEnchant_ASwappedRingIsStale(t *testing.T) {
	user, room := enchanter(t)
	ctx := interactCtx(user, room)
	pick := openSlotPick(t, ctx, `Test Bond`)
	require.Len(t, pick.Items, 2)
	require.True(t, buttons.Press(ctx.Fresh(), pick.Items[1].Id, false).OK, "premise: it presses")
	user.Character.Equipment.Ring2 = items.Item{ItemId: 96032, UUID: items.NewItemUUID(), Spec: &items.ItemSpec{ItemId: 96032, Name: "silver ring", Type: items.Ring}}
	require.False(t, buttons.Press(ctx.Fresh(), pick.Items[1].Id, false).OK, "another ring sits where the pick saw this one")
}

// The two rings trading places after the pick opened: the silver ring's item
// (ring#2, now the copper ring's place) is refused, never run on the copper
// ring. Craft is never offered in a fight (U10), so this swap is the real
// hazard.
func TestEnchant_SwappedPlacesAreStale(t *testing.T) {
	user, room := enchanter(t)
	eq := &user.Character.Equipment
	ctx := interactCtx(user, room)
	pick := openSlotPick(t, ctx, `Test Bond`)
	require.Len(t, pick.Items, 2)
	res := buttons.Press(ctx.Fresh(), pick.Items[1].Id, false)
	require.True(t, res.OK, "premise: it presses")
	require.Equal(t, `craft Test Bond ring#2`, res.Line, "premise: the silver ring's item")
	eq.Ring, eq.Ring2 = eq.Ring2, eq.Ring
	require.False(t, buttons.Press(ctx.Fresh(), pick.Items[1].Id, false).OK, "ring#2 is now the copper ring")
}

// Two rings of one name: the deck numbers their labels and their arias, so
// the player can tell them apart.
func TestEnchant_TwoRingsOfOneName(t *testing.T) {
	user, room := enchanter(t)
	user.Character.Equipment.Ring2.Spec = &items.ItemSpec{ItemId: 96032, Name: "copper ring", Type: items.Ring}
	pick := openSlotPick(t, interactCtx(user, room), `Test Bond`)
	require.Len(t, pick.Items, 2)
	// distinctLabels numbers the clash by cell order (Ring's item first), and
	// buildLevel gives each item's own aria the same " #N" tail.
	require.Equal(t, []string{`Copper Ring #1`, `Copper Ring #2`}, []string{pick.Items[0].Label, pick.Items[1].Label})
	require.Equal(t, []string{`Test Bond on your Copper Ring #1`, `Test Bond on your Copper Ring #2`},
		[]string{pick.Items[0].Aria, pick.Items[1].Aria})
}

// Missing materials: the pick still opens (P6), every slot dimmed, its aria
// saying why after any #N clash number (#1007, U14).
func TestEnchant_MissingMaterialsDimTheSlots(t *testing.T) {
	user, room := enchanter(t)
	user.Character.Items = nil
	it := recipeItem(t, user, room, `t-bond`)
	require.True(t, it.Opens)
	require.True(t, it.Dim)
	require.Equal(t, lacksMaterials, it.AriaNote)
	its, ok := craftLevelAt(user, room, `t-bond`)
	require.True(t, ok)
	require.Len(t, its, 2)
	for _, it := range its {
		require.True(t, it.Dim, "%s is dimmed", it.Label)
		require.Equal(t, lacksMaterials, it.AriaNote, "%q carries lacksMaterials in AriaNote", it.Label)
	}

	// #1007: two rings of the same name with missing materials put #N before
	// "(you lack the materials)".
	user.Character.Equipment.Ring2.Spec = &items.ItemSpec{ItemId: 96032, Name: "copper ring", Type: items.Ring}
	pick := openSlotPick(t, interactCtx(user, room), `Test Bond`)
	require.Len(t, pick.Items, 2)
	require.Equal(t, []string{
		`Test Bond on your Copper Ring #1 (you lack the materials)`,
		`Test Bond on your Copper Ring #2 (you lack the materials)`,
	}, []string{pick.Items[0].Aria, pick.Items[1].Aria})
}

// #1025: container button labels are capitalized uniformly across Look,
// Open/Unlock/Lock/Picklock, Get, and Put, while command lines stay lowercase.
func TestInteract_ContainerLabelsAreCapitalizedUniformly(t *testing.T) {
	user, room := enchanter(t)
	keepRoom(t, room)
	room.Containers = map[string]rooms.Container{
		"lockbox": {
			Lock:  gamelock.Lock{Difficulty: 5},
			Items: []items.Item{items.New(1)},
		},
		"chest": {
			Lock: gamelock.Lock{Difficulty: 5},
		},
	}
	user.Character.SetKey(fmt.Sprintf("key-%d-lockbox", room.RoomId), "1")
	user.Character.SetKey(fmt.Sprintf("key-%d-chest", room.RoomId), "1")
	findBtn := func(lv buttons.Level, label string) buttons.Button {
		t.Helper()
		for _, b := range lv.Items {
			if b.Label == label {
				return b
			}
		}
		t.Fatalf("button %q not found in %+v", label, lv.Items)
		return buttons.Button{}
	}

	ctx := interactCtx(user, room)
	top := buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false).Level

	// Look (long press on Look opens room things including containers)
	lookBtn := findBtn(top, "Look")
	lookLv := buttons.Open(ctx.Fresh(), lookBtn.Id, 2, true).Level
	lookBox := findBtn(lookLv, "Lockbox")
	require.Equal(t, "Lockbox", lookBox.Label)
	res := buttons.Press(ctx.Fresh(), lookBox.Id, false)
	require.True(t, res.OK)
	require.Equal(t, "look lockbox", res.Line)

	// Open (locks level lists the locked containers)
	top = buttons.Open(ctx.Fresh(), buttons.RoleId(user.UserId, buttons.RoleInteract), 3, false).Level
	openBtn := findBtn(top, "Open")
	openLv := buttons.Open(ctx.Fresh(), openBtn.Id, 4, false).Level
	require.Equal(t, "Lockbox", findBtn(openLv, "Lockbox").Label)
	require.Equal(t, "Chest", findBtn(openLv, "Chest").Label)
}

// A shield enchant lists the shields worn, named as typing names them.
func TestEnchant_AShieldListsShieldSlots(t *testing.T) {
	user, room := enchanter(t)
	c := user.Character
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{RecipeId: "t-aegis", Name: "Test Aegis", Skill: string(skills.Enchanting), SkillMinimum: 1,
		Station: enchantingCircle, EnchantType: "fire", TargetType: "offhand", TimeRounds: 2, SuccessMessage: "You finish your work.",
		Ingredients: []crafting.RecipeIngredient{{ItemTag: "dust", Quantity: 1}}})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest("t-aegis") })
	c.KnownRecipes = map[string]int{"t-bond": 1, "t-aegis": 1}
	off, arm := c.Equipment.Offhand, c.Equipment.ExtraArm1
	t.Cleanup(func() { c.Equipment.Offhand, c.Equipment.ExtraArm1 = off, arm })
	c.Equipment.Offhand = items.Item{ItemId: 96033, UUID: items.NewItemUUID(), Spec: &items.ItemSpec{ItemId: 96033, Name: "oak shield", Type: items.Offhand}}
	c.Equipment.ExtraArm1 = items.Item{ItemId: 96034, UUID: items.NewItemUUID(), Spec: &items.ItemSpec{ItemId: 96034, Name: "iron shield", Type: items.Offhand}}
	require.True(t, recipeItem(t, user, room, `t-aegis`).Opens)
	its, ok := craftLevelAt(user, room, `t-aegis`)
	require.True(t, ok)
	require.Len(t, its, 2)
	require.Equal(t, []string{`craft Test Aegis shield#1`, `craft Test Aegis shield#2`}, []string{its[0].Line, its[1].Line})
	require.Equal(t, []string{c.Equipment.Offhand.DisplayNameFor(user.UserId), c.Equipment.ExtraArm1.DisplayNameFor(user.UserId)},
		[]string{its[0].Label, its[1].Label}, "the offhand's shield, then the extra arm's")
}

// The worn slots are read once per target type a build, however many
// enchants of that type the player knows: the Interact level, the Craft
// level and a slot pick, built on one context, with three ring enchants and
// two shield enchants, read the slots twice (the build's candidate cache).
func TestEnchant_OneSlotReadPerTargetType(t *testing.T) {
	user, room := enchanter(t)
	c := user.Character
	known := map[string]int{"t-bond": 1}
	for _, x := range []struct{ id, name, target string }{
		{"t-bond2", "Test Bond Two", "ring"}, {"t-bond3", "Test Bond Three", "ring"},
		{"t-aegis", "Test Aegis", "offhand"}, {"t-aegis2", "Test Aegis Two", "offhand"},
	} {
		crafting.RegisterRecipeForTest(&crafting.RecipeSpec{RecipeId: x.id, Name: x.name, Skill: string(skills.Enchanting), SkillMinimum: 1,
			Station: enchantingCircle, EnchantType: "fire", TargetType: x.target, TimeRounds: 2, SuccessMessage: "You finish your work.",
			Ingredients: []crafting.RecipeIngredient{{ItemTag: "dust", Quantity: 1}}})
		t.Cleanup(func() { crafting.UnregisterRecipeForTest(x.id) })
		known[x.id] = 1
	}
	c.KnownRecipes = known
	off, arm := c.Equipment.Offhand, c.Equipment.ExtraArm1
	t.Cleanup(func() { c.Equipment.Offhand, c.Equipment.ExtraArm1 = off, arm })
	c.Equipment.Offhand = items.Item{ItemId: 96033, UUID: items.NewItemUUID(), Spec: &items.ItemSpec{ItemId: 96033, Name: "oak shield", Type: items.Offhand}}
	c.Equipment.ExtraArm1 = items.Item{ItemId: 96034, UUID: items.NewItemUUID(), Spec: &items.ItemSpec{ItemId: 96034, Name: "iron shield", Type: items.Offhand}}

	ctx := interactCtx(user, room)
	for _, path := range [][]string{{}, {`craft`}, {`craft`, `t-bond`}, {`craft`, `t-aegis`}} {
		_, ok := interactProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleInteract, Path: path})
		require.True(t, ok, "premise: the level at %v builds", path)
	}
	require.Equal(t, 2, interactScanOf(ctx).slotReads, "one read of the rings and one of the shields")
}

// No ring worn: the recipe item is today's (typed craft refuses with "You
// don't have a ring equipped").
func TestEnchant_NoRingKeepsTodaysButton(t *testing.T) {
	user, room := enchanter(t)
	user.Character.Equipment.Ring, user.Character.Equipment.Ring2 = items.Item{}, items.Item{}
	it := recipeItem(t, user, room, `t-bond`)
	require.Equal(t, `craft Test Bond`, it.Line)
	require.Equal(t, `Craft Test Bond`, it.Aria)
	require.False(t, it.Opens)
	require.Empty(t, it.LongSub)
	_, ok := craftLevelAt(user, room, `t-bond`)
	require.False(t, ok, "no ring has no slot pick")
}
