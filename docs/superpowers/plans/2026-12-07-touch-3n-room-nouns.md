# Touch slice 3n: room nouns on the deck, one noun highlighter: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Room nouns join Look's long press with short labels that fit a deck cell; every
room, noun, item and idle text highlights its nouns through one finder that follows the
typed matcher's rules; and the typed noun matcher tries the whole phrase before single
words, so each noun button reaches its own noun.

**Architecture:** A noun finder in `internal/rooms` (`noun_find.go`) places each noun in a
text (article never lit, case ignored, hyphen as space, singular/plural, last word as
fallback but never a small function word, a direction or an exit name, whole words, each
noun once per text with aliases lit as their target, outside tag markup) and is the only
highlighter. The room description is lit before it is wrapped, with noun tags balanced per
wrapped line. `findNounIn` tries the whole phrase first and resolves shared words in a
fixed order; `look` reaches a room noun named in full before an own item matched only by
part of its name, and a found hidden noun named in full before a word of a visible noun.
"the the" goes from every line that prints a noun key. The room gains
`noun_labels:` and a reading order computed per call; 3d's selector lists nouns in Look's
rule (`tkLookable`), leaving out a noun that shares a listed container's or exit's name.
Content (labels, text fixes, the hand colour tag conversion, new nouns) lands zone by zone
under a guard, reviewed by the owner whole or by sample.

**Tech Stack:** Go 1.25, YAML room files, `internal/buttons` labels, the 3d target selector.

**Spec:** `docs/superpowers/specs/2026-12-07-touch-room-nouns-design.md` (owner-approved
2026-12-07, revised after BAR rounds 1 and 2 with the owner's calls). Issue #779; the
matcher's wider unification stays with #403.

---

## Starting point

- Plan 3d merged 2026-12-07 (`7cd8d645d`). The spec and this plan live on
  `docs/touch-room-nouns-spec`; merge that PR first, then: `git fetch origin && git worktree add
  C:/tmp/dogmud-touch-3n -b feature/touch-3n-room-nouns origin/master`. Name it in the
  day's handoff so the EOD sweep keeps it.
- Line numbers below were read on master `7cd8d645d`; re-read each before editing.
- Rules for every agent: edit with Edit/Write only (no `sed -i`, no `>` into tracked files,
  no Python writes); a generated file is written to the session scratchpad and `cp`'d in;
  `git add <paths>` by name; never stash; never `--no-verify`; no em or en dashes in prose
  or comments; every symbol a `context.md` names must exist.
- Gate before each commit: `go build ./...`, `gofmt -l` on touched files empty, the task's
  tests, and `go test ./internal/guards/ ./internal/narration/ -count=1` whenever room text
  rendering changes (their goldens render room screens). `tools/lint.sh` at the end of each
  task. `-race` runs on CI only (no gcc here).
- Between Task 2 and Task 11 room text can carry a noun tag inside an authored colour tag
  (`fg="itemname"`, and on master already the cyan, yellow and white idle tags; the old
  `>noun</ansi>` skip is gone). Task 11 removes those tags; every commit still passes its
  tests.
- Model per task: Sonnet for Tasks 5, 11 and 12 (mechanical); Opus for the rest and for
  every drafter in Task 13 (labels, copy and renames are judgement).

## Facts verified against source (master `7cd8d645d`)

| Fact | Where |
|---|---|
| `Room.Nouns map[string]string`, `Room.HiddenNouns map[string]HiddenNoun`, `IdleMessages []string`, all `instance:"skip"` | `internal/rooms/rooms.go:121-122`, `129` |
| `HiddenNoun{Description, HiddenDescription, On}` | `internal/rooms/rooms.go:79-83` |
| `FindNoun` (2671): exact key, else hyphen-folded copy through `foldedNouns` (2650), then `findNounIn` (2686) | `internal/rooms/rooms.go` |
| `findNounIn`: registers each word of a multi-word key as an alias of the first key the map loop reaches (2688-2701); candidates are `util.SplitButRespectQuotes(noun)`, then each word, then the whole phrase LAST (2706-2716); then exact/plural per candidate, a substring fallback over multi-word keys (2747), a single-word fallback (2768); every loop ranges a map | `internal/rooms/rooms.go:2686-2786` |
| `FindHiddenNoun(search)`: exact key, else `util.FindMatchIn` over the keys | `internal/rooms/rooms.go:2606-2630` |
| `FindExitByName` 2834, `FindContainerByName` 2557 | `internal/rooms/rooms.go` |
| `NounNamedBy` (2798) resolves through `FindNoun`; quest `look_at`/`RoomNoun` use it | `internal/rooms/rooms.go:2788-2830`; `internal/usercommands/usercommands.go:396,549,611`; `read.go:62` |
| `util.NounNumberVariants(word)`, `util.NounHyphenFold(s)` | `internal/util/nounnumber.go:18`, `45` |
| `util.FindMatchIn` returns `(match, closeMatch)` | `internal/util/util.go:434` |
| `GetDetails(r *Room, user *users.UserRecord, tinymap ...[]string) RoomTemplateDetails` (package function) | `internal/rooms/roomdetails.go:62` |
| `GetDetails` takes `nouns := r.Nouns` (129) and calls `wrapDescriptionParts(descParts, width, nouns)` at 141 (minimap above), 146 (minimap beside: map glyphs appended to each line, 150-153), 160 (no map) | `internal/rooms/roomdetails.go` |
| `wrapDescriptionParts` (626): `util.SplitString` per part, `highlightNouns` per line, `colorpatterns.ApplyColorPattern` per line | `internal/rooms/roomdetails.go:626-633` |
| `highlightNouns` (643-720) exact, case-sensitive, no word boundary, per line; `sort` is imported only for it (667, 707) | `internal/rooms/roomdetails.go` |
| `ApplyColors` shields only complete `<ansi ...>...</ansi>` pairs; a tag split across lines is coloured rune by rune | `internal/colorpatterns/colorpatterns.go:79` |
| `util.SplitString` treats tags as zero width; it does not close or reopen tags at line ends | `internal/util/util.go:256` |
| `Room.GetDescriptionFormatted` has no production caller; tests `rooms_test.go:1421-1440`, `2149-2160`, `roomdetails_wrap_width_test.go:40-52` | `internal/rooms/rooms.go:2162-2173` |
| `internal/mapper/context.md:181` names `rooms.highlightNouns` | |
| Look: `trimLookFiller` drops a leading `at `/`inside `/`in ` then `the ` (35-46); `ResolveLook` (63); gear by touch; `FindItemNoun` exact (360); floor item named in full (436, `floorItemNamedInFull` 629); room noun (444); found hidden noun only when no room noun (446-451) | `internal/usercommands/look.go` |
| Noun header `You look at the <noun>:` (459), room nouns lit in the noun's text (474-477), emote `is examining the <noun>` (480-481); the mob look's emote | `internal/usercommands/look.go`; `internal/mobcommands/look.go:102-105` |
| Item nouns lit in an item's text with `strings.Replace(..., 1)` | `internal/usercommands/look.go:396-397`; `ItemSpec.Nouns map[string]string` `internal/items/itemspec.go:276` |
| Idle messages: chosen in `NewRound_UserRoundTick.go:173-215` (room set, else zone's; a first line holding a room id borrows that room's set); sent by `sendRoomIdleLine(room, msg, singleLine)`, which keys the ambient line on `msg` and sends with `sendVisualRoomText` | `internal/hooks/NewRound_RoomIdle.go:27-43`; test `internal/hooks/room_idle_ambient_test.go` |
| `Visible.Sight == messaging.SightNone` exactly when look refuses (blind or dark) | `internal/actions/visible_here.go:89-93`; `internal/actions/look.go:85-101` |
| `Character.HasDiscovery(roomId, key)` is a `slices.Contains` | `internal/characters/character.go:711-716` |
| Interact's face reads nothing (31-36); Look is a row of Interact's level (`interactActions`, 80); `lookItem` reads `selectFor(ruleLook)` on each build of that level (160-166); `lookLevel` (171-173). No per-round build reads Look | `internal/usercommands/touch_interact.go` |
| 3d selector: `tkLookable` (67), `candidate` (115), `holdsCheck` and `holds()`, `ruleLook` (219), `seen()` (450), `eachCandidate` (670; `tkLookable` case 787), `targetLabel` (939), `targetItem` (952), `selPickItems` (983), `selPickLevel` (1035); containers named `messaging.CapitalizeStart(th.Ref)` (747) | `internal/usercommands/touch_targets.go` |
| `Item.Label` is the raw text; `buildLevel` shortens labels with `ShortLabel` through `distinctLabels` and numbers clashes " #N" | `internal/buttons/level.go:116`, `150`; `internal/buttons/label.go:38`, `76-81` |
| `ShortLabel("ban- ners", 6) == "ban-\nners"`, `ShortLabel("ban-ners", 6) == "ban-n-\ners"`, `ShortLabel("market cross", 6) == "market\ncross"` | probes 2026-12-07 |
| Every device reports `cellChars` 6 (`--deck-label: 12px`, owner ruling 18) | `_datafiles/html/public/static/css/gomud.css:171` |
| Test helpers: `interactCtx(user, room)`, `interactItems(t, user, room, path...)` (map by key), `keysOf` | `internal/usercommands/touch_interact_test.go:26-45` |
| `setLamp(t, user, room, lamp, want)`; pitch dark is `setLamp(t, user, room, 0, messaging.SightNone)` | `internal/usercommands/touch_interact_guard_test.go:990-998` |
| The seeded test room lists Bobrick (`@2`) then mob `#100` first in Look's list | BAR round 1 probe |
| Look tests: `events.DrainQueuedMessagesForTest(user.UserId)`, `Look(rest, user, room, 0)`, drain again | `internal/usercommands/look_item_noun_test.go:47-53` |
| `touchScenes` (`touchScene{name, setup, succeed, offers, sr}`) | `internal/usercommands/touch_interact_guard_test.go:34-48`; golden `TestTouchDeck_Golden` (`touch_deck_golden_test.go:382`), `UPDATE_TOUCH_GOLDEN=1` |
| `internal/guards` has `repoRoot(t testing.TB)` and may import `rooms` and `buttons` | BAR round 1 |
| 1,356 YAML files under `rooms/`: 1,308 rooms, 48 `zone-config.yaml` | `ls` |
| Item-name tags: 1,530 `fg="itemname"` (description 1,391, idle 137, nouns 2); 1,499 with the whole open tag on one line; 31 with `<ansi` and `fg="itemname">` on different lines (e.g. `new_plymouth_docks/5506.yaml:16-17`); 47 whose tagged text runs onto the next line | grep and BAR round 1 probe |
| 130 of the 137 idle tags name a noun `look` reaches; 7 do not (5201 pot, 5216 song, 5245 tongs, 5247 forge, 5265 bottles, 5282 grass, 4105 bell) | probe 2026-12-07 |
| 63 noun keys whose first typed word is another noun, or a word of another noun, in the same room (e.g. 4023 "hearth marks"/"hearth"; 5440 "market cross"/"market stalls"; 4161 hidden "root-gap" against "root tangle") | BAR round 1 probe |
| Runtime writers of `Room.Nouns`: admin `room noun` (`admin.room.dispatcher.go:72`, `83`); the web builder (`modules/gmcp/gmcp.Build.go:722`, whole map); `prose_wrap.go:165` | grep |
| `look`'s chain: `ResolveLook` (63: creatures by `ResolveTargetActor`, exits), direction alias refusal (350), `FindItemNoun` exact (360), own items `Character.FindItem` (372; prefix or any substring of the name, `util.stringMatch` `util.go:571`), floor item named in full (436), room noun (444) | `internal/usercommands/look.go`; `internal/characters/inventory.go:549` |
| `Item.NameMatch(s, allowContains) (partial, full bool)`; `floorItemNamedInFull` uses `NameMatch(lookAt, false)` | `internal/usercommands/look.go:629-640` |
| Hidden noun finds are saved by key: `Character.Discoveries` (`yaml:"discoveries"`) | `internal/characters/character.go:333` |
| `look.go:806-811` builds the sorted hidden key list by hand | `internal/usercommands/look.go` |
| `Room.Exits map[string]exit.RoomExit` (key = exit name); `keywords.TryDirectionAlias(w)` (rooms already imports `keywords`) | `internal/rooms/rooms.go:118`; `internal/keywords/keywords.go:199` |
| A test user wraps at 80 (`GetLineWidth` default); `util.SplitString` leaves a noun's open tag at the end of line 1 when the noun moves whole to line 2 (`punctuationRegex` sees the tag's `"`, `util.go:81`, `285`) | `internal/users/userrecord.go:647-650`; BAR round 2 probe |
| The guards package forbids `filepath.WalkDir`; walk with `util.WalkDirTolerant(root, fn)` | `internal/guards/tolerant_walk_guard_test.go:107`; `internal/util/walk.go:25` |
| The narration audit fingerprints each event's lines; the `is examining the` entry is `messaging_surface_guard_test.go:1384` | `TestNarrationSitesMatchViewpointAudit` |
| Touch stale guard: `knownHoldsBuilders` (42), `expectedBindings` (160), `removeBinding` (270); top build cost table `topBuildCosts` (540) needs a row per scene and deck; `requireResolves` (593) | `internal/usercommands/touch_targets_guard_test.go`, `touch_interact_guard_test.go` |
| `targetItem` is at 955 | `internal/usercommands/touch_targets.go` |
| Numbered room files: 1,307 match `^\d+\.yaml$`, plus `shadow_realm/-1.yaml` | BAR round 2 |
| Other hand colour tags in room text: idle 145 plain colours (cyan 111, yellow 24, white 7, others) and 11 `mobname`; descriptions 3 `mobname` and 6 invented colours (5469 to 5471) | BAR round 2 probe |
| 16 nouns share a name with a container or exit of their room (e.g. 3040 lockbox, 498 strongbox, 6433 "north", 468 "portal"); room 6131 `look charts` reaches "old charts" not "the charts" | BAR round 2 probes |
| "the " + noun key is also printed by `get.go:719`, `search.go:235`, `:237` (`is searching the %s`), `:675` (`Tucked into the`), `:682`, `search_feature.go:193`, and `look.go:362` (wearable-noun header) | grep, BAR round 3 |
| `keywords.TryDirectionAlias` dereferences a nil table when keywords are not loaded (tests, tools) | `internal/keywords/keywords.go:200` |
| `ResolveLook` order: creatures (`ResolveTargetActor`, 127-140), pets, `lookNamesAnObject` (sealed crate or `FindVisibleContainerByName`, 215-221), then `FindKnownExitByName(char, ...)` (152) | `internal/actions/look.go` |
| `TestEveryPlainExitLookupIsRegistered` fails any unregistered `FindExitByName` under `internal/usercommands/`; `FindKnownExitByName(char, ...)` and `FindVisibleContainerByName(char, ...)` are the player-facing lookups; both are nil-safe for char (`KnowsSecretExit` checks `c == nil`, `character.go:684`), but `findExitByName` calls `keywords.TryDirectionAlias` (`rooms.go:2859`), so a caller in a test needs keywords seeded; the guards `TestMain` does not load them | `internal/guards/exit_lookup_guard_test.go:62`, `105`; `internal/rooms/known_exits.go:147`; `rooms.go:2582-2600`, `2844` |
| World guards load data with `rooms.LoadDataFiles()`, `items.LoadDataFiles()` and siblings | `internal/guards/coulee_npc_light_guard_test.go:85-89` |
| The noun text highlight in `look.go` sits inside `if !isSneaking` | `internal/usercommands/look.go:465-478` |
| No room YAML line-length guard exists; the room prose folder is `rooms.wrapProse(body, width)` / `canFoldProse` (`prose_wrap.go:348`, `204`) | `internal/rooms/prose_wrap.go` |

## Decisions taken without asking (this plan)

| Decision | Why | If wrong |
|---|---|---|
| No cache: `NounReadingOrder` computes per call | No per-round build reads Look (facts table); runtime writers replace `Nouns` wholesale, which a cache would have to hear | Add a cache if Task 8's measurement shows the Interact level too slow |
| A noun tag split by the wrap is closed at the line's end and reopened on the next line | `ApplyColors` shields only whole tags and the minimap is appended per line | None found |
| A shared word goes first to a key whose last word it is, then to the key sorted first | Owner ruling: "whole phrase first" keeps single words; their map-order randomness must go for the guard to pin anything; the head noun keeps today's usual answer ("oak" to "old oak", 4171, BAR round 4) | Plain sorted order |
| A fallback word is not lit when a container's or creature's name in the room (spawned or present) holds it anywhere (`util.NormalizeForMatch`, as look's substring fallback matches) | `look` reaches those by part of their name before nouns (11 lights reached a creature or container, BAR round 4) | A review row per light |
| Present players are not takers | Their names change every round; a player matched in part already gives way to a noun named in full | Add them, and light text per looker |
| A mob spec's name is read through a new name-only accessor, `mobs.SpecName` | `GetMobSpec` copies the whole Mob per call, on every room look and idle line | Cache names per room |
| Item text lights only an item noun spelled as its key (no article, no plural, no last word) | `FindItemNoun` matches the typed word exactly; lighting what it cannot reach breaks the noun colour's promise | Move `FindItemNoun` onto the shared matcher (#403) |
| "the the" is fixed on every line that prints a noun key (look, mob look, get, search ×3) | The owner's "Fix it" applied as its principle (spec 1.2) | Narrow to look's two lines |
| The fallback skip list is a short fixed set in `noun_find.go` (short direction aliases included) plus the room's exit names; the finder reads no keywords table | `util.strippablePrepositions` is a different list (leading words to drop); a lit word must not be one `look` sends elsewhere | Grow the set as the review finds words |
| One worktree and branch per drafter (`C:/tmp/dogmud-3n-<zone>`), up to four at once; the controller cherry-picks a zone, applies its outside list, then runs the full checks | A shared worktree let one drafter's half-written YAML fail another's world-loading tests (BAR round 4) | Drafting in series in one worktree |
| Review tables are written untracked to the main checkout's `3n-review/` and opened from there | The owner never opens worktree folders; tables are throwaway | Commit them under `docs/` |
| One shrinking pending-zone list in `internal/guards/testdata/noun_pending_zones.txt`, read by the label guard and the world test (both in `internal/guards`), edited only by the controller | 1,066 labels land zone by zone; parallel zone agents would collide on one list | None |
| The world test lives in `internal/guards` | Its `TestMain` puts the working directory at the repo root, so the real loaders work, and no seeded registry of another package is overwritten | `t.Chdir` in usercommands |
| A lit word not the key in full must reach its own noun through the matcher | One rule from the matcher itself, not a second list; 35 lights reached another noun (BAR round 3) | A review row per light |
| A noun named exactly like a creature or player seen here is left out of the deck | The owner's "Same rule as items" keeps an exactly named creature first; the list already shows it (a creature that wanders in, or a player whose name is a noun; spawned duplicates are removed from content) | Show both buttons |
| Rename sweeps grep the old word across `quests/`, `dialogue/`, `conversations/`, `templates/` and help, not only `noun:`/`on:` | Quest hints and help text tell players what to look at (`TestQuest28_LookLessonIsAHighlightedNoun`) | None |

---

## Task 1: The noun finder

**Files:**
- Create: `internal/rooms/noun_find.go`
- Modify: `internal/mobs/mobs.go` (`SpecName`), with a test in `internal/mobs` (a seeded spec's name; "" for an id with no spec)
- Test: `internal/rooms/noun_find_test.go`

- [ ] **Step 1: Write the failing table test**

```go
package rooms

import "testing"

func TestHighlightNouns_FindsNounsAsTheMatcherDoes(t *testing.T) {
	tag := func(s string) string { return `<ansi fg="noun">` + s + `</ansi>` }
	cases := []struct {
		name  string
		text  string
		nouns map[string]string
		want  string
	}{
		{"article dropped, case ignored", "Stalls ring the space.", map[string]string{"the stalls": "x"}, tag("Stalls") + " ring the space."},
		{"the article is never lit", "Walk past the stalls.", map[string]string{"the stalls": "x"}, "Walk past the " + tag("stalls") + "."},
		{"hyphen matches space", "a low well-trough catches", map[string]string{"the well trough": "x"}, "a low " + tag("well-trough") + " catches"},
		{"space matches hyphen", "the nave lamps glow", map[string]string{"nave-lamps": "x"}, "the " + tag("nave lamps") + " glow"},
		{"plural of the key", "two old barrels", map[string]string{"barrel": "x"}, "two old " + tag("barrels")},
		{"singular of the key", "one barrel", map[string]string{"barrels": "x"}, "one " + tag("barrel")},
		{"last word fallback", "two grizzled farmers argue", map[string]string{"the feuding farmers": "x"}, "two grizzled " + tag("farmers") + " argue"},
		{"full form beats fallback", "the old market cross and a cross", map[string]string{"the market cross": "x"}, "the old " + tag("market cross") + " and a cross"},
		{"whole words only", "you cannot afford it", map[string]string{"ford": "x"}, "you cannot afford it"},
		{"longest first", "Still deep water here, and water.", map[string]string{"water": "", "deep water": ""}, "Still " + tag("deep water") + " here, and " + tag("water") + "."},
		{"lit once per text", "a stone, a stone", map[string]string{"stone": "x"}, "a " + tag("stone") + ", a stone"},
		{"never inside markup", `<ansi fg="map-deep-water">~</ansi> water`, map[string]string{"water": "x"}, `<ansi fg="map-deep-water">~</ansi> ` + tag("water")},
		{"a key and a longer key ending in it", "a bench and a patient bench", map[string]string{"bench": "x", "patient bench": "y"}, "a " + tag("bench") + " and a " + tag("patient bench")},
		{"alias keys are found too", "a floor board creaks", map[string]string{"floorboard": "x", "floor board": ":floorboard"}, "a " + tag("floor board") + " creaks"},
		{"a noun and its alias lit once", "the flagstones and the floor", map[string]string{"floor": "x", "flagstones": ":floor"}, "the " + tag("flagstones") + " and the floor"},
		{"a hyphenated key never falls back to a word", "open to the south; a lean-to", map[string]string{"lean-to": "x"}, "open to the south; a " + tag("lean-to")},
		{"no function-word fallback", "the silky down they release", map[string]string{"cattail down": "x"}, "the silky down they release"},
		{"no direction fallback", "the Landings' south edge", map[string]string{"the road south": "x"}, "the Landings' south edge"},
		{"apostrophe key", "the potter's wheel turns", map[string]string{"the potter's wheel": "x"}, "the " + tag("potter's wheel") + " turns"},
		// "times" without the rule gives "tim", which no skip word blocks
		// (BAR round 4: the old "notes" case passed with the rule removed).
		{"an -es cut only after s, x, z, ch, sh", "Tim waves", map[string]string{"the old times": "x"}, "Tim waves"},
		{"an -es cut after ch is kept", "one bench", map[string]string{"benches": "x"}, "one " + tag("bench")},
		{"a noun across a line break", "the old\nwell stands", map[string]string{"old well": "x"}, "the " + tag("old\nwell") + " stands"},
		{"never inside a kept command tag", `type <ansi fg="command">enter portal</ansi> by the portal`, map[string]string{"portal": "x"}, `type <ansi fg="command">enter portal</ansi> by the ` + tag("portal")},
		{"never inside a creature name", `<ansi fg="mobname">the gate guard</ansi> at the gate`, map[string]string{"gate": "x"}, `<ansi fg="mobname">the gate guard</ansi> at the ` + tag("gate")},
		{"nothing to find", "plain text", map[string]string{"cave": "x"}, "plain text"},
	}
	for _, c := range cases {
		if got := HighlightNouns(c.text, c.nouns); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestHighlightNouns_NeverFallsBackToAnExitName(t *testing.T) {
	// "gate" is an exit here: `look gate` reaches the exit, so the fallback
	// of "the iron gate" must not light a bare "gate". The key in full still
	// lights.
	nouns := map[string]string{"the iron gate": "x"}
	if got := HighlightNouns("Beyond the gate.", nouns, "gate"); got != "Beyond the gate." {
		t.Fatalf("fallback lit an exit name: %q", got)
	}
	if got := HighlightNouns("The iron gate creaks.", nouns, "gate"); got != `The <ansi fg="noun">iron gate</ansi> creaks.` {
		t.Fatalf("the key in full: %q", got)
	}
}

func TestNounSpans_AreSortedAndKeyedByTheNoun(t *testing.T) {
	spans := FindNounSpans("Stalls ring the old market cross.", map[string]string{"the stalls": "", "the market cross": ""})
	if len(spans) != 2 || spans[0].Key != "the stalls" || spans[1].Key != "the market cross" || spans[0].Start != 0 {
		t.Fatalf("spans = %+v", spans)
	}
	// an alias's span carries the noun it names
	spans = FindNounSpans("a floor board creaks", map[string]string{"floorboard": "x", "floor board": ":floorboard"})
	if len(spans) != 1 || spans[0].Key != "floorboard" {
		t.Fatalf("alias spans = %+v", spans)
	}
}

func TestStripNounArticle(t *testing.T) {
	for in, want := range map[string]string{"the gate": "gate", "The Gate": "Gate", "a cache": "cache", "an urn": "urn", "the": "the", "theatre": "theatre", "gate": "gate"} {
		if got := StripNounArticle(in); got != want {
			t.Errorf("StripNounArticle(%q) = %q, want %q", in, got, want)
		}
	}
}
```

- [ ] **Step 2: Run to see it fail**

Run: `go test ./internal/rooms/ -run 'TestHighlightNouns|TestNounSpans|TestStripNounArticle' -count=1`
Expected: FAIL, `undefined: HighlightNouns` (and the other two).

- [ ] **Step 3: Write the finder**

```go
package rooms

import (
	"regexp"
	"sort"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/util"
)

// nounArticles are the leading words a noun key may carry that the text
// need not repeat: the key "the stalls" is found as "Stalls".
var nounArticles = [...]string{`the `, `a `, `an `}

// StripNounArticle is key without a leading "the", "a" or "an" (any case).
// A key that is only an article is kept whole.
func StripNounArticle(key string) string {
	for _, a := range nounArticles {
		if len(key) > len(a) && strings.EqualFold(key[:len(a)], a) {
			return key[len(a):]
		}
	}
	return key
}

// NounSpan is one noun found in a text: bytes [Start, End) of the text, and
// the noun key that found it.
type NounSpan struct {
	Start, End int
	Key        string
}

// nounForm is one spelling the finder looks for, lower case and
// hyphen-folded, and its rank among its key's spellings (0 best).
type nounForm struct {
	form string
	key  string
	rank int
}

// nounFallbackSkip are words a fallback or a plural spelling never lights:
// small function words a key's last word or a stripped "s" can leave
// ("lean tos" gives "to"), and directions and positions, which `look`
// sends to an exit or which name no thing (BAR round 2 found "to", "off",
// "down", "south", "above" and "ahead" lit). The key's own full spelling
// is never skipped.
var nounFallbackSkip = map[string]bool{
	`a`: true, `an`: true, `the`: true, `and`: true, `or`: true, `of`: true, `to`: true,
	`in`: true, `on`: true, `at`: true, `by`: true, `for`: true, `from`: true, `with`: true,
	`into`: true, `onto`: true, `off`: true, `out`: true, `over`: true, `under`: true,
	`up`: true, `down`: true, `it`: true, `is`: true, `as`: true, `away`: true, `back`: true,
	`north`: true, `south`: true, `east`: true, `west`: true, `northeast`: true,
	`northwest`: true, `southeast`: true, `southwest`: true, `above`: true, `below`: true,
	`ahead`: true, `behind`: true, `left`: true, `right`: true,
	`n`: true, `s`: true, `e`: true, `w`: true, `u`: true, `d`: true,
	`ne`: true, `nw`: true, `se`: true, `sw`: true, `not`: true,
}

// skipsFallback reports whether a fallback or plural spelling f must not be
// lit: a one-word form in nounFallbackSkip or one of notWords (the room's
// exit names). It reads no loaded game data (the keywords table is not
// loaded in tests or tools, BAR round 3), so the direction aliases are in
// the set itself.
func skipsFallback(f string, notWords map[string]bool) bool {
	if strings.Contains(f, ` `) {
		return false
	}
	return nounFallbackSkip[f] || notWords[f]
}

// finderVariants is util.NounNumberVariants(w) without an "-es" cut that
// leaves a stem not ending in s, x, z, ch or sh: "notes" gives "note",
// never "not"; "benches" still gives "bench". The finder only; the typed
// matcher's spelling rule is unchanged (#403).
func finderVariants(w string) []string {
	out := []string{}
	for _, v := range util.NounNumberVariants(w) {
		if strings.HasSuffix(w, `es`) && v == strings.TrimSuffix(w, `es`) {
			if !(strings.HasSuffix(v, `s`) || strings.HasSuffix(v, `x`) || strings.HasSuffix(v, `z`) || strings.HasSuffix(v, `ch`) || strings.HasSuffix(v, `sh`)) {
				continue
			}
		}
		out = append(out, v)
	}
	return out
}

// nounForms is every spelling of key the finder looks for, best first,
// each carrying noun (the key it lights: key itself, or an alias's
// target): the key without its leading article (the article is never lit,
// spec 3n section 1), then its singular and plural spellings
// (util.NounNumberVariants), then, for a key of more than one word as
// written, its last word alone and that word's spellings. A key that is
// one hyphenated word ("lean-to") gets no last-word fallback, and no
// spelling past the first may be a word skipsFallback refuses. The typed
// matcher accepts each of these for the key, so what is lit is what `look`
// reaches.
func nounForms(key, noun string, notWords map[string]bool) []nounForm {
	bare := strings.ToLower(strings.TrimSpace(StripNounArticle(strings.TrimSpace(key))))
	whole := util.NounHyphenFold(bare)
	out := []nounForm{}
	seen := map[string]bool{}
	add := func(f string, rank int) {
		f = strings.TrimSpace(f)
		if f == `` || seen[f] || (rank > 0 && skipsFallback(f, notWords)) {
			return
		}
		seen[f] = true
		out = append(out, nounForm{form: f, key: noun, rank: rank})
	}
	add(whole, 0)
	for _, v := range finderVariants(whole) {
		add(v, 1)
	}
	if words := strings.Fields(bare); len(words) > 1 {
		last := util.NounHyphenFold(words[len(words)-1])
		if !strings.Contains(last, ` `) {
			add(last, 2)
			for _, v := range finderVariants(last) {
				add(v, 3)
			}
		}
	}
	return out
}

// keptTagText marks text inside a kept command or mobname tag as blocked:
// a command to type and a creature's name are never lit as nouns.
var keptTagText = regexp.MustCompile(`(?s)<ansi\s+fg="(?:command|mobname)">.*?</ansi>`)

// foldForSearch is text lower-cased (ASCII only, so byte offsets hold) with
// each hyphen and line break read as a space, the folding nounForms applies
// to keys (a `|` description keeps its line breaks, so a noun can span one).
func foldForSearch(text string) string {
	b := []byte(text)
	for i, c := range b {
		switch {
		case c >= 'A' && c <= 'Z':
			b[i] = c + ('a' - 'A')
		case c == '-', c == '\n':
			b[i] = ' '
		}
	}
	return string(b)
}

// wordByte reports whether c continues a word: a letter, a digit or any
// byte of a multi-byte character. A match must not touch one on either side.
func wordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80
}

// FindNounSpans places each noun of nouns in text: one span per key, at the
// first free occurrence of its best spelling (nounForms), whole words only,
// never inside tag markup ("<...>"). Longer spellings claim first, so "deep
// water" is not split by "water", and a key's full spelling beats another
// key's last-word fallback of the same length. Alias entries (":target") are
// found by their own words, as the typed matcher accepts them, but claim and
// carry their target, so a noun is lit once however many names it has (an
// alias whose target is missing is skipped). notWords are words no fallback
// may light: a room passes its exit names (Room.HighlightText). The spans
// come back in text order, each keyed by the noun it names.
func FindNounSpans(text string, nouns map[string]string, notWords ...string) []NounSpan {
	if len(nouns) == 0 || text == `` {
		return nil
	}
	not := make(map[string]bool, len(notWords))
	for _, w := range notWords {
		not[strings.ToLower(w)] = true
	}
	low := foldForSearch(text)
	blocked := make([]bool, len(text))
	inTag := false
	for i := 0; i < len(text); i++ {
		if text[i] == '<' {
			inTag = true
		}
		blocked[i] = inTag
		if text[i] == '>' {
			inTag = false
		}
	}
	for _, loc := range keptTagText.FindAllStringIndex(text, -1) {
		for j := loc[0]; j < loc[1]; j++ {
			blocked[j] = true
		}
	}
	forms := []nounForm{}
	for key, v := range nouns {
		noun := key
		if target, alias := strings.CutPrefix(v, `:`); alias {
			if tv, ok := nouns[target]; !ok || strings.HasPrefix(tv, `:`) {
				continue
			}
			noun = target
		}
		forms = append(forms, nounForms(key, noun, not)...)
	}
	sort.Slice(forms, func(a, b int) bool {
		fa, fb := forms[a], forms[b]
		if len(fa.form) != len(fb.form) {
			return len(fa.form) > len(fb.form)
		}
		if fa.rank != fb.rank {
			return fa.rank < fb.rank
		}
		if fa.key != fb.key {
			return fa.key < fb.key
		}
		return fa.form < fb.form
	})
	claimed := map[string]bool{}
	spans := []NounSpan{}
	for _, f := range forms {
		if claimed[f.key] {
			continue
		}
		for from := 0; from+len(f.form) <= len(low); {
			idx := strings.Index(low[from:], f.form)
			if idx < 0 {
				break
			}
			start, end := from+idx, from+idx+len(f.form)
			free := (start == 0 || !wordByte(low[start-1])) && (end == len(low) || !wordByte(low[end]))
			for j := start; free && j < end; j++ {
				free = !blocked[j]
			}
			if free {
				for j := start; j < end; j++ {
					blocked[j] = true
				}
				claimed[f.key] = true
				spans = append(spans, NounSpan{Start: start, End: end, Key: f.key})
				break
			}
			from = start + 1
		}
	}
	sort.Slice(spans, func(a, b int) bool { return spans[a].Start < spans[b].Start })
	return spans
}

// HighlightNouns is text with each noun FindNounSpans places wrapped in the
// noun colour, as the text spells it: each noun once, at its first mention.
// It is the game's one noun highlighter: the room description, a room
// noun's own text, an item's text and a room's idle messages all use it
// (room text through Room.HighlightText, which adds the room's exit names).
func HighlightNouns(text string, nouns map[string]string, notWords ...string) string {
	spans := FindNounSpans(text, nouns, notWords...)
	if len(spans) == 0 {
		return text
	}
	var b strings.Builder
	last := 0
	for _, s := range spans {
		b.WriteString(text[last:s.Start])
		b.WriteString(nounTagOpen)
		b.WriteString(text[s.Start:s.End])
		b.WriteString(nounTagClose)
		last = s.End
	}
	b.WriteString(text[last:])
	return b.String()
}

// The noun tag HighlightNouns writes and BalanceNounTags repairs.
const (
	nounTagOpen  = `<ansi fg="noun">`
	nounTagClose = `</ansi>`
)

// HighlightText is room text (its description, a noun's text, an idle
// line) lit with the room's nouns. No fallback lights one of its exit
// names (`look <exit>` reaches the exit), and no fallback lights a word
// that a container's or a creature's name holds: look matches those by
// part of their name before it reaches a noun ("door" in 6025 reaches The
// Doorman, "bone" in 3082 the bones container; BAR round 4).
func (r *Room) HighlightText(text string) string {
	return highlightNounSpans(text, r.TextNounSpans(text))
}

// TextNounSpans are the spans HighlightText lights in text: the one answer
// the label guard checks too (Task 10), so the guard never reads a second
// copy of these rules.
func (r *Room) TextNounSpans(text string) []NounSpan {
	return findNounSpans(text, r.Nouns, nounSpanRules{
		notWords: slices.Collect(maps.Keys(r.Exits)),
		takers:   r.lookTakerNames(),
	})
}

// lookTakerNames are the names look tries before a room noun, by part of
// the name: the room's containers and its creatures, those it spawns
// (spawninfo, read from the mob specs, so the light is the same whoever is
// home) and those present now. Lower case.
func (r *Room) lookTakerNames() []string
```

Restructure the code above so that one unexported core does the work and the exported calls are thin:

```go
// nounSpanRules bend the one finder for a caller. notWords are whole words
// no fallback may light; takers are names a fallback may not be part of;
// exactOnly keeps rank-0 forms whose text is the key as written (item
// nouns: Character.FindItemNoun matches the typed word exactly, and the
// typed word has lost any leading "the", so a key "the hood" is never lit).
type nounSpanRules struct {
	notWords  []string
	takers    []string
	exactOnly bool
}

func findNounSpans(text string, nouns map[string]string, rules nounSpanRules) []NounSpan
func highlightNounSpans(text string, spans []NounSpan) string

func FindNounSpans(text string, nouns map[string]string, notWords ...string) []NounSpan {
	return findNounSpans(text, nouns, nounSpanRules{notWords: notWords})
}

func HighlightNouns(text string, nouns map[string]string, notWords ...string) string {
	return highlightNounSpans(text, FindNounSpans(text, nouns, notWords...))
}

// HighlightItemNouns is an item's text lit with its nouns, each only where
// the text spells the key itself (rules.exactOnly).
func HighlightItemNouns(text string, nouns map[string]string) string {
	return highlightNounSpans(text, findNounSpans(text, nouns, nounSpanRules{exactOnly: true}))
}
```

In `findNounSpans`, a form of rank above 0 is refused when any taker name holds it anywhere: `strings.Contains(util.NormalizeForMatch(name), form)` (`util.go:564`). Look's creature and container matches go through `util.FindMatchIndexIn`, which tries a prefix of the whole name and then any substring (`util.go:484-496`, `stringMatch` 571), so "bar" reaches "Neva the barmaid" and "prime" reaches "Warden-Prime"; rank 0 is never refused by a taker (a noun named like a container or creature is left off the deck and listed for review, Task 12 list 6). With `exactOnly`, keep only rank-0 forms that equal `util.NounHyphenFold(strings.ToLower(key))` (the rank-0 form is hyphen-folded, so a hyphenated key would never match itself as written) and whose key has no leading article.

`lookTakerNames` reads `r.Containers` keys; each `r.SpawnInfo[i]` with a `MobId` (`spawninfo.go:11`): its `Name` override when set (`spawninfo.go:24`), else the spec's name through a new name-only accessor in `internal/mobs`:

```go
// SpecName is the name of the mob spec mobId, or "" when no spec is
// loaded: read under the registry's lock with no copy of the Mob
// (GetMobSpec copies the whole spec, mobs.go:839-846, too dear for every
// room look and idle line).
func SpecName(mobId MobId) string
```

(read `GetMobSpec` for the map and lock it uses); and `r.GetMobs()` through `mobs.GetInstance(id)`, skipping a nil instance (one can go between the two calls). Rooms already imports mobs. Players present are not takers: player names come and go every round, and a player is reached by name only when named exactly or matched in part with no noun named in full (Task 4 Step 4c). With no mob specs loaded (unit tests, tools) the spawn names are simply absent.

Add `"maps"` and `"slices"` to the imports. Add tests:
- `(&Room{Nouns: {"the iron gate": "x"}, Exits: {"gate": {}}}).HighlightText("Beyond the gate.")` lights nothing (build `Exits` as `map[string]exit.RoomExit{"gate": {}}`);
- `(&Room{Nouns: {"bones": "x"}, Containers: {"bones": ...}})` with text "a heap of bone": "bone" not lit (a rank-1 form inside a container's name);
- `findNounSpans("an iron door", {"iron door": "x"}, nounSpanRules{takers: []string{"the doorman"}})` lights "iron door" (rank 0 is never refused), and with text "the door" lights nothing;
- `HighlightItemNouns("Two hoods hang here.", {"hood": "x"})` lights nothing (a plural `FindItemNoun` cannot reach); `HighlightItemNouns("Its hood is up.", {"hood": "x"})` lights "hood"; with `{"the hood": "x"}` it lights nothing.

Keep the literal `fg="noun"` out of every comment in `noun_find.go`: Task 5 pins the file at one such occurrence (the `nounTagOpen` constant).

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/rooms/ -run 'TestHighlightNouns|TestNounSpans|TestStripNounArticle|HighlightText' -count=1`
Expected: PASS. Then break one rule at a time (drop the boundary check; search the key with its article; drop the hyphen fold; sort shortest first; drop the skip check; claim by the alias's own key; use `util.NounNumberVariants` in place of `finderVariants`; drop the taker check; drop `exactOnly`) and see the matching case fail each time; restore. Report the nine.

- [ ] **Step 5: Commit**

```bash
git add internal/rooms/noun_find.go internal/rooms/noun_find_test.go
git commit -F - <<'EOF'
feat(rooms): one noun finder with the typed matcher's rules (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 2: Room text lit before the wrap, tags balanced per line

**Files:**
- Modify: `internal/rooms/noun_find.go` (add `BalanceNounTags`)
- Modify: `internal/rooms/roomdetails.go` (`wrapDescriptionParts` 618-633; delete `highlightNouns` and its doc comment 635-720; drop the `sort` import if nothing else uses it)
- Modify: `internal/rooms/rooms.go` (delete `GetDescriptionFormatted` 2162-2173)
- Modify: `internal/rooms/roomdetails_noun_highlight_test.go` (drop `TestHighlightNouns_LongerNounFirst`, covered by Task 1)
- Modify: `internal/rooms/rooms_test.go` (delete the two `GetDescriptionFormatted` tests, 1421-1440 and 2149-2160)
- Modify: `internal/rooms/roomdetails_wrap_width_test.go` (its width test 40-52 moves onto `GetDetails`)
- Modify: `internal/guards/one_word_wrapper_guard_test.go` (`oneWrapperAllowed["internal/rooms.wrapDescriptionParts"]`'s reason says it "highlights nouns"; reword it to what the function still does, keeping the entry)
- Modify: `internal/mapper/context.md:181`, the comments at `internal/mapper/maptag_test.go:20` and `internal/questengine/quest28_teaching_steps_test.go:230`, and `internal/rooms/context.md:237`, `:980` (each names `highlightNouns` or `GetDescriptionFormatted`)

- [ ] **Step 1: Write the failing tests** in `roomdetails_noun_highlight_test.go` (add `"github.com/GoMudEngine/GoMud/internal/util"` to its imports):

```go
// Every line of a lit description holds whole noun tags: a noun the wrap
// splits is closed at the line's end and reopened on the next (3n).
func assertBalancedNounTags(t *testing.T, desc string) {
	t.Helper()
	for line := range strings.SplitSeq(desc, "\n") {
		if o, c := strings.Count(line, `<ansi fg="noun">`), strings.Count(line, `</ansi>`); o > c {
			t.Errorf("unbalanced noun tag on line %q", line)
		}
		if tagInsideTag.MatchString(line) {
			t.Errorf("tag inside a tag on line %q", line)
		}
	}
}

// splitFiller is the "x " pairs that put "the market" at the end of a line
// of width w and push " cross" onto the next: 2k+10 <= w < 2k+16.
func splitFiller(w int) string { return strings.Repeat("x ", (w-12)/2) }

// assertNounSplit requires "market" lit at the end of one line and "cross"
// lit at the start of the next: the wrap really split the noun.
func assertNounSplit(t *testing.T, desc string) {
	t.Helper()
	lines := strings.Split(desc, "\n")
	for i := 0; i+1 < len(lines); i++ {
		if strings.Contains(lines[i], `<ansi fg="noun">market</ansi>`) && strings.Contains(lines[i+1], `<ansi fg="noun">cross</ansi>`) {
			return
		}
	}
	t.Fatalf("the noun was not split across two lit lines: %q", desc)
}

func TestGetDetails_ANounAcrossTheWrapIsLitOnBothLines(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Description = splitFiller(viewer.WrapWidth()) + "the market cross stands here."
	r.Nouns = map[string]string{"the market cross": "A cross."}
	desc := GetDetails(r, viewer).Description
	assertNounSplit(t, desc)
	if strings.Contains(desc, `<ansi fg="noun"></ansi>`) {
		t.Errorf("an empty noun tag: %q", desc)
	}
	if strings.Contains(desc, `<ansi fg="noun">the`) {
		t.Errorf("the article is lit: %q", desc)
	}
	assertBalancedNounTags(t, desc)
	for line := range strings.SplitSeq(desc, "\n") {
		if util.VisibleWidth(line) > viewer.WrapWidth() {
			t.Errorf("line over the wrap width: %q", line)
		}
	}
}

func TestGetDetails_KeysWithArticlesAndHyphensAreLit(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Description = "Stalls ring the square, and a low well-trough catches water."
	r.Nouns = map[string]string{"the stalls": "x", "the well trough": "y"}
	desc := GetDetails(r, viewer).Description
	for _, want := range []string{`<ansi fg="noun">Stalls</ansi>`, `<ansi fg="noun">well-trough</ansi>`} {
		if !strings.Contains(desc, want) {
			t.Errorf("missing %s in %q", want, desc)
		}
	}
}

func TestGetDetails_ANounAcrossTheWrapBesideAndAboveTheMinimap(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Nouns = map[string]string{"the market cross": "A cross."}
	row := mapTile("deep-water", "~") + mapTile("cave", "C") + mapTile("deep-water", "~")
	// Beside the map the text wraps at the viewer's width less the map and
	// its gap (read the width GetDetails passes at roomdetails.go:146; 72
	// at 80 today).
	r.Description = splitFiller(besideMapWidth(viewer, row)) + "the market cross stands here."
	desc := GetDetails(r, viewer, []string{row, row, row}).Description
	assertNounSplit(t, desc)
	assertBalancedNounTags(t, desc)
	// The minimap above the text: a viewer at or under minimapAboveWidth.
	narrowViewer(t, viewer)
	r.Description = splitFiller(viewer.WrapWidth()) + "the market cross stands here."
	desc = GetDetails(r, viewer, []string{row, row, row}).Description
	assertNounSplit(t, desc)
	assertBalancedNounTags(t, desc)
}

func TestGetDetails_ANounAcrossTheWrapInAColouredModifierStaysWhole(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Nouns = map[string]string{"the market cross": "A cross."}
	desc := descriptionUnderColouredModifier(t, r, viewer, splitFiller(viewer.WrapWidth())+"the market cross.")
	assertNounSplit(t, desc)
	assertBalancedNounTags(t, desc)
}
```

`mapTile` and `tagInsideTag` exist in this file; a test user wraps at 80. Write `besideMapWidth(viewer, row)` from the width arithmetic at `roomdetails.go:143-156` (do not hard-code 72). Write `narrowViewer` (set the viewer's wrap width to `minimapAboveWidth` or less, as `roomdetails_wrap_width_test.go` sets a width) and `descriptionUnderColouredModifier` (the setup `TestGetDetails_NounsHighlightInsideAColouredModifier` does, pulled into a helper that both tests use). Move `TestGetDescriptionFormatted_UsesTheWidthItIsGiven`'s check onto `GetDetails` at widths 40 and 72.

- [ ] **Step 2: Run to see them fail**

Run: `go test ./internal/rooms/ -run 'TestGetDetails_ANoun|TestGetDetails_KeysWith' -count=1`
Expected: FAIL (no tag on "Stalls"; unbalanced or missing tags across the wrap).

- [ ] **Step 3: Add `BalanceNounTags`** to `noun_find.go`:

```go
// BalanceNounTags closes a noun tag the wrap left open at a line's end and
// reopens it at the next line's start, so every line holds whole tags: the
// colour wrapper shields only whole tags (colorpatterns.ApplyColors) and the
// minimap is appended to each line beside the text. An open tag the wrap
// left with nothing after it (util.SplitString keeps a zero-width tag on
// the line before a word it moves down, BAR round 2) moves to the next
// line, with the space before it, so no empty tag is written. A noun span
// never holds "<" (FindNounSpans skips markup), so the first close after
// an open is its own.
func BalanceNounTags(lines []string) []string {
	carry := false
	for i, l := range lines {
		if carry {
			l = nounTagOpen + l
		}
		if before, bare := strings.CutSuffix(l, nounTagOpen); bare {
			lines[i], carry = strings.TrimRight(before, ` `), true
			continue
		}
		o := strings.LastIndex(l, nounTagOpen)
		carry = o >= 0 && !strings.Contains(l[o+len(nounTagOpen):], nounTagClose)
		if carry {
			l += nounTagClose
		}
		lines[i] = l
	}
	return lines
}
```

Add a table test for it beside Task 1's: a tag opened on line 1 and closed on line 3 gives three balanced lines; a line ending in a bare open tag (`"x the <ansi fg=\"noun\">"`, `"market cross</ansi> here"`) gives `"x the"` and `"<ansi fg=\"noun\">market cross</ansi> here"`; lines with no tag are unchanged.

- [ ] **Step 4: Light before the wrap**

```go
// wrapDescriptionParts lights each part's nouns on its unwrapped text
// (HighlightNouns, the one highlighter), wraps it (util.SplitString treats
// tags as zero width), balances any noun tag the wrap split
// (BalanceNounTags), then colours each line. ApplyColorPattern leaves whole
// noun tags alone, so a noun keeps its highlight in the description and in
// any modifier, coloured or not (#455).
func wrapDescriptionParts(parts []descriptionPart, width int, r *Room) []string {
	var lines []string
	for _, p := range parts {
		for _, line := range BalanceNounTags(util.SplitString(r.HighlightText(p.text), width)) {
			lines = append(lines, colorpatterns.ApplyColorPattern(line, p.colorPattern))
		}
	}
	return lines
}
```

Its three callers in `GetDetails` (141, 146, 160) pass `r`; drop the `nouns := r.Nouns` local (129) if nothing else reads it. Delete `highlightNouns`, `GetDescriptionFormatted` and the tests named above; fix `internal/mapper/context.md:181` to name `rooms.HighlightNouns` (lit on the unwrapped text, tags balanced per line, before the minimap joins).

- [ ] **Step 5: Run**

Run: `go test ./internal/rooms/ ./internal/mapper/ ./internal/guards/ ./internal/narration/ ./internal/usercommands/ ./modules/gmcp/ -count=1` (the last two render rooms through `GetDetails` too: `sit_test.go`, `conversation_marker_test.go`, `gmcp.RoomMarker_test.go`, `gmcp.SecretExitFound_test.go`)
Expected: PASS. If a golden under `internal/guards/testdata` or the narration snapshot changes, regenerate it only after reading the diff: the only allowed changes are noun tags (more nouns lit, the article no longer lit, a split noun tagged on both lines). Anything else: stop and report.

- [ ] **Step 6: Commit** (every file above): `feat(rooms): room text lights nouns through the finder before the wrap (#779 3n)`.

## Task 3: Noun, item and idle text through the finder; "the the"

**Files:**
- Modify: `internal/usercommands/look.go` (396-398 item text; 459 header; 474-478 noun text; 480-481 emote)
- Modify: `internal/mobcommands/look.go:102-105` (emote)
- Modify: `internal/usercommands/get.go:719`, `internal/actions/search.go:235`, `:237`, `:675`, `:682`, `internal/actions/search_feature.go:193`, `internal/usercommands/look.go:362` ("the " + a noun key)
- Modify: `internal/hooks/NewRound_RoomIdle.go:27-43`
- Modify: `internal/guards/messaging_surface_guard_test.go:1384` (the narration audit's entry for look's noun event)
- Test: `internal/usercommands/look_noun_highlight_test.go` (create); `internal/hooks/room_idle_ambient_test.go`

- [ ] **Step 1: Write the failing tests**

```go
package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

func lookOutput(t *testing.T, user *users.UserRecord, room *rooms.Room, rest string) string {
	t.Helper()
	events.DrainQueuedMessagesForTest(user.UserId)
	handled, err := Look(rest, user, room, 0)
	require.True(t, handled)
	require.NoError(t, err)
	return strings.Join(events.DrainQueuedMessagesForTest(user.UserId), "\n")
}

// Looking at a room noun lights the room's other nouns in its text by the
// finder's rules, and names the noun once with its article (3n).
func TestLook_ANounsTextLightsOtherNounsAndNamesItOnce(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	old := room.Nouns
	room.Nouns = map[string]string{"the market cross": "Water runs from the well-trough at its foot.", "the well trough": "A trough."}
	t.Cleanup(func() { room.Nouns = old })
	out := lookOutput(t, user, room, "the market cross")
	require.Contains(t, out, `<ansi fg="noun">well-trough</ansi>`)
	require.Contains(t, out, `You look at the <ansi fg="noun">market cross</ansi>:`)
	require.NotContains(t, out, `the the`)
}
```

Add `users` and `rooms` imports. Add the item case (an item spec with `Nouns: {"hood": ...}` whose description says "Hood": lit; a second item whose description holds only "hoods": nothing lit, since `FindItemNoun` matches exactly), following `look_item_noun_test.go`'s fixture. For the emote, follow how the package's tests read what the room hears (grep `SendTextVisualHidingNames` in `internal/usercommands/*_test.go` for a capture), and assert "is examining the <ansi fg=\"noun\">market cross</ansi>." with no "the the". In `room_idle_ambient_test.go` add: a room with `Nouns: {"the notice board": "x"}` sending "Wind rattles the notice-board." delivers `<ansi fg="noun">notice-board</ansi>` and leaves the ambient key on the raw text (read the file for how it captures a send).

- [ ] **Step 2: Run to see them fail**: `go test ./internal/usercommands/ ./internal/hooks/ -run 'TestLook_ANounsText|TestLook_AnItemsText|Idle' -count=1`.

- [ ] **Step 3: Change the code**

`look.go:396-398`:

```go
		itemDesc := rooms.HighlightItemNouns(lookItem.LongDescriptionFor(user.UserId), lookItem.GetSpec().Nouns)
```

`look.go:459`:

```go
			fmt.Sprintf(`You look at the <ansi fg="noun">%s</ansi>:`, rooms.StripNounArticle(foundNoun)),
```

`look.go:465-478`: the noun text is lit for every looker, sneaking or not (today it sits inside `if !isSneaking`, so a sneaking looker reads it unlit). Move the light above the `if !isSneaking` block, removing the dead `renderNouns` flag and keeping its history comment as one line:

```go
		// Nouns in a noun's own text are lit for every looker (3n; universal
		// since 2026-06-12), by the one finder.
		foundDesc = room.HighlightText(foundDesc)
```

Add a test: a sneaking looker (read how `look.go` decides `isSneaking` and set that state) sees the other noun lit.

`look.go:480-481` and `mobcommands/look.go:105`: the same `rooms.StripNounArticle(foundNoun)` in the "is examining the" line. Likewise `rooms.StripNounArticle(<key>)` where `get.go:719`, `search.go:235`, `:237`, `:675`, `:682`, `search_feature.go:193` and `look.go:362` print "the " before a noun key (read each line first; change only the key's argument, not the format string). Add a test per line (a noun key "the old well" printed once with one "the"), following each file's existing tests for how its output is captured.

**The narration audit.** Replacing the noun-text loop changes `TestNarrationSitesMatchViewpointAudit`'s fingerprint for look's noun event: it then reports the `You look at the <ansi fg="noun">%s</ansi>:` line as unregistered and the `is examining the` entry (`messaging_surface_guard_test.go:1384`) as stale (BAR round 2 probe). Re-key that registry entry as the guard's failure message names, keeping its verdict, flags and reason word for word. Never loosen the guard.

`NewRound_RoomIdle.go:39`:

```go
	// Idle text is room text: lit by the one finder with the nouns of the
	// room that shows it (a borrowed set included), so a lit word is one the
	// player can look at here (3n). The ambient key stays the authored text.
	sendVisualRoomText(room, messaging.CategoryRoomIdle, room.HighlightText(msg), plan.Exclude...)
```

Keep each comment above the changed lines, reworded to name the one finder.

- [ ] **Step 4: Run** the tests above and `go test ./internal/usercommands/ -run Look -count=1`, `go test ./internal/hooks/ ./internal/mobcommands/ ./internal/actions/ ./internal/guards/ ./internal/narration/ -count=1`. Expected: PASS.

- [ ] **Step 5: Commit**: `feat: noun, item and idle text light nouns through the finder; one article (#779 3n)`.

## Task 4: One matcher that tries the whole name first; items and creatures matched in part give way

**Files:**
- Modify: `internal/rooms/rooms.go` (`findNounIn` 2686-2786; new `NounNamedInFull` and `FindLookNoun` beside `FindNoun`)
- Modify: `internal/rooms/noun_find.go` (a lit word not the key in full must reach its noun)
- Modify: `internal/actions/look.go` (`ResolveLook`'s creature step, 127-140)
- Modify: `internal/usercommands/look.go:372-373`, `444-451`
- Test: `internal/rooms/noun_whole_phrase_test.go` (create); `internal/rooms/noun_find_test.go`; `internal/usercommands/look_noun_highlight_test.go`; an `internal/actions` look test

- [ ] **Step 1: Write the failing tests**

```go
package rooms

import "testing"

func TestFindNoun_TheWholePhraseWinsOverAWord(t *testing.T) {
	r := &Room{Nouns: map[string]string{"hearth": "a", "hearth marks": "b", "market cross": "c", "market stalls": "d", "the old well": "e", "the potter's wheel": "f", "wheel": "g"}}
	for typed, want := range map[string]string{
		"hearth marks":  "hearth marks",
		"hearth":        "hearth",
		"market stalls": "market stalls",
		"market cross":  "market cross",
		"old well":      "the old well", // the key with its article, typed without
		"hearth-marks":   "hearth marks",
		"potter's wheel": "the potter's wheel", // an apostrophe takes the same path
		"Hearth Marks":   "hearth marks",       // case ignored
	} {
		for range 30 { // past Go's map order
			if got, _ := r.FindNoun(typed); got != want {
				t.Fatalf("FindNoun(%q) = %q, want %q", typed, got, want)
			}
		}
	}
}

func TestFindNoun_ASharedWordResolvesTheSameEveryTime(t *testing.T) {
	r := &Room{Nouns: map[string]string{"market cross": "c", "market stalls": "d"}}
	first, _ := r.FindNoun("market")
	for range 50 {
		if got, _ := r.FindNoun("market"); got != first {
			t.Fatalf("FindNoun(market) = %q then %q", first, got)
		}
	}
	if first != "market cross" {
		t.Errorf("a shared word resolves to %q, want the key sorted first", first)
	}
}

func TestFindLookNoun_AFoundHiddenNounNamedInFullBeatsAWord(t *testing.T) {
	r := &Room{
		Nouns:       map[string]string{"root tangle": "a"},
		HiddenNouns: map[string]HiddenNoun{"root-gap": {Description: "b"}},
	}
	found := func(k string) bool { return k == "root-gap" }
	for range 30 {
		if key, _, hidden := r.FindLookNoun("root-gap", found); key != "root-gap" || !hidden {
			t.Fatalf("FindLookNoun(root-gap) = %q hidden=%v", key, hidden)
		}
	}
	if key, _, _ := r.FindLookNoun("root-gap", func(string) bool { return false }); key != "root tangle" {
		t.Errorf("before it is found, %q", key)
	}
}

func TestNounNamedInFull_OnlyAWholeName(t *testing.T) {
	r := &Room{Nouns: map[string]string{"the stone": "a", "the welcome stone": "b", "Elgar's grave": "c", "graves": "d"}}
	for typed, want := range map[string]string{
		"stone":         "the stone",
		"the stones":    "the stone",
		"welcome stone": "the welcome stone",
		"welcome":       "",
		"elgar's grave": "Elgar's grave", // a capitalised key, typed lower case
		"graves":        "graves",
		"grave":         "", // a word of "Elgar's grave": not "graves" by spelling
	} {
		key, _, _, ok := r.NounNamedInFull(typed, func(string) bool { return false })
		if key != want || ok != (want != "") {
			t.Errorf("NounNamedInFull(%q) = %q, %v; want %q", typed, key, ok, want)
		}
	}
	// FindNoun still reaches Elgar's grave by its word, as quest 20 expects.
	for range 30 {
		if got, _ := r.FindNoun("grave"); got != "Elgar's grave" {
			t.Fatalf("FindNoun(grave) = %q", got)
		}
	}
}

func TestFindNoun_AnExactHyphenKeyStillWins(t *testing.T) {
	// The phrase is tried as typed before it is hyphen-folded
	// (noun_hyphen_test.go's TestFindNoun_ExactHyphenKeyWinsOverSpaceKey).
	r := &Room{Nouns: map[string]string{"bench-vise": "a", "bench vise": "b"}}
	for range 30 {
		if got, _ := r.FindNoun("bench-vise"); got != "bench-vise" {
			t.Fatalf("FindNoun(bench-vise) = %q", got)
		}
	}
}
```

In `noun_find_test.go`, the finder now asks the matcher about every light that is not a key in full (spec section 1):

```go
func TestHighlightNouns_ALooseLightMustReachItsNoun(t *testing.T) {
	// "brick", the singular of "stacked bricks", would send `look brick` to
	// "brick kilns" (the word alias of its first word): not lit.
	// "farmers" reaches "the feuding farmers": lit. (A last word of its own
	// key, "brick" for "drying brick", now reaches that key: Step 3's
	// shared-word order, so it is no example here; BAR round 5.)
	nouns := map[string]string{"stacked bricks": "x", "brick kilns": "y"}
	if got := HighlightNouns("a brick lies here", nouns); got != "a brick lies here" {
		t.Fatalf("got %q", got)
	}
	if got := HighlightNouns("two grizzled farmers", map[string]string{"the feuding farmers": "x"}); got != `two grizzled <ansi fg="noun">farmers</ansi>` {
		t.Fatalf("got %q", got)
	}
}
```

And in `internal/usercommands/look_noun_highlight_test.go` (Task 3's file), the own-item rule (owner 2026-12-07, "Noun in full wins"):

```go
// A room noun named in full beats a carried item the words match only in
// part; an item named exactly still wins (3n).
func TestLook_ANounNamedInFullBeatsAnItemMatchedInPart(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	item := givePartNameItem(t, user)  // see below
	word := partOfName(t, item.Name()) // a whole word of its name, not the whole name
	old := room.Nouns
	room.Nouns = map[string]string{word: "Something of the room alone."}
	t.Cleanup(func() { room.Nouns = old })
	require.Contains(t, lookOutput(t, user, room, word), "Something of the room alone.")
	require.Contains(t, strings.ToLower(lookOutput(t, user, room, item.Name())), strings.ToLower(item.Name()))
}
```

The noun's description holds no word the finder would light (Task 3 lights the noun's own text), and the item check ignores case (look shows "Glass Sun Stone" for the name "glass sun stone"). Write `givePartNameItem` following `look_item_noun_test.go:40-46`: the seeded Chain Mail (no `NameSimple`), put in the backpack and taken out when t ends; and `partOfName` (its last word, "mail"), requiring that word is neither `Name()` nor `NameSimple()` (`NameMatch` also checks `NameSimple`, `items.go:629-645`: Iron Sword's "Sword" would be a full match and rightly win, BAR round 6). Before Step 5's look.go change the first assertion fails: `FindItem` matches the word inside the item's name.

And the creature rule (owner 2026-12-07, "Same rule as items"), in `internal/actions` beside its `ResolveLook` tests (read them for how a room with a mob is set up): a mob named "Neva the barmaid" and a room noun "bar": `ResolveLook(actor, "bar")` does not resolve the mob (the noun is reached later); `ResolveLook(actor, "neva the barmaid")` and `ResolveLook(actor, "neva")` still resolve her (a name typed exactly, or no noun named in full). The same three cases with a second player named "Barnaby" against a noun "barn" (spec 1.1 and 2 name players too).

- [ ] **Step 2: Run to see them fail**: `go test ./internal/rooms/ -run 'TestFindNoun_|TestFindLookNoun|TestNounNamedInFull|ALooseLight' -count=1`, `go test ./internal/usercommands/ -run TestLook_ANounNamedInFull -count=1`, and the actions test.

- [ ] **Step 3: One named-in-full step, inside the matcher.** Every caller (look, search, get, mob look, the parser, quest events through `NounNamedBy`) goes through `findNounIn`, so the step lives there and they all agree (BAR round 3 measured 7 typed forms where a look-only step would disagree with the quest event).

```go
// namedInFull is the key of nouns that phrase names by the key's own words:
// the key with or without a leading "the"/"a"/"an", case ignored, as typed
// or hyphen-folded; then a singular or plural spelling of a key, but only
// when phrase is not itself a word of another key (so "grave" reaches
// "Elgar's grave" by its word, as quest 20 sends players, not "graves" by
// spelling). Keys are compared case-folded, so "Elgar's grave" and
// "Blooming" are reachable. Spec 3n section 1.1; #403 owns the wider rule.
func namedInFull(nouns map[string]string, phrase string) (key string, ok bool)
```

- Compare the phrase as typed first, then hyphen-folded (an exact `bench-vise` key beats `bench vise`, `noun_hyphen_test.go`). Strip enclosing quotes only; apostrophes stay.
- Forms of a key: `strings.ToLower(key)`, `StripNounArticle` of it, and the phrase with a leading article stripped compared against both.
- A key whose value is an alias (`":target"`) names its target.
- Iterate keys sorted (`slices.Sorted(maps.Keys(nouns))`), so ties resolve the same way every time.

In `findNounIn`: first `namedInFull` (any phrase, one word or more); then the existing word logic, with the word aliases built so a shared word goes first to a key whose last word it is ("oak" to "old oak", not "oak bark", room 4171: the old matcher's usual answer, BAR round 4), then to keys in sorted order and the two fallback loops (2747, 2768) ranged over sorted keys. Pull the repeated "direct match or single-level alias" block into `resolveNounName(roomNouns map[string]string, name string) (key, desc string, ok bool)` and use it everywhere it repeats.

- [ ] **Step 4: `NounNamedInFull` and `FindLookNoun`** beside `FindNoun`:

```go
// NounNamedInFull is the room noun, or found hidden noun, that phrase
// names in full (namedInFull over the visible nouns, then over the found
// hidden keys). hidden reports a hidden noun; found says which hidden keys
// the looker has found. Owner 2026-12-07: a noun named in full beats an own
// item, creature or player matched only by part of its name ("Noun in full
// wins", "Same rule as items") and, when found, a hidden noun named in full
// beats a word of a visible noun ("Both").
func (r *Room) NounNamedInFull(phrase string, found func(key string) bool) (key, desc string, hidden, ok bool)

// FindLookNoun is what `look <phrase>` reaches among the room's nouns and
// found hidden nouns: FindNoun (whose first step is the named-in-full one),
// except that a found hidden noun named in full wins over a visible noun
// reached only by a word; then FindHiddenNoun over the found ones. hidden
// reports a hidden noun.
func (r *Room) FindLookNoun(phrase string, found func(key string) bool) (key, desc string, hidden bool)
```

A hidden key counts only when `found(key)`, and resolves to its `Description`. Visible keys before hidden keys when both are named in full.

- [ ] **Step 4b: The finder asks the matcher.** In `FindNounSpans`, a form of rank above 0 (not the key in full) claims a span only when the typed matcher sends that word to the same noun: `(&Room{Nouns: nouns}).FindNoun(form)` resolves (through aliases) to the form's noun. A rank-0 form needs no check. This replaces a second rule with the matcher's own answer (BAR round 3: 35 lights reached another noun).

- [ ] **Step 4c: Creatures and players matched in part give way** (owner 2026-12-07, "Same rule as items"). In `ResolveLook` (`internal/actions/look.go:127-140`), after `ResolveTargetActor` finds a target: if `!NamedExactly(target.GetName(), lookAt)`, where

```go
// NamedExactly reports whether typed names name in full: both case-folded,
// a trailing "#N" instance suffix dropped from typed, a leading "the", "a"
// or "an" stripped from both (rooms.StripNounArticle). The one comparison
// for "a creature or player named exactly" (look and the touch deck, 3n).
func NamedExactly(name, typed string) bool
```

(add it in `internal/actions/look.go` with a table test), and `room.NounNamedInFull(lookAt, <the looker's discoveries>)` names a noun, drop the target and go on (the noun is reached later in look's chain). This sits in `ResolveLook`, so the mob look follows it too. Pets by name (`FindByPetName`) are left as they are; ask before changing them.

- [ ] **Step 5: look.go uses them.** In `look.go:372-373`, after `FindItem`:

```go
	lookItem, lookDestination, foundItem := user.Character.FindItem(lookAt)
	// A room noun named in full beats an item the words match only in part
	// (owner 2026-12-07, "Noun in full wins"): "look stone" in a room with a
	// stone shows the stone, not a carried sunstone. An item named exactly
	// still wins.
	if foundItem {
		if _, full := lookItem.NameMatch(lookAt, false); !full {
			if _, _, _, named := room.NounNamedInFull(lookAt, discovered(user, room)); named {
				foundItem = false
			}
		}
	}
```

and at `look.go:444-451` replace `FindNoun` plus the hidden fallback with one call:

```go
	foundNoun, foundDesc, _ := room.FindLookNoun(lookAt, discovered(user, room))
```

(`FindLookNoun` already returns a hidden noun's `Description`; nothing after this line needs the flag, and an unused variable does not compile.)

with

```go
// discovered is the hidden-noun check for user in room.
func discovered(user *users.UserRecord, room *rooms.Room) func(string) bool {
	// look.go:445's hidden branch checked user != nil; keep it.
	return func(k string) bool { return user != nil && user.Character != nil && user.Character.HasDiscovery(room.RoomId, k) }
}
```

Read the current lines first and keep their behaviour for every case these tests do not change (the hidden branch's text, the quest events it raises).

- [ ] **Step 6: Run** `go test ./internal/rooms/ ./internal/usercommands/ ./internal/questengine/ ./internal/actions/ ./internal/mobcommands/ ./internal/parser/ ./internal/guards/ -count=1`. Expected: PASS (quest noun triggers go through `FindNoun` and must keep passing). `NounNamedBy`'s own tests (`noun_named_by_test.go`, `noun_hyphen_test.go`) must pass unchanged; `TestQuest28_LookLessonIsAHighlightedNoun` must pass (the "guide" noun in 6258 is still there at this task; Task 13 moves the lesson to "hands").

- [ ] **Step 7: Commit**: `fix(rooms): one matcher tries the whole name first; items and creatures matched in part give way (#779 3n)`.

## Task 5: One highlighter guard

**Files:**
- Create: `internal/guards/noun_highlight_guard_test.go`

- [ ] **Step 1: Write the guard**

```go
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
// go through the finder.
var nounTagPins = map[string]int{
	"internal/actions/search.go":                     5,
	"internal/actions/search_feature.go":             1,
	"internal/items/bauble_placement.go":             1,
	"internal/mobcommands/look.go":                   1,
	"internal/rooms/noun_find.go":                    1,
	"internal/usercommands/admin.room.dispatcher.go": 2,
	"internal/usercommands/get.go":                   1,
	"internal/usercommands/look.go":                  3,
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
```

Count the real tags per file after Task 3 (`grep -c 'fg="noun"\|fg=\\"noun' <file>`; `noun_find.go` writes it once, in `nounTagOpen`) and set each pin (BAR round 2 confirmed the counts above); write the file already gofmt-aligned and check with `gofmt -l`.

- [ ] **Step 2: Run** `go test ./internal/guards/ -count=1` (the whole package: the tolerant-walk guard must still pass): PASS. **Seen red once:** add a `strings.Replace(x, n, "<ansi fg=\"noun\">"+n+"</ansi>", 1)` to `look.go`; the pin fails; remove it.

- [ ] **Step 3: Commit**: `test(guards): room text has one noun highlighter (#779 3n)`.

## Task 6: The room's labels and reading order

**Files:**
- Modify: `internal/rooms/rooms.go` (a field beside `HiddenNouns` 122)
- Create: `internal/rooms/noun_order.go`
- Modify: `internal/usercommands/look.go:806-811`
- Test: `internal/rooms/noun_order_test.go`

- [ ] **Step 1: Write the failing tests**

```go
package rooms

import (
	"slices"
	"testing"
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
	r := &Room{NounLabels: map[string]string{"the banners": "ban- ners"}}
	for key, want := range map[string]string{"the banners": "ban- ners", "the gate": "gate", "cache": "cache"} {
		if got := r.NounButtonText(key); got != want {
			t.Errorf("NounButtonText(%q) = %q, want %q", key, got, want)
		}
	}
}
```

- [ ] **Step 2: Run to see them fail** (`go test ./internal/rooms/ -run 'NounReadingOrder|HiddenNounKeys|NounButtonText' -count=1`).

- [ ] **Step 3: Add the field** beside `HiddenNouns`:

```go
	NounLabels        map[string]string                 `yaml:"noun_labels,omitempty" instance:"skip"` // A noun's or hidden noun's deck button text when its key minus "the/a/an" does not fit a cell on whole words (3n). A space is the line break: "ban- ners".
```

- [ ] **Step 4: Write `noun_order.go`**

```go
package rooms

import (
	"maps"
	"slices"
	"sort"
	"strings"
)

// NounReadingOrder is the room's noun keys, alias entries left out, in the
// order the noun finder places them in the room description (a span is
// keyed by the noun it names, an alias's included), then those it does not
// place, alphabetically by the text their buttons show (NounButtonText).
// Look's long press lists them so (3n). It is computed on each call: only a
// build of Interact's level reads it, never the per-round build.
func (r *Room) NounReadingOrder() []string {
	order := []string{}
	placed := map[string]bool{}
	for _, s := range r.TextNounSpans(r.Description) { // the spans the room text lights
		if !placed[s.Key] {
			placed[s.Key] = true
			order = append(order, s.Key)
		}
	}
	rest := []string{}
	for k, v := range r.Nouns {
		if !placed[k] && !strings.HasPrefix(v, `:`) {
			rest = append(rest, k)
		}
	}
	sort.Slice(rest, func(a, b int) bool {
		ta, tb := strings.ToLower(r.NounButtonText(rest[a])), strings.ToLower(r.NounButtonText(rest[b]))
		if ta != tb {
			return ta < tb
		}
		return rest[a] < rest[b]
	})
	return append(order, rest...)
}

// HiddenNounKeys is the room's hidden noun keys, sorted.
func (r *Room) HiddenNounKeys() []string {
	return slices.Sorted(maps.Keys(r.HiddenNouns)) // uses the "maps" import (BAR round 6: it was unused)
}

// NounButtonText is the deck's text for noun key, as written: its
// noun_labels entry, else the key without a leading "the", "a" or "an". The
// deck capitalises its first letter and shortens it to the cell
// (buttons.ShortLabel); internal/guards/noun_label_guard_test.go holds that
// every shipped room's text fits on its own breaks.
func (r *Room) NounButtonText(key string) string {
	if l, ok := r.NounLabels[key]; ok && l != `` {
		return l
	}
	return StripNounArticle(key)
}
```

- [ ] **Step 4b: `NounShadowed`**, in `noun_order.go` (the deck, the world test and the label guard all call this one function):

```go
// NounShadowed reports whether `look <key>` reaches one of the room's
// containers, sealed crates or exits before the noun, for char: the same
// lookups ResolveLook makes (MatchesSealedCrate, FindVisibleContainerByName,
// FindKnownExitByName), so a hidden container or a secret exit the player
// has not found never shadows a noun, and a missing button never hints at
// one. A nil char knows no secret exit and has found no hidden container
// (room data alone: the world test and the label guard). The deck leaves a
// shadowed noun out (owner 2026-12-07, "Leave the noun out"; 16 shipped).
func (r *Room) NounShadowed(char *characters.Character, key string) bool
```

The look filler trim (`trimLookFiller`, `usercommands/look.go:35-46`) lives in usercommands; strip a leading "the "/"a "/"an " here with `StripNounArticle`, which is what that trim does to a noun key. `FindKnownExitByName(nil, ...)` is already nil-safe (`Character.KnowsSecretExit` returns false on a nil receiver, `character.go:684-686`). Repeat `ResolveLook`'s exit step exactly: the exit by name, then its direction-alias fallback (read `actions/look.go`'s exit step). `findExitByName` calls `keywords.TryDirectionAlias` (`rooms.go:2859`), which dereferences a nil table when keywords are not loaded: every test of `NounShadowed` starts with `t.Cleanup(keywords.SeedKeywordsForTest(keywords.Aliases{DirectionAliases: ...}))` as `known_exits_test.go:23` does (BAR round 4: the guard panicked in 1,173 rooms without it). Tests: a noun "the lockbox" beside a visible container "lockbox" is shadowed; beside a hidden one not yet found, it is not; a noun "north" beside a secret exit "north" is not shadowed for nil or for a char that has not found it, and is for one that has.

- [ ] **Step 5: One sorted hidden list.** `look.go:806-811` builds the same sorted hidden key list by hand; replace it with `room.HiddenNounKeys()` (the unify rule).

- [ ] **Step 6: Run** the tests and `go test ./internal/usercommands/ -run Look -count=1`: PASS. `go vet ./internal/rooms/` clean.

- [ ] **Step 7: Commit**: `feat(rooms): noun labels and reading order (#779 3n)`.

## Task 7: Nouns in Look's long press

**Files:**
- Modify: `internal/usercommands/touch_targets.go` (`candidate` 115, the `holdsCheck` consts and `holds()`, `eachCandidate`'s `tkLookable` case 787, `targetItem` 952, `tkLookable`'s comment 67; a `hasNoun` builder beside `wornHolds`)
- Modify: `internal/usercommands/touch_interact.go:155-173` (comments)
- Test: `internal/usercommands/touch_nouns_test.go` (create)
- Modify: `internal/usercommands/touch_interact_guard_test.go` (a scene; `requireResolves`)
- Modify: `internal/usercommands/touch_targets_guard_test.go` (`knownHoldsBuilders`, `expectedBindings`, `removeBinding`, `topBuildCosts`)
- Modify: `internal/usercommands/testdata/touch_deck_golden.txt` (regenerated)

- [ ] **Step 1: Write the failing tests**

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// nounRoom gives the test room the Market Square's nouns and one hidden
// noun, restored when t ends.
func nounRoom(t *testing.T) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	setNouns(t, room)
	return user, room
}

// setNouns sets the Market Square's nouns, a hidden noun and one label on
// room, restored when t ends (nounScene uses it too).
func setNouns(t *testing.T, room *rooms.Room) {
	t.Helper()
	desc, nouns, hidden, labels := room.Description, room.Nouns, room.HiddenNouns, room.NounLabels
	room.Description = "Stalls ring the old market cross, and a low well-trough catches water."
	room.Nouns = map[string]string{"the market cross": "A cross.", "the stalls": "Stalls.", "the well trough": "A trough.", "the feuding farmers": "Two farmers."}
	room.HiddenNouns = map[string]rooms.HiddenNoun{"loose stone": {Description: "A stone.", HiddenDescription: "You find a loose stone."}}
	room.NounLabels = map[string]string{"the feuding farmers": "farm- ers"}
	t.Cleanup(func() { room.Description, room.Nouns, room.HiddenNouns, room.NounLabels = desc, nouns, hidden, labels })
}

func lookItems(t *testing.T, user *users.UserRecord, room *rooms.Room) []buttons.Item {
	t.Helper()
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{`look`}})
	require.True(t, ok, "Look's level applies")
	return lf.Items
}

func TestNouns_LookListsThemInReadingOrderAfterThePeople(t *testing.T) {
	user, room := nounRoom(t)
	var lines []string
	for _, it := range lookItems(t, user, room) {
		lines = append(lines, it.Line)
	}
	want := []string{"look @2", "look #100", "look the stalls", "look the market cross", "look the well trough", "look the feuding farmers"}
	require.Equal(t, want, lines)
}

func TestNouns_LabelsAriasAndKeys(t *testing.T) {
	user, room := nounRoom(t)
	got := map[string]buttons.Item{}
	for _, it := range lookItems(t, user, room) {
		got[it.Line] = it
	}
	farmers, cross := got["look the feuding farmers"], got["look the market cross"]
	require.Equal(t, "Farm- ers", farmers.Label)
	require.Equal(t, "Farm-\ners", buttons.ShortLabel(farmers.Label, 6))
	require.Equal(t, "Look at the feuding farmers", farmers.Aria)
	require.Equal(t, "noun:the feuding farmers", farmers.Key)
	require.Equal(t, "Market cross", cross.Label)
	require.Equal(t, "Market\ncross", buttons.ShortLabel(cross.Label, 6))
	require.Equal(t, "Look at the market cross", cross.Aria)
}

func TestNouns_AHiddenNounJoinsOnceFound(t *testing.T) {
	user, room := nounRoom(t)
	has := func() bool {
		for _, it := range lookItems(t, user, room) {
			if it.Line == "look loose stone" {
				return true
			}
		}
		return false
	}
	require.False(t, has(), "listed before it is found")
	user.Character.AddDiscovery(room.RoomId, "loose stone")
	require.True(t, has(), "listed once found")
}

func TestNouns_NoneWhenBlind(t *testing.T) {
	user, room := nounRoom(t)
	blindForSpeechTest(t, user) // speech_sight_wrapper_test.go:50, same package
	_, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{`look`}})
	require.False(t, ok, "Look's level applies to a blind player")
}

func TestNouns_NoneInPitchDark(t *testing.T) {
	user, room := nounRoom(t)
	setLamp(t, user, room, 0, messaging.SightNone)
	_, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{`look`}})
	require.False(t, ok, "Look's level applies in pitch dark")
}

func TestNouns_ANounPressIsStaleOnceTheNounIsGone(t *testing.T) {
	user, room := nounRoom(t)
	var stall buttons.Item
	for _, it := range lookItems(t, user, room) {
		if it.Line == "look the stalls" {
			stall = it
		}
	}
	require.NotNil(t, stall.Holds)
	ctx := interactCtx(user, room)
	require.True(t, stall.Holds(ctx))
	delete(room.Nouns, "the stalls")
	require.False(t, stall.Holds(ctx))
}

// A noun whose line would reach a listed container is left out: the
// container's own button looks at it (owner 2026-12-07, "Leave the noun
// out").
func TestNouns_ANounNamedLikeAContainerIsLeftOut(t *testing.T) {
	user, room := nounRoom(t)
	containers := room.Containers
	t.Cleanup(func() { room.Containers = containers })
	room.Containers = map[string]rooms.Container{"lockbox": {}}
	room.Nouns["the lockbox"] = "A lockbox."
	for _, it := range lookItems(t, user, room) {
		require.NotEqual(t, "look the lockbox", it.Line)
	}
}
```

Check `rooms.Container`'s name and the `Containers` map type at `rooms.go:118` area before writing the test, and whether an empty container is listed by Look (read `eachCandidate`'s container case); give it what the selector needs to list it.

Read the seeded room first: if the first two lines are not `look @2` and `look #100`, use what the room lists (the BAR probe saw these two).

- [ ] **Step 2: Run to see them fail**: `go test ./internal/usercommands/ -run TestNouns_ -count=1`. Three pass already, because today Look lists no noun at all: `TestNouns_NoneWhenBlind`, `TestNouns_NoneInPitchDark` and `TestNouns_ANounNamedLikeAContainerIsLeftOut`. Give each a positive control in the same test (the same room, lit and sighted, or with no container, lists the noun), so it fails now on the control; after Step 3, remove the `SightNone` check and then the `nounLeftOut` call in turn and see each go red; restore.

- [ ] **Step 3: Nouns as candidates.** In `candidate`:

```go
	noun     bool                    // a room noun or found hidden noun (3n): ref is its key, name its button text, ariaName its key; its cell key "noun:" + ref is made only when an item is (targetItem)
```

A press check, after `holdsWorn`:

```go
	holdsNoun                          // hasNoun(ref): the room still has the noun, or the found hidden noun
```

with, in `holds()`:

```go
	case holdsNoun:
		return hasNoun(c.ref)
```

and beside `wornHolds`:

```go
// hasNoun is a noun item's press-time check: the player's room still has
// the noun, or the hidden noun and the player has found it, so a press after
// a room change or a noun's removal is stale.
func hasNoun(key string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		if _, ok := ctx.Room.Nouns[key]; ok {
			return true
		}
		_, hidden := ctx.Room.HiddenNouns[key]
		return hidden && ctx.User.Character.HasDiscovery(ctx.Room.RoomId, key)
	}
}
```

In `eachCandidate`'s `tkLookable` case, after the things loop:

```go
		// Then the room's nouns in reading order and the hidden nouns this
		// player has found (3n), as typed look reaches them (FindLookNoun):
		// none when look refuses (blind, pitch dark). The label is the
		// button text, first letter capitalised as containers' are.
		if s.seen().Sight == messaging.SightNone {
			return
		}
		for _, key := range s.room.NounReadingOrder() {
			if s.nounLeftOut(key) {
				continue
			}
			if !yield(nounCandidate(s.room, key)) {
				return
			}
		}
		for _, key := range s.room.HiddenNounKeys() {
			if !s.user.Character.HasDiscovery(s.room.RoomId, key) || s.nounLeftOut(key) {
				continue
			}
			if !yield(nounCandidate(s.room, key)) {
				return
			}
		}
```

```go
// nounCandidate is room's noun key as a Look candidate (3n).
func nounCandidate(room *rooms.Room, key string) candidate {
	return candidate{ref: key, name: messaging.CapitalizeStart(room.NounButtonText(key)), ariaName: key, noun: true, check: holdsNoun}
}

// nounLeftOut reports whether Look's list leaves the noun key out: `look
// <key>` reaches a container, sealed crate or exit first
// (Room.NounShadowed, for this player), or a creature or player seen here
// is named exactly key (owner 2026-12-07: a name typed exactly still wins,
// and the list already shows that figure: a wandering creature, or a
// player whose name is a noun).
func (s *interactScan) nounLeftOut(key string) bool {
	if s.room.NounShadowed(s.user.Character, key) {
		return true
	}
	for _, th := range s.seen().Things {
		if (th.Kind == actions.VisibleCreature || th.Kind == actions.VisiblePlayer) && th.Sight == messaging.SightFull && actions.NamedExactly(th.Name, key) {
			return true
		}
	}
	return false
}
```

(`interactScan` is the selector's state, `touch_interact.go:104`; `seen()` is `touch_targets.go:450`; `actions.VisibleThing` has `Kind` and `Name`, `visible_here.go:32-40`. A figure seen only as a shape is named "a figure" (`hidenames.go:36`), which `NamedExactly` would match against a noun "figure": only `SightFull` counts.) `actions.NamedExactly(name, typed string) bool` is the one name comparison, written in Task 4 Step 4c: both sides case-folded, a trailing `#N` dropped from typed (`GetName()` has none; a typed line may), a leading "the"/"a"/"an" stripped from both with `rooms.StripNounArticle`.

In `targetItem`'s key switch, before `default`:

```go
	case t.noun:
		key = `noun:` + t.ref
```

Update `tkLookable`'s comment ("...; then the room's nouns in reading order and found hidden nouns (3n), none when look refuses") and `lookItem`'s (its mark now shows in nearly every room; for a screen reader its tap opens the list, "Look at the room" first, D30, owner 2026-12-07 "accept it").

Add a test beside `TestNouns_ANounNamedLikeAContainerIsLeftOut`: a mob in the room named exactly like a noun ("Heron" against "heron") leaves the noun out, and so does a second player named "Well" against a noun "well"; a mob whose name only contains the noun's word ("Neva the barmaid" against "bar") does not; a mob seen only as a shape ("a figure") against a noun "figure" does not.

- [ ] **Step 4: Run** `go test ./internal/usercommands/ -run 'TestNouns_|TestTargets_FaceCounts' -count=1` and `go test ./internal/guards/ -count=1` (the exit-lookup guard): PASS.

- [ ] **Step 5: A guard scene, and the guards that must know it.** Add to `touchScenes`:

```go
	// 3n: a room of nouns and a found hidden noun; Look's long press lists
	// them and each noun's line runs as typed.
	{name: "a room of nouns", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		setNouns(t, r)
		u.Character.AddDiscovery(r.RoomId, "loose stone")
	}, succeed: []string{"look the market cross", "look the stalls", "look loose stone"}, offers: []string{"look the market cross", "look loose stone"}},
```

Read how scene setups restore the user (Discoveries): add a cleanup that removes the discovery if no fixture resets it. Then, in `internal/usercommands/touch_targets_guard_test.go` and `touch_interact_guard_test.go` (each failed in the BAR round 2 build without these):

- `knownHoldsBuilders` (42): `` `hasNoun`: `the room still has the noun, or the found hidden noun` ``.
- `expectedBindings` (160): for an item whose `Key` starts `noun:`, add the binding with `strings.CutPrefix` (lint's modernize check wants it): `if k, ok := strings.CutPrefix(it.Key, "noun:"); ok { add(itemBinding{`noun`, k}) }`.
- `removeBinding` (270): a `noun` case that deletes the key from `room.Nouns`, or, for a hidden noun, removes the discovery from `user.Character` (read `AddDiscovery` for the field), each put back when t ends.
- `topBuildCosts` (540): `"a room of nouns / upright"` and `"a room of nouns / sideways"`. Measure them (the test prints what it saw); BAR round 2 measured `{2, 1, 0}` upright. A row is pinned to what is measured, never raised to pass.
- `requireResolves` (593), `look` case: before the fallback `require.Equal(t, l.ref, resolveHere(...))`, when `l.key` starts `noun:`, require `key, _, _ := room.FindLookNoun(trimLookFiller(rest), discovered(user, room))` to equal the key after `noun:`, and that nothing `look` checks first takes the line: run `Look(rest, ...)` and require its output to hold the header `You look at the <ansi fg="noun">` + `rooms.StripNounArticle(key)` + `</ansi>:` (not the description: the noun's own text is lit now, BAR round 3). Today a noun line has no `Ref`, so the plain check passes whatever happens (BAR round 2).

- [ ] **Step 6: Regenerate the golden and read the diff**

Run: `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`, then read `git diff internal/usercommands/testdata/`. Allowed changes: in scenes whose room has nouns, Interact's level shows Look with its long-press mark and Look's level gains the noun items; the new scene. Any other change: stop and report.

- [ ] **Step 7: Run and shuffle the touch tests**: `go test ./internal/usercommands/ -run 'Touch|Targets|Nouns|Interact' -count=1`, then the same with `-shuffle=on`; and `go test ./internal/guards/ -count=1`. PASS.

- [ ] **Step 8: Commit**: `feat(touch): room nouns in Look's long press (#779 3n)`.

## Task 8: Measure the cost (spec N2)

**Files:**
- Create: `internal/usercommands/touch_nouns_cost_test.go`

- [ ] **Step 1: Write a measurement test** that logs (never fails on) the allocations and bytes of: `rooms.GetDetails` for a viewer in an eleven-noun room (the eleven nouns below, a description naming each), and `interactProvider{}.Level` for `[]string{}` (Interact's level, whose Look row reads the list) and `[]string{"look"}` in that room with a found hidden noun, each against the same room with no nouns:

```go
var elevenNouns = []string{"the stalls", "the market cross", "the well trough", "the banners", "the dais", "the carvings", "the hearth", "the sacks", "the vines", "the slope", "the tracks"}
```

Also the idle line, the one caller on the round path (an idle line fires at `RoomIdleChancePct`, 3% a round per occupied room): `room.HighlightText` on a 120-character idle line in the eleven-noun room against the raw line. Use `testing.AllocsPerRun(100, ...)` and `testing.Benchmark` for bytes; `t.Logf` each pair and the difference.

- [ ] **Step 2: Run** with `-v`, record the numbers in the task report and, at Task 16, in the PR body. The per-round cost guards must still pass unchanged: run all three CI runs, `go test ./modules/gmcp/ -run 'TestButtonsWatch_TheRoundBuild' -count=1` (allocates at most twice, takes at most four times, grows no faster per creature).

- [ ] **Step 3: Commit**: `test(touch): measure the noun list's cost (#779 3n)`.

## Task 9: Every noun button's line reaches its noun (spec N1)

**Files:**
- Create: `internal/guards/noun_zones_test.go` (shared by this test and Task 10's guard)
- Create: `internal/guards/noun_lines_world_test.go`
- Create: `internal/guards/testdata/noun_pending_zones.txt` (the one pending-zone list)

The world test lives in `internal/guards`, not `internal/usercommands`: the guards `TestMain` makes the repo root the working directory (`testmain_test.go:73-90`), so the real loaders work, and loading the real world there overwrites no seeded registry another package's tests rely on (BAR round 4). It needs only exported calls: `rooms.StripNounArticle` (a noun key's only filler is a leading article, which is what `trimLookFiller` takes off it), `Room.FindLookNoun`, `Room.NounShadowed`, `actions.NamedExactly`.

- [ ] **Step 0: The shared helpers and the pending list.** Create `internal/guards/testdata/noun_pending_zones.txt`: one zone folder name per line, sorted, `#` comments allowed, holding every zone folder under `_datafiles/world/dogmud/rooms` (Task 10 Step 2 prunes the ones already clean). Only the controller edits it. Then `noun_zones_test.go`:

```go
package guards

// The shared plumbing of the two 3n world checks (noun_lines_world_test.go
// and noun_label_guard_test.go): which zones they skip, which one zone a
// drafter asked for, the room files, and the game data they need.

// nounPendingZones reads the zones whose 3n writing pass has not landed:
// testdata/noun_pending_zones.txt, or the file NOUN_PENDING_FILE names (a
// scratch copy, for a full measurement without touching the tracked list).
func nounPendingZones(t *testing.T) map[string]bool {
	t.Helper()
	path := testdataPath(`noun_pending_zones.txt`)
	if p := os.Getenv(`NOUN_PENDING_FILE`); p != `` {
		path = p
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for line := range strings.SplitSeq(string(b), "\n") {
		if z := strings.TrimSpace(line); z != `` && !strings.HasPrefix(z, `#`) {
			out[z] = true
		}
	}
	return out
}

// nounZonesToCheck is each zone folder a 3n world check reads, with whether
// it is checked: NOUN_GUARD_ZONE=<zone> checks that one zone whatever the
// list says (a drafter's check of its own folder); otherwise every zone not
// pending.
func nounZonesToCheck(t *testing.T) (zones []string, checked map[string]bool)

// nounRoomFiles parses each room file of zone (`^-?\d+\.yaml$`, yaml.v2
// into rooms.Room, as the rooms package does) and returns the rooms with
// how many files it parsed.
func nounRoomFiles(t *testing.T, zone string) ([]rooms.Room, int)

// loadNounWorldData loads, for this test only, what the world checks call
// into, from the shipped dogmud world: keyword aliases (findExitByName
// calls keywords.TryDirectionAlias, which panics on an unloaded table: BAR
// round 4), the mob specs (creature names) and the item specs. Each test
// calls it; its cleanups put everything back when that test ends, so no
// later test inherits it and none runs without it.
func loadNounWorldData(t *testing.T) {
	t.Helper()
	mudlog.SetupLogger(nil, `LOW`, ``, false) // the loaders log (mobs.go:1469)
	cfg := configs.GetConfig() // SetConfigForTest registers its own restore
	// The guards' default DataFiles is _datafiles/world/default, whose own
	// mobs and keywords.yaml load without error and would test the wrong
	// world (BAR round 5): pin the dogmud world, as
	// rank_feature_hidden_test.go:21-25 does.
	cfg.FilePaths.DataFiles = configs.ConfigString(dogmudDataFilesRoot)
	configs.SetConfigForTest(t, cfg)
	// Restore the keyword table to exactly what it was (nil in a fresh
	// guards binary), so no later test passes only because this one ran.
	t.Cleanup(keywords.SeedKeywordsForTest())
	keywords.LoadAliases()

	t.Cleanup(items.SeedItemsForTest(nil))
	items.LoadDataFiles()
	// Mob specs alone, as coulee_npc_light_guard_test.go:92-98 does:
	// mobs.LoadDataFiles also builds relationships, facts and conversations.
	dataPath := configs.GetFilePathsConfig().DataFiles.String() + `/mobs`
	templates, err := fileloader.LoadAllFlatFiles[int, *mobs.Mob](dataPath)
	if err != nil {
		t.Fatalf("loading mob templates from %s: %v", dataPath, err)
	}
	t.Cleanup(mobs.SeedMobsForTest(templates, map[int]*mobs.Mob{}))
}
```

Fill the two bodies left without one (`nounZonesToCheck`, `nounRoomFiles`). Read `coulee_npc_light_guard_test.go:62-98` and `rank_feature_hidden_test.go:18-25` before writing `loadNounWorldData`, and check that `items.LoadDataFiles` reads the configured world and whether `items` has a seed that restores without the cleanup above (keep whatever those files do). Time one call: BAR round 5 measured about 4 s for the mob load; three tests call it.

`TestNounPendingZones_NoneIsClean` is written in Task 10, once both checks exist: with the line check alone almost every zone is line-clean, so it would fail at this task's commit (BAR round 5).

- [ ] **Step 1: Read `look`'s chain in order** (`internal/usercommands/look.go:63-451`, `internal/actions/look.go` `ResolveLook`) and write down each stage before room nouns, with what decides it from room data: creatures named exactly (after Task 4 a creature matched only in part gives way; a creature named exactly makes the deck leave the noun out; read the names of mobs the room's `spawninfo` places through `mobs.GetMobSpec`); containers, sealed crates and exits (`Room.NounShadowed(nil, key)`: the deck leaves those out); the direction alias refusal (`keywords.TryDirectionAlias`, 350; load keywords as the guard tests that use it do); wearable nouns (`FindItemNoun`, exact); a floor item named in full (436; the room's `items:` and spawned items, via `Item.NameMatch(lookAt, false)`). Own items depend on what a player carries: list every catalogue item whose name is exactly a noun key (BAR round 3 found 9, forage nouns such as watercress) as information, never a failure (owner: an item named exactly still wins). Put the list in the test's doc comment.

- [ ] **Step 2: Write the world test**, `TestNounLines_EveryNounLineReachesItsNoun` (its name matches a drafter's `-run TestNoun`), with `zoneNounLineProblems(t, zone) []string` doing one zone. `loadNounWorldData(t)` first; then for each zone from `nounZonesToCheck` that is checked, every room from `nounRoomFiles` (assert 1,308 parsed when every zone is read, so a skipped file shows). For each noun key whose value does not start with `:` (aliases resolve to their target and are not listed) and each hidden noun key, unless `room.NounShadowed(nil, key)` or a spawned mob is `actions.NamedExactly` the key (the deck leaves those out):
  - `lookAt := rooms.StripNounArticle(key)`;
  - 30 times (past Go's map order): `got, _, _ := room.FindLookNoun(lookAt, func(string) bool { return true })`; assert `got == key`;
  - assert no stage of Step 1 takes `lookAt` first, using the same calls those stages use.
  And the owner's creature rule (2026-12-07: "keep the rule, remove the dupes. We don't need a room noun for a mob that may or may not be there anyways"): a noun key whose bare form, or a singular or plural spelling of it (`util.NounNumberVariants`), is a spawned mob's whole name or the last word of its name fails as `room <id>: noun "<key>" stands for the creature <name>; remove it`. Both sides go through `StripNounArticle`, `util.NounHyphenFold` (so "Warden-Prime" is "warden prime" and its last word "prime"; "The Threshold-Keeper" ends in "keeper") and case folding before the compare; the mob's name is the spawn entry's `Name` override when set, else its spec's. BAR round 6 measured 21 nouns in 20 rooms (22 failure lines: 6380 spawns two Hull Wardens), among them 5227 "dummy" (Training Dummy), 6262 "effigy" (Straw Effigy), 6258 "dewey" (Dewey), 6289 "the town crier", 6392 "warden prime", 6372 "keeper", 6334 "raptor", 6395 "guardian", 6401 "warden", 6380 "wardens", 446 "guards"; the test is the authority, not this list. A noun sharing another word of a mob's name ("gate" beside City Gate Guard), or naming its creature by a title ("foreman" beside Camp-Foreman Bertt, 6327; "guide" beside Dewey, 6258), is not caught by this rule: those go to Task 12 list 8, and Task 13 removes the title nouns by hand.
  Collect every failure as `room <id>: "look <key>" reaches <what>`; log the own-item information list with `t.Log`.

Pin the rule with a table test on hand-built rooms (spec `SpawnInfo` with `Name` overrides, so no world is needed): "dummy" beside "Training Dummy" fails; "warden prime" beside "Warden-Prime" fails; "wardens" beside "Hull Warden" fails; "gate" beside "City Gate Guard" passes.

- [ ] **Step 3: Run it.** With Task 4 in, matcher failures should be gone; while every zone is pending the test checks nothing and passes. Run it once with `NOUN_PENDING_FILE` pointing at an empty file in the scratchpad (never empty the tracked list) and hand the list to the controller: content collisions become zone-review rows (Task 13: rename the noun; never a hidden noun key, which is renamed only by its label); a collision only a new typed form of `look` could fix goes to the owner. Known today: room 6131 `look charts` reaches "old charts", not "the charts". (The capitalised keys 6087 "Blooming" and 4140 "Elgar's grave" are reachable once Task 4 compares keys case-folded.)

Also run `go test ./internal/guards/ -run 'TestNoun' -count=1` (keywords loaded by the helper, not by another test's order) and the whole package: both PASS.

- [ ] **Step 4: Commit** the helpers, the test and the list.

## Task 10: The noun label guard

**Files:**
- Create: `internal/guards/noun_label_guard_test.go`

- [ ] **Step 1: Write the guard**

```go
package guards

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"gopkg.in/yaml.v2"
)

// nounLabelCellChars is what every device reports a deck cell line holds
// (gomud.css --deck-label 12px, owner ruling 18).
const nounLabelCellChars = 6

// Which zones are checked, the room files and the game data come from
// noun_zones_test.go (Task 9), shared with the world test: one pending list,
// one NOUN_GUARD_ZONE, one loader.

// roomTextTag is a hand colour tag in room text. Only mobname (a creature)
// and command (a command to type) may stay; every other colour gave way to
// the noun finder (owner 2026-12-07: "convert them", "Keep creature names").
var roomTextTag = regexp.MustCompile(`<ansi\s+fg="([^"]+)"`)

var keptRoomTextTags = map[string]bool{`mobname`: true, `command`: true}

// fitsAsWritten reports whether text shows on a deck button exactly as
// written: ShortLabel cuts nothing, and its line break falls where the text
// has a space ("Ban- ners" as "Ban-" over "ners", "Market cross") or
// straight after a written hyphen ("Root-gap" as "Root-" over "gap").
func fitsAsWritten(text string) bool {
	short := buttons.ShortLabel(text, nounLabelCellChars)
	if strings.Contains(short, `…`) {
		return false
	}
	want := strings.Join(strings.Fields(text), " ")
	first, second, broken := strings.Cut(short, "\n")
	if !broken {
		return short == want
	}
	return first+" "+second == want || (strings.HasSuffix(first, `-`) && first+second == want)
}

func TestNounLabels_EveryNounFitsIsNamedAndIsTheOnlyHighlight(t *testing.T) {
	loadNounWorldData(t) // keywords: the exit check calls findExitByName
	zones, checked := nounZonesToCheck(t)
	parsed := 0
	for _, z := range zones {
		problems, n := zoneNounProblems(t, z)
		parsed += n
		if !checked[z] {
			continue
		}
		for _, p := range problems {
			t.Errorf("%s: %s", z, p)
		}
	}
	if os.Getenv(`NOUN_GUARD_ZONE`) == `` && parsed != 1308 {
		t.Errorf("parsed %d room files, want 1308: a file was skipped (or rooms were added: update the count)", parsed)
	}
}

// zoneNounProblems is every 3n label rule the rooms of zone break, and how
// many room files it parsed.
func zoneNounProblems(t *testing.T, zone string) ([]string, int) {
	t.Helper()
	rs, parsed := nounRoomFiles(t, zone)
	var out []string
	for i := range rs {
		out = append(out, roomNounProblems(&rs[i])...)
	}
	return out, parsed
}

// roomNounProblems is every 3n rule r breaks.
func roomNounProblems(r *rooms.Room) []string {
	var out []string
	placed := map[string]bool{}
	// A noun is placed by the room description, or by one of the room's own
	// idle lines (a noun made from an idle word, owner 2026-12-07, may be
	// named only there). Zone-config and borrowed idle sets hold no colour
	// tag and no idle-born noun today (BAR round 4 checked both); the spec
	// says so, and the guard reads the room's own lines only.
	for _, text := range append([]string{r.Description}, r.IdleMessages...) {
		for _, s := range r.TextNounSpans(text) {
			placed[s.Key] = true
			// A lit word typed as `look <word>` must not reach an exit.
			if w := strings.ToLower(text[s.Start:s.End]); r.Exits != nil {
				if name, _ := r.FindKnownExitByName(nil, w); name != `` && !strings.EqualFold(rooms.StripNounArticle(s.Key), w) {
					out = append(out, fmt.Sprintf("room %d: %q is lit for %q but `look %s` reaches the exit %q", r.RoomId, w, s.Key, w, name))
				}
			}
		}
	}
	shown := map[string]string{}
	check := func(key string, hidden bool) {
		if r.NounShadowed(nil, key) {
			return // no button shows it (Task 7); the review lists it (Task 12 list 6)
		}
		text := messaging.CapitalizeStart(r.NounButtonText(key))
		if !fitsAsWritten(text) {
			out = append(out, fmt.Sprintf("room %d: %q shows %q, which does not fit two lines of %d on its own breaks: add or fix its noun_labels entry", r.RoomId, key, text, nounLabelCellChars))
		}
		if other, ok := shown[text]; ok {
			out = append(out, fmt.Sprintf("room %d: %q and %q both show %q", r.RoomId, other, key, text))
		}
		shown[text] = key
		if !hidden && !placed[key] {
			out = append(out, fmt.Sprintf("room %d: %q is not found in the room description or its idle lines, so it is never lit: name it in the text or rename it", r.RoomId, key))
		}
	}
	for key, v := range r.Nouns {
		if !strings.HasPrefix(v, ":") {
			check(key, false)
		}
	}
	for key := range r.HiddenNouns {
		check(key, true)
	}
	for key := range r.NounLabels {
		_, n := r.Nouns[key]
		_, h := r.HiddenNouns[key]
		if !n && !h {
			out = append(out, fmt.Sprintf("room %d: noun_labels key %q is not a noun or hidden noun here", r.RoomId, key))
		}
	}
	texts := append([]string{r.Description}, r.IdleMessages...)
	for _, v := range r.Nouns {
		texts = append(texts, v)
	}
	for _, s := range texts {
		for _, m := range roomTextTag.FindAllStringSubmatch(s, -1) {
			if !keptRoomTextTags[m[1]] {
				out = append(out, fmt.Sprintf("room %d: a hand colour tag fg=%q in its text: remove it; the noun finder lights nouns, and a word worth lighting is made a noun", r.RoomId, m[1]))
			}
		}
	}
	return out
}
```

Trim the imports to what the file uses (`fmt`, `os`, `regexp`, `strings`, `testing`, `buttons`, `messaging`, `rooms`); the file reading moved to `noun_zones_test.go`. `FindKnownExitByName(nil, ...)` is nil-safe for the character, but it calls `keywords.TryDirectionAlias`, so the guard calls `loadNounWorldData` first (BAR round 4: without it 1,173 rooms panicked, and a filtered `-run TestNounLabels` run always does). The mob specs it loads also feed `TextNounSpans`' creature names.

Now add the clean-zone test to `noun_zones_test.go`:

```go
// TestNounPendingZones_NoneIsClean fails on a pending zone that both world
// checks pass, so the list only shrinks. A drafter's run
// (NOUN_GUARD_ZONE set) skips it: the drafter's own zone stays on the list
// until the controller takes it off (BAR round 5).
func TestNounPendingZones_NoneIsClean(t *testing.T) {
	if os.Getenv(`NOUN_GUARD_ZONE`) != `` {
		t.Skip(`a drafter's one-zone run`)
	}
	loadNounWorldData(t)
	for z := range nounPendingZones(t) {
		labels, _ := zoneNounProblems(t, z)
		lines := zoneNounLineProblems(t, z)
		if len(labels) == 0 && len(lines) == 0 {
			t.Errorf("zone %s is clean: remove it from testdata/noun_pending_zones.txt", z)
		}
	}
}
```

- [ ] **Step 2: Prune and run.** `go test ./internal/guards/ -run 'TestNoun' -count=1`: `TestNounPendingZones_NoneIsClean` names each zone both checks already pass (BAR round 4 found 7 clean for labels: `endless_trashheap`, `instance_arena`, `instance_jail_cell`, `instance_planar_oasis`, `shadow_realm`, `test_arena`, `world_road`); remove those from the list (controller) and run again: PASS. Run `NOUN_GUARD_ZONE=<a pending zone>` once to see the override work, and once with `NOUN_PENDING_FILE` pointing at an empty scratchpad file to record the totals (BAR rounds 3 and 4, before the creature-name check: 1,066 labels, 1,681 colour tags, 84 nouns not named). The spec's own count (125 unplaced) was measured without idle placement and without Step 4b; record the new count in the spec with its basis.

- [ ] **Step 3: Pin each rule** with a small table test calling `roomNounProblems` on hand-built rooms: one room per rule (a label that does not fit; a hyphen that the label did not write; "Root-gap" fitting as written; a written label "ban- ners" and "farm- ers" fitting; two nouns showing the same text; a noun not named in its text; a noun named only in an idle line passing; a stray `noun_labels` key; a cyan tag in an idle message failing and a `mobname` tag passing; a fallback lighting a word that `look` sends to an exit; a room with `SpawnInfo` of a mob whose name holds the fallback word, where the word is not lit), with `loadNounWorldData(t)` first, each asserting its one problem, and a clean room asserting none.

- [ ] **Step 4: Commit**: `test(guards): room nouns fit a deck cell, are named, and are the only highlight (#779 3n)`.

## Task 11: The hand colour tag conversion

**Files:**
- Create: `tools/noun_tag_convert/main.go`
- Modify: `internal/rooms/prose_wrap.go` (export `RefoldProseLines`, a thin call of `wrapProse` for the tool; its name must not match `(?i)(wrap|splitstring)`, or `TestNoNewWordWrapper` (`internal/guards/one_word_wrapper_guard_test.go`) fails it as a second wrapper; run that guard in Step 2)
- Modify: room files under `_datafiles/world/dogmud/rooms` (generated, then copied in)

- [ ] **Step 1: Write the tool.** It reads each numbered room file (`^-?\d+\.yaml$`) as text (never YAML-remarshals it), finds the byte ranges of the top-level `description:`, `nouns:` and `idlemessages:` blocks (a top-level key is a line matching `^[a-z_]+:`), and inside those ranges removes every hand colour tag except `mobname` and `command` (owner 2026-12-07: item-name tags, "Keep creature names"), leaving its text `X`, where the open tag and the text may run across line breaks: match with `(?s)<ansi\s+fg="([^"]+)">(.*?)</ansi>` on the block text, never line by line, and keep the match when group 1 is `mobname` or `command`. A tag nested inside another is an error to report, not to guess at (BAR round 2 found none). Where removing a tag that opened on one line and closed its `fg=` on the next joins two lines, re-fold that block scalar with `rooms.wrapProse` (`prose_wrap.go:348`, the folder room saves already use) so no line passes the width it uses. Re-fold only `>` (folded) scalars, where a line break is a space; a `|` (literal) scalar keeps its line breaks, so there remove the tag in place and leave the lines as they are. It writes each changed file to `-out` (the session scratchpad), mirroring the zone folders, and writes `-report` (TSV): zone, room id, field, `X`, whether `rooms.FindNounSpans` on the converted text with that room's nouns places a noun over exactly that text (`noun`), part of it (`partial`) or none (`not a noun`), and its sentence. An idle tag in a borrowed set (a room whose first idle line is a room id) is reported once per borrowing room, judged with that room's nouns. Tags in other fields are left alone and listed.

The report also records the colour of each removed tag (`itemname`, `cyan`, ...), so Task 12 and the review can tell an item-name word from an atmosphere colour.

- [ ] **Step 1b: Prove the conversion changed only the tags.** In the tool (or a test beside it), for every converted file: unmarshal old and new into `rooms.Room`, remove the same tags from the old strings with the same regexp, and require each string of `Description`, `Nouns` and `IdleMessages` to equal the new one with whitespace runs folded to one space (a re-fold moves only line breaks). Any difference stops the run.

- [ ] **Step 2: Run it**, `cp` the converted files over the room files, and check with the tool's own `(?s)` regexp in a `-check` mode (a line grep misses the 31 tags whose open tag spans two lines): only `mobname` and `command` tags remain in the three fields, and tags outside them are listed (expected none). `go test ./internal/rooms/ ./internal/guards/ -count=1` passes, and so does CI's boot smoke over the rewritten files: `DOGMUD_BOOT_SMOKE=1 go test -run "TestSmoke_ServerBootsCleanWithRealData|TestSmoke_AllDialogueFilesParse|TestSmoke_ShippedDialoguePassesTheValidators|TestSmoke_NoNewSilentlyIgnoredYAMLKeys|TestShippedRoutesSurviveZoneBoundedMaps" -timeout 300s .` (`.github/actions/codegen-and-test/action.yml:57-61`). If the label guard now reports a pending zone as clean, the controller removes that zone from `internal/guards/testdata/noun_pending_zones.txt` in the same commit.

- [ ] **Step 3: Keep the report** in the scratchpad for Task 13.

- [ ] **Step 4: Commit** the tool and the room files: `content(rooms): hand colour tags in room text give way to the noun finder (#779 3n)`.

## Task 12: The measurements the review needs (spec N3, N4, N5)

**Files:**
- Create: `tools/noun_review_report/main.go`

- [ ] **Step 1: Write the report tool.** Per zone, TSV rows of:
  1. every noun with its group (1 to 5 by rule A, as the spec's table defines them), rule A's text, `buttons.ShortLabel` of its capitalised text at 6, and a clash flag;
  2. every place the finder lights a noun by anything but its key in full (the last-word fallback, or a singular/plural spelling), in the description, in each noun's text and in each idle line the room shows: the word it lit, which noun, and the sentence (N3). Count, per zone and in total, idle words newly lit where no tag was before (BAR round 2 counted 2,171 in 1,003 rooms before the skip list), so the owner can choose whole or sample with the number in front of him;
  3. every noun the finder does not place at all;
  4. from Task 11's report, the `not a noun` and `partial` tagged words with their colour, and every sentence that held a removed tag, for the drafter to judge whether it only existed to show the tag (N5; a judgement, so the tool lists and the drafter decides);
  5. every Task 9 collision (from its scratch run);
  6. every noun the deck leaves out (`Room.NounShadowed(nil, ...)`, or a spawned mob named exactly the key; 23 today), all of them to section 3 (renames and text): no player can read a left-out noun's text by its button, and the owner decides whether it should exist (6433 "north", 468 "portal", 498 strongbox; the Dewey nouns are removed in any case);
  6b. every left-out noun the finder still lights (all 23 today; 6433 "north" and 468 "portal" send `look` to an exit, the rest to the container that is the same object), for section 5 as well;
  7. every capitalised word lit mid-sentence (a proper name may be lit as a noun: 4183 "Cattail Verge", 5205 "The Drowned Lantern", 6071 "COUNTRY", 4153 "North Road"), for section 5;
  8. every noun that stands for a creature the room spawns (Task 9's creature rule, which fails it: removed in Task 13) and every noun sharing another word of a spawned mob's name ("gate" beside City Gate Guard, 446; 22 mob words in all, BAR round 4), with the mob's name and what `look <word>` reaches, for section 3.
  And one item-wide file: every item whose description gains a highlight under the finder that the old exact match did not give (N4).

- [ ] **Step 2: Run it** into the scratchpad and report the counts per list.

- [ ] **Step 3: Commit** the tool: `tools: noun review report for 3n's writing pass (#779)`.

## Task 13: The writing pass, zone by zone

Controller-run, one Opus subagent per zone on the pending list (labels, copy and renames
are judgement; up to four at a time). Each drafter works in its own worktree, made by the
controller from the 3n branch's head: `git worktree add C:/tmp/dogmud-3n-<zone> -b
3n-zone/<zone> feature/touch-3n-room-nouns` (named in the day's handoff; removed with
`git worktree remove` and `git branch -D` once merged). A drafter edits only its zone
folder there, checks it with `NOUN_GUARD_ZONE=<zone> go test ./internal/guards/ -run
'TestNounLabels|TestNounLines' -count=1` (both world checks, its zone only, whatever the list says), and commits
the folder by name on its branch. Anything outside the folder (quest, dialogue and template
files, a test that pins a word) comes back as a list, not an edit. The controller then, one
zone at a time on the 3n branch: `git cherry-pick -n <sha>` (staged, not committed), applies
its outside list, removes the zone from the pending list, runs the full guards package, `go
test ./internal/rooms/ ./internal/questengine/ ./internal/usercommands/ ./internal/actions/
-count=1` and CI's boot smoke (`DOGMUD_BOOT_SMOKE=1 go test -run
"TestSmoke_ServerBootsCleanWithRealData|TestSmoke_AllDialogueFilesParse|TestSmoke_ShippedDialoguePassesTheValidators|TestSmoke_NoNewSilentlyIgnoredYAMLKeys|TestShippedRoutesSurviveZoneBoundedMaps"
-timeout 300s .`, from `.github/actions/codegen-and-test/action.yml:57-61`; `go test ./...`
skips it without the variable), then makes one commit of the zone, its outside edits and the
list, files named: no commit on the 3n branch leaves a test red (a zone that renames a quest
noun fails `TestSearchTriggerNounsNameARoomNoun` until its quest edit lands). A failure
there goes back to that zone's drafter, and the controller drops the staged change (`git
restore --staged --worktree` on exactly the files it staged). An outside edit that lands in another zone's room folder (a new noun
for a room that borrows a tagged idle set) waits until that zone is cherry-picked, then
goes in on the 3n branch; the controller never edits a zone folder a drafter still holds.
Drafters run `-run 'TestNounLabels|TestNounLines'` with `NOUN_GUARD_ZONE` set (the
clean-zone test skips itself there in any case). Drafters apply every fix and rename they choose; the owner's review
(Task 14) reverts or changes them. Each zone's subagent gets the zone's
report rows, the spec's section 4 brief quoted in full, `docs/worldbuilding/noun-label-rulings.md`
once it exists, the `dogmud-player-copy` and `dogmud-authoring-content` skills, and the
Edit/Write rule.

- [ ] **Step 1: Per zone, the drafter**
  - writes `noun_labels:` for each noun in groups 2 to 5 and each clash: break at syllables with a space after the hyphen ("chan- nels"); keep the head noun; add a modifier only where it fits and the head alone would mislead in that room; for a noun that cannot fit, a short plain word or an abbreviation, case by case, each flagged;
  - never renames a hidden noun key (owner 2026-12-07, "Both": players' saved finds are keyed by it); a label fixes its button text;
  - fixes each noun the finder does not place by naming it in the room text in plain player copy, or renames the visible noun (flagged for review): the new key, its words in the text, and every reference moved: `grep -rn "<old>" _datafiles/world/dogmud/quests _datafiles/world/dogmud/dialogue _datafiles/world/dogmud/conversations _datafiles/world/dogmud/templates` and the room files (hidden noun `on:`, `:` aliases), plus `grep -rn "<old>" internal --include=*_test.go` for tests pinning the word; a quest `noun:` that names a container, not a room noun, stays;
  - flags each fallback or plural light on the wrong word (N3, Task 12 list 2: descriptions, noun text and idle lines) with a text fix;
  - makes each `not a noun` tagged word (any removed colour) a noun of every room that shows it (owner 2026-12-07: the highlight means you can look at it), with a one or two sentence description in plain player copy; a word named only in an idle line may stay named only there; fixes each `partial` word so the finder lights the whole word; for each sentence Task 12 list 4 flags, proposes cutting or keeping it;
  - resolves each Task 9 collision with a rename of the visible noun (as above);
  - removes each noun that stands for a creature the room spawns (owner 2026-12-07: "keep the rule, remove the dupes. We don't need a room noun for a mob that may or may not be there anyways"; Task 12 list 8), moving any quest or dialogue reference to it into its outside list; the two tutorial rooms (5227 "dummy", 6262 "effigy") are in the first batch; for a noun sharing another word of a mob's name, flags it with what `look <word>` now reaches; a noun naming its creature by a title or by any word of its name ("foreman", 6327; "dragonfly" and "dragonflies" beside the Dragonfly Swarm, 4192) is removed too, flagged; a word Task 11 recorded as a tagged noun whose noun this rule removes (6327 woodcutter, 6334 raptor, 6372 keeper, 5428 herons, 5227 dummy) stays unlit and is never made a noun again;
  - `newcomer_antechamber` only (owner 2026-12-07, "Drop all, move the lesson"): removes every Dewey noun ("guide" and "dewey" in 6258; "dewey" in 6259, 6260, 6261, 6262 and 6467) and moves quest 28's look lesson to the noun "hands" of 6258, flagged as a section 3 row. Its outside list (the controller applies it, in the same commit as the zone, see above):
    - `_datafiles/world/dogmud/quests/28-waking_to_gaius.yaml`: the `looked` hint (45) and the bare-look `npc_say` (295) "Type look guide." become "Type look hands."; the `look_at` trigger (256-270) gets `noun: hands` and its `actor:` text replaced word for word by 6258's `hands` noun text (a `look_at` that fires ends the command, so that text is what the player reads); the `examined` description "You looked closely at your guide." becomes neutral, since a look at Dewey himself also grants it ("You looked closely at what was in front of you."); the comments at 173, 226-234, 252-255 and 279-282;
    - `_datafiles/world/dogmud/dialogue/newcomer_antechamber/9491.yaml:153-154`: "Look guide looks at the guide." becomes "Look dewey looks at Dewey." (the topic is heard in 6261 and later, never in 6258, so it must name something in every antechamber room: Dewey is there, and he is a creature, not a noun);
    - `internal/questengine/quest28_teaching_steps_test.go`: the `look_at` filter and the equality check (`room.Nouns["hands"]` against the trigger's text, keep the check), 260-275; `TestQuest28_LookLessonRewardsACloseLook`'s `tr.Noun != "guide"` filter (300); the walk at 472-473 (`Noun: "hands", RoomNoun: "hands"`); the comment at 228;
    - `coulee_spine_smoke_test.go:335`, `:463` (root package): the `byRoomWord` subtest types `look hands`;
    - `tools/jstest/fixtures/quest-28.json:25`, `:363`: the copied hint and line;
    - then `grep -rnI 'look guide\|noun: guide\|Noun: "guide"' . --exclude-dir=docs` must list only the unrelated made-up quest data in `internal/questengine/loader_test.go:50` and `internal/quests/samecommand_test.go:72`;
    - checks for this zone, beyond the usual: `go test ./internal/questengine/ -run Quest28 -count=1` and `go test . -run 'TestSmoke_Quest28LessonsByButtonLinesAndTypedWords|TestSmoke_NewCharacterSpine' -count=1` (`coulee_spine_smoke_test.go:456`, `:852`);
  - runs `NOUN_GUARD_ZONE=<zone> go test ./internal/guards/ -run 'TestNounLabels|TestNounLines' -count=1` until it passes, commits the zone folder by name on its branch (`content(<zone>): noun labels and text for the deck (#779 3n)`), and reports the commit, the test output and the outside list;
  - writes its review rows to the scratchpad as `<zone>.tsv`: section (1 breaks only, 2 word choice, 3 renames and text edits, 4 new nouns and removed colour words, 5 wrong lights), room, noun, rule A's text, the written text, its sentence, a flag column.

- [ ] **Step 2: After all zones,** the controller merges the rows into five tables, written untracked to the main checkout's `3n-review/` (`1-breaks.md`, `2-word-choice.md`, `3-renames-and-text.md`, `4-new-nouns.md`, `5-wrong-lights.md`), each with its row count at the top, every row naming its zone and room and ending in an empty `owner` column for his marks, and opens them with `code "C:/Users/Calabe Davis/workspace/DOGMud" "<file>"`. Name `3n-review/` in the day's handoff so the EOD root tidy keeps it until the review is done.

## Task 14: The owner's review (gate)

- [ ] **Step 1: Ask, per section, whole or sample** (one AskUserQuestion naming each section's row count). For a sampled section the controller draws about 25 to 40 rows covering each kind of case it holds (short word, compound, possessive, plural, clash, abbreviation against plain word, rename, new noun), across zones, as `3n-review/<n>-sample.md`.
- [ ] **Step 2: Record the rulings** as principles in `docs/worldbuilding/noun-label-rulings.md`, each with its examples and the owner's words quoted; point to it from `.claude/skills/dogmud-authoring-content/SKILL.md`; add it to `docs/README.md`.
- [ ] **Step 3: Re-apply.** One subagent per affected zone re-applies the rulings and lists each row they leave open; only those go back to the owner, item by item. Apply his answers; tests pass; commit per zone, by Task 13's flow: a fresh worktree and branch per zone, made from the current 3n head (Task 13's were removed once merged), then `cherry-pick -n`, the outside list, the controller's checks and one commit.
- [ ] **Step 4: Whole-read sections:** he writes in the `owner` column (blank means accepted); apply his marks directly.

## Task 15: Docs

- [ ] `internal/rooms/context.md`: the noun finder (`FindNounSpans`, `HighlightNouns`, `Room.HighlightText`, `BalanceNounTags`, `StripNounArticle`, the fallback skip list), the matcher's whole-phrase order, `NounNamedInFull` and `FindLookNoun`, `NounLabels`, `NounReadingOrder`, `HiddenNounKeys`, `NounButtonText`; `highlightNouns` and `GetDescriptionFormatted` gone; the guards.
- [ ] `internal/usercommands/context.md` "Targets: start here": `tkLookable` lists nouns and found hidden nouns, leaving out those `Room.NounShadowed` names or a creature named exactly; `nounCandidate`, `holdsNoun`/`hasNoun`; the `noun:` cell key; look's own-item rule, `FindLookNoun` and the one-article lines.
- [ ] `internal/guards/context.md`: the new guards and world checks (`noun_highlight_guard_test.go`, `noun_label_guard_test.go`, `noun_lines_world_test.go`, `noun_zones_test.go`, the pending list, `NOUN_GUARD_ZONE`, `NOUN_PENDING_FILE`).
- [ ] `internal/mobs/context.md`: `SpecName`, a spec's name without copying the spec.
- [ ] `internal/actions/context.md`: `NamedExactly`, and `ResolveLook`'s creature step (a creature or player matched only in part gives way to a room noun named in full). `internal/hooks/context.md`: idle lines lit by `Room.HighlightText`. `internal/actions/context.md` if it describes search's noun lines.
- [ ] `.claude/skills/dogmud-authoring-content/SKILL.md`: a new noun must be named in its room text (or, for a noun made from an idle word, an idle line) and fit a deck cell, else carry a `noun_labels:` entry (a space is the line break); a hidden noun key is never renamed once shipped (saves hold it); room text (description, noun text, idle messages) carries no hand colour but `mobname` and `command`: the finder lights nouns, a highlight means "you can look at this", and a word worth lighting is made a noun (owner 2026-12-07); replace the `feedback_ansi_plural_inside_tag` paragraph and the highlight-tag advice in `feedback_noun_keys_space_separated` (`SKILL.md:182-190`) accordingly; point to the rulings file. `.claude/commands/sketch-quest.md:119` (it tells authors nouns are "ANSI-tagged in description"): fix to match.
- [ ] `docs/PATCH_NOTES.md`: a dated entry in player words: room text now highlights every thing you can look at, once each; `look` finds the thing you name in full, even when you carry something with that word in its name; on a phone or tablet, hold Look to tap one.
- [ ] `docs/roadmaps/TOUCH_ARC_ROADMAP.md` row 3: add "3n room nouns on the deck and one noun highlighter (spec `2026-12-07-touch-room-nouns-design.md`)" after 3d (spec N6).
- [ ] `docs/README.md`, every new file by its row convention: `internal/rooms/noun_find.go`, `noun_order.go`, `internal/guards/noun_highlight_guard_test.go`, `noun_label_guard_test.go`, `noun_zones_test.go`, `noun_lines_world_test.go`, `internal/usercommands/touch_nouns_test.go`, `touch_nouns_cost_test.go`, `look_noun_highlight_test.go`, `internal/rooms/noun_find_test.go`, `noun_order_test.go`, `noun_whole_phrase_test.go`, `internal/guards/testdata/noun_pending_zones.txt`, the two tools and the rulings file; and rewrite the spec's and this plan's own rows (lines 465-466 today, which still name task numbers and "four exact-match copies" from an older draft) to what they say at merge (read how the README lists Go files and tests first, and follow it).
- [ ] A follow-up issue (search first): the web builder and admin `room noun` cannot set `noun_labels`.
- [ ] Run `python tools/context_md_audit.py`; fix what it names. Commit: `docs: 3n room nouns (#779)`.

## Task 16: Ship

- [ ] Gate: `go build ./...`, `go test ./... -count=1` (usercommands unshuffled; touch tests shuffled), CI's boot smoke with `DOGMUD_BOOT_SMOKE=1` (the Task 11 command), `tools/lint.sh`, `gofmt -l .` empty, `internal/guards/testdata/noun_pending_zones.txt` empty, Task 9's world test passing.
- [ ] A local server on a private port from the worktree (dogmud-playtesting: kill only by PID). Screenshots at phone width: the Market Square's text (typed client), Look's long press there, a room with a found hidden noun, the eleven-noun room (two pages). Saved in the main checkout's root as `3n-*.png`.
- [ ] A punchlist for the owner and Malia, ordinary player steps only (a new character, no admin): the Market Square's highlights, hold Look and tap each noun, `look hearth marks`-style names in full, search for a hidden noun then find it in the list, a dark room shows none, an idle message's highlight, a room with a lockbox showing one Lockbox button. Untracked in the main checkout's root as `touch-3n-punchlist.md`.
- [ ] Push, open the PR with `gh pr create --repo pruuk/DOGMud` (what players get, the review counts, Task 8's numbers, no closing keyword for #779 or #403), wait for green CI, run the hands-on device pass, then merge.

## Self-review against the spec

| Spec part | Task |
|---|---|
| One finder, its rules (article never lit, whole words, once, aliases as their target, no small-word, direction or exit fallback), before the wrap, tags balanced | 1, 2 |
| Callers: room text, noun text, item text, idle messages, reading order | 2, 3, 6 |
| 1.1 whole phrase first, own items matched in part give way, found hidden nouns in full; 1.2 one article on every noun line | 4, 3 |
| Nouns sharing a container's or exit's name left out | 7, 9 |
| Other hand colours removed, `mobname`/`command` kept; hidden keys never renamed | 10, 11, 13 |
| `GetDescriptionFormatted` deleted; one-highlighter guard | 2, 5 |
| Found hidden nouns unhighlighted in text; listed once found; reached by their key | 6, 7, 4 |
| Look's list: order, sight, line, aria, capitalised label, mark, screen reader, selector home, cost | 7, 8 |
| `noun_labels:`, space as the break, guard rules, no hand tags, authoring skill | 6, 10, 15 |
| Writing pass, renames with references, tag conversion, new nouns | 11, 12, 13 |
| Review whole or by sample, rulings file, leftovers only | 14 |
| Tests and hands-on | 1 to 10, 16 |
| N1 to N6 | 9; 8; 12; 12; 12; 15 |
