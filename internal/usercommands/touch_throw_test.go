package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// throwButton is Attack's Throw as the moves level shows it.
func throwButton(t *testing.T, user *users.UserRecord, room *rooms.Room) buttons.Item {
	t.Helper()
	it, ok := byKey(attackLevel(t, interactCtx(user, room), true))["throw"]
	require.True(t, ok, "premise: a flask is carried, so Throw is listed")
	return it
}

// Owner ruling 2026-12-09: Throw is lit only with someone to hit. Out of a
// fight that is someone the player can make out, so it never gives away a
// hidden creature or one in the dark.
func TestAttack_ThrowIsDimWithNobodyToHit(t *testing.T) {
	user, room := aimScene(t, aimFull)
	forgetDeck(t, user)
	throwableFlask(t, user)
	require.False(t, throwButton(t, user, room).Dim, "a creature in sight: lit")

	foe := mobs.GetInstance(100)
	hideForAmbushTest(t, &foe.Character)
	require.NotEmpty(t, stageThrowTargets(room), "premise: the throw would hit the hidden creature")
	require.True(t, throwButton(t, user, room).Dim, "a hidden creature is not given away")
	face, ok := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, ok)
	require.True(t, face.Dim, "nothing else to do, so Attack is dim too")
}

func TestAttack_ThrowInTheDark(t *testing.T) {
	user, room := aimScene(t, aimDark)
	forgetDeck(t, user)
	throwableFlask(t, user)
	require.Equal(t, messaging.SightNone, interactCtx(user, room).Sight(), "premise: pitch dark")
	require.NotEmpty(t, stageThrowTargets(room), "premise: someone is here")
	require.True(t, throwButton(t, user, room).Dim, "dim out of a fight, as an area spell is")
	fight(t, user)
	require.False(t, throwButton(t, user, room).Dim, "lit in a fight, where the blast finds them")

	// A fight at range: the blast stays in this room.
	foe, here := mobs.GetInstance(100), room.RoomId
	room.RemoveMob(100)
	foe.Character.RoomId = here + 1
	t.Cleanup(func() { room.AddMob(100); foe.Character.RoomId = here })
	require.True(t, throwButton(t, user, room).Dim, "the one you fight is in another room")
}

// In the dark, where nobody is seen, either side of a fight lights Throw: a
// creature attacking you while you fight someone else, and one you fight that
// has not answered.
func TestAttack_ThrowKnowsEitherSideOfAFight(t *testing.T) {
	user, room := aimScene(t, aimDark)
	forgetDeck(t, user)
	throwableFlask(t, user)
	fightWith(t, user, state.ActorRef{UserId: 2})
	require.True(t, throwButton(t, user, room).Dim, "premise: only a player to fight")
	foe := state.ActorRef{MobInstanceId: 100}
	user.Character.CombatPhase.RecordInboundAttacker(foe)
	require.False(t, throwButton(t, user, room).Dim, "a creature attacks you")

	user.Character.CombatPhase = combatphase.NewMachine()
	fight(t, user)
	require.Empty(t, user.Character.Attackers(), "premise: it has not answered")
	require.False(t, throwButton(t, user, room).Dim, "you fight a creature")
}

// The special-move timer greys Throw as it does every move, whoever is here.
func TestAttack_ThrowIsDimDuringTheCooldown(t *testing.T) {
	user, room := aimScene(t, aimFull)
	forgetDeck(t, user)
	throwableFlask(t, user)
	require.False(t, throwButton(t, user, room).Dim, "premise: someone to hit")
	was := user.Character.Cooldowns
	t.Cleanup(func() { user.Character.Cooldowns = was })
	user.Character.Cooldowns = nil
	require.True(t, actions.ClaimSpecialMove(user.Character), "premise: the timer was free")
	require.True(t, throwButton(t, user, room).Dim)
}

// A throw strikes nobody protected, so one alone, though it fights you,
// leaves Throw dim.
func TestAttack_ThrowAtAProtectedCreatureIsDim(t *testing.T) {
	user, room := aimScene(t, aimFull)
	forgetDeck(t, user)
	throwableFlask(t, user)
	for _, id := range room.GetMobs() {
		m := mobs.GetInstance(id)
		was := m.PlayerAttackImmune
		t.Cleanup(func() { m.PlayerAttackImmune = was })
		m.PlayerAttackImmune = true
	}
	fight(t, user)
	require.Empty(t, stageThrowTargets(room), "premise: the throw would strike nobody")
	require.True(t, throwButton(t, user, room).Dim)
}

// In a fight with another player only, a throw has nobody to hit: it
// strikes creatures alone. A creature in plain sight lights Throw. A hidden
// one does not, nor does the other player's shape in the half dark, so the
// button never gives a hidden creature away.
func TestAttack_ThrowInAFightWithAPlayer(t *testing.T) {
	for _, band := range []aimBand{aimFull, aimShapes} {
		user, room := aimScene(t, band)
		forgetDeck(t, user)
		throwableFlask(t, user)
		fightWith(t, user, state.ActorRef{UserId: 2})
		require.Equal(t, band != aimFull, throwButton(t, user, room).Dim, "a creature seen clearly lights it, a shape does not")
		for _, id := range room.GetMobs() {
			hideForAmbushTest(t, &mobs.GetInstance(id).Character)
		}
		require.NotEmpty(t, stageThrowTargets(room), "premise: the throw would hit the hidden creature")
		require.True(t, throwButton(t, user, room).Dim, "a hidden creature is not given away")
	}
}
