# Touch command bar, plan 3c: Attack and the combat state (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** On a phone, fighting works by touch. Attack's tap attacks the one creature here that is hostile to you, or opens a pick; its long press lists the special attacks this character can do, with Break off and Cancel. In a fight the T and the other-exits cell give way to Flee, four special attacks settled when the fight starts (drawn plain, O6), and two slots the game fills for the moment (Taunt when someone else holds your foe, Assist when your party auto-attack is off, a healing potion you carry; Cancel while you are casting). No question is asked in a fight (O1): a command that would ask one is refused, and a question open when a fight starts is dropped, on every client. The Map tab carries Flee in a fight; the Health tab, opened by the player, always carries buttons beside the bars (O3 to O5): in a fight Flee, the special attacks and the contextual slots, out of a fight Attack and the special attacks. Telnet, Mudlet and the desktop see no deck change. Malia tests it on her Samsung S21.

**Architecture:** The combat state gets named cells of its own (`CellFlee`, `CellMove1` to `CellMove4`, `CellContext1` to `CellContext3`) placed on the T's and the other-exits cell's places, shown only in combat, each filled by a provider like any role or shortcut cell, so every existing rule (role and shortcut ids, the press-time check, stale presses, the watcher's signature) runs unchanged. Moves come from one table of player special moves in `internal/actions` and a new availability check, `MoveAvailable`, split out of `CommandIsReady` so both read the same gates. The fight's settled moves and its contextual slots live in a per-player fight record in `internal/buttons`, cleared when the fight ends. Hostility reuses the rule a mob already uses to pick a fight, extracted from `lookfortrouble.go` into one function both call. No question in a fight (O1) is one rule in `internal/users`: `StartPrompt` refuses in a fight and returns a nil prompt every caller returns on, and the combat close that already drops a non-modal prompt drops a modal one too. Two wire additions serve the client: `Button.Plain` (a special attack drawn without the dotted edge, O6) and `Top.Side` (out of a fight, the special attacks for the Health tab only, O3).

**Tech Stack:** Go 1.25 (module `github.com/GoMudEngine/GoMud`), testify, guards in `internal/guards`; plain browser JS (no build), CSS, Node jstests (`tools/jstest`, `tools/webclient-tests`), headless Edge (`tools/webshot/live-shot.js`).

**Spec:** `docs/superpowers/specs/2026-11-27-touch-command-bar-design.md` (revision 5, owner approved; issue #779, epic #783): section 7.2 (Attack), section 9.1 (combat contextual), section 5's combat row, D9, D10, D11, D13, D20, D21, D24, D25 (combat and P17's deck half), D31 (the Map tab per state; Health's buttons as O3 to O5 rule them), D35 (the `Touch` section, `CombatMoveOrder` only), P17 (superseded by O1), P24, P26, P27, guards 1, 3 (the move list), 4, 5, 6, 8, 9. Roadmap `docs/roadmaps/TOUCH_ARC_ROADMAP.md` (the deck, combat X and Y; the Panels table's Health row). Plans 3a-1 (#969), 3a-2 (#975) and 3f (#980) built the protocol, `internal/buttons`, Interact, the choice states and the client. **Approved mockup:** `.superpowers/brainstorm/60407-1795806027/content/final-review.html` (upright and sideways combat; gitignored, read it in the main checkout `C:/Users/Calabe Davis/workspace/DOGMud/.superpowers/...`, never in the worktree). The owner's 2026-12-02 mockups (`fight-and-cast.html`, `health-layouts.html`, see "Owner rulings recorded") and rulings O1 to O7 settle the Health tab and supersede P17's kept Flee; no mockup draws the Map tab in a fight.

**Branch.** Worktree `C:/tmp/dogmud-touch-3c`, branch `feature/touch-command-bar-3c` from `master` at `d0f599ffd` or later:

```bash
git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree add -b feature/touch-command-bar-3c C:/tmp/dogmud-touch-3c master
```

Every commit below builds and passes its tests. Record the worktree path in the session handoff (it keeps `C:/tmp/dogmud-touch-3c` alive through the sweep).

**Rules every task follows (brief every subagent on these):**
- Edit files with the Edit and Write tools only. No `sed -i`, no Python read-modify-write, no `>` into tracked files (`guard.py` H3). Never run bare `python` without a script.
- `git add` named paths only; never `-A`, `.`, `--all`, never `git commit -a` (H1). Never stash (H6). Never `--no-verify` (H2).
- No em or en dashes in code comments, docs, commit messages or player text. Player text (labels, aria, refusals, patch notes) follows the `dogmud-player-copy` skill: plain words, no raw numbers, no antithesis phrasing.
- Balance and tuning values come from `config.yaml` through `internal/configs`, never a Go literal (`dogmud-balance-config`); a Go default is not the live value.
- Every task that changes production Go runs `go test . ./internal/guards/ -count=1` before its commit, plus its own packages.
- A new test is trusted only after it was seen red: every task has a sabotage step. Restore the exact line afterwards and re-run.
- Before every commit: `gofmt -l internal/ modules/ *.go` prints nothing, and `bash tools/lint.sh` reports `0 issues.` (godoclint wants a doc comment on unexported names too).
- JS tests run as `node tools/jstest/<file>` and `node tools/webclient-tests/<file>`; any task touching `.js` also runs `node --check` on each changed file.
- The guard `TestNoStringOrDataSaysBuff` refuses the word "buff" in Go strings and data.
- Commit messages through a quoted heredoc, ending with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- New usercommands tests register `t.Cleanup(seedAllRegistries())`, never `defer cleanup()`.
- If the desktop stalls while Go tests run, use `go test -p 2`.
- Code in this plan was written against the source read on 2026-12-02 but never compiled. Where a step says "check first", read the named lines before pasting; where the compiler disagrees with a snippet, the compiler wins and the step's intent stands.

---

## Facts verified against source (2026-12-02, read on master at d0f599ffd)

Built by three read-only passes (combat server, buttons and gmcp, client) and re-checked by the controller where the plan leans on them (marked ✔). Numbered S1 onward.

### Special moves and readiness (`internal/actions`)

| # | Fact | Source |
|---|---|---|
| S1 ✔ | `CommandIsReady(actor Actor, cmd string) bool` mixes three kinds of check: the universal readiness gates (`char.IsActing()`, `!SpecialMoveReady(char)`), availability (body part, species `NaturalBash`, `SpeciesHasBeastMove`, a ranged weapon and ammo) and state (`IsInCombat()` for taunt, trip, bash, grapple, kick and every beast move; a target found; target not on the floor; not grappling). Default `return false`. It was written for mobs: its three production callers are `ActionReadiness`, `behaviortree/actions_mob.go:223` and `modules/aicompanion/combat.go:647` | `command_readiness.go:25-148` |
| S2 | No case for `throw`, `venom-coat`, `cocoon`, `stomp`, `knee`, `tailsweep`. `hamstring` and `smother` have cases but no player command | `command_readiness.go:44-146`; grep `hamstring\|smother` in `internal/usercommands` (non-test): none |
| S3 ✔ | `stomp` and `knee` are registered to `Kick`, `tailsweep` to `Trip`; the variant is picked by the fight's state (target prone or supine: stomp; grappling with control: knee) or the `tail` mutation (tailsweep), never by the verb typed | `usercommands.go:143-145, 254, 257`; `combat_kick.go:126-141`; `combat_trip.go:112-114` |
| S4 | `ActionReadiness(actor, cmd) ReadinessResult{Status, Reason}`, `ActionReady`/`ActionDeferred`/`ActionRejected`; 17 move verbs in `specialMoveVerbs`; a move that is not ready because of `IsActing` or the cooldown is Deferred, any other false (not in combat, no target) Rejected | `action_readiness.go:13-37, 51-90` |
| S5 | `SpecialMoveReady(char) bool` (`char.CooldownReady("special-move")`), to offer or display only; shipped cooldown `Balance.SpecialMoveCooldown: 4` rounds | `special_move_cooldown.go:15, 34-36`; `config.yaml:814` |
| S6 | A melee move typed with no argument in combat keeps the current target; out of combat it asks "<verb> whom?" and with a target opens a fight on it | `melee_target.go:161-190`; `stageSpecialMoveTarget` in `bash.go:26` and each move |
| S7 ✔ | `fire` with no argument is `BadSyntax` even in combat: it never falls back to the combat target | `combat_fire.go:210-213` |
| S8 | `throw` takes a carried item with `Subtype == items.Throwable`, never a target (a room AoE, the "grenade verb", by design 2026-08-14); not gated on combat; refuses while acting | `throw.go:195-240` |
| S9 | `venom-coat` and `cocoon` need their mutation, take no target and do not need combat | `actions/mutation_venom_coat.go:13`; `mutation_cocoon.go:16-38`; `mutation_helpers.go:61-101` |
| S10 | Rhetoric verbs are `taunt`, `rally`, `warcry` (`actionspec/action.go:130-132`); taunt's readiness needs combat and not silenced (`command_readiness.go:45-47`); a taunt pulls the foe's aim when the foe's `CurrentCombatTarget()` is not the taunter | `combat_taunt.go:341-371` |

### Fights, foes and hostility

| # | Fact | Source |
|---|---|---|
| S11 | In combat: `Character.IsInCombat()` (`CombatPhase` not Idle); the target is `CurrentCombatTarget() state.ActorRef` (Engaging, Engaged, Disengaging); who aims at you: `Character.Attackers() []state.ActorRef` | `character.go:832-834, 944-963` |
| S12 | No event marks a fight starting (`PlayerAttackedMob` fires only for attack and taunt against a mob). The combat phase machine has observers (`RegisterObserver`, `combatphase.go:240`). The deck already notices a state change by polling: the NewRound watcher compares `OpenLevelState` with `StateOf` | `eventtypes.go:689`; `gmcp.Buttons.go:49, 324-330` |
| S13 | No "is this mob hostile to this player" function exists. A mob's own rule for picking a fight with a player is inline in `mobcommands/lookfortrouble.go:20-121`: skip a mob in combat, a non-combatant, a charmed mob; per player skip `NoAggroTarget`, skip a faction at peace (`factions.IsPeacefulToward`); attack when `mob.AutoAggro` or `mob.HatesSpecies(race)` | `lookfortrouble.go:23-111`; `factions.go:167`; `mobs.go:144, 1181-1183` |
| S14 | Whether a player may attack a mob at all: `mobs.CheckPlayerHarm(m)` (companion, non-combatant, `PlayerAttackImmune`) | `harm_authorization.go:41-55` |
| S15 | `attack` with no argument picks a foe already fighting you or your party, else refuses; with a foe found in combat it switches through `Target` | `attack.go:31-178` |
| S16 | `target <name>` needs combat and switches the combat target (opinion bump, assault crime; a free switch when the old target is gone, else a `ChanceToSwitchTarget` roll) | `target.go:41-266` |
| S17 | `flee` refuses out of combat, rooted, grappled, prone, not ready, once a round; else `actions.BeginFlee`. It does not touch prompts | `flee.go:16-46` |
| S18 | `break` releases the target in combat ("You break off combat."); `cancel` stops casting (half the unspent conviction back), crafting or salvaging, from `Character.Activity`; `IsActing()` is "the Activity machine is in any non-Free state" | `break.go:13-27`; `cancel.go:30-70`; `characters/spells.go:19-53` |
| S19 ✔ | Movement cancels crafting and salvaging (`actions.InterruptWorkOnMove`); casting is not interrupted by movement | `go.go:114-121` |
| S20 ✔ | **Spec F34 is wrong about the mechanism.** `party autoattack on/off` writes the character setting `autoattack` (`""` on, `"off"` off; default on). `Party.SetAutoAttack` has no caller | `party.go:468-492`; grep `SetAutoAttack\(`: definition only |
| S21 | `assist` needs a party; with no argument it assists the leader, or (as leader) the first member here who is fighting; it ends in `Attack("#id"/"@id")` | `assist.go:19-93` |
| S22 | No healing-potion classifier exists (`planners/survival.go:82-89 pickHealingPotion` is a stub). The companion's potion test is `spec.Type == items.Potion && spec.Subtype == items.Drinkable` (any potion). Healing lives in the item's conditions: `TickPool: health` with a positive `TickPercent`, or a positive `statmods: healthrecovery`. Of 34 drinkable potions, 7 restore health this way (30001 Small Red Potion, 30028 Minor Antidote, 30036 Healing Salve, 30039 Warrior's Brew, 30040 Preacher's Tincture, 30042 Elixir of Renewal, 30065 Mire Renewal Draught); 40109 Ysolde's Purge carries `healthrecovery: -2` and does not | `modules/aicompanion/combat.go:650-660`; `conditionspec.go:217-218`; `effects.go:325`; item and condition data (conditions 5, 47, 54, 57, 58, 60, 93) |
| S23 | `quaff` finds a drinkable in the bandolier first, then the backpack; refuses while busy or grappled. An item argument of the form `!<ItemId>:<uuid>` names one exact item | `drink.go:185-260`; `items.go:715-748` |

### Prompts and the input path

| # | Fact | Source |
|---|---|---|
| S24 ✔ | Under a prompt, `pressButtonAs` answers a choice id through `pressChoice`; any other id it holds (movement, role, shortcut, level item) returns false without queueing; an unknown id is `stalePress` | `gmcp.ButtonPress.go:68-77` |
| S25 ✔ | `processInput` drops a `CmdButton` line with no owner while a prompt is open (`world.go:1145-1147`), then gives the line to `RoutePromptInput` (`:1151`) | `world.go:1138-1151` |
| S26 ✔ | `RoutePromptInput`: a non-modal prompt whose menu question does not recognise a typed line clears, says `sayPromptSetAside(p)`, and the line runs; otherwise (a modal prompt, any free-text question) the typed line is the answer. Every button press carries `CmdTyped` | `userrecord.promptroute.go:24-69`; `gmcp.ButtonPress.go:95` |
| S27 | A fight starting closes a game menu and a non-modal prompt unless the prompt opened under combat (`OpenedUnder`); a modal prompt survives a fight | `menu_gate.go:23-24`; `userrecord.menu.go:217-227, 285-296` |
| S47 ✔ | `StartPrompt(command, rest) (*prompt.Prompt, bool)` (the bool is "new") reads `menuGate` first (`openedUnder`), then replaces any open menu and opens or reuses the prompt. 21 production calls in 18 files, each using the prompt on the next line: `usercommands` `password.go:17`, `picklock.go:175`, `guild.go:157, 229, 265, 468`, `mail.go:103`, `renameself.go:51`, `deletecharacter.go:18`, `character.go:65`, `start.go:33, 132`, `admin.item.go:159`, `admin.mudmail.go:34`, `admin.room.exits.go:66`, `admin.room.go:143, 733`, `admin.server.go:306`, `admin.zone.go:112`; `behaviortree/portal_stake.go:64`; `modules/auctions/auctions.go:455` | `userrecord.go:907-946`; grep `StartPrompt(` outside `_test.go` |
| S48 ✔ | `TryCommand` refuses a command whose `AllowedInCombat` is false while the player fights, unless it is admin-only, with `refusal.WhileFighting(user, "do that")`: "You can't do that while fighting." Module commands register with no `AllowedInCombat` (false) | `usercommands.go:35-40, 511-518`; `refusal/combat.go:19-22, 26`; `plugins/plugins.go:270-281` |
| S49 ✔ | Of the prompt callers a player reaches in a fight: `password` (`usercommands.go:176`, modal free text, masked), `picklock` (182, non-modal pin menu; a lock already on the keyring is picked with no question, `picklock.go:126-173`), `guild` (152: found, leave as sole member, disband, transfer, each a non-modal confirm), `rename` (208, non-modal confirm), `character` (93, non-modal alt menu), and every admin command (admin-only skips the combat gate). Not reachable: `mail` (154) and `deletecharacter` (116) are refused in combat; `auction` is a module command; `start` runs only in the void (`start.go:24-26`); the portal stake opens from a talk topic (`actions_mob.go:444-460`), and a talk cannot open in a fight and closes when one starts | as cited |
| S50 ✔ | A fight's start reaches the prompt through the busy push: `WireBusyObservers` registers on `CombatPhase` (`busy_observers.go:33-43`), `BusyStateChanged` calls `CheckMenuInterrupts` (`userrecord.menu.go:26-32`), which on `CloseCombat` runs `closeForRule`: it takes the menu and the prompt `clearNonModalPromptLocked` clears (modal prompts never), says `menu.InterruptLine(CloseCombat, "")` = "You break off as the fight begins." for a cleared prompt, then its `SetAsideLine`; `MenuChanged` is queued in the same critical section, and gmcp re-sends the deck on it (`gmcp.Buttons.go:56, 362-369`). A talk's line is "You break off your talk with Skeleton as the fight begins." (`touch_choices_guard_test.go:628-655`) | `userrecord.menu.go:212-243, 283-333`; `menu/lines.go:24-73` |
| S51 ✔ | A prompt's command runs again only when `RoutePromptInput` hands a typed answer back as `Command + " " + Rest`; with no prompt open the line runs unchanged, so a cleared prompt's handler never sees an answer | `userrecord.promptroute.go:24-67` |
| S52 ✔ | `conversation.Talk` refuses at its opening path while fighting ("You can't start a conversation in the middle of a fight.", `blockedLines`) | `conversation/talk.go:27-31, 58-66` |

### `internal/buttons` and `modules/gmcp` as built (#969, #975, #980)

| # | Fact | Source |
|---|---|---|
| S28 ✔ | Places: upright (and a wide deck's first six columns) row 0 `up north down other-exits target interact`, row 1 `west south east attack cast more`; sideways rows `up north down` / `west south east` / `other-exits target interact` / `attack cast more` / `shortcut-1 shortcut-2` + the client's Menu. Upright and wide have no shortcut cells | `layout.go:80-98` |
| S29 ✔ | `cellShown`: the T free and asleep; other-exits free only; Interact free and combat; Target, Attack, Cast, More free, asleep, combat; shortcut cells free, asleep, combat; any other name false. So in combat the T and other-exits cells are absent from the top (not dimmed) | `layout.go:124-148` |
| S30 ✔ | `checkProvider` accepts a role (no kind) or `shortcut-1`/`shortcut-2` (a kind from `ShortcutKinds`); anything else is an error. `ShortcutKinds` already holds `combat-move`, `contextual` and `cancel` | `provider.go:316-333`; `layout.go:39-48` |
| S31 | `BuildTop` lays `moveButtons`, then `providerButton` for each of `Roles` and `shortcutCells`; `topCap` 14. A shortcut's id is `ShortcutId(uid, cell, face.Key)`: new content, new id, and a press on the old one is stale | `top.go:17, 38-54, 133-162`; `ids.go:143-165` |
| S32 | Only Interact is registered (`touch_interact.go:24`). Attack, Cast, Target and More have no provider, so their cells are absent; guards stand in for Attack with probes (`attackProbe`, `button_roundtrip_test.go:150`) | grep `buttons\.Register\(` |
| S33 | `Context{User, Room, State, Deck, ScreenReader}` caches `Sight()` and `Visible()` per build; `Fresh()` re-reads | `context.go:14-61` |
| S34 | In the prompt state the top is `choiceTop`'s cached answer list, each `cell` its place in the list from 1; cell 0 is the back slot, empty for a prompt (only a card has a back choice, and a fight closes a talk) | `top.go:43-45`; `choices.go`; `touchdeck.js:805-811, 909-918` |
| S35 | A T press (`m1`) in combat still resolves and queues `north`; `go` refuses it with the fight line | `buttons.go:143-145`; `go.go:94-106` |
| S36 | Guard 1 and 4's real-Interact "a fight with two foes" engages only mob 100 (the second skeleton is not engaged); `walkScene` presses only Interact's buttons; guard 9 has no combat-state cost case; no prompt-in-a-fight fixture | `touch_interact_guard_test.go:51-54, 240`; `touch_interact_test.go:53-59`; `gmcp.ButtonsCost_test.go` |
| S37 | Guard 2 passes a `plan: "3c"` row until a file named like `touch-command-bar-3c-...` sits in `plans/completed/`; 22 rows carry `plan: "3c"` (attack, bash, break, cancel, cocoon, drain, fire, flee, gore, grapple, kick, knee, maul, pounce, rake, stomp, tailsweep, target, throttle, throw, trip, venom-coat). taunt, rally, warcry are `Cast > Rhetoric`, plan 3e; assist `More > People > Assist`, plan 3b | `touch_coverage_guard_test.go:36, 88-99, 140-142`; `coverage.yaml` |
| S38 | `Commands.State.mode` is `dead` (Health <= 0), `combat`, else `exploration`, separate from `buttons.StateOf` | `gmcp.Commands.go:196-204` |
| S53 ✔ | `Top{State, Top, Reset, Note}` (`note,omitempty`); `Button` ends with `Pin bool json:"pin"`; `providerButton` drops a shortcut cell's id whenever it builds no button there (`dropShortcut`), so a cell built twice in one build under two rules would get a new id every build; `currentFace` refuses any slot `cellShown` hides, and `Press` and `Open` both go through it; `Walk` visits `BuildTop(ctx).Top` only | `protocol.go:39-66`; `top.go:133-162`; `ids.go:159-165`; `level.go:26-40, 72-85, 270-295`; `walk.go:31-53` |
| S54 ✔ | `TestWireFreeze_ButtonsFieldNames` checks the `Top`, `Button` and `Level` keys; `TestSignature_ChangesWithWhatTheClientDraws` flips each drawn `Button` field | `gmcp.Buttons_test.go:364-385`; `top_test.go:151-187` |

### The client

| # | Fact | Source |
|---|---|---|
| S39 | `deckCells` in combat marks 2b's move cells `combat` (dimmed, still send), empties the other-exits cell, then lays every server `command` button at its `cell` over anything but Menu. A server button on a T cell already replaces that move cell | `touchdeck.js:965-984` |
| S40 | Long press is wired for every deck button with `data-long` (`LongPress.attach(document, '.deck-grid button[data-long]', ...)`); a server button with `long` and `longOpens` sends `Char.Button.Open {long: true}` | `webclient-pure.html:4087-4090`; `touchdeck.js:370-395` |
| S41 | The Map tab's T is drawn from Room.Info (`TD.mapCells`); it holds the T under a prompt and has no combat case and no Flee; the Map grid never gets `deck-dead` | `touchdeck.js:948-955`; `dashboard.js:781-793, 835-849, 844` |
| S42 | Health is the `vitals` panel (`#panel-vitals`, `#vitals-bars`, built by `updateVitalsWindow`); nothing in it relates to combat. No event fires when a tab opens or closes: `_openDrawer` and `_closeDrawer` set `_drawerActive` and call `applyDeck` | `webclient-pure.html:406-410, 2559-2760`; `dashboard.js:1148-1195, 1261-1266` |
| S43 | The page has no storage keyed by account name; the account reaches the page as `Char.Info.account`. Device preferences use `readPref`/`writePref` (storage passed in, try/catch, default on failure) | `webclient-pure.html:1038-1042`; `touchdeck.js:45-58`; `dashboard.js:749-751` |
| S44 | `mode: dead` adds `deck-dead` to `#touch-deck` and `tap` refuses all but Menu | `dashboard.js:824`; `touchdeck.js:352`; `dashboard.css:453` |
| S45 | Approved combat layout: upright Flee 0, moves 1, 2, 6, 7, contextual 3 and 8 (Taunt, Renew); sideways Flee 0, moves 1 to 4, contextual 5, 6 and 12 (Taunt, Renew, Potion), 13 empty, 14 Menu. Moves and Flee carry no corner mark; moves are drawn dim | `final-review.html:22-24, 38-43` |
| S46 | Stale pointers: `dashboard.css:331-332` says Flee comes with "plan 3d"; `touchdeck.js:974` says "2b's dim until plan 3c" | as cited |

### Corrections to the spec's facts and decisions

| Spec | Now |
|---|---|
| F34 | Party auto-attack is the character setting `autoattack` (S20), not `Party.AutoAttackers` |
| D11 | Of the six verbs `CommandIsReady` lacks, `throw`, `venom-coat` and `cocoon` get availability; `stomp`, `knee` and `tailsweep` are Kick and Trip themselves (S3) and get no button of their own (K4) |
| D25 | The state order is prompt, pages, dialogue, combat, asleep, free (plan 3f added pages) |
| Section 5, Cells table, sideways combat (spec line 169) | The spec says "row 5's shortcut cells stay for dropped buffs". K1 hides `shortcut-1` in combat and gives row 5's first cell to `CellContext3`, as P8 ("in combat it takes the contextual overflow") and the approved mockup (S45: Potion at 12) do; only `shortcut-2` stays for a dropped condition (3g). Task 13 Step 3 rewrites the row |
| Section 8, Interim | "typed `flee` still closes a non-modal prompt and runs" holds only for a menu question; under a modal prompt or any free-text question a typed `flee` is the answer (S26). After O1 (Task 9) the case cannot arise: no question opens in a fight and a fight drops an open one, typed play included (K27) |

## Owner rulings recorded

The spec's rulings R6 (layout X), R12 (Assist), R14 (Taunt), R16 (one home), R17 (no dead state) and R20 (mockups) govern it. The owner's rulings on this plan, 2026-12-02 (quoted; mockups `.superpowers/brainstorm/266461-1796236381/content/fight-and-cast.html` and `health-layouts.html`):

| # | Ruling | Owner's words |
|---|---|---|
| O1 | **No questions in a fight.** A command that would ask the player a question (open a prompt) is refused while they fight, and a question already open when a fight starts is dropped, as a talk is today. Replaces the kept Flee under a question (the old K12, K22 and Task 9) | "no questions should pop up midfight. We should disable or drop out of anything that does that like password/picklock/guild/etc." |
| O2 | **Attack's tap stays as K13 has it** (the one hostile creature seen at full sight, else the pick), and the pick lists what K15 lists (Q1) | "yes, that is fine" |
| O3 | **Health's buttons are always there** while the Health tab is open on a phone, in a fight and out of one, as the Map tab always has its arrows: in a fight Flee, the four special attacks and the contextual slots; out of a fight Attack and the special attacks (each opening its pick) | "it is also less confusing if it is just always there, like move buttons on the map. yes to buttons on health panel"; "2. yes" |
| O4 | **Health never opens by itself**; the player opens it. No remembered layout per account | "1. no, you should have to open it. real estate is at a premium on a phone" |
| O5 | **Layout B: the buttons sit to the right of the bars, four rows of two**, and the bars narrow to fit | "B, we'll live with the narrower bar" |
| O6 | **Special attacks are drawn plain** (no dotted edge), as the approved mockup draws them (Q3) | "plain is good" |
| O7 | Player-facing words say **special attacks**, never "moves" | "What do you mean by \"moves\"? Are you talking about moving OR ... special attacks" |
| O8 | (2026-12-02, after review found Health's four rows of two do not fit the phone's 30% tab card.) **In a fight the Health card takes the Map card's exception**: up to 45% upright, and two rows of four sideways with the Map's 156px floor. Out of a fight Health keeps 30% and its buttons may scroll. The option put to him: "Give Health the Map's exception: up to 45% upright, and two rows of four sideways with the Map's 156px floor." Built as DD23 | "1 is fine. We should only need it during combat when the buttons are in play" |
| O9 | (2026-12-02 evening, after the owner flagged that K31 holds a player's triggers, auto-heal included, until they type a line.) **Hold only while the box has text.** When a fight drops a masked question and the web client's box is empty, the client tells the server there is nothing to protect; the server ends the set-aside and unmasks, and triggers run on. With text in the box, triggers wait until Enter (that line is set aside as before) or until the box is cleared. The option put to him: "Hold only while there's text in the box ... This adds one new message from the web client to the server." To be built 12-03 before Malia's check | "1 is my pick for your question" |
| O10 | (2026-12-04, answering an AskUserQuestion on Task 17's first decision.) **The server tells the web client when a set-aside starts and ends**, with the raw commands `SETASIDE:true` / `SETASIDE:false`, sent by `SyncTextMask` on a change, websockets only, after `TEXTMASK`. Built in Task 17 | Chose the option "A: server tells it (Recommended)" |
| O11 | (2026-12-04, answering an AskUserQuestion on Task 17's fourth decision.) **Enter is blocked after the client has sent `Char.Input.Cleared`, until the box unmasks**: nothing is sent and the box empties when it unmasks; a fast-typed or autofilled password never runs, but a quick 'flee' in that instant is lost silently. Built in Task 17 (`setAsideHoldsEnter`) | Chose the option "Block it (Recommended)" |
| O12 | (2026-12-04, after review of Task 17 found a line sent while a set-aside holds left Enter open.) **Once any line goes out while a set-aside holds** (a typed Enter, an F-key macro, a chip, an item-menu line, a keypad shortcut: anything `SendData` sends), **Enter does nothing until the box unmasks**, as after a report, and no `Char.Input.Cleared` follows for that set-aside (that line takes it). The option text: "The same as O11: a password finished in that moment never runs; a quick Enter then is lost and the box empties." Built in Task 17 (`setAsideLineSent`) | Chose the option "Hold Enter (Recommended)" |
| O13 | (2026-12-04, after re-review found a line sent before the client heard `SETASIDE:true` was never counted, and that inferring it from `Char.Input.Done` alone could stick, because a line refused at the queue cap gets no Done.) **A line unanswered by `Char.Input.Done` when `SETASIDE:true` arrives holds Enter, and no report goes**, until that line's Done arrives with no `SETASIDE:false` before it, or the phone keyboard's 2-second ceiling (hotinput.js `MENU_WAIT_CEILING_MS`) passes, whichever comes first; then an empty box reports at once. A hold from O12 proper is never released this way. The option text: "Closes the normal case. Can't stick (reuses the keyboard's 2-second ceiling). A password could only run if the server lags more than 2 seconds." If hotinput.js does not load there is no ceiling, so nothing is inferred and O13 is off. Built in Task 17 (`inferSpendFromLineInFlight`) | Chose the option "Hold, 2s release (Recommended)" |
| O14 | (2026-12-04, the owner's iPad playtest.) **Quests advance on the character's action, never on typed text.** A button press and a typed line must both advance a step. All four `command_issued` steps with a `noun:` in quest 28 are fixed on this branch (Task 18), and the standing rule is held by a guard over shipped quests | "yes, fix all 4"; standing rule: "we should be keying on the character action of looking at the entity named Dewey" |
| O15 | (2026-12-04, the owner's iPad playtest.) **When the fight's Flee is blocked (knocked down, grappled), the Flee cell shows the action that unblocks it, in the same place, wherever Flee appears** (the deck, the Map tab, the Health tab). Task 19 | "you're essentially contextually using the same button position to achieve the end result of fleeing, so it makes sense to just show the necessary action to actually flee/move ... I'd lean yes" (to every place) |
| O16 | (2026-12-04, the owner's iPad playtest.) **The `break` command leaves the game**, for players and mobs, the deck's Break off included. Task 21 | "take it out of the game. It's extra stuff you'd almost never use and we already have a lot for a player to learn that is actually useful." |
| O17 | (2026-12-04, Malia's report, the owner's direction.) **In the tutorial, no fleeing the effigy fight before quest 28 asks the player to flee, and a death at the effigy brings the player back to The Proving (room 6262), never the Mending Hut.** Either one would lock them out of Dewey's questline. Task 20 (the death half as O23 settles it) | "We should temporarily prevent fleeing until the quest step comes up and also probably if for some reason the player actually manages to die to the effigy, bring them back to that room instead of the mending hut." |
| O18 | (2026-12-04, Malia's report.) **Deck labels that break mid-word ("Grapp-le") stay as they are; the text never shrinks to fit.** Recorded only; no task | Malia: "better than shrinking" |
| O19 | (2026-12-04, answers Q4.) **A typed `look guide` (the room word in 6258) and a look at Dewey by any means (typed `look dewey`, the button's `look #N`) each finish the `examined` step**, neither by matching typed text (O14). Task 18 builds it with a `look_at` trigger on the room word `guide`, whose text a test holds equal to the room's | "It doesn't matter. They just both need to work." |
| O20 | (2026-12-04, answers Q5.) **`destination: anywhere` on a step whose trigger names a creature or a room is a bug**: it is dropped and the destination inferred. No player-facing choice. Task 18 | "I'm not sure why this is even a question. The previous behavior seems like a bug we didn't notice?" |
| O21 | (2026-12-04, answers Q6.) **While grappled, the fight's Flee is dim, and a tap still runs `flee`, which answers with the game's grapple refusal line.** Knocked down, the cell shows Stand. The cell's id stays keyed by what it shows. Task 19 | The owner's answer to Q6, as relayed by the coordinator (Flee greyed; tapping it explains why you can't flee) |
| O22 | (2026-12-04, answers Q7.) **Dewey refuses an early flee aloud (`mob_say`), in the words drafted**: "Not yet. Stay with the lesson, and I will tell you when to run. Type hint if you are not sure what to do next." Task 20 | "lgtm" |
| O23 | (2026-12-04, answers Q8, replacing its options.) **A player who chose option 1 at creation ("New to text MUDs") and dies during Dewey's tutorial comes back in The Proving (their own copy of 6262).** When Dewey sends them on to Pothole Coulee their home silently goes back to the Mending Hut (5209). The tutorial is never offered as a home to choose. **The player command `suicide` leaves the game**; death at zero health keeps working (it never ran through the command: Task 20's facts), and the mob command `suicide` stays. Task 20 | "Disable suicide == disable the ability for the player to use the command if they had that ability before." |
| O24 | (2026-12-04, answers Q9.) **No runtime change for an empty Attack list in a fight. A guard holds that every playable species' body can do at least one special attack, so the moves level in a fight is never empty**, and a test holds the level. Moves that need gear stay hidden until usable. Task 21 | "we don't need to show gear-gated moves. I don't see a scenario where the list would EVER be empty ... we should have test and guards against scenarios where we could end up with the empty list. It is a signal something is terribly wrong." |

## Decisions taken without asking

Numbered K1 onward. Each: the call, why, and what changes if it is wrong.

| # | Decision | Why | If wrong |
|---|---|---|---|
| K1 | The combat state has its own named cells: `CellFlee` on the `up` place, `CellMove1` to `CellMove4` on `north`, `down`, `west`, `south`, `CellContext1` and `CellContext2` on the first and second of {other-exits, east} in row-major order (upright other-exits then east; sideways east then other-exits), and sideways `CellContext3` on row 5's first cell. Shown in combat only. The T, other-exits and `shortcut-1` cells are not shown in combat; `shortcut-2` still is (3g's dropped condition) | Matches the approved mockup cell for cell (S45); named cells keep every existing rule (ids, press check, stale, signature) and need no change to the client's overlay (S39) | Let shortcut kinds fill T cells by index |
| K2 | `CellFlee` is a fixed cell (home `fixed`, no kind, a role-like id that stays for the session); the move and contextual cells are shortcut cells (kinds `combat-move` and `contextual`, already in `ShortcutKinds`), so a change of content changes the id | Flee's coverage home is "Combat: Flee" (a fixed home); moves and the contextual slots are shortcuts by R16 | |
| K3 | One table of player special moves, `actions.PlayerMoves`, in a fixed order, each with its verb, its button word, and how it aims (`MoveAimFoe`: melee, keeps the target in a fight, needs one out of it; `MoveAimNamed`: `fire`, always names its target; `MoveAimItem`: `throw`, picks a throwable; `MoveAimNone`: `venom-coat`, `cocoon`). Rhetoric is not in it (D13) | One list feeds the long level, the four slots, the config check and the coverage guard | |
| K4 | `stomp`, `knee` and `tailsweep` get no button: Kick and Trip run them when the fight calls for it (S3). Their coverage rows point at Kick and Trip | Three buttons that run one command would break R16's one home and confuse | Show the variant's word on Kick or Trip when it would apply |
| K5 | `actions.MoveAvailable(actor, verb) bool` is the availability half of each `CommandIsReady` case (body part, species, weapon and ammo, mutation, a throwable carried; for taunt, not silenced, the one gate of a voice move that no wait clears), extracted into one helper per verb that `CommandIsReady` now calls too, so the gates live once. It never reads combat, target, the cooldown or acting. The `Execute*` functions are left as they are: `TestSpecialMoveAdmissionOrdering` pins their checks as source text | D11; UNIFY: `CommandIsReady` keeps its behaviour for every verb and actor and its drift test stays green | |
| K6 | The four combat moves are the first four of `Touch.CombatMoveOrder` that pass `MoveAvailable`, settled the first time the deck is built in a fight and kept until the fight ends (`buttons.EndFight` when the character is out of combat, and on `Forget`). Shipped order: `fire, bash, trip, kick, grapple, pounce, maul, rake, gore, throttle, drain, venom-coat, cocoon` (the mockup's Bash, Trip, Kick, Grapple after Fire for a bow; beasts' moves next) | D10; no fight-start event exists (S12), and the deck builds every round, so the first build is the fight's start for the deck | Count each character's use |
| K7 | All four move cells dim together while `special-move` cools (`!SpecialMoveReady`); a dimmed move still presses and is refused as typed (P6) | D11, P19 (a cooldown is not per-round busy) | |
| K8 | A move cell's line: `MoveAimFoe` sends the bare verb (the game keeps the target, S6); `fire` sends `fire #<target>` read at press time, stale when the target is gone or unseen; `venom-coat` and `cocoon` the bare verb. `throw` is never a combat slot (it needs an item) and lives only in Attack's long level | S6, S7, S8 | |
| K9 | Contextual ranking (D9, P27), highest first: Cancel while acting (`IsActing`; `craft`, `salvage` and `disenchant` cannot start in a fight, `usercommands.go:105, 118, 213`, so in a fight this is nearly always a cast), Taunt (MoveAvailable and your target's `CurrentCombatTarget()` is not you), Assist (in a party, `autoattack` setting `"off"`, and a member here is fighting a foe you are not), a healing potion carried (K10). Dropped conditions arrive in plan 3g at the top (P24). Slots fill in rank order (`CellContext1`, `CellContext2`, then sideways `CellContext3`); a slot keeps its content while it still applies; a higher-ranked candidate not shown may take `CellContext2` (P27's "lowest slot is contextual 2", on both grids) once per fight | D9, P27; Cancel added because spec 7.2 brings it forward "while acting" | Cancel below the potion |
| K10 | A healing potion is a carried drinkable potion (S22's test) whose conditions restore health (a `health` tick with a positive percent, or a positive `healthrecovery` statmod), read from the item and condition specs by a new helper, `actions.IsHealingPotion(item) bool`; `actions.FirstHealingPotion(char)` finds the first in quaff's own search order (bandolier, then backpack), skipping a potion a worn ambient bandolier already sustains, which quaff refuses (drink.go:263-269), and the slot sends `quaff !<ItemId>:<uuid>`. The mob planner's stub (`planners/survival.go:82-89 pickHealingPotion`) and the companion's any-potion pick are **not** wired to it: either would change how mobs or companions behave, which needs the owner's yes (see "Handed to later plans") | No classifier exists | Any drinkable potion |
| K11 | Cancel out of combat (crafting, salvaging, casting) comes forward in the other-exits cell (`CellActing`, a `cancel` shortcut on other-exits' place, free state only) while acting, only when the room has no other exits, so nothing is hidden; otherwise it stays in Attack's long level | Spec 7.2; upright has no free shortcut cell; moving cancels crafting anyway (S19) | Always take the cell while acting |
| K12 | (Withdrawn by O1: no question is open in a fight, so nothing is kept over one; Task 9 is now the refusal and the drop, K23 to K28.) Under a prompt in a fight the prompt's top also carries Flee at grid cell 0 as a `keep` button (`Button.Keep`, json `keep`): drawn at its grid cell, live, never paged with the choices, on the deck, the greyed free-text deck and the Map tab. Its id is Flee's fixed id. Its press is queued with `events.CmdCancelsPrompt`; `pressButtonAs` lets it through under a prompt only when that id is Flee's and the player is in combat; `processInput` lets it past the button drop and, before `RoutePromptInput`, clears the prompt through the same `sayPromptSetAside` a non-modal prompt uses, so the line runs as `flee`. Typed `flee` is unchanged (telnet unchanged) | P17, D25, D31; cell 0 is empty in every prompt (S34); one cancel path shared with the non-modal set-aside | Keep Flee in its own cell outside the choice list |
| K13 | (Confirmed by O2.) Attack's face: out of combat, a tap attacks when exactly one creature you can see is hostile to you (K14), else opens the pick; dim when nothing here can be attacked. In combat a tap opens the moves level with one foe fighting you (P26), the pick (as `target #<id>`) with more. The long press always opens the moves level (moves this character can do, dim while cooling, then Break off in a fight and Cancel while acting). On a screen reader (D30) Attack has no long press: its tap always opens, and that level ends with a "Special attacks" item (O7) that opens the moves level (the fold only turns level items, not a top button, `fold.go`) | D20, P26, section 7.2, D30 | |
| K14 | "Hostile to you" is one function, `actions.HostileTo(mob, user) bool`: already fighting you (its `CurrentCombatTarget()` is you), or the rule a mob uses to pick a fight (S13) extracted from `lookfortrouble.go`, which then calls it (UNIFY, behaviour unchanged, pinned by its tests) | D20; no such function exists | |
| K15 | Attack's pick (out of combat; a move's target out of combat; in a fight, as `target <ref>`) lists, at full sight, every creature you may attack (`CheckPlayerHarm`), hostile ones first, never a player (PvP stays typed); below full sight it lists every figure `VisibleHere` numbers, players and companions included, by its shape label, as Consider does (plan 3a-2 B40), because leaving a player out would show "Figure #2" with no "Figure #1" and so tell the player which figure is a person; a press sends what typing `attack <ref>` would, and the game refuses or allows it as typed. D21's "hostile filter" is read as the tap's filter, not the pick's: a pick names its target, so it cannot start a fight by accident, and hunting a creature that is not hostile (a deer, a rabbit) stays possible by touch. **Owner ruling O2** (Q1 answered: "yes, that is fine") | D20's reason ("one tap must not start a fight with a shopkeeper") is about the tap; B40 | List only hostile creatures |
| K16 | `Touch` is a new top-level config section with one key in this plan, `CombatMoveOrder` (`ConfigSliceString`); the other D35 keys arrive with the plans that read them (3b, 3g). A guard (spec guard 3) fails when the list names a Rhetoric verb or a verb not in `actions.PlayerMoves` | D35, YAGNI | All D35 keys now |
| K17 | The Map tab per state (D31): in combat its T shows Flee (the top's Flee button, same id) in the T's first cell and the other move cells dimmed. (Amended by O1: no question is open in a fight, so there is no kept Flee under a prompt.) The Map grid gets `deck-dead` as the deck does | D31; P11 (same ids) | |
| K18 | (Rewritten for O3 to O5; the two rows of four under the bars, the auto-open and the per-account layout are withdrawn.) Health's buttons on a phone: while the player has the Health tab open its buttons are always there (O3), four rows of two to the right of the bars, which narrow (O5); Health never opens by itself and nothing is remembered per account (O4). In a fight they are the deck's own Flee, four special attacks and contextual slots (same ids); out of a fight the top's Attack and `Top.Side`'s special attacks (K29). The client's layout is Task 12's | O3 to O5; P11 (same ids) | |
| K19 | A per-player fight record in `internal/buttons` (`Fight{Moves []string; Context []string; Swapped bool}` behind `FightOf`, `SetFight`, `EndFight`), under the package mutex, cleared by `BuildTop` when the character is out of combat and by `Forget`. A provider reads it and writes it back; that is safe because every deck build and press runs on the main loop (`modules/gmcp/gmcp.go:409-416` queues `Char.Button.Press` and `Char.Button.Open` to MainWorker; the watcher runs on NewRound). The record also ends when the deck is not built for an out-of-combat player (sendButtons' early returns). Accepted edge: a fight that ends and a new one that starts between two builds (one round) keep the first fight's settled moves; there is no fight id to tell them apart | D6-style in-memory lifetime; the package already owns per-player deck memory | An `UpdateFight(userId, func(*Fight))` under the mutex |
| K20 | `Context.Memo(key string, build func() any) any` caches one build's combat plan so the seven combat cells read one computation per round (guard 9) | S33's pattern; cost | |
| K21 | (Settled by O6: "plain is good".) The four special attacks stay shortcuts (K2), sent with home `shortcut`, and carry a new `Button.Plain` (json `plain,omitempty`), set by `providerButton` for a cell whose `cellKinds` kind is `combat-move`; the client draws a `plain` button without the dotted edge, as the approved mockup draws them (`final-review.html:23-24, 39-43`), and the contextual slots keep it. `Signature` quotes `Plain`; the wire freeze holds the key | Guard 6 tells a shortcut from a home by `home`, so `home` stays `shortcut`; the client never receives a kind, so the look needs its own field | Send the moves home `fixed` and change guard 6 |
| K22 | (Withdrawn by O1 and O4: no question in a fight, and no combat default to keep.) A question in a fight that keeps Flee counts as "in a fight" for the client | K12, K17, K18 | |
| K23 | O1's refusal lives in one place, `users.StartPrompt`: when the gate it already reads (`menuGate`, S47) says `CloseCombat`, it says `refusal.WhileFightingText("do that")` ("You can't do that while fighting.", the line `TryCommand` gives any command refused in combat, S48), opens nothing, and returns `(nil, false)`. The refusal comes before the "same prompt, return it" check (`userrecord.go:913-919`), so a prompt still open in a fight (one the fight's busy push has not dropped yet, or a fixture with no busy wiring) would refuse its own answers for good: before refusing, `StartPrompt` drops whatever is open through `closeForRule(menu.CloseCombat)`, the same close a fight's start runs (K26), which says the break-off line and signals once; with nothing open it replaces no menu and signals nothing | Every question in the game opens through it (21 calls, S47), the NPC's portal stake and the auction module included, and a future one will too; it mirrors how a talk refuses at its own opening path (S52); one line for every combat refusal, so the player never tells the command gate from the prompt gate | A list of prompt commands set to `AllowedInCombat: false` (blocks `guild`'s other subcommands and the keyring picklock, and misses the portal stake) |
| K24 | A caller learns of the refusal by a nil prompt and returns at once, before anything it would do after asking (`return true, nil` in a command, a bare `return` in `guildCreate`, `guildLeave`, `guildDisband`, `guildTransfer` and `startStakePrompt`). A new guard, `internal/guards/prompt_nil_check_guard_test.go`, parses every non-test file under `internal` and `modules` and fails when the statement after a `StartPrompt` call is not `if <prompt> == nil` | The compiler cannot force a nil check, and a missed one panics; the guard holds future callers too. The lines read before each call refuse or read, except two `ClearPrompt` calls: `startStakePrompt`'s of an older stake prompt (`portal_stake.go:61-63`), which has nothing to clear in a fight, and `start.go:131`'s before its re-ask at 132, harmless because `start` runs only in the void, where no fight happens (`start.go:24-26`); Task 9 Step 6 has the implementer confirm each function, so returning there leaves the world as it was | A third result (`StartPrompt` returning `ok`), so the compiler lists the callers |
| K25 | Admin commands are not exempt: an admin's builder prompt is refused in a fight and dropped when one starts, like a player's | `StartPrompt` cannot tell a builder's prompt from a player's without new plumbing; a builder mid-fight is a test-server edge; one rule keeps the drop simple. `TryCommand` still lets the admin command run in a fight (S48), so the admin reads the same line from the prompt gate | Mark builder prompts (a `StartBuilderPrompt` for the seven admin calls) and skip them in the refusal and the drop |
| K26 | A fight drops every open prompt, modal too, through the close that already drops a non-modal one (`clearNonModalPromptLocked`, renamed `clearPromptForRuleLocked`, clears any prompt on `CloseCombat`; `takeMenuAndNonModalPrompt` renamed `takeMenuAndPromptForRule`). The player reads the line that close already says, "You break off as the fight begins." (`menu.InterruptLine(menu.CloseCombat, "")`), then the prompt's `SetAsideLine` if it has one; `MenuChanged` re-sends the deck as for a talk (S50). Nothing half-answered runs: a cleared prompt's command never sees an answer (S51) | UNIFY: one close path, one line, already tested for non-modal prompts; renaming keeps the names true | A line naming the question ("You set your question aside as the fight begins.") |
| K27 | Typed play changes the same way on every client (telnet, Mudlet, the desktop): it is a game rule, not a deck rule. A line typed as an answer at the very moment a fight starts runs as an ordinary command, as a non-modal prompt's unrecognised line does today, except a line typed under a masked question, which K31 sets aside unsent | O1's words name commands, not the deck | |
| K28 | Picking a lock already on the keyring still works in a fight: that path asks nothing (`picklock.go:126-173` returns before `StartPrompt`). `OpenedUnder` stays: other rules (resting, busy) still use it, though it can no longer record a fight | O1 forbids questions, not the command | Refuse `picklock` in combat altogether (`AllowedInCombat: false`) |
| K29 | O3's server side is one field, `Top.Side []Button` (json `side,omitempty`): in the states that show Attack outside a fight (free and asleep), the buttons of the four move cells, built by the move cells' own provider (the first four of `Touch.CombatMoveOrder` that `MoveAvailable` allows, `pickMoves`, read fresh each build and never stored in the fight record), each with its move cell's grid cell, its content's shortcut id (keyed by the verb, so a fight that settles the same move in the same cell keeps the id) and `Plain`. `BuildTop` does not lay them on the grid (the T holds those cells) and skips them in its grid loop so their ids are not dropped; `currentFace` admits a move cell in those states (`sideShown`), so `Press` and `Open` take a Side id as the deck's. In a fight and in a choice state `Side` is nil. Attack comes from the top in both states | The smallest addition: the client gets four pressable buttons without drawing them on the deck; every id, press-time and stale rule is the deck's | A separate Health payload |
| K30 | A Side special attack presses as Attack's long level offers that move (O3: "each opening its pick"): out of a fight the move cell's provider reads the same `attackScan` (`moveItem` for its face and line, `moveLevel` for its pick), built once per build through `Context.Memo` (key `attack-scan`), which Attack's face now shares. `buttons.Walk` is not widened to Side (it visits `BuildTop(ctx).Top` only, `walk.go:33`, so guards 1, 5 and 6 never see a Side button): Side's lines and levels are Attack's long level's, which those guards walk, and two tests hold Side to it: Task 8's `TestAttack_ASideSpecialAttackIsTheLongLevelsMove` on an armed fighter, and Task 10's `TestTouchGuard_SideIsAttacksLongLevelInEveryScene` on every guard scene (the screen reader's, with a bow, carries one), both through one helper, `requireSideIsLongLevel` | UNIFY: one statement of how a move aims out of a fight; guard 9 pays for one room scan a build | Walk Side too and let the guards see it twice |
| K31 | **Taken without asking (security); the owner is told.** A fight dropping a masked question (a password) sets the next typed line aside unsent. Before O1 a fight never dropped a modal prompt; now (K26) a player typing a password as a fight starts would have that line run as a command (K27), and `.` and `` ` `` are the `say` and `chat` aliases (`_datafiles/world/dogmud/keywords.yaml:324-325`), so `.secret` would be said aloud. The close that drops a prompt (`clearPromptForRuleLocked`) sets a one-shot flag on the user record (`secretLineAside`, under `sessionMu`) when the player's input was masked as it dropped (`u.inputMasked`, the state `SyncTextMask` last sent, so a menu hiding the question counts as unmasked, as `inputMaskedLocked` reads it). `processInput` (`world.go`) asks `DiscardSecretLine` first for every typed line: the next hand-typed line (`CmdTyped` and not `CmdButton`) is dropped before the pager, the menu, the prompt and `TryCommand`, so it is never run, said, logged as a bad command or kept in history, and the player reads "You set that aside; nothing was sent." (`users.SecretLineAsideLine`). While the flag holds, `SyncTextMask` keeps the input masked (`inputMaskedLocked() \|\| secretLineAside`): the web client's command box stays a password field, so the half-typed secret stays hidden on screen and a screen reader treats it as a password field; telnet's echo stays `*` and `inputhistory.go` keeps the line out of history. After the line, `processInput`'s deferred `SyncTextMask` unmasks. The flag ends at the discard; on a new connection (`SyncTextMask`'s new-connection branch, which already starts a connection unmasked); and in `StartPrompt`'s own in-fight drop (K23), which runs while the masked line is being handled as the question's answer, so nothing is in flight, and which ends only a flag its own close set (one an earlier drop left pending stays). **Security review (2026-12-02):** a button press does not end it (it runs, nothing dropped, the input stays masked), because the half-typed secret is still in the box and ending the flag would unmask it. Telnet redraws the typed-so-far text after every prompt redraw; while masked it is drawn as the echo is (`term.MaskEcho`, one copy shared with `inputhandlers`) and nothing is suggested from it. The web client holds tick and trigger automation while the command box is a password field, through the same hold as an open menu, and empties the box when TEXTMASK turns it back to text, as a closed socket already does. **Residual risk:** the server cannot tell a line a client trigger sends from one typed by hand, so a third-party client's trigger (Mudlet, a telnet client) that fires while the flag holds takes the set-aside, and the next line typed (the secret) runs. Telnet's half-typed text stays masked on screen either way. **On reconnect** the new-connection branch clears the flag only when `SyncTextMask` runs (`enterWorld`, `world.go:330`, or after a line); a typed line the world loop handles before that has its discard run first, so it is still set aside: safe, it costs one command. No clock expiry: a player who was not typing loses one command, told so in one line. **Cost of "a press keeps the flag" (fix b3fab11a5):** a phone player who never types keeps a masked box, so the web client holds their ticks and triggers (`automationHeld`) and a screen reader treats the box as a password field until they type one line by hand; the owner is told. **Web round trip:** a chip, F-key macro or item-menu line sent while masked is hand-sent, takes the flag and is set aside; the box empties when `TEXTMASK:false` arrives, so a secret entered with Enter inside that one round trip would run. Small window, recorded as residual risk. **Superseded in part by O9 to O13 (Task 17):** on the web client the set-aside now holds only while the box has text: the server sends `SETASIDE:true/false`, the client answers an empty box with `Char.Input.Cleared` and the server ends the set-aside (`EndSecretLineAside`), so ticks and triggers run on. A report waits behind any client command still queued. Enter sends nothing until the unmask after that report, after any line sent while a set-aside holds (O12), and after `SETASIDE:true` finds a line of the client's still unanswered by `Char.Input.Done` (O13), until that line's Done or 2 seconds (hotinput.js `MENU_WAIT_CEILING_MS`; if hotinput.js does not load, nothing is inferred and O13 is off). That closes the round-trip window above on the web client except for a server more than 2 seconds behind; the third-party client trigger risk above remains | A password must never reach a channel; one lost command, named to the player, is the cheaper failure; no new config knob | Expire the flag after a short time (a round count from `config.yaml`), or drop only lines that do not start with a command word |

### Decisions taken while drafting the tasks

Each task's drafter made these calls inside the K decisions above; the controller's reconciliation (RC1 to RC13, listed below) is already applied to them.

| # | Reconciliation between the drafts |
|---|---|
| RC1 | Attack's pick at shapes follows B40 (K15) in Task 8 and guard 5 alike, with the same labels |
| RC2 | Guard 3's table half in Task 2, its config half only in Task 10 |
| RC3 | Task 4 leaves the mob planner alone (K10) |
| RC4 | Every `internal/buttons` change for the acting cell, `deckWays` and `HasOtherExits` is in Task 5; Task 7 writes only the provider |
| RC5 | A screen reader's Attack: no long press, the tap opens, the pick ends with "Special attacks" (K13; the words are O7's) |
| RC6 | Moves keep home `shortcut` and carry `Plain` (O6, K21) |
| RC7 | (Withdrawn by O5: four rows of two beside the bars, Task 12.) Health's Y is two rows of four (K18) |
| RC8 | The fight record's read and write stay apart; builds and presses run on the main loop (K19) |
| RC9 | Taunt's silence gate lives once, in `MoveAvailable(actor, "taunt")` |
| RC10 | One ref formatter, `combatTargetRef`, defined in Task 6 |
| RC11 | Task 10 builds on Task 6's `fight` and Task 7's `foeHeldBy`, and edits no fixture file of theirs |
| RC12 | One name and signature per symbol across the tasks (the Names section) |
| RC13 | Guard 1 keeps `isKnownButtonLine` |
| RC14 | (Withdrawn by O1: no kept Flee, so no such tests; Task 9 owns every no-questions-in-a-fight test, its deck guard included.) |

#### Tasks 1 to 4

| # | Decision | Why | If wrong |
|---|---|---|---|
| A1 | `Touch.Validate` trims, lowercases, drops blanks and repeats; an empty result takes the default. It does not drop unknown verbs | `ConfigSliceString.Set` splits `server set` input on commas without trimming (`config_types.go:164-167`); configs cannot import actions, so unknown verbs are the guard's job | Drop the cleaning and keep the raw list |
| A2 | `GetTouchConfig` clones the slice | The getter returns the struct by value but the slice shares the live backing array; Task 6 reads it every round | Return it as `GetPlaytestConfig` does |
| A3 | Spec guard 3's table half is written in Task 2, in `internal/usercommands/player_moves_guard_test.go`; its config half (the shipped `Touch.CombatMoveOrder`: only `PlayerMoves` verbs, no Rhetoric, no repeats, no `MoveAimItem` verb) lives only in Task 10's `internal/guards/touch_combat_move_order_guard_test.go` (reconciliation RC2; Task 2's weaker Go-default copy was removed) | The table half needs `actions.PlayerMoves`, which Task 2 creates, and the user command registry, which only usercommands sees; the config half must read the shipped file, which only the guards package does | Move the table half to Task 10 too |
| A4 | `MoveAvailable` answers every verb `CommandIsReady` gates except rally and warcry (including mob-only `hamstring`, `smother`, the alias `shoot`, and `taunt`), plus throw, venom-coat and cocoon. rally and warcry return false | K9 reads `MoveAvailable("taunt")`; rally and warcry have no availability gate (their only gates are "condition already held", a state), and nothing in this plan asks | Add rally and warcry as always available for plan 3e |
| A5 | Taunt's availability is "not silenced" | It is the only non-state gate in taunt's readiness, and K9 needs it; a silence is like a missing limb for a voice move. K5's list does not name it. Task 7's Taunt slot calls `actions.MoveAvailable(actor, "taunt")`, so the gate lives once (reconciliation RC9) | Make taunt's availability always true and keep silence in readiness only (then Task 7 reads the silence another way) |
| A6 | `fire`: ammo counts as availability, as K5 already lists | An empty bow with nothing to chamber cannot shoot until the player gets ammo, which no wait fixes; it is the same NotLoaded refusal ExecuteFire gives before any target, and `CommandIsReady` already reads it, so the gate stays one function. Consequence for Task 6: a fight that settled Fire and then runs out keeps Fire in its slot (K6 settles once); Task 6 decides whether that slot dims | Treat ammo as readiness: Fire stays offered with an empty quiver |
| A7 | throw: the throwable test is a new method in `internal/items`, `(ItemSpec) IsThrowable() bool` (beside `GetWeight`), and every site that compared the subtype calls it: `throw.go` (62, 232), `characters/inventory.go` (242, 743), `hooks/NewRound_AutoHeal.go` (324), `usercommands/inventory.go` (34) and `items/potion_conditions.go` (63). New `actions.CarriedThrowables` lists what a character carries that passes it. `findThrowItem` stays: it resolves a typed name, a different job, and its order (backpack, then bandolier) is the order `CarriedThrowables` documents | UNIFY: the test is pure item data (`Subtype == items.Throwable`), so it belongs where every caller can reach it; an `actions` copy could not be called from `characters` or `items`, which `actions` imports. A value receiver, as `GetWeight` has, so `it.GetSpec().IsThrowable()` compiles. What a typed `throw <name>` matches does not change (a non-throwable match still gets "isn't something you can throw"). `usercommands/inventory.go:137`'s `items.Throwable` is a filter's name-to-subtype table and stays | Keep the test in `actions` and leave the other sites comparing the subtype |
| A8 | venom-coat and cocoon call `mutations.HasMutation(c.Mutations, verb)` directly, the same call `mutationPreamble`'s gate 1 makes (`mutation_helpers.go:79`) | It is the existing check; a wrapper would be a second name for one line | Extract `ownsMutationActive` and have the preamble call it |
| A9 | The `Execute*` functions are not changed to call the availability helpers | `TestSpecialMoveAdmissionOrdering` (`command_readiness_drift_test.go:149-327`) pins each `Execute*`'s early-return conditions as literal source text; the behavioural drift test keeps them agreeing with `CommandIsReady` | Change both together and update the AST rows |
| A10 | Button words: "Venom coat" for venom-coat; every other Label is the verb capitalised | Plain English, two lines of at most six characters except Grapple and Throttle, which the client hyphenates | Owner picks other words |
| A11 | `HostileTo` excludes `LookForTrouble`'s "mob already in combat" skip, and keeps its downed and hidden skips out (they stay in LookForTrouble) | Those decide whether and whom to pick now, not whether the mob is hostile: a wolf fighting your friend is still hostile to you; a hidden player is still someone the mob would attack | Fold them in; the deck would then call a busy wolf not hostile |
| A12 | `HostileTo` logs a player with an unknown species, as LookForTrouble did | Keeps LookForTrouble's log unchanged. The deck will call it per visible mob per build, so a broken save logs more often than before | Move the log back into LookForTrouble and look the species up twice |
| A13 | `HostileTo`'s "already fighting you" test requires `user.UserId > 0` | A mob fighting a mob has target UserId 0; a zero-id record must not match (the same guard `TriggerCocoon` uses, `mutation_cocoon.go:24-28`) | |
| A14 | `behaviortree/actions_party.go engageHostilePlayerInRoom` (220-257) is not unified with `HostileTo` | It is a different, older rule (AutoAggro and not at peace, no hated-species path, grace left to `targeting.Commit`). Unifying it changes btree behaviour, which this plan does not own | File it as an issue, or fold it in here with its own characterisation test |
| A15 | `IsHealingPotion` lives in `internal/actions` as the skeleton names it | Binding name. `internal/items/potion_conditions.go` (which already hosts `AmbientBeneficial`, `IsDetox`, `PotionEffectConditionIds` and imports conditions) would be the more natural home | Move it to `items.IsHealingPotion` and rename in the skeleton |
| A16 | New exported `actions.FirstHealingPotion(char) (items.Item, bool)` | K10's slot needs "the first such item in quaff's own search order", skipping a potion a worn ambient bandolier already sustains, which quaff refuses (drink.go:263-269); one function keeps the order in one place, and Task 7's potion slot calls it (no loop of its own) | Task 7 writes its own loop |
| A17 | (Withdrawn by reconciliation RC3.) The survival planner's `pickHealingPotion` is not wired to `FirstHealingPotion`; the stub stays | Wiring it changes mob behaviour, which needs the owner's ask | File the wiring as its own issue for the owner |
| A18 | `modules/aicompanion/combat.go drinkablePotion` (651-660), which picks any drinkable potion, is left as it is | Making it call `IsHealingPotion` changes companion behaviour (it would stop drinking non-healing potions), which this plan does not own | Have it call `actions.FirstHealingPotion` too |

#### Tasks 5 and 9

| # | Decision | Why | If wrong |
|---|---|---|---|
| T5-1 | Named-cell places are extra keys in `uprightPlaces` and `sidewaysPlaces` that share a `place` with the T or other-exits key (Flee `{0,0}` beside Up, and so on) | `CellIndex` stays one lookup; `cellShown` keeps the two from ever showing together | A second table of combat places |
| T5-2 | `cellKinds` (cell to its one kind) is the closed check for the move, contextual and acting cells; `isShortcutCell` reads it; `shortcutCells` stays row 5's two | K2 and the names list give each combat cell one kind; row 5 keeps every kind | One shared kind list for all shortcut cells |
| T5-3 | `topSlots` is a package var (`Roles`, row 5, `combatCells`), replacing the per-build `slices.Concat` | Same order as before plus the combat cells; one allocation fewer per build (guard 9) | Keep the Concat per build |
| T5-4 | `CellActing` yields by `BuildTop` asking its provider first (through `providerButton`, so it gets a shortcut id; it is a shortcut cell through `cellKinds`, and `topCap`'s one other-exits place counts it, since the two never show together) and passing `otherExits` to `moveButtons`. It is asked ahead of the slot loop, not in it, because `moveButtons` needs the answer first. `deckWays` and `HasOtherExits` live here too, so `internal/buttons` changes in Task 5 only (reconciliation RC4); Task 7's provider owns "only when no other exits" (K11) by calling `HasOtherExits` | One Face call, no second walk, one reading of the exits | The provider could hide the other-exits button by a rule in `moveButtons` |
| T5-5 | `BuildTop` calls `EndFight` before the room and deck checks, for a player with no character or out of combat | A record must end even on a build that returns early (`TestFight_LastsTheFightAndNoLonger` covers a nil room) | Only in the combat path |
| T5-6 | `Fight` lives in `held` (`held.fight`), so `Forget` clears it with no new code; `FightOf` and `SetFight` copy the slices | K19 says the per-player record under the package mutex | |
| T5-7 | `Memo` lives in a lazily made map on `Context`; `Fresh` needs no change | S33's pattern; the map is made only when a combat provider asks | |
| T5-8 | `provider_test.go:14`'s `"flee"` case becomes `"dodge"` | After Task 5 `Register(FuncProvider{SlotName: "flee"})` succeeds and would leave a provider registered for the whole test binary | |
| T9-1 | (Withdrawn by O1, with T9-2 to T9-11: the kept Flee and its press are gone; the new Task 9's calls are K23 to K28.) Flee is added by `withKept` around `choiceTop` on every build, never stored in `choiceBuilt` | The brief's staleness question: nothing cached means nothing stale; a fight's end drops it at the next build while choice ids stay (tested) | Store it in `choiceBuilt` and key `heldChoice` on combat |
| T9-2 | (Withdrawn by O1.) One rule, `keptShown` (prompt state, a kept cell, in combat), read by `providerButton` and `currentFace`, so the kept Flee builds and presses through the existing `Press` | `Press` refuses any slot `cellShown` hides (`level.go:73`), and the prompt state hides Flee; one rule keeps build and press in step | A separate `PressKept` |
| T9-3 | (Withdrawn by O1.) New exported `buttons.IsKeptId(userId, id)`, with `keptCells = []string{CellFlee}` | `pressButtonAs` must tell Flee's id from any other held id under a prompt; `Site`'s "role flee" string is a log key, not an API | Compare `id == RoleId(uid, CellFlee)` (issues an id as a side effect) |
| T9-4 | (Withdrawn by O1.) The kept Flee sits first in the top slice (`slices.Concat(kept, choices)`), Cell from `CellIndex` (0 on both grids) | A new slice never touches the held choices; sorted order holds (cell 0 first) | Append at the end |
| T9-5 | (Withdrawn by O1.) `processInput` lets the cancel through only while `user.Character.IsInCombat()`; otherwise the press is dropped under a prompt as any press is | The fight may end between the press and its line; clearing a question then would be a surprise | Always cancel when the flag is set |
| T9-6 | (Withdrawn by O1.) New `users.(*UserRecord).SetPromptAside() bool`; `RoutePromptInput`'s non-modal branch calls the same unexported `setPromptAside(p)` | UNIFY: one path for both set-asides (K12 says "the same `sayPromptSetAside`"); `sayPromptSetAside` is unexported in `users` | |
| T9-7 | (Withdrawn by O1.) A modal prompt is set aside by Flee too (no special case) | K12: Flee cancels the question first, modal or not | Refuse Flee under a modal prompt |
| T9-8 | (Withdrawn by O1.) The `hadPrompt` redraw at `world.go:1236` also fires after a set-aside | Mirrors the non-modal path, where `RoutePromptInput` returns `hadPrompt` true | |
| T9-9 | (Withdrawn by O1.) Code for the kept cell goes in `choices.go` (file map), with the two one-line reads in `top.go` and `level.go`; tests in `choices_test.go` | File map row for Task 9 lists `choices.go`; `top.go` and `level.go` are the two places `cellShown` is read | A new `kept.go` |
| T9-10 | (Withdrawn by O1.) The real-prompt fixture lives in `internal/usercommands/touch_combat_prompt_test.go` (picklock via `picklockFixture`, password via `getTestUserAndRoom`), with the real Flee; the world routing tests use `StartPrompt` directly as the existing world tests do | Package `main` has no picklock fixture and no command-ready world (`runInputNoWorld` panics past the routing); `usercommands` has both, and runs `flee` for real (`IsDisengaging`) | Copy the picklock fixture into package `main` |
| T9-11 | (Withdrawn by O1.) `pressButtonAs` refuses a kept id out of combat silently (Site non-empty), as any held id under a prompt | Unchanged behaviour for every non-Flee case | Treat it as stale |

#### Tasks 6 to 8

| # | Decision | Why | If wrong |
|---|---|---|---|
| T1 | Two build memos, `combat-moves` and `combat-context`, not one plan struct | The move cells and the contextual cells read different state and live in two files (two tasks); each is still computed once per build (K20) | Merge into one `combatPlan` behind one key in Task 7 |
| T2 | "Settled" is `Fight.Moves != nil`; an empty non-nil list is "none settled" | `Fight` has no settled flag (Names section); without this a character with no move re-picks every build, and gear changed mid-fight would add moves | Add `Fight.Settled bool` in Task 5 |
| T3 | `fight`'s cleanup in `touch_interact_test.go` also calls `buttons.EndFight` | User 1's fight record otherwise leaks into the next test that builds a combat top (the record ends only on a build out of combat or `Forget`) | Every combat test calls `forgetDeck` instead, and other fight tests risk order-dependence |
| T4 | Fire's line uses `@<id>` when the combat target is a player | Typed `fire @N` resolves (`findPlayerByName`); in a PvP fight the skeleton's `#<id>` would leave fire dead | Make fire stale with a player target |
| T5 | (Settled by reconciliation RC9.) Taunt's availability calls `actions.MoveAvailable(actor, "taunt")`: Task 2's `moveAvailability` has a `taunt` case, "not silenced" (A4, A5), so the gate lives once | Task 2 confirmed the taunt case | |
| T6 | Taunt dims while the special-move timer runs, like the moves | Taunt claims the same timer (`combat_taunt.go:159, 175`); a dim button still presses (P6) | Never dim Taunt |
| T7 | The Assist line is `assist <member name>`, checked at the press through a new shared `assistMemberNamed` extracted from `Assist` | Bare `assist` goes to the leader (or, for the leader, the first fighting member), which may not be the member the slot means; the shared lookup makes the line run what the button shows (UNIFY) | Show Assist only when bare `assist` would pick that member |
| T8 | The potion slot's label is "Potion", the aria names the item ("Quaff Healing Salve") | The mockup reads "Potion" (S45); an item name rarely fits six characters | Label with the item's name |
| T9 | `carriedAnywhere` is a new helper beside `carries` | `carries` is backpack only by design (give, plant, sell look there); quaff and throw also look in the bandolier, so widening `carries` would let a give press name an item give cannot find. **Built:** the two keep their own pools but share one scan, `poolHolds(pool, ref)` beside `carries` (`touch_interact_locks.go`), which `inContainer` (`touch_interact_floor.go`) uses too; `carriedAnywhere` is `poolHolds` over the backpack or the bandolier | Widen `carries` and narrow give's buttons |
| T10 | `moveButtons`' exit reading moves into `buttons.deckWays`, with an exported `HasOtherExits` the acting cell calls. Both are written in Task 5 (reconciliation RC4), so `internal/buttons` changes in Task 5 only | UNIFY: one reading of "is there another exit" for the other-exits cell and K11 | Copy the loop into usercommands |
| T11 | (Settled by reconciliation RC4; `actingShown` removed.) Task 5's `BuildTop` asks `CellActing`'s provider first and passes the answer to `moveButtons`, so the other-exits button yields the cell; this task's provider only decides when it shows | Both are shown in the free state on one place; two buttons in one cell break the client | |
| T12 | Attack's moves level answers ok false when it would list nothing (no move, not fighting, not acting) | An empty level is a Back and nothing; Look avoids promising one | Keep the empty level |
| T13 | (Stands, reconciliation RC5.) On a screen reader Attack's face drops Long and LongOpens and the tap opens whenever its level lists something, that level ending with a "Special attacks" item (label and aria, O7; path step `moves`, internal) shown only when the moves level lists something, so it never opens an empty level; with nothing to pick and no move the face is dim and the tap runs a bare `attack` | D30: a role face's long press is not folded (`fold.go` folds items only), so the moves would be unreachable, and `walkScene`'s screen reader scene asserts no button has `Long` (`touch_interact_guard_test.go:237-239`), which a long Attack would fail at Task 8's commit | Fold role faces in `internal/buttons` instead (a Task 5 change) |
| T14 | In a fight the target pick lists what Attack's pick lists (R1: every shape, and each attackable creature seen clearly), the current target included | Cells stay put as the target changes (guard 4); `target` at the current target refuses as typed | Leave out the current target |
| T15 | An aimed move out of a fight with nothing to aim at runs bare (refused as typed, "bash whom?") and is not dim | Dim is reserved for the timer (K7); P6 lets a button press and be refused | Hide the move |
| T16 | "Foes" in a fight = hostile creatures seen clearly plus any other listed figure in `Attackers()` (a mob by `#N`, a player by `@N`) | K13's "one foe fighting you" and "several"; `HostileTo` already counts a creature aiming at you | Count `Attackers()` only |
| T18 | Flee's Face and Line gate on `Character.IsInCombat()`, never on `ctx.State` (controller note) | (Reason withdrawn by O1: there is no kept Flee under a prompt. The gate stands: it reads what Flee needs, and `cellShown` keeps the grid cell combat-only) | Gate on the state and give Task 9 its own Flee face |
| T17 | `combatTargetRef` formats an `ActorRef` as `#N` or `@N` in usercommands, defined once in Task 6 (the earliest task that needs it) and called by Task 8's fire item and Task 10's `topObject` (reconciliation RC10). Superseded in build: state.ActorRef.Ref() is the one formatter; hooks' actorRefToAttackCmd now calls it (it existed, contrary to this row) | No formatter exists (grep: `aimFigures` uses `fmt.Sprintf`, `FigureRef` only parses) | Add `actions.FigureRefOf` beside `FigureRef` and call it from all three |
| T19 | Task 6's bow helper is `holdLoadedBow(t, user)`, a wrapper with a cleanup around the existing `equipBow(c, loaded)` (`shoot_test.go:47`); the draft's own `equipBow(t, user)` would not compile beside it (controller reconcile, R12) | UNIFY, and one name per job in the package | |
| T20 | Built: a settled Fire with an empty quiver is not dimmed; the press refuses as typed (P6). With the foe in the next room the Fire cell is stale (Visible reads only this room); typed `fire #N <dir>` still works | Observed in the build | |

#### Task 10

| # | Decision | Why | If wrong |
|---|---|---|---|
| D1 | Every fixture's only move is `fire`, from a loaded bow | The seeded Human has no `BodyParts` and gmcp's fixture seeds no species, so `HasBodyPart` is false and no melee move is ever available (`anatomy.go:11-17`; `usercommands_test.go:327-336`); a bow is the smallest fixture that fills a move cell | Seed a species with legs and arms in both fixtures and add kick; more seeding, the same coverage |
| D2 | `walkScene` presses a top-level button only when its press succeeds; an undimmed face whose line refuses is not failed there, and each fight scene names its expected lines in `offers` | A face can show while its line refuses (an unseen target, K8), which guard 5's scenes exercise; failing there would make the sight scenes fail on correct behaviour | Fail every undimmed top face that refuses, and give the sight scenes their own walk |
| D3 | Guard 5 holds Attack's pick at shapes to B40 (the same figures as Consider), which contradicts K15's "players are never listed" at shapes | A sight guard outranks a list filter: see P1. Settled by reconciliation RC1: Task 8 is written to it and pins the same labels | |
| D4 | The real-fight send bound writes the shared cooldown directly (as `ClaimSpecialMove` writes it, `Balance.SpecialMoveCooldown` rounds) and runs it down with `Cooldowns.RoundTick`, instead of running `fire` | Running a shot in gmcp needs ammo, a hit roll and combat messaging, and the 2.3% fumble makes a send count flaky (`dogmud-writing-tests`); the deck only reads the cooldown | Run `fire` through `TryCommand` in a usercommands-side send count |
| D5 | (Withdrawn by O1: Task 10 has no choice guard now; Task 9's deck guard is `modules/gmcp`'s `TestButtons_AFightDropsTheQuestionAndTheDeckShowsTheFight`, beside the 3f talk one.) The choice guard is three tests in three packages: the deck and the flee in `usercommands`, the press and its flag in `gmcp`, the set-aside in `main` | Each half lives where its code is: `pressButtonAs` is in gmcp and `processInput` in package main, neither reachable from `usercommands`; the usercommands test sets the prompt aside with Task 9's `users.SetPromptAside`, the call `processInput` makes. These overlap Task 9's own press and routing tests (see the reconcile report: not settled) | One test in package main driving the press through gmcp: package main does not import the gmcp test helpers |
| D6 | The probe-based `TestButtonsWatch_AFightSendsAtMostThreeTimesInTenRounds` and `TheSendBoundCanFail` stay beside the real-provider bound | They prove the counting harness can fail with a known dim pattern; the real bound proves the providers keep to it | Delete the probe pair once the real pair is in |
| D7 | `costSides` drops its Attack probe, so "the free top" now measures the real Attack; it is armed with `armForFight` (a loaded bow) and asserts `Top.Side` is not empty, so it measures the out-of-fight Side build too (K29, K30); the bound is unchanged | The probe stood in for Attack's dim until 3c (its doc said so); keeping it would measure a provider that no longer ships | Keep the probe and add a fourth case for the real free top |
| D8 | A new list, `touchPlansBuilt`, fails a row still on a built plan, beside the archive check | The archive check fires only after the end-of-day move into `plans/completed/`, after the merge (see Step 7) | Rely on the archive and accept one red master commit if a row slips |
| D9 | No change to `internal/buttons/level_test.go` | Its `shapeViolations` runs on package-internal probes; the real-provider counterpart is `walkScene`, which now holds the same four rules on every walked root, so a second copy of the shape check is not needed (UNIFY) | Export a shape check from `buttons` for both |
| D10 | Guard 1's loop keeps `isKnownButtonLine` rather than adding `isKnownCommandLine` | A button line runs with `events.CmdButton` (no player aliases), and `isKnownButtonLine` is that form of the same check (`usercommands.go:682-702`); the seeded players have no aliases, so the two agree here | Assert both |
| D11 | (Settled by the reconcile, UNIFY.) `topObject` finds the potion with `actions.FirstHealingPotion` (Task 4), quaff's own order, bandolier included, so the guard and the slot can never disagree | One statement of the search order | |
| D12 | Fixture ids: usercommands uses Tasks 6 and 7's helpers (`holdLoadedBow`, `healingPotion`) and their ids; gmcp keeps bow 999983, potion 999984, condition 9301 | gmcp cannot import usercommands' test helpers; its 9999xx range matches its fixture's 999981 | Any free ids |

#### Tasks 11 and 12

| # | Decision | Why | If wrong |
|---|---|---|---|
| DD1 | (Withdrawn by O1: no kept button.) A kept button is drawn as a plain server cell (`srvCell`), never `choice: true`: Flee presses at once with no C19 wait for the next deck, as Flee on the combat deck does | Flee is not an answer; C19's "one tap, one answer" guards the answer list. A second quick Flee is refused by the game ("once a round", S17) | Draw it with `choiceCell` so it waits for the next deck like an answer |
| DD2 | (Withdrawn by O1.) `choiceCells` drops a kept button's cell from the slots the list pages over (`keptCells`), so a kept button never sits under a choice; at cell 0 (not a slot) this changes nothing today | One filter line makes "never paged or counted" true for any cell, not only 0 | Drop the filter; a keep on a slot cell would then overwrite a choice silently |
| DD3 | The Map tab in a fight: the exits button holds (`held`, greyed, no tap); the Dark tile stays as it is (live; its `look` is harmless in a fight) | The deck has no exits button in a fight (K1, S29); a live one on the Map would open 2b's exits list on both grids mid-fight | Leave the exits button dimmed and live as today (`model.combat`) |
| DD4 | (Restated after O1.) `fleeOf(top)` finds Flee as the command at deck cell 0 in state `combat`, and nothing in any other state. The client never learns Flee's id by name. It is internal to `touchdeck.js` (not exported) | K1 puts `CellFlee` on the up place, which is cell 0 on every deck grid (`T_PLACE.up = [0,0]`, `touchdeck.js:178`), and the Map's up arrow is its own cell 0 too | If the server ever puts another button at cell 0 in combat, mark Flee (a field on Button) and match that. **Superseded in build:** the server marks Flee (`Button.Flee`, json `flee,omitempty`, set by `placedButton` for `CellFlee`'s slot, quoted by `Signature`, pinned by the wire freeze) and `fleeOf` matches the mark, never a cell (owner UNIFY rule; no existing field named Flee honestly: its id is a random role id, its kind `command`, its home `fixed`) |
| DD5 | (Rewritten for O5.) The Health tab's grid is four rows of two (`healthShape`) to the right of the bars, at the deck's button size: 2*48+8+2*8 = 120px wide. At 360px the card body is about 344px (360 less the drawer's 12px padding and two 1px borders each side), leaving the bars about 220px after the 4px gap; each bar row's HP, SP and CP composite then has about 136px. Positions follow `fightPlaces` (superseded in build by DD22: `Button.Health`) so an empty slot keeps the others in place. **Height checked (O8, DD23):** the grid is 232px tall upright and did not fit the 30% card (about 160px of body on an upright S21); in a fight the Health card takes the Map's 45% cap, and sideways the grid is two rows of four, 112px, inside the Map's 156px floor. `touch-targets.test.js` checks the grid against the card body at every phone size in its matrix | O5's layout B; one size rule (guard 6). Unverified on a device: Task 14's headless check measures both widths, and that the grid's bottom lies inside the card in a fight, and shoots Health in and out of a fight, upright and sideways | Smaller buttons on Health only (breaks guard 6's one size), or the bars above the buttons |
| DD6 | (Withdrawn by O1 and O4: no kept button and no pref writes or fight-start edge.) "In a fight" (`inFight`) was state `combat` or a choice state whose top carries a kept button. Task 12 reads only `top.state === 'combat'` | Under a question mid-fight the Y kept Flee (K12) | |
| DD7 | (Withdrawn by O4: nothing is remembered.) The pref writes are seen in `applyDeck` (`_noteCombatLayout`) as Health becoming or stopping being the open tab since the last pass, in phone mode, deck on, in a fight. Switching from Health to another tab in a fight saves X | No event fires on tab open or close (S42); every path (tab bar, the card's close button, a tab switch) ends in `applyDeck`, and the jstest can drive it through `_drawerActive` as the Map rows do | Hook `_openDrawer`/`_closeDrawer` directly; then a tab switch needs its own case and `_exitTabbed`'s close needs a mode guard |
| DD8 | (Withdrawn by O4: Health never opens by itself.) Auto-open: only on the fight-start edge, only in phone mode with touch controls on, no tab open, keyboard down. Health stays open when the fight ends | The brief's conditions; the touch controls setting is added because the Y is part of them (Never draws no deck and no Y) | Close Health when the fight ends if it opened by itself (needs a flag) |
| DD9 | (Withdrawn by O4: no per-account layout.) The account is cleared on every new socket (`setAccount("")` in `onopen`) and set from `Char.Info.account` in the `Char` handler, beside the companion relay's own read of it. No account: reads X, saves nothing | A reconnect as another account must not save under the last one before its own `Char.Info` | |
| DD10 | The Health tab's grid hides while the keyboard is up, as the Map tab's grid does (`dashboard.js:783`), and with touch controls Never, and outside phone mode | One rule for the grids inside tabs; O3's buttons are touch controls | Draw it under the keyboard too |
| DD11 | The Health grid keeps `.deck-grid`'s dark ground (`--ink-deep`) on the vellum Health card, with rounded corners; `aria-label="Fight buttons"` (in and out of a fight it holds the buttons a fight uses, Attack included). The bars and the grid sit in one flex row (`:has(> #vitals-deck:not([hidden]))`) only while the grid shows, so column, slim and wide and a closed grid keep today's layout | The brass buttons' contrast pairs are measured on the deck ground (`webclient-colours.test.js`); on vellum the brass edge would not read. `:has` keeps the rule in CSS with no class toggled from JS. Unverified visually until Task 14 | Transparent like `#map-deck`, with a vellum contrast check; a class set in `applyDeck` instead of `:has` |
| DD12 | (Amended by O4: the stored-choice pair is withdrawn.) `cells` and `fightPlaces` share `otherSlot` | The UNIFY rule: no second copy of the slot formula | |
| DD13 | (Withdrawn by O4: `_opensHealth` is gone, and with it `_store()` and `_coarse()`.) | | |
| DD14 | (Withdrawn by O4.) The auto-open jstest stubbed `D._openDrawer` | | |
| DD15 | Combat test fixtures live in a new file, `tools/jstest/touchdeck-combat.test.js`, which Task 12 extends | Matches 3f's `touchdeck-choices.test.js`; CI runs every `*.test.js` | Task 13 adds the file to `docs/README.md` (the `tools/jstest/` row, line 110) and the README's `touchdeck.js` row (444) names plan 3c's functions |
| DD16 | (Withdrawn by O4: no account in the client's tests.) Test account names are `Ana` and `Bo` | | |
| DD17 | A level open on the shared deck state (Attack's pick, a special attack's pick, the moves level) is drawn on the Health grid whole with `levelCells`, as the deck draws it, while Health shows; the grids share the level (D2) and a change of grid starts at page 0 (`inView` includes `"vitals"`) | O3 says each special attack opens its pick; without drawing the level the pick would open on a deck the open tab hides | Close Health when a Health button opens a level, and show the level on the deck |
| DD18 | With nothing to draw (a choice state, no Char.Buttons yet) the Health grid shows eight empty slots and stays visible while Health is open; it never hides by state | The bars would jump sideways each time a question or the first deck arrived | Hide the grid in those states |
| DD19 | Out of a fight Attack is found in `top.top` by its role cell (`fightPlaces(s).attack`: upright row 2's fourth cell, `cols+3`; sideways row 4's first, 9), the cells `layout.go` gives it; Side's buttons go where their own move cells sit | The client reads the server's cells, never a name; the same places on both grids | Match Attack by its label |
| DD20 | In a fight the Health grid lists the top's own buttons by their deck cells, in the order [Flee, context 1], [move 1, move 2], [move 3, move 4], [context 2, context 3] (O3's order, `fightPlaces`); the upright deck has no context 3, so that slot is empty there | O3 lists Flee, the special attacks and the slots the fight brings forward; context 1 beside Flee keeps the four moves together in two rows | Moves first, Flee last |
| DD21 | The three grids pick their memo through one `_memoOf(which)` used by `_deckTap` and `_deckFingerDown`; `deckLongPress` names the grid by its parent | One reading instead of three ternaries | |
| DD22 | Built: the server sends each button's Health slot (`Button.Health`, json `health,omitempty`, 1-based, 0 = not on Health) from one table in `layout.go` (`healthSlots`, keyed by state: in a fight Flee 1, context-1 2, move-1 to move-4 3 to 6, context-2 7, context-3 8; free and asleep Attack 1, move-1 to move-4 3 to 6, Side included); `Signature` quotes it. The client's `healthCells(st, hs)` puts each button at `health - 1` and holds no copy of the deck's places: `fightPlaces` and `otherSlot` are gone (`cells` keeps its own other-exits formula, the main deck's). Supersedes DD12, DD19 and DD20's placement by deck cell; the order is unchanged (owner UNIFY rule; review of baa3a6aa8) | `fightPlaces` was a second, untested copy of `layout.go`'s combat places | |
| DD23 | Built for O8: `dashboard.js applyDeck` sets `deck-fight` on the tab card (`#dash-drawer`, never the root element, whose classes the keyboard watch observes) while touch controls are on and Char.Buttons' state is `combat`; any other state, `setButtons(null)` (a closed connection) and touch controls Never drop it. `dashboard.css` gives `#dash-drawer.deck-fight:has(#panel-vitals)` the Map's cap in the Map's own rule (one selector list, vh and dvh, the same `:not(.layout-column):not(.keyboard-open)` guards), so the numbers live once. `healthShape(deck, sideways)`: four rows of two upright, two rows of four sideways, Button.Health 1 to 8 laid row by row either way. **Taken without asking:** sideways the grid's own pad is 4px, not 8px: at the 156px floor the card body is 156 less the 2px cut and the 42px title bar, 112px, and two rows with an 8px pad are 120px (the bottom row would be cut by 8px on a 304px tall phone, by 2px at 360px); with a 4px pad they are 112px. **Known, not ruled:** the small iPhone in Safari (375 by 548) gets a 202px body at 45% for the 232px upright grid, so its last row scrolls by 30px; `touch-targets.test.js` pins that number (`HEALTH_SCROLLS`) so a change shows | O8; UNIFY: the Map's rule and floor, not a second copy; the client never decides "in a fight" itself | Raise the shared floor to 164px (the Map card grows 8px on short sideways phones) and keep the 8px pad; or give the small iPhone two rows of four upright too |

## Names this plan defines (every task uses these exactly)

- `internal/buttons`: `CellFlee = "flee"`, `CellMove1..CellMove4 = "move-1".."move-4"`, `CellContext1..CellContext3 = "context-1".."context-3"`, `CellActing = "acting"`; `combatCells` (Flee, the moves, the contexts, in that order); `cellShown` rows for them (combat only; `CellActing` free only; `shortcut-1` free and asleep); `checkProvider`: `CellFlee` like a role (no kind), move cells need `combat-move`, context cells `contextual`, `CellActing` `cancel`; `deckWays(ctx)` and `HasOtherExits(ctx *Context) bool` (one reading of the exits for the other-exits button and the acting cell); `Button.Plain bool` (json `plain,omitempty`, quoted by `Signature`; O6, K21); `Button.Health int` (json `health,omitempty`, quoted by `Signature`) from `healthSlots` (DD22); `Button.Flee bool` (json `flee,omitempty`, quoted by `Signature`; DD4 as built); `Top.Side []Button` (json `side,omitempty`, quoted by `Signature`; O3, K29), `sideCells` (the four move cells), `sideShown(state, cell string) bool`, `sideButtons(ctx *Context) []Button`, `placedButton(ctx *Context, slot string, shown bool) (Button, bool)` (`providerButton`'s body with the shown rule given); `Fight{Moves, Context []string; Swapped bool}`, `FightOf(userId int) (Fight, bool)`, `SetFight(userId int, f Fight)`, `EndFight(userId int)`; `(*Context).Memo(key string, build func() any) any`.
- `internal/actions`: `PlayerMove{Verb, Label string; Aim MoveAim}`, `MoveAim` with `MoveAimFoe`, `MoveAimNamed`, `MoveAimItem`, `MoveAimNone`; `PlayerMoves []PlayerMove`; `PlayerMoveFor(verb string) (PlayerMove, bool)`; `MoveAvailable(actor Actor, verb string) bool` (taunt included: not silenced); `CarriedThrowables(char *characters.Character) []items.Item`; `HostileTo(mob *mobs.Mob, user *users.UserRecord) bool`; `IsHealingPotion(it items.Item) bool`, `FirstHealingPotion(char *characters.Character) (items.Item, bool)`.
- `internal/items`: `(ItemSpec) IsThrowable() bool` (value receiver; the one throwable test, A7).
- `internal/configs`: `Touch{CombatMoveOrder ConfigSliceString}`, `(*Touch).Validate()`, `GetTouchConfig() Touch`; `config.yaml` top-level `Touch:`.
- `internal/users` (Task 9, O1): `StartPrompt` keeps its signature and returns `(nil, false)` in a fight; `clearPromptForRuleLocked` (was `clearNonModalPromptLocked`) and `takeMenuAndPromptForRule` (was `takeMenuAndNonModalPrompt`); K31: the field `secretLineAside bool`, `(*UserRecord).DiscardSecretLine() bool` (was `DiscardSecretLine(byHand bool)` until the security review: a press no longer calls it) and the const `SecretLineAsideLine = "You set that aside; nothing was sent."` (both in `userrecord.textmask.go`).
- Package `main` (Task 9, K31): `processInput` calls `DiscardSecretLine`; test `world_secret_line_test.go`.
- `internal/guards` (Task 9): `prompt_nil_check_guard_test.go` with `promptNilCheckProblems`, `startPromptTarget`, `isNilCheckOf`.
- `internal/usercommands`: `touch_combat.go` (`fleeProvider`, `moveProvider`, the settled moves memo `combat-moves`, `combatTargetRef(t state.ActorRef) (string, bool)`, `#N` for a mob, `@N` for a player); `touch_combat_context.go` (`contextProvider`, the ranking memo `combat-context`, `actingProvider`, `carriedAnywhere`); `touch_attack.go` (`attackProvider`, `attackScan`, `attackScanOf(ctx) *attackScan` with the memo key `attack-scan` (K30), the path step `moves`); `assistMemberNamed` in `assist.go`. Tests: `touch_combat_test.go`, `touch_attack_test.go`, `prompt_fight_test.go` (Task 9), `touch_combat_guard_test.go`, `player_moves_guard_test.go`; test helpers `holdLoadedBow`, `throwableFlask`, `armedFighter`, `moveOrder`, `forgetDeck`, `testMoveOrder`, `testBeastSpecies` (Task 6, `touch_combat_test.go`; Task 7 calls `forgetDeck`, Task 8 `armedFighter`, `moveOrder`, `forgetDeck` and `testMoveOrder`, Task 10 `forgetDeck`; `testBeastSpecies` is Task 6's own), `castSpell`, `healingPotion`, `foeHeldBy` (Task 7), `makeHostile`, `attackLevel`, `requireSideIsLongLevel` (Task 8; Task 10 calls `requireSideIsLongLevel`), `openAttackLevel` (Task 10).
- Tasks 18 to 21 (2026-12-04): `actions.FleePosition(c *characters.Character) FleeRefusal` (Task 19; `FleeGate` and `fleeVetoReason` call it); the Flee cell's face keys `flee` and `stand` (Task 19); the quest `command` event for `look` and `attack` through `questengine.NotifyCommand` (Task 18, no new Go name); guard `internal/guards/quest_command_issued_noun_guard_test.go` with `TestQuestTriggers_CommandIssuedTakesNoNoun` (Task 18). Tests: `TestQuest28_TypedWordsAloneMoveNothing` (`internal/questengine`), `TestLook_ACreatureRaisesTheCommandEvent` and `TestAttack_AStartedFightRaisesTheCommandEvent` (`internal/usercommands/quest_command_look_attack_test.go`), `TestSmoke_Quest28LessonsByButtonLinesAndTypedWords` and `TestSmoke_FleeInTheRingWaitsForTheLesson` (root, `coulee_spine_smoke_test.go`), `TestFleePosition_GrappleBeforeTheGround` (`internal/actions/flee_position_test.go`), `TestCombat_FleeCellShowsStandWhileDown` (`touch_combat_test.go`), `TestBreak_IsGoneForPlayersAndMobs` (`internal/usercommands`). Removed by Task 21: `usercommands.Break`, `mobcommands.Break`, the Attack level item keyed `break`. Added for O19 to O24 (Tasks 18 to 21): the quest 28 `look_at room 6258 noun guide` trigger (Task 18); `characters.TutorialHomeKey` (`"tutorial"`) and `characters.TutorialRespawnRoom` (6262), `rooms.CopyOfIn(template, near int) (int, bool)`, `hooks.respawnRoom(c *characters.Character) int`, `hooks.ResetTutorialHomeOnLeave` (Task 20); guard `TestPlayableSpecies_EachBodyHasASpecialAttack` in `internal/guards/playable_species_moves_guard_test.go` (Task 21). Tests: `TestCopyOfIn_FindsTheTemplateInTheSameCopy`, `TestTutorialHomeKey_IsNoChoosableHome`, `TestSetHome_NeverOffersTheTutorial`, `TestSmoke_DeathInTheTutorialWakesInTheProving`, `TestSuicide_PlayersCannotTypeIt`, `TestDeath_AtZeroHealthNeedsNoCommand` (Task 20); `TestAttack_AHumanInAFightAlwaysHasMoves` (Task 21). Removed by Task 20: `usercommands.Suicide`, `Character.LastSuicideRound` (the mob command `mobcommands.Suicide` stays).
- Client (Tasks 11 and 12): `touchdeck.js` `fleeOf(top)` (internal, Task 11), `healthShape(deck, sideways)` and `healthCells(st, hs)` (both exported; `sideways` added by O8, DD23; `otherSlot` and `fightPlaces` withdrawn by DD22), and each cell's `plain` (set by `srvCell`, read by `classOf`) and `health` (set by `srvCell`, read by `healthCells`); `dashboard.js` `_vitalsDeck`, `_vitalsMemo`, `_memoOf(which)`; the grid name `"vitals"`; the element `#vitals-deck` (`aria-label="Fight buttons"`). The client reads the wire's `plain` (O6) and `side` (O3). Withdrawn by O1, O4 and O5: `keptCells`, `withKeep`, `inFight`, `yShape`, `yCells`, `readChoice`, `writeChoice`, `combatLayoutKey`, `readCombatLayout`, `writeCombatLayout`, `setAccount`, `_account`, `_healthWasOpen`, `_store`, `_coarse`, `_noteCombatLayout`, `_opensHealth`, the storage key prefix `dogmud.combatLayout.`.

## File map

| File | Change |
|---|---|
| `internal/configs/config.touch.go` (new), `config.touch_test.go` (new), `configs.go`, `_datafiles/config.yaml` | Task 1 |
| `internal/actions/player_moves.go` (new), `command_readiness.go`, `player_moves_test.go` (new); `internal/items/itemspec.go`, `itemspec_throwable_test.go` (new), `potion_conditions.go`; `internal/characters/inventory.go`; `internal/hooks/NewRound_AutoHeal.go`; `internal/usercommands/throw.go`, `inventory.go`, `player_moves_guard_test.go` (new); `internal/guards/beast_move_gate_guard_test.go` | Task 2 |
| `internal/actions/hostility.go` (new), `hostility_test.go` (new); `internal/mobcommands/lookfortrouble.go`, `lookfortrouble_players_test.go` (new) | Task 3 |
| `internal/actions/healing_potion.go` (new), `healing_potion_test.go` (new), `healing_potion_shipped_test.go` (new) | Task 4 |
| `internal/buttons/layout.go`, `provider.go`, `top.go`, `level.go` (`currentFace` admits a Side cell), `protocol.go`, `fight.go` (new), `context.go`, `ids.go`, their tests; `modules/gmcp/gmcp.Buttons_test.go` (the wire freeze, `startDeckFight`'s cleanup) | Task 5 |
| `internal/usercommands/touch_combat.go` (new), `touch_combat_test.go` (new), `touch_interact_test.go` (`fight`'s cleanup) | Task 6 |
| `internal/usercommands/touch_combat_context.go` (new), `assist.go`, `touch_combat_test.go` | Task 7 |
| `internal/usercommands/touch_attack.go` (new), `touch_attack_test.go` (new); `touch_combat.go` (the move cells out of a fight, for `Top.Side`, Steps 7 to 11) | Task 8 |
| `internal/users/userrecord.go` (`StartPrompt`, the `secretLineAside` field), `userrecord.menu.go` (the combat drop, which sets the flag), `userrecord.textmask.go` (`DiscardSecretLine`; the mask holds while the flag does), `prompt_interrupt_test.go`; `world.go` (`processInput` sets the line aside, K31), `world_secret_line_test.go` (new); `internal/prompt/prompt.go` (docs); the 21 `StartPrompt` calls (S47): `internal/usercommands` (`password.go`, `picklock.go`, `guild.go`, `mail.go`, `renameself.go`, `deletecharacter.go`, `character.go`, `start.go`, `admin.item.go`, `admin.mudmail.go`, `admin.room.exits.go`, `admin.room.go`, `admin.server.go`, `admin.zone.go`), `internal/behaviortree/portal_stake.go` and `modules/auctions/auctions.go`; `internal/usercommands/prompt_fight_test.go` (new); `modules/gmcp/gmcp.Buttons_test.go` (the deck guard); `internal/buttons/state_test.go`; `internal/guards/prompt_nil_check_guard_test.go` (new) | Task 9 |
| `internal/buttons/coverage.yaml`; guard tests in `internal/usercommands` (`touch_combat_guard_test.go` new, `touch_interact_guard_test.go`, `button_roundtrip_test.go`, `button_home_guard_test.go`), `internal/guards` (`touch_combat_move_order_guard_test.go` new, `touch_coverage_guard_test.go`), `modules/gmcp/gmcp.ButtonsCost_test.go` | Task 10 |
| `static/js/touchdeck.js`, `dashboard.js`, `dashboard.css`; `tools/jstest/touchdeck-combat.test.js` (new), `touchdeck-buttons.test.js`, `dashboard-deck.test.js` | Task 11 |
| `webclient-pure.html`, `touchdeck.js`, `dashboard.js`, `dashboard.css`, `tools/jstest/touchdeck-combat.test.js`, `dashboard-deck.test.js`, `tools/webclient-tests/touch-frame.js` | Task 12 |
| `context.md` files, `docs/README.md`, the spec, `docs/PATCH_NOTES.md` | Task 13 |
| `internal/users/userrecord.textmask.go`, `userrecord.go`, `userrecord.textmask_test.go`; `modules/gmcp/gmcp.go`, `gmcp.CharOp.go` and its test; `webclient-pure.html`; `tools/jstest/webclient-automation-pause.test.js`; `internal/users/context.md`, `modules/gmcp/context.md`, `docs/PATCH_NOTES.md` | Task 17 |
| `_datafiles/world/dogmud/quests/28-waking_to_gaius.yaml`; `internal/usercommands/look.go`, `attack.go`, `quest_command_look_attack_test.go` (new); `internal/questengine/quest28_teaching_steps_test.go`, `context.md`; `coulee_spine_smoke_test.go`; `internal/guards/quest_command_issued_noun_guard_test.go` (new); `tools/jstest/fixtures/quest-28.json` (regenerated); `.claude/skills/dogmud-authoring-quests/SKILL.md`; `docs/PATCH_NOTES.md` | Task 18 |
| `internal/actions/flee.go`, `flee_position_test.go` (new); `internal/usercommands/touch_combat.go`, `touch_combat_test.go`; `internal/buttons/top.go`, `ids.go` (the `RoleId` doc), `top_test.go`, `coverage.yaml`, `context.md`; `internal/usercommands/context.md`; `docs/PATCH_NOTES.md` | Task 19 |
| `_datafiles/world/dogmud/behaviors/rooms/newcomer_antechamber/6262.yaml`, `6467.yaml` (comments); `28-waking_to_gaius.yaml` (the flee trigger's comment); `coulee_spine_smoke_test.go`; `internal/characters/respawn_home.go`, `respawn_home_test.go`; `internal/rooms/ephemeral.go`, `ephemeral_copy_test.go` (new); `internal/hooks/Respawn_PlayerTeleport.go`, `RoomChange_ResetTutorialHome.go` (new), `hooks.go`; `internal/usercommands/start.go`, a `sethome` test; delete `internal/usercommands/suicide.go` and `_datafiles/world/dogmud/templates/help/suicide.template`; modify `internal/usercommands/usercommands.go`, `usercommands_test.go`, `internal/characters/character.go`, `dogmud/keywords.yaml`, `internal/buttons/coverage.yaml`, `internal/guards/messaging_surface_guard_test.go`, the death tests (`internal/hooks`), the stale comments (`CharacterDied_RouteDeath.go` and its test, `characters/validate.go`, `characters/die.go`, `internal/combat/context.md`), `internal/hooks/context.md`, the spec, `docs/PATCH_NOTES.md` | Task 20 |
| Delete `internal/usercommands/break.go`, `internal/mobcommands/break.go`, `_datafiles/world/default/templates/help/break.template`, `_datafiles/world/dogmud/templates/help/break.template`; modify `internal/usercommands/usercommands.go`, `internal/mobcommands/mobcommands.go`, both `keywords.yaml`, `internal/buttons/coverage.yaml`, `internal/usercommands/touch_attack.go`, the tests Task 21 names, `internal/guards/messaging_surface_guard_test.go`, `internal/events/context.md`, `modules/gmcp/context.md`, the spec, `docs/PATCH_NOTES.md`, this plan's Task 14; new `internal/guards/playable_species_moves_guard_test.go` | Task 21 |
| This plan's Task 16 (the punchlist) | Task 22 |

## Task list

1. `Touch.CombatMoveOrder` config (K6, K16).
2. `actions.PlayerMoves` and `MoveAvailable`, `CommandIsReady` reading the same gates (K3 to K5).
3. `actions.HostileTo`, `lookfortrouble` calling it (K14).
4. `actions.IsHealingPotion` and `FirstHealingPotion` (K10).
5. `internal/buttons`: the combat cells, the acting cell's place, the fight record, `Plain`, `Side`, `Memo` (K1, K2, K11, K19, K20, K21, K29).
6. Flee and the four move cells (K6 to K8).
7. The contextual cells and Cancel's acting cell (K9 to K11).
8. The Attack role: tap, pick and the moves level (K13, K15); the special attacks out of a fight for `Top.Side` (K29, K30).
9. No questions in a fight (O1; K23 to K28); a half-typed password set aside (K31).
10. Guards 1 to 6 and 9 for the combat state; the coverage table.
11. Client: the combat top (plain special attacks), the Map tab per state (K17, K21).
12. Client: Health's buttons in and out of a fight (K18; O3 to O5).
13. Docs.
14. Full gate and the headless check.
15. PR.
16. Malia's check on the S21.
17. O9: the set-aside holds only while the web client's box has text (O9 to O13).
18. Quest 28 advances on the action, not the words (O14, O19, O20).
19. Flee's cell shows what unblocks it (O15, O21).
20. The tutorial's effigy fight: no flee before Dewey asks; a death wakes in the Proving; `suicide` leaves the player's commands (O17, O22, O23).
21. `break` leaves the game; every playable species has a special attack (O16, O24).
22. Malia's list, revised for Tasks 18 to 21.

---

### Task 1: `Touch.CombatMoveOrder` config (K6, K16)

**Files:**
- Create: `internal/configs/config.touch.go`
- Create: `internal/configs/config.touch_test.go`
- Modify: `internal/configs/configs.go` (`Config` struct 44-81: new field after `Playtest` at 74; `Validate` 244-276: new call after `c.Playtest.Validate()` at 264)
- Modify: `_datafiles/config.yaml` (new top-level `Touch:` section between the `Logging:` block, which ends at 2689, and the banner that opens `SpecialRooms`, 2691)

Helpers the tests call, all in package `configs`: `loadConfig(document []byte) (Config, error)` (`configs.go:527`), `repoFile(t *testing.T, parts ...string) string` (`steal_min_rank_test.go:15`), `GetTouchConfig` (new here).

- [ ] **Step 1: Write the failing tests**

Create `internal/configs/config.touch_test.go`:

```go
package configs

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// k6CombatMoveOrder is plan 3c's K6 order, written out here so a change to
// the Go default is a change to this test too.
var k6CombatMoveOrder = ConfigSliceString{
	`fire`, `bash`, `trip`, `kick`, `grapple`, `pounce`, `maul`, `rake`,
	`gore`, `throttle`, `drain`, `venom-coat`, `cocoon`,
}

// K6, K16: a config with no Touch section takes the shipped order. Test
// binaries and any server whose config.yaml omits the key read this default.
func TestTouch_AbsentKeyTakesTheK6Order(t *testing.T) {
	cfg, err := loadConfig([]byte("Server:\n  MudName: test\n"))
	require.NoError(t, err)
	require.Empty(t, cfg.Touch.CombatMoveOrder, "premise: the document names no Touch section")
	cfg.Validate()
	require.Equal(t, k6CombatMoveOrder, cfg.Touch.CombatMoveOrder)
}

// dogmud-balance-config: the Go default equals what ships, and the shipped
// file really names the key (an absent key would fall back to the default,
// and this test would compare the default with itself).
func TestTouch_ShippedOrderIsTheDefault(t *testing.T) {
	raw, err := os.ReadFile(repoFile(t, "_datafiles", "config.yaml"))
	require.NoError(t, err)
	cfg, err := loadConfig(raw)
	require.NoError(t, err)
	require.NotEmpty(t, cfg.Touch.CombatMoveOrder,
		"config.yaml must name Touch.CombatMoveOrder; read before Validate, so a default cannot stand in for it")
	cfg.Validate()
	require.Equal(t, ConfigSliceString(defaultCombatMoveOrder), cfg.Touch.CombatMoveOrder)
	require.Equal(t, k6CombatMoveOrder, cfg.Touch.CombatMoveOrder)
}

// An operator's list (config-overrides.yaml, or `server set` splitting on
// commas without trimming) is trimmed, lowercased and stripped of blanks and
// repeats; a list with nothing left takes the default.
func TestTouch_ValidateCleansTheList(t *testing.T) {
	tc := Touch{CombatMoveOrder: ConfigSliceString{` Bash`, `bash`, ``, `KICK `, ` fire`}}
	tc.Validate()
	require.Equal(t, ConfigSliceString{`bash`, `kick`, `fire`}, tc.CombatMoveOrder)

	blank := Touch{CombatMoveOrder: ConfigSliceString{` `, ``}}
	blank.Validate()
	require.Equal(t, k6CombatMoveOrder, blank.CombatMoveOrder)
}

// GetTouchConfig hands out its own copy of the list: a caller that edits
// what it was given never edits the live config.
func TestGetTouchConfig_HandsOutACopy(t *testing.T) {
	first := GetTouchConfig()
	require.NotEmpty(t, first.CombatMoveOrder)
	first.CombatMoveOrder[0] = `changed`
	require.NotEqual(t, `changed`, GetTouchConfig().CombatMoveOrder[0])
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/configs/ -run 'TestTouch_|TestGetTouchConfig_' -count=1`
Expected: FAIL to compile: `cfg.Touch undefined (type Config has no field or method Touch)`, `undefined: Touch`, `undefined: defaultCombatMoveOrder`, `undefined: GetTouchConfig`.

- [ ] **Step 3: Create `internal/configs/config.touch.go`**

```go
package configs

import (
	"slices"
	"strings"
)

// Touch holds the web client's touch command bar settings (plan 3c; spec
// docs/superpowers/specs/2026-11-27-touch-command-bar-design.md, D35).
// Telnet, Mudlet and the desktop never read them. This plan ships one key;
// the other D35 keys arrive with the plans that read them.
type Touch struct {
	// CombatMoveOrder is the order a fight fills the deck's four special-move
	// cells in: the first four the character can do (actions.MoveAvailable),
	// settled when the fight starts. Every name must be a player special move
	// (actions.PlayerMoves) other than throw, none a Rhetoric verb, and none
	// listed twice; a guard in internal/guards (plan 3c Task 10) checks the
	// shipped list, because this package cannot import internal/actions.
	CombatMoveOrder ConfigSliceString `yaml:"CombatMoveOrder"`
}

// defaultCombatMoveOrder is the shipped order (config.yaml
// Touch.CombatMoveOrder, plan 3c K6): Fire first for a bow, then the
// mockup's Bash, Trip, Kick and Grapple, then the beasts' moves, then the
// two mutations. config.touch_test.go pins it equal to the shipped list.
var defaultCombatMoveOrder = []string{
	`fire`, `bash`, `trip`, `kick`, `grapple`, `pounce`, `maul`, `rake`,
	`gore`, `throttle`, `drain`, `venom-coat`, `cocoon`,
}

// Validate trims and lowercases each name, drops blanks and repeats, and
// restores the default when nothing is left (an absent key, or an operator
// list of blanks). It does not check the names against the move table; the
// guard in internal/guards does.
func (t *Touch) Validate() {
	clean := make(ConfigSliceString, 0, len(t.CombatMoveOrder))
	seen := make(map[string]bool, len(t.CombatMoveOrder))
	for _, name := range t.CombatMoveOrder {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == `` || seen[name] {
			continue
		}
		seen[name] = true
		clean = append(clean, name)
	}
	if len(clean) == 0 {
		clean = append(ConfigSliceString(nil), defaultCombatMoveOrder...)
	}
	t.CombatMoveOrder = clean
}

// GetTouchConfig returns the Touch section with its own copy of the list, so
// a caller that edits what it was given never edits the live config.
func GetTouchConfig() Touch {
	ensureConfigValidated()

	configDataLock.RLock()
	defer configDataLock.RUnlock()
	t := configData.Touch
	t.CombatMoveOrder = slices.Clone(t.CombatMoveOrder)
	return t
}
```

- [ ] **Step 4: Wire it into `internal/configs/configs.go`**

In `Config` (44-81), after `Playtest Playtest \`yaml:"Playtest"\`` (74) and its blank line, add:

```go
	// Touch is the web client's touch command bar (plan 3c).
	Touch Touch `yaml:"Touch"`

```

In `Validate` (244-276), after `c.Playtest.Validate()` (264), add:

```go
	c.Touch.Validate()
```

- [ ] **Step 5: Run the tests that do not read the shipped file**

Run: `go test ./internal/configs/ -run 'TestTouch_AbsentKeyTakesTheK6Order|TestTouch_ValidateCleansTheList|TestGetTouchConfig_' -count=1`
Expected: `ok`.

Run: `go test ./internal/configs/ -run 'TestTouch_ShippedOrderIsTheDefault' -count=1`
Expected: FAIL: `config.yaml must name Touch.CombatMoveOrder`.

- [ ] **Step 6: Ship the section in `_datafiles/config.yaml`**

Check first: line 2689 is `  LogLevel: "debug"                            # debug, info, warn, error`, 2690 is blank, 2691 is the `####` line that opens `Special Rooms`. Insert after the blank line 2690, before that banner:

```yaml
################################################################################
#
#   Touch
#   The web client's touch command bar on a phone (plan 3c; spec D35).
#   Telnet, Mudlet and the desktop never read these.
#
################################################################################
Touch:
  # - CombatMoveOrder -
  #   The order a fight fills the deck's four special-move buttons in. When
  #   a fight starts, the deck takes the first four moves on this list that
  #   the character can do at all (its body, its species, a ranged weapon
  #   with something to shoot, its mutations) and keeps them until the fight
  #   ends. A move left off the list never gets a combat button; it is still
  #   offered by Attack's long press.
  #   Every name must be a player special move (internal/actions
  #   PlayerMoves). taunt, rally and warcry live under Cast, and throw needs
  #   an item, so none of them belongs here. A guard test enforces both.
  CombatMoveOrder: [fire, bash, trip, kick, grapple, pounce, maul, rake, gore, throttle, drain, venom-coat, cocoon]

```

- [ ] **Step 7: Run the package and see it pass**

Run: `go test ./internal/configs/ -count=1`
Expected: `ok` (the four new tests and every existing one, including `TestDisplayConfigData*`, which counts keys on both sides and so takes the new leaf on both).

- [ ] **Step 8: Sabotage**

(a) In `Touch.Validate` delete the line `clean = append(ConfigSliceString(nil), defaultCombatMoveOrder...)`. Run step 7: `TestTouch_AbsentKeyTakesTheK6Order`, `TestTouch_ValidateCleansTheList` and `TestGetTouchConfig_HandsOutACopy` FAIL (the default never lands; the getter test fails at `NotEmpty`). Restore the exact line.
(b) In `defaultCombatMoveOrder` change the last row to `` `gore`, `throttle`, `drain`, `venom-coat`, `` (dropping `cocoon`). Run step 7: `TestTouch_ShippedOrderIsTheDefault` FAILS (default and shipped differ) and `TestTouch_AbsentKeyTakesTheK6Order` FAILS. Restore the exact line `` `gore`, `throttle`, `drain`, `venom-coat`, `cocoon`, ``.
(c) In `GetTouchConfig` delete `t.CombatMoveOrder = slices.Clone(t.CombatMoveOrder)` (and the now unused `"slices"` import). Run step 7: `TestGetTouchConfig_HandsOutACopy` FAILS. Restore both, re-run: `ok`.

- [ ] **Step 9: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test . ./internal/guards/ ./internal/configs/ -count=1` (`ok` three times).

```bash
git add internal/configs/config.touch.go internal/configs/config.touch_test.go internal/configs/configs.go _datafiles/config.yaml
git commit -F - <<'EOF'
feat(configs): Touch.CombatMoveOrder, the order a fight fills the deck's move cells (#779, plan 3c K6)

A new top-level Touch section with one key, CombatMoveOrder, shipped
in config.yaml as fire, bash, trip, kick, grapple, pounce, maul, rake,
gore, throttle, drain, venom-coat, cocoon. The Go default equals the
shipped list and a test reads the shipped file to prove it. Validate
trims, lowercases and drops repeats; an empty list takes the default.
GetTouchConfig hands out its own copy of the list.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 2: `actions.PlayerMoves` and `MoveAvailable`, `CommandIsReady` reading the same gates (K3 to K5)

**Files:**
- Create: `internal/actions/player_moves.go` (`MoveAim`, `PlayerMove`, `PlayerMoves`, `PlayerMoveFor`, `MoveAvailable`, `moveAvailability`, the per-verb availability helpers, `CarriedThrowables`)
- Modify: `internal/actions/command_readiness.go` (`CommandIsReady` 25-149: each case's availability half calls the helper)
- Modify: `internal/items/itemspec.go` (new method `(ItemSpec) IsThrowable() bool`, beside `GetWeight`, decision A7)
- Create: `internal/items/itemspec_throwable_test.go`
- Modify, the throwable test calls `IsThrowable` (A7): `internal/items/potion_conditions.go` (`AmbientBeneficial`, 63), `internal/characters/inventory.go` (242 and 743), `internal/hooks/NewRound_AutoHeal.go` (324), `internal/usercommands/inventory.go` (34), `internal/usercommands/throw.go` (62 and 232)
- Modify: `internal/guards/beast_move_gate_guard_test.go` (`TestBeastMoveGatesNeverReadTheAttackFamily` 52-76: parses `player_moves.go` too, and its gate set names the beast availability helpers)
- Create: `internal/actions/player_moves_test.go`
- Create: `internal/usercommands/player_moves_guard_test.go`

Existing tests that must stay green unchanged: `command_readiness_test.go` (14 tests, 37-196), `command_readiness_drift_test.go` (`TestCommandReadinessDrift` 789 with its rows 829-1507, `TestSpecialMoveAdmissionOrdering` 149, `TestTauntRallyWarcryAdmissionOrdering` 329, the wrapper tests 483 and 600), `action_readiness_test.go` (`TestActionReadinessDrift` 88), `combat_fire_test.go` (`TestCommandIsReady_ShotWaitsForTheCooldown` 415). `TestSpecialMoveAdmissionOrdering` pins the `Execute*` functions' literal conditions as source text, so those functions are left alone. One AST guard does parse `command_readiness.go`: `internal/guards/beast_move_gate_guard_test.go:52-76` (`TestBeastMoveGatesNeverReadTheAttackFamily`) reads `CommandIsReady`, every `CanUse*` in `combat/ai.go` and every beast `Execute*` in `actions/combat_*.go` for an attack-family read (`NaturalAttack`, `SpeciesIsClawed` and the rest). After this task the beast gates live in `player_moves.go`'s helpers, which that guard would not see, so Step 6 widens it.

Helpers the tests call, all in package `actions` test files: `newTestMob(t, cfg func(*mobs.Mob)) *mobs.Mob` (`command_readiness_test.go:17`; in combat against user 1), `seedConditionsForTest() func()` and `readinessSilencedConditionId` (`command_readiness_test.go:145-154`), `driftBow(loaded bool) items.Item` (`command_readiness_drift_test.go:1772`), `setCraftingForTest(m *mobs.Mob)` (`:1780`), `setDriftAggroMobTarget(m *mobs.Mob, targetID int)` (`:720`), `MobActor{Mob, Room}`, `specialMoveVerbs` (`action_readiness.go:28`). In usercommands: `seedAllRegistries() func()` (`usercommands_test.go:115`), `userCommands` (`usercommands.go:69`), `actionspec.SpecFor` (`actionspec/action.go:144`), `skills.Rhetoric`.

- [ ] **Step 1: Write the failing tests**

Create `internal/actions/player_moves_test.go`:

```go
package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seedMoveSpecies seeds the bodies the MoveAvailable tests stand on, ids 7350
// onward so they never meet the drift test's 7300 to 7314. SpeciesId 0 stays
// unseeded: a body with no parts.
func seedMoveSpecies(t *testing.T) {
	t.Helper()
	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{
		7350: {SpeciesId: 7350, Name: "move-human", BodyParts: []string{"arms", "hands", "legs"}},
		7351: {SpeciesId: 7351, Name: "move-clawed", BodyParts: []string{"legs", "mouth"}, NaturalAttack: items.Claws,
			BeastMoves: []string{"rake", "pounce"}},
		7352: {SpeciesId: 7352, Name: "move-basher", BodyParts: []string{"arms", "legs"}, NaturalBash: true},
		7353: {SpeciesId: 7353, Name: "move-hands-clawed", BodyParts: []string{"arms", "hands", "legs"}, NaturalAttack: items.Claws,
			BeastMoves: []string{"rake"}},
	}))
}

// moveThrowable is a one-use throwable flask.
func moveThrowable(id int) items.Item {
	return items.Item{ItemId: id, Uses: 1, Spec: &items.ItemSpec{
		ItemId: id, Name: "test flask", Type: items.Object, Subtype: items.Throwable, Uses: 1,
	}}
}

// moveArrows is a bundle of arrows driftBow can chamber.
func moveArrows() items.Item {
	return items.Item{ItemId: 2, Uses: 10, Spec: &items.ItemSpec{
		ItemId: 2, Name: "arrows", Type: items.Ammo, AmmoTag: "arrows",
	}}
}

// K3: the table, pinned whole in K6's order with throw before the two
// mutations, so a new move or a changed button word is a deliberate change.
// Each word fits the deck's two lines of six characters; the client
// hyphenates Grapple and Throttle.
func TestPlayerMoves_TheTable(t *testing.T) {
	require.Equal(t, []PlayerMove{
		{Verb: `fire`, Label: `Fire`, Aim: MoveAimNamed},
		{Verb: `bash`, Label: `Bash`, Aim: MoveAimFoe},
		{Verb: `trip`, Label: `Trip`, Aim: MoveAimFoe},
		{Verb: `kick`, Label: `Kick`, Aim: MoveAimFoe},
		{Verb: `grapple`, Label: `Grapple`, Aim: MoveAimFoe},
		{Verb: `pounce`, Label: `Pounce`, Aim: MoveAimFoe},
		{Verb: `maul`, Label: `Maul`, Aim: MoveAimFoe},
		{Verb: `rake`, Label: `Rake`, Aim: MoveAimFoe},
		{Verb: `gore`, Label: `Gore`, Aim: MoveAimFoe},
		{Verb: `throttle`, Label: `Throttle`, Aim: MoveAimFoe},
		{Verb: `drain`, Label: `Drain`, Aim: MoveAimFoe},
		{Verb: `throw`, Label: `Throw`, Aim: MoveAimItem},
		{Verb: `venom-coat`, Label: `Venom coat`, Aim: MoveAimNone},
		{Verb: `cocoon`, Label: `Cocoon`, Aim: MoveAimNone},
	}, PlayerMoves)
}

// K3, K4, D13: PlayerMoveFor finds every move in the table and nothing
// else: no Rhetoric verb, and none of the variants Kick and Trip run.
func TestPlayerMoveFor_FindsEveryMoveAndNoOther(t *testing.T) {
	for _, m := range PlayerMoves {
		got, ok := PlayerMoveFor(m.Verb)
		require.True(t, ok, m.Verb)
		require.Equal(t, m, got)
	}
	for _, verb := range []string{`taunt`, `rally`, `warcry`, `stomp`, `knee`, `tailsweep`, `attack`, ``} {
		_, ok := PlayerMoveFor(verb)
		assert.False(t, ok, "%q is not a player special move", verb)
	}
}

// K5: every move in the table has an availability check, and so does every
// verb CommandIsReady gates except rally and warcry, whose only gates are
// state (the condition already held).
func TestMoveAvailable_EveryMoveAndReadinessVerbHasACheck(t *testing.T) {
	for _, m := range PlayerMoves {
		_, ok := moveAvailability[m.Verb]
		assert.True(t, ok, "PlayerMoves verb %q has no availability check", m.Verb)
	}
	for verb := range specialMoveVerbs {
		if verb == `rally` || verb == `warcry` {
			continue
		}
		_, ok := moveAvailability[verb]
		assert.True(t, ok, "CommandIsReady verb %q has no availability check", verb)
	}
}

// K5: availability is the body, the species, a ranged weapon with something
// to shoot, a throwable carried, a mutation owned, and (taunt) a voice.
func TestMoveAvailable_ReadsTheBodyTheGearAndTheMutations(t *testing.T) {
	seedMoveSpecies(t)
	t.Cleanup(seedConditionsForTest())
	asSpecies := func(id int) func(*mobs.Mob) { return func(m *mobs.Mob) { m.Character.SpeciesId = id } }
	cases := []struct {
		name  string
		verb  string
		setup func(*mobs.Mob)
		want  bool
	}{
		{"kick with legs", `kick`, asSpecies(7350), true},
		{"kick with no legs", `kick`, nil, false},
		{"trip with legs", `trip`, asSpecies(7350), true},
		{"grapple with arms", `grapple`, asSpecies(7350), true},
		{"grapple with no arms", `grapple`, asSpecies(7351), false},
		{"bash with no shield", `bash`, asSpecies(7350), false},
		{"bash by nature", `bash`, asSpecies(7352), true},
		{"rake for a listed handless beast", `rake`, asSpecies(7351), true},
		{"rake with hands", `rake`, asSpecies(7353), false},
		{"pounce for a listed legged beast", `pounce`, asSpecies(7351), true},
		{"maul not listed", `maul`, asSpecies(7351), false},
		{"drain not listed", `drain`, asSpecies(7351), false},
		{"fire with a loaded bow", `fire`, func(m *mobs.Mob) { m.Character.Equipment.Weapon = driftBow(true) }, true},
		{"fire with an empty bow and arrows", `fire`, func(m *mobs.Mob) {
			m.Character.Equipment.Weapon = driftBow(false)
			m.Character.Items = []items.Item{moveArrows()}
		}, true},
		{"fire with an empty bow and no arrows", `fire`, func(m *mobs.Mob) { m.Character.Equipment.Weapon = driftBow(false) }, false},
		{"fire with no bow", `fire`, nil, false},
		{"throw with a flask in the pack", `throw`, func(m *mobs.Mob) { m.Character.Items = []items.Item{moveThrowable(9301)} }, true},
		{"throw with a flask in the bandolier", `throw`, func(m *mobs.Mob) { m.Character.PotionItems = []items.Item{moveThrowable(9302)} }, true},
		{"throw with nothing to throw", `throw`, func(m *mobs.Mob) { m.Character.Items = []items.Item{moveArrows()} }, false},
		{"venom-coat owned", `venom-coat`, func(m *mobs.Mob) { m.Character.Mutations = map[string]int{`venom-coat`: 1} }, true},
		{"venom-coat not owned", `venom-coat`, nil, false},
		{"cocoon owned", `cocoon`, func(m *mobs.Mob) { m.Character.Mutations = map[string]int{`cocoon`: 1} }, true},
		{"cocoon not owned", `cocoon`, func(m *mobs.Mob) { m.Character.Mutations = map[string]int{`venom-coat`: 1} }, false},
		{"taunt with a voice", `taunt`, nil, true},
		{"taunt silenced", `taunt`, func(m *mobs.Mob) { _ = m.Character.AddCondition(readinessSilencedConditionId, true) }, false},
		{"a verb with no availability check (rally)", `rally`, nil, false},
		{"an unknown verb", `dance`, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestMob(t, tc.setup)
			assert.Equal(t, tc.want, MoveAvailable(&MobActor{Mob: m}, tc.verb))
		})
	}
	assert.False(t, MoveAvailable(nil, `kick`), "no actor, no move")
}

// K5: availability never reads the fight, the target, the cooldown or what
// the character is busy with. CommandIsReady still reads all four.
func TestMoveAvailable_IgnoresCombatCooldownAndActing(t *testing.T) {
	seedMoveSpecies(t)
	m := newTestMob(t, func(m *mobs.Mob) {
		m.Character.SpeciesId = 7350
		m.Character.EndAggro()
		m.Character.Cooldowns = characters.Cooldowns{"special-move": 3}
		setCraftingForTest(m)
	})
	actor := &MobActor{Mob: m}
	require.False(t, m.Character.IsInCombat(), "premise: out of combat")
	for _, verb := range []string{`kick`, `trip`, `grapple`} {
		assert.True(t, MoveAvailable(actor, verb), verb)
		assert.False(t, CommandIsReady(actor, verb), verb)
	}
}

// K5, one gate in one place: whatever CommandIsReady calls ready is
// available, for every verb both answer, on bodies that make most moves
// ready. A gate that drifted between the two would show here.
func TestMoveAvailable_EveryReadyMoveIsAvailable(t *testing.T) {
	seedMoveSpecies(t)
	t.Cleanup(seedConditionsForTest())
	t.Cleanup(func() { mobs.SetInstanceForTest(260, nil) })
	inFightAs := func(id int, more func(*mobs.Mob)) func(*mobs.Mob) {
		return func(m *mobs.Mob) {
			m.Character.SpeciesId = id
			setDriftAggroMobTarget(m, 260)
			if more != nil {
				more(m)
			}
		}
	}
	fixtures := map[string]func(*mobs.Mob){
		"no body":      inFightAs(0, nil),
		"human":        inFightAs(7350, nil),
		"clawed":       inFightAs(7351, nil),
		"basher":       inFightAs(7352, nil),
		"hands-clawed": inFightAs(7353, nil),
		"bowman":       inFightAs(7350, func(m *mobs.Mob) { m.Character.Equipment.Weapon = driftBow(true) }),
	}
	ready := 0
	for name, setup := range fixtures {
		for verb := range specialMoveVerbs {
			if _, ok := moveAvailability[verb]; !ok {
				continue // rally, warcry
			}
			m := newTestMob(t, setup)
			actor := &MobActor{Mob: m}
			if CommandIsReady(actor, verb) {
				ready++
				assert.True(t, MoveAvailable(actor, verb), "%s: %s is ready, so it must be available", name, verb)
			}
		}
	}
	require.Greater(t, ready, 8, "the fixtures must make enough moves ready for this check to mean something")
}
```


Create `internal/usercommands/player_moves_guard_test.go`:

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/actionspec"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Plan 3c K3, spec guard 3's table half: every move the touch deck can show
// is a command a player can type, open to every player and allowed in a
// fight, and none is a Rhetoric verb (those live under Cast, D13). It lives
// here because this package sees both actions.PlayerMoves and the command
// registry; internal/actions cannot import internal/usercommands. Guard 3's
// config half (Touch.CombatMoveOrder as shipped) is internal/guards'
// TestTouchCombatMoveOrder_HoldsOnlyPlayerMoves, plan 3c Task 10.
func TestPlayerMoves_AreFightingPlayerCommandsAndNoRhetoric(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	require.NotEmpty(t, actions.PlayerMoves)
	for _, m := range actions.PlayerMoves {
		access, ok := userCommands[m.Verb]
		if !assert.True(t, ok, "%q is in actions.PlayerMoves but is not a registered player command", m.Verb) {
			continue
		}
		assert.False(t, access.AdminOnly, "%q must be open to every player", m.Verb)
		assert.True(t, access.AllowedInCombat, "%q must be allowed in a fight", m.Verb)
		assert.NotEqual(t, skills.Rhetoric, actionspec.SpecFor(actionspec.Action(m.Verb)).Skill,
			"%q is a Rhetoric verb; it belongs under Cast (D13)", m.Verb)
	}
	// The check above can see a Rhetoric verb: these three are registered
	// and priced as Rhetoric, and the table holds none of them.
	for _, verb := range []string{`taunt`, `rally`, `warcry`} {
		_, registered := userCommands[verb]
		require.True(t, registered, "premise: %q is a player command", verb)
		require.Equal(t, skills.Rhetoric, actionspec.SpecFor(actionspec.Action(verb)).Skill, "premise: %q is Rhetoric", verb)
		_, inTable := actions.PlayerMoveFor(verb)
		assert.False(t, inTable, "%q must not be a deck move", verb)
	}
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/actions/ -run 'TestPlayerMove|TestMoveAvailable_' -count=1`
Expected: FAIL to compile: `undefined: PlayerMove`, `undefined: PlayerMoves`, `undefined: MoveAimNamed`, `undefined: PlayerMoveFor`, `undefined: moveAvailability`, `undefined: MoveAvailable`.

Run: `go test ./internal/usercommands/ -run 'TestPlayerMoves_' -count=1`
Expected: FAIL to compile: `undefined: actions.PlayerMoves`, `undefined: actions.PlayerMoveFor`.

- [ ] **Step 3: Create `internal/actions/player_moves.go`**

```go
package actions

import (
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/combat"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mutations"
	"github.com/GoMudEngine/GoMud/internal/species"
)

// MoveAim says how a player special move picks what it acts on (plan 3c,
// K3), so the touch deck knows what line a move's button sends.
type MoveAim uint8

const (
	// MoveAimFoe is a melee move: in a fight the bare verb keeps the combat
	// target; out of one it needs a target named (melee_target.go).
	MoveAimFoe MoveAim = iota
	// MoveAimNamed is fire: it always names its target, even in a fight.
	MoveAimNamed
	// MoveAimItem is throw: it names a throwable it carries, never a target.
	MoveAimItem
	// MoveAimNone is a move on the mover alone: venom-coat, cocoon.
	MoveAimNone
)

// PlayerMove is one player special move the touch deck can offer: the verb
// it sends, its button word, and how it aims.
type PlayerMove struct {
	Verb  string
	Label string
	Aim   MoveAim
}

// PlayerMoves is every player special move, in the order the touch deck
// lists them (plan 3c, K3): Touch.CombatMoveOrder's shipped order with throw
// before the two mutations. Rhetoric (taunt, rally, warcry) is not here; it
// lives under Cast (D13). stomp, knee and tailsweep are not here either:
// Kick and Trip run them when the fight calls for it (K4). Each Label fits
// the deck's two lines of six characters; the client hyphenates a longer
// word. Read-only after init.
var PlayerMoves = []PlayerMove{
	{Verb: `fire`, Label: `Fire`, Aim: MoveAimNamed},
	{Verb: `bash`, Label: `Bash`, Aim: MoveAimFoe},
	{Verb: `trip`, Label: `Trip`, Aim: MoveAimFoe},
	{Verb: `kick`, Label: `Kick`, Aim: MoveAimFoe},
	{Verb: `grapple`, Label: `Grapple`, Aim: MoveAimFoe},
	{Verb: `pounce`, Label: `Pounce`, Aim: MoveAimFoe},
	{Verb: `maul`, Label: `Maul`, Aim: MoveAimFoe},
	{Verb: `rake`, Label: `Rake`, Aim: MoveAimFoe},
	{Verb: `gore`, Label: `Gore`, Aim: MoveAimFoe},
	{Verb: `throttle`, Label: `Throttle`, Aim: MoveAimFoe},
	{Verb: `drain`, Label: `Drain`, Aim: MoveAimFoe},
	{Verb: `throw`, Label: `Throw`, Aim: MoveAimItem},
	{Verb: `venom-coat`, Label: `Venom coat`, Aim: MoveAimNone},
	{Verb: `cocoon`, Label: `Cocoon`, Aim: MoveAimNone},
}

// PlayerMoveFor returns the PlayerMoves entry for verb, and whether there is
// one.
func PlayerMoveFor(verb string) (PlayerMove, bool) {
	for _, m := range PlayerMoves {
		if m.Verb == verb {
			return m, true
		}
	}
	return PlayerMove{}, false
}

// MoveAvailable reports whether actor can do the move verb at all: the
// availability half of its gate (plan 3c, K5), the part no wait fixes. That
// is the body, the species, a ranged weapon with something to shoot, a
// throwable carried, a mutation owned, and for taunt a voice that is not
// silenced. It never reads combat, the target, the shared special-move
// cooldown or whether the character is busy; CommandIsReady adds those, and
// calls the same per-verb checks, so the two cannot disagree on a gate.
// A verb with no check (rally, warcry, anything unknown) is false.
func MoveAvailable(actor Actor, verb string) bool {
	if actor == nil {
		return false
	}
	char := actor.GetCharacter()
	if char == nil {
		return false
	}
	available, ok := moveAvailability[verb]
	return ok && available(actor, char)
}

// moveAvailability maps each verb MoveAvailable answers to its check. It
// holds every verb CommandIsReady gates except rally and warcry (their only
// gates are state), plus throw, venom-coat and cocoon, which CommandIsReady
// does not know.
var moveAvailability = map[string]func(Actor, *characters.Character) bool{
	`taunt`:      tauntAvailable,
	`trip`:       tripAvailable,
	`bash`:       bashAvailable,
	`grapple`:    grappleAvailable,
	`kick`:       kickAvailable,
	`rake`:       func(_ Actor, c *characters.Character) bool { return handlessBeastMoveAvailable(c, `rake`) },
	`maul`:       func(_ Actor, c *characters.Character) bool { return handlessBeastMoveAvailable(c, `maul`) },
	`throttle`:   func(_ Actor, c *characters.Character) bool { return handlessBeastMoveAvailable(c, `throttle`) },
	`gore`:       func(_ Actor, c *characters.Character) bool { return handlessBeastMoveAvailable(c, `gore`) },
	`smother`:    func(_ Actor, c *characters.Character) bool { return handlessBeastMoveAvailable(c, `smother`) },
	`pounce`:     pounceAvailable,
	`hamstring`:  hamstringAvailable,
	`drain`:      drainAvailable,
	`fire`:       fireAvailable,
	`shoot`:      fireAvailable,
	`throw`:      throwAvailable,
	`venom-coat`: func(_ Actor, c *characters.Character) bool { return mutations.HasMutation(c.Mutations, `venom-coat`) },
	`cocoon`:     func(_ Actor, c *characters.Character) bool { return mutations.HasMutation(c.Mutations, `cocoon`) },
}

// tauntAvailable: a silenced taunter is refused by ExecuteTaunt (M6 slice 3).
func tauntAvailable(_ Actor, char *characters.Character) bool {
	return char.SpeechState() != characters.Silenced
}

// tripAvailable: a trip needs legs.
func tripAvailable(_ Actor, char *characters.Character) bool {
	return char.HasBodyPart("legs")
}

// kickAvailable: a kick needs legs.
func kickAvailable(_ Actor, char *characters.Character) bool {
	return char.HasBodyPart("legs")
}

// grappleAvailable: a grapple needs arms.
func grappleAvailable(_ Actor, char *characters.Character) bool {
	return char.HasBodyPart("arms")
}

// bashAvailable: a bash needs a shield and arms, unless the species bashes
// by nature (species.NaturalBash), which needs neither.
func bashAvailable(_ Actor, char *characters.Character) bool {
	naturalBash := false
	if sp := species.GetSpecies(char.SpeciesId); sp != nil {
		naturalBash = sp.NaturalBash
	}
	return naturalBash || (char.HasShield() && char.HasBodyPart("arms"))
}

// handlessBeastMoveAvailable is rake, maul, throttle, gore and smother: the
// species lists the move (combat.SpeciesHasBeastMove) and has no hands.
func handlessBeastMoveAvailable(char *characters.Character, move string) bool {
	return !char.HasBodyPart("hands") && combat.SpeciesHasBeastMove(char, move)
}

// pounceAvailable: a listed, handless species with legs.
func pounceAvailable(_ Actor, char *characters.Character) bool {
	return !char.HasBodyPart("hands") && char.HasBodyPart("legs") && combat.SpeciesHasBeastMove(char, "pounce")
}

// hamstringAvailable: a listed, handless species with legs.
func hamstringAvailable(_ Actor, char *characters.Character) bool {
	return char.HasBodyPart("legs") && !char.HasBodyPart("hands") && combat.SpeciesHasBeastMove(char, "hamstring")
}

// drainAvailable: the species lists drain; hands do not matter.
func drainAvailable(_ Actor, char *characters.Character) bool {
	return combat.SpeciesHasBeastMove(char, "drain")
}

// fireAvailable: a ranged weapon equipped (findRangedWeaponSlot) that is
// loaded or has a matching ammo bundle to chamber (findAmmoBundle), the two
// refusals ExecuteFire gives before any target is named (NoWeapon,
// NotLoaded). Ammo counts as availability: no wait fixes an empty quiver.
func fireAvailable(actor Actor, char *characters.Character) bool {
	weapon := findRangedWeaponSlot(actor)
	if weapon == nil {
		return false
	}
	return weapon.Loaded || findAmmoBundle(char, weapon.GetSpec().AmmoTag) >= 0
}

// throwAvailable: the character carries something throw takes.
func throwAvailable(_ Actor, char *characters.Character) bool {
	return len(CarriedThrowables(char)) > 0
}

// CarriedThrowables lists the throwables char carries in throw's own search
// order: the backpack, then the bandolier (usercommands.findThrowItem). The
// test is items.ItemSpec.IsThrowable, the one statement of it.
func CarriedThrowables(char *characters.Character) []items.Item {
	var out []items.Item
	for _, pool := range [][]items.Item{char.Items, char.PotionItems} {
		for _, it := range pool {
			if it.GetSpec().IsThrowable() {
				out = append(out, it)
			}
		}
	}
	return out
}
```

- [ ] **Step 4: `CommandIsReady` calls the same checks**

In `internal/actions/command_readiness.go`, change each case's availability half to its helper, keeping every case's order of checks. Only these lines change; every other line of the function stays as it is.

`taunt` (45-47):

```go
	case "taunt":
		// A silenced taunter is refused by ExecuteTaunt (M6 slice 3).
		return char.IsInCombat() && tauntAvailable(actor, char)
```

`trip` (63-65), replace `if !char.HasBodyPart("legs") {` with:

```go
		if !tripAvailable(actor, char) {
```

`bash` (68-82):

```go
	case "bash":
		if !char.IsInCombat() {
			return false
		}
		return bashAvailable(actor, char)
```

`grapple` (92-94), replace `if !char.HasBodyPart("arms") {` with:

```go
		if !grappleAvailable(actor, char) {
```

`kick` (101): `return kickAvailable(actor, char)`.

The beast moves (106-132):

```go
	case "rake":
		return char.IsInCombat() && handlessBeastMoveAvailable(char, "rake")

	case "maul":
		return char.IsInCombat() && handlessBeastMoveAvailable(char, "maul")

	case "throttle":
		return char.IsInCombat() && handlessBeastMoveAvailable(char, "throttle")

	case "pounce":
		return char.IsInCombat() && !char.IsGrappling() && pounceAvailable(actor, char)

	case "gore":
		return char.IsInCombat() && handlessBeastMoveAvailable(char, "gore")

	case "hamstring":
		return char.IsInCombat() && hamstringAvailable(actor, char)

	case "drain":
		return char.IsInCombat() && drainAvailable(actor, char)

	case "smother":
		return char.IsInCombat() && handlessBeastMoveAvailable(char, "smother")
```

`fire`/`shoot` (140-145), keep the comment above it and replace the body with:

```go
	case "fire", "shoot":
		return fireAvailable(actor, char)
```

Remove the whole import block of `command_readiness.go`: its three imports were used only by the lines that moved (`characters.Silenced` at 47, `species.GetSpecies` at 73, `combat.SpeciesHasBeastMove` at 107-132). `go build ./internal/actions/` confirms. Add one sentence to the function's doc comment, after the SYNC POINT paragraph:

```go
// The availability half of each case (body, species, weapon, voice) is the
// per-verb check MoveAvailable also calls (player_moves.go), so the two read
// one gate. Combat, target, cooldown and acting stay here.
```

Equivalence, case by case: `bash` was `false if !shield && !natural; false if !arms && !natural; true`, which is `natural || (shield && arms)`; `hamstring` was `false if !combat || !legs || hands; else listed`; every other case moves one sub-expression into a function with no side effects, in the same position.

- [ ] **Step 5: One throwable test, `items.ItemSpec.IsThrowable`, at every site (A7)**

The test is pure item data, so it lives in `internal/items` where every package that asks can call it. In `internal/items/itemspec.go`, after `GetWeight` (485-487), add (a value receiver, as `GetWeight` and `GetSpeedMultiplier` have, so `it.GetSpec().IsThrowable()` compiles on the returned copy):

```go
// IsThrowable reports whether throw takes this item: its subtype is
// Throwable. The one statement of the test (plan 3c, A7); throw, the
// bandolier's routing, the spoiled-grenade checks and the touch deck read it.
func (is ItemSpec) IsThrowable() bool {
	return is.Subtype == Throwable
}
```

Create `internal/items/itemspec_throwable_test.go`:

```go
package items

import "testing"

// Plan 3c A7: the throwable subtype and nothing else is throwable; a
// drinkable potion is not, nor is an empty spec.
func TestItemSpec_IsThrowable(t *testing.T) {
	cases := []struct {
		spec ItemSpec
		want bool
	}{
		{ItemSpec{Type: Object, Subtype: Throwable}, true},
		{ItemSpec{Type: Potion, Subtype: Throwable}, true},
		{ItemSpec{Type: Potion, Subtype: Drinkable}, false},
		{ItemSpec{}, false},
	}
	for _, tc := range cases {
		if got := tc.spec.IsThrowable(); got != tc.want {
			t.Errorf("%s/%s: IsThrowable() = %v, want %v", tc.spec.Type, tc.spec.Subtype, got, tc.want)
		}
	}
}
```

Each site's subtype comparison becomes the method; nothing else on those lines changes, and every file keeps its `items` import (each still names `items.Item`, `items.Potion` or `items.Drinkable`).

`internal/items/potion_conditions.go`, `AmbientBeneficial` (63): `is.Subtype != Throwable &&` becomes `!is.IsThrowable() &&`.

`internal/characters/inventory.go` (242):

```go
	if (iSpec.Type == items.Potion || (iSpec.Subtype == items.Drinkable && len(iSpec.ConditionIds) > 0) || iSpec.IsThrowable()) && c.Equipment.Belt.ItemId > 0 {
```

and (742-743), `sub := item.GetSpec().Subtype` and the `if` under it become:

```go
		spec := item.GetSpec()
		if (spec.Subtype == items.Drinkable || spec.IsThrowable()) && len(c.PotionItems) < capacity {
```

(`SortPotionItems` reads `sub` only on 743 and has no other `spec` in scope.)

`internal/hooks/NewRound_AutoHeal.go` (324): `if potSpec.Subtype == items.Throwable {` becomes `if potSpec.IsThrowable() {`.

`internal/usercommands/inventory.go` (34): `if spec.Subtype != items.Throwable || !item.AgingAt(currentRound).Spoiled() {` becomes:

```go
		if !spec.IsThrowable() || !item.AgingAt(currentRound).Spoiled() {
```

(Its `items.Throwable` at 137 is the `inventory throwable` filter's name-to-subtype table, a lookup by name, and stays.)

`internal/usercommands/throw.go`, `revalidateThrowItem` (62):

```go
		if current.Equals(snapshot) && current.Uses == snapshot.Uses && current.GetSpec().IsThrowable() {
```

and in `Throw` (232), `if spec.Subtype != items.Throwable {` becomes:

```go
	if !spec.IsThrowable() {
```

(`spec` stays: 332, 333, 368, 377, 405 and 456 read it.)

Confirm no comparison is left: `grep -rn "== items.Throwable\|!= items.Throwable\|== Throwable\|!= Throwable" --include=*.go internal modules` prints only test files.

- [ ] **Step 6: The beast-move family guard reads the new helpers**

`internal/guards/beast_move_gate_guard_test.go:52-76` holds every beast-move gate to `Species.BeastMoves`: no gate function may read `NaturalAttack`, `SpeciesIsClawed` or another attack-family name. Its gates were `CanUse*`, `Execute*` and `CommandIsReady`; after Step 4 the species half of `CommandIsReady`'s beast cases lives in `player_moves.go`. Replace the head of `TestBeastMoveGatesNeverReadTheAttackFamily` (53-61) with:

```go
	// handlessBeastMoveAvailable, pounceAvailable, hamstringAvailable and
	// drainAvailable (player_moves.go) are the species half of
	// CommandIsReady's beast cases and of MoveAvailable (plan 3c, K5).
	availability := map[string]bool{
		"handlessBeastMoveAvailable": true, "pounceAvailable": true,
		"hamstringAvailable": true, "drainAvailable": true,
	}
	beastGate := func(name string) bool {
		for _, m := range []string{"Rake", "Maul", "Pounce", "Gore", "Throttle", "Hamstring", "Drain", "Smother"} {
			if name == "CanUse"+m || name == "Execute"+m {
				return true
			}
		}
		return name == "CommandIsReady" || availability[name]
	}
	files := []string{"internal/combat/ai.go", "internal/actions/command_readiness.go", "internal/actions/player_moves.go"}
```

and update the comment above the function (50-51) to:

```go
// Every beast-move gate reads the species list. The sync points: CanUse* in
// ai.go, CommandIsReady and the availability helpers it shares with
// MoveAvailable (player_moves.go), and each Execute* entry.
```

The rest of the function (62-75) is unchanged.

- [ ] **Step 7: Run and pass**

Run: `go test ./internal/actions/ -run 'TestPlayerMove|TestMoveAvailable_|TestCommandIsReady|TestCommandReadinessDrift|TestActionReadiness|TestSpecialMove|TestTauntRallyWarcry' -count=1`
Expected: `ok`.

Run: `go test ./internal/actions/ ./internal/usercommands/ ./internal/items/ ./internal/characters/ ./internal/hooks/ -count=1`
Expected: `ok` five times (the throw tests in `throw_test.go` and `throw_seam_test.go`, and the bandolier and spoiled-grenade tests, included).

Run: `go test ./internal/guards/ -run 'TestBeastMoveGatesNeverReadTheAttackFamily|TestFamilyReadsIn_CanFail' -count=1`
Expected: `ok`.

- [ ] **Step 8: Sabotage**

(a) In `bashAvailable` change `return naturalBash || (char.HasShield() && char.HasBodyPart("arms"))` to `return true`. Run step 7's first command: `TestCommandReadinessDrift/bash_no_shield` and `TestMoveAvailable_ReadsTheBodyTheGearAndTheMutations/bash_with_no_shield` FAIL. Restore the exact line.
(b) Delete the `` `throw`:      throwAvailable, `` entry from `moveAvailability`. Run it again: `TestMoveAvailable_EveryMoveAndReadinessVerbHasACheck` and `.../throw_with_a_flask_in_the_pack` FAIL. Restore.
(c) In `CarriedThrowables` change `[][]items.Item{char.Items, char.PotionItems}` to `[][]items.Item{char.Items}`. Run it again: `.../throw_with_a_flask_in_the_bandolier` FAILS. Restore.
(d) In `PlayerMoves` change the first row's `` Verb: `fire` `` to `` Verb: `shoot` ``. Run `go test ./internal/usercommands/ -run 'TestPlayerMoves_' -count=1`: `TestPlayerMoves_AreFightingPlayerCommandsAndNoRhetoric` FAILS (`"shoot" ... is not a registered player command`). Restore.
(e) In `handlessBeastMoveAvailable` change `return !char.HasBodyPart("hands") && combat.SpeciesHasBeastMove(char, move)` to `return !char.HasBodyPart("hands") && combat.SpeciesHasBeastMove(char, move) && species.GetSpecies(char.SpeciesId).NaturalAttack != items.Claws`. Run step 7's guards command: `TestBeastMoveGatesNeverReadTheAttackFamily` FAILS (`internal/actions/player_moves.go: handlessBeastMoveAvailable reads NaturalAttack`). Restore the exact line.
(f) In `IsThrowable` change `return is.Subtype == Throwable` to `return is.Subtype == Drinkable`. Run `go test ./internal/items/ -run TestItemSpec_IsThrowable -count=1`: FAILS. Restore, re-run every command of step 7: `ok`.

- [ ] **Step 9: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test . ./internal/guards/ ./internal/actions/ ./internal/usercommands/ ./internal/items/ ./internal/characters/ ./internal/hooks/ ./internal/behaviortree/ ./modules/aicompanion/ -count=1` (`ok` nine times; behaviortree and aicompanion are `CommandIsReady`'s other two production callers, S1).

```bash
git add internal/actions/player_moves.go internal/actions/player_moves_test.go internal/actions/command_readiness.go internal/items/itemspec.go internal/items/itemspec_throwable_test.go internal/items/potion_conditions.go internal/characters/inventory.go internal/hooks/NewRound_AutoHeal.go internal/usercommands/inventory.go internal/usercommands/throw.go internal/usercommands/player_moves_guard_test.go internal/guards/beast_move_gate_guard_test.go
git commit -F - <<'EOF'
feat(actions): the player special-move table and MoveAvailable (#779, plan 3c K3 to K5)

actions.PlayerMoves lists the fourteen player special moves with their
button words and how each aims; Rhetoric and the Kick and Trip variants
are not in it. MoveAvailable answers whether a character can do a move
at all (body, species, weapon and ammo, a throwable, a mutation, a
voice for taunt) and never reads combat, target, cooldown or acting.
CommandIsReady now calls the same per-verb checks, so its answers are
unchanged and the gates live once. The throwable test is one method,
items.ItemSpec.IsThrowable, called by throw, the bandolier routing,
both spoiled-grenade checks and AmbientBeneficial. The beast-move
family guard now reads the availability helpers too. Guard 3's table
half: every table verb is a player command allowed in a fight and not
Rhetoric.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 3: `actions.HostileTo`, `lookfortrouble` calling it (K14)

**Files:**
- Create: `internal/mobcommands/lookfortrouble_players_test.go` (characterisation, written and seen green first)
- Create: `internal/actions/hostility.go`
- Create: `internal/actions/hostility_test.go`
- Modify: `internal/mobcommands/lookfortrouble.go` (the per-player loop 47-123; imports 3-18)

Import directions, checked: `internal/mobcommands` already imports `internal/actions` (`aid.go`, `ambient.go`, `attack.go`, `quaff.go`); `internal/actions` already imports `mobs` (`actor_mob.go`), `users` (`actor_user.go`), `factions` (`aggression.go`), `species` (`combat_bash.go`), `conditions` (`buy.go`) and `mudlog` (`bauble_admin.go`), and does not import `mobcommands`. No new edge.

Existing `LookForTrouble` tests (`lookfortrouble_test.go:107`, `:148`) cover only mob targets; nothing pins which players a mob picks, hence the characterisation test first.

Helpers: `users.NewTestUser(userId int, username, charName string, connId uint64) *users.UserRecord` and `users.SeedUsersForTest` (`internal/users/test_helpers.go:78, 51`), `mobs.SetInstanceForTest`, `species.SeedSpeciesForTest` (`internal/species/test_helpers.go:6`), `conditions.SeedConditionsForTest` (`internal/conditions/test_helpers.go:8`), `events.DrainQueuedInputsForTest(instanceId int) []string` (`internal/events/events.go:620`, what `mob.Command` queues, `mobs.go:964-993`), `factions.LoadAllDefinitions`, `factions.ClearCache`, `factions.SetRep` (env overrides `DOGMUD_FACTIONS_DIR_OVERRIDE` and `DOGMUD_FACTIONS_REP_DIR_OVERRIDE`, `registry.go:25`, `persistence.go:26`), `characters.NewCharm` (`charminfo.go:20`). In package `actions`: `newTestMob`, `seedTheftFaction(t)` (`steal_crime_test.go:21`, registers `thornwall_citizens`).

- [ ] **Step 1: Characterise today's choices**

Create `internal/mobcommands/lookfortrouble_players_test.go`:

```go
package mobcommands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

const (
	troubleMobInstance = 311
	troubleUserId      = 31
	troubleRoomId      = 9311
	troubleGraceId     = 9711 // a test condition carrying NoAggroTarget
	troubleFaction     = "test_wardens"
)

// troubleWithOnePlayer runs LookForTrouble for one fresh mob (species Human)
// in a room holding one player (species Elf) and no other mob, and returns
// the lines it queued for the mob. With one candidate the pick is not
// random. mobSetup and userSetup shape the case; the faction, the grace
// condition and both species are registered before either runs.
func troubleWithOnePlayer(t *testing.T, mobSetup func(*mobs.Mob), userSetup func(*users.UserRecord)) []string {
	t.Helper()
	// Registered before t.Setenv, so it runs after the environment is put
	// back: the registry reloads from wherever it loaded before.
	t.Cleanup(func() {
		_ = factions.LoadAllDefinitions()
		factions.ClearCache()
	})
	dir := t.TempDir()
	t.Setenv("DOGMUD_FACTIONS_DIR_OVERRIDE", dir)
	t.Setenv("DOGMUD_FACTIONS_REP_DIR_OVERRIDE", t.TempDir())
	require.NoError(t, os.WriteFile(filepath.Join(dir, troubleFaction+".yaml"), []byte(
		"faction_id: "+troubleFaction+"\ndisplay_name: \"Wardens\"\ndescription: \"x\"\ndefault_rep: 0\nallies: []\nenemies: []\n"), 0644))
	require.NoError(t, factions.LoadAllDefinitions())
	factions.ClearCache()

	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{
		1: {SpeciesId: 1, Name: "Human"},
		2: {SpeciesId: 2, Name: "Elf"},
	}))
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		troubleGraceId: {ConditionId: troubleGraceId, Name: "Test Grace", Flags: []conditions.Flag{conditions.NoAggroTarget}},
	}))

	mob := &mobs.Mob{
		MobId:      9311,
		InstanceId: troubleMobInstance,
		HomeRoomId: troubleRoomId,
		Character: characters.Character{
			Name:       "Ridge Wolf",
			RoomId:     troubleRoomId,
			Health:     100,
			Conditions: conditions.New(),
			Cooldowns:  map[string]int{},
			SpeciesId:  1,
		},
	}
	mob.Character.HealthMax.Value = 100
	if mobSetup != nil {
		mobSetup(mob)
	}
	mobs.SetInstanceForTest(troubleMobInstance, mob)
	t.Cleanup(func() { mobs.SetInstanceForTest(troubleMobInstance, nil) })

	u := users.NewTestUser(troubleUserId, "trouble", "Troublemaker", 0)
	u.Character.RoomId = troubleRoomId
	u.Character.SpeciesId = 2
	if userSetup != nil {
		userSetup(u)
	}
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{troubleUserId: u}))

	room := &rooms.Room{RoomId: troubleRoomId, Zone: "TroubleZone", Title: "Ridge"}
	room.AddPlayer(troubleUserId)
	t.Cleanup(func() { room.RemovePlayer(troubleUserId) })

	events.DrainQueuedInputsForTest(troubleMobInstance)
	handled, err := LookForTrouble("", mob, room)
	require.NoError(t, err)
	require.True(t, handled)
	return events.DrainQueuedInputsForTest(troubleMobInstance)
}

// Plan 3c K14: which player a mob picks a fight with, pinned before the rule
// moves into actions.HostileTo, so the move is proven to change nothing.
func TestLookForTrouble_WhichPlayerAMobPicks(t *testing.T) {
	picks := []string{"attack @31"}
	cases := []struct {
		name string
		mob  func(*mobs.Mob)
		user func(*users.UserRecord)
		want []string
	}{
		{"an auto-aggro mob picks the player",
			func(m *mobs.Mob) { m.AutoAggro = true }, nil, picks},
		{"a mob that hates the player's species picks them",
			func(m *mobs.Mob) { m.Hates = []string{"elf"} }, nil, picks},
		{"a mob with no reason leaves them",
			nil, nil, nil},
		{"respawn grace hides the player",
			func(m *mobs.Mob) { m.AutoAggro = true },
			func(u *users.UserRecord) { require.NoError(t, u.Character.AddCondition(troubleGraceId, false)) }, nil},
		{"a player of no known species is skipped",
			func(m *mobs.Mob) { m.AutoAggro = true },
			func(u *users.UserRecord) { u.Character.SpeciesId = 999 }, nil},
		{"a faction at peace leaves them",
			func(m *mobs.Mob) { m.AutoAggro = true; m.Groups = []string{troubleFaction} },
			func(u *users.UserRecord) { factions.SetRep(troubleFaction, troubleUserId, 30) }, nil},
		{"a faction not at peace picks them",
			func(m *mobs.Mob) { m.AutoAggro = true; m.Groups = []string{troubleFaction} }, nil, picks},
		{"a downed player is never picked",
			func(m *mobs.Mob) { m.AutoAggro = true },
			func(u *users.UserRecord) { u.Character.Health = 0 }, nil},
		{"a non-combatant never picks",
			func(m *mobs.Mob) { m.AutoAggro = true; m.NonCombatant = true }, nil, nil},
		{"a charmed mob never picks",
			func(m *mobs.Mob) { m.AutoAggro = true; m.Character.Charmed = characters.NewCharm(troubleUserId, -1, "") }, nil, nil},
		{"a mob already fighting picks no one new",
			func(m *mobs.Mob) { m.AutoAggro = true; m.Character.SetAggro(0, 999, characters.DefaultAttack) }, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := troubleWithOnePlayer(t, tc.mob, tc.user)
			if tc.want == nil {
				require.Empty(t, got)
				return
			}
			require.Equal(t, tc.want, got)
		})
	}
}
```

(The grace case's `require.NoError` inside the closure reads the outer `t`; that is the parent test, which is fine for a setup failure. gofmt splits the `m.AutoAggro = true; m.Groups = ...` one-liners onto separate lines; paste them, then run gofmt.)

- [ ] **Step 2: Run it against today's code: it passes**

Run: `go test ./internal/mobcommands/ -run 'TestLookForTrouble_WhichPlayerAMobPicks' -count=1 -v`
Expected: `ok`, eleven `--- PASS` lines. If one fails, today's behaviour differs from the case's want: stop and report it, do not edit the want to match.

- [ ] **Step 3: Prove the characterisation can fail**

In `lookfortrouble.go` change `if mob.AutoAggro { // Does it always attack players?` (98) to `if false { // Does it always attack players?`. Run step 2: `an_auto-aggro_mob_picks_the_player` and `a_faction_not_at_peace_picks_them` FAIL. Restore the exact line and re-run: `ok`.

- [ ] **Step 4: Write the failing `HostileTo` tests**

Create `internal/actions/hostility_test.go`:

```go
package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/assert"
)

// hostileGraceConditionId is a test condition carrying NoAggroTarget.
const hostileGraceConditionId = 9712

// hostileFixture builds a mob out of combat (newTestMob, then EndAggro) and
// player 41, an Elf, and lets each case shape them.
func hostileFixture(t *testing.T, mobSetup func(*mobs.Mob), userSetup func(*users.UserRecord)) (*mobs.Mob, *users.UserRecord) {
	t.Helper()
	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{7401: {SpeciesId: 7401, Name: "Elf"}}))
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		hostileGraceConditionId: {ConditionId: hostileGraceConditionId, Name: "Test Grace",
			Flags: []conditions.Flag{conditions.NoAggroTarget}},
	}))
	m := newTestMob(t, func(m *mobs.Mob) { m.Character.EndAggro() })
	if mobSetup != nil {
		mobSetup(m)
	}
	u := users.NewTestUser(41, "hostile", "Hostilia", 0)
	u.Character.SpeciesId = 7401
	if userSetup != nil {
		userSetup(u)
	}
	return m, u
}

// K14: hostile to you is already fighting you, or the rule a mob uses to
// pick a fight with you (mobcommands.LookForTrouble).
func TestHostileTo(t *testing.T) {
	cases := []struct {
		name string
		mob  func(*mobs.Mob)
		user func(*users.UserRecord)
		want bool
	}{
		{"already fighting you, even with no grudge and no will to fight",
			func(m *mobs.Mob) { m.NonCombatant = true; m.Character.SetAggro(41, 0, characters.DefaultAttack) }, nil, true},
		{"fighting someone else, with no grudge against you",
			func(m *mobs.Mob) { m.Character.SetAggro(0, 999, characters.DefaultAttack) }, nil, false},
		{"fighting someone else, and would attack you on sight",
			func(m *mobs.Mob) { m.AutoAggro = true; m.Character.SetAggro(0, 999, characters.DefaultAttack) }, nil, true},
		{"attacks players on sight", func(m *mobs.Mob) { m.AutoAggro = true }, nil, true},
		{"hates your species", func(m *mobs.Mob) { m.Hates = []string{"elf"} }, nil, true},
		{"no reason to fight you", nil, nil, false},
		{"a non-combatant", func(m *mobs.Mob) { m.AutoAggro = true; m.NonCombatant = true }, nil, false},
		{"charmed", func(m *mobs.Mob) { m.AutoAggro = true; m.Character.Charmed = characters.NewCharm(41, -1, "") }, nil, false},
		{"you are under respawn grace", func(m *mobs.Mob) { m.AutoAggro = true },
			func(u *users.UserRecord) { _ = u.Character.AddCondition(hostileGraceConditionId, false) }, false},
		{"your species is unknown", func(m *mobs.Mob) { m.AutoAggro = true },
			func(u *users.UserRecord) { u.Character.SpeciesId = 7499 }, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, u := hostileFixture(t, tc.mob, tc.user)
			assert.Equal(t, tc.want, HostileTo(m, u))
		})
	}
}

// K14: a faction at peace with you (TierWarm or better) never picks a fight;
// at neutral the same mob does.
func TestHostileTo_AFactionAtPeace(t *testing.T) {
	seedTheftFaction(t)
	m, u := hostileFixture(t, func(m *mobs.Mob) {
		m.AutoAggro = true
		m.Groups = []string{"thornwall_citizens"}
	}, nil)
	assert.True(t, HostileTo(m, u), "premise: at neutral the mob attacks")
	factions.SetRep("thornwall_citizens", u.UserId, 30)
	assert.False(t, HostileTo(m, u))
}

// No mob or no player is never hostile; a mob fighting another mob is not
// fighting a player record that has no id.
func TestHostileTo_Edges(t *testing.T) {
	m, u := hostileFixture(t, func(m *mobs.Mob) { m.Character.SetAggro(0, 999, characters.DefaultAttack) }, nil)
	assert.False(t, HostileTo(nil, u))
	assert.False(t, HostileTo(m, nil))
	u.UserId = 0
	assert.False(t, HostileTo(m, u))
}
```

- [ ] **Step 5: Run them to see them fail**

Run: `go test ./internal/actions/ -run 'TestHostileTo' -count=1`
Expected: FAIL to compile: `undefined: HostileTo`.

- [ ] **Step 6: Create `internal/actions/hostility.go`**

```go
package actions

import (
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/factions"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// HostileTo reports whether mob is hostile to the player (plan 3c, K14): it
// is already fighting them, or it would pick a fight with them. The second
// half is the one statement of the rule mobcommands.LookForTrouble uses to
// choose a player to attack, and the touch deck's Attack reads it too:
//
//   - a non-combatant or a charmed mob never picks a fight;
//   - a player under respawn grace (conditions.NoAggroTarget) is invisible
//     to it;
//   - a player whose species is unknown is skipped (and logged, as
//     LookForTrouble always logged it);
//   - a faction at peace with the player (factions.IsPeacefulToward) leaves
//     them alone;
//   - otherwise it attacks when it attacks players on sight (AutoAggro) or
//     hates the player's species.
//
// A mob busy fighting someone else is still hostile to a player it would
// attack; LookForTrouble's own "already in combat" skip is about whether to
// look for a new fight, and stays there, as do its downed and hidden skips
// (who to pick, not who is hostile).
func HostileTo(mob *mobs.Mob, user *users.UserRecord) bool {
	if mob == nil || user == nil || user.Character == nil {
		return false
	}
	if user.UserId > 0 && mob.Character.IsInCombat() && mob.Character.CurrentCombatTarget().UserId == user.UserId {
		return true
	}
	if mob.IsNonCombatant() || mob.Character.IsCharmed() {
		return false
	}
	if user.Character.HasConditionFlag(conditions.NoAggroTarget) {
		return false
	}
	raceInfo := species.GetSpecies(user.Character.SpeciesId)
	if raceInfo == nil {
		mudlog.Error("SpeciesError", "Not Found", user.Character.SpeciesId)
		return false
	}
	if factions.IsPeacefulToward(mob, user.UserId) {
		return false
	}
	return mob.AutoAggro || mob.HatesSpecies(raceInfo.Name)
}
```

- [ ] **Step 7: Run and pass**

Run: `go test ./internal/actions/ -run 'TestHostileTo' -count=1`
Expected: `ok`.

- [ ] **Step 8: `LookForTrouble` calls it**

In `internal/mobcommands/lookfortrouble.go`, replace the per-player loop (47-123, from `for _, playerId := range allPlayerIds {` through its closing brace, before `// Still nothing, look for trouble in mobs they hate`) with:

```go
		for _, playerId := range allPlayerIds {

			user := users.GetByUserId(playerId)
			if user == nil {
				continue
			}

			// Whether this mob picks a fight with this player at all is
			// actions.HostileTo, the one statement of the rule, which the
			// touch deck's Attack also reads (plan 3c, K14): respawn grace,
			// an unknown species, a faction at peace, then AutoAggro or a
			// hated species. This mob is out of combat, a combatant and not
			// charmed (checked above), so HostileTo's "already fighting you"
			// and its mob-level gates change nothing here.
			if !actions.HostileTo(mob, user) {
				continue
			}

			// Once a player is downed mobs stop considering them a target.
			// They don't see players that are sneaking...
			ignoreUser := user.Character.Health < 1 || user.Character.IsHidden()

			entries := 1
			if party := parties.Get(playerId); party != nil {
				entries += party.ChanceToBeTargetted(playerId)
			}

			// Stage 12.1: Pheromone Glands. Predatory mobs prefer this player.
			if aggroMagnet := mutations.GetAggroMagnet(user.Character.Mutations); aggroMagnet > 0 {
				if slices.Contains(mob.Groups, "predatory") {
					entries = max(int(math.Round(float64(entries)*aggroMagnet)), 1)
				}
			}

			allPotentialTargets = append(allPotentialTargets, playerId)

			if !ignoreUser {
				for i := 0; i < entries; i++ {
					nonDownedUserTargets = append(nonDownedUserTargets, playerId)
				}
			}
		}
```

(Today's Pheromone Glands comment, line 85, carries an em dash; the moved line drops it, per the no-dash rule. Nothing else in the loop's comments changes.)

The two former branches (`if mob.AutoAggro` and `if mob.HatesSpecies(...)`) did the same thing, so one tail serves both. The party and magnet sums moved below the hostility test; both are pure reads.

Imports: remove `conditions`, `factions` and `mudlog` (their only uses were in the replaced loop: 60, 94, 66); add `"github.com/GoMudEngine/GoMud/internal/actions"`. `species` stays (136 reads the mob's own species).

- [ ] **Step 9: Run and pass**

Run: `go test ./internal/mobcommands/ ./internal/actions/ -run 'TestLookForTrouble|TestApplyGrappledControlledTiebreak|TestHostileTo' -count=1`
Expected: `ok` twice: the characterisation test passes unchanged against the new code.

Run: `go test ./internal/mobcommands/ ./internal/behaviortree/ -count=1`
Expected: `ok` twice.

- [ ] **Step 10: Sabotage**

(a) In `HostileTo` delete the three lines `if factions.IsPeacefulToward(mob, user.UserId) {` / `return false` / `}` (and the then unused `factions` import). Run step 9's first command: `TestHostileTo_AFactionAtPeace` and `TestLookForTrouble_WhichPlayerAMobPicks/a_faction_at_peace_leaves_them` FAIL. Restore.
(b) Change `return mob.AutoAggro || mob.HatesSpecies(raceInfo.Name)` to `return mob.AutoAggro`. Run it again: `TestHostileTo/hates_your_species` and `.../a_mob_that_hates_the_player's_species_picks_them` FAIL. Restore the exact line.
(c) Change the first test to `if mob.Character.IsInCombat() && mob.Character.CurrentCombatTarget().UserId == user.UserId {` (drop `user.UserId > 0 &&`). Run it again: `TestHostileTo_Edges` FAILS. Restore, re-run: `ok`.

- [ ] **Step 11: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test . ./internal/guards/ ./internal/actions/ ./internal/mobcommands/ ./internal/behaviortree/ -count=1` (`ok` five times).

```bash
git add internal/actions/hostility.go internal/actions/hostility_test.go internal/mobcommands/lookfortrouble.go internal/mobcommands/lookfortrouble_players_test.go
git commit -F - <<'EOF'
feat(actions): HostileTo, the one rule for a mob picking a fight with a player (#779, plan 3c K14)

The per-player half of lookfortrouble (respawn grace, unknown species,
a faction at peace, then auto-aggro or a hated species) moves into
actions.HostileTo, which also counts a mob already fighting the player.
LookForTrouble calls it; a characterisation test written against the
old code pins which player a mob picks and passes unchanged after the
move. The touch deck's Attack will read the same function.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 4: `actions.IsHealingPotion` and `actions.FirstHealingPotion` (K10)

**Files:**
- Create: `internal/actions/healing_potion.go` (`IsHealingPotion`, `healsHealth`, `FirstHealingPotion`)
- Create: `internal/actions/healing_potion_test.go`
- Create: `internal/actions/healing_potion_shipped_test.go` (the data test)

`internal/planners/survival.go` and its test are not touched (reconciliation RC3): its `pickHealingPotion` stub stays a stub, because wiring it would change how mobs behave, which needs the owner's ask. K10's "which `planners/survival.go`'s stub then calls" is dropped from this plan. The touch deck's potion slot (Task 7) is the one caller.

The rule (K10, S22): a potion (`spec.Type == items.Potion && spec.Subtype == items.Drinkable`, the test `modules/aicompanion/combat.go:655` uses) one of whose `ConditionIds` (`itemspec.go:271`) names a condition that restores health: `TickPool == "health"` (`characters.PoolHealth`, `pools.go:25`) with `TickPercent > 0` (`conditionspec.go:217-218`), or a positive `healthrecovery` statmod (`statmods.HealthRecovery`, `statmods.go:21`; `StatMods.Get`, `:36`).

On the shipped world (read 2026-12-02 from `_datafiles/world/dogmud/items` and `conditions`), 34 drinkable potions; **7** heal by this rule: 30001 Small Red Potion (condition 5, health tick 0.08), 30028 Minor Antidote (47, health tick 0.05), 30036 Healing Salve (54, healthrecovery 3), 30039 Warrior's Brew (57, healthrecovery 2), 30040 Preacher's Tincture (58, healthrecovery 2), 30042 Elixir of Renewal (60, healthrecovery 2), 30065 Mire Renewal Draught (60). Not healing: 30012 Conviction Draught (7, a conviction tick), 30037 Stamina Tonic (55, staminarecovery 3), 40109 Ysolde's Purge (93, healthrecovery -2), 30067 Catalyst of Unmaking (no condition).

Helpers: `conditions.SeedConditionsForTest`, `configs.SetConfigForTest(t *testing.T, c Config)` (`testing_support.go:33`), `configs.ReloadConfigForTest(t testing.TB) error` (`:56`), `conditions.LoadDataFiles`, `items.LoadDataFiles`, `items.GetAllItemSpecs() []ItemSpec` (`itemspec.go:537`), `mudlog.SetupLogger`, `(*items.Item).ShorthandId() string` (`items.go:586`).

- [ ] **Step 1: Write the failing tests**

Create `internal/actions/healing_potion_test.go`:

```go
package actions

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/statmods"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test conditions for the healing-potion rule.
const (
	healTickConditionId       = 9801 // health tick, positive
	harmTickConditionId       = 9802 // health tick, negative (a poison)
	convictionTickConditionId = 9803 // conviction tick, positive
	healRecoveryConditionId   = 9804 // healthrecovery +3
	slowRecoveryConditionId   = 9805 // healthrecovery -2
	plainConditionId          = 9806 // no tick, no statmods
)

// seedHealingConditions registers the six test conditions.
func seedHealingConditions(t *testing.T) {
	t.Helper()
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		healTickConditionId:       {ConditionId: healTickConditionId, Name: "Test Heal Tick", TickPool: "health", TickPercent: 0.08},
		harmTickConditionId:       {ConditionId: harmTickConditionId, Name: "Test Harm Tick", TickPool: "health", TickPercent: -0.05},
		convictionTickConditionId: {ConditionId: convictionTickConditionId, Name: "Test Conviction Tick", TickPool: "conviction", TickPercent: 0.08},
		healRecoveryConditionId:   {ConditionId: healRecoveryConditionId, Name: "Test Mending", StatMods: statmods.StatMods{"healthrecovery": 3}},
		slowRecoveryConditionId:   {ConditionId: slowRecoveryConditionId, Name: "Test Sapping", StatMods: statmods.StatMods{"healthrecovery": -2}},
		plainConditionId:          {ConditionId: plainConditionId, Name: "Test Plain"},
	}))
}

// testPotion is an item of the given type and subtype applying conditionIds.
func testPotion(id int, typ items.ItemType, sub items.ItemSubType, conditionIds ...int) items.Item {
	return items.Item{ItemId: id, Spec: &items.ItemSpec{
		ItemId: id, Name: "test potion", Type: typ, Subtype: sub, ConditionIds: conditionIds,
	}}
}

// K10: a drinkable potion heals when one of its conditions ticks health up
// or raises health recovery; nothing else counts.
func TestIsHealingPotion(t *testing.T) {
	seedHealingConditions(t)
	cases := []struct {
		name string
		it   items.Item
		want bool
	}{
		{"a health tick", testPotion(9901, items.Potion, items.Drinkable, healTickConditionId), true},
		{"health recovery", testPotion(9902, items.Potion, items.Drinkable, healRecoveryConditionId), true},
		{"a healing condition after a plain one", testPotion(9903, items.Potion, items.Drinkable, plainConditionId, healTickConditionId), true},
		{"a harmful health tick", testPotion(9904, items.Potion, items.Drinkable, harmTickConditionId), false},
		{"a conviction tick", testPotion(9905, items.Potion, items.Drinkable, convictionTickConditionId), false},
		{"slowed health recovery", testPotion(9906, items.Potion, items.Drinkable, slowRecoveryConditionId), false},
		{"no conditions", testPotion(9907, items.Potion, items.Drinkable), false},
		{"a condition that does not exist", testPotion(9908, items.Potion, items.Drinkable, 9899), false},
		{"a thrown flask", testPotion(9909, items.Potion, items.Throwable, healTickConditionId), false},
		{"a cooked drink", testPotion(9910, items.Drink, items.Drinkable, healTickConditionId), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsHealingPotion(tc.it))
		})
	}
}

// K10: the first healing potion in quaff's own search order, the bandolier
// before the backpack, skipping anything that does not heal.
func TestFirstHealingPotion_QuaffsOrder(t *testing.T) {
	seedHealingConditions(t)
	packHealer := testPotion(9921, items.Potion, items.Drinkable, healRecoveryConditionId)
	beltHealer := testPotion(9922, items.Potion, items.Drinkable, healTickConditionId)
	tonic := testPotion(9923, items.Potion, items.Drinkable, convictionTickConditionId)

	char := &characters.Character{
		Items:       []items.Item{tonic, packHealer},
		PotionItems: []items.Item{tonic, beltHealer},
	}
	got, ok := FirstHealingPotion(char)
	require.True(t, ok)
	assert.Equal(t, 9922, got.ItemId, "the bandolier comes first")

	char.PotionItems = []items.Item{tonic}
	got, ok = FirstHealingPotion(char)
	require.True(t, ok)
	assert.Equal(t, 9921, got.ItemId, "then the backpack")

	char.Items = []items.Item{tonic}
	_, ok = FirstHealingPotion(char)
	assert.False(t, ok, "nothing that heals")
}
```

Create `internal/actions/healing_potion_shipped_test.go`:

```go
package actions

import (
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/stretchr/testify/require"
)

// K10 on the shipped world: exactly these potions heal, by id, so a new or
// changed potion that starts or stops healing is a deliberate change here.
// Loads the world as TestPurgeableConditionIdsOnTheShippedWorld does
// (drink_purge_shipped_test.go): t.Chdir to the repo root, both registries
// swapped for empty seeds and restored after.
func TestIsHealingPotion_OnTheShippedWorld(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller(0) failed")
	}
	t.Chdir(filepath.Join(filepath.Dir(thisFile), "..", ".."))

	mudlog.SetupLogger(nil, `LOW`, ``, false)
	configs.SetConfigForTest(t, configs.GetConfig())
	require.NoError(t, configs.ReloadConfigForTest(t))
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{}))
	t.Cleanup(items.SeedItemsForTest(map[int]*items.ItemSpec{}))
	conditions.LoadDataFiles()
	items.LoadDataFiles()
	require.GreaterOrEqual(t, len(items.GetAllItemSpecs()), 400, "this test is not seeing the shipped world")

	var healing []int
	for _, spec := range items.GetAllItemSpecs() {
		if IsHealingPotion(items.Item{ItemId: spec.ItemId}) {
			healing = append(healing, spec.ItemId)
		}
	}
	slices.Sort(healing)
	require.Equal(t, []int{
		30001, // Small Red Potion: health tick
		30028, // Minor Antidote: health tick
		30036, // Healing Salve: healthrecovery 3
		30039, // Warrior's Brew: healthrecovery 2
		30040, // Preacher's Tincture: healthrecovery 2
		30042, // Elixir of Renewal: healthrecovery 2
		30065, // Mire Renewal Draught: the Elixir's condition
	}, healing)

	// Potions the rule must refuse are really in the data, so their absence
	// above means something.
	for id, why := range map[int]string{
		30012: "a conviction tick",
		30037: "stamina recovery",
		40109: "health recovery below zero",
	} {
		spec := items.GetItemSpec(id)
		require.NotNil(t, spec, "item %d (%s) is no longer shipped; pick another refusal", id, why)
		require.Equal(t, items.Potion, spec.Type)
		require.Equal(t, items.Drinkable, spec.Subtype)
	}
}
```

(`items.GetItemSpec(id) *ItemSpec`, `itemspec.go:829`, is what `Item.GetSpec` reads at `items.go:339`.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/actions/ -run 'TestIsHealingPotion|TestFirstHealingPotion_' -count=1`
Expected: FAIL to compile: `undefined: IsHealingPotion`, `undefined: FirstHealingPotion`.

- [ ] **Step 3: Create `internal/actions/healing_potion.go`**

```go
package actions

import (
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/statmods"
)

// IsHealingPotion reports whether it is a potion that restores health when
// drunk (plan 3c, K10): a drinkable potion (spec Type items.Potion, Subtype
// items.Drinkable) one of whose conditions heals by healsHealth. The touch
// deck's potion slot asks it, through FirstHealingPotion.
func IsHealingPotion(it items.Item) bool {
	spec := it.GetSpec()
	if spec.Type != items.Potion || spec.Subtype != items.Drinkable {
		return false
	}
	for _, id := range spec.ConditionIds {
		if healsHealth(conditions.GetConditionSpec(id)) {
			return true
		}
	}
	return false
}

// healsHealth reports whether a condition restores health: a health tick
// with a positive percent, or a positive healthrecovery statmod. A missing
// spec heals nothing.
func healsHealth(c *conditions.ConditionSpec) bool {
	if c == nil {
		return false
	}
	if c.TickPool == string(characters.PoolHealth) && c.TickPercent > 0 {
		return true
	}
	return c.StatMods.Get(string(statmods.HealthRecovery)) > 0
}

// FirstHealingPotion returns the first healing potion char carries in
// quaff's own search order, the bandolier and then the backpack
// (actions.Quaff), and whether there is one.
func FirstHealingPotion(char *characters.Character) (items.Item, bool) {
	for _, pool := range [][]items.Item{char.PotionItems, char.Items} {
		for _, it := range pool {
			if IsHealingPotion(it) {
				return it, true
			}
		}
	}
	return items.Item{}, false
}
```

- [ ] **Step 4: Run and pass**

Run: `go test ./internal/actions/ -run 'TestIsHealingPotion|TestFirstHealingPotion_' -count=1`
Expected: `ok` (the shipped test included: it lists the seven ids).

- [ ] **Step 5: Sabotage**

(a) In `healsHealth` change `c.TickPercent > 0` to `c.TickPercent != 0`. Run step 4: `TestIsHealingPotion/a_harmful_health_tick` FAILS. Restore.
(b) Change `return c.StatMods.Get(string(statmods.HealthRecovery)) > 0` to `return c.StatMods.Get(string(statmods.HealthRecovery)) != 0`. Run it again: `TestIsHealingPotion/slowed_health_recovery` and `TestIsHealingPotion_OnTheShippedWorld` (40109 appears) FAIL. Restore the exact line.
(c) In `FirstHealingPotion` change `[][]items.Item{char.PotionItems, char.Items}` to `[][]items.Item{char.Items, char.PotionItems}`. Run it again: `TestFirstHealingPotion_QuaffsOrder` FAILS (`the bandolier comes first`). Restore, re-run: `ok`.

- [ ] **Step 6: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test . ./internal/guards/ ./internal/actions/ -count=1` (`ok` three times).

```bash
git add internal/actions/healing_potion.go internal/actions/healing_potion_test.go internal/actions/healing_potion_shipped_test.go
git commit -F - <<'EOF'
feat(actions): IsHealingPotion and FirstHealingPotion (#779, plan 3c K10)

A healing potion is a drinkable potion one of whose conditions ticks
health by a positive percent or raises health recovery. Seven shipped
potions qualify, pinned by id. FirstHealingPotion finds the first in
quaff's order (bandolier, then backpack); the touch deck's potion slot
will offer it. The survival planner's stub is left alone: wiring it
would change mob behaviour.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 5: `internal/buttons`: the combat cells, the fight record, `Plain`, `Side`, `Memo` (K1, K2, K11's cell, K19, K20, K21, K29)

Facts this task leans on, read on master `d0f599ffd`:

- `layout.go:11-21` the named cells; `:37` `shortcutCells = []string{CellShortcut1, CellShortcut2}`; `:51` `isShortcutCell`; `:84-87` `uprightPlaces`; `:92-98` `sidewaysPlaces`; `:103-122` `CellIndex`; `:132-148` `cellShown`.
- `provider.go:318-333` `checkProvider` (roles: no kind; `isShortcutCell`: a kind from `ShortcutKinds`; else an error). `Register` (236-249, the function at 239) and `RegisterForTest` (254) both call it.
- `top.go:17` `topCap`; `:38-54` `BuildTop` (loops `slices.Concat(Roles, shortcutCells)`); `:62-96` `moveButtons(ctx, out)` (its only caller is `top.go:46`, grep `moveButtons\(`); `:133-162` `providerButton` (a shortcut cell's id is `ShortcutId`, any other `RoleId`); `:170-203` `Signature` (one `flag` per bool).
- `ids.go:16-26` `held`; `heldBy` under `mu` (`buttons.go:57`); `buttons.go:161-167` `Forget` deletes `heldBy[userId]`, so anything in `held` goes with it.
- `context.go:14-26` `Context` (`sight` 24 and `visible` 25 caches); `:38-40` `Fresh` builds a new `Context` with nothing cached.
- `protocol.go:40-54` `Button` (`Pin bool json:"pin"` last); `:61-66` `Top{State, Top, Reset, Note}`.
- `level.go:72-85` `currentFace` refuses a slot `cellShown` hides; `Press` (270-295) and `Open` (26-40) both go through it. `top.go:133-162` `providerButton` drops a shortcut cell's id when it builds no button there (`dropShortcut`, `ids.go:159-165`), so a move cell asked by the grid loop out of a fight would lose the id `Top.Side` gave it (K29).
- Approved mockup (`final-review.html:22-24, 38-43`, read in the main checkout): upright combat row 1 `Flee Bash Trip Taunt Target Interact`, row 2 `Kick Grapple Renew Attack Cast More` (Flee 0, moves 1, 2, 6, 7, contextual 3 and 8); sideways rows `Flee Bash Trip` / `Kick Grapple Taunt` / `Renew Target Interact` / `Attack Cast More` / `Potion (empty) Menu` (Flee 0, moves 1 to 4, contextual 5, 6, 12; 13 empty; 14 Menu).
- Guards that pin today's behaviour and change here: `layout_test.go:64` `{StateCombat, CellShortcut1, true}` (K1 makes it false); `provider_test.go:14` `Register(FuncProvider{SlotName: "flee"})` "flee is not a slot in 3a-1" (after this task `flee` is a slot, so that line would register a provider for the whole test binary and not panic); `modules/gmcp/gmcp.Buttons_test.go:365-384` `TestWireFreeze_ButtonsFieldNames` (gains `plain` and `side`); `top_test.go:151-187` `TestSignature_ChangesWithWhatTheClientDraws` (gains `Plain` and `Side`). `layout_test.go:69` `{StateFree, "flee", false}` stays true to K1 (Flee is combat only). `top_test.go:68-90` (`Len 2` in a fight with Attack and Interact probes) is unchanged: no combat provider is registered in this package's tests.

**Files:**
- Modify: `internal/buttons/layout.go` (the cells, `combatCells`, `cellKinds`, `isShortcutCell`, the places, `cellShown`, `sideCells`, `sideShown`)
- Modify: `internal/buttons/provider.go` (`checkProvider`)
- Modify: `internal/buttons/top.go` (`topSlots`, `topCap`, `BuildTop`, `moveButtons`, the new `deckWays` and `HasOtherExits`, `providerButton` split into `placedButton`, the new `sideButtons`, `Signature`)
- Modify: `internal/buttons/level.go` (`currentFace` admits a Side cell)

This task owns every `internal/buttons` change Tasks 6 to 9 lean on (reconciliation RC4): the acting cell's mechanism (BuildTop asks `CellActing`'s provider first and tells `moveButtons` whether the other-exits button yields the cell), the exported `HasOtherExits` that Task 7's acting provider reads, `Plain` for the special attacks (O6) and `Top.Side` for the Health tab (O3). Tasks 6 to 10 do not edit `internal/buttons` production code (Task 9 edits only `state_test.go`).
- Modify: `internal/buttons/protocol.go` (`Button.Plain`, `Top.Side`)
- Create: `internal/buttons/fight.go` (`Fight`, `FightOf`, `SetFight`, `EndFight`)
- Modify: `internal/buttons/ids.go` (`held.fight`)
- Modify: `internal/buttons/context.go` (`Context.memo`, `Memo`)
- Modify: `internal/buttons/layout_test.go`, `internal/buttons/provider_test.go`, `internal/buttons/top_test.go`
- Create: `internal/buttons/fight_test.go`, `internal/buttons/context_test.go`, `internal/buttons/side_test.go`
- Modify: `modules/gmcp/gmcp.Buttons_test.go` (`TestWireFreeze_ButtonsFieldNames`; `startDeckFight` ends the fight record at cleanup)

- [ ] **Step 1: Write the failing tests**

In `internal/buttons/layout_test.go`, replace the row list of `TestCellShown_WhatEachStateShows` (lines 61-71, from `{StateFree, CellNorth, true}` through `{StateAsleep, RoleInteract, false}, {StateCombat, RoleInteract, true},`) with:

```go
		{StateFree, CellNorth, true}, {StateFree, CellOtherExits, true}, {StateFree, RoleInteract, true}, {StateFree, CellShortcut1, true},
		{StateAsleep, CellNorth, true}, {StateAsleep, CellOtherExits, false}, {StateAsleep, RoleMore, true},
		{StateCombat, CellNorth, false}, {StateCombat, CellOtherExits, false}, {StateCombat, RoleAttack, true},
		// K1: in a fight row 5's first cell is the third contextual slot's;
		// shortcut-2 stays for a dropped condition (plan 3g).
		{StateCombat, CellShortcut1, false}, {StateCombat, CellShortcut2, true},
		{StateAsleep, CellShortcut2, true}, {StatePrompt, CellShortcut1, false}, {StateDialogue, CellShortcut2, false},
		{StatePrompt, RoleInteract, false}, {StatePrompt, CellNorth, false},
		{StateDialogue, RoleInteract, false}, {StateDialogue, CellNorth, false},
		{StatePages, CellNorth, false}, {StatePages, RoleInteract, false}, {StatePages, CellShortcut1, false},
		{StateFree, "flee", false},
		{StateAsleep, RoleInteract, false}, {StateCombat, RoleInteract, true},
		// K1, K2: the combat cells show in a fight only.
		{StateCombat, CellFlee, true}, {StateCombat, CellMove1, true}, {StateCombat, CellMove4, true},
		{StateCombat, CellContext1, true}, {StateCombat, CellContext3, true},
		{StateFree, CellFlee, false}, {StateFree, CellMove2, false}, {StateFree, CellContext2, false},
		{StateAsleep, CellMove3, false}, {StatePrompt, CellFlee, false}, {StateDialogue, CellContext1, false},
		// K11: Cancel's acting cell is the free state's only.
		{StateFree, CellActing, true}, {StateAsleep, CellActing, false}, {StateCombat, CellActing, false},
		{StatePrompt, CellActing, false},
```

Append to `internal/buttons/layout_test.go`:

```go
// combatPlaces is the approved mockup's combat deck (final-review.html,
// spec revision 4, fact S45) by cell name: upright Flee 0, the moves 1, 2,
// 6 and 7, the contextual slots 3 and 8; sideways Flee 0, the moves 1 to 4,
// the contextual slots 5, 6 and 12.
var combatPlaces = map[string]map[string]int{
	"upright": {CellFlee: 0, CellMove1: 1, CellMove2: 2, CellContext1: 3, CellMove3: 6, CellMove4: 7, CellContext2: 8},
	"sideways": {CellFlee: 0, CellMove1: 1, CellMove2: 2, CellMove3: 3, CellMove4: 4, CellContext1: 5, CellContext2: 6,
		CellContext3: 12},
}

// K1: each combat cell's index on both grids is the mockup's; the upright
// deck has no third contextual slot; Cancel's acting cell is the
// other-exits cell's place (K11).
func TestCellIndex_PlacesTheCombatCellsAsTheMockupDoes(t *testing.T) {
	for name, deck := range map[string]connections.DeckReport{"upright": upright, "sideways": sideways} {
		for cell, want := range combatPlaces[name] {
			got, ok := CellIndex(deck, cell)
			require.True(t, ok, "%s %s", name, cell)
			require.Equal(t, want, got, "%s %s", name, cell)
		}
		acting, ok := CellIndex(deck, CellActing)
		require.True(t, ok, name)
		others, _ := CellIndex(deck, CellOtherExits)
		require.Equal(t, others, acting, "%s: the acting cell is the other-exits cell's place", name)
	}
	_, ok := CellIndex(upright, CellContext3)
	require.False(t, ok, "upright has no third contextual slot (the mockup draws two)")
	wide := connections.DeckReport{Reported: true, Rows: 2, Cols: 10, Reserved: []int{}, Touch: true}
	got, _ := CellIndex(wide, CellMove3)
	require.Equal(t, 10, got, "a wide deck lays the first six columns as upright")
}
```

In `internal/buttons/provider_test.go`, replace line 14:

```go
	require.Panics(t, func() { Register(FuncProvider{SlotName: "flee"}) }, "flee is not a slot in 3a-1")
```

with:

```go
	require.Panics(t, func() { Register(FuncProvider{SlotName: "dodge"}) }, "dodge is not a slot")
```

Append to `internal/buttons/provider_test.go`:

```go
// K2, K11: Flee is a fixed cell and takes no kind; each move cell takes
// combat-move, each contextual cell contextual, the acting cell cancel, and
// no other kind; row 5's cells still take any kind from ShortcutKinds. Only
// the refused ones go through Register (a valid one would stay registered
// for the whole test binary); a valid one is registered and undone at once.
func TestRegister_TheCombatCellsTakeTheirOwnKinds(t *testing.T) {
	for _, tc := range []struct {
		slot, kind string
		ok         bool
	}{
		{CellFlee, ``, true}, {CellFlee, `combat-move`, false},
		{CellMove1, `combat-move`, true}, {CellMove4, `combat-move`, true},
		{CellMove2, `contextual`, false}, {CellMove3, ``, false},
		{CellContext1, `contextual`, true}, {CellContext3, `contextual`, true},
		{CellContext2, `combat-move`, false}, {CellContext1, `hint`, false},
		{CellActing, `cancel`, true}, {CellActing, `hint`, false}, {CellActing, ``, false},
		{CellShortcut1, `combat-move`, true}, {CellShortcut2, `cancel`, true},
	} {
		p := FuncProvider{SlotName: tc.slot, KindName: tc.kind}
		if tc.ok {
			require.NotPanics(t, func() { RegisterForTest(p)() }, "%s with %q", tc.slot, tc.kind)
			continue
		}
		require.Panics(t, func() { Register(p) }, "%s with %q", tc.slot, tc.kind)
		require.Panics(t, func() { RegisterForTest(p) }, "%s with %q: the test door checks too", tc.slot, tc.kind)
	}
}
```

In `internal/buttons/top_test.go`, add `"Plain": func(b *Button) { b.Plain = !b.Plain },` after the `"Pin"` line of the `flips` map (line 170), and after the `noted` check (`require.NotEqual(t, before, Signature(noted), "the note is drawn")`, 182) add:

```go
	sided := base
	sided.Side = []Button{{Id: "x", Label: "Bash"}}
	require.NotEqual(t, before, Signature(sided), "Side is drawn, on the Health tab (plan 3c O3)")
```

Then append:

```go
// kindProbe is a shortcut provider for slot, of kind, that shows label
// (its content key too) and runs line.
func kindProbe(slot, kind, label, line string) FuncProvider {
	return FuncProvider{SlotName: slot, KindName: kind,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: label, Key: label}, true },
		LineFunc: func(*Context, bool) (string, bool) { return line, line != `` }}
}

// combatProbes fills every combat cell and both row 5 cells with a probe
// labelled with its cell's name.
func combatProbes(t *testing.T) {
	t.Helper()
	t.Cleanup(RegisterForTest(probe(CellFlee, Face{Label: CellFlee}, "flee")))
	for _, c := range []string{CellMove1, CellMove2, CellMove3, CellMove4} {
		t.Cleanup(RegisterForTest(kindProbe(c, `combat-move`, c, "bash")))
	}
	for _, c := range []string{CellContext1, CellContext2, CellContext3} {
		t.Cleanup(RegisterForTest(kindProbe(c, `contextual`, c, "taunt")))
	}
	t.Cleanup(RegisterForTest(kindProbe(CellShortcut1, `hint`, CellShortcut1, "hint")))
	t.Cleanup(RegisterForTest(kindProbe(CellShortcut2, `dropped-condition`, CellShortcut2, "cast ward")))
}

// cellsByLabel is each button of top's cell, by its label.
func cellsByLabel(top Top) map[string]int {
	out := map[string]int{}
	for _, b := range top.Top {
		out[b.Label] = b.Cell
	}
	return out
}

// K1, K2, S45: in a fight the top is the approved mockup's, cell for cell,
// on both grids: Flee, the four moves, the contextual slots, the roles and
// sideways shortcut-2; the T, the other-exits cell and shortcut-1 give way.
// Flee carries a session id like a role; a move is a shortcut whose id is
// its content's.
func TestBuildTop_TheCombatCellsTakeTheMockupsCells(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	combatProbes(t)
	t.Cleanup(RegisterForTest(probe(RoleAttack, Face{Label: "Attack"}, "attack #761")))
	startFight(t, viewer)
	for name, deck := range map[string]connections.DeckReport{"upright": upright, "sideways": sideways} {
		t.Run(name, func(t *testing.T) {
			want := map[string]int{"Attack": 9}
			for cell, idx := range combatPlaces[name] {
				want[cell] = idx
			}
			if name == "sideways" {
				want[CellShortcut2] = 13
			}
			top := BuildTop(ctxFor(viewer, room, deck))
			require.Equal(t, StateCombat, top.State)
			require.Equal(t, want, cellsByLabel(top), "only the combat cells, the roles and shortcut-2")
			cells := cellsOf(top)
			require.Equal(t, RoleId(viewer.UserId, CellFlee), cells[0].Id, "Flee is a fixed cell (K2)")
			require.Equal(t, HomeFixed, cells[0].Home)
			require.Equal(t, ShortcutId(viewer.UserId, CellMove1, CellMove1), cells[1].Id, "a move's id is its content's (K2)")
			require.Equal(t, HomeShortcut, cells[1].Home)
			require.True(t, cells[1].Plain, "a special attack is drawn plain (O6, K21)")
			require.False(t, cells[0].Plain, "Flee is a fixed cell")
			require.False(t, cells[combatPlaces[name][CellContext1]].Plain, "a contextual slot keeps its dotted edge")
			require.Nil(t, BuildTop(ctxFor(viewer, room, deck)).Side, "in a fight the moves are on the grid (K29)")
			require.Equal(t, PressResult{Line: "bash", OK: true}, Press(ctxFor(viewer, room, deck), cells[1].Id, false))
		})
	}
}

// K1: out of a fight no combat cell shows, free or asleep; shortcut-1
// shows in both, and the other-exits button when free.
func TestBuildTop_TheCombatCellsShowOnlyInAFight(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	combatProbes(t)
	free := BuildTop(ctxFor(viewer, room, sideways))
	require.Equal(t, KindOtherExits, cellsOf(free)[6].Kind)
	labels := cellsByLabel(free)
	require.Equal(t, 12, labels[CellShortcut1])
	for _, c := range combatCells {
		require.NotContains(t, labels, c, "%s while free", c)
	}
	putToSleep(t, viewer)
	asleep := cellsByLabel(BuildTop(ctxFor(viewer, room, sideways)))
	require.Equal(t, 12, asleep[CellShortcut1])
	for _, c := range combatCells {
		require.NotContains(t, asleep, c, "%s while asleep", c)
	}
}

// K11's cell: Cancel's acting cell shares the other-exits cell's place in
// the free state. While its provider shows a face the other-exits button
// yields the cell; once it shows none the other-exits button is back with
// its session id. Both grids.
func TestBuildTop_TheActingCellTakesTheOtherExitsPlaceWhileItShows(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	showing := true
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: CellActing, KindName: `cancel`,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: "Cancel", Key: "cancel"}, showing },
		LineFunc: func(*Context, bool) (string, bool) { return "cancel", true }}))
	for name, tc := range map[string]struct {
		deck connections.DeckReport
		cell int
	}{"upright": {upright, 3}, "sideways": {sideways, 6}} {
		t.Run(name, func(t *testing.T) {
			showing = true
			top := BuildTop(ctxFor(viewer, room, tc.deck))
			acting := cellsOf(top)[tc.cell]
			require.Equal(t, "Cancel", acting.Label)
			require.Equal(t, HomeShortcut, acting.Home)
			require.Equal(t, ShortcutId(viewer.UserId, CellActing, "cancel"), acting.Id)
			for _, b := range top.Top {
				require.NotEqual(t, KindOtherExits, b.Kind, "the other-exits button yields its cell")
			}
			require.Equal(t, PressResult{Line: "cancel", OK: true}, Press(ctxFor(viewer, room, tc.deck), acting.Id, false))

			showing = false
			back := cellsOf(BuildTop(ctxFor(viewer, room, tc.deck)))[tc.cell]
			require.Equal(t, KindOtherExits, back.Kind, "no face: the other-exits button is back")
			require.Equal(t, RoleId(viewer.UserId, CellOtherExits), back.Id)
		})
	}
}

// K11: HasOtherExits is the other-exits button's own reading of the room
// (deckWays), which Cancel's acting provider (Task 7) reads. The fixture's
// one known exit is north, a T exit; the unfound secret west exit and
// trapdoor are not known; a portal is another exit.
func TestHasOtherExits_ReadsWhatTheOtherExitsButtonReads(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	require.False(t, HasOtherExits(ctxFor(viewer, room, upright)))
	require.True(t, cellsOf(BuildTop(ctxFor(viewer, room, upright)))[3].Dim, "premise: the other-exits button agrees")
	room.Exits["portal"] = exit.RoomExit{RoomId: fixtureNext}
	t.Cleanup(func() { delete(room.Exits, "portal") })
	require.True(t, HasOtherExits(ctxFor(viewer, room, upright)))
	require.False(t, cellsOf(BuildTop(ctxFor(viewer, room, upright)))[3].Dim, "and lights with it")
}
```

(Add `"github.com/GoMudEngine/GoMud/internal/exit"` to `top_test.go`'s imports, which on master are `testing`, `connections`, `messaging`, `users` and `require`. `cellsOf` (`top_test.go:12`) is a `map[int]Button` by grid cell; upright's other-exits cell is 3.)

Create `internal/buttons/fight_test.go`:

```go
package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/stretchr/testify/require"
)

// K19: the fight record lasts the fight. A build in the fight keeps it; the
// first build after the fight ends it (no event marks a fight's end for the
// deck, S12, and the deck builds every round); Forget drops it. FightOf
// hands out a copy, so a caller cannot change the record in place.
func TestFight_LastsTheFightAndNoLonger(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	uid := viewer.UserId
	_, ok := FightOf(uid)
	require.False(t, ok, "no fight, no record")

	startFight(t, viewer)
	want := Fight{Moves: []string{"bash", "trip", "kick", "grapple"}, Context: []string{"taunt", ""}}
	SetFight(uid, want)
	BuildTop(ctxFor(viewer, room, upright))
	got, ok := FightOf(uid)
	require.True(t, ok, "a build in the fight keeps the record")
	require.Equal(t, want, got)
	got.Moves[0] = "fire"
	again, _ := FightOf(uid)
	require.Equal(t, "bash", again.Moves[0], "FightOf hands out a copy")

	viewer.Character.CombatPhase.ForceIdle(state.TransitionReason{})
	require.False(t, viewer.Character.IsInCombat(), "premise: the fight is over")
	_, ok = FightOf(uid)
	require.True(t, ok, "premise: only a build ends the record")
	BuildTop(ctxFor(viewer, room, upright))
	_, ok = FightOf(uid)
	require.False(t, ok, "the first build out of the fight ends it")

	SetFight(uid, Fight{Moves: []string{"bash"}})
	BuildTop(ctxFor(viewer, nil, upright))
	_, ok = FightOf(uid)
	require.False(t, ok, "a build with no room still ends it")

	SetFight(uid, Fight{Moves: []string{"bash"}})
	Forget(uid)
	_, ok = FightOf(uid)
	require.False(t, ok, "Forget drops it")
}

// K19: EndFight on a player with no record does nothing and makes none.
func TestEndFight_WithNoRecordMakesNone(t *testing.T) {
	EndFight(984401)
	mu.Lock()
	_, made := heldBy[984401]
	mu.Unlock()
	require.False(t, made)
}
```

Create `internal/buttons/context_test.go`:

```go
package buttons

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// K20: Memo builds once per key per context, so the seven combat cells read
// one combat plan per round; a fresh context (a press, a rebuild) builds
// again.
func TestContextMemo_BuildsOncePerContext(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	ctx := ctxFor(viewer, room, upright)
	builds := 0
	build := func() any { builds++; return builds }
	require.Equal(t, 1, ctx.Memo("plan", build))
	require.Equal(t, 1, ctx.Memo("plan", build), "the same key reads the first build")
	require.Equal(t, 1, builds)
	require.Equal(t, 2, ctx.Memo("other", build), "another key builds its own")
	require.Equal(t, 3, ctx.Fresh().Memo("plan", build), "a fresh context builds again")
	require.Equal(t, 1, ctx.Memo("plan", build), "and leaves this one's alone")
}
```

In `modules/gmcp/gmcp.Buttons_test.go` `TestWireFreeze_ButtonsFieldNames`, after the `for _, k := range []string{"id", ... "pin"}` loop (lines 378-380), add:

```go
	require.Contains(t, keysOf(buttons.Button{Plain: true}), "plain", "plan 3c O6, K21")
	require.NotContains(t, keysOf(buttons.Button{}), "plain", "a button drawn as before sends no key")
	require.Contains(t, keysOf(buttons.Top{Side: []buttons.Button{{Id: "x"}}}), "side", "plan 3c O3, K29")
	require.NotContains(t, keysOf(buttons.Top{}), "side", "a top with nothing beside it sends no key")
```

(`keysOf` is the test's own `func(v any) map[string]any` closure, `gmcp.Buttons_test.go:366-372`, so these compile as written.)

Create `internal/buttons/side_test.go` (O3, K29):

```go
package buttons

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/stretchr/testify/require"
)

// K29: out of a fight, free or asleep, Top.Side carries the four move
// cells' buttons, on both grids: each at its move cell's grid cell, with its
// content's shortcut id, home shortcut and plain; none of them is on the
// grid. In a fight Side is nil and the moves are on the grid.
func TestBuildTop_SideCarriesTheSpecialAttacksOutOfAFight(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	combatProbes(t)
	check := func(t *testing.T, deck connections.DeckReport) {
		top := BuildTop(ctxFor(viewer, room, deck))
		require.Len(t, top.Side, 4)
		for i, slot := range sideCells {
			idx, ok := CellIndex(deck, slot)
			require.True(t, ok)
			b := top.Side[i]
			require.Equal(t, slot, b.Label)
			require.Equal(t, idx, b.Cell, "%s keeps its move cell's place", slot)
			require.Equal(t, ShortcutId(viewer.UserId, slot, slot), b.Id)
			require.Equal(t, HomeShortcut, b.Home)
			require.True(t, b.Plain, "a special attack is drawn plain (O6)")
		}
		require.NotContains(t, cellsByLabel(top), CellMove1, "Side is never on the grid")
	}
	for name, deck := range map[string]connections.DeckReport{"upright": upright, "sideways": sideways} {
		t.Run(name+"/free", func(t *testing.T) { check(t, deck) })
	}
	putToSleep(t, viewer)
	t.Run("asleep", func(t *testing.T) { check(t, upright) })
}

func TestBuildTop_SideIsNilInAFightAndWithNoProvider(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	require.Nil(t, BuildTop(ctxFor(viewer, room, upright)).Side, "no move provider: nothing beside")
	combatProbes(t)
	startFight(t, viewer)
	require.Nil(t, BuildTop(ctxFor(viewer, room, upright)).Side, "in a fight the moves are on the grid")
}

// K29: a Side id holds from build to build (the grid loop must not drop it),
// and a fight that shows the same content in the same move cell keeps it.
func TestBuildTop_SideIdsHoldRoundToRoundAndIntoTheFight(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	combatProbes(t)
	first := BuildTop(ctxFor(viewer, room, upright)).Side[0].Id
	require.Equal(t, first, BuildTop(ctxFor(viewer, room, upright)).Side[0].Id, "the same id next round")
	startFight(t, viewer)
	idx, _ := CellIndex(upright, CellMove1)
	require.Equal(t, first, cellsOf(BuildTop(ctxFor(viewer, room, upright)))[idx].Id, "the same id in the fight")
}

// K29: a Side id presses out of a fight as the deck's would (currentFace
// admits the cell); once its provider shows other content the old id is
// stale, and once it shows nothing Side drops it.
func TestPress_ASideIdPressesAndGoesStale(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	label := CellMove1
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: CellMove1, KindName: `combat-move`,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: label, Key: label}, label != `` },
		LineFunc: func(*Context, bool) (string, bool) { return "bash", true }}))
	id := BuildTop(ctxFor(viewer, room, upright)).Side[0].Id
	require.Equal(t, PressResult{Line: "bash", OK: true}, Press(ctxFor(viewer, room, upright), id, false))
	label = "Kick"
	require.False(t, Press(ctxFor(viewer, room, upright), id, false).OK, "other content: stale")
	label = ``
	require.Nil(t, BuildTop(ctxFor(viewer, room, upright)).Side, "nothing to show")
	require.False(t, Press(ctxFor(viewer, room, upright), id, false).OK, "a dropped id is stale")
}
```

(Every other move cell has no provider in the last test, so `Side` holds one button. `combatProbes`, `cellsByLabel` and `kindProbe` are the helpers appended to `top_test.go` above.)

In the same file, `startDeckFight` (98-102) starts a fight the deck will now keep a fight record for (Step 6), keyed by the fixture's user id, which every gmcp fixture reuses. Replace it with:

```go
// startDeckFight puts u in a fight with mob 721, and ends the deck's fight
// record for u when the test ends (plan 3c K19: the record lasts until a
// build out of a fight or Forget, so it must not reach the next test).
func startDeckFight(t *testing.T, u *users.UserRecord) {
	t.Helper()
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 721}}, state.TransitionReason{}))
	t.Cleanup(func() { buttons.EndFight(u.UserId) })
}
```

`deckViewer` (51-60) needs no `Forget` of its own: it builds on `exitsFixture`, which already registers `t.Cleanup(func() { buttons.Forget(viewer.UserId) })` (`gmcp.RoomExits_test.go:29`), and `Forget` drops the whole held record, the fight with it (Step 6, T5-6). Every `startDeckFight` caller (`gmcp.Buttons_test.go:174, 592`, `gmcp.ButtonsCost_test.go:26`) gets its viewer from `deckViewer` or `exitsFixture`.

(Helpers: `deckFixture`, `ctxFor`, `startFight`, `putToSleep`, `upright`, `sideways` are `fixture_test.go:19-97`; `cellsOf` and `probe` are `top_test.go:12-25`; `combatPlaces` is the one appended to `layout_test.go` above, in the same package; `connections` is already imported by `layout_test.go` and `top_test.go`.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/buttons/ ./modules/gmcp/ -run 'TestCellShown_|TestCellIndex_|TestRegister_|TestBuildTop_|TestHasOtherExits_|TestSignature_|TestFight_|TestEndFight_|TestContextMemo_|TestWireFreeze_|TestPress_ASideId' -count=1`
Expected: FAIL to compile: `undefined: CellFlee`, `undefined: CellMove1`, `undefined: CellActing`, `undefined: combatCells`, `undefined: Fight`, `undefined: FightOf`, `undefined: HasOtherExits`, `undefined: sideCells`, `ctx.Memo undefined`, `unknown field Plain in struct literal of type Button`, `unknown field Side in struct literal of type Top`.

- [ ] **Step 3: The cells (`layout.go`)**

After the `CellShortcut2` const block (line 21), add:

```go
// The combat state's cells (plan 3c K1, K2), on the T's and the
// other-exits cell's places as the approved mockup draws them: Flee on up,
// the four special moves on north, down, west and south, the first two
// contextual slots on other-exits and east in row-major order, and on the
// sideways phone the third on row 5's first cell. Shown in a fight only
// (cellShown). Flee is a fixed cell, like a role; the others are shortcut
// cells (cellKinds), so new content gets a new id.
const (
	CellFlee     = `flee`
	CellMove1    = `move-1`
	CellMove2    = `move-2`
	CellMove3    = `move-3`
	CellMove4    = `move-4`
	CellContext1 = `context-1`
	CellContext2 = `context-2`
	CellContext3 = `context-3`
	// CellActing is Cancel brought forward while the player acts out of a
	// fight (K11): the other-exits cell's place, in the free state. While
	// its provider shows a face the other-exits button yields the cell
	// (BuildTop).
	CellActing = `acting`
)

// combatCells are the combat state's cells in deck order: Flee, the moves,
// the contextual slots (K1).
var combatCells = []string{CellFlee, CellMove1, CellMove2, CellMove3, CellMove4, CellContext1, CellContext2, CellContext3}

// cellKinds is the one shortcut kind each named shortcut cell outside row 5
// takes (K2, K11): the moves combat-move, the contextual slots contextual,
// the acting cell cancel. Row 5's cells take any kind from ShortcutKinds.
var cellKinds = map[string]string{
	CellMove1: `combat-move`, CellMove2: `combat-move`, CellMove3: `combat-move`, CellMove4: `combat-move`,
	CellContext1: `contextual`, CellContext2: `contextual`, CellContext3: `contextual`,
	CellActing: `cancel`,
}
```

Replace `isShortcutCell` (50-51) with:

```go
// isShortcutCell reports whether slot is a cell a shortcut provider may
// fill: row 5's two, a combat move or contextual cell, or the acting cell.
func isShortcutCell(slot string) bool {
	return slices.Contains(shortcutCells, slot) || cellKinds[slot] != ``
}
```

Replace `uprightPlaces` and `sidewaysPlaces` (81-98) with:

```go
// uprightPlaces is section 5's upright phone, also the first six columns of
// a wide deck: row 1 Up, North, Down, other exits, Target, Interact; row 2
// West, South, East, Attack, Cast, More. In a fight (plan 3c K1, the
// approved mockup) Flee takes Up's place, the moves North, Down, West and
// South, the contextual slots other exits then East; the acting cell is
// other exits' place (K11).
var uprightPlaces = map[string]place{
	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2}, CellOtherExits: {0, 3}, RoleTarget: {0, 4}, RoleInteract: {0, 5},
	CellWest: {1, 0}, CellSouth: {1, 1}, CellEast: {1, 2}, RoleAttack: {1, 3}, RoleCast: {1, 4}, RoleMore: {1, 5},
	CellFlee: {0, 0}, CellMove1: {0, 1}, CellMove2: {0, 2}, CellMove3: {1, 0}, CellMove4: {1, 1},
	CellContext1: {0, 3}, CellContext2: {1, 2},
	CellActing: {0, 3},
}

// sidewaysPlaces is section 5's sideways phone (R19): rows 1 and 2 the T,
// row 3 other exits, Target, Interact; row 4 Attack, Cast, More; row 5 two
// shortcut cells and the client's Menu. In a fight (K1) Flee takes Up's
// place, the moves North, Down, West and South, the contextual slots East,
// then other exits, then row 5's first cell; the acting cell is other
// exits' place (K11).
var sidewaysPlaces = map[string]place{
	CellUp: {0, 0}, CellNorth: {0, 1}, CellDown: {0, 2},
	CellWest: {1, 0}, CellSouth: {1, 1}, CellEast: {1, 2},
	CellOtherExits: {2, 0}, RoleTarget: {2, 1}, RoleInteract: {2, 2},
	RoleAttack: {3, 0}, RoleCast: {3, 1}, RoleMore: {3, 2},
	CellShortcut1: {4, 0}, CellShortcut2: {4, 1},
	CellFlee: {0, 0}, CellMove1: {0, 1}, CellMove2: {0, 2}, CellMove3: {1, 0}, CellMove4: {1, 1},
	CellContext1: {1, 2}, CellContext2: {2, 0}, CellContext3: {4, 0},
	CellActing: {2, 0},
}
```

Replace `cellShown` (124-148) with:

```go
// cellShown reports whether state shows the named cell (D25; decision A1):
// the T moves in the free and asleep states (a move wakes and walks, D31);
// the other-exits cell is free only (asleep it is Wake's, D26); the roles
// stay in a fight; Interact is hidden asleep (R22), the other roles are not;
// shortcut-1 shows free and asleep (in a fight its cell is the third
// contextual slot's, plan 3c K1); shortcut-2 shows free, asleep and in a
// fight, because a dropped condition's shortcut stays in combat (spec
// section 5); the combat cells show in a fight only; Cancel's acting cell
// shows free only (K11); the choice states (prompt, pages, dialogue) show
// none of these cells, their top is choiceTop's.
func cellShown(state, cell string) bool {
	switch cell {
	case CellUp, CellNorth, CellDown, CellWest, CellSouth, CellEast:
		return state == StateFree || state == StateAsleep
	case CellOtherExits, CellActing:
		return state == StateFree
	case RoleInteract:
		// Asleep, Interact's cell is empty: typed play shows a sleeper
		// nothing of the room, so neither does the deck (owner ruling R22).
		return state == StateFree || state == StateCombat
	case RoleTarget, RoleAttack, RoleCast, RoleMore:
		return state == StateFree || state == StateAsleep || state == StateCombat
	case CellShortcut1:
		return state == StateFree || state == StateAsleep
	case CellShortcut2:
		return state == StateFree || state == StateAsleep || state == StateCombat
	case CellFlee, CellMove1, CellMove2, CellMove3, CellMove4, CellContext1, CellContext2, CellContext3:
		return state == StateCombat
	}
	return false
}
```

- [ ] **Step 4: The provider check (`provider.go`)**

Replace `checkProvider` (318-333) with:

```go
// checkProvider is the closed-list check Register and RegisterForTest share:
// a role and Flee take no kind (plan 3c K2); a combat move, contextual or
// acting cell takes its one kind (cellKinds); row 5's cells take a kind from
// ShortcutKinds; anything else is not a slot.
func checkProvider(p Provider) error {
	slot, kind := p.Slot(), p.Kind()
	switch {
	case slices.Contains(Roles, slot) || slot == CellFlee:
		if kind != `` {
			return fmt.Errorf("buttons: the %s role takes no shortcut kind, got %q", slot, kind)
		}
	case cellKinds[slot] != ``:
		if kind != cellKinds[slot] {
			return fmt.Errorf("buttons: cell %s takes the %q kind, got %q", slot, cellKinds[slot], kind)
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

Also change the `Register` doc (236-238) to: `// Register adds p for its slot, at init. A role or Flee with a kind, a combat cell with another kind than its own (cellKinds), a row 5 shortcut cell with a kind not in ShortcutKinds, any other slot, or a second provider for one slot panics: a wiring mistake must stop the boot.`

- [ ] **Step 5: `Button.Plain` and `Top.Side` (`protocol.go`)**

After the `Pin` field (53), add:

```go
	// Plain is a shortcut the client draws without the dotted shortcut
	// edge: a special attack, which a fight settles rather than the game
	// bringing it forward for the moment (plan 3c O6, K21). Home stays
	// shortcut. Omitted when false.
	Plain bool `json:"plain,omitempty"`
```

After `Top`'s `Note` field (65), add:

```go
	// Side is buttons the client draws beside the Health tab's bars, never
	// on the deck grid: out of a fight (free and asleep), the four special
	// attacks' cells (plan 3c O3, K29). Each carries its move cell's grid
	// cell and its content's shortcut id, so a press is the deck's press.
	// Omitted when empty: in a fight the moves are on the grid.
	Side []Button `json:"side,omitempty"`
```

In `layout.go`, after `cellShown`, add:

```go
// sideCells are the cells whose buttons Top.Side carries out of a fight
// (plan 3c O3, K29): the four special attacks, in cell order.
var sideCells = [...]string{CellMove1, CellMove2, CellMove3, CellMove4}

// sideShown reports whether state sends cell in Top.Side instead of on the
// grid: a move cell in the free and asleep states, where Attack shows out of
// a fight (K29). It never overlaps cellShown.
func sideShown(state, cell string) bool {
	return (state == StateFree || state == StateAsleep) && slices.Contains(sideCells[:], cell)
}
```

(`layout.go` already imports `slices`, line 4.)

In `level.go`, change `currentFace`'s first test (73) to `if !cellShown(ctx.State, e.slot) && !sideShown(ctx.State, e.slot) {` and its doc's "the state does not show the cell (decision A22)" to "the state shows the cell neither on the grid nor in Top.Side (decision A22, plan 3c K29)". `Press` and `Open` both go through it (S53), so a Side id presses and opens as the deck's.

- [ ] **Step 6: The fight record (`fight.go`, `ids.go`)**

`FightOf` and `SetFight` are a read and a write, never one update under the lock: Tasks 6 and 7 read the record, change it and store it back. That is safe because every deck build and press for a player runs on the main loop: `modules/gmcp/gmcp.go:409-416` queues `Char.Button.Press` and `Char.Button.Open` as a `GMCPCharOp` event for `MainWorker` rather than handling them on the connection's goroutine, and the watcher builds the round's `Char.Buttons` on the `NewRound` event (reconciliation RC8, verified on master). A future caller off the main loop needs an update function under `mu` instead.

In `ids.go`, add to `held` after `stayLevel *openLevel` (25):

```go
	// fight is the fight the deck settled its combat cells for (plan 3c
	// K19), nil out of a fight; BuildTop ends it.
	fight *Fight
```

Create `internal/buttons/fight.go`:

```go
package buttons

import "slices"

// Fight is what one player's deck settled for the fight under way (plan 3c
// K6, K9, K19): the four special moves, chosen the first time the deck was
// built in the fight and kept until it ends, and what each contextual slot
// shows. It lives in the player's held record under mu, so Forget drops it,
// and BuildTop ends it at the first build out of a fight (no event marks a
// fight's end for the deck, S12, and the deck builds every round).
type Fight struct {
	// Moves are the settled moves' verbs, in cell order (CellMove1 on).
	Moves []string
	// Context is what each contextual slot shows, in cell order
	// (CellContext1 on), "" for an empty slot.
	Context []string
	// Swapped records that a higher-ranked candidate has taken CellContext2
	// once this fight (P27).
	Swapped bool
}

// clone is f with its own slices.
func (f Fight) clone() Fight {
	return Fight{Moves: slices.Clone(f.Moves), Context: slices.Clone(f.Context), Swapped: f.Swapped}
}

// FightOf is userId's fight record, a copy, and whether there is one.
func FightOf(userId int) (Fight, bool) {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || h.fight == nil {
		return Fight{}, false
	}
	return h.fight.clone(), true
}

// SetFight stores a copy of f as userId's fight record.
func SetFight(userId int, f Fight) {
	mu.Lock()
	defer mu.Unlock()
	c := f.clone()
	heldFor(userId).fight = &c
}

// EndFight drops userId's fight record. It makes no held record for a
// player who has none, and allocates nothing (guard 9: BuildTop calls it
// for every player out of a fight, every round).
func EndFight(userId int) {
	mu.Lock()
	defer mu.Unlock()
	if h := heldBy[userId]; h != nil {
		h.fight = nil
	}
}
```

- [ ] **Step 7: `Memo` (`context.go`)**

Add to `Context` after `visible *actions.Visible` (25):

```go
	// memo holds what Memo built for this context, by key.
	memo map[string]any
```

Append to `context.go`:

```go
// Memo is what build returns, built once per key for this context (plan 3c
// K20): the combat cells' providers each read the one combat plan of a
// build, so a round computes it once (guard 9). Fresh starts with nothing
// built, so a press reads the world as it is now.
func (c *Context) Memo(key string, build func() any) any {
	if v, ok := c.memo[key]; ok {
		return v
	}
	v := build()
	if c.memo == nil {
		c.memo = map[string]any{}
	}
	c.memo[key] = v
	return v
}
```

(`Fresh` at 38-40 builds a new `Context` literal, so its `memo` is nil: nothing to change there.)

- [ ] **Step 8: `BuildTop`, `moveButtons`, `Signature` (`top.go`)**

Replace `topCap` (15-17) with:

```go
// topSlots are the provider cells BuildTop asks, in order: the roles, row
// 5's shortcut cells, then the combat cells (plan 3c K1). Cancel's acting
// cell is asked apart, first, since it decides whether the other-exits
// button shows (K11).
var topSlots = slices.Concat(Roles, shortcutCells, combatCells)

// topCap is the most buttons a top can hold: the T, the other-exits cell (or
// the acting cell in its place) and every provider cell. BuildTop sizes its
// slice to it once.
var topCap = len(tCells) + 1 + len(topSlots)
```

Replace `BuildTop` (29-54) with:

```go
// BuildTop builds ctx's top level, the Char.Buttons payload (spec sections 5
// and 6), on the client's grid. It first ends the player's fight record
// when they are out of a fight (plan 3c K19). In a choice state (prompt,
// pages, dialogue) it is the player's answers (choiceTop, plan 3f); that
// top's Top slice is the one cached for the owner, shared by every build, so
// a caller treats it as read-only and clones a button before changing it.
// Otherwise it is the T and the other-exits button in the states that move
// (Cancel's acting cell in the other-exits cell's place while its provider
// shows a face, K11), then each role, shortcut and combat cell a provider
// fills; with no provider registered only the movement cells show (decision
// A1 of plan 3a-1). No room, no deck or a grid the layouts do not know gives
// an empty top.
func BuildTop(ctx *Context) Top {
	if ctx.User != nil && (ctx.User.Character == nil || !ctx.User.Character.IsInCombat()) {
		EndFight(ctx.User.UserId)
	}
	top := Top{State: ctx.State, Top: []Button{}}
	if ctx.Room == nil || GridOf(ctx.Deck) == GridNone {
		return top
	}
	if isChoiceState(ctx.State) {
		return choiceTop(ctx)
	}
	acting, actingShows := providerButton(ctx, CellActing)
	top.Top = moveButtons(ctx, make([]Button, 0, topCap), !actingShows)
	if actingShows {
		top.Top = append(top.Top, acting)
	}
	for _, slot := range topSlots {
		if sideShown(ctx.State, slot) {
			continue // sideButtons builds it: asked here, its id would be dropped every build (K29)
		}
		if b, ok := providerButton(ctx, slot); ok {
			top.Top = append(top.Top, b)
		}
	}
	slices.SortFunc(top.Top, func(a, b Button) int { return a.Cell - b.Cell })
	top.Side = sideButtons(ctx)
	return top
}

// sideButtons are Top.Side (plan 3c O3, K29): in a state that sends the
// move cells beside the deck, each one's button as the grid would draw it
// in a fight. Nil in any other state, and when no move cell shows anything,
// so a top with nothing beside it allocates nothing more (guard 9); the
// first button found sizes the slice for all four, so it grows only once.
func sideButtons(ctx *Context) []Button {
	var side []Button
	for _, slot := range sideCells {
		if !sideShown(ctx.State, slot) {
			return nil
		}
		if b, ok := placedButton(ctx, slot, true); ok {
			if side == nil {
				side = make([]Button, 0, len(sideCells))
			}
			side = append(side, b)
		}
	}
	return side
}
```

Replace `providerButton` (`top.go:129-162`, doc included) with `providerButton` and `placedButton`. The body moves unchanged except the shown rule, now a parameter, and the `Plain` line:

```go
// providerButton is the button slot's provider shows now on the grid: see
// placedButton, with the state's grid rule (cellShown).
func providerButton(ctx *Context, slot string) (Button, bool) {
	return placedButton(ctx, slot, cellShown(ctx.State, slot))
}

// placedButton is the button slot's provider shows now, under the slot's
// role id or its content's shortcut id, at the slot's grid cell; ok false
// when the grid has no such cell, shown is false, no provider fills it or it
// shows nothing. An empty shortcut cell's id is dropped. A special attack's
// cell is drawn plain (plan 3c O6, K21). sideButtons passes shown true for
// a move cell out of a fight (K29).
func placedButton(ctx *Context, slot string, shown bool) (Button, bool) {
	uid := ctx.User.UserId
	shortcut := isShortcutCell(slot)
	idx, placed := CellIndex(ctx.Deck, slot)
	p := providerFor(slot)
	var face Face
	ok := placed && p != nil && shown
	if ok {
		face, ok = p.Face(ctx)
	}
	if !ok {
		if shortcut {
			dropShortcut(uid, slot)
		}
		return Button{}, false
	}
	b := Button{Cell: idx, Label: shortFaceLabel(slot, face.Label, ctx.Deck.CellChars), Aria: face.Aria, Icon: face.Icon,
		Kind: KindCommand, Home: HomeFixed, Dim: face.Dim, Long: face.Long || face.LongOpens, Opens: face.Opens,
		LongOpens: face.LongOpens}
	if b.Aria == `` {
		b.Aria = face.Label // the full text (P18)
	}
	if shortcut {
		b.Home = HomeShortcut
		b.Id = ShortcutId(uid, slot, face.Key)
		b.Plain = cellKinds[slot] == `combat-move`
	} else {
		b.Id = RoleId(uid, slot)
	}
	return b, true
}
```

(Step 3 makes `isShortcutCell` true for the move cells, which is what puts them in this branch; `cellKinds` is Step 3's.)

Replace `moveButtons` with its doc (56-96) by `moveButtons`, `deckWays` and `HasOtherExits`. The room's exits are read once, in `deckWays`, which `moveButtons` and `HasOtherExits` share, so the other-exits button and Cancel's acting cell (Task 7) read one rule (UNIFY):

```go
// moveButtons are the T's cells and the other-exits cell (decision A2):
// each T cell carries its fixed id and is dim when no known deck exit goes
// that way (never in the dark, which offers every fixed id); the other-exits
// cell is dim when the room has no other known deck exit. Room.Info stays
// the source of their states and of the other-exits list (deckWays). The
// buttons are appended to out, which is returned; the other-exits button
// only when otherExits is true (false while Cancel's acting cell holds its
// place, plan 3c K11).
func moveButtons(ctx *Context, out []Button, otherExits bool) []Button {
	ways, others, dark := deckWays(ctx)
	for i, dir := range tCells {
		idx, ok := CellIndex(ctx.Deck, dir)
		if !ok || !cellShown(ctx.State, dir) {
			continue
		}
		b := Button{Id: fixedIds[dir], Cell: idx, Label: dir, Aria: goArias[dir], Kind: KindMove, Home: HomeFixed}
		if !dark && !ways[i] {
			b.Dim = true
			b.Aria = noWayArias[dir]
		}
		out = append(out, b)
	}
	if idx, ok := CellIndex(ctx.Deck, CellOtherExits); ok && otherExits && cellShown(ctx.State, CellOtherExits) {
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

// deckWays reads the room's known deck exits once for ctx's player
// (Room.Info stays their source): which T directions they take, indexed as
// tCells; whether another known deck exit leaves (the other-exits cell's);
// and whether the room is dark to the player (the dark offers every fixed
// id).
func deckWays(ctx *Context) (ways [len(tCells)]bool, others, dark bool) {
	known := rooms.KnownExitsAt(ctx.Room, ctx.User.Character, ctx.Sight())
	deck, _ := rooms.ForDeck(known, ctx.User.UserId)
	for _, ke := range deck.Exits {
		if i := slices.Index(tCells[:], ke.Name); i >= 0 {
			ways[i] = true
		} else {
			others = true
		}
	}
	return ways, others, known.Dark
}

// HasOtherExits reports whether ctx's room has a known deck exit off the T
// for the player: what the other-exits button offers, and what Cancel's
// acting cell gives way to (plan 3c K11; usercommands' acting provider
// reads it).
func HasOtherExits(ctx *Context) bool {
	_, others, _ := deckWays(ctx)
	return others
}
```

In `Signature` (`top.go:164-203`): change its doc's first line to `// Signature is top's content as one comparable string (the note, each button's pin and plain, and Side included), reset left out: the`; size the buffer for both lists, `b := make([]byte, 0, 16+96*(len(top.Top)+len(top.Side)))`; move the loop body into a closure `button := func(btn Button) { ... }` with `flag(btn.Plain)` after `flag(btn.Pin)`; then write:

```go
	for _, btn := range top.Top {
		button(btn)
	}
	if len(top.Side) > 0 {
		b = append(b, "\nside"...) // no button line starts with s: each starts with a quote
		for _, btn := range top.Side {
			button(btn)
		}
	}
```

A closure that appends to `b` keeps the one buffer (guard 9 counts allocations).

In `ids.go`, change `RoleId`'s doc (122-124) to `// RoleId returns the session id of a fixed button (one of Roles, CellOtherExits or CellFlee) for userId, issuing it the first time. A role id resolves its line at press time, through its provider (section 6).`

- [ ] **Step 9: Run the packages**

Run: `go test ./internal/buttons/ ./modules/gmcp/ ./internal/usercommands/ -count=1`
Expected: `ok` three times. The existing `TestBuildTop_EachStateShowsItsCells` still sees two buttons in a fight (no combat provider registered), the existing `TestBuildTop*` and `TestButtons*` tests hold `moveButtons`' behaviour through the `deckWays` change, and `TestChoiceTop_APromptWithPagesBehindItBuildsNothing` still allocates nothing (`EndFight` takes the lock and allocates nothing). `topCap` grows from 14 (`len(tCells) + 1 + len(Roles) + len(shortcutCells)`, `top.go:17`) to 22 with the eight combat cells, so every build's one slice is larger: guard 9's existing bytes bound, `TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck` (`modules/gmcp/gmcp.ButtonsCost_test.go:215-231`, `require.LessOrEqual(t, buildBytes, 2*max(checkBytes, 1), "bytes per op")` at 228: the build's bytes at most twice the Room.Info check's), must still pass for every `costCases` case. Read its `bytes/op` log line with `-v`; if it fails, the extra eight slots are the cause, and the fix is to size the slice to the state's cells (the fight's slots only in combat), never to raise the bound. `Top.Side` adds nothing here (no move provider is registered until Task 6; `sideButtons` returns a nil slice). From Task 6 on, a free top asks the four move providers too; Task 8 Step 10 re-reads guard 9 then.

- [ ] **Step 10: Sabotage**

(a) In `cellShown`, change `case CellShortcut1:` to return `state == StateFree || state == StateAsleep || state == StateCombat`. Run step 9: `TestCellShown_WhatEachStateShows` (row `{StateCombat, CellShortcut1, false}`) and `TestBuildTop_TheCombatCellsTakeTheMockupsCells/sideways` (`shortcut-1` appears at 12) FAIL. Restore the exact line `return state == StateFree || state == StateAsleep`.
(b) In `sidewaysPlaces`, change `CellContext1: {1, 2}, CellContext2: {2, 0}` to `CellContext1: {2, 0}, CellContext2: {1, 2}`. Run step 9: `TestCellIndex_PlacesTheCombatCellsAsTheMockupDoes` and `TestBuildTop_TheCombatCellsTakeTheMockupsCells/sideways` FAIL. Restore.
(c) In `checkProvider`, delete the `case cellKinds[slot] != ``:` arm and its body. Run step 9: `TestRegister_TheCombatCellsTakeTheirOwnKinds` FAILS (a move cell takes `contextual`). Restore.
(d) In `BuildTop`, change `top.Top = moveButtons(ctx, make([]Button, 0, topCap), !actingShows)` to `top.Top = moveButtons(ctx, make([]Button, 0, topCap), true)`. Run step 9: `TestBuildTop_TheActingCellTakesTheOtherExitsPlaceWhileItShows` FAILS (`the other-exits button yields its cell`). Restore.
(e) In `BuildTop`, delete the three lines `if ctx.User != nil && ... { EndFight(ctx.User.UserId) }`. Run step 9: `TestFight_LastsTheFightAndNoLonger` FAILS (`the first build out of the fight ends it`). Restore.
(f) In `Memo`, delete `c.memo[key] = v`. Run step 9: `TestContextMemo_BuildsOncePerContext` FAILS. Restore.
(g) In `Signature`, delete `flag(btn.Plain)`. Run step 9: `TestSignature_ChangesWithWhatTheClientDraws` FAILS (`flipping Plain`). Restore. Then delete the `if len(top.Side) > 0 { ... }` block: the same test FAILS (`Side is drawn`). Restore.
(g2) In `placedButton`, delete `b.Plain = cellKinds[slot] == `combat-move``. Run step 9: `TestBuildTop_TheCombatCellsTakeTheMockupsCells` and `TestBuildTop_SideCarriesTheSpecialAttacksOutOfAFight` FAIL (`drawn plain`). Restore. Change it to `b.Plain = true`: the mockup test FAILS (`a contextual slot keeps its dotted edge`). Restore.
(g3) In `BuildTop`, delete the `if sideShown(ctx.State, slot) { continue }` lines. Run step 9: `TestBuildTop_SideIdsHoldRoundToRoundAndIntoTheFight` FAILS (`the same id next round`). Restore.
(g4) In `currentFace`, change the first test back to `if !cellShown(ctx.State, e.slot) {`. Run step 9: `TestPress_ASideIdPressesAndGoesStale` FAILS at its first press. Restore.
(g5) In `sideButtons`, return `nil` at the top. Run step 9: `TestBuildTop_SideCarriesTheSpecialAttacksOutOfAFight` FAILS (`Len 4`). Restore. In `sideShown`, add `|| state == StateCombat`: `TestBuildTop_SideIsNilInAFightAndWithNoProvider` FAILS. Restore.
(h) In `HasOtherExits`, change `return others` to `return true`. Run step 9: `TestHasOtherExits_ReadsWhatTheOtherExitsButtonReads` FAILS at its first assertion. Restore and re-run step 9: `ok` three times.

- [ ] **Step 11: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test . ./internal/guards/ ./internal/buttons/ ./modules/gmcp/ ./internal/usercommands/ -count=1` (`ok` five times).

```bash
git add internal/buttons/layout.go internal/buttons/provider.go internal/buttons/top.go internal/buttons/level.go internal/buttons/protocol.go internal/buttons/fight.go internal/buttons/ids.go internal/buttons/context.go internal/buttons/layout_test.go internal/buttons/provider_test.go internal/buttons/top_test.go internal/buttons/fight_test.go internal/buttons/context_test.go internal/buttons/side_test.go modules/gmcp/gmcp.Buttons_test.go
git commit -F - <<'EOF'
feat(buttons): the combat state's cells, the fight record, plain, side and Memo (#779 plan 3c)

The combat state gets named cells of its own on the T's and the
other-exits cell's places, as the approved mockup draws them: Flee (a
fixed cell with a session id), four move cells and up to three
contextual cells (shortcut cells of their own kinds). They show only in
a fight; there the T, the other-exits cell and shortcut-1 give way.
Cancel's acting cell takes the other-exits cell's place in the free
state while its provider shows a face. The room's exits are read once,
in deckWays, by the other-exits button and by the new HasOtherExits
the acting cell's provider will read.

A per-player fight record holds the fight's settled moves and slots;
the first build out of a fight ends it and Forget drops it.
Context.Memo is ready for the combat plan.

Button.Plain (json plain) marks a special attack, drawn without the
dotted shortcut edge (owner ruling O6). Top.Side (json side) carries
the four move cells' buttons out of a fight, for the Health tab (O3):
same cells, same ids, and Press and Open take them as the deck's.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 6: Flee and the four move cells (K6 to K8, K20)

**Files:**
- Create: `internal/usercommands/touch_combat.go` (Flee, the four move cells, the settled moves)
- Create: `internal/usercommands/touch_combat_test.go`
- Modify: `internal/usercommands/touch_interact_test.go` (`fight` 52-59: its cleanup also ends the fight record)

Names this task reads, all defined by earlier tasks exactly as the skeleton's "Names" section says: `buttons.CellFlee`, `buttons.CellMove1..4`, `buttons.CellContext1..3`, `buttons.FightOf`, `buttons.SetFight`, `buttons.EndFight`, `(*buttons.Context).Memo` (Task 5); `actions.PlayerMove`, `actions.MoveAim*`, `actions.PlayerMoveFor`, `actions.MoveAvailable` (Task 2); `configs.GetTouchConfig`, `configs.Config.Touch` (Task 1). Existing helpers it calls: `getTestUserAndRoom`, `seedAllRegistries` (`usercommands_test.go:115, 379`), `fight` (`touch_interact_test.go:53`), `interactCtx` (`touch_interact_test.go:24`), `uprightDeck` (`button_roundtrip_test.go:131`), `setLamp` (`touch_interact_guard_test.go:594`), `carry` (`touch_interact_guard_test.go:184`, for `throwableFlask`, which this task defines and Task 8 reuses), `equipBow(c *characters.Character, loaded bool)` (`shoot_test.go:47`, the package's bow fixture; this task's `holdLoadedBow` wraps it with a cleanup, so no second bow helper is written), `actions.SpecialMoveReady` and `actions.SpecialMoveCooldownTag` (`special_move_cooldown.go:15, 34`), `configs.SetConfigForTest` (`configs/testing_support.go:33`), `species.SeedSpeciesForTest` (`species/test_helpers.go:6`).

- [ ] **Step 1: End the fight record with the test fight**

`fight` resets the combat phase at cleanup but leaves the deck's fight record (K19) for user 1, so the next test that builds a combat top would read the last test's settled moves. In `internal/usercommands/touch_interact_test.go` replace `fight` (52-59) with:

```go
// fight puts user in a fight with the Skeleton (mob 100). Its cleanup ends
// the fight and the deck's fight record (plan 3c K19), so no later test reads
// this test's settled moves or contextual slots.
func fight(t *testing.T, user *users.UserRecord) {
	t.Helper()
	require.NoError(t, user.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 100}}, state.TransitionReason{}))
	t.Cleanup(func() {
		user.Character.CombatPhase = combatphase.NewMachine()
		buttons.EndFight(user.UserId)
	})
	require.True(t, user.Character.IsInCombat(), "premise: fighting")
}
```

- [ ] **Step 2: Write the failing tests**

Create `internal/usercommands/touch_combat_test.go`:

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// testMoveOrder is K6's shipped Touch.CombatMoveOrder. Each test sets it
// itself: a test binary reads the Go defaults, never config.yaml
// (dogmud-writing-tests).
var testMoveOrder = []string{"fire", "bash", "trip", "kick", "grapple", "pounce", "maul", "rake", "gore",
	"throttle", "drain", "venom-coat", "cocoon"}

// testBeastSpecies is armedFighter's wolf: legs and no hands or arms, with
// maul and rake among its beast moves.
const testBeastSpecies = 9301

// sidewaysTestDeck is the phone held sideways (5 by 3, Menu reserved), as
// internal/buttons' own fixture reports it (fixture_test.go:30).
var sidewaysTestDeck = connections.DeckReport{Reported: true, Rows: 5, Cols: 3, Reserved: []int{14}, Touch: true}

// moveCellNames are the four move cells in slot order.
var moveCellNames = []string{buttons.CellMove1, buttons.CellMove2, buttons.CellMove3, buttons.CellMove4}

// combatCellNames are every combat cell, Flee first (K1).
var combatCellNames = []string{buttons.CellFlee, buttons.CellMove1, buttons.CellMove2, buttons.CellMove3, buttons.CellMove4,
	buttons.CellContext1, buttons.CellContext2, buttons.CellContext3}

// moveOrder sets Touch.CombatMoveOrder to verbs for the test.
func moveOrder(t *testing.T, verbs ...string) {
	t.Helper()
	cfg := configs.GetConfig()
	cfg.Touch.CombatMoveOrder = configs.ConfigSliceString(verbs)
	configs.SetConfigForTest(t, cfg)
}

// forgetDeck drops everything the deck holds for user now and at cleanup:
// ids, the open level and the fight record (buttons.Forget, K19).
func forgetDeck(t *testing.T, user *users.UserRecord) {
	t.Helper()
	buttons.Forget(user.UserId)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
}

// armedFighter gives the human species arms, legs and hands and puts a
// buckler on user's off hand, so MoveAvailable passes bash (a shield and
// arms), trip and kick (legs) and grapple (arms), and nothing else: no
// ranged weapon, no mutation, no throwable, no beast move. It also seeds
// testBeastSpecies. seedAllRegistries' human has no body parts at all.
func armedFighter(t *testing.T, user *users.UserRecord) {
	t.Helper()
	t.Cleanup(species.SeedSpeciesForTest(map[int]*species.Species{
		0: {SpeciesId: 0, Name: "Human", Size: species.Medium, Selectable: true, BodyParts: []string{"arms", "legs", "hands"}},
		testBeastSpecies: {SpeciesId: testBeastSpecies, Name: "Wolf", Size: species.Medium, BodyParts: []string{"legs"},
			BeastMoves: []string{"maul", "rake"}},
	}))
	buckler := items.Item{ItemId: 90010, Spec: &items.ItemSpec{ItemId: 90010, Name: "buckler", Type: items.Offhand,
		Subtype: items.Wearable}}
	buckler.Validate()
	orig := user.Character.Equipment.Offhand
	user.Character.Equipment.Offhand = buckler
	t.Cleanup(func() { user.Character.Equipment.Offhand = orig })
	require.True(t, user.Character.HasShield(), "premise: the buckler counts as a shield")
}

// holdLoadedBow puts shoot_test.go's loaded longbow in user's hand
// (equipBow, the package's one bow fixture), so MoveAvailable passes fire (a
// ranged weapon, loaded), and gives the old weapon back at cleanup.
func holdLoadedBow(t *testing.T, user *users.UserRecord) {
	t.Helper()
	orig := user.Character.Equipment.Weapon
	equipBow(user.Character, true)
	t.Cleanup(func() { user.Character.Equipment.Weapon = orig })
}

// throwableFlask carries a throwable for user (throw takes Subtype
// Throwable, items.ItemSpec.IsThrowable). Task 8's Attack tests use it too.
func throwableFlask(t *testing.T, user *users.UserRecord) items.Item {
	t.Helper()
	f := items.Item{ItemId: 90040, Spec: &items.ItemSpec{ItemId: 90040, Name: "Fire Flask", Type: items.Object,
		Subtype: items.Throwable}}
	f.Validate()
	carry(t, user, f)
	return f
}

// endFight ends user's fight as the game does when it is over: the combat
// phase goes idle.
func endFight(user *users.UserRecord) { user.Character.CombatPhase = combatphase.NewMachine() }

// topByCell builds user's top on deck and returns each button that sits in
// one of names' cells, by the cell's name (cells as buttons.CellIndex places
// them; a name the grid lacks is skipped).
func topByCell(t *testing.T, user *users.UserRecord, room *rooms.Room, deck connections.DeckReport, names ...string) map[string]buttons.Button {
	t.Helper()
	top := buttons.BuildTop(&buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: deck})
	out := map[string]buttons.Button{}
	for _, name := range names {
		idx, ok := buttons.CellIndex(deck, name)
		if !ok {
			continue
		}
		for _, b := range top.Top {
			if b.Cell == idx {
				out[name] = b
			}
		}
	}
	return out
}

// moveLabels are the move cells' labels in slot order, up to the first
// empty cell.
func moveLabels(top map[string]buttons.Button) []string {
	out := []string{}
	for _, c := range moveCellNames {
		b, ok := top[c]
		if !ok {
			break
		}
		out = append(out, b.Label)
	}
	return out
}

// moveLabel is the button word Task 2's table gives verb.
func moveLabel(t *testing.T, verb string) string {
	t.Helper()
	m, ok := actions.PlayerMoveFor(verb)
	require.True(t, ok, "%s is a player move", verb)
	return m.Label
}

// K6: in a fight the T gives way to Flee and the first four moves of the
// order the character can do; the four are settled in the fight record. A
// move aimed at the foe runs bare, so the game keeps the target (K8, S6).
func TestCombat_FleeAndTheFirstFourMovesTheCharacterCanDo(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, combatCellNames...)
	require.Equal(t, "Flee", top[buttons.CellFlee].Label)
	require.Equal(t, []string{moveLabel(t, "bash"), moveLabel(t, "trip"), moveLabel(t, "kick"), moveLabel(t, "grapple")},
		moveLabels(top), "no bow, so fire is passed over")
	f, ok := buttons.FightOf(user.UserId)
	require.True(t, ok, "the first build in the fight starts the record")
	require.Equal(t, []string{"bash", "trip", "kick", "grapple"}, f.Moves)
	for _, c := range moveCellNames {
		require.False(t, top[c].Dim, "%s: the special-move timer is free", c)
	}
	res := buttons.Press(interactCtx(user, room), top[buttons.CellMove1].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "bash", res.Line)
	res = buttons.Press(interactCtx(user, room), top[buttons.CellFlee].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "flee", res.Line)
}

// K6: a beast gets its beast moves in the order's place for them.
func TestCombat_ABeastGetsItsBeastMoves(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	user.Character.SpeciesId = testBeastSpecies
	t.Cleanup(func() { user.Character.SpeciesId = 0 })
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, []string{moveLabel(t, "trip"), moveLabel(t, "kick"), moveLabel(t, "maul"), moveLabel(t, "rake")},
		moveLabels(top), "no arms: no bash, no grapple; no pounce in its list")
}

// K6, D10: the moves are settled for the fight. Putting the buckler away
// mid-fight moves no cell and changes no id.
func TestCombat_MovesStayPutWhenGearChangesMidFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	fight(t, user)
	before := topByCell(t, user, room, uprightDeck, moveCellNames...)
	user.Character.Equipment.Offhand = items.Item{}
	require.False(t, user.Character.HasShield(), "premise: no shield now")
	after := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, moveLabels(before), moveLabels(after))
	for _, c := range moveCellNames {
		require.Equal(t, before[c].Id, after[c].Id, "%s keeps its content, so its id", c)
	}
}

// K6, K19: the record ends with the fight, and the next fight settles its
// moves afresh. With three moves the fourth cell is empty.
func TestCombat_ANewFightSettlesAgain(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	fight(t, user)
	require.Len(t, moveLabels(topByCell(t, user, room, uprightDeck, moveCellNames...)), 4)
	user.Character.Equipment.Offhand = items.Item{}
	endFight(user)
	buttons.BuildTop(interactCtx(user, room))
	_, held := buttons.FightOf(user.UserId)
	require.False(t, held, "the first build out of the fight ends the record")
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, []string{moveLabel(t, "trip"), moveLabel(t, "kick"), moveLabel(t, "grapple")}, moveLabels(top),
		"no buckler in this fight, so no bash")
	_, filled := top[buttons.CellMove4]
	require.False(t, filled, "three moves: the fourth cell is empty")
}

// K8: throw is never a move cell, even first in the order with a throwable
// carried: it needs an item named, so it lives only in Attack's long level.
func TestCombat_ThrowIsNeverAMoveCell(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, append([]string{"throw"}, testMoveOrder...)...)
	armedFighter(t, user)
	throwableFlask(t, user)
	require.True(t, actions.MoveAvailable(actions.NewUserActorInRoom(user, room), "throw"),
		"premise: the flask makes throw available, so only the aim rule keeps it out")
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, []string{moveLabel(t, "bash"), moveLabel(t, "trip"), moveLabel(t, "kick"), moveLabel(t, "grapple")},
		moveLabels(top), "throw is passed over")
	for _, c := range moveCellNames {
		res := buttons.Press(interactCtx(user, room), top[c].Id, false)
		require.True(t, res.OK, c)
		require.NotEqual(t, "throw", res.Line, "%s must not run throw", c)
	}
}

// K6: a character with no move settles none, and keeps none for the fight
// (the record's empty list is a settled answer, not "not yet settled").
func TestCombat_NoMoveSettlesAsNone(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	fight(t, user)
	require.Empty(t, moveLabels(topByCell(t, user, room, uprightDeck, moveCellNames...)), "premise: no body parts, no gear")
	f, ok := buttons.FightOf(user.UserId)
	require.True(t, ok)
	require.NotNil(t, f.Moves, "settled as none")
	require.Empty(t, f.Moves)
	armedFighter(t, user)
	require.Empty(t, moveLabels(topByCell(t, user, room, uprightDeck, moveCellNames...)), "nothing is re-picked mid-fight")
}

// K7: all four move cells dim together while the special-move timer runs;
// a dim move still presses, and the game refuses it as typed (P6). Flee is
// never dim.
func TestCombat_AllFourMovesDimWhileTheTimerRuns(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	fight(t, user)
	orig := user.Character.Cooldowns
	user.Character.Cooldowns = characters.Cooldowns{actions.SpecialMoveCooldownTag: 2}
	t.Cleanup(func() { user.Character.Cooldowns = orig })
	top := topByCell(t, user, room, uprightDeck, combatCellNames...)
	for _, c := range moveCellNames {
		require.True(t, top[c].Dim, "%s dims while the timer runs", c)
	}
	require.False(t, top[buttons.CellFlee].Dim, "Flee is never dim")
	res := buttons.Press(interactCtx(user, room), top[buttons.CellMove2].Id, false)
	require.True(t, res.OK, "a dim move still presses")
	require.Equal(t, "trip", res.Line)
}

// K8, S7: fire never falls back to the combat target, so its cell's line
// names the target, read at the press; once the target has left, the press
// is stale.
func TestCombat_FireNamesTheTargetAndGoesStaleWhenItLeaves(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	holdLoadedBow(t, user)
	require.Equal(t, messaging.SightFull, messaging.ParticipantSight(user.Character, room), "premise: the square is lit")
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, moveCellNames...)
	require.Equal(t, []string{moveLabel(t, "fire"), moveLabel(t, "bash"), moveLabel(t, "trip"), moveLabel(t, "kick")}, moveLabels(top))
	fire := top[buttons.CellMove1].Id
	res := buttons.Press(interactCtx(user, room), fire, false)
	require.True(t, res.OK)
	require.Equal(t, "fire #100", res.Line)
	room.RemoveMob(100)
	require.False(t, buttons.Press(interactCtx(user, room), fire, false).OK, "the target left: stale")
}

// K8: an aimed shot needs full sight (shoot.go:74), so below it fire's press
// is stale; a melee move still runs bare, as typed it keeps the target.
func TestCombat_FireGoesStaleBelowFullSight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	armedFighter(t, user)
	holdLoadedBow(t, user)
	fight(t, user)
	top := topByCell(t, user, room, uprightDeck, moveCellNames...)
	setLamp(t, user, room, 30, messaging.SightShapes)
	require.False(t, buttons.Press(interactCtx(user, room), top[buttons.CellMove1].Id, false).OK, "fire at shapes: stale")
	res := buttons.Press(interactCtx(user, room), top[buttons.CellMove2].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "bash", res.Line)
}
```

(`items.Item.Loaded` is `items.go:47`; `equipBow` sets it with a `Subtype: items.Shooting` longbow; `HasShield` is `characters/worn.go:298`, reading the off hand through `getWeaponAndArmItems`, `hand_slots.go:232-250`. Check first that Task 2's `MoveAvailable` reads bash, trip, kick, grapple and fire from the same gates as `command_readiness.go:66-147`; if a gate differs, adjust the fixture, never the expectation's reason.)

- [ ] **Step 3: Run them to see them fail**

Run: `go test ./internal/usercommands/ -run 'TestCombat_' -count=1`
Expected: FAIL at run time (the tests name no Task 6 symbol, so they compile): no provider fills the combat cells yet, so `TestCombat_FleeAndTheFirstFourMovesTheCharacterCanDo` fails with `expected: "Flee" actual: ""`, and every test that reads `moveLabels` sees an empty list. (The plan's earlier `TestCombat_FleeAnswersInAFightUnderAPrompt` is withdrawn by O1: no question is open in a fight.)

- [ ] **Step 4: Implement `touch_combat.go`**

Create `internal/usercommands/touch_combat.go`:

```go
package usercommands

import (
	"slices"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/state"
)

// The touch deck's combat state (#779, touch arc spec 3 sections 5 and 9.1;
// plan 3c K1 to K8): Flee on the up cell and four special moves on the T's
// other cells. The moves are settled the first time the deck is built in a
// fight and kept in the fight record until it ends (K6), so a change of gear
// mid-fight moves no cell. One build reads the settled moves once
// (Context.Memo, K20). Each line is what the player would type: a move aimed
// at the foe runs bare, as typed it keeps the target (S6); fire names its
// target, since it never falls back to one (S7).

// init registers Flee and the four move cells.
func init() {
	buttons.Register(fleeProvider{})
	for slot := range moveCells {
		buttons.Register(moveProvider{slot: slot})
	}
}

// moveCells are the four move cells in slot order.
var moveCells = [...]string{buttons.CellMove1, buttons.CellMove2, buttons.CellMove3, buttons.CellMove4}

// kindCombatMove is the move cells' shortcut kind (buttons.ShortcutKinds).
const kindCombatMove = `combat-move`

// combatMovesMemo is the build memo key of the settled moves (K20).
const combatMovesMemo = `combat-moves`

// fleeProvider fills CellFlee: a fixed button for the session (K2) whose
// press flees as typed. It answers whenever the player is in a fight, read
// from the character, the fact flee itself needs (T18). cellShown keeps the
// cell off the grid outside combat.
type fleeProvider struct{}

// Slot is the Flee cell.
func (fleeProvider) Slot() string { return buttons.CellFlee }

// Kind is empty: Flee is a fixed cell, like a role (K2).
func (fleeProvider) Kind() string { return `` }

// fighting reports whether ctx's player is in a fight.
func fighting(ctx *buttons.Context) bool {
	return ctx != nil && ctx.User != nil && ctx.User.Character != nil && ctx.User.Character.IsInCombat()
}

// Face is Flee in a fight, the same every round (guard 9: one field read).
func (fleeProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if !fighting(ctx) {
		return buttons.Face{}, false
	}
	return buttons.Face{Label: `Flee`}, true
}

// Line flees while the player is in a fight; flee names no object, so there
// is nothing else to check at the press.
func (fleeProvider) Line(ctx *buttons.Context, _ bool) (string, bool) { return `flee`, fighting(ctx) }

// Level opens nothing.
func (fleeProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}

// moveProvider fills one move cell with the fight's settled move in its
// slot; the cell is empty when fewer moves were settled.
type moveProvider struct{ slot int }

// Slot is the move cell of this slot.
func (p moveProvider) Slot() string { return moveCells[p.slot] }

// Kind is the combat-move shortcut kind.
func (moveProvider) Kind() string { return kindCombatMove }

// move is the settled move in p's slot, ok false when there is none.
func (p moveProvider) move(ctx *buttons.Context) (actions.PlayerMove, bool) {
	moves := settledMoves(ctx)
	if p.slot >= len(moves) {
		return actions.PlayerMove{}, false
	}
	return actions.PlayerMoveFor(moves[p.slot])
}

// Face is the move's word, keyed by its verb, so a new move gets a new id
// (ShortcutId). All four dim while the special-move timer runs (K7); the
// timer is not per-round busy state (P19).
func (p moveProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	m, ok := p.move(ctx)
	if !ok {
		return buttons.Face{}, false
	}
	return buttons.Face{Label: m.Label, Key: m.Verb, Dim: !actions.SpecialMoveReady(ctx.User.Character)}, true
}

// Line is the move as typed (K8): bare for a move aimed at the foe or at
// nothing, and fire at the combat target, checked at the press.
func (p moveProvider) Line(ctx *buttons.Context, _ bool) (string, bool) {
	m, ok := p.move(ctx)
	if !ok {
		return ``, false
	}
	if m.Aim == actions.MoveAimNamed {
		return foeLine(ctx, m.Verb)
	}
	return m.Verb, true
}

// Level opens nothing.
func (moveProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}

// settledMoves is the fight's moves (K6), read once per build (K20).
func settledMoves(ctx *buttons.Context) []string {
	return ctx.Memo(combatMovesMemo, func() any { return settleMoves(ctx) }).([]string)
}

// settleMoves reads the moves settled in the fight record, or, on the first
// build in a fight, picks them now and settles them there. A settled list is
// never nil, so an empty one means "none", not "not yet". Out of a fight it
// is nil.
func settleMoves(ctx *buttons.Context) []string {
	u := ctx.User
	if u == nil || u.Character == nil || !u.Character.IsInCombat() {
		return nil
	}
	f, _ := buttons.FightOf(u.UserId)
	if f.Moves != nil {
		return f.Moves
	}
	f.Moves = pickMoves(actions.NewUserActorInRoom(u, ctx.Room))
	buttons.SetFight(u.UserId, f)
	return f.Moves
}

// pickMoves is the first four verbs of Touch.CombatMoveOrder the actor can
// do (actions.MoveAvailable). throw is never a slot: it needs an item (K8).
func pickMoves(actor actions.Actor) []string {
	moves := make([]string, 0, len(moveCells))
	for _, verb := range configs.GetTouchConfig().CombatMoveOrder {
		if len(moves) == len(moveCells) {
			break
		}
		m, ok := actions.PlayerMoveFor(verb)
		if !ok || m.Aim == actions.MoveAimItem || slices.Contains(moves, verb) {
			continue
		}
		if actions.MoveAvailable(actor, verb) {
			moves = append(moves, verb)
		}
	}
	return moves
}

// foeLine is verb aimed at the player's combat target by its id form, for a
// move that always names its target (fire, S7). ok is false when there is no
// target, or it is not here or not seen at full sight, the sight an aimed
// shot needs (shoot.go:74), so the press is stale.
func foeLine(ctx *buttons.Context, verb string) (string, bool) {
	ref, ok := combatTargetRef(ctx.User.Character.CurrentCombatTarget())
	if !ok || !ctx.Fresh().Visible().Sees(ref, messaging.SightFull) {
		return ``, false
	}
	return verb + ` ` + ref, true
}

// combatTargetRef is a combat target as the ref a typed line names it by,
// "#<mob instance id>" or "@<user id>" (the form actions.FigureRef reads);
// ok false for no target.
func combatTargetRef(t state.ActorRef) (string, bool) {
	switch {
	case t.MobInstanceId > 0:
		return `#` + strconv.Itoa(t.MobInstanceId), true
	case t.UserId > 0:
		return `@` + strconv.Itoa(t.UserId), true
	}
	return ``, false
}
```

(Check first: Task 5's `checkProvider` takes `CellFlee` with no kind and the move cells with `combat-move`; `providerButton` gives `CellFlee` a `RoleId` and the move cells a `ShortcutId`. If `Memo`'s signature differs from `Memo(key string, build func() any) any`, the compiler wins and the memo stays one call per build.)

- [ ] **Step 5: Run them to see them pass**

Run: `go test ./internal/usercommands/ -run 'TestCombat_' -count=1`
Expected: `ok`.

- [ ] **Step 6: Sabotage**

(a) In `settleMoves` delete the three lines `if f.Moves != nil { return f.Moves }`. Run step 5: `TestCombat_MovesStayPutWhenGearChangesMidFight` FAILS (the moves are re-picked without the buckler, so the labels move) and `TestCombat_NoMoveSettlesAsNone` FAILS (armed mid-fight, four moves appear). Restore.
(b) In `foeLine` change `messaging.SightFull` to `messaging.SightShapes`. Run step 5: `TestCombat_FireGoesStaleBelowFullSight` FAILS (`fire at shapes: stale`). Restore.
(c) In `pickMoves` delete `|| m.Aim == actions.MoveAimItem`. Run step 5: `TestCombat_ThrowIsNeverAMoveCell` FAILS (`throw is passed over`: the first move cell reads `Throw`). Restore the exact condition `if !ok || m.Aim == actions.MoveAimItem || slices.Contains(moves, verb) {` and re-run step 5: `ok`.

- [ ] **Step 7: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test ./internal/usercommands/ ./internal/buttons/ ./modules/gmcp/ . ./internal/guards/ -count=1` (`ok` five times; use `-p 2` if the desktop stalls). `modules/gmcp`'s `TestButtonsWatch_AFightSendsAtMostThreeTimesInTenRounds` now builds the real combat cells: Flee and the settled moves keep their ids each round, so its send count holds.

```bash
git add internal/usercommands/touch_combat.go internal/usercommands/touch_combat_test.go internal/usercommands/touch_interact_test.go
git commit -F - <<'EOF'
feat(touch): Flee and four settled special moves in a fight (#779 plan 3c)

In a fight the T's cells carry Flee and the first four special moves of
Touch.CombatMoveOrder the character can do, settled in the fight record
on the first build of the fight and kept until it ends, so gear changed
mid-fight moves no cell. All four dim while the special-move timer
runs. A move aimed at the foe runs bare, as typed it keeps the target;
fire names the combat target, read at the press and stale once it has
left or cannot be seen clearly.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 7: The contextual cells and Cancel's acting cell (K9 to K11)

**Files:**
- Create: `internal/usercommands/touch_combat_context.go` (the ranking, the slots, `CellActing`'s Cancel, `carriedAnywhere`)
- Modify: `internal/usercommands/assist.go` (the named branch 46-58 becomes `assistMemberNamed`)
- Modify: `internal/usercommands/touch_combat_test.go`

This task does not edit `internal/buttons` (reconciliation RC4): Task 5 already lays `CellActing` (asked before `moveButtons`, so the other-exits button yields the cell while the acting provider shows a face) and exports `buttons.HasOtherExits`, the other-exits button's own reading of the room. This task writes only the provider and its rule, "acting and no other exits".

Existing code it calls: `parties.Get`, `Party.UserIds`, `Party.InvitePlayer`, `Party.AcceptInvite` (`parties.go:38, 153, 302, 312`); `Character.GetSetting` (`character.go:783`); `Character.EngagedTarget` (`character.go:929`); `Character.PotionItems` (`character.go:145`); `Item.ShorthandId` (`items.go:586`); `Item.DisplayNameFor` (`bauble_viewer.go:25`); `buttons.HasOtherExits` (Task 5); `carry` (`touch_interact_guard_test.go:184`); `addSkeleton` (`touch_interact_test.go:189`); `actions.FirstHealingPotion` and `actions.IsHealingPotion` (Task 4); `actions.MoveAvailable` (Task 2: its `taunt` check is "not silenced", reconciliation RC9); `actions.NewUserActorInRoom` (as Task 6's `settleMoves` calls it).

- [ ] **Step 1: Write the failing tests**

In `internal/usercommands/touch_combat_test.go` replace the import block with:

```go
import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/species"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/activity"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)
```

and append:

```go
// contextCellNames are the contextual cells in slot order.
var contextCellNames = []string{buttons.CellContext1, buttons.CellContext2, buttons.CellContext3}

// testMendingId is healingPotion's condition: a health tick with a
// positive percent, what K10 reads as healing.
const testMendingId = 9302

// slotLabels are the first n contextual cells' labels, "" for an empty one.
func slotLabels(top map[string]buttons.Button, n int) []string {
	out := make([]string, n)
	for i, c := range contextCellNames[:n] {
		out[i] = top[c].Label
	}
	return out
}

// castSpell starts a cast of Sparks for user, as cancel_spell_test.go does;
// its cleanup stops it.
func castSpell(t *testing.T, user *users.UserRecord) {
	t.Helper()
	if user.Character.Activity == nil {
		user.Character.Activity = activity.NewMachine()
	}
	require.NoError(t, user.Character.Activity.TransitionToCasting(
		activity.CastingData{SpellId: "sparks", ConvictionSpent: 3, FoldsNeeded: 4},
		state.TransitionReason{Trigger: activity.TriggerCastBegin}))
	t.Cleanup(func() { stopCasting(user) })
	require.True(t, user.Character.IsActing(), "premise: casting")
}

// stopCasting ends user's cast.
func stopCasting(user *users.UserRecord) {
	_ = user.Character.Activity.TransitionToFree(state.TransitionReason{Trigger: "test-cleanup"})
}

// foeHeldBy puts mob mobId in a fight aimed at ref.
func foeHeldBy(t *testing.T, mobId int, ref state.ActorRef) {
	t.Helper()
	m := mobs.GetInstance(mobId)
	require.NotNil(t, m)
	orig := m.Character.CombatPhase
	m.Character.CombatPhase = combatphase.NewMachine()
	require.NoError(t, m.Character.CombatPhase.TransitionToEngaging(combatphase.EngagingData{Target: ref}, state.TransitionReason{}))
	t.Cleanup(func() { m.Character.CombatPhase = orig })
}

// engageMob puts u in an engaged fight with mob mobId (EngagedTarget reads
// only the Engaged phase, so the round tick advances it).
func engageMob(t *testing.T, u *users.UserRecord, mobId int) {
	t.Helper()
	m := combatphase.NewMachine()
	require.NoError(t, m.TransitionToEngaging(combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: mobId}}, state.TransitionReason{}))
	m.OnRoundTick()
	u.Character.CombatPhase = m
	t.Cleanup(func() { u.Character.CombatPhase = combatphase.NewMachine() })
	require.Equal(t, mobId, u.Character.EngagedTarget().MobInstanceId, "premise: engaged")
}

// healingPotion is a drinkable potion named name whose condition ticks
// health back (K10, S22), not yet carried. It adds its condition to the
// registry seedAllRegistries built (conditions 100 and 101 and the shipped
// records) rather than replacing it: conditions has no add-one helper, and
// SeedConditionsForTest swaps the whole map, so the map is rebuilt from
// GetAllConditionIds and GetConditionSpec with the potion's condition added,
// and the cleanup puts the previous map back.
func healingPotion(t *testing.T, name string) items.Item {
	t.Helper()
	specs := map[int]*conditions.ConditionSpec{}
	for _, id := range conditions.GetAllConditionIds() {
		specs[id] = conditions.GetConditionSpec(id)
	}
	specs[testMendingId] = &conditions.ConditionSpec{ConditionId: testMendingId, Name: "Test Mending", RoundInterval: 1,
		TriggerCount: 3, TickPool: "health", TickPercent: 5}
	t.Cleanup(conditions.SeedConditionsForTest(specs))
	require.NotNil(t, conditions.GetConditionSpec(101), "premise: seedAllRegistries' conditions are still there")
	p := items.Item{ItemId: 90030, Spec: &items.ItemSpec{ItemId: 90030, Name: name, Type: items.Potion,
		Subtype: items.Drinkable, ConditionIds: []int{testMendingId}}}
	p.Validate()
	require.True(t, actions.IsHealingPotion(p), "premise: K10 reads it as healing")
	return p
}

// K9: the slots fill in rank order, Cancel while casting, then Taunt while
// someone else holds the player's foe, then a healing potion. Sideways has
// three slots; upright two, so the potion is left out there.
func TestCombat_ContextualSlotsFillInRankOrder(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	foeHeldBy(t, 100, state.ActorRef{UserId: 2})
	carry(t, user, healingPotion(t, "Small Red Potion"))
	castSpell(t, user)
	side := topByCell(t, user, room, sidewaysTestDeck, combatCellNames...)
	require.Equal(t, []string{"Cancel", "Taunt", "Potion"}, slotLabels(side, 3))
	buttons.EndFight(user.UserId)
	up := topByCell(t, user, room, uprightDeck, combatCellNames...)
	require.Equal(t, []string{"Cancel", "Taunt"}, slotLabels(up, 2))
	res := buttons.Press(interactCtx(user, room), up[buttons.CellContext2].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "taunt", res.Line, "a bare taunt keeps the target (S6)")
}

// K9: a slot keeps its content while it still applies. When the foe turns on
// the player Taunt goes, and the potion stays in contextual 2 with its id.
func TestCombat_ASlotKeepsItsContent(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	foeHeldBy(t, 100, state.ActorRef{UserId: 2})
	carry(t, user, healingPotion(t, "Small Red Potion"))
	top := topByCell(t, user, room, uprightDeck, combatCellNames...)
	require.Equal(t, []string{"Taunt", "Potion"}, slotLabels(top, 2))
	potion := top[buttons.CellContext2].Id
	foeHeldBy(t, 100, state.ActorRef{UserId: user.UserId})
	top = topByCell(t, user, room, uprightDeck, combatCellNames...)
	require.Equal(t, []string{"", "Potion"}, slotLabels(top, 2), "the potion keeps its slot")
	require.Equal(t, potion, top[buttons.CellContext2].Id, "same content, same id")
}

// P27: once per fight, a higher-ranked candidate left out takes contextual 2.
// Casting brings Cancel in over the potion; when the cast ends the potion
// returns; a second cast in the same fight does not swap again.
func TestCombat_OneSwapAFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	foeHeldBy(t, 100, state.ActorRef{UserId: 2})
	carry(t, user, healingPotion(t, "Small Red Potion"))
	require.Equal(t, []string{"Taunt", "Potion"}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2))
	castSpell(t, user)
	require.Equal(t, []string{"Taunt", "Cancel"}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2),
		"Cancel outranks the potion and takes contextual 2")
	f, _ := buttons.FightOf(user.UserId)
	require.True(t, f.Swapped)
	stopCasting(user)
	require.Equal(t, []string{"Taunt", "Potion"}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2),
		"the cast ended: the potion comes back")
	castSpell(t, user)
	require.Equal(t, []string{"Taunt", "Potion"}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2),
		"the swap is spent for this fight")
}

// K9, R12, S20: Assist shows only with party auto-attack off, while a member
// here fights a foe the player is not fighting; its line names the member,
// and assist resolves that name back to them.
func TestCombat_AssistOnlyWithAutoAttackOff(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	bob := users.GetByUserId(2)
	p := parties.New(user.UserId)
	require.NotNil(t, p)
	require.True(t, p.InvitePlayer(bob.UserId))
	require.True(t, p.AcceptInvite(bob.UserId))
	addSkeleton(t, room, 101)
	fight(t, user)
	engageMob(t, bob, 101)
	require.Equal(t, []string{"", ""}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2),
		"auto-attack on (the default): no Assist")
	user.Character.SetSetting("autoattack", "off")
	t.Cleanup(func() { user.Character.SetSetting("autoattack", "") })
	top := topByCell(t, user, room, uprightDeck, combatCellNames...)
	require.Equal(t, []string{"Assist", ""}, slotLabels(top, 2))
	require.Equal(t, "Assist Bobrick", top[buttons.CellContext1].Aria)
	res := buttons.Press(interactCtx(user, room), top[buttons.CellContext1].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "assist Bobrick", res.Line)
	engageMob(t, bob, 100)
	require.Equal(t, []string{"", ""}, slotLabels(topByCell(t, user, room, uprightDeck, combatCellNames...), 2),
		"Bobrick fights the player's own foe: nothing to assist")
}

// K10, S23: the potion slot offers the first healing potion in quaff's own
// order (the bandolier, then the backpack) and quaffs that one item; once it
// is gone the press is stale and the slot offers the next potion.
func TestCombat_ThePotionSlotQuaffsTheItemItShows(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	carry(t, user, healingPotion(t, "Small Red Potion"))
	belt := healingPotion(t, "Healing Salve")
	orig := user.Character.PotionItems
	user.Character.PotionItems = []items.Item{belt}
	t.Cleanup(func() { user.Character.PotionItems = orig })
	top := topByCell(t, user, room, uprightDeck, combatCellNames...)
	slot := top[buttons.CellContext1]
	require.Equal(t, "Potion", slot.Label)
	require.Equal(t, "Quaff Healing Salve", slot.Aria, "the bandolier first")
	res := buttons.Press(interactCtx(user, room), slot.Id, false)
	require.True(t, res.OK)
	require.Equal(t, "quaff "+belt.ShorthandId(), res.Line)
	user.Character.PotionItems = nil
	require.False(t, buttons.Press(interactCtx(user, room), slot.Id, false).OK, "that potion is gone: stale")
	next := topByCell(t, user, room, uprightDeck, combatCellNames...)[buttons.CellContext1]
	require.Equal(t, "Quaff Small Red Potion", next.Aria)
	require.NotEqual(t, slot.Id, next.Id, "new content, new id")
}

// K11: out of a fight, Cancel takes the other-exits cell while acting only
// when the room has no other exit, so nothing is hidden; the cell holds one
// button either way. In a fight the contextual Cancel stands in.
func TestCombat_CancelTakesTheOtherExitsCellOnlyWithNoOtherExit(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	idx, ok := buttons.CellIndex(uprightDeck, buttons.CellActing)
	require.True(t, ok)
	other, _ := buttons.CellIndex(uprightDeck, buttons.CellOtherExits)
	require.Equal(t, other, idx, "premise: one place")
	at := func() []buttons.Button {
		out := []buttons.Button{}
		for _, b := range buttons.BuildTop(interactCtx(user, room)).Top {
			if b.Cell == idx {
				out = append(out, b)
			}
		}
		return out
	}
	got := at()
	require.Len(t, got, 1)
	require.Equal(t, "Other exits", got[0].Label, "not acting")
	castSpell(t, user)
	got = at()
	require.Len(t, got, 1, "one button in the cell")
	require.Equal(t, "Cancel", got[0].Label, "only north leads out, and the T shows it")
	res := buttons.Press(interactCtx(user, room), got[0].Id, false)
	require.True(t, res.OK)
	require.Equal(t, "cancel", res.Line)
	room.Exits["portal"] = exit.RoomExit{RoomId: 2}
	got = at()
	require.Len(t, got, 1)
	require.Equal(t, "Other exits", got[0].Label, "an other exit keeps its cell")
	require.False(t, got[0].Dim)
	delete(room.Exits, "portal")
	fight(t, user)
	f, _ := func() (buttons.Fight, bool) { buttons.BuildTop(interactCtx(user, room)); return buttons.FightOf(user.UserId) }()
	require.Equal(t, "cancel", f.Context[0], "in a fight the contextual Cancel ranks first")
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/usercommands/ -run 'TestCombat_' -count=1`
Expected: Task 6's tests pass; the new ones FAIL: `TestCombat_ContextualSlotsFillInRankOrder` with `expected: []string{"Cancel", "Taunt", "Potion"} actual: []string{"", "", ""}`, and `TestCombat_CancelTakesTheOtherExitsCellOnlyWithNoOtherExit` at `expected: "Cancel" actual: "Other exits"`.

- [ ] **Step 3: `assistMemberNamed` (`internal/usercommands/assist.go`)**

Replace the named branch (46-58, from `} else {` and `// Assist a named party member` through the loop's closing brace) with:

```go
	} else {
		assistTarget = assistMemberNamed(partyInfo, user.UserId, rest)
	}
```

and add after `Assist`:

```go
// assistMemberNamed is the party member "assist <name>" assists: the first
// member but the player, in party order, whose name starts with name
// (matchesName); nil when none does. The touch deck's Assist slot reads it
// too, so its line runs what the button shows (plan 3c K9).
func assistMemberNamed(partyInfo *parties.Party, userId int, name string) *users.UserRecord {
	for _, memberId := range partyInfo.UserIds {
		if memberId == userId {
			continue
		}
		if member := users.GetByUserId(memberId); member != nil && matchesName(member.Character.Name, name) {
			return member
		}
	}
	return nil
}
```

Behaviour is unchanged; `go test ./internal/usercommands/ -run 'Assist' -count=1` stays `ok`.

- [ ] **Step 4: Implement `touch_combat_context.go`**

Create `internal/usercommands/touch_combat_context.go`:

```go
package usercommands

import (
	"slices"
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// The touch deck's contextual slots in a fight (#779, touch arc spec 3
// section 9.1, D9, P27; plan 3c K9 to K11): two slots upright, three
// sideways, filled for the moment from a ranked list. A slot keeps its
// content while it still applies, so a button never moves under a thumb;
// once per fight a higher-ranked candidate left out takes contextual 2. The
// slots live in the fight record (buttons.Fight.Context and Swapped) and one
// build reads them once (Context.Memo, K20). Out of a fight Cancel comes
// forward in the other-exits cell (CellActing) when that cell has nothing
// else to offer (K11).

// init registers the contextual cells and the acting cell.
func init() {
	for slot := range contextCells {
		buttons.Register(contextProvider{slot: slot})
	}
	buttons.Register(actingProvider{})
}

// contextCells are the contextual cells in slot order (K1).
var contextCells = [...]string{buttons.CellContext1, buttons.CellContext2, buttons.CellContext3}

// kindContextual is the contextual cells' shortcut kind; kindCancel the
// acting cell's (buttons.ShortcutKinds).
const (
	kindContextual = `contextual`
	kindCancel     = `cancel`
)

// combatContextMemo is the build memo key of the contextual plan (K20).
const combatContextMemo = `combat-context`

// contextual is one candidate for a contextual slot: its content key (the
// Face Key and the fight record's entry), what it shows, and its line,
// checked at the press.
type contextual struct {
	key, label, aria string
	dim              bool
	line             func(ctx *buttons.Context) (string, bool)
}

// contextCandidates are the candidates that apply now, highest rank first
// (K9): Cancel while acting, Taunt, Assist, a healing potion. Dropped
// conditions arrive at the top in plan 3g (P24).
func contextCandidates(ctx *buttons.Context) []contextual {
	out := make([]contextual, 0, 4)
	for _, c := range [...]func(*buttons.Context) (contextual, bool){cancelCandidate, tauntCandidate, assistCandidate, potionCandidate} {
		if cand, ok := c(ctx); ok {
			out = append(out, cand)
		}
	}
	return out
}

// contextSlots is how many contextual slots ctx's grid places.
func contextSlots(ctx *buttons.Context) int {
	n := 0
	for _, c := range contextCells {
		if _, ok := buttons.CellIndex(ctx.Deck, c); ok {
			n++
		}
	}
	return n
}

// contextPlan is what each contextual slot shows this build, in slot order;
// the zero contextual is an empty slot.
func contextPlan(ctx *buttons.Context) []contextual {
	return ctx.Memo(combatContextMemo, func() any { return planContext(ctx) }).([]contextual)
}

// planContext fills the slots (K9, P27) and records them in the fight
// record: each slot keeps its content while it still applies; each
// candidate not shown takes the lowest empty slot in rank order; then, once
// per fight, the highest-ranked candidate still left out takes contextual 2
// when it outranks what is there. Out of a fight it is nil.
func planContext(ctx *buttons.Context) []contextual {
	u := ctx.User
	n := contextSlots(ctx)
	if n == 0 || u == nil || u.Character == nil || !u.Character.IsInCombat() {
		return nil
	}
	cands := contextCandidates(ctx)
	rank := func(key string) int {
		return slices.IndexFunc(cands, func(c contextual) bool { return c.key == key })
	}
	f, _ := buttons.FightOf(u.UserId)
	shown := make([]contextual, n)
	used := make([]bool, len(cands))
	for i := 0; i < n && i < len(f.Context); i++ {
		if r := rank(f.Context[i]); f.Context[i] != `` && r >= 0 {
			shown[i], used[r] = cands[r], true
		}
	}
	for r, c := range cands {
		if used[r] {
			continue
		}
		if i := slices.IndexFunc(shown, func(s contextual) bool { return s.key == `` }); i >= 0 {
			shown[i], used[r] = c, true
		}
	}
	if !f.Swapped && n >= 2 {
		if r := slices.Index(used, false); r >= 0 && r < rank(shown[1].key) {
			shown[1], f.Swapped = cands[r], true
		}
	}
	f.Context = make([]string, n)
	for i, s := range shown {
		f.Context[i] = s.key
	}
	buttons.SetFight(u.UserId, f)
	return shown
}

// contextProvider fills one contextual cell with the plan's content for its
// slot; the cell is empty when the slot is.
type contextProvider struct{ slot int }

// Slot is the contextual cell of this slot.
func (p contextProvider) Slot() string { return contextCells[p.slot] }

// Kind is the contextual shortcut kind.
func (contextProvider) Kind() string { return kindContextual }

// content is the slot's candidate, ok false for an empty slot.
func (p contextProvider) content(ctx *buttons.Context) (contextual, bool) {
	plan := contextPlan(ctx)
	if p.slot >= len(plan) || plan[p.slot].key == `` {
		return contextual{}, false
	}
	return plan[p.slot], true
}

// Face shows the slot's content, keyed by it, so new content gets a new id.
func (p contextProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	c, ok := p.content(ctx)
	if !ok {
		return buttons.Face{}, false
	}
	return buttons.Face{Label: c.label, Aria: c.aria, Key: c.key, Dim: c.dim}, true
}

// Line is the content's line, checked at the press.
func (p contextProvider) Line(ctx *buttons.Context, _ bool) (string, bool) {
	c, ok := p.content(ctx)
	if !ok {
		return ``, false
	}
	return c.line(ctx)
}

// Level opens nothing.
func (contextProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}

// cancelCandidate is Cancel while the player is acting (K9; in a fight that
// is nearly always a cast, since craft, salvage and disenchant cannot start
// in one).
func cancelCandidate(ctx *buttons.Context) (contextual, bool) {
	if !ctx.User.Character.IsActing() {
		return contextual{}, false
	}
	return contextual{key: `cancel`, label: `Cancel`, aria: `Stop what you are doing`, line: cancelLine}, true
}

// cancelLine cancels while the player is still acting.
func cancelLine(ctx *buttons.Context) (string, bool) {
	return `cancel`, ctx.User.Character.IsActing()
}

// tauntCandidate is Taunt while someone else holds the player's foe (K9,
// S10): see tauntApplies. It dims while the special-move timer runs, as the
// moves do (K7).
func tauntCandidate(ctx *buttons.Context) (contextual, bool) {
	if !tauntApplies(ctx) {
		return contextual{}, false
	}
	return contextual{key: `taunt`, label: `Taunt`, aria: `Taunt your foe`,
		dim: !actions.SpecialMoveReady(ctx.User.Character), line: tauntLine}, true
}

// tauntApplies reports whether a taunt would pull the foe's aim: the
// player can taunt at all (actions.MoveAvailable's taunt check, the one
// statement of the silence gate ExecuteTaunt and CommandIsReady apply,
// combat_taunt.go:145), and the player's combat target is a creature in
// this room, in a fight aimed at someone other than the player (the pull
// rule, combat_taunt.go:341-357).
func tauntApplies(ctx *buttons.Context) bool {
	if !actions.MoveAvailable(actions.NewUserActorInRoom(ctx.User, ctx.Room), `taunt`) {
		return false
	}
	c := ctx.User.Character
	id := c.CurrentCombatTarget().MobInstanceId
	if id <= 0 {
		return false
	}
	foe := mobs.GetInstance(id)
	if foe == nil || foe.Character.RoomId != ctx.Room.RoomId {
		return false
	}
	held := foe.Character.CurrentCombatTarget()
	return !held.IsZero() && held.UserId != ctx.User.UserId
}

// tauntLine taunts bare (in a fight a bare taunt keeps the target, S6) while
// the pull still applies.
func tauntLine(ctx *buttons.Context) (string, bool) { return `taunt`, tauntApplies(ctx) }

// assistCandidate is Assist (K9, R12): see assistMember. Its key names the
// member, and its line names them as assist resolves a name.
func assistCandidate(ctx *buttons.Context) (contextual, bool) {
	m := assistMember(ctx)
	if m == nil {
		return contextual{}, false
	}
	memberId := m.UserId
	return contextual{key: `assist:@` + strconv.Itoa(memberId), label: `Assist`, aria: `Assist ` + m.Character.Name,
		line: func(ctx *buttons.Context) (string, bool) {
			now := assistMember(ctx)
			if now == nil || now.UserId != memberId {
				return ``, false
			}
			return `assist ` + now.Character.Name, true
		}}, true
}

// assistMember is the party member the Assist slot offers: the player is in
// a party with auto-attack off (the character setting party autoattack
// writes, S20), and a member in this room is in an engaged fight with a foe
// the player is not fighting; the first such member in party order whose
// name assist resolves back to them (assistMemberNamed). nil when none.
func assistMember(ctx *buttons.Context) *users.UserRecord {
	u := ctx.User
	p := parties.Get(u.UserId)
	if p == nil || u.Character.GetSetting(`autoattack`) != `off` {
		return nil
	}
	mine := u.Character.CurrentCombatTarget()
	for _, id := range p.UserIds {
		if id == u.UserId {
			continue
		}
		m := users.GetByUserId(id)
		if m == nil || m.Character.RoomId != u.Character.RoomId || !m.Character.IsInCombat() {
			continue
		}
		theirs := m.Character.EngagedTarget()
		if theirs.IsZero() || theirs == mine {
			continue
		}
		if named := assistMemberNamed(p, u.UserId, m.Character.Name); named == nil || named.UserId != m.UserId {
			continue
		}
		return m
	}
	return nil
}

// potionCandidate is the first healing potion the player carries (K10,
// actions.FirstHealingPotion: actions.IsHealingPotion in quaff's own search
// order, the bandolier and then the backpack, drink.go:221-233), so the line
// quaffs the item the button names: "quaff !<ItemId>:<uuid>" names that one
// item (S23). Its key names the item, so the slot's id changes with the
// potion.
func potionCandidate(ctx *buttons.Context) (contextual, bool) {
	it, ok := actions.FirstHealingPotion(ctx.User.Character)
	if !ok {
		return contextual{}, false
	}
	ref := it.ShorthandId()
	holds := carriedAnywhere(ref)
	return contextual{key: `potion:` + it.UUID.String(), label: `Potion`,
		aria: `Quaff ` + it.DisplayNameFor(ctx.User.UserId),
		line: func(ctx *buttons.Context) (string, bool) {
			if !holds(ctx) {
				return ``, false
			}
			return `quaff ` + ref, true
		}}, true
}

// carriedAnywhere is the press-time check (B31) for an item quaff or throw
// finds in either pool the player carries one in: the backpack or the potion
// bandolier (drink.go:221-233, throw.go findThrowItem). carries checks the
// backpack only, where give, plant and sell look.
func carriedAnywhere(ref string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		c := ctx.User.Character
		for _, pool := range [...][]items.Item{c.Items, c.PotionItems} {
			for i := range pool {
				if pool[i].ShorthandId() == ref {
					return true
				}
			}
		}
		return false
	}
}

// actingProvider fills CellActing out of a fight (K11): Cancel while the
// player is acting, only when the room has no other exit for them, so the
// other-exits cell gives up nothing. Otherwise Cancel stays in Attack's long
// level.
type actingProvider struct{}

// Slot is the acting cell.
func (actingProvider) Slot() string { return buttons.CellActing }

// Kind is the cancel shortcut kind.
func (actingProvider) Kind() string { return kindCancel }

// Face is Cancel while acting with no other exit; it reads the exits only
// while acting, so a free round costs one field read (guard 9).
func (actingProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if !ctx.User.Character.IsActing() || buttons.HasOtherExits(ctx) {
		return buttons.Face{}, false
	}
	return buttons.Face{Label: `Cancel`, Aria: `Stop what you are doing`, Key: `cancel`}, true
}

// Line cancels while the player is still acting.
func (actingProvider) Line(ctx *buttons.Context, _ bool) (string, bool) { return cancelLine(ctx) }

// Level opens nothing.
func (actingProvider) Level(*buttons.Context, buttons.Descriptor) (buttons.LevelFace, bool) {
	return buttons.LevelFace{}, false
}
```

(Check first: `items.Item.UUID` has `String()` (`items.go:591` calls it); `Item.DisplayNameFor` has a pointer receiver, and `it` is a local variable, so addressable. `ctx.User.Character` is the `*characters.Character` `FirstHealingPotion` takes. If Task 4's `IsHealingPotion` reads the spec through `items.GetItemSpec(it.ItemId)` rather than `it.GetSpec()`, `healingPotion`'s premise line fails first: then seed the spec with `items.SeedItemsForTest`, keeping `seedAllRegistries`' four specs in the map.)

- [ ] **Step 5: Run them to see them pass**

Run: `go test ./internal/usercommands/ ./internal/buttons/ -count=1`
Expected: `ok` twice; `assist`'s tests hold `assistMemberNamed`.

- [ ] **Step 6: Sabotage**

(a) In `planContext` delete the first loop (the one over `f.Context`). Run step 5: `TestCombat_ASlotKeepsItsContent` FAILS (the potion moves up to contextual 1). Restore.
(b) In `planContext` change `if !f.Swapped && n >= 2 {` to `if n >= 2 {`. Run step 5: `TestCombat_OneSwapAFight` FAILS (`the swap is spent for this fight`: the second cast swaps again). Restore.
(c) In `assistMember` delete `|| u.Character.GetSetting(`autoattack`) != `off``. Run step 5: `TestCombat_AssistOnlyWithAutoAttackOff` FAILS (`auto-attack on (the default): no Assist`). Restore.
(d) In `actingProvider.Face` delete `|| buttons.HasOtherExits(ctx)`. Run step 5: `TestCombat_CancelTakesTheOtherExitsCellOnlyWithNoOtherExit` FAILS (`an other exit keeps its cell`: Cancel takes it). Restore.
(e) In `tauntApplies` change `` `taunt` `` in the `MoveAvailable` call to `` `rally` `` (a verb with no availability check, so always false). Run step 5: `TestCombat_ContextualSlotsFillInRankOrder` FAILS (no Taunt). Restore.
(f) In `potionCandidate` change `actions.FirstHealingPotion(ctx.User.Character)` to `actions.FirstHealingPotion(&characters.Character{Items: ctx.User.Character.Items})` (the backpack only; add the `characters` import for the run). Run step 5: `TestCombat_ThePotionSlotQuaffsTheItemItShows` FAILS (`the bandolier first`). Restore, drop the import, re-run: `ok`.

- [ ] **Step 7: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test ./internal/usercommands/ ./internal/buttons/ ./modules/gmcp/ . ./internal/guards/ -count=1` (`ok` five times; `internal/buttons` is unchanged here and runs as a check).

```bash
git add internal/usercommands/touch_combat_context.go internal/usercommands/touch_combat_test.go internal/usercommands/assist.go
git commit -F - <<'EOF'
feat(touch): contextual slots in a fight and Cancel while acting (#779 plan 3c)

Two slots upright and three sideways fill from a ranked list: Cancel
while casting, Taunt while someone else holds your foe, Assist when
party auto-attack is off and a member here fights another foe, and the
first healing potion in quaff's order. A slot keeps its content while
it applies; once a fight a higher candidate left out takes contextual 2.
Out of a fight Cancel takes the other-exits cell while acting when the
room has no other exit, read through buttons.HasOtherExits, the
other-exits button's own reading. Taunt's silence gate is
actions.MoveAvailable's, the potion is actions.FirstHealingPotion's, and
assist's name lookup is shared with the Assist slot so the line runs
what the button shows.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 8: The Attack role: tap, pick and the moves level (K13, K15); the special attacks out of a fight (K29, K30)

**Files:**
- Create: `internal/usercommands/touch_attack.go`
- Create: `internal/usercommands/touch_attack_test.go`
- Modify (Steps 7 to 11): `internal/usercommands/touch_combat.go` (the move cells out of a fight, for `Top.Side`), `internal/usercommands/touch_attack.go` (`attackScanOf`)

Existing code it reuses, never copies (UNIFY): the Interact scan, `newInteractScan`, `(*interactScan).things`, `label`, `pick`, `pickLevel`, `cellKey`, `lineFor`, `mobOf` (`touch_interact.go:115-224`), `carriedItem` (`touch_interact_locks.go:149`); `carriedAnywhere`, `combatTargetRef` (Tasks 7 and 6); `mobs.CheckPlayerHarm` (`harm_authorization.go:41`); `actions.HostileTo` (Task 3); `actions.PlayerMoves`, `PlayerMoveFor`, `MoveAvailable`, `CarriedThrowables` (Task 2); `actions.FigureRef` and `actions.VisibleThing.Shape` (`visible_labels.go:83, 75`). Test helpers: `shopkeeper` (`touch_interact_test.go:392`), `addSkeleton`, `fight`, `setLamp`, `carry`, and Task 6 and 7's `armedFighter`, `holdLoadedBow`, `throwableFlask`, `moveOrder`, `forgetDeck`, `castSpell`, `testMoveOrder`.

Who Attack lists (reconciliation RC1, plan 3a-2's B40 as Consider applies it, `touch_interact.go:315-335`): a figure made out only as a shape (`VisibleThing.Shape()`) is listed whatever it is, player, companion or a creature players may not attack, under its "Figure #N" label in VisibleLabels' one numbering, its line `attack <ref>` as typing would send it (`@N` for a player, which the game then allows or refuses as typed); a figure seen at full sight is listed only when it is a creature `mobs.CheckPlayerHarm` allows, hostile ones first, never a player. The same rule fills a move's target pick out of a fight and the in-fight target pick (`target <ref>`). The tap's automatic target is only ever exactly one creature seen at full sight that `actions.HostileTo` (never a shape, never a player).

- [ ] **Step 1: Write the failing tests**

Create `internal/usercommands/touch_attack_test.go`:

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// attackLevel is Attack's level on ctx: the tap's (long false) or the long
// press's, at path.
func attackLevel(t *testing.T, ctx *buttons.Context, long bool, path ...string) []buttons.Item {
	t.Helper()
	lf, ok := attackProvider{}.Level(ctx, buttons.Descriptor{Slot: buttons.RoleAttack, Long: long, Path: path})
	require.True(t, ok, "the level at %v builds", path)
	return lf.Items
}

// attackKeys are a level's item keys in its order.
func attackKeys(t *testing.T, ctx *buttons.Context, long bool, path ...string) []string {
	t.Helper()
	keys := []string{}
	for _, it := range attackLevel(t, ctx, long, path...) {
		keys = append(keys, it.Key)
	}
	return keys
}

// byKey and byRef index a level's items by key and by bound ref.
func byKey(items []buttons.Item) map[string]buttons.Item {
	out := map[string]buttons.Item{}
	for _, it := range items {
		out[it.Key] = it
	}
	return out
}

func byRef(items []buttons.Item) map[string]buttons.Item {
	out := map[string]buttons.Item{}
	for _, it := range items {
		out[it.Ref] = it
	}
	return out
}

// makeHostile sets mob id to attack players on sight, as the Skeleton does.
func makeHostile(t *testing.T, id int, on bool) {
	t.Helper()
	m := mobs.GetInstance(id)
	require.NotNil(t, m)
	orig := m.AutoAggro
	m.AutoAggro = on
	t.Cleanup(func() { m.AutoAggro = orig })
}

// K13, D20: with exactly one creature here hostile to the player, a tap
// attacks it. The long press always opens the moves.
func TestAttack_OneHostileCreatureIsAttackedOnATap(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	require.True(t, actions.HostileTo(mobs.GetInstance(100), user), "premise: the Skeleton attacks on sight")
	face, ok := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, ok)
	require.Equal(t, "Attack", face.Label)
	require.False(t, face.Opens, "one hostile: the tap acts")
	require.True(t, face.Long)
	require.True(t, face.LongOpens)
	require.False(t, face.Dim)
	line, ok := attackProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "attack #100", line)
}

// K13: two hostile creatures open the pick, each named as look names it.
func TestAttack_TwoHostilesOpenThePick(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	addSkeleton(t, room, 101)
	makeHostile(t, 101, true)
	face, _ := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens)
	_, pressable := attackProvider{}.Line(interactCtx(user, room), false)
	require.False(t, pressable, "the tap opens, it runs nothing")
	pick := byKey(attackLevel(t, interactCtx(user, room), false))
	require.Equal(t, "attack #101", pick["#101"].Line)
	require.Equal(t, "Skeleton #2", pick["#101"].Label)
	require.Equal(t, "Attack Skeleton #2", pick["#101"].Aria)
	require.Equal(t, messaging.SightShapes, pick["#101"].Need, "attack's id form reaches a shape")
}

// K15, D20: a creature that is not hostile (a shopkeeper) is in the pick,
// after the hostile ones, and never the tap's target.
func TestAttack_AShopkeeperIsPickedButNeverTapped(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	shopkeeper(t, room, 102, "Ana")
	line, ok := attackProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "attack #100", line, "the tap still attacks the one hostile creature")
	require.Equal(t, []string{"#100", "#102"}, attackKeys(t, interactCtx(user, room), false))
}

// K15: hostile creatures lead the pick whatever the room's order.
func TestAttack_HostileCreaturesLeadThePick(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	makeHostile(t, 100, false)
	addSkeleton(t, room, 101)
	makeHostile(t, 101, true)
	require.Equal(t, []string{"#101", "#100"}, attackKeys(t, interactCtx(user, room), false))
	line, _ := attackProvider{}.Line(interactCtx(user, room), false)
	require.Equal(t, "attack #101", line)
}

// K15, S14, R1: at full sight a companion and a creature players may not
// attack are never listed; nor is a player (PvP stays typed). (Below full
// sight every figure is listed: TestAttack_AShapeIsListedByItsShapeLabel.)
func TestAttack_NeverListsACompanionAnImmuneCreatureOrAPlayer(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	skel := mobs.GetInstance(100)
	skel.Character.Charm(2, 10, "")
	t.Cleanup(func() { skel.Character.Charmed = nil })
	addSkeleton(t, room, 101)
	mobs.GetInstance(101).PlayerAttackImmune = true
	shopkeeper(t, room, 102, "Ana")
	require.Equal(t, []string{"#102"}, attackKeys(t, interactCtx(user, room), false))
}

// K13: dim when nothing here can be attacked; the tap still presses and is
// refused as typed (P6).
func TestAttack_DimWithNothingToAttack(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	skel := mobs.GetInstance(100)
	skel.Character.Charm(2, 10, "")
	t.Cleanup(func() { skel.Character.Charmed = nil })
	face, _ := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Dim, "Bobrick is here, and a player never counts")
	require.False(t, face.Opens)
	line, ok := attackProvider{}.Line(interactCtx(user, room), false)
	require.True(t, ok)
	require.Equal(t, "attack", line)
}

// K13: the long level lists the moves this character can do in
// Touch.CombatMoveOrder's order, then the moves the order leaves out; Break
// off only in a fight, Cancel only while acting; the moves dim while the
// timer runs.
func TestAttack_TheLongLevelListsTheMovesThenBreakOffAndCancel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, "grapple", "kick", "bash", "trip")
	require.Equal(t, []string{"grapple", "kick", "bash", "trip"}, attackKeys(t, interactCtx(user, room), true))
	fight(t, user)
	require.Equal(t, []string{"grapple", "kick", "bash", "trip", "break"}, attackKeys(t, interactCtx(user, room), true))
	brk := byKey(attackLevel(t, interactCtx(user, room), true))["break"]
	require.Equal(t, "Break off", brk.Label)
	require.Equal(t, "break", brk.Line)
	castSpell(t, user)
	require.Equal(t, []string{"grapple", "kick", "bash", "trip", "break", "cancel"}, attackKeys(t, interactCtx(user, room), true))
	orig := user.Character.Cooldowns
	user.Character.Cooldowns = characters.Cooldowns{actions.SpecialMoveCooldownTag: 2}
	t.Cleanup(func() { user.Character.Cooldowns = orig })
	lvl := byKey(attackLevel(t, interactCtx(user, room), true))
	require.True(t, lvl["kick"].Dim)
	require.False(t, lvl["break"].Dim)
	require.False(t, lvl["cancel"].Dim)

	moveOrder(t, "kick")
	keys := attackKeys(t, interactCtx(user, room), true)
	require.Equal(t, "kick", keys[0])
	require.ElementsMatch(t, []string{"kick", "bash", "trip", "grapple", "break", "cancel"}, keys,
		"a move the order leaves out still lists")
}

// K13, S6: out of a fight an aimed move opens a pick of what it may be aimed
// at; in a fight it runs bare and keeps the target.
func TestAttack_AMoveOutOfAFightPicksItsTarget(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, testMoveOrder...)
	bash := byKey(attackLevel(t, interactCtx(user, room), true))["bash"]
	require.True(t, bash.Opens)
	require.Equal(t, "bash", bash.Sub)
	pick := byKey(attackLevel(t, interactCtx(user, room), true, "bash"))
	require.Equal(t, "bash #100", pick["#100"].Line)
	fight(t, user)
	bash = byKey(attackLevel(t, interactCtx(user, room), true))["bash"]
	require.False(t, bash.Opens)
	require.Equal(t, "bash", bash.Line)
}

// K8, S7: in a fight fire names the combat target and is bound to it at full
// sight.
func TestAttack_FireInAFightNamesTheTarget(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	holdLoadedBow(t, user)
	moveOrder(t, testMoveOrder...)
	fight(t, user)
	fire := byKey(attackLevel(t, interactCtx(user, room), true))["fire"]
	require.Equal(t, "fire #100", fire.Line)
	require.Equal(t, "#100", fire.Ref)
	require.Equal(t, messaging.SightFull, fire.Need)
}

// K8, S8: throw opens a pick of the throwables carried, each line naming its
// item and bound to it while carried.
func TestAttack_ThrowPicksAThrowable(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	moveOrder(t, testMoveOrder...)
	flask := throwableFlask(t, user)
	ctx := interactCtx(user, room)
	throw := byKey(attackLevel(t, ctx, true))["throw"]
	require.True(t, throw.Opens)
	require.Equal(t, "throw", throw.Sub)
	it := byKey(attackLevel(t, ctx, true, "throw"))[flask.ShorthandId()]
	require.Equal(t, "throw "+flask.ShorthandId(), it.Line)
	require.NotNil(t, it.Holds)
	require.True(t, it.Holds(ctx))
	user.Character.RemoveItem(flask)
	require.False(t, it.Holds(ctx.Fresh()), "no longer carried: stale")
}

// K13, P26: in a fight with one foe the tap opens the moves; with several it
// opens the pick, which switches targets.
func TestAttack_InAFightOneFoeOpensTheMovesAndSeveralThePick(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	fight(t, user)
	face, _ := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens)
	require.Contains(t, attackKeys(t, interactCtx(user, room), false), "break", "one foe: the moves")
	addSkeleton(t, room, 101)
	makeHostile(t, 101, true)
	pick := byKey(attackLevel(t, interactCtx(user, room), false))
	require.Equal(t, "target #101", pick["#101"].Line)
	require.Equal(t, "target #100", pick["#100"].Line)
}

// Plan 3c K15 and plan 3a-2 B40: below full sight every figure is listed
// by its shape label, in VisibleLabels' one numbering, a player too (Bobrick
// is Figure #1, the Skeleton Figure #2, Ana Figure #3), each line the ref
// typing would send and bound at shapes; Task 10's
// TestTouchGuard_AttackAtShapesDoesNotTellAPlayerFromACreature holds the
// same labels against Consider's. A shape is never the tap's target, though
// the Skeleton is hostile: the tap opens the pick.
func TestAttack_AShapeIsListedByItsShapeLabel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	shopkeeper(t, room, 102, "Ana")
	setLamp(t, user, room, 30, messaging.SightShapes)
	pick := byRef(attackLevel(t, interactCtx(user, room), false))
	require.Len(t, pick, 3)
	require.Equal(t, "Figure #1", pick["@2"].Label, "a player is listed at shapes, as Consider lists one (B40)")
	require.Equal(t, "attack @2", pick["@2"].Line)
	require.Equal(t, "Figure #2", pick["#100"].Label)
	require.Equal(t, "attack #100", pick["#100"].Line)
	require.Equal(t, "Figure #3", pick["#102"].Label)
	for ref, it := range pick {
		require.Equal(t, messaging.SightShapes, it.Need, ref)
		require.Equal(t, "Attack "+it.Label, it.Aria, "%s: the aria names no one", ref)
	}
	face, _ := attackProvider{}.Face(interactCtx(user, room))
	require.True(t, face.Opens, "a shape is never the tap's target")
	_, acts := attackProvider{}.Line(interactCtx(user, room), false)
	require.False(t, acts)
}

// D30, T13: a screen reader has no long press, so Attack has no corner
// mark, its tap opens, and its tap level ends with the "Special attacks"
// item (O7; path step moves), which opens the long level. Task 10's screen
// reader scene walks the same path.
func TestAttack_AScreenReaderReachesTheMovesByTap(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, testMoveOrder...)
	ctx := interactCtx(user, room)
	ctx.ScreenReader = true
	face, _ := attackProvider{}.Face(ctx)
	require.False(t, face.Long)
	require.False(t, face.LongOpens)
	require.True(t, face.Opens)
	_, acts := attackProvider{}.Line(ctx, false)
	require.False(t, acts, "the tap opens, even with one hostile creature")
	keys := attackKeys(t, ctx, false)
	require.Equal(t, []string{"#100", "moves"}, keys)
	moves := byKey(attackLevel(t, ctx, false))["moves"]
	require.Equal(t, "Special attacks", moves.Label, "the player's words (O7)")
	require.Equal(t, "Special attacks", moves.Aria)
	require.True(t, moves.Opens)
	require.Contains(t, attackKeys(t, ctx, false, "moves"), "kick")
	require.Equal(t, "bash #100", byKey(attackLevel(t, ctx, false, "moves", "bash"))["#100"].Line)
}
```

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/usercommands/ -run 'TestAttack_' -count=1`
Expected: FAIL to compile: `undefined: attackProvider`.

- [ ] **Step 3: Implement `touch_attack.go`**

Create `internal/usercommands/touch_attack.go`:

```go
package usercommands

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/state"
)

// The touch deck's Attack button (#779, touch arc spec 3 section 7.2; plan
// 3c K13, K15). Out of a fight a tap
// attacks the one creature seen at full sight that is hostile to the
// player (actions.HostileTo), else opens the pick. The pick lists, as
// Consider does (plan 3a-2 B40), every figure made out only as a shape,
// players and companions included, by its "Figure #N" label, and at full
// sight every creature the player may attack (mobs.CheckPlayerHarm),
// hostile ones first, never a player. In a fight a tap opens the moves with
// one foe and the pick, as target switches, with several. The long press
// always opens the moves: each special attack the character can do, then
// Break off in a fight and Cancel while acting. A screen reader has no long
// press (D30), so there the tap opens and its level ends with a "Special
// attacks" item (O7; path step moves). It reads the room through the
// Interact scan (labels, things, pick), so its names and cells are
// Interact's.

// init registers Attack.
func init() { buttons.Register(attackProvider{}) }

// movesStep is the path step of the moves level reached by a tap on a
// screen reader (D30).
const movesStep = `moves`

// attackProvider fills the Attack role.
type attackProvider struct{}

// Slot is the Attack role.
func (attackProvider) Slot() string { return buttons.RoleAttack }

// Kind is empty: Attack is a role.
func (attackProvider) Kind() string { return `` }

// attackScan is one build's view for Attack: the Interact scan and what
// its picks list (K15), the tap's target first when there is one.
type attackScan struct {
	*interactScan
	targets []actions.VisibleThing // every shape, then each creature at full sight CheckPlayerHarm allows; hostile ones lead
	hostile int                    // how many of targets lead it: creatures at full sight hostile to the player
}

// newAttackScan reads ctx once. A figure made out only as a shape is listed
// whatever it is (B40): players and creatures look alike as shapes, so
// leaving out a player, a companion or a creature players may not attack
// would tell the player which figure is which; its line names the ref
// typing would ("@N" for a player) and the game allows or refuses it as
// typed. A shape is never hostile, so never the tap's target. At full sight
// only a creature mobs.CheckPlayerHarm allows is listed, never a player
// (PvP stays typed), and a hostile one (actions.HostileTo) leads the list.
func newAttackScan(ctx *buttons.Context) *attackScan {
	s := &attackScan{interactScan: newInteractScan(ctx)}
	var rest []actions.VisibleThing
	for _, th := range s.seen.Things {
		switch {
		case th.Shape():
			rest = append(rest, th)
		case th.Kind == actions.VisibleCreature:
			m := mobOf(th.Ref)
			if m == nil || mobs.CheckPlayerHarm(m).Blocked() {
				continue
			}
			if actions.HostileTo(m, s.user) {
				s.targets = append(s.targets, th)
				s.hostile++
			} else {
				rest = append(rest, th)
			}
		}
	}
	s.targets = append(s.targets, rest...)
	return s
}

// foes counts the figures here fighting the player or hostile to them (K13,
// P26): the hostile creatures, and any other listed figure in the player's
// Attackers.
func (s *attackScan) foes() int {
	n := s.hostile
	attackers := s.user.Character.Attackers()
	for _, th := range s.targets[s.hostile:] {
		id, player, ok := actions.FigureRef(th.Ref)
		if !ok {
			continue
		}
		ref := state.ActorRef{MobInstanceId: id}
		if player {
			ref = state.ActorRef{UserId: id}
		}
		if slices.Contains(attackers, ref) {
			n++
		}
	}
	return n
}

// hasMoves reports whether the moves level lists something (movesLevel):
// Break off in a fight, Cancel while acting, or a move the character can
// do. It builds no labels, so a round's Face may ask it (guard 9).
func (s *attackScan) hasMoves() bool {
	if s.combat || s.user.Character.IsActing() {
		return true
	}
	actor := actions.NewUserActorInRoom(s.user, s.room)
	for _, m := range actions.PlayerMoves {
		if actions.MoveAvailable(actor, m.Verb) {
			return true
		}
	}
	return false
}

// srTapOpens reports whether a screen reader's tap level (tapLevel) lists
// something: a fight, a figure to pick, or the moves.
func (s *attackScan) srTapOpens() bool {
	return s.combat || len(s.targets) > 0 || s.hasMoves()
}

// Face (K13): out of a fight, dim with nothing to attack (the tap then runs
// a bare attack, refused as typed, P6), a tap that acts with one hostile
// creature, else a tap that opens the pick; in a fight the tap always opens.
// The long press always opens the moves. A screen reader has no long press
// (D30): there the face carries none, and the tap opens whenever its level
// lists something, that level ending with the moves.
func (attackProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.Face{}, false
	}
	s := newAttackScan(ctx)
	if ctx.ScreenReader {
		opens := s.srTapOpens()
		return buttons.Face{Label: `Attack`, Opens: opens, Dim: !opens}, true
	}
	f := buttons.Face{Label: `Attack`, Opens: true, Long: true, LongOpens: true}
	switch {
	case s.combat:
	case len(s.targets) == 0:
		f.Dim, f.Opens = true, false
	case s.hostile == 1:
		f.Opens = false
	}
	return f, true
}

// Line is the tap that acts, read again at the press: the one hostile
// creature, still here and seen clearly, or a bare attack with nothing to
// attack. A tap that opens (in a fight, on a screen reader whenever its
// level lists something) runs nothing; anything else is stale.
func (attackProvider) Line(ctx *buttons.Context, long bool) (string, bool) {
	if long || ctx == nil || ctx.User == nil || ctx.Room == nil {
		return ``, false
	}
	s := newAttackScan(ctx.Fresh())
	switch {
	case s.combat:
		return ``, false
	case ctx.ScreenReader && s.srTapOpens():
		return ``, false
	case len(s.targets) == 0:
		return `attack`, true
	case s.hostile == 1:
		return `attack ` + s.targets[0].Ref, true
	}
	return ``, false
}

// Level builds the tap's level, the long press's (the moves), or below
// them a move's level, at most two levels down (MaxDepth 3).
func (attackProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if ctx == nil || ctx.User == nil || ctx.Room == nil {
		return buttons.LevelFace{}, false
	}
	s := newAttackScan(ctx)
	path := d.Path
	if !d.Long && len(path) > 0 && path[0] == movesStep && ctx.ScreenReader {
		return s.movesOrMove(path[1:])
	}
	if d.Long {
		return s.movesOrMove(path)
	}
	if len(path) == 0 {
		return s.tapLevel()
	}
	if s.combat && s.foes() <= 1 {
		// The tap's level in a fight with one foe is the moves level.
		return s.movesOrMove(path)
	}
	return buttons.LevelFace{}, false
}

// movesOrMove is the moves level (an empty path) or one move's level.
func (s *attackScan) movesOrMove(path []string) (buttons.LevelFace, bool) {
	switch len(path) {
	case 0:
		return s.movesLevel()
	case 1:
		return s.moveLevel(path[0])
	}
	return buttons.LevelFace{}, false
}

// tapLevel is the tap's level: out of a fight the pick (lines attack), in a
// fight with several foes the pick (lines target, S16), with one the moves.
// On a screen reader a pick ends with a "Special attacks" item (O7), which
// opens the moves level, when that level lists something.
func (s *attackScan) tapLevel() (buttons.LevelFace, bool) {
	lf := buttons.LevelFace{}
	switch {
	case !s.combat:
		lf.Items = s.pick(s.targets, messaging.SightShapes, `Attack`, lineFor(`attack`))
	case s.foes() > 1:
		lf.Items = s.pick(s.targets, messaging.SightShapes, `Target`, lineFor(`target`))
	default:
		return s.movesLevel()
	}
	if s.ctx.ScreenReader && s.hasMoves() {
		lf.Items = append(lf.Items, buttons.Item{Key: movesStep, Label: `Special attacks`, Aria: `Special attacks`, Opens: true, Sub: movesStep})
	}
	return lf, len(lf.Items) > 0
}

// orderedMoves is actions.PlayerMoves in Touch.CombatMoveOrder's order, then
// the moves the order leaves out in the table's order (K13).
func orderedMoves() []actions.PlayerMove {
	out := make([]actions.PlayerMove, 0, len(actions.PlayerMoves))
	for _, verb := range configs.GetTouchConfig().CombatMoveOrder {
		if m, ok := actions.PlayerMoveFor(verb); ok && !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	for _, m := range actions.PlayerMoves {
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out
}

// movesLevel is the moves level (K13): each move the character can do
// (actions.MoveAvailable), each dim while the special-move timer runs (K7),
// then Break off in a fight and Cancel while acting. It does not apply when
// it would list nothing.
func (s *attackScan) movesLevel() (buttons.LevelFace, bool) {
	actor := actions.NewUserActorInRoom(s.user, s.room)
	dim := !actions.SpecialMoveReady(s.user.Character)
	lf := buttons.LevelFace{}
	for _, m := range orderedMoves() {
		if actions.MoveAvailable(actor, m.Verb) {
			lf.Items = append(lf.Items, s.moveItem(m, dim))
		}
	}
	if s.combat {
		lf.Items = append(lf.Items, buttons.Item{Key: `break`, Label: `Break off`, Aria: `Break off the fight`, Line: `break`})
	}
	if s.user.Character.IsActing() {
		lf.Items = append(lf.Items, buttons.Item{Key: `cancel`, Label: `Cancel`, Aria: `Stop what you are doing`, Line: `cancel`})
	}
	return lf, len(lf.Items) > 0
}

// moveItem is one move of the moves level (K8): throw opens the pick of
// what can be thrown (S8); a move with no aim runs bare; in a fight a move
// aimed at the foe runs bare, as typed it keeps the target (S6), and fire
// names the target, bound to it at full sight (S7); out of a fight an aimed
// move opens a pick of what it may be aimed at, or runs bare (refused as
// typed) when nothing here can be.
func (s *attackScan) moveItem(m actions.PlayerMove, dim bool) buttons.Item {
	it := buttons.Item{Key: m.Verb, Label: m.Label, Dim: dim, Line: m.Verb}
	switch {
	case m.Aim == actions.MoveAimItem:
		it.Line, it.Opens, it.Sub = ``, true, m.Verb
	case m.Aim == actions.MoveAimNone:
	case s.combat && m.Aim == actions.MoveAimNamed:
		if ref, ok := combatTargetRef(s.user.Character.CurrentCombatTarget()); ok {
			it.Ref, it.Need, it.Line = ref, messaging.SightFull, m.Verb+` `+ref
		}
	case s.combat:
	case len(s.aimTargets(m)) > 0:
		it.Line, it.Opens, it.Sub = ``, true, m.Verb
	}
	return it
}

// aimNeed is the sight a move's target pick needs: full for fire (an aimed
// shot, shoot.go:74), a shape for a melee move (its id form reaches one, as
// attack's does).
func aimNeed(m actions.PlayerMove) messaging.SightDecision {
	if m.Aim == actions.MoveAimNamed {
		return messaging.SightFull
	}
	return messaging.SightShapes
}

// aimTargets are what m may be aimed at, at aimNeed: Attack's pick list
// (K15), so a melee move's pick at shapes lists every figure, a player
// shape too, and fire's (full sight) never a shape.
func (s *attackScan) aimTargets(m actions.PlayerMove) []actions.VisibleThing {
	need := aimNeed(m)
	out := []actions.VisibleThing{}
	for _, th := range s.targets {
		if th.Sight <= need {
			out = append(out, th)
		}
	}
	return out
}

// moveLevel is the level one move opens: the throwables for throw, the
// target pick for an aimed move out of a fight.
func (s *attackScan) moveLevel(verb string) (buttons.LevelFace, bool) {
	m, ok := actions.PlayerMoveFor(verb)
	if !ok || !actions.MoveAvailable(actions.NewUserActorInRoom(s.user, s.room), verb) {
		return buttons.LevelFace{}, false
	}
	switch m.Aim {
	case actions.MoveAimItem:
		lf := buttons.LevelFace{}
		for _, c := range s.throwables() {
			lf.Items = append(lf.Items, buttons.Item{Key: c.ref, Label: c.name, Aria: m.Label + ` ` + c.name,
				Holds: carriedAnywhere(c.ref), Line: verb + ` ` + c.ref})
		}
		return lf, len(lf.Items) > 0
	case actions.MoveAimFoe, actions.MoveAimNamed:
		if s.combat {
			return buttons.LevelFace{}, false
		}
		return s.pickLevel(nil, s.aimTargets(m), aimNeed(m), m.Label, lineFor(verb))
	}
	return buttons.LevelFace{}, false
}

// throwables are what throw can throw, where throw looks: the backpack,
// then the potion bandolier (actions.CarriedThrowables, the one statement
// of the throwable test and its order).
func (s *attackScan) throwables() []carriedItem {
	out := []carriedItem{}
	for _, it := range actions.CarriedThrowables(s.user.Character) {
		out = append(out, carriedItem{ref: it.ShorthandId(), name: it.DisplayNameFor(s.user.UserId)})
	}
	return out
}
```

(Check first: `actions.PlayerMove` is comparable (three plain fields, the skeleton's `PlayerMove{Verb, Label string; Aim MoveAim}`), so `slices.Contains` works; if Task 2 added a slice or func field, compare by `Verb` with `slices.ContainsFunc`. `kindCombatMove` is not read here; Attack is a role.)

- [ ] **Step 4: Run them to see them pass**

Run: `go test ./internal/usercommands/ -run 'TestAttack_|TestCombat_|TestInteract_|TestTouchGuard_|TestButtons_' -count=1`
Expected: `ok`. The existing guard walk (`walkScene`) now walks the real Attack too: its screen reader scene asserts no long press on any button (`touch_interact_guard_test.go:237-239`), which the screen reader face keeps, and guard 7's distinct labels hold on Attack's levels. The home guard tests register `attackProbe` over Attack (`RegisterForTest` replaces it) and are unchanged.

- [ ] **Step 5: Sabotage**

(a) In `newAttackScan` delete `|| mobs.CheckPlayerHarm(m).Blocked()`. Run step 4: `TestAttack_NeverListsACompanionAnImmuneCreatureOrAPlayer` FAILS (`#100` and `#101` listed) and `TestAttack_DimWithNothingToAttack` FAILS. Restore.
(b) In `Line` change `case s.hostile == 1:` to `case len(s.targets) >= 1:`. Run step 4: `TestAttack_TwoHostilesOpenThePick` FAILS (`the tap opens, it runs nothing`). Restore.
(c) In `Face` delete the `if ctx.ScreenReader { ... }` block. Run step 4: `TestAttack_AScreenReaderReachesTheMovesByTap` FAILS, and so does the guard walk's screen reader scene (`D30, no long press for a screen reader`). Restore.
(d) In `moveItem` delete the `case s.combat:` line. Run step 4: `TestAttack_AMoveOutOfAFightPicksItsTarget` FAILS (in a fight bash opens a pick). Restore.
(e) In `newAttackScan` change `case th.Shape():` to `case th.Shape() && th.Kind == actions.VisibleCreature:` (players dropped at shapes, K15 as first written). Run step 4: `TestAttack_AShapeIsListedByItsShapeLabel` FAILS (`Len 3`: two figures). Restore and re-run: `ok`.

- [ ] **Step 6: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test ./internal/usercommands/ ./internal/buttons/ ./modules/gmcp/ . ./internal/guards/ -count=1` (`ok` five times). Guard 9's free-top case still measures a probe in Attack's place (`gmcp.ButtonsCost_test.go:183`); Task 10 swaps in the real Attack.

```bash
git add internal/usercommands/touch_attack.go internal/usercommands/touch_attack_test.go
git commit -F - <<'EOF'
feat(touch): the Attack button, its pick and its moves (#779 plan 3c)

Out of a fight Attack's tap attacks the one creature seen clearly
that is hostile to you, else opens the pick: every creature seen
clearly that you may attack, hostile ones first, and below clear sight
every figure by its shape label, players included, as Consider lists
them (B40); it dims when nothing here can be attacked. In a fight the tap opens the moves with one foe and a
target-switching pick with several. The long press lists the special
moves this character can do in the configured order, dim while the
timer runs, then Break off and Cancel; an aimed move out of a fight
picks its target and throw picks a throwable. A screen reader has no
long press: its tap opens and the level ends with the special attacks.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

- [ ] **Step 7: Write the failing tests for the special attacks out of a fight (O3, K29, K30)**

Task 5 sends `Top.Side` and admits a Side id at the press; Task 6's move cells show nothing out of a fight (`settleMoves` is nil there), so `Side` is still empty. These steps fill it. Add `"github.com/GoMudEngine/GoMud/internal/rooms"` to `internal/usercommands/touch_attack_test.go`'s imports (`requireSideIsLongLevel` takes a room) and append:

```go
// O3, K29, K30: out of a fight the four move cells ride in Top.Side, and
// each presses or opens as Attack's long level offers the same move; in a
// fight Side is nil and the cells are on the grid.
func TestAttack_ASideSpecialAttackIsTheLongLevelsMove(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, testMoveOrder...)
	require.Len(t, buttons.BuildTop(interactCtx(user, room)).Side, 4, "the four a fight would settle")
	checked, opened := requireSideIsLongLevel(t, user, room)
	require.Equal(t, 4, checked)
	require.Positive(t, opened, "premise: a melee move opens its pick at #100")
	fight(t, user)
	require.Nil(t, buttons.BuildTop(interactCtx(user, room)).Side, "in a fight the moves are on the grid")
}

// requireSideIsLongLevel holds each Top.Side button to the item Attack's
// long level offers for the same move (K30): drawn plain, it presses to the
// same line or opens the same items. It returns how many Side buttons it
// checked and how many of them opened. Task 10's guard runs it on every
// guard scene, since buttons.Walk never visits Side.
func requireSideIsLongLevel(t *testing.T, user *users.UserRecord, room *rooms.Room) (checked, opened int) {
	t.Helper()
	side := buttons.BuildTop(interactCtx(user, room)).Side
	if len(side) == 0 {
		return 0, 0
	}
	long := map[string]buttons.Item{}
	for _, it := range attackLevel(t, interactCtx(user, room), true) {
		long[it.Label] = it
	}
	for i, b := range side {
		checked++
		it, ok := long[b.Aria]
		require.True(t, ok, "%s is on Attack's long level", b.Aria)
		require.Equal(t, it.Opens, b.Opens, "%s opens as the long level's does", b.Aria)
		require.True(t, b.Plain)
		if !it.Opens {
			require.Equal(t, buttons.PressResult{Line: it.Line, OK: true}, buttons.Press(interactCtx(user, room), b.Id, false))
			continue
		}
		opened++
		want := attackLevel(t, interactCtx(user, room), true, it.Key)
		got := buttons.Open(interactCtx(user, room), b.Id, i+1, false)
		require.False(t, got.Reset, "%s opens", b.Aria)
		require.Len(t, got.Level.Items, len(want))
		for j := range want {
			require.Equal(t, want[j].Label, got.Level.Items[j].Label)
		}
	}
	return checked, opened
}

// K30: Attack's face and the move cells read one scan a build.
func TestAttack_OneScanABuild(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	armedFighter(t, user)
	moveOrder(t, testMoveOrder...)
	ctx := interactCtx(user, room)
	_, _ = attackProvider{}.Face(ctx)
	s := attackScanOf(ctx)
	_, _ = moveProvider{slot: 0}.Face(ctx)
	require.Same(t, s, attackScanOf(ctx), "the move cells read Attack's scan")
	require.NotSame(t, s, attackScanOf(ctx.Fresh()), "a press reads the room as it is")
}
```

(`interactCtx`'s `uprightDeck` reports no `CellChars`, so neither a Side label nor a level item is shortened and the labels compare as built.)

- [ ] **Step 8: Run them to see them fail**

Run: `go test ./internal/usercommands/ -run 'TestAttack_ASideSpecialAttack|TestAttack_OneScanABuild' -count=1`
Expected: FAIL to compile: `undefined: attackScanOf`. With `TestAttack_OneScanABuild` commented out, `TestAttack_ASideSpecialAttackIsTheLongLevelsMove` FAILS at `Len 4` (Side is nil). Restore it before step 9.

- [ ] **Step 9: Implement**

In `touch_attack.go`, after `newAttackScan`, add:

```go
// attackScanMemo is the build memo key of Attack's scan (K30).
const attackScanMemo = `attack-scan`

// attackScanOf is ctx's Attack scan, built once per context (K30): Attack's
// face and the move cells out of a fight read the same one, so a round scans
// the room for them once (guard 9). A press's fresh context scans again.
func attackScanOf(ctx *buttons.Context) *attackScan {
	return ctx.Memo(attackScanMemo, func() any { return newAttackScan(ctx) }).(*attackScan)
}
```

and in `attackProvider.Face` change `s := newAttackScan(ctx)` to `s := attackScanOf(ctx)`.

In `touch_combat.go`, replace `settleMoves`' out-of-fight branch and doc:

```go
// settleMoves reads the moves settled in the fight record, or, on the first
// build in a fight, picks them now and settles them there. A settled list is
// never nil, so an empty one means "none", not "not yet". Out of a fight it
// is the moves a fight would settle now, read fresh each build and never
// stored (Top.Side, K29).
func settleMoves(ctx *buttons.Context) []string {
	u := ctx.User
	if u == nil || u.Character == nil {
		return nil
	}
	if !u.Character.IsInCombat() {
		return pickMoves(actions.NewUserActorInRoom(u, ctx.Room))
	}
	f, _ := buttons.FightOf(u.UserId)
	if f.Moves != nil {
		return f.Moves
	}
	f.Moves = pickMoves(actions.NewUserActorInRoom(u, ctx.Room))
	buttons.SetFight(u.UserId, f)
	return f.Moves
}
```

and replace `moveProvider`'s `Face`, `Line` and `Level`:

```go
// Face is the move's word, keyed by its verb, so a new move gets a new id
// (ShortcutId). All four dim while the special-move timer runs (K7); the
// timer is not per-round busy state (P19). Out of a fight (Top.Side, K30)
// it opens when Attack's long level would open the same move.
func (p moveProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	m, ok := p.move(ctx)
	if !ok {
		return buttons.Face{}, false
	}
	dim := !actions.SpecialMoveReady(ctx.User.Character)
	f := buttons.Face{Label: m.Label, Key: m.Verb, Dim: dim}
	if !fighting(ctx) {
		f.Opens = attackScanOf(ctx).moveItem(m, dim).Opens
	}
	return f, true
}

// Line is the move as typed (K8): in a fight bare for a move aimed at the
// foe or at nothing, and fire at the combat target, checked at the press.
// Out of a fight it is Attack's long level's line for the move (K30), and
// nothing when that item opens.
func (p moveProvider) Line(ctx *buttons.Context, _ bool) (string, bool) {
	m, ok := p.move(ctx)
	if !ok {
		return ``, false
	}
	if !fighting(ctx) {
		it := attackScanOf(ctx).moveItem(m, false)
		return it.Line, !it.Opens && it.Line != ``
	}
	if m.Aim == actions.MoveAimNamed {
		return foeLine(ctx, m.Verb)
	}
	return m.Verb, true
}

// Level is, out of a fight, the level Attack's long level opens for the
// same move (K30: the target pick, or throw's throwables, though throw is
// never a move cell); in a fight a move cell opens nothing.
func (p moveProvider) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	if fighting(ctx) || len(d.Path) > 0 {
		return buttons.LevelFace{}, false
	}
	m, ok := p.move(ctx)
	if !ok {
		return buttons.LevelFace{}, false
	}
	return attackScanOf(ctx).moveLevel(m.Verb)
}
```

- [ ] **Step 10: Run them to see them pass, then sabotage**

Run: `go test ./internal/usercommands/ ./internal/buttons/ ./modules/gmcp/ -count=1`
Expected: `ok` three times. Task 6's `TestCombat_*` tests build in a fight, where nothing changed; `TestCombat_ANewFightSettlesAgain`'s build out of the fight still ends the record (`settleMoves` stores nothing out of a fight). `modules/gmcp` imports `usercommands`, so guard 9's free-top case (`gmcp.ButtonsCost_test.go:180-197`) now asks the real move providers: one `pickMoves` a build. Its fixture holds no bow and seeds no species, so no move is available there, `Side` is empty and the out-of-fight Side build (the Attack scan, four Side buttons) is not yet measured: Task 10 Step 6 arms the free top as the fight is armed (`armForFight`, a loaded bow) and asserts `Side` is not empty as a premise. Read the `bytes/op` line here with `-v` anyway. If a bound fails, here or in Task 10, cut allocations (for example share the Interact scan the Interact role builds in the same context through `Memo`), never raise the bound (owner 2026-11-28).

Sabotage:
(f) In `moveProvider.Face` delete the `if !fighting(ctx) { ... }` block. Run step 10: `TestAttack_ASideSpecialAttackIsTheLongLevelsMove` FAILS (`opens as the long level's does`). Restore.
(g) In `settleMoves` change `return pickMoves(actions.NewUserActorInRoom(u, ctx.Room))` in the out-of-fight branch to `return nil`. Run step 10: the same test FAILS (`Len 4`). Restore.
(h) In `moveProvider.Level` replace the body with `return buttons.LevelFace{}, false`. Run step 10: the same test FAILS (`opens`: the Open is a reset). Restore.
(i) In `attackScanOf` return `newAttackScan(ctx)` without the memo. Run step 10: `TestAttack_OneScanABuild` FAILS (`the move cells read Attack's scan`). Restore and re-run: `ok` three times.

- [ ] **Step 11: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test ./internal/usercommands/ ./internal/buttons/ ./modules/gmcp/ . ./internal/guards/ -count=1` (`ok` five times).

```bash
git add internal/usercommands/touch_combat.go internal/usercommands/touch_attack.go internal/usercommands/touch_attack_test.go
git commit -F - <<'EOF'
feat(touch): the special attacks beside Health out of a fight (#779 plan 3c)

Out of a fight the four move cells' buttons ride in Top.Side for the
Health tab (owner ruling O3): the moves a fight would settle now, read
fresh each build. Each presses or opens as Attack's long level offers
the same move, reading the same Attack scan, built once a build.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 9: No questions in a fight (O1; K23 to K28, K31)

Owner ruling O1 (2026-12-02): no question is asked in a fight. A command that would ask one is refused; a question open when a fight starts is dropped. This is a game rule, so typed play on every client changes with the deck (K27). It replaces the earlier Task 9 (Flee kept over a question, `Button.Keep`, `events.CmdCancelsPrompt`, `users.SetPromptAside`), withdrawn whole. Because a fight now drops a masked password question, it also sets the next typed line aside unsent (K31, a security call taken without asking; the owner is told in the PR body and the patch notes).

Facts this task leans on, read on master `d0f599ffd`:

- `internal/users/userrecord.go:906-946` `StartPrompt(command, rest string) (*prompt.Prompt, bool)`: reads `openedUnder := menuGate(u.Character)` before the lock (910); returns the open prompt when `Command` and `Rest` match (913-919); else replaces any open menu, opens the prompt with `OpenedUnder`, signals once, calls `SyncTextMask`, and closes the replaced menu with `CloseReplaced` (921-945). The users file imports `menu` and `messaging` already (19-20), not `refusal`.
- `internal/users/menu_gate.go` `menuGate`: dead, then combat (`CloseCombat`), then busy, asleep, quitting, controlled; `userrecord_menu_signal_test.go:156-200` pins the order.
- `internal/users/userrecord.menu.go:105-108` `OpenMenu` refuses whenever `menuGate` holds and hands the reason back for the caller to speak (the talk's "You can't start a conversation in the middle of a fight.", `conversation/talk.go:58-66`): the precedent of a refusal at the opening door (S52).
- `userrecord.menu.go:212-243` `clearNonModalPromptLocked` (clears only a non-modal prompt, and only on a rule new to it, `OpenedUnder`) and `takeMenuAndNonModalPrompt` (one critical section, one signal); their callers `CloseMenuForFollow` (271) and `closeForRule` (324). `closeForRule` (323-335) calls `SyncTextMask`, then for a cleared prompt says `menu.InterruptLine(r, "")` on `CategoryRefusal` and `sayPromptSetAside`. `CheckMenuInterrupts` (285-296) runs it on the busy push (S50).
- `internal/menu/lines.go` `InterruptLine(CloseCombat, "")` = "You break off as the fight begins." (`lines_test.go:7`).
- `internal/refusal/combat.go:19-22` `WhileFightingText(doing)` = "You can't " + doing + " while fighting."; `refusal` imports `characters`, `messaging`, `mudlog` and `util` from this module (`go list -f '{{join .Imports " "}}' ./internal/refusal`), and none of its dependencies imports `users` (`go list -deps ./internal/refusal` names no `internal/users`), so `users` may import it with no cycle. `TryCommand`'s combat gate says `WhileFighting(user, "do that")` (S48).
- `userrecord.promptroute.go:24-67` `RoutePromptInput(line, typed) (next string, hadPrompt bool)`: with no prompt it returns `(line, false)`, so no prompt command runs again (S51).
- `internal/prompt/prompt.go:66-81` the `NonModal` and `OpenedUnder` docs ("A player may open a non-modal prompt while sitting or fighting", now untrue).
- The 21 production `StartPrompt` calls and who reaches them in a fight: S47, S49. Each enclosing function returns `(bool, error)` except `guildCreate`, `guildLeave`, `guildDisband`, `guildTransfer` (`guild.go`) and `startStakePrompt` (`portal_stake.go:60`), which return nothing. `start.go` is refused outside the void (`start.go:24-26`), where no fight happens, so its two calls (33, 132) only gain the nil check the guard asks for.
- K31's ground: `internal/users/userrecord.textmask.go` `inputMaskedLocked` (false while a menu is open or no prompt is, else the next question's `Masked()`), `InputMasked` (the stored `inputMasked`, read by the connection goroutine: `inputhandlers/echo.go:15-18, 64` masks the echo, `inputhistory.go:12` keeps a masked line out of history) and `SyncTextMask` (new connection starts unmasked; stores `inputMasked`; sends the web client `TEXTMASK` on a change); `userrecord.go:93-96` the `inputMasked` field under `sessionMu`; `prompt.go:49-61` `FlagMaskInput`, `Masked`, `MaskInput`; the masked questions are `password.go:20, 32, 39`. `world.go:1056` `processInput(userId, inputText, flags, seq, owner)`: `defer user.SyncTextMask()` (1066), `typed := flags.Has(events.CmdTyped)` (1068), the InputDone and `CmdButtonStay` defers, the choice-owner check (1093), then the pager (1102), `RouteMenuInput` (1123), the button drop under a prompt (1145-1147), `RoutePromptInput` (1151), `TryCommand` (1211). `events/const.go:37, 54`: `CmdTyped` is set for a line the player typed and kept on its macro pieces; `CmdButton` always comes with `CmdTyped`. `keywords.yaml:324-325`: `say: ['.']`, ``chat: ['`']``. The set-aside wording follows mail's `SetAsideLine`, "You set your unsent mail aside." (`mail.go:105`).
- Existing tests that pinned the old rule: `internal/buttons/state_test.go:56-62` (subtest "a prompt outranks a fight" opens mail after `startFight`; its comment is 46-48 and the menu subtest 49-55); `internal/users/prompt_interrupt_test.go:14-16` (comment "picklock in a fight"). No other test opens a prompt in a fight or starts a fight under a modal prompt (grep of the 26 test files that call `StartPrompt` for `startCombat`, `startFight`, `startDeckFight`, `TransitionToEngaging`, `SetAggro`, `fight(t`: only these, `level_test.go:271` with no prompt, `users_test.go:1702` with no prompt, and the gmcp fight tests with a talk, not a prompt).
- Test helpers: `menuUser` (`userrecord_menu_test.go:34`), `startCrafting` (42), `startCombat` (`prompt_interrupt_test.go:32`); `getTestUserAndRoom` (`usercommands_test.go:379`), `seedAllRegistries` (115), `fight` (`touch_interact_test.go:53`, mob 100, restores the machine at cleanup), `picklockFixture` (`confirm_menu_test.go:292-310`), `confirmUsers` (32); `deckViewer`, `deckTop` (`gmcp.Buttons_test.go:51, 403`), `choiceAt` (411), `startDeckFight` (98), `pressButton`, `queuedInputs`, `drainFrames`, `runQueuedButtonUpdates` (as `TestButtons_AFightClosesTheTalkAndTheDeckShowsTheFight`, 578-611, uses them); `walkGoSources` (`internal/guards/exit_lookup_guard_test.go:160`; the guards' `TestMain` runs from the repo root, `testmain_test.go:73-85`).

**Files:**
- Modify: `internal/users/userrecord.go` (`StartPrompt`, the `secretLineAside` field), `internal/users/userrecord.menu.go` (the drop, two renames, the flag set), `internal/users/userrecord.textmask.go` (`DiscardSecretLine`, `SecretLineAsideLine`, the mask), `internal/users/prompt_interrupt_test.go`
- Modify: `world.go` (`processInput` sets a secret line aside, K31); Create: `world_secret_line_test.go`
- Modify: `internal/prompt/prompt.go` (the `NonModal` and `OpenedUnder` docs)
- Modify (a nil check after each `StartPrompt`): `internal/usercommands/password.go`, `picklock.go`, `guild.go`, `mail.go`, `renameself.go`, `deletecharacter.go`, `character.go`, `start.go`, `admin.item.go`, `admin.mudmail.go`, `admin.room.exits.go`, `admin.room.go`, `admin.server.go`, `admin.zone.go`; `internal/behaviortree/portal_stake.go`; `modules/auctions/auctions.go`
- Create: `internal/usercommands/prompt_fight_test.go`, `internal/guards/prompt_nil_check_guard_test.go`
- Modify: `modules/gmcp/gmcp.Buttons_test.go`, `internal/buttons/state_test.go`

- [ ] **Step 1: Write the failing tests**

In `internal/users/prompt_interrupt_test.go`, change the comment at 14-16 to:

```go
// #375 phase 0, Task 15 review: a player may open a non-modal prompt while
// already sitting (mail while resting). It closes only on a NEW interrupt,
// not on any push while the same rule holds. A fight is different: no
// question opens in one, and one starting drops any question (plan 3c O1).
```

and append:

```go
// Plan 3c O1, K23: StartPrompt refuses in a fight with the line every
// combat refusal says, opens nothing and signals nothing.
func TestStartPrompt_RefusedInAFight(t *testing.T) {
	u := menuUser()
	startCombat(t, u)
	events.DrainQueuedMessagesForTest(u.UserId)
	events.DrainQueuedMenuChangedForTest(u.UserId)
	p, isNew := u.StartPrompt("password", "")
	if p != nil || isNew {
		t.Fatalf("a question opened in a fight: %v, %v", p, isNew)
	}
	if u.GetPrompt() != nil {
		t.Fatal("a prompt is open after the refusal")
	}
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	if !strings.Contains(out, "You can't do that while fighting.") {
		t.Fatalf("the refusal line is missing: %q", out)
	}
	if n := len(events.DrainQueuedMenuChangedForTest(u.UserId)); n != 0 {
		t.Fatalf("a refusal signalled the deck %d times", n)
	}
}

// Plan 3c O1, K26: a fight drops a modal question too, with the close's own
// line; nothing of it is left to answer.
func TestModalPrompt_ClosesWhenCombatStarts(t *testing.T) {
	u := menuUser()
	p, _ := u.StartPrompt("password", "")
	p.Ask("Enter your new password:", []string{})
	events.DrainQueuedMessagesForTest(u.UserId)
	startCombat(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() != nil {
		t.Fatal("a modal question survived a fight starting")
	}
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	if !strings.Contains(out, "You break off as the fight begins.") {
		t.Fatalf("the break-off line is missing: %q", out)
	}
	if next, had := u.RoutePromptInput("hunter2", true); had || next != "hunter2" {
		t.Fatalf("the dropped question took an answer: %q, %v", next, had)
	}
}

// Plan 3c O1: nothing changes out of a fight. A modal question still
// survives being busy (characterisation: green before and after).
func TestModalPrompt_SurvivesBusyOutOfAFight(t *testing.T) {
	u := menuUser()
	p, _ := u.StartPrompt("password", "")
	p.Ask("Enter your new password:", []string{})
	startCrafting(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() == nil {
		t.Fatal("busy closed a modal question out of a fight")
	}
}

// maskedPassword opens password's first question, masked as password.go
// asks it, and syncs the mask as processInput's deferred call does.
func maskedPassword(t *testing.T, u *UserRecord) {
	t.Helper()
	p, _ := u.StartPrompt("password", "")
	p.Ask("What is your current password?", []string{}).MaskInput()
	u.SyncTextMask()
	if !u.InputMasked() {
		t.Fatal("premise: the password question masks the input")
	}
}

// Plan 3c K23: a prompt still open in a fight (no busy push dropped it) is
// dropped when its own answer re-runs the command; StartPrompt never hands
// it back, so it cannot refuse its answers for good. Its answer was the
// line in flight, so nothing is set aside (K31).
func TestStartPrompt_InAFightDropsAPromptThatOutlivedTheStart(t *testing.T) {
	u := menuUser()
	maskedPassword(t, u)
	startCombat(t, u) // no CheckMenuInterrupts: the prompt outlives the start
	events.DrainQueuedMessagesForTest(u.UserId)
	if again, _ := u.StartPrompt("password", ""); again != nil {
		t.Fatal("the open prompt was handed back in a fight")
	}
	if u.GetPrompt() != nil {
		t.Fatal("the prompt is still open, so every answer would be refused")
	}
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	for _, want := range []string{"You break off as the fight begins.", "You can't do that while fighting."} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q: %q", want, out)
		}
	}
	if u.DiscardSecretLine(true) {
		t.Fatal("the drop under its own answer set the next line aside")
	}
}

// Plan 3c K31: a fight dropping a masked question sets the next typed line
// aside, once, and keeps the input masked until it arrives.
func TestModalPrompt_AMaskedDropSetsTheNextTypedLineAside(t *testing.T) {
	u := menuUser()
	maskedPassword(t, u)
	startCombat(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() != nil {
		t.Fatal("premise: the fight dropped the question")
	}
	if !u.InputMasked() {
		t.Fatal("the input unmasked before the line in flight arrived")
	}
	events.DrainQueuedMessagesForTest(u.UserId)
	if !u.DiscardSecretLine(true) {
		t.Fatal("the next typed line was not set aside")
	}
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	if !strings.Contains(out, SecretLineAsideLine) {
		t.Fatalf("the set-aside line is missing: %q", out)
	}
	u.SyncTextMask()
	if u.InputMasked() {
		t.Fatal("the input stayed masked after the line was set aside")
	}
	if u.DiscardSecretLine(true) {
		t.Fatal("a second line was set aside")
	}
}

// Plan 3c K31: a button press after the drop takes the flag and is never
// dropped; the typed line after it runs.
func TestModalPrompt_AButtonPressEndsTheSetAside(t *testing.T) {
	u := menuUser()
	maskedPassword(t, u)
	startCombat(t, u)
	u.CheckMenuInterrupts()
	if u.DiscardSecretLine(false) {
		t.Fatal("a button press was dropped")
	}
	if u.DiscardSecretLine(true) {
		t.Fatal("a typed line after a press was set aside")
	}
}

// Plan 3c K31: a fight dropping a question that was not masked sets nothing
// aside: the next line runs as K27 says.
func TestNonModalPrompt_AnUnmaskedDropSetsNothingAside(t *testing.T) {
	u := menuUser()
	nonModalPrompt(u)
	u.SyncTextMask()
	startCombat(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() != nil {
		t.Fatal("premise: the fight dropped the question")
	}
	if u.DiscardSecretLine(true) {
		t.Fatal("an unmasked question's drop set a line aside")
	}
}
```

(`Ask(question string, responseOptions []string, defaultOption ...string) *Question` is `prompt.go:98`; an empty option list is a free-text question, as `portal_stake.go:74` asks; `MaskInput` is `prompt.go:59`. Check first: `menuUser` may give a connection id of 0; `SyncTextMask` stores `inputMasked` whatever the connection and sends `TEXTMASK` only to a websocket, so the mask assertions hold either way.)

Create `world_secret_line_test.go` (package `main`, beside `world_button_press_test.go`, whose `pressUser` and `runInputNoWorld` it uses):

```go
package main

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Plan 3c K31: a password half typed as a fight drops its question is set
// aside unsent. ".secret" is the say alias with the secret behind it
// (keywords.yaml:324): it must never reach a command. The line after it
// runs as any line does.
func TestProcessInput_ALineTypedUnderADroppedPasswordIsSetAside(t *testing.T) {
	u := pressUser(t, 984321)
	p, ok := u.StartPrompt("password", "")
	require.True(t, ok)
	p.Ask("What is your current password?", []string{}).MaskInput()
	u.SyncTextMask()
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 7}}, state.TransitionReason{}))
	u.CheckMenuInterrupts()
	require.Nil(t, u.GetPrompt(), "premise: the fight dropped the question")
	events.DrainQueuedMessagesForTest(u.UserId)
	events.DrainQueuedByTypeForTest(`InputDone`)

	require.False(t, runInputNoWorld(u.UserId, ".secret", events.CmdTyped|events.CmdFromClient),
		"the secret never reached a command")
	msgs := events.DrainQueuedMessagesForTest(u.UserId)
	require.Len(t, msgs, 1, "one line, the set-aside")
	require.Contains(t, msgs[0], users.SecretLineAsideLine)
	require.NotContains(t, msgs[0], "secret", "the line is never echoed back")
	require.Len(t, events.DrainQueuedByTypeForTest(`InputDone`), 1, "the line is still marked done")

	require.True(t, runInputNoWorld(u.UserId, "look", events.CmdTyped|events.CmdFromClient),
		"the next line runs as a command")
}

// Plan 3c K31: a button press after the drop is never set aside.
func TestProcessInput_AButtonPressAfterADroppedPasswordRuns(t *testing.T) {
	u := pressUser(t, 984322)
	p, ok := u.StartPrompt("password", "")
	require.True(t, ok)
	p.Ask("What is your current password?", []string{}).MaskInput()
	u.SyncTextMask()
	require.NoError(t, u.Character.CombatPhase.TransitionToEngaging(
		combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 7}}, state.TransitionReason{}))
	u.CheckMenuInterrupts()
	require.True(t, runInputNoWorld(u.UserId, "flee", events.CmdTyped|events.CmdFromClient|events.CmdButton),
		"the press runs")
}
```

(Check first: `sendPrompt` after the set-aside runs with no world loaded. If it panics there, `runInputNoWorld` reports `true` and the first `require.False` fails for the wrong reason: then read `world.go` `sendPrompt` and `users.CommandPromptBody`, and seed what they read in `pressUser`'s way rather than dropping the redraw.)

Create `internal/usercommands/prompt_fight_test.go`:

```go
package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/guilds"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// fightLine is what a command that would ask a question says in a fight
// (plan 3c O1, K23): the line TryCommand gives any command combat refuses.
const fightLine = "You can't do that while fighting."

// saidIn is every line u was sent since the last drain, joined.
func saidIn(u *users.UserRecord) string {
	return strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
}

// Plan 3c O1: password, picklock and guild disband each ask a question; in
// a fight each is refused with the fight line and changes nothing; out of a
// fight each still asks.
func TestPromptFight_QuestionsAreRefusedInAFight(t *testing.T) {
	t.Run("password", func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		user, room := getTestUserAndRoom(t)
		t.Cleanup(user.ClearPrompt)
		fight(t, user)
		saidIn(user)
		handled, err := Password("", user, room, 0)
		require.True(t, handled)
		require.NoError(t, err)
		require.Nil(t, user.GetPrompt())
		require.Contains(t, saidIn(user), fightLine)
	})
	t.Run("picklock", func(t *testing.T) {
		u, room, _, seq := picklockFixture(t)
		fight(t, u)
		saidIn(u)
		_, _ = Picklock("chest", u, room, 0)
		require.Nil(t, u.GetPrompt())
		out := saidIn(u)
		require.Contains(t, out, fightLine)
		// The lock is drawn only when the question opens (isNew,
		// picklock.go:178-180); the subtest below proves this text can be
		// found, so this check can fail.
		require.NotContains(t, out, GetLockRender(seq, ``, u.UserId), "no lock was drawn")
	})
	t.Run("guild disband", func(t *testing.T) {
		t.Cleanup(guilds.SetDataDirForTest(t.TempDir()))
		leader := users.NewTestUser(811, "leader", "Leader", 0)
		confirmUsers(t, leader)
		_, err := guilds.Create("TQ", "Test Quorum", leader.UserId, leader.Character.Name)
		require.NoError(t, err)
		t.Cleanup(func() { guilds.Delete("TQ") })
		fight(t, leader)
		saidIn(leader)
		_, _ = Guild("disband", leader, &rooms.Room{}, 0)
		require.Nil(t, leader.GetPrompt())
		require.Contains(t, saidIn(leader), fightLine)
		_, still := guilds.Get("TQ")
		require.True(t, still, "the guild stands")
	})
	t.Run("out of a fight each still asks", func(t *testing.T) {
		t.Cleanup(seedAllRegistries())
		user, room := getTestUserAndRoom(t)
		t.Cleanup(user.ClearPrompt)
		_, _ = Password("", user, room, 0)
		require.NotNil(t, user.GetPrompt())
		u, lockRoom, _, seq := picklockFixture(t)
		saidIn(u)
		_, _ = Picklock("chest", u, lockRoom, 0)
		require.NotNil(t, u.GetPrompt())
		require.Contains(t, saidIn(u), GetLockRender(seq, ``, u.UserId), "premise: the lock drawing is found as sent")
	})
}

// Plan 3c O1, K26: a question open when a fight starts is dropped with the
// break-off line, and the next typed line is not its answer: the command
// that asked never runs again.
func TestPromptFight_AFightDropsTheQuestionAndItsAnswerNeverRuns(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(user.ClearPrompt)
	_, _ = Password("", user, room, 0)
	require.NotNil(t, user.GetPrompt(), "premise: the password question is open (modal)")
	user.Character.WireBusyObservers() // the test user has no busy wiring
	saidIn(user)
	fight(t, user)
	require.Nil(t, user.GetPrompt(), "the fight drops the question")
	require.Contains(t, saidIn(user), "You break off as the fight begins.")
	next, had := user.RoutePromptInput("hunter2", true)
	require.False(t, had, "no question to answer")
	require.Equal(t, "hunter2", next, "the line runs as itself, never as password's answer")
}
```

(`fight` registers a cleanup that restores the machine, so each subtest's user leaves the fight. `picklockFixture` seeds its own users; `confirmUsers` clears their prompts at cleanup.)

Append to `modules/gmcp/gmcp.Buttons_test.go`, after `TestButtons_AFightClosesTheTalkAndTheDeckShowsTheFight`:

```go
// Plan 3c O1 on the wire: a fight that begins under a question drops it,
// modal too (the busy push, internal/users init), the drop checks the deck
// at once, and the deck sent is the fight's, with no choice in it; a choice
// still on the phone is refused as stale and never queued.
func TestButtons_AFightDropsTheQuestionAndTheDeckShowsTheFight(t *testing.T) {
	viewer, _ := deckViewer(t, 60)
	p, ok := viewer.StartPrompt("guild", "disband") // modal: before O1 a fight left it open
	require.True(t, ok)
	t.Cleanup(viewer.ClearPrompt)
	p.AskConfirm("Disband the guild?", "Yes", "No")
	asked := deckTop(t, viewer)
	require.Equal(t, buttons.StatePrompt, asked.State, "premise: the deck is the question's")
	held := choiceAt(t, asked, 1).Id

	viewer.Character.WireBusyObservers() // NewTestUser builds no busy wiring
	events.DrainQueuedMessagesForTest(viewer.UserId)
	startDeckFight(t, viewer)
	require.Nil(t, viewer.GetPrompt(), "the fight drops the question")
	msgs := events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], "You break off as the fight begins.")
	for _, mc := range events.DrainQueuedMenuChangedForTest(viewer.UserId) {
		events.DoListeners(mc) // as the queue delivers it: init's registration checks the deck
	}
	require.Equal(t, 1, runQueuedButtonUpdates(), "the drop checks the deck at once")
	tops := drainFrames(viewer.UserId)[`Char.Buttons`]
	require.Len(t, tops, 1)
	fight := tops[0].(buttons.Top)
	require.Equal(t, buttons.StateCombat, fight.State)
	for _, b := range fight.Top {
		_, _, isChoice := buttons.ResolveMenu(viewer.UserId, b.Id)
		require.False(t, isChoice, "cell %d carries a choice id in a fight", b.Cell)
	}

	require.False(t, pressButton(viewer, held), "a choice pressed after the fight began")
	require.Empty(t, queuedInputs(viewer.UserId), "never queued")
	msgs = events.DrainQueuedMessagesForTest(viewer.UserId)
	require.Len(t, msgs, 1)
	require.Contains(t, msgs[0], refusal.StaleButtonLine)
}
```

(`deckTop`, 402-409, builds the top as the watcher does, so its ids are held, and sends no frame; `refusal` and `events` are already imported by the file.)

In `internal/buttons/state_test.go`, replace lines 46-62 (the comment above the two subtests, 46-48; the subtest "a menu outranks a fight", 49-55; the subtest "a prompt outranks a fight", 56-62; read them first, and stop at the `}` of the prompt subtest, leaving the function's closing `}` at 63) with the block below, which carries the menu subtest unchanged, so it is not duplicated:

```go
	// A prompt and a menu never coexist through the users API (StartPrompt
	// closes the menu, OpenMenu refuses while a prompt is open), and neither
	// opens in a fight (OpenMenu's gate; StartPrompt's, plan 3c O1); so each
	// opens first and the fight starts after. The fixture wires no busy
	// observer, so nothing drops them here: these pin StateOf's order only.
	t.Run("a menu outranks a fight", func(t *testing.T) {
		viewer, _ := deckFixture(t, 60)
		openTalk(viewer)
		startFight(t, viewer)
		require.True(t, viewer.HasOpenMenu(), "premise: the menu survived the fight starting")
		require.Equal(t, StateDialogue, StateOf(viewer))
	})
	t.Run("a prompt outranks a fight", func(t *testing.T) {
		viewer, _ := deckFixture(t, 60)
		viewer.StartPrompt("mail", "Decker")
		t.Cleanup(viewer.ClearPrompt)
		startFight(t, viewer)
		require.NotNil(t, viewer.GetPrompt(), "premise: the prompt is open")
		require.Equal(t, StatePrompt, StateOf(viewer))
	})
	t.Run("no question opens in a fight (plan 3c O1)", func(t *testing.T) {
		viewer, _ := deckFixture(t, 60)
		startFight(t, viewer)
		p, _ := viewer.StartPrompt("mail", "Decker")
		require.Nil(t, p)
		require.Equal(t, StateCombat, StateOf(viewer))
	})
```

Create `internal/guards/prompt_nil_check_guard_test.go`:

```go
package guards

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// Plan 3c O1, K24: StartPrompt returns nil in a fight, so every caller tests
// the prompt for nil on the very next statement and returns; a missed test
// panics on the prompt's first use. This parses every non-test file under
// internal and modules.
func TestEveryStartPromptCallChecksForNil(t *testing.T) {
	calls, problems := 0, []string{}
	err := walkGoSources([]string{"internal", "modules"}, func(rel string, file *ast.File) {
		n, p := promptNilCheckProblems(rel, file)
		calls += n
		problems = append(problems, p...)
	}, func(path string, err error) {
		t.Errorf("%s does not parse, so the prompt nil check guard cannot read it: %v", path, err)
	})
	if err != nil {
		t.Fatalf("%v (test must run from the repo root)", err)
	}
	if calls < 21 {
		t.Fatalf("found %d StartPrompt calls, master had 21: the walk is broken, not the code", calls)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// The guard must be able to fail: a call with no nil test (a), one inside a
// switch case (c), one tested but not returned (d), one assigned to a
// field (e), one in an if's init (f) and one inside an expression (g) are
// each found; b, tested and returned, is not.
func TestPromptNilCheckProblems_CanFail(t *testing.T) {
	src := `package p
func a(u U) (bool, error) {
	p, _ := u.StartPrompt("x", "")
	p.NonModal = true
	return true, nil
}
func b(u U) (bool, error) {
	p, _ := u.StartPrompt("x", "")
	if p == nil {
		return true, nil
	}
	return true, nil
}
func c(u U, k int) {
	switch k {
	case 1:
		p, _ := u.StartPrompt("x", "")
		p.Ask("q", nil)
	}
}
func d(u U) {
	p, _ := u.StartPrompt("x", "")
	if p == nil {
		u.Say("no")
	}
	p.Ask("q", nil)
}
func e(u U, s *S) {
	s.p, _ = u.StartPrompt("x", "")
	if s.p == nil {
		return
	}
}
func f(u U) {
	if p, _ := u.StartPrompt("x", ""); p == nil {
		return
	}
}
func g(u U) {
	use(u.StartPrompt("x", ""))
}`
	file, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	calls, problems := promptNilCheckProblems("p.go", file)
	if calls != 7 || len(problems) != 6 {
		t.Fatalf("calls %d, problems %v: want 7 calls and a, c, d, e, f, g flagged", calls, problems)
	}
}

// promptNilCheckProblems counts file's StartPrompt calls and names each one
// that is not the whole right side of an assignment to a plain name in a
// statement list (a block or a case), followed by `if <name> == nil { ...;
// return }`. A call anywhere else (an if's init, inside an expression, a
// field on the left) cannot be held to the nil test, so it is flagged too.
func promptNilCheckProblems(rel string, file *ast.File) (calls int, problems []string) {
	placed := map[*ast.CallExpr]bool{}
	check := func(list []ast.Stmt) {
		for i, st := range list {
			call, name, ok := startPromptTarget(st)
			if !ok {
				continue
			}
			placed[call] = true
			if i+1 >= len(list) || !isNilCheckOf(list[i+1], name) {
				problems = append(problems, fmt.Sprintf(
					"%s: %s from StartPrompt is not tested for nil and returned on the next statement (plan 3c O1: refused in a fight)", rel, name))
			}
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.BlockStmt:
			check(s.List)
		case *ast.CaseClause:
			check(s.Body)
		case *ast.CommClause:
			check(s.Body)
		}
		return true
	})
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isStartPromptCall(call) {
			return true
		}
		calls++
		if !placed[call] {
			problems = append(problems, fmt.Sprintf(
				"%s (token.Pos %d): a StartPrompt call that is not assigned to a name on its own line, so its nil test cannot be checked (plan 3c O1)", rel, call.Pos()))
		}
		return true
	})
	return calls, problems
}

// isStartPromptCall reports whether call is a method call named StartPrompt.
func isStartPromptCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "StartPrompt"
}

// startPromptTarget is the StartPrompt call st assigns, and the plain name
// its prompt is assigned to; ok false for any other statement, and for an
// assignment whose first left side is not a plain name (a field, an index).
func startPromptTarget(st ast.Stmt) (*ast.CallExpr, string, bool) {
	as, ok := st.(*ast.AssignStmt)
	if !ok || len(as.Rhs) != 1 || len(as.Lhs) == 0 {
		return nil, "", false
	}
	call, ok := as.Rhs[0].(*ast.CallExpr)
	if !ok || !isStartPromptCall(call) {
		return nil, "", false
	}
	id, ok := as.Lhs[0].(*ast.Ident)
	if !ok {
		return nil, "", false
	}
	return call, id.Name, true
}

// isNilCheckOf reports whether st is `if name == nil { ...; return ... }`.
func isNilCheckOf(st ast.Stmt, name string) bool {
	ifs, ok := st.(*ast.IfStmt)
	if !ok || ifs.Init != nil || len(ifs.Body.List) == 0 {
		return false
	}
	bin, ok := ifs.Cond.(*ast.BinaryExpr)
	if !ok || bin.Op != token.EQL {
		return false
	}
	x, xok := bin.X.(*ast.Ident)
	y, yok := bin.Y.(*ast.Ident)
	if !xok || !yok || x.Name != name || y.Name != "nil" {
		return false
	}
	_, returns := ifs.Body.List[len(ifs.Body.List)-1].(*ast.ReturnStmt)
	return returns
}
```

(`startPromptTarget` returns on `!ok` before it reads `id`, so a field or index on the left never panics; such a call is then not placed and the second pass flags it. The second pass counts every `StartPrompt` call, so `calls` is 21 on master and the guard's `calls < 21` floor still holds; the `func (u *UserRecord) StartPrompt` declaration is a `FuncDecl`, not a call, and is never counted.)

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/users/ -run 'TestStartPrompt_|TestModalPrompt_|TestNonModalPrompt_AnUnmasked' -count=1` and `go test . -run 'TestProcessInput_ALineTypedUnderADroppedPassword|TestProcessInput_AButtonPressAfterADroppedPassword' -count=1`
Expected: both FAIL to compile (`u.DiscardSecretLine undefined`, `undefined: SecretLineAsideLine`, `undefined: users.SecretLineAsideLine`). To see the rest fail first, add a stub to `internal/users/userrecord.textmask.go`, `const SecretLineAsideLine = "You set that aside; nothing was sent."` and `func (u *UserRecord) DiscardSecretLine(byHand bool) bool { return false }` (Step 3b replaces the stub), and run both again. Expected: FAIL: `TestStartPrompt_RefusedInAFight` (`a question opened in a fight`), `TestModalPrompt_ClosesWhenCombatStarts` (`a modal question survived a fight starting`), `TestStartPrompt_InAFightDropsAPromptThatOutlivedTheStart` (`the open prompt was handed back in a fight`), `TestModalPrompt_AMaskedDropSetsTheNextTypedLineAside` and, in package `main`, `TestProcessInput_ALineTypedUnderADroppedPasswordIsSetAside` (`premise: the fight dropped the question`: a fight drops no modal prompt yet), and `TestProcessInput_AButtonPressAfterADroppedPasswordRuns` (`the press runs`: the open prompt still drops the press). `TestModalPrompt_SurvivesBusyOutOfAFight`, `TestModalPrompt_AButtonPressEndsTheSetAside` and `TestNonModalPrompt_AnUnmaskedDropSetsNothingAside` pass (characterisation; Step 8's sabotages hold each red).
Run: `go test ./internal/guards/ -run 'TestEveryStartPromptCallChecksForNil|TestPromptNilCheckProblems_CanFail' -count=1`
Expected: `TestPromptNilCheckProblems_CanFail` passes; `TestEveryStartPromptCallChecksForNil` FAILS with 21 lines, one per call (S47).
Run: `go test ./internal/usercommands/ -run 'TestPromptFight_' -count=1`, `go test ./modules/gmcp/ -run 'TestButtons_AFightDropsTheQuestion' -count=1`, `go test ./internal/buttons/ -run 'TestStateOf_' -count=1`
Expected: FAIL: each refusal subtest (`Expected nil`), the drop (`the fight drops the question`), the gmcp test (same), and the new buttons subtest (`Expected nil`).

- [ ] **Step 3: The refusal (`internal/users/userrecord.go`)**

Add `"github.com/GoMudEngine/GoMud/internal/refusal"` to the imports, replace the comment `// Prompt related functionality` (906) with a doc, and add the refusal after `openedUnder` is read:

```go
// StartPrompt opens the prompt for command and rest, or returns the open one
// when it is the same, and reports whether it is new. A prompt replaces an
// open game menu. In a fight it opens nothing (plan 3c O1, K23): it drops
// any prompt still open, as a fight's start does, says "You can't do that
// while fighting.", the line every combat refusal says, and returns nil,
// which every caller tests on its next statement and returns on
// (guards/prompt_nil_check_guard_test.go).
func (u *UserRecord) StartPrompt(command string, rest string) (*prompt.Prompt, bool) {

	// The rule already holding as the prompt opens; read before sessionMu
	// because the gate reads the character's machines.
	openedUnder := menuGate(u.Character)
	if openedUnder == menu.CloseCombat {
		// A prompt still open here outlived the fight's start (its own answer
		// is re-running the command): drop it as the fight does (K26), or the
		// same-prompt return below would hand it back and every answer would
		// be refused for good. That answer was the line in flight, so no
		// typed line is set aside (K31). With nothing open, nothing is
		// replaced or signalled.
		if u.MenuOrPromptOpen() {
			u.closeForRule(menu.CloseCombat)
			u.DiscardSecretLine(false)
		}
		u.SendText(messaging.CategoryRefusal, refusal.WhileFightingText(`do that`))
		return nil, false
	}
```

The rest of the function is unchanged. Only a fight refuses (O1); the other gate rules (busy, asleep, dead) still open a question as today, with `OpenedUnder` recorded.

- [ ] **Step 3b: The secret line set aside (K31: `internal/users`, `world.go`)**

In `internal/users/userrecord.go`, after the `inputMasked` field (93-96), add:

```go
	// secretLineAside is set when a rule's close drops a prompt while the
	// player's input was masked (a password question): the next line the
	// player types is dropped unsent (DiscardSecretLine, plan 3c K31), and
	// the input stays masked until it arrives; guarded by sessionMu.
	secretLineAside bool
```

In `internal/users/userrecord.textmask.go`, replace Step 2's stub (if you added it) with the real pair, and add `"github.com/GoMudEngine/GoMud/internal/messaging"` to its imports:

```go
// SecretLineAsideLine is what the player reads when a line typed under a
// masked question a fight dropped is set aside unsent (plan 3c K31).
const SecretLineAsideLine = `You set that aside; nothing was sent.`

// DiscardSecretLine takes the one-shot flag a dropped masked question set
// (clearPromptForRuleLocked, plan 3c K31) and reports whether the line in
// hand must be dropped unsent: only when the flag was set and byHand (a
// typed line, not a button press; a press takes the flag and goes on). It
// says SecretLineAsideLine when it drops one. World goroutine; the caller
// must not hold sessionMu.
func (u *UserRecord) DiscardSecretLine(byHand bool) bool {
	u.sessionMu.Lock()
	was := u.secretLineAside
	u.secretLineAside = false
	u.sessionMu.Unlock()
	if !was || !byHand {
		return false
	}
	u.SendText(messaging.CategorySystem, SecretLineAsideLine)
	return true
}
```

> Superseded in build (b3fab11a5, security review): `DiscardSecretLine()` takes no argument and `processInput` calls it only for a hand-typed line, so a button press neither takes nor clears the flag. See K31.

In `SyncTextMask`, end the flag on a new connection and keep the input masked while it holds:

```go
	if u.textMaskConn != connId { // a new connection starts unmasked
		u.textMaskConn, u.textMaskSent = connId, false
		u.secretLineAside = false // and with nothing set aside (K31)
	}
	// A line set aside after a masked question dropped stays masked until
	// it arrives (K31): the web field stays a password field, telnet's echo
	// stays *, and the line stays out of input history.
	masked := u.inputMaskedLocked() || u.secretLineAside
```

and add to `InputMasked`'s doc: "It is also true while a line typed under a dropped masked question waits to be set aside (plan 3c K31)."

In `world.go` `processInput`, directly after the `CmdButtonStay` block (`if flags.Has(events.CmdButtonStay) { defer ... }`, before the choice-owner check at 1093), add:

```go
	// Plan 3c K31: a fight dropped a masked question (a password) while the
	// player may have been typing its answer. The next line typed by hand
	// is set aside unsent before the pager, a menu, a prompt or a command
	// reads it (`.` is say), so a secret never runs; DiscardSecretLine says
	// why. A button press ends the set-aside and goes on.
	if typed && user.DiscardSecretLine(!flags.Has(events.CmdButton)) {
		sendPrompt(user)
		return
	}
```

The deferred `InputDone` and `SyncTextMask` still run, so the line is marked done and the input unmasks.

- [ ] **Step 4: The drop (`internal/users/userrecord.menu.go`)**

Replace `clearNonModalPromptLocked` with its doc (212-227) by:

```go
// clearPromptForRuleLocked clears the open prompt r closes and returns it
// (nil when none). A fight closes any prompt, modal too (plan 3c O1, K26:
// no question in a fight). Any other rule closes only a non-modal prompt,
// and only when r is new to it: a rule that already held when the prompt
// opened (OpenedUnder) is not new, so mail opened while resting survives
// the next push while the player still rests. The caller holds sessionMu
// and signals.
func (u *UserRecord) clearPromptForRuleLocked(r menu.CloseReason) *prompt.Prompt {
	p := u.activePrompt
	if p == nil {
		return nil
	}
	if r != menu.CloseCombat {
		if !p.NonModal {
			return nil
		}
		if r != menu.CloseNone && r == p.OpenedUnder {
			return nil
		}
	}
	// A masked question dropped while the player may be typing its answer:
	// the next typed line is set aside unsent (plan 3c K31). inputMasked is
	// what the client was last told, so a menu hiding the question counts
	// as unmasked, as inputMaskedLocked reads it.
	if u.inputMasked {
		u.secretLineAside = true
	}
	u.activePrompt = nil
	return p
}
```

Rename `takeMenuAndNonModalPrompt` to `takeMenuAndPromptForRule` (232), with its doc "removes the open game menu and any prompt r closes (clearPromptForRuleLocked), in one critical section, signalling once, and returns what it took", its body's call to `u.clearPromptForRuleLocked(r)` (238), and its two callers (`CloseMenuForFollow` 271, `closeForRule` 324). In `CheckMenuInterrupts`' doc (281-284) change "and any non-modal prompt when the rule is new to it (see clearNonModalPromptLocked)" to "and any prompt the rule closes (see clearPromptForRuleLocked: a fight closes every prompt)". In `closeForRule` change the comment `// a non-modal prompt may be gone (#868)` to `// a prompt may be gone (#868): a fight drops a masked password question too`. `closeForRule` already says the line (`menu.InterruptLine(menu.CloseCombat, "")`, "You break off as the fight begins.") and the prompt's `SetAsideLine`, and the signal re-sends the deck (S50): nothing else changes.

`grep -rn "clearNonModalPromptLocked\|takeMenuAndNonModalPrompt" internal modules` must print nothing afterwards (it found only `userrecord.menu.go` on master).

- [ ] **Step 5: The prompt docs (`internal/prompt/prompt.go`)**

Change the `NonModal` doc's "and game interrupts close it" to "and game interrupts close it (a fight closes any prompt, modal too: plan 3c O1)", and the `OpenedUnder` doc to:

```go
	// OpenedUnder is the interrupt rule that already held when the prompt
	// opened (menu.CloseNone when none did). A player may open a non-modal
	// prompt while sitting, so only a different rule (a new interrupt)
	// closes it; set by users.StartPrompt (#375). It is never CloseCombat:
	// no prompt opens in a fight (plan 3c O1).
```

- [ ] **Step 6: Every caller returns on nil**

Directly after each of the 21 calls (S47), add the nil test and return, before the next line that uses the prompt. In a `(bool, error)` command:

```go
	cmdPrompt, isNew := user.StartPrompt(`picklock`, rest)
	if cmdPrompt == nil {
		return true, nil // refused in a fight; StartPrompt said why (plan 3c O1)
	}
```

using each call's own variable (`cmdPrompt`; `fresh` at `start.go:132`). In `guildCreate`, `guildLeave` (the sole-member branch, 229), `guildDisband`, `guildTransfer` (`guild.go:157, 229, 265, 468`) and `startStakePrompt` (`portal_stake.go:64`, variable `p`) the body is a bare `return`. Check each function before writing: a nil return must leave nothing half done. On master every line before each call reads or refuses, except two `ClearPrompt` calls: `startStakePrompt`'s of an older stake prompt (`portal_stake.go:61-63`), which has nothing to clear in a fight, and `start.go:131`'s directly before its re-ask at 132, which writes but is harmless (`start` is refused outside the void, `start.go:24-26`, and no fight happens there). If any other caller writes before its call, move the write after the nil test and name it in the commit body.

The picklock keyring path (`picklock.go:126-173`) asks nothing and returns before the call, so picking a known lock still works in a fight (K28).

- [ ] **Step 7: Run them to see them pass**

Run: `go test ./internal/users/ ./internal/prompt/ ./internal/guards/ ./internal/usercommands/ ./internal/buttons/ ./internal/behaviortree/ ./modules/gmcp/ ./modules/auctions/ . -count=1`
Expected: `ok` nine times (a package with no test files prints `no test files`); package `.` runs `world_secret_line_test.go`. `TestNonModalPrompt_OpenedSittingClosesWhenCombatStarts`, the talk-in-a-fight tests (`TestTouchGuard_AFightClosesTheTalkOnTheDeckToo`, `TestButtons_AFightClosesTheTalkAndTheDeckShowsTheFight`) and the room-bound and follow closes are unchanged.

- [ ] **Step 8: Sabotage**

(a) In `StartPrompt` delete the `if openedUnder == menu.CloseCombat { ... }` block. Run step 7: `TestStartPrompt_RefusedInAFight`, `TestStartPrompt_InAFightDropsAPromptThatOutlivedTheStart`, every `TestPromptFight_QuestionsAreRefusedInAFight` fight subtest and the buttons subtest `no question opens in a fight` FAIL. Restore.
(b) In `clearPromptForRuleLocked` change `if r != menu.CloseCombat {` to `if true {`. Run step 7: `TestModalPrompt_ClosesWhenCombatStarts`, `TestModalPrompt_AMaskedDropSetsTheNextTypedLineAside`, `TestPromptFight_AFightDropsTheQuestionAndItsAnswerNeverRuns`, `TestButtons_AFightDropsTheQuestionAndTheDeckShowsTheFight` and both `world_secret_line_test.go` tests FAIL. Restore.
(c) In `clearPromptForRuleLocked` delete the `if !p.NonModal { return nil }` lines. Run step 7: `TestModalPrompt_SurvivesBusyOutOfAFight` FAILS (`busy closed a modal question out of a fight`). Restore.
(d) In `password.go` delete the three-line nil test. Run step 7: `TestEveryStartPromptCallChecksForNil` FAILS naming `internal/usercommands/password.go`, and `TestPromptFight_QuestionsAreRefusedInAFight/password` panics (nil pointer). Restore.
(e) In `StartPrompt` change `refusal.WhileFightingText(`do that`)` to `refusal.WhileFightingText(`ask that`)`. Run step 7: `TestStartPrompt_RefusedInAFight` and the three refusal subtests FAIL (`You can't do that while fighting.`). Restore.
(f) In `closeForRule` delete the `if line := menu.InterruptLine(r, ""); ... { ... }` block. Run step 7: the three drop tests and `TestStartPrompt_InAFightDropsAPromptThatOutlivedTheStart` FAIL on the break-off line. Restore.
(g) In `StartPrompt` delete `u.closeForRule(menu.CloseCombat)`. Run step 7: `TestStartPrompt_InAFightDropsAPromptThatOutlivedTheStart` FAILS (`the prompt is still open, so every answer would be refused`). Restore.
(h) In `StartPrompt` delete `u.DiscardSecretLine(false)`. Run step 7: the same test FAILS (`the drop under its own answer set the next line aside`). Restore.
(i) In `clearPromptForRuleLocked` change `if u.inputMasked {` to `if true {`. Run step 7: `TestNonModalPrompt_AnUnmaskedDropSetsNothingAside` FAILS. Restore.
(j) In `world.go` delete the K31 block (`if typed && user.DiscardSecretLine(...) { ... }`). Run step 7: `TestProcessInput_ALineTypedUnderADroppedPasswordIsSetAside` FAILS (`the secret never reached a command`). Restore. Then change its `!flags.Has(events.CmdButton)` to `true`: `TestProcessInput_AButtonPressAfterADroppedPasswordRuns` FAILS (`the press runs`). Restore.
(k) In `DiscardSecretLine` delete `u.secretLineAside = false`. Run step 7: `TestModalPrompt_AMaskedDropSetsTheNextTypedLineAside` (`a second line was set aside`), `TestModalPrompt_AButtonPressEndsTheSetAside` and `TestProcessInput_ALineTypedUnderADroppedPasswordIsSetAside` (`the next line runs as a command`) FAIL. Restore.
(l) In `SyncTextMask` change `masked := u.inputMaskedLocked() || u.secretLineAside` to `masked := u.inputMaskedLocked()`. Run step 7: `TestModalPrompt_AMaskedDropSetsTheNextTypedLineAside` FAILS (`the input unmasked before the line in flight arrived`). Restore and re-run step 7: `ok` nine times.

- [ ] **Step 9: Gate and commit**

Run: `gofmt -l internal/ modules/ *.go` (nothing), `bash tools/lint.sh` (`0 issues.`), `go test ./... -count=1 -p 2` (every package `ok`).

```bash
git add internal/users/userrecord.go internal/users/userrecord.menu.go internal/users/userrecord.textmask.go internal/users/prompt_interrupt_test.go world.go world_secret_line_test.go internal/prompt/prompt.go internal/usercommands/password.go internal/usercommands/picklock.go internal/usercommands/guild.go internal/usercommands/mail.go internal/usercommands/renameself.go internal/usercommands/deletecharacter.go internal/usercommands/character.go internal/usercommands/start.go internal/usercommands/admin.item.go internal/usercommands/admin.mudmail.go internal/usercommands/admin.room.exits.go internal/usercommands/admin.room.go internal/usercommands/admin.server.go internal/usercommands/admin.zone.go internal/behaviortree/portal_stake.go modules/auctions/auctions.go internal/usercommands/prompt_fight_test.go internal/guards/prompt_nil_check_guard_test.go modules/gmcp/gmcp.Buttons_test.go internal/buttons/state_test.go
git commit -F - <<'EOF'
feat(users): no questions in a fight (#779 plan 3c, owner ruling O1)

A command that would ask a question is refused in a fight with the
line every combat refusal says, "You can't do that while fighting.":
StartPrompt, the one door every question opens through, opens nothing
there and returns nil, and each of its 21 callers returns on nil. A
new guard holds every caller, present and future, to that test.

A fight starting now drops any open question, modal ones too, through
the close that already dropped a non-modal one: the player reads "You
break off as the fight begins.", the deck is sent again, and nothing
half answered runs. Typed play changes the same way on every client.
Picking a lock already on the keyring still works in a fight: it asks
nothing. Admin builder prompts follow the same rule. A prompt that
outlived a fight's start is dropped when its answer re-runs the command,
so it cannot refuse its answers for good.

Security (K31, decided without the owner, who is told): a fight that
drops a masked question (a password) sets the next typed line aside
unsent, with "You set that aside; nothing was sent.", and keeps the
input masked until then, so a half-typed password does not run as a
command or get said (`.` is say). (Superseded in build by b3fab11a5: a
button press runs and keeps the set-aside; see K31 for residual risk.)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 10: Guards 1, 2, 3, 4, 5, 6 and 9 for the combat state; the coverage table

This task reads, never redefines, the names of Tasks 1 to 9: `configs.Touch.CombatMoveOrder`, `actions.PlayerMoves`, `actions.PlayerMoveFor`, `actions.MoveAim` (`MoveAimFoe`, `MoveAimNamed`, `MoveAimItem`, `MoveAimNone`), `actions.MoveAvailable`, `actions.HostileTo`, `actions.IsHealingPotion`, `buttons.CellFlee`, `buttons.CellMove1` to `CellMove4`, `buttons.CellContext1` to `CellContext3`, `buttons.CellActing`, `buttons.Button.Plain`, `buttons.Top.Side`. Every test here runs against the real providers Tasks 6 to 8 register at init (Attack in `touch_attack.go`; Flee and the moves in `touch_combat.go`; the contextual cells and the acting cell in `touch_combat_context.go`); no probe stands in for them in a passing guard. It also reads Tasks 6 to 8's test helpers rather than writing its own (UNIFY): `fight` as Task 6 left it (its cleanup also ends the fight record, so this task does not touch `touch_interact_test.go`), `holdLoadedBow` and `forgetDeck` (Task 6), `foeHeldBy`, `castSpell` and `healingPotion` (Task 7), `makeHostile` (Task 8), and `combatTargetRef` and `actions.FirstHealingPotion` from production. The probes stay only in the can-fail tests, where a provider that misbehaves on purpose is the point.

**Facts this task leans on (read 2026-12-02 on master `d0f599ffd`):**

| Fact | Source |
|---|---|
| `walkScene` presses only level items under Interact: `if v.Item == nil \|\| v.Item.Opens \|\| v.Root != buttons.RoleInteract { return }` | `internal/usercommands/touch_interact_guard_test.go:240-242` |
| "a fight with two foes" adds Skeleton 101 and calls `fight`, which engages only the player on mob 100; no mob targets the player | `touch_interact_guard_test.go:51-54`; `touch_interact_test.go:52-59` |
| `addSkeleton` registers through `mobs.SetInstanceForTest`, which makes no combat phase machine (`SeedMobsForTest` makes one for seeded mobs only, so 100 has one, 101 does not) | `touch_interact_test.go:188-197`; `internal/mobs/test_helpers.go:57-66, 83-91` |
| `requireResolves` fails any verb it does not know (`t.Fatalf ... teach requireResolves`) | `touch_interact_guard_test.go:320-373` |
| `lineViolations` walks `buttons.Providers()`, presses each face that does not open, hides each ref the line names and requires the fresh line to drop it; `hideRef` knows `#`, `@`, `corpse!` and floor `!` refs only | `touch_interact_guard_test.go:908-967` |
| `Walk` gives a top-level command button the root of its slot (`lookup(uid, b.Id).slot`) and its home; `Visit.Press` presses against a fresh context | `internal/buttons/walk.go:31-55` |
| `providerButton` sets `Home: HomeShortcut` and a content id only for a shortcut cell, else `HomeFixed` and `RoleId`; it copies `face.Long`/`LongOpens` without reading `ctx.ScreenReader` | `internal/buttons/top.go:133-162` |
| `Press` resolves a role or shortcut only when `cellShown(ctx.State, slot)` (`currentFace`) | `internal/buttons/level.go:72-85, 270-295` |
| A level's Back exists from depth 2; `More` is `last+1 > ownedCells(deck)`, 11 on the upright phone | `level.go:169-173, 201, 248-250`; `level_test.go:317-327` |
| `Providers()` returns each provider wrapped in `plainLabels`, so a guard reads `Kind()`, never a concrete type; `RegisterForTest` replaces the slot's provider and restores it | `internal/buttons/provider.go:184-199, 254-280` |
| `homeRoots` skips `RootHome == HomeShortcut` and shortcut items with a listed kind | `internal/usercommands/button_home_guard_test.go:44-70` |
| The seeded Human (species 0) has no `BodyParts`, and `HasBodyPart` is false with no species: kick, trip, grapple and bash are never available to a fixture player; `fire` is, with a loaded ranged weapon (`Subtype == Shooting`) | `usercommands_test.go:327-336`; `internal/characters/anatomy.go:11-17`; `internal/actions/command_readiness.go:140-145`; `combat_reload.go:31-40`; `internal/items/items.go:213-219` |
| gmcp's fixture viewer (9722) fights the Grave Wight 721; the fixture seeds no species | `modules/gmcp/gmcp.Buttons_test.go:98-102`; `gmcp.RoomSight_test.go:22-63` |
| `costSides` registers an Attack probe; `costCases` holds the free top and a talk list; `fightSends` counts frames over ten rounds with an Attack probe | `modules/gmcp/gmcp.ButtonsCost_test.go:18-49, 170-197` |
| A potion heals through its conditions: `ItemSpec.ConditionIds`, `ConditionSpec.TickPool`/`TickPercent` | `internal/items/itemspec.go:271`; `internal/conditions/conditionspec.go:217-218` |
| Cooldowns run down by `Cooldowns.RoundTick`; the shared key is `actions.SpecialMoveCooldownTag`; Go default 5, shipped 4 | `internal/characters/cooldowns.go:11-18`; `internal/actions/special_move_cooldown.go:15`; `internal/configs/config.balance.combat.go:230-231`; `_datafiles/config.yaml:814` |
| At shapes `VisibleLabels` numbers figures in `aimFigures` order, players and creatures together ("Figure #1", "Figure #2"); Consider lists both (B40) | `internal/actions/visible_labels.go:26-50`; `touch_interact_guard_test.go:747-762` |
| `break` in a fight says "You break off combat." on `CategorySystem` | `internal/usercommands/break.go:15-17` |
| `FleeGate` needs combat, standing, not grappled, once a round; `BeginFlee` then moves the machine to Disengaging | `internal/actions/flee.go:51-71, 79-106` |
| Guard 2's row has `verb, home, plan, panel, typed`; a home is any non-empty string (never validated); a `plan` row fails only once a file named `touch-command-bar-<plan>-` or `.` sits in `plans/completed/` | `internal/guards/touch_coverage_guard_test.go:27-33, 88-99, 122-142` |
| Guards run from the repo root and decode `config.yaml` with `yaml.v2` into `configs.Config` | `internal/guards/testmain_test.go:41-66`; `tier5_bloom_buy_test.go:32-49` |
| Rhetoric verbs are the actionspec rows with `Skill: skills.Rhetoric`; `SpecFor` returns the zero spec for an unknown action | `internal/actionspec/action.go:111, 130-132, 144-146` |

**Files:**
- Create: `internal/usercommands/touch_combat_guard_test.go` (fixtures, guard 1's in-fight press-time half, guards 4 and 5 for Attack, Side held to Attack's long level on every scene, K30)
- Modify: `internal/usercommands/touch_interact_guard_test.go` (`touchScenes` 45-158; `walkScene` 215-248; `requireResolves` 320-373; `TestTouchGuard_ProvidersCheckTheirObjectAtPressTime` 930-940)
- Modify: `internal/usercommands/button_roundtrip_test.go` (`attackProbe`'s doc, 149)
- Modify: `internal/usercommands/button_home_guard_test.go` (`TestButtons_EachCommandHasOneHome` 84-98; new tests after 156)
- Create: `internal/guards/touch_combat_move_order_guard_test.go` (guard 3, 3c's part)
- Modify: `internal/guards/touch_coverage_guard_test.go` (new tests after 194)
- Modify: `internal/buttons/coverage.yaml` (the 22 `plan: "3c"` rows)
- Modify: `modules/gmcp/gmcp.ButtonsCost_test.go` (imports; `costSides` 175-197, armed with `armForFight`; `costCases` 166-173; new tests after 49)

`internal/buttons/context.md` names the guard files under "Callers"; Task 13 adds the two new files there and in `docs/README.md`.

- [ ] **Step 1: The fight fixtures and guard 1's widened walk**

The fight helpers below are thin: each job (a mob aimed at the player, a loaded bow, a carried healing potion, a cast, a calm mob) is Task 6, 7 or 8's helper, named in each doc comment.

Create `internal/usercommands/touch_combat_guard_test.go`:

```go
package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Guards 1, 4, 5 and 6 of the touch arc for the combat state (spec section
// 11; plan 3c Task 10), walking the real Attack and combat cells.

// combatCellKinds is each combat-state cell (plan 3c K1, K2, K11) and the
// shortcut kind its provider names: Flee is fixed (no kind), the moves are
// combat moves, the contextual slots contextual, the acting cell Cancel's.
var combatCellKinds = map[string]string{
	buttons.CellFlee:     ``,
	buttons.CellMove1:    `combat-move`,
	buttons.CellMove2:    `combat-move`,
	buttons.CellMove3:    `combat-move`,
	buttons.CellMove4:    `combat-move`,
	buttons.CellContext1: `contextual`,
	buttons.CellContext2: `contextual`,
	buttons.CellContext3: `contextual`,
	buttons.CellActing:   `cancel`,
}

// isWalkedRoot reports whether guard 1 presses the buttons under root:
// Interact's (plan 3a-2), Attack's and the combat cells' (plan 3c).
func isWalkedRoot(root string) bool {
	_, combat := combatCellKinds[root]
	return combat || root == buttons.RoleInteract || root == buttons.RoleAttack
}

// engageFoe makes mob id fight user: its own combat target is user, which
// is what "fighting you" means to Attack's tap, Taunt and the target pick
// (S11, K13). It is Task 7's foeHeldBy aimed at the player, which gives the
// mob a fresh combat phase machine (addSkeleton's mobs have none,
// SetInstanceForTest makes none: P4) and puts the old one back at cleanup.
func engageFoe(t *testing.T, user *users.UserRecord, id int) {
	t.Helper()
	foeHeldBy(t, id, state.ActorRef{UserId: user.UserId})
	require.Equal(t, user.UserId, mobs.GetInstance(id).Character.CurrentCombatTarget().UserId,
		"premise: mob %d fights the player", id)
}

// fightKit is the fight the combat cells read: the player fights the
// Skeleton (100), which fights back, with Task 6's loaded bow (fire, a move
// cell: a fixture player has no body parts, so fire is the one move it can
// do) and Task 7's healing potion carried (a contextual slot).
func fightKit(t *testing.T, u *users.UserRecord) {
	t.Helper()
	holdLoadedBow(t, u)
	require.True(t, actions.MoveAvailable(actions.NewUserActorInRoom(u, rooms.LoadRoom(u.Character.RoomId)), `fire`),
		"premise: a loaded bow makes fire a move")
	carry(t, u, healingPotion(t, "Mending Draught"))
	fight(t, u)
	engageFoe(t, u, 100)
}

// calmMob makes mob id not hostile to user (Task 8's makeHostile, off), so
// Attack's tap opens the pick instead of acting (K13).
func calmMob(t *testing.T, user *users.UserRecord, id int) {
	t.Helper()
	makeHostile(t, id, false)
	require.False(t, actions.HostileTo(mobs.GetInstance(id), user), "premise: mob %d is calm", id)
}

// topObject is what a top-level button's line must name (D17), read from
// the world as the deck reads it, since a top-level button carries no Ref:
// Attack's tap names the one creature seen at full sight that is hostile
// to the player (K13, actions.HostileTo; a shape is never the tap's
// target, R1); a fire cell names the fight's target in the form the cell
// sends it (combatTargetRef, K8); the potion slot names the first healing
// potion in quaff's order (actions.FirstHealingPotion, K10), as its key.
// Any other top-level line names nothing.
func topObject(t *testing.T, user *users.UserRecord, room *rooms.Room, line string) (ref, key string) {
	t.Helper()
	verb, _ := SplitInput(line)
	switch verb {
	case `attack`:
		var hostile []string
		for _, th := range actions.VisibleHere(user, room).Things {
			if th.Kind != actions.VisibleCreature || th.Sight != messaging.SightFull {
				continue
			}
			if m := mobOf(th.Ref); m != nil && actions.HostileTo(m, user) {
				hostile = append(hostile, th.Ref)
			}
		}
		require.Len(t, hostile, 1, "%q: Attack's tap acts only with one hostile creature seen clearly (K13)", line)
		return hostile[0], ``
	case `fire`:
		target, ok := combatTargetRef(user.Character.CurrentCombatTarget())
		require.True(t, ok, "%q: a fire cell shows only in a fight", line)
		return target, ``
	case `quaff`:
		itm, ok := actions.FirstHealingPotion(user.Character)
		require.True(t, ok, "%q: no healing potion is carried", line)
		return ``, itm.ShorthandId()
	}
	return ``, ``
}
```

`"strings"` is used by `hideHeldOrHere` (Step 1, below).

In `internal/usercommands/touch_interact_guard_test.go`:

(a) In `touchScenes`, replace the "a fight with two foes" scene (51-54) with these two scenes:

```go
	// Both Skeletons fight the player (plan 3c): Attack's tap opens the
	// target pick (K13), its long press Break off; Flee holds the T's first
	// cell. break runs last: it ends the fight.
	{name: "a fight with two foes", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		addSkeleton(t, r, 101)
		fight(t, u)
		engageFoe(t, u, 100)
		engageFoe(t, u, 101)
	}, offers: []string{"flee", "target #101"}, succeed: []string{"consider #101", "look #101", "break"}},
	// The combat cells' objects (plan 3c): fire names the fight's target
	// (K8), the potion slot a carried healing potion (K10), Cancel comes
	// forward while casting (K9). cancel runs first, so the potion is drunk
	// by a player no longer busy.
	{name: "a fight with a bow, a potion and a cast", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
		fightKit(t, u)
		castSpell(t, u)
	}, offers: []string{"flee", "fire #100", "break"}, succeed: []string{"cancel", "quaff !"}},
```

and replace the last scene, "a screen reader in the NPC room" (157), with this one (plan 3c, Task 8's T13 as reconciliation RC5 keeps it: on a screen reader Attack has no long press, its tap opens the pick, and the pick ends with a "Special attacks" item (O7), path step `moves`, which opens the moves level; with the bow, fire's item there opens a pick of its target, the third level):

```go
	// Folded (D30): Look's tap is the first item of its long level, so the
	// walk reaches "look" and the long level's "look #100" with no long press.
	// Attack has no long press either (plan 3c T13): its tap opens the pick,
	// whose last item, "Special attacks" (O7), opens them; with a bow,
	// fire picks its target there.
	{name: "a screen reader in the NPC room", sr: true, setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
		holdLoadedBow(t, u)
	}, offers: []string{"look #100", "attack #100", "fire #100"}, succeed: []string{"look"}},
```

Check first: the scene struct's `setup` may be nil for a scene with none (the old screen reader scene has none); this one now has one.

(b) In `walkScene` (215-248), replace the body of the `buttons.Walk` callback from `if sc.sr {` (237) to the end of the callback (246) with:

```go
		if v.Depth == buttons.MaxDepth && v.Level != nil {
			require.False(t, v.Button.Opens, "%s: guard 4, nothing at the third level opens a fourth", sc.name)
		}
		if v.Depth == 1 && v.Level != nil {
			require.Nil(t, v.Level.Back, "%s: guard 4, a first level's Back is the client's (P4)", sc.name)
		}
		if sc.sr {
			require.False(t, v.Button.Long, "%s: D30, no long press for a screen reader", sc.name)
		}
		if !isWalkedRoot(v.Root) {
			return
		}
		if v.Item == nil {
			// A top-level button that runs a line (Attack's tap, a combat
			// cell; plan 3c), pressed as the deck presses it. One that opens
			// is walked through its levels. A face whose line refuses (its
			// object gone or unseen) is skipped here; a scene that needs the
			// button lists its line in offers.
			if v.Button.Opens {
				return
			}
			if res := v.Press(false); res.OK {
				ref, key := topObject(t, user, room, res.Line)
				out = append(out, pressedLine{ref: ref, key: key, aria: v.Button.Aria, line: res.Line, dim: v.Button.Dim})
			}
			return
		}
		if v.Item.Opens {
			return
		}
		res := v.Press(false)
		require.True(t, res.OK, "%s: %q must press", sc.name, v.Item.Line)
		out = append(out, pressedLine{ref: v.Item.Ref, key: v.Item.Key, aria: v.Item.Aria, line: res.Line, path: v.Path, dim: v.Item.Dim, depth: v.Depth})
```

and replace its doc comment (215-217) with:

```go
// walkScene walks sc's deck and presses every button under Interact,
// Attack and the combat cells (plan 3c): each level item, and each
// top-level button that runs a line, returning the lines. The deck reports
// six characters a cell line, as the web client does (B24), so every label
// is shortened as a phone shows it. It holds guard 4's shape on every root:
// three levels at most, nothing at the third opening a fourth, Back from
// the second level and never on the first.
```

(c) In `requireResolves`, replace the `default:` branch (370-371) with:

```go
	// Plan 3c: Attack's and the combat cells' lines.
	case `attack`, `target`:
		require.Len(t, words, 1, "%q: one creature", l.line)
		require.NotEmpty(t, l.ref, "%q: its button names a creature", l.line)
		require.Equal(t, l.ref, resolveHere(user, room, rest), "%q must find what its button showed", l.line)
	case `quaff`:
		require.Equal(t, l.key, carriedRef(user, rest), "%q must find the potion its button showed", l.line)
		itm, _, ok := user.Character.FindItem(rest)
		require.True(t, ok && actions.IsHealingPotion(itm), "%q: the potion slot offers a healing potion (K10)", l.line)
	case `flee`, `break`, `cancel`:
		require.Empty(t, rest, "%q: no object", l.line)
	case `taunt`, `assist`:
		// Bare (the foe you fight; the leader), or one creature or player here.
		if rest != `` {
			require.Equal(t, l.ref, resolveHere(user, room, rest), "%q must find what its button showed", l.line)
		}
	default:
		mv, ok := actions.PlayerMoveFor(verb)
		if !ok {
			t.Fatalf("%q: guard 1 does not know how %s finds its object; teach requireResolves", l.line, verb)
		}
		switch mv.Aim {
		case actions.MoveAimFoe:
			// Bare in a fight (the game keeps the target, S6); out of one the
			// pick's creature (D21).
			if rest != `` {
				require.Equal(t, l.ref, resolveHere(user, room, rest), "%q must find what its button showed", l.line)
			}
		case actions.MoveAimNamed:
			require.NotEmpty(t, l.ref, "%q: a named move names its target (K8)", l.line)
			require.Equal(t, l.ref, resolveHere(user, room, rest), "%q must find what its button showed", l.line)
		case actions.MoveAimItem:
			require.Equal(t, l.key, carriedRef(user, rest), "%q must find the carried item its button showed", l.line)
		case actions.MoveAimNone:
			require.Empty(t, rest, "%q: no object", l.line)
		}
```

(d) Replace `TestTouchGuard_ProvidersCheckTheirObjectAtPressTime` and its doc (930-940) with:

```go
// The Line contract (provider.go): no registered provider runs a line at
// an object that has gone. Out of a fight Attack's tap is the one that
// presses: with the Skeleton the one hostile creature, it attacks #100.
// TheLineGuardCanFail proves the walk reaches a probe; the fight's half is
// TestTouchGuard_ProvidersCheckTheirObjectAtPressTimeInAFight.
func TestTouchGuard_ProvidersCheckTheirObjectAtPressTime(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	require.NotEmpty(t, buttons.Providers(), "premise: the real Interact and Attack are registered")
	bad, checked := lineViolations(t, interactCtx(user, room), hideRef(t, room))
	require.Equal(t, 1, checked, "premise: Attack's tap names the Skeleton")
	require.Empty(t, bad)
}
```

Append to `touch_combat_guard_test.go`:

```go
// hideHeldOrHere is hideRef for a fight's lines, which also name what the
// player carries (the potion slot, K10): a carried item leaves the pack;
// anything else goes as hideRef removes it.
func hideHeldOrHere(t *testing.T, user *users.UserRecord, room *rooms.Room) func(ref string) {
	here := hideRef(t, room)
	return func(ref string) {
		t.Helper()
		if itm, _, ok := user.Character.FindItem(ref); ok && strings.HasPrefix(ref, `!`) {
			require.True(t, user.Character.RemoveItem(itm), ref)
			return
		}
		here(ref)
	}
}

// The Line contract in a fight (plan 3c): fire's cell refuses once its
// target is gone (K8) and the potion slot once the potion is (K10).
func TestTouchGuard_ProvidersCheckTheirObjectAtPressTimeInAFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	fightKit(t, user)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateCombat, ctx.State, "premise")
	buttons.BuildTop(ctx) // the fight's first build settles its moves (K6)
	bad, checked := lineViolations(t, ctx, hideHeldOrHere(t, user, room))
	require.Equal(t, 2, checked, "premise: fire's target and the potion were each checked")
	require.Empty(t, bad)
}
```

In `internal/usercommands/button_roundtrip_test.go`, replace `attackProbe`'s doc (149) with:

```go
// attackProbe stands in for Attack in the can-fail tests only (its tap runs
// line whatever is here); the passing guards walk the real Attack (plan 3c).
```

- [ ] **Step 2: Guards 4 and 5 for Attack**

Append to `touch_combat_guard_test.go`:

```go
// openAttackLevel opens Attack's level through buttons.Open, as the client
// does (the tap's, or the long press's when long), and maps each item's
// line to its cell. (Task 8's attackLevel, in this package, reads the
// provider's LevelFace directly; this one reads the built Level and its
// cells.)
func openAttackLevel(t *testing.T, user *users.UserRecord, room *rooms.Room, seq int, long bool) (buttons.Level, map[string]int) {
	t.Helper()
	ctx := interactCtx(user, room)
	res := buttons.Open(ctx, buttons.RoleId(user.UserId, buttons.RoleAttack), seq, long)
	require.False(t, res.Reset, "premise: Attack's level opens")
	cells := map[string]int{}
	for _, b := range res.Level.Items {
		if p := buttons.Press(ctx.Fresh(), b.Id, false); p.OK {
			cells[p.Line] = b.Cell
		}
	}
	return res.Level, cells
}

// Guard 4 (spec: "the same item in the same cell when one creature is
// added"): a creature joining the fight moves no item of Attack's long
// level.
func TestTouchGuard_AttackKeepsEachMoveInItsCellWhenACreatureJoins(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	fightKit(t, user)
	castSpell(t, user)
	_, before := openAttackLevel(t, user, room, 1, true)
	for _, want := range []string{"fire #100", "break", "cancel"} {
		require.Contains(t, before, want, "premise: the long level offers %s", want)
	}
	addSkeleton(t, room, 101)
	engageFoe(t, user, 101)
	_, after := openAttackLevel(t, user, room, 2, true)
	for line, cell := range before {
		require.Equal(t, cell, after[line], "%s kept its cell when a foe joined", line)
	}
}

// Guard 4: the fight's target pick keeps every foe's cell when a foe joins
// and when one leaves (A7).
func TestTouchGuard_AttacksTargetPickKeepsItsCellsWhenAFoeComesOrGoes(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	addSkeleton(t, room, 101)
	fight(t, user)
	engageFoe(t, user, 100)
	engageFoe(t, user, 101)
	_, before := openAttackLevel(t, user, room, 1, false)
	require.Len(t, before, 2, "premise: two foes, the tap opens the pick (K13)")
	require.Contains(t, before, "target #101")
	addSkeleton(t, room, 102)
	engageFoe(t, user, 102)
	_, after := openAttackLevel(t, user, room, 3, false)
	require.Len(t, after, 3, "premise: the third foe is offered")
	for line, cell := range before {
		require.Equal(t, cell, after[line], "%s kept its cell when a foe joined", line)
	}
	room.RemoveMob(101)
	_, gone := openAttackLevel(t, user, room, 5, false)
	require.Len(t, gone, 2, "premise: two foes again")
	require.NotContains(t, gone, "target #101")
	for line, cell := range gone {
		require.Equal(t, after[line], cell, "%s kept its cell when a foe left", line)
	}
}

// Guard 4, More (A6): Attack's pick pages as any level does: twelve
// creatures run past the eleven cells beside Back, eleven fit.
func TestTouchGuard_AttacksPickPagesLikeAnyLevel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	calmMob(t, user, 100)
	for id := 101; id <= 111; id++ {
		addSkeleton(t, room, id)
	}
	lv, lines := openAttackLevel(t, user, room, 1, false)
	require.Len(t, lines, 12, "premise: twelve creatures and no player (K15, R1: at full sight a player is never listed)")
	require.True(t, lv.More, "twelve items run past the eleven cells beside Back (B6)")
	last := lv.Items[len(lv.Items)-1] // sorted by cell
	var lastRef string
	for line, cell := range lines {
		if cell == last.Cell {
			_, lastRef = SplitInput(line)
		}
	}
	m := mobOf(lastRef)
	require.NotNil(t, m, "premise: the last cell holds a creature, %q", lastRef)
	room.RemoveMob(m.InstanceId)
	lv, lines = openAttackLevel(t, user, room, 3, false)
	require.Len(t, lines, 11, "premise: eleven creatures")
	require.False(t, lv.More, "eleven fit")
}

// Guard 5 for Attack (plan 3c): a hidden creature, one in the dark, and a
// hidden foe are never the tap's target, never a pick's item, and never
// named by a combat cell (fire refuses an unseen target, K8).
func TestTouchGuard_AttackNeverAimsAtWhatCannotBeSeen(t *testing.T) {
	for _, sc := range []struct {
		name  string
		setup func(t *testing.T, user *users.UserRecord, room *rooms.Room)
	}{
		{"a hidden creature", func(t *testing.T, _ *users.UserRecord, _ *rooms.Room) {
			concealChar(t, &mobOf("#100").Character)
		}},
		{"a creature in the dark", func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
			setLamp(t, u, r, 0, messaging.SightNone)
		}},
		{"a hidden foe in a fight", func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
			fightKit(t, u)
			concealChar(t, &mobOf("#100").Character)
		}},
	} {
		t.Run(sc.name, func(t *testing.T) {
			t.Cleanup(seedAllRegistries())
			user, room := getTestUserAndRoom(t)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			require.True(t, actions.HostileTo(mobOf("#100"), user), "premise: seen, the Skeleton is the tap's target")
			sc.setup(t, user, room)
			walked := 0
			buttons.Walk(interactCtx(user, room), func(v buttons.Visit) {
				if !isWalkedRoot(v.Root) || v.Root == buttons.RoleInteract {
					return
				}
				walked++
				if v.Item != nil {
					require.NotEqual(t, `#100`, v.Item.Ref, "%s: %s offers the unseen Skeleton", sc.name, v.Root)
					if v.Item.Opens {
						return
					}
				}
				if res := v.Press(false); res.OK {
					require.False(t, namesRef(res.Line, `#100`), "%s: %s runs %q", sc.name, v.Root, res.Line)
				}
			})
			require.Positive(t, walked, "premise: Attack is on the deck")
		})
	}
}

// Guard 5, B40 for Attack (drafter decision D3, reconciliation RC1): at
// shapes Attack's pick lists the figures Consider lists, a player and a
// creature alike, under the same "Figure #N" labels (Bobrick, @2, is Figure
// #1 and the Skeleton Figure #2, as Task 8's
// TestAttack_AShapeIsListedByItsShapeLabel pins them), so the deck does not
// tell which figure is a player; no label or aria names anyone.
func TestTouchGuard_AttackAtShapesDoesNotTellAPlayerFromACreature(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	calmMob(t, user, 100) // the tap opens the pick (a shape is never its target anyway, R1)
	setLamp(t, user, room, 30, messaging.SightShapes)
	lv, lines := openAttackLevel(t, user, room, 1, false)
	require.Contains(t, lines, "attack @2", "a player shape's line is the ref typing would send (K15)")
	require.Contains(t, lines, "attack #100")
	var labels []string
	for _, b := range lv.Items {
		labels = append(labels, b.Label)
		for _, name := range []string{"Skeleton", "Bobrick"} {
			require.NotContains(t, b.Label+" "+b.Aria, name, "a shape is named")
		}
	}
	var consider []string
	for _, it := range interactItems(t, user, room, "consider") {
		consider = append(consider, it.Label)
	}
	require.ElementsMatch(t, []string{"Figure #1", "Figure #2"}, labels, "the labels Task 8 pins")
	require.ElementsMatch(t, consider, labels, "Attack lists the figures Consider lists (B40)")
}
```

`buttons.Walk` visits `BuildTop(ctx).Top` only (`walk.go:33`), so the walks above never see `Top.Side` (K30). Append to `touch_combat_guard_test.go` the check that holds each Side button to Attack's long level on every guard scene, through Task 8's `requireSideIsLongLevel`:

```go
// K30: guards 1, 5 and 6 walk Attack's long level, never Top.Side. Each
// Side special attack presses or opens as that level's item for the same
// move, on every guard scene that carries one (the screen reader's, with a
// bow, carries fire), so Side stands under the same guards.
func TestTouchGuard_SideIsAttacksLongLevelInEveryScene(t *testing.T) {
	checked := 0
	for _, sc := range touchScenes {
		t.Run(sc.name, func(t *testing.T) {
			t.Cleanup(seedAllRegistries())
			user, room := getTestUserAndRoom(t)
			t.Cleanup(func() { buttons.Forget(user.UserId) })
			if sc.setup != nil {
				sc.setup(t, user, room)
			}
			n, _ := requireSideIsLongLevel(t, user, room)
			checked += n
		})
	}
	require.Positive(t, checked, "premise: a guard scene carries a special attack in Side")
}
```

(The fight scenes carry no Side (K29); the scenes with no bow and no species have no move. If the screen reader scene's Side is empty, check that the test binary's `Touch.CombatMoveOrder` default names `fire` (Task 1), and fix the scene's setup, never drop the premise.)

Guard 5's general walk (`TestTouchGuard_WhatCannotBeSeenYieldsNoButton`, `deckWords`) now covers Attack with no change: `walkScene` presses Attack's tap and items (Step 1 b), and `deckWords` walks every root, so the "an NPC seen as a shape" scene already refuses "Skeleton" in any Attack label or aria.

- [ ] **Step 3: Guard 6 for the combat state**

In `internal/usercommands/button_home_guard_test.go`, replace `TestButtons_EachCommandHasOneHome` and its doc (84-98) with:

```go
// Guard 6 (R16, spec section 11): each command function is reachable under
// exactly one top-level fixed button's tree. The T is one tree (go). Attack
// is the real provider (plan 3c): its tap attacks the one hostile creature.
func TestButtons_EachCommandHasOneHome(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	roots := homeRoots(ctx)
	require.Equal(t, map[string]bool{buttons.RootT: true}, roots[`go`], "premise: the T was walked as one tree")
	require.Equal(t, map[string]bool{buttons.RoleInteract: true}, roots[`look`])
	require.Equal(t, map[string]bool{buttons.RoleAttack: true}, roots[`attack`])
	require.Empty(t, oneHomeViolations(roots))
}
```

Append after `TestButtons_ShortcutKindsAreTheClosedList` (156):

```go
// Guard 6 in a fight (plan 3c): target, the moves, Break off and Cancel
// each have one fixed home, Attack's tree; Flee's is its own cell
// ("Combat: Flee"); stomp, knee and tailsweep have no button (K4). The
// combat cells that bring them forward are shortcuts, which the walk skips.
func TestButtons_EachCommandHasOneHomeInAFight(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	fightKit(t, user)
	castSpell(t, user)
	addSkeleton(t, room, 101)
	engageFoe(t, user, 101) // two foes: the tap opens the target pick
	roots := homeRoots(interactCtx(user, room))
	for cmd, root := range map[string]string{`target`: buttons.RoleAttack, `fire`: buttons.RoleAttack,
		`break`: buttons.RoleAttack, `cancel`: buttons.RoleAttack, `flee`: buttons.CellFlee} {
		require.Equal(t, map[string]bool{root: true}, roots[cmd], "%s has one fixed home", cmd)
	}
	for _, variant := range []string{`stomp`, `knee`, `tailsweep`} {
		require.NotContains(t, roots, variant, "%s is Kick's or Trip's, never a button (K4)", variant)
	}
	require.Empty(t, oneHomeViolations(roots))
}

// Guard 6, the closed list in a fight (R16, plan 3c K2): every combat cell
// shown is a shortcut whose provider names its kind from ShortcutKinds,
// except Flee, a fixed button with no kind; every combat cell's provider is
// registered with that kind, shown or not.
func TestButtons_CombatCellsAreShortcutsButFlee(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	fightKit(t, user)
	castSpell(t, user)
	providers := buttons.Providers()
	for slot, kind := range combatCellKinds {
		p := providers[slot]
		require.NotNil(t, p, "%s has a provider", slot)
		require.Equal(t, kind, p.Kind(), "%s's kind", slot)
		if kind != `` {
			require.True(t, buttons.ShortcutKinds[kind], "%s: %q is on the closed list", slot, kind)
		}
	}
	seen := map[string]bool{}
	buttons.Walk(interactCtx(user, room), func(v buttons.Visit) {
		if _, combat := combatCellKinds[v.Root]; !combat || v.Level != nil {
			return
		}
		seen[v.Root] = true
		want := buttons.HomeShortcut
		if v.Root == buttons.CellFlee {
			want = buttons.HomeFixed
		}
		require.Equal(t, want, v.RootHome, "%s's home", v.Root)
	})
	for _, slot := range []string{buttons.CellFlee, buttons.CellMove1, buttons.CellContext1, buttons.CellContext2} {
		require.True(t, seen[slot], "premise: %s shows (Flee; fire; Cancel and the potion, K9)", slot)
	}
}

// Guard 6, plan 3c K11: out of a fight, while the player casts in a room
// with no other exits, Cancel comes forward in the acting cell as a cancel
// shortcut, and its one fixed home is still Attack's long level.
func TestButtons_CancelHasOneHomeWhileActing(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	t.Cleanup(func() { buttons.Forget(user.UserId) })
	castSpell(t, user)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateFree, ctx.State, "premise: casting is the free state")
	acting := false
	buttons.Walk(ctx, func(v buttons.Visit) {
		if v.Root == buttons.CellActing && v.Level == nil {
			acting = true
			require.Equal(t, buttons.HomeShortcut, v.RootHome)
		}
	})
	require.True(t, acting, "premise: room 1's only exit is north, a T exit, so the acting cell shows (K11)")
	roots := homeRoots(interactCtx(user, room))
	require.Equal(t, map[string]bool{buttons.RoleAttack: true}, roots[`cancel`])
	require.Empty(t, oneHomeViolations(roots))
}
```

- [ ] **Step 4: (Withdrawn by O1.)**

The choice guard for a question asked mid-fight is gone with the kept Flee: no question opens in a fight. Task 9 owns every no-questions-in-a-fight test, its deck guard (`modules/gmcp` `TestButtons_AFightDropsTheQuestionAndTheDeckShowsTheFight`) included. The step number stays so later steps keep theirs.

- [ ] **Step 5: Guard 3, 3c's part: the combat move order**

Create `internal/guards/touch_combat_move_order_guard_test.go`:

```go
package guards

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/actionspec"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
)

// shippedCombatMoveOrder decodes Touch.CombatMoveOrder from config.yaml as
// shipped (a test binary runs on the Go defaults), and whether the key is
// there at all. It lives here, not in internal/configs, because the check
// reads actions, which imports configs.
func shippedCombatMoveOrder(t *testing.T) ([]string, bool) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "_datafiles", "config.yaml"))
	require.NoError(t, err)
	var cfg configs.Config
	require.NoError(t, yaml.Unmarshal(data, &cfg))
	var raw struct {
		Touch map[string]any `yaml:"Touch"`
	}
	require.NoError(t, yaml.Unmarshal(data, &raw))
	_, present := raw.Touch["CombatMoveOrder"]
	return cfg.Touch.CombatMoveOrder, present
}

// moveOrderProblems is spec guard 3's combat half (plan 3c K16): the order
// names each verb once, no Rhetoric verb (D13: Rhetoric lives in Cast), only
// verbs in actions.PlayerMoves, and no move that needs an item, which is
// never a combat slot (K8).
func moveOrderProblems(order []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, verb := range order {
		if seen[verb] {
			out = append(out, fmt.Sprintf(`%q is listed twice`, verb))
			continue
		}
		seen[verb] = true
		if actionspec.SpecFor(actionspec.Action(verb)).Skill == skills.Rhetoric {
			out = append(out, fmt.Sprintf(`%q is a Rhetoric verb: its home is Cast > Rhetoric, never a combat slot (D13)`, verb))
			continue
		}
		mv, ok := actions.PlayerMoveFor(verb)
		switch {
		case !ok:
			out = append(out, fmt.Sprintf(`%q is not in actions.PlayerMoves`, verb))
		case mv.Aim == actions.MoveAimItem:
			out = append(out, fmt.Sprintf(`%q needs an item and is never a combat slot (K8)`, verb))
		}
	}
	return out
}

// Guard 3 (spec section 11): the shipped Touch.CombatMoveOrder holds only
// player moves a combat slot can show.
func TestTouchCombatMoveOrder_HoldsOnlyPlayerMoves(t *testing.T) {
	order, present := shippedCombatMoveOrder(t)
	require.True(t, present, "Touch.CombatMoveOrder must be in config.yaml: an absent key runs on its Go default")
	require.NotEmpty(t, order)
	require.Empty(t, moveOrderProblems(order))
}

// Guard 3 can fail: a Rhetoric verb, an unknown verb, a repeat and an item
// move are each named.
func TestTouchCombatMoveOrder_CanFail(t *testing.T) {
	require.Equal(t, []string{
		`"taunt" is a Rhetoric verb: its home is Cast > Rhetoric, never a combat slot (D13)`,
		`"zzslap" is not in actions.PlayerMoves`,
		`"kick" is listed twice`,
		`"throw" needs an item and is never a combat slot (K8)`,
	}, moveOrderProblems([]string{`taunt`, `zzslap`, `kick`, `kick`, `throw`}))
}
```

(This is guard 3's config half, and its only copy (reconciliation RC2): Task 2 holds the table half only, `TestPlayerMoves_AreFightingPlayerCommandsAndNoRhetoric` in `internal/usercommands/player_moves_guard_test.go`, and no Go-default copy of this check. No test in `internal/actions` can be this one, since the test binary loads Go defaults and `internal/configs` cannot import `actions`. Task 1's `TestTouch_ShippedOrderIsTheDefault` stays beside it: that one checks the key decodes and equals the Go default, this one what it may hold.)

- [ ] **Step 6: Guard 9 for the combat state**

In `modules/gmcp/gmcp.ButtonsCost_test.go`, add to the imports `"github.com/GoMudEngine/GoMud/internal/actions"`, `"github.com/GoMudEngine/GoMud/internal/characters"`, `"github.com/GoMudEngine/GoMud/internal/conditions"`, `"github.com/GoMudEngine/GoMud/internal/configs"`, `"github.com/GoMudEngine/GoMud/internal/items"`.

After `TestButtonsWatch_TheSendBoundCanFail` (49), add:

```go
// armForFight gives u what guard 9's fight reads into the combat cells
// (plan 3c), and what its free top reads into Top.Side: a loaded bow, so
// fire is a move (K5, K8; the fixture seeds no species, so no melee move is
// available), and a healing potion, so a contextual slot is filled (K10),
// its condition seeded as actions.IsHealingPotion reads it. (usercommands' fightKit is the same
// fixture; a test helper cannot cross packages.)
func armForFight(t *testing.T, u *users.UserRecord) {
	t.Helper()
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		9301: {ConditionId: 9301, Name: "Test Mending", RoundInterval: 1, TriggerCount: 3, TickPool: "health", TickPercent: 5}}))
	orig := u.Character.Equipment.Weapon
	u.Character.Equipment.Weapon = items.Item{ItemId: 999983, UUID: items.NewItemUUID(), Loaded: true,
		Spec: &items.ItemSpec{ItemId: 999983, Name: "Short Bow", Type: items.Weapon, Subtype: items.Shooting, Hands: 2, AmmoTag: "arrow"}}
	t.Cleanup(func() { u.Character.Equipment.Weapon = orig })
	potion := items.Item{ItemId: 999984, UUID: items.NewItemUUID(),
		Spec: &items.ItemSpec{ItemId: 999984, Name: "Mending Draught", Type: items.Potion, Subtype: items.Drinkable, ConditionIds: []int{9301}}}
	require.True(t, u.Character.StoreItem(potion), "premise: the potion is carried")
	t.Cleanup(func() { u.Character.RemoveItem(potion) })
}

// realFightSends counts the Char.Buttons frames over ten rounds of a fight
// with the real providers (plan 3c). In round usedAt (0 for never) a move
// is used: the shared cooldown is written as ClaimSpecialMove writes it, for
// Balance.SpecialMoveCooldown rounds, and runs down one a round, as the
// round tick does (Cooldowns.RoundTick).
func realFightSends(t *testing.T, usedAt int) int {
	t.Helper()
	viewer, _ := deckViewer(t, 60)
	armForFight(t, viewer)
	startDeckFight(t, viewer)
	cooldown := int(configs.GetBalanceConfig().SpecialMoveCooldown)
	require.LessOrEqual(t, cooldown, 6, "premise: the cooldown ends inside ten rounds")
	sends := 0
	for round := 1; round <= 10; round++ {
		if round == usedAt {
			viewer.Character.Cooldowns = characters.Cooldowns{actions.SpecialMoveCooldownTag: cooldown}
		}
		buttonsWatchHandler(events.NewRound{RoundNumber: uint64(round)})
		sends += len(drainFrames(viewer.UserId)[`Char.Buttons`])
		viewer.Character.Cooldowns.RoundTick()
	}
	return sends
}

// Guard 9 and P19 with the real providers: a fight in which a move is used
// once sends three times in ten rounds: the first round, the moves dimming
// as the shared cooldown starts, the moves coming back (K7).
func TestButtonsWatch_ARealFightSendsAtMostThreeTimesInTenRounds(t *testing.T) {
	sends := realFightSends(t, 3)
	require.LessOrEqual(t, sends, 3)
	require.Equal(t, 3, sends, "premise: each change of dim is one send")
}

// Guard 9: idle fight rounds send nothing after the first.
func TestButtonsWatch_IdleFightRoundsSendNothing(t *testing.T) {
	require.Equal(t, 1, realFightSends(t, 0))
}

// fightCostSides is guard 9's fixture in the combat state (plan 3c): a
// fight with the real Attack, Flee, a move (fire), the contextual slots and
// the real Interact, on a deck reporting six characters a cell line. The
// check is costSides's.
func fightCostSides(t *testing.T) (check, build func()) {
	t.Helper()
	viewer, room := deckViewer(t, 60)
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	armForFight(t, viewer)
	startDeckFight(t, viewer)
	top := buttons.BuildTop(buttons.NewContext(viewer, room))
	require.Equal(t, buttons.StateCombat, top.State, "premise")
	cells := map[int]bool{}
	for _, b := range top.Top {
		cells[b.Cell] = true
	}
	for _, slot := range []string{buttons.CellFlee, buttons.CellMove1, buttons.CellContext1, buttons.RoleAttack} {
		idx, ok := buttons.CellIndex(testDeck, slot)
		require.True(t, ok && cells[idx], "premise: %s shows", slot)
	}
	check = func() { roomExitsDue(viewer) }
	build = func() {
		_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
	}
	return check, build
}
```

Replace `costCases` and its doc (166-173) with:

```go
// costCases are guard 9's round builds measured against the Room.Info
// check: the free top with the real Interact and Attack, a talk list (plan
// 3f), and a fight with the real combat cells (plan 3c). The two cost tests
// keep their names, so CI's "Buttons cost timing" step (its -run pattern
// names the timing test) runs every case.
var costCases = map[string]func(t *testing.T) (check, build func()){
	"the free top":      costSides,
	"a talk list of 14": talkCostSides,
	"a fight":           fightCostSides,
}
```

Replace `costSides` and its doc (175-197) with:

```go
// costSides sets up guard 9's fixture: the real Interact and Attack (Attack
// reads VisibleHere and HostileTo for its tap and dim, D20) and, armed as
// the fight is (armForFight: a loaded bow, so fire is a move), the special
// attacks out of a fight in Top.Side with the Attack scan they read (K29,
// K30). It returns the Room.Info watcher's check and the per-round
// Char.Buttons build as one-op closures. roomExitsDue only reads the last
// sent record, so each call of the check is the same work.
func costSides(t *testing.T) (check, build func()) {
	t.Helper()
	viewer, room := deckViewer(t, 60)
	// A deck that reports six characters a cell line, so every face label is
	// shortened each round as the client's would be (owner 2026-11-28:
	// allocations at 2x, time at 4x).
	connections.UpdateClientSettings(viewer.ConnectionId(), func(cs *connections.ClientSettings) { cs.Deck.CellChars = 6 })
	armForFight(t, viewer)
	top := buttons.BuildTop(buttons.NewContext(viewer, room))
	require.Equal(t, buttons.StateFree, top.State, "premise")
	require.NotEmpty(t, top.Side, "premise: the free top carries the special attacks in Side")
	check = func() { roomExitsDue(viewer) }
	build = func() {
		_ = buttons.Signature(buttons.BuildTop(buttons.NewContext(viewer, room)))
	}
	return check, build
}
```

- [ ] **Step 7: Guard 2: the coverage table**

In `internal/buttons/coverage.yaml`, delete the line `    plan: "3c"` from each of the 22 rows below (each row is unique by its `verb:` line; edit one row per Edit call, old text the row's three lines), and change three homes (K4):

| Verb | Home line after the edit |
|---|---|
| attack | `    home: "Attack"` (unchanged) |
| bash, cocoon, drain, fire, gore, grapple, kick, maul, pounce, rake, throttle, throw, trip, venom-coat | `    home: "Attack > special moves"` (unchanged) |
| break | `    home: "Attack > Break off"` (unchanged) |
| cancel | `    home: "Attack > Cancel"` (unchanged) |
| flee | `    home: "Combat: Flee"` (unchanged) |
| knee | `    home: "Attack > special moves (Kick)"` |
| stomp | `    home: "Attack > special moves (Kick)"` |
| tailsweep | `    home: "Attack > special moves (Trip)"` |
| target | `    home: "Attack (in a fight the pick switches the target, D20)"` (unchanged) |

For example, the knee row's edit is old:

```yaml
  - verb: knee
    home: "Attack > special moves"
    plan: "3c"
```

new:

```yaml
  - verb: knee
    home: "Attack > special moves (Kick)"
```

Then confirm none is left:

```bash
cd C:/tmp/dogmud-touch-3c
grep -c 'plan: "3c"' internal/buttons/coverage.yaml
```

Expected: `0` (and exit status 1, which is `grep -c` finding nothing; run it on its own line, never in an `&&` chain).

Guard 2 fails a pending row only once a file named `touch-command-bar-3c-...` sits in `plans/completed/` (`touchPlanCompleted`, 91-99), and that happens at the end of day after the merge (`dogmud-end-of-day`), so a row left pending would pass this branch's CI and break master on the archive commit. In `internal/guards/touch_coverage_guard_test.go`, after `TestTouchCoverage_CanFail` (194), add the check that fails in the plan's own branch:

```go
// touchPlansBuilt are the touch plans whose branch built the homes their
// rows wait on: no row may still wait on one. Guard 2's pending check fires
// only once a plan's file is archived in plans/completed, which the end of
// day does after the merge; this list fails in the plan's own branch, so a
// row left pending never reaches master. Each touch plan's guard task adds
// its plan here (3c: plan 3c Task 10).
var touchPlansBuilt = []string{`3a-2`, `3f`, `3c`}

// builtPlanRows names each row still waiting on a plan in built.
func builtPlanRows(rows []touchCoverageRow, built []string) []string {
	var out []string
	for _, r := range rows {
		if r.Plan != `` && slices.Contains(built, r.Plan) {
			out = append(out, fmt.Sprintf(`%q still waits on plan %s, which built it: drop its plan`, strings.TrimSpace(r.Verb), r.Plan))
		}
	}
	return out
}

// No row waits on a plan this branch or an earlier one built.
func TestTouchCoverage_NoRowWaitsOnABuiltPlan(t *testing.T) {
	require.Empty(t, builtPlanRows(loadTouchCoverage(t), touchPlansBuilt))
}

// The built-plan check can fail: a row still on a built plan is named, one
// on a plan still to come is not.
func TestTouchCoverage_NoRowWaitsOnABuiltPlanCanFail(t *testing.T) {
	require.Equal(t, []string{`"flee" still waits on plan 3c, which built it: drop its plan`},
		builtPlanRows([]touchCoverageRow{
			{Verb: `flee`, Home: `Combat: Flee`, Plan: `3c`},
			{Verb: `assist`, Home: `More > People > Assist`, Plan: `3b`},
		}, []string{`3c`}))
}
```

(`fmt`, `slices` and `strings` are already imported, 3-9.)

- [ ] **Step 8: Run them**

```bash
cd C:/tmp/dogmud-touch-3c
go test ./internal/usercommands/ -run 'TestTouchGuard_|TestButtons_' -count=1
go test ./internal/guards/ -run 'TestTouchCombatMoveOrder_|TestTouchCoverage_' -count=1
go test ./modules/gmcp/ -run 'TestButtonsWatch_' -count=1 -v
go test -run "^TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck$" -count=1 -timeout 300s ./modules/gmcp/
```

Expected: PASS. The `-v` log shows each cost subtest's allocation and byte ratios, "a fight" among them; copy the three ratio pairs to the scratchpad for the PR body (Task 15). The last command (CI's timing step, `.github/actions/codegen-and-test/action.yml`) runs all three subtests.

P1 and P2 below are settled (reconciliations RC1 and RC5): Task 8 lists every shape as Consider does and gives a screen reader no long press. If `TestTouchGuard_AttackAtShapesDoesNotTellAPlayerFromACreature` or the "a screen reader in the NPC room" scene fails, Task 8's code has drifted from those rulings: fix it there, never the guard. If a fight cost subtest fails its 2x allocation bound, the Memo of K20 is not holding the combat plan to one computation a round: fix it in Tasks 5 to 7's code, never by widening the bound (owner 2026-11-28).

- [ ] **Step 9: Sabotage**

Each step breaks production (or the shipped data) and names the test that must go red; restore the exact line afterwards.

1. Guard 1, both foes engaged: in the "a fight with two foes" scene, delete `engageFoe(t, u, 101)`. Run `go test ./internal/usercommands/ -run 'TestTouchGuard_EveryInteractButtonRoundTrips/a_fight_with_two_foes' -count=1`: expect FAIL at "premise: a button runs \"target #101\"" (one foe: the tap opens the moves level, P26). Restore.
2. Guard 1, a combat line names its object: in `internal/usercommands/touch_attack.go`, where the fight's target pick builds each item's `Line` from the foe's ref, use the first foe's ref for every item. Run the same test: expect FAIL in `requireResolves` at "\"target #100\" must find what its button showed" for the second foe's item. Restore.
3. Guard 1, the widened walk reaches the top: in `walkScene`, change `if !isWalkedRoot(v.Root) {` to `if v.Root != buttons.RoleInteract {` (the old filter). Run `go test ./internal/usercommands/ -run 'TestTouchGuard_EveryInteractButtonRoundTrips' -count=1`: expect FAIL at "premise: a button runs \"flee\"" in both fight scenes. Restore. (A test edit, shown red to prove the scenes' offers depend on the widening.)
4. Guard 1, press time in a fight: in `touch_combat.go`'s `foeLine` (the fire cell's line), change `if !ok || !ctx.Fresh().Visible().Sees(ref, messaging.SightFull) {` to `if !ok {` (the `fire #<id>` line whenever the fight has a target). Run `go test ./internal/usercommands/ -run 'TestTouchGuard_ProvidersCheckTheirObjectAtPressTimeInAFight' -count=1`: expect FAIL, `bad` naming the fire cell. Restore. Then make `planContext` in `touch_combat_context.go` keep a slot whose key no longer ranks (a potion no longer carried stays in its slot instead of dropping from the plan): expect `TestCombat_ASlotKeepsItsContent`, `TestCombat_OneSwapAFight`, `TestCombat_AssistOnlyWithAutoAttackOff` and `TestCombat_ThePotionSlotQuaffsTheItemItShows` to FAIL (seen in build, 2b2611b94; the press-time guard stays green because the walk never removes a carried potion). Restore. (The `holds(ctx)` check in `potionCandidate`'s line function is defence in depth: a press rebuilds the plan from a fresh context, so deleting that check turns nothing red today and is not a sabotage target.)
5. Guard 3: in `_datafiles/config.yaml`, append `taunt` to `Touch.CombatMoveOrder`. Run `go test ./internal/guards/ -run 'TestTouchCombatMoveOrder_HoldsOnlyPlayerMoves' -count=1`: expect FAIL naming "\"taunt\" is a Rhetoric verb". Restore the exact line.
6. Guard 4, cells kept: in `internal/buttons/level.go`, `assignCells`, change `if c, ok := memo[itemKey(it)]; ok && !used[c] {` to `if c, ok := memo[itemKey(it)]; false && ok && !used[c] {`. Run `go test ./internal/usercommands/ -run 'TestTouchGuard_AttacksTargetPickKeepsItsCells' -count=1`: expect FAIL at "kept its cell when a foe left" (the removal shifts the later foe). Restore.
7. Guard 4, Back: in `level.go`, `buildLevel`, change `if d.depth() >= 2 {` to `if d.depth() >= 1 {`. Run `go test ./internal/usercommands/ -run 'TestTouchGuard_EveryInteractButtonRoundTrips' -count=1`: expect FAIL at "a first level's Back is the client's (P4)". Restore.
8. Guard 5, an unseen foe: in `touch_combat.go`'s `foeLine`, change `if !ok || !ctx.Fresh().Visible().Sees(ref, messaging.SightFull) {` to `if !ok {` (the sight check gone; `Sees` is "found and `th.Sight <= need`", `visible_here.go:67-70`, so no weaker sight level would let a concealed foe through, since a concealed mob is not in the list at all). The hidden foe is still in the room, so this isolates the sight half from sabotage 4's "gone" half. Run `go test ./internal/usercommands/ -run 'TestTouchGuard_AttackNeverAimsAtWhatCannotBeSeen/a_hidden_foe' -count=1`: expect FAIL at "runs \"fire #100\"". Restore.
9. Guard 5, B40: in `touch_attack.go`'s `newAttackScan`, change `case th.Shape():` to `case th.Shape() && th.Kind == actions.VisibleCreature:` (a player shape skipped, as at full sight). Run `go test ./internal/usercommands/ -run 'TestTouchGuard_AttackAtShapesDoesNotTellAPlayerFromACreature' -count=1`: expect FAIL at `"attack @2"` (one figure, labelled "Figure #2"). Restore.
10. Guard 6: in `touch_attack.go`, append `buttons.Item{Label: "Flee", Line: "flee"}` to Attack's long level. Run `go test ./internal/usercommands/ -run 'TestButtons_EachCommandHasOneHomeInAFight' -count=1`: expect FAIL at "flee has one fixed home" (`attack` and `flee`). Restore. Then in `touch_combat.go`, give the Flee provider `Kind()` the value `"combat-move"`: expect `init` to panic at `buttons.Register` (Flee's cell is a fixed cell, `checkProvider`), or, if Task 5 lets it register, `TestButtons_CombatCellsAreShortcutsButFlee` to FAIL at "flee's kind". Restore.
11. Guard 9, sends: in `touch_combat.go`, in a move cell's `Face`, append the remaining cooldown to the `Key`: `+ strconv.Itoa(ctx.User.Character.GetCooldown(actions.SpecialMoveCooldownTag))`. Run `go test ./modules/gmcp/ -run 'TestButtonsWatch_ARealFightSendsAtMostThreeTimesInTenRounds' -count=1`: expect FAIL (each cooling round is a new id, so each round sends). Restore.
12. Guard 9, cost: in `touch_combat.go` add a package variable `var fleeCostSabotage []byte` and, in Flee's `Face`, the line `fleeCostSabotage = make([]byte, 64<<10)`. Run `go test ./modules/gmcp/ -run 'TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck/a_fight' -count=1 -v`: expect FAIL at "bytes per op". Restore (variable and line).
13. (Withdrawn by O1 with the choice guard; Task 9 Step 8 sabotages the refusal and the drop. The number stays so 14 keeps its.)
14. Guard 2: put `    plan: "3c"` back under the flee row in `coverage.yaml`. Run `go test ./internal/guards/ -run 'TestTouchCoverage_NoRowWaitsOnABuiltPlan$' -count=1`: expect FAIL naming flee. Restore.
15. K30, Side under the guards: in `touch_combat.go`'s `moveProvider.Level`, replace the body with `return buttons.LevelFace{}, false`. Run `go test ./internal/usercommands/ -run 'TestTouchGuard_SideIsAttacksLongLevelInEveryScene' -count=1`: expect FAIL in "a screen reader in the NPC room" at "opens" (the Open is a reset). Restore.
16. Guard 9, the free top measures Side: in `costSides`, delete `armForFight(t, viewer)`. Run `go test ./modules/gmcp/ -run 'TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck/the_free_top' -count=1`: expect FAIL at "premise: the free top carries the special attacks in Side". Restore.

Re-run Step 8's commands: PASS.

- [ ] **Step 10: Gate**

```bash
cd C:/tmp/dogmud-touch-3c
gofmt -l internal/ modules/ *.go
bash tools/lint.sh
go test . ./internal/guards/ ./internal/buttons/ ./internal/usercommands/ ./modules/gmcp/ -count=1
```

Expected: nothing from `gofmt`; `0 issues.`; every package `ok`.

- [ ] **Step 11: Commit**

```bash
git -C C:/tmp/dogmud-touch-3c add internal/usercommands/touch_combat_guard_test.go internal/usercommands/touch_interact_guard_test.go internal/usercommands/button_roundtrip_test.go internal/usercommands/button_home_guard_test.go internal/guards/touch_combat_move_order_guard_test.go internal/guards/touch_coverage_guard_test.go internal/buttons/coverage.yaml modules/gmcp/gmcp.ButtonsCost_test.go
git -C C:/tmp/dogmud-touch-3c commit -F - <<'EOF'
test(touch): guards for the combat state, and the coverage table built

Guard 1 now presses Attack's and the combat cells' buttons beside
Interact's: a fight with two foes engages both (Attack's tap opens the
target pick, its long press Break off), and a fight with a bow, a potion
and a cast covers fire's target, the potion slot and Cancel; every line
parses and names what its button showed, and the press-time check runs
in a fight. Guard 3 holds Touch.CombatMoveOrder to player moves, no
Rhetoric verb and no item move. Guard 4 keeps Attack's levels within
three, Back from the second, More past eleven, and every move and foe in
its cell when a creature comes or goes. Guard 5: a hidden or dark
creature is never Attack's target, and at shapes Attack lists the
figures Consider lists. Guard 6 walks the real Attack: target, fire,
break and cancel have Attack as their one home, Flee its own cell; every
combat cell but Flee is a shortcut from the closed list. Each special
attack out of a fight (Top.Side, which the walk never visits) is held
to Attack's long level on every scene. Guard 9 measures the free top
armed with a bow, so Side is built, and a fight with the real providers
(ratios below) and holds a fight in which
a move is used once to three sends in ten rounds. The coverage table drops plan
3c from its 22 rows (stomp and knee under Kick, tailsweep under Trip), and
a new check fails any row still waiting on a built plan.

Each cost case keeps allocations within 2x the Room.Info check and time
within 4x; the measured ratios are in the PR body.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 11: Client: the combat top, the special attacks drawn plain, the Map tab per state (K1, K17, K21; O1, O6)

No question is asked in a fight (O1), so nothing is kept over one: the client has no `keep` field to read, `choiceCells` and `greyedCells` are untouched, and Flee on the Map tab is a combat-state rule only. The wire's one addition this task reads is `Button.Plain` (Task 5: json `plain,omitempty`, true on the four special-attack cells in every state, home stays `shortcut`).

**Files:**
- Create: `tools/jstest/touchdeck-combat.test.js`
- Modify: `_datafiles/html/public/static/js/touchdeck.js` (header 21-23; `classOf`'s server-button branch 514-518; `srvCell` 793-799; `mapCells` 941-955; `deckCells` 957-978)
- Modify: `_datafiles/html/public/static/js/dashboard.js` (`applyDeck`, the Map tab's draw 844-849)
- Modify: `_datafiles/html/public/static/css/dashboard.css` (the stale comment 331-333)
- Modify: `tools/jstest/touchdeck-buttons.test.js` (199-200)
- Modify: `tools/jstest/dashboard-deck.test.js` (a new section after the `D.setButtons(null);` at 668, before `delete win.ViewportFit;` at 670)

What the existing combat tests assert, now and after this task (the facts file's list, each read 2026-12-02):

| Test | Asserts now | After |
|---|---|---|
| `touchdeck-buttons.test.js:199-200` | `deckCells` with Char.Buttons state `combat` and only Interact (cell 5): cell 6 is 2b's west arrow with `combat: true` (dimmed by `deckCells`, `touchdeck.js:974`), cell 5 is `srv` | Changed (Step 1): the T and the other-exits cell are `empty` where the server sends no button; cell 5 still `srv` |
| `touchdeck-moves.test.js:69-71` | `moves(info, mode)`: `combat` is false out of combat, true for Commands.State `combat`, false for `dead` | Unchanged: `moves` is not touched; `model.combat` still dims 2b's T before any Char.Buttons and on the Map tab |
| `touchdeck-moves.test.js:119-120` | `cells` with `moves(tower, 'combat')` puts `combat` on all 7 movement cells (six T, one exits) | Unchanged: `cells` is not touched |
| `touchdeck-moves.test.js:168-169` | `tap` on a combat-dimmed arrow from `cells` still sends `m4` | Unchanged: `tap`'s `move` case is not touched (the Map tab's T in a fight relies on it, K17) |
| `touchdeck-moves.test.js:274-276` | `render` of a combat cell from `cells` gives `deck-combat` and the button stays enabled | Unchanged: `classOf` and `render` are not touched |
| `dashboard-deck.test.js:186-192` | `setDeckMode('combat')` with no Char.Buttons (`_deckState.top` is null) redraws the deck, and the focus stays on the same button or outside the deck | Unchanged: with no Char.Buttons `deckCells` returns `cells` as before (`touchdeck.js:971`), and the `combat` flag still changes the cells, so the redraw the focus rows need still happens |
| `dashboard-deck.test.js:217-218` | `setDeckMode('combat')`, no Char.Buttons: `D._deckMemo.cells[1].combat` is true | Unchanged, for the same reason |

- [ ] **Step 1: Write the failing tests**

Create `tools/jstest/touchdeck-combat.test.js`:

```js
// touchdeck-combat.test.js: the deck in a fight (touch arc spec 3, plan
// 3c, #779): the combat top drawn from Char.Buttons alone (K1), the
// special attacks drawn plain (O6, K21) and the Map tab per state (K17).
// Pure functions of touchdeck.js.
//
// Run:  node tools/jstest/touchdeck-combat.test.js
'use strict';

var path = require('path');
var TD = require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'touchdeck.js'));

var failures = 0;
function check(name, got, want) {
    var g = JSON.stringify(got), w = JSON.stringify(want);
    // A value that never arrived (undefined) never passes.
    if (g !== undefined && g === w) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  got ' + g + ', want ' + w);
}

var PHONE = TD.shape(344, 600, true, false);   // 2 by 6 at 48px
var SIDE = TD.shape(0, 300, true, true);       // 5 by 3, Menu in cell 14
var T0 = 10000;
var MOVES = { north: 'm1', south: 'm2', east: 'm3', west: 'm4', up: 'm5', down: 'm6' };
function ex(kind, id) { return { num: 1, dx: 0, dy: 0, dz: 0, details: [], kind: kind, id: id }; }
var tower = TD.moves({ num: 5243, dark: false, exitsv2: { west: ex('compass', 'm4'), shrine: ex('named', 'x1') }, moves: MOVES, darkmarks: {} }, '');
var pitch = TD.moves({ num: 6418, dark: true, exitsv2: {}, moves: MOVES, darkmarks: {} }, '');

// A button as Char.Buttons sends it (internal/buttons Button). Its id is
// the server's and opaque to the client.
function btn(id, cell, label, extra) {
    var b = { id: id, cell: cell, label: label, aria: label, icon: '', kind: 'command', home: 'fixed',
              dim: false, long: false, opens: false, longOpens: false, pin: false };
    if (extra) Object.keys(extra).forEach(function (k) { b[k] = extra[k]; });
    return b;
}
// A special attack (K2: a shortcut, home shortcut kept, drawn plain, O6
// and K21; dimmed while the shared cooldown runs, K7) and a contextual
// cell (a shortcut with the dotted edge).
function move(id, cell, label) { return btn(id, cell, label, { home: 'shortcut', plain: true, dim: true }); }
function ctx(id, cell, label) { return btn(id, cell, label, { home: 'shortcut' }); }
var FLEE = btn('b00000030', 0, 'Flee');
var INTERACT_UP = btn('b00000001', 5, 'Inter-\nact', { aria: 'Interact', opens: true });
var INTERACT_SIDE = btn('b00000001', 8, 'Inter-\nact', { aria: 'Interact', opens: true });
// The approved mockup's fight (final-review.html, S45). Upright: Flee 0,
// moves 1, 2, 6, 7, Taunt 3, Renew 8.
var COMBAT = { state: 'combat', reset: false, top: [FLEE,
    move('b00000041', 1, 'Bash'), move('b00000042', 2, 'Trip'), ctx('b00000051', 3, 'Taunt'), INTERACT_UP,
    move('b00000043', 6, 'Kick'), move('b00000044', 7, 'Grap-\nple'), ctx('b00000052', 8, 'Re-\nnew')] };
// Sideways: Flee 0, moves 1 to 4, Taunt 5, Renew 6, Potion 12 (row 5's first cell).
var COMBAT_SIDE = { state: 'combat', reset: false, top: [FLEE,
    move('b00000041', 1, 'Bash'), move('b00000042', 2, 'Trip'), move('b00000043', 3, 'Kick'), move('b00000044', 4, 'Grap-\nple'),
    ctx('b00000051', 5, 'Taunt'), ctx('b00000052', 6, 'Re-\nnew'), INTERACT_SIDE, ctx('b00000053', 12, 'Potion')] };
var FREE = { state: 'free', reset: false, top: [INTERACT_UP] };

// The deck holding msg at page, as dashboard.js applyDeck draws it.
function at(msg, page) { return TD.stateWith(TD.buttonsIn(TD.deckStart(), msg, T0), { page: page || 0 }); }
function draw(msg, s, model) { return TD.deckCells(model || tower, s, at(msg)); }
function labels(list) { return list.map(function (c) { return c.kind === 'srv' ? c.label : c.kind; }); }
function kinds(list) { return list.map(function (c) { return c.kind === 'move' ? c.dir : c.kind; }); }
function E(n) { return Array(n).fill('empty'); }

// --- the combat top (K1) -----------------------------------------------------

check('upright: Flee, four moves and two contextual cells take the T and the exits cell (the mockup)',
    labels(draw(COMBAT, PHONE)), ['Flee', 'Bash', 'Trip', 'Taunt', 'empty', 'Inter-\nact', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty', 'empty', 'empty']);
check('sideways: Flee, four moves, Taunt and Renew, Potion in row 5, Menu kept',
    labels(draw(COMBAT_SIDE, SIDE)),
    ['Flee', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Taunt', 'Re-\nnew', 'empty', 'Inter-\nact', 'empty', 'empty', 'empty', 'Potion', 'empty', 'menu']);
check('a place the server leaves empty in a fight stays empty: no dimmed arrow, no exits button',
    kinds(draw({ state: 'combat', reset: false, top: [FLEE, INTERACT_UP] }, PHONE)),
    ['srv', 'empty', 'empty', 'empty', 'empty', 'srv', 'empty', 'empty', 'empty', 'empty', 'empty', 'empty']);
check('a pitch-dark fight: no dark arrow and no Dark tile either',
    kinds(draw({ state: 'combat', reset: false, top: [FLEE] }, PHONE, pitch)).filter(function (k) { return k !== 'empty' && k !== 'srv'; }), []);
var c = draw(COMBAT, PHONE);
check('the cells keep the server\'s fields: Flee fixed and live, a move a dimmed plain shortcut, Taunt a live dotted shortcut',
    [[c[0].home, c[0].dim, c[0].plain], [c[1].home, c[1].dim, c[1].plain], [c[3].home, c[3].dim, c[3].plain]],
    [['fixed', false, false], ['shortcut', true, true], ['shortcut', false, false]]);
var cst = at(COMBAT);
check('Flee presses its id', TD.tap(cst, c[0], T0 + 600, false, {}).send, 'b00000030');
check('a dimmed move still presses (P6: the game says it is not ready)', TD.tap(cst, c[1], T0 + 600, false, {}).send, 'b00000041');
check('mode dead: Flee does not press (P6)', TD.tap(cst, c[0], T0 + 600, false, { dead: true }).send, '');
check('before any Char.Buttons a fight (Commands.State) still dims 2b\'s T, as before',
    TD.deckCells(TD.moves({ num: 5243, dark: false, exitsv2: { west: ex('compass', 'm4') }, moves: MOVES, darkmarks: {} }, 'combat'), PHONE, TD.deckStart())[6].combat, true);
check('out of a fight the T is 2b\'s, as before', kinds(draw(FREE, PHONE)).slice(0, 4), ['up', 'north', 'down', 'other']);

// --- drawing -----------------------------------------------------------------

function El(tag) { this.tagName = tag.toUpperCase(); this.children = []; this.attrs = {}; this.className = ''; this.textContent = ''; this.disabled = false; }
El.prototype.appendChild = function (k) { this.children.push(k); k.parentNode = this; return k; };
El.prototype.removeChild = function (k) { this.children.splice(this.children.indexOf(k), 1); return k; };
El.prototype.replaceChild = function (n, o) { this.children[this.children.indexOf(o)] = n; n.parentNode = this; return o; };
El.prototype.setAttribute = function (k, v) { this.attrs[k] = String(v); };
El.prototype.getAttribute = function (k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; };
El.prototype.removeAttribute = function (k) { delete this.attrs[k]; };
Object.defineProperty(El.prototype, 'firstChild', { get: function () { return this.children[0] || null; } });
var fakeDoc = { createElement: function (t) { return new El(t); }, createElementNS: function (ns, t) { return new El(t); } };
function cls(el) { return el.className.split(' '); }

var deckEl = new El('div');
TD.render(deckEl, c, fakeDoc);
var fleeEl = deckEl.children[0], bashEl = deckEl.children[1], tauntEl = deckEl.children[3];
check('Flee: a plain server button, no dotted ring, no corner mark, not dim',
    [cls(fleeEl).indexOf('deck-srv') >= 0, cls(fleeEl).indexOf('deck-shortcut'), cls(fleeEl).indexOf('deck-long'), cls(fleeEl).indexOf('deck-dim'), fleeEl.disabled],
    [true, -1, -1, -1, false]);
check('a special attack: dimmed, drawn plain with no dotted ring (O6), still a live button',
    [cls(bashEl).indexOf('deck-dim') >= 0, cls(bashEl).indexOf('deck-shortcut'), bashEl.disabled], [true, -1, false]);
check('a contextual slot keeps the shortcut\'s dotted ring (Taunt)',
    [cls(tauntEl).indexOf('deck-srv') >= 0, cls(tauntEl).indexOf('deck-shortcut') >= 0], [true, true]);
check('an empty place in a fight is a slot, not a button', [deckEl.children[4].tagName, deckEl.children[4].className], ['SPAN', 'deck-slot']);

// --- the Map tab per state (K17, D31) ----------------------------------------

var mapS = TD.mapShape(PHONE, false), mapSide = TD.mapShape(PHONE, true);
function mapAt(msg, ms) { return TD.mapCells(tower, ms || mapS, at(msg)); }
var mc = mapAt(COMBAT);
check('in a fight the Map\'s T gives its first cell to the deck\'s Flee, same id (P11)',
    [kinds(mc), mc[0].id], [['srv', 'north', 'down', 'west', 'south', 'east', 'other', 'empty', 'empty'], 'b00000030']);
check('the other arrows dim and still press (the game refuses them with the fight\'s line, S35)',
    [mc.filter(function (x) { return x.kind === 'move'; }).every(function (x) { return x.combat === true && !x.held; }),
     TD.tap(at(COMBAT), mc[3], T0 + 600, false, {}).send],
    [true, 'm4']);
check('the exits button holds in a fight (the deck has none, K1)', [mc[6].held, TD.tap(at(COMBAT), mc[6], T0 + 600, false, {}).level], [true, 'top']);
check('Flee on the Map presses its id', TD.tap(at(COMBAT), mc[0], T0 + 600, false, {}).send, 'b00000030');
var ms2 = mapAt(COMBAT_SIDE, mapSide);
check('two rows of four (a sideways phone): Flee takes the up arrow\'s cell too', [kinds(ms2)[0], ms2[0].id], ['srv', 'b00000030']);
var plainQ = mapAt({ state: 'prompt', reset: false, top: [btn('b00003001', 1, '1')] });
check('a question outside a fight: the up arrow, held, as before', [plainQ[0].kind, plainQ[0].held], ['move', true]);
check('free: no Flee on the Map', kinds(mapAt(FREE))[0], 'up');
var talkMap = mapAt({ state: 'dialogue', reset: false, top: [btn('b00005001', 1, '1')] });
check('a talk: the Map\'s T live, no Flee', [kinds(talkMap)[0], talkMap.some(function (x) { return !!x.held; })], ['up', false]);
var sleepMap = mapAt({ state: 'asleep', reset: false, top: [INTERACT_UP] });
check('asleep: the Map\'s T live, no Flee', [kinds(sleepMap)[0], sleepMap.some(function (x) { return !!x.held; })], ['up', false]);

process.exit(failures ? 1 : 0);
```

Edit `tools/jstest/touchdeck-buttons.test.js`. Old (199-200):

```js
var combat = TD.deckCells(tower, PHONE, TD.buttonsIn(TD.deckStart(), { state: 'combat', top: TOP.top, reset: false }, 0));
check('combat: the T dimmed, the roles live (the combat default)', [combat[6].combat, combat[5].kind], [true, 'srv']);
```

New:

```js
var combat = TD.deckCells(tower, PHONE, TD.buttonsIn(TD.deckStart(), { state: 'combat', top: TOP.top, reset: false }, 0));
check('combat: no arrow and no exits button where the server sends none (plan 3c K1), the roles live',
    [kinds(combat).slice(0, 4), kinds(combat).slice(6, 9), combat[5].kind], [['empty', 'empty', 'empty', 'empty'], ['empty', 'empty', 'empty'], 'srv']);
```

(`kinds` is that file's own helper, `touchdeck-buttons.test.js:182`.)

In `tools/jstest/dashboard-deck.test.js`, insert after the line `D.setButtons(null);` that ends the Map-tab-per-state rows (668) and before `delete win.ViewportFit;` (670). At that point the phone is upright, `D.mode` is `'phone'`, `clock` drives `D._now`, `presses` records `[id, long]`, and `choice` (539) and `labelsNow` (550) are in scope:

```js
// --- a fight, wired (plan 3c, K1, K17, O6) -------------------------------------

var FIGHT = { state: 'combat', reset: false, top: [
    choice('b00000030', 0, 'Flee'),
    choice('b00000041', 1, 'Bash', { home: 'shortcut', plain: true, dim: true }), choice('b00000042', 2, 'Trip', { home: 'shortcut', plain: true, dim: true }),
    choice('b00000051', 3, 'Taunt', { home: 'shortcut' }),
    choice('b00000001', 5, 'Inter-\nact', { aria: 'Interact', opens: true }),
    choice('b00000043', 6, 'Kick', { home: 'shortcut', plain: true, dim: true }), choice('b00000044', 7, 'Grap-\nple', { home: 'shortcut', plain: true, dim: true }),
    choice('b00000052', 8, 'Re-\nnew', { home: 'shortcut' })] };
D._drawerActive = null;
D.setMoves(tower);
clock += 600;
D.setButtons(FIGHT);
check('3c: a fight draws the server\'s cells on the deck, no arrow left',
    labelsNow(), ['Flee', 'Bash', 'Trip', 'Taunt', 'empty', 'Inter-\nact', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty', 'empty', 'empty']);
check('3c: a dimmed special attack is drawn dim and plain (O6) and stays a live button',
    [deck.children[1].className.split(' ').indexOf('deck-dim') >= 0, deck.children[1].className.split(' ').indexOf('deck-shortcut'), deck.children[1].disabled],
    [true, -1, false]);
clock += 600;
var before3c = presses.length;
D._deckTap(1, 'deck');
check('3c: and presses its id', presses.slice(before3c), [['b00000041', false]]);
D._drawerActive = 'map';
D.applyDeck();
check('3c, K17: the Map tab\'s first cell is the deck\'s Flee', [D._mapMemo.cells[0].kind, D._mapMemo.cells[0].id], ['srv', 'b00000030']);
clock += 600;
D._deckTap(0, 'map');
check('3c, K17: Flee on the Map tab presses the same id', presses[presses.length - 1], ['b00000030', false]);
D.setDeckMode('dead');
check('3c: dead, the Map tab\'s grid takes deck-dead as the deck does',
    [deck.classList.contains('deck-dead'), mapDeck.classList.contains('deck-dead')], [true, true]);
D.setDeckMode('');
check('3c: and drops it on respawn', mapDeck.classList.contains('deck-dead'), false);
D._drawerActive = null;
D.applyDeck();
D.setButtons(null);
```

- [ ] **Step 2: Run them to see them fail**

Run: `node tools/jstest/touchdeck-combat.test.js`
Expected: nine FAIL lines, 14 `ok`, exit code not 0: `a place the server leaves empty in a fight stays empty`, `a pitch-dark fight`, `the cells keep the server's fields` (no `plain` yet), `a special attack: dimmed, drawn plain with no dotted ring (O6)`, and the five Map rows from `in a fight the Map's T gives its first cell` to `two rows of four (a sideways phone)`. The two layout rows (`upright: ...`, `sideways: ...`), the Taunt ring row and the out-of-fight Map rows already pass: the overlay of server buttons on T cells predates this plan (S39), and this test pins it.

Run: `node tools/jstest/touchdeck-buttons.test.js`
Expected: `FAIL combat: no arrow and no exits button where the server sends none` (got the west arrow at 6).

Run: `node tools/jstest/dashboard-deck.test.js`
Expected: `FAIL 3c: a dimmed special attack is drawn dim and plain (O6) and stays a live button` (got the dotted ring), `FAIL 3c, K17: the Map tab's first cell is the deck's Flee` (got `["move",...]`), `FAIL 3c, K17: Flee on the Map tab presses the same id`, `FAIL 3c: dead, the Map tab's grid takes deck-dead as the deck does` (got `[true,false]`). The other deck rows pass already (FIGHT fills every T place, which the overlay draws today).

- [ ] **Step 3: `touchdeck.js`**

Header, old (21-23):

```js
//   choiceCells / mapCells  the prompt, pages and dialogue states, and the Map tab per state (plan 3f)
// Tested by tools/jstest/touchdeck.test.js, touchdeck-moves.test.js, touchdeck-menu-map.test.js,
// touchdeck-buttons.test.js, touchdeck-choices.test.js and touch-targets.test.js.
```

New:

```js
//   choiceCells / mapCells  the prompt, pages and dialogue states, and the Map tab per state (plan 3f)
//   deckCells in a fight / fleeOf  the combat top (special attacks drawn plain) and the Map
//                         tab in a fight (plan 3c)
// Tested by tools/jstest/touchdeck.test.js, touchdeck-moves.test.js, touchdeck-menu-map.test.js,
// touchdeck-buttons.test.js, touchdeck-choices.test.js, touchdeck-combat.test.js and touch-targets.test.js.
```

`classOf`'s server-button branch, old (514-518):

```js
            // The server's buttons (plan 3a-2): dimmed still presses (P6);
            // a shortcut's dotted edge and the long mark as the mockup.
            k.push('deck-srv');
            if (c.dim) k.push('deck-dim');
            if (c.home === 'shortcut') k.push('deck-shortcut');
```

New (`.deck-shortcut` is the dotted ring, `dashboard.css:369-378`; a plain special attack keeps `.brass`'s ordinary edge, as Flee and the roles have):

```js
            // The server's buttons (plan 3a-2): dimmed still presses (P6);
            // a shortcut's dotted edge and the long mark as the mockup. A
            // special attack is a shortcut drawn plain (plan 3c O6, K21).
            k.push('deck-srv');
            if (c.dim) k.push('deck-dim');
            if (c.home === 'shortcut' && !c.plain) k.push('deck-shortcut');
```

`srvCell`, old (793-798):

```js
    // A server button as a deck cell.
    function srvCell(b, pending) {
        return {
            kind: 'srv', id: b.id, label: b.label || '', aria: b.aria || b.label || '', icon: b.icon || '',
            dim: !!b.dim, long: !!b.long, opens: !!b.opens, longOpens: !!b.longOpens, home: b.home || 'fixed',
            pending: !!pending && pending.id === b.id
```

New (every cell carries `plain`, so the level, choice, Map and Health grids draw it alike; the wire omits it when false, which reads `false`):

```js
    // A server button as a deck cell. plain: a special attack, drawn
    // without the shortcut's dotted edge (plan 3c O6).
    function srvCell(b, pending) {
        return {
            kind: 'srv', id: b.id, label: b.label || '', aria: b.aria || b.label || '', icon: b.icon || '',
            dim: !!b.dim, long: !!b.long, opens: !!b.opens, longOpens: !!b.longOpens, home: b.home || 'fixed',
            plain: !!b.plain, pending: !!pending && pending.id === b.id
```

`mapCells`, old (941-955):

```js
    // The Map tab's cells (plan 2c; D31, plan 3f C15): 2b's T and exits
    // from Room.Info, never a server level or the choices (plan 3a-2
    // decision B23). Under a prompt the arrows, the exits button and the
    // Dark tile hold (the server refuses a press until the question is
    // answered); while pages wait or a talk is open they stay live (a move
    // ends the paging or breaks off the talk, as typing does). The page of
    // 2b's exits list is the deck's only while the level is shared.
    function mapCells(model, ms, st) {
        var level = st.level === 'srv' ? 'top' : st.level;
        var out = cells(model, ms, level, level === st.level ? st.page : 0);
        if (!st.top || st.top.state !== 'prompt') return out;
        return out.map(function (c) {
            return c.kind === 'move' || c.kind === 'other' || c.kind === 'dark' ? stateWith(c, { held: true }) : c;
        });
    }
```

New:

```js
    // The deck's Flee for the Map tab (plan 3c K17): in a fight, the
    // command in the deck's first cell (CellFlee sits on the up place,
    // which is cell 0 on every deck grid, K1); null otherwise. The client
    // never learns Flee's id by name: its cell says which button it is.
    // No question is open in a fight (O1), so a choice state has none.
    function fleeOf(top) {
        if (!top || top.state !== 'combat') return null;
        var r = null;
        (top.top || []).forEach(function (b) { if (!r && b.kind === 'command' && b.cell === 0) r = b; });
        return r;
    }

    // The Map tab's cells (plan 2c; D31, plan 3f C15, plan 3c K17): 2b's T
    // and exits from Room.Info, never a server level or the choices (plan
    // 3a-2 decision B23). Under a prompt the arrows, the exits button and
    // the Dark tile hold (the server refuses a press until the question is
    // answered); while pages wait or a talk is open they stay live (a move
    // ends the paging or breaks off the talk, as typing does). In a fight
    // the arrows dim and still press (the game refuses them with the
    // fight's line, S35), the exits button holds (the deck has none in a
    // fight, K1) and the T's first cell (the up arrow's, on both Map grids)
    // is the deck's Flee, live, with the deck's id (P11). The page of 2b's
    // exits list is the deck's only while the level is shared.
    function mapCells(model, ms, st) {
        var level = st.level === 'srv' ? 'top' : st.level;
        var out = cells(model, ms, level, level === st.level ? st.page : 0);
        var top = st.top;
        if (!top) return out;
        if (top.state === 'combat') {
            out = out.map(function (c) {
                if (c.kind === 'move') return stateWith(c, { combat: true });
                return c.kind === 'other' ? stateWith(c, { held: true }) : c;
            });
        } else if (top.state === 'prompt') {
            out = out.map(function (c) {
                return c.kind === 'move' || c.kind === 'other' || c.kind === 'dark' ? stateWith(c, { held: true }) : c;
            });
        }
        var flee = fleeOf(top);
        if (flee && level === 'top' && out.length) out[0] = srvCell(flee, st.pending);
        return out;
    }
```

`deckCells`, old (957-978):

```js
    // The deck's cells with the server's buttons: a choice state (prompt,
    // pages, dialogue) is drawn from its choices alone, which replace the T
    // (plan 3f C2, C15); an open server level is drawn whole; at the top,
    // 2b's T and exits cells from Room.Info (plan 3a-1 decision A2) as the
    // state shows them, then Char.Buttons' role and shortcut buttons in
    // their cells (plan 3a-2 decisions B23, B27). Before any Char.Buttons it
    // is 2b's deck. A choice state with no choices greys the deck before it
    // (greyedCells, C103).
    function deckCells(model, s, st) {
        if (choiceState(st.top) && noChoices(st.top)) return greyedCells(model, s, st);
        if (choiceState(st.top)) return choiceCells(st.top, s, st.page);
        if (st.level === 'srv' && st.srv) return levelCells(st.srv, s, st.page, st.pending);
        var out = cells(model, s, st.level === 'srv' ? 'top' : st.level, st.page);
        var top = st.top;
        if (!top || st.level === 'exits') return out;
        out.forEach(function (c, i) {
            if (c.kind === 'move') {
                if (top.state === 'combat') out[i] = stateWith(c, { combat: true });   // 2b's dim until plan 3c
            } else if ((c.kind === 'other' || c.kind === 'dark') && top.state !== 'free') {
                out[i] = { kind: 'empty' };   // asleep it is Wake's (3b); the server sends it only when free
            }
        });
```

New:

```js
    // The deck's cells with the server's buttons: a choice state (prompt,
    // pages, dialogue) is drawn from its choices alone, which replace the T
    // (plan 3f C2, C15); an open server level is drawn whole; at the top,
    // 2b's T and exits cells from Room.Info (plan 3a-1 decision A2) as the
    // state shows them (none in a fight, plan 3c K1), then Char.Buttons'
    // role and shortcut buttons in their cells (plan 3a-2 decisions B23,
    // B27). Before any Char.Buttons it is 2b's deck. A choice state with no
    // choices greys the deck before it (greyedCells, C103).
    function deckCells(model, s, st) {
        if (choiceState(st.top) && noChoices(st.top)) return greyedCells(model, s, st);
        if (choiceState(st.top)) return choiceCells(st.top, s, st.page);
        if (st.level === 'srv' && st.srv) return levelCells(st.srv, s, st.page, st.pending);
        var out = cells(model, s, st.level === 'srv' ? 'top' : st.level, st.page);
        var top = st.top;
        if (!top || st.level === 'exits') return out;
        out.forEach(function (c, i) {
            if (top.state === 'combat' && (c.kind === 'move' || c.kind === 'other' || c.kind === 'dark')) {
                // Flee, the special attacks and the contextual cells take
                // these places (plan 3c K1); a place the server leaves empty
                // stays empty.
                out[i] = { kind: 'empty' };
            } else if ((c.kind === 'other' || c.kind === 'dark') && top.state !== 'free') {
                out[i] = { kind: 'empty' };   // asleep it is Wake's (3b); the server sends it only when free
            }
        });
```

(The overlay that follows, 979-983, is unchanged.)

- [ ] **Step 4: `dashboard.js` and `dashboard.css`**

`dashboard.js`, `applyDeck`, old (844-849):

```js
      mapDeck.classList.toggle("deck-dark", model.dark);
      // The Map tab shows the T while a server level or a choice state is
      // open: it has no role cells and no choices (plan 3a-2 decision B23;
      // P11: the same move ids), and under a prompt its T holds (D31, plan
      // 3f C15). touchdeck.js mapCells decides both.
      this._drawDeck(mapDeck, this._mapMemo, TD.mapCells(model, ms, st), active);
```

New:

```js
      mapDeck.classList.toggle("deck-dark", model.dark);
      // Dead, nothing presses but Menu, as on the deck (P6).
      mapDeck.classList.toggle("deck-dead", this._deckMode === "dead");
      // The Map tab shows the T while a server level or a choice state is
      // open: it has no role cells and no choices (plan 3a-2 decision B23;
      // P11: the same move ids); under a prompt its T holds (D31, plan 3f
      // C15); in a fight its first cell is the deck's Flee (plan 3c K17).
      // touchdeck.js mapCells decides all three.
      this._drawDeck(mapDeck, this._mapMemo, TD.mapCells(model, ms, st), active);
```

`dashboard.css`, old (331-333):

```css
/* No exit that way, or in a fight (refused anyway; Flee comes with plan
   3d). Inactive controls: WCAG asks no contrast of them; a lit button's
   darker stop stands 3.83 apart from a dim button's lighter one. */
```

New (the rule under it, 334-335, unchanged: `webclient-colours.test.js:130` reads it):

```css
/* No exit that way, or a move in a fight (refused anyway): 2b's T before
   Char.Buttons names the fight, and the Map tab's T beside Flee (plan 3c
   K17); on the deck the fight's own buttons take the T's places. Inactive
   controls: WCAG asks no contrast of them; a lit button's darker stop
   stands 3.83 apart from a dim button's lighter one. */
```

- [ ] **Step 5: Run them to see them pass**

```bash
node --check _datafiles/html/public/static/js/touchdeck.js
node --check _datafiles/html/public/static/js/dashboard.js
for t in tools/jstest/*.test.js; do node "$t" > /dev/null || echo "FAIL $t"; done
for t in tools/webclient-tests/*.js; do node "$t" > /dev/null || echo "FAIL $t"; done
```

Expected: no output (`touchdeck-choices.test.js`, `touchdeck-moves.test.js`, `webclient-colours.test.js` and `touch-frame.js` among them, unchanged and green).

- [ ] **Step 6: Sabotage**

(a) In `deckCells`, put back the old `out.forEach` body (the `if (c.kind === 'move') { if (top.state === 'combat') out[i] = stateWith(c, { combat: true }); }` branch). Run `node tools/jstest/touchdeck-combat.test.js` and `node tools/jstest/touchdeck-buttons.test.js`. Expected: `FAIL a place the server leaves empty in a fight stays empty`, `FAIL a pitch-dark fight`, `FAIL combat: no arrow and no exits button`. Restore exactly; re-run: no `FAIL`.

(b) In `classOf`, change `if (c.home === 'shortcut' && !c.plain) k.push('deck-shortcut');` back to `if (c.home === 'shortcut') k.push('deck-shortcut');`. Run `node tools/jstest/touchdeck-combat.test.js` and `node tools/jstest/dashboard-deck.test.js`. Expected: `FAIL a special attack: dimmed, drawn plain with no dotted ring (O6), still a live button` and `FAIL 3c: a dimmed special attack is drawn dim and plain (O6) and stays a live button`; `a contextual slot keeps the shortcut's dotted ring (Taunt)` still passes. Restore exactly; re-run.

(c) In `srvCell`, delete `plain: !!b.plain, ` (keep `pending: ...`). Run the same two files. Expected: `FAIL the cells keep the server's fields` (got `null` for each `plain`), `FAIL a special attack: dimmed, drawn plain ...` and `FAIL 3c: a dimmed special attack is drawn dim and plain ...`. Restore exactly; re-run.

(d) In `mapCells`, delete the line `if (flee && level === 'top' && out.length) out[0] = srvCell(flee, st.pending);`. Run the same two files. Expected: `FAIL in a fight the Map's T gives its first cell to the deck's Flee`, `FAIL Flee on the Map presses its id`, `FAIL two rows of four (a sideways phone)`, `FAIL 3c, K17: the Map tab's first cell is the deck's Flee` and `FAIL 3c, K17: Flee on the Map tab presses the same id`. Restore exactly; re-run.

(e) In `dashboard.js`, delete the line `mapDeck.classList.toggle("deck-dead", this._deckMode === "dead");`. Run `node tools/jstest/dashboard-deck.test.js`. Expected: `FAIL 3c: dead, the Map tab's grid takes deck-dead as the deck does` (got `[true,false]`). Restore exactly; re-run: no `FAIL`.

- [ ] **Step 7: Commit**

```bash
git add _datafiles/html/public/static/js/touchdeck.js _datafiles/html/public/static/js/dashboard.js _datafiles/html/public/static/css/dashboard.css tools/jstest/touchdeck-combat.test.js tools/jstest/touchdeck-buttons.test.js tools/jstest/dashboard-deck.test.js
git commit -F - <<'EOF'
feat(touch): the deck in a fight, plain special attacks, Flee on the Map tab (3c, #779)

In a fight the deck draws the server's Flee, special attacks and
contextual cells on the T's and the exits cell's places and leaves a
place it does not fill empty, never a dimmed arrow (K1). A button the
server marks plain (the special attacks, owner ruling O6) is drawn
without the shortcut's dotted edge; the contextual slots keep it. The
Map tab's T gives its first cell to the deck's Flee in a fight, its
arrows dim, its exits button holds, and its grid takes deck-dead as the
deck does (K17). touchdeck-combat.test.js covers the three; the stale
plan 3d and "until plan 3c" comments go.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 12: Client: the Health tab's buttons beside the bars, in a fight and out of one (K18; O3 to O5)

The owner's rulings: on a phone, whenever the Health tab is open, its buttons are there (O3, "like move buttons on the map"); in a fight Flee, the four special attacks and the contextual slots, out of a fight Attack and the special attacks; four rows of two to the right of the bars, which narrow (O5, layout B); Health never opens by itself and nothing is remembered per account (O4). So this task adds one grid and its draw, and nothing else: no fight-start edge, no stored layout, no account. `readPref` and `writePref` stay as they are on master.

**Files:**
- Modify: `_datafiles/html/public/static/js/touchdeck.js` (line numbers as Task 11 leaves the file: header 22-23; a new `otherSlot` above the `cells` comment, 272-274; `cells`' other-exits slot 313-315; a new section before `patch`'s comment, 1020; exports 1058)
- Modify: `_datafiles/html/public/static/js/dashboard.js` (fields after `_gridInView` 183; `init` 289-293; `applyDeck` 775-776, 783-787, after the Menu loop 829-835; before `_deckFingerDown` 964-966; `deckLongPress` 1004-1007; `_deckTap` 1016-1021; as Task 11 leaves the file)
- Modify: `_datafiles/html/public/webclient-pure.html` (`#panel-vitals` body 409)
- Modify: `_datafiles/html/public/static/css/dashboard.css` (after `#map-deck { background: transparent; }` 490, as Task 11 leaves the file)
- Modify: `tools/jstest/touchdeck-combat.test.js` (before its `process.exit`)
- Modify: `tools/jstest/dashboard-deck.test.js` (after Task 11's section, before `delete win.ViewportFit;`)
- Modify: `tools/webclient-tests/touch-frame.js` (after 133)

Line numbers are master's; Task 11's edits move some of them by a few lines, so match on the old text.

How it fits together, read from source:
- On a phone an open tab takes the slot (`slotShows`, `touchdeck.js:130-136`), so the deck is not on screen while Health is open. The buttons are a third `.deck-grid`, `#vitals-deck`, right after `#vitals-bars` in `#panel-vitals`'s body (`webclient-pure.html:406-410`). `updateVitalsWindow` only adds, updates and removes `.vitals-row` children of `#vitals-bars` (`webclient-pure.html:2700-2759`), so a sibling grid is never touched by it.
- Layout B (O5) as the approved mockup draws it (`.superpowers/brainstorm/266461-1796236381/content/health-layouts.html` section B, lines 52-69; its rules at 20-26: `.side{display:flex;gap:4px;align-items:flex-start}`, `.side #bars{flex:1;min-width:0}`, a two-column `.deck` with 8px padding and gap on `--ink-deep`): while the grid shows, the panel body is a flex row, the bars take what is left (`flex: 1 1 auto; min-width: 0`) and each composite bar may shrink (`.vitals-composite` has no `min-width` on master, `webclient-pure.html:4144-4150`; the mockup's `.comp` adds `min-width:0`).
- Width at 360px: the grid is 2 * 48 + 8 + 2 * 8 = 120px (`healthShape`, the deck's own padding). The phone's tab card is the slot's width: 360 less `#dashboard`'s 6px padding each side (`dashboard.css:18`), the slot's two 1px side borders (`dashboard.css:255-262`) and the card's two 1px borders (`dashboard.css:97`) is 344px. Less the 4px gap and the grid, the bars get 220px and their rows 216px inside `#vitals-bars`' 2px padding (`webclient-pure.html:4101-4107`). A row's name is 9ch of 14px JetBrains Mono (`--text` is 14px on an upright phone, `gomud.css:200`; 0.6em a letter, so about 76px) plus 2px padding and a 2px gap, which leaves each composite bar about 136px: HP about 68px, SP and CP about 34px each (the mockup's caption says about 140). This is arithmetic from the CSS as read, unverified until Task 14's shot.
- Taps reach it as they reach the Map grid: `init` wires one click, touchstart, touchend and touchcancel handler per grid with a `which` name (`dashboard.js:293-308`); `_deckTap(i, which, long)` reads that grid's memo (`:1018`); the long press is attached by selector to every `.deck-grid button[data-long]` (`webclient-pure.html:4088-4090`) and `deckLongPress` picks the grid by `el.parentNode` (`dashboard.js:1004`). The grid adds the name `"vitals"` and its memo `_vitalsMemo`; one `_memoOf(which)` replaces the two `which === "map" ? this._mapMemo : this._deckMemo` reads. A press from Health is the deck's press: the same cell objects (`srvCell`), the same `tap`, the same senders.
- A button that opens (Attack's tap and long press, a special attack's pick out of a fight, K30) sends `Char.Button.Open` and the level arrives in the shared deck state (D2). Health draws an open server level whole on its own grid (`levelCells` pages on any grid), so the pick shows where the player tapped; a change of grid starts at page 0, as the Map's already does (`dashboard.js:784-793`).
- Each button's place comes from its grid cell, as the server sends it (Task 5's places, K1): `fightPlaces(s)` reads Flee's, the special attacks', the contextual slots' and Attack's cells on the deck's grid from the client's own `T_PLACE` and the other-exits slot (`otherSlot`, which `cells` now shares). The client never learns a button's name. Out of a fight the special attacks come from `Top.Side`, each with its move cell's `cell` (Task 5, K29), and Attack from the top at its role cell.

- [ ] **Step 1: Write the failing tests**

In `tools/jstest/touchdeck-combat.test.js`, insert before `process.exit(failures ? 1 : 0);`:

```js
// --- the Health tab's buttons (plan 3c, O3 to O5) --------------------------------

var HS = TD.healthShape(PHONE);
check('Health: four rows of two at the deck\'s size, 120px wide (2 * 48 + 8 + 2 * 8)',
    [HS.rows, HS.cols, HS.button, HS.gap, HS.width], [4, 2, 48, 8, 120]);
check('Health: 44px when the deck is small', TD.healthShape(TD.shape(330, 600, true, false)).button, 44);
check('Health in a fight, upright: [Flee, context 1], [move 1, move 2], [move 3, move 4], [context 2, context 3]',
    labels(TD.healthCells(at(COMBAT), PHONE, HS)), ['Flee', 'Taunt', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty']);
check('Health in a fight, sideways: Potion (row 5\'s first cell) is the third contextual slot',
    labels(TD.healthCells(at(COMBAT_SIDE), SIDE, TD.healthShape(SIDE))), ['Flee', 'Taunt', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Re-\nnew', 'Potion']);
var noTaunt = { state: 'combat', reset: false, top: COMBAT.top.filter(function (b) { return b.cell !== 3; }) };
check('Health: a slot the server leaves empty keeps the others in their places',
    labels(TD.healthCells(at(noTaunt), PHONE, HS)), ['Flee', 'empty', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty']);
check('Health in a fight: the deck\'s ids (P11), never a role (Interact stays on the deck)',
    TD.healthCells(at(COMBAT), PHONE, HS).slice(0, 7).map(function (x) { return x.id; }),
    [0, 3, 1, 2, 6, 7, 8].map(function (i) { return draw(COMBAT, PHONE)[i].id; }));
// Out of a fight: Attack from the top (its role place, cell 9 on both
// grids), the special attacks from Top.Side, each at its move cell's place.
var ATTACK = btn('b00000002', 9, 'Attack', { long: true, opens: true, longOpens: true });
function side(cells) {
    return [move('b00000061', cells[0], 'Bash'), move('b00000062', cells[1], 'Trip'),
            move('b00000063', cells[2], 'Kick'), move('b00000064', cells[3], 'Grap-\nple')].map(function (b) {
        return TD.stateWith(b, { dim: false, opens: true });
    });
}
var FREE_SIDE = { state: 'free', reset: false, top: [INTERACT_UP, ATTACK], side: side([1, 2, 6, 7]) };
var hf = TD.healthCells(at(FREE_SIDE), PHONE, HS);
check('Health out of a fight: [Attack, empty], the special attacks from Top.Side, [empty, empty]',
    labels(hf), ['Attack', 'empty', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'empty', 'empty']);
check('Health out of a fight, sideways: the same places from the side column\'s cells',
    labels(TD.healthCells(at({ state: 'free', reset: false, top: [INTERACT_SIDE, ATTACK], side: side([1, 2, 3, 4]) }), SIDE, TD.healthShape(SIDE))),
    ['Attack', 'empty', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'empty', 'empty']);
check('Health out of a fight: a special attack not sent leaves its place empty',
    labels(TD.healthCells(at({ state: 'free', reset: false, top: [ATTACK], side: [side([1, 2, 6, 7])[0], side([1, 2, 6, 7])[2]] }), PHONE, HS)),
    ['Attack', 'empty', 'Bash', 'empty', 'Kick', 'empty', 'empty', 'empty']);
check('Health asleep: Attack and the special attacks as when free',
    labels(TD.healthCells(at({ state: 'asleep', reset: false, top: [ATTACK], side: side([1, 2, 6, 7]) }), PHONE, HS)).slice(0, 4),
    ['Attack', 'empty', 'Bash', 'Trip']);
var hst = at(FREE_SIDE);
check('Health: a special attack opens its pick as the deck\'s would (same id), and is drawn plain',
    [TD.tap(hst, hf[2], T0 + 600, false, {}).open, hf[2].plain], [{ id: 'b00000061', seq: 1, long: false }, true]);
check('Health: Attack\'s long press opens its long level (same id)', TD.tap(hst, hf[0], T0 + 600, true, {}).open, { id: 'b00000002', seq: 1, long: true });
var pick = TD.stateWith(hst, { level: 'srv', srv: { seq: 1, state: 'free', room: 5243, back: null,
    items: [btn('b00007001', 0, 'Straw\nEffigy'), btn('b00007002', 1, 'Rat')] } });
check('Health: an open level (Attack\'s pick) is drawn whole on Health\'s grid, Back first',
    labels(TD.healthCells(pick, PHONE, HS)), ['back', 'Straw\nEffigy', 'Rat', 'empty', 'empty', 'empty', 'empty', 'empty']);
check('Health: a question (never in a fight, O1) or no Char.Buttons yet: eight empty slots',
    [labels(TD.healthCells(at({ state: 'prompt', reset: false, top: [btn('b00003001', 1, '1')] }), PHONE, HS)), labels(TD.healthCells(TD.deckStart(), PHONE, HS))],
    [E(8), E(8)]);
```

In `tools/jstest/dashboard-deck.test.js`, insert after Task 11's section (after its `D.setButtons(null);`) and before `delete win.ViewportFit;`:

```js
// --- the Health tab's buttons, wired (plan 3c, O3 to O5) -------------------------

var vitalsDeck = new FakeEl('div');
vitalsDeck.hidden = true;
D._vitalsDeck = vitalsDeck;
function healthLabels() { return D._vitalsMemo.cells.map(function (c) { return c.kind === 'srv' ? c.label : c.kind; }); }
var FREE3c = { state: 'free', reset: false, top: [
    choice('b00000001', 5, 'Inter-\nact', { aria: 'Interact', opens: true }),
    choice('b00000002', 9, 'Attack', { long: true, opens: true, longOpens: true })], side: [
    choice('b00000061', 1, 'Bash', { home: 'shortcut', plain: true, opens: true }),
    choice('b00000062', 2, 'Trip', { home: 'shortcut', plain: true, opens: true }),
    choice('b00000063', 6, 'Venom\ncoat', { home: 'shortcut', plain: true })] };
D._drawerActive = null;
D.setMoves(tower);
clock += 600;
D.setButtons(FREE3c);
check('3c: Health closed: its buttons stay hidden', vitalsDeck.hidden, true);
D._drawerActive = 'vitals';
D.applyDeck();
check('3c, O3, O5: Health open out of a fight: Attack and the special attacks, four rows of two at the deck\'s size',
    [vitalsDeck.hidden, healthLabels(), vitalsDeck.style.getPropertyValue('--deck-cols'), vitalsDeck.style.getPropertyValue('--deck-btn')],
    [false, ['Attack', 'empty', 'Bash', 'Trip', 'Venom\ncoat', 'empty', 'empty', 'empty'], '2', '48px']);
clock += 600;
var beforeH = presses.length;
D._deckTap(4, 'vitals');
check('3c, O3: a special attack there presses its id, as on the deck', presses.slice(beforeH), [['b00000063', false]]);
clock += 600;
var beforeOpen = opens.length;
D._deckTap(0, 'vitals');
check('3c, O3: Attack there opens its pick (Char.Button.Open, the same id)',
    opens.slice(beforeOpen).map(function (o) { return [o.id, o.long]; }), [['b00000002', false]]);
D.setLevel({ seq: opens[opens.length - 1].seq, parent: 'b00000002', state: 'free', room: 5243, back: null, stay: false,
    items: [choice('b00007001', 0, 'Straw\nEffigy'), choice('b00007002', 1, 'Rat')] });
check('3c: the pick is drawn on Health\'s grid, Back first', healthLabels().slice(0, 3), ['back', 'Straw\nEffigy', 'Rat']);
clock += 600;
D._deckTap(1, 'vitals');
check('3c: a pick there presses its id, and Health shows its buttons again',
    [presses[presses.length - 1], healthLabels()[0]], [['b00007001', false], 'Attack']);
flushTimers();
clock += 600;
D.setButtons(FIGHT);
check('3c, O3: in a fight Health shows Flee, the special attacks and the contextual slots',
    healthLabels(), ['Flee', 'Taunt', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty']);
check('3c: the same ids as the deck (P11)', D._vitalsMemo.cells.slice(0, 7).map(function (c) { return c.id; }),
    [0, 3, 1, 2, 6, 7, 8].map(function (i) { return D._deckMemo.cells[i].id; }));
clock += 600;
var beforeF = presses.length;
D._deckTap(0, 'vitals');
check('3c: Flee there presses its id', presses.slice(beforeF), [['b00000030', false]]);
clock += 600;
D.deckLongPress(vitalsDeck.children[4]);
check('3c: a long press in Health\'s grid is that grid\'s (Kick, where the deck\'s cell 4 is empty)',
    presses[presses.length - 1], ['b00000043', false]);
D._deckFingerDown(4, 'vitals');
check('3c: a finger down there remembers that grid\'s cell', [D._fingerCell.which, D._fingerCell.cell.label], ['vitals', 'Kick']);
D._deckFingerUp();
D.setDeckMode('dead');
check('3c: dead, Health\'s grid takes deck-dead', vitalsDeck.classList.contains('deck-dead'), true);
D.setDeckMode('');
doc.documentElement.classList.add('keyboard-open');
D.applyDeck();
check('3c: the keyboard up hides Health\'s buttons, as it hides the Map tab\'s', vitalsDeck.hidden, true);
doc.documentElement.classList.remove('keyboard-open');
D.applyDeck();
check('3c: keyboard down: they show again', vitalsDeck.hidden, false);
var store3c = win.localStorage;
win.localStorage = { getItem: function () { return 'never'; }, setItem: function () {} };
D.applyDeck();
check('3c: touch controls Never: no buttons on Health', vitalsDeck.hidden, true);
win.localStorage = store3c;
D.applyDeck();
check('3c: touch controls back on: they show again', vitalsDeck.hidden, false);
['column', 'slim', 'wide'].forEach(function (m) {
    D.mode = m;
    D.applyDeck();
    check('3c: ' + m + ' mode (desktop or tablet): no buttons on Health', vitalsDeck.hidden, true);
});
D.mode = 'phone';
D._drawerActive = null;
D.applyDeck();
check('3c: Health closed: hidden', vitalsDeck.hidden, true);
D.setButtons(null);
D._vitalsDeck = null;
```

In `tools/webclient-tests/touch-frame.js`, old (133, the `Dashboard.deckConnected` check; `onopenBody` is declared at 132):

```js
check(/if \(window\.Dashboard && Dashboard\.deckConnected\) Dashboard\.deckConnected\(\);/.test(onopenBody), 'every new socket reports the deck again (Dashboard.deckConnected in onopen, D40)');
```

New (the line unchanged, three checks after it):

```js
check(/if \(window\.Dashboard && Dashboard\.deckConnected\) Dashboard\.deckConnected\(\);/.test(onopenBody), 'every new socket reports the deck again (Dashboard.deckConnected in onopen, D40)');
check(/<div id="vitals-bars"><\/div><div id="vitals-deck" class="deck-grid" role="group" aria-label="Fight buttons" hidden><\/div>/.test(html), 'the Health tab has its own deck grid right after the bars, hidden until Health opens on a phone (plan 3c, O3 to O5)');
check(/#panel-vitals \.dash-panel-body:has\(> #vitals-deck:not\(\[hidden\]\)\) \{ display: flex;/.test(css) &&
      /> #vitals-bars \{ flex: 1 1 auto; min-width: 0; \}/.test(css) && /#vitals-deck \{ flex: 0 0 auto;/.test(css),
      'while Health\'s buttons show they sit to the right of the bars, which narrow to fit (layout B, O5)');
check(/TD\.healthCells\(st, s, hs\)/.test(dash), 'applyDeck draws Health\'s buttons from touchdeck.js healthCells (plan 3c)');
```

- [ ] **Step 2: Run them to see them fail**

Run: `node tools/jstest/touchdeck-combat.test.js`
Expected: Task 11's 23 rows `ok`, then `TypeError: TD.healthShape is not a function`; exit code not 0.

Run: `node tools/jstest/dashboard-deck.test.js`
Expected: every row up to and including `3c: Health closed: its buttons stay hidden` `ok`, then `TypeError: Cannot read properties of undefined (reading 'cells')` (`_vitalsMemo` does not exist yet).

Run: `node tools/webclient-tests/touch-frame.js`
Expected: three `FAIL` lines, the three new checks; every other check passes.

- [ ] **Step 3: `touchdeck.js`**

Header, old (Task 11's last two header lines before `// Tested by`):

```js
//   deckCells in a fight / fleeOf  the combat top (special attacks drawn plain) and the Map
//                         tab in a fight (plan 3c)
```

New:

```js
//   deckCells in a fight / fleeOf  the combat top (special attacks drawn plain) and the Map
//                         tab in a fight (plan 3c)
//   fightPlaces / healthShape / healthCells  the Health tab's buttons beside the bars (plan 3c)
```

`cells`, old (313-315):

```js
        // The other-exits slot: beside the T on a two-row deck, under it in
        // a sideways phone's three-column side column (mockup frame 9).
        var slot = s.cols >= 4 ? 3 : 2 * s.cols;
```

New:

```js
        var slot = otherSlot(s);
```

`otherSlot`, before the `cells` comment, old (272-274):

```js
    var DARK_COMMAND = 'look';

    // The deck's cells for one model, in slot order (row by row), for a
```

New:

```js
    var DARK_COMMAND = 'look';

    // The other-exits slot: beside the T on a two-row deck, under it in a
    // sideways phone's three-column side column (mockup frame 9). cells
    // and fightPlaces (the Health tab's buttons) both read it.
    function otherSlot(s) { return s.cols >= 4 ? 3 : 2 * s.cols; }

    // The deck's cells for one model, in slot order (row by row), for a
```

The new section, before `patch`'s comment, old (1020-1021):

```js
    // Draws list into deck keeping each button's element where the kind of
    // element is unchanged (D12: a finger down on a button must not lose it
```

New:

```js
    // ---- The Health tab's buttons (plan 3c, owner rulings O3 to O5) -------
    // On a phone an open tab takes the deck's place, so the Health tab
    // carries buttons of its own beside the bars, always while it is open:
    // four rows of two (layout B, O5), the deck's own buttons with the
    // deck's ids (P11), tapped and long pressed through the deck's path
    // (dashboard.js _deckTap, grid "vitals").

    // Where the server puts the named cells on deck grid s (plan 3c K1, and
    // internal/buttons layout.go's places): Flee on the up place; the four
    // special attacks on north, down, west and south; the first two
    // contextual slots on the other-exits cell and the east place, in
    // reading order; on the side column the third on row 5's first cell;
    // Attack on row 2's fourth cell of a two-row deck, row 4's first on the
    // side column.
    function fightPlaces(s) {
        function at(dir) { return T_PLACE[dir][0] * s.cols + T_PLACE[dir][1]; }
        var context = [otherSlot(s), at('east')].sort(function (a, b) { return a - b; });
        if (s.side) context.push((s.rows - 1) * s.cols);
        return {
            flee: at('up'), moves: [at('north'), at('down'), at('west'), at('south')], context: context,
            attack: s.side ? 3 * s.cols : s.cols + 3
        };
    }

    // The Health tab's grid: four rows of two at the deck's button size
    // (one size rule, guard 6): 2 * 48 + 8 + 2 * 8 = 120px wide at 48px.
    function healthShape(deck) { return make(4, 2, deck.button, deck.gap, false, false); }

    // The Health tab's cells for the deck's state st on the deck's grid s,
    // laid on hs (healthShape). A server level open (Attack's pick, a
    // special attack's pick) is drawn whole, as the deck draws it, so a
    // button that opens works here as there. In a fight (O3): Flee and the
    // first contextual slot, the four special attacks, the second and third
    // contextual slots. Out of a fight: Attack, then the top's side list
    // (Top.Side, the special attacks, K29) in the special attacks' places.
    // A place with no button stays an empty slot, so the others keep their
    // places; with nothing to draw (a choice state, no Char.Buttons yet)
    // every slot is empty.
    function healthCells(st, s, hs) {
        if (st.level === 'srv' && st.srv) return levelCells(st.srv, hs, st.page, st.pending);
        var n = hs.rows * hs.cols, out = [], i, top = st.top;
        for (i = 0; i < n; i++) out.push({ kind: 'empty' });
        if (!top || choiceState(top)) return out;
        var p = fightPlaces(s), fight = top.state === 'combat', m = p.moves;
        var where = fight ? [p.flee, p.context[0], m[0], m[1], m[2], m[3], p.context[1], p.context[2]]
                          : [p.attack, -1, m[0], m[1], m[2], m[3], -1, -1];
        var list = fight ? (top.top || [])
                         : (top.top || []).filter(function (b) { return b.cell === p.attack; }).concat(top.side || []);
        list.forEach(function (b) {
            var k = b.kind === 'command' ? where.indexOf(b.cell) : -1;
            if (k >= 0 && k < n) out[k] = srvCell(b, st.pending);
        });
        return out;
    }

    // Draws list into deck keeping each button's element where the kind of
    // element is unchanged (D12: a finger down on a button must not lose it
```

Exports, old (1058):

```js
        choiceCells: choiceCells, mapCells: mapCells, choiceState: choiceState,
```

New:

```js
        choiceCells: choiceCells, mapCells: mapCells, choiceState: choiceState,
        healthShape: healthShape, healthCells: healthCells,
```

- [ ] **Step 4: `dashboard.js`**

Fields, old (183):

```js
    _gridInView: "deck", // "map" while the Map tab's buttons show, else "deck"
```

New:

```js
    _gridInView: "deck", // "map" or "vitals" while that tab's buttons show, else "deck"
    // The Health tab's buttons (touch arc plan 3c, O3 to O5): their grid
    // beside the bars (#vitals-deck) and what it last drew.
    _vitalsDeck: null,
    _vitalsMemo: { sig: "", cells: [], level: "top" },
```

`init`, old (289-293):

```js
      this._mapDeck = document.getElementById("map-deck");
      // One click handler per button grid (plan 2b, 2c). A disabled button
      // gets no click.
      var deckOwner = this;
      [[this._deck, "deck"], [this._mapDeck, "map"]].forEach(function (g) {
```

New:

```js
      this._mapDeck = document.getElementById("map-deck");
      this._vitalsDeck = document.getElementById("vitals-deck");
      // One click handler per button grid (plan 2b, 2c, 3c). A disabled
      // button gets no click.
      var deckOwner = this;
      [[this._deck, "deck"], [this._mapDeck, "map"], [this._vitalsDeck, "vitals"]].forEach(function (g) {
```

`applyDeck`, old (775-776):

```js
        if (this._mapDeck) this._mapDeck.hidden = true;
        this._gridInView = "deck";
```

New (touch controls off: no buttons on Health either):

```js
        if (this._mapDeck) this._mapDeck.hidden = true;
        if (this._vitalsDeck) this._vitalsDeck.hidden = true;
        this._gridInView = "deck";
```

`applyDeck`, old (783-787):

```js
      var showMap = !!this._mapDeck && !keyboard && this.mode === "phone" && this._drawerActive === "map";
      // The grids page differently (the Map's holds fewer exits), so a page
      // number means nothing to the other grid: a change of grid starts at
      // page 0. The level stays shared (D2).
      var inView = showMap ? "map" : "deck";
```

New:

```js
      var showMap = !!this._mapDeck && !keyboard && this.mode === "phone" && this._drawerActive === "map";
      // The Health tab's buttons likewise, with the Health tab open (plan
      // 3c, O3): the keyboard hides them as it hides the Map tab's.
      var showHealth = !!this._vitalsDeck && !keyboard && this.mode === "phone" && this._drawerActive === "vitals";
      // The grids page differently (the Map's holds fewer exits, Health's
      // fewer items), so a page number means nothing to another grid: a
      // change of grid starts at page 0. The level stays shared (D2).
      var inView = showMap ? "map" : (showHealth ? "vitals" : "deck");
```

`applyDeck`, old (829-835):

```js
      for (var mi = 0; mi < cells.length; mi++) {
        if (cells[mi].kind === "menu" && deck.children[mi] && deck.children[mi].setAttribute) {
          deck.children[mi].setAttribute("aria-expanded", bars ? "true" : "false");
        }
      }

      // The Map tab's buttons (plan 2c): on a phone an open tab takes the
```

New:

```js
      for (var mi = 0; mi < cells.length; mi++) {
        if (cells[mi].kind === "menu" && deck.children[mi] && deck.children[mi].setAttribute) {
          deck.children[mi].setAttribute("aria-expanded", bars ? "true" : "false");
        }
      }

      // The Health tab's buttons (plan 3c, O3 to O5): on a phone with the
      // Health tab open, four rows of two beside the bars, in a fight and
      // out of one, from the same state (touchdeck.js healthCells). Column,
      // slim and wide keep Health beside the deck and draw none.
      var vitalsDeck = this._vitalsDeck;
      if (vitalsDeck) {
        vitalsDeck.hidden = !showHealth;
        if (showHealth) {
          var hs = TD.healthShape(s);
          this._sizeDeck(vitalsDeck, hs);
          vitalsDeck.classList.toggle("deck-dead", this._deckMode === "dead");
          this._drawDeck(vitalsDeck, this._vitalsMemo, TD.healthCells(st, s, hs), active);
        }
      }

      // The Map tab's buttons (plan 2c): on a phone an open tab takes the
```

`_deckFingerDown`, old (964-966):

```js
    // A finger went down on cell i of a grid (-1: not on a button).
    _deckFingerDown: function (i, which) {
      var memo = which === "map" ? this._mapMemo : this._deckMemo;
```

New:

```js
    // The grid a tap came from and what it drew: "deck" (the slot), "map"
    // (the Map tab's buttons, plan 2c) or "vitals" (the Health tab's
    // buttons, plan 3c).
    _memoOf: function (which) {
      if (which === "map") return this._mapMemo;
      if (which === "vitals") return this._vitalsMemo;
      return this._deckMemo;
    },

    // A finger went down on cell i of a grid (-1: not on a button).
    _deckFingerDown: function (i, which) {
      var memo = this._memoOf(which);
```

`deckLongPress`, old (1004-1007):

```js
    // A long press on a deck button (longpress.js, D12).
    deckLongPress: function (el) {
      if (!el || !el.getAttribute) return;
      var which = el.parentNode === this._mapDeck ? "map" : "deck";
```

New:

```js
    // A long press on a deck button (longpress.js, D12), in whichever grid
    // holds it.
    deckLongPress: function (el) {
      if (!el || !el.getAttribute) return;
      var p = el.parentNode;
      var which = p === this._mapDeck ? "map" : (p && p === this._vitalsDeck ? "vitals" : "deck");
```

`_deckTap`, old (1016-1021):

```js
    // A tap on cell i of a grid: "deck" (the slot) or "map" (the Map tab's
    // buttons, plan 2c). touchdeck.js tap decides what it does.
    // long: a long press (deckLongPress, plan 3a-2).
    _deckTap: function (i, which, long) {
      var TD = window.TouchDeck;
      var memo = which === "map" ? this._mapMemo : this._deckMemo;
```

New:

```js
    // A tap on cell i of a grid: "deck" (the slot), "map" (the Map tab's
    // buttons, plan 2c) or "vitals" (the Health tab's buttons, plan 3c).
    // touchdeck.js tap decides what it does. long: a long press
    // (deckLongPress, plan 3a-2).
    _deckTap: function (i, which, long) {
      var TD = window.TouchDeck;
      var memo = this._memoOf(which);
```

- [ ] **Step 5: `webclient-pure.html` and `dashboard.css`**

`webclient-pure.html`, old (409):

```html
          <div class="dash-panel-body"><div id="vitals-bars"></div></div>
```

New:

```html
          <!-- The Health tab's buttons (touch arc plan 3c, O3 to O5): on a
               phone with this tab open, four rows of two to the right of
               the bars. Drawn by dashboard.js; hidden otherwise. -->
          <div class="dash-panel-body"><div id="vitals-bars"></div><div id="vitals-deck" class="deck-grid" role="group" aria-label="Fight buttons" hidden></div></div>
```

`dashboard.css`, old (490):

```css
#map-deck { background: transparent; }
```

New (layout B: the mockup's `.side` flex row and `#bars{flex:1;min-width:0}`, on the real elements):

```css
#map-deck { background: transparent; }
/* The Health tab's buttons (touch arc plan 3c, O3 to O5; layout B of the
   owner's mockup health-layouts.html): on a phone, four rows of two to the
   right of the bars, which narrow to fit (the bars flex, the buttons keep
   their size). Only while they show. The grid keeps the deck's dark ground:
   the Health card is vellum, and the brass buttons' contrast pairs are
   measured on the deck's ground (webclient-colours.test.js). */
#panel-vitals .dash-panel-body:has(> #vitals-deck:not([hidden])) { display: flex; align-items: flex-start; gap: 4px; }
#panel-vitals .dash-panel-body:has(> #vitals-deck:not([hidden])) > #vitals-bars { flex: 1 1 auto; min-width: 0; }
#panel-vitals .dash-panel-body:has(> #vitals-deck:not([hidden])) .vitals-composite { min-width: 0; }
#vitals-deck { flex: 0 0 auto; border-radius: 6px; }
```

- [ ] **Step 6: Run them to see them pass**

```bash
node --check _datafiles/html/public/static/js/touchdeck.js
node --check _datafiles/html/public/static/js/dashboard.js
for t in tools/jstest/*.test.js; do node "$t" > /dev/null || echo "FAIL $t"; done
for t in tools/webclient-tests/*.js; do node "$t" > /dev/null || echo "FAIL $t"; done
```

Expected: no output (`touchdeck.test.js`'s pref rows, `vitals-rows.js`, `webclient-vitals-self.test.js` and `webclient-colours.test.js` among them, unchanged and green).

- [ ] **Step 7: Sabotage**

(a) In `healthCells`, swap the fight list's second and third places: change `[p.flee, p.context[0], m[0],` to `[p.flee, m[0], p.context[0],`. Run `node tools/jstest/touchdeck-combat.test.js` and `node tools/jstest/dashboard-deck.test.js`. Expected: `FAIL Health in a fight, upright`, `FAIL Health in a fight, sideways`, `FAIL Health: a slot the server leaves empty keeps the others in their places`, `FAIL Health in a fight: the deck's ids (P11)`, `FAIL 3c, O3: in a fight Health shows Flee, the special attacks and the contextual slots` and `FAIL 3c: the same ids as the deck (P11)`. Restore exactly; re-run.

(b) In `healthCells`, delete `.concat(top.side || [])`. Run the same two files. Expected: `FAIL Health out of a fight: [Attack, empty], ...`, `FAIL Health out of a fight, sideways`, `FAIL Health out of a fight: a special attack not sent leaves its place empty`, `FAIL Health asleep`, `FAIL Health: a special attack opens its pick ...`, `FAIL 3c, O3, O5: Health open out of a fight ...` and `FAIL 3c, O3: a special attack there presses its id, as on the deck`. Restore exactly; re-run.

(c) In `healthCells`, delete the line `if (st.level === 'srv' && st.srv) return levelCells(st.srv, hs, st.page, st.pending);`. Run the same two files. Expected: `FAIL Health: an open level (Attack's pick) is drawn whole on Health's grid, Back first`, `FAIL 3c: the pick is drawn on Health's grid, Back first` and `FAIL 3c: a pick there presses its id, and Health shows its buttons again`. Restore exactly; re-run.

(d) In `fightPlaces`, delete the line `if (s.side) context.push((s.rows - 1) * s.cols);`. Run `node tools/jstest/touchdeck-combat.test.js`. Expected: `FAIL Health in a fight, sideways: Potion (row 5's first cell) is the third contextual slot` (got `"empty"` last). Restore exactly; re-run.

(e) In `fightPlaces`, change `attack: s.side ? 3 * s.cols : s.cols + 3` to `attack: s.cols + 3`. Run the same file. Expected: `FAIL Health out of a fight, sideways: the same places from the side column's cells` (got `"empty"` first). Restore exactly; re-run.
(d) and (e) are superseded in build by DD22 (`fightPlaces` is gone). Their replacement: in `internal/buttons/layout.go`'s `healthSlots`, swap the context-1 and context-2 slots; `TestBuildTop_EachButtonNamesItsHealthSlot` fails on "in a fight". In `touchdeck.js`'s `healthCells`, ignore `b.health`; the Health rows in `touchdeck-combat.test.js` fail.

(f) In `applyDeck`, delete `this.mode === "phone" && ` from the `showHealth` line. Run `node tools/jstest/dashboard-deck.test.js`. Expected: `FAIL 3c: column mode (desktop or tablet): no buttons on Health`, and the same for `slim` and `wide`. Restore exactly; re-run.

(g) In `applyDeck`, delete `!keyboard && ` from the `showHealth` line. Run the same file. Expected: `FAIL 3c: the keyboard up hides Health's buttons, as it hides the Map tab's`. Restore exactly; re-run.

(h) In `applyDeck`'s touch-controls-off branch, delete the line `if (this._vitalsDeck) this._vitalsDeck.hidden = true;`. Run the same file. Expected: `FAIL 3c: touch controls Never: no buttons on Health`. Restore exactly; re-run.

(i) In `deckLongPress`, change the `which` line to `var which = p === this._mapDeck ? "map" : "deck";`. Run the same file. Expected: `FAIL 3c: a long press in Health's grid is that grid's (Kick, where the deck's cell 4 is empty)`. Restore exactly; re-run.

(j) In `_memoOf`, delete the line `if (which === "vitals") return this._vitalsMemo;`. Run the same file. Expected: `FAIL 3c, O3: a special attack there presses its id, as on the deck`, `FAIL 3c, O3: Attack there opens its pick`, `FAIL 3c: the pick is drawn on Health's grid`, `FAIL 3c: a pick there presses its id`, `FAIL 3c: a long press in Health's grid is that grid's` and `FAIL 3c: a finger down there remembers that grid's cell`. (Flee's row passes either way: Flee is cell 0 on both grids.) Restore exactly; re-run: no `FAIL`.

- [ ] **Step 8: Commit**

```bash
git add _datafiles/html/public/static/js/touchdeck.js _datafiles/html/public/static/js/dashboard.js _datafiles/html/public/webclient-pure.html _datafiles/html/public/static/css/dashboard.css tools/jstest/touchdeck-combat.test.js tools/jstest/dashboard-deck.test.js tools/webclient-tests/touch-frame.js
git commit -F - <<'EOF'
feat(touch): the Health tab's buttons beside the bars (3c O3 to O5, #779)

On a phone with the Health tab open, a grid of four rows of two sits to
the right of the bars, which narrow to fit (#vitals-deck, the owner's
layout B). In a fight it holds Flee, the special attacks and the
contextual slots; out of a fight Attack and the special attacks the
server sends in Top.Side. Each button is the deck's own (same id, same
tap, long press and Open), and a level it opens (Attack's pick) is
drawn on the same grid. Touch controls Never, the keyboard up, or the
column, slim and wide layouts draw none. Health never opens by itself.
cells and the Health grid share otherSlot; the three grids share
_memoOf.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 13: Docs: `context.md` files, `docs/README.md`, the spec, patch notes

**Files:**
- Modify: `internal/buttons/context.md`, `internal/actions/context.md`, `internal/items/context.md`, `internal/configs/context.md`, `internal/usercommands/context.md`, `internal/mobcommands/context.md`, `internal/users/context.md`, `internal/prompt/context.md`, `internal/guards/context.md`, `internal/behaviortree/context.md`, `modules/gmcp/context.md`
- Modify: `docs/roadmaps/TOUCH_ARC_ROADMAP.md` (the combat Y bullet, lines 68-73; the Panels table's Health row, line 162)
- Modify: `docs/README.md` (rows 110 `tools/jstest/`, 223 `internal/buttons/context.md`, 444 `touchdeck.js`; a new plan row after 419; a block of new-file rows after 251)
- Modify: `docs/superpowers/specs/2026-11-27-touch-command-bar-design.md` (section 2's corrections, after the last F row; section 5's sideways combat row, line 169; D31, line 143; P17, marked superseded by O1 where the spec states it: D25 line 137, section 8's interim line 275, section 15's P17 row line 361; section 14's 3c row in the plans table, line 331)
- Modify: `docs/PATCH_NOTES.md` (a new entry at the top)

Read each file before you edit it; every symbol you name must exist on the branch (`codegraph_search`, or `Select-String -Path internal\<pkg>\*.go -Pattern '^(func|type|const|var)\s'`).

- [ ] **Step 1: Each `context.md`**

Add, in each package's own voice and in the section that already covers the nearest topic:
- `internal/buttons`: the combat cells (`CellFlee`, `CellMove1` to `CellMove4`, `CellContext1` to `CellContext3`, `CellActing`), their places upright and sideways (K1), their kinds (`combat-move`, `contextual`) in `cellKinds`, that the T, other-exits and `shortcut-1` cells are not shown in a fight; `CellActing` taking the other-exits place only when the room has no other exits, through `HasOtherExits`; the fight record (`Fight`, `FightOf`, `SetFight`, `EndFight`, cleared by a build out of combat and by `Forget`, safe because builds and presses run on the main loop); `Context.Memo`; `Button.Plain` (json `plain`: a special attack drawn without the dotted edge, set by `placedButton` for a `combat-move` cell, O6); `Top.Side` (json `side`: out of a fight, free and asleep, the four move cells' buttons for the Health tab, built by `sideButtons` and never on the grid; `sideShown` lets `currentFace` press and open them as the deck's, O3, K29); `providerButton` is now `placedButton` with the grid rule. Update the file list with `fight.go`, and the `Char.Buttons` field list (34) with `plain` and `side`.
- `internal/actions`: `player_moves.go` (`PlayerMove`, `MoveAim*`, `PlayerMoves`, `PlayerMoveFor`, `MoveAvailable`, `CarriedThrowables`, and that `CommandIsReady` now reads the same gates), `hostility.go` (`HostileTo`, the rule `lookfortrouble` used inline), `healing_potion.go` (`IsHealingPotion`, `FirstHealingPotion`; the planner and companion are not wired, K10).
- `internal/items`: `ItemSpec.IsThrowable`, the one throwable test (throw, the bandolier routing, the spoiled-grenade checks, `AmbientBeneficial` and `actions.CarriedThrowables` call it).
- `internal/configs`: `config.touch.go` (`Touch.CombatMoveOrder`, `GetTouchConfig`, its `Validate`).
- `internal/usercommands`: `touch_combat.go` (Flee, the moves, `combatTargetRef`; out of a fight the move cells fill `Top.Side` and press as Attack's long level does), `touch_combat_context.go` (the contextual ranking, `CellActing`'s Cancel), `touch_attack.go` (Attack's tap, pick and moves level, the screen reader's "Special attacks" item, `attackScanOf`); `assistMemberNamed` shared by `assist` and the Assist slot; `throw` and the spoiled-grenade check reading `items.ItemSpec.IsThrowable`; every `StartPrompt` caller returns when the prompt is nil (refused in a fight, O1).
- `internal/mobcommands`: `lookfortrouble` calls `actions.HostileTo`.
- `internal/users`: no question in a fight (O1): `StartPrompt` refuses in a fight with "You can't do that while fighting." and returns nil, dropping first any prompt still open (K23); a fight drops any open prompt, modal too, through `clearPromptForRuleLocked` and `takeMenuAndPromptForRule` (renamed from `clearNonModalPromptLocked` and `takeMenuAndNonModalPrompt`), with "You break off as the fight begins.". K31: a dropped masked question sets `secretLineAside`; `DiscardSecretLine` drops the next hand-typed line with `SecretLineAsideLine`, and `SyncTextMask` keeps the input masked until then (add it beside the #868 text-mask notes, 885). Fix the lines that say otherwise: the `StartPrompt` bullet (799), the "non-modal prompt only on a NEW interrupt" bullet (820) and the API line (868, "returns nil in a fight").
- `internal/behaviortree`: the amount prompt paragraph (879, `users.StartPrompt(PortalStakeCommand, "")`): `startStakePrompt` returns when `StartPrompt` returns nil, which it does in a fight (O1); the talk that opens it cannot be open in a fight anyway (S49, S52).
- `internal/prompt`: the `NonModal` and `OpenedUnder` bullets (83-88): a fight closes any prompt, and `OpenedUnder` is never `CloseCombat`.
- `internal/guards`: `prompt_nil_check_guard_test.go`, every `StartPrompt` caller tests for nil and returns on the next statement.
- `modules/gmcp`: `Char.Buttons {state, top, reset, note}` (724) gains `side`, and a button gains `plain`.

- [ ] **Step 2: `docs/README.md`**

- Row 110 (`tools/jstest/`), append: `Added 2026-12-02 (touch arc plan 3c): touchdeck-combat.test.js (the combat top's cells upright and sideways, the special attacks drawn plain, the Map tab per fight state, Health's buttons beside the bars in and out of a fight); dashboard-deck.test.js also covers the Map tab in a fight and Health's buttons (taps, long press, a pick drawn on Health, the keyboard, touch controls Never and the non-phone layouts); touchdeck-buttons.test.js's combat row.` Match the wording to what Tasks 11 and 12 built before pasting.
- Row 223 (`internal/buttons/context.md`), append: `Plan 3c adds the combat cells, fight.go (the fight record, tested in fight_test.go), Context.Memo (context_test.go), Button.Plain for the special attacks and Top.Side, their buttons out of a fight (side_test.go).` (The README names `internal/buttons` files in this one row, so the package's new files go here and get no rows of their own.)
- Row 444 (`touchdeck.js`), append: `Plan 3c: the combat top (the special attacks drawn plain, from each button's plain), the Map tab in a fight (fleeOf), and the Health tab's buttons beside the bars (fightPlaces, healthShape, healthCells), from the top and its side list. Tested also by touchdeck-combat.test.js.`
- A new row after 419 for this plan: `| [superpowers/plans/2026-12-02-touch-command-bar-3c-attack-combat.md](superpowers/plans/2026-12-02-touch-command-bar-3c-attack-combat.md) | Touch arc plan 3c (#779), Attack and the combat state, with the owner's rulings O1 to O7 of 2026-12-02: Touch.CombatMoveOrder; actions.PlayerMoves, MoveAvailable (CommandIsReady reads the same gates), HostileTo (lookfortrouble calls it), IsHealingPotion; the combat cells, fight record, Memo, Plain and Side in internal/buttons; Flee, the four special attacks, the contextual slots and Cancel; the Attack role; no questions in a fight (users.StartPrompt refuses, a fight drops an open question; guards/prompt_nil_check_guard_test.go); guards 1 to 6 and 9 for the combat state; the client's combat top, Map tab and Health's buttons; Malia's S21 check |`
- The README gives single files of `internal/actions`, `internal/usercommands`, `internal/guards`, `internal/configs`, `internal/items` and `internal/mobcommands` rows of their own (for example `internal/actions/visible_here.go` 226, `internal/usercommands/touch_choices_guard_test.go` 251, `internal/guards/touch_coverage_guard_test.go` 225, `internal/configs/config.balance_bloom_test.go` 330, `internal/mobcommands/pathto_route_test.go` 282). So each new file of those packages gets a row. Insert this block directly after the row whose link is `../internal/usercommands/touch_choices_guard_test.go` (line 251 on master), which keeps the touch arc's rows together:

```markdown
| [`../internal/configs/config.touch.go`](../internal/configs/config.touch.go) | Touch arc plan 3c (#779, D35): the `Touch` config section with `CombatMoveOrder`, the order the fight's four special moves are picked in; `Validate` trims, lowercases and drops repeats, and an empty list takes the default. Tests in `config.touch_test.go` |
| [`../internal/actions/player_moves.go`](../internal/actions/player_moves.go) | Touch arc plan 3c (#779, D11): `PlayerMoves`, the player special moves with their button words and how each aims; `MoveAvailable`, whether a character can do a move at all, whose per-verb checks `CommandIsReady` also calls; `CarriedThrowables`. Tests in `player_moves_test.go` |
| [`../internal/actions/hostility.go`](../internal/actions/hostility.go) | Touch arc plan 3c (#779, D20): `HostileTo`, whether a mob is hostile to a player (already fighting them, or the rule a mob uses to pick a fight, which `mobcommands/lookfortrouble.go` now calls). Tests in `hostility_test.go` |
| [`../internal/mobcommands/lookfortrouble_players_test.go`](../internal/mobcommands/lookfortrouble_players_test.go) | Touch arc plan 3c: which players `lookfortrouble` picks a fight with, pinned before the rule moved into `actions.HostileTo` |
| [`../internal/actions/healing_potion.go`](../internal/actions/healing_potion.go) | Touch arc plan 3c (#779): `IsHealingPotion` (a drinkable potion whose condition restores health) and `FirstHealingPotion` (the first one carried, in quaff's order). Tests in `healing_potion_test.go`; `healing_potion_shipped_test.go` pins which shipped potions qualify |
| [`../internal/items/itemspec_throwable_test.go`](../internal/items/itemspec_throwable_test.go) | Touch arc plan 3c: `ItemSpec.IsThrowable`, the one throwable test |
| [`../internal/usercommands/player_moves_guard_test.go`](../internal/usercommands/player_moves_guard_test.go) | Touch arc plan 3c, spec guard 3's table half: every deck move is a player command allowed in a fight and none is a Rhetoric verb |
| [`../internal/usercommands/touch_combat.go`](../internal/usercommands/touch_combat.go) | Touch arc plan 3c (#779): Flee and the four special-move cells of the combat deck, settled once per fight from `Touch.CombatMoveOrder`, and `combatTargetRef`. Tests in `touch_combat_test.go` |
| [`../internal/usercommands/touch_combat_context.go`](../internal/usercommands/touch_combat_context.go) | Touch arc plan 3c (#779, D9): the fight's contextual cells (Cancel, Taunt, Assist, a healing potion) in rank order, and Cancel's acting cell out of a fight. Tests in `touch_combat_test.go` |
| [`../internal/usercommands/touch_attack.go`](../internal/usercommands/touch_attack.go) | Touch arc plan 3c (#779, spec 7.2): the Attack button's tap, its pick of what may be attacked, and its long press's list of special attacks, with a screen reader's "Special attacks" item. Tests in `touch_attack_test.go` |
| [`../internal/usercommands/prompt_fight_test.go`](../internal/usercommands/prompt_fight_test.go) | Touch arc plan 3c, owner ruling O1: password, picklock and guild disband are refused in a fight, and a question open when a fight starts is dropped and never answered |
| [`../internal/guards/prompt_nil_check_guard_test.go`](../internal/guards/prompt_nil_check_guard_test.go) | Plan 3c O1: every `StartPrompt` call in `internal/` and `modules/` is assigned to a name and tested for nil and returned on the next statement (it is nil in a fight); a call anywhere else is flagged; `TestPromptNilCheckProblems_CanFail` proves it can fail |
| [`../world_secret_line_test.go`](../world_secret_line_test.go) | Plan 3c K31: when a fight drops a masked password question, `processInput` sets the next typed line aside unsent ("You set that aside; nothing was sent."), so a half-typed password never runs as `say` or `chat`; the line after it, and any button press, run as usual |
| [`../internal/usercommands/touch_combat_guard_test.go`](../internal/usercommands/touch_combat_guard_test.go) | Guards 1, 4, 5 and 6 of the touch arc for the combat state (plan 3c), on the real providers, with can-fail partners |
| [`../internal/guards/touch_combat_move_order_guard_test.go`](../internal/guards/touch_combat_move_order_guard_test.go) | Touch arc plan 3c, spec guard 3's config half: the shipped `Touch.CombatMoveOrder` names only player special moves, no Rhetoric verb, no repeat and no move that needs an item |
```

Before pasting, confirm each file exists on the branch (`git ls-files <path>`) and that each sentence matches what the task built; a test file named here must be the one the task created.

- [ ] **Step 3: The spec and the roadmap**

In section 2's corrections, after the last F row, add one row per correction this plan made to the spec's facts (the plan's Corrections table: F34, D11, D25, section 5's sideways combat row, section 8's interim), each with the source line the plan cites. In section 5's Cells table (line 169), replace the sideways Combat cell's last clause `row 5's shortcut cells stay for dropped buffs` with `row 5's first cell holds the third contextual slot (P8), and the second stays for a dropped condition (plan 3g)`. P17 (Flee kept over a question in a fight) is superseded by O1: mark it so where the spec states it (D25, line 137; section 8's interim, 275; section 15's P17 row, 361), with "No question is asked in a fight: a command that would ask one is refused, and a question open when a fight starts is dropped (owner, 2026-12-02, O1)". In section 14's plans table (line 331, the `3c` row), mark 3c built, naming this plan's file and the owner's rulings O1 to O7 as this plan's "Owner rulings recorded" section quotes them (quote him; do not write a summary as his ruling).

D31 (line 143): its last sentence, "Health's Y carries Flee, the four moves and the two contextual slots in the combat order", and its prompt clause "except Flee in a fight (D25)" predate O1 and O3 to O5. Rewrite the Health sentence to: "The Health tab, opened by the player, always carries buttons to the right of the bars, four rows of two, and the bars narrow to fit: in a fight Flee, the four special attacks and the contextual slots; out of a fight Attack and the special attacks (owner, 2026-12-02, O3: \"it is also less confusing if it is just always there, like move buttons on the map. yes to buttons on health panel\"; O5: \"B, we'll live with the narrower bar\"). Health never opens by itself and nothing is remembered per account (O4: \"1. no, you should have to open it. real estate is at a premium on a phone\")." Drop "except Flee in a fight (D25)" with a pointer to O1 (no question is open in a fight).

In `docs/roadmaps/TOUCH_ARC_ROADMAP.md`, read lines 60-75 and 158-163 first. Replace the "In combat with Health open (Y)" bullet (68-73: Y becomes the player's combat default, closing Health returns to X, the choice stored on the device keyed by account name) with: "**Health's buttons (owner, 2026-12-02, plan 3c O3 to O5):** while the player has the Health tab open on a phone, its buttons are always there, to the right of the bars in four rows of two, and the bars narrow to fit: in a fight Flee, the special attacks and the slots the fight brings forward; out of a fight Attack and the special attacks. The owner: \"it is also less confusing if it is just always there, like move buttons on the map. yes to buttons on health panel\"; \"1. no, you should have to open it. real estate is at a premium on a phone\"; \"B, we'll live with the narrower bar\". Health never opens by itself, and nothing is stored per account." In the Panels table (162), replace the Health row's direction, "The combat Y variant (bars plus Flee and combat buttons) when opened during a fight", with "Buttons to the right of the bars whenever the tab is open: in a fight Flee, the special attacks and the contextual slots; out of a fight Attack and the special attacks (plan 3c, owner rulings O3 to O5)". That Panels Health row, and the Health sentence in `internal/buttons` or the dashboard's notes where Task 13 writes it, also name O8 (owner, 2026-12-02: "1 is fine. We should only need it during combat when the buttons are in play"): in a fight the Health card takes the Map's taller card (45% upright, the Map's 156px floor), sideways its buttons are two rows of four, and out of a fight it keeps 30% and its buttons may scroll. Quote the owner's words exactly as "Owner rulings recorded" gives them; do not present a summary as his words.

- [ ] **Step 4: Patch notes**

At the top of `docs/PATCH_NOTES.md` (player copy: plain words, no numbers for damage or time, 80-character lines are not needed in this file, no dashes):

```markdown
## 2026-12-02: Fighting by touch

- On a phone or tablet, the Attack button now works. Tap it to attack the one creature here that wants a fight. When there is more than one, or none that is hostile, it shows a list to choose from. Press and hold Attack for your special attacks.
- In a fight, the arrows give way to Flee in the top left and up to four of your special attacks. When a special attack is used, all of them dim until you can use one again; you can still tap a dim one, and the game tells you why it waits.
- A few buttons with a dotted edge come and go as the fight changes: Taunt when someone else is holding your foe, Assist when a party member is fighting something you are not and your auto attack is off, Potion when you carry one that heals, and Cancel while you are casting or busy.
- The Map tab shows Flee in a fight.
- On a phone, the Health tab shows your fight buttons beside your bars. Out of a fight, Attack and your special attacks; in a fight, Flee, your special attacks and the buttons the fight brings forward.
- You can't change your password, start picking a lock that is not on your keyring yet, or answer any other question in the middle of a fight. You can still pick a lock already on your keyring. A question you had open is dropped when a fight starts. This is the same whether you tap or type.
- If a fight starts while you are typing your password, the next line you send is set aside and never sent, so your password can't end up said aloud or in a chat. The game tells you when it does this.
- Screen reader users find the special attacks at the end of Attack's list.
```

- [ ] **Step 5: The context audit**

Run: `python tools/context_md_audit.py 2>&1 | head -4`, here and in the main checkout on master.
Expected: phantom counts no higher than master's.

- [ ] **Step 6: Commit**

```bash
git -C C:/tmp/dogmud-touch-3c add internal/buttons/context.md internal/actions/context.md internal/items/context.md internal/configs/context.md internal/usercommands/context.md internal/mobcommands/context.md internal/users/context.md internal/prompt/context.md internal/guards/context.md internal/behaviortree/context.md modules/gmcp/context.md docs/README.md docs/superpowers/specs/2026-11-27-touch-command-bar-design.md docs/roadmaps/TOUCH_ARC_ROADMAP.md docs/PATCH_NOTES.md
git -C C:/tmp/dogmud-touch-3c commit -F - <<'EOF'
docs: plan 3c's packages, files, spec and patch notes (#779)

Each package context names what plan 3c added (the combat cells and
fight record, PlayerMoves and MoveAvailable, HostileTo, IsHealingPotion,
Touch.CombatMoveOrder, Plain and Side, no questions in a fight), the README
lists the new files and the plan, the spec records its corrections, and
the patch notes tell players how fighting by touch works.

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

---

### Task 14: Full gate and the headless check

- [ ] **Step 1: gofmt**

Run: `gofmt -l internal/ modules/ *.go`
Expected: no output.

- [ ] **Step 2: Build and the whole suite**

Run: `go build ./... && go test ./... -count=1 2>&1 | tail -40`
Expected: every package `ok` or `no test files`.

- [ ] **Step 3: Guard 9's time step as CI runs it**

Run: `go test -run "^TestButtonsWatch_TheRoundBuildTakesAtMostFourTimesTheRoomInfoCheck$" -count=1 -timeout 300s ./modules/gmcp/` (`.github/actions/codegen-and-test/action.yml:86-88`). Then `grep -rn "skipTimingUnderRace" modules/gmcp/*_test.go`: every test that calls it must match that pattern, or it runs nowhere in CI (the step's own comment, 77-85). Task 10 adds none; if one appears, widen the pattern in the action in this task's commit.
Expected: `ok`, and no caller outside the pattern.

- [ ] **Step 4: Lint at CI's pin**

Run: `bash tools/lint.sh`
Expected: `0 issues.`

- [ ] **Step 5: The JavaScript job** (CI's three loops)

```bash
git ls-files '*.js' | while IFS= read -r f; do case "$f" in *.min.js) continue;; esac; if [ -f .jshintignore ] && grep -Fxq "$f" .jshintignore; then continue; fi; node --check "$f" || echo "SYNTAX $f"; done
for t in tools/jstest/*.test.js; do node "$t" > /dev/null || echo "FAIL $t"; done
for t in tools/webclient-tests/*.js; do node "$t" > /dev/null || echo "FAIL $t"; done
```

Expected: no `SYNTAX` and no `FAIL` lines.

- [ ] **Step 6: Boot smoke**

Run: `DOGMUD_BOOT_SMOKE=1 go test . -run TestSmoke -count=1`
Expected: `ok`.

- [ ] **Step 7: The headless check: a fight in The Proving**

This is a harness check, not an owner test, so it seats the admin playtest profile (Human, species 1: `body_parts: [arms, hands, legs, eyes, mouth, skin]`, `_datafiles/world/dogmud/species/1-human.yaml:8`; a practice sword, item 10002) directly in room 6262 through the playtest materializer, as plan 3f's Task 11 did for Hub Square. The Straw Effigy (mob 9614) is a practice dummy: its blows, if any land, are too soft to matter, and it survives the run.

Boot on private ports with the fixed exe path (Windows Firewall keys its rule on it; never a new path, which pops a security dialog console). Git Bash:

```bash
S="<scratchpad, full path>"
mkdir -p "$S/live3c"
git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree list | grep -q "C:/tmp/dogmud-boot-check" || git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree add --detach C:/tmp/dogmud-boot-check master
cd C:/tmp/dogmud-touch-3c && go build -o C:/tmp/dogmud-boot-check/boot-check.exe .
rm -rf _datafiles/world/dogmud/mobs.instances _datafiles/world/dogmud/rooms.instances
printf 'Network:\n  TelnetPort: [43333]\n  LocalPort: 19999\n  HttpPort: 18090\n  AIPort: 45555\nPlaytest:\n  ProfilesManifest: %s/live3c/manifest.yaml\n' "$S" > "$S/boot-override.yaml"
printf 'entries:\n  - profile: admin\n    start_room: 6262\n' > "$S/live3c/manifest.yaml"
```

PowerShell, one call:

```powershell
$S = "<scratchpad, full path>"
$env:CONFIG_PATH = "$S/boot-override.yaml"
$srv = Start-Process -FilePath "C:/tmp/dogmud-boot-check/boot-check.exe" -WorkingDirectory "C:/tmp/dogmud-touch-3c" -NoNewWindow -PassThru -RedirectStandardOutput "$S/boot.log" -RedirectStandardError "$S/boot-err.log"
"server pid $($srv.Id)"
```

Record the PID. Wait (a Monitor until-loop, never a sleep loop) for `Select-String -Path "$S/boot.log","$S/boot-err.log" -Pattern 'Server Ready' -Quiet`; check `Select-String ... -Pattern '^panic:|goroutine [0-9]+ \[running\]|runtime error'` prints nothing. Read `$S/live3c/creds.json` for the login (one player, profile `admin`, room 6262).

Write `"$S/shots.json"` for `tools/webshot/live-shot.js` with `"url": "http://127.0.0.1:18090/webclient-pure.html"`, the Edge path, `"profileDir": "<S>/edge-profile"`, and two sessions with the creds' username and password: `emulate {width: 360, height: 800, dpr: 3, mobile: true, touch: true}` (tag `360`) and `{width: 780, height: 304, dpr: 3, mobile: true, touch: true}` (tag `780`). Each session's steps (`<tag>` filled in; `__press` as in plan 3f's Task 11, matching a `#touch-deck button.deck-srv` by its text):

```json
[
  { "wait": 3000 },
  { "eval": "window.__press = function (label) { var b = [].slice.call(document.querySelectorAll('#touch-deck button.deck-srv')).filter(function (x) { return x.textContent === label; })[0]; if (!b) return 'no ' + label; b.click(); return 'tapped ' + b.textContent; }, true" },
  { "eval": "window.__deck = function () { return [(Dashboard._deckState.top || {}).state, [...document.querySelectorAll('#touch-deck button')].map(function (b) { return [b.textContent, b.className]; })]; }, true" },
  { "eval": "window.__health = function () { var g = document.getElementById('vitals-deck'), r = function (id) { return Math.round(document.getElementById(id).getBoundingClientRect().width); }; return [Dashboard._drawerActive, g.hidden, [].slice.call(g.children).map(function (b) { return [b.textContent, b.className]; }), r('vitals-deck'), r('vitals-bars'), (function () { var d = document.getElementById('dash-drawer'), gb = Math.round(g.getBoundingClientRect().bottom), db = Math.round(d.getBoundingClientRect().bottom); return [d.classList.contains('deck-fight'), g.style.getPropertyValue('--deck-cols'), gb, db, gb <= db]; })()]; }, true" },
  { "eval": "((GMCPStructs.Room || {}).Info || {}).name" },
  { "eval": "__deck()" },
  { "eval": "document.querySelector('#dash-tabbar .gtab[data-panel=\"vitals\"]').click()" },
  { "wait": 1500 },
  { "eval": "__health()" },
  { "shot": "C:/tmp/dogmud-touch-3c/shot-<tag>-health-free.png" },
  { "eval": "document.querySelector('#dash-tabbar .gtab[data-panel=\"vitals\"]').click()" },
  { "wait": 1500 },
  { "eval": "Dashboard._drawerActive" },
  { "eval": "__press('Attack')" },
  { "wait": 2000 },
  { "eval": "__deck()" },
  { "shot": "C:/tmp/dogmud-touch-3c/shot-<tag>-pick.png" },
  { "send": "attack effigy", "after": 3000 },
  { "eval": "__deck()" },
  { "shot": "C:/tmp/dogmud-touch-3c/shot-<tag>-fight.png" },
  { "send": "password", "after": 2000 },
  { "eval": "__deck()" },
  { "shot": "C:/tmp/dogmud-touch-3c/shot-<tag>-password.png" },
  { "eval": "document.querySelector('#dash-tabbar .gtab[data-panel=\"vitals\"]').click()" },
  { "wait": 1500 },
  { "eval": "__health()" },
  { "shot": "C:/tmp/dogmud-touch-3c/shot-<tag>-health-fight.png" },
  { "send": "flee", "after": 3000 },
  { "eval": "__deck()" }
]
```

The Health tab is the phone tab bar's `button.gtab` with `data-panel="vitals"` inside `#dash-tabbar` (`dashboard.js:79-80` set the class and `dataset.panel`, `:1070` the bar's id, `:25` names the panel `vitals`); a second click on the open tab closes it (`dashboard.js:1060-1066`). The clicks have no `, true` after them, so a selector that matches nothing throws and the step reports the error instead of passing quietly. If the selector misses on the branch, read `dashboard.js`'s tab bar and use its own; never guess. Run `node tools/webshot/live-shot.js "$S/shots.json"`. Expected, for each session:
- Room name `"The Proving"`.
- Before the fight: state `"free"`, the T and Attack present, no `flee` text.
- Health opened before the fight (O3): `__health()` gives `"vitals"`, `false` (shown), eight cells in four rows of two (an empty place is a `deck-slot` div, `touchdeck.js render`): `Attack` first, then one to four special attacks in the third to sixth cells, each a verb `MoveAvailable` allows for this character (cross-check: run `actions.MoveAvailable` for the admin profile in a test or read Task 2's table; do not accept a move the table refuses), each with no `deck-shortcut` class (O6); the rest `deck-slot`. On the 360 session the grid is 120px wide and the bars about 220px (the card's 344px less the grid and the 4px gap; unverified until this run, record the number). The last element (O8, DD23) is `[false, "2", ...]` on the 360 session and `[false, "4", ...]` on the 780 (two rows of four sideways): no `deck-fight` out of a fight, so the card keeps 30% and the grid's bottom may lie below the card's (its buttons scroll; record the two numbers). Closing Health gives `null`.
- After tapping Attack: a level listing `Straw Effigy` and not `Dewey` (the effigy is not hostile, so the tap opens the pick, K13).
- After `attack effigy`: state `"combat"`; `Flee` in the first cell; one to four special attacks in the move cells, the same verbs as on Health before the fight; the T's arrows and the other-exits button absent; Attack where it was, and Interact where it was when something here offers it; Target, Cast and More are not built yet (only Interact and, after this plan, Attack register a provider), so their places are empty `deck-slot` cells, as before the fight.
- After `password` (O1): state still `"combat"` and the deck unchanged (no greyed cells, no question); the password shot shows "You can't do that while fighting." as the last game line. The game window is drawn on a canvas, so the line is read from the shot; Task 9's `TestPromptFight_QuestionsAreRefusedInAFight/password` pins the text.
- Health opened in the fight (O3): `__health()` gives `"vitals"`, `false`, `Flee` first, then the first contextual slot (or a `deck-slot`), the special attacks in the third to sixth cells, the second and third contextual slots last; the widths as before the fight. The last element (O8, DD23) is `[true, "2", gb, db, true]` on the 360 session and `[true, "4", gb, db, true]` on the 780: the card carries `deck-fight`, and the grid's bottom (`gb`) lies inside `#dash-drawer`'s box (`db`), so every button shows without a scroll, upright and sideways. A `false` last is a failure: record both numbers and stop.
- After `flee`: the effigy may block it; record what `__deck()` shows (unverified: whether the admin profile holds quest 28; if it does, Task 20 refuses the flee and the step records Dewey's line instead).

Then read every screenshot: Health before the fight (Attack and the special attacks to the right of the bars), the pick, the fight top (upright and in the 5 by 3 side column with Menu last), the password refusal line, Health in the fight (Flee and the special attacks to the right of the bars). On both Health shots, check no button and no bar label is cut off, and the HP, SP and CP numbers still read in the narrowed bars (DD5's width is unverified until these shots). Stop the server by its PID only.

- [ ] **Step 8: Commit anything the gate changed**

If Steps 1 to 7 changed nothing, there is nothing to commit. Otherwise `git add` each changed file by name and commit with a message naming the step that found it.

---

### Task 15: PR

- [ ] **Step 1: Push and open the PR**

```bash
git -C C:/tmp/dogmud-touch-3c push -u origin feature/touch-command-bar-3c
gh pr create --repo pruuk/DOGMud --base master --head feature/touch-command-bar-3c --title "Touch plan 3c: Attack and the combat state (#779)" --body-file "<scratchpad>/pr-3c.md"
```

Write `pr-3c.md` first (Write tool): a summary of what a player sees, the task list, the gate's results with their numbers, the headless check's findings with the screenshots' paths, the owner's rulings O1 to O7 quoted as "Owner rulings recorded" gives them (O1 is a game rule every client sees: say so first), then K31 in its own short section, labelled as a security call taken without asking: what the player sees ("You set that aside; nothing was sent."), why (a password typed as a fight starts would otherwise run as a command, and `.` is say), and K31's "If wrong" alternatives for the owner to pick from, and "Refs #779" (never "closes" or "fixes": #779 stays open for 3b, 3d, 3e and 3g). End with the line `🤖 Generated with [Claude Code](https://claude.com/claude-code)`.

- [ ] **Step 2: File the handed-on issues**

Search first (`gh issue list --repo pruuk/DOGMud --search "healing potion planner"`), then one issue for the two items under "Not wired, for the owner" and "Not unified" below, labelled `owner-decision`, with `--repo pruuk/DOGMud`.

- [ ] **Step 3: CI**

Watch the checks (`gh pr checks <n> --repo pruuk/DOGMud`) until every one passes. A failure is fixed on the branch and pushed; never re-run a red check without reading its log.

- [ ] **Step 4: Merge, after Task 16**

Once Malia's check passes and CI is green: `gh pr merge <n> --repo pruuk/DOGMud --merge`. Then, in the main checkout: `git pull`, `git worktree remove C:/tmp/dogmud-touch-3c`, `git branch -d feature/touch-command-bar-3c`, and comment on #779 with what shipped. The owner deploys; do not.

---

### Task 16: Malia's check on the S21

The owner's rules: a test a player can see, ordinary player steps only (no teleport, spawn or admin), logins from real creation (`new`), easy names. The fixture is the tutorial's practice ring, The Proving (room 6262): a new character reaches it by following the tutorial north from The Threshold (6258), and it holds the Straw Effigy (mob 9614: `hostile: false`, `behavior_archetype: combat_passive`, a very large health pool so it survives the lesson) and Dewey (mob 9491, never attackable). The quest moves the player on after `flee` (quest 28's `fled` step, `_datafiles/world/dogmud/quests/28-waking_to_gaius.yaml`), so every fight step comes before the last Flee, and the trip comes before it too (Task 20).

- [ ] **Step 1: Serve the branch on the LAN**

As plan 3f's Task 13 Step 1 did, with this plan's worktree: check port 8097 is free (`netstat -ano | findstr :8097` prints nothing; if something holds it, ask the owner which port to use, and never stop what holds it). Build to the fixed path `C:/tmp/dogmud-boot-check/boot-check.exe` (Windows Firewall keys its rule on that path), wipe the worktree's `_datafiles/world/dogmud/mobs.instances` and `rooms.instances`, write the override in the session scratchpad and start the server hidden:

```bash
S="<scratchpad, full path>"
git -C "C:/Users/Calabe Davis/workspace/DOGMud" worktree list | grep -q dogmud-boot-check || mkdir -p C:/tmp/dogmud-boot-check
cd C:/tmp/dogmud-touch-3c && go build -o C:/tmp/dogmud-boot-check/boot-check.exe .
rm -rf _datafiles/world/dogmud/mobs.instances _datafiles/world/dogmud/rooms.instances
printf 'Network:\n  TelnetPort: [43334]\n  LocalPort: 19998\n  HttpPort: 8097\n  AIPort: 45556\n' > "$S/malia-override.yaml"
```

```powershell
$S = "<scratchpad, full path>"
$env:CONFIG_PATH = "$S/malia-override.yaml"
$srv = Start-Process -FilePath "C:/tmp/dogmud-boot-check/boot-check.exe" -WorkingDirectory "C:/tmp/dogmud-touch-3c" -NoNewWindow -PassThru -RedirectStandardOutput "$S/malia.log" -RedirectStandardError "$S/malia-err.log"
"server pid $($srv.Id)"
```

Record the PID; wait for `Server Ready` in the logs and check `netstat -ano | findstr :8097` shows that PID listening. Look up the LAN IP (`Get-NetIPAddress -AddressFamily IPv4`, the Wi-Fi row) and give Malia `http://<that IP>:8097/webclient`, typed in full with `http://` in a fresh tab (a phone reached nothing on 2026-12-01 until she did). Watch the server log for requests from her IP to tell "not arriving" from "server broken". Name `C:/tmp/dogmud-boot-check` in the session handoff while it holds the exe. When her check is done, stop the server by that PID only (`Stop-Process -Id <pid>`), never by name or port.

- [ ] **Step 2: Hand Malia this punchlist** (in a message to the owner to pass on; plain steps)

Before you start: keep the game page open and the phone's screen on for the whole list. If the page reconnects at any point, make a new character and start again from step 1 (a character whose connection drops in the first rooms is moved out of them a minute later, and cannot come back).

1. On the S21, upright, open the address and choose Play in Browser. Type `new` and make a character named `fighter` plus today's day and a letter (for example `fighter4a`; if the name is taken, change the letter), with password `test`. When the game asks how much of Gaius you already know, tap 1. Do not log out until the last step.
2. Follow the game's directions north, room by room. Type `hint` whenever you are not sure what to do next. Do three of the lessons with buttons instead of typing (fold the keyboard first):
   - In the first room, when Dewey asks you to look at your guide: tap Interact, press and hold Look, then tap Dewey. Does Dewey answer you, and does `hint` now name the stone or the way north?
   - In the room with the token, when Dewey asks you to get it: tap Interact, then tap Get. Does Dewey say the token is yours now?
   - In The Proving, when Dewey asks you to consider the effigy: tap Interact, tap Consider (it may read "Cons"), and if a list opens, tap the Straw Effigy. Does Dewey say your instincts speak true?
   Do what the hints ask until they ask you to `attack effigy`, then stop following them and go on with step 3.
3. Fold the keyboard. Open the Health tab. To the right of your health bars, is there a block of buttons, two across and four down, with Attack at the top left and your special attacks under it (for example Trip, Kick, Grapple)? Do the special attacks have a plain edge, with no dotted line around them? Are the bars still easy to read beside the buttons, with nothing cut off? Take a screenshot. Close the Health tab.
4. Tap Attack. Does a list open with the Straw Effigy in it, and is Dewey not in it? (The effigy is not hostile, so a tap does not attack it straight away.) Tap Back.
5. Press and hold Attack. Does a list of your special attacks open? Tap Back.
6. Tap Attack, then tap the Straw Effigy. The fight starts. Does Dewey whisper that you keep swinging on your own? Do the arrow buttons and the other-exits button give way to Flee (top left), up to four special attacks, and empty cells, while Attack, and Interact if it was there, stay where they were? (Target, Cast and More are not built yet, so their places stay blank, as before the fight.) Do the special attacks still have a plain edge? Take a screenshot.
7. Tap one of the special attacks. Do all the special attacks go dim together, and come back a few moments later?
8. Type `password` and press Enter. Does the game answer "You can't do that while fighting." and ask you nothing, with Flee and the special attacks still there?
9. Type `break` and press Enter. Does the game say "break not recognized", and does the fight go on? Then type `suicide` and press Enter. Does the game say "suicide not recognized"? Fold the keyboard.
10. Tap Flee. Does Dewey tell you not yet, and does the fight go on?
11. Wait until the special attacks are bright again, then type `cast glow` and press Enter (there is no Cast button yet), then fold the keyboard. The spell takes a few moments to gather. While it gathers, does a Cancel button appear among the buttons, with a dotted edge around it? Do not tap it. (If the game refuses the spell, say what it said.)
12. Press and hold Attack. Does the list hold your special attacks, and Cancel if the spell is still gathering? Tap Back.
13. Open the Map tab. Is Flee in the top left of the arrows there, with the other arrows dimmed? Close the Map tab.
14. Open the Health tab. Is the card taller than it was in step 3? To the right of your bars, is Flee now at the top left, with your special attacks under it, and can you see all four rows of buttons without scrolling? Take a screenshot. Close the Health tab.
15. Turn the phone on its side. Are Flee and the special attacks in the column beside the game, with Menu still at the bottom right? Open the Health tab: are its buttons now two rows of four beside the bars, both rows fully showing? Take a screenshot. Close the Health tab and turn the phone upright again.
16. Finish the lesson: wait until the special attacks are bright again, type `cast spike` and press Enter. When Dewey says it has rested, tap Trip (or type `trip` if Trip is not among your buttons). Does Dewey now tell you to flee?
17. Tap Flee (the effigy may block you: if so, tap Flee again). Once you are out of the ring, are the arrows back? Did you arrive at The Landing?
18. Anything that looked wrong, cut off, too small, or slow: take a screenshot and say which step.

What this list does not cover, and where it is covered instead: Taunt (needs another player holding your foe), Assist (needs a party with auto-attack off) and the potion slot (needs a healing potion in your pack) are held by Task 7's tests and Task 10's guards, and their dotted edge by Task 11's `a contextual slot keeps the shortcut's dotted ring (Taunt)`; a question in a fight that offers choices (not typing) is held by Task 9's `picklock` fixture; Cancel's dotted edge is the one this list shows (step 11). Stand in Flee's place, and the Flee cell while grappled, need a foe that knocks you down or grapples you, which nothing in the tutorial does; Task 19's tests hold them. A death in the tutorial cannot happen by ordinary steps (the effigy deals no damage, and `suicide` is gone); Task 20's `TestSmoke_DeathInTheTutorialWakesInTheProving` holds where one would wake (O23) and the home's reset at Dewey's send-off.

- [ ] **Step 3: Record and act**

File each finding as a GitHub issue on `pruuk/DOGMud` (search first; `gh issue create --repo pruuk/DOGMud`), or fix it on the branch when it is this plan's flaw (project rule: a flaw found mid-task widens scope). Then Task 15 Step 4 (merge).

---

### Task 17: O9, the set-aside holds only while the web client's box has text

Owner ruling O9 (2026-12-02 evening): K31 holds a player's triggers (auto-heal included) until they type a line. Now the hold lasts only while there is text in the box. The web client tells the server when the box is empty, and the server ends the set-aside and unmasks. With text in the box, nothing changes: Enter sets that line aside as before, and clearing the box ends the set-aside the same way. Built 2026-12-04, before Malia's check.

**Facts verified against source (worktree at `291445171`, 2026-12-04):**

| Fact | Where |
|---|---|
| The flag `secretLineAside` is set in `clearPromptForRuleLocked` when `u.inputMasked` holds | `internal/users/userrecord.menu.go:231-238` |
| `closeForRule` calls `u.SyncTextMask()` right after `takeMenuAndPromptForRule`, so a drop syncs at once | `userrecord.menu.go:337-339` |
| `SyncTextMask` computes `masked = inputMaskedLocked() \|\| secretLineAside`, sends `TEXTMASK:` only when `masked != textMaskSent`, and a new connection resets `secretLineAside` | `userrecord.textmask.go:96-116` |
| A drop under a masked question leaves the mask `true`, so today the client is told nothing at the drop | same, `changed` is false |
| `endSecretLineAside()` (unexported) clears the flag and syncs; one caller, `StartPrompt`'s in-fight drop | `userrecord.textmask.go:40-46`; `userrecord.go:938-941` |
| `sendTextMask` sends raw bytes to websockets only, through the `textMaskIsWebsocket` / `textMaskSend` seams; tests capture it with `captureTextMask` | `userrecord.textmask.go:69-90`; `userrecord.textmask_test.go:78-125` |
| Inbound state-touching `Char.*` GMCP is queued as `GMCPCharOp` to MainWorker and handled in `handleCharOp`, resolving the user with `userIdForConnection` | `modules/gmcp/gmcp.go:409-416`; `gmcp.CharOp.go:38` |
| The client dispatches raw server commands on a 9-character prefix (`cmdString.substring(0, 9)`); `TEXTMASK:false` with a password box empties it and drains the queue | `_datafiles/html/public/webclient-pure.html:3242-3259` |
| `automationHeld()` is `menuOpen \|\| textInput.type === "password"` | `webclient-pure.html:2109-2111` |
| Enter handling lives in `textInput`'s `keydown` listener; the box is cleared after a send by assignment (no `input` event fires) | `webclient-pure.html:3592-` |
| The client sends GMCP with `SendGMCP(name, obj)` | `webclient-pure.html:2237, 3718` |
| The K31 jstests (`K1` to `K4`) extract `handleWebclientCommand` from the page | `tools/jstest/webclient-automation-pause.test.js:157-197` |

**Decisions taken without asking (the owner is told in the PR body):**

| Decision | Why | If wrong |
|---|---|---|
| **Owner ruled 2026-12-04 (O10).** The server also tells the web client when a set-aside starts and ends: the raw command `SETASIDE:true` / `SETASIDE:false`, sent by `SyncTextMask` on a change, websockets only, through the same seam as `TEXTMASK` | The client cannot tell a dropped question from an open one: in both the box is a password field. Without the signal it would have to guess from `Char.Menu`, which also closes on a normal answer. The same send path keeps it in order with `TEXTMASK`. O9 named only the client-to-server message | Infer from `Char.Menu` closing while the box is masked and send the message on every such close (the server ignores it with no set-aside) |
| The client-to-server message is GMCP `Char.Input.Cleared` with an empty payload, queued through `GMCPCharOp` like the other `Char.*` ops | Reuses the one inbound path; it touches the user record, so it must run on MainWorker | Another name |
| The client sends it when `SETASIDE:true` arrives with an empty box, and when the player empties the box by hand (an `input` event leaving it empty) while a set-aside holds. Never when the client empties the box itself | A box the client cleared after sending a line has nothing to protect, but that line is already on its way and takes the set-aside on its own | |
| **Owner ruled 2026-12-04 (O11).** After the client has sent it, Enter in the still-masked box sends nothing until the box unmasks | With O12 (Enter held after any line sent while a set-aside holds) and O13 (held after `SETASIDE:true` while a line sent before it is unanswered, for up to 2 seconds), closes the round trip on the web client: a password typed and entered in the moment between "box empty" (or a line sent) and the unmask would otherwise run as a command. The unmask then empties the box, so nothing shows in clear. What remains: a server more than 2 seconds behind (O13's ceiling passes before the line is handled), and a third-party client's trigger taking the set-aside (K31's residual risk) | Let Enter through (the old residual risk, one round trip wide) |
| The server ends the set-aside on `Char.Input.Cleared` only if one is pending; otherwise it does nothing and replies nothing | A late message (a line already took the flag) must not change anything | |
| (Review, 2026-12-04.) `Char.Input.Cleared` waits while the player has client commands queued (`events.PendingInputs`): `handleCharOp` returns `events.CancelAndRequeue`, the event loop's own deferral, so it runs after them | A line sent before the box emptied (Enter on the password) may still wait a tick in the queue (`clientInputWaits`); ending the set-aside ahead of it would run the password as a command. Deferred, never dropped, so a queued button press cannot leave the hold stuck | |
| (Re-review, 2026-12-04, recorded, not changed.) The deferral of `Char.Input.Cleared` waits for every queued client command, including ones queued after it, so a player tapping faster than one press per tick prolongs the hold until they stop | It cannot stick: the player stops, or a disconnect drops the report with the connection | Count only the commands queued ahead of the report |
| (Re-review, 2026-12-04, recorded, not changed.) Lines the client sends itself (Leave Game's `quit`, `set screenreader`, the macro and alias saves) take a pending set-aside and are set aside, as since K31 | The server cannot tell them from a typed line; each costs one command, named to the player | Send them as GMCP, or flag them so the server skips the set-aside for them |

**Known, left as is (review, 2026-12-04):** `StartPrompt`'s in-fight drop (K23) can send a stray `SETASIDE:true`, then `SETASIDE:false`, and the client a needless `Char.Input.Cleared`, which the server ignores.

**Files:** Modify `internal/users/userrecord.textmask.go` (export `EndSecretLineAside`; `SyncTextMask` sends `SETASIDE:`), `internal/users/userrecord.go` (the renamed call), `internal/users/userrecord.textmask_test.go`, `modules/gmcp/gmcp.go` (the case list), `modules/gmcp/gmcp.CharOp.go` (the handler) and a test beside its existing ones, `_datafiles/html/public/webclient-pure.html`, `tools/jstest/webclient-automation-pause.test.js`; docs: `internal/users/context.md` (the #868 / K31 notes), `modules/gmcp/context.md` (the inbound op), `docs/PATCH_NOTES.md` (the 3c entry's set-aside line), this plan's K31 row (a one-line "Superseded in part by O9, Task 17" note; do not rewrite its history).

- [x] **Step 1 (users, TDD):** tests first, seen red: a drop under a masked question on a websocket sends `SETASIDE:true` once and no `TEXTMASK`; `DiscardSecretLine` then sync sends `SETASIDE:false` and `TEXTMASK:false`; `EndSecretLineAside` with a flag pending unmasks (`InputMasked()` false, `SETASIDE:false`, `TEXTMASK:false`); with none pending it sends nothing; a telnet connection gets no `SETASIDE`; a new connection resets what was sent. Then the code. Sabotage: drop the `SETASIDE` send and see the first test fail; restore.
- [x] **Step 2 (gmcp, TDD):** a `Char.Input.Cleared` op for a user with a pending set-aside ends it; for a user with none, nothing changes. Add the command to the `GMCPCharOp` case in `gmcp.go`. Sabotage: drop the case in `handleCharOp`; restore.
- [x] **Step 3 (client, TDD in the jstest):** new rows `K5` onward: `SETASIDE:true` with an empty box sends one `Char.Input.Cleared`; with text in the box sends nothing, and an `input` event that empties the box sends it once; Enter after it was sent sends no line; `SETASIDE:false` resets, so the next set-aside sends again; a box the client empties itself sends nothing. Extract any new function the test needs as `K1` to `K4` extract theirs. `node --check` the page's script is not possible directly: run every jstest and webclient test. Sabotage: drop the send on `SETASIDE:true`; restore.
- [x] **Step 4:** docs listed above; gate (`go test . ./internal/guards/ ./internal/users/ ./modules/gmcp/ -count=1`, gofmt, `bash tools/lint.sh`, all jstests); commit by named paths; push.
- [x] **Step 5 (review fixes, TDD):** `Char.Input.Cleared` defers behind queued client commands (gmcp tests: a queued typed line is set aside and never run; a report deferred behind a press still ends the set-aside); O12 in the client (`setAsideLineSent` from `SendData`; jstest K11 to K13 drive the real keydown handler, `playerSend` and `SendData`; `SETASIDE:false` alone releases Enter); the exact frame order in `TestEndSecretLineAside_EndsAPendingSetAside`.
- [x] **Step 6 (O13, TDD):** a line unanswered by `Char.Input.Done` at `SETASIDE:true` holds Enter with no report (`inferSpendFromLineInFlight`), released by that line's Done with no `SETASIDE:false` first or by hotinput.js `MENU_WAIT_CEILING_MS`, then an empty box reports; an O12 hold is never released this way; the timer is cleared on `SETASIDE:false`, the unmask and `onclose`. jstest K14 to K21 (K20 drives a reconnect through the real head of `onopen`; K21 holds with two lines in flight until the second one's Done). The order this relies on: `processInput` defers `SyncTextMask` (`world.go:1066`, a send straight onto the socket's one FIFO queue, `connections/sendqueue.go:31-36`) and `queueInputDone` (`world.go:1074`, only an event, popped later at priority 99, whose `GMCPOut` is written after), so `SETASIDE:false` always precedes that line's Done.

---

## Tasks 18 to 22: the iPad playtest's rulings (O14 to O24), drafted 2026-12-04

Drafted from source read at `6fa474852` on 2026-12-04, and revised the same day for the owner's answers to Q4 to Q9 (O19 to O24); not compiled. Each task lists its facts and the calls taken without asking. No question is open (see "Questions for the owner" at the end of this section). Task 22 runs before Task 16 (Malia's check), which then uses Task 22's list.

---

### Task 18: Quest 28 advances on the action, not the words (O14)

Owner ruling O14 (2026-12-04). Four steps of Waking to Gaius listen on `command_issued` with a `noun:`, an exact match on the words typed. A button sends a ref (`look #N`, `get !2:<uuid>`, `consider #N`, `attack #N`), so a press never moves them, and a typed `look dewey` does not either (the step wants the word `guide`). Each step moves to the event its action raises: `command` aimed at the creature for look, consider and attack, and `item_gain` of the token for get. `command_issued` with no noun stays as it is: its `Command` is the verb, so a press already counts.

**Facts verified against source (worktree at `6fa474852`, 2026-12-04):**

| Fact | Where |
|---|---|
| `command_issued` is raised after a clean dispatch with `Noun: strings.ToLower(rest)` and `RoomNoun: room.NounNamedBy(rest)` | `internal/usercommands/usercommands.go:539-553` |
| The four noun steps: `look` + `guide` grants `examined` (:236); `get` + `token` grants `got` (:424); `consider` + `effigy` grants `considered` (:576); `attack` + `effigy` grants `attacked` (:598) | `_datafiles/world/dogmud/quests/28-waking_to_gaius.yaml` |
| They are the only `command_issued` triggers with a noun in shipped content; quest 28 is the only quest that uses `command_issued` at all (13 triggers) | `grep -n -A4 "event: command_issued" _datafiles/world/dogmud/quests/*.yaml` |
| What the buttons send: Look's long level `look <ref>`; Get `get <ref>`; Consider `consider <ref>`; Attack's pick `attack <ref>` | `internal/usercommands/touch_interact.go:287`, `touch_interact_floor.go:21-23`, `touch_interact.go:339-341`, `touch_attack.go:196, 252` |
| A floor item's ref is `ShorthandId()`, `!<itemId>:<uuid>` (not `!id:uuid` as the lead had it); a creature's is `#<instanceId>` | `internal/items/items.go:586-`; `internal/actions/visible_here.go:97` |
| `consider` raises the quest `command` event aimed at its target after both branches, also when the mob may not be harmed; an unresolved name returns before it | `internal/usercommands/consider.go:37-45, 50-61` |
| `TargetActor(actorUserId, userId, mobInstanceId)` maps to self, a player, the mob's template id, or no target. It lives in `internal/questengine/command_event.go:55-65` (the lead placed it in usercommands at :52-62) | `internal/questengine/command_event.go:52-65` |
| `NotifyCommand` is THE command event; a hand-built `Notify("command", ...)` is allowed only in `command_event.go` | `command_event.go:119-138`; `internal/guards/command_event_guard_test.go:13-18, 41-71` |
| No production site raises `command` for `look` or `attack` today (the literal verbs passed to `NotifyCommand` are ambush, buy, cast, combatverbosity, consider, craft, eat, equip, flee, forage, help, hood, kick, list, plant, quaff, say, search, sell, shadow, sleep, sneak, steal, taunt, throw, track, trip, warcry) | `grep -rn "NotifyCommand(" internal modules` |
| Look resolves a creature first, at clear sight, then objects, then exits. Dewey's name is "Dewey", so `look guide` names no creature and reads room 6258's noun `guide`; `look dewey` and `look #N` reach Dewey | `internal/actions/look.go:127-150`; `mobs/newcomer_antechamber/9491-dewey.yaml:11-12`; `rooms/newcomer_antechamber/6258.yaml` (nouns `guide`, `dewey`) |
| Look's creature branch is `case actions.LookCreature:` and ends `return true, nil`; neither `look.go` nor `attack.go` imports `questengine` | `internal/usercommands/look.go:97-168` |
| `read` falls back to `Look` | `internal/usercommands/read.go:66` |
| Attack: a harm-blocked mob returns before the commit; a mob is committed with `engaged := targeting.Commit(...)`; a player with an unchecked `targeting.Commit(...)` | `internal/usercommands/attack.go:204-216, 264-266, 387-389` |
| `look_at` is raised before the look runs, and a trigger that fires ends the command (no look, no `command_issued`): `fire` sets `Handled` on every fire | `usercommands.go:395-401`; `internal/questengine/engine.go:231-236` |
| `get` acquires with `acquire.AcquireGet`; the ownership hook raises `item_gain` with `ItemId` and `Reason` | `internal/usercommands/get.go:474, 559`; `internal/hooks/ItemOwnership_CheckItemQuests.go:37-44`; `internal/acquire/acquire.go:25` |
| Item 2 is the Smooth Grey Token (`value: 0`, `not_salable: true`), placed on room 6260's floor by `items:`; no shop, drop, topic or quest reward gives it | `_datafiles/world/dogmud/items/other-0/2-smooth_grey_token.yaml`; `rooms/newcomer_antechamber/6260.yaml:15-16`; `grep -rnE "(itemid\|item\|givesItem\|give_item): *2$"` |
| A plain `item_gain` (no reason, count, room, area or zone) counts an item already held when its step starts (`heldAtStepStart`), saying "You already have the smooth grey token." | `internal/questengine/held.go:27-58` |
| A step marked `destination: anywhere` whose triggers name a place (room, `in_room`, mob, area, zone) is the finding `walk-destination-anywhere`, which boot refuses; a trigger belongs to the latest step its `has` lists | `internal/questengine/destinations_rule.go:79-85`; `destination.go:249-275` |
| `looked` (:42-43), `checked_cooldowns` (:128-129) and `considered` (:134-135) are `anywhere`, and own the look, consider and attack triggers; `carry_prompt` (:78-79) is too, but `item:` is no place | quest 28 YAML |
| The quest log reads "You can do this anywhere." for `anywhere` and "You are where you need to be." for a destination the player stands in | `internal/questengine/guide.go:13-25` |
| Unit tests pin the noun events: `TestQuest28_SavedPlayersResume` (:172), `TestQuest28_LookLessonIsAHighlightedNoun` (:241-248), `TestQuest28_LookLessonRewardsACloseLook` (:270-285, counts the `command_issued` guide trigger), `TestQuest28_WalksFromTheOfferToTheLanding` (:413, 420, 430, 431) | `internal/questengine/quest28_teaching_steps_test.go` |
| `TestQuest28_FightLinesAreWhispered` keys on the granted token (`28-attacked`), not the event | same, :204-225 |
| The root smoke walk drives quest 28 through the game's doors: `typed` runs a line through `usercommands.TryCommand`, `issued` hand-raises `command_issued`, `succeeded` calls `NotifyCommand`; `lessonsTo` uses `issued("look","guide")`, `("get","token")`, `("consider","effigy")`, `("attack","effigy")`; the walk registers `CheckItemQuests` | `coulee_spine_smoke_test.go:70-76, 240-267, 287-327` |
| The builder fixture of quest 28 is generated from the shipped YAML and fails when it drifts; the jstest needs it to keep a whisper and an `anywhere` | `modules/gmcp/gmcp.Quest_builder_test.go:71-89`; `tools/jstest/questbuilder.test.js:228-229` |
| Test seam for a command event: `listenForCommand` registers a one-trigger quest on a reset engine | `internal/usercommands/quest_command_success_test.go:26-53` |
| (O19) `look_at` is raised for the look family with the words after the verb (`trimLookFiller`) and `room.NounNamedBy(...)`, before the look runs; a `look_at` trigger that fires ends the command | `internal/usercommands/usercommands.go:388-401` |
| (O19) Room 6258's noun `guide` is Dewey's description ("Wiry, plain-dressed, patient, and warm ... still means every bit of it."); its noun `dewey` is a shorter text | `_datafiles/world/dogmud/rooms/newcomer_antechamber/6258.yaml:19-24, 40-43` |
| (O19) The stone's `look_at` triggers (`room: 6258`, `noun: stone`, an `actor:` text that replaces the look) are the pattern, and fire in the player's copy of 6258 | `28-waking_to_gaius.yaml:281-320` |
| (O19) The bare-look trigger (has `28-hinted`, missing `28-looked`) matches `look guide` too; a `look guide` typed before the bare look reaches it because a `look_at` trigger needing `28-looked` does not fire, and after it the `look_at` trigger ends the command before `command_issued` | `28-waking_to_gaius.yaml:255-266`; `usercommands.go:395-401, 539-553` |
| (O20) `placesOf` counts a trigger's `room`, `conditions.in_room`, `mob`, `area` and `zone` | `internal/questengine/destination.go:249-275` |
| (O20) Which step owns each changed trigger, by the latest token its `has` lists: look (`28-looked`) step `looked`; the guide `look_at` (`28-looked`) `looked`; get (`28-carry_prompt`) `carry_prompt`, with `item:` only, no place; consider (`28-checked_cooldowns`) `checked_cooldowns`; attack (`28-considered`) `considered`. So the boot rule flags exactly `looked`, `checked_cooldowns` and `considered` | quest 28 YAML; `destination.go:249-275` |
| (O20) Quest 28 has 18 `anywhere` steps; 31, 38, 47, 50, 55, 98 and 99 one each, 42 three. Only quest 28's triggers change, and the boot rule passes the others today (a finding panics at boot), so none of them is flagged | `grep -c "destination: anywhere" _datafiles/world/dogmud/quests/*.yaml`; `destinations_rule.go:79-85` |
| (O20) The old steps were not wrong under the rule: a `command_issued` trigger with only `noun:` names no place, so `anywhere` passed. The conflict appears only once the triggers name Dewey or the effigy | `destination.go:249-275` |

**Decisions taken without asking:**

| Decision | Why | If wrong |
|---|---|---|
| Look and attack raise the same `NotifyCommand(user, room.RoomId, verb, questengine.TargetActor(...))` that consider does. Look only for `LookCreature` (a creature named at clear sight), attack only once a fight started (`engaged` for a mob; the player branch's `targeting.Commit` result) | One command event, no new event type. A look at a figure at shapes names no one; a refused attack started nothing | Raise look for `LookFigure` too; raise attack on the attempt |
| `got` listens on a plain `item_gain` of item 2, with no `reason` | The token has one source, the floor of 6260; a plain gain also counts a token already held when the step starts, so no save can be stuck holding it | `reason: get` (then `heldAtStepStart` skips it) |
| `considered` and `attacked` name the effigy (`mob: 9614`), not `target: mob` | `consider dewey` also raises the event (consider.go reports on any creature), and the lesson's line says the effigy cannot be won | `target: mob` for attack only |
| The O14 standing rule is held by a guard over shipped quests: no `command_issued` trigger carries `noun:` | A ruling is recorded where it is enforced; a guard leaves the web builder's vocabulary alone | Refuse it in `quests.Validate` at boot and drop `noun` from `command_issued` in `questEventVocab` and `quests.js` |
| Quest 28's bare `command_issued` triggers (hint, look, status, skills, spells, inventory, help, conditions, cooldowns) stay | Their `Command` is the verb; a press sends the same verb | |
| O19 is built as Q4's option B: a `look_at room: 6258 noun: guide` trigger beside the look-at-Dewey `command` trigger, both granting `examined` with the same Dewey line; its `actor:` text is the guide noun's text, held equal by a test | O19 asks that both work without matching typed text; `look_at` matches the room word the look resolves, not the words typed (`examine guide` and `l guide` reach it too) | Drop the `actor:` text (then the look would show nothing: a fired `look_at` ends the command) |
| Dewey's line and the hint keep teaching `look guide` | O19 keeps the room-word lesson working; nothing a player reads changes | Teach `look dewey` |
| Per O20, `destination: anywhere` is deleted from `looked`, `checked_cooldowns` and `considered` only; every other `anywhere` step keeps it | The boot rule flags exactly those three once the triggers change | |

**Files:** see the File map's Task 18 row.

- [x] **Step 1 (questengine, TDD):** tests first, seen red. In `TestQuest28_WalksFromTheOfferToTheLanding` change the four rows to the action events: `{"command", EventDetails{RoomId: 6258, Command: "look", MobId: 9491, TargetKind: "mob"}, "examined"}`, `{"item_gain", EventDetails{RoomId: 6260, ItemId: 2, Reason: "get"}, "got"}`, `{"command", EventDetails{RoomId: 6262, Command: "consider", MobId: 9614, TargetKind: "mob"}, "considered"}`, `{"command", EventDetails{RoomId: 6262, Command: "attack", MobId: 9614, TargetKind: "mob"}, "attacked"}`. Add `TestQuest28_TypedWordsAloneMoveNothing`: from each of `looked`, `carry_prompt`, `checked_cooldowns` and `considered`, the old `command_issued` event with its noun leaves the step where it was; `consider` aimed at Dewey (MobId 9491) leaves `checked_cooldowns`. Change `TestQuest28_SavedPlayersResume` (:172) to the `item_gain`. `TestQuest28_LookLessonIsAHighlightedNoun` (:232-249) now pins two triggers granting `examined`: the `command look mob 9491` trigger and the `look_at room 6258 noun guide` trigger, and adds the equality check (O19): the `look_at` trigger's `actor:` text, whitespace-folded, equals room 6258's noun `guide` text loaded from `rooms/newcomer_antechamber/6258.yaml`. `...RewardsACloseLook` (:258-) counts the `look_at` guide trigger where it counted the `command_issued` one. Add rows to the walk: from `looked`, `{"look_at", EventDetails{RoomId: 6258, Noun: "guide"}, "examined"}` advances as the look at Dewey does. Then the YAML: the four triggers become

```yaml
  - event: command          # O14: looking at Dewey, typed or pressed
    command: look
    mob: 9491
    conditions: {has: [28-looked], missing: [28-examined]}
  - event: item_gain        # O14: the token reached the pack, however it was named
    item: 2
    conditions: {has: [28-carry_prompt], missing: [28-got]}
  - event: command
    command: consider
    mob: 9614
    conditions: {has: [28-checked_cooldowns], missing: [28-considered]}
  - event: command
    command: attack
    mob: 9614
    conditions: {has: [28-considered], missing: [28-attacked]}
```

each keeping its own `actions:` unchanged, plus the O19 trigger, placed right after the look at Dewey:

```yaml
  # O19: the room word `guide` finishes the step too. A look_at that fires
  # ends the command, so its text stands in for the look and must stay the
  # guide noun's text in rooms/newcomer_antechamber/6258.yaml (a test holds
  # the two equal).
  - event: look_at
    room: 6258
    noun: guide
    conditions: {has: [28-looked], missing: [28-examined]}
    actions:
      - grant: 28-examined
      - actor: >-
          Wiry, plain-dressed, patient, and warm in a way nothing else here is. ...
      - npc_say: <the same Dewey line as the trigger above>
```

(the `actor:` text copied whole from 6258.yaml:19-24). Per O20, delete `destination: anywhere` from `looked`, `checked_cooldowns` and `considered` (:43, :129, :135), so the destination is inferred. Rewrite the comments over the look triggers (:225-235, :253-254): the order note (#495) no longer applies, since the look event is raised inside the look and `command_issued` after it. Sabotage: put `event: command_issued` and `noun: effigy` back on the consider trigger and see the walk fail at `considered`; restore. Second sabotage: change one word of the guide trigger's `actor:` text; the equality check fails; restore. Third: put `destination: anywhere` back on `considered`; `go test . -run TestSmoke_ShippedQuestsPassTheLoop -count=1` (the shipped-quest sweep, `quest_loop_smoke_test.go:41`, which calls `questengine.Destinations`) names `walk-destination-anywhere` for step `considered`; restore.
- [x] **Step 2 (look and attack raise the event, TDD):** new `internal/usercommands/quest_command_look_attack_test.go`, with a probe like `listenForCommand` whose trigger also sets `Mob: 1` (the test Skeleton's template, `addSkeleton`, `touch_interact_test.go:194-202`) and `Target: "mob"`. `TestLook_ACreatureRaisesTheCommandEvent`: `Look("#101", ...)` and `Look("skeleton", ...)` fire it; `Look("", ...)` and a room noun do not. `TestAttack_AStartedFightRaisesTheCommandEvent`: `attack #101` fires it; an attack on a harm-blocked mob (`NonCombatant`) does not. Seen red. Then the code: in `look.go`, before the creature branch's `return true, nil` (:168),

```go
		// O14: a look at a creature is the action quests key on, whatever
		// words named it (a typed name, a button's #N).
		questengine.NotifyCommand(user, room.RoomId, `look`,
			questengine.TargetActor(user.UserId, target.GetUserId(), target.GetMobInstanceId()))
```

and in `attack.go`, after the mob commit (:264-266) `if engaged { questengine.NotifyCommand(user, room.RoomId, `attack`, questengine.TargetMob(m)) }`, and on the player branch the same with `questengine.TargetPlayer()` when its `targeting.Commit` returns true. Sabotage: drop the look call; `TestLook_...` fails; restore. Run `go test ./internal/guards/ -run TestCommandEventsOnlyThroughNotifyCommand -count=1` (a NotifyCommand call passes it).
- [x] **Step 3 (the smoke walk, TDD):** in `coulee_spine_smoke_test.go`, `lessonsTo` runs the four lessons as button lines through the game's doors: `w.typed("look", fmt.Sprintf("#%d", dewey.InstanceId))` (Dewey from `w.npc(spineDewey)`), `w.typed("get", token.ShorthandId())` (item 2 from room 6260's floor), `w.typed("consider", "#"+effigy)` and `w.typed("attack", "#"+effigy)` (the effigy from `w.npc(9614)`). New `TestSmoke_Quest28LessonsByButtonLinesAndTypedWords` walks the same four by typed words (`look dewey`, `get token`, `consider effigy`, `attack effigy`), and a third walk that finishes `examined` by a typed `look guide` instead (O19). Seen red before Steps 1 and 2 land (the press lines move nothing); green after. Sabotage: change the `item_gain` trigger's `item: 2` to `item: 3`; both walks stop at `carry_prompt`; restore.
- [x] **Step 4 (the guard, TDD):** `internal/guards/quest_command_issued_noun_guard_test.go`: `TestQuestTriggers_CommandIssuedTakesNoNoun` loads every shipped quest and names each `command_issued` trigger with a `noun`, failing with "O14: quests key on the action; use command, item_gain or look_at". It also asserts the scan saw quest 28's 9 bare `command_issued` triggers, so an empty scan cannot pass. Seen red before Step 1 (it names the four), green after. Sabotage: add `noun: x` to the hint trigger; red; restore.
- [x] **Step 5:** regenerate the builder fixture with the project's own generator, `UPDATE_QUEST_FIXTURES=1 go test ./modules/gmcp/ -run TestBuilderFixtures -count=1`, then run it again without the variable, and `node tools/jstest/questbuilder.test.js` (fixture 28 keeps its whispers and other `anywhere` steps). Docs: `internal/questengine/context.md` ("a few cases worth knowing": `look` raises `command` aimed at a creature looked at by name or ref, `attack` once a fight started; O14's rule); `.claude/skills/dogmud-authoring-quests/SKILL.md` "Command trigger filters" (one paragraph: a step keys on the action, never `command_issued` with a noun, O14; the guard); `docs/PATCH_NOTES.md`, the 3c entry: "In the tutorial, the lessons to look at Dewey, pick up the token, size up the effigy and attack it now count when you use the buttons, and when you name Dewey or the effigy in your own words." Gate: `go test . ./internal/guards/ ./internal/questengine/ ./internal/usercommands/ ./modules/gmcp/ -count=1`, `DOGMUD_BOOT_SMOKE=1 go test . -run 'TestSmoke' -count=1` (the quest loop sweep `TestSmoke_ShippedQuestsPassTheLoop`, `quest_loop_smoke_test.go:41`, must report no finding), gofmt, `bash tools/lint.sh`; commit by named paths.

---

### Task 19: Flee's cell shows what unblocks it (O15)

Owner ruling O15 (2026-12-04). While the player is knocked down, the fight's Flee cell shows Stand, which is what lets them flee; the same cell is drawn on the deck, the Map tab and the Health tab, so all three follow. Nothing a player can type ends a grapple, so per O21 the cell stays Flee while grappled, dim, and a tap still runs `flee`, which answers with the game's grapple refusal line.

**Facts verified against source (worktree at `6fa474852`, 2026-12-04):**

| Fact | Where |
|---|---|
| Flee's refusal lines: grappled "You can't flee while grappled!"; on the ground "You can't flee from the ground. Stand up first!" | `internal/usercommands/flee.go:26-29` |
| `FleeGate` order: rooted, no-flee condition, already disengaging, not in combat, already tried this round, grappled (standing or ground grapple), not standing | `internal/actions/flee.go:51-71` |
| `fleeVetoReason` repeats the grapple-then-standing pair | `internal/actions/flee.go:131-141` |
| `stand` refuses while grappling ("You're locked in a grapple. You'll need to break free first."), stands from prone or supine, and a sitter stands for free; in a fight it costs stamina and the round | `internal/usercommands/stand.go:30-50, 79-118` |
| No player command breaks a grapple: each round the pair is contested and an escape is one of five outcomes (hold, advance, degrade, reversal, escape) | `internal/hooks/Position_GrappleTick.go:1-6, 427-438`; `_datafiles/world/dogmud/templates/help/grapple.template:15-31`; `grep -rn -i "break free\|escape\|struggle" internal/usercommands` finds only stand's refusal line (`stand.go:44`), with sit's beside it (`internal/actions/sit.go:31`) |
| The game's order when both apply: grapple first (FleeGate), and `stand` would refuse anyway | as above |
| `fleeProvider` answers `Flee` whenever the character is in combat and its line is `flee` | `internal/usercommands/touch_combat.go:39-66` |
| One button from `placedButton`: `RoleId` for a fixed cell, `ShortcutId` keyed by `Face.Key` for a shortcut cell, the `Flee` mark on CellFlee, the Health slot from `healthSlots` (CellFlee is 1 in a fight) | `internal/buttons/top.go:204-235`; `layout.go:220`; `protocol.go:65-68` |
| The Map tab draws the top's button marked `flee` in the T's first cell, with the server's label; the Health grid places buttons by `health`. So one provider feeds deck, Map and Health: claim verified | `_datafiles/html/public/static/js/touchdeck.js:948-954, 983-984`; `dashboard.js:882` |
| A role id resolves its line at press time through the provider; a shortcut id whose face Key changed is stale (BAR round 4 C1) | `internal/buttons/ids.go:125-150`; `level.go:72-85, 270-300` |
| Flee's id is pinned as the role id (K2) | `internal/buttons/top_test.go:261` |
| The watcher rebuilds every round and sends when the Signature changes | `modules/gmcp/gmcp.Buttons.go:296-308` |
| Guard 6 maps each command a fixed button runs to its tree and fails on two trees; `stand` has no button today; its coverage row is `More > Recover > Stand`, plan 3b | `internal/usercommands/button_home_guard_test.go:44-85, 161-216`; `internal/buttons/coverage.yaml:333-335` |
| Fixture for a prone or clinched character | `internal/usercommands/usercommands_test.go:41-53` (`setCombatPositionParallel`) |
| The Flee cell test today | `internal/usercommands/touch_combat_test.go:155-163` |
| (O21) `Face.Dim` exists ("never from per-round busy state", P19); a grapple is a position, not busy state | `internal/buttons/provider.go:19-31` |
| (O21) The client draws `dim` from the server's button wherever it draws it: `srvCell` copies `dim: !!b.dim`, and the Map tab's Flee is `srvCell(flee, ...)` | `_datafiles/html/public/static/js/touchdeck.js:801-805, 984` |
| (O21) A dim button still presses (the 3c patch note: "You can still tap a dim one, and the game tells you why it waits"); the grapple refusal line is `<ansi fg="red">You can't flee while grappled!</ansi>` | `docs/PATCH_NOTES.md:6`; `internal/usercommands/flee.go:26` |

**Decisions taken without asking:**

| Decision | Why | If wrong |
|---|---|---|
| Grapple wins when both apply | The game's own rule: `FleeGate` checks the grapple first, and `stand` refuses while grappled | |
| Extract `actions.FleePosition(c) FleeRefusal` (Grappled, Prone or OK, in that order); `FleeGate`'s last two cases and `fleeVetoReason` call it, and so does the provider | One order, one source: the cell and the refusal cannot drift | The provider reads the predicates itself |
| The provider reads `FleePosition`, not `FleeGate` | `FleeGate`'s this-round refusal comes before the position, so a prone player who tried to flee this round would see Flee for a round and then Stand | |
| The Flee cell's id is keyed by its face (`Key` `flee` or `stand`) through `ShortcutId`, its home staying fixed and its kind empty | A role id resolves at the press, so a Stand tapped after the player got up some other way would run flee. A keyed id makes that press stale, as C1 rules for shortcut cells. K2's "an id that stays for the session" now holds per face | Keep the role id and let the press run what the cell means now |
| Label `Stand`, aria `Stand up` | The verb the refusal names ("Stand up first!") | |
| The Flee mark and Health slot 1 stay on the cell whatever it shows; Stand is drawn like Flee (a fixed cell, no dotted edge) | O15: the same place, wherever Flee appears | A dotted edge, as the game's contextual buttons have |
| In a fight Stand's one fixed home is the Flee cell; the coverage row says so, and "Handed to later plans" tells 3b not to offer Stand under More in a fight | Guard 6 holds one fixed home per command | |
| While grappled the face is `Flee`, key `flee`, `Dim: true`, aria `Flee (you are grappled)` | O21. The same key keeps the same id, so the press runs `flee` and the game says the grapple line; the aria tells a screen reader user why it is dim, since a dim state alone is not spoken | Aria left as `Flee` |

**Files:** see the File map's Task 19 row.

- [x] **Step 1 (actions, TDD):** `internal/actions/flee_position_test.go`: `TestFleePosition_GrappleBeforeTheGround`: standing is `FleeOK`, prone and supine `FleeRefuseProne`, a clinch and a ground grapple `FleeRefuseGrappled`; and a parity table pinned from `git show HEAD:internal/actions/flee.go` (the OLD `FleeGate` answers, as literals) for each position, in combat, not yet tried this round, asserting `FleeGate` unchanged. Seen red (no `FleePosition`). Then:

```go
// FleePosition is the part of a flee's refusal a position decides, in the
// game's order: a grapple first (stand refuses while grappled), then the
// ground. FleeGate, fleeVetoReason and the touch deck's Flee cell read it.
func FleePosition(c *characters.Character) FleeRefusal {
	switch {
	case c.IsStandingGrapple() || c.IsGroundGrapple():
		return FleeRefuseGrappled
	case !c.IsStanding():
		return FleeRefuseProne
	}
	return FleeOK
}
```

`FleeGate` ends `return FleePosition(c)` after its this-round case; `fleeVetoReason` returns `FleePosition(c)` when it is not `FleeOK`. Sabotage: swap the two cases; the clinch row fails; restore. Run `go test ./internal/actions/ ./internal/usercommands/ -run 'Flee' -count=1` (`TestFlee_EveryRefusalHasALine` and the once-a-round tests unchanged).
- [x] **Step 2 (the cell, TDD):** in `touch_combat_test.go`, `TestCombat_FleeCellShowsStandWhileDown`: in a fight (`fightKit`), prone (`setCombatPositionParallel(..., position.Prone)`): the CellFlee button reads `Stand`, aria `Stand up`, `Flee` true, `Health` 1, and its press runs `stand`; standing again it reads `Flee` with a different id, and a press on the Stand id is stale (`buttons.Press` not OK); in a clinch (`position.Clinch`) and in a ground grapple it reads `Flee`, `Dim` true, aria `Flee (you are grappled)`, the same id as the standing Flee, and its press runs `flee`, whose reply is the grapple line (O21). Change `top_test.go:261` to `ShortcutId(viewer.UserId, CellFlee, "flee")`, the same id on two builds. Seen red. Then the provider:

```go
func (fleeProvider) Face(ctx *buttons.Context) (buttons.Face, bool) {
	if !fighting(ctx) {
		return buttons.Face{}, false
	}
	switch actions.FleePosition(ctx.User.Character) {
	case actions.FleeRefuseProne:
		return buttons.Face{Label: `Stand`, Aria: `Stand up`, Key: `stand`}, true // O15
	case actions.FleeRefuseGrappled:
		// O21: nothing unblocks a grapple; dim, and a tap says why.
		return buttons.Face{Label: `Flee`, Aria: `Flee (you are grappled)`, Key: `flee`, Dim: true}, true
	}
	return buttons.Face{Label: `Flee`, Key: `flee`}, true
}

func (fleeProvider) Line(ctx *buttons.Context, _ bool) (string, bool) {
	if !fighting(ctx) {
		return ``, false
	}
	if actions.FleePosition(ctx.User.Character) == actions.FleeRefuseProne {
		return `stand`, true
	}
	return `flee`, true
}
```

and in `placedButton` the Flee cell takes `ShortcutId(uid, slot, face.Key)` (and `dropShortcut` when it shows nothing) while `Home` stays `HomeFixed`; update the `RoleId` doc (`ids.go:125-127`), which names CellFlee. Sabotage: return the Flee face for prone; the test fails on the label; restore. Second: drop `Dim: true` from the grappled face; the clinch row fails; restore. Run guard 6 (`go test ./internal/usercommands/ -run 'TestButtons_' -count=1`) and guard 9 (`go test ./modules/gmcp/ -run TestButtonsWatch -count=1`).
- [x] **Step 3:** no client change (the client draws the server's label in all three places); run every jstest and webclient test. `internal/buttons/coverage.yaml` stand row: `home: "More > Recover > Stand; in a fight, the Flee cell while knocked down (O15)"`, `plan: "3b"`. Docs: `internal/buttons/context.md` (the Flee cell's keyed id), `internal/usercommands/context.md` (the Flee cell's faces); `docs/PATCH_NOTES.md`, the 3c entry: "In a fight, when you are knocked down, Flee becomes Stand, on the buttons, the Map tab and the Health tab. Tap it to get up, and Flee comes back. While you are grappled, Flee is dim; tapping it tells you why you can't flee." Gate as Task 18 Step 5; commit by named paths.

---

### Task 20: The tutorial's effigy fight: no flee before Dewey asks (O17)

Owner direction O17 (2026-12-04, from Malia's report). In The Proving (6262), a flee is refused until quest 28 asks for it, which is the `tripped` step (its hint says "Type flee", and Dewey's third whisper after the trip asks for it). The refusal lives in 6262's room tree, the way the room already refuses a walk, so a typed `flee`, the deck's Flee and the Map tab's Flee get the same answer. Dewey's line is O22's. The death half is O23: a new player on route 1 gets a home key the respawn maps to their own copy of The Proving, their home goes back to the Mending Hut when they leave the tutorial, and the player command `suicide` leaves the game (Steps 3 to 5).

Source contradicts one part of the report: an early flee does not lock a player out today. The Landing's tree grants `28-fled` on arrival to a player who holds the quest without it, and `TestSmoke_FleeFromAnEarlyLessonOpensTheHandIn` walks that from every lesson of the ring. The flee half is built as the owner directed regardless.

**Facts verified against source (worktree at `6fa474852`, 2026-12-04):**

| Fact | Where |
|---|---|
| 6262's tree refuses a walk while the player lacks `28-tripped`: `room_command`, `command_matches` (movement verbs), `player_missing_quest`, `mob_say` 9491, `intercept` | `_datafiles/world/dogmud/behaviors/rooms/newcomer_antechamber/6262.yaml:5-24` |
| 6262's only exit is north to 6467, The Landing, which has none | `rooms/newcomer_antechamber/6262.yaml:10-12`; `6467.yaml:10` |
| The room tree runs in `TryCommand` before the command, on the alias-expanded verb, for every line unless `CmdSkipScripts`, which no production code sets | `internal/usercommands/usercommands.go:368-387`; `internal/events/const.go:21` (its only other mention) |
| `command_matches` compares the verb without case | `internal/behaviortree/conditions_room.go:14-30` |
| A Flee press is queued as a typed line (`CmdTyped\|CmdFromClient\|CmdButton`) and reaches `TryCommand` like one (only the player's aliases are skipped); the Map tab's Flee is the deck's button | `modules/gmcp/gmcp.ButtonPress.go:68-104`; `usercommands.go:668-673`; `touchdeck.js:948-984` |
| The casting intercept (a flee breaks the cast) runs after the room tree, so a refused flee keeps the cast | `usercommands.go:437-461` |
| Quest 28's flee trigger counts `command flee` in 6467 from `28-tripped`; its comment says a flee is possible at any lesson | `28-waking_to_gaius.yaml:661-684` |
| The `tripped` step's hint and Dewey's last whisper after the trip are where the quest first asks for flee | `28-waking_to_gaius.yaml:152-158`; the trip trigger's lines (:636-659) |
| The Landing's tree counts an early flee on arrival, and serves a player who set the quest aside; `GiveQuestToken` takes any later token on the player's path | `behaviors/rooms/newcomer_antechamber/6467.yaml:7-11, 136-185`; `internal/characters/quests.go:164-178` |
| Smoke tests: early flee (moves the player directly, never through the flee command), abandon and resume, flee elsewhere | `coulee_spine_smoke_test.go:343, 365, 399` |
| `player_has_quest 28-start` holds on every later step (the current step and the steps before it) | `internal/questengine/context.md` "A quest holds ONE current step" |
| No behaviour-tree condition reads a player's fight for a room tree (`in_combat` reads an item's holder) | `internal/behaviortree/conditions.go` registry; `conditions_item.go:53-58` |
| A dead player is moved to `c.ResolveRespawnRoom()`, which reads only the `home` setting (default 5209, the Mending Hut); `RespawningData.DestRoomId` is filled but the move ignores it | `internal/hooks/Respawn_PlayerTeleport.go:19-40`; `internal/characters/respawn_home.go:10-40`; `internal/characters/die.go:77-83` |
| No room, zone or quest key names a respawn room: the zone config's `death_policy` only decides whether an instance revokes access | `internal/rooms/zoneconfig.go:11-32`; `internal/hooks/Death_PlayerAnnouncement.go:52-60, 143-152` |
| The antechamber is a per-player ephemeral copy of the `TutorialRooms`; `SameEphemeralCopy` and `FindEphemeralRoomIds` can find a copy's 6262 | `internal/usercommands/start.go:221-260`; `internal/rooms/ephemeral.go:43-53, 172-185` |
| The effigy deals no damage (species 19, zero base damage; vitality 100200) | `mobs/newcomer_antechamber/9614-straw_effigy.yaml:27-36` |
| (O23) Option 1 is the menu entry `{Id: "1", Label: "New to text MUDs"}`; `onboardingRoute` maps it to `routeNewbie`, whose branch calls `grantNewcomerMarker` (quest flag `30-newcomer=new`) and then `startInAntechamber`, falling back to `startInCoulee` when the copy cannot be made | `internal/usercommands/start.go:74-84, 146-152, 176-185, 279-281`; `internal/quests/engine_flags.go:7-8` |
| (O23) `startInAntechamber` is the one caller of the copy: `rooms.CreateEphemeralRoomIds` over `TutorialRooms` (6258, 6259, 6260, 6261, 6262, 6467), then moves the player to the copy of the first. So the tutorial rooms are per-player copies, and 6262 has no fixed room id while the player is in it | `start.go:221-260`; `_datafiles/config.yaml:2747` |
| (O23) Death is synchronous: `Die` moves Alive to Dead, then (players only) Dead to Respawning to Alive in the same call; the teleport is the Dead to Respawning observer, `rooms.MoveToRoom(u.UserId, c.ResolveRespawnRoom())`, so the player is still in the room they died in when it runs. `submission_outcome.go:287` takes the same transition | `internal/characters/die.go:68-83`; `internal/hooks/Respawn_PlayerTeleport.go:19-40`; `internal/combat/submission_outcome.go:287` |
| (O23) `HomeLocations` maps a home key to a fixed room id; `ResolveRespawnRoom` falls back to `"default"` (5209) for an unknown key; `sethome` lists `HomeLocationNames` and refuses a key not in `HomeLocations`, and shows the default's name for a current key it does not know | `internal/characters/respawn_home.go:10-40`; `internal/usercommands/sethome.go:17-59` |
| (O23) The `home` setting is read only by `ResolveRespawnRoom` and `sethome`; `SetSetting(name, "")` deletes it (back to default) | `grep -rn 'GetSetting("home")\|SetSetting("home"'`; `internal/characters/character.go:771-781` |
| (O23) `rooms.FindEphemeralRoomIds(template)` lists every live copy of a room, and `rooms.SameEphemeralCopy(a, b)` says whether two rooms are in one copy (one chunk per `CreateEphemeralRoomIds` call); no helper yet gives "the copy of template T in the copy holding room R" | `internal/rooms/ephemeral.go:43-53, 176-185`; their only caller, `internal/questengine/destination.go:150` |
| (O23) A move between rooms queues `events.RoomChange{UserId, FromRoomId, ToRoomId}`; `CleanupEphemeralRooms` frees a copy once no player is in it | `internal/events/eventtypes.go:338-344`; `internal/rooms/roommanager.go:528`; `internal/hooks/RoomChange_CleanupEphemeralRooms.go:13-27`; `hooks.go:42-53` |
| (O23) Dewey sends the player on with `move_player room_id: 5200` (after the hand-in `ready`), and 6467's rescue branch does the same; `tutorial` teleports to the start room. Logging out inside a tutorial copy sets the saved room to -1 | `behaviors/newcomer_antechamber/9491-dewey.yaml:46, 77-78`; `behaviors/rooms/newcomer_antechamber/6467.yaml:46-47`; `internal/usercommands/tutorial.go:28-31`; `internal/hooks/PlayerDespawn_HandleLeave.go:160-168` |
| (O23) Nothing in the engine runs the player command `suicide`. Death at zero health calls `Character.Die(..., life.TriggerHealthZero)` directly: the combat sweep, the auto-heal sweep, damage over time and the attributed `CharacterDied` route. The comments that say the combat loop queues `suicide` (`suicide.go:24-28`, `validate.go:352`, `internal/combat/context.md:1973`) are stale | `internal/hooks/NewRound_DoCombat.go:507`; `NewRound_AutoHeal.go:70`; `Condition_ApplyConditions.go:200`; `CharacterDied_RouteDeath.go:71`; `grep -rn '"suicide"\|\`suicide\`' --include=*.go internal modules` finds only the two registrations |
| (O23) The player command: `usercommands.Suicide` (`life.TriggerSuicide`, and the ReviveOnDeath branch), registered `` `suicide`: {Suicide, true, true, false} ``; its only reader of `Character.LastSuicideRound` | `internal/usercommands/suicide.go:17-65`; `usercommands.go:245`; `internal/characters/character.go:350` |
| (O23) The mob command `suicide` stays: mobs run it from content (`suicide vanish` in Sullen Garrow's tree, the loot goblin's idle line, the faerie folk) | `internal/mobcommands/mobcommands.go:98`; `behaviors/pothole_coulee/9158-sullen_garrow.yaml:39`; `mobs/endless_trashheap/13-loot_goblin.yaml:7` |
| (O23) The player command's other surfaces: help `_datafiles/world/dogmud/templates/help/suicide.template` (none in `default`), keyword `dogmud/keywords.yaml:44`, coverage row `coverage.yaml:353-354` (typed only, spec 7.5), the spec's typed-only list, `TestSuicideAlreadyDead` (`usercommands_test.go:6089-6100`), the messaging allowlist entry `messaging_surface_guard_test.go:1411` | as listed; `docs/superpowers/specs/2026-11-27-touch-command-bar-design.md:268` |

**Decisions taken without asking:**

| Decision | Why | If wrong |
|---|---|---|
| A new first sequence in 6262's tree: `command_matches [flee]`, `player_has_quest 28-start`, `player_missing_quest 28-tripped`, `mob_say 9491` (O22's line, `hint` in the command color as the walk gate at `6262.yaml:20-22` draws it), `intercept` | The existing way a room refuses a command; one rule for typed, deck and Map | A check in `flee.go` |
| Only while the quest is held (`28-start`) | A player who set the quest aside keeps flee, the way out that The Landing's set-aside branches already serve | Refuse anyone missing `28-tripped` (one who set it aside could leave a fight only by taking the quest back from Dewey) |
| Refused in a fight or out of one | No room-tree condition reads the fight; out of one, flee would only say there is nothing to flee from | |
| The Landing's early-flee branch and `TestSmoke_FleeFromAnEarlyLessonOpensTheHandIn` stay as a safety net; their comments, and quest 28's at :667-671, are corrected | Harmless, and the arrival grant still serves a resume | Delete the branch and the test |
| (O23) The respawn point lives in the existing `home` setting: `startInAntechamber`, once the copy exists, sets `home` to a new key `characters.TutorialHomeKey` (`tutorial`). The key is in neither `HomeLocations` nor `HomeLocationNames`, so `sethome` never lists or accepts it | The owner's preferred mechanism; set on the one path that puts a player in the copy, so the route 2 and 3 players and a route 1 player whose copy failed never get it | A zone setting, as Q8's option A had it |
| (O23) The copy is found at the teleport: `Respawn_PlayerTeleport` asks a new `respawnRoom(c)`, which for the tutorial key returns the copy of `characters.TutorialRespawnRoom` (6262) in the same copy as the room the player died in (new `rooms.CopyOfIn(template, near int) (int, bool)`, built on `FindEphemeralRoomIds` and `SameEphemeralCopy`), and otherwise `c.ResolveRespawnRoom()` | The copy has no fixed id, and `characters` cannot ask `rooms` (rooms imports characters); the player is still in the death room when the teleport runs. `ResolveRespawnRoom` answers 5209 for the unknown key, so `RespawningData.DestRoomId` and the submission path stay safe | Put the lookup in `ResolveRespawnRoom` through an injected func |
| (O23) Outside the tutorial copy the tutorial key means the Mending Hut (the fallback), so a stale key can never strand anyone | Covers a logout inside the tutorial (saved room -1) and any path out that skips the reset | |
| (O23) The reset is a `RoomChange` listener, `ResetTutorialHomeOnLeave`: a player whose `home` is the tutorial key, moving from a tutorial copy to a room that is not in the same copy, gets `SetSetting("home", "")`, silently | One rule covers Dewey's send-off, 6467's rescue and `tutorial`, rather than an action on each `move_player`. It clears only the tutorial key, so a home the player chose with `sethome` during the tutorial is kept | A btree action on Dewey's send-off only |
| (O23) A player who types `sethome` inside the tutorial replaces the tutorial key, and then dies to their chosen home | Their own choice; `sethome` is not taught there | Refuse `sethome` while the home is the tutorial key |
| (O23) The player command `suicide` is deleted outright (`usercommands/suicide.go`, its registration, `Character.LastSuicideRound`), not refused by flag | The engine never runs it (facts above), so deleting it cannot touch death; a typed `suicide` then gets the ordinary unknown-command reply, as `break` does (Task 21) | Keep the command for the engine and refuse `CmdTyped\|CmdFromClient` |
| (O23) The ReviveOnDeath branch goes with the command, and the stale comments about the command (`CharacterDied_RouteDeath.go:50-60` and its test's :60-70, `validate.go:352`, `die.go:31-33`, `combat/context.md:1966-1985`) are corrected | That branch served only a typed `suicide`; queued deaths revive in `RouteAttributedDeath` (`CharacterDied_RouteDeath.go:63-67`), and the backstop sweeps (`shouldSweepReap`, :145-152) are unchanged | |

**Files:** see the File map's Task 20 row.

- [x] **Step 1 (smoke walk, TDD):** `TestSmoke_FleeInTheRingWaitsForTheLesson` in `coulee_spine_smoke_test.go`. For each of `proving_prompt`, `warcried`, `saw_conditions`, `checked_cooldowns`, `considered`, `attacked`, `cast_spike`: `lessonsTo(at)`, the effigy from `w.npc(9614)`, and `behaviortree.TryRoomBehavior(6262, EventContext{EventType: "room_command", UserId: ..., RoomId: 6262, Command: "flee"})` returns true (intercepted) with the step unchanged; at `tripped` it returns false. Then through the dispatcher: engage the effigy (`targeting.Commit(w.user.Character, state.ActorRef{MobInstanceId: effigy.InstanceId}, targeting.ReasonAttack)`), and `usercommands.TryCommand("flee", "", uid, 0)` and the same with `events.CmdTyped|events.CmdFromClient|events.CmdButton` both leave the player not `IsDisengaging()` at `attacked`, and both begin a flee at `tripped`. Premise first: with the new sequence removed, the `attacked` case must begin a flee; if the walk's user cannot begin one at all (no combat phase machine), the dispatcher half asserts on the tree probe alone and says so in a comment. After an abandon at `attacked` (`usercommands.AbandonQuest`), the probe returns false. Seen red. Then the tree:

```yaml
    # O17 (2026-12-04): no running from the lesson before Dewey asks for it
    # (quest 28's tripped step). Typed, the deck's Flee and the Map's Flee
    # are the same line. A player who set the quest aside may still flee.
    - type: sequence
      event: room_command
      children:
        - type: condition
          check: command_matches
          commands: [flee]
        - type: condition
          check: player_has_quest
          quest: "28-start"
        - type: condition
          check: player_missing_quest
          quest: "28-tripped"
        - type: action
          do: mob_say
          mob_id: 9491
          text: >-
            Not yet. Stay with the lesson, and I will tell you when to run.
            Type <ansi fg="command">hint</ansi> if you are not sure what to
            do next.
        - type: action
          do: intercept
```

placed first in the selector, and the header comment updated (flee is gated too). Sabotage: change `[flee]` to `[fle]`; the probe fails; restore.
- [x] **Step 2:** correct the comments that say a flee is possible at any lesson: quest 28 at :667-671, `6467.yaml:7-11` (job 1: now a safety net; the ring refuses an early flee), and `TestSmoke_FleeFromAnEarlyLessonOpensTheHandIn`'s comment (`coulee_spine_smoke_test.go:340-342`). `docs/PATCH_NOTES.md`, the 3c entry: "In the tutorial's practice ring, you can't run from the effigy until Dewey asks you to. He tells you to wait." Gate: `DOGMUD_BOOT_SMOKE=1 go test . -run 'TestSmoke' -count=1`, `go test ./internal/behaviortree/ ./internal/questengine/ -count=1`; commit by named paths.
- [x] **Step 3 (the tutorial home, TDD):** tests first, seen red.
  - `internal/rooms/ephemeral_copy_test.go`, `TestCopyOfIn_FindsTheTemplateInTheSameCopy`: two `CreateEphemeralRoomIds` calls over the same two template rooms; `CopyOfIn(t2, copyA[t1])` is `copyA[t2]`, never `copyB[t2]`; a template room as `near` gives false.
  - `internal/characters/respawn_home_test.go`: `TestTutorialHomeKey_IsNoChoosableHome`: the key is in neither `HomeLocations` nor `HomeLocationNames`, and `ResolveRespawnRoom` answers 5209 for it.
  - `internal/usercommands`: `TestSetHome_NeverOffersTheTutorial`: `sethome` with no argument lists no `tutorial`, and `sethome tutorial` is refused with the unknown-location line (`sethome.go:47-52`).
  - Root `coulee_spine_smoke_test.go`, `TestSmoke_DeathInTheTutorialWakesInTheProving`: a route 1 start (`usercommands.Start` answered `1`, or `startInAntechamber` through an exported test seam if the prompt is too heavy) sets `home` to the key; the player walked to the copy's 6262 dies (`Character.Die(state.ActorRef{}, life.TriggerHealthZero)`) and is in the same copy's 6262 afterwards, not 5209, and the copy is still alive. A route 2 start never gets the key. After Dewey's send-off (`lessonsTo` to the hand-in, then the `ready` topic), `home` is empty and a death goes to 5209. A player with the key who has `sethome thornwall` keeps Thornwall after the send-off.
  Then the code: in `respawn_home.go`, `const TutorialHomeKey = "tutorial"` and `const TutorialRespawnRoom = 6262` with a comment (O23: set by route 1, mapped by the respawn hook to the player's own copy, never offered by `sethome`); in `ephemeral.go`, `CopyOfIn`; in `Respawn_PlayerTeleport.go`,

```go
// respawnRoom is where c wakes (O23): a route 1 player who dies inside their
// tutorial copy wakes in that copy's Proving; anyone else, and the tutorial
// key anywhere else, goes home (ResolveRespawnRoom falls back to 5209).
func respawnRoom(c *characters.Character) int {
	if c.GetSetting("home") == characters.TutorialHomeKey {
		if id, ok := rooms.CopyOfIn(characters.TutorialRespawnRoom, c.RoomId); ok {
			return id
		}
	}
	return c.ResolveRespawnRoom()
}
```

  called where `ResolveRespawnRoom` was (:34); in `start.go`'s `startInAntechamber`, after `CreateEphemeralRoomIds` succeeds, `user.Character.SetSetting("home", characters.TutorialHomeKey)`; a new `internal/hooks/RoomChange_ResetTutorialHome.go` with `ResetTutorialHomeOnLeave` (the player's home is the key, `FromRoomId` is a copy of a `TutorialRooms` room via `rooms.GetOriginalRoom`, `ToRoomId` is not in the same copy: `SetSetting("home", "")`), registered beside `CleanupEphemeralRooms` in `hooks.go:42-53`. Sabotages: make `respawnRoom` return `ResolveRespawnRoom()` always; the smoke wakes at 5209 and fails; restore. Drop the listener's registration; the send-off row keeps the key and fails; restore. Clear any home in the listener (not only the key); the Thornwall row fails; restore.
- [x] **Step 4 (`suicide` leaves the player's commands, TDD):** tests first, seen red. `TestSuicide_PlayersCannotTypeIt` (`internal/usercommands`): `TryCommand("suicide", "", uid, 0)` and the same with `events.CmdTyped|events.CmdFromClient` are not handled (the unknown-command path), and the player is alive at full health; `mobcommands.TryCommand("suicide", "vanish", mobInstanceId)` is still handled. `TestDeath_AtZeroHealthNeedsNoCommand` (`internal/hooks`): a player at `Health 0`, alive, `DeathQueued` false, put through the combat sweep's own check (`shouldSweepReap` then `Die(..., life.TriggerHealthZero)`, as `NewRound_DoCombat.go:503-508` does) ends Alive in their home room with a death recorded (the respawn teleport ran); and a queued `CharacterDied` through `RouteAttributedDeath` does the same. Prove the death test can fail: with `Die` replaced by a no-op in a scratch copy it fails. Then delete `internal/usercommands/suicide.go` and its registration (`usercommands.go:245`) and `Character.LastSuicideRound` (`character.go:350`); `go build ./... && go vet ./...` lists the rest (`TestSuicideAlreadyDead` goes). Sabotage: put the registration back on a stub; `TestSuicide_PlayersCannotTypeIt` fails; remove it.
- [x] **Step 5 (`suicide` surfaces):** `git rm _datafiles/world/dogmud/templates/help/suicide.template`; remove `- suicide` from `dogmud/keywords.yaml:44`; remove the coverage row (`coverage.yaml:353-354`) and run `touch_coverage_guard_test.go`; remove the allowlist entry `messaging_surface_guard_test.go:1411` and run it; the spec's typed-only list (:268) gets "suicide (removed 2026-12-04, O23)"; correct the stale comments the decisions table names. Patch notes, the 3c entry: "If you die during Dewey's tutorial, you wake in the practice ring instead of the Mending Hut. Once Dewey sends you on, you wake at the Mending Hut as before. The `suicide` command is gone." Gate: `go build ./... && go test ./... -count=1`, `DOGMUD_BOOT_SMOKE=1 go test . -run TestSmoke -count=1`, `go test ./internal/guards/ -run 'Help|Coverage|Messaging' -count=1`, gofmt, `bash tools/lint.sh`; commit by named paths.

---

### Task 21: `break` leaves the game (O16)

Owner ruling O16 (2026-12-04). The `break` command goes, for players and mobs, with the Attack level's Break off. Following `dogmud-refactoring`: delete the declarations first and let the compiler list the consumers, then sweep what it cannot see (help, keywords, coverage, docs). `targeting.ReasonDisengage` stays: some 40 other callers use it. Afterwards a typed `break` gets the game's ordinary reply for an unknown command.

**Facts verified against source (worktree at `6fa474852`, 2026-12-04):**

| Fact | Where |
|---|---|
| `usercommands.Break` releases the target ("You break off combat."); registered `` `break`: {Break, false, true, false} `` | `internal/usercommands/break.go:13-27`; `usercommands.go:95` |
| `mobcommands.Break`, registered `"break": {Break, false}` | `internal/mobcommands/break.go:12-21`; `mobcommands.go:31` |
| Help templates, both worlds | `_datafiles/world/default/templates/help/break.template`, `_datafiles/world/dogmud/templates/help/break.template` |
| Help keyword lists | `_datafiles/world/dogmud/keywords.yaml:77`; `_datafiles/world/default/keywords.yaml:56` |
| Coverage row `break: Attack > Break off` | `internal/buttons/coverage.yaml:47-48` |
| The Attack level's Break off item, and the comments naming it | `internal/usercommands/touch_attack.go:24, 119-123, 154-156, 275, 286-288` |
| `hasMoves` is true in any fight because Break off is always listed, and Attack's combat `Face` relies on that to read nothing from the room (guard 9) | `touch_attack.go:121-131, 150-162` |
| Tests that name it: `touch_attack_test.go:193-210, 278`; `touch_combat_guard_test.go:175`; `touch_interact_guard_test.go:51-67, 438`; `button_home_guard_test.go:157-171`; `usercommands_test.go:7365` (`TestTryCommandRouting`); `internal/mobcommands/mobcommands_test.go:1031`; `modules/gmcp/gmcp.Buttons_test.go:655-656` (a step named "break" that calls `EndAggro`, not the command) | as listed |
| The messaging surface allowlist entry for break.go | `internal/guards/messaging_surface_guard_test.go:1329` |
| Docs: `internal/events/context.md:366`; `modules/gmcp/context.md:759-763`; the spec `docs/superpowers/specs/2026-11-27-touch-command-bar-design.md:248`; this plan's Task 14 headless script (`{ "send": "break", "after": 3000 }` and the "After `break`" bullet) and Task 16 step 10 | as listed |
| No content issues `break`: no behaviour tree `cmd:` or `commands:` names it, no mob idle command, no quest, and `_datafiles/world` holds no `.js` scripts. The greps were capable: the same patterns find `- break` in keywords.yaml and `cmd: callforhelp` in the archetypes | `grep -rnE "cmd: *['\"]?break\b\|commands: *\[.*\bbreak\b" _datafiles/world`; `find _datafiles/world -name "*.js"` (0) |
| No emote alias, spell or exit is named `break` (emote aliases checked against a known entry, `smile`) | `internal/actions/emote_aliases.go:66`; `usercommands.go:645-657` |
| An unknown verb reads "`break` not recognized. Type `help` for commands." and the player emotes looking confused; `help break` then reads `No help found for "break"` | `world.go:1236-1244`; `internal/usercommands/help.go:88-93` |
| `targeting.ReasonDisengage` has some 40 other callers (flee, respawn, charm, death cleanup, retarget) | `grep -rn ReasonDisengage internal modules` |
| (O24) Only Human is `selectable: true`; its `body_parts: [arms, hands, legs, eyes, mouth, skin]` | `grep -ln "^selectable: true" _datafiles/world/dogmud/species/*.yaml`; `species/1-human.yaml:8` |
| (O24) Every player is Human: creation sets the species to human, and `Validate` resets an unknown species to 1; nothing else assigns a player's species | `internal/usercommands/start.go:38-41`; `internal/inputhandlers/login.go:250`; `internal/characters/validate.go:739-741`; `grep -rn "\.SpeciesId = "` |
| (O24) `HasBodyPart` reads the species' `BodyParts` only (no injury or mutation changes it); trip and kick need legs, grapple arms, bash a shield and arms unless the species bashes by nature; fire and throw need gear or a carried throwable; the beast moves need the species' `beast_moves` and no hands | `internal/characters/anatomy.go:11-17`; `internal/actions/player_moves.go:94-174` |
| (O24) So a gearless Human can trip, kick and grapple; the moves level lists the available moves in `orderedMoves()` order | `player_moves.go:121-133`; `internal/usercommands/touch_attack.go:258-292` |
| (O24) The test registries' human (`seedAllRegistries`) has no body parts, so a fixture player in a fight has no move unless given gear (`fightKit`'s bow) | `internal/usercommands/touch_combat_test.go:67, 269`; `touch_combat_guard_test.go:54-58` |
| (O24) The combat `Face` claims the long press without scanning because "the moves level lists Break off" | `touch_attack.go:150-160` |
| Audits name break.go as history and stay unchanged | `docs/superpowers/audits/2026-09-07-narration-viewpoint-audit.md:322`; `messaging-m7-refusal-ledger.md:943-949` |

**Decisions taken without asking:**

| Decision | Why | If wrong |
|---|---|---|
| Per O24, no runtime change: `hasMoves` keeps `s.combat \|\|` and Attack's combat `Face` keeps its long-press mark; their comments now cite the species guard instead of Break off | O24: an empty list in a fight is a sign something is badly wrong, held by a guard and a test, not handled at run time; guard 9's cost stays as it is | |
| The guard reads the species body through `actions.MoveAvailable` on a bare character (no gear, no mutations, no carried items) of each `Selectable` species, counting `actions.PlayerMoves` | The real availability code, so the guard cannot drift from the deck; a bare character leaves out every gear-gated move (fire, throw, a shield's bash), which O24 keeps hidden until usable | Count body parts against a hand-kept list |
| Test fixtures whose species has no body parts (`seedAllRegistries`' human) and relied on Break off in a fight get a body or a bow (`fightKit`) | Their fight then has a move, as every playable species does; the guard holds the real species | |
| A typed `break` gets the ordinary unknown-command reply, with no special line | O16: out of the game; a line naming it would keep it in players' minds | A one-line "Use Flee to leave a fight." |
| History (audits, completed plans, this plan's facts rows such as S18) is left as written; the spec gets a dated note under 7.2 | Never rewrite a record to match the present | |

**Files:** see the File map's Task 21 row.

- [x] **Step 1 (TDD):** `TestBreak_IsGoneForPlayersAndMobs` (`internal/usercommands`): `TryCommand("break", "", uid, 0)` returns not handled, and `mobcommands.TryCommand("break", "", mobInstanceId)` likewise; the Attack level in a fight lists no `break` item. Seen red. Then delete `internal/usercommands/break.go` and `internal/mobcommands/break.go` and their two registrations, run `go build ./...` and `go vet ./...` (which compiles the tests), and treat the error list as the work list: fix one, rebuild, repeat. Sabotage: put the registration back alone (pointing at a stub); the test fails; remove it.
- [x] **Step 2 (the deck, TDD):** in `touch_attack.go`, drop the Break off item (:286-288) and its comments (:24, :119, :275); `hasMoves` and the combat `Face` keep their code, and their comments (:117-120, :154-156) say the moves level is never empty in a fight because every playable species has a special attack (O24, the guard of Step 2a). New row in `touch_attack_test.go`, `TestAttack_AHumanInAFightAlwaysHasMoves`: with the shipped species loaded (`species.LoadDataFiles()` under the guards' config setup), a Human (`species.FindSpecies("human")`) with no gear in a fight gets a moves level of Trip, Kick and Grapple, in `CombatMoveOrder`'s order, and `ok` true. Update the tests the fact table lists: drop `break` from the expected keys and lines; a test whose fixture has no body parts and needs a move in a fight gets `fightKit` or a body; in `touch_interact_guard_test.go` end the two-foe scene with something other than `break` (the scene's comment says "break runs last: it ends the fight"; drop it from `succeed`). Sabotage: give the test Human `body_parts: [eyes]` through `species.SeedSpeciesForTest`; the row fails with an empty level; restore. Run guards
- [x] **Step 2a (the guard, TDD):** `internal/guards/playable_species_moves_guard_test.go`, `TestPlayableSpecies_EachBodyHasASpecialAttack` (O24), set up as `callforhelp_holds_post_guard_test.go:60-75` loads data (config reload, `species.LoadDataFiles()`). For each species with `Selectable` true, a bare `characters.Character{SpeciesId: id}` in `actions.NewUserActor(&users.UserRecord{Character: c})` must have at least one `actions.PlayerMoves` verb for which `actions.MoveAvailable` is true; the failure names the species and says "O24: a playable species with no special attack would leave Attack's list empty in a fight". It also asserts at least one `Selectable` species was seen, so an empty load cannot pass. Seen red first by running it against a seeded species with `Selectable: true` and `BodyParts: [eyes]`; then green on the shipped data. Sabotage: drop `legs` and `arms` from `1-human.yaml`'s `body_parts` in a scratch copy of the data path (`configs` `DataFiles` pointed at it); the guard names Human; restore. 1 to 6 and 9 (`go test ./internal/usercommands/ ./modules/gmcp/ -run 'TestButtons|TestCombat|TestAttack|TestTouch' -count=1`).
- [x] **Step 3 (content):** delete both `break.template` files (`git rm` by name); remove `- break` from both `keywords.yaml`; remove the coverage row (`coverage.yaml:47-48`; `touch_coverage_guard_test.go` fails on a row whose verb no longer registers, so run it); remove the allowlist entry at `messaging_surface_guard_test.go:1329` (run it: a stale entry is reported). Run the help guards (`go test ./internal/guards/ -run 'Help' -count=1`).
- [x] **Step 4 (docs):** `internal/events/context.md:366` and `modules/gmcp/context.md:759-763` (the typed `break` example becomes a typed `flee` or is dropped); the spec, a dated note under 7.2 (line 248): "2026-12-04, O16: Break off and the `break` command are removed; Cancel stays." This plan's Task 14 Step 7: the script's last steps become `{ "send": "flee", "after": 3000 }`, `{ "eval": "__deck()" }`, and the bullet "After `flee`: the effigy may block it; record what `__deck()` shows" (unverified: whether the admin profile holds quest 28; if it does, Task 20 refuses the flee and the step records Dewey's line instead). `docs/PATCH_NOTES.md`, the 3c entry: "The `break` command and Break off in Attack's list are gone. To leave a fight, use Flee." Gate: `go build ./... && go test ./... -count=1`, `DOGMUD_BOOT_SMOKE=1 go test . -run TestSmoke -count=1`, gofmt, `bash tools/lint.sh`, every jstest; then `grep -rnE "\`break\`|\"break\"|Break off" internal modules _datafiles/world --include=*.go --include=*.yaml --include=*.template --include=*.js` shows only Go `break` statements' false positives and history; commit by named paths.

---

### Task 22: Malia's list, revised for Tasks 18 to 21

Malia's 2026-12-04 notes and Tasks 18 to 21 (with O19 to O24) change Task 16's punchlist. Step 9 casts Chrysalis Glow, which gathers over three rounds, because Conviction Spike gathers in one and its Cancel was gone before she could see it. Step 10 no longer expects Break off. New steps check what the owner can see of Tasks 18 to 21. A flee before the trip is now refused (Task 20), so the list finishes the lesson before the last Flee. The punchlist rules at the top of Task 16 hold: ordinary player steps only, logins from real creation, easy names.

**Facts verified against source (worktree at `6fa474852`, 2026-12-04):**

| Fact | Where |
|---|---|
| Chrysalis Glow: alias `glow`, `waitrounds: 3`, `targeting: single`, not harmful; Conviction Spike: alias `spike`, `waitrounds: 1` | `_datafiles/world/dogmud/spells/chrysalis-glow.yaml:3-12`; `conviction-spike.yaml:3, 11` |
| Quest 28 already has new players type a bare `cast glow` (step `glowed`); who a bare glow lands on in a fight is unverified | `28-waking_to_gaius.yaml:393-404` |
| There is no Cast button yet (plan 3e) | `internal/buttons/coverage.yaml` cast row, `plan: "3e"`; Task 16 step 6 |
| Interact's level holds Look (a tap looks at the room; a long press lists what is here, creatures by name), Talk, Consider (the button may read "Cons"; one creature at once, several pick), Get (one item at once, several pick) | `internal/usercommands/touch_interact.go:83-88, 239-288, 337-345`; `touch_interact_floor.go:21-33` |
| Dewey's lines for the three lessons: "That's the whole trick of this world..." (look), "Yours now..." (get), "Your instincts speak true..." (consider); the attack lesson's first whisper "You keep swinging on your own..." | `28-waking_to_gaius.yaml:243-251, 431-436, 583-591, 605-610` |
| The unknown-command reply | `world.go:1241` |
| The effigy deals no damage, so a death there is out of reach of ordinary steps; nothing in the tutorial knocks a player down or grapples them | `mobs/newcomer_antechamber/9614-straw_effigy.yaml:27-36` (`behavior_archetype: combat_passive`) |

**Decisions taken without asking:**

| Decision | Why | If wrong |
|---|---|---|
| Stand in Flee's place and the grappled cell are left out of Malia's list | Nothing in the tutorial knocks a player down or grapples them, and arranging a foe that does needs admin steps; Task 19's tests hold it | Add a step in the world outside the tutorial once a reliable tripping foe is named |
| A death at the effigy is left out, and the home reset too (`sethome` would show "Pothole Coulee (The Mending Hut)" both before and after, since the tutorial key is shown as the default) | The effigy deals no damage and `suicide` is gone (O23), so no ordinary step dies in the tutorial; Task 20's smoke test holds both | |
| Step 9 also types `suicide` | O23 removes it; the check is what the owner can see of that, and if it still worked the player would wake in the Proving | |
| The lesson is finished (spike, then trip) before the last Flee | Task 20 refuses a flee before the trip | |

- [x] **Step 1:** replace Task 16 Step 2's numbered list and its "What this list does not cover" paragraph (Edit tool) with the list below, keeping its opening "Before you start" paragraph.

1. On the S21, upright, open the address and choose Play in Browser. Type `new` and make a character named `fighter` plus today's day and a letter (for example `fighter4a`; if the name is taken, change the letter), with password `test`. When the game asks how much of Gaius you already know, tap 1. Do not log out until the last step.
2. Follow the game's directions north, room by room. Type `hint` whenever you are not sure what to do next. Do three of the lessons with buttons instead of typing (fold the keyboard first):
   - In the first room, when Dewey asks you to look at your guide: tap Interact, press and hold Look, then tap Dewey. Does Dewey answer you, and does `hint` now name the stone or the way north?
   - In the room with the token, when Dewey asks you to get it: tap Interact, then tap Get. Does Dewey say the token is yours now?
   - In The Proving, when Dewey asks you to consider the effigy: tap Interact, tap Consider (it may read "Cons"), and if a list opens, tap the Straw Effigy. Does Dewey say your instincts speak true?
   Do what the hints ask until they ask you to `attack effigy`, then stop following them and go on with step 3.
3. Fold the keyboard. Open the Health tab. To the right of your health bars, is there a block of buttons, two across and four down, with Attack at the top left and your special attacks under it (for example Trip, Kick, Grapple)? Do the special attacks have a plain edge, with no dotted line around them? Are the bars still easy to read beside the buttons, with nothing cut off? Take a screenshot. Close the Health tab.
4. Tap Attack. Does a list open with the Straw Effigy in it, and is Dewey not in it? (The effigy is not hostile, so a tap does not attack it straight away.) Tap Back.
5. Press and hold Attack. Does a list of your special attacks open? Tap Back.
6. Tap Attack, then tap the Straw Effigy. The fight starts. Does Dewey whisper that you keep swinging on your own? Do the arrow buttons and the other-exits button give way to Flee (top left), up to four special attacks, and empty cells, while Attack, and Interact if it was there, stay where they were? (Target, Cast and More are not built yet, so their places stay blank, as before the fight.) Do the special attacks still have a plain edge? Take a screenshot.
7. Tap one of the special attacks. Do all the special attacks go dim together, and come back a few moments later?
8. Type `password` and press Enter. Does the game answer "You can't do that while fighting." and ask you nothing, with Flee and the special attacks still there?
9. Type `break` and press Enter. Does the game say "break not recognized", and does the fight go on? Then type `suicide` and press Enter. Does the game say "suicide not recognized"? Fold the keyboard.
10. Tap Flee. Does Dewey tell you not yet, and does the fight go on?
11. Wait until the special attacks are bright again, then type `cast glow` and press Enter (there is no Cast button yet), then fold the keyboard. The spell takes a few moments to gather. While it gathers, does a Cancel button appear among the buttons, with a dotted edge around it? Do not tap it. (If the game refuses the spell, say what it said.)
12. Press and hold Attack. Does the list hold your special attacks, and Cancel if the spell is still gathering? Tap Back.
13. Open the Map tab. Is Flee in the top left of the arrows there, with the other arrows dimmed? Close the Map tab.
14. Open the Health tab. Is the card taller than it was in step 3? To the right of your bars, is Flee now at the top left, with your special attacks under it, and can you see all four rows of buttons without scrolling? Take a screenshot. Close the Health tab.
15. Turn the phone on its side. Are Flee and the special attacks in the column beside the game, with Menu still at the bottom right? Open the Health tab: are its buttons now two rows of four beside the bars, both rows fully showing? Take a screenshot. Close the Health tab and turn the phone upright again.
16. Finish the lesson: wait until the special attacks are bright again, type `cast spike` and press Enter. When Dewey says it has rested, tap Trip (or type `trip` if Trip is not among your buttons). Does Dewey now tell you to flee?
17. Tap Flee (the effigy may block you: if so, tap Flee again). Once you are out of the ring, are the arrows back? Did you arrive at The Landing?
18. Anything that looked wrong, cut off, too small, or slow: take a screenshot and say which step.

What this list does not cover, and where it is covered instead: Taunt (needs another player holding your foe), Assist (needs a party with auto-attack off) and the potion slot (needs a healing potion in your pack) are held by Task 7's tests and Task 10's guards, and their dotted edge by Task 11's `a contextual slot keeps the shortcut's dotted ring (Taunt)`; a question in a fight that offers choices (not typing) is held by Task 9's `picklock` fixture; Cancel's dotted edge is the one this list shows (step 11). Stand in Flee's place, and the Flee cell while grappled, need a foe that knocks you down or grapples you, which nothing in the tutorial does; Task 19's tests hold them. A death in the tutorial cannot happen by ordinary steps (the effigy deals no damage, and `suicide` is gone); Task 20's `TestSmoke_DeathInTheTutorialWakesInTheProving` holds where one would wake (O23) and the home's reset at Dewey's send-off.

- [x] **Step 2:** in Task 16's opening paragraph, the sentence "so every fight step comes before the last Flee" gains "and the trip comes before it too (Task 20)". Run nothing; commit the plan with the next code commit.

---

### Questions for the owner (Tasks 18 to 21, 2026-12-04)

None open.

- Q4 (Task 18, Dewey's look lesson): answered 2026-12-04, see O19 to O24 (O19).
- Q5 (Task 18, the quest log on three lesson steps): answered 2026-12-04, see O19 to O24 (O20).
- Q6 (Task 19, Flee while grappled): answered 2026-12-04, see O19 to O24 (O21).
- Q7 (Task 20, Dewey's line when a flee is refused): answered 2026-12-04, see O19 to O24 (O22).
- Q8 (Task 20, a death at the effigy): answered 2026-12-04, see O19 to O24 (O23).
- Q9 (Task 21, Attack in a fight when its list would be empty): answered 2026-12-04, see O19 to O24 (O24).

---

## Handed to later plans

- **3g (P24):** dropped conditions join the contextual ranking at the top (D9) and the sideways row 5's second cell (`shortcut-2`) in a fight; until 3g that cell is empty in a fight.
- **3e (P24):** Taunt, Rally and Warcry's fixed home is Cast's Rhetoric level. Until 3e, Taunt shows only as a contextual shortcut in a fight (K9), and a typed `taunt` works as always.
- **3b:** Assist's fixed home (More, People). Until 3b Assist shows only as a contextual shortcut in a fight (R12).
- **3b (O15, Task 19):** in a fight, Stand's fixed home is the Flee cell while the player is knocked down. 3b's More > Recover > Stand must not also offer Stand in a fight, or guard 6 finds two homes.
- **Not wired, for the owner:** the mob planner's healing-potion stub (`internal/planners/survival.go:82-89`) and the AI companion's any-potion pick (`modules/aicompanion/combat.go:650-660`) could call `actions.IsHealingPotion` / `FirstHealingPotion`; either changes how mobs or companions behave, so neither is done here (K10). Filed as an issue at PR time (Task 15).
- **Not unified:** `behaviortree/actions_party.go engageHostilePlayerInRoom` (an older hostility rule: AutoAggro and not at peace, no hated-species path) stays as it is; folding it into `HostileTo` changes behaviour-tree mobs. Filed with the item above.
- **Bugs nearby, unchanged:** #280 (a player shot from another room is not in combat, so the deck shows no Flee there) and #597 (a flee typed while knocked down waits) are combat-engine bugs outside this plan.

---

## Self-review (controller, 2026-12-02)

- **Spec coverage.** Section 7.2 (Attack: tap, pick, long press) is Task 8; section 7's combat state (Flee, four moves, contextual slots, Cancel) Tasks 5 to 7; P17 is superseded by O1 (no questions in a fight), Task 9; O6's plain special attacks and O3's `Top.Side` Task 5, with Side's presses in Task 8; D31 and the Health tab's buttons (O3 to O5) Task 12; the Map tab per state Task 11; guards 1 to 6 and 9 Task 10; D35's config Task 1. Dropped conditions (D9, P24) are 3g's, Taunt's fixed home 3e's and Assist's 3b's ("Handed to later plans").
- **Placeholders.** `<scratchpad, full path>`, `<pid>` and `<n>` are values known only at run time; no step says "as above" or "similar to".
- **Names.** Every symbol a later task calls was checked against its defining task (RC12; the renames are in the reconciliation report). The O1 revision removed `Button.Keep`, `keptCells`, `keptShown`, `withKept`, `IsKeptId`, `events.CmdCancelsPrompt` and `users.SetPromptAside`; a grep of the whole plan finds them only in withdrawn rows (and the Names section's withdrawn list) and in Task 9's opening note, besides this line.
- **Known risk.** The Health tab's button width and the narrowed bars are measured only in Task 14's headless shots and Malia's check (Task 16). Out of a fight the round build now asks the four move providers and one Attack scan (K30); guard 9's bound holds it, and Task 8 Step 10 says to cut allocations if it fails, never the bound. O1 changes typed play on every client (K27); the patch notes say so. K31 (a half-typed password set aside) was decided without the owner for security; the PR body and the patch notes tell him, and a player who was not typing loses one command, told so in one line. Task 2's extraction must keep `CommandIsReady` unchanged for every verb; its drift test and the characterisation tests are the net.
- **Not verified here.** No draft was compiled. Tasks 11 and 12's client code, as revised for O1 and O3 to O6, was applied block by block from this plan to a scratch copy of master's client files (each old text found exactly once): the new tests failed as Step 2 of each task says, every jstest and webclient test then passed (`companion-relay.test.js` aside, which needs the Go source the scratch copy lacks and fails on master's copy too), and each of the 15 sabotages failed the rows its step names. The Health grid's width on a real phone is unverified until Task 14's shots. The Go tasks were written against the source but not built. The O1 to O7 revision (Tasks 5, 6, 8, 9, 10, 13) was written against master `d0f599ffd` and not compiled either.

## Open questions for the owner

None open: Q1 to Q3 answered 2026-12-02, see O2 to O6; Q4 to Q9 answered 2026-12-04, see O19 to O24.
