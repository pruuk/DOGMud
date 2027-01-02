# CE-6b: Interactive Craft Material Selection & NPC Shop `MaterialCategory` Support — Design Spec

**Issue:** `#1152` (Parent Epic `#1126`)
**Roadmap:** `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`
**Status:** Approved (2027-01-02)
**Date:** 2027-01-02

---

## 1. Intent

Give players an explicit, mistake-proof, dialogue-style menu when crafting generic (`MaterialCategory`) or multi-variant recipes so they always see and confirm the exact materials or components drawn from their backpack, component bag, and storage — on both desktop and touchscreen — without ever silently burning rare materials or guessing on partial inputs.

In parallel, upgrade NPC shop crafters (`internal/shops` and `internal/mobs/crafter.go`) so every discipline rework (`CE-6c` through `CE-11`) can use `MaterialCategory` slots and multi-stage crafted components stored in `ShopInventory.AffixedStock` through one deterministic, backtracking ingredient resolver and atomic deduction boundary.

Per `AGENTS.md` (split work into separate PRs up front when it spans unrelated subsystems), CE-6b ships as **2 sequenced, single-concern PRs**:
- **PR 1 (`feature/1152-ce-6b-player-craft-menu`):** Player interactive craft material selection (`internal/crafting`, `internal/state/activity`, `internal/actions`, `internal/hooks`, `internal/usercommands`) + SOP #6 live playtest.
- **PR 2 (`feature/1152-ce-6b-shop-material-categories`):** Unified NPC shop `MaterialCategory` & `AffixedStock` resolution + atomic deduction (`internal/shops`, `internal/mobs/crafter.go`).

---

## 2. Verified Facts

- **Unified crafting slot solver (`internal/crafting/crafting.go`):**
  - `RecipeIngredient` enforces XOR (`ItemTag` vs `MaterialCategory`) and validates `MaterialCategory` against `items.ValidMaterialCategory`.
  - `matchIngredientSlots` -> `solveIngredientSlots` performs bounded backtracking (`maxBacktrackSteps`) with exact `ItemTag` before `MaterialCategory`, MRV ordering, `items.CompareCheapestMaterial`, `RequireOwnComponents` maker-mark filtering, storage fallback (`PlanStoragePull`, `HasIngredientsWithStorage`), and the unconditional max-1 `MaterialTierUnique` (T6) cap. Each unit slot tracks `origPos` (original recipe-order index) before MRV sorting.
- **Player craft command & storage-pull invariant (`internal/usercommands/craft.go`, `craft_storage_order_test.go`):**
  - `Craft()` resolves the recipe via `parseCraftInput(rest)`, runs `ensureComponentsFromStorage(user, room, recipe)`, then dispatches to `craftEnchanting` or `actions.InitiateCraft`.
  - `TestCraft_NothingReturnsBeforeTheStoragePull` enforces via source scan that `Craft()` never returns between `parseCraftInput(rest)` and `ensureComponentsFromStorage(`.
- **Multi-round crafting state (`internal/state/activity/activity.go`, `internal/actions/craft.go`, `internal/hooks/NewRound_UserRoundTick.go`):**
  - `internal/state/activity` is a leaf package importing only `sync` and `internal/state`.
  - `activity.CraftingData` currently stores `Reason`, `RecipeId`, `RoundsTotal`, `RoundsComplete`, and `TargetSlot`.
  - `NewRound_UserRoundTick.go` calls `crafting.SelectIngredients` and `crafting.ConsumeIngredients` at the final round.
- **Interactive menu & touchscreen prompt system (`internal/prompt/`, `internal/menu/`, `internal/buttons/choices.go`):**
  - `user.StartPrompt(cmd, rest)` with `cmdPrompt.NonModal = true`, `cmdPrompt.SetAsideLine`, `cmdPrompt.AskMenu(menu.Menu{...})`, and `cmdPrompt.AskConfirm(...)` is the canonical interactive player menu mechanism across DOGMud.
  - `internal/buttons/choices.go` automatically renders open `AskMenu` / `AskConfirm` questions as tap-to-pick buttons in `StatePrompt` on phone/iPad, and `RoutePromptInput` closes non-modal prompts cleanly on combat or unrecognized commands.
- **NPC shop crafting (`internal/shops/ingredient_lookup.go`, `internal/shops/craftdecision.go`, `internal/mobs/crafter.go`):**
  - `shops.FindStockedIngredient(shopInv, tag)` currently scans only `ShopInventory.Stock` and matches only `spec.ComponentTag == tag` — it ignores `ing.MaterialCategory` and ignores `ShopInventory.AffixedStock` (where CE-1+ staged crafted components live).
  - `MaterialCost`, `HasMaterialsWithReserve`, `HasMaterialsWithReservePct`, `EvaluateCraftOptions`, and `mobs.executeCraft` each call `FindStockedIngredient(shopInv, ing.ItemTag)` independently per ingredient without tracking cross-slot contention or `AffixedStock` consumption.

---

## 3. Prior Art & Unification Plan

1. **Reuse `internal/prompt` + `internal/menu` + `internal/buttons` (`StatePrompt`):**
   - Drive material selection through `user.StartPrompt("craft", ...)` with `NonModal = true`, `AskMenu`, and `AskConfirm` — no parallel cauldron container or custom input loop. Automatically delivers desktop numbered choices, touchscreen tap buttons, and combat/movement auto-cancel.
2. **Extend one solver (`internal/crafting.solveIngredientSlots`) & one precondition gate (`actions.ValidateCraftPreconditions`):**
   - Add optional per-slot choice constraints (`[]IngredientChoiceKey`, indexed by `slot.origPos`) directly into `matchIngredientSlots` / `solveIngredientSlots`.
   - Extract `actions.ValidateCraftPreconditions(actor, recipe)` so `usercommands/craft.go` and `actions.InitiateCraftWithChoices` share one precondition check instead of duplicating skill/station/busy/known gates.
3. **Unify shop ingredient resolution & atomic deduction (`internal/shops.ResolveRecipeIngredients` + `shops.ConsumeShopIngredients`):**
   - Replace per-ingredient `FindStockedIngredient(shopInv, ing.ItemTag)` calls across `MaterialCost`, `HasMaterialsWithReserve`, `HasMaterialsWithReservePct`, `EvaluateCraftOptions`, and `mobs.executeCraft` with a single deterministic bounded-backtracking `shops.ResolveRecipeIngredients` resolver plus atomic `shops.ConsumeShopIngredients` (encapsulating `AffixedStock` removal so `mobs/crafter.go` never touches raw slice indices).

---

## 4. User Rulings (2027-01-02)

1. **Dialogue-style interactive menu for player material selection:** Treat material/component selection as an interactive menu when crafting so players explicitly see and pick what they are adding across backpack, component bag, and storage. No silent partial-assumption guessing.
2. **Small recipe ingredient counts (design guideline for `CE-6c..CE-11`):** Keep per-slot ingredient quantities small (2–3 max of any given ingredient) so interactive selection stays crisp.
3. **NPC shop `AffixedStock` reserve policy:** Keep `CrafterIngredientReservePct` (floor 1) on stackable raw/refined materials in `ShopInventory.Stock`, and use reserve floor `0` for individual crafted components in `ShopInventory.AffixedStock` so an NPC crafter who forges 1 blade + 1 hilt can assemble them on the next tick.

---

## 5. What the User Gets

- **Zero friction on unambiguous legacy `ItemTag` crafts:** Pure `ItemTag`-only recipes with a single valid option per slot skip the menu and confirmation completely and start immediately, just like today.
- **Explicit, safe menus on `MaterialCategory` and multi-variant crafts:**
  - When a slot has multiple valid options across carried + storage, `craft <recipe>` opens a numbered menu showing each option's display name, quality grade, maker/component summary (for crafted components), available count, and location (`carried`, `storage`, or `carried + storage`).
  - Even if you only hold 1 valid option for a `MaterialCategory` recipe (e.g., a single rare `Adamantium Ingot` sitting in storage), you still get a concise 1-tap confirmation summary (`"Craft Dagger Blade using Adamantium Ingot [storage]? [1. Craft it / 2. Cancel]"`) so you never silently burn a rare material.
- **Works identically on desktop and touchscreen:** Numbered choices on desktop, tap-to-pick buttons in `StatePrompt` on phone/iPad, and non-modal auto-cancel if you move away or enter combat.
- **Multi-stage NPC shop crafters:** NPC smiths, tailors, and alchemists can craft `MaterialCategory` component recipes from `ShopInventory.Stock` and assemble their own crafted components out of `ShopInventory.AffixedStock` into finished gear for players to buy.

---

## 6. Design Outline

### 6.1 Constrained Slot Selection & Option Enumeration (`internal/crafting`) — PR 1
- **`IngredientChoiceKey` (plain value struct, no `DisplayName()` coupling):**
  - Canonical fields: `ItemId int`, `MaterialQuality items.MaterialQuality`, `MakerName string`, `ItemUuid string`.
  - **Identity rule:**
    - For standard/homogeneous materials (`item.CraftedData == nil && item.Spec == nil`), `ItemUuid` is empty; equivalence groups by `(ItemId, MaterialQuality, MakerName)` so stackable/identical ingots collapse into one menu entry with a count (`x5`).
    - For unique crafted/affixed components (`item.CraftedData != nil || item.Spec != nil`), `ItemUuid` is set to `item.UUID` so two distinct crafted components sharing a base `ItemId` never alias even if they share a display name.
  - Stable string encoding (`Encode()` / `Decode()`) is used as `menu.Entry.Id` so re-entrant prompt calls stay deterministic.
- **`SlotOption` & `EnumerateSlotOptions(recipe, origSlotIdx, priorChoices, inv, componentInv, storage, crafterName)`:**
  - Expands `recipe.Ingredients` into unit slots in original recipe order (`origPos = 0..totalUnits-1`).
  - For `origSlotIdx` (given `priorChoices[0..origSlotIdx-1]`):
    - Collects all carried + storage items matching the slot (`ItemTag` or `MaterialCategory`) and satisfying `RequireOwnComponents` and the max-1 `MaterialTierUnique` cap with `priorChoices`.
    - Verifies each candidate `IngredientChoiceKey` leaves the remaining suffix slots satisfiable via `solveIngredientSlots` (so the menu never offers a dead-end choice).
    - Groups valid candidates by `IngredientChoiceKey`, tracking `CarriedCount`, `StorageCount`, `DisplayName`, `QualityLabel`, `MakerName`, and `ComponentSummary` (from `CraftedData` when present), sorted deterministically by `items.CompareCheapestMaterial`.
- **Constrained solver & consumer APIs (all backed by `matchIngredientSlots` / `solveIngredientSlots`):**
  - `solveIngredientSlots` accepts optional `constraints []IngredientChoiceKey` indexed strictly by **`slot.origPos`** (original recipe unit-slot position), NEVER by post-MRV `slotIdx`.
  - Export `HasIngredientsWithChoices`, `SelectIngredientsWithChoices`, `ConsumeIngredientsWithChoices`, and `PlanStoragePullWithChoices`.
  - Existing zero-choice functions (`HasIngredients`, `SelectIngredients`, `ConsumeIngredients`, `PlanStoragePull`) delegate with `nil` constraints (100% backward compatible).
  - Within a constrained choice key, carried pools (component bag -> backpack) are still preferred before storage.

### 6.2 Interactive Craft Menu, Preconditions & Multi-Round Binding (`internal/state/activity`, `internal/actions`, `internal/hooks`, `internal/usercommands`) — PR 1
- **Leaf activity state (`internal/state/activity/activity.go`):**
  - Define plain value struct `activity.SelectedMaterial` (`ItemId int`, `MaterialQuality string`, `MakerName string`, `ItemUuid string`) and add `SelectedMaterials []SelectedMaterial` to `activity.CraftingData` (zero new imports in `activity`). Thin converter functions in `internal/actions` / `internal/hooks` map between `crafting.IngredientChoiceKey` and `activity.SelectedMaterial`.
- **Shared precondition helper (`internal/actions/craft.go`):**
  - Extract `ValidateCraftPreconditions(actor, recipe)` covering `TooDarkToCraft`, `AlreadyCrafting`, `HasRecipe`, `SkillMinimum`, and `StationSatisfied` so `usercommands/craft.go` and `actions.InitiateCraftWithChoices` share one authority.
- **Gate ordering, enchanting target check & storage-pull invariant (`internal/usercommands/craft.go`):**
  - Preserve `craft_storage_order_test.go` (every dispatch path still runs after storage pull; strengthen the guard to verify no dispatch skips the storage pull and that storage pull failures abort dispatch).
  - Before opening any prompt:
    1. Run `ValidateCraftPreconditions` + `HasIngredientsWithStorage` + `CheckOwnComponents` (across carried+storage) -> if any fails, emit the existing immediate refusal (never open a pointless menu).
    2. If `crafting.IsEnchantingRecipe(recipe)`, validate the target equipment slot (`resolveEnchantSlot`) and reservation cap **before** opening the material menu or pulling from storage, so invalid enchanting targets never strand pulled reagents!
- **Interactive menu flow (`cmdPrompt.NonModal = true`, `SetAsideLine: "You set your crafting plans aside."`):**
  - On each prompt re-entry, re-validate every previously recorded choice in `cmdPrompt.Recall` against the player's current carried + storage holdings via `HasIngredientsWithChoices` (prefix check); if any previously chosen item vanished mid-menu, clear the prompt and print `"Your materials changed; please start crafting again."`.
  - Walk `origPos = 0..totalUnits-1`:
    - Call `EnumerateSlotOptions`.
    - If `len(options) == 1`: auto-record that single choice without asking a menu question.
    - If `len(options) > 1`: ask `cmdPrompt.AskMenu(...)` with heading `"Choose <slot display name> for <recipe name>:"` (or `"(1 of 2)"` for multi-unit slots). Each entry label includes display name, quality (when non-standard), maker/component summary (when crafted), count (`xN`), and source tag (`[carried]`, `[storage]`, or `[carried + storage]`), plus a `Cancel` entry (`Default: "cancel"`).
  - **Fast path vs. confirmation summary:**
    - If the recipe has **no `MaterialCategory` slots** AND zero menu questions were needed (pure legacy `ItemTag` craft with 1 option per slot), skip `AskConfirm` and proceed immediately.
    - If the recipe has **any `MaterialCategory` slot** OR the player answered >= 1 menu question, show one `cmdPrompt.AskConfirm` summary listing every selected material with its quality/component summary and source (`"Craft Dagger Blade using Fine Mithril Ingot [storage], Basalt Whetstone [carried]? [1. Craft it / 2. Cancel]"`).
  - **Confirm & atomic pull:**
    - On `yes`: clear prompt, **re-validate** `ValidateCraftPreconditions` and `HasIngredientsWithChoices` (carried + storage), then call `ensureComponentsFromStorageWithChoices(user, room, recipe, choices)` which returns `ok bool`. If the storage pull fails (e.g., encumbrance or mid-prompt item loss), emit the refusal and **abort** without dispatching!
    - On `no`/`cancel`: clear prompt and print `"Crafting cancelled."` without moving anything from storage.
  - **Touchscreen deck integration (`internal/buttons` `StatePrompt`, zero typing required):**
    - Tapping **Interact -> Craft -> `<Recipe>`** on phone/iPad sends `craft <Recipe>` and transitions the deck directly into `StatePrompt`.
    - Every `AskMenu` marks its `Cancel` entry with `Leave: true` so the touch deck renders `Cancel` as a **pinned word button** (`Pin: true`) alongside the numbered choice buttons (`1`, `2`, `3`, ...), with full screen-reader `Aria` carrying each option's display name, quality, maker/component summary, count, and carried/storage source.
    - Every `AskConfirm` renders tap-to-confirm (`Craft it`) and `Cancel` buttons cleanly in `StatePrompt`.
    - Completing or cancelling the craft returns the deck to normal play and records `buttons.SetLastCraft(user.UserId, room.Station, recipe.RecipeId)` so tapping **Craft** again repeats the recipe (re-opening the material menu cleanly for the next craft).
- **Unified dispatch across ALL craft paths (`craftEnchanting`, instant, multi-round):**
  - **`craftEnchanting`:** Receives `choices []crafting.IngredientChoiceKey`; passes them to `completeCraft` (instant enchanting) and stores them on `activity.CraftingData.SelectedMaterials` (multi-round enchanting).
  - **`actions.InitiateCraftWithChoices(actor, recipeName, choices)`:**
    - Validates `HasIngredientsWithChoices` and `CheckOwnComponentsWithChoices`.
    - For **instant crafts (`TimeRounds <= 0`)**: passes `choices` into BOTH `SelectIngredientsWithChoices` and `ConsumeIngredientsWithChoices` (both success and failed auto-salvage paths).
    - For **multi-round crafts (`TimeRounds > 0`)**: stores `SelectedMaterials` on `activity.CraftingData`.
  - **Multi-round completion (`internal/hooks/NewRound_UserRoundTick.go`):**
    - Converts `CraftingData.SelectedMaterials` back to `[]crafting.IngredientChoiceKey` and passes them to `SelectIngredientsWithChoices` and `ConsumeIngredientsWithChoices` (both normal crafts and multi-round enchanting).
    - If `SelectIngredientsWithChoices` fails because a chosen item was dropped/traded mid-craft, aborts cleanly with `"You no longer have the materials you selected for <recipe>."` (zero silent substitution!).

### 6.3 Unified NPC Shop Ingredient Resolver & Atomic Deduction (`internal/shops`, `internal/mobs/crafter.go`) — PR 2
- **`ShopIngredientPick` & `ResolveRecipeIngredients(recipe, shopInv, cfg, reserveMode, reserveValue, crafterName)` (`internal/shops/ingredient_lookup.go`):**
  - Uses a bounded backtracking solver mirroring `crafting.solveIngredientSlots` (`ItemTag` slots before `MaterialCategory` slots, MRV ordering, max-1 `MaterialTierUnique` cap across all slots, cross-slot stock/entry tracking):
    - **Candidate pools:**
      - `ShopInventory.Stock` entries matching `ing.ItemTag` or `ing.MaterialCategory`, with available units `entry.Current - effectiveReserve`:
        - Under percentage mode (`HasMaterialsWithReservePct`, `EvaluateCraftOptions`, `executeCraft`): `effectiveReserve = max(1, int(float64(entry.MaxStock)*reservePct))`.
        - Under fixed-count mode (`HasMaterialsWithReserve`): `effectiveReserve = reserve` (explicitly honoring `reserve == 0` with no floor clamp!).
        - **Maker-mark rule:** If `recipe.RequireOwnComponents` is true and the slot targets a craftable component tag, unmarked `ShopInventory.Stock` entries are ineligible (only `AffixedStock` items carrying `MakerName == crafterName` qualify).
      - `ShopInventory.AffixedStock` entries matching `ing.ItemTag` or `ing.MaterialCategory` (enforcing `MakerName == crafterName` when `recipe.RequireOwnComponents` is true for craftable components), with reserve floor **`0`** (owner ruling #3). Each `AffixedStockEntry` is a single unit (`qty == 1`, usable at most once per recipe).
    - **Deterministic candidate ordering (single unified comparator):**
      - Ordered by `items.CompareCheapestMaterial` (MaterialTier ASC, MaterialQuality ASC, EffectiveValue ASC, ItemId ASC), breaking exact ties with `Stock` before `AffixedStock`, then slice index ASC.
    - Returns `(picks []ShopIngredientPick, ok bool)` where each `ShopIngredientPick` records pool (`Stock` vs `AffixedStock`), `ItemId`, `Quantity`, `UnitPrice`, and the concrete `items.Item` (preserving `CraftedData` / `MakerName` / `MaterialQuality` for `AffixedStock` picks).
- **Atomic deduction helper (`shops.ConsumeShopIngredients(shopInv, picks, round) ([]items.Item, bool)`):**
  - Encapsulates all mutation inside `internal/shops` (so `mobs/crafter.go` NEVER touches raw `AffixedStock` slice indices!):
    - Pre-validates that every `Stock` pick still has enough units and every `AffixedStock` pick (matched by stable `Item.UUID` / entry identity) is still present; if anything fails, mutates **nothing** and returns `(nil, false)`.
    - Deducts `Stock` picks via `RemoveStockAtRound` (incrementing `ConsumedByCrafterCount`) and removes `AffixedStock` picks cleanly, returning the exact slice of consumed `items.Item` (including live `CraftedData` for multi-stage assembly!).
- **All shop/mob callers unified:**
  - `HasMaterialsWithReservePct`, `HasMaterialsWithReserve`, `MaterialCost`, `EvaluateCraftOptions` (also counting `AffixedStock` toward output cap for staged recipes, matching `pickSelfGearRecipe`), and `mobs.executeCraft` all call `ResolveRecipeIngredients` (+ `ConsumeShopIngredients` in `executeCraft`).
  - Retain `shops.FindStockedIngredient(shopInv, tag)` as a thin compatibility helper so existing callers/tests stay green.

---

## 7. Agent Post-Brainstorm Decisions

Flagged explicitly for owner confirmation during Spec Review:
1. **Split into 2 sequenced PRs (PR 1: Player Craft Menu; PR 2: NPC Shop `MaterialCategory` & `AffixedStock`):** Honors `AGENTS.md` subsystem separation cleanly.
2. **Confirm-summary safety on single-option `MaterialCategory` recipes:** Pure legacy `ItemTag` recipes with 1 option skip all prompts; `MaterialCategory` recipes always show at least the 1-tap `AskConfirm` summary so a player with only 1 rare ingot in storage never burns it accidentally.
3. **Per-unit prompting on multi-unit slots (`1 of 2`, `2 of 2`):** Naturally handles both all-same and deliberate mixes (`Mithril + Iron`), auto-skipping remaining units if only 1 option stays available.
4. **Deferred CLI `with <mat>` shortcut:** Kept out of CE-6b in favor of the interactive menu; can be added trivially later on top of `IngredientChoiceKey`.

---

## 8. Scope / Out of Scope

**In scope (`CE-6b`):**
- **PR 1:** Constrained `IngredientChoiceKey` solver & `EnumerateSlotOptions` (`internal/crafting`), `activity.SelectedMaterial` (`internal/state/activity`), `ValidateCraftPreconditions` & `InitiateCraftWithChoices` (`internal/actions`), multi-round selected-material completion (`internal/hooks`), interactive non-modal `AskMenu`/`AskConfirm` craft flow (`internal/usercommands`), `context.md` updates, `docs/PATCH_NOTES.md`, `docs/README.md`, `docs/roadmaps/CURRENT_BACKLOG.md`, boot check, SOP #6 live playtest.
- **PR 2:** Unified `shops.ResolveRecipeIngredients` + atomic `shops.ConsumeShopIngredients` across `internal/shops` and `internal/mobs/crafter.go`, `context.md` updates, `docs/roadmaps/CURRENT_BACKLOG.md`, boot check.

**Out of scope:**
- Rewriting discipline recipe YAMLs to `MaterialCategory` / multi-stage component+assembly (`CE-6c` `#1132` through `CE-11` `#1137`).
- CLI `craft <recipe> with <mat>` shorthand parser.
- Custom cauldron/staging-bag container entities.

---

## 9. Testing & Guards

- **PR 1 tests & guards:**
  - `internal/crafting`: Constrained `origPos` matching (verifying MRV reordering never misaligns `choices[origPos]`), dead-end pruning in `EnumerateSlotOptions`, `ItemUuid` disambiguation of two crafted components sharing a base `ItemId`, `RequireOwnComponents`, max-1 Unique T6 cap, exact chosen storage pull, and nil-choices backward compatibility.
  - `internal/usercommands`, `internal/actions`, `internal/hooks`:
    - Pure `ItemTag` single-option craft skips prompt completely.
    - Single-option `MaterialCategory` craft shows 1-tap `AskConfirm` summary before pulling/consuming.
    - Multi-option craft opens non-modal `AskMenu` with quality/maker/count/source labels and pinned `Leave: true` `Cancel`, passes an end-to-end touchscreen `buttons.BuildTop` / `buttons.Press` round-trip test (Interact -> Craft -> Recipe tap -> `StatePrompt` menu tap -> `AskConfirm` tap -> craft starts + `SetLastCraft`), revalidates mid-prompt inventory changes, aborts cleanly on storage-pull failure (encumbrance), and cancels cleanly on `cancel`/non-answer/combat without moving storage.
    - Chosen materials propagate through **all 3 paths**: instant crafts, multi-round crafts (with clean abort if dropped mid-craft), and `craftEnchanting` (with target-slot validation before menu/storage pull).
    - `craft_storage_order_test.go` invariant preserved and strengthened.
- **PR 2 tests & guards:**
  - `internal/shops`: `ResolveRecipeIngredients` backtracking under multi-slot contention, `ItemTag` + `MaterialCategory`, `Stock` (`reservePct` floor 1 vs fixed `reserve == 0`) + `AffixedStock` (reserve 0, cheapest `EffectiveValue()`, `RequireOwnComponents` on both pools), max-1 Unique T6 cap, `ConsumeShopIngredients` atomicity (all-or-nothing rollback/pre-check).
  - `internal/mobs`: `executeCraft` multi-stage assembly consuming crafted components from `AffixedStock` with live `CraftedData` preserved into `CompleteCraft`, and `EvaluateCraftOptions` / `MaterialCost` / `HasMaterialsWithReservePct` / `executeCraft` lockstep parity.
- **Pre-push SOP gates (both PRs):** `gofmt -l internal/ modules/`, `go build ./...`, `tools/lint.sh` (`0 issues`), `tools/context_md_audit.py` (`0` phantom symbols), `Logging.LogToFile: false` in `_datafiles/config.yaml`, `docs/PATCH_NOTES.md` (no raw numbers, no em dashes), detached-worktree boot check (`Server Ready` x1, `0` panics), SOP #6 live playtest on PR 1, Council of Skeptics CAR on both PRs.

---

## 10. Definition of Done

- A player carrying or banking multiple materials/components for a `MaterialCategory` recipe can run `craft <recipe>`, see an explicit numbered menu of every valid option with quality, maker/component summary, count, and carried/storage location (on desktop and touchscreen), confirm their choices, pull only the chosen items from storage, and craft using those exact materials across instant, multi-round, and enchanting recipes — with zero silent rare-material burns.
- Unambiguous legacy `ItemTag` recipes remain single-command with zero extra prompts.
- An NPC crafter with `MaterialCategory` component and assembly recipes can forge components into `AffixedStock` and assemble them into finished gear on subsequent ticks through one backtracking resolver and atomic deduction boundary, with zero stock/price/deduction drift or reserve deadlock.
- Boot check, SOP #6 live playtest, CAR, and GitHub CI all pass across both PRs.
