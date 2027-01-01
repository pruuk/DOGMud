# CE-M3: World Zone Gathering Distribution, Regional Leans & Legacy `ForageYields` Removal — Design Spec

**Issue:** `#1151` (Parent Epic `#1126`)
**Roadmap:** `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`
**Status:** Approved (2027-01-01)
**Date:** 2027-01-01

---

## 1. Intent

Activate data-driven, zone-configured gathering (`CE-M1`, `#1149`) across **all 48 world zones** on Thera using the full T1–T6 all-disciplines material catalog (`CE-M2`, `#1150`), and retire the hardcoded `ForageYields`, `NightForageYields`, `ZoneForageYields`, and `StormForageYields` Go maps so `zone-config.yaml` is the single source of truth for gathering across both players and autonomous NPC foragers.

Every zone's `max_tier` matches its danger and progression band (17 city/safe/meta zones disabled; 7 T1 starter zones; 9 T2 early-mid zones; 7 T3 regional mid-tier zones; 3 T4 dangerous rare zones; 2 T5 endgame zones including old-tech Crash Site; 3 T6 apex zones with explicit `t6_allowlist`s). Regional leans ground the world (Basalt-Iron in Pothole Coulee, Lake-Iron in Stillwater, Titanium/Reactor-Glass/Aramid concentrated in Crash Site Interior with sparse surface crash-ridge debris on Eastern Highlands, Mutated Chrysalis mats in The Foldweave, Stormfront Residue during Eastern Highlands storms).

To honor `AGENTS.md` (don't mix multi-package engine changes with 48-zone content edits in one PR), CE-M3 ships as **3 sequenced PRs**:
- **PR 1 (Engine Prep):** `AllowInterior`, 6 missing biomes in `ForageDifficulty`, single shared `ForageBiomeDifficulty`, `ProjectZoneGatherConfig`, `ProjectCatalogSpecs`, & `ReachableItemsForZone` helpers, value-copied `rooms.ZoneGatheringConfigs()`, and `questworld` migration (scoping legacy fallback strictly to unconfigured `Gathering == nil` zones until PR 2 configures all 48 zones).
- **PR 2 (48-Zone Content, Worldbuilding Guide & Guards):** Populate `gathering:` on all 48 `zone-config.yaml` files (achieving the PR 2 transitional invariant: zero unconfigured zones while legacy Go maps remain compiled until PR 3), author `docs/worldbuilding/GATHERING_AND_TRADE_GUIDE.md` (grounded in *What the Moons Keep* v1.1) and link it from `internal/rooms/context.md`, `internal/forager/context.md`, and `docs/worldbuilding/ZONE_EXPANSION.md`, upgrade all 7 world guards, and run SOP #6 live playtest.
- **PR 3 (Legacy `ForageYields` Deletion):** Delete `ForageYields`, `NightForageYields`, `ZoneForageYields`, `StormForageYields`, `buildForagePool`, and `ForageAttempt.DropOnlyFilter`; add `ForageResult.Unconfigured`; remove legacy fallbacks from `actions.Forage`, `actions.ForageableBiome`, and `questworld/sources.go`; migrate legacy unit tests; close `#1151`.

---

## 2. Verified Facts

- All 48 zones under `_datafiles/world/dogmud/rooms/` carry a `zone-config.yaml` loaded by `rooms.LoadDataFiles()` and validated at boot by `rooms.ValidateZoneGatheringAgainstCatalog(items.GetAllItemSpecs())` (`main.go`).
- `internal/forager/forage_core.go` currently defines 9 biomes in `ForageDifficulty` (`farmland`, `forest`, `land`, `swamp`, `shore`, `water`, `cave`, `mountains`, `cliffs`), plus the 4 legacy maps (`ForageYields`, `NightForageYields`, `ZoneForageYields`, `StormForageYields`).
- Live zone biome audit (2027-01-01) shows active gatherable zones also use `plains` (`dustwalk_road`, `marches_spur_road`), `dense_forest` (`ashwick`, `cascade_pass_road`, `the_fernway_south`), `river` (`watchers_crossing`), `sewer` (`new_plymouth_sewers`), `spiderweb` (`the_foldweave`), `ether` (`instance_planar_oasis`), and `interior` (`crash_site_interior`, 31/31 rooms).
- `internal/forager/zone_gathering.go:BuildZoneGatherPool` already excludes any material whose `leans[tag] == 0` (tested in CE-M1 `TestBuildZoneGatherPool`), and `night_leans` / `storm_leans` override `leans[tag]` when active.
- `internal/actions/forage.go:ForageableBiome(room)` checks `forager.ForageDifficulty[room.GetBiome().BiomeId]` and `zc.Gathering.Enabled`.
- `internal/questworld/sources.go:150` iterates `forager.ForageYields`, `NightForageYields`, `ZoneForageYields`, and `StormForageYields` to discover gatherable quest item sources.
- `internal/guards/material_catalog_guard_test.go` checks `forager.ForageYields` / `NightForageYields` / `ZoneForageYields` / `StormForageYields` in Guards 5b (T6 exclusivity), 6 (T1 raw reachability), and 7a (`drop_only` exclusion).
- Autonomous NPC foragers (`Tova` in Stillwater Marsh, `Halix` in Ironwind Steppe, `Kessa` in The Fernway) route through `actions.Forage` -> `forager.ForageCore` and automatically inherit zone-side `gathering:` configs.

---

## 3. Prior Art & Unification Plan

- **Single biome/interior authority:** Add `forager.ForageBiomeDifficulty(biome string, allowInterior bool) (float64, bool)` in `internal/forager/forage_core.go` (covering all 15 outdoor/dungeon/endgame biomes plus `"interior"` -> `140` iff `allowInterior == true`). Used by `ForageCore`, `actions.ForageableBiome`, and `internal/guards` — zero duplication.
- **Single 4-state reachability walker:** Add `forager.ReachableItemsForZone(cfg ZoneGatherConfig, catalog []GatherCandidateSpec) map[int]bool` in `internal/forager/zone_gathering.go` (unioning `BuildZoneGatherPool` across all four `(weather, atNight)` states: day/calm, night/calm, day/storm, and night/storm). Reused by both `internal/questworld/sources.go` and `internal/guards/material_catalog_guard_test.go`.
- **Single config & catalog projection:** Add `forager.ProjectZoneGatherConfig(rooms.ZoneGatheringConfig) ZoneGatherConfig` and `forager.ProjectCatalogSpecs(map[int]*items.ItemSpec) []GatherCandidateSpec` (preserving `DropOnly` so `BuildZoneGatherPool` remains the single authoritative `DropOnly` gate).
- **Safe read-only zone accessor:** Add `rooms.ZoneGatheringConfigs() map[string]rooms.ZoneGatheringConfig` returning deep-copied values (never exposing mutable internal `*ZoneConfig` pointers).
- **Single source of truth (`zone-config.yaml`):** Populate all 48 `zone-config.yaml` files in PR 2 (zero unconfigured zones) and delete `ForageYields`, `NightForageYields`, `ZoneForageYields`, and `StormForageYields` in PR 3.

---

## 4. User Rulings

1. **Zone-side danger & tier gating (2027-01-01):** Rarer materials are restricted to harder zones (`max_tier: N` drops T1..TN at the 3x geometric ladder `1/3/9/27/81/243`). T6 mats are gatherable only in `max_tier: 6` zones via explicit `t6_allowlist`.
2. **Regional leans & old-tech / Chrysalis flavor (2027-01-01):** Old-tech T5 materials (Titanium, Reactor-Glass, Carbon-Composite, Ballistic-Polymer, Aramid, Coldlight Crystal, Cryo-Ration) lean heavily into Crash Site Interior (`5.0x`), with sparse surface crash-ridge debris (`titanium-ore`, `raw-reactor-glass`, `raw-coldlight-crystal`) allowed on the adjacent Eastern Highlands crash ridge and excluded (`0`) from non-crash wilderness zones; mutated Chrysalis armor/alloy/silk lean into The Foldweave and mutated-beast zones; regional metals/woods/herbs lean into their signature zones (Basalt-Iron in Pothole Coulee, Lake-Iron in Stillwater, etc.).
3. **Unified player + NPC zone-side gating (2027-01-01):** Both players and autonomous NPC foragers use the same `zone-config.yaml` `gathering:` config.
4. **Retire legacy `ForageYields` maps (2027-01-01):** Once all 48 zones have `gathering:` configured, remove the hardcoded `ForageYields` / `NightForageYields` / `ZoneForageYields` / `StormForageYields` Go maps.

---

## 5. What the User Gets

- **Every zone on Thera has a distinct, lore-grounded gathering identity:** Players foraging in Pothole Coulee find Basalt-Iron and Basalt Whetstones; Stillwater yields Lake-Iron and river catch; The Fernway yields Ironbark, Silk, and Truffles; Cascade Pass yields Mithril, Cobalt-Steel, and Frost-Berries; Crash Site Interior yields Titanium, Reactor-Glass, Aramid, and Coldlight Crystal; Eastern Highlands yields Adamantium, Diamonds, Stormfront Residue (in storms), and ultra-rare Pale-Grey Casting; Ironwind Steppe yields Apex-Beast hides and ultra-rare Gale-Sinew; The Foldweave yields Chrysalis-Alloy, Scab-Chitin, Chrysalis-Silk, and ultra-rare Folded-Space Silk.
- **Clean city/safe-zone boundaries:** All 17 city/hub/ferry/jail/meta zones explicitly disable gathering (`enabled: false`), hiding the touch-deck Forage button cleanly.
- **Zero orphaned gatherables & preserved quest items:** World guards guarantee every non-`drop_only` gatherable material (T1–T6) and every pre-CE-6c quest-foraged item (e.g., `Basalt-Iron Ore` in Pothole Coulee, `Lake-iron Nodule` in Stillwater, `T1` raw mats in T1 starter zones) is reachable in live zone pools.

---

## 6. Design Outline

### 6.1 Engine Prep (PR 1), Transitional Invariant (PR 2), & Legacy Removal (PR 3)
1. **PR 1 (`internal/rooms`, `internal/forager`, `internal/actions`, `internal/questworld`):**
   - Add `AllowInterior bool` (`yaml:"allow_interior,omitempty"`) to `rooms.ZoneGatheringConfig` and `forager.ZoneGatherConfig` (kept in lockstep by `TestZoneGatherConfigFieldParity` and `forager.ProjectZoneGatherConfig`).
   - Add 6 biomes to `forager.ForageDifficulty`: `plains: 125`, `dense_forest: 125`, `river: 135`, `sewer: 135`, `spiderweb: 145`, `ether: 140`.
   - Export `forager.ForageBiomeDifficulty(biome string, allowInterior bool) (float64, bool)` returning `140, true` for `"interior"` when `allowInterior == true`, else looking up `ForageDifficulty[biome]`. Wire into `ForageCore` and `actions.ForageableBiome(room)`.
   - Export `forager.ProjectCatalogSpecs` (preserving `DropOnly` so `BuildZoneGatherPool` is the single `DropOnly` gate), `forager.ProjectZoneGatherConfig` (single deep-copy config converter), and `forager.ReachableItemsForZone(cfg ZoneGatherConfig, catalog []GatherCandidateSpec) map[int]bool` (unions all four `(weather, atNight)` states: day/calm, night/calm, day/storm, night/storm).
   - Export `rooms.ZoneGatheringConfigs() map[string]rooms.ZoneGatheringConfig` (deep-copied snapshot excluding `Gathering == nil`).
   - Update `internal/questworld/sources.go` to collect gatherable sources from `rooms.ZoneGatheringConfigs()` + `forager.ReachableItemsForZone`, scoping legacy maps strictly to unconfigured (`Gathering == nil`) zones and their effective biomes.
2. **PR 2 transitional invariant:** Once all 48 `zone-config.yaml` files declare `gathering:`, zero shipped zones have `Gathering == nil`, so live foraging, `ForageableBiome`, and `questworld.Sources()` read exclusively from `zone-config.yaml` while the legacy Go maps remain compiled until PR 3 removes them cleanly.
3. **PR 3 (after PR 2 merges):**
   - Delete `ForageYields`, `NightForageYields`, `ZoneForageYields`, `StormForageYields`, `buildForagePool`, and `ForageAttempt.DropOnlyFilter` from `internal/forager/forage_core.go`.
   - In `ForageCore`: add `Unconfigured bool` to `ForageResult`; if `a.ZoneGather == nil || !a.ZoneGather.Config.Enabled`, return `ForageResult{Unconfigured: true}` (distinguishing miswired callers from RNG misses).
   - In `actions.Forage` and `actions.ForageableBiome`: remove legacy fallback branch; if `zc == nil || zc.Gathering == nil || !zc.Gathering.Enabled`, refuse foraging before burning cooldown.
   - Remove legacy fallback from `internal/questworld/sources.go` and migrate legacy unit tests in `internal/forager/*_test.go` and `internal/actions/forage_test.go` to `ZoneGatherInput` / `ZoneGatheringConfig` fixtures.

### 6.2 All 48 `zone-config.yaml` Gathering Assignments (Complete Matrix)

**Disabled (`enabled: false`, 17 zones):**
`ferries`, `greenford`, `hartcharn`, `instance_arena`, `instance_jail_cell`, `new_plymouth_common`, `new_plymouth_crafting`, `new_plymouth_docks`, `new_plymouth_merchant`, `new_plymouth_noble`, `new_plymouth_old_quarter`, `new_plymouth_outskirts`, `new_plymouth_temple`, `newcomer_antechamber`, `shadow_realm`, `test_arena`, `world_road`.

**Enabled Zones (31 zones — exact `max_tier`, `categories`, and regional `leans`):**

| Zone | Max Tier | Categories | Key Leans / Special Flags |
|---|---:|---|---|
| `amber_valley` | 1 | `raw_wood`, `raw_fiber`, `raw_herb`, `raw_produce`, `raw_meat` | `healers-root: 2.0`, `rough-timber: 2.0` |
| `ashwick` | 1 | `raw_fiber`, `raw_produce`, `raw_wood`, `raw_herb`, `spice` | `raw-flax: 2.5`, `gleaned-grain: 2.0` |
| `east_road_to_greenford` | 1 | `raw_fiber`, `raw_produce`, `raw_herb`, `raw_wood`, `raw_hide` | `raw-hide: 2.0`, `wild-grapes: 2.0` |
| `endless_trashheap` | 1 | `raw_ore`, `raw_stone`, `whetstone`, `fuel`, `raw_reagent`, `raw_gem` | `iron-ore: 2.5`, `coal-dust: 2.5`, `sulfur-pinch: 2.0` |
| `river_road` | 1 | `raw_meat`, `raw_produce`, `raw_stone`, `whetstone`, `raw_herb`, `raw_essence` | `watercress: 2.0`, `sandstone-whetstone: 2.0` |
| `south_road` | 1 | `raw_wood`, `raw_fiber`, `raw_herb`, `raw_hide`, `raw_meat` | `boarhide: 2.0`, `alder-sapwood: 2.0` |
| `thornwall_outskirts` | 1 | `raw_fiber`, `raw_produce`, `raw_herb`, `raw_wood`, `raw_ore`, `raw_gem` | `iron-ore: 2.0`, `copper-ore: 2.0`, `rough-quartz: 2.0` |
| `dustwalk_road` | 2 | `raw_herb`, `raw_reagent`, `raw_stone`, `whetstone`, `raw_hide`, `spice` | `dustwalk-herb: 3.0`, `gritstone-whetstone: 2.0` |
| `greywater_flats` | 2 | `raw_ore`, `raw_hide`, `raw_fiber`, `raw_herb`, `raw_meat` | `bog-iron-lump: 3.0`, `cattail-down: 2.5`, `skitter-shrimp-shell: 2.5` |
| `kilnreach_works` | 2 | `raw_ore`, `raw_stone`, `fuel`, `whetstone`, `raw_reagent`, `raw_gem` | `tin-copper-ore: 2.5`, `coal-dust: 3.0`, `raw-soapstone: 2.5` |
| `kingsbarrow_vale` | 2 | `raw_wood`, `raw_fiber`, `raw_herb`, `raw_produce`, `raw_gem`, `raw_essence` | `oak-bark: 2.5`, `rough-garnet: 2.5`, `wild-berries: 2.5` |
| `marches_spur_road` | 2 | `raw_fiber`, `raw_produce`, `raw_hide`, `raw_wood`, `spice`, `raw_meat` | `raw-hemp: 2.5`, `wolf-pelt: 2.5` |
| `north_road` | 2 | `raw_wood`, `raw_fiber`, `raw_produce`, `raw_herb`, `raw_hide` | `oak-bark: 2.0`, `wild-berries: 2.0` |
| `north_road_north` | 2 | `raw_wood`, `raw_hide`, `raw_ore`, `raw_herb`, `raw_meat`, `raw_gem` | `silver-ore: 2.5`, `rough-peridot: 2.0`, `wolf-pelt: 2.0` |
| `the_empty_reach` | 2 | `raw_stone`, `raw_ore`, `raw_reagent`, `raw_essence`, `raw_gem` | `shimmering-essence: 3.0`, `hive-fragment: 2.5` |
| `watchers_crossing` | 2 | `raw_meat`, `raw_produce`, `raw_stone`, `whetstone`, `raw_wood`, `spice` | `river-spice: 2.5`, `confluence-trout: 2.5` |
| `labyrinth_of_low_tunnels` | 3 | `raw_ore`, `raw_stone`, `raw_gem`, `raw_reagent`, `raw_essence`, `raw_herb` | `shadowcap-mushroom: 2.5`, `chrysalis-shard: 3.0`, `raw-gem: 2.5` |
| `pothole_coulee` | 3 | `raw_ore`, `raw_stone`, `whetstone`, `fuel`, `raw_gem`, `raw_herb` | `basalt-iron: 3.5`, `basalt-whetstone: 2.5`, `raw-obsidian: 2.0` |
| `stillwater` | 3 | `raw_ore`, `raw_meat`, `raw_produce`, `raw_herb`, `raw_fiber`, `spice` | `lake-iron: 3.5`, `freshwater-clam: 2.5`, `saffron-threads: 2.0` |
| `stillwater_marsh` | 3 | `raw_herb`, `raw_fiber`, `raw_wood`, `raw_hide`, `raw_reagent`, `raw_meat` | `drowned-hunter-hide: 3.0`, `marsh-willow-bark: 2.5`, `lake-mint: 2.5` |
| `the_confluence` | 3 | `raw_ore`, `raw_meat`, `raw_produce`, `spice`, `raw_gem`, `raw_essence` | `gold-ore: 2.5`, `river-spice: 2.5`, `rough-topaz: 2.0` |
| `the_fernway` | 3 | `raw_wood`, `raw_herb`, `raw_fiber`, `raw_produce`, `raw_hide`, `raw_meat` | `ironbark-shaving: 3.0`, `silk-cocoon: 2.5`, `wild-truffle: 2.5`, `venison-haunch: 2.5` |
| `thornwall_city` | 3 | `raw_ore`, `raw_stone`, `whetstone`, `fuel`, `raw_gem`, `raw_reagent` | `raw-obsidian: 2.5`, `raw-gem: 2.5`, `basalt-whetstone: 2.0` |
| `cascade_pass_road` | 4 | `raw_ore`, `raw_stone`, `whetstone`, `raw_wood`, `raw_gem`, `raw_hide`, `raw_meat`, `raw_produce` | `mithril-ore: 3.0`, `cobalt-steel-ore: 2.5`, `garnet-honing-stone: 2.5`, `drakehide: 2.5`, `frost-berry-cluster: 3.0`, `rough-sapphire: 2.5` |
| `new_plymouth_sewers` | 4 | `raw_reagent`, `raw_herb`, `raw_hide`, `raw_fiber`, `raw_essence`, `raw_gem` | `shadow-pelt: 3.0`, `shadowsilk-strand: 3.0`, `volcanic-brimstone: 2.0`, `volatile-chrysalis-essence: 2.5`, `night_leans: {ghost-orchid: 3.0}` |
| `the_fernway_south` | 4 | `raw_wood`, `raw_herb`, `raw_hide`, `raw_fiber`, `raw_produce`, `spice`, `raw_meat`, `raw_gem` | `old-growth-yew: 3.0`, `black-ebony-log: 2.5`, `veilbloom-petal: 2.5`, `dire-beast-prime-cut: 2.5`, `fire-pepper-pod: 2.5`, `rough-emerald: 2.5`, `night_leans: {moonweave-fiber: 3.0, moonpetal: 2.5}` |
| `crash_site_interior` | 5 | `raw_ore`, `raw_stone`, `whetstone`, `raw_wood`, `raw_hide`, `raw_fiber`, `raw_gem`, `raw_essence`, `spice` | `allow_interior: true`; old-tech leans `5.0`: `titanium-ore`, `raw-reactor-glass`, `raw-carbon-composite`, `ballistic-polymer-hide`, `aramid-filament`, `raw-coldlight-crystal`, `cryo-ration-concentrate`; `diamond-dust-hone: 3.0` |
| `instance_planar_oasis` | 5 | `raw_ore`, `raw_essence`, `raw_gem`, `raw_herb`, `raw_reagent`, `raw_wood`, `raw_produce`, `raw_stone`, `whetstone`, `spice` | `orichalcum-ore: 3.0`, `starwood-bough: 3.0`, `chrysalis-nectar-fruit: 3.0`, `first-bloom-nectar: 2.5`, `still-glass-rosette: 2.5`, `raw-jade: 2.5`, `rough-ruby: 2.5`; all 7 old-tech T5 tags set to `0` |
| `eastern_highlands` | 6 | `raw_ore`, `raw_stone`, `whetstone`, `raw_gem`, `raw_reagent`, `raw_essence`, `raw_meat`, `spice` | `t6_allowlist: [grey-relic]`; `storm_leans: {stormfront-residue: 4.0}`; `adamantium-ore: 4.0`, `rough-diamond: 3.5`, `diamond-dust-hone: 3.0`, `apex-beast-heart-cut: 3.0`; sparse surface crash-ridge debris: `titanium-ore: 0.5`, `raw-reactor-glass: 0.4`, `raw-coldlight-crystal: 0.4` (interior-only old-tech `raw-carbon-composite`, `ballistic-polymer-hide`, `aramid-filament`, `cryo-ration-concentrate` set to `0`) |
| `ironwind_steppe` | 6 | `raw_ore`, `raw_hide`, `raw_meat`, `raw_herb`, `raw_reagent`, `raw_gem`, `raw_produce`, `spice` | `t6_allowlist: [gale-sinew-steppe]`; `mockingbird-amber: 3.0`, `apex-beast-hide: 3.5`, `apex-beast-heart-cut: 3.5`, `fire-pepper-pod: 3.0`; all 7 old-tech T5 tags set to `0` |
| `the_foldweave` | 6 | `raw_ore`, `raw_wood`, `raw_hide`, `raw_fiber`, `raw_gem`, `raw_herb`, `raw_essence`, `raw_produce` | `t6_allowlist: [folded-space-silk]`; `chrysalis-alloy-ore: 4.0`, `scab-chitin-plate: 4.0`, `chrysalis-silk-strand: 4.0`, `chrysalis-heart-geode: 4.0`, `chrysalis-nectar-fruit: 3.5`, `ironwood-thorn-heart: 3.0`, `chorus-shard: 3.0`; all 7 old-tech T5 tags set to `0` |

### 6.3 World Guards (`internal/guards/material_catalog_guard_test.go`)
Upgrade `TestZoneGatheringWorldGuard` & preserve existing invariants:
1. **100% zone coverage:** All 48 `zone-config.yaml` files declare a non-nil `Gathering` block and pass `ZoneConfig.Validate()` + `ValidateZoneConfigsGathering()`.
2. **T1 starter reachability preserved (Guard 6):** `40079` (Iron Ore), `40080` (Raw Hide), `40081` (Raw Flax), and `40082` (Rough Timber) remain reachable in `max_tier <= 2` starter zones (not only endgame zones).
3. **100% gatherable reachability (T1–T6):** Every non-`drop_only` item with `MaterialTier >= 1` and at least one `IsGatherableCategory` (plus the 3 non-`drop_only` T6 items `40166`, `40206`, `40207`) is reachable in at least one enabled zone via `forager.ReachableItemsForZone`.
4. **Exclusivity preserved (Guards 5b & 7a):** No `drop_only: true` item and no T6 item outside a `max_tier == 6` zone's `t6_allowlist` appears in any zone's `ReachableItemsForZone` (across day, night, and storm).
5. **Old-tech T5 isolation:** None of the 7 old-tech T5 tags appears in `ReachableItemsForZone` of any enabled zone other than `Crash Site Interior` (all 7 at `5.0x`) and `Eastern Highlands` (sparse surface crash-ridge debris: `titanium-ore`, `raw-reactor-glass`, `raw-coldlight-crystal` only).
6. **Enabled-zone biome sanity:** Every enabled zone has at least one room whose biome passes `forager.ForageBiomeDifficulty(biome, zc.Gathering.AllowInterior)`.
7. **Legacy quest-forage parity:** `40069` (Basalt-Iron Ore) is reachable in `Pothole Coulee` and `40059` (Lake-iron Nodule) is reachable in `Stillwater`.

---

## 7. Agent Post-Brainstorm Decisions

- Split CE-M3 into **3 sequenced PRs** (PR 1 Engine Prep -> PR 2 48-Zone Content, Worldbuilding Guide & Guards -> PR 3 Legacy `ForageYields` Deletion) to honor `AGENTS.md`'s engine-vs-content PR separation rule cleanly.
- Deferred **mob drop-table & vendor-stock alignment** to the per-discipline slices (`CE-6c..CE-11`) where new recipes actually consume those materials (keeping CE-M3 sharply focused on the 48-zone gathering system; flagged explicitly to the owner for confirmation).
- Added `AllowInterior bool`, 6 missing biomes to `ForageDifficulty`, `forager.ForageBiomeDifficulty`, `forager.ReachableItemsForZone`, and `rooms.ZoneGatheringConfigs()` so `crash_site_interior`, `the_foldweave`, `questworld`, and `guards` share one pure, leak-free path.

---

## 8. Scope / Out of Scope

**In scope (`CE-M3`):**
- **PR 1:** `AllowInterior`, 6 biomes in `ForageDifficulty`, `forager.ForageBiomeDifficulty`, `forager.ProjectZoneGatherConfig`, `forager.ProjectCatalogSpecs`, `forager.ReachableItemsForZone`, `rooms.ZoneGatheringConfigs()`, `internal/questworld/sources.go` migration, `docs/roadmaps/CURRENT_BACKLOG.md`, `context.md` updates.
- **PR 2:** `gathering:` blocks across all 48 `zone-config.yaml` files, `docs/worldbuilding/GATHERING_AND_TRADE_GUIDE.md` + cross-links, upgraded world guards, `docs/PATCH_NOTES.md`, `docs/README.md`, detached-worktree boot check, and SOP #6 live playtest.
- **PR 3:** Deletion of `ForageYields`/`NightForageYields`/`ZoneForageYields`/`StormForageYields`, `ForageResult.Unconfigured`, removal of legacy fallbacks from `actions`/`questworld`, unit test migration, and closing `#1151`.

**Out of scope (explicitly deferred):**
- Mob loot-table & vendor-stock alignment for new CE-M2 materials (handled in `CE-6c..CE-11` as each discipline's recipes start consuming them).
- Admin dashboard Zone Gathering table (`CE-13`, `#1153`).
- `craft ... with <mat>` targeting & NPC shop `MaterialCategory` support (`CE-6b`, `#1152`).

---

## 9. Testing & Guards

- `gofmt -l internal/ modules/` (empty), `go build ./...`, `tools/lint.sh` (`0 issues`), `tools/context_md_audit.py` (`0` phantom symbols).
- `go test ./internal/rooms/... ./internal/forager/... ./internal/actions/... ./internal/questworld/... ./internal/guards/...` (and full `-race` suite on GitHub CI).
- Detached-worktree real server boot check (`ready=True readies=1 panics=0`).
- Mandatory SOP #6 live `source-command-playtest` verifying:
  - Disabled city zone refuses `forage` without burning cooldown.
  - Pothole Coulee (T3) forages T1–T3 ores/stones/whetstones (never T4+).
  - Crash Site Interior (T5 `allow_interior: true`) forages successfully inside interior rooms.
  - The Foldweave (T6 `spiderweb`) forages successfully.

---

## 10. Definition of Done

- All 48 `zone-config.yaml` files explicitly configure `gathering:`; legacy `ForageYields` / `NightForageYields` / `ZoneForageYields` / `StormForageYields` Go maps are deleted.
- Every non-`drop_only` gatherable T1–T6 material is reachable in at least one enabled zone; T1 starter mats remain reachable in `max_tier <= 2` zones; old-tech T5 mats are isolated to Crash Site Interior (all 7) and sparse surface debris on the Eastern Highlands crash ridge (`titanium-ore`, `raw-reactor-glass`, `raw-coldlight-crystal`); every enabled zone has forageable rooms; autonomous NPC foragers route cleanly through `actions.Forage`.
- Boot check (`0` panics), SOP #6 live playtest (`0` defects), CAR, and all GitHub CI checks pass across all three PRs.
