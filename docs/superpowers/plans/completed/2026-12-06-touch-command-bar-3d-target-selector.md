# Touch command bar, plan 3d: one target selector for every button (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every touch button that acts on something reads its default target and its legal targets from one file, `internal/usercommands/touch_targets.go`, through one rule table and one selection function. Players see no change, except that enchanting one of two rings, wrists, weapons or shields asks which one. The Target button is dropped.

**Architecture:** A `targetRule` per button verb (or a constructor per family: spells, moves, enchant recipes) names the kind of thing it takes, the sight a room object needs, the game's own legality check, and a default rule. `(*interactScan).selectFor(rule)` reads the candidates of that kind from a per-build scan cache (one scan per kind, need and parameter), filters them by the rule's check, and picks the default. Labels are made only when items are built, never in the per-round top build. Three helpers (`selTapItem`, `selPickItems`, `selPickLevel`) turn a selection into buttons with Conviction Spike's behaviour, carrying both of today's press-time bindings (a room object's ref and sight, and a `Holds` check). Every provider is moved onto it one at a time, each move checked against a golden record of today's deck (labels, lines, bindings, keys, level shape) taken before any code moves, over a scene list widened first to the sight, player and container cases. Guards then keep every target list in the one file, every item stale once its object goes, every label naming its own object, and the top build free of label work.

**Tech Stack:** Go 1.25 (module `github.com/GoMudEngine/GoMud`), testify, `go/parser` for the one-home guard, guards in `internal/usercommands` and `internal/guards`; headless Edge (`tools/webshot/live-shot.js`) for the closing screenshots.

**Spec:** `docs/superpowers/specs/completed/2026-12-06-touch-target-selector-design.md` (owner approved 2026-12-06; rulings G1 to G7). It amends spec 3 (`2026-11-27-touch-command-bar-design.md`, sections 7.4, D14, D15, D23, D32, P14). Plans 3a-1 (#969), 3a-2 (#975), 3f (#980), 3c (#981) and 3e (#1000, #1002) built everything this plan moves.

**Review:** blind adversarial review (BAR), 2026-12-06. Round 1: two Opus reviewers (general; breakage and guards), 5 criticals and 20 important points. Round 2: two fresh reviewers, 10 criticals and 20 important points. Round 3: two fresh reviewers, 3 criticals and 13 important points. Each finding was checked against the code by the controller; the sections "BAR round 1" to "BAR round 3" at the end say where each is answered.

**Naming.** The candidate type is `candidate` (never `target`: `plantLevel` has a local `target`). Kinds are prefixed `tk`, defaults `df`, selector helpers `sel`.

**Branch.** Worktree `C:/tmp/dogmud-touch-3d`, branch `feature/touch-command-bar-3d` from `master` once the spec and plan PR has merged:

```bash
git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree add -b feature/touch-command-bar-3d C:/tmp/dogmud-touch-3d master
```

Record the worktree path in the session handoff (it keeps `C:/tmp/dogmud-touch-3d` alive through the sweep). Every commit below builds and passes its tests.

**Rules every task follows (brief every subagent on these):**
- Edit files with the Edit and Write tools only. No `sed -i`, no Python read-modify-write, no `>` into tracked files (`guard.py` H3).
- `git add` named paths only; never `-A`, `.`, `--all`, never `git commit -a` (H1). Never stash (H6). Never `--no-verify` (H2).
- No em or en dashes in code comments, docs, commit messages or player text. Player text follows the `dogmud-player-copy` skill.
- **This is a refactor. Behaviour must not move.** The golden test of Task 1 is the referee: a task may change `testdata/touch_deck_golden.txt` only where its step says so, and the diff is read line by line before the update is committed.
- **Moves are cuts, never copies.** A helper moved into `touch_targets.go` is deleted from its old file in the same commit (one package: its callers need no change). A new helper never takes the name of one that still exists.
- Every task that changes production Go runs `go test ./internal/usercommands/ ./internal/buttons/ ./modules/gmcp/ ./internal/guards/ -count=1` before its commit, and the touch tests shuffled (`go test ./internal/usercommands/ -run 'Touch|Targets|Enchant|Cast|Rhetoric|Attack|Interact' -count=1 -shuffle=on`): the whole usercommands package fails under `-shuffle` on master too (#974, found in Task 1), so the full-package shuffle waits for that fix (the cost guard lives in `modules/gmcp`, the finder-view guard in `internal/guards`). If the desktop stalls, add `-p 2`. `-race` cannot run on this machine (`CGO_ENABLED=0`, no gcc); CI runs every package but `internal/guards` under `-race` (`.github/actions/codegen-and-test/action.yml:114`), so the PR's CI is the race check.
- **The cost record.** Task 2 records today's allocations and bytes for every case of the cost guard (`TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck`; on master the worst case, "a caster, last cast a harmful spell", sits at 58 of 74 allocations and 11032 of 11920 bytes). Every later task reports each case's change in its commit message. A case that rises by more than 5% of today, or passes a ratio of 1.95, stops the task: reduce the cost or ask the owner. The guard's bound is never raised (feedback 11-22).
- A new test is trusted only after it was seen red: each new test has a sabotage step. Restore the exact line afterwards and re-run.
- Before every commit: `gofmt -l internal/ modules/ *.go` prints nothing, and `bash tools/lint.sh` reports `0 issues.` (godoclint wants a doc comment on unexported names too).
- New usercommands tests register `t.Cleanup(seedAllRegistries())`, never `defer cleanup()`.
- Commit messages through a quoted heredoc, ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Code in this plan was written against the source read on 2026-12-06 but never compiled. Where a step says "check first", read the named lines before pasting; where the compiler disagrees with a snippet, the compiler wins and the step's intent stands.

---

## Facts verified against source (2026-12-06, read on master at 118a654d7)

The spec's T1 to T15 stand, with T5 widened by U16. Added by the controller while planning and after BAR round 1:

| # | Fact | Source |
|---|---|---|
| U1 | `interactScan{ctx, user, room, combat, seen actions.Visible, labels}` is built by `newInteractScan(ctx)` with no memo; `attackScan` embeds `*interactScan` and is memoised under `"attack-scan"` by `attackScanOf`; `castScan` holds a `ctx` and reads `attackScanOf(ctx)` | `touch_interact.go:103-118`; `touch_attack.go:46-94`; `touch_cast.go:127` |
| U2 | Generic pick helpers today: `(s *interactScan) things(kind, need)`, `label(ref)`, `cellKey(th)`, `pick(things, need, verb, line)`, `oneOrPick(key, label, verb, things, need, line)`, `pickLevel(rest, things, need, verb, line)`, `lineFor(verb)`. `pick` and `pickLevel` are also called from `touch_attack.go:261, 263, 375`, `touch_cast_targets.go:295, 298, 300` and `touch_cast.go:563` | `touch_interact.go:141-214`; grep |
| U3 | Press-time builders: `carries(ref)` (backpack), `poolHolds(pool, ref)`, `carriedAnywhere(ref)` (backpack or bandolier), `findsItem(ref)` (identify), `inContainer(name, ref)`; `corpseOf(ref)` resolves a corpse ref through `Room.FindCorpseIndex` | `touch_interact_locks.go:184-200`; `touch_combat_context.go:305-310`; `touch_cast_targets.go:313-318`; `touch_interact_floor.go:42-50, 230` |
| U4 | The reads that build a target list in non-test touch files today: `.Things` (`touch_attack.go:65`, `touch_interact.go:154, 264, 326`, `touch_cast_targets.go:241, 259`), `Character.Items` (`touch_interact_locks.go:160, 186`, `touch_interact_trade.go:229`), `PotionItems`/`ComponentItems`/`GetAllWornItems` (`touch_cast_targets.go:215, 222`, `touch_combat_context.go:308`), `Equipment.WalkItems` (`touch_cast_targets.go:230`), `CarriedThrowables(` (`touch_attack.go:385`), `.Corpses` (`touch_cast_targets.go:190-202`, `touch_interact_floor.go:47`), `KnownExitsAt(` (`touch_interact_locks.go:37`), a container's `.Items` (`touch_interact_floor.go:214`), a corpse's `Loot.Items` (`touch_interact_floor.go:79`). `.Items` alone also names `LevelFace.Items` about 60 times in these files, so a guard must match the receiver, never the field name | grep of `touch_*.go` without `_test` |
| U5 | Moves: `moveItem` acts bare in a fight, names the combat target for an aimed-named move (`fire`) with `Need` full whatever the target is (a player included), opens the pick out of a fight when `aimTargets` lists anyone, else runs bare; Throw (`MoveAimItem`) always opens the throwables | `touch_attack.go:313-333, 345-381` |
| U6 | Attack's tap level in a fight lists `s.targets` with lines `target <ref>`; out of one, `attack <ref>` | `touch_attack.go:257-265` |
| U7 | Cast reads targets through `castScan.spellTap`, `targets`, `legalTarget`, `hasTargetLevel`, `raisableHere`, `holdsAnItem`, `helpTargets`, `raiseCorpses`, `identifyItems`, `targetLevel`; `touch_cast.go` calls them from `repeat` (321), `repeatOpens` (354-372), `Level` (471), `tapLevel` (491), `repeatLevel` (503), `spellItem` (626-636); the face path also reads `spellsReady`/`spellLit` (221-243). Rhetoric's Taunt reads `attackScanOf(...).oneHostile` and `.targets` (557-590); in a fight its item is bare with no long press, and its list is built only out of one (561, 578-580) | `touch_cast.go`, `touch_cast_targets.go` |
| U8 | `buttons.Walk(ctx, visit)` visits every top button and every level item to `MaxDepth` on **one** context, reading `v.Item` (never pressing a level item); production builds a fresh context per Open, Press and round. `walkScene` (guard 1) uses `uprightDeck` (`button_roundtrip_test.go:131`) and `CellChars = 6`; a sideways report is `sidewaysTestDeck` (`touch_combat_test.go:40`). `buttons.Open(ctx, id, seq, long) OpenResult` | `internal/buttons/walk.go:27-95`; `level.go:26`; `modules/gmcp/gmcp.ButtonPress.go:88, 182`; `gmcp.Buttons.go:269` |
| U9 | `touchScenes` holds 21 scenes (lines 47-204), each in room 1, where Bobrick (user 2, `@2`) and the Skeleton (100) always are (`usercommands_test.go:236-240`). None is dim or dark, none has an open container with contents, a companion, a fight against a player, a foe who left, a caster in a fight, a bow against two foes, or two rings. Helpers exist: `setLamp` (807), `addPlayer` (1013, Cordelia, user 3), `concealChar` (796), `putAsleep` (252), `engageFoe` (`touch_combat_guard_test.go:50`), `fightKit` (61); a companion is `mob.Character.Charm(userId, 10, "")` (`touch_cast_test.go:385-390`); `casterScene` already adds mob 101 | `touch_interact_guard_test.go` |
| U10 | Guard 1 (`TestTouchGuard_EveryInteractButtonRoundTrips`)'s `requireResolves` `craft` case reads `crafting.FindRecipeByName(rest)`, which fails on `Chrysalis-Bond ring#2`, and requires the item's key to equal the recipe id; typed `Craft` finds the recipe by shortening the words (`craft.go:95-104`), then strips the name for the specifier (`craft.go:360-368`). Craft is not a combat row (`touch_interact.go:97`), so it is never offered in a fight | `touch_interact_guard_test.go:482-494` |
| U11 | A golden-file pattern exists: an env var rewrites the fixture (`UPDATE_QUEST_FIXTURES=1`); guard 1 has `refPattern` for the four id forms (`touch_interact_guard_test.go:1115`) and `hideRef` (1161) removes a figure or corpse | `modules/gmcp/gmcp.Quest_builder_test.go:67-80` |
| U12 | `uuid.UUID` is `[16]byte`, comparable with `==`; `items.Item.UUID`; `items.NewItemUUID` at `items.go:78` | `internal/uuid/uuid.go:34`; `internal/items/items.go:44, 78` |
| U13 | An enchant test builds a worn item inline (`last_action_record_test.go:195-197`), with `ItemId > 0` and a `Spec` (`buildSlotCandidates` skips `ItemId < 1` and reads `GetSpec().Type`, `enchant_slot.go:157-162`); `items.Ring`, `Wrist`, `Offhand`, `Weapon` (`itemspec.go:123-131`). An enchant with `TimeRounds 0` completes at once through `completeCraft`, which ignores the slot; with `TimeRounds > 0` and an activity machine the craft records `CraftingData.TargetSlot` (`craft.go:400-410`) | `craft.go`; `last_action_record_test.go:181-215` |
| U14 | `classifyRecipe` does not read the slot: an enchant with nothing to enchant is `ready` or `missing` by materials only; a missing recipe's aria adds " (you lack the materials)" and dims | `craft.go:445-461`; `touch_interact_trade.go:200-207` |
| U15 | `context.md` sections for the touch deck: "The touch deck's combat state" (1247) and "The touch deck's Interact" (1348) | `internal/usercommands/context.md` |
| U16 | Items that carry **both** bindings today (Ref/Need and Holds): container contents (`touch_interact_floor.go:222-223`, Ref the container plus `inContainer`), Give's and Plant's second levels (`touch_interact_locks.go:237-238, 296-297`), Taunt (`rhetoricHolds`, `touch_cast.go:577, 588`), the spell tap and repeat items (`castable`, `touch_cast.go:511, 626`). A spell's **target level** items carry no `Holds`, except identify's (`findsItem`, `touch_cast_targets.go:295-304`). Items with an action aria and a figure `Ref`: the spell tap (aria `sp.Name`), Taunt ("Taunt"), the screen reader's Repeat (`touch_cast.go:510-519`), fire in a fight (no aria, `touch_attack.go:316-324`). Items with no object: exit locks (Ref "" and no Holds, `touch_interact_locks.go:79`), Rally and Warcry (Holds, no object) | the files named |
| U17 | `internal/guards/bauble_finder_view_guard_test.go` pins every `DisplayNameFor` call to a `path|function` site with an exact count. Touch sites today: `touch_attack.go|attackScan.throwables`, `touch_cast_targets.go|castScan.identifyItems`, `touch_combat_context.go|potionCandidate`, `touch_interact_floor.go|interactScan.containerContents`, `touch_interact_locks.go|interactScan.carried` | `bauble_finder_view_guard_test.go:72-91` |
| U18 | `VisibleLabels` "is built only when a level is built, never in the per-round top build (guard 9)"; the cost guard compares the build to Room.Info's check in room 9720 (one creature, one player) | `internal/actions/visible_labels.go:20-26`; `modules/gmcp/gmcp.RoomSight_test.go:32-61`; `gmcp.ButtonsCost_test.go` |
| U19 | `Corpse.ShorthandId()` is `""` for serial 0, and `FindRaiseCorpse(..., "")` falls through to a bare selection that can return a valid index; `raiseCorpses` skips `th.Ref == ""` | `rooms/corpse.go:39-42`; `actions/cast_raise_corpse.go:167-172`; `touch_cast_targets.go:260` |
| U20 | After a state change a press finds its item in the level as built now **by key** (`itemNow`, `level.go:226`; spec 3 section 6 amendment of 2026-12-05) | `internal/buttons/level.go` |
| U21 | `oneHomeViolations` already exists (`button_home_guard_test.go:74`); shortcut-kind string constants are named `kindCancel`, `kindContextual`, `kindCombatMove`, `kindStand` | grep |
| U22 | `docs/README.md` lists Go files, `touch_cast_targets.go` among them (row 275) | `docs/README.md` |
| U23 | Moves: `MoveAimNone` (venom-coat, cocoon) always runs bare; move and Throw arias use `m.Label` (`touch_attack.go:367, 375`) | `internal/actions/player_moves.go:55-56` |
| U24 | Per-round top build: `moveProvider.Face` calls `moveItem(...).Opens` for up to four Side moves (`touch_combat.go:128-130`); the Cast face runs `repeatOpens`, `spellsReady` (which walks the `SpellBook` map and stops at the first ready spell, `touch_cast.go:224`), `spellLit`, `spellTap`; in a fight a harmful repeat reads nothing (`touch_cast.go:364`). `newInteractScan` reads `ctx.Visible()` when built (`touch_interact.go:116`) | the files named |
| U25 | The `buttons` package keeps per-user state outside the user record: the cell memo, settled fight moves (`fight.go`), last cast and last craft (`lastaction.go`); `buttons.Forget(userId)` (`buttons.go:161`) clears it. `seedAllRegistries` (`usercommands_test.go:115`) is where a test's registry cleanups live; `getTestUserAndRoom` registers none | the files named |
| U26 | A Go closure's `runtime.FuncForPC` name carries the chain of functions it was inlined into (`pkg.caller.builder.funcN`), and the chain changes with inlining flags (checked by both round 2 reviewers on go1.25.7); the builder's own name is the segment before `.funcN` | scratch programs |
| U27 | `containButtons` recovers a provider panic and logs it once (`modules/gmcp/gmcp.Buttons.go:213`); `testing.Testing()` reports a test binary | the file named; Go 1.21+ |

### Corrections to the spec

| Spec | Now |
|---|---|
| 4.1's exported names (`TargetRule`, `Select`, `Selection`, `Target`) | Unexported (`targetRule`, `selectFor`, `selection`, `target`): nothing outside `usercommands` calls them (H1) |
| 4.1's kinds and defaults | Kinds are `targetKind` constants prefixed `tk` (U21 holds the `kind` prefix); named for the lists they replace (`tkFoe`, `tkAlly`, `tkConsider`, `tkLookable`, `tkContainerContent` added). Defaults prefixed `df`; two more, both today's behaviour: `dfCombatTargetNamed` (fire names the combat target, U5) and `dfBareIfOnly` (one enchant slot sends the bare `craft <Name>`, spec 4.3) |
| 4.1's `Target` binding | The type is `candidate`; it carries both bindings (U16): Ref and Need for a room object, Holds for anything else, and both where today's item has both |
| 4.1's slot `Ref` `ring#2` | A slot item has **no** `Ref` (`itemSeen` would filter it, `level.go:105`); `ring#2` is only in its line |
| 4.5's golden test | Also records bindings, keys and level shape, canonicalises refs by meaning, runs on fresh contexts too, and covers the added scenes of Task 1 |
| 4.3's slot item key | The item's UUID, never `ring#N` (U20: a key that names a position would let a press after a state change land on another ring); `ring#N` is only the line |

## Asked of the owner before building

| # | Question | Answer | Tasks |
|---|---|---|---|
| Q1 | The only thing a player can see change is the slot pick, and a fresh character cannot reach it (it needs an enchant recipe, its materials, an enchanting circle and two rings). Which test before merge? | Owner, 2026-12-06: "Malia and I can do a quick manual regression pass as part of the plan. Please add that and provide a short punchlist." Task 12 holds the punchlist; the controller adds headless screenshots of the two-ring pick from the test server | 12 |

The owner stopped the review after round 4 ("stopping now is fine") and approved the plan ("The rest of the plan is approved"), 2026-12-06.

## Decisions taken without asking (this plan)

| # | Decision | Why | If wrong |
|---|---|---|---|
| P1 | The worn-slot list adds one `DisplayNameFor` call to the finder-view guard's `touch_targets.go|interactScan.eachCandidate` site (its count goes up by one), with the reason "the player's own worn items' names on their own enchant pick, sent to that player alone" | Identify's list already names worn items the same way (U17); no new reader sees a name | Label slots by slot ("Ring 1") instead |
| P2 | Two-pick rows (Give, Plant), rows with their own aria shape (container contents: "Take X from the Y"), and items with an action aria (the spell tap, Taunt, Repeat, a move) build their items from the selection in the caller, not through `selPickItems` or `selTapItem` | Their shapes are rulings (spec H3); the selector owns what is listed and the default | |
| P3 | Move rules are built once at package init from `actions.PlayerMoves` (a fixed list); spell and enchant rules are built when a level or item needs them, never on the face path | Cost (BAR round 2) | |
| P4 | Face paths (Attack's face, `moveProvider.Face`, the Cast face; Interact's face reads nothing) never call `selectFor` or build a list; they read `countOf`, `listed`, `hostileCount` and `oneHostileRef` through the allocation-free iterator | Cost: the round build has under 900 bytes of room in its worst case | |
| P5 | A rule-name mismatch panics in a test binary and logs once otherwise (`testing.Testing()`, U27) | A production panic would freeze that player's deck every round | |
| P6 | With two rings and missing materials, Craft opens the slot level whose items are dimmed with " (you lack the materials)"; the refusal comes one tap later than today | The level is how the slot pick works; a dimmed item already explains | Skip the level when materials are missing |
| P8 | The cost guard gains a per-creature slope case, never an eight-creature case | Round 3 measured master: the round build exceeds the bound with three or four creatures in room 9720 (6 allocations and 400 to 1000 bytes per creature; Room.Info's check does not grow). That is today's behaviour; a slope case pins today's growth without raising or loosening any bound | Whether the bound itself should scale with figures is #1005, not this plan |
| P7 | No parallel-build race test | Deck builds and presses run on the main loop (`fight.go:65-70`); a parallel test models no production path; CI's `-race` covers the tests that exist | Add one |

## File structure

| File | Change | Responsibility |
|---|---|---|
| `internal/usercommands/touch_targets.go` | create | rule types, candidate scans and their cache, `selectFor`, the item helpers, every press-time builder, every rule and rule constructor |
| `internal/usercommands/touch_targets_test.go` | create | one table test per default rule; memo and rule-name tests; enchant slot tests |
| `internal/usercommands/touch_deck_golden_test.go` | create | the golden record (one shared and one fresh-context walk) |
| `internal/usercommands/testdata/touch_deck_golden.txt` | create | the record |
| `internal/usercommands/touch_targets_guard_test.go` | create | the one-home AST guard, the stale-item guard, the label-names-its-ref guard, the top-build-makes-no-labels guard, the face-scans-no-more guard |
| `internal/actions/visible_here.go`, `visible_labels.go` | modify | two test counters (`VisibleHereCalls`, `VisibleLabelsCalls`), Task 2 |
| `internal/usercommands/touch_interact_guard_test.go` | modify | Task 1's added scenes; `requireResolves` reads a slot through the shared craft parse |
| `internal/usercommands/craft.go` | modify | `parseCraftInput(rest) (*crafting.RecipeSpec, string)`, the recipe-and-specifier parse Craft and the guard share |
| `internal/usercommands/touch_interact.go`, `touch_interact_floor.go`, `touch_interact_locks.go`, `touch_interact_trade.go` | modify | rows call `selectFor`; their list functions go |
| `internal/usercommands/touch_attack.go`, `touch_combat.go`, `touch_combat_context.go` | modify | Attack, moves, Throw, the combat cells' bindings |
| `internal/usercommands/touch_cast.go` | modify | spells and Taunt read `spellRule` selections; `spellTap` moves here |
| `internal/usercommands/touch_cast_targets.go` | delete | (spec H2) |
| `internal/guards/bauble_finder_view_guard_test.go` | modify | sites follow the moved functions (Tasks 2 to 5), one new site (Task 9, P1) |
| `internal/usercommands/context.md`, `internal/buttons/context.md`, `docs/README.md`, `docs/PATCH_NOTES.md` | modify | Task 10 |

---

### Task 1: Widen the scenes, then take the golden record

Taken on unchanged code. Every later task is checked against it.

**Files:** modify `internal/usercommands/touch_interact_guard_test.go`, `internal/buttons/walk.go` (`WalkFresh`, a parameter on the one walk); create `internal/usercommands/touch_deck_golden_test.go`, `internal/usercommands/testdata/touch_deck_golden.txt`.

- [ ] **Step 1: Add scenes** to `touchScenes`, each with `offers` for the lines it exists to cover, built from the helpers in U9. Check each helper's signature first.

| Scene | Setup | Covers |
|---|---|---|
Bobrick (`@2`) and the Skeleton (100) are in room 1 in every scene (U9); scenes build on them.

| Scene | Setup | Covers |
|---|---|---|
| "a dim room with a creature and two players" | `talkative(t, 100)`, `addPlayer(t, room)` (Cordelia beside Bobrick), a corpse (as "two corpses" adds one), `knowsShippedSpells(t, u, "heal")`, `setLamp(...)` to `SightShapes` | B40 cell keys, "Figure #N" labels, shapes in Attack, Consider and the ally list, Look's corpse at shapes, Talk and Give gone (they need full sight, `touch_interact_locks.go:203`) |
| "a lit room with two players" | `addPlayer(t, room)`, one carried item | Give's people order (creatures then players) at full sight |
| "a pitch-dark room" | `setLamp(...)` to `SightNone` | the empty lists and dims in the dark |
| "an open chest with two items" | `r.Containers = {"wooden chest": {Items: [two items]}}` | container contents' Ref plus `inContainer` |
| "a companion" | `addSkeleton(t, r, 101)`, `mobOf("#101").Character.Charm(u.UserId, 10, "")`, `knowsShippedSpells(t, u, "heal")` (not `casterScene`, which adds 101 itself, U9) | the ally list's creature half, Attack never listing it |
| "a fight against a player with a bow" | `fightKit`, then the combat target set to Bobrick (`@2`; set it as `fightKit` sets the Skeleton: check `foeHeldBy` and the character's aggro setter first) | fire's line naming `@2` (U5) |
| "a caster with a bow in a fight with two foes" | `casterScene`'s spells and `fightKit`'s bow, the fight with Skeleton 100 and a second hostile creature (`addSkeleton(t, r, 102)`, `makeHostile(t, 102, true)`, `engageFoe(t, u, 102)`: a fresh Skeleton is calm) | in-fight spell taps and their long press (`bareRef`), fire's long press, Taunt bare with none (U7); `offers` include `fire #`, `cast conviction-spike`, `taunt` |
| "a foe who left" | `fight`, `engageFoe(t, u, 100)`, `holdLoadedBow(t, u)` (without it a fixture player has no moves), then `room.RemoveMob(100)` with `t.Cleanup(func() { r.AddMob(100) })` as "an empty room" does | fire with its combat target gone: no `fire` line offered, the move cell's `Press(false).OK` false (asserted in the scene) |
| "an enchanter with two rings" | `twoRingScene` (below) | the enchant recipe before and after Task 9 |

`twoRingScene` registers recipe `t-bond` (`Name: "Test Bond"`, `Skill` an enchanting skill the user has at the recipe's minimum, `Station: enchantingCircle`, `EnchantType: "fire"`, `TargetType: "ring"`, `TimeRounds: 2`, one ingredient the player carries), sets `r.Station = enchantingCircle`, `u.Character.Activity = activity.NewMachine()` (as `casterScene` does), and wears two rings inline as `last_action_record_test.go:195-197` builds a blade (U13): `Equipment.Ring` "copper ring" and `Equipment.Ring2` "silver ring", each with its own `ItemId > 0`, a `Spec` of `Type: items.Ring`, and `UUID: items.NewItemUUID()` (check the signature at `items.go:78`). Cleanups restore all of it. Its `offers` today: `craft Test Bond`.

Each scene's step proves it reaches its branch: its `offers` name a line only that branch makes. **Sabotage:** route `moveItem` through a list-based long press (give fire a `LongSub` in a fight); the two-foe scene's record changes.

Run `go test ./internal/usercommands/ -run TestTouchGuard -count=1`: green (guard 1 walks the new scenes on today's code). A scene whose `offers` does not hold is built wrong; fix the scene, never the guard.

- [ ] **Step 2: Each scene starts clean.** Each golden scene starts with `buttons.Forget(u.UserId)` (U25: the cell memo, settled fight moves and last cast and craft live outside the user record), then asserts the premise the shared user 1 needs: an empty backpack and bandolier unless the scene fills them, the special-move timer free, `forage` ready. A test elsewhere that leaves state behind is fixed by a reset in `seedAllRegistries`' cleanup (U25), never in the golden test. `TestTouchDeck_GoldenIgnoresLeftovers`: seed a stale level cell memo (`buttons.Open` on a level in another scene; `Walk` clears its own on exit, `walk.go:52`) and a settled fight move for user 1, then run one scene's golden walk: it equals the record.

- [ ] **Step 3: Write the golden test.**

```go
package usercommands

import (
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// The golden record of the touch deck (#779 plan 3d, Task 1): every
// touchScenes scene, upright and sideways, walked to MaxDepth, every
// button written as one line with its bindings. Plan 3d moves every target
// list into touch_targets.go and promises players see no change; this
// record, taken before any code moved, is the referee. Regenerate with
//
//	UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden
//
// and read the diff line by line before committing it.

const touchGoldenPath = `testdata/touch_deck_golden.txt`

// goldenNames maps each object a scene holds to a name that means the same
// on every run: a figure or corpse by its kind and its place in what the
// player sees (Visible's order), a carried, bandolier, worn or container
// item by its pool and index. Ordinals in labels ("Skeleton #2") and slot
// specifiers ("ring#2") are left alone: they are what the player reads.
func goldenNames(u *users.UserRecord, r *rooms.Room, v actions.Visible) map[string]string {
	out := map[string]string{}
	for i, th := range v.Things {
		if th.Ref != `` {
			out[th.Ref] = fmt.Sprintf(`<%s:%d>`, th.Kind, i)
		}
	}
	pool := func(name string, its []items.Item) {
		for i := range its {
			// An empty slot (ItemId < 1) has ShorthandId "", and an inline
			// test item a nil UUID ("0"): mapping either would rewrite every
			// line (items.go:586-589, uuid.go:91-95).
			if its[i].ItemId < 1 {
				continue
			}
			n := fmt.Sprintf(`<%s:%d>`, name, i)
			out[its[i].ShorthandId()] = n
			if !its[i].UUID.IsNil() {
				out[its[i].UUID.String()] = n // a slot item's key (Task 9)
			}
		}
	}
	c := u.Character
	pool(`pack`, c.Items)
	pool(`bandolier`, c.PotionItems)
	pool(`bag`, c.GetComponentBagContents())
	pool(`worn`, c.GetAllWornItems())
	for name, ct := range r.Containers {
		pool(`in:`+name, ct.Items)
	}
	return out
}

// canonical replaces each id in s by its name, longest id first, so an id
// inside another (a uuid inside its ShorthandId, corpse!9 inside corpse!91)
// never wins by map order.
func canonical(s string, names map[string]string) string {
	ids := slices.Collect(maps.Keys(names))
	slices.SortFunc(ids, func(a, b string) int {
		if len(a) != len(b) {
			return len(b) - len(a)
		}
		return strings.Compare(a, b)
	})
	for _, id := range ids {
		if id != `` {
			s = strings.ReplaceAll(s, id, names[id])
		}
	}
	return s
}

// funcSuffix matches a closure's place in its builder (".func3", ".func3.1").
var funcSuffix = regexp.MustCompile(`\.func\d+(\.\d+)*$`)

// holdsName names a Holds func by its builder alone ("carries"): FuncForPC
// prefixes the chain the builder was inlined into, which changes when a call
// site moves or the flags change (U26), so only the segment before .funcN is
// kept. "-" for none. What the check does is recorded beside it (holdsNow).
func holdsName(h func(*buttons.Context) bool) string {
	if h == nil {
		return `-`
	}
	full := funcSuffix.ReplaceAllString(runtime.FuncForPC(reflect.ValueOf(h).Pointer()).Name(), ``)
	return full[strings.LastIndex(full, `.`)+1:]
}
```

Then `goldenDeck(t, sc, deckName, deck, fresh bool) string`, which builds the scene as guard 1 does (U8), computes `names` once from the scene's `ctx.Visible()`, and walks:

- with `fresh == false`, `buttons.Walk(ctx, ...)`;
- with `fresh == true`, the same walk on `ctx.Fresh()` per level: add to `internal/buttons/walk.go` a `WalkFresh(ctx, visit)` that is `Walk` with each `buildLevel` given `ctx.Fresh()` (one shared function with a `fresh bool` parameter, never a second copy of the walk).

Each visit writes one line: `root depth path cell label aria icon kind home dim warn long opens longOpens` from `v.Button`; for a level item also `key ref need holds holdsNow line stay` from `v.Item` and the level (`holdsName`; `holdsNow` is the Holds result on `ctx.Fresh()`, "-" without one; `v.Level.Stay`), plus the level's `Back` label and `More` (paging) once per level; for a top button that runs a line, the `Press(false)` line, and for a top button with `Long` and no `LongOpens`, the `Press(true)` line too. Every string field passes through `canonical` and is written with `%q` (labels carry `\n` from `ShortLabel`). The record holds the **shared walk only**, once per scene and deck; `TestTouchDeck_Golden` builds the fresh walk in memory and requires it to equal the shared walk exactly (a level that leans on what the top's face left in the memo fails here). What a Holds refuses is the stale guard's job (Task 2 step 1), per binding.

`TestTouchDeck_CanonicalIsStable`: `canonical` of a line holding a ShorthandId, its bare UUID, `corpse!9` beside `corpse!91`, and a `0` beside a nil-UUID item in the pools, run 20 times, gives one result, with no raw id left and the `0` untouched. `TestTouchDeck_HoldsNameIsTheBuilder`: `holdsName(carries("x"))` is `carries` both from a direct call and from inside a closure.

Check first: the field names on `buttons.Level` (`Back`, `More`, `Stay`), `Visit` (walk.go:13-25) and the top button's `Warn`; the import list above is a start, the compiler settles it.

- [ ] **Step 4: Generate and check, in the full package.** `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`, then `go test ./internal/usercommands/ -count=1 -shuffle=on` three times (three seeds): green each time. Read the record: every scene appears once per deck kind, holds names are bare builder names (`carries`, `inContainer`), no raw uuid or `#<digits>` mob id survives except in labels. Also run the record check once with `-gcflags=all=-l` (inlining off, as CI's `-race -coverprofile` may change it): green.
- [ ] **Step 5: Sabotage, three ways,** each restored after: change `Talk to` to `Talk with` in `talkLevel` (a label); drop `Holds: inContainer(name, ref)` in `containerContents` (a binding: the open-chest scene's line changes); swap the order of the two figures in `considerThings` at shapes (order: the dim scene changes). Each fails.
- [ ] **Step 6: Commit** `test(touch): widen the touch scenes and record every deck before the target refactor (#779 3d)`.

### Task 2: The guards, on unchanged code

Written now, on unchanged code, so each move is checked by them too. Its only production change is two test counters in `internal/actions` (Task 1 added `WalkFresh`).

**Files:** create `internal/usercommands/touch_targets_guard_test.go`; modify `internal/actions/visible_here.go`, `visible_labels.go` (counters), `modules/gmcp/gmcp.ButtonsCost_test.go` (the slope case, P8).

- [ ] **Step 1: Every binding goes stale once its object goes.** `TestTouchGuard_EveryLevelItemGoesStale`: for each scene, walk the deck; for each pressable level item, **once per expected binding**, in a fresh copy of the scene: open its level (`buttons.Open` down its path, through a small `openPath` helper written here), remove that binding's object, and require `buttons.Press(ctx.Fresh(), id, false).OK == false`. **The expected bindings are worked out from the item's text, never from its `Holds`** (a dropped `Holds` must leave an expected binding behind so the press goes through and the guard goes red): its `Ref`; every pool id (`goldenNames`' carried, bandolier, component, worn and container pools) found in its `Line` or `Key`; and, for an item under Craft, the recipe of its path. Removers: a `Ref` by `hideRef` (figure or corpse, extended to containers); a pool id by removing the item by uuid from its pool; a recipe by deleting it from the character's known recipes (`HasRecipe` then fails in every scene, the Walking Chrysalis one included, where no station is involved, `actions/craft.go:115-123`). Separately, every `Holds` present must have its `holdsName` in a **closed list** of known builders (`carries`, `carriedAnywhere`, `findsItem`, `inContainer`, `recipeHolds`, `wornHolds`, `bothHold`, `castable`, `rhetoricHolds`): **an unknown builder fails the test**. Items with no expected binding (U16: exit locks; Rally, Warcry, spell and Taunt items, whose checks name no removable object) are skipped by a named list with reasons. **Sabotage, three ways:** drop `Holds` from Give's second level (fails on the carried item's binding, not the person's); drop `Holds` from a container content item (fails on the item, not the container); give a scratch item a Holds from a builder not in the map (fails as unknown).
- [ ] **Step 2: Every pick names its own object.** `TestTouchGuard_FigureLabelsMatchTheirRef`: the scope is **items keyed by their object**: a level item with a figure or corpse `Ref` whose `Key` is that `Ref`, or, for a figure seen as a shape, whose `Key` is its `VisibleLabels` name (B40 cell keys). For each, `v.Item.Label` (never `v.Button.Label`, which is cut to six characters, `level.go:150`) equals `actions.VisibleLabels(user, room, ctx.Visible())[Ref]` after `distinctLabels`' numbering. Items keyed otherwise (action rows such as Talk or Loot with one thing, Buy rows, Plant's item level, Assess and Salvage, the spell tap, Taunt, Repeat, fire) are out of scope by that rule, with no list to keep. **Sabotage:** in `pick` (`touch_interact.go:188`) label every item from `things[0]`; it fails.
- [ ] **Step 3: The top build makes no labels and scans no more.** Add test counters `actions.VisibleLabelsCalls` and `actions.VisibleHereCalls` (`atomic.Int64`, incremented by `VisibleLabels` and `VisibleHere`, documented as test-only). `TestTouchGuard_TheTopBuildMakesNoLabels`: for **every** scene and deck (the dim scene is where `cellKey` calls `label`, `touch_interact.go:176-180`), `buttons.BuildTop(ctx)` leaves `VisibleLabelsCalls` where it was. `TestTouchGuard_TheTopBuildScansNoMore`: for each scene and deck, pin how far one `BuildTop` raises `VisibleHereCalls` on today's code (at most one, `ctx.Visible()` memoises). From Task 3 on, also pin `interactScanOf(ctx).scans` per scene and deck after one `BuildTop` (the candidate scans the face makes: `VisibleHere`'s memo hides extra `HostileTo` and `CheckPlayerHarm` passes); Task 3 records them and later tasks may lower a number, never raise one. **Sabotage:** call `s.label(th.Ref)` in `newAttackScan`; the first fails. Build a second `actions.VisibleHere` in `castScan`; the second fails.
- [ ] **Step 4: The cost record.** Run the cost guard with `-v` and write each case's allocations and bytes into the plan's progress notes (the handoff) and the commit message: the baseline every later task is measured against (Rules). Add `TestButtonsWatch_TheRoundBuildGrowsNoFasterPerCreature` to `modules/gmcp/gmcp.ButtonsCost_test.go` (P8): for the free top and "a caster, last cast a harmful spell", measure allocations and bytes with one and with four creatures in room 9720, and require the difference to be no larger than today's (pinned with the numbers measured now, each a constant with the date). The face reads through the allocation-free iterator (Task 3 item 4) and the wrappers build today's types straight from it, so the slope should not move; if a task raises it, the Rules' stop applies (reduce the cost or ask the owner), never a re-pin. **Sabotage:** add one allocation per candidate in `newAttackScan`; it fails.
- [ ] **Step 5:** All green on today's code. Commit `test(touch): stale bindings, picks that name their object, a lean top build (#779 3d)`.

### Task 3: The selector

**Files:** create `internal/usercommands/touch_targets.go`; extend `touch_targets_test.go`; modify `touch_interact.go` (the scan's memo fields and its constructor), `touch_attack.go`, `touch_cast.go`, `touch_cast_targets.go`, `touch_interact_floor.go`, `touch_interact_locks.go`, `touch_combat_context.go` (the helpers cut out of them), `internal/guards/bauble_finder_view_guard_test.go` (sites follow the cuts).

- [ ] **Step 1: Failing tests first** (`touch_targets_test.go`), one per default rule plus the memo, each building a room with the U9 helpers and a **test-local rule literal** (`&targetRule{name: "t-only", kind: tkFloorItem, deflt: dfOnlyOne, line: lineFor("get")}`): Task 3 uses no rule a later task declares. Bobrick (`@2`) is always present (U9): a test that needs no player hides him with `hideRef`.

| Test | Setup | Expect |
|---|---|---|
| `TestTargets_OnlyOne` | one floor item; then two | one: `def` is it, `selTapItem` acts (Line `get <ref>`, Key the ref, no `LongSub`); two: no `def`, it opens |
| `TestTargets_OneHostile` | one hostile Skeleton plus one peaceful creature; then two hostile | the hostile one, `LongSub` set; two: no default |
| `TestTargets_FoeElseOneHostile` | in a fight with Skeleton 100, a second creature here; then only the foe | `bare`, the bare line, `LongSub` set; only the foe: no `LongSub` |
| `TestTargets_GameAims` | a `tkFoe`, `dfGameAims` rule in a fight; out of one with two creatures | in: `bare`; out: no default, opens |
| `TestTargets_CombatTargetNamed` | a `dfCombatTargetNamed` rule in a fight with the Skeleton; in a fight against Bobrick | `def.ref` `#100` (Need full); `@2` with Bobrick absent from the list (a player at full sight is never in `tkFoe`): `selTapItem` still acts on `@2` |
| `TestTargets_Self` | a `tkAlly` rule with Bobrick hidden; with him | `bare`, list "You" only (aria "... yourself"), no `LongSub`; with him, `LongSub` |
| `TestTargets_BareIfOnly` | a `dfBareIfOnly` rule over `tkCarried` with one carried item; two (the selector's logic is kind-blind; Task 9 tests the worn kind) | one: `bare`, `bareRef` the item, no `LongSub`; two: no default, opens |
| `TestTargets_None` | two creatures, a `dfNone` rule; none | no default, opens; none: `ok` false |
| `TestTargets_OneScanPerKind` | three test-local rules of kind `tkFoe`, need shapes, different names and defaults, on one scan | `s.scans` rose by one |
| `TestTargets_RuleNameClash` | two test-local rules with one name and different kinds | `selectFor` panics in a test binary (P5) |
| `TestTargets_FaceCounts` | the scenes of `TestTargets_OneHostile` | `s.hostileCount()`, `s.countOf(candKey{tkFoe, shapes, ""})` and `s.listed(...)` match the selection's, and building them ran no `selectFor` (`s.sels` empty) |

Each later task adds the tests for the rules it declares: `TestTargets_RuleNamesAreUnique` (every package-level rule var and the constructors' names for two ids each) is written in Task 4 and extended in Tasks 5, 6 and 9.

Run: they fail to compile (no `selectFor`).

- [ ] **Step 2: Write `touch_targets.go`.** The header comment:

```go
package usercommands

// Targets on the touch deck: the one home (#779 plan 3d; spec
// docs/superpowers/specs/completed/2026-12-06-touch-target-selector-design.md).
//
// Every touch button that acts on something reads its target here. A
// targetRule says what kind of thing the button takes (targetKind), the
// sight a room object must be seen at, which candidates the game would
// accept (legal: the command's own check, never a copy of it), and the
// default target (defaultRule). selectFor returns the selection: the
// default, if any, and every legal target. A button turns it into items
// with selTapItem, selPickItems and selPickLevel, so every button behaves
// as Conviction Spike does (owner, 2026-12-06):
//
//   - a tap acts on the default;
//   - with no default, a tap opens the list;
//   - a long press opens the list when it holds a choice the tap does not make;
//   - with nothing legal the caller greys or hides the button, as it did before.
//
// Cost: candidates are scanned once per build per (kind, need, param) and
// selections memoised per rule; labels are made only when items are built
// (selPickItems, selTapItem), never by selectFor, so a round's top build
// makes none (VisibleLabels, guard 9).
//
// To add a button that acts on something: declare its rule below (or a
// constructor for a family, as spellRule, moveRule and enchantRule are),
// call selectFor, and build its items with the helpers. Never read what is
// here, what the player carries or wears, in another file:
// TestTouchTargets_OneHome fails.
//
// Typed commands keep their own defaults for now (owner, 2026-12-06:
// "Buttons only for now"); #1004 extends this to them.
```

The types:

```go
// targetKind is what a rule's candidates are.
type targetKind int

const (
	tkFoe                targetKind = iota // Attack's list (B40): every shape; at full sight creatures CheckPlayerHarm allows, hostile first; never a player at full sight
	tkAlly                                 // the player ("You"), then every shape, every player seen, creatures HelpSingleMobAllowed allows (M12)
	tkCreature                             // creatures seen at the rule's need
	tkPerson                               // creatures, then players, seen clearly (give)
	tkConsider                             // creatures at any sight, players only as shapes (B40)
	tkLookable                             // figures by name, corpses at a shape, floor items, containers; each with its own need
	tkCorpse                               // corpses made out at least as shapes, as Corpse and Loot list them today (a serial-0 corpse included: only the raise rule refuses an empty ref, U19)
	tkFloorItem                            // floor items seen clearly
	tkContainer                            // containers seen clearly; label CapitalizeStart(name), key and aria the name
	tkContainerContent                     // the items in container param, Ref the container, Holds inContainer
	tkLock                                 // the locks on containers and known exits
	tkCarried                              // the backpack
	tkThrowable                            // actions.CarriedThrowables
	tkIdentifiable                         // identify's pools
	tkWornSlot                             // buildSlotCandidates(param), each "<slot>#N", key the item's UUID, no Ref
)

// candKey is one candidate scan: a build scans each once.
type candKey struct {
	kind  targetKind
	need  messaging.SightDecision
	param string
}

// defaultRule is how a rule picks its default target.
type defaultRule int

const (
	dfNone                  defaultRule = iota // never acts from one tap (Steal, Give, Plant, Identify, the shop lists)
	dfOnlyOne                                  // the only candidate (Talk, Consider, Get, Loot, a raise)
	dfOneHostile                               // the one hostile creature (Attack out of a fight, D20)
	dfFoeElseOneHostile                        // bare in a fight (the game aims), one hostile out of one (harmful spells, Taunt; 3e E6)
	dfGameAims                                 // bare in a fight, none out of one (a melee move)
	dfCombatTargetNamed                        // names the combat target in a fight, whatever it is (fire, U5); none out of one
	dfSelf                                     // bare, landing on the player (a helpful spell; Look's room)
	dfBareIfOnly                               // bare with exactly one candidate, which the command picks itself (an enchant)
)

// targetRule is how one button verb finds what it acts on.
type targetRule struct {
	name  string // the memo key: unique per rule (a constructor adds its id)
	verb  string // the aria's start: "Talk to", "Conviction Spike at"
	kind  targetKind
	param string                  // tkContainerContent: the container; tkWornSlot: the target type
	need  messaging.SightDecision // tkFoe, tkAlly, tkCreature, tkConsider: candidates seen at need or better; other kinds fix their own
	legal func(s *interactScan, c candidate) bool
	deflt defaultRule
	line  func(ref string) string // the typed line; ref "" is the bare line; nil when the caller builds lines (Give, Plant, the shop)
}

// candidate is one thing a rule may act on. Kept small: the round build
// has little room (U24, Rules). Its label is made lazily (s.targetLabel),
// never by selectFor.
type candidate struct {
	ref      string                      // what the line names
	thing    *actions.VisibleThing       // a room object's entry in s.seen().Things (label and cell key come from it); nil otherwise
	name     string                      // a non-room candidate's name (an item's DisplayNameFor), or a fixed label ("You")
	ariaName string                      // the name the aria uses when it differs from the label ("yourself"; a container's plain name)
	key      string                      // the cell key; "" means cellKey(thing) for a room object, else ref
	room     bool                        // bound by ref and need (fire's named combat target is a room object with no thing)
	need     messaging.SightDecision     // room objects only
	holds    func(*buttons.Context) bool // bound by holds too when set (U16)
	lock     int                         // tkLock only: the index in s.locks
	hostile  bool                        // tkFoe: a creature hostile to the player
	self     bool                        // tkAlly's "You"
}

// selection is a rule's candidates now. list is the scan's own slice when
// no rule filters it: callers read it and never change it.
type selection struct {
	rule    *targetRule
	list    []candidate
	def     *candidate // nil: no default
	bare    bool       // the tap sends the bare line
	bareRef string     // the ref the bare line reaches (the combat target; "" the player; the one slot), so the list entry the tap covers is not "another choice"
}
```

Then, each with a doc comment:

1. `interactScanOf(ctx *buttons.Context) *interactScan`: `ctx.Memo("interact-scan", ...)`, so Interact, Attack (`attackScanOf` embeds it) and Cast share one scan per build. **Lazy** (U24): the scan reads `ctx.Visible()` on first use through `s.seen()`, never when built, and `castScan` reaches it through `cs.scan()` (a method calling `interactScanOf(cs.ctx)`; never `targets`, which `castScan` already has, `touch_cast_targets.go:144`) only where a target is read, so a Cast face or press check that reads none scans nothing. `interactScan` gains `cands []candEntry` (a small slice searched by `candKey`, no map), `sels []selEntry` (**keyed by rule name**, so a constructor's second call for one spell is a memo hit and the clash check sees it), and a test counter `scans int`, all allocated on first use.
2. `func (s *interactScan) selectFor(r *targetRule) selection`: a memo hit whose stored rule has `r`'s name but differs in kind, param, need or default is a clash: `panic` in a test binary, `slog.Error` once and a fresh selection otherwise (P5). Otherwise `list` is `s.candidatesOf(r)` itself when `r.legal` is nil, else a filtered copy; then the default switch (`dfOnlyOne`: one; `dfOneHostile`: exactly one `hostile`; `dfFoeElseOneHostile`: in a fight `bare` with `bareRef` from `combatTargetRef(s.user.Character.CurrentCombatTarget())`, else as `dfOneHostile`; `dfGameAims`: in a fight the same bare; `dfCombatTargetNamed`: in a fight, when `combatTargetRef` names one, `def` is `&candidate{ref: ref, room: true, need: messaging.SightFull}` with `thing` from the scan when listed, whether or not it is listed; `dfSelf`: `bare`, `bareRef ""`; `dfBareIfOnly`: with one candidate `bare` and `bareRef = list[0].ref`).
3. `func (s *interactScan) candidatesOf(r *targetRule) []candidate`: cached under `candKey{kind, need, param}`; one `case` per kind, each body cut from today's function, unchanged in logic and in order: `tkFoe` from `newAttackScan` (`touch_attack.go:62-84`) then filtered `thing.Sight <= r.need` (today's `aimTargets`; `need` shapes keeps all), `tkAlly` from `helpTargets` with "You" first (`self`, `key "self"`, `name "You"`, `ariaName "yourself"`), `tkCreature` from `things(VisibleCreature, r.need)`, `tkPerson` from `recipients`, `tkConsider` from `considerThings`, `tkLookable` from `lookThings` (each entry its own need), `tkCorpse` from `corpseThings` (no ref filter: U19 is the raise rule's), `tkFloorItem` from `floorThings`, `tkContainer` from `openContainers`' scan (the unlocked test is that rule's `legal`), `tkContainerContent` from `containerContents`' loop, `tkLock` from `lockTargets` (the locks kept in `s.locks`, candidates by index), `tkCarried` from `carried` (holds `carries`), `tkThrowable` from `throwables` (holds `carriedAnywhere`), `tkIdentifiable` from `identifyItems` (holds `findsItem`), `tkWornSlot` returns nil until Task 9. Non-room candidates are keyed by their ref (today's key, `touch_attack.go:367`, `touch_interact_trade.go:132`).
4. **Face reads** (P4). Every kind's logic lives once, in `s.eachCandidate(k candKey, yield func(candidate) bool)`, an iterator that allocates no list. `s.candidatesFor(k candKey) []candidate` collects it into the cache, for levels and items only; `candidatesOf(r)` is `candidatesFor(candKey{r.kind, r.need, r.param})`. The face reads go through the iterator and allocate nothing: `s.countOf(k) int`, `s.listed(k, ref) bool`, `s.hostileCount() int`, and `s.oneHostileRef() (actions.VisibleThing, bool)` (the only hostile, when there is exactly one; Attack's `Face` at `touch_attack.go:184` and `spellTap` at `touch_cast_targets.go:106` read it on every round). Every face path uses them, never `selectFor` or `candidatesFor`. Extend `TestTargets_FaceCounts`: after a real `buttons.BuildTop` in every scene, `interactScanOf(ctx).sels` is empty. **Sabotage:** call `selectFor` from `repeatOpens`; it fails.
5. **The list functions whose bodies become `candidatesFor` cases** (`newAttackScan`'s list, `helpTargets`, `considerThings`, `lookThings`, `recipients`, `corpseThings`, `floorThings`, `openContainers`' scan, `lockTargets`, `carried`, `throwables`, `identifyItems`, `containerContents`' loop) are cut, and each old function stays as a **wrapper** that builds its old return type straight from `eachCandidate` (never through a `[]candidate`, so today's allocations stand), its callers compiling unchanged and the body living once. Two wrappers carry a temporary filter until their rows move: `openContainers` the unlocked check (until Task 4's `unlockedContainer`), `raiseCorpses` the `FindRaiseCorpse` check (until Task 6's raise rule); each is marked `// temporary: plan 3d Task N`. The task that deletes each wrapper: Interact's in Task 4, Attack's, `throwables` and `aimTargets` in Task 5, Cast's in Task 6. `attackScan`'s fields keep being filled in Task 3 (from the wrapper), so its readers (`rhetoricShows` `touch_cast.go:157`, `srTapOpens` `touch_attack.go:151`, Attack's `Face` `:187`, `foes()` `:113`) see no change until Task 5.
6. The moved helpers, **cut** from their files (callers are in the same package and need no change): `things`, `label`, `cellKey`, `mobOf`, `awake`, `corpseOf`, `carriedItem`, `carried`, `carriedNamed`, `carries`, `poolHolds`, `carriedAnywhere`, `findsItem`, `inContainer`, `identifyPools`, `holdsAnItem`, `raisableHere` (moved here as a `castScan` method, name unchanged), `lockTarget`, `lockTargets`, `holdsKey`. The wrappers of item 5 call `candidatesFor` with a `candKey`; `ruleBackpack = &targetRule{name: "backpack", kind: tkCarried}`, `ruleThrowable`, `ruleIdentifiable` and `containerContentRule(name)` (`name: "contents:" + name`, `param: name`) are declared now for the rows that move in later tasks. Each `DisplayNameFor` call exists once. `s.seen` becomes a method; its field callers change in the same commit.
7. The item helpers, new names (the old `pick`, `oneOrPick`, `pickLevel` stay until Task 6 moves their last caller). They serve rows whose items are a pick of targets; items with an action aria or their own shape build from the selection in the caller (P2):

```go
// targetLabel is how the deck names t (D19): VisibleLabels' name for a room
// object, else t.name. It is the only place a label is made.
func (s *interactScan) targetLabel(t candidate) string {
	if t.room && t.name == `` {
		return s.label(t.ref)
	}
	return t.name
}

// targetItem is t as an item of r: its label, an aria of aria and its name,
// its line, bound by ref and need when it is a room object and by holds
// whenever it has one (both, as container contents and Give's people are).
func (s *interactScan) targetItem(r *targetRule, t candidate, aria string) buttons.Item {
	label := s.targetLabel(t)
	name := label
	if t.ariaName != `` {
		name = t.ariaName
	}
	key := t.key
	switch {
	case key != ``:
	case t.thing != nil:
		key = s.cellKey(*t.thing)
	default:
		key = t.ref
	}
	it := buttons.Item{Key: key, Label: label, Aria: aria + ` ` + name, Holds: t.holds}
	if r.line != nil {
		it.Line = r.line(t.ref)
		if t.self {
			it.Line = r.line(``)
		}
	}
	if t.room {
		it.Ref, it.Need = t.ref, t.need
	}
	return it
}

// selPickItems is one item per target of sel.
func (s *interactScan) selPickItems(sel selection, aria string) []buttons.Item {
	out := make([]buttons.Item, 0, len(sel.list))
	for _, t := range sel.list {
		out = append(out, s.targetItem(sel.rule, t, aria))
	}
	return out
}

// offersMore reports whether sel's list holds a choice the tap does not
// make: the long press then opens it.
func (sel selection) offersMore() bool {
	for _, t := range sel.list {
		switch {
		case sel.def != nil && t.ref == sel.def.ref:
		case sel.bare && (t.self || t.ref == sel.bareRef):
		default:
			return true
		}
	}
	return false
}

// selTapItem is a row acting on sel's default (a default first: fire names
// a combat target the list never holds), sending the bare line when the
// game aims, opening the list (Sub key) with neither; ok false when there
// is nothing to act on. With another choice listed it carries the long
// press (LongSub key).
func (s *interactScan) selTapItem(sel selection, key, label, aria string) (buttons.Item, bool) {
	switch {
	case sel.def != nil:
		it := s.targetItem(sel.rule, *sel.def, aria)
		it.Key, it.Label = key, label
		if sel.offersMore() {
			it.LongSub = key
		}
		return it, true
	case sel.bare:
		it := buttons.Item{Key: key, Label: label, Aria: aria, Line: strings.TrimSpace(sel.rule.line(``))}
		if sel.offersMore() {
			it.LongSub = key
		}
		return it, true
	case len(sel.list) == 0:
		return buttons.Item{}, false
	}
	return buttons.Item{Key: key, Label: label, Opens: true, Sub: key}, true
}

// selPickLevel is sel's list as a level (rest must be empty).
func (s *interactScan) selPickLevel(rest []string, sel selection, aria string) (buttons.LevelFace, bool) {
	if len(rest) != 0 || len(sel.list) == 0 {
		return buttons.LevelFace{}, false
	}
	return buttons.LevelFace{Items: s.selPickItems(sel, aria)}, true
}
```

Check first: today's `oneOrPick` keeps the one thing's aria (`verb + " " + label`) under the row's key and label; `selTapItem` does the same. The one item that composes two press checks is Task 9's slot item (`wornHolds` and `recipeHolds`); `bothHold(a, b)` in this file returns the other func unchanged when one side is nil, and a func requiring both otherwise. Task 2's stale guard tests each part (it removes the ring, then forgets the recipe, both read from the item's text and path).

- [ ] **Step 3: The finder-view guard.** In `internal/guards/bauble_finder_view_guard_test.go`, move each touch site to the function now holding the `DisplayNameFor` call (`touch_targets.go|interactScan.eachCandidate`, the function holding the switch, with the summed count and the four reasons joined), keeping the reasons' words. Run `go test ./internal/guards/ -count=1`.
- [ ] **Step 4:** Step 1's tests green; golden green (shared and fresh walks); every guard of Task 2 green; the cost record compared (Rules): this task moves no provider, so every case should be within noise of the baseline. Measure here, before any provider moves; a rise now is the scan's own and is fixed now.
- [ ] **Step 5: Sabotage** each default once (for example `len(list) == 2` in `dfOnlyOne`) and the name clash (drop the kind from the clash check); each test fails. Restore.
- [ ] **Step 6: Commit** `feat(touch): one target selector, its scan cache and item helpers (#779 3d)`.

### Task 4: Interact rows onto rules

**Files:** modify `touch_interact.go`, `touch_interact_floor.go`, `touch_interact_locks.go`, `touch_interact_trade.go`, `touch_targets.go`, `internal/guards/bauble_finder_view_guard_test.go`.

- [ ] **Step 1: Declare the rules** in `touch_targets.go`, one `var` each:

```go
var (
	ruleTalk       = &targetRule{name: `talk`, verb: `Talk to`, kind: tkCreature, need: messaging.SightFull, legal: talkable, deflt: dfOnlyOne, line: lineFor(`talk`)}
	ruleConsider   = &targetRule{name: `consider`, verb: `Consider`, kind: tkConsider, need: messaging.SightShapes, deflt: dfOnlyOne, line: lineFor(`consider`)}
	ruleLook       = &targetRule{name: `look`, verb: `Look at`, kind: tkLookable, deflt: dfSelf, line: func(ref string) string { return strings.TrimSpace(`look ` + ref) }}
	ruleGet        = &targetRule{name: `get`, verb: `Take`, kind: tkFloorItem, deflt: dfOnlyOne, line: lineFor(`get`)}
	ruleLoot       = &targetRule{name: `loot`, verb: `Loot`, kind: tkCorpse, legal: lootableTarget, deflt: dfOnlyOne, line: lineFor(`loot`)}
	ruleCorpse     = &targetRule{name: `corpse`, verb: `The`, kind: tkCorpse, deflt: dfOnlyOne}
	ruleContainer  = &targetRule{name: `container`, verb: `The`, kind: tkContainer, legal: unlockedContainer, deflt: dfOnlyOne}
	ruleLock       = &targetRule{name: `lock`, verb: `The`, kind: tkLock, legal: actionableLock, deflt: dfNone}
	ruleRecipient  = &targetRule{name: `give-to`, kind: tkPerson, deflt: dfNone}
	ruleMark       = &targetRule{name: `mark`, verb: `Steal from`, kind: tkCreature, need: messaging.SightFull, deflt: dfNone, line: lineFor(`steal`)}
	ruleDisenchant = &targetRule{name: `disenchant`, verb: `Strip the enchantment from`, kind: tkCarried, legal: enchantedTarget, deflt: dfNone, line: lineFor(`disenchant`)}
)
```

As built: the level-only rows (Give, Steal, Plant, Corpse, Open, Look, Craft) read `selectFor(...).list` for whether they show; they never run on the top build (Interact's face reads nothing), and the level they open reuses the build's selection memo, so P4's face rule is unaffected.

`talkable` (awake and `conversation.TopicsFor`), `lootableTarget` (`lootable(corpseOf(t.ref))`), `unlockedContainer`, `actionableLock` (`len(s.lockActions(s.locks[c.lock])) > 0`) and `enchantedTarget` (`HasChrysalisEnchantment` on the backpack item) are one-line wrappers of today's checks beside the rules, each `func(s *interactScan, c candidate) bool`. Give, Plant, Sell, Appraise and Offer read `ruleBackpack` (declared in Task 3) and `ruleRecipient`/`ruleMark` and build their items as today (P2). Rows' faces (whether a row shows, its count) read `s.countOf`, never `selectFor` (P4). Write `TestTargets_RuleNamesAreUnique` here over every rule var declared so far.

- [ ] **Step 2: Rewrite each row**, keeping its shape:

```go
// talkItem: one NPC talks at once, several pick (7.1).
func talkItem(s *interactScan) (buttons.Item, bool) {
	return s.selTapItem(s.selectFor(ruleTalk), `talk`, `Talk`, ruleTalk.verb)
}

// talkLevel picks whom to talk to.
func talkLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleTalk), ruleTalk.verb)
}
```

Then Consider (its "Cons" label and aria fix), Look (its tap `Look`/"Look at the room"/`look` and long list from `ruleLook`), Get (`getLevel` keeps `Stay` and All), Loot, Corpse and Containers (`len(sel.list)` replaces `len(things)`; their picks keep `Opens`/`Sub`; the container pick's aria `The <name>` from `ariaName`), container contents (P2: items from `tkContainerContent`'s list with the "Take X from the Y" aria built in the caller), Open (`actionableLocks` becomes `s.selectFor(ruleLock).list`), Give, Steal, Plant, the shop's item lists, Disenchant, and `craftItem`'s `len(s.enchanted())`. Delete `talkThings`, `considerThings`, `lookThings` and `lookThing`, `floorThings`, `corpseThings`, `lootThings`, `openContainers`, `actionableLocks`, `recipients`, `marks`, `enchanted`, and the wrappers of Task 3 step 2.4 whose callers are gone. Move the finder-view site rows if a count moved.

- [ ] **Step 3:** `go build ./...`; golden **unchanged**; every Task 2 guard green; the package set; the cost record compared (Rules).
- [ ] **Step 4: Commit** `refactor(touch): Interact's rows read their targets from the selector (#779 3d)`, its message carrying the cost record's change per case.

### Task 5: Attack, the moves and Throw

**Files:** modify `touch_attack.go`, `touch_combat.go`, `touch_targets.go`, `internal/guards/bauble_finder_view_guard_test.go`.

- [ ] **Step 1: Rules.** `ruleAttack = {name "attack", verb "Attack", kind tkFoe, need shapes, deflt dfOneHostile, line lineFor("attack")}` and `ruleSwitch = {name "target-switch", verb "Target", kind tkFoe, need shapes, deflt dfNone, line lineFor("target")}`. Move rules are built **once at package init** from `actions.PlayerMoves` into `moveRules map[string]*targetRule` (P3), read by `moveRule(m) *targetRule`: name `"move:" + m.Verb`, `verb: m.Label` (U23); `MoveAimItem` is `tkThrowable`, `dfNone`, line `m.Verb + " " + ref`; `MoveAimNamed` is `tkFoe`, `need: aimNeed(m)`, `dfCombatTargetNamed`, `line: lineFor(m.Verb)`; `MoveAimNone` has **no rule** (`moveRule` returns nil: venom-coat and cocoon always run bare, U23); otherwise `tkFoe`, `need: aimNeed(m)`, `dfGameAims`, `line: lineFor(m.Verb)`. Check first that `aimNeed` depends only on the move. Extend `TestTargets_RuleNamesAreUnique` with every move rule; add `TestTargets_MoveAimNoneRunsBare` (venom-coat out of a fight with two creatures: Line `venom-coat`, no `Opens`).
- [ ] **Step 2: `attackScan`** keeps `foes`, `hasMoves` and the screen-reader logic. Its `targets` and `hostile` fields go; each reader moves: `rhetoricShows` (`touch_cast.go:157`, face and press check), `srTapOpens` (`touch_attack.go:151`) and Attack's `Face` (`len(s.targets)`, `:187`) read `s.countOf(candKey{tkFoe, shapes, ""})` and `s.hostileCount()`; `foes()` (`:113`) and `tapLevel` read `s.selectFor(ruleAttack)`; `oneHostile` becomes `s.oneHostileRef()` everywhere (Attack's `Face` at `:184`, `spellTap`, Taunt), never a selection. The premise at `touch_cast_rhetoric_test.go:212` (`require.Empty(...targets)`) becomes `require.Zero(t, s.countOf(...))`. `tapLevel` uses `selPickItems` with `ruleAttack` or `ruleSwitch`. `moveItem` keeps its own builder and shape (P2): a nil rule runs bare; Throw opens; in a fight a `dfCombatTargetNamed` `def` gives Ref, Need, the named line and **no long press** (its level refuses in a fight, `touch_attack.go:372`); a bare selection gives the bare line and no long press; out of a fight a non-empty list opens; else bare. **Its `Opens` on the face path** (`moveProvider.Face`, U24) reads `s.countOf(candKey{tkFoe, aimNeed(m), ""})` (or the throwables count), never `selectFor`. `moveLevel` uses `selPickLevel`. Delete `aimTargets`, `throwables` and the old `newAttackScan` body.
- [ ] **Step 3:** Golden **unchanged** (the fight-against-a-player scene keeps `fire @<player:N>`; the two-foe scene keeps fire with no long press); the cost record compared (Rules); Task 2 guards green.
- [ ] **Step 4: Commit** `refactor(touch): Attack, moves and Throw read the selector (#779 3d)`, with the cost change per case.

### Task 6: Cast and Rhetoric

**Files:** modify `touch_cast.go`, `touch_targets.go`, `touch_interact.go` (delete the old `pick`, `oneOrPick`, `pickLevel`), `internal/guards/bauble_finder_view_guard_test.go`; delete `touch_cast_targets.go`.

- [ ] **Step 1:** Move `spellAim`, `spellAimOf` and `castCasterOnly` into `touch_targets.go` with `spellRule`. It is called only where a level or an item needs the selection, never on the face path (P3, P4); a second call for one spell in one build is a memo hit by name (same kind, param, need and default):

```go
// spellRule is sp's target rule, nil for a spell that takes no target
// (aimsNone, aimsArea: it casts bare; every caller checks for nil). Each
// kind asks the gate the cast itself runs (plan 3e M12): Attack's list for
// a harmful spell, HelpSingleMobAllowed for a helpful one, FindRaiseCorpse
// for a raise, FindItemOrBagRef's pools for identify.
func spellRule(sp *spells.SpellData) *targetRule {
	name := `spell:` + sp.SpellId
	line := func(ref string) string { return castLine(sp, ref) }
	var r *targetRule
	switch spellAimOf(sp) {
	case aimsFoe:
		r = &targetRule{name: name, verb: sp.Name + ` at`, kind: tkFoe, need: messaging.SightShapes, deflt: dfFoeElseOneHostile, line: line}
	case aimsAlly:
		r = &targetRule{name: name, verb: sp.Name + ` on`, kind: tkAlly, need: messaging.SightShapes, deflt: dfSelf, line: line}
	case aimsCorpse:
		r = &targetRule{name: name, verb: sp.Name + ` on`, kind: tkCorpse, deflt: dfOnlyOne, line: line,
			legal: func(s *interactScan, c candidate) bool {
				if c.ref == `` { // U19: a bare ref falls through to any corpse
					return false
				}
				idx, _, _ := actions.FindRaiseCorpse(s.room, s.user.Character, sp, c.ref)
				return idx >= 0
			}}
	case aimsItem:
		r = &targetRule{name: name, verb: sp.Name, kind: tkIdentifiable, deflt: dfNone, line: line}
	}
	return r
}
```

Extend `TestTargets_RuleNamesAreUnique` with `spellRule` for two shipped spells of each aim.

- [ ] **Step 2:** Move `spellTap` into `touch_cast.go`. **The face path** (`repeatOpens`, `spellsReady`, `spellLit`, `spellTap` when the face asks, and `repeat()` with its `legalTarget` when `repeatOpens` falls through to it for a harmful spell out of a fight, `touch_cast.go:321, 365-372`: the worst cost case) reads only the iterator: `s.hostileCount()`, `s.oneHostileRef()`, `s.countOf(...)`, `s.listed(key, ref)`, the `castScan` method `raisableHere` (moved in Task 3, name unchanged) and `holdsAnItem`; it builds no rule and no selection. In a fight a harmful repeat reads nothing, as today (U24). **`legalTarget` has one definition**, used by face and press alike: a harmful or helpful spell is `s.listed(candKey{kind, shapes, ""}, ref)`; a raise is `ref != ""` and `actions.FindRaiseCorpse` on the ref (today's `raiseCorpses` test, `touch_cast_targets.go:257-267`); identify is **always false** (today's `targets` returns nil for it, `touch_cast_targets.go:152`, so a recorded identify target never repeats). Add a golden scene "a raiser whose last cast was a raise at a corpse" (a corpse and a raise spell, `buttons.RecordCast` with the corpse's ref; check the record helper's name first). **Items and levels** read `s.selectFor(spellRule(sp))`: `targets`; `hasTargetLevel` (identify never; otherwise `offersMore`, whose `bareRef` covers the in-fight foe); `targetLevel` (`selPickItems`; its items carry **no** `castable`, and identify's carry `findsItem` from the candidate, as today, U16). `spellItem` and `repeatItem` keep their own builders, aria `sp.Name` and `castable` (P2), reading only the selection's `def`, `bare` and `list`. **Taunt:** `ruleTaunt = {name "taunt", verb "Taunt", kind tkFoe, need shapes, deflt dfFoeElseOneHostile, line lineFor(verbTaunt)}`; `rhetoricItem` keeps its own builder (aria "Taunt", `rhetoricHolds`); out of a fight it follows the selection (tap acts on the one hostile, else opens; `LongSub` from `offersMore`); **in a fight it stays bare with no long press**, as today (U7), and `rhetoricLevel` builds its list only out of a fight. `castable` and `rhetoricHolds` reach the scan only through `cs.scan()` (Task 3 item 1), so a press check that reads no target scans nothing.
- [ ] **Step 3:** Delete `touch_cast_targets.go`; delete `pick`, `oneOrPick`, `pickLevel` (`git grep -n "\.pick(\|oneOrPick(\|\.pickLevel(" -- internal/usercommands` prints nothing). `go build ./...`; golden **unchanged** (the two-foe caster scene keeps its in-fight spell tap, long press and bare Taunt); `go test ./internal/usercommands/ -run 'Cast|Rhetoric' -count=1`; add `TestCast_IdentifyNeverRepeatsATarget` (a recorded identify cast: Repeat runs bare); the cost record compared (Rules); Task 2 guards green.
- [ ] **Step 4: Commit** `refactor(touch): Cast, spells and Taunt read the selector (#779 3d)`, with the cost change per case.

### Task 7: The combat cells' bindings

**Files:** modify `touch_combat_context.go`.

- [ ] `potionCandidate`'s press check already calls `carriedAnywhere` from `touch_targets.go` (cut in Task 3). `tauntApplies` and `assistMember` stay (spec H5). Golden **unchanged**. Commit `refactor(touch): the combat cells bind through the selector's checks (#779 3d)` only if a line changed; otherwise fold this check into Task 6's commit message and skip the task.

### Task 8: The one-home guard

**Files:** extend `internal/usercommands/touch_targets_guard_test.go`.

- [ ] **Step 1: Write it with `go/parser`** (no `go/types`: `golang.org/x/tools` is not in `go.mod`, so the guard matches receiver chains by syntax). `targetHomeViolations(name, src string) []string` (U21: never `oneHomeViolations`) parses one file's source and walks the AST; `TestTouchTargets_OneHome` runs it over **every non-test `touch_*.go`** of `internal/usercommands` except `touch_targets.go`, reporting `file:line function selector`. A read is a source when its selector name and its receiver match:

```go
// targetSources are the reads that build a target list (plan 3d U4): what
// is here, what the player carries or wears. Each names the receiver it
// must have, matched on the chain's last name ("" any receiver), so a
// LevelFace's Items never counts (U4).
var targetSources = []struct{ sel, recv string }{
	{`Things`, ``}, {`Corpses`, ``}, {`PotionItems`, ``}, {`ComponentItems`, ``},
	{`GetAllWornItems`, ``}, {`GetComponentBagContents`, ``}, {`CarriedThrowables`, ``},
	{`KnownExitsAt`, ``}, {`VisibleHere`, ``}, {`VisibleLabels`, ``}, {`WalkItems`, ``},
	{`GetMobs`, ``}, {`GetPlayers`, ``}, {`Equipment`, ``},
	{`Items`, `Character`}, {`Items`, `Loot`}, {`Items`, `Containers`},
}
```

`recv` is the name at the end of the selector's receiver chain: `u.Character.Items` ends in `Character`; `r.Containers[name].Items` ends in an index of `Containers`; `c.Loot.Items` in `Loot`. **Aliases and parameters:** within each function the guard tracks identifiers assigned from a chain ending in `Character`, `Loot` or an index of `Containers` (`c := s.user.Character`, `ct := r.Containers[n]`), range values over `Containers`, and parameters or vars declared as `*characters.Character`, `characters.Character`, `rooms.Container` or `*rooms.Container` (`identifyPools` and `holdsAnItem` read `c.Items` through a parameter, `touch_cast_targets.go:214-222`), and treats their `.Items` as the source. Plus a bare call `buildSlotCandidates(` (an `*ast.Ident` callee). The allowlist is keyed `file|function|selector -> reason`, as the finder-view guard keeps one, for reads that decide whether a cell exists or how it reads, rather than list targets: `touch_interact_trade.go|merchantsHere|GetMobs` and `|merchantsHere|GetPlayers` (who the dealer is, R23; `:53`), `touch_interact_floor.go|lootable|Items` (whether a corpse has loot, `:79`), `touch_interact_floor.go|corpseActions|Items` (Loot's dim, `:150`), and any `shopLevel` read the run shows. Check each by running the guard and reading every hit; an entry needs a reason a reader can check.

- [ ] **Step 2: Premise.** `TestTouchTargets_EverySourceIsReal`: each `sel` in `targetSources` occurs as a selector somewhere in the non-test files of `internal/usercommands`, `internal/actions` or `internal/buttons` (`VisibleHere` is read only at `buttons/context.go:59`) (a typo in the list would otherwise pass silently), and each allowlist entry still matches a read (a stale entry fails).
- [ ] **Step 3: It can fail.** `TestTouchTargets_TheOneHomeGuardCanFail`, on source strings passed to `targetHomeViolations` (never a file written into the package): `for _, th := range s.seen().Things {}` gives one violation; `u.Character.Items` one; `lf.Items` none; `c := s.user.Character; _ = c.Items` one; the same reads inside a comment or a string none.
- [ ] **Step 4:** Green. **Sabotage:** add `_ = s.seen().Things` to a function in `touch_interact.go`; the guard names that line. Restore. Commit `test(touch): every target list lives in touch_targets.go (#779 3d)`.

### Task 9: The enchant slot pick

The one change a player sees. TDD.

**Files:** modify `touch_targets.go`, `touch_interact_trade.go`, `craft.go`, `touch_interact_guard_test.go`, `internal/guards/bauble_finder_view_guard_test.go`; extend `touch_targets_test.go`; update the golden record.

- [ ] **Step 1: One craft parse.** Cut the recipe-finding loop (`craft.go:95-104`) and the specifier strip (`craft.go:360-368`) into `parseCraftInput(rest string) (*crafting.RecipeSpec, string)`; `Craft` and `craftEnchanting` call it. `go test ./internal/usercommands/ -run Craft -count=1` green: typed craft unchanged.
- [ ] **Step 2: Failing tests** in `touch_targets_test.go`:
  - `TestEnchant_OneRingCraftsAtOnce`: one ring; the recipe item's Line `craft Test Bond`, no `Opens`, no `LongSub`.
  - `TestEnchant_TwoRingsAskWhichRing`: the recipe item `Opens`; its level lists "copper ring" then "silver ring", keys their UUIDs, Lines `craft Test Bond ring#1` and `craft Test Bond ring#2`; pressing the second and running its line through `Craft` starts the enchant with `CraftingData.TargetSlot == "worn - ring2"` (U13; check the field's path on the character first).
  - `TestEnchant_ASwappedRingIsStale`: open the level, put another ring (new UUID) in `Ring2`, press the old item: `OK` false.
  - `TestEnchant_SwappedPlacesAreStale`: open the level, swap the two rings between `Ring` and `Ring2`, press the old "silver ring" item (line `ring#2`, now the copper ring's place): refused by `wornHolds`, never run on the copper ring. (Craft is never offered in a fight, U10, so a state change cannot reach this level; the swap is the real hazard.)
  - `TestEnchant_TwoRingsOfOneName`: two "copper ring"s: their labels are numbered by `distinctLabels` and their arias differ.
  - `TestEnchant_MissingMaterialsDimTheSlots`: no ingredient carried: the slot items are dimmed and their aria ends " (you lack the materials)" (U14).
  - `TestEnchant_AShieldListsShieldSlots`: `TargetType: "offhand"`, shields in `Offhand` and `ExtraArm1`: `shield#1`, `shield#2`.
  - `TestEnchant_NoRingKeepsTodaysButton`: no ring worn: the item is as today.

  Run: they fail.

- [ ] **Step 3: Implement.** In `touch_targets.go`, `enchantRule(r *crafting.RecipeSpec) *targetRule` (built when Craft's recipe item or level needs it; the face reads `s.countOf(candKey{tkWornSlot, 0, r.TargetType})`, P4): name `"enchant:" + r.RecipeId`, verb `r.Name + " on your"`, kind `tkWornSlot`, param `r.TargetType`, `dfBareIfOnly`, line `strings.TrimSpace("craft " + r.Name + " " + ref)`. The `tkWornSlot` case:

```go
	case tkWornSlot:
		spec := slotSpecName(k.param)
		for i, c := range buildSlotCandidates(&s.user.Character.Equipment, k.param) {
			if !yield(candidate{ref: spec + `#` + strconv.Itoa(i+1), key: c.Item.UUID.String(),
				name: c.Item.DisplayNameFor(s.user.UserId), holds: wornHolds(k.param, i, c.Item.UUID)}) {
				return
			}
		}
```

The face's count for this kind is `len(buildSlotCandidates(...))` inside `countOf`'s `tkWornSlot` case, so the face makes no name. Two worn items with a nil UUID would share a key: `wornHolds` also requires `!id.IsNil()`, so such an item is never pressable (shipped worn items always carry a UUID).

```go
// wornHolds is a slot item's press-time check: the idx-th candidate of
// targetType is still the item with id, so a ring swapped or moved after
// the list opened is stale.
func wornHolds(targetType string, idx int, id uuid.UUID) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		cs := buildSlotCandidates(&ctx.User.Character.Equipment, targetType)
		return idx < len(cs) && cs[idx].Item.UUID == id
	}
}
```

Check first: `uuid.UUID` has a `String()` (`internal/uuid/uuid.go`); if not, key by `fmt.Sprintf("%x", id)`. In `recipeItems`, an enchanting recipe with more than one slot candidate gets `Opens: true, Sub: r.RecipeId` and no `Line`; otherwise unchanged. In `craftLevel`, `rest == [recipeId]` for a known enchanting recipe gives the slot level: `selPickItems`, each item's `Holds` `bothHold(wornHolds..., recipeHolds(id))`, `Dim` and the aria suffix from the recipe's `missing` state (P6). **A slot item has no `Ref`** (correction table: `itemSeen` would filter it); its candidate has `room: false`. The finder-view guard's `touch_targets.go|interactScan.candidatesOf` count rises by one (P1). Extend `TestTargets_RuleNamesAreUnique` with `enchantRule` for two recipes.

- [ ] **Step 4:** `requireResolves`' `craft` case calls `parseCraftInput(rest)`. With no specifier it is unchanged (key equals recipe id). With a specifier (a slot item, whose key is a UUID, U10) it requires the recipe found to equal the item's last path step (`l.path`'s recipe id: `["craft", recipeId]`), and `resolveEnchantSlot(&user.Character.Equipment, r.TargetType, specifier)` to return the item whose UUID is the key, with no `errMsg`. The two-ring scene's `offers` become `craft Test Bond ring#1`, `craft Test Bond ring#2`.
- [ ] **Step 5:** Step 2's tests green; guard 1 green; Task 2's stale guard green (it now covers the slot items, per binding: removing the worn ring stales its item, and so does forgetting the recipe). **Sabotage, two ways:** make `wornHolds` return true (the swap tests and the stale guard fail on the ring); pass `nil` for `recipeHolds` in the slot item's `bothHold` (the stale guard fails on the recipe, an expected binding read from the path). Restore.
- [ ] **Step 6: The golden diff.** `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`, then `git diff internal/usercommands/testdata/touch_deck_golden.txt`. **The only changes allowed are in the "an enchanter with two rings" scene** (both decks): the recipe item turns from a line into `opens`, and its slot level appears. Any other changed line is a regression: fix the code, never the record.
- [ ] **Step 7: Commit** `feat(touch): enchanting one of two rings, wrists, weapons or shields asks which (#779 3d)`.

### Task 10: Documentation

**Files:** modify `internal/usercommands/context.md`, `internal/buttons/context.md`, `docs/README.md`, `docs/PATCH_NOTES.md`.

- [ ] `internal/usercommands/context.md`: a section before "The touch deck's combat state" (U15), **"Targets: start here (`touch_targets.go`, #779 plan 3d)"**: the model (tap acts on the default, no default opens the list, long press lists the rest), the rule fields, the kinds and defaults one line each, the cost rules (one scan per kind, labels only in items), how to add a button, the guards (one home, stale items, labels name their object, label-free top build) and the golden record with its regeneration command, and #1004. In the Interact and combat sections, replace names of deleted functions with pointers to their rules. Verify every symbol named exists (`Select-String -Path internal\usercommands\touch_targets.go -Pattern '^(func|type|const|var)\s'`) and run `python tools/context_md_audit.py`.
- [ ] `internal/buttons/context.md`: `RoleTarget` keeps its cell and has no provider by design (spec 2026-12-06 4.4); `WalkFresh` and why it exists.
- [ ] `docs/README.md`: remove the `touch_cast_targets.go` row (U22); add rows for `touch_targets.go`, `touch_targets_test.go`, `touch_targets_guard_test.go`, `touch_deck_golden_test.go` and `testdata/touch_deck_golden.txt`.
- [ ] `docs/PATCH_NOTES.md`, under the merge day, in player words: "On a phone or tablet, enchanting a ring, bracer, weapon or shield when you wear two now asks which one."
- [ ] Commit `docs(touch): targets start here; patch note for the slot pick (#779 3d)`.

### Task 11: The full gate

- [ ] `go build ./...`; `go test ./... -count=1 -shuffle=on` (or `-p 2`); `gofmt -l internal/ modules/ *.go` empty; `bash tools/lint.sh` reports `0 issues.`; the cost record's final numbers in the PR body. `-race` runs in the PR's CI (Rules; P7), not here.
- [ ] Leftover check: `touch_cast_targets.go` is gone; `git grep -n "oneOrPick\|aimTargets\|helpTargets\|identifyItems\|talkThings\|considerThings" -- internal/` prints nothing.
- [ ] Boot the worktree on a private port (`dogmud-playtesting`), log in, and kill the server by its PID.

### Task 12: Screenshots, the hands-on test, then merge

- [ ] Headless Edge shots (`tools/webshot/live-shot.js`) at the S21's upright size from the worktree's test server, on a test character given two rings, an enchant recipe and its materials by a scratch setup on that test server only: the recipe list, the "which ring" level, the line sent. Shots go in the repo root's screenshot place for the owner.
- [ ] Open a PR (`gh pr create --repo pruuk/DOGMud`), body naming the golden record's single allowed diff and the guards. Run the local test server (private port, LAN IP looked up that day) for the owner and Malia, and copy the punchlist below into the repo root as `touch-3d-punchlist.md`.
- [ ] **The owner's and Malia's regression pass** (Q1), on a phone, on a fresh character made with `new`. Ordinary player steps only. Each line: does it behave as it did before?

  1. Look: tap Interact, then Look. Long-press Look and pick something in the list.
  2. Talk: in a room with one NPC, tap Talk (it talks at once). In a room with two, Talk opens a list.
  3. Get: drop an item, then tap Get to pick it up. Drop two, and Get lists them.
  4. Attack out of a fight: in a room with one hostile creature, tap Attack (it attacks that one). Where there are two, Attack opens a list.
  5. In a fight: tap Attack, then a move cell. Both act on your foe without asking.
  6. Cast: tap a harmful spell with one hostile creature here (it casts at it). Long-press it and pick another target.
  7. Cast a healing spell: tap it (it lands on you). Long-press it, and the list starts with You.
  8. Loot: after a kill, tap the corpse's Loot. With two corpses, it asks which.
  9. Open and Give, if your room has a container or another player: each lists what it should.

  Anything that reads, asks or lands differently from before is a regression: note the step and what you saw.
- [ ] **Merge only after that hands-on pass** (feedback 12-05), then remove the worktree after the branch is merged.

## BAR round 1 (2026-12-06): where each finding is answered

Reviewer A (general) and B (breakage and guards); C critical, I important, M minor. Every one was checked against the code before this revision.

| Finding | Answer |
|---|---|
| A-C1, B-M1: two `pickLevel` methods; "moved verbatim" plus old copies cannot compile | New helpers are `selTapItem`, `selPickItems`, `selPickLevel`; moves are cuts (rules list); the old helpers go in Task 6 |
| A-C2: Task 3 deleted `pick`/`pickLevel` while Attack and Cast still called them | Deleted in Task 6, after their last callers |
| A-C3: the finder-view guard pins `DisplayNameFor` sites | U17; Task 3 step 3 and each later task move the rows; Task 9 adds P1's site |
| B-C1, A-I2, A-I3: the golden omits bindings; `targetItem` set one binding | The golden records key, ref, need, holds, stay, Back; `target` carries both bindings (U16); Task 2's stale-item guard presses every item after its object goes |
| B-C2: canonicalisation by first appearance hides swaps and ordinals, and copies `refPattern` | Canonicalised by meaning (`goldenNames`), exact replacement, ordinals and `ring#N` left literal; Task 2's labels-name-their-object guard; no regex copy |
| B-I1, A-I10: scenes miss shapes, dark, players, containers, companions, PvP, a foe gone, two rings | Task 1 step 1 adds eight scenes before the record |
| B-I2: fire against a player would vanish (`len(list)==0` before `def`) | `selTapItem` checks `def` first; `TestTargets_CombatTargetNamed`'s player case; the PvP scene |
| A-I1, B-I3: per-rule rescans, eager labels, rule allocation per round; cost guard too coarse to see it | Candidates cached per (kind, need, param); labels only in items (`targetLabel`); rules cached (P3); `TestTargets_OneScanPerKind`; Task 2's label-free top build guard |
| B-I4: memo keyed by name could serve another rule's line | A clash panics in tests and logs otherwise (P5); `TestTargets_RuleNamesAreUnique`; lists are read-only by contract (round 2 dropped the copy for cost) |
| B-I5: one context for top and levels hides memo leaks | `WalkFresh` and the fresh walk compared with the shared one |
| B-I6: shared user 1 and test order | Task 1 step 2's clean-user premise; generated and checked under `-shuffle=on` with three seeds |
| B-I7: the guard name clashes, misses sources, flags comments | AST guard (`go/parser`), wider sources, allowlist with reasons, premise test, comment and string cases, name `targetHomeViolations` |
| B-I8: slot items keyed by position; missing-material dims lost | Keyed by UUID (correction table); `TestEnchant_AfterAStateChangeTheOldRingIsStale`; `TestEnchant_MissingMaterialsDimTheSlots` |
| A-I4: "on You" | `ariaName "yourself"` on the "You" target |
| A-I5: Taunt in a fight would gain an empty long press | Task 6 step 2 keeps it bare with no long press |
| A-I6: a serial-0 corpse in the raise list | `tkCorpse` skips an empty ref; the raise check refuses an empty ref (U19) |
| A-I7: `dfBareIfOnly` long press; two defaults untested | `bareRef = list[0].ref`; tests for `dfGameAims` and `dfBareIfOnly` |
| A-I8: the enchant test cannot observe the slot | `TimeRounds 2`, an activity machine, assert `CraftingData.TargetSlot` |
| A-I9: `docs/README.md` rows | Task 10 |
| A-I11: the need filter unstated | The `need` field's comment and `candidatesOf` per kind |
| A-I12: Task 2's file list incomplete | Task 3's file list names every file the cuts touch |
| B-M2: the guard re-implemented Craft's parse | `parseCraftInput`, shared by `Craft` and the guard |
| B-M3: the memo test proved nothing about scans | `TestTargets_OneScanPerKind` counts scans |
| B-M4: `-race` only sees races a test runs | Dropped in round 2 (P7): builds run on the main loop |
| A minor: U9 count, U4 `KnownExitsAt`, T5 builders, U13 line, `kind` prefix clash, `spellRule` nil, container labels, golden long presses | Fixed in U4, U9, U12, U16, U21, the `tk`/`df` prefixes, `spellRule`'s comment, `tkContainer`'s comment, the golden's `Press(true)` |

## BAR round 2 (2026-12-06): where each finding is answered

Reviewer G (general) and K (breakage); both checked against the code. Where they disagreed (G: CI runs no `-race`; K: it does), the code decided: `action.yml:114` runs it.

| Finding | Answer |
|---|---|
| G-C1, K-C1: `holdsName` changes with inlining | U26; `holdsName` keeps the builder's own name; `holdsNow` recorded beside it; the record checked once with inlining off; `TestTouchDeck_HoldsNameIsTheBuilder` |
| G-C2, K-I1: a raw UUID in the record; map-order replacement | `goldenNames` maps UUIDs too; `canonical` replaces longest first; `TestTouchDeck_CanonicalIsStable` |
| G-C3: Task 3's tests need later rules | Test-local rule literals; each rule's tests land in its task; the wrappers' rules declared in Task 3 |
| G-C4, K-I2: the label guard fails on today's action items; its sabotage cannot fail | Scoped to picks, action items exempt by a named list (U16); sabotage labels every item from the first |
| G-C5, K-I7: `Items` matches `lf.Items`; a temp file in the package | Receivers matched (`Character`, `Loot`, `Containers`); allowlist by `file|function|selector`; every touch file; source strings, no temp file |
| G-C6, K-I3: the cost guard has under 900 bytes of room | P3, P4: face paths read counts only; no list copy; a slimmer `candidate`; slices, no maps; move rules built once; the cost record per task with a stop rule, measured first in Task 3; an eight-creature cost case |
| G-C7, K-M7: `-race` cannot run here | Rules: CI runs it; the parallel test dropped (P7) |
| G-C8: guard 1 compares a UUID key with the recipe id | Task 9 step 4 reads the recipe from the path |
| G-C9, K-M1: the state-change test proves nothing (Craft is not a combat row) | Replaced by `TestEnchant_SwappedPlacesAreStale` |
| G-I1: `selTapItem` would rewrite Taunt's and spells' items | P2: they keep their own builders |
| G-I2: `castable` on target-level items; identify's `findsItem` | Task 6 step 2: target-level items carry none, identify's keep `findsItem` (U16) |
| G-I3: identify would start repeating its target | `legalTarget` never for identify; `TestCast_IdentifyNeverRepeatsATarget` |
| G-I4: venom-coat and cocoon would open a pick; moves had no verb | `MoveAimNone` has no rule (U23); `verb: m.Label`; `TestTargets_MoveAimNoneRunsBare` |
| G-I5: non-room items lost their key | `targetItem` keys a non-room candidate by its ref |
| G-I6: the corpse skip would change Corpse and Loot | `tkCorpse` keeps every corpse; only the raise rule refuses an empty ref |
| G-I7, K-I8: the stale guard's binding unspecified; exit locks, Rally, Warcry | Per binding; named skips (U16); two sabotages |
| G-I8: Bobrick is always in room 1 | U9; scenes rebuilt on him |
| G-I9: no cleanup in `getTestUserAndRoom` | U25: resets live in `seedAllRegistries` |
| G-I10: inline rings need `ItemId` and `Spec` | U13; `twoRingScene` |
| G-I11: P1 adds no site | P1 reworded: the count rises by one |
| G-I12: companion scene duplicated mob 101; foe-left cleanup | Scene table: `knowsShippedSpells`, `AddMob` cleanup |
| K-I4: an eager scan in every Cast face and press check | Lazy `seen()` and `cs.scan()`; `TestTouchGuard_TheTopBuildScansNoMore` |
| K-I5: no scene for a long press in a fight | "a caster with a bow in a fight with two foes"; fire and Taunt keep no long press |
| K-I6: leftover `buttons` state across tests | `buttons.Forget` per scene; `TestTouchDeck_GoldenIgnoresLeftovers` |
| K-M2: a slot item could name the wrong recipe | Task 9 step 4 checks the path's recipe |
| K-M3: two rings of one name | `TestEnchant_TwoRingsOfOneName` |
| K-M4: missing materials now take two taps | P6 |
| K-M5: a slot `Ref` would hide the item | Correction table; Task 9 step 3 |
| K-M6: a production panic freezes a deck | P5 |
| K-M8, G minor: `More`, `Warn`; rules map nil; rhetoric test reads `.targets`; U4 gaps; `plantLevel` shadow; guard 1's name | Golden records `More` and `Warn`; no rules map; `targets` field kept (Task 5); U4; the type is `candidate`; U10 names guard 1 |

## BAR round 3 (2026-12-06): where each finding is answered

Reviewer G (general) and K (breakage, who measured the cost cases on master with a scratch overlay); each finding checked against the code.

| Finding | Answer |
|---|---|
| G-C1, K-M1: `cs.targets()` clashes with `castScan.targets(sp)` | `cs.scan()` |
| G-C2: removing an ingredient never stales a recipe item | `recipeHolds` refuses only a locked recipe; the stale guard removes the station; Task 9's sabotage follows |
| K-C1: an eight-creature cost case fails on master (bound passed at three or four creatures) | P8: a per-creature slope case pinned at today's numbers; no bound raised |
| G-I1, K-I1: `repeat()`'s `legalTarget` runs on the worst cost case's face | `s.listed(key, ref)` on the face; `TestTargets_FaceCounts` requires an empty selection memo after every `BuildTop`, with a sabotage |
| G-I2, K-M9: `attackScan.targets` readers | Task 3 keeps the fields filled from wrappers; Task 5 names each reader's replacement and turns the rhetoric premise into a count |
| G-I3, K-M3: selection memo keyed by pointer and by name | By name |
| G-I4, K-M6: nil UUID `0` and empty ShorthandId corrupt the canon; `\n` in labels | `pool` skips `ItemId < 1` and nil UUIDs; `canonical` skips `""`; fields written with `%q`; the stability test holds a nil-UUID item |
| G-I5, K-M2: `countOf` has no param | `countOf(candKey)`, `listed(candKey, ref)` over `candidatesFor(candKey)` |
| G-I6, K-I3: the label guard's scope; `Button.Label` truncated | Scoped to items keyed by their object; compares `Item.Label` |
| G-I7: cuts with callers left | Task 3 item 5: every list function becomes a wrapper, each deletion named by task |
| K-I2: a Holds with no remover is skipped silently | A closed `holdsName` map; an unknown builder fails |
| K-I4: the foe-left scene reaches no move | `holdLoadedBow`, asserted no `fire` line and a refused move cell |
| K-I5: the AST guard misses aliases; allowlist gaps | Aliases tracked; `merchantsHere|GetPlayers`, `lootable`, `corpseActions` named; an alias must-fail case |
| K-I6: `VisibleHere`'s memo hides extra scans; label guard on two scene kinds | `scans` pinned per scene from Task 3; the no-labels guard on every scene |
| G-M1, K-M8: `s.seen.Things` after `seen` becomes a method | `s.seen().Things` |
| G-M2: allowlist incomplete | See K-I5 |
| G-M3: move rules had no line | `line: lineFor(m.Verb)` |
| G-M4: `raisableHere` moved twice | Moved in Task 3, renamed in Task 6 |
| G-M5: a bare `lineFor` line ends in a space | `selTapItem` trims |
| G-M6: line numbers | U16, U20 |
| G-M7: Task 2's title | Renamed; counters named |
| G-M8: what the record holds | The shared walk only; the fresh walk compared in memory |
| G-M9: `VisibleHere` is never a selector in usercommands or actions | The premise test also scans `internal/buttons` |
| G-M10: `candidate` doubles the entry size | The stop rule; Task 3 measures before any provider moves |
| K-M4: the dim scene claims Give, Talk and a corpse it lacks | A corpse and a heal spell added; Talk and Give recorded as gone at shapes; a lit two-player scene for Give's order |
| K-M5: a fresh Skeleton is calm | `makeHostile`, `engageFoe` |
| K-M7: `Walk` clears the level memo | Seeded with `buttons.Open` |
| K (sound): enchant end to end, golden determinism, the baseline numbers | No change |

## BAR round 4 (2026-12-06): where each finding is answered

One fresh reviewer, critical-focused; each finding checked against the code.

| Finding | Answer |
|---|---|
| C1: removing the station does not stale "Test Bar" in the Walking Chrysalis scene (`actions/craft.go:115-123`) | The recipe remover forgets the recipe (`HasRecipe` fails everywhere) |
| C2: a guard that reads bindings from `Holds` cannot see a dropped `Holds`; `bothHold(a, nil)` hides the recipe | Expected bindings read from the item's Ref, Line, Key and path; a closed list of builder names |
| C3: Attack's face (`touch_attack.go:184`) and `spellTap` (`touch_cast_targets.go:106`) call `oneHostile` every round | `oneHostileRef()` through the iterator; never a selection on a face |
| C4: the slope test turns red once wrappers convert a `[]candidate` | One allocation-free iterator (`eachCandidate`); face reads and wrappers use it; `candidatesFor` only for levels and items |
| `legalTarget` defined twice; no raise scene | One definition; a raise-at-a-corpse scene |
| Removers did not say where the id is | From the item's text through `goldenNames`' pools |
| Finder-view site named for the wrong function | `interactScan.eachCandidate` |
| AST guard misses parameters | Parameters, vars and range values of the character and container types |
| `r.param` inside `candidatesFor` | `k.param`; nil-UUID worn items never pressable |
| Two wrappers need temporary filters | Named, marked, removed in Tasks 4 and 6 |
| Minors: `WalkFresh` file list; `countRaisable`; unused imports; a pointer to a test that opens no level; Interact's face | Task 1's file list; `raisableHere` keeps its name; imports; `openPath` helper; P4 reworded |
