package usercommands

import (
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/uuid"
	"github.com/stretchr/testify/require"
)

// recoverKeys is More > Recover's keys (and below it, path) on the upright
// deck in the state user is in.
func recoverKeys(t *testing.T, ctx *buttons.Context, path ...string) []string {
	t.Helper()
	keys := []string{}
	for _, it := range moreLevel(t, ctx, append([]string{buttons.GroupRecover}, path...)...) {
		keys = append(keys, it.Key)
	}
	return keys
}

// Spec 3b section 2: Recover's posture row by position, from postureRow;
// every item speaks.
func TestRecover_PostureRowByPosition(t *testing.T) {
	user, room := edqScene(t)
	seedSleep(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	forgetDeck(t, user)

	setCombatPositionParallel(c, position.Standing)
	require.Equal(t, []string{"rest", "sleep"}, recoverKeys(t, interactCtx(user, room)))
	c.Position = position.NewMachine()
	require.NoError(t, c.Position.TransitionToSitting(state.TransitionReason{Trigger: "test"}))
	require.Equal(t, []string{"sleep", "stand"}, recoverKeys(t, interactCtx(user, room)))
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupRecover) {
		require.NotEmpty(t, it.Aria, it.Key)
		require.Equal(t, it.Key, it.Line, "a posture runs its own word")
	}
	setCombatPositionParallel(c, position.Prone)
	require.Equal(t, []string{"stand"}, recoverKeys(t, interactCtx(user, room)))
	setCombatPositionParallel(c, position.Standing)
	fallAsleep(t, user)
	require.Equal(t, []string{"wake"}, recoverKeys(t, interactCtx(user, room)), "nothing carried: Wake alone")
}

// The posture row walked through the real commands, as a player taps it:
// Rest sits you down and Recover offers Sleep and Stand; Sleep puts you to
// sleep and Recover offers Wake; Wake gets you up and brings Rest and Sleep
// back. From your feet, Sleep sits you down and puts you to sleep, and Wake
// gets you up again (owner 2026-12-14).
func TestRecover_PostureRowThroughTheCommands(t *testing.T) {
	user, room := edqScene(t)
	seedSleep(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	t.Cleanup(func() { c.RemoveCondition(sleepConditionId) })
	forgetDeck(t, user)
	setCombatPositionParallel(c, position.Standing)

	require.Equal(t, []string{"rest", "sleep"}, recoverKeys(t, interactCtx(user, room)))
	t.Log(runLine(t, user, "rest"))
	require.Equal(t, []string{"sleep", "stand"}, recoverKeys(t, interactCtx(user, room)), "after rest")
	t.Log(runLine(t, user, "sleep"))
	require.Equal(t, []string{"wake"}, recoverKeys(t, interactCtx(user, room)), "after sleep")
	t.Log(runLine(t, user, "wake"))
	require.True(t, c.IsStanding(), "wake stands a sitter")
	require.Equal(t, []string{"rest", "sleep"}, recoverKeys(t, interactCtx(user, room)), "after wake")

	lines := runLine(t, user, "sleep")
	t.Log(lines)
	require.True(t, c.HasConditionFlag(conditions.Sleeping), "sleep from your feet: asleep")
	require.True(t, c.IsSitting(), "sleep from your feet: sitting")
	require.Contains(t, strings.Join(lines, "\n"), "You sit down.", "narrated as rest narrates it")
	require.Equal(t, []string{"wake"}, recoverKeys(t, interactCtx(user, room)), "after sleep from standing")
	t.Log(runLine(t, user, "wake"))
	require.False(t, c.HasConditionFlag(conditions.Sleeping), "woken")
	require.True(t, c.IsStanding(), "wake gets you up")
	require.Equal(t, []string{"rest", "sleep"}, recoverKeys(t, interactCtx(user, room)), "after wake")
}

// A posture button is bound to the position it was built for (B31): Stand
// built while sitting is refused once the player stood, and Stand built
// prone is refused once a fight starts (postureOffered, R16). Sitting to
// standing keeps the deck's state (J43), so the level is still current and
// Press runs Holds itself (J41); the fight case calls Holds directly, as a
// state change would rebuild the path first.
func TestRecover_StalePostureIsRefused(t *testing.T) {
	user, room := edqScene(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	forgetDeck(t, user)
	c.Position = position.NewMachine()
	require.NoError(t, c.Position.TransitionToSitting(state.TransitionReason{Trigger: "test"}))
	ctx := interactCtx(user, room)
	recover := openPathOn(t, ctx, buttons.RoleMore, "Recover")
	stand := buttonByAria(t, recover, "Stand up")
	require.True(t, buttons.Press(ctx.Fresh(), stand.Id, false).OK, "probe: seated, Stand presses")
	runLine(t, user, "stand")
	require.Equal(t, buttons.StateFree, ctx.Fresh().State, "premise: the level is still current")
	require.False(t, buttons.Press(ctx.Fresh(), stand.Id, false).OK, "standing now: the old Stand is stale")

	setCombatPositionParallel(c, position.Prone)
	var prone buttons.Item
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupRecover) {
		if it.Key == "stand" {
			prone = it
		}
	}
	require.NotNil(t, prone.Holds, "premise: prone, Recover offers Stand")
	require.True(t, prone.Holds(interactCtx(user, room)), "probe: prone out of a fight, Stand holds")
	fight(t, user)
	setCombatPositionParallel(c, position.Prone)
	require.Equal(t, buttons.StateCombat, interactCtx(user, room).State, "premise: in a fight")
	require.False(t, prone.Holds(interactCtx(user, room)), "in a fight the Flee cell has Stand")
}

// Spec 3b section 2 and 1.1a: Eat or drink lists the food and drink eat
// takes, the pack before the bandolier, one button per stack with the
// panel's face; each line names its pile with the verb its type takes.
func TestRecover_EatOrDrinkListsWhatEatTakes(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	user.Character.Items = []items.Item{items.New(edqBreadId), items.New(edqBreadId), items.New(edqTeaId), items.New(edqTonicId)}
	user.Character.PotionItems = []items.Item{items.New(edqHerbalId)}
	ctx := interactCtx(user, room)
	require.Equal(t, []string{"rest", "sleep", "eat", "quaff"}, recoverKeys(t, ctx))

	lf := moreLevel(t, ctx, buttons.GroupRecover, "eat")
	require.Len(t, lf, 3, "bread x2, tea, Herbal Tea; the tonic is quaff's")
	require.Equal(t, 2, lf[0].Item.Count)
	require.True(t, strings.HasPrefix(lf[0].Line, "eat @pile:"), lf[0].Line)
	require.True(t, strings.HasPrefix(lf[1].Line, "drink @pile:"), "tea is a drink: %s", lf[1].Line)
	require.Contains(t, lf[2].Aria, "in your bandolier")
	for _, it := range lf {
		require.NotNil(t, it.Holds, it.Key)
	}
}

// Quaff lists potions, the bandolier before the pack, and never a throwable.
func TestRecover_QuaffListsBandolierFirst(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	user.Character.Items = []items.Item{items.New(edqSteadyId), items.New(edqBreadId)}
	user.Character.PotionItems = []items.Item{items.New(edqTonicId), items.New(edqTeaBombId)}
	lf := moreLevel(t, interactCtx(user, room), buttons.GroupRecover, "quaff")
	require.Len(t, lf, 2, "the tonic and the Lake-tonic; not the Tea Bomb or the bread")
	require.Contains(t, lf[0].Aria, "in your bandolier")
	require.Contains(t, lf[1].Aria, "in your pack")
	for _, it := range lf {
		require.True(t, strings.HasPrefix(it.Line, "quaff @pile:"), it.Line)
	}
}

// recoverCarry gives user a fresh load: in the pack bread, tea, Herbal Tea,
// a tonic, the Lake-tonic and tea leaves; in the bandolier Herbal Tea, a
// tonic and a Tea Bomb. Herbal Tea (food) and the tonic (a potion) are in
// both places, one stack each (J50).
func recoverCarry(user *users.UserRecord) {
	c := user.Character
	c.Items = []items.Item{items.New(edqBreadId), items.New(edqTeaId), items.New(edqHerbalId),
		items.New(edqTonicId), items.New(edqSteadyId), items.New(edqTeaLeafId)}
	c.PotionItems = []items.Item{items.New(edqHerbalId), items.New(edqTonicId), items.New(edqTeaBombId)}
}

// tookOne runs line on a fresh recoverCarry and returns the stack key and
// the place of the one copy it took, "" when it took none; more than one
// fails the test.
func tookOne(t *testing.T, user *users.UserRecord, line string) (key, place string) {
	t.Helper()
	recoverCarry(user)
	c := user.Character
	spoiled := c.SpoiledNow()
	type where struct{ key, place string }
	before := map[uuid.UUID]where{}
	for _, it := range c.Items {
		before[it.UUID] = where{items.StackKey(it, spoiled(it)), placePack}
	}
	for _, it := range c.PotionItems {
		before[it.UUID] = where{items.StackKey(it, spoiled(it)), placeBandolier}
	}
	runLine(t, user, line)
	for _, it := range append(slices.Clone(c.Items), c.PotionItems...) {
		delete(before, it.UUID)
	}
	require.LessOrEqual(t, len(before), 1, "%s took one copy at most", line)
	for _, w := range before {
		return w.key, w.place
	}
	return "", ""
}

// One reach per verb (spec 3b section 3.2, 6), both ways, against a load
// with one stack in both places. Every listed button, run as typed, takes
// exactly one copy of its own stack from the place its aria names; and
// every carried stack the real command takes, asked for by its pile ref, is
// listed. A list that leaves something out, names the wrong place, or lists
// what the command refuses fails here.
func TestRecover_EachButtonTakesWhatItNames(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	for _, sub := range []string{"eat", "quaff"} {
		recoverCarry(user)
		listed := map[string]bool{}
		for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupRecover, sub) {
			listed[it.Key] = true
			key, place := tookOne(t, user, it.Line)
			require.Equal(t, it.Key, key, "%s took a copy of its own stack", it.Line)
			require.True(t, strings.HasSuffix(it.Aria, place), "%s took from %s, as %q names", it.Line, place, it.Aria)
		}
		recoverCarry(user)
		c := user.Character
		for _, st := range items.Stacks(append(slices.Clone(c.Items), c.PotionItems...), c.SpoiledNow()) {
			verb := sub
			if sub == "eat" && st.Item.GetSpec().Type == items.Drink {
				verb = "drink"
			}
			if key, _ := tookOne(t, user, verb+" "+items.PileRef(st.Key())); key != "" {
				require.True(t, listed[st.Key()], "%s takes %s, so its list shows it", verb, st.Item.Name)
			}
		}
	}
}

// Asleep, More adds no rule of its own (spec 2: the layout decides): Recover
// holds Wake and, with food and a potion carried, Eat or drink and Quaff; a
// tap wakes the player and eats, as typing does (J9). The owner's answer A
// to the plan's Question 2 (2026-12-12).
func TestRecover_AsleepHoldsWakeAndWhatYouCarry(t *testing.T) {
	user, room := edqScene(t)
	seedSleep(t)
	forgetDeck(t, user)
	user.Character.Items = []items.Item{items.New(edqBreadId)}
	user.Character.PotionItems = []items.Item{items.New(edqTonicId)}
	fallAsleep(t, user)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateAsleep, ctx.State, "premise: asleep")
	require.Equal(t, []string{"wake", "eat", "quaff"}, recoverKeys(t, ctx))
	bread := moreLevel(t, ctx, buttons.GroupRecover, "eat")
	require.Len(t, bread, 1, "premise: the bread is listed")
	runLine(t, user, bread[0].Line)
	require.False(t, user.Character.HasConditionFlag(conditions.Sleeping), "the tap woke the player")
	require.Empty(t, user.Character.Items, "and ate the bread")
}

// In a fight Recover has no posture row: Stand is the Flee cell's (O15,
// R16), and Rest, Sleep and Wake are not allowed. A potion is carried, so
// Recover stays on the level and the test reads its keys, not its absence.
//
// fightKit's healing potion adds its condition to the registry
// seedAllRegistries built, which edqScene's sight scene swaps out, so this
// test seeds as fightKit's other callers do. That potion is an inline spec
// with no registry entry, which every carried list skips (Item.IsValid, as
// tkCarried skips one), so the test also carries a registered tonic in the
// bandolier for Quaff to list.
func TestRecover_InAFightOnlyQuaff(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		edqTonicId: {ItemId: edqTonicId, Name: "test tonic", Type: items.Potion, Subtype: items.Drinkable, Uses: 1},
	}))
	user, room := getTestUserAndRoom(t)
	c := user.Character
	origItems, origPotions := c.Items, c.PotionItems
	t.Cleanup(func() { c.Items, c.PotionItems = origItems, origPotions })
	c.Items, c.PotionItems = nil, []items.Item{items.New(edqTonicId)}
	forgetDeck(t, user)
	fightKit(t, user)
	t.Cleanup(func() { setCombatPositionParallel(user.Character, position.Standing) })
	setCombatPositionParallel(user.Character, position.Prone)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateCombat, ctx.State, "premise: a real fight")
	require.Equal(t, []string{"quaff"}, recoverKeys(t, ctx), "no Stand: the Flee cell's")
}

// B31: a pile's button is refused once no copy is left, while its level
// still builds (a second food stays), so Holds refuses it and not a
// vanished path (J41); spoiled food is never listed.
func TestRecover_StaleAndSpoiled(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	user.Character.Items = []items.Item{items.New(edqBreadId), items.New(edqTeaId)}
	ctx := interactCtx(user, room)
	eat := openPathOn(t, ctx, buttons.RoleMore, "Recover", "Eat or drink")
	b := buttonByAria(t, eat, "Eat Test Bread")
	require.True(t, buttons.Press(ctx.Fresh(), b.Id, false).OK, "probe: with the bread carried, its button presses")
	user.Character.Items = []items.Item{items.New(edqTeaId)}
	require.Contains(t, recoverKeys(t, interactCtx(user, room)), "eat", "premise: Eat or drink still builds")
	require.False(t, buttons.Press(ctx.Fresh(), b.Id, false).OK, "the bread is gone")

	user.Character.Items = []items.Item{spoiledFoodForTest(t)}
	require.NotContains(t, recoverKeys(t, interactCtx(user, room)), "eat", "spoiled food only: no Eat or drink")
}
