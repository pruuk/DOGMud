# guards: Package Documentation

## Overview

The repo-wide guard tests. Each one reads the whole source tree, the shipped
world data, or a golden, and fails the build when a rule the project depends
on is broken: rules a compiler cannot see and a loader does not enforce.

The package has no production code. `doc.go` exists only so the directory is
a package; every guard is a `_test.go` file. They all lived in the repository
root (package main) until they were moved here. None of them calls code in
package main.

## What lives here

- **Touch coverage** (`touch_coverage_guard_test.go`, #779 guard 2): every
  registered player command, modules included (read through
  `plugins.PendingUserCommands` and `aicompanion.PlayerCommandNames`, never
  registered), has exactly one row in `internal/buttons/coverage.yaml`: a
  home (with its pending touch plan, which fails once that plan's file is in
  `plans/completed`), a step 4 panel, or a typed-only reason. A can-fail test
  plants each fault. The admin-category guard's `registrations()` also reads
  a `RegisterCommand` whose handler is a field of a table's rows (the AI
  companion's `playerCommands`).
- **Source-scan guards.** Walk every non-test Go file under `internal/` and
  `modules/` (some walk the whole repo) with `go/ast`, `go/scanner` or a
  regexp, and fail on a forbidden call, a second copy of a shared body, or a
  send on the wrong category. Examples: `pool_mutation_guard_test.go`,
  `contest_floor_guard_test.go`, `sight_penalty_guard_test.go`,
  `token_engine_guard_test.go`, `refusal_phrase_guard_test.go`,
  `messaging_surface_guard_test.go`, `wrap_width_guard_test.go` (no fixed wrap
  width in production Go, and `WrapWidth` the only wrap reader of the saved
  `LineWidth`), `one_word_wrapper_guard_test.go` (no word wrapper outside
  `internal/messaging` unless allowlisted with its reason),
  `quest_given_ways_out_guard_test.go` (#940: every `RemoveItem` and `RemoveItemAt` call site is
  classified as consumed, replaced-in-place, quest-given-checked or
  not-a-leave, so a new way out cannot skip `actions.VanishQuestGiven`),
  `exit_lookup_guard_test.go` (#781: every unfiltered exit lookup,
  `Room.FindExitByName` or `actions.FindExit`, in `internal/` and `modules/`
  is registered per function with a count and a reason; a player path must
  use `Room.FindKnownExitByName` / `actions.FindKnownExit`, so a guess at an
  unfound secret exit reveals nothing; in `internal/usercommands`,
  `internal/actions` and `internal/parser` every read of an exit by its key,
  `GetExitInfo(...)` or `x.Exits[...]`, is registered the same way in
  `exitReadRegistry`; a file that does not parse is an error, never
  skipped; `TestExitLookupGuardCanFail` and `TestExitReadGuardCanFail` prove
  the scanners and the parse report fire),
  `client_type_guard_test.go` (the web client's and site's fonts,
  sizes and weights read the tokens in `gomud.css`), the
  `*_wrapper_guard_test.go` files
  (`drink_wrapper_guard_test.go` holds `TestQuaffWrappersDoNotReFork` and
  `TestFoodWrappersDoNotReFork`).
- **Content guards.** Read the shipped YAML under `_datafiles/world/dogmud`,
  directly or through the real loaders, and fail on content that would load
  but misbehave. Examples: `condition_notice_guard_test.go`,
  `shipped_narration_data_guard_test.go`, `shop_night_trade_guard_test.go`,
  `coulee_npc_light_guard_test.go`, `topic_manifest_test.go`.
  `exit_name_length_guard_test.go` walks the shipped rooms and mutators and
  fails on a named exit longer than `exit.MaxNameLetters` (owner ruling 18,
  2026-11-26: every exit name fits a deck button; compass words exempt).
  `material_catalog_guard_test.go` (CE-3 Stage 4) enforces the 6-tier crafting
  material catalog contract across `_datafiles/world/dogmud/items/materials-40000/`:
  `items.ValidateMaterialCatalog` metadata validity, tier value bands (`T1: 4-7g`
  through `T6: 4000-6000g`), `MaterialCategories` and non-utilitarian `StatBiases`
  completeness, strictly monotonic `Poor < Standard < Fine` `EffectiveValue()`,
  T6 Unique boss-only / non-shop / non-forage / max-qty-1 exclusivity, T1 raw
  material (`iron-ore`, `raw-hide`, `raw-flax`, `rough-timber`) pool reachability,
  100% legacy `ComponentTag` recipe satisfiability, (CE-M1 / CE-M3 Guard 7,
  `TestZoneGatheringWorldGuard`) 100% 48-zone `gathering:` coverage and catalog
  validation across all `zone-config.yaml` files, T1 starter reachability in
  `max_tier <= 2` zones, 100% gatherable T1-T6 reachability, `drop_only` and T6
  allowlist exclusivity across all 4 weather/night states, old-tech T5
  isolation to Crash Site Interior (all 7) and Eastern Highlands surface debris
  (3 tags), enabled-zone biome sanity via `forager.ForageBiomeDifficulty`,
  legacy quest-forage parity (`40069` in Pothole Coulee, `40059` in Stillwater),
  and gatherable `ComponentTag` completeness, and (CE-M2 Guard 8,
  `TestMaterialCatalog_CEM2LineupCompleteness`) T1-T5 gatherable/refined
  coverage, `refines_to` chains, unique component tags, no quality-prefix names,
  T6 `drop_only` pins, and `gather_condition` pins.
- **Goldens.** Record a rendered or computed output and compare it byte for
  byte: the lighting goldens (`lighting_*_golden_test.go`),
  `wrap_live_render_golden_test.go`, `m2_routing_guard_test.go`, and the
  80-column goldens of the narrow-form screens, `character_screens_test.go`
  (`-update-character-screens`), `looking_screens_test.go`
  (`-update-looking-screens`) and `notice_screens_test.go`
  (`-update-notice-screens`: mail, banners, auctions). Their files live in
  `testdata/` here. `notice_screens_test.go` imports `modules/auctions` for
  the auction's own data type and reads the module's templates through
  `withAuctionTemplates`.
- **Copy guards.** House style for player text: `prose_dash_guard_test.go`,
  `go_prose_dash_guard_test.go`, `copy_no_dash_test.go`,
  `prose_tag_spacing_guard_test.go`, `combat_idiom_guard_test.go`,
  `html_entity_guard_test.go` (no `&lt;`/`&gt;` in Go player text: ansitags
  decodes no entity, #690), `leaked_tool_text_guard_test.go` (no AI tool
  markup such as `parameter` or `invoke` tags in any data file the game
  serves; one leaked into `help serpents-edge`), and
  `coulee_dash_guard_test.go` (#375 phase 7:
  the Coulee pass's quests and the Coulee and antechamber dialogue and
  conversation files, read as parsed YAML so comments are never checked).
- **Help guards** (web client base plan 4). `help_markup_guard_test.go`
  (`TestHelpFilesStateTheirLayout`, with `TestHelpMarkupRulesCanFail` as its
  probe) holds every help template to the markers: unmarked text is paragraphs
  only (no gap of two or more spaces, no list marker, no command alone inside
  a paragraph, no change of indent without a line ending in `:`), `::rows`
  entries have a label and a gap and continue at the entry's text column,
  `::list` entries have a marker, and `::keep` lines fit the narrowest width
  the file is ever shown at (`helpShownWidth`: 80 for a page that has narrow
  forms, a form's own width when the page has a narrower form too, otherwise
  30). Narrow forms (`help/name.w42.template`) are checked as help files but
  are not topics.
  `help_render_guard_test.go` renders every help page through
  `usercommands.GetHelpContents` at 30, 42 and 80 (`TestEveryHelpPageFitsEveryWidth`,
  `TestHelpIndexFitsEveryWidth`), and `TestHelpLayoutKeepsEveryWord` checks no
  word is lost (`helpWordsKept` lets only a token wider than the line split;
  `TestHelpWordsCanFail` is its probe). `TestDumpHelpPages` writes every page
  at 30 and 80 to the folder in `HELP_DUMP` for a report and checks nothing.
  `template_width_guard_test.go` points its `help/` class at the render guard.
- **Template width guard** (`template_width_guard_test.go`, plan 5). No
  template is exempt from fitting: the `"wide"` class and `helpWide` are gone,
  and the `"raw"` class (text sent before a reader has a width) is empty. The
  map and lockpicking are the `"sized by its command"` class, held by their
  own tests in `internal/usercommands` (`TestMapRendersFitEveryWidth`,
  `TestLockRenderFitsEveryWidth`). The login templates are rendered through
  `inputhandlers.LoginTemplateAtWidth` at 30, 42 and 80, the connect splash
  and `goodbye` through their narrow forms, and `help/colors` and
  `help/map-examples` through their `.w42` and `.w30` forms. Form files are
  checked as forms, never as topics.
- **CI guard.** `ci_run_patterns_guard_test.go` checks every `go test -run`
  pattern in the CI action, the workflows and the Makefile names a real test
  in the package it targets.
- **Touch deck guards** (#779 plan 3a-2). `one_merchant_a_room_guard_test.go`
  holds owner ruling R23: no room's spawn list holds two shop mobs, and no
  merchant's wandering reaches another merchant's room (`maxwander + 1`
  exits, within its zone). `touch_label_guard_test.go` is guard 7's label
  half.
- **Touch combat guards** (#779 plan 3c). `prompt_nil_check_guard_test.go`
  (owner ruling O1): `users.StartPrompt` returns nil in a fight, so every
  call in `internal/` and `modules/` must be assigned to a name, tested for
  nil and returned on the next statement; a call anywhere else is flagged,
  and `TestPromptNilCheckProblems_CanFail` proves the check can fail.
  `touch_combat_move_order_guard_test.go` is spec guard 3's config half: the
  shipped `Touch.CombatMoveOrder` names only player special moves
  (`actions.PlayerMoves`), no Rhetoric verb, no repeat and no move that needs
  an item. `quest_command_issued_noun_guard_test.go` (owner ruling O14):
  quests key on the action, so no shipped quest trigger is `command_issued`
  with a `noun:`; it also counts quest 28's nine bare `command_issued`
  triggers, so an empty scan fails.
  `playable_species_moves_guard_test.go` (owner ruling O24): every
  `Selectable` species, as a bare character (no gear, mutations or items),
  has at least one `actions.PlayerMoves` verb `actions.MoveAvailable`
  allows, so Attack's moves level is never empty in a fight now that Break
  off is gone (O16); it fails when no `Selectable` species loads.
- **Touch Cast guards** (#779 plan 3e). `spell_button_words_guard_test.go`:
  every player spell has a one-word button of at most six columns, unique in
  its school. `spell_art_guard_test.go`: every school, Rhetoric move and
  player spell has its 64x64 glyph, and no stray PNG sits beside them.
  `touch_data_lists_guard_test.go` is spec guard 3's data half: every
  recipe's station is carried by some room, every player spell's school is
  one of the five Cast lists. `touch_label_guard_test.go` gains the spell
  words (one line, apart within a school), read from the spell data.
- **Inventory mark shapes** (#779 plan 3b-0a, owner 2026-12-10).
  `inv_mark_shapes_guard_test.go`: every word `items.Stack.Marks` can send
  (`SpoiledListTag`, `QuestGearListTag`) is a key of the panel's
  `INV_MARK_SHAPES` table in `webclient-pure.html`, so a renamed word never
  falls back to the plain dot unnoticed.
- **Room noun guards** (#779 slice 3n). They hold the owner's noun rulings,
  whose authority is `docs/worldbuilding/noun-label-rulings.md` (a noun is a
  thing in the room, never the room itself; never an exit or container of
  its room; never a spawned creature nor an item's full name; two nouns for
  one thing become one noun and an alias; dropping a noun never drops what
  the room says). Every check calls the game's own code, never a copy.
  `noun_highlight_guard_test.go` pins, per Go file, how many times the noun
  colour tag may be written: room text is lit only by `rooms.HighlightNouns`
  (`noun_find.go` is the one writer around room text).
  `noun_shadow_guard_test.go` (owner 2026-12-08, "exits and containers
  should never be room nouns") fails a noun or hidden noun of any zone that
  takes the name of its room's exit or container, by `Room.LookObjectOfKey`
  for a character who has found every secret; the pending list does not
  apply to a ruling. `noun_lines_world_test.go` checks that every noun
  button's line reaches its noun through look's chain
  (`Room.FindLookNoun` on `rooms.TrimLookFiller`), that no key is a spawned
  creature's name or an item's full name or item noun, and that every span
  the finder lights reaches its noun when typed. `noun_label_guard_test.go`
  checks each noun is placed (`Room.PlacedNouns`: named in the description
  or another placed noun's text, never an idle line alone), that its button
  text fits `buttons.NarrowestCellChars` by `buttons.FitsAsWritten`, that a
  written `noun_labels:` entry reaches its noun when typed
  (`buttons.TypedLabel`) and shortens its name (`rooms.ShortensName`), that
  no two buttons of a room match, and that room text holds no hand colour
  tag but those `rooms.IsKeptRoomTextTag` keeps. `noun_count_guard_test.go`
  (owner 2026-12-08, "Let's make the limit 5") fails a room of any zone
  with more than `maxRoomNouns` (5) nouns, counted by
  `Room.NounReadingOrder` (alias entries and hidden nouns do not count);
  the pending list does not apply to it. `noun_zones_test.go` is the
  two world checks' shared plumbing: the pending list
  (`testdata/noun_pending_zones.txt`, which only shrinks;
  `TestNounPendingZones_NoneIsClean` fails a clean zone still on it, and it
  holds no zone at merge), `NOUN_GUARD_ZONE=<zone>` for one zone,
  `NOUN_PENDING_FILE` for a scratch list, the room files by
  `rooms.RoomFilePattern`, and `loadNounWorldData`, a wrapper over
  `devtools.LoadNounWorldData` that pins the dogmud world and restores
  everything when the test ends. The one-wrapper guard allows
  `internal/rooms.WrapProse` (a YAML fold, not player text) by name.

A guard that walks or globs must prove its input is not empty (a floor on
files scanned, or a probe it must find), so a broken path fails instead of
passing on zero files. Keep that when adding one. Walk with
`util.WalkDirTolerant` or `util.WalkTolerant`, never a bare `filepath.Walk` or
`filepath.WalkDir`: other packages' tests remove temp folders under the repo
while a guard walks it (#953), and `tolerant_walk_guard_test.go` enforces this
for every `_test.go` file in the repo.

## How the tests find the repository root

`testmain_test.go` holds the package's `TestMain` and its one root helper:

- `TestMain` walks up from the test's working directory (Go starts it in
  `internal/guards`) to the directory holding `go.mod`, stores it in
  `repoRootPath`, and changes the working directory to it. The guards were
  written in the root, and the production loaders they call read paths
  relative to the working directory (`configs.ReloadConfig` reads
  `_datafiles/config.yaml`; the shipped config names the world as
  `_datafiles/world/dogmud`). Running from the root keeps every relative path,
  every allowlist keyed by a repo-relative path, and every loader meaning what
  it meant before the move, and a walk of `internal` or `.` still covers the
  whole repository.
- `repoRoot(t)` returns that root. A guard that used to build a path from its
  own location with `runtime.Caller` uses `repoRoot(t)` instead, since
  `runtime.Caller` now names `internal/guards`.
- `testdataPath(name)` names a golden in `internal/guards/testdata`. A bare
  `"testdata"` would resolve against the root.
- Like the root's `TestMain`, it points `CONFIG_PATH` at a scratch file and
  fails the package if the real `_datafiles/world/dogmud/config-overrides.yaml`
  was created or changed.

A guard that must skip its own file finds it with `runtime.Caller(0)`, not by
a name relative to the working directory.

## How to run them

```
go test ./internal/guards/
go test ./internal/guards/ -run TestPoolMutationGoesThroughThePrimitives -v
```

CI runs them in `go test -race ./...`. Run `go test . ./internal/guards/` as
part of every task gate: several guards are line-number allowlists over
production files (`condition_apply_path_guard_test.go`), so an edit anywhere
can turn one red.

Golden re-record flags, each only for a change whose diff shape is predicted
first (see each test's failure message):

```
go test ./internal/guards/ -run TestLightingDayCycleAcrossSampleRounds -update-lighting-daycycle -v
go test ./internal/guards/ -run TestLightingParityAcrossEveryShippedRoom -update-lighting-parity -v
go test ./internal/guards/ -run TestLightingBalanceSpread -update-lighting-balance-spread -v
go test ./internal/guards/ -run TestLightingFixtureDayCycle -update-lighting-fixture-daycycle -v
go test ./internal/guards/ -run TestLiveRenderedOutputSurvivesThePipeline -update-live-render -v
M2_RECORD_ROUTING=1 go test ./internal/guards/ -run TestM2RoutingIsFrozen
```

`TestPowerScoreTable` is opt-in: set `DOGMUD_POWERSCORE_TABLE=<file>`.

## What stays in the root

Tests that call code in package main stay in the repository root until that
code moves into a package (issue #663): the boot smoke tests
(`boot_smoke_test.go`, which CI runs by name with `DOGMUD_BOOT_SMOKE=1`),
`move_route_stamina_test.go`, `mapper_zone_routes_test.go` (with its golden
in the root `testdata/`), `main_dialogue_test.go`,
`boot_config_log_test.go`, `conversation_wiring_test.go`,
`world_unhandled_mob_command_test.go` and `bauble_sweep_test.go`. Three guards
stay with them because they share helpers with a root test:
`item_walker_guard_test.go` defines `sweepRoots`, which `bauble_sweep_test.go`
needs; `bauble_sweep_guard_test.go` uses `sweepRoots` and
`identifierGuardSkipDir`; and `identifier_word_guard_test.go` defines
`identifierGuardSkipDir`.
