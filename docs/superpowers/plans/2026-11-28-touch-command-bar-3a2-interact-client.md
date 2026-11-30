# Touch command bar, plan 3a-2: Interact and the client (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The first slice of the command bar a player can see. On a phone the deck above the command box gains a working **Interact** button: its level offers what the room allows (look, talk, consider, search, take, loot, a corpse's assess and salvage, a container, a lock, give, shop, bank, storage, craft, forage, steal, plant), each action only where it applies, acting at once when there is one thing to act on and acting cannot surprise the player. The web client reports its deck, draws the server's buttons and levels upright and on the new 5x3 sideways column, and follows the section 6 protocol (one Open outstanding, the 2 s timeout, the hold, `stay`, resets). Malia tests it on her Samsung S21.

**Architecture:** Server first. `internal/buttons` gains long-press items (`Item.LongSub`), the screen reader fold (D30), labels fitted to the client's cell (`ShortLabel`, P18) and a `More` that counts the Back cell every level has. `internal/rooms` gains `PerceivedMobOrdinals` (D19), shared with `look`'s roster; `internal/actions` gains `VisibleLabels`, `ForageableBiome`, `BuyChoices` and `DefuseMinRank` so the provider reads the game's own rules. The Interact provider lives in `internal/usercommands` (`touch_interact*.go`), beside the commands its lines run, and registers through `buttons.Register` at init; the layout hides it asleep (R22). One content task gives Sly Tam a cellar so no room holds two merchants, and a guard keeps it so (R23); Shop then acts on the room's one merchant as typing does. Guards 1, 4, 5 and 6 run on the spec's fixture list with the real provider; guard 9 re-measures; guard 7's label half reads every shipped name. Then the client: `touchdeck.js` gains the deck report, the protocol state as pure functions, server cells and level paging, and the 5x3 column; `dashboard.js` and `webclient-pure.html` wire `Char.Buttons`, `Char.Button.Level`, `Char.Button.Open`, the long press and the finger-down patch.

**Tech Stack:** Go 1.25 (module `github.com/GoMudEngine/GoMud`), testify, `gopkg.in/yaml.v2`, guards in `internal/guards`; plain browser JS (no build), CSS, Node jstests (`tools/jstest`, `tools/webclient-tests`), headless Edge (`tools/webshot/live-shot.js`).

**Spec:** `docs/superpowers/specs/2026-11-27-touch-command-bar-design.md` (revision 5, owner approved; issue #779, epic #783). Plan 3a-1 (`docs/superpowers/plans/2026-11-27-touch-command-bar-3a1-server.md`, merged as PR #969) built the server groundwork; this plan is the rest of the spec's plan 3a: Interact (7.1), the client's server buttons, levels, the 5x3 sideways column (R19, D37), D19, D30, P2 to P8 (client halves), P11 client, P13, P14, P16, P18, P24, P25, P28, guards 7 and 8, and the real-provider versions of guards 1, 4, 5, 6 and 9. **Approved mockup:** `.superpowers/brainstorm/60407-1795806027/content/final-review.html` (R20; gitignored, so it exists only in the main checkout, never in the worktree: read it at `C:/Users/Calabe Davis/workspace/DOGMud/.superpowers/...`).

**Branch.** Worktree `C:/tmp/dogmud-touch-3a2`, branch `feature/touch-command-bar-3a2` from `master` at `73f596df9` or later:

```bash
git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree add -b feature/touch-command-bar-3a2 C:/tmp/dogmud-touch-3a2 master
```

Every commit below builds and passes its tests. Record the worktree path in the session handoff (it keeps `C:/tmp/dogmud-touch-3a2` alive through the sweep).

**Rules every task follows (brief every subagent on these):**
- Edit files with the Edit and Write tools only. No `sed -i`, no Python read-modify-write, no `>` into tracked files (`guard.py` H3). Never run bare `python` without a script.
- `git add` named paths only; never `-A`, `.`, `--all`, never `git commit -a` (H1). Never stash (H6). Never `--no-verify` (H2).
- No em or en dashes in code comments, docs, commit messages or player text. Player text (labels, aria, refusals, patch notes) follows the `dogmud-player-copy` skill: plain words, no raw numbers, no antithesis phrasing.
- Every task that changes production Go runs `go test . ./internal/guards/ -count=1` before its commit.
- A new test is trusted only after it was seen red: every task has a sabotage step. Restore the exact line afterwards and re-run.
- Before every commit: `gofmt -l internal/ modules/ *.go` prints nothing, and `bash tools/lint.sh` reports `0 issues.` (godoclint wants a doc comment on unexported names too; every new function below has one).
- JS tests run as `node tools/jstest/<file>` and `node tools/webclient-tests/<file>`; any task touching `.js` also runs `node --check` on each changed file.
- The guard `TestNoStringOrDataSaysBuff` refuses the word "buff" in Go strings and data: no label, aria, comment string literal or YAML in this plan uses it (say "a spell that dropped" or "renew").
- Commit messages through a quoted heredoc, ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- `S` below is the executing session's scratchpad directory, written out in full when a command uses it.
- New usercommands tests register `t.Cleanup(seedAllRegistries())`, never `defer cleanup()`: a scene that seeds conditions, biomes, mutations or recipes registers its own restore with `t.Cleanup`, and only LIFO cleanups put the registries back in the right order.
- Code in this plan was written against the source read on 2026-11-28 but never compiled. Where a step says "check first", read the named lines before pasting; where the compiler disagrees with a snippet, the compiler wins and the step's intent stands.

---

## Facts verified against source (2026-11-28, read on master at 73f596df9)

Read with Grep, `cat -n`/`sed -n` in chunks under 400 lines, and one read-only survey agent whose claims were spot-checked (talk, unlock, list, look at shapes, the `open` alias) at the time of writing. Negatives name the search that could have found the thing. Revised after blind review round 1 (2026-11-28): F30, F33, F34, F39, F41, F49, F51, F72 and F74 re-read and corrected; F79 to F84 added (they number after F78 because the client table already used F62 to F78). Revised after blind review round 2 (2026-11-28): F39 and F80 widened, F85 to F91 added (read from source that day).

### internal/buttons as built (PR #969)

| # | Fact | Where |
|---|---|---|
| F1 | States `StatePrompt`, `StateDialogue`, `StateCombat`, `StateAsleep`, `StateFree`; kinds `KindMove`, `KindCommand`, `KindOtherExits`, `KindBack`, `KindMore` ("the server sends no KindMore"); homes `HomeFixed`, `HomeShortcut` | `internal/buttons/protocol.go:4-27` |
| F2 | `Button{Id "id", Cell "cell", Label "label", Aria "aria", Icon "icon", Kind "kind", Home "home", Dim "dim", Long "long", Opens "opens", LongOpens "longOpens"}`; `Top{State "state", Top "top", Reset "reset"}`; `Level{Seq "seq", Parent "parent", Back *Button "back", Items "items", More "more", Stay "stay", State "state", Room "room"}` | `protocol.go:34-72` |
| F3 | `MaxDepth = 3`; `Face{Label, Aria, Icon, Dim, Long, Opens, LongOpens, Key}`; `Item{Key, Label, Aria, Icon, Dim, Home, Kind, Ref, Need messaging.SightDecision, Line, Opens, Sub}` (no long field); `LevelFace{Items, Stay}`; `Descriptor{Slot, Key, Long, Path, Titles}` with unexported `depth()`, `child(step, title)`, `parent()`, `key()` | `internal/buttons/provider.go:16, 19-30, 33-56, 59-62, 69-108` |
| F4 | `Provider{Slot() string; Kind() string; Face(*Context) (Face, bool); Line(*Context, bool) (string, bool); Level(*Context, Descriptor) (LevelFace, bool)}`; `Line`'s doc says it "owes the press-time object check itself"; `FuncProvider{SlotName, KindName, FaceFunc, LineFunc, LevelFunc}` | `provider.go:114-170` |
| F5 | `Register(p)` panics on a bad provider or a second one for a slot; `RegisterForTest(p) func()` replaces and restores; `Providers()` copies the registry; `checkItem(slot, it)` enforces the shortcut kind rule; `checkProvider` | `provider.go:182-269` |
| F6 | `Context{User, Room, State, Deck connections.DeckReport}` plus cached `sight`, `visible`; `NewContext(u, room)` reads `connections.GetClientSettings(u.ConnectionId()).Deck`; `Fresh()`; `Sight()`; `Visible()` (one `actions.VisibleHere` per build). No screen reader field: `grep -n "ScreenReader" internal/buttons/*.go` finds nothing | `internal/buttons/context.go:14-55` |
| F7 | `StateOf(u)`: prompt, then `HasOpenMenu`, then `IsInCombat`, then `HasConditionFlag(conditions.Sleeping)`, else free | `internal/buttons/state.go:10-24` |
| F8 | Cells: `CellUp`..`CellEast`, `CellOtherExits`, `CellShortcut1`, `CellShortcut2`; roles `RoleTarget`, `RoleInteract`, `RoleAttack`, `RoleCast`, `RoleMore`; `ShortcutKinds` `combat-move`, `contextual`, `dropped-condition`, `hint`, `wake`, `cancel` | `internal/buttons/layout.go:11-48` |
| F9 | `GridOf`: upright 2x6, wide 2x(>6), sideways 5x3, else `GridNone`; `uprightPlaces` row 1 Up 0, North 1, Down 2, other exits 3, Target 4, Interact 5; row 2 West 6, South 7, East 8, Attack 9, Cast 10, More 11; `sidewaysPlaces` T in cells 0 to 5, other exits 6, Target 7, Interact 8, Attack 9, Cast 10, More 11, shortcut-1 12, shortcut-2 13; `CellIndex(d, name)` is `row*d.Cols+col`, refused when reserved; `cellShown`: T free and asleep, other exits free only, roles and shortcuts free, asleep, combat | `layout.go:64-142` |
| F10 | `Open(ctx, id, seq, long) OpenResult`: role or shortcut needs `face.Opens` (tap) or `face.LongOpens` (long); an item needs `levelCurrent`, `e.item.Opens` and `itemSeen`; Back needs a non-empty path; depth over `MaxDepth` resets | `internal/buttons/level.go:26-56` |
| F11 | `buildLevel` asks the provider, `checkItem`s every item (panic on a bad one), drops unseen items, issues ids, Back from depth 2 (`Label: title`, `Aria: "Back to " + title`), keeps cells (`assignCells`, `itemKey` = Key, else Ref, else Label), `out.More = last+1 > ownedCells(ctx.Deck, out.Back != nil)` | `level.go:102-221` |
| F12 | `ownedCells(d, hasBack)` is `Rows*Cols - len(Reserved)`, less one with a Back; called once | `level.go:170, 215-221` |
| F13 | `Press(ctx, id, long) PressResult{Line, OK, Stay}`: role or shortcut resolves `p.Line(ctx, long)` (a long press without the mark is a tap; a press on an opening button is stale); an item needs `levelCurrent`, not `Opens`, a line, and `itemSeen` | `level.go:225-272` |
| F14 | `ExpireLevel`, `OpenLevelState`, `NoteStay`, `RefreshStay(ctx)` | `level.go:277-349` |
| F15 | `Walk(ctx, visit)` visits each top button, follows `Opens` and `LongOpens` of top buttons; `walkLevel` presses items, follows items' `Opens` to `MaxDepth`; `Visit{Root, RootHome, Depth, Button, Level, Item, Press}` | `internal/buttons/walk.go:8-85` |
| F16 | `BuildTop` (T and other exits from `moveButtons`, then roles and shortcuts from `providerButton`), `providerButton` sets `Aria` to the label when the face has none, `Signature(top)` quotes every string | `internal/buttons/top.go:34-160` |
| F17 | Ids: `RoleId`, `ShortcutId`, `dropShortcut`, `IssueMenu`, `ResolveMenu`, `Site`, `lookup`, `IsButtonId` (`b` + 8 hex) | `internal/buttons/ids.go:104-295` |
| F18 | The 3a-1 test fixture: `deckFixture(t, lamp)` room 9760 with exit north, secret west and trapdoor, viewer 9762 "Decker" on connection 97762, Keshd 9763, Gate Guard mob 761, Grey Pebble 999971; decks `upright` (reserved none) and `sideways` (reserved `[14]`); `ctxFor`, `startFight`, `putToSleep` | `internal/buttons/fixture_test.go:19-97` |
| F19 | `TestLevels_MoreWhenTheListRunsPastTheDeck` pins: 12 items on upright `more: false`, 13 true, 13 on sideways false ("sideways owns 14 cells") | `internal/buttons/level_test.go:303-322` |
| F20 | `lookProbe`, `castProbe`, `conceal` are the buttons package's probes; `sight_guard_test.go` is guard 5 on probes | `level_test.go:18-77`; `internal/buttons/sight_guard_test.go:35-151` |

### modules/gmcp, connections, users

| # | Fact | Where |
|---|---|---|
| F21 | `Char.Button.Press` decodes `{id, long}`, checks `AIRateLimited`, calls `pressButtonAs(u, id, long)`; `Char.Button.Open` decodes `{id, seq, long}`, calls `openButton(u, id, seq, long)`; both on the MainWorker list | `modules/gmcp/gmcp.CharOp.go:162-211`; `modules/gmcp/gmcp.go:409-416` |
| F22 | `pressButtonAs` returns false while a prompt is open, resolves movement then `buttons.Press` under `containButtons`, flags `CmdTyped\|CmdFromClient\|CmdButton` (plus `CmdButtonStay` and `NoteStay` for a stay level); `stalePress` sends `refusal.StaleButton` once and `answerReset`; `answerReset` expires the level and queues `GMCPButtonsUpdate{Reset: true}` for a deck connection; `openButton` answers only a deck connection | `modules/gmcp/gmcp.ButtonPress.go:13-150` |
| F23 | `deckConnection(connId)`; `sendButtons(u, reset)` builds `buttons.BuildTop(buttons.NewContext(u, room))`; `buttonsWatchHandler` each `NewRound`; `buttonsRoomChangeHandler`; `buttonsPlayerSpawnHandler` expires and forgets on login; `buttonsDeckChanged(connId)` expires, forgets and queues a reset | `modules/gmcp/gmcp.Buttons.go:42-375` |
| F24 | `clientDisplayHandler` (websocket only) stores `screenreader` (`users.StoreReportedScreenReader`, returns nothing), `rows`, the deck (`reportedDeck`, `users.StoreReportedDeck` returns changed, then `buttonsDeckChanged`) and `cols`; `reportedDeck` needs whole `rows` and `cols`, reads `reserved`, `touch`, `cellChars` | `modules/gmcp/gmcp.ClientDisplay.go:41-118`; `internal/users/screenreader.go:88-92` |
| F25 | `connections.ClientSettings.ScreenReader bool` and `.Deck DeckReport{Reported, Rows, Cols, Reserved, Touch, CellChars}`; `users.StoreReportedDeck` clamps rows 1..8, cols 1..24, cellChars 0..40 (input limits, decision A5 of 3a-1) | `internal/connections/clientsettings.go:12-60`; `internal/users/deck.go:12-54` |
| F26 | gmcp test helpers: `testDeck` (2x6), `sidewaysDeck`, `putOnDeck`, `deckViewer(t, lamp)` (exitsFixture room 9720, viewer 9722, mob 721 Grave Wight), `drainFrames`, `runQueuedButtonUpdates`, `watchRounds`, `interactOpens(stay)` | `modules/gmcp/gmcp.Buttons_test.go:20-104` |
| F27 | `TestButtonsWatch_SendsOnceThenOnlyOnChange` registers `interactOpens(false)` and expects one send ("Interact appearing is a change"). With the real Interact registered at init (modules/gmcp imports internal/usercommands: `go list -f '{{join .Imports "\n"}}' ./modules/gmcp \| grep usercommands` prints it) that probe's face equals the real one, so no send: this test must change (Task 6) | `modules/gmcp/gmcp.Buttons_test.go:107-121` |
| F28 | Guard 9: `costSides` registers an Attack probe reading `VisibleHere` and `interactOpens(false)`; allocations fail above 2x (count and bytes), time above 4x best of three, skipped under `-race` | `modules/gmcp/gmcp.ButtonsCost_test.go:52-115` |

### Rooms, actions, the commands each Interact item runs

| # | Fact | Where |
|---|---|---|
| F29 | `actions.VisibleKind` values `player`, `creature`, `item`, `corpse`, `container`; `VisibleThing{Kind, Ref, Name, Sight}`; `Visible{Sight, Things}`, `Find`, `Sees(ref, need)` (`th.Sight <= need`); `VisibleHere` returns nothing at `SightNone`, figures from `aimFigures`, floor items (`IsValid`, not `IsFixture`, `ShorthandId`, `DisplayNameFor`), listed corpses (`NameAt(sight)`, Sight = room sight), visible containers sorted by name | `internal/actions/visible_here.go:14-132` |
| F30 | `aimFigures(viewer, selfUserId, room)` lists perceived players then perceived mobs; it does not skip a mob whose `Character.RoomId` is another room (handed to 3a-2 by the 3a-1 Task 2 review); 4 production callers, `look.go:115`, `sight_aim.go:92`, `sleeping_target.go:80`, `visible_here.go:90` (`grep -rn "aimFigures(" internal --include=*.go \| grep -v _test` prints those plus the definition at `sight_aim.go:158`) | `internal/actions/sight_aim.go:155-174` |
| F31 | `look`'s roster numbers duplicates itself: a count loop over `r.mobs` skipping stale (`mob.Character.RoomId != r.RoomId`) and unperceived mobs, then `mobNameIndex` in the draw loop; `mobNameCount` and `mobNameIndex` appear only at lines 266, 277, 280, 309-311; `GetMobDuplicateIndex` counts hidden mobs | `internal/rooms/roomdetails.go:263-312`; `internal/rooms/rooms.go:2430` |
| F32 | `FormattedName.DuplicateIndex` renders `name #N` | `internal/characters/formattedname.go:46, 58-59` |
| F33 | Corpse API: `Corpse{UserId, MobId, Character, Loot Container, ...Serial}` (`corpse.go:80-120`), `ShorthandId()` (36), `WasAssessedBy(userId)` (123), `CanTakeItem(uuid, userId, now)` (137), `LootAllowed(userId, now)` (148), `Listed()` (194), `NameAt(sight)` (202); usercommands' `canLootCorpse(user, corpse)` feeds `util.GetRoundCount()` | `internal/rooms/corpse.go:36-202`; `internal/usercommands/get.go:765-767` |
| F34 | `rooms.Container{Lock gamelock.Lock, Items, Gold, Hidden, DespawnRound, Recipes}`, `HasLock()`, `FindItem` (`items.FindMatchIn`); `gamelock.Lock{Difficulty, UnlockedRound, RelockInterval, TrapConditionIds, RotationSeed}`, `IsLocked()`; `exit.RoomExit.HasLock()`; `rooms.KnownExit{Name, Kind, LockedNow, RoomId, Exit, Temp}` (`known_exits.go:55-70`); `rooms.KnownExitsAt(r, c, sight)` (`known_exits.go:86`) | `internal/rooms/container.go:8-50`; `internal/gamelock/gamelock.go:15-43`; `internal/exit/exit.go:20-24`; `internal/rooms/known_exits.go:55-86` |
| F35 | Key test in unlock and lock: `lockId := fmt.Sprintf("%d-%s", room.RoomId, name)`; `hasKey, _ := user.Character.HasKey(lockId, lock)`; else `FindKeyInBackpack(lockId)`; both read `util.SplitButRespectQuotes(strings.ToLower(rest))` and use **`args[0]` only**, so a two-word name needs quotes (`SplitButRespectQuotes` strips `"..."`) | `internal/usercommands/unlock.go:17-140`; `lock.go:19-49`; `internal/util/util.go:368-388`; `internal/characters/inventory.go:113, 136-138` |
| F36 | **There is no `open` command**: `userCommands` holds no `open` key (`grep -n '`open`' internal/usercommands/usercommands.go` finds nothing). `open` is a system command alias of `unlock`: `command-aliases:` at `keywords.yaml:323`, `unlock: ['open']` at line 352 | `_datafiles/world/dogmud/keywords.yaml:323, 352` |
| F37 | `picklock <name>` (args[0]): Skullduggery below 1 reads as unknown, needs lockpicks in the backpack, then opens an interactive prompt | `internal/usercommands/picklock.go:25-45, 47-65, 180-196` |
| F38 | `defuse <phrase>` (the whole rest, lower-cased; quotes would stay in the name): Skullduggery below 1 unknown, **below 3 refused by the literal `3`**, kit used up, refuses combat | `internal/usercommands/skill.skullduggery.defuse.go:18-30`; `internal/actions/defuse.go:60-68, 72, 108-124` |
| F39 | Traps (`Lock.TrapConditionIds`) are read by `actions/defuse.go:205-249`, `behaviortree/actions_skullduggery.go:129-138`, `rooms.go:1016, 1556 (a doc comment), 1571, 1590, 1593`, `usercommands/picklock.go:83, 105`, and the admin room editor `usercommands/admin.room.go:365, 382, 487` (`grep -rn TrapConditionIds internal --include=*.go`). They are not hidden from a thief who tries: typing `defuse` on an untrapped lock answers "You don't detect any traps on that." before the kit check (`defuse.go:205-207, 226-228`), and a failed pick can print "A trap was triggered!" (`picklock.go:232-239`) | as listed |
| F40 | `look [at\|in\|inside] <thing>`: `ResolveLook` resolves `#N`/`@N` only at full sight; **at shapes `look #N` resolves nothing** (only figure words, `aimShapeIndex`); containers by name (a locked one refused), carried items via `FindItem`, corpses via `FindCorpse` (`corpse!N` at every sight), floor via `FindOnFloor` (`!id:uuid`) | `internal/actions/look.go:78-140`; `internal/usercommands/look.go:34-45, 255-263, 363, 509, 592` |
| F41 | `talk [to] <name>` (args[0]): refused at shapes, `AimBySight`, players refused, a sleeping mob refused (`RefuseMobIfAsleep`); `conversation.Talk` opens topics only for a mob with a dialogue file that is not charmed, else the mob nods (`internal/conversation/talk.go:40-45`); `conversation.Marker` skips the same mobs (`marker.go:19-32`); `dialogue.InstallForTest(df) func()` gives a test mob a file (`internal/dialogue/testing.go:7`) | `internal/usercommands/talk.go:18-67` |
| F42 | `consider <name>`: `AimBySight` (takes `#N` at shapes) then `ResolveTargetActor` | `internal/usercommands/consider.go:32-50` |
| F43 | `get <item>`, `get all`, `get <item> [from] <container\|corpse\|pet>` (`parser.SplitTrailingContainer`); floor `!id:uuid`, container and corpse loot through `FindItem`/`FindMatchIn`; `TooDarkToGet` | `internal/usercommands/get.go:112-460, 550, 625`; `internal/parser/helpers.go:26-44` |
| F44 | `give <item> [to] <target>`, item first, backpack only; target `AimBySight` + `ResolveTargetActor`; `give !id:uuid #N` and `@N` resolve | `internal/usercommands/give.go:28, 119-130, 556-580` |
| F45 | `loot [from] <corpse>` (`corpse!N`), always takes everything; `loot pass` typed; `salvage <item\|corpse>` (not in combat, mob corpses only, looted clean first); `assess <corpse>` (one per corpse per player, 6 round cooldown) | `internal/usercommands/loot.go:21-87`; `salvage.go:25-213`; `assess.go:30-74` |
| F46 | `steal [from] <target>` one word; `plant <item> [on\|in] <target>` item first; both Skullduggery 1, refuse combat | `internal/usercommands/skill.skullduggery.steal.go:33, 78-88`; `skill.skullduggery.plant.go:25, 67-98` |
| F47 | `Character.GetSkillLevel(skills.Skullduggery)`; `skills.Skullduggery SkillTag = "skullduggery"`; `Character.SetSkill(name string, level int)` (tests) | `internal/characters/skills.go:136, 192`; `internal/skills/skills.go:36` |
| F48 | Shops: `actions.MerchantHere(room, selfUserId)`, `ShopSightRefusal(c, room)`, `ShopClosedForSleep(room) *mobs.Mob`, `OffShiftMerchant(room)`, `RefuseIfShopClosed(room, user)` **sends text**; usercommands' `sleepingKeepers(room)`, `keeperInOwnShop(m)`, `shopOpenFor(room, user)` wakes a keeper asleep in their own shop, then the closed rules | `internal/actions/shop_sight.go:20-46`; `internal/actions/sleeping_target.go:127-200`; `internal/usercommands/shop_wake.go:68-110` |
| F49 | `list` ignores its argument and lists every awake merchant mob and merchant player; `buy [N] <name> [from <one word>]` resolves the merchant with `ResolveTargetActor` (`#N`, `@N`, `buy.go:333-361`) and then iterates merchant players first, then mobs (`buy.go:364-365, 418-439`); `sell`, `appraise`, `offer` take no merchant (`SellOptions.MerchantName` is read nowhere); `offer` deals only with a merchant mob (`offer.go:40`). R23: the world has one room spawning two shop mobs (5378), and no player can run a shop | `internal/usercommands/list.go:28-100`; `internal/actions/buy.go:308-439`; `internal/usercommands/offer.go:30-49`; agent survey of `sell.go:40-143`, `appraise.go:43-64` |
| F50 | Buy's catalogues: `buildLegacyCatalog(saleItems).allNames()` (legacy shops and merchant players); `tryPurchaseFromInventory` builds `available`, `itemNames`, `itemNamesFancy` inline from `shopInv.Stock` (Current > 0) then `shopInv.ListedIndexes(now)` (baubles by `NameFor(buyer)`), and selects **by position** with `util.FindMatchIndexIn`, so two rows of one name are `2.name`; `cfg` and `barterMaxDiscount` are read only in those loops; `char` is used after them | `internal/actions/buy.go:79-134, 537-630, 631-772`; `buy_shelf_test.go:58-81` |
| F51 | `shops.GetShopInventory(zone, mobId, homeRoomId)` (called at `buy.go:448`); `shops.ShelfNow` is a `var func() time.Time`; `tryPurchaseFromInventory` trims an over-cap shelf first, `shopInv.EnforceAffixedCap(int(configs.GetBalanceConfig().ShopAffixedStockCap), now)` (`buy.go:545`), and `EnforceAffixedCap` deletes in place (`internal/shops/shelf.go:82-101`); test fixtures `shelfBuyFixture` and `shelfBuyer` (`buy_shelf_test.go:27, 44`), `newBauble` (`sell_bauble_test.go:48`), `stolenTestNow` (`stolen_bauble_test.go:36`) | `internal/actions/buy.go:448, 545`; `internal/actions/buy_shelf_test.go:26-55`; `internal/actions/sell_bauble_test.go:48` |
| F52 | Forage: the biome rule is inline in `actions.Forage` (`forager.ForageYields[biome.BiomeId]`, `biome` reused at line 102); cooldown `TryCooldown("forage", "6 rounds")`; non-spending check `Character.CooldownReady(tag)`; biome ids include `forest` | `internal/actions/forage.go:44-70, 102`; `internal/characters/cooldowns.go:76-78`; `internal/forager/forage_core.go:29-39` |
| F53 | Craft: `craft`, `craft list\|all`, `craft <recipe> [slot]`; not in combat; `actions.StationSatisfied(char, recipeStation, roomStation)` is the one station rule (Walking Chrysalis via `mutations.HasPortableWorkshop(char.Mutations)`); usercommands' `classifyRecipe(user, room, r)` returns `ready`, `missing` or `locked`; `crafting.GetAll()`, `Character.HasRecipe(id)`, `RecipeSpec{RecipeId, Name, Skill, SkillMinimum, Station, ...}`; `rooms.Room.Station` | `internal/usercommands/craft.go:62-116, 440-457`; `internal/actions/craft.go:115-124`; `internal/crafting/crafting.go:31-60, 140`; `internal/rooms/rooms.go:134` |
| F54 | `disenchant <item>` compares `room.Station != "enchanting_circle"` as a literal, needs `HasChrysalisEnchantment()` | `internal/usercommands/skill.disenchant.go:20-45` |
| F55 | `bank` bare prints the balance (`room.IsBank`); `storage` bare lists, `storage add/remove` take `!id:uuid`; `stow` (no args) puts every crafting component into storage; storage and stow not in combat; `IsBank`, `IsStorage` are fields | `internal/usercommands/bank.go:21-46`; `storage.go:25-316`; `stow.go:13-40`; `internal/rooms/rooms.go:90-91` |
| F56 | Inventory: every finder falls through to `items.FindMatchIn`, so `!<ItemId>:<uuid>` works for give, plant, sell, appraise, offer, storage add, salvage, disenchant (`FindItem` checks the `@<uuid>` handle first) | `internal/characters/inventory.go:440-446, 549-645`; `internal/items/items.go:715-748` |
| F57 | `isKnownButtonLine(user, room, line)` and `knownLine`; guard 1's 3a-1 probe test `TestButtons_EveryInteractItemRoundTripsToTheObjectItShowed` uses `lookAtEverything()`; guard 6 tests register `lookAtEverything()` and `attackProbe(line)`; `seedAllRegistries()` room 1 (Lamp 60, exit north), user 1, Bobrick 2, Skeleton mob instance 100, item 10001 Iron Sword; `getTestUserAndRoom(t)`; `uprightDeck` | `internal/usercommands/usercommands.go:685-695`; `button_roundtrip_test.go:134-262`; `button_home_guard_test.go:20-160`; `usercommands_test.go:115-386` |
| F58 | Test helpers: `mobs.SetInstanceForTest(id, mob)`; `mutations.SeedMutationsForTest` (Walking Chrysalis as `{"walking-chrysalis": {Pros: [{Type: "flag", Target: "portable-workshop"}]}}`); `crafting.RegisterRecipeForTest`/`UnregisterRecipeForTest`; `rooms.SeedBiomesForTest`; blindness by `c.Perception.TransitionTo(perception.Blinded, ...)` | `internal/mobs/test_helpers.go:83`; `internal/actions/craft_station_test.go:15-31`; `internal/crafting/crafting.go:643-652`; `internal/rooms/test_helpers.go:143`; `internal/actions/sight_gates_parity_test.go:99-104` |
| F59 | `messaging.WrapAnsi(text, maxWidth)` folds only lines wider than maxWidth and never splits a word longer than the line; `util.VisibleWidth(s)` | `internal/messaging/wrap.go:53-280`; `internal/util/util.go:232` |
| F60 | Coverage table: 26 rows `plan: "3a-2"`: appraise, assess, bank, buy, consider, craft, defuse, disenchant, forage, get, give, list, lock, look, loot, offer, picklock, plant, salvage, search, sell, steal, storage, stow, talk, unlock (`grep -c 'plan: "3a-2"'` 26). Guard 2's `touchPlanCompleted("3a-2", ...)` matches a completed plan named `touch-command-bar-3a2-` | `internal/buttons/coverage.yaml`; `internal/guards/touch_coverage_guard_test.go:90-99` |
| F61 | The owner's typed rows (3a-1 open question 1): `biome` 47, `companion-ai` .. `companion-unstick` 80-93 (all seven `typed: "AI companion module, off by default; free text to a companion"`), `history` 178, `map` 218, `motd` 223, `sethome` 342, `share` 347, `show` 351, `spells` 367 | `internal/buttons/coverage.yaml` |
| F79 | Screen reader setting: `UserRecord.ScreenReader` (`internal/users/userrecord.go:54`); `UserSettingChanged{UserId, Name}` (`internal/events/eventtypes.go:542-547`) fires with `Name: "screenreader"` from `set screenreader off` (`internal/usercommands/set.go:253-256`) and `TurnOnScreenReader` (`internal/users/screenreader.go:55-60`); gmcp's `userSettingChangedHandler` skips `UserId` 0 (`modules/gmcp/gmcp.Char.go:181-191`); the buttons listeners are registered in `gmcp.Buttons.go:43-50`, `buttonsDeckChanged(connectionId)` at 344-352 | as listed |
| F80 | The key test sits four times inline: `unlock.go:39-45, 97-103`, `lock.go:43-49, 99-105` (`HasKey`, then `FindKeyInBackpack`); picklock's lockpick loop `picklock.go:35-41` (type `items.Lockpicks`, `internal/items/itemspec.go:152`); defuse's kit loop `actions/defuse.go:108-116` (name holds "disarm kit"; shipped kits `items/other-0/36-basic_disarm_kit.yaml`, `37-reinforced_disarm_kit.yaml`, `38-precision_disarm_kit.yaml`) | as listed |
| F81 | Craft's sight gate `actions.TooDarkToCraft(actor)` is `!messaging.CanSeeClearly` (`internal/actions/craft.go:126-132`), called by `usercommands/craft.go:84`; `crafting.GetRecipe(id)` (`crafting.go:132`); ingredients count by `ItemSpec.ComponentTag` (`crafting.go:267-293`); `classifyRecipe` (`usercommands/craft.go:440`) | as listed |
| F82 | `Item.Spec` overrides the registry: `(*Item).GetSpec()` returns `*i.Spec` when set (`internal/items/items.go:335-338`), so a test item can be built inline; `room.AddItem(item, stash bool)` puts a stashed item in `r.Stash`, which `VisibleHere` does not read (`internal/rooms/rooms.go:1497-1507`; `visible_here.go:93` reads `room.Items`) | as listed |
| F83 | Shop saves are keyed by room, `shops/{zone}/{mobId}-room{roomId}.yaml` (`internal/shops/persistence.go:43-46`), gitignored living state (`.gitignore:20`); `GetShopInventory` takes `RoomId` from the key (`persistence.go:68-70`) | as listed |
| F84 | Room 5378 (`rooms/north_road_north/5378.yaml`): exit west to 5377 only; flat `x: -7`, `y: -6`; `coord:` -17, 11, 0; lamp 50, skylight 0.15; spawns 9171 and 9172. Room 5380 sits at flat -7, -7 with no exit to 5378. `North Road North` is Cartesian (absent from `nonCartesianAllowed`, `internal/guards/non_cartesian_zones_test.go:22-29`); the shipped `GamePlay.MapConsistencyEnforce` is `panic` (`_datafiles/config.yaml:358`) | as listed |
| F85 | Wandering (blind review round 2): `Wander` returns at once when `MaxWander == 0` (`internal/mobcommands/wander.go:112-115`), sends a mob away from home `pathto home` once `WanderCount > MaxWander` (100-109; the idle hook's same test, `internal/hooks/MobIdle_HandleIdleMobs.go:314`), counts each step (147) and keeps to the mob's zone (118, 133); `randomExit` skips a locked exit (`internal/rooms/rooms.go:1650`), `GetRandomKnownExit` an unfound secret one (1632-1635); a spawn's `maxwander` overrides the template's only when not 0 (`rooms.go:1231-1233`, `spawninfo.go:26`); `WanderCount` resets on arriving home (`internal/hooks/NewRound_IdleMobs.go:240-242`). The `noncombat_shopkeeper` archetype runs `try_goal_planner` first and defaults to a `wealth-gold` goal of 1000 (`behaviors/archetypes/noncombat_shopkeeper.yaml`), whose planner answers "wander" with nothing to sell (`internal/planners/wealth_gold.go:69-70`). No room or zone flag keeps a mob out: `grep -rn -i "nowander\|no_wander\|NoMob" internal --include=*.go` prints 7 lines, all test identifiers or their comments in `_test.go` files (`Test...NoMob...`), and `... | grep -v _test.go` prints nothing | as listed |
| F86 | Map placement: `mapper.Start` places rooms at authored flat `X/Y/Z` when `authoredLayoutClean`, else crawls exit deltas (`internal/mapper/mapper.go:310-340`); the consistency check compares cells across zones keyed by plane and flat x/y/z (`mapper.consistency.go:186-215`) | as listed |
| F87 | Lighting goldens: `TestLightingDayCycleAcrossSampleRounds` (`internal/guards/lighting_daycycle_golden_test.go:68`, flag `-update-lighting-daycycle` line 19, 12 sections of `room <id> biome=<b> light=<n>`), `TestLightingParityAcrossEveryShippedRoom` (`lighting_parity_golden_test.go:63`, flag `-update-lighting-parity` line 20, `room <id> biome=<b>` plus four observer lines); files under `internal/guards/testdata/` (`testdataPath`, `testmain_test.go:52-54`) | as listed |
| F88 | One parse each: `aimIdForm` (`internal/actions/sight_aim.go:147-153`) and `figureThing` (`visible_here.go:117-132`) both parse `#N`/`@N` inline today; `Room.FindCorpseIndex` reads the corpse id form first (`rooms.go:1736-1743`, `parseCorpseRef` at `corpse.go:46`, `corpseIndexBySerial` at `rooms.go:1820-1830`); `messaging.CapitalizeStart` raises a first letter (`internal/messaging/normalize.go:190`) | as listed |
| F89 | Buy's request: lower-cased only when a `from` clause is parsed (`internal/actions/buy.go:333-349`); matching ignores case anyway (`util.NormalizeForMatch`, `internal/util/util.go:564-569`, used by `stringMatch` 571) | as listed |
| F90 | Run-time shops: a crafter mob stocks its own shop on a craft (`internal/mobs/crafter.go:617`); `canLootCorpse` (`internal/usercommands/get.go:765-767`) delegates to `Corpse.LootAllowed` (`internal/rooms/corpse.go:148-153`), which lets anyone loot a corpse with no owners; typed `loot` has no player-corpse refusal (`internal/usercommands/loot.go:40-95`), `salvage` refuses one (`salvage.go:153-157`) | as listed |
| F91 | Existing client tests that pin Task 18's text: `tools/webclient-tests/touch-frame.js:35` (the deck's `aria-label="Movement"`), `:105` (`setDeckSender(sendButtonPress, playerSend)`), `:106` (`sendButtonPress(id)` sending `{ id: id }`), `:109` (`TD.cells(model, s, st.level, st.page)` in both grids); `tools/jstest/webclient-input-queue.test.js:103-110` (the exact `gmcp Char.Button.Press {"id":"m1"}` log). `dashboard-deck.test.js`'s `FakeEl` (32-59) has no `replaceChild` or `removeAttribute`, and its tail deletes `win.ViewportFit` and `win.screen` at 392-393 | as listed |
| F92 | The package `guards` already has `func wanderReach(t *testing.T, home *rooms.Room, maxWander int) []*rooms.Room` (`internal/guards/shop_night_trade_guard_test.go:408-447`): breadth first to `maxWander + 1` steps (`depth` at line 413), `-1` the whole zone (`math.MaxInt`), `0` nothing, home zone only (437), every exit including locked and secret (423-426), exits sorted, home left out, rooms read with `rooms.LoadRoom` (433). Callers: `shop_night_trade_guard_test.go:198`, `coulee_npc_light_guard_test.go:209`, `quest_giver_light_guard_test.go:186`. The spawn override rule is inline at `shop_night_trade_guard_test.go:160-162`. Seeding rooms for a test: `rooms.SeedRoomsForTest(map[int]*rooms.Room, zones)` returns the cleanup (`internal/rooms/test_helpers.go:29-54`), used in this package at `screen_trailing_blank_test.go:33` as `t.Cleanup(rooms.SeedRoomsForTest(...))`, and `LoadRoom` reads the seeded map (`rooms/roommanager.go:711-713`, `save_and_load.go:90-92`) | as listed |
### The client

| # | Fact | Where |
|---|---|---|
| F62 | `touchdeck.js` UMD module (`module.exports` in node, `window.TouchDeck` in the page); sizes `BTN 48, GAP 8, SMALL_BTN 44, SMALL_GAP 5, PAD 8`; `ROWS 2, PHONE_COLS 6, SIDE_ROWS 4, SIDE_COLS 3`; `shape(boxW, boxH, phone, sideways)`: sideways is `make(SIDE_ROWS, SIDE_COLS, ...)` with `menu: true`, fit `span(SIDE_ROWS, BTN, GAP) <= boxH` (no rule or borders) | `_datafiles/html/public/static/js/touchdeck.js:23-30, 66-98` |
| F63 | `moves(info, mode)`, `cells(model, s, level, page)` (Menu in the last cell when `s.menu`; exits list: `more = model.others.length > room - 1` at line 276, `per = more ? room - 2 : room - 1`; other-exits slot `s.cols >= 4 ? 3 : 2 * s.cols`), `levelAfter(level, lastNum, num, model)` (any level but `exits` goes to `top`), `tap(st, c, now)` returns `{level, page, guardUntil, send, typed, menu}`, `DOUBLE_TAP_MS 500`, `classOf`, `ariaOf` (`back`: "Back to the directions"), `disabledOf`, `render(deck, list, doc)` rebuilds every child, `focusAfter`, `BACK_LABEL '‹Back'`, `MORE_LABEL 'More›'`, `mapShape`, `barsState`; exports at 546-556 | `touchdeck.js:217-557` |
| F64 | `dashboard.js`: `_deckState: {level, page, guardUntil}` replaced whole at lines 767, 857, 880; `applyDeck` computes `s = TD.shape(...)`, `cells = TD.cells(model, s, st.level, st.page)`, the Map grid `TD.cells(model, ms, st.level, st.page)`; `_drawDeck` skips an unchanged JSON; `setDeckSender(press, type)`; `setMoves(info)`; `setDeckMode(mode)`; `_deckTap(i, which)` passes `r.send` to `_deckPress`; one click handler per grid on `button[data-cell]` | `_datafiles/html/public/static/js/dashboard.js:160-174, 278-285, 717-885` |
| F65 | `longpress.js`: `DELAY_MS 500`, `MOVE_PX 10`, `attach(doc, selector, open(x, y, el), opts)` on document touch events, `touchend` `preventDefault` after a fired press (no click) | `_datafiles/html/public/static/js/longpress.js:14-62` |
| F66 | The page is `webclient-pure.html` (5483 lines): `handleGMCP` stores dotted packages at their path and runs the most specific handler only (`Char.Buttons` with no handler falls to `"Char"`); `"Char.Input.Queue"` handler at 1208; `setInputQueueFull(full)` 2064-2067; `syncDeckMode` sends `Commands.State.mode` to `Dashboard.setDeckMode` 2283-2287; `socket.onopen` calls `displayReport.connected(term.cols, term.rows)` at 3294; `onclose` calls `Dashboard.setMoves(null)` at 3458; `sendButtonPress(id)` sends `{id}` only, refused while `inputQueueFull` 3670-3680; `Dashboard.setDeckSender(sendButtonPress, playerSend)` 4055-4057; `#touch-deck` `aria-label="Movement"` 334 | `_datafiles/html/public/webclient-pure.html` |
| F67 | `tools/webclient-tests/char-handler-shadowing.js` fails any `Char.*` handler the generic `"Char"` handler neither delegates to nor lists in `EVENT_ONLY` with a reason | `tools/webclient-tests/char-handler-shadowing.js:43-110` |
| F68 | CSS: `.deck-grid` sized from `--deck-cols`, `--deck-btn`, `--deck-gap`, `--deck-pad`; `#touch-deck { border-top: 2px solid var(--gold-rule) }`; `.deck-dim, .deck-combat { opacity: 0.22 }`; `.deck-back, .deck-more { border: 2px solid var(--brass-border); border-radius: 2px }`; `.deck-name { font-size: var(--deck-label); white-space: nowrap }`; `.deck-grid.deck-small .deck-name { letter-spacing: -0.5px }`; sideways slot `border-width: 1px` in `@media (pointer: coarse) and (orientation: landscape) and (max-height: 500px)`; queue full: `body.input-queue-full .deck-grid > :not(.deck-menu)` greys and sets `pointer-events: none` (so today Open, Back and More are blocked too) | `_datafiles/html/public/static/css/dashboard.css:268-295, 312-374, 1464-1486, 2091-2100` |
| F69 | `--deck-label: 12px` ("six letters fit a 44px button"); JetBrains Mono letters are 0.6em | `_datafiles/html/public/static/css/gomud.css:171`; `tools/jstest/touch-targets.test.js:125-138` |
| F70 | The approved mockup (R20): 48px buttons, 8px gaps, 7px radius, label `font: 10px/1.1 'JetBrains Mono'`; movement radius 3px; Back and More `border: 3px solid` radius 3px; other exits `2px dashed`; empty `transparent` with `1px dashed`; dimmed `opacity: .45`; a shortcut `border: 2px dotted`; the long mark `::after { content: "◢"; right: 2px; bottom: 0; font-size: 8px }`; labels break as `Inter-`/`act`, `Con-`/`sider`; Interact's level draws `‹Back` in cell 0 then Look, Talk, Consider, Search, Loot, Corpse, Open, Give, Craft, two empty | `.superpowers/brainstorm/60407-1795806027/content/final-review.html:2-8, 46-50` (gitignored, `.gitignore:101`) |
| F71 | Tests pinning today's 4x3 sideways: `touchdeck.test.js:72-75` (`[4, 3, true]`, 232px is 48px, 220px is 44px) and `touchdeck-menu-map.test.js:52-84` (12-cell side column, Menu at 11); `touchdeck-moves.test.js:189` compares `tap`'s whole result object | `tools/jstest/` |
| F72 | `touch-targets.test.js`: `MATRIX` (9 sizes, sideways `800x360`), `problems(s, boxW, boxH)` with no edge count, `boxH = h - 2*PAD` sideways; the Map card body `floor(0.45*h) - CARD_CUT 2 - MAP_TITLE 42` with `MAP_TOP` 8 (32-34, 84-86); `LayoutPick.PAD` 6; `mapShape` sideways is 2x4 at the deck's size, no padding (`touchdeck.js:106-108`); the Map cap `max(80px, 45vh)` (`dashboard.css:1444-1446`) | `tools/jstest/touch-targets.test.js:25-90`; `_datafiles/html/public/static/js/layoutpick.js:27` |
| F73 | `dashboard-deck.test.js` loads the real `dashboard.js` in a `vm` sandbox with a fake DOM (`FakeEl`), `setTimeout` pushing into `timers`, `D.setDeckSender(pressed, typed)`, `room(num, v2)`, `at(kind, pred)` | `tools/jstest/dashboard-deck.test.js:1-200` |
| F74 | CI's javascript job (`validate.yml:70-131`): `node --check` every non-vendored tracked `.js` (88-105), then **runs** every `tools/jstest/*.test.js` (110-118) and every `tools/webclient-tests/*.js` (122-130) with plain `node`, each failing the job on a non-zero exit | `.github/workflows/validate.yml:70-131` |
| F75 | `tools/webshot/live-shot.js <shots.json>` drives headless Edge against a running server, with `emulate {width, height, dpr, mobile, touch}` | `tools/webshot/live-shot.js:1-30` |
| F76 | Malia's LAN server: `http://<LAN IP>:8090/webclient`; the IP is DHCP and moves, look it up each time (`Get-NetIPAddress -AddressFamily IPv4`, the Wi-Fi row); hand-test logins come from real creation (`new`), easy names | memory `reference-lan-test-server-access`, `feedback-owner-test-logins-via-real-creation` |
| F77 | `docs/README.md`: `tools/jstest/` row 110, `internal/buttons/context.md` row 223, `coverage.yaml` 224, the 3a-1 plan row 416, `touchdeck.js` row 439 | `docs/README.md` |
| F78 | `config.yaml` has no `Touch` section (`grep -n "^Touch:" _datafiles/config.yaml` prints nothing); D35 adds it with 3b's first key | `_datafiles/config.yaml` |

### Corrections to the spec's facts

| Spec claim | What the code says |
|---|---|
| 7.1 "Open", P25 "Open is gated on a key": reads as an `open` command | No `open` command exists; `open` is a system alias of `unlock` (F36). Open's items run `unlock`, `picklock`, `lock` and `defuse` |
| D36 "with two merchants each verb names its merchant ("Buy: Ana")" | Only `buy` reads a merchant, and `buy ... from #N` does not pin it: `actions.Buy` tries merchant players first, then mobs (`internal/actions/buy.go:333-361` resolves the name, `417-439` iterate players then mobs), so a per-merchant Buy would not reliably reach the merchant it names; `list` lists every merchant, `sell`, `appraise` and `offer` take none (F49). The departure from D36 is owner ruling R23: no room holds two merchants, so one Shop acts on the room's one merchant as typing does (decision B11) |
| F17 "`unlock`, `picklock` take exit or container names" | They read only the first word (`args[0]`), so a two-word name must be quoted; `defuse` reads the whole phrase and must not be quoted (F35, F38) |
| D17 "shop stock by its full catalogue name" | Two rows can share a name (shelved baubles); Buy selects by position, `2.name` (F50) |
| 3a-1 F26 "`FindItem` ... otherwise matches item names by prefix" | It falls through to `items.FindMatchIn`, which reads `!<ItemId>:<uuid>` (F56). 3a-1's decision A13 still holds: no item is named `corpse!...` |
| D24 implies Interact's item list in combat is the only change | `look #N` resolves nothing at shapes (F40), so Look's "what is here" needs clear sight for creatures and players at every state |
| 7.1 Talk "an NPC you see clearly" | Talk with an NPC that has no dialogue file, or a charmed one, opens nothing (`conversation.Talk` nods and stops, `internal/conversation/talk.go:40-45`); the talk marker skips the same NPCs (`marker.go:19-32`). Talk shows only for an NPC with topics, by the one rule `conversation.TopicsFor` (decision B32) |
| 7.1 Give "labelled "Give <item> to <name>"" | A six-character cell cannot hold the sentence: the button carries the person's name, Back the item's name, the aria the full sentence (decision B21, a named departure) |
| 7.1 Bank / Storage "opens Balance (Storage: the list)" | Bank's tap runs `bank` at once (P25), and Storage opens a two-item level, List and Stow, because `stow` needs a home (decision B16, a named departure) |
| P16 / F30 "a merchant mob or player here (`MerchantHere`, which ignores light)" | `MerchantHere` ignores perception too (`internal/actions/shop_sight.go:33-46`), so a hidden merchant would make Shop appear; Shop also needs every merchant here seen clearly (decision B13, review C2) |
| 7.1 Consider acts on "a creature" | Below clear sight Consider lists every figure, players included, as `Figure #N` in `VisibleLabels`' one numbering (aimFigures' order): a player and a creature look alike as shapes, and leaving players out would tell which figure is a creature. Typed `consider` accepts a player (`internal/usercommands/consider.go:37-38`, `ResolveTargetActor`) and an `@N` at shapes (`aimIdForm`, `internal/actions/sight_aim.go:147-153`). At clear sight it lists creatures only, as the spec says (decision B40, a named departure) |
| P25 (plan 3a) "Hood shows only with a worn hooded lantern; Track is bare; a pet's item runs `pet <name>`" | Hood sits under More's Stealth (spec section 9's table, `2026-11-27-touch-command-bar-design.md:242`) and Track under Look's Look around (D8), both levels plan 3b builds, and the pet item has no row until then (it is `Character.Pet`, which `VisibleHere` never lists). This plan builds P25's Open, Bank and Appraise and hands Hood, bare Track and the pet item to 3b ("Handed to later plans"), a named move of part of P25 |
| F39 (this plan, draft) "Traps are never shown to a player" | Typing `defuse` on an untrapped lock already answers "You don't detect any traps on that." before the kit check (`internal/actions/defuse.go:205-207, 226-228`), and `picklock` can print "A trap was triggered!" (`internal/usercommands/picklock.go:83, 105, 232-239`). Traps are not secret from a thief who tries; decision B14 keeps Defuse on every locked lock for another reason |

---

## Owner rulings recorded (2026-11-28)

- **3a-1 open question 1:** `show`, `sethome`, `share`, `history`, `biome`, `map`, `motd`, `spells` and the seven AI companion commands stay typed only ("spells is the only one I'd use and the Cast menu gives the same info"). Task 1 writes "owner 2026-11-28" into each row's reason and makes guard 2 hold it.
- **3a-1 open question 2:** keep A1: `Char.Buttons` holds only the movement cells before any provider. (This plan adds the first provider; the other roles stay blank until their plans.)
- **Guard 9's measure:** cost guards fail on allocations at the spec's bound (2x) and on time only at a wide 4x bound. Task 12 applies it to the real provider.
- **R22 (owner 2026-11-28; spec section 3 row R22):** while asleep, Interact is hidden, its cell empty. Typed play shows a sleeper nothing, and the deck must not let a sleeper read who is in the room. It supersedes the asleep half of draft decision B9 (the combat half stays). The layout hides the cell (`cellShown`, Task 2 Step 8), so no provider can leak it: `BuildTop` and `Open`/`Press` all read `cellShown`, and a level opened awake is refused asleep by `levelCurrent`'s state check (`internal/buttons/level.go:63, 88`). Guard 5 holds it (`TestTouchGuard_ASleeperSeesNoInteract`, Task 11); Malia's punchlist step 10 checks it.
- **R23 (owner 2026-11-28; spec section 3 row R23):** no room holds two merchants; content is fixed instead of building per-merchant shop machinery. The one such room, 5378 (Goodwife Pemberton and Sly Tam), gives Tam a cellar of his own (Task 9), a content guard keeps it so, at run time too: no merchant's wandering reaches another merchant's room, so Old Mabbot walks less far (Task 9, decision B42), and Shop acts on the room's one merchant as typing does, with no `from #id` on Buy lines (Task 10). No player can run a shop: nothing in production writes a player's `Character.Shop` (the writes are a mob's: `internal/mobs/mobs.go:580`, `internal/mobs/crafter.go:134, 617`, `internal/actions/sell.go:413`, `modules/gmcp/gmcp.Mob.go:362-365`; `internal/usercommands/character.go:435` clears the shop of a mob copied from a character; `buy.go:217` only destocks a player's).

---

## Decisions taken without asking

Numbered B1 to B43 so they never collide with the spec's D numbers or 3a-1's A numbers. B4, B5, B9, B10, B11, B13, B14, B16, B21, B26, B27 and B29 were amended and B31 to B39 added after blind review round 1 (2026-11-28); B5, B11, B27 and B36 were amended and B40 to B43 added after blind review round 2 (2026-11-28), from the controller's rulings on that review (the controller's calls, not the owner's, so they sit here); a choice the owner made today is under "Owner rulings recorded", not here.

| # | Decision | Why | If wrong |
|---|---|---|---|
| B1 | The Interact provider lives in `internal/usercommands` (`touch_interact*.go`), registered by `buttons.Register` in an `init` | It reads the commands' own rules (`classifyRecipe`, `sleepingKeepers`, `canLootCorpse`) with no copy; usercommands already imports buttons (`go.go`), so no cycle; guard tests there see it | Move it to a package of its own and export the helpers it reads |
| B2 | `Item` gains `LongSub`: a long press opens the level it names, and the button carries the corner mark. An item never has both `Opens` and `LongSub` (`checkItem` refuses) | 7.1 gives Look and Craft long levels inside Interact's level; F3 shows items had no long press | Model long levels as separate items |
| B3 | D30 for items is generic in `buttons`: on a screen reader connection an item with `LongSub` opens it on a tap through a folded step (`fold:` prefix), and that level's first item is the item's own tap, re-read from the parent on every build. Faces with a long action are folded when the first one exists (plan 3c's Attack), where the case of a tap and a long press that both open levels must be settled | One mechanism for every provider; 3a-2 ships no face with a long action | Each provider folds for itself |
| B4 | `Context` gains `ScreenReader`, true when the connection's report (`cs.ScreenReader`) or the account setting (`u.ScreenReader`, `internal/users/userrecord.go:54`) says so; either changing resets the deck like a deck change (the report through `clientDisplayHandler`, the setting through a `UserSettingChanged` "screenreader" listener, `internal/events/eventtypes.go:542-547`) (amended after review I6) | D30 keys on `Client.Display.screenreader`, but a player who typed `set screenreader on` on a client that reports nothing also has no long press to rely on; a stale fold would leave a level unreachable | Read the report only |
| B5 | `ShortLabel(label, cellChars)` splits a word longer than a line with a hyphen, wraps with `messaging.WrapAnsi`, keeps two lines and ends a cut with `…`; a trailing ` #N` is kept whole and the name before it is cut, so twins in one level stay distinct (review I1; guard 7 holds it for every shipped name); applied in `buttons` to every face, item and Back label; `aria` keeps the full text; `cellChars` 0 sends labels whole. Two items in one built level never show the same label (amended after blind review round 2): two names can shorten alike ("Rusty Iron Sword", "Rusty Iron Shield" at six) and two things can share a name, so `buildLevel`'s `distinctLabels` numbers each clash with a trailing ` #N` in cell order (the aria gets the same number: an item with no aria of its own gets the numbered full label, and an item with its own aria gets the same ` #N` appended), and guard 7 asserts no two labels in one built level are equal. Open's level puts the lock's name first and its actions after it (the Corpse pattern, Task 8), so a verb never eats the object's name in a six-character cell | P18; one wrapper (the unify rule); the mockup draws `Inter-`/`act`; a player who sees two equal buttons cannot tell which one acts on what, even when each press names its object by id | Shorten in the client only, or widen the label to three lines |
| B6 | `Level.More` counts a Back cell on every level: the server's from depth 2, the client's own at depth 1 (`ownedCells(d)` always subtracts one). The client pages with the same rule and does not read `More` | The 3a-1 final review's question; one rule on both sides; the mockup draws `‹Back` on Interact's first level | Server counts only its own Back and the client recomputes |
| B7 | D19: `rooms.(*Room).PerceivedMobOrdinals(viewer)` is extracted from `look`'s roster, which then calls it; `aimFigures` skips a stale-room mob for every caller; labels come from `actions.VisibleLabels`, built only when a level is built, never per round | One count, never `GetMobDuplicateIndex`; guard 9's per-round build stays as measured | Put the index in `VisibleThing` |
| B8 | At shapes a figure is labelled `Figure`, numbered `Figure #2` in `aimFigures` order when several; two corpses of one name are numbered by serial order | D19 covers names; shapes have none | Label figures by aim words (`2.figure`) |
| B9 | In combat Interact offers the D24 list. (The draft's asleep half, "asleep, the free list", is superseded by owner ruling R22: asleep, Interact is hidden by the layout.) | D24 | Per action, edit its `combat` flag |
| B10 | Sight per action: Talk, Give, Steal, Plant and Look's creatures and players need clear sight; Consider, Loot, Assess, Salvage and Look's corpses take a shape; floor items and containers are always clear in `VisibleHere`. Talk also needs the NPC to have something to say (B32) | F40, F41, F42; a label that names someone needs the name | Per action, edit its `Need` |
| B11 | Shop is one item acting on the room's one merchant as typing does: List, Sell, Buy, Appraise, Offer, and no line names a merchant (Buy lines are `buy <row>`). This departs from D36's per-merchant verbs by owner ruling R23 (no room holds two merchants, content fixed and guarded in Task 9). The Buy rows are the stock of the merchant a typed `buy` tries first (`buy.go:364-365, 418-439`) | `buy ... from #N` does not pin the merchant (players are tried first, `buy.go:417-439`), and the other verbs take no merchant (F49); R23 removes the case, and holds at run time: the one merchant on shift who can wander into another's room today, Old Mabbot, is cut back and a guard walks every wanderer's reach (B42; scheduled merchants who visit another merchant's room at lunch are off shift there and not merchants to the shop verbs, B42) | If two merchants still share a room at run time, Buy's rows are the first merchant's, as typing deals with that one first. Two ways that could happen that the guard does not see: a crafter mob with no shop in its template gains one when it crafts (`mob.Character.Shop.StockItem`, `internal/mobs/crafter.go:617`), and the `wealth-gold` planner walks a merchant carrying something to sell to a shop room in its zone (`internal/planners/wealth_gold.go:49-66`; a merchant at home stands in its own vendor room and sells there, `wealth_gold.go:45`, so only one already away from home walks) |
| B12 | The buy catalogue loops move out of `tryPurchaseFromInventory` into `inventoryCatalog`, shared with a new `actions.BuyChoices`; a second row of one name asks `2.name` | A button names exactly a row Buy finds; no copy of the selection | Buttons by catalogue name only, ambiguous on shelves |
| B13 | Shop shows when `MerchantHere`, every merchant here is seen clearly (`Visible.Sees` at `SightFull`; review C2: `MerchantHere` ignores light and perception, `shop_sight.go:33-46`), no `ShopSightRefusal`, and the shop is not shut for sleep unless a keeper sleeps in their own shop (the verb wakes them through `shopOpenFor`) | P16 with no text sent from a build (`RefuseIfShopClosed` sends text); a hidden merchant must not show a Shop | Show only when awake |
| B14 | Open's level is flat: per lock, Unlock (a key), Pick lock (Skullduggery 1 and lockpicks), Lock (unlocked, a key) and Defuse (Skullduggery 3 and a disarm kit, on every locked lock, trapped or not). It acts at once only for a single Unlock. Each gate is the command's own check (B38) | P25. Defuse on every locked lock reveals nothing typing does not: typed `defuse` on an untrapped lock already answers "You don't detect any traps on that." before the kit check (`defuse.go:205-207, 226-228`), so the button costs no secret, and showing it only on trapped locks would mark them at a glance in every room, which typing does not. A pick can spring a trap (`picklock.go:232-239`), so it never runs from one tap (corrected F39) | Offer Defuse only on trapped locks |
| B15 | Lines quote a two-word exit or container name for `unlock`, `lock`, `picklock` (`args[0]`), never for `defuse`, `look` or `get ... from` (whole phrase) | F35, F38, F43 | Rename two-word containers |
| B16 | Bank's tap runs `bank` (P25); Storage opens a two-item level, List (`storage`) and Stow (`stow`). A named departure from spec 7.1's "Bank / Storage: opens Balance (Storage: the list)" (review M6) | P25 outranks scenario 12's tap count; Stow needs a home under Storage (coverage row) | Storage's tap runs `storage` and Stow moves |
| B17 | Craft's tap opens the station's recipes until plan 3e's last action (D22); no long mark yet; recipes are the known ones `classifyRecipe` does not lock, dimmed when materials are missing, grouped by skill; Disenchant joins at an enchanting circle; lines are `craft <name>` with no slot (P14) | P24 interim; one classifier | Show locked recipes dimmed too |
| B18 | P13 is built: a Container row (named for the container, or "Containers" for several) opens Look in plus each content item to take, `stay` | P13 offered both; containers hold quest items players hunt for | Typed only |
| B19 | `actions.ForageableBiome(room)` is extracted from `Forage` and read by the button | One biome rule | Copy the map lookup |
| B20 | Assess dims once the player assessed that corpse (P23's dim, brought forward); Salvage dims while the corpse still holds loot | Cheap, saves a refused press | Leave both live until 3g |
| B21 | Give's last level: the person's name on the button, the item's name on Back (buttons builds Back from the item's label), the full "Give <item> to <name>" in aria. A named departure from spec 7.1's "labelled "Give <item> to <name>"" (review M5) | A 6-character cell cannot hold the sentence; the press is reached only through the item's own button, and Back shows which item | Label the full sentence and let it cut |
| B22 | `actions.DefuseMinRank = 3` replaces the literal in `actions.Defuse` and gates the button | One statement of the rank | Leave the literal |
| B23 | Client: the T and other exits keep coming from `Room.Info` (3a-1 A2); `Char.Buttons` gives the state, roles and shortcuts by cell; the Map tab shows the T while a server level is open | No second copy of exit state; the Map tab has no role cells | Draw the T from `Char.Buttons` |
| B24 | The deck report is its own `Client.Display {deck}` message, sent when its JSON changes and again on every new socket; `touch` is the setting resolved (deck on), never momentary visibility; `cellChars` comes from the button size and `--deck-label` (6 at both sizes) | D40; a keyboard or an open tab would otherwise reset the deck each time | Fold the deck into displayReport's message |
| B25 | The keyboard rule (guard 8): the keyboard hides the deck (plan 1b), the report does not change and an open level stays | Spec gives no other keyboard behaviour | Keyboard sends the deck to the top |
| B26 | Finger down: cells patch in place (each button keeps its element) when the cell count is unchanged; otherwise the redraw runs. The press sends the id recorded under the finger at touchstart, never the patched content's (B37) | D12; the element under the finger must survive | Defer every redraw to finger up |
| B27 | P24 interim: role cells with no provider are empty slots; prompt: the T dimmed; dialogue: the T live, other cells blank; combat: the T dimmed as 2b draws it, roles live; asleep: no other-exits cell (Wake is 3b's) and no Interact (R22); no Hint, no Look around, no corpse trigger, no dropped-spell renew, no Taunt, no Craft repeat, no enchant slot. A conversation (Talk opens it) and lock picking (picklock's interactive prompt, `internal/usercommands/picklock.go:180-196`) still need a typed answer until plan 3f's prompt and dialogue buttons; the patch notes say so in one plain line (amended after blind review round 2). A desktop with Touch controls set to Always, or a tablet driven by a mouse, has no long press (`longpress.js` listens to touch events only, F65), so Look's "what is here" is out of its reach; folding for pointer-only clients needs a new field in the deck report and a server rule, which is not trivial, so it is handed on (review M4) | What each later plan's data looks like before it lands | Hide the deck in states with no buttons |
| B28 | No `Touch` config section: 2 s and 500 ms are protocol and input constants in `touchdeck.js` | No tuning number in this plan (F78) | Add `Touch` now |
| B29 | 3a-1's buttons-package probe tests stay as unit tests of the mechanism; the usercommands probe guards (`lookAtEverything`) are replaced by the real provider, and `lookAtEverything` stays only for guard 6's can-fail test, which builds a bad Interact from it (`button_home_guard_test.go:138`) | The buttons package cannot import usercommands; the can-fail test needs an Interact it can break | Delete the buttons probes too |
| B30 | P28 "an invisible creature" is a concealed creature the viewer cannot perceive, paired with one a `see-hidden` viewer does perceive | No invisible flag exists (`grep -n "Invisible" internal/conditions/conditionspec.go` finds nothing) | Owner names another state |
| B31 | `buttons.Item` gains `Holds func(*Context) bool`, the press-time check for an object `Visible` does not list; `itemSeen` (Press and Open) refuses an item whose `Holds` reports false. Bound with it: carried items for Give, Plant, Sell, Appraise, Offer and Disenchant (`carries`), a container's contents (`inContainer`), recipes (`recipeHolds`: known, light to work, not locked) (review M9) | `Item.Ref` binds only to what `VisibleHere` lists; a press after the object left would otherwise run a line the command refuses, and a container's item buttons were bound to the container only | Bind by Ref and let the commands refuse |
| B32 | Talk shows only for an NPC with something to say: `conversation.TopicsFor(mob)` (a dialogue file, not charmed), exported once and read by `Marker`, `Talk` and the provider (review I2) | `conversation.Talk` opens nothing for those NPCs (`talk.go:40-45`), and the marker already skips them; one rule, three callers (the unify rule) | Show Talk for every awake NPC and let it nod |
| B33 | R23's content fix: Sly Tam moves to a new cellar, room 6470, **down** from 5378 (flat -7, -6, -1; `coord:` -17, 11, -1), the stair `up` back; room id 6470 is the global next free because the zone's "next" (5390) belongs to The Empty Reach | Down into negative z is the skill's cellar rule and crawls into a level no room of the zone uses; north would crawl onto 5380; the coordinate scan is empty there (F84, Task 9) | East (flat -6, -6) or south (-7, -5) off the common room |
| B34 | Tam's shop save is keyed by room (F83), so the move starts his shop fresh at `9172-room6470.yaml`; no deploy note and no migration | The owner wipes shop, mob and room instance saves on every deploy (owner 2026-11-02), so every shop starts fresh at the next deploy anyway | Write a migration that moves shop saves when a keeper's room changes |
| B35 | The phone Map card gets a floor of 156px (`--drawer-cap: max(80px, 45vh, 156px)`), the Map tab's two rows at 48px plus the space above, the title bar and the cut, so 780x304 and 800x304 fit (Task 14 shows the arithmetic: a 92px card body at 304px today, 112px needed for the two rows and the 8px above them) | The fact review found the Map tab check fails at 304px; a Samsung in Chrome sideways is 780x304, Malia's own device | Drop the Map tab check at 304px, or one row of eight there |
| B36 | After a press in a stay level, every tap but Menu and Back waits for the server's refresh or a reset (each clears the wait and sets its own 500 ms hold), at most `OPEN_TIMEOUT_MS` (review M2). The wait is its own field, `stayUntil`, beside `guardUntil`, because Menu and Back never move and must not freeze for two seconds (review M12, amended after blind review round 2) | A second tap could land on a cell the refresh is about to move; the server always answers a stay press with a refresh or a reset (`buttonLineDoneHandler`, `stalePress`) | Rely on the 500 ms hold the refresh brings |
| B37 | The press after a finger-down patch sends the id recorded at touchstart (`_deckFingerDown`); if the cell was redrawn, the server refuses it as stale and resets (review I3) | The player touched the old button; running the new one would act on what they never chose | Defer the redraw to finger up |
| B38 | One statement each of the commands' gates the provider reads: `keyFor` (unlock and lock, review I7), `findLockpicks` (picklock), `actions.FindDisarmKit` (defuse), `actions.TooDarkToCraft` (craft, already one), `len(room.GetMobs(rooms.FindMerchant)) > 0` (offer's own test) (review M3) | The unify rule: the button and the command agree because they call the same function | Copy the checks into the provider |
| B39 | `BuyChoices` counts shelf rows on a copy trimmed by `EnforceAffixedCap` as Buy trims before selecting (`buy.go:545`); the living shop is never changed by a level build | Row positions (`2.name`) must match what Buy sees at the press; a build must not mutate a shop | Trim the living shop and save it from the build |
| B40 | Consider lists the creatures at clear sight and every figure, players included, below it, all as `VisibleLabels` names them (one `Figure #N` numbering); guard 5 holds that one player and one creature at shapes read alike (`TestTouchGuard_ConsiderAtShapesDoesNotTellAPlayerFromACreature`). A departure from spec 7.1's "creature", recorded in the corrections table | Typed `consider` accepts a player (`consider.go:37-38`) and `@N` at shapes (`sight_aim.go:147-153`); a creature-only list at shapes would mark which figure is a creature | Players at every sight (Consider in the NPC room would then pick between the NPC and the other player), or never (the shape leak) |
| B41 | Below clear sight every corpse gets a creature corpse's rows: Loot when it holds something you may take, Assess, and Salvage outside a fight (`creatureCorpse`); at clear sight a player's corpse has Assess only (D1). Guard 5 holds it (`TestTouchGuard_CorpseRowsAtShapesDoNotTellWhoseCorpse`) (review M1) | A corpse's name is hidden below clear sight (`Corpse.NameAt`), and a row only a creature corpse had would tell whose it is; typed `loot` takes from any corpse (no player-corpse refusal in `loot.go`) and typed `salvage` refuses a player's corpse with its own line (`salvage.go:153-157`), so a press reveals no more than typing | Hide Loot and Salvage below clear sight (no looting in the dark by touch) |
| B42 | R23 at run time: Old Mabbot's `maxwander` drops from 4 to 2 (he reached 5378, four exits from his spawn at 5373, and would reach Tam's cellar at five), and `TestNoMerchantWandersIntoAnotherMerchantsRoom` walks every merchant spawn's reach, `maxwander + 1` exits within its zone over every exit, failing on a room where another merchant spawns, reusing the package's existing `wanderReach` (F92). The world scan found no other wandering merchant (Task 9 intro). Two limits, stated so the guard is not read as more than it is: (1) the walk follows only `Room.Exits`, while the game's wanderer picks through `GetRandomKnownExit`, `randomExit` and `permanentExits()`, which add the exits of the room's active mutators (`internal/mobcommands/wander.go:39-48`; `internal/rooms/rooms.go:1632-1646`; `internal/rooms/known_exits.go:158-176`), so a mutator exit that opens a path to another merchant's room is not walked (none checked today; the existing `wanderReach` has the same limit for the night-trade guard); (2) six scheduled merchants stand in another merchant's spawn room at lunch (9322 in 5602, 9333 in 5605, 9301, 9303 and 9306 in 5516, 85 in 423; the controller's scan of 2026-11-28, not re-run here). That does not break R23: the shop verbs find a merchant through `FindMerchant`, which leaves an off-shift keeper out (`internal/rooms/rooms.go:1991`), and `MerchantHere` asks it (`internal/actions/shop_sight.go:37`), so a lunch visitor is not a second merchant there. Old Mabbot is the one merchant on shift who can wander into another's room | A wanderer steps while `WanderCount <= MaxWander` (`wander.go:100-115, 147`) inside its zone (`wander.go:118, 133`); no room or zone flag keeps a mob out (none found by grep), so the mob's own number is the least change; a shopkeeper wanders through the `wealth-gold` planner even with no `wander` idle command (`wealth_gold.go:69-70`) | A room flag that keeps wanderers out (new engine behaviour, owner's call), or `maxwander: 0` for Mabbot (a peddler who never walks) |
| B43 | Look's long press, and its corner mark, are set only when "what is here" lists something (`lookThings`), and that level does not apply when empty; Look's aria is "Look at the room" | A mark that opens an empty level misleads; "Look around" is plan 3b's name for Scan and Track (D8), so the aria must not take it | Always set the long press and show an empty level |

---

## File map

**New files**

| Path | Responsibility |
|---|---|
| `internal/buttons/fold.go` | `foldStep`, `foldItem`, `cleanPath`, `foldedTap` (D30 for items) |
| `internal/buttons/fold_test.go` | Long-press items, the fold, Walk through both |
| `internal/buttons/label.go` | `ShortLabel`, `labelWrap` (P18; a trailing ` #N` kept), `distinctLabels` (no two labels alike in one built level, B5) |
| `internal/buttons/label_test.go` | Its cases, twins distinct, a built level's clash numbered |
| `internal/rooms/perceived_ordinals_test.go` | `PerceivedMobOrdinals` |
| `internal/actions/visible_labels.go` | `VisibleLabels` (D19, B8), `FigureRef` (one parse of a figure's ref, review M8) |
| `internal/actions/visible_labels_test.go` | Its tests, and the stale-room figure |
| `internal/actions/buy_choices_test.go` | `BuyChoices`, `choicesNamed`, the cap counted on a copy |
| `internal/usercommands/touch_interact.go` | The provider, the action table, the scan helpers, Look, Talk, Consider, Search |
| `internal/usercommands/touch_interact_floor.go` | Get, Loot, Corpse, Container, `inContainer` |
| `internal/usercommands/touch_interact_locks.go` | Open, Give, Steal, Plant, `carries` |
| `internal/usercommands/touch_interact_trade.go` | Shop (`dealer`), Bank, Storage, Craft (`recipeHolds`), Forage |
| `internal/usercommands/touch_interact_test.go` | Each action's rule |
| `internal/usercommands/touch_interact_guard_test.go` | Guards 1, 4, 5, 6 on the spec fixtures; P28 server cases; the asleep case (R22); the Line press-time guard |
| `_datafiles/world/dogmud/rooms/north_road_north/6470.yaml` | The Lake & Ladle, Cellar: Sly Tam's room (R23) |
| `internal/guards/one_merchant_a_room_guard_test.go` | No room spawns two merchants and no merchant wanders into another's room (R23, B42), each with its can-fail test; the wander walk is the existing `wanderReach` (`shop_night_trade_guard_test.go:408`, F92), not a new one |
| `internal/guards/touch_label_guard_test.go` | Guard 7's label half |
| `tools/jstest/touchdeck-buttons.test.js` | Guard 8: the protocol state, server cells, paging, patch |

**Modified files** (task in brackets): `internal/buttons/coverage.yaml` [1, 13]; `internal/guards/touch_coverage_guard_test.go` [1]; `internal/buttons/provider.go`, `level.go`, `walk.go`, `context.go`, `layout.go`, `level_test.go`, `layout_test.go`, `top_test.go` [2]; `internal/buttons/level.go`, `top.go`, `internal/users/screenreader.go`, `modules/gmcp/gmcp.ClientDisplay.go`, `modules/gmcp/gmcp.Buttons.go`, `modules/gmcp/gmcp_client_display_deck_test.go` [3]; `internal/rooms/rooms.go`, `roomdetails.go`, `internal/actions/sight_aim.go`, `visible_here.go` [4]; `internal/actions/forage.go`, `buy.go`, `defuse.go` [5]; `internal/conversation/marker.go`, `talk.go`, `modules/gmcp/gmcp.Buttons_test.go` [6]; `internal/usercommands/unlock.go`, `lock.go`, `picklock.go`, `internal/actions/defuse.go` [8]; `_datafiles/world/dogmud/rooms/north_road_north/5378.yaml`, `mobs/north_road_north/9172-sly_tam.yaml`, `mobs/north_road_north/9174-old_mabbot.yaml`, `internal/guards/testdata/lighting_daycycle.golden`, `lighting_parity.golden` [9]; `internal/usercommands/skill.disenchant.go` [10]; `internal/usercommands/button_roundtrip_test.go`, `button_home_guard_test.go` [11]; `modules/gmcp/gmcp.ButtonsCost_test.go` [12]; `touchdeck.js`, `dashboard.css`, `tools/jstest/touchdeck.test.js`, `touchdeck-menu-map.test.js`, `touch-targets.test.js`, `dashboard-deck.test.js` [14]; `touchdeck.js`, `dashboard.js`, `dashboard-deck.test.js` [15]; `touchdeck.js`, `touchdeck-moves.test.js` [16, 17]; `dashboard.js`, `dashboard.css`, `webclient-pure.html`, `char-handler-shadowing.js`, `touch-frame.js`, `dashboard-deck.test.js`, `webclient-input-queue.test.js` [18]; `docs/README.md`, `docs/PATCH_NOTES.md`, the `context.md` of `internal/buttons`, `internal/usercommands`, `internal/actions`, `internal/rooms`, `internal/users`, `internal/conversation`, `internal/guards`, `modules/gmcp` [19].

---

## Task list

1. Coverage rows: the owner's typed-only rulings of 2026-11-28
2. `internal/buttons`: long-press items, the screen reader fold, `More` counts the Back cell, Interact hidden asleep
3. `internal/buttons`: labels that fit their cell (P18); a screen reader change resets the deck
4. D19: perceived ordinals, the roster, stale-room figures, `VisibleLabels`
5. Shared rules the provider reads: `ForageableBiome`, `BuyChoices`, `DefuseMinRank`
6. Interact: the provider, the action list, Look, Talk, Consider, Search
7. Interact: Get, Loot, Corpse, Container (P13)
8. Interact: Open (P25), Give, Steal, Plant
9. Content: Sly Tam's cellar, Old Mabbot's reach, and the one-merchant guard (owner ruling R23)
10. Interact: Shop (P16), Bank, Storage, Craft (P14), Forage
11. Guards 1, 4, 5 and 6 with the real provider; P28; the Line press-time guard
12. Guard 9 with the real provider; guard 7's label half
13. Coverage: the 26 rows get their built homes
14. Client: the 5x3 sideways column (R19, D37) and guard 7's size matrix
15. Client: the deck report (D40, P18)
16. Client: the protocol state (section 6, P2, P3, P6, the keyboard rule); guard 8
17. Client: server cells, levels and paging (P4, P5, P8), drawing and patching
18. Client: wiring (`dashboard.js`, the page, long press D12, queue full, Map tab P11)
19. Docs: `context.md` files, `docs/README.md`, patch notes
20. Full gate and the headless check
21. PR
22. Malia's check on the S21

The plan is 22 tasks; see open question 1 on splitting.

---

### Task 1: Coverage rows: the owner's typed-only rulings of 2026-11-28

**Files:**
- Modify: `internal/buttons/coverage.yaml` (rows at F61)
- Modify: `internal/guards/touch_coverage_guard_test.go` (a new test after `TestTouchCoverage_CanFail`)

- [ ] **Step 1: Write the failing test**

Append to `internal/guards/touch_coverage_guard_test.go`:

```go
// touchOwnerTypedOnly are the verbs the owner ruled typed only on
// 2026-11-28 (touch plan 3a-1's open question 1): their rows must stay
// typed and cite the ruling, so a later plan cannot quietly give them a
// button.
var touchOwnerTypedOnly = []string{`show`, `sethome`, `share`, `history`, `biome`, `map`, `motd`, `spells`,
	`companion-ai`, `companion-ask`, `companion-boundary`, `companion-court`, `companion-part`,
	`companion-stay`, `companion-unstick`}

// ownerTypedProblems names each ruled verb whose row is missing, is not
// typed, or does not cite the ruling.
func ownerTypedProblems(rows []touchCoverageRow, verbs []string) []string {
	byVerb := map[string]touchCoverageRow{}
	for _, r := range rows {
		byVerb[strings.TrimSpace(r.Verb)] = r
	}
	var problems []string
	for _, v := range verbs {
		r, ok := byVerb[v]
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf(`%q has no row`, v))
		case r.Typed == ``:
			problems = append(problems, fmt.Sprintf(`%q must stay typed only (owner 2026-11-28)`, v))
		case !strings.Contains(r.Typed, `owner 2026-11-28`):
			problems = append(problems, fmt.Sprintf(`%q: its reason must cite "owner 2026-11-28"`, v))
		}
	}
	return problems
}

// The owner's ruling holds: each verb stays typed and cites it.
func TestTouchCoverage_OwnerTypedOnlyRowsHold(t *testing.T) {
	require.Empty(t, ownerTypedProblems(loadTouchCoverage(t), touchOwnerTypedOnly))
}

// The ruling check can fail: a home, a reason without the ruling and a
// missing row are each named.
func TestTouchCoverage_OwnerTypedOnlyCanFail(t *testing.T) {
	rows := []touchCoverageRow{{Verb: `show`, Home: `More > People`, Plan: `3b`}, {Verb: `map`, Typed: `the Map tab`}}
	require.Equal(t, []string{
		`"show" must stay typed only (owner 2026-11-28)`,
		`"map": its reason must cite "owner 2026-11-28"`,
		`"motd" has no row`,
	}, ownerTypedProblems(rows, []string{`show`, `map`, `motd`}))
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./internal/guards/ -run 'TestTouchCoverage_OwnerTyped' -count=1`
Expected: `TestTouchCoverage_OwnerTypedOnlyRowsHold` FAILS listing 15 verbs whose reason does not cite the ruling; `..._CanFail` passes.

- [ ] **Step 3: Cite the ruling in each row**

Edit `internal/buttons/coverage.yaml`, one Edit per row (old, new):

| Old | New |
|---|---|
| `typed: "a reference line about the biome; Look shows the room"` | `typed: "a reference line about the biome; Look shows the room (owner 2026-11-28)"` |
| `typed: "an event log, rarely read"` | `typed: "an event log, rarely read (owner 2026-11-28)"` |
| `typed: "the Map tab shows the map"` | `typed: "the Map tab shows the map (owner 2026-11-28)"` |
| `typed: "the message of the day shows at login"` | `typed: "the message of the day shows at login (owner 2026-11-28)"` |
| `typed: "a setting with named choices, rarely changed"` | `typed: "a setting with named choices, rarely changed (owner 2026-11-28)"` |
| `typed: "an amount of gold (R13)"` | `typed: "an amount of gold (R13; owner 2026-11-28)"` |
| `typed: "showing an item to someone is rare and social"` | `typed: "showing an item to someone is rare and social (owner 2026-11-28)"` |
| `typed: "Cast's own levels list the spells you know"` | `typed: "Cast's own levels list the spells you know (owner 2026-11-28)"` |

Then one Edit with `replace_all: true`: old `typed: "AI companion module, off by default; free text to a companion"`, new `typed: "AI companion module, off by default; free text to a companion (owner 2026-11-28)"` (seven rows).

Check first that `share`'s old text occurs once: `grep -n 'an amount of gold (R13)' internal/buttons/coverage.yaml` (expected: line 348 only).

- [ ] **Step 4: Run the guards**

Run: `go test ./internal/guards/ -run 'TestTouchCoverage' -count=1`
Expected: `ok`.

- [ ] **Step 5: Sabotage**

Change `(owner 2026-11-28)` on the `spells` row back to nothing. Run step 4: `TestTouchCoverage_OwnerTypedOnlyRowsHold` FAILS naming `"spells"`. Restore and re-run: `ok`.

- [ ] **Step 6: Commit**

```bash
git add internal/buttons/coverage.yaml internal/guards/touch_coverage_guard_test.go
git commit -F - <<'EOF'
test(guards): the owner's typed-only rulings hold in the coverage table (#779)

show, sethome, share, history, biome, map, motd, spells and the seven AI
companion commands stay typed only (owner 2026-11-28); each row cites the
ruling and guard 2 refuses a row that drops it.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 2: `internal/buttons`: long-press items, the screen reader fold, `More` counts the Back cell, Interact hidden asleep

**Files:**
- Create: `internal/buttons/fold.go`, `internal/buttons/fold_test.go`
- Modify: `internal/buttons/provider.go` (`Item`, after `Sub string` at line 55: `LongSub`, `Holds`; `checkItem` at 237)
- Modify: `internal/buttons/context.go` (whole struct and two constructors)
- Modify: `internal/buttons/level.go` (`Open` item case 39-43; `itemSeen` 91-95; `buildLevel` 114-127, 156-170; `ownedCells` 213-221; `Press` item case 265-269)
- Modify: `internal/buttons/walk.go` (`walkLevel` 51-77)
- Modify: `internal/buttons/level_test.go` (`TestLevels_MoreWhenTheListRunsPastTheDeck` 302-322)
- Modify: `internal/buttons/layout.go` (`cellShown` 130-142: Interact hidden asleep, R22), `internal/buttons/layout_test.go` (57-71), `internal/buttons/top_test.go` (69-87)

- [ ] **Step 1: Write the failing tests**

Create `internal/buttons/fold_test.go`:

```go
package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/stretchr/testify/require"
)

// lookLongProbe is Interact as 7.1 shapes Look: a tap runs "look", a long
// press opens "what is here" (one item per thing seen).
func lookLongProbe() FuncProvider {
	return FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(ctx *Context, d Descriptor) (LevelFace, bool) {
			switch {
			case len(d.Path) == 0:
				return LevelFace{Items: []Item{{Key: "look", Label: "Look", Line: "look", LongSub: "look"}}}, true
			case len(d.Path) == 1 && d.Path[0] == "look":
				lf := LevelFace{}
				for _, th := range ctx.Visible().Things {
					lf.Items = append(lf.Items, Item{Label: th.Name, Ref: th.Ref, Need: messaging.SightShapes, Line: "look " + th.Ref})
				}
				return lf, true
			}
			return LevelFace{}, false
		}}
}

// itemByKey is the button in lv whose item has key, through lookup.
func itemByKey(t *testing.T, ctx *Context, lv Level, key string) Button {
	t.Helper()
	for _, b := range lv.Items {
		if itemKey(lookup(ctx.User.UserId, b.Id).item) == key {
			return b
		}
	}
	t.Fatalf("no item %q in the level", key)
	return Button{}
}

// B2: a long press on an item with LongSub opens its level, one deeper, with
// a Back; the button carries the mark; a long Press on it is stale and a
// tap runs its line.
func TestLevels_ALongPressOpensAnItemsLongLevel(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookLongProbe()))
	ctx := ctxFor(viewer, room, upright)
	first := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	look := itemByKey(t, ctx, first, "look")
	require.True(t, look.Long, "the corner mark")
	require.True(t, look.LongOpens)
	require.False(t, look.Opens)
	require.False(t, Press(ctx.Fresh(), look.Id, true).OK, "a long press opens, never presses")
	require.Equal(t, "look", Press(ctx.Fresh(), look.Id, false).Line)

	first = Open(ctx, RoleId(viewer.UserId, RoleInteract), 2, false).Level
	look = itemByKey(t, ctx, first, "look")
	res := Open(ctx, look.Id, 3, true)
	require.False(t, res.Reset)
	require.NotNil(t, res.Level.Back, "a second level has the server's Back")
	require.Len(t, res.Level.Items, 3, "Keshd, the guard and the pebble")
}

// D30, B3: a screen reader gets no long press. The item's tap opens its long
// level, whose first item is the item's own tap; no level is added, and the
// fold survives Back and a rebuild.
func TestLevels_AScreenReaderFoldsALongLevelIntoTheTap(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookLongProbe()))
	ctx := ctxFor(viewer, room, upright)
	ctx.ScreenReader = true
	first := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	look := itemByKey(t, ctx, first, "look")
	require.False(t, look.Long, "no long press for a screen reader")
	require.True(t, look.Opens, "the tap opens the long level")

	folded := Open(ctx, look.Id, 2, false).Level
	require.Len(t, folded.Items, 4, "the tap's own item, then the three things")
	tap := folded.Items[0]
	require.Equal(t, "Look", tap.Label)
	require.Equal(t, "look", Press(ctx.Fresh(), tap.Id, false).Line, "the folded tap runs the item's line")

	back := Open(ctx, folded.Back.Id, 3, false).Level
	look = itemByKey(t, ctx, back, "look")
	again := Open(ctx, look.Id, 4, false).Level
	require.Equal(t, "Look", again.Items[0].Label, "the fold is re-read on every build")
}

// B2: an item may open on a tap or on a long press, never both, and no step
// may start with the fold marker.
func TestCheckItem_RefusesAnItemThatOpensBothWaysOrNamesAFoldStep(t *testing.T) {
	require.Error(t, checkItem(RoleInteract, Item{Label: "x", Opens: true, Sub: "a", LongSub: "b"}))
	require.Error(t, checkItem(RoleInteract, Item{Label: "x", Opens: true, Sub: foldStep + "a"}))
	require.Error(t, checkItem(RoleInteract, Item{Label: "x", Line: "look", LongSub: foldStep + "a"}))
	require.NoError(t, checkItem(RoleInteract, Item{Label: "x", Line: "look", LongSub: "a"}))
}

// Guard 4 with a long level: Walk follows LongSub, so the walk reaches the
// long level's items, at depth 2, and never past MaxDepth, folded or not.
func TestWalk_FollowsAnItemsLongLevel(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookLongProbe()))
	for _, sr := range []bool{false, true} {
		ctx := ctxFor(viewer, room, upright)
		ctx.ScreenReader = sr
		lines := map[string]int{}
		Walk(ctx, func(v Visit) {
			require.LessOrEqual(t, v.Depth, MaxDepth)
			if v.Item != nil && !v.Item.Opens {
				lines[v.Press(false).Line] = v.Depth
			}
		})
		require.Equal(t, 2, lines["look #761"], "screen reader %v: the long level's item at depth 2", sr)
	}
}
```

Edit `internal/buttons/level_test.go`, old:

```go
	more := RoleId(viewer.UserId, RoleMore)
	require.False(t, Open(ctxFor(viewer, room, upright), more, 1, false).Level.More, "12 items fill 12 cells")
	n = 13
	require.True(t, Open(ctxFor(viewer, room, upright), more, 2, false).Level.More)
	require.False(t, Open(ctxFor(viewer, room, sideways), more, 3, false).Level.More, "sideways owns 14 cells (Menu is the client's)")
```

New:

```go
	// Every level has a Back in its first cell, the client's own on a first
	// level (P4, plan 3a-2 decision B6), so an upright level owns 11 cells.
	more := RoleId(viewer.UserId, RoleMore)
	n = 11
	require.False(t, Open(ctxFor(viewer, room, upright), more, 1, false).Level.More, "11 items fill the 11 cells beside Back")
	n = 12
	require.True(t, Open(ctxFor(viewer, room, upright), more, 2, false).Level.More)
	n = 13
	require.False(t, Open(ctxFor(viewer, room, sideways), more, 3, false).Level.More, "sideways owns 13 cells (Menu is the client's, Back takes one)")
	n = 14
	require.True(t, Open(ctxFor(viewer, room, sideways), more, 4, false).Level.More)
```

(Leave the earlier `n := 12` line as it is; the new lines reassign `n`.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/buttons/ -count=1`
Expected: FAIL to compile: `unknown field LongSub in struct literal`, `ctx.ScreenReader undefined`, `undefined: foldStep`.

- [ ] **Step 3: `Item.LongSub` and its check**

Edit `internal/buttons/provider.go`, old:

```go
	// Opens makes a tap open the deeper level named by Sub.
	Opens bool
	Sub   string
}
```

New:

```go
	// Opens makes a tap open the deeper level named by Sub.
	Opens bool
	Sub   string
	// LongSub makes a long press open the deeper level it names (spec 7.1:
	// Look's "what is here", Craft's recipes); the button then carries the
	// corner mark. An item never both opens on a tap and has a LongSub
	// (checkItem). On a screen reader connection buildLevel folds it (D30):
	// its tap opens this level, whose first item is the item's own tap.
	LongSub string
	// Holds is the press-time check for an object Visible does not list (a
	// carried item, a container's content, a recipe): nil means none. Press
	// and Open refuse the item, as stale, when it reports false. It reads
	// the fresh ctx it is given, never state captured at build (B31).
	Holds func(*Context) bool
}
```

Edit `internal/buttons/level.go`, old (`itemSeen`, 91-95):

```go
// itemSeen is the press-time object check (section 6): the item's object is
// still here and seen at the sight its action needs.
func itemSeen(ctx *Context, it Item) bool {
	return it.Ref == `` || ctx.Visible().Sees(it.Ref, it.Need)
}
```

New:

```go
// itemSeen is the press-time object check (section 6): the item's object is
// still here and seen at the sight its action needs, and an object Visible
// does not list still holds (Item.Holds, B31).
func itemSeen(ctx *Context, it Item) bool {
	if it.Ref != `` && !ctx.Visible().Sees(it.Ref, it.Need) {
		return false
	}
	return it.Holds == nil || it.Holds(ctx)
}
```

Append to `internal/buttons/fold_test.go`:

```go
// B31 (review M9): an item bound to an object Visible does not list carries
// a Holds check; a press after it stops holding is refused as stale, and
// Open refuses it too, so the button never acts on what is gone.
func TestLevels_HoldsGatesThePressAndTheOpen(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	ctx := ctxFor(viewer, room, upright)
	held := true
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			hold := func(*Context) bool { return held }
			return LevelFace{Items: []Item{
				{Key: "sell", Label: "Sell", Line: "sell !1:x", Holds: hold},
				{Key: "more", Label: "More", Opens: true, Sub: "more", Holds: hold},
			}}, true
		}}))
	lv := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	require.True(t, Press(ctx.Fresh(), lv.Items[0].Id, false).OK, "premise: it holds, the press runs")
	lv = Open(ctx.Fresh(), RoleId(viewer.UserId, RoleInteract), 2, false).Level
	held = false
	require.False(t, Press(ctx.Fresh(), lv.Items[0].Id, false).OK, "gone since the build: stale")
	require.True(t, Open(ctx.Fresh(), lv.Items[1].Id, 3, false).Reset, "an item that opens is refused the same way")
}
```

(Check first: `OpenResult` carries `Reset bool` and `PressResult` `OK bool` (F10, F13, `internal/buttons/level.go:26-56, 225-272`); use the field names there.)

Edit `internal/buttons/provider.go`, old:

```go
func checkItem(slot string, it Item) error {
	switch it.Home {
```

New:

```go
func checkItem(slot string, it Item) error {
	if it.Opens && it.LongSub != `` {
		return fmt.Errorf("buttons: %s level item %q opens on a tap and on a long press; give it one", slot, it.Label)
	}
	if strings.HasPrefix(it.Sub, foldStep) || strings.HasPrefix(it.LongSub, foldStep) {
		return fmt.Errorf("buttons: %s level item %q names a step starting %q, which buttons keeps for folded levels", slot, it.Label, foldStep)
	}
	switch it.Home {
```

Also extend `checkItem`'s doc comment with one sentence: "It also refuses an item that opens both ways (B2) or names a fold step." (`strings` and `fmt` are already imported, F5's file header.)

- [ ] **Step 4: Create `internal/buttons/fold.go`**

```go
package buttons

import (
	"slices"
	"strings"
)

// foldStep starts a path step a screen reader fold made (D30): an item's
// LongSub reached by a tap. Providers never see it: buildLevel hands them
// the path with it stripped (cleanPath), and checkItem refuses a provider
// step that starts with it.
const foldStep = `fold:`

// foldItem is it as a screen reader connection gets it (D30): such a client
// has no long press, so an item whose long press opens a level opens it on a
// tap instead, through a folded step. Any other item is unchanged.
func foldItem(it Item) Item {
	if it.LongSub == `` {
		return it
	}
	it.Opens, it.Sub, it.LongSub = true, foldStep+it.LongSub, ``
	return it
}

// cleanPath is d as its provider sees it: every folded step back to the
// LongSub it was made from.
func cleanPath(d Descriptor) Descriptor {
	out := d
	out.Path = slices.Clone(d.Path)
	for i, step := range out.Path {
		out.Path[i] = strings.TrimPrefix(step, foldStep)
	}
	return out
}

// foldedTap is the first item of a folded level: the tap of the item whose
// LongSub d's last step folded, read from the parent level as the provider
// builds it now, so Back and a stay refresh rebuild it with current data.
// It returns nil, true when d's last step is not folded or the item has no
// tap line; nil, false when the parent no longer offers that item, so the
// level no longer applies.
func foldedTap(ctx *Context, p Provider, d Descriptor) (*Item, bool) {
	if len(d.Path) == 0 || !strings.HasPrefix(d.Path[len(d.Path)-1], foldStep) {
		return nil, true
	}
	sub := strings.TrimPrefix(d.Path[len(d.Path)-1], foldStep)
	parent, ok := p.Level(ctx, cleanPath(d.parent()))
	if !ok {
		return nil, false
	}
	for _, cand := range parent.Items {
		if cand.LongSub != sub {
			continue
		}
		if cand.Line == `` {
			return nil, true
		}
		tap := Item{Key: foldStep + itemKey(cand), Label: cand.Label, Aria: cand.Aria, Icon: cand.Icon, Dim: cand.Dim,
			Home: cand.Home, Kind: cand.Kind, Ref: cand.Ref, Need: cand.Need, Line: cand.Line}
		return &tap, true
	}
	return nil, false
}
```

- [ ] **Step 5: `Context.ScreenReader`**

Edit `internal/buttons/context.go`, old:

```go
type Context struct {
	User  *users.UserRecord
	Room  *rooms.Room
	State string
	Deck  connections.DeckReport

	sight   *messaging.SightDecision
	visible *actions.Visible
}

// NewContext is u's context in room, on the deck u's connection reported.
func NewContext(u *users.UserRecord, room *rooms.Room) *Context {
	return &Context{User: u, Room: room, State: StateOf(u), Deck: connections.GetClientSettings(u.ConnectionId()).Deck}
}
```

New:

```go
type Context struct {
	User  *users.UserRecord
	Room  *rooms.Room
	State string
	Deck  connections.DeckReport
	// ScreenReader is true when the connection's Client.Display report says
	// a screen reader runs, or the account's screen reader setting is on
	// (D30, B4): no long press, so long levels fold into their tap's level.
	ScreenReader bool

	sight   *messaging.SightDecision
	visible *actions.Visible
}

// NewContext is u's context in room, on the deck u's connection reported,
// folded for a screen reader by the report or the account setting.
func NewContext(u *users.UserRecord, room *rooms.Room) *Context {
	cs := connections.GetClientSettings(u.ConnectionId())
	return &Context{User: u, Room: room, State: StateOf(u), Deck: cs.Deck, ScreenReader: cs.ScreenReader || u.ScreenReader}
}
```

(`users.UserRecord.ScreenReader` is the account setting, `internal/users/userrecord.go:54`. Either source changing resets the deck: the report in Task 3 Step 5 through `clientDisplayHandler`, the setting through `buttonsSettingChangedHandler`.)

Edit, old:

```go
	return &Context{User: c.User, Room: c.Room, State: StateOf(c.User), Deck: c.Deck}
}
```

New:

```go
	return &Context{User: c.User, Room: c.Room, State: StateOf(c.User), Deck: c.Deck, ScreenReader: c.ScreenReader}
}
```

- [ ] **Step 6: `Open`, `buildLevel`, `ownedCells`, `Press`**

Edit `internal/buttons/level.go`, old:

```go
	case entryItem:
		if !levelCurrent(ctx, e.level) || !e.item.Opens || !itemSeen(ctx, e.item) {
			return resetResult()
		}
		d = e.level.desc.child(e.item.Sub, e.item.Label)
```

New:

```go
	case entryItem:
		if !levelCurrent(ctx, e.level) || !itemSeen(ctx, e.item) {
			return resetResult()
		}
		if long && e.item.LongSub == `` {
			long = false // a long press on an item without the mark is a tap (A20)
		}
		switch {
		case long:
			d = e.level.desc.child(e.item.LongSub, e.item.Label)
		case e.item.Opens:
			d = e.level.desc.child(e.item.Sub, e.item.Label)
		default:
			return resetResult()
		}
```

Edit, old:

```go
	lf, ok := p.Level(ctx, d)
	if !ok {
		return resetResult()
	}
```

New:

```go
	tap, ok := foldedTap(ctx, p, d)
	if !ok {
		return resetResult()
	}
	lf, ok := p.Level(ctx, cleanPath(d))
	if !ok {
		return resetResult()
	}
```

Edit, old:

```go
	lf.Items = slices.DeleteFunc(slices.Clone(lf.Items), func(it Item) bool { return !itemSeen(ctx, it) })
```

New:

```go
	if tap != nil {
		lf.Items = append([]Item{*tap}, lf.Items...)
	}
	lf.Items = slices.DeleteFunc(slices.Clone(lf.Items), func(it Item) bool { return !itemSeen(ctx, it) })
	if ctx.ScreenReader {
		for i := range lf.Items {
			lf.Items[i] = foldItem(lf.Items[i])
		}
	}
```

Edit, old:

```go
		b := Button{Id: id, Cell: cells[i], Label: it.Label, Aria: it.Aria, Icon: it.Icon, Kind: KindCommand,
			Home: it.Home, Dim: it.Dim, Opens: it.Opens}
```

New:

```go
		b := Button{Id: id, Cell: cells[i], Label: it.Label, Aria: it.Aria, Icon: it.Icon, Kind: KindCommand,
			Home: it.Home, Dim: it.Dim, Opens: it.Opens, Long: it.LongSub != ``, LongOpens: it.LongSub != ``}
```

Edit, old:

```go
	out.More = last+1 > ownedCells(ctx.Deck, out.Back != nil)
```

New:

```go
	out.More = last+1 > ownedCells(ctx.Deck)
```

Edit, old:

```go
// ownedCells is how many cells a level owns on d: every cell but the
// reserved ones and Back's.
func ownedCells(d connections.DeckReport, hasBack bool) int {
	n := d.Rows*d.Cols - len(d.Reserved)
	if hasBack {
		n--
	}
	return max(n, 1)
}
```

New:

```go
// ownedCells is how many cells a level's items may take on d: every cell
// but the reserved ones and Back's. Every level has a Back in its first
// cell, the server's from the second level and the client's own on the
// first (P4), so the client's paging and More agree (plan 3a-2 decision B6).
func ownedCells(d connections.DeckReport) int {
	return max(d.Rows*d.Cols-len(d.Reserved)-1, 1)
}
```

Edit, old:

```go
	case entryItem:
		if !levelCurrent(ctx, e.level) || e.item.Opens || e.item.Line == `` || !itemSeen(ctx, e.item) {
			return PressResult{}
		}
```

New:

```go
	case entryItem:
		if long && e.item.LongSub == `` {
			long = false // a long press without the mark is a tap (A20)
		}
		// A long press on an item with LongSub opens its level, so a Press
		// for it is stale, as a press on an opening button is.
		if long || !levelCurrent(ctx, e.level) || e.item.Opens || e.item.Line == `` || !itemSeen(ctx, e.item) {
			return PressResult{}
		}
```

- [ ] **Step 7: Walk follows LongSub**

Edit `internal/buttons/walk.go`, old:

```go
	lv := res.Level
	var deeper []Item
	for _, b := range lv.Items {
		it := lookup(ctx.User.UserId, b.Id).item
		v := Visit{Root: root, RootHome: home, Depth: d.depth(), Button: b, Level: &lv, Item: &it}
		id := b.Id
		if b.Opens {
			v.Press = func(bool) PressResult { return PressResult{} }
			deeper = append(deeper, it)
		} else {
			v.Press = func(long bool) PressResult { return Press(ctx.Fresh(), id, long) }
		}
		visit(v)
	}
	if d.depth() >= MaxDepth {
		return
	}
	for _, it := range deeper {
		walkLevel(ctx, d.child(it.Sub, it.Label), root, home, parent, visit)
	}
}
```

New:

```go
	lv := res.Level
	type step struct{ sub, title string }
	var deeper []step
	for _, b := range lv.Items {
		it := lookup(ctx.User.UserId, b.Id).item
		v := Visit{Root: root, RootHome: home, Depth: d.depth(), Button: b, Level: &lv, Item: &it}
		id := b.Id
		if it.Opens {
			v.Press = func(bool) PressResult { return PressResult{} }
			deeper = append(deeper, step{it.Sub, it.Label})
		} else {
			v.Press = func(long bool) PressResult { return Press(ctx.Fresh(), id, long) }
		}
		if it.LongSub != `` {
			deeper = append(deeper, step{it.LongSub, it.Label})
		}
		visit(v)
	}
	if d.depth() >= MaxDepth {
		return
	}
	for _, s := range deeper {
		walkLevel(ctx, d.child(s.sub, s.title), root, home, parent, visit)
	}
}
```

Update `Walk`'s doc comment: "through the levels its tap and its long press open, and an item's tap and long press, every item to MaxDepth".

- [ ] **Step 8: Interact is hidden asleep (owner ruling R22)**

Typed play shows a sleeper nothing, so the deck must not let a sleeper read who is in the room. The layout hides the cell, not the provider, so no provider can leak it: `cellShown` is the one gate both `BuildTop` (`top.go:101`) and `Open`/`Press` (`currentFace`, `level.go:63`) read, and a level opened before sleep is refused by `levelCurrent`'s `lv.state == ctx.State` (`level.go:88`).

Append to the table in `TestCellShown_WhatEachStateShows` (`internal/buttons/layout_test.go:57-71`) the row `{StateAsleep, RoleInteract, false},`, and add `{StateCombat, RoleInteract, true},` beside it. In `TestBuildTop_EachStateShowsItsCells` (`internal/buttons/top_test.go:69-87`) register an Interact probe beside the Attack one, `t.Cleanup(RegisterForTest(lookProbe(false)))` (`lookProbe(stay bool) FuncProvider`, `internal/buttons/level_test.go:32`; F20), and after `require.Contains(t, cells, 9, "the roles stay")` add `require.NotContains(t, cells, 5, "Interact's cell is empty asleep (R22)")`. The combat half then sees Interact too (its face is shown in combat, B9), so replace its last two lines (`top_test.go:85-86`, `require.Len(t, top.Top, 1, "only Attack: the T and other exits give way")` and `require.Equal(t, 9, top.Top[0].Cell)`) with:

```go
	require.Len(t, top.Top, 2, "Attack and Interact: the T and other exits give way")
	fight := cellsOf(top)
	require.Contains(t, fight, 9, "Attack")
	require.Contains(t, fight, 5, "Interact stays in a fight (D24)")
```

Run `go test ./internal/buttons/ -run 'TestCellShown|TestBuildTop_EachState' -count=1`: both FAIL.

Edit `internal/buttons/layout.go`, old (`cellShown`, 130-142):

```go
	case RoleTarget, RoleInteract, RoleAttack, RoleCast, RoleMore:
		return state == StateFree || state == StateAsleep || state == StateCombat
```

New:

```go
	case RoleInteract:
		// Asleep, Interact's cell is empty: typed play shows a sleeper
		// nothing of the room, so neither does the deck (owner ruling R22).
		return state == StateFree || state == StateCombat
	case RoleTarget, RoleAttack, RoleCast, RoleMore:
		return state == StateFree || state == StateAsleep || state == StateCombat
```

Update `cellShown`'s doc comment: "the roles stay in a fight; Interact is hidden asleep (R22), the other roles are not".

- [ ] **Step 9: Run the package**

Run: `go test ./internal/buttons/ -count=1`
Expected: `ok`. If `go vet` (run by `go test`) flags the unused `connections` import in `level.go`, it is still used by `ownedCells`' parameter; keep it. If a 3a-1 test pinned an asleep Interact cell (`grep -n "putToSleep" internal/buttons/*_test.go` lists the asleep tests), it now expects the cell empty: change its expectation and name R22 in its comment.

- [ ] **Step 10: Sabotage**

(a) In `buildLevel` change `if ctx.ScreenReader {` to `if false {`. Run step 9: `TestLevels_AScreenReaderFoldsALongLevelIntoTheTap` FAILS. Restore.
(b) In `walkLevel` delete the `if it.LongSub != `` { ... }` block. Run step 9: `TestWalk_FollowsAnItemsLongLevel` FAILS. Restore.
(c) In `ownedCells` delete `-1`. Run: `TestLevels_MoreWhenTheListRunsPastTheDeck` FAILS. Restore.
(d) In `cellShown` add `|| state == StateAsleep` to the `RoleInteract` case. Run: the `cellShown` table FAILS (`interact in asleep`). Restore.
(e) In `itemSeen` change `return it.Holds == nil || it.Holds(ctx)` to `return true`. Run: `TestLevels_HoldsGatesThePressAndTheOpen` FAILS. Restore and re-run: `ok`.

- [ ] **Step 11: Guards, lint, commit**

Run: `go test . ./internal/guards/ ./modules/gmcp/ -count=1` (expected `ok` three times), `gofmt -l internal/ modules/ *.go` (no output), `bash tools/lint.sh` (`0 issues.`), then:

```bash
git add internal/buttons/fold.go internal/buttons/fold_test.go internal/buttons/provider.go internal/buttons/context.go internal/buttons/level.go internal/buttons/walk.go internal/buttons/level_test.go internal/buttons/layout.go internal/buttons/layout_test.go internal/buttons/top_test.go
git commit -F - <<'EOF'
feat(buttons): long-press items, the screen reader fold, More counts Back (#779)

Item.LongSub opens a deeper level on a long press (Look's "what is here",
Craft's recipes). A screen reader connection gets no long press: the
item's tap opens that level with its own tap as the first item (D30).
Every level has a Back in its first cell, so More counts it (B6).
Item.Holds is the press-time check for an object Visible does not list
(B31). Interact's cell is empty while asleep (owner ruling R22).

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 3: `internal/buttons`: labels that fit their cell (P18); a screen reader change resets the deck

**Files:**
- Create: `internal/buttons/label.go`, `internal/buttons/label_test.go`
- Modify: `internal/buttons/level.go` (Back and item labels in `buildLevel`)
- Modify: `internal/buttons/top.go` (`providerButton` 111-115)
- Modify: `internal/users/screenreader.go` (`StoreReportedScreenReader` 82-92)
- Modify: `modules/gmcp/gmcp.ClientDisplay.go` (52-55)
- Modify: `modules/gmcp/gmcp.Buttons.go` (`init` 43-50; a new `buttonsSettingChangedHandler` after `buttonsDeckChanged` 344-352)
- Modify: `modules/gmcp/gmcp_client_display_deck_test.go` (two new tests)

- [ ] **Step 1: Write the failing tests**

Create `internal/buttons/label_test.go`:

```go
package buttons

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// P18, B5: a label fits two lines of the client's cell; a word longer than a
// line takes a hyphen, as the approved mockup draws "Inter-" "act"; what
// still runs over ends in an ellipsis; 0 sends the label whole. A trailing
// " #N" (D19's ordinal, B12's twin shop row) always survives: the name before
// it is what gets shortened, so twins stay apart (review I1).
func TestShortLabel_FitsTwoLinesOfTheCell(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Look", "Look"},
		{"Interact", "Inter-\nact"},
		{"Consider", "Consi-\nder"},
		{"Rusty Iron Sword", "Rusty\nIron…"},
		{"Gate Guard", "Gate\nGuard"},
		{"Gate Guard #2", "Gate\nGu… #2"},
		{"Rat #12", "Rat\n#12"},
		{"Ana #2", "Ana #2"},
		{"  Ana  ", "Ana"},
	} {
		require.Equal(t, c.want, ShortLabel(c.in, 6), c.in)
	}
	require.Equal(t, "Rusty Iron Sword", ShortLabel("Rusty Iron Sword", 0), "not reported: the client ellipsizes")
}

// Twins stay distinct after shortening at every cell wide enough to hold a
// two-digit ordinal and one more character (5 and up; the client reports 6
// at both sizes, B24): the ordinal is kept, the name is cut (review I1).
func TestShortLabel_TwinsStayDistinct(t *testing.T) {
	for cc := 5; cc <= 12; cc++ {
		for _, name := range []string{"Gate Guard", "Rusty Iron Sword", "Bloodstone Amulet of the Tidebound Warden", "Rat"} {
			seen := map[string]string{}
			for _, l := range []string{name, name + " #2", name + " #3", name + " #12"} {
				s := ShortLabel(l, cc)
				require.NotContains(t, seen, s, "%q and %q both shorten to %q at %d", seen[s], l, s, cc)
				seen[s] = l
			}
		}
	}
}

// Every line ShortLabel makes is at most cellChars wide and there are at
// most two, for any label and any cell from 2 to 12.
func TestShortLabel_NeverRunsOver(t *testing.T) {
	labels := []string{"Bloodstone Amulet of the Tidebound Warden", "x", "Aaaaaaaaaaaaaaaaaaaaaaaaaaa", "Give Rusty Sword to Ana", "Gate Guard #12", "Aaaaaaaaaaaaaa #3"}
	for cc := 2; cc <= 12; cc++ {
		for _, l := range labels {
			lines := strings.Split(ShortLabel(l, cc), "\n")
			require.LessOrEqual(t, len(lines), 2, "%q at %d", l, cc)
			for _, line := range lines {
				require.LessOrEqual(t, util.VisibleWidth(line), cc, "%q at %d: %q", l, cc, line)
				require.NotEmpty(t, line)
			}
		}
	}
}

// Faces, items and Back carry the short label and the full text in aria.
func TestLabels_TheDeckSendsShortLabelsAndFullAria(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	deck := upright
	deck.CellChars = 6
	ctx := ctxFor(viewer, room, deck)
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) {
			return LevelFace{Items: []Item{{Key: "s", Label: "Rusty Iron Sword", Line: "look"}}}, true
		}}))
	var face Button
	for _, b := range BuildTop(ctx).Top {
		if b.Label == "Inter-\nact" {
			face = b
		}
	}
	require.Equal(t, "Interact", face.Aria, "the face's aria keeps the full text")
	lv := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	require.Equal(t, "Rusty\nIron…", lv.Items[0].Label)
	require.Equal(t, "Rusty Iron Sword", lv.Items[0].Aria)
}

// B5 (blind review round 2): two items in one built level never show the
// same label. Two names that shorten alike, and two things of one name, are
// each numbered by their place among the clash in cell order; a label no
// other item shows is left alone; aria keeps the full text with the same
// number (an item's own aria too: "Coil of rope #1"), so a screen reader
// hears the two apart too.
func TestLevels_TwoItemsNeverShowTheSameLabel(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	deck := upright
	deck.CellChars = 6
	ctx := ctxFor(viewer, room, deck)
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) {
			return LevelFace{Items: []Item{
				{Key: "a", Label: "Rusty Iron Sword", Line: "look a"},
				{Key: "b", Label: "Rusty Iron Shield", Line: "look b"},
				{Key: "c", Label: "Rope", Aria: "Coil of rope", Line: "look c"},
				{Key: "d", Label: "Rope", Line: "look d"},
				{Key: "e", Label: "Lamp", Line: "look e"},
			}}, true
		}}))
	lv := Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level
	got := map[string]string{}
	for _, b := range lv.Items {
		require.NotContains(t, got, b.Label, "%q shown twice", b.Label)
		got[b.Label] = b.Aria
	}
	require.Equal(t, map[string]string{
		"Rusty\nIr… #1": "Rusty Iron Sword #1",
		"Rusty\nIr… #2": "Rusty Iron Shield #2",
		"Rope\n#1":      "Coil of rope #1", // its own aria, numbered too
		"Rope\n#2":      "Rope #2",
		"Lamp":          "Lamp",
	}, got)
}
```

Append to `modules/gmcp/gmcp_client_display_deck_test.go` (check first that the file imports `events` and `require`; add what is missing):

```go
// D30, B4: turning the screen reader on or off folds or unfolds every level,
// so the deck resets as for a new deck; the same report again changes
// nothing.
func TestClientDisplay_AScreenReaderChangeResetsTheDeck(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	report := func(on bool) {
		payload := []byte(`{"screenreader":false}`)
		if on {
			payload = []byte(`{"screenreader":true}`)
		}
		clientDisplayHandler(GMCPClientDisplay{ConnectionId: viewer.ConnectionId(), Payload: payload})
	}
	report(true)
	require.Equal(t, 1, runQueuedButtonUpdates(), "a change resets")
	report(true)
	require.Zero(t, runQueuedButtonUpdates(), "the same report again resets nothing")
}

// D30, B4 (review I6): the fold reads the connection's report OR the
// account's setting, so `set screenreader on|off` (which fires
// UserSettingChanged "screenreader", internal/usercommands/set.go:253 and
// internal/users/screenreader.go:60) resets the deck too; another setting
// does not.
func TestButtons_TheScreenReaderSettingResetsTheDeck(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	viewer.ScreenReader = true
	buttonsSettingChangedHandler(events.UserSettingChanged{UserId: viewer.UserId, Name: `screenreader`})
	require.Equal(t, 1, runQueuedButtonUpdates(), "the account setting changed: reset")
	buttonsSettingChangedHandler(events.UserSettingChanged{UserId: viewer.UserId, Name: `combatverbosity`})
	require.Zero(t, runQueuedButtonUpdates(), "another setting resets nothing")
}
```

(Check first: `deckViewer` returns the `*users.UserRecord` it put on a deck connection, `modules/gmcp/gmcp.Buttons_test.go:20-104`; if it returns something else, take the viewer from it.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/buttons/ ./modules/gmcp/ -run 'ShortLabel|TestLabels_|TestLevels_TwoItems|ScreenReaderChange|ScreenReaderSetting' -count=1`
Expected: FAIL to compile (`undefined: ShortLabel`, `undefined: buttonsSettingChangedHandler`); after Step 3 `TestLevels_TwoItemsNeverShowTheSameLabel` FAILS until Step 4 wires `distinctLabels`, and the gmcp tests FAIL (`0` updates) until Step 5.

- [ ] **Step 3: Create `internal/buttons/label.go`**

```go
package buttons

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/GoMudEngine/GoMud/internal/messaging"
)

// labelLines is how many lines a deck label may take (guard 7: two lines,
// then an ellipsis, the full text in aria).
const labelLines = 2

// labelEllipsis ends a label cut short.
const labelEllipsis = `…`

// labelOrdinal matches a label's trailing " #N": D19's duplicate number
// ("Gate Guard #2") and B12's twin shop row ("Iron Sword #2").
var labelOrdinal = regexp.MustCompile(`^(.*\S) (#\d+)$`)

// ShortLabel fits label to a cell that holds cellChars characters a line
// (P18: the client's Client.Display deck report): at most two lines joined
// by "\n", each at most cellChars wide. A word longer than a line is split
// with a hyphen ("Inter-" "act", as the approved mockup draws it); text that
// still runs past the second line ends in an ellipsis. A trailing " #N" is
// kept whole at the end of the last line and the name before it is what is
// cut, so twins stay distinct (review I1); a cell too narrow for the ordinal
// and one other character treats it as ordinary text. Lines are wrapped by
// messaging.WrapAnsi, the server's one wrapper. cellChars 0 (not reported)
// returns the label as it is, and the client ellipsizes (P18's fallback).
func ShortLabel(label string, cellChars int) string {
	if cellChars <= 0 {
		return label
	}
	label = strings.Join(strings.Fields(label), ` `)
	if utf8.RuneCountInString(label) <= cellChars {
		return label
	}
	name, tail := label, ``
	if m := labelOrdinal.FindStringSubmatch(label); m != nil && utf8.RuneCountInString(m[2])+2 <= cellChars {
		name, tail = m[1], ` `+m[2]
	}
	lines := labelWrap(name, cellChars)
	if tail != `` && len(lines) == 1 {
		return lines[0] + "\n" + tail[1:]
	}
	if len(lines) <= labelLines && utf8.RuneCountInString(lines[len(lines)-1]+tail) <= cellChars {
		lines[len(lines)-1] += tail
		return strings.Join(lines, "\n")
	}
	room := cellChars - utf8.RuneCountInString(tail) - 1 // one cell for the ellipsis
	last := []rune(lines[labelLines-1])
	if len(last) > room {
		last = last[:room]
	}
	return lines[0] + "\n" + strings.TrimRight(string(last), ` -`) + labelEllipsis + tail
}

// labelWrap splits a word longer than a line with a hyphen and wraps the
// result with messaging.WrapAnsi; it may return more than two lines.
func labelWrap(text string, cellChars int) []string {
	words := []string{}
	for _, w := range strings.Fields(text) {
		for cellChars > 1 && utf8.RuneCountInString(w) > cellChars {
			r := []rune(w)
			words = append(words, string(r[:cellChars-1])+`-`)
			w = string(r[cellChars-1:])
		}
		words = append(words, w)
	}
	return strings.Split(messaging.WrapAnsi(strings.Join(words, ` `), cellChars), "\n")
}

// distinctLabels is each item's label as one built level sends it (short)
// and its full text (full: the aria when the item has none of its own; an item
// with its own aria gets the same " #N" tail appended by buildLevel). Two
// items in one level never show the same label (B5; guard 7 holds it): two
// names can shorten alike ("Rusty Iron Sword" and "Rusty Iron Shield" both
// read "Rusty"/"Iron…" at six) and two things can share a name, so each
// clashing item takes a trailing " #N", its place among the clash in cell
// order (cells stay put across rebuilds, A7), and ShortLabel keeps the
// number whole. If a numbered label meets another label, the clash is
// numbered again by each item's own cell, which no other item in the level
// has.
func distinctLabels(items []Item, cells []int, cellChars int) (short, full []string) {
	short = make([]string, len(items))
	full = make([]string, len(items))
	for i, it := range items {
		full[i] = it.Label
		short[i] = ShortLabel(it.Label, cellChars)
	}
	number := func(ordinal func(place, i int) int) bool {
		groups := map[string][]int{}
		for i, s := range short {
			groups[s] = append(groups[s], i)
		}
		clashed := false
		for _, group := range groups {
			if len(group) < 2 {
				continue
			}
			clashed = true
			slices.SortFunc(group, func(a, b int) int { return cells[a] - cells[b] })
			for place, i := range group {
				full[i] = fmt.Sprintf(`%s #%d`, items[i].Label, ordinal(place, i))
				short[i] = ShortLabel(full[i], cellChars)
			}
		}
		return clashed
	}
	if number(func(place, _ int) int { return place + 1 }) {
		number(func(_, i int) int { return cells[i] + 1 })
	}
	return short, full
}
```

Add `"fmt"` and `"slices"` to `label.go`'s imports.

Check first: if `TestShortLabel_FitsTwoLinesOfTheCell` shows `"Consi-\nder"` wrapped differently, read `messaging.WrapAnsi`'s `copyFittingLine` (F59); the expected strings follow the algorithm above, and the test is the spec of this function, so fix the function, not the case. Worked: "Gate Guard #2" at 6 splits to name "Gate Guard", tail " #2"; the name wraps to "Gate"/"Guard"; "Guard #2" is 8 wide, so room is 6-3-1 = 2 and line two is "Gu" + "…" + " #2" (6 wide). Note: `TrimRight(..., " -")` drops a trailing hyphen before the ellipsis.

- [ ] **Step 4: Apply it to faces, items and Back**

Edit `internal/buttons/level.go`, old:

```go
		out.Back = &Button{Id: lv.backId, Label: title, Aria: `Back to ` + title, Kind: KindBack, Home: HomeFixed}
```

New:

```go
		out.Back = &Button{Id: lv.backId, Label: ShortLabel(title, ctx.Deck.CellChars), Aria: `Back to ` + title, Kind: KindBack, Home: HomeFixed}
```

Edit, old:

```go
	cells := assignCells(h.cellMemo[d.key()], lf.Items)
```

New:

```go
	cells := assignCells(h.cellMemo[d.key()], lf.Items)
	labels, fullLabels := distinctLabels(lf.Items, cells, ctx.Deck.CellChars)
```

Edit, old:

```go
		b := Button{Id: id, Cell: cells[i], Label: it.Label, Aria: it.Aria, Icon: it.Icon, Kind: KindCommand,
			Home: it.Home, Dim: it.Dim, Opens: it.Opens, Long: it.LongSub != ``, LongOpens: it.LongSub != ``}
		if b.Aria == `` {
			b.Aria = b.Label
		}
```

New:

```go
		b := Button{Id: id, Cell: cells[i], Label: labels[i], Aria: it.Aria, Icon: it.Icon,
			Kind: KindCommand, Home: it.Home, Dim: it.Dim, Opens: it.Opens, Long: it.LongSub != ``, LongOpens: it.LongSub != ``}
		if b.Aria == `` {
			b.Aria = fullLabels[i] // the full text (P18), numbered as the label is (B5)
		} else if fullLabels[i] != it.Label {
			// An item with its own aria that clashed takes the same number
			// (B5): fullLabels[i] is Label + " #N", so its tail is the number.
			b.Aria += fullLabels[i][len(it.Label):]
		}
```

Edit `internal/buttons/top.go`, old:

```go
	b := Button{Cell: idx, Label: face.Label, Aria: face.Aria, Icon: face.Icon, Kind: KindCommand, Home: HomeFixed,
		Dim: face.Dim, Long: face.Long || face.LongOpens, Opens: face.Opens, LongOpens: face.LongOpens}
	if b.Aria == `` {
		b.Aria = b.Label
	}
```

New:

```go
	b := Button{Cell: idx, Label: ShortLabel(face.Label, ctx.Deck.CellChars), Aria: face.Aria, Icon: face.Icon,
		Kind: KindCommand, Home: HomeFixed, Dim: face.Dim, Long: face.Long || face.LongOpens, Opens: face.Opens,
		LongOpens: face.LongOpens}
	if b.Aria == `` {
		b.Aria = face.Label // the full text (P18)
	}
```

- [ ] **Step 5: A screen reader change resets the deck**

Edit `internal/users/screenreader.go`, old:

```go
func StoreReportedScreenReader(id connections.ConnectionId, on bool) {
	connections.UpdateClientSettings(id, func(cs *connections.ClientSettings) {
		cs.ScreenReader = on
	})
}
```

New:

```go
//
// It reports whether the stored value changed, so the touch deck can fold
// or unfold its levels (touch arc spec 3, D30).
func StoreReportedScreenReader(id connections.ConnectionId, on bool) bool {
	changed := false
	connections.UpdateClientSettings(id, func(cs *connections.ClientSettings) {
		changed = cs.ScreenReader != on
		cs.ScreenReader = on
	})
	return changed
}
```

(The two other callers, `screenreader.go:78` and the test, ignore the result; Go allows it.)

Edit `modules/gmcp/gmcp.ClientDisplay.go`, old:

```go
	if hasSR {
		users.StoreReportedScreenReader(evt.ConnectionId, sr)
	}
```

New:

```go
	if hasSR && users.StoreReportedScreenReader(evt.ConnectionId, sr) {
		// A screen reader turned on or off folds or unfolds every level
		// (D30), so the deck starts again as for a new deck.
		buttonsDeckChanged(evt.ConnectionId)
	}
```

The account half (review I6): `Context.ScreenReader` is `cs.ScreenReader || u.ScreenReader` (Task 2 Step 5), so the account setting changing must reset too. `UserSettingChanged{UserId, Name}` (`internal/events/eventtypes.go:542-547`) fires with `Name: "screenreader"` from `set screenreader off` (`internal/usercommands/set.go:253-256`) and from `TurnOnScreenReader` (`internal/users/screenreader.go:55-60`, every way the setting turns on). In `modules/gmcp/gmcp.Buttons.go`'s `init` (lines 43-50) add `events.RegisterListener(events.UserSettingChanged{}, buttonsSettingChangedHandler)`, and after `buttonsDeckChanged` (344-352) add:

```go
// buttonsSettingChangedHandler resets the deck when a player's screen reader
// setting changes (set screenreader, or turned on at login or creation): the
// fold reads the setting as well as the connection's report (D30, B4).
func buttonsSettingChangedHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.UserSettingChanged)
	if !ok || evt.UserId == 0 || !strings.EqualFold(evt.Name, `screenreader`) {
		return events.Continue
	}
	u := users.GetByUserId(evt.UserId)
	if u == nil || !deckConnection(u.ConnectionId()) {
		return events.Continue
	}
	buttonsDeckChanged(u.ConnectionId())
	return events.Continue
}
```

The guard `evt.UserId == 0` is the one `userSettingChangedHandler` uses (`modules/gmcp/gmcp.Char.go:181-185`): at creation the user has no id yet. A login that both reports a screen reader and turns the setting on resets twice; a second reset of an already reset deck sends the same top again and is harmless. Add `strings` to the file's imports if it is missing.

- [ ] **Step 6: Run the packages**

Run: `go test ./internal/buttons/ ./internal/users/ ./modules/gmcp/ -count=1`
Expected: `ok` three times.

- [ ] **Step 7: Sabotage**

(a) In `ShortLabel` change `if len(lines) <= labelLines && utf8.RuneCountInString(lines[len(lines)-1]+tail) <= cellChars {` to `if true {`. Run step 6: `TestShortLabel_NeverRunsOver` FAILS. Restore.
(b) In `ShortLabel` change ``name, tail = m[1], ` `+m[2]`` to `_ = m`. Run step 6: `TestShortLabel_TwinsStayDistinct` FAILS (`"Gate\nGuard…"` twice at 6). Restore.
(c) In `clientDisplayHandler` change `buttonsDeckChanged(evt.ConnectionId)` to `_ = evt`. Run step 6: `TestClientDisplay_AScreenReaderChangeResetsTheDeck` FAILS. Restore.
(d) In `buttonsSettingChangedHandler` change `buttonsDeckChanged(u.ConnectionId())` to `_ = u`. Run step 6: `TestButtons_TheScreenReaderSettingResetsTheDeck` FAILS. Restore.
(e) In `distinctLabels` change `if number(func(place, _ int) int { return place + 1 }) {` to `if false {`. Run step 6: `TestLevels_TwoItemsNeverShowTheSameLabel` FAILS (`"Rope"` shown twice). Restore and re-run: `ok`.

- [ ] **Step 8: Guards, lint, commit**

Run `go test . ./internal/guards/ -count=1`, gofmt, `bash tools/lint.sh`, then:

```bash
git add internal/buttons/label.go internal/buttons/label_test.go internal/buttons/level.go internal/buttons/top.go internal/users/screenreader.go modules/gmcp/gmcp.ClientDisplay.go modules/gmcp/gmcp.Buttons.go modules/gmcp/gmcp_client_display_deck_test.go
git commit -F - <<'EOF'
feat(buttons): labels fit two lines of the client's cell (#779 P18)

ShortLabel hyphenates a word longer than a line, wraps with WrapAnsi and
ends a cut in an ellipsis, keeping a trailing #N whole so twins stay
apart; faces, items and Back send it, aria keeps the full text. Two items
in one level never show the same label: a clash is numbered (B5). A screen
reader turned on or off, by the connection's report or the account
setting, resets the deck (D30).

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 4: D19: perceived ordinals, the roster, stale-room figures, `VisibleLabels`

**Files:**
- Modify: `internal/rooms/rooms.go` (a new method above `GetMobDuplicateIndex`'s doc comment, lines 2427-2430)
- Modify: `internal/rooms/roomdetails.go` (263-280, 308-312)
- Modify: `internal/actions/sight_aim.go` (`aimFigures`, 167-171; `aimIdForm`, 147-153, calls `FigureRef`)
- Modify: `internal/actions/visible_here.go` (`figureThing`, 117-132, calls `FigureRef`)
- Create: `internal/rooms/perceived_ordinals_test.go`, `internal/actions/visible_labels.go` (`VisibleLabels`, `FigureRef`), `internal/actions/visible_labels_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/rooms/perceived_ordinals_test.go`:

```go
package rooms

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/stretchr/testify/require"
)

// hideMob conceals m from anyone without see-hidden.
func hideMob(t *testing.T, m *mobs.Mob) {
	t.Helper()
	if m.Character.Awareness == nil {
		m.Character.Awareness = awareness.NewMachine()
	}
	r := state.TransitionReason{Trigger: "ordinals_test"}
	require.NoError(t, m.Character.Awareness.TransitionToConcealing(awareness.ConcealingData{}, r))
	m.Character.Awareness.ResolveConcealment(true, r)
	require.True(t, m.Character.IsHidden(), "premise: hidden")
}

// D19, B7: duplicates are numbered among what the viewer perceives, in room
// order, as look's roster numbers them; a hidden twin and a stale listing
// are never counted, and a unique name has no number.
func TestPerceivedMobOrdinals_CountsOnlyWhatTheViewerPerceives(t *testing.T) {
	room := &Room{RoomId: 9801}
	guard := func(id int, roomId int) *mobs.Mob {
		m := &mobs.Mob{MobId: 1, InstanceId: id}
		m.Character.Name = "Gate Guard"
		m.Character.RoomId = roomId
		return m
	}
	// Each mob's InstanceId is the key it is seeded under: SeedMobsForTest
	// stores the map as given and never rewrites InstanceId
	// (internal/mobs/test_helpers.go:26-80). Room order is a, hidden, b.
	a, hidden, b, stale := guard(801, 9801), guard(802, 9801), guard(803, 9801), guard(804, 9999)
	other := &mobs.Mob{MobId: 2, InstanceId: 805}
	other.Character.Name = "Rat"
	other.Character.RoomId = 9801
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{1: {MobId: 1}, 2: {MobId: 2}},
		map[int]*mobs.Mob{a.InstanceId: a, hidden.InstanceId: hidden, b.InstanceId: b, stale.InstanceId: stale, other.InstanceId: other}))
	for _, id := range []int{801, 802, 803, 804, 805} {
		room.AddMob(id)
	}
	hideMob(t, hidden)
	viewer := characters.New()
	got := room.PerceivedMobOrdinals(viewer)
	require.Equal(t, map[int]int{801: 1, 803: 2}, got, "the hidden 802 and the stale 804 are not counted; the rat is unique")
}
```

Check first: `room.AddMob(id)` exists (used by 3a-1's `deckFixture`, F18). The ids are built under matching keys (fact review: the draft seeded `hidden` under 802 while its InstanceId was 803).

Create `internal/actions/visible_labels_test.go` (model the fixture on `visible_here_test.go`; check its helper names first with `grep -n "^func " internal/actions/visible_here_test.go` and reuse its room and viewer builder):

```go
package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// labelsFixture is a lit room 9811 holding two Gate Guards, a rat, two
// skeleton corpses and the viewer 9812.
func labelsFixture(t *testing.T) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	room := &rooms.Room{RoomId: 9811, Lamp: rooms.LampPtr(60)}
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{9811: room}, map[string]*rooms.ZoneConfig{}))
	mk := func(id int, name string) *mobs.Mob {
		m := &mobs.Mob{MobId: id, InstanceId: id}
		m.Character.Name = name
		m.Character.RoomId = 9811
		return m
	}
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{811: {MobId: 811}, 812: {MobId: 812}, 813: {MobId: 813}},
		map[int]*mobs.Mob{811: mk(811, "Gate Guard"), 812: mk(812, "Gate Guard"), 813: mk(813, "Rat")}))
	for _, id := range []int{811, 812, 813} {
		room.AddMob(id)
	}
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}})
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}})
	viewer := users.NewTestUser(9812, "labeler", "Labeler", 99812)
	viewer.Character.RoomId = 9811
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{9812: viewer}))
	room.AddPlayer(9812)
	require.Equal(t, messaging.SightFull, messaging.ParticipantSight(viewer.Character, room), "premise: clear sight")
	return viewer, room
}

// D19, B8: twins get look's "#N", a unique name none, two corpses of one
// name their serial order.
func TestVisibleLabels_NumberTwinsAsLookDoes(t *testing.T) {
	viewer, room := labelsFixture(t)
	v := VisibleHere(viewer, room)
	labels := VisibleLabels(viewer, room, v)
	require.Equal(t, "Gate Guard #1", labels["#811"])
	require.Equal(t, "Gate Guard #2", labels["#812"])
	require.Equal(t, "Rat", labels["#813"])
	c0, c1 := room.Corpses[0].ShorthandId(), room.Corpses[1].ShorthandId()
	require.Regexp(t, ` #1$`, labels[c0])
	require.Regexp(t, ` #2$`, labels[c1])
}

// B7: aimFigures, and so VisibleHere, skips a mob listed here whose
// Character.RoomId is another room, as look's roster does.
func TestVisibleHere_SkipsAStaleListing(t *testing.T) {
	viewer, room := labelsFixture(t)
	mobs.GetInstance(813).Character.RoomId = 9999
	_, here := VisibleHere(viewer, room).Find("#813")
	require.False(t, here, "a stale listing is not here")
}

// Review M8: one parse of a figure's ref.
func TestFigureRef(t *testing.T) {
	for _, c := range []struct {
		ref        string
		id         int
		player, ok bool
	}{
		{"#811", 811, false, true}, {"@2", 2, true, true},
		{"#0", 0, false, false}, {"#", 0, false, false}, {"corpse!3", 0, false, false}, {"#x1", 0, false, false},
	} {
		id, player, ok := FigureRef(c.ref)
		require.Equal(t, []any{c.id, c.player, c.ok}, []any{id, player, ok}, c.ref)
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/rooms/ ./internal/actions/ -run 'PerceivedMobOrdinals|VisibleLabels|SkipsAStaleListing|TestFigureRef' -count=1`
Expected: FAIL to compile: `room.PerceivedMobOrdinals undefined`, `undefined: VisibleLabels`, `undefined: FigureRef`.

- [ ] **Step 3: `PerceivedMobOrdinals`, and the roster calls it**

Edit `internal/rooms/rooms.go`. The new method goes above `GetMobDuplicateIndex`'s doc comment (`rooms.go:2427-2429`), so that comment stays attached to its function. Old:

```go
// GetMobDuplicateIndex returns the 1-based duplicate index for a mob in this
// room, or 0 if no other mob shares the same name. The ordering matches
// findMobByName() so that the visual index corresponds to the #N targeting.
func (r *Room) GetMobDuplicateIndex(mobInstanceId int) int {
```

New:

```go
// PerceivedMobOrdinals numbers the mobs viewer perceives in r whose name
// another perceived mob here shares, as look's roster numbers them (touch
// arc spec 3, D19): mob instance id to its 1-based place among the
// perceived mobs of its name, in room order. A mob listed here whose
// Character.RoomId is another room (a stale listing) is skipped, as is any
// mob viewer does not perceive, so a hidden twin is never counted, unlike
// GetMobDuplicateIndex. Unique names are absent from the map.
func (r *Room) PerceivedMobOrdinals(viewer *characters.Character) map[int]int {
	count := map[string]int{}
	seen := []*mobs.Mob{}
	for _, id := range r.mobs {
		m := mobs.GetInstance(id)
		if m == nil || m.Character.RoomId != r.RoomId || !viewer.Perceives(&m.Character) {
			continue
		}
		count[m.Character.Name]++
		seen = append(seen, m)
	}
	out := map[int]int{}
	next := map[string]int{}
	for _, m := range seen {
		if count[m.Character.Name] > 1 {
			next[m.Character.Name]++
			out[m.InstanceId] = next[m.Character.Name]
		}
	}
	return out
}

// GetMobDuplicateIndex returns the 1-based duplicate index for a mob in this
// room, or 0 if no other mob shares the same name. The ordering matches
// findMobByName() so that the visual index corresponds to the #N targeting.
func (r *Room) GetMobDuplicateIndex(mobInstanceId int) int {
```

Edit `internal/rooms/roomdetails.go`, old:

```go
	// Count visible mob names for duplicate detection
	mobNameCount := map[string]int{}
	for _, mobInstanceId := range r.mobs {
		if mob := mobs.GetInstance(mobInstanceId); mob != nil {
			// Defense-in-depth: a stale listing (mob moved away via schedule/
			// patrol but still listed here) must never render as a ghost.
			if mob.Character.RoomId != r.RoomId {
				continue
			}
			if !user.Character.Perceives(&mob.Character) {
				continue
			}
			mobNameCount[mob.Character.Name]++
		}
	}
	mobNameIndex := map[string]int{}
```

New:

```go
	// Duplicate names are numbered among the mobs this viewer perceives, the
	// one count the touch deck's labels share (Room.PerceivedMobOrdinals,
	// D19).
	mobOrdinals := r.PerceivedMobOrdinals(user.Character)
```

Edit, old:

```go
			// Assign duplicate index when multiple mobs share the same name
			if mobNameCount[mob.Character.Name] > 1 {
				mobNameIndex[mob.Character.Name]++
				mobName.DuplicateIndex = mobNameIndex[mob.Character.Name]
			}
```

New:

```go
			// Assign duplicate index when multiple mobs share the same name
			if n := mobOrdinals[mobInstanceId]; n > 0 {
				mobName.DuplicateIndex = n
			}
```

The draw loop keeps its own stale and perception skips (lines 285-292), so the numbering is identical: the draw loop visits the same mobs in the same order the count did.

- [ ] **Step 4: `aimFigures` skips a stale listing**

Edit `internal/actions/sight_aim.go`, old:

```go
	for _, mid := range room.GetMobs() {
		if m := mobs.GetInstance(mid); m != nil && viewer.Perceives(&m.Character) {
			figures = append(figures, fmt.Sprintf(`#%d`, mid))
		}
	}
```

New:

```go
	for _, mid := range room.GetMobs() {
		// A mob listed here whose own room is elsewhere is a stale listing:
		// look's roster never shows it, so no aim names it either (plan
		// 3a-2 decision B7).
		if m := mobs.GetInstance(mid); m != nil && m.Character.RoomId == room.RoomId && viewer.Perceives(&m.Character) {
			figures = append(figures, fmt.Sprintf(`#%d`, mid))
		}
	}
```

Update `aimFigures`' doc comment: "the mobs they perceive that stand in this room, in room order".

**Audit (fact review): the skip drops a mob whose `Character.RoomId` is 0 or another room at every caller.** `aimFigures` has 4 production callers (`grep -rn "aimFigures(" internal --include=*.go | grep -v _test`): `actions/look.go:115` (`look #N` at shapes), `actions/sight_aim.go:92` (aim by sight), `actions/sleeping_target.go:80`, `actions/visible_here.go:90` (`VisibleHere`, and so every button). A live mob always carries its room (spawn and every move set it); a test fixture may not. Measured on master `73f596df9` with this one-line change in a scratch worktree: `go test ./internal/actions/ ./internal/usercommands/ ./internal/buttons/ ./modules/gmcp/ ./internal/behaviortree/ ./internal/hooks/ ./internal/guards/ -count=1` printed `ok` seven times, so no shipped test relied on a mob with no room; the fixtures this plan builds on set it (`seedAllRegistries`' Skeleton `RoomId: 1`, `internal/usercommands/usercommands_test.go:174-175`; `addSkeleton` below). Run that same command here, after Step 4, and write the list of failing tests (expected: none) into the commit message body. A test that fails because its mob has no `Character.RoomId` gets `RoomId` set to its room in the fixture; never loosen the skip to pass it (owner rule on game-wide behaviour). Any new fixture in Tasks 6 to 11 that adds a mob sets `Character.RoomId`.

- [ ] **Step 5: Create `internal/actions/visible_labels.go`**

```go
package actions

import (
	"fmt"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// figureLabel names a figure at shapes on a touch button (plan 3a-2
// decision B8).
const figureLabel = `Figure`

// VisibleLabels names each thing in v the way the touch deck labels it
// (spec 3, D19), by ref: a creature at clear sight by its name with look's
// " #N" when another perceived creature here shares it
// (rooms.Room.PerceivedMobOrdinals); a corpse with " #N" by serial order
// when another listed corpse shares its name; a figure at shapes as
// "Figure", numbered in aimFigures' order when there are several; anything
// else by its Name. It is built only when a level is built, never in the
// per-round top build (guard 9).
func VisibleLabels(viewer *users.UserRecord, room *rooms.Room, v Visible) map[string]string {
	out := make(map[string]string, len(v.Things))
	if viewer == nil || viewer.Character == nil || room == nil {
		return out
	}
	ordinals := room.PerceivedMobOrdinals(viewer.Character)
	figures, corpseNames := 0, map[string]int{}
	for _, th := range v.Things {
		switch {
		case (th.Kind == VisibleCreature || th.Kind == VisiblePlayer) && th.Sight != messaging.SightFull:
			figures++
		case th.Kind == VisibleCorpse:
			corpseNames[th.Name]++
		}
	}
	figure, corpseSeen := 0, map[string]int{}
	for _, th := range v.Things {
		label := th.Name
		switch {
		case (th.Kind == VisibleCreature || th.Kind == VisiblePlayer) && th.Sight != messaging.SightFull:
			figure++
			label = figureLabel
			if figures > 1 {
				label = fmt.Sprintf(`%s #%d`, figureLabel, figure)
			}
		case th.Kind == VisibleCreature:
			if id, _, ok := FigureRef(th.Ref); ok && ordinals[id] > 0 {
				label = fmt.Sprintf(`%s #%d`, th.Name, ordinals[id])
			}
		case th.Kind == VisibleCorpse && corpseNames[th.Name] > 1:
			corpseSeen[th.Name]++
			label = fmt.Sprintf(`%s #%d`, th.Name, corpseSeen[th.Name])
		}
		out[th.Ref] = label
	}
	return out
}

// FigureRef reads one of aimFigures' refs, "#<mob instance id>" or
// "@<user id>" (player true): the one parse of a figure's ref, read by
// aimIdForm, figureThing, VisibleLabels and the touch deck's provider (plan
// 3a-2, review M8). ok is false for anything else, a zero id included.
func FigureRef(ref string) (id int, player bool, ok bool) {
	if len(ref) < 2 || (ref[0] != '#' && ref[0] != '@') {
		return 0, false, false
	}
	n, err := strconv.Atoi(ref[1:])
	if err != nil || n <= 0 {
		return 0, false, false
	}
	return n, ref[0] == '@', true
}
```

Add `"strconv"` to `visible_labels.go`'s imports. Then make the two existing parses of a figure's ref call it. In `internal/actions/sight_aim.go`, `aimIdForm` (147-153), old:

```go
	if len(name) < 2 || (name[0] != '@' && name[0] != '#') {
		return false
	}
	n, err := strconv.Atoi(name[1:])
	return err == nil && n > 0
```

New:

```go
	_, _, ok := FigureRef(name)
	return ok
```

In `internal/actions/visible_here.go`, `figureThing` (117-132), old:

```go
	id, _ := strconv.Atoi(ref[1:])
	if ref[0] == '@' {
```

New:

```go
	id, player, _ := FigureRef(ref)
	if player {
```

`go build ./internal/actions/` names an import either file no longer needs (`strconv`); drop it there only if the compiler says so. Behaviour is unchanged: both parsed `#`/`@` and digits, and every figure ref aimFigures builds has a positive id.

Corpses are in `room.Corpses` order in `VisibleHere` (F29), which is serial order because `AddCorpse` appends with the next serial.

- [ ] **Step 6: Run the packages**

Run: `go test ./internal/rooms/ ./internal/actions/ -count=1`
Expected: `ok` twice (the Windows-only `internal/rooms` failures `TestDeleteZone_RemovesEveryTree` and `TestRenameZone_MovesRewritesAndRekeys` are not this plan's; remove any `ziggurat_test_zone/` or `rename_probe_zone/` folder they leave). `stale_mob_ids_test.go` and `respawn_targeting_test.go` hold the roster's numbering; they must stay green.

- [ ] **Step 7: Sabotage**

(a) In `PerceivedMobOrdinals` delete `|| !viewer.Perceives(&m.Character)`. Run step 6: `TestPerceivedMobOrdinals_CountsOnlyWhatTheViewerPerceives` FAILS. Restore.
(b) In `aimFigures` delete `m.Character.RoomId == room.RoomId &&`. Run: `TestVisibleHere_SkipsAStaleListing` FAILS. Restore and re-run: `ok`.

- [ ] **Step 8: Guards, lint, commit**

Run `go test . ./internal/guards/ ./internal/usercommands/ -count=1`, gofmt, lint, then:

```bash
git add internal/rooms/rooms.go internal/rooms/roomdetails.go internal/rooms/perceived_ordinals_test.go internal/actions/sight_aim.go internal/actions/visible_here.go internal/actions/visible_labels.go internal/actions/visible_labels_test.go
git commit -F - <<'EOF'
feat(rooms,actions): one perceived count for duplicate names (#779 D19)

Room.PerceivedMobOrdinals numbers twins among what the viewer perceives;
look's roster calls it and VisibleLabels gives touch buttons look's own
"guard #1". aimFigures skips a stale listing for every caller.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 5: Shared rules the provider reads: `ForageableBiome`, `BuyChoices`, `DefuseMinRank`

**Files:**
- Modify: `internal/actions/forage.go` (54-55; a new function after `Forage`)
- Modify: `internal/actions/buy.go` (the cap read at 545 and the catalogue loops in `tryPurchaseFromInventory`, 538-630; new types and functions `inventoryCatalog`, `shelfCap`, `shelfChoiceNames`, `BuyChoice`, `BuyChoices`, `choicesNamed`)
- Modify: `internal/actions/defuse.go` (60-68)
- Create: `internal/actions/buy_choices_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/actions/buy_choices_test.go`:

```go
package actions

import (
	"testing"
	"time"

	"github.com/GoMudEngine/GoMud/internal/baubles"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/shops"
	"github.com/stretchr/testify/require"
)

// B12: a second row of one name asks by position, as Buy selects, and its
// label carries " #2" so the two buttons read apart after ShortLabel (review
// I1).
func TestChoicesNamed_TellsTwinRowsApartByPosition(t *testing.T) {
	require.Equal(t, []BuyChoice{
		{Label: "Trinket", Request: "Trinket"},
		{Label: "Rusty Pot", Request: "Rusty Pot"},
		{Label: "Trinket #2", Request: "2.Trinket"},
	}, choicesNamed([]string{"Trinket", "Rusty Pot", "Trinket"}))
}

// B12 (fact review): a shelf over its cap is trimmed by Buy before it
// selects (buy.go:545, EnforceAffixedCap), so BuyChoices counts rows on the
// trimmed shelf too, or a button would name a row by the wrong position. It
// trims a copy: the living shop is unchanged by a level build.
func TestBuyChoices_CountRowsAsBuyDoesAfterTheCap(t *testing.T) {
	now := stolenTestNow
	si := shelfBuyFixture(t, 1, now)
	old := newBauble(t, "Trinket", "trinket", 12, baubles.StatusFallback)
	newer := newBauble(t, "Trinket", "trinket", 14, baubles.StatusFallback)
	si.AffixedStock = []shops.AffixedStockEntry{
		{Item: old, Price: 12, AddedAt: now.Add(-2 * time.Hour)},
		{Item: newer, Price: 14, AddedAt: now.Add(-time.Hour)},
	}
	buyer := shelfBuyer(t, 1, 100)
	names := shelfChoiceNames(buyer, si, now)
	require.Equal(t, []string{"Trinket"}, names, "the cap of one leaves one row, as Buy will see it")
	require.Len(t, si.AffixedStock, 2, "the living shop is not trimmed by a level build")
	require.Equal(t, []int{12, 14}, []int{si.AffixedStock[0].Price, si.AffixedStock[1].Price},
		"nor shifted in place: slices.Delete on a shared backing array would move the rows")
	res := tryPurchaseFromInventory(buyer, choicesNamed(names)[0].Request, nil, si)
	require.True(t, res.Success, "res=%+v", res)
	require.Equal(t, 86, buyer.GetCharacter().Gold, "the row the button named: the newer one, which the cap kept")
}

// B12: the shelf's rows reach BuyChoices from the catalogue Buy matches
// (inventoryCatalog), and the second twin's request buys the second row.
func TestBuyChoices_NameARowBuyFinds(t *testing.T) {
	now := stolenTestNow
	si := shelfBuyFixture(t, 12, now)
	first := newBauble(t, "Trinket", "trinket", 12, baubles.StatusFallback)
	second := newBauble(t, "Trinket", "trinket", 14, baubles.StatusFallback)
	si.AffixedStock = []shops.AffixedStockEntry{
		{Item: first, Price: 12, AddedAt: now.Add(-2 * time.Hour)},
		{Item: second, Price: 14, AddedAt: now.Add(-time.Hour)},
	}
	buyer := shelfBuyer(t, 1, 100)
	names := shelfChoiceNames(buyer, si, now)
	choices := choicesNamed(names)
	require.Len(t, choices, 2)
	// A button's line has no "from" clause, so Buy passes the request on as
	// written (buy.go:333-349 lower-cases only when it parses "from"); the
	// match ignores case itself (util.NormalizeForMatch, util.go:564-569).
	// The test passes the request exactly as the button's line carries it.
	res := tryPurchaseFromInventory(buyer, choices[1].Request, nil, si)
	require.True(t, res.Success, "res=%+v", res)
	require.Equal(t, 86, buyer.GetCharacter().Gold, "the second row's own price")
}

// B19: the biome rule Forage reads.
func TestForageableBiome(t *testing.T) {
	require.False(t, ForageableBiome(nil))
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"forest": {BiomeId: "forest"}, "city": {BiomeId: "city"}}))
	require.True(t, ForageableBiome(&rooms.Room{Biome: "forest"}))
	require.False(t, ForageableBiome(&rooms.Room{Biome: "city"}))
}
```

Check first: `stolenTestNow` (`stolen_bauble_test.go:36`), `shelfBuyFixture` and `shelfBuyer` (`buy_shelf_test.go:27, 44`; the fixture pins the cap at its `limit`) and `newBauble` (`sell_bauble_test.go:48`) are this package's test helpers (F51).

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/actions/ -run 'ChoicesNamed|BuyChoices|ForageableBiome' -count=1`
Expected: FAIL to compile: `undefined: BuyChoice`, `choicesNamed`, `inventoryCatalog`, `ForageableBiome`.

- [ ] **Step 3: `ForageableBiome`**

Edit `internal/actions/forage.go`, old:

```go
	biome := room.GetBiome()
	if _, ok := forager.ForageYields[biome.BiomeId]; !ok {
```

New:

```go
	biome := room.GetBiome()
	if !ForageableBiome(room) {
```

Append to the end of `internal/actions/forage.go`:

```go
// ForageableBiome reports whether room's biome yields anything to forage
// (forager.ForageYields): the one statement of forage's biome rule, read by
// Forage and by the touch deck's Forage button (plan 3a-2 decision B19).
func ForageableBiome(room *rooms.Room) bool {
	if room == nil {
		return false
	}
	_, ok := forager.ForageYields[room.GetBiome().BiomeId]
	return ok
}
```

(Check first that `forage.go` imports `rooms`; add `"github.com/GoMudEngine/GoMud/internal/rooms"` if not.)

- [ ] **Step 4: The buy catalogue as data**

Read `internal/actions/buy.go:537-630` first. Edit, old (the block from `type invEntry struct {` through the end of the shelf loop, ending with `itemNamesFancy = append(itemNamesFancy, e.Item.DisplayName())` and its closing `}`): replace with

```go
	available, itemNames, itemNamesFancy := inventoryCatalog(buyer, shopInv, now)
```

and move the removed lines into a new function after `tryPurchaseFromInventory`:

```go
// inventoryEntry is one row a ShopInventory shop sells: base stock (entry
// set, affixedIdx -1) or a shelf row (affixedIdx its raw AffixedStock
// index).
type inventoryEntry struct {
	entry      *shops.StockEntry
	item       items.Item
	price      int
	affixedIdx int
}

// inventoryCatalog is every row shopInv sells buyer now, in the order Buy
// counts them (stock, then the shelf in list order), with each row's name
// for matching and its display name. tryPurchaseFromInventory selects from
// it by position; BuyChoices names its rows for the touch deck, so a
// button's line names exactly a row Buy finds (plan 3a-2 decision B12).
func inventoryCatalog(buyer Actor, shopInv *shops.ShopInventory, now time.Time) (available []inventoryEntry, itemNames, itemNamesFancy []string) {
	cfg := shops.PricingConfigFromBalance()
	char := buyer.GetCharacter()
	barterMaxDiscount := float64(configs.GetBalanceConfig().BarterMaxDiscount)
	// ... the two loops exactly as they stood in tryPurchaseFromInventory,
	// with invEntry renamed inventoryEntry ...
	return available, itemNames, itemNamesFancy
}
```

The two loops are moved verbatim (the stock loop over `shopInv.Stock` and the shelf loop over `shopInv.ListedIndexes(now)`), with their comments. In `tryPurchaseFromInventory` delete the now unused `cfg :=` and `barterMaxDiscount :=` lines and their comment; keep `char := buyer.GetCharacter()` (used after the loops, F50). `go build ./internal/actions/` names anything missed. Add `"time"` to the imports if absent.

Then add after `inventoryCatalog`:

```go
// BuyChoice is one row a merchant sells, as a touch button offers it (spec
// 3, 7.1 and D17): Label is what the buyer reads, Request the name a buy
// line asks for it by.
type BuyChoice struct {
	Label   string
	Request string
}

// shelfCap is the secondhand shelf's cap, read by Buy's lazy trim and by
// BuyChoices' count (one statement of where the cap comes from).
func shelfCap() int {
	return int(configs.GetBalanceConfig().ShopAffixedStockCap)
}

// shelfChoiceNames is inventoryCatalog's names for shopInv as Buy will see
// them: Buy trims a shelf over its cap before it selects by position
// (tryPurchaseFromInventory's EnforceAffixedCap), so the count runs on a copy
// trimmed the same way. The copy's AffixedStock is its own slice, because
// EnforceAffixedCap deletes in place; the living shop is unchanged.
func shelfChoiceNames(buyer Actor, shopInv *shops.ShopInventory, now time.Time) []string {
	view := *shopInv
	view.AffixedStock = slices.Clone(shopInv.AffixedStock)
	view.EnforceAffixedCap(shelfCap(), now)
	_, names, _ := inventoryCatalog(buyer, &view, now)
	return names
}

// BuyChoices lists what shopMob, or the merchant player shopUser, sells
// buyer now, from the catalogue Buy matches against: inventoryCatalog for a
// mob with a ShopInventory (on a shelf trimmed to its cap as Buy trims it),
// buildLegacyCatalog over the in-stock shop otherwise (the branch Buy
// takes). It changes nothing: no restock, and the trim is on a copy.
func BuyChoices(buyer Actor, shopMob *mobs.Mob, shopUser *users.UserRecord) []BuyChoice {
	var names []string
	switch {
	case shopMob != nil:
		if shopInv := shops.GetShopInventory(shopMob.Zone, int(shopMob.MobId), shopMob.HomeRoomId); shopInv != nil {
			names = shelfChoiceNames(buyer, shopInv, shops.ShelfNow())
		} else {
			cat := buildLegacyCatalog(shopMob.Character.Shop.GetInstock())
			names = cat.allNames()
		}
	case shopUser != nil:
		cat := buildLegacyCatalog(shopUser.Character.Shop.GetInstock())
		names = cat.allNames()
	}
	return choicesNamed(names)
}

// choicesNamed turns catalogue names into choices: a second row of one name
// asks by position, "2.name", as Buy selects (util.FindMatchIndexIn), and is
// labelled "name #2", an ordinal ShortLabel keeps whole (review I1).
func choicesNamed(names []string) []BuyChoice {
	out := make([]BuyChoice, 0, len(names))
	seen := map[string]int{}
	for _, n := range names {
		seen[n]++
		label, req := n, n
		if seen[n] > 1 {
			label = fmt.Sprintf(`%s #%d`, n, seen[n])
			req = fmt.Sprintf(`%d.%s`, seen[n], n)
		}
		out = append(out, BuyChoice{Label: label, Request: req})
	}
	return out
}
```

In `tryPurchaseFromInventory` change `shopInv.EnforceAffixedCap(int(configs.GetBalanceConfig().ShopAffixedStockCap), now)` (`buy.go:545`) to `shopInv.EnforceAffixedCap(shelfCap(), now)`. Add `"slices"` to the imports if absent.

- [ ] **Step 5: `DefuseMinRank`**

Edit `internal/actions/defuse.go`, old:

```go
	if skillLevel < 3 {
```

New:

```go
	if skillLevel < DefuseMinRank {
```

Add the constant above `Defuse`'s doc comment (`defuse.go:53-57`), so that comment stays attached to its function. Edit, old:

```go
// Defuse attempts to disarm a trap on a room exit or container lock.
```

New:

```go
// DefuseMinRank is the Skullduggery rank a defuse needs: the one statement,
// read by Defuse and by the touch deck's Open level (plan 3a-2 decision
// B22).
const DefuseMinRank = 3

// Defuse attempts to disarm a trap on a room exit or container lock.
```

(Check first: `grep -n "^// Defuse attempts" internal/actions/defuse.go` prints line 53 once.) The doc's own "Skullduggery rank 3 is the minimum." becomes "Skullduggery rank DefuseMinRank is the minimum."

- [ ] **Step 6: Run the package**

Run: `go test ./internal/actions/ -count=1`
Expected: `ok` (every `buy_shelf_test.go` and buy test stays green: the refactor changes no behaviour).

- [ ] **Step 7: Sabotage**

(a) In `choicesNamed` change `if seen[n] > 1 {` to `if false {`. Run step 6: `TestChoicesNamed_TellsTwinRowsApartByPosition` and `TestBuyChoices_NameARowBuyFinds` FAIL. Restore.
(b) In `shelfChoiceNames` delete `view.EnforceAffixedCap(shelfCap(), now)`. Run step 6: `TestBuyChoices_CountRowsAsBuyDoesAfterTheCap` FAILS (two names). Restore.
(c) In `shelfChoiceNames` delete `view.AffixedStock = slices.Clone(shopInv.AffixedStock)`. Run step 6: the same test FAILS (`nor shifted in place`). Restore and re-run: `ok`.

- [ ] **Step 8: Guards, lint, commit**

```bash
git add internal/actions/forage.go internal/actions/buy.go internal/actions/defuse.go internal/actions/buy_choices_test.go
git commit -F - <<'EOF'
refactor(actions): the rules touch buttons read, stated once (#779)

ForageableBiome, inventoryCatalog (shared by Buy and BuyChoices, twin rows
asked as 2.name) and DefuseMinRank, so the Interact provider reads the
game's own rules instead of copies.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 6: Interact: the provider, the action list, Look, Talk, Consider, Search

**Files:**
- Create: `internal/usercommands/touch_interact.go`, `internal/usercommands/touch_interact_test.go`
- Modify: `internal/conversation/marker.go` (new `TopicsFor` before `Marker` 19-32), `internal/conversation/talk.go` (40-45)
- Modify: `modules/gmcp/gmcp.Buttons_test.go` (`TestButtonsWatch_SendsOnceThenOnlyOnChange`, 117-120)

- [ ] **Step 1: Write the failing tests**

Create `internal/usercommands/touch_interact_test.go`:

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// interactCtx is user's deck context in room on the upright phone.
func interactCtx(user *users.UserRecord, room *rooms.Room) *buttons.Context {
	return &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
}

// interactItems is the Interact level at path, by item key.
func interactItems(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...string) map[string]buttons.Item {
	t.Helper()
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: path})
	require.True(t, ok, "the level at %v builds", path)
	out := map[string]buttons.Item{}
	for _, it := range lf.Items {
		out[it.Key] = it
	}
	return out
}

// keysOf lists a level's keys in its order.
func keysOf(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...string) []string {
	t.Helper()
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: path})
	require.True(t, ok)
	keys := []string{}
	for _, it := range lf.Items {
		keys = append(keys, it.Key)
	}
	return keys
}

// fight puts user in a fight with the Skeleton (mob 100).
func fight(t *testing.T, user *users.UserRecord) {
	t.Helper()
	require.NoError(t, user.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 100}}, state.TransitionReason{}))
	t.Cleanup(func() { user.Character.CombatPhase = combatphase.NewMachine() })
	require.True(t, user.Character.IsInCombat(), "premise: fighting")
}

// talkative gives each mob instance a dialogue file, keyed by its own
// template id and zone as dialogue.Load keys it (seedAllRegistries'
// Skeleton 100 has no Zone; addSkeleton's have "TestZone").
func talkative(t *testing.T, ids ...int) {
	t.Helper()
	for _, id := range ids {
		m := mobs.GetInstance(id)
		require.NotNil(t, m, "mob %d", id)
		t.Cleanup(dialogue.InstallForTest(&dialogue.DialogueFile{MobId: int(m.MobId), Zone: m.Zone}))
	}
}

// 7.1: in the NPC room the level offers Look (tap the room, long press what
// is here), Talk and Consider acting at once on the one creature, and
// Search, in the spec's order.
func TestInteract_TheNpcRoom(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	talkative(t, 100)
	// Empty hands, so Give (Task 8) stays out of this room's list.
	origItems := user.Character.Items
	user.Character.Items = nil
	t.Cleanup(func() { user.Character.Items = origItems })
	require.Equal(t, []string{"look", "talk", "consider", "search"}, keysOf(t, user, room))
	it := interactItems(t, user, room)
	require.Equal(t, "look", it["look"].Line)
	require.Equal(t, "look", it["look"].LongSub, "the long press opens what is here")
	require.Equal(t, "Look at the room", it["look"].Aria)
	require.Equal(t, "talk #100", it["talk"].Line, "one creature: Talk acts at once")
	require.Equal(t, "#100", it["talk"].Ref)
	require.Equal(t, messaging.SightFull, it["talk"].Need, "Talk needs the name (B10)")
	require.Equal(t, "consider #100", it["consider"].Line)
	require.Equal(t, messaging.SightShapes, it["consider"].Need)
	require.Equal(t, "search", it["search"].Line)

	here := interactItems(t, user, room, "look")
	require.Equal(t, "look #100", here["#100"].Line)
	require.Equal(t, "look @2", here["@2"].Line, "Bobrick")
}

// Blind review round 2: Look's corner mark promises a level, so Look has no
// long press when nothing is listed (a blinded player sees nothing here);
// its tap still looks at the room, and the long level does not apply.
func TestInteract_LookHasNoLongPressWhenNothingIsListed(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	require.NotEmpty(t, interactItems(t, user, room)["look"].LongSub, "premise: lit, the Skeleton and Bobrick are listed")
	blindForSpeechTest(t, user)
	look := interactItems(t, user, room)["look"]
	require.Equal(t, "look", look.Line)
	require.Empty(t, look.LongSub, "nothing listed: no long press, no corner mark")
	_, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"look"}})
	require.False(t, ok, "the long level does not apply")
}

// Review I2: Talk shows only for an NPC with something to say, by the rule
// the talk marker and talk itself read (conversation.TopicsFor): a dialogue
// file and not charmed. A mob with no file, or a charmed one, gets no Talk.
func TestInteract_TalkOnlyForAnNpcWithTopics(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	_, ok := interactItems(t, user, room)["talk"]
	require.False(t, ok, "no dialogue file: no Talk")
	talkative(t, 100)
	_, ok = interactItems(t, user, room)["talk"]
	require.True(t, ok, "premise: with a file, Talk")
	skel := mobs.GetInstance(100)
	skel.Character.Charm(user.UserId, 10, ``)
	t.Cleanup(func() { skel.Character.Charmed = nil })
	_, ok = interactItems(t, user, room)["talk"]
	require.False(t, ok, "charmed: no Talk, as the marker shows none")
}

// D24: a fight keeps Look, Consider and Search and hides Talk.
func TestInteract_AFightHidesTalk(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	talkative(t, 100)
	fight(t, user)
	require.Equal(t, []string{"look", "consider", "search"}, keysOf(t, user, room))
	_, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"talk"}})
	require.False(t, ok, "Talk's level does not apply in a fight")
}

// 7.1: two creatures open a pick level, each named as look names it (D19).
func TestInteract_TwoCreaturesOpenAPickLevel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	addSkeleton(t, room, 101)
	talkative(t, 100, 101)
	it := interactItems(t, user, room)
	require.True(t, it["talk"].Opens)
	require.Equal(t, "talk", it["talk"].Sub)
	pick := interactItems(t, user, room, "talk")
	require.Equal(t, "Skeleton #1", pick["#100"].Label)
	require.Equal(t, "Skeleton #2", pick["#101"].Label)
	require.Equal(t, "talk #101", pick["#101"].Line)
	require.Equal(t, "Talk to Skeleton #2", pick["#101"].Aria)
}

// The face is the same in every state that shows Interact, and reads
// nothing per round.
func TestInteract_TheFaceOpensTheLevel(t *testing.T) {
	face, ok := interactProvider{}.Face(nil)
	require.True(t, ok)
	require.Equal(t, buttons.Face{Label: "Interact", Opens: true}, face)
	_, pressable := interactProvider{}.Line(nil, false)
	require.False(t, pressable, "Interact only opens")
}
```

Add the shared helper (used by later tasks too) at the end of the same file:

```go
// addSkeleton puts another Skeleton (template 1) in room as instance id.
func addSkeleton(t *testing.T, room *rooms.Room, id int) {
	t.Helper()
	m := &mobs.Mob{MobId: 1, InstanceId: id, HomeRoomId: room.RoomId, Zone: "TestZone"}
	m.Character.Name = "Skeleton"
	m.Character.RoomId = room.RoomId
	mobs.SetInstanceForTest(id, m)
	room.AddMob(id)
	t.Cleanup(func() { room.RemoveMob(id); mobs.SetInstanceForTest(id, nil) })
}
```

(Add `"github.com/GoMudEngine/GoMud/internal/mobs"` and `"github.com/GoMudEngine/GoMud/internal/dialogue"` to the imports. Check first that `room.RemoveMob(id)` exists: `grep -n "func (r \*Room) RemoveMob" internal/rooms/rooms.go`. A fresh combat phase is `combatphase.NewMachine()` (`internal/state/combatphase/combatphase.go:228`). `dialogue.InstallForTest(df) func()` is at `internal/dialogue/testing.go:7`; `Character.Charm(userId, rounds, expireCommand)` at `internal/characters/charminfo.go:44`. `blindForSpeechTest(t, u)` is this package's blinding helper, `internal/usercommands/speech_sight_wrapper_test.go:48-52`.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/usercommands/ -run 'TestInteract_' -count=1`
Expected: FAIL to compile: `undefined: interactProvider`.

- [ ] **Step 3: Create `internal/usercommands/touch_interact.go`**

```go
package usercommands

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/conversation"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// The touch deck's Interact button (#779, touch arc spec 3 section 7.1),
// action first: its level lists what this room allows, each action only
// where it applies, and an action with one thing to act on acts at once when
// acting cannot surprise the player. Every line names its object by id
// (D17), and every item that names a room object is bound to it (Item.Ref),
// so buttons.Press checks it against the room as it is at the press. It
// lives beside the commands its lines run, so it reads their own rules
// (canLootCorpse, sleepingKeepers, classifyRecipe) and keeps no copy (plan
// 3a-2 decision B1).

// init registers Interact, the deck's first production provider.
func init() { buttons.Register(interactProvider{}) }

// interactProvider fills the Interact role.
type interactProvider struct{}

// Slot is the Interact role.
func (interactProvider) Slot() string { return buttons.RoleInteract }

// Kind is empty: Interact is a role, not a shortcut.
func (interactProvider) Kind() string { return `` }

// Face is the same in every state that shows the role (free, asleep,
// combat): a button that opens the action level. It reads nothing, so the
// per-round top build costs nothing here (guard 9).
func (interactProvider) Face(*buttons.Context) (buttons.Face, bool) {
	return buttons.Face{Label: `Interact`, Opens: true}, true
}

// Line runs nothing: Interact only opens its level (buttons.Press refuses a
// press on a button that opens).
func (interactProvider) Line(*buttons.Context, bool) (string, bool) { return ``, false }

// Level builds the action level (an empty path) or the level an action opens
// (the action's key first, then its own steps).
func (interactProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if d.Long || ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := newInteractScan(ctx)
	if len(d.Path) == 0 {
		return buttons.LevelFace{Items: s.actionItems()}, true
	}
	for _, a := range interactActions {
		if a.key != d.Path[0] {
			continue
		}
		if !s.inState(a) || a.level == nil {
			return buttons.LevelFace{}, false
		}
		if _, ok := a.item(s); !ok {
			return buttons.LevelFace{}, false
		}
		return a.level(s, d.Path[1:])
	}
	return buttons.LevelFace{}, false
}

// interactAction is one row of spec 7.1.
type interactAction struct {
	key    string // the item's Key, and the first path step of its level
	combat bool   // offered in a fight (D24)
	// item is the action's button now; ok false when it does not apply.
	item func(s *interactScan) (buttons.Item, bool)
	// level builds the level the item opens; rest is the path below it.
	level func(s *interactScan, rest []string) (buttons.LevelFace, bool)
}

// interactActions are spec 7.1's rows in deck order (Hint arrives with plan
// 3b). Tasks 7, 8 and 10 of plan 3a-2 add the rest.
var interactActions = []interactAction{
	{key: `look`, combat: true, item: lookItem, level: lookLevel},
	{key: `talk`, item: talkItem, level: talkLevel},
	{key: `consider`, combat: true, item: considerItem, level: considerLevel},
	{key: `search`, combat: true, item: searchItem},
}

// interactScan is one build's view of the room: the player, the room,
// whether they fight, what they see, and labels made once when first asked.
type interactScan struct {
	ctx    *buttons.Context
	user   *users.UserRecord
	room   *rooms.Room
	combat bool
	seen   actions.Visible
	labels map[string]string
}

// newInteractScan reads ctx once.
func newInteractScan(ctx *buttons.Context) *interactScan {
	return &interactScan{ctx: ctx, user: ctx.User, room: ctx.Room, combat: ctx.State == buttons.StateCombat, seen: ctx.Visible()}
}

// inState reports whether a is offered in this state: every action outside
// a fight, the D24 list in one (plan 3a-2 decision B9). Asleep never reaches
// here: the layout hides Interact's cell (cellShown, owner ruling R22).
func (s *interactScan) inState(a interactAction) bool { return !s.combat || a.combat }

// actionItems is the action level: each action that applies, keyed by its
// action so it keeps its cell while the player stays (decision A7).
func (s *interactScan) actionItems() []buttons.Item {
	items := []buttons.Item{}
	for _, a := range interactActions {
		if !s.inState(a) {
			continue
		}
		if it, ok := a.item(s); ok {
			it.Key = a.key
			items = append(items, it)
		}
	}
	return items
}

// label is how the deck names the thing ref names (D19).
func (s *interactScan) label(ref string) string {
	if s.labels == nil {
		s.labels = actions.VisibleLabels(s.user, s.room, s.seen)
	}
	if l, ok := s.labels[ref]; ok {
		return l
	}
	return ref
}

// things lists what the player sees of kind, made out at need or better.
func (s *interactScan) things(kind actions.VisibleKind, need messaging.SightDecision) []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range s.seen.Things {
		if th.Kind == kind && th.Sight <= need {
			out = append(out, th)
		}
	}
	return out
}

// lineFor is a line function running verb at a ref.
func lineFor(verb string) func(string) string {
	return func(ref string) string { return verb + ` ` + ref }
}

// pick is one item per thing: its label, an aria of verb and label, its
// line, bound to it at need.
func (s *interactScan) pick(things []actions.VisibleThing, need messaging.SightDecision, verb string, line func(string) string) []buttons.Item {
	items := make([]buttons.Item, 0, len(things))
	for _, th := range things {
		l := s.label(th.Ref)
		items = append(items, buttons.Item{Key: th.Ref, Label: l, Aria: verb + ` ` + l, Ref: th.Ref, Need: need, Line: line(th.Ref)})
	}
	return items
}

// oneOrPick is an action that acts at once on one thing and opens a pick
// level on several (spec 7.1).
func (s *interactScan) oneOrPick(key, label, verb string, things []actions.VisibleThing, need messaging.SightDecision, line func(string) string) (buttons.Item, bool) {
	switch len(things) {
	case 0:
		return buttons.Item{}, false
	case 1:
		it := s.pick(things, need, verb, line)[0]
		it.Key, it.Label = key, label
		return it, true
	}
	return buttons.Item{Key: key, Label: label, Opens: true, Sub: key}, true
}

// pickLevel is the level a oneOrPick action opens.
func (s *interactScan) pickLevel(rest []string, things []actions.VisibleThing, need messaging.SightDecision, verb string, line func(string) string) (buttons.LevelFace, bool) {
	if len(rest) != 0 || len(things) == 0 {
		return buttons.LevelFace{}, false
	}
	return buttons.LevelFace{Items: s.pick(things, need, verb, line)}, true
}

// mobOf is the mob a "#<id>" ref names, nil for anything else. It reads the
// ref with actions.FigureRef, the one parse of a figure's ref (review M8).
func mobOf(ref string) *mobs.Mob {
	id, player, ok := actions.FigureRef(ref)
	if !ok || player {
		return nil
	}
	return mobs.GetInstance(id)
}

// awake drops the creatures that are asleep: talk refuses a sleeper
// (actions.RefuseMobIfAsleep).
func awake(things []actions.VisibleThing) []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range things {
		if m := mobOf(th.Ref); m != nil && actions.TargetAsleep(&m.Character) {
			continue
		}
		out = append(out, th)
	}
	return out
}

// lookItem: a tap looks at the room; a long press opens what is here, and
// only when something is listed there, so the corner mark never promises an
// empty level (7.1; Look around, Scan and Track, arrive with plan 3b, and
// the aria avoids 3b's "Look around").
func lookItem(s *interactScan) (buttons.Item, bool) {
	it := buttons.Item{Label: `Look`, Aria: `Look at the room`, Line: `look`}
	if len(s.lookThings()) > 0 {
		it.LongSub = `look`
	}
	return it, true
}

// lookThing is one thing Look's long level lists, at the sight its look
// needs.
type lookThing struct {
	th   actions.VisibleThing
	need messaging.SightDecision
}

// lookThings is what is here: creatures and players by name (look #N
// resolves nothing at shapes, F40), corpses at a shape, floor items and
// containers. lookItem and lookLevel read it, so the mark and the level
// agree.
func (s *interactScan) lookThings() []lookThing {
	out := []lookThing{}
	for _, th := range s.seen.Things {
		need := messaging.SightFull
		if th.Kind == actions.VisibleCorpse {
			need = messaging.SightShapes
		}
		if th.Sight > need {
			continue
		}
		out = append(out, lookThing{th: th, need: need})
	}
	return out
}

// lookLevel is Look's long level, what is here; it does not apply when
// nothing is listed.
func lookLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	things := s.lookThings()
	if len(rest) != 0 || len(things) == 0 {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{}
	for _, lt := range things {
		l := s.label(lt.th.Ref)
		lf.Items = append(lf.Items, buttons.Item{Key: lt.th.Ref, Label: l, Aria: `Look at ` + l, Ref: lt.th.Ref, Need: lt.need, Line: `look ` + lt.th.Ref})
	}
	return lf, true
}

// talkThings are the creatures the player can talk to: named, awake, and
// with topics to offer by the rule the talk marker and talk read
// (conversation.TopicsFor: a dialogue file, not charmed; review I2).
func (s *interactScan) talkThings() []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range awake(s.things(actions.VisibleCreature, messaging.SightFull)) {
		if conversation.TopicsFor(mobOf(th.Ref)) != nil {
			out = append(out, th)
		}
	}
	return out
}

// talkItem: one NPC talks at once, several pick (7.1).
func talkItem(s *interactScan) (buttons.Item, bool) {
	return s.oneOrPick(`talk`, `Talk`, `Talk to`, s.talkThings(), messaging.SightFull, lineFor(`talk`))
}

// talkLevel picks whom to talk to.
func talkLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.pickLevel(rest, s.talkThings(), messaging.SightFull, `Talk to`, lineFor(`talk`))
}

// considerThings are what the player can consider (consider aims by sight,
// F42): at clear sight the creatures, as spec 7.1 says; below it every
// figure, players included, in VisibleHere's order, so the labels are
// VisibleLabels' one "Figure #N" numbering. A player and a creature look
// alike as shapes, so leaving players out there would tell the player which
// figure is a creature; typed consider accepts a player too
// (internal/usercommands/consider.go:37-38, ResolveTargetActor; and
// aimIdForm takes "@N" at shapes, internal/actions/sight_aim.go:147-153).
// Decision B40.
func (s *interactScan) considerThings() []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range s.seen.Things {
		switch {
		case th.Kind == actions.VisibleCreature && th.Sight <= messaging.SightShapes:
			out = append(out, th)
		case th.Kind == actions.VisiblePlayer && th.Sight == messaging.SightShapes:
			out = append(out, th)
		}
	}
	return out
}

// considerItem: one creature at once, several pick.
func considerItem(s *interactScan) (buttons.Item, bool) {
	return s.oneOrPick(`consider`, `Consider`, `Consider`, s.considerThings(), messaging.SightShapes, lineFor(`consider`))
}

// considerLevel picks what to consider.
func considerLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.pickLevel(rest, s.considerThings(), messaging.SightShapes, `Consider`, lineFor(`consider`))
}

// searchItem searches the room, always.
func searchItem(*interactScan) (buttons.Item, bool) {
	return buttons.Item{Label: `Search`, Aria: `Search the room`, Line: `search`}, true
}
```

- [ ] **Step 4: One rule for "has something to say" (review I2)**

`conversation.Marker` (`internal/conversation/marker.go:19-32`) and `conversation.Talk` (`internal/conversation/talk.go:40-45`) each state "a dialogue file, and not charmed" inline. Export it once in `internal/conversation/marker.go`, before `Marker`:

```go
// TopicsFor is mob's dialogue file when mob has something to say: nil for
// no mob, a mob with no dialogue file, or a charmed one (charmed NPCs offer
// no topics). The talk marker, talk itself and the touch deck's Talk button
// read it, so all three agree on who can be talked to (touch arc plan 3a-2).
func TopicsFor(mob *mobs.Mob) *dialogue.DialogueFile {
	if mob == nil || mob.Character.IsCharmed() {
		return nil
	}
	return dialogue.Load(int(mob.MobId), mob.Zone)
}
```

In `Marker`, old:

```go
	if mob == nil || mob.Character.IsCharmed() {
		return ""
	}
	df := dialogue.Load(int(mob.MobId), mob.Zone)
	if df == nil {
		return ""
	}
```

New:

```go
	df := TopicsFor(mob)
	if df == nil {
		return ""
	}
```

In `Talk`, old:

```go
	df := dialogue.Load(int(mob.MobId), mob.Zone)
	// Charmed NPCs offer no topics (the marker skips them too).
	if df == nil || mob.Character.IsCharmed() {
```

New:

```go
	df := TopicsFor(mob)
	// No file, or charmed: no topics (the marker and the deck agree).
	if df == nil {
```

Run `go test ./internal/conversation/ -count=1`: `ok` (behaviour unchanged).

- [ ] **Step 5: The gmcp test that assumed an empty Interact slot**

Edit `modules/gmcp/gmcp.Buttons_test.go`, old:

```go
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	watchRounds(1)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "Interact appearing is a change")
```

New:

```go
	// Interact is registered at init (plan 3a-2), so a new face is shown
	// with Target, which no provider fills yet.
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleTarget,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Target", Opens: true}, true }}))
	watchRounds(1)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "Target appearing is a change")
```

- [ ] **Step 6: Run the packages**

Run: `go test ./internal/usercommands/ ./internal/conversation/ ./modules/gmcp/ ./internal/guards/ -count=1`
Expected: `ok` four times. If another gmcp or guards test failed because the Interact slot is no longer empty, it assumed what decision A1 described before any provider; change it the same way as Step 5 and name it in the commit message.

- [ ] **Step 7: Sabotage**

(a) In `inState` change `return !s.combat || a.combat` to `return true`. Run step 6: `TestInteract_AFightHidesTalk` FAILS. Restore.
(b) In `talkItem` change `messaging.SightFull` to `messaging.SightShapes`. Run step 6: `TestInteract_TheNpcRoom` FAILS on Talk's `Need`. Restore. (Look's sight rule is held by Task 11's shapes scene.)
(c) In `TopicsFor` delete `|| mob.Character.IsCharmed()`. Run step 6: `TestInteract_TalkOnlyForAnNpcWithTopics` FAILS (`charmed: no Talk`). Restore.
(d) In `lookItem` change `if len(s.lookThings()) > 0 {` to `if true {`. Run step 6: `TestInteract_LookHasNoLongPressWhenNothingIsListed` FAILS (`nothing listed: no long press`). Restore and re-run: `ok`.

- [ ] **Step 8: Guards, lint, commit**

```bash
git add internal/usercommands/touch_interact.go internal/usercommands/touch_interact_test.go internal/conversation/marker.go internal/conversation/talk.go modules/gmcp/gmcp.Buttons_test.go
git commit -F - <<'EOF'
feat(usercommands): the touch deck's Interact button (#779 7.1)

The first production provider: Interact opens a level of what this room
allows, action first. This commit brings Look (long press: what is here),
Talk (only an NPC with topics, by conversation.TopicsFor, the rule the
talk marker and talk now share) and Consider (at once for one creature, a
pick for several, labelled as look names them) and Search; a fight keeps
the D24 list.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 7: Interact: Get, Loot, Corpse, Container (P13)

**Files:**
- Create: `internal/usercommands/touch_interact_floor.go`
- Modify: `internal/usercommands/touch_interact.go` (`interactActions`)
- Modify: `internal/usercommands/touch_interact_test.go` (new tests)

- [ ] **Step 1: Write the failing tests**

Append to `internal/usercommands/touch_interact_test.go`:

```go
// 7.1: one floor item is taken at once; several open a stay level with All.
func TestInteract_GetTakesOneAtOnceOrPicksWithAll(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	a, b := items.New(10001), items.New(10001)
	room.AddItem(a, false)
	t.Cleanup(func() { room.RemoveItem(a, false); room.RemoveItem(b, false) })
	it := interactItems(t, user, room)
	require.Equal(t, "get "+a.ShorthandId(), it["get"].Line)
	room.AddItem(b, false)
	require.True(t, interactItems(t, user, room)["get"].Opens)
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{"get"}})
	require.True(t, ok)
	require.True(t, lf.Stay, "Get's pick stays open (7.1)")
	got := interactItems(t, user, room, "get")
	require.Equal(t, "get "+b.ShorthandId(), got[b.ShorthandId()].Line)
	require.Equal(t, "get all", got["all"].Line)
}

// D1: Loot shows for a creature corpse you may loot that holds something;
// Corpse opens Assess and Salvage; a player corpse gets Assess only; in a
// fight Corpse is Assess only (D24).
func TestInteract_LootAndCorpse(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	orig := room.Corpses
	t.Cleanup(func() { room.Corpses = orig })
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 5}})
	ref := room.Corpses[len(room.Corpses)-1].ShorthandId()
	it := interactItems(t, user, room)
	require.Equal(t, "loot "+ref, it["loot"].Line)
	require.True(t, it["corpse"].Opens)
	acts := interactItems(t, user, room, "corpse")
	require.Equal(t, "assess "+ref, acts["assess"].Line)
	require.Equal(t, "salvage "+ref, acts["salvage"].Line)
	require.True(t, acts["salvage"].Dim, "Salvage dims while the corpse holds loot (B20)")

	room.Corpses[len(room.Corpses)-1].Loot = rooms.Container{}
	_, hasLoot := interactItems(t, user, room)["loot"]
	require.False(t, hasLoot, "an empty corpse has no Loot (D1)")

	room.AddCorpse(rooms.Corpse{UserId: 2, Character: characters.Character{Name: "Bobrick"}, Loot: rooms.Container{Gold: 5}})
	pc := room.Corpses[len(room.Corpses)-1].ShorthandId()
	_, hasLoot = interactItems(t, user, room)["loot"]
	require.False(t, hasLoot, "a player corpse seen clearly has no Loot, though it holds gold and no one owns it (D1)")
	acts = interactItems(t, user, room, "corpse", pc)
	require.Contains(t, acts, "assess")
	require.NotContains(t, acts, "salvage", "a player corpse: Assess only (D1)")

	fight(t, user)
	acts = interactItems(t, user, room, "corpse", ref)
	require.NotContains(t, acts, "salvage", "a fight: Assess only (D24)")
}

// P13: an unlocked container opens Look in and its contents (stay); a
// locked one has no Container row.
func TestInteract_Container(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	orig := room.Containers
	t.Cleanup(func() { room.Containers = orig })
	sword := items.New(10001)
	room.Containers = map[string]rooms.Container{"chest": {Items: []items.Item{sword}}}
	it := interactItems(t, user, room)
	require.Equal(t, "Chest", it["container"].Label)
	in := interactItems(t, user, room, "container")
	require.Equal(t, "look in chest", in["look in"].Line)
	require.Equal(t, "get "+sword.ShorthandId()+" from chest", in[sword.ShorthandId()].Line)
	require.Equal(t, "chest", in[sword.ShorthandId()].Ref, "bound to the container")
	ctx := interactCtx(user, room)
	require.True(t, in[sword.ShorthandId()].Holds(ctx), "and to the item: it is there")
	room.Containers = map[string]rooms.Container{"chest": {}}
	require.False(t, in[sword.ShorthandId()].Holds(ctx), "taken since the build: the press is stale (M9)")

	room.Containers = map[string]rooms.Container{"chest": {Lock: gamelock.Lock{Difficulty: 5}, Items: []items.Item{sword}}}
	require.NotContains(t, interactItems(t, user, room), "container", "a locked container is Open's")

	// Review M6: two containers open a pick, named in the same case as the
	// one-container row.
	room.Containers = map[string]rooms.Container{"chest": {}, "barrel": {}}
	require.Equal(t, "Containers", interactItems(t, user, room)["container"].Label)
	pick := interactItems(t, user, room, "container")
	require.Equal(t, "Chest", pick["chest"].Label)
	require.Equal(t, "Barrel", pick["barrel"].Label)
}
```

(Add `characters`, `items`, `gamelock` to the test imports.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/usercommands/ -run 'TestInteract_(Get|Loot|Container)' -count=1`
Expected: FAIL: no `get`, `loot`, `corpse` or `container` keys (and a nil-map panic or a `false` level for `get`).

- [ ] **Step 3: Create `internal/usercommands/touch_interact_floor.go`**

```go
package usercommands

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// Interact's floor rows (spec 7.1, D1, P13): Get, Loot, Corpse, Container.

// floorThings are the items on the floor the player sees.
func (s *interactScan) floorThings() []actions.VisibleThing {
	return s.things(actions.VisibleItem, messaging.SightFull)
}

// getItem: one item is taken at once, several pick (7.1).
func getItem(s *interactScan) (buttons.Item, bool) {
	return s.oneOrPick(`get`, `Get`, `Take`, s.floorThings(), messaging.SightFull, lineFor(`get`))
}

// getLevel picks what to take and stays open for the next (7.1), with All.
func getLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	lf, ok := s.pickLevel(rest, s.floorThings(), messaging.SightFull, `Take`, lineFor(`get`))
	if !ok {
		return lf, false
	}
	lf.Stay = true
	lf.Items = append(lf.Items, buttons.Item{Key: `all`, Label: `All`, Aria: `Take everything here`, Line: `get all`})
	return lf, true
}

// corpseOf is the corpse ref ("corpse!<serial>") names in the room, nil when
// it is gone. It resolves the ref through Room.FindCorpseIndex, which reads
// the id form first (rooms.go:1736-1743, parseCorpseRef; a pruned corpse or
// serial 0 names none, corpseIndexBySerial at rooms.go:1820-1830), the same
// lookup the commands' lines resolve by (review M8). Anything that is not a
// corpse ref names nothing here, never a name match.
func (s *interactScan) corpseOf(ref string) *rooms.Corpse {
	if !strings.HasPrefix(ref, rooms.CorpseRefPrefix) {
		return nil
	}
	if i := s.room.FindCorpseIndex(ref, nil); i >= 0 {
		return &s.room.Corpses[i]
	}
	return nil
}

// corpseThings are the corpses the player makes out, at a shape too.
func (s *interactScan) corpseThings() []actions.VisibleThing {
	return s.things(actions.VisibleCorpse, messaging.SightShapes)
}

// creatureCorpse reports whether the deck treats c as a creature's corpse.
// At clear sight it is one when it has a MobId (D1). Below clear sight every
// corpse reads alike, since its name is hidden (Corpse.NameAt), so every one
// gets a creature corpse's rows: a row a player's corpse lacked would tell
// whose it is (decision B41, review M1). Typed `loot` takes from any corpse
// (loot.go has no player-corpse refusal) and typed `salvage` answers a
// player's corpse with its own refusal (salvage.go:153-157), so a press on
// one reveals no more than typing does.
func (s *interactScan) creatureCorpse(c *rooms.Corpse) bool {
	return c.MobId > 0 || s.seen.Sight != messaging.SightFull
}

// lootable is D1's rule: a creature corpse (creatureCorpse) the player may
// loot (canLootCorpse) holding gold or an item they may take now.
func (s *interactScan) lootable(c *rooms.Corpse) bool {
	if c == nil || !s.creatureCorpse(c) || !canLootCorpse(s.user, c) {
		return false
	}
	if c.Loot.Gold > 0 {
		return true
	}
	now := util.GetRoundCount()
	for _, it := range c.Loot.Items {
		if c.CanTakeItem(it.UUID.String(), s.user.UserId, now) {
			return true
		}
	}
	return false
}

// lootThings are the corpses Loot would take from.
func (s *interactScan) lootThings() []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range s.corpseThings() {
		if s.lootable(s.corpseOf(th.Ref)) {
			out = append(out, th)
		}
	}
	return out
}

// lootItem: one corpse loots at once, several pick (D1).
func lootItem(s *interactScan) (buttons.Item, bool) {
	return s.oneOrPick(`loot`, `Loot`, `Loot`, s.lootThings(), messaging.SightShapes, lineFor(`loot`))
}

// lootLevel picks which corpse to loot.
func lootLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.pickLevel(rest, s.lootThings(), messaging.SightShapes, `Loot`, lineFor(`loot`))
}

// corpseItem opens Assess and Salvage, picking the corpse first when there
// are several (D1). Its long press, the corpse trigger, arrives with plan 3g.
func corpseItem(s *interactScan) (buttons.Item, bool) {
	if len(s.corpseThings()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Corpse`, Opens: true, Sub: `corpse`}, true
}

// corpseLevel is one corpse's actions, or the pick of corpses.
func corpseLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	things := s.corpseThings()
	switch {
	case len(rest) == 0 && len(things) == 1:
		return s.corpseActions(things[0].Ref)
	case len(rest) == 0:
		lf := buttons.LevelFace{}
		for _, th := range things {
			l := s.label(th.Ref)
			lf.Items = append(lf.Items, buttons.Item{Key: th.Ref, Label: l, Aria: `The ` + l, Ref: th.Ref,
				Need: messaging.SightShapes, Opens: true, Sub: th.Ref})
		}
		return lf, true
	case len(rest) == 1:
		return s.corpseActions(rest[0])
	}
	return buttons.LevelFace{}, false
}

// corpseActions is Assess, dimmed once assessed (B20), and for a creature
// corpse (creatureCorpse, B41) outside a fight Salvage, dimmed while it holds
// loot (B20).
func (s *interactScan) corpseActions(ref string) (buttons.LevelFace, bool) {
	c := s.corpseOf(ref)
	if c == nil || !s.seen.Sees(ref, messaging.SightShapes) {
		return buttons.LevelFace{}, false
	}
	l := s.label(ref)
	lf := buttons.LevelFace{Items: []buttons.Item{{Key: `assess`, Label: `Assess`, Aria: `Assess the ` + l, Ref: ref,
		Need: messaging.SightShapes, Line: `assess ` + ref, Dim: c.WasAssessedBy(s.user.UserId)}}}
	if s.creatureCorpse(c) && !s.combat {
		lf.Items = append(lf.Items, buttons.Item{Key: `salvage`, Label: `Salvage`, Aria: `Salvage the ` + l, Ref: ref,
			Need: messaging.SightShapes, Line: `salvage ` + ref, Dim: c.Loot.Gold > 0 || len(c.Loot.Items) > 0})
	}
	return lf, true
}

// openContainers are the containers the player sees that no lock keeps shut
// (a locked one is Open's, Task 8).
func (s *interactScan) openContainers() []actions.VisibleThing {
	out := []actions.VisibleThing{}
	for _, th := range s.things(actions.VisibleContainer, messaging.SightFull) {
		if c, ok := s.room.Containers[th.Ref]; ok && !c.Lock.IsLocked() {
			out = append(out, th)
		}
	}
	return out
}

// containerItem is P13's row, named for the one container or "Containers".
func containerItem(s *interactScan) (buttons.Item, bool) {
	cs := s.openContainers()
	switch len(cs) {
	case 0:
		return buttons.Item{}, false
	case 1:
		name := cs[0].Ref
		return buttons.Item{Label: messaging.CapitalizeStart(name), Aria: `Look in or take from the ` + name,
			Ref: name, Need: messaging.SightFull, Opens: true, Sub: `container`}, true
	}
	return buttons.Item{Label: `Containers`, Opens: true, Sub: `container`}, true
}

// containerLevel is one container's Look in and contents, or the pick.
func containerLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	cs := s.openContainers()
	switch {
	case len(rest) == 0 && len(cs) == 1:
		return s.containerContents(cs[0].Ref)
	case len(rest) == 0:
		lf := buttons.LevelFace{}
		for _, th := range cs {
			// The same case as the one-container row (review M6), by the
			// game's own sentence capitalizer (messaging/normalize.go:190).
			lf.Items = append(lf.Items, buttons.Item{Key: th.Ref, Label: messaging.CapitalizeStart(th.Ref), Aria: `The ` + th.Ref, Ref: th.Ref,
				Need: messaging.SightFull, Opens: true, Sub: th.Ref})
		}
		return lf, true
	case len(rest) == 1:
		return s.containerContents(rest[0])
	}
	return buttons.LevelFace{}, false
}

// containerContents is Look in and one Take per item, staying open (P13).
// Each item is bound to the container (its Ref: seen, at clear sight) and to
// itself (Holds: still in that container, which no lock has shut), so a
// press after the item was taken, or the container closed, is refused as
// stale (review M9).
func (s *interactScan) containerContents(name string) (buttons.LevelFace, bool) {
	c, ok := s.room.Containers[name]
	if !ok || c.Lock.IsLocked() || !s.seen.Sees(name, messaging.SightFull) {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{Stay: true, Items: []buttons.Item{{Key: `look in`, Label: `Look in`, Aria: `Look in the ` + name,
		Ref: name, Need: messaging.SightFull, Line: `look in ` + name}}}
	for i := range c.Items {
		ref := c.Items[i].ShorthandId()
		itemName := c.Items[i].DisplayNameFor(s.user.UserId)
		lf.Items = append(lf.Items, buttons.Item{Key: ref, Label: itemName, Aria: `Take ` + itemName + ` from the ` + name,
			Ref: name, Need: messaging.SightFull, Holds: inContainer(name, ref), Line: `get ` + ref + ` from ` + name})
	}
	return lf, true
}

// inContainer is the press-time check for a container's content (B31): the
// container is still here, unlocked, and still holds the item ref names.
func inContainer(name, ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		c, ok := ctx.Room.Containers[name]
		if !ok || c.Lock.IsLocked() {
			return false
		}
		for i := range c.Items {
			if c.Items[i].ShorthandId() == ref {
				return true
			}
		}
		return false
	}
}
```

- [ ] **Step 4: Add the rows**

Edit `internal/usercommands/touch_interact.go`, old:

```go
	{key: `search`, combat: true, item: searchItem},
}
```

New:

```go
	{key: `search`, combat: true, item: searchItem},
	{key: `get`, combat: true, item: getItem, level: getLevel},
	{key: `loot`, combat: true, item: lootItem, level: lootLevel},
	{key: `corpse`, combat: true, item: corpseItem, level: corpseLevel},
	{key: `container`, item: containerItem, level: containerLevel},
}
```

- [ ] **Step 5: Run the package**

Run: `go test ./internal/usercommands/ -count=1`
Expected: `ok`.

- [ ] **Step 6: Sabotage**

(a) In `lootable` delete `!s.creatureCorpse(c) ||`. Run step 5: `TestInteract_LootAndCorpse` FAILS (`a player corpse seen clearly has no Loot`: the player corpse holds gold and has no owner, so `canLootCorpse` lets it through, `internal/rooms/corpse.go:148-153`). Restore.
(d) In `containerLevel`'s pick change `Label: messaging.CapitalizeStart(th.Ref)` to `Label: th.Ref`. Run: `TestInteract_Container` FAILS (`"Chest"` against `"chest"`). Restore and re-run: `ok`.
(b) In `getLevel` delete `lf.Stay = true`. Run: `TestInteract_GetTakesOneAtOnceOrPicksWithAll` FAILS. Restore.
(c) In `inContainer` change the final `return false` to `return true`. Run: `TestInteract_Container` FAILS (`taken since the build`). Restore.

- [ ] **Step 7: Guards, lint, commit**

```bash
git add internal/usercommands/touch_interact.go internal/usercommands/touch_interact_floor.go internal/usercommands/touch_interact_test.go
git commit -F - <<'EOF'
feat(usercommands): Interact's floor rows: Get, Loot, Corpse, Container (#779)

Get takes one item at once or picks in a stay level with All; Loot shows
for a creature corpse you may loot that holds something (D1); Corpse opens
Assess and Salvage (a player corpse and a fight: Assess only); a Container
row looks in and takes its contents (P13).

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 8: Interact: Open (P25), Give, Steal, Plant

**Files:**
- Create: `internal/usercommands/touch_interact_locks.go`
- Modify: `internal/usercommands/touch_interact.go` (`interactActions`)
- Modify: `internal/usercommands/touch_interact_test.go`
- Modify: `internal/usercommands/unlock.go` (39-45, 97-103; new `keyFor`), `lock.go` (43-49, 99-105), `picklock.go` (35-41; new `findLockpicks`), `internal/actions/defuse.go` (108-116; new `FindDisarmKit`)

- [ ] **Step 1: Write the failing tests**

Append to `internal/usercommands/touch_interact_test.go`:

```go
// P25, B14, B15: Open shows with a key, or Skullduggery 1 and lockpicks; a
// key held for one lock unlocks at once; a thief with lockpicks picks;
// Defuse needs rank 3 and a disarm kit and shows on any locked lock; each
// gate is the command's own (review M3); two-word names are quoted for
// unlock and picklock only.
func TestInteract_Open(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	orig, origItems := room.Containers, user.Character.Items
	t.Cleanup(func() { room.Containers, user.Character.Items = orig, origItems })
	user.Character.Items = nil
	room.Containers = map[string]rooms.Container{"iron chest": {Lock: gamelock.Lock{Difficulty: 5}}}
	require.NotContains(t, interactItems(t, user, room), "open", "no key, no Skullduggery: no Open (P25)")

	user.Character.SetKey("key-1-iron chest", "1")
	t.Cleanup(func() { user.Character.SetKey("key-1-iron chest", "") })
	it := interactItems(t, user, room)
	require.Equal(t, `unlock "iron chest"`, it["open"].Line, "one key, one lock: at once")

	user.Character.SetSkill(string(skills.Skullduggery), 3)
	t.Cleanup(func() { user.Character.SetSkill(string(skills.Skullduggery), 0) })
	require.Equal(t, `unlock "iron chest"`, interactItems(t, user, room)["open"].Line,
		"rank 3 with no lockpicks and no kit: picklock and defuse would refuse, so still only Unlock")

	picks := items.Item{ItemId: 90001, Spec: &items.ItemSpec{ItemId: 90001, Name: "lockpicks", Type: items.Lockpicks}}
	kit := items.Item{ItemId: 90002, Spec: &items.ItemSpec{ItemId: 90002, Name: "Basic Disarm Kit", Type: items.Object}}
	user.Character.Items = []items.Item{picks, kit}
	require.True(t, interactItems(t, user, room)["open"].Opens, "several actions: a level")
	acts := interactItems(t, user, room, "open")
	require.Equal(t, []string{"unlock", "picklock", "defuse"}, keysOf(t, user, room, "open"), "one lock: its actions at once")
	require.Equal(t, `unlock "iron chest"`, acts["unlock"].Line)
	require.Equal(t, `picklock "iron chest"`, acts["picklock"].Line)
	require.Equal(t, `defuse iron chest`, acts["defuse"].Line, "defuse reads the whole phrase")
	require.Equal(t, "iron chest", acts["unlock"].Ref)
	require.Equal(t, "Pick lock", acts["picklock"].Label, "the verb alone on the button (B5)")
	require.Equal(t, "Pick the lock on the iron chest", acts["picklock"].Aria)

	// Two locks: the lock first, then its actions (the Corpse pattern, B5).
	room.Containers["strongbox"] = rooms.Container{Lock: gamelock.Lock{Difficulty: 5}}
	require.Equal(t, []string{"iron chest", "strongbox"}, keysOf(t, user, room, "open"))
	pick := interactItems(t, user, room, "open")
	require.Equal(t, "Iron chest", pick["iron chest"].Label)
	require.True(t, pick["strongbox"].Opens)
	box := interactItems(t, user, room, "open", "strongbox")
	require.Equal(t, `picklock strongbox`, box["picklock"].Line)
	require.NotContains(t, box, "unlock", "the key is the iron chest's")
}

// 7.1: Give picks an item, then whom, each labelled by name with the full
// sentence in aria (B21); never in a fight.
func TestInteract_Give(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	sword := items.New(10001)
	user.Character.StoreItem(sword)
	t.Cleanup(func() { user.Character.RemoveItem(sword) })
	require.True(t, interactItems(t, user, room)["give"].Opens)
	what := interactItems(t, user, room, "give")
	require.True(t, what[sword.ShorthandId()].Opens)
	whom := interactItems(t, user, room, "give", sword.ShorthandId())
	require.Equal(t, "give "+sword.ShorthandId()+" #100", whom["#100"].Line)
	require.Equal(t, "give "+sword.ShorthandId()+" @2", whom["@2"].Line)
	require.Contains(t, whom["#100"].Aria, "Give ")
	require.Contains(t, whom["#100"].Aria, " to Skeleton")
	require.Equal(t, "Skeleton", whom["#100"].Label, "the person's name on the button (B21)")
	ctx := interactCtx(user, room)
	require.True(t, whom["#100"].Holds(ctx), "the item is still carried")
	user.Character.RemoveItem(sword)
	require.False(t, whom["#100"].Holds(ctx), "gone from the pack: the press is stale (M9)")
	user.Character.StoreItem(sword)
	fight(t, user)
	require.NotContains(t, interactItems(t, user, room), "give")
}

// 7.1: Steal and Plant need Skullduggery 1; Steal picks a creature, Plant a
// creature then an item.
func TestInteract_StealAndPlant(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	sword := items.New(10001)
	user.Character.StoreItem(sword)
	t.Cleanup(func() { user.Character.RemoveItem(sword) })
	require.NotContains(t, interactItems(t, user, room), "steal")
	user.Character.SetSkill(string(skills.Skullduggery), 1)
	t.Cleanup(func() { user.Character.SetSkill(string(skills.Skullduggery), 0) })
	require.Equal(t, "steal #100", interactItems(t, user, room, "steal")["#100"].Line)
	require.True(t, interactItems(t, user, room, "plant")["#100"].Opens)
	require.Equal(t, "plant "+sword.ShorthandId()+" #100", interactItems(t, user, room, "plant", "#100")[sword.ShorthandId()].Line)
}
```

(Add `skills` to the imports. Check first: `Character.StoreItem` and `RemoveItem` names with `grep -n "func (c \*Character) \(StoreItem\|RemoveItem\)" internal/characters/*.go`; `SetKey(name, "")` must clear the key, check `grep -n "func (c \*Character) SetKey" -A8 internal/characters/*.go` and use a delete if it does not.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/usercommands/ -run 'TestInteract_(Open|Give|StealAndPlant)' -count=1`
Expected: FAIL: no `open`, `give`, `steal` or `plant` keys.

- [ ] **Step 3: Create `internal/usercommands/touch_interact_locks.go`**

```go
package usercommands

import (
	"fmt"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Interact's lock and hand rows (spec 7.1, P25): Open, Give, Steal, Plant.

// lockTarget is one lock the player can see: a visible container's or a
// known exit's.
type lockTarget struct {
	name   string // what unlock, lock, picklock and defuse read
	ref    string // the container's name, bound at press; "" for an exit
	lock   gamelock.Lock
	lockId string // the key's id, "<roomId>-<name>", as unlock builds it
}

// lockTargets lists every lock the player can see.
func (s *interactScan) lockTargets() []lockTarget {
	out := []lockTarget{}
	for _, th := range s.things(actions.VisibleContainer, messaging.SightFull) {
		if c := s.room.Containers[th.Ref]; c.HasLock() {
			out = append(out, lockTarget{name: th.Ref, ref: th.Ref, lock: c.Lock, lockId: fmt.Sprintf(`%d-%s`, s.room.RoomId, th.Ref)})
		}
	}
	for _, ke := range rooms.KnownExitsAt(s.room, s.user.Character, s.seen.Sight).Exits {
		if ke.Exit.HasLock() {
			out = append(out, lockTarget{name: ke.Name, lock: ke.Exit.Lock, lockId: fmt.Sprintf(`%d-%s`, s.room.RoomId, ke.Name)})
		}
	}
	return out
}

// holdsKey is unlock's and lock's own key test (keyFor, review I7): a key
// on the key ring, or one in the backpack.
func holdsKey(user *users.UserRecord, t lockTarget) bool {
	onRing, _, inBackpack := keyFor(user.Character, t.lockId, t.lock)
	return onRing || inBackpack
}

// quoteName readies a name for a command that reads one word
// (util.SplitButRespectQuotes): a name holding a space goes in double quotes
// (plan 3a-2 decision B15).
func quoteName(name string) string {
	if strings.ContainsAny(name, " \t") {
		return `"` + name + `"`
	}
	return name
}

// lockActions are one lock's items (B14): Unlock with a key, Pick lock with
// Skullduggery 1 and lockpicks (findLockpicks, picklock's own check), Lock
// an unlocked one with a key, Defuse with actions.DefuseMinRank and a disarm
// kit (actions.FindDisarmKit, defuse's own check) on any locked one (review
// M3). Each is labelled by its verb alone and names the lock in its aria:
// the lock is chosen first, as a corpse is (B5), so a verb never eats the
// lock's name in a six-character cell. Defuse on an untrapped lock answers
// "You don't detect any traps on that." as typing does
// (actions/defuse.go:205-207, 226-228), so the button tells nothing typing
// does not.
func (s *interactScan) lockActions(t lockTarget) []buttons.Item {
	rank := s.user.Character.GetSkillLevel(skills.Skullduggery)
	_, picks := findLockpicks(s.user.Character)
	_, kit := actions.FindDisarmKit(s.user.Character)
	key, locked, q := holdsKey(s.user, t), t.lock.IsLocked(), quoteName(t.name)
	out := []buttons.Item{}
	add := func(verb, label, aria, line string) {
		out = append(out, buttons.Item{Key: verb, Label: label, Aria: aria, Ref: t.ref,
			Need: messaging.SightFull, Line: line})
	}
	if locked && key {
		add(`unlock`, `Unlock`, `Unlock the `+t.name, `unlock `+q)
	}
	if locked && rank >= 1 && picks {
		add(`picklock`, `Pick lock`, `Pick the lock on the `+t.name, `picklock `+q)
	}
	if !locked && key {
		add(`lock`, `Lock`, `Lock the `+t.name, `lock `+q)
	}
	if locked && rank >= actions.DefuseMinRank && kit {
		add(`defuse`, `Defuse`, `Look for a trap on the `+t.name+` and disarm it`, `defuse `+t.name)
	}
	return out
}

// actionableLocks are the locks the player can do something with.
func (s *interactScan) actionableLocks() []lockTarget {
	out := []lockTarget{}
	for _, t := range s.lockTargets() {
		if len(s.lockActions(t)) > 0 {
			out = append(out, t)
		}
	}
	return out
}

// openItem acts at once only for a single Unlock on the one lock; any other
// mix opens the level, because a pick can spring a trap (B14).
func openItem(s *interactScan) (buttons.Item, bool) {
	locks := s.actionableLocks()
	if len(locks) == 0 {
		return buttons.Item{}, false
	}
	if len(locks) == 1 {
		if acts := s.lockActions(locks[0]); len(acts) == 1 && acts[0].Key == `unlock` {
			it := acts[0]
			it.Label = `Open`
			return it, true
		}
	}
	return buttons.Item{Label: `Open`, Opens: true, Sub: `open`}, true
}

// openLevel is the one lock's actions, or the pick of locks, each opening
// its actions (the Corpse pattern: object first, then the verbs; B5).
func openLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	locks := s.actionableLocks()
	switch {
	case len(rest) == 0 && len(locks) == 1:
		return buttons.LevelFace{Items: s.lockActions(locks[0])}, true
	case len(rest) == 0 && len(locks) > 1:
		lf := buttons.LevelFace{}
		for _, t := range locks {
			lf.Items = append(lf.Items, buttons.Item{Key: t.name, Label: messaging.CapitalizeStart(t.name), Aria: `The ` + t.name,
				Ref: t.ref, Need: messaging.SightFull, Opens: true, Sub: t.name})
		}
		return lf, true
	case len(rest) == 1:
		for _, t := range locks {
			if t.name == rest[0] {
				return buttons.LevelFace{Items: s.lockActions(t)}, true
			}
		}
	}
	return buttons.LevelFace{}, false
}

// carriedItem is one backpack item and its id form.
type carriedItem struct{ ref, name string }

// carried lists the backpack (Character.Items), the only place give, plant,
// sell, appraise and offer search.
func (s *interactScan) carried() []carriedItem {
	out := []carriedItem{}
	for i := range s.user.Character.Items {
		it := &s.user.Character.Items[i]
		out = append(out, carriedItem{ref: it.ShorthandId(), name: it.DisplayNameFor(s.user.UserId)})
	}
	return out
}

// carriedNamed is the carried item ref names, ok false when it is gone.
func (s *interactScan) carriedNamed(ref string) (carriedItem, bool) {
	for _, c := range s.carried() {
		if c.ref == ref {
			return c, true
		}
	}
	return carriedItem{}, false
}

// carries is the press-time check for a carried item (B31): the item ref
// names is still in the presser's backpack. Give, Plant, Sell, Appraise and
// Offer bind their item buttons to it, so a press after the item left the
// pack is refused as stale.
func carries(ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		for i := range ctx.User.Character.Items {
			if ctx.User.Character.Items[i].ShorthandId() == ref {
				return true
			}
		}
		return false
	}
}

// recipients are the creatures and players the player can name.
func (s *interactScan) recipients() []actions.VisibleThing {
	return append(s.things(actions.VisibleCreature, messaging.SightFull), s.things(actions.VisiblePlayer, messaging.SightFull)...)
}

// giveItem opens the item pick when there is something to give and someone
// to give it to.
func giveItem(s *interactScan) (buttons.Item, bool) {
	if len(s.carried()) == 0 || len(s.recipients()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Give`, Opens: true, Sub: `give`}, true
}

// giveLevel is the item pick, then for one item the people, each press
// labelled by the person's name, the item's name on Back (buttons builds
// Back from the item's label), "Give <item> to <name>" in aria (B21).
func giveLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	switch len(rest) {
	case 0:
		lf := buttons.LevelFace{}
		for _, c := range s.carried() {
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: c.name, Aria: `Give ` + c.name, Holds: carries(c.ref),
				Opens: true, Sub: c.ref})
		}
		return lf, true
	case 1:
		c, ok := s.carriedNamed(rest[0])
		if !ok {
			return buttons.LevelFace{}, false
		}
		lf := buttons.LevelFace{}
		for _, th := range s.recipients() {
			l := s.label(th.Ref)
			lf.Items = append(lf.Items, buttons.Item{Key: th.Ref, Label: l, Aria: `Give ` + c.name + ` to ` + l, Ref: th.Ref,
				Need: messaging.SightFull, Holds: carries(c.ref), Line: `give ` + c.ref + ` ` + th.Ref})
		}
		return lf, true
	}
	return buttons.LevelFace{}, false
}

// thief reports Skullduggery 1, which steal and plant need (F46).
func (s *interactScan) thief() bool {
	return s.user.Character.GetSkillLevel(skills.Skullduggery) >= 1
}

// marks are the creatures a thief can name.
func (s *interactScan) marks() []actions.VisibleThing {
	return s.things(actions.VisibleCreature, messaging.SightFull)
}

// stealItem always picks a target: a theft never runs from one tap.
func stealItem(s *interactScan) (buttons.Item, bool) {
	if !s.thief() || len(s.marks()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Steal`, Opens: true, Sub: `steal`}, true
}

// stealLevel picks whom to steal from.
func stealLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.pickLevel(rest, s.marks(), messaging.SightFull, `Steal from`, lineFor(`steal`))
}

// plantItem picks a target, then the item (7.1).
func plantItem(s *interactScan) (buttons.Item, bool) {
	if !s.thief() || len(s.marks()) == 0 || len(s.carried()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Plant`, Opens: true, Sub: `plant`}, true
}

// plantLevel is the target pick, then for one target the items.
func plantLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	switch len(rest) {
	case 0:
		lf := buttons.LevelFace{}
		for _, th := range s.marks() {
			l := s.label(th.Ref)
			lf.Items = append(lf.Items, buttons.Item{Key: th.Ref, Label: l, Aria: `Plant something on ` + l, Ref: th.Ref,
				Need: messaging.SightFull, Opens: true, Sub: th.Ref})
		}
		return lf, true
	case 1:
		target := rest[0]
		if !s.seen.Sees(target, messaging.SightFull) {
			return buttons.LevelFace{}, false
		}
		l := s.label(target)
		lf := buttons.LevelFace{}
		for _, c := range s.carried() {
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: c.name, Aria: `Plant ` + c.name + ` on ` + l, Ref: target,
				Need: messaging.SightFull, Holds: carries(c.ref), Line: `plant ` + c.ref + ` ` + target})
		}
		return lf, true
	}
	return buttons.LevelFace{}, false
}
```

- [ ] **Step 4: One key test, one lockpick test, one kit test (reviews I7, M3)**

The provider reads the commands' own checks, so each is stated once and called by the command and the button.

(a) Keys. Append to `internal/usercommands/unlock.go`:

```go
// keyFor is the one key test unlock and lock make (and the touch deck's
// Open reads): onRing when the key ring holds lockId's key; otherwise the
// first key for it in the backpack, inBackpack true.
func keyFor(c *characters.Character, lockId string, lock gamelock.Lock) (onRing bool, backpackKey items.Item, inBackpack bool) {
	if onRing, _ = c.HasKey(lockId, lock); onRing {
		return true, items.Item{}, false
	}
	backpackKey, inBackpack = c.FindKeyInBackpack(lockId)
	return false, backpackKey, inBackpack
}
```

At each of the four sites (`unlock.go:39-45` with `container.Lock`, `unlock.go:97-103` with `exitInfo.Lock`, `lock.go:43-49` with `container.Lock`, `lock.go:99-105` with `exitInfo.Lock`), old (shown for the first):

```go
		hasKey, _ := user.Character.HasKey(lockId, container.Lock)

		var backpackKeyItm items.Item = items.Item{}
		var hasBackpackKey bool = false
		if !hasKey {
			backpackKeyItm, hasBackpackKey = user.Character.FindKeyInBackpack(lockId)
		}
```

New:

```go
		hasKey, backpackKeyItm, hasBackpackKey := keyFor(user.Character, lockId, container.Lock)
```

(Use the site's own lock expression. `unlock.go` imports `items` (line 9) but not `characters` or `gamelock`: add both; `go build ./internal/usercommands/` names anything missed, including an `items` import that `lock.go` no longer needs.)

(b) Lockpicks. In `internal/usercommands/picklock.go` replace the loop at 35-41 (old):

```go
	lockpickItm := items.Item{}
	for _, itm := range user.Character.GetAllBackpackItems() {
		if itm.GetSpec().Type == items.Lockpicks {
			lockpickItm = itm
			break
		}
	}
```

New:

```go
	lockpickItm, _ := findLockpicks(user.Character)
```

and append:

```go
// findLockpicks is picklock's lockpick test (and the touch deck's Pick
// lock gate): the first backpack item of type lockpicks.
func findLockpicks(c *characters.Character) (items.Item, bool) {
	for _, itm := range c.GetAllBackpackItems() {
		if itm.GetSpec().Type == items.Lockpicks {
			return itm, true
		}
	}
	return items.Item{}, false
}
```

(The `lockpickItm.ItemId < 1` check at 42 stays: a zero item is "none".)

(c) The disarm kit. In `internal/actions/defuse.go` replace the kit loop at 108-116 (old):

```go
	for _, itm := range char.GetAllBackpackItems() {
		spec := itm.GetSpec()
		if strings.Contains(strings.ToLower(spec.Name), "disarm kit") {
			kitBonus = itm.StatMod("defuse_bonus")
			char.UseItem(itm)
			kitFound = true
			break
		}
	}
```

New:

```go
	if itm, ok := FindDisarmKit(char); ok {
		kitBonus = itm.StatMod("defuse_bonus")
		char.UseItem(itm)
		kitFound = true
	}
```

and add after `DefuseMinRank` (Task 5):

```go
// FindDisarmKit is defuse's kit test (and the touch deck's Defuse gate):
// the first backpack item whose name holds "disarm kit".
func FindDisarmKit(char *characters.Character) (items.Item, bool) {
	for _, itm := range char.GetAllBackpackItems() {
		if strings.Contains(strings.ToLower(itm.GetSpec().Name), "disarm kit") {
			return itm, true
		}
	}
	return items.Item{}, false
}
```

(`defuse.go` imports `characters` (line 7) but not `items`: add `"github.com/GoMudEngine/GoMud/internal/items"`.) The command tests (`grep -ln "Picklock\|Defuse(\|Unlock(\|Lock(" internal/usercommands/*_test.go internal/actions/*_test.go`) hold the unchanged behaviour.

- [ ] **Step 5: Add the rows**

Edit `internal/usercommands/touch_interact.go`, old:

```go
	{key: `container`, item: containerItem, level: containerLevel},
}
```

New:

```go
	{key: `container`, item: containerItem, level: containerLevel},
	{key: `open`, item: openItem, level: openLevel},
	{key: `give`, item: giveItem, level: giveLevel},
	{key: `steal`, item: stealItem, level: stealLevel},
	{key: `plant`, item: plantItem, level: plantLevel},
}
```

- [ ] **Step 6: Run the packages**

Run: `go test ./internal/usercommands/ ./internal/actions/ -count=1`
Expected: `ok` twice (the unlock, lock, picklock and defuse tests unchanged).

- [ ] **Step 7: Sabotage**

(a) Make `quoteName` return `name` unchanged. Run step 6: `TestInteract_Open` FAILS on `unlock "iron chest"`. Restore.
(b) In `stealItem` delete `!s.thief() ||`. Run: `TestInteract_StealAndPlant` FAILS. Restore.
(c) In `lockActions` delete `&& picks` and `&& kit`. Run: `TestInteract_Open` FAILS (`rank 3 with no lockpicks and no kit`). Restore.
(d) In `carries` change the final `return false` to `return true`. Run: `TestInteract_Give` FAILS (`gone from the pack`). Restore.
(e) In `openLevel` change `case len(rest) == 0 && len(locks) == 1:` to `case len(rest) == 0 && len(locks) >= 1:`. Run: `TestInteract_Open` FAILS on the two-lock keys (the first lock's actions show in place of the pick). Restore and re-run: `ok`.

- [ ] **Step 8: Guards, lint, commit**

```bash
git add internal/usercommands/touch_interact.go internal/usercommands/touch_interact_locks.go internal/usercommands/touch_interact_test.go internal/usercommands/unlock.go internal/usercommands/lock.go internal/usercommands/picklock.go internal/actions/defuse.go
git commit -F - <<'EOF'
feat(usercommands): Interact's Open, Give, Steal and Plant (#779 P25)

Open picks the lock first (with two or more), then lists Unlock, Pick
lock, Lock and Defuse for it (a key, or Skullduggery 1 and lockpicks;
Defuse at rank 3 with a disarm kit on every locked lock); a single Unlock
runs at once. keyFor, findLockpicks and
actions.FindDisarmKit are the commands' own checks, now stated once and
read by the button. Give picks an item then whom; Steal and Plant need
Skullduggery 1 and always pick; item buttons hold only while the item is
still carried.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 9: Content: Sly Tam's cellar, Old Mabbot's reach, and the one-merchant guard (owner ruling R23)

No room holds two merchants (R23). The world has exactly one such room today: `_datafiles/world/dogmud/rooms/north_road_north/5378.yaml` (The Lake & Ladle, Common Room) spawns 9171 Goodwife Pemberton (`mobs/north_road_north/9171-goodwife_pemberton.yaml`, innkeeper goods) and 9172 Sly Tam (`mobs/north_road_north/9172-sly_tam.yaml`, a fence; fences are shopkeepers by design, his `shop:` comment says so). Measured 2026-11-28 by a scratch scan of every room's `spawninfo` against every mob template's `character.shop`: 647 mob templates, 109 with a shop, 1355 room files, one room with two (5378). This task gives Tam a cellar of his own under the common room, moves his spawn there, and adds the guard that keeps every merchant in a room of their own. He stays a fence (his `shop:` is untouched).

**R23 at run time: wandering merchants (blind review round 2, controller ruling).** A spawn list is not the whole story: a merchant who wanders can walk into another merchant's room. How wandering works, read 2026-11-28: a mob wanders only when its effective `MaxWander` is not 0 (`internal/mobcommands/wander.go:112-115`; a spawn entry's `maxwander` overrides the template's when set, `internal/rooms/rooms.go:1231-1233`, so a spawn cannot set 0); each step counts (`wander.go:147`) and a mob away from home goes home once `WanderCount > MaxWander` (`wander.go:100-109`, and the idle hook's same test at `internal/hooks/MobIdle_HandleIdleMobs.go:314`), so it can stand up to `MaxWander + 1` exits from home; it never leaves its zone (`wander.go:118, 133`); it skips a locked exit (`rooms.go:1650`) and an unfound secret one (`rooms.go:1632-1635`). A shopkeeper wanders even with no `wander` idle command: the `noncombat_shopkeeper` archetype runs `try_goal_planner` first (`_datafiles/world/dogmud/behaviors/archetypes/noncombat_shopkeeper.yaml`), its default `wealth-gold` goal targets 1000 gold, and that planner answers "wander" whenever the mob has nothing to sell (`internal/planners/wealth_gold.go:69-70`). No room flag or zone setting stops a mob entering a room (`grep -rn -i "nowander\|no_wander\|NoMob" internal --include=*.go` prints 7 lines, all test identifiers in `_test.go` files; add `| grep -v _test.go` and it prints nothing), so the least change is the mob's own `maxwander`. A scratch scan of every merchant spawn (template `maxwander`, the spawn's override, a breadth-first walk over the zone's exits to `MaxWander + 1`) found exactly **one** wandering merchant on shift in the world: **9174 Old Mabbot** (`mobs/north_road_north/9174-old_mabbot.yaml`, `maxwander: 4`, archetype `noncombat_shopkeeper`, 60 gold, spawns in 5373), who reaches 5378 in four exits (5373 north 5374 north 5375 north 5377 east 5378) and, once Tam moves, 6470 in five. Every other merchant template ships `maxwander: 0` and no spawn overrides one (647 templates, 109 merchants, 1307 rooms read; the 48 other files under `rooms/` are `zone-config.yaml`). This task lowers Mabbot to `maxwander: 2` (three exits: as far as 5377, "The Lake & Ladle" outside, one exit short of the common room) and extends the guard to walk every wandering merchant's reach (decision B42), reusing the package's `wanderReach` (F92). Two limits of that guard, both in B42: it walks only `Room.Exits`, while the game's wanderer picks through `GetRandomKnownExit` and `randomExit` over `permanentExits()`, which add active mutator exits (`internal/mobcommands/wander.go:39-48`, `internal/rooms/rooms.go:1632-1646`, `internal/rooms/known_exits.go:158-176`); and six scheduled merchants visit another merchant's spawn room at lunch (9322 in 5602, 9333 in 5605, 9301, 9303 and 9306 in 5516, 85 in 423; the controller's scan, not re-run), which does not break R23, because `FindMerchant` leaves an off-shift keeper out (`internal/rooms/rooms.go:1991`) and `MerchantHere` uses it (`internal/actions/shop_sight.go:37`). Old Mabbot is the one merchant on shift who can wander into another's room.

**Placement (verified 2026-11-28; re-run each check before writing):**

| Check | Result |
|---|---|
| Room id | `python tools/id_inventory.py --type rooms`: `north_road_north` is 5372-5389 with "next-in-zone 5390", but 5390-5401 is `the_empty_reach`; the global next free is **6470** (`global next free (>= max+1): 6470`). `grep -rn "roomid: 6470$" _datafiles/world/dogmud/rooms` prints nothing. Use 6470 unless the re-run shows it taken |
| Direction | **down** from 5378, **up** back (reciprocal). 5378's only exit is west to 5377. North is out: 5380 (`rooms/north_road_north/5380.yaml`, flat `x: -7`, `y: -7`) holds the cell north of 5378 (flat `x: -7`, `y: -6`; north is y-1, as 5377 to 5379 shows, flat y -6 to -7), with no exit between them. The skill's rule for cellars is down into negative z under the room above, sharing its x/y; no room in `north_road_north` has an up or down exit or a `z:` key (`grep -ln "^  up:\|^  down:\|^z:" rooms/north_road_north/*.yaml` prints nothing) |
| Flat coordinates (what the loader and the mapper read) | 5378 is `x: -7`, `y: -6`, no `z:` (0). The cellar is `x: -7`, `y: -6`, `z: -1`. **How a room is placed (corrected after blind review round 2):** `mapper.Start` places each room at its authored flat `X/Y/Z` (and `Plane`) when the zone's authored layout is clean, and falls back to the exit-delta crawl only when it is not (`internal/mapper/mapper.go:310-340`, `authoredLayoutClean` then `placeByAuthoredCoords`, else `startByCrawl`); the consistency check then compares cells across zones in the one shared frame, keyed by plane and flat x/y/z (`internal/mapper/mapper.consistency.go:186-215`). So the authored flat coordinates are what must be free world-wide, and a down exit with `z: -1` keeps the crawl fallback in agreement. A scratch scan of every room's flat `x`/`y`/`z` (1307 rooms read) found no room at (-7, -6, -1) and only 5378 at (-7, -6, 0), which shows the scan could find a holder; no room in this zone sets `plane:` |
| World-plane `coord:` (what `tools/coord_inventory.py` reads) | 5378 is `x: -17, y: 11, z: 0`. The cellar is `x: -17, y: 11, z: -1`. `python tools/coord_inventory.py --check-region -17 -17 11 11 -1 -1` prints `EMPTY: no existing rooms occupy this region. Clean to reserve/build.` (its exit code is 2 even so, because the scan also reports 5 collisions that exist on master: two in The Foldweave, Ferries/6423 with Thornwall City/460, Ferries/6424 with Ironwind Steppe/3003, Pothole Coulee 5208 with 6460; read the region line, not the exit code). The same check at z 0 names only 5378 |
| Cartesian zone? | Yes: `North Road North` is not in `nonCartesianAllowed` (`internal/guards/non_cartesian_zones_test.go:22-29`), so the boot map check covers it |
| Map check at boot | `GamePlay.MapConsistencyEnforce: panic` already ships (`_datafiles/config.yaml:358`); Step 6 sets it again in the gitignored override so the boot is certain to enforce it |
| Shop save | Shop saves are keyed by room (`internal/shops/persistence.go:43-46`, `9172-room5378.yaml`), and `GetShopInventory` takes `RoomId` from the key (`persistence.go:68-70`). Moving the spawn starts Tam's shop fresh at `9172-room6470.yaml`, as every shop starts fresh at a deploy (the owner wipes shop saves each deploy). Decision B34; no deploy note |

**Files:**
- Create: `_datafiles/world/dogmud/rooms/north_road_north/6470.yaml`
- Modify: `_datafiles/world/dogmud/rooms/north_road_north/5378.yaml` (add `down`, a stair sentence and a `stair` noun; drop the 9172 spawn)
- Modify: `_datafiles/world/dogmud/mobs/north_road_north/9172-sly_tam.yaml` (one description line, the stool emote)
- Modify: `_datafiles/world/dogmud/mobs/north_road_north/9174-old_mabbot.yaml` (`maxwander: 4` to `2`)
- Modify: `internal/guards/testdata/lighting_daycycle.golden`, `internal/guards/testdata/lighting_parity.golden` (re-recorded: room 6470 added)
- Create: `internal/guards/one_merchant_a_room_guard_test.go`

Brief the subagent on `.claude/skills/dogmud-authoring-content/SKILL.md` (read it whole first, "Room and zone conventions" above all; one correction to it, read from source 2026-11-28: the mapper places rooms by their authored flat `x:`, `y:`, `z:` when a zone's layout is clean and crawls exit deltas only as the fallback, `internal/mapper/mapper.go:310-340`, and the consistency check compares cells across zones, `mapper.consistency.go:186-215`, so the flat coordinates must be free world-wide and the exits must agree with them; the loader reads only flat top-level `x:`, `y:`, `z:` and ignores a nested `coord:` block; exits are reciprocal; filenames match `name:`; no unquoted colon-space in `nouns:` continuation lines; noun keys space-separated and matching the highlighted words, plural `s` inside the tag) and `.claude/skills/dogmud-player-copy/SKILL.md` (hard wrap at 80, no raw numbers, ESL-clear, no dashes). Edit YAML with the Edit and Write tools only.

- [ ] **Step 1: Write the failing guard**

Create `internal/guards/one_merchant_a_room_guard_test.go`:

```go
package guards

import (
	"fmt"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// twoMerchantRooms names every room whose spawn list holds two or more
// entries for mobs that run a shop (two templates, or one template twice).
func twoMerchantRooms(list []*rooms.Room, templates map[int]*mobs.Mob) []string {
	out := []string{}
	for _, r := range list {
		names := []string{}
		for _, si := range r.SpawnInfo {
			if tmpl, ok := templates[si.MobId]; ok && tmpl.HasShop() {
				names = append(names, fmt.Sprintf("%d %s", si.MobId, tmpl.Character.Name))
			}
		}
		if len(names) >= 2 {
			out = append(out, fmt.Sprintf("room %d spawns %d merchants %v", r.RoomId, len(names), names))
		}
	}
	return out
}

// wanderingMerchantClashes names every merchant spawn whose wandering can
// reach a room where another merchant spawns (owner ruling R23 at run time,
// plan 3a-2 decision B42). The walk is the package's existing wanderReach
// (shop_night_trade_guard_test.go:408, F92; the night-trade, coulee and quest
// giver guards call it): breadth first to MaxWander + 1 exits, -1 meaning the
// whole zone, the home zone only, every exit including locked and secret
// ones, so it errs wide. It reads rooms.LoadRoom, so a caller in a can-fail
// test seeds the rooms first (see the _CanFail test). A spawn entry's
// maxwander overrides its template's when non-zero
// (internal/rooms/rooms.go:1231-1233; the night-trade guard applies the same
// rule inline, shop_night_trade_guard_test.go:160-162).
func wanderingMerchantClashes(t *testing.T, list []*rooms.Room, templates map[int]*mobs.Mob) []string {
	t.Helper()
	merchantsAt := map[int][]string{}
	for _, r := range list {
		for _, si := range r.SpawnInfo {
			if tmpl, ok := templates[si.MobId]; ok && tmpl.HasShop() {
				merchantsAt[r.RoomId] = append(merchantsAt[r.RoomId], fmt.Sprintf("%d %s", si.MobId, tmpl.Character.Name))
			}
		}
	}
	out := []string{}
	for _, home := range list {
		for _, si := range home.SpawnInfo {
			tmpl, ok := templates[si.MobId]
			if !ok || !tmpl.HasShop() {
				continue
			}
			maxWander := tmpl.MaxWander
			if si.MaxWander != 0 {
				maxWander = si.MaxWander
			}
			if maxWander == 0 {
				continue
			}
			// wanderReach lists the rooms other than home, never home itself.
			for _, r := range wanderReach(t, home, maxWander) {
				if len(merchantsAt[r.RoomId]) == 0 {
					continue
				}
				out = append(out, fmt.Sprintf("%d %s (room %d, maxwander %d) can wander to room %d, where %v spawn",
					si.MobId, tmpl.Character.Name, home.RoomId, maxWander, r.RoomId, merchantsAt[r.RoomId]))
			}
		}
	}
	return out
}

// merchantWorld loads the real world for the R23 guards: every room and
// every mob template, read from disk as the shop night-trade guard reads
// them, each count checked so an empty load cannot pass.
func merchantWorld(t *testing.T) ([]*rooms.Room, map[int]*mobs.Mob) {
	t.Helper()
	loadWorldRooms(t)
	dataPath := configs.GetFilePathsConfig().DataFiles.String() + `/mobs`
	templates, err := fileloader.LoadAllFlatFiles[int, *mobs.Mob](dataPath)
	if err != nil {
		t.Fatalf("loading mob templates from %s: %v", dataPath, err)
	}
	shops := 0
	for _, m := range templates {
		if m.HasShop() {
			shops++
		}
	}
	if shops < 90 {
		t.Fatalf("only %d mob templates run a shop: the probe is not seeing the merchants", shops)
	}
	ids := rooms.GetAllRoomIds()
	if len(ids) < 1000 {
		t.Fatalf("loaded only %d rooms: the walk is not seeing the world", len(ids))
	}
	list := make([]*rooms.Room, 0, len(ids))
	for _, id := range ids {
		r := rooms.LoadRoom(id)
		if r == nil {
			t.Fatalf("room %d failed to load", id)
		}
		list = append(list, r)
	}
	return list, templates
}

// TestNoRoomSpawnsTwoMerchants holds owner ruling R23 (2026-11-28): no room
// holds two merchants. The touch deck's Shop acts on the room's one merchant
// as typing does (touch arc plan 3a-2), so content keeps each merchant in a
// room of their own rather than the game growing per-merchant shop grammar.
func TestNoRoomSpawnsTwoMerchants(t *testing.T) {
	list, templates := merchantWorld(t)
	for _, p := range twoMerchantRooms(list, templates) {
		t.Errorf("%s: give each merchant a room of their own (owner ruling R23, 2026-11-28)", p)
	}
}

// TestNoMerchantWandersIntoAnotherMerchantsRoom holds R23 at run time: a
// merchant who wanders never reaches a room where another merchant spawns.
// The fix is the wanderer's maxwander (plan 3a-2 decision B42).
func TestNoMerchantWandersIntoAnotherMerchantsRoom(t *testing.T) {
	list, templates := merchantWorld(t)
	for _, p := range wanderingMerchantClashes(t, list, templates) {
		t.Errorf("%s: lower the wanderer's maxwander so no other merchant's room is in reach (owner ruling R23)", p)
	}
}

// shopMob is a mob template that runs a shop, for the can-fail tests.
func shopMob(id int, name string) *mobs.Mob {
	m := &mobs.Mob{MobId: mobs.MobId(id)}
	m.Character.Name = name
	m.Character.Shop = characters.Shop{{ItemId: 1}}
	return m
}

// The wander check can fail: maxwander 1 reaches two exits (the +1 is the
// game's own count), a spawn's override counts, 0 never wanders, and a
// wanderer keeps to its zone. wanderReach reads rooms.LoadRoom, so the three
// rooms are seeded into the room manager first, as
// screen_trailing_blank_test.go:33 seeds one (SeedRoomsForTest returns the
// cleanup; internal/rooms/test_helpers.go:29-54; a nil zone map is fine, as in
// internal/acquire/acquire_or_drop_test.go:21).
func TestNoMerchantWandersIntoAnotherMerchantsRoom_CanFail(t *testing.T) {
	ana, bo := shopMob(1, "Ana"), shopMob(2, "Bo")
	templates := map[int]*mobs.Mob{1: ana, 2: bo}
	r1 := &rooms.Room{RoomId: 1, Zone: "Z", SpawnInfo: []rooms.SpawnInfo{{MobId: 1}}, Exits: map[string]exit.RoomExit{"east": {RoomId: 2}}}
	r2 := &rooms.Room{RoomId: 2, Zone: "Z", Exits: map[string]exit.RoomExit{"west": {RoomId: 1}, "east": {RoomId: 3}}}
	r3 := &rooms.Room{RoomId: 3, Zone: "Z", SpawnInfo: []rooms.SpawnInfo{{MobId: 2}}, Exits: map[string]exit.RoomExit{"west": {RoomId: 2}}}
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{1: r1, 2: r2, 3: r3}, nil))
	list := []*rooms.Room{r1, r2, r3}
	if got := wanderingMerchantClashes(t, list, templates); len(got) != 0 {
		t.Fatalf("maxwander 0 never wanders: %v", got)
	}
	ana.MaxWander = 1
	if got := wanderingMerchantClashes(t, list, templates); len(got) != 1 {
		t.Fatalf("maxwander 1 reaches room 3, two exits away: %v", got)
	}
	ana.MaxWander = 0
	r1.SpawnInfo[0].MaxWander = 1
	if got := wanderingMerchantClashes(t, list, templates); len(got) != 1 {
		t.Fatalf("a spawn's maxwander overrides the template's: %v", got)
	}
	r3.Zone = "Elsewhere"
	if got := wanderingMerchantClashes(t, list, templates); len(got) != 0 {
		t.Fatalf("a wanderer keeps to its zone: %v", got)
	}
}

// TestNoRoomSpawnsTwoMerchants_CanFail proves the check can see two
// merchants, and does not count a mob with no shop.
func TestNoRoomSpawnsTwoMerchants_CanFail(t *testing.T) {
	templates := map[int]*mobs.Mob{1: shopMob(1, "Ana"), 2: shopMob(2, "Bo"), 3: {MobId: 3}}
	r := &rooms.Room{RoomId: 1, SpawnInfo: []rooms.SpawnInfo{{MobId: 1}, {MobId: 3}}}
	if got := twoMerchantRooms([]*rooms.Room{r}, templates); len(got) != 0 {
		t.Fatalf("one merchant and a mob with no shop: %v", got)
	}
	r.SpawnInfo = append(r.SpawnInfo, rooms.SpawnInfo{MobId: 2})
	if got := twoMerchantRooms([]*rooms.Room{r}, templates); len(got) != 1 {
		t.Fatalf("two merchants must be named once: %v", got)
	}
}
```

(`loadWorldRooms(t)` is the package's world loader, `non_cartesian_zones_test.go:31-51`; the template load is `shop_night_trade_guard_test.go:120-125`'s; `Mob.HasShop()` is `internal/mobs/mobs.go:997-999`; `rooms.SpawnInfo.MobId` is `internal/rooms/spawninfo.go:11`; `characters.Shop` is a slice of `ShopItem`; `Mob.MobId` is of type `mobs.MobId` (`internal/mobs/mobs.go:69, 81`); `Mob.MaxWander int` is `mobs.go:128`, `SpawnInfo.MaxWander int` is `spawninfo.go:26`; `Room.Zone` and `Room.Exits map[string]exit.RoomExit` are `internal/rooms/rooms.go:88, 118`; `exit.RoomExit{RoomId, Secret, Lock, ...}` is `internal/exit/exit.go:15-22`.)

- [ ] **Step 2: See it fail on master's content**

Run: `go test ./internal/guards/ -run 'TestNoRoomSpawnsTwoMerchants|TestNoMerchantWanders' -count=1`
Expected: both `_CanFail` tests pass; `TestNoRoomSpawnsTwoMerchants` FAILS with exactly one line, `room 5378 spawns 2 merchants [9171 Goodwife Pemberton 9172 Sly Tam]`; `TestNoMerchantWandersIntoAnotherMerchantsRoom` FAILS with exactly one line, `9174 Old Mabbot (room 5373, maxwander 4) can wander to room 5378, where [9171 Goodwife Pemberton 9172 Sly Tam] spawn`. Any other wanderer named here is new since 2026-11-28: stop and take it to the controller (fix each the same way only on its word).

- [ ] **Step 3: The cellar**

Pre-flight first, each on its own (the placement table above holds the 2026-11-28 answers; a different answer stops the task and goes to the controller):

```bash
python tools/id_inventory.py --type rooms | grep -E "north_road_north|the_empty_reach|global next free"
grep -rn "roomid: 6470$" _datafiles/world/dogmud/rooms
python tools/coord_inventory.py --check-region -17 -17 11 11 -1 -1 | tail -3
grep -ln "^  up:\|^  down:\|^z:" _datafiles/world/dogmud/rooms/north_road_north/*.yaml
grep -n "North Road North" internal/guards/non_cartesian_zones_test.go
```

Expected: `global next free (>= max+1): 6470`; the room grep prints nothing; the region check prints `EMPTY: no existing rooms occupy this region. Clean to reserve/build.` (exit code 2 from the 5 collisions master already has; read the line); the up/down/z grep prints nothing; the non-Cartesian grep prints nothing (the zone is checked at boot). What each tool measures: `coord_inventory.py` reads the authored `coord:` blocks, the hand-kept world plane that tiles zones together (its header, `tools/coord_inventory.py:11-22`); the engine's mapper places rooms at their authored flat `x:`, `y:`, `z:` when the zone's layout is clean and crawls exit deltas only as a fallback (`internal/mapper/mapper.go:310-340`), and its consistency check compares cells across zones in the shared frame (`mapper.consistency.go:186-215`). The cellar must be clean in both: the region check covers the `coord:` plane; the flat cell (-7, -6, -1) is free world-wide (the placement table's scan; re-run it as `grep -rln "^z: -1$" _datafiles/world/dogmud/rooms | xargs grep -l "^x: -7$" | xargs grep -l "^y: -6$"`, expected: nothing printed and exit code 123; 77 room files carry `z: -1` on master, so the first grep has candidates to narrow), and the down exit agrees with `z: -1` if the crawl fallback ever runs; Step 6's boot proves it.

Create `_datafiles/world/dogmud/rooms/north_road_north/6470.yaml` (Write tool):

```yaml
roomid: 6470
zone: North Road North
title: The Lake & Ladle, Cellar
description: >
  Cool air rises to meet you at the foot of the stair, smelling of damp
  stone, spilled ale and old apples. The cellar runs under the whole common
  room, low enough that a tall traveler has to stoop, and the voices above
  come through the boards as a steady murmur. Ale
  <ansi fg="itemname">casks</ansi> stand in a double row along one wall. In
  the far corner someone has laid a plank across two empty barrels to make a
  <ansi fg="itemname">counter</ansi>, and a tin
  <ansi fg="itemname">lantern</ansi> hangs from the beam above it. Whoever
  trades down here keeps the <ansi fg="itemname">stair</ansi> in view.
biome: interior
coord:
  x: -17
  y: 11
  z: -1
exits:
  up:
    roomid: 5378
nouns:
  casks: Squat oak casks of house ale, each chalked on its head with the day
    it was tapped. The near ones sound hollow when knocked. The ones at the
    back are still full, and the floor under them is dark where they weep.
  counter: A rough plank laid across two empty barrels. Its top is clean in
    a room where nothing else is, and a folded cloth at one end covers
    whatever was set out on it last.
  lantern: A tin lantern with smoked glass, hung low over the counter. It
    lights the plank and the hands above it, and the corners stay dark.
  stair: Steep wooden steps climb through a square opening into the noise
    and warmth of the common room.
idlemessages:
- Footsteps cross the boards overhead, and a little dust sifts down through
  the gaps.
- A cask settles with a soft creak somewhere at the back of the cellar.
- A burst of laughter from the common room rolls down the stair, softened by
  the boards.
spawninfo:
  - mobid: 9172
    respawnrate: "12 real minutes"
x: -7
y: -6
z: -1
```

Light: `biome: interior` gives lamp 50 and skylight 0.15 (`_datafiles/world/dogmud/biomes/interior.yaml`), 5378's own lamp, so a keeper here can trade at night as in the common room; `TestEveryShopkeeperCanTradeAtNightWhileAwake` (`internal/guards/shop_night_trade_guard_test.go:81`) checks it in Step 5. Scan every `nouns:` and `idlemessages:` line for a colon followed by a space: there must be none.

- [ ] **Step 4: The common room's stair, and Tam's line**

Edit `_datafiles/world/dogmud/rooms/north_road_north/5378.yaml`, old:

```yaml
exits:
  west:
    roomid: 5377
```

New:

```yaml
exits:
  west:
    roomid: 5377
  down:
    roomid: 6470
```

Edit, old:

```yaml
spawninfo:
  - mobid: 9171
    respawnrate: "15 real minutes"
  - mobid: 9172
    respawnrate: "12 real minutes"
```

New:

```yaml
spawninfo:
  - mobid: 9171
    respawnrate: "15 real minutes"
```

Edit `_datafiles/world/dogmud/mobs/north_road_north/9172-sly_tam.yaml`, old:

```yaml
    works the Lake and Ladle's common room with the patience of
```

New:

```yaml
    works out of the Lake and Ladle's cellar with the patience of
```

A player in the common room must be able to find the way down, so 5378's prose names the stair and the stair is a noun (blind review round 2). Edit `5378.yaml`, old:

```yaml
  through the evening's orders with the efficiency of long
  habit. A broad <ansi fg="itemname">notice board</ansi> hangs
```

New:

```yaml
  through the evening's orders with the efficiency of long
  habit. Past the end of the counter a steep wooden
  <ansi fg="itemname">stair</ansi> drops through an open trapdoor
  to the cellar. A broad <ansi fg="itemname">notice board</ansi> hangs
```

Edit, old:

```yaml
  counter: The serving-counter runs the width of the room's far
```

New:

```yaml
  stair: Steep wooden steps drop through an open trapdoor past the end
    of the counter. Cool air comes up from below, smelling of damp stone
    and ale casks, and a lantern glows somewhere in the cellar.
  counter: The serving-counter runs the width of the room's far
```

(Nouns are a map, so their order in the file does not matter; the new key sits before `counter`. No line holds a colon followed by a space after the key.)

Tam's stool emote names a stool the cellar does not have. Edit `9172-sly_tam.yaml`, old:

```yaml
  - 'emote fakes a wide yawn and stretches, hand passing briefly over
    a neighboring stool.'
```

New:

```yaml
  - 'emote fakes a wide yawn and stretches, hand passing briefly over
    the lid of the nearest cask.'
```

(His other idle emotes, "a nearby traveler", "leans against the wall" and "examine the ceiling", read true in a cellar; leave them. `maxwander: 0` keeps him there.)

Old Mabbot's reach (decision B42). Edit `_datafiles/world/dogmud/mobs/north_road_north/9174-old_mabbot.yaml`, old:

```yaml
maxwander: 4
```

New:

```yaml
maxwander: 2
```

(He spawns in 5373 and the common room is four exits north and east; a wanderer can stand `maxwander + 1` exits from home, so 2 keeps him within three exits, as far as 5377 ("The Lake & Ladle", outside the inn), one exit short of 5378. Check first that `grep -n "^maxwander" mobs/north_road_north/9174-old_mabbot.yaml` prints line 8 only, and that 5373's spawn entry for 9174 sets no `maxwander` of its own: `grep -n -A4 "mobid: 9174" rooms/north_road_north/5373.yaml` (on master: lines 58-59, `respawnrate` only).)

- [ ] **Step 5: Re-record the lighting goldens, then run the guards and the map tests**

A new room joins every "every shipped room" golden. Two record lighting per room (found by `grep -rn "update-lighting" internal/guards/*.go`): `TestLightingDayCycleAcrossSampleRounds` (`internal/guards/lighting_daycycle_golden_test.go:68`, flag `-update-lighting-daycycle` at line 19, file `internal/guards/testdata/lighting_daycycle.golden`, twelve sample sections each holding one `room <id> biome=<b> light=<n>` line per room) and `TestLightingParityAcrossEveryShippedRoom` (`internal/guards/lighting_parity_golden_test.go:63`, flag `-update-lighting-parity` at line 20, file `internal/guards/testdata/lighting_parity.golden`, one `room <id> biome=<b>` line and four observer lines per room). The paths come from `testdataPath` (`internal/guards/testmain_test.go:52-54`). Re-record each, on its own:

```bash
go test ./internal/guards/ -run TestLightingDayCycleAcrossSampleRounds -update-lighting-daycycle -count=1 -v
go test ./internal/guards/ -run TestLightingParityAcrossEveryShippedRoom -update-lighting-parity -count=1 -v
```

Then inspect the diff's shape before trusting it (the daycycle golden's own failure message asks for this, `lighting_daycycle_golden_test.go:166-180`):

```bash
git diff --stat internal/guards/testdata/
git diff -U0 internal/guards/testdata/ | grep -E "^[-+]" | grep -vE "^(\+\+\+|---)"
```

Expected: `lighting_daycycle.golden` gains exactly 12 lines and loses none, each `+room 6470 biome=interior light=<n>`; `lighting_parity.golden` gains exactly 5 lines and loses none, `+room 6470 biome=interior` and its four observer lines (`plain`, `nightvision`, `infrared`, `blinded`). No line of 5378 or any other room moves (5378 keeps its lamp and skylight, and neither golden reads spawns). Any other change is unexplained: stop and find why before going on.

Run: `go test ./internal/guards/ ./internal/mapper/ -count=1`
Expected: `ok` twice: `TestNoRoomSpawnsTwoMerchants` and `TestNoMerchantWandersIntoAnotherMerchantsRoom` pass, both lighting goldens pass as re-recorded, the night-trade guard passes with Tam in the cellar, and the map, exit-name and non-Cartesian guards stay green. Run `python tools/coord_inventory.py --check-region -17 -17 11 11 -1 -1` again: `NOT EMPTY: 1 existing room(s) inside the region` naming only `North Road North/6470`, and the global collision list unchanged at 5.

Sabotage, each on its own: (a) set Mabbot back to `maxwander: 3`; run `go test ./internal/guards/ -run TestNoMerchantWanders -count=1`: it FAILS naming room 5378 (`maxwander 3`, reachable in 3 + 1 exits, the game's own count). (b) The walk is the existing `wanderReach`, so sabotage it there: in `internal/guards/shop_night_trade_guard_test.go` change `depth := maxWander + 1` (line 413) to `depth := maxWander`; run `go test ./internal/guards/ -run TestNoMerchantWanders -count=1`: it FAILS in `_CanFail` (`maxwander 1 reaches room 3`, two exits away, while depth 1 stops at room 2). Restore both and re-run: `ok`. (That file is edited for the sabotage only and restored by undoing the exact line; it is not in this task's commit.)

- [ ] **Step 6: Boot with the map check enforcing (controller only, not a subagent)**

The controller boots the worktree on private ports (the `dogmud-shipping` recipe; kill only the PID you started, never the owner's server):

```bash
S="<scratchpad, full path>"
cd C:/tmp/dogmud-touch-3a2
printf 'GamePlay:\n  MapConsistencyEnforce: panic\n' > _datafiles/world/dogmud/config-overrides.yaml
go build -o boot-check.exe .
printf 'Network:\n  TelnetPort: [43333]\n  LocalPort: 19999\n  HttpPort: 18090\n  AIPort: 45555\n' > "$S/boot-override.yaml"
CONFIG_PATH="$S/boot-override.yaml" timeout 180 ./boot-check.exe > "$S/boot.log" 2>&1
grep -cE "^panic:|goroutine [0-9]+ \[running\]|runtime error" "$S/boot.log"   # want 0
grep -c "Server Ready" "$S/boot.log"                                          # want 1
rm _datafiles/world/dogmud/config-overrides.yaml
```

(The override file is gitignored and the worktree has none of its own: check `ls _datafiles/world/dogmud/config-overrides.yaml` fails before writing it, and if one exists, add the key to it and remove only that key afterwards. Exit code 124 is success: the server stayed up. Never grep the bare word `panic`: the config value itself is `panic`.) Expected: a clean boot, no consistency panic, one `New Mapper` line for North Road North (two would mean the cellar is cut off from the crawl).

- [ ] **Step 7: The adversarial playtest (the content gate)**

Per the `dogmud-authoring-content` skill's gate and the `dogmud-playtesting` skill: run the harness against the worktree with a critical mandate and an ephemeral goals file (`/playtest local --checkout C:/tmp/dogmud-touch-3a2 bug-finder <goals>.yaml`, the goals: walk from the Lake & Ladle yard into the common room; find how to reach Sly Tam from the common room, by reading the room and looking at what it highlights, with no hint from the goals file; go down, look at every highlighted word, `list` and `buy` from Tam, watch his idle emotes for anything the cellar does not hold; go up, `list` with Goodwife Pemberton). Read every line of output. Fix what it finds and re-run. File anything outside this task as a GitHub issue (`gh issue create --repo pruuk/DOGMud`, search first).

- [ ] **Step 8: Commit**

```bash
git add _datafiles/world/dogmud/rooms/north_road_north/6470.yaml _datafiles/world/dogmud/rooms/north_road_north/5378.yaml _datafiles/world/dogmud/mobs/north_road_north/9172-sly_tam.yaml _datafiles/world/dogmud/mobs/north_road_north/9174-old_mabbot.yaml internal/guards/one_merchant_a_room_guard_test.go internal/guards/testdata/lighting_daycycle.golden internal/guards/testdata/lighting_parity.golden
git commit -F - <<'EOF'
content: Sly Tam trades from the Lake & Ladle's cellar (#779, R23)

No room holds two merchants (owner ruling R23, 2026-11-28): the common
room kept Goodwife Pemberton, and Tam moves down to a cellar of his own
(room 6470, down a stair the common room now names). A guard fails any
room whose spawn list holds two shop mobs, and any merchant whose
wandering reaches another merchant's room: Old Mabbot's maxwander drops
from 4 to 2 so he stops short of the inn. The lighting goldens gain room
6470 and nothing else.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 10: Interact: Shop (P16), Bank, Storage, Craft (P14), Forage

**Files:**
- Create: `internal/usercommands/touch_interact_trade.go`
- Modify: `internal/usercommands/touch_interact.go` (`interactActions`)
- Modify: `internal/usercommands/skill.disenchant.go` (line 28)
- Modify: `internal/usercommands/touch_interact_test.go`

- [ ] **Step 1: Write the failing tests**

Append to `internal/usercommands/touch_interact_test.go`:

```go
// shopkeeper puts a merchant mob named name in room as instance id, selling
// item 10001.
func shopkeeper(t *testing.T, room *rooms.Room, id int, name string) *mobs.Mob {
	t.Helper()
	m := &mobs.Mob{MobId: 2, InstanceId: id, HomeRoomId: room.RoomId, Zone: "TestZone"}
	m.Character.Name = name
	m.Character.RoomId = room.RoomId
	m.Character.Shop = characters.Shop{{ItemId: 10001, Quantity: 3}}
	mobs.SetInstanceForTest(id, m)
	room.AddMob(id)
	t.Cleanup(func() { room.RemoveMob(id); mobs.SetInstanceForTest(id, nil) })
	return m
}

// R23, B11, B13: Shop shows with the room's merchant (no room holds two,
// owner ruling R23, held by the content guard of Task 9) and acts on that
// merchant as typing does: Buy lines name no merchant. Sell sits in the top
// row (D36); item buttons hold only while the item is carried (M9).
func TestInteract_Shop(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	sword := items.New(10001)
	user.Character.StoreItem(sword)
	t.Cleanup(func() { user.Character.RemoveItem(sword) })
	require.NotContains(t, interactItems(t, user, room), "shop")
	shopkeeper(t, room, 102, "Ana")
	require.Contains(t, interactItems(t, user, room), "shop")
	require.Equal(t, []string{"list", "sell", "buy", "appraise", "offer"}, keysOf(t, user, room, "shop"))
	shop := interactItems(t, user, room, "shop")
	require.Equal(t, "Buy", shop["buy"].Label)
	require.Equal(t, "#102", shop["buy"].Ref, "bound to the merchant, seen clearly at the press")
	buy := interactItems(t, user, room, "shop", "buy")
	require.Len(t, buy, 1)
	for _, it := range buy {
		require.Equal(t, "buy Iron Sword", it.Line, "as typed: buy deals with the room's merchant")
	}
	sell := interactItems(t, user, room, "shop", "sell")[sword.ShorthandId()]
	require.Equal(t, "sell "+sword.ShorthandId(), sell.Line)
	ctx := interactCtx(user, room)
	require.True(t, sell.Holds(ctx))
	user.Character.RemoveItem(sword)
	require.False(t, sell.Holds(ctx), "sold or dropped since the build: stale (M9)")
	user.Character.StoreItem(sword)
}

// Review C2 (R23 section): MerchantHere ignores light and perception
// (internal/actions/shop_sight.go:33-46), so Shop also needs every merchant
// here seen clearly (Visible.Sees at SightFull). A hidden merchant yields no
// Shop, so the deck never shows that a merchant hides here.
func TestInteract_AHiddenMerchantYieldsNoShop(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	ana := shopkeeper(t, room, 102, "Ana")
	require.Contains(t, interactItems(t, user, room), "shop", "premise: seen, Shop")
	hideForAmbushTest(t, &ana.Character)
	require.NotContains(t, interactItems(t, user, room), "shop", "hidden: no Shop")
}

// P25, B16: Bank's tap runs bank; Storage opens List and Stow; neither in a
// fight.
func TestInteract_BankAndStorage(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { room.IsBank, room.IsStorage = false, false })
	room.IsBank, room.IsStorage = true, true
	it := interactItems(t, user, room)
	require.Equal(t, "bank", it["bank"].Line)
	st := interactItems(t, user, room, "storage")
	require.Equal(t, "storage", st["list"].Line)
	require.Equal(t, "stow", st["stow"].Line)
	fight(t, user)
	require.NotContains(t, interactItems(t, user, room), "bank")
}

// D14, P14, B17: at a forge Craft opens the known recipes the station allows,
// dimmed when materials are missing; with Walking Chrysalis and no station
// it shows too; craft lines carry no slot.
func TestInteract_Craft(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{RecipeId: "t-bar", Name: "Test Bar", Skill: "smithing", Station: "forge",
		Ingredients: []crafting.RecipeIngredient{{ItemTag: "ore", Quantity: 1}}, Output: crafting.RecipeOutput{ItemId: 10001, Quantity: 1}})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest("t-bar") })
	user.Character.KnownRecipes = map[string]int{"t-bar": 1}
	require.NotContains(t, interactItems(t, user, room), "craft", "no station")
	room.Station = "forge"
	t.Cleanup(func() { room.Station = "" })
	rec := interactItems(t, user, room, "craft")
	require.Equal(t, "craft Test Bar", rec["t-bar"].Line)
	require.True(t, rec["t-bar"].Dim, "no ore: dimmed (P6 presses and is refused as typed)")
	ctx := interactCtx(user, room)
	require.True(t, rec["t-bar"].Holds(ctx), "known, lit, not locked: the press may run")

	// M3: craft's own sight gate (actions.TooDarkToCraft): blinded, no Craft,
	// and a recipe button built before the blinding is stale (M9).
	origPerception := user.Character.Perception
	user.Character.Perception = characters.New().Perception
	require.NoError(t, user.Character.Perception.TransitionTo(perception.Blinded, state.TransitionReason{Trigger: "test"}))
	require.NotContains(t, interactItems(t, user, room), "craft", "too dark to craft: no Craft")
	require.False(t, rec["t-bar"].Holds(interactCtx(user, room)), "blinded since the build: stale")
	user.Character.Perception = origPerception

	room.Station = ""
	t.Cleanup(mutations.SeedMutationsForTest(map[string]*mutations.MutationSpec{
		"walking-chrysalis": {Pros: []mutations.MutationEffect{{Type: "flag", Target: "portable-workshop"}}}}))
	user.Character.Mutations = map[string]int{"walking-chrysalis": 1}
	require.Contains(t, interactItems(t, user, room), "craft", "Walking Chrysalis crafts anywhere (D14)")
}

// 7.1: Forage shows in a foraging biome while off cooldown.
func TestInteract_Forage(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	require.NotContains(t, interactItems(t, user, room), "forage")
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"forest": {BiomeId: "forest"}}))
	origBiome := room.Biome
	t.Cleanup(func() { room.Biome = origBiome })
	room.Biome = "forest"
	require.Equal(t, "forage", interactItems(t, user, room)["forage"].Line)
	user.Character.TryCooldown("forage", "6 rounds")
	require.NotContains(t, interactItems(t, user, room), "forage", "cooling down")
}
```

(Add `crafting`, `mutations`, `perception` (`internal/state/perception`) to the imports; the blinding is `sight_gates_parity_test.go:103-104`'s. `hideForAmbushTest(t, *characters.Character)` is the package's existing hide helper (`internal/usercommands/attack_ambush_denial_test.go:44-55`); no second copy. Check first: `crafting.RecipeIngredient`'s fields are `ItemTag`, `Quantity` (F53's file, line 18-21) and `characters.Shop` is a slice of `ShopItem` (F49's `shop.go:18`). Lighting: `SeedBiomesForTest` may change the room's light; if `TestInteract_Forage` loses Talk and Consider that is fine, but Forage itself needs only the biome.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/usercommands/ -run 'TestInteract_(Shop|AHiddenMerchant|BankAndStorage|Craft|Forage)' -count=1`
Expected: FAIL: no `shop`, `bank`, `storage`, `craft` or `forage` keys.

- [ ] **Step 3: One name for the enchanting circle**

Edit `internal/usercommands/skill.disenchant.go`, old:

```go
	if room.Station != "enchanting_circle" {
```

New:

```go
	if room.Station != enchantingCircle {
```

and add the constant above `Disenchant`'s doc comment (`skill.disenchant.go:17-18`), so that comment stays attached to its function. Edit, old:

```go
// Disenchant handles the `disenchant <item>` command (Stage 31.6).
```

New:

```go
// enchantingCircle is the station disenchant needs, read here and by the
// touch deck's Craft level (plan 3a-2).
const enchantingCircle = `enchanting_circle`

// Disenchant handles the `disenchant <item>` command (Stage 31.6).
```

(Check first: `grep -n "^// Disenchant handles" internal/usercommands/skill.disenchant.go` prints line 17 once.)

- [ ] **Step 4: Create `internal/usercommands/touch_interact_trade.go`**

```go
package usercommands

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Interact's trade and work rows (spec 7.1, D14, D36, P14, P16, P25): Shop,
// Bank, Storage, Craft, Forage.

// shopShown is Shop's rule (P16; plan 3a-2 decisions B11, B13): someone
// here deals, every dealer here is seen clearly (review C2: MerchantHere
// ignores light and perception, so a hidden merchant must not make Shop
// appear), the player can make out the goods, and the shop is not shut,
// where a keeper asleep in their own shop counts as open because the verb
// wakes them (shopOpenFor). It sends nothing, unlike
// actions.RefuseIfShopClosed.
func (s *interactScan) shopShown() bool {
	if !actions.MerchantHere(s.room, s.user.UserId) || actions.ShopSightRefusal(s.user.Character, s.room) {
		return false
	}
	if _, ok := s.dealer(); !ok {
		return false
	}
	return actions.ShopClosedForSleep(s.room) == nil || len(sleepingKeepers(s.room)) > 0
}

// merchant is the dealer typed shop verbs deal with: a mob ("#<id>") or a
// merchant player ("@<id>").
type merchant struct {
	ref, name string
	mob       *mobs.Mob
	user      *users.UserRecord
}

// dealer is the merchant a typed buy tries first (actions.Buy: merchant
// players, then mobs, each in room order; buy.go:364-365, 418-439). ok is
// false when there is none, or when any merchant here is not seen clearly
// (Visible.Sees at SightFull), so the deck never shows a dealer the player
// cannot see. No room spawns two merchants (owner ruling R23, held by the
// content guard of Task 9), and no player can run a shop (nothing in
// production writes a player's Character.Shop), so this is the room's one
// merchant mob.
func (s *interactScan) dealer() (merchant, bool) {
	all := []merchant{}
	for _, id := range s.room.GetPlayers(rooms.FindMerchant) {
		if u := users.GetByUserId(id); u != nil && id != s.user.UserId {
			all = append(all, merchant{ref: fmt.Sprintf(`@%d`, id), user: u})
		}
	}
	for _, id := range s.room.GetMobs(rooms.FindMerchant) {
		if m := mobs.GetInstance(id); m != nil {
			all = append(all, merchant{ref: fmt.Sprintf(`#%d`, id), mob: m})
		}
	}
	if len(all) == 0 {
		return merchant{}, false
	}
	for _, m := range all {
		if !s.seen.Sees(m.ref, messaging.SightFull) {
			return merchant{}, false
		}
	}
	all[0].name = s.label(all[0].ref)
	return all[0], true
}

// shopItem opens the shop level.
func shopItem(s *interactScan) (buttons.Item, bool) {
	if !s.shopShown() {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Shop`, Opens: true, Sub: `shop`}, true
}

// shopLevel is List, Sell (top row, D36), Buy, Appraise and Offer; then the
// dealer's stock or the items to sell, appraise or offer. Every row acts on
// the room's merchant as typing does (owner ruling R23: one merchant a
// room), so no line names a merchant. Offer shows only with a merchant mob
// here, offer's own gate (offer.go:40). Each carried item is bound to the
// pack (carries, B31); each Buy row to the dealer (Ref, seen clearly).
func shopLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	d, ok := s.dealer()
	if !ok || !s.shopShown() {
		return buttons.LevelFace{}, false
	}
	carried := s.carried()
	offers := len(s.room.GetMobs(rooms.FindMerchant)) > 0
	if len(rest) == 0 {
		lf := buttons.LevelFace{Items: []buttons.Item{{Key: `list`, Label: `List`, Aria: `List what is for sale`, Line: `list`}}}
		if len(carried) > 0 {
			lf.Items = append(lf.Items, buttons.Item{Key: `sell`, Label: `Sell`, Opens: true, Sub: `sell`})
		}
		lf.Items = append(lf.Items, buttons.Item{Key: `buy`, Label: `Buy`, Aria: `Buy from ` + d.name, Ref: d.ref,
			Need: messaging.SightFull, Opens: true, Sub: `buy`})
		if len(carried) > 0 {
			lf.Items = append(lf.Items, buttons.Item{Key: `appraise`, Label: `Appraise`, Opens: true, Sub: `appraise`})
			if offers {
				lf.Items = append(lf.Items, buttons.Item{Key: `offer`, Label: `Offer`, Opens: true, Sub: `offer`})
			}
		}
		return lf, true
	}
	if len(rest) != 1 {
		return buttons.LevelFace{}, false
	}
	switch step := rest[0]; {
	case step == `sell` || step == `appraise` || (step == `offer` && offers):
		verb := map[string]string{`sell`: `Sell`, `appraise`: `Appraise`, `offer`: `Offer`}[step]
		lf := buttons.LevelFace{}
		for _, c := range carried {
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: c.name, Aria: verb + ` ` + c.name, Holds: carries(c.ref),
				Line: step + ` ` + c.ref})
		}
		return lf, len(lf.Items) > 0
	case step == `buy`:
		lf := buttons.LevelFace{}
		for _, c := range actions.BuyChoices(&actions.UserActor{User: s.user, Room: s.room}, d.mob, d.user) {
			lf.Items = append(lf.Items, buttons.Item{Key: c.Request, Label: c.Label, Aria: `Buy ` + c.Label + ` from ` + d.name,
				Ref: d.ref, Need: messaging.SightFull, Line: `buy ` + c.Request})
		}
		return lf, true
	}
	return buttons.LevelFace{}, false
}

// bankItem shows the balance at a bank (P25).
func bankItem(s *interactScan) (buttons.Item, bool) {
	if !s.room.IsBank {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Bank`, Aria: `Your bank balance`, Line: `bank`}, true
}

// storageItem opens List and Stow at a storage room (B16).
func storageItem(s *interactScan) (buttons.Item, bool) {
	if !s.room.IsStorage {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Storage`, Opens: true, Sub: `storage`}, true
}

// storageLevel is List and Stow.
func storageLevel(_ *interactScan, rest []string) (buttons.LevelFace, bool) {
	if len(rest) != 0 {
		return buttons.LevelFace{}, false
	}
	return buttons.LevelFace{Items: []buttons.Item{
		{Key: `list`, Label: `List`, Aria: `List your storage`, Line: `storage`},
		{Key: `stow`, Label: `Stow`, Aria: `Put your crafting materials in storage`, Line: `stow`},
	}}, true
}

// recipeItems are the known recipes this room lets the player make
// (classifyRecipe not "locked"), grouped by skill, dimmed when materials are
// missing; lines carry no enchant slot (P14: typed craft picks one).
func (s *interactScan) recipeItems() []buttons.Item {
	type recipe struct {
		r       *crafting.RecipeSpec
		missing bool
	}
	rs := []recipe{}
	for id, r := range crafting.GetAll() {
		if !s.user.Character.HasRecipe(id) {
			continue
		}
		switch classifyRecipe(s.user, s.room, r) {
		case `ready`:
			rs = append(rs, recipe{r: r})
		case `missing`:
			rs = append(rs, recipe{r: r, missing: true})
		}
	}
	slices.SortFunc(rs, func(a, b recipe) int {
		return cmp.Or(strings.Compare(a.r.Skill, b.r.Skill), strings.Compare(a.r.Name, b.r.Name))
	})
	items := make([]buttons.Item, 0, len(rs))
	for _, x := range rs {
		aria := `Craft ` + x.r.Name
		if x.missing {
			aria += ` (you lack the materials)`
		}
		items = append(items, buttons.Item{Key: x.r.RecipeId, Label: x.r.Name, Aria: aria, Dim: x.missing,
			Holds: recipeHolds(x.r.RecipeId), Line: `craft ` + x.r.Name})
	}
	return items
}

// recipeHolds is the press-time check for a recipe button (B31, review M9):
// the presser still knows it, can see to work (actions.TooDarkToCraft) and
// classifyRecipe does not lock it here (a station left, a skill lost).
// Missing materials still press, and craft refuses as typed (P6).
func recipeHolds(id string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		r := crafting.GetRecipe(id) // internal/crafting/crafting.go:132
		return r != nil && ctx.User.Character.HasRecipe(id) &&
			!actions.TooDarkToCraft(&actions.UserActor{User: ctx.User, Room: ctx.Room}) &&
			classifyRecipe(ctx.User, ctx.Room, r) != `locked`
	}
}

// enchanted are the carried items holding an enchantment disenchant strips.
func (s *interactScan) enchanted() []carriedItem {
	out := []carriedItem{}
	for i := range s.user.Character.Items {
		it := &s.user.Character.Items[i]
		if it.HasChrysalisEnchantment() {
			out = append(out, carriedItem{ref: it.ShorthandId(), name: it.DisplayNameFor(s.user.UserId)})
		}
	}
	return out
}

// craftItem opens the recipes at a station, or anywhere with Walking
// Chrysalis (D14), while the player can see to work (actions.TooDarkToCraft,
// craft's own sight gate, usercommands/craft.go:84; review M3). Its tap
// repeats the last craft once plan 3e stores it; until then the tap opens
// the recipes and it has no long mark (P24).
func craftItem(s *interactScan) (buttons.Item, bool) {
	if s.room.Station == `` && !mutations.HasPortableWorkshop(s.user.Character.Mutations) {
		return buttons.Item{}, false
	}
	if actions.TooDarkToCraft(&actions.UserActor{User: s.user, Room: s.room}) {
		return buttons.Item{}, false
	}
	if len(s.recipeItems()) == 0 && (s.room.Station != enchantingCircle || len(s.enchanted()) == 0) {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Craft`, Opens: true, Sub: `craft`}, true
}

// craftLevel is the recipes, with Disenchant first at an enchanting circle
// (P12), and Disenchant's items.
func craftLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	switch {
	case len(rest) == 0:
		lf := buttons.LevelFace{}
		if s.room.Station == enchantingCircle && len(s.enchanted()) > 0 {
			lf.Items = append(lf.Items, buttons.Item{Key: `disenchant`, Label: `Disenchant`, Opens: true, Sub: `disenchant`})
		}
		lf.Items = append(lf.Items, s.recipeItems()...)
		return lf, true
	case len(rest) == 1 && rest[0] == `disenchant` && s.room.Station == enchantingCircle:
		lf := buttons.LevelFace{}
		for _, c := range s.enchanted() {
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: c.name, Aria: `Strip the enchantment from ` + c.name,
				Holds: carries(c.ref), Line: `disenchant ` + c.ref})
		}
		return lf, true
	}
	return buttons.LevelFace{}, false
}

// forageItem forages in a foraging biome while off cooldown (7.1).
func forageItem(s *interactScan) (buttons.Item, bool) {
	if !actions.ForageableBiome(s.room) || !s.user.Character.CooldownReady(`forage`) {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Forage`, Aria: `Forage for something useful`, Line: `forage`}, true
}
```

Check first: `items.Item.HasChrysalisEnchantment` is a method on the item (F54 calls it on a value; with `it := &...` either receiver works).

- [ ] **Step 5: Add the rows**

Edit `internal/usercommands/touch_interact.go`, old:

```go
	{key: `give`, item: giveItem, level: giveLevel},
	{key: `steal`, item: stealItem, level: stealLevel},
```

New:

```go
	{key: `give`, item: giveItem, level: giveLevel},
	{key: `shop`, item: shopItem, level: shopLevel},
	{key: `bank`, item: bankItem},
	{key: `storage`, item: storageItem, level: storageLevel},
	{key: `craft`, item: craftItem, level: craftLevel},
	{key: `forage`, item: forageItem},
	{key: `steal`, item: stealItem, level: stealLevel},
```

- [ ] **Step 6: Run the package**

Run: `go test ./internal/usercommands/ -count=1`
Expected: `ok`.

- [ ] **Step 7: Sabotage**

(a) In `dealer` delete the loop that returns false for a merchant not seen clearly. Run step 6: `TestInteract_AHiddenMerchantYieldsNoShop` FAILS. Restore.
(b) In `forageItem` delete `|| !s.user.Character.CooldownReady(`forage`)`. Run: `TestInteract_Forage` FAILS. Restore.
(c) In `craftItem` delete the `actions.TooDarkToCraft` check. Run: `TestInteract_Craft` FAILS (`too dark to craft`). Restore.
(d) In the shop `sell`/`appraise`/`offer` items delete `Holds: carries(c.ref),`. Run: `TestInteract_Shop` FAILS (nil `Holds` call panics, or `stale`). Restore and re-run: `ok`.

- [ ] **Step 8: Guards, lint, commit**

```bash
git add internal/usercommands/touch_interact.go internal/usercommands/touch_interact_trade.go internal/usercommands/touch_interact_test.go internal/usercommands/skill.disenchant.go
git commit -F - <<'EOF'
feat(usercommands): Interact's Shop, Bank, Storage, Craft and Forage (#779)

Shop shows for the room's merchant, seen clearly, a keeper asleep in their
own shop included (P16), and acts on that merchant as typing does (one
merchant a room, owner ruling R23); Buy lists the rows Buy finds. Bank
shows the balance; Storage lists and stows. Craft lists the station's
known recipes while the player can see to work (Walking Chrysalis
anywhere; Disenchant at a circle); Forage shows in a foraging biome off
cooldown. Item and recipe buttons hold only while their object does.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 11: Guards 1, 4, 5 and 6 with the real provider; P28; the Line press-time guard

**Files:**
- Create: `internal/usercommands/touch_interact_guard_test.go`
- Modify: `internal/usercommands/button_roundtrip_test.go` (delete `TestButtons_EveryInteractItemRoundTripsToTheObjectItShowed`, its doc comment and body at 198-262, and `requireNames` at 171-196, whose only caller it is (line 245); keep `lookAtEverything` at 136-150, which a can-fail guard still builds on)
- Modify: `internal/usercommands/button_home_guard_test.go` (drop the three `t.Cleanup(buttons.RegisterForTest(lookAtEverything()))` lines at 91, 107 and 120; line 138 keeps its use)

The spec's fixture list (section 11, guard 1) and where each lands: an NPC room, a fight with two foes, a forge (with its materials, so `craft` runs; review M10), a Walking Chrysalis enchanter, a shop, a bank, two same-stem corpses with one removed, a player corpse, a thief (with lockpicks and a disarm kit), a forage biome, a storage room and a three-item floor pressed twice in a `stay` level are guard 1's here. The spec's "shop with two merchants" is a shop with one (owner ruling R23: no room holds two). The asleep player is guard 5's: asleep, Interact is hidden and nothing opens (owner ruling R22), so it has nothing to round-trip. A caster with no last cast is plan 3e's; a talk list of 14 topics, a card and a two-question prompt are 3f's; a party is 3b's.

- [ ] **Step 1: Write the guards**

Create `internal/usercommands/touch_interact_guard_test.go`:

```go
package usercommands

import (
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/GoMudEngine/GoMud/internal/state/perception"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// touchScene is one of spec section 11's fixtures, as plan 3a-2 builds it.
type touchScene struct {
	name  string
	setup func(t *testing.T, user *users.UserRecord, room *rooms.Room)
	// succeed are line prefixes that must run without a refusal in this
	// scene (P20), in this order; every other line must only parse and name
	// its object.
	succeed []string
	sr      bool // a screen reader connection (D30)
}

// touchScenes are 3a-2's share of the fixture list.
var touchScenes = []touchScene{
	{name: "an NPC room", setup: func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
		talkative(t, 100)
	}, succeed: []string{"look #100", "consider #100", "search", "look"}},
	{name: "a fight with two foes", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		addSkeleton(t, r, 101)
		fight(t, u)
	}, succeed: []string{"consider #101", "look #101"}},
	{name: "a forge", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		forgeRecipe(t, u)
		// The materials, so the recipe is live and craft runs (review M10).
		carry(t, u, items.Item{ItemId: 90003, Spec: &items.ItemSpec{ItemId: 90003, Name: "iron ore", Type: items.Object, ComponentTag: "ore"}})
		r.Station = "forge"
		t.Cleanup(func() { r.Station = "" })
	}, succeed: []string{"craft Test Bar"}},
	{name: "a Walking Chrysalis enchanter", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
		forgeRecipe(t, u)
		t.Cleanup(mutations.SeedMutationsForTest(map[string]*mutations.MutationSpec{
			"walking-chrysalis": {Pros: []mutations.MutationEffect{{Type: "flag", Target: "portable-workshop"}}}}))
		u.Character.Mutations = map[string]int{"walking-chrysalis": 1}
	}},
	// The spec's "a shop with two merchants" is a shop with one: no room
	// holds two (owner ruling R23, held by the content guard of Task 9).
	{name: "a shop", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		shopkeeper(t, r, 102, "Ana")
		u.Character.Gold = 1000
		carry(t, u, items.New(10001))
	}, succeed: []string{"list", "buy "}},
	{name: "a bank", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		r.IsBank = true
		t.Cleanup(func() { r.IsBank = false })
	}, succeed: []string{"bank"}},
	{name: "two same-stem corpses, one removed", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		orig := r.Corpses
		t.Cleanup(func() { r.Corpses = orig })
		r.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 3}})
		r.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 3}})
	}, succeed: []string{"assess corpse!"}},
	{name: "a player corpse", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		orig := r.Corpses
		t.Cleanup(func() { r.Corpses = orig })
		r.AddCorpse(rooms.Corpse{UserId: 2, Character: characters.Character{Name: "Bobrick"}})
	}, succeed: []string{"assess corpse!"}},
	{name: "a thief", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		u.Character.SetSkill(string(skills.Skullduggery), 3)
		t.Cleanup(func() { u.Character.SetSkill(string(skills.Skullduggery), 0) })
		orig := r.Containers
		t.Cleanup(func() { r.Containers = orig })
		r.Containers = map[string]rooms.Container{"iron chest": {Lock: gamelock.Lock{Difficulty: 5}}}
		carry(t, u, items.New(10001))
		// Pick lock and Defuse show only with the tools their commands need (M3).
		carry(t, u, items.Item{ItemId: 90001, Spec: &items.ItemSpec{ItemId: 90001, Name: "lockpicks", Type: items.Lockpicks}})
		carry(t, u, items.Item{ItemId: 90002, Spec: &items.ItemSpec{ItemId: 90002, Name: "Basic Disarm Kit", Type: items.Object}})
	}},
	{name: "a forage biome", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"forest": {BiomeId: "forest"}}))
		orig := r.Biome
		t.Cleanup(func() { r.Biome = orig })
		r.Biome = "forest"
	}, succeed: []string{"forage"}},
	{name: "a storage room", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		r.IsStorage = true
		t.Cleanup(func() { r.IsStorage = false })
	}, succeed: []string{"storage"}},
	// Guard 7's label half on a built level (B5): two things of one name in
	// Get's pick must not read alike.
	{name: "two swords on the floor", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		a, b := items.New(10001), items.New(10001)
		r.AddItem(a, false)
		r.AddItem(b, false)
		t.Cleanup(func() { r.RemoveItem(a, false); r.RemoveItem(b, false) })
	}, succeed: []string{"get !"}},
	// The asleep player is guard 5's (TestTouchGuard_ASleeperSeesNoInteract):
	// asleep, Interact's cell is empty and nothing opens (owner ruling R22),
	// so it has no buttons to round-trip here.
	{name: "a screen reader in the NPC room", sr: true, succeed: []string{"look"}},
}

// putAsleep gives u the shipped sleeping condition (15) for the test.
func putAsleep(t *testing.T, u *users.UserRecord) {
	t.Helper()
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		15: {ConditionId: 15, Name: "Sleeping", TriggerCount: 1000000, Flags: []conditions.Flag{conditions.Sleeping}}}))
	require.NoError(t, u.Character.AddCondition(15, false))
	require.Equal(t, buttons.StateAsleep, buttons.StateOf(u), "premise: asleep")
}

// sceneNamed is the scene of that name, so a test never leans on its index.
func sceneNamed(t *testing.T, name string) touchScene {
	t.Helper()
	for _, sc := range touchScenes {
		if sc.name == name {
			return sc
		}
	}
	t.Fatalf("no scene %q", name)
	return touchScene{}
}

// carry puts itm in u's backpack for the test.
func carry(t *testing.T, u *users.UserRecord, itm items.Item) {
	t.Helper()
	u.Character.StoreItem(itm)
	t.Cleanup(func() { u.Character.RemoveItem(itm) })
}

// forgeRecipe teaches u an instant forge recipe needing one "ore" component
// (crafting.HasIngredients counts items by ItemSpec.ComponentTag,
// internal/crafting/crafting.go:267-293); the forge scene carries the ore,
// the Walking Chrysalis scene does not, so both a live and a dimmed recipe
// are walked. TimeRounds 0 and a SuccessMessage are craftQuestRecipe's
// (quest_command_success_engine_test.go:80-93): the craft completes at once.
func forgeRecipe(t *testing.T, u *users.UserRecord) {
	t.Helper()
	crafting.RegisterRecipeForTest(&crafting.RecipeSpec{RecipeId: "t-bar", Name: "Test Bar", Skill: "smithing", Station: "forge",
		TimeRounds: 0, SuccessMessage: "You finish your work.",
		Ingredients: []crafting.RecipeIngredient{{ItemTag: "ore", Quantity: 1}}, Output: crafting.RecipeOutput{ItemId: 10001, Quantity: 1}})
	t.Cleanup(func() { crafting.UnregisterRecipeForTest("t-bar") })
	u.Character.KnownRecipes = map[string]int{"t-bar": 1}
}

// pressedLine is one pressable button Walk found and what its press gave.
type pressedLine struct {
	ref, line string
	dim       bool
	depth     int
}

// walkScene walks sc's deck and presses every item, returning the lines. The
// deck reports six characters a cell line, as the web client does (B24), so
// every label is shortened as a phone shows it.
func walkScene(t *testing.T, sc touchScene, user *users.UserRecord, room *rooms.Room) []pressedLine {
	t.Helper()
	deck := uprightDeck
	deck.CellChars = 6
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck, ScreenReader: sc.sr}
	var out []pressedLine
	buttons.Walk(ctx, func(v buttons.Visit) {
		require.LessOrEqual(t, v.Depth, buttons.MaxDepth, "%s: guard 4, at most three levels", sc.name)
		if v.Depth >= 2 {
			require.NotNil(t, v.Level.Back, "%s: guard 4, Back from the second level", sc.name)
		}
		if v.Level != nil {
			// Guard 7, labels (B5): no two items of one built level read alike.
			seen := map[string]bool{}
			for _, b := range v.Level.Items {
				require.False(t, seen[b.Label], "%s: guard 7, two items of one level both read %q", sc.name, b.Label)
				seen[b.Label] = true
			}
		}
		if sc.sr {
			require.False(t, v.Button.Long, "%s: D30, no long press for a screen reader", sc.name)
		}
		if v.Item == nil || v.Item.Opens || v.Root != buttons.RoleInteract {
			return
		}
		res := v.Press(false)
		require.True(t, res.OK, "%s: %q must press", sc.name, v.Item.Line)
		out = append(out, pressedLine{ref: v.Item.Ref, line: res.Line, dim: v.Item.Dim, depth: v.Depth})
	})
	return out
}

// namesRef reports whether line names ref as one of its words (a quoted
// two-word name counts as named).
func namesRef(line, ref string) bool {
	if ref == `` {
		return true
	}
	return strings.Contains(line, ` `+ref) || strings.Contains(line, ` "`+ref+`"`)
}

// runLine runs line as a button line and returns the queued messages.
func runLine(t *testing.T, user *users.UserRecord, line string) []string {
	t.Helper()
	events.DrainQueuedMessagesForTest(user.UserId)
	verb, rest := SplitInput(line)
	handled, err := TryCommand(verb, rest, user.UserId, events.CmdTyped|events.CmdButton)
	require.NoError(t, err, line)
	require.True(t, handled, line)
	return events.DrainQueuedMessagesForTest(user.UserId)
}

// Guard 1 (spec section 11, P20) and guard 4 with the real Interact: in each
// scene every pressable button resolves through the real press path to a
// line the parser takes (as a button line) that names the object the button
// showed (D17); the scene's own lines run without a refusal; no level is
// deeper than three and every second level has Back.
func TestTouchGuard_EveryInteractButtonRoundTrips(t *testing.T) {
	for _, sc := range touchScenes {
		t.Run(sc.name, func(t *testing.T) {
			t.Cleanup(seedAllRegistries())
			user, room := getTestUserAndRoom(t)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			if sc.setup != nil {
				sc.setup(t, user, room)
			}
			lines := walkScene(t, sc, user, room)
			require.NotEmpty(t, lines, "premise: the scene offers buttons")
			for _, l := range lines {
				require.True(t, isKnownButtonLine(user, room, l.line), "%q must be a line the parser accepts", l.line)
				require.True(t, namesRef(l.line, l.ref), "%q must name %q", l.line, l.ref)
			}
			for _, want := range sc.succeed {
				found := false
				for _, l := range lines {
					if l.line != want && !strings.HasPrefix(l.line, want) {
						continue
					}
					found = true
					for _, msg := range runLine(t, user, l.line) {
						require.False(t, isRefused(msg), "%s: %q was refused: %q", sc.name, l.line, msg)
					}
					break
				}
				require.True(t, found, "%s: premise: a button runs %q", sc.name, want)
			}
		})
	}
}

// Guard 1's stale half: in the two-corpse scene the older corpse is removed
// by index after the level was built; its button is stale and the other's
// still presses (D16).
func TestTouchGuard_ARemovedCorpsesButtonIsStale(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	sceneNamed(t, "two same-stem corpses, one removed").setup(t, user, room)
	gone, kept := room.Corpses[len(room.Corpses)-2].ShorthandId(), room.Corpses[len(room.Corpses)-1].ShorthandId()
	ctx := interactCtx(user, room)
	lv := buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false).Level
	var loot string
	for _, b := range lv.Items {
		if b.Label == "Loot" {
			loot = b.Id
		}
	}
	require.NotEmpty(t, loot, "premise: two lootable corpses give a Loot pick")
	pick := buttons.Open(ctx, loot, 2, false).Level
	ids := map[string]string{}
	for _, b := range pick.Items {
		ids[b.Aria] = b.Id
	}
	removeCorpseByIndex(room, gone)
	stale, live := 0, 0
	for _, id := range ids {
		if res := buttons.Press(ctx.Fresh(), id, false); res.OK {
			require.Contains(t, res.Line, kept)
			live++
		} else {
			stale++
		}
	}
	require.Equal(t, 1, stale, "the removed corpse's button is stale")
	require.Equal(t, 1, live)
}

// Guard 1's stay half: a three-item floor, Get's pick pressed twice. Each
// press runs, the level refreshes after its line (P1), and the second press
// takes the second item.
func TestTouchGuard_AThreeItemFloorPressedTwiceInAStayLevel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	swords := []items.Item{items.New(10001), items.New(10001), items.New(10001)}
	for _, s := range swords {
		room.AddItem(s, false)
	}
	t.Cleanup(func() {
		for _, s := range swords {
			room.RemoveItem(s, false)
		}
	})
	ctx := interactCtx(user, room)
	lv := buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false).Level
	var get string
	for _, b := range lv.Items {
		if b.Label == "Get" {
			get = b.Id
		}
	}
	pick := buttons.Open(ctx, get, 2, false).Level
	require.True(t, pick.Stay)
	for round := 0; round < 2; round++ {
		res := buttons.Press(ctx.Fresh(), pick.Items[0].Id, false)
		require.True(t, res.OK && res.Stay, "round %d", round)
		runLine(t, user, res.Line)
		buttons.NoteStay(user.UserId)
		refreshed, ok := buttons.RefreshStay(ctx.Fresh())
		require.True(t, ok)
		require.False(t, refreshed.Reset)
		pick = refreshed.Level
		require.Equal(t, 2, pick.Seq, "the refresh keeps the first seq (P1)")
	}
	require.Len(t, pick.Items, 2, "one sword left, and All")
}

// Guard 4 (spec: "added or removed"): one creature arriving or leaving moves
// no other item. Every Skeleton has something to say, so Talk is a pick.
func TestTouchGuard_ItemsKeepTheirCellsWhenACreatureComesOrGoes(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	addSkeleton(t, room, 101)
	talkative(t, 100, 101)
	ctx := interactCtx(user, room)
	// talkCells opens Interact, then Talk's pick, and maps each pick's line
	// (stable, unlike its "#N" label) to its cell.
	talkCells := func(seq int) map[string]int {
		top := buttons.Open(ctx.Fresh(), buttons.RoleId(user.UserId, buttons.RoleInteract), seq, false).Level
		var talk string
		for _, b := range top.Items {
			if b.Label == "Talk" {
				talk = b.Id
			}
		}
		require.NotEmpty(t, talk, "premise: two creatures give a Talk pick")
		pick := buttons.Open(ctx.Fresh(), talk, seq+1, false).Level
		out := map[string]int{}
		for _, b := range pick.Items {
			out[buttons.Press(ctx.Fresh(), b.Id, false).Line] = b.Cell
		}
		return out
	}
	before := talkCells(1)
	addSkeleton(t, room, 102)
	talkative(t, 102)
	after := talkCells(3)
	require.Len(t, after, 3, "premise: the third creature is offered")
	for line, cell := range before {
		require.Equal(t, cell, after[line], "%s kept its cell", line)
	}
	// The removal half: the middle Skeleton leaves. Its twins renumber
	// ("Skeleton #2" is now 102), and neither moves into the cell 101 left.
	room.RemoveMob(101)
	gone := talkCells(5)
	require.Len(t, gone, 2, "premise: two creatures are offered")
	require.NotContains(t, gone, "talk #101")
	for line, cell := range gone {
		require.Equal(t, after[line], cell, "%s kept its cell when another left", line)
	}
}

// sightScene is one of guard 5's cases: what it hides and from whom.
type sightScene struct {
	name   string
	setup  func(t *testing.T, user *users.UserRecord, room *rooms.Room)
	hidden []string // refs no button may name
	none   []string // action keys that must not show
	names  []string // words no label or aria anywhere on the deck may hold (review I5)
}

// deckWords is every label and aria the deck shows user: the top, every
// level Walk reaches, and each level's Back.
func deckWords(t *testing.T, user *users.UserRecord, room *rooms.Room) []string {
	t.Helper()
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	var out []string
	buttons.Walk(ctx, func(v buttons.Visit) {
		out = append(out, v.Button.Label, v.Button.Aria)
		if v.Level != nil && v.Level.Back != nil {
			out = append(out, v.Level.Back.Label, v.Level.Back.Aria)
		}
	})
	return out
}

// conceal hides c from anyone without see-hidden.
func concealChar(t *testing.T, c *characters.Character) {
	t.Helper()
	if c.Awareness == nil {
		c.Awareness = awareness.NewMachine()
	}
	r := state.TransitionReason{Trigger: "touch_guard"}
	require.NoError(t, c.Awareness.TransitionToConcealing(awareness.ConcealingData{}, r))
	c.Awareness.ResolveConcealment(true, r)
	require.True(t, c.IsHidden(), "premise: hidden")
}

// setLamp sets room's lamp and checks the sight it gives user. If the
// premise fails because the seeded room takes sky light, also set
// room.SkyLight to a pointer to 0 (3a-1's deckFixture does) and restore it.
func setLamp(t *testing.T, user *users.UserRecord, room *rooms.Room, lamp int, want messaging.SightDecision) {
	t.Helper()
	orig := room.Lamp
	t.Cleanup(func() { room.Lamp = orig })
	room.Lamp = rooms.LampPtr(lamp)
	require.Equal(t, want, messaging.ParticipantSight(user.Character, room), "premise: sight")
}

// Guard 5 (spec section 11) and P28 with the real Interact: what the player
// cannot see yields no button.
func TestTouchGuard_WhatCannotBeSeenYieldsNoButton(t *testing.T) {
	for _, sc := range []sightScene{
		{name: "a hidden creature", setup: func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			concealChar(t, &mobOf("#100").Character)
		}, hidden: []string{"#100"}, none: []string{"talk", "consider"}},
		{name: "a creature in the dark", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			setLamp(t, u, r, 0, messaging.SightNone)
		}, hidden: []string{"#100", "@2"}, none: []string{"talk", "consider", "give"}},
		{name: "a sneaking player", setup: func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			concealChar(t, users.GetByUserId(2).Character)
		}, hidden: []string{"@2"}, names: []string{"Bobrick"}},
		{name: "an NPC seen as a shape", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			talkative(t, 100)
			setLamp(t, u, r, 30, messaging.SightShapes)
		}, none: []string{"talk", "give", "steal"}, names: []string{"Skeleton", "Bobrick"}},
		{name: "a merchant in the dark", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			shopkeeper(t, r, 102, "Ana")
			setLamp(t, u, r, 30, messaging.SightShapes)
		}, none: []string{"shop"}, names: []string{"Ana"}},
		// R23 section, review C2: MerchantHere ignores perception, so a
		// hidden merchant in a lit room must not make Shop appear.
		{name: "a hidden merchant yields no Shop", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
			ana := shopkeeper(t, r, 102, "Ana")
			concealChar(t, &ana.Character)
		}, hidden: []string{"#102"}, none: []string{"shop"}, names: []string{"Ana"}},
		// Review I5: a concealed player shadowing the viewer. The viewer may
		// sense pursuit (actions.ShadowSenseRoll), but no button names who.
		{name: "a shadowing player", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			bob := users.GetByUserId(2)
			concealChar(t, bob.Character)
			res := actions.Shadow(actions.NewUserActorInRoom(bob, r), actions.ShadowOptions{TargetUserId: u.UserId})
			require.True(t, res.Succeeded, "premise: Bobrick shadows the viewer: %+v", res)
			t.Cleanup(func() { actions.DropShadow(bob.Character) })
		}, hidden: []string{"@2"}, none: []string{"give"}, names: []string{"Bobrick"}},
		// Review I5: an item on the floor the viewer has not found (added
		// hidden) gets no Get.
		{name: "an unseen item", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
			hid := items.New(10001)
			r.AddItem(hid, true)
			t.Cleanup(func() { r.RemoveItem(hid, true) })
		}, none: []string{"get"}, names: []string{"Iron Sword"}},
		{name: "a hidden exit", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			u.Character.SetSkill(string(skills.Skullduggery), 1)
			t.Cleanup(func() { u.Character.SetSkill(string(skills.Skullduggery), 0) })
			// Lockpicks, so Pick lock (and with it Open) would show for this
			// lock if the exit were not filtered (picklock's own gate, M3).
			carry(t, u, items.Item{ItemId: 90001, Spec: &items.ItemSpec{ItemId: 90001, Name: "lockpicks", Type: items.Lockpicks}})
			// Premise: the same thief at an ordinary locked exit gets Open, so
			// the hidden exit's missing Open is the secret filter's doing.
			r.Exits["east"] = exit.RoomExit{RoomId: 2, Lock: gamelock.Lock{Difficulty: 5}}
			require.Contains(t, interactItems(t, u, r), "open", "premise: an ordinary locked exit shows Open")
			delete(r.Exits, "east")
			addLockedSecretExit(t, r)
		}, none: []string{"open"}},
		{name: "a blinded player (P28)", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
			u.Character.Perception = characters.New().Perception
			require.NoError(t, u.Character.Perception.TransitionTo(perception.Blinded, state.TransitionReason{Trigger: "test"}))
			t.Cleanup(func() { u.Character.Perception = characters.New().Perception })
		}, hidden: []string{"#100", "@2"}, none: []string{"talk", "consider"}},
		{name: "a locked container's contents (P28)", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
			orig := r.Containers
			t.Cleanup(func() { r.Containers = orig })
			r.Containers = map[string]rooms.Container{"chest": {Lock: gamelock.Lock{Difficulty: 5}, Items: []items.Item{items.New(10001)}}}
		}, none: []string{"container"}},
		{name: "an invisible creature (P28, B30)", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
			addSkeleton(t, r, 101)
			concealChar(t, &mobOf("#101").Character)
		}, hidden: []string{"#101"}},
	} {
		t.Run(sc.name, func(t *testing.T) {
			t.Cleanup(seedAllRegistries())
			user, room := getTestUserAndRoom(t)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			sc.setup(t, user, room)
			top := interactItems(t, user, room)
			for _, k := range sc.none {
				require.NotContains(t, top, k, "%s: no %s button", sc.name, k)
			}
			for _, l := range walkScene(t, touchScene{name: sc.name}, user, room) {
				for _, ref := range sc.hidden {
					require.False(t, namesRef(l.line, ref) && strings.Contains(l.line, ref), "%s: %q names %s", sc.name, l.line, ref)
				}
			}
			for _, w := range deckWords(t, user, room) {
				for _, n := range sc.names {
					require.NotContains(t, w, n, "%s: a label or aria names %s", sc.name, n)
				}
			}
		})
	}
}

// Guard 5, owner ruling R22: asleep, Interact's cell is empty, nothing
// opens, a level opened before sleep is refused, and the deck names no one.
func TestTouchGuard_ASleeperSeesNoInteract(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	talkative(t, 100)
	awake := buttons.Open(interactCtx(user, room), buttons.RoleId(user.UserId, buttons.RoleInteract), 1, false)
	require.False(t, awake.Reset, "premise: awake, Interact opens")
	require.NotEmpty(t, awake.Level.Items, "premise: the level has items")

	putAsleep(t, user)
	ctx := interactCtx(user, room)
	for _, b := range buttons.BuildTop(ctx).Top {
		require.NotEqual(t, "Interact", b.Aria, "no Interact button asleep")
	}
	require.True(t, buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleInteract), 2, false).Reset, "nothing opens asleep")
	require.False(t, buttons.Press(ctx, awake.Level.Items[0].Id, false).OK, "a level opened awake is refused asleep")
	for _, w := range deckWords(t, user, room) {
		require.NotContains(t, w, "Skeleton", "asleep, the deck names no one")
		require.NotContains(t, w, "Bobrick", "asleep, the deck names no one")
	}
}

// P28: a corpse below full sight still has Corpse (Assess at a shape), and
// its label is the hidden name.
func TestTouchGuard_ACorpseBelowFullSightKeepsAssess(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	orig := room.Corpses
	t.Cleanup(func() { room.Corpses = orig })
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}})
	setLamp(t, user, room, 30, messaging.SightShapes)
	acts := interactItems(t, user, room, "corpse")
	require.Contains(t, acts, "assess")
}

// Guard 5, decision B40: at shapes Consider lists every figure, a player
// and a creature alike, as "Figure #N" in VisibleLabels' one numbering
// (aimFigures' order, the order typed "2.figure" counts), so the list does
// not tell which figure is the player.
func TestTouchGuard_ConsiderAtShapesDoesNotTellAPlayerFromACreature(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	setLamp(t, user, room, 30, messaging.SightShapes)
	require.True(t, interactItems(t, user, room)["consider"].Opens, "premise: Bobrick and the Skeleton are two figures")
	pick := interactItems(t, user, room, "consider")
	require.Len(t, pick, 2, "the player is listed with the creature")
	words := []string{}
	for _, it := range pick {
		words = append(words, it.Label, it.Aria)
		require.Equal(t, messaging.SightShapes, it.Need, "one need for a player and a creature")
		require.False(t, it.Dim, "neither is marked")
	}
	require.ElementsMatch(t, []string{"Figure #1", "Consider Figure #1", "Figure #2", "Consider Figure #2"}, words)
}

// Guard 5, decision B41 (review M1): below full sight a creature's corpse and
// a player's corpse show the same rows (Loot, Assess, Salvage), so the deck
// does not tell whose corpse it is; at clear sight the player's corpse has
// neither Loot nor Salvage (D1).
func TestTouchGuard_CorpseRowsAtShapesDoNotTellWhoseCorpse(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	orig := room.Corpses
	t.Cleanup(func() { room.Corpses = orig })
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}, Loot: rooms.Container{Gold: 5}})
	room.AddCorpse(rooms.Corpse{UserId: 2, Character: characters.Character{Name: "Bobrick"}, Loot: rooms.Container{Gold: 5}})
	mob, pc := room.Corpses[len(room.Corpses)-2].ShorthandId(), room.Corpses[len(room.Corpses)-1].ShorthandId()
	require.NotContains(t, interactItems(t, user, room, "corpse", pc), "salvage", "premise: lit, the player's corpse has no Salvage")
	setLamp(t, user, room, 30, messaging.SightShapes)
	require.ElementsMatch(t, keysOf(t, user, room, "corpse", mob), keysOf(t, user, room, "corpse", pc), "the same rows for both")
	loot := interactItems(t, user, room, "loot")
	require.Contains(t, loot, mob)
	require.Contains(t, loot, pc, "Loot lists both, as typed loot takes from either")
	for _, w := range deckWords(t, user, room) {
		require.NotContains(t, w, "Bobrick")
		require.NotContains(t, w, "Skeleton")
	}
}

// refPattern finds the id forms a line names (D17).
var refPattern = regexp.MustCompile(`[#@]\d+|corpse!\d+|![0-9]+:[0-9a-f-]+`)

// lineViolations is the Line press-time guard (3a-1's final review): every
// registered role or shortcut provider whose face presses (does not open)
// must refuse once the object its line names has left.
func lineViolations(t *testing.T, ctx *buttons.Context, hide func(ref string)) []string {
	t.Helper()
	var out []string
	for slot, p := range buttons.Providers() {
		face, ok := p.Face(ctx)
		if !ok || face.Opens {
			continue
		}
		line, ok := p.Line(ctx, false)
		if !ok {
			continue
		}
		for _, ref := range refPattern.FindAllString(line, -1) {
			hide(ref)
			if again, ok := p.Line(ctx.Fresh(), false); ok && strings.Contains(again, ref) {
				out = append(out, slot+": "+again)
			}
		}
	}
	return out
}

// The Line contract (provider.go): no registered provider runs a line at
// an object that has gone. 3a-2 registers none that presses, so this holds
// for every later provider the moment it registers.
func TestTouchGuard_ProvidersCheckTheirObjectAtPressTime(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	hide := func(ref string) { room.RemoveMob(100) }
	require.Empty(t, lineViolations(t, interactCtx(user, room), hide))
}

// The Line guard can fail: a provider that attacks #100 whatever is there.
func TestTouchGuard_TheLineGuardCanFail(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(buttons.RegisterForTest(attackProbe("attack #100")))
	hide := func(ref string) { room.RemoveMob(100) }
	require.NotEmpty(t, lineViolations(t, interactCtx(user, room), hide))
}
```

Add the helper `addLockedSecretExit` (check first how 3a-1's `exitsFixture` or `deckFixture` declares a secret exit: `exit.RoomExit{RoomId: 2, Secret: true, Lock: gamelock.Lock{Difficulty: 5}}`):

```go
// addLockedSecretExit adds an unfound, locked secret exit west of room.
func addLockedSecretExit(t *testing.T, room *rooms.Room) {
	t.Helper()
	room.Exits["west"] = exit.RoomExit{RoomId: 2, Secret: true, Lock: gamelock.Lock{Difficulty: 5}}
	t.Cleanup(func() { delete(room.Exits, "west") })
}
```

(Add `exit` and `actions` to the imports. Tests find a scene by name (`sceneNamed`), never by index. Check first: `actions.NewUserActorInRoom(u, room) Actor` (`internal/actions/actor_user.go:30`), `actions.ShadowOptions{TargetUserId}` and `actions.DropShadow(c)` (`shadow.go:35-38, 234`); `Shadow` needs the shadower hidden (`shadow.go:60-66`), which `concealChar` does. If `res.Succeeded` is false in the seeded registries (a cooldown or the Shadowing condition 87 missing from the test conditions), seed what it names, never drop the case. `room.AddItem(item, stash bool)` (`internal/rooms/rooms.go:1497`) puts a stashed item where a search finds it and `VisibleHere`'s floor list does not; confirm with `grep -n "Stash" internal/actions/visible_here.go` (no hit means the floor list never reads the stash) and, if VisibleHere does list stashed items, pick the game's own hidden-item state instead.)

- [ ] **Step 2: Replace the probe guards**

Edit `internal/usercommands/button_home_guard_test.go`: delete the line `t.Cleanup(buttons.RegisterForTest(lookAtEverything()))` at its three sites (lines 91, 107 and 120); the real Interact now fills the slot. `TestButtons_OneHomeGuardRefusesAShortcutItemWithNoKind` (line 138, `interact := lookAtEverything()`) builds its own Interact from the probe to add a bad shortcut item: keep it and keep `lookAtEverything` for it; it replaces the real Interact for that test only. Update `lookAtEverything`'s doc comment (`button_roundtrip_test.go:136-138`): "a stand-in Interact for the guard 6 can-fail test; the real provider (touch_interact.go) is what guards 1, 4, 5 and 6 walk". Then delete `TestButtons_EveryInteractItemRoundTripsToTheObjectItShowed` (198-262) and `requireNames` (171-196, used only at 245). Keep `attackProbe`, `removeCorpseByIndex` and `isRefused`, which the new guards call. `grep -n "lookAtEverything" internal/usercommands/*_test.go` must then list exactly its definition and line 138.

- [ ] **Step 3: Run the guards**

Run: `go test ./internal/usercommands/ -run 'TestTouchGuard_|TestButtons_' -count=1 -v 2>&1 | tail -60`
Expected: every test `PASS`. Where a scene's `succeed` line is refused for a reason the scene does not set up (for example `talk #100` printing a "has nothing to say" line styled as a refusal, or `forage` refused by a cooldown the seed sets), fix the scene's setup, never the assertion; if the refusal is the game's correct answer to that fixture, drop the prefix from `succeed` and say why in a comment on the scene.

- [ ] **Step 4: Sabotage**

(a) In `talkThings` change `s.things(actions.VisibleCreature, messaging.SightFull)` to `s.things(actions.VisibleCreature, messaging.SightShapes)`. Run step 3: "an NPC seen as a shape" FAILS (`no talk button`: the provider's level now offers Talk at a shape; `interactItems` reads the provider directly, so `buildLevel`'s sight filter cannot mask it). Changing `Need` in `talkItem` or `talkLevel` would not go red: `talkThings` already filters at clear sight. Restore.
(b) In `pick` change `Key: th.Ref` to `Key: l` (cells kept by label). Run: `TestTouchGuard_ItemsKeepTheirCellsWhenACreatureComesOrGoes` FAILS on its removal half (`talk #102 kept its cell when another left`: once 101 leaves, 102 takes the label "Skeleton #2" and with it 101's cell). The arrival half alone could not catch it, because a third twin leaves the first two labels as they were. Restore.
(c) In `lockTargets` drop the `KnownExitsAt` loop's secret filter by replacing `rooms.KnownExitsAt(s.room, s.user.Character, s.seen.Sight).Exits` with a loop over `s.room.Exits` (names and exits). Run: "a hidden exit" FAILS (`no open button`: the thief carries lockpicks, so Pick lock shows for the secret lock; the scene's premise already showed Open for an ordinary locked exit). Restore.
(d) In `VisibleLabels`' figure case, after `label = figureLabel`, add a leak: `if m := mobs.GetInstance(100); m != nil && th.Ref == "#100" { label = m.Character.Name }` (import `mobs` for the sabotage). Run: "an NPC seen as a shape" FAILS (`a label or aria names Skeleton`), which proves the names check can fail. Restore.
(e) In `cellShown` (buttons) add `|| state == StateAsleep` to the `RoleInteract` case. Run: `TestTouchGuard_ASleeperSeesNoInteract` FAILS. Restore.
(f) In `considerThings` delete the `case th.Kind == actions.VisiblePlayer ...` branch. Run: `TestTouchGuard_ConsiderAtShapesDoesNotTellAPlayerFromACreature` FAILS (`premise: ... two figures`: Consider acts at once on the Skeleton alone, which tells the player which figure is the creature). Restore.
(g) In `creatureCorpse` (Task 7) change `return c.MobId > 0 || s.seen.Sight != messaging.SightFull` to `return c.MobId > 0`. Run: `TestTouchGuard_CorpseRowsAtShapesDoNotTellWhoseCorpse` FAILS. Restore.
(h) In `distinctLabels` (buttons, Task 3) change `if number(func(place, _ int) int { return place + 1 }) {` to `if false {`. Run: `TestTouchGuard_EveryInteractButtonRoundTrips/two_swords_on_the_floor` FAILS (`guard 7, two items of one level both read`). Restore and re-run step 3: `ok`.

- [ ] **Step 5: Guards, lint, commit**

```bash
git add internal/usercommands/touch_interact_guard_test.go internal/usercommands/button_roundtrip_test.go internal/usercommands/button_home_guard_test.go
git commit -F - <<'EOF'
test(usercommands): guards 1, 4, 5 and 6 on the real Interact (#779)

The spec's fixtures this plan owns walk the real provider: every button's
line parses as a button line and names its object, the scene's own lines
run (craft at a stocked forge among them), a removed corpse's button is
stale, a stay level pressed twice takes two items, cells hold when a
creature comes, and nothing unseen gets a button or a name (P28, a
shadowing player, an unseen item, a hidden merchant; asleep, no Interact
at all, R22). A guard holds every pressing provider to the Line contract.
The lookAtEverything probe now serves only guard 6's can-fail test.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 12: Guard 9 with the real provider; guard 7's label half

**Files:**
- Modify: `modules/gmcp/gmcp.ButtonsCost_test.go` (`costSides`, 52-66)
- Create: `internal/guards/touch_label_guard_test.go`

- [ ] **Step 1: Guard 9 measures the real Interact at the client's cell width**

Edit `modules/gmcp/gmcp.ButtonsCost_test.go`, old:

```go
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	check = func() { roomExitsDue(viewer) }
```

New:

```go
	// The real Interact (registered at init, plan 3a-2) on a deck that
	// reports six characters a cell line, so every face label is shortened
	// each round as the client's would be (owner 2026-11-28: allocations at
	// 2x, time at 4x).
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	check = func() { roomExitsDue(viewer) }
```

(Add `connections` to the imports. Update `costSides`' doc comment: "the real Interact and a provider that reads VisibleHere as Attack's dim will".)

- [ ] **Step 2: Run guard 9**

Run: `go test ./modules/gmcp/ -run 'TestButtonsWatch_' -count=1 -v 2>&1 | grep -E "allocs/op|bytes/op|ratio|ok|FAIL"`
Expected: `ok`, both allocation ratios at most 2.00, the time ratio at most 4.0. Record the three ratios for the PR body. If allocations exceed 2x, the cause is `ShortLabel` on the Interact face each round: make `providerButton` cache the last `(label, cellChars)` to short label pair per slot under `providersMu`'s sibling, then re-measure; never raise the bound.

- [ ] **Step 3: Write guard 7's label half**

Create `internal/guards/touch_label_guard_test.go`:

```go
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
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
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
	require.Empty(t, labelProblems(labels, touchCellChars, buttons.ShortLabel))
	require.Empty(t, twinClashes(names, touchCellChars, buttons.ShortLabel))
}

// The label guard can fail: an unshortened label runs over, and a
// shortener that drops the ordinal makes twins read alike.
func TestTouchLabels_CanFail(t *testing.T) {
	keep := func(l string, _ int) string { return l }
	require.Equal(t, []string{"Interact: Interact"}, labelProblems([]string{"Interact"}, touchCellChars, keep))
	cut := func(l string, n int) string { return l[:min(len(l), n)] }
	require.NotEmpty(t, twinClashes([]string{"Gate Guard"}, touchCellChars, cut))
}
```

Two different names can still shorten alike ("Rusty Iron Sword" and "Rusty Iron Shield" both read `Rusty`/`Iron…` at six). This data-wide check holds twins; the built-level half of guard 7, that no two items of one built level show the same label, runs where levels are built: `buildLevel`'s `distinctLabels` numbers any clash (Task 3, `TestLevels_TwoItemsNeverShowTheSameLabel`), and Task 11's `walkScene` asserts it on every level of every scene at six characters a cell line, a scene with two swords of one name included (decision B5).

- [ ] **Step 4: Run it**

Run: `go test ./internal/guards/ -run 'TestTouchLabels' -count=1 -v 2>&1 | tail -8`
Expected: `PASS` twice (the guards' `TestMain` runs from the repo root, F43 of 3a-1).

- [ ] **Step 5: Sabotage**

(a) In `labelWrap` change `cellChars-1` in the split loop to `cellChars+1`. Run step 4: `TestTouchLabels_EveryShippedNameFitsItsCell` FAILS listing names. Restore.
(b) In `shippedNames` change `if dir == "mobs" {` to `if dir == "zzz" {`. Run step 4: FAILS (`mobs contributed 0 names`), the fact review's regex trap caught. Restore and re-run: `ok`.

- [ ] **Step 6: Guards, lint, commit**

```bash
git add modules/gmcp/gmcp.ButtonsCost_test.go internal/guards/touch_label_guard_test.go
git commit -F - <<'EOF'
test: guard 9 on the real Interact; guard 7's labels across the data (#779)

The cost guard now measures the real provider on a deck reporting six
characters a cell line (allocations at 2x, time at 4x, owner 2026-11-28).
Every shipped spell, recipe, item and mob name (mob names read from
under character:), and the deck's composite labels, fit two lines of the
cell once shortened, and twins in one level read apart (P18).

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 13: Coverage: the 26 rows get their built homes

**Files:**
- Modify: `internal/buttons/coverage.yaml`

- [ ] **Step 1: Drop the pending plan from each built row**

For each row below, Edit old `    home: "<home>"` followed by the line `    plan: "3a-2"` into new `    home: "<new home>"` (the plan line goes):

| Verb | Old home | New home |
|---|---|---|
| appraise | `Interact > Shop > Appraise` | same |
| assess | `Interact > Corpse > Assess` | same |
| bank | `Interact > Bank` | same |
| buy | `Interact > Shop > Buy` | `Interact > Shop > Buy (the room's one merchant, owner 2026-11-28)` |
| consider | `Interact > Consider` | same |
| craft | `Interact > Craft` | same |
| defuse | `Interact > Open (a trapped exit or container)` | `Interact > Open > Defuse (Skullduggery 3 and a disarm kit, on any locked lock)` |
| disenchant | `Interact > Craft (at an enchanting circle)` | `Interact > Craft > Disenchant (at an enchanting circle)` |
| forage | `Interact > Forage` | same |
| get | `Interact > Get` | `Interact > Get (and a container's contents)` |
| give | `Interact > Give` | same |
| list | `Interact > Shop > List` | same |
| lock | `Interact > Open > Lock (an unlocked door you hold the key to; owner 2026-11-27)` | same |
| look | `Interact > Look` | same |
| loot | `Interact > Loot` | same |
| offer | `Interact > Shop > Offer` | same |
| picklock | `Interact > Open > Pick lock` | `Interact > Open > Pick lock (with lockpicks)` |
| plant | `Interact > Plant` | same |
| salvage | `Interact > Corpse > Salvage` | same |
| search | `Interact > Search` | same |
| sell | `Interact > Shop > Sell` | same |
| steal | `Interact > Steal` | same |
| storage | `Interact > Storage` | `Interact > Storage > List` |
| stow | `Interact > Storage > Stow` | same |
| talk | `Interact > Talk` | same |
| unlock | `Interact > Open (your key)` | `Interact > Open > Unlock (your key)` |

- [ ] **Step 2: Check none is left pending**

Run on its own (`grep -c` exits 1 at zero, so never chain it): `grep -c 'plan: "3a-2"' internal/buttons/coverage.yaml`
Expected: `0`.

- [ ] **Step 3: Run guard 2**

Run: `go test ./internal/guards/ -run 'TestTouchCoverage' -count=1`
Expected: `ok`.

- [ ] **Step 4: Sabotage**

Put back `    plan: "3z"` under the `look` row. Run step 3: `TestTouchCoverage_EveryPlayerCommandHasOneRow` FAILS (`plan "3z" is not a touch plan`). Remove the line and re-run: `ok`. (That archiving this plan fails a row still pending `3a-2` is held by `TestTouchCoverage_CanFail`; this plan's file name contains `touch-command-bar-3a2-`, 3a-1's decision A15.)

- [ ] **Step 5: Commit**

```bash
git add internal/buttons/coverage.yaml
git commit -F - <<'EOF'
docs(buttons): the 26 Interact rows have their built homes (#779)

Every row that waited on plan 3a-2 now names its built place on the deck,
so archiving this plan leaves guard 2 green.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 14: Client: the 5x3 sideways column (R19, D37) and guard 7's size matrix

**Files:**
- Modify: `_datafiles/html/public/static/js/touchdeck.js` (66-98, exports)
- Modify: `_datafiles/html/public/static/css/dashboard.css` (the sideways media block, 1464-1486; the Map cap, 1439-1447)
- Modify: `tools/jstest/touchdeck.test.js` (72-75), `tools/jstest/touchdeck-menu-map.test.js` (52-84), `tools/jstest/touch-targets.test.js` (32-36, 42-90, 100-105, 120-140), `tools/jstest/dashboard-deck.test.js` (296)

- [ ] **Step 1: Write the failing tests**

Edit `tools/jstest/touchdeck.test.js`, old:

```js
var side = TD.shape(0, 232, true, true);
check('a phone on its side: a side column, four rows of three', [side.rows, side.cols, side.side], [4, 3, true]);
check('a phone on its side with 232px: 48px', side.button, 48);
var sideShort = TD.shape(0, 220, true, true);
check('a phone on its side with 220px: 44px and it fits', [sideShort.button, sideShort.height <= 220], [44, true]);
```

New:

```js
// R19, D37: five rows of three; the fit counts the deck's 2px rule and the
// slot's two 1px borders (TD.SIDE_EDGES).
var side = TD.shape(0, 292, true, true);
check('a phone on its side: a side column, five rows of three', [side.rows, side.cols, side.side], [5, 3, true]);
check('a phone on its side with 292px (a Samsung at 780x304): 48px, flush', side.button, 48);
check('292px is exactly 48px with its edges', side.height + TD.SIDE_EDGES, 292);
var sideShort = TD.shape(0, 280, true, true);
check('a phone on its side with 280px: 44px and it fits', [sideShort.button, sideShort.height + TD.SIDE_EDGES <= 280], [44, true]);
var sideTiny = TD.shape(0, 250, true, true);
check('below 260px the buttons stay 44px (the column scrolls, D37)', sideTiny.button, 44);
```

Edit `tools/jstest/touchdeck-menu-map.test.js`: replace the block from `var top = TD.cells(TD.moves(tower, ''), SIDE, 'top', 0);` through the check `'the upright deck keeps More in its last slot (plan 2b)'` with:

```js
function fill(n, k) { var a = []; for (var i = 0; i < n; i++) a.push(k); return a; }
var top = TD.cells(TD.moves(tower, ''), SIDE, 'top', 0);
check('R19: the T, the exits button under it, Menu bottom right of fifteen',
    kinds(top), ['up', 'north', 'down', 'west', 'south', 'east', 'other'].concat(fill(7, 'empty'), ['menu']));
check('before the first Room.Info only Menu shows',
    kinds(TD.cells(TD.moves(null, ''), SIDE, 'top', 0)), fill(14, 'empty').concat(['menu']));
check('in the dark Menu stays',
    kinds(TD.cells(TD.moves(room({}, { dark: true }), ''), SIDE, 'top', 0))[14], 'menu');
check('upright, no Menu anywhere', kinds(TD.cells(TD.moves(tower, ''), PHONE, 'top', 0)).indexOf('menu'), -1);

// The exits list in the side column: 14 slots, Back first, Menu kept last.
function doors(letters) { var o = {}; letters.split('').forEach(function (ch, i) { o['door' + ch] = e('named', 'x' + i); }); return o; }
check('thirteen exits fit: Back, thirteen, Menu',
    kinds(TD.cells(TD.moves(room(doors('abcdefghijklm')), ''), SIDE, 'exits', 0)), ['back'].concat(fill(13, 'exit'), ['menu']));
var m14 = TD.moves(room(doors('abcdefghijklmn')), '');
check('fourteen exits overflow: Back, twelve, More, Menu',
    kinds(TD.cells(m14, SIDE, 'exits', 0)), ['back'].concat(fill(12, 'exit'), ['more', 'menu']));
check('fourteen exits, page two: the last two, More, Menu',
    kinds(TD.cells(m14, SIDE, 'exits', 1)), ['back', 'exit', 'exit'].concat(fill(10, 'empty'), ['more', 'menu']));
var big = TD.moves(room(doors('abcdefghijkl')), '');
check('the upright deck keeps More in its last slot (plan 2b)',
    kinds(TD.cells(big, PHONE, 'exits', 0)).slice(-1), ['more']);
```

(`SIDE` stays `TD.shape(0, 300, true, true)`: 292 fits 300, so 48px and the Map tab checks keep their numbers.)

Edit `tools/jstest/touch-targets.test.js`: in `problems`, old:

```js
    var bigFits = s.side ? span(s.rows, TD.BTN, TD.GAP) <= boxH : span(s.cols, TD.BTN, TD.GAP) <= boxW;
    if (!big && !(small && !bigFits)) out.push(s.button + 'px buttons with ' + s.gap + 'px gaps');
    if (!s.side && s.width > boxW) out.push(s.width + 'px wide in a ' + boxW + 'px box');
    if (s.side && s.height > boxH) out.push(s.height + 'px tall in a ' + boxH + 'px box');
```

New:

```js
    // D37: the side column's fit counts the deck's 2px rule and the slot's
    // two 1px borders.
    var bigFits = s.side ? span(s.rows, TD.BTN, TD.GAP) + TD.SIDE_EDGES <= boxH : span(s.cols, TD.BTN, TD.GAP) <= boxW;
    if (!big && !(small && !bigFits)) out.push(s.button + 'px buttons with ' + s.gap + 'px gaps');
    if (!s.side && s.width > boxW) out.push(s.width + 'px wide in a ' + boxW + 'px box');
    if (s.side && s.height + TD.SIDE_EDGES > boxH) out.push((s.height + TD.SIDE_EDGES) + 'px tall in a ' + boxH + 'px box');
```

In `MATRIX` (nine sizes today, `touch-targets.test.js:54-64`), after `['phone on its side', 800, 360],` add (eleven):

```js
    ['phone on its side, 304px tall', 800, 304],
    ['Samsung on its side with Chrome bars (F41)', 780, 304],
```

**The Map tab at 304px (fact review).** The Map card body today is `floor(0.45 * h) - CARD_CUT - MAP_TITLE` (`touch-targets.test.js:32-34, 84`): at h 304 that is 136 - 2 - 42 = **92px**. The sideways Map tab is `mapShape` 2x4 at the deck's size (`touchdeck.js:106-108`, no padding): 2*48 + 8 = 104px, plus `MAP_TOP` 8 = **112px** at 48px, and 2*44 + 5 + 8 = 101px at 44px. Both overflow 92, so the two new sizes fail the Map check as drafted. At 800x360 the body is 162 - 44 = 118, which fits 112. Fix the layout, not the sizes (a Samsung sideways in Chrome is 780x304, Malia's own S21): give the Map card a floor of the Map tab's height, `MAP_CARD_MIN` = 112 + CARD_CUT 2 + MAP_TITLE 42 = **156px**, so on a short sideways phone the Map card takes 156px instead of 45% (at 304, 156 is 51% of the screen; at 360 and taller 45% is already more, so nothing else changes). Decision B35.

In `touch-targets.test.js`, after `var MAP_MIN = 120;` add:

```js
// The Map card never drops below the Map tab's two rows at 48px, plus the
// space above them, its title bar and the cut (dashboard.css, the phone
// block's #dash-drawer:has(#panel-map) cap): 2*48 + 8 + 8 + 42 + 2.
var MAP_CARD_MIN = 156;
```

and change the card body line, old:

```js
        var cardBody = Math.floor(0.45 * h) - CARD_CUT - MAP_TITLE;
```

New:

```js
        var cardBody = Math.max(Math.floor(0.45 * h), MAP_CARD_MIN) - CARD_CUT - MAP_TITLE;
```

and after the `MAP_RIGHT` stylesheet check add:

```js
check('MAP_CARD_MIN is the floor dashboard.css gives the Map card',
    new RegExp('#dash-drawer:has\\(#panel-map\\) \\{ --drawer-cap: max\\(80px, 45vh, ' + MAP_CARD_MIN + 'px\\)').test(css));
```

(The existing check `the Map guard fails three rows in a sideways card` at 360 keeps its own `Math.floor(0.45 * 360)` arithmetic, 162 > 156, so it is unchanged.)

After the `var tight = ...` line add a check that the client's spacing constant is the stylesheet's (`check` in this file takes `(name, ok)`):

```js
check('touchdeck.js SMALL_SPACING is the stylesheet\'s small letter spacing', TD.SMALL_SPACING === tight);
```

- [ ] **Step 2: Run them to see them fail**

Run: `node tools/jstest/touchdeck.test.js; node tools/jstest/touchdeck-menu-map.test.js; node tools/jstest/touch-targets.test.js`
Expected: FAIL lines for five rows (`[4,3,true]`), `TD.SIDE_EDGES` undefined (`NaN`), the 15-cell kinds, and `SMALL_SPACING`.

- [ ] **Step 3: Five rows, the edges, the spacing constant**

Edit `_datafiles/html/public/static/js/touchdeck.js`, old:

```js
    var BTN = 48, GAP = 8, SMALL_BTN = 44, SMALL_GAP = 5, PAD = 8;
    var ROWS = 2, PHONE_COLS = 6, SIDE_ROWS = 4, SIDE_COLS = 3;
```

New:

```js
    var BTN = 48, GAP = 8, SMALL_BTN = 44, SMALL_GAP = 5, PAD = 8;
    // R19: the sideways side column is five rows of three, the upright
    // phone's buttons plus row 5 (two shortcut cells and Menu).
    var ROWS = 2, PHONE_COLS = 6, SIDE_ROWS = 5, SIDE_COLS = 3;
    // D37: the side column's fit counts the deck's 2px top rule and the
    // slot's two 1px borders (dashboard.css), which the fit once left out.
    var SIDE_EDGES = 4;
    // The small size's letter spacing (dashboard.css .deck-grid.deck-small
    // .deck-name); touch-targets.test.js checks the two agree.
    var SMALL_SPACING = -0.5;
```

Edit, old:

```js
        if (sideways) {
            var tall = span(SIDE_ROWS, BTN, GAP) <= boxH;
```

New:

```js
        if (sideways) {
            // 48px with 8px gaps where they fit, else 44px with 5px (D37);
            // never smaller: below that the column scrolls (dashboard.css).
            var tall = span(SIDE_ROWS, BTN, GAP) + SIDE_EDGES <= boxH;
```

Update `shape`'s comment: "a side column beside the game, five rows of three (R19), whose last slot is Menu". In the exports, old `BTN: BTN, GAP: GAP, SMALL_BTN: SMALL_BTN, SMALL_GAP: SMALL_GAP, PAD: PAD` new `BTN: BTN, GAP: GAP, SMALL_BTN: SMALL_BTN, SMALL_GAP: SMALL_GAP, PAD: PAD, SIDE_EDGES: SIDE_EDGES, SMALL_SPACING: SMALL_SPACING`.

- [ ] **Step 4: The column scrolls below 260px**

Edit `_datafiles/html/public/static/css/dashboard.css`, in the sideways media block, old:

```css
    grid-column: 2; grid-row: 1 / span 2;
    align-self: start;
    margin-top: 0;
    border-width: 1px;
    border-radius: 6px;
  }
```

New:

```css
    grid-column: 2; grid-row: 1 / span 2;
    align-self: start;
    margin-top: 0;
    border-width: 1px;
    border-radius: 6px;
    /* D37: five rows of 44px need 260px with the rule and borders; on a
       shorter screen the column scrolls rather than shrink its buttons. */
    max-height: 100%;
    overflow-y: auto;
  }
```

Also update the comment above the block: "(roadmap, Devices; five rows of three, R19, touchdeck.js shape)".

In the phone block's Map cap (`dashboard.css:1439-1447`), old:

```css
  html:not(.layout-column):not(.keyboard-open) #dash-drawer:has(#panel-map) { --drawer-cap: max(80px, 45vh); }
  @supports (height: 1dvh) {
    html:not(.layout-column):not(.keyboard-open) #dash-drawer:has(#panel-map) { --drawer-cap: max(80px, 45dvh); }
  }
```

New:

```css
  /* Never below 156px: the Map tab's two rows of 48px buttons, the 8px
     above them, the title bar and the cut (touch-targets.test.js
     MAP_CARD_MIN), so a sideways phone 304px tall still fits them (B35). */
  html:not(.layout-column):not(.keyboard-open) #dash-drawer:has(#panel-map) { --drawer-cap: max(80px, 45vh, 156px); }
  @supports (height: 1dvh) {
    html:not(.layout-column):not(.keyboard-open) #dash-drawer:has(#panel-map) { --drawer-cap: max(80px, 45dvh, 156px); }
  }
```

(`80px` stays: it is below 156 and now inert, but removing it is not this plan's change.)

In `tools/jstest/dashboard-deck.test.js:295-296`, the Menu index moves with the fifteen-cell column, old:

```js
check('Menu is the side column\'s last slot', menuAt, 11);
```

New:

```js
check('Menu is the side column\'s last slot (fifteen cells, R19)', menuAt, 14);
```

- [ ] **Step 5: Run the client tests**

Run each, expecting `ok` lines only and exit 0:
`node tools/jstest/touchdeck.test.js`, `node tools/jstest/touchdeck-menu-map.test.js`, `node tools/jstest/touch-targets.test.js`, `node tools/jstest/touchdeck-moves.test.js`, `node tools/jstest/dashboard-deck.test.js`, `node tools/webclient-tests/touch-frame.js`, `node --check _datafiles/html/public/static/js/touchdeck.js`.

- [ ] **Step 6: Sabotage**

(a) Set `SIDE_EDGES = 0`. Run `node tools/jstest/touchdeck.test.js`: `292px is exactly 48px with its edges` FAILS (and `a phone on its side with 280px: 44px` gets 48px). Restore.
(b) Set `MAP_CARD_MIN = 0` in `touch-targets.test.js`. Run it: both 304px `Map tab` lines FAIL (`112px tall in a 92px Map card`) and the stylesheet check FAILS. Restore and re-run: `ok`.

- [ ] **Step 7: Commit**

```bash
git add _datafiles/html/public/static/js/touchdeck.js _datafiles/html/public/static/css/dashboard.css tools/jstest/touchdeck.test.js tools/jstest/touchdeck-menu-map.test.js tools/jstest/touch-targets.test.js tools/jstest/dashboard-deck.test.js
git commit -F - <<'EOF'
feat(webclient): the sideways side column is five rows of three (#779 R19)

It holds the same buttons as the upright deck, with row 5 for two
shortcut cells and Menu. The fit counts the deck's rule and borders: a
Samsung at 780x304 gets 48px flush; shorter screens get 44px and the
column scrolls (D37). Guard 7's matrix adds 800x304 and 780x304, and the
Map card keeps at least 156px so the Map tab's two rows fit at 304px.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 15: Client: the deck report (D40, P18)

**Files:**
- Modify: `_datafiles/html/public/static/js/touchdeck.js` (new functions after `barsStayAfterPick`; exports)
- Modify: `_datafiles/html/public/static/js/dashboard.js` (state fields 160-174; `applyDeck` 748-790; `setDeckSender` 841-847; new methods)
- Modify: `tools/jstest/dashboard-deck.test.js` (new cases at the end, before `process.exit`)

- [ ] **Step 1: Write the failing tests**

Create the pure checks at the top of a new file `tools/jstest/touchdeck-buttons.test.js` (Task 16 adds to it):

```js
// touchdeck-buttons.test.js: guard 8 of touch arc spec 3 (#779, plan
// 3a-2): the deck report, the protocol state of section 6, the server's
// cells and levels, paging and the finger-down patch. Pure functions of
// touchdeck.js.
//
// Run:  node tools/jstest/touchdeck-buttons.test.js
'use strict';

var path = require('path');
var TD = require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'touchdeck.js'));

var failures = 0;
function check(name, got, want) {
    var g = JSON.stringify(got), w = JSON.stringify(want);
    if (g === w) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  got ' + g + ', want ' + w);
}

var PHONE = TD.shape(344, 600, true, false);
var SIDE = TD.shape(0, 300, true, true);

// --- the deck report (section 6, P18, D40) ------------------------------------

check('P18: six characters a line at 48px and 12px labels', TD.cellCharsFor(48, 12, 0), 6);
check('P18: six at 44px with the small spacing', TD.cellCharsFor(44, 12, TD.SMALL_SPACING), 6);
check('no label size read: 0, the server sends labels whole', TD.cellCharsFor(48, 0, 0), 0);
check('upright report', TD.deckReport(PHONE, true, 6), { rows: 2, cols: 6, reserved: [], touch: true, cellChars: 6 });
check('sideways report keeps Menu\'s cell', TD.deckReport(SIDE, true, 6), { rows: 5, cols: 3, reserved: [14], touch: true, cellChars: 6 });
check('the controls off', TD.deckReport(PHONE, false, 0).touch, false);

process.exit(failures ? 1 : 0);
```

Append to `tools/jstest/dashboard-deck.test.js` before its `process.exit` line:

```js
// --- the deck report (plan 3a-2, D40) ----------------------------------------

var reports = [];
D.setDeckSender(function (id) { pressed.push(id); }, function (line) { typed.push(line); }, null,
    function (rep) { reports.push(rep); return true; });
D.deckConnected();
check('a new connection reports the deck at once', reports, [{ rows: 2, cols: 6, reserved: [], touch: true, cellChars: 6 }]);
D.applyDeck();
check('the same deck is not reported twice', reports.length, 1);
col.clientWidth = 330;
D.applyDeck();
check('44px buttons still fit six characters: no new report', reports.length, 1);
col.clientWidth = 346;
D.deckConnected();
check('a reconnect reports again (D40)', reports.length, 2);
```

- [ ] **Step 2: Run them to see them fail**

Run: `node tools/jstest/touchdeck-buttons.test.js; node tools/jstest/dashboard-deck.test.js`
Expected: `TypeError: TD.cellCharsFor is not a function` and `D.deckConnected is not a function`.

- [ ] **Step 3: `deckReport` and `cellCharsFor`**

Edit `touchdeck.js`, old:

```js
    function barsStayAfterPick(settingsOpen, confirmOpen) {
        return !!(settingsOpen || confirmOpen);
    }
```

New:

```js
    function barsStayAfterPick(settingsOpen, confirmOpen) {
        return !!(settingsOpen || confirmOpen);
    }

    // ---- The server's buttons (touch arc spec 3, plan 3a-2, #779) -------
    // Spec docs/superpowers/specs/2026-11-27-touch-command-bar-design.md,
    // section 6; approved mockup final-review.html (R20). The server builds
    // every button for the grid this client reports (deckReport): the top
    // level in Char.Buttons, a level in Char.Button.Level when asked
    // (Char.Button.Open). The client lays them out and sends back only ids.

    // Characters that fit one line of a button btn px wide (P18):
    // JetBrains Mono's letters are 0.6em of labelPx, plus spacing, inside a
    // 1px edge each side (touch-targets.test.js measures the same way).
    function cellCharsFor(btn, labelPx, spacing) {
        if (!(labelPx > 0)) return 0;
        return Math.max(0, Math.floor((btn - 2) / (0.6 * labelPx + (spacing || 0))));
    }

    // The deck report (Client.Display deck, section 6): the grid, the cells
    // the client keeps (the sideways Menu), whether the controls show (the
    // setting, never the moment: a keyboard or a tab does not change it,
    // plan 3a-2 decision B24) and the characters a cell line holds.
    function deckReport(s, touch, cellChars) {
        return {
            rows: s.rows, cols: s.cols,
            reserved: s.menu ? [s.rows * s.cols - 1] : [],
            touch: !!touch,
            cellChars: cellChars
        };
    }
```

Add `cellCharsFor: cellCharsFor, deckReport: deckReport,` to the exports.

- [ ] **Step 4: `dashboard.js` sends it**

Edit `dashboard.js`, old:

```js
    // The sideways bars (#938, plan 2c): whether Menu brought them back.
    _barsShown: false,
```

New:

```js
    // The sideways bars (#938, plan 2c): whether Menu brought them back.
    _barsShown: false,
    // The deck report (touch arc spec 3, plan 3a-2): the sender, the JSON
    // last sent, and the last shape drawn (reported with touch off too).
    _deckReport: null,
    _deckReported: "",
    _lastShape: null,
```

Edit, old:

```js
      slot.classList.toggle("deck-on", on);
      if (!on) {
```

New:

```js
      slot.classList.toggle("deck-on", on);
      if (!on) {
        this._reportDeck(TD.deckReport(this._lastShape || { rows: 2, cols: 6, menu: false }, false, 0));
```

Edit, old:

```js
      var s = TD.shape(boxW, boxH, phone && !sideways, sideways);
      this._sizeDeck(deck, s);
```

New:

```js
      var s = TD.shape(boxW, boxH, phone && !sideways, sideways);
      this._lastShape = s;
      this._reportDeck(TD.deckReport(s, true,
        TD.cellCharsFor(s.button, this._labelPx(), s.button < TD.BTN ? TD.SMALL_SPACING : 0)));
      this._sizeDeck(deck, s);
```

Edit, old:

```js
    setDeckSender: function (press, type) {
      this._deckPress = press;
      this._deckType = type;
    },
```

New:

```js
    // open(o) sends a Char.Button.Open (plan 3a-2) and report(rep) a
    // Client.Display deck report; both optional.
    setDeckSender: function (press, type, open, report) {
      this._deckPress = press;
      this._deckType = type;
      this._deckOpen = open || null;
      this._deckReport = report || null;
    },

    // Sends the deck report when it changed since the last one sent (D40).
    _reportDeck: function (rep) {
      if (!this._deckReport) return;
      var j = JSON.stringify(rep);
      if (j === this._deckReported) return;
      if (this._deckReport(rep) !== false) this._deckReported = j;
    },

    // A new socket: the server starts the connection with no deck, so the
    // report goes again at once, before any Char.Buttons can come (D40).
    deckConnected: function () {
      this._deckReported = "";
      this.applyDeck();
    },

    // --deck-label in px, read once (12 when the page cannot say).
    _labelPx: function () {
      if (this._labelPxRead) return this._labelPxRead;
      var px = 0;
      try {
        px = parseFloat(window.getComputedStyle(document.documentElement).getPropertyValue("--deck-label"));
      } catch (e) { px = 0; }
      this._labelPxRead = px > 0 ? px : 12;
      return this._labelPxRead;
    },
```

- [ ] **Step 5: Run the client tests**

Run: `node tools/jstest/touchdeck-buttons.test.js; node tools/jstest/dashboard-deck.test.js; node --check _datafiles/html/public/static/js/dashboard.js; node --check _datafiles/html/public/static/js/touchdeck.js`
Expected: all `ok`, exit 0.

- [ ] **Step 6: Sabotage**

In `deckConnected` delete `this._deckReported = "";`. Run `dashboard-deck.test.js`: `a reconnect reports again (D40)` FAILS. Restore and re-run.

- [ ] **Step 7: Commit**

```bash
git add _datafiles/html/public/static/js/touchdeck.js _datafiles/html/public/static/js/dashboard.js tools/jstest/touchdeck-buttons.test.js tools/jstest/dashboard-deck.test.js
git commit -F - <<'EOF'
feat(webclient): the deck reports its grid to the server (#779 D40, P18)

The client tells the server its grid, the cell it keeps for Menu, whether
the controls are on and how many characters fit a cell line; a change is
sent once and a new connection sends it again at once.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

(The page wiring of the report sender comes in Task 18.)

---

### Task 16: Client: the protocol state (section 6, P2, P3, P6, the keyboard rule); guard 8

**Files:**
- Modify: `_datafiles/html/public/static/js/touchdeck.js` (`tap` 320-354, `levelAfter` 309-313; new functions; exports)
- Modify: `tools/jstest/touchdeck-buttons.test.js`, `tools/jstest/touchdeck-moves.test.js` (189)

- [ ] **Step 1: Write the failing tests**

Insert into `tools/jstest/touchdeck-buttons.test.js` before `process.exit(...)`:

```js
// --- the protocol state (section 6's table; guard 8) -------------------------

var T0 = 10000;
var INTERACT = { kind: 'srv', id: 'b00000001', label: 'Interact', opens: true };
var TOP = { state: 'free', top: [{ id: 'b00000001', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }], reset: false };
function lv(seq, extra) {
    var l = { seq: seq, parent: 'b00000001', back: null, items: [{ id: 'b00000010', cell: 0, label: 'Look', aria: 'Look', kind: 'command', home: 'fixed' }],
              more: false, stay: false, state: 'free', room: 5243 };
    if (extra) Object.keys(extra).forEach(function (k) { l[k] = extra[k]; });
    return l;
}
var st0 = TD.buttonsIn(TD.deckStart(), TOP, T0);
check('the first Char.Buttons: the top, with a hold', [st0.level, st0.guardUntil], ['top', T0 + TD.DOUBLE_TAP_MS]);

var t1 = TD.tap(st0, INTERACT, T0 + 600, false, {});
check('Open sent: id, seq 1, a tap', t1.open, { id: 'b00000001', seq: 1, long: false });
var st1 = TD.afterTap(st0, t1);
check('one Open outstanding', st1.pending.seq, 1);
check('a second Open is ignored', TD.tap(st1, INTERACT, T0 + 700, false, {}).open, null);

check('a Level for another seq is dropped', TD.levelIn(st1, lv(7), 5243, T0 + 800).level, 'top');
var st2 = TD.levelIn(st1, lv(1), 5243, T0 + 800);
check('the matching Level replaces the deck', [st2.level, st2.pending, st2.srv.seq], ['srv', null, 1]);
check('a deck replacement holds every cell 500 ms', st2.guardUntil, T0 + 800 + TD.DOUBLE_TAP_MS);
check('a tap inside the hold does nothing', TD.tap(st2, { kind: 'srv', id: 'b00000010' }, T0 + 900, false, {}).send, '');

check('P2: a Level for another room is dropped, back to the top', TD.levelIn(st1, lv(1, { room: 1 }), 5243, T0 + 800).level, 'top');
check('P2: a Level for another state is dropped', TD.levelIn(st1, lv(1, { state: 'combat' }), 5243, T0 + 800).level, 'top');

var late = TD.openTimedOut(st1, T0 + 600 + TD.OPEN_TIMEOUT_MS);
check('P3: no Level within 2 s: back to the top, the seq cleared', [late.level, late.pending], ['top', null]);
check('a Level for that Open after the timeout is dropped', TD.levelIn(late, lv(1), 5243, T0 + 5000).level, 'top');
check('the timeout before 2 s does nothing', TD.openTimedOut(st1, T0 + 600 + TD.OPEN_TIMEOUT_MS - 1).pending.seq, 1);

var kept = TD.buttonsIn(st2, TOP, T0 + 2000);
check('Char.Buttons while a level is open: the level stays', kept.level, 'srv');
check('a reset sends it to the top and clears the Open', TD.buttonsIn(st1, { state: 'free', top: [], reset: true }, T0 + 2000).pending, null);
check('a state change sends it to the top', TD.buttonsIn(st2, { state: 'combat', top: [], reset: false }, T0 + 2000).level, 'top');

var look = { kind: 'srv', id: 'b00000010', label: 'Look' };
var pressed = TD.tap(st2, look, T0 + 2000, false, {});
check('an item pressed sends its id and goes back to the top', [pressed.send, pressed.level], ['b00000010', 'top']);
var stayLv = TD.levelIn(st1, lv(1, { stay: true }), 5243, T0 + 800);
var stayPress = TD.tap(stayLv, look, T0 + 2000, false, {});
check('in a stay level the level stays', stayPress.level, 'srv');
// Review M2: after a press in a stay level every tap waits for the refresh
// (the server rebuilds the level once the line has run, P1), at most the
// Open timeout; then the refresh's own 500 ms hold applies.
check('M2: a stay press holds taps until the refresh', stayPress.stayUntil, T0 + 2000 + TD.OPEN_TIMEOUT_MS);
check('M2: a second tap before the refresh does nothing', TD.tap(TD.afterTap(stayLv, stayPress), look, T0 + 2050, false, {}).send, '');
// Review M12: Menu and Back never move, so the stay wait does not hold them.
var waiting = TD.afterTap(stayLv, stayPress);
var backOut = TD.tap(waiting, { kind: 'back', id: '' }, T0 + 2050, false, {});
check('M12: Back works during the stay wait, and ends it', [backOut.level, backOut.stayUntil], ['top', 0]);
check('M12: Menu works during the stay wait', TD.tap(waiting, { kind: 'menu' }, T0 + 2050, false, {}).menu, true);
var refreshed = TD.levelIn(TD.afterTap(stayLv, stayPress), lv(1, { stay: true, items: [] }), 5243, T0 + 2100);
check('P1: the refresh with the first seq is taken', [refreshed.level, refreshed.srv.items.length], ['srv', 0]);
check('M2: the refresh ends the wait with its own hold', [refreshed.guardUntil, refreshed.stayUntil], [T0 + 2100 + TD.DOUBLE_TAP_MS, 0]);
check('M2: a stale press answered by a reset ends the wait too',
    TD.buttonsIn(TD.afterTap(stayLv, stayPress), { state: 'free', top: [], reset: true }, T0 + 2100).guardUntil, T0 + 2100 + TD.DOUBLE_TAP_MS);

check('a long press on a button without the mark is a tap', TD.tap(st0, INTERACT, T0 + 600, true, {}).open.long, false);
var longBtn = { kind: 'srv', id: 'b00000002', long: true, longOpens: true };
check('a long press on a long button opens long', TD.tap(st0, longBtn, T0 + 600, true, {}).open.long, true);

check('queue full: an Open still goes', TD.tap(st0, INTERACT, T0 + 600, false, { queueFull: true }).open.seq, 1);
check('queue full: a press is refused', TD.tap(st2, look, T0 + 2000, false, { queueFull: true }).send, '');
check('P6: a dimmed button still presses', TD.tap(st2, { kind: 'srv', id: 'b00000010', dim: true }, T0 + 2000, false, {}).send, 'b00000010');
check('P6: under mode dead nothing presses', TD.tap(st2, look, T0 + 2000, false, { dead: true }).send, '');
var cancelled = TD.afterTap(st1, TD.tap(st1, { kind: 'srv', id: 'b00000003' }, T0 + 700, false, {}));
check('P3: another press cancels the Open', cancelled.pending, null);
check('then its Level is dropped', TD.levelIn(cancelled, lv(1), 5243, T0 + 800).level, 'top');

check('a Back at the first level is the client\'s own', TD.tap(st2, { kind: 'back', id: '' }, T0 + 2000, false, {}).level, 'top');
check('a Back from the second level asks the server', TD.tap(st2, { kind: 'back', id: 'b00000020' }, T0 + 2000, false, {}).open.id, 'b00000020');
check('a Back still works with the queue full', TD.tap(st2, { kind: 'back', id: '' }, T0 + 2000, false, { queueFull: true }).level, 'top');
check('the room changing ends a server level', TD.levelAfter('srv', 5243, 5346, TD.moves(null, '')), 'top');
check('a Room.Info in the same room keeps it', TD.levelAfter('srv', 5243, 5243, TD.moves(null, '')), 'srv');
// Review I4: leaving a level on a room change is a deck replacement, so it
// goes through toTop: the 500 ms hold, no srv, the Open cleared.
var moved = TD.roomIn(TD.afterTap(st2, TD.tap(st2, INTERACT, T0 + 2000, false, {})), 5243, 5346, TD.moves(null, ''), T0 + 3000);
check('I4: a room change leaves the level with the hold', [moved.level, moved.srv, moved.pending, moved.guardUntil],
    ['top', null, null, T0 + 3000 + TD.DOUBLE_TAP_MS]);
check('I4: the same room keeps the level as it was', TD.roomIn(st2, 5243, 5243, TD.moves(null, ''), T0 + 3000), st2);

// The keyboard rule (B25): the keyboard hides the deck, and the report,
// computed as dashboard.js applyDeck computes it (Task 15 Step 4), is the
// same at the keyboard's height, so the server keeps any open level. The
// label size is gomud.css's --deck-label, 12px (F69).
function reportAt(boxW, boxH, phone, sideways) {
    var s = TD.shape(boxW, boxH, phone && !sideways, sideways);
    return TD.deckReport(s, true, TD.cellCharsFor(s.button, 12, s.button < TD.BTN ? TD.SMALL_SPACING : 0));
}
check('keyboard up: the slot holds nothing', TD.slotShows({ phone: true, tabOpen: false, deckOn: true, keyboard: true, field: 'command' }), 'empty');
check('keyboard up, upright: the report is the same', reportAt(346, 260, true, false), reportAt(346, 600, true, false));
check('keyboard up, sideways: the report is the same though the buttons shrink to 44px',
    reportAt(0, 150, true, true), reportAt(0, 292, true, true));
check('the keyboard check can fail: turning the phone does change the report',
    JSON.stringify(reportAt(346, 600, true, false)) === JSON.stringify(reportAt(0, 292, true, true)), false);
```

Edit `tools/jstest/touchdeck-moves.test.js`, old:

```js
check('an empty slot does nothing', TD.tap(st, top[4], 1000), { level: 'top', page: 0, guardUntil: 0, send: '', typed: '', menu: false });
```

New:

```js
check('an empty slot does nothing', TD.tap(st, top[4], 1000),
    { level: 'top', page: 0, guardUntil: 0, send: '', typed: '', menu: false, open: null, long: false, srv: null, pending: null, seq: 0, stayUntil: 0 });
```

- [ ] **Step 2: Run them to see them fail**

Run: `node tools/jstest/touchdeck-buttons.test.js`
Expected: `TypeError: TD.buttonsIn is not a function`.

- [ ] **Step 3: The protocol state**

Append to the server-buttons section of `touchdeck.js` (after `deckReport`):

```js
    // Section 6: an Open with no Level after this long sends the deck back
    // to the top (P3). A protocol limit, not a balance number (plan 3a-2
    // decision B28).
    var OPEN_TIMEOUT_MS = 2000;

    // The deck's state: level 'top', 'exits' (2b's client list) or 'srv'
    // (a server Level, in srv); page; guardUntil (the hold); stayUntil (the
    // wait after a press in a stay level, which Menu and Back skip, review
    // M12); top (the last Char.Buttons); pending ({id, seq, at}: the one
    // Open outstanding); seq (the last Open's number).
    function deckStart() {
        return { level: 'top', page: 0, guardUntil: 0, stayUntil: 0, top: null, srv: null, pending: null, seq: 0 };
    }

    // st with the fields of over replaced; st itself is never changed.
    function stateWith(st, over) {
        var r = {}, k;
        for (k in st) if (own(st, k)) r[k] = st[k];
        for (k in over) if (own(over, k)) r[k] = over[k];
        return r;
    }

    // Back to the top level: a deck replacement, so every cell holds.
    function toTop(st, now) {
        return stateWith(st, { level: 'top', page: 0, srv: null, pending: null, guardUntil: now + DOUBLE_TAP_MS, stayUntil: 0 });
    }

    // Char.Buttons arrived (null: the connection closed). A reset or a new
    // state goes to the top; otherwise an open level stays (section 6).
    function buttonsIn(st, msg, now) {
        if (!msg) return stateWith(toTop(st, now), { top: null });
        if (msg.reset || !st.top || st.top.state !== msg.state) return stateWith(toTop(st, now), { top: msg });
        return stateWith(st, { top: msg });
    }

    // A Level arrived. Taken when it answers the Open outstanding (its seq)
    // or refreshes the open stay level (its first seq and parent, P1), and
    // only while the deck is in the state and room it was built for (P2);
    // a mismatched one sends the deck to the top, anything else is dropped.
    function levelIn(st, lv, roomNum, now) {
        if (!lv || !st.top) return st;
        var answers = !!st.pending && lv.seq === st.pending.seq;
        var refresh = !st.pending && st.level === 'srv' && !!st.srv && st.srv.stay &&
            lv.seq === st.srv.seq && lv.parent === st.srv.parent;
        if (!answers && !refresh) return st;
        if (lv.state !== st.top.state || lv.room !== roomNum) return toTop(st, now);
        return stateWith(st, { level: 'srv', srv: lv, page: refresh ? st.page : 0, pending: null, guardUntil: now + DOUBLE_TAP_MS, stayUntil: 0 });
    }

    // The Open outstanding had no Level in time (P3): back to the top; a
    // Level for it that comes later matches nothing and is dropped.
    function openTimedOut(st, now) {
        if (!st.pending || now - st.pending.at < OPEN_TIMEOUT_MS) return st;
        return toTop(st, now);
    }

    // The state after a tap's result r.
    function afterTap(st, r) {
        return stateWith(st, { level: r.level, page: r.page, guardUntil: r.guardUntil, stayUntil: r.stayUntil, srv: r.srv, pending: r.pending, seq: r.seq });
    }

    // A Room.Info arrived for room num (lastNum the room before): levelAfter
    // decides the level, and leaving any level for the top is a deck
    // replacement, so it goes through toTop and its 500 ms hold, clearing
    // the srv level and an Open in flight (review I4). Every caller that
    // reacts to a room change (dashboard.js setMoves) uses this, never
    // stateWith with levelAfter's answer.
    function roomIn(st, lastNum, num, model, now) {
        var level = levelAfter(st.level, lastNum, num, model);
        if (level === st.level) return st;
        return level === 'top' ? toTop(st, now) : stateWith(st, { level: level });
    }
```

Edit `tap`, old:

```js
    function tap(st, c, now) {
        var r = { level: st.level, page: st.page, guardUntil: st.guardUntil || 0, send: '', typed: '', menu: false };
        if (!c || now < r.guardUntil) return r;
        switch (c.kind) {
```

New:

```js
    // long: a long press (plan 3a-2; a long press on a button without the
    // mark is a tap). o: { queueFull, dead }: with the server's queue full
    // an Open, Back, More and Menu still work and a press is refused (spec
    // 2c); under mode dead nothing but Menu does (P6). Server buttons add
    // open ({id, seq, long} for Char.Button.Open), long (the press's), and
    // the srv, pending and seq of the state (afterTap).
    function tap(st, c, now, long, o) {
        var r = { level: st.level, page: st.page, guardUntil: st.guardUntil || 0, send: '', typed: '', menu: false,
                  open: null, long: false, srv: own(st, 'srv') ? st.srv : null,
                  pending: own(st, 'pending') ? st.pending : null, seq: st.seq || 0, stayUntil: st.stayUntil || 0 };
        o = o || {};
        // The stay wait (review M2) holds the cells a refresh may move; Menu
        // and Back never move, so they skip it (review M12).
        var waits = now < r.stayUntil && c && c.kind !== 'menu' && c.kind !== 'back';
        if (!c || now < r.guardUntil || waits || (o.dead && c.kind !== 'menu')) return r;
        function openIt(id, lng) {
            if (r.pending) return;                  // one Open outstanding (section 6)
            r.seq += 1;
            r.open = { id: id, seq: r.seq, long: !!lng };
            r.pending = { id: id, seq: r.seq, at: now };
        }
        switch (c.kind) {
        case 'srv':
            if (long && !c.long) long = false;
            if ((!long && c.opens) || (long && c.longOpens)) { openIt(c.id, long); break; }
            if (o.queueFull) break;
            r.send = c.id;
            r.long = !!long;
            r.pending = null;                       // P3: another press cancels the Open
            if (st.level === 'srv' && !(r.srv && r.srv.stay)) {
                r.level = 'top'; r.page = 0; r.srv = null; r.guardUntil = now + DOUBLE_TAP_MS;
            } else if (st.level === 'srv') {
                // A stay level: hold every tap but Menu and Back until the
                // server's refresh (P1) or a reset arrives, each of which
                // clears the wait and sets its own hold; at most
                // OPEN_TIMEOUT_MS if neither comes (review M2), so a second
                // tap never lands on a cell the refresh is moving.
                r.stayUntil = now + OPEN_TIMEOUT_MS;
            }
            break;
        case 'page':
            r.page = (st.page || 0) + 1;
            r.guardUntil = now + DOUBLE_TAP_MS;
            break;
```

Edit the `back` case, old:

```js
        case 'back':
            r.level = 'top';
            r.page = 0;
            r.guardUntil = now + DOUBLE_TAP_MS;
            break;
```

New:

```js
        case 'back':
            // From a server level's second level, the server's Back (P4);
            // from the first, or from 2b's exits list, the client's own.
            if (c.id) { openIt(c.id, false); break; }
            r.level = 'top';
            r.page = 0;
            r.srv = null;
            r.pending = null;
            r.stayUntil = 0;
            r.guardUntil = now + DOUBLE_TAP_MS;
            break;
```

Edit `levelAfter`, old:

```js
    function levelAfter(level, lastNum, num, model) {
        if (level !== 'exits' || lastNum !== num) return 'top';
```

New:

```js
    function levelAfter(level, lastNum, num, model) {
        if (lastNum !== num) return 'top';
        if (level === 'srv') return 'srv';          // the server resets it when it expires (P2)
        if (level !== 'exits') return 'top';
```

Add to the exports: `OPEN_TIMEOUT_MS: OPEN_TIMEOUT_MS, deckStart: deckStart, stateWith: stateWith, buttonsIn: buttonsIn, levelIn: levelIn, openTimedOut: openTimedOut, afterTap: afterTap, roomIn: roomIn,`.

- [ ] **Step 4: Run the client tests**

Run: `node tools/jstest/touchdeck-buttons.test.js; node tools/jstest/touchdeck-moves.test.js; node tools/jstest/touchdeck-menu-map.test.js; node tools/jstest/dashboard-deck.test.js; node --check _datafiles/html/public/static/js/touchdeck.js`
Expected: all `ok`.

- [ ] **Step 5: Sabotage**

(a) In `levelIn` delete `|| lv.room !== roomNum`. Run: `P2: a Level for another room is dropped` FAILS. Restore.
(b) In `tap`'s `openIt` delete `if (r.pending) return;`. Run: `a second Open is ignored` FAILS. Restore.
(c) In `tap` delete the `else if (st.level === 'srv') { ... }` branch. Run: `M2: a stay press holds taps until the refresh` FAILS. Restore.
(d) In `roomIn` change `toTop(st, now)` to `stateWith(st, { level: 'top' })`. Run: `I4: a room change leaves the level with the hold` FAILS. Restore.
(e) In `deckReport` add `button: s.button,` to the object. Run: `keyboard up, sideways: the report is the same` FAILS (the keyboard check can fail). Restore.
(f) In `tap` delete `&& c.kind !== 'back'` from `waits`. Run: `M12: Back works during the stay wait, and ends it` FAILS. Restore and re-run.

- [ ] **Step 6: Commit**

```bash
git add _datafiles/html/public/static/js/touchdeck.js tools/jstest/touchdeck-buttons.test.js tools/jstest/touchdeck-moves.test.js
git commit -F - <<'EOF'
feat(webclient): the deck follows the button protocol (#779 section 6)

One Open outstanding with its seq; a Level is taken only when it answers
that Open, or refreshes a stay level, in the deck's own state and room
(P2); 2 s without one goes back to the top (P3); a reset, a new state or
a room change does too, with the 500 ms hold; another press cancels the
Open; a press in a stay level holds taps until the refresh; a full queue
still opens, a dimmed button still presses (P6); the keyboard leaves the
report unchanged. Guard 8 tests each row.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 17: Client: server cells, levels and paging (P4, P5, P8), drawing and patching

**Files:**
- Modify: `_datafiles/html/public/static/js/touchdeck.js` (new functions; `classOf` 405-430, `ariaOf` 433-448, `disabledOf` 453-455, `render` 467-509; exports)
- Modify: `_datafiles/html/public/static/css/dashboard.css` (after `.deck-menu`, line 374)
- Modify: `tools/jstest/touchdeck-buttons.test.js`

- [ ] **Step 1: Write the failing tests**

Insert into `tools/jstest/touchdeck-buttons.test.js` before `process.exit(...)`:

```js
// --- server cells (P4, P5, P8, P11) -------------------------------------------

var MOVES = { north: 'm1', south: 'm2', east: 'm3', west: 'm4', up: 'm5', down: 'm6' };
function room(v2) { return { num: 5243, dark: false, exitsv2: v2, moves: MOVES, darkmarks: {} }; }
function ex(kind, id) { return { num: 1, dx: 0, dy: 0, dz: 0, details: [], kind: kind, id: id }; }
var tower = TD.moves(room({ west: ex('compass', 'm4'), shrine: ex('named', 'x1') }), '');
function kinds(list) { return list.map(function (c) { return c.kind === 'move' ? c.dir : c.kind; }); }

var free = TD.deckCells(tower, PHONE, st0);
check('the top: 2b\'s T and exits, Interact in cell 5, empty role cells',
    kinds(free), ['up', 'north', 'down', 'other', 'empty', 'srv', 'west', 'south', 'east', 'empty', 'empty', 'empty']);
check('the server\'s button keeps its label lines and aria', [free[5].label, free[5].aria, free[5].opens], ['Inter-\nact', 'Interact', true]);
check('before any Char.Buttons the deck is 2b\'s', kinds(TD.deckCells(tower, PHONE, TD.deckStart()))[5], 'empty');
var asleep = TD.deckCells(tower, PHONE, TD.buttonsIn(TD.deckStart(), { state: 'asleep', top: TOP.top, reset: false }, 0));
check('asleep: no other-exits cell (Wake is plan 3b\'s)', asleep[3].kind, 'empty');
var prompt = TD.deckCells(tower, PHONE, TD.buttonsIn(TD.deckStart(), { state: 'prompt', top: [], reset: false }, 0));
check('a prompt: the T held (D31)', prompt[6].held, true);
var combat = TD.deckCells(tower, PHONE, TD.buttonsIn(TD.deckStart(), { state: 'combat', top: TOP.top, reset: false }, 0));
check('combat: the T dimmed, the roles live (the combat default)', [combat[6].combat, combat[5].kind], [true, 'srv']);

var sideTop = { state: 'free', reset: false, top: [
    { id: 'b00000001', cell: 8, label: 'Inter-\nact', kind: 'command', home: 'fixed', opens: true },
    { id: 'b00000009', cell: 12, label: 'Hint', kind: 'command', home: 'shortcut' }] };
var side = TD.deckCells(tower, SIDE, TD.buttonsIn(TD.deckStart(), sideTop, 0));
check('P8: sideways row 5\'s shortcut cell, dotted', [side[12].kind, side[12].home], ['srv', 'shortcut']);
check('sideways Menu keeps the last cell', side[14].kind, 'menu');

function items(n) { var a = []; for (var i = 0; i < n; i++) a.push({ id: 'b' + (100 + i), cell: i, label: 'i' + i, kind: 'command', home: 'fixed' }); return a; }
var eleven = TD.levelCells({ seq: 1, back: null, items: items(11) }, PHONE, 0);
check('P4: a first level\'s Back is the client\'s, cell 0', [eleven[0].kind, eleven[0].id], ['back', '']);
check('eleven items fill the eleven cells beside Back: no More', kinds(eleven).indexOf('page'), -1);
var twelve = items(12);
var p0 = TD.levelCells({ seq: 1, back: null, items: twelve }, PHONE, 0);
check('P5: twelve items: Back, ten, More', kinds(p0), ['back'].concat(Array(10).fill('srv'), ['page']));
var p1 = TD.levelCells({ seq: 1, back: null, items: twelve }, PHONE, 1);
check('page two: Back, the last two, empty, More', kinds(p1), ['back', 'srv', 'srv'].concat(Array(8).fill('empty'), ['page']));
check('the page cycles back to one', kinds(TD.levelCells({ seq: 1, back: null, items: twelve }, PHONE, 2))[1], 'srv');
var gap = twelve.filter(function (b) { return b.cell !== 3; });
var g1 = TD.levelCells({ seq: 1, back: null, items: gap }, PHONE, 1);
check('P28: an item leaving keeps the others in their cells across the page boundary', g1[1].id, 'b110');
var srvBack = TD.levelCells({ seq: 1, back: { id: 'b00000020', label: 'Inter-\nact', aria: 'Back to Interact' }, items: items(2) }, PHONE, 0);
check('a second level\'s Back is the server\'s', [srvBack[0].id, srvBack[0].aria], ['b00000020', 'Back to Interact']);
var sideLevel = TD.levelCells({ seq: 1, back: null, items: items(14) }, SIDE, 0);
check('sideways level: Menu last, More beside it (spec section 5)', [sideLevel[14].kind, sideLevel[13].kind], ['menu', 'page']);
var lvl = TD.deckCells(tower, PHONE, st2);
check('an open level is drawn instead of the top', [lvl[0].kind, lvl[1].label], ['back', 'Look']);
check('P11: the Map tab\'s T sends the deck\'s own ids',
    TD.cells(tower, TD.mapShape(PHONE, false), 'top', 0).filter(function (c) { return c.kind === 'move'; }).map(function (c) { return c.id; }),
    free.filter(function (c) { return c.kind === 'move'; }).map(function (c) { return c.id; }));

// --- drawing ---------------------------------------------------------------------

function El(tag) { this.tagName = tag.toUpperCase(); this.children = []; this.attrs = {}; this.className = ''; this.textContent = ''; this.disabled = false; }
El.prototype.appendChild = function (c) { this.children.push(c); c.parentNode = this; return c; };
El.prototype.removeChild = function (c) { this.children.splice(this.children.indexOf(c), 1); return c; };
El.prototype.replaceChild = function (n, o) { this.children[this.children.indexOf(o)] = n; n.parentNode = this; return o; };
El.prototype.setAttribute = function (k, v) { this.attrs[k] = String(v); };
El.prototype.getAttribute = function (k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; };
El.prototype.removeAttribute = function (k) { delete this.attrs[k]; };
Object.defineProperty(El.prototype, 'firstChild', { get: function () { return this.children[0] || null; } });
var fakeDoc = { createElement: function (t) { return new El(t); }, createElementNS: function (ns, t) { return new El(t); } };

var deckEl = new El('div');
var longCell = { kind: 'srv', id: 'b1', label: 'Look', aria: 'Look around the room', long: true, longOpens: true, dim: true, home: 'shortcut' };
TD.render(deckEl, [longCell, { kind: 'page' }], fakeDoc);
var drawn = deckEl.children[0];
check('a server button: its aria, the long attribute, its classes', [drawn.getAttribute('aria-label'), drawn.getAttribute('data-long'),
    /deck-srv/.test(drawn.className), /deck-long/.test(drawn.className), /deck-shortcut/.test(drawn.className), /deck-dim/.test(drawn.className), drawn.disabled],
    ['Look around the room', '1', true, true, true, true, false]);
check('its label in one element of up to two lines', [drawn.children[0].className, drawn.children[0].textContent], ['deck-label', 'Look']);
check('the page cell says More', deckEl.children[1].getAttribute('aria-label'), 'More choices');

// D12: a finger down patches the cells in place: each button keeps its
// element, so the touch is not lost, and shows the new content. What the
// press then sends is the id the finger went down on, recorded at
// touchstart (dashboard.js _deckFingerDown, Task 18, review I3), never the
// patched content's: the patch only draws.
var before = deckEl.children[0];
TD.patch(deckEl, [{ kind: 'srv', id: 'b2', label: 'Talk', aria: 'Talk to Ana' }, { kind: 'page' }], fakeDoc);
check('D12: the button under the finger is the same element', deckEl.children[0] === before, true);
check('it is drawn with the new content (the press is Task 18\'s)', [deckEl.children[0].getAttribute('aria-label'), deckEl.children[0].getAttribute('data-long')], ['Talk to Ana', null]);
```

(`Array(10).fill` needs Node 4 or later; CI runs Node 20, `.github/workflows/validate.yml:80`.)

- [ ] **Step 2: Run them to see them fail**

Run: `node tools/jstest/touchdeck-buttons.test.js`
Expected: `TypeError: TD.deckCells is not a function`.

- [ ] **Step 3: Cells, levels and the patch**

Append to the server-buttons section of `touchdeck.js`:

```js
    // A server button as a deck cell.
    function srvCell(b, pending) {
        return {
            kind: 'srv', id: b.id, label: b.label || '', aria: b.aria || b.label || '', icon: b.icon || '',
            dim: !!b.dim, long: !!b.long, opens: !!b.opens, longOpens: !!b.longOpens, home: b.home || 'fixed',
            pending: !!pending && pending.id === b.id
        };
    }

    // A server level on the deck (P4, P5): Back in the first cell (the
    // server's from the second level, the client's own on the first), the
    // items laid by their list cell onto pages of the cells the level owns
    // (every cell but Back's and the reserved Menu), More last on a page
    // when the list runs past one (the server's More counts the same, plan
    // 3a-2 decision B6); Menu keeps the sideways column's last cell.
    function levelCells(lv, s, page, pending) {
        var n = s.rows * s.cols, out = [], slots = [], i;
        for (i = 0; i < n; i++) out.push({ kind: 'empty' });
        for (i = 1; i < n; i++) if (!(s.menu && i === n - 1)) slots.push(i);
        if (s.menu) out[n - 1] = { kind: 'menu' };
        out[0] = lv.back ? { kind: 'back', id: lv.back.id, aria: lv.back.aria || 'Back' }
                         : { kind: 'back', id: '', aria: 'Back to the main buttons' };
        var list = lv.items || [], last = -1;
        list.forEach(function (b) { if (b.cell > last) last = b.cell; });
        var more = last + 1 > slots.length;
        var per = more ? slots.length - 1 : slots.length;
        var pages = Math.max(1, Math.ceil((last + 1) / per));
        var p = (((page || 0) % pages) + pages) % pages;
        list.forEach(function (b) {
            if (b.cell >= p * per && b.cell < (p + 1) * per) out[slots[b.cell - p * per]] = srvCell(b, pending);
        });
        if (more) out[slots[slots.length - 1]] = { kind: 'page' };
        return out;
    }

    // The deck's cells with the server's buttons: an open server level is
    // drawn whole; at the top, 2b's T and exits cells from Room.Info (plan
    // 3a-1 decision A2) as the state shows them, then Char.Buttons' role and
    // shortcut buttons in their cells (plan 3a-2 decisions B23, B27). Before
    // any Char.Buttons it is 2b's deck.
    function deckCells(model, s, st) {
        if (st.level === 'srv' && st.srv) return levelCells(st.srv, s, st.page, st.pending);
        var out = cells(model, s, st.level === 'srv' ? 'top' : st.level, st.page);
        var top = st.top;
        if (!top || st.level === 'exits') return out;
        out.forEach(function (c, i) {
            if (c.kind === 'move') {
                if (top.state === 'prompt') out[i] = stateWith(c, { held: true });     // D31
                if (top.state === 'combat') out[i] = stateWith(c, { combat: true });   // 2b's dim until plan 3c
            } else if ((c.kind === 'other' || c.kind === 'dark') && top.state !== 'free') {
                out[i] = { kind: 'empty' };   // asleep it is Wake's (3b); the server sends it only when free
            }
        });
        (top.top || []).forEach(function (b) {
            if (b.kind !== 'command' || b.cell < 0 || b.cell >= out.length || out[b.cell].kind === 'menu') return;
            out[b.cell] = srvCell(b, st.pending);
        });
        return out;
    }

    // Draws list into deck keeping each button's element where the kind of
    // element is unchanged (D12: a finger down on a button must not lose it
    // to a rebuild). A list of another length is drawn afresh.
    function patch(deck, list, doc) {
        if (deck.children.length !== list.length) { render(deck, list, doc); return; }
        var fresh = doc.createElement('div');
        render(fresh, list, doc);
        var made = Array.prototype.slice.call(fresh.children);
        var have = Array.prototype.slice.call(deck.children);
        made.forEach(function (nu, i) {
            var old = have[i];
            if (old.tagName !== nu.tagName) { deck.replaceChild(nu, old); return; }
            old.className = nu.className;
            ['aria-label', 'data-cell', 'data-long', 'aria-controls', 'aria-expanded'].forEach(function (k) {
                var v = nu.getAttribute(k);
                if (v === null) old.removeAttribute(k); else old.setAttribute(k, v);
            });
            old.disabled = nu.disabled;
            while (old.firstChild) old.removeChild(old.firstChild);
            while (nu.firstChild) { var ch = nu.firstChild; nu.removeChild(ch); old.appendChild(ch); }
        });
    }
```

Edit `classOf`, old:

```js
        } else if (c.kind === 'menu') {
            k.push('deck-menu');
        }
        return k.join(' ');
```

New:

```js
        } else if (c.kind === 'menu') {
            k.push('deck-menu');
        } else if (c.kind === 'srv') {
            // The server's buttons (plan 3a-2): dimmed still presses (P6);
            // a shortcut's dotted edge and the long mark as the mockup.
            k.push('deck-srv');
            if (c.dim) k.push('deck-dim');
            if (c.home === 'shortcut') k.push('deck-shortcut');
            if (c.long) k.push('deck-long');
            if (c.opens || c.longOpens) k.push('deck-opens');
            if (c.pending) k.push('deck-pending');
        } else if (c.kind === 'page') {
            k.push('deck-page');
        }
        if (c.held) k.push('deck-held');
        return k.join(' ');
```

Edit `ariaOf`, old:

```js
        case 'back': return 'Back to the directions';
        case 'more': return 'More exits';
```

New:

```js
        case 'back': return c.aria || 'Back to the directions';
        case 'more': return 'More exits';
        case 'page': return 'More choices';
        case 'srv': return c.aria || c.label;
```

Edit `disabledOf`, old:

```js
        return (c.kind === 'move' && ((!c.lit && !c.dark) || !c.id)) || (c.kind === 'other' && !c.lit);
```

New:

```js
        return (c.kind === 'move' && ((!c.lit && !c.dark) || !c.id)) || (c.kind === 'other' && !c.lit) || !!c.held;
```

Edit `render`, old:

```js
            } else if (c.kind === 'more') {
                b.appendChild(textEl(doc, 'deck-name', MORE_LABEL));
```

New:

```js
            } else if (c.kind === 'more' || c.kind === 'page') {
                b.appendChild(textEl(doc, 'deck-name', MORE_LABEL));
            } else if (c.kind === 'srv') {
                // The server's short label, up to two lines (P18).
                if (c.long) b.setAttribute('data-long', '1');
                b.appendChild(textEl(doc, 'deck-label', c.label));
```

Add to the exports: `levelCells: levelCells, deckCells: deckCells, patch: patch,`.

- [ ] **Step 4: The styles**

Edit `_datafiles/html/public/static/css/dashboard.css`, old:

```css
.deck-menu { gap: 2px; }
```

New:

```css
.deck-menu { gap: 2px; }
/* The server's buttons (touch arc spec 3, plan 3a-2; approved mockup
   final-review.html). The server fits the label to two lines (P18); the
   client cuts what still runs over. */
.deck-label {
  font-size: var(--deck-label);
  line-height: 1.1;
  white-space: pre-line;
  text-align: center;
  overflow: hidden;
  max-height: calc(2.2 * var(--deck-label));
}
/* Not ready, still pressable (P6): the mockup's .45, lighter than "no
   exit that way". */
.deck-srv.deck-dim { opacity: 0.45; }
/* A shortcut the game brings forward: a dotted edge (mockup .ctx). */
.deck-shortcut { border: 2px dotted var(--brass-border); }
/* A long press does more: the corner mark (mockup .sub::after). */
.deck-long::after {
  content: "\25E2";
  position: absolute;
  right: 2px;
  bottom: 0;
  font-size: 8px;
  line-height: 1;
}
/* The Open waiting for its level: drawn pressed. */
.deck-pending { filter: brightness(0.85); }
/* Under a prompt the T waits (D31). */
.deck-held { opacity: 0.22; }
/* While the player is dead nothing presses until respawn (P6). */
.deck-grid.deck-dead > .deck-btn:not(.deck-menu) { opacity: 0.22; pointer-events: none; }
```

Edit, old:

```css
.deck-back,
.deck-more {
```

New:

```css
.deck-back,
.deck-more,
.deck-page {
```

- [ ] **Step 5: Run the client tests**

Run: `node tools/jstest/touchdeck-buttons.test.js; node tools/jstest/touchdeck-moves.test.js; node tools/jstest/touchdeck-menu-map.test.js; node tools/jstest/touch-targets.test.js; node tools/jstest/webclient-colours.test.js; node --check _datafiles/html/public/static/js/touchdeck.js`
Expected: all `ok`. If `webclient-colours.test.js` measures deck colours by class and finds `.deck-srv.deck-dim` new, follow its message (it may want the opacity listed).

- [ ] **Step 6: Sabotage**

(a) In `levelCells` change `var more = last + 1 > slots.length;` to `var more = last + 1 > slots.length + 1;`. Run: `P5: twelve items: Back, ten, More` FAILS. Restore.
(b) In `patch` replace the body with `render(deck, list, doc);`. Run: `D12: the button under the finger is the same element` FAILS. Restore and re-run.

- [ ] **Step 7: Commit**

```bash
git add _datafiles/html/public/static/js/touchdeck.js _datafiles/html/public/static/css/dashboard.css tools/jstest/touchdeck-buttons.test.js
git commit -F - <<'EOF'
feat(webclient): the deck draws the server's buttons and levels (#779)

Interact and its levels on the deck: labels of up to two lines, the long
mark, a shortcut's dotted edge, Back in the first cell, the list paged
with More in the last owned cell (P5), Menu kept sideways, row 5 for
shortcuts (P8), and a patch in place while a finger is down (D12).

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 18: Client: wiring (`dashboard.js`, the page, long press D12, queue full, Map tab P11)

**Files:**
- Modify: `_datafiles/html/public/static/js/dashboard.js` (state 160-174; init 278-285; `applyDeck` 764-810; `_drawDeck` 824-839; `setMoves` 851-861; `_deckTap` 874-890; new methods)
- Modify: `_datafiles/html/public/webclient-pure.html` (334, 1208, 2064-2067, 3294, 3458, 3670-3680, 4055-4057)
- Modify: `_datafiles/html/public/static/css/dashboard.css` (2091-2100)
- Modify: `tools/webclient-tests/char-handler-shadowing.js` (`EVENT_ONLY`)
- Modify: `tools/jstest/dashboard-deck.test.js` (`FakeEl` 32-59; new cases before the tail at 392-394)
- Modify: `tools/webclient-tests/touch-frame.js` (35, 105, 106, 109: the page's new deck label, sender, press payload and cell call; blind review round 2)
- Modify: `tools/jstest/webclient-input-queue.test.js` (103-110: the press payload now carries `long`; blind review round 2)

- [ ] **Step 1: Write the failing tests**

First give the fake DOM what `TD.patch` (Task 17) calls and it lacks: `patch` calls `deck.replaceChild(nu, old)` and `old.removeAttribute(k)`, and `FakeEl` (`tools/jstest/dashboard-deck.test.js:32-59`) has neither (`grep -n "replaceChild\|removeAttribute" tools/jstest/dashboard-deck.test.js` prints nothing). Edit, old:

```js
FakeEl.prototype.setAttribute = function (k, v) { this.attrs[k] = String(v); };
```

New:

```js
FakeEl.prototype.setAttribute = function (k, v) { this.attrs[k] = String(v); };
FakeEl.prototype.removeAttribute = function (k) { delete this.attrs[k]; };
// TD.patch swaps a button whose tag changed (plan 3a-2).
FakeEl.prototype.replaceChild = function (nu, old) {
    var i = this.children.indexOf(old);
    if (nu.parentNode) nu.parentNode.removeChild(nu);
    this.children[i] = nu;
    nu.parentNode = this;
    old.parentNode = null;
    return old;
};
```

Then insert the new cases **before the tail that takes the sideways fakes away** (`dashboard-deck.test.js:392-394`, `delete win.ViewportFit;`, `win.screen = undefined;`, `D.setMoves(null);`): the rotation case below needs `win.ViewportFit` and `win.screen`, which the tail deletes, so appending before `process.exit` would leave them undefined. Edit, old:

```js
delete win.ViewportFit;
win.screen = undefined;
D.setMoves(null);
```

New: the block below, then those same three lines after it.

```js
// --- the server's buttons, wired (plan 3a-2) ---------------------------------

// The cases below are upright (Interact is cell 5 of the 2x6 grid); the
// section above left the phone sideways.
win.screen = { width: 360, height: 800 };
sandbox.screen = win.screen;
win.ViewportFit.isSidewaysPhone = function () { return false; };
D.applyDeck();

var opens = [], presses = [];
D.setDeckSender(function (id, long) { presses.push([id, !!long]); }, function (line) { typed.push(line); },
    function (o) { opens.push(o); return true; }, function () { return true; });
var clock = 100000;
D._now = function () { return clock; };
D.setMoves(tower);
D.setButtons({ state: 'free', reset: false, top: [{ id: 'b00000001', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }] });
check('Char.Buttons draws Interact in its cell', D._deckMemo.cells[5].kind, 'srv');
clock += 600;
D._deckTap(5, 'deck');
check('a tap on Interact sends an Open', opens, [{ id: 'b00000001', seq: 1, long: false }]);
D._deckTap(5, 'deck');
check('one Open outstanding', opens.length, 1);
D.setLevel({ seq: 1, parent: 'b00000001', back: null, items: [{ id: 'b00000010', cell: 0, label: 'Look', aria: 'Look', kind: 'command', home: 'fixed' }],
    more: false, stay: false, state: 'free', room: 5243 });
check('the Level replaces the deck', [D._deckState.level, D._deckMemo.cells[1].label], ['srv', 'Look']);
clock += 600;
D._deckTap(1, 'deck');
check('an item press sends its id, a tap', presses, [['b00000010', false]]);
check('and the deck goes back to the top', D._deckState.level, 'top');

clock += 600;
D._deckTap(5, 'deck');
clock += TD.OPEN_TIMEOUT_MS;
flushTimers();
check('no Level within 2 s: back to the top', [D._deckState.level, D._deckState.pending], ['top', null]);

D.setDeckQueueFull(true);
clock += 600;
D._deckTap(5, 'deck');
check('with the queue full an Open still goes', opens.length, 3);
D.setDeckQueueFull(false);
clock += TD.OPEN_TIMEOUT_MS;
flushTimers();

// A stay level with Look in its first item cell (cell 1, after Back).
function openStay(items) {
    clock += 600;
    D._deckTap(5, 'deck');
    var seq = opens[opens.length - 1].seq;
    D.setLevel({ seq: seq, parent: 'b00000001', back: null, items: items, more: false, stay: true, state: 'free', room: 5243 });
    return seq;
}

// Review I3, D12: the finger went down on Look; before it came up a
// refresh patched that cell to Talk. The press sends Look's id, which the
// server refuses as stale, never Talk's.
var sseq = openStay([{ id: 'b00000010', cell: 0, label: 'Look', aria: 'Look', kind: 'command', home: 'fixed' }]);
check('premise: the stay level is open with Look in cell 1', [D._deckState.level, D._deckMemo.cells[1].id], ['srv', 'b00000010']);
D._deckFingerDown(1, 'deck');
clock += 600;
D.setLevel({ seq: sseq, parent: 'b00000001', back: null, items: [{ id: 'b00000011', cell: 0, label: 'Talk', aria: 'Talk', kind: 'command', home: 'fixed' }],
    more: false, stay: true, state: 'free', room: 5243 });
check('premise: the refresh drew Talk there', D._deckMemo.cells[1].id, 'b00000011');
clock += 600;
D._deckTap(1, 'deck');
check('I3: the press names what the finger went down on', presses[presses.length - 1], ['b00000010', false]);
check('I3: the finger record is used once', D._fingerCell, null);

// Review I8, P7: a rotation with a level open goes back to the top and
// clears the Open outstanding. The shape switches as the section above does
// it (win.screen and win.ViewportFit.isSidewaysPhone, dashboard-deck.test.js
// 375-386); flip it the other way here and restore.
D._deckFingerUp();
// The server's answer to that stale press: a reset to the top.
D.setButtons({ state: 'free', reset: true, top: [{ id: 'b00000001', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }] });
openStay([{ id: 'b00000012', cell: 0, label: 'Talk', aria: 'Talk', kind: 'command', home: 'fixed', opens: true }]);
clock += 600;
D._deckTap(1, 'deck');
check('premise: an Open is outstanding inside the level', [D._deckState.level, !!D._deckState.pending], ['srv', true]);
var wasSideways = win.ViewportFit.isSidewaysPhone;
win.ViewportFit.isSidewaysPhone = function () { return !wasSideways(); };
win.screen = { width: win.screen.height, height: win.screen.width };
sandbox.screen = win.screen;
D.applyDeck();
check('I8: a rotation goes back to the top with no Open outstanding', [D._deckState.level, D._deckState.pending], ['top', null]);
win.ViewportFit.isSidewaysPhone = wasSideways;
win.screen = { width: win.screen.height, height: win.screen.width };
sandbox.screen = win.screen;
D.applyDeck();

D.setButtons(null);
check('a closed connection forgets the buttons', D._deckState.top, null);

// The finger-down patch (D12) keeps every element: TD.patch, through the
// fake DOM's replaceChild and removeAttribute.
D.setButtons({ state: 'free', reset: true, top: [{ id: 'b00000001', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }] });
var before = deck.children.slice();
D._deckFingerDown(5, 'deck');
D.setButtons({ state: 'free', reset: false, top: [{ id: 'b00000002', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }] });
check('D12: a redraw with a finger down keeps each button element', deck.children.every(function (c, i) { return c === before[i]; }), true);
D._deckFingerUp();
D.setButtons(null);
```

(Check first that `deck.children` is the grid `applyDeck` draws into: the fixture sets `D._deck = deck`, `dashboard-deck.test.js:128-130`.)

- [ ] **Step 2: Run them to see them fail**

Run: `node tools/jstest/dashboard-deck.test.js`
Expected: `TypeError: D.setButtons is not a function`.

- [ ] **Step 3: `dashboard.js`**

Edit the state fields, old:

```js
    _deckState: { level: "top", page: 0, guardUntil: 0 },
```

New:

```js
    // The deck's protocol state (touchdeck.js deckStart, plan 3a-2).
    _deckState: { level: "top", page: 0, guardUntil: 0, top: null, srv: null, pending: null, seq: 0 },
    // A finger is down on a grid (D12), the server's queue is full (spec
    // 2c), and the shape last drawn, to see a rotation (P7).
    _fingerDown: false,
    // The cell the finger went down on ({which, i, cell}): the press sends
    // that cell's id, never what a patch drew there since (review I3).
    _fingerCell: null,
    _queueFull: false,
    _deckShapeKey: "",
```

Edit init's grid loop, old:

```js
        g[0].addEventListener("click", function (e) {
          var b = e.target && e.target.closest ? e.target.closest("button[data-cell]") : null;
          if (b && !b.disabled) deckOwner._deckTap(Number(b.getAttribute("data-cell")), g[1]);
        });
```

New:

```js
        g[0].addEventListener("click", function (e) {
          var b = e.target && e.target.closest ? e.target.closest("button[data-cell]") : null;
          if (b && !b.disabled) deckOwner._deckTap(Number(b.getAttribute("data-cell")), g[1]);
        });
        // While a finger is down a redraw patches in place (D12), and the
        // cell under it is remembered so the press names what the finger
        // went down on (review I3).
        g[0].addEventListener("touchstart", function (e) {
          var b = e.target && e.target.closest ? e.target.closest("button[data-cell]") : null;
          deckOwner._deckFingerDown(b ? Number(b.getAttribute("data-cell")) : -1, g[1]);
        }, { passive: true });
        g[0].addEventListener("touchend", function () { deckOwner._fingerDown = false; }, { passive: true });
        g[0].addEventListener("touchcancel", function () { deckOwner._deckFingerUp(); }, { passive: true });
```

Edit `applyDeck`, old:

```js
        if (this._deckState.page !== 0) {
          this._deckState = { level: this._deckState.level, page: 0, guardUntil: this._deckState.guardUntil };
        }
```

New:

```js
        if (this._deckState.page !== 0) {
          this._deckState = TD.stateWith(this._deckState, { page: 0 });
        }
```

Edit, old:

```js
      var model = TD.moves(this._moves, this._deckMode);
      var st = this._deckState, bars = this._barsShown;
      var cells = TD.cells(model, s, st.level, st.page);
      deck.classList.toggle("deck-dark", model.dark);
      this._drawDeck(deck, this._deckMemo, cells, active);
```

New:

```js
      var model = TD.moves(this._moves, this._deckMode);
      // A rotation (P7): back to the top; the server resets for the new
      // grid too, on the new report.
      var shapeKey = s.rows + "x" + s.cols + (s.menu ? "m" : "");
      if (this._deckShapeKey && shapeKey !== this._deckShapeKey && this._deckState.level !== "top") {
        this._deckState = TD.stateWith(this._deckState, { level: "top", page: 0, srv: null, pending: null });
      }
      this._deckShapeKey = shapeKey;
      var st = this._deckState, bars = this._barsShown;
      var cells = TD.deckCells(model, s, st);
      deck.classList.toggle("deck-dark", model.dark);
      deck.classList.toggle("deck-dead", this._deckMode === "dead");
      this._drawDeck(deck, this._deckMemo, cells, active);
```

Edit the Map grid, old:

```js
      this._drawDeck(mapDeck, this._mapMemo, TD.cells(model, ms, st.level, st.page), active);
```

New:

```js
      // The Map tab shows the T while a server level is open: it has no
      // role cells (plan 3a-2 decision B23; P11: the same move ids).
      var mapLevel = st.level === "srv" ? "top" : st.level;
      this._drawDeck(mapDeck, this._mapMemo, TD.cells(model, ms, mapLevel, mapLevel === st.level ? st.page : 0), active);
```

Edit `_drawDeck`, old:

```js
      var levelWas = memo.level;
      memo.sig = sig;
      memo.cells = cells;
      memo.level = this._deckState.level;
      TD.render(el, cells, document);
```

New:

```js
      var levelWas = memo.level;
      memo.sig = sig;
      memo.cells = cells;
      memo.level = this._deckState.level;
      if (this._fingerDown && el.childElementCount === cells.length) {
        // D12: a finger is down; keep every button's element.
        TD.patch(el, cells, document);
        return;
      }
      TD.render(el, cells, document);
```

Edit `setMoves` (`dashboard.js:851-862`), old:

```js
      var level = TD.levelAfter(this._deckState.level, this._movesNum, num, TD.moves(info, this._deckMode));
      if (level !== this._deckState.level) {
        this._deckState = { level: level, page: 0, guardUntil: this._deckState.guardUntil };
      }
```

New:

```js
      // A room change leaves any level through toTop, with its 500 ms hold
      // (touchdeck.js roomIn; review I4).
      this._deckState = TD.roomIn(this._deckState, this._movesNum, num, TD.moves(info, this._deckMode), this._now());
```

(`roomIn` sets `page` 0 through `toTop`; when the level is unchanged it returns the state as it was, as the old `if` did. 2b's exits list to top on a move now also takes the hold, which 2b's own Back already had.)

Replace `_deckTap` whole, old:

```js
    _deckTap: function (i, which) {
      var TD = window.TouchDeck;
      var memo = which === "map" ? this._mapMemo : this._deckMemo;
      var c = memo.cells[i];
      if (!TD || !c) return;
      var r = TD.tap(this._deckState, c, Date.now());
      this._deckState = { level: r.level, page: r.page, guardUntil: r.guardUntil };
      if (r.send && this._deckPress) this._deckPress(r.send);
      if (r.typed && this._deckType) this._deckType(r.typed);
```

New:

```js
    // long: a long press (deckLongPress, plan 3a-2).
    _deckTap: function (i, which, long) {
      var TD = window.TouchDeck;
      var memo = which === "map" ? this._mapMemo : this._deckMemo;
      var c = memo.cells[i];
      // The finger went down on this cell: press what it showed then. A
      // patch since (D12) may have drawn another button here; its old id
      // reaches the server, which refuses it as stale and resets, so the
      // press never runs a button the player did not touch (review I3).
      var f = this._fingerCell;
      this._fingerCell = null;
      if (f && f.which === which && f.i === i && f.cell) c = f.cell;
      if (!TD || !c) return;
      var now = this._now();
      var r = TD.tap(this._deckState, c, now, !!long, { queueFull: this._queueFull, dead: this._deckMode === "dead" });
      this._deckState = TD.afterTap(this._deckState, r);
      if (r.open && this._deckOpen) {
        this._deckOpen(r.open);
        var self = this;
        setTimeout(function () {
          self._deckState = TD.openTimedOut(self._deckState, self._now());
          self.applyDeck();
        }, TD.OPEN_TIMEOUT_MS);
      }
      if (r.send && this._deckPress) this._deckPress(r.send, r.long);
      if (r.typed && this._deckType) this._deckType(r.typed);
```

(The rest of `_deckTap`, the Menu and bars lines, stays.)

Add new methods after `setDeckMode`:

```js
    // The clock the deck's holds and timeouts read (a test replaces it).
    _now: function () { return Date.now(); },

    // A finger went down on cell i of a grid (-1: not on a button).
    _deckFingerDown: function (i, which) {
      var memo = which === "map" ? this._mapMemo : this._deckMemo;
      this._fingerDown = true;
      this._fingerCell = i >= 0 && memo.cells && memo.cells[i] ? { which: which, i: i, cell: memo.cells[i] } : null;
    },

    // The touch was cancelled (a scroll, the system took it): no press comes.
    _deckFingerUp: function () {
      this._fingerDown = false;
      this._fingerCell = null;
    },

    // Char.Buttons arrived, or null when the connection closed (plan 3a-2).
    setButtons: function (msg) {
      var TD = window.TouchDeck;
      if (!TD) return;
      this._deckState = TD.buttonsIn(this._deckState, msg, this._now());
      this.applyDeck();
    },

    // Char.Button.Level arrived: taken only if it answers the Open waiting,
    // in this room and state (touchdeck.js levelIn).
    setLevel: function (lv) {
      var TD = window.TouchDeck;
      if (!TD) return;
      this._deckState = TD.levelIn(this._deckState, lv, this._movesNum, this._now());
      this.applyDeck();
    },

    // A long press on a deck button (longpress.js, D12).
    deckLongPress: function (el) {
      if (!el || !el.getAttribute) return;
      var which = el.parentNode === this._mapDeck ? "map" : "deck";
      this._deckTap(Number(el.getAttribute("data-cell")), which, true);
    },

    // The server's queue is full, or has room (Char.Input.Queue).
    setDeckQueueFull: function (full) {
      this._queueFull = !!full;
    },
```

- [ ] **Step 4: The page**

Edit `_datafiles/html/public/webclient-pure.html`, old:

```html
          <div id="touch-deck" class="deck-grid" role="group" aria-label="Movement"></div>
```

New:

```html
          <div id="touch-deck" class="deck-grid" role="group" aria-label="Touch controls"></div>
```

Edit, old:

```js
            "Char.Input.Queue": function() {
                // The server holds as many of our commands as it will
                // (full), or has room again. Sent only when that changes.
                var q = ((GMCPStructs["Char"] || {}).Input || {}).Queue || {};
                setInputQueueFull(q.full === true);
            },
```

New:

```js
            "Char.Input.Queue": function() {
                // The server holds as many of our commands as it will
                // (full), or has room again. Sent only when that changes.
                var q = ((GMCPStructs["Char"] || {}).Input || {}).Queue || {};
                setInputQueueFull(q.full === true);
            },
            // The touch deck's top level (touch arc spec 3, plan 3a-2): the
            // state and the server's buttons for the grid this client
            // reported. Event-only: never part of the Char node.
            "Char.Buttons": function() {
                var b = (GMCPStructs["Char"] || {}).Buttons;
                if (window.Dashboard && Dashboard.setButtons) Dashboard.setButtons(b || null);
            },
            // A level the deck asked for (Char.Button.Open), echoing its seq.
            "Char.Button.Level": function() {
                var lv = (((GMCPStructs["Char"] || {}).Button) || {}).Level;
                if (window.Dashboard && Dashboard.setLevel) Dashboard.setLevel(lv || null);
            },
```

Edit, old:

```js
        function setInputQueueFull(full) {
            inputQueueFull = full === true;
            if (document.body) document.body.classList.toggle("input-queue-full", inputQueueFull);
        }
```

New:

```js
        function setInputQueueFull(full) {
            inputQueueFull = full === true;
            if (document.body) document.body.classList.toggle("input-queue-full", inputQueueFull);
            if (window.Dashboard && Dashboard.setDeckQueueFull) Dashboard.setDeckQueueFull(inputQueueFull);
        }
```

Edit, old:

```js
                displayReport.connected(term.cols, term.rows);
                reconnectAttempts = 0;
```

New:

```js
                displayReport.connected(term.cols, term.rows);
                // The touch deck's report goes again on every new socket,
                // before any Char.Buttons (touch arc spec 3, D40).
                if (window.Dashboard && Dashboard.deckConnected) Dashboard.deckConnected();
                reconnectAttempts = 0;
```

Edit, old:

```js
                if (window.Dashboard && Dashboard.setMoves) Dashboard.setMoves(null); // no buttons until the next Room.Info (plan 2b)
```

New:

```js
                if (window.Dashboard && Dashboard.setMoves) Dashboard.setMoves(null); // no buttons until the next Room.Info (plan 2b)
                if (window.Dashboard && Dashboard.setButtons) Dashboard.setButtons(null); // nor the server's (plan 3a-2)
```

Edit, old:

```js
        function sendButtonPress(id) {
            if (inputQueueFull) return false;
            if (!SendGMCP("Char.Button.Press", { id: id })) return false;
            playerActed(false);
            return true;
        }
```

New:

```js
        // long: a long press (touch arc spec 3, plan 3a-2).
        function sendButtonPress(id, long) {
            if (inputQueueFull) return false;
            if (!SendGMCP("Char.Button.Press", { id: id, long: !!long })) return false;
            playerActed(false);
            return true;
        }

        // A touch deck Open (plan 3a-2): asks the server for a level. It runs
        // no command, so a full queue does not stop it (spec 2c).
        function sendButtonOpen(o) {
            return SendGMCP("Char.Button.Open", { id: o.id, seq: o.seq, long: !!o.long });
        }

        // The touch deck's report (touch arc spec 3, section 6).
        function sendDeckReport(rep) {
            return SendGMCP("Client.Display", { deck: rep });
        }
```

Edit, old:

```js
            if (window.Dashboard && Dashboard.setDeckSender) {
                Dashboard.setDeckSender(sendButtonPress, playerSend);
            }
```

New:

```js
            if (window.Dashboard && Dashboard.setDeckSender) {
                Dashboard.setDeckSender(sendButtonPress, playerSend, sendButtonOpen, sendDeckReport);
            }
            // A long press on a server button with the corner mark (D12).
            if (window.LongPress && window.Dashboard && Dashboard.deckLongPress) {
                window.LongPress.attach(document, '.deck-grid button[data-long]', function (x, y, el) { Dashboard.deckLongPress(el); });
            }
```

- [ ] **Step 5: Queue full keeps Open, Back and More live; the shadowing guard**

Edit `_datafiles/html/public/static/css/dashboard.css`, old:

```css
body.input-queue-full .deck-grid > :not(.deck-menu) {
  opacity: 0.45;
  filter: grayscale(1);
  cursor: not-allowed;
}
/* Menu keeps its slot in every state and sends nothing (D3), so the grey-out
   is per cell, never on the grid (a child cannot undo its parent's opacity). */
body.input-queue-full .deck-grid > :not(.deck-menu) { pointer-events: none; }
```

New:

```css
body.input-queue-full .deck-grid > :not(.deck-menu):not(.deck-opens):not(.deck-back):not(.deck-page) {
  opacity: 0.45;
  filter: grayscale(1);
  cursor: not-allowed;
}
/* Menu keeps its slot in every state and sends nothing (D3), and a button
   that opens a level, Back and More run no command (spec 3 section 6), so
   the grey-out is per cell, never on the grid (a child cannot undo its
   parent's opacity). */
body.input-queue-full .deck-grid > :not(.deck-menu):not(.deck-opens):not(.deck-back):not(.deck-page) { pointer-events: none; }
```

Edit `tools/webclient-tests/char-handler-shadowing.js`, old:

```js
  'Char.Input.Queue': 'sent alone when the pending command queue fills or frees (modules/gmcp/gmcp.InputQueue.go); never part of the Char node',
};
```

New:

```js
  'Char.Input.Queue': 'sent alone when the pending command queue fills or frees (modules/gmcp/gmcp.InputQueue.go); never part of the Char node',
  'Char.Buttons': 'the touch deck top level, sent alone by its round watcher to deck connections (modules/gmcp/gmcp.Buttons.go); never part of the Char node',
  'Char.Button.Level': 'one level answering a Char.Button.Open (modules/gmcp/gmcp.ButtonPress.go openButton); never part of the Char node',
};
```

- [ ] **Step 5b: The two page-wiring tests that pin today's shapes (blind review round 2)**

Step 4 changes four things two existing CI tests read by exact text, so both would fail in CI's JavaScript job (F74). Update each check to the new text and keep what it guards.

`tools/webclient-tests/touch-frame.js` (static checks of the page and `dashboard.js`). Line 35, old:

```js
check(/<div id="touch-deck" class="deck-grid" role="group" aria-label="Movement"><\/div>/.test(html), 'the deck starts empty and is one labelled group of buttons (plan 2b), styled as a deck grid (plan 2c)');
```

New:

```js
check(/<div id="touch-deck" class="deck-grid" role="group" aria-label="Touch controls"><\/div>/.test(html), 'the deck starts empty and is one labelled group of buttons (plan 2b), styled as a deck grid (plan 2c), named for all its controls now it holds Interact too (plan 3a-2)');
```

(Line 36, the Map tab's `aria-label="Movement"`, stays: the Map grid holds only the T, decision B23.)

Line 105, old:

```js
check(/Dashboard\.setDeckSender\(sendButtonPress, playerSend\)/.test(html), 'a deck button sends through sendButtonPress (its id as Char.Button.Press; webclient-input-queue.test.js runs it), and the Dark tile types look through playerSend, the typed command path');
```

New:

```js
check(/Dashboard\.setDeckSender\(sendButtonPress, playerSend, sendButtonOpen, sendDeckReport\)/.test(html), 'a deck button sends through sendButtonPress (its id as Char.Button.Press; webclient-input-queue.test.js runs it), the Dark tile types look through playerSend, the typed command path, an Open goes through sendButtonOpen and the deck report through sendDeckReport (plan 3a-2)');
```

Line 106, old:

```js
check(/function sendButtonPress\(id\) \{[\s\S]{0,400}SendGMCP\("Char\.Button\.Press", \{ id: id \}\)/.test(html), 'sendButtonPress sends only the id');
```

New:

```js
check(/function sendButtonPress\(id, long\) \{[\s\S]{0,400}SendGMCP\("Char\.Button\.Press", \{ id: id, long: !!long \}\)/.test(html), 'sendButtonPress sends the id and whether it was a long press, nothing else (plan 3a-2)');
check(/function sendButtonOpen\(o\) \{[\s\S]{0,200}SendGMCP\("Char\.Button\.Open", \{ id: o\.id, seq: o\.seq, long: !!o\.long \}\)/.test(html), 'sendButtonOpen sends the id, the seq and the long flag as Char.Button.Open (plan 3a-2)');
```

Line 109, old:

```js
check(/TD\.cells\(model, s, st\.level, st\.page\)/.test(dash) && /TD\.cells\(model, ms, st\.level, st\.page\)/.test(dash) && /TD\.render\(el, cells, document\)/.test(dash), 'applyDeck draws the cells touchdeck.js lays out, in both grids');
```

New:

```js
check(/TD\.deckCells\(model, s, st\)/.test(dash) && /TD\.cells\(model, ms, mapLevel, /.test(dash) && /TD\.render\(el, cells, document\)/.test(dash), 'applyDeck draws the cells touchdeck.js lays out, in both grids: the deck with the server\'s buttons and levels (deckCells), the Map tab with the T only (plan 3a-2, B23)');
```

`tools/jstest/webclient-input-queue.test.js` (runs the real `sendButtonPress` lifted from the page). Its extraction (`extract('function sendButtonPress(', 'playerActed(false);')`, line 83) still finds the new function. Lines 106-110, old:

```js
var sent = sendPress('m1');
check('a deck press sends only its id as Char.Button.Press, then leaves "Leaving..." and scrolls to the newest output',
    sent === true && JSON.stringify(log) === JSON.stringify(['gmcp Char.Button.Press {"id":"m1"}', 'state connected', 'scroll']), JSON.stringify(log));
probe.open = false; probe.leavingGame = true; log = [];
check('a press on a closed socket changes nothing on the page', sendPress('m1') === false && JSON.stringify(log) === JSON.stringify(['gmcp Char.Button.Press {"id":"m1"}']), JSON.stringify(log));
```

New:

```js
var sent = sendPress('m1');
check('a deck press sends its id and long false as Char.Button.Press, then leaves "Leaving..." and scrolls to the newest output',
    sent === true && JSON.stringify(log) === JSON.stringify(['gmcp Char.Button.Press {"id":"m1","long":false}', 'state connected', 'scroll']), JSON.stringify(log));
log = [];
sendPress('b00000010', true);
check('a long press says so (plan 3a-2)', log[0] === 'gmcp Char.Button.Press {"id":"b00000010","long":true}', JSON.stringify(log));
probe.open = false; probe.leavingGame = true; log = [];
check('a press on a closed socket changes nothing on the page', sendPress('m1') === false && JSON.stringify(log) === JSON.stringify(['gmcp Char.Button.Press {"id":"m1","long":false}']), JSON.stringify(log));
```

(`check` in this file takes `(name, ok, detail)`, line 22.) The queue-full case at line 103 (`sendPress('m1') === false && log.length === 0`) needs no change.

Run: `node tools/webclient-tests/touch-frame.js` and `node tools/jstest/webclient-input-queue.test.js`. Expected: `ALL CHECKS PASSED` and `all passed`. Sabotage: put `aria-label="Movement"` back on `#touch-deck` in the page and run `touch-frame.js`: it FAILS on the deck's label; restore.

- [ ] **Step 6: Run the whole JS job**

Run, expecting every line `ok` and exit 0:

```bash
git ls-files '*.js' | while IFS= read -r f; do case "$f" in *.min.js) continue;; esac; if [ -f .jshintignore ] && grep -Fxq "$f" .jshintignore; then continue; fi; node --check "$f" || echo "SYNTAX $f"; done
for t in tools/jstest/*.test.js; do node "$t" > /dev/null || echo "FAIL $t"; done
for t in tools/webclient-tests/*.js; do node "$t" > /dev/null || echo "FAIL $t"; done
```

Expected: no `SYNTAX` and no `FAIL` lines. The first loop is CI's own syntax step (`validate.yml:88-105`: every tracked `.js` but `*.min.js` and the `.jshintignore` list); the other two run the test files as CI does (110-130, F74).

- [ ] **Step 7: Sabotage**

(a) In `setLevel` pass `0` instead of `this._movesNum`. Run `dashboard-deck.test.js`: `the Level replaces the deck` FAILS. Restore.
(b) Remove the `'Char.Buttons'` line from `EVENT_ONLY`. Run `node tools/webclient-tests/char-handler-shadowing.js`: FAILS naming `Char.Buttons`. Restore.
(c) In `_deckTap` delete `if (f && f.which === which && f.i === i && f.cell) c = f.cell;`. Run `dashboard-deck.test.js`: `I3: the press names what the finger went down on` FAILS (it sends `b00000011`). Restore.
(d) In `applyDeck` delete the rotation `if (this._deckShapeKey && ...) { ... }` block. Run: `I8: a rotation goes back to the top with no Open outstanding` FAILS. Restore and re-run step 6.

- [ ] **Step 8: Commit**

```bash
git add _datafiles/html/public/static/js/dashboard.js _datafiles/html/public/webclient-pure.html _datafiles/html/public/static/css/dashboard.css tools/webclient-tests/char-handler-shadowing.js tools/webclient-tests/touch-frame.js tools/jstest/dashboard-deck.test.js tools/jstest/webclient-input-queue.test.js
git commit -F - <<'EOF'
feat(webclient): wire the server's buttons into the deck (#779)

Char.Buttons and Char.Button.Level reach the deck; a tap sends an Open or
a Press (with long), the 2 s timeout runs, a long press on a marked
button goes through longpress.js (D12), a press names the button the
finger went down on even if a patch redrew it, a room change or a
rotation goes back to the top (P7), the deck report goes on every new
socket (D40), and a full queue greys only the buttons that run commands.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 19: Docs: `context.md` files, `docs/README.md`, patch notes

**Files:**
- Modify: `internal/buttons/context.md`, `internal/usercommands/context.md`, `internal/actions/context.md`, `internal/rooms/context.md`, `internal/users/context.md`, `internal/conversation/context.md`, `internal/guards/context.md`, `modules/gmcp/context.md`
- Modify: `docs/README.md` (rows 110, 223, 416, 439, and a new plan row after 416)
- Modify: `docs/PATCH_NOTES.md` (a new entry at the top)

- [ ] **Step 1: Each `context.md`**

For each file, read it first, then add exactly these facts in the section named (every symbol named here exists after Tasks 2 to 10; re-check each with `grep -n` before writing it):
- `internal/buttons/context.md`: "Providers": `Item.LongSub` (B2), `Item.Holds` (the press-time check for an object Visible does not list, B31), the screen reader fold (`fold.go`: `foldStep`, `foldItem`, `cleanPath`, `foldedTap`; `Context.ScreenReader`, the report or the account setting), `ShortLabel`, `labelWrap` and `distinctLabels` (`label.go`, P18; a trailing ` #N` is kept; no two items of one built level show the same label, B5), `ownedCells` counting the Back every level has (B6); "Layout": `cellShown` hides Interact asleep (owner ruling R22); "Callers": Interact is the first production provider, in `internal/usercommands/touch_interact*.go`.
- `internal/usercommands/context.md`: a new section "The touch deck's Interact (`touch_interact*.go`, #779)": the provider, its action table in spec order, which file holds which rows, `shopShown`, `dealer` (the room's one merchant, R23), `holdsKey` over `keyFor` (unlock and lock), `findLockpicks` (picklock), `lockActions` and `actionableLocks` (Open: the lock first, then its verbs), `lookThings` (Look's long level, only when something is listed), `considerThings` (every figure below clear sight, B40), `creatureCorpse` (corpse rows alike below clear sight, B41), `carries`, `inContainer`, `recipeHolds`, `quoteName`, `enchantingCircle`; and that guards 1, 4, 5 and 6 run in `touch_interact_guard_test.go`.
- `internal/actions/context.md`: `VisibleLabels`, `FigureRef` (the one parse of a figure's ref, read by `aimIdForm`, `figureThing`, `VisibleLabels` and the deck), `ForageableBiome`, `BuyChoice`/`BuyChoices` with `inventoryCatalog` and `shelfChoiceNames` (the cap trimmed on a copy), `DefuseMinRank`, `FindDisarmKit`; `aimFigures` skips a stale-room mob.
- `internal/rooms/context.md`: `PerceivedMobOrdinals` and that `look`'s roster calls it.
- `internal/users/context.md`: `StoreReportedScreenReader` reports a change.
- `internal/conversation/context.md`: `TopicsFor`, the one "has something to say" rule that `Marker`, `Talk` and the deck's Talk read.
- `internal/guards/context.md`: `one_merchant_a_room_guard_test.go` (owner ruling R23: no room's spawn list holds two shop mobs, and no merchant's wandering, `maxwander + 1` exits within its zone, reaches another merchant's room).
- `modules/gmcp/context.md`, the "Char.Buttons and Char.Button.Level" section: a screen reader change, by the connection's report or the account setting (`buttonsSettingChangedHandler`), resets like a deck change; Interact registers through the usercommands import.

- [ ] **Step 2: `docs/README.md`**

Add after row 416 (the 3a-1 plan):

```markdown
| [`superpowers/plans/2026-11-28-touch-command-bar-3a2-interact-client.md`](superpowers/plans/2026-11-28-touch-command-bar-3a2-interact-client.md) | Touch arc plan 3a-2 (#779), the first command bar slice a player sees, in 22 tasks: long-press items, the screen reader fold, press-time holds and labels fitted to the cell in `internal/buttons`; one perceived count for duplicate names; Sly Tam's cellar, Old Mabbot's shorter wander and the one-merchant-a-room guard (owner ruling R23); the Interact provider in `internal/usercommands` (look, talk, consider, search, get, loot, corpse, container, open, give, shop, bank, storage, craft, forage, steal, plant), hidden asleep (R22); guards 1, 4, 5, 6, 7 and 9 on the real provider; the web client's deck report, protocol state, server cells and paging, the 5x3 sideways column, long press; Malia's S21 check |
```

Append to row 110 (`tools/jstest/`): " Added 2026-11-28 (touch arc plan 3a-2): `touchdeck-buttons.test.js` (guard 8: the deck report, every row of spec 3 section 6's client table, server cells, level paging, the finger-down patch); `dashboard-deck.test.js` also covers the server's buttons wired (Open, Level, press, timeout, queue full); `touch-targets.test.js` adds 800x304 and 780x304 sideways and counts the side column's edges."

Append to row 223 (`internal/buttons/context.md`): " Plan 3a-2 adds `fold.go` (D30), `label.go` (P18) and `Item.LongSub`."

Append to row 439 (`touchdeck.js`): " Plan 3a-2: the 5x3 side column (R19, D37), `deckReport` and `cellCharsFor`, the protocol state (`deckStart`, `buttonsIn`, `levelIn`, `openTimedOut`, `afterTap`, `roomIn`), `deckCells`, `levelCells` and `patch`. Tested also by `touchdeck-buttons.test.js`."

Append to the `internal/guards/context.md` row (93): " Plan 3a-2 adds `one_merchant_a_room_guard_test.go` (owner ruling R23, spawn lists and wandering) and `touch_label_guard_test.go` (guard 7's label half)."

- [ ] **Step 3: Patch notes**

Add at the top of `docs/PATCH_NOTES.md`, under the title:

```markdown
## 2026-11-28: Interact by touch

- On a phone or tablet, the Interact button above the command box now works. Tap it to see what you can do here: look, talk, consider, search, take, loot, open a lock, give, shop, bank, craft, forage and more. Each choice shows only where it makes sense.
- When there is only one thing to act on, the choice acts at once: with one person here who has something to say, Talk starts the conversation.
- A small corner mark means a long press does more. Press and hold Look to look at one thing in the room.
- With your phone on its side, the buttons beside the game now come in five rows, so you get the same buttons as upright.
- Screen reader users get every choice by tapping, with no long press needed.
- Conversations and lock picking still need a typed answer for now.
- Sly Tam no longer works the Lake & Ladle's common room. Look for him in the cellar below it: the stair is at the end of the counter.
- Old Mabbot the peddler no longer walks into the Lake & Ladle's common room. He still wanders the road and the yard outside the inn.
```

(Check it with the `dogmud-player-copy` skill: no raw numbers, no dashes, plain words.)

- [ ] **Step 4: The context audit**

Run: `python tools/context_md_audit.py 2>&1 | head -4`
Expected: the phantom counts no higher than master's (3a-1's F49 baseline was 13 packages, 25 symbols; run it on master first with the same command and compare).

- [ ] **Step 5: Commit**

```bash
git add internal/buttons/context.md internal/usercommands/context.md internal/actions/context.md internal/rooms/context.md internal/users/context.md internal/conversation/context.md internal/guards/context.md modules/gmcp/context.md docs/README.md docs/PATCH_NOTES.md
git commit -F - <<'EOF'
docs: plan 3a-2's packages, files and patch notes (#779)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 20: Full gate and the headless check

- [ ] **Step 1: gofmt**

Run: `gofmt -l internal/ modules/ *.go`
Expected: no output.

- [ ] **Step 2: Build and the whole suite**

Run: `go build ./... && go test ./... -count=1 2>&1 | tail -40`
Expected: every package `ok` or `no test files` (the Windows-only `internal/rooms` failures named in Task 4 are not this plan's; remove the folders they leave).

- [ ] **Step 3: Guard 9's time step as CI runs it**

Run: `go test ./modules/gmcp/ -run 'TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck' -count=1 -v 2>&1 | grep -E "ratio|ok|FAIL"`
Expected: `ok`, best ratio at most 4.0.

- [ ] **Step 4: Lint at CI's pin**

Run: `bash tools/lint.sh`
Expected: `0 issues.`

- [ ] **Step 5: The JavaScript job**

Run Task 18 Step 6's three loops. Expected: no `SYNTAX`, no `FAIL`.

- [ ] **Step 6: Boot smoke**

Run: `DOGMUD_BOOT_SMOKE=1 go test . -run TestSmoke -count=1`
Expected: `ok` (a provider wiring mistake panics at boot in `buttons.Register`).

- [ ] **Step 7: The headless check**

Boot the worktree on private ports (the `dogmud-shipping` boot recipe; never the owner's ports, kill only the PID you started):

```bash
S="<scratchpad, full path>"
cd C:/tmp/dogmud-touch-3a2 && go build -o boot-check.exe .
printf 'Network:\n  TelnetPort: [43333]\n  LocalPort: 19999\n  HttpPort: 18090\n  AIPort: 45555\n' > "$S/boot-override.yaml"
CONFIG_PATH="$S/boot-override.yaml" ./boot-check.exe > "$S/boot.log" 2>&1 &
```

Create two characters through `new` over telnet on port 43333 (`touch1`/`touch1`, `touch2`/`touch2`). Write `"$S/shots.json"` for `tools/webshot/live-shot.js` (F75) with three sessions as `touch1`: `emulate {width: 360, height: 800, dpr: 3, mobile: true, touch: true}`, then `{width: 780, height: 304, ...}`, then `{width: 800, height: 304, ...}`; steps: `{"wait": 3000}`, `{"eval": "document.querySelectorAll('#touch-deck button.deck-srv').length"}` (expect at least 1), `{"shot": "C:/tmp/dogmud-touch-3a2/shot-<size>-top.png"}`, `{"eval": "document.querySelector('#touch-deck button.deck-opens').click()"}`, `{"wait": 1500}`, `{"shot": "C:/tmp/dogmud-touch-3a2/shot-<size>-interact.png"}`. Run `node tools/webshot/live-shot.js "$S/shots.json"`. Read each screenshot: the upright deck shows Interact in the top row's last cell with `Inter-`/`act`; sideways shows five rows with Menu last; the Interact level shows `‹Back` then Look and Search at least; at 780x304 and 800x304, open the Map tab too (sideways the bars are folded, so first `{"eval": "document.querySelector('#touch-deck .deck-menu').click()"}`, then `{"eval": "document.querySelector('#dash-tabbar button[data-panel=\"map\"]').click()"}`; tab buttons carry `data-panel`, `dashboard.js:80`, and the bar is `#dash-tabbar`, 906) and see both rows of its buttons inside the card (B35). Kill the server by its PID (`Stop-Process -Id <pid>` in PowerShell). Delete the screenshots before committing anything (they are evidence for the PR body only; screenshots go in the working folder per the owner's rule, and the worktree is it).

- [ ] **Step 8: The desktop web client is unchanged (review I10)**

Nothing in this plan may change the desktop page. With the branch server still up (before its kill in Step 7, or booted again the same way), add a fourth session to `"$S/shots.json"`: `emulate {width: 1366, height: 768, dpr: 1, mobile: false, touch: false}`, steps `{"wait": 3000}`, `{"eval": "[...document.querySelectorAll('#touch-deck button')].filter(function (b) { return b.offsetParent !== null; }).length"}` (expect `0`: no deck on a desktop), `{"eval": "document.body.className"}`, `{"shot": "C:/tmp/dogmud-touch-3a2/shot-desktop-branch.png"}`. Then kill the branch server by its PID, boot **master** the same way from a detached worktree (`git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree add --detach C:/tmp/dogmud-boot-check master`, `go build -o boot-check.exe .` there, the same `CONFIG_PATH` override and ports), log in as a character made there with `new`, and take the same session as `shot-desktop-master.png`. Expected: the same eval answers, and the two screenshots read the same side by side (layout, panels, the command box, no deck); any difference is this plan's flaw to fix before the PR. Kill master's server by its PID and remove the worktree (`git worktree remove --force C:/tmp/dogmud-boot-check`).

- [ ] **Step 9: The context audit against master**

Run Task 19 Step 4 again. Expected: counts no higher than master's.

---

### Task 21: PR

- [ ] **Step 1: Re-run the gate if anything changed since Task 20.**

- [ ] **Step 2: Review**

Run the `superpowers:requesting-code-review` skill on the branch against `master`: a fresh reviewer given the spec, this plan and the diff, not this plan's conclusions. Fix what is real; record what you decline and why in the PR body.

- [ ] **Step 3: Push and open the PR**

Write `"$S/pr-body.md"` with the Write tool: a summary of Tasks 1 to 18; guard 9's three ratios from Task 12; the headless screenshots' findings in words, the desktop comparison included; the spec corrections table from this plan; the interim list (B27, P24), which names that a conversation (talk) and lock picking (picklock's prompt) still need a typed answer until plan 3f; the line `Part of #779`; never a closing keyword; and the attribution line `🤖 Generated with [Claude Code](https://claude.com/claude-code)`.

```bash
git push -u origin feature/touch-command-bar-3a2
gh pr create --repo pruuk/DOGMud --base master --head feature/touch-command-bar-3a2 --title "Touch arc 3a-2: Interact and the client's buttons (#779)" --body-file "$S/pr-body.md"
```

Confirm the URL `gh` prints says `pruuk/DOGMud`.

- [ ] **Step 4: Watch the checks**

Run: `gh pr checks <n> --repo pruuk/DOGMud --watch`. On red: `gh run view <id> --repo pruuk/DOGMud --log-failed`, fix, push, watch again.

- [ ] **Step 5: Hold the merge for Malia's check**

This slice is player-visible: Task 22 runs before the merge. Once Malia's check passes and the checks are green, merge: `gh pr merge <n> --repo pruuk/DOGMud --merge` (Claude merges its own green PRs, owner 2026-11-27). Comment on #779 with what landed and what later plans pick up ("Handed to later plans" below); do not close it. The owner deploys.

---

### Task 22: Malia's check on the S21

The owner's rules: a test a player can see, ordinary player steps only (no teleport, spawn or admin), logins from real creation (`new`), easy names.

- [ ] **Step 1: Serve the branch on the LAN**

Build the worktree and run it with the owner's usual local web port only if his own server is not running (check `netstat -ano | findstr :8090` first; if his server owns the port, ask him which to use and never stop his). Look up the LAN IP each time: `Get-NetIPAddress -AddressFamily IPv4` (the Wi-Fi row). Give Malia `http://<that IP>:8090/webclient` (F76).

- [ ] **Step 2: Hand Malia this punchlist** (in a message to the owner to pass on; keep it as plain steps)

1. On the S21, open the address and choose Play in Browser. Type `new` and make a character named `malia1` with password `test`. Finish the tutorial's first steps by walking out with the arrow buttons.
2. Upright: is there an Interact button at the end of the top row, with the words split over two lines? Tap it. Does a page of choices open with a Back button top left?
3. Tap Look. Does the room's description print? Open Interact again and press and hold Look. Does a list of the things in the room open? Tap one: does it describe that thing?
4. Walk to a room with a person in it who has something to say (the town square or a shop). Open Interact. With one such person there, does Talk start the conversation at once? The conversation's menu has no buttons on the deck yet (they come in a later update): type a number to choose, or walk away to leave.
5. In a shop, open Interact, then Shop. Do you see List, Sell, Buy, Appraise and Offer? Tap List. Then tap Buy and buy the cheapest thing you can afford.
5a. Walk to the Lake & Ladle on the north road and go into its common room. Find the way down without typing a look at anything first: does the room's text show you the stair? Go down, open Interact, then Shop, and tap List: does Sly Tam list his goods?
6. Find something on the ground, or drop an item and open Interact. Does Get take it? With several things there, Get opens a page that stays open: take two in a row. If you tap a choice just as the page changes and the game says "That button was out of date. Try again.", the buttons go back to the start. That is expected: tap Interact again.
7. Fight a weak creature until it dies. There is no Attack button yet (it comes in a later update): type `attack` and the creature's name. Then open Interact. Do you see Corpse? Loot shows only when the corpse holds something: if it does, tap Loot, then open Interact again and check Loot is gone. Then Corpse, then Assess.
8. Find a bank. Open Interact. Does Bank show your balance when tapped?
9. Walk into a forest. Open Interact. Is there a Forage choice? Tap it. Does it show again only after a short wait?
10. Type `sleep`. Is the Interact button gone while you sleep? Type `wake`. Is it back?
11. Turn the phone on its side. Does the column beside the game have five rows, with Menu at the bottom right? Is every button comfortable to tap? Does Interact still open its page? With more choices than fit, does More show the rest? Tap Menu and open the Map tab: do its buttons fit inside the map card?
12. While a page of choices is open, tap a choice quickly twice. Does it act once, and do no wrong buttons get pressed as the page changes?
13. Anything that looked wrong, cut off, too small, or slow: take a screenshot and say which step.

- [ ] **Step 3: Record and act**

File each finding as a GitHub issue on `pruuk/DOGMud` (search first; `gh issue create --repo pruuk/DOGMud`), or fix it on the branch if it is this plan's flaw (project rule: a flaw found mid-task widens scope). Then Task 21 Step 5.

---

## Handed to later plans

- **3b:** Hint (D7: Interact's last item upright and the sideways row 5 shortcut while new, `Touch.HintUntilLevel` and the `Touch` section, D35), Look around under Look's long level (D8: Scan, Track), Wake in the other-exits cell asleep (D26, P10; Interact's cell stays empty asleep, R22), More and the wide deck (9.2, P9).
- **3c:** Attack, the combat state's Flee and moves in the T cells, contextual slots, Health's Y (D31, P11's Health half), and the D30 fold for a face with a long action, including a face whose tap and long press both open levels (decision B3).
- **3d:** Target, and Craft's enchant slot from it (P14).
- **3e:** Cast, last action (D22): Craft's tap repeating the last craft at a station and its long mark (B17); corpse-target spells and `FindRaiseCorpse` (P15).
- **3f:** prompt and dialogue buttons; until then those states show the T as B27 says and no role cells, and a conversation and picklock's prompt need a typed answer (the patch notes say so).
- **3g:** the corpse trigger on Corpse's long press, renew of a dropped spell, `Char.Event`.
- **3b (from P25 and review M8):** the Hood item, bare Track (Track with no target), and the own-pet item in Interact's level. The 3a-1 plan's handoff (its "Handed to later plans", from the Task 2 review) noted that `look` moves charmed mobs to the end of its roster and lists the viewer's pet, and asked whether Interact's order should mirror it. This plan's answer: no. Interact keeps `aimFigures`' room order (players, then mobs, as the room lists them). Items keep their cells by ref (A7), so the order only places a creature the first time it appears; `look` numbers twins in room order before it moves charmed rows to the end (`roomdetails.go:309-311` numbering, `329-340` the move), so the "#N" labels already agree; and a charmed mob gets no Talk (`conversation.TopicsFor`). The pet is not a creature in the room at all: it is `Character.Pet`, which `look` prints as "(your pet)" (`roomdetails.go:255-256`) and `VisibleHere` never lists, so it has no Interact row until 3b's pet item gives it one.
- **3f (review M1):** `buildLevel` hard-codes a Back in the first cell of every level, and B6's `More` counts that cell. A prompt or dialogue level that wants another first cell (a numbered list with its own Leave) must change both together.
- **3g (review M11):** `Item` needs a long-action field (a long press that runs a line, as `Face.Long` does for faces) for Corpse's long press (the corpse trigger), and the D30 fold must cover it: on a screen reader connection that long action becomes a tap item in a folded level, as B3 does for `LongSub`.
- **Device check (#834):** the finger-down patch (D12) on a real phone, as P28 asks.
- **Pointer-only clients (review M4, decision B27):** a desktop with Touch controls on Always, or a tablet driven by a mouse, gets no long press (`longpress.js` listens to touch events), so Look's "what is here" is out of its reach. Folding those levels into the tap, as D30 does for screen readers, needs the deck report to say the client has no touch and the server to fold on it; the first plan that adds another long level (3b's Look around) should settle it.
- **Run-time merchants (decision B11's "if wrong"):** a crafter mob with no template shop stocks one when it crafts (`internal/mobs/crafter.go:617`), and the `wealth-gold` planner can walk a merchant away from home to another shop room (`internal/planners/wealth_gold.go:49-66`). Neither happens in a room with a second merchant today as far as the content shows, and the R23 guard reads templates only; a run-time check belongs with any plan that makes merchants move.

---

## Self-review

**Spec coverage (every 3a-2 item to its task).**

| Item | Task |
|---|---|
| Owner rulings 2026-11-28 (typed rows, A1 kept, guard 9 measure) | 1, 12 |
| R22: Interact hidden asleep (layout), guard 5's asleep case, the punchlist step | 2 (Step 8), 11, 22 |
| R23: one merchant a room (content, guard), at run time too (Old Mabbot's reach, the wander guard, B42), Shop on the room's one merchant, a hidden merchant yields no Shop | 9, 10, 11 |
| Interact (7.1): Look (long press only when something is listed, B43), Talk (only an NPC with topics, B32), Consider (every figure below clear sight, B40), Search | 6, 11 |
| Get, Loot (D1), Corpse (D1, D24; alike below clear sight, B41), Container (P13, bound to each item, one label case) | 7, 11 |
| Open (P25, F36; the lock first, then its verbs, B5; gated on the commands' own key, lockpick and kit checks), Give, Steal, Plant | 8 |
| One parse of a figure's ref (`FigureRef`) and of a corpse ref (`FindCorpseIndex`) (review M8) | 4, 7 |
| Sly Tam reachable from the common room (stair prose and noun), his emotes true in the cellar, the lighting goldens re-recorded | 9 |
| Shop (D36 as amended by R23, P16), Bank (P25), Storage, Craft (D14, P14, P12 disenchant; light), Forage | 10 |
| Providers registered through `buttons.Register` (B1) | 6 |
| Role and shortcut providers do the press-time check (3a-1 final review); items bound to what Visible does not list (`Item.Holds`, B31) | 11 (guard), 2 (Holds), 6 (Interact has no line) |
| D19 duplicate labels, never `GetMobDuplicateIndex` | 4 |
| The stale-room gap in `aimFigures` (3a-1 Task 2 review), with the fixture audit | 4 |
| Salvage and Loot send `corpse!<serial>` (3a-1 Task 1 review) | 7 |
| D30 screen readers (the report or the account setting) | 2, 3 |
| P18 labels (server shortening keeping ` #N`, `Deck.CellChars`; client fallback) | 3, 12, 17 |
| `Level.More` vs the client's Back (3a-1 final review) | 2 (B6), 17 |
| P24 interim content | B27; 17, 18 |
| Guards 1, 4, 5, 6 on the spec fixtures with the real provider | 11 |
| Guard 7 (touch targets: 800x304, 780x304 with the Map card floor; labels across the data, twins distinct; no two labels alike in one built level) | 14, 12, 3, 11 |
| Guard 8 (client behaviour, every row of section 6's table, the stay hold with Menu and Back exempt, the room change hold, the keyboard rule) | 16, 17, 18 |
| The page-wiring tests that pin Task 18's text (`touch-frame.js`, `webclient-input-queue.test.js`) | 18 |
| Guard 9 with the real provider | 12 |
| P28 (rotation, page boundary, blinded, corpse below full sight, container contents, invisible creature, late Level, state change) | 11, 16, 17, 18 |
| Deck report and its re-send on reconnect before `Char.Buttons` (D40) | 15, 18 |
| Rendering `Char.Buttons` and `Char.Button.Level` | 17, 18 |
| One Open outstanding, 2 s, matching seq, reset clears the Open, 500 ms hold, `stay`, keyboard rule | 16 |
| P2 client, P3, P5, P6, P7 client (rotation test), P8 | 16, 17, 18 |
| D12 long press through `longpress.js`, patch in place, the press names the touched button | 17, 18 |
| The 5x3 sideways column (R19, D37) | 14 |
| Map tab renders the same top-level ids (P11 client) | 17 (test), 18 |
| Coverage rows pending 3a-2 get their homes | 13 |
| Balance numbers in `config.yaml` | none (B28) |
| `context.md` and `docs/README.md` | 19 |
| Gate (the desktop page unchanged included), PR, Malia's check | 20, 21, 22 |

Gaps, said plainly: the caster, talk list, card, prompt and party fixtures are later plans'; Health's Y is 3c's; the S21 finger-down device check is #834's; Hood, bare Track and the pet item (P25) are 3b's; a long press for pointer-only clients and a run-time merchant check are handed on (see "Handed to later plans").

**Placeholder scan.** Searched for "TBD", "TODO", "fill in", "similar to", "as above", "etc.": none in a step. Two steps tell the implementer to read named lines before pasting (the catalogue move in Task 5, and test helper names in Tasks 4, 6 and 8); each names the file, the lines and what to keep.

**Type consistency.** `buttons.Item.LongSub string`, `Item.Holds func(*Context) bool`; `itemSeen(*Context, Item) bool`; `cellShown(state, cell string) bool` (Interact free and combat only); `Context.ScreenReader bool`; `foldStep`, `foldItem(Item) Item`, `cleanPath(Descriptor) Descriptor`, `foldedTap(*Context, Provider, Descriptor) (*Item, bool)`; `ownedCells(connections.DeckReport) int`; `ShortLabel(string, int) string`, `labelWrap(string, int) []string`, `labelOrdinal`, `distinctLabels([]Item, []int, int) (short, full []string)`; `users.StoreReportedScreenReader(ConnectionId, bool) bool`; gmcp `buttonsSettingChangedHandler(events.Event) events.ListenerReturn`; `conversation.TopicsFor(*mobs.Mob) *dialogue.DialogueFile`; `rooms.(*Room).PerceivedMobOrdinals(*characters.Character) map[int]int`; `actions.VisibleLabels(*users.UserRecord, *rooms.Room, Visible) map[string]string`, `actions.FigureRef(string) (id int, player bool, ok bool)`; `actions.ForageableBiome(*rooms.Room) bool`; `actions.BuyChoice{Label, Request}`, `BuyChoices(Actor, *mobs.Mob, *users.UserRecord) []BuyChoice`, `choicesNamed([]string) []BuyChoice`, `shelfCap() int`, `shelfChoiceNames(Actor, *shops.ShopInventory, time.Time) []string`, `inventoryCatalog(Actor, *shops.ShopInventory, time.Time) ([]inventoryEntry, []string, []string)`; `actions.DefuseMinRank`, `actions.FindDisarmKit(*characters.Character) (items.Item, bool)`; usercommands `keyFor(*characters.Character, string, gamelock.Lock) (bool, items.Item, bool)`, `findLockpicks(*characters.Character) (items.Item, bool)`, `interactProvider`, `interactAction{key, combat, item, level}`, `interactActions`, `interactScan`, `newInteractScan`, `lineFor`, `mobOf`, `awake`, `lookThing`, `(*interactScan).lookThings() []lookThing`, `(*interactScan).considerThings() []actions.VisibleThing`, `(*interactScan).corpseOf(string) *rooms.Corpse`, `(*interactScan).creatureCorpse(*rooms.Corpse) bool`, `lockTarget`, `(*interactScan).lockActions(lockTarget) []buttons.Item`, `(*interactScan).actionableLocks() []lockTarget`, `holdsKey`, `quoteName`, `carriedItem`, `carries(string) func(*buttons.Context) bool`, `inContainer(string, string) func(*buttons.Context) bool`, `recipeHolds(string) func(*buttons.Context) bool`, `(*interactScan).shopShown() bool`, `(*interactScan).dealer() (merchant, bool)`, `merchant`, `enchantingCircle`; test helpers `talkative(t *testing.T, ids ...int)`, `putAsleep`, `sceneNamed`, `deckWords`, `setLamp`, `blindForSpeechTest` (existing, `speech_sight_wrapper_test.go:48`), `hideForAmbushTest` (existing); guards `twoMerchantRooms([]*rooms.Room, map[int]*mobs.Mob) []string`, `wanderingMerchantClashes(*testing.T, []*rooms.Room, map[int]*mobs.Mob) []string` (calls the existing `wanderReach(*testing.T, *rooms.Room, int) []*rooms.Room`, `shop_night_trade_guard_test.go:408`; not redeclared), `merchantWorld(*testing.T) ([]*rooms.Room, map[int]*mobs.Mob)`, `shopMob(int, string) *mobs.Mob`, `twinClashes`, `mobName`. JS: `TD.cellCharsFor(btn, labelPx, spacing)`, `deckReport(s, touch, cellChars)`, `deckStart()` (state fields `level, page, guardUntil, stayUntil, top, srv, pending, seq`), `stateWith(st, over)`, `buttonsIn(st, msg, now)`, `levelIn(st, lv, roomNum, now)`, `openTimedOut(st, now)`, `afterTap(st, r)`, `roomIn(st, lastNum, num, model, now)`, `tap(st, c, now, long, o)`, `levelCells(lv, s, page, pending)`, `deckCells(model, s, st)`, `patch(deck, list, doc)`, `OPEN_TIMEOUT_MS`, `SIDE_EDGES`, `SMALL_SPACING`; dashboard `setDeckSender(press, type, open, report)`, `deckConnected`, `setButtons`, `setLevel`, `deckLongPress`, `setDeckQueueFull`, `_now`, `_reportDeck`, `_labelPx`, `_deckFingerDown(i, which)`, `_deckFingerUp()`, `_fingerCell`; test constant `MAP_CARD_MIN` (156). Each is used with these signatures in every later task.

**Dash scan.** Searched this file for the em dash and en dash characters: none.

---

## Open questions for the owner

1. **Split the plan?** It is 22 tasks: 13 server and content (invisible on their own but for Sly Tam's move) and 9 client, test and ship. Splitting into 3a-2 (server Interact and the cellar, Tasks 1 to 13, one PR with nothing a player sees on the deck) and 3a-3 (the client and Malia's check, Tasks 14 to 22) gives two smaller PRs and reviews, but Malia can test nothing until 3a-3 lands, and the server half would merge without a client exercising it. My recommendation: keep one plan and one PR, because the client is what proves the server half, and Malia's check is the point of this slice. Keep it whole, or split?

(Not a question, for the plan review: the named departures from the spec sit in "Corrections to the spec's facts", among them Give's label (B21), Consider listing every figure below clear sight (B40), Bank and Storage (B16) and part of P25 moved to 3b.)

(The draft's questions 2 and 3 are settled: Defuse on every locked lock stays, with the corrected reason in B14, and per-merchant shop grammar is not needed by owner ruling R23.)
