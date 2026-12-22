package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

func TestAutomation_SetClearsForgedSourceAndPayloadIncludesWindow(t *testing.T) {
	u := menuTestUser(t, 9831, 98831, true)

	// Forged Source/Key on unknown non-zero Id via Char.Automation.Set must be stripped (BAR A-004).
	(&GMCPModule{}).handleCharOp(GMCPCharOp{
		ConnectionId: 98831,
		Command:      `Char.Automation.Set`,
		Payload:      []byte(`{"kind":"trigger","id":99999,"name":"Sneaky","pattern":"hi","thenCmds":"look","enabled":true,"source":"corpse","key":"1"}`),
	})
	require.Len(t, u.Triggers, 1)
	require.Empty(t, u.Triggers[0].Source)
	require.Empty(t, u.Triggers[0].Key)

	// Payload carries Source, Key, and TriggerWindowRounds.
	_, _, err := u.EnsureSourcedTrigger(users.UserTrigger{
		Name:     "Corpses",
		ThenCmds: "look $1;assess $1",
		Enabled:  true,
		Source:   "corpse",
	})
	require.NoError(t, err)

	payload := buildAutomationPayload(u.Macros, u.Aliases, u.Ticks, u.Triggers)
	require.Equal(t, int(configs.GetTouchConfig().TriggerWindowRounds), payload.TriggerWindowRounds)
	require.Len(t, payload.Triggers, 2)
	require.Equal(t, "corpse", payload.Triggers[1].Source)
	require.Empty(t, payload.Triggers[1].Pattern)
}

func TestCommandsState_IncludesRoundAndAsleep(t *testing.T) {
	u := users.NewTestUser(9832, "cmdstate", "CmdState", 98832)
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		15: {ConditionId: 15, Name: "Sleeping", TriggerCount: 1000000, Flags: []conditions.Flag{conditions.Sleeping}},
	}))

	s1 := buildCommandsState(u)
	require.Equal(t, util.GetRoundCount(), s1.Round)
	require.False(t, s1.Asleep)

	require.NoError(t, u.Character.AddCondition(15, false))
	s2 := buildCommandsState(u)
	require.True(t, s2.Asleep)
}
