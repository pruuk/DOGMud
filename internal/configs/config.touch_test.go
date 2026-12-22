package configs

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// k6CombatMoveOrder is plan 3c's K6 order, written out here so a change to
// the Go default is a change to this test too.
var k6CombatMoveOrder = ConfigSliceString{
	`fire`, `bash`, `trip`, `kick`, `grapple`, `pounce`, `maul`, `rake`,
	`gore`, `throttle`, `drain`, `venom-coat`, `cocoon`,
}

// K6, K16: a config with no Touch section takes the shipped order. Test
// binaries and any server whose config.yaml omits the key read this default.
func TestTouch_AbsentKeyTakesTheK6Order(t *testing.T) {
	cfg, err := loadConfig([]byte("Server:\n  MudName: test\n"))
	require.NoError(t, err)
	require.Empty(t, cfg.Touch.CombatMoveOrder, "premise: the document names no Touch section")
	cfg.Validate()
	require.Equal(t, k6CombatMoveOrder, cfg.Touch.CombatMoveOrder)
}

// dogmud-balance-config: the Go default equals what ships, and the shipped
// file really names the key (an absent key would fall back to the default,
// and this test would compare the default with itself).
func TestTouch_ShippedOrderIsTheDefault(t *testing.T) {
	raw, err := os.ReadFile(repoFile(t, "_datafiles", "config.yaml"))
	require.NoError(t, err)
	cfg, err := loadConfig(raw)
	require.NoError(t, err)
	require.NotEmpty(t, cfg.Touch.CombatMoveOrder,
		"config.yaml must name Touch.CombatMoveOrder; read before Validate, so a default cannot stand in for it")
	cfg.Validate()
	require.Equal(t, ConfigSliceString(defaultCombatMoveOrder), cfg.Touch.CombatMoveOrder)
	require.Equal(t, k6CombatMoveOrder, cfg.Touch.CombatMoveOrder)
}

// An operator's list (config-overrides.yaml, or `server set` splitting on
// commas without trimming) is trimmed, lowercased and stripped of blanks and
// repeats; a list with nothing left takes the default.
func TestTouch_ValidateCleansTheList(t *testing.T) {
	tc := Touch{CombatMoveOrder: ConfigSliceString{` Bash`, `bash`, ``, `KICK `, ` fire`}}
	tc.Validate()
	require.Equal(t, ConfigSliceString{`bash`, `kick`, `fire`}, tc.CombatMoveOrder)

	blank := Touch{CombatMoveOrder: ConfigSliceString{` `, ``}}
	blank.Validate()
	require.Equal(t, k6CombatMoveOrder, blank.CombatMoveOrder)
}

// GetTouchConfig hands out its own copy of the list: a caller that edits
// what it was given never edits the live config.
func TestGetTouchConfig_HandsOutACopy(t *testing.T) {
	first := GetTouchConfig()
	require.NotEmpty(t, first.CombatMoveOrder)
	first.CombatMoveOrder[0] = `changed`
	require.NotEqual(t, `changed`, GetTouchConfig().CombatMoveOrder[0])
}

func TestTouch_TriggerWindowRoundsDefaultAndShipped(t *testing.T) {
	cfg, err := loadConfig([]byte("Server:\n  MudName: test\n"))
	require.NoError(t, err)
	require.Equal(t, ConfigInt(0), cfg.Touch.TriggerWindowRounds)
	cfg.Validate()
	require.Equal(t, ConfigInt(defaultTriggerWindowRounds), cfg.Touch.TriggerWindowRounds)
	require.Equal(t, ConfigInt(20), cfg.Touch.TriggerWindowRounds)

	tc := Touch{TriggerWindowRounds: -5}
	tc.Validate()
	require.Equal(t, ConfigInt(20), tc.TriggerWindowRounds)

	raw, err := os.ReadFile(repoFile(t, "_datafiles", "config.yaml"))
	require.NoError(t, err)
	shipped, err := loadConfig(raw)
	require.NoError(t, err)
	require.Equal(t, ConfigInt(20), shipped.Touch.TriggerWindowRounds,
		"config.yaml must explicitly set Touch.TriggerWindowRounds")
	require.Equal(t, ConfigInt(6), shipped.Balance.AssessCooldownRounds,
		"config.yaml must explicitly set Balance.AssessCooldownRounds")
}

func TestTouch_RenewOfferRoundsDefaultAndShipped(t *testing.T) {
	cfg, err := loadConfig([]byte("Server:\n  MudName: test\n"))
	require.NoError(t, err)
	require.Equal(t, ConfigInt(0), cfg.Touch.RenewOfferRounds)
	cfg.Validate()
	require.Equal(t, ConfigInt(defaultRenewOfferRounds), cfg.Touch.RenewOfferRounds)
	require.Equal(t, ConfigInt(15), cfg.Touch.RenewOfferRounds)

	tc := Touch{RenewOfferRounds: -3}
	tc.Validate()
	require.Equal(t, ConfigInt(15), tc.RenewOfferRounds)

	raw, err := os.ReadFile(repoFile(t, "_datafiles", "config.yaml"))
	require.NoError(t, err)
	shipped, err := loadConfig(raw)
	require.NoError(t, err)
	require.Equal(t, ConfigInt(15), shipped.Touch.RenewOfferRounds,
		"config.yaml must explicitly set Touch.RenewOfferRounds")
}
