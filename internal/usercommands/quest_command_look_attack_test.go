package usercommands

import (
	"fmt"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// O14 (owner, 2026-12-04): quests advance on the character's action, never
// on the words typed. A button sends a ref (look #N, attack #N), so the
// tutorial's look and attack lessons key on the command event aimed at the
// creature, which look and attack raise whatever words named it.

// listenForCommandAtSkeleton registers a one-trigger quest that grants
// questId-start on a `command` event for cmd aimed at a Skeleton (template
// 1), and returns a probe reporting whether it fired.
func listenForCommandAtSkeleton(t *testing.T, user *users.UserRecord, questId int, cmd string) func() bool {
	t.Helper()
	restore := questengine.ResetEngineForTest()
	t.Cleanup(restore)
	token := fmt.Sprintf("%d-start", questId)
	questengine.GetEngine().RegisterQuest(&questengine.QuestDef{
		QuestId: questId,
		Name:    "command at a creature probe",
		Steps:   []questengine.QuestStep{{Id: "start"}},
		Triggers: []questengine.TriggerDef{{
			Event:   "command",
			Command: cmd,
			Mob:     1,
			Target:  "mob",
			Actions: []questengine.ActionDef{{Grant: token}},
		}},
	})
	user.Character.ClearQuestToken(token)
	t.Cleanup(func() { user.Character.ClearQuestToken(token) })
	return func() bool { return user.Character.HasQuest(token) }
}

func TestLook_ACreatureRaisesTheCommandEvent(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	room.Lamp = rooms.LampPtr(90) // clear sight: a creature, not a figure
	addSkeleton(t, room, 101)

	for _, words := range []string{"#101", "skeleton"} {
		fired := listenForCommandAtSkeleton(t, user, 999301, "look")
		_, err := Look(words, user, room, 0)
		require.NoError(t, err)
		require.True(t, fired(), "look %s names a creature: the command event goes", words)
	}

	fired := listenForCommandAtSkeleton(t, user, 999302, "look")
	_, err := Look("", user, room, 0)
	require.NoError(t, err)
	require.False(t, fired(), "a look at the room names no creature")

	room.Nouns = map[string]string{"stone": "A worn stone."}
	_, err = Look("stone", user, room, 0)
	require.NoError(t, err)
	require.False(t, fired(), "a look at a room noun names no creature")
}

func TestAttack_AStartedFightRaisesTheCommandEvent(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	room.Lamp = rooms.LampPtr(90)

	// A Skeleton no player may harm: the attack is refused before the fight.
	blocked := &mobs.Mob{
		MobId:        1,
		InstanceId:   102,
		HomeRoomId:   room.RoomId,
		NonCombatant: true,
		Character: characters.Character{
			Name:       "Skeleton",
			RoomId:     room.RoomId,
			Health:     50,
			Conditions: conditions.New(),
		},
	}
	mobs.SetInstanceForTest(102, blocked)
	room.AddMob(102)
	t.Cleanup(func() { room.RemoveMob(102); mobs.SetInstanceForTest(102, nil) })

	fired := listenForCommandAtSkeleton(t, user, 999303, "attack")
	_, err := Attack("#102", user, room, 0)
	require.NoError(t, err)
	require.False(t, user.Character.IsInCombat(), "premise: the refused attack started no fight")
	require.False(t, fired(), "a refused attack started nothing: no command event")

	// A Skeleton the player may harm, but the commit is vetoed (as a
	// combat-phase veto refuses one, attack.go's "engaged" false): the
	// attack reaches targeting.Commit and still starts no fight.
	addSkeleton(t, room, 101)
	t.Cleanup(func() { user.Character.EndAggro() })
	user.Character.CombatPhase.RegisterLifeCheck(func() bool { return false })
	_, err = Attack("#101", user, room, 0)
	require.NoError(t, err)
	require.False(t, user.Character.IsInCombat(), "premise: the vetoed commit started no fight")
	require.False(t, fired(), "a commit that did not land started nothing: no command event")
	user.Character.CombatPhase.RegisterLifeCheck(nil)

	_, err = Attack("#101", user, room, 0)
	require.NoError(t, err)
	require.True(t, user.Character.IsInCombat(), "premise: the attack started a fight")
	require.True(t, fired(), "a fight started on the Skeleton: the command event goes")
}
