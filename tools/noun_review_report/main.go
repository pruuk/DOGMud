// Command noun_review_report measures what the 3n writing pass (Task 13) and
// the owner's review (Task 14) need, per zone (spec N3, N4, N5).
//
//	go run ./tools/noun_review_report -data _datafiles/world/dogmud -out C:/tmp/dogmud-3n-reports/task12
//
// It reads every room boot loads (boot's loader, rooms.RoomFilePattern, one
// zone folder at a time, the count checked against the files on disk) with
// the game data the checks load (devtools.LoadNounWorldData), and writes one
// TSV per zone and list under -out/<zone>/, a header-only list left out,
// plus -out/summary.txt (counts per list and zone, and the reconciliation
// with the counts the plan gives) and -out/items.tsv (list 9, the item-wide
// file). Every rule it applies is the game's own call: the finder
// (Room.TextNounSpans, PlacedNouns), the deck (NounButtonText, NounLeftOffDeck,
// LookObjectOfKey), the label fit (buttons.ShortLabel, FitsAsWritten) and the
// creature rule (rooms.NounStandsForCreature). What it adds are report
// heuristics, named where they are used: the nearest wording, the sentence
// share of a tag, the capitalised mid-sentence test, the lower-case-later
// test, the clash flag (a drafter hint: two nouns whose cut button text is
// alike, where the label guard compares the uncut text and reports none) and
// the master-lit test (masterLitSpans, what master's noun look lit).
//
// What `look` reaches with a creature present (L8's look_reaches_now) is not
// a heuristic: lookNow calls actions.ResolveLook.
//
// The lists:
//
//	L1-nouns        every noun: group (1 to 5 by rule A), rule A's text, its
//	                ShortLabel at six, whether it fits as written, a clash flag
//	L2-lights       a noun lit in an idle line or a noun's own text where no
//	                tag stood before (N3)
//	L3-unplaced     a noun the finder does not place in the description or
//	                a placed noun's text (Room.PlacedNouns), with the nearest
//	                wording
//	L4a-words       Task 11's "not a noun" and "partial" tagged words
//	L4b-sentences   every sentence that held a removed tag (N5)
//	L5-collisions   Task 9's failure lines
//	L6-leftoff      every noun the deck leaves out
//	L6b-leftoff-lit every left-out noun the finder still lights
//	L7-capitalised  every capitalised word lit mid-sentence
//	L8-creatures    every noun that stands for, or shares a word with, a
//	                creature the room spawns
//	items.tsv       every item noun's highlight, old exact match against the
//	                finder (N4)
package main

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/devtools"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// list is one report list: its file stem and header.
type list struct {
	id     string
	header string
}

// lists is every per-zone list, in the order the summary prints them.
var lists = []list{
	{`L1-nouns`, "zone\troom\tnoun\thidden\tleft_off\tgroup\trule_a_text\tshortlabel\tfits\tclash\tlabel"},
	{`L2-lights`, "zone\troom\tfield\tword\tnoun\town_text\tlit_on_master\tsentence"},
	{`L3-unplaced`, "zone\troom\tnoun\tleft_off\tidle_only\tnearest_wording\tkey_words_held\twhere\tsentence"},
	{`L4a-words`, "zone\troom\tfield\tcolour\ttext\tplaced\tmark\tsentence"},
	{`L4b-sentences`, "zone\troom\tfield\ttagged_words\ttag_count\ttag_share\tmostly_tag\tsentence"},
	{`L5-collisions`, "zone\troom\tkind\tnoun\tdetail"},
	{`L6-leftoff`, "zone\troom\tnoun\thidden\twhy\tlook_reaches\tlit_in_text\tnote"},
	{`L6b-leftoff-lit`, "zone\troom\tnoun\twhy\tlook_reaches\tlit_places\tfirst_place\tsentence\towner_mark_needed\tnote"},
	{`L7-capitalised`, "zone\troom\tfield\tword\tnoun\tlower_case_later\tsentence"},
	{`L8-creatures`, "zone\troom\tnoun\thidden\tcreature\trelation\tlook_reaches_now\tafter_removal"},
}

// zoneRows is the rows of one zone, per list id.
type zoneRows map[string][][]string

// roomText is one string a player reads in a room, as a report row sees it.
type roomText struct {
	field    string // "description", "idlemessages[3]", "nouns:key", "hidden:key"
	kind     string // "desc", "idle", "noun", "hidden"
	body     string
	owner    string // the noun key of a noun or hidden text
	tagRoom  int    // the room whose Task 11 rows describe this text
	tagField string // the field name in those rows
}

// main reads the flags and runs the report.
func main() {
	data := flag.String("data", "_datafiles/world/dogmud", "data root (rooms/, mobs/, items/)")
	out := flag.String("out", "", "folder the report is written to (one folder per zone)")
	tags := flag.String("tags", "C:/tmp/dogmud-3n-reports/task11-tags.tsv", "Task 11's tag report")
	collisions := flag.String("collisions", "C:/tmp/dogmud-3n-reports/task9-collisions.txt", "Task 9's collision list")
	idleOnly := flag.String("idle-only", "C:/tmp/dogmud-3n-reports/task10b-idle-only.txt", "Task 10b's list of nouns named only in an idle line (for the reconciliation)")
	flag.Parse()
	if *out == `` {
		fmt.Fprintln(os.Stderr, "noun_review_report: -out is required")
		os.Exit(2)
	}
	if err := run(*data, *out, *tags, *collisions, *idleOnly); err != nil {
		fmt.Fprintln(os.Stderr, "noun_review_report:", err)
		os.Exit(1)
	}
}

// run loads the world, reads Task 11's and Task 9's files, reports every
// room, and writes the lists, the item file and the summary under outDir.
func run(data, outDir, tagsPath, collisionsPath, idleOnlyPath string) error {
	absData, err := filepath.Abs(data)
	if err != nil {
		return err
	}
	data = filepath.ToSlash(absData)
	mudlog.SetupLogger(nil, "LOW", "", false)
	if err := devtools.PointWorldAt(data); err != nil {
		return err
	}
	restore, err := devtools.LoadNounWorldData(data)
	if err != nil {
		return err
	}
	defer restore()

	zones, err := devtools.NounWorldZones(data)
	if err != nil {
		return err
	}
	world := map[int]*rooms.Room{}
	roomZone := map[int]string{}
	zoneIds := map[string][]int{}
	totalOnDisk := 0
	for _, z := range zones {
		loaded, onDisk, err := devtools.LoadNounZoneRooms(data, z)
		if err != nil {
			return err
		}
		if len(loaded) != onDisk {
			return fmt.Errorf("zone %s: boot's loader read %d rooms, %d room files match %q on disk", z, len(loaded), onDisk, rooms.RoomFilePattern)
		}
		totalOnDisk += onDisk
		for id, r := range loaded {
			if _, dup := world[id]; dup {
				return fmt.Errorf("room %d is in two zones", id)
			}
			world[id] = r
			roomZone[id] = z
			zoneIds[z] = append(zoneIds[z], id)
		}
		slices.Sort(zoneIds[z])
	}

	rows := map[string]zoneRows{}
	add := func(zone, listID string, cols ...string) {
		if rows[zone] == nil {
			rows[zone] = zoneRows{}
		}
		rows[zone][listID] = append(rows[zone][listID], cols)
	}

	tagged, err := readTags(tagsPath, add)
	if err != nil {
		return err
	}
	collisionRows, err := readCollisions(collisionsPath, roomZone, add)
	if err != nil {
		return err
	}

	st := newStats()
	idleLitNouns := map[string]bool{} // "room|key": lit in an idle line (own or borrowed)
	unplaced := map[string]bool{}     // "room|key"
	for _, z := range zones {
		for _, id := range zoneIds[z] {
			r := world[id]
			reportRoom(z, r, world, tagged, add, st, idleLitNouns, unplaced)
		}
	}

	if err := reportItems(outDir, st); err != nil {
		return err
	}
	if err := writeZones(outDir, zones, rows); err != nil {
		return err
	}
	return writeSummary(outDir, zones, rows, st, totalOnDisk, len(world), collisionRows, idleLitNouns, unplaced, idleOnlyPath)
}

// ---- inputs: Task 11's tag report and Task 9's collision list ----

// tagKey identifies a text a Task 11 row removed a tag from.
func tagKey(room int, field, text string) string {
	return fmt.Sprintf("%d|%s|%s", room, field, util.NounFold(text))
}

// readTags reads Task 11's report: the set of (room, field, tagged words) it
// removed (a lit span over those words was a tag already, never new), and
// lists 4a and 4b.
func readTags(path string, add func(zone, listID string, cols ...string)) (map[string]bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tagged := map[string]bool{}
	type sent struct {
		zone, room, field, sentence string
		words                       []string
	}
	var order []string
	groups := map[string]*sent{}
	for i, line := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
		if i == 0 {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 8 {
			return nil, fmt.Errorf("%s:%d: %d columns, want 8", path, i+1, len(f))
		}
		room, err := strconv.Atoi(f[1])
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, i+1, err)
		}
		tagged[tagKey(room, f[2], f[4])] = true
		if f[5] == `not a noun` || f[5] == `partial` {
			add(f[0], `L4a-words`, f...)
		}
		k := strings.Join([]string{f[0], f[1], f[2], f[7]}, "\x00")
		if groups[k] == nil {
			groups[k] = &sent{zone: f[0], room: f[1], field: f[2], sentence: f[7]}
			order = append(order, k)
		}
		groups[k].words = append(groups[k].words, f[4])
	}
	for _, k := range order {
		g := groups[k]
		total := len(strings.Fields(g.sentence))
		tw := 0
		for _, w := range g.words {
			tw += len(strings.Fields(w))
		}
		share := 0.0
		if total > 0 {
			share = float64(tw) / float64(total)
		}
		mostly := ``
		if share >= 0.5 {
			mostly = `yes`
		}
		add(g.zone, `L4b-sentences`, g.zone, g.room, g.field, strings.Join(g.words, ` | `), strconv.Itoa(len(g.words)), fmt.Sprintf("%.2f", share), mostly, g.sentence)
	}
	return tagged, nil
}

// collisionLine is one failure line of Task 9's list.
var collisionLine = regexp.MustCompile(`^room (\d+): noun "([^"]*)" (.*)$`)

// readCollisions reads the FAILURES section of Task 9's list into list 5 and
// returns how many rows it wrote.
func readCollisions(path string, roomZone map[int]string, add func(zone, listID string, cols ...string)) (int, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	in, n := false, 0
	seen := map[string]bool{} // a room that spawns a creature twice repeats its line
	for line := range strings.SplitSeq(string(b), "\n") {
		if strings.HasPrefix(line, `## `) {
			in = strings.HasPrefix(line, `## FAILURES`)
			continue
		}
		if !in {
			continue
		}
		m := collisionLine.FindStringSubmatch(line)
		if m == nil || seen[line] {
			continue
		}
		seen[line] = true
		room, _ := strconv.Atoi(m[1])
		zone, ok := roomZone[room]
		if !ok {
			return 0, fmt.Errorf("%s: room %d is in no zone", path, room)
		}
		kind := `item full name`
		if strings.HasPrefix(m[3], `stands for the creature`) {
			kind = `creature rule`
		}
		add(zone, `L5-collisions`, zone, m[1], kind, m[2], m[3])
		n++
	}
	return n, nil
}

// ---- per room ----

// stats are the counts the summary reconciles.
type stats struct {
	nouns           int             // non-alias, non-hidden nouns in L1
	hiddenNouns     int             // hidden nouns in L1
	groups          [6]int          // visible nouns per group (index 1 to 5)
	hiddenGroups    [6]int          // hidden nouns per group
	noFitShown      int             // shown (not left off) nouns, hidden included, that do not fit as written
	noFitVisible    int             // the same, visible only
	clashRooms      map[int]bool    // rooms with a clash
	clashNouns      int             // nouns in a clash
	lights          int             // L2 rows
	lightsNoun      int             // of them, in a noun's own text
	lightsNewNoun   int             // of those, not lit on master (masterLitSpans)
	lightsHidden    int             // of the L2 rows, in a hidden noun's text
	lightsNewHidden int             // of those, not lit on master
	hyphenBreak     []string        // visible group 1 nouns that fit only by a break after a written hyphen ("room|key")
	unplacedList    int             // L3 rows, not left off
	unplacedLeft    int             // L3 rows, left off
	idleOnlyRows    int             // L3 rows lit only in an idle line
	leftOff         int             // L6 rows, visible
	leftOffHidden   int             // L6 rows, hidden
	leftOffLit      int             // L6b rows
	leftOffLitExit  int             // L6b rows reaching an exit
	capital         int             // L7 rows
	capitalLower    int             // L7 rows with the lower case form later
	creatureStands  int             // L8 stands-for rows
	creatureShares  int             // L8 shares-a-word rows
	creatureWords   map[string]int  // distinct mob words shared, by word
	standsNouns     map[string]bool // "room|key" of nouns standing for a creature
	sharesNouns     map[string]bool // "room|key" of nouns sharing a word with a creature
	itemRows        [][]string
	itemsWithNouns  int
	itemGain        int
	itemLoss        int
}

// newStats is an empty set of counts.
func newStats() *stats {
	return &stats{clashRooms: map[int]bool{}, creatureWords: map[string]int{}, standsNouns: map[string]bool{}, sharesNouns: map[string]bool{}}
}

// capText is s as the deck capitalises a button's text
// (messaging.CapitalizeStart).
func capText(s string) string { return messaging.CapitalizeStart(s) }

// fitsText reads the deck's own fit check (buttons.FitsAsWritten).
func fitsText(s string) bool { return buttons.FitsAsWritten(capText(s), buttons.NarrowestCellChars) }

// cutsText reports whether the deck's ShortLabel cuts s with an ellipsis.
func cutsText(s string) bool {
	return strings.Contains(buttons.ShortLabel(capText(s), buttons.NarrowestCellChars), buttons.LabelEllipsis)
}

// groupOf is the spec's rule A group of a noun key: 1 whole words fit, 2 one
// word broken, 3 fits as the last word whole, 4 as the last word broken, 5 cut
// even then.
func groupOf(text string) int {
	switch {
	case fitsText(text):
		return 1
	case !cutsText(text):
		return 2
	}
	words := strings.Fields(text)
	if len(words) < 2 {
		return 5
	}
	last := words[len(words)-1]
	switch {
	case fitsText(last):
		return 3
	case !cutsText(last):
		return 4
	}
	return 5
}

// yn is "yes" for true and an empty cell for false.
func yn(b bool) string {
	if b {
		return `yes`
	}
	return ``
}

// oneLine is s with each run of white space as one space.
func oneLine(s string) string { return strings.Join(strings.Fields(s), ` `) }

// roomTexts is every text of r a player reads and the finder lights, with
// the room an idle set is borrowed from.
func roomTexts(r *rooms.Room, world map[int]*rooms.Room) []roomText {
	out := []roomText{{field: `description`, kind: `desc`, body: r.Description, tagRoom: r.RoomId, tagField: `description`}}
	keys := make([]string, 0, len(r.Nouns))
	for k, v := range r.Nouns {
		if !strings.HasPrefix(v, `:`) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		out = append(out, roomText{field: `nouns:` + k, kind: `noun`, body: r.Nouns[k], owner: k, tagRoom: r.RoomId, tagField: `nouns:` + k})
	}
	for _, k := range r.HiddenNounKeys() {
		out = append(out, roomText{field: `hidden:` + k, kind: `hidden`, body: r.HiddenNouns[k].Description, owner: k, tagRoom: r.RoomId, tagField: `hidden:` + k})
	}
	src, set := r, r.IdleMessages
	suffix := ``
	if len(set) > 0 {
		if id, err := strconv.Atoi(set[0]); err == nil {
			// A first line holding a room id borrows that room's set (the idle
			// hook, NewRound_UserRoundTick.go).
			set, suffix = nil, fmt.Sprintf(` (borrowed from %d)`, id)
			if t := world[id]; t != nil && id != r.RoomId {
				src, set = t, t.IdleMessages
			}
		}
	}
	for i, m := range set {
		if m == `` {
			continue
		}
		f := fmt.Sprintf(`idlemessages[%d]`, i)
		out = append(out, roomText{field: f + suffix, kind: `idle`, body: m, tagRoom: src.RoomId, tagField: f})
	}
	return out
}

// wordRun is a word of room text, an apostrophe inside it included.
var wordRun = regexp.MustCompile(`[A-Za-z0-9]+(?:['’][A-Za-z0-9]+)*`)

// wordForm is a word as the nearest-wording search compares it: lower case,
// a possessive "s" and apostrophes dropped.
func wordForm(w string) string {
	w = strings.ToLower(w)
	w = strings.TrimSuffix(strings.TrimSuffix(w, `'s`), `’s`)
	return strings.NewReplacer(`'`, ``, `’`, ``).Replace(w)
}

// sameWord reports whether two word forms are one word, or one noun in two
// numbers (util.NounNumberVariants).
func sameWord(a, b string) bool {
	return a == b || slices.Contains(util.NounNumberVariants(a), b) || slices.Contains(util.NounNumberVariants(b), a)
}

// stopWords are the words that are never a nearest wording or a shared word
// on their own.
var stopWords = map[string]bool{`of`: true, `the`: true, `a`: true, `an`: true, `and`: true, `in`: true, `on`: true, `to`: true, `at`: true, `by`: true, `for`: true, `with`: true}

// nearest is the longest run of consecutive words of key that one text holds
// in order (a report heuristic: the room text's nearest wording to a key the
// finder does not place). It returns the run as written, its length, and the
// run's byte span in body.
func nearest(key string, body string) (run string, n, start, end int) {
	kw := strings.Fields(util.NounFold(items.NameWithoutArticle(key)))
	for i := range kw {
		kw[i] = wordForm(kw[i])
	}
	locs := wordRun.FindAllStringIndex(body, -1)
	for i := range locs {
		for j := range kw {
			l := 0
			for i+l < len(locs) && j+l < len(kw) && sameWord(wordForm(body[locs[i+l][0]:locs[i+l][1]]), kw[j+l]) {
				l++
			}
			if l == 1 && stopWords[kw[j]] {
				continue
			}
			if l > n {
				n, start, end = l, locs[i][0], locs[i+l-1][1]
			}
		}
	}
	if n > 0 {
		run = oneLine(body[start:end])
	}
	return run, n, start, end
}

// midSentence reports whether the text before start does not end a sentence:
// the previous character (past white space, quotes, brackets and tags) is
// neither the text's start nor ".", "!" or "?".
func midSentence(text string, start int) bool {
	i := start - 1
	for i >= 0 {
		switch c := text[i]; c {
		case ' ', '\t', '\n', '\r', '"', '\'', '(', '[', '*':
			i--
			continue
		case '>':
			if j := strings.LastIndexByte(text[:i], '<'); j >= 0 {
				i = j - 1
				continue
			}
		}
		break
	}
	if i < 0 {
		return false
	}
	return !strings.ContainsRune(`.!?`, rune(text[i]))
}

// lowerLater reports whether the words of text[start:end] are spelled in
// lower case, at word boundaries, later in text, after the span (a report
// heuristic: the exact lower-case spelling, no hyphen or space variant).
func lowerLater(text string, start, end int) bool {
	want := strings.ToLower(text[start:end])
	if want == text[start:end] {
		return false
	}
	for from := end; from <= len(text); {
		i := strings.Index(text[from:], want)
		if i < 0 {
			return false
		}
		i += from
		j := i + len(want)
		if (i == 0 || !isLetter(text, i-1)) && (j >= len(text) || !isLetter(text, j)) {
			return true
		}
		from = i + 1
	}
	return false
}

// masterLitSpans are the byte ranges of body that master's noun look lit
// (internal/usercommands/look.go on origin/master, the `You look at the`
// block): for each key of the room's nouns, aliases included, the key's first
// byte-for-byte occurrence, case-sensitive, no word boundary, once. Keys are
// taken in sorted order (master ranged over the map); a key that sits inside
// another's lit text, which only master's tag insertion could move, is not
// modelled.
func masterLitSpans(body string, nouns map[string]string) [][2]int {
	var spans [][2]int
	for _, k := range slices.Sorted(maps.Keys(nouns)) {
		if k == `` {
			continue
		}
		if i := strings.Index(body, k); i >= 0 {
			spans = append(spans, [2]int{i, i + len(k)})
		}
	}
	return spans
}

// masterLit reports whether one of spans holds [start, end).
func masterLit(spans [][2]int, start, end int) bool {
	return slices.ContainsFunc(spans, func(s [2]int) bool { return s[0] <= start && end <= s[1] })
}

// isLetter reports whether text[i] is part of a word: a letter, digit or
// apostrophe (a byte of a multi-byte rune is read as its rune).
func isLetter(text string, i int) bool {
	r, _ := utf8.DecodeRuneInString(text[i:])
	if text[i] >= 0x80 {
		// a continuation byte: back up to the rune start
		for k := i; k >= 0 && k > i-4; k-- {
			if utf8.RuneStart(text[k]) {
				r, _ = utf8.DecodeRuneInString(text[k:])
				break
			}
		}
	}
	return unicode.IsLetter(r) || unicode.IsDigit(r) || text[i] == '\''
}

// reportRoom adds room r's rows to every list through add, and its counts to
// st. idleLit and unplacedSet collect "room|key" for the summary's
// reconciliation with Task 10b's idle-only list.
func reportRoom(zone string, r *rooms.Room, world map[int]*rooms.Room, tagged map[string]bool, add func(zone, listID string, cols ...string), st *stats, idleLit, unplacedSet map[string]bool) {
	room := strconv.Itoa(r.RoomId)
	figures := r.SpawnedMobNames()
	texts := roomTexts(r, world)
	placed := r.PlacedNouns()
	seer := &characters.Character{}
	for _, k := range r.HiddenNounKeys() {
		seer.AddDiscovery(r.RoomId, k)
	}

	keys := make([]string, 0, len(r.Nouns))
	for k, v := range r.Nouns {
		if !strings.HasPrefix(v, `:`) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	hidden := r.HiddenNounKeys()

	// What the finder lights in each text, by noun, for lists 3, 6b, 7.
	type lit struct {
		t    roomText
		span rooms.NounSpan
	}
	var lights []lit
	for _, t := range texts {
		for _, s := range r.TextNounSpans(t.body) {
			lights = append(lights, lit{t, s})
		}
	}

	// L2 and L7: each lit span.
	for _, l := range lights {
		word := oneLine(l.t.body[l.span.Start:l.span.End])
		sentence := devtools.SentenceAround(l.t.body, l.span.Start, l.span.End)
		if l.t.kind == `idle` {
			idleLit[room+`|`+l.span.Key] = true
		}
		if l.t.kind != `desc` && !tagged[tagKey(l.t.tagRoom, l.t.tagField, word)] {
			own, old := ``, ``
			if l.t.kind == `noun` || l.t.kind == `hidden` {
				own = yn(l.span.Key == l.t.owner)
				old = yn(masterLit(masterLitSpans(l.t.body, r.Nouns), l.span.Start, l.span.End))
			}
			add(zone, `L2-lights`, zone, room, l.t.field, word, l.span.Key, own, old, sentence)
			st.lights++
			switch l.t.kind {
			case `noun`:
				st.lightsNoun++
				if old == `` {
					st.lightsNewNoun++
				}
			case `hidden`:
				st.lightsHidden++
				if old == `` {
					st.lightsNewHidden++
				}
			}
		}
		if first, _ := utf8.DecodeRuneInString(l.t.body[l.span.Start:]); unicode.IsUpper(first) && midSentence(l.t.body, l.span.Start) {
			later := lowerLater(l.t.body, l.span.Start, l.span.End)
			add(zone, `L7-capitalised`, zone, room, l.t.field, word, l.span.Key, yn(later), sentence)
			st.capital++
			if later {
				st.capitalLower++
			}
		}
	}

	// L1: every noun, visible then hidden.
	type shownNoun struct {
		key    string
		hidden bool
	}
	var all []shownNoun
	for _, k := range keys {
		all = append(all, shownNoun{k, false})
	}
	for _, k := range hidden {
		all = append(all, shownNoun{k, true})
	}
	byText := map[string][]string{}
	leftOff := map[string]bool{}
	for _, n := range all {
		leftOff[n.key] = r.NounLeftOffDeck(nil, n.key, figures)
		if !leftOff[n.key] {
			t := buttons.ShortLabel(capText(r.NounButtonText(n.key)), buttons.NarrowestCellChars)
			byText[t] = append(byText[t], n.key)
		}
	}
	for _, n := range all {
		text := items.NameWithoutArticle(n.key)
		g := groupOf(text)
		shortRaw := buttons.ShortLabel(capText(text), buttons.NarrowestCellChars)
		short := strings.ReplaceAll(shortRaw, "\n", ` / `)
		fits := fitsText(text)
		if g == 1 && !n.hidden && strings.Contains(shortRaw, "-\n") {
			st.hyphenBreak = append(st.hyphenBreak, room+`|`+n.key)
		}
		clash := ``
		if !leftOff[n.key] {
			// A clash is two nouns whose buttons read alike once cut (a report
			// heuristic: the spec's "two nouns in one room alike", 5904
			// "cloister bench" and "cloister columns" both cut to "Clois- /
			// ter..."). The label guard compares the uncut text, so it reports
			// none of these.
			if same := byText[buttons.ShortLabel(capText(r.NounButtonText(n.key)), buttons.NarrowestCellChars)]; len(same) > 1 {
				var others []string
				for _, o := range same {
					if o != n.key {
						others = append(others, o)
					}
				}
				clash = strings.Join(others, ` | `)
				st.clashRooms[r.RoomId] = true
				st.clashNouns++
			}
			if !buttons.FitsAsWritten(capText(r.NounButtonText(n.key)), buttons.NarrowestCellChars) {
				st.noFitShown++
				if !n.hidden {
					st.noFitVisible++
				}
			}
		}
		if n.hidden {
			st.hiddenNouns++
			st.hiddenGroups[g]++
		} else {
			st.nouns++
			st.groups[g]++
		}
		add(zone, `L1-nouns`, zone, room, n.key, yn(n.hidden), yn(leftOff[n.key]), strconv.Itoa(g), text, short, yn(fits), clash, r.NounLabels[n.key])
	}

	// L3: visible nouns the finder does not place.
	for _, k := range keys {
		if placed[k] {
			continue
		}
		var best struct {
			run   string
			n     int
			where string
			sent  string
		}
		for _, t := range texts {
			if t.owner == k && (t.kind == `noun`) {
				continue
			}
			run, n, s, e := nearest(k, t.body)
			if n > best.n {
				best.run, best.n, best.where, best.sent = run, n, t.field, devtools.SentenceAround(t.body, s, e)
			}
		}
		idleOnly := idleLit[room+`|`+k]
		unplacedSet[room+`|`+k] = true
		if leftOff[k] {
			st.unplacedLeft++
		} else {
			st.unplacedList++
		}
		if idleOnly {
			st.idleOnlyRows++
		}
		held := ``
		if best.n > 0 {
			held = fmt.Sprintf("%d/%d", best.n, len(strings.Fields(util.NounFold(items.NameWithoutArticle(k)))))
		}
		add(zone, `L3-unplaced`, zone, room, k, yn(leftOff[k]), yn(idleOnly), best.run, held, best.where, best.sent)
	}

	// L6 and L6b: the nouns the deck leaves out.
	for _, n := range all {
		if !leftOff[n.key] {
			continue
		}
		why, reaches := ``, ``
		if obj := r.LookObjectOfKey(nil, n.key); obj.Kind != rooms.LookNoObject {
			switch obj.Kind {
			case rooms.LookSealedCrateAt:
				why, reaches = `shadowed by the sealed crate`, `sealed crate`
			case rooms.LookContainerAt:
				why, reaches = `shadowed by a container`, `container "`+obj.Name+`"`
			case rooms.LookExitAt:
				why, reaches = `shadowed by an exit`, `exit "`+obj.Name+`"`
			}
		}
		for _, f := range figures {
			if rooms.NamedExactly(f, n.key) {
				if why != `` {
					why += `; and named exactly like `
				} else {
					why = `named exactly like `
				}
				why += `a spawned creature ("` + f + `")`
				if reaches == `` {
					reaches = `creature "` + f + `"`
				}
				break
			}
		}
		var places []string
		var first lit
		for _, l := range lights {
			if l.span.Key == n.key && (l.t.kind == `desc` || l.t.kind == `idle`) {
				if len(places) == 0 {
					first = l
				}
				places = append(places, l.t.field)
			}
		}
		note := ``
		if r.RoomId == 468 && n.key == `portal` {
			note = `TestThornwallTemplePortalLeadsBackToEsk (internal/guards/esk_return_portal_test.go) requires the noun "portal": removing it changes that guard (the owner's call)`
		}
		add(zone, `L6-leftoff`, zone, room, n.key, yn(n.hidden), why, reaches, yn(len(places) > 0), note)
		if n.hidden {
			st.leftOffHidden++
		} else {
			st.leftOff++
		}
		if len(places) > 0 && !n.hidden {
			exit := strings.HasPrefix(reaches, `exit`)
			add(zone, `L6b-leftoff-lit`, zone, room, n.key, why, reaches, strings.Join(places, `, `), places[0], devtools.SentenceAround(first.t.body, first.span.Start, first.span.End), yn(exit), note)
			st.leftOffLit++
			if exit {
				st.leftOffLitExit++
			}
		}
	}

	// L8: nouns that stand for, or share a word with, a creature the room spawns.
	// A creature spawned twice is one name in the room, so one row.
	creatures := slices.Compact(slices.Sorted(slices.Values(figures)))
	for _, n := range all {
		for _, f := range creatures {
			form := rooms.NameForm(n.key)
			var relation string
			stands := rooms.NounStandsForCreature(n.key, f)
			if stands {
				switch whole := rooms.NameForm(f); {
				case form == whole:
					relation = `stands for it: its whole name`
				case util.NounsDifferOnlyByNumber(form, whole):
					relation = `stands for it: its whole name, other number`
				case form == lastWord(whole):
					relation = `stands for it: the last word of its name`
				default:
					relation = `stands for it: the last word of its name, other number`
				}
				st.creatureStands++
				st.standsNouns[room+`|`+n.key] = true
			} else if w := sharedWord(form, rooms.NameForm(f)); w != `` {
				relation = `shares the word "` + w + `"`
				st.creatureShares++
				st.sharesNouns[room+`|`+n.key] = true
				st.creatureWords[w]++
			} else {
				continue
			}
			reaches := lookNow(r, n.key, creatures)
			after := ``
			if stands {
				after = reachesWithout(r, seer, n.key)
			}
			add(zone, `L8-creatures`, zone, room, n.key, yn(n.hidden), f, relation, reaches, after)
		}
	}
}

// lastWord is the last space-separated word of s.
func lastWord(s string) string {
	w := strings.Fields(s)
	if len(w) == 0 {
		return ``
	}
	return w[len(w)-1]
}

// sharedWord is a word, other than a stop word, that the noun form and the
// creature's name form both hold.
func sharedWord(noun, creature string) string {
	cw := strings.Fields(creature)
	for w := range strings.FieldsSeq(noun) {
		if !stopWords[w] && slices.Contains(cw, w) {
			return w
		}
	}
	return ``
}

// lookMobIdBase and lookUserId number the fixture's creatures and seer: far
// above any instance the loaded world holds.
const (
	lookMobIdBase = 900000
	lookUserId    = 899999
)

// lookNow is what `look <key>` reaches in room r with the given creatures
// standing in it, by the game's own resolver (actions.ResolveLook, then the
// noun step the deck's line check reads, Room.FindLookNoun), never a rule
// re-derived here. The room is a lit copy of r's nouns, containers and exits
// seen by a player who has found r's hidden nouns; a creature named only by
// part of its name gives way to a noun named in full inside ResolveLook.
func lookNow(r *rooms.Room, key string, figures []string) string {
	room := &rooms.Room{
		RoomId: r.RoomId, Nouns: r.Nouns, HiddenNouns: r.HiddenNouns,
		Containers: r.Containers, Exits: r.Exits,
		SkyLight: rooms.SkyLightPtr(0), Lamp: rooms.LampPtr(90),
	}
	for i, name := range figures {
		id := lookMobIdBase + i
		mc := characters.New()
		mc.Name, mc.RoomId, mc.Health = name, r.RoomId, 100
		mc.HealthMax.Value = 100
		m := &mobs.Mob{InstanceId: id, Character: *mc}
		m.Character.MobInstanceId = id
		mobs.SetInstanceForTest(id, m)
		defer mobs.SetInstanceForTest(id, nil)
		room.AddMob(id)
	}
	// A test record is the one way to a player whose sight machinery is whole.
	u := users.NewTestUser(lookUserId, `looker`, `Looker`, uint64(lookUserId))
	u.Character.RoomId = r.RoomId
	for _, k := range r.HiddenNounKeys() {
		u.Character.AddDiscovery(r.RoomId, k)
	}
	res := actions.ResolveLook(actions.NewUserActorInRoom(u, room), rooms.TrimLookFiller(key))
	switch res.Kind {
	case actions.LookCreature:
		return `the creature "` + res.Target.GetName() + `"`
	case actions.LookOther:
		switch res.Object.Kind {
		case rooms.LookSealedCrateAt:
			return `the sealed crate`
		case rooms.LookContainerAt:
			return `the container "` + res.Object.Name + `"`
		}
		if got, _, hidden := room.FindLookNoun(u.Character, res.LookAt); got != `` {
			if hidden {
				return `the hidden noun "` + got + `"`
			}
			return `the noun "` + got + `"`
		}
		return `nothing in the room`
	case actions.LookExit, actions.LookExitLocked, actions.LookExitShapes, actions.LookExitTooDark:
		return `the exit "` + res.ExitName + `"`
	}
	return fmt.Sprintf(`look kind %d (the fixture's seer cannot look)`, res.Kind)
}

// reachesWithout is what `look <key>` reaches once the noun key is removed
// from the room, on room data alone (the creature itself, when present, is
// not data).
func reachesWithout(r *rooms.Room, seer *characters.Character, key string) string {
	rc := &rooms.Room{RoomId: r.RoomId, Nouns: map[string]string{}, HiddenNouns: r.HiddenNouns}
	for k, v := range r.Nouns {
		if k != key {
			rc.Nouns[k] = v
		}
	}
	if got, _, h := rc.FindLookNoun(seer, rooms.TrimLookFiller(key)); got != `` {
		if h {
			return `the hidden noun "` + got + `"`
		}
		return `the noun "` + got + `"`
	}
	return `no noun (the creature, if present)`
}

// ---- the item-wide file (N4) ----

// reportItems lists, for every item with nouns, whether its description
// lights each noun under the old exact match (look.go before 3n: the key's
// first byte-for-byte occurrence, no word boundary, case-sensitive) and under
// the finder (rooms.HighlightItemNouns), with the word each lights.
func reportItems(outDir string, st *stats) error {
	specs := items.GetAllItemSpecs()
	slices.SortFunc(specs, func(a, b items.ItemSpec) int { return a.ItemId - b.ItemId })
	for _, sp := range specs {
		if len(sp.Nouns) == 0 {
			continue
		}
		st.itemsWithNouns++
		itm := items.New(sp.ItemId)
		desc := itm.GetLongDescription()
		keys := make([]string, 0, len(sp.Nouns))
		for k := range sp.Nouns {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			oldWord := ``
			if i := strings.Index(desc, k); i >= 0 {
				a, b := i, i+len(k)
				for a > 0 && isLetter(desc, a-1) {
					a--
				}
				for b < len(desc) && isLetter(desc, b) {
					b++
				}
				oldWord = desc[a:b]
			}
			newWord := ``
			lit := rooms.HighlightItemNouns(desc, map[string]string{k: sp.Nouns[k]})
			if lit != desc {
				const open, closeTag = `<ansi fg="noun">`, `</ansi>`
				if _, rest, ok := strings.Cut(lit, open); ok {
					if word, _, ok := strings.Cut(rest, closeTag); ok {
						newWord = word
					}
				}
			}
			change := `same`
			switch {
			case oldWord != `` && newWord == ``:
				change = `loses`
				st.itemLoss++
			case oldWord == `` && newWord != ``:
				change = `gains`
				st.itemGain++
			case oldWord != `` && newWord != `` && oldWord != newWord:
				change = `moves`
			case oldWord == `` && newWord == ``:
				change = `neither`
			}
			st.itemRows = append(st.itemRows, []string{strconv.Itoa(sp.ItemId), sp.Name, k, oneLine(oldWord), oneLine(newWord), change, devtools.SentenceAround(desc, max(strings.Index(desc, k), 0), max(strings.Index(desc, k), 0)+len(k))})
		}
	}
	return writeTSV(filepath.Join(outDir, `items.tsv`), "item\tname\tnoun\told_exact_lights\tfinder_lights\tchange\tsentence", st.itemRows)
}

// ---- output ----

// clean is s as one TSV cell: no tab or line break.
func clean(s string) string { return strings.NewReplacer("\t", ` `, "\n", ` `, "\r", ``).Replace(s) }

// writeTSV writes a header line and the rows to path, making its folder.
func writeTSV(path, header string, rows [][]string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var sb strings.Builder
	sb.WriteString(header + "\n")
	for _, r := range rows {
		for i := range r {
			r[i] = clean(r[i])
		}
		sb.WriteString(strings.Join(r, "\t") + "\n")
	}
	return os.WriteFile(path, []byte(sb.String()), 0o644)
}

// writeZones writes each zone's lists that hold rows (a list with none is not
// written; the summary shows its zero).
func writeZones(outDir string, zones []string, rows map[string]zoneRows) error {
	for _, z := range zones {
		for _, l := range lists {
			rs := rows[z][l.id]
			if len(rs) == 0 {
				continue
			}
			if err := writeTSV(filepath.Join(outDir, z, l.id+`.tsv`), l.header, rs); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeSummary prints and writes summary.txt: the rows per list and zone, and
// each count beside the figure the plan gives for it.
func writeSummary(outDir string, zones []string, rows map[string]zoneRows, st *stats, onDisk, loaded int, collisionRows int, idleLit, unplaced map[string]bool, idleOnlyPath string) error {
	var sb strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&sb, format+"\n", a...) }

	p("noun_review_report: %d zones, %d rooms loaded, %d room files on disk matching %q", len(zones), loaded, onDisk, rooms.RoomFilePattern)
	p("")
	p("Rows per list and zone (zones with no rows in any list are omitted):")
	head := []string{`zone`}
	for _, l := range lists {
		head = append(head, strings.SplitN(l.id, `-`, 2)[0])
	}
	p("%s", strings.Join(head, "\t"))
	totals := make([]int, len(lists))
	for _, z := range zones {
		line := []string{z}
		any := false
		for i, l := range lists {
			n := len(rows[z][l.id])
			totals[i] += n
			if n > 0 {
				any = true
			}
			line = append(line, strconv.Itoa(n))
		}
		if any {
			p("%s", strings.Join(line, "\t"))
		}
	}
	tl := []string{`TOTAL`}
	for _, n := range totals {
		tl = append(tl, strconv.Itoa(n))
	}
	p("%s", strings.Join(tl, "\t"))
	p("")

	groups25 := st.groups[2] + st.groups[3] + st.groups[4] + st.groups[5]
	p("L1 groups (rule A, fits as written, visible nouns; the spec's table, measured 2026-12-08: 1: 2,046, 2: 654, 3: 271, 4: 136, 5: 2, total 3,109):")
	p("  visible %d = %d + %d + %d + %d + %d (groups 1 to 5)", st.nouns, st.groups[1], st.groups[2], st.groups[3], st.groups[4], st.groups[5])
	p("  hidden %d = %d + %d + %d + %d + %d", st.hiddenNouns, st.hiddenGroups[1], st.hiddenGroups[2], st.hiddenGroups[3], st.hiddenGroups[4], st.hiddenGroups[5])
	p("  groups 2 to 5, visible: %d; the first count (before the fit-as-written rule) was 1,072, and the %d nouns between are the break-after-a-written-hyphen nouns that FitsAsWritten fits (\"Lean- / to\"), group 1 here, group 2 then: %s", groups25, len(st.hyphenBreak), strings.Join(st.hyphenBreak, ", "))
	p("  shown nouns (not left off) that do not fit as written, hidden included: %d (the label guard's count: 1,058); visible only: %d", st.noFitShown, st.noFitVisible)
	clashRooms := slices.Sorted(maps.Keys(st.clashRooms))
	p("  clash (a drafter hint: two nouns whose CUT button text is alike): %d nouns in %d rooms %v (the spec: 3 rooms). The label guard compares the UNCUT text and reports 0.", st.clashNouns, len(st.clashRooms), clashRooms)
	p("")
	newInIdle := st.lights - st.lightsNoun - st.lightsHidden
	p("L2 lights where no tag stood before: %d rows = %d in idle lines (never lit on master) + %d in noun text + %d in hidden noun text", st.lights, newInIdle, st.lightsNoun, st.lightsHidden)
	p("  not lit on master (masterLitSpans: each key's first byte-exact occurrence, once): %d noun-text + %d hidden-text + %d idle = %d new lights of %d", st.lightsNewNoun, st.lightsNewHidden, newInIdle, st.lightsNewNoun+st.lightsNewHidden+newInIdle, st.lights)
	p("")
	listed := len(unplaced)
	p("L3 unplaced nouns: %d rows = %d listed + %d left off the deck (the plan: 182 = 181 + 1 since Task 10c's placement walk; 180 before); %d of them are lit only in an idle line (the plan: 45)", listed, st.unplacedList, st.unplacedLeft, st.idleOnlyRows)
	if err := reconcileIdleOnly(&sb, idleOnlyPath, idleLit, unplaced); err != nil {
		return err
	}
	p("")
	p("L4a/L4b/L5 come from Task 11's and Task 9's files: L4a %d words, L4b %d sentences, L5 %d rows read (%d in the file's failures section; the file holds 32 lines, 6380 spawns two Hull Wardens and repeats its line, so 31 distinct)", totals[3], totals[4], totals[5], collisionRows)
	p("")
	p("L6 nouns the deck leaves out: %d visible (the plan: 24), %d hidden", st.leftOff, st.leftOffHidden)
	p("L6b of those lit in the description or an idle line: %d (the plan: 22), %d of them reaching an exit (owner's mark before ship)", st.leftOffLit, st.leftOffLitExit)
	p("")
	p("L7 capitalised words lit mid-sentence: %d; %d also match in lower case later in that text (the Task 14 question's input)", st.capital, st.capitalLower)
	p("")
	p("L8 creature rows, one per noun and creature name: %d stand for a creature, %d share another word of a creature's name", st.creatureStands, st.creatureShares)
	p("  distinct nouns: %d stand for a creature, %d share a word (the plan's 22 and 54 counted a creature spawned twice once per spawn: 6380 \"wardens\", 3047 and 3090 \"mud\", 6427 \"web curtains\" and \"web felt\"; a noun beside two differently named creatures has two rows)", len(st.standsNouns), len(st.sharesNouns))
	p("  look_reaches_now is actions.ResolveLook's answer with the room's creatures present")
	var words []string
	for w, n := range st.creatureWords {
		words = append(words, fmt.Sprintf("%s (%d)", w, n))
	}
	sort.Strings(words)
	p("  %d distinct shared words: %s", len(words), strings.Join(words, ", "))
	p("")
	p("items.tsv: %d items with nouns, %d noun rows; %d gain a highlight, %d lose one under the finder", st.itemsWithNouns, len(st.itemRows), st.itemGain, st.itemLoss)

	fmt.Print(sb.String())
	return os.WriteFile(filepath.Join(outDir, `summary.txt`), []byte(sb.String()), 0o644)
}

// reconcileIdleOnly compares the unplaced nouns lit in an idle line with
// Task 10b's list of them.
func reconcileIdleOnly(sb *strings.Builder, path string, idleLit, unplaced map[string]bool) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	want := map[string]bool{}
	for i, line := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
		if i == 0 || strings.TrimSpace(line) == `` {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 3 {
			return errors.New(path + `: a line with fewer than 3 columns`)
		}
		want[f[1]+`|`+f[2]] = true
	}
	var onlyMine, onlyTheirs []string
	for k := range unplaced {
		if idleLit[k] && !want[k] {
			onlyMine = append(onlyMine, k)
		}
	}
	for k := range want {
		if !(unplaced[k] && idleLit[k]) {
			onlyTheirs = append(onlyTheirs, k)
		}
	}
	sort.Strings(onlyMine)
	sort.Strings(onlyTheirs)
	fmt.Fprintf(sb, "  Task 10b's idle-only list holds %d nouns; against it: %d here but not there %v, %d there but not here %v\n", len(want), len(onlyMine), onlyMine, len(onlyTheirs), onlyTheirs)
	return nil
}
