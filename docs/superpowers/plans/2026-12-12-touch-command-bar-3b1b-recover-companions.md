# Touch 3b-1b: More > Recover and More > Companions (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development
> (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** More gains two groups. **Recover** holds the posture row for where the player is
(standing: Rest; sitting: Sleep, Stand; prone or supine: Stand; asleep: Wake), Eat or drink
(the player's food and drink as item buttons) and Quaff (their potions, bandolier first).
**Companions** lists every companion the player has, wherever it is, one button each; a
companion opens Look, its auto-assist toggle and Dismiss. The `dismiss` command asks a yes/no
question first, typed or pressed (owner 2026-12-12). More's level becomes Companions,
Recover, Stealth, Hint, Help (Character arrives with 3b-2, People with 3b-1c).

**Status:** approved by the owner 2026-12-12 ("Let's mark the plan as approved"). Build
subagent-driven. History: drafted 2026-12-12, revised after the skeptics BAR the same day
(Review record below) and the owner's answers to Questions 1 to 4.

**Spec:** `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md`, section 2 with
both 2026-12-12 amendments (after the hands-on; brainstorming 3b-1b), section 1.1a (item
buttons), 1.2 (the posture helper), 6, 6a and 7. The owner split plan 3b-1 again on 2026-12-12
("Split"): 3b-1b is Recover and Companions, 3b-1c is People. Spec 3
(`2026-11-27-touch-command-bar-design.md`) P10, P24, R16, R22, D19, B31, O15. Issue #779.

**Architecture:** Both groups are rows of `moreTop` (`touch_more.go`), the table 3b-1a built.
Recover is a group of entries: four posture entries that read one rule, `postureRow`
(`touch_stand.go`, the stand cell's `forwardPosture` becomes its getting-up entry), then Eat or
drink and Quaff, which list piles through the 3b-0 item helpers (`pilesOf`, `pileItem`) over
two new target kinds. Their press checks call the commands' own finders, `actions.FindFood`
(today's `findFood`, exported) and `actions.FindPotion` (extracted from `Quaff`), and what each
command takes is one predicate in `actions` (`EatTakes`, `QuaffTakes`, the second shared with
the potion slot's `FirstHealingPotion`). Companions is one entry with its own level: a button
per companion, its line naming it as `GetCompanion` finds it (`companionRef`); its level path
and every press check carry one per-record identity (`companionKey`: its index and a digest
of the whole list), so a path or press built before any companion left, arrived or moved is
refused. Dismiss is left out by the rule the command refuses with (`dismissRefused`, shared).
The `dismiss` command itself asks a yes/no question first, for typing and the deck alike
(owner 2026-12-12), through `prompt.AskConfirm`, which the deck already shows as choice
buttons (J55); the question says what happens to the companion's gear (J57).
The asleep rule stays the layout's alone (`moreGroupShown`, J2); More adds no per-entry asleep
check. Nothing changes in `internal/buttons`: the group keys and the asleep rule exist (J1,
J2).

**Tech stack:** Go (internal/usercommands, internal/actions, internal/characters,
internal/guards), YAML (coverage), Go tests, the touch golden record.

**Worktree:** `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-touch-3b1b`, branch
`feat/touch-3b1b-recover-companions`, off master after this plan merges; its
`CARGO_TARGET_DIR` is not used (Go). Name it in the handoff when created.

## Facts verified against source (master `6dc219dc4`, 2026-12-12)

| # | Fact | Source |
|---|---|---|
| J1 | `GroupCompanions = "companions"` and `GroupRecover = "recover"` exist beside Character, People, Stealth, Hint, Help, in deck order | `internal/buttons/layout.go:97-103` |
| J2 | `moreGroupShown`: asleep only Character, Recover, Hint and Help show; `levelNow` refuses a hidden group's path and drops hidden items from More's top level | `layout.go:111-116`; `internal/buttons/level.go:190-194, 217-219` |
| J3 | `moreTop` is Stealth (a group), Hint, Help; `moreEntry` is `key`, `verbs`, `item`, `level`, `label`, `group`; a group shows while one of its entries does, with aria `"<Label>: "` and its items' labels | `internal/usercommands/touch_more.go:47-66, 79-102, 146-154` |
| J4 | `entryItem` hides an entry in a fight unless `fightAllows(verb)` (registry `AllowedInCombat`); the verb is its line's first word, or `verbs[0]` for an item that opens; it sets `Key` only when the item left it empty | `touch_more.go:70-73, 79-102` |
| J5 | `openEntry` opens a path only while the entry's item still shows, then calls `entryLevel`; `Level` refuses a long press | `touch_more.go:104-133, 157-172` |
| J6 | `interactScan` has `ctx`, `user`, `room`, `combat` (`ctx.State == StateCombat`) | `touch_interact.go:105-129` |
| J7 | `forwardPosture(c)` returns only the getting-up move: Wake while `Sleeping`, Stand while `standsUp` (sitting, prone, supine); its comment says Recover "adds Rest and Sleep itself". `posture` is `key, label, aria, line`; `postureWake` key `wake`, `postureStand` key `stand` (`kindStand`); `Face` compares `p == postureStand`; `standsUp` has no other caller | `touch_stand.go:36-74, 80-93`; `grep -rn standsUp internal` |
| J8 | Registry flags `{Func, AllowedWhenDowned, AllowedInCombat, AdminOnly}`: `companion` and `companions` `{true, true}`, `dismiss` `{false, true}`, `drink`, `eat`, `quaff` `{true, true}`, `sit`, `rest`, `sleep`, `wake` `{false, false}`, `stand` `{true, true}` | `internal/usercommands/usercommands.go:35-40, 109-110, 118, 120-121, 189, 236-240` |
| J9 | Asleep, typed play refuses no command by a flag: `TryCommand` cancels every `CancelOnAction` condition before running any command except those `keepsSleep` names (`sit`, `rest`); Sleeping (condition 15) is `cancel-on-action`, so every other command wakes the player first and runs. Typed `sit`/`rest` asleep stay asleep and `actions.Sit` refuses (`SitRefuseAsleep`) | `usercommands.go:56-67, 423-427`; `_datafiles/world/dogmud/conditions/15-sleeping.yaml`; `internal/actions/sit.go:29, 45-53` |
| J10 | `actions.Sit` refuses asleep, busy, already sitting, fighting, grappling, or not standing; `actions.Sleep` refuses only in a fight (any position may sleep); `Stand` wakes a sleeper, stands a sitter free, refuses standing, grappled, or not prone/supine | `actions/sit.go:45-69`; `actions/sleep.go:33-50`; `usercommands/stand.go:20-50` |
| J11 | `Character.IsStanding` is true with no position machine; `Machine.IsStanding` is the `Standing` state only (a clinch is not standing) | `internal/characters/position_predicates.go:16-21`; `internal/state/position/position.go:155` |
| J12 | In a fight the Flee cell is a fixed-home button (`HomeFixed`, keyed by its face) that shows Stand while knocked down (O15); guard 6 (`homeRoots`) skips only shortcut cells and shortcut items, so a fixed Stand in More in a fight would be a second home | `internal/buttons/top.go:236-251`; `button_home_guard_test.go:38-70` |
| J13 | Eat and drink are one command (`actions.ConsumeFood`): `findFood` looks for an edible item in the pack, then the bandolier, then a potion, then anything; spoiled food (`Item.IsSpoiledFood`) is refused; the line says eat or drink by the item's type (`items.Drink`) | `internal/actions/food.go:28-84, 144-164`; `internal/items/aging.go:254-265` |
| J14 | `Quaff` searches the bandolier first (`FindInPotions`, unfiltered), then the pack drinkable-first (`FindInBackpackWhere` on `items.Drinkable`), then the pack unfiltered; its only callers of that block are inside `Quaff` | `internal/actions/drink.go:185, 223-243` |
| J15 | `findFood` has one caller (`ConsumeFood`); `actions/context.md:114` names it | `grep -rn findFood internal` |
| J16 | Item types and subtypes: `Potion`, `Food`, `Drink`; `Drinkable`, `Edible`, `Throwable` | `internal/items/itemspec.go:140-162` |
| J17 | A pile ref is `items.PileRef(key)` = `"@pile:<key>"`; `FindInPotionsWhere` and `FindInBackpackWhere` read it first, the filter applying to a pile's copies | `internal/items/handle.go:15-28`; `internal/characters/inventory.go:359-385, 459-490` |
| J18 | Food, drink and potions stack by `CraftedRound` too (`stacksByRound`), so a food stack's copies age together | `internal/items/stack_identity.go:32-38` |
| J19 | `SpoiledNow` marks only potions an Alchemy 6 character sees turned; it is the spoiled test every stacked list passes to `items.Stacks` | `internal/characters/bandolier.go:119-131` |
| J20 | The 3b-0 item helpers: `itemFace`, `carriedPile` (fields `st items.Stack`, `key`, `first candidate`; methods `ref()`, `place()`, `holds()`), `pilesOf(s, rule)` (stacks a rule's candidates by `items.Stacks` with `SpoiledNow`), `pileLabel`, `pileItem(p, action)` (key, label, face, aria with count and place, `holds`). `carriedPile.holds` switches on `first.check`: `holdsStorable`, `holdsStored`, else `carriesPile` | `internal/usercommands/touch_items.go:13-108` |
| J21 | Target kinds end with `tkStorable`, `tkStored`; places are `placePack`, `placeBag`, `placeStorage`; `holdsCheck` ends with `holdsStorable`, `holdsStored`; `tkThrowable` reads `actions.CarriedThrowables` (pack, then bandolier); `tkStorable` reads two pools with a place each | `touch_targets.go:62-87, 147-185, 904-1000` |
| J22 | `countOf(k)` counts a kind's candidates without building a list; Storage's level shows Put in by `s.countOf(ruleStorable.key()) > 0` and its pile levels are `LevelFace{Stay: true}` with lines `"storage add " + p.ref()` | `touch_targets.go:637-647`; `touch_interact_trade.go:186-214` |
| J23 | `bothHold(a, b)` joins two press checks; `carriesPile`, `storesPile`, `inStorage` are the pile press checks, each finding the item as its line will | `touch_targets.go:1195-1204, 1264-1307` |
| J24 | `companion` has four forms: bare lists; `<name>` shows one; a rest ending `" assist on"`/`" assist off"` toggles; `" name "` renames. Each resolves with `Character.GetCompanion` and refuses `You have no companion named "<x>".` | `internal/usercommands/companion.go:39-89, 128-155` |
| J25 | `GetCompanion(name)` uses `util.FindMatchIndexIn` over the companions' names: exact, then starts-with, then the ranked contains fallback, and **a close match when no full match**; `N.name` and `name#N` pick the Nth (`GetMatchNumber`) | `internal/characters/companions.go:99-116`; `internal/util/util.go:394-425, 449-500` |
| J26 | `dismiss <name>` resolves with `GetCompanion`, refuses a bonded companion `companionai.DrivesBonded` drives, and removes the record with `RemoveCompanion(instanceId)`, which removes the **first** record with that instance id | `internal/usercommands/dismiss.go:51-116`; `companions.go:142-151` |
| J27 | A fallen bonded companion keeps its record with `InstanceId = 0`, so two such records share instance id 0 | `internal/hooks/companion_bonded.go:31-46` |
| J28 | `CompanionInfo` fields used here: `MobId`, `InstanceId`, `SourceType`, `Name`, `AutoAssist`; `CompanionBonded = "bonded"` | `companions.go:44-66` |
| J29 | `companionai.DrivesBonded(mobId)` is nil-safe (false with no module); tests install a check with `companionai.SetDrivesCheck` (`drives` helper) | `internal/companionai/companionai.go:96-101`; `dismiss_bonded_test.go:34-41` |
| J30 | The deck numbers twins `"<Name> #N"` (look's ordinals for creatures, serial order for corpses, D19) | `internal/actions/visible_labels.go:23-66` |
| J31 | No yes/no step exists on deck buttons (`grep -rni confirm internal/buttons/*.go` finds nothing outside tests); the game's yes/no menu is `menu.Confirm`, used by talk and admin builders | `internal/menu/resolve.go:137`; `internal/conversation/talk.go:344` |
| J32 | Coverage rows with `plan: "3b-1b"` are 18: People's `assist`, `follow`, `online`, `party`, `party accept`, `party autoattack`, `party invite`, `party leave`, and Recover/Companions' `companion`, `companions`, `dismiss`, `drink`, `eat`, `quaff`, `rest`, `sit`, `sleep`, `stand`. `wake` is built and its home reads "plan 3b-1 adds More > Recover" | `internal/buttons/coverage.yaml:27-29, 65-67, 82-84, 102-114, 125-127, 202-221, 250-252, 275-277, 304-312, 319-321, 377-378`; `grep -c 'plan: "3b-1b"'` = 18 |
| J33 | Guard 2's `touchPlans` holds `3b-1b` but no `3b-1c`; a plan id is any key of that map; a pending row fails once a file named `touch-command-bar-<id without dashes>` then `-` or `.` is in `plans/completed`; `touchPlansBuilt` ends with `3b-1a` | `internal/guards/touch_coverage_guard_test.go:36, 91-99, 134-141, 202` |
| J34 | The stale guard fails on a walked item whose `Holds` builder is not in `knownHoldsBuilders`, and on a pressable item with no binding whose line is not in `unboundItems`; bindings are read from text (`ref`, `pool`, `pile`, `recipe`, `noun`); the `pile` remover clears the pack only | `touch_targets_guard_test.go:42-95, 174-218, 299-341, 413-475` |
| J35 | `goldenNames` names pack stacks `<pile:N>` and the bandolier's items `<bandolier:N>`, but no bandolier stack key | `internal/usercommands/touch_deck_golden_test.go:60-104` |
| J36 | `holdsName` names a press check by its builder; the golden record prints it | `touch_deck_golden_test.go:132-141, 304, 466-472` |
| J37 | 3b-1a tests pin More's exact keys: `touch_more_test.go:50, 52, 62` (`[hint help]`, `[stealth hint help]`), `:95-96` (the fight), and `:138` (`checked == 4` lines built) | `internal/usercommands/touch_more_test.go` |
| J38 | Test helpers: `edqScene` (user 1, lit room, pack and bandolier emptied, test bread, tea, tonic, Herbal Tea and more), `edqCarries`, `seedDismisser`, `drives`, `seedSleep`, `fallAsleep`, `setCombatPositionParallel`, `getTestUserAndRoom`, `interactCtx`, `forgetDeck`, `moreLevel`, `moreKeys`, `openPath` (Interact only), `buttonByAria`, `tapTwiceInARow`, `runLine` (`TryCommand` with `CmdTyped|CmdButton`), `hoodFixture`, `touchScenes` | `eat_drink_quaff_test.go:14-58`; `dismiss_vitals_test.go:27-63`; `dismiss_bonded_test.go:34`; `touch_wake_test.go:21-38`; `usercommands_test.go:41, 379`; `touch_interact_test.go:27`; `touch_combat_test.go:59`; `touch_more_test.go:25-42`; `touch_items_test.go:86-185`; `touch_interact_guard_test.go:48, 849-857`; `hood_test.go:27` |
| J39 | The golden is re-recorded with `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden`; the cost pins are `TestTouchGuard_TheTopBuildMakesNoLabels` and `TestTouchGuard_TheTopBuildScansNoMore` | `touch_deck_golden_test.go:29, 395`; `touch_targets_guard_test.go:543, 695` |
| J40 | The README row for 3b-1a sits in the touch plans table | `docs/README.md:517` |
| J41 | `Press` on a level item: while its level is current (the held level, same room, same state) it re-resolves nothing and runs the stored item's `Holds` (`itemSeen`); only when the level is no longer current does it rebuild the path (`itemNow`, `levelNow`) and look the item up by key | `internal/buttons/level.go:90-99, 104-109, 330-379, 234-261` |
| J42 | `Stay` is per level (`LevelFace{Items, Stay}`), no item has its own; the rebuild after a stay press resets the client to the top when the path no longer builds (`buildLevel` returns `resetResult`) | `internal/buttons/provider.go:88-91`; `level.go:116-120` |
| J43 | `StateOf`: prompt, pages, dialogue, then `combat` while `IsInCombat`, then `asleep`, else `free`; sitting, standing and lying down are all `free` | `internal/buttons/state.go:15-31` |
| J44 | `FirstHealingPotion` walks `[][]items.Item{char.PotionItems, char.Items}` ("quaff's own search order") and skips a potion `BandolierSustainsAny` covers; `Quaff` refuses that potion after its lookup (`DrinkRefuseSustained`) | `internal/actions/healing_potion.go:40-55`; `drink.go:263-272` |
| J45 | After `findFood`, `ConsumeFood` refuses anything not `items.Edible` (a potion with the quaff pointer) and spoiled food; `findFood` reads edible in the pack, edible in the bandolier, then potions, then anything | `internal/actions/food.go:52-84, 144-164` |
| J46 | World items: the 3 `type: drink` items are all `subtype: edible`; the 6 `type: food` all `edible`; the 34 `type: potion` all `drinkable` | `grep -rl "^type: drink" _datafiles/world/dogmud/items \| xargs grep -h "^subtype:"` (and the same for food, potion) |
| J47 | Between `GetCompanion` (`dismiss.go:66`) and the removals (`:97`, `:116`) `Dismiss` calls `mobs.GetInstance`, the mob's own `IsCharmed`/`RemoveCharm` and the player's `TrackCharmed`, which writes `CharmedMobs` only; none writes `Companions` | `dismiss.go:66-117`; `internal/characters/charminfo.go:28-38, 60-85` |
| J48 | `companion`'s parser tests the `" assist on"`/`" assist off"` suffix, then `" name "`, before `GetCompanion`; a nickname is letters only, 2 to 20; no mob template's name (647 `name:` lines under `mobs/`) contains `" name "` or ends in `" assist on"`/`" assist off"` | `companion.go:70-84, 444-454`; `grep -rhE "^\s+name:" _datafiles/world/dogmud/mobs` |
| J49 | `companions` is its own registry key running `Companion` (`usercommands.go:110`), so bare `companions` lists what bare `companion` lists; `keywords.yaml:259` aliases it for help only (`help-aliases`, from line 240); guard 6 keys commands by registry name; the coverage guard reads rows and walks no deck | `usercommands.go:109-110`; `_datafiles/world/dogmud/keywords.yaml:240, 259, 320`; `button_home_guard_test.go:22-37`; `touch_coverage_guard_test.go:153-276` |
| J50 | `pilesOf` stacks a rule's candidates from every pool together (`items.Stacks` over the candidate list), so one stack key in two places is one pile; its place and its count's first copy are the first candidate's, the pool the list reads first | `touch_items.go:37-47, 64-82` |
| J51 | `CompanionInfo` has no id of its own (MobId, runtime InstanceId, SourceType, Name, BaseName, Nickname, AutoAssist, ...) | `companions.go:59-70` |
| J52 | Spec 6a lines 1 to 3: line 1 is `TestInventoryGolden`; line 2 is walked by `tools/playtest/goals/2026-12-09-item-sanity.yaml` (3b-0a); line 3 by `tools/jstest/inv-stack.test.js` and the hands-on by eye, the harness having no browser (that file's notes) | `internal/usercommands/inventory_golden_test.go:101`; `2026-12-09-item-sanity.yaml:25-35`; spec 6a |
| J53 | `fightKit` holds a loaded bow, carries a healing potion ("Mending Draught") and starts a fight with a foe | `internal/usercommands/touch_combat_guard_test.go:61-69` |
| J54 | `tapTwiceInARow` presses, runs the line, then `NoteStay` and `RefreshStay` as the deck does after a stay press | `touch_items_test.go:166-186` |
| J55 | A yes/no asked by any command becomes deck buttons: an open prompt makes the deck state `prompt` (`StateOf`), and `choiceTop` builds one button per answer, labelled by number (`1`, `2`) and spoken as its words (`1. Yes`, `2. No`), each bound to that question's menu; a press whose owner matches goes to `RoutePromptInput` as the answer, and the prompt's command runs again; a press on an older button while a prompt is open is dropped | `internal/buttons/state.go:19-20`; `internal/buttons/choices.go:82-107, 133-176`; `internal/buttons/choices_test.go:214-229` (`AskConfirm` on the deck); `world.go:1148-1166`; `internal/users/userrecord.promptroute.go:24-66` |
| J56 | `prompt.AskConfirm(question, yes, no)` asks a two-entry menu (Enter picks no); `StartPrompt` opens nothing in a fight, says "You can't do that while fighting." and returns nil; the player-flow pattern is `guildCreate`'s: `StartPrompt`, `NonModal = true`, `AskConfirm`, render while not done, `ClearPrompt`, read `Response`; `Prompt.Store`/`Recall` keep state between runs; `AskMenu` reuses a question only while its words are the same | `internal/prompt/prompt.go:140-166, 192-203`; `internal/users/userrecord.go:915-985`; `internal/usercommands/guild.go:157-171` |
| J57 | What `dismiss` does to a companion's gear, by case: no live creature (any kind): the record is removed with the gear saved on it (`Items`, `Equipment`); summoned, conjured, raised, and bonded while undriven: `mob.Command("despawn")`, which destroys the instance and drops nothing; charmed (and any other kind, e.g. `pet`): the creature stays in the world with its gear and, only when beside its owner, turns on them. `help dismiss` already says "Gear Is Not Returned" in the same terms | `dismiss.go:94-103, 119-158, 160-208`; `internal/mobcommands/despawn.go:9-27`; `internal/mobs/mobs.go:889-893`; `internal/characters/companions.go:80-82`; `_datafiles/world/dogmud/templates/help/dismiss.template` |
| J58 | `dismiss` is `AllowedInCombat` today (`{Dismiss, false, true, false}`); a command flagged otherwise is refused in a fight by the dispatcher with `refusal.WhileFighting(user, "do that")`, the line `StartPrompt` says; `help dismiss` speaks of "freeing a slot in the middle of a fight" | `usercommands.go:118, 509-515`; `dismiss.template` |
| J59 | A character made through `new` has no way to a companion at once: the starter spellbook is `conviction-spike`, `chrysalis-glow`, `identify` | `internal/characters/character.go:386-395` |
| J60 | Five existing tests call `Dismiss` directly and expect it to act at once | `dismiss_bonded_test.go:23`; `dismiss_charm_presence_test.go:71, 97`; `dismiss_vitals_test.go:73, 101` |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| People's eight rows move to a new plan id `3b-1c`; `3b-1b` keeps the ten Recover and Companions rows | The owner's split ("Split"); the guard keys plans by id and file name (J33) | Rename; the rows move with it |
| One posture rule: `postureRow` lists every move for the position; `forwardPosture` becomes "the getting-up entry of `postureRow`" | Spec 1.2 asks for one function. Its words "the stand cell shows its first" cannot hold with its own order (sitting: Sleep, Stand), and the code already shows only the getting-up move (J7) | Keep two functions and a test tying them |
| In a fight Recover has no posture row; Stand stays the Flee cell's (O15) | Rest, Sleep and Wake are not allowed in a fight (J8); a second fixed Stand would break one home per command (R16, J12) | Show Stand in Recover in a fight and teach guard 6 an exception |
| Recover shows when it holds something, like every group: on your feet in a fight with nothing to eat or quaff, More has no Recover | The group table rule (J3); an empty level helps no one | A dim Recover that opens to nothing |
| Asleep, More adds no rule of its own: the layout shows Recover (J2), and Recover holds what its entries find. So asleep it holds Wake, plus Eat or drink and Quaff when food or a potion is carried: the owner's answer A to Question 2, pinned by Task 5's asleep test | Spec 2: "the layout decides it from the asleep state, not each provider"; typed play wakes a sleeper and runs any command but sit and rest (J9) | (answered) |
| The posture row follows the position only; busy (casting, crafting) does not hide Rest or Sleep | The spec's row is by position (P10); the command says why it refuses | Hide them while busy |
| A posture button shows and holds by one predicate, `postureOffered`: out of a fight, `postureRow` offers it | One rule for sight and press (B31); a Stand built before a fight never runs as a second home beside the Flee cell (R16) | None: this is a fix found in review |
| Spoiled food is left out of Eat or drink; turned potions stay in Quaff with their "(turned)" mark; a potion a worn ambient bandolier already sustains is left out of Quaff | `eat` refuses spoiled food (J45); `quaff` takes a turned potion and refuses a sustained one (J44). Food stacks age together, so a stack is wholly spoiled or not (J18) | List them and let the command refuse |
| What each command takes is one exported predicate in `actions`: `EatTakes(it, now)` (edible, not gone bad) and `QuaffTakes(char, it)` (drinkable, not sustained). `FirstHealingPotion` calls `QuaffTakes` too | Spec 3.2 "stated once", as `storageTakes` is for Storage; the potion slot already had its own copy of the sustained test (J44) | Keep the tests inline in the deck |
| Each food button sends `eat` or `drink` by the item's type (`items.Drink` drinks) | The game's own line names the verb by type (J13); every world drink is `subtype: edible`, so Eat or drink lists it (J46) | Send `eat` always |
| Food and potion buttons send pile refs, one per tap, and their level stays open | The 3b-0 ruling of 2026-12-10, as Sell and Storage do (J22) | One button per item |
| A stack in both the pack and the bandolier is one button, counted across both and named by the place the command reads first (the pack for food, the bandolier for potions) | `pilesOf` stacks across pools and names the first copy's place (J50), as Storage's Put in names a pack-and-bag pile by the pack; listing the pools in the finder's order makes the named place the one the line takes from | Two buttons, one per place, each line naming its place |
| The deck's press checks call the commands' finders: `actions.FindFood` (exported `findFood`) and `actions.FindPotion` (extracted from `Quaff`, behaviour unchanged). The lists' pool order is stated in `eachCandidate`; a test runs the real command both ways (every listed button takes one copy of its own stack from the place it names, and every carried stack the command takes is listed) | One pool source is not possible without rewriting the finders: `findFood` interleaves the places per filter (edible pack, edible bandolier, potion pack, ...) and `FindPotion`'s pack pass is filtered then unfiltered (J14, J45), so neither reads one pool slice | Add enumerators to `actions` beside the finders |
| A companion's line names it as `GetCompanion` finds it: its name, or `N.<name>` when an earlier companion answers first; twins are labelled `"<Name> #N"` as look numbers creatures | The command's own resolver (J25); D19's numbering (J30) | Another label form |
| A companion's level path and every press check carry one identity, `companionKey`: the record's index and a digest (FNV-32a, hex) of the whole list's names, templates, kinds and live instances. Any companion leaving, arriving or moving refuses every older path and press; Assist's own state is left out of the digest, so Assist relabels in place | Records have no id (J51), and two can match in every field (two fallen bonded companions of one template, J27), so only the list can tell #1 from #2; `GetCompanion` also falls back to a close match (J25). The one existing digest, `items.stackDigest`, is unexported and item-only | Bind by name and record fields (the reviewed draft) |
| Accepted gap: if a companion leaves and an identical one arrives in its place between building and pressing, the list reads the same and a press acts on the newcomer, which matches the button in every field the player sees | No field tells them apart (J51) | Add an id to `CompanionInfo` (a save format change) |
| Auto-assist shows its state: "Assist: on" or "Assist: off", a tap flips it, a late tap after the state changed is refused | The cell is small; People's "Followers: on/off" ruling uses the same form | "Auto-assist" with the state in the aria only |
| Dismiss is left out exactly when `dismiss` would refuse: a bonded companion the AI module drives, through one helper both read | The owner's design; one rule (J26) | Show it and let the command refuse |
| `dismiss` removes the record it resolved (`RemoveCompanionRecord`), not the first with that instance id. Recorded in spec 6a's change table; the owner confirmed it (Question 3) | Found while reading: two fallen bonded companions share instance id 0 (J27), so `dismiss 2.<name>` removed the first one | (answered) |
| The dismiss question's words, by what happens to the gear (J57): "Dismiss <name>? Anything it carries or wears is lost." when the companion is despawned or has no live creature; "Dismiss <name>? It keeps what it carries and wears, and it will attack you." for a charmed creature beside you; "Dismiss <name>? It keeps what it carries and wears." for one elsewhere. Answers "Yes" and "No"; No and Enter say "You keep <name>." | The owner's reason ("destroys any gear") holds for the despawned kinds only; a charmed creature walks off with its gear (J57, and `help dismiss`), so the question says each case truly | One sentence for every case |
| A dismiss answered after the companion list changed is refused ("Your companions changed before you answered. Nothing was dismissed."): the question stores `companionKey` when asked and compares it when answered | "Spirit Wolf" can find another wolf by then (J25, J27); a Yes must never act on a companion it did not ask about | Re-resolve the name and act on whatever it finds |
| `companionKey`, `companionAt`, `companionIndex` live in `companion.go`, shared by the `dismiss` question and the deck | One identity rule for both paths | Two copies |
| A companion's level stays open after Look and Assist. Dismiss's press opens the question (the deck goes to the choice state); once Yes went through, the old level does not come back: the rebuild finds the list changed, `companionAt` refuses the path, and the client returns to the top (J42). A second tap on the old Dismiss while the question is open is dropped (J55) | `Stay` is per level (J42); the per-record path closes it | Stay off for the whole companion level (Assist then closes too) |
| The `dismiss` help file gains one line that it asks first and cannot be used in a fight, and loses "freeing a slot in the middle of a fight" | The help would be wrong otherwise (J58) | Leave help as is |
| The hands-on walks the dismiss question only if the tester already has a character with a companion; a character made through `new` cannot get one at once (J59). Otherwise the playtest goals file and the Go tests cover it, and the PR says so | Owner tests use real characters and ordinary play only | Give the tester a summon spell (not ordinary play) |
| `companions` keeps its row's home, More > Companions, noted as the list it prints; no button sends `companions` and the one-home walk leaves it out | It runs the same `Companion` function as `companion` (J49); the group's list is what bare `companions` prints | Mark it typed only |
| Spec 6a line 2 reuses 3b-0a's goals file `2026-12-09-item-sanity.yaml`, run unchanged on this branch; this plan's own goals file walks Recover and Companions and typed `dismiss 2.<name>` | One walk of line 2 kept in one place (J52) | A second line-2 walk in this plan's goals file |
| Companions sits before Recover, both before Stealth | The layout's group order (J1) and the brief's order | Another order |
| A new golden scene, "a companion and a meal" | The record and the stale guard must see the new levels with a companion, food in the pack and a potion in the bandolier | Fold them into an existing scene |
| The owner's hands-on covers Recover; Companions is covered by tests and the playtest goal file, plus the dismiss steps when the tester has a companion (row above) | A character made through `new` has no companion (J59), and owner tests use ordinary play only | An owner step with a character that has a companion |
| Taken while building, 2026-12-14: Quaff lists a potion even when `quaff` would refuse it for toxicity | Toxicity is a passing state like busy (the busy row above), and the refusal line names the reason | `QuaffTakes` adds the toxicity gate |
| Taken while building, 2026-12-14 (found in review): Assist's two states are keyed by what the press does (`assist on` / `assist off`), as Hood and Unhood are, so a late tap after the state changed is refused | A press that outlived a state change finds no item of its key in the rebuilt level and is never run as the other | Key Assist once and rely on `assistIs` alone |
| Taken while building, 2026-12-14: guard 1 (the round trip) does not walk More (since 3b-1a); the new buttons are driven through their real commands by their own tests instead | Widening guard 1 is a guard-wide change; the owner decides it | Guard 1 walks More too |

## File map

- Modify `internal/buttons/coverage.yaml` (8 rows to `3b-1c`; `wake`'s home), `internal/guards/touch_coverage_guard_test.go` (`3b-1c`; `touchPlansBuilt` gains `3b-1b`).
- Modify `internal/usercommands/touch_stand.go` (`postureRow`, `postureRest`, `postureSleep`), `touch_wake_test.go` (the row's table).
- Modify `internal/usercommands/touch_more.go` (`moreTop`); create `internal/usercommands/touch_recover.go`, `touch_recover_test.go`.
- Modify `internal/actions/food.go` (`FindFood`, `EatTakes`), `internal/actions/drink.go` (`FindPotion`, `QuaffTakes`), `internal/actions/healing_potion.go` (`FirstHealingPotion` calls `QuaffTakes`), `internal/actions/context.md`; tests in `internal/usercommands/eat_drink_quaff_test.go` and `internal/actions/healing_potion_test.go`.
- Modify `internal/usercommands/touch_targets.go` (`tkFood`, `tkPotion`, `placeBandolier`, `holdsFood`, `holdsPotion`, `ruleFood`, `rulePotion`, `eatsPile`, `quaffsPile`), `touch_items.go` (`carriedPile.holds`).
- Modify `dismiss.go` (`dismissRefused`, `dismissQuestion`, `confirmDismiss`, `RemoveCompanionRecord` calls), `companion.go` (`companionKey`, `companionAt`, `companionIndex`), `usercommands.go` (`dismiss`'s fight flag), `internal/characters/companions.go` (`RemoveCompanionRecord`), `dismiss_bonded_test.go`, `dismiss_charm_presence_test.go`, `dismiss_vitals_test.go`; create `internal/usercommands/dismiss_confirm_test.go`; modify `_datafiles/world/dogmud/templates/help/dismiss.template`.
- Create `internal/usercommands/touch_companions.go`, `touch_companions_test.go`.
- Modify `internal/usercommands/touch_more_test.go` (pins, asleep test), `touch_items_test.go` (`openPathOn`), `button_home_guard_test.go`, `touch_targets_guard_test.go`, `touch_deck_golden_test.go`, `touch_interact_guard_test.go` (a scene); re-record `testdata/touch_deck_golden.txt`.
- Docs: `internal/usercommands/context.md`, `internal/characters/context.md`, the 3b spec (1.2's sentence, 6a's change table), `docs/PATCH_NOTES.md`, `docs/README.md` (this plan, added with the draft; the new goals file); create `tools/playtest/goals/2026-12-12-recover-companions.yaml`.

---

### Task 1: Plan ids and the coverage rows

**Files:** `internal/buttons/coverage.yaml`, `internal/guards/touch_coverage_guard_test.go`.

- [ ] **Step 1:** In `touch_coverage_guard_test.go:36`, add `` `3b-1c`: true `` after `` `3b-1b`: true ``.
- [ ] **Step 2:** In `coverage.yaml`, set `plan: "3b-1c"` on exactly these eight rows: `assist`,
  `follow`, `online`, `party`, `party accept`, `party autoattack`, `party invite`, `party leave`.
  The other ten `3b-1b` rows stay.
- [ ] **Step 3:** The `wake` row's home becomes
  `"More > Recover > Wake (posture row, P10); asleep, the other-exits cell (Wake)"`. The
  `companions` row's home becomes `"More > Companions (the list bare companions prints; it
  runs the companion command's function, usercommands.go:110)"`: no button sends `companions`
  (J49).
- [ ] **Step 4:** Check, each command on its own (`grep -c` exits 1 on zero):

```bash
grep -c 'plan: "3b-1b"' internal/buttons/coverage.yaml   # expect 10
grep -c 'plan: "3b-1c"' internal/buttons/coverage.yaml   # expect 8
```

- [ ] **Step 5:** `go test ./internal/guards/ -run TouchCoverage -count=1`. Expected: PASS.
- [ ] **Step 6:** Commit `coverage.yaml` and the guard: "touch: People's rows move to plan 3b-1c".

### Task 2: One posture rule

**Files:** `internal/usercommands/touch_stand.go`, `touch_wake_test.go`.

- [ ] **Step 1: failing test** (append to `touch_wake_test.go`):

```go
// One posture rule (spec 3b section 1.2, P10): postureRow lists the moves
// for each position in Recover's order, and the stand cell's move is its
// getting-up entry. A grapple offers none.
func TestPosture_RowByPosition(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	seedSleep(t)
	user, _ := getTestUserAndRoom(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	r := state.TransitionReason{Trigger: "test"}
	keys := func() []string {
		out := []string{}
		for _, p := range postureRow(c) {
			out = append(out, p.key)
		}
		return out
	}
	for _, tc := range []struct {
		name string
		set  func(t *testing.T)
		row  []string
		up   string // forwardPosture's key, "" for none
	}{
		{"standing", func(t *testing.T) { setCombatPositionParallel(c, position.Standing) }, []string{"rest"}, ""},
		{"sitting", func(t *testing.T) {
			c.Position = position.NewMachine()
			require.NoError(t, c.Position.TransitionToSitting(r))
		}, []string{"sleep", "stand"}, "stand"},
		{"prone", func(t *testing.T) { setCombatPositionParallel(c, position.Prone) }, []string{"stand"}, "stand"},
		{"supine", func(t *testing.T) {
			c.Position = position.NewMachine()
			require.NoError(t, c.Position.TransitionToSupine(position.SupineData{}, r))
		}, []string{"stand"}, "stand"},
		{"clinch", func(t *testing.T) { setCombatPositionParallel(c, position.Clinch) }, []string{}, ""},
		{"asleep", func(t *testing.T) {
			setCombatPositionParallel(c, position.Standing)
			fallAsleep(t, user)
		}, []string{"wake"}, "wake"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.set(t)
			require.Equal(t, tc.row, keys())
			p, ok := forwardPosture(c)
			require.Equal(t, tc.up != "", ok)
			require.Equal(t, tc.up, p.key)
		})
	}
}
```

  `setCombatPositionParallel(c, position.Clinch)` stands for however the existing tests put a
  character in a clinch: read `stand_grapple_test.go` and use its two lines.

- [ ] **Step 2:** `go test ./internal/usercommands/ -run TestPosture_ -count=1`. Expected: FAIL,
  `postureRow` undefined.
- [ ] **Step 3: implement** in `touch_stand.go`. Delete `standsUp` (its only caller is
  `forwardPosture`, J7) and replace `forwardPosture` with:

```go
// postureRest and postureSleep are Recover's moves for a player at ease
// (plan 3b-1b). They never come forward into the stand cell.
var (
	postureRest  = posture{key: `rest`, label: `Rest`, aria: `Sit down and rest`, line: `rest`}
	postureSleep = posture{key: `sleep`, label: `Sleep`, aria: `Lie down and sleep`, line: `sleep`}
)

// postureRow is the one posture rule (spec 3b section 1.2, P10): the moves
// c's position offers now, in More > Recover's order. Asleep, Wake (the
// dispatcher wakes a sleeper on any command but sit and rest, so `wake` is
// the line the game tells a sleeper to type); sitting, Sleep then Stand (a
// free stand, actions.StandFromSitting); prone or supine alone, Stand;
// standing, Rest. A grapple offers none: stand refuses it and no command
// ends a hold a player is in (V33).
func postureRow(c *characters.Character) []posture {
	switch {
	case c == nil:
		return nil
	case c.HasConditionFlag(conditions.Sleeping):
		return []posture{postureWake}
	case c.IsSitting():
		return []posture{postureSleep, postureStand}
	case c.IsProne() || c.IsSupine():
		return []posture{postureStand}
	case c.IsStanding():
		return []posture{postureRest}
	}
	return nil
}

// forwardPosture is postureRow's getting-up entry, Wake or Stand, which the
// stand cell shows; ok false when the position offers none. In a fight the
// Flee cell's Stand is fleeProvider's (plan 3c O15), not this.
func forwardPosture(c *characters.Character) (posture, bool) {
	for _, p := range postureRow(c) {
		if p == postureWake || p == postureStand {
			return p, true
		}
	}
	return posture{}, false
}
```

  Change the file's header comment "Its fixed home is More > Recover, which plan 3b-1 builds
  (P24)" to "Its fixed home is More > Recover's posture row (plan 3b-1b, `postureRow`)".

- [ ] **Step 4:** `go test ./internal/usercommands/ -run 'TestPosture_|TestWake_|TestStand_' -count=1`.
  Expected: PASS (`TestWake_TableOfPostures` proves the stand cell unchanged).
- [ ] **Step 5:** Commit: "touch: one posture rule, postureRow (spec 3b 1.2)".

### Task 3: Recover's posture row

**Files:** `internal/usercommands/touch_more.go`, create `touch_recover.go`,
`touch_recover_test.go`; modify `touch_more_test.go`, `touch_items_test.go`.

- [ ] **Step 1: failing tests** (`touch_recover_test.go`):

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/stretchr/testify/require"
)

// recoverKeys is More > Recover's keys (and below it, path) on the upright
// deck in the state user is in.
func recoverKeys(t *testing.T, ctx *buttons.Context, path ...string) []string {
	t.Helper()
	keys := []string{}
	for _, it := range moreLevel(t, ctx, append([]string{buttons.GroupRecover}, path...)...) {
		keys = append(keys, it.Key)
	}
	return keys
}

// Spec 3b section 2: Recover's posture row by position, from postureRow;
// every item speaks.
func TestRecover_PostureRowByPosition(t *testing.T) {
	user, room := edqScene(t)
	seedSleep(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	forgetDeck(t, user)

	setCombatPositionParallel(c, position.Standing)
	require.Equal(t, []string{"rest"}, recoverKeys(t, interactCtx(user, room)))
	c.Position = position.NewMachine()
	require.NoError(t, c.Position.TransitionToSitting(state.TransitionReason{Trigger: "test"}))
	require.Equal(t, []string{"sleep", "stand"}, recoverKeys(t, interactCtx(user, room)))
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupRecover) {
		require.NotEmpty(t, it.Aria, it.Key)
		require.Equal(t, it.Key, it.Line, "a posture runs its own word")
	}
	setCombatPositionParallel(c, position.Prone)
	require.Equal(t, []string{"stand"}, recoverKeys(t, interactCtx(user, room)))
	setCombatPositionParallel(c, position.Standing)
	fallAsleep(t, user)
	require.Equal(t, []string{"wake"}, recoverKeys(t, interactCtx(user, room)), "nothing carried: Wake alone")
}

// A posture button is bound to the position it was built for (B31): Stand
// built while sitting is refused once the player stood, and Stand built
// prone is refused once a fight starts (postureOffered, R16). Sitting to
// standing keeps the deck's state (J43), so the level is still current and
// Press runs Holds itself (J41); the fight case calls Holds directly, as a
// state change would rebuild the path first.
func TestRecover_StalePostureIsRefused(t *testing.T) {
	user, room := edqScene(t)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	forgetDeck(t, user)
	c.Position = position.NewMachine()
	require.NoError(t, c.Position.TransitionToSitting(state.TransitionReason{Trigger: "test"}))
	ctx := interactCtx(user, room)
	recover := openPathOn(t, ctx, buttons.RoleMore, "Recover")
	stand := buttonByAria(t, recover, "Stand up")
	runLine(t, user, "stand")
	require.Equal(t, buttons.StateFree, ctx.Fresh().State, "premise: the level is still current")
	require.False(t, buttons.Press(ctx.Fresh(), stand.Id, false).OK, "standing now: the old Stand is stale")

	setCombatPositionParallel(c, position.Prone)
	var prone buttons.Item
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupRecover) {
		if it.Key == "stand" {
			prone = it
		}
	}
	require.NotNil(t, prone.Holds, "premise: prone, Recover offers Stand")
	fightKit(t, user)
	setCombatPositionParallel(c, position.Prone)
	require.False(t, prone.Holds(interactCtx(user, room)), "in a fight the Flee cell has Stand")
}
```

- [ ] **Step 2:** In `touch_items_test.go`, generalise `openPath` so More can use it, keeping one
  copy:

```go
// openPath opens Interact, then each level item whose label is a step.
func openPath(t *testing.T, ctx *buttons.Context, steps ...string) buttons.Level {
	t.Helper()
	return openPathOn(t, ctx, buttons.RoleInteract, steps...)
}

// openPathOn opens role, then each level item whose label is a step.
func openPathOn(t *testing.T, ctx *buttons.Context, role string, steps ...string) buttons.Level {
	t.Helper()
	lv := buttons.Open(ctx.Fresh(), buttons.RoleId(ctx.User.UserId, role), 1, false).Level
	// the body of today's openPath, unchanged from here
```

- [ ] **Step 3:** `go test ./internal/usercommands/ -run TestRecover_ -count=1`. Expected: FAIL,
  `postureItem` undefined (or, once it builds, no `recover` group).
- [ ] **Step 4: implement.** `entryItem` gains no asleep check: the asleep rule is the
  layout's (`moreGroupShown`, J2), and asleep `postureRow` already offers Wake alone. In
  `moreTop`, before the Stealth row:

```go
	{key: buttons.GroupRecover, label: `Recover`, group: []moreEntry{
		{key: postureRest.key, verbs: []string{`rest`}, item: postureItem(postureRest)},
		{key: postureSleep.key, verbs: []string{`sleep`}, item: postureItem(postureSleep)},
		{key: postureStand.key, verbs: []string{`stand`}, item: postureItem(postureStand)},
		{key: postureWake.key, verbs: []string{`wake`}, item: postureItem(postureWake)},
	}},
```

  Update the file's header comment: "Plan 3b-1a builds Stealth, Hint and Help; 3b-1b Recover and
  Companions; 3b-1c People; 3b-2 Character."

  Create `touch_recover.go`:

```go
package usercommands

import (
	"slices"

	"github.com/GoMudEngine/GoMud/internal/buttons"
)

// More > Recover (spec 3b section 2, plan 3b-1b): the posture row for the
// player's position (postureRow, the one posture rule the stand cell reads
// too), then Eat or drink and Quaff. Dropped buffs to renew come with slice
// 3g. Asleep, the layout shows Recover (moreGroupShown) and its entries
// show what they find; More adds no asleep rule of its own (spec 2).

// postureOffered is the one rule a posture button shows by and is pressed
// by: out of a fight, postureRow offers p. In a fight Stand is the Flee
// cell's (plan 3c O15), and a command has one fixed home on the deck at a
// time (R16); Rest, Sleep and Wake are not allowed in a fight anyway
// (fightAllows).
func postureOffered(ctx *buttons.Context, p posture) bool {
	return ctx.State != buttons.StateCombat && slices.Contains(postureRow(ctx.User.Character), p)
}

// postureItem is Recover's button for p while postureOffered holds; its
// press check is holdsPosture.
func postureItem(p posture) func(s *interactScan) (buttons.Item, bool) {
	return func(s *interactScan) (buttons.Item, bool) {
		if !postureOffered(s.ctx, p) {
			return buttons.Item{}, false
		}
		return buttons.Item{Key: p.key, Label: p.label, Aria: p.aria, Line: p.line, Holds: holdsPosture(p)}, true
	}
}

// holdsPosture is a posture button's press check (B31): postureOffered
// still holds, so a Stand built while sitting never runs once the player
// stood, and one built before a fight never runs in it.
func holdsPosture(p posture) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool { return postureOffered(ctx, p) }
}
```

  `s.ctx` is the scan's `*buttons.Context` and `s.combat` is `s.ctx.State == StateCombat`
  (J6), so `postureOffered(s.ctx, p)` reads the same fight test the scan does.

- [ ] **Step 5: the pins Recover moves** (J37). A standing test user now has Recover (Rest) on
  More's level. Update `touch_more_test.go:50, 52, 62` to start with `buttons.GroupRecover`, and
  `:138`'s premise count to the lines the run names (Rest now builds one). The fight test at
  `:95-96` keeps its lists unless the run says `hoodFixture`'s user carries food or a potion;
  if so, add `buttons.GroupRecover` there and say why in the commit. List each updated test in
  the commit message.
- [ ] **Step 6:** `go test ./internal/usercommands/ -run 'TestRecover_|TestMore_|TestPosture_' -count=1`.
  Expected: PASS.
- [ ] **Step 7:** Commit: "touch: More > Recover's posture row (plan 3b-1b)".

### Task 4: The food and potion finders and what each command takes, shared

**Files:** `internal/actions/food.go`, `internal/actions/drink.go`,
`internal/actions/healing_potion.go`, `internal/actions/healing_potion_test.go`,
`internal/usercommands/eat_drink_quaff_test.go`.

- [ ] **Step 1: failing tests** (append to `eat_drink_quaff_test.go`; add
  `"github.com/GoMudEngine/GoMud/internal/actions"` to its imports):

```go
// FindFood is eat's own lookup (#375 phase 7): an edible copy in the pack
// before one in the bandolier, a pile ref read first.
func TestFindFood_PackThenBandolier(t *testing.T) {
	user, _ := edqScene(t)
	inBag, inPack := items.New(edqHerbalId), items.New(edqHerbalId)
	user.Character.PotionItems = []items.Item{inBag}
	user.Character.Items = []items.Item{inPack}
	_, ref := pileOf(user, inPack)
	it, fromBandolier, ok := actions.FindFood(user.Character, ref)
	require.True(t, ok)
	require.False(t, fromBandolier, "the pack first")
	require.Equal(t, inPack.UUID, it.UUID)
	user.Character.Items = nil
	it, fromBandolier, ok = actions.FindFood(user.Character, ref)
	require.True(t, ok)
	require.True(t, fromBandolier)
	require.Equal(t, inBag.UUID, it.UUID)
}

// FindPotion is quaff's own lookup: the bandolier before the pack.
func TestFindPotion_BandolierThenPack(t *testing.T) {
	user, _ := edqScene(t)
	inBag, inPack := items.New(edqTonicId), items.New(edqTonicId)
	user.Character.PotionItems = []items.Item{inBag}
	user.Character.Items = []items.Item{inPack}
	_, ref := pileOf(user, inPack)
	it, fromBandolier, ok := actions.FindPotion(user.Character, ref)
	require.True(t, ok)
	require.True(t, fromBandolier, "the bandolier first")
	require.Equal(t, inBag.UUID, it.UUID)
	user.Character.PotionItems = nil
	_, fromBandolier, ok = actions.FindPotion(user.Character, ref)
	require.True(t, ok)
	require.False(t, fromBandolier)
}
```

  `pileOf` is `touch_items_test.go:57`. Two copies made by `items.New` of one id at the same
  round stack together (`CraftedRound` is part of a food's identity, J18): if the run shows they
  do not, set each copy's `CraftedRound` to one value and say so in the commit.

- [ ] **Step 2:** `go test ./internal/usercommands/ -run 'TestFindFood_|TestFindPotion_' -count=1`.
  Expected: FAIL, `actions.FindFood` undefined.
- [ ] **Step 3: implement.** In `food.go` rename `findFood` to `FindFood` (its one caller,
  `ConsumeFood` line 52) and start its comment "FindFood resolves name for the food body ...",
  adding: "The touch deck's Eat or drink press check reads it too (plan 3b-1b)." In
  `drink.go`, after `Quaff`'s grapple check, replace the search block (lines 223-238) with
  `matchItem, fromBandolier, found := FindPotion(char, rest)` and add:

```go
// FindPotion resolves name for quaff: the bandolier first (oldest first),
// then the backpack, drinkable first with an unfiltered fallback so the
// "can't quaff that" refusal still fires when nothing drinkable matches.
// fromBandolier says which store to consume from. Quaff and the touch
// deck's Quaff press check (plan 3b-1b) both read it.
func FindPotion(char *characters.Character, name string) (matchItem items.Item, fromBandolier bool, found bool) {
	if it, ok := char.FindInPotions(name); ok {
		return it, true, true
	}
	if it, ok := char.FindInBackpackWhere(name, func(it items.Item) bool {
		return it.GetSpec().Subtype == items.Drinkable
	}); ok {
		return it, false, true
	}
	it, ok := char.FindInBackpack(name)
	return it, false, ok
}
```

  Check `drink.go` imports `characters`; add it if not.

  **What each command takes, stated once** (spec 3.2; the deck's lists read these, as
  Storage's reads `storageTakes`). In `food.go`, beside `FindFood`:

```go
// EatTakes reports whether eat and drink take it once FindFood found it:
// an edible item not gone bad (ConsumeFood refuses anything else). The
// touch deck's Eat or drink list reads it (plan 3b-1b).
func EatTakes(it items.Item, now uint64) bool {
	return it.GetSpec().Subtype == items.Edible && !it.IsSpoiledFood(now)
}
```

  In `drink.go`, beside `FindPotion`:

```go
// QuaffTakes reports whether quaff takes it once FindPotion found it: a
// drinkable item whose effect a worn ambient bandolier does not already
// sustain (Quaff refuses that one, #794). FirstHealingPotion and the touch
// deck's Quaff list read it (plan 3b-1b).
func QuaffTakes(char *characters.Character, it items.Item) bool {
	return it.GetSpec().Subtype == items.Drinkable && !char.BandolierSustainsAny(it.GetSpec().ConditionIds)
}
```

  In `healing_potion.go`, `FirstHealingPotion`'s test becomes
  `if IsHealingPotion(it) && QuaffTakes(char, it) {` and its comment names `QuaffTakes`. In
  `healing_potion_test.go`'s `TestFirstHealingPotion_SkipsWhatTheBandolierSustains`, after the
  fixture premise, add:

```go
	require.False(t, QuaffTakes(char, sustained), "quaff refuses what the bandolier sustains")
	require.True(t, QuaffTakes(char, spare))
```

  `ConsumeFood` and `Quaff` keep their own refusals (each names its reason); only the yes/no
  is shared.

- [ ] **Step 4:** `go test ./internal/actions/ ./internal/usercommands/ -run 'Quaff|Eat|Drink|Food|FindPotion|Bandolier|FirstHealingPotion' -count=1`.
  Expected: PASS (the existing eat, drink, quaff and potion-slot tests prove the commands
  unchanged).
- [ ] **Step 5:** `internal/actions/context.md:114`: "The lookup (`FindFood`, exported for the
  touch deck's press check) and what it takes (`EatTakes`)"; in the Quaff section name
  `FindPotion` as its lookup and `QuaffTakes` as what it takes, read by `FirstHealingPotion`
  too.
- [ ] **Step 6:** Commit: "actions: the eat and quaff lookups and what each takes, shared with the deck".

### Task 5: Eat or drink and Quaff

**Files:** `internal/usercommands/touch_targets.go`, `touch_items.go`, `touch_recover.go`,
`touch_more.go`, `touch_recover_test.go`.

- [ ] **Step 1: failing tests** (append to `touch_recover_test.go`; add `items` and `strings`
  imports):

```go
// Spec 3b section 2 and 1.1a: Eat or drink lists the food and drink eat
// takes, the pack before the bandolier, one button per stack with the
// panel's face; each line names its pile with the verb its type takes.
func TestRecover_EatOrDrinkListsWhatEatTakes(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	user.Character.Items = []items.Item{items.New(edqBreadId), items.New(edqBreadId), items.New(edqTeaId), items.New(edqTonicId)}
	user.Character.PotionItems = []items.Item{items.New(edqHerbalId)}
	ctx := interactCtx(user, room)
	require.Equal(t, []string{"rest", "eat", "quaff"}, recoverKeys(t, ctx))

	lf := moreLevel(t, ctx, buttons.GroupRecover, "eat")
	require.Len(t, lf, 3, "bread x2, tea, Herbal Tea; the tonic is quaff's")
	require.Equal(t, 2, lf[0].Item.Count)
	require.True(t, strings.HasPrefix(lf[0].Line, "eat @pile:"), lf[0].Line)
	require.True(t, strings.HasPrefix(lf[1].Line, "drink @pile:"), "tea is a drink: %s", lf[1].Line)
	require.Contains(t, lf[2].Aria, "in your bandolier")
	for _, it := range lf {
		require.NotNil(t, it.Holds, it.Key)
	}
}

// Quaff lists potions, the bandolier before the pack, and never a throwable.
func TestRecover_QuaffListsBandolierFirst(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	user.Character.Items = []items.Item{items.New(edqSteadyId), items.New(edqBreadId)}
	user.Character.PotionItems = []items.Item{items.New(edqTonicId), items.New(edqTeaBombId)}
	lf := moreLevel(t, interactCtx(user, room), buttons.GroupRecover, "quaff")
	require.Len(t, lf, 2, "the tonic and the Lake-tonic; not the Tea Bomb or the bread")
	require.Contains(t, lf[0].Aria, "in your bandolier")
	require.Contains(t, lf[1].Aria, "in your pack")
	for _, it := range lf {
		require.True(t, strings.HasPrefix(it.Line, "quaff @pile:"), it.Line)
	}
}

// recoverCarry gives user a fresh load: in the pack bread, tea, Herbal Tea,
// a tonic, the Lake-tonic and tea leaves; in the bandolier Herbal Tea, a
// tonic and a Tea Bomb. Herbal Tea (food) and the tonic (a potion) are in
// both places, one stack each (J50).
func recoverCarry(user *users.UserRecord) {
	c := user.Character
	c.Items = []items.Item{items.New(edqBreadId), items.New(edqTeaId), items.New(edqHerbalId),
		items.New(edqTonicId), items.New(edqSteadyId), items.New(edqTeaLeafId)}
	c.PotionItems = []items.Item{items.New(edqHerbalId), items.New(edqTonicId), items.New(edqTeaBombId)}
}

// tookOne runs line on a fresh recoverCarry and returns the stack key and
// the place of the one copy it took, "" when it took none; more than one
// fails the test.
func tookOne(t *testing.T, user *users.UserRecord, line string) (key, place string) {
	t.Helper()
	recoverCarry(user)
	c := user.Character
	spoiled := c.SpoiledNow()
	type where struct{ key, place string }
	before := map[uuid.UUID]where{}
	for _, it := range c.Items {
		before[it.UUID] = where{items.StackKey(it, spoiled(it)), placePack}
	}
	for _, it := range c.PotionItems {
		before[it.UUID] = where{items.StackKey(it, spoiled(it)), placeBandolier}
	}
	runLine(t, user, line)
	for _, it := range append(slices.Clone(c.Items), c.PotionItems...) {
		delete(before, it.UUID)
	}
	require.LessOrEqual(t, len(before), 1, "%s took one copy at most", line)
	for _, w := range before {
		return w.key, w.place
	}
	return "", ""
}

// One reach per verb (spec 3b section 3.2, 6), both ways, against a load
// with one stack in both places. Every listed button, run as typed, takes
// exactly one copy of its own stack from the place its aria names; and
// every carried stack the real command takes, asked for by its pile ref, is
// listed. A list that leaves something out, names the wrong place, or lists
// what the command refuses fails here.
func TestRecover_EachButtonTakesWhatItNames(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	for _, sub := range []string{"eat", "quaff"} {
		recoverCarry(user)
		listed := map[string]bool{}
		for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupRecover, sub) {
			listed[it.Key] = true
			key, place := tookOne(t, user, it.Line)
			require.Equal(t, it.Key, key, "%s took a copy of its own stack", it.Line)
			require.True(t, strings.HasSuffix(it.Aria, place), "%s took from %s, as %q names", it.Line, place, it.Aria)
		}
		recoverCarry(user)
		c := user.Character
		for _, st := range items.Stacks(append(slices.Clone(c.Items), c.PotionItems...), c.SpoiledNow()) {
			verb := sub
			if sub == "eat" && st.Item.GetSpec().Type == items.Drink {
				verb = "drink"
			}
			if key, _ := tookOne(t, user, verb+" "+items.PileRef(st.Key())); key != "" {
				require.True(t, listed[st.Key()], "%s takes %s, so its list shows it", verb, st.Item.Name)
			}
		}
	}
}

// Asleep, More adds no rule of its own (spec 2: the layout decides): Recover
// holds Wake and, with food and a potion carried, Eat or drink and Quaff; a
// tap wakes the player and eats, as typing does (J9). The owner's answer A
// to the plan's Question 2 (2026-12-12).
func TestRecover_AsleepHoldsWakeAndWhatYouCarry(t *testing.T) {
	user, room := edqScene(t)
	seedSleep(t)
	forgetDeck(t, user)
	user.Character.Items = []items.Item{items.New(edqBreadId)}
	user.Character.PotionItems = []items.Item{items.New(edqTonicId)}
	fallAsleep(t, user)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateAsleep, ctx.State, "premise: asleep")
	require.Equal(t, []string{"wake", "eat", "quaff"}, recoverKeys(t, ctx))
}

// In a fight Recover has no posture row: Stand is the Flee cell's (O15,
// R16), and Rest, Sleep and Wake are not allowed. fightKit carries a
// healing potion (J53), so Recover stays on the level and the test reads
// its keys, not its absence.
func TestRecover_InAFightOnlyQuaff(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	fightKit(t, user)
	t.Cleanup(func() { setCombatPositionParallel(user.Character, position.Standing) })
	setCombatPositionParallel(user.Character, position.Prone)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateCombat, ctx.State, "premise: a real fight")
	require.Equal(t, []string{"quaff"}, recoverKeys(t, ctx), "no Stand: the Flee cell's")
}

// B31: a pile's button is refused once no copy is left, while its level
// still builds (a second food stays), so Holds refuses it and not a
// vanished path (J41); spoiled food is never listed.
func TestRecover_StaleAndSpoiled(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	user.Character.Items = []items.Item{items.New(edqBreadId), items.New(edqTeaId)}
	ctx := interactCtx(user, room)
	eat := openPathOn(t, ctx, buttons.RoleMore, "Recover", "Eat or drink")
	b := buttonByAria(t, eat, "Eat test bread")
	user.Character.Items = []items.Item{items.New(edqTeaId)}
	require.Contains(t, recoverKeys(t, interactCtx(user, room)), "eat", "premise: Eat or drink still builds")
	require.False(t, buttons.Press(ctx.Fresh(), b.Id, false).OK, "the bread is gone")

	user.Character.Items = []items.Item{spoiledFoodForTest(t)}
	require.NotContains(t, recoverKeys(t, interactCtx(user, room)), "eat", "spoiled food only: no Eat or drink")
}
```

  Imports for these: `slices`, `strings`, `items`, `users`, and
  `github.com/GoMudEngine/GoMud/internal/uuid` (the type of `items.Item.UUID`, `items.go:16,
  44`). `recoverKeys` between the press setup and the press opens no level (`moreLevel` calls
  `moreProvider{}.Level`, `touch_more_test.go:25-32`), so the held level is still current and
  Press runs the bread's `Holds` (J41). `spoiledFoodForTest` stands for the
  spoiled food `eat_spoiled_test.go` builds: read it and use its fixture by its real name.
  `"Eat test bread"` is the aria `pileItem` makes for the action "Eat test bread"; if
  `targetLabel` capitalises the name, match what the run prints.

- [ ] **Step 2:** `go test ./internal/usercommands/ -run TestRecover_ -count=1`. Expected: FAIL,
  no `eat` entry.
- [ ] **Step 3: the target kinds** (`touch_targets.go`). After `tkStored`:

```go
	tkFood                                 // what eat and drink take (actions.FindFood, actions.EatTakes): the backpack, then the bandolier, each with its place (plan 3b-1b)
	tkPotion                               // what quaff takes (actions.FindPotion, actions.QuaffTakes): the bandolier, then the backpack, each with its place (plan 3b-1b)
```

  After `placeStorage`: ``placeBandolier = `in your bandolier` ``. After `holdsStored`:

```go
	holdsFood                          // eatsPile(key) on its pile: eat still finds an edible copy not gone bad (carriedPile.holds)
	holdsPotion                        // quaffsPile(key) on its pile: quaff still finds a drinkable copy (carriedPile.holds)
```

  After `ruleStorable` and `ruleStored`:

```go
// ruleFood and rulePotion are Recover's Eat or drink and Quaff (plan 3b-1b).
var (
	ruleFood   = &targetRule{name: `food`, kind: tkFood}
	rulePotion = &targetRule{name: `potion`, kind: tkPotion}
)
```

  In `eachCandidate`, after `case tkStored:`:

```go
	case tkFood, tkPotion:
		// What eat and drink, or quaff, take (recoverTakes: actions.EatTakes,
		// actions.QuaffTakes), in the order each command's lookup reads the
		// places (actions.FindFood: the pack, then the bandolier;
		// actions.FindPotion: the bandolier, then the pack), each with its
		// place. A stack in both places is one pile named by the place read
		// first (pilesOf, the first copy's place), which is where the line
		// takes from. An item with no spec is skipped, as tkCarried skips
		// one. The finders cannot share this pool list (they interleave the
		// places per filter), so TestRecover_EachButtonTakesWhatItNames runs
		// the real commands both ways: a drift in order or filter fails it.
		c := s.user.Character
		pools := []struct {
			its   []items.Item
			place string
		}{{c.Items, placePack}, {c.PotionItems, placeBandolier}}
		check := holdsFood
		if k.kind == tkPotion {
			pools[0], pools[1] = pools[1], pools[0]
			check = holdsPotion
		}
		now := util.GetRoundCount()
		for _, pool := range pools {
			for i := range pool.its {
				it := &pool.its[i]
				if !it.IsValid() || !recoverTakes(c, *it, k.kind, now) {
					continue
				}
				if !yield(candidate{ref: it.ShorthandId(), item: it, place: pool.place, check: check}) {
					return
				}
			}
		}
```

  and beside the press checks:

```go
// recoverTakes reports whether the command behind kind takes it, by the
// command's own rule: eat and drink actions.EatTakes, quaff
// actions.QuaffTakes.
func recoverTakes(c *characters.Character, it items.Item, kind targetKind, now uint64) bool {
	if kind == tkPotion {
		return actions.QuaffTakes(c, it)
	}
	return actions.EatTakes(it, now)
}

// eatsPile is an Eat or drink button's press check (B31): eat still finds
// a copy of the pile with stack key key and takes it, as the line will
// (actions.FindFood reads the pile ref in the pack, then the bandolier).
func eatsPile(key string) func(*buttons.Context) bool {
	ref := items.PileRef(key)
	return func(ctx *buttons.Context) bool {
		c := ctx.User.Character
		it, _, ok := actions.FindFood(c, ref)
		return ok && recoverTakes(c, it, tkFood, util.GetRoundCount())
	}
}

// quaffsPile is a Quaff button's press check (B31): quaff still finds a
// copy of the pile with stack key key and takes it, as the line will
// (actions.FindPotion reads the pile ref in the bandolier, then the pack).
func quaffsPile(key string) func(*buttons.Context) bool {
	ref := items.PileRef(key)
	return func(ctx *buttons.Context) bool {
		c := ctx.User.Character
		it, _, ok := actions.FindPotion(c, ref)
		return ok && recoverTakes(c, it, tkPotion, 0)
	}
}
```

  `touch_targets.go` already imports `actions`, `characters` and `items` (lines 42, 44, 49);
  add `"github.com/GoMudEngine/GoMud/internal/util"`. Teach the
  `candidate.holds` comment that `holdsFood` and `holdsPotion`, like `holdsStorable`, bind a pile.

- [ ] **Step 4:** In `touch_items.go`, `carriedPile.holds` gains:

```go
	case holdsFood:
		return eatsPile(p.key)
	case holdsPotion:
		return quaffsPile(p.key)
```

  and its comment names them.

- [ ] **Step 5: the entries** (`touch_recover.go`):

```go
// eatItem opens Eat or drink while something eat takes is carried.
func eatItem(s *interactScan) (buttons.Item, bool) {
	if s.countOf(ruleFood.key()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Eat or drink`, Aria: `Eat or drink something you carry`, Opens: true, Sub: `eat`}, true
}

// eatLevel lists the food and drink, one button per stack (pilesOf); each
// line says eat or drink by the item's type, as the game's own line does
// (actions.ConsumeFood), and names its pile. The level stays open, so a
// second tap eats another.
func eatLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	if len(rest) != 0 {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{Stay: true}
	for _, p := range pilesOf(s, ruleFood) {
		verb, action := `eat`, `Eat `
		if p.st.Item.GetSpec().Type == items.Drink {
			verb, action = `drink`, `Drink `
		}
		it := s.pileItem(p, func(label string) string { return action + label })
		it.Line = verb + ` ` + p.ref()
		lf.Items = append(lf.Items, it)
	}
	return lf, len(lf.Items) > 0
}

// quaffItem opens Quaff while a potion is carried.
func quaffItem(s *interactScan) (buttons.Item, bool) {
	if s.countOf(rulePotion.key()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Quaff`, Aria: `Quaff a potion`, Opens: true, Sub: `quaff`}, true
}

// quaffLevel lists the potions, the bandolier's first, one button per
// stack, each line naming its pile. The level stays open.
func quaffLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	if len(rest) != 0 {
		return buttons.LevelFace{}, false
	}
	lf := buttons.LevelFace{Stay: true}
	for _, p := range pilesOf(s, rulePotion) {
		it := s.pileItem(p, func(label string) string { return `Quaff ` + label })
		it.Line = `quaff ` + p.ref()
		lf.Items = append(lf.Items, it)
	}
	return lf, len(lf.Items) > 0
}
```

  Add `"github.com/GoMudEngine/GoMud/internal/items"` to its imports. In `moreTop`'s Recover
  group, after the Wake entry:

```go
		{key: `eat`, verbs: []string{`eat`, `drink`}, item: eatItem, level: eatLevel},
		{key: `quaff`, verbs: []string{`quaff`}, item: quaffItem, level: quaffLevel},
```

- [ ] **Step 6:** `go test ./internal/usercommands/ -run 'TestRecover_|TestMore_|TestInteract_Storage|TestInteract_Sell' -count=1`.
  Expected: PASS.
- [ ] **Step 7:** Commit: "touch: More > Recover's Eat or drink and Quaff lists (plan 3b-1b)".

### Task 6: `dismiss` asks first, and removes the record it named

Owner rulings 2026-12-12 (Questions 1 and 3, answered): "dismiss also destroys any gear on
that companion, so we need to be cautious. B", then "Both ask"; and "yes, this fix is needed".
The `dismiss` command itself asks, one path for typing and the deck.

**Files:** `internal/usercommands/dismiss.go`, `internal/usercommands/companion.go`
(`companionKey`, `companionAt`), `internal/usercommands/usercommands.go` (`dismiss`'s fight
flag), `internal/characters/companions.go`; create `internal/usercommands/dismiss_confirm_test.go`;
modify `dismiss_bonded_test.go`, `dismiss_charm_presence_test.go`, `dismiss_vitals_test.go`.

- [ ] **Step 1: failing tests** (`dismiss_confirm_test.go`):

```go
package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// answerPrompt types line at the open question as world.go does
// (RoutePromptInput, then the prompt's own command runs again).
func answerPrompt(t *testing.T, user *users.UserRecord, line string) {
	t.Helper()
	require.NotNil(t, user.GetPrompt(), "premise: a question is open")
	next, had := user.RoutePromptInput(line, true)
	require.True(t, had)
	if next != `` {
		runLine(t, user, next)
	}
}

// dismissYes types dismiss name and answers Yes.
func dismissYes(t *testing.T, user *users.UserRecord, name string) {
	t.Helper()
	runLine(t, user, "dismiss "+name)
	answerPrompt(t, user, "1")
}

// spiritWolves gives user two summoned Spirit Wolves with no live creature:
// instance id 0 both (J27), told apart by template.
func spiritWolves(t *testing.T, user *users.UserRecord) {
	t.Helper()
	was := user.Character.Companions
	t.Cleanup(func() { user.Character.Companions = was; user.ClearPrompt() })
	user.Character.Companions = []characters.CompanionInfo{
		{MobId: 9901, Name: "Spirit Wolf", SourceType: characters.CompanionSummoned},
		{MobId: 9902, Name: "Spirit Wolf", SourceType: characters.CompanionSummoned},
	}
}

// Owner 2026-12-12 ("Both ask"): dismiss asks first and does nothing until
// Yes; the question says the gear is lost (no live creature: the record
// and the gear saved on it go, companions.go Items/Equipment).
func TestDismiss_AsksFirstAndWaitsForYes(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	spiritWolves(t, user)
	out := strings.Join(runLine(t, user, "dismiss Spirit Wolf"), "\n")
	require.Contains(t, out, "Dismiss Spirit Wolf? Anything it carries or wears is lost.")
	require.Len(t, user.Character.Companions, 2, "nothing happens before the answer")
	answerPrompt(t, user, "1")
	require.Len(t, user.Character.Companions, 1)
	require.Nil(t, user.GetPrompt(), "the question is closed")
}

// No and Enter cancel, and say so.
func TestDismiss_NoAndEnterCancel(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	spiritWolves(t, user)
	for _, line := range []string{"2", ""} {
		runLine(t, user, "dismiss Spirit Wolf")
		answerPrompt(t, user, line)
		require.Len(t, user.Character.Companions, 2, "%q cancels", line)
		require.Nil(t, user.GetPrompt())
	}
}

// dismiss removes the record its name found. Two companions with no live
// instance share instance id 0 (a fallen bonded companion keeps its record
// so, hooks.bondedCompanionFell); dismiss 2.<name> took the first one.
func TestDismiss_TheSecondOfTwinsWithNoInstance(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	spiritWolves(t, user)
	dismissYes(t, user, "2.Spirit Wolf")
	require.Len(t, user.Character.Companions, 1)
	require.Equal(t, 9901, user.Character.Companions[0].MobId, "the second was dismissed")
}

// A stale confirm: the companion asked about left before Yes (another
// client, a death). "Spirit Wolf" now finds the other wolf, so Yes is
// refused and nothing more is dismissed.
func TestDismiss_AStaleConfirmIsRefused(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, _ := getTestUserAndRoom(t)
	spiritWolves(t, user)
	runLine(t, user, "dismiss Spirit Wolf")
	user.Character.Companions = user.Character.Companions[1:]
	require.NotNil(t, user.Character.GetCompanion("Spirit Wolf"), "premise: the name finds the other wolf")
	answerPrompt(t, user, "1")
	require.Len(t, user.Character.Companions, 1, "the other wolf stays")
	require.Nil(t, user.GetPrompt())
}

// dismissDirectYes runs Dismiss as the fixtures that seed their own room
// call it, answers Yes, and runs it again as the answer does.
func dismissDirectYes(t *testing.T, u *users.UserRecord, room *rooms.Room, name string) (bool, error) {
	t.Helper()
	_, err := Dismiss(name, u, room, 0)
	require.NoError(t, err)
	_, had := u.RoutePromptInput("1", true)
	require.True(t, had, "premise: dismiss asked")
	return Dismiss(name, u, room, 0)
}

// A charmed creature walks off with its gear and, when here, attacks: the
// question says so and says nothing is lost; away, it says only the gear.
func TestDismiss_TheQuestionSaysWhatHappensToTheGear(t *testing.T) {
	for _, tc := range []struct {
		mobRoom int
		want    string
	}{
		{999911, "Dismiss Bandit Scout? It keeps what it carries and wears, and it will attack you."},
		{999912, "Dismiss Bandit Scout? It keeps what it carries and wears."},
	} {
		u, _, room, cleanup := seedCharmDismisser(t, 999911, tc.mobRoom)
		_, err := Dismiss("Bandit Scout", u, room, 0)
		require.NoError(t, err)
		out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
		require.Contains(t, out, tc.want)
		u.ClearPrompt()
		cleanup()
	}
}

// The deck: a Dismiss press opens the question, and the deck shows its
// answers as choice buttons (plan 3f), 1 for Yes and 2 for No; pressing 1
// answers it.
func TestDismiss_TheDeckShowsTheQuestionAsChoices(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	spiritWolves(t, user)
	runLine(t, user, "dismiss Spirit Wolf")
	top := buttons.BuildTop(interactCtx(user, room))
	require.Equal(t, buttons.StatePrompt, top.State)
	arias := []string{}
	for _, b := range top.Top {
		arias = append(arias, b.Aria)
	}
	require.Contains(t, arias, "1. Yes")
	require.Contains(t, arias, "2. No")
	answerPrompt(t, user, "1")
	require.Len(t, user.Character.Companions, 1)
}
```

  `seedCharmDismisser(t, ownerRoomId, mobRoomId)` is `dismiss_charm_presence_test.go:17`; the
  same room id twice puts the creature beside its owner. Its room is not a loaded room, so its
  tests call `Dismiss` directly, as the existing dismiss tests do. Before writing `answerPrompt`, grep the package's tests for a helper that already
  routes a prompt answer (`confirm_menu_test.go:52`, `builder_menu_test.go:51` do it inline)
  and use it if one exists.

- [ ] **Step 2:** `go test ./internal/usercommands/ -run TestDismiss_ -count=1`. Expected: FAIL
  (dismiss acts at once; no question).
- [ ] **Step 3: the record identity, shared** (`companion.go`, after `Companion`). The deck's
  Companions level (Task 7) reads these too:

```go
// companionKey is c.Companions[i]'s identity: a dismiss question's and the
// deck's (its level path and press checks, plan 3b-1b). Records carry no
// id (J51) and twins can match in every field (two fallen bonded
// companions of one template, J27), so the key is the index with a digest
// of the whole list: each record's name, template, kind and live instance.
// Any companion leaving, arriving or moving changes every key. Auto-assist
// is left out, so toggling it changes none.
func companionKey(c *characters.Character, i int) string {
	h := fnv.New32a()
	for _, ci := range c.Companions {
		fmt.Fprintf(h, "%s\x00%d\x00%s\x00%d\x00", ci.Name, ci.MobId, ci.SourceType, ci.InstanceId)
	}
	return strconv.Itoa(i) + `.` + strconv.FormatUint(uint64(h.Sum32()), 16)
}

// companionAt is the index of the companion whose companionKey is key; ok
// false once the list changed.
func companionAt(c *characters.Character, key string) (int, bool) {
	for i := range c.Companions {
		if companionKey(c, i) == key {
			return i, true
		}
	}
	return 0, false
}

// companionIndex is the index of the record comp points at (one
// GetCompanion returned), -1 when it is not one of c's.
func companionIndex(c *characters.Character, comp *characters.CompanionInfo) int {
	for i := range c.Companions {
		if &c.Companions[i] == comp {
			return i
		}
	}
	return -1
}
```

  Add `hash/fnv` and `strconv` to `companion.go`'s imports as needed. The digest is new code:
  the one existing digest, `items.stackDigest` (`internal/items/stack_identity.go:150`), is
  unexported and hashes an item identity.

- [ ] **Step 4: the record fix.** In `internal/characters/companions.go`, after
  `RemoveCompanion`:

```go
// RemoveCompanionRecord removes the record comp points at (one
// GetCompanion returned) and returns a copy of it, nil when comp is not one
// of c's. Dismiss removes by it: RemoveCompanion takes the first record
// with an instance id, and every companion with no live instance shares id
// 0 (a fallen bonded one, hooks.bondedCompanionFell).
func (c *Character) RemoveCompanionRecord(comp *CompanionInfo) *CompanionInfo {
	for i := range c.Companions {
		if &c.Companions[i] == comp {
			removed := c.Companions[i]
			c.Companions = append(c.Companions[:i], c.Companions[i+1:]...)
			return &removed
		}
	}
	return nil
}
```

  In `dismiss.go`, both `user.Character.RemoveCompanion(instanceId)` calls (lines 97 and 116)
  become `user.Character.RemoveCompanionRecord(comp)`. Nothing between `GetCompanion` and those
  lines writes `Companions` (J47: `mobs.GetInstance`, the mob's own charm, and `TrackCharmed`,
  which writes `CharmedMobs` only), so `comp` still points at the record it found. Then add,
  after `publishReleasedReservation`:

```go
// dismissRefused reports whether dismiss refuses comp: a bonded companion
// while the aicompanion module drives it (companionai.DrivesBonded).
// Dismiss and the touch deck's Dismiss button both read it.
func dismissRefused(comp *characters.CompanionInfo) bool {
	return comp.SourceType == characters.CompanionBonded && companionai.DrivesBonded(comp.MobId)
}
```

  and line 85 becomes `if dismissRefused(comp) {`.

- [ ] **Step 5: the question.** In `dismiss.go`, after the `dismissRefused` refusal and
  `mob := mobs.GetInstance(instanceId)`, and before anything is removed:

```go
	if !confirmDismiss(user, rest, comp, mob) {
		return true, nil
	}
```

  and add:

```go
// dismissQuestion is the yes/no question dismiss asks before it acts,
// saying truly what happens to the companion's gear. A companion with no
// live creature is only its record, and the gear saved on the record
// (CompanionInfo Items, Equipment) goes with it; a summoned, conjured,
// raised or bonded one is despawned, its instance destroyed with what it
// carries and wears (mobcommands.Despawn drops nothing); a charmed one,
// or any other kind, stays in the world with its gear and, beside its
// owner, turns on them (the same presence test the betrayal uses below).
func dismissQuestion(user *users.UserRecord, comp *characters.CompanionInfo, mob *mobs.Mob) string {
	ask := `Dismiss ` + comp.Name + `? `
	if mob == nil || comp.SourceType == characters.CompanionSummoned || comp.SourceType == characters.CompanionConjured ||
		comp.SourceType == characters.CompanionRaised || comp.SourceType == characters.CompanionBonded {
		return ask + `Anything it carries or wears is lost.`
	}
	if mob.Character.RoomId == user.Character.RoomId {
		return ask + `It keeps what it carries and wears, and it will attack you.`
	}
	return ask + `It keeps what it carries and wears.`
}

// confirmDismiss asks dismissQuestion before dismiss acts (owner
// 2026-12-12: "Both ask"), one path for typing and the deck, whose prompt
// state shows the answers as choice buttons (plan 3f). It is true once
// the player answered Yes about this same companion. It is false while the
// question is open, on No or Enter (cancelled, said), in a fight (no
// prompt opens; StartPrompt says why), and when the companion list
// changed before the answer (a stale confirm, said): the key stored at the
// ask is compared with the record the name finds now (companionKey).
func confirmDismiss(user *users.UserRecord, rest string, comp *characters.CompanionInfo, mob *mobs.Mob) bool {
	c := user.Character
	key := companionKey(c, companionIndex(c, comp))
	p, _ := user.StartPrompt(`dismiss`, rest)
	if p == nil {
		return false
	}
	p.NonModal = true
	if asked, ok := p.Recall(`companion`); !ok {
		p.Store(`companion`, key)
	} else if asked != key {
		user.ClearPrompt()
		user.SendText(messaging.CategoryRefusal, `Your companions changed before you answered. Nothing was dismissed.`)
		return false
	}
	q := p.AskConfirm(dismissQuestion(user, comp, mob), `Yes`, `No`)
	if !q.Done {
		user.SendText(messaging.CategoryScreen, menu.Render(*q.Menu, user.WrapWidth()))
		return false
	}
	user.ClearPrompt()
	if q.Response != `yes` {
		user.SendText(messaging.CategorySystem, fmt.Sprintf(`You keep <ansi fg="mobname">%s</ansi>.`, comp.Name))
		return false
	}
	return true
}
```

  This is the pattern `guildCreate` uses (`guild.go:157-171`: `StartPrompt`, `NonModal`,
  `AskConfirm`, render while not done, `ClearPrompt`, read `Response`). The refusals before the
  ask (no name, no companion, no such name, bonded and driven) also run on the answering run;
  each of them there calls `user.ClearFinishedPrompt()` first (`userrecord.promptroute.go:73-78`),
  so a refused answer leaves no prompt open: put one `defer user.ClearFinishedPrompt()` at the top
  of `Dismiss` rather than one per branch, and check it clears nothing while the question is
  still pending (it clears only a prompt whose questions are all answered). If the question's
  words change between the ask and the answer (the creature walked in or out), `AskMenu`
  asks the new question (`prompt.go:140-160`): the player answers what is true now. Add
  `menu` to the imports. Update the `Dismiss` doc comment: "It asks first (owner 2026-12-12);
  the question says what happens to the companion's gear."

- [ ] **Step 6: in a fight.** No prompt opens in a fight (`StartPrompt`,
  `users/userrecord.go:915-945`, plan 3c O1), so a dismiss that asks cannot run there. In the
  registry (`usercommands.go:118`) `dismiss` becomes `{Dismiss, false, false, false}`, so the
  dispatcher refuses it in a fight with the same line `StartPrompt` says
  (`usercommands.go:509-515`, `refusal.WhileFighting`), and the deck's `fightAllows` hides the
  Dismiss button in a fight (Task 7). Owner 2026-12-12, Question 4: "Not in a fight".

- [ ] **Step 7: the existing dismiss tests answer Yes.** The five direct calls
  (`dismiss_bonded_test.go:23`, `dismiss_charm_presence_test.go:71, 97`,
  `dismiss_vitals_test.go:73, 101`) become `dismissDirectYes(t, u, room, <name>)`, except a
  call that expects a refusal before any question (the bonded one driven by the module): keep
  that one a single `Dismiss` call and add `require.Nil(t, u.GetPrompt(), "a refusal asks
  nothing")`. Read each test once to sort them.

- [ ] **Step 8:** `go test ./internal/usercommands/ ./internal/characters/ ./internal/buttons/ -run 'Dismiss|Companion|ChoiceTop|Confirm' -count=1`.
  Expected: PASS.
- [ ] **Step 9:** Commit: "dismiss: asks first and names what happens to the gear; removes the record it named (owner 2026-12-12)".

### Task 7: Companions

**Files:** create `internal/usercommands/touch_companions.go`, `touch_companions_test.go`;
modify `touch_more.go`.

- [ ] **Step 1: failing tests for the level** (`touch_companions_test.go`):

```go
package usercommands

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// withCompanions gives user these companion records for the test.
func withCompanions(t *testing.T, user *users.UserRecord, cs ...characters.CompanionInfo) {
	t.Helper()
	was := user.Character.Companions
	t.Cleanup(func() { user.Character.Companions = was })
	user.Character.Companions = cs
}

// Spec 3b section 2 ("List all"): Companions shows with a companion, in any
// room, one button per companion; each opens Look, Assist by its state and
// Dismiss, every line naming the companion as GetCompanion finds it, and
// every button bound to that record (holdsCompanion, assistIs).
func TestCompanions_ListAllAndTheirActions(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user)
	require.NotContains(t, moreKeys(t, user, room), buttons.GroupCompanions, "no companion: no group")

	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	require.Equal(t, buttons.GroupCompanions, moreKeys(t, user, room)[0], "first on More's level")
	list := moreLevel(t, interactCtx(user, room), buttons.GroupCompanions)
	require.Len(t, list, 1)
	require.Equal(t, "Gravelfist", list[0].Label)
	acts := moreLevel(t, interactCtx(user, room), buttons.GroupCompanions, list[0].Sub)
	lines := []string{}
	for _, it := range acts {
		lines = append(lines, it.Line)
		require.NotEmpty(t, it.Aria)
		require.NotNil(t, it.Holds)
	}
	require.Equal(t, []string{"companion Gravelfist", "companion Gravelfist assist on", "dismiss Gravelfist"}, lines)
	require.Equal(t, "Assist: off", acts[1].Label)
}

// twinWolves are two records identical in every field but their place in
// the list: two fallen bonded companions of one template keep instance id
// 0 (J27), the case no record field tells apart.
func twinWolves() []characters.CompanionInfo {
	w := characters.CompanionInfo{MobId: 9901, Name: "Spirit Wolf", SourceType: characters.CompanionSummoned}
	return []characters.CompanionInfo{w, w}
}

// actionLines is the lines of the companion level under list item it.
func actionLines(t *testing.T, ctx *buttons.Context, it buttons.Item) []string {
	t.Helper()
	out := []string{}
	for _, a := range moreLevel(t, ctx, buttons.GroupCompanions, it.Sub) {
		out = append(out, a.Line)
	}
	return out
}

// Twins: two companions of one name are numbered as look numbers twins
// (D19), each path opens its own record's actions, and each line reaches
// its own (GetCompanion's N.name).
func TestCompanions_TwinsAreNumbered(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, twinWolves()...)
	ctx := interactCtx(user, room)
	list := moreLevel(t, ctx, buttons.GroupCompanions)
	require.Equal(t, []string{"Spirit Wolf #1", "Spirit Wolf #2"}, []string{list[0].Label, list[1].Label})
	require.NotEqual(t, list[0].Sub, list[1].Sub, "each record has its own path")
	require.Equal(t, "companion Spirit Wolf", actionLines(t, ctx, list[0])[0])
	require.Equal(t, "companion 2.Spirit Wolf", actionLines(t, ctx, list[1])[0])
	require.Same(t, &user.Character.Companions[1], user.Character.GetCompanion("2.Spirit Wolf"))
}

// B31 for twins identical but for position: once #1 leaves (typed, or from
// another client), every button and path built before is refused, though
// "Spirit Wolf" still finds a record equal to #1 in every field.
func TestCompanions_TwinsAStalePressIsRefused(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, twinWolves()...)
	ctx := interactCtx(user, room)
	list := moreLevel(t, ctx, buttons.GroupCompanions)
	one := openPathOn(t, ctx, buttons.RoleMore, "Companions", "Spirit Wolf #1")
	look := buttonByAria(t, one, "Look at Spirit Wolf")
	user.Character.Companions = user.Character.Companions[1:] // #1 leaves elsewhere
	require.Len(t, user.Character.Companions, 1, "premise: #1 is gone")
	require.NotNil(t, user.Character.GetCompanion("Spirit Wolf"), "premise: the name still finds a twin")
	require.False(t, buttons.Press(ctx.Fresh(), look.Id, false).OK, "#1's Look is stale")
	require.Empty(t, moreLevel(t, interactCtx(user, room), buttons.GroupCompanions, list[0].Sub), "#1's path is refused")
	require.Empty(t, moreLevel(t, interactCtx(user, room), buttons.GroupCompanions, list[1].Sub), "#2's old path too: the list changed")
}

// A double tap on Dismiss sends one companion away, never its twin: the
// first press asks (the deck goes to the question, J55); the second press
// on the old button is refused there; Yes dismisses #1 alone, and the old
// level does not come back (the rebuild finds the list changed, J42).
func TestCompanions_DismissTwiceInARowTakesOne(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, twinWolves()...)
	t.Cleanup(user.ClearPrompt)
	ctx := interactCtx(user, room)
	one := openPathOn(t, ctx, buttons.RoleMore, "Companions", "Spirit Wolf #1")
	dismiss := buttonByAria(t, one, "Dismiss Spirit Wolf")
	res := buttons.Press(ctx.Fresh(), dismiss.Id, false)
	require.True(t, res.OK)
	runLine(t, user, res.Line)
	require.Len(t, user.Character.Companions, 2, "asked, not yet dismissed")
	require.False(t, buttons.Press(ctx.Fresh(), dismiss.Id, false).OK, "the second tap is refused")
	answerPrompt(t, user, "1")
	require.Len(t, user.Character.Companions, 1, "one twin is left")
	buttons.NoteStay(user.UserId)
	refreshed, ok := buttons.RefreshStay(ctx.Fresh())
	require.True(t, !ok || refreshed.Reset, "the old level does not come back")
}

// B31: a companion's buttons are refused once it is gone, never run on
// another: after the Spirit Wolf is dismissed, "spirit wolf" would find
// the Spirit Wolfhound (GetCompanion's close match), so a binding by name
// would pass here. The deck's state stays free, so the level is still
// current and Press runs Holds (J41).
func TestCompanions_AStalePressIsRefused(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user,
		characters.CompanionInfo{MobId: 9901, Name: "Spirit Wolf", SourceType: characters.CompanionSummoned},
		characters.CompanionInfo{MobId: 9903, Name: "Spirit Wolfhound", SourceType: characters.CompanionSummoned})
	ctx := interactCtx(user, room)
	wolf := openPathOn(t, ctx, buttons.RoleMore, "Companions", "Spirit Wolf")
	look := buttonByAria(t, wolf, "Look at Spirit Wolf")
	user.Character.Companions = user.Character.Companions[1:] // the wolf leaves elsewhere
	require.Len(t, user.Character.Companions, 1, "premise: the wolf is gone")
	require.NotNil(t, user.Character.GetCompanion("Spirit Wolf"), "premise: the name now finds the Wolfhound")
	require.False(t, buttons.Press(ctx.Fresh(), look.Id, false).OK, "the wolf's Look is stale")
}

// Assist shows its state and a late tap is refused; Dismiss is left out
// while the AI module drives a bonded companion, as dismiss refuses.
func TestCompanions_AssistStateAndDismissRule(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, characters.CompanionInfo{MobId: 9904, Name: "Mara", SourceType: characters.CompanionBonded, AutoAssist: true})
	ctx := interactCtx(user, room)
	mara := openPathOn(t, ctx, buttons.RoleMore, "Companions", "Mara")
	assist := buttonByAria(t, mara, "Mara's auto-assist is on")
	require.Equal(t, "Assist: on", assist.Label)
	runLine(t, user, "companion Mara assist off")
	require.False(t, buttons.Press(ctx.Fresh(), assist.Id, false).OK, "the old Assist: on is stale")

	keys := func() []string {
		out := []string{}
		list := moreLevel(t, interactCtx(user, room), buttons.GroupCompanions)
		for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupCompanions, list[0].Sub) {
			out = append(out, it.Key)
		}
		return out
	}
	require.Contains(t, keys(), "dismiss", "no module drives Mara")
	drives(t, 9904)
	require.Equal(t, []string{"look", "assist"}, keys(), "driven: dismiss would refuse, so no Dismiss")
}

// Asleep, Companions is hidden (moreGroupShown).
func TestCompanions_HiddenAsleep(t *testing.T) {
	user, room := edqScene(t)
	seedSleep(t)
	forgetDeck(t, user)
	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	fallAsleep(t, user)
	lv := buttons.Open(interactCtx(user, room), buttons.RoleId(user.UserId, buttons.RoleMore), 1, false).Level
	for _, b := range lv.Items {
		require.NotEqual(t, "Companions", b.Label)
	}
}

// In a fight dismiss cannot ask (no prompt opens, J56), so Dismiss is left
// out (fightAllows reads the registry); Look and Assist stay.
func TestCompanions_NoDismissInAFight(t *testing.T) {
	user, room := edqScene(t)
	forgetDeck(t, user)
	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	fightKit(t, user)
	ctx := interactCtx(user, room)
	require.Equal(t, buttons.StateCombat, ctx.State, "premise: a real fight")
	list := moreLevel(t, ctx, buttons.GroupCompanions)
	keys := []string{}
	for _, it := range moreLevel(t, ctx, buttons.GroupCompanions, list[0].Sub) {
		keys = append(keys, it.Key)
	}
	require.Equal(t, []string{"look", "assist"}, keys)
}
```

  `edqScene` uses user 1 (J38); if a test needs the companion's mob, seed it as
  `seedDismisser` does (`mobs.SeedMobsForTest`). These tests use records with no live mob, which
  `companion` and `dismiss` both handle (the "not currently present" view, the offline removal).
  `answerPrompt` is Task 6's (`dismiss_confirm_test.go`).

- [ ] **Step 2:** `go test ./internal/usercommands/ -run TestCompanions_ -count=1`. Expected: FAIL,
  no `companions` entry.
- [ ] **Step 3: implement** (`touch_companions.go`; `companionKey`, `companionAt` and
  `companionIndex` are Task 6's, in `companion.go`):

```go
package usercommands

import (
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/characters"
)

// More > Companions (spec 3b section 2 and its 2026-12-12 amendment, plan
// 3b-1b): every companion the player has, wherever it is ("List all"), one
// button each, opening Look, its auto-assist toggle and Dismiss. Each line
// names the companion as Character.GetCompanion finds it (companionRef).
// Its level path and every press check carry companionKey, so a path or a
// press built before the list changed is refused, never run on another
// (holdsCompanion, assistIs). Renaming takes free text and stays typed.
// Asleep the group is hidden (moreGroupShown).

// companionsItem opens Companions while the player has a companion.
func companionsItem(s *interactScan) (buttons.Item, bool) {
	if len(s.user.Character.Companions) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Companions`, Aria: `Your companions`, Opens: true, Sub: buttons.GroupCompanions}, true
}

// companionRef is the name that finds c.Companions[i] by the command's own
// lookup (GetCompanion, #865 with N. counting) and its N: the name, or
// "N.<name>" when an earlier companion answers to it first. ok false when
// no form finds it; typing could not reach it either.
func companionRef(c *characters.Character, i int) (ref string, n int, ok bool) {
	name := c.Companions[i].Name
	for n = 1; n <= len(c.Companions); n++ {
		ref = name
		if n > 1 {
			ref = strconv.Itoa(n) + `.` + name
		}
		if c.GetCompanion(ref) == &c.Companions[i] {
			return ref, n, true
		}
	}
	return ``, 0, false
}

// holdsCompanion is a companion button's press check (B31): the list is
// as it was built, so the line's ref (companionRef, a function of the
// list) still finds this record. A press after any companion left is
// refused, never run on another: GetCompanion falls back to a close match
// ("spirit wolf" finds a Spirit Wolfhound once the wolf is gone), and a
// twin can equal the one that left in every field.
func holdsCompanion(key string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		_, ok := companionAt(ctx.User.Character, key)
		return ok
	}
}

// assistIs is an Assist button's press check: holdsCompanion, and the
// companion's auto-assist is still on (or off), so a late tap never flips
// it back.
func assistIs(key string, on bool) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		c := ctx.User.Character
		i, ok := companionAt(c, key)
		return ok && c.Companions[i].AutoAssist == on
	}
}

// companionsLevel is Companions' level: one button per companion in the
// player's own list order, twins numbered " #N" as look numbers them (D19);
// under one (its companionKey), companionActions.
func companionsLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	c := s.user.Character
	switch len(rest) {
	case 0:
		names := map[string]int{}
		for i := range c.Companions {
			names[c.Companions[i].Name]++
		}
		lf := buttons.LevelFace{}
		for i := range c.Companions {
			ref, n, ok := companionRef(c, i)
			if !ok {
				continue
			}
			ci := &c.Companions[i]
			label := ci.Name
			if names[ci.Name] > 1 {
				label += ` #` + strconv.Itoa(n)
			}
			key := companionKey(c, i)
			lf.Items = append(lf.Items, buttons.Item{Key: `companion:` + ref, Label: label,
				Aria: label + `: look, assist, dismiss`, Opens: true, Sub: key, Holds: holdsCompanion(key)})
		}
		return lf, len(lf.Items) > 0
	case 1:
		i, ok := companionAt(c, rest[0])
		if !ok {
			return buttons.LevelFace{}, false
		}
		ref, _, ok := companionRef(c, i)
		if !ok {
			return buttons.LevelFace{}, false
		}
		return companionActions(&c.Companions[i], ref, rest[0], s.combat), true
	}
	return buttons.LevelFace{}, false
}

// companionActions is one companion's level: Look, Assist by its state,
// and Dismiss unless dismiss would refuse (dismissRefused) or the player
// is fighting (fightAllows: dismiss asks first, and no question opens in a
// fight), each line naming the companion by ref and each press bound to
// key. Dismiss's line opens dismiss's own yes/no question (Task 6), which
// the deck shows as choice buttons. The level stays open, so Assist
// relabels in place; once a dismiss went through, the rebuild finds the
// list changed, companionAt refuses the path, and the client goes back to
// the top (a stay rebuild that no longer builds resets).
func companionActions(ci *characters.CompanionInfo, ref, key string, fighting bool) buttons.LevelFace {
	held := holdsCompanion(key)
	assist := buttons.Item{Key: `assist`, Label: `Assist: off`,
		Aria: ci.Name + `'s auto-assist is off. Turn it on`, Line: `companion ` + ref + ` assist on`}
	if ci.AutoAssist {
		assist = buttons.Item{Key: `assist`, Label: `Assist: on`,
			Aria: ci.Name + `'s auto-assist is on. Turn it off`, Line: `companion ` + ref + ` assist off`}
	}
	assist.Holds = assistIs(key, ci.AutoAssist)
	lf := buttons.LevelFace{Stay: true, Items: []buttons.Item{
		{Key: `look`, Label: `Look`, Aria: `Look at ` + ci.Name, Line: `companion ` + ref, Holds: held},
		assist,
	}}
	if !dismissRefused(ci) && (!fighting || fightAllows(`dismiss`)) {
		lf.Items = append(lf.Items, buttons.Item{Key: `dismiss`, Label: `Dismiss`, Aria: `Dismiss ` + ci.Name,
			Line: `dismiss ` + ref, Holds: held})
	}
	return lf
}
```

  The path segment is `"<i>.<hex>"` (`companionKey`), so `Descriptor.Path` and the golden
  record print it; it is the same on every run for a scene's fixed records.

  In `moreTop`, first (before Recover):

```go
	{key: buttons.GroupCompanions, verbs: []string{`companion`, `dismiss`}, item: companionsItem, level: companionsLevel},
```

  A twin's ref keeps its `N.` through the parser: the `" assist on"`/`" assist off"` suffix and
  `" name "` are cut before `GetCompanion` (J48). No ref can hold those words: a nickname is
  letters only, and no mob template's name contains them (J48), so Look never parses as a
  toggle or a rename.

- [ ] **Step 4:** `go test ./internal/usercommands/ -run 'TestCompanions_|TestMore_|TestDismiss_' -count=1`.
  Expected: PASS.
- [ ] **Step 5:** Commit: "touch: More > Companions (plan 3b-1b)".

### Task 8: Guards, the golden record and the built list

**Files:** `internal/usercommands/touch_more_test.go`, `button_home_guard_test.go`,
`touch_targets_guard_test.go`, `touch_deck_golden_test.go`, `touch_interact_guard_test.go`,
`testdata/touch_deck_golden.txt`, `internal/guards/touch_coverage_guard_test.go`,
`internal/buttons/coverage.yaml`.

- [ ] **Step 1: the asleep sight guard.** In `TestMore_AsleepListsNothingFromTheRoom`
  (`touch_more_test.go:432`), give the user a companion record before the walk
  (`withCompanions`), and in the asleep loop add:

```go
		require.Contains(t, lines, `wake`, "asleep on %dx%d: Recover was rendered", deck.Rows, deck.Cols)
		for _, l := range lines {
			require.NotContains(t, l, `companion `, "Companions hidden asleep")
		}
```

- [ ] **Step 2: one home for the ten rows.** In `button_home_guard_test.go` add:

```go
// Guard 6 for plan 3b-1b's rows: each command runs from one fixed tree,
// walked in every posture that brings its button out, with food, a drink,
// a potion and a companion. In a fight Stand is the Flee cell's alone.
func TestButtons_ThreeB1bCommandsHaveOneHome(t *testing.T) {
	user, room := edqScene(t)
	seedSleep(t)
	forgetDeck(t, user)
	c := user.Character
	orig := c.Position
	t.Cleanup(func() { c.Position = orig })
	c.Items = []items.Item{items.New(edqBreadId), items.New(edqTeaId)}
	c.PotionItems = []items.Item{items.New(edqTonicId)}
	withCompanions(t, user, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	seen := map[string]bool{}
	check := func(deckState string) {
		roots := homeRoots(&buttons.Context{User: user, Room: room, State: deckState, Deck: uprightDeck})
		require.Empty(t, oneHomeViolations(roots), deckState)
		for _, cmd := range []string{`rest`, `sit`, `sleep`, `stand`, `wake`, `eat`, `drink`, `quaff`, `companion`, `dismiss`} {
			if len(roots[cmd]) > 0 {
				seen[cmd] = true
			}
		}
	}
	setCombatPositionParallel(c, position.Standing)
	check(buttons.StateOf(user))
	c.Position = position.NewMachine()
	require.NoError(t, c.Position.TransitionToSitting(state.TransitionReason{Trigger: "test"}))
	check(buttons.StateOf(user))
	setCombatPositionParallel(c, position.Standing)
	fallAsleep(t, user)
	check(buttons.StateOf(user))
	runLine(t, user, "wake")
	fightKit(t, user)
	setCombatPositionParallel(c, position.Prone)
	require.Equal(t, buttons.StateCombat, buttons.StateOf(user), "premise: a real fight")
	check(buttons.StateCombat)
	for _, cmd := range []string{`sleep`, `stand`, `wake`, `eat`, `drink`, `quaff`, `companion`, `dismiss`} {
		require.True(t, seen[cmd], "%s was walked", cmd)
	}
	require.True(t, seen[`rest`] || seen[`sit`], "rest (or sit, after alias expansion) was walked")
}
```

  The prone fight walk needs a real fight for the Flee cell to show Stand: call `fightKit(t,
  user)` (J53, as `TestStand_KnockedDownInAFightFleesCellWarns` does, `touch_stand_test.go:86`)
  before `setCombatPositionParallel(c, position.Prone)`, and pass `buttons.StateOf(user)`
  with a premise that it is `StateCombat`; walk the fight last, after the asleep walk (wake
  first with `runLine(t, user, "wake")`). Add `characters`, `items`, `state` and `position` to
  the imports.

- [ ] **Step 3: the stale guard learns the new checks** (`touch_targets_guard_test.go`):
  - `knownHoldsBuilders` gains `holdsPosture` ("out of a fight, the position still offers the
    posture"), `eatsPile` ("eat still finds a copy of the pile it takes, pack then
    bandolier"), `quaffsPile` ("quaff still finds a copy of the pile it takes, bandolier then
    pack"), `holdsCompanion` ("the companion list is as built, so the ref finds the same
    record") and `assistIs` (that, and auto-assist unchanged).
  - `unboundItems` gains `rest`, `sleep`, `stand`, `wake`, each "the player's own posture:
    holdsPosture checks the position still offers it".
  - `expectedBindings`: a line whose verb is `companion` or `dismiss` binds
    `itemBinding{"companion", <the ref, with a trailing " assist on"/" assist off" cut>}`.
  - `removeBinding`: case `"companion"` removes the record `GetCompanion(b.id)` finds (with
    cleanup restoring `Companions`, and a premise that one was removed; removing any record
    changes the list, which `holdsCompanion` refuses); case `"pile"` clears
    the bandolier too:

```go
		wasB := c.PotionItems
		t.Cleanup(func() { c.PotionItems = wasB })
		c.PotionItems = slices.DeleteFunc(slices.Clone(wasB), func(it items.Item) bool { return items.StackKey(it, spoiled(it)) == key })
		require.Less(t, len(c.Items)+len(c.PotionItems), len(was)+len(wasB), "premise: the pack or the bandolier holds the pile %s", b.id)
```

  (replacing the pack-only premise).
- [ ] **Step 4: golden names** (`touch_deck_golden_test.go`, after the pack stacks): the
  bandolier's stacks get a pile name too, so a Quaff line reads the same on every run:

```go
	for i, st := range items.Stacks(c.PotionItems, c.SpoiledNow()) {
		if _, named := out[st.Key()]; !named {
			put(st.Key(), fmt.Sprintf(`<pile:b%d>`, i))
		}
	}
```

- [ ] **Step 5: a scene** (`touch_interact_guard_test.go`, append to `touchScenes`):

```go
	// Plan 3b-1b: More > Recover's lists and More > Companions, with a
	// companion that has no live mob ("List all": it is listed anywhere).
	{name: "a companion and a meal", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
		carry(t, u, items.New(testRationId))
		u.Character.PotionItems = append(u.Character.PotionItems, healingPotion(t, "Mending Draught"))
		withCompanions(t, u, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
	}, offers: []string{"eat @pile:", "quaff @pile:", "companion Gravelfist", "dismiss Gravelfist"}},
```

  `testRationId` is the Trail Ration of `stackScene` (`touch_items_test.go:53`);
  `healingPotion` is the potion `fightKit` carries (`touch_combat_test.go:471`, J53). If guard 1
  (`requireResolves`) asks how a `companion` line names its object, teach it the companion ref
  the same way, and name the change in the commit. A guard that runs the scene's lines runs
  `dismiss Gravelfist`, which now opens the question and dismisses nothing: the scene's setup
  adds `t.Cleanup(u.ClearPrompt)`, and a guard that counts "ran without a refusal" takes the
  question as a run (the menu render is not a refusal category).
- [ ] **Step 6:** `go test ./internal/usercommands/ -run 'TestButtons_|TestMore_|TestTouchGuard_|TestRecover_|TestCompanions_' -count=1`.
  Expected: PASS.
- [ ] **Step 7: the golden record.** Run
  `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`,
  then `git diff --stat internal/usercommands/testdata/touch_deck_golden.txt` and read the diff.
  Before reading it, list each existing scene's carried food and potions and its state (free,
  combat, asleep) from `touchScenes` (the golden walks it, `touch_deck_golden_test.go:397`), so every expected Recover entry is
  written down first. Expected changes only: More's level gaining Recover in every scene out
  of a fight (Rest standing, the sitting row seated, Wake asleep), plus Eat or drink and Quaff
  in each scene that carries food or a potion, asleep ones included (Question 2's answer A); in
  a fight Recover only where the scene carries food or a potion, and then Eat or drink or Quaff
  alone (no posture); Recover's Eat or drink and Quaff levels; Companions in the new scene,
  its path printed as `"<i>.<hex>"` (`companionKey`); the new scene whole; More's aria lines.
  Anything else is a bug: stop and report it.
- [ ] **Step 8: the cost guard (guard 9).** `go test ./internal/usercommands/ -run 'TestTouchGuard_TheTopBuild' -count=1`.
  Expected: PASS with no pin changed: More's face reads nothing, and its level is built only
  when opened. If a pin moves, stop and report; do not re-pin upward.
- [ ] **Step 9: the built list.** In `touch_coverage_guard_test.go:202` append `` `3b-1b` `` to
  `touchPlansBuilt`, and in `coverage.yaml` drop the `plan: "3b-1b"` line from the ten rows
  (each keeps its `home`).
- [ ] **Step 10:** `go test ./internal/guards/ ./internal/buttons/ ./internal/usercommands/ ./internal/characters/ ./internal/actions/ -count=1`.
  Expected: PASS.
- [ ] **Step 11:** Commit the guards, the scene, the golden and `coverage.yaml`: "touch: 3b-1b guards, golden and coverage".

### Task 9: Docs, checks and the hands-on test

**Files:** `internal/usercommands/context.md`, `internal/characters/context.md`, the 3b spec,
`docs/PATCH_NOTES.md`, `_datafiles/world/dogmud/templates/help/dismiss.template`.

- [ ] **Step 1:** `internal/usercommands/context.md`: in "More and Hint" name the new rows
  (Companions, Recover), `touch_recover.go` (`postureOffered`, `postureItem`, `holdsPosture`,
  `eatItem`, `eatLevel`, `quaffItem`, `quaffLevel`) and `touch_companions.go`
  (`companionsItem`, `companionRef`, `holdsCompanion`, `assistIs`, `companionsLevel`,
  `companionActions`); in the `touch_stand.go` bullet, `postureRow` as the one posture rule
  and `forwardPosture` as its getting-up entry; in the `touch_targets.go` and `touch_items.go`
  rows, `tkFood`, `tkPotion`, `ruleFood`, `rulePotion`, `placeBandolier`, `recoverTakes`,
  `eatsPile`, `quaffsPile`; beside `Dismiss`, that it asks first (`confirmDismiss`,
  `dismissQuestion`) and `dismissRefused`; beside `Companion`, `companionKey`, `companionAt`,
  `companionIndex` (one companion identity for `dismiss` and the deck).
  `internal/characters/context.md`: `RemoveCompanionRecord`. Check every symbol named:
  `python tools/context_md_audit.py`.
- [ ] **Step 1a: `help dismiss`** (`dismiss.template`, dogmud-player-copy: 80 columns, ESL
  plain). Under Usage add a line: "It asks you first. Answer 1 (Yes) to dismiss, or 2 (No) or
  Enter to keep your companion. You cannot dismiss a companion during a fight." In "WARNING:
  Betrayal", replace the paragraph "Choose the time regardless. Charm is the longest channel in
  the game, so freeing a slot in the middle of a fight leaves you with a new enemy and no time
  to replace it." with "Choose the time with care. Charm is the longest channel in the game,
  so a freed creature that turns on you is a new enemy you cannot quickly replace." Run the
  help tests (`go test ./internal/usercommands/ -run Help -count=1`).
- [ ] **Step 2: the spec, rewritten in place, and the patch notes.** In the 3b spec:
  - Section 1.2, the "One posture helper" bullet: replace "function; the stand cell shows its
    first, Recover's posture row (3b-1) shows them all, so the two never disagree." with
    "function (`postureRow`, plan 3b-1b); the stand cell shows its getting-up entry (Wake or
    Stand), Recover's posture row shows them all, so the two never disagree." Edit the sentence
    itself; add no note beside it.
  - Section 6a's change table: add three rows

    `| Typed dismiss with two companions of one name and no live creature | dismiss 2.<name> removed the first record (both have instance id 0) | It removes the record its name found (owner 2026-12-12: "yes, this fix is needed") | 3b-1b |`

    `| dismiss asks first | It acted at once | It asks a yes/no question that says what happens to the companion's gear; Yes dismisses, No or Enter keeps it; typed and on the buttons alike (owner 2026-12-12: "dismiss also destroys any gear on that companion, so we need to be cautious. B", then "Both ask") | 3b-1b |`

    `| dismiss in a fight | Allowed | Refused, "You can't do that while fighting.", as no question can open in a fight (owner 2026-12-12: "Not in a fight") | 3b-1b |`

    and change "no command's own behaviour changes" to "no other command's own behaviour
    changes".
  - Section 2's Recover row: after "asleep: Wake, P10" add "; asleep, Eat or drink and Quaff
    stay when carried (a tap wakes you first, as typing does; owner 2026-12-12, "A")".
  - Section 2's Companions text: where it says a companion opens Dismiss, add "which asks
    first, as typed `dismiss` does (owner 2026-12-12)".
  `docs/PATCH_NOTES.md`, a new dated section at the top (the merge date):

```markdown
## <merge date>: Recover and Companions on the buttons

- On a phone or tablet, More now has Recover: Rest, Sleep, Stand or Wake for where you are, Eat or drink, and Quaff. Each food, drink or potion button shows its picture and how many you have. A tap uses one.
- If you have companions, More has Companions. Each companion has Look, Assist (on or off) and Dismiss.
- `dismiss` now asks you first, typed or on the buttons, and says what happens to the companion's gear. Answer Yes to dismiss; No or Enter keeps your companion. You can no longer dismiss a companion during a fight.
- Fixed: with two companions of the same name, `dismiss 2.<name>` could send away the first one.
```

- [ ] **Step 3: the gate** (dogmud-shipping's pre-push order): `go build ./...`, `go vet ./...`,
  `go test ./... -count=1`, the jstest suite, and the detached-worktree boot check. Record each
  result in the PR body.
- [ ] **Step 4: item sanity check (spec 6a), lines 1 to 3 in full.** This plan moves `Quaff`'s
  lookup into `FindPotion`, renames `findFood`, shares `EatTakes` and `QuaffTakes`, and changes
  typed `dismiss` with twins; it runs the whole check (J52):
  1. Line 1: `go test ./internal/usercommands/ -run TestInventoryGolden -count=1`, unchanged.
  2. Line 2: run 3b-0a's goals file `tools/playtest/goals/2026-12-09-item-sanity.yaml`
     unchanged with `/playtest local` on the worktree (`--checkout`). It types get from the
     floor, the bandolier and the bag, drop, stash, give, buy, sell, storage add and remove by
     name and slot, equip, remove, quaff, eat, drink and throw in a fight, checking where each
     item ends up and which copy moved. The handle and pile forms it cannot type are the Go
     tests its notes name (`inventory_pile_test.go`, `inventory_handle_test.go`,
     `internal/users/storage_test.go`, `touch_items_test.go`, `touch_storage_test.go`); run
     their packages whole: `go test ./internal/characters/ ./internal/users/
     ./internal/usercommands/ -count=1`.
  3. Line 3: `node tools/jstest/inv-stack.test.js` (as CI runs it, `validate.yml:114-116`; the
     panel's tiles, counts and menus;
     the harness has no browser), and the hands-on (Step 6) walks the panel by eye.
  Put each line's result in the PR. A regression found here is this plan's to fix in the
  branch.
- [ ] **Step 5: playtest.** A new goals file `tools/playtest/goals/2026-12-12-recover-companions.yaml`
  (ephemeral, `--checkout` the worktree) for a character with bread and a tea in the pack, a
  potion in the bandolier, and two companions of one name with no live creature (a
  `companions` overlay if the harness has one; if not, say so in the file's notes and in the
  PR, and use one summoned companion and the Go test `TestDismiss_TheSecondOfTwinsWithNoInstance`
  for the twin case): type `rest`, `sleep`, `wake`, `stand`, `eat <bread>`, `drink <tea>`,
  `quaff <potion>`, `companion <name>`, `companion <name> assist on`,
  `companion <name> assist off`; then `dismiss <name>` and answer `2` (No): the companion
  stays; `dismiss <name>` and press Enter: it stays; `dismiss 2.<name>` against the twins,
  quote the question (it says anything it carries or wears is lost), answer `1`, and
  `companion` shows the first one stayed; then `dismiss <name>`, answer `y`. Each other command
  answers as before; read the deck (`Char.Buttons`) at each step: while a dismiss question is
  open the deck shows its two answers (J55); Recover's row follows the position, Companions
  lists the companions and goes once both are dismissed, and asleep More holds Recover (Wake,
  plus Eat or drink and Quaff), Hint and Help. Add the file to `docs/README.md`.
- [ ] **Step 6: hands-on (before merge).** Start a test server on a private port from the
  worktree; owner or Malia on the S21, with a new character made through `new`, taken through
  `start` into the game:
  1. Open More: Recover is there, before Hint and Help. Open it: Rest. Tap Rest: you sit down,
     and Recover now shows Sleep and Stand.
  2. Tap Sleep: you fall asleep. More shows Recover, Hint and Help only. Recover shows Wake,
     and Eat or drink and Quaff too if you carry food or a potion (owner's answer A). Tap
     Wake: you wake.
  3. Tap Stand: you stand; Recover shows Rest again.
  4. If your pack holds food or a drink (buy one at a shop if not): Recover shows Eat or drink.
     Open it: each food shows its picture and count; tap one, the count drops and the list
     stays open.
  5. The same for a potion, if you have one: Quaff lists it.
  6. On a desktop browser with the same character (spec 6a line 3): open the inventory panel.
     Each tile's count matches Recover's buttons; use a tile's menu on the food and see that
     copy go, and the phone's Eat or drink count drop with it.
  7. Dismiss asks first. Only if the tester already has a character with a companion from
     play (a new character cannot get one at once, J59): on that character, open More >
     Companions > (your companion) > Dismiss. A question shows, for example "Dismiss
     Gravelfist? Anything it carries or wears is lost.", with two buttons for its answers.
     Tap No: the companion stays. Then type `dismiss <name>` and press Enter: it stays. If you
     want to send it away, tap Dismiss and Yes. With no such character, skip this step and
     say so; the playtest goals file walks it.
  Kill the server by PID when the test is done.
- [ ] **Step 7:** PR with `--repo pruuk/DOGMud`; merge when green and the hands-on passes.

### Task 10: Sleep from your feet, and Wake gets you up (owner, hands-on 2026-12-14)

**Owner rulings (2026-12-14, during the hands-on):** "A, show both Rest and Sleep show in
recover, doing sleep from that menu actually does rest, then sleep. Wake also stands going the
other direction"; asked whether typed play changes too: "yes, typed play should have the same
behavior". This amends spec 3b section 2's posture row (P10): standing offers Rest and Sleep.

**Facts verified against source (worktree `1c7b904c2`, 2026-12-14):**

| # | Fact | Source |
|---|---|---|
| K1 | `actions.Sleep` adds condition 15 and changes no position; it refuses only in a fight; players (usercommands `sleep`) and mobs (mobcommands `Sleep`, the schedule's `WantsSleep`) both call it | `internal/actions/sleep.go:33-80`; `internal/mobcommands/sleep.go:13-16`; `internal/hooks/NewRound_IdleMobs_schedule.go:223` |
| K2 | Bare `wake` does nothing itself: the dispatcher's cancel-on-action wake ran before it (`keepsSleep` exempts only `sit`, `rest`). `wake <name>` cancels Sleeping on another player or a mob and leaves their position | `internal/usercommands/wake.go:20-31, 40-80`; `usercommands.go:56-67` |
| K3 | `stand` wakes a sleeper first, then stands a sitter free (`actions.StandFromSitting`), or a prone or supine one for stamina (a cost and a requirement), and refuses standing or grappled | `internal/usercommands/stand.go:20-60` |
| K4 | The schedule wakes a mob by `WantsWake` (cancels Sleeping) and leaves its position | `NewRound_IdleMobs_schedule.go:121-126, 186` |
| K5 | A sitter stands when attacked (`RiseForCombat`, players and mobs) and when it changes rooms (`StandForMove`, `rooms.MoveToRoom` and `Room.AddMob`), so a mob asleep seated cannot be fought seated | `internal/characters/conditions.go:125-160` |
| K6 | Help files `sleep.template`, `wake.template`, `sit.template`, `stand.template` exist | `_datafiles/world/dogmud/templates/help/` |

**The rule:** sleeping from your feet sits you down first; waking by `wake` gets you up.
- `sleep` (player, mob, schedule; `actions.Sleep`): a standing sleeper sits first, narrated as
  `rest` narrates it, then falls asleep. Sitting or lying down: as today.
- Bare `wake` (and the Wake button) runs what `stand` runs: wakes you and stands you, sitting
  free, lying down for stamina as `stand` charges. One rule, so `wake` calls the stand path.
- `wake <name>` and the schedule's wake: the woken one also gets up when sitting (free,
  `StandFromSitting`). Lying down, they stay down: standing from lying costs stamina, which is
  theirs to spend.
- Every other way of waking (any other command, noise, being attacked) is unchanged: a command
  wakes you where you are, and an attack already stands a sitter (K5).
- Recover's posture row: standing, Rest then Sleep (`postureRow`). The stand cell is unchanged
  (it shows only getting-up moves).

**Steps:** (1) failing tests: `postureRow` standing is `[rest, sleep]`; typed `sleep` standing
ends sitting and asleep; typed `wake` ends standing from sitting and from prone; `wake <mob>`
and the schedule's wake stand a sitting mob; a prone sleeper woken by `wake <name>` stays prone.
(2) `actions.Sleep` sits a standing sleeper first (reuse `actions.Sit`'s transition and its
line, no copy). (3) bare `wake` runs `Stand`; `wake <name>` and `WantsWake` call
`StandFromSitting` after the cancel. (4) `postureRow`. (5) help `sleep`, `wake` (80 columns,
plain words); spec 3b section 2's row and P10's sentence rewritten in place; PATCH_NOTES;
coverage `sleep` home "More > Recover > Sleep (standing or sitting)". (6) re-record the golden
(every standing Recover reads "rest, sleep"); full gate; re-run the hands-on steps 1 to 3.

**Decision taken without asking:** someone else's `wake` (and a mob's schedule) gets a sitter up
but leaves a lying sleeper down. If wrong: they stand from lying too, paying the stamina.

**Addendum B (owner, 2026-12-14, after the smoke test passed):** asked whether a mob woken any
other way (a customer walking in, a shout, a light carried in, a failed steal, damage) should
also get up from its seat, the owner chose "B please": every wake gets a seated mob up. Every
mob wake path already calls `mobs.OnSleeperWoken` (`shout.go:120`, `steal.go:733`, `go.go:606`,
`shop_wake.go:45`, `wake.go:61`, `combat_shared_helpers.go:520`, mobcommands `stand.go:28`);
the schedule's wake (`NewRound_IdleMobs_schedule.go:192`) stands its sleeper already. So the
stand moves into that one hook for every mob (scheduled or not), narrated once as
`StandFromSitting` narrates it, and the separate mob stand calls that it makes redundant go.
Players keep Task 10's rule (only `wake` and `stand` get them up).

## Interim (P24)

Until 3b-1c, More has no People (party, follow, assist, who's online stay typed). Until 3b-2,
no Character group and no Items cell. Until slice 3g, Recover has no dropped buffs to renew.
Until 3b-3, a wide deck shows More as on a phone. Renaming a companion stays typed for good
(free text).

## Review record

Skeptics BAR, 2026-12-12 (`docs/superpowers/plans/skeptics-reviews/2026-12-12-touch-command-bar-3b1b-recover-companions-20261212-134751.md`),
16 items; each checked against source.

| Id | Verdict | Where |
|---|---|---|
| A-001 | Fixed. `sleepAllows`, the asleep check in `entryItem` and their test are gone; the asleep rule is the layout's alone. Asleep Eat or drink and Quaff became Question 2, pinned by `TestRecover_AsleepHoldsWakeAndWhatYouCarry` for answer A | Architecture; Decisions; Task 3 Step 4; Task 5 Step 1; Questions |
| A-002 | Fixed. The drive test runs the real command per button on a fresh load with Herbal Tea and a tonic in both places, compares UUIDs and stack keys, checks the place the aria names, and runs every carried stack the other way | Task 5 Step 1 (`recoverCarry`, `tookOne`, `TestRecover_EachButtonTakesWhatItNames`) |
| A-003 | Fixed. Spec 6a lines 1 to 3 run in full: the inventory golden, 3b-0a's line 2 goals file and the Go tests it names, the panel jstest and a hands-on step by eye | Task 9 Step 4, Step 6 item 6; J52 |
| A-004 | Fixed. One identity, `companionKey` (index and a digest of the whole list), in the level path, every press check and the dismiss question; `TestCompanions_TwinsAStalePressIsRefused` uses twins identical but for position | Task 6 Step 3; Task 7 Steps 1, 3; Decisions |
| A-005 | Fixed. The path is `companionKey`, so once a dismiss went through the old level does not come back (per-item Stay does not exist, J42); since the owner's ruling Dismiss also asks first, and `TestCompanions_DismissTwiceInARowTakesOne` shows a second tap is dropped while the question is open and Yes takes one twin | Task 6; Task 7 Steps 1, 3; Decisions |
| A-006 | Fixed. Spec 1.2's sentence is rewritten in place; the asleep choice was Question 2 (answered A); hands-on step 2 follows it | Task 9 Step 2, Step 6; Questions |
| A-007 | Fixed. The `dismiss` fix stays (owner: "yes, this fix is needed"), goes into spec 6a's change table, and the playtest types `dismiss 2.<name>` against twins | Task 9 Step 2, Step 5; Questions |
| A-008 | Fixed. The fight case is its own test in a real fight (`fightKit`) carrying a potion, asserting Recover is exactly `[quaff]` | Task 5 Step 1 (`TestRecover_InAFightOnlyQuaff`) |
| A-009 | Fixed. `postureItem` and `holdsPosture` read one predicate, `postureOffered` (out of a fight, the row offers it); the stale test checks a Stand built prone is refused once a fight starts | Task 3 Step 1, Step 4 |
| A-010 | Refuted as a defect, pinned by test. `pilesOf` stacks across pools into one pile named by its first copy's place (J50), and the pools are listed in the finder's order, so the named place is the one the line takes from. A-002's both-places fixture asserts it | J50; Task 5 Step 3; Decisions |
| A-011 | Refuted, tests strengthened anyway. While the level is current, `Press` re-resolves nothing and runs `Holds` (J41), and every stale test keeps the deck's state (J43). Each test now also proves a weaker binding would pass (the name still finds a record; a second food keeps the level building), and the fight case calls `Holds` directly | J41, J43; Task 3 Step 1; Task 5 Step 1; Task 7 Step 1 |
| A-012 | Partly fixed. What each command takes is one predicate in `actions` (`EatTakes`, `QuaffTakes`, the second shared with `FirstHealingPotion`). One pool-order source is not possible without rewriting the finders (they interleave places per filter, J14, J45), so the drive test runs both directions instead | Task 4 Step 3; Task 5 Step 3; Decisions |
| A-013 | Refuted. All 3 world drinks are `subtype: edible`, all 6 foods `edible`, all 34 potions `drinkable` (J46), so no drink is misfiled. The filter now is the command's own (`EatTakes`) | J46; Task 4 Step 3 |
| A-014 | Refuted. Between `GetCompanion` and the removals `Dismiss` calls only `mobs.GetInstance`, the mob's own charm and `TrackCharmed`, which writes `CharmedMobs` (J47); nothing writes `Companions` | J47; Task 6 Step 4 |
| A-015 | Refuted. The parser cuts the assist suffix and `" name "` before `GetCompanion`; nicknames are letters only; no mob template name (647) contains the words (J48) | J48; Task 7 Step 3 |
| A-016 | Real, fixed. `companions` is its own registry key running `Companion` (J49), not an alias. Its row's home now says it is the list bare `companions` prints; it stays out of the one-home walk, as no button sends it | J49; Task 1 Step 3; Decisions |
| Blind spot | Checked every cross-task name against source: `carriedPile`'s `st`, `key`, `first`, `ref()`, `place()`, `holds()` (J20 corrected); `candidate`'s `place` and `check`; `targetRule.key()`, `countOf`, `eachCandidate`'s `k`/`yield`; `interactScan.ctx`; `items.StackKey`, `Stack.Key()`, `SpoiledNow`; `uuid` is `internal/uuid`; `moreLevel` calls the provider; `fightKit`, `healingPotion`, `testRationId`. Found and fixed: Quaff must leave out a potion a worn ambient bandolier sustains (J44, `QuaffTakes`); the placeholder potion id 10003 became `healingPotion`; a test reading `moreLevel(..., "Mara")` now uses the item's `Sub` | J20, J41 to J54; Tasks 3 to 7 |

Owner answers, 2026-12-12: Questions 1 to 3 answered (quoted under Questions); Dismiss now
asks first as the `dismiss` command's own question (Task 6, J55 to J60), and Question 4
(dismiss in a fight) followed from it, answered A ("Not in a fight"). Next: the owner's read of
the final file in VS Code.

## Questions for the owner

All four answered 2026-12-12 (relayed by the coordinator); the original wording is kept below
each answer. None open.

1. **Answered: B, and both ask.** Owner: "dismiss also destroys any gear on that companion,
   so we need to be cautious. B". Asked whether typed `dismiss` asks too: "Both ask". Built as
   Task 6: the `dismiss` command itself asks, one path for typing and the deck; the button
   needs no form of its own. The question names what happens to the gear truly per case (J57):
   a charmed creature keeps its gear, so for it the question says so instead of "lost".
   Original question:

   **Dismiss: one tap, or ask first?** On the deck, More > Companions > (a companion) >
   Dismiss sends that companion away. A summoned one dissolves and must be summoned again; a
   charmed creature turns on you if it is beside you.
   - A: one tap, as typing `dismiss` works today (the approved design). Three levels deep,
     so a stray tap is unlikely, but a wrong one cannot be undone.
   - B: a tap asks "Dismiss Gravelfist?" with Yes and No first. One more tap each time; the
     deck has no yes/no step today (J31), so the button needs a new form of the command that
     asks, and typed `dismiss` stays as it is.
   - A locks in nothing; B can be added later. Recommendation: A for this plan.

2. **Answered: A.** Owner: "A". Built as planned (Task 5's asleep test). Original question:

   **While asleep, should More > Recover also offer Eat or drink and Quaff?** A tap wakes you
   and eats, as typing does today. Or only Wake?
   - A: Wake, plus Eat or drink and Quaff when you carry food or a potion. Matches typing:
     typing `eat bread` asleep wakes you and you eat. More needs no rule of its own for
     sleepers (the spec's "the layout decides").
   - B: only Wake. A sleeper wakes first, then sees the food. Recover's food and potion
     buttons each need a "not asleep" check.
   - Either is easy to change later. Recommendation: A. The plan builds A and its test
     (`TestRecover_AsleepHoldsWakeAndWhatYouCarry`) expects Wake, Eat or drink, Quaff; with B
     the test expects Wake alone and hands-on step 2 changes to match.

3. **Answered: keep it.** Owner: "yes, this fix is needed". Original question:

   **For your information, please confirm: typing `dismiss` changes in one case.** With two
   companions of the same name and neither one standing in the world (for example two that
   fell), `dismiss 2.<name>` sent away the first one. After this plan it sends away the
   second, the one you named. Nothing else about `dismiss` changes. The Dismiss button needs
   this, so it ships in this plan, and spec 6a's table of changed behaviour gains the line.
   Recommendation: keep it.

4. **Answered: A.** Owner (2026-12-12): "Not in a fight". Built as written: `dismiss`'s fight
   flag off in the registry (Task 6 Step 6), `help dismiss` updated (Task 9 Step 1a), and the
   Dismiss button hidden in a fight through `fightAllows` (Task 7 Step 3,
   `TestCompanions_NoDismissInAFight`). Original question:

   **Dismissing during a fight.** Now that `dismiss` asks first, it cannot be used in a
   fight: the game opens no question during a fight (it says "You can't do that while
   fighting.", J56). Today you can dismiss in a fight, for example to free room for a new
   companion.
   - A: no dismissing in a fight. Typed `dismiss` says "You can't do that while fighting.",
     and the Dismiss button is not shown in a fight. Safe: no gear is lost in the rush of a
     fight.
   - B: in a fight, dismiss acts at once without asking (typed and button), as it does today.
     Two behaviours for one command, and the risk you asked to guard against comes back when
     it matters most.
   - Either is a small change later. Recommendation: A. The plan builds A (Task 6 Step 6,
     `dismiss`'s registry fight flag; `help dismiss` updated); with B, the flag stays, and
     `confirmDismiss` skips the question in a fight.

## Deploy notes

No save format change. `dismiss` now asks a yes/no question first (typed and buttons) and is
refused during a fight (owner: "Not in a fight"), and removes the companion it named when two share a name
and neither has a live creature (a fix). `quaff`, `eat` and `drink` behave as before (their
lookups were moved, not changed; what each takes is now one shared check, with the same
answers).
