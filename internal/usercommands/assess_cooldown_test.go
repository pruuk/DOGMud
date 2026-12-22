package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

// TestAssess_ReadsConfiguredCooldown verifies Assess reads Balance.AssessCooldownRounds
// rather than a hardcoded "6 rounds" literal (plan 3g-1, BAR A-008).
func TestAssess_ReadsConfiguredCooldown(t *testing.T) {
	u, room, cleanup := seedAssessFixture(t, 4000)
	defer cleanup()

	cfg := configs.GetConfig()
	cfg.Balance.AssessCooldownRounds = 3
	configs.SetConfigForTest(t, cfg)

	handled, err := Assess("goblin", u, room, events.CmdSecretly)
	require.NoError(t, err)
	require.True(t, handled)

	remaining, ok := u.Character.Cooldowns["assess"]
	require.True(t, ok, "assess must set the assess cooldown")
	require.Equal(t, 3, remaining, "assess cooldown must match configured Balance.AssessCooldownRounds (3)")
}
