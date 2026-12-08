package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

func TestGroupOf_RuleA(t *testing.T) {
	for text, want := range map[string]int{
		"gate":            1, // whole word, fits
		"market cross":    1, // two whole words of six
		"lean-to":         1, // a written hyphen, the break straight after it
		"channels":        2, // one word broken
		"welcome stone":   3, // only the last word fits, whole
		"feuding farmers": 4, // only the last word fits, broken
		"correspondence":  5, // cut even broken
	} {
		if got := groupOf(text); got != want {
			t.Errorf("groupOf(%q) = %d, want %d", text, got, want)
		}
	}
}

func TestMidSentence(t *testing.T) {
	text := `The Drowned Lantern stands. "Square" says Ann! Then the North Road
bends, and Hall opens.`
	for word, want := range map[string]bool{
		"The":     false, // the text's start
		"Drowned": true,
		"Square":  false, // after a full stop and an opening quote
		"Then":    false,
		"North":   true,
		"Hall":    true, // after a folded line's comma
	} {
		i := strings.Index(text, word)
		if got := midSentence(text, i); got != want {
			t.Errorf("midSentence at %q = %v, want %v", word, got, want)
		}
	}
}

func TestLowerLater(t *testing.T) {
	text := "The Road runs. Later the road bends; the broad roadside stays."
	i := strings.Index(text, "Road")
	if !lowerLater(text, i, i+4) {
		t.Error("the word \"road\" stands later in lower case")
	}
	if lowerLater("The Road runs. A roadside.", 4, 8) {
		t.Error("\"roadside\" holds the letters but is another word")
	}
}

// The column says "later in that text": a lower-case form that comes only
// before the span does not count.
func TestLowerLater_OnlyAfterTheSpan(t *testing.T) {
	text := "The road runs. The Road bends."
	i := strings.Index(text, "Road")
	if lowerLater(text, i, i+4) {
		t.Error("the lower-case \"road\" stands before the span, not after it")
	}
	if !lowerLater("The Road runs; a road bends.", 4, 8) {
		t.Error("the lower-case \"road\" after the span must count")
	}
}

// old_exact_lit is what master lit: its noun look lit each key's first
// byte-for-byte occurrence in the text, case-sensitive, once.
func TestReportRoom_OldExactLitIsMastersFirstOccurrence(t *testing.T) {
	r := &rooms.Room{
		RoomId:      9,
		Description: "A hall.",
		Nouns:       map[string]string{"bell": "Bell here. A bell and another bell.", "gate": "Pass the gate."},
	}
	var words, old []string
	for _, row := range reportOne(t, r, map[string]bool{})["L2-lights"] {
		switch row[2] {
		case "nouns:bell":
			words, old = append(words, row[3]), append(old, row[6])
		case "nouns:gate":
			if row[3] != "gate" || row[6] != "yes" {
				t.Errorf("master lit \"gate\" in this text: %v", row)
			}
		}
	}
	// The finder lights the capitalised "Bell" that opens the text; master lit
	// the first lower-case "bell" (the key's first exact occurrence), a
	// different span, so this light is new.
	if strings.Join(words, "|") != "Bell" || strings.Join(old, "|") != "" {
		t.Errorf("words %v, old_exact_lit %v: master lit \"bell\" later, not this span", words, old)
	}
}

func TestNearest_TheLongestRunOfKeyWords(t *testing.T) {
	body := "Two grizzled farmers have squared off near the trough. The fruit seller waves."
	run, n, s, e := nearest("the feuding farmers", body)
	if run != "farmers" || n != 1 || body[s:e] != "farmers" {
		t.Errorf("got %q n=%d [%d,%d)", run, n, s, e)
	}
	run, n, _, _ = nearest("the fruit seller", "She sells fruit and the seller of ropes. A fruit seller too.")
	if run != "fruit seller" || n != 2 {
		t.Errorf("the whole run must win over a single word, got %q n=%d", run, n)
	}
	if _, n, _, _ = nearest("the anvil", "Nothing here."); n != 0 {
		t.Errorf("no word held must give 0, got %d", n)
	}
	if _, n, _, _ = nearest("the bell of doom", "A tower of stone."); n != 0 {
		t.Errorf("a stop word alone is no nearest wording, got %d", n)
	}
}

func TestSharedWord(t *testing.T) {
	if got := sharedWord("gate", "city gate guard"); got != "gate" {
		t.Errorf("got %q", got)
	}
	if got := sharedWord("old road", "the road guard of the"); got != "road" {
		t.Errorf("got %q", got)
	}
	if got := sharedWord("the", "the guard"); got != "" {
		t.Errorf("a stop word is no shared word, got %q", got)
	}
}

// A room that spawns a creature twice gets its failure line twice (6380's two
// Hull Wardens); the list holds the noun once.
func TestReadCollisions_ARepeatedLineIsOneRow(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.txt")
	line := "room 5: noun \"wardens\" stands for the creature Hull Warden; remove it\n"
	if err := os.WriteFile(p, []byte("## FAILURES (x)\n"+line+line), 0o644); err != nil {
		t.Fatal(err)
	}
	var n int
	got, err := readCollisions(p, map[int]string{5: "a"}, func(zone, id string, cols ...string) { n++ })
	if err != nil || got != 1 || n != 1 {
		t.Errorf("returned %d, wrote %d rows, err %v; want 1 and 1", got, n, err)
	}
}

func TestReadCollisions_OnlyTheFailuresSection(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.txt")
	body := "# header\n## FAILURES (x)\nroom 5: noun \"ox\" stands for the creature The Ox; remove it\nroom 6: noun \"cut flowers\" is item 1's full name \"Cut Flowers\": rename\n## INFORMATION\nroom 7: noun \"ring\" is item 2's short name \"ring\"\n"
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var got [][]string
	n, err := readCollisions(p, map[int]string{5: "a", 6: "b", 7: "c"}, func(zone, id string, cols ...string) {
		got = append(got, append([]string{zone, id}, cols...))
	})
	if err != nil || n != 2 || len(got) != 2 {
		t.Fatalf("n=%d rows=%v err=%v", n, got, err)
	}
	if got[0][4] != "creature rule" || got[1][4] != "item full name" || got[1][0] != "b" {
		t.Errorf("rows %v", got)
	}
}

// reportOne runs reportRoom on a hand-built room and returns each list's
// rows.
func reportOne(t *testing.T, r *rooms.Room, tagged map[string]bool) map[string][][]string {
	t.Helper()
	t.Cleanup(keywords.SeedKeywordsForTest())
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{1: {MobId: 1, Character: characters.Character{Name: "Wally Watchman"}}}, map[int]*mobs.Mob{}))
	got := map[string][][]string{}
	st := newStats()
	reportRoom("z", r, map[int]*rooms.Room{r.RoomId: r}, tagged, func(zone, id string, cols ...string) {
		got[id] = append(got[id], cols)
	}, st, map[string]bool{}, map[string]bool{})
	return got
}

func TestReportRoom_EachList(t *testing.T) {
	r := &rooms.Room{
		RoomId: 9,
		Description: "A small bedside table stands by the old gate. Wally Watchman waits. " +
			"The Market Cross rises beyond.",
		Nouns: map[string]string{
			"the gate":          "A gate. See the bell.",
			"the bell":          "A bell.",
			"the welcome stone": "Stone.",
			"table":             "A table.",
			"watchman":          "A man.",
			"the market cross":  "A cross.",
		},
		Containers: map[string]rooms.Container{"bedside table": {}},
		IdleMessages: []string{
			"The bell clangs.",
			"The welcome stone hums.",
		},
		SpawnInfo: []rooms.SpawnInfo{{MobId: 1}},
	}
	got := reportOne(t, r, map[string]bool{})

	// L1: every noun, with its group.
	groups := map[string]string{}
	for _, row := range got["L1-nouns"] {
		groups[row[2]] = row[5]
	}
	if groups["the gate"] != "1" || groups["the welcome stone"] != "3" || groups["the bell"] != "1" {
		t.Errorf("L1 groups %v", groups)
	}
	// L3: the welcome stone is only in an idle line; the bell is in a noun's text.
	unplaced := map[string]string{}
	for _, row := range got["L3-unplaced"] {
		unplaced[row[2]] = row[4]
	}
	if _, ok := unplaced["the bell"]; ok {
		t.Errorf("the bell is named in the gate's text, so it is placed: %v", unplaced)
	}
	if unplaced["the welcome stone"] != "yes" {
		t.Errorf("the welcome stone is named only in an idle line: %v", unplaced)
	}
	// L6: "table" is taken by the container, "watchman" by the creature's last word? No:
	// only a creature named exactly is left off, so just the table.
	left := map[string]string{}
	for _, row := range got["L6-leftoff"] {
		left[row[2]] = row[5]
	}
	if left["table"] != `container "bedside table"` || len(left) != 1 {
		t.Errorf("L6 %v", left)
	}
	// L8: "watchman" stands for Wally Watchman by its last word.
	if rows := got["L8-creatures"]; len(rows) != 1 || rows[0][2] != "watchman" || !strings.HasPrefix(rows[0][5], "stands for it: the last word") {
		t.Errorf("L8 %v", rows)
	}
	// L7: "Watchman" is capitalised mid-sentence; "Market Cross" follows a
	// sentence-initial article, so its capital is a name's, not the
	// sentence start's (the finder never holds the article).
	var words []string
	for _, row := range got["L7-capitalised"] {
		words = append(words, row[3])
	}
	if strings.Join(words, "|") != "Watchman|Market Cross" {
		t.Errorf("L7 words %v", words)
	}
}

func TestReportRoom_ALightThatWasATagIsNotNew(t *testing.T) {
	r := &rooms.Room{
		RoomId:       9,
		Description:  "A hall.",
		Nouns:        map[string]string{"the bell": "A bell.", "the drum": "A drum."},
		IdleMessages: []string{"The bell clangs and the drum beats."},
	}
	tagged := map[string]bool{tagKey(9, "idlemessages[0]", "bell"): true}
	got := reportOne(t, r, tagged)
	var words []string
	for _, row := range got["L2-lights"] {
		if row[2] == "idlemessages[0]" {
			words = append(words, row[3])
		}
	}
	if len(words) != 1 || words[0] != "drum" {
		t.Errorf("only the untagged idle light is new, got %v", words)
	}
}

// reportMobs is reportOne with the given creature names spawned in the room,
// one spec per distinct name (id 1 up); a name repeated is a repeated spawn.
func reportMobs(t *testing.T, r *rooms.Room, names ...string) map[string][][]string {
	t.Helper()
	t.Cleanup(keywords.SeedKeywordsForTest())
	specs := map[int]*mobs.Mob{}
	ids := map[string]int{}
	for _, n := range names {
		id, ok := ids[n]
		if !ok {
			id = len(ids) + 1
			ids[n] = id
			specs[id] = &mobs.Mob{MobId: mobs.MobId(id), Character: characters.Character{Name: n}}
		}
		r.SpawnInfo = append(r.SpawnInfo, rooms.SpawnInfo{MobId: id})
	}
	t.Cleanup(mobs.SeedMobsForTest(specs, map[int]*mobs.Mob{}))
	got := map[string][][]string{}
	reportRoom("z", r, map[int]*rooms.Room{r.RoomId: r}, map[string]bool{}, func(zone, id string, cols ...string) {
		got[id] = append(got[id], cols)
	}, newStats(), map[string]bool{}, map[string]bool{})
	return got
}

// L8's look_reaches_now is what actions.ResolveLook answers with the room's
// creatures present, never a rule re-derived here: a noun named in full beats
// a creature matched only by part of its name (owner 2026-12-07), and a
// creature named exactly beats the noun. The first three rows are the
// review's disputed ones (446 "gate", 6269 "the well", 6327 "foreman").
func TestReportRoom_L8ReachesNowIsWhatResolveLookAnswers(t *testing.T) {
	for _, c := range []struct{ noun, creature, relation, want string }{
		{"gate", "City Gate Guard", `shares the word "gate"`, `the noun "gate"`},
		{"the well", "A Well-Woman", `shares the word "well"`, `the noun "the well"`},
		{"foreman", "Camp-Foreman Bertt", `shares the word "foreman"`, `the noun "foreman"`},
		{"wally watchman", "Wally Watchman", `stands for it: its whole name`, `the creature "Wally Watchman"`},
		// 6392: the name is the noun's whole name, yet the creature lookup does not
		// match a hyphenated name, so look reaches the noun (the old column said
		// the creature).
		{"warden prime", "Warden-Prime", `stands for it: its whole name`, `the noun "warden prime"`},
	} {
		r := &rooms.Room{RoomId: 9, Description: "A yard.", Nouns: map[string]string{c.noun: "A thing."}}
		l8 := reportMobs(t, r, c.creature)["L8-creatures"]
		if len(l8) != 1 || l8[0][5] != c.relation || l8[0][6] != c.want {
			t.Errorf("%q beside %q: rows %v, want relation %q and look_reaches_now %q", c.noun, c.creature, l8, c.relation, c.want)
		}
	}
}

// A creature spawned twice is one creature name in the room: one L8 row per
// noun and name, not one per spawn.
func TestReportRoom_L8OneRowPerCreatureName(t *testing.T) {
	r := &rooms.Room{RoomId: 9, Description: "A pen.", Nouns: map[string]string{"mud": "Mud."}}
	if l8 := reportMobs(t, r, "Mud Boar", "Mud Boar")["L8-creatures"]; len(l8) != 1 {
		t.Errorf("two spawns of one name gave %d rows: %v", len(l8), l8)
	}
}

func TestReportRoom_ACapitalisedLightMidSentence(t *testing.T) {
	r := &rooms.Room{
		RoomId:      9,
		Description: "Beyond it lies the Drowned Lantern, and a drowned lantern hangs by the door.",
		Nouns:       map[string]string{"drowned lantern": "A lamp."},
	}
	got := reportOne(t, r, map[string]bool{})
	rows := got["L7-capitalised"]
	if len(rows) != 1 || rows[0][3] != "Drowned Lantern" || rows[0][5] != "yes" {
		t.Errorf("L7 %v", rows)
	}
}
