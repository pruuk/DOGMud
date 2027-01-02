# CE-M1: Zone-Configured Gathering Engine, `drop_only`, and 3x Geometric Tier Ladder — Implementation Plan

**Issue:** `#1149` (Parent Epic `#1126`)
**Approved Spec:** `docs/superpowers/specs/completed/2027-01-01-ce-m1-zone-gathering-engine-design.md`
**Branch:** `feature/1149-ce-m1-zone-gathering-engine`
**Date:** 2027-01-01

---

## Overview & Stage Breakdown

This plan implements CE-M1 in **4 discrete Red/Green/Refactor stages**, preserving 100% purity in `internal/forager`, keeping all 48 existing zones working via legacy `ForageYields` fallback until CE-M3 (`#1151`), and failing closed at boot on any invalid `zone-config.yaml` gathering definition.

1. **Stage 1 — Config Knobs & `ItemSpec` Gathering Metadata (`internal/configs`, `internal/items`, `_datafiles/config.yaml`, `internal/guards/item_behaviour_guard_test.go`)**
2. **Stage 2 — `ZoneGatheringConfig` Schema & Fail-Closed Boot Validation (`internal/rooms`, `main.go`)**
3. **Stage 3 — Pure Zone Gathering Engine (`internal/forager/zone_gathering.go`, `internal/forager/forage_core.go`)**
4. **Stage 4 — `actions.Forage` Wiring, World Guards, `context.md` & Final Verification (`internal/actions`, `internal/guards`, `docs/`)**

---

## Stage 1 — Config Knobs & `ItemSpec` Gathering Metadata

**Files:**
- `internal/configs/config.balance.go`
- `internal/configs/config.balance.shops.go`
- `internal/configs/config.balance_test.go`
- `_datafiles/config.yaml`
- `internal/items/itemspec.go`
- `internal/items/material_catalog.go`
- `internal/items/material_catalog_test.go`
- `internal/guards/item_behaviour_guard_test.go`

### Red (Tests & Guards First)
1. In `internal/configs/config.balance_test.go`:
   - Add `TestBalance_ZoneGatheringDefaultsAndValidation`:
     - Zero-value defaults: `GatherTierRarityBase == 3.0`, `GatherSharedMaterialWeight == 2.0`, `GatherSpecificMaterialWeight == 1.0`.
     - Invalid inputs (`NaN`, `+Inf`, `-Inf`, `0`, `-5`, `GatherTierRarityBase == 1.0`) reset to defaults; `GatherTierRarityBase == 50.0` clamps to `20.0`; weights `> 1000.0` clamp to `1000.0`.
   - Assert shipped `_datafiles/config.yaml` declares all three knobs (`3.0`, `2.0`, `1.0`).
2. In `internal/items/material_catalog_test.go`:
   - Add `TestIsGatherableCategory`: asserts all 12 raw categories + `whetstone` + `fuel` return `true`; all refined categories (`refined_metal`, `refined_wood`, `laminate`, `leather`, `woven_cloth`, `carving_stone`, `cut_gem`, `inlay`, `prepared_herb`, `refined_reagent`, `prepared_food`, `parchment`, `refined_essence`, `binding_agent`, `vessel`), all `comp_*` categories, and bogus strings return `false`.
   - Add `TestIsSharedGatherCategory`: asserts `raw_ore`, `raw_wood`, `raw_hide`, `raw_gem`, `raw_essence` return `true`; single-discipline gatherable categories (`raw_stone`, `whetstone`, `raw_fiber`, `raw_herb`, `raw_reagent`, `raw_produce`, `raw_meat`, `spice`, `fuel`) and refined/invalid categories return `false`.
   - Extend `TestValidateMaterialCatalog`: asserts `GatherCondition` accepts `""`, `"night"`, `"storm"` and rejects `"day"`, `"rain"`, `"Night"`.
3. Run `go test ./internal/configs/... ./internal/items/...` -> confirm compilation/test failure (Red).

### Break / Stress Verification
- Temporarily omit `DropOnly` or `GatherCondition` from `itemSpecDataFields` in `internal/guards/item_behaviour_guard_test.go` and run `go test ./internal/guards -run TestItemSpec` -> confirm the reflection guard fails on unregistered fields.
- Temporarily set `GatherTierRarityBase: 1.0` in a test case without clamping -> confirm test fails.

### Green (Minimal Implementation)
1. `internal/configs/config.balance.go`:
   ```go
   // CE-M1 zone-configured gathering knobs
   GatherTierRarityBase         ConfigFloat `yaml:"GatherTierRarityBase"`         // Geometric rarity step per tier (default 3.0 -> 1/3/9/27/81/243)
   GatherSharedMaterialWeight   ConfigFloat `yaml:"GatherSharedMaterialWeight"`   // Base within-tier weight for multi-discipline shared categories (default 2.0)
   GatherSpecificMaterialWeight ConfigFloat `yaml:"GatherSpecificMaterialWeight"` // Base within-tier weight for single-discipline categories (default 1.0)
   ```
2. `internal/configs/config.balance.shops.go` (`validateShops` / `validateCrafting`):
   ```go
   if math.IsNaN(float64(b.GatherTierRarityBase)) || math.IsInf(float64(b.GatherTierRarityBase), 0) || b.GatherTierRarityBase <= 1.0 {
       b.GatherTierRarityBase = 3.0
   } else if b.GatherTierRarityBase > 20.0 {
       b.GatherTierRarityBase = 20.0
   }
   // Same finite + (0, 1000.0] guard for GatherSharedMaterialWeight (2.0) and GatherSpecificMaterialWeight (1.0)
   ```
3. `_datafiles/config.yaml`: add `GatherTierRarityBase: 3.0`, `GatherSharedMaterialWeight: 2.0`, `GatherSpecificMaterialWeight: 1.0` under `Balance`.
4. `internal/items/itemspec.go`: add `DropOnly bool` (`yaml:"drop_only,omitempty"`) and `GatherCondition string` (`yaml:"gather_condition,omitempty"`).
5. `internal/items/material_catalog.go` & `internal/items/itemspec.go`:
   - Add `gatherableMaterialCategories` (12 raw + `whetstone` + `fuel`) and `sharedGatherCategories` (`raw_ore`, `raw_wood`, `raw_hide`, `raw_gem`, `raw_essence`).
   - Export `IsGatherableCategory(cat string) bool`, `IsSharedGatherCategory(cat string) bool`, and `ValidGatherCondition(cond string) bool` (`""`, `"night"`, `"storm"`).
   - Validate `spec.GatherCondition` in `(*ItemSpec).Validate()` (per Spec §6.1) AND inside `ValidateMaterialCatalog`.
6. `internal/guards/item_behaviour_guard_test.go`: add `"DropOnly"` and `"GatherCondition"` to `itemSpecDataFields`.

### Refactor
- Verify `go test ./internal/configs/... ./internal/items/... ./internal/guards -run 'ItemSpec|MaterialCatalog'` pass cleanly.
- Update `internal/configs/context.md` and `internal/items/context.md`.

---

## Stage 2 — `ZoneGatheringConfig` Schema & Fail-Closed Boot Validation

**Files:**
- `internal/rooms/zoneconfig.go`
- `internal/rooms/zone_gathering_test.go` (new)
- `main.go`

### Red (Tests & Guards First)
1. Create `internal/rooms/zone_gathering_test.go`:
   - `TestZoneGatheringConfig_Validate`:
     - `Gathering == nil` passes (legacy fallback).
     - `Enabled: false, MaxTier: 0` passes (explicitly disabled zone).
     - `Enabled: true, MaxTier: 0` fails.
     - `MaxTier: -1` or `MaxTier: 7` fails.
     - `Enabled: true, MaxTier: 2, Categories: nil` fails.
     - Refined category (`refined_metal`, `comp_blade`) or bogus category fails; valid gatherable categories (`raw_ore`, `whetstone`, `fuel`) pass; duplicate/blank categories fail.
     - Blank lean key `""` or whitespace-only key fails; negative, `NaN`, `+Inf` lean weights fail; `0.0` (explicit exclude) passes.
     - `Enabled: true, MaxTier: 6` with empty `T6Allowlist` fails; `MaxTier: 5` with non-empty `T6Allowlist` fails; duplicate/blank `T6Allowlist` entries fail.
   - `TestValidateZoneGatheringAgainstCatalog`:
     - Valid `t6_allowlist` pointing to T6 non-`DropOnly` item passes.
     - `t6_allowlist` pointing to unknown tag, T5 item, or T6 `DropOnly: true` item fails.
     - `leans` / `night_leans` / `storm_leans` pointing to unknown `ComponentTag` fails.
2. Run `go test ./internal/rooms -run 'TestZoneGathering|TestValidateZoneGathering'` -> confirm Red.

### Break / Stress Verification
- Inject a synthetic zone with `max_tier: 6` and a `drop_only: true` T6 allowlist entry into `ValidateZoneGatheringAgainstCatalog` -> confirm error is returned.
- Inject a synthetic zone with `leans: {"nonexistent-tag": 2.0}` -> confirm error is returned.

### Green (Minimal Implementation)
1. In `internal/rooms/zoneconfig.go`:
   ```go
   type ZoneGatheringConfig struct {
       Enabled     bool               `yaml:"enabled"`
       MaxTier     int                `yaml:"max_tier,omitempty"`
       Categories  []string           `yaml:"categories,omitempty"`
       Leans       map[string]float64 `yaml:"leans,omitempty"`
       NightLeans  map[string]float64 `yaml:"night_leans,omitempty"`
       StormLeans  map[string]float64 `yaml:"storm_leans,omitempty"`
       T6Allowlist []string           `yaml:"t6_allowlist,omitempty"`
   }
   ```
   - Add `Gathering *ZoneGatheringConfig` (`yaml:"gathering,omitempty"`) to `ZoneConfig`.
   - Call `z.Gathering.Validate(z.Name)` inside `(*ZoneConfig).Validate()` when `z.Gathering != nil`.
   - Export `ValidateZoneGatheringAgainstCatalog(specs []items.ItemSpec) error` (fails closed if `len(specs) == 0`; iterates loaded `zoneConfigs` and delegates to pure helper `ValidateZoneConfigsGathering(zones []*ZoneConfig, specs []items.ItemSpec) error` so tests never mutate global room state).
2. In `main.go` right after `rooms.LoadDataFiles()` (line 1753), `items.LoadDataFiles()` (line 1772), and `behaviortree.ValidateItemBehaviors()` (line 1795):
   ```go
   if err := rooms.ValidateZoneGatheringAgainstCatalog(items.GetAllItemSpecs()); err != nil {
       panic(fmt.Sprintf("invalid zone gathering config: %v", err))
   }
   ```

### Refactor
- Ensure `ValidateZoneGatheringAgainstCatalog` reports zone name + field + offending tag clearly.
- Run `go test ./internal/rooms/...`.
- Update `internal/rooms/context.md`.

---

## Stage 3 — Pure Zone Gathering Engine (`internal/forager`)

**Files:**
- `internal/forager/zone_gathering.go` (new)
- `internal/forager/zone_gathering_test.go` (new)
- `internal/forager/forage_core.go`

### Red (Tests & Guards First)
1. Create `internal/forager/zone_gathering_test.go`:
   - `TestComputeTierWeightsAndProbabilities`:
     - Exact `1 : 3 : 9 : 27 : 81 : 243` ratios for T1..T6 (`rarityBase = 3.0`, sum = `364`, T6 prob = `1/364`, T1 prob = `243/364`).
     - Sparse active tiers (e.g., `[1, 3, 5]` with `maxTier = 5` -> weights `[81, 9, 1]`).
     - Empty `activeTiers` -> returns `nil`.
     - Defensive `rarityBase <= 1.0`, `NaN`, `+Inf` fallback to `3.0`; `rarityBase > 20.0` clamped to `20.0`.
   - `TestBuildZoneGatherPool`:
     - Disabled or `MaxTier <= 0` or empty catalog -> returns `nil`.
     - `DropOnly: true` excluded for both T1–T5 and T6 (even if allowlisted).
     - `GatherCondition`: `"night"` included only when `atNight == true`; `"storm"` included only when `weather == "storm"`.
     - T1–T5 filtered by `MaxTier` and `Categories`; multi-category item uses `SharedWeight` if any matching category is shared and is counted once (no duplicates).
     - T6 included iff `MaxTier == 6` AND `ComponentTag` is in `T6Allowlist` (no unrelated category required).
     - Leans: `leans[tag] == 0` excludes item in daytime; `night_leans[tag] == 2.0` **overrides** daytime `0` at night; `storm_leans[tag]` overrides in storm; night + storm together multiply `nightMult * stormMult`.
     - Deterministic `ItemId` ASC ordering within every tier slice.
   - `TestRollZoneGather`:
     - Deterministic boundary rolls (`0.0`, `0.5`, `0.999999`) select exact expected tier & item.
     - Empty pool returns `(0, false)`.
     - Monte Carlo 50,000-trial check over T1..T4 (`rarityBase = 3.0`) verifies empirical tier ratios within tolerance of `27 : 9 : 3 : 1`.
   - `TestForageCore_ZoneGatherAndLegacyFallback`:
     - `ZoneGather != nil` uses zone-configured path; empty pool returns `Found: false`.
     - `ZoneGather == nil` preserves legacy `ForageYields` and respects `DropOnlyFilter`.
2. Run `go test ./internal/forager/...` -> confirm Red.

### Break / Stress Verification
- Verify `internal/forager/zone_gathering.go` has **zero** imports of `internal/rooms` or `internal/configs`, and **zero** global item-registry reads (it calls only pure `items.IsSharedGatherCategory` on passed value structs).
- Deliberately pass `rollTier = func() float64 { return 1.0 }` (out-of-range edge) -> verify `RollZoneGather` safely clamps to the last candidate instead of returning `(0, false)` or panicking.

### Green (Minimal Implementation)
1. Create `internal/forager/zone_gathering.go`:
   - Plain value structs `ZoneGatherConfig`, `GatherCandidateSpec`, `ZoneGatherInput`, `WeightedGatherCandidate`.
   - Pure functions: `ComputeTierWeights`, `ComputeTierProbabilities`, `BuildZoneGatherPool`, `RollZoneGather`, `RollZoneGatherLive` (using `math/rand/v2.Float64()` for full 53-bit `[0, 1)` precision so T6 stays rollable even at `GatherTierRarityBase == 20.0`).
2. Update `internal/forager/forage_core.go`:
   - Add `ZoneGather *ZoneGatherInput` and `DropOnlyFilter func(itemId int) bool` to `ForageAttempt`.
   - In `ForageCore(a ForageAttempt)`:
     - Check `ForageDifficulty[a.Biome]` (same biome gate).
     - If `a.ZoneGather != nil`:
       - If `!a.ZoneGather.Config.Enabled || a.ZoneGather.Config.MaxTier <= 0`, return `ForageResult{}`.
       - Run `contest.AgainstDifficulty(a.SearchScore, diff)`; on success build pool via `BuildZoneGatherPool` and roll via `RollZoneGatherLive`; if `ok`, return `ForageResult{Found: true, ItemId: itemId, ContestResult: res}`.
     - Else (legacy path): build `buildForagePool`, filter out any item where `a.DropOnlyFilter != nil && a.DropOnlyFilter(id)`, and run existing legacy roll.

### Refactor
- Run `go test -race ./internal/forager/...`.
- Update `internal/forager/context.md`.

---

## Stage 4 — `actions.Forage` Wiring, World Guards & Final Verification

**Files:**
- `internal/actions/forage.go`
- `internal/actions/forage_test.go`
- `internal/guards/material_catalog_guard_test.go`
- `internal/actions/context.md`
- `docs/README.md` (index CE-M1 spec & plan)
- `docs/roadmaps/CURRENT_BACKLOG.md` & `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md` (confirm CE-M1 status updated)

### Red (Tests & Guards First)
1. In `internal/actions/forage_test.go`:
   - Add `TestForage_ZoneGatheringDisabledRefusesWithoutCooldown`: zone with `Gathering: &rooms.ZoneGatheringConfig{Enabled: false}` returns `Found: false, Reason: "zone gathering disabled"` and does NOT burn the `"forage"` cooldown.
   - Add `TestForage_ZoneGatheringUnifiedPlayerAndMob`: zone with `Gathering: &rooms.ZoneGatheringConfig{Enabled: true, MaxTier: 3, Categories: []string{"raw_ore"}, Leans: ..., NightLeans: ..., StormLeans: ...}` passes non-nil `attempt.ZoneGather` (asserting full field projection: `MaxTier`, `Categories`, `Leans`, `NightLeans`, `StormLeans`, `T6Allowlist`, `RarityBase`, `SharedWeight`, `SpecificWeight`, non-empty `Catalog`) + `attempt.Zone` + `attempt.Weather` for **both** `UserActor` and `MobActor`.
   - Add `TestForage_ZoneGatheringEndToEndStampsQuality`: runs `actions.Forage` through live `forager.ForageCore` on a configured zone and asserts the resulting item is stored in inventory with CE-3 `MaterialQuality` stamped (`Poor`/`Standard`/`Fine`).
   - Add `TestForage_LegacyZonePreservesMobIsolationAndDropOnlyFilter`: unconfigured zone (`Gathering == nil`) keeps `attempt.Zone == ""` / `attempt.Weather == ""` for `MobActor` and populates `attempt.DropOnlyFilter`.
2. In `internal/guards/material_catalog_guard_test.go`:
   - Extend `TestMaterialCatalog_UniqueTierExclusivity` (or add sibling guard `TestZoneGatheringWorldGuard`):
     - Assert no `drop_only: true` item appears in legacy `ForageYields`, `NightForageYields`, `ZoneForageYields`, `StormForageYields`.
     - Load all `_datafiles/world/dogmud/rooms/*/zone-config.yaml` files and assert each passes `ZoneConfig.Validate()` and `rooms.ValidateZoneConfigsGathering(zones, allSpecsSlice)`.
     - Assert every non-`DropOnly` item with `MaterialTier >= 1` and at least one `IsGatherableCategory` has a non-empty `ComponentTag`.
3. Run `go test ./internal/actions -run TestForage` -> confirm Red.

### Break / Stress Verification
- Temporarily mark an item present in `ForageYields` as `DropOnly: true` in a unit test -> confirm `DropOnlyFilter` excludes it from legacy rolls.
- Temporarily construct a broken `ZoneConfig` in a guard helper test -> confirm validation fails.

### Green (Minimal Implementation)
1. In `internal/actions/forage.go`:
   - Add helper `buildZoneGatherInput(zc *rooms.ZoneGatheringConfig) *forager.ZoneGatherInput` projecting `rooms.ZoneGatheringConfig`, `items.GetAllItemSpecs()`, and `configs.GetBalanceConfig()` (`GatherTierRarityBase`, `GatherSharedMaterialWeight`, `GatherSpecificMaterialWeight`).
   - Before consuming `"forage"` cooldown: check `zc := rooms.GetZoneConfig(room.Zone)`. If `zc != nil && zc.Gathering != nil && !zc.Gathering.Enabled`, send player refusal and return `Reason: "zone gathering disabled"`.
   - When `zc != nil && zc.Gathering != nil`: set `attempt.ZoneGather = buildZoneGatherInput(zc.Gathering)`, `attempt.Zone = room.Zone`, `attempt.Weather = currentWeatherType(room.Zone)` for both players and NPCs.
   - Else (legacy zone): keep `attempt.Zone` / `attempt.Weather` gated on `actor.IsPlayer()` and set `attempt.DropOnlyFilter = func(id int) bool { sp := items.GetItemSpec(id); return sp != nil && sp.DropOnly }`.
2. Update `internal/guards/material_catalog_guard_test.go`, `internal/actions/context.md`, and `docs/README.md`.

### Refactor & End-of-Plan Verification
1. Run `gofmt -l internal/ modules/ main.go` (prints nothing).
2. Run `go build ./...` and `go test -race ./internal/configs/... ./internal/items/... ./internal/rooms/... ./internal/forager/... ./internal/actions/... ./internal/guards/...`.
3. Run `& "C:\Program Files\Git\bin\bash.exe" tools/lint.sh` (`0 issues`).
4. Run `python tools/context_md_audit.py` (`0` missing/broken symbols in touched `context.md` files).
5. Confirm `Logging.LogToFile: false` in `_datafiles/config.yaml`.
6. Detached-worktree real server boot check (`C:/tmp/dogmud-boot-check/boot-check.exe`): confirm `ready=True`, `readies=1`, `panics=0`, verifying `rooms.ValidateZoneGatheringAgainstCatalog` passes at real server startup.
7. Run Council of Skeptics CAR on the completed branch diff before opening the PR.
