package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/state/position"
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

// O15, O21: in a fight the Flee cell shows what unblocks a flee. Knocked
// down it is Stand, which gets the player up; grappled, nothing a player
// types ends the hold, so it stays Flee, dim, and a tap runs flee, which
// says why. The cell keeps the Flee mark and Health slot 1 whatever it
// shows, and its id is keyed by what it shows, so a Stand tapped after the
// player got up some other way is stale.
func TestCombat_FleeCellShowsStandWhileDown(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	fightKit(t, user)
	t.Cleanup(func() { setCombatPositionParallel(user.Character, position.Standing) })
	ctx := func() *buttons.Context { return interactCtx(user, room) }
	fleeCell := func() buttons.Button {
		t.Helper()
		b, ok := topByCell(t, user, room, uprightDeck, buttons.CellFlee)[buttons.CellFlee]
		require.True(t, ok, "the Flee cell is filled in a fight")
		require.True(t, b.Flee, "the cell keeps the Flee mark (the Map tab finds it by it)")
		require.Equal(t, 1, b.Health, "the cell keeps Health slot 1")
		require.Equal(t, buttons.HomeFixed, b.Home, "a fixed cell, drawn like Flee")
		return b
	}

	setCombatPositionParallel(user.Character, position.Standing)
	standingFlee := fleeCell()
	require.Equal(t, "Flee", standingFlee.Label)
	require.False(t, standingFlee.Dim)

	setCombatPositionParallel(user.Character, position.Prone)
	stand := fleeCell()
	require.Equal(t, "Stand", stand.Label, "knocked down, the cell shows what unblocks the flee (O15)")
	require.Equal(t, "Stand up", stand.Aria)
	require.False(t, stand.Dim)
	require.NotEqual(t, standingFlee.Id, stand.Id, "a new face, a new id")
	res := buttons.Press(ctx(), stand.Id, false)
	require.True(t, res.OK)
	require.Equal(t, "stand", res.Line)

	setCombatPositionParallel(user.Character, position.Standing)
	again := fleeCell()
	require.Equal(t, "Flee", again.Label, "up again, Flee comes back")
	require.NotEqual(t, stand.Id, again.Id)
	require.False(t, buttons.Press(ctx(), stand.Id, false).OK, "a Stand tapped after the player got up is stale")

	for _, pos := range []position.State{position.Clinch, position.Mount} {
		setCombatPositionParallel(user.Character, pos)
		held := fleeCell()
		require.Equal(t, "Flee", held.Label, "%v: nothing a player types ends a grapple (O21)", pos)
		require.True(t, held.Dim, "%v: grappled, Flee is dim (O21)", pos)
		require.Equal(t, "Flee (you are grappled)", held.Aria, "%v: the aria says why", pos)
		require.Equal(t, again.Id, held.Id, "%v: the same face key keeps the standing Flee's id", pos)
		res := buttons.Press(ctx(), held.Id, false)
		require.True(t, res.OK, "%v: a dim button still presses", pos)
		require.Equal(t, "flee", res.Line)
		events.DrainQueuedMessagesForTest(user.UserId)
		_, err := Flee("", user, room, 0)
		require.NoError(t, err)
		require.Contains(t, sentTo(user), "You can't flee while grappled!", "%v: the tap answers with the grapple line", pos)
	}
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

// contextCellNames are the contextual cells in slot order.
var contextCellNames = []string{buttons.CellContext1, buttons.CellContext2, buttons.CellContext3}

// testMendingId is healingPotion's condition: a health tick with a
// positive percent, what K10 reads as healing.
const testMendingId = 9302

// slotLabels are the first n contextual cells' labels, "" for an empty one.
func slotLabels(top map[string]buttons.Button, n int) []string {
	out := make([]string, n)
	for i, c := range contextCellNames[:n] {
		out[i] = top[c].Label
	}
	return out
}

// castSpell starts a cast of Sparks for user, as cancel_spell_test.go does;
// its cleanup stops it.
func castSpell(t *testing.T, user *users.UserRecord) {
	t.Helper()
	if user.Character.Activity == nil {
		user.Character.Activity = activity.NewMachine()
	}
	require.NoError(t, user.Character.Activity.TransitionToCasting(
		activity.CastingData{SpellId: "sparks", ConvictionSpent: 3, FoldsNeeded: 4},
		state.TransitionReason{Trigger: activity.TriggerCastBegin}))
	t.Cleanup(func() { stopCasting(user) })
	require.True(t, user.Character.IsActing(), "premise: casting")
}

// stopCasting ends user's cast.
func stopCasting(user *users.UserRecord) {
	_ = user.Character.Activity.TransitionToFree(state.TransitionReason{Trigger: "test-cleanup"})
}

// foeHeldBy puts mob mobId in a fight aimed at ref.
func foeHeldBy(t *testing.T, mobId int, ref state.ActorRef) {
	t.Helper()
	m := mobs.GetInstance(mobId)
	require.NotNil(t, m)
	orig := m.Character.CombatPhase
	m.Character.CombatPhase = combatphase.NewMachine()
	require.NoError(t, m.Character.CombatPhase.TransitionToEngaging(combatphase.EngagingData{Target: ref}, state.TransitionReason{}))
	t.Cleanup(func() { m.Character.CombatPhase = orig })
}

// engageMob puts u in an engaged fight with mob mobId (EngagedTarget reads
// only the Engaged phase, so the round tick advances it).
func engageMob(t *testing.T, u *users.UserRecord, mobId int) {
	t.Helper()
	m := combatphase.NewMachine()
	require.NoError(t, m.TransitionToEngaging(combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: mobId}}, state.TransitionReason{}))
	m.OnRoundTick()
	u.Character.CombatPhase = m
	t.Cleanup(func() { u.Character.CombatPhase = combatphase.NewMachine() })
	require.Equal(t, mobId, u.Character.EngagedTarget().MobInstanceId, "premise: engaged")
}

// healingPotion is a drinkable potion named name whose condition ticks
// health back (K10, S22), not yet carried. It adds its condition to the
// registry seedAllRegistries built (conditions 100 and 101 and the shipped
// records) rather than replacing it: conditions has no add-one helper, and
// SeedConditionsForTest swaps the whole map, so the map is rebuilt from
// GetAllConditionIds and GetConditionSpec with the potion's condition added,
// and the cleanup puts the previous map back (seedAllRegistries' own, whose
// cleanup then runs on it as before).
func healingPotion(t *testing.T, name string) items.Item {
	t.Helper()
	specs := map[int]*conditions.ConditionSpec{}
	for _, id := range conditions.GetAllConditionIds() {
		specs[id] = conditions.GetConditionSpec(id)
	}
	require.NotNil(t, specs[101], "premise: seedAllRegistries' conditions are seeded")
	specs[testMendingId] = &conditions.ConditionSpec{ConditionId: testMendingId, Name: "Test Mending", RoundInterval: 1,
		TriggerCount: 3, TickPool: "health", TickPercent: 5}
	restore := conditions.SeedConditionsForTest(specs)
	t.Cleanup(func() {
		restore()
		if conditions.GetConditionSpec(101) == nil {
			t.Error("healingPotion's cleanup lost seedAllRegistries' conditions")
		}
	})
	require.NotNil(t, conditions.GetConditionSpec(101), "premise: seedAllRegistries' conditions are still there")
	p := items.Item{ItemId: 90030, Spec: &items.ItemSpec{ItemId: 90030, Name: name, Type: items.Potion,
		Subtype: items.Drinkable, ConditionIds: []int{testMendingId}}}
	p.Validate()
	require.True(t, actions.IsHealingPotion(p), "premise: K10 reads it as healing")
	return p
}

// K9: the slots fill in rank order, Cancel while casting, then Taunt while
// someone else holds the player's foe, then a healing potion. Sideways has
// three slots; upright two, so the potion is left out there.
func TestCombat_ContextualSlotsFillInRankOrder(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	foeHeldBy(t, 100, state.ActorRef{UserId: 2})
	carry(t, user, healingPotion(t, "Small Red Potion"))
	castSpell(t, user)
	side := topByCell(t, user, room, sidewaysTestDeck, combatCellNames...)
	require.Equal(t, []string{"Cancel", "Taunt", "Potion"}, slotLabels(side, 3))
	buttons.EndFight(user.UserId)
	up := topByCell(t, user, room, uprightDeck, combatCellNames...)
	require.Equal(t, []string{"Cancel", "Taunt"}, slotLabels(up, 2))
	res := buttons.Press(interactCtx(user, room), up[buttons.CellContext2].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "taunt", res.Line, "a bare taunt keeps the target (S6)")
}

// K9: a slot keeps its content while it still applies. When the foe turns on
// the player Taunt goes, and the potion stays in contextual 2 with its id.
func TestCombat_ASlotKeepsItsContent(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	foeHeldBy(t, 100, state.ActorRef{UserId: 2})
	carry(t, user, healingPotion(t, "Small Red Potion"))
	top := topByCell(t, user, room, uprightDeck, combatCellNames...)
	require.Equal(t, []string{"Taunt", "Potion"}, slotLabels(top, 2))
	potion := top[buttons.CellContext2].Id
	foeHeldBy(t, 100, state.ActorRef{UserId: user.UserId})
	top = topByCell(t, user, room, uprightDeck, combatCellNames...)
	require.Equal(t, []string{"", "Potion"}, slotLabels(top, 2), "the potion keeps its slot")
	require.Equal(t, potion, top[buttons.CellContext2].Id, "same content, same id")
}

// P27: once per fight, a higher-ranked candidate left out takes contextual 2.
// Casting brings Cancel in over the potion; when the cast ends the potion
// returns; a second cast in the same fight does not swap again.
func TestCombat_OneSwapAFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	foeHeldBy(t, 100, state.ActorRef{UserId: 2})
	carry(t, user, healingPotion(t, "Small Red Potion"))
	require.Equal(t, []string{"Taunt", "Potion"}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2))
	castSpell(t, user)
	require.Equal(t, []string{"Taunt", "Cancel"}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2),
		"Cancel outranks the potion and takes contextual 2")
	f, _ := buttons.FightOf(user.UserId)
	require.True(t, f.Swapped)
	stopCasting(user)
	require.Equal(t, []string{"Taunt", "Potion"}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2),
		"the cast ended: the potion comes back")
	castSpell(t, user)
	require.Equal(t, []string{"Taunt", "Potion"}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2),
		"the swap is spent for this fight")
}

// K9, R12, S20: Assist shows only with party auto-attack off, while a member
// here fights a foe the player is not fighting; its line names the member,
// and assist resolves that name back to them.
func TestCombat_AssistOnlyWithAutoAttackOff(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	bob := users.GetByUserId(2)
	p := parties.New(user.UserId)
	require.NotNil(t, p)
	require.True(t, p.InvitePlayer(bob.UserId))
	require.True(t, p.AcceptInvite(bob.UserId))
	addSkeleton(t, room, 101)
	fight(t, user)
	engageMob(t, bob, 101)
	require.Equal(t, []string{"", ""}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2),
		"auto-attack on (the default): no Assist")
	user.Character.SetSetting("autoattack", "off")
	t.Cleanup(func() { user.Character.SetSetting("autoattack", "") })
	top := topByCell(t, user, room, uprightDeck, combatCellNames...)
	require.Equal(t, []string{"Assist", ""}, slotLabels(top, 2))
	require.Equal(t, "Assist Bobrick", top[buttons.CellContext1].Aria)
	res := buttons.Press(interactCtx(user, room), top[buttons.CellContext1].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "assist Bobrick", res.Line)
	engageMob(t, bob, 100)
	require.Equal(t, []string{"", ""}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2),
		"Bobrick fights the player's own foe: nothing to assist")
}

// K10, S23: the potion slot offers the first healing potion in quaff's own
// order (the bandolier, then the backpack) and quaffs that one item; once it
// is gone the press is stale and the slot offers the next potion.
func TestCombat_ThePotionSlotQuaffsTheItemItShows(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	carry(t, user, healingPotion(t, "Small Red Potion"))
	belt := healingPotion(t, "Healing Salve")
	orig := user.Character.PotionItems
	user.Character.PotionItems = []items.Item{belt}
	t.Cleanup(func() { user.Character.PotionItems = orig })
	top := topByCell(t, user, room, uprightDeck, combatCellNames...)
	slot := top[buttons.CellContext1]
	require.Equal(t, "Potion", slot.Label)
	require.Equal(t, "Quaff Healing Salve", slot.Aria, "the bandolier first")
	res := buttons.Press(interactCtx(user, room), slot.Id, false)
	require.True(t, res.OK)
	require.Equal(t, "quaff "+belt.ShorthandId(), res.Line)
	user.Character.PotionItems = nil
	require.False(t, buttons.Press(interactCtx(user, room), slot.Id, false).OK, "that potion is gone: stale")
	next := topByCell(t, user, room, uprightDeck, combatCellNames...)[buttons.CellContext1]
	require.Equal(t, "Quaff Small Red Potion", next.Aria)
	require.NotEqual(t, slot.Id, next.Id, "new content, new id")
}

// K11: out of a fight, Cancel takes the other-exits cell while acting only
// when the room has no other exit, so nothing is hidden; the cell holds one
// button either way. In a fight the contextual Cancel stands in.
func TestCombat_CancelTakesTheOtherExitsCellOnlyWithNoOtherExit(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	idx, ok := buttons.CellIndex(uprightDeck, buttons.CellActing)
	require.True(t, ok)
	other, _ := buttons.CellIndex(uprightDeck, buttons.CellOtherExits)
	require.Equal(t, other, idx, "premise: one place")
	at := func() []buttons.Button {
		out := []buttons.Button{}
		for _, b := range buttons.BuildTop(interactCtx(user, room)).Top {
			if b.Cell == idx {
				out = append(out, b)
			}
		}
		return out
	}
	got := at()
	require.Len(t, got, 1)
	require.Equal(t, "Other exits", got[0].Label, "not acting")
	castSpell(t, user)
	got = at()
	require.Len(t, got, 1, "one button in the cell")
	require.Equal(t, "Cancel", got[0].Label, "only north leads out, and the T shows it")
	res := buttons.Press(interactCtx(user, room), got[0].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "cancel", res.Line)
	room.Exits["portal"] = exit.RoomExit{RoomId: 2}
	got = at()
	require.Len(t, got, 1)
	require.Equal(t, "Other exits", got[0].Label, "an other exit keeps its cell")
	require.False(t, got[0].Dim)
	delete(room.Exits, "portal")
	fight(t, user)
	buttons.BuildTop(interactCtx(user, room))
	f, _ := buttons.FightOf(user.UserId)
	require.Equal(t, "cancel", f.Context[0], "in a fight the contextual Cancel ranks first")
}
