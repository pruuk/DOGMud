package guards

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

// touchCellChars is what the web client reports for one line of a deck
// button at both sizes (touchdeck.js cellCharsFor: 48px and 44px at the
// 12px --deck-label both give six).
const touchCellChars = 6

// nameLine is a top-level YAML name field (spells, recipes and items carry
// their name at the top level: 64, 127 and 480 files, every one).
var nameLine = regexp.MustCompile(`(?m)^name:\s*(.+?)\s*$`)

// mobName is the one field read from a mob template: its name sits under
// `character:` (no mob file has a top-level name: `grep -l "^name:" -r
// _datafiles/world/dogmud/mobs` prints nothing).
type mobName struct {
	Character struct {
		Name string `yaml:"name"`
	} `yaml:"character"`
}

// shippedNames reads every spell, recipe, item and mob name in the shipped
// data (spec section 11, guard 7: a data-wide check), with a count per
// directory so a reader that finds nothing in one is seen.
func shippedNames(t *testing.T) ([]string, map[string]int) {
	t.Helper()
	var names []string
	per := map[string]int{}
	for _, dir := range []string{"spells", "recipes", "items", "mobs"} {
		root := filepath.Join("_datafiles", "world", "dogmud", dir)
		err := util.WalkDirTolerant(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".yaml") {
				return err
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if dir == "mobs" {
				var m mobName
				if err := yaml.Unmarshal(raw, &m); err != nil {
					return err
				}
				if m.Character.Name != "" {
					names = append(names, m.Character.Name)
					per[dir]++
				}
				return nil
			}
			for _, m := range nameLine.FindAllStringSubmatch(string(raw), -1) {
				names = append(names, strings.Trim(m[1], `"'`))
				per[dir]++
			}
			return nil
		})
		require.NoError(t, err, dir)
	}
	return names, per
}

// labelProblems names each label shorten does not fit in two lines of
// cellChars.
func labelProblems(labels []string, cellChars int, shorten func(string, int) string) []string {
	var out []string
	for _, l := range labels {
		lines := strings.Split(shorten(l, cellChars), "\n")
		if len(lines) > 2 {
			out = append(out, l+": more than two lines")
			continue
		}
		for _, line := range lines {
			if util.VisibleWidth(line) > cellChars {
				out = append(out, l+": "+line)
			}
		}
	}
	return out
}

// twinClashes names each name whose twins (the name, "#2", "#3", "#12":
// look's duplicates and Buy's twin rows, all in one level) shorten to the
// same label, so two buttons of one level would read alike (review I1).
func twinClashes(names []string, cellChars int, shorten func(string, int) string) []string {
	var out []string
	for _, n := range names {
		seen := map[string]string{}
		for _, l := range []string{n, n + " #2", n + " #3", n + " #12"} {
			s := shorten(l, cellChars)
			if prev, ok := seen[s]; ok {
				out = append(out, prev+" and "+l+" both read "+strings.ReplaceAll(s, "\n", "/"))
			}
			seen[s] = l
		}
	}
	return out
}

// Guard 7, labels (P18): every shipped name, and the composite labels the
// deck builds (look's "#N" twins, Buy's twin rows, a player at the longest
// name), fits two lines of the client's cell once shortened, and twins in
// one level stay distinct.
func TestTouchLabels_EveryShippedNameFitsItsCell(t *testing.T) {
	names, per := shippedNames(t)
	for _, dir := range []string{"spells", "recipes", "items", "mobs"} {
		require.Greater(t, per[dir], 50, "%s contributed %d names: the reader is not seeing that data", dir, per[dir])
	}
	labels := []string{"Interact", "Pick lock", "Containers", strings.Repeat("W", 24)}
	for _, n := range names {
		labels = append(labels, n, n+" #2", n+" #12")
	}
	requireNoLabelProblems(t, "label runs over its cell", labelProblems(labels, touchCellChars, buttons.ShortLabel))
	requireNoLabelProblems(t, "twins read alike", twinClashes(names, touchCellChars, buttons.ShortLabel))
}

// requireNoLabelProblems fails with the count and the first twenty problems.
// It does not hand testify the whole list: a list of thousands is one line
// past bufio.Scanner's limit, and testify then prints an empty Error.
func requireNoLabelProblems(t *testing.T, what string, problems []string) {
	t.Helper()
	require.Zero(t, len(problems), "%d: %s; the first:\n%s", len(problems), what,
		strings.Join(problems[:min(len(problems), 20)], "\n"))
}

// oneLineProblems names each word that ShortLabel does not keep on one line
// of cellChars: a word drawn under an icon (Button.Icon "art:") is one line
// (touchdeck.js .deck-art + .deck-label nowrap, decision M5), so it must
// fit whole.
func oneLineProblems(words []string, cellChars int) []string {
	var out []string
	for _, w := range words {
		if s := buttons.ShortLabel(w, cellChars); s != w || util.VisibleWidth(s) > cellChars {
			out = append(out, w+": reads "+strings.ReplaceAll(s, "\n", "/"))
		}
	}
	return out
}

// Guard 7, labels (plan 3e): every player spell's button word, read from
// the shipped spell data, fits one line of the client's cell unshortened,
// and no two words of one school's level read alike once shortened. The
// school and Rhetoric words are the deck's own (usercommands castSchools,
// rhetoricMoves) and are held the same way by
// TestCast_SchoolAndRhetoricWordsFitOneLine there; guard 1's caster scene
// checks the built levels. spell_button_words_guard_test.go holds the word
// rules themselves (present, one word, six columns, unique in its school).
func TestTouchLabels_EverySpellWordFitsOneLine(t *testing.T) {
	bySchool := map[string][]string{}
	n := 0
	for _, s := range shippedSpells(t) {
		if s.MobOnly || len(s.Schools) == 0 {
			continue
		}
		bySchool[s.Schools[0]] = append(bySchool[s.Schools[0]], s.Button)
		n++
	}
	require.Greater(t, n, 50, "only %d player spells read: the reader is not seeing the data", n)
	var problems []string
	for school, words := range bySchool {
		problems = append(problems, oneLineProblems(words, touchCellChars)...)
		seen := map[string]string{}
		for _, w := range words {
			s := buttons.ShortLabel(w, touchCellChars)
			if prev, ok := seen[s]; ok {
				problems = append(problems, school+": "+prev+" and "+w+" both read "+s)
			}
			seen[s] = w
		}
	}
	requireNoLabelProblems(t, "spell word does not fit one line", problems)
}

// The one-line check can fail: a word wider than the cell is named.
func TestTouchLabels_OneLineCanFail(t *testing.T) {
	require.Empty(t, oneLineProblems([]string{"Spike", "Vampir"}, touchCellChars))
	require.Len(t, oneLineProblems([]string{"Vampire"}, touchCellChars), 1)
}

// The label guard can fail: an unshortened label runs over, and a
// shortener that drops the ordinal makes twins read alike.
func TestTouchLabels_CanFail(t *testing.T) {
	keep := func(l string, _ int) string { return l }
	require.Equal(t, []string{"Interact: Interact"}, labelProblems([]string{"Interact"}, touchCellChars, keep))
	cut := func(l string, n int) string { return l[:min(len(l), n)] }
	require.NotEmpty(t, twinClashes([]string{"Gate Guard"}, touchCellChars, cut))
}
