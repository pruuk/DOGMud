# Spec: CE-4 — Salvaging Rework (Finished → Components → Materials)

- **Issue / Epic:** `#1130` (Parent: `#1126`)
- **Status:** `Approved` (Revised after Council of Skeptics BAR `rev_499991a677674a4a9c7a1f6bb1f8ce5e`)
- **Roadmap:** `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`
- **Depends on:** CE-1 (`#1127`, PR `#1140`), CE-3 (`#1129`, PRs `#1143` & `#1144`)

## 1. Intent

Unify manual item salvaging (`salvage <item>`) and failed-craft auto-salvage
(`CompleteCraft` → `SalvageFailedCraft`) onto a single valuation- and
provenance-aware salvage engine:
- Salvaging a **staged finished piece** (`assembly` / `capstone`) breaks it
  back into its **crafted components** with a ruin roll and compounding value
  decay (`WasSalvaged = true`), preserving each component's `Name`,
  `StatBiases`, `MakerName`, and underlying material `Inputs` so surviving
  components can be reused in a new assembly OR broken down further into
  materials.
- Salvaging a **crafted component** (`component`, including directly from the
  component bag), a **single-stage crafted item** (`single`), or raw/refined
  inputs in a **failed craft** runs the same unified salvage mechanism with a
  configurable 3-way per-material outcome distribution (**50% retain quality /
  25% downgrade quality where `Poor` bricks / 25% brick**, validated to sum to
  `100%`).
- Legacy crafted items (`CraftedData == nil`, recipe reverse lookup or
  `SalvageReturns`), spoiled/declining potions, corpse salvaging, and quest
  gear (`IsQuestGiven()`) continue working cleanly, while non-crafted instance/
  drop loot stays non-salvageable for now.

## 2. Verified Facts

- `_datafiles/config.yaml` (live shipped values, per `dogmud-balance-config`):
  - `SalvageFloor: 0.15` (line 2008)
  - `CraftFailSalvageRecoveryChance: 0.35` (line 2022)
  - `CraftFailComponentValueDecay: 0.75` (line 2023)
  - `SalvageGoldPerRound: 10` (line 1633), `SalvageMaxRounds: 5` (line 1634)
- `internal/items/crafted_meta.go:10-80` — `MaterialQuality` is `uint8` where
  zero-value `0 == QualityStandard`, `1 == QualityPoor`, `2 == QualityFine`
  (so an unset quality is always `QualityStandard`, never empty string).
  `CraftedMeta` records `CraftStage`, `WasSalvaged`, `UsedSalvagedParts`, and
  `Inputs []CraftInputRecord`. `CraftInputRecord` currently stores `ItemId`,
  `Name`, `ComponentTag`, `Quality`, `Value`, `Quantity`, `StatBiases`, and
  `WasSalvaged`, and does not yet record `CraftStage`, `MakerName`, or nested
  `SubInputs`.
- `internal/crafting/complete.go:137-166` — `buildCraftInputRecords` snapshots
  each consumed `items.Item` into a `CraftInputRecord`. Per the CE-1 owner
  ruling (2026-12-29), failed staged crafts auto-salvage inline in a single
  craft command via `SalvageFailedCraft` rather than minting a separate junk
  item.
- `internal/crafting/outcome.go:142-190` — `SalvageFailedCraft` /
  `SalvageFailedCraftWith` already implements failed-craft recovery using
  `CraftFailSalvageRecoveryChance` (`0.35`), `CraftFailComponentValueDecay`
  (`0.75`), and `RunSalvageContest`, but currently overloads `salvageScore <= 0`
  to bypass contests and returns surviving raw materials at unchanged quality.
- `internal/actions/salvage.go:308-438` — `salvageItem` currently ignores
  `targetItem.CraftedData`, falling back solely to `spoiledPotion`,
  `crafting.GetRecipeByOutputItemId(itemId)`, or `spec.SalvageReturns`. Corpse
  salvage (`salvageCorpse`) and item salvage (`salvageItem`) already share
  `actions.Salvage`, `crafting.RunSalvageContest`, `crafting.CalcSalvageRounds`,
  and `acquire.AcquireSalvage`.
- `internal/usercommands/salvage.go:79,245-256` — `salvageYields(itm)` does
  not yet recognize `CraftedData != nil && len(CraftedData.Inputs) > 0`, and
  `salvageableSource(where)` currently excludes `characters.InComponentBag`
  (where `is_component: true` crafted components are auto-routed).

## 3. Prior Art & Unification Plan

- **Single Salvage Engine (`internal/crafting/outcome.go` + `salvage.go`):**
  Unify `SalvageFailedCraft` (failed staged craft auto-salvage) and manual
  `salvageItem` (staged crafted items & components) onto one pure function
  `SalvageInputsWith` (called by `SalvageFailedCraft` and `SalvageCraftedItem`),
  replacing the overloaded `salvageScore <= 0` bypass with an explicit
  `useContest bool` flag so a 0-score salvager never bypasses contests.
- **Single Eligibility, Difficulty & Rounds Helpers (`internal/crafting` + `internal/usercommands`):**
  - `crafting.IsSalvageableCraftedItem(it items.Item) bool` — single predicate
    checking `it.CraftedData != nil && len(it.CraftedData.Inputs) > 0`.
  - `crafting.SalvageDifficultyForItem(it items.Item) float64` &
    `crafting.SalvageTotalGoldValue(it items.Item, isSpoiledPotion bool) int` —
    encapsulate all `CraftedMeta` tier/value traversal inside `internal/crafting`
    so `actions/salvage.go` and `usercommands/salvage.go` never inspect
    `CraftedMeta` internals directly.
  - `salvageYields` (shared by `usercommands/salvage.go` and touch-deck
    `Items` menu) calls `crafting.IsSalvageableCraftedItem(it)` alongside
    legacy recipe / `SalvageReturns` / `spoiledPotion`.
- **Single Reconstruction Helper (`ReconstructCraftInputs`):**
  Converts `CraftedMeta.Inputs` back into concrete `[]items.Item` inputs
  (preserving `Name`, `CraftStage`, `MakerName`, `Value`, `StatBiases`, and
  `SubInputs`), with safe fallback classification for any pre-CE-4 records
  whose `CraftStage` was empty, then feeds them into the exact same
  `SalvageInputs` core.
- **Corpse Salvage Boundary (Explicit Roadmap Alignment):**
  Corpse salvage (`salvageCorpse`) and item salvage (`salvageItem`) already
  share `actions.Salvage`, `crafting.RunSalvageContest`, `CalcSalvageRounds`,
  and `acquire.AcquireSalvage`. Corpse salvage's gathering-quality stamping
  (`storeCorpseRecovered`) stays intentionally separate from crafted-item
  decomposition (`SalvageInputs`) because corpses produce newly gathered raw
  materials (CE-3) rather than decaying crafted components.

## 4. User Rulings

- **Q1 (Per-Material Quality Outcome on Salvage):** 50% chance to retain
  quality, 25% chance to downgrade 1 quality grade (`Fine → Standard`,
  `Standard → Poor`; `Poor` bricks because there is no lower grade), and 25%
  chance to brick outright — configurable in `BalanceConfig` and validated to
  sum to `100%` (`1.0`).
  → **Ruling:** Confirmed (`0.50 / 0.25 / 0.25`, sum == `1.0`).
- **Q2 (Unified Mechanism for Manual Salvage & Failed-Craft Auto-Salvage):**
  Use the **same** mechanism and balance knobs for both failed-craft
  auto-salvage and manual `salvage` of crafted items/components.
  → **Ruling:** Confirmed (single shared mechanism & knobs).
- **Q3 (Multi-Hop Reuse & Non-Crafted Loot Scope):**
  - Components salvaged from finished pieces can be reused in new assemblies
    as long as they don't brick (with compounding value decay on re-salvage),
    and can also be salvaged down into their underlying raw materials.
  - Non-crafted instance/drop loot stays non-salvageable for now (out of scope
    for CE-4).
  → **Ruling:** Confirmed.

## 5. What the User Gets

- **Real component recovery from finished gear:** Salvaging a multi-stage
  crafted item returns surviving crafted components (`WasSalvaged = true`,
  decayed value, original name, maker mark, and material biases preserved)
  that can be reused in a new assembly or broken down further into materials.
- **Component & single-stage breakdown with configurable 50/25/25 odds:**
  Salvaging a crafted component (straight from the component bag or backpack)
  or single-stage crafted piece recovers surviving materials with 50% retain /
  25% downgrade (`Poor` bricks) / 25% brick on won salvage contests.
- **Consistent failed-craft auto-salvage:** Failed staged crafts run through
  the exact same component decay and 50/25/25 material quality/brick rules as
  manual `salvage`.
- **Zero regressions:** Legacy `CraftedData == nil` recipes, corpse salvage,
  spoiled potions, quest gear (0 recovery), and non-crafted drop loot (refused)
  preserve their exact contracts.

## 6. Design Outline

### 6.1 Balance Config Knobs (`internal/configs`, `_datafiles/config.yaml`)
- Add 3 float knobs to `Balance` and `_datafiles/config.yaml`:
  - `SalvageMaterialRetainChance` (`ConfigFloat`, shipped `0.50`)
  - `SalvageMaterialDowngradeChance` (`ConfigFloat`, shipped `0.25`)
  - `SalvageMaterialBrickChance` (`ConfigFloat`, shipped `0.25`)
- Validation & sentinel rules:
  - Pre-seed all 3 with an internal sentinel (`-1`) in `newUnloadedConfig()`
    so explicit `0` (e.g., `1.0 / 0.0 / 0.0`) is legal.
  - When **all 3** equal the unset sentinel (`-1`), default to `0.50 / 0.25 / 0.25`.
  - When **any** key is set: validate that all 3 are finite, in `[0.0, 1.0]`,
    and `abs(retain + downgrade + brick - 1.0) <= 1e-6`; otherwise reject/reset
    to defaults with a logged warning (and expose a strict validator helper
    `ValidateSalvageMaterialChances` tested by config guards so invalid/negative
    or non-100% triples never slip silently into `_datafiles/config.yaml`).
- Reuse live `_datafiles/config.yaml` knobs `CraftFailSalvageRecoveryChance`
  (`0.35`), `CraftFailComponentValueDecay` (`0.75`), and `SalvageFloor`
  (`0.15`) across both failed-craft auto-salvage and manual `salvage`.

### 6.2 `CraftInputRecord` Provenance for Multi-Hop Salvage (`internal/items/crafted_meta.go`, `internal/crafting/complete.go`)
- Extend `CraftInputRecord` with:
  - `CraftStage string` (`yaml:"craft_stage,omitempty"`)
  - `MakerName string` (`yaml:"maker_name,omitempty"`)
  - `SubInputs []CraftInputRecord` (`yaml:"sub_inputs,omitempty"`) — cloned up
    to `maxCraftInputDepth = 2` levels (supports both 2-stage and 3-stage
    component trees while strictly bounding YAML size).
- Update `CraftedMeta.Clone()` to deep-copy `SubInputs` (bounded by
  `maxCraftInputDepth`) and their `StatBiases`.
- Update `buildCraftInputRecords` in `internal/crafting/complete.go` to
  populate `CraftStage`, `MakerName`, and bounded `SubInputs` when
  `it.CraftedData != nil`, and preserve `it.GetSpec().Name` in `Name`.

### 6.3 Unified Salvage Core (`internal/crafting/outcome.go`, `internal/crafting/salvage.go`)
- **Single pure core `SalvageInputsWith`:**
  - Signature uses explicit `useContest bool` (no `salvageScore <= 0` bypass).
  - For each input item unit:
    1. **Contest gate (when `useContest == true`):** Must win
       `RunSalvageContest(salvageScore, salvageDiff).Success`; losing ruins
       the unit immediately.
    2. **Branch A — Crafted component (`it.CraftedData != nil`):**
       - Must also pass `roll() < componentRecoveryChance` (`CraftFailSalvageRecoveryChance: 0.35`).
       - Surviving component: clones `Spec` with `Spec.Value = max(round(prevVal * componentDecay), 1)`
         (`CraftFailComponentValueDecay: 0.75`), preserves `Spec.Name`,
         `MakerName`, `CraftStage`, `Inputs` (`SubInputs`), and `StatBiases`,
         and stamps `CraftedData.WasSalvaged = true`.
    3. **Branch B — Raw / refined material (`it.CraftedData == nil`):**
       - No second `0.35` cap on top of the 50/25/25 curve: rolls `qRoll := roll()`
         against `(retainChance, downgradeChance, brickChance)` (summing to `1.0`):
         - `qRoll < retainChance` → survives with `it.MaterialQuality` unchanged.
         - `qRoll < retainChance + downgradeChance` → steps down 1 grade:
           - `QualityFine → QualityStandard`
           - `QualityStandard` (including zero-value unset) `→ QualityPoor`
           - `QualityPoor → bricks` (destroyed).
         - Otherwise → bricks (destroyed).
- **`ReconstructCraftInputs(meta *items.CraftedMeta) []items.Item`:**
  - Expands each `CraftInputRecord` (`max(rec.Quantity, 1)` times):
    - Treated as a **crafted component** when `rec.CraftStage != ""` OR
      (pre-CE-4 compatibility) `rec.WasSalvaged || len(rec.SubInputs) > 0 || (recipe := GetRecipeByOutputItemId(rec.ItemId); recipe != nil && recipe.Stage == StageComponent)`.
    - Reconstructs component via `items.New(rec.ItemId)` with cloned `Spec`
      (`Spec.Value = max(rec.Value, 1)`, preserving `rec.Name` when non-empty),
      `MakerName = rec.MakerName`, and `CraftedData: &CraftedMeta{CraftStage: stage, WasSalvaged: rec.WasSalvaged, Inputs: clone(rec.SubInputs)}`.
    - Otherwise reconstructs raw/refined material via `items.New(rec.ItemId)`
      with `MaterialQuality = rec.Quality`.
- **`SalvageCraftedItem(target items.Item, salvageScore, salvageDiff float64) []items.Item`**
  and **`SalvageFailedCraft(consumed []items.Item, salvageScore, salvageDiff float64) []items.Item`**
  both delegate directly to `SalvageInputs` (passing `useContest: true` in live
  calls).

### 6.4 Manual `salvage` Command, Action & UI Wiring (`internal/crafting`, `internal/usercommands`, `internal/actions`)
- **Encapsulated helpers in `internal/crafting`:**
  - `IsSalvageableCraftedItem(it items.Item) bool`: `it.CraftedData != nil && len(it.CraftedData.Inputs) > 0`.
  - `SalvageDifficultyForItem(it items.Item) float64`: computes craft-matched
    salvage difficulty from `GetRecipeByOutputItemId(it.ItemId)` using the max
    `MaterialTier` across `it.CraftedData.Inputs` (when `CraftedData != nil`,
    neutral `1.0` otherwise), falling back to `FallbackSalvageDifficulty()`.
  - `SalvageTotalGoldValue(it items.Item, isSpoiledPotion bool) int`: returns
    `1` for spoiled potions, `max(it.EffectiveValue(), 1)` for staged crafted
    items (`IsSalvageableCraftedItem`), or legacy recipe/`SalvageReturns` sum.
- **`usercommands/salvage.go`:**
  - `salvageYields(itm)`: `crafting.IsSalvageableCraftedItem(itm) || GetRecipeByOutputItemId(spec.ItemId) != nil || len(spec.SalvageReturns) > 0 || salvageSpoiledPotion(itm)`.
  - Component-bag lookup: when `FindItem(rest)` misses in backpack/bandolier,
    search `user.Character.ComponentItems` ONLY for items passing
    `crafting.IsSalvageableCraftedItem(itm)` (plain raw materials in the
    component bag are never matched). `salvageableSource` accepts
    `characters.InComponentBag` ONLY when `crafting.IsSalvageableCraftedItem(itm)`
    is true!
  - `CalcSalvageRounds` uses `crafting.SalvageTotalGoldValue(itm, isSpoiledPotion)`.
  - Audit all `salvageYields` callers (including touch-deck `Items` panel) so
    button availability matches command eligibility.
- **`actions/salvage.go` (`salvageItem`):**
  - Keeps `IsQuestGiven()` 0-recovery destroy guard first (unchanged).
  - If `!spoiledPotion && crafting.IsSalvageableCraftedItem(targetItem)`:
    - Computes `salvageDiff := crafting.SalvageDifficultyForItem(targetItem)`.
    - Calls `recoveredItems := crafting.SalvageCraftedItem(targetItem, score, salvageDiff)`.
    - Removes `targetItem`, calls `actor.AwardResolved(len(recoveredItems) > 0, ...)`,
      delivers each recovered item via `acquire.AcquireOrDrop(..., acquire.AcquireSalvage)`,
      populates `result.MaterialIds`, and formats output via `formatRecoveredNames`
      (rendering `Poor`/`Fine` grades and component names cleanly).
  - Otherwise falls through to existing spoiled-potion / legacy recipe /
    `SalvageReturns` paths unchanged.
- **Help & Docs:**
  - Update `_datafiles/world/dogmud/templates/help/salvage.template` (80-char
    hard wrap, no raw balance numbers, no em dashes), `docs/PATCH_NOTES.md`,
    `docs/roadmaps/CURRENT_BACKLOG.md`, and touched `context.md` files.

## 7. Agent Post-Brainstorm Decisions

- Incorporated Council of Skeptics BAR (`rev_499991a677674a4a9c7a1f6bb1f8ce5e`)
  fixes: removed double-gating on Branch B materials (won contest → 50/25/25
  retain/downgrade/brick directly, so `1.0/0.0/0.0` retains 100% on won
  contests), replaced `salvageScore <= 0` bypass with explicit `useContest bool`,
  centralized `IsSalvageableCraftedItem` / `SalvageDifficultyForItem` /
  `SalvageTotalGoldValue` in `internal/crafting`, gated `InComponentBag` strictly
  on `IsSalvageableCraftedItem`, preserved component `Name` and pre-CE-4 record
  compatibility in `ReconstructCraftInputs`, raised `maxCraftInputDepth` to `2`,
  cited live `_datafiles/config.yaml` values, and completed Section 10 DoD.

## 8. Scope / Out of Scope

- **In scope (CE-4):**
  - `SalvageMaterialRetainChance` (`0.50`), `SalvageMaterialDowngradeChance`
    (`0.25`), `SalvageMaterialBrickChance` (`0.25`) config knobs + sum-to-1.0
    validation.
  - `CraftInputRecord` `CraftStage`, `MakerName`, and depth-bounded (`<= 2`)
    `SubInputs` provenance + `CraftedMeta.Clone()` update.
  - Unified `SalvageInputs` / `SalvageInputsWith` core (with explicit
    `useContest bool`) shared by `SalvageFailedCraft` and `SalvageCraftedItem`.
  - Encapsulated `IsSalvageableCraftedItem`, `SalvageDifficultyForItem`, and
    `SalvageTotalGoldValue` wired into `usercommands/salvage.go`,
    `actions/salvage.go`, and touch-deck `Items` panel.
  - Updated `help/salvage.template`, `docs/PATCH_NOTES.md`,
    `docs/roadmaps/CURRENT_BACKLOG.md`, and `context.md` files.
- **Out of scope (deferred to later slices):**
  - Salvaging non-crafted instance/drop loot (explicitly deferred by owner).
  - Dynamic salvaged-component naming & `look`/inspect prose for wear/maker's
    marks (CE-5).
  - Converting the 127 legacy recipes to multi-stage category recipes (CE-6..CE-11).

## 9. Testing & Guards (Belt and Suspenders)

- **Guards:**
  - Config guard (`internal/configs/config.balance_test.go`): verifies shipped
    `_datafiles/config.yaml` declares `SalvageMaterialRetainChance` (`0.50`),
    `SalvageMaterialDowngradeChance` (`0.25`), `SalvageMaterialBrickChance`
    (`0.25`); verifies `Validate()` rejects negative/NaN/Inf, partial unset,
    and sum != `1.0`, while accepting explicit `0` (`1.0 / 0.0 / 0.0`).
  - Depth-bound guard test verifying `SubInputs` never exceeds
    `maxCraftInputDepth = 2`.
  - `bauble_sweep_guard_test.go`, `item_walker_guard_test.go`, and
    `tools/context_md_audit.py` stay green.
- **Tests:**
  - `SalvageInputsWith` deterministic unit tests:
    - Crafted component survives with `Spec.Value == max(round(val * 0.75), 1)`
      and `WasSalvaged == true`, preserving `Name`, `CraftStage`, `MakerName`,
      `SubInputs`, and `StatBiases`; compounding decay works down to `1g` floor.
    - Material 3-way distribution: `qRoll < 0.50` retains quality, `0.50 <= qRoll < 0.75`
      downgrades (`Fine → Standard`, `Standard`/unset `→ Poor`, `Poor → bricks`),
      `qRoll >= 0.75` bricks; `1.0 / 0.0 / 0.0` retains 100% on won contests;
      `useContest: true` with `salvageScore == 0` still runs `RunSalvageContest`
      (never bypasses).
    - Pre-CE-4 `CraftInputRecord` (empty `CraftStage` with `WasSalvaged` or
      component output recipe) reconstructs cleanly as a crafted component.
    - Failed-craft auto-salvage (`CompleteCraft` failure path) exercises the
      exact same 50/25/25 material rule and component decay.
  - Multi-hop integration test: assemble finished piece from crafted component →
    salvage finished piece → recover `WasSalvaged` component → (a) reuse in
    second assembly (`UsedSalvagedParts = true`) AND (b) salvage recovered
    component all the way down into raw/refined materials.
  - `usercommands.Salvage` & `actions.Salvage` tests:
    - Salvaging a crafted component stored in `ComponentItems` succeeds; plain
      raw materials in `ComponentItems` are refused.
    - Legacy `CraftedData == nil` crafted item, spoiled potion, corpse salvage,
      quest-given gear (0 recovery), and non-crafted instance loot (refused)
      all preserve existing behavior.

## 10. Definition of Done

- [ ] `SalvageMaterialRetainChance`, `SalvageMaterialDowngradeChance`, and
      `SalvageMaterialBrickChance` (`0.50 / 0.25 / 0.25`) are configurable in
      `_datafiles/config.yaml` and strictly validated to sum to `100%`.
- [ ] Both failed-craft auto-salvage and manual `salvage` run through one
      shared salvage core (`SalvageInputs`), applying value decay +
      `WasSalvaged` to crafted components and the 50/25/25 retain/downgrade/
      brick rule to materials (with `Poor` bricking on downgrade).
- [ ] Salvaging a multi-stage finished piece recovers reusable crafted
      components that can be reused in new assemblies (with compounding decay
      if salvaged again) or salvaged down into raw/refined materials from
      backpack or component bag.
- [ ] Legacy recipes, corpse salvage, spoiled potions, quest gear, and
      non-crafted instance loot preserve their exact existing contracts.
- [ ] `help/salvage.template`, `docs/PATCH_NOTES.md`,
      `docs/roadmaps/CURRENT_BACKLOG.md`, and all touched `context.md` files
      are updated (verified by `tools/context_md_audit.py`), and an in-game
      playtest via `source-command-playtest` (SOP #6) verifies the updated
      `help salvage` and salvage flow before shipping.
