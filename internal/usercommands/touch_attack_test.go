package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// attackLevel is Attack's level on ctx: the tap's (long false) or the long
// press's, at path.
func attackLevel(t *testing.T, ctx *buttons.Context, long bool, path ...string) []buttons.Item {
	t.Helper()
	lf, ok := attackProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleAttack, Long: long, Path: path})
	require.True(t, ok, "the level at %v builds", path)
	return lf.Items
}

// attackKeys are a level's item keys in its order.
func attackKeys(t *testing.T, ctx *buttons.Context, long bool, path ...string) []string {
	t.Helper()
	keys := []string{}
	for _, it := range attackLevel(t, ctx, long, path...) {
		keys = append(keys, it.Key)
	}
	return keys
}

// byKey and byRef index a level's items by key and by bound ref.
func byKey(items []buttons.Item) map[string]buttons.Item {
	out := map[string]buttons.Item{}
	for _, it := range items {
		out[it.Key] = it
	}
	return out
}

func byRef(items []buttons.Item) map[string]buttons.Item {
	out := map[string]buttons.Item{}
	for _, it := range items {
		out[it.Ref] = it
	}
	return out
}

// makeHostile sets mob id to attack players on sight, as the Skeleton does.
func makeHostile(t *testing.T, id int, on bool) {
	t.Helper()
	m := mobs.GetInstance(id)
	require.NotNil(t, m)
	orig := m.AutoAggro
	m.AutoAggro = on
	t.Cleanup(func() { m.AutoAggro = orig })
}

// K13, D20: with exactly one creature here hostile to the player, a tap
// attacks it. The long press always opens the moves.
func TestAttack_OneHostileCreatureIsAttackedOnATap(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	require.True(t, actions.HostileTo(mobs.GetInstance(100), user), "premise: the Skeleton attacks on sight")
	face, ok := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, ok)
	require.Equal(t, "Attack", face.Label)
	require.False(t, face.Opens, "one hostile: the tap acts")
	require.True(t, face.Long)
	require.True(t, face.LongOpens)
	require.False(t, face.Dim)
	line, ok := attackProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "attack #100", line)
}

// K13: two hostile creatures open the pick, each named as look names it.
func TestAttack_TwoHostilesOpenThePick(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	addSkeleton(t, room, 101)
	makeHostile(t, 101, true)
	face, _ := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens)
	_, pressable := attackProvider{}.Line(interactCtx(user, room), false)
	require.False(t, pressable, "the tap opens, it runs nothing")
	pick := byKey(attackLevel(t, interactCtx(user, room), false))
	require.Equal(t, "attack #101", pick["#101"].Line)
	require.Equal(t, "Skeleton #2", pick["#101"].Label)
	require.Equal(t, "Attack Skeleton #2", pick["#101"].Aria)
	require.Equal(t, messaging.SightShapes, pick["#101"].Need, "attack's id form reaches a shape")
}

// K15, D20: a creature that is not hostile (a shopkeeper) is in the pick,
// after the hostile ones, and never the tap's target.
func TestAttack_AShopkeeperIsPickedButNeverTapped(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	shopkeeper(t, room, 102, "Ana")
	line, ok := attackProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "attack #100", line, "the tap still attacks the one hostile creature")
	require.Equal(t, []string{"#100", "#102"}, attackKeys(t, interactCtx(user, room), false))
}

// K15: hostile creatures lead the pick whatever the room's order.
func TestAttack_HostileCreaturesLeadThePick(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	makeHostile(t, 100, false)
	addSkeleton(t, room, 101)
	makeHostile(t, 101, true)
	require.Equal(t, []string{"#101", "#100"}, attackKeys(t, interactCtx(user, room), false))
	line, _ := attackProvider{}.Line(interactCtx(user, room), false)
	require.Equal(t, "attack #101", line)
}

// K15, S14, R1: at full sight a companion and a creature players may not
// attack are never listed; nor is a player (PvP stays typed). (Below full
// sight every figure is listed: TestAttack_AShapeIsListedByItsShapeLabel.)
func TestAttack_NeverListsACompanionAnImmuneCreatureOrAPlayer(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	skel := mobs.GetInstance(100)
	skel.Character.Charm(2, 10, "")
	t.Cleanup(func() { skel.Character.Charmed = nil })
	addSkeleton(t, room, 101)
	mobs.GetInstance(101).PlayerAttackImmune = true
	shopkeeper(t, room, 102, "Ana")
	require.Equal(t, []string{"#102"}, attackKeys(t, interactCtx(user, room), false))
}

// K13, owner ruling 2026-12-08 (Cast's rule for Attack): dim when nothing
// here can be attacked and no move under the long press is lit; the tap
// still presses and is refused as typed (P6). An armed fighter's moves are
// listed but each aims at a foe, so each is dim and the face stays dim.
func TestAttack_DimWithNothingToAttack(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	skel := mobs.GetInstance(100)
	skel.Character.Charm(2, 10, "")
	t.Cleanup(func() { skel.Character.Charmed = nil })
	dimFace := func(why string) {
		t.Helper()
		face, _ := attackProvider{}.Face(interactCtx(user, room))
		require.True(t, face.Dim, why)
		require.False(t, face.Opens)
		line, ok := attackProvider{}.Line(interactCtx(user, room), false)
		require.True(t, ok)
		require.Equal(t, "attack", line)
	}
	dimFace("Bobrick is here, and a player never counts")

	armedFighter(t, user)
	moves := attackLevel(t, interactCtx(user, room), true)
	require.NotEmpty(t, moves, "premise: the fighter's moves are listed")
	for _, it := range moves {
		require.True(t, it.Dim, "premise: %s has no one to aim at", it.Key)
	}
	dimFace("every move dim, no one to attack: dim")
}

// ownsMutation gives user the mutation id, put back at cleanup.
func ownsMutation(t *testing.T, user *users.UserRecord, id string) {
	t.Helper()
	c := user.Character
	prev := c.Mutations
	t.Cleanup(func() { c.Mutations = prev })
	c.Mutations = map[string]int{id: 1}
}

// Owner ruling 2026-12-08 ("yes, same fix for Attack. Obviously only moves
// the character actually has"): out of a fight with no one to attack, a
// player owning Venom coat with the special-move timer free can use a move
// under Attack, so the face is lit and its tap opens the moves instead of
// running a bare attack. Venom coat's item is lit; Bash, with no one to aim
// at, is dim. With the timer running every move is dim, and so is the face.
func TestAttack_LitWhenAMoveUnderItCanBeUsed(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	skel := mobs.GetInstance(100)
	skel.Character.Charm(2, 10, "")
	t.Cleanup(func() { skel.Character.Charmed = nil })
	armedFighter(t, user)
	ownsMutation(t, user, "venom-coat")

	face, _ := attackProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Dim, "Venom coat can be used: lit")
	require.True(t, face.Opens, "the tap opens the moves")
	require.True(t, face.Long && face.LongOpens, "the long press opens them too")
	_, ok := attackProvider{}.Line(interactCtx(user, room), false)
	require.False(t, ok, "the tap runs no bare attack")
	tap := byKey(attackLevel(t, interactCtx(user, room), false))
	require.Equal(t, attackKeys(t, interactCtx(user, room), true), attackKeys(t, interactCtx(user, room), false),
		"the tap's level is the moves level")
	require.False(t, tap["venom-coat"].Dim, "Venom coat lit")
	require.Equal(t, "venom-coat", tap["venom-coat"].Line)
	require.True(t, tap["bash"].Dim, "Bash has no one to aim at: dim")

	orig := user.Character.Cooldowns
	user.Character.Cooldowns = characters.Cooldowns{actions.SpecialMoveCooldownTag: 2}
	t.Cleanup(func() { user.Character.Cooldowns = orig })
	face, _ = attackProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Dim, "the timer running: every move dim, the face dim")
	require.False(t, face.Opens, "the tap is the bare attack again")
	line, ok := attackProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "attack", line)
}

// Only moves the character has: without the mutation no Venom coat is
// listed, and with no one to attack the face is dim.
func TestAttack_DimWithoutTheMutation(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	skel := mobs.GetInstance(100)
	skel.Character.Charm(2, 10, "")
	t.Cleanup(func() { skel.Character.Charmed = nil })
	armedFighter(t, user)
	ownsMutation(t, user, "winged-flight")
	require.NotContains(t, attackKeys(t, interactCtx(user, room), true), "venom-coat")
	face, _ := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Dim)
	require.False(t, face.Opens)
}

// K13: a long press needs a level to open. seedAllRegistries' human has no
// body parts, so out of a fight and not acting it can do no move: the long
// level lists nothing, and the face offers no long press. An armed fighter
// has moves, so its face does.
func TestAttack_NoLongPressWhenTheMovesLevelListsNothing(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	_, listed := attackProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleAttack, Long: true})
	require.False(t, listed, "premise: the moves level lists nothing")
	face, ok := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, ok)
	require.Equal(t, "Attack", face.Label)
	require.False(t, face.Long)
	require.False(t, face.LongOpens)
	armedFighter(t, user)
	face, ok = attackProvider{}.Face(interactCtx(user, room))
	require.True(t, ok)
	require.True(t, face.Long)
	require.True(t, face.LongOpens)
}

// K13: the long level lists the moves this character can do in
// Touch.CombatMoveOrder's order, then the moves the order leaves out; Cancel
// only while acting (Break off was removed, O16); the moves dim while the
// timer runs.
func TestAttack_TheLongLevelListsTheMovesThenCancel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, "grapple", "kick", "bash", "trip")
	require.Equal(t, []string{"grapple", "kick", "bash", "trip"}, attackKeys(t, interactCtx(user, room), true))
	fight(t, user)
	require.Equal(t, []string{"grapple", "kick", "bash", "trip"}, attackKeys(t, interactCtx(user, room), true),
		"a fight adds nothing to the level (O16)")
	castSpell(t, user)
	require.Equal(t, []string{"grapple", "kick", "bash", "trip", "cancel"}, attackKeys(t, interactCtx(user, room), true))
	orig := user.Character.Cooldowns
	user.Character.Cooldowns = characters.Cooldowns{actions.SpecialMoveCooldownTag: 2}
	t.Cleanup(func() { user.Character.Cooldowns = orig })
	lvl := byKey(attackLevel(t, interactCtx(user, room), true))
	require.True(t, lvl["kick"].Dim)
	require.False(t, lvl["cancel"].Dim)

	moveOrder(t, "kick")
	keys := attackKeys(t, interactCtx(user, room), true)
	require.Equal(t, "kick", keys[0])
	require.ElementsMatch(t, []string{"kick", "bash", "trip", "grapple", "cancel"}, keys,
		"a move the order leaves out still lists")
}

// K13, S6: out of a fight an aimed move opens a pick of what it may be aimed
// at; in a fight it runs bare and keeps the target.
func TestAttack_AMoveOutOfAFightPicksItsTarget(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, testMoveOrder...)
	bash := byKey(attackLevel(t, interactCtx(user, room), true))["bash"]
	require.True(t, bash.Opens)
	require.Equal(t, "bash", bash.Sub)
	pick := byKey(attackLevel(t, interactCtx(user, room), true, "bash"))
	require.Equal(t, "bash #100", pick["#100"].Line)
	fight(t, user)
	bash = byKey(attackLevel(t, interactCtx(user, room), true))["bash"]
	require.False(t, bash.Opens)
	require.Equal(t, "bash", bash.Line)
}

// Owner report 2026-12-07 under the 12-05 ruling (a button greys out
// whenever its tap would be refused for a wait, a spell with no legal target
// here greys out): out of a fight, a move aimed at a figure is dim when
// nothing here is listed at its sight, on Attack's moves level and on its
// move cell alike; the dim tap still presses bare and is refused as typed
// (P6). A move that aims at nothing (venom-coat) never dims for it; one
// creature here lifts it; in a fight it never dims for it.
func TestAttack_AMoveWithNobodyToAimAtIsDim(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, testMoveOrder...)
	cell := moveProvider{slot: 0}
	first, ok := cell.move(interactCtx(user, room))
	require.True(t, ok, "premise: the first move cell holds a move")
	require.NotNil(t, moveRule(first), "premise: %s aims at a figure", first.Verb)
	require.True(t, actions.SpecialMoveReady(user.Character), "premise: the special-move timer is not running")

	requireMoveDim := func(t *testing.T, want bool, why string) {
		t.Helper()
		ctx := interactCtx(user, room)
		face, ok := cell.Face(ctx)
		require.True(t, ok)
		require.Equal(t, want, face.Dim, "the %s cell: %s", first.Verb, why)
		require.Equal(t, want, byKey(attackLevel(t, interactCtx(user, room), true))[first.Verb].Dim,
			"the moves level's %s: %s", first.Verb, why)
	}

	hideHere(t, room, `#100`, `@2`)
	s := attackScanOf(interactCtx(user, room))
	require.False(t, s.combat, "premise: out of a fight")
	require.Zero(t, s.countOf(moveRule(first).key()), "premise: nobody here to aim at")
	requireMoveDim(t, true, "nobody to aim at")
	line, ok := cell.Line(interactCtx(user, room), false)
	require.True(t, ok, "a dim cell still presses (P6)")
	require.Equal(t, first.Verb, line, "bare, refused as typed")

	venom, ok := actions.PlayerMoveFor(`venom-coat`)
	require.True(t, ok)
	require.Nil(t, moveRule(venom), "premise: venom-coat aims at nothing")
	require.False(t, s.moveItem(venom, false).Dim, "a move that aims at nothing never dims for want of a target")

	addCalmSkeleton(t, user, room, 101)
	requireMoveDim(t, false, "one creature here to aim at")

	// Pitch dark lists no figure, so the move dims as an area spell does
	// there (12-05); its tap still sends.
	t.Run(`pitch dark`, func(t *testing.T) {
		setLamp(t, user, room, 0, messaging.SightNone)
		requireMoveDim(t, true, "nobody seen in the dark")
	})

	hideHere(t, room, `#101`)
	requireMoveDim(t, true, "premise: alone again")
	fight(t, user)
	requireMoveDim(t, false, "in a fight it runs bare at the foe, listed here or not")
}

// The dim follows each move's own list (aimNeed, Attack's list rules): out
// of a fight, with the Skeleton the only figure here, fire (an aimed shot,
// full sight) is dim while it is seen only as a shape and bash (a melee
// move, a shape is enough) is lit; at full sight fire is lit too. A charmed
// companion at full sight is never on Attack's list, so as the only figure
// it leaves bash dim. Each is held on the move cell and the moves level.
func TestAttack_AMovesDimFollowsItsOwnSight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	holdLoadedBow(t, user)
	moveOrder(t, testMoveOrder...)
	hideHere(t, room, `@2`)

	requireDim := func(t *testing.T, verb string, want bool, why string) {
		t.Helper()
		ctx := interactCtx(user, room)
		cells := 0
		for slot := range moveCellNames {
			cell := moveProvider{slot: slot}
			if m, ok := cell.move(ctx); ok && m.Verb == verb {
				face, _ := cell.Face(ctx)
				require.Equal(t, want, face.Dim, "the %s cell: %s", verb, why)
				cells++
			}
		}
		require.Equal(t, 1, cells, "premise: %s has a move cell", verb)
		it, ok := byKey(attackLevel(t, interactCtx(user, room), true))[verb]
		require.True(t, ok, "premise: the moves level lists %s", verb)
		require.Equal(t, want, it.Dim, "the moves level's %s: %s", verb, why)
	}

	t.Run(`a shape`, func(t *testing.T) {
		setLamp(t, user, room, 30, messaging.SightShapes)
		requireDim(t, `fire`, true, "a shape is no aimed shot's target")
		requireDim(t, `bash`, false, "a melee move reaches a shape")
	})
	requireDim(t, `fire`, false, "the Skeleton at full sight")

	t.Run(`a companion`, func(t *testing.T) {
		skel := mobs.GetInstance(100)
		skel.Character.Charm(user.UserId, 10, "")
		t.Cleanup(func() { skel.Character.Charmed = nil })
		requireDim(t, `bash`, true, "a companion is never aimed at")
	})
}

// K8, S7: in a fight fire names the combat target and is bound to it at full
// sight.
func TestAttack_FireInAFightNamesTheTarget(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	holdLoadedBow(t, user)
	moveOrder(t, testMoveOrder...)
	fight(t, user)
	fire := byKey(attackLevel(t, interactCtx(user, room), true))["fire"]
	require.Equal(t, "fire #100", fire.Line)
	require.Equal(t, "#100", fire.Ref)
	require.Equal(t, messaging.SightFull, fire.Need)
}

// K8, S8: throw opens a pick of the throwables carried, each line naming its
// item and bound to it while carried.
func TestAttack_ThrowPicksAThrowable(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	flask := throwableFlask(t, user)
	ctx := interactCtx(user, room)
	throw := byKey(attackLevel(t, ctx, true))["throw"]
	require.True(t, throw.Opens)
	require.Equal(t, "throw", throw.Sub)
	it := byKey(attackLevel(t, ctx, true, "throw"))[flask.ShorthandId()]
	require.Equal(t, "throw "+flask.ShorthandId(), it.Line)
	require.NotNil(t, it.Holds)
	require.True(t, it.Holds(ctx))
	user.Character.RemoveItem(flask)
	require.False(t, it.Holds(ctx.Fresh()), "no longer carried: stale")
}

// K13, P26: in a fight with one foe the tap opens the moves; with several it
// opens the pick, which switches targets.
func TestAttack_InAFightOneFoeOpensTheMovesAndSeveralThePick(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user) // a body with a move, as every playable species has (O24)
	fight(t, user)
	face, _ := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens)
	require.Contains(t, attackKeys(t, interactCtx(user, room), false), "kick", "one foe: the moves")
	addSkeleton(t, room, 101)
	makeHostile(t, 101, true)
	pick := byKey(attackLevel(t, interactCtx(user, room), false))
	require.Equal(t, "target #101", pick["#101"].Line)
	require.Equal(t, "target #100", pick["#100"].Line)
}

// Plan 3c K15 and plan 3a-2 B40: below full sight every figure is listed
// by its shape label, in VisibleLabels' one numbering, a player too (Bobrick
// is Figure #1, the Skeleton Figure #2, Ana Figure #3), each line the ref
// typing would send and bound at shapes; Task 10's
// TestTouchGuard_AttackAtShapesDoesNotTellAPlayerFromACreature holds the
// same labels against Consider's. A shape is never the tap's target, though
// the Skeleton is hostile: the tap opens the pick.
func TestAttack_AShapeIsListedByItsShapeLabel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	shopkeeper(t, room, 102, "Ana")
	setLamp(t, user, room, 30, messaging.SightShapes)
	pick := byRef(attackLevel(t, interactCtx(user, room), false))
	require.Len(t, pick, 3)
	require.Equal(t, "Figure #1", pick["@2"].Label, "a player is listed at shapes, as Consider lists one (B40)")
	require.Equal(t, "attack @2", pick["@2"].Line)
	require.Equal(t, "Figure #2", pick["#100"].Label)
	require.Equal(t, "attack #100", pick["#100"].Line)
	require.Equal(t, "Figure #3", pick["#102"].Label)
	for ref, it := range pick {
		require.Equal(t, messaging.SightShapes, it.Need, ref)
		require.Equal(t, "Attack "+it.Label, it.Aria, "%s: the aria names no one", ref)
	}
	face, _ := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens, "a shape is never the tap's target")
	_, acts := attackProvider{}.Line(interactCtx(user, room), false)
	require.False(t, acts)
}

// D30, T13: a screen reader has no long press, so Attack has no corner
// mark, its tap opens, and its tap level ends with the "Special attacks"
// item (O7; path step moves), which opens the long level. Task 10's screen
// reader scene walks the same path.
func TestAttack_AScreenReaderReachesTheMovesByTap(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, testMoveOrder...)
	ctx := interactCtx(user, room)
	ctx.ScreenReader = true
	face, _ := attackProvider{}.Face(ctx)
	require.False(t, face.Long)
	require.False(t, face.LongOpens)
	require.True(t, face.Opens)
	_, acts := attackProvider{}.Line(ctx, false)
	require.False(t, acts, "the tap opens, even with one hostile creature")
	keys := attackKeys(t, ctx, false)
	require.Equal(t, []string{"#100", "moves"}, keys)
	moves := byKey(attackLevel(t, ctx, false))["moves"]
	require.Equal(t, "Special attacks", moves.Label, "the player's words (O7)")
	require.Equal(t, "Special attacks", moves.Aria)
	require.True(t, moves.Opens)
	require.Contains(t, attackKeys(t, ctx, false, "moves"), "kick")
	require.Equal(t, "bash #100", byKey(attackLevel(t, ctx, false, "moves", "bash"))["#100"].Line)
}

// O3, K29, K30: out of a fight the four move cells ride in Top.Side, and
// each presses or opens as Attack's long level offers the same move; in a
// fight Side is nil and the cells are on the grid.
func TestAttack_ASideSpecialAttackIsTheLongLevelsMove(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, testMoveOrder...)
	require.Len(t, buttons.BuildTop(interactCtx(user, room)).Side, 4, "the four a fight would settle")
	checked, opened := requireSideIsLongLevel(t, user, room)
	require.Equal(t, 4, checked)
	require.Positive(t, opened, "premise: a melee move opens its pick at #100")
	fight(t, user)
	require.Nil(t, buttons.BuildTop(interactCtx(user, room)).Side, "in a fight the moves are on the grid")
}

// requireSideIsLongLevel holds each Top.Side button to the item Attack's
// long level offers for the same move (K30): drawn plain, it presses to the
// same line or opens the same items. It returns how many Side buttons it
// checked and how many of them opened. Task 10's guard runs it on every
// guard scene, since buttons.Walk never visits Side.
func requireSideIsLongLevel(t *testing.T, user *users.UserRecord, room *rooms.Room) (checked, opened int) {
	t.Helper()
	side := buttons.BuildTop(interactCtx(user, room)).Side
	if len(side) == 0 {
		return 0, 0
	}
	long := map[string]buttons.Item{}
	for _, it := range attackLevel(t, interactCtx(user, room), true) {
		long[it.Label] = it
	}
	for i, b := range side {
		checked++
		it, ok := long[b.Aria]
		require.True(t, ok, "%s is on Attack's long level", b.Aria)
		require.Equal(t, it.Opens, b.Opens, "%s opens as the long level's does", b.Aria)
		require.True(t, b.Plain)
		if !it.Opens {
			require.Equal(t, buttons.PressResult{Line: it.Line, OK: true}, buttons.Press(interactCtx(user, room), b.Id, false))
			continue
		}
		opened++
		want := attackLevel(t, interactCtx(user, room), true, it.Key)
		got := buttons.Open(interactCtx(user, room), b.Id, i+1, false)
		require.False(t, got.Reset, "%s opens", b.Aria)
		require.Len(t, got.Level.Items, len(want))
		for j := range want {
			require.Equal(t, want[j].Label, got.Level.Items[j].Label)
		}
	}
	return checked, opened
}

// K30: Attack's face and the move cells read one scan a build.
func TestAttack_OneScanABuild(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, testMoveOrder...)
	ctx := interactCtx(user, room)
	_, _ = attackProvider{}.Face(ctx)
	s := attackScanOf(ctx)
	_, _ = moveProvider{slot: 0}.Face(ctx)
	require.Same(t, s, attackScanOf(ctx), "the move cells read Attack's scan")
	require.NotSame(t, s, attackScanOf(ctx.Fresh()), "a press reads the room as it is")
}

// O24 (owner, 2026-12-04): with Break off gone (O16), the moves level in a
// fight is never empty because every playable species has a special attack
// its body can always do. On the shipped species, a Human with no gear and
// nothing carried, in a fight, gets Trip, Kick and Grapple, in
// CombatMoveOrder's order. The guard
// internal/guards/playable_species_moves_guard_test.go holds every playable
// species.
func TestAttack_AHumanInAFightAlwaysHasMoves(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	useDogmudTemplates(t) // the shipped world's data path
	species.LoadForTest(t)
	human, found := species.FindSpecies("human")
	require.True(t, found, "the shipped Human loads")

	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	origSpecies, origGear, origItems := user.Character.SpeciesId, user.Character.Equipment, user.Character.Items
	t.Cleanup(func() {
		user.Character.SpeciesId, user.Character.Equipment, user.Character.Items = origSpecies, origGear, origItems
	})
	user.Character.SpeciesId = human.SpeciesId
	user.Character.Equipment = characters.Worn{}
	user.Character.Items = nil
	fight(t, user)

	want := []string{}
	for _, m := range orderedMoves() {
		if m.Verb == "trip" || m.Verb == "kick" || m.Verb == "grapple" {
			want = append(want, m.Verb)
		}
	}
	require.Len(t, want, 3, "premise: trip, kick and grapple are player moves")
	lf, ok := attackScanOf(interactCtx(user, room)).movesLevel()
	require.True(t, ok, "a Human in a fight has a moves level")
	got := []string{}
	for _, it := range lf.Items {
		got = append(got, it.Key)
	}
	require.Equal(t, want, got, "a gearless Human's moves, in CombatMoveOrder's order")
}
