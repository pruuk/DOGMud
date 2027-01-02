# CE-6b: Interactive Craft Material Selection & NPC Shop `MaterialCategory` Support — Implementation Plan

**Issue:** `#1152` (Parent Epic `#1126`)
**Approved Spec:** `docs/superpowers/specs/2027-01-02-ce-6b-craft-material-selection-and-shop-categories-design.md`
**Date:** 2027-01-02

---

## Two-PR Execution Plan (Strict Subsystem Separation)

Per `AGENTS.md` and the approved spec, CE-6b ships as **two cleanly sequenced, single-concern PRs** off `master`:

- **PR 1 (`feature/1152-ce-6b-player-craft-menu`) — Stages 1–3:**
  - Player interactive craft material selection (`internal/crafting`, `internal/state/activity`, `internal/actions`, `internal/hooks`, `internal/usercommands`), full touchscreen `StatePrompt` parity (`Leave: true` pinned `Cancel`, `buttons.BuildTop`/`buttons.Press` round-trip test), `docs/PATCH_NOTES.md`, `docs/README.md`, `docs/roadmaps/CURRENT_BACKLOG.md`, detached-worktree boot check, mandatory SOP #6 live playtest, and CAR.
- **PR 2 (`feature/1152-ce-6b-shop-material-categories`) — Stage 4:**
  - Unified NPC shop `MaterialCategory` & `AffixedStock` backtracking resolver (`shops.ResolveRecipeIngredients`) + atomic deduction (`shops.ConsumeShopIngredients`) across `internal/shops` and `internal/mobs/crafter.go`, `context.md` + `CURRENT_BACKLOG.md` updates, detached-worktree boot check, CAR, and closing `#1152`.

---

## PR 1 — Stage 1: Constrained Slot Solver & Option Enumeration (`internal/crafting`)

**Files:**
- `internal/crafting/selection.go` (new)
- `internal/crafting/crafting.go` (extend `solveIngredientSlots` + `matchIngredientSlots`)
- `internal/crafting/selection_test.go` (new)
- `internal/crafting/context.md`

### Key Types & Signatures
```go
// IngredientChoiceKey uniquely identifies a selectable material or component.
// Homogeneous items (CraftedData == nil && Spec == nil) group by
// (ItemId, MaterialQuality, MakerName) with ItemUuid == "".
// Unique crafted/affixed items carry ItemUuid == item.UUID so two distinct
// crafted components sharing a base ItemId never alias.
type IngredientChoiceKey struct {
    ItemId          int
    MaterialQuality items.MaterialQuality
    MakerName       string
    ItemUuid        string
}

func ChoiceKeyForItem(it items.Item) IngredientChoiceKey
func (k IngredientChoiceKey) IsZero() bool
func (k IngredientChoiceKey) Matches(it items.Item) bool
func (k IngredientChoiceKey) Encode() string // deterministic menu.Entry.Id
func DecodeChoiceKey(raw string) (IngredientChoiceKey, bool)

type SlotOption struct {
    Key              IngredientChoiceKey
    DisplayName      string
    QualityLabel     string // empty when Standard
    MakerName        string
    ComponentSummary string // crafted component details when CraftedData != nil
    CarriedCount     int
    StorageCount     int
}

func EnumerateSlotOptions(
    recipe *RecipeSpec,
    origSlotIdx int,
    priorChoices []IngredientChoiceKey,
    inv, componentInv, storage []items.Item,
    crafterName string,
) []SlotOption

func HasIngredientsWithChoices(inv, componentInv []items.Item, recipe *RecipeSpec, choices []IngredientChoiceKey) (bool, string)
// HasIngredientsWithStorageAndChoices supports BOTH full choices (len == totalUnits)
// and prefix choices (len < totalUnits, leaving suffix slots unconstrained) so
// Stage 3 can revalidate recorded choices at every prompt re-entry step.
func HasIngredientsWithStorageAndChoices(inv, componentInv, storage []items.Item, recipe *RecipeSpec, crafterName string, choices []IngredientChoiceKey) (bool, string)
func SelectIngredientsWithChoices(inv, componentInv []items.Item, recipe *RecipeSpec, choices []IngredientChoiceKey) ([]items.Item, bool)
func ConsumeIngredientsWithChoices(inv, componentInv []items.Item, recipe *RecipeSpec, choices []IngredientChoiceKey) ([]items.Item, []items.Item, bool)
func PlanStoragePullWithChoices(recipe *RecipeSpec, inv, componentInv, storage []items.Item, crafterName string, choices []IngredientChoiceKey) ([]items.Item, bool)
func CheckOwnComponentsWithChoices(recipe *RecipeSpec, inv, componentInv []items.Item, crafterName string, choices []IngredientChoiceKey) (bool, string)
func CheckOwnComponentsWithStorage(recipe *RecipeSpec, inv, componentInv, storage []items.Item, crafterName string) (bool, string)
```

### Red (Tests First — `internal/crafting/selection_test.go`)
1. `TestChoiceKeyForItem_EncodeDecodeRoundTrip`: homogeneous items collapse (`ItemUuid == ""`), crafted components (`CraftedData != nil`) preserve distinct `ItemUuid`, `Encode`/`Decode` round-trips cleanly (including maker names with spaces/punctuation).
2. `TestSolveIngredientSlots_ConstrainedByOrigPosAcrossMRVReorder`: recipe with `[MaterialCategory("refined_metal"), ItemTag("iron-ingot")]` (MRV reorders `ItemTag` ahead of `MaterialCategory`); passing `choices = [mithrilKey, ironKey]` selects Mithril for `origPos=0` and Iron for `origPos=1`, proving `slot.origPos` indexing never drifts under MRV sorting.
3. `TestEnumerateSlotOptions_DeadEndPruningAndUniqueCap`:
   - Excludes a candidate for slot 0 that would starve slot 1 (contention dead-end).
   - Excludes a `MaterialTierUnique` (T6) `ItemId` already selected in `priorChoices`.
   - Excludes foreign-made crafted components when `RequireOwnComponents == true`.
   - Correctly splits `CarriedCount` vs `StorageCount` and sorts cheapest-first via `items.CompareCheapestMaterial`.
4. `TestPlanStoragePullWithChoices_PullsOnlyChosenItem`: player carries cheap Iron Ingot (`T1`) and banks Mithril Ingot (`T4`); choosing Mithril pulls Mithril from storage (does NOT short-circuit to carried Iron!).
5. `TestConsumeIngredientsWithChoices_FailsCleanlyIfMissing`: returns `(_, _, false)` without mutating slices if a chosen item vanished.

### Break / Stress Verification
- Temporarily index `constraints[slotIdx]` instead of `constraints[slot.origPos]` inside `solveIngredientSlots` -> confirm `TestSolveIngredientSlots_ConstrainedByOrigPosAcrossMRVReorder` fails; restore.
- Temporarily omit suffix satisfiability check in `EnumerateSlotOptions` -> confirm `TestEnumerateSlotOptions_DeadEndPruningAndUniqueCap` fails; restore.

### Green & Refactor
- Implement `selection.go` and extend `solveIngredientSlots` / `matchIngredientSlots` with `constraints []IngredientChoiceKey` (indexing strictly by `slot.origPos`).
- Delegate existing nil-choice APIs (`HasIngredients`, `SelectIngredients`, `ConsumeIngredients`, `PlanStoragePull`, `HasIngredientsWithStorage`, `CheckOwnComponents`) to the constrained core with `nil` constraints.
- Update `internal/crafting/context.md`; run `go test -count=1 ./internal/crafting/...`.

---

## PR 1 — Stage 2: Activity State, Preconditions & Multi-Round Binding (`internal/state/activity`, `internal/actions`, `internal/hooks`)

**Files:**
- `internal/state/activity/activity.go`, `internal/state/activity/context.md`
- `internal/actions/craft.go`, `internal/actions/craft_selection_test.go` (new), `internal/actions/context.md`
- `internal/hooks/NewRound_UserRoundTick.go`, `internal/hooks/craft_selection_test.go` (new), `internal/hooks/context.md`

### Key Types & Logic
```go
// internal/state/activity/activity.go (zero new imports!)
type SelectedMaterial struct {
    ItemId          int
    MaterialQuality string
    MakerName       string
    ItemUuid        string
}

type CraftingData struct {
    Reason            state.TransitionReason
    RecipeId          string
    RoundsTotal       int
    RoundsComplete    int
    TargetSlot        string
    SelectedMaterials []SelectedMaterial
}
```
- Export one shared converter pair in `internal/actions` (`SelectedMaterialsFromChoices` and `ChoicesFromSelectedMaterials`) reused by `actions`, `hooks`, and `usercommands` (zero duplicate converters).
- `actions.ValidateCraftPreconditions(actor Actor, recipe *crafting.RecipeSpec) CraftResult`: single authority for `TooDarkToCraft`, `AlreadyCrafting`, `RecipeNotKnown`, `SkillTooLow`, and `WrongStation`.
- `actions.InitiateCraftWithChoices(actor Actor, recipeName string, choices []crafting.IngredientChoiceKey) CraftResult`:
  - Calls `ValidateCraftPreconditions`.
  - Checks `HasIngredientsWithChoices` and `CheckOwnComponentsWithChoices`.
  - For instant crafts (`TimeRounds <= 0`): uses `SelectIngredientsWithChoices` and `ConsumeIngredientsWithChoices` on BOTH success and failed auto-salvage paths.
  - For multi-round crafts (`TimeRounds > 0`): converts `choices` into `CraftingData.SelectedMaterials` and transitions to `Crafting`.
- `actions.InitiateCraft(actor, recipeName)` delegates to `InitiateCraftWithChoices(actor, recipeName, nil)`.
- `internal/hooks/NewRound_UserRoundTick.go`:
  - Reads `cd.SelectedMaterials` -> `choices := choiceKeysFromActivity(cd.SelectedMaterials)`.
  - Calls `SelectIngredientsWithChoices` (and `ConsumeIngredientsWithChoices` on success/failure) for both normal crafts and multi-round enchanting.
  - If `len(choices) > 0` and `!ok` (a chosen item disappeared mid-craft): emits `"You no longer have the materials you selected for <recipe>."`, transitions activity to `Free`, and consumes nothing (no silent fallback to another material!).

### Red (Tests First)
1. `internal/actions/craft_selection_test.go`:
   - `TestInitiateCraftWithChoices_InstantCraftConsumesChosenOverCheaper`: player holds Iron + Mithril; `InitiateCraftWithChoices(..., [mithril])` consumes Mithril (leaving Iron intact) on both success and staged failure.
   - `TestInitiateCraftWithChoices_MultiRoundStoresSelectedMaterials`: verifies `CraftingData.SelectedMaterials` stores exact `ItemId`/`MaterialQuality`/`MakerName`/`ItemUuid`.
2. `internal/hooks/craft_selection_test.go`:
   - `TestTickUserCrafting_ConsumesSelectedMaterialsAtCompletion`: multi-round completion consumes the exact chosen Mithril instead of cheaper carried Iron.
   - `TestTickUserCrafting_AbortsCleanlyWhenSelectedMaterialDroppedMidCraft`: dropping Mithril mid-craft (while still carrying Iron) aborts with clear message and leaves Iron untouched!

### Break / Stress Verification
- Temporarily ignore `SelectedMaterials` in `NewRound_UserRoundTick.go` -> confirm both hook tests fail; restore.

### Green & Refactor
- Implement `SelectedMaterial`, `ValidateCraftPreconditions`, `InitiateCraftWithChoices`, and `NewRound_UserRoundTick.go` wiring.
- Update `internal/state/activity/context.md`, `internal/actions/context.md`, `internal/hooks/context.md`.
- Run `go test -count=1 ./internal/state/activity/... ./internal/actions/... ./internal/hooks/...`.

---

## PR 1 — Stage 3: Interactive Craft Menu, Touchscreen Parity, Docs, Boot Check & SOP #6 Playtest (`internal/usercommands`)

**Files:**
- `internal/usercommands/craft.go`, `internal/usercommands/craft_menu.go` (new), `internal/usercommands/craft_menu_test.go` (new), `internal/usercommands/craft_storage_order_test.go`, `internal/usercommands/context.md`
- `docs/PATCH_NOTES.md`, `docs/README.md`, `docs/roadmaps/CURRENT_BACKLOG.md`

### Key Flow (`craft_menu.go` & `craft.go`)
```go
// In Craft():
// 1. parseCraftInput(rest) -> recipe, specifier
// 2. Prompt-lifecycle safety: if an active craft prompt already exists
//    (user.GetPrompt() != nil && user.GetPrompt().Command == "craft"),
//    resume resolveCraftMaterialChoices FIRST so any failure clears the
//    prompt cleanly (never stranding an open prompt behind an early return).
// 3. Before opening a NEW prompt (when recipe != nil && len(recipe.Ingredients) > 0):
//      check ValidateCraftPreconditions + HasIngredientsWithStorage +
//      CheckOwnComponentsWithStorage (carried+storage);
//      if enchanting: pre-validate resolveEnchantSlot + reservation cap BEFORE
//      opening menu or pulling storage so invalid targets never strand reagents.
// 4. resolveCraftMaterialChoices(user, room, recipe, rest):
//      - If no active craft prompt AND recipe has NO MaterialCategory slot AND
//        every unit slot has <= 1 option:
//          return choices, ready=true (fast path, zero prompts!)
//      - Else open/resume NonModal prompt ("craft", rest) with SetAsideLine:
//          * Re-validate previously recorded choices in cmdPrompt.Recall ("slot_0"..)
//            via HasIngredientsWithStorageAndChoices (prefix check); if any
//            vanished mid-menu, ClearPrompt(), print "Your materials changed;
//            please start crafting again.", return nil, false.
//          * Walk origPos = 0..totalUnits-1:
//              - If already recorded in Recall, keep recorded key (never re-ask
//                or shift answered menu indices on live inventory changes!).
//              - Else EnumerateSlotOptions:
//                  * len == 1 -> auto-record in Recall without asking.
//                  * len > 1  -> AskMenu with Default: "cancel", Cancel entry
//                    with Leave: true (pinned word button on touchscreen!),
//                    rich labels (DisplayName, quality, maker/component summary,
//                    xCount, [carried|storage|carried + storage]), and multi-unit
//                    headings ("Choose <slot> (1 of 2) for <recipe>:").
//          * AskConfirm summary listing every chosen material + source.
//          * On confirm: ClearPrompt(), re-validate ValidateCraftPreconditions
//            and HasIngredientsWithStorageAndChoices (full choices), return choices, true.
//          * On cancel/no: ClearPrompt(), print "Crafting cancelled.", return nil, false.
// 5. ensureComponentsFromStorageWithChoices(user, room, recipe, choices) -> ok bool
//      if !ok (encumbrance or mid-prompt loss): abort cleanly without dispatching!
// 6. Dispatch craftEnchanting(specifier, recipe, choices, user, room) or
//      actions.InitiateCraftWithChoices(actor, recipe.RecipeId, choices)
```
- Note on `craft_storage_order_test.go`: update/strengthen to verify that `ensureComponentsFromStorageWithChoices` precedes EVERY dispatch (`craftEnchanting`, `actions.InitiateCraftWithChoices`) and that no unhandled dispatch path skips storage pull.
- Note on `buttons.SetLastCraft`: unchanged — recorded when crafting initiates or completes immediately, so tapping **Craft** on touchscreen repeats the recipe and re-opens the menu cleanly.

### Red (Tests First — `internal/usercommands/craft_menu_test.go`)
1. `TestCraftMenu_PureItemTagSingleOptionSkipsPrompt`: unambiguous legacy `ItemTag` craft starts immediately with `user.GetPrompt() == nil`.
2. `TestCraftMenu_SingleOptionMaterialCategoryShowsConfirm`: player holding only 1 Adamantium Ingot in storage for a `MaterialCategory` recipe gets the 1-tap `AskConfirm` summary; cancelling leaves storage untouched, confirming pulls Adamantium and starts craft.
3. `TestCraftMenu_MultiOptionSelectionAndTouchscreenRoundTrip`:
   - Full touchscreen `buttons.BuildTop` + `buttons.Press` round-trip:
     - Tap **Interact -> Craft -> `<Recipe>`** -> deck enters `StatePrompt`.
     - Verify numbered buttons (`1`, `2`, ...) have rich `Aria` (display name, quality, count, source) and `Cancel` is **pinned** (`Pin: true`, word label `"Cancel"`).
     - Tap choice button -> deck transitions to `AskConfirm` in `StatePrompt`.
     - Tap confirm button -> storage pulls ONLY chosen item, craft initiates with `SelectedMaterials`, and `buttons.LastCraftOf` records the recipe.
4. `TestCraftMenu_MultiUnitPromptingAndCancel`: 2-unit `refined_metal` slot prompts `(1 of 2)` and `(2 of 2)` (verifying both all-same and deliberate `Mithril + Iron` mix, plus auto-skip when only 1 choice remains for unit 2); cancelling at `AskMenu` (`"cancel"` or Enter/`Default: "cancel"`) or `"no"` at `AskConfirm` prints `"Crafting cancelled."`, clears prompt, and moves nothing from storage.
5. `TestCraftMenu_MidPromptMutationAndEncumbranceAbort`: removing a chosen item between menu step 1 and confirm clears the prompt and prints `"Your materials changed; please start crafting again."`; an over-encumbered player failing `ensureComponentsFromStorageWithChoices` aborts cleanly before `InitiateCraftWithChoices` runs.
6. `TestCraftMenu_NonModalCancelOnOtherCommand`: typing `"look"` or `"north"` while menu is open closes prompt cleanly with `SetAsideLine` and moves nothing from storage.
7. `TestCraftMenu_EnchantingValidatesTargetBeforeMenuAndPropagatesChoices`: invalid enchanting target refuses before opening menu/pulling storage; valid enchanting target propagates chosen reagents into `completeCraft` / `CraftingData.SelectedMaterials`.

### Break / Stress Verification
- Temporarily remove `Leave: true` from `Cancel` entry -> confirm `TestCraftMenu_MultiOptionSelectionAndTouchscreenRoundTrip` fails on `Pin: true`; restore.
- Temporarily skip confirm on single-option `MaterialCategory` -> confirm `TestCraftMenu_SingleOptionMaterialCategoryShowsConfirm` fails; restore.

### PR 1 Verification & Ship
1. `gofmt -l internal/ modules/`, `go build ./...`, `go test -count=1 ./internal/{crafting,state/activity,actions,hooks,usercommands,buttons}/...`, `tools/lint.sh` (`0 issues`), `tools/context_md_audit.py` (`0` phantoms in touched packages), `Logging.LogToFile: false`.
2. Update `docs/PATCH_NOTES.md` (dated, player-facing, no raw numbers, no em dashes), `docs/README.md`, `docs/roadmaps/CURRENT_BACKLOG.md`.
3. Detached-worktree boot check (`C:/tmp/dogmud-boot-check/boot-check.exe`): `Server Ready` x1, `0` panics, clean up worktree.
4. **Mandatory SOP #6 `source-command-playtest`:** Live telnet verification of `craft` menu flow (multi-option choice, cancel leaving storage intact, confirm starting craft) + unambiguous legacy fast-path.
5. Council of Skeptics CAR (`mode: "car"`, `diff: "origin/master..HEAD"`), resolve actionable findings, push, open PR 1 (`--repo pruuk/DOGMud --base master`), verify CI green, merge (`--merge --delete-branch`), sync `master`, check `refs/tags/master`.

---

## PR 2 — Stage 4: Unified NPC Shop `MaterialCategory` & `AffixedStock` Resolution (`internal/shops`, `internal/mobs`)

**Files:**
- `internal/shops/ingredient_lookup.go`, `internal/shops/ingredient_lookup_test.go`
- `internal/shops/craftdecision.go`, `internal/shops/craftdecision_test.go`
- `internal/shops/context.md`
- `internal/mobs/crafter.go`, `internal/mobs/crafter_test.go`, `internal/mobs/context.md`
- `docs/roadmaps/CURRENT_BACKLOG.md`

### Key Types & Logic
```go
type ReserveMode int
const (
    ReservePercent ReserveMode = iota // max(1, int(MaxStock * reserveVal)) on Stock; 0 on AffixedStock
    ReserveFixed                      // exact int(reserveVal) on Stock (honors 0!); 0 on AffixedStock
)

// ShopIngredientPick represents ONE concrete unit selected from shopInv
// (1 pick == 1 item, so len(picks) == total recipe units and DearestMaterialTier
// / ConsumedByCrafterCount are always exact).
type ShopIngredientPick struct {
    FromAffixed bool
    ItemId      int
    ItemUuid    string     // stable identity for AffixedStock removal (never raw slice index!)
    UnitPrice   int
    Item        items.Item // full concrete item (preserves CraftedData/MakerName/MaterialQuality)
}

func ResolveRecipeIngredients(
    recipe *crafting.RecipeSpec,
    shopInv *ShopInventory,
    cfg PricingConfig,
    mode ReserveMode,
    reserveVal float64,
    crafterName string,
) ([]ShopIngredientPick, bool)

// ConsumeShopIngredients atomically deducts picks from shopInv.
// Pre-validates aggregated Stock counts per ItemId and every AffixedStock
// ItemUuid before mutating anything; returns (nil, false) with zero mutations
// if any pick is no longer available. Deducts Stock via
// shopInv.RemoveStockAtRound(itemId, qty, round) and increments
// shopInv.ConsumedByCrafterCount += removed; removes AffixedStock by ItemUuid
// and returns the exact len(picks) slice of consumed items.Item.
func ConsumeShopIngredients(shopInv *ShopInventory, picks []ShopIngredientPick, round uint64) ([]items.Item, bool)
```
- **Caller reserve contracts:**
  - `HasMaterialsWithReserve`: `ReserveFixed, float64(reserve)` (honors `reserve == 0`).
  - `HasMaterialsWithReservePct`, `EvaluateCraftOptions`, `mobs.executeCraft`: `ReservePercent, reservePct` (`max(1, int(MaxStock*reservePct))` on `Stock`, `0` on `AffixedStock`).
  - `MaterialCost`: `ReserveFixed, 0` (prices the cheapest available ingredients across `Stock` and `AffixedStock`).
  - `EvaluateCraftOptions`: counts `AffixedStock` toward output stock cap for staged recipes (matching `pickSelfGearRecipe`).
- `ResolveRecipeIngredients` uses bounded backtracking mirroring `crafting.solveIngredientSlots`:
  - `ItemTag` slots before `MaterialCategory` slots, then MRV.
  - Candidate ordering via `items.CompareCheapestMaterial`, tie-breaking `Stock` before `AffixedStock`, then slice index ASC.
  - `RequireOwnComponents` enforced on BOTH `Stock` (ineligible for craftable component tags) and `AffixedStock` (`MakerName == crafterName`).
  - Max-1 `MaterialTierUnique` (T6) `ItemId` cap across all slots.
  - Cross-slot tracking of remaining `Stock` units and used `AffixedStock` entries.
- Unify `HasMaterialsWithReservePct`, `HasMaterialsWithReserve`, `MaterialCost`, `EvaluateCraftOptions` (including `AffixedStock` output cap for staged recipes), and `mobs.executeCraft` onto `ResolveRecipeIngredients` + `ConsumeShopIngredients`.
- Keep `shops.FindStockedIngredient(shopInv, tag)` as a thin compatibility helper.

### Red (Tests First)
1. `internal/shops/ingredient_lookup_test.go`:
   - `TestResolveRecipeIngredients_MaterialCategoryAndStockReserve`: picks cheapest tier matching `MaterialCategory` in `Stock` while honoring `ReservePercent` (floor 1) and `ReserveFixed` (including `0`).
   - `TestResolveRecipeIngredients_AffixedStockReserveZeroAndOwnComponents`: resolves crafted `comp_blade`/`comp_hilt` from `AffixedStock` at reserve 0, cheapest `EffectiveValue()` first, skipping foreign-made components when `RequireOwnComponents` is true (and rejecting unmarked `Stock`).
   - `TestResolveRecipeIngredients_MultiSlotContentionBacktracking`: two slots sharing a `MaterialCategory` or overlapping `ItemTag`/`MaterialCategory` backtrack cleanly without double-spending stock.
   - `TestResolveRecipeIngredients_MaxOneUniqueCap`: rejects recipes needing 2 of the same T6 `ItemId`.
   - `TestConsumeShopIngredients_AtomicPreCheckAndAffixedOrder`: removes multiple `AffixedStock` items cleanly by `ItemUuid` preserving `CraftedData`, and performs zero mutations if any pick is missing.
2. `internal/shops/craftdecision_test.go`:
   - `TestMaterialCost_MaterialCategoryAndAffixedStock`: prices `MaterialCategory` picks from `Stock` (`CalcSellPrice`) and `AffixedStock` (`entry.Price`/`EffectiveValue()`).
   - `TestEvaluateCraftOptions_MaterialCategoryAndStagedAffixedCap`: admits profitable `MaterialCategory` / `AffixedStock` recipes and skips staged recipes already at `ShopAffixedStockCap`.
3. `internal/mobs/crafter_test.go`:
   - `TestExecuteCraft_MultiStageAssemblyFromAffixedStock`: NPC smith forges component into `AffixedStock`, then next tick assembles finished weapon consuming that exact `AffixedStock` component with `CraftedData` intact, incrementing `ConsumedByCrafterCount` for `Stock` deductions!

### Break / Stress Verification
- Temporarily clamp `ReserveFixed` to `max(reserve, 1)` -> confirm `TestResolveRecipeIngredients_MaterialCategoryAndStockReserve` (`reserve == 0`) fails; restore.
- Temporarily skip pre-validation in `ConsumeShopIngredients` -> confirm atomicity test fails; restore.

### PR 2 Verification & Ship
1. `gofmt -l internal/ modules/`, `go build ./...`, `go test -count=1 ./internal/{shops,mobs,crafting,guards}/...`, `tools/lint.sh` (`0 issues`), `tools/context_md_audit.py` (`0` phantoms in touched packages), `Logging.LogToFile: false`.
2. Detached-worktree boot check (`C:/tmp/dogmud-boot-check/boot-check.exe`): `Server Ready` x1, `0` panics, clean up worktree.
3. Council of Skeptics CAR (`mode: "car"`, `diff: "origin/master..HEAD"`), resolve actionable findings, push, open PR 2 (`--repo pruuk/DOGMud --base master`, `Closes #1152`), verify CI green, merge (`--merge --delete-branch`), sync `master`, check `refs/tags/master`, confirm `#1152` closed.

---

## End-of-Plan Verification

- Full touched test suites + GitHub CI `-race` run pass across both PRs.
- Live SOP #6 playtest confirms interactive craft material selection works end-to-end (menu, cancel, confirm, storage pull, legacy fast-path).
- Short manual feel-check for the owner on desktop & phone/iPad after PR 1 merges: tap **Interact -> Craft** on a `MaterialCategory` recipe with multiple ingots across backpack/storage and verify the numbered menu + pinned `Cancel` + `AskConfirm` flow feels crisp.
