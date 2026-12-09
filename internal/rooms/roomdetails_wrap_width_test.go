package rooms

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/util"
)

// A room description follows the person looking at it.
func TestGetDetails_DescriptionWrapsToTheViewersWidth(t *testing.T) {
	r, viewer := modifierWrapRoom(t)
	viewer.LineWidth = 50

	lines := strings.Split(GetDetails(r, viewer).Description, "\n")
	if len(lines) < 2 {
		t.Fatalf("a long description should fold at 50 columns: %q", lines)
	}
	for _, line := range lines {
		if w := util.VisibleWidth(line); w > 50 {
			t.Errorf("description line is %d columns, want <= 50: %q", w, line)
		}
	}
}

// The minimap keeps its seven columns at the right edge of the viewer's width.
func TestGetDetails_MinimapSitsAtTheViewersRightEdge(t *testing.T) {
	r, viewer := modifierWrapRoom(t)
	viewer.LineWidth = 60
	tinymap := []string{"╔═════╗", "║.....║", "║.....║", "║..@..║", "║.....║", "║.....║", "╚═════╝"}

	lines := strings.Split(GetDetails(r, viewer, tinymap).Description, "\n")
	for i := range tinymap {
		if w := util.VisibleWidth(lines[i]); w != 60 {
			t.Errorf("line %d beside the minimap is %d columns, want 60: %q", i, w, lines[i])
		}
	}
}

// The description follows the width it is wrapped at, lit nouns included:
// no line passes it and a narrower width makes more lines.
func TestGetDetails_DescriptionUsesTheWidthItIsGiven(t *testing.T) {
	r, viewer := modifierWrapRoom(t)
	r.Description = strings.Repeat("a quiet stone hall ", 12)
	r.Nouns = map[string]string{"stone hall": "x"}
	lineCount := map[int]int{}
	for _, width := range []int{40, 72} {
		viewer.LineWidth = width
		desc := GetDetails(r, viewer).Description
		for line := range strings.SplitSeq(desc, "\n") {
			if w := util.VisibleWidth(line); w > width {
				t.Errorf("width %d: line is %d columns: %q", width, w, line)
			}
		}
		lineCount[width] = strings.Count(desc, "\n")
	}
	if lineCount[40] <= lineCount[72] {
		t.Errorf("a narrower width must make more lines: %v", lineCount)
	}
}
