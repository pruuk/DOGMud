package position

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/state/control"
)

// Owner ruling E9 (2026-12-05): sitting is not safe; it rolls at
// CastDisruptionSitting (default 9).
func TestSittingDisturbsACastAtTheConfiguredValue(t *testing.T) {
	if got := PositionDisruptionDmgEquiv(Sitting, control.Neutral); got != 9 {
		t.Errorf("Sitting default = %d, want 9", got)
	}
}

// Owner ruling E10: every value is a config knob, read live.
func TestDisruptionValuesComeFromConfig(t *testing.T) {
	cfg := configs.Config{}
	cfg.Balance.Validate()
	cfg.Balance.CastDisruptionMountHeld = 99
	cfg.Balance.CastDisruptionSitting = 14
	configs.SetConfigForTest(t, cfg)

	if got := PositionDisruptionDmgEquiv(Mount, control.Controlled); got != 99 {
		t.Errorf("Mount/Controlled = %d, want the configured 99", got)
	}
	if got := PositionDisruptionDmgEquiv(Mount, control.Controlling); got != 35 {
		t.Errorf("Mount/Controlling = %d, want default 35", got)
	}
	if got := PositionDisruptionDmgEquiv(Sitting, control.Neutral); got != 14 {
		t.Errorf("Sitting = %d, want the configured 14", got)
	}
	if got := PositionDisruptionDmgEquiv(Standing, control.Neutral); got != 0 {
		t.Errorf("Standing = %d, want 0", got)
	}
}
