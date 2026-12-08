# Touch slice 3n: room nouns on the deck, one noun highlighter: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Room nouns join Look's long press with short labels that fit a deck cell; every
room, noun, item and idle text highlights its nouns through one finder that follows the
typed matcher's rules; and the typed noun matcher tries the whole phrase before single
words, so each noun button reaches its own noun.

**Architecture:** A noun finder in `internal/rooms` (`noun_find.go`) places each noun in a
text where the text spells its full name (owner 2026-12-07, "Full names only": article
optional and never lit, case ignored, hyphen or space between words, never across a line
break in the text (owner 2026-12-08, "Pay it"), whole
words, each noun once per text with aliases lit as their target, outside tag markup; no
plural spelling, no last word) and is the only highlighter. The room description is lit before it is wrapped, with noun tags balanced per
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
2026-12-08, with this plan: revised through BAR round 8 and the skeptics review of
2026-12-07, with the owner's calls). Issue #779; the matcher's wider unification stays
with #403.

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
- **The root package's real-data tests are gated.** `go test .` without the variable skips the
  spine walk and the quest 28 smokes: `newSpineWalk` (`coulee_spine_smoke_test.go:53`) calls
  `loadShippedQuestWorld` (`quest_loop_smoke_test.go:19-22`), which skips unless
  `DOGMUD_BOOT_SMOKE` (`boot_smoke_test.go:37`) is set, and reports PASS having run nothing.
  Wherever a task below says "the gated root run" it means
  `DOGMUD_BOOT_SMOKE=1 go test . -count=1` (about 77 s by BAR round 8's run; re-time it once),
  which runs the spine walk, the quest 28 smokes and CI's boot smoke together.
- **Artifacts that outlive a session** (Task 9's collision list, Task 11's tag report, Task 12's
  lists, each drafter's `<zone>.tsv`) go to `C:/tmp/dogmud-3n-reports/`, never the session
  scratchpad, and the day's handoff names that folder so the EOD sweep keeps it. One-shot
  files (the empty `NOUN_PENDING_FILE`) stay in the scratchpad.
- Between Task 2 and Task 11 room text can carry a noun tag inside an authored colour tag
  (`fg="itemname"`, and on master already the cyan, yellow and white idle tags; the old
  `>noun</ansi>` skip is gone). Task 11 removes those tags; every commit still passes its
  tests.
- Every task ends in a commit that names its files (`git add <paths>`, then
  `git commit -F - <<'EOF'` with the attribution line, as Task 1 shows). Before each commit run
  `git status` and `git diff --cached --stat` and check only the task's files are staged.
- Model per task: Sonnet for Tasks 5, 11 and 12 (mechanical); Opus for the rest and for
  every drafter in Task 13 (labels, copy and renames are judgement).

## Facts verified against source (master `7cd8d645d`)

| Fact | Where |
|---|---|
| `Room.Nouns map[string]string`, `Room.HiddenNouns map[string]HiddenNoun`, `IdleMessages []string`, all `instance:"skip"` | `internal/rooms/rooms.go:121-122`, `129` |
| `HiddenNoun{Description, HiddenDescription, On}` | `internal/rooms/rooms.go:79-83` |
| `FindNoun` (2671): exact key, else hyphen-folded copy through `foldedNouns` (2650), then `findNounIn` (2686) | `internal/rooms/rooms.go` |
| `findNounIn`: registers each word of a multi-word key as an alias of the first key the map loop reaches (2688-2701); candidates are `util.SplitButRespectQuotes(noun)`, then each word, then the whole phrase LAST (2706-2716); then exact/plural per candidate, a substring fallback over multi-word keys (loop at 2750), a single-word fallback (loop at 2768); every loop ranges a map | `internal/rooms/rooms.go:2686-2786` |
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
| 3d selector: `tkLookable` (67), `candidate` (115), `holdsCheck` and `holds()`, `ruleLook` (219), `seen()` (450), `eachCandidate` (670; `tkLookable` case 787), `targetLabel` (939), `targetItem` (955), `selPickItems` (983), `selPickLevel` (1035); containers named `messaging.CapitalizeStart(th.Ref)` (747) | `internal/usercommands/touch_targets.go` |
| `Item.Label` is the raw text; `buildLevel` shortens labels with `ShortLabel` through `distinctLabels` and numbers clashes " #N" | `internal/buttons/level.go:116`, `150`; `internal/buttons/label.go:38`, `76-81` |
| `ShortLabel("ban- ners", 6) == "ban-\nners"`, `ShortLabel("ban-ners", 6) == "ban-n-\ners"`, `ShortLabel("market cross", 6) == "market\ncross"` | probes 2026-12-07 |
| Every device reports `cellChars` 6 (`--deck-label: 12px`, owner ruling 18) | `_datafiles/html/public/static/css/gomud.css:171` |
| Test helpers: `interactCtx(user, room)`, `interactItems(t, user, room, path...)` (map by key), `keysOf` | `internal/usercommands/touch_interact_test.go:26-45` |
| `setLamp(t, user, room, lamp, want)`; pitch dark is `setLamp(t, user, room, 0, messaging.SightNone)` | `internal/usercommands/touch_interact_guard_test.go:990-998` |
| The seeded test room lists Bobrick (`@2`) then mob `#100` first in Look's list | BAR round 1 probe |
| Look tests: `events.DrainQueuedMessagesForTest(user.UserId)`, `Look(rest, user, room, 0)`, drain again | `internal/usercommands/look_item_noun_test.go:47-53` |
| `touchScenes` (`touchScene{name, setup, succeed, offers, sr}`) | `internal/usercommands/touch_interact_guard_test.go:34-48`; golden `TestTouchDeck_Golden` (`touch_deck_golden_test.go:382`), `UPDATE_TOUCH_GOLDEN=1` |
| `internal/guards` has `repoRoot(t testing.TB)` and may import `rooms` and `buttons` | BAR round 1 |
| 1,356 YAML files under `rooms/`: 1,308 room files, 48 `zone-config.yaml`; 1,307 match boot's pattern `[0-9]*.yaml` (`find -name "[0-9]*.yaml"`, re-counted 2026-12-07), the one other being `shadow_realm/-1.yaml`, which boot never loads | `find` |
| Item-name tags: 1,530 `fg="itemname"` (description 1,391, idle 137, nouns 2); 1,499 with the whole open tag on one line; 31 with `<ansi` and `fg="itemname">` on different lines (e.g. `new_plymouth_docks/5506.yaml:16-17`); 47 whose tagged text runs onto the next line | grep and BAR round 1 probe |
| 130 of the 137 idle tags name a noun `look` reaches; 7 do not (5201 pot, 5216 song, 5245 tongs, 5247 forge, 5265 bottles, 5282 grass, 4105 bell) | probe 2026-12-07 |
| 63 noun keys whose first typed word is another noun, or a word of another noun, in the same room (e.g. 4023 "hearth marks"/"hearth"; 5440 "market cross"/"market stalls"; 4161 hidden "root-gap" against "root tangle") | BAR round 1 probe |
| Runtime writers of `Room.Nouns`: admin `room noun` (`admin.room.dispatcher.go:72`, `83`); the web builder (`modules/gmcp/gmcp.Build.go:722`, whole map); `prose_wrap.go:165` | grep |
| `look`'s chain: `ResolveLook` (63: creatures by `ResolveTargetActor`, a sealed crate or visible container handed back as `LookOther`, exits), the player look's own sealed crate and container checks after `LookOther` (`MatchesSealedCrate` 254, `FindVisibleContainerByName` 261), direction alias refusal (350), `FindItemNoun` exact (360), own items `Character.FindItem` (372; prefix or any substring of the name, `util.stringMatch` `util.go:571`), floor item named in full (436), room noun (444) | `internal/usercommands/look.go`; `internal/characters/inventory.go:549` |
| `Item.NameMatch(s, allowContains) (partial, full bool)`; `floorItemNamedInFull` uses `NameMatch(lookAt, false)` | `internal/usercommands/look.go:629-640` |
| Hidden noun finds are saved by key: `Character.Discoveries` (`yaml:"discoveries"`) | `internal/characters/character.go:333` |
| `look.go:806-819` builds the sorted hidden key list by hand and checks `HasDiscovery` per key (813); `actions.sortedHiddenNouns` (`search.go:639`, callers 575, 620) builds the same list | `internal/usercommands/look.go`; `internal/actions/search.go` |
| Hand-written "found hidden noun" checks: `look.go:448`, `look.go:813`, `usercommands.go:619`, `search_feature.go:126`; the precedent for one statement of such a rule is `Room.ContainerVisibleTo(char, name)` (nil char sees none) | `internal/rooms/rooms.go:2582-2591` |
| Search's resolver: `actions.FindSearchFeature(char, room, typed)` drops lead words (`normalizeFeatureName`), then `FindNoun`, then found hidden nouns by `bestMatch` (`util.FindMatchIn`) over the found keys, then visible containers | `internal/actions/search_feature.go:100-151` |
| The unknown-verb nudge: `usercommands.featureNamedBy(user, room, typed)`: `NounNamedBy`, then a found hidden key equal to the typed text hyphen-folded; `read` calls it (`read.go:62-67`) and then `Look` | `internal/usercommands/usercommands.go:607-624` |
| `FindHiddenNoun`'s only production caller is `look.go:447`; it fuzzy-matches over every hidden key before `look.go:448` checks the find, so an unfound key can shadow a found one | `internal/rooms/rooms.go:2604-2645` |
| Sealed crates are runtime state: `_datafiles/**/crates/` is gitignored (`.gitignore:31`), attached at boot (`main.go:2096-2106`, `AttachSealedCrate` `rooms.go:3517`); `MatchesSealedCrate` (3524) takes "crate", "shipping crate", "sealed crate"; `sealedcrate.New(roomId, capacity)` builds one in memory (`sealedcrate.go:28`) | `internal/rooms/rooms.go`; `internal/sealedcrate/sealedcrate.go` |
| `DropDoubledItemArticles` (`item_article.go:21`) drops a name's own article after "the/this/your/their/his/her/its" when the name sits in an `item`/`itemname` tag (`itemNameAfterWord`, 13); it runs in `Normalize` (`normalize.go:99`), never skipped, which `RenderForRecipient` (`pipeline.go:69`) runs for every `user.SendText` (`userrecord.go:610`) and room send (`rooms.go:294` and siblings) | `internal/messaging/item_article.go`, `normalize.go`, `pipeline.go` |
| `SearchFeature.Spot()` is `"on the " + f.Name` outside any tag (`search_feature.go:70-78`); it is saved as `Item.BaubleSpot` and shown by `BaubleSpotSuffix` (`bauble_placement.go:53-57`) and `leftWhere` (`search_bauble.go:383`); `search.go:237` prints `is searching the %s` with no noun tag | `internal/actions/search_feature.go`, `search.go`; `internal/items/bauble_placement.go` |
| `items.NameWithoutArticle(name)` drops a leading "a", "an", "the" or "some" (`leadingArticle`, 129-139); a name that is only the word keeps it | `internal/items/article.go:119` |
| The mob look trims its own `at ` then `the ` (case-sensitive) before `ResolveLook` | `internal/mobcommands/look.go:25-35` |
| `util.NormalizeForMatch` (lower case, both apostrophes dropped, 564); `util.GetMatchNumber` strips `N.`/`all.`/`#N` (400); `util.NounsDifferOnlyByNumber` (`nounnumber.go:51`) | `internal/util/util.go`, `nounnumber.go` |
| `Item.NameMatch` counts a full match on `Name()`, `NameSimple()` or the adjective name (`items.go:629-690`); the shipped Hooded Lantern's `namesimple` is `lantern` (`items/armor-20000/light/20097-hooded_lantern.yaml:3`) | `internal/items/items.go` |
| Seeded test items: Iron Sword (`NameSimple: "Sword"`, 280-291) and Chain Mail (no `NameSimple`, 292-301) | `internal/usercommands/usercommands_test.go` |
| `fileloader.LoadAllFlatFiles[int, *rooms.Room](<DataFiles>/rooms, "[0-9]*.yaml")` is boot's room loader (`save_and_load.go:612`): it parses, checks `Filepath()`, runs `Validate` and refuses a duplicate id; `shadow_realm/-1.yaml` does not match the pattern and is never loaded | `internal/fileloader/fileloader.go:165-230`; `internal/rooms/save_and_load.go:581-681` |
| `touchCellChars = 6` and `labelProblems(labels, cellChars, shorten)` | `internal/guards/touch_label_guard_test.go:20`, `76` |
| `messaging.WrapAnsi` closes every open tag at a fold and reopens it on the next line (`wrap.go:53-69`); room descriptions wrap with `util.SplitString`, whose fold into `WrapAnsi` the wrapper guard records as a separate change awaiting its own snapshot review (`one_word_wrapper_guard_test.go:57-61`, `70-72`) | `internal/messaging/wrap.go`; `internal/guards/one_word_wrapper_guard_test.go` |
| `rooms.wrapProse(body, width) ([]string, bool)` (348; caller 300, width `proseWrapWidth` 78 less the indent) refuses a double space and a word wider than the line; the wrapper guard allows it by name (`one_word_wrapper_guard_test.go:67`) | `internal/rooms/prose_wrap.go` |
| A shape is named `messaging.UnseenNoun(sight)` ("a figure", `figureNoun` at 36) in Look's list | `internal/messaging/hidenames.go:42`; `internal/actions/visible_here.go:125` |
| The round-build cost guards: `TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck` (433), `...GrowsNoFasterPerCreature` (518), `...TakesAtMostFourTimesTheRoomInfoCheck` (544); CI runs the last two in its "Buttons cost timing" step | `modules/gmcp/gmcp.ButtonsCost_test.go`; `.github/actions/codegen-and-test/action.yml:88-90` |
| Tests that read shipped data outside the guards: `internal/dialogue`, `internal/conversation`, `internal/behaviortree`, `internal/quests`, `internal/questengine` (grep of `_datafiles`/`world/dogmud` in their tests) | grep |
| `Room.Exits map[string]exit.RoomExit` (key = exit name); `keywords.TryDirectionAlias(w)` (rooms already imports `keywords`) | `internal/rooms/rooms.go:118`; `internal/keywords/keywords.go:199` |
| A test user wraps at 80 (`GetLineWidth` default); `util.SplitString` leaves a noun's open tag at the end of line 1 when the noun moves whole to line 2 (`punctuationRegex` sees the tag's `"`, `util.go:81`, `285`) | `internal/users/userrecord.go:647-650`; BAR round 2 probe |
| The guards package forbids `filepath.WalkDir`; walk with `util.WalkDirTolerant(root, fn)` | `internal/guards/tolerant_walk_guard_test.go:107`; `internal/util/walk.go:25` |
| The narration audit fingerprints each event's lines; the `is examining the` entry is `messaging_surface_guard_test.go:1384` | `TestNarrationSitesMatchViewpointAudit` |
| Touch stale guard: `knownHoldsBuilders` (42), `expectedBindings` (160), `removeBinding` (270); top build cost table `topBuildCosts` (540) needs a row per scene and deck; `requireResolves` (593) | `internal/usercommands/touch_targets_guard_test.go`, `touch_interact_guard_test.go` |
| `targetItem` is at 955 | `internal/usercommands/touch_targets.go` |
| Numbered room files: 1,307 match `^\d+\.yaml$` (boot's `[0-9]*.yaml`), plus `shadow_realm/-1.yaml`, which boot never loads | `ls`, 2026-12-07 |
| Other hand colour tags in room text: idle 145 plain colours (cyan 111, yellow 24, white 7, others) and 11 `mobname`; descriptions 3 `mobname` and 6 invented colours (5469 to 5471) | BAR round 2 probe |
| 17 nouns are shadowed by a container, crate or exit of their room (e.g. 3040 lockbox, 498 strongbox, 6433 "north", 468 "portal", and 4023 "table", which the container "bedside table" takes by part); 24 are left off the deck counting those named like a spawned creature, and 22 of the 24 are lit in the description or an idle line (6258 "dewey" and 6392 "warden prime" are not; BAR round 8 said 23, missing 6392) | BAR round 8 (round 2 counted 16); lit count by the Tasks 9/10 reviewer's probe, 2026-12-08 |
| Before Task 4, room 6131 `look charts` reached "old charts", not "the charts"; with the whole name first it reaches "the charts" (BAR round 8: no problem left) | BAR rounds 2 and 8 |
| "the " + noun key is also printed by `get.go:719`, `search.go:235`, `:237` (`is searching the %s`, no noun tag), `:675` (`Tucked into the`), `:682`, `search_feature.go:193`, and `look.go:362` (wearable-noun header); all but `:237` put the key in a noun tag straight after "the " | grep, BAR round 3; read 2026-12-07 |
| `keywords.TryDirectionAlias` dereferences a nil table when keywords are not loaded (tests, tools) | `internal/keywords/keywords.go:200` |
| `FindSearchFeature` (113-151): `normalizeFeatureName`, then `room.FindNoun` (119), then the found hidden keys by hand (`HasDiscovery` at 126, `bestMatch`, 123-134), then containers; `featureNamedBy` (`usercommands.go:610-624`): `NounNamedBy`, then a hand loop over hidden keys with `HasDiscovery` (618-622); the player look's hidden list carries a "no user nil check: command dispatch always supplies a live user" comment (`look.go:801-805`) | `internal/actions/search_feature.go`; `internal/usercommands/usercommands.go`, `look.go` |
| `util.NormalizeForMatch` (`util.go:558-568`): lower case, apostrophes dropped, documented as "players never have to type an apostrophe"; `Item.NameMatch` builds on it (`items.go:637-646`) | `internal/util/util.go`; `internal/items/items.go` |
| `mobs.SeedMobsForTest(specs, instances) func()` (`test_helpers.go:26`); CI runs every package but guards with `-race` (`action.yml:116`) | `internal/mobs/test_helpers.go`; `.github/actions/codegen-and-test/action.yml` |
| `ResolveLook` order: creatures (`ResolveTargetActor`, 127-140); with no creature it records `PetUserId` (141-144), which `ResolveLook` itself never acts on: each look reads it at its own pet step, after room nouns (player `usercommands/look.go:498`, room nouns 444; mob `mobcommands/look.go:109`, room nouns 102); then `lookNamesAnObject` (called 147; sealed crate or `FindVisibleContainerByName`, 213-221), then `FindKnownExitByName(char, ...)` and its direction-alias retry (152-160); the player look repeats the crate and container checks itself after `LookOther` (`usercommands/look.go:254`, `261`) | `internal/actions/look.go` |
| `TestEveryPlainExitLookupIsRegistered` fails any unregistered `FindExitByName` under `internal/usercommands/`; `FindKnownExitByName(char, ...)` and `FindVisibleContainerByName(char, ...)` are the player-facing lookups; both are nil-safe for char (`KnowsSecretExit` checks `c == nil`, `character.go:684`), but `findExitByName` calls `keywords.TryDirectionAlias` (`rooms.go:2859`), so a caller in a test needs keywords seeded; the guards `TestMain` does not load them | `internal/guards/exit_lookup_guard_test.go:62`, `105`; `internal/rooms/known_exits.go:147`; `rooms.go:2582-2600`, `2844` |
| World guards load data with `rooms.LoadDataFiles()`, `items.LoadDataFiles()` and siblings | `internal/guards/coulee_npc_light_guard_test.go:85-89` |
| The noun text highlight in `look.go` sits inside `if !isSneaking` | `internal/usercommands/look.go:465-478` |
| No room YAML line-length guard exists; the room prose folder is `rooms.wrapProse(body, width)` / `canFoldProse` (`prose_wrap.go:348`, `204`); no `context.md` names either | `internal/rooms/prose_wrap.go` |
| The room file pattern `"[0-9]*.yaml"` is written once in Go, at boot's loader; no named constant holds it | `internal/rooms/save_and_load.go:612` (grep 2026-12-08) |
| `ShortLabel` lives in `internal/buttons/label.go:38`, which already imports `strings`; `touchCellChars = 6` is a guards test constant, with no production twin | `internal/buttons/label.go:3-12`; `internal/guards/touch_label_guard_test.go:20` |
| `internal/devtools` imports `configs`, `exit`, `gametime`, `mapper`, `rooms`, `util`; its importers are `usercommands` (`admin.devtool.go`) and the guards (`durable_write_guard_test.go`); none of `items`, `mobs`, `keywords`, `fileloader`, `mudlog`, `configs`, `rooms` depends on `devtools` or `usercommands` (`go list -deps`, 2026-12-08), so `devtools` may import them | `internal/devtools/*.go` |
| `items.SeedItemsForTest` (`test_helpers.go:6`), `keywords.SeedKeywordsForTest` (`test_helpers.go:9`) and `mobs.SeedMobsForTest` (`test_helpers.go:26`) live in non-test files; `keywords.LoadAliases` panics on a load error (`keywords.go:224-237`); `items.LoadDataFilesE` returns one (`itemspec.go:932`) | `internal/items`, `internal/keywords`, `internal/mobs` |
| A tool points the world at a folder with `configs.ReloadConfig` then `configs.AddOverlayOverrides(map[string]any{"FilePaths.DataFiles": dir})` (`setDataFiles`, 83-94; callers 130-134) | `cmd/dialoguecheck/main.go` |
| Item nouns: only item 20097 (Hooded Lantern) has any, its one key `hood`; no room noun or hidden noun key is "hood" | `items/armor-20000/light/20097-hooded_lantern.yaml:17-18`; grep 2026-12-08 |
| U+2018, U+2019, U+2013, U+2014 in shipped text: none in room text (one em dash, in a YAML comment, `stillwater/4110.yaml:34`); item files hold 40 em dashes, none beside an item noun key | grep and probe 2026-12-08 |
| Noun keys named exactly by an item's full name in `NameForm` (the plan's rule, `NamedExactly` on `TrimLookFiller(key)`): 10 (5603 cut flowers, 5521 spent wax wrapper, 4114 and 4178 lake mint, 4178 cattail down, 4148, 4164 and 4179 watercress, 4166 blood moss, 4171 oak bark); nouns equal to an item's `NameSimple` only: 97 (100 match a short name; the three watercress nouns also match the full name). The 10 fail the world test and are renamed in Task 13 (owner 2026-12-08, "renamed them"); the 97 are information | probe over 1,307 room files and 480 item specs, 2026-12-08 |
| `normalizeFeatureName` drops any run of `searchLeadWords` (the, a, an, in, inside, into, on, onto, under, underneath, beneath, below, behind, around, through, among, at, by, near, beside, over) and lower-cases; `FindSearchFeature` refuses an empty result | `internal/actions/search_feature.go:87-106`, `114-117` |
| Go files that write `fg="noun"` today: `search.go` 5, `look.go` 5, `admin.room.dispatcher.go` 2, and one each in `search_feature.go`, `bauble_placement.go`, `mobcommands/look.go`, `get.go`, `roomdetails.go`, `rooms.go`; `item_article.go` none | grep 2026-12-08 |

## Decisions taken without asking (this plan)

| Decision | Why | If wrong |
|---|---|---|
| No cache: `NounReadingOrder` computes per call | No per-round build reads Look (facts table); runtime writers replace `Nouns` wholesale, which a cache would have to hear | Add a cache if Task 8's measurement shows the Interact level too slow |
| "Once per text" is once per description part: `wrapDescriptionParts` lights each part, so a noun named in the description and again in a mutator's modifier text is lit in both; `NounReadingOrder` reads the base description only | A modifier is a separate sentence shown under its own colour; joining the parts would move the tag-balancing across colour boundaries (BAR round 7) | Light the joined parts once |
| A noun tag split by the wrap is closed at the line's end and reopened on the next line | `ApplyColors` shields only whole tags and the minimap is appended per line | None found |
| A shared word goes first to a key whose last word it is, then to the key sorted first | Owner ruling: "whole phrase first" keeps single words; their map-order randomness must go for the guard to pin anything; the head noun keeps today's usual answer ("oak" to "old oak", 4171, BAR round 4) | Plain sorted order |
| Item text lights only text that is an item noun's key as written, case ignored (no article key, no hyphen fold) | `FindItemNoun` matches the typed word exactly; lighting what it cannot reach breaks the noun colour's promise | Move `FindItemNoun` onto the shared matcher (#403) |
| "the the" is fixed on every line that prints a noun key (look, mob look, get, search), in one place: `messaging.DropDoubledItemArticles` also reads the noun tag; the two lines with no noun tag after "the " (`search.go:237`, `SearchFeature.Spot()`) call `items.NameWithoutArticle` at the site. Superseded in the build (owner 2026-12-08, "yes"; Task 3b): every such line names the noun by `rooms.NounWithThe`/`NounWithTheLit` and writes no "the" of its own; the pipeline stage stays as a net | The owner's "Fix it" applied as its principle (spec 1.2); the pipeline already runs that stage on every send, so no call site is edited and a new line cannot miss it (BAR round 8) | Narrow to look's two lines |
| `DropDoubledItemArticles`' proper-name branch (`items.IsProperName`) stays item-only; a noun tag only loses a leading article | A noun key is not an item name, and `IsProperName` reads the item catalogue | Let noun keys take the proper-name rule too |
| Look's steps between the creatures and the nouns live in one rooms method, `Room.LookObjectBeforeNouns(char, phrase) LookObject` (sealed crate, visible container, known exit, its direction alias); `ResolveLook` calls it and hands the result to the player look in `LookResolution.Object`; `NounShadowed` is that method on `TrimLookFiller(key)` | The deck, the world test and look ran three hand copies of this order (BAR round 8, D C1); rooms is the one package all of actions, usercommands and guards import | Keep the order in `actions` and have the deck call `actions` (it already imports it) |
| One resolver for "a room noun or a found hidden noun": `Room.FindLookNoun(char, phrase)`; `actions.FindSearchFeature` calls it for its noun steps, and `featureNamedBy` calls `NounNamedInFull` before `NounNamedBy`; `Room.HiddenNounKnownTo(char, key)` replaces every hand-written found check; the fuzzy hidden match runs over the found keys only | look, search and read disagreed on 4161 "root-gap" (BAR round 8, D M1); filtering first means an unfound key never shadows a found one (`look.go:447-448` today fuzzy-matches all keys first) | Keep each command's own resolver and test that they agree |
| `featureNamedBy` stays strict (every word must name the noun, `NounNamedBy`) | It answers an unknown verb's whole rest, which may be a sentence; look's resolver is lenient | Make it `FindLookNoun` too |
| One name form: `util.NounFold(s)` (lower case, hyphen as space, one space between words) and `util.NounNameForm(s)` (`NounFold` of `NormalizeForMatch`, so apostrophes dropped); `rooms.NameForm(s)` drops a leading article with `items.NameWithoutArticle` first. `namedInFull`, `NamedExactly`, the deck's figure check and the world test's creature rule compare in `NameForm`; the finder's key form is `NounFold` of the bare key | Five hand copies of "case, article, hyphen" drifted (BAR round 8, D M2). The finder keeps apostrophes because it lights text by byte position: dropping them in the text would light "we'll" as the noun "well"; a key and text that differ only by an apostrophe stay unplaced and the label guard sends them to the writing pass | Drop apostrophes in the finder too, with an offset map, and list apostrophe lights for the wrong-light review |
| `rooms.NamedExactly(name, typed)` lives in rooms, not actions | `actions` imports `rooms` (and `buttons` imports `actions`), so a rooms method (`NounLeftOffDeck`) could not call an actions function | None found |
| `StripNounArticle` is not written; every caller uses `items.NameWithoutArticle`, which also drops "some" | The unify rule; no shipped noun key opens with "some " (grep `^  some [^:]*:` over room files matched one folded description line, no key) | Add a rooms copy without "some" |
| `wrapDescriptionParts` keeps `util.SplitString`, and `BalanceNounTags` repairs the noun tags it splits; it goes with #1012 (touch arc roadmap slice 6, `docs/roadmaps/TOUCH_ARC_ROADMAP.md:317`), which folds `SplitString` into `messaging.WrapAnsi` (which already reopens tags at a fold), and the wrapper guard's `wrapDescriptionParts` reason says so. The second copy has the owner's yes (2026-12-08, "that seems fine"; spec rulings list), so nothing is asked at Task 2 | `WrapAnsi` rejoins a folded line's words with single spaces and wraps differently from `SplitString`, so moving the room description alone changes every room screen beyond noun tags, which the wrapper guard (`one_word_wrapper_guard_test.go:57-61`) records as its own change awaiting a snapshot review; `BalanceNounTags` measures no width and wraps nothing | Use `WrapAnsi` in `wrapDescriptionParts` now and review every room-screen golden diff in Task 2 |
| The world checks and both tools read rooms with boot's loader, `fileloader.LoadAllFlatFiles[int, *rooms.Room]` with `rooms.RoomFilePattern` (boot's `"[0-9]*.yaml"`, exported as one constant in Task 6, skeptics A-002), one zone folder at a time, and compare the count with an independent count of files matching that pattern on disk | The unify rule (BAR round 8, D M5); a hard-coded 1,308 counted a file boot never loads | Load once with `rooms.LoadDataFiles` and filter by zone |
| Data-only checks (world test, label guard, Task 12) see no sealed crate; `NounShadowed`'s crate case is pinned on a hand-built room with an in-memory crate | Crates are gitignored runtime state (`.gitignore:31`); a test reading them passes on one machine only (BAR round 8, A C1) | Ship a crate fixture under `testdata` |
| `Room.NounLeftOffDeck(char, key, figures)` is the one "left off the deck" rule (shadowed, or a figure named exactly), and `Room.SpawnedMobNames()` gives the data-only checks their figures | The deck, the world test, the label guard and Task 12 list 6 each wrote it (BAR round 8, D M7) | None found |
| `rooms.KeptRoomTextTags` (`command`, `mobname`) is the one kept-tag list | The finder, the label guard and the Task 11 tool each held one (BAR round 8, D M8) | None found |
| The finder's line-break rule (owner 2026-12-08, "Pay it": no noun across any line break) is built by `foldForSearch` leaving "\n" unfolded, so a form, which never holds "\n" (`util.NounFold`), cannot match across one; no clause of its own | The simplest form of the ruling: no blocking pass, and the old paragraph clause pinned nothing (BAR round 8, A M2) | Mark "\n" bytes as blocked in `findNounSpans` instead; the same tests pin it |
| `wrapProse` is exported as `WrapProse` for the Task 11 tool, and the wrapper guard's allowlist key moves with it | A thin exported alias whose name dodged the guard's pattern would hide a wrapper from it (BAR round 8, D minor) | None found |
| One worktree and branch per drafter (`C:/tmp/dogmud-3n-<zone>`), up to four at once; the controller cherry-picks a zone, applies its outside list, then runs the full checks | A shared worktree let one drafter's half-written YAML fail another's world-loading tests (BAR round 4) | Drafting in series in one worktree |
| Review tables are written untracked to the main checkout's `3n-review/` and opened from there | The owner never opens worktree folders; tables are throwaway | Commit them under `docs/` |
| One shrinking pending-zone list in `internal/guards/testdata/noun_pending_zones.txt`, read by the label guard and the world test (both in `internal/guards`), edited only by the controller | 1,066 labels land zone by zone; parallel zone agents would collide on one list | None |
| The world test lives in `internal/guards` | Its `TestMain` puts the working directory at the repo root, so the real loaders work, and no seeded registry of another package is overwritten | `t.Chdir` in usercommands |
| A noun named exactly like a creature or player seen here is left out of the deck | The owner's "Same rule as items" keeps an exactly named creature first; the list already shows it (a creature that wanders in, or a player whose name is a noun; spawned duplicates are removed from content) | Show both buttons |
| Look's own-item give-way compares `Item.Name()` with `rooms.NamedExactly`, never `Item.NameMatch`'s full flag (and so does the floor-item step, by the owner's 2026-12-08 "Seems fine"); the 10 nouns whose key is an item's full name are renamed, not special-cased (owner 2026-12-08, "renamed them") | The owner's "Noun wins" counts the full name only; `NameMatch` also counts `NameSimple()` and the adjective name (`items.go:638-651`) | Use `NameMatch` and the 97 short-name nouns (recount 2026-12-08, facts table) stay shadowed by carried items |
| The world test also asserts that every span the finder lights in a room's description and idle lines reaches its noun when typed (`FindLookNoun(seer, TrimLookFiller(phrase))`), skipping nouns left off the deck | BAR round 8, D M2 asked for it; a left-off noun reaches its container or exit by the owner's "Leave the noun out" | Drop the skip, and the 24 left-off nouns fail a rule the owner already ruled on |
| Task 11's `text fix` mark is decided by `NounsDifferOnlyByNumber`, a word of `NameForm` of a key, or a hyphen-folded match; `never a noun` by `LookObjectBeforeNouns(nil, X)` or a spawned mob name ending in the word | B minors 2 and 3 named the cases, not the test; these are the game's own calls | The marks are review hints only; a wrong mark costs a drafter one row's judgement |
| Task 14's capitalised-match question is asked with option (a), "keep the finder's rule", first and option (b) built only on his answer | B minor 6 is a suggestion the brief said not to decide | None: nothing is built until he answers |
| Every cross-session artifact (Task 9 collisions, Task 11 tag report, Task 12 lists, drafter TSVs) lives under `C:/tmp/dogmud-3n-reports/`, named in the handoff | The session scratchpad is cleared between sessions; the box-hygiene sweep keeps what a handoff names | The sweep deletes them after a day unreferenced, and Tasks 12 and 13 re-run their inputs |
| Rename sweeps grep the old word, whole-word, across all of `_datafiles/world/dogmud` (BAR round 8, C minor 9), plus tests under `internal`, not only `noun:`/`on:` | Quest hints and help text tell players what to look at (`TestQuest28_LookLessonIsAHighlightedNoun`) | None |
| What the world checks and the two tools share lives in non-test packages, added in Task 6 Step 5b: `rooms.RoomFilePattern` (boot's pattern, used at `save_and_load.go:612`), `buttons.FitsAsWritten(text, cellChars)` beside `ShortLabel`, and `devtools.LoadNounWorldData(dataFiles)` (keywords, item specs, mob specs; restore func out). The guard keeps only a `SetConfigForTest` wrapper; the tools set the world as `cmd/dialoguecheck` does | Skeptics A-002: the guard's helpers sat in `_test.go` files the tools cannot import, so each tool would have held a copy. `devtools` is the world-authoring package, already imported by the guards, and imports nothing that imports it back (facts table) | A new package (`internal/worldcheck`) for the loader; nothing else moves |
| The label guard checks placement ("not found in the room description or another noun's text" since the owner's 2026-12-08 idle rule, Task 10b) for every noun, a left-out one included; only fit, clash and the label-names-its-noun rule skip left-out nouns | Skeptics A-006: spec section 3 makes no exception for left-out nouns, and the early return hid an unlit noun the deck also hides (by BAR round 8 one, 6258 "dewey", which Task 13 removes) | Skip placement for left-out nouns again; list 3 and the guard's count drop by the left-out unplaced nouns |
| The finder decodes the boundary rune and reuses `messaging.IsNameRune` (any letter or digit, or an underscore) plus the hyphen as its word characters (`joinsWord`), so U+2018, U+2019, U+2013, U+2014, curly double quotes, an ellipsis and a no-break space beside a match are punctuation; a non-ASCII letter still joins a word (Task 1 review: the hand list of four runes was a second word test beside `isNameRune`, now exported) | Skeptics A-009: `wordByte` counted every byte at or above 0x80 as a letter, so a word between curly quotes or beside a typographic dash never lit. No shipped room text holds one beside a noun today (facts table), so nothing lit changes now | Treat every non-ASCII rune as a letter again; text with curly quotes or dashes stays unlit |
| The world test fails a room noun or hidden noun key whose `NameForm` equals any item spec's noun key | Skeptics A-011: `FindItemNoun` (`look.go:360`) answers before room nouns for anything a player wears or carries, so such a noun is shadowed by gear; it passes today (only 20097 "hood", facts table). It sits beside the full-name rule the owner ruled (2026-12-08, "renamed them") | Log it as information and accept the shadowing |
| Task 6 carries the shared plumbing (Step 5b) and the search-trim table test, though neither is about labels or reading order | The search test needs Task 6's `TrimLookFiller`; the plumbing needs nothing of 3n and only has to land before Task 9, its first caller; Task 6 already holds rooms changes, and a separate task would renumber every cross-reference | A task of its own between 8 and 9 |
| Search keeps its own wider lead-word trim (`normalizeFeatureName`: "under", "behind", "beside" and the rest) for its own grammar; a table test (Task 6) holds that, on every phrase `TrimLookFiller` trims, both trims reach the same noun through `FindLookNoun` | Skeptics A-013: "search under the table" is search's grammar, which look does not have; one resolver (`FindLookNoun`) is the unify rule's point, and the trims agree where both apply | Search calls `rooms.TrimLookFiller` and loses its preposition phrases |

---

## Task 1: The noun finder

**Files:**
- Modify: `internal/util/nounnumber.go` (add `NounFold`, `NounNameForm` beside `NounHyphenFold`)
- Test: `internal/util/nounnumber_test.go`
- Create: `internal/rooms/noun_find.go`
- Test: `internal/rooms/noun_find_test.go`

- [ ] **Step 0: The one name form, in util** (the unify rule: BAR round 8 found five hand copies of "case, article, hyphen"). Add to `internal/util/nounnumber.go` a test first, in `nounnumber_test.go`:

```go
func TestNounFoldAndNounNameForm(t *testing.T) {
	for in, want := range map[string]string{"The  Well-Trough ": "the well trough", "potter's wheel": "potter's wheel", "a\nb": "a b"} {
		if got := NounFold(in); got != want {
			t.Errorf("NounFold(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"Potter's Wheel": "potters wheel", "Healer’s  Root": "healers root", "Warden-Prime": "warden prime"} {
		if got := NounNameForm(in); got != want {
			t.Errorf("NounNameForm(%q) = %q, want %q", in, got, want)
		}
	}
}
```

Run `go test ./internal/util/ -run TestNounFoldAndNounNameForm -count=1`: FAIL (`undefined: NounFold`). Then:

```go
// NounFold is the one form the noun finder and the name comparisons build
// on: lower case, a hyphen read as a space (NounHyphenFold), any run of white
// space as one space, trimmed. The noun finder looks for a key in this form,
// so a form never holds two spaces in a row (3n).
func NounFold(s string) string {
	return strings.Join(strings.Fields(NounHyphenFold(strings.ToLower(s))), " ")
}

// NounNameForm is NounFold with apostrophes dropped (NormalizeForMatch): the
// form two names are compared in when a player names a thing in full, since
// players never type an apostrophe ("potters wheel" names "potter's wheel").
func NounNameForm(s string) string {
	return NounFold(NormalizeForMatch(s))
}
```

Run it again: PASS.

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
		// items.NameWithoutArticle is the one article stripper: "some" too.
		{"some is an article too", "a few barrels", map[string]string{"some barrels": "x"}, "a few " + tag("barrels")},
		{"the article is never lit", "Walk past the stalls.", map[string]string{"the stalls": "x"}, "Walk past the " + tag("stalls") + "."},
		{"hyphen matches space", "a low well-trough catches", map[string]string{"the well trough": "x"}, "a low " + tag("well-trough") + " catches"},
		{"space matches hyphen", "the nave lamps glow", map[string]string{"nave-lamps": "x"}, "the " + tag("nave lamps") + " glow"},
		// Owner 2026-12-07, "Full names only": a plural or singular spelling
		// and one word of a longer name are never lit.
		{"a plural is never lit", "two old barrels", map[string]string{"barrel": "x"}, "two old barrels"},
		{"a singular is never lit", "one barrel", map[string]string{"barrels": "x"}, "one barrel"},
		{"one word of a longer name is never lit", "two grizzled farmers argue", map[string]string{"the feuding farmers": "x"}, "two grizzled farmers argue"},
		{"the full name lit, a lone word not", "the old market cross and a cross", map[string]string{"the market cross": "x"}, "the old " + tag("market cross") + " and a cross"},
		{"whole words only", "you cannot afford it", map[string]string{"ford": "x"}, "you cannot afford it"},
		{"never inside a hyphenated compound", "the lake-wind blows", map[string]string{"lake": "x"}, "the lake-wind blows"},
		// Owner 2026-12-08, "Pay it": no noun spans any line break in the
		// text. A folded YAML paragraph break parses to one "\n"; a literal
		// (|) text keeps each line end as "\n". foldForSearch leaves "\n" as
		// it is and no form holds one (util.NounFold), so neither is crossed.
		{"never across a paragraph break", "the old\nwell stands", map[string]string{"old well": "x"}, "the old\nwell stands"},
		{"longest first", "Still deep water here, and water.", map[string]string{"water": "", "deep water": ""}, "Still " + tag("deep water") + " here, and " + tag("water") + "."},
		{"lit once per text", "a stone, a stone", map[string]string{"stone": "x"}, "a " + tag("stone") + ", a stone"},
		{"never inside markup", `<ansi fg="map-deep-water">~</ansi> water`, map[string]string{"water": "x"}, `<ansi fg="map-deep-water">~</ansi> ` + tag("water")},
		{"a key and a longer key ending in it", "a bench and a patient bench", map[string]string{"bench": "x", "patient bench": "y"}, "a " + tag("bench") + " and a " + tag("patient bench")},
		{"alias keys are found too", "a floor board creaks", map[string]string{"floorboard": "x", "floor board": ":floorboard"}, "a " + tag("floor board") + " creaks"},
		{"a noun and its alias lit once", "the flagstones and the floor", map[string]string{"floor": "x", "flagstones": ":floor"}, "the " + tag("flagstones") + " and the floor"},
		// BAR round 7: the longer alias, found later, must not beat the
		// noun's own earlier mention.
		{"lit at its first mention, by any of its names", "the floor, then flagstones", map[string]string{"floor": "x", "flagstones": ":floor"}, "the " + tag("floor") + ", then flagstones"},
		{"a hyphenated key is lit whole only", "open to the south; a lean-to", map[string]string{"lean-to": "x"}, "open to the south; a " + tag("lean-to")},
		{"apostrophe key", "the potter's wheel turns", map[string]string{"the potter's wheel": "x"}, "the " + tag("potter's wheel") + " turns"},
		// The shipped case: 6411's literal "grate" text breaks "knotted / rope".
		{"never across a literal text's line end", "The knotted\nrope hangs.", map[string]string{"knotted rope": "x"}, "The knotted\nrope hangs."},
		{"never inside a kept command tag", `type <ansi fg="command">enter portal</ansi> by the portal`, map[string]string{"portal": "x"}, `type <ansi fg="command">enter portal</ansi> by the ` + tag("portal")},
		{"never inside a creature name", `<ansi fg="mobname">the gate guard</ansi> at the gate`, map[string]string{"gate": "x"}, `<ansi fg="mobname">the gate guard</ansi> at the ` + tag("gate")},
		{"nothing to find", "plain text", map[string]string{"cave": "x"}, "plain text"},
		// Skeptics A-009: a typographic quote or dash beside a word is
		// punctuation, not a letter (no shipped room text holds one today).
		{"curly quotes around a noun", "a ‘well’ here", map[string]string{"well": "x"}, "a ‘" + tag("well") + "’ here"},
		{"an em or en dash beside a noun", "the gate—and the cairn–beyond", map[string]string{"gate": "x", "cairn": "y"}, "the " + tag("gate") + "—and the " + tag("cairn") + "–beyond"},
	}
	for _, c := range cases {
		if got := HighlightNouns(c.text, c.nouns); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestHighlightItemNouns_LightsTheKeyAsWritten(t *testing.T) {
	// Character.FindItemNoun matches the typed word exactly, so only text
	// that is the key as written (case ignored) is lit.
	tag := func(s string) string { return `<ansi fg="noun">` + s + `</ansi>` }
	cases := []struct {
		text  string
		nouns map[string]string
		want  string
	}{
		{"Its Hood is up.", map[string]string{"hood": "x"}, "Its " + tag("Hood") + " is up."},
		{"Two hoods hang here.", map[string]string{"hood": "x"}, "Two hoods hang here."},
		{"Its hood is up.", map[string]string{"the hood": "x"}, "Its hood is up."},
		{"a chain-mail shirt", map[string]string{"chain-mail": "x"}, "a " + tag("chain-mail") + " shirt"},
		{"a chain mail shirt", map[string]string{"chain-mail": "x"}, "a chain mail shirt"},
	}
	for _, c := range cases {
		if got := HighlightItemNouns(c.text, c.nouns); got != c.want {
			t.Errorf("%q %v:\n got %q\nwant %q", c.text, c.nouns, got, c.want)
		}
	}
}

func TestRoomHighlightText_IsTheFinderOnTheRoomsNouns(t *testing.T) {
	r := &Room{Nouns: map[string]string{"the iron gate": "x"}}
	text := "The iron gate creaks beyond the gate."
	if got, want := r.HighlightText(text), HighlightNouns(text, r.Nouns); got != want {
		t.Fatalf("HighlightText = %q, want %q", got, want)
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

func TestKeptRoomTextTags_AreTheFindersSkipList(t *testing.T) {
	for _, fg := range KeptRoomTextTags {
		text := `<ansi fg="` + fg + `">gate</ansi> by the gate`
		if got := HighlightNouns(text, map[string]string{"gate": "x"}); got != `<ansi fg="`+fg+`">gate</ansi> by the <ansi fg="noun">gate</ansi>` {
			t.Errorf("kept tag %q: %q", fg, got)
		}
	}
	if IsKeptRoomTextTag(`itemname`) || !IsKeptRoomTextTag(`mobname`) {
		t.Error("IsKeptRoomTextTag disagrees with KeptRoomTextTags")
	}
}
```

- [ ] **Step 2: Run to see it fail**

Run: `go test ./internal/rooms/ -run 'TestHighlightNouns|TestHighlightItemNouns|TestRoomHighlightText|TestNounSpans|TestKeptRoomTextTags' -count=1`
Expected: FAIL, `undefined: HighlightNouns` (and the others).

- [ ] **Step 3: Write the finder**

The finder lights a noun only where the text spells its full name (owner 2026-12-07, "Full names only", after the skeptics BAR found a lit last word sending `look` to a carried item or a present player). There is no last-word fallback, no plural spelling, no skip list, no taker check and no matcher call at render time: a lit word is the noun's full name, which `look` reaches by Task 4 Steps 4c and 5. With no room-dependent rule left, a room's text and a bare noun map take the same path, so the deck, the guard and the report tools cannot disagree with what is lit.

```go
package rooms

import (
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// A noun key's leading "the", "a", "an" or "some" is dropped with
// items.NameWithoutArticle, the game's one article stripper: the key "the
// stalls" is found as "Stalls" (3n; no stripper of its own).

// KeptRoomTextTags are the hand colour tags room text keeps (owner
// 2026-12-07, "Keep creature names"): mobname, a creature, and command, a
// command to type. The finder never lights inside one, the label guard fails
// any other in room text, and the Task 11 conversion removes every other: one
// list for all three.
var KeptRoomTextTags = []string{`command`, `mobname`}

// IsKeptRoomTextTag reports whether a room text tag fg=name stays.
func IsKeptRoomTextTag(name string) bool {
	return slices.Contains(KeptRoomTextTags, name)
}

// NounSpan is one noun found in a text: bytes [Start, End) of the text, and
// the noun key that found it.
type NounSpan struct {
	Start, End int
	Key        string
}

// nounForm is the one spelling the finder looks for under a map entry: the
// entry's key without its leading article, in util.NounFold (lower case,
// hyphen as space, one space between words). noun is the key it lights (the
// entry's own key, or an alias's target); written is the entry's key as
// written, for exactOnly.
type nounForm struct {
	form    string
	noun    string
	written string
}

// keptTagText marks text inside a kept tag (KeptRoomTextTags) as blocked:
// a command to type and a creature's name are never lit as nouns.
var keptTagText = regexp.MustCompile(`(?s)<ansi\s+fg="(?:` + strings.Join(KeptRoomTextTags, `|`) + `)">.*?</ansi>`)

// foldForSearch is text lower-cased (ASCII only, so byte offsets hold) with
// each hyphen read as a space: util.NounFold's folding, byte for byte, except
// that a line break stays "\n". A form never holds "\n" (NounFold joins its
// words with single spaces), so no noun is lit across any line break in the
// text: a folded paragraph break or a literal (|) text's line end (owner
// 2026-12-08, "Pay it"). Apostrophes are kept (a dropped one would light
// "we'll" as "well"), so the finder is NounFold, not NounNameForm.
func foldForSearch(text string) string {
	b := []byte(text)
	for i, c := range b {
		switch {
		case c >= 'A' && c <= 'Z':
			b[i] = c + ('a' - 'A')
		case c == '-':
			b[i] = ' '
		}
	}
	return string(b)
}

// joinsWord reports whether r, the character beside a match, makes it part
// of a longer word: an ASCII letter or digit, a hyphen, or any non-ASCII
// character except the typographic quotes and dashes U+2018, U+2019, U+2013
// and U+2014, which are punctuation (skeptics A-009). A match must not touch
// one on either side.
func joinsWord(r rune) bool {
	switch r {
	case '‘', '’', '–', '—':
		return false
	}
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r >= utf8.RuneSelf
}

// findNounSpans places each noun of nouns in text where the text spells its
// full name: the key without a leading "the"/"a"/"an"/"some", case ignored, a
// hyphen or space between words matching each other, never across a line
// break in the text (foldForSearch), whole words only, never inside tag markup ("<...>") or a kept command/mobname
// tag. One span per noun, at the first free occurrence; longer names claim
// first, so "deep water" is not split by "water". An alias entry
// (":target") is found by its own words but claims and carries its target,
// so a noun is lit once however many names it has (an alias whose target is
// missing is skipped). With exactOnly (item nouns: Character.FindItemNoun
// matches the typed word exactly, and the typed word has lost any leading
// "the"), a span counts only when its text is the entry's key as written,
// case ignored; a key with a leading article never passes that, since a span
// never holds the article. The spans come back in text order.
func findNounSpans(text string, nouns map[string]string, exactOnly bool) []NounSpan {
	if len(nouns) == 0 || text == `` {
		return nil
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
		form := util.NounFold(items.NameWithoutArticle(strings.TrimSpace(key)))
		if form == `` {
			continue
		}
		forms = append(forms, nounForm{form: form, noun: noun, written: strings.TrimSpace(key)})
	}
	// Group the forms by the noun they light (a noun and its aliases); a
	// noun claims the earliest free occurrence of any of its forms, the
	// longer form at an equal start, so it is lit at its first mention
	// (BAR round 7: an alias found later must not beat the noun's own
	// earlier mention). Nouns claim in order of their longest form, longest
	// first, so "deep water" is placed before "water" can split it.
	byNoun := map[string][]nounForm{}
	for _, f := range forms {
		byNoun[f.noun] = append(byNoun[f.noun], f)
	}
	longest := func(n string) int {
		m := 0
		for _, f := range byNoun[n] {
			m = max(m, len(f.form))
		}
		return m
	}
	nounOrder := slices.Sorted(maps.Keys(byNoun))
	sort.SliceStable(nounOrder, func(a, b int) bool { return longest(nounOrder[a]) > longest(nounOrder[b]) })
	// firstFree is the first free whole-word occurrence of f, or -1.
	firstFree := func(f nounForm) int {
		for from := 0; from+len(f.form) <= len(low); {
			idx := strings.Index(low[from:], f.form)
			if idx < 0 {
				return -1
			}
			start, end := from+idx, from+idx+len(f.form)
			// whole words: a hyphen in the text joins too, so "lake" is not
			// lit inside "lake-wind" (owner, after BAR round 7); a hyphen
			// inside the match ("well-trough") is the key's own. The rune on
			// each side is decoded, so a curly quote or dash reads as
			// punctuation (joinsWord).
			before, _ := utf8.DecodeLastRuneInString(text[:start])
			after, _ := utf8.DecodeRuneInString(text[end:])
			free := (start == 0 || !joinsWord(before)) && (end == len(text) || !joinsWord(after))
			for j := start; free && j < end; j++ {
				free = !blocked[j]
			}
			if free && exactOnly {
				free = strings.EqualFold(text[start:end], f.written)
			}
			if free {
				return start
			}
			from = start + 1
		}
		return -1
	}
	spans := []NounSpan{}
	for _, noun := range nounOrder {
		bestStart, bestLen := -1, 0
		for _, f := range byNoun[noun] {
			s := firstFree(f)
			if s >= 0 && (bestStart < 0 || s < bestStart || s == bestStart && len(f.form) > bestLen) {
				bestStart, bestLen = s, len(f.form)
			}
		}
		if bestStart < 0 {
			continue
		}
		for j := bestStart; j < bestStart+bestLen; j++ {
			blocked[j] = true
		}
		spans = append(spans, NounSpan{Start: bestStart, End: bestStart + bestLen, Key: noun})
	}
	sort.Slice(spans, func(a, b int) bool { return spans[a].Start < spans[b].Start })
	return spans
}

// FindNounSpans places each noun of nouns in text where the text spells its
// full name (findNounSpans). It is the one answer to "where is this noun
// lit": the highlighter, the deck's reading order, the label guard and the
// report tools all read it (a room through Room.TextNounSpans).
func FindNounSpans(text string, nouns map[string]string) []NounSpan {
	return findNounSpans(text, nouns, false)
}

// highlightNounSpans is text with each span wrapped in the noun colour, as
// the text spells it.
func highlightNounSpans(text string, spans []NounSpan) string {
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

// HighlightNouns is text with each noun FindNounSpans places wrapped in the
// noun colour: each noun once, at its first mention. It is the game's one
// noun highlighter for room text (through Room.HighlightText).
func HighlightNouns(text string, nouns map[string]string) string {
	return highlightNounSpans(text, FindNounSpans(text, nouns))
}

// HighlightItemNouns is an item's text lit with its nouns, each only where
// the text is the key as written (findNounSpans' exactOnly).
func HighlightItemNouns(text string, nouns map[string]string) string {
	return highlightNounSpans(text, findNounSpans(text, nouns, true))
}

// The noun tag the highlighter writes and BalanceNounTags repairs.
const (
	nounTagOpen  = `<ansi fg="noun">`
	nounTagClose = `</ansi>`
)

// TextNounSpans are the spans HighlightText lights in room text (its
// description, a noun's text, an idle line).
func (r *Room) TextNounSpans(text string) []NounSpan {
	return FindNounSpans(text, r.Nouns)
}

// HighlightText is room text lit with the room's nouns.
func (r *Room) HighlightText(text string) string {
	return highlightNounSpans(text, r.TextNounSpans(text))
}
```

A noun whose full name is also an exit's, a container's or a creature's name is still lit (it is the noun's name), and the deck leaves it out (`Room.NounLeftOffDeck`, Task 6); Task 12 list 6 lists it for the zone review, as before.

A key's non-ASCII capital is lowered by `util.NounFold` (`strings.ToLower`) but not by `foldForSearch` (ASCII only, to keep byte offsets); such a noun stays unplaced, and the label guard's "not found" rule names it.

Keep the literal `fg="noun"` out of every comment in `noun_find.go` and in `internal/messaging/item_article.go` (Task 3 rewrites its doc comment): Task 5 pins `noun_find.go` at one such occurrence (the `nounTagOpen` constant) and `item_article.go` at one (Task 3's early-return check for `<ansi fg="noun"`).

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/rooms/ ./internal/util/ -run 'TestHighlightNouns|TestHighlightItemNouns|TestRoomHighlightText|TestNounSpans|TestKeptRoomTextTags|TestNounFoldAndNounNameForm' -count=1`
Expected: PASS. Then break one rule at a time (drop the boundary check; search the key with its article; drop the hyphen fold; fold "\n" to a space in `foldForSearch` again; order nouns shortest first; claim by the alias's own key; claim a noun's longest form instead of its earliest; drop the kept-tag block; drop the `exactOnly` text compare; drop the hyphen case from `joinsWord`; let `joinsWord` count the four typographic marks as letters; strip the article with a `the `/`a `/`an ` list of its own instead of `items.NameWithoutArticle`) and see the matching case fail each time; restore. Report the twelve. (BAR round 8 dropped a mutation that could not fail: an `exactOnly` article-key skip, since a span never holds the article.)

- [ ] **Step 5: Commit**

```bash
git add internal/util/nounnumber.go internal/util/nounnumber_test.go internal/rooms/noun_find.go internal/rooms/noun_find_test.go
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
- Modify: `internal/guards/one_word_wrapper_guard_test.go` (`oneWrapperAllowed["internal/rooms.wrapDescriptionParts"]`'s reason, 70-72, says it "highlights nouns"; reword it to what the function still does, keeping the entry, and add that `rooms.BalanceNounTags` goes with it when #1012 folds `SplitString` into `messaging.WrapAnsi`, which already reopens tags at a fold)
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
//
// It repairs util.SplitString's lines and measures no width (owner
// 2026-12-08: a second copy beside the wrapper, "that seems fine"). It goes
// with #1012, which folds SplitString into messaging.WrapAnsi; WrapAnsi
// closes and reopens open tags at a fold itself (wrap.go:53-57), and that
// fold awaits its own snapshot review (one_word_wrapper_guard_test.go:57-61).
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

Run: `go test ./internal/rooms/ ./internal/mapper/ ./internal/guards/ ./internal/narration/ ./internal/actions/ ./internal/usercommands/ ./modules/gmcp/ ./internal/questengine/ -count=1` (`actions` renders rooms in search and scan; the next two render rooms through `GetDetails` too: `sit_test.go`, `conversation_marker_test.go`, `gmcp.RoomMarker_test.go`, `gmcp.SecretExitFound_test.go`; `questengine`'s quest 28 test reads 6258's description), then the gated root run (Starting point), whose spine walk renders shipped rooms.
Expected: PASS. If a golden under `internal/guards/testdata` or the narration snapshot changes, regenerate it only after reading the diff: the only allowed changes are noun tags (more nouns lit, the article no longer lit, a split noun tagged on both lines). Anything else: stop and report.

- [ ] **Step 6: Commit**

```bash
git add internal/rooms/noun_find.go internal/rooms/noun_find_test.go internal/rooms/roomdetails.go internal/rooms/rooms.go internal/rooms/roomdetails_noun_highlight_test.go internal/rooms/rooms_test.go internal/rooms/roomdetails_wrap_width_test.go internal/guards/one_word_wrapper_guard_test.go internal/mapper/context.md internal/mapper/maptag_test.go internal/questengine/quest28_teaching_steps_test.go internal/rooms/context.md
# plus any golden Step 5 regenerated, by its path
git commit -F - <<'EOF'
feat(rooms): room text lights nouns through the finder before the wrap (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 3: Noun, item and idle text through the finder; "the the"

**Files:**
- Modify: `internal/usercommands/look.go` (396-398 item text; 465-478 noun text)
- Modify: `internal/messaging/item_article.go` (`itemNameAfterWord` 13 and `DropDoubledItemArticles` 21: the noun tag too)
- Test: `internal/messaging/item_article_test.go`
- Modify: `internal/actions/search.go:237` and `internal/actions/search_feature.go:70-78` (`Spot`): the two "the " + noun key lines with no noun tag after "the "
- Modify: `internal/hooks/NewRound_RoomIdle.go:27-43`
- Modify: `internal/guards/messaging_surface_guard_test.go:1384` (only if the narration audit reports look's noun event, below)
- Test: `internal/usercommands/look_noun_highlight_test.go` (create); `internal/actions/search_feature_test.go`; `internal/actions/search_test.go`; `internal/hooks/room_idle_ambient_test.go`

**"the the" in one place.** Every line that prints "the " before a noun key in a noun tag (`look.go:362`, `:459`, `:481`, `mobcommands/look.go:105`, `get.go:719`, `search.go:235`, `:675`, `:682`, `search_feature.go:193`) is sent through `user.SendText` or a room send, and so through `messaging.RenderForRecipient` (`pipeline.go:69`) → `Normalize` → `DropDoubledItemArticles` (`normalize.go:99`, never skipped). Widen that stage to the noun tag and none of those nine lines changes. Two lines do not pass that way and are fixed at the site: `search.go:237` (`is searching the %s`, no tag) and `SearchFeature.Spot()` (`"on the " + f.Name`, saved as the bauble's `BaubleSpot` and shown inside a noun tag as `(on the ...)` by `BaubleSpotSuffix`, and bare by `leftWhere`, so "the" never sits right before the tag). A room text the finder lights never starts a span with an article (the form drops it), so the widened stage leaves lit room text alone.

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

Add `users` and `rooms` imports. Beside it, each named so Step 2's filter runs it:

- `TestLook_AnItemsTextLightsItsNounsAsWritten`: an item spec with `Nouns: {"hood": ...}` whose description says "Hood": lit; a second item whose description holds only "hoods": nothing lit, since `FindItemNoun` matches exactly; follow `look_item_noun_test.go:36-45`'s fixture.
- `TestLook_ASneakingLookerSeesTheNounsLit`: the first test's room, the looker hidden (read how `look.go:52` decides `isSneaking`, `user.Character.IsHidden()`, and set that state, restoring it when t ends): the other noun is lit.
- `TestLook_TheRoomHearsOneArticle`: follow how the package's tests read what the room hears (grep `SendTextVisualHidingNames` in `internal/usercommands/*_test.go` for a capture), and assert "is examining the <ansi fg=\"noun\">market cross</ansi>." with no "the the".
- In `internal/messaging/item_article_test.go`, `TestDropDoubledItemArticles_ANounTagLosesItsOwnArticle`: `"You look at the <ansi fg=\"noun\">the market cross</ansi>:"` gives one "the"; `"is examining the <ansi fg=\"noun\">a cache</ansi>."` gives "the <ansi fg=\"noun\">cache"; `"Walk past the <ansi fg=\"noun\">stalls</ansi>."` is unchanged; a noun tag holding a name the item catalogue marks proper keeps its "the" (seed one with the file's existing proper-name fixture), while the same name in an item tag still loses it (the file seeds "Soren's Iron Pin" with `ProperName: true` at line 15).
- In `internal/actions/search_feature_test.go`, `TestSearchFeature_SpotNamesTheNounOnce`: `SearchFeature{Name: "the old well", Kind: FeatureNoun}.Spot()` is `"on the old well"`; a container `"lockbox"` is `"beside the lockbox"`.
- In `internal/actions/search_test.go`, `TestSearch_TheRoomHearsOneArticle`: a targeted search of a noun keyed "the old well" tells the room "is searching the old well." (read the file for how it captures the room line).
- In `room_idle_ambient_test.go`, `TestRoomIdle_LightsTheRoomsNouns`: a room with `Nouns: {"the notice board": "x"}` sending "Wind rattles the notice-board." delivers `<ansi fg="noun">notice-board</ansi>` and leaves the ambient key on the raw text (read the file for how it captures a send).

- [ ] **Step 2: Run to see them fail**: `go test ./internal/usercommands/ ./internal/hooks/ ./internal/messaging/ ./internal/actions/ -run 'TestLook_ANounsTextLightsOtherNounsAndNamesItOnce|TestLook_AnItemsTextLightsItsNounsAsWritten|TestLook_ASneakingLookerSeesTheNounsLit|TestLook_TheRoomHearsOneArticle|TestDropDoubledItemArticles_ANounTagLosesItsOwnArticle|TestSearchFeature_SpotNamesTheNounOnce|TestSearch_TheRoomHearsOneArticle|TestRoomIdle_LightsTheRoomsNouns' -count=1`. Each fails (the item test's plural half and the article-less cases may pass already: report which).

- [ ] **Step 3: Change the code**

`look.go:396-398`:

```go
		itemDesc := rooms.HighlightItemNouns(lookItem.LongDescriptionFor(user.UserId), lookItem.GetSpec().Nouns)
```

`internal/messaging/item_article.go`: the pattern takes the noun tag too, and the proper-name branch stays the item tags' own:

```go
// itemNameAfterWord matches "the", "this", "your", "their", "his", "her" or
// "its" directly before an item's or a noun's open tag, and the name text the
// tag opens, up to the next tag.
var itemNameAfterWord = regexp.MustCompile(`\b([Tt]he|[Tt]his|[Yy]our|[Tt]heir|[Hh]is|[Hh]er|[Ii]ts) (<ansi fg="(?:item(?:name)?(?:-[A-Za-z0-9_-]+)?|noun)">)([^<]+)`)
```

In `DropDoubledItemArticles`: the early return checks `<ansi fg="item` or `<ansi fg="noun"`; the proper-name `switch` runs only when `strings.HasPrefix(tag, `<ansi fg="item`)`; reword its doc comment to say a noun key's own article goes too ("You look at the the market cross", 3n), and that a noun key never takes the proper-name rule (it is not an item name). Write "the noun tag" in that comment, never the literal `fg="noun"`: Task 5 pins this file at the one in the early return.

`search.go:237` and `search_feature.go:77` (`Spot`'s `on the `): pass `items.NameWithoutArticle(feature.Name)` / `items.NameWithoutArticle(f.Name)` (`actions` imports `items` already); leave `beside the ` (a container) as it is.

`look.go:465-478`: the noun text is lit for every looker, sneaking or not (today it sits inside `if !isSneaking`, so a sneaking looker reads it unlit). Move the light above the `if !isSneaking` block, removing the dead `renderNouns` flag and keeping its history comment as one line:

```go
		// Nouns in a noun's own text are lit for every looker (3n; universal
		// since 2026-06-12), by the one finder.
		foundDesc = room.HighlightText(foundDesc)
```

(`TestLook_ASneakingLookerSeesTheNounsLit` pins it.)

**The narration audit.** Replacing the noun-text loop may change `TestNarrationSitesMatchViewpointAudit`'s fingerprint for look's noun event (BAR round 2's probe saw it report the `You look at the <ansi fg="noun">%s</ansi>:` line as unregistered and the `is examining the` entry, `messaging_surface_guard_test.go:1384`, as stale). If it does, re-key that registry entry as the guard's failure message names, keeping its verdict, flags and reason word for word; if it does not, leave the file alone and drop it from the commit. Never loosen the guard.

`NewRound_RoomIdle.go:39`:

```go
	// Idle text is room text: lit by the one finder with the nouns of the
	// room that shows it (a borrowed set included), so a lit word is one the
	// player can look at here (3n). The ambient key stays the authored text.
	sendVisualRoomText(room, messaging.CategoryRoomIdle, room.HighlightText(msg), plan.Exclude...)
```

Keep each comment above the changed lines, reworded to name the one finder.

- [ ] **Step 4: Run** the tests above and `go test ./internal/usercommands/ ./internal/hooks/ ./internal/mobcommands/ ./internal/actions/ ./internal/messaging/ ./internal/guards/ ./internal/narration/ ./internal/baubles/ ./internal/items/ -count=1` (the whole usercommands package: this task changes what get's and search's lines read as, which `search_quest_feature_test.go` pins; `messaging` holds every `Normalize` test). Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/usercommands/look.go internal/usercommands/look_noun_highlight_test.go internal/messaging/item_article.go internal/messaging/item_article_test.go internal/actions/search.go internal/actions/search_feature.go internal/actions/search_feature_test.go internal/actions/search_test.go internal/hooks/NewRound_RoomIdle.go internal/hooks/room_idle_ambient_test.go
# and internal/guards/messaging_surface_guard_test.go only if the audit needed the re-key
git commit -F - <<'EOF'
feat: noun, item and idle text light nouns through the finder; one article (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 4: One matcher that tries the whole name first; items and creatures matched in part give way

**Files:**
- Modify: `internal/rooms/rooms.go` (`findNounIn` 2686-2786; `FindHiddenNoun` 2604-2645 onto a shared `findHiddenNounIn`; new `HiddenNounKnownTo` beside `ContainerVisibleTo` 2582; new `NounNamedInFull` and `FindLookNoun` beside `FindNoun`)
- Modify: `internal/rooms/noun_find.go` (add `NameForm` and `NamedExactly`, the one named-in-full comparison)
- Modify: `internal/actions/look.go` (`ResolveLook`'s creature step, 127-140)
- Modify: `internal/actions/search_feature.go` (`FindSearchFeature` 113-151: its noun steps call `FindLookNoun`)
- Modify: `internal/usercommands/usercommands.go` (`featureNamedBy` 607-624)
- Modify: `internal/usercommands/look.go:372-373`, `444-453`, `629-640` (`floorItemNamedInFull` on `rooms.NamedExactly`)
- Test: `internal/usercommands/look_fixture_test.go` (the floor-item give-way)
- Test: `internal/rooms/noun_whole_phrase_test.go` (create; it holds the `NamedExactly` and `HiddenNounKnownTo` tests too); `internal/usercommands/look_noun_highlight_test.go`; `internal/actions/look_noun_give_way_test.go` (create); `internal/actions/search_feature_test.go`; `internal/usercommands/feature_named_by_test.go` (create)

- [ ] **Step 1a: The regression pins first, green before any new code** (BAR round 8: written beside the new tests, they could not run, since the package would not compile). Create `internal/rooms/noun_whole_phrase_test.go` holding only `TestFindNoun_AnExactHyphenKeyStillWins` (below), and add to `internal/usercommands/look_noun_highlight_test.go` the pet pin of Step 4c (`TestLook_ANounNamedInFullBeatsAPetMatchedInPart`, which calls only `Look`). Run `go test ./internal/rooms/ -run TestFindNoun_AnExactHyphenKeyStillWins -count=1` and `go test ./internal/usercommands/ -run TestLook_ANounNamedInFullBeatsAPetMatchedInPart -count=1`: both PASS today. If either fails, stop and report.

- [ ] **Step 1b: Write the failing tests** (into the same files)

```go
package rooms

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
)

func TestFindNoun_TheWholePhraseWinsOverAWord(t *testing.T) {
	r := &Room{Nouns: map[string]string{"hearth": "a", "hearth marks": "b", "market cross": "c", "market stalls": "d", "the old well": "e", "the potter's wheel": "f", "wheel": "g"}}
	for typed, want := range map[string]string{
		"hearth marks":   "hearth marks",
		"hearth":         "hearth",
		"market stalls":  "market stalls",
		"market cross":   "market cross",
		"old well":       "the old well", // the key with its article, typed without
		"hearth-marks":   "hearth marks",
		"potter's wheel": "the potter's wheel", // an apostrophe takes the same path
		"potters wheel":  "the potter's wheel", // and may be left out (util.NounNameForm)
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
	// A word that is one key's last word goes to that key first, whatever
	// the sort says: "oak" to "old oak", not "oak bark" (room 4171; BAR
	// round 7: no other case fails without the last-word pass).
	r = &Room{Nouns: map[string]string{"old oak": "a", "oak bark": "b"}}
	for range 30 {
		if got, _ := r.FindNoun("oak"); got != "old oak" {
			t.Fatalf("FindNoun(oak) = %q, want old oak", got)
		}
	}
}

func TestFindLookNoun_AFoundHiddenNounNamedInFullBeatsAWord(t *testing.T) {
	r := &Room{
		RoomId:      4161,
		Nouns:       map[string]string{"root tangle": "a"},
		HiddenNouns: map[string]HiddenNoun{"root-gap": {Description: "b"}, "root-cache": {Description: "c"}},
	}
	seer := &characters.Character{}
	seer.AddDiscovery(r.RoomId, "root-gap")
	for range 30 {
		if key, _, hidden := r.FindLookNoun(seer, "root-gap"); key != "root-gap" || !hidden {
			t.Fatalf("FindLookNoun(root-gap) = %q hidden=%v", key, hidden)
		}
	}
	if key, _, _ := r.FindLookNoun(&characters.Character{}, "root-gap"); key != "root tangle" {
		t.Errorf("before it is found, %q", key)
	}
	if key, _, _ := r.FindLookNoun(nil, "root-gap"); key != "root tangle" {
		t.Errorf("a nil char has found nothing, got %q", key)
	}
	// The fuzzy hidden match runs over the found keys only: the unfound
	// "root-cache" never takes a prefix the found "root-gap" answers.
	r.Nouns = nil
	if key, _, _ := r.FindLookNoun(seer, "root"); key != "root-gap" {
		t.Errorf("an unfound key shadowed a found one: %q", key)
	}
}

func TestHiddenNounKnownTo(t *testing.T) {
	r := &Room{RoomId: 7, HiddenNouns: map[string]HiddenNoun{"cache": {}}}
	seer := &characters.Character{}
	if r.HiddenNounKnownTo(seer, "cache") || r.HiddenNounKnownTo(nil, "cache") {
		t.Fatal("known before it is found")
	}
	seer.AddDiscovery(7, "cache")
	seer.AddDiscovery(7, "gone")
	if !r.HiddenNounKnownTo(seer, "cache") || r.HiddenNounKnownTo(seer, "gone") {
		t.Fatal("a found key, or a found key the room no longer has")
	}
}

func TestNamedExactly_TheOneFullNameComparison(t *testing.T) {
	for _, c := range []struct {
		name, typed string
		want        bool
	}{
		{"Neva the barmaid", "neva the barmaid", true},
		{"Neva the barmaid", "neva", false},
		{"Warden-Prime", "warden prime", true},
		{"The Threshold-Keeper", "threshold keeper", true},
		{"Healer's Root", "healers root", true},  // owner 2026-12-08: with or
		{"Healer's Root", "healer's root", true}, // without the apostrophe
		{"Training Dummy", "training dummy#2", true},
		{"Training Dummy", "2.training dummy", true},
		{"Training Dummy", "dummy", false},
		{"", "", false},
	} {
		if got := NamedExactly(c.name, c.typed); got != c.want {
			t.Errorf("NamedExactly(%q, %q) = %v", c.name, c.typed, got)
		}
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
		"elgars grave":  "Elgar's grave", // apostrophe left out
		"graves":        "graves",
		"grave":         "", // a word of "Elgar's grave": not "graves" by spelling
	} {
		key, _, _, ok := r.NounNamedInFull(nil, typed)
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
	// A regression pin, green before this task (Step 1a): the phrase is
	// tried as typed before it is hyphen-folded, and the new namedInFull
	// step must keep that (noun_hyphen_test.go's
	// TestFindNoun_ExactHyphenKeyWinsOverSpaceKey covers the old path).
	r := &Room{Nouns: map[string]string{"bench-vise": "a", "bench vise": "b"}}
	for range 30 {
		if got, _ := r.FindNoun("bench-vise"); got != "bench-vise" {
			t.Fatalf("FindNoun(bench-vise) = %q", got)
		}
	}
}
```

And in `internal/usercommands/look_noun_highlight_test.go` (Task 3's file), the own-item rule (owner 2026-12-07, "Noun in full wins"; and after BAR round 8, on item short names, "Noun wins": "only an item's full name counts as named exactly; a `NameSimple` or part match gives way to a room noun named in full"):

```go
// A room noun named in full beats a carried item matched by part of its
// name or by its short name; an item named by its full name still wins (3n).
func TestLook_ANounNamedInFullBeatsAnItemNotNamedInFull(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	for _, c := range []struct{ itemId int; name, word string }{
		{20001, "Chain Mail", "mail"},               // a word of the name (usercommands_test.go:292-301, no NameSimple)
		{10001, "Iron Sword", "sword"},              // the short name "Sword" (usercommands_test.go:280-291)
		{999951, "Hooded Lantern", "lantern"},       // the shipped lantern's short name, seeded below
	} {
		user, room := getTestUserAndRoom(t)
		carry(t, user, c.itemId) // see below
		old := room.Nouns
		room.Nouns = map[string]string{c.word: "Something of the room alone."}
		require.Contains(t, lookOutput(t, user, room, c.word), "Something of the room alone.", c.name)
		require.Contains(t, strings.ToLower(lookOutput(t, user, room, c.name)), strings.ToLower(c.name), c.name)
		room.Nouns = old
	}
}
```

The noun's description holds no word the finder would light (Task 3 lights the noun's own text), and the item check ignores case (look shows "Glass Sun Stone" for the name "glass sun stone"). Seed item 999951 with `items.SeedItemsForTest` as `look_item_noun_test.go:36-39` does: `Name: "Hooded Lantern", NameSimple: "lantern"` (the shipped `20097-hooded_lantern.yaml:2-3`), restored when t ends; if `seedAllRegistries` replaces the item seed, seed after it. Write `carry(t, user, itemId)`: put `items.New(itemId)` in the backpack and take it out when t ends (read how the package's tests give a user an item, e.g. `look_item_noun_test.go:43-45` for equipment). Before Step 5's look.go change all three fail: `FindItem` takes the word. (BAR round 6's note that Iron Sword's "Sword" should win is overruled by "Noun wins".)

Apostrophes, through look itself (owner 2026-12-08: "As long as both reach the name (both with and without the apostrophe)"), in the same file: `TestLook_ANounWithAnApostropheIsReachedWithOrWithoutIt`: a room noun "the potter's wheel"; `lookOutput` for "potter's wheel" and for "potters wheel" each holds the header ``You look at the <ansi fg="noun">potter's wheel</ansi>:``. `TestFindNoun_TheWholePhraseWinsOverAWord` pins the matcher and `TestNamedExactly_TheOneFullNameComparison` the item side ("Healer's Root" typed both ways); this pins the command.

Floor items (owner 2026-12-08, "Seems fine": only an item's full name typed exactly beats a room noun), in `internal/usercommands/look_fixture_test.go` beside `TestLookFullFixtureNameBeatsAFirstWordRoomNoun` (follow `seedArchRoom`, 49-58, for the room): `TestLookAFloorItemsShortNameGivesWayToANounNamedInFull`, the 6293 case: seed an item spec `Name: "A Clay Bottle of Lamp Oil", NameSimple: "lamp oil"` (as shipped item 40159, `40159-a_clay_bottle_of_lamp_oil.yaml:2-3`), put one on the floor with `room.AddItem(item, false)` (`rooms.go:1497`, removed when t ends) beside a noun "the lamp oil": `look lamp oil` and `look the lamp oil` show the noun; `look clay bottle of lamp oil` shows the bottle; with the noun removed, `look lamp oil` shows the bottle (`FindOnFloor`, `look.go:601`). Before Step 5 the first two show the bottle: `floorItemNamedInFull` takes `NameMatch`'s full flag, which counts the short name. `TestLookFullFixtureNameBeatsAFirstWordRoomNoun` ("arch lantern" is the Arch Lantern's full name) must stay green.

And the creature rule (owner 2026-12-07, "Same rule as items"), in `internal/actions/look_noun_give_way_test.go` (read `look_self_precedence_test.go` for how a room with a mob and a second player is set up): a mob named "Neva the barmaid" and a room noun "bar": `ResolveLook(actor, "bar")` does not resolve the mob (the noun is reached later); `ResolveLook(actor, "neva the barmaid")` and `ResolveLook(actor, "neva")` still resolve her (a name typed exactly, or no noun named in full). The same three cases with a second player named "Barnaby" against a noun "barn" (spec 1.1 and 2 name players too).

Search and the nudge follow look (BAR round 8: look, search and read disagreed in room 4161). In `internal/actions/search_feature_test.go`, `TestFindSearchFeature_FollowsLook`: a room with the noun "root tangle" and the hidden noun "root-gap": before the find, `FindSearchFeature(char, room, "root-gap")` is the noun "root tangle"; after `AddDiscovery`, it is the hidden noun "root-gap" (today it stays "root tangle": `FindNoun` answers first). In `internal/usercommands/feature_named_by_test.go`, `TestFeatureNamedBy_FollowsLook`: the same room, after the find, `featureNamedBy(user, room, "root-gap")` is "root-gap"; and a found hidden noun "loose stone" beside a visible "loose stone wall" gives "loose stone" (today `NounNamedBy` answers "loose stone wall" first).

- [ ] **Step 2: Run to see them fail** (the two pins of Step 1a stay green): `go test ./internal/rooms/ -run 'TestFindNoun_|TestFindLookNoun|TestNounNamedInFull|TestHiddenNounKnownTo|TestNamedExactly' -count=1` (fails to compile: `undefined: FindLookNoun` and the others), `go test ./internal/usercommands/ -run 'TestLook_ANounNamedInFullBeatsAnItemNotNamedInFull|TestLook_ANounWithAnApostropheIsReachedWithOrWithoutIt|TestLookAFloorItemsShortNameGivesWayToANounNamedInFull|TestFeatureNamedBy_FollowsLook' -count=1` (report if the apostrophe test already passes: `FindNoun`'s hyphen fold may reach the key today), `go test ./internal/actions/ -run 'TestResolveLook_|TestFindSearchFeature_FollowsLook' -count=1` (name the creature tests `TestResolveLook_ACreatureMatchedInPartGivesWay` and `TestResolveLook_APlayerMatchedInPartGivesWay`).

- [ ] **Step 3: One named-in-full step, inside the matcher.** Every caller (look, search, get, mob look, the parser, quest events through `NounNamedBy`) goes through `findNounIn`, so the step lives there and they all agree (BAR round 3 measured 7 typed forms where a look-only step would disagree with the quest event).

First the one comparison, in `noun_find.go` (BAR round 8, D M2: `namedInFull`, the creature check and the world test's creature rule each folded case, article and hyphen their own way):

```go
// NameForm is s as two names are compared when a player names a thing in
// full: a leading "the", "a", "an" or "some" dropped
// (items.NameWithoutArticle), then util.NounNameForm (lower case,
// apostrophes dropped, a hyphen read as a space, one space between words).
// namedInFull, NamedExactly, the deck's figure check and the world test's
// creature rule all compare in it (3n).
func NameForm(s string) string {
	return util.NounNameForm(items.NameWithoutArticle(strings.TrimSpace(s)))
}

// NamedExactly reports whether typed names name in full: typed less a "#N"
// or "N." instance mark (util.GetMatchNumber), both sides in NameForm. The
// one comparison for "a creature, player or carried item named exactly"
// (ResolveLook, look's own-item and floor-item steps, the touch deck and the
// world test).
func NamedExactly(name, typed string) bool {
	bare, _ := util.GetMatchNumber(typed)
	n := NameForm(name)
	return n != `` && n == NameForm(bare)
}
```

Then the matcher step, in `rooms.go`:

```go
// namedInFull is the key of nouns that phrase names by the key's own words:
// a key equal to phrase as typed (lower-cased) first, so an exact
// "bench-vise" beats "bench vise"; then a key whose NameForm is phrase's
// (article optional, case and apostrophes ignored, hyphen or space); then a
// singular or plural spelling of a key (util.NounsDifferOnlyByNumber on the
// two NameForms), but only when phrase's NameForm is not a word of another
// key's (so "grave" reaches "Elgar's grave" by its word, as quest 20 sends
// players, not "graves" by spelling). Spec 3n section 1.1; #403 owns the
// wider rule.
func namedInFull(nouns map[string]string, phrase string) (key string, ok bool)
```

- Strip enclosing quotes from phrase first (`util.SplitButRespectQuotes` keeps them as typed); every other comparison goes through `NameForm`, never a fold of its own.
- A key whose value is an alias (`":target"`) names its target, through `resolveNounName` only (a direct match or one alias level): an alias whose target is itself an alias, or missing, names nothing, so `rooms_test.go`'s circular pair (`"feet": ":hands"`, `"hands": ":feet"`, 2352-2353, expecting `FindNoun("hands")` to give "" at 2480-2491) keeps passing and nothing loops (BAR round 7).
- Iterate keys sorted (`slices.Sorted(maps.Keys(nouns))`), so ties resolve the same way every time.

In `findNounIn`: first `namedInFull` (any phrase, one word or more); then the existing word logic, with the word aliases built so a shared word goes first to a key whose last word it is ("oak" to "old oak", not "oak bark", room 4171: the old matcher's usual answer, BAR round 4), then to keys in sorted order and the two fallback loops (2750, 2768) ranged over sorted keys. Pull the repeated "direct match or single-level alias" block into `resolveNounName(roomNouns map[string]string, name string) (key, desc string, ok bool)` and use it everywhere it repeats.

- [ ] **Step 4: One resolver for a room noun or a found hidden noun**, beside `FindNoun` (BAR round 8, D M1: look, `actions.FindSearchFeature` and `usercommands.featureNamedBy` each wrote it, and disagreed on 4161 "root-gap"):

```go
// HiddenNounKnownTo reports whether char has found the room's hidden noun
// key: the room has it and char.HasDiscovery. A nil char has found none.
// The one statement of the rule, as ContainerVisibleTo is for containers:
// look, search, the nudge and the touch deck call it (3n).
func (r *Room) HiddenNounKnownTo(char *characters.Character, key string) bool

// NounNamedInFull is the room noun, or hidden noun char has found, that
// phrase names in full (namedInFull over the visible nouns, then over the
// found hidden keys). hidden reports a hidden noun. Owner 2026-12-07: a noun
// named in full beats an own item, creature or player not named in full
// ("Noun in full wins", "Same rule as items", "Noun wins") and, when found,
// a hidden noun named in full beats a word of a visible noun ("Both").
func (r *Room) NounNamedInFull(char *characters.Character, phrase string) (key, desc string, hidden, ok bool)

// FindLookNoun is what `look <phrase>` reaches among the room's nouns and
// the hidden nouns char has found: NounNamedInFull, then FindNoun, then the
// fuzzy hidden match over the found keys only (findHiddenNounIn). hidden
// reports a hidden noun. look, search (FindSearchFeature) and the touch
// deck's line check all resolve through it.
func (r *Room) FindLookNoun(char *characters.Character, phrase string) (key, desc string, hidden bool)
```

A hidden key resolves to its `Description`. Visible keys before hidden keys when both are named in full. Move `FindHiddenNoun`'s body (2606-2645: exact key, `util.FindMatchIn`, then the hyphen-folded `FindMatchIn`) into `findHiddenNounIn(keys []string, search string) string` over a sorted key list; `FindHiddenNoun` calls it with every key (its tests, `noun_hyphen_test.go` and `search_trigger_noun_guard_test.go`, keep passing) and `FindLookNoun` with the found keys only, so an unfound key never shadows a found one (today `look.go:447-448` fuzzy-matches every key, then checks the find).

`actions.FindSearchFeature` (`search_feature.go:119-134`): replace its `FindNoun` step and its found-hidden loop (`HasDiscovery` by hand at 126, then `bestMatch`) with one call, keeping the lead-word trim before it and the container step after it:

```go
	if key, desc, hidden := room.FindLookNoun(char, name); key != `` {
		kind := FeatureNoun
		if hidden {
			kind = FeatureHiddenNoun
		}
		return SearchFeature{Name: key, Kind: kind, Description: desc}, true
	}
```

`usercommands.featureNamedBy` (`usercommands.go:610-624`) stays strict (it answers an unknown verb's whole rest, so a sentence must name nothing):

```go
func featureNamedBy(user *users.UserRecord, room *rooms.Room, typed string) string {
	if key, _, _, ok := room.NounNamedInFull(user.Character, typed); ok {
		return key
	}
	return room.NounNamedBy(typed)
}
```

Its hand-written hidden loop (618-622) goes: a found hidden noun typed in full is what `NounNamedInFull` finds. Update its doc comment to name the order. `read` (`read.go:65`) follows it unchanged.

- [ ] **Step 4c: Creatures and players matched in part give way** (owner 2026-12-07, "Same rule as items"). In `ResolveLook` (`internal/actions/look.go:127-140`), after `ResolveTargetActor` finds a target: if `!rooms.NamedExactly(target.GetName(), lookAt)` (Step 3; it lives in rooms because `actions` imports `rooms`, so the rooms-side deck rule of Task 6 can call it too) and `room.NounNamedInFull(char, lookAt)` names a noun, drop the target and go on (the noun is reached later in look's chain). This sits in `ResolveLook`, so the mob look follows it too. Pets already follow the owner's "Same rule" (2026-12-07): both look commands read `PetUserId` only at their own pet step, after carried items and room nouns (`actions/look.go:61-64`, `usercommands/look.go:498`, `mobcommands/look.go:109`), so a noun named in full is reached first and no code change is needed (BAR round 8). The pin, `TestLook_ANounNamedInFullBeatsAPetMatchedInPart`, written and run green in Step 1a: a player's pet "Barnaby" and a noun "barn": `look barn` shows the noun; `look barnaby` shows the pet (read `usercommands/look.go:498-510` and the package's pet tests for how a pet is given).

- [ ] **Step 5: look.go uses them.** In `look.go:372-373`, after `FindItem`:

```go
	lookItem, lookDestination, foundItem := user.Character.FindItem(lookAt)
	// A room noun named in full beats an item not named by its full name
	// (owner 2026-12-07, "Noun in full wins"; after BAR round 8, "Noun
	// wins": a short name such as the Hooded Lantern's "lantern" gives way
	// too). "look stone" in a room with a stone shows the stone, not a
	// carried sunstone. An item named by its full name still wins.
	if foundItem && !rooms.NamedExactly(lookItem.Name(), lookAt) {
		if _, _, _, named := room.NounNamedInFull(user.Character, lookAt); named {
			foundItem = false
		}
	}
```

`Item.NameMatch`'s full match is not used here: it also counts `NameSimple()` and the adjective name (`items.go:638-651`), which "Noun wins" rules out.

`floorItemNamedInFull` (`look.go:629-640`, called at 436) takes the same comparison (owner 2026-12-08, "Seems fine"): keep its multi-word gate and its loop, and replace `room.Items[i].NameMatch(lookAt, false)`'s full flag with `rooms.NamedExactly(room.Items[i].Name(), lookAt)`; update its doc comment to say only the full name counts, so a short name ("lamp oil") falls through to the room nouns and, if none takes it, to `FindOnFloor` (601):

```go
	for i := range room.Items {
		if rooms.NamedExactly(room.Items[i].Name(), lookAt) {
			return room.Items[i], true
		}
	}
```

and at `look.go:444-453` replace `FindNoun` plus the hidden fallback (and its hand-written `HasDiscovery` at 448) with one call:

```go
	foundNoun, foundDesc, _ := room.FindLookNoun(user.Character, lookAt)
```

(`FindLookNoun` already returns a hidden noun's `Description`; nothing after this line needs the flag, and an unused variable does not compile. The old branch's `user != nil` check stays true by construction: command dispatch always supplies a live user, `look.go:802-805`, and `HiddenNounKnownTo` is nil-safe for the character.)

Read the current lines first and keep their behaviour for every case these tests do not change (the hidden branch's text, the quest events it raises).

- [ ] **Step 6: Run** `go test ./internal/rooms/ ./internal/usercommands/ ./internal/questengine/ ./internal/actions/ ./internal/mobcommands/ ./internal/parser/ ./internal/guards/ -count=1`, then the gated root run (Starting point: its spine walk and quest 28 smokes drive look and `ResolveLook`; without the variable they skip). Expected: PASS (quest noun triggers go through `FindNoun` and must keep passing). `NounNamedBy`'s own tests (`noun_named_by_test.go`, `noun_hyphen_test.go`) must pass unchanged; `TestQuest28_LookLessonIsAHighlightedNoun` must pass (the "guide" noun in 6258 is still there at this task; Task 13 moves the lesson to "hands"); search's tests (`search_feature_test.go`, `search_quest_feature_test.go`) must pass with search now resolving through `FindLookNoun`.

- [ ] **Step 7: Commit**

```bash
git add internal/rooms/rooms.go internal/rooms/noun_find.go internal/rooms/noun_whole_phrase_test.go internal/actions/look.go internal/actions/look_noun_give_way_test.go internal/actions/search_feature.go internal/actions/search_feature_test.go internal/usercommands/usercommands.go internal/usercommands/feature_named_by_test.go internal/usercommands/look.go internal/usercommands/look_noun_highlight_test.go internal/usercommands/look_fixture_test.go
git commit -F - <<'EOF'
fix(rooms): one matcher tries the whole name first; items and creatures not named in full give way (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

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
	"internal/messaging/item_article.go":             1,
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

Count the real tags per file after Task 3 (`grep -c 'fg="noun"\|fg=\\"noun' <file>`; `noun_find.go` writes it once, in `nounTagOpen`; `item_article.go` once, in Task 3's early return) and set each pin from that recount: the counts above are what the plan expects after Task 3 (on master `look.go` writes 5 and `roomdetails.go` and `rooms.go` one each, facts table), never a value to copy unseen; write the file already gofmt-aligned and check with `gofmt -l`.

- [ ] **Step 2: Run** `go test ./internal/guards/ -count=1` (the whole package: the tolerant-walk guard must still pass): PASS. **Seen red once:** add a `strings.Replace(x, n, "<ansi fg=\"noun\">"+n+"</ansi>", 1)` to `look.go`; the pin fails; remove it.

- [ ] **Step 3: Commit**

```bash
git add internal/guards/noun_highlight_guard_test.go
git commit -F - <<'EOF'
test(guards): room text has one noun highlighter (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 6: The room's labels and reading order; look's steps before the nouns in one place

**Files:**
- Modify: `internal/rooms/rooms.go` (a field beside `HiddenNouns` 122)
- Create: `internal/rooms/noun_order.go` (`NounReadingOrder`, `HiddenNounKeys`, `NounButtonText`, `TrimLookFiller`, `LookObjectBeforeNouns`, `NounShadowed`, `NounLeftOffDeck`, `SpawnedMobNames`)
- Modify: `internal/actions/look.go` (`ResolveLook` 147-165 calls `LookObjectBeforeNouns`; `lookNamesAnObject` 213-221 deleted; `LookResolution` gains `Object`)
- Modify: `internal/usercommands/look.go` (`trimLookFiller` 28-46 deleted, its call 55; the crate and container checks 254-261 read `res.Object`; the hidden list 806-819)
- Modify: `internal/usercommands/usercommands.go:395` (the trim moves to `rooms.TrimLookFiller`)
- Modify: `internal/mobcommands/look.go:25-35` (its own `at `/`the ` trim gives way to `rooms.TrimLookFiller`)
- Modify: `internal/actions/search.go` (`sortedHiddenNouns` 637-646 deleted; its callers 575 and 620 call `room.HiddenNounKeys()`)
- Move: the `trimLookFiller` table test from `internal/usercommands/look_in_container_test.go:32` to `internal/rooms/noun_order_test.go`
- Test: `internal/rooms/noun_order_test.go`; `internal/actions/search_feature_test.go` (search's trim agrees with look's, Step 4b)
- Modify: `internal/rooms/save_and_load.go` (`RoomFilePattern`, used at 612) and Test: `internal/rooms/save_and_load_test.go` (Step 5b)
- Modify: `internal/buttons/label.go` (`FitsAsWritten` beside `ShortLabel`, 38) and Test: `internal/buttons/label_test.go` (Step 5b)
- Create: `internal/devtools/nounworld.go` (`LoadNounWorldData`) and Test: `internal/devtools/nounworld_test.go` (Step 5b)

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

- [ ] **Step 2: Run to see them fail** (`go test ./internal/rooms/ -run 'NounReadingOrder|HiddenNounKeys|NounButtonText' -count=1`). Step 4b's tests are written with Step 4b and seen red there before its code.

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

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mobs"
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
// noun_labels entry, else the key without a leading "the", "a", "an" or
// "some" (items.NameWithoutArticle). The deck capitalises its first letter
// and shortens it to the cell (buttons.ShortLabel);
// internal/guards/noun_label_guard_test.go holds that every shipped room's
// text fits on its own breaks.
func (r *Room) NounButtonText(key string) string {
	if l, ok := r.NounLabels[key]; ok && l != `` {
		return l
	}
	return items.NameWithoutArticle(key)
}
```

- [ ] **Step 4b: One trim, and look's steps before the nouns in one method** (BAR round 8, D C1: the deck's check, the world test and look each ran this order by hand). All in `noun_order.go`.

One look trim (the unify rule; skeptics BAR A-006: an article stripper also drops "a "/"an ", which look never does, so a check built on it tests a different string from the one the button sends): move `trimLookFiller` (`usercommands/look.go:28-46`, a leading `at `/`inside `/`in `, then `the `) into `internal/rooms` as `TrimLookFiller`, unchanged, with its table test (`look_in_container_test.go:32` moves to `rooms`); its callers (`look.go:55`, `usercommands.go:395`) call `rooms.TrimLookFiller`, and the usercommands copy is deleted. The mob look's own trim (`mobcommands/look.go:25-35`: `at ` then `the `, case-sensitive) is deleted too and `rest = rooms.TrimLookFiller(rest)` takes its place, after the `secretly` strip (a mob then also drops "in "/"inside " and any case: owner 2026-12-08, "ok, sure", spec rulings list).

Then the method, written from `ResolveLook`'s own steps (`actions/look.go:147-165`: the object call 147-150, the exit by name and its direction-alias retry 152-160, the "none" return 161-164; `lookNamesAnObject` 213-221):

```go
// LookObjectKind is which of a room's own things `look <phrase>` reaches
// between the creatures and the room's nouns.
type LookObjectKind int

const (
	LookNoObject      LookObjectKind = iota // none: look goes on to items and nouns
	LookSealedCrateAt                       // the room's sealed crate (MatchesSealedCrate)
	LookContainerAt                         // a container char can see (FindVisibleContainerByName)
	LookExitAt                              // an exit char knows (FindKnownExitByName), by name or direction alias
)

// LookObject is what LookObjectBeforeNouns found.
type LookObject struct {
	Kind       LookObjectKind
	Name       string // the container's or exit's name
	ExitRoomId int    // LookExitAt
	LookAt     string // phrase, or the direction it aliased to when the exit was found that way
}

// LookObjectBeforeNouns is the one statement of look's steps between the
// creatures and the room's nouns: the sealed crate, then a container char
// can see, then an exit char knows, by name and then by its direction alias
// (keywords.TryDirectionAlias). ResolveLook (and so the player and mob
// looks), NounShadowed and the 3n world test all call it, so the deck leaves
// out exactly the nouns look would not reach (3n). A nil char sees no hidden
// container and knows no secret exit. The exit lookups call
// keywords.TryDirectionAlias, which needs the keyword table loaded.
func (r *Room) LookObjectBeforeNouns(char *characters.Character, phrase string) LookObject {
	if r.MatchesSealedCrate(strings.ToLower(phrase)) {
		return LookObject{Kind: LookSealedCrateAt, LookAt: phrase}
	}
	if name := r.FindVisibleContainerByName(char, phrase); name != `` {
		return LookObject{Kind: LookContainerAt, Name: name, LookAt: phrase}
	}
	if name, id := r.FindKnownExitByName(char, phrase); name != `` {
		return LookObject{Kind: LookExitAt, Name: name, ExitRoomId: id, LookAt: phrase}
	}
	if alias := keywords.TryDirectionAlias(phrase); alias != phrase {
		if name, id := r.FindKnownExitByName(char, alias); name != `` {
			return LookObject{Kind: LookExitAt, Name: name, ExitRoomId: id, LookAt: alias}
		}
	}
	return LookObject{LookAt: phrase}
}

// NounShadowed reports whether `look <key>` reaches one of the room's own
// things (LookObjectBeforeNouns) before the noun, for char, on the string
// the deck's line hands the chain (TrimLookFiller(key)). A hidden container
// or a secret exit the player has not found never shadows a noun, so a
// missing button never hints at one. A nil char knows no secret exit and
// has found no hidden container (room data alone: the world test and the
// label guard; a sealed crate is runtime state, so room data has none).
func (r *Room) NounShadowed(char *characters.Character, key string) bool {
	return r.LookObjectBeforeNouns(char, TrimLookFiller(key)).Kind != LookNoObject
}

// NounLeftOffDeck reports whether Look's long press leaves the noun key out
// for char: it is shadowed (NounShadowed), or one of figures, the creatures
// and players named here, is named exactly key (NamedExactly: owner
// 2026-12-07, a name typed exactly still wins, and the list already shows
// that figure). The one rule: the deck, the world test, the label guard and
// the Task 12 report all call it, the deck with the figures it sees by name,
// the data-only checks with SpawnedMobNames (owner 2026-12-07, "Leave the
// noun out").
func (r *Room) NounLeftOffDeck(char *characters.Character, key string, figures []string) bool {
	if r.NounShadowed(char, key) {
		return true
	}
	for _, f := range figures {
		if NamedExactly(f, key) {
			return true
		}
	}
	return false
}

// SpawnedMobNames is the name of each creature the room's spawninfo places:
// the entry's Name override when set, else its spec's name
// (mobs.GetMobSpec); an entry whose spec is not loaded is skipped. The
// data-only checks pass it to NounLeftOffDeck and the creature rule.
func (r *Room) SpawnedMobNames() []string
```

Then `ResolveLook` calls it in place of `lookNamesAnObject` and its own exit step (147-165), and hands a crate or container to the player look:

```go
	obj := room.LookObjectBeforeNouns(char, lookAt)
	switch obj.Kind {
	case rooms.LookSealedCrateAt, rooms.LookContainerAt:
		res.Kind, res.Object = LookOther, obj
		return res
	case rooms.LookNoObject:
		res.Kind = LookOther
		return res
	}
	res.LookAt, res.ExitName, res.ExitRoomId = obj.LookAt, obj.Name, obj.ExitRoomId
```

with a field on `LookResolution`: `Object rooms.LookObject // LookOther: the crate or container look reached (rooms.LookObjectBeforeNouns); Kind LookNoObject otherwise`. Delete `lookNamesAnObject`; drop the `keywords` and `strings` imports from `actions/look.go` if nothing else there uses them. The player look's re-checks at `usercommands/look.go:254` and `261` read `res.Object` instead (`res.Object.Kind == rooms.LookSealedCrateAt` for the crate text; `res.Object.Name` when `Kind == rooms.LookContainerAt` for `containerName`), so the order is computed once. The mob look reads nothing of `Object` (it never looked at crates or containers). `TestEveryPlainExitLookupIsRegistered` still passes: `ResolveLook` keeps its two `GetExitInfo` reads (`exit_lookup_guard_test.go:89`) and `FindKnownExitByName` is the known lookup.

Tests, in `noun_order_test.go`, each starting with `t.Cleanup(keywords.SeedKeywordsForTest(keywords.Aliases{DirectionAliases: ...}))` as `known_exits_test.go:23` does (`findExitByName` calls `keywords.TryDirectionAlias`, `rooms.go:2859`, which dereferences a nil table when keywords are not loaded; BAR round 4: the guard panicked in 1,173 rooms without it). `FindKnownExitByName(nil, ...)` is already nil-safe (`Character.KnowsSecretExit` returns false on a nil receiver, `character.go:684-686`).
- `LookObjectBeforeNouns`: a crate (`r.AttachSealedCrate(sealedcrate.New(r.RoomId, 1))`, in memory: crates are gitignored runtime state, `.gitignore:31`) answers "crate" before a container "crate"; a visible container before an exit of the same name; a direction alias "n" reaches the exit "north" with `LookAt` "north"; nothing gives `LookNoObject` with `LookAt` the phrase.
- `NounShadowed`: a noun "the lockbox" beside a visible container "lockbox" is shadowed; beside a hidden one not yet found, it is not; a noun "north" beside a secret exit "north" is not shadowed for nil or for a char that has not found it, and is for one that has; a noun "crate" beside an in-memory sealed crate is shadowed (BAR round 8: this pin replaces the world test's read of the gitignored crate files); a noun "a lockbox" beside a container "lockbox": record what the chain does with "a lockbox" (`TrimLookFiller` keeps the "a").
- `NounLeftOffDeck`: a noun "heron" with figures `{"Heron"}` is left out; with `{"Neva the barmaid"}` a noun "bar" is not; with `{"a figure"}` a noun "figure" is (the caller passes names seen in full only, Task 7).
- `SpawnedMobNames`: with `mobs.SeedMobsForTest` (`mobs/test_helpers.go:26`), an entry with a `Name` override gives the override; one without gives the spec's name; an unknown `MobId` gives nothing.
- The moved `TrimLookFiller` table, plus a case each for what the mob look's old trim did ("at the gate" gives "gate").
- In `internal/actions/search_feature_test.go`, `TestFindSearchFeature_LeadWordsAgreeWithLook` (skeptics A-013; search keeps its wider trim, decisions table): a room with the nouns "strongbox" and "inn keeper"; for each input of the moved `TrimLookFiller` table except `in` (search drops it whole and refuses the empty name, `search_feature.go:114-117`), plus "a strongbox", require `room.FindLookNoun(nil, normalizeFeatureName(x))` to return the same key as `room.FindLookNoun(nil, rooms.TrimLookFiller(x))`. Seen red once: drop the `NameForm` article strip from `namedInFull` and see "a strongbox" disagree; restore.

Add to `noun_order_test.go`'s imports what these use (`characters`, `keywords`, `mobs`, `sealedcrate`; `rooms` already imports all four, so no cycle).

- [ ] **Step 5: One sorted hidden list, one found check.** `look.go:806-819` builds the same sorted hidden key list by hand and checks `HasDiscovery` per key; replace them with `room.HiddenNounKeys()` and `room.HiddenNounKnownTo(user.Character, key)`. `actions.sortedHiddenNouns` (`search.go:637-646`) is the same list: delete it and call `room.HiddenNounKeys()` at 575 and 620; drop `search.go`'s `sort` import if nothing else uses it. (Search's own `HasDiscovery` checks at 581 and 622 ask "already found, so do not roll again", on keys it already holds; they stay.)

- [ ] **Step 5b: What the world checks and the tools share, outside test files** (skeptics A-002: Task 9's guard helpers, Task 10's fit check and Task 11's own file regexp were three homes the tools could not import). Each with its test written first and seen red:
  - `internal/rooms/save_and_load.go`: `const RoomFilePattern = "[0-9]*.yaml"` beside `loadAllRoomZones`, doc comment "the room files boot loads (a numbered file; `shadow_realm/-1.yaml` does not match and is never loaded)"; the loader at 612 uses it. Test in `save_and_load_test.go`, `TestRoomFilePattern_IsBootsPattern`: `filepath.Match(RoomFilePattern, n)` is true for "6258.yaml" and false for "-1.yaml" and "zone-config.yaml".
  - `internal/buttons/label.go`, beside `ShortLabel`: `FitsAsWritten(text string, cellChars int) bool`, the body Task 10 used to hold (`ShortLabel(text, cellChars)` cuts nothing, and its line break falls where the text has a space or straight after a written hyphen), its doc comment naming the 3n label guard and the Task 12 report as its callers. Test in `label_test.go`, `TestFitsAsWritten`: at 6, "Ban- ners", "Market cross", "Root-gap" and "Gate" fit; "ban-ners" does not (`ShortLabel` gives "ban-n-\ners", facts table); a text cut with an ellipsis does not.
  - `internal/devtools/nounworld.go` (`devtools` is the world-authoring package, already imported by the guards, and nothing it would import imports it back: facts table): `LoadNounWorldData(dataFiles string) (restore func(), err error)` loads what the world checks call into from the world at `dataFiles`: `mudlog.SetupLogger(nil, "LOW", "", false)` (the loaders log), the keyword table (`keywords.SeedKeywordsForTest()` for the restore, then `keywords.LoadAliases()`, its panic recovered into err: `findExitByName` calls `keywords.TryDirectionAlias`, which panics on an unloaded table, BAR round 4), the item specs (`items.SeedItemsForTest(nil)`, then `items.LoadDataFilesE()`) and the mob specs alone (`fileloader.LoadAllFlatFiles[int, *mobs.Mob](dataFiles + "/mobs")` into `mobs.SeedMobsForTest(templates, map[int]*mobs.Mob{})`, as `coulee_npc_light_guard_test.go:92-98` does: `mobs.LoadDataFiles` also builds relationships, facts and conversations). It returns an error, loading nothing, when `configs.GetFilePathsConfig().DataFiles` is not `dataFiles` (the item and keyword loaders read the config, so the caller sets it first). `restore` runs the three seeds' restores in reverse; on an error part way it runs those already taken. Before writing it, read `coulee_npc_light_guard_test.go:62-98` and `rank_feature_hidden_test.go:18-25`, and read `rooms.loadAllRoomZones` (`save_and_load.go:581-681`) for what boot loads before rooms: if a room's `Validate` needs more, load it here and say so in the report. Test in `nounworld_test.go`, `TestLoadNounWorldData_LoadsAndRestores`: point the config at `../../_datafiles/world/dogmud` with `configs.SetConfigForTest`; seed a one-item map and a one-mob map; call it; require the direction alias "n" to give "north", Hooded Lantern (20097) to be an item spec and Dewey (9491) a mob spec; call `restore` and require the seeded item and mob back; a call with a `dataFiles` the config does not name returns an error. Time one call (BAR round 5 measured about 4 s for the mob load).
  The callers come later: Task 9's guard wrapper, Task 10's guard, Tasks 11 and 12's tools. Each tool sets the world as `cmd/dialoguecheck/main.go` does (`configs.ReloadConfig`, then `setDataFiles`' `configs.AddOverlayOverrides(map[string]any{"FilePaths.DataFiles": dir})`, 83-94 and 130-134) and then calls `devtools.LoadNounWorldData(dir)`.

- [ ] **Step 6: Run** the tests and `go test ./internal/rooms/ ./internal/usercommands/ ./internal/actions/ ./internal/mobcommands/ ./internal/guards/ ./internal/buttons/ ./internal/devtools/ -count=1` (the trim moved; `ResolveLook` changed; the exit-lookup guard), then the gated root run (Starting point): PASS. `go vet ./internal/rooms/ ./internal/usercommands/ ./internal/actions/ ./internal/mobcommands/ ./internal/buttons/ ./internal/devtools/` clean.

- [ ] **Step 7: Commit**

```bash
git add internal/rooms/rooms.go internal/rooms/noun_order.go internal/rooms/noun_order_test.go internal/rooms/save_and_load.go internal/rooms/save_and_load_test.go internal/buttons/label.go internal/buttons/label_test.go internal/devtools/nounworld.go internal/devtools/nounworld_test.go internal/actions/look.go internal/actions/search.go internal/actions/search_feature_test.go internal/usercommands/look.go internal/usercommands/look_in_container_test.go internal/usercommands/usercommands.go internal/mobcommands/look.go
git commit -F - <<'EOF'
feat(rooms): noun labels and reading order; look's steps before the nouns in one place (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 7: Nouns in Look's long press

**Files:**
- Modify: `internal/usercommands/touch_targets.go` (`candidate` 115, the `holdsCheck` consts and `holds()`, `eachCandidate`'s `tkLookable` case 787, `targetItem` 955, `tkLookable`'s comment 67; a `hasNoun` builder beside `wornHolds`)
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

// Owner 2026-12-08, "seems good": "the" before a bare key, never before a
// key with its own article or a capitalised key. A possessive common noun
// takes "the" (owner 2026-12-08, "yes, drop that rule for the possessive";
// Task 5b). The aria names a noun by rooms.NounWithThe, the one "the" rule
// look's and search's lines use (owner 2026-12-08, "yes"; Task 3b).
func TestNouns_AriaAddsTheOnlyToABareKey(t *testing.T) {
	for key, want := range map[string]string{
		"loose stone":      "the loose stone",
		"a cache":          "a cache",
		"Elgar's grave":    "Elgar's grave",
		"the market cross": "the market cross",
		"Blooming":         "Blooming",
		"cooper's yard":    "the cooper's yard",
	} {
		require.Equal(t, want, rooms.NounWithThe(key), key)
	}
	user, room := nounRoom(t)
	user.Character.AddDiscovery(room.RoomId, "loose stone")
	for _, it := range lookItems(t, user, room) {
		if it.Line == "look loose stone" {
			require.Equal(t, "Look at the loose stone", it.Aria)
			return
		}
	}
	t.Fatal("the found hidden noun is not listed")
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

- [ ] **Step 2: Run to see them fail**: `go test ./internal/usercommands/ -run TestNouns_ -count=1`. Three pass already, because today Look lists no noun at all: `TestNouns_NoneWhenBlind`, `TestNouns_NoneInPitchDark` and `TestNouns_ANounNamedLikeAContainerIsLeftOut`. Give each a positive control in the same test (the same room, lit and sighted, or with no container, lists the noun), so it fails now on the control; after Step 3, remove the `SightNone` check and then the `NounLeftOffDeck` call in turn and see each go red; restore.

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
// the noun, or the hidden noun and the player has found it
// (Room.HiddenNounKnownTo), so a press after a room change or a noun's
// removal is stale.
func hasNoun(key string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		if _, ok := ctx.Room.Nouns[key]; ok {
			return true
		}
		return ctx.Room.HiddenNounKnownTo(ctx.User.Character, key)
	}
}
```

In `eachCandidate`'s `tkLookable` case, after the things loop:

```go
		// Then the room's nouns in reading order and the hidden nouns this
		// player has found (3n), as typed look reaches them (FindLookNoun):
		// none when look refuses (blind, pitch dark), and none Look's list
		// leaves out (Room.NounLeftOffDeck, the one rule). The label is the
		// button text, first letter capitalised as containers' are.
		if s.seen().Sight == messaging.SightNone {
			return
		}
		figures := s.namedFigures()
		for _, key := range s.room.NounReadingOrder() {
			if s.room.NounLeftOffDeck(s.user.Character, key, figures) {
				continue
			}
			if !yield(nounCandidate(s.room, key)) {
				return
			}
		}
		for _, key := range s.room.HiddenNounKeys() {
			if !s.room.HiddenNounKnownTo(s.user.Character, key) || s.room.NounLeftOffDeck(s.user.Character, key, figures) {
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
	// What a screen reader hears after "Look at" (owner 2026-12-08, "seems
	// good"): rooms.NounWithThe, the one "the" rule look's and search's lines
	// use (owner 2026-12-08, "yes"; Task 3b). "the loose stone", "a cache",
	// "Elgar's grave", "the market cross".
	return candidate{ref: key, name: messaging.CapitalizeStart(room.NounButtonText(key)), ariaName: rooms.NounWithThe(key), noun: true, check: holdsNoun}
}

// namedFigures is the name of each creature and player this player sees here
// in full, for Room.NounLeftOffDeck: a name typed exactly still wins (owner
// 2026-12-07), and the list already shows that figure (a wandering
// creature, or a player whose name is a noun). A shape is left out: it reads
// "a figure" (messaging.UnseenNoun), which would match a noun "figure".
func (s *interactScan) namedFigures() []string {
	var out []string
	for _, th := range s.seen().Things {
		if (th.Kind == actions.VisibleCreature || th.Kind == actions.VisiblePlayer) && th.Sight == messaging.SightFull {
			out = append(out, th.Name)
		}
	}
	return out
}
```

(`interactScan` is the selector's state, `touch_interact.go:104`; `seen()` is `touch_targets.go:450`; `actions.VisibleThing` has `Kind`, `Name` and `Sight`, `visible_here.go:32-46`. A shape's `Name` is `messaging.UnseenNoun(sight)`, `internal/messaging/hidenames.go:42` (its text `figureNoun`, "a figure", at :36), set at `internal/actions/visible_here.go:125`.) The comparison is `rooms.NamedExactly` (Task 4 Step 3), inside `Room.NounLeftOffDeck` (Task 6 Step 4b); the deck writes none of its own.

In `targetItem`'s key switch, before `default`:

```go
	case t.noun:
		key = `noun:` + t.ref
```

Update `tkLookable`'s comment ("...; then the room's nouns in reading order and found hidden nouns (3n), none when look refuses") and `lookItem`'s (its mark now shows in nearly every room; for a screen reader its tap opens the list, "Look at the room" first, D30, owner 2026-12-07 "accept it").

Add a test beside `TestNouns_ANounNamedLikeAContainerIsLeftOut`: a mob in the room named exactly like a noun ("Heron" against "heron") leaves the noun out, and so does a second player named "Well" against a noun "well"; a mob whose name only contains the noun's word ("Neva the barmaid" against "bar") does not; a mob seen only as a shape ("a figure") against a noun "figure" does not.

- [ ] **Step 4: Run** `go test ./internal/usercommands/ -run 'TestNouns_|TestTargets_FaceCounts' -count=1`, `go test ./internal/guards/ -count=1` (the exit-lookup guard), `go test ./modules/gmcp/ -count=1` (the deck's round build and its cost guards read the selector) and the gated root run (Starting point: the spine walk presses deck lines; without the variable it skips): PASS.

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
- `requireResolves` (593), `look` case: before the fallback `require.Equal(t, l.ref, resolveHere(...))`, when `l.key` starts `noun:`, require `key, _, _ := room.FindLookNoun(user.Character, rooms.TrimLookFiller(rest))` to equal the key after `noun:`, and that nothing `look` checks first takes the line: run `Look(rest, ...)` and require its output to hold the header `You look at the <ansi fg="noun">` + `items.NameWithoutArticle(key)` + `</ansi>:` (Task 3's normalise stage drops the key's own article) (not the description: the noun's own text is lit now, BAR round 3). Today a noun line has no `Ref`, so the plain check passes whatever happens (BAR round 2).

- [ ] **Step 6: Regenerate the golden and read the diff**

Run: `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`, then read `git diff internal/usercommands/testdata/`. Allowed changes: in scenes whose room has nouns, Interact's level shows Look with its long-press mark and Look's level gains the noun items; the new scene. Any other change: stop and report.

- [ ] **Step 7: Run and shuffle the touch tests**: `go test ./internal/usercommands/ -run 'Touch|Targets|Nouns|Interact' -count=1`, then the same with `-shuffle=on`; `go test ./internal/guards/ ./modules/gmcp/ -count=1`; and the gated root run. PASS.

- [ ] **Step 8: Commit**

```bash
git add internal/usercommands/touch_targets.go internal/usercommands/touch_interact.go internal/usercommands/touch_nouns_test.go internal/usercommands/touch_interact_guard_test.go internal/usercommands/touch_targets_guard_test.go internal/usercommands/testdata/touch_deck_golden.txt
git commit -F - <<'EOF'
feat(touch): room nouns in Look's long press (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 8: Measure the cost (spec N2)

**Files:**
- Create: `internal/usercommands/touch_nouns_cost_test.go`

- [ ] **Step 1: Write a measurement test** that logs (never fails on) the allocations and bytes of: `rooms.GetDetails` for a viewer in an eleven-noun room (the eleven nouns below, a description naming each), and `interactProvider{}.Level` for `[]string{}` (Interact's level, whose Look row reads the list) and `[]string{"look"}` in that room with a found hidden noun, each against the same room with no nouns:

```go
var elevenNouns = []string{"the stalls", "the market cross", "the well trough", "the banners", "the dais", "the carvings", "the hearth", "the sacks", "the vines", "the slope", "the tracks"}
```

Also the idle line, the one caller on the round path (an idle line fires at `RoomIdleChancePct`, 3% a round per occupied room): `room.HighlightText` on a 120-character idle line in the eleven-noun room against the raw line. Use `testing.AllocsPerRun(100, ...)` and `testing.Benchmark` for bytes; `t.Logf` each pair and the difference.

- [ ] **Step 2: Run** with `-v`, record the numbers in the task report and, at Task 16, in the PR body. The per-round cost guards must still pass unchanged, all three, as CI runs them (`.github/actions/codegen-and-test/action.yml`):
  1. `go test ./modules/gmcp/ -run '^TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck$' -count=1` (`gmcp.ButtonsCost_test.go:433`; CI runs it in the `-race` step, 116);
  2. `go test ./modules/gmcp/ -run '^TestButtonsWatch_TheRoundBuildGrowsNoFasterPerCreature$' -count=1` (518);
  3. `go test ./modules/gmcp/ -run '^TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck$' -count=1` (544); CI runs 2 and 3 without `-race` in its "Buttons cost timing" step (88-90).
  Then `go test ./modules/gmcp/ ./internal/usercommands/ -count=1`.

- [ ] **Step 3: Commit**

```bash
git add internal/usercommands/touch_nouns_cost_test.go
git commit -F - <<'EOF'
test(touch): measure the noun list's cost (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 9: Every noun button's line reaches its noun (spec N1)

**Files:**
- Create: `internal/guards/noun_zones_test.go` (shared by this test and Task 10's guard)
- Create: `internal/guards/noun_lines_world_test.go`
- Create: `internal/guards/testdata/noun_pending_zones.txt` (the one pending-zone list)

The world test lives in `internal/guards`, not `internal/usercommands`: the guards `TestMain` makes the repo root the working directory (`testmain_test.go:73-90`), so the real loaders work, and loading the real world there overwrites no seeded registry another package's tests rely on (BAR round 4). It needs only exported calls, every one the game's own: `rooms.TrimLookFiller` (what `look <key>` hands the chain), `Room.FindLookNoun`, `Room.LookObjectBeforeNouns`, `Room.NounLeftOffDeck`, `Room.SpawnedMobNames`, `rooms.NamedExactly`, `rooms.NameForm`.

- [ ] **Step 0: The shared helpers and the pending list.** Create `internal/guards/testdata/noun_pending_zones.txt`: one zone folder name per line, sorted, `#` comments allowed, holding every zone folder under `_datafiles/world/dogmud/rooms` (Task 10 Step 2 prunes the ones already clean). Only the controller edits it. Then `noun_zones_test.go`:

```go
package guards

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/devtools"
	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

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

// nounRoomFiles loads zone's rooms with boot's own loader
// (fileloader.LoadAllFlatFiles over the zone folder, rooms.RoomFilePattern: it
// parses, checks Filepath, runs Validate and refuses a duplicate id), sorted
// by id, and counts the files on disk that match the same pattern by a walk
// of its own (util.WalkDirTolerant), so a file the loader skipped shows as a
// difference, never as a hard-coded total gone stale. A room loaded so has
// no sealed crate: crates are gitignored runtime state (.gitignore:31),
// attached at boot only, and Task 6 pins the crate case in memory.
func nounRoomFiles(t *testing.T, zone string) (rs []*rooms.Room, onDisk int) {
	t.Helper()
	dir := filepath.Join(configs.GetFilePathsConfig().DataFiles.String(), `rooms`, zone)
	loaded, err := fileloader.LoadAllFlatFiles[int, *rooms.Room](dir, rooms.RoomFilePattern)
	if err != nil {
		t.Fatalf("loading %s: %v", dir, err)
	}
	for _, id := range slices.Sorted(maps.Keys(loaded)) {
		rs = append(rs, loaded[id])
	}
	err = util.WalkDirTolerant(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			if ok, _ := filepath.Match(rooms.RoomFilePattern, d.Name()); ok {
				onDisk++
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("counting %s: %v", dir, err)
	}
	return rs, onDisk
}

// loadNounWorldData loads, for this test only, what the world checks call
// into, from the shipped dogmud world, through devtools.LoadNounWorldData
// (keywords, item specs, mob specs: the loader Tasks 11 and 12's tools call
// too). The guards' default DataFiles is _datafiles/world/default, whose own
// mobs and keywords.yaml load without error and would test the wrong world
// (BAR round 5): pin the dogmud world, as rank_feature_hidden_test.go:21-25
// does. Its cleanups put everything back when the test ends (the restore
// first, then the config), so no later test inherits it and none runs
// without it.
func loadNounWorldData(t *testing.T) {
	t.Helper()
	cfg := configs.GetConfig() // SetConfigForTest registers its own restore
	cfg.FilePaths.DataFiles = configs.ConfigString(dogmudDataFilesRoot)
	configs.SetConfigForTest(t, cfg)
	restore, err := devtools.LoadNounWorldData(dogmudDataFilesRoot)
	if err != nil {
		t.Fatalf("loading the noun world data: %v", err)
	}
	t.Cleanup(restore)
}
```

Fill the body left without one (`nounZonesToCheck`; list the zone folders with `os.ReadDir` of `<DataFiles>/rooms`, folders only, sorted). Every caller of `nounRoomFiles` calls `loadNounWorldData` first (it pins `DataFiles` to the dogmud world). The loading itself, and what to read before writing it, is Task 6 Step 5b's; the wrapper holds only the `SetConfigForTest` pin. Three tests call it (about 4 s each for the mob load, BAR round 5).

`TestNounPendingZones_NoneIsClean` is written in Task 10, once both checks exist: with the line check alone almost every zone is line-clean, so it would fail at this task's commit (BAR round 5).

- [ ] **Step 1: Read `look`'s chain in order** (`internal/usercommands/look.go:63-451`, `internal/actions/look.go` `ResolveLook`) and write down each stage before room nouns, with what decides it from room data and the one call the test makes for it: creatures named exactly (after Task 4 a creature not named in full gives way; a creature named exactly makes the deck leave the noun out: `Room.NounLeftOffDeck(nil, key, room.SpawnedMobNames())`); the crate, containers and exits (`Room.LookObjectBeforeNouns(nil, lookAt)`, the very method `ResolveLook` runs, Task 6; the deck leaves those out through the same `NounLeftOffDeck`); the direction alias refusal (`keywords.TryDirectionAlias(lookAt) != lookAt`, `look.go:350`, the call look makes); the nouns of worn and carried items (`FindItemNoun`, `look.go:360`, exact: they depend on what a player wears or carries, and any player may carry any item, so Step 2 fails a room noun or hidden noun key whose `NameForm` equals any item spec's noun key, skeptics A-011); a floor item named in full (436; the room's `items:` and spawned items, via `rooms.NamedExactly(item.Name(), lookAt)` in more than one word, the call `floorItemNamedInFull` makes after Task 4; a short name gives way, owner 2026-12-08, "Seems fine"). Own and floor items: a noun or hidden noun key whose `NameForm` equals any item spec's full name (`Name`) fails (owner 2026-12-08, "renamed them": a carried item named exactly wins, so such a noun's button would show the item; Step 2's item-name check). Today 10 do by the 2026-12-08 recount (`rooms.NamedExactly` on `TrimLookFiller(key)`, facts table: 5603 cut flowers, 5521 spent wax wrapper, 4114 and 4178 lake mint, 4178 cattail down, 4148, 4164 and 4179 watercress, 4166 blood moss, 4171 oak bark; BAR round 3 counted 9 on another basis); Task 13 renames all 10, and their zones stay pending until it does. Count separately, as information, never a failure, the nouns whose `NameForm` equals a carried item's short name (`NameSimple`) and no item's full name (97 by the same recount, the Hooded Lantern's "lantern" among them; BAR round 8 counted 106 on another basis), which now give way to the noun (owner, "Noun wins"). A count that differs from 10 or 97 is decomposed noun by noun in the task report. Put both in the test's doc comment, and log the 97 with `t.Log`.

- [ ] **Step 2: Write the world test**, `TestNounLines_EveryNounLineReachesItsNoun` (its name matches a drafter's `-run TestNoun`), with `zoneNounLineProblems(t, zone) []string` doing one zone. `loadNounWorldData(t)` first; then for each zone from `nounZonesToCheck` that is checked, every room from `nounRoomFiles`; for every zone read, require the rooms loaded to equal the files counted on disk (`len(rs) == onDisk`), so a skipped file shows. Build one seer per room that has found every hidden noun (`seer := &characters.Character{}`, then `seer.AddDiscovery(room.RoomId, k)` for each hidden key). For each noun key whose value does not start with `:` (aliases resolve to their target and are not listed) and each hidden noun key, unless `room.NounLeftOffDeck(nil, key, room.SpawnedMobNames())` (the deck leaves those out; the one rule, Task 6):
  - `lookAt := rooms.TrimLookFiller(key)` (what `look <key>` hands the chain; Task 6);
  - 30 times (past Go's map order): `got, _, _ := room.FindLookNoun(seer, lookAt)`; assert `got == key`;
  - assert no stage of Step 1 takes `lookAt` first, each through the call named there (never a copy of its logic).
  And the owner's creature rule (2026-12-07: "keep the rule, remove the dupes. We don't need a room noun for a mob that may or may not be there anyways"): a noun key is a spawned mob's (`room.SpawnedMobNames()`) whole name or the last word of its name, or a singular or plural spelling of either, and fails as `room <id>: noun "<key>" stands for the creature <name>; remove it`. Both sides go through `rooms.NameForm` (article dropped, case and apostrophes ignored, so "Warden-Prime" is "warden prime" and its last word "prime"; "The Threshold-Keeper" ends in "keeper"), and a spelling through `util.NounsDifferOnlyByNumber`; no fold of the test's own. BAR round 6 measured 21 nouns in 20 rooms (22 failure lines: 6380 spawns two Hull Wardens), among them 5227 "dummy" (Training Dummy), 6262 "effigy" (Straw Effigy), 6258 "dewey" (Dewey), 6289 "the town crier", 6392 "warden prime", 6372 "keeper", 6334 "raptor", 6395 "guardian", 6401 "warden", 6380 "wardens", 446 "guards"; the test is the authority, not this list. A noun sharing another word of a mob's name ("gate" beside City Gate Guard), or naming its creature by a title ("foreman" beside Camp-Foreman Bertt, 6327; "guide" beside Dewey, 6258), is not caught by this rule: those go to Task 12 list 8, and Task 13 removes the title nouns by hand.
  And what is lit is what typing reaches (BAR round 8, D M2: the finder and the matcher share `util.NounFold`/`NounNameForm`, and this holds them to it): for every span `room.TextNounSpans` finds in the room's description and its own idle lines, the words the player sees, `phrase := strings.Join(strings.Fields(text[s.Start:s.End]), " ")` (a span never crosses a line break, Task 1, but may hold a hyphen or a doubled space), must reach the span's noun: `got, _, _ := room.FindLookNoun(seer, rooms.TrimLookFiller(phrase))` equals `s.Key`; and a span's key is never an alias entry (`!strings.HasPrefix(room.Nouns[s.Key], ":")`: `findNounSpans` keys an alias's span by its target, Task 1), asserted, failing as `room <id>: span keyed by the alias <key>`. Fail as `room <id>: "<phrase>" is lit for <key>, but "look <phrase>" reaches <got>`, unless the noun is left off the deck (above), where look reaches its container or exit by the owner's ruling.
  And no room noun or hidden noun key is an item's name or an item's noun. For every item spec (`items.GetAllItemSpecs()`, loaded by `loadNounWorldData`):
  - its full name (owner 2026-12-08, "renamed them"): a key with `rooms.NamedExactly(spec.Name, rooms.TrimLookFiller(key))` fails as `room <id>: noun "<key>" is item <itemId>'s full name "<name>": a carried item named exactly wins; rename the noun`. It fails today in 10 rooms' nouns (Step 1), all in zones still pending until Task 13 renames them;
  - each key of its `Nouns` (skeptics A-011): a key with the same `rooms.NameForm` fails as `room <id>: noun "<key>" is also item <itemId>'s noun "<n>": gear answers first (FindItemNoun); rename the room noun`. It passes today: only item 20097 (Hooded Lantern) has a noun, "hood", and no room has one (facts table).
  Collect every failure as `room <id>: "look <key>" reaches <what>`; log the short-name information list (Step 1) with `t.Log`.

Pin the rule with a table test on hand-built rooms (spec `SpawnInfo` with `Name` overrides, so no world is needed): "dummy" beside "Training Dummy" fails; "warden prime" beside "Warden-Prime" fails; "wardens" beside "Hull Warden" fails; "gate" beside "City Gate Guard" passes. Pin the item rules: with `items.SeedItemsForTest` seeding an item named "Watercress" whose `Nouns` hold "hood", a room noun "watercress" fails, "watercress bed" passes, "the hood" fails and "hoods" passes (it is not the same name); each seen red, so it is shown able to fail. Pin the lit-reaches rule too: a room "A nave-lamp hangs here." with a noun "nave lamp" passes (the hyphen folds both ways); a room whose text reads "elgar's grave" for the noun "Elgar's grave" passes (case folded on both sides); the check is seen red once by a mutation (compare against the span's text in place of its key), then restored, so it is shown able to fail.

- [ ] **Step 3: Run it.** With Task 4 in, matcher failures should be gone; while every zone is pending the test checks nothing and passes. Run it once with `NOUN_PENDING_FILE` pointing at an empty file in the scratchpad (never empty the tracked list) and write what it reports to `C:/tmp/dogmud-3n-reports/task9-collisions.txt` (Starting point: it outlives the session) for the controller: content collisions become zone-review rows (Task 13: rename the noun; never a hidden noun key, which is renamed only by its label); a collision only a new typed form of `look` could fix goes to the owner. (Room 6131's "charts", which reached "old charts" before Task 4, and the capitalised keys 6087 "Blooming" and 4140 "Elgar's grave" are reached once Task 4 compares whole names in `NameForm`; BAR round 8 saw no problem left there.)

Also run `go test ./internal/guards/ -run 'TestNoun' -count=1` (keywords loaded by the helper, not by another test's order) and the whole package: both PASS.

- [ ] **Step 4: Commit**

```bash
git add internal/guards/noun_zones_test.go internal/guards/noun_lines_world_test.go internal/guards/testdata/noun_pending_zones.txt
git commit -F - <<'EOF'
test(guards): every noun button's line reaches its noun (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 10: The noun label guard

**Files:**
- Create: `internal/guards/noun_label_guard_test.go`
- Modify: `internal/guards/noun_zones_test.go` (`TestNounPendingZones_NoneIsClean`)
- Modify: `internal/guards/testdata/noun_pending_zones.txt` (Step 2 prunes it)

- [ ] **Step 1: Write the guard.** The fit check is `buttons.FitsAsWritten` (Task 6 Step 5b, beside `ShortLabel`; skeptics A-002: the Task 12 tool calls it too), at the guards' own cell width, `touchCellChars` (`touch_label_guard_test.go:20`; BAR round 8, D M6: one cell width, one home):

```go
package guards

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// Which zones are checked, the room files and the game data come from
// noun_zones_test.go (Task 9), shared with the world test: one pending list,
// one NOUN_GUARD_ZONE, one loader. The cell width is touchCellChars
// (touch_label_guard_test.go) and the fit check buttons.FitsAsWritten.

// roomTextTag is a hand colour tag in room text. Only the tags
// rooms.KeptRoomTextTags names (mobname, a creature; command, a command to
// type) may stay; every other colour gave way to the noun finder (owner
// 2026-12-07: "convert them", "Keep creature names").
var roomTextTag = regexp.MustCompile(`<ansi\s+fg="([^"]+)"`)

func TestNounLabels_EveryNounFitsIsNamedAndIsTheOnlyHighlight(t *testing.T) {
	loadNounWorldData(t) // keywords: the exit check calls findExitByName; mob specs: SpawnedMobNames
	zones, checked := nounZonesToCheck(t)
	for _, z := range zones {
		problems, loaded, onDisk := zoneNounProblems(t, z)
		if loaded != onDisk {
			t.Errorf("%s: loaded %d rooms of %d room files on disk: a file was skipped", z, loaded, onDisk)
		}
		if !checked[z] {
			continue
		}
		for _, p := range problems {
			t.Errorf("%s: %s", z, p)
		}
	}
}

// zoneNounProblems is every 3n label rule the rooms of zone break, with how
// many rooms loaded and how many room files are on disk (nounRoomFiles).
func zoneNounProblems(t *testing.T, zone string) (problems []string, loaded, onDisk int) {
	t.Helper()
	rs, onDisk := nounRoomFiles(t, zone)
	for _, r := range rs {
		problems = append(problems, roomNounProblems(r)...)
	}
	return problems, len(rs), onDisk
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
		}
	}
	shown := map[string]string{}
	figures := r.SpawnedMobNames()
	check := func(key string, hidden bool) {
		// Placement first, for every noun a left-out one included (skeptics
		// A-006: spec section 3 makes no exception for it).
		if !hidden && !placed[key] {
			out = append(out, fmt.Sprintf("room %d: %q is not found in the room description or its idle lines, so it is never lit: name it in the text or rename it", r.RoomId, key))
		}
		if r.NounLeftOffDeck(nil, key, figures) {
			return // no button shows it (Task 7, the same rule), so fit and clash do not apply; the review lists it (Task 12 list 6)
		}
		text := messaging.CapitalizeStart(r.NounButtonText(key))
		if !buttons.FitsAsWritten(text, touchCellChars) {
			out = append(out, fmt.Sprintf("room %d: %q shows %q, which does not fit two lines of %d on its own breaks: add or fix its noun_labels entry", r.RoomId, key, text, touchCellChars))
		}
		if other, ok := shown[text]; ok {
			out = append(out, fmt.Sprintf("room %d: %q and %q both show %q", r.RoomId, other, key, text))
		}
		shown[text] = key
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
			if !rooms.IsKeptRoomTextTag(m[1]) {
				out = append(out, fmt.Sprintf("room %d: a hand colour tag fg=%q in its text: remove it; the noun finder lights nouns, and a word worth lighting is made a noun", r.RoomId, m[1]))
			}
		}
	}
	return out
}
```

The imports above are the whole list the file uses (`fmt`, `regexp`, `strings`, `testing`, `buttons`, `messaging`, `rooms`); the file reading lives in `noun_zones_test.go` and the fit check in `buttons` (Task 6 Step 5b). `FindKnownExitByName(nil, ...)` is nil-safe for the character, but it calls `keywords.TryDirectionAlias`, so the guard calls `loadNounWorldData` first (BAR round 4: without it 1,173 rooms panicked, and a filtered `-run TestNounLabels` run always does). The mob specs it loads feed `SpawnedMobNames`, which `NounLeftOffDeck` reads for the creature rule (the finder itself reads no creature names).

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
		labels, _, _ := zoneNounProblems(t, z)
		lines := zoneNounLineProblems(t, z)
		if len(labels) == 0 && len(lines) == 0 {
			t.Errorf("zone %s is clean: remove it from testdata/noun_pending_zones.txt", z)
		}
	}
}
```

- [ ] **Step 2: Prune and run.** `go test ./internal/guards/ -run 'TestNoun' -count=1`: `TestNounPendingZones_NoneIsClean` names each zone both checks already pass (BAR round 4 found 7 clean for labels: `endless_trashheap`, `instance_arena`, `instance_jail_cell`, `instance_planar_oasis`, `shadow_realm`, `test_arena`, `world_road`); remove those from the list (controller) and run again: PASS. Run `NOUN_GUARD_ZONE=<a pending zone>` once to see the override work, and once with `NOUN_PENDING_FILE` pointing at an empty scratchpad file to record the totals (BAR rounds 3 and 4, before the creature-name check: 1,066 labels, 1,681 colour tags, 84 nouns not named). The guard's count of unplaced nouns, which checks every noun's placement, left-out nouns included (skeptics A-006), measured 2026-12-08 by the label guard over every zone and matched by the Tasks 9/10 reviewer's independent count: 166, 164 listed plus 2 left-out (6258 "dewey", which Task 13 removes, and 6392 "warden prime"); BAR round 8's derived 167 assumed 1 left-out unplaced noun, and its 166 was this same number on that wrong split. Under the owner's idle rule (Task 10b, 2026-12-08: an idle line alone does not place a noun; the description or another noun's text does) the count is 180, 179 listed plus 1 left-out (6392 "warden prime"; 6258's "dewey" is named in another noun's text): 45 nouns named only in an idle line went out and 31 named only in another noun's text came in (166 + 45 - 31 = 180), measured by the label guard and matched by the Task 10b probe (`C:/tmp/dogmud-3n-reports/task10b-idle-only.txt` lists the 45). Write the guard's own "not found in the room description" count into the task report beside it, split into left-out and listed nouns, and if either part differs, decompose the difference room by room before going on (the spec's number is corrected with its basis, never copied).

- [ ] **Step 3: Pin each rule** with a small table test calling `roomNounProblems` on hand-built rooms: one room per rule (a label that does not fit; a hyphen that the label did not write; "Root-gap" fitting as written; a written label "ban- ners" and "farm- ers" fitting; two nouns showing the same text; a noun not named in its text; a noun named only in an idle line passing (Task 10b: failing since the owner's 2026-12-08 idle rule); a stray `noun_labels` key; a cyan tag in an idle message failing and a `mobname` tag passing; a noun whose text holds only its plural, or only one word of its name, failing as not named; a noun "heron" in a room whose spawninfo names a "Heron" and whose description names the heron ("A heron stalks the shallows."), with a label that would not fit, giving no problem: left off through `NounLeftOffDeck`, so fit and clash are not checked, and placed; the same room with a description that never names the heron failing as not found, since a left-out noun is still checked for placement, skeptics A-006), with `loadNounWorldData(t)` first, each asserting its one problem, and a clean room asserting none.

- [x] **Task 10b (2026-12-08): review fixes and two owner rules.** The code above is as Task 10 first wrote it; the guard now also fails a blank label (and `Room.NounButtonText` treats a label that trims to nothing as none), a label holding markup, a label on an alias entry, and any `<ansi ...>` open tag whose fg is not kept, read by `rooms.ColourTags` (the finder's own reading, attributes in any order) in the description, idle lines, noun text and hidden noun text (look text and found line). The owner's two calls (2026-12-08, "Neither of those are great outcomes. Add both please"; spec rulings list and section 3): **a label says what the noun is called**: for a noun with a written label that fits and is shown, typing the label (`buttons.TypedLabel`: a syllable break written at the line break joined, "Ban- ners" typed "Banners") reaches that noun through `FindLookNoun` for a seer who has found every hidden noun, so a plain word for a noun needs an alias entry; 0 shipped labels exist, so 0 fail today. **An idle line alone does not place a noun**: a noun is placed by the room description or another noun's text (a room noun's text other than its own, or a hidden noun's look text, both lit when looked at); the "noun made from an idle word" exception is gone and lit idle words stay lit. The unplaced count moves from 166 to 180 (Step 2). Each rule has a red-first row in `TestNounLabels_EachRule`.

- [ ] **Step 4: Commit**

```bash
git add internal/guards/noun_label_guard_test.go internal/guards/noun_zones_test.go internal/guards/testdata/noun_pending_zones.txt
git commit -F - <<'EOF'
test(guards): room nouns fit a deck cell, are named, and are the only highlight (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 11: The hand colour tag conversion

**Files:**
- Create: `tools/noun_tag_convert/main.go`
- Modify: `internal/rooms/prose_wrap.go` (export `wrapProse`, 340-348, as `WrapProse`; its caller at 300 follows) and `internal/rooms/prose_wrap_test.go` (its calls at 281-299)
- Modify: `internal/guards/one_word_wrapper_guard_test.go` (the allowlist key `internal/rooms.wrapProse`, 67, becomes `internal/rooms.WrapProse`, its reason unchanged; BAR round 8, D minor: one folder, exported, in place of a second name that dodges the guard)
- Modify: room files under `_datafiles/world/dogmud/rooms` (generated, then copied in)
- Modify: `internal/guards/testdata/noun_pending_zones.txt` (a zone the conversion makes clean comes off)

- [ ] **Step 1: Write the tool.** It reads each room file boot loads (a file name `filepath.Match(rooms.RoomFilePattern, name)` accepts, the constant Task 6 exported; skeptics A-002: no pattern of its own, so `shadow_realm/-1.yaml`, which boot never loads, is skipped as boot skips it) as text (never YAML-remarshals it), finds the byte ranges of the top-level `description:`, `nouns:` and `idlemessages:` blocks (a top-level key is a line matching `^[a-z_]+:`), and inside those ranges removes every hand colour tag except those `rooms.IsKeptRoomTextTag` names (`mobname`, `command`: owner 2026-12-07, item-name tags, "Keep creature names"; the one list, Task 1), leaving its text `X`, where the open tag and the text may run across line breaks: match with `(?s)<ansi\s+fg="([^"]+)">(.*?)</ansi>` on the block text, never line by line, and keep the match when `rooms.IsKeptRoomTextTag(group 1)`. A tag nested inside another is an error to report, not to guess at (BAR round 2 found none). Where removing a tag that opened on one line and closed its `fg=` on the next joins two lines, re-fold that block scalar with `rooms.WrapProse` (the folder room saves already use, exported in this task) at the width a room save uses (`proseWrapWidth` 78 less the content indent, as `prose_wrap.go:286-300` computes it) so no line passes it. Re-fold per paragraph (BAR round 8, B minor 4: room 5399 has a tag split across a paragraph break): split the folded scalar's lines at each blank line, re-fold each paragraph on its own, and join them back with the blank line, so a paragraph break is never folded into a space; `WrapProse` refuses a double space or a word wider than the line (it reports false), and the tool then stops on that file and reports it. Re-fold only `>` (folded) scalars, where a line break is a space; a `|` (literal) scalar keeps its line breaks, so there remove the tag in place and leave the lines as they are. It writes each changed file to `-out` (the session scratchpad), mirroring the zone folders, and writes `-report` (TSV): zone, room id, field, `X`, whether `rooms.FindNounSpans` on the converted text with that room's nouns places a noun over exactly that text (`noun`), part of it (`partial`) or none (`not a noun`), and its sentence. An idle tag in a borrowed set (a room whose first idle line is a room id) is reported once per borrowing room, judged with that room's nouns. Tags in other fields are left alone and listed.

The report also records the colour of each removed tag (`itemname`, `cyan`, ...), so Task 12 and the review can tell an item-name word from an atmosphere colour. It marks two kinds of tagged word for the review (BAR round 8, B minors 2 and 3), in a `mark` column:
  - `text fix`: a `not a noun` or `partial` word that is a spelling or a part of a noun the room already has (5202 "crushed-herb", 5210 "charm", 5270 "cattail down"): the writing pass changes the text so the finder lights the existing noun, and never adds a second noun for it (test: `util.NounsDifferOnlyByNumber`, or `rooms.NameForm` of the word is a word of `NameForm` of a key, or the hyphen-folded forms match);
  - `never a noun`: a word `look` already reaches as an exit, container or creature (6427 "north", 6432 "east", 492 "crates"): `room.LookObjectBeforeNouns(nil, X).Kind != rooms.LookNoObject`, or a spawned mob (`room.SpawnedMobNames()`) whose `NameForm` is or ends in the word. Making it a noun would only be left off the deck (Task 6), so the writing pass leaves it unlit.
  The tool sets the world as `cmd/dialoguecheck/main.go` does (`configs.ReloadConfig`, then `configs.AddOverlayOverrides` for `FilePaths.DataFiles`, `setDataFiles` 83-94) and calls `devtools.LoadNounWorldData` (Task 6 Step 5b, the loader the guards use) first, so these calls work.

- [ ] **Step 1b: Prove the conversion changed only the tags.** In the tool (or a test beside it), for every converted file: unmarshal old and new into `rooms.Room`, remove the same tags from the old strings with the same regexp, and require each string of `Description`, `Nouns` and `IdleMessages` to equal the new one with runs of spaces folded to one space and each line break kept distinct (a re-fold moves only line breaks inside a paragraph, which YAML folding turns into spaces on read; a `\n` in the parsed string is a paragraph or literal break and must survive exactly; BAR round 8, B minor 4). Any difference stops the run.

- [ ] **Step 2: Run it**, `cp` the converted files over the room files, and check with the tool's own `(?s)` regexp in a `-check` mode (a line grep misses the 31 tags whose open tag spans two lines): only `mobname` and `command` tags remain in the three fields, and tags outside them are listed (expected none). `go test ./internal/rooms/ -count=1` and `go test ./internal/guards/ -run TestNoNewWordWrapper -count=1` pass (the export, `TestWrapProse` at `prose_wrap_test.go:277`, and the moved allowlist key). `go test ./... -count=1` passes (685 room files change, and tests in `questengine`, `dialogue` and the root package read shipped room YAML; BAR round 7), and so does CI's boot smoke over the rewritten files: `DOGMUD_BOOT_SMOKE=1 go test -run "TestSmoke_ServerBootsCleanWithRealData|TestSmoke_AllDialogueFilesParse|TestSmoke_ShippedDialoguePassesTheValidators|TestSmoke_NoNewSilentlyIgnoredYAMLKeys|TestShippedRoutesSurviveZoneBoundedMaps" -timeout 300s .` (`.github/actions/codegen-and-test/action.yml:57-61`). If the label guard now reports a pending zone as clean, the controller removes that zone from `internal/guards/testdata/noun_pending_zones.txt` in the same commit.

Then the gated root run (Starting point): the spine walk and quest 28 smokes read the converted rooms.

- [ ] **Step 3: Keep the report** as `C:/tmp/dogmud-3n-reports/task11-tags.tsv` (Starting point: Task 12 and the Task 13 drafters read it in later sessions; the session scratchpad does not last), and name it in the day's handoff.

- [ ] **Step 4: Commit** the tool, the export, the guard key and the room files. Stage the room files by their folder paths (each zone folder the tool changed, `_datafiles/world/dogmud/rooms/<zone>`, named one by one from the tool's list of changed zones), never by a bare `.`:

```bash
git add tools/noun_tag_convert/main.go internal/rooms/prose_wrap.go internal/rooms/prose_wrap_test.go internal/guards/one_word_wrapper_guard_test.go internal/guards/testdata/noun_pending_zones.txt _datafiles/world/dogmud/rooms/<zone> ...
git diff --cached --stat
git commit -F - <<'EOF'
content(rooms): hand colour tags in room text give way to the noun finder (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

Read the staged stat before committing: only room files, the five code and list files above.

## Task 12: The measurements the review needs (spec N3, N4, N5)

**Files:**
- Create: `tools/noun_review_report/main.go`

- [ ] **Step 1: Write the report tool.** Per zone, TSV rows of:
  1. every noun with its group (1 to 5 by rule A, as the spec's table defines them), rule A's text, `buttons.ShortLabel` of its capitalised text at 6, whether it fits as written (`buttons.FitsAsWritten(text, 6)`, the guard's own check, Task 6 Step 5b), and a clash flag;
  2. every place the finder lights a noun in an idle line or a noun's own text where no tag was before (an idle line was never lit on master; a noun's own text was, by master's first byte-exact occurrence of each key, so only the lights master did not make are new, 2026-12-08), with the word, the noun and the sentence (N3), counted per zone and in total so the owner can choose whole or sample with the number in front of him;
  3. every noun the finder does not place in the room description or another noun's text (an idle line alone does not place a noun, owner 2026-12-08, "Neither of those are great outcomes. Add both please"), left-out nouns included as the label guard checks them (skeptics A-006): 180, 179 listed plus 1 left-out (6392 "warden prime"), measured by the label guard 2026-12-08 (Task 10b) and matched by its probe; on the old basis (description and idle lines) it was 166, 164 listed plus 2 left-out, and the 45 nouns named only in an idle line are listed in `C:/tmp/dogmud-3n-reports/task10b-idle-only.txt`; "Full names only", compounds refused; with the room text's nearest wording (the words of the key it does hold), for a text or key fix in section 3;
  4. from Task 11's report, the `not a noun` and `partial` tagged words with their colour, and every sentence that held a removed tag, for the drafter to judge whether it only existed to show the tag (N5; a judgement, so the tool lists and the drafter decides);
  5. every Task 9 collision (from its scratch run);
  6. every noun the deck leaves out (`Room.NounLeftOffDeck(nil, key, room.SpawnedMobNames())`, the deck's own rule; 24 by BAR round 8: 17 shadowed by a container or exit, among them 4023 "table", which "bedside table" takes by part, and the rest named exactly by a spawned mob), all of them to section 3 (renames and text): no player can read a left-out noun's text by its button, and the owner decides whether it should exist (6433 "north", 468 "portal", 498 strongbox; the Dewey nouns are removed in any case). The 468 row names `TestThornwallTemplePortalLeadsBackToEsk` (`internal/guards/esk_return_portal_test.go`), which requires the noun "portal" (its text says where the portal goes, and `look portal` reaches the exit's own look): removing it means changing that guard, which is the owner's call;
  6b. every left-out noun the finder still lights in the description or an idle line (22 of the 24, recounted 2026-12-08; 6258 "dewey" and 6392 "warden prime" are not lit there; 6433 "north" and 468 "portal" send `look` to an exit, the rest to the container that is the same object), for section 5 as well, with a column naming what `look` reaches (exit or container): every row that sends `look` to an exit needs the owner's mark before ship (Task 14 Step 4b, Task 16);
  7. every capitalised word lit mid-sentence (a proper name may be lit as a noun: 4183 "Cattail Verge", 5205 "The Drowned Lantern", 6071 "COUNTRY", 4153 "North Road", 6288 "Square"), for section 5, with a column saying whether the same noun also matches later in that text in lower case (the input to the Task 14 Step 1 question);
  8. every noun that stands for a creature the room spawns (Task 9's creature rule, which fails it: removed in Task 13) and every noun sharing another word of a spawned mob's name ("gate" beside City Gate Guard, 446; 22 mob words in all, BAR round 4), with the mob's name and what `look <word>` reaches, for section 3.
  And one item-wide file: every item whose description gains or loses a highlight under the finder against the old exact match (N4).

  The tool reads rooms with `fileloader.LoadAllFlatFiles[int, *rooms.Room]` and `rooms.RoomFilePattern` per zone (the loader Task 9 uses), sets the world and loads keywords, item specs and mob specs as Task 11's tool does (`devtools.LoadNounWorldData`, Task 6 Step 5b), and computes lists 6 and 8 with `Room.NounLeftOffDeck` and `Room.SpawnedMobNames` and list 8's spellings with `rooms.NameForm` and `util.NounsDifferOnlyByNumber`: the deck's and the world test's own calls, never a copy. Lists 4 and 5 read `C:/tmp/dogmud-3n-reports/task11-tags.tsv` and `task9-collisions.txt`.

- [ ] **Step 2: Run it** into `C:/tmp/dogmud-3n-reports/task12/` (one TSV per zone and list; Starting point: the drafters read it in later sessions) and report the counts per list. A count that differs from the one this plan gives (list 3: 180, measured 2026-12-08 by the label guard; list 6: 24; list 6b: 22) is decomposed room by room before the report goes out.

- [ ] **Step 3: Commit**

```bash
git add tools/noun_review_report/main.go
git commit -F - <<'EOF'
tools: noun review report for 3n's writing pass (#779)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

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
zone at a time on the 3n branch (BAR round 8, C minor 6 and C M1):
1. `git cherry-pick -n <base>..3n-zone/<zone>`, where `<base>` is the 3n head the worktree
   was made from (recorded when it was made): every commit the drafter made, staged, not
   committed;
2. applies its outside list and stages each of those files by name, then takes the zone off
   the pending list and stages that, all before any test runs, so the tests see exactly what
   the commit will hold (`git diff --cached --stat`; nothing unstaged in the touched paths);
3. runs `go test ./... -count=1` (the guards package whole, and every package that reads
   shipped data: `dialogue`, `conversation`, `behaviortree`, `quests`, `questengine`, the
   quest fixture drift check in `modules/gmcp`), then the gated root run (Starting point:
   `DOGMUD_BOOT_SMOKE=1 go test . -count=1`, about 77 s; it holds CI's boot smoke,
   `.github/actions/codegen-and-test/action.yml:57-61`, and the spine walk and quest 28
   smokes, all of which `go test ./...` skips without the variable);
4. makes one commit of the zone, its outside edits and the list, files named.
No commit on the 3n branch leaves a test red (a zone that renames a quest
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
  - writes `noun_labels:` for each noun in groups 2 to 5 and each clash: break at syllables with a space after the hyphen ("chan- nels"); keep the head noun; add a modifier only where it fits and the head alone would mislead in that room; for a noun that cannot fit, a short plain word or an abbreviation, case by case, each flagged; a label says what the noun is called (owner 2026-12-08, "Neither of those are great outcomes. Add both please"): typing the label, a written syllable break joined, must reach its own noun (`look chan- nels` is typed `look channels`), so a label word that is not a word of the key (the spec's "letters" for "the correspondence") comes with an alias entry for it (`letters: ":the correspondence"`), flagged; the label guard fails a label whose words reach another noun or nothing;
  - never renames a hidden noun key (owner 2026-12-07, "Both": players' saved finds are keyed by it); a label fixes its button text;
  - fixes each noun the finder does not place by naming it in the room text in plain player copy, or renames the visible noun (flagged for review): the new key, its words in the text, and every reference moved: `git grep -nIw "<old>" -- _datafiles/world/dogmud` (the whole tracked world, BAR round 8, C minor 9: quests, dialogue, conversations, templates and help, mobs, items, the room files' hidden noun `on:` and `:` aliases, and anything else that names it; `git grep` skips the gitignored runtime folders such as `crates/`, `users/` and `rooms.instances/`), plus `grep -rn "<old>" internal --include=*_test.go` for tests pinning the word; a quest `noun:` that names a container, not a room noun, stays;
  - flags each light on the wrong word (N3, Task 12 lists 2 and 7: a noun's full name lit where the sentence means something else, in descriptions, noun text and idle lines) with a text fix;
  - makes each `not a noun` tagged word (any removed colour) a noun of every room that shows it (owner 2026-12-07: the highlight means you can look at it), with a one or two sentence description in plain player copy; an idle line alone does not place a noun (owner 2026-12-08, "Neither of those are great outcomes. Add both please"; this replaces "a word named only in an idle line may stay named only there"): every noun is named in the room description or in another noun's text (a room noun's text or a hidden noun's look text), so each new idle-word noun, and each of the 45 nouns named today only in an idle line (`C:/tmp/dogmud-3n-reports/task10b-idle-only.txt`), gets a mention there, in plain player copy, each a section 3 row; the idle word stays lit; fixes each `partial` word so the finder lights the whole word; for each sentence Task 12 list 4 flags, proposes cutting or keeping it;
  - resolves each Task 9 collision with a rename of the visible noun (as above);
  - renames each noun whose key is an item's full name (owner 2026-12-08, "renamed them"; Task 9 fails them; 10 by the 2026-12-08 recount: 4148, 4164 and 4179 "watercress", 4114 and 4178 "lake mint", 4178 "cattail down", 4166 "blood moss", 4171 "oak bark", 5521 "spent wax wrapper", 5603 "cut flowers"): a new key naming the room's own thing, not the item ("watercress bed" for the bed the forage item comes from), its words in the room text, and the references moved as above. Quests and dialogue already name some of these words (grep 2026-12-08: quest 66 and dialogue 9592, 9326, 9392, 9412, 9597), and many of those mean the item; move only a reference to the room noun, and list each hit with which it means. Each is a section 3 row for the owner's review (Task 14);
  - rewords the three literal (`|`) noun texts where a noun's name runs across a line end, which the finder no longer lights (owner 2026-12-08, "Pay it"; probe 2026-12-08 over every description, idle line and noun text found these three and no other): `new_plymouth_sewers/6411.yaml:38-39` ("grate" text, "The knotted / rope"), `stillwater_marsh/4179.yaml:29-30` ("shallow creek" text, "a flat / stone bed"), `the_fernway_south/4169.yaml:41-42` ("mineral seep" text, "mineral / seep"); move the break so the name sits on one line, words unchanged, each a section 3 row;
  - removes each noun that stands for a creature the room spawns (owner 2026-12-07: "keep the rule, remove the dupes. We don't need a room noun for a mob that may or may not be there anyways"; Task 12 list 8), moving any quest or dialogue reference to it into its outside list; the two tutorial rooms (5227 "dummy", 6262 "effigy") are in the first batch; a noun is removed only when its text describes the creature itself, however it names it (a title, "foreman" beside Camp-Foreman Bertt, 6327; another word of its name, "dragonfly" and "dragonflies" beside the Dragonfly Swarm, 4192), flagged; a noun for a different thing that only shares a word with a creature's name ("gate" beside City Gate Guard, 446; "the bridge", 6278; "the well", 6269; 54 such nouns, BAR round 7) is kept and flagged with what `look <word>` now reaches; a word Task 11 recorded as a tagged noun whose noun this rule removes (6327 woodcutter, 6334 raptor, 6372 keeper, 5428 herons, 5227 dummy) stays unlit and is never made a noun again;
  - `newcomer_antechamber` only (owner 2026-12-07, "Drop all, move the lesson"): removes every Dewey noun ("guide" and "dewey" in 6258; "dewey" in 6259, 6260, 6261, 6262 and 6467) and moves quest 28's look lesson to the noun "hands" of 6258, flagged as a section 3 row. With the "guide" noun gone, 6258's description names Dewey where it named only his role (skeptics A-007): "Your guide stands close by" (`newcomer_antechamber/6258.yaml:9`) becomes "Dewey, your guide, stands close by", re-folded within the scalar, so the word a player reads is the one `look` reaches (a creature, by name), also a section 3 row. Its outside list (the controller applies it, in the same commit as the zone, see above):
    - `_datafiles/world/dogmud/quests/28-waking_to_gaius.yaml`: the `looked` hint (45) and the bare-look `npc_say` (295) "Type look guide." become "Type look hands."; the `look_at` trigger (256-270) gets `noun: hands` and its `actor:` text replaced word for word by 6258's `hands` noun text (a `look_at` that fires ends the command, so that text is what the player reads); the `examined` description "You looked closely at your guide." becomes neutral, since a look at Dewey himself also grants it ("You looked closely at what was in front of you."); the comments at 173, 226-234, 252-255, 279-282 and 300-301 ("Only after the guide lesson" becomes "Only after the hands lesson", BAR round 8, B minor 7);
    - `_datafiles/world/dogmud/dialogue/newcomer_antechamber/9491.yaml:153-154`: "Look guide looks at the guide." becomes "Look dewey looks at Dewey." (the topic is heard in 6261 and later, never in 6258, so it must name something in every antechamber room: Dewey is there, and he is a creature, not a noun);
    - `internal/questengine/quest28_teaching_steps_test.go`: `require.Contains(t, room.Nouns, "guide")` and `require.Regexp(... \bguide\b ...)` at 238-239 become "hands" (239 would keep passing on "your guide" in the room text and guard the wrong word, BAR round 7); the `look_at` filter and the equality check (`room.Nouns["hands"]` against the trigger's text, keep the check), 260-275; `TestQuest28_LookLessonRewardsACloseLook`'s `tr.Noun != "guide"` filter (300), with its `guideLines` count and messages (298-313) and the subtest name "before the guide lesson it is an ordinary look" (317), renamed to the hands lesson; the walk at 472-473 (`Noun: "hands", RoomNoun: "hands"`) and its comment and message (469, 473); the comments at 228-229, 243, 273 and 280-285 (BAR round 8, B minor 7: prose about the lesson's word, as distinct from prose about Dewey as a guide);
    - `coulee_spine_smoke_test.go:394` (root package): `lookAtGuide = func() { w.typed("look", "guide") }` becomes `w.typed("look", "hands")`, and the comment at 335 and the `byRoomWord` subtest name at 463 follow;
    - `tools/jstest/fixtures/quest-28.json` is generated and drift-checked (`modules/gmcp` `TestBuilderFixtures_MatchTheShippedQuests`, `gmcp.Quest_builder_test.go:70-87`, prefixes 11, 76, 28, 69): never hand-edit it; regenerate with `UPDATE_QUEST_FIXTURES=1 go test ./modules/gmcp/ -run TestBuilderFixtures -count=1` after the quest edit, and read its diff;
    - then `grep -rnIw guide _datafiles/world/dogmud/quests/28-waking_to_gaius.yaml _datafiles/world/dogmud/dialogue/newcomer_antechamber _datafiles/world/dogmud/rooms/newcomer_antechamber internal/questengine coulee_spine_smoke_test.go tools/jstest/fixtures/quest-28.json` and read every hit (today, beside the lines above: spine comments 380 and 455, which follow; made-up quest 200 data in `engine_test.go:406-457` and `loader_test.go:50`, unrelated and kept): each left must be made-up test data or prose about Dewey as a guide (the room text now reads "Dewey, your guide, stands close by"), never a word a player is told to type or a test types (BAR round 7: the old pattern could not match `typed("look", "guide")`, `"noun": "guide"` or gofmt-aligned `Noun:    "guide"`);
    - checks for this zone, run by the controller after it has applied and staged the outside list (step 2 above; the drafter's worktree holds the room edits only, so the quest 28 tests fail there until the quest, dialogue and test edits land; BAR round 8, C M3): `go test ./internal/questengine/ -run Quest28 -count=1`, `go test ./modules/gmcp/ -run TestBuilderFixtures -count=1`, and `DOGMUD_BOOT_SMOKE=1 go test . -run 'TestSmoke_Quest28LessonsByButtonLinesAndTypedWords|TestSmoke_NewCharacterSpine' -count=1` (`coulee_spine_smoke_test.go:456`, `:852`; both go through `newSpineWalk` → `loadShippedQuestWorld`, which skips without `DOGMUD_BOOT_SMOKE`, so without the variable they report PASS having run nothing); and `look guide` in 6258 (skeptics A-007): in the spine smoke, beside the `byRoomWord` subtest, a walk that types `w.typed("look", "guide")` in 6258 before the hands lesson must reach no room noun (no `You look at the` noun header in what the player reads) and must leave quest 28's look step unfinished (read the walk's helpers, `coulee_spine_smoke_test.go:274-280` and `lessonsToBy`, for how a step is checked), so the old word no longer teaches the lesson by accident; all before the usual step 3 runs;
  - runs `NOUN_GUARD_ZONE=<zone> go test ./internal/guards/ -run 'TestNounLabels|TestNounLines' -count=1` until it passes, commits the zone folder by name on its branch (`content(<zone>): noun labels and text for the deck (#779 3n)`), and reports the commit, the test output and the outside list;
  - optional, only where the drafter is already editing the sentence (BAR round 8, B minor 8): a "word- word" split left by an old hand fold (136 of them in 116 rooms) may be rejoined; it is never a row of its own and never a reason to touch a room;
  - writes its review rows as `C:/tmp/dogmud-3n-reports/zones/<zone>.tsv` (Starting point: the controller merges them in a later session): section (1 breaks only, 2 word choice, 3 renames and text edits, 4 new nouns and removed colour words, 5 wrong lights), room, noun, rule A's text, the written text, its sentence, a flag column.

- [ ] **Step 2: After all zones,** the controller merges the rows from `C:/tmp/dogmud-3n-reports/zones/` into five tables, written untracked to the main checkout's `3n-review/` (`1-breaks.md`, `2-word-choice.md`, `3-renames-and-text.md`, `4-new-nouns.md`, `5-wrong-lights.md`), each with its row count at the top, every row naming its zone and room and ending in an empty `owner` column for his marks, and opens them with `code "C:/Users/Calabe Davis/workspace/DOGMud" "<file>"`. Name `3n-review/` in the day's handoff so the EOD root tidy keeps it until the review is done.

## Task 14: The owner's review (gate)

- [ ] **Step 1: Ask, per section, whole or sample** (one AskUserQuestion naming each section's row count). For a sampled section the controller draws about 25 to 40 rows covering each kind of case it holds (short word, compound, possessive, plural, clash, abbreviation against plain word, rename, new noun), across zones, as `3n-review/<n>-sample.md`. In the same AskUserQuestion, one question row the plan does not decide (BAR round 8, B minor 6; a suggestion from the review, not a ruling):

  | Question | Player-facing effect | Options |
  |---|---|---|
  | A capitalised word lit mid-sentence when the same noun also appears later in lower case (6288: "Square" in a proper name lit, where a later "square" names the noun) | Which of the two words carries the highlight in that room's text | (a) keep the finder's rule (first whole-word match lights, once); the writing pass fixes such rooms one by one from Task 12 list 7. (b) the finder skips a capitalised mid-sentence match when a later lower-case one exists: a finder change with its own tests in Task 1's file, and Task 12 list 7 is re-run |

  The controller gives the count of rooms Task 12 list 7 flags with a later lower-case match, and recommends; it builds nothing for (b) until he answers.
- [ ] **Step 2: Record the rulings** as principles in `docs/worldbuilding/noun-label-rulings.md`, each with its examples and the owner's words quoted; point to it from `.claude/skills/dogmud-authoring-content/SKILL.md`; add it to `docs/README.md`. Check: `python tools/context_md_audit.py` is unaffected, and `grep -n "noun-label-rulings" docs/README.md .claude/skills/dogmud-authoring-content/SKILL.md` finds both links. Commit:

```bash
git add docs/worldbuilding/noun-label-rulings.md .claude/skills/dogmud-authoring-content/SKILL.md docs/README.md
git commit -F - <<'EOF'
docs(worldbuilding): 3n noun label rulings from the owner's review (#779)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```
- [ ] **Step 3: Re-apply.** One subagent per affected zone re-applies the rulings and lists each row they leave open; only those go back to the owner, item by item. Apply his answers; commit per zone, by Task 13's flow: a fresh worktree and branch per zone, made from the current 3n head (Task 13's were removed once merged), then the controller's steps 1 to 4 (`cherry-pick -n <base>..3n-zone/<zone>`, the outside list staged, `go test ./... -count=1` and the gated root run, one commit with files named).
- [ ] **Step 4: Whole-read sections:** he writes in the `owner` column (blank means accepted). Apply his marks by the same Task 13 flow as Step 3 (a worktree per affected zone, the drafter edits, the controller's steps 1 to 4), never as loose edits on the 3n branch: the checks and the one commit per zone are the same.
- [ ] **Step 4b: Left-out nouns that send `look` to an exit** (skeptics A-006): every Task 12 list 6b row whose noun `look` sends to an exit (6433 "north" and 468 "portal" by BAR round 8; the list is the authority) carries the owner's own mark (keep, rename or remove) in its table, whether the section was read whole or sampled; a blank is not acceptance for these rows, and the controller asks for each one still blank before Task 16.
- [ ] **Step 5: After Steps 3 and 4,** the pending list is empty: `go test ./internal/guards/ -run TestNoun -count=1` and the gated root run pass on the 3n head.

## Task 15: Docs

- [ ] `internal/rooms/context.md`: the noun finder (`FindNounSpans`, `HighlightNouns`, `Room.HighlightText`, `BalanceNounTags` and its retirement with `util.SplitString`, `KeptRoomTextTags`/`IsKeptRoomTextTag`, `TrimLookFiller`; full names only, owner 2026-12-07), the one name form (`NameForm`, `NamedExactly`, on `util.NounFold`/`NounNameForm`), the matcher's whole-phrase order, `NounNamedInFull`, `FindLookNoun` and `HiddenNounKnownTo` (look, search and the unknown-verb fallback share them), `LookObjectBeforeNouns`/`LookObject` (look's steps before the nouns, one place), `NounShadowed`, `NounLeftOffDeck`, `SpawnedMobNames`, `NounLabels`, `NounReadingOrder`, `HiddenNounKeys`, `NounButtonText`, `WrapProse` (exported for the tag tool), `RoomFilePattern` (boot's room file pattern, shared with the world checks and the tools); `highlightNouns` and `GetDescriptionFormatted` gone; the guards.
- [ ] `internal/util/context.md`: `NounFold` and `NounNameForm` in `nounnumber.go`, beside `NounHyphenFold`.
- [ ] `internal/buttons/context.md` "Labels (`label.go`)": `FitsAsWritten(text, cellChars)` beside `ShortLabel` (a label shows as written: nothing cut, breaks only at its spaces or after a written hyphen; the 3n label guard and the Task 12 report call it).
- [ ] `internal/devtools/context.md`: `nounworld.go` in Files, `LoadNounWorldData(dataFiles) (restore, err)` in API (keywords, item specs and mob specs for the 3n world checks and tools; the caller points `FilePaths.DataFiles` at the world first), and that it reads files, never writes them.
- [ ] `internal/messaging/context.md`: `DropDoubledItemArticles` covers the noun tag (one article on every noun line; the proper-name branch is item-only).
- [ ] `internal/usercommands/context.md` "Targets: start here": `tkLookable` lists nouns and found hidden nouns, leaving out those `Room.NounLeftOffDeck` names (shadowed, or a creature seen in full named exactly); `nounCandidate` (its aria names the noun by `rooms.NounWithThe`, the one "the" rule, owner 2026-12-08), `namedFigures`, `holdsNoun`/`hasNoun`; the `noun:` cell key; look's own-item rule (only `Item.Name()` named in full wins, "Noun wins"), `FindLookNoun`, `featureNamedBy` on `NounNamedInFull`, and the one-article lines; `trimLookFiller` moved to `rooms.TrimLookFiller`.
- [ ] `internal/guards/context.md`: the new guards and world checks (`noun_highlight_guard_test.go`, `noun_label_guard_test.go`, `noun_lines_world_test.go`, `noun_zones_test.go` and its `loadNounWorldData` wrapper over `devtools.LoadNounWorldData`, the fit check `buttons.FitsAsWritten` at `touchCellChars`, the pending list, `NOUN_GUARD_ZONE`, `NOUN_PENDING_FILE`), and the wrapper allowlist key now `internal/rooms.WrapProse`.
- [ ] `internal/actions/context.md`: `ResolveLook`'s creature step (a creature or player not named in full gives way to a room noun named in full, via `rooms.NamedExactly`), its crate, container and exit steps now `Room.LookObjectBeforeNouns` with `LookResolution.Object`, `lookNamesAnObject` and `sortedHiddenNouns` gone, and `FindSearchFeature` resolving through `FindLookNoun`. `internal/mobcommands/context.md`: the mob look trims with `rooms.TrimLookFiller`. `internal/hooks/context.md`: idle lines lit by `Room.HighlightText`.
- [ ] `.claude/skills/dogmud-authoring-content/SKILL.md`: a new noun must be named in its room description or another noun's text, never in an idle line alone (owner 2026-12-08, "Neither of those are great outcomes. Add both please"), and fit a deck cell, else carry a `noun_labels:` entry (a space is the line break) whose words, typed, reach the noun (a plain word gets an alias entry, `letters: ":the correspondence"`; the same call); a hidden noun key is never renamed once shipped (saves hold it); room text (description, noun text, idle messages) carries no hand colour but `mobname` and `command`: the finder lights nouns, a highlight means "you can look at this", and a word worth lighting is made a noun (owner 2026-12-07); replace the `feedback_ansi_plural_inside_tag` paragraph and the highlight-tag advice in `feedback_noun_keys_space_separated` (`SKILL.md:182-190`) accordingly; point to the rulings file. `.claude/commands/sketch-quest.md:119` (it tells authors nouns are "ANSI-tagged in description"): fix to match.
- [ ] `docs/PATCH_NOTES.md`: a dated entry in player words: room text now highlights every thing you can look at, once each; `look` finds the thing you name in full, even when you carry something with that word in its name or it lies on the floor, and to look at your own, type more of its name (`look hooded lantern`); on a phone or tablet, hold Look to tap one.
- [ ] `docs/roadmaps/TOUCH_ARC_ROADMAP.md` row 3: add "3n room nouns on the deck and one noun highlighter (spec `2026-12-07-touch-room-nouns-design.md`)" after 3d (spec N6).
- [ ] `docs/README.md`, every new file by its row convention: `internal/rooms/noun_find.go`, `noun_order.go`, `internal/guards/noun_highlight_guard_test.go`, `noun_label_guard_test.go`, `noun_zones_test.go`, `noun_lines_world_test.go`, `internal/usercommands/touch_nouns_test.go`, `touch_nouns_cost_test.go`, `look_noun_highlight_test.go`, `internal/rooms/noun_find_test.go`, `noun_order_test.go`, `noun_whole_phrase_test.go`, `internal/actions/look_noun_give_way_test.go`, `internal/usercommands/feature_named_by_test.go`, `internal/devtools/nounworld.go`, `nounworld_test.go`, `internal/guards/testdata/noun_pending_zones.txt`, the two tools and the rulings file; and rewrite the spec's and this plan's own rows (lines 465-466 today, which still name task numbers and "four exact-match copies" from an older draft) to what they say at merge (read how the README lists Go files and tests first, and follow it).
- [ ] No code step for `noun_labels` writers. Owner exception, 2026-12-08: "The web builder stuff can wait until we fix the web builder... I am the only admin, so can we make that work out of scope for this plan, but add it to the existing issue for fixing all of the web builder issues&reworking it". The web builder and admin `room noun` stay unable to set or prune `noun_labels` in this slice; that work is recorded on #377 (Web builder rework arc), where Claude adds the comment outside this plan. Until then a noun they add, rename or delete can leave the label guard red in CI (a missing label or a stray `noun_labels` key), which is the gap the guard is there to show.
- [ ] Run `python tools/context_md_audit.py`; fix what it names (it must report none of the names this plan removed: `StripNounArticle`, `lookNamesAnObject`, `sortedHiddenNouns`, `trimLookFiller`, `wrapProse`, `fitsAsWritten`, `nounRoomPattern`). Commit, every file by name:

```bash
git add internal/rooms/context.md internal/util/context.md internal/buttons/context.md internal/devtools/context.md internal/messaging/context.md internal/usercommands/context.md internal/guards/context.md internal/actions/context.md internal/mobcommands/context.md internal/hooks/context.md .claude/skills/dogmud-authoring-content/SKILL.md .claude/commands/sketch-quest.md docs/PATCH_NOTES.md docs/roadmaps/TOUCH_ARC_ROADMAP.md docs/README.md
git diff --cached --stat
git commit -F - <<'EOF'
docs: 3n room nouns (#779)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 16: Ship

- [ ] Gate: `go build ./...`, `go test ./... -count=1` (usercommands unshuffled; touch tests shuffled), the gated root run (Starting point: `DOGMUD_BOOT_SMOKE=1 go test . -count=1`, which holds CI's boot smoke and the spine walk and quest 28 smokes), `go test ./modules/gmcp/ -count=1` with Task 8's three cost tests named, `tools/lint.sh`, `gofmt -l .` empty, `internal/guards/testdata/noun_pending_zones.txt` empty, Task 9's world test passing, and every Task 12 list 6b row that sends `look` to an exit marked by the owner (Task 14 Step 4b).
- [ ] A local server on a private port from the worktree (dogmud-playtesting: kill only by PID). Screenshots at phone width: the Market Square's text (typed client), Look's long press there, a room with a found hidden noun, the eleven-noun room (two pages). Saved in the main checkout's root as `3n-*.png`.
- [ ] **The punchlist for the owner and Malia** (the hands-on test before merge, owner 12-05), untracked in the main checkout's root as `touch-3n-punchlist.md`, in the shape of `_archive/notes/touch-3d-punchlist.md`: on a phone, a fresh character made with `new`, ordinary player steps only (no admin, teleport or spawn). Every line names a real room (its name as the player sees it, never only an id), the walk to it from where the step before ends, and what the player should see. The controller walks every line on the local server first and drops or replaces any it cannot reach as a new character; a step that needs an item says where a new character gets it. The lines, at least:
  1. **Newcomer room (6258):** the text reads "Dewey, your guide, stands close by"; `look guide` answers not-found; `look hands` gives the look lesson; Dewey's dialogue teaches `look dewey`.
  2. **Market Square:** the text's nouns are highlighted, each once; hold Look and tap each noun button: each shows that noun's text. A page with more nouns than fit shows a second page.
  3. **A noun named in full:** a two-word noun (a `look hearth marks`-style name) typed in full shows the noun, and the button does the same.
  4. **An apostrophe noun:** `look <name with 's>` and the same name without the apostrophe both reach it.
  5. **A renamed noun** (one of Task 13's ten, e.g. the watercress room): carry the item of that name (forage it there), tap the renamed noun's button: it shows the room noun, not your item; `look watercress` shows your item.
  6. **A floor item with a short name beside a noun** (the 6293 lamp oil case, if a new character can buy the bottle; otherwise another shipped pair from Task 9's 97-row log): drop it, `look lamp oil` shows the noun, the item's full name shows the item.
  7. **Your own item with a short name** where a room noun shares that word: `look <word>` shows the noun; typing more of the item's name shows the item (the patch note's advice).
  8. **A hidden noun:** search for it; once found, it appears in Look's list.
  9. **A dark room:** no noun is highlighted and Look's list has no nouns.
  10. **An idle message** that names a noun: it is highlighted when it appears.
  11. **A lockbox room:** one Lockbox button, not two.
  12. **A sideways phone** (or the S21): Look's long press shows the same nouns in the sideways column.
  13. **Regression, as in the 3d list:** Interact then Look, Get, Talk, Attack and Cast each still act as before.
  14. **Screen reader (optional, if Malia has one on):** a bare noun reads "Look at the loose stone"-style, and so does a possessive common noun ("Look at the jeweler's bench"); a capitalised one reads as written ("Look at Elgar's grave").

  Anything that shows a different thing than the line says is a finding: note the step and what was seen.
- [ ] Push, open the PR with `gh pr create --repo pruuk/DOGMud` (what players get, the review counts, Task 8's numbers, no closing keyword for #779 or #403), wait for green CI, run the hands-on device pass, then merge.

## Self-review against the spec

| Spec part | Task |
|---|---|
| One finder, full names only (article never lit, whole words, never inside a hyphenated compound or across any line break in the text, once, aliases as their target), before the wrap, tags balanced (kept with `util.SplitString`, retired with it by #1012, owner 2026-12-08); the three literal texts that split a noun reworded | 1, 2, 13 |
| One name form shared by the finder, the matcher, `NamedExactly` and the creature rule (`util.NounFold`/`NounNameForm`, `rooms.NameForm`) | 1, 4 |
| Callers: room text, noun text, item text, idle messages, reading order | 2, 3, 6 |
| 1.1 whole phrase first; own and floor items not named by `Name()` in full give way ("Noun wins", "Seems fine"); a name reached with or without its apostrophe; found hidden nouns in full; look, search and the unknown-verb fallback share one resolver (`FindLookNoun`, `NounNamedInFull`, `HiddenNounKnownTo`) | 4 |
| 1.2 one article on every noun line (`DropDoubledItemArticles` widened to the noun tag, plus search.go:237 and `Spot`) | 3 |
| Nouns sharing a container's, crate's or exit's name, or a creature's whole name, left out: one rule (`LookObjectBeforeNouns`, `NounShadowed`, `NounLeftOffDeck`) for the deck, the world test, the label guard and the report | 6, 7, 9, 10, 12 |
| Lit words reach their noun when typed (world assertion); no room noun is an item's full name ("renamed them", the 10 renamed) or an item's noun | 9, 13 |
| Typographic quotes and dashes beside a word read as punctuation | 1 |
| One room file pattern, one fit check, one world-data loader for the guards and the tools (`rooms.RoomFilePattern`, `buttons.FitsAsWritten`, `devtools.LoadNounWorldData`) | 6, 9, 10, 11, 12 |
| Every noun placed in its text, a left-out one included; left-out nouns that send `look` to an exit marked by the owner before ship | 10, 12, 14, 16 |
| `noun_labels` writers (web builder, admin `room noun`) out of scope by owner exception 2026-12-08, recorded on #377 | 15 |
| Other hand colours removed, `mobname`/`command` kept (one list, `KeptRoomTextTags`); hidden keys never renamed | 1, 10, 11, 13 |
| `GetDescriptionFormatted` deleted; one-highlighter guard | 2, 5 |
| Found hidden nouns unhighlighted in text; listed once found; reached by their key | 6, 7, 4 |
| Look's list: order, sight, line, aria ("the" rule, owner 2026-12-08), capitalised label, mark, screen reader, selector home, cost | 7, 8 |
| `noun_labels:`, space as the break, guard rules, no hand tags, authoring skill | 6, 10, 15 |
| Writing pass, renames with references, tag conversion, new nouns | 11, 12, 13 |
| Review whole or by sample, rulings file, leftovers only; the capitalised-match question (B minor 6) asked, not decided | 14 |
| Tests and hands-on; the gated root run wherever look, the deck or room data change | 1 to 11, 13, 14, 16 |
| Cross-session artifacts in `C:/tmp/dogmud-3n-reports/` | 9, 11, 12, 13 |
| N1 to N6 | 9; 8; 12; 12; 12; 15 |
