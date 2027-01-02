# CE-M1: Zone-Configured Gathering Engine, `drop_only`, and 3x Geometric Tier Ladder — Design Spec

**Issue:** `#1149` (Parent Epic `#1126`)
**Roadmap:** `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`
**Status:** Approved (2027-01-01)
**Date:** 2027-01-01

---

## 1. Intent

Replace hardcoded biome/zone Go forage tables with a data-driven, zone-configured gathering engine where every zone declares its own gathering eligibility, maximum material tier (`1..6`), allowed gatherable material categories, regional material leans, and (for endgame `max_tier: 6` zones) explicit T6 allowlists. Higher-tier materials become geometrically rarer (~3x per tier: `1 / 3 / 9 / 27 / 81 / 243`), multi-discipline shared materials appear more often than single-discipline materials, and creators can mark boss/mob-exclusive materials `drop_only: true` so they never leak into gathering pools.

Both players and autonomous NPC foragers obey the same zone-level configuration — no duplicate NPC-only tier caps — and the tier probability math is exposed as a pure helper so the future admin dashboard (`CE-13`, `#1153`) reads the exact same rates the live game rolls.

---

## 2. Verified Facts

- `internal/rooms/zoneconfig.go`: `ZoneConfig` is loaded from `_datafiles/world/dogmud/rooms/<zone>/zone-config.yaml` (all 48 zones have one), validated via `(*ZoneConfig).Validate()`, and queried at runtime via `rooms.GetZoneConfig(zone)`.
- `internal/items/itemspec.go` & `internal/items/material_catalog.go`: `ItemSpec` carries `MaterialTier` (`1..6`), `MaterialCategories` (validated against the 47 canonical categories in `internal/items/material_catalog.go`), `ComponentTag`, and `RefinesTo`. New YAML fields on `ItemSpec` must be registered in `itemSpecDataFields` (enforced by `internal/guards`).
- `internal/forager/forage_core.go`: Currently uses static Go maps (`ForageYields`, `NightForageYields`, `ZoneForageYields`, `StormForageYields`), with `ForageAttempt` and pure `ForageCore(a ForageAttempt) ForageResult`. `ForageCore` is explicitly documented as pure (no side effects or global singleton reads).
- `internal/actions/forage.go`: `actions.Forage(actor, opts)` is the single shared entry point called by both player `forage` (`internal/usercommands/`) and NPC `forager_step` (`internal/behaviortree/actions_forager.go`). It resolves `room := actor.GetRoom()`, checks `ForageableBiome(room)`, runs the `6 rounds` cooldown, computes `SearchScore * SightMult`, calls `forageCoreFn(attempt)`, and stamps `MaterialQuality` from `coreResult.ContestResult`.
- `internal/guards/material_catalog_guard_test.go`: Currently asserts T6 Unique items never appear in `forager.ForageYields`, `NightForageYields`, `ZoneForageYields`, `StormForageYields`, vendor shops, or non-boss mob drops.
- `internal/configs/config.balance.go` & `_datafiles/config.yaml`: Live balance values always come from `_datafiles/config.yaml` (never Go defaults alone).

---

## 3. Prior Art & Unification Plan

- **Single gathering entry point:** Keep `actions.Forage` -> `forager.ForageCore` as the sole forage execution path for both players and NPC foragers.
- **Pure `internal/forager` boundary (no global singletons, no `forager -> rooms` config coupling):** Keep `forager.ForageCore`, `BuildZoneGatherPool`, `ComputeTierWeights`, `ComputeTierProbabilities`, and `RollZoneGather` 100% pure by passing a plain `forager.ZoneGatherInput` value struct (config + candidate catalog slice + balance weights) built by `actions.Forage`.
- **Single taxonomy owner in `internal/items`:** Place `IsGatherableCategory(cat)` and `IsSharedGatherCategory(cat)` in `internal/items/material_catalog.go` alongside `ValidMaterialCategory` so category classification is never duplicated across packages.
- **Single zone metadata source:** Attach `Gathering *ZoneGatheringConfig` directly to `rooms.ZoneConfig` (`zone-config.yaml`) rather than creating a separate gathering YAML tree.
- **Shared tier-probability math:** Place `ComputeTierWeights` and `ComputeTierProbabilities` in `internal/forager/zone_gathering.go` so both live `RollZoneGather` and the `CE-13` admin dashboard compute identical tier drop percentages from `GatherTierRarityBase`.
- **Clean migration bridge:** During `CE-M1`, zones whose `zone-config.yaml` omits `gathering:` fall back to the existing `ForageYields` / `ZoneForageYields` maps unchanged (still filtering out `drop_only: true` items) until `CE-M3` (`#1151`) populates all 48 zones and deletes the legacy maps.

---

## 4. User Rulings

1. **`drop_only` item flag (2027-01-01):** Add `drop_only: true` on `ItemSpec` so creators/gods can explicitly exclude boss-core or mob-specific loot (e.g., Blackrazor cores) from all gathering pools (both zone-configured and legacy) regardless of tier or category.
2. **Strict `t6_allowlist` for T6 zones (2027-01-01):** T6 Unique materials are gatherable ONLY in zones explicitly configured with `max_tier: 6` AND listed in that zone's `t6_allowlist` (and not marked `drop_only: true`). Zones with `max_tier < 6` can never roll T6.
3. **3x geometric tier rarity ladder (2027-01-01):** Each step up in material tier is ~3x rarer on gather (`1 / 3 / 9 / 27 / 81 / 243` relative weights across T1..T6), controlled by a config knob (`GatherTierRarityBase: 3.0`). A zone with `max_tier: N` rolls across active tiers `1..N`.
4. **Shared vs. discipline-specific base weights (2027-01-01):** Multi-discipline shared material categories (metals, woods, hides, gems, essences) have a higher base gather weight than single-discipline categories (whetstones, stones, fibers, herbs, reagents, produce, meats, spices, fuel), configurable via balance knobs.
5. **Zone-side gating only — no separate NPC tier cap (2027-01-01):** When a zone has `gathering:` configured, both players and NPC foragers use that zone's config uniformly; safety is controlled by which zones exist in the forager's territory and what `max_tier` those zones declare.
6. **Legacy fallback until CE-M3 (2027-01-01):** Unconfigured zones (`gathering == nil`) continue using legacy `ForageYields` (preserving legacy NPC exclusion of `ZoneForageYields`/`StormForageYields`, while honoring `drop_only: true`) until `CE-M3` populates all 48 zones and retires the legacy maps.

---

## 5. What the User Gets

- **Creators & gods:** Can configure gathering per zone directly in `zone-config.yaml` (`enabled`, `max_tier`, `categories`, `leans`, `night_leans`, `storm_leans`, `t6_allowlist`), mark time/weather-exclusive materials (`gather_condition: night | storm`) without blacklisting them in 48 zones, and lock boss/mob-only materials out of gathering with `drop_only: true`.
- **Players:** In any zone with `gathering:` configured (on standard gatherable biomes):
  - Gathering respects the zone's `enabled` gate (returning the standard refusal without burning cooldown when disabled) and biome gate.
  - Successful gathers roll tier via the 3x geometric ladder (`1..max_tier`), then roll a material within that tier weighted by shared/specific base weight and zone/night/storm leans.
  - T6 finds are possible only in `max_tier: 6` zones and only for that zone's allowlisted non-`drop_only` T6 material(s).
  - Existing CE-3 quality rolling (`Poor`/`Standard`/`Fine`) continues seamlessly on top of the rolled item.
- **No regressions on unconfigured zones:** All 48 existing zones continue functioning via legacy `ForageYields` until `CE-M3`.

---

## 6. Design Outline

### 6.1 `ItemSpec` Gathering Fields & Category Taxonomy (`internal/items`)
- Add two optional YAML fields to `ItemSpec` in `internal/items/itemspec.go` (both registered in `itemSpecDataFields`):
  - `DropOnly bool` (`yaml:"drop_only,omitempty"`): excludes the item from all gathering pools (zone-configured and legacy).
  - `GatherCondition string` (`yaml:"gather_condition,omitempty"`): optional environmental gate (`""` = always, `"night"` = only when `AtNight == true`, `"storm"` = only when `Weather == "storm"`). Validated in `ItemSpec.Validate()` (rejects any other string). Prevents 48-zone blacklisting sprawl for night-only/storm-only materials like Moonpetal and Stormfront Residue.
- Add two canonical predicates in `internal/items/material_catalog.go` (single source of truth alongside `ValidMaterialCategory`):
  - `IsGatherableCategory(cat string) bool`: true ONLY for raw/natural gatherable categories — the 12 raw categories (`raw_ore`, `raw_wood`, `raw_hide`, `raw_fiber`, `raw_stone`, `raw_gem`, `raw_herb`, `raw_reagent`, `raw_produce`, `raw_meat`, `raw_essence`, `spice`) plus naturally found mineral/fuel categories (`whetstone`, `fuel`). Rejects all refined/crafted categories (`refined_metal`, `refined_wood`, `laminate`, `leather`, `woven_cloth`, `carving_stone`, `cut_gem`, `inlay`, `prepared_herb`, `refined_reagent`, `prepared_food`, `parchment`, `refined_essence`, `binding_agent`, `vessel`, and all `comp_*`).
  - `IsSharedGatherCategory(cat string) bool`: true for the 5 multi-discipline shared gatherable categories (`raw_ore`, `raw_wood`, `raw_hide`, `raw_gem`, `raw_essence`); false for single-discipline gatherable categories.
- Expose a clean read-only catalog snapshot helper in `internal/items` (or reuse existing `GetAllItemSpecs`) for `actions.Forage` and boot validation.

### 6.2 Balance Config Knobs (`internal/configs`, `_datafiles/config.yaml`)
Add three knobs to `Balance` (validated in `config.balance.shops.go` with finite/range checks, and populated in `_datafiles/config.yaml`):
- `GatherTierRarityBase` (`ConfigFloat`, default `3.0`; validator resets NaN/Inf or `<= 1.0` to `3.0`, caps `> 20.0` to `20.0` to prevent overflow in `math.Pow`).
- `GatherSharedMaterialWeight` (`ConfigFloat`, default `2.0`; validator resets NaN/Inf or `<= 0` to `2.0`, caps `> 1000.0`).
- `GatherSpecificMaterialWeight` (`ConfigFloat`, default `1.0`; validator resets NaN/Inf or `<= 0` to `1.0`, caps `> 1000.0`).

### 6.3 Zone Gathering Schema & Fail-Closed Boot Validation (`internal/rooms`, `main.go`)
Add `Gathering *ZoneGatheringConfig` (`yaml:"gathering,omitempty"`) to `ZoneConfig` in `internal/rooms/zoneconfig.go`:
- `Enabled bool` (`yaml:"enabled"`)
- `MaxTier int` (`yaml:"max_tier,omitempty"`) — `0..6`
- `Categories []string` (`yaml:"categories,omitempty"`) — canonical gatherable categories (`items.IsGatherableCategory`)
- `Leans map[string]float64` (`yaml:"leans,omitempty"`) — keyed by `component_tag`; multiplier `>= 0` (`0` excludes item from this zone; unset defaults to `1.0`)
- `NightLeans map[string]float64` (`yaml:"night_leans,omitempty"`) — optional **override** multiplier applied in place of `Leans[tag]` when `AtNight == true` (so a `0` daytime lean can become `> 0` at night)
- `StormLeans map[string]float64` (`yaml:"storm_leans,omitempty"`) — optional **override** multiplier applied in place of `Leans[tag]` when `Weather == "storm"` (and if both night and storm apply to the same tag, `night_leans * storm_leans` applies cleanly)
- `T6Allowlist []string` (`yaml:"t6_allowlist,omitempty"`) — `component_tag`s permitted when `MaxTier == 6`

Two-stage fail-closed validation:
1. **Structural validation in `(*ZoneConfig).Validate()`** (runs on zone load):
   - `MaxTier` in `0..6`.
   - If `Enabled`: `MaxTier >= 1` AND `len(Categories) >= 1`.
   - Every entry in `Categories` is non-empty, unique, and passes `items.IsGatherableCategory(cat)`.
   - Every key in `Leans`, `NightLeans`, `StormLeans` is non-empty (trimmed), and every value is finite (`!math.IsNaN && !math.IsInf`) and `>= 0`.
   - If `Enabled && MaxTier == 6`: `len(T6Allowlist) >= 1` with non-empty unique entries; if `MaxTier < 6`: `len(T6Allowlist) == 0`.
2. **Cross-catalog boot validation (`rooms.ValidateZoneGatheringAgainstCatalog()` called in `main.go` after items and rooms finish loading):**
   - Every `t6_allowlist` tag must resolve to at least one `ItemSpec` with `MaterialTier == 6 && !DropOnly`.
   - Every key in `Leans`, `NightLeans`, `StormLeans` must resolve to an existing `ItemSpec` `ComponentTag`.
   - Boot panics on any mismatch (matching DOGMud's fail-closed data validation standard).

### 6.4 Pure Zone Gathering Engine (`internal/forager/zone_gathering.go`)
- **Pure value types (zero global reads, zero `internal/rooms` import):**
  - `ZoneGatherConfig`: plain mirror of `rooms.ZoneGatheringConfig` fields.
  - `GatherCandidateSpec`: plain projection of `ItemSpec` (`ItemId`, `ComponentTag`, `MaterialTier`, `MaterialCategories`, `DropOnly`, `GatherCondition`).
  - `ZoneGatherInput`: `{Config ZoneGatherConfig, Catalog []GatherCandidateSpec, RarityBase float64, SharedWeight float64, SpecificWeight float64}`.
- **Pool builder (`BuildZoneGatherPool`):**
  - Returns `nil` immediately if `!cfg.Enabled || cfg.MaxTier <= 0 || len(catalog) == 0`.
  - Per-item eligibility:
    1. `spec.ItemId > 0 && !spec.DropOnly`
    2. `spec.GatherCondition` satisfied (`""` always; `"night"` requires `atNight`; `"storm"` requires `weather == "storm"`).
    3. **T1–T5 (`spec.MaterialTier >= 1 && spec.MaterialTier <= min(cfg.MaxTier, 5)`):** MUST carry at least one category in `cfg.Categories` (using `items.IsSharedGatherCategory` for base weight; if multiple matching categories exist, `SharedWeight` wins and the item is counted once).
    4. **T6 (`spec.MaterialTier == 6`):** Eligible IF AND ONLY IF `cfg.MaxTier == 6` AND `spec.ComponentTag != ""` matches `cfg.T6Allowlist` (does NOT require adding an unrelated category to `cfg.Categories`; base weight is `SharedWeight` if any of its categories is shared, else `SpecificWeight`).
    5. **Effective weight:**
       - Start with `mult = 1.0`. If `tag` is present in `cfg.Leans`, `mult = cfg.Leans[tag]`.
       - If `atNight` and `tag` is present in `cfg.NightLeans`, override with `nightMult := cfg.NightLeans[tag]` (and if `weather == "storm"` also has `cfg.StormLeans[tag]`, multiply `nightMult * stormMult`; if only storm applies, override with `cfg.StormLeans[tag]`).
       - `effectiveWeight = baseWeight * mult`. Exclude if `!finite || effectiveWeight <= 0`.
  - Returns `map[int][]WeightedGatherCandidate` keyed by tier `1..cfg.MaxTier`, each tier slice sorted by `ItemId` ASC for determinism.
- **Tier weights & probabilities (`ComputeTierWeights`, `ComputeTierProbabilities`):**
  - Defensive guards: if `len(activeTiers) == 0`, return `nil`; if `!finite(rarityBase) || rarityBase <= 1.0`, treat as `3.0` (capped at `20.0`).
  - `weight(t) = math.Pow(rarityBase, float64(maxTier - t))` for each `t` in sorted `activeTiers`.
  - `ComputeTierProbabilities` normalizes weights to sum to `1.0`. Exposed publicly for `CE-13`.
- **Two-stage deterministic roller (`RollZoneGather`):**
  - Accepts `rollTier, rollItem func() float64` returning `[0, 1)`.
  - Returns `(0, false)` cleanly if pool is empty or total weight `<= 0`.
  - Step 1: Roll tier from sorted `activeTiers` using `ComputeTierWeights`.
  - Step 2: Roll item within that tier's sorted candidates using effective weights.
- **Integration with `ForageCore` & `actions.Forage`:**
  - Add optional `ZoneGather *ZoneGatherInput` and `DropOnlyFilter func(itemId int) bool` to `ForageAttempt`.
  - In `actions.Forage`:
    - Look up `zc := rooms.GetZoneConfig(room.Zone)`.
    - If `zc != nil && zc.Gathering != nil`:
      - If `!zc.Gathering.Enabled` -> emit player refusal (`There is nothing here worth foraging.`) and return `Reason: "zone gathering disabled"` BEFORE consuming cooldown.
      - Build `ZoneGatherInput` from `zc.Gathering`, `items` catalog snapshot, and `configs.GetBalanceConfig()`, and set `attempt.Zone = room.Zone`, `attempt.Weather = currentWeatherType(room.Zone)` for **both** players and NPCs.
    - Else (unconfigured legacy zone): preserve exact existing behavior (`Zone`/`Weather` populated only for `actor.IsPlayer()`, plus pass `DropOnlyFilter` checking `items.GetItemSpec(id).DropOnly` so `drop_only: true` is enforced on legacy pools too).
  - In `ForageCore`:
    - When `a.ZoneGather != nil`: run `contest.AgainstDifficulty(a.SearchScore, diff)` (using `ForageDifficulty[a.Biome]`); on success call `BuildZoneGatherPool` + `RollZoneGather`. If pool is empty, return `Found: false` cleanly.
    - When `a.ZoneGather == nil`: run legacy `buildForagePool` filtered by `a.DropOnlyFilter`.

### 6.5 World Guards & `context.md` Updates
- Update `internal/guards/material_catalog_guard_test.go`:
  - Assert no `drop_only: true` item appears in legacy `ForageYields`/`NightForageYields`/`ZoneForageYields`/`StormForageYields`.
  - Assert every `_datafiles/world/dogmud/rooms/*/zone-config.yaml` passes `ZoneConfig.Validate()` and `ValidateZoneGatheringAgainstCatalog()`.
  - Assert every non-`drop_only` gatherable item (`MaterialTier >= 1` and `IsGatherableCategory`) has a non-empty `ComponentTag` (ensuring `leans` and `t6_allowlist` can always target it cleanly).
- Update `internal/items/context.md`, `internal/rooms/context.md`, `internal/forager/context.md`, `internal/configs/context.md`, and `internal/actions/context.md` and run `python tools/context_md_audit.py`.

---

## 7. Agent Post-Brainstorm Decisions

- Added `GatherCondition` (`"" | "night" | "storm"`) on `ItemSpec` and **override semantics** for `night_leans` / `storm_leans` (replacing `leans[tag]` when active) so night-only and storm-only materials (e.g. Moonpetal, Stormfront Residue) work cleanly without requiring 48-zone blacklisting or breaking `0 * mult == 0`.
- Restricted `ZoneGatheringConfig.Categories` to `items.IsGatherableCategory` (raw categories + `whetstone` + `fuel`), preventing refined/crafted components from ever being configured into gathering pools.
- Kept `internal/forager` 100% pure (zero global singleton reads and no `internal/rooms` import in `zone_gathering.go`) by passing `forager.ZoneGatherInput` from `actions.Forage`.
- Enforced `drop_only: true` on both zone-configured AND legacy forage pools, and wired cross-catalog validation at server boot (`main.go`) in addition to test guards.

---

## 8. Scope / Out of Scope

**In scope (`CE-M1`):**
- `ItemSpec.DropOnly` + `ItemSpec.GatherCondition` + `itemSpecDataFields` registration + `items.IsGatherableCategory` / `items.IsSharedGatherCategory`.
- `GatherTierRarityBase`, `GatherSharedMaterialWeight`, `GatherSpecificMaterialWeight` balance knobs + `_datafiles/config.yaml`.
- `rooms.ZoneGatheringConfig` + `ZoneConfig.Validate()` + boot-time `ValidateZoneGatheringAgainstCatalog()` in `main.go`.
- Pure `internal/forager/zone_gathering.go` (`BuildZoneGatherPool`, `ComputeTierWeights`, `ComputeTierProbabilities`, `RollZoneGather`) + `ForageCore` / `actions.Forage` wiring with legacy fallback.
- Unit tests, integration tests, world guards, `context.md` updates + `tools/context_md_audit.py`, and roadmap/backlog updates.

**Out of scope (deferred to subsequent slices):**
- Authoring the new T1–T5 all-disciplines material catalog and tagging existing boss cores `drop_only: true` (`CE-M2`, `#1150`).
- Populating `gathering:` across all 48 `zone-config.yaml` files and deleting legacy `ForageYields` (`CE-M3`, `#1151`).
- Optional news/rumor broadcast for rare finds (follow-up after `CE-M3`).
- Admin dashboard Zone Gathering table (`CE-13`, `#1153`).

---

## 9. Testing & Guards

- **Config tests (`internal/configs`):** Default values, NaN/Inf/boundary clamping (`GatherTierRarityBase <= 1.0` -> `3.0`, `> 20.0` -> `20.0`; weights `<= 0` self-heal), and shipped `_datafiles/config.yaml` parity.
- **Items tests (`internal/items`):** `GatherCondition` validation, `IsGatherableCategory` (accepts raw + `whetstone`/`fuel`, rejects refined & `comp_*`), `IsSharedGatherCategory`, and `itemSpecDataFields` parity for `drop_only` & `gather_condition`.
- **ZoneConfig tests (`internal/rooms`):** Rejects invalid `max_tier`, `enabled: true` with `max_tier: 0` or empty `categories`, refined/unknown categories, blank/negative/NaN/Inf lean keys/values, `max_tier == 6` with empty `t6_allowlist`, `max_tier < 6` with non-empty `t6_allowlist`, duplicate entries; `ValidateZoneGatheringAgainstCatalog` rejects unknown tags and `drop_only` or non-T6 allowlist targets.
- **Pure gathering tests (`internal/forager`):**
  - `ComputeTierProbabilities` verifies exact `1/3/9/27/81/243` ratios across T1..T6, sparse tiers, empty input, and defensive `rarityBase <= 1` / NaN fallback.
  - `BuildZoneGatherPool` verifies disabled/empty guard, `DropOnly` exclusion, `GatherCondition` (`night`/`storm`), `max_tier` ceiling, `categories` filtering, `shared > specific` weighting without double-counting, `leans: 0` exclusion, `night_leans` / `storm_leans` override semantics, and strict `t6_allowlist` gating (rejecting `DropOnly` even if allowlisted).
  - `RollZoneGather` deterministic boundary rolls, empty-pool `(0, false)` return, and Monte Carlo ratio check confirming ~3x per tier.
  - Legacy fallback test confirming `ZoneGather == nil` preserves legacy `ForageYields` behavior while honoring `DropOnlyFilter`.
- **Action tests (`internal/actions`):** `actions.Forage` respects `gathering.enabled: false` (refusal, no cooldown burned), passes `ZoneGather` uniformly for both players and NPCs when configured, and preserves legacy NPC isolation when unconfigured.
- **World guards (`internal/guards`):** All 48 `zone-config.yaml` files validate cleanly, no `drop_only` items in legacy forage maps, and all gatherable catalog items have non-empty `ComponentTag`.

---

## 10. Definition of Done

- Any zone using standard gatherable biomes can opt into data-driven gathering purely by adding a `gathering:` block to its `zone-config.yaml`, with zero Go code edits.
- A `max_tier: N` zone never rolls materials above tier `N`, rolls active tiers in exact `GatherTierRarityBase` (`3x`) geometric ratios, applies shared/specific weights and zone/night/storm leans, honors `gather_condition`, and never rolls `drop_only: true` items (on either zone-configured or legacy paths).
- T6 Unique items are gatherable only in `max_tier: 6` zones and only when explicitly named in `t6_allowlist` (and not `drop_only`).
- `internal/forager` remains 100% pure (zero global singleton reads, no `rooms` import in `zone_gathering.go`), all touched `context.md` files pass `tools/context_md_audit.py`, and all existing tests, guards, lint, and detached-worktree boot check pass.
