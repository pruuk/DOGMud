package guards

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// TestNounLines_EveryNounLineReachesItsNoun holds spec 3n N1: every noun
// button's line (`look <key>`) reaches its noun, for every room noun and
// every hidden noun of every zone not pending (noun_zones_test.go). The deck
// leaves a noun out when Room.NounLeftOffDeck says so (shadowed by the room's
// own crate, container or exit, or named exactly like a creature the room
// spawns), and so does this test for the line checks.
//
// look's chain before room nouns, stage by stage, and the call this test
// makes for each (never a copy of its logic):
//   - creatures named exactly: Room.NounLeftOffDeck(nil, key,
//     room.SpawnedMobNames()) leaves the noun out; a creature not named in
//     full gives way (Task 4). The owner's creature rule (2026-12-07, "keep
//     the rule, remove the dupes") fails a key that is a spawned creature's
//     whole name or last word, in either number, in rooms.NameForm.
//   - the sealed crate, containers and exits: Room.LookObjectBeforeNouns, the
//     method ResolveLook runs, through the same NounLeftOffDeck.
//   - the direction alias refusal: keywords.TryDirectionAlias(lookAt) !=
//     lookAt (look.go's own call).
//   - nouns of worn and carried items (FindItemNoun, exact): any player may
//     carry any item, so a key whose rooms.NameForm equals any item spec's
//     noun key fails (skeptics A-011). Only item 20097's "hood" exists.
//   - own items (Character.FindItem): a carried item named exactly wins over
//     a room noun (owner 2026-12-08, "renamed them"), so a key that names any
//     item spec's full Name (rooms.NamedExactly) fails. By the 2026-12-08
//     recount 10 do (5603 cut flowers, 5521 spent wax wrapper, 4114 and 4178
//     lake mint, 4178 cattail down, 4148, 4164 and 4179 watercress, 4166
//     blood moss, 4171 oak bark); Task 13 renames them and their zones stay
//     pending until it does. 4166's item is "Blood-moss": FindItem's
//     util.NormalizeForMatch keeps the hyphen, so today `look blood moss`
//     happens to reach the noun, but the names are one name in NameForm and
//     the rule counts names, not one matcher's accident.
//   - a floor item named in full in more than one word (floorItemNamedInFull
//     calls rooms.NamedExactly(item.Name(), lookAt)): the room's items and
//     the items its spawninfo drops on the floor.
//
// A key that is an item's short name (NameSimple) and no item's full name
// gives way to the noun (owner, "Noun wins"); those are logged as
// information, never failed: 97 by the 2026-12-08 recount, the Hooded
// Lantern's "lantern" among them.
//
// Then the noun matcher itself: room.FindLookNoun(seer, TrimLookFiller(key))
// returns key, 30 times (past Go's map order), for a seer who has found every
// hidden noun. And what is lit is what typing reaches: every span the finder
// lights in the room's description and its own idle lines, typed as the
// player sees it, reaches the span's noun (skipping a left-out noun, which
// reaches its container or exit by the owner's "Leave the noun out").
//
// Run one zone with NOUN_GUARD_ZONE=<zone>; measure every zone with
// NOUN_PENDING_FILE pointing at an empty scratch file.
func TestNounLines_EveryNounLineReachesItsNoun(t *testing.T) {
	loadNounWorldData(t)
	specs := sortedItemSpecs()
	if len(specs) < 100 {
		t.Fatalf("loaded %d item specs; the shipped items did not load, so the item checks prove nothing", len(specs))
	}

	zones, checked := nounZonesToCheck(t)
	var problems, shortNames []string
	roomsChecked, nounsChecked := 0, 0
	for _, zone := range zones {
		rs, onDisk := nounRoomFiles(t, zone)
		if len(rs) != onDisk {
			t.Errorf("zone %s: boot's loader read %d rooms of %d files matching %q", zone, len(rs), onDisk, rooms.RoomFilePattern)
		}
		if !checked[zone] {
			continue
		}
		p, s, n := roomsNounLineProblems(rs, specs)
		problems = append(problems, p...)
		shortNames = append(shortNames, s...)
		roomsChecked += len(rs)
		nounsChecked += n
	}

	t.Logf("checked %d of %d zones, %d rooms, %d nouns; %d problems", len(checked), len(zones), roomsChecked, nounsChecked, len(problems))
	t.Logf("%d nouns are an item's short name and no item's full name; they give way to the noun (owner, \"Noun wins\"), information only:", len(shortNames))
	for _, s := range shortNames {
		t.Log("  " + s)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// zoneNounLineProblems is the N1 check of one zone's rooms
// (roomNounLineProblems per room), for TestNounPendingZones_NoneIsClean.
// The caller loads the world first (loadNounWorldData).
func zoneNounLineProblems(t *testing.T, zone string) []string {
	t.Helper()
	rs, _ := nounRoomFiles(t, zone)
	problems, _, _ := roomsNounLineProblems(rs, sortedItemSpecs())
	return problems
}

// roomsNounLineProblems is the N1 check of rooms (roomNounLineProblems per
// room), with how many noun lines it checked: the one loop the world test
// and zoneNounLineProblems share.
func roomsNounLineProblems(rs []*rooms.Room, specs []items.ItemSpec) (problems, shortNames []string, nouns int) {
	for _, room := range rs {
		p, s := roomNounLineProblems(room, specs)
		problems = append(problems, p...)
		shortNames = append(shortNames, s...)
		nouns += len(lineKeys(room))
	}
	return problems, shortNames, nouns
}

// sortedItemSpecs is every loaded item spec, by id, so failures come in a
// fixed order.
func sortedItemSpecs() []items.ItemSpec {
	specs := items.GetAllItemSpecs()
	slices.SortFunc(specs, func(a, b items.ItemSpec) int { return cmp.Compare(a.ItemId, b.ItemId) })
	return specs
}

// lineKeys is every key that gets a noun button line: the room's noun keys
// whose text is not an alias (":target"; an alias resolves to its target
// and is not listed), sorted, then its hidden noun keys, sorted.
func lineKeys(room *rooms.Room) []string {
	var keys []string
	for k, v := range room.Nouns {
		if !strings.HasPrefix(v, `:`) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return append(keys, room.HiddenNounKeys()...)
}

// roomNounLineProblems is the N1 check of one room: problems fail the test,
// shortNames are the information list ("Noun wins"). specs is every item
// spec, sorted by id.
func roomNounLineProblems(room *rooms.Room, specs []items.ItemSpec) (problems, shortNames []string) {
	fail := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf("room %d: ", room.RoomId)+fmt.Sprintf(format, args...))
	}

	seer := seerWhoFoundAll(room)
	figures := room.SpawnedMobNames()
	floorNames := floorItemNames(room)

	visibleCount := len(lineKeys(room)) - len(room.HiddenNouns)
	for i, key := range lineKeys(room) {
		hidden := i >= visibleCount
		lookAt := rooms.TrimLookFiller(key)
		form := rooms.NameForm(key)

		// The owner's creature rule: never a noun for a creature the room
		// spawns (left-out nouns included: "the town crier" is named exactly).
		for _, f := range figures {
			whole := rooms.NameForm(f)
			words := strings.Fields(whole)
			if len(words) == 0 {
				continue
			}
			last := words[len(words)-1]
			if form == whole || form == last || util.NounsDifferOnlyByNumber(form, whole) || util.NounsDifferOnlyByNumber(form, last) {
				fail("noun %q stands for the creature %s; remove it", key, f)
			}
		}

		// No key is an item's full name or an item's noun; a short name is
		// information.
		fullName := false
		for _, spec := range specs {
			if rooms.NamedExactly(spec.Name, lookAt) {
				fullName = true
				fail("noun %q is item %d's full name %q: a carried item named exactly wins; rename the noun", key, spec.ItemId, spec.Name)
			}
			for _, n := range slices.Sorted(maps.Keys(spec.Nouns)) {
				if rooms.NameForm(n) == form {
					fail("noun %q is also item %d's noun %q: gear answers first (FindItemNoun); rename the room noun", key, spec.ItemId, n)
				}
			}
		}
		if !fullName {
			for _, spec := range specs {
				if spec.NameSimple != `` && rooms.NamedExactly(spec.NameSimple, lookAt) {
					shortNames = append(shortNames, fmt.Sprintf("room %d: noun %q is item %d's short name %q", room.RoomId, key, spec.ItemId, spec.NameSimple))
					break
				}
			}
		}

		if room.NounLeftOffDeck(nil, key, figures) {
			continue // no button: look reaches the container, exit or creature
		}

		// look's stages between the creatures and the nouns, each by the
		// call look makes.
		if alias := keywords.TryDirectionAlias(lookAt); alias != lookAt {
			fail("%q reaches the direction refusal (%s)", `look `+key, alias)
			continue
		}
		if strings.Contains(strings.TrimSpace(lookAt), ` `) {
			if j := slices.IndexFunc(floorNames, func(n string) bool { return rooms.NamedExactly(n, lookAt) }); j >= 0 {
				fail("%q reaches the floor item %q", `look `+key, floorNames[j])
				continue
			}
		}

		// The noun matcher, past Go's map order.
		for range 30 {
			got, _, gotHidden := room.FindLookNoun(seer, lookAt)
			if got != key || gotHidden != hidden {
				what := lookReaches(got)
				if gotHidden {
					what = `the hidden ` + what[len(`the `):]
				}
				fail("%q reaches %s", `look `+key, what)
				break
			}
		}
	}

	// What is lit is what typing reaches.
	for _, text := range append([]string{room.Description}, room.IdleMessages...) {
		for _, s := range room.TextNounSpans(text) {
			if strings.HasPrefix(room.Nouns[s.Key], `:`) {
				fail("span keyed by the alias %s", s.Key)
				continue
			}
			if room.NounLeftOffDeck(nil, s.Key, figures) {
				continue
			}
			phrase := strings.Join(strings.Fields(text[s.Start:s.End]), ` `)
			if got, _, _ := room.FindLookNoun(seer, rooms.TrimLookFiller(phrase)); got != s.Key {
				fail("%q is lit for %s, but %q reaches %s", phrase, s.Key, `look `+phrase, lookReaches(got))
			}
		}
	}
	return problems, shortNames
}

// seerWhoFoundAll is a character who has found every hidden noun of room:
// the one seer both 3n world checks resolve a typed name with.
func seerWhoFoundAll(room *rooms.Room) *characters.Character {
	seer := &characters.Character{}
	for _, k := range room.HiddenNounKeys() {
		seer.AddDiscovery(room.RoomId, k)
	}
	return seer
}

// floorItemNames is the name of each item on the room's floor: its items,
// then each item its spawninfo drops on the floor (not into a container).
func floorItemNames(room *rooms.Room) []string {
	var names []string
	for _, itm := range room.Items {
		names = append(names, itm.Name())
	}
	for _, si := range room.SpawnInfo {
		if si.ItemId > 0 && si.Container == `` {
			if itm := items.New(si.ItemId); itm.ItemId != 0 {
				names = append(names, itm.Name())
			}
		}
	}
	return names
}

// lookReaches names what FindLookNoun returned, for a failure line.
func lookReaches(got string) string {
	if got == `` {
		return `nothing`
	}
	return fmt.Sprintf("the noun %q", got)
}

// --- the rules, pinned on hand-built rooms ---

// nounLineRoom is a hand-built room whose description names each noun, so
// only the rule under test can fail it.
func nounLineRoom(nouns map[string]string, hidden []string, mobNames ...string) *rooms.Room {
	r := &rooms.Room{RoomId: 9001, Title: `Test`, Nouns: nouns}
	var desc []string
	for k, v := range nouns {
		if !strings.HasPrefix(v, `:`) {
			desc = append(desc, `There is `+k+`.`)
		}
	}
	slices.Sort(desc)
	r.Description = strings.Join(desc, ` `)
	if len(hidden) > 0 {
		r.HiddenNouns = map[string]rooms.HiddenNoun{}
		for _, h := range hidden {
			r.HiddenNouns[h] = rooms.HiddenNoun{Description: `Hidden.`}
		}
	}
	for _, n := range mobNames {
		r.SpawnInfo = append(r.SpawnInfo, rooms.SpawnInfo{MobId: 1, Name: n})
	}
	return r
}

// seedNounLineWorld seeds what roomNounLineProblems calls into: one mob spec
// (renamed per spawn by SpawnInfo.Name), the direction aliases, and the item
// specs given.
func seedNounLineWorld(t *testing.T, specs map[int]*items.ItemSpec) []items.ItemSpec {
	t.Helper()
	t.Cleanup(keywords.SeedKeywordsForTest(keywords.Aliases{DirectionAliases: map[string]string{
		"n": "north", "nw": "northwest", "north": "north",
	}}))
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{
		1: {MobId: 1, Character: characters.Character{Name: `Somebody`}},
	}, map[int]*mobs.Mob{}))
	if specs == nil {
		specs = map[int]*items.ItemSpec{}
	}
	t.Cleanup(items.SeedItemsForTest(specs))
	return sortedItemSpecs()
}

func hasProblem(problems []string, part string) bool {
	return slices.ContainsFunc(problems, func(p string) bool { return strings.Contains(p, part) })
}

func TestNounLines_ACreaturesNameIsNoNoun(t *testing.T) {
	specs := seedNounLineWorld(t, nil)
	for _, tc := range []struct {
		noun, mob string
		fails     bool
	}{
		{`dummy`, `Training Dummy`, true},        // the last word
		{`warden prime`, `Warden-Prime`, true},   // the whole name, hyphen as space
		{`wardens`, `Hull Warden`, true},         // the last word, plural
		{`the town crier`, `Town Crier`, true},   // the whole name, article dropped
		{`keeper`, `The Threshold-Keeper`, true}, // the last word of a hyphenated name
		{`gate`, `City Gate Guard`, false},       // another word: Task 12 list 8
		{`training ground`, `Training Dummy`, false},
	} {
		room := nounLineRoom(map[string]string{tc.noun: `A thing.`}, nil, tc.mob)
		problems, _ := roomNounLineProblems(room, specs)
		want := fmt.Sprintf("noun %q stands for the creature %s", tc.noun, tc.mob)
		if got := hasProblem(problems, want); got != tc.fails {
			t.Errorf("%q beside %q: failed %v, want %v; problems %q", tc.noun, tc.mob, got, tc.fails, problems)
		}
		if !tc.fails && len(problems) > 0 {
			t.Errorf("%q beside %q: want no problem, got %q", tc.noun, tc.mob, problems)
		}
	}
}

func TestNounLines_AnItemsNameOrNounIsNoNoun(t *testing.T) {
	specs := seedNounLineWorld(t, map[int]*items.ItemSpec{
		40050: {ItemId: 40050, Name: `Watercress`, Nouns: map[string]string{`hood`: `A hood.`}},
		40066: {ItemId: 40066, Name: `Blood-moss`},
		20097: {ItemId: 20097, Name: `Hooded Lantern`, NameSimple: `lantern`},
	})
	for _, tc := range []struct {
		noun, want string // want "" passes
	}{
		{`watercress`, `is item 40050's full name "Watercress"`},
		{`the watercress`, `is item 40050's full name "Watercress"`},
		{`blood moss`, `is item 40066's full name "Blood-moss"`}, // NameForm: a hyphen is a space
		{`watercress bed`, ``},
		{`the hood`, `is also item 40050's noun "hood"`},
		{`hoods`, ``},   // not the same name
		{`lantern`, ``}, // a short name gives way: information only
	} {
		room := nounLineRoom(map[string]string{tc.noun: `A thing.`}, nil)
		problems, shortNames := roomNounLineProblems(room, specs)
		switch {
		case tc.want == `` && len(problems) > 0:
			t.Errorf("%q: want no problem, got %q", tc.noun, problems)
		case tc.want != `` && !hasProblem(problems, tc.want):
			t.Errorf("%q: want a problem holding %q, got %q", tc.noun, tc.want, problems)
		}
		if isShort := hasProblem(shortNames, `short name "lantern"`); isShort != (tc.noun == `lantern`) {
			t.Errorf("%q: short-name information %q", tc.noun, shortNames)
		}
	}

	// A hidden noun key is held to the same rule.
	room := nounLineRoom(map[string]string{`old well`: `A well.`}, []string{`watercress`})
	if problems, _ := roomNounLineProblems(room, specs); !hasProblem(problems, `noun "watercress" is item 40050's full name`) {
		t.Errorf("a hidden key that is an item's full name: got %q", problems)
	}
}

func TestNounLines_TheLineAndTheLookChain(t *testing.T) {
	specs := seedNounLineWorld(t, map[int]*items.ItemSpec{
		7: {ItemId: 7, Name: `Brass Oil Lamp`},
	})

	// A visible noun takes a hidden key of the same name: the hidden
	// noun's line reaches the visible noun.
	room := nounLineRoom(map[string]string{`stone`: `A stone.`}, []string{`stone`})
	if problems, _ := roomNounLineProblems(room, specs); !hasProblem(problems, `"look stone" reaches the noun "stone"`) {
		// The visible key passes; only the hidden one's line is wrong, and
		// both are spelled "stone", so the line reads the same.
		t.Errorf("a hidden key shadowed by a visible noun: got %q", problems)
	}

	// The direction alias refusal answers before room nouns.
	room = nounLineRoom(map[string]string{`nw`: `A mark.`}, nil)
	if problems, _ := roomNounLineProblems(room, specs); !hasProblem(problems, `"look nw" reaches the direction refusal`) {
		t.Errorf("a noun that is a direction alias: got %q", problems)
	}

	// A floor item named in full, in more than one word, answers first.
	room = nounLineRoom(map[string]string{`brass oil lamp`: `A lamp.`}, nil)
	room.Items = []items.Item{items.New(7)}
	if problems, _ := roomNounLineProblems(room, specs); !hasProblem(problems, `"look brass oil lamp" reaches the floor item "Brass Oil Lamp"`) {
		t.Errorf("a noun a floor item names in full: got %q", problems)
	}
	room = nounLineRoom(map[string]string{`brass oil lamp`: `A lamp.`}, nil)
	room.SpawnInfo = []rooms.SpawnInfo{{ItemId: 7}}
	if problems, _ := roomNounLineProblems(room, specs); !hasProblem(problems, `"look brass oil lamp" reaches the floor item "Brass Oil Lamp"`) {
		t.Errorf("a noun a spawned floor item names in full: got %q", problems)
	}

	// A plain room passes.
	room = nounLineRoom(map[string]string{`market cross`: `A cross.`, `market stalls`: `Stalls.`}, nil)
	if problems, _ := roomNounLineProblems(room, specs); len(problems) > 0 {
		t.Errorf("a plain room: got %q", problems)
	}
}

func TestNounLines_WhatIsLitIsWhatTypingReaches(t *testing.T) {
	specs := seedNounLineWorld(t, nil)
	for _, tc := range []struct {
		desc  string
		nouns map[string]string
	}{
		{`A nave-lamp hangs here.`, map[string]string{`nave lamp`: `A lamp.`}},        // the hyphen folds both ways
		{`Here is elgar's grave.`, map[string]string{`Elgar's grave`: `A grave.`}},    // case folded on both sides
		{`The old well-head stands here.`, map[string]string{`well-head`: `A head.`}}, // a hyphen key, lit as written
	} {
		room := &rooms.Room{RoomId: 9002, Title: `Test`, Description: tc.desc, Nouns: tc.nouns}
		if len(room.TextNounSpans(tc.desc)) == 0 {
			t.Fatalf("%q: the finder lights nothing; the case tests nothing", tc.desc)
		}
		if problems, _ := roomNounLineProblems(room, specs); len(problems) > 0 {
			t.Errorf("%q: got %q", tc.desc, problems)
		}
	}

	// An idle line is read too, and an alias lights its target.
	room := &rooms.Room{RoomId: 9003, Title: `Test`, Description: `A bare room.`,
		IdleMessages: []string{`Wind stirs the drapes.`},
		Nouns:        map[string]string{`curtains`: `Curtains.`, `drapes`: `:curtains`}}
	if spans := room.TextNounSpans(room.IdleMessages[0]); len(spans) != 1 || spans[0].Key != `curtains` {
		t.Fatalf("the alias span: got %v", spans)
	}
	if problems, _ := roomNounLineProblems(room, specs); len(problems) > 0 {
		t.Errorf("an alias lit in an idle line: got %q", problems)
	}
}
