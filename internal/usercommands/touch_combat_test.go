package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// testMoveOrder is K6's shipped Touch.CombatMoveOrder. Each test sets it
// itself: a test binary reads the Go defaults, never config.yaml
// (dogmud-writing-tests).
var testMoveOrder = []string{"fire", "bash", "trip", "kick", "grapple", "pounce", "maul", "rake", "gore",
	"throttle", "drain", "venom-coat", "cocoon"}

// testBeastSpecies is armedFighter's wolf: legs and no hands or arms, with
// maul and rake among its beast moves.
const testBeastSpecies = 9301

// sidewaysTestDeck is the phone held sideways (5 by 3, Menu reserved), as
// internal/buttons' own fixture reports it (fixture_test.go:30).
var sidewaysTestDeck = connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{14}, Touch: true}

// moveCellNames are the four move cells in slot order.
var moveCellNames = []string{buttons.CellMove1, buttons.CellMove2, buttons.CellMove3, buttons.CellMove4}

// combatCellNames are every combat cell, Flee first (K1).
var combatCellNames = []string{buttons.CellFlee, buttons.CellMove1, buttons.CellMove2, buttons.CellMove3, buttons.CellMove4,
	buttons.CellContext1, buttons.CellContext2, buttons.CellContext3}

// moveOrder sets Touch.CombatMoveOrder to verbs for the test.
func moveOrder(t *testing.T, verbs ...string) {
	t.Helper()
	cfg := configs.GetConfig()
	cfg.Touch.CombatMoveOrder = configs.ConfigSliceString(verbs)
	configs.SetConfigForTest(t, cfg)
}

// forgetDeck drops everything the deck holds for user now and at cleanup:
// ids, the open level and the fight record (buttons.Forget, K19).
func forgetDeck(t *testing.T, user *users.UserRecord) {
	t.Helper()
	buttons.Forget(user.UserId)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
}

// armedFighter gives the human species arms, legs and hands and puts a
// buckler on user's off hand, so MoveAvailable passes bash (a shield and
// arms), trip and kick (legs) and grapple (arms), and nothing else: no
// ranged weapon, no mutation, no throwable, no beast move. It also seeds
// testBeastSpecies. seedAllRegistries' human has no body parts at all.
func armedFighter(t *testing.T, user *users.UserRecord) {
	t.Helper()
	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{
		0: {SpeciesId: 0, Name: "Human", Size: species.Medium, Selectable: true, BodyParts: []string{"arms", "legs", "hands"}},
		testBeastSpecies: {SpeciesId: testBeastSpecies, Name: "Wolf", Size: species.Medium, BodyParts: []string{"legs"},
			BeastMoves: []string{"maul", "rake"}},
	}))
	buckler := items.Item{ItemId: 90010, Spec: &items.ItemSpec{ItemId: 90010, Name: "buckler", Type: items.Offhand,
		Subtype: items.Wearable}}
	buckler.Validate()
	orig := user.Character.Equipment.Offhand
	user.Character.Equipment.Offhand = buckler
	t.Cleanup(func() { user.Character.Equipment.Offhand = orig })
	require.True(t, user.Character.HasShield(), "premise: the buckler counts as a shield")
}

// holdLoadedBow puts shoot_test.go's loaded longbow in user's hand
// (equipBow, the package's one bow fixture), so MoveAvailable passes fire (a
// ranged weapon, loaded), and gives the old weapon back at cleanup.
func holdLoadedBow(t *testing.T, user *users.UserRecord) {
	t.Helper()
	orig := user.Character.Equipment.Weapon
	equipBow(user.Character, true)
	t.Cleanup(func() { user.Character.Equipment.Weapon = orig })
}

// throwableFlask carries a throwable for user (throw takes Subtype
// Throwable, items.ItemSpec.IsThrowable). Task 8's Attack tests use it too.
func throwableFlask(t *testing.T, user *users.UserRecord) items.Item {
	t.Helper()
	f := items.Item{ItemId: 90040, Spec: &items.ItemSpec{ItemId: 90040, Name: "Fire Flask", Type: items.Object,
		Subtype: items.Throwable}}
	f.Validate()
	carry(t, user, f)
	return f
}

// endFight ends user's fight as the game does when it is over: the combat
// phase goes idle.
func endFight(user *users.UserRecord) { user.Character.CombatPhase = combatphase.NewMachine() }

// topByCell builds user's top on deck and returns each button that sits in
// one of names' cells, by the cell's name (cells as buttons.CellIndex places
// them; a name the grid lacks is skipped).
func topByCell(t *testing.T, user *users.UserRecord, room *rooms.Room, deck connections.DeckReport, names ...string) map[string]buttons.Button {
	t.Helper()
	top := buttons.BuildTop(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck})
	out := map[string]buttons.Button{}
	for _, name := range names {
		idx, ok := buttons.CellIndex(deck, name)
		if !ok {
			continue
		}
		for _, b := range top.Top {
			if b.Cell == idx {
				out[name] = b
			}
		}
	}
	return out
}

// moveLabels are the move cells' labels in slot order, up to the first
// empty cell.
func moveLabels(top map[string]buttons.Button) []string {
	out := []string{}
	for _, c := range moveCellNames {
		b, ok := top[c]
		if !ok {
			break
		}
		out = append(out, b.Label)
	}
	return out
}

// moveLabel is the button word Task 2's table gives verb.
func moveLabel(t *testing.T, verb string) string {
	t.Helper()
	m, ok := actions.PlayerMoveFor(verb)
	require.True(t, ok, "%s is a player move", verb)
	return m.Label
}

// K6: in a fight the T gives way to Flee and the first four moves of the
// order the character can do; the four are settled in the fight record. A
// move aimed at the foe runs bare, so the game keeps the target (K8, S6).
func TestCombat_FleeAndTheFirstFourMovesTheCharacterCanDo(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, combatCellNames...)
	require.Equal(t, "Flee", top[buttons.CellFlee].Label)
	require.Equal(t, []string{moveLabel(t, "bash"), moveLabel(t, "trip"), moveLabel(t, "kick"), moveLabel(t, "grapple")},
		moveLabels(top), "no bow, so fire is passed over")
	f, ok := buttons.FightOf(user.UserId)
	require.True(t, ok, "the first build in the fight starts the record")
	require.Equal(t, []string{"bash", "trip", "kick", "grapple"}, f.Moves)
	for _, c := range moveCellNames {
		require.False(t, top[c].Dim, "%s: the special-move timer is free", c)
	}
	res := buttons.Press(interactCtx(user, room), top[buttons.CellMove1].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "bash", res.Line)
	res = buttons.Press(interactCtx(user, room), top[buttons.CellFlee].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "flee", res.Line)
}

// K6: a beast gets its beast moves in the order's place for them.
func TestCombat_ABeastGetsItsBeastMoves(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	user.Character.SpeciesId = testBeastSpecies
	t.Cleanup(func() { user.Character.SpeciesId = 0 })
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, []string{moveLabel(t, "trip"), moveLabel(t, "kick"), moveLabel(t, "maul"), moveLabel(t, "rake")},
		moveLabels(top), "no arms: no bash, no grapple; no pounce in its list")
}

// K6, D10: the moves are settled for the fight. Putting the buckler away
// mid-fight moves no cell and changes no id.
func TestCombat_MovesStayPutWhenGearChangesMidFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	fight(t, user)
	before := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, []string{moveLabel(t, "bash"), moveLabel(t, "trip"), moveLabel(t, "kick"), moveLabel(t, "grapple")},
		moveLabels(before), "premise: the buckler settles bash")
	user.Character.Equipment.Offhand = items.Item{}
	require.False(t, user.Character.HasShield(), "premise: no shield now")
	after := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, moveLabels(before), moveLabels(after))
	for _, c := range moveCellNames {
		require.Equal(t, before[c].Id, after[c].Id, "%s keeps its content, so its id", c)
	}
}

// K6, K19: the record ends with the fight, and the next fight settles its
// moves afresh. With three moves the fourth cell is empty.
func TestCombat_ANewFightSettlesAgain(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	fight(t, user)
	require.Len(t, moveLabels(topByCell(t, user, room, uprightDeck, moveCellNames...)), 4)
	user.Character.Equipment.Offhand = items.Item{}
	endFight(user)
	buttons.BuildTop(interactCtx(user, room))
	_, held := buttons.FightOf(user.UserId)
	require.False(t, held, "the first build out of the fight ends the record")
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, []string{moveLabel(t, "trip"), moveLabel(t, "kick"), moveLabel(t, "grapple")}, moveLabels(top),
		"no buckler in this fight, so no bash")
	_, filled := top[buttons.CellMove4]
	require.False(t, filled, "three moves: the fourth cell is empty")
}

// K8: throw is never a move cell, even first in the order with a throwable
// carried: it needs an item named, so it lives only in Attack's long level.
func TestCombat_ThrowIsNeverAMoveCell(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, append([]string{"throw"}, testMoveOrder...)...)
	armedFighter(t, user)
	throwableFlask(t, user)
	require.True(t, actions.MoveAvailable(actions.NewUserActorInRoom(user, room), "throw"),
		"premise: the flask makes throw available, so only the aim rule keeps it out")
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, []string{moveLabel(t, "bash"), moveLabel(t, "trip"), moveLabel(t, "kick"), moveLabel(t, "grapple")},
		moveLabels(top), "throw is passed over")
	for _, c := range moveCellNames {
		res := buttons.Press(interactCtx(user, room), top[c].Id, false)
		require.True(t, res.OK, c)
		require.NotEqual(t, "throw", res.Line, "%s must not run throw", c)
	}
}

// K6: a character with no move settles none, and keeps none for the fight
// (the record's empty list is a settled answer, not "not yet settled").
func TestCombat_NoMoveSettlesAsNone(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	fight(t, user)
	require.Empty(t, moveLabels(topByCell(t, user, room, uprightDeck, moveCellNames...)), "premise: no body parts, no gear")
	f, ok := buttons.FightOf(user.UserId)
	require.True(t, ok)
	require.NotNil(t, f.Moves, "settled as none")
	require.Empty(t, f.Moves)
	armedFighter(t, user)
	require.Empty(t, moveLabels(topByCell(t, user, room, uprightDeck, moveCellNames...)), "nothing is re-picked mid-fight")
}

// K7: all four move cells dim together while the special-move timer runs;
// a dim move still presses, and the game refuses it as typed (P6). Flee is
// never dim.
func TestCombat_AllFourMovesDimWhileTheTimerRuns(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	fight(t, user)
	orig := user.Character.Cooldowns
	user.Character.Cooldowns = characters.Cooldowns{actions.SpecialMoveCooldownTag: 2}
	t.Cleanup(func() { user.Character.Cooldowns = orig })
	top := topByCell(t, user, room, uprightDeck, combatCellNames...)
	for _, c := range moveCellNames {
		require.True(t, top[c].Dim, "%s dims while the timer runs", c)
	}
	require.False(t, top[buttons.CellFlee].Dim, "Flee is never dim")
	res := buttons.Press(interactCtx(user, room), top[buttons.CellMove2].Id, false)
	require.True(t, res.OK, "a dim move still presses")
	require.Equal(t, "trip", res.Line)
}

// K8, S7: fire never falls back to the combat target, so its cell's line
// names the target, read at the press; once the target has left, the press
// is stale.
func TestCombat_FireNamesTheTargetAndGoesStaleWhenItLeaves(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	holdLoadedBow(t, user)
	require.Equal(t, messaging.SightFull, messaging.ParticipantSight(user.Character, room), "premise: the square is lit")
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, []string{moveLabel(t, "fire"), moveLabel(t, "bash"), moveLabel(t, "trip"), moveLabel(t, "kick")}, moveLabels(top))
	fire := top[buttons.CellMove1].Id
	res := buttons.Press(interactCtx(user, room), fire, false)
	require.True(t, res.OK)
	require.Equal(t, "fire #100", res.Line)
	room.RemoveMob(100)
	require.False(t, buttons.Press(interactCtx(user, room), fire, false).OK, "the target left: stale")
}

// K8: an aimed shot needs full sight (shoot.go:74), so below it fire's press
// is stale; a melee move still runs bare, as typed it keeps the target.
func TestCombat_FireGoesStaleBelowFullSight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	holdLoadedBow(t, user)
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, moveCellNames...)
	setLamp(t, user, room, 30, messaging.SightShapes)
	require.False(t, buttons.Press(interactCtx(user, room), top[buttons.CellMove1].Id, false).OK, "fire at shapes: stale")
	res := buttons.Press(interactCtx(user, room), top[buttons.CellMove2].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "bash", res.Line)
}
