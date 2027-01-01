# CE-M2: All-Disciplines T1–T5 Material Lineup & Boss `drop_only` Tagging — Design Spec

**Issue:** `#1150` (Parent Epic `#1126`)
**Roadmap:** `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`
**Status:** Approved (2027-01-01)
**Date:** 2027-01-01

---

## 1. Intent

Populate a cohesive, world-wide **T1–T5 crafting material catalog across all 6 disciplines** (`blacksmithing`, `tailoring`, `jewelcrafting`, `alchemy`, `cooking`, `enchanting`) so every material family has clean progression from T1 Common (`5g`) through T5 Very Rare (`500g`), blending real-world materials, classic fantasy metals/woods/gems, and Gaius Chrysalis / old-tech sci-fi flavor. Core gear families (metals, woods/laminates, hides/leathers, fibers/cloths, gems) offer 2–3 distinct build-identity options per tier, while single-track catalyst/utility families (whetstones, carving stones, parchments, cooking slots) offer 1–2 curated options per tier.

At the same time, tag boss-exclusive T6 capstone cores (`drop_only: true`) and environmental-gated materials (`gather_condition: night | storm`) using the `CE-M1` (`#1149`) primitives, wire `refines_to` chains across all T1–T5 raw -> refined pairs, and verify the live `refine` flow on newly wired existing raw materials — ready for `CE-M3` (`#1151`) to distribute across all 48 world zones.

---

## 2. Verified Facts

- `_datafiles/world/dogmud/items/materials-40000/` currently holds 251 items (`40001–40537`), with a contiguous unused gap of **266 IDs (`40234–40499`)** verified via `python tools/id_inventory.py --type items`.
- `internal/items/material_catalog.go` & `_datafiles/config.yaml`:
  - `ValidMaterialCategory` defines 47 canonical categories (12 raw, 17 refined, 18 multi-stage components).
  - `IsGatherableCategory` permits the 12 raw categories + `whetstone` + `fuel`.
  - `IsSharedGatherCategory` classifies `raw_ore`, `raw_wood`, `raw_hide`, `raw_gem`, `raw_essence` as multi-discipline shared (shipped `_datafiles/config.yaml` `GatherSharedMaterialWeight: 2.0`), and all other gatherable categories as single-discipline specific (`GatherSpecificMaterialWeight: 1.0`).
  - `ValidStatBiasKey` defines 17 canonical stat/skill/damage/mitigation keys (weight in `(0, 3.0]`).
  - `ValidGatherCondition` accepts `""`, `"night"`, `"storm"`.
- `internal/guards/material_catalog_guard_test.go`:
  - Enforces `ValidateMaterialCatalog`, tier gold-value bands (`T1: 4–7g`, `T2: 7–13g`, `T3: 20–30g`, `T4: 75–125g`, `T5: 400–600g`, `T6: 4000–6000g`), non-empty `MaterialCategories`, non-empty `StatBiases` on non-utilitarian materials, monotonic `Poor < Standard < Fine` `EffectiveValue()`, T6 exclusivity, non-empty `ComponentTag` on all non-`drop_only` gatherable items, and `refines_to` target validity.
- Existing T4 `raw_herb` already includes unconditional `40047 Veilbloom Petal (100g)`.
- All 9 existing capstone recipes (`assemble-*`) map to 13 existing T6 materials (`40166`, `40174`, `40175`, `40190`–`40197`, `40206`, `40207`), all dropping from endgame bosses (`9561-warden_prime`, `9562-the_core_guardian`, `9552-the_sentinel`, `229-windscour_wyrm`, `9570-the_old_white`, `9583-the_foldweaver`).
- Filenames in `materials-40000/` MUST strictly match `{itemid}-{ConvertForFilename(name)}.yaml` (boot panics on mismatch), and item names must never embed quality-grade prefixes (`Poor` / `Fine` / `Standard`) because `WithMaterialQuality` prepends them dynamically.

---

## 3. Prior Art & Unification Plan

- **Preserve every existing material ID & `component_tag`:** Zero existing item IDs or tags are deleted or renamed; existing recipes, quests, dialogues, and mob drops remain 100% intact.
- **Reuse existing `refines_to` & `MaterialQuality` pipeline (CE-3):** Every T1–T5 raw material in `raw_ore`, `raw_stone`, `raw_wood`, `raw_hide`, `raw_fiber`, `raw_gem` declares `refines_to: <target_id>` directly in YAML — zero Go code changes required for `refine <material>` to work on every new and newly wired raw material.
- **Reuse CE-M1 flags (`drop_only`, `gather_condition`):** Tag boss-exclusive T6 cores with `drop_only: true` and night/storm-exclusive materials with `gather_condition: night` / `gather_condition: storm`.
- **Single contiguous ID block:** Allocate all new CE-M2 materials sequentially inside `40234–40499` (`materials-40000/`), verified collision-free via `tools/id_inventory.py`.

---

## 4. User Rulings

1. **All-disciplines lineup up front (2027-01-01):** Author the cohesive T1–T5 lineup across all 6 disciplines before `CE-M3` zone distribution and `CE-6..CE-11` discipline reworks.
2. **World flavor blend (2027-01-01):** Blend real-world materials (Copper, Bronze, Iron, Steel, Silver, Gold, Titanium, Oak, Yew, Linen, Silk, Quartz, Ruby, Sapphire, Diamond), classic fantasy (Mithril, Adamantium, Orichalcum, Shadowsilk, Starwood, Drakehide), and Gaius Chrysalis / old-tech sci-fi flavor (Chrysalis-Alloy, Chrysalis-Carapace, Chrysalis-Silk, Reactor-Glass, Aramid Weave, Ballistic-Weave, Carbon-Composite, Coldlight Crystal, Cryo-Ration Concentrate).
3. **T6 capstones & `drop_only` control (2027-01-01):** Keep the 13 existing T6 materials aligned with the 9 existing capstone recipes; mark 10 boss-exclusive cores (including Blackrazor's `40195 Void-Quenched Obsidian Core` and `40197 Whisper of the Old White`) `drop_only: true`, while leaving 3 regional endgame T6 materials (`40166 Pale-Grey Casting`, `40206 Gale-Sinew of the Steppe`, `40207 Folded-Space Silk`) eligible for `t6_allowlist` in `CE-M3`.
4. **Shared vs. discipline-specific balance (2027-01-01):** Mix shared multi-discipline categories (metals, woods, hides, gems, essences — higher base gather weight) with discipline-specific categories (whetstones, stones, fibers, herbs, reagents, cooking ingredients, parchments — lower base gather weight).

---

## 5. What the User Gets

- **Complete T1–T5 progression across all 6 crafting disciplines:** Core gear families offer 2–3 distinct build-identity options per tier (e.g., T5 Titanium for old-tech defense/dexterity, Adamantium for physical damage/strength, Chrysalis-Alloy for hybrid/willpower; T5 Chrysalis-Carapace vs Ballistic-Weave vs Apex-Beast Hide); catalyst/utility families (whetstones, carving stones, parchments, cooking slots) cover every tier T1–T5 cleanly.
- **Live `refine` chains across all T1–T5 raw tiers:** Players can immediately `refine` newly wired existing raw materials (`Basalt-Iron Ore`, `Lake-iron Nodule`, `Oak Bark`, `Marsh Willow Bark`, `Ironbark Shaving`, `Skitter-shrimp Shell`, `Drowned-hunter Hide`, `Thick Predator-Pelt`, `Pack-Hide Pelt`, `Cattail Down`, `Raw Gem`, `Ironwood Thorn-Heart`, `Scab-Chitin Plate`) plus all new T1–T5 raw materials for a second shot at `Fine` quality.
- **Protected boss-core exclusivity:** All 10 boss-exclusive T6 cores carry `drop_only: true` and can never leak into any gathering pool.
- **Clean environmental gating:** Night-only (`Moonpetal`, `Moonweave Fiber`, `Ghost-Orchid`) and storm-only (`Stormfront Residue`) materials carry `gather_condition` directly on the item.

---

## 6. Design Outline

### 6.1 Tier Coverage Matrix (T1–T5 New Items + Existing Wiring)

Every new item uses `type: object`, `subtype: mundane`, `is_component: true`, `material_tier` `1..5`, `value` strictly within its tier's canonical band (`T1: 4–6g`, `T2: 8–12g`, `T3: 22–28g`, `T4: 90–115g`, `T5: 450–550g`), a globally unique kebab-case `component_tag`, canonical `material_categories`, and 1–2 canonical `stat_biases` (weights `1.2–1.8`). No item name embeds a quality-grade prefix (`Poor` / `Standard` / `Fine`).

1. **Metals (`raw_ore` -> `refined_metal`, Shared — Blacksmithing & Jewelcrafting):**
   - **T1:** Existing `40079 Iron Ore -> 40001 Iron Ingot` (balanced); NEW `Copper Ore -> Copper Ingot` (`+dexterity`), `Bog-Iron Lump -> Bog-Iron Bar` (`+vitality`, `+physical_mitigation`).
   - **T2:** Existing `40018 Steel Ingot` (`+weapon-combat`), `40021 Copper Wire`; NEW `Tin-Copper Ore -> Bronze Ingot` (`+strength`), `Silver Ore -> Silver Ingot` (`refined_metal` + `inlay`, `+magical_mitigation`).
   - **T3:** Wire existing `40069 Basalt-Iron Ore` -> NEW `Basalt-Iron Ingot` (`+damage_mult_phys`), existing `40059 Lake-iron Nodule` -> NEW `Lake-Iron Ingot` (`+dexterity`, `+weapon-combat`); NEW `Gold Ore -> Gold Ingot` (`refined_metal` + `inlay`, `+charisma`, `+conviction_mitigation`).
   - **T4:** Existing `40023 Gold Wire`; NEW `Mithril Ore -> Mithril Ingot` (`+dexterity`, `+magical_mitigation`), `Cobalt-Steel Ore -> Cobalt-Steel Ingot` (`+physical_mitigation`, `+strength`), `Orichalcum Ore -> Orichalcum Ingot` (`+willpower`, `+conviction_mitigation`).
   - **T5:** Existing `40171 Hull Filament` (old-tech); NEW `Titanium Ore -> Titanium Ingot` (old-tech, `+physical_mitigation`, `+dexterity`), `Adamantium Ore -> Adamantium Ingot` (deep-earth, `+damage_mult_phys`, `+strength`), `Chrysalis-Alloy Ore -> Chrysalis-Alloy Ingot` (Chrysalis, `+damage_mult_both`, `+willpower`).

2. **Stones & Whetstones (`raw_stone` -> `carving_stone` & `whetstone`, Specific — Blacksmithing & Jewelcrafting):**
   - **T1:** NEW `Rough Slate -> Carved Slate` (`+vitality`), `Sandstone Whetstone` (`whetstone`, `+weapon-combat`).
   - **T2:** Existing `40024 Polished Stone`; NEW `Raw Soapstone -> 40024 Polished Stone`, `Gritstone Whetstone` (`whetstone`, `+damage_mult_phys`).
   - **T3:** NEW `Raw Obsidian -> Carved Obsidian` (`+damage_mult_phys`), `Basalt Whetstone` (`whetstone`, `+damage_mult_phys`).
   - **T4:** NEW `Raw Jade -> Carved Jade` (`+magical_mitigation`, `+willpower`), `Garnet Honing Stone` (`whetstone`, `+weapon-combat`, `+damage_mult_phys`).
   - **T5:** NEW `Raw Reactor-Glass -> Cut Reactor-Glass` (old-tech, `+magical_mitigation`, `+perception`), `Diamond-Dust Hone` (`whetstone`, `+damage_mult_both`, `+weapon-combat`).

3. **Woods & Laminates (`raw_wood` -> `refined_wood` & `laminate`, Shared — Blacksmithing & Enchanting):**
   - Every refined wood/laminate output across T1–T5 carries `refined_wood` (and T2–T5 laminates carry BOTH `refined_wood` and `laminate`, eliminating any dead tiers in either category):
   - **T1:** Existing `40082 Rough Timber -> 40003 Wooden Plank`; NEW `Alder Sapwood -> Alder Plank` (`refined_wood`, `+dexterity`).
   - **T2:** Wire existing `40062 Oak Bark` -> NEW `Seasoned Oak Plank` (`refined_wood`, `+vitality`); wire existing `40056 Marsh Willow Bark` -> NEW `Willow Laminate` (`refined_wood` + `laminate`, `+dexterity`).
   - **T3:** Wire existing `40049 Ironbark Shaving` -> NEW `Ironbark Laminate` (`refined_wood` + `laminate`, `+physical_mitigation`); NEW `Red-Cedar Heartwood -> Cedar Laminate` (`refined_wood` + `laminate`, `+perception`).
   - **T4:** NEW `Old-Growth Yew -> Yew Laminate` (`refined_wood` + `laminate`, `+dexterity`, `+weapon-combat`), `Black Ebony Log -> Ebony Laminate` (`refined_wood` + `laminate`, `+willpower`, `+magical_mitigation`).
   - **T5:** Wire existing `40200 Ironwood Thorn-Heart` -> NEW `Ironwood Laminate` (`refined_wood` + `laminate`, `+physical_mitigation`, `+strength`); NEW `Starwood Bough -> Starwood Laminate` (`refined_wood` + `laminate`, `+magical_mitigation`, `+willpower`), `Raw Carbon-Composite -> Carbon-Composite Strut` (`raw_wood` -> `refined_wood` + `laminate`, old-tech, `+dexterity`, `+damage_mult_phys`).

4. **Hides & Natural Armor (`raw_hide` -> `leather`, Shared — Tailoring & Blacksmithing):**
   - **T1:** Existing `40080 Raw Hide -> 40002 Leather Strip`; NEW `Boarhide -> Boar Leather` (`+vitality`).
   - **T2:** Wire existing `40051 Skitter-shrimp Shell` -> NEW `Chitin-Lined Leather` (`+physical_mitigation`); NEW `Wolf Pelt -> Supple Wolf Leather` (`+dexterity`).
   - **T3:** Wire existing `40052 Drowned-hunter Hide` -> NEW `Hunter Leather` (`+perception`), existing `40163 Thick Predator-Pelt` -> NEW `Predator Leather` (`+strength`), existing `40070 Pack-Hide Pelt` -> `Predator Leather`; NEW `Dire-Scale Hide -> Dire-Scale Leather` (`+physical_mitigation`).
   - **T4:** NEW `Drakehide -> Drake-Scale Leather` (`+magical_mitigation`, `+strength`), `Shadow-Pelt -> Shadow-Tanned Leather` (`+skullduggery`, `+dexterity`).
   - **T5:** Wire existing `40205 Scab-Chitin Plate` -> NEW `Chrysalis-Carapace Leather` (mutated-beast, `+physical_mitigation`, `+magical_mitigation`, `+vitality`); NEW `Ballistic-Polymer Hide -> Ballistic-Weave Leather` (old-tech, `+physical_mitigation`, `+dexterity`), `Apex-Beast Hide -> Apex-Sinew Leather` (`+damage_mult_phys`, `+strength`).

5. **Fibers & Cloths (`raw_fiber` -> `woven_cloth`, Specific — Tailoring):**
   - **T1:** Existing `40081 Raw Flax -> 40007 Cloth Strip`; NEW `Raw Wool -> Woven Wool` (`+vitality`).
   - **T2:** Wire existing `40055 Cattail Down` -> existing `40132 Bolt of River-Cloth`; NEW `Raw Hemp -> Hemp Canvas` (`+physical_mitigation`).
   - **T3:** NEW `Silk Cocoon -> Silk Bolt` (`+dexterity`, `+charisma`), `Plush Fiber -> Velvet Bolt` (`+willpower`).
   - **T4:** NEW `Shadowsilk Strand -> Shadowsilk Cloth` (`+skullduggery`, `+dexterity`), `Moonweave Fiber -> Moonweave Cloth` (`gather_condition: night` on raw fiber, `+spellcasting`, `+magical_mitigation`).
   - **T5:** NEW `Aramid Filament -> Aramid Weave` (old-tech, `+physical_mitigation`, `+dexterity`), `Chrysalis-Silk Strand -> Chrysalis-Silk Cloth` (Chrysalis, `+spellcasting`, `+conviction_mitigation`).

6. **Gems & Focus Crystals (`raw_gem` -> `cut_gem`, Shared — Jewelcrafting, Enchanting, Blacksmithing):**
   - **T1:** NEW `Rough Quartz -> Cut Quartz` (`+perception`), `Rough Agate -> Cut Agate` (`+vitality`).
   - **T2:** NEW `Rough Garnet -> Cut Garnet` (`+strength`), `Rough Peridot -> Cut Peridot` (`+dexterity`).
   - **T3:** Wire existing `40025 Raw Gem` -> NEW `Cut Amethyst` (`+willpower`); NEW `Rough Topaz -> Cut Topaz` (`+perception`).
   - **T4:** Existing `40053 Stillwater Black Pearl`; NEW `Rough Ruby -> Cut Ruby` (`+damage_mult_phys`, `+strength`), `Rough Sapphire -> Cut Sapphire` (`+spellcasting`, `+magical_mitigation`), `Rough Emerald -> Cut Emerald` (`+dexterity`, `+vitality`).
   - **T5:** Existing `40170 Oracle Shard`; NEW `Rough Diamond -> Cut Diamond` (`+physical_mitigation`, `+strength`), `Raw Coldlight Crystal -> Cut Coldlight Crystal` (old-tech, `+spellcasting`, `+perception`), `Chrysalis-Heart Geode -> Cut Chrysalis-Heart Gem` (Chrysalis, `+damage_mult_both`, `+willpower`).

7. **Herbs, Reagents, Essences & Parchments (`raw_herb` / `raw_reagent` / `raw_essence` / `parchment`, Alchemy & Enchanting):**
   - Tag existing `40046 Moonpetal` (`gather_condition: night`) and `40204 Stormfront Residue` (`gather_condition: storm`).
   - Existing T4 `raw_herb` already includes unconditional `40047 Veilbloom Petal (100g)`; adding night-gated `Ghost-Orchid` provides a second night-exclusive T4 herb option.
   - Fill T1/T2/T4 raw gaps: NEW T1 `Sulfur Pinch` (`raw_reagent`, `+damage_mult_phys`), T1 `Faint Chrysalis Wisp` (`raw_essence`, `+willpower`), T2 `Shimmering Essence` (`raw_essence`, `+spellcasting`), T4 `Volatile Chrysalis Essence` (`raw_essence`, `+spellcasting`, `+damage_mult_both`), T4 `Ghost-Orchid` (`raw_herb`, `gather_condition: night`, `+magical_mitigation`), T4 `Volcanic Brimstone` (`raw_reagent`, `+damage_mult_phys`).
   - Fill Enchanting `parchment` T3–T5 gaps (existing T1 `40133` & T2 `40137`): NEW T3 `Vellum Sheet (25g)` (`parchment`, `+willpower`), T4 `Runed Parchment (100g)` (`parchment`, `+spellcasting`), T5 `Chrysalis-Vellum (500g)` (`parchment`, `+spellcasting`, `+conviction_mitigation`).
   - Utilitarian `fuel` stays T1 (`40020 Coal Dust`, `40139 Beeswax Votive Candle`) — fuel is a crafting catalyst rather than a stat-tiered progression track.

8. **Cooking (`raw_meat` / `raw_produce` / `spice`, Specific — Cooking):**
   - Fill T2–T5 gaps:
     - **T2:** NEW `Wild Berries` (`raw_produce`, `+dexterity`).
     - **T3:** NEW `Venison Haunch` (`raw_meat`, `+strength`), `Wild Truffle` (`raw_produce`, `+perception`), `Saffron Threads` (`spice`, `+charisma`).
     - **T4:** NEW `Dire-Beast Prime Cut` (`raw_meat`, `+vitality`, `+strength`), `Frost-Berry Cluster` (`raw_produce`, `+magical_mitigation`), `Fire-Pepper Pod` (`spice`, `+damage_mult_phys`).
     - **T5:** NEW `Apex-Beast Heart-Cut` (`raw_meat`, `+strength`, `+vitality`), `Chrysalis-Nectar Fruit` (`raw_produce`, Chrysalis, `+willpower`), `Cryo-Ration Concentrate` (`spice`, old-tech, `+dexterity`, `+vitality`).

### 6.2 Existing T6 Boss-Core `drop_only: true` Tagging
- Set `drop_only: true` on the 10 boss-exclusive T6 items: `40174` (Warden-Prime Casing), `40175` (Core Guardian Heart), `40190` (Chrysalis Filter-Membrane), `40191` (Resonant Vox-Core), `40192` (Hollowed Voice-Box), `40193` (Unmaking Distillate), `40194` (Seed-Crystal of the Breach), `40195` (Void-Quenched Obsidian Core), `40196` (Warden Chassis-Loom), `40197` (Whisper of the Old White).
- Leave `40166` (Pale-Grey Casting), `40206` (Gale-Sinew of the Steppe), and `40207` (Folded-Space Silk) as `drop_only: false` for `CE-M3` endgame zone `t6_allowlist`s.

### 6.3 World Guard Expansion (`internal/guards/material_catalog_guard_test.go`)
Add `TestMaterialCatalog_CEM2LineupCompleteness` asserting:
- **Gatherable T1–T5 coverage:** Every tiered gatherable category (`raw_ore`, `raw_stone`, `whetstone`, `raw_wood`, `raw_hide`, `raw_fiber`, `raw_gem`, `raw_herb`, `raw_reagent`, `raw_essence`, `raw_meat`, `raw_produce`, `spice` — i.e., every `IsGatherableCategory` except utilitarian `fuel`) has at least one unconditional (`gather_condition == ""`), non-`drop_only` item at EVERY tier `T1..T5`.
- **Refined T1–T5 coverage:** Every refined gear/enchanting family (`refined_metal`, `carving_stone`, `refined_wood`, `leather`, `woven_cloth`, `cut_gem`, `parchment`) has at least one item at EVERY tier `T1..T5` (and `laminate` covers `T2..T5`).
- **T1–T5 `refines_to` chain completeness:** Every T1–T5 raw material in `raw_ore`, `raw_stone`, `raw_wood`, `raw_hide`, `raw_fiber`, `raw_gem` declares a valid `refines_to` target in the matching refined category and matching tier (`T6` raw items like `40207 Folded-Space Silk` are excluded from requiring `refines_to`).
- **Unique `component_tag` across new materials:** No duplicate `component_tag` among any non-`drop_only` gatherable items (preserving legacy multi-item tags `bottle` and `grey-relic` which are non-gatherable / refined).
- **No quality-grade prefixes in names:** No material `Name` begins with `"Poor "`, `"Standard "`, or `"Fine "`.
- **Boss-core `drop_only` pin:** All 10 boss-exclusive T6 item IDs (`40174`, `40175`, `40190`–`40197`) carry `drop_only: true`, and the 3 regional T6 IDs (`40166`, `40206`, `40207`) carry `drop_only: false`.

---

## 7. Agent Post-Brainstorm Decisions

- Placed old-tech T5 materials (`Titanium Ore`, `Raw Reactor-Glass`, `Raw Carbon-Composite`, `Ballistic-Polymer Hide`, `Aramid Filament`, `Raw Coldlight Crystal`, `Cryo-Ration Concentrate`) inside canonical categories so generic recipes accept them seamlessly; `CE-M3` will gate them strictly to old-tech/Crash Site zones via `leans: 0` in non-tech natural zones and high positive `leans` in old-tech zones.
- Assigned `refined_wood` to all T1–T5 refined wood/laminate outputs (with T2–T5 laminates carrying both `refined_wood` and `laminate`) so neither category has dead tiers.
- Added T1 `raw_reagent` (`Sulfur Pinch`) and T3–T5 `parchment` (`Vellum Sheet`, `Runed Parchment`, `Chrysalis-Vellum`) to close the Enchanting and Alchemy tier gaps.
- Renamed `"Fine Silk Bolt"` to `"Silk Bolt"` so `WithMaterialQuality` never produces `"Fine Fine Silk Bolt"`.

---

## 8. Scope / Out of Scope

**In scope (`CE-M2`):**
- ~125 new T1–T5 material YAMLs in `_datafiles/world/dogmud/items/materials-40000/` (allocated sequentially inside `40234–40499`).
- Surgical metadata updates on ~25 existing material YAMLs (`refines_to`, `gather_condition`, `drop_only: true` on 10 T6 boss cores).
- `TestMaterialCatalog_CEM2LineupCompleteness` world guard in `internal/guards/material_catalog_guard_test.go`.
- Player-facing `docs/PATCH_NOTES.md` entry (SOP #3), `docs/README.md`, `docs/roadmaps/CURRENT_BACKLOG.md`, detached-worktree boot check, and SOP #6 live `source-command-playtest` verifying `refine` on newly wired existing raw materials.

**Out of scope:**
- Populating `gathering:` across the 48 `zone-config.yaml` files and retiring legacy `ForageYields` (`CE-M3`, `#1151`).
- Updating mob loot tables or vendor shops (`CE-M3`, `#1151`).
- Reworking crafting recipes (`CE-6b`–`CE-11`).

---

## 9. Testing & Guards

- `python tools/id_inventory.py --type items` — zero ID collisions across all ~376 `materials-40000/` items.
- `go test -count=1 ./internal/guards -run 'TestMaterialCatalog|TestZoneGathering'` — validates all ~376 `materials-40000/` items against `ValidateMaterialCatalog`, tier value bands, `Poor < Standard < Fine`, T1–T5 gatherable & refined completeness, `refines_to` chains, unique gatherable `component_tag`, no quality-prefix names, and T6 `drop_only` pins.
- `go test ./internal/items/...` — `TestShippedWorldItemsPassValidateMaterialCatalog` passes.
- Detached-worktree real server boot check (`boot-check.exe`) — confirms every new YAML filename matches `ConvertForFilename(name)` with `ready=True`, `readies=1`, `panics=0`.
- Mandatory SOP #6 `source-command-playtest` — verifies live `refine` on newly wired existing raw materials (e.g., `Basalt-Iron Ore -> Basalt-Iron Ingot`, `Oak Bark -> Seasoned Oak Plank`) and inspects output naming/descriptions.

---

## 10. Definition of Done

- All 6 crafting disciplines have full T1–T5 material progression with distinct stat-bias identities and working `refines_to` chains.
- All 10 boss-exclusive T6 capstone cores are tagged `drop_only: true`; 3 regional T6 materials remain gatherable for `CE-M3` `t6_allowlist`s.
- Every new YAML passes `ValidateMaterialCatalog`, `TestZoneGatheringWorldGuard`, `TestMaterialCatalog_CEM2LineupCompleteness`, real server boot (`0` panics), and live SOP #6 `refine` playtest (`0` defects).
