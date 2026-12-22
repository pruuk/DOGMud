package users

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTrigger_SetTriggerEnforcesServerOwnedSourceAndKey(t *testing.T) {
	u := NewTestUser(801, "trig", "Trig", 80101)

	// Create (Id==0) strips Source/Key.
	created, err := u.SetTrigger(UserTrigger{
		Name:     "Forged",
		Pattern:  "hello",
		ThenCmds: "say hi",
		Enabled:  true,
		Source:   "corpse",
		Key:      "k1",
	})
	require.NoError(t, err)
	require.Empty(t, created.Source)
	require.Empty(t, created.Key)

	// Create with unknown non-zero Id ALSO strips Source/Key (BAR A-004).
	forged, err := u.SetTrigger(UserTrigger{
		Id:       99999,
		Name:     "ForgedNonZero",
		Pattern:  "hello",
		ThenCmds: "say hi",
		Enabled:  true,
		Source:   "condition-ended",
		Key:      "79",
	})
	require.NoError(t, err)
	require.Empty(t, forged.Source)
	require.Empty(t, forged.Key)

	// EnsureSourcedTrigger creates a sourced trigger, clears Pattern (P22), and deduplicates on (Source, Key).
	src, dup, err := u.EnsureSourcedTrigger(UserTrigger{
		Name:      "Renew Ward",
		Pattern:   "should be cleared",
		ThenCmds:  "cast ward self",
		Enabled:   true,
		QueueMode: "back",
		Source:    "condition-ended",
		Key:       "79",
	})
	require.NoError(t, err)
	require.False(t, dup)
	require.Equal(t, "condition-ended", src.Source)
	require.Equal(t, "79", src.Key)
	require.Empty(t, src.Pattern, "P22: sourced trigger must clear Pattern")

	// Duplicate (Source, Key) returns (existing, true, nil) and adds nothing.
	countBefore := len(u.Triggers)
	existing, dup, err := u.EnsureSourcedTrigger(UserTrigger{
		Name:     "Renew Ward 2",
		ThenCmds: "cast ward self",
		Source:   "condition-ended",
		Key:      "79",
	})
	require.NoError(t, err)
	require.True(t, dup)
	require.Equal(t, src.Id, existing.Id)
	require.Equal(t, countBefore, len(u.Triggers))

	// Update via SetTrigger preserves stored Source/Key and keeps Pattern empty (P22).
	updated, err := u.SetTrigger(UserTrigger{
		Id:        src.Id,
		Name:      "Renew Ward Renamed",
		Pattern:   "injected pattern",
		ThenCmds:  "cast ward self",
		Enabled:   false,
		QueueMode: "back",
		Source:    "tampered",
		Key:       "tampered",
	})
	require.NoError(t, err)
	require.Equal(t, "condition-ended", updated.Source, "update must preserve stored Source")
	require.Equal(t, "79", updated.Key, "update must preserve stored Key")
	require.Empty(t, updated.Pattern, "P22: update on sourced trigger must clear Pattern")

	// Overlong Source or Key fails triggerFits (BAR A-012).
	_, _, err = u.EnsureSourcedTrigger(UserTrigger{
		Name:     "TooLong",
		ThenCmds: "look",
		Source:   strings.Repeat("x", 2000),
		Key:      "1",
	})
	require.ErrorIs(t, err, ErrAutomationTooLong)
}
