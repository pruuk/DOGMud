# Touch command bar, plan 3a-1: the server groundwork (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The server side of the whole button protocol, with no button a player can see yet: `internal/buttons` issues every kind of id (role, shortcut content, level item, Back, menu), builds the top level as data on the client's reported grid, opens levels and resolves presses with the press-time object check, and accepts providers that later plans register; `Client.Display` carries the deck; `actions.VisibleHere` lists what a player can see; corpses get serials; presses skip player aliases; a coverage table homes or types every registered player verb; guards 1, 2, 4, 5, 6 and 9 run against fixtures and a test provider.

**Architecture:** `internal/buttons` grows from movement to every kind. `ids.go` holds a per-player record (`held`) beside the movement ids under the package's one mutex. `layout.go` names the top level's cells and places them on the upright 2x6, wide 2xN and sideways 5x3 grids (spec section 5). `top.go` builds `Char.Buttons` (`BuildTop`, `Signature`). `provider.go` is the `Provider` interface and registry. `level.go` opens levels (`Open`), resolves presses (`Press`), keeps item cells, expires levels and refreshes `stay` levels; `walk.go` walks every button for the guards. `modules/gmcp` sends `Char.Buttons` from a once-a-round watcher modelled on `Room.Info`'s, answers `Char.Button.Open` with `Char.Button.Level`, resolves `Char.Button.Press` for every kind, and stores the deck from `Client.Display`. `world.processInput` queues `events.ButtonLineDone` after a press so a `stay` level is rebuilt from what the command left (P1).

**Tech Stack:** Go 1.25 (module `github.com/GoMudEngine/GoMud`), testify, `gopkg.in/yaml.v2`, guards in `internal/guards`. No JavaScript changes.

**Spec:** `docs/superpowers/specs/2026-11-27-touch-command-bar-design.md` (revision 5, owner approved; issue #779, epic #783). The owner split the spec's plan 3a in two: this plan, 3a-1, is the server groundwork; 3a-2 is the client and the Interact providers (see "Handed to 3a-2" at the end). This plan covers section 6 (protocol, server side), D16 (corpse serials, `FindCorpseIndex` only), D18 (`VisibleHere`), D25 (state order), P1 to P4 (server half), P11, P12 (the table), P18 (the deck report's field only), P19, P20, section 7.5's coverage table, and guards 1, 2, 4, 5, 6 and 9 in the form that runs before any production provider exists.

**Branch.** Execute on `feature/779-touch-command-bar-3a1`, branched from `master` (at `416bd69be` or later; the spec PR merges first or the spec file comes along). Every commit below builds and passes its tests.

**Rules every task follows (brief every subagent on these):**
- Edit files with the Edit and Write tools only. No `sed -i`, no Python read-modify-write, no `>` into tracked files (`guard.py` H3).
- `git add` named paths only; never `-A`, `.`, `--all`, never `git commit -a` (H1). Never stash (H6). Never `--no-verify` (H2).
- No em or en dashes in code comments, docs or player text. Player text follows `dogmud-player-copy`.
- Every task that changes production Go also runs `go test . ./internal/guards/ -count=1` before its commit.
- A new test is trusted only after it was seen red: every task has a sabotage step. Restore the exact line afterwards and re-run.
- Every package touched keeps its `context.md` accurate; Task 14 does the sweep, and `tools/context_md_audit.py` runs in the final gate.
- Commit messages through a quoted heredoc, ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- `S` below is the session scratchpad directory, written out in full when a command uses it.

---

## Facts verified against source (2026-11-27, read on `master` at `416bd69be`)

Read with Grep, `sed -n` in chunks under 400 lines and the codegraph index, at the time of writing. Negatives name the search that could have found the thing.

| # | Fact | Where |
|---|---|---|
| F1 | `internal/buttons` holds movement only: `fixedIds` (`north` m1, `south` m2, `east` m3, `west` m4, `up` m5, `down` m6); `issued{roomId, byName, byId}`; `mu sync.Mutex` guards `issuedTo` and `marksOf`; `MovementIds(userId, room, known)`; `issue`; `newId()` is `x` + `util.RandomHex(4)`; `Resolve(userId, roomId, id) (string, bool)`; `Forget(userId)` deletes `issuedTo` and `marksOf` | `internal/buttons/buttons.go:23-25, 44-55, 65-84, 87-110, 128-130, 137-152, 155-160` |
| F2 | Dark marks: `marksOf` (guarded by `mu`), `RecordDarkMark`, `DarkMarks`, `ClearDarkMarks` | `internal/buttons/darkmarks.go:21, 27-43, 49-61, 64-68` |
| F3 | `util.RandomHex(n)` returns `2n` hex digits from `crypto/rand` | `internal/util/lockseed.go:32-38` |
| F4 | `pressButton(u, id) bool`: returns false while `u.GetPrompt() != nil`; `buttons.Resolve`; a stale id sends `refusal.StaleButton` once (`events.IsQueued(RoomExitsChanged)`) and queues `RoomExitsChanged`; a good id is `u.CommandFlagged(line, CmdTyped\|CmdFromClient\|CmdButton)` | `modules/gmcp/gmcp.ButtonPress.go:40-54` |
| F5 | `pressButton` has 11 call sites: `gmcp.CharOp.go` once, `gmcp.ButtonPress_test.go` 7, `gmcp.ButtonPress_queue_test.go` 3 | `grep -rn "pressButton("` |
| F6 | `GMCPCharOp{ConnectionId, Command, Payload}`; `handleCharOp` runs on MainWorker; `Char.Button.Press` decodes `{"id": string}` only, resolves the user with `userIdForConnection`, checks `AIRateLimited`, calls `pressButton(u, req.Id)`; `Char.Action.Try` defers while `u.MenuOrPromptOpen()` | `modules/gmcp/gmcp.CharOp.go:27-31, 38, 134-137, 162-185` |
| F7 | The MainWorker list in `HandleIAC`: `Char.Automation.Set`, `Char.Automation.Remove`, `Char.Action.Try`, `Char.Quests.Focus`, `Char.Quests.Abandon`, `Char.Button.Press`, each queued as `GMCPCharOp` with a copied payload; `Client.Display` is queued as `GMCPClientDisplay` | `modules/gmcp/gmcp.go:408-416, 432-436` |
| F8 | `isGMCPEnabled(connId)` (accepted and hello received); `isWebClientConnection(connId)` (`Client.Name == "WebClient"`); `GMCPOut{UserId, Module, Payload any}` marshals a non-byte payload with `json.Marshal`; `userIdForConnection` loops active users | `modules/gmcp/gmcp.go:79-86, 92-97, 103-109, 501-508, 597-620` |
| F9 | `clientDisplayHandler` listens to websockets only, stores `screenreader`, `rows`, `cols` through `users.StoreReported*`; logs "ignored" when no key it knows came and `cols` is bad; `reportedCols`, `reportedRows`, `reportedScreenReader`, `hasColsKey` decode with pointer fields | `modules/gmcp/gmcp.ClientDisplay.go:26-29, 41-67, 71-79, 82-90, 95-103, 107-112` |
| F10 | `connections.ClientSettings{Display, MSPEnabled, SendTelnetGoAhead, AsciiMode, ScreenReader, MTTSReported, TermTypeReplies, TermTypeLast, NAWSReported}`; no deck field; `UpdateClientSettings(id, change)` under the connections lock; `GetClientSettings(id)` returns a copy; `ConnectionId = uint64`; `RegisterTestWebsocketConnection`, `UnregisterTestConnection` | `internal/connections/clientsettings.go:12-33`; `connections.go:22, 337-346, 354-361, 394, 410` |
| F11 | Production code changes connection settings only through `UpdateClientSettings` (guard) | `internal/guards/client_settings_update_guard_test.go:15-37` |
| F12 | `users.StoreReportedRows(id, rows) int` clamps and writes only on a change; `StoreReportedCols` the same; `StoreReportedScreenReader` | `internal/users/wrapwidth.go:39-47, 52-60`; `internal/users/screenreader.go:88-92` |
| F13 | `buildRoomExitsInfo(user, room, sight) roomExitsInfo` reads `rooms.KnownExitsAt`, `rooms.ForDeck(known, userId)` and `buttons.MovementIds`; `despawnHandler` calls `buttons.Forget` and `forgetSentRoomExits`; `roomChangeHandler` clears dark marks | `modules/gmcp/gmcp.Room.go:122-160, 137, 169-226, 290-296, 300-313` |
| F14 | The `Room.Info` watcher: `lastSentRoomExits map[int]string` with its mutex; `roomExitsSignature` is a `strings.Builder`; `roomExitsDue(u)` builds and compares; `roomExitsWatchHandler` on `NewRound` skips `UserId 0`, nil character and non-GMCP connections | `modules/gmcp/gmcp.RoomExitsWatch.go:30-36, 43-69, 88-99, 104-117` |
| F15 | `rooms.KnownExitsAt(r, c, sight) KnownExitList` (dark: no exits); `rooms.ForDeck(known, userId) (KnownExitList, map[string]string)` drops instance exits the player may not enter | `internal/rooms/known_exits.go:86-89, 376-388` |
| F16 | `TryCommand(cmd, rest, userId, flags)` expands aliases once, `actions.ExpandAliases(cmd, rest, user.TryCommandAlias)`; returns `false, nil` when nothing ran | `internal/usercommands/usercommands.go:343, 368, 589` |
| F17 | `actions.ExpandAliases(verb, rest, userAlias func(string) string)` applies the user alias when `userAlias != nil`, then the system alias (`keywords.TryCommandAlias`) | `internal/actions/aliases.go:23-37` |
| F18 | `isKnownCommandLine(user, room, line)` splits with `SplitInput`, expands with the user's aliases, accepts a registered command (admin by role) or a non-unknown `fallbackRoute`; callers: `portalstake.go:34`, `button_roundtrip_test.go:44,58,119`, `go_secret_exit_test.go:186` | `internal/usercommands/usercommands.go:649-661, 666-679, 684-695` |
| F19 | `UserRecord.TryCommandAlias(input)` reads `u.Aliases`; the only user-alias expansion points are `TryCommand`, `isKnownCommandLine` and `actions.ActionReadiness` | `internal/users/userrecord.go:343-355`; `grep -rn "TryCommandAlias"` |
| F20 | Macros are keyed `=<digit>` (`cmdSetMacro` reads `setTarget[1]`), so no button line (never starting `=`) can name one | `internal/usercommands/set.go:648-657`; `world.go:1140-1141` |
| F21 | `button_roundtrip_test.go` holds guard 1's movement slice: `TestButtons_EveryIssuedMovementIdRoundTrips`, `issuedFor`, `TestButtons_ASharedNameLeadsWhereTypingDoes`, `TestButtons_RoundTripGuardCanFail`; imports `testing`, `buttons`, `exit`, `gamelock`, `rooms`, `require` | `internal/usercommands/button_roundtrip_test.go:1-122` |
| F22 | `seedAllRegistries()` seeds room 1 (lit, `Lamp 60`, exit north, players 1 Aliceia and 2 Bobrick, mob instance 100 "Skeleton"), items 10001 Iron Sword and others; `getTestUserAndRoom(t)` returns user 1 and room 1 | `internal/usercommands/usercommands_test.go:115-376, 379-386` |
| F23 | `rooms.Corpse` has no id field (`UserId, MobId, Character, RoundCreated, Prunable, WasCharmed, CorpseName, CorpseDescription, Loot, OwnerUserIds, LootMode, RoundOwnedUntil, RRAssignee, AssessedBy`); value-receiver `DisplayName`, `NameAt(d)` | `internal/rooms/corpse.go:43-76, 121, 151` |
| F24 | `Room.Corpses []Corpse` is `yaml:"-"` (never saved); `AddCorpse` appends; callers `hooks/Death_MobLoot.go:91`, `hooks/Death_PlayerCorpse.go:60`; removals by slice index at `rooms.go:183, 231`, `hooks/companion_summon.go:85`, `mobcommands/consume.go:40` | `internal/rooms/rooms.go:125, 164-166`; `grep -rn "AddCorpse(\|Corpses = append("` |
| F25 | `FindCorpseIndex(searchName, viewer)`: below full sight (any viewer whose `ParticipantSight` is not `SightFull`, `SightNone` included) every corpse answers to "corpse", newest first; at full sight by stem; `FindCorpse` wraps it | `internal/rooms/rooms.go:1700-1706, 1719-1792` |
| F26 | `FindRaiseCorpse` has its own grammar (`ParseRaiseTarget`, `SelectRaiseCorpse`) over `room.Corpses`; salvage tries `user.Character.FindItem(rest)` first, then `room.FindCorpse(rest, ...)`; `FindItem` reads a handle only with the `@` sigil and otherwise matches item names by prefix | `internal/actions/cast_raise_corpse.go:139-154`; `internal/usercommands/salvage.go:40-49`; `internal/characters/inventory.go:549-557`; `inventory_handle.go:16-27` |
| F27 | `aimFigures(viewer, selfUserId, room) []string` lists perceived players (not self) as `@<id>`, then perceived mobs as `#<id>`, in room order; `AimBySight` wraps `aimAtSight` with `messaging.ParticipantSight` | `internal/actions/sight_aim.go:66-71, 158-174` |
| F28 | The light rule `look` uses: `ResolveLook` reads `messaging.ParticipantSight(char, room)`; `SightNone` refuses; the room view lists floor items skipping `!IsValid()` and `IsFixture()`, containers through `room.ContainerVisibleTo`, corpses at shapes by `NameAt(SightShapes)` and none at `SightNone` | `internal/actions/look.go:78-104`; `internal/usercommands/look.go:840-845, 873-881`; `internal/rooms/roomdetails.go:375-400` |
| F29 | `SightFull = 0`, `SightShapes`, `SightNone` (best to worst); `ParticipantSight(observer, room)`; `UnseenNoun(SightShapes)` is "a figure" | `internal/messaging/pipeline.go:36-40`; `predicates.go:56`; `hidenames.go:42-47` |
| F30 | Id forms: `Item.ShorthandId()` is `!<ItemId>:<uuid>` (pointer receiver); `Mob.ShorthandId()` is `#<InstanceId>`; `UserRecord.ShorthandId()` is `@<UserId>`; `items.FindMatchIn` reads the `!` form | `internal/items/items.go:586-592, 715-748`; `internal/mobs/mobs.go:895-897`; `internal/users/userrecord.go:357-359` |
| F31 | `Room.ContainerVisibleTo(char, name)` and `FindVisibleContainerByName`; `Room.Containers map[string]Container` | `internal/rooms/rooms.go:117, 2511-2531` |
| F32 | `Character.Perceives(other)` is "not hidden, or I see hidden"; `IsHidden` reads the awareness machine; shadowing needs hidden | `internal/characters/character.go:974-979, 1048-1056`; `skill.skullduggery.shadow.go:17-21` |
| F33 | `Room.GetMobDuplicateIndex` counts every mob in the room, hidden ones included; the `look` roster counts only perceived mobs itself | `internal/rooms/rooms.go:2392-2440`; `internal/rooms/roomdetails.go:263-307` |
| F34 | `UserRecord.MenuOrPromptOpen()`, `HasOpenMenu()`, `GetPrompt()`, `StartPrompt(cmd, rest)`; `OpenMenu` builds a new `*openMenu` each time | `internal/users/userrecord.menu.go:42-53, 105-117`; `internal/users/userrecord.go:871, 912-918` |
| F35 | `prompt.Question.Menu *menu.Menu`; `AskMenu` reuses the question for the same heading and assigns a new menu copy each time (P29) | `internal/prompt/prompt.go:34-45, 138-159` |
| F36 | Asleep is `Character.HasConditionFlag(conditions.Sleeping)`; combat is `Character.IsInCombat()` (combat phase machine) | `internal/conditions/conditionspec.go:64`; `internal/characters/character.go:832-834`; `internal/actions/sleeping_target.go:27-29` |
| F37 | `events.Input{UserId, MobInstanceId, InputText, ReadyTurn, Flags, Seq}`; `events.CmdButton` flag; `InputDone{UserId, Seq}` at priority 99, which a guard keeps unique | `internal/events/eventtypes.go:96-107, 172-182`; `internal/events/const.go:54` |
| F38 | `processInput` defers `queueInputDone(userId, seq)` for typed lines; a `CmdButton` line is dropped while a prompt is open; a source test pins the defer with a regexp | `world.go:1047-1049, 1063-1070, 1114-1116`; `world_input_done_test.go:65-77` |
| F39 | `events.RoomChange{UserId, MobInstanceId, FromRoomId, ToRoomId, Unseen}`; `PlayerDespawn{UserId, RoomId, ...}`; `NewRound{RoundNumber, TimeNow}`; a unique event implements `UniqueID() string` and merges while queued | `internal/events/eventtypes.go:307-323, 424-430`; `internal/events/events.go:104-106, 218-227`; `internal/events/roomexits.go:15-31` |
| F40 | Plugin user commands: `Plugin.AddUserCommand(cmd, f, allowWhenDowned, isAdminOnly)` only stores into `p.Callbacks.userCommands` (no in-combat flag); `plugins.Load` registers them at load; `registry` is `pluginRegistry []*Plugin` | `internal/plugins/plugins.go:34, 55, 69, 270-281, 518, 556-558` |
| F41 | Module player commands: `auction`, `trash`, `follow`, `mudletmap`, `mudletui`, `checkclient`, `discord`, `leaderboard`, `time`, `weather` (plugin path); admin `aicompanion`, `ai-flag`, `ai-list`; the seven `companion-*` verbs register in `registerCommands` from `onLoad`, only when the module is on, five of them allowed in combat | `grep -rn "AddUserCommand(\|RegisterCommand(" modules`; `modules/aicompanion/aicompanion.go:227, 233-254, 584-591` |
| F42 | `userCommands` literal: 198 entries, 50 admin only (counted from `usercommands.go:69-272`), plus `portalstake` from `portalstake.go:14-16`; `GetCommandRegistry()` returns a snapshot; `RegisterCommand(cmd, f, downed, inCombat, admin)` | `internal/usercommands/usercommands.go:69-272, 742-756` |
| F43 | `internal/guards` runs every test from the repo root (`TestMain`), imports `_ "github.com/GoMudEngine/GoMud/modules"` in the command parity guard | `internal/guards/testmain_test.go:73-112`; `command_parity_guard_test.go:12-13` |
| F44 | The config section pattern: `configs.Config` holds one struct per top-level section (`Server` ... `Playtest`), each mirrored by a top-level key in `_datafiles/config.yaml`; no `Touch` section: `grep -n "^[A-Z][A-Za-z]*:" _datafiles/config.yaml` lists 20 keys (`Server` at 32 ... `Modules` at 2861), none `Touch` | `internal/configs/configs.go:44-81`; `_datafiles/config.yaml` |
| F45 | `refusal.StaleButtonLine` is "That button was out of date. Try again."; `NotHereCreatureLine`, `NotHereThingLine` | `internal/refusal/button.go:7-10`; `internal/refusal/nothere.go:11-14` |
| F46 | `menu.Confirm(question, yes, no) Menu`; `menu.Menu`, `menu.Entry`, `menu.Session` | `internal/menu/resolve.go:132`; `internal/menu/menu.go:36-64`; `internal/menu/session.go:4-24` |
| F47 | `gmcpFrame(body)` builds an IAC frame for `HandleIAC` tests; `exitsFixture(t, lamp)` seeds room 9720 (exits north, up, northeast, out, secret west, temporary portal), viewer 9722 on connection 97722, Kesh 9723, mob 721 "Grave Wight", item 999981 "Grey Pebble"; lamp 60 is full sight, 30 shapes, 0 none | `modules/gmcp/gmcp.Relay_test.go:16`; `gmcp.RoomExits_test.go:26-37`; `gmcp.RoomSight_test.go:22-63, 79-95` |
| F48 | `GMCPSettings.Client.Name` marks the web client in tests (`web.Client.Name = "WebClient"`) | `modules/gmcp/gmcp.go:135-144`; `gmcp.Relay_test.go:92` |
| F49 | Baseline of `python tools/context_md_audit.py` on master: 156 packages checked, 13 with phantom symbols, 25 phantom symbols; none in buttons, gmcp, actions, rooms, users, events, usercommands, plugins, aicompanion or guards | run 2026-11-27 |
| F50 | `docs/README.md` row for `internal/buttons/context.md` is line 223; the touch plan rows sit around line 393 | `docs/README.md:223, 393` |

### Corrections to the spec's facts (found while writing this plan)

| Spec claim | What the code says |
|---|---|
| F1: modules add "`follow`, `auction`, `trash`, seven `aicompanion` ones, never allowed in combat" | The list is short by seven player verbs (`mudletmap`, `mudletui`, `checkclient`, `discord` at `modules/gmcp/gmcp.Mudlet.go:104-107`; `leaderboard` `modules/leaderboards/leaderboards.go:61`; `time` `modules/time/time.go:49`; `weather` `modules/weather/weather.go:54`), and five of the seven `companion-*` verbs are allowed in combat (`modules/aicompanion/aicompanion.go:585-591`). The plugin path never sets in-combat (`internal/plugins/plugins.go:276-280`) |
| F6: `events.Input` "carries UserId, text, ReadyTurn and Flags only" | It also carries `MobInstanceId` and `Seq` (`internal/events/eventtypes.go:172-182`) |
| F20 and D19: `look` writes `guard #1` "using `room.GetMobDuplicateIndex`" | The room roster counts perceived mobs itself (`internal/rooms/roomdetails.go:263-307`); `GetMobDuplicateIndex` counts hidden mobs too (`rooms.go:2392-2440`), so a label built from it would number a hidden twin. Handed to 3a-2 (decision A18) |
| Section 6: "`TryCommand` skips `ExpandAliases`" for a press | `ExpandAliases` applies the user alias and then the system alias (`internal/actions/aliases.go:23-37`); skipping it would drop system aliases too. This plan passes no user-alias function instead (A10) |
| (not the spec) `command_parity_guard_test.go:12` says the modules "register commands of their own at init" | Plugin commands reach the registry only in `plugins.Load` (`plugins.go:556-558`), so that audit does not see module verbs. Reported, not changed here |

---

## Decisions taken without asking

Numbered A1 to A27 so they never collide with the spec's D numbers.

| # | Decision | Why | If wrong |
|---|---|---|---|
| A1 | **What `Char.Buttons` sends with no providers.** Free state: the six T cells (fixed ids `m1`..`m6`, `dim` and the aria "No way <dir>" when no known deck exit goes that way, never dim in the dark) and the other-exits cell (a role id, kind `other-exits`, `dim` when no other exit). Asleep: the T only (D26 keeps the other-exits cell for Wake, plan 3b). Combat, prompt and dialogue: an empty `top`. Role and shortcut cells appear only when a provider fills them | The spec's skeleton as data; the server never sends a button it cannot resolve; 2b's client keeps the other-exits slot drawn when empty, so it stays, dimmed | `BuildTop` shows the roles as dimmed placeholders instead |
| A2 | Move cells carry id, cell, label, base aria and dim only. `Room.Info` stays the source of the T's states (locked, dark marks, the Dark tile) and of the other-exits list, whose tap stays client-local as in 2b | No second copy of exit state | An other-exits provider serving the list as a level |
| A3 | `Signature` keeps the top level's ids, where the spec says "hashes content without ids" | At the top an id changes only with content (roles and moves are fixed for the session; a shortcut's id is its content), so blanking ids would hide new content with the same label | Blank ids and add `Face.Key` to the signature |
| A4 | Cells are row-major and 0-based over the reported grid; `reserved` uses the same numbers. A level item's `cell` is its place in the level's full list (holes allowed); the client lays the list onto pages (P5, 3a-2). A level's Back is drawn top left whatever its cell | One numbering; paging is client-side by the spec | Number level cells per page on the server |
| A5 | Grids: rows 2 and cols 6 upright; rows 2 and cols over 6 wide; rows 5 and cols 3 sideways (R19). Any other grid, or `touch` false, gets no `Char.Buttons`. Clamps: rows 1 to 8, cols 1 to 24, `cellChars` 0 to 40, reserved cells inside the grid, as input limits in Go | The spec names these three shapes; clamps are input validation like `MinWrapWidth`, not balance | Add a grid to `GridOf` and its places |
| A6 | `Char.Button.Level` carries `back` as a Button object (null at the first level, whose Back is client-local, P4) and adds `state` and `room` (P2); `more` is true when the list's last cell is past the cells the level owns | The spec's field list with P2's two fields | Rename before 3a-2 renders it |
| A7 | Item cells are remembered per level descriptor while the player stays in the room and state; a room, state or deck change forgets them | Guard 4: one creature arriving or leaving moves no other item, across a `stay` refresh and a reopen | Remember only across a `stay` refresh |
| A8 | Shortcut cells in this plan: sideways row 5 only (`shortcut-1`, `shortcut-2`). Combat slots, wide-deck groups and the asleep Wake cell come with 3c and 3b. One provider per slot; the ranking arbiter for contextual slots comes with 3c | YAGNI; enough to build and test shortcut ids | Add the cells to `layout.go` now |
| A9 | Menu ids: `IssueMenu` replaces the player's previous menu ids (one menu or question is open at a time); the owner is compared by identity (pass a pointer). A press on a menu id is stale in 3a-1; plan 3f wires `processInput` | The id plumbing 3f needs and no more | Keep earlier menus' ids resolvable to their own owner |
| A10 | Presses skip player aliases by passing a nil user-alias function to `ExpandAliases`; system aliases still apply. `isKnownButtonLine` is the guard's twin of `isKnownCommandLine` | Spec section 6's intent; see the correction above | Skip `ExpandAliases` entirely |
| A11 | P1's mechanism: `processInput` defers `events.ButtonLineDone{UserId}` for a `CmdButton` line; `modules/gmcp` rebuilds the open `stay` level once per noted press, with its first `seq` and `parent` | The level must be built after the command ran; `InputDone` cannot tell a press from a typed line | Carry a flag on `InputDone` |
| A12 | Any text starting `corpse!` is the id form: a bad or zero serial names nothing and never falls through to a name. The id form answers at every sight, as the generic word "corpse" already does (F25). Serials come from one process-wide counter, never saved | D16 "parsed first"; F24: corpses are never saved | Refuse the id form at `SightNone` |
| A13 | P15 is not in 3a-1. Salvage needs no change: its inventory match cannot take `corpse!N` (the handle sigil is `@`; no item name starts `corpse!`), so it falls to `FindCorpse`, which now parses it (F26). `FindRaiseCorpse` has its own grammar and its only button comes with corpse-target spells in 3e | No button names a corpse for raise or salvage before 3a-2 and 3e | Parse `corpse!` in `ParseRaiseTarget` now |
| A14 | The coverage table lives at `internal/buttons/coverage.yaml`. The status choices the spec did not make (each is a row the owner can flip): typed only for `ask`, `fine`, `payfine`, `sethome`, `share`, `show`, `afk`, `biome`, `history`, `map`, `motd`, `default`, `spells`, `rename`, `reload`, `noop`, `printline`, `start`, `zombieact`, `portalstake`, `character`, `time`, `weather`, `leaderboard`, `discord`, `checkclient`, `mudletmap`, `mudletui`, the seven `companion-*` verbs, `shout` and `gc` (with the channels and guild), `auction` (amounts); panel 4b for `gearup`, `keyring`, `trash`; homes for `lock` (Interact > Open > Lock, owner 2026-11-27), `offer` (Interact > Shop > Offer), `defuse` (Interact > Open), `disenchant` (Interact > Craft, P12), `stow` (Interact > Storage), `flee` (the combat top level); subcommand form rows only where a form's place differs from its verb's (`bank deposit`, `bank withdraw`, `loot pass`, `party accept/autoattack/chat/invite/leave/say`, `track stop`) | Guard 2 needs every verb decided or pending; P12 names most of these | Edit the row; the guard re-checks it |
| A15 | A "pending" row names a touch plan (`3a-2`, `3b` .. `3g`); it fails once `docs/superpowers/plans/completed/` holds a file whose name contains `touch-command-bar-<plan without the dash>-` or `.` (P20) | Plan files for 3b and later do not exist yet; the naming is this plan's | Name full plan paths once they exist |
| A16 | Guard 2 reads module commands without registering them: `plugins.PendingUserCommands()` and `aicompanion.PlayerCommandNames()` | Registering them in the guards binary would change the command parity guard's input | Run `plugins.Load` in a fixture |
| A17 | No `Touch` section in `config.yaml` in this plan: it has no tuning number. The first plan with a `Touch` key (3b's `HintUntilLevel`) adds the section (D35) | YAGNI; the balance rule still holds | Add an empty `Touch` section now |
| A18 | `Visible` carries no duplicate index in 3a-1 (labels come with providers); 3a-2 counts perceived creatures only, by extracting the roster's count, never `GetMobDuplicateIndex` (correction above) | Guard 5: a label must not number a hidden twin | Add the index now |
| A19 | The other-exits cell gets a role id (`RoleId(user, "other-exits")`) | Every non-movement id is opaque | Give it a fixed id like `m7` |
| A20 | The server treats a long press on a button without `long` as a tap (the client's rule, section 6), and a Press on a button that opens a level as stale | One rule on both sides; a level is opened, never pressed | Refuse a long press on a button without `long` |
| A21 | (owner 2026-11-28) Guard 9 measures the per-round build (a test provider reading `VisibleHere`) against `roomExitsDue` two ways. Allocations fail above 2x: count per op (`testing.AllocsPerRun`) and bytes per op (`testing.Benchmark` with `ReportAllocs`), each at most twice the check's, in every build including `-race`. Time fails only above 4x, best of three `testing.Benchmark` runs (see A26). Chosen over timing only at 2x, allocations only, and retries | Allocations are deterministic; time on a shared runner is not. Five samples on one loaded box: time ratio 1.47, 1.57, 1.84, 1.78, 3.15; allocations 37 check, 35 build (0.95) every sample; bytes 5960 check, 6865 build (1.15) every sample. Under `-race -coverprofile`: allocations 1.00 to 1.03, bytes 1.21 | Time at 2x flakes on a loaded runner; allocations alone miss a slowdown that allocates nothing |
| A22 | A role or shortcut id opens or presses only while the state shows its cell; otherwise the Open resets and the press is stale | A level expires on a state change (section 6) | Let roles answer in every state |
| A23 | `VisibleHere` lists floor items (not the viewer's stash) and containers sorted by name | `look`'s ground listing order is map order for containers; a stable order keeps cells | Add the stash for Get |
| A24 | `Char.Button.Open` spends nothing from the AI port's command budget: only a deck connection is answered, and the AI port has no deck | It runs no command | Count it like a Try |
| A25 | `pressButton(u, id)` stays the tap; `pressButtonAs(u, id, long)` carries the long flag | Keeps the 10 test call sites | Rename every call site |
| A26 | (owner 2026-11-28) Guard 9's time check (`TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck`) fails above 4x, best of three, skips in a `-race` build and runs in its own CI step without `-race` ("Buttons cost timing" in `.github/actions/codegen-and-test/action.yml`), as `internal/combat`'s statistical sweeps do. The allocation check (A21) and the send-count checks still run under `-race`. History: Task 11 shipped this check at 2.0, the spec's bound, before the owner ruling | CI's main test step runs `-race -coverprofile`; under it the measured ratio was 2.66, 2.08, 2.35 (best 2.08, over the bound), while without `-race` it is 1.66 to 1.88. The race detector instruments the two measured paths unevenly, so under it the guard measures the detector, not the build production ships | Run it under `-race` with its own bound, or report the ratio without failing |
| A27 | A reset answer (a stale press, a stale or broken Open) and a deck change also expire the open level, beyond spec section 6's list (room change, state change, another Open) | After a reset the client shows the top, so a server still holding the old level would accept presses on a level no longer shown | Keep the level and let only the spec's three events expire it |

---

## File map

**New files**

| Path | Responsibility |
|---|---|
| `internal/rooms/corpse_serial_test.go` | D16: serials, the id form through a removal, another room, bad forms |
| `internal/actions/visible_here.go` | `VisibleKind`, `VisibleThing`, `Visible`, `Find`, `Sees`, `VisibleHere` (D18) |
| `internal/actions/visible_here_test.go` | Its tests, shapes, the dark, hiding, the aim rule shared |
| `internal/users/deck.go` | `MaxDeckRows`, `MaxDeckCols`, `MaxCellChars`, `StoreReportedDeck`, `cleanDeck` |
| `internal/users/deck_test.go` | Its tests |
| `modules/gmcp/gmcp_client_display_deck_test.go` | `reportedDeck` and the handler storing a deck |
| `internal/usercommands/button_alias_test.go` | Presses skip player aliases |
| `internal/buttons/protocol.go` | States, kinds, homes, `Button`, `Top`, `Level` |
| `internal/buttons/ids.go` | `held`, `openLevel`, role, shortcut and menu ids, `lookup`, `IsButtonId` |
| `internal/buttons/ids_test.go` | Id tests, the menu half of guard 1 |
| `internal/buttons/layout.go` | Cell and role names, `ShortcutKinds`, `Grid`, `GridOf`, `CellIndex`, `cellShown` |
| `internal/buttons/layout_test.go` | Grids, cells, what each state shows |
| `internal/buttons/state.go` | `StateOf` (D25) |
| `internal/buttons/state_test.go` | Each state and the order |
| `internal/buttons/context.go` | `Context`, `NewContext`, `Fresh`, `Sight`, `Visible` |
| `internal/buttons/provider.go` | `MaxDepth`, `Face`, `Item`, `LevelFace`, `Descriptor`, `Provider`, `FuncProvider`, the registry |
| `internal/buttons/provider_test.go` | The registry's closed lists |
| `internal/buttons/fixture_test.go` | The package's test fixture |
| `internal/buttons/top.go` | `BuildTop`, `Signature` |
| `internal/buttons/top_test.go` | The top level in each state and grid, with providers |
| `internal/buttons/level.go` | `OpenResult`, `Open`, `PressResult`, `Press`, cells, expiry, `stay` |
| `internal/buttons/walk.go` | `Visit`, `RootT`, `Walk` |
| `internal/buttons/level_test.go` | Levels, Back, cells, `stay`, expiry, guard 4 |
| `internal/buttons/sight_guard_test.go` | Guard 5 |
| `internal/buttons/coverage.yaml` | Section 7.5's coverage table |
| `internal/events/buttons.go` | `ButtonLineDone` |
| `world_button_line_done_test.go` | The `processInput` wiring of `ButtonLineDone` |
| `modules/gmcp/gmcp.Buttons.go` | `Char.Buttons` watcher, updates, resets, deck change, `stay` refresh |
| `modules/gmcp/gmcp.Buttons_test.go` | Watcher, resets, deck change, despawn, wire names |
| `modules/gmcp/gmcp.ButtonOpen_test.go` | `Char.Button.Open`, every press kind, long, `stay` refresh |
| `modules/gmcp/gmcp.ButtonsCost_test.go` | Guard 9 |
| `internal/usercommands/button_home_guard_test.go` | Guard 6 |
| `modules/aicompanion/player_commands_test.go` | `PlayerCommandNames` |
| `internal/guards/touch_coverage_guard_test.go` | Guard 2 |

**Modified files** (task in brackets): `internal/rooms/corpse.go`, `internal/rooms/rooms.go` [1]; `internal/connections/clientsettings.go`, `modules/gmcp/gmcp.ClientDisplay.go` [3]; `internal/usercommands/usercommands.go` [4]; `internal/buttons/buttons.go` [5]; `world.go` [8]; `modules/gmcp/gmcp.ClientDisplay.go` [9]; `modules/gmcp/gmcp.ButtonPress.go`, `modules/gmcp/gmcp.CharOp.go`, `modules/gmcp/gmcp.go` [10]; `internal/usercommands/button_roundtrip_test.go` [12]; `internal/plugins/plugins.go`, `modules/aicompanion/aicompanion.go` [13]; `docs/README.md` and the `context.md` of `internal/buttons`, `modules/gmcp`, `internal/actions`, `internal/rooms`, `internal/users`, `internal/connections`, `internal/usercommands`, `internal/events`, `internal/plugins`, `modules/aicompanion`, `internal/guards` [14].

---

## Task list

1. Corpse serials (D16)
2. `actions.VisibleHere` (D18)
3. The deck report in `Client.Display` (section 6, P18 field)
4. Presses skip player aliases
5. `internal/buttons`: wire shapes, layouts, every kind of id, providers, context and state
6. `internal/buttons`: the top level (`BuildTop`, `Signature`)
7. `internal/buttons`: levels, presses, Back, `stay`, the walk; guards 4 and 5
8. `events.ButtonLineDone` from `processInput` (P1 wiring)
9. `modules/gmcp`: the `Char.Buttons` watcher, resets and the deck change
10. `modules/gmcp`: `Char.Button.Open`, every press kind, the `stay` refresh
11. Guard 9 (cost)
12. Guards 1 and 6
13. The coverage table and guard 2
14. Docs: `context.md` sweep and `docs/README.md`
15. Full gate
16. PR

---

### Task 1: Corpse serials (D16)

**Files:**
- Create: `internal/rooms/corpse_serial_test.go`
- Modify: `internal/rooms/corpse.go` (imports; after `RemainsWord`, line 19; the `Corpse` struct's last field, line 75)
- Modify: `internal/rooms/rooms.go` (`AddCorpse`, line 164; `FindCorpseIndex`, lines 1717-1721; a new method before `FindOnFloor`, line 1794)

- [ ] **Step 1: Write the failing test**

Create `internal/rooms/corpse_serial_test.go`:

```go
package rooms

import (
	"strconv"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/stretchr/testify/require"
)

func skeletonCorpse() Corpse {
	return Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}}
}

// D16: AddCorpse numbers each corpse once, from one counter, and the id form
// is "corpse!<serial>".
func TestAddCorpse_NumbersEachCorpseOnce(t *testing.T) {
	r := &Room{RoomId: 9001}
	r.AddCorpse(skeletonCorpse())
	r.AddCorpse(skeletonCorpse())
	a, b := r.Corpses[0], r.Corpses[1]
	require.NotZero(t, a.Serial)
	require.Greater(t, b.Serial, a.Serial)
	require.Equal(t, CorpseRefPrefix+strconv.FormatUint(a.Serial, 10), a.ShorthandId())
	require.Equal(t, ``, Corpse{}.ShorthandId(), "an unnumbered corpse has no id form")
}

// D16, F18: two corpses of one stem, the older removed by slice index as
// consume and the companion summon remove them. The survivor keeps its id
// through the index shift; the removed one's id names nothing. Names still
// find the newest, as before.
func TestFindCorpseIndex_TheIdFormNamesOneCorpseThroughARemoval(t *testing.T) {
	r := &Room{RoomId: 9002}
	r.AddCorpse(skeletonCorpse())
	r.AddCorpse(skeletonCorpse())
	older, newer := r.Corpses[0].ShorthandId(), r.Corpses[1].ShorthandId()
	require.Equal(t, 0, r.FindCorpseIndex(older, nil))
	require.Equal(t, 1, r.FindCorpseIndex(newer, nil))

	r.Corpses = append(r.Corpses[:0], r.Corpses[1:]...)
	require.Equal(t, 0, r.FindCorpseIndex(newer, nil), "the survivor keeps its id after the shift")
	require.Equal(t, -1, r.FindCorpseIndex(older, nil), "a removed corpse's id names nothing")
	require.Equal(t, 0, r.FindCorpseIndex("skeleton", nil), "a name still finds the newest")
}

// A serial from another room is not here; a bad or zero serial names no
// corpse and never falls through to a name match (decision A12); a corpse
// gone to dust is gone for the id form too.
func TestFindCorpseIndex_TheIdFormIsOnlyThisRoomsAndNeverAName(t *testing.T) {
	here, there := &Room{RoomId: 9003}, &Room{RoomId: 9004}
	here.AddCorpse(skeletonCorpse())
	there.AddCorpse(skeletonCorpse())
	require.Equal(t, -1, here.FindCorpseIndex(there.Corpses[0].ShorthandId(), nil))
	for _, bad := range []string{"corpse!", "corpse!0", "corpse!x", "corpse!-3", "corpse!1.5"} {
		require.Equal(t, -1, here.FindCorpseIndex(bad, nil), bad)
	}
	ref := here.Corpses[0].ShorthandId()
	here.Corpses[0].Prunable = true
	require.Equal(t, -1, here.FindCorpseIndex(ref, nil))
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./internal/rooms/ -run 'TestAddCorpse_NumbersEachCorpseOnce|TestFindCorpseIndex_TheIdForm' -count=1`
Expected: FAIL to compile, `undefined: CorpseRefPrefix` and `a.Serial undefined`.

- [ ] **Step 3: Add the serial, the id form and its parser to `corpse.go`**

Edit `internal/rooms/corpse.go` imports. Old:

```go
	"fmt"
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/characters"
```

New:

```go
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/GoMudEngine/GoMud/internal/characters"
```

Edit, old:

```go
const RemainsWord = `remains`
```

New:

```go
const RemainsWord = `remains`

// CorpseRefPrefix starts a corpse's id form, "corpse!<serial>" (touch arc
// spec 3, D16 and D17): the line a touch button sends names one corpse by its
// serial, never by a name that sight hides or a slice index that shifts when
// another corpse is removed.
const CorpseRefPrefix = `corpse!`

// corpseSerials numbers corpses for the id form. Corpses are never saved
// (Room.Corpses is yaml "-"), so a counter for the life of the process is
// enough: a serial never repeats while a corpse holding it can exist.
var corpseSerials atomic.Uint64

// ShorthandId is the corpse's id form, "corpse!<serial>", as an item's is
// "!<ItemId>:<uuid>". An unnumbered corpse (Serial 0) has none.
func (c Corpse) ShorthandId() string {
	if c.Serial == 0 {
		return ``
	}
	return CorpseRefPrefix + strconv.FormatUint(c.Serial, 10)
}

// parseCorpseRef reads the id form. isRef is true for any text that starts
// with CorpseRefPrefix, so a bad or zero serial names no corpse instead of
// falling through to a name match.
func parseCorpseRef(searchName string) (serial uint64, isRef bool) {
	s := strings.ToLower(strings.TrimSpace(searchName))
	if !strings.HasPrefix(s, CorpseRefPrefix) {
		return 0, false
	}
	n, err := strconv.ParseUint(s[len(CorpseRefPrefix):], 10, 64)
	if err != nil {
		return 0, true
	}
	return n, true
}
```

Edit, old:

```go
	AssessedBy []int
}
```

New:

```go
	AssessedBy []int

	// Serial numbers this corpse for the touch buttons' id form (D16):
	// AddCorpse sets it from corpseSerials, so it never repeats while the
	// server runs and a corpse removed by slice index never shifts another's.
	// Never saved, as Room.Corpses is not. 0 means unnumbered (a corpse a
	// test built without AddCorpse), which no id form names.
	Serial uint64
}
```

- [ ] **Step 4: Number corpses in `AddCorpse` and parse the id form first in `FindCorpseIndex`**

Edit `internal/rooms/rooms.go`, old:

```go
func (r *Room) AddCorpse(c Corpse) {
	r.Corpses = append(r.Corpses, c)
}
```

New:

```go
// AddCorpse lays c in the room and gives it the next serial (D16).
func (r *Room) AddCorpse(c Corpse) {
	c.Serial = corpseSerials.Add(1)
	r.Corpses = append(r.Corpses, c)
}
```

Edit, old:

```go
// name as clear sight does. At every sight the word the corpse line shows,
// RemainsWord, stands for "corpse" (`look remains`, `2.remains`).
func (r *Room) FindCorpseIndex(searchName string, viewer *characters.Character) int {

	searchName = corpseSearchName(searchName)
```

New:

```go
// name as clear sight does. At every sight the word the corpse line shows,
// RemainsWord, stands for "corpse" (`look remains`, `2.remains`).
//
// The id form a touch button sends, "corpse!<serial>" (D16), is read first:
// it names one corpse in this room or none, at every sight, as the word
// "corpse" answers below clear sight (decision A12 of plan 3a-1).
func (r *Room) FindCorpseIndex(searchName string, viewer *characters.Character) int {

	if serial, isRef := parseCorpseRef(searchName); isRef {
		return r.corpseIndexBySerial(serial)
	}

	searchName = corpseSearchName(searchName)
```

Edit, old:

```go
func (r *Room) FindOnFloor(itemName string, stash bool) (items.Item, bool) {
```

New:

```go
// corpseIndexBySerial is the index of the non-prunable corpse numbered
// serial, or -1. Serial 0 numbers nothing.
func (r *Room) corpseIndexBySerial(serial uint64) int {
	if serial == 0 {
		return -1
	}
	for idx, c := range r.Corpses {
		if !c.Prunable && c.Serial == serial {
			return idx
		}
	}
	return -1
}

func (r *Room) FindOnFloor(itemName string, stash bool) (items.Item, bool) {
```

- [ ] **Step 5: Run the tests and the package**

Run: `go test ./internal/rooms/ -count=1`
Expected: `ok` (the three new tests pass with the rest; the known Windows-only failures `TestDeleteZone_RemovesEveryTree` and `TestRenameZone_MovesRewritesAndRekeys` are unchanged if they appear; remove any `ziggurat_test_zone/` or `rename_probe_zone/` folder they leave).

- [ ] **Step 6: Sabotage**

Change `return r.corpseIndexBySerial(serial)` to `return -1`. Run step 5's first command again: `TestFindCorpseIndex_TheIdFormNamesOneCorpseThroughARemoval` FAILS. Restore the line and re-run: `ok`.

- [ ] **Step 7: Guards and commit**

Run: `go test . ./internal/guards/ -count=1` (expected `ok` twice), then:

```bash
git add internal/rooms/corpse.go internal/rooms/rooms.go internal/rooms/corpse_serial_test.go
git commit -F - <<'EOF'
feat(rooms): corpse serials and the corpse!<serial> id form (#779 D16)

AddCorpse numbers each corpse from one process-wide counter; FindCorpseIndex
reads "corpse!<serial>" first, so a touch button names one corpse through
another's removal by index. A bad serial names nothing.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 2: `actions.VisibleHere` (D18)

**Files:**
- Create: `internal/actions/visible_here.go`
- Create: `internal/actions/visible_here_test.go`

`VisibleHere` is built from the two existing rules and copies neither: the light rule `look` uses (`messaging.ParticipantSight`, F28) and `aimFigures`' hiding rule (F27), plus `look`'s own ground rules (`IsValid`, `IsFixture`, `ContainerVisibleTo`, corpses by `NameAt`).

- [ ] **Step 1: Write the failing test**

Create `internal/actions/visible_here_test.go`:

```go
package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// visibleFixture is room 9740 with a viewer, another player (Keshv), a
// creature (Gate Guard), a pebble on the floor, a guard's corpse, a chest and
// a hidden cache. lamp 60 is clear sight, 30 shapes, 0 none (the same lamp
// levels the gmcp sight fixture uses).
func visibleFixture(t *testing.T, lamp int) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	mudlog.SetupLogger(nil, ``, ``, false)
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"default": {BiomeId: "default"}}))
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		999961: {ItemId: 999961, Name: "Grey Pebble", Type: items.Object},
	}))
	zero := 0.0
	room := &rooms.Room{RoomId: 9740, Zone: "VisibleZone", Biome: "default", SkyLight: &zero,
		Title: "Yard", Description: "A packed earth yard.",
		Items:      []items.Item{items.New(999961)},
		Containers: map[string]rooms.Container{"chest": {}, "cache": {Hidden: true}}}
	if lamp > 0 {
		room.Lamp = rooms.LampPtr(lamp)
	}
	t.Cleanup(rooms.SeedRoomsForTest(
		map[int]*rooms.Room{9740: room},
		map[string]*rooms.ZoneConfig{"VisibleZone": {Name: "VisibleZone", RoomId: 9740, RoomIds: map[int]struct{}{9740: {}}}},
	))
	guard := &mobs.Mob{MobId: 1, InstanceId: 741, Zone: "VisibleZone"}
	guard.Character.Name = "Gate Guard"
	guard.Character.RoomId = 9740
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{1: {MobId: 1, Zone: "VisibleZone"}}, map[int]*mobs.Mob{741: guard}))
	room.AddMob(741)
	viewer := users.NewTestUser(9742, "seer", "Seer", 97742)
	viewer.Character.RoomId = 9740
	kesh := users.NewTestUser(9743, "keshv", "Keshv", 97743)
	kesh.Character.RoomId = 9740
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{9742: viewer, 9743: kesh}))
	room.AddPlayer(9742)
	room.AddPlayer(9743)
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Gate Guard"}})
	return viewer, room
}

func concealForVisible(t *testing.T, c *characters.Character) {
	t.Helper()
	if c.Awareness == nil {
		c.Awareness = awareness.NewMachine()
	}
	r := state.TransitionReason{Trigger: "visible_here_test"}
	require.NoError(t, c.Awareness.TransitionToConcealing(awareness.ConcealingData{}, r))
	c.Awareness.ResolveConcealment(true, r)
	require.True(t, c.IsHidden(), "premise: hidden")
}

func refsOf(v Visible) []string {
	out := []string{}
	for _, th := range v.Things {
		out = append(out, th.Ref)
	}
	return out
}

// D18 at clear sight: players (not the viewer), then creatures, then floor
// items, corpses and the containers the viewer can see, each by its id form,
// named, at SightFull. The hidden cache is left out, as look leaves it out.
func TestVisibleHere_ListsWhatLookShowsAtClearSight(t *testing.T) {
	viewer, room := visibleFixture(t, 60)
	require.Equal(t, messaging.SightFull, messaging.ParticipantSight(viewer.Character, room), "premise")
	v := VisibleHere(viewer, room)
	require.Equal(t, messaging.SightFull, v.Sight)
	pebble, corpse := room.Items[0].ShorthandId(), room.Corpses[0].ShorthandId()
	require.Equal(t, []string{"@9743", "#741", pebble, corpse, "chest"}, refsOf(v))
	want := map[string]VisibleThing{
		"@9743": {Kind: VisiblePlayer, Ref: "@9743", Name: "Keshv", Sight: messaging.SightFull},
		"#741":  {Kind: VisibleCreature, Ref: "#741", Name: "Gate Guard", Sight: messaging.SightFull},
		corpse:  {Kind: VisibleCorpse, Ref: corpse, Name: room.Corpses[0].NameAt(messaging.SightFull), Sight: messaging.SightFull},
		"chest": {Kind: VisibleContainer, Ref: "chest", Name: "chest", Sight: messaging.SightFull},
	}
	for ref, w := range want {
		got, ok := v.Find(ref)
		require.True(t, ok, ref)
		require.Equal(t, w, got, ref)
	}
	got, ok := v.Find(pebble)
	require.True(t, ok)
	require.Equal(t, VisibleItem, got.Kind)
	require.True(t, v.Sees("#741", messaging.SightFull))
	require.False(t, v.Sees("#999", messaging.SightShapes), "a ref that is not here is not seen")
}

// At shapes no creature, player or corpse is named, and a thing that needs
// clear sight (Talk) is not seen while one that takes a shape (Consider) is.
func TestVisibleHere_ShapesNameNoOne(t *testing.T) {
	viewer, room := visibleFixture(t, 30)
	require.Equal(t, messaging.SightShapes, messaging.ParticipantSight(viewer.Character, room), "premise")
	v := VisibleHere(viewer, room)
	for _, ref := range []string{"@9743", "#741"} {
		th, ok := v.Find(ref)
		require.True(t, ok, ref)
		require.Equal(t, messaging.UnseenNoun(messaging.SightShapes), th.Name, ref)
		require.Equal(t, messaging.SightShapes, th.Sight)
		require.False(t, v.Sees(ref, messaging.SightFull), "%s is not named", ref)
		require.True(t, v.Sees(ref, messaging.SightShapes), "%s is a shape", ref)
	}
	corpse, _ := v.Find(room.Corpses[0].ShorthandId())
	require.Equal(t, room.Corpses[0].NameAt(messaging.SightShapes), corpse.Name)
}

// Guard 5's base: the dark shows nothing at all.
func TestVisibleHere_TheDarkShowsNothing(t *testing.T) {
	viewer, room := visibleFixture(t, 0)
	require.Equal(t, messaging.SightNone, messaging.ParticipantSight(viewer.Character, room), "premise")
	v := VisibleHere(viewer, room)
	require.Equal(t, messaging.SightNone, v.Sight)
	require.Empty(t, v.Things)
}

// aimFigures' hiding rule: a hidden creature and a sneaking player are not
// listed; the list of creatures is exactly the aim rule's.
func TestVisibleHere_SharesTheAimRule(t *testing.T) {
	viewer, room := visibleFixture(t, 60)
	concealForVisible(t, &mobs.GetInstance(741).Character)
	concealForVisible(t, users.GetByUserId(9743).Character)
	v := VisibleHere(viewer, room)
	require.NotContains(t, refsOf(v), "#741")
	require.NotContains(t, refsOf(v), "@9743")
	creatures := []string{}
	for _, th := range v.Things {
		if th.Kind == VisiblePlayer || th.Kind == VisibleCreature {
			creatures = append(creatures, th.Ref)
		}
	}
	require.Equal(t, aimFigures(viewer.Character, viewer.UserId, room), creatures)
}

// No viewer or no room sees nothing.
func TestVisibleHere_NilSeesNothing(t *testing.T) {
	require.Empty(t, VisibleHere(nil, &rooms.Room{}).Things)
	require.Empty(t, VisibleHere(users.NewTestUser(1, "a", "A", 1), nil).Things)
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./internal/actions/ -run TestVisibleHere -count=1`
Expected: FAIL to compile, `undefined: Visible`, `undefined: VisibleHere`.

- [ ] **Step 3: Write `internal/actions/visible_here.go`**

```go
package actions

import (
	"maps"
	"slices"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// VisibleKind is what a VisibleThing is.
type VisibleKind string

const (
	VisiblePlayer    VisibleKind = `player`
	VisibleCreature  VisibleKind = `creature`
	VisibleItem      VisibleKind = `item`
	VisibleCorpse    VisibleKind = `corpse`
	VisibleContainer VisibleKind = `container`
)

// VisibleThing is one thing a viewer can see in a room (touch arc spec 3,
// D18).
type VisibleThing struct {
	Kind VisibleKind
	// Ref names it the way a typed line can (D17): "@<userId>",
	// "#<mobInstanceId>", an item's "!<ItemId>:<uuid>", a corpse's
	// "corpse!<serial>", a container's name.
	Ref string
	// Name is what the viewer reads: the name at clear sight; below it a
	// player or creature is messaging.UnseenNoun and a corpse its hidden name.
	Name string
	// Sight is how well the viewer makes it out: messaging.SightFull (named)
	// or messaging.SightShapes (a shape).
	Sight messaging.SightDecision
}

// Visible is everything VisibleHere found, in room order: players, then
// creatures (aimFigures' order), then floor items, corpses and containers.
type Visible struct {
	Sight  messaging.SightDecision
	Things []VisibleThing
}

// Find returns the thing ref names, and whether it is here.
func (v Visible) Find(ref string) (VisibleThing, bool) {
	for _, th := range v.Things {
		if th.Ref == ref {
			return th, true
		}
	}
	return VisibleThing{}, false
}

// Sees reports whether ref is here and made out at least as well as need:
// messaging.SightFull asks for a named thing (Talk), messaging.SightShapes
// takes a shape (Consider). SightDecision runs best to worst.
func (v Visible) Sees(ref string, need messaging.SightDecision) bool {
	th, ok := v.Find(ref)
	return ok && th.Sight <= need
}

// VisibleHere lists what viewer can see in room (D18), from the two rules
// that already decide it and a copy of neither: the light rule look reads
// (messaging.ParticipantSight; the dark shows nothing) and aimFigures' hiding
// rule (Character.Perceives) for players and creatures, with look's own
// ground rules for the rest (a valid item that is not a fixture,
// Room.ContainerVisibleTo, a corpse by Corpse.NameAt). A nil viewer or room
// sees nothing.
func VisibleHere(viewer *users.UserRecord, room *rooms.Room) Visible {
	if viewer == nil || viewer.Character == nil || room == nil {
		return Visible{Sight: messaging.SightNone, Things: []VisibleThing{}}
	}
	sight := messaging.ParticipantSight(viewer.Character, room)
	v := Visible{Sight: sight, Things: []VisibleThing{}}
	if sight == messaging.SightNone {
		return v
	}
	for _, ref := range aimFigures(viewer.Character, viewer.UserId, room) {
		v.Things = append(v.Things, figureThing(ref, sight))
	}
	for i := range room.Items {
		it := &room.Items[i]
		if !it.IsValid() || it.IsFixture() {
			continue
		}
		v.Things = append(v.Things, VisibleThing{Kind: VisibleItem, Ref: it.ShorthandId(), Name: it.DisplayNameFor(viewer.UserId), Sight: sight})
	}
	for _, c := range room.Corpses {
		if c.Prunable || (c.MobId == 0 && c.UserId == 0) {
			continue
		}
		v.Things = append(v.Things, VisibleThing{Kind: VisibleCorpse, Ref: c.ShorthandId(), Name: c.NameAt(sight), Sight: sight})
	}
	for _, name := range slices.Sorted(maps.Keys(room.Containers)) {
		if !room.ContainerVisibleTo(viewer.Character, name) {
			continue
		}
		v.Things = append(v.Things, VisibleThing{Kind: VisibleContainer, Ref: name, Name: name, Sight: sight})
	}
	return v
}

// figureThing is one of aimFigures' refs as a VisibleThing: named at clear
// sight, a figure below it.
func figureThing(ref string, sight messaging.SightDecision) VisibleThing {
	th := VisibleThing{Ref: ref, Sight: sight, Name: messaging.UnseenNoun(sight)}
	id, _ := strconv.Atoi(ref[1:])
	if ref[0] == '@' {
		th.Kind = VisiblePlayer
		if u := users.GetByUserId(id); u != nil && sight == messaging.SightFull {
			th.Name = u.Character.Name
		}
		return th
	}
	th.Kind = VisibleCreature
	if m := mobs.GetInstance(id); m != nil && sight == messaging.SightFull {
		th.Name = m.Character.Name
	}
	return th
}
```

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/actions/ -run TestVisibleHere -count=1`
Expected: `ok`.

- [ ] **Step 5: Sabotage**

In `VisibleHere`, change `if sight == messaging.SightNone {` to `if false {`. Run step 4: `TestVisibleHere_TheDarkShowsNothing` FAILS (the dark lists the corpse, pebble and chest). Restore and re-run: `ok`.

- [ ] **Step 6: Package, guards, commit**

Run: `go test ./internal/actions/ -count=1` then `go test . ./internal/guards/ -count=1`. Expected: `ok` each.

```bash
git add internal/actions/visible_here.go internal/actions/visible_here_test.go
git commit -F - <<'EOF'
feat(actions): VisibleHere lists what a player can see, with sight levels (#779 D18)

Built from the light rule look reads (ParticipantSight) and aimFigures'
hiding rule, plus look's ground rules: players, creatures, floor items,
corpses and containers, each by its id form, named or a shape.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 3: The deck report in `Client.Display` (section 6, P18 field)

**Files:**
- Modify: `internal/connections/clientsettings.go` (the `ClientSettings` struct's last field, line 32; end of file)
- Create: `internal/users/deck.go`, `internal/users/deck_test.go`
- Modify: `modules/gmcp/gmcp.ClientDisplay.go` (whole file rewritten below)
- Create: `modules/gmcp/gmcp_client_display_deck_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/users/deck_test.go`:

```go
package users

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

func deckConn(t *testing.T) connections.ConnectionId {
	t.Helper()
	const id connections.ConnectionId = 97301
	connections.RegisterTestWebsocketConnection(id)
	t.Cleanup(func() { connections.UnregisterTestConnection(id) })
	return id
}

// Section 6: the deck is stored per connection, cleaned, and the store says
// whether it changed what was there (a rotation does; a resend does not).
func TestStoreReportedDeck_StoresCleanedAndReportsAChange(t *testing.T) {
	id := deckConn(t)
	report := connections.DeckReport{Rows: 2, Cols: 6, Reserved: []int{5, 99, -1, 5}, Touch: true, CellChars: 7}
	require.True(t, StoreReportedDeck(id, report))
	require.Equal(t, connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{5}, Touch: true, CellChars: 7},
		connections.GetClientSettings(id).Deck)
	require.False(t, StoreReportedDeck(id, report), "the same deck again changes nothing")
	require.True(t, StoreReportedDeck(id, connections.DeckReport{Rows: 5, Cols: 3, Reserved: []int{14}, Touch: true}), "a rotation is a change")
}

// Decision A5: rows, columns and characters per cell line are clamped.
func TestStoreReportedDeck_Clamps(t *testing.T) {
	id := deckConn(t)
	StoreReportedDeck(id, connections.DeckReport{Rows: 0, Cols: 500, CellChars: 900, Touch: true})
	got := connections.GetClientSettings(id).Deck
	require.Equal(t, 1, got.Rows)
	require.Equal(t, MaxDeckCols, got.Cols)
	require.Equal(t, MaxCellChars, got.CellChars)
	require.Equal(t, []int{}, got.Reserved)
	StoreReportedDeck(id, connections.DeckReport{Rows: 99, Cols: 3, CellChars: -4})
	got = connections.GetClientSettings(id).Deck
	require.Equal(t, MaxDeckRows, got.Rows)
	require.Equal(t, 0, got.CellChars)
}
```

Create `modules/gmcp/gmcp_client_display_deck_test.go`:

```go
package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

// Section 6 and P18: Client.Display carries deck {rows, cols, reserved,
// touch, cellChars}; rows and cols must be whole numbers.
func TestReportedDeck(t *testing.T) {
	d, ok := reportedDeck([]byte(`{"cols":40,"deck":{"rows":2,"cols":6,"reserved":[11],"touch":true,"cellChars":6}}`))
	require.True(t, ok)
	require.Equal(t, connections.DeckReport{Rows: 2, Cols: 6, Reserved: []int{11}, Touch: true, CellChars: 6}, d)
	for _, bad := range []string{`{}`, `{"deck":null}`, `{"deck":{"rows":2}}`, `{"deck":{"rows":2.5,"cols":6}}`,
		`{"deck":{"rows":"2","cols":6}}`, `{"deck":{"rows":2,"cols":6,"reserved":[1.5]}}`, `not json`} {
		_, ok := reportedDeck([]byte(bad))
		require.False(t, ok, bad)
	}
}

func TestClientDisplay_StoresTheDeckOnAWebsocket(t *testing.T) {
	id := clientDisplayConn(t, 80)
	reportCols(id, `{"deck":{"rows":5,"cols":3,"reserved":[14],"touch":true,"cellChars":6}}`)
	got := connections.GetClientSettings(id).Deck
	require.Equal(t, connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{14}, Touch: true, CellChars: 6}, got)
	require.Equal(t, uint32(80), storedWidth(id), "a deck alone leaves the width")
}

func TestClientDisplay_IgnoresADeckFromANonWebsocket(t *testing.T) {
	const id uint64 = 97211 // never registered: not a websocket
	reportCols(id, `{"deck":{"rows":2,"cols":6,"touch":true}}`)
	require.False(t, connections.GetClientSettings(id).Deck.Reported)
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/users/ -run TestStoreReportedDeck -count=1` and `go test ./modules/gmcp/ -run 'TestReportedDeck|TestClientDisplay_StoresTheDeck|TestClientDisplay_IgnoresADeck' -count=1`
Expected: FAIL to compile, `undefined: connections.DeckReport`.

- [ ] **Step 3: Add `DeckReport` to the connection's settings**

Edit `internal/connections/clientsettings.go`, old:

```go
	// asked for at connect fills it only when NAWS has not (#915).
	NAWSReported bool
}
```

New:

```go
	// asked for at connect fills it only when NAWS has not (#915).
	NAWSReported bool
	// Deck is the touch deck a web client reported in Client.Display (touch
	// arc spec 3, section 6): its grid and the cells it keeps. Zero until
	// reported; users.StoreReportedDeck writes it.
	Deck DeckReport
}
```

Append to the end of `internal/connections/clientsettings.go`:

```go

// DeckReport is a web client's touch deck as Client.Display reports it
// (touch arc spec 3, section 6, and P18).
type DeckReport struct {
	Reported  bool  // a deck was reported on this connection
	Rows      int   // grid rows
	Cols      int   // grid columns
	Reserved  []int // cells the client keeps for itself (row-major, 0-based), sorted
	Touch     bool  // the touch controls are showing
	CellChars int   // characters that fit on one line of a cell; 0 when not said
}

// Equal reports whether d and o describe the same deck.
func (d DeckReport) Equal(o DeckReport) bool {
	if d.Reported != o.Reported || d.Rows != o.Rows || d.Cols != o.Cols ||
		d.Touch != o.Touch || d.CellChars != o.CellChars || len(d.Reserved) != len(o.Reserved) {
		return false
	}
	for i := range d.Reserved {
		if d.Reserved[i] != o.Reserved[i] {
			return false
		}
	}
	return true
}
```

- [ ] **Step 4: Write `internal/users/deck.go`**

```go
package users

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/connections"
)

// The touch deck's input limits (decision A5 of touch plan 3a-1). They
// bound what a client may claim, as MinWrapWidth does for columns; they tune
// nothing.
const (
	MaxDeckRows  = 8
	MaxDeckCols  = 24
	MaxCellChars = 40
)

// StoreReportedDeck stores a web client's deck report on its connection,
// cleaned (cleanDeck), and reports whether it changed what was stored: a
// rotation or a reconnect does, a resend of the same deck does not. The
// caller checks that the connection is a websocket.
func StoreReportedDeck(id connections.ConnectionId, d connections.DeckReport) bool {
	clean := cleanDeck(d)
	changed := false
	connections.UpdateClientSettings(id, func(cs *connections.ClientSettings) {
		if !cs.Deck.Equal(clean) {
			cs.Deck = clean
			changed = true
		}
	})
	return changed
}

// cleanDeck clamps rows to 1..MaxDeckRows, columns to 1..MaxDeckCols and
// characters per cell line to 0..MaxCellChars, keeps each reserved cell once
// when it lies on the grid, sorted, and marks the deck reported.
func cleanDeck(d connections.DeckReport) connections.DeckReport {
	out := connections.DeckReport{
		Reported:  true,
		Rows:      min(max(d.Rows, 1), MaxDeckRows),
		Cols:      min(max(d.Cols, 1), MaxDeckCols),
		Touch:     d.Touch,
		CellChars: min(max(d.CellChars, 0), MaxCellChars),
		Reserved:  []int{},
	}
	cells := out.Rows * out.Cols
	for _, c := range d.Reserved {
		if c >= 0 && c < cells && !slices.Contains(out.Reserved, c) {
			out.Reserved = append(out.Reserved, c)
		}
	}
	slices.Sort(out.Reserved)
	return out
}
```

- [ ] **Step 5: Read and store the deck in `gmcp.ClientDisplay.go`**

Replace `modules/gmcp/gmcp.ClientDisplay.go` with the Write tool:

```go
package gmcp

import (
	"encoding/json"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/users"
)

func init() {
	registerClientDisplayListener()
}

// registerClientDisplayListener wires the handler to the event bus. Split from
// init so a test can register it against a swapped bus and drive it through
// DoListeners.
func registerClientDisplayListener() {
	events.RegisterListener(GMCPClientDisplay{}, clientDisplayHandler)
}

// GMCPClientDisplay carries a client's Client.Display report from the
// connection goroutine (HandleIAC) to MainWorker, where clientDisplayHandler
// judges it and stores the width on the connection.
type GMCPClientDisplay struct {
	ConnectionId uint64
	Payload      []byte
}

func (g GMCPClientDisplay) Type() string { return `GMCPClientDisplay` }

// clientDisplayHandler stores a web client's reported column count. The
// payload comes from the client: only a websocket connection is listened to,
// only a whole number counts, the value is clamped before it is stored, and
// it is written only when it differs. A client can change only its own
// connection, so a phone never changes the player's desktop or saved setting.
// It also stores the screenreader flag the client sends (the player typed
// screen reader on or off, or the device remembers it). It also stores the row
// count the client sends, and the touch deck (touch arc spec 3, section 6):
// its grid, the cells the client keeps, whether the controls show, and the
// characters that fit on one cell line (P18).
func clientDisplayHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(GMCPClientDisplay)
	if !ok {
		mudlog.Error("Event", "Expected Type", "GMCPClientDisplay", "Actual Type", e.Type())
		return events.Cancel
	}
	if !connections.IsWebsocket(evt.ConnectionId) {
		return events.Continue
	}
	sr, hasSR := reportedScreenReader(evt.Payload)
	if hasSR {
		users.StoreReportedScreenReader(evt.ConnectionId, sr)
	}
	rows, hasRows := reportedRows(evt.Payload)
	if hasRows {
		users.StoreReportedRows(evt.ConnectionId, rows)
	}
	deck, hasDeck := reportedDeck(evt.Payload)
	if hasDeck {
		users.StoreReportedDeck(evt.ConnectionId, deck)
	}
	cols, ok := reportedCols(evt.Payload)
	if !ok {
		if (!hasSR && !hasRows && !hasDeck) || hasColsKey(evt.Payload) {
			mudlog.Debug("gmcp.ClientDisplay", "connectionId", evt.ConnectionId, "ignored", "payload is not a whole column count")
		}
		return events.Continue
	}
	users.StoreReportedCols(evt.ConnectionId, cols)
	return events.Continue
}

// reportedCols reads {"cols": n}. A fraction, a string, a null, a missing key
// and malformed JSON all fail to decode into the *int and are refused.
func reportedCols(payload []byte) (int, bool) {
	var decoded struct {
		Cols *int `json:"cols"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil || decoded.Cols == nil {
		return 0, false
	}
	return *decoded.Cols, true
}

// reportedRows reads {"rows": n} the way reportedCols reads cols (#842).
func reportedRows(payload []byte) (int, bool) {
	var decoded struct {
		Rows *int `json:"rows"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil || decoded.Rows == nil {
		return 0, false
	}
	return *decoded.Rows, true
}

// reportedDeck reads {"deck": {"rows", "cols", "reserved", "touch",
// "cellChars"}} (#779). rows and cols must be whole numbers; a deck without
// them, or any field of the wrong type, is refused whole and the stored deck
// is kept. users.StoreReportedDeck cleans what it stores.
func reportedDeck(payload []byte) (connections.DeckReport, bool) {
	var decoded struct {
		Deck *struct {
			Rows      *int  `json:"rows"`
			Cols      *int  `json:"cols"`
			Reserved  []int `json:"reserved"`
			Touch     bool  `json:"touch"`
			CellChars int   `json:"cellChars"`
		} `json:"deck"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil || decoded.Deck == nil ||
		decoded.Deck.Rows == nil || decoded.Deck.Cols == nil {
		return connections.DeckReport{}, false
	}
	d := decoded.Deck
	return connections.DeckReport{Rows: *d.Rows, Cols: *d.Cols, Reserved: d.Reserved, Touch: d.Touch, CellChars: d.CellChars}, true
}

// reportedScreenReader reads {"screenreader": bool}. A missing key, a null,
// any other type and malformed JSON report false for ok, and the stored
// value is kept.
func reportedScreenReader(payload []byte) (on bool, ok bool) {
	var decoded struct {
		ScreenReader *bool `json:"screenreader"`
	}
	if err := json.Unmarshal(payload, &decoded); err != nil || decoded.ScreenReader == nil {
		return false, false
	}
	return *decoded.ScreenReader, true
}

// hasColsKey reports whether the payload is a JSON object with a cols key,
// whatever its value, so a bad width is logged even beside a screenreader flag.
func hasColsKey(payload []byte) bool {
	var decoded struct {
		Cols json.RawMessage `json:"cols"`
	}
	return json.Unmarshal(payload, &decoded) == nil && decoded.Cols != nil
}
```

- [ ] **Step 6: Run the tests**

Run: `go test ./internal/users/ ./internal/connections/ -count=1` and `go test ./modules/gmcp/ -run 'ClientDisplay|ReportedDeck|ReportedRows' -count=1`
Expected: `ok` for each.

- [ ] **Step 7: Sabotage**

In `cleanDeck`, change `c >= 0 && c < cells &&` to `c >= 0 &&`. Run the users command: `TestStoreReportedDeck_StoresCleanedAndReportsAChange` FAILS (99 kept). Restore and re-run: `ok`.

- [ ] **Step 8: Guards and commit**

Run: `go test . ./internal/guards/ -count=1` (expected `ok`; `client_settings_update_guard_test.go` sees one more `UpdateClientSettings` call), then:

```bash
git add internal/connections/clientsettings.go internal/users/deck.go internal/users/deck_test.go modules/gmcp/gmcp.ClientDisplay.go modules/gmcp/gmcp_client_display_deck_test.go
git commit -F - <<'EOF'
feat(gmcp): Client.Display carries the touch deck, stored per connection (#779)

deck {rows, cols, reserved, touch, cellChars} is read like rows and cols,
cleaned and clamped in users.StoreReportedDeck, and written only on a change.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 4: Presses skip player aliases (section 6)

**Files:**
- Modify: `internal/usercommands/usercommands.go` (`TryCommand` line 368; `isKnownCommandLine` lines 662-679)
- Create: `internal/usercommands/button_alias_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/usercommands/button_alias_test.go`:

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

// Section 6 (BAR round 4 C2 facts): a line a touch button sent runs as the
// server built it. A player's alias named like the button's verb runs from
// typing, never from a tap; system aliases still apply.
func TestTryCommand_APressSkipsThePlayersAliases(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, _ := getTestUserAndRoom(t)
	user.Aliases = map[string]string{"look": "zzunknownverb"}
	t.Cleanup(func() { user.Aliases = map[string]string{} })

	handled, err := TryCommand("look", "", user.UserId, events.CmdTyped)
	require.NoError(t, err)
	require.False(t, handled, "premise: typed, the alias runs and is not a command")

	handled, err = TryCommand("look", "", user.UserId, events.CmdTyped|events.CmdButton)
	require.NoError(t, err)
	require.True(t, handled, "a press runs look itself")
}

// The guard's twin of isKnownCommandLine judges a button line as TryCommand
// runs it: without the player's aliases, with the system's.
func TestIsKnownButtonLine_IgnoresThePlayersAliases(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	user.Aliases = map[string]string{"zzpeek": "look"}
	t.Cleanup(func() { user.Aliases = map[string]string{} })
	require.True(t, isKnownCommandLine(user, room, "zzpeek"), "premise: typing the alias is known")
	require.False(t, isKnownButtonLine(user, room, "zzpeek"), "a button never sends a player's alias")
	require.True(t, isKnownButtonLine(user, room, "look"))
	require.Nil(t, commandAliasFor(user, events.CmdButton))
	require.NotNil(t, commandAliasFor(user, events.CmdTyped))
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./internal/usercommands/ -run 'TestTryCommand_APressSkips|TestIsKnownButtonLine' -count=1`
Expected: FAIL to compile, `undefined: isKnownButtonLine` and `undefined: commandAliasFor`.

- [ ] **Step 3: One alias rule for `TryCommand` and both line checks**

Edit `internal/usercommands/usercommands.go`, old:

```go
		cmd, rest = actions.ExpandAliases(cmd, rest, user.TryCommandAlias)
		alias := cmd
```

New:

```go
		cmd, rest = actions.ExpandAliases(cmd, rest, commandAliasFor(user, flags))
		alias := cmd
```

Edit, old:

```go
// isKnownCommandLine reports whether TryCommand would run line as typed:
// split as the input loop splits it (SplitInput), aliases expanded, then a
// registered command the player may run, an emote, a known spell, an exit
// or a compass direction. Room-tree and quest intercepts are not counted.
func isKnownCommandLine(user *users.UserRecord, room *rooms.Room, line string) bool {
	verb, rest := SplitInput(strings.TrimSpace(line))
	if verb == `` {
		return false
	}
	cmd, _ := actions.ExpandAliases(verb, rest, user.TryCommandAlias)
```

New:

```go
// commandAliasFor is the player-alias lookup TryCommand expands a line with:
// the player's own aliases, except for a line a touch button sent
// (events.CmdButton), which runs as the server built it (touch arc spec 3,
// section 6: a player's alias named like a button's verb never runs from a
// tap). System aliases apply either way (actions.ExpandAliases).
func commandAliasFor(user *users.UserRecord, flags events.EventFlag) func(string) string {
	if flags.Has(events.CmdButton) {
		return nil
	}
	return user.TryCommandAlias
}

// isKnownCommandLine reports whether TryCommand would run line as typed:
// split as the input loop splits it (SplitInput), aliases expanded, then a
// registered command the player may run, an emote, a known spell, an exit
// or a compass direction. Room-tree and quest intercepts are not counted.
func isKnownCommandLine(user *users.UserRecord, room *rooms.Room, line string) bool {
	return knownLine(user, room, line, 0)
}

// isKnownButtonLine is isKnownCommandLine for a line a touch button sends:
// TryCommand runs it with events.CmdButton, so the player's aliases are not
// expanded (guards 1 and 6 of the touch arc).
func isKnownButtonLine(user *users.UserRecord, room *rooms.Room, line string) bool {
	return knownLine(user, room, line, events.CmdButton)
}

// knownLine is the check behind both, with the alias rule flags give.
func knownLine(user *users.UserRecord, room *rooms.Room, line string, flags events.EventFlag) bool {
	verb, rest := SplitInput(strings.TrimSpace(line))
	if verb == `` {
		return false
	}
	cmd, _ := actions.ExpandAliases(verb, rest, commandAliasFor(user, flags))
```

- [ ] **Step 4: Run the tests and the package**

Run: `go test ./internal/usercommands/ -count=1`
Expected: `ok`.

- [ ] **Step 5: Sabotage**

In `commandAliasFor`, change `return nil` to `return user.TryCommandAlias`. Run step 2's command: both tests FAIL. Restore and re-run: `ok`.

- [ ] **Step 6: Guards and commit**

Run: `go test . ./internal/guards/ -count=1` (expected `ok`), then:

```bash
git add internal/usercommands/usercommands.go internal/usercommands/button_alias_test.go
git commit -F - <<'EOF'
feat(usercommands): a touch press skips the player's aliases (#779)

TryCommand expands a CmdButton line without the player's alias lookup;
system aliases still apply. isKnownButtonLine is the guards' twin of
isKnownCommandLine, sharing one check.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 5: `internal/buttons`: wire shapes, layouts, every kind of id, providers, context and state

**Files:**
- Create: `internal/buttons/protocol.go`, `layout.go`, `ids.go`, `provider.go`, `context.go`, `state.go`
- Create: `internal/buttons/fixture_test.go`, `ids_test.go`, `layout_test.go`, `provider_test.go`, `state_test.go`
- Modify: `internal/buttons/buttons.go` (package comment lines 1-9; `mu` comment line 51; `Forget` lines 154-160)

- [ ] **Step 1: Write the failing tests**

Create `internal/buttons/fixture_test.go`:

```go
package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

const (
	fixtureRoom   = 9760
	fixtureNext   = 9761
	fixtureViewer = 9762
	fixtureOther  = 9763
	fixtureGuard  = 761
	pebbleId      = 999971
)

var (
	upright  = connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{}, Touch: true}
	sideways = connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{14}, Touch: true}
)

// deckFixture is room 9760: an exit north, an unfound secret exit west and
// an unfound secret trapdoor; the viewer (9762), Keshd (9763), a Gate Guard
// (mob 761) and a Grey Pebble. lamp 60 is clear sight, 30 shapes, 0 none.
func deckFixture(t *testing.T, lamp int) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	mudlog.SetupLogger(nil, ``, ``, false)
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{"default": {BiomeId: "default"}}))
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{
		pebbleId: {ItemId: pebbleId, Name: "Grey Pebble", Type: items.Object},
	}))
	zero := 0.0
	room := &rooms.Room{RoomId: fixtureRoom, Zone: "DeckZone", Biome: "default", SkyLight: &zero,
		Title: "Yard", Description: "A packed earth yard.",
		Exits: map[string]exit.RoomExit{
			"north":    {RoomId: fixtureNext},
			"west":     {RoomId: fixtureNext, Secret: true},
			"trapdoor": {RoomId: fixtureNext, Secret: true},
		},
		Items: []items.Item{items.New(pebbleId)}}
	if lamp > 0 {
		room.Lamp = rooms.LampPtr(lamp)
	}
	next := &rooms.Room{RoomId: fixtureNext, Zone: "DeckZone", Biome: "default"}
	t.Cleanup(rooms.SeedRoomsForTest(
		map[int]*rooms.Room{fixtureRoom: room, fixtureNext: next},
		map[string]*rooms.ZoneConfig{"DeckZone": {Name: "DeckZone", RoomId: fixtureRoom,
			RoomIds: map[int]struct{}{fixtureRoom: {}, fixtureNext: {}}}},
	))
	guard := &mobs.Mob{MobId: 1, InstanceId: fixtureGuard, Zone: "DeckZone"}
	guard.Character.Name = "Gate Guard"
	guard.Character.RoomId = fixtureRoom
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{1: {MobId: 1, Zone: "DeckZone"}}, map[int]*mobs.Mob{fixtureGuard: guard}))
	room.AddMob(fixtureGuard)
	viewer := users.NewTestUser(fixtureViewer, "decker", "Decker", 97762)
	viewer.Character.RoomId = fixtureRoom
	other := users.NewTestUser(fixtureOther, "keshd", "Keshd", 97763)
	other.Character.RoomId = fixtureRoom
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{fixtureViewer: viewer, fixtureOther: other}))
	room.AddPlayer(fixtureViewer)
	room.AddPlayer(fixtureOther)
	t.Cleanup(func() { Forget(fixtureViewer); Forget(fixtureOther) })
	return viewer, room
}

// ctxFor is the context a deck connection reporting deck would get.
func ctxFor(u *users.UserRecord, room *rooms.Room, deck connections.DeckReport) *Context {
	return &Context{User: u, Room: room, State: StateOf(u), Deck: deck}
}

func startFight(t *testing.T, u *users.UserRecord) {
	t.Helper()
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: fixtureGuard}}, state.TransitionReason{}))
	require.True(t, u.Character.IsInCombat(), "premise: fighting")
}

// putToSleep gives u condition 15 with its shipped sleeping flag.
func putToSleep(t *testing.T, u *users.UserRecord) {
	t.Helper()
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		15: {ConditionId: 15, Name: "Sleeping", TriggerCount: 1000000, Flags: []conditions.Flag{conditions.Sleeping}},
	}))
	require.NoError(t, u.Character.AddCondition(15, false))
	require.True(t, u.Character.HasConditionFlag(conditions.Sleeping), "premise: asleep")
}
```

Create `internal/buttons/ids_test.go`:

```go
package buttons

import (
	"regexp"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/prompt"
	"github.com/stretchr/testify/require"
)

var issuedIdShape = regexp.MustCompile(`^b[0-9a-f]{8}$`)

// Section 6: a fixed button's role id stays for the session, is opaque, and
// is the player's own.
func TestRoleId_StableOpaqueAndPerPlayer(t *testing.T) {
	t.Cleanup(func() { Forget(1); Forget(2) })
	a := RoleId(1, RoleInteract)
	require.Regexp(t, issuedIdShape, a)
	require.Equal(t, a, RoleId(1, RoleInteract), "a role keeps its id")
	require.NotEqual(t, a, RoleId(1, RoleAttack), "each role has its own id")
	require.NotEqual(t, a, RoleId(2, RoleInteract), "each player has their own ids")
	require.True(t, IsButtonId(a))
	for _, notOurs := range []string{"m1", "x0123abcd", "b0123abc", "bxyz12345", "", "b0123abcde"} {
		require.False(t, IsButtonId(notOurs), notOurs)
	}
}

// Section 6 (BAR round 4 C1): a shortcut cell's id names its content. The
// same content keeps it; new content gets a new id, and the old one is
// stale, never run as the new content; an emptied cell's id is stale.
func TestShortcutId_ChangesWithItsContent(t *testing.T) {
	t.Cleanup(func() { Forget(1) })
	potion := ShortcutId(1, CellShortcut1, "quaff !30001:aaa")
	require.Equal(t, potion, ShortcutId(1, CellShortcut1, "quaff !30001:aaa"))
	taunt := ShortcutId(1, CellShortcut1, "taunt")
	require.NotEqual(t, potion, taunt)
	require.Equal(t, entryNone, lookup(1, potion).kind, "the old content's id is stale")
	require.Equal(t, entryShortcut, lookup(1, taunt).kind)
	dropShortcut(1, CellShortcut1)
	require.Equal(t, entryNone, lookup(1, taunt).kind, "an emptied cell's id is stale")
}

// Guard 1, the dialogue and prompt half (section 6, P29): ids are bound to
// the question's menu object. AskMenu reuses the question for the same
// heading and builds a new menu each time, so a question-1 press is refused
// at question 2 even though the answer's text is the same.
func TestMenuIds_BoundToTheMenuObject(t *testing.T) {
	t.Cleanup(func() { Forget(1) })
	p := &prompt.Prompt{}
	q1 := p.AskMenu(menu.Confirm("Sell the sword?", "Yes", "No"))
	m1 := q1.Menu
	ids1 := IssueMenu(1, m1, []string{"1", "2"})
	require.Len(t, ids1, 2)
	owner, answer, ok := ResolveMenu(1, ids1[0])
	require.True(t, ok)
	require.Same(t, m1, owner.(*menu.Menu))
	require.Equal(t, "1", answer)

	q2 := p.AskMenu(menu.Confirm("Sell the sword?", "Yes", "No"))
	require.Same(t, q1, q2, "premise: the same heading reuses the question")
	require.NotSame(t, m1, q2.Menu, "premise: and builds a new menu")
	ids2 := IssueMenu(1, q2.Menu, []string{"1", "2"})
	require.NotEqual(t, ids1[0], ids2[0], "the same answer text gets a new id")
	_, _, ok = ResolveMenu(1, ids1[0])
	require.False(t, ok, "a question-1 press is refused at question 2")
	owner, answer, ok = ResolveMenu(1, ids2[0])
	require.True(t, ok)
	require.Same(t, q2.Menu, owner.(*menu.Menu))
	require.Equal(t, "1", answer)
	_, _, ok = ResolveMenu(2, ids2[0])
	require.False(t, ok, "another player's ids are not this player's")
}

func TestForget_DropsEveryKindOfId(t *testing.T) {
	role := RoleId(1, RoleCast)
	short := ShortcutId(1, CellShortcut2, "hint")
	asked := IssueMenu(1, &menu.Menu{}, []string{"1"})
	Forget(1)
	for _, id := range []string{role, short, asked[0]} {
		require.Equal(t, entryNone, lookup(1, id).kind, id)
	}
}
```

Create `internal/buttons/layout_test.go`:

```go
package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

// Decision A5: the three grids the spec names, and nothing for any other
// grid, a hidden deck or no report.
func TestGridOf(t *testing.T) {
	for _, tc := range []struct {
		d    connections.DeckReport
		want Grid
	}{
		{upright, GridUpright},
		{sideways, GridSideways},
		{connections.DeckReport{Reported: true, Rows: 2, Cols: 12, Touch: true}, GridWide},
		{connections.DeckReport{Reported: true, Rows: 3, Cols: 4, Touch: true}, GridNone},
		{connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Touch: false}, GridNone},
		{connections.DeckReport{Rows: 2, Cols: 6, Touch: true}, GridNone},
	} {
		require.Equal(t, tc.want, GridOf(tc.d), "%+v", tc.d)
	}
}

// Section 5's cells, row-major and 0-based (decision A4).
func TestCellIndex_PlacesTheNamedCells(t *testing.T) {
	for _, tc := range []struct {
		deck connections.DeckReport
		want map[string]int
	}{
		{upright, map[string]int{CellUp: 0, CellNorth: 1, CellDown: 2, CellOtherExits: 3, RoleTarget: 4, RoleInteract: 5,
			CellWest: 6, CellSouth: 7, CellEast: 8, RoleAttack: 9, RoleCast: 10, RoleMore: 11}},
		{sideways, map[string]int{CellUp: 0, CellNorth: 1, CellDown: 2, CellWest: 3, CellSouth: 4, CellEast: 5,
			CellOtherExits: 6, RoleTarget: 7, RoleInteract: 8, RoleAttack: 9, RoleCast: 10, RoleMore: 11,
			CellShortcut1: 12, CellShortcut2: 13}},
		{connections.DeckReport{Reported: true, Rows: 2, Cols: 10, Reserved: []int{}, Touch: true},
			map[string]int{CellUp: 0, RoleInteract: 5, CellWest: 10, RoleMore: 15}},
	} {
		for name, cell := range tc.want {
			got, ok := CellIndex(tc.deck, name)
			require.True(t, ok, "%s on %dx%d", name, tc.deck.Rows, tc.deck.Cols)
			require.Equal(t, cell, got, "%s on %dx%d", name, tc.deck.Rows, tc.deck.Cols)
		}
	}
	_, ok := CellIndex(upright, CellShortcut1)
	require.False(t, ok, "the upright deck has no shortcut cell in 3a-1 (A8)")
	kept := upright
	kept.Reserved = []int{3}
	_, ok = CellIndex(kept, CellOtherExits)
	require.False(t, ok, "a reserved cell is the client's")
}

// D25 and decision A1: what each state shows.
func TestCellShown_WhatEachStateShows(t *testing.T) {
	for _, tc := range []struct {
		state, cell string
		want        bool
	}{
		{StateFree, CellNorth, true}, {StateFree, CellOtherExits, true}, {StateFree, RoleInteract, true}, {StateFree, CellShortcut1, true},
		{StateAsleep, CellNorth, true}, {StateAsleep, CellOtherExits, false}, {StateAsleep, RoleMore, true},
		{StateCombat, CellNorth, false}, {StateCombat, CellOtherExits, false}, {StateCombat, RoleAttack, true}, {StateCombat, CellShortcut1, false},
		{StatePrompt, RoleInteract, false}, {StatePrompt, CellNorth, false},
		{StateDialogue, RoleInteract, false}, {StateDialogue, CellNorth, false},
		{StateFree, "flee", false},
	} {
		require.Equal(t, tc.want, cellShown(tc.state, tc.cell), "%s in %s", tc.cell, tc.state)
	}
}
```

Create `internal/buttons/provider_test.go`:

```go
package buttons

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// R16 and guard 6: a role takes no shortcut kind, a shortcut cell takes one
// from the closed list, nothing else is a slot, and a slot has one provider.
func TestRegister_RefusesWhatTheClosedListsDoNotAllow(t *testing.T) {
	require.Panics(t, func() { Register(FuncProvider{SlotName: RoleInteract, KindName: "hint"}) }, "a role takes no kind")
	require.Panics(t, func() { Register(FuncProvider{SlotName: CellShortcut1, KindName: "potion"}) }, "potion is not a shortcut kind")
	require.Panics(t, func() { Register(FuncProvider{SlotName: "flee"}) }, "flee is not a slot in 3a-1")
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleMore}))
	require.Panics(t, func() { Register(FuncProvider{SlotName: RoleMore}) }, "one provider per slot")
	_, kept := Providers()[RoleInteract]
	require.False(t, kept, "a refused provider is not kept")
	require.Panics(t, func() { RegisterForTest(FuncProvider{SlotName: CellShortcut2}) }, "the test door checks too")
}

func TestRegisterForTest_RestoresWhatWasThere(t *testing.T) {
	labelled := func(label string) FuncProvider {
		return FuncProvider{SlotName: RoleCast, FaceFunc: func(*Context) (Face, bool) { return Face{Label: label}, true }}
	}
	undoOne := RegisterForTest(labelled("one"))
	undoTwo := RegisterForTest(labelled("two"))
	face, _ := providerFor(RoleCast).Face(nil)
	require.Equal(t, "two", face.Label)
	undoTwo()
	face, _ = providerFor(RoleCast).Face(nil)
	require.Equal(t, "one", face.Label)
	undoOne()
	require.Nil(t, providerFor(RoleCast))
}

func TestFuncProvider_NilFunctionsDoNothing(t *testing.T) {
	var p Provider = FuncProvider{SlotName: RoleTarget}
	_, ok := p.Face(nil)
	require.False(t, ok)
	_, ok = p.Line(nil, false)
	require.False(t, ok)
	_, ok = p.Level(nil, Descriptor{})
	require.False(t, ok)
}
```

Create `internal/buttons/state_test.go`:

```go
package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// D25: free, then asleep, then a fight, which outranks sleep.
func TestStateOf_FreeAsleepAndAFight(t *testing.T) {
	viewer, _ := deckFixture(t, 60)
	require.Equal(t, StateFree, StateOf(viewer))
	putToSleep(t, viewer)
	require.Equal(t, StateAsleep, StateOf(viewer))
	startFight(t, viewer)
	require.Equal(t, StateCombat, StateOf(viewer), "a fight outranks sleep")
}

// D25: an open game menu is the dialogue state; an open prompt is the
// prompt state.
func TestStateOf_DialogueAndPrompt(t *testing.T) {
	viewer, _ := deckFixture(t, 60)
	_, opened := viewer.OpenMenu(menu.Menu{Heading: "Talk with the guard",
		Entries: []menu.Entry{{Id: "rumours", Label: "Rumours"}}, Leave: "Leave"}, menu.Session{})
	require.True(t, opened, "premise: the talk menu opened")
	require.Equal(t, StateDialogue, StateOf(viewer))

	other := users.GetByUserId(fixtureOther)
	other.StartPrompt("mail", "Decker")
	require.NotNil(t, other.GetPrompt(), "premise: the prompt opened")
	require.Equal(t, StatePrompt, StateOf(other))
	require.Equal(t, StateFree, StateOf(nil))
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/buttons/ -count=1`
Expected: FAIL to compile, `undefined: RoleId`, `undefined: Grid`, `undefined: FuncProvider`, `undefined: StateOf`, `undefined: Context`.

- [ ] **Step 3: Write `internal/buttons/protocol.go`**

```go
package buttons

// The deck states (touch arc spec 3, D25), in the order StateOf tests them.
const (
	StatePrompt   = `prompt`
	StateDialogue = `dialogue`
	StateCombat   = `combat`
	StateAsleep   = `asleep`
	StateFree     = `free`
)

// Button kinds (spec section 6). A level's paging More is the client's own
// (P5), so the server sends no KindMore; it is named for the client.
const (
	KindMove       = `move`
	KindCommand    = `command`
	KindOtherExits = `other-exits`
	KindBack       = `back`
	KindMore       = `more`
)

// Homes (R16): a fixed button's tree is a command's one home; a shortcut
// brings a command forward for the moment, and guard 6 ignores it (P11).
const (
	HomeFixed    = `fixed`
	HomeShortcut = `shortcut`
)

// Button is one deck button as Char.Buttons and Char.Button.Level send it.
// The client draws it and sends back only Id. On the top level Cell is its
// place on the client's grid (row-major, 0-based); in a level it is its
// place in the level's list, which the client pages (decision A4 of plan
// 3a-1).
type Button struct {
	Id        string `json:"id"`
	Cell      int    `json:"cell"`
	Label     string `json:"label"`
	Aria      string `json:"aria"`
	Icon      string `json:"icon"`
	Kind      string `json:"kind"`
	Home      string `json:"home"`
	Dim       bool   `json:"dim"`
	Long      bool   `json:"long"`
	Opens     bool   `json:"opens"`
	LongOpens bool   `json:"longOpens"`
}

// Top is the Char.Buttons payload: the state, the top level's buttons, and
// whether the client must go back to the top level (a stale press, an
// expired level).
type Top struct {
	State string   `json:"state"`
	Top   []Button `json:"top"`
	Reset bool     `json:"reset"`
}

// Level is the Char.Button.Level payload, the answer to one
// Char.Button.Open. Seq echoes the Open's; Parent is the id that was opened;
// Back is the Back button (nil on a first level, whose Back is the
// client's, P4); More is true when the list runs past the cells the level
// owns; Stay keeps the level open after a press (P1); State and Room let the
// client drop a level that arrives after the deck moved on (P2).
type Level struct {
	Seq    int      `json:"seq"`
	Parent string   `json:"parent"`
	Back   *Button  `json:"back"`
	Items  []Button `json:"items"`
	More   bool     `json:"more"`
	Stay   bool     `json:"stay"`
	State  string   `json:"state"`
	Room   int      `json:"room"`
}
```

- [ ] **Step 4: Write `internal/buttons/layout.go`**

```go
package buttons

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/connections"
)

// The top level's named cells (spec section 5). The T's cells are named by
// their direction, so a T cell's name is also its fixed id's key.
const (
	CellUp         = `up`
	CellNorth      = `north`
	CellDown       = `down`
	CellWest       = `west`
	CellSouth      = `south`
	CellEast       = `east`
	CellOtherExits = `other-exits`
	CellShortcut1  = `shortcut-1`
	CellShortcut2  = `shortcut-2`
)

// The five fixed buttons (roadmap open question 1; R16).
const (
	RoleTarget   = `target`
	RoleInteract = `interact`
	RoleAttack   = `attack`
	RoleCast     = `cast`
	RoleMore     = `more`
)

// Roles are the five fixed buttons in deck order.
var Roles = []string{RoleTarget, RoleInteract, RoleAttack, RoleCast, RoleMore}

// shortcutCells are the cells a shortcut provider may fill in 3a-1: the
// sideways phone's row 5 (P8; decision A8).
var shortcutCells = []string{CellShortcut1, CellShortcut2}

// ShortcutKinds is the closed list of shortcut providers (R16, guard 6):
// combat moves, the contextual slots, dropped buffs, Hint, Wake and Cancel.
var ShortcutKinds = map[string]bool{
	`combat-move`:       true,
	`contextual`:        true,
	`dropped-condition`: true,
	`hint`:              true,
	`wake`:              true,
	`cancel`:            true,
}

func isShortcutCell(slot string) bool { return slices.Contains(shortcutCells, slot) }

// Grid is the deck shape a client reported.
type Grid int

const (
	GridNone     Grid = iota // no deck, a hidden deck, or a shape the layouts do not know
	GridUpright              // 2 rows of 6 (a phone held upright)
	GridSideways             // 5 rows of 3 (a phone held sideways, R19)
	GridWide                 // 2 rows of more than 6 (a tablet)
)

// GridOf is the deck d describes (decision A5).
func GridOf(d connections.DeckReport) Grid {
	switch {
	case !d.Reported || !d.Touch:
		return GridNone
	case d.Rows == 2 && d.Cols == 6:
		return GridUpright
	case d.Rows == 2 && d.Cols > 6:
		return GridWide
	case d.Rows == 5 && d.Cols == 3:
		return GridSideways
	}
	return GridNone
}

// place is a named cell's row and column.
type place struct{ row, col int }

// uprightPlaces is section 5's upright phone, also the first six columns of
// a wide deck: row 1 Up, North, Down, other exits, Target, Interact; row 2
// West, South, East, Attack, Cast, More.
var uprightPlaces = map[string]place{
	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2}, CellOtherExits: {0, 3}, RoleTarget: {0, 4}, RoleInteract: {0, 5},
	CellWest: {1, 0}, CellSouth: {1, 1}, CellEast: {1, 2}, RoleAttack: {1, 3}, RoleCast: {1, 4}, RoleMore: {1, 5},
}

// sidewaysPlaces is section 5's sideways phone (R19): rows 1 and 2 the T,
// row 3 other exits, Target, Interact; row 4 Attack, Cast, More; row 5 two
// shortcut cells and the client's Menu.
var sidewaysPlaces = map[string]place{
	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2},
	CellWest: {1, 0}, CellSouth: {1, 1}, CellEast: {1, 2},
	CellOtherExits: {2, 0}, RoleTarget: {2, 1}, RoleInteract: {2, 2},
	RoleAttack: {3, 0}, RoleCast: {3, 1}, RoleMore: {3, 2},
	CellShortcut1: {4, 0}, CellShortcut2: {4, 1},
}

// CellIndex is the cell the named cell takes on d's grid (row-major,
// 0-based); ok is false when the grid has no such cell or the client keeps
// it (reserved).
func CellIndex(d connections.DeckReport, name string) (int, bool) {
	var places map[string]place
	switch GridOf(d) {
	case GridUpright, GridWide:
		places = uprightPlaces
	case GridSideways:
		places = sidewaysPlaces
	default:
		return 0, false
	}
	p, ok := places[name]
	if !ok {
		return 0, false
	}
	idx := p.row*d.Cols + p.col
	if slices.Contains(d.Reserved, idx) {
		return 0, false
	}
	return idx, true
}

// cellShown reports whether state shows the named cell (D25; decision A1):
// the T moves in the free and asleep states (a move wakes and walks, D31);
// the other-exits cell is free only (asleep it is Wake's, D26); the roles
// stay in a fight; the shortcut cells are free and asleep only in 3a-1; a
// prompt and a talk show none of these (plan 3f fills them).
func cellShown(state, cell string) bool {
	switch cell {
	case CellUp, CellNorth, CellDown, CellWest, CellSouth, CellEast:
		return state == StateFree || state == StateAsleep
	case CellOtherExits:
		return state == StateFree
	case RoleTarget, RoleInteract, RoleAttack, RoleCast, RoleMore:
		return state == StateFree || state == StateAsleep || state == StateCombat
	case CellShortcut1, CellShortcut2:
		return state == StateFree || state == StateAsleep
	}
	return false
}
```

- [ ] **Step 5: Write `internal/buttons/provider.go`**

```go
package buttons

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/GoMudEngine/GoMud/internal/messaging"
)

// MaxDepth is the deepest level under a top-level button (R10: three
// levels, counted from the button pressed).
const MaxDepth = 3

// Face is what a role or shortcut cell shows now.
type Face struct {
	Label     string
	Aria      string // the screen reader's words; Label when empty
	Icon      string
	Dim       bool // never from per-round busy state (P19)
	Long      bool // the corner mark: a long press does more
	Opens     bool // a tap opens a level
	LongOpens bool // a long press opens a level; else it runs Line(ctx, true)
	// Key names a shortcut's content (the buff, the potion, the move); new
	// content gets a new id (ShortcutId). Ignored for a role.
	Key string
}

// Item is one button of a level, bound to the one object it names.
type Item struct {
	// Key keeps the item's cell across rebuilds (Ref when empty, then Label).
	Key   string
	Label string
	Aria  string // Label when empty
	Icon  string
	Dim   bool
	Home  string // HomeFixed when empty; HomeShortcut for a brought-forward item (P11)
	// Ref is the object the item names (an actions.VisibleThing's Ref),
	// checked present and seen at Need when it is pressed; "" names no room
	// object (a spell, a recipe).
	Ref  string
	Need messaging.SightDecision // SightFull: named only (Talk); SightShapes: a shape will do
	Line string                  // the typed line a press runs
	// Opens makes a tap open the deeper level named by Sub.
	Opens bool
	Sub   string
}

// LevelFace is what a provider builds for one level.
type LevelFace struct {
	Items []Item
	Stay  bool // a press keeps the level open, rebuilt after its line ran (P1)
}

// Descriptor names one level: the slot whose button opened the chain,
// whether that was a long press, and the item steps below it. Titles holds
// the label of each button that opened a level in the chain, so Back can
// name where it goes. Back rebuilds a parent from its descriptor with the
// data of the moment (section 6).
type Descriptor struct {
	Slot   string
	Long   bool
	Path   []string
	Titles []string
}

func (d Descriptor) depth() int { return len(d.Path) + 1 }

func (d Descriptor) child(step, title string) Descriptor {
	return Descriptor{Slot: d.Slot, Long: d.Long,
		Path: append(slices.Clone(d.Path), step), Titles: append(slices.Clone(d.Titles), title)}
}

func (d Descriptor) parent() Descriptor {
	return Descriptor{Slot: d.Slot, Long: d.Long,
		Path: slices.Clone(d.Path[:len(d.Path)-1]), Titles: slices.Clone(d.Titles[:len(d.Titles)-1])}
}

// key names the level for the cell memory (decision A7).
func (d Descriptor) key() string {
	press := `tap`
	if d.Long {
		press = `long`
	}
	return d.Slot + "\x1f" + press + "\x1f" + strings.Join(d.Path, "\x1f")
}

// Provider fills one top-level slot: a role (Kind "") or a shortcut cell
// (Kind from ShortcutKinds). Later plans register them (Interact in 3a-2,
// Attack in 3c and so on); 3a-1 registers none.
type Provider interface {
	Slot() string
	Kind() string
	// Face is what the cell shows now; ok false leaves it blank.
	Face(ctx *Context) (Face, bool)
	// Line is the typed line a press on the cell runs (long for a long
	// press), resolved at press time; ok false refuses the press as stale.
	Line(ctx *Context, long bool) (string, bool)
	// Level builds the level d names; ok false means it no longer applies.
	Level(ctx *Context, d Descriptor) (LevelFace, bool)
}

// FuncProvider is a Provider built from functions: a nil function shows
// nothing, runs nothing or opens nothing. The guards' probes use it, and so
// may a small provider.
type FuncProvider struct {
	SlotName  string
	KindName  string
	FaceFunc  func(*Context) (Face, bool)
	LineFunc  func(*Context, bool) (string, bool)
	LevelFunc func(*Context, Descriptor) (LevelFace, bool)
}

func (f FuncProvider) Slot() string { return f.SlotName }
func (f FuncProvider) Kind() string { return f.KindName }

func (f FuncProvider) Face(ctx *Context) (Face, bool) {
	if f.FaceFunc == nil {
		return Face{}, false
	}
	return f.FaceFunc(ctx)
}

func (f FuncProvider) Line(ctx *Context, long bool) (string, bool) {
	if f.LineFunc == nil {
		return ``, false
	}
	return f.LineFunc(ctx, long)
}

func (f FuncProvider) Level(ctx *Context, d Descriptor) (LevelFace, bool) {
	if f.LevelFunc == nil {
		return LevelFace{}, false
	}
	return f.LevelFunc(ctx, d)
}

var (
	providersMu sync.RWMutex
	// providers is the registered provider of each slot. Guarded by providersMu.
	providers = map[string]Provider{}
)

// Register adds p for its slot, at init. A role with a kind, a shortcut cell
// with a kind not in ShortcutKinds, any other slot, or a second provider for
// one slot panics: a wiring mistake must stop the boot.
func Register(p Provider) {
	if err := checkProvider(p); err != nil {
		panic(err)
	}
	providersMu.Lock()
	defer providersMu.Unlock()
	if _, taken := providers[p.Slot()]; taken {
		panic(fmt.Sprintf("buttons: a second provider for %q", p.Slot()))
	}
	providers[p.Slot()] = p
}

// RegisterForTest puts p in its slot, replacing any provider there, and
// returns the cleanup that puts back what was there. It checks p as
// Register does. FOR TEST USE ONLY.
func RegisterForTest(p Provider) func() {
	if err := checkProvider(p); err != nil {
		panic(err)
	}
	providersMu.Lock()
	prev, had := providers[p.Slot()]
	providers[p.Slot()] = p
	providersMu.Unlock()
	return func() {
		providersMu.Lock()
		defer providersMu.Unlock()
		if had {
			providers[p.Slot()] = prev
		} else {
			delete(providers, p.Slot())
		}
	}
}

// Providers is a copy of the registry by slot, for the guards.
func Providers() map[string]Provider {
	providersMu.RLock()
	defer providersMu.RUnlock()
	out := make(map[string]Provider, len(providers))
	for slot, p := range providers {
		out[slot] = p
	}
	return out
}

func providerFor(slot string) Provider {
	providersMu.RLock()
	defer providersMu.RUnlock()
	return providers[slot]
}

func checkProvider(p Provider) error {
	slot, kind := p.Slot(), p.Kind()
	switch {
	case slices.Contains(Roles, slot):
		if kind != `` {
			return fmt.Errorf("buttons: the %s role takes no shortcut kind, got %q", slot, kind)
		}
	case isShortcutCell(slot):
		if !ShortcutKinds[kind] {
			return fmt.Errorf("buttons: shortcut cell %s needs a kind from ShortcutKinds, got %q", slot, kind)
		}
	default:
		return fmt.Errorf("buttons: %q is not a role or a shortcut cell", slot)
	}
	return nil
}
```

- [ ] **Step 6: Write `internal/buttons/ids.go`**

```go
package buttons

import (
	"regexp"

	"github.com/GoMudEngine/GoMud/internal/util"
)

// held is what one player holds beyond movement (touch arc spec 3, section
// 6): the fixed buttons' role ids for the session, each shortcut cell's
// content id, the one level the client may show with the cells its levels'
// items keep, the ids of the open menu or prompt question, and the stay
// presses waiting to run. Guarded by mu (buttons.go).
type held struct {
	roles     map[string]string
	shortcuts map[string]shortcutIssue
	level     *openLevel
	cellMemo  map[string]map[string]int
	menu      *menuIssue
	stays     int
}

// shortcutIssue is the id a shortcut cell's content was given.
type shortcutIssue struct {
	id  string
	key string
}

// menuIssue is the ids of one menu or prompt question, bound to its object.
type menuIssue struct {
	owner any
	byId  map[string]string
}

// openLevel is the one level a player's client may show: the room and state
// it was built in, its descriptor, the seq and id it was opened with, its
// Back id and its items by id. It expires as a whole on a room change, a
// state change or another Open (section 6).
type openLevel struct {
	roomId int
	state  string
	desc   Descriptor
	seq    int
	parent string
	stay   bool
	backId string
	items  map[string]Item
}

// heldBy is each player's held ids, by user id. Guarded by mu.
var heldBy = map[int]*held{}

// heldFor returns userId's record, making it. The caller holds mu.
func heldFor(userId int) *held {
	h := heldBy[userId]
	if h == nil {
		h = &held{roles: map[string]string{}, shortcuts: map[string]shortcutIssue{}, cellMemo: map[string]map[string]int{}}
		heldBy[userId] = h
	}
	return h
}

// holds reports whether id is one of h's ids. The caller holds mu.
func (h *held) holds(id string) bool {
	for _, v := range h.roles {
		if v == id {
			return true
		}
	}
	for _, s := range h.shortcuts {
		if s.id == id {
			return true
		}
	}
	if h.level != nil {
		if h.level.backId == id {
			return true
		}
		if _, ok := h.level.items[id]; ok {
			return true
		}
	}
	if h.menu != nil {
		if _, ok := h.menu.byId[id]; ok {
			return true
		}
	}
	return false
}

// buttonIdPattern is the shape of every id but movement's: "b" and eight hex
// digits.
var buttonIdPattern = regexp.MustCompile(`^b[0-9a-f]{8}$`)

// IsButtonId reports whether id has the shape of a button id.
func IsButtonId(id string) bool { return buttonIdPattern.MatchString(id) }

// newButtonId is a fresh opaque id for h: "b" and eight random hex digits
// from crypto/rand, none of h's other ids. It encodes nothing. The caller
// holds mu.
func newButtonId(h *held) string {
	for {
		id := `b` + util.RandomHex(4)
		if !h.holds(id) {
			return id
		}
	}
}

// RoleId returns the session id of a fixed button (one of Roles, or
// CellOtherExits) for userId, issuing it the first time. A role id resolves
// its line at press time, through its provider (section 6).
func RoleId(userId int, role string) string {
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	if id, ok := h.roles[role]; ok {
		return id
	}
	id := newButtonId(h)
	h.roles[role] = id
	return id
}

// ShortcutId returns the id of the content key a shortcut cell shows. The
// same key keeps its id; new content gets a new id and the old one is stale,
// so a press on it is never run as the new content (BAR round 4 C1).
func ShortcutId(userId int, cell, key string) string {
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	if s, ok := h.shortcuts[cell]; ok && s.key == key {
		return s.id
	}
	delete(h.shortcuts, cell)
	id := newButtonId(h)
	h.shortcuts[cell] = shortcutIssue{id: id, key: key}
	return id
}

// dropShortcut forgets the id of a shortcut cell that shows nothing now.
func dropShortcut(userId int, cell string) {
	mu.Lock()
	defer mu.Unlock()
	if h := heldBy[userId]; h != nil {
		delete(h.shortcuts, cell)
	}
}

// IssueMenu gives each answer of one menu or prompt question an id bound to
// owner, the menu object it answers (compared by identity: pass a pointer,
// such as prompt.Question.Menu, P29). It replaces the ids issued for the
// menu before, so a late press on an earlier menu or question is stale even
// when its answer's text is the same (section 6; decision A9). Plan 3f
// issues them and checks the owner in processInput.
func IssueMenu(userId int, owner any, answers []string) []string {
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(userId)
	next := &menuIssue{owner: owner, byId: map[string]string{}}
	h.menu = next
	ids := make([]string, len(answers))
	for i, answer := range answers {
		id := newButtonId(h)
		next.byId[id] = answer
		ids[i] = id
	}
	return ids
}

// ResolveMenu returns the menu object and the answer id was issued for, and
// whether userId holds it.
func ResolveMenu(userId int, id string) (owner any, answer string, ok bool) {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || h.menu == nil {
		return nil, ``, false
	}
	answer, ok = h.menu.byId[id]
	if !ok {
		return nil, ``, false
	}
	return h.menu.owner, answer, true
}

// entryKind is what an id was issued as.
type entryKind int

const (
	entryNone entryKind = iota
	entryRole
	entryShortcut
	entryItem
	entryBack
	entryMenu
)

// entry is what lookup found.
type entry struct {
	kind  entryKind
	slot  string     // entryRole, entryShortcut: the cell it fills
	key   string     // entryShortcut: the content it was issued for
	level *openLevel // entryItem, entryBack: the level it belongs to
	item  Item       // entryItem
}

// lookup finds what id was issued to userId as; entryNone for an id never
// issued to this player or no longer held.
func lookup(userId int, id string) entry {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || id == `` {
		return entry{}
	}
	for role, v := range h.roles {
		if v == id {
			return entry{kind: entryRole, slot: role}
		}
	}
	for cell, s := range h.shortcuts {
		if s.id == id {
			return entry{kind: entryShortcut, slot: cell, key: s.key}
		}
	}
	if lv := h.level; lv != nil {
		if lv.backId == id {
			return entry{kind: entryBack, level: lv}
		}
		if it, ok := lv.items[id]; ok {
			return entry{kind: entryItem, level: lv, item: it}
		}
	}
	if h.menu != nil {
		if _, ok := h.menu.byId[id]; ok {
			return entry{kind: entryMenu}
		}
	}
	return entry{}
}
```

- [ ] **Step 7: Write `internal/buttons/context.go` and `internal/buttons/state.go`**

`internal/buttons/context.go`:

```go
package buttons

import (
	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Context is one build of a player's deck: who, where, in which state, on
// which grid. It reads the player's sight and what they can see once, when
// first asked, so one build asks each once.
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

// Fresh is a new context for the same player, room and deck, with the state
// read again and nothing cached: a press is checked against the world as it
// is now, not as the level was built.
func (c *Context) Fresh() *Context {
	return &Context{User: c.User, Room: c.Room, State: StateOf(c.User), Deck: c.Deck}
}

// Sight is messaging.ParticipantSight for the player in the room.
func (c *Context) Sight() messaging.SightDecision {
	if c.Room == nil {
		return messaging.SightNone
	}
	if c.sight == nil {
		s := messaging.ParticipantSight(c.User.Character, c.Room)
		c.sight = &s
	}
	return *c.sight
}

// Visible is actions.VisibleHere for the player in the room (D18).
func (c *Context) Visible() actions.Visible {
	if c.visible == nil {
		v := actions.VisibleHere(c.User, c.Room)
		c.visible = &v
	}
	return *c.visible
}
```

`internal/buttons/state.go`:

```go
package buttons

import (
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// StateOf picks u's one deck state (D25), in order: a prompt, a game menu
// (dialogue), a fight, sleep, else free. A nil player is free.
func StateOf(u *users.UserRecord) string {
	switch {
	case u == nil || u.Character == nil:
		return StateFree
	case u.GetPrompt() != nil:
		return StatePrompt
	case u.HasOpenMenu():
		return StateDialogue
	case u.Character.IsInCombat():
		return StateCombat
	case u.Character.HasConditionFlag(conditions.Sleeping):
		return StateAsleep
	}
	return StateFree
}
```

- [ ] **Step 8: Forget drops the new ids; the package comment and `mu`**

Edit `internal/buttons/buttons.go`, old:

```go
// tried in the dark, live here too (darkmarks.go). All state is in memory and
// per session: nothing here is living state.
package buttons
```

New:

```go
// tried in the dark, live here too (darkmarks.go). Touch arc spec 3 (#779)
// grows it to every button: role ids for the five fixed buttons, shortcut
// content ids, level ids bound to an object and a room, and menu ids bound
// to a menu object (ids.go); the top level on the client's grid (layout.go,
// top.go); levels and presses (level.go, walk.go); and the provider registry
// later plans fill (provider.go). All state is in memory and per session:
// nothing here is living state.
package buttons
```

Edit, old:

```go
	// mu guards issuedTo and marksOf (darkmarks.go).
	mu sync.Mutex
```

New:

```go
	// mu guards issuedTo, marksOf (darkmarks.go) and heldBy (ids.go).
	mu sync.Mutex
```

Edit, old:

```go
// Forget drops every id and dark mark held for userId (they left the game).
func Forget(userId int) {
	mu.Lock()
	defer mu.Unlock()
	delete(issuedTo, userId)
	delete(marksOf, userId)
}
```

New:

```go
// Forget drops every id, open level and dark mark held for userId (they
// left the game).
func Forget(userId int) {
	mu.Lock()
	defer mu.Unlock()
	delete(issuedTo, userId)
	delete(marksOf, userId)
	delete(heldBy, userId)
}
```

- [ ] **Step 9: Run the tests**

Run: `go test ./internal/buttons/ -count=1`
Expected: `ok` (the movement and dark-mark tests stay green).

- [ ] **Step 10: Sabotage**

In `ShortcutId`, change `if s, ok := h.shortcuts[cell]; ok && s.key == key {` to `if s, ok := h.shortcuts[cell]; ok {`. Run step 9: `TestShortcutId_ChangesWithItsContent` FAILS. Restore. Then in `IssueMenu`, change `h.menu = next` to `if h.menu == nil { h.menu = next }`: `TestMenuIds_BoundToTheMenuObject` FAILS. Restore and re-run: `ok`.

- [ ] **Step 11: Guards and commit**

Run: `go test . ./internal/guards/ -count=1` (expected `ok`), then:

```bash
git add internal/buttons/buttons.go internal/buttons/protocol.go internal/buttons/layout.go internal/buttons/ids.go internal/buttons/provider.go internal/buttons/context.go internal/buttons/state.go internal/buttons/fixture_test.go internal/buttons/ids_test.go internal/buttons/layout_test.go internal/buttons/provider_test.go internal/buttons/state_test.go
git commit -F - <<'EOF'
feat(buttons): wire shapes, layouts, every kind of id, providers, state (#779)

Char.Buttons and Char.Button.Level shapes; the upright, wide and sideways
cell layouts; role ids for the session, shortcut ids that change with their
content, menu ids bound to the menu object; the Provider interface and its
closed-list registry; Context; StateOf in D25's order.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 6: `internal/buttons`: the top level (`BuildTop`, `Signature`)

**Files:**
- Create: `internal/buttons/top.go`
- Create: `internal/buttons/top_test.go`

- [ ] **Step 1: Write the failing test**

Create `internal/buttons/top_test.go`:

```go
package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

func cellsOf(top Top) map[int]Button {
	out := map[int]Button{}
	for _, b := range top.Top {
		out[b.Cell] = b
	}
	return out
}

// probe is a provider for slot that shows face and runs line.
func probe(slot string, face Face, line string) FuncProvider {
	return FuncProvider{SlotName: slot,
		FaceFunc: func(*Context) (Face, bool) { return face, true },
		LineFunc: func(*Context, bool) (string, bool) { return line, line != `` }}
}

// Decision A1: with no provider the free top level is the T and the
// other-exits button, as data on the client's grid.
func TestBuildTop_NoProvidersIsTheMovementSkeleton(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StateFree, top.State)
	cells := cellsOf(top)
	require.Len(t, cells, 7)
	for cell, want := range map[int]string{0: "m5", 1: "m1", 2: "m6", 6: "m4", 7: "m2", 8: "m3"} {
		require.Equal(t, want, cells[cell].Id, "cell %d", cell)
		require.Equal(t, KindMove, cells[cell].Kind)
		require.Equal(t, HomeFixed, cells[cell].Home)
	}
	require.False(t, cells[1].Dim, "north is an exit here")
	require.Equal(t, "Go north", cells[1].Aria)
	require.True(t, cells[7].Dim, "no exit south")
	require.Equal(t, "No way south", cells[7].Aria)
	require.True(t, cells[6].Dim, "an unfound secret west is no way west")
	other := cells[3]
	require.Equal(t, KindOtherExits, other.Kind)
	require.Regexp(t, issuedIdShape, other.Id)
	require.Equal(t, RoleId(viewer.UserId, CellOtherExits), other.Id, "decision A19")
	require.True(t, other.Dim, "the only other exit is an unfound secret trapdoor")
	require.Equal(t, "No other exits", other.Aria)
	viewer.Character.LearnSecretExit(fixtureRoom, "trapdoor")
	require.False(t, cellsOf(BuildTop(ctxFor(viewer, room, upright)))[3].Dim, "found, it lights the other-exits button")
}

// In the dark every T button stays live: the dark offers the fixed ids.
func TestBuildTop_TheDarkKeepsTheTLive(t *testing.T) {
	viewer, room := deckFixture(t, 0)
	require.Equal(t, messaging.SightNone, messaging.ParticipantSight(viewer.Character, room), "premise")
	cells := cellsOf(BuildTop(ctxFor(viewer, room, upright)))
	for _, c := range []int{0, 1, 2, 6, 7, 8} {
		require.False(t, cells[c].Dim, "cell %d", c)
	}
	require.True(t, cells[3].Dim, "the dark lists no other exit")
}

// D25 and A1: a fight keeps the roles and drops the T; sleep keeps the T and
// drops the other-exits button; a prompt and a talk show nothing yet.
func TestBuildTop_EachStateShowsItsCells(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(probe(RoleAttack, Face{Label: "Attack"}, "attack #761")))

	putToSleep(t, viewer)
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StateAsleep, top.State)
	cells := cellsOf(top)
	require.Contains(t, cells, 1, "the T stays while asleep")
	require.NotContains(t, cells, 3, "the other-exits cell is Wake's (D26)")
	require.Contains(t, cells, 9, "the roles stay")

	fighter := users.GetByUserId(fixtureOther)
	startFight(t, fighter)
	top = BuildTop(ctxFor(fighter, room, upright))
	require.Equal(t, StateCombat, top.State)
	require.Len(t, top.Top, 1, "only Attack: the T and other exits give way")
	require.Equal(t, 9, top.Top[0].Cell)
}

func TestBuildTop_APromptAndATalkShowNothingYet(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(probe(RoleAttack, Face{Label: "Attack"}, "attack #761")))
	_, opened := viewer.OpenMenu(menu.Menu{Heading: "Talk with the guard",
		Entries: []menu.Entry{{Id: "rumours", Label: "Rumours"}}, Leave: "Leave"}, menu.Session{})
	require.True(t, opened)
	top := BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, StateDialogue, top.State)
	require.Empty(t, top.Top)
}

// The sideways phone (R19): the same buttons, rows of three, row 5's
// shortcut cells; a reserved cell is never used.
func TestBuildTop_TheSidewaysPhone(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(probe(RoleMore, Face{Label: "More", Opens: true}, "")))
	cells := cellsOf(BuildTop(ctxFor(viewer, room, sideways)))
	for cell, want := range map[int]string{0: "m5", 1: "m1", 2: "m6", 3: "m4", 4: "m2", 5: "m3"} {
		require.Equal(t, want, cells[cell].Id, "cell %d", cell)
	}
	require.Equal(t, KindOtherExits, cells[6].Kind)
	require.Equal(t, RoleId(viewer.UserId, RoleMore), cells[11].Id)
	require.NotContains(t, cells, 14, "Menu is the client's")
	kept := upright
	kept.Reserved = []int{3}
	require.NotContains(t, cellsOf(BuildTop(ctxFor(viewer, room, kept))), 3, "a reserved cell stays empty")
}

// No deck, a hidden deck or a shape the layouts do not know: nothing.
func TestBuildTop_NoKnownDeckSendsNothing(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	for _, d := range []connections.DeckReport{{}, {Reported: true, Rows: 2, Cols: 6}, {Reported: true, Rows: 3, Cols: 4, Touch: true}} {
		require.Empty(t, BuildTop(ctxFor(viewer, room, d)).Top, "%+v", d)
	}
	require.Empty(t, BuildTop(ctxFor(viewer, nil, upright)).Top)
}

// A role keeps its id across builds; its button takes its face.
func TestBuildTop_ARoleShowsItsFaceUnderItsSessionId(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(probe(RoleInteract, Face{Label: "Interact", Opens: true, LongOpens: true}, "")))
	a := cellsOf(BuildTop(ctxFor(viewer, room, upright)))[5]
	b := cellsOf(BuildTop(ctxFor(viewer, room, upright)))[5]
	require.Equal(t, a.Id, b.Id)
	require.Equal(t, RoleId(viewer.UserId, RoleInteract), a.Id)
	require.Equal(t, Button{Id: a.Id, Cell: 5, Label: "Interact", Aria: "Interact", Kind: KindCommand, Home: HomeFixed,
		Long: true, Opens: true, LongOpens: true}, a, "a long level implies the long mark")
}

// Section 6: a shortcut cell's id changes with its content and the
// signature with it; the upright deck has no shortcut cell (A8).
func TestBuildTop_AShortcutsIdFollowsItsContent(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	key := "hint"
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: CellShortcut1, KindName: "hint",
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Hint", Key: key}, true }}))
	first := BuildTop(ctxFor(viewer, room, sideways))
	hint := cellsOf(first)[12]
	require.Equal(t, HomeShortcut, hint.Home)
	require.Equal(t, Signature(first), Signature(BuildTop(ctxFor(viewer, room, sideways))), "nothing changed, nothing to send")
	key = "hint again"
	second := BuildTop(ctxFor(viewer, room, sideways))
	require.NotEqual(t, hint.Id, cellsOf(second)[12].Id, "new content, new id")
	require.NotEqual(t, Signature(first), Signature(second), "the label is the same; the id carries the change (A3)")
	require.Equal(t, entryNone, lookup(viewer.UserId, hint.Id).kind, "the old id is stale")
	BuildTop(ctxFor(viewer, room, upright))
	require.Equal(t, entryNone, lookup(viewer.UserId, cellsOf(second)[12].Id).kind, "no cell upright: the id is dropped")
}

// The signature changes with any field the client draws.
func TestSignature_ChangesWithWhatTheClientDraws(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	dim := false
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleAttack,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Attack", Dim: dim}, true }}))
	before := Signature(BuildTop(ctxFor(viewer, room, upright)))
	dim = true
	require.NotEqual(t, before, Signature(BuildTop(ctxFor(viewer, room, upright))))
	reset := BuildTop(ctxFor(viewer, room, upright))
	sig := Signature(reset)
	reset.Reset = true
	require.Equal(t, sig, Signature(reset), "reset is not content")
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./internal/buttons/ -run 'TestBuildTop|TestSignature' -count=1`
Expected: FAIL to compile, `undefined: BuildTop`, `undefined: Signature`.

- [ ] **Step 3: Write `internal/buttons/top.go`**

```go
package buttons

import (
	"slices"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// tCells are the T's six cells, named by their directions.
var tCells = []string{CellUp, CellNorth, CellDown, CellWest, CellSouth, CellEast}

// BuildTop builds ctx's top level, the Char.Buttons payload (spec sections 5
// and 6), on the client's grid: the T and the other-exits button in the
// states that move, then each role and shortcut cell a provider fills.
// With no provider registered only the movement cells show (decision A1 of
// plan 3a-1). No room, no deck or a grid the layouts do not know gives an
// empty top.
func BuildTop(ctx *Context) Top {
	top := Top{State: ctx.State, Top: []Button{}}
	if ctx.Room == nil || GridOf(ctx.Deck) == GridNone {
		return top
	}
	top.Top = append(top.Top, moveButtons(ctx)...)
	for _, slot := range slices.Concat(Roles, shortcutCells) {
		if b, ok := providerButton(ctx, slot); ok {
			top.Top = append(top.Top, b)
		}
	}
	slices.SortFunc(top.Top, func(a, b Button) int { return a.Cell - b.Cell })
	return top
}

// moveButtons are the T's cells and the other-exits cell (decision A2):
// each T cell carries its fixed id and is dim when no known deck exit goes
// that way (never in the dark, which offers every fixed id); the other-exits
// cell is dim when the room has no other known deck exit. Room.Info stays
// the source of their states and of the other-exits list.
func moveButtons(ctx *Context) []Button {
	known := rooms.KnownExitsAt(ctx.Room, ctx.User.Character, ctx.Sight())
	deck, _ := rooms.ForDeck(known, ctx.User.UserId)
	ways := map[string]bool{}
	others := false
	for _, ke := range deck.Exits {
		if _, t := fixedIds[ke.Name]; t {
			ways[ke.Name] = true
		} else {
			others = true
		}
	}
	out := []Button{}
	for _, dir := range tCells {
		idx, ok := CellIndex(ctx.Deck, dir)
		if !ok || !cellShown(ctx.State, dir) {
			continue
		}
		b := Button{Id: fixedIds[dir], Cell: idx, Label: dir, Aria: `Go ` + dir, Kind: KindMove, Home: HomeFixed}
		if !known.Dark && !ways[dir] {
			b.Dim = true
			b.Aria = `No way ` + dir
		}
		out = append(out, b)
	}
	if idx, ok := CellIndex(ctx.Deck, CellOtherExits); ok && cellShown(ctx.State, CellOtherExits) {
		b := Button{Id: RoleId(ctx.User.UserId, CellOtherExits), Cell: idx, Label: `Other exits`, Aria: `Other exits`,
			Kind: KindOtherExits, Home: HomeFixed}
		if !others {
			b.Dim = true
			b.Aria = `No other exits`
		}
		out = append(out, b)
	}
	return out
}

// providerButton is the button slot's provider shows now, under the slot's
// role id or its content's shortcut id; ok false when the grid has no such
// cell, the state does not show it, no provider fills it or it shows
// nothing. An empty shortcut cell's id is dropped.
func providerButton(ctx *Context, slot string) (Button, bool) {
	uid := ctx.User.UserId
	shortcut := isShortcutCell(slot)
	idx, placed := CellIndex(ctx.Deck, slot)
	p := providerFor(slot)
	var face Face
	ok := placed && p != nil && cellShown(ctx.State, slot)
	if ok {
		face, ok = p.Face(ctx)
	}
	if !ok {
		if shortcut {
			dropShortcut(uid, slot)
		}
		return Button{}, false
	}
	b := Button{Cell: idx, Label: face.Label, Aria: face.Aria, Icon: face.Icon, Kind: KindCommand, Home: HomeFixed,
		Dim: face.Dim, Long: face.Long || face.LongOpens, Opens: face.Opens, LongOpens: face.LongOpens}
	if b.Aria == `` {
		b.Aria = b.Label
	}
	if shortcut {
		b.Home = HomeShortcut
		b.Id = ShortcutId(uid, slot, face.Key)
	} else {
		b.Id = RoleId(uid, slot)
	}
	return b, true
}

// Signature is top's content as one comparable string, reset left out: the
// watcher sends Char.Buttons only when it changes. It keeps the ids, where
// the spec says content without ids (decision A3): at the top an id changes
// only with its content, so dropping them would hide new content that kept
// its label.
func Signature(top Top) string {
	var b strings.Builder
	b.WriteString(top.State)
	flag := func(on bool) {
		if on {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
	}
	for _, btn := range top.Top {
		b.WriteString("\n")
		b.WriteString(btn.Id)
		b.WriteByte('|')
		b.WriteString(strconv.Itoa(btn.Cell))
		for _, s := range []string{btn.Label, btn.Aria, btn.Icon, btn.Kind, btn.Home} {
			b.WriteByte('|')
			b.WriteString(s)
		}
		b.WriteByte('|')
		flag(btn.Dim)
		flag(btn.Long)
		flag(btn.Opens)
		flag(btn.LongOpens)
	}
	return b.String()
}
```

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/buttons/ -count=1`
Expected: `ok`.

- [ ] **Step 5: Sabotage**

In `moveButtons`, change `if !known.Dark && !ways[dir] {` to `if !ways[dir] {`. Run step 4: `TestBuildTop_TheDarkKeepsTheTLive` FAILS. Restore. Then in `layout.go` `CellIndex`, change `if slices.Contains(d.Reserved, idx) {` to `if false {`: `TestBuildTop_TheSidewaysPhone` and `TestCellIndex_PlacesTheNamedCells` FAIL. Restore and re-run: `ok`.

- [ ] **Step 6: Guards and commit**

Run: `go test . ./internal/guards/ -count=1` (expected `ok`), then:

```bash
git add internal/buttons/top.go internal/buttons/top_test.go
git commit -F - <<'EOF'
feat(buttons): BuildTop and Signature, the Char.Buttons top level as data (#779)

The T and the other-exits button in the states that move, each role and
shortcut cell a provider fills, on the upright, wide or sideways grid; with
no provider, the movement skeleton only. Signature is what the watcher
compares.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 7: `internal/buttons`: levels, presses, Back, `stay`, the walk; guards 4 and 5

**Files:**
- Create: `internal/buttons/level.go`, `internal/buttons/walk.go`
- Create: `internal/buttons/level_test.go`, `internal/buttons/sight_guard_test.go`

- [ ] **Step 1: Write the failing tests**

Create `internal/buttons/level_test.go`:

```go
package buttons

import (
	"fmt"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/stretchr/testify/require"
)

func conceal(t *testing.T, c *characters.Character) {
	t.Helper()
	if c.Awareness == nil {
		c.Awareness = awareness.NewMachine()
	}
	r := state.TransitionReason{Trigger: "buttons_test"}
	require.NoError(t, c.Awareness.TransitionToConcealing(awareness.ConcealingData{}, r))
	c.Awareness.ResolveConcealment(true, r)
	require.True(t, c.IsHidden(), "premise: hidden")
}

// lookProbe stands in for Interact (3a-2 builds the real one): its level
// lists "look <ref>" for each thing VisibleHere finds (a shape will do) and,
// for a player or a creature, "talk <ref>", which needs the name (D18).
func lookProbe(stay bool) FuncProvider {
	return FuncProvider{
		SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(ctx *Context, d Descriptor) (LevelFace, bool) {
			lf := LevelFace{Stay: stay}
			for _, th := range ctx.Visible().Things {
				lf.Items = append(lf.Items, Item{Key: "look " + th.Ref, Label: th.Name, Ref: th.Ref,
					Need: messaging.SightShapes, Line: "look " + th.Ref})
				if th.Kind == actions.VisibleCreature || th.Kind == actions.VisiblePlayer {
					lf.Items = append(lf.Items, Item{Key: "talk " + th.Ref, Label: "Talk: " + th.Name, Ref: th.Ref,
						Need: messaging.SightFull, Line: "talk " + th.Ref})
				}
			}
			return lf, true
		},
	}
}

// castProbe offers three levels under Cast's long press, as plan 3e will:
// schools, a school's spells, a spell's targets. With deepOpens the last
// level also offers an item that would open a fourth.
func castProbe(deepOpens bool) FuncProvider {
	return FuncProvider{
		SlotName: RoleCast,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Cast", Long: true, LongOpens: true}, true },
		LineFunc: func(_ *Context, long bool) (string, bool) { return "cast sparks", !long },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			switch len(d.Path) {
			case 0:
				return LevelFace{Items: []Item{{Label: "Elemental", Opens: true, Sub: "elemental"}}}, true
			case 1:
				return LevelFace{Items: []Item{{Label: "Sparks", Opens: true, Sub: "sparks"}}}, true
			case 2:
				out := []Item{{Label: "Gate Guard", Ref: "#761", Need: messaging.SightShapes, Line: "cast sparks #761"}}
				if deepOpens {
					out = append(out, Item{Label: "Deeper", Opens: true, Sub: "deeper"})
				}
				return LevelFace{Items: out}, true
			}
			return LevelFace{}, false
		},
	}
}

// linesOf presses every item of lv (a press changes nothing) and maps each
// line to its button.
func linesOf(t *testing.T, ctx *Context, lv Level) map[string]Button {
	t.Helper()
	out := map[string]Button{}
	for _, b := range lv.Items {
		if res := Press(ctx.Fresh(), b.Id, false); res.OK {
			out[res.Line] = b
		}
	}
	return out
}

func addGuard(t *testing.T, room *rooms.Room, id int) {
	t.Helper()
	m := &mobs.Mob{MobId: 1, InstanceId: id, Zone: "DeckZone"}
	m.Character.Name = "Gate Guard"
	m.Character.RoomId = room.RoomId
	mobs.SetInstanceForTest(id, m)
	t.Cleanup(func() { mobs.SetInstanceForTest(id, nil) })
	room.AddMob(id)
}

// shapeViolations is guard 4 (menu shape) over Walk: no level past three,
// nothing at the third that opens a fourth, Back from the second level on
// and never on the first (P4).
func shapeViolations(ctx *Context) []string {
	var out []string
	Walk(ctx, func(v Visit) {
		if v.Level == nil {
			return
		}
		name := fmt.Sprintf("%s at depth %d: %s", v.Root, v.Depth, v.Button.Label)
		if v.Depth > MaxDepth {
			out = append(out, name+" is past three levels")
		}
		if v.Depth == MaxDepth && v.Button.Opens {
			out = append(out, name+" opens a fourth level")
		}
		if v.Depth >= 2 && v.Level.Back == nil {
			out = append(out, name+" has no Back")
		}
		if v.Depth == 1 && v.Level.Back != nil {
			out = append(out, name+": the first level's Back is the client's")
		}
	})
	return out
}

// Guard 4 and R10: three levels at most; Back from the second level names
// where it goes, and rebuilds its parent with the Back's seq.
func TestLevels_AtMostThreeDeepWithBackFromTheSecond(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(castProbe(false)))
	require.Empty(t, shapeViolations(ctxFor(viewer, room, upright)))

	ctx := ctxFor(viewer, room, upright)
	cast := RoleId(viewer.UserId, RoleCast)
	require.True(t, Open(ctx, cast, 1, false).Reset, "Cast's tap opens nothing")
	l1 := Open(ctx, cast, 1, true)
	require.False(t, l1.Reset)
	require.Nil(t, l1.Level.Back)
	require.Equal(t, cast, l1.Level.Parent)
	require.Equal(t, StateFree, l1.Level.State)
	require.Equal(t, fixtureRoom, l1.Level.Room)
	l2 := Open(ctx, l1.Level.Items[0].Id, 2, false)
	require.NotNil(t, l2.Level.Back)
	require.Equal(t, "Cast", l2.Level.Back.Label)
	require.Equal(t, "Back to Cast", l2.Level.Back.Aria)
	require.Equal(t, KindBack, l2.Level.Back.Kind)
	l3 := Open(ctx, l2.Level.Items[0].Id, 3, false)
	require.Equal(t, "Elemental", l3.Level.Back.Label)
	back := Open(ctx, l3.Level.Back.Id, 4, false)
	require.False(t, back.Reset)
	require.Equal(t, 4, back.Level.Seq)
	require.Equal(t, "Sparks", back.Level.Items[0].Label, "Back rebuilds the parent")
}

// Guard 4 can fail: an item at the third level that would open a fourth is
// reported, and the server refuses to open it.
func TestLevels_ShapeGuardCanFail(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(castProbe(true)))
	require.Contains(t, shapeViolations(ctxFor(viewer, room, upright)), "cast at depth 3: Deeper opens a fourth level")
	ctx := ctxFor(viewer, room, upright)
	l1 := Open(ctx, RoleId(viewer.UserId, RoleCast), 1, true)
	l2 := Open(ctx, l1.Level.Items[0].Id, 2, false)
	l3 := Open(ctx, l2.Level.Items[0].Id, 3, false)
	var deeper string
	for _, b := range l3.Level.Items {
		if b.Label == "Deeper" {
			deeper = b.Id
		}
	}
	require.True(t, Open(ctx, deeper, 4, false).Reset)
}

// Guard 4 and A7: an item keeps its cell when a creature leaves or arrives;
// a newcomer takes a freed cell.
func TestLevels_ItemsKeepTheirCellsWhenACreatureComesOrGoes(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	addGuard(t, room, 762)
	addGuard(t, room, 763)
	t.Cleanup(RegisterForTest(lookProbe(false)))
	interact := RoleId(viewer.UserId, RoleInteract)
	open := func(seq int) map[string]Button {
		ctx := ctxFor(viewer, room, upright)
		res := Open(ctx, interact, seq, false)
		require.False(t, res.Reset)
		return linesOf(t, ctx, res.Level)
	}
	first := open(1)
	require.Contains(t, first, "look #762")
	room.RemoveMob(762)
	second := open(2)
	require.NotContains(t, second, "look #762")
	for line, b := range second {
		require.Equal(t, first[line].Cell, b.Cell, "%s keeps its cell when a guard leaves", line)
	}
	addGuard(t, room, 764)
	third := open(3)
	freed := []int{first["look #762"].Cell, first["talk #762"].Cell}
	require.Contains(t, freed, third["look #764"].Cell, "a newcomer takes a freed cell")
	require.Contains(t, freed, third["talk #764"].Cell)
	for line, b := range second {
		require.Equal(t, b.Cell, third[line].Cell, "%s keeps its cell when a guard arrives", line)
	}
}

// P1: a press in a stay level is answered, once its line has run, by the
// same level rebuilt with the seq and parent it was opened with; one
// refresh per noted press; the other items keep their cells.
func TestLevels_AStayPressRefreshesTheLevelWithItsSeq(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	room.AddItem(items.New(pebbleId), false)
	room.AddItem(items.New(pebbleId), false)
	t.Cleanup(RegisterForTest(lookProbe(true)))
	ctx := ctxFor(viewer, room, upright)
	interact := RoleId(viewer.UserId, RoleInteract)
	lv := Open(ctx, interact, 9, false).Level
	require.True(t, lv.Stay)
	lines := linesOf(t, ctx, lv)
	taken := room.Items[0]
	line := "look " + taken.ShorthandId()
	res := Press(ctx.Fresh(), lines[line].Id, false)
	require.True(t, res.OK)
	require.True(t, res.Stay)
	require.Equal(t, line, res.Line)
	NoteStay(viewer.UserId)
	room.RemoveItem(taken, false) // the line ran

	refreshed, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, refreshed.Reset)
	require.Equal(t, 9, refreshed.Level.Seq)
	require.Equal(t, interact, refreshed.Level.Parent)
	again := linesOf(t, ctx, refreshed.Level)
	require.NotContains(t, again, line)
	require.Len(t, again, len(lines)-1)
	for l, b := range again {
		require.Equal(t, lines[l].Cell, b.Cell, l)
	}
	_, ok = RefreshStay(ctx.Fresh())
	require.False(t, ok, "one refresh per noted press")
}

// Section 6: a level item is checked at press time; a creature that hid
// since the level was built is stale.
func TestLevels_APressChecksItsObjectAtPressTime(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookProbe(false)))
	ctx := ctxFor(viewer, room, upright)
	talk := linesOf(t, ctx, Open(ctx, RoleId(viewer.UserId, RoleInteract), 1, false).Level)["talk #761"]
	require.True(t, Press(ctx.Fresh(), talk.Id, false).OK, "premise")
	conceal(t, &mobs.GetInstance(fixtureGuard).Character)
	require.False(t, Press(ctx.Fresh(), talk.Id, false).OK)
}

// Section 6: a level expires as a whole on another Open, a room change or a
// state change.
func TestLevels_ExpireOnAnotherOpenARoomChangeOrAStateChange(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookProbe(false)))
	t.Cleanup(RegisterForTest(castProbe(false)))
	interact := RoleId(viewer.UserId, RoleInteract)
	ctx := ctxFor(viewer, room, upright)
	look := linesOf(t, ctx, Open(ctx, interact, 1, false).Level)["look #761"]
	Open(ctx, RoleId(viewer.UserId, RoleCast), 2, true)
	require.False(t, Press(ctx.Fresh(), look.Id, false).OK, "another Open")

	look = linesOf(t, ctx, Open(ctx, interact, 3, false).Level)["look #761"]
	elsewhere := ctxFor(viewer, rooms.LoadRoom(fixtureNext), upright)
	require.False(t, Press(elsewhere, look.Id, false).OK, "a room change")

	startFight(t, viewer)
	require.False(t, Press(ctx.Fresh(), look.Id, false).OK, "a state change")
	st, open := OpenLevelState(viewer.UserId)
	require.True(t, open)
	require.Equal(t, StateFree, st, "the level remembers the state it was built in")
	require.True(t, ExpireLevel(viewer.UserId))
	require.False(t, ExpireLevel(viewer.UserId), "nothing left to expire")
}

// P4: Back from a parent that no longer applies answers reset.
func TestLevels_BackFromAParentThatNoLongerAppliesResets(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	school := true
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: RoleCast,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Cast", Opens: true}, true },
		LevelFunc: func(_ *Context, d Descriptor) (LevelFace, bool) {
			if len(d.Path) == 0 {
				return LevelFace{Items: []Item{{Label: "Elemental", Opens: true, Sub: "elemental"}}}, school
			}
			return LevelFace{Items: []Item{{Label: "Sparks", Line: "cast sparks"}}}, true
		},
	}))
	ctx := ctxFor(viewer, room, upright)
	l1 := Open(ctx, RoleId(viewer.UserId, RoleCast), 1, false)
	l2 := Open(ctx, l1.Level.Items[0].Id, 2, false)
	require.NotNil(t, l2.Level.Back)
	school = false
	require.True(t, Open(ctx.Fresh(), l2.Level.Back.Id, 3, false).Reset)
}

// A6: more is set when the list runs past the cells the level owns.
func TestLevels_MoreWhenTheListRunsPastTheDeck(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	n := 12
	t.Cleanup(RegisterForTest(FuncProvider{
		SlotName: RoleMore,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "More", Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) {
			lf := LevelFace{}
			for i := range n {
				lf.Items = append(lf.Items, Item{Key: fmt.Sprint(i), Label: fmt.Sprint(i), Line: "help"})
			}
			return lf, true
		},
	}))
	more := RoleId(viewer.UserId, RoleMore)
	require.False(t, Open(ctxFor(viewer, room, upright), more, 1, false).Level.More, "12 items fill 12 cells")
	n = 13
	require.True(t, Open(ctxFor(viewer, room, upright), more, 2, false).Level.More)
	require.False(t, Open(ctxFor(viewer, room, sideways), more, 3, false).Level.More, "sideways owns 14 cells (Menu is the client's)")
}

// A20 and A22: what Open and Press refuse.
func TestOpenAndPress_RefuseWhatTheyMust(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleAttack,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Attack"}, true },
		LineFunc: func(_ *Context, long bool) (string, bool) {
			if long {
				return "kick #761", true
			}
			return "attack #761", true
		}}))
	t.Cleanup(RegisterForTest(castProbe(false)))
	ctx := ctxFor(viewer, room, upright)
	attack, cast := RoleId(viewer.UserId, RoleAttack), RoleId(viewer.UserId, RoleCast)
	require.True(t, Open(ctx, "b00000000", 1, false).Reset, "an id never issued")
	require.True(t, Open(ctx, attack, 1, false).Reset, "Attack opens nothing")
	require.Equal(t, "attack #761", Press(ctx, attack, false).Line)
	require.Equal(t, "attack #761", Press(ctx, attack, true).Line, "a long press on a button without long is a tap")
	require.Equal(t, "cast sparks", Press(ctx, cast, false).Line)
	require.False(t, Press(ctx, cast, true).OK, "a long press that opens a level is opened, never pressed")
	require.False(t, Press(ctx, "m1", false).OK, "movement ids are Resolve's")
	viewer.StartPrompt("mail", "Keshd")
	inPrompt := ctxFor(viewer, room, upright)
	require.Equal(t, StatePrompt, inPrompt.State)
	require.False(t, Press(inPrompt, attack, false).OK, "the prompt state shows no Attack")
	require.True(t, Open(inPrompt, cast, 2, true).Reset)
}
```

Create `internal/buttons/sight_guard_test.go`:

```go
package buttons

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// sightLines walks the deck and returns every line the levels' items run,
// pressed as the client would press them.
func sightLines(ctx *Context) []string {
	lines := []string{}
	Walk(ctx, func(v Visit) {
		if v.Item == nil || v.Item.Opens {
			return
		}
		if res := v.Press(false); res.OK {
			lines = append(lines, res.Line)
		}
	})
	return lines
}

// Guard 5 (spec section 11): what the player cannot see yields no button.
// "{pebble}" stands for the floor pebble's id form.
func TestSightGuard_WhatCannotBeSeenYieldsNoButton(t *testing.T) {
	for name, tc := range map[string]struct {
		lamp    int
		setup   func(t *testing.T, viewer *users.UserRecord, room *rooms.Room)
		absent  []string
		present []string
	}{
		"a hidden creature": {lamp: 60, setup: func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			conceal(t, &mobs.GetInstance(fixtureGuard).Character)
		}, absent: []string{"look #761", "talk #761"}, present: []string{"look @9763"}},
		"a creature in the dark": {lamp: 0, absent: []string{"look #761", "talk #761", "look @9763"}},
		"a sneaking player": {lamp: 60, setup: func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			conceal(t, users.GetByUserId(fixtureOther).Character)
		}, absent: []string{"look @9763", "talk @9763"}, present: []string{"look #761"}},
		"a shadowing player": {lamp: 60, setup: func(t *testing.T, viewer *users.UserRecord, _ *rooms.Room) {
			other := users.GetByUserId(fixtureOther)
			conceal(t, other.Character)
			other.Character.SetMiscData("shadow-target-user", viewer.UserId)
		}, absent: []string{"look @9763", "talk @9763"}},
		"an unseen item": {lamp: 0, absent: []string{"look {pebble}"}},
		"a merchant in the dark": {lamp: 0, setup: func(t *testing.T, viewer *users.UserRecord, room *rooms.Room) {
			mobs.GetInstance(fixtureGuard).Character.Shop = characters.Shop{{ItemId: pebbleId, Quantity: 1}}
			require.True(t, actions.MerchantHere(room, viewer.UserId), "premise: MerchantHere ignores light")
		}, absent: []string{"look #761", "talk #761"}},
		"an NPC seen as a shape": {lamp: 30, absent: []string{"talk #761"}, present: []string{"look #761"}},
	} {
		t.Run(name, func(t *testing.T) {
			viewer, room := deckFixture(t, tc.lamp)
			t.Cleanup(RegisterForTest(lookProbe(false)))
			if tc.setup != nil {
				tc.setup(t, viewer, room)
			}
			pebble := room.Items[0].ShorthandId()
			lines := sightLines(ctxFor(viewer, room, upright))
			for _, l := range tc.absent {
				require.NotContains(t, lines, strings.ReplaceAll(l, "{pebble}", pebble))
			}
			for _, l := range tc.present {
				require.Contains(t, lines, strings.ReplaceAll(l, "{pebble}", pebble))
			}
		})
	}
}

// Guard 5, exits: an unfound secret exit lights no movement button; found,
// it does.
func TestSightGuard_AHiddenExitLightsNoButton(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	cells := cellsOf(BuildTop(ctxFor(viewer, room, upright)))
	require.True(t, cells[6].Dim, "secret west unfound")
	require.True(t, cells[3].Dim, "secret trapdoor unfound")
	viewer.Character.LearnSecretExit(fixtureRoom, "west")
	viewer.Character.LearnSecretExit(fixtureRoom, "trapdoor")
	cells = cellsOf(BuildTop(ctxFor(viewer, room, upright)))
	require.False(t, cells[6].Dim)
	require.False(t, cells[3].Dim)
}

// Guard 5 can fail: lit, with nothing hidden, the same walk finds every line
// the cases above leave out.
func TestSightGuard_CanFail(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	t.Cleanup(RegisterForTest(lookProbe(false)))
	lines := sightLines(ctxFor(viewer, room, upright))
	for _, l := range []string{"look #761", "talk #761", "look @9763", "talk @9763", "look " + room.Items[0].ShorthandId()} {
		require.Contains(t, lines, l)
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/buttons/ -count=1`
Expected: FAIL to compile, `undefined: Open`, `undefined: Press`, `undefined: Walk`, `undefined: Visit`.

- [ ] **Step 3: Write `internal/buttons/level.go`**

```go
package buttons

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/connections"
)

// OpenResult answers one Char.Button.Open: a Level to send, or Reset when
// the level asked for no longer applies, so the client goes back to the top
// level (P2 to P4).
type OpenResult struct {
	Level Level
	Reset bool
}

func resetResult() OpenResult { return OpenResult{Reset: true} }

// Open answers Char.Button.Open {id, seq, long} for ctx (spec section 6): a
// tap on a button that opens, a long press on one that opens on a long
// press, an item that opens a deeper level, or Back. The level it builds
// replaces the player's open level ("another Open"). An id that is not
// current, a button that does not open that way, a level past MaxDepth or a
// level its provider no longer builds answers Reset.
func Open(ctx *Context, id string, seq int, long bool) OpenResult {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return resetResult()
	}
	e := lookup(ctx.User.UserId, id)
	var d Descriptor
	switch e.kind {
	case entryRole, entryShortcut:
		face, ok := currentFace(ctx, e)
		if !ok || (long && !face.LongOpens) || (!long && !face.Opens) {
			return resetResult()
		}
		d = Descriptor{Slot: e.slot, Long: long, Titles: []string{face.Label}}
	case entryItem:
		if !levelCurrent(ctx, e.level) || !e.item.Opens || !itemSeen(ctx, e.item) {
			return resetResult()
		}
		d = e.level.desc.child(e.item.Sub, e.item.Label)
	case entryBack:
		if !levelCurrent(ctx, e.level) {
			return resetResult()
		}
		d = e.level.desc.parent()
	default:
		return resetResult()
	}
	if d.depth() > MaxDepth {
		return resetResult()
	}
	return buildLevel(ctx, d, seq, id)
}

// currentFace is what the cell e was issued for shows now. ok is false when
// the state does not show the cell (decision A22), no provider fills it, it
// shows nothing, or (a shortcut) it shows other content than e was issued
// for.
func currentFace(ctx *Context, e entry) (Face, bool) {
	if !cellShown(ctx.State, e.slot) {
		return Face{}, false
	}
	p := providerFor(e.slot)
	if p == nil {
		return Face{}, false
	}
	face, ok := p.Face(ctx)
	if !ok || (e.kind == entryShortcut && face.Key != e.key) {
		return Face{}, false
	}
	return face, true
}

// levelCurrent reports whether lv is still the player's open level and ctx
// is in the room and state it was built in.
func levelCurrent(ctx *Context, lv *openLevel) bool {
	mu.Lock()
	h := heldBy[ctx.User.UserId]
	same := h != nil && h.level == lv
	mu.Unlock()
	return same && lv.roomId == ctx.Room.RoomId && lv.state == ctx.State
}

// itemSeen is the press-time object check (section 6): the item's object is
// still here and seen at the sight its action needs.
func itemSeen(ctx *Context, it Item) bool {
	return it.Ref == `` || ctx.Visible().Sees(it.Ref, it.Need)
}

// buildLevel asks d's provider for the level and issues its ids, replacing
// the player's open level. Items keep the cells they had in this level
// before (decision A7).
func buildLevel(ctx *Context, d Descriptor, seq int, parent string) OpenResult {
	p := providerFor(d.Slot)
	if p == nil {
		return resetResult()
	}
	lf, ok := p.Level(ctx, d)
	if !ok {
		return resetResult()
	}
	out := Level{Seq: seq, Parent: parent, Items: []Button{}, Stay: lf.Stay, State: ctx.State, Room: ctx.Room.RoomId}
	mu.Lock()
	defer mu.Unlock()
	h := heldFor(ctx.User.UserId)
	lv := &openLevel{roomId: ctx.Room.RoomId, state: ctx.State, desc: d, seq: seq, parent: parent, stay: lf.Stay, items: map[string]Item{}}
	h.level = lv
	if d.depth() >= 2 {
		lv.backId = newButtonId(h)
		title := d.Titles[len(d.Titles)-2]
		out.Back = &Button{Id: lv.backId, Label: title, Aria: `Back to ` + title, Kind: KindBack, Home: HomeFixed}
	}
	cells := assignCells(h.cellMemo[d.key()], lf.Items)
	memo := map[string]int{}
	last := -1
	for i, it := range lf.Items {
		id := newButtonId(h)
		lv.items[id] = it
		memo[itemKey(it)] = cells[i]
		last = max(last, cells[i])
		b := Button{Id: id, Cell: cells[i], Label: it.Label, Aria: it.Aria, Icon: it.Icon, Kind: KindCommand,
			Home: it.Home, Dim: it.Dim, Opens: it.Opens}
		if b.Aria == `` {
			b.Aria = b.Label
		}
		if b.Home == `` {
			b.Home = HomeFixed
		}
		out.Items = append(out.Items, b)
	}
	h.cellMemo[d.key()] = memo
	slices.SortFunc(out.Items, func(a, b Button) int { return a.Cell - b.Cell })
	out.More = last+1 > ownedCells(ctx.Deck, out.Back != nil)
	return OpenResult{Level: out}
}

// assignCells gives each item its cell, its place in the level's list: an
// item this level showed before keeps its cell, and the others take the
// lowest free cells in the provider's order, so one creature arriving or
// leaving moves no other item (guard 4).
func assignCells(memo map[string]int, items []Item) []int {
	cells := make([]int, len(items))
	used := map[int]bool{}
	for i, it := range items {
		cells[i] = -1
		if c, ok := memo[itemKey(it)]; ok && !used[c] {
			cells[i] = c
			used[c] = true
		}
	}
	next := 0
	for i := range items {
		if cells[i] >= 0 {
			continue
		}
		for used[next] {
			next++
		}
		cells[i] = next
		used[next] = true
	}
	return cells
}

func itemKey(it Item) string {
	if it.Key != `` {
		return it.Key
	}
	if it.Ref != `` {
		return it.Ref
	}
	return it.Label
}

// ownedCells is how many cells a level owns on d: every cell but the
// reserved ones and Back's.
func ownedCells(d connections.DeckReport, hasBack bool) int {
	n := d.Rows*d.Cols - len(d.Reserved)
	if hasBack {
		n--
	}
	return max(n, 1)
}

// PressResult is a press resolved: the line to queue, whether the id was
// current, and whether its level stays open (P1).
type PressResult struct {
	Line string
	OK   bool
	Stay bool
}

// Press resolves Char.Button.Press {id, long} for a role, shortcut or level
// item (movement ids are Resolve's). A role or shortcut resolves its line at
// press time through its provider; a shortcut whose content changed is stale
// (BAR round 4 C1); a level item is checked against its level (still the
// open one, same room and state) and its object (here, seen at its Need). A
// long press on a button without the long mark is a tap; a press on a button
// that opens a level is stale (decision A20). A menu id is stale until plan
// 3f wires it (A9).
func Press(ctx *Context, id string, long bool) PressResult {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return PressResult{}
	}
	e := lookup(ctx.User.UserId, id)
	switch e.kind {
	case entryRole, entryShortcut:
		face, ok := currentFace(ctx, e)
		if !ok {
			return PressResult{}
		}
		if long && !face.Long && !face.LongOpens {
			long = false
		}
		if (!long && face.Opens) || (long && face.LongOpens) {
			return PressResult{}
		}
		line, ok := providerFor(e.slot).Line(ctx, long)
		if !ok || line == `` {
			return PressResult{}
		}
		return PressResult{Line: line, OK: true}
	case entryItem:
		if !levelCurrent(ctx, e.level) || e.item.Opens || e.item.Line == `` || !itemSeen(ctx, e.item) {
			return PressResult{}
		}
		return PressResult{Line: e.item.Line, OK: true, Stay: e.level.stay}
	}
	return PressResult{}
}

// ExpireLevel drops userId's open level (a room change, a state change, a
// new deck) and the cells its levels kept, and reports whether one was open,
// so the caller can send Char.Buttons {reset: true} (P2).
func ExpireLevel(userId int) bool {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil {
		return false
	}
	open := h.level != nil
	h.level = nil
	h.stays = 0
	clear(h.cellMemo)
	return open
}

// OpenLevelState is the state userId's open level was built in, and whether
// one is open; the watcher expires a level whose state has gone.
func OpenLevelState(userId int) (string, bool) {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || h.level == nil {
		return ``, false
	}
	return h.level.state, true
}

// NoteStay records that a press in the open stay level was queued (P1).
func NoteStay(userId int) {
	mu.Lock()
	defer mu.Unlock()
	if h := heldBy[userId]; h != nil && h.level != nil && h.level.stay {
		h.stays++
	}
}

// RefreshStay rebuilds the open stay level once one of its noted presses has
// run (events.ButtonLineDone), with the seq and parent it was opened with
// (P1). ok is false when no noted press is waiting. A level whose room or
// state has gone is expired and answers Reset.
func RefreshStay(ctx *Context) (OpenResult, bool) {
	uid := ctx.User.UserId
	mu.Lock()
	h := heldBy[uid]
	if h == nil || h.level == nil || h.stays == 0 {
		if h != nil {
			h.stays = 0
		}
		mu.Unlock()
		return OpenResult{}, false
	}
	h.stays--
	lv := h.level
	mu.Unlock()
	if lv.roomId != ctx.Room.RoomId || lv.state != ctx.State {
		ExpireLevel(uid)
		return resetResult(), true
	}
	return buildLevel(ctx, lv.desc, lv.seq, lv.parent), true
}
```

- [ ] **Step 4: Write `internal/buttons/walk.go`**

```go
package buttons

// RootT names the movement cells' one tree for the guards: the six T
// buttons and the other-exits button are the one home of go.
const RootT = `T`

// Visit is one button Walk found.
type Visit struct {
	Root     string // the top-level slot it hangs from; RootT for movement
	RootHome string // that top-level button's home
	Depth    int    // 0 for a top-level button, else its level's depth
	Button   Button
	Level    *Level // the level it sits in; nil at the top
	Item     *Item  // the level item behind it; nil at the top
	// Press presses it against the world as it is now (a fresh context).
	// Valid only during the visit.
	Press func(long bool) PressResult
}

// Walk visits every button ctx's deck offers: each top-level button, then,
// through the levels its tap and its long press open, every item to
// MaxDepth (an item at MaxDepth that would open a fourth level is visited
// and not followed). It is for the guards: it replaces the player's open
// level as it goes and leaves none open.
func Walk(ctx *Context, visit func(Visit)) {
	uid := ctx.User.UserId
	for _, b := range BuildTop(ctx).Top {
		root, home := RootT, HomeFixed
		if b.Kind == KindCommand {
			root, home = lookup(uid, b.Id).slot, b.Home
		}
		id := b.Id
		visit(Visit{Root: root, RootHome: home, Button: b,
			Press: func(long bool) PressResult { return pressTop(ctx.Fresh(), id, long) }})
		if b.Kind != KindCommand {
			continue
		}
		if b.Opens {
			walkLevel(ctx, Descriptor{Slot: root, Titles: []string{b.Label}}, root, home, id, visit)
		}
		if b.LongOpens {
			walkLevel(ctx, Descriptor{Slot: root, Long: true, Titles: []string{b.Label}}, root, home, id, visit)
		}
	}
	ExpireLevel(uid)
}

// walkLevel visits the level d names: its pressable items first, while it is
// the open level, then the levels its opening items lead to.
func walkLevel(ctx *Context, d Descriptor, root, home, parent string, visit func(Visit)) {
	res := buildLevel(ctx, d, 0, parent)
	if res.Reset {
		return
	}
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

// pressTop presses a top-level button: a movement id as Room.Info's buttons
// do (Resolve), anything else through Press.
func pressTop(ctx *Context, id string, long bool) PressResult {
	if line, ok := Resolve(ctx.User.UserId, ctx.Room.RoomId, id); ok {
		return PressResult{Line: line, OK: true}
	}
	return Press(ctx, id, long)
}
```

- [ ] **Step 5: Run the tests**

Run: `go test ./internal/buttons/ -count=1`
Expected: `ok`. If the "a merchant in the dark" premise fails, read `mobs.Mob.HasShop` and `OffShift` (`internal/rooms/rooms.go:1953`) and give the fixture guard what they ask for; do not drop the case.

- [ ] **Step 6: Sabotage**

In `itemSeen`, change `return it.Ref == `` || ctx.Visible().Sees(it.Ref, it.Need)` to `return true`. Run step 5: `TestLevels_APressChecksItsObjectAtPressTime` and the sight guard's "an NPC seen as a shape" FAIL. Restore. Then in `Open`, change `if d.depth() > MaxDepth {` to `if false {`: `TestLevels_ShapeGuardCanFail` FAILS. Restore. Then in `assignCells`, delete the first loop's `if c, ok := memo[itemKey(it)]; ok && !used[c] {` block body (leave `cells[i] = -1`): `TestLevels_ItemsKeepTheirCellsWhenACreatureComesOrGoes` FAILS. Restore and re-run: `ok`.

- [ ] **Step 7: Guards and commit**

Run: `go test . ./internal/guards/ -count=1` (expected `ok`), then:

```bash
git add internal/buttons/level.go internal/buttons/walk.go internal/buttons/level_test.go internal/buttons/sight_guard_test.go
git commit -F - <<'EOF'
feat(buttons): levels, presses, Back, stay and the walk; guards 4 and 5 (#779)

Open builds a level from a provider and issues ids bound to their objects
and the room; Press checks role, shortcut content and level items at press
time; Back rebuilds the parent or answers reset (P4); items keep their cells;
a stay level refreshes with its seq (P1); a level expires on a room or state
change or another Open. Walk visits every button for the guards.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 8: `events.ButtonLineDone` from `processInput` (P1 wiring)

**Files:**
- Create: `internal/events/buttons.go`
- Modify: `world.go` (after the typed-line defer, lines 1068-1070)
- Create: `world_button_line_done_test.go`

- [ ] **Step 1: Write the failing test**

Create `world_button_line_done_test.go`:

```go
package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Touch arc spec 3, P1 (decision A11 of plan 3a-1): processInput needs a
// running world, so its wiring is held by its source. A line a touch button
// sent queues events.ButtonLineDone once it has run, so a level that stays
// open is rebuilt from what the command left. It is deferred before any
// return (a press dropped under a prompt still answers) and after the done
// marker's defer.
func TestProcessInput_QueuesButtonLineDoneAfterAPress(t *testing.T) {
	src, err := os.ReadFile("world.go")
	require.NoError(t, err)
	s := string(src)
	press := regexp.MustCompile(`if flags\.Has\(events\.CmdButton\) \{\s+(//[^\n]*\n\s*)*defer events\.AddToQueue\(events\.ButtonLineDone\{UserId: userId\}\)\s+\}`)
	loc := press.FindStringIndex(s)
	require.NotNil(t, loc, "processInput defers ButtonLineDone for a press")
	done := strings.Index(s, "defer queueInputDone(userId, seq)")
	require.Greater(t, done, 0)
	require.Greater(t, loc[0], done, "after the done marker's defer")
	pager := strings.Index(s, "user.RoutePagerInput(inputText)")
	require.Less(t, loc[0], pager, "before the first return")
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test . -run TestProcessInput_QueuesButtonLineDoneAfterAPress -count=1`
Expected: FAIL, "processInput defers ButtonLineDone for a press".

- [ ] **Step 3: Write `internal/events/buttons.go`**

```go
package events

// ButtonLineDone is queued once a line a touch button sent has been handled
// (world.processInput, events.CmdButton), whatever came of it: a press in a
// level that stays open is answered by that level rebuilt from what the
// command left (touch arc spec 3, P1). modules/gmcp listens.
type ButtonLineDone struct {
	UserId int
}

// Type names the event for the listener registry.
func (b ButtonLineDone) Type() string { return `ButtonLineDone` }
```

- [ ] **Step 4: Defer it in `processInput`**

Edit `world.go`, old:

```go
	if typed {
		defer queueInputDone(userId, seq)
	}
```

New:

```go
	if typed {
		defer queueInputDone(userId, seq)
	}

	// A touch press (#779, P1): once its line has been handled, a level that
	// stays open is rebuilt from what the command left (modules/gmcp).
	if flags.Has(events.CmdButton) {
		defer events.AddToQueue(events.ButtonLineDone{UserId: userId})
	}
```

- [ ] **Step 5: Run the tests**

Run: `go test . -run 'TestProcessInput' -count=1`
Expected: `ok` (`TestProcessInput_DefersTheDoneMarker` still matches its regexp: the new block follows it).

- [ ] **Step 6: Sabotage**

Move the new `if flags.Has(events.CmdButton) {` block (three lines and its comment) to just after `events.OpenReply(userId)` and its closing `}`. Run step 5: `TestProcessInput_QueuesButtonLineDoneAfterAPress` FAILS ("before the first return"). Move it back and re-run: `ok`.

- [ ] **Step 7: Guards and commit**

Run: `go test . ./internal/guards/ ./internal/events/ -count=1` (expected `ok`; `TestInputDonePriority_NothingElseQueuesAtOrAbove` passes, since `ButtonLineDone` is queued at the default priority), then:

```bash
git add internal/events/buttons.go world.go world_button_line_done_test.go
git commit -F - <<'EOF'
feat(world): ButtonLineDone after a touch press has run (#779 P1)

processInput defers events.ButtonLineDone for a CmdButton line, so a level
that stays open is rebuilt from what the command left.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 9: `modules/gmcp`: the `Char.Buttons` watcher, resets and the deck change

**Files:**
- Create: `modules/gmcp/gmcp.Buttons.go`
- Create: `modules/gmcp/gmcp.Buttons_test.go`
- Modify: `modules/gmcp/gmcp.ClientDisplay.go` (the deck store in `clientDisplayHandler`)

- [ ] **Step 1: Write the failing test**

Create `modules/gmcp/gmcp.Buttons_test.go`:

```go
package gmcp

import (
	"encoding/json"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

var testDeck = connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{}, Touch: true}

// deckViewer is exitsFixture with the viewer on a web client connection that
// reported an upright deck, and no record of Char.Buttons sent to them.
func deckViewer(t *testing.T, lamp int) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	viewer, room := exitsFixture(t, lamp)
	connId := viewer.ConnectionId()
	connections.RegisterTestWebsocketConnection(connId)
	t.Cleanup(func() { connections.UnregisterTestConnection(connId) })
	connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.Deck = testDeck })
	web := GMCPSettings{GMCPAccepted: true, HelloReceived: true}
	web.Client.Name = `WebClient`
	gmcpModule.cache.Add(connId, web)
	t.Cleanup(func() { gmcpModule.cache.Remove(connId) })
	forgetSentButtons(viewer.UserId)
	t.Cleanup(func() { forgetSentButtons(viewer.UserId) })
	drainButtonEvents()
	t.Cleanup(drainButtonEvents)
	return viewer, room
}

func drainButtonEvents() {
	for _, kind := range []string{`GMCPOut`, `GMCPButtonsUpdate`, `GMCPRoomUpdate`, `Message`, `Input`} {
		events.DrainQueuedByTypeForTest(kind)
	}
	events.DrainQueuedRoomExitsChangedForTest(0)
}

// drainFrames drains every queued GMCPOut and returns userId's payloads by
// module.
func drainFrames(userId int) map[string][]any {
	out := map[string][]any{}
	for _, e := range events.DrainQueuedByTypeForTest(`GMCPOut`) {
		if o, ok := e.(GMCPOut); ok && o.UserId == userId {
			out[o.Module] = append(out[o.Module], o.Payload)
		}
	}
	return out
}

// runQueuedButtonUpdates runs the queued GMCPButtonsUpdate events, as the
// queue would, and counts them.
func runQueuedButtonUpdates() int {
	n := 0
	for _, e := range events.DrainQueuedByTypeForTest(`GMCPButtonsUpdate`) {
		buttonsUpdateHandler(e)
		n++
	}
	return n
}

func watchRounds(n int) {
	for r := 1; r <= n; r++ {
		buttonsWatchHandler(events.NewRound{RoundNumber: uint64(r)})
	}
}

func startDeckFight(t *testing.T, u *users.UserRecord) {
	t.Helper()
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 721}}, state.TransitionReason{}))
}

// interactOpens is a test Interact: its level lists "look <ref>" for each
// thing the viewer can see.
func interactOpens(stay bool) buttons.FuncProvider {
	return buttons.FuncProvider{SlotName: buttons.RoleInteract,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(ctx *buttons.Context, _ buttons.Descriptor) (buttons.LevelFace, bool) {
			lf := buttons.LevelFace{Stay: stay}
			for _, th := range ctx.Visible().Things {
				lf.Items = append(lf.Items, buttons.Item{Label: th.Name, Ref: th.Ref, Need: messaging.SightShapes, Line: "look " + th.Ref})
			}
			return lf, true
		}}
}

// Section 6 and guard 9: the watcher sends Char.Buttons once, then only when
// it changes; idle rounds send nothing.
func TestButtonsWatch_SendsOnceThenOnlyOnChange(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	watchRounds(1)
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1, "never sent is due")
	top := tops[0].(buttons.Top)
	require.Equal(t, buttons.StateFree, top.State)
	require.False(t, top.Reset)
	require.NotEmpty(t, top.Top, "the movement cells (decision A1)")
	watchRounds(10)
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`], "no Char.Buttons across idle rounds")
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	watchRounds(1)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1, "Interact appearing is a change")
}

// Section 6: only a web client connection that reported a showing deck of a
// known shape gets Char.Buttons; telnet, Mudlet and the AI port never do.
func TestButtonsWatch_OnlyDeckConnections(t *testing.T) {
	for name, change := range map[string]func(connId uint64){
		"a telnet GMCP client": func(connId uint64) {
			gmcpModule.cache.Add(connId, GMCPSettings{GMCPAccepted: true, HelloReceived: true})
		},
		"no deck reported": func(connId uint64) {
			connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.Deck = connections.DeckReport{} })
		},
		"the deck hidden": func(connId uint64) {
			connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.Deck.Touch = false })
		},
		"a shape with no layout": func(connId uint64) {
			connections.UpdateClientSettings(connId, func(cs *connections.ClientSettings) { cs.Deck.Rows = 3 })
		},
	} {
		t.Run(name, func(t *testing.T) {
			viewer, _ := deckViewer(t, 60)
			change(viewer.ConnectionId())
			watchRounds(2)
			require.Empty(t, drainFrames(viewer.UserId)[`Char.Buttons`])
		})
	}
}

// P2: a state change expires the open level and the top goes out with
// reset.
func TestButtonsWatch_AStateChangeExpiresTheLevelAndResets(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	watchRounds(1)
	drainFrames(viewer.UserId)
	res := buttons.Open(buttons.NewContext(viewer, room), buttons.RoleId(viewer.UserId, buttons.RoleInteract), 3, false)
	require.False(t, res.Reset, "premise: a level is open")
	startDeckFight(t, viewer)
	watchRounds(1)
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)
	require.Equal(t, buttons.StateCombat, tops[0].(buttons.Top).State)
	_, open := buttons.OpenLevelState(viewer.UserId)
	require.False(t, open)
}

// P2: a room change (a move, follow, flee, summon, respawn) expires an open
// level and sends reset; with no level open it sends nothing; a creature's
// move is not the player's.
func TestButtonsRoomChange_ResetsAnOpenLevel(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	buttons.Open(buttons.NewContext(viewer, room), buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	buttonsRoomChangeHandler(events.RoomChange{UserId: viewer.UserId, FromRoomId: 9720, ToRoomId: 9721})
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	require.True(t, tops[0].(buttons.Top).Reset)
	buttonsRoomChangeHandler(events.RoomChange{UserId: viewer.UserId, FromRoomId: 9721, ToRoomId: 9720})
	require.Equal(t, 0, runQueuedButtonUpdates(), "no level open")
	buttonsRoomChangeHandler(events.RoomChange{MobInstanceId: 721, FromRoomId: 9720, ToRoomId: 9721})
	require.Equal(t, 0, runQueuedButtonUpdates())
}

// P7 and D40: a new deck (a rotation, a reconnect) drops the open level and
// sends the top again, with reset, for the new grid; the same deck again
// does nothing.
func TestButtonsDeckChange_ResetsForTheNewGrid(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	watchRounds(1)
	drainFrames(viewer.UserId)
	buttons.Open(buttons.NewContext(viewer, room), buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	report := GMCPClientDisplay{ConnectionId: viewer.ConnectionId(),
		Payload: []byte(`{"deck":{"rows":5,"cols":3,"reserved":[14],"touch":true}}`)}
	clientDisplayHandler(report)
	require.Equal(t, 1, runQueuedButtonUpdates())
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	top := tops[0].(buttons.Top)
	require.True(t, top.Reset)
	west := false
	for _, b := range top.Top {
		if b.Id == "m4" {
			west = b.Cell == 3
		}
	}
	require.True(t, west, "west sits in the sideways T's cell 3")
	_, open := buttons.OpenLevelState(viewer.UserId)
	require.False(t, open)
	clientDisplayHandler(report)
	require.Equal(t, 0, runQueuedButtonUpdates(), "the same deck again changes nothing")
}

// A player who leaves is forgotten: the next login is sent the top again.
func TestButtonsDespawn_ForgetsWhatWasSent(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	watchRounds(1)
	drainFrames(viewer.UserId)
	buttonsDespawnHandler(events.PlayerDespawn{UserId: viewer.UserId, RoomId: 9720})
	watchRounds(1)
	require.Len(t, drainFrames(viewer.UserId)[`Char.Buttons`], 1)
}

// The web client reads these field names (section 6).
func TestWireFreeze_ButtonsFieldNames(t *testing.T) {
	keysOf := func(v any) map[string]any {
		b, err := json.Marshal(v)
		require.NoError(t, err)
		m := map[string]any{}
		require.NoError(t, json.Unmarshal(b, &m))
		return m
	}
	for _, k := range []string{"state", "top", "reset"} {
		require.Contains(t, keysOf(buttons.Top{}), k)
	}
	for _, k := range []string{"id", "cell", "label", "aria", "icon", "kind", "home", "dim", "long", "opens", "longOpens"} {
		require.Contains(t, keysOf(buttons.Button{}), k)
	}
	for _, k := range []string{"seq", "parent", "back", "items", "more", "stay", "state", "room"} {
		require.Contains(t, keysOf(buttons.Level{}), k)
	}
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./modules/gmcp/ -run 'TestButtons|TestWireFreeze_Buttons' -count=1`
Expected: FAIL to compile, `undefined: forgetSentButtons`, `undefined: buttonsWatchHandler`.

- [ ] **Step 3: Write `modules/gmcp/gmcp.Buttons.go`**

```go
package gmcp

import (
	"strconv"
	"sync"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// Char.Buttons and Char.Button.Level (#779, touch arc spec 3, section 6).
//
// Only a deck connection gets them: a web client that reported, in
// Client.Display, a showing deck of a shape the layouts know
// (buttons.GridOf). Telnet, Mudlet and the AI port get nothing new.
//
// Char.Buttons is the top level. As Room.Info's exits are
// (gmcp.RoomExitsWatch.go), it is checked once a round: the module builds it
// (buttons.BuildTop) and sends it only when its signature differs from the
// last one sent to that player, so idle rounds send nothing (guard 9). It is
// also sent at once, with reset, when an open level expires: a state change
// (seen by the round check), a room change, a new deck (P2, P7, D40), and a
// stale press (gmcp.ButtonPress.go). Char.Button.Level answers an Open
// (openButton) and, for a level that stays open, each press once its line
// has run (events.ButtonLineDone, P1).

func init() {
	events.RegisterListener(events.NewRound{}, buttonsWatchHandler)
	events.RegisterListener(GMCPButtonsUpdate{}, buttonsUpdateHandler)
	events.RegisterListener(events.RoomChange{}, buttonsRoomChangeHandler)
	events.RegisterListener(events.PlayerDespawn{}, buttonsDespawnHandler)
	events.RegisterListener(events.ButtonLineDone{}, buttonLineDoneHandler)
}

// GMCPButtonsUpdate asks for a player's Char.Buttons now; Reset sends it
// whether or not it changed, with reset set.
type GMCPButtonsUpdate struct {
	UserId int
	Reset  bool
}

func (g GMCPButtonsUpdate) Type() string { return `GMCPButtonsUpdate` }

// UniqueID merges the updates queued for one player; a reset keys apart, so
// a plain update queued first cannot swallow it.
func (g GMCPButtonsUpdate) UniqueID() string {
	if g.Reset {
		return `GMCPButtonsUpdate-reset-` + strconv.Itoa(g.UserId)
	}
	return `GMCPButtonsUpdate-` + strconv.Itoa(g.UserId)
}

var (
	// lastSentButtons is the buttons.Signature of the Char.Buttons last sent
	// to each player, by user id. Guarded by lastSentButtonsMu.
	lastSentButtons   = map[int]string{}
	lastSentButtonsMu sync.Mutex
)

// forgetSentButtons drops a player's record, so the next check sends.
func forgetSentButtons(userId int) {
	lastSentButtonsMu.Lock()
	delete(lastSentButtons, userId)
	lastSentButtonsMu.Unlock()
}

// deckConnection reports whether connectionId is a web client whose deck
// shows in a shape the layouts know.
func deckConnection(connectionId uint64) bool {
	return isGMCPEnabled(connectionId) && isWebClientConnection(connectionId) &&
		buttons.GridOf(connections.GetClientSettings(connectionId).Deck) != buttons.GridNone
}

// sendButtons builds u's top level and queues Char.Buttons when it differs
// from the last one sent, or always with reset set. It reports whether it
// queued one.
func sendButtons(u *users.UserRecord, reset bool) bool {
	if u == nil || u.Character == nil || !deckConnection(u.ConnectionId()) {
		return false
	}
	room := rooms.LoadRoom(u.Character.RoomId)
	if room == nil {
		return false
	}
	top := buttons.BuildTop(buttons.NewContext(u, room))
	sig := buttons.Signature(top)
	lastSentButtonsMu.Lock()
	last, sent := lastSentButtons[u.UserId]
	if !reset && sent && last == sig {
		lastSentButtonsMu.Unlock()
		return false
	}
	lastSentButtons[u.UserId] = sig
	lastSentButtonsMu.Unlock()
	top.Reset = reset
	events.AddToQueue(GMCPOut{UserId: u.UserId, Module: `Char.Buttons`, Payload: top})
	return true
}

// sendLevel queues a Char.Button.Level, or Char.Buttons with reset when the
// level asked for no longer applies (P3, P4).
func sendLevel(u *users.UserRecord, res buttons.OpenResult) {
	if res.Reset {
		sendButtons(u, true)
		return
	}
	events.AddToQueue(GMCPOut{UserId: u.UserId, Module: `Char.Button.Level`, Payload: res.Level})
}

// buttonsWatchHandler runs each round: for each deck connection, a level
// whose state has gone is expired and the top sent with reset (P2);
// otherwise the top is sent if it changed.
func buttonsWatchHandler(e events.Event) events.ListenerReturn {
	if _, ok := e.(events.NewRound); !ok {
		return events.Continue
	}
	for _, u := range users.GetAllActiveUsers() {
		if u.UserId == 0 || u.Character == nil || !deckConnection(u.ConnectionId()) {
			continue
		}
		if st, open := buttons.OpenLevelState(u.UserId); open && st != buttons.StateOf(u) {
			buttons.ExpireLevel(u.UserId)
			sendButtons(u, true)
			continue
		}
		sendButtons(u, false)
	}
	return events.Continue
}

// buttonsUpdateHandler sends a queued update.
func buttonsUpdateHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(GMCPButtonsUpdate)
	if !ok {
		return events.Cancel
	}
	sendButtons(users.GetByUserId(evt.UserId), evt.Reset)
	return events.Continue
}

// buttonsRoomChangeHandler expires a player's open level when they change
// rooms by any road (a move, follow, flee, summon, respawn) and asks for the
// top with reset (P2).
func buttonsRoomChangeHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.RoomChange)
	if !ok || evt.UserId < 1 || evt.MobInstanceId > 0 {
		return events.Continue
	}
	if buttons.ExpireLevel(evt.UserId) {
		events.AddToQueue(GMCPButtonsUpdate{UserId: evt.UserId, Reset: true})
	}
	return events.Continue
}

// buttonsDespawnHandler forgets the last Char.Buttons sent to a player who
// left (the Room module's despawn handler forgets their ids).
func buttonsDespawnHandler(e events.Event) events.ListenerReturn {
	if evt, ok := e.(events.PlayerDespawn); ok && evt.UserId > 0 {
		forgetSentButtons(evt.UserId)
	}
	return events.Continue
}

// buttonsDeckChanged answers a new deck report (a rotation, a reconnect,
// the controls turned on or off): the open level goes and the top is sent
// again, with reset, for the new grid (P7, D40).
func buttonsDeckChanged(connectionId uint64) {
	uid := userIdForConnection(connectionId)
	if uid <= 0 {
		return
	}
	buttons.ExpireLevel(uid)
	forgetSentButtons(uid)
	events.AddToQueue(GMCPButtonsUpdate{UserId: uid, Reset: true})
}

// buttonLineDoneHandler rebuilds a stay level once one of its presses has
// run (P1).
func buttonLineDoneHandler(e events.Event) events.ListenerReturn {
	evt, ok := e.(events.ButtonLineDone)
	if !ok {
		return events.Cancel
	}
	u := users.GetByUserId(evt.UserId)
	if u == nil || u.Character == nil || !deckConnection(u.ConnectionId()) {
		return events.Continue
	}
	room := rooms.LoadRoom(u.Character.RoomId)
	if room == nil {
		return events.Continue
	}
	if res, ok := buttons.RefreshStay(buttons.NewContext(u, room)); ok {
		sendLevel(u, res)
	}
	return events.Continue
}
```

- [ ] **Step 4: React to a new deck in `clientDisplayHandler`**

Edit `modules/gmcp/gmcp.ClientDisplay.go`, old:

```go
	if hasDeck {
		users.StoreReportedDeck(evt.ConnectionId, deck)
	}
```

New:

```go
	if hasDeck && users.StoreReportedDeck(evt.ConnectionId, deck) {
		buttonsDeckChanged(evt.ConnectionId)
	}
```

- [ ] **Step 5: Run the tests**

Run: `go test ./modules/gmcp/ -count=1`
Expected: `ok`.

- [ ] **Step 6: Sabotage**

In `sendButtons`, change `if !reset && sent && last == sig {` to `if !reset && sent && false {`. Run `go test ./modules/gmcp/ -run TestButtonsWatch_SendsOnceThenOnlyOnChange -count=1`: FAILS ("no Char.Buttons across idle rounds"). Restore. Then in `deckConnection`, drop `isWebClientConnection(connectionId) &&`: `TestButtonsWatch_OnlyDeckConnections/a_telnet_GMCP_client` FAILS. Restore and re-run step 5: `ok`.

- [ ] **Step 7: Guards and commit**

Run: `go test . ./internal/guards/ -count=1` (expected `ok`), then:

```bash
git add modules/gmcp/gmcp.Buttons.go modules/gmcp/gmcp.Buttons_test.go modules/gmcp/gmcp.ClientDisplay.go
git commit -F - <<'EOF'
feat(gmcp): Char.Buttons, sent on change to deck connections, reset on expiry (#779)

A once-a-round check sends the top level only when its signature changes
and only to web clients that reported a known deck. A state change, a room
change or a new deck expires the open level and sends the top with reset
(P2, P7). A stay level is rebuilt on ButtonLineDone (P1).

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 10: `modules/gmcp`: `Char.Button.Open`, every press kind, the `stay` refresh

**Files:**
- Modify: `modules/gmcp/gmcp.ButtonPress.go` (whole file rewritten below)
- Modify: `modules/gmcp/gmcp.CharOp.go` (the `Char.Button.Press` case, lines 162-185)
- Modify: `modules/gmcp/gmcp.go` (the MainWorker list, lines 409-411)
- Create: `modules/gmcp/gmcp.ButtonOpen_test.go`

- [ ] **Step 1: Write the failing test**

Create `modules/gmcp/gmcp.ButtonOpen_test.go`:

```go
package gmcp

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

func attackProbe() buttons.FuncProvider {
	return buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Attack", Long: true}, true },
		LineFunc: func(_ *buttons.Context, long bool) (string, bool) {
			if long {
				return "kick #721", true
			}
			return "attack #721", true
		}}
}

// Section 6: an Open is answered by a Char.Button.Level echoing its seq,
// carrying the state and room (P2).
func TestOpenButton_SendsALevelEchoingItsSeq(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	interact := buttons.RoleId(viewer.UserId, buttons.RoleInteract)
	openButton(viewer, interact, 42, false)
	frames := drainFrames(viewer.UserId)
	require.Len(t, frames[`Char.Button.Level`], 1)
	lv := frames[`Char.Button.Level`][0].(buttons.Level)
	require.Equal(t, 42, lv.Seq)
	require.Equal(t, interact, lv.Parent)
	require.Equal(t, buttons.StateFree, lv.State)
	require.Equal(t, 9720, lv.Room)
	require.NotEmpty(t, lv.Items)
}

// P3 and P4: an Open the server cannot answer with a level answers reset.
func TestOpenButton_AStaleIdResets(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	openButton(viewer, "b00000000", 1, false)
	frames := drainFrames(viewer.UserId)
	require.Empty(t, frames[`Char.Button.Level`])
	require.Len(t, frames[`Char.Buttons`], 1)
	require.True(t, frames[`Char.Buttons`][0].(buttons.Top).Reset)
}

// A connection with no deck is not answered (decision A24).
func TestOpenButton_OnlyADeckConnectionIsAnswered(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck = connections.DeckReport{} })
	openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	require.Empty(t, drainFrames(viewer.UserId))
}

// Section 6: a role's press runs its provider's line as typed input marked
// a button; a long press runs the long line; a level item runs its line; an
// id from another player is stale, with one line and a reset.
func TestPressButton_RolesLongPressesAndLevelItemsQueueTheirLines(t *testing.T) {
	if util.GetTurnCount() == 0 {
		util.IncrementTurnCount()
	}
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(attackProbe()))
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	attack := buttons.RoleId(viewer.UserId, buttons.RoleAttack)
	require.True(t, pressButton(viewer, attack))
	require.True(t, pressButtonAs(viewer, attack, true))
	openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleInteract), 1, false)
	lv := drainFrames(viewer.UserId)[`Char.Button.Level`][0].(buttons.Level)
	var lookWight string
	for _, b := range lv.Items {
		if res := buttons.Press(buttons.NewContext(viewer, room), b.Id, false); res.Line == "look #721" {
			lookWight = b.Id
		}
	}
	require.NotEmpty(t, lookWight)
	require.True(t, pressButton(viewer, lookWight))
	got := queuedInputs(viewer.UserId)
	require.Len(t, got, 3)
	require.Equal(t, []string{"attack #721", "kick #721", "look #721"}, []string{got[0].InputText, got[1].InputText, got[2].InputText})
	for _, in := range got {
		require.True(t, in.Flags.Has(events.CmdButton))
		require.True(t, in.Flags.Has(events.CmdTyped))
		require.True(t, in.Flags.Has(events.CmdFromClient))
	}

	kesh := buttons.RoleId(9723, buttons.RoleAttack)
	t.Cleanup(func() { buttons.Forget(9723) })
	require.False(t, pressButton(viewer, kesh))
	require.Empty(t, queuedInputs(viewer.UserId))
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
	require.Equal(t, 1, runQueuedButtonUpdates(), "a stale press resets a deck")
}

// Section 6 (BAR round 4 C1): a press on a shortcut whose content changed is
// stale and never runs as the new content.
func TestPressButton_AShortcutWhoseContentChangedIsStale(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) {
		cs.Deck = connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{14}, Touch: true}
	})
	key := "hint"
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.CellShortcut1, KindName: "hint",
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Hint", Key: key}, true },
		LineFunc: func(*buttons.Context, bool) (string, bool) { return key, true }}))
	watchRounds(1)
	top := drainFrames(viewer.UserId)[`Char.Buttons`][0].(buttons.Top)
	var hint string
	for _, b := range top.Top {
		if b.Cell == 12 {
			hint = b.Id
		}
	}
	require.NotEmpty(t, hint)
	key = "hint now"
	require.False(t, pressButton(viewer, hint))
	require.Empty(t, queuedInputs(viewer.UserId))
}

// P1: a press in a stay level is answered, after its line has run
// (ButtonLineDone), by the level rebuilt with the Open's seq; one answer per
// press.
func TestButtonLineDone_RebuildsAStayLevelWithItsSeq(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(interactOpens(true)))
	openButton(viewer, buttons.RoleId(viewer.UserId, buttons.RoleInteract), 5, false)
	lv := drainFrames(viewer.UserId)[`Char.Button.Level`][0].(buttons.Level)
	pebble := room.Items[0]
	var take string
	for _, b := range lv.Items {
		if res := buttons.Press(buttons.NewContext(viewer, room), b.Id, false); res.Line == "look "+pebble.ShorthandId() {
			take = b.Id
		}
	}
	require.True(t, pressButton(viewer, take))
	queuedInputs(viewer.UserId)
	room.RemoveItem(pebble, false) // the line ran
	buttonLineDoneHandler(events.ButtonLineDone{UserId: viewer.UserId})
	frames := drainFrames(viewer.UserId)[`Char.Button.Level`]
	require.Len(t, frames, 1)
	again := frames[0].(buttons.Level)
	require.Equal(t, 5, again.Seq)
	require.Len(t, again.Items, len(lv.Items)-1)
	buttonLineDoneHandler(events.ButtonLineDone{UserId: viewer.UserId})
	require.Empty(t, drainFrames(viewer.UserId)[`Char.Button.Level`], "one answer per press")
}

// HandleIAC runs on the connection goroutine: Char.Button.Open is queued for
// MainWorker as a GMCPCharOp with a copied payload.
func TestHandleIAC_ButtonOpenIsQueuedForMainWorker(t *testing.T) {
	events.DrainQueuedByTypeForTest(`GMCPCharOp`)
	t.Cleanup(func() { events.DrainQueuedByTypeForTest(`GMCPCharOp`) })
	frame := gmcpFrame(`Char.Button.Open {"id":"b0123abcd","seq":3,"long":true}`)
	require.True(t, gmcpModule.HandleIAC(97203, frame))
	for i := range frame {
		frame[i] = 'x'
	}
	queued := events.DrainQueuedByTypeForTest(`GMCPCharOp`)
	require.Len(t, queued, 1)
	op := queued[0].(GMCPCharOp)
	require.Equal(t, `Char.Button.Open`, op.Command)
	require.Equal(t, `{"id":"b0123abcd","seq":3,"long":true}`, string(op.Payload))
}

// handleCharOp decodes Char.Button.Press's long flag and Char.Button.Open's
// seq.
func TestHandleCharOp_PressCarriesLongAndOpenCarriesSeq(t *testing.T) {
	if util.GetTurnCount() == 0 {
		util.IncrementTurnCount()
	}
	viewer, _ := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(attackProbe()))
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	attack := buttons.RoleId(viewer.UserId, buttons.RoleAttack)
	gmcpModule.handleCharOp(GMCPCharOp{ConnectionId: viewer.ConnectionId(), Command: `Char.Button.Press`,
		Payload: []byte(`{"id":"` + attack + `","long":true}`)})
	got := queuedInputs(viewer.UserId)
	require.Len(t, got, 1)
	require.Equal(t, "kick #721", got[0].InputText)
	gmcpModule.handleCharOp(GMCPCharOp{ConnectionId: viewer.ConnectionId(), Command: `Char.Button.Open`,
		Payload: []byte(`{"id":"` + buttons.RoleId(viewer.UserId, buttons.RoleInteract) + `","seq":8}`)})
	frames := drainFrames(viewer.UserId)[`Char.Button.Level`]
	require.Len(t, frames, 1)
	require.Equal(t, 8, frames[0].(buttons.Level).Seq)
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./modules/gmcp/ -run 'TestOpenButton|TestPressButton_Roles|TestPressButton_AShortcut|TestButtonLineDone|TestHandleIAC_ButtonOpen|TestHandleCharOp_Press' -count=1`
Expected: FAIL to compile, `undefined: openButton`, `undefined: pressButtonAs`.

- [ ] **Step 3: Rewrite `modules/gmcp/gmcp.ButtonPress.go`**

Replace the file with the Write tool:

```go
package gmcp

import (
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// pressButton is a tap on a touch button: pressButtonAs with long false
// (decision A25 of touch plan 3a-1).
func pressButton(u *users.UserRecord, id string) bool {
	return pressButtonAs(u, id, false)
}

// pressButtonAs runs a touch button the player pressed (#781 for movement,
// owner rulings 7 and 8; #779 for every other kind, touch arc spec 3 section
// 6). The client sends only the id and whether it was a long press
// (Char.Button.Press {"id": ..., "long": ...}). A movement id resolves
// through buttons.Resolve; any other through buttons.Press, which checks it
// against what the deck shows now: a role's provider, a shortcut's content,
// a level item's level, room and object. The line it gives is queued as
// typed input at the current turn, through the same per-user input queue as
// typing: the same parser, and a menu or a page stop treats it as typing. It
// also carries events.CmdButton, so world.processInput drops it if a prompt
// has opened by the time it runs, TryCommand skips the player's aliases for
// it, and processInput queues events.ButtonLineDone once it has run; a
// press in a level that stays open is noted (buttons.NoteStay), so that
// level is rebuilt then (P1).
//
// A press is a command from the player's client (events.CmdFromClient), as a
// typed line and a Char.Action.Try are: it counts against the player's
// pending inputs (Network.MaxPendingInputs) and runs at the client pace, one
// per tick. At the cap it is not queued, and events.TryAddToQueue reports the
// refusal (refusal.InputQueueFull, sent by inputQueueHandler); the press
// carries CmdTyped, so it is reported as a refused typed line is. A refused
// press is never retried: the player may have moved by then, and the web
// client greys the deck while the queue is full (Char.Input.Queue).
//
// An id that is not current is refused as stale (stalePress), with one line
// that never repeats the id, so a crafted, foreign or old id all read the
// same.
//
// While a prompt is open a press does nothing: a prompt takes the next typed
// line as its answer, and a button is never an answer (D13; prompt buttons
// come in plan 3f).
//
// It reports whether the press was queued.
func pressButtonAs(u *users.UserRecord, id string, long bool) bool {
	if u.GetPrompt() != nil {
		return false
	}
	line, ok := buttons.Resolve(u.UserId, u.Character.RoomId, id)
	stay := false
	if !ok {
		if room := rooms.LoadRoom(u.Character.RoomId); room != nil {
			res := buttons.Press(buttons.NewContext(u, room), id, long)
			line, ok, stay = res.Line, res.OK, res.Stay
		}
	}
	if !ok {
		stalePress(u)
		return false
	}
	queued := u.CommandFlagged(line, events.CmdTyped|events.CmdFromClient|events.CmdButton)
	if queued && stay {
		buttons.NoteStay(u.UserId)
	}
	return queued
}

// stalePress answers a press whose id is not current. The refusal queues
// events.RoomExitsChanged so Room.Info goes out again and the next movement
// press is current; that event merges per player while queued, and a stale
// press that finds one already waiting adds no second line, so a run of
// stale presses reads one line and builds Room.Info once. A deck connection
// also gets Char.Buttons with reset (section 6).
func stalePress(u *users.UserRecord) {
	refresh := events.RoomExitsChanged{UserId: u.UserId}
	if !events.IsQueued(refresh) {
		refusal.StaleButton(u)
	}
	events.AddToQueue(refresh)
	if deckConnection(u.ConnectionId()) {
		events.AddToQueue(GMCPButtonsUpdate{UserId: u.UserId, Reset: true})
	}
}

// openButton answers Char.Button.Open {id, seq, long} (#779, section 6) with a
// Char.Button.Level echoing seq, or Char.Buttons with reset when the level
// asked for no longer applies, so every Open is answered (P3, P4). Only a
// deck connection is answered (decision A24).
func openButton(u *users.UserRecord, id string, seq int, long bool) {
	if !deckConnection(u.ConnectionId()) {
		return
	}
	room := rooms.LoadRoom(u.Character.RoomId)
	if room == nil {
		return
	}
	sendLevel(u, buttons.Open(buttons.NewContext(u, room), id, seq, long))
}
```

- [ ] **Step 4: Decode `long` and `Char.Button.Open` in `handleCharOp`**

Edit `modules/gmcp/gmcp.CharOp.go`, old:

```go
		// A touch button (#781): the id only, never a command. A payload
		// that is not {"id": "<string>"} does nothing.
		var req struct {
			Id string `json:"id"`
		}
```

New:

```go
		// A touch button (#781, #779): the id and whether it was a long
		// press, never a command. A payload that does not decode does
		// nothing.
		var req struct {
			Id   string `json:"id"`
			Long bool   `json:"long"`
		}
```

Edit, old:

```go
		pressButton(u, req.Id)

	case `Char.Quests.Focus`:
```

New:

```go
		pressButtonAs(u, req.Id, req.Long)

	case `Char.Button.Open`:
		// A touch level (#779): the id, the client's seq and whether it was
		// a long press. It runs no command, so it spends nothing from the
		// AI port's budget (decision A24). A payload that does not decode
		// does nothing.
		var req struct {
			Id   string `json:"id"`
			Seq  int    `json:"seq"`
			Long bool   `json:"long"`
		}
		if err := json.Unmarshal(evt.Payload, &req); err != nil {
			break
		}
		uid := userIdForConnection(evt.ConnectionId)
		if uid <= 0 {
			break
		}
		u := users.GetByUserId(uid)
		if u == nil {
			break
		}
		openButton(u, req.Id, req.Seq, req.Long)

	case `Char.Quests.Focus`:
```

- [ ] **Step 5: Put `Char.Button.Open` on the MainWorker list**

Edit `modules/gmcp/gmcp.go`, old:

```go
			`Char.Action.Try`, `Char.Quests.Focus`, `Char.Quests.Abandon`,
			`Char.Button.Press`:
```

New:

```go
			`Char.Action.Try`, `Char.Quests.Focus`, `Char.Quests.Abandon`,
			`Char.Button.Press`, `Char.Button.Open`:
```

- [ ] **Step 6: Run the tests**

Run: `go test ./modules/gmcp/ -count=1`
Expected: `ok` (the movement press tests in `gmcp.ButtonPress_test.go` and `gmcp.ButtonPress_queue_test.go` stay green on the `pressButton` wrapper).

- [ ] **Step 7: Sabotage**

In `pressButtonAs`, change `if queued && stay {` to `if false {`. Run `go test ./modules/gmcp/ -run TestButtonLineDone_RebuildsAStayLevelWithItsSeq -count=1`: FAILS (no level frame). Restore. Then in `gmcp.go` remove `, \`Char.Button.Open\`` from the list: `TestHandleIAC_ButtonOpenIsQueuedForMainWorker` FAILS. Restore and re-run step 6: `ok`.

- [ ] **Step 8: Guards and commit**

Run: `go test . ./internal/guards/ -count=1` (expected `ok`), then:

```bash
git add modules/gmcp/gmcp.ButtonPress.go modules/gmcp/gmcp.CharOp.go modules/gmcp/gmcp.go modules/gmcp/gmcp.ButtonOpen_test.go
git commit -F - <<'EOF'
feat(gmcp): Char.Button.Open and every press kind, with long (#779)

Char.Button.Open runs on MainWorker and answers a Char.Button.Level that
echoes its seq, or a reset. Char.Button.Press resolves role, shortcut and
level ids through buttons.Press, carries long, notes a stay press, and a
stale id also resets a deck connection.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 11: Guard 9 (cost)

**Files:**
- Create: `modules/gmcp/gmcp.ButtonsCost_test.go`

- [ ] **Step 1: Write the guard**

Create `modules/gmcp/gmcp.ButtonsCost_test.go`:

```go
package gmcp

import (
	"math"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

// fightSends counts the Char.Buttons frames over ten fight rounds while dimAt
// says whether Attack is dimmed in each round.
func fightSends(t *testing.T, dimAt func(round int) bool) int {
	t.Helper()
	viewer, _ := deckViewer(t, 60)
	round := 0
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Attack", Dim: dimAt(round)}, true }}))
	startDeckFight(t, viewer)
	sends := 0
	for round = 1; round <= 10; round++ {
		buttonsWatchHandler(events.NewRound{RoundNumber: uint64(round)})
		sends += len(drainFrames(viewer.UserId)[`Char.Buttons`])
	}
	return sends
}

// Guard 9 and P19: in a fixture fight at most three sends per ten rounds:
// the first round, the shared cooldown starting, the cooldown ending.
func TestButtonsWatch_AFightSendsAtMostThreeTimesInTenRounds(t *testing.T) {
	cooling := func(round int) bool { return round >= 3 && round < 7 }
	sends := fightSends(t, cooling)
	require.LessOrEqual(t, sends, 3)
	require.Equal(t, 3, sends, "premise: each change of dim is one send")
}

// Guard 9 can fail: a dim that follows per-round busy state (what P19 leaves
// out) sends nearly every round.
func TestButtonsWatch_TheSendBoundCanFail(t *testing.T) {
	busy := func(round int) bool { return round%2 == 0 }
	require.Greater(t, fightSends(t, busy), 3)
}

// Guard 9 (section 6 "Cost", decision A21): the per-round build, with a
// provider that reads VisibleHere as Attack's dim will (D20), costs at most
// twice the Room.Info watcher's check. Best of three runs.
func TestButtonsWatch_TheRoundBuildCostsAtMostTwiceTheRoomInfoCheck(t *testing.T) {
	viewer, room := deckViewer(t, 60)
	t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(ctx *buttons.Context) (buttons.Face, bool) {
			return buttons.Face{Label: "Attack", Dim: len(ctx.Visible().Things) == 0}, true
		}}))
	t.Cleanup(buttons.RegisterForTest(interactOpens(false)))
	best := math.Inf(1)
	for range 3 {
		check := testing.Benchmark(func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				roomExitsDue(viewer)
			}
		})
		build := testing.Benchmark(func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
			}
		})
		best = math.Min(best, float64(build.NsPerOp())/float64(max(check.NsPerOp(), 1)))
	}
	t.Logf("Char.Buttons build / Room.Info check: %.2f", best)
	require.LessOrEqual(t, best, 2.0)
}
```

- [ ] **Step 2: Run it**

Run: `go test ./modules/gmcp/ -run TestButtonsWatch_ -count=1 -v 2>&1 | tail -20`
Expected: every `TestButtonsWatch_` test `PASS`; the log line prints the ratio. Record the ratio for the PR body. If the ratio is over 2.0, profile (`go test ./modules/gmcp/ -run TestButtonsWatch_TheRoundBuild -cpuprofile "$S/cpu.out"`) and cut the build's cost; do not raise the bound (owner rule: never loosen a guard to make a task pass).

- [ ] **Step 3: Sabotage**

In `cooling`, change the body to `return round%3 == 0`. Run step 2: `TestButtonsWatch_AFightSendsAtMostThreeTimesInTenRounds` FAILS. Restore and re-run: `PASS`.

- [ ] **Step 4: Commit**

```bash
git add modules/gmcp/gmcp.ButtonsCost_test.go
git commit -F - <<'EOF'
test(gmcp): guard 9, the Char.Buttons cost bounds (#779 P19)

At most three sends in ten fixture fight rounds, a can-fail case that dims
on busy, and the per-round build timed at no more than twice the Room.Info
check.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 12: Guards 1 and 6

**Files:**
- Modify: `internal/usercommands/button_roundtrip_test.go` (imports, lines 3-11; append after line 122)
- Create: `internal/usercommands/button_home_guard_test.go`

No production provider exists in 3a-1, so both guards run on `seedAllRegistries`' room with a test provider standing in for Interact (and, for guard 6, Attack). Plan 3a-2 replaces the probe with the real providers and the spec's full fixture list.

- [ ] **Step 1: Write guard 1 (round trip, every kind)**

Edit `internal/usercommands/button_roundtrip_test.go`, old:

```go
import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/stretchr/testify/require"
)
```

New:

```go
import (
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/refusal"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)
```

Edit, old:

```go
	got, _ := room.FindKnownExitByName(user.Character, "southwest")
	require.NotEqual(t, "southwest", got)
}
```

New:

```go
	got, _ := room.FindKnownExitByName(user.Character, "southwest")
	require.NotEqual(t, "southwest", got)
}

// uprightDeck is the upright phone's report.
var uprightDeck = connections.DeckReport{Reported: true, Rows: 2, Cols: 6, Reserved: []int{}, Touch: true}

// lookAtEverything stands in for Interact in guards 1 and 6 (no production
// provider exists in plan 3a-1): its level lists "look <ref>" for every thing
// the player can see, bound to it at shapes (look reads a shape).
func lookAtEverything() buttons.FuncProvider {
	return buttons.FuncProvider{SlotName: buttons.RoleInteract,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Interact", Opens: true}, true },
		LevelFunc: func(ctx *buttons.Context, _ buttons.Descriptor) (buttons.LevelFace, bool) {
			lf := buttons.LevelFace{}
			for _, th := range ctx.Visible().Things {
				lf.Items = append(lf.Items, buttons.Item{Label: th.Name, Ref: th.Ref, Need: messaging.SightShapes, Line: "look " + th.Ref})
			}
			return lf, true
		}}
}

// attackProbe stands in for Attack: its tap runs line.
func attackProbe(line string) buttons.FuncProvider {
	return buttons.FuncProvider{SlotName: buttons.RoleAttack,
		FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: "Attack"}, true },
		LineFunc: func(*buttons.Context, bool) (string, bool) { return line, true }}
}

// removeCorpseByIndex removes the corpse ref names by slice index, as
// consume and the companion summon do.
func removeCorpseByIndex(room *rooms.Room, ref string) {
	for idx, c := range room.Corpses {
		if c.ShorthandId() == ref {
			room.Corpses = append(room.Corpses[:idx], room.Corpses[idx+1:]...)
			return
		}
	}
}

// requireNames checks that line is "look <ref>" and that the parser's own
// lookups take ref to exactly the object it names (D17).
func requireNames(t *testing.T, user *users.UserRecord, room *rooms.Room, ref, line string) {
	t.Helper()
	verb, rest := SplitInput(line)
	require.Equal(t, "look", verb, line)
	require.Equal(t, ref, rest, "%q must carry the id form of what the button showed", line)
	switch {
	case strings.HasPrefix(ref, "@"):
		id, _ := strconv.Atoi(ref[1:])
		uid, _ := room.FindByNameSeenBy(user.Character, ref)
		require.Equal(t, id, uid, ref)
	case strings.HasPrefix(ref, "#"):
		id, _ := strconv.Atoi(ref[1:])
		_, mid := room.FindByNameSeenBy(user.Character, ref)
		require.Equal(t, id, mid, ref)
	case strings.HasPrefix(ref, "!"):
		itm, ok := room.FindOnFloor(ref, false)
		require.True(t, ok, ref)
		require.Equal(t, ref, itm.ShorthandId())
	case strings.HasPrefix(ref, rooms.CorpseRefPrefix):
		idx := room.FindCorpseIndex(ref, user.Character)
		require.GreaterOrEqual(t, idx, 0, ref)
		require.Equal(t, ref, room.Corpses[idx].ShorthandId())
	default:
		require.Equal(t, ref, room.FindVisibleContainerByName(user.Character, ref))
	}
}

// Guard 1, every kind (#779, spec section 11, P20). In a room holding a
// player, a creature, a floor item, two same-stem corpses (the older removed
// by index after the level was built) and a container, every item the
// Interact probe offers resolves through the real press path to a line the
// parser accepts (as a button line: no player aliases) that names exactly
// the object the button showed; the removed corpse's button is stale; and
// each line run through TryCommand finds its object.
func TestButtons_EveryInteractItemRoundTripsToTheObjectItShowed(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	sword := items.New(10001)
	room.AddItem(sword, false)
	origCorpses, origContainers := room.Corpses, room.Containers
	t.Cleanup(func() {
		room.RemoveItem(sword, false)
		room.Corpses, room.Containers = origCorpses, origContainers
	})
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}})
	room.AddCorpse(rooms.Corpse{MobId: 1, Character: characters.Character{Name: "Skeleton"}})
	gone := room.Corpses[len(room.Corpses)-2].ShorthandId()
	room.Containers = map[string]rooms.Container{"chest": {}}
	t.Cleanup(buttons.RegisterForTest(lookAtEverything()))

	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	type issued struct{ ref, line string }
	var lines []issued
	sawGone := false
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.Item == nil || v.Item.Opens {
			return
		}
		if v.Item.Ref == gone {
			sawGone = true
			removeCorpseByIndex(room, gone)
			require.False(t, v.Press(false).OK, "a corpse removed since the level was built is stale")
			return
		}
		res := v.Press(false)
		require.True(t, res.OK, "%s must press", v.Item.Ref)
		lines = append(lines, issued{v.Item.Ref, res.Line})
	})
	require.True(t, sawGone, "premise: the removed corpse had a button")
	require.Len(t, lines, 5, "Bobrick, the skeleton, the sword, the other corpse and the chest")
	for _, l := range lines {
		require.True(t, isKnownButtonLine(user, room, l.line), "%q must be a line the parser accepts", l.line)
		requireNames(t, user, room, l.ref, l.line)
	}
	for _, l := range lines {
		events.DrainQueuedMessagesForTest(user.UserId)
		verb, rest := SplitInput(l.line)
		handled, err := TryCommand(verb, rest, user.UserId, events.CmdTyped|events.CmdButton)
		require.NoError(t, err, l.line)
		require.True(t, handled, l.line)
		for _, msg := range events.DrainQueuedMessagesForTest(user.UserId) {
			require.NotContains(t, msg, refusal.NotHereThingLine, l.line)
			require.NotContains(t, msg, refusal.NotHereCreatureLine, l.line)
		}
	}
}

// Guard 1 can fail: a line naming an object that is not here is caught by
// the same lookups, and a line the parser does not take by the same check.
func TestButtons_EveryKindRoundTripCanFail(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	require.False(t, isKnownButtonLine(user, room, "lok #100"))
	_, mid := room.FindByNameSeenBy(user.Character, "#999")
	require.Zero(t, mid)
	require.Equal(t, -1, room.FindCorpseIndex(rooms.CorpseRefPrefix+"999999", user.Character))
	_, found := room.FindOnFloor("!10001:00000000-0000-0000-0000-000000000000", false)
	require.False(t, found)
}
```

- [ ] **Step 2: Write guard 6 (one home)**

Create `internal/usercommands/button_home_guard_test.go`:

```go
package usercommands

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// commandOfLine is the command a line runs, after alias expansion as a
// button's line is expanded (system aliases only): a registered command, or
// the fallback route's (go, cast, emote).
func commandOfLine(user *users.UserRecord, room *rooms.Room, line string) string {
	verb, rest := SplitInput(strings.TrimSpace(line))
	cmd, _ := actions.ExpandAliases(verb, rest, nil)
	if _, ok := userCommands[cmd]; ok {
		return cmd
	}
	switch fallbackRoute(user, room, cmd) {
	case routeGo:
		return `go`
	case routeSpell:
		return `cast`
	case routeEmote:
		return `emote`
	}
	return cmd
}

// homeRoots walks the deck and maps each command a fixed button runs to the
// top-level trees it is reached from. Shortcut items and shortcut cells are
// skipped wherever they sit (P11).
func homeRoots(ctx *buttons.Context) map[string]map[string]bool {
	roots := map[string]map[string]bool{}
	add := func(line, root string) {
		cmd := commandOfLine(ctx.User, ctx.Room, line)
		if roots[cmd] == nil {
			roots[cmd] = map[string]bool{}
		}
		roots[cmd][root] = true
	}
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.RootHome == buttons.HomeShortcut || v.Button.Home == buttons.HomeShortcut || v.Button.Opens {
			return
		}
		if res := v.Press(false); res.OK {
			add(res.Line, v.Root)
		}
		if v.Level == nil && v.Button.Long && !v.Button.LongOpens {
			if res := v.Press(true); res.OK {
				add(res.Line, v.Root)
			}
		}
	})
	return roots
}

// oneHomeViolations names each command reached from more than one fixed
// tree (R16; leaves of one tree may repeat it).
func oneHomeViolations(roots map[string]map[string]bool) []string {
	var out []string
	for _, cmd := range slices.Sorted(maps.Keys(roots)) {
		if trees := slices.Sorted(maps.Keys(roots[cmd])); len(trees) > 1 {
			out = append(out, fmt.Sprintf("%s is reachable under %s", cmd, strings.Join(trees, " and ")))
		}
	}
	return out
}

// Guard 6 (R16, spec section 11): each command function is reachable under
// exactly one top-level fixed button's tree. The T is one tree (go).
func TestButtons_EachCommandHasOneHome(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(lookAtEverything()))
	t.Cleanup(buttons.RegisterForTest(attackProbe("attack #100")))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	roots := homeRoots(ctx)
	require.Equal(t, map[string]bool{buttons.RootT: true}, roots[`go`], "premise: the T was walked as one tree")
	require.Equal(t, map[string]bool{buttons.RoleInteract: true}, roots[`look`])
	require.Equal(t, map[string]bool{buttons.RoleAttack: true}, roots[`attack`])
	require.Empty(t, oneHomeViolations(roots))
}

// Guard 6 can fail: a command under two fixed trees is named.
func TestButtons_OneHomeGuardCanFail(t *testing.T) {
	cleanup := seedAllRegistries()
	defer cleanup()
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	t.Cleanup(buttons.RegisterForTest(lookAtEverything()))
	t.Cleanup(buttons.RegisterForTest(attackProbe("look #100")))
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	require.Equal(t, []string{"look is reachable under attack and interact"}, oneHomeViolations(homeRoots(ctx)))
}

// Guard 6, shortcuts: the closed list of shortcut providers (R16), and no
// registered provider outside it.
func TestButtons_ShortcutKindsAreTheClosedList(t *testing.T) {
	require.Equal(t, map[string]bool{"combat-move": true, "contextual": true, "dropped-condition": true,
		"hint": true, "wake": true, "cancel": true}, buttons.ShortcutKinds)
	for slot, p := range buttons.Providers() {
		if p.Kind() != `` {
			require.True(t, buttons.ShortcutKinds[p.Kind()], slot)
		}
	}
}
```

- [ ] **Step 3: Run them**

Run: `go test ./internal/usercommands/ -run 'TestButtons_' -count=1`
Expected: `ok`. If a `TryCommand` line in guard 1 reads a not-here refusal, the probe's id form and the command's lookup disagree: fix the lookup's id-form handling in the command (D17 says the server names things by id), never the guard.

- [ ] **Step 4: Sabotage**

In `internal/rooms/rooms.go` `FindCorpseIndex`, change `return r.corpseIndexBySerial(serial)` to `return -1`. Run step 3: `TestButtons_EveryInteractItemRoundTripsToTheObjectItShowed` FAILS on the surviving corpse. Restore. Then in `internal/usercommands/usercommands.go` `knownLine`, change `commandAliasFor(user, flags)` to `user.TryCommandAlias` and give user 1 the alias `look` = `zzunknownverb` at the top of the guard 1 test: it FAILS ("must be a line the parser accepts"). Undo both and re-run: `ok`.

- [ ] **Step 5: Package, guards, commit**

Run: `go test ./internal/usercommands/ -count=1` then `go test . ./internal/guards/ -count=1`. Expected: `ok` each.

```bash
git add internal/usercommands/button_roundtrip_test.go internal/usercommands/button_home_guard_test.go
git commit -F - <<'EOF'
test(usercommands): guards 1 and 6 for every button kind (#779)

Guard 1 walks a test Interact over a player, a creature, an item, two
same-stem corpses (one removed by index) and a container: each press
resolves to a parsable line naming exactly its object, the removed corpse
is stale, and each line runs. Guard 6: each command under one fixed tree.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 13: The coverage table and guard 2

**Files:**
- Create: `internal/buttons/coverage.yaml`
- Modify: `internal/plugins/plugins.go` (after `GetPluginRegistry`, line 617-619)
- Modify: `modules/aicompanion/aicompanion.go` (`registerCommands`, lines 579-591)
- Create: `modules/aicompanion/player_commands_test.go`
- Create: `internal/guards/touch_coverage_guard_test.go`

- [ ] **Step 1: Write the failing tests**

Create `modules/aicompanion/player_commands_test.go`:

```go
package aicompanion

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// The touch coverage guard reads the player commands this module registers
// when it is switched on, without registering them (decision A16 of touch
// plan 3a-1).
func TestPlayerCommandNames_AreTheSevenItRegisters(t *testing.T) {
	require.Equal(t, []string{`companion-unstick`, `companion-part`, `companion-court`, `companion-boundary`,
		`companion-ask`, `companion-stay`, `companion-ai`}, PlayerCommandNames())
}
```

Create `internal/guards/touch_coverage_guard_test.go`:

```go
package guards

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/plugins"
	"github.com/GoMudEngine/GoMud/internal/usercommands"
	"github.com/GoMudEngine/GoMud/modules/aicompanion"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"

	// Every module, so each plugin's commands wait in the plugin registry.
	_ "github.com/GoMudEngine/GoMud/modules"
)

const (
	touchCoveragePath = `internal/buttons/coverage.yaml`
	completedPlansDir = `docs/superpowers/plans/completed`
)

// touchCoverageRow is one row of the coverage table (spec 7.5, guard 2).
type touchCoverageRow struct {
	Verb  string `yaml:"verb"`
	Home  string `yaml:"home"`
	Plan  string `yaml:"plan"`
	Panel string `yaml:"panel"`
	Typed string `yaml:"typed"`
}

var (
	touchPlans  = map[string]bool{`3a-2`: true, `3b`: true, `3c`: true, `3d`: true, `3e`: true, `3f`: true, `3g`: true}
	touchPanels = map[string]bool{`4a`: true, `4b`: true, `4c`: true, `4d`: true, `4e`: true}
)

// touchPlayerVerbs is every player command a server with every module on
// registers, read without registering anything (decision A16): the literal
// registry, the plugins' commands that plugins.Load registers, and the AI
// companion's, which it registers only when switched on.
func touchPlayerVerbs() map[string]bool {
	verbs := map[string]bool{}
	for name, info := range usercommands.GetCommandRegistry() {
		if !info.AdminOnly {
			verbs[name] = true
		}
	}
	for name, info := range plugins.PendingUserCommands() {
		if !info.AdminOnly {
			verbs[name] = true
		}
	}
	for _, name := range aicompanion.PlayerCommandNames() {
		verbs[name] = true
	}
	return verbs
}

func loadTouchCoverage(t *testing.T) []touchCoverageRow {
	t.Helper()
	raw, err := os.ReadFile(touchCoveragePath)
	require.NoError(t, err)
	var file struct {
		Commands []touchCoverageRow `yaml:"commands"`
	}
	require.NoError(t, yaml.UnmarshalStrict(raw, &file), "a misspelt key is an error, never a silent blank")
	require.NotEmpty(t, file.Commands)
	return file.Commands
}

func completedPlans(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(completedPlansDir)
	require.NoError(t, err)
	require.NotEmpty(t, entries, "the completed plans folder must be readable for the pending check to mean anything")
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// touchPlanCompleted reports whether plan's file sits in plans/completed:
// a name holding "touch-command-bar-<plan without its dash>" then "-" or "."
// (decision A15).
func touchPlanCompleted(plan string, completed []string) bool {
	slug := `touch-command-bar-` + strings.ReplaceAll(plan, `-`, ``)
	for _, name := range completed {
		if strings.Contains(name, slug+`-`) || strings.Contains(name, slug+`.`) {
			return true
		}
	}
	return false
}

// checkTouchCoverage is guard 2: every registered player verb has one row;
// every row names a registered verb (a two-word row is a subcommand form of
// its first word); each row has exactly one of home, panel and typed; a plan
// only with a home, and only a touch plan; a panel only a step 4 plan; and a
// pending row fails once its plan is completed (P20).
func checkTouchCoverage(rows []touchCoverageRow, verbs map[string]bool, completed []string) []string {
	var problems []string
	seen := map[string]bool{}
	for _, r := range rows {
		v := strings.TrimSpace(r.Verb)
		if v == `` {
			problems = append(problems, `a row has no verb`)
			continue
		}
		if seen[v] {
			problems = append(problems, fmt.Sprintf(`%q is listed twice`, v))
		}
		seen[v] = true
		if base := strings.Fields(v)[0]; !verbs[base] {
			problems = append(problems, fmt.Sprintf(`%q: %q is not a registered player command (a stale row)`, v, base))
		}
		n := 0
		for _, s := range []string{r.Home, r.Panel, r.Typed} {
			if strings.TrimSpace(s) != `` {
				n++
			}
		}
		if n != 1 {
			problems = append(problems, fmt.Sprintf(`%q needs exactly one of home, panel or typed (has %d)`, v, n))
		}
		if r.Plan != `` && r.Home == `` {
			problems = append(problems, fmt.Sprintf(`%q: plan is only for a pending home`, v))
		}
		if r.Plan != `` && !touchPlans[r.Plan] {
			problems = append(problems, fmt.Sprintf(`%q: plan %q is not a touch plan`, v, r.Plan))
		}
		if r.Panel != `` && !touchPanels[r.Panel] {
			problems = append(problems, fmt.Sprintf(`%q: panel %q is not a step 4 panel plan`, v, r.Panel))
		}
		if r.Plan != `` && touchPlanCompleted(r.Plan, completed) {
			problems = append(problems, fmt.Sprintf(`%q is pending plan %s, which is in plans/completed: give it its built home`, v, r.Plan))
		}
	}
	for _, v := range slices.Sorted(maps.Keys(verbs)) {
		if !seen[v] {
			problems = append(problems, fmt.Sprintf(`%q is a registered player command with no row: give it a home, a panel, or a typed-only reason`, v))
		}
	}
	return problems
}

// Guard 2 (spec 7.5 and section 11, P12, P20), with every module on.
func TestTouchCoverage_EveryPlayerCommandHasOneRow(t *testing.T) {
	verbs := touchPlayerVerbs()
	for _, v := range []string{`look`, `portalstake`, `follow`, `weather`, `companion-ask`} {
		require.True(t, verbs[v], "%s must be a registered player command; the registry walk is not reaching it", v)
	}
	require.GreaterOrEqual(t, len(verbs), 160)
	require.False(t, verbs[`teleport`], "admin commands are typed only by rule and never listed")
	require.Empty(t, checkTouchCoverage(loadTouchCoverage(t), verbs, completedPlans(t)))
}

// Guard 2 can fail: a duplicate, two statuses, a stale verb and form, a plan
// on a typed row, an unknown plan and panel, a completed pending plan, and a
// verb with no row are each named.
func TestTouchCoverage_CanFail(t *testing.T) {
	verbs := map[string]bool{`look`: true, `say`: true, `quaff`: true, `sit`: true}
	rows := []touchCoverageRow{
		{Verb: `look`, Home: `Interact > Look`, Plan: `3a-2`},
		{Verb: `look`, Typed: `twice`},
		{Verb: `say`, Typed: `channels`, Panel: `4a`},
		{Verb: `zzgone`, Typed: `stale`},
		{Verb: `zzgone pass`, Typed: `stale form`},
		{Verb: `quaff`, Home: `More > Recover`, Plan: `3z`},
		{Verb: `sit`, Typed: `typed`, Plan: `3b`},
		{Verb: `look pass`, Panel: `9z`},
	}
	got := checkTouchCoverage(rows, verbs, []string{`2026-12-01-touch-command-bar-3a2-client.md`})
	for _, want := range []string{
		`"look" is listed twice`,
		`"say" needs exactly one of home, panel or typed (has 2)`,
		`"zzgone": "zzgone" is not a registered player command (a stale row)`,
		`"zzgone pass": "zzgone" is not a registered player command (a stale row)`,
		`"quaff": plan "3z" is not a touch plan`,
		`"sit": plan is only for a pending home`,
		`"look pass": panel "9z" is not a step 4 panel plan`,
		`"look" is pending plan 3a-2, which is in plans/completed: give it its built home`,
	} {
		require.Contains(t, got, want)
	}
	require.False(t, touchPlanCompleted(`3b`, []string{`x-touch-command-bar-3b2-y.md`}), "3b2 is not 3b")
	require.Equal(t, []string{`"look" is a registered player command with no row: give it a home, a panel, or a typed-only reason`},
		checkTouchCoverage(nil, map[string]bool{`look`: true}, nil))
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./modules/aicompanion/ -run TestPlayerCommandNames -count=1` and `go test ./internal/guards/ -run TestTouchCoverage -count=1`
Expected: FAIL to compile, `undefined: PlayerCommandNames` and `undefined: plugins.PendingUserCommands`.

- [ ] **Step 3: `plugins.PendingUserCommands`**

Edit `internal/plugins/plugins.go`, old:

```go
func GetPluginRegistry() pluginRegistry {
	return registry
}
```

New:

```go
func GetPluginRegistry() pluginRegistry {
	return registry
}

// PendingUserCommands returns every registered plugin's user commands, the
// ones Load puts into the command registry, without registering them. A
// guard that must see every module's commands reads it (touch arc guard 2);
// registering them in a test binary would change what other guards see.
func PendingUserCommands() map[string]usercommands.CommandAccess {
	out := map[string]usercommands.CommandAccess{}
	for _, p := range registry {
		maps.Copy(out, p.Callbacks.userCommands)
	}
	return out
}
```

- [ ] **Step 4: `aicompanion.PlayerCommandNames` from one list**

Edit `modules/aicompanion/aicompanion.go`, old:

```go
func (m *AICompanionModule) registerCommands() {
	usercommands.RegisterCommand(`companion-unstick`, m.cmdUnstick, false, true, false)
	usercommands.RegisterCommand(`companion-part`, m.cmdPart, false, true, false)
	usercommands.RegisterCommand(`companion-court`, m.cmdCourt, false, false, false)
	usercommands.RegisterCommand(`companion-boundary`, m.cmdBoundary, false, true, false)
	usercommands.RegisterCommand(`companion-ask`, m.cmdAskFor, false, false, false)
	usercommands.RegisterCommand(`companion-stay`, m.cmdStay, false, true, false)
	usercommands.RegisterCommand(`companion-ai`, m.cmdAI, false, true, false)
```

New:

```go
func (m *AICompanionModule) registerCommands() {
	for _, c := range m.playerCommands() {
		usercommands.RegisterCommand(c.name, c.fn, false, c.inCombat, false)
	}
```

Then add, directly above the `// registerCommands puts the player and companion commands into the live` comment:

```go
// playerCommand is one player command the module registers when switched on.
type playerCommand struct {
	name     string
	fn       usercommands.UserCommand
	inCombat bool
}

// playerCommands is the one list registerCommands registers and
// PlayerCommandNames names.
func (m *AICompanionModule) playerCommands() []playerCommand {
	return []playerCommand{
		{`companion-unstick`, m.cmdUnstick, true},
		{`companion-part`, m.cmdPart, true},
		{`companion-court`, m.cmdCourt, false},
		{`companion-boundary`, m.cmdBoundary, true},
		{`companion-ask`, m.cmdAskFor, false},
		{`companion-stay`, m.cmdStay, true},
		{`companion-ai`, m.cmdAI, true},
	}
}

// PlayerCommandNames names the player commands the module registers when it
// is switched on. It registers them from onLoad, not at init, so a test
// binary's command registry lacks them; the touch coverage guard reads them
// here (touch plan 3a-1, decision A16).
func PlayerCommandNames() []string {
	names := []string{}
	for _, c := range (&AICompanionModule{}).playerCommands() {
		names = append(names, c.name)
	}
	return names
}

```

- [ ] **Step 5: Write `internal/buttons/coverage.yaml`**

```yaml
# Touch arc spec 3 (#779), section 7.5 and guard 2: every player command the
# server registers, modules included, and where it lives on the touch deck.
# Each row has exactly one of:
#   home:  the button tree that is its one home (R16), with plan: naming the
#          touch plan that builds it while that plan is not in
#          docs/superpowers/plans/completed/ ("pending plan 3x");
#   panel: the step 4 panel plan (4a to 4e) whose item actions home it (D33);
#   typed: why it stays typed only.
# Admin commands are typed only by rule and are not listed. A two-word verb
# is a subcommand form whose place differs from its verb's. Held by
# internal/guards/touch_coverage_guard_test.go; touch plan 3a-1 decisions
# A14 and A15 explain the choices the spec did not make.
commands:
  - verb: achievements
    home: "More > Character > Achievements"
    plan: "3b"
  - verb: afk
    typed: "away status with an optional free-text message"
  - verb: alias
    typed: "alias and macros (spec 7.5)"
  - verb: appraise
    home: "Interact > Shop > Appraise"
    plan: "3a-2"
  - verb: ask
    typed: "free-text chat with your bonded companion"
  - verb: assess
    home: "Interact > Corpse > Assess"
    plan: "3a-2"
  - verb: assist
    home: "More > People > Assist"
    plan: "3b"
  - verb: attack
    home: "Attack"
    plan: "3c"
  - verb: auction
    typed: "bids are amounts (R13)"
  - verb: bank
    home: "Interact > Bank"
    plan: "3a-2"
  - verb: bank deposit
    typed: "an amount (R13)"
  - verb: bank withdraw
    typed: "an amount (R13)"
  - verb: bash
    home: "Attack > special moves"
    plan: "3c"
  - verb: biome
    typed: "a reference line about the biome; Look shows the room"
  - verb: bounty
    home: "More > Character > Bounties"
    plan: "3b"
  - verb: break
    home: "Attack > Break off"
    plan: "3c"
  - verb: bug
    typed: "bug, report, suggest and petition take free text (spec 7.5)"
  - verb: buy
    home: "Interact > Shop > Buy"
    plan: "3a-2"
  - verb: cancel
    home: "Attack > Cancel"
    plan: "3c"
  - verb: cast
    home: "Cast"
    plan: "3e"
  - verb: channels
    typed: "say and the channels (spec 7.5)"
  - verb: character
    typed: "works only in the special rooms that say so"
  - verb: chat
    typed: "say and the channels (spec 7.5)"
  - verb: checkclient
    typed: "a client check for Mudlet; the web client does not use it"
  - verb: cocoon
    home: "Attack > special moves"
    plan: "3c"
  - verb: companion
    home: "More > People > Companions and Pets"
    plan: "3b"
  - verb: companion-ai
    typed: "AI companion module, off by default; free text to a companion"
  - verb: companion-ask
    typed: "AI companion module, off by default; free text to a companion"
  - verb: companion-boundary
    typed: "AI companion module, off by default; free text to a companion"
  - verb: companion-court
    typed: "AI companion module, off by default; free text to a companion"
  - verb: companion-part
    typed: "AI companion module, off by default; free text to a companion"
  - verb: companion-stay
    typed: "AI companion module, off by default; free text to a companion"
  - verb: companion-unstick
    typed: "AI companion module, off by default; free text to a companion"
  - verb: companions
    home: "More > People > Companions and Pets"
    plan: "3b"
  - verb: conditions
    panel: "4d"
  - verb: consider
    home: "Interact > Consider"
    plan: "3a-2"
  - verb: cooldowns
    home: "More > Character > Cooldowns"
    plan: "3b"
  - verb: craft
    home: "Interact > Craft"
    plan: "3a-2"
  - verb: default
    typed: "a typed shortcut for a room's usual action; the deck offers each action itself"
  - verb: defuse
    home: "Interact > Open (a trapped exit or container)"
    plan: "3a-2"
  - verb: deletecharacter
    typed: "spec 7.5"
  - verb: discord
    typed: "a link to the community, shown on request"
  - verb: disenchant
    home: "Interact > Craft (at an enchanting circle)"
    plan: "3a-2"
  - verb: dismiss
    home: "More > People > Companions and Pets"
    plan: "3b"
  - verb: drain
    home: "Attack > special moves"
    plan: "3c"
  - verb: drink
    home: "More > Recover > Eat or drink"
    plan: "3b"
  - verb: drop
    panel: "4b"
  - verb: eat
    home: "More > Recover > Eat or drink"
    plan: "3b"
  - verb: emote
    typed: "free text (spec 7.5)"
  - verb: equip
    panel: "4b"
  - verb: fine
    typed: "jail only; the jail text names it"
  - verb: fire
    home: "Attack > special moves"
    plan: "3c"
  - verb: flee
    home: "Combat: Flee"
    plan: "3c"
  - verb: follow
    home: "More > People > Follow"
    plan: "3b"
  - verb: forage
    home: "Interact > Forage"
    plan: "3a-2"
  - verb: gc
    typed: "guild chat; guild is typed only (spec 7.5)"
  - verb: gearup
    panel: "4b"
  - verb: get
    home: "Interact > Get"
    plan: "3a-2"
  - verb: give
    home: "Interact > Give"
    plan: "3a-2"
  - verb: go
    home: "the T (movement buttons)"
  - verb: gore
    home: "Attack > special moves"
    plan: "3c"
  - verb: grapple
    home: "Attack > special moves"
    plan: "3c"
  - verb: guild
    typed: "spec 7.5"
  - verb: help
    home: "More > Help > Help"
    plan: "3b"
  - verb: hint
    home: "More > Help > Hint"
    plan: "3b"
  - verb: history
    typed: "an event log, rarely read"
  - verb: hood
    home: "More > Stealth > Hood"
    plan: "3b"
  - verb: inbox
    typed: "mail and inbox (spec 7.5)"
  - verb: inventory
    panel: "4b"
  - verb: keyring
    panel: "4b"
  - verb: kick
    home: "Attack > special moves"
    plan: "3c"
  - verb: killstats
    home: "More > Character > Kill stats"
    plan: "3b"
  - verb: knee
    home: "Attack > special moves"
    plan: "3c"
  - verb: leaderboard
    typed: "a reference table, rarely read"
  - verb: list
    home: "Interact > Shop > List"
    plan: "3a-2"
  - verb: lock
    home: "Interact > Open > Lock (an unlocked door you hold the key to; owner 2026-11-27)"
    plan: "3a-2"
  - verb: look
    home: "Interact > Look"
    plan: "3a-2"
  - verb: loot
    home: "Interact > Loot"
    plan: "3a-2"
  - verb: loot pass
    typed: "spec 7.5"
  - verb: macros
    typed: "alias and macros (spec 7.5)"
  - verb: mail
    typed: "mail and inbox (spec 7.5)"
  - verb: map
    typed: "the Map tab shows the map"
  - verb: maul
    home: "Attack > special moves"
    plan: "3c"
  - verb: motd
    typed: "the message of the day shows at login"
  - verb: mudletmap
    typed: "Mudlet only"
  - verb: mudletui
    typed: "Mudlet only"
  - verb: mutations
    home: "More > Character > Mutations"
    plan: "3b"
  - verb: newbie
    typed: "say and the channels (spec 7.5)"
  - verb: noop
    typed: "does nothing"
  - verb: offer
    home: "Interact > Shop > Offer"
    plan: "3a-2"
  - verb: online
    home: "More > People > Who's online"
    plan: "3b"
  - verb: party
    home: "More > People"
    plan: "3b"
  - verb: party accept
    home: "More > People > Accept"
    plan: "3b"
  - verb: party autoattack
    home: "More > People > Auto-assist"
    plan: "3b"
  - verb: party chat
    typed: "say and the channels (spec 7.5)"
  - verb: party invite
    home: "More > People > Invite"
    plan: "3b"
  - verb: party leave
    home: "More > People > Leave party"
    plan: "3b"
  - verb: party say
    typed: "say and the channels (spec 7.5)"
  - verb: password
    typed: "spec 7.5"
  - verb: payfine
    typed: "jail only; the jail text names it"
  - verb: pet
    home: "More > People > Companions and Pets"
    plan: "3b"
  - verb: petition
    typed: "bug, report, suggest and petition take free text (spec 7.5)"
  - verb: pets
    home: "More > People > Companions and Pets"
    plan: "3b"
  - verb: picklock
    home: "Interact > Open > Pick lock"
    plan: "3a-2"
  - verb: plant
    home: "Interact > Plant"
    plan: "3a-2"
  - verb: portalstake
    typed: "hidden; only the portal stake prompt runs it"
  - verb: pounce
    home: "Attack > special moves"
    plan: "3c"
  - verb: print
    typed: "spec 7.5"
  - verb: printline
    typed: "a layout ruler"
  - verb: put
    panel: "4b"
  - verb: pvp
    typed: "spec 7.5"
  - verb: quaff
    home: "More > Recover > Quaff"
    plan: "3b"
  - verb: quests
    panel: "4c"
  - verb: quit
    typed: "spec 7.5"
  - verb: rake
    home: "Attack > special moves"
    plan: "3c"
  - verb: rally
    home: "Cast > Rhetoric"
    plan: "3e"
  - verb: read
    panel: "4b"
  - verb: reload
    typed: "an admin data reload; a player who types it is pointed at fire"
  - verb: remove
    panel: "4b"
  - verb: rename
    typed: "a new name is typed, then confirmed"
  - verb: rep
    typed: "bug, report, suggest and petition take free text (spec 7.5)"
  - verb: reply
    typed: "whisper and reply (spec 7.5); Comms replies by tap in plan 4a"
  - verb: report
    typed: "bug, report, suggest and petition take free text (spec 7.5)"
  - verb: rest
    home: "More > Recover > Rest"
    plan: "3b"
  - verb: salvage
    home: "Interact > Corpse > Salvage"
    plan: "3a-2"
  - verb: save
    typed: "spec 7.5"
  - verb: say
    typed: "say and the channels (spec 7.5)"
  - verb: scan
    home: "Interact > Look (long) > Look around > Scan"
    plan: "3b"
  - verb: search
    home: "Interact > Search"
    plan: "3a-2"
  - verb: sell
    home: "Interact > Shop > Sell"
    plan: "3a-2"
  - verb: set
    typed: "spec 7.5"
  - verb: setdesc
    typed: "spec 7.5"
  - verb: sethome
    typed: "a setting with named choices, rarely changed"
  - verb: shadow
    home: "More > Stealth > Shadow"
    plan: "3b"
  - verb: share
    typed: "an amount of gold (R13)"
  - verb: shout
    typed: "say and the channels (spec 7.5)"
  - verb: show
    typed: "showing an item to someone is rare and social"
  - verb: sit
    home: "More > Recover > Rest"
    plan: "3b"
  - verb: skills
    home: "More > Character > Skills"
    plan: "3b"
  - verb: sleep
    home: "More > Recover > Sleep"
    plan: "3b"
  - verb: sneak
    home: "More > Stealth > Sneak"
    plan: "3b"
  - verb: sort
    typed: "spec 7.5"
  - verb: spells
    typed: "Cast's own levels list the spells you know"
  - verb: stand
    home: "More > Recover > Stand"
    plan: "3b"
  - verb: start
    typed: "account creation only"
  - verb: stash
    panel: "4b"
  - verb: status
    home: "More > Character > Status"
    plan: "3b"
  - verb: steal
    home: "Interact > Steal"
    plan: "3a-2"
  - verb: stomp
    home: "Attack > special moves"
    plan: "3c"
  - verb: storage
    home: "Interact > Storage"
    plan: "3a-2"
  - verb: stow
    home: "Interact > Storage > Stow"
    plan: "3a-2"
  - verb: suggest
    typed: "bug, report, suggest and petition take free text (spec 7.5)"
  - verb: suicide
    typed: "spec 7.5"
  - verb: tailsweep
    home: "Attack > special moves"
    plan: "3c"
  - verb: talk
    home: "Interact > Talk"
    plan: "3a-2"
  - verb: target
    home: "Attack (in a fight the pick switches the target, D20)"
    plan: "3c"
  - verb: taunt
    home: "Cast > Rhetoric"
    plan: "3e"
  - verb: throttle
    home: "Attack > special moves"
    plan: "3c"
  - verb: throw
    home: "Attack > special moves"
    plan: "3c"
  - verb: time
    typed: "a reference line, rarely needed"
  - verb: title
    typed: "spec 7.5"
  - verb: track
    home: "Interact > Look (long) > Look around > Track"
    plan: "3b"
  - verb: track stop
    typed: "P25: Track is bare; stopping is typed"
  - verb: trade
    typed: "say and the channels (spec 7.5)"
  - verb: trash
    panel: "4b"
  - verb: trip
    home: "Attack > special moves"
    plan: "3c"
  - verb: tutorial
    home: "More > Help > Tutorial"
    plan: "3b"
  - verb: unhood
    home: "More > Stealth > Unhood"
    plan: "3b"
  - verb: unlock
    home: "Interact > Open (your key)"
    plan: "3a-2"
  - verb: use
    panel: "4b"
  - verb: venom-coat
    home: "Attack > special moves"
    plan: "3c"
  - verb: wake
    home: "More > Recover (posture row, P10)"
    plan: "3b"
  - verb: warcry
    home: "Cast > Rhetoric"
    plan: "3e"
  - verb: weather
    typed: "a reference line, rarely needed"
  - verb: whisper
    typed: "whisper and reply (spec 7.5); Comms replies by tap in plan 4a"
  - verb: zombieact
    typed: "the server's own command; never typed"
```

(176 rows: 166 player verbs, 10 subcommand forms; 37 pending 3b, 26 pending 3a-2, 22 pending 3c, 4 pending 3e, 1 built home, 13 panel, 73 typed only.)

- [ ] **Step 6: Run the tests**

Run: `go test ./modules/aicompanion/ -count=1` then `go test ./internal/guards/ -run TestTouchCoverage -count=1 -v 2>&1 | tail -15`
Expected: `ok`; both `TestTouchCoverage_` tests `PASS`. If the guard names a verb with no row, a module added a command since this plan was written: give it a row (decide its place or mark it typed only with a reason) and say so in the PR. Never delete a row to silence a stale-row finding without checking the command is really gone.

- [ ] **Step 7: Sabotage**

Delete the `- verb: weather` row and its `typed:` line from `coverage.yaml`. Run step 6's guard command: FAILS with `"weather" is a registered player command with no row`. Restore. Then copy `docs/superpowers/plans/completed/2026-11-22-moving-by-touch-2a-server.md` to `docs/superpowers/plans/completed/zz-touch-command-bar-3e-probe.md` with `cp`, run the guard: it FAILS naming the four `3e` rows; delete the copy (`rm docs/superpowers/plans/completed/zz-touch-command-bar-3e-probe.md`) and re-run: `PASS`.

- [ ] **Step 8: Guards, packages, commit**

Run: `go test ./internal/plugins/ ./modules/aicompanion/ ./internal/guards/ . -count=1`. Expected: `ok` each (the command parity guard is unchanged: nothing was registered).

```bash
git add internal/buttons/coverage.yaml internal/plugins/plugins.go modules/aicompanion/aicompanion.go modules/aicompanion/player_commands_test.go internal/guards/touch_coverage_guard_test.go
git commit -F - <<'EOF'
feat(buttons): the touch coverage table and guard 2 (#779 P12, P20)

internal/buttons/coverage.yaml homes, panels or types every registered
player verb, modules included; pending rows name their touch plan and fail
once it is completed. plugins.PendingUserCommands and
aicompanion.PlayerCommandNames let the guard see module commands without
registering them.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 14: Docs: `context.md` sweep and `docs/README.md`

**Files:**
- Modify (Write, whole file): `internal/buttons/context.md`
- Modify: `modules/gmcp/context.md`, `internal/actions/context.md`, `internal/rooms/context.md`, `internal/users/context.md`, `internal/connections/context.md`, `internal/usercommands/context.md`, `internal/events/context.md`, `internal/plugins/context.md`, `modules/aicompanion/context.md`, `internal/guards/context.md`, `docs/README.md`

- [ ] **Step 1: Rewrite `internal/buttons/context.md`**

Replace it with the Write tool:

```markdown
# buttons: Package Documentation

## Overview

The server side of the touch controls' buttons (#781, touch arc spec 2, then
#779, spec 3). The client never builds a command: the server gives each
button an opaque id, the client sends back only the id, and the server turns
it into the line the player would have typed. Spec 2 built movement; plan
3a-1 grew the package to every kind of button, with no player-visible button
of its own: later plans register providers.

## Movement ids (`buttons.go`)

- `FixedIds()`: the six T directions' ids (`m1` north, `m2` south, `m3`
  east, `m4` west, `m5` up, `m6` down). The same in every room and for every
  player (owner ruling 8); the only ids the dark offers.
- `MovementIds(userId, room, known)`: each known exit's id by name; a T
  direction gets its fixed id, any other exit a per-room id (`x` and 8 hex
  digits from `util.RandomHex`) issued to that player for that room. A resend
  in the same room keeps the ids of exits still known.
- `Resolve(userId, roomId, id)`: a fixed id is its bare direction in any
  room; a per-room id is `go <exit>` only in the room it was issued for.
- `Forget(userId)`: drop everything (despawn): movement ids, dark marks and
  every id below.

## Dark marks (`darkmarks.go`)

`RecordDarkMark`, `DarkMarks`, `ClearDarkMarks`, `MarkWall`, `MarkLocked`:
the T directions tried in the dark (ruling 4); `Room.Info` sends them.

## Wire shapes (`protocol.go`)

`Button{id, cell, label, aria, icon, kind, home, dim, long, opens,
longOpens}`, `Top{state, top, reset}` (`Char.Buttons`) and `Level{seq,
parent, back, items, more, stay, state, room}` (`Char.Button.Level`). States
`StatePrompt`, `StateDialogue`, `StateCombat`, `StateAsleep`, `StateFree`;
kinds `KindMove`, `KindCommand`, `KindOtherExits`, `KindBack`, `KindMore`
(the client's paging); homes `HomeFixed`, `HomeShortcut`.

## Every other id (`ids.go`)

Every non-movement id is `b` and 8 random hex digits (`IsButtonId`), per
player, held in one record per player beside the movement ids under the
package's one mutex.

- `RoleId(userId, role)`: a fixed button's id for the session (the five
  `Roles` and `CellOtherExits`); its line is resolved at press time.
- `ShortcutId(userId, cell, key)`: a shortcut cell's content id; new content
  gets a new id and the old one is stale, so a late press never runs as the
  new content.
- Level ids: issued by `Open` (below) for the one open level, each bound to
  its item's object (`Item.Ref`) and the room and state.
- `IssueMenu(userId, owner, answers)` and `ResolveMenu(userId, id)`: ids for
  one menu or prompt question, bound to its object by identity (pass the
  pointer, such as `prompt.Question.Menu`, P29); issuing replaces the last
  menu's ids. Plan 3f wires them into `world.processInput`; until then a
  press on one is stale.
- `Site(userId, id)`: names the button an id stands for in a form that
  outlives the id (a role by slot, a shortcut by cell and content, a level
  item by its level's descriptor and item key, Back by its level's
  descriptor), "" for an id not held. Level ids are new on every build, so
  `modules/gmcp` keys its provider failure record by this, not by the id.

## Layouts and state (`layout.go`, `state.go`)

`GridOf(deck)` is `GridUpright` (2 by 6), `GridWide` (2 by more than 6),
`GridSideways` (5 by 3) or `GridNone` (no deck, a hidden deck, any other
shape). `CellIndex(deck, name)` places a named cell (`CellUp` .. `CellEast`,
`CellOtherExits`, the five roles, `CellShortcut1`, `CellShortcut2` sideways
only) row-major, 0-based, never on a reserved cell. `StateOf(u)` picks the
state in D25's order: prompt, dialogue (a game menu), combat, asleep, free.
`ShortcutKinds` is the closed list of shortcut providers.

## Providers (`provider.go`, `context.go`)

`Provider{Slot, Kind, Face, Line, Level}` fills one slot: a role (no kind)
or a shortcut cell (a kind from `ShortcutKinds`). `Register` at init panics
on a wiring mistake; `RegisterForTest` returns its cleanup; `Providers`
lists them; `FuncProvider` builds one from functions. `Face` is what a cell
shows (a shortcut's `Key` names its content; `Dim` never reads per-round
busy state, P19); `LevelFace{Items, Stay}` is a level; `Item` is one level
button bound to `Ref` at `Need` (`messaging.SightFull` for a named-only
action such as Talk); an item brought forward (`Home` shortcut, P11) names
its `Kind` from `ShortcutKinds` (D7's Hint item is `hint`), any other item
names none, and a level breaking that panics as it builds (`checkItem`, a
provider bug that gmcp's `containButtons` contains; `Kind` is never sent).
`Descriptor{Slot, Long, Path, Titles}` names a level;
`MaxDepth` is 3 (R10). `Context{User, Room, State, Deck}` reads sight and
`actions.VisibleHere` once per build; `NewContext` takes the deck from the
player's connection; `Fresh` re-reads state with nothing cached.

## The top level (`top.go`)

`BuildTop(ctx)`: the T (fixed ids, dim with no known deck exit that way,
never in the dark) and the other-exits cell (a role id, dim with no other
exit) in the states that move, then each role and shortcut cell a provider
fills. With no provider only the movement cells show. `Room.Info` stays the
source of the T's states and of the other-exits list. `Signature(top)` is
what the watcher compares; it keeps the ids (an id changes only with its
content).

## Levels and presses (`level.go`, `walk.go`)

- `Open(ctx, id, seq, long)`: a tap on a button that opens, a long press on
  one that opens on a long press, an item that opens, or Back; it replaces
  the open level and answers a `Level` echoing `seq`, or `Reset`. Back exists
  from the second level and rebuilds its parent from the descriptor; a
  parent that no longer applies answers `Reset` (P4). Past `MaxDepth`:
  `Reset`.
- Items keep their cells per level while the player stays in the room and
  state, so one creature arriving or leaving moves no other item; `more` is
  set when the list runs past the cells the level owns.
- `Press(ctx, id, long)`: a role or shortcut resolves through its provider
  (a shortcut whose content changed is stale); a level item is checked
  against its level (still open, same room and state) and its object (here,
  seen at its `Need`). A long press on a button without `long` is a tap; a
  press on a button that opens is stale.
- `ExpireLevel`, `OpenLevelState`: a room, state or deck change drops the
  level and its cells; the caller sends `reset` (P2).
- `NoteStay`, `RefreshStay`: a press in a `stay` level is noted when queued
  and the level is rebuilt, with its first `seq` and `parent`, once the
  line has run (`events.ButtonLineDone`, P1).
- `Walk(ctx, visit)`: every button with its root tree (`RootT` for
  movement), level and item, and a `Press` against a fresh context; for the
  guards.

## The coverage table (`coverage.yaml`)

Spec 7.5 and guard 2: every registered player verb, modules included, with
its home (and the pending touch plan), its step 4 panel, or why it is typed
only. Held by `internal/guards/touch_coverage_guard_test.go`.

## State

In memory, guarded by one mutex (the provider registry by its own), per
session: not living state (`dogmud-persistence`). A restart or a logout
forgets everything.

## Callers

`modules/gmcp`: `gmcp.Room.go` (movement ids and marks into `Room.Info`,
`Forget` on despawn), `gmcp.RoomExitsWatch.go`, `gmcp.Buttons.go`
(`Char.Buttons` watcher, resets, deck change, `stay` refresh),
`gmcp.ButtonPress.go` (presses and `Char.Button.Open`);
`internal/usercommands/go.go` (dark marks). Guards: this package's
`level_test.go` (guard 4) and `sight_guard_test.go` (guard 5),
`internal/usercommands/button_roundtrip_test.go` (guard 1),
`button_home_guard_test.go` (guard 6), `modules/gmcp/gmcp.ButtonsCost_test.go`
(guard 9).
```

- [ ] **Step 2: The other `context.md` files**

`modules/gmcp/context.md`. Edit, old:

```markdown
| `gmcp.ButtonPress.go` | `Char.Button.Press` (inbound) | `pressButton`: a touch button id run as typed input; see "Char.Button.Press" above |
```

New:

```markdown
| `gmcp.ButtonPress.go` | `Char.Button.Press`, `Char.Button.Open` (inbound) | `pressButton` / `pressButtonAs`: a touch button id (and long flag) run as typed input; `openButton`: a level; see "Char.Button.Press" and "Char.Buttons" |
| `gmcp.Buttons.go` | `Char.Buttons`, `Char.Button.Level` | The touch deck's top level, sent on change to deck connections, and levels; see "Char.Buttons" |
```

Edit, old:

```markdown
and alone when the player types the phrase |
```

New:

```markdown
and alone when the player types the phrase. It may also carry `deck {rows, cols, reserved, touch, cellChars}` (#779), stored per connection through `users.StoreReportedDeck` (cleaned and clamped, written only on a change); a change expires any open level and sends `Char.Buttons` with reset for the new grid (`buttonsDeckChanged`) |
```

Edit, old:

```markdown
prompt question. Guard 1 (round trip) for movement ids, destination included,
is `internal/usercommands/button_roundtrip_test.go`.

## Char.Input.Done: a typed line is finished (`gmcp.InputDone.go`, web client plan 6)
```

New:

```markdown
prompt question. Guard 1 (round trip) for movement ids, destination included,
is `internal/usercommands/button_roundtrip_test.go`.

Since touch plan 3a-1 (#779) the payload may carry `long`, and an id that is
not a movement id resolves through `buttons.Press` (`pressButtonAs`): a
role through its provider, a shortcut only while it shows the content its id
was issued for, a level item only while its level is open in the same room
and state and its object is still seen. A press in a level that stays open
is noted (`buttons.NoteStay`). A stale id of any kind also sends a deck
connection `Char.Buttons` with reset (`stalePress`).

## Char.Buttons and Char.Button.Level (`gmcp.Buttons.go`, `gmcp.ButtonPress.go`, #779)

The touch deck's protocol, server side (touch arc spec 3, section 6). Only a
deck connection gets these (`deckConnection`): a web client whose
`Client.Display` deck shows in a shape `buttons.GridOf` knows. Telnet,
Mudlet and the AI port get nothing new.

- `Char.Buttons {state, top, reset}` is `buttons.BuildTop`. A once-a-round
  check (`buttonsWatchHandler`) sends it only when `buttons.Signature`
  differs from the last one sent (`lastSentButtons`), so idle rounds send
  nothing (guard 9: at most three sends in ten fixture fight rounds, and the
  per-round build at most twice the `Room.Info` check's cost,
  `gmcp.ButtonsCost_test.go`). It goes out at once with `reset` when an open
  level expires: a state change (the round check), a room change
  (`buttonsRoomChangeHandler`), a new deck (`buttonsDeckChanged`) or a stale
  press. `GMCPButtonsUpdate{UserId, Reset}` is the queued request; a reset
  keys apart from a plain update.
- `Char.Button.Open {id, seq, long}` is on the MainWorker list
  (`GMCPCharOp`); `openButton` answers every one, with a
  `Char.Button.Level {seq, parent, back, items, more, stay, state, room}`
  echoing `seq` or with `Char.Buttons` reset (`sendLevel`). It spends nothing
  from the AI port's budget.
- A `stay` level is rebuilt, with its first `seq`, when
  `events.ButtonLineDone` says a noted press has run
  (`buttonLineDoneHandler`, P1).
- `forgetSentButtons` on despawn (`buttonsDespawnHandler`).
- No production provider is registered yet: with none, `Char.Buttons`
  carries the T and the other-exits cell in the free state, the T asleep,
  and nothing in a fight, a prompt or a talk.

## Char.Input.Done: a typed line is finished (`gmcp.InputDone.go`, web client plan 6)
```

`internal/actions/context.md`. Edit, old:

```markdown
- **`AimBySight(viewer, selfUserId, room, name, verb) (string, string)`**
```

New:

```markdown
- **`VisibleHere(viewer, room) Visible`** (`visible_here.go`, #779 D18): what
  a player can see in a room, built from `messaging.ParticipantSight` (the
  light rule `look` reads; the dark shows nothing) and `aimFigures`' hiding
  rule, with `look`'s ground rules for items (valid, not a fixture),
  containers (`ContainerVisibleTo`, sorted by name) and corpses (`NameAt`).
  Each `VisibleThing{Kind, Ref, Name, Sight}` carries its id form (`@N`,
  `#N`, `!<ItemId>:<uuid>`, `corpse!<serial>`, a container's name) and
  whether it is named (`SightFull`) or a shape. `Visible.Find(ref)` and
  `Visible.Sees(ref, need)`; the touch buttons check each level item with it
  at press time.
- **`AimBySight(viewer, selfUserId, room, name, verb) (string, string)`**
```

`internal/rooms/context.md`. Edit, old:

```markdown
- **One assess per player (#617):** `Corpse.AssessedBy` lists the user ids
```

New:

```markdown
- **Corpse serials (#779 D16):** `AddCorpse` gives each corpse the next
  `Corpse.Serial` from a process-wide counter (never saved, as corpses are
  not). `Corpse.ShorthandId()` is the id form `corpse!<serial>`
  (`CorpseRefPrefix`), which `FindCorpseIndex` reads first: one corpse in this
  room or none, at every sight, through another corpse's removal by slice
  index. Any text starting `corpse!` is the id form; a bad serial names
  nothing.
- **One assess per player (#617):** `Corpse.AssessedBy` lists the user ids
```

`internal/users/context.md`. Edit, old:

```markdown
Before login there is no user, so `LoginWrapWidth(id) int` gives the width
```

New:

```markdown
`StoreReportedDeck(id, deck) bool` (`deck.go`, #779) stores a web client's
touch deck (`connections.DeckReport`) on its connection: rows clamped to
1..`MaxDeckRows`, columns to 1..`MaxDeckCols`, characters per cell line to
0..`MaxCellChars`, reserved cells kept once when on the grid, sorted. It
writes and reports true only when the deck changed.

Before login there is no user, so `LoginWrapWidth(id) int` gives the width
```

`internal/connections/context.md`. Edit, old:

```markdown
    TermTypeLast      string         // Latest terminal type reply; a repeat ends the MTTS cycle
}

type DisplaySettings struct {
    ScreenWidth  uint32 // Terminal width (default: 80)
    ScreenHeight uint32 // Terminal height (default: 24)
}
```

New:

```markdown
    TermTypeLast      string         // Latest terminal type reply; a repeat ends the MTTS cycle
    NAWSReported      bool           // A telnet client sent its window size by NAWS
    Deck              DeckReport     // The touch deck a web client reported (#779)
}

type DisplaySettings struct {
    ScreenWidth  uint32 // Terminal width (default: 80)
    ScreenHeight uint32 // Terminal height (default: 24)
}

// DeckReport is Client.Display's deck; DeckReport.Equal compares two.
type DeckReport struct {
    Reported  bool  // a deck was reported on this connection
    Rows      int
    Cols      int
    Reserved  []int // cells the client keeps (row-major, 0-based), sorted
    Touch     bool  // the touch controls are showing
    CellChars int   // characters on one cell line; 0 when not said
}
```

`internal/usercommands/context.md`. Edit, old:

```markdown
  `Char.Automation` and the web automation panel stays in sync.

#### **Interaction verbs: look and search (`usercommands.go`, `skill.search.go`; #375 phase 3a)**
```

New:

```markdown
  `Char.Automation` and the web automation panel stays in sync.
- **Touch presses skip player aliases** (#779): `commandAliasFor(user,
  flags)` is the alias lookup `TryCommand` expands with; a line carrying
  `events.CmdButton` gets none, so a player's alias named like a button's
  verb never runs from a tap (system aliases still apply).
  `isKnownButtonLine` is the guards' twin of `isKnownCommandLine`; both call
  `knownLine`. Guards 1 and 6 of the touch arc live in
  `button_roundtrip_test.go` and `button_home_guard_test.go`.

#### **Interaction verbs: look and search (`usercommands.go`, `skill.search.go`; #375 phase 3a)**
```

`internal/events/context.md`. Edit, old:

```markdown
shaped like `DrainQueuedNpcMarkersChangedForTest`.

### Talk Next-Offer Event (#375 phase 2)
```

New:

```markdown
shaped like `DrainQueuedNpcMarkersChangedForTest`.

### Button Line Done Event (#779)

`buttons.go` holds `ButtonLineDone{UserId}`: `world.processInput` defers it
for every line carrying `CmdButton`, on every return, so it is queued once
the press has been handled. `modules/gmcp` rebuilds a touch level that stays
open (`stay`) from what the command left (touch arc spec 3, P1). Default
priority.

### Talk Next-Offer Event (#375 phase 2)
```

`internal/plugins/context.md`. Edit, old:

```markdown
func Load(dataFilesPath string)
```

New:

```markdown
func Load(dataFilesPath string)
func PendingUserCommands() map[string]usercommands.CommandAccess // every plugin's user commands, unregistered (the touch coverage guard)
```

`modules/aicompanion/context.md`. Edit, old:

```markdown
  rather than filling in behind it. See docs/aicompanion/settings.md.

## Locking
```

New:

```markdown
  rather than filling in behind it. See docs/aicompanion/settings.md.
- **Player commands** (`aicompanion.go`): `playerCommands` is the one list of
  the seven `companion-*` commands, which `registerCommands` registers from
  `onLoad` when the module is on; `PlayerCommandNames()` names them without
  registering, for the touch coverage guard (`internal/guards`).

## Locking
```

`internal/guards/context.md`. Edit, old:

```markdown
## What lives here

- **Source-scan guards.**
```

New:

```markdown
## What lives here

- **Touch coverage** (`touch_coverage_guard_test.go`, #779 guard 2): every
  registered player command, modules included (read through
  `plugins.PendingUserCommands` and `aicompanion.PlayerCommandNames`, never
  registered), has exactly one row in `internal/buttons/coverage.yaml`: a
  home (with its pending touch plan, which fails once that plan's file is in
  `plans/completed`), a step 4 panel, or a typed-only reason. A can-fail test
  plants each fault.
- **Source-scan guards.**
```

- [ ] **Step 3: `docs/README.md`**

Edit, old:

```markdown
| [`../internal/buttons/context.md`](../internal/buttons/context.md) | The touch buttons' server side (#781, the first slice of the button protocol): fixed ids for the six T directions, per-room ids for other exits issued to one player for one room, `Resolve` (stale ids refused), and dark marks; in memory, per session. Files `buttons.go`, `darkmarks.go` and their tests |
```

New:

```markdown
| [`../internal/buttons/context.md`](../internal/buttons/context.md) | The touch buttons' server side (#781, then #779 plan 3a-1): movement ids and dark marks; every other kind of id (role, shortcut content, level item, Back, menu); the upright, wide and sideways layouts; `StateOf`; the provider registry; `BuildTop` and `Signature`; `Open`, `Press`, stable cells, `stay` and expiry; `Walk` for the guards. Files `buttons.go`, `darkmarks.go`, `protocol.go`, `ids.go`, `layout.go`, `state.go`, `context.go`, `provider.go`, `top.go`, `level.go`, `walk.go` and their tests (`level_test.go` is guard 4, `sight_guard_test.go` guard 5) |
| [`../internal/buttons/coverage.yaml`](../internal/buttons/coverage.yaml) | #779 spec 7.5: every registered player command and its place on the touch deck (home and pending plan, step 4 panel, or typed only with a reason); held by `internal/guards/touch_coverage_guard_test.go` (guard 2) |
| [`../internal/guards/touch_coverage_guard_test.go`](../internal/guards/touch_coverage_guard_test.go) | #779 guard 2: each registered player command, modules included, has one coverage row; pending rows fail once their plan is completed; a can-fail test plants each fault |
| [`../internal/actions/visible_here.go`](../internal/actions/visible_here.go) | #779 D18: `VisibleHere`, what a player can see in a room with its sight level, from `look`'s light rule and `aimFigures`' hiding rule; tests in `visible_here_test.go` |
| [`../internal/rooms/corpse_serial_test.go`](../internal/rooms/corpse_serial_test.go) | #779 D16: corpse serials and the `corpse!<serial>` id form through a removal by index |
| [`../internal/users/deck.go`](../internal/users/deck.go) | #779: `StoreReportedDeck`, the touch deck a web client reports, cleaned and stored per connection; tests in `deck_test.go` |
| [`../internal/events/buttons.go`](../internal/events/buttons.go) | #779 P1: `events.ButtonLineDone`, queued after a touch press has run |
| [`../world_button_line_done_test.go`](../world_button_line_done_test.go) | #779 P1: `processInput` defers `ButtonLineDone` for a press, before any return |
| [`../internal/usercommands/button_alias_test.go`](../internal/usercommands/button_alias_test.go) | #779: a touch press skips the player's aliases; `isKnownButtonLine` |
| [`../internal/usercommands/button_home_guard_test.go`](../internal/usercommands/button_home_guard_test.go) | #779 guard 6: each command under exactly one fixed button's tree; the closed list of shortcut kinds |
| [`../modules/gmcp/gmcp.Buttons.go`](../modules/gmcp/gmcp.Buttons.go) | #779: `Char.Buttons` sent on change to deck connections, reset on a state, room or deck change, and the `stay` refresh; tests in `gmcp.Buttons_test.go` |
| [`../modules/gmcp/gmcp.ButtonOpen_test.go`](../modules/gmcp/gmcp.ButtonOpen_test.go) | #779: `Char.Button.Open` answered with a level echoing its seq or a reset; role, long, shortcut and level presses; the `stay` refresh |
| [`../modules/gmcp/gmcp.ButtonsCost_test.go`](../modules/gmcp/gmcp.ButtonsCost_test.go) | #779 guard 9: at most three `Char.Buttons` sends in ten fixture fight rounds, a can-fail case, and the per-round build at most twice the `Room.Info` check's cost |
| [`../modules/gmcp/gmcp_client_display_deck_test.go`](../modules/gmcp/gmcp_client_display_deck_test.go) | #779: `Client.Display`'s `deck` read and stored for websockets only |
| [`../modules/aicompanion/player_commands_test.go`](../modules/aicompanion/player_commands_test.go) | #779: `PlayerCommandNames`, the seven `companion-*` commands, for the touch coverage guard |
```

Edit, old (the start of the 2c plan's row; it is unique):

```markdown
| [`superpowers/plans/2026-11-27-moving-by-touch-2c-map-and-menu.md`]
```

New:

```markdown
| [`superpowers/plans/2026-11-27-touch-command-bar-3a1-server.md`](superpowers/plans/2026-11-27-touch-command-bar-3a1-server.md) | Touch arc plan 3a-1 (#779), the command bar's server groundwork with no player-visible button: every kind of button id, layouts as data, providers, `Char.Buttons` sent on change, `Char.Button.Open` and `Char.Button.Level`, the press-time object check, `stay` (P1), resets (P2), the deck in `Client.Display`, `VisibleHere` (D18), corpse serials (D16), presses skip aliases, the coverage table, guards 1, 2, 4, 5, 6 and 9 |
| [`superpowers/plans/2026-11-27-moving-by-touch-2c-map-and-menu.md`]
```

- [ ] **Step 4: Check the docs and commit**

Run: `python tools/context_md_audit.py 2>&1 | head -4` and `python tools/context_md_audit.py internal/buttons modules/gmcp internal/actions internal/rooms internal/users internal/connections internal/usercommands internal/events internal/plugins modules/aicompanion 2>&1 | tail -5`
Expected: `packages with phantom symbols: 13` and `total phantom symbols: 25` (the master baseline, F49); none of the listed packages appears.

```bash
git add internal/buttons/context.md modules/gmcp/context.md internal/actions/context.md internal/rooms/context.md internal/users/context.md internal/connections/context.md internal/usercommands/context.md internal/events/context.md internal/plugins/context.md modules/aicompanion/context.md internal/guards/context.md docs/README.md
git commit -F - <<'EOF'
docs: touch arc plan 3a-1 context.md sweep and README rows (#779)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 15: Full gate

- [ ] **Step 1: gofmt**

Run: `gofmt -l internal/ modules/ *.go`
Expected: no output. For any file listed, run `gofmt -d <file>` and apply the change with the Edit tool.

- [ ] **Step 2: Build and the whole suite**

Run: `go build ./... && go test ./... -count=1 2>&1 | tail -40`
Expected: every package `ok` or `no test files` (the known Windows-only `internal/rooms` failures `TestDeleteZone_RemovesEveryTree` and `TestRenameZone_MovesRewritesAndRekeys` are not this plan's; remove any `ziggurat_test_zone/` or `rename_probe_zone/` folder they leave under `_datafiles/world/dogmud/rooms/`).

- [ ] **Step 3: Lint at CI's pin**

Run: `bash tools/lint.sh`
Expected: `0 issues.`

- [ ] **Step 4: JavaScript**

No `.js` file changed in this plan: confirm with `git diff --name-only master...HEAD -- '*.js'` (expected: no output). The JS job is not needed.

- [ ] **Step 5: Boot smoke**

Run: `DOGMUD_BOOT_SMOKE=1 go test . -run TestSmoke -count=1`
Expected: `ok`.

- [ ] **Step 6: The context audit against master**

Run: `python tools/context_md_audit.py 2>&1 | head -4`
Expected: `packages checked: 156` (or more if a package was added; this plan adds none), `packages with phantom symbols: 13`, `total phantom symbols: 25`, the same as master (F49).

---

### Task 16: PR

- [ ] **Step 1: Re-run the gate if anything changed since Task 15** (its steps 1 to 6).

- [ ] **Step 2: Review**

Run the `superpowers:requesting-code-review` skill on the branch against `master` (a fresh reviewer, given the spec and this plan, not this plan's conclusions). Fix what it finds that is real; record what you decline and why in the PR body.

- [ ] **Step 3: Push and open the PR**

Write `"$S/pr-body.md"` with the Write tool: a summary of Tasks 1 to 13; the guard 9 ratio from Task 11; "Nothing player-visible: no production provider is registered and no client renders `Char.Buttons` yet (plan 3a-2)"; the spec corrections table from this plan; the line `Part of #779`; never a closing keyword; and the attribution line `🤖 Generated with [Claude Code](https://claude.com/claude-code)`.

```bash
git push -u origin feature/779-touch-command-bar-3a1
gh pr create --repo pruuk/DOGMud --base master --head feature/779-touch-command-bar-3a1 --title "Touch arc 3a-1: the command bar's server groundwork (#779)" --body-file "$S/pr-body.md"
```

Confirm the URL `gh` prints says `pruuk/DOGMud`.

- [ ] **Step 4: Watch the checks**

Run: `gh pr checks <n> --repo pruuk/DOGMud --watch`. On a red run: `gh run view <id> --repo pruuk/DOGMud --log-failed`, fix, push, watch again.

- [ ] **Step 5: Merge**

Once the checks are green and the review is addressed: `gh pr merge <n> --repo pruuk/DOGMud --merge`. No S21 check: this is a groundwork slice with nothing a player can see (owner rule). Comment on #779 with what landed and what 3a-2 picks up (the "Handed to 3a-2" list below); do not close it. The owner deploys.

---

## Handed to 3a-2

Plan 3a-2 builds what a player sees. From the spec's 3a and section 15, these were left to it:

- **The client:** reporting `Client.Display.deck {rows, cols, reserved, touch, cellChars}` (and re-sending it on a reconnect before `Char.Buttons`, D40); rendering `Char.Buttons` and `Char.Button.Level`; the client behaviour table of section 6 (one Open outstanding, the 2 s timeout, matching `seq`, the 500 ms hold, `stay`, the keyboard rule); dropping a Level whose `state` or `room` no longer match (P2 client); P3 (the timeout clears the outstanding `seq`; any other press cancels the Open); P5 (paging as `kind: page`, a client split of the full list using each item's `cell`); P6 (dimmed buttons press and are refused as typed, except under `mode: dead`); P7 client (a rotation goes to the top; the server half, reset on a new deck, is built); P8 (sideways row 5 as the shortcut row); P18 client (ellipsis as the fallback) and the server's label shortening, which needs the first real labels and `Deck.CellChars`; D12 (long press through `longpress.js`, patch in place while a finger is down); the 5x3 sideways column (R19, D37); the Map tab and Health's Y rendering the same top-level ids (P11 client). A `reset` (Char.Buttons with reset) clears the outstanding Open: the server answers a stale or broken Open with the merged reset, and a client that kept the Open outstanding would ignore taps for up to 2 s.
- **Interact (7.1) and its providers**, registered through `buttons.Register`, replacing this plan's test probes in guards 1, 4, 5 and 6 with the spec's full fixture list (an NPC room, a fight with two foes, a forge, a Walking Chrysalis enchanter, a shop with two merchants, a bank, a player corpse, a party, a thief, a forage biome, a storage room, an asleep player, a three-item floor pressed twice in a `stay` level); P13 (a Container row or typed only); P14 (Craft's line); P16 (a sleeping keeper's shop); P25; the 25 coverage rows pending `3a-2`.
- **D19** (duplicate labels): count perceived creatures only, by extracting the `look` roster's count (`roomdetails.go:263-307`) into one helper both use; never `GetMobDuplicateIndex`, which numbers hidden mobs (correction above).
- **D30** (screen readers): a button with a long action folds its long level into its tap's level; the long-press actions become labelled items.
- **P24**: what the interim shows for buttons whose data comes later (Hint and Look around before 3b, the corpse trigger and dropped buffs before 3g, Taunt before 3e), and what the client shows in the prompt and dialogue states, whose top is empty until 3f.
- **P28**: guard additions (rotation, an item crossing a page boundary, a blinded player, a corpse below full sight, container contents, an invisible creature, the late-Level and state-change races; the finger-down patch device-checked on #834).
- **Guards 7 and 8** (touch targets and client behaviour, jstests).
- **From the Task 2 review (2026-11-27):** `look` skips a mob whose `Character.RoomId` differs from the room (`roomdetails.go:270, 285`), while `aimFigures`, and so `VisibleHere`, does not; `look` also moves charmed mobs to the end and lists the viewer's pet. If Interact's cell order should mirror `look`, 3a-2 settles both, and fixes the stale-room gap in `aimFigures` for every caller.
- **From the Task 1 review (2026-11-27):** salvage and the AI companion now name corpses by serial; 3a-2's Salvage and Loot buttons send `corpse!<serial>`.
- **From the final review (2026-11-28), the press-time object check:** `buttons.Press` checks a level item's object (`Item.Ref` at `Item.Need`) but trusts a role's or a shortcut's `Provider.Line`, which has no ref to check (`internal/buttons/level.go`, the `entryRole, entryShortcut` case). The Provider contract (its `Line` doc comment and `internal/buttons/context.md`) says `Line` owes the check itself (spec section 6: "resolve their line at press time with the press-time object check"). Interact and every role or shortcut provider owe it, and a guard should probe it: a provider whose line names an object that has left or gone unseen since the face was built must answer stale.
- **From the final review (2026-11-28), `Level.More` and the client's Back:** `More` counts only the server's Back (`ownedCells`, `internal/buttons/level.go`). On a first level the client-local Back (P4) also takes a cell (spec section 7; 2b's `touchdeck.js:276` computes `var more = model.others.length > room - 1`), so 12 items on a 12-cell upright deck say `more: false` though they need 13 cells. 3a-2 settles whether the server counts the client's Back or the client recomputes `more`; `TestLevels_MoreWhenTheListRunsPastTheDeck` pins today's rule.
- **For plan 3f, from the final review (2026-11-28):** a touch press's line reaches `RouteMenuInput` as typing does, so if a line queued ahead of the press opened a game menu, the press goes to that menu (an unrecognised line closes it and runs as a command). Section 6's menu-object check (`events.Input` carrying the menu object, checked before `RouteMenuInput`) is 3f's; the comment in `world.processInput` says so.

---

## Self-review

**Spec coverage (every 3a-1 item to its task).**

| 3a-1 item (owner's list and spec) | Task |
|---|---|
| `internal/buttons` grows to every kind: opaque `b` + 8 hex ids, per player | 5 |
| Role ids for the five fixed buttons (and the other-exits cell, A19) | 5, 6 |
| Shortcut content ids that change with their content | 5, 6 |
| Level ids bound to the object and the room, checked at press time | 5, 7 |
| Level chain descriptors for Back; Back from a parent that no longer applies resets (P4) | 5, 7 |
| The `stay` flag; the fresh Level after the command ran, with the parent's `seq` (P1) | 7, 8, 9, 10 |
| Dialogue and prompt ids bound to their menu object (plumbing only) | 5 |
| `Char.Buttons {state, top, reset}`, `Char.Button.Level {seq, parent, back, items, more, stay}` (+ `state`, `room`, P2), `Char.Button.Open {id, seq, long}`, `Char.Button.Press {id, long}` | 5, 9, 10 |
| A provider interface later plans register into | 5 |
| The state picker (prompt, dialogue, combat, asleep, free; D25) | 5 |
| The top-level watcher: content signature, sends only on change, only to deck connections | 9 |
| `reset` on stale; reset when a level the client may show expires (room, state, deck; P2, P7 server half) | 9, 10 |
| What `Char.Buttons` sends with no providers (A1) | 6 |
| `Client.Display.deck {rows, cols, reserved, touch}` per connection, plus characters per cell line (P18 field) | 3, 9 |
| `actions.VisibleHere(viewer, room) Visible` with sight levels (D18), from `look`'s light rule and `aimFigures`' hiding rule | 2 |
| Corpse serials: `Corpse.Serial` in `AddCorpse`, `corpse!<serial>` first in `FindCorpseIndex` (D16); P15 deferred (A13) | 1 |
| Presses skip player aliases (`CmdButton` in `TryCommand`) | 4 |
| The coverage table (7.5), modules included, typed-only lines the spec decides, the rest pending with their plan (P12) | 13 |
| Guard 1 (round trip, P20: lines run and succeed; menu ids refused at question 2) | 5, 12 |
| Guard 2 (coverage; pending lines fail once their plan is completed, P20) | 13 |
| Guard 4 (menu shape: three levels, Back placement, same cell when a creature comes or goes) | 7 |
| Guard 5 (sight: hidden creature, dark, sneaking and shadowing player, hidden exit, unseen item, merchant in the dark, NPC as a shape) | 7 |
| Guard 6 (one home; shortcut only from the closed list; P11 shortcut items ignored) | 5, 12 |
| Guard 9 (no sends across idle rounds; at most 3 per 10 fight rounds, P19; build at most twice `Room.Info`'s) | 9, 11 |
| P3 server half (every Open answered: a Level or a reset) | 10 |
| Balance numbers in `config.yaml` | none in this plan (A17) |
| Each package's `context.md`; new files in `docs/README.md` | 14 |
| Gate and PR | 15, 16 |

Gaps, said plainly: guard 4's "paging keeps Leave's cell" belongs to 3f's talk list; guard 1's talk-list and card fixtures belong to 3f; the fixture-item exclusion in `VisibleHere` is `look`'s own rule (`IsFixture`) and has no test here, because a light fixture in a fixture room changes the light the other cases depend on.

**Placeholder scan.** Searched the plan for "TBD", "TODO", "similar to", "as above", "fill in", "etc.": none in a step. Every code step gives the code; every command gives its expected output. `$S` is the session scratchpad, named in the rules.

**Type consistency.** `buttons.Button`, `Top`, `Level`; `Grid`, `GridOf(connections.DeckReport) Grid`, `CellIndex(deck, name) (int, bool)`, `cellShown(state, cell) bool`; `RoleId(userId int, role string) string`, `ShortcutId(userId int, cell, key string) string`, `dropShortcut`, `IssueMenu(userId int, owner any, answers []string) []string`, `ResolveMenu(userId int, id string) (any, string, bool)`, `IsButtonId(string) bool`, `lookup(userId int, id string) entry`; `Face`, `Item`, `LevelFace`, `Descriptor{Slot, Long, Path, Titles}`, `MaxDepth`, `Provider{Slot, Kind, Face, Line, Level}`, `FuncProvider{SlotName, KindName, FaceFunc, LineFunc, LevelFunc}`, `Register`, `RegisterForTest(p) func()`, `Providers() map[string]Provider`; `Context{User, Room, State, Deck}`, `NewContext(u, room) *Context`, `(*Context).Fresh`, `Sight`, `Visible`; `StateOf(*users.UserRecord) string`; `BuildTop(*Context) Top`, `Signature(Top) string`; `OpenResult{Level, Reset}`, `Open(ctx, id string, seq int, long bool) OpenResult`, `PressResult{Line, OK, Stay}`, `Press(ctx, id string, long bool) PressResult`, `ExpireLevel(int) bool`, `OpenLevelState(int) (string, bool)`, `NoteStay(int)`, `RefreshStay(*Context) (OpenResult, bool)`; `Visit{Root, RootHome, Depth, Button, Level, Item, Press}`, `RootT`, `Walk(ctx, func(Visit))`. `actions.VisibleKind`, `VisibleThing{Kind, Ref, Name, Sight}`, `Visible{Sight, Things}`, `Find`, `Sees`, `VisibleHere(*users.UserRecord, *rooms.Room) Visible`. `rooms.Corpse.Serial uint64`, `Corpse.ShorthandId() string`, `CorpseRefPrefix`. `connections.DeckReport{Reported, Rows, Cols, Reserved, Touch, CellChars}`, `Equal`; `users.StoreReportedDeck(connections.ConnectionId, connections.DeckReport) bool`, `MaxDeckRows`, `MaxDeckCols`, `MaxCellChars`. `events.ButtonLineDone{UserId}`. gmcp `GMCPButtonsUpdate{UserId, Reset}`, `deckConnection`, `sendButtons(u, reset) bool`, `sendLevel`, `forgetSentButtons`, `buttonsWatchHandler`, `buttonsUpdateHandler`, `buttonsRoomChangeHandler`, `buttonsDespawnHandler`, `buttonsDeckChanged`, `buttonLineDoneHandler`, `reportedDeck`, `pressButton(u, id) bool`, `pressButtonAs(u, id, long) bool`, `stalePress`, `answerReset(u *users.UserRecord)`, `openButton(u, id, seq, long)`. usercommands `commandAliasFor`, `isKnownButtonLine`, `knownLine`. `plugins.PendingUserCommands() map[string]usercommands.CommandAccess`; `aicompanion.PlayerCommandNames() []string`. Each is used with these signatures in every later task.

---

## Open questions for the owner

1. **The typed-only calls the spec did not make** (decision A14). The coverage table makes `show`, `sethome`, `share`, `history`, `biome`, `map`, `motd`, `spells` and the AI companion's seven commands typed only, and gives `offer` a Shop item and `defuse` a place under Open. Each is one row in `internal/buttons/coverage.yaml`; do any of these need a button?
2. **What `Char.Buttons` holds before any provider exists** (decision A1): the movement cells only, and nothing in a fight, a prompt or a talk. The alternative is to send the five fixed buttons as dimmed placeholders now. Nothing reaches a player either way until 3a-2. Keep A1?

