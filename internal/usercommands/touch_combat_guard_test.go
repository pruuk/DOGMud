package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Guards 1, 4, 5 and 6 of the touch arc for the combat state (spec section
// 11; plan 3c Task 10), walking the real Attack and combat cells.

// combatCellKinds is each combat-state cell (plan 3c K1, K2, K11) and the
// shortcut kind its provider names: Flee is fixed (no kind), the moves are
// combat moves, the contextual slots contextual, the acting cell Cancel's.
var combatCellKinds = map[string]string{
	buttons.CellFlee:     ``,
	buttons.CellMove1:    `combat-move`,
	buttons.CellMove2:    `combat-move`,
	buttons.CellMove3:    `combat-move`,
	buttons.CellMove4:    `combat-move`,
	buttons.CellContext1: `contextual`,
	buttons.CellContext2: `contextual`,
	buttons.CellContext3: `contextual`,
	buttons.CellActing:   `cancel`,
}

// isWalkedRoot reports whether guard 1 presses the buttons under root:
// Interact's (plan 3a-2), Attack's and the combat cells' (plan 3c), Cast's
// and the Stand cell's (plan 3e).
func isWalkedRoot(root string) bool {
	_, combat := combatCellKinds[root]
	return combat || root == buttons.RoleInteract || root == buttons.RoleAttack ||
		root == buttons.RoleCast || root == buttons.CellStand
}

// engageFoe makes mob id fight user: its own combat target is user, which
// is what "fighting you" means to Attack's tap, Taunt and the target pick
// (S11, K13). It is Task 7's foeHeldBy aimed at the player, which gives the
// mob a fresh combat phase machine (addSkeleton's mobs have none,
// SetInstanceForTest makes none: P4) and puts the old one back at cleanup.
func engageFoe(t *testing.T, user *users.UserRecord, id int) {
	t.Helper()
	foeHeldBy(t, id, state.ActorRef{UserId: user.UserId})
	require.Equal(t, user.UserId, mobs.GetInstance(id).Character.CurrentCombatTarget().UserId,
		"premise: mob %d fights the player", id)
}

// fightKit is the fight the combat cells read: the player fights the
// Skeleton (100), which fights back, with Task 6's loaded bow (fire, a move
// cell: a fixture player has no body parts, so fire is the one move it can
// do) and Task 7's healing potion carried (a contextual slot).
func fightKit(t *testing.T, u *users.UserRecord) {
	t.Helper()
	holdLoadedBow(t, u)
	require.True(t, actions.MoveAvailable(actions.NewUserActorInRoom(u, rooms.LoadRoom(u.Character.RoomId)), `fire`),
		"premise: a loaded bow makes fire a move")
	carry(t, u, healingPotion(t, "Mending Draught"))
	fight(t, u)
	engageFoe(t, u, 100)
}

// calmMob makes mob id not hostile to user (Task 8's makeHostile, off), so
// Attack's tap opens the pick instead of acting (K13).
func calmMob(t *testing.T, user *users.UserRecord, id int) {
	t.Helper()
	makeHostile(t, id, false)
	require.False(t, actions.HostileTo(mobs.GetInstance(id), user), "premise: mob %d is calm", id)
}

// topObject is what a top-level button's line must name (D17), read from
// the world as the deck reads it, since a top-level button carries no Ref:
// Attack's tap names the one creature seen at full sight that is hostile
// to the player (K13, actions.HostileTo; a shape is never the tap's
// target, R1); a fire cell names the fight's target in the form the cell
// sends it (combatTargetRef, K8); the potion slot names the first healing
// potion in quaff's order (actions.FirstHealingPotion, K10), as its key.
// Cast's tap (plan 3e M6) names the target of the last cast the player
// started (buttons.LastCastOf) while it still stands; a guard scene that
// records a cast keeps its target here and legal, so any other target is
// a fault. A bare attack (Attack dim with nothing to attack; it runs as
// typed and picks only a foe already fighting you or your party, P6), a
// bare cast and any other top-level line name nothing.
func topObject(t *testing.T, user *users.UserRecord, room *rooms.Room, line string) (ref, key string) {
	t.Helper()
	verb, rest := SplitInput(line)
	switch {
	case verb == `attack` && rest == ``:
		return ``, ``
	case verb == `attack`:
		var hostile []string
		for _, th := range actions.VisibleHere(user, room).Things {
			if th.Kind != actions.VisibleCreature || th.Sight != messaging.SightFull {
				continue
			}
			if m := mobOf(th.Ref); m != nil && actions.HostileTo(m, user) {
				hostile = append(hostile, th.Ref)
			}
		}
		require.Len(t, hostile, 1, "%q: Attack's tap acts only with one hostile creature seen clearly (K13)", line)
		return hostile[0], ``
	case verb == `fire`:
		target, ok := combatTargetRef(user.Character.CurrentCombatTarget())
		require.True(t, ok, "%q: a fire cell shows only in a fight", line)
		return target, ``
	case verb == `quaff`:
		itm, ok := actions.FirstHealingPotion(user.Character)
		require.True(t, ok, "%q: no healing potion is carried", line)
		return ``, itm.ShorthandId()
	case verb == `cast`:
		rec, ok := buttons.LastCastOf(user.UserId)
		require.True(t, ok, "%q: Cast's tap runs a line only to repeat a cast (M6)", line)
		if _, target := spells.ResolveSpellGreedy(rest); target != `` {
			require.Equal(t, rec.Target, target, "%q: Cast's tap aims at the last cast's target", line)
			return rec.Target, ``
		}
	}
	return ``, ``
}

// hideHeldOrHere is hideRef for a fight's lines, which also name what the
// player carries (the potion slot, K10): a carried item leaves the pack;
// anything else goes as hideRef removes it.
func hideHeldOrHere(t *testing.T, user *users.UserRecord, room *rooms.Room) func(ref string) {
	here := hideRef(t, room)
	return func(ref string) {
		t.Helper()
		if itm, _, ok := user.Character.FindItem(ref); ok && strings.HasPrefix(ref, `!`) {
			require.True(t, user.Character.RemoveItem(itm), ref)
			return
		}
		here(ref)
	}
}

// The Line contract in a fight (plan 3c): fire's cell refuses once its
// target is gone (K8) and the potion slot once the potion is (K10).
func TestTouchGuard_ProvidersCheckTheirObjectAtPressTimeInAFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	fightKit(t, user)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateCombat, ctx.State, "premise")
	buttons.BuildTop(ctx) // the fight's first build settles its moves (K6)
	bad, checked := lineViolations(t, ctx, hideHeldOrHere(t, user, room))
	require.Equal(t, 2, checked, "premise: fire's target and the potion were each checked")
	require.Empty(t, bad)
}

// openAttackLevel opens Attack's level through buttons.Open, as the client
// does (the tap's, or the long press's when long), and maps each item's
// line to its cell. (Task 8's attackLevel, in this package, reads the
// provider's LevelFace directly; this one reads the built Level and its
// cells.)
func openAttackLevel(t *testing.T, user *users.UserRecord, room *rooms.Room, seq int, long bool) (buttons.Level, map[string]int) {
	t.Helper()
	ctx := interactCtx(user, room)
	res := buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleAttack), seq, long)
	require.False(t, res.Reset, "premise: Attack's level opens")
	cells := map[string]int{}
	for _, b := range res.Level.Items {
		if p := buttons.Press(ctx.Fresh(), b.Id, false); p.OK {
			cells[p.Line] = b.Cell
		}
	}
	return res.Level, cells
}

// Guard 4 (spec: "the same item in the same cell when one creature is
// added"): a creature joining the fight moves no item of Attack's long
// level.
func TestTouchGuard_AttackKeepsEachMoveInItsCellWhenACreatureJoins(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	fightKit(t, user)
	castSpell(t, user)
	_, before := openAttackLevel(t, user, room, 1, true)
	for _, want := range []string{"fire #100", "cancel"} {
		require.Contains(t, before, want, "premise: the long level offers %s", want)
	}
	addSkeleton(t, room, 101)
	engageFoe(t, user, 101)
	_, after := openAttackLevel(t, user, room, 2, true)
	for line, cell := range before {
		require.Equal(t, cell, after[line], "%s kept its cell when a foe joined", line)
	}
}

// Guard 4: the fight's target pick keeps every foe's cell when a foe joins
// and when one leaves (A7).
func TestTouchGuard_AttacksTargetPickKeepsItsCellsWhenAFoeComesOrGoes(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	addSkeleton(t, room, 101)
	fight(t, user)
	engageFoe(t, user, 100)
	engageFoe(t, user, 101)
	_, before := openAttackLevel(t, user, room, 1, false)
	require.Len(t, before, 2, "premise: two foes, the tap opens the pick (K13)")
	require.Contains(t, before, "target #101")
	addSkeleton(t, room, 102)
	engageFoe(t, user, 102)
	_, after := openAttackLevel(t, user, room, 3, false)
	require.Len(t, after, 3, "premise: the third foe is offered")
	for line, cell := range before {
		require.Equal(t, cell, after[line], "%s kept its cell when a foe joined", line)
	}
	room.RemoveMob(101)
	_, gone := openAttackLevel(t, user, room, 5, false)
	require.Len(t, gone, 2, "premise: two foes again")
	require.NotContains(t, gone, "target #101")
	for line, cell := range gone {
		require.Equal(t, after[line], cell, "%s kept its cell when a foe left", line)
	}
}

// Guard 4, More (A6): Attack's pick pages as any level does: twelve
// creatures run past the eleven cells beside Back, eleven fit.
func TestTouchGuard_AttacksPickPagesLikeAnyLevel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	calmMob(t, user, 100)
	for id := 101; id <= 111; id++ {
		addSkeleton(t, room, id)
	}
	lv, lines := openAttackLevel(t, user, room, 1, false)
	require.Len(t, lines, 12, "premise: twelve creatures and no player (K15, R1: at full sight a player is never listed)")
	require.True(t, lv.More, "twelve items run past the eleven cells beside Back (B6)")
	last := lv.Items[len(lv.Items)-1] // sorted by cell
	var lastRef string
	for line, cell := range lines {
		if cell == last.Cell {
			_, lastRef = SplitInput(line)
		}
	}
	m := mobOf(lastRef)
	require.NotNil(t, m, "premise: the last cell holds a creature, %q", lastRef)
	room.RemoveMob(m.InstanceId)
	lv, lines = openAttackLevel(t, user, room, 3, false)
	require.Len(t, lines, 11, "premise: eleven creatures")
	require.False(t, lv.More, "eleven fit")
}

// Guard 5 for Attack (plan 3c): a hidden creature, one in the dark, and a
// hidden foe are never the tap's target, never a pick's item, and never
// named by a combat cell (fire refuses an unseen target, K8).
func TestTouchGuard_AttackNeverAimsAtWhatCannotBeSeen(t *testing.T) {
	for _, sc := range []struct {
		name  string
		setup func(t *testing.T, user *users.UserRecord, room *rooms.Room)
	}{
		{"a hidden creature", func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			concealChar(t, &mobOf("#100").Character)
		}},
		{"a creature in the dark", func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			setLamp(t, u, r, 0, messaging.SightNone)
		}},
		{"a hidden foe in a fight", func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
			fightKit(t, u)
			concealChar(t, &mobOf("#100").Character)
		}},
	} {
		t.Run(sc.name, func(t *testing.T) {
			t.Cleanup(seedAllRegistries())
			user, room := getTestUserAndRoom(t)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			require.True(t, actions.HostileTo(mobOf("#100"), user), "premise: seen, the Skeleton is the tap's target")
			sc.setup(t, user, room)
			walked := 0
			buttons.Walk(interactCtx(user, room), func(v buttons.Visit) {
				if !isWalkedRoot(v.Root) || v.Root == buttons.RoleInteract {
					return
				}
				walked++
				if v.Item != nil {
					require.NotEqual(t, `#100`, v.Item.Ref, "%s: %s offers the unseen Skeleton", sc.name, v.Root)
					if v.Item.Opens {
						return
					}
				}
				if res := v.Press(false); res.OK {
					require.False(t, namesRef(res.Line, `#100`), "%s: %s runs %q", sc.name, v.Root, res.Line)
				}
			})
			require.Positive(t, walked, "premise: Attack is on the deck")
		})
	}
}

// Guard 5, B40 for Attack (drafter decision D3, reconciliation RC1): at
// shapes Attack's pick lists the figures Consider lists, a player and a
// creature alike, under the same "Figure #N" labels (Bobrick, @2, is Figure
// #1 and the Skeleton Figure #2, as Task 8's
// TestAttack_AShapeIsListedByItsShapeLabel pins them), so the deck does not
// tell which figure is a player; no label or aria names anyone.
func TestTouchGuard_AttackAtShapesDoesNotTellAPlayerFromACreature(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	calmMob(t, user, 100) // the tap opens the pick (a shape is never its target anyway, R1)
	setLamp(t, user, room, 30, messaging.SightShapes)
	lv, lines := openAttackLevel(t, user, room, 1, false)
	require.Contains(t, lines, "attack @2", "a player shape's line is the ref typing would send (K15)")
	require.Contains(t, lines, "attack #100")
	var labels []string
	for _, b := range lv.Items {
		labels = append(labels, b.Label)
		for _, name := range []string{"Skeleton", "Bobrick"} {
			require.NotContains(t, b.Label+" "+b.Aria, name, "a shape is named")
		}
	}
	var consider []string
	for _, it := range interactItems(t, user, room, "consider") {
		consider = append(consider, it.Label)
	}
	require.ElementsMatch(t, []string{"Figure #1", "Figure #2"}, labels, "the labels Task 8 pins")
	require.ElementsMatch(t, consider, labels, "Attack lists the figures Consider lists (B40)")
}

// K30: guards 1, 5 and 6 walk Attack's long level, never Top.Side. Each
// Side special attack presses or opens as that level's item for the same
// move, on every guard scene that carries one (the screen reader's, with a
// bow, carries fire), so Side stands under the same guards.
func TestTouchGuard_SideIsAttacksLongLevelInEveryScene(t *testing.T) {
	checked := 0
	for _, sc := range touchScenes {
		t.Run(sc.name, func(t *testing.T) {
			t.Cleanup(seedAllRegistries())
			user, room := getTestUserAndRoom(t)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			if sc.setup != nil {
				sc.setup(t, user, room)
			}
			n, _ := requireSideIsLongLevel(t, user, room)
			checked += n
		})
	}
	require.Positive(t, checked, "premise: a guard scene carries a special attack in Side")
}
