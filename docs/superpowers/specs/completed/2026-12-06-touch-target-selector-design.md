# Touch arc plan 3d: one target selector for every button

**Issue:** #779 (touch arc epic #783). Replaces spec 3's section 7.4 (the Target button), D15 and D32 (`docs/superpowers/specs/2026-11-27-touch-command-bar-design.md`).
**Status:** owner-approved design (brainstorm 2026-12-06), awaiting the owner's review of this text.
**Follow-up:** #1004 (a general selector that typed commands use too).
**Mockups:** `.superpowers/brainstorm/523840-1796584424/content/target-rethink.html` (gitignored; the options weighed before the owner chose this design).

## 1. What a player gets

Almost nothing new to see. Every button that acts on something (Attack, each special move, Cast and each spell, Taunt, Throw, Identify, every Interact row, the shop's item lists, Craft) chooses its target the same way. The way it chooses is the one Conviction Spike already uses:

- **A tap acts on the button's default target**, when it has one (the one hostile creature, your foe in a fight, yourself for a helpful spell, the only thing there).
- **With no default, a tap opens the list.**
- **A long press opens the list** when the list holds a choice the tap would not make.
- **With nothing legal**, each button does what it does today: greyed, hidden, or (a special move) a press the game refuses as typed.

One thing is new: **enchanting a ring, wrist, weapon or shield when you wear two.** Today the recipe button sends `craft Chrysalis-Bond`, and the game answers "Which slot? You have multiple options" and nothing happens. After 3d, the recipe opens "which ring?" (Copper Ring, Silver Ring) and the press sends `craft Chrysalis-Bond ring#2`. With one ring the tap crafts at once, as now.

The **Target button is dropped**. Its cell (upright row 1, column 5; sideways row 3, column 2) stays blank until plan 3b decides what takes it.

Telnet, Mudlet and typed play are unchanged (owner, 2026-12-06: "Buttons only for now").

## 2. Facts verified against source (master `118a654d7`, 2026-12-06)

Read by the controller with grep and file reads on 2026-12-06.

| # | Fact | Source |
|---|---|---|
| T1 | The touch layer's target lists are ~20 functions across six files: Interact `talkThings`, `considerThings`, `lookThings`, `floorThings`, `corpseThings`, `lootThings`, `openContainers`, `containerContents`, `lockTargets`/`actionableLocks`, `carried`, `recipients`, `marks`, `enchanted`; Attack `newAttackScan`'s `targets`, `aimTargets`, `throwables`; Cast `targets`, `helpTargets`, `raiseCorpses`, `identifyItems`; contextual `tauntApplies`, `assistMember`, `potionCandidate` | `internal/usercommands/touch_interact.go:152-349`; `touch_interact_floor.go:16-230`; `touch_interact_locks.go:30-300`; `touch_interact_trade.go:102-250`; `touch_attack.go:46-389`; `touch_cast_targets.go:144-318`; `touch_combat_context.go:188-310` |
| T2 | Four default rules, each written where it is used: **only one** (`oneOrPick`: Talk, Consider, Get, Loot); **one hostile** (`attackScan.oneHostile`: Attack out of a fight, harmful spells out of a fight, Taunt under Rhetoric); **the game aims** (in a fight a harmful spell or a move sends the bare line and the game takes the combat target; a helpful spell sends the bare line and lands on the caster); **one raisable corpse** (raise spells) | `touch_interact.go:196-207`; `touch_attack.go:100-108`; `touch_cast_targets.go:98-139`; `touch_cast.go:572-590` |
| T3 | Some rows never act from one tap by design: Steal ("a theft never runs from one tap"), Give and Plant (two picks, item and person), Open (acts at once only for one lock with one Unlock action, "because a pick can spring a trap"), Corpse and Containers (pick the object, then its actions) | `touch_interact_locks.go:110-125, 210-300`; `touch_interact_floor.go:110-150, 168-205` |
| T4 | Legality already asks the game's own checks: `mobs.CheckPlayerHarm` and `actions.HostileTo` (Attack, harmful spells), `actions.HelpSingleMobAllowed` (helpful spells), `actions.FindRaiseCorpse` (raise), `Character.FindItemOrBagRef` (Identify), `conversation.TopicsFor` and `actions.TargetAsleep` (Talk), `canLootCorpse` (Loot), `keyFor`, `findLockpicks`, `actions.FindDisarmKit` (Open), `actions.CarriedThrowables` (Throw), `actions.FirstHealingPotion` (Potion), `actions.BuyChoices` (Buy) | the files in T1 |
| T5 | Press-time binding has two forms: `Item.Ref` plus `Item.Need` for a room object (checked seen at that sight), and `Item.Holds func(*Context) bool` for anything `Visible` does not list. Four `Holds` builders exist: `carries` (backpack), `carriedAnywhere` (backpack or bandolier), `findsItem` (identify's pools), `inContainer` | `internal/buttons/provider.go:34-74`; `touch_interact_locks.go:184-200`; `touch_combat_context.go:305-310`; `touch_cast_targets.go:313-318`; `touch_interact_floor.go:230` |
| T6 | `MaxDepth = 3`, counted from the button pressed (`Descriptor.depth() = len(Path)+1`). Interact's actions are depth 1, Craft's recipes depth 2 (`Path ["craft"]`), so a recipe's slot list is depth 3, the same depth as Disenchant's item list today | `internal/buttons/provider.go:14-17, 98-100`; `touch_interact_trade.go:292-311` |
| T7 | Recipe buttons send `craft <Name>` with no slot | `touch_interact_trade.go:180-214` |
| T8 | `Craft` finds an enchanting recipe by name prefix, strips the name, and passes the rest as the slot specifier to `resolveEnchantSlot`; `craft Chrysalis-Bond ring#2` therefore names the second ring | `internal/usercommands/craft.go:90-113, 360-371` |
| T9 | `resolveEnchantSlot` auto-picks with one candidate and refuses with several ("Which slot? You have multiple options:" and a list of `<slot>#N: <item>`); `buildSlotCandidates(eq, targetType)` is the ordered candidate list, and its order is what `#N` counts | `internal/usercommands/enchant_slot.go:22-73, 86-171` |
| T10 | 19 recipes carry a `target_type`, over 13 slot types, all at `enchanting_circle` (24 recipes sit there in all); only `weapon` (3 recipes), `ring` (2), `wrist` (1) and `offhand` (shields, 1) scan more than one slot | `_datafiles/world/dogmud/recipes/`; `enchant_slot.go:100-140` |
| T11 | `RoleTarget = "target"` has a layout cell (upright (0,4), sideways (2,1)) and is in `Roles`; no provider is registered for it | `internal/buttons/layout.go:69, 77, 138, 154, 207`; grep `buttons.Register(` |
| T12 | `aim` is not a registered command, alias or keyword | grep `"aim` in `usercommands.go`, `keywords.yaml` `command-aliases`, `modules/` |
| T13 | Coverage row `target` reads home "Attack (in a fight the pick switches the target, D20)" (the combat command; untouched) | `internal/buttons/coverage.yaml:353-354` |
| T14 | Typed `cast` with no target falls back to the combat target, then the party leader's ("Player fallback") | `internal/actions/cast.go:191` |
| T15 | Existing guard files the change must keep green: `touch_interact_guard_test.go`, `touch_combat_guard_test.go`, `button_home_guard_test.go`, `touch_choices_guard_test.go`, `internal/buttons/sight_guard_test.go`, the label guard and the cost guard (`modules/gmcp/gmcp.ButtonsCost_test.go`) | `ls internal/usercommands/*guard_test.go internal/buttons/*guard*_test.go` |

## 3. Owner rulings (2026-12-06, quoted)

| # | Ruling | Owner's words |
|---|---|---|
| G1 | Keep the long-press model for choosing a target | "From the user's standpoint, I think the long-press to select a new target flow that we have for things like casting spike is good and we should follow that model." |
| G2 | Build one generic target selector: default target and legal targets in one place; Cast, enchanting and the Interact rows call it | "what I think we should do in this slice is build a generic target selector so the logic for picking a default target AND the logic for selecting legal targets is all in one place in the code. Then cast calls it, enchanting calls it, other interactions like look/get/etc call it." |
| G3 | A rare four-level path (enchanting one of two rings) is acceptable | "I'm ok with a few rare exceptions where the user has to click 4 levels deep like enchanting a ring/wrist/weapon." (Not needed: the slot list is depth 3, T6.) |
| G4 | The code is consistent, in one place, well documented | "But let's make this code consistent, easy to find(in one place), and well documented." |
| G5 | Buttons only; typed defaults follow later in #1004 | "Buttons only for now, file an issue to expand this into a generalized targeting selector (that is in one place) later" |
| G6 | No Target strip or extra row on a phone | "So you want a new standalone type in box for touchscreen devices? That has to fight for space with the keyboard, game output, and button tray?" (asked of option T1; the design drops Target) |
| G7 | Approve this design and write it | "yes, write it" |

## 4. Design

### 4.1 One file, one table

`internal/usercommands/touch_targets.go` holds the selector and every rule. Its opening comment explains the model of section 1 and how to add a verb. No other touch file lists targets.

```go
// A TargetRule is how one button verb finds what it acts on.
type TargetRule struct {
	Verb    string             // for arias and the guard ("Talk to", "Spike at")
	Kind    TargetKind         // what it takes (below)
	Need    messaging.SightDecision // the sight a room object must be seen at
	Legal   func(*targetScan, Target) bool // the game's own check (T4); nil: every candidate
	Default DefaultRule
	Line    func(ref string) string // the typed line for one target
}

type TargetKind int  // Figure, Creature, Player, Corpse, FloorItem, Container, Lock,
                     // Carried (backpack), CarriedAny (pack or bandolier),
                     // Identifiable (identify's pools), WornSlot

type DefaultRule int // DefaultNone (always pick), DefaultOnlyOne, DefaultOneHostile,
                     // DefaultGameAims (bare line: the game picks, T2),
                     // DefaultSelf (bare line, lands on the player),
                     // DefaultFoeElseOneHostile (game aims in a fight, one hostile out of one)

type Target struct {
	Ref   string                  // "#12", "@3", "corpse!7", "!ItemId:uuid", "ring#2", a container name
	Label string                  // VisibleLabels' name, or the item's name
	Need  messaging.SightDecision // for room objects
	Holds func(*buttons.Context) bool // for everything else (T5)
	Key   string                  // cell key (cellKey's shape rule)
}

type Selection struct {
	Default *Target  // nil: no default
	Bare    bool     // the default is the bare line (GameAims, Self)
	List    []Target // every legal target, the default included
}

func Select(ctx *buttons.Context, r TargetRule) Selection
```

- `Select` is memoised per build per rule (the `ctx.Memo` pattern `attackScanOf` uses), so the cost guard sees one scan.
- `Selection` turns into buttons through two helpers that every caller uses: `sel.Item(key, label, aria)` (a tap that acts on the default, opens the list with no default, a `LongSub` when the list holds another choice, `ok false` when the list is empty), and `sel.Level(rest)` (the list as a level). These replace `oneOrPick`, `pickLevel` and the hand-built loops in T1.
- The candidate scans (figures, corpses, floor items, containers, carried pools, worn slots) are written once each in this file, from `ctx.Visible()` and the character's pools, and every rule filters them through its `Legal`.
- Press-time binding comes from the kind: room kinds bind by `Ref` and `Need`; item kinds bind by `Holds`, built from the one matching pool check (T5's four builders move here unchanged).

### 4.2 The rules

Every rule below keeps today's behaviour exactly (section 1); the table is what `touch_targets.go` declares.

| Button | Kind | Sight | Legal (the game's check) | Default |
|---|---|---|---|---|
| Talk | Creature | full | awake, `conversation.TopicsFor` | only one |
| Consider | Figure (creatures at any sight, players at shapes) | shapes | none | only one |
| Look (long) | Figure, Corpse, FloorItem, Container | full; corpses shapes | none | the room (bare `look`) |
| Get | FloorItem | full | none | only one |
| Loot | Corpse | shapes | `lootable` (`canLootCorpse`, takeable loot) | only one |
| Corpse | Corpse | shapes | none | only one (then its actions) |
| Containers | Container | full | not locked | only one (then its contents) |
| Open | Lock | full | an action applies (key, picks, kit) | none, except one lock whose only action is Unlock |
| Give | Carried, then Creature or Player | full | none | none (two picks) |
| Steal | Creature | full | Skullduggery 1 | none |
| Plant | Creature, then Carried | full | Skullduggery 1 | none (two picks) |
| Sell, Appraise, Offer | Carried | | none | none |
| Disenchant | Carried | | `HasChrysalisEnchantment` | none |
| Attack (out of a fight) | Figure | shapes | `CheckPlayerHarm`; shapes always listed (B40) | one hostile |
| Attack (in a fight, pick) | Figure | shapes | as above; line `target <ref>` | none |
| Special moves | Figure | shapes, fire full | as Attack | in a fight the game aims (fire names the combat target); out of one none, and with nothing listed the tap runs bare and the game refuses as typed |
| Throw | CarriedAny | | `CarriedThrowables` | none |
| Harmful spell, Taunt | Figure | shapes | as Attack | foe in a fight, else one hostile |
| Helpful spell | Self, then Figure | shapes | `HelpSingleMobAllowed` for creatures | self |
| Raise | Corpse | shapes | `FindRaiseCorpse` | only one |
| Identify | Identifiable | | `FindItemOrBagRef` | none |
| **Enchant (new)** | WornSlot | | `buildSlotCandidates(eq, recipe.TargetType)` | only one |

The combat shortcut cells (Taunt, Assist, Potion) keep their own "is this cell shown" tests (`tauntApplies`, `assistMember`, `potionCandidate`): they choose whether a cell appears, not among targets. Each names its one object through the selector's `Target` and `Holds`, so the binding code is shared.

### 4.3 Enchant slot pick

A recipe with `crafting.IsEnchantingRecipe` reads the WornSlot rule for its `TargetType`. `List` is `buildSlotCandidates` in its own order, each `Ref` the specifier `resolveEnchantSlot` reads (`slotSpecName(type)#N`, so `ring#2`, `shield#1`), labelled by the item's name, aria "Chrysalis-Bond on your Silver Ring". One candidate: the tap sends `craft <Name>` (typed craft auto-picks it, T9). Several: the tap opens the list (depth 3, T6). None: the recipe button is unchanged from today (shown, dimmed only for missing materials), and its press sends `craft <Name>`, which the game refuses as typed ("You don't have a ring equipped to enchant."). The press-time `Holds` checks the slot still holds that item (by uuid), so a ring swapped after the list opened is refused as stale.

### 4.4 The Target button

No provider is registered for `RoleTarget`; the role and its cell stay in the layout (T11), empty, so plan 3b can give the cell away without a layout change. No `aim` command is added.

### 4.5 Guards and tests

- **New guard, one home for targets:** a source test fails when any `internal/usercommands/touch_*.go` file other than `touch_targets.go` ranges over `Visible().Things`, `seen.Things`, `Character.Items`, `PotionItems` or `buildSlotCandidates` to build a list. Its failure message names `touch_targets.go`. It is proven red by adding one loop to `touch_interact.go`.
- **Behaviour pinned before the move:** before any code moves, a golden test records, for every scene in `touchScenes` (the guard 1 fixtures) plus a two-ring enchanter scene, every top button's face and every level the `Walk` reaches (labels, lines, dims, opens, long marks). The refactor must leave that record unchanged, except the enchant scene's new slot level.
- **Rule tests:** one table test per default rule (none, only one, one hostile, game aims, self, foe else one hostile), each proven red by breaking that rule.
- **Enchant tests:** one ring taps `craft Chrysalis-Bond`; two rings open Copper Ring / Silver Ring with lines `... ring#1` / `... ring#2` that `Craft` accepts; a swapped ring is stale; a shield recipe lists `shield#N`.
- The existing guards in T15 stay green unchanged.

### 4.6 Documentation

- `touch_targets.go` opens with the model (section 1), the rule table's columns, and "to add a button that acts on something: add a rule here, call `Select`, use `Item` and `Level`".
- `internal/usercommands/context.md` gains "Targets: start here", pointing at the file and the guard.
- `internal/buttons/context.md` notes `RoleTarget` has no provider by design (this spec).
- Spec 3 is amended (section 6 below); the roadmap's Target bullet is marked replaced by this spec.
- `docs/README.md` lists this spec.

## 5. What does not change

Every button's face, level, line, dim and long mark, in every guard scene, except the enchant slot level (4.5's golden test proves it). Typed commands, telnet and Mudlet. The wire protocol. The client.

## 6. Amendments to spec 3

- Section 7.4: replaced by this spec. "Target is dropped; its cell stays empty until plan 3b (owner, 2026-12-06)."
- D15, D32: withdrawn with the Target button (D15's shield point lives on in 4.3: shields are in the enchant slot pick).
- D23's "a set Target wins": withdrawn; Cast's tap follows 3e's rules unchanged.
- D14 and P14: an enchant's button sends the slot it names when the player wears several candidates (4.3).
- Section 14, row 3d: "Target selector (this spec)".

## 7. Decisions taken without asking

| # | Decision | Why | If wrong |
|---|---|---|---|
| H1 | The selector lives in `internal/usercommands/touch_targets.go`, not a new package | Its legality checks call usercommands-private helpers (`canLootCorpse`, `keyFor`, `findLockpicks`, `buildSlotCandidates`, `classifyRecipe`); a package would export them all for one caller. #1004 may move it when typed commands join | A new `internal/targets` package now |
| H2 | `touch_cast_targets.go`'s spell kinds become rules in `touch_targets.go`, and the file is deleted | One place (G4) | Keep a spell-specific file that calls the selector |
| H3 | Two-pick rows (Give, Plant) and object-then-actions rows (Corpse, Containers, Open) call `Select` for each pick and keep their own level shape | Their shapes are rulings (T3); the selector owns what is listed, not the menu's shape | Force one shape on all |
| H4 | The Target cell stays empty rather than going to another button now | Choosing what takes it is 3b's question (More's groups, wide decks) | Fill it in 3d |
| H5 | The combat shortcut cells keep their own "shown" tests (4.2, last paragraph) | They decide whether a cell exists, which is not a target choice | Move them into rules |
| H6 | No `aim` command | Nothing reads a stored target (G5, 4.4) | |
| H7 | The golden test is written and committed first, on unchanged code, so every later commit is checked against today's behaviour | The refactor's promise is "players see no change" (section 5) | |
