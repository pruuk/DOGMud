package buttons

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/stretchr/testify/require"
)

// hyphenBreakProblems lists what is wrong with lines as a hyphenated break of
// orig: a line ending "--", a break with a hyphen on each side (a line ending
// '-' and the next starting '-'), or lines that, with the added hyphens
// dropped and each break read as nothing or as one of orig's spaces, do not
// spell orig. ellipsized skips the spelling check (ShortLabel cut the text).
func hyphenBreakProblems(orig string, lines []string, ellipsized bool) []string {
	var bad []string
	for i, line := range lines {
		if strings.HasSuffix(line, "--") {
			bad = append(bad, fmt.Sprintf("line %q ends in two hyphens", line))
		}
		if i > 0 && strings.HasSuffix(lines[i-1], "-") && strings.HasPrefix(line, "-") {
			bad = append(bad, fmt.Sprintf("a hyphen on each side of the break %q / %q", lines[i-1], line))
		}
	}
	if ellipsized {
		return bad
	}
	o := []rune(orig)
	pos := 0
	for _, line := range lines {
		rs := []rune(line)
		for j, r := range rs {
			switch {
			case pos < len(o) && o[pos] == r:
				pos++
			case r == '-' && j == len(rs)-1:
				// A hyphen the break added.
			default:
				return append(bad, fmt.Sprintf("lines %q do not spell %q", lines, orig))
			}
		}
		if pos < len(o) && o[pos] == ' ' {
			pos++ // the break fell at a space
		}
	}
	if pos != len(o) {
		bad = append(bad, fmt.Sprintf("lines %q do not spell %q", lines, orig))
	}
	return bad
}

// A break beside a word's own hyphen puts it on one side only: "Scab-Hound"
// at five reads "Scab-" "Hound", never "Scab-" "-Hou-" "nd", and
// "Warden-Prime" at seven reads "Warden-" "Prime", never "Warden-" "-Prime".
// Checked for every width from 3 to 12 through the word breaker
// (messaging.PackUnitsHyphenated) and through ShortLabel, its one caller.
func TestHyphenatedBreakNeverPutsAHyphenOnEachSide(t *testing.T) {
	require.Equal(t, []string{"Scab-", "Hound"}, messaging.PackUnitsHyphenated([]string{"Scab-Hound"}, 0, 0, 5))
	require.Equal(t, []string{"Warden-", "Prime"}, messaging.PackUnitsHyphenated([]string{"Warden-Prime"}, 0, 0, 7))
	for _, name := range []string{"Scab-Hound", "Warden-Prime", "Pack-Hound #2"} {
		for width := 3; width <= 12; width++ {
			packed := messaging.PackUnitsHyphenated(strings.Fields(name), 0, 0, width)
			require.Empty(t, hyphenBreakProblems(name, packed, false), "PackUnitsHyphenated %q at %d", name, width)

			short := ShortLabel(name, width)
			require.Empty(t, hyphenBreakProblems(name, strings.Split(short, "\n"), strings.Contains(short, labelEllipsis)),
				"ShortLabel %q at %d: %q", name, width, short)
		}
	}
}
