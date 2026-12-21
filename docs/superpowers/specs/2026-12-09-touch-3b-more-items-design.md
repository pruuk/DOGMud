# Touch slice 3b: More, Items, Companions and wide decks (plans 3b-0 to 3b-3)

Issue: #779 (touch arc, command bar). Status: approved by the owner with its mockups,
2026-12-09 ("spec and the mockup lgtm"), with the item sanity check of section 6a.
Builds on spec 3 (`2026-11-27-touch-command-bar-design.md`, sections 7.5 and 9.2, D7, D8,
D26, P9, P10, O24), which it amends where marked. One spec, four plans, each its own PR with
Malia's device check (owner 2026-12-09: "One spec, multiple plans").

## What a player gets

- **Plan 3b-0 (slice 0):** at a storage room, Storage puts any item in and takes any item
  out, one per tap. While asleep, a Wake button sits where the other exits were; awake and
  still seated or lying down, Stand is there instead. A new character in The Void sees one
  exit, **start**, and taking it begins the game (typed `start` still works).
- **Plan 3b-1:** More opens. Companions (each companion: look, auto-assist, dismiss),
  Recover (rest, sleep, stand, wake, eat, drink, quaff), People (party, follow, assist,
  who's online), Stealth (sneak, shadow, hood) and Help (hint, help, tutorial). Anyone
  with an active quest gets Hint as a shortcut. Holding Look offers Scout (was Look around, owner 2026-12-12): Scan and
  Track.
- **Plan 3b-2** (three plans since 2026-12-19: 3b-2a Character, 3b-2b item groundwork,
  3b-2c Items)**:** More gains Character (status, skills, cooldowns, mutations, kill stats,
  bounties, leaderboard). **Items** takes the empty Target cell on the deck itself:
  everything worn and carried, bandolier and component bag included, in one list, each
  with what can be done to it where it is.
- **Plan 3b-3:** on a tablet, More's six groups come up to the top row in a fixed order;
  More shrinks as they do and goes when all are up.

## Facts verified against source (2026-12-09, master `72a13bc39`)

| # | Fact | Source |
|---|---|---|
| F1 | The coverage table lists every registered player command (174 rows: 52 with a built home, 37 pending plan 3b, 13 pending a step 4 panel, 72 typed only) and its guard checks rows against the registry, plugin and AI companion commands | `internal/buttons/coverage.yaml`; `internal/guards/touch_coverage_guard_test.go:44-60, 106-150` |
| F2 | The guard knows touch plans `3a-2`, `3b` to `3g`; a pending row fails once its plan's file is in `plans/completed` (file name holding `touch-command-bar-<plan without dash>`); `touchPlansBuilt` lists the plans whose rows must be built | `touch_coverage_guard_test.go:36, 88-100, 140, 202` |
| F3 | The guard keys a row by verb or a listed subcommand form; `storage` has one row ("Interact > Storage > List"), so `storage add` and `storage remove` have none | `coverage.yaml:343`; guard `:106-150` |
| F4 | Eight providers make buttons today: Attack, Cast, Flee, four move slots, three contextual slots, Acting, Interact, Stand. None fills More | `internal/usercommands/touch_*.go` `init` (`touch_attack.go:30`, `touch_cast.go:34`, `touch_combat.go:24-26`, `touch_combat_context.go:27-29`, `touch_interact.go:20`, `touch_stand.go:18`) |
| F5 | More is a fixed role with a cell: upright row 2 column 6, sideways row 4 column 3. A wide deck (2 rows, more than 6 columns) uses the upright places for its first six columns | `internal/buttons/layout.go:69-77, 103-160` |
| F6 | The special moves on Attack come from one list, `actions.PlayerMoves` (fire, bash, trip, kick, grapple, pounce, maul, rake, gore, throttle, drain, throw, venom-coat, cocoon). Knee and stomp are what kick does from a clinch or on a downed foe; tailsweep is trip with a tail | `internal/usercommands/touch_attack.go:101-130`; `internal/actions/combat_kick.go:64, 196`; `combat_trip.go:63` |
| F7 | Storage: bare `storage` lists slots (name and count); `storage add <item>` and `storage remove <item>` move one by default; `all` and a leading number are amounts; `storage remove N` alone takes from slot N, counted in `GetSlots` order at that moment (#308). `storage add` looks in the pack, then the component bag (`storageFindAddable`). Interact's Storage level offers List (`storage`) and Stow only | `internal/usercommands/storage.go:35-90, 277-280, 352-367`; `touch_interact_trade.go:168-175` |
| F8 | Stand shows in the stand cell (other exits' place) while the player sits or lies prone or supine out of a fight; in a fight Flee's cell is Stand while down (O15). `rest` is `sit` | `touch_stand.go:30-55`; `usercommands.go:236-237` |
| F9 | A sleeping player is woken by the dispatcher before any command but `sit` and `rest`; bare `wake` then does nothing more. `wake` is a shortcut kind with no provider, and the client leaves that cell empty while asleep | `usercommands.go:56-67`; `wake.go:15-32`; `layout.go:86-94`; `touchdeck.js:1035` |
| F10 | The Void (room -1) has one exit, `drift`, back to room -1. `start` runs only in room -1. A typed word that names a known exit becomes `go <exit>` before any command is looked up, so an exit named `start` would take the typed `start` | `_datafiles/world/dogmud/rooms/shadow_realm/-1.yaml`; `start.go:25`; `usercommands.go:413-418` |
| F11 | A character holds items in four places: `Items` (the pack), `PotionItems` (a worn bandolier's contents), `ComponentItems` (a worn component bag's contents), `Equipment` (worn slots, extra arms included). Components route into a worn bag and potions and throwables into a worn bandolier on their own | `internal/characters/character.go:143-147`; `inventory.go:231-245`; `worn.go` |
| F12 | `get X from bandolier` and `get X from bag` take one item out; `get all bandolier` and `get all bag` take all; a potion taken out of a preserving bandolier can rot, and the player is told | `get.go:138-170, 321-360`; `bandolier.go:319` |
| F13 | `put` puts into a container in the room, not one the player carries | `put.go:19-40` |
| F14 | No player can get a pet: nothing assigns `Character.Pet`, and no shop stocks one (no `pettype` in the world data) | `grep` over `internal`, `modules`, `_datafiles/world/dogmud` |
| F15 | `companion` lists companions; `companion <name>` shows one; `companion <name> assist on/off`; `companion <name> name <nickname>`; `dismiss <name>` | `companion.go:39-44`; `dismiss.go:50` |
| F16 | Interact > Give is item first: Give, the item, the person (three levels). Its item list is the pack only (`tkCarried`), as are Plant, Sell, Appraise and Offer | `touch_targets.go:214-236, 875-890, 1190-1196` |
| F17 | Look's long press opens what is here and the room's nouns (3n) | `touch_interact.go:156-172` |
| F17a | The Target role keeps its cell (upright row 1 column 5, sideways row 3 column 2) with no provider; "the cell stays blank until plan 3b gives it away without a layout change" | `internal/buttons/layout.go:69, 138, 154`; `internal/buttons/context.md:181-186`; spec 3 section 7.4 amendment |
| F17b | Five coverage rows (`companion`, `companions`, `dismiss`, `pet`, `pets`) name "More > People > Companions and Pets", plan `3b`; `start` reads typed, "account creation only" | `coverage.yaml:66, 83, 105, 234, 239, 332-333` |
| F18 | There is no `Touch.HintUntilLevel` setting (D7 names it), and DOGMud characters have no level: no level field on `Character`, none in the 110 local saves. A total newcomer gets The Awakening's newcomer flag at start, which gates newbie-only talk and never clears; the Coulee's first quest is 31, Find Your Footing | `grep` over `internal/configs`, `_datafiles/config.yaml`, `internal/characters/character.go`, `_datafiles/world/dogmud/users/*.yaml`; `start.go:281-286`; `quests/31-find_your_footing.yaml` |
| F19 | What each item verb reaches (pack, bandolier, bag, worn): pack only for drop, stash, plant, use, read, offer, trash, equip; worn only for remove; sell reaches pack, bandolier and bag; give reaches the bandolier only for an NPC topic | Table in section 3.2, traced verb by verb into `internal/actions` |

## Owner rulings (2026-12-09, quoted)

From the touch audit (the coverage table shown on the companion page):

- "knee and stomp are conditional kick actions (if you're grappling in the clinch and if
  the opponent is on the ground, you get those actions when you kick). We don't need
  separate buttons for those."
- "gearup is just wear all, isn't it? keyring is not a common command, nor is trash. Thos
  can all stay out."
- "We should have buttons for storage and stand (conditional, when it makes sense)."
- "Ask can stay out since it is only for an AI companion we'll never enable."
- "alias and macros should get built when we do the automation panel, but not be a
  seperate button."
- "quit already has a button at the top of the web client ("Leave Game")."
- "Start should just be made the name of the exit in that first newbie room. Drift doesn't
  do anything and that is the current name of the exit."
- "only stand and storage interaction needs to come in (maybe not in this slice, but it
  could be done as a slice 0)"
- "The only other time I could see stand button being needed is if the player did
  rest/sleep and they are done resting/sleeping"
- On the exit (A: rename it and make it run the start command; B: a Start button): "A, the
  rest looks good, the previous slice breakdown looked fine too. One spec, multiple plans"

On Items and Companions:

- On three layouts for items (A: in Character's list; B: Character > Items, a fourth level;
  C: Items as its own group): "C seems fine"
- On what an item's level offers (A: every action that works for it, R16 amended; B: only
  the actions homed in Items): "A is fine. throw is only for the grenades, but they are
  basically offensive potions. only needs to be lit if you have a valid grenade-style
  potion available AND the cooldown is available AND you have a valid target to chuck it
  at"
- On when Hint comes forward (characters have no level, F18): "hint is useful for anyone
  that has an active quest"
- On the empty Target cell (A: Items; B: Companions; C: blank): "A"
- On item buttons: "The problem I see here is that the item names are long. Why not reuse
  the icons and smaller labels we already have in the equipment/inv panel? (we should also
  do this for the shop and storage buttons tbh)"; then, on A (icon, small name, count
  badge) or B (icon and badge only, as the panel): "A"
- On duplicates in Items (A: stack like `inventory`, Interact's carried lists too; B: one
  button per item): "A"
- "The component bag needs to be included. You might want to take potions out and give
  them to a friend or sell them. When we get to companions, I'd probably rather have them
  be a button on the same level as character. I interact with them a lot. That can wait
  for 3b-1, however. Listing the items all in one list is fine. I don't think we actually
  have any pets in game that a player can get, only companions." (F14 confirms it.)

## 1. Plan 3b-0 (slice 0)

### 1.1 Storage, both ways

Interact > Storage (shown in a storage room, as now) offers List, Stow, **Put in** and
**Take out**.

- **Take out** opens the player's storage slots, one button per slot, labelled with the
  item and its count ("Iron Ore ×12"). Each button is bound to the stored item, never to
  its slot number: slot numbers are positions in `GetSlots` at that moment (F7), so a late
  press after an earlier slot emptied would take a different item. The press-time check
  (B31) refuses a button whose item is no longer stored, and the plan picks the line that
  names the item exactly (a name form `storage remove` matches, tested against two stored
  items with alike names). A tap takes one. The level redraws with the new count; an
  emptied slot goes.
- **Put in** opens what `storage add` reaches: the pack, then the component bag (F7,
  `storageFindAddable`), stacked as Items stacks (section 3.1). A tap stores one.
- No amounts (R13). "Take all of these" is not offered in this slice.

### 1.1a Item buttons: the panel's icon, a small name, a count

Every deck button that stands for an item looks alike (owner 2026-12-09, option A, asked
after "Why not reuse the icons and smaller labels we already have in the equipment/inv
panel? (we should also do this for the shop and storage buttons tbh)"): the inventory
panel's icon, the item's name in small type under it, cut to the cell by
`buttons.ShortLabel`, and an "×N" badge on a stack. The screen reader reads the full name,
the count and the place. This applies to Storage (Put in, Take out), Interact's Shop
lists, Interact's carried lists (Give, Plant, Sell, Appraise, Offer) and Items (3b-2).

- **One icon choice.** The icon is the one the panel draws: `itemIconURL` (the painted
  set, `static/js/item-icon-map.js`), else the outline glyph `itemIconSVG` by type
  (`item-icons.js`). The deck calls those same functions; the server names the item for
  them in a new button field, `item` (name, type, subtype, count), the fields the panel's
  `Char.Inventory` items already carry. No second icon table.
- **Why a name, not the icon alone:** real items share icons. Run through the panel's own
  resolver, Conviction Draught and Stamina Tonic both draw `small_red_potion`, Bitter
  Thistle and Veilbloom Petal `herb_sprig`, Windfall Fruit, Wild Grapes and Trail Rations
  `cheese_sandwich`. The panel gets by on mouse hover, which a touch screen lacks.
- **One stacking rule.** The panel stacks by name and charges
  (`webclient-pure.html:1632-1646`), `inventory` by `items.SameStack` with spoiled apart.
  The helper of 3.1 becomes the only rule: the server sends the panel its stacks, or the
  stack key, so the panel, the deck and `inventory` agree. This plan builds the helper,
  since Put in and Take out are its first users.

### 1.2 Wake and Stand

- **Wake** fills the stand cell (other exits' place, D26) while the player is asleep. It
  sends `wake`, which the dispatcher turns into waking (F9), and `wake` then gets the player
  up as `stand` does (owner 2026-12-14: "Wake also stands going the other direction"; typed
  play the same). Its fixed home, More > Recover's
  posture row (P10), comes with 3b-1; until then this shortcut is its only button, and the
  coverage row says so.
- **Stand** stays as built (F8). Asleep, Wake wins the cell; awake and still seated or down,
  Stand shows. This covers resting and sleeping, the owner's two cases.
- **One posture helper:** which of Rest, Sleep, Stand and Wake apply at a position is one
  function (`postureRow`, plan 3b-1b); the stand cell shows its getting-up entry (Wake or
  Stand), Recover's posture row shows them all, so the two never disagree.
- The client stops blanking that cell while asleep (`touchdeck.js:1035`, "asleep it is
  Wake's (3b)").

### 1.3 The Void's exit is "start"

The exit `drift` is renamed `start` and stays the room's only exit. Taking it, typed or by
its button, runs the start command; typed `start` therefore keeps working although the
exit is now found first (F10). The mechanism is the narrow one: the move code, taking an
exit named `start` in room -1, calls `Start` instead of moving the player. No general
exit-to-command registry is added for one case. The room's idle messages and its help
text are read for "drift" and the typed start in the same pass.

### 1.4 The coverage table

Rows change per the rulings:
- `knee`, `stomp`, `tailsweep` keep their homes under Kick and Trip, with the owner's words;
- `gearup`, `keyring`, `trash` are typed only, quoting "Thos can all stay out";
- `ask` quotes its ruling; `alias` and `macros` move to `panel: "4e"`; `quit` names the
  Leave Game button;
- `start` gets its home, The Void's `start` exit (built, 3b-0);
- new rows `storage add` and `storage remove`, home Interact > Storage (built, 3b-0);
- `wake` gains its shortcut (built, 3b-0) and its home in Recover (3b-1);
- `companion`, `companions`, `dismiss` move to "More > Companions" (3b-1); `pet` and `pets`
  become typed only, since no player can get a pet (F14, the owner's words), F17b.

The guard's plan list gains `3b-0` to `3b-3` and drops `3b`; every remaining `3b` row names
its plan.

## 2. Plan 3b-1: More, without Character and Items (built as plans 3b-1a and 3b-1b, owner 2026-12-12)

More opens a level of groups, each shown only when it has something (spec 3 section 7.5).
Character and Items arrive in 3b-2; until then More's level is these five, and the plan's
interim note says so (P24).

| Group | Holds |
|---|---|
| Companions | each companion you have, by name; a companion opens Look (`companion <name>`), Auto-assist on or off, Dismiss, which asks first, as typed `dismiss` does (owner 2026-12-12). Renaming takes free text and stays typed. Shown only with a companion |
| Recover | the posture row by position (standing: Rest, Sleep, where Sleep sits you down first and then puts you to sleep (owner 2026-12-14, "A", typed play the same); sitting: Sleep, Stand; prone or supine: Stand; asleep: Wake, P10; asleep, Eat or drink and Quaff stay when carried (a tap wakes you first, as typing does; owner 2026-12-12, "A")), from the one posture helper (1.2); Eat or drink (your food and drink); Quaff (your potions, bandolier first, F19); dropped buffs to renew (spec 3 7.5 and D6; their fixed home, with the shortcut beside it, as spec 3 has them) |
| People | Party list, Invite (players you see), Accept (when invited), Leave party, Auto-assist on or off, Follow (lists), Unfollow, Assist, Who's online |
| Stealth | Sneak, Shadow (rank 3; lists), Hood or Unhood (Skullduggery 1 or a hooded lantern) |
| Help | Hint (always), Help, ~~Tutorial (while in it)~~ (the `tutorial` command was removed, owner 2026-12-12: "I'd just remove the command entirely") |

- **Hint's shortcut (D7, amended):** Hint comes forward while the player is in the
  tutorial (D7, unchanged) or has an active quest (owner 2026-12-09: "hint is useful for
  anyone that has an active quest"). D7's "below `Touch.HintUntilLevel`" could not work, as
  characters have no level (F18): it and the setting are dropped, and D35's `Touch` section
  loses `HintUntilLevel` (amended). "An active quest" is exactly when a bare `hint` answers
  one: `GetFocusQuestId` returns any quest still in progress and not secret, the last one
  touched first (`quests.go:555-580`; `hint.go:21-55`). That test moves into one helper
  that `Hint` and the shortcut both call, and this one definition is used wherever the
  spec says when Hint comes forward. Upright, the shortcut is Interact's last item;
  sideways, a row 5 shortcut cell; on a wide deck, a top-level cell (section 4, D7); never
  two shortcuts at once. Hint's fixed home stays More > Help. D7's "in the tutorial" is
  read as "no quest yet" (`GetFocusQuestId() == 0`), since a total newcomer has no quest
  until they take one (plan 3b-1a).
- **Asleep (R22 applied to More):** R22 hides Interact while asleep so the deck never shows
  a sleeper who is in the room. More stays, since Wake's fixed home is Recover (P10), so
  the rule moves to More's level: asleep, it holds only Character, Recover and Help.
  Companions, People and Stealth are built from who is here, so they are hidden. The
  Items cell stays while asleep but offers no Throw (its lit state reads the room). Like R22, the layout decides it
  from the asleep state, not each provider, and the same applies to wide decks' groups
  (section 4).
- **Scout (D8, labelled "Look around" until owner 2026-12-12):** Look's long level (F17) gains Scout, which opens Scan and
  Track. Three levels from Interact.
- **Companions beside Character** amends spec 3's group list (R9) and 9.2's order.

**Amended 2026-12-12 after the first hands-on of plan 3b-1a** (owner rulings, plan 3b-1a's
amendment M1 to M3; this note overrides the Help row and the Hint lines above where they
differ):

- **M1, Hint leaves Interact** ("hint maybe shouldn't be nested under interact anyways. It
  really isn't interaction with the world"). Awake upright there is no Hint outside More.
  Awake sideways, Hint keeps row 5's first cell. Asleep, on every grid, Hint takes Interact's
  place ("I would just have it replace the interact button"), under the same rule as the
  shortcut (an active quest or none taken yet, never in The Void), by the mechanism that
  brings Wake into the other-exits place. Plan 4c moves Hint's home to the quest panel.
- **M2, More's level** is Character, Companions, Recover, People, Stealth, Hint, Help. The
  Help group is gone: Hint is one button that runs `hint`, and Help is its own button. Both
  show in a fight and asleep (they read no room), so asleep More holds Character, Recover,
  Hint and Help.
- **M3, Help** works as Interact's Look does: a tap runs `help` (the index); a long press
  opens one button per category typed `help` lists, in the index's order, then Skills. A
  category with no help page of its own opens its topics on a tap; one with a page (such as Combat
  or Skills) runs `help <category>` on a tap and opens its topics, minus its own name, on a long
  press (owner 2026-12-12). A topic runs `help <topic>`. Admin topics and topics with
  no help page are left out. **The nesting exception:** a topic is one level deeper than the
  nesting rule allows (More, Help's categories, a category's topics); the owner: "We'll be
  breaking our nesting levels rule, but I think it is ok to have this exception".

**Amended 2026-12-12, brainstorming plan 3b-1b** (owner rulings, quoted; they settle
section 7's 3b-1 questions and override the Companions and People rows above where they
differ):

- **The split:** "Split". Plan 3b-1b builds Recover and Companions (the player's own
  state); plan 3b-1c builds People. Each is its own PR.
- **Companions out of the room:** "List all". Every companion the player has is listed,
  wherever it is: `companion <name>`, its auto-assist toggle and `dismiss` read the
  player's own list, not the room (`companion.go`, `dismiss.go:52-95`). Asleep, Companions
  stays hidden (the asleep rule above, unchanged).
- **Recover's renew:** dropped buffs to renew arrive with slice 3g, which builds the buff
  renew (touch roadmap, slice 3g); plan 3b-1b's interim note says so.
- **Follow's list** (plan 3b-1c): "Players and creatures": everyone the player can see in
  the room, as typed `follow` accepts (`AimBySight`, `FindByNameSeenBy`).
- **A Followers toggle** (plan 3b-1c): a new rule, chosen by the owner over a one-time
  button: off makes everyone following the player stop and refuses anyone who tries to
  follow until it is on again. It is a `set` setting beside the existing on/off ones
  (`set.go:35-65`), `set followers on|off`, not a new `follow` form (owner 2026-12-12:
  "how is this different than 'set'"). People shows "Followers: on/off".
- **The party commands the spec did not list** (plan 3b-1c): "All of them": Decline
  beside Accept (when invited); Split gold when the party pool holds gold; for the leader,
  Kick and Promote (each lists the members), Loot rule (its three choices) and Disband.
- **Plan 3b-1c is built as two plans** (2026-12-18): 3b-1c-2, the player's own side, and
  3b-1c-3, the leader's tools and Split gold for any member. On the buttons Auto-assist
  reads "Auto: on" and Followers reads "Fol: on" (owner 2026-12-18), since the full words
  lose their on or off at six characters a line.
- **Party has its own menu** (owner 2026-12-18, "B sounds good"): More's level is
  Character, Companions, Recover, Party, People, Stealth, Hint, Help. Party holds every
  party button; People keeps Follow, Unfollow, Assist, Who's online and Followers.
  **Disband asks first**, typed too (owner 2026-12-18, "yes, it should").
- **The party and fights** (owner 2026-12-19, "while anyone is fighting"): Kick, Promote,
  Loot and Disband wait until nobody in the party fights, and Leave until your own fight
  ends, typed or tapped. A companion's fight counts as its owner's.

## 3. Plan 3b-2: Character and Items

### 3.1 The groups

- **Character:** Status, Skills, Cooldowns, Mutations, Kill stats, Bounties, Leaderboard.
  Each tap runs its screen. Achievements has no button (owner 2026-12-19: "Why not just
  leave this command off? Do we have a command to show the leaderboard? That would work
  better anyways"); `achievements` stays typed.
- **Items has its own cell** (owner 2026-12-09, option A): the Target role's cell (F17a;
  upright row 1 column 5, sideways row 3 column 2) becomes Items, "given away without a
  layout change" as spec 3 planned. The role is renamed for what it holds; Items is not
  also in More (R16). Before 3b-2 ships the cell stays blank, as now.
- **Items:** one list, in place order: worn, bandolier, component bag, pack. A button's
  label is the item; its spoken label adds where it is ("Healing Salve, in your
  bandolier"). An item opens its actions (two levels from the cell: the item, the action).
  The list pages with More, as every level does.
- **Identical items stack** (owner 2026-12-09, option A), as typed `inventory` stacks them:
  one button per stack, labelled with its count ("Veilbloom Petal ×97"), grouped by
  `items.SameStack` with spoiled and fresh potions apart (`inventory.go:196-283`). The
  grouping moves into one helper that `inventory` and the deck both call; no second copy.
  A stack's actions act on one item a tap (R13). Interact's Give, Plant, Sell, Appraise and
  Offer item lists stack the same way, so every carried list on the deck agrees. A real
  save (character 10) shows why: 97 Veilbloom Petals and 82 Ironbark Shavings in the pack,
  40 Bitter Thistle in the bag, 24 Flashbangs in the bandolier.

### 3.2 What each place's items can do

**What each verb reaches today** (F19; traced verb by verb into `internal/actions`, the
three load-bearing rows re-read by hand):

| Verb | Pack | Bandolier | Component bag | Worn | Evidence |
|---|---|---|---|---|---|
| drop, stash, plant, use, read, offer, trash | yes | no | no | no | `actions/drop.go:23`; `stash.go:23`; `actions/plant.go:87`; `use.go:71`; `read.go:29`; `offer.go:57`; `modules/cleanup/cleanup.go:69` |
| equip (wear, wield, hold) | yes | no | no | no | `equip.go:94-99`; `actions/remove_equip.go:62-67` |
| remove | no | no | no | yes, every slot | `actions/remove_equip.go:163` (`FindOnBody`) |
| give | yes | only when an NPC's topic asks for it; a player, a pet or any other give is pack only, on purpose | no | no | `give.go:621-661` |
| sell | yes | yes (a preserved potion is refused) | yes | no | `actions/sell.go:457-465`; `sell_quote.go:82` |
| quaff | second | first | no | no | `actions/drink.go:228-237` |
| eat, drink | yes | yes | no | no | `actions/food.go:151-163` |
| throw | first | yes | no | no | `throw.go:48-54` |
| appraise, look at | yes | yes | appraise yes; look by name no | yes | `appraise.go:59-64`; `look.go:356` |
| salvage | yes | yes | no | refused ("remove that first") | `salvage.go:40-65, 254-259` (by `@` handle or pile ref too, since plan 3b-2b; #1030) |
| get X from bandolier / bag | (the destination) | yes | yes | no | `get.go:321-383`; one item, straight to the pack; a preserved potion can rot and the player is told |

The deck's own item lists today read the pack only for Give, Plant and Offer, as those
commands do. Sell and Appraise did too (F16) until plan 3b-2b.

**Proposed actions by place** (an item shows only the actions that work for it):

| Place | Actions |
|---|---|
| Worn | Remove, Look at |
| Bandolier | Quaff or Eat or Drink (by kind), Throw (a throwable), Salvage (a salvageable item), Look at, Take out (`get <ref> from bandolier`) |
| Component bag | Look at, Take out (`get <ref> from bag`); in a storage room, Store |
| Pack | Wear or Wield (by kind, both `equip`), Use, Read, Quaff or Eat or Drink, Throw, Salvage, Look at, Drop, Stash; in a storage room, Store |

**Amended 2026-12-21 (plan 3b-2c):**

- **Empty-handed Inv** (owner 2026-12-21): when a player wears and carries no listable
  item (`holdsHeldItem`, zero allocations so Guard 9's budget holds), the cell shows
  **Inv** (`Opens: false`) and tapping it runs `inventory` rather than opening an empty menu.
- **Store** (owner 2026-12-21: "When you are in a bank, stowing the item is an option we
  should have"): in a storage room (awake only, per R22), a pack or component bag item that
  `storage add` takes also offers Store, which sends Put in's line (`storage add <ref>`),
  one a tap. Quest gear and a hot stolen item get none, as Put in lists none (`storageTakes`).
- **An item always opens its actions**, even when it has only one (owner 2026-12-21, asked
  as "Always open" or "Act at once": "Always open"). The roll-up rule of section 4 (#1044)
  does not reach Items' list: every item button behaves alike, and a mis-tap moves nothing.
- **The same item in two places is one button** (owner 2026-12-21, "One button"), stacked
  across places as Give's and Sell's lists stack it: "Trail Tonic, 3 of them, the first in
  your bandolier". It sits where its first copies are, in list order (bandolier, bag,
  pack); worn items stay one button each. Its actions are every action that works on any
  copy: an action shows when its own reach includes a place the stack sits in, and each
  press is checked by the command's own finder (Take out goes grey when the bandolier and
  the bag hold none, even if the pack does; Drop when the pack holds none). With copies in
  both the bandolier and the bag, Take out names the bandolier, the first in list order
  (a plan decision).
- **Look at reaches the component bag too** (owner 2026-12-21, "Add it"): `look` finds a
  bag item by its handle or pile ref (`Character.FindItem`), so every listed item has Look
  at. The paragraph below about the bag getting only Take out is superseded.
- **A menu that runs out goes back one step** (owner 2026-12-21, "Back one step"): when
  an item's last copy goes (Remove, Wear, Wield, Drop, etc.), the deck lands on the Items
  list, or the top when nothing is left; a use spent on a two-use item keeps its menu. One
  rule for every staying menu (`buttons.RefreshStay`), not Items' own.
- "Hold" is dropped (a plan decision): `equip` says "wear" for the Wearable subtype and
  "wield" for anything else it takes, and the buttons use the command's own word.
- Read shows on the Readable type only (a plan decision; 31 of the world's items), though
  typed `read` shows any item's description: every item has one, so Read would sit on every
  pack item. Look at shows the same text. `read` on a carried item fires no quest trigger
  (`read.go` notifies a room feature only when nothing carried matches), so nothing a quest
  waits for is lost.

Look at and Salvage are added under option A because they work on the item wherever it
reaches with no one else involved. The component bag gets only Take out: look by name does
not reach it and salvage does not. Left out on purpose, each needing someone or something
in the room: Give (a person, a fourth level, R10), Sell and Appraise (a merchant; Interact >
Shop), Offer (a merchant; Interact > Shop > Offer), Plant (a mark). Those keep their Interact homes.

Sell's and Appraise's item lists in Interact widen to the bandolier and the bag (Appraise
since plan 3b-2b), because `sell` and `appraise` already
reach them (F19); a preserved potion still meets `sell`'s own refusal. Giving a bandolier
potion to a friend is Take out, then Interact > Give: `give` stays pack only for players, as
it is now.

**One reach per verb:** which places a verb's deck list reads is stated once in
`usercommands`, as `actions.CarriedThrowables` already does for Throw and `itemReach` (plan
3b-2b) for the rest, and each list (Items, Recover's Quaff and Eat, Interact's Sell, Storage's Put
in) reads that statement. A guard test drives each verb's real command against an item in
each place the statement names, so the statement cannot drift from the command (the drift
F16 found).

**An item's level offers every action that works for it where it sits** (owner
2026-12-09, option A: "A is fine"). **R16 is amended:** Items' item levels count as "a
panel's own item actions", so Quaff, Eat, Drink and Throw may show there as well as at
their homes (More > Recover; Attack's moves; Interact > Look; Interact > Corpse > Salvage).
The one-home guard learns the exception for Items' item levels and a closed list of verbs:
quaff, eat, drink, throw, look, salvage. Any other verb homed elsewhere (Give, Sell) on an
Items level still fails the guard. Amended 2026-12-21 (plan 3b-2c): two more entries, each
by its form and no wider. Take out's `get <ref> from bandolier` or `from bag` (Interact's
Get takes from the floor and a room's containers; a bare `get` on an Items level still
fails), and Store's `storage add` (storage's list and Take out stay Interact's alone).

**Throw is lit only when it can land** (owner 2026-12-09: "throw is only for the grenades,
but they are basically offensive potions. only needs to be lit if you have a valid
grenade-style potion available AND the cooldown is available AND you have a valid target to
chuck it at"): a throwable carried (pack or bandolier), the shared special-move cooldown
ready, and a creature in the room for the blast to hit (`stageThrowTargets`, the
targets the command stages; out of a fight, plan 3b-2b, someone here the player can make out; in a
fight, a creature fighting you or one you see clearly; so a lit Throw never gives away a
hidden creature). Otherwise it is dim. This applies to Attack's Throw as built too
(never dim for want of a target until plan 3b-2b). One helper, `throwCanLand`, says whether
a throw can land; Attack's Throw and Items' Throw both call it.

**Quest gear in Items** (owner 2026-12-19, option A): Drop, Stash and Salvage are left off
a quest-given item's actions on the deck, since it fades when it leaves you. The typed
commands are unchanged. Asking Yes or No first instead stays possible later.

### 3.3 Coverage

O24's rows move from `panel: "4b"` to Items: drop, equip, remove, use, read, stash,
inventory. **O24 amended for `put`:** it stays `panel: "4b"`. `put` puts into a container
in the room (F13), not something the player carries, so it has no place in Items.

## 4. Plan 3b-3: wide decks

After the phone's six columns, a wide deck's free and combat states place More's groups in
a fixed order: Character, Companions, Recover, Party, People, Stealth, Help (R8, amended by
Companions; Items already has its own cell), each only when it has something. More holds only the groups not
brought up, and goes when all are (its cell stays blank, P9). The groups stay in a fight
(P9). Remaining cells take the contextual buttons (free: dropped buffs, Hint under the
helper of section 2; combat: D9 beyond the phone's). Asleep, only the groups section 2
allows come up.

**Two-item menus fold up (owner 2026-12-12):** "any of the menus that only has 2 nested
buttons under it should probably just get flattened out into the level above with 2 buttons
instead of 1." On a wide deck, a group that holds two items shows those two in the level
above in its place, rather than one button that opens them.

**One-option menus roll up (owner 2026-12-14 and 2026-12-18, #1044), on every deck:** a menu
that only groups actions and holds one is replaced by it, "and continue to roll up if it is the
only option"; a middle menu that is the only choice is skipped. A menu that asks who or what
stays, even with one choice: "Each is a real decision". Any menu this spec adds follows the
rule. Plan: `docs/superpowers/plans/completed/2026-12-18-touch-roll-up-menus.md`.

## 5. Mockups

Every level these plans add gets a mockup the owner approves as part of this spec's review
(spec 3 R20, which replaced the roadmap's Malia gate for step 3; Malia checks each plan on
her S21): every level, Back and More, at the S21 (360 x 800) upright and sideways, in the
brass look of spec 3's approved mockups, with real labels from the game data (a real
loadout for Items, a real companion, a storage room's real slots).

## 6. Guards and tests

- Guard 2 (coverage) with the new plan ids and the rows of 1.4.
- The Void, by behaviour: typed `start`, `go start` and the exit's button each run Start
  exactly once in room -1 and leave the player where Start puts them; an exit named
  `start` in any other room only moves.
- Wake and Stand: the stand cell over asleep, asleep in a fight, sitting, prone, supine
  and standing (Wake, Stand or nothing, from the posture helper); the client shows the
  cell while asleep.
- Storage: Take out after an earlier slot emptied takes the item its button named, or is
  refused (B31); Put in lists the pack and the bag.
- Asleep (R22 on More): a sight-guard fixture renders More's level and every group it
  allows while asleep, on a phone and a wide deck, and finds no list built from the room.
- The one-home guard (R16) learns its exception (Items' item levels, the closed verb list);
  can-fail cases put Give on an Items level and a second home elsewhere, and both fail.
- One reach per verb (3.2): the guard test that drives each verb's command at each place.
- Hint: one helper decides "an active quest"; a test drives `hint` and the shortcut through
  it with a quest in progress, finished, secret, none, and in the tutorial.
- Throw: lit and dim cases for each of the three conditions, through the one helper, on
  Attack and in Items.
- Wide decks (3b-3): a layout table at each column count from 7 up, free and combat:
  the group order, empty groups skipped, what More still holds, More's blank cell when
  all are up, and the asleep set.
- Each provider's walk tests as in 3a-2 to 3e: the level a tap opens, each item's line, the
  press-time check (B31) that refuses a stale item, the screen reader's labels.
- The round-build cost guard (guard 9) measures each new provider; Items reads four pools
  per round only while its level is open, never on the top deck.

## 6a. Existing item behaviour: what changes, and the sanity check

The owner approved the spec and mockups on one condition (2026-12-09): "since we're
changing existing inv/item behavior, we should do a quick sanity check on common item
interactions. I'm very much in favor of unifying the code into common helpers, but let's
do our due diligence."

**What changes for anyone not on the touch deck** (read from source, 2026-12-09):

| Change | Today | After | Plan |
|---|---|---|---|
| The panel's stacking | Stacks by name and charges (`webclient-pure.html:1632-1646`); a stack's menu acts on its first item's handle | Stacks by `items.SameStack`, the rule `inventory` and storage slots already use (`inventory.go:231, 304, 361`; `users/storage.go:93, 116`). It also splits quest copies, enchanted items, preserved potions and renamed items from plain ones | 3b-0 |
| `inventory`'s grouping | Three copies of one loop: pack and bandolier compare spoiled too, the component bag does not | One helper, taking "how to tell spoiled" (none for the bag); the text stays byte for byte | 3b-0 |
| The Void's exit | `drift` (goes nowhere) | `start`, which runs Start | 3b-0 |
| Attack's Throw on the deck | Never dim for want of a target | Dim with nobody you know of to hit (owner ruling; section 3.2 has the rule) | 3b-2b |
| `salvage @<handle>` or a pile ref | Every item refused (#1030) | Works from the pack and the bandolier, as by name. No page sends it yet | 3b-2b |
| `get @<handle>` or a pile ref `from bandolier` or `from bag` | "You aren't carrying" it | Takes that copy | 3b-2b |
| The panel's Look on a carried item | "You look at the Trail Ration backpack:" | "You look at the Trail Ration in your backpack:", as by name | 3b-2b |
| Typed dismiss with two companions of one name and no live creature | dismiss 2.<name> removed the first record (both have instance id 0) | It removes the record its name found (owner 2026-12-12: "yes, this fix is needed") | 3b-1b |
| dismiss asks first | It acted at once | It asks a yes/no question that says what happens to the companion's gear; Yes dismisses, No or Enter keeps it; typed and on the buttons alike (owner 2026-12-12: "dismiss also destroys any gear on that companion, so we need to be cautious. B", then "Both ask") | 3b-1b |
| dismiss in a fight | Allowed | Refused, "You can't do that while fighting.", as no question can open in a fight (owner 2026-12-12: "Not in a fight") | 3b-1b |
| party disband asks first | It acted at once | It asks Yes or No; No or Enter keeps the party; typed and on the buttons alike (owner 2026-12-18) | 3b-1c-3 |
| party kick, promote, loot (a change) and disband while anyone in the party fights | Allowed | Refused, typed or tapped (owner 2026-12-19: "while anyone is fighting") | 3b-1c-3 |
| party leave during your own fight | Allowed | Refused, typed or tapped (owner 2026-12-19) | 3b-1c-3 |
| `bounty list` and `bounty show` | A table about 100 columns wide, with ids and round numbers | A block per bounty in words, at every width (owner 2026-12-19, "1A"). Staff keep the table as `bounty list --all` and their own `bounty show` | 3b-2a |
| `bounty list <faction>` | The faction's id only | Its id or its name | 3b-2a |

Everything else in this spec adds buttons that send the typed commands as they are; no
other command's own behaviour changes.

**The panel's stacking change is also a fix.** Today a bought and a quest-given copy of an
item with the same name share one panel tile, and its menu acts on whichever is first. A
Drop can then take the quest copy, which fades (#940), while the bought copy stays. With
`SameStack` they are two tiles. The plan's test shows this with a real quest item.

**Sanity check, run for each plan before merge** (each line typed, and through the panel's
menu where the panel offers it):

1. `inventory` before and after: a golden test captures today's output for a loaded
   character (pack stacks, a spoiled potion beside fresh ones, the component bag, a quest
   copy beside a bought one, a charged item) before the helper lands, and must match
   after it.
2. `get` from the floor, and `get <item> from bandolier` / `from bag`; `drop`, `stash`;
   `give` to a player; `buy` and `sell` at a shop; `storage add` and `storage remove`
   (by name and by slot number); `equip` and `remove`; `quaff`, `eat`, `drink`; `throw`
   in a fight. Each checks where the item ends up and that the right copy moved (a quest
   copy beside a bought one; an enchanted copy beside a plain one).
3. The panel: the four tabs' tiles and counts for the same character, and each tile's menu
   acting on the copy its tile shows.

A playtest goal file walks lines 2 and 3 in game once per plan; the owner's hands-on test
then covers what a player sees (feedback rule: a hands-on test before merge).

## 7. What each plan must settle

- 3b-0: the exact line Take out sends to name one stored item (1.1); Take out's label when a
  slot's name is long.
- ~~3b-1: Companions' level when a companion is out of the room; Follow's list~~: answered
  2026-12-12 (section 2's second amendment). The interim for Character and Items: More
  has no Character group until 3b-2 (plans 3b-1b and 3b-1c's interim notes).
- 3b-2: a quest item's actions (#940: quest gear fades when it leaves you); anything past
  what the typed commands already say goes to the owner first.
- 3b-3: a deck too narrow for all seven groups: which come up first (R8's order).

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| Plan ids `3b-0` to `3b-3`, slice 0 named `3b-0` | The guard keys plans by id and file name (F2); a bare `0` would read as no plan | Rename; the guard's list changes with it |
| Storage gets Put in as well as Take out | Stow moves crafting materials only (F7); without Put in, storing anything else stays typed, the same gap the audit found | Take out only |
| One item per tap in Storage, no "all" | R13: amounts are typed | Add "All" as a level item |
| Wide-deck order puts Companions after Character | The player's own, beside Character as the owner placed it | Another order |
| Worn items never stack: each is its own button, twins numbered as D19 numbers them ("Storm Bracer #2") | Each sits in its own slot and Remove must name that one; the stacking ruling was about carried piles | Stack worn twins too, Remove taking the first |
| Items' spoken label names the place | The visible label has no room; a screen reader needs to tell two potions apart | Show a short tag on the button |
| Asleep, More holds only Character, Recover and Help (the Items cell stays); Companions, People, Stealth and Items' Throw are hidden | R22's reason (a sleeper must not read who is here) reaches More once Wake lives there; Companions is hidden too, to keep the rule simple | Keep Companions (only your own list), or hide More whole and leave Wake only in its cell |
| The item look also covers Interact's carried lists (Give, Plant, Sell, Appraise, Offer), not only Shop, Storage and Items | Sibling lists of the same items; leaving them as long names would split one look in two | Shop, Storage and Items only |
| The panel's stacking moves onto the one helper (it changes what the panel groups) | Three stacking rules would disagree on the same pack; the deck and `inventory` already share one | Leave the panel's name-and-charges rule |
| Sell's Interact list widens to the bandolier and bag | `sell` already sells from there (F19); the deck only showed less than the command does | Keep it pack only |
| Hint still comes forward in the tutorial (D7) besides "an active quest" | The ruling widened D7; a newcomer before their first quest still needs Hint, which answers "how to find one" | Active quest only |
| Look at and Salvage on Items; Appraise, Offer, Sell, Plant, Give left out | Option A's "every action that works": the first two need no one in the room; the rest need a merchant, a mark or a person | Add any of them |
| `put` stays in panel 4b (O24 amended) | It puts into a room container, nothing carried (F13) | Home it under Interact > Open |
| The Void's start runs through the move code for room -1's `start` exit only | One case; a registry for it is a mechanism with one user | A general exit-to-command hook |

## Questions for the owner

1. ~~3b-2's item actions~~: answered, option A (section 3.2).
2. ~~When does Hint stop being a shortcut?~~ Answered: it shows whenever the player has an
   active quest (section 2).
3. ~~Duplicates in Items~~: answered, stack like `inventory` (section 3.1).
4. ~~The empty Target cell~~: answered, Items (section 3.1).
