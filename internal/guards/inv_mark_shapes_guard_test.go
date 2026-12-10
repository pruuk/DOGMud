package guards

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/items"
)

// TestInvMarkShapes_MatchServerWords: the inventory panel draws a tile's
// mark as one corner shape per word (webclient-pure.html INV_MARK_SHAPES,
// owner 2026-12-10), keyed by the words Char.Inventory's mark carries
// (items.Stack.Marks). A word renamed on the server without its key here
// would fall back to the client's plain dot, so every mark word the server
// can send must be a key of that table.
func TestInvMarkShapes_MatchServerWords(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(repoRoot(t), filepath.FromSlash("_datafiles/html/public/webclient-pure.html")))
	if err != nil {
		t.Fatal(err)
	}
	page := string(data)
	start := strings.Index(page, `var INV_MARK_SHAPES = {`)
	if start < 0 {
		t.Fatal(`webclient-pure.html has no INV_MARK_SHAPES table`)
	}
	end := strings.Index(page[start:], `};`)
	if end < 0 {
		t.Fatal(`INV_MARK_SHAPES table never closes`)
	}
	table := page[start : start+end]
	for _, word := range []string{items.SpoiledListTag, items.QuestGearListTag} {
		if !strings.Contains(table, strconv.Quote(word)+`:`) {
			t.Errorf("INV_MARK_SHAPES has no shape for the server's mark word %q", word)
		}
	}
}
