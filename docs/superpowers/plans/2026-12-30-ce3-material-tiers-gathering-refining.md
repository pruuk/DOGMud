# Plan: CE-3 — Material Tiers, Categories, Gathering Quality Grades & Refining

- **Spec:** `docs/superpowers/specs/2026-12-30-ce3-material-tiers-gathering-refining-design.md` (`Approved`)
- **Issue / Epic:** `#1129` (Parent: `#1126`)
- **Status:** `Approved` (Revised after Council of Skeptics BAR `rev_21650bfa33a4aeb1cabcceb9ad5efc87`)

## Overview & Two-PR Split (AGENTS.md Compliance)

Per `AGENTS.md` ("Split big work into separate plans and PRs up front when it spans unrelated subsystems, mixes engine and content, or runs past ~8-10 tasks"), CE-3 ships as **two sequential, independently production-safe PRs** under issue `#1129`:

- **PR 1 (`feature/1129-ce3-engine-and-migration`) — Engine Primitives & Idempotent Migration (Stages 1, 2, 3a, 5):**
  - Ships all config knobs, generic stations, `ItemSpec` metadata + fail-fast populated-field catalog validator, `SortRank()`, `DisplayName()` quality labels, bounded unified slot matcher, `crafting/quality.go` roller, `actions.Refine`, and unmarked idempotent legacy material migration on `LoadUser`/`SwapToAlt`/`Copyover`.
  - Keeps `master` 100% production-safe between PR 1 and PR 2: `usercommands.Refine` is not registered yet and live forage/corpse quality stamping activates in PR 2 once T1 materials have the `4g` floor (so players never see a live `refine` command with zero refinable items or `2g` mats whose Poor/Standard/Fine values collide).
- **PR 2 (`feature/1129-ce3-catalog-and-refine-activation`) — 6-Tier Material Catalog, Player-Facing Activation & World Guards (Stages 4, 3b):**
  - Ships the fail-closed `material_catalog_guard_test.go`, standardizes all `is_component: true` files in `materials-40000/` (`T1: 4–7g` .. `T6: 4000–6000g`), adds the 4 new T1 raw materials via `tools/id_inventory.py`, wires `forage_core.go` + `corpse_salvage.go` + mob/shop audits, activates live quality stamping in `actions.Forage` and `salvageCorpse`, registers `usercommands.Refine` + `help/refine.template`, updates `docs/PATCH_NOTES.md`, and completes the mandatory `source-command-playtest` (SOP #6).

### Shared Helpers Reused / Unified
- `actions.StationSatisfied` (`internal/actions/craft.go`) — single guarded station check shared by crafting, enchanting, storage pull, recipe UI, and `refine` (honors Walking Chrysalis `portable-workshop`), plus one shared generic station-refusal copy helper.
- `crafting.NormalizeContestMargin` & `crafting.RollMaterialQuality` (`internal/crafting/quality.go`) — single contest-margin normalizer & 3-grade quality roller shared by `outcome.go`, `actions.Forage`, `salvageCorpse`, and `actions.Refine`.
- `items.MaterialQuality.SortRank()` & `items.CompareCheapestMaterial(a, b, containerRankA, containerRankB)` (`internal/items/crafted_meta.go`) — single cheapest-first comparator `(MaterialTier ASC, SortRank() ASC, EffectiveValue() ASC, ItemId ASC, ContainerRank ASC)` shared by crafting ingredient selection and `actions.Refine`.
- `actions.CarriedMaterialPools(char)` — single deterministic carried-container traversal (`component bag -> backpack -> bandolier`) reused by `actions.Refine` and crafting helpers.
- `crafting.matchIngredientSlots` (`internal/crafting/crafting.go`) — single bounded constrained-first/backtracking slot matcher with carried-vs-storage precedence backing `HasIngredients`, `selectIngredientPicks`, and `planAgainstStorage`.
- `Character.WalkItems` + `Storage.AllItemPtrs` + `users.migrateLoadedUserMaterials` — existing guarded item walkers reused for unmarked, idempotent legacy material migration across `LoadUser`, `SwapToAlt`, and `Copyover`.

---

## PR 1: Engine Primitives & Idempotent Migration (`feature/1129-ce3-engine-and-migration`)

### Stage 1: Gathering & Refining Config Knobs + Guards

**Files touched:**
- `internal/configs/config.balance.go`
- `internal/configs/config.balance_test.go`
- `_datafiles/config.yaml`

1. **Red (Tests & Guards First)**
   - Verify `_datafiles/config.yaml` explicitly declares `GatherPoorMarginThreshold` (`0.25`), `GatherFineMarginThreshold` (`0.85`), `RefineInputQualityNudge` (`0.35`), `RefineBaseDifficulty` (`100`), and `RefineTierDifficultyStep` (`20`).
   - Verify `Validate()` rejects `GatherPoorMarginThreshold <= 0`, `GatherFineMarginThreshold <= GatherPoorMarginThreshold`, `RefineInputQualityNudge < 0 || > 2.0`, `RefineBaseDifficulty <= 0`, and `RefineTierDifficultyStep <= 0`.
2. **Deliberate Break / Stress Check**
   - Set `GatherPoorMarginThreshold: 0.90` (> `0.85`) and `RefineBaseDifficulty: 0` in unit tests; confirm `Validate()` fails loudly on both.
3. **Green (Minimal Implementation)**
   - Add all 5 fields with doc comments and defaults to `BalanceConfig`, enforce invariants in `Validate()`, and declare them in `_datafiles/config.yaml` (preserving `Logging.LogToFile: false`).
   - Run: `go test ./internal/configs/...`
4. **Refactor & Stage Exit**
   - Run `gofmt -l internal/configs/`, update `internal/configs/context.md`.

---

### Stage 2: Generic Stations, `ItemSpec` Schema, `SortRank`, `DisplayName` & Bounded Unified Slot Matcher

**Files touched:**
- `internal/actions/craft.go`, `internal/actions/craft_station_test.go`
- `internal/usercommands/craft.go` (plus any sibling `StationSatisfied` caller found via `rg -n "StationSatisfied|\.Station" internal/actions/ internal/usercommands/`)
- `internal/items/crafted_meta.go`, `internal/items/crafted_meta_test.go`
- `internal/items/items.go`, `internal/items/items_test.go`
- `internal/items/itemspec.go`, `internal/items/material_catalog.go`, `internal/items/material_catalog_test.go`, `internal/items/items_load.go` (where `LoadDataFiles` runs)
- `internal/guards/item_behaviour_guard_test.go`
- `internal/crafting/crafting.go`, `internal/crafting/crafting_test.go`

1. **Red (Tests & Guards First)**
   - **Generic stations & sibling copy (`internal/actions/craft_station_test.go`):**
     - `StationSatisfied(char, "forge", "loom") == true`, `StationSatisfied(char, "alchemy_bench", "forge") == true`, `StationSatisfied(char, "forge", "") == false`, `StationSatisfied(chrysalisChar, "forge", "") == true`.
     - Audit every caller of `actions.StationSatisfied` (crafting, enchanting, storage pull, recipe UI) and test that refusal/requirement copy uses generic `"crafting station"` wording rather than bench-specific strings.
   - **`SortRank()`, `CompareCheapestMaterial` & `DisplayName()` (`internal/items/`):**
     - `QualityPoor.SortRank() == 0 < QualityStandard.SortRank() == 1 < QualityFine.SortRank() == 2`.
     - `CompareCheapestMaterial` orders by `(MaterialTier ASC, SortRank() ASC, EffectiveValue() ASC, ItemId ASC, ContainerRank ASC)`.
     - `Item.DisplayName()` renders `"Poor Iron Ore"`, `"Iron Ore"`, `"Fine Iron Ore"`, including quest star (`★Poor ...`) and adjectives (`Fine Iron Ore (glowing)`).
   - **`ItemSpec` schema, `ValidateMaterialCatalog` & `affixgen` parity guard (`internal/items/material_catalog_test.go`):**
     - `ValidMaterialCategory(cat)` covers all 47 canonical raw, refined, and `comp_*` categories.
     - `ValidStatBiasKey(key)` covers the 17 canonical keys (`6 stats + 6 affix skills + 2 weapon damage + 3 armor mitigations`).
     - **Read-only parity guard test:** Assert exact key-set equality between `items.ValidStatBiasKeys` and the bonus/stat keys accepted by `affixgen.go:buildBonusWeights` (preserving `internal/items` as a leaf).
     - `ValidateMaterialCatalog(specs)` is the **single validator for all populated per-item metadata**:
       - For any `RefinesTo > 0`: `MaterialTier > 0`, target exists, `target.RefinesTo == 0` (single-hop, no chains/cycles), and `target.MaterialTier == spec.MaterialTier`.
       - For any populated `MaterialCategories`: every entry passes `ValidMaterialCategory`.
       - For any populated `StatBiases`: every key passes `ValidStatBiasKey` and `0 < weight <= 3.0`.
       - Does NOT enforce Stage 4 world-completeness (non-empty categories/tier bands), so unstandardized pre-PR-2 YAML loads cleanly while `LoadDataFiles()` panics fail-fast on any malformed populated metadata.
   - **Unified bounded slot matcher (`internal/crafting/crafting_test.go`):**
     - `RecipeSpec.Validate()` enforces: exclusively one of `ItemTag` or `MaterialCategory` is set; if `MaterialCategory != ""` it passes `items.ValidMaterialCategory`; `ItemTag` Unique checks stay intact (no catalog-dependent "all items in category are T6" check that breaks on empty `comp_*` categories).
     - `matchIngredientSlots` enforces:
       1. **Carried-vs-storage precedence:** Always attempts a whole-recipe match using carried pools alone (`component bag -> backpack`) first; only falls back to appending `storage` (respecting `RequireOwnComponents`) when carried pools cannot satisfy the full recipe. Never pulls from storage when carried items can satisfy the recipe.
       2. **Exact-tag priority & constrained-first ordering:** Expands ingredient slots into unit slots ordered by `ItemTag` slots first, then `MaterialCategory` slots ordered by fewest matching candidates (MRV heuristic).
       3. **Bounded backtracking:** Uses recursive slot assignment with a hard search step cap (e.g., `maxBacktrackSteps = 4096`) and candidate ordering via `items.CompareCheapestMaterial` so multi-category items never starve valid recipes and adversarial inventories cannot cause exponential blowup.
       4. **Runtime per-recipe Unique cap:** At most **1** unit of each distinct `MaterialTier == 6` `ItemId` per recipe across and within all slots (`ItemTag` and `MaterialCategory`), matching `outcome.go:ValidateConsumedUniqueMaterials` and multi-capstone masterwork recipes (`assemble-wayfarers-pack`, `assemble-the-blackrazor`).
     - Red tests:
       - `Poor` consumed before `Standard` before `Fine` (cheapest-first via `CompareCheapestMaterial`).
       - Exact `ItemTag` slot takes priority over broader `MaterialCategory` slot when an item matches both.
       - Multi-category item (`["refined_metal", "inlay"]`) + single-category item (`["refined_metal"]`) satisfies a 2-slot recipe regardless of bag order.
       - `quantity: 2` `MaterialCategory` slot accepts 1 T6 + 1 lower-tier item and rejects 2 T6 items.
       - Carried-only fast path: storage is NOT pulled when carried items already cover the full recipe (even if storage holds cheaper/poorer items).
       - Legacy `component_tag: stone` / `cloth` behavior unchanged.
2. **Deliberate Break / Stress Check**
   - Temporarily return raw `int(q)` from `SortRank()` → cheapest-first test fails.
   - Temporarily pass chained `RefinesTo` (`A -> B -> C`) and invalid `StatBiases` (`"luck": 1.5`) to `ValidateMaterialCatalog` → fails.
   - Temporarily allow `storage` into the first pass of `matchIngredientSlots` → carried-only precedence test fails.
   - Stress-test `matchIngredientSlots` with 12 overlapping multi-category slots and 50 unsatisfiable items → completes in <1ms within `maxBacktrackSteps`.
3. **Green (Minimal Implementation)**
   - Update `StationSatisfied` and all audited sibling station-refusal copy to generic `"crafting station"`.
   - Add `MaterialCategories`, `RefinesTo`, `SortRank()`, `CompareCheapestMaterial`, `DisplayName()` `Poor `/`Fine ` prefix, `material_catalog.go` (wired fail-fast into `items.LoadDataFiles()`), and register both new `ItemSpec` fields in `itemSpecDataFields`.
   - Implement `RecipeIngredient.MaterialCategory` and bounded `matchIngredientSlots` backing `HasIngredients`, `selectIngredientPicks`, and `planAgainstStorage`.
   - Run: `go test ./internal/items/... ./internal/crafting/... ./internal/actions/... ./internal/usercommands/... ./internal/guards -run "TestItemSpecFields|TestStation"`
4. **Refactor & Stage Exit**
   - Verify zero duplicate slot-matching or station-checking code remains.
   - Update `internal/items/context.md`, `internal/crafting/context.md`, `internal/actions/context.md`.

---

### Stage 3a: Quality Roller Primitives, `RollSalvageReturnsWithMargins` & `actions.Refine`

**Files touched:**
- `internal/crafting/quality.go`, `internal/crafting/quality_test.go`
- `internal/crafting/outcome.go` (reuse `NormalizeContestMargin`)
- `internal/crafting/salvage.go`, `internal/crafting/salvage_test.go` (add `RollSalvageReturnsWithMargins`)
- `internal/forager/forage_core.go`, `internal/forager/forage_core_test.go` (add `ContestResult` field on `ForageResult`)
- `internal/actions/refine.go`, `internal/actions/refine_test.go`

1. **Red (Tests & Guards First)**
   - **`internal/crafting/quality_test.go`:**
     - `NormalizeContestMargin(res)`: `res.Margin / (res.AttackRoll.StdDev * math.Sqrt2)`, returns `0` when `StdDev <= 0`.
     - `RollMaterialQuality(normMargin, inputQuality, applyInputNudge)`: `< 0.25 -> Poor`, `[0.25, 0.85) -> Standard`, `>= 0.85 -> Fine`; with `applyInputNudge: true`, `Fine` adds `+0.35`, `Poor` subtracts `-0.35`.
   - **`internal/crafting/salvage_test.go`:**
     - `RollSalvageReturnsWithMargins(returns, score, difficulty)` returns per-unit `{ItemTag, NormMargin}` using `RunSalvageContest` and `NormalizeContestMargin` so `salvageCorpse` has the exact contest margin for each recovered unit without polluting `storeRecovered`.
   - **`internal/forager/forage_core_test.go`:**
     - `ForageCore` populates `ForageResult.ContestResult` on success (`Found == true` implies `ContestResult.Success == true && ContestResult.Margin >= 0`).
   - **`internal/actions/refine_test.go`:**
     - Requires station via `actions.StationSatisfied(char, "station", room.Station)` (honors any room station and Walking Chrysalis `portable-workshop`).
     - Requires clear sight (`actions.TooDarkToCraft(actor)`).
     - Searches carried containers via shared `CarriedMaterialPools` (`component bag -> backpack -> bandolier`), supports optional `poor`/`fine` prefix targeting, and picks cheapest matching raw material via `items.CompareCheapestMaterial` (so `refine ore` picks T1 before T3, Poor before Standard before Fine).
     - Computes `score = crafting.CraftScore(perception, searchSkill) * messaging.SightMult(char, room)` (tested under bright vs dim light).
     - Computes `diff = RefineBaseDifficulty + (tier-1)*RefineTierDifficultyStep` across tiers T1–T5 and runs `contest.RunWithFloors(score, []contest.Entry{{Score: diff}}, crafting.CraftFloor)`.
     - Calls `actor.AwardResolved(res.Success, char.CandidateFor(string(skills.Search)))` on both success and failure.
     - Decrements **exactly 1 unit** from a `Quantity > 1` stack on both success and failure across component bag, backpack, and bandolier.
     - On success: mints `items.New(spec.RefinesTo)` with `MaterialQuality = crafting.RollMaterialQuality(crafting.NormalizeContestMargin(res), rawItem.MaterialQuality, true)` and delivers via `acquire.AcquireOrDrop(..., acquire.AcquireCraft)`.
     - `RefineResult` holds only scalar summary fields (`Succeeded`, `ItemId`, `ItemName`, `Quality`, `Reason`, etc.) — no `items.Item` field, so `bauble_sweep_guard_test.go` stays clean.
2. **Deliberate Break / Stress Check**
   - Omit `applyInputNudge` in `actions.Refine` → Fine-input nudge test fails.
   - Replace `RefineTierDifficultyStep` scaling with flat `RefineBaseDifficulty` → T3 difficulty test fails.
   - Remove the single-unit stack decrement (remove entire stack instead) → stacked-refine test fails.
   - Inline `room.Station == ""` instead of `StationSatisfied` → `craft_station_test.go` fails.
3. **Green (Minimal Implementation)**
   - Implement `internal/crafting/quality.go`, update `outcome.go`, add `RollSalvageReturnsWithMargins` in `salvage.go`, expose `ContestResult` on `forager.ForageResult`, and implement `internal/actions/refine.go` + `CarriedMaterialPools`.
   - Run: `go test ./internal/crafting/... ./internal/forager/... ./internal/actions/...`
4. **Refactor & Stage Exit**
   - Update `internal/crafting/context.md`, `internal/forager/context.md`, `internal/actions/context.md`.

---

### Stage 5: Unmarked Idempotent Legacy Material Migration on All Load Paths

**Files touched:**
- `internal/items/material_migration.go`, `internal/items/material_migration_test.go`
- `internal/characters/migrate_legacy_materials.go`, `internal/characters/migrate_legacy_materials_test.go`
- `internal/users/storage_migrate.go`, `internal/users/storage_material_migration_test.go`
- `internal/users/users.go`, `internal/users/userrecord.go`, `internal/users/copyover.go`, `internal/users/migration_materials_test.go`

1. **Red (Tests & Guards First)**
   - **`internal/items/material_migration_test.go`:**
     - Clears `Spec = nil` on plain legacy materials (`Spec != nil`, template `IsComponent && MaterialTier > 0`, `!Affixed && CraftedData == nil && EnchantType == "" && EnchantTier == 0 && len(Blob) == 0 && !QuestGiven && Bauble == ""`); returns `true` once, `false` on repeat (idempotent).
     - Preserves affixed, crafted, enchanted, blob, quest-given, bauble, and non-component items untouched.
     - **Stack-identity test:** Migrated legacy material produces the exact same `stackIdentity` as a freshly minted `items.New(id)` standard material so they stack together cleanly.
   - **`internal/characters/migrate_legacy_materials_test.go`:**
     - Sweeps `Items`, `ComponentItems`, `Bandolier`, and `Pet.Items` via `c.WalkItems`.
   - **`internal/users/storage_material_migration_test.go` & `internal/users/migration_materials_test.go`:**
     - Sweeps `Storage.Slots` and legacy `Storage.Items` via `s.AllItemPtrs()`.
     - Integration tests across **all three load entry points**: `LoadUser`, `UserRecord.SwapToAlt`, and copyover reload, confirming stale-`Spec` materials on both character and shared bank migrate idempotently with zero per-alt markers.
2. **Deliberate Break / Stress Check**
   - Temporarily remove `it.CraftedData != nil` or `it.Affixed` from `MigrateLegacyMaterial` → preservation tests fail.
   - Temporarily omit the call from `SwapToAlt` → `TestSwapToAlt_MigratesLegacyMaterials` fails.
3. **Green (Minimal Implementation)**
   - Implement `items.MigrateLegacyMaterial` / `items.MigrateLegacyMaterials`, `Character.MigrateLegacyMaterials()`, `Storage.MigrateLegacyMaterials()`, and one shared helper in `internal/users` invoked unconditionally from `LoadUser`, `SwapToAlt`, and `Copyover`.
   - Run: `go test ./internal/items/... ./internal/characters/... ./internal/users/...`
4. **Refactor & Stage Exit**
   - Update `internal/items/context.md`, `internal/characters/context.md`, `internal/users/context.md`.

### PR 1 Verification & Ship Gate
- `gofmt -l internal/ modules/` (empty), `go build ./...`
- `go test -race ./internal/configs/... ./internal/items/... ./internal/crafting/... ./internal/forager/... ./internal/actions/... ./internal/usercommands/... ./internal/characters/... ./internal/users/... ./internal/guards/...`
- `go test . -run "TestEveryItemHolderIsASweepRootOrTransient|TestItemWalkersVisitEveryItemField"`
- `python tools/context_md_audit.py`
- Confirm `Logging.LogToFile: false` in `_datafiles/config.yaml`, run detached-worktree boot check (`C:/tmp/dogmud-boot-check/boot-check.exe`), run Council of Skeptics CAR (`mode: "car"`), open PR (`--repo pruuk/DOGMud --base master`), verify CI green, merge (`--merge --delete-branch`), and check/remove stray `refs/tags/master` on `origin`.

---

## PR 2: 6-Tier Material Catalog, Player-Facing Activation & World Guards (`feature/1129-ce3-catalog-and-refine-activation`)

### Stage 4: 6-Tier Material Catalog Standardization, Raw → Refined Pairs & World Guards

**Files touched:**
- `internal/guards/material_catalog_guard_test.go` (new fail-closed world guard)
- `internal/guards/context.md`
- `_datafiles/world/dogmud/items/materials-40000/*.yaml` (standardize all `is_component: true` files + add 4 new T1 raw materials via `tools/id_inventory.py`)
- `internal/forager/forage_core.go`, `internal/forager/forage_core_test.go`
- `internal/crafting/corpse_salvage.go`, `internal/crafting/corpse_salvage_test.go`
- `_datafiles/world/dogmud/mobs/**` & `_datafiles/world/dogmud/shops/**` (remediate any T6 shop/non-boss drop violations found by audit)

1. **Red (Tests & Guards First)**
   - Write `internal/guards/material_catalog_guard_test.go` using `util.WalkDirTolerant`:
     1. **Catalog metadata guard:** Calls `items.ValidateMaterialCatalog` (single source of truth for `RefinesTo`, `MaterialCategories` vocabulary, and `StatBiases` 17-key/range checks).
     2. **Tier & Value Band Guard (filters on `is_component: true` in `materials-40000/`):** Every crafting material has `MaterialTier` in `1..6` and `Value` inside its tier band (`T1: 4–7g`, `T2: 7–13g`, `T3: 20–30g`, `T4: 75–125g`, `T5: 400–600g`, `T6: 4000–6000g`).
     3. **Completeness Guard:** Every crafting material has `len(MaterialCategories) >= 1`, and every material outside the utilitarian exemption set (canonical categories `vessel`, `fuel`, `binding_agent`, plus item-level exemptions `salt`, `water`) has `len(StatBiases) >= 1`.
     4. **Distinct Quality Rounding Guard:** For every crafting material, `Poor < Standard < Fine` `EffectiveValue()`.
     5. **T6 Unique Exclusivity Guard:** No `MaterialTier == 6` item appears in any shop stock/catalog, any `forager` pool (`ForageYields`, `NightForageYields`, `ZoneForageYields`, `StormForageYields`), any non-boss mob's drops/loot_pool, or with `quantity > 1` in any recipe.
     6. **New T1 Raw Reachability & Legacy Recipe Non-Stranding Guard:** All 4 new T1 raw materials (`iron-ore`, `raw-hide`, `raw-flax`, `rough-timber`) are reachable in `forager` or `corpse_salvage` pools, and all 127 existing legacy `ComponentTag` recipes remain 100% satisfiable.
2. **Deliberate Break / Stress Check**
   - Run `go test ./internal/guards -run TestMaterialCatalog` BEFORE editing `materials-40000/` and confirm it fails loudly on current unstandardized values, missing `material_categories`, missing `stat_biases`, and T1 items below `4g`.
3. **Green (Minimal Implementation)**
   - Run `python tools/id_inventory.py` to allocate 4 unused IDs in `materials-40000/` for `iron-ore` (→ `40001`), `raw-hide` (→ `40002`), `raw-flax` (→ `40007`), and `rough-timber` (→ `40003`).
   - Standardize all `is_component: true` files in `materials-40000/`:
     - Re-tier and reprice onto the 6 tiers; keep `40198–40204`, Crash Site non-boss relics `40169–40173`, and `40205 Scab-Chitin Plate` (intentionally kept at T5 `500g` because it drops from non-boss `9568 A Pale Creeper`, preserving the T6 boss-only invariant) at T5 (`400–600g`); place boss-only capstones (`40190–40197`, `40206–40207`, and `40166`/`40174`/`40175` only after verifying `quantity == 1` in all recipes and `0` shops/non-boss mobs) at T6 (`4000–6000g`).
     - Author `material_categories:` and `stat_biases:` on all crafting materials (quote any description containing `: `; filename matches `name:`).
     - Audit and wire safe `refines_to:` links on the 7 existing raw materials (`40069`, `40059`, `40052`, `40070`, `40055`, `40049`, `40025`) only where single-hop, same-tier, and non-stranding to legacy `ComponentTag` recipes.
     - Remediate any T6 shop/non-boss mob drop violations surfaced by Guard #5.
   - Wire `iron-ore`, `raw-flax`, `rough-timber` into `internal/forager/forage_core.go` biome pools (preserving `ZoneForageYields` for regional material affinity) and wire `raw-hide` into `internal/crafting/corpse_salvage.go`.
   - Run: `go test ./internal/guards/... ./internal/forager/... ./internal/crafting/...`
4. **Refactor & Stage Exit**
   - Update `internal/guards/context.md`, `internal/forager/context.md`, `internal/crafting/context.md`.

---

### Stage 3b: Activate Live Quality Stamping & `refine` Command / Help

**Files touched:**
- `internal/actions/forage.go`, `internal/actions/forage_test.go`
- `internal/actions/salvage.go`, `internal/actions/salvage_test.go`
- `internal/usercommands/refine.go`, `internal/usercommands/refine_test.go`, `internal/usercommands/usercommands.go`
- `_datafiles/world/dogmud/templates/help/refine.template`
- `docs/PATCH_NOTES.md`

1. **Red (Tests & Guards First)**
   - `actions.Forage`: stamps `crafting.RollMaterialQuality(crafting.NormalizeContestMargin(coreResult.ContestResult), items.QualityStandard, false)` on found items with `MaterialTier > 0`; leaves `MaterialTier == 0` items at `QualityStandard`.
   - `salvageCorpse`: uses `crafting.RollSalvageReturnsWithMargins` and stamps `MaterialQuality` directly in `salvageCorpse` (NOT inside shared `storeRecovered`!) on recovered materials with `MaterialTier > 0`; tests verify Poor/Standard/Fine margin outcomes, `MaterialTier == 0` non-stamping, and that `salvageItem` leaves `MaterialQuality == QualityStandard` untouched.
   - `usercommands.Refine`: bare `refine` lists refinable carried materials with quality labels; `refine <material>` and `refine poor/fine <material>` invoke `actions.Refine` and emit clear player-facing success/failure/refusal lines.
2. **Deliberate Break / Stress Check**
   - Temporarily stamp quality inside `storeRecovered` → `salvageItem` non-regression test fails.
   - Temporarily pass `0` margin in `salvageCorpse` → `QualityStandard`/`QualityFine` corpse-salvage tests fail.
3. **Green (Minimal Implementation)**
   - Activate quality stamping in `actions.Forage` and `salvageCorpse` (keeping `storeRecovered` quality-agnostic).
   - Add `internal/usercommands/refine.go`, register `refine` in `internal/usercommands/usercommands.go`, author `_datafiles/world/dogmud/templates/help/refine.template` (80-char hard wrap, no raw numbers, no em dashes), and add a dated player-facing entry to `docs/PATCH_NOTES.md`.
   - Run: `go test ./internal/actions/... ./internal/usercommands/... ./internal/guards/...`
4. **Refactor & Stage Exit**
   - Update `internal/usercommands/context.md` and `internal/actions/context.md`.

---

## Final Verification & Smoke Plan (PR 2)

- **Build & Test:**
  - `gofmt -l internal/ modules/` (empty)
  - `go build ./...`
  - `go test -race ./internal/configs/... ./internal/items/... ./internal/crafting/... ./internal/forager/... ./internal/actions/... ./internal/usercommands/... ./internal/characters/... ./internal/users/... ./internal/guards/...`
  - `go test . -run "TestEveryItemHolderIsASweepRootOrTransient|TestItemWalkersVisitEveryItemField"`
  - `python tools/context_md_audit.py`
- **Boot Check:**
  - Confirm `Logging.LogToFile: false` in `_datafiles/config.yaml`.
  - Detached-worktree boot check using `C:/tmp/dogmud-boot-check/boot-check.exe` confirming one `Server Ready` and zero panics/crashes, then clean up worktree.
- **Mandatory Playtest Gate (SOP #6):**
  - Complete an in-game playtest via `source-command-playtest` covering: `help refine`, bare `refine`, `refine <mat>` (success, failure, `poor`/`fine` targeting, stacked 1-unit decrement), the 4 new T1 raw items, generic station crafting (cross-bench + Walking Chrysalis), and `forage` / corpse `salvage` quality labels (`Poor`/`Fine`).
  - **Never commit or display `tools/playtest/targets.yaml`.**
- **End-of-Slice CAR:**
  - Run Council of Skeptics CAR (`skeptics_start_review` with `mode: "car"`) on PR 2 before merging.
- **CI & Ship:**
  - Push `feature/1129-ce3-catalog-and-refine-activation`, open PR (`--repo pruuk/DOGMud --base master`), verify all GitHub CI checks pass, merge (`--merge --delete-branch`), check/remove stray `refs/tags/master` on `origin`, update `docs/roadmaps/CURRENT_BACKLOG.md`, and close GitHub issue `#1129`.
- **Expected `context.md` Updates:**
  - `internal/configs/context.md`, `internal/items/context.md`, `internal/crafting/context.md`, `internal/forager/context.md`, `internal/actions/context.md`, `internal/usercommands/context.md`, `internal/characters/context.md`, `internal/users/context.md`, `internal/guards/context.md`.

## Adversarial Review Log (`rev_21650bfa33a4aeb1cabcceb9ad5efc87`)
- **Findings addressed (12/12):**
  - `A-001`: Specified carried-only fast path, `ItemTag`-first + MRV ordering, and `maxBacktrackSteps = 4096` bound on `matchIngredientSlots`.
  - `A-002`: Added full `actions.Refine` contest scoring (`CraftScore * SightMult`), tier-scaled difficulty, `RunWithFloors(..., CraftFloor)`, and single-unit stack decrement tests & break checks.
  - `A-003`: Made `source-command-playtest` mandatory (SOP #6) with explicit `tools/playtest/targets.yaml` guard.
  - `A-004`: Split CE-3 into 2 sequential, production-safe PRs (PR 1 engine + idempotent migration; PR 2 6-tier catalog + player-facing activation + world guards).
  - `A-005`: Kept `RecipeSpec.Validate()` on schema + `ItemTag` checks, enforced runtime per-recipe max-1-Unique cap in `matchIngredientSlots`, and added `ItemTag`-before-`MaterialCategory` priority tests.
  - `A-006`: Made `ValidateMaterialCatalog` the single fail-fast populated-metadata validator in `LoadDataFiles()`, leaving world completeness and T6 exclusivity to `material_catalog_guard_test.go`.
  - `A-007`: Unified cheapest-first comparator (`CompareCheapestMaterial`) and deterministic carried-container traversal (`CarriedMaterialPools`) across crafting and `actions.Refine`.
  - `A-008`: Added `RollSalvageReturnsWithMargins` in `internal/crafting/salvage.go` so `salvageCorpse` stamps quality directly using resolved per-unit contest margins while keeping shared `storeRecovered` quality-agnostic.
  - `A-009`: Restored `corpse_salvage.go` wiring, T1 raw reachability & legacy recipe non-stranding guards, explicit `40169–40175` and 7-item raw audits, and utilitarian-exempt `len(StatBiases) >= 1` guard.
  - `A-010`: Removed the `SwapToAlt`/`Copyover` hedge; added one shared post-load migration helper wired into `LoadUser`, `SwapToAlt`, and `Copyover`, plus load-path and `stackIdentity` tests.
  - `A-011`: Switched branch names to `feature/...` and added post-merge `refs/tags/master` cleanup check.
  - `A-012`: Added `internal/guards/context.md` and `python tools/context_md_audit.py`.
- **Concerns addressed (2/2):**
  - `A-013`: Added Stage 2 audit and unification of all sibling `StationSatisfied` callers (enchanting, storage pull, recipe UI) onto generic `"crafting station"` copy.
  - `A-014`: Added read-only key-set parity guard between `items.ValidStatBiasKeys` and `affixgen.go:buildBonusWeights`.
- **Observations noted (1/1):**
  - `A-015`: Kept `NormalizeContestMargin` in `internal/crafting/quality.go` per approved spec; moving it onto `contest.Result` for `internal/combat` reuse can be a tiny post-CE-3 cleanup.
