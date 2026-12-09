package rooms

import (
	"slices"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/sealedcrate"
)

func TestNounReadingOrder_FollowsTheTextThenTheButtonText(t *testing.T) {
	r := &Room{
		Description: "Stalls ring the old market cross; a low well-trough catches water.",
		Nouns: map[string]string{
			"the market cross": "x", "the stalls": "x", "the well trough": "x",
			"the sky": "x", "awnings": "x", "floor board": ":the stalls",
		},
	}
	// unplaced nouns sort by the text their buttons show: "awnings", "sky"
	want := []string{"the stalls", "the market cross", "the well trough", "awnings", "the sky"}
	if got := r.NounReadingOrder(); !slices.Equal(got, want) {
		t.Fatalf("order = %q, want %q", got, want)
	}
}

func TestNounReadingOrder_AnAliasPlacesItsNoun(t *testing.T) {
	r := &Room{Description: "a floor board creaks", Nouns: map[string]string{"floorboard": "x", "floor board": ":floorboard"}}
	if got := r.NounReadingOrder(); !slices.Equal(got, []string{"floorboard"}) {
		t.Fatalf("order = %q", got)
	}
}

func TestHiddenNounKeys_Sorted(t *testing.T) {
	r := &Room{HiddenNouns: map[string]HiddenNoun{"root-gap": {}, "cache": {}}}
	if got := r.HiddenNounKeys(); !slices.Equal(got, []string{"cache", "root-gap"}) {
		t.Fatalf("hidden = %q", got)
	}
}

func TestNounButtonText_WrittenLabelElseTheKeyWithoutItsArticle(t *testing.T) {
	// A label that trims to nothing is no label (Task 10b): the key shows.
	r := &Room{NounLabels: map[string]string{"the banners": "ban- ners", "old well": "   ", "the gate": ""}}
	for key, want := range map[string]string{"the banners": "ban- ners", "the gate": "gate", "cache": "cache", "old well": "old well"} {
		if got := r.NounButtonText(key); got != want {
			t.Errorf("NounButtonText(%q) = %q, want %q", key, got, want)
		}
	}
}

// seedCompassAliases seeds the one-letter compass aliases: findExitByName
// calls keywords.TryDirectionAlias, which dereferences a nil table when
// keywords are not loaded (BAR round 4).
func seedCompassAliases(t *testing.T) {
	t.Helper()
	t.Cleanup(keywords.SeedKeywordsForTest(keywords.Aliases{DirectionAliases: map[string]string{
		"n": "north", "s": "south", "e": "east", "w": "west", "u": "up", "d": "down",
	}}))
}

// lookObjectRoom is a hand-built room (crates are gitignored runtime state,
// so the crate is attached in memory).
func lookObjectRoom() *Room {
	return &Room{
		RoomId: 7811,
		Exits: map[string]exit.RoomExit{
			"north": {RoomId: 7812, Secret: true},
			"south": {RoomId: 7813},
			"gate":  {RoomId: 7814},
		},
		Containers: map[string]Container{
			"crate":   {},
			"gate":    {},
			"lockbox": {Hidden: true},
		},
	}
}

func TestLookObjectBeforeNouns_TheOrder(t *testing.T) {
	seedCompassAliases(t)
	r := lookObjectRoom()
	finder := &characters.Character{}
	finder.LearnSecretExit(r.RoomId, "north")

	// a sealed crate before a container of the same name
	r.AttachSealedCrate(sealedcrate.New(r.RoomId, 1))
	if got := r.LookObjectBeforeNouns(nil, "crate"); got.Kind != LookSealedCrateAt || got.LookAt != "crate" {
		t.Errorf("crate = %+v, want the sealed crate", got)
	}
	r.SealedCrate = nil
	if got := r.LookObjectBeforeNouns(nil, "crate"); got.Kind != LookContainerAt || got.Name != "crate" {
		t.Errorf("crate with no sealed crate = %+v, want the container", got)
	}
	// a visible container before an exit of the same name
	if got := r.LookObjectBeforeNouns(nil, "gate"); got.Kind != LookContainerAt || got.Name != "gate" {
		t.Errorf("gate = %+v, want the container", got)
	}
	// an exit by name, and by its direction alias
	if got := r.LookObjectBeforeNouns(nil, "south"); got.Kind != LookExitAt || got.Name != "south" || got.ExitRoomId != 7813 || got.LookAt != "south" {
		t.Errorf("south = %+v, want the exit", got)
	}
	if got := r.LookObjectBeforeNouns(finder, "n"); got.Kind != LookExitAt || got.Name != "north" || got.ExitRoomId != 7812 || got.LookAt != "north" {
		t.Errorf("n = %+v, want the exit north with LookAt north", got)
	}
	// nothing
	if got := r.LookObjectBeforeNouns(nil, "old well"); got.Kind != LookNoObject || got.LookAt != "old well" {
		t.Errorf("old well = %+v, want LookNoObject with the phrase", got)
	}
}

func TestNounShadowed(t *testing.T) {
	seedCompassAliases(t)
	r := lookObjectRoom()
	r.Containers["lockbox"] = Container{} // visible
	if !r.NounShadowed(nil, "the lockbox") {
		t.Error(`"the lockbox" beside a visible container "lockbox" must be shadowed`)
	}
	r.Containers["lockbox"] = Container{Hidden: true}
	if r.NounShadowed(nil, "the lockbox") {
		t.Error(`a hidden container not yet found must not shadow "the lockbox"`)
	}
	finder := &characters.Character{}
	finder.AddDiscovery(r.RoomId, "lockbox")
	if !r.NounShadowed(finder, "the lockbox") {
		t.Error(`a found hidden container must shadow "the lockbox"`)
	}

	// a secret exit shadows only for one who has found it
	if r.NounShadowed(nil, "north") || r.NounShadowed(&characters.Character{}, "north") {
		t.Error(`an unfound secret exit "north" must not shadow the noun "north"`)
	}
	finder.LearnSecretExit(r.RoomId, "north")
	if !r.NounShadowed(finder, "north") {
		t.Error(`a found secret exit "north" must shadow the noun "north"`)
	}

	// a sealed crate (runtime state, attached in memory)
	delete(r.Containers, "crate")
	if r.NounShadowed(nil, "crate") {
		t.Error(`with no sealed crate and no container, "crate" must not be shadowed`)
	}
	r.AttachSealedCrate(sealedcrate.New(r.RoomId, 1))
	if !r.NounShadowed(nil, "crate") {
		t.Error(`"crate" beside a sealed crate must be shadowed`)
	}

	// "a lockbox": an article key shares the container's name as its bare
	// name does (spec section 2), so it is shadowed and left off the deck;
	// the key is also tried without its article (items.NameWithoutArticle).
	r.Containers["lockbox"] = Container{}
	if !r.NounShadowed(nil, "a lockbox") {
		t.Error(`"a lockbox" beside a visible container "lockbox" must be shadowed`)
	}
	if !r.NounLeftOffDeck(nil, "a lockbox", nil) {
		t.Error(`"a lockbox" beside a visible container "lockbox" must be left off the deck`)
	}
}

func TestNounLeftOffDeck(t *testing.T) {
	seedCompassAliases(t)
	r := &Room{RoomId: 7815}
	if !r.NounLeftOffDeck(nil, "heron", []string{"Heron"}) {
		t.Error(`"heron" with the figure "Heron" must be left off`)
	}
	if r.NounLeftOffDeck(nil, "bar", []string{"Neva the barmaid"}) {
		t.Error(`"bar" with the figure "Neva the barmaid" must stay on the deck`)
	}
	if !r.NounLeftOffDeck(nil, "figure", []string{"a figure"}) {
		t.Error(`"figure" with the figure "a figure" must be left off`)
	}
	r.Containers = map[string]Container{"lockbox": {}}
	if !r.NounLeftOffDeck(nil, "the lockbox", nil) {
		t.Error(`a shadowed noun must be left off`)
	}
}

func TestSpawnedMobNames(t *testing.T) {
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{
		7801: {MobId: 7801, Character: characters.Character{Name: "heron"}},
		7802: {MobId: 7802, Character: characters.Character{Name: "guard"}},
	}, map[int]*mobs.Mob{}))
	r := &Room{SpawnInfo: []SpawnInfo{
		{MobId: 7801},
		{MobId: 7802, Name: "Gate Guard"},
		{MobId: 7899, Name: "Nobody"},
		{ItemId: 10001},
	}}
	if got, want := r.SpawnedMobNames(), []string{"heron", "Gate Guard"}; !slices.Equal(got, want) {
		t.Fatalf("SpawnedMobNames = %q, want %q", got, want)
	}
}

// TestTrimLookFiller moved from usercommands (#761: room 498 has a noun and
// a container both named `strongbox`; "look in strongbox" read the noun's
// text, because the words "in strongbox" were never trimmed). The last two
// cases are what the mob look's own trim did before it gave way.
func TestTrimLookFiller(t *testing.T) {
	for in, want := range map[string]string{
		`strongbox`:        `strongbox`,
		`in strongbox`:     `strongbox`,
		`inside strongbox`: `strongbox`,
		`in the strongbox`: `strongbox`,
		`at the strongbox`: `strongbox`,
		`at strongbox`:     `strongbox`,
		`the strongbox`:    `strongbox`,
		`In Strongbox`:     `Strongbox`,
		`in`:               `in`,
		`inn keeper`:       `inn keeper`,
		`at the gate`:      `gate`,
		`the gate`:         `gate`,
	} {
		if got := TrimLookFiller(in); got != want {
			t.Errorf("TrimLookFiller(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestNounStandsForCreature pins the owner's creature rule (2026-12-07): a
// key is the creature's whole name or its last word, in either number, in
// NameForm (article, case and hyphen ignored); a middle word is not it.
func TestNounStandsForCreature(t *testing.T) {
	for _, c := range []struct {
		key, creature string
		want          bool
	}{
		{"the town crier", "A Town Crier", true},
		{"crier", "A Town Crier", true},
		{"criers", "A Town Crier", true},
		{"warden prime", "Warden-Prime", true},
		{"wardens", "Hull Warden", true},
		{"gate", "City Gate Guard", false},
		{"town", "A Town Crier", false},
		{"", "", false},
	} {
		if got := NounStandsForCreature(c.key, c.creature); got != c.want {
			t.Errorf("NounStandsForCreature(%q, %q) = %v, want %v", c.key, c.creature, got, c.want)
		}
	}
}

// TestPlacedNouns: a noun is placed by the description or another noun's
// text, never by an idle line or its own text.
func TestPlacedNouns(t *testing.T) {
	r := &Room{
		Description:  "A stone gate.",
		Nouns:        map[string]string{"gate": "A gate, by the bell.", "bell": "A bell.", "drum": "A drum beats the drum.", "horn": ":bell"},
		IdleMessages: []string{"The drum beats."},
	}
	got := r.PlacedNouns()
	if !got["gate"] || !got["bell"] || got["drum"] {
		t.Errorf("PlacedNouns = %v: gate (description) and bell (the gate's text) are placed; drum is named only in its own text and an idle line", got)
	}
	// Task 10c: placement is a walk from the description, so two nouns
	// naming each other, neither in the description, place neither.
	r = &Room{
		Description: "A bare room.",
		Nouns:       map[string]string{"forge": "The anvil is by it.", "anvil": "The forge is by it."},
	}
	if got := r.PlacedNouns(); got["forge"] || got["anvil"] {
		t.Errorf("PlacedNouns = %v: forge and anvil only name each other, and a player reading the room reaches neither", got)
	}
	// A chain from the description places every link (room 6470: the
	// stair, whose text names the opening, whose text names the trapdoor).
	r = &Room{
		Description: "Cool air rises at the foot of the stair.",
		Nouns: map[string]string{
			"stair":    "Steep wooden steps climb through a square opening.",
			"opening":  "A square opening, where the trapdoor stands open.",
			"trapdoor": "The trapdoor stands open.",
		},
	}
	if got := r.PlacedNouns(); !got["stair"] || !got["opening"] || !got["trapdoor"] {
		t.Errorf("PlacedNouns = %v: stair (description), opening (the stair's text) and trapdoor (the opening's text) are all placed", got)
	}
}
