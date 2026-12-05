package guards

import (
	"sort"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Touch plan 3e (owner 2026-12-05, E2): every spell a player can learn has a
// button word, the one line under its icon on the touch deck. It is one word
// of at most six columns, and unique within the spell's school so two buttons
// in one school's grid never read the same.

const spellButtonMaxCols = 6

// spellButtonProblems lists what is wrong with the button words of the given
// spells (keyed by spell id), in a stable order.
func spellButtonProblems(all map[string]*spells.SpellData) []string {
	ids := make([]string, 0, len(all))
	for id := range all {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	var problems []string
	seen := map[string]string{} // school + "/" + lowercased word -> spell id
	for _, id := range ids {
		s := all[id]
		if s.MobOnly {
			continue
		}
		w := s.Button
		switch {
		case w == "":
			problems = append(problems, id+": no button word")
			continue
		case strings.ContainsAny(w, " \t"):
			problems = append(problems, id+": button "+w+" is not one word")
		case util.VisibleWidth(w) > spellButtonMaxCols:
			problems = append(problems, id+": button "+w+" is wider than six columns")
		}
		school := ""
		if len(s.Schools) > 0 {
			school = s.Schools[0]
		}
		key := school + "/" + strings.ToLower(w)
		if other, dup := seen[key]; dup {
			problems = append(problems, id+": button "+w+" repeats "+other+" in school "+school)
		} else {
			seen[key] = id
		}
	}
	return problems
}

func TestSpellButtonWords_ShippedSpellsAllHaveOne(t *testing.T) {
	if p := spellButtonProblems(shippedSpells(t)); len(p) > 0 {
		t.Fatalf("%d spell button problems:\n%s", len(p), strings.Join(p, "\n"))
	}
}

func TestSpellButtonWords_CanFail(t *testing.T) {
	mk := func(school, button string) *spells.SpellData {
		return &spells.SpellData{Schools: []string{school}, Button: button}
	}
	cases := map[string]map[string]*spells.SpellData{
		"missing":   {"a": mk("vital", "")},
		"two words": {"a": mk("vital", "Big Hit")},
		"too wide":  {"a": mk("vital", "Sevenls")},
		"duplicate": {"a": mk("vital", "Mend"), "b": mk("vital", "mend")},
	}
	for name, in := range cases {
		if len(spellButtonProblems(in)) == 0 {
			t.Errorf("%s: no problem reported", name)
		}
	}
	ok := map[string]*spells.SpellData{
		"a": mk("vital", "Spike"), "b": mk("mental", "Spike"),
		"c": {MobOnly: true, Schools: []string{"vital"}},
	}
	if p := spellButtonProblems(ok); len(p) != 0 {
		t.Errorf("clean set reported problems: %v", p)
	}
}
