# Touch arc spec 3: the command bar and contextual menus

**Issue:** #779 (touch arc epic #783; roadmap `docs/roadmaps/TOUCH_ARC_ROADMAP.md`, step 3).
**Status:** owner-approved design (brainstorm 2026-11-27), under review. **Revision 5** applies blind adversarial review (BAR) rounds 1 to 4 (eight reviewers; round 1: 3 critical, 37 important; round 2: 1 critical, 41 important; round 3: 5 critical, 35 important; round 4, criticals only: 6 distinct, all fixed here) and owner rulings R19 to R21. Design-level findings are fixed in the text; mechanism-level ones are each assigned to a plan in section 15. One spec, delivered as seven plans (section 14).
**Mockups:** `.superpowers/brainstorm/60407-1795806027/content/` (interact-order, dialogue-deck-v2, combat-top, groups-scenarios). The owner approved the final mockups (`final-review.html`, 2026-11-27) as part of this spec's review (R20); Malia checks each plan on her S21.

## 1. What a player gets

On a phone or tablet, the deck above the command box does most of what typing does today:
- **Interact** offers what this room allows: look, talk, consider, search, take, loot, a corpse's assess and salvage, open a lock, give, shop, bank, craft at a station, forage, and for thieves steal and plant. Each action shows only where it applies, and acts at once when there is only one thing to act on and acting cannot surprise the player.
- **Attack** attacks a foe; a long press lists the special moves. **Cast** repeats the last spell; a long press opens the schools and Rhetoric. **Target** picks what Cast and Craft aim at. **More** holds five groups about the player: Character, Recover, People, Stealth, Help.
- **In a fight** the movement buttons give way to Flee, four special moves, and two slots the game fills for the moment (a buff that dropped, Taunt when someone else holds your foe, Assist when your auto-assist is off, a healing potion).
- **Talking to an NPC** turns the deck into the conversation's numbered choices. A question with choices shows its answers as buttons.
- **A long press on a dropped buff** makes a real Automation trigger that renews it whenever it drops. **A long press on Corpse** makes one that looks at and assesses each creature you kill.

Telnet, Mudlet and desktop are unchanged (roadmap acceptance criteria), unless the touch controls are forced on.

## 2. Facts verified against source (master `416bd69be`, 2026-11-27)

Built by three read-only passes and re-checked by four BAR reviewers.

| # | Fact | Source |
|---|---|---|
| F1 | Player commands live in `userCommands` (`map[string]CommandAccess{Func, AllowedWhenDowned, AllowedInCombat, AdminOnly}`), 198 literal entries, 50 admin only; modules add more at plugin load only (`plugins.Load`), among them `follow`, `auction`, `trash`, `mudletmap`, `mudletui`, `checkclient`, `discord`, `leaderboard`, `time`, `weather` and seven `aicompanion` ones (five of those allowed in combat) | `modules/gmcp/gmcp.Mudlet.go:104-107`; `modules/leaderboards/leaderboards.go:61`; `modules/time/time.go:49`; `modules/weather/weather.go:54`; `modules/aicompanion/aicompanion.go:585-591`; `internal/usercommands/usercommands.go:35-40, 69`; `internal/plugins/plugins.go:270-281, 557`; `modules/follow/follow.go:61` |
| F2 | `isKnownCommandLine(user, room, line)` answers "would the parser run this line"; the movement round-trip guard uses it | `usercommands.go:666-679`; `internal/usercommands/button_roundtrip_test.go:44,58,119` |
| F3 | `internal/buttons` serves movement only: fixed ids `m1`..`m6`, per-room exit ids `x` + 8 hex reused while the exit names match, `Resolve(userId, roomId, id)` room-bound, `Forget`; in memory, one mutex | `internal/buttons/buttons.go:23-25, 65-160` |
| F4 | Two gates stop a button press while a prompt is open: `pressButton` returns early, and `processInput` drops any `CmdButton` line; a stale id gets `refusal.StaleButton` and re-sends `Room.Info` | `modules/gmcp/gmcp.ButtonPress.go:40-54`; `world.go:1114-1116`; `internal/refusal/button.go:7-10` |
| F5 | `processInput` order: pager, `RouteMenuInput`, the button-under-prompt drop, `RoutePromptInput`; `RouteMenuInput` returns false when no menu is open, so a "1" with no menu runs as a command; it has one production caller | `world.go:1072-1120`; `internal/users/userrecord.menu.go:352-394` |
| F6 | `events.Input` carries UserId, MobInstanceId, text, ReadyTurn, Flags and Seq; `CommandFlagged` builds it | `internal/events/eventtypes.go:172-182`; `internal/users/userrecord.go:479-494` |
| F7 | `Room.Info`'s round watcher keeps a per-player last-sent signature; vitals have one too; nothing records the last `Char.Conditions` sent | `modules/gmcp/gmcp.RoomExitsWatch.go:33, 43-117`; `gmcp.CharVitalsWatch.go:30-31`; `gmcp.Char.go:242-296` |
| F8 | GMCP cost rule "emit only on change"; inbound handlers that touch game state join the MainWorker list and run as `GMCPCharOp` | `modules/gmcp/context.md:853-866`; `modules/gmcp/gmcp.go:409-416` |
| F9 | The only inbound display report is `Client.Display {cols, rows, screenreader}`, stored per connection | `modules/gmcp/gmcp.go:432-436`; `gmcp.ClientDisplay.go:41-67` |
| F10 | `Commands.State.mode` is `dead` (Health <= 0, before respawn), `combat`, else `exploration`; pushed every round; the client clears its action queue on `dead` | `modules/gmcp/gmcp.Commands.go:96-119, 199-204`; `webclient-pure.html:2291` |
| F11 | Game menus: `OpenMenu` has 3 call sites in `internal/conversation/talk.go` (talk menu 219, offer card 341, sale card 366); each replaces the last | grep `\.OpenMenu(`; `talk.go:209-220, 335-372` |
| F12 | A talk menu's `Leave` is its last numbered entry; both cards are `menu.Confirm(label, "Accept", "Leave")`: entry 2 "Leave" (id `no`, the default) re-opens the talk menu; `menu.Confirm` also builds every `AskConfirm` and six admin questions | `internal/dialogue/topics.go:201`; `internal/menu/resolve.go:132-141`; `talk.go:354, 369`; `internal/prompt/prompt.go:164` |
| F13 | `MenuChanged` fires only when "a menu or prompt is open" flips; talk list to card to talk list sends nothing | `internal/users/userrecord.menu.go:59-88, 327-345` |
| F14 | Prompts: `StartPrompt` returns the same `Prompt` for the same command; one prompt asks several questions in turn (`AskMenu`, `GetNextQuestion`); a `Prompt` has no id; 40 `AskMenu`/`AskConfirm` call sites (23 admin, 17 player); free-text prompts exist (mail, rename) | `internal/users/userrecord.go:871-929`; `internal/prompt/prompt.go:64-165` |
| F15 | Combat closes every game menu; `talk` refuses in a fight ("You can't start a conversation in the middle of a fight") | `internal/users/menu_gate.go:17-39`; `internal/conversation/talk.go:60` |
| F16 | `talk` with no name says "Talk to whom?"; with a name it refuses at shapes before aiming, even for an id; `consider`, `attack`, `give`, `steal`, `plant` take `#<mob>`/`@<user>` at shapes through `AimBySight` | `internal/usercommands/talk.go:22-25, 42-44`; `internal/actions/sight_aim.go:43-71`; `internal/rooms/rooms.go:2238-2241` |
| F17 | The item id form is `!<ItemId>:<uuid>`; `name#N`, `N.name` are ordinals over names; `unlock`, `picklock` take exit or container names; `buy` matches stock by name and takes the merchant as `from #<mobId>` | `internal/items/items.go:715-748`; `internal/util/util.go:400-429`; `unlock.go:26-27`; `picklock.go:63-64`; `internal/actions/buy.go:28, 335-353, 492` |
| F18 | `Corpse` has no id field; `FindCorpseIndex` keys by stem and keeps the newest per stem, prefers a player corpse on a close match, and takes a "corpse"-only branch below full sight; corpses are removed by slice index at four sites | `internal/rooms/corpse.go:43-68`; `rooms.go:183, 231, 1719-1792`; `companion_summon.go:85`; `internal/mobcommands/consume.go:40` |
| F19 | `loot` checks `corpse.LootAllowed` ("This isn't your kill.") and per-item reservations; `loot pass <corpse>` exists | `internal/usercommands/get.go:765-767`; `internal/usercommands/loot.go:38-41` |
| F20 | No function lists what a player can see in a room; `aimFigures` applies hiding but not light; `look` writes duplicate names as `guard #1` using `room.GetMobDuplicateIndex` | `internal/actions/sight_aim.go:158-173`; `formattedname.go:58-59`; `perception.go:43` |
| F21 | Every special move and most spells share one cooldown, `special-move` (shipped 4 rounds); conjure spells use `conjure`; `castReadiness` checks `special-move` for every spell | `internal/actions/special_move_cooldown.go:15-49`; `_datafiles/config.yaml:814`; `internal/actions/cast.go:383-392`; `action_readiness.go:151-154` |
| F22 | `CommandIsReady` mixes availability (body, species, weapon) with readiness: false for every move while `special-move` cools or the actor is acting; no case for `throw`, `venom-coat`, `cocoon`, `stomp`, `knee`, `tailsweep` | `internal/actions/command_readiness.go:36-42, 148` |
| F23 | Player special-move commands: bash, grapple, kick (stomp, knee), trip (tailsweep), drain, gore, maul, throttle, pounce, rake, fire (shoot), and Rhetoric's taunt, rally, warcry; in combat a move keeps the current target | `usercommands.go:137-145, 200, 224, 250, 257`; `internal/actions/melee_target.go:161-190` |
| F24 | `ActionReadiness` gates `cast` and 17 move verbs (Deferred: busy, cooldown, short of conviction; Rejected: missing part, unknown spell, no skill, missing component); everything else, `assess` included, is ready; `assess`'s 6 rounds are hardcoded | `internal/actions/action_readiness.go:29-36, 73-153`; `internal/usercommands/assess.go:49` |
| F25 | `target <name>` needs combat and switches the combat target (opinion bump, assault crime) | `internal/usercommands/target.go:24-120` |
| F26 | 64 spells, one school each in data (elemental 10, enhancement 9, manifestation 14, mental 17, vital 14); targeting `single` 40, `area` 12, `self` 12; nothing stores a player's last cast, its target, or last craft | `_datafiles/world/dogmud/spells/`; `internal/spells/spells.go:36-39`; grep `last_?cast|lastspell|last_?craft` (none) |
| F27 | Rhetoric is a skill; its moves are `taunt`, `rally`, `warcry`; rally and warcry conditions record `Source` "rally" / "warcry" | `internal/skills/skills.go:33, 58`; `internal/actionspec/action.go:111, 130-132`; `combat_rally.go:119`; `combat_warcry.go:121` |
| F28 | 127 recipes, each with its discipline's one station (`alchemy_bench` 37, `cooking_fire` 9, `enchanting_circle` 24, `forge` 19, `jeweler_bench` 18, `loom` 20); 46 rooms carry a station; `StationSatisfied` passes a matching station or Walking Chrysalis | `_datafiles/world/dogmud/recipes/`; `internal/actions/craft.go:115` |
| F29 | `disenchant` needs an enchanting circle (literal compare); `salvage` needs no station, not in combat; `forage` needs one of nine biomes, 6-round cooldown | `skill.disenchant.go:28`; `usercommands.go:213`; `skill.forage.go`; `internal/actions/forage.go` |
| F30 | Shops: a merchant mob or player here (`MerchantHere`, which ignores light); `ShopSightRefusal` and the closed check come after; bank and storage: room flags `IsBank`, `IsStorage` | `internal/actions/shop_sight.go:26-46`; `shop_wake.go:98`; `bank.go:17-60`; `storage.go:22-75` |
| F31 | `sit`/`rest` are one command; `Character.Position`; sleeping is condition 15; regen x2 sitting, x5 asleep; any command but sit and rest wakes a sleeper | `internal/characters/resources.go:371`; `config.yaml:1356, 1361` |
| F32 | `eat`/`drink` take `edible`, `quaff` `drinkable`; `inventory food|drinks|potions` lists them | `quaff.go:14-17`; `internal/actions/drink.go:185-260` |
| F33 | `sneak`, `steal`, `plant`, `picklock` need Skullduggery 1, `shadow` 3; `scan`, `track` none; `hood` a worn hooded lantern | `skill.skullduggery.shadow.go:25-33`; `config.yaml:988`; `hood.go:21-90` |
| F34 | `party autoattack [on|off]` (`AutoAttackers`, `SetAutoAttack`); `party invite <name>`, `accept`, `leave`; `assist` needs a party; a second login on one account is refused | `internal/parties/parties.go:40, 244`; `assist.go:14-60`; `internal/users/users.go:290` |
| F35 | Triggers run in the web client on text lines only (a trigger with no pattern never fires); `UserTrigger{Id, Name, Pattern, Condition, ThenCmds, ElseCmds, Enabled, QueueMode}`; placeholders are `$n`; the queue keeps one entry per trigger id, a 1000 ms floor, sends only the first `;` command of a queued entry, and gives up after 6 rounds; the editor decodes straight into `UserTrigger` and `SetTrigger` replaces the record | `internal/users/userrecord.go:177-211`; `webclient-pure.html:2025-2044, 2097-2106, 2203, 2295-2318`; `modules/gmcp/gmcp.CharOp.go:68-70`; `gmcp.Automation.go:176-246` |
| F36 | No event fires when a condition ends; the prune pass knows the pruned ids (`ConditionsTriggered{UserId, ConditionIds}`); the death cascade prunes too; `DiscardCondition` deletes without pruning; a ward or heal family replacement discards its rival | `internal/hooks/NewTurn_PruneConditions.go:47-86`; `Life_Cascades.go:118-126`; `internal/characters/conditions.go:345-350`; `Condition_ApplyConditions.go:117-135` |
| F37 | `Char.Conditions` lists only `Listed()` conditions (not hidden, not secret), keys repeats `name#n`, and names a stacking record with its count | `gmcp.Char.go:899-955`; `internal/conditions/conditionspec.go:258-260` |
| F38 | A spell's condition reaches its record by four doors: `applySpellCondition` (events), the damage-over-time direct `AddConditionMagnitudeBy`, heals `QueueCondition` (`Source "heal spell"`), wards `QueueCondition` (`Source "spell"`); `Stamp` is the one stamp point for event doors | `internal/hooks/light_spell.go:72-74`; `spell_effects.go:414, 421`; `spell_help_effects.go:89, 180, 238`; `internal/conditions/caster.go:12` |
| F39 | Client deck: upright 2x6, 5 free cells (4, 5, 9, 10, 11); sideways 4x3, Menu last; tablet 2 x fit; `DOUBLE_TAP_MS 500`, no hold on T taps; acts on `click`; rebuilding while a finger is down loses the tap, so the sideways Menu is patched in place; the side column's fit ignores the deck's 2px rule and 1px borders | `static/js/touchdeck.js:66-98, 166, 247-354`; `static/js/dashboard.js:281-283, 780, 788-792`; `dashboard.css:294, 1478-1483` |
| F40 | `longpress.js` (500 ms, 10 px) keeps the pressed element and cancels the click; attached to inventory tiles, automation chips, quest rows | `static/js/longpress.js:14-60` |
| F41 | Real sideways viewports with Chrome's bars are about 780 to 800 by 304 (a Samsung measured 780x304) | `dashboard.css:2197-2199` |
| F42 | `config.yaml` has no Touch section | `_datafiles/config.yaml` top-level sections |
| F43 | Some shield and heal spells share one condition each (#338) | issue #338 |

**Corrections from plan 3f (2026-11-30, read on master `c774d4c88`; re-read 2026-12-01 on `2c6bb45c3`).** The rows above stand as written; where plan 3f read the code differently:

| Fact | Now |
|---|---|
| F4 | The gates are `gmcp.ButtonPress.go:53-56` (in `pressButtonAs`) and `world.go:1127-1129` |
| F5 | `processInput`'s routing is `world.go:1051-1133`; the order is pager, `OpenReply`, `RouteMenuInput`, the button drop, `RoutePromptInput` |
| F12 | The talk list re-opens at `talk.go:356` and `:370`; a granted offer redraws through `queueRedraw`; a behaviour offer closes the card |
| F14 | `AskMenu`/`AskConfirm` are at `prompt.go:138-165`; the 40 (23 admin, 17 player) still hold |
| Section 6 | `Char.Button.Level` also carries `state` and `room`; the client pages a level's More itself (no Open) |
| D31 | The Map tab's T was live under a prompt (`dashboard.js:844-847`); plan 3f holds it |

**Corrections from plan 3c (2026-12-02, read on master `d0f599ffd`).** Source lines are the plan's own (its facts table S2, S3 and S20 and its "Corrections to the spec's facts and decisions"):

| Fact | Now |
|---|---|
| F34 | Party auto-attack is the character setting `autoattack` (`""` on, `"off"` off; default on), not `Party.AutoAttackers`: `party autoattack on/off` writes it (`internal/usercommands/party.go:468-492`) and `Party.SetAutoAttack` has no caller |
| D11 | Of the six verbs `CommandIsReady` lacks (`command_readiness.go:44-146`), `throw`, `venom-coat` and `cocoon` get availability; `stomp` and `knee` are registered to Kick and `tailsweep` to Trip (`usercommands.go:143-145, 254, 257`), the variant picked by the fight's state, so they get no button of their own |
| D25 | The state order is prompt, pages, dialogue, combat, asleep, free (plan 3f added pages); after owner ruling O1 no prompt opens in a fight, so the old "a prompt opened mid-fight keeps Flee" half is withdrawn |
| Section 5, Cells table, sideways Combat | The last clause now reads "row 5's first cell holds the third contextual slot (P8), and the second stays for a dropped condition (plan 3g)": the build hides `shortcut-1` in a fight and gives its cell to `CellContext3` |
| Section 8, Interim | "typed `flee` still closes a non-modal prompt and runs" held only for a menu question; after O1 the case cannot arise, since no question opens in a fight and a fight drops an open one, typed play included |

## 3. Owner rulings (brainstorm 2026-11-27)

| # | Ruling |
|---|---|
| R1 | One spec for all of step 3, many plans. |
| R2 | Interact is action first (Interact, then what to do, then to whom) when out of combat and not in dialogue; the deck adapts to dialogue and combat. |
| R3 | A quest offer card shows ‹Topics top left (back to the full topic list), then Accept and Leave as options; Leave ends the talk. |
| R4 | The talk list has no Back; Leave is an option after the numbers. |
| R5 | Prompts with choices show them as buttons, with ids issued for that prompt only (spec 2's rule D13 narrowed, not dropped). |
| R6 | Combat (layout X): four special moves in fixed slots, settled when the fight starts, plus two contextual slots ranked by the server. |
| R7 | Buff auto-renew is a real Automation trigger of a new kind, "when this condition ends", queued at the back; triggers must actually work end to end. |
| R8 | Wide decks bring More's groups up to the top level in a fixed order, then fill the rest with contextual buttons. |
| R9 | More is grouped by purpose (Character, Recover, People, Stealth, Help); groupings checked against scenarios. |
| R10 | The three-level limit counts from the button pressed. |
| R11 | Long press on Corpse creates a trigger that looks at and assesses the corpse. |
| R12 | Assist comes forward in combat only when the player's party auto-assist is off. |
| R13 | Anything needing an amount gets no button; the keyboard covers it. |
| R14 | Taunt comes forward when someone else holds your foe. |
| R15 | Hood and Unhood also sit on the lantern's own actions in the equipment panel. |
| R16 | Every command has one home on the deck; shortcuts brought forward for the moment and a panel's own item actions are the only other places; a guard enforces it. Healing spells stay under Cast. |
| R17 | There is no downed state and no dead state: death is a respawn plus penalties. |
| R18 | Levels are fetched when opened; only the top level is pushed. |
| R19 | The sideways phone's side column grows to 5 rows by 3, so it holds the same buttons as upright. |
| R20 | The owner approves this spec's menu mockups directly, as part of the spec review; Malia checks each plan on her S21 (this replaces, for step 3, the roadmap's "Malia approves a menu spec's mockup before the spec is approved"). |
| R21 | Every trigger, whether built in the Automation panel or created by a long press, fires through one queue and one set of server-side gates: it waits while a prompt or menu is open, while the player is asleep, busy, or the command is not ready. One set of helpers, no second path for the new kinds (owner, 2026-11-27). |
| R22 | While asleep, Interact is hidden (its cell empty). Typed play shows a sleeper nothing, and the deck must not let a sleeper read who is in the room. The layout hides the cell, so no provider can leak it (owner, 2026-11-28; plan 3a-2). |
| R23 | No room holds two merchants. Content is fixed rather than building per-merchant shop machinery: Shop acts on the room's one merchant as typing does, and a content guard fails any room whose spawn list holds two shop mobs. The one such room, the Lake & Ladle's common room (5378), gives Sly Tam a cellar of his own (owner, 2026-11-28; plan 3a-2). |

## 4. Decisions taken without asking

Numbered D1 to D40 with no gaps. "Spec 2's D13" means the earlier spec's rule, not this table.

| # | Decision | Why | If wrong |
|---|---|---|---|
| D1 | **Loot** is its own Interact action, shown when a creature corpse you can see passes `LootAllowed` and holds something you may take (F19); one: the tap loots; several: pick. **Corpse** opens Assess and Salvage on creature corpses (pick first when several); its long press is the trigger (R11). Player corpses: Assess only, and looting them is typed (a rare, consequential act) | Looting in 2 taps; one home each; no button that is always refused | Loot inside Corpse |
| D2 | The corpse trigger fires when a creature you were fighting dies in your room, naming that corpse by its id (D16) | "Each corpse you make" | Any corpse here |
| D3 | `Char.Event {kind, name, ref}` (`condition-ended`, `corpse`) goes to every web-client connection (identified as `Client.Display` is), with or without a deck, only when the event happens | Triggers live on the account, so a desktop must fire them too | Deck connections only |
| D4 | "Condition ended" is raised in one place: the prune pass, as `events.ConditionsEnded{UserId, Ended: [{ConditionId, SpellId, Source}]}` (the records' fields copied before `Prune` deletes them). It covers expiry and dispels (a buff that "drops", R7). The death cascade, `DiscardCondition` and family replacement never reach it. `RemoveCondition` gains a reason, and removals by cures, behaviour trees and skills' own ends (track) carry `NoRenew`, which the prune pass leaves out. `Char.Event {condition-ended}` is sent only for a condition that is a dropped buff (D6) or keyed by one of the player's stored triggers, so hidden and secret names never leak (F37) | F36, F37; BAR round 3 | Expiry only, no dispels |
| D5 | A condition records the spell that applied it, `SpellId` (yaml-tagged, saved with the record), set through all four spell doors (F38): `events.Condition`, `Stamp`, `AddConditionMagnitudeBy` and the two `QueueCondition` calls; a Rhetoric renew reads `Source` ("rally", "warcry") | The renew button must know what to cast | A condition to spells table |
| D6 | A **dropped buff** is a per-player, in-memory record: a `ConditionsEnded` condition from a non-harmful spell whose `SpellId` the player knows or whose Rhetoric source the player can use; it stays offered until renewed, `Touch.RenewOfferRounds` rounds pass, death, or logout | Defines the input to 9.1 and 9.2 and to the top-level hash | |
| D7 | Hint's fixed home is More ▸ Help, always. While the player is new (in the tutorial, or below `Touch.HintUntilLevel`) it also comes forward as one shortcut: on an upright phone, Interact's last item; on a sideways phone, a row 5 shortcut cell (P8); on a wide deck, a top-level shortcut cell. Never two shortcuts at once | Newcomers need "what now?" in reach; guard 6 needs one fixed home | Hint only under More ▸ Help |
| D8 | Scan and Track live under Look's long press ("Look around") | Everyone uses them (F33) | In Stealth |
| D9 | Combat contextual ranking: a dropped buff (D6), then Taunt (R14, only when `MoveAvailable(actor, "taunt")`, dimmed by `SpecialMoveReady`), then Assist (R12), then a healing potion carried. A higher rank may take the lowest slot once per fight; otherwise slots do not swap. Companions fighting alone get no Assist (`assist` needs a party) | #779's example first; stability | Reorder |
| D10 | The four combat moves are the first four this character can do (D11) from `Touch.CombatMoveOrder`, settled when the fight starts; a config check refuses a Rhetoric verb in that list (D13); empty cells stay blank. They are **shortcuts** of Attack's long level | R6 without a saved counter; one home | Count each character's use |
| D11 | Move lists use a new availability check, `actions.MoveAvailable(actor, verb)` (body, species, weapon gates), split from readiness (`SpecialMoveReady`, which dims); the six verbs `CommandIsReady` lacks get cases | F22 | |
| D12 | Long press uses `longpress.js` on the deck; while a finger is down, cell updates patch in place instead of rebuilding (as 2c does for Menu) | F39, F40 | |
| D13 | Rhetoric's home is Cast; Attack's list holds the other special moves | R16 | Rhetoric under Attack |
| D14 | Craft's home is Interact, shown at a station; its long press lists this station's recipes. With Walking Chrysalis and no station, one level lists every craftable recipe grouped by discipline (More pages). An enchant sends `craft <recipe>` plus the Target slot when set, else no slot, and typed `craft` resolves it (P14). **Craft's repeat tap never repeats an enchant**: an enchant replaces the item's old enchantment (`internal/usercommands/craft.go:382`), so after an enchant the tap opens the recipe list instead. This moves Craft from the roadmap's More | Crafting needs a station (F28); R10 holds at three levels | Craft under More |
| D15 | Target's Slot kind adds shields (`shield#2`) to the roadmap's rings, weapons, wrists; Target gains a **Person** kind (players and companions you can see), so a heal can aim at an ally | An enchant can need a shield; heals need allies | Roadmap's list |
| D16 | Each corpse gets a serial, `Corpse.Serial`, assigned in `AddCorpse`; the id form `corpse!<serial>` is parsed first in `FindCorpseIndex`, then the viewer's sight applies; a serial not in this room is "not here" | F18: indexes shift | Key on (MobId, UserId, Name, RoundCreated) |
| D17 | Server lines name things by id: `#<mobInstanceId>`, `@<userId>`, items `!<ItemId>:<uuid>`, corpses `corpse!<serial>`; exits and containers by name; shop stock by its full catalogue name with the merchant as `from #<mobId>` (F17) | Names collide and change with sight | |
| D18 | `actions.VisibleHere(viewer, room) Visible` lists creatures, players, items, corpses and containers, each with its sight level (named or shape), from `look`'s light rule and `aimFigures`' hiding rule; each action states the sight it needs (Talk: named only) | F16, F20 | |
| D19 | Duplicate names use `look`'s own form, `guard #1`, numbered as `look`'s room list numbers them (only what the viewer can see, `roomdetails.go:263-307`), never by `room.GetMobDuplicateIndex`, which counts hidden mobs too (`rooms.go:2392-2440`); corpses add their serial's order | F20; plan 3a-1 facts | |
| D20 | Out of combat, Attack's tap attacks only a creature hostile to you, when there is exactly one; otherwise it opens the pick level. In combat the tap opens the moves level (P26) (in combat the pick switches the combat target with `target #<id>`, giving `target` its home); dim when nothing here can be attacked | One tap must not start a fight with a shopkeeper; `target` needs a home | |
| D21 | A single-target spell or an out-of-combat move with no valid target opens one pick level (the creatures and people `VisibleHere` lists, with D20's hostile filter for harmful acts) | R10 holds (schools, spells, target) | |
| D22 | **Last action** is new per-player, in-memory state: the last successful cast (spell, target ref) and the last craft per station (recipe); cleared on logout; a target ref that is no longer here falls back to D21 | F26: nothing stores it | Saved on the character |
| D23 | Cast's tap: a set Target wins, else the last cast's target (D22); with no previous cast the tap opens the long level. A harmful spell (the spell's Harmful axis, `internal/spells/axes.go`) takes that target only if it passes D20's filter (already fighting you or hostile to you); otherwise the tap opens D21's pick. A helpful spell takes any target | One precedence rule; one tap must not start a fight (BAR round 4 C4) | |
| D24 | Combat Interact is an explicit list: Look, Consider, Search, Get, Loot, Corpse (Assess only). Talk, Give, Shop, Bank, Open, Craft, Forage, Steal, Plant and Hint hide in a fight | F15 and the `AllowedInCombat` flags disagree with what is useful; one home each | |
| D25 | State order: prompt, dialogue, combat, asleep, free. A prompt opened mid-fight keeps Flee in its cell (the prompt's choices take the other cells); pressing Flee cancels the prompt first, then flees (P17, superseded by O1: no question is asked in a fight, a command that would ask one is refused, and a question open when a fight starts is dropped (owner, 2026-12-02, O1)); `mode: dead` (F10) dims the deck until respawn | One state at a time; R17; no player is left unable to flee (BAR round 4 C2) | |
| D26 | Asleep: Wake takes the other-exits cell | No spare cell upright; a sleeper needs no exits list | Wake replaces Up |
| D27 | Admin builder prompts get buttons through the same mechanism | One rule | Typed only |
| D28 | A free-text prompt shows the deck greyed with "Type your answer", plus Cancel when the prompt has a leave response; Menu stays live sideways | Today every press is dropped silently | |
| D29 | **Superseded 2026-12-01 by plan 3f C100** (the card's text and deck are both 1 Accept, 2 Topics, 3 Leave; no hidden entry). As written: **Dialogue cards keep today's text for every client** (`1. Accept / 2. Leave`, where Leave returns to the topics): telnet and Mudlet unchanged (roadmap). On the deck: ‹Topics is entry 2 (a `kind: command` button drawn with the back shape, so the client presses it); Accept is entry 1; **Leave** presses a new hidden card entry: `menu.Entry` gains `Hidden bool` (not rendered, not numbered, matched only by its `Id`), the card's constructor in `talk.go` adds `{Id: "farewell", Hidden: true}`, and the card's choose handler ends the talk silently on it. `menu.Confirm` is unchanged. Plan 3f tests the card's telnet text byte for byte | R3 on touch without changing telnet; `LeaveAliases` cannot work on a card (BAR round 3 C1 facts) | Rename the text's entry to Topics (needs the owner to waive the telnet rule) |
| D30 | Screen-reader connections (`Client.Display.screenreader`): every button's `aria-label` carries its full text; a button with a long action has no long press: its tap opens its long level with the tap action added as that level's first item, so no level is added (R10 holds). A long press that runs an action instead of opening a level (the renew trigger, the corpse trigger) becomes a labelled item in the button's level ("Renew this whenever it drops", "Look at and assess every kill"); Corpse already has a level, and a dropped buff's shortcut gets a two-item level (Renew now, Renew whenever it drops) | No one is left without a path (BAR rounds 3 and 4) | |
| D31 | The Map tab per state: free, the T; combat, Flee in the T's first cell and the rest dimmed; dialogue, the T live (a move breaks off the talk, as typing does); prompt, the T dimmed (no question is open in a fight, O1); asleep, the T live (a move wakes and walks, as typing does). The Health tab, opened by the player, always carries buttons to the right of the bars, four rows of two, and the bars narrow to fit: in a fight Flee, the four special attacks and the contextual slots; out of a fight Attack and the special attacks (owner, 2026-12-02, O3: "it is also less confusing if it is just always there, like move buttons on the map. yes to buttons on health panel"; O5: "B, we'll live with the narrower bar"). Health never opens by itself and nothing is remembered per account (O4: "1. no, you should have to open it. real estate is at a premium on a phone"). Sideways the buttons are two rows of four, in a fight or out of one. In a fight the Health card takes the Map's taller card (45% upright, the Map's 156px floor), and out of a fight it keeps 30% and its buttons may scroll (O8: "1 is fine. We should only need it during combat when the buttons are in play") | Every state defined | |
| D32 | A Target of a creature, person or room item clears when the player leaves the room or it is gone; the Target button's label names it | Defined lifetime | Keep across rooms |
| D33 | **Superseded for the inventory and equipment verbs 2026-12-09 by O24** (they get a deck home under More > Character, plan 3b; the panel keeps its own item actions, which R16 already allows). As written: Commands whose home is a panel action (drop, equip, remove, put, use, read, stash, and the rest of the inventory and quest verbs) count as homed under "panel (plan 4x)" in the coverage guard; R16's panel exception already allows panels as places | Step 4 builds the panels; guard 2 must pass at 3g | Give them deck homes now |
| D34 | The roadmap's step 3 row and its plan letters are rewritten in the spec's PR to match section 14 | The roadmap's 3a to 3h name different work | |
| D35 | `Touch` is a new top-level `config.yaml` section with its configs struct (`HintUntilLevel`, `CombatMoveOrder`, `RenewOfferRounds`); `assess`'s 6 rounds move to `Balance` | F42, F24 | Keys under GamePlay |
| D36 | Shop: shown when `MerchantHere`, no `ShopSightRefusal`, and not closed (a sleeping keeper counts); with two merchants each verb names its merchant ("Buy: Ana"); Sell sits in the level's top row (consequential, roadmap fat-finger rule) | F30 | |
| D37 | Sideways sizing: 5 rows at 48px with 8px gaps where they fit, else 44px with 5px gaps; the fit counts the deck's 2px rule and borders (F39). At the real 780x304 viewport 48px is flush and 44px fits with room; below 44px's 260px the column scrolls (no smaller buttons) | F41 | |
| D38 | The upright order (roadmap open question 1, owner 2026-11-19) outranks the fat-finger rule for Attack's place next to the input bar; D20 makes its tap safe | Recorded conflict | |
| D39 | Superseded by R21 and section 10.3: every trigger shares one queue keyed by (trigger id, ref) and one window, `Touch.TriggerWindowRounds` (default 20 rounds, longer than assess's 6 and a typical conviction wait) | F35 | |
| D40 | On reconnect the level chain, the dropped-buff record and the last action are dropped; the client re-sends `Client.Display.deck` before it gets `Char.Buttons` | A zombie reconnect keeps the user record | |

## 5. Deck states and layouts

The server picks one state per player (D25):

1. **Prompt**: choices, no Back; only this prompt question's ids answer (R5, section 6). Free text: D28.
2. **Dialogue**: talk list: numbered topics ([!] and [?] marks, heard ones dimmed), Leave in a fixed cell on every page, More cycling (R4). Card: ‹Topics, Accept, Leave (R3, D29). The words stay in the game text.
3. **Combat**: Flee, four moves (D10), two contextual (D9); Target, Interact (D24), Attack, Cast, More in place.
4. **Asleep**: D26.
5. **Free**: the T and other exits; Target, Interact, Attack, Cast, More; wide decks 9.2.

**Cells.** The client reports its grid (`rows`, `cols`, `reserved`: the cells it owns, such as sideways Menu); every Button carries its `cell`; blanks are absent cells.

| Grid | Free | Combat |
|---|---|---|
| Upright 2x6 | row 1: Up, North, Down, other exits, Target, Interact; row 2: West, South, East, Attack, Cast, More | Flee and four moves fill five of the T's six cells; the sixth T cell and the other-exits cell hold the two contextual slots (7 cells: Flee, 4 moves, 2 contextual) |
| Sideways 5x3 (R19) | rows 1 and 2: the T; row 3: other exits, Target, Interact; row 4: Attack, Cast, More; row 5: two shortcut cells (Hint while new, a dropped buff) and Menu | Flee and four moves fill five of the T's six cells; the sixth T cell and the other-exits cell hold the two contextual slots; row 5's first cell holds the third contextual slot (P8), and the second stays for a dropped condition (plan 3g) |
| Tablet 2 x fit | the upright cells, then More's groups (9.2) | the upright combat cells, then More's groups in the same cells as free (P9), then contextual cells |

Levels own every cell but the reserved ones; More sits in the last cell the level owns (on sideways, row 5 column 2).

## 6. Protocol (plan 3a)

**Who gets what.** `Client.Display` gains `deck: {rows, cols, reserved, touch}`, stored per connection, re-sent on any shape change. `Char.Buttons` and `Char.Button.Level` go only to connections that reported a deck; `Char.Event` to every web-client connection (D3); telnet, Mudlet and the AI port get nothing new, and the watcher skips them.

**Server to client**
- `Char.Buttons {state, top: [Button], reset}`. `Button = {id, cell, label, aria, icon, kind, home, dim, long, opens, longOpens}`. `kind`: move, command, other-exits, back, more. `home`: `fixed` or `shortcut` (R16). `opens`: a tap opens a level; `long`: the ◢ mark; `longOpens`: the long press opens a level (else it runs an action). `reset` true sends the client to the top level (used after a stale press).
- `Char.Button.Level {seq, parent, back, items, more, stay}` answers an Open, echoing its `seq`.
- `Char.Event {kind, name, ref}` (D3).

**Client to server**
- `Char.Button.Open {id, seq, long}`: open a level (a tap on an `opens` button, a long press on a `longOpens` one, Back, More). On the MainWorker list.
- `Char.Button.Press {id, long}`: run a button. A short press resolves to the typed line and queues it (F4); a long press runs the long action (a trigger, section 10).

**Ids**
- Opaque (`b` + 8 hex), per player, in `internal/buttons`.
- **Top level, free and combat states**: the five fixed buttons (Target, Interact, Attack, Cast, More) have role ids that stay for the session and resolve their line at press time with the press-time object check; movement keeps its own ids (F3). **Every shortcut cell's content has its own id**, naming its provider and object (a renew of one buff, Taunt, Assist, one potion, Cancel, Wake, Hint, one combat move); when a cell's content changes, its id changes, and a press on the old id is refused as stale, never run as the new content (roadmap: "the server refuses a stale tap"; BAR round 4 C1). The watcher hashes content without ids; unchanged decks send nothing.
- **Presses skip player aliases.** A line resolved from a button runs with `CmdButton` set, and `TryCommand` passes `ExpandAliases` no player-alias lookup for it (system aliases such as `n` still expand, `internal/actions/aliases.go:23-37`), so a player's alias named like a button's verb never runs from a tap; triggers and ticks keep aliases (BAR round 4 C2 facts).
- **Dialogue and prompt states**: every id is issued for one menu or one prompt question and names it; an id is never reused for another menu or question, even when the answer's text is the same ("1" on the topic list and "1" on the card get different ids). The server reads the menu or question from the id at receipt, so a late tap on a topic can never accept a card (BAR round 3 C3).
- **Levels**: each item's id is bound to the one object it names (mob instance id, user id, item uuid, corpse serial, exit or container name, recipe, spell) and to the room. At press time the server checks the object is still here and visible at the sight the action needs; if not, the press is stale. A level expires as a whole only on a room change, a state change, or another Open. A press in a `stay` level answers with a fresh Level of the same parent.
  - *Amended 2026-12-05 (owner ruling, "After a kill: Do what it does now: The press runs as the same button would now, like your stale-repeat ruling: Spike sends the cast and the game says \"You have no target.\" Changes spec section 6 for all levels."):* a press on an item of a level a state change expired, in the same room, finds the item with the same key in that level as it builds now and runs it as it is now (its press-time object check included); if the level no longer has that item, or the button it hangs from is not on the deck in the new state (asleep there is no Interact), the press is stale as before. A room change, another Open, and an expiry in the level's own state (a reset, a new deck) still make its ids stale. Under a prompt such an id still reads as stale (plan 3f C88).
- **Back** rebuilds its parent from the stored descriptor with current data.
- **Dialogue and prompts, the check**: the id is bound to the menu or question object it was issued for (not a counter, BAR round 3 C2 facts). `events.Input` gains a reference to that object, set by a `CommandFlagged` variant; `processInput` drops a press whose object is not the one now open, before `RouteMenuInput` (so a "1" never runs as a command, F5, and never answers a later question). Prompt presses pass both prompt gates (F4) only on that match. Opening or closing a menu, and a prompt asking a new question, queue a per-user "buttons changed" event (F13 sends nothing between levels); plan 3f names the exact hook points (section 15).
- **Stale**: `refusal.StaleButton`, then `Char.Buttons {reset: true}`.

**Client behaviour** (guard 8 tests each row)

| Moment | Client does |
|---|---|
| Open sent | the button shows pressed; one Open outstanding (a second is ignored) |
| No Level within 2 s | back to the top level; a later Level whose `seq` does not match is dropped |
| Level arrives (matching `seq`) | replaces the deck |
| Any deck replacement (Level in, back to top, reset, state change) | a 500 ms hold on every cell |
| `Char.Buttons` while a level is open | the level stays unless `reset` or the state changed |
| Item pressed | back to the top level, unless the level is `stay` |
| Long press on a button without `long` | a tap |
| Input queue full | Open, Back, More, Menu live; Press refused (spec 2c) |
| Finger down during an update | cells patch in place (D12) |

**Cost.** Per player per round, for deck connections only: the state, `SpecialMoveReady`, four `MoveAvailable` checks, the dropped-buff record, a party and companion scan, a carried-potion scan, Hint eligibility, and a `VisibleHere` scan for Attack's dim (D20). Guard 9 measures it against the `Room.Info` watcher's check (F7): it fails if the build allocates more than twice what the check does (count or bytes per op), or takes more than four times its time (owner 2026-11-28).

## 7. Menus by button

Each tree is at most three levels from its button (R10). Back sits top left and names where it goes, except the prompt, the talk list and the card (‹Topics). More sits in the level's last owned cell. Items keep fixed cells as far as the data allows.

### 7.1 Interact (plan 3a)

| Action | Shown when (free state) | Combat (D24) | Tap | Level or long press |
|---|---|---|---|---|
| Look | always | yes | the room | long: what is here, and Look around (Scan, Track) |
| Talk | an NPC you see clearly | no | one: `talk #<id>` | several: pick |
| Consider (the button reads "Cons" so it fits one line; the aria says Consider, owner 2026-11-30) | a creature you can see | yes | one: at once | several: pick |
| Search | always | yes | `search` | |
| Get | items you can see on the floor | yes | one: takes it | several: pick (`stay`), and All |
| Loot | D1 | yes | one: loots | several: pick |
| Corpse | a corpse you can see | yes (Assess only) | opens Assess, Salvage | long: the corpse trigger (R11) |
| Open | a locked exit or container | no | your key, or Pick lock | several: pick |
| Give | an NPC or player you can see | no | pick an item | then whom, always shown, labelled "Give <item> to <name>" (an item is handed over only by that labelled press) |
| Shop | D36 | no | List, Buy, Sell, Appraise | Buy, Sell: pick the item (one each, R13) |
| Bank / Storage | IsBank / IsStorage | no | opens Balance (Storage: the list) | amounts typed |
| Craft | D14 | no | repeats the last craft here (D22); none: opens the recipes | long: the recipes |
| Forage | a foraging biome, off cooldown | no | `forage` | |
| Steal / Plant | Skullduggery 1 and a target | no | pick a target | Plant: then the item |
| Hint | D7 | no | `hint` | |

2026-12-18, #1044: with one corpse or one lock, Corpse or Open shows its only action in its place (never a lone Defuse), and with no recipe to pick Craft shows Disenchant. A room's one other exit takes the Other exits button's place. Rule and rulings: the 3b spec, section 4.

### 7.2 Attack (plan 3c)
Tap: D20. Long press: the special moves this character can do (`MoveAvailable`), not Rhetoric (D13), dimmed while `special-move` cools; a move out of combat with no target: D21. The same level holds **Break off** (`break`, in a fight) and **Cancel** (`cancel`, while casting, crafting or salvaging), their fixed homes; Cancel also comes forward as a shortcut cell while the player is acting.

2026-12-04, O16: Break off and the `break` command are removed; Cancel stays.

### 7.3 Cast (plan 3e)
Tap: D23. Long press: the five schools and Rhetoric (actionspec rows with `Skill: skills.Rhetoric` that have a command), then what the player knows; dimmed through `ActionReadiness`, except conjure spells, dimmed by the `conjure` cooldown (F21). Targets: D21, D23.

### 7.4 Target (plan 3d)
A new, harmless, server-side selection, never the combat `target` command (F25), with its own typed command, `aim <thing>` and `aim clear` (plan 3d checks the name is free; the server resolves Target's buttons through it like any command). Kinds: Item, Slot, Room, Creature, Person (D15); then what you can see (D18). Clears per D32. Slot lists rings, weapons, wrists and shields you wear, only when there is more than one.

*Amended 2026-12-06 (owner rulings G1 to G7 of `2026-12-06-touch-target-selector-design.md`):* the Target button is dropped and no `aim` command is added; its cell stays empty until plan 3b. Plan 3d instead builds one target selector that every button uses (a tap acts on the default target, a long press lists the rest, as Conviction Spike does). D15 and D32 are withdrawn with it, D23's "a set Target wins" is withdrawn, and an enchant button names its slot when the player wears several candidates (D14, P14; the slot pick is that spec's section 4.3).

### 7.5 More (plan 3b)

| Group | Holds (each only when it applies) |
|---|---|
| Character | Status, Skills, Cooldowns, Mutations, Achievements, Kill stats, Bounties; and (O24) item interaction: what you carry and wear, with their actions |
| Recover | posture by position: standing, Rest; sitting, Sleep and Stand; prone, Stand; Eat or drink (your food and drink); Quaff (your potions); dropped buffs to renew (shortcuts, D6) |
| People | Party list, Invite (players you see), Accept (when invited), Leave party, Auto-assist on or off, Follow (lists), Unfollow, Assist, Companions and Pets, Who's online |
| Stealth | Sneak, Shadow (rank 3; lists), Hood or Unhood (shown with Skullduggery 1 or a hooded lantern) |
| Help | Hint (always; also a shortcut while new, D7), Help, Tutorial (while in it) |

On a wide deck More holds only the groups not brought up, and goes when all are.

**O24 (owner, 2026-12-09):** "I thought I was ok with it just being in the panel, but after playing a bit, we probably need some item interaction in the main tray. I kind of like nesting it under Character and just making it part of that menu. We can put quite a bit under that character menu tbh. 3b is a good place for it." Item interaction (the inventory and equipment verbs D33 homed in panel 4b: drop, equip, remove, put, use, read, stash, inventory) gets its deck home under More > Character, built in plan 3b; `internal/buttons/coverage.yaml` moves those rows from `panel: "4b"` to that home in the same plan. The Inventory and Equipment panel keeps its own item actions (R16's panel exception). Plan 3b settles the levels: More > Character > an item > its action is four presses from More, against R10's three-level limit (on a wide deck, where Character is a top-level button, it is three).

**Coverage.** Plan 3a's first task writes the coverage table (guard 2): every registered player verb and its subcommand forms, with its home, "panel (plan 4x)" (D33), "typed only: reason", or "pending plan 3x". Typed only already decided: mail and inbox, say and the channels, whisper and reply (Comms replies by tap in plan 4a counts as their panel), emote, title, setdesc, password, pvp, alias and macros, guild, bug, report, suggest, petition, sort, print, amounts (R13), `loot pass`, looting a player corpse (D1), quit, suicide (removed 2026-12-04, O23), deletecharacter, set, save, and the admin commands.

## 8. Dialogue and prompts (plan 3f)
Built by plan 3f (`docs/superpowers/plans/completed/2026-11-30-touch-command-bar-3f-dialogue-prompts.md`, its decisions C1 to C46 and later, and the owner's five rulings of 2026-11-30).

- **Three choice states**, drawn from `Char.Buttons.top` and never from a level (no Open): prompt, pages (a state between prompt and dialogue, C1) and dialogue. The choices replace the T on the deck in all three. Each choice's `cell` is its place in the list from 1; a `kind: back` choice (the card's Topics) takes the first cell, which is otherwise empty, so the numbers never move when a card opens. Entries marked `pin` (a menu's Leave, the card's Leave) sit right after the last choice when the list fits, and in the cell before More on every page when it does not (guard 4). The client pages the list with the same page split as a level, and More cycles.
- **Labels** (owner ruling 1, 2026-11-30): a card shows Accept, Topics and Leave as words; a pinned Leave keeps its word (C41); every other choice shows its number, then a space and the marker its text line prints (`1 [!]`, `2 [?]`, `3 [*]`, `4 [x]`, read as the text's `1. [!] ...`; plan 3f C104, owner 2026-12-01, replacing the first build's `!1` signs after Malia found "The numbers and ! are flipped in order from the text menu"); aria always carries the words (D30). A heard topic is dim and still presses (C5).
- **Cards** (R3; plan 3f C100, owner 2026-12-01, superseding D29 and C12): every client reads the card as three entries, `1. Accept`, `2. Topics`, `3. Leave`, and the deck draws the same entries with the same words: one set of words, no deck-only copy. The owner asked "Are we creating a second set of dialogue to maintain instead of using a single data structure that holds both the dialogue AND the button options text?" and approved the change ("yes, make all three changes"). Topics (`Confirm`'s `no`) returns to the list and carries `menu.Entry.Back`, so the deck draws it in Back's heavy edge with a corner ‹ ("‹Topics" is one character more than a cell line holds); Back is structure, not a second word. Leave is the menu's own `Leave`, which ends the talk on every client. `menu.Entry` has no `Hidden` or `DeckLabel` field. The text changes from 3f's first build: three entries, and the `NoEnter` footer (below).
- **Leave says so** (plan 3f C102, owner 2026-12-01: "There is also no feedback when you press leave"): Leave on the talk list or a card, typed or tapped, prints "You end your talk with <name>." (`menu.InterruptLine` for `CloseLeft`).
- **Enter** (owner ruling 5): Enter only turns pages. A talk list and both cards are `NoEnter`: Enter answers nothing there, and leaving takes Leave. Their footer reads "Type a number." (a telnet change the owner approved). Prompt menus keep Enter for their default.
- **Free text** (D28, C13; owner ruling 2): the deck greys with "Type your answer" (`Top.note`). Greyed means the buttons the player had before the question stay in their cells, each one greyed and unpressable, Menu still live, and the note sits in the empty cells after the last button (plan 3f C103, owner 2026-12-01; the first build showed an empty grid). No Cancel: no free-text question carries a leave response.
- **The pager's stop** (#976, owner 2026-11-30; C14): Next (an empty line) and Stop (`q`), with "Page N of M" as the note. Any other press ends the paging as a typed line does. One table in `internal/pager` (`StopWords`) holds the words, so the telnet line and the buttons say the same: "Page 1 of 3: Enter Next, q Stop" (plan 3f C101, owner 2026-12-01; supersedes the wording of C71 and C99 only).
- **A talk's answer paging** (owner ruling 4, option A): pages break only inside the NPC's answer; the topic list (heading, entries, footer) is never split: it sits under the last answer page when it fits the room left, else starts a page of its own; a list taller than a page pages between whole entries. A game menu's text travels with its keep-together units (`menu.RenderParts`, `events.Message.Units`) and the one cutter (`pager.Cut`) keeps them; a card's entries and footer are one unit, so its choices never split (C98). While the page showing the list's first entry is still ahead the stop line reads "q Topics" and `q` shows that page (C86); the deck shows Next and Topics. Before a card the stop line reads "q Choose" and the deck's button reads Choose (C71; the word is the owner's, C99, since "Choices" split as "Choic-" "es" in a 6-letter cell; the line's wording is C101's). After `q` cuts a list short on its own pages, the next Enter shows the list again, once (C87). Pages follow the real screen with no 10-row floor (`pager.MinScreenRows`), so a sideways phone (9 rows) gets pages of 7 whose first row stays on screen.
- **A fight** (owner ruling 3): a fight closes an open talk ("You break off your talk with X as the fight begins") and the deck shows the combat state at once; a talk button still on screen is refused as stale.
- **Binding** (P29; C6 to C10): every choice id is issued by `buttons.IssueMenu` for one owner (the open game menu, the question's menu object or the free-text question itself, or the page stop now showing), and re-issued only when the owner changes. A press carries its owner in `events.Input.Owner`; `processInput` refuses a press whose owner is no longer open before any routing, so a late tap never answers a later question or pages a later reply. A press sends what typing would (C7), so every existing rule runs unchanged.
- **Re-sending** (C11): the deck goes again after every input and on `MenuChanged`; a new set of choices holds the deck 500 ms and a choice press waits for it (C19, C20).
- **The Map tab** (D31, C15): under a prompt its T holds; while pages wait or a talk is open it stays live.
- **Interim (P24, C16):** P17's prompt half waits for plan 3c's Flee: a prompt opened in a fight shows its choices and the Map tab's T held until then; typed `flee` still closes a non-modal prompt and runs. Superseded by O1 (plan 3c): no question is asked in a fight, a command that would ask one is refused, and a question open when a fight starts is dropped (owner, 2026-12-02, O1).
- The playtest harness reads no card text (plan 3f E50); its goals are prose, and the one text change (the `NoEnter` footer) is read by no harness code.

## 9. Contextual buttons

### 9.1 Combat (plan 3c)
D9's ranking, in the cells section 5 gives.

### 9.2 Wide decks (plan 3b)
After the phone's cells, in free and combat states: Character, Recover, People, Stealth, Help (R8), then contextual cells (free: dropped buffs, Hint while new; combat: D9 beyond the phone's).

## 10. Automation (plan 3g)

### 10.1 Buff renew
A dropped buff (D6) shows as a shortcut: tap renews it now on the player (`cast <SpellId> self`, or the Rhetoric command); a renew never takes a set Target or a last target, and the trigger stores no target. Long press creates `{Name: "Renew <buff>", Source: condition-ended, Key: <condition id>, ThenCmds: <the renew line>, QueueMode: "back"}`, shown in Automation like any trigger (R7). The client fires it on `Char.Event {condition-ended}` with that id. #338: a shared condition renews the spell that made the trigger.

### 10.2 The corpse trigger
Long press on Corpse creates `{Name: "Look at and assess corpses", Source: corpse, ThenCmds: "look $1;assess $1", QueueMode: "back"}` (R11, D2); `$1` is the event's `ref` (the client's existing placeholder, F35).

### 10.3 One trigger path for every trigger (R21; plan 3g fixes this first)
- **One client runner, one queue.** Text triggers (every `QueueMode`, including today's fire-now `""`), condition-ended and corpse triggers all enqueue through `enqueueTriggerAction` into `actionQueue`; nothing sends a trigger's command any other way. The queue is keyed by (trigger id, ref) for every trigger (a text trigger's ref is empty), sends every `;` command one at a time, and its staleness window is one config value (`Touch.TriggerWindowRounds`) counted from reaching the head. Fire-now keeps its meaning as "front of the queue", not "bypass the gates".
- **One server gate.** `Char.Action.Try` is the only door. It calls one helper, `actions.AutomationReadiness(user, cmd)`, which returns Deferred while a prompt or game menu is open, while asleep, while acting or busy, or while `ActionReadiness(cmd)` (F24) is Deferred, and Rejected as `ActionReadiness` does. The existing "menu open" check in `gmcp.CharOp.go` moves into this helper. Ticks use the same door.
- **An end-to-end check** on a real server and the web client: a text trigger fires; a back-queued trigger fires when its cooldown frees; two kills in one round give two look and assess pairs; a renew waiting a full cooldown fires; none fires into an open prompt, a talk menu, or a sleeper, and each fires once the gate opens.
- `assess` is gated in `ActionReadiness` on its cooldown (moved to `config.yaml`, D35).
- `Source` and `Key` are server-owned: `Char.Automation.Set` clears them on create and `SetTrigger` copies them from the stored record on update; the long-press path is the only one that sets them; both are added to `GMCPAutomation_Trigger` for display. A sourced trigger keeps an empty pattern, so it never fires on text.
- Creation is keyed on (Source, Key): a second long press says "That is already set" and creates nothing; at the cap, the limit's refusal. Removed in Automation like any trigger.

### 10.4 Hood in the equipment panel
The lantern's actions gain Hood or Unhood (R15).

## 11. Guards

Each with a can-fail case, in CI:
1. **Round trip** (extends `button_roundtrip_test.go`). Fixtures: an NPC room, a fight with two foes, a forge, a Walking Chrysalis enchanter, a caster with no last cast, a shop with two merchants, a bank, two same-stem corpses with one removed, a player corpse, a talk list of 14 topics, a card, a two-question prompt, a party, a thief, a forage biome, a storage room, an asleep player, a three-item floor pressed twice in a `stay` level. Command buttons: each line passes `isKnownCommandLine` and resolves to the object the button showed (D17). Dialogue and prompt buttons: each resolves against the menu or prompt question that issued it, and a question-1 press is refused at question 2.
2. **Coverage**: section 7.5's table, run where modules load, with every module on; subcommand forms count separately; a "pending plan 3x" line passes only until that plan merges.
3. **Data lists**: every spell has exactly one school from the five; every recipe a discipline and a station some room carries; `Touch.CombatMoveOrder` holds no Rhetoric verb.
4. **Menu shape**: at most three levels from any button (the Walking Chrysalis and screen-reader fixtures included); Back and More placement per section 7; the same item in the same cell when one creature is added or removed; paging keeps Leave's cell.
5. **Sight**: a hidden creature, one in the dark, a sneaking and a shadowing player, a hidden exit, an unseen item, a merchant in the dark, and an NPC seen as a shape (no Talk) each yield no button.
6. **One home** (R16): each command function, after alias expansion, is reachable under exactly one top-level `fixed` button's tree (leaves of one tree may repeat it); `shortcut` is accepted only from the closed list of shortcut providers (combat moves, contextual slots, dropped buffs, Hint, Wake, Cancel).
7. **Touch targets**: the size matrix plus 800x304 and 780x304 sideways (D37), counting the rule and borders; generated labels: the server sends a short label that fits its cell at the client's text size (two lines, then an ellipsis, full text in `aria`), and a data-wide check covers every spell, recipe, item and NPC name.
8. **Client behaviour** (jstests): every row of section 6's table, plus tap, long press, stale reset, the keyboard rule and the combat default.
9. **Cost**: no `Char.Buttons` across idle rounds; in a fixture fight at most one send per change of state or dim, bounded per ten rounds; the per-round build allocates (count and bytes) at most twice the `Room.Info` check and takes at most four times its time (owner 2026-11-28; section 6).

## 12. Scenarios checked

Taps from the top deck: new player (Look 2, Talk 2, Hint 2 while new); exploring (T 1, Look 2, Search 2, Scan 4); fight (1); after the fight (Loot 2, Assess 3, Salvage 3, Rest 3, re-cast 1); hurt (Quaff 4, Eat 4); shopping (List 3, Buy 4, Sell 4, Appraise 4); bank (Balance 3); crafting (2, recipes 3); foraging (2); quest hand-in (Talk 2, the number, Accept); give (3); party (Invite 4, Follow 4, Assist 1 when shown); thief (Sneak 3, Pick lock 3, Steal 3); pets (4); progress (3); dark room; asleep (Wake 1). BAR also walked: a sleeping shopkeeper, a player merchant, same-named NPCs, a talk menu when combat starts, a prompt mid-level, moving rooms with a level open, a creature leaving, the keyboard open, the Map tab in each state, a tablet, a screen reader, reconnects, telnet and the AI port.

## 13. Roadmap changes in this spec
Craft moves from More to Interact (D14); Target's Slot adds shields and a Person kind (D15); a Target clears when you leave the room (D32; roadmap: "saved until changed"); the sideways column may use 44px buttons with 5px gaps (D37; roadmap: 48px with 8px); on the sideways column More sits in the last cell a level owns, beside Menu (section 5; roadmap: bottom right); the mockup gate (R20); the plan letters (D34). The roadmap's other rules stand, including telnet unchanged (D29).

## 14. Plans

| Plan | Builds | Malia sees |
|---|---|---|
| 3a | Protocol (section 6), the deck report, `VisibleHere` (D18), corpse serials (D16), Interact (7.1), the client's server buttons, levels, the 5x3 sideways column (R19, D37), the coverage table; guards 1, 2, 4 to 9 | Interact, upright and sideways |
| 3b | More (7.5), wide decks (9.2), Hint (D7), Look around (D8) | More and the tablet |
| 3c | Attack (7.2), `MoveAvailable` (D11), the combat state (D9, D10), Health's buttons and the Map per state (D31). Built: `superpowers/plans/completed/2026-12-02-touch-command-bar-3c-attack-combat.md`, with the owner's rulings O1 to O8 of 2026-12-02 as that plan's "Owner rulings recorded" quotes them: "no questions should pop up midfight. We should disable or drop out of anything that does that like password/picklock/guild/etc." (O1); "yes, that is fine" (O2); "it is also less confusing if it is just always there, like move buttons on the map. yes to buttons on health panel" (O3); "1. no, you should have to open it. real estate is at a premium on a phone" (O4); "B, we'll live with the narrower bar" (O5); "plain is good" (O6); "What do you mean by \"moves\"? Are you talking about moving OR ... special attacks" (O7); "1 is fine. We should only need it during combat when the buttons are in play" (O8) | Fighting by touch |
| 3d | Target (7.4, D15, D32). Amended 2026-12-06: one target selector for every button, `2026-12-06-touch-target-selector-design.md` | Picking a target |
| 3e | Cast (7.3), last action (D22); guard 3 | Casting by touch |
| 3f | Dialogue and prompts (section 8), the menu generation, the card alias (D29), the pager's stop (#976) | Talking and answering |
| 3g | Triggers end to end (10.3), `ConditionsEnded` (D4), `SpellId` (D5), dropped buffs (D6), `Char.Event`, the two sources, Hood in the panel (10.4) | Auto-renew and the corpse trigger |

Order: 3a, 3f, 3c, 3e, 3d, 3b, 3g. The owner may reorder.

## 15. What each plan must settle (from BAR round 3)

These are mechanisms, not design choices; each plan's facts table and review settle them against the code. Where the spec already decides, the decision is stated.

| # | Plan | Must settle |
|---|---|---|
| P1 | 3a | `stay` refresh: the fresh Level is built after the queued command has run and carries the parent's `seq` |
| P2 | 3a | A state change clears the client's outstanding Open; each Level carries `state` and room, and the client drops a mismatch; the server sends `reset` whenever it expires a level the client may show (room change by follow, flee, summon, respawn) |
| P3 | 3a | The 2 s timeout clears the outstanding `seq`; any press other than the pending one cancels the Open |
| P4 | 3a | Back from a parent that no longer applies answers `reset`; Back from the first level is client-local |
| P5 | 3a | Paging is `kind: page`, a client-side split of one full item list (pages are not levels); Back from page N goes to the parent level |
| P6 | 3a | Dimmed buttons press and are refused as typed (roadmap), except under `mode: dead`, where the client ignores presses |
| P7 | 3a | A grid change (rotation) sends the client to the top and the server rebuilds for the new grid |
| P8 | 3a | Sideways row 5 is the phone's shortcut row: Hint while new moves there from Interact (D7 "never both" holds), a dropped buff shows there, and in combat it takes the contextual overflow and never repeats a slot |
| P9 | 3b | On a tablet the groups stay in combat; when More goes, its cell stays blank |
| P10 | 3b | Wake's fixed home is Recover's posture row when asleep; D26's cell is its shortcut |
| P11 | 3a | Level items carry `home`; guard 6 ignores `shortcut` items wherever they sit; the Map tab and Health's Y render the same top-level ids and are walked by the guards |
| P12 | 3a | The coverage table homes or types `lock`, `disenchant` (Craft's level at a circle), `ask`, `defuse`, `fine`, `payfine`, `sethome`, `share`, `show`, `offer`, `stow`, `gearup`, `keyring`, `afk`, `track stop` and every other registered verb |
| P13 | 3a | A Container row in Interact (look in, get from, with `stay`) or typed only with a reason |
| P14 | 3a | Craft sends `craft <recipe>` plus the Target slot when set, else no slot, and typed `craft` resolves (it auto-picks one fitting item, `enchant_slot.go:30-43`) |
| P15 | 3a, 3e | `corpse!<serial>` is parsed in `FindRaiseCorpse` and before salvage's inventory match; D21 offers corpses for corpse-target spells |
| P16 | 3a | Shop with a sleeping keeper is shown, and the verb wakes the keeper (D36) |
| P17 | 3c, 3f | A prompt opened mid-fight: its choices take the non-Flee cells and Flee stays; pressing Flee cancels the prompt first. Superseded by O1: no question is asked in a fight, a command that would ask one is refused, and a question open when a fight starts is dropped (owner, 2026-12-02, O1) |
| P18 | 3a | The deck report carries characters per cell line so the server can shorten labels; the client ellipsizes as the fallback; the data check covers player, composite and `guard #1` labels |
| P19 | 3a | Guard 9's number: at most 3 sends per 10 fight rounds in the fixture; per-round "busy" is left out of the top-level dim |
| P20 | 3a | Guard 1 runs every button's line in its fixture and asserts success where the fixture says it should; guard 2's pending lines name a plan file and fail once it sits in `plans/completed/` |
| P21 | 3g | Rally and warcry renewed out of combat; a stacked condition with one instance ending; a backgrounded phone; a desktop player firing (not creating) sourced triggers: each gets its stated result in the plan |
| P22 | 3g | `SetTrigger` clears `Pattern` when `Source` is set |
| P23 | 3g | The corpse trigger fires from `AddCorpse` for creature corpses only; Assess dims when already assessed (`WasAssessedBy`) |
| P24 | all | Each plan states what its interim shows for buttons whose data arrives in a later plan (Hint and Look around before 3b, the corpse trigger before 3g, dropped buffs before 3g, Taunt before 3e) |
| P25 | 3a | Open is gated on a key or Skullduggery 1; Hood shows only with a worn hooded lantern; Bank's tap runs `bank`; Track is bare (`track <noun>` and `track stop` typed); Appraise picks an item; a pet's item runs `pet <name>` within three levels |
| P26 | 3c | In combat with one foe, Attack's tap opens the moves level |
| P27 | 3c | D9's ties: several dropped buffs in the order they dropped; the "lowest slot" is contextual 2; Flee sits in the T's first cell on the deck too |
| P29 | 3f | Prompt presses bind to the question's menu object, not the question (`AskMenu` reuses the question for the same heading and builds a new menu each time) |
| P30 | 3g | `Char.Event {corpse}`'s `name` follows the viewer's sight (a shape reads "a corpse"), so the event never names what the player cannot make out |
| P28 | 3a | Guard additions: rotation, an item crossing a page boundary, a blinded player, a corpse below full sight, container contents, an invisible creature, the late-Level and state-change races; the finger-down patch is device-checked on #834 |

## 16. Questions for the owner
- **Q1** (answered by default in D29 unless the owner says otherwise): keep the card's text for telnet, with the deck's Leave as a hidden card entry.