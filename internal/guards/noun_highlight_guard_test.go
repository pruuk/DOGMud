package guards

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/util"
)

// nounTagPins is how many times each Go file may write the noun colour
// tag. Each wraps a noun's key in a message ("You look at the <noun>",
// "is examining the <noun>", search finds), never description text:
// description, noun, item and idle text are lit only by
// rooms.HighlightNouns (noun_find.go, 3n). A new tag around such text must
// go through the finder. The look, mob look and get headers no longer write
// the tag: they name the noun with rooms.NounWithTheLit (noun_find.go).
//
//   - search.go: "You discover something: <noun>" and the found line.
//   - search_feature.go: "the <noun>" for a search feature's name.
//   - bauble_placement.go: the bauble's spot suffix, "(on the <spot>)".
//   - item_article.go: the early-return test for a noun tag in a message.
//   - admin.room.dispatcher.go: the admin "room noun" listing, two lines.
//   - noun_find.go: the one writer of the tag around room text
//     (nounTagOpen), plus two doc-comment examples that spell it.
var nounTagPins = map[string]int{
	"internal/actions/search.go":                     2,
	"internal/actions/search_feature.go":             1,
	"internal/items/bauble_placement.go":             1,
	"internal/messaging/item_article.go":             1,
	"internal/rooms/noun_find.go":                    3,
	"internal/usercommands/admin.room.dispatcher.go": 2,
}

var nounTag = regexp.MustCompile(`fg=\\?"noun\\?"`)

func TestNounHighlight_OneHighlighter(t *testing.T) {
	root := repoRoot(t)
	seen := map[string]int{}
	for _, dir := range []string{"internal", "modules"} {
		// util.WalkDirTolerant, never filepath.WalkDir: the guards package
		// requires it (tolerant_walk_guard_test.go).
		util.WalkDirTolerant(filepath.Join(root, dir), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			b, _ := os.ReadFile(p)
			rel := filepath.ToSlash(strings.TrimPrefix(p, root+string(filepath.Separator)))
			if n := len(nounTag.FindAll(b, -1)); n > 0 {
				seen[rel] = n
			}
			return nil
		})
	}
	for f, n := range seen {
		if nounTagPins[f] != n {
			t.Errorf("%s writes the noun tag %d times, pinned at %d: room, noun, item and idle text are lit only by rooms.HighlightNouns", f, n, nounTagPins[f])
		}
	}
	for f, n := range nounTagPins {
		if seen[f] == 0 {
			t.Errorf("%s is pinned at %d noun tags and has none: drop the pin", f, n)
		}
	}
}
