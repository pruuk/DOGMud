package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// silencedRhetoricConditionId is a test condition that silences.
const silencedRhetoricConditionId = 9503

// rhetoricConditions seeds the shout records (rally 80, warcry 79) and a
// silencing condition, and gives user a fresh condition set, put back at
// cleanup.
func rhetoricConditions(t *testing.T, user *users.UserRecord) {
	t.Helper()
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		silencedRhetoricConditionId: {ConditionId: silencedRhetoricConditionId, Name: "Test Silenced", Flags: []conditions.Flag{conditions.Silenced}},
	}))
	t.Cleanup(conditions.SeedConditionRecordsForTest())
	c := user.Character
	orig := c.Conditions
	c.Conditions = conditions.New()
	t.Cleanup(func() { c.Conditions = orig })
}

// putOn gives user condition id, held until the test clears it.
func putOn(t *testing.T, user *users.UserRecord, id int) {
	t.Helper()
	require.NoError(t, user.Character.AddCondition(id, true))
	require.True(t, user.Character.HasCondition(id), "premise: condition %d on", id)
}

// noRhetoric leaves user no Rhetoric move: both shouts already on, and
// silenced (so no taunt), put back at cleanup.
func noRhetoric(t *testing.T, user *users.UserRecord) {
	t.Helper()
	rhetoricConditions(t, user)
	putOn(t, user, conditions.ConditionIdRally)
	putOn(t, user, conditions.ConditionIdWarcry)
	putOn(t, user, silencedRhetoricConditionId)
}

// rhetoricItemsIn are the Rhetoric level's items by key (the long press's
// schools > Rhetoric).
func rhetoricItemsIn(t *testing.T, user *users.UserRecord, room *rooms.Room) map[string]buttons.Item {
	t.Helper()
	return byKey(castLevel(t, interactCtx(user, room), true, "rhetoric"))
}

// E1, M1, M2: the schools level ends with Rhetoric, a short word over its
// glyph with the full name for a screen reader, opening the moves.
func TestCast_RhetoricClosesTheSchools(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user, "conviction-spike")
	rhetoricConditions(t, user)
	schools := castLevel(t, interactCtx(user, room), true)
	require.Equal(t, []string{"elemental", "rhetoric"}, keysIn(schools))
	rh := byKey(schools)["rhetoric"]
	require.Equal(t, "Rhetor", rh.Label)
	require.Equal(t, "Rhetoric", rh.Aria)
	require.Equal(t, "art:schools/rhetoric", rh.Icon)
	require.True(t, rh.Opens)
	require.Equal(t, "rhetoric", rh.Sub)
}

// M1: with no spell a Rhetoric move still lights Cast, and its schools are
// Rhetoric alone; with no spell and every Rhetoric move greyed (both shouts
// already on, silenced) Cast is dim and still opens Rhetoric (owner ruling
// 2026-12-05, "Grey while active").
func TestCast_ARhetoricMoveLightsCastWithNoSpell(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user)
	rhetoricConditions(t, user)
	face, _ := castProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Dim)
	require.True(t, face.Opens)
	require.Equal(t, []string{"rhetoric"}, keysIn(castLevel(t, interactCtx(user, room), false)), "the tap opens the schools")

	putOn(t, user, conditions.ConditionIdRally)
	putOn(t, user, conditions.ConditionIdWarcry)
	face, _ = castProvider{}.Face(interactCtx(user, room))
	require.False(t, face.Dim, "both shouts on: Taunt is still lit")
	putOn(t, user, silencedRhetoricConditionId)
	face, _ = castProvider{}.Face(interactCtx(user, room))
	require.Equal(t, buttons.Face{Label: "Cast", Dim: true, Opens: true}, face)
}

// M4, M15: out of a fight the Rhetoric level lists Taunt, Rally and Warcry,
// each its command's word over its glyph. Rally and Warcry run bare; with
// no hostile creature here Taunt's tap opens Attack's pick, aimed by taunt.
func TestCast_TheRhetoricLevelOutOfAFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user)
	rhetoricConditions(t, user)
	makeHostile(t, 100, false)
	level := castLevel(t, interactCtx(user, room), true, "rhetoric")
	require.Equal(t, []string{"taunt", "rally", "warcry"}, keysIn(level))
	got := byKey(level)
	for verb, label := range map[string]string{"rally": "Rally", "warcry": "Warcry"} {
		it := got[verb]
		require.Equal(t, label, it.Label)
		require.Equal(t, "art:rhetoric/"+verb, it.Icon)
		require.Equal(t, verb, it.Line, "%s runs bare", verb)
		require.False(t, it.Opens)
		require.Equal(t, "", it.LongSub, "%s has no target level", verb)
		require.False(t, it.Dim)
		require.True(t, it.Holds(interactCtx(user, room)))
	}
	taunt := got["taunt"]
	require.Equal(t, "Taunt", taunt.Label)
	require.Equal(t, "art:rhetoric/taunt", taunt.Icon)
	require.True(t, taunt.Opens, "no hostile creature: the tap opens the pick (Attack's rule)")
	require.Equal(t, "taunt", taunt.Sub)
	targets := castLevel(t, interactCtx(user, room), true, "rhetoric", "taunt")
	require.Equal(t, "taunt #100", byRef(targets)["#100"].Line)
	require.Equal(t, messaging.SightShapes, byRef(targets)["#100"].Need)
}

// M15: out of a fight with one hostile creature Taunt's tap taunts it; its
// long press opens Attack's pick once that lists anyone else.
func TestCast_TauntOutOfAFightFollowsAttacksTapRule(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user)
	rhetoricConditions(t, user)
	makeHostile(t, 100, true)
	taunt := rhetoricItemsIn(t, user, room)["taunt"]
	require.Equal(t, "taunt #100", taunt.Line)
	require.Equal(t, "#100", taunt.Ref)
	require.False(t, taunt.Opens)
	require.Equal(t, "", taunt.LongSub, "the pick would hold only the creature the tap taunts")

	addSkeleton(t, room, 101)
	taunt = rhetoricItemsIn(t, user, room)["taunt"]
	require.Equal(t, "taunt #100", taunt.Line, "still the one hostile creature")
	require.Equal(t, "taunt", taunt.LongSub, "a calm skeleton too: the pick offers more")
	require.Equal(t, []string{"#100", "#101"}, keysIn(castLevel(t, interactCtx(user, room), true, "rhetoric", "taunt")))
}

// M15: in a fight Taunt runs bare (it keeps the foe) and opens nothing.
func TestCast_TauntInAFightRunsBare(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user)
	rhetoricConditions(t, user)
	fight(t, user)
	taunt := rhetoricItemsIn(t, user, room)["taunt"]
	require.Equal(t, "taunt", taunt.Line)
	require.Equal(t, "", taunt.Ref)
	require.False(t, taunt.Opens)
	require.Equal(t, "", taunt.LongSub)
	_, opens := castProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleCast, Long: true,
		Path: []string{"rhetoric", "taunt"}})
	require.False(t, opens, "in a fight Taunt has no target level")
}

// The game's gates: Rally and Warcry stay listed and grey while their own
// condition is on, a press running the command for the game's refusal
// (owner ruling 2026-12-05, "Grey while active"); Taunt is hidden while
// silenced, and out of a fight while Attack's pick is empty; a hidden
// move's press is stale. All three dim while the special-move cooldown
// runs.
func TestCast_RhetoricFollowsTheGamesGates(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	knowsShippedSpells(t, user)
	rhetoricConditions(t, user)
	before := rhetoricItemsIn(t, user, room)

	putOn(t, user, conditions.ConditionIdRally)
	now := rhetoricItemsIn(t, user, room)
	require.Equal(t, []string{"taunt", "rally", "warcry"}, keysIn(castLevel(t, interactCtx(user, room), true, "rhetoric")), "rallied: Rally stays put")
	require.True(t, now["rally"].Dim, "rallied: Rally greys")
	require.False(t, now["warcry"].Dim)
	require.Equal(t, "rally", now["rally"].Line, "the grey item still presses (P6)")
	require.True(t, before["rally"].Holds(interactCtx(user, room)), "rallied: the press is not stale")
	events.DrainQueuedMessagesForTest(user.UserId)
	_, err := Rally("", user, room, 0)
	require.NoError(t, err)
	require.Contains(t, refusalRaw(user.UserId), "You're already rallied. Save it for when it matters.")
	putOn(t, user, conditions.ConditionIdWarcry)
	now = rhetoricItemsIn(t, user, room)
	require.True(t, now["warcry"].Dim, "a war cry on: Warcry greys")
	require.True(t, before["warcry"].Holds(interactCtx(user, room)))
	events.DrainQueuedMessagesForTest(user.UserId)
	_, err = Warcry("", user, room, 0)
	require.NoError(t, err)
	require.Contains(t, refusalRaw(user.UserId), "Your warcry still echoes. You can't shout it louder.")

	skel := mobs.GetInstance(100)
	skel.Character.Charm(2, 10, "")
	t.Cleanup(func() { skel.Character.Charmed = nil })
	require.Zero(t, attackScanOf(interactCtx(user, room)).countOf(foeKey), "premise: Attack's pick is empty")
	require.Equal(t, []string{"rally", "warcry"}, keysIn(castLevel(t, interactCtx(user, room), true, "rhetoric")),
		"nobody to taunt out of a fight: the greyed shouts stay")
	require.True(t, castFace(t, user, room).Dim, "every move greyed: Cast is dim")
	skel.Character.Charmed = nil

	putOn(t, user, silencedRhetoricConditionId)
	require.False(t, actions.MoveAvailable(actions.NewUserActorInRoom(user, room), "taunt"), "premise: silenced")
	require.False(t, before["taunt"].Holds(interactCtx(user, room)), "silenced: the press is stale")

	user.Character.Conditions = conditions.New()
	user.Character.Cooldowns = characters.Cooldowns{actions.SpecialMoveCooldownTag: 3}
	for verb, it := range rhetoricItemsIn(t, user, room) {
		require.True(t, it.Dim, "%s dims while the special-move cooldown runs", verb)
	}
}
