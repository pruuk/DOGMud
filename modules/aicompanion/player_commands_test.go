package aicompanion

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The touch coverage guard reads the player commands this module registers
// when it is switched on, without registering them (decision A16 of touch
// plan 3a-1).
func TestPlayerCommandNames_AreTheSevenItRegisters(t *testing.T) {
	require.Equal(t, []string{`companion-unstick`, `companion-part`, `companion-court`, `companion-boundary`,
		`companion-ask`, `companion-stay`, `companion-ai`}, PlayerCommandNames())
}
