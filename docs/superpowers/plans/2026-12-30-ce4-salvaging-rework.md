# Plan: CE-4 — Salvaging Rework (Finished → Components → Materials)

- **Spec:** `docs/superpowers/specs/2026-12-30-ce4-salvaging-rework-design.md` (`Approved`)
- **Issue / Epic:** `#1130` (Parent: `#1126`)
- **Status:** `Approved` (Revised after Council of Skeptics BAR `rev_88d504eafb15a1180d2378877a614d4d`)

## Overview & Unification Targets

CE-4 ships as **one cohesive PR** (`feature/1130-ce4-salvaging-rework`, strictly scoped to CE-4 — the unrelated `docs/guides/DEPLOYMENT_GUIDE.md` IPv6/HTTP3 edit stays separate) across 3 discrete Red/Green/Refactor stages:

1. **Stage 1:** 3-way per-material salvage config knobs (`SalvageMaterialRetainChance: 0.50`, `SalvageMaterialDowngradeChance: 0.25`, `SalvageMaterialBrickChance: 0.25`) with sentinel defaults and strict sum-to-`1.0` validation in `internal/configs` + `_datafiles/config.yaml`.
2. **Stage 2:** `CraftInputRecord` multi-hop provenance (`CraftStage`, `MakerName`, single-owner `items.CloneCraftInputRecords` bounded to `MaxCraftInputDepth = 2`), `ReconstructCraftInputs` (preserving `Name`, `StatBiases`, `Quantity`, `MaterialQuality`, `MakerName`, `SubInputs`, and pre-CE-4 compatibility), unified `SalvageInputsWith` / `SalvageInputs` core (explicit `useContest bool`, replacing and deleting `SalvageFailedCraftWith`), `SalvageCraftedItem`, `SalvageFailedCraft` delegation, and encapsulated `IsSalvageableCraftedItem` / `SalvageDifficultyForItem` / `SalvageTotalGoldValue` helpers.
3. **Stage 3:** Manual `salvage` wiring in `internal/actions/salvage.go` (removal from `Items`/`PotionItems`/`ComponentItems`, `AwardResolved`, `MaterialIds`, 0-recovery handling, `formatRecoveredNames`), `internal/usercommands/salvage.go`, `touch_held.go` & `touch_targets.go` (component-bag crafted-component lookup + touch-deck `Items` button parity), updated `help/salvage.template`, `docs/PATCH_NOTES.md`, and `docs/roadmaps/CURRENT_BACKLOG.md`.

### Shared Helpers Reused / Unified
- `items.CloneCraftInputRecords(in []CraftInputRecord, maxDepth int)` (`internal/items/crafted_meta.go`) — single owner of `MaxCraftInputDepth = 2` deep-cloning, shared by `CraftedMeta.Clone()` and `crafting.buildCraftInputRecords`.
- `crafting.SalvageInputsWith` / `crafting.SalvageInputs` (`internal/crafting/outcome.go`) — single salvage core shared by `SalvageFailedCraft` and `SalvageCraftedItem` (deletes `SalvageFailedCraftWith`).
- `crafting.IsSalvageableCraftedItem`, `crafting.SalvageDifficultyForItem`, `crafting.SalvageTotalGoldValue` (`internal/crafting/salvage.go`) — single source of truth for crafted-item eligibility, difficulty, and round-gold valuation shared by `actions/salvage.go`, `usercommands/salvage.go`, `touch_held.go`, and `touch_targets.go`.
- `crafting.ReconstructCraftInputs` (`internal/crafting/outcome.go`) — reconstructs concrete `[]items.Item` from `CraftedMeta.Inputs` for the shared salvage core.
- `formatRecoveredNames` (`internal/actions/salvage.go`) — reused for staged crafted-item salvage narration so `Poor`/`Fine` grades and component names render cleanly.

---

## Stage 1: 3-Way Per-Material Salvage Config Knobs + Guards

**Files touched:**
- `internal/configs/config.balance.go`
- `internal/configs/config.balance.shops.go`
- `internal/configs/configs.go`
- `internal/configs/config.balance_test.go`
- `internal/configs/context.md`
- `_datafiles/config.yaml`

### 1. Red (Tests & Guards First)
- Add unit & shipped-config tests in `internal/configs/config.balance_test.go`:
  - Verify `_datafiles/config.yaml` explicitly declares `SalvageMaterialRetainChance: 0.50`, `SalvageMaterialDowngradeChance: 0.25`, and `SalvageMaterialBrickChance: 0.25` (and `Logging.LogToFile: false`).
  - Verify `Validate()` / `ValidateSalvageMaterialChances`:
    - All 3 unset (`-1` sentinels in `newUnloadedConfig()`) → default to `0.50 / 0.25 / 0.25`.
    - Legal explicit-zero triples (e.g. `1.0 / 0.0 / 0.0` or `0.50 / 0.50 / 0.0`) are preserved intact.
    - Rejects/resets any negative value (`-0.1 / 0.6 / 0.5`), NaN, Inf, partial unset (`0.50 / -1 / -1`), or sum != `1.0` (`0.50 / 0.30 / 0.30`).

### 2. Deliberate Break / Stress Check
- Temporarily allow `sum = 1.1` in `ValidateSalvageMaterialChances` → confirm the sum-to-1.0 test fails loudly; restore clean state.

### 3. Green (Minimal Implementation)
- Pre-seed all 3 fields to `-1` in `newUnloadedConfig()` (`internal/configs/configs.go`), add `ValidateSalvageMaterialChances` + validation in `validateShops()` (`internal/configs/config.balance.shops.go`), and add the 3 keys to `_datafiles/config.yaml`.
- Run: `go test ./internal/configs/...`

### 4. Refactor & Stage Exit
- Verify doc comments (`godoclint`), `gofmt -l internal/configs/`, update `internal/configs/context.md`.

---

## Stage 2: Multi-Hop `CraftInputRecord`, Unified `SalvageInputsWith` & Encapsulated Helpers

**Files touched:**
- `internal/items/crafted_meta.go`, `internal/items/crafted_meta_test.go`, `internal/items/context.md`
- `internal/crafting/complete.go`, `internal/crafting/complete_test.go`
- `internal/crafting/outcome.go`, `internal/crafting/outcome_test.go`
- `internal/crafting/salvage.go`, `internal/crafting/salvage_test.go`
- `internal/crafting/context.md`
- `internal/guards/sight_penalty_guard_test.go`

### 1. Red (Tests & Guards First)
- **`internal/items/crafted_meta_test.go`:**
  - `CraftInputRecord` carries `CraftStage`, `MakerName`, and `SubInputs []CraftInputRecord`.
  - Single-owner `items.CloneCraftInputRecords(in, MaxCraftInputDepth)` (`MaxCraftInputDepth = 2`) deep-copies `SubInputs` and `StatBiases` without aliasing and truncates nesting beyond depth 2; `CraftedMeta.Clone()` delegates to it.
- **`internal/crafting/outcome_test.go` & `complete_test.go`:**
  - `buildCraftInputRecords` delegates sub-input cloning to `items.CloneCraftInputRecords(..., items.MaxCraftInputDepth)` and populates `CraftStage`, `MakerName`, `Name` (`it.GetSpec().Name`), `StatBiases`, and bounded `SubInputs`.
  - 3-stage component→sub-assembly→capstone provenance test verifying depth-2 preservation and depth-3 truncation.
  - `SalvageInputsWith` (explicit `UseContest bool`; `MaterialRetainChance` and `MaterialDowngradeChance` — brick is the complement `1 - retain - downgrade`, no dead third field):
    - **Branch A (crafted component):** Requires `RunSalvageContest` (when `UseContest == true`) AND `roll() < ComponentRecoveryChance`; surviving component has `Spec.Value = max(round(prevVal * ComponentValueDecay), 1)`, `CraftedData.WasSalvaged = true`, and preserves `Name`, `CraftStage`, `MakerName`, `SubInputs`, and `StatBiases`.
    - **Compounding decay:** Salvaging a component twice decays value twice (`0.75 * 0.75`), clamped to `1g`.
    - **Branch B (raw/refined material):** Requires `RunSalvageContest` (when `UseContest == true`) with NO second `0.35` cap; rolls `qRoll := roll()`:
      - `qRoll < retain` → retains quality (`Fine → Fine`, `Standard → Standard`, `Poor → Poor`).
      - `retain <= qRoll < retain+downgrade` → downgrades (`Fine → Standard`, `Standard`/zero `→ Poor`, `Poor → bricks`).
      - `qRoll >= retain+downgrade` → bricks.
      - With `1.0 / 0.0`, 100% of won contests retain quality.
    - **`UseContest: true` with `SalvageScore == 0`:** Still runs `RunSalvageContest` (never bypasses!).
  - **`ReconstructCraftInputs`:**
    - Expands `max(rec.Quantity, 1)` units per record.
    - Reconstructs crafted components with `Spec.Name = rec.Name`, `Spec.Value = max(rec.Value, 1)`, `Spec.StatBiases` (cloned from `rec.StatBiases`), `MakerName = rec.MakerName`, `CraftStage`, `WasSalvaged`, and `SubInputs` (so `AggregateStatBiases` and re-salvage both work).
    - Reconstructs raw/refined materials with `MaterialQuality = rec.Quality`.
    - Pre-CE-4 compatibility: record with `CraftStage == ""` and (`WasSalvaged || len(SubInputs) > 0 || GetRecipeByOutputItemId(ItemId).Stage == StageComponent`) reconstructs as a crafted component.
  - **Multi-hop end-to-end pure test:** Component craft (`Fine`/`Standard`/`Poor` mats → Blade) → Assembly craft (Blade → Sword) → `SalvageCraftedItem(Sword)` → surviving `WasSalvaged` Blade (with `StatBiases`, `MakerName`, `Name`, `SubInputs`) → (a) second Assembly (`UsedSalvagedParts == true` + preserved biases) AND (b) `SalvageCraftedItem(Blade)` → raw materials following 50/25/25.
  - **Failed-craft auto-salvage (`CompleteCraft`):** Delegates to `SalvageInputs` (migrating all `outcome_test.go` callers off deleted `SalvageFailedCraftWith`).
- **`internal/crafting/salvage_test.go`:**
  - `IsSalvageableCraftedItem`, `SalvageDifficultyForItem` (computes max `MaterialTier` recursively across `CraftedData.Inputs` and `SubInputs`, using `items.MaterialTierMultiplier` to match craft difficulty; neutral `1.0` for legacy; `FallbackSalvageDifficulty()` when recipe missing), and `SalvageTotalGoldValue` (`1` for spoiled potion, `max(EffectiveValue(), 1)` for staged crafted item, legacy recipe/`SalvageReturns` otherwise).
- Key snippet:
  ```go
  // internal/crafting/outcome.go
  type SalvageInputsParams struct {
      SalvageScore            float64
      SalvageDiff             float64
      UseContest              bool
      ComponentRecoveryChance float64
      ComponentValueDecay     float64
      MaterialRetainChance    float64
      MaterialDowngradeChance float64
  }

  func SalvageInputsWith(consumed []items.Item, params SalvageInputsParams, roll func() float64) []items.Item
  func SalvageInputs(consumed []items.Item, salvageScore, salvageDiff float64) []items.Item
  func ReconstructCraftInputs(meta *items.CraftedMeta) []items.Item
  func SalvageCraftedItem(target items.Item, salvageScore, salvageDiff float64) []items.Item
  ```

### 2. Deliberate Break / Stress Check
- Temporarily apply `roll() < ComponentRecoveryChance` to Branch B materials → confirm `1.0 / 0.0` 100%-retention test fails loudly.
- Temporarily let `QualityPoor` survive on downgrade → confirm `Poor`-bricks-on-downgrade test fails loudly.
- Temporarily bypass contest when `SalvageScore <= 0` → confirm `UseContest: true, SalvageScore: 0` test fails loudly.
- Restore clean state.

### 3. Green (Minimal Implementation)
- Implement `CraftInputRecord` extensions + single-owner `CloneCraftInputRecords` in `internal/items/crafted_meta.go`, `buildCraftInputRecords` update in `internal/crafting/complete.go`, `SalvageInputsWith` / `SalvageInputs` / `ReconstructCraftInputs` / `SalvageCraftedItem` + `SalvageFailedCraft` delegation (deleting `SalvageFailedCraftWith`) in `internal/crafting/outcome.go`, and `IsSalvageableCraftedItem` / `SalvageDifficultyForItem` / `SalvageTotalGoldValue` in `internal/crafting/salvage.go`.
- Replace `SalvageFailedCraftWith` with `SalvageInputsWith` in `internal/guards/sight_penalty_guard_test.go`.
- Run: `go test ./internal/items/... ./internal/crafting/... ./internal/guards -run TestEveryRollSiteAppliesTheSightPenalty`

### 4. Refactor & Stage Exit
- Verify zero duplicate decay, cloning, or material-outcome logic remains.
- Update `internal/items/context.md` and `internal/crafting/context.md`.

---

## Stage 3: Manual `salvage` Command, Component-Bag Support, Touch Parity & Docs

**Files touched:**
- `internal/actions/salvage.go`, `internal/actions/salvage_test.go`, `internal/actions/context.md`
- `internal/usercommands/salvage.go`, `internal/usercommands/salvage_test.go`, `internal/usercommands/touch_held.go`, `internal/usercommands/touch_targets.go`, `internal/usercommands/context.md`
- `_datafiles/world/dogmud/templates/help/salvage.template`
- `docs/PATCH_NOTES.md`
- `docs/roadmaps/CURRENT_BACKLOG.md`

### 1. Red (Tests & Guards First)
- **`internal/actions/salvage_test.go`:**
  - Salvaging a staged `assembly` item removes `targetItem`, calls `actor.AwardResolved(true, ...)`, populates `result.MaterialIds`, delivers decayed `WasSalvaged` components via `acquire.AcquireOrDrop(..., acquire.AcquireSalvage)`, and narrates recovered names via `formatRecoveredNames`.
  - Salvaging a staged `component` stored in `char.ComponentItems` removes it from `char.ComponentItems`, returns materials following the 50/25/25 curve, populates `result.MaterialIds`, and narrates `Poor`/`Fine` grades cleanly.
  - **0-recovery case:** When all inputs brick/fail, `targetItem` is still removed, `actor.AwardResolved(false, ...)` fires, `result.MaterialIds` is empty, and player receives `"recover nothing useful"`.
  - Spoiled/declining staged potion STILL hits the `spoiledPotion` (`EnchantSalvageYield`) branch before `CraftedData`.
  - Quest-given staged item STILL destroys with 0 recovery and no skill award.
  - Legacy `CraftedData == nil` recipe item and `SalvageReturns` item preserve exact existing behavior.
- **`internal/usercommands/` salvage & touch tests:**
  - `salvage <component>` finds and starts salvaging a crafted component stored in `ComponentItems` using `crafting.SalvageTotalGoldValue` for round calculation.
  - `salvageableSourceFor(characters.InComponentBag, itm)` returns `true` ONLY when `crafting.IsSalvageableCraftedItem(itm)` is true — and returns `false` for a plain raw material in `ComponentItems` (even if that item ID also has a legacy recipe output or `SalvageReturns`!).
  - Non-crafted instance/drop loot (`CraftedData == nil`, no recipe, no `SalvageReturns`) is cleanly refused.
  - Touch-deck `Items` panel (`touch_held.go` / `touch_targets.go`) offers `Salvage` for crafted components in `ComponentItems` and hides it for plain raw materials and non-crafted drop loot.

### 2. Deliberate Break / Stress Check
- Temporarily return `true` unconditionally for `characters.InComponentBag` in `salvageableSourceFor` → confirm the `salvageableSourceFor` + `touch_held` plain-component-bag-item test fails loudly.
- Temporarily move the `CraftedData` branch ahead of `spoiledPotion` in `actions/salvage.go` → confirm the spoiled staged potion enchanting-yield test fails loudly.
- Restore clean state.

### 3. Green (Minimal Implementation)
- Wire `crafting.IsSalvageableCraftedItem`, `crafting.SalvageDifficultyForItem`, and `crafting.SalvageCraftedItem` into `internal/actions/salvage.go` (`salvageItem`): remove `targetItem`, call `actor.AwardResolved(len(recoveredItems) > 0, ...)`, deliver each recovered item via `acquire.AcquireOrDrop(..., acquire.AcquireSalvage)`, populate `result.MaterialIds`, and narrate via `formatRecoveredNames` (or `"recover nothing useful"` on 0 recovery).
- Update `salvageYields`, `salvageableSourceFor(where, itm)`, component-bag crafted-component lookup, and `SalvageTotalGoldValue` in `internal/usercommands/salvage.go`, `touch_held.go`, and `touch_targets.go`.
- Update `_datafiles/world/dogmud/templates/help/salvage.template` (80-char hard wrap, no raw balance numbers, no em dashes), add a dated player-facing entry to `docs/PATCH_NOTES.md`, and mark CE-4 (`#1130`) `Done` in `docs/roadmaps/CURRENT_BACKLOG.md` (and CE-3 `#1129` `Done`).
- Run: `go test ./internal/actions/... ./internal/usercommands/... ./internal/guards/...`

### 4. Refactor & Stage Exit
- Update `internal/actions/context.md` and `internal/usercommands/context.md`.

---

## Final Verification & Smoke Plan

- **Build & Test:**
  - `gofmt -l internal/ modules/` (empty)
  - `go build ./...`
  - `go test ./internal/configs/... ./internal/items/... ./internal/crafting/... ./internal/actions/... ./internal/usercommands/... ./internal/guards/...`
  - `go test . -run "TestEveryItemHolderIsASweepRootOrTransient|TestItemWalkersVisitEveryItemField"`
  - `& "C:\Program Files\Git\bin\bash.exe" tools/lint.sh` (`0 issues`)
  - `python tools/context_md_audit.py`
- **Boot Check:**
  - Confirm `Logging.LogToFile: false` in `_datafiles/config.yaml`.
  - Detached-worktree boot check (`C:/tmp/dogmud-boot-check/boot-check.exe`) confirming `Server Ready` and `0` panics, then clean up worktree.
- **Mandatory Playtest Gate (SOP #6):**
  - Run `source-command-playtest` against local `--checkout` verifying `help salvage` formatting (<=80 cols, no raw numbers, no em dashes), salvaging a crafted item, salvaging a plain raw material (clean refusal), and corpse salvage non-regression. Never commit or display `tools/playtest/targets.yaml`.
- **End-of-Slice CAR:**
  - Run Council of Skeptics CAR (`skeptics_start_review`, `mode: "car"`, `diff: "master..HEAD"`) before pushing PR.
- **CI & Ship:**
  - Push `feature/1130-ce4-salvaging-rework`, open PR (`gh pr create --repo pruuk/DOGMud --base master`), verify all GitHub CI checks pass (`gh pr checks <n> --repo pruuk/DOGMud --watch`), merge (`gh pr merge <n> --repo pruuk/DOGMud --merge --delete-branch`), check/remove stray `refs/tags/master` on `origin`, verify `#1130` closed (`gh issue view 1130 --repo pruuk/DOGMud`).
- **Expected `context.md` Updates:**
  - `internal/configs/context.md`, `internal/items/context.md`, `internal/crafting/context.md`, `internal/actions/context.md`, `internal/usercommands/context.md`.

## Adversarial Review Log (`rev_88d504eafb15a1180d2378877a614d4d`)
- **Findings addressed (8/8):**
  - `A-001`: Added explicit `StatBiases`, `Quantity` expansion, and raw-material `MaterialQuality` restoration + tests to `ReconstructCraftInputs`.
  - `A-002`: Specified full `actions/salvage.go` contract (item removal, `AwardResolved`, `MaterialIds`, `AcquireOrDrop`, and 0-recovery handling) in Stage 3 Red & Green.
  - `A-003`: Added explicit `--repo pruuk/DOGMud` flags to every `gh` command in CI & Ship.
  - `A-004`: Consolidated `MaxCraftInputDepth = 2` into single-owner `items.CloneCraftInputRecords` and added a 3-stage provenance test.
  - `A-005`: Tightened Stage 3 deliberate-break check to test `salvageableSourceFor(InComponentBag, plainRawMat)` directly (including legacy-recipe/SalvageReturns item in `ComponentItems`).
  - `A-006`: Deleted `SalvageFailedCraftWith` cleanly, migrated tests to `SalvageInputsWith`, and updated `sight_penalty_guard_test.go`.
  - `A-007`: Kept `docs/guides/DEPLOYMENT_GUIDE.md` out of the CE-4 feature PR.
  - `A-008`: Removed dead `MaterialBrickChance` field from `SalvageInputsParams` (brick is the complement `1 - retain - downgrade`, validated at config load).
- **Concerns addressed (2/2):**
  - `A-009`: Made `SalvageDifficultyForItem` traverse `Inputs` and `SubInputs` recursively for max `MaterialTier`.
  - `A-010`: Added explicit `actions/salvage_test.go` test verifying `ComponentItems` item removal during `salvageItem`.
