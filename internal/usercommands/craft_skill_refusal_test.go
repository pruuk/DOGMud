package usercommands

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Owner ruling 2026-09-13: a skill-too-low refusal must not expose real skill
// numbers. `craft blackrazor` used to say "(requires 65, you have 54)".
func TestCraftSkillTooLowText_NoNumbersAndBandsByGap(t *testing.T) {
	digits := regexp.MustCompile(`[0-9]`)

	cases := []struct {
		name     string
		minimum  int
		level    int
		wantBand string
	}{
		{"owner example is close", 65, 54, "just beyond"},
		{"exactly at the close edge", 50, 40, "just beyond"},
		{"one short of the close edge", 50, 39, "well beyond"},
		{"untrained", 65, 0, "well beyond"},
		{"low tier one short", 5, 4, "just beyond"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := craftSkillTooLowText("blacksmithing", tc.minimum, tc.level)
			assert.False(t, digits.MatchString(got), "refusal leaks a number: %q", got)
			assert.Contains(t, got, tc.wantBand)
			assert.Contains(t, got, "blacksmithing")
		})
	}
}

// All skill-too-low refusal sites in craft.go and craft_menu.go must route
// through craftSkillTooLowText via deliverCraftPreconditionFailure, so the raw
// format cannot come back at any of them.
func TestCraft_SkillRefusalsUseTheHelper(t *testing.T) {
	craftSrc := craftSource(t)
	_, thisFile, _, _ := runtime.Caller(0)
	menuRaw, err := os.ReadFile(filepath.Join(filepath.Dir(thisFile), "craft_menu.go"))
	require.NoError(t, err)
	menuSrc := string(menuRaw)

	for name, src := range map[string]string{"craft.go": craftSrc, "craft_menu.go": menuSrc} {
		assert.False(t, strings.Contains(src, "you have %d"), "%s: a refusal prints the player's raw skill again", name)
		assert.False(t, strings.Contains(src, "requires %d"), "%s: a refusal prints the recipe's raw minimum again", name)
	}

	combined := craftSrc + "\n" + menuSrc
	calls := strings.Count(combined, "craftSkillTooLowText(") - strings.Count(combined, "func craftSkillTooLowText(")
	require.Equal(t, 1, calls,
		"expected craftSkillTooLowText to be called solely in deliverCraftPreconditionFailure")
	assert.Contains(t, funcBody(t, craftSrc, "func Craft("), "deliverCraftPreconditionFailure(",
		"Craft() must delegate precondition refusals to deliverCraftPreconditionFailure")
	assert.Contains(t, funcBody(t, craftSrc, "func craftEnchanting("), "deliverCraftPreconditionFailure(",
		"craftEnchanting() must delegate precondition refusals to deliverCraftPreconditionFailure")
}
