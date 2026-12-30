# Spec: CE-3 — Material Tiers, Categories, Gathering Quality Grades & Refining

- **Issue / Epic:** `#1129` (Parent: `#1126`)
- **Status:** `Approved` (Revised after Council of Skeptics BAR `rev_27b3ff9bdba678b2e282813c886be732` + owner approval notes)
- **Roadmap:** `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`
- **Depends on:** CE-1 (`#1127`, PR `#1140`), CE-2 (`#1128`, PR `#1141`)

## 1. Intent

Standardize DOGMud's entire crafting-material economy onto the 6-tier valuation
ladder (`Common 5g` through `Unique 5000g`), add discrete material/component
categories and `stat_biases:` for CE-6..CE-11's generic multi-stage recipes,
wire `poor`/`standard`/`fine` quality rolling into gathering (`forage` and
corpse `salvage`), introduce `refine <material>` on the existing `search` skill
at any generic crafting station (or anywhere with Walking Chrysalis), align
forage/drop tables, and migrate legacy player-held and bank-stored materials
cleanly onto the new catalog.

## 2. Verified Facts

- `_datafiles/world/dogmud/items/materials-40000/` — Contains `139` crafting
  materials today across tiers 1–5 (`0` at tier 6 `MaterialTierUnique`), with
  inconsistent values (`iron-ingot` 2g, `steel-ingot` 8g, `wild-hare-meat` 50g,
  Crash Site capstone mats `40190–40197` at T5 / `625–1250g`).
- `internal/items/crafted_meta.go:10-36` & `internal/items/stack_identity.go` —
  `Item.MaterialQuality` (`QualityStandard=0`, `QualityPoor=1`, `QualityFine=2`)
  already persists to YAML, splits stacks cleanly, and scales `EffectiveValue()`
  via `MaterialQualityPoorMult` (`0.85`) and `MaterialQualityFineMult` (`1.15`).
  Note enum order: `QualityStandard (0) < QualityPoor (1) < QualityFine (2)`,
  so cheapest-first sorting must use a semantic rank (`Poor < Standard < Fine`),
  never raw integer value. `Item.DisplayName()` (`internal/items/items.go:511-570`)
  does not render `Poor`/`Fine` labels yet.
- `internal/skills/skills.go:25-44` — `16` canonical skills; `search` drives
  `forage` and `salvage` drives corpse/item disassembly.
- `internal/forager/forage_core.go:14-145` & `internal/actions/forage.go:43-163` —
  Biome/night/zone/storm forage pools live in `forage_core.go`. `ForageCore`
  runs `contest.AgainstDifficulty(a.SearchScore, difficulty)` (so a successful
  contest has `Margin >= 0`) and currently discards the contest margin,
  stamping plain `items.New(itemId)` at `actions/forage.go:140`.
- `internal/crafting/corpse_salvage.go:20-41` & `internal/actions/salvage.go:128-295,445-462` —
  `salvageCorpse` recovers materials via `RollSalvageReturnsFromSpec` and
  materializes them in `storeRecovered`.
- `internal/actions/craft.go:108-131` & `internal/actions/craft_station_test.go` —
  `actions.StationSatisfied(char, recipeStation, roomStation)` is the single
  guarded station check in the codebase and already honors
  `mutations.HasPortableWorkshop(char.Mutations)` (Walking Chrysalis).
- `internal/items/itemspec.go:340` — Legacy `ComponentTag` has namespace
  collisions (`stone` on weighted stones `10–12` for `throw-stone`; `cloth` on
  `40145`), so multi-tag categories must live in a separate field.
- `internal/guards/item_behaviour_guard_test.go:79-83` — Classifies every
  exported `ItemSpec` field (`itemSpecDataFields`).
- `internal/crafting/crafting.go:112-127` — `RecipeSpec.Validate()` enforces
  max quantity 1 for any `MaterialTier == 6` (`MaterialTierUnique`) ingredient.

## 3. Prior Art & Unification Plan

- **Generic Crafting Stations (`internal/actions/craft.go:StationSatisfied`):**
  Change `roomStation == recipeStation` to `roomStation != ""` in this single
  guarded helper. Every room with any `station:` (`forge`, `loom`,
  `alchemy_bench`, `jeweler_bench`, `cooking_fire`, `enchanting_circle`) now
  acts as a generic crafting AND refining station, and Walking Chrysalis
  (`portable-workshop`) automatically satisfies both crafting and refining
  anywhere.
- **Single Quality-Grade Roller (`internal/crafting/quality.go`):**
  Lives in `internal/crafting` (which already imports `items`, `configs`, and
  `contest` — keeping `internal/items` strictly a leaf package!). Reuses the
  same `NormalizeContestMargin` (`Margin / (StdDev * sqrt(2))`) already used
  in `internal/crafting/outcome.go` and `internal/combat/margin_crit.go`, and
  is shared by `forage`, corpse `salvage`, and `refine`.
- **Single `search` Skill for Gathering & Refining:**
  Reuse `skills.Search` (no 17th skill) for both `forage` and `refine`,
  feeding `AwardResolved` progression through the existing unified progression
  seam.
- **Separate `MaterialCategories` & `RefinesTo` on `ItemSpec`:**
  Keep legacy `ComponentTag` untouched (zero regressions to 127 legacy recipes
  or `throw-stone`). Add `MaterialCategories []string` and `RefinesTo int`
  directly on `ItemSpec` (registered in `itemSpecDataFields`) and
  `RecipeIngredient.MaterialCategory` alongside `ItemTag`.

## 4. User Rulings

- **Q1 (Gathering & Refining Skill):** Keep gathering and refining rolled up
  under the existing `search` skill (Option B; no 17th skill).
  → **Ruling:** Yes (Option B).
- **Q2 (`refine` Command, Generic Stations & Walking Chrysalis):**
  - `refine <material>` works at **any crafting station**, and **all crafting
    stations become generic** as a QOL improvement.
  - Walking Chrysalis (`portable-workshop` mutation) satisfies both generic
    crafting stations and `refine` anywhere through the unified station helper.
  - Show `Poor` / `Fine` quality labels in `Item.DisplayName()`.
  → **Ruling:** Yes.
- **Q3 (Material & Component Categories):** Keep legacy `component_tag`
  untouched and add a separate `material_categories: []string` covering BOTH
  raw/refined materials AND multi-stage component types across all 6
  disciplines.
  → **Ruling:** Yes.
- **Q4 (Re-tiering, Repricing & Legacy Player Migration):** Re-tier and reprice
  the existing `materials-40000/` catalog onto the 6 tiers (`5g / 10g / 25g /
  100g / 500g / 5000g`), add `stat_biases:` and missing raw → refined pairs,
  and migrate legacy player-held and bank-stored materials cleanly onto the new
  system.
  → **Ruling:** Yes.
- **Owner Approval Notes (2026-12-30):**
  - **Regional/Zone Material Affinity & Future Extensibility:** Keep the
    material catalog and forage/drop tables cleanly extensible for future
    materials and zones, with room to weight specific materials toward specific
    zones (e.g., mining iron ore more reliably in caves west of Frankenville)
    so the world feels grounded and gives caravans and ferries a real economic
    purpose. `forager.ZoneForageYields` already supports zone-weighted overlays
    today; deeper regional specialization across zones can expand naturally in
    future content slices without schema changes.
  - **Combat/Damage/Defense Stat Biases:** `stat_biases:` should be able to
    nudge weapon damage and armor mitigation rolls in addition to core stats
    and skills (`affixgen.go:buildBonusWeights` already matches `damage_mult_phys`,
    `damage_mult_both`, `physical_mitigation`, `magical_mitigation`, and
    `conviction_mitigation` natively).

## 5. What the User Gets

- **Generic crafting stations everywhere:** Any crafting bench/forge/loom/fire/
  circle works for any recipe and for `refine`, and Walking Chrysalis lets you
  craft and refine anywhere.
- **Visible, stackable material quality (`Poor` / `Standard` / `Fine`):**
  Foraging and corpse salvaging produce graded materials (`Poor Iron Ore`,
  `Iron Ore`, `Fine Iron Ore`) that stack cleanly in at most 3 piles and scale
  `EffectiveValue()` by `-15% / base / +15%`.
- **Gathering-skill refining (`refine <material>`):** High-skill gatherers can
  refine raw ores, hides, fibers, woods, and gems at any station (succeed or
  fail, no value multiplier) for a **second shot at `Fine` quality mats**.
- **Consistent 6-tier material economy:** Every crafting material sits cleanly
  in its tier (`5g / 10g / 25g / 100g / 500g / 5000g`) with `material_categories`
  and `stat_biases` ready for CE-4..CE-11, and existing players' carried and
  stored materials seamlessly adopt the new tiers/values.

## 6. Design Outline

### 6.1 Generic Crafting Stations (`internal/actions/craft.go`)
- Update `StationSatisfied(char, recipeStation, roomStation)` so any non-empty
  `roomStation` satisfies any non-empty `recipeStation`, while keeping
  `recipeStation == ""` (no station needed) and `HasPortableWorkshop`
  (Walking Chrysalis) intact.
- Update player-facing station refusal messages (`usercommands/craft.go`,
  `actions/craft.go`) to say `"crafting station"` rather than demanding a
  specific bench type, while preserving room flavor descriptions.
- Keep `internal/actions/craft_station_test.go`'s raw-comparison guard intact
  and update its unit expectations for generic stations.

### 6.2 `ItemSpec` Schema, Quality Display & Unified Category Matching (`internal/items`, `internal/crafting`)
- **`ItemSpec` additions (`internal/items/itemspec.go`):**
  - `MaterialCategories []string` (`yaml:"material_categories,omitempty"`)
  - `RefinesTo int` (`yaml:"refines_to,omitempty"`) — target refined `ItemId`
    for raw materials (`0` = not refinable).
  - Register both in `internal/guards/item_behaviour_guard_test.go`
    (`itemSpecDataFields`).
  - **Post-load refining validation (`ValidateMaterialCatalog`):** For every
    item with `RefinesTo > 0`, assert `MaterialTier > 0`, target exists,
    `target.RefinesTo == 0` (strictly single-hop raw → refined; prevents
    multi-hop chains and cycles), and `target.MaterialTier == spec.MaterialTier`.
- **Canonical Material & Component Category Vocabulary (validated by guard):**
  - **Raw materials:** `raw_ore`, `raw_wood`, `raw_hide`, `raw_fiber`,
    `raw_stone`, `raw_gem`, `raw_herb`, `raw_reagent`, `raw_produce`,
    `raw_meat`, `raw_essence`, `spice`
  - **Refined materials:** `refined_metal`, `refined_wood`, `laminate`,
    `leather`, `woven_cloth`, `carving_stone`, `cut_gem`, `inlay`, `whetstone`,
    `prepared_herb`, `refined_reagent`, `prepared_food`, `parchment`,
    `refined_essence`, `binding_agent`, `vessel`, `fuel`
  - **Multi-stage components (reserved for CE-6..CE-11):** `comp_blade`,
    `comp_hilt`, `comp_armor_plate`, `comp_shield_boss`, `comp_frame`,
    `comp_panel`, `comp_lining`, `comp_strap`, `comp_binding`, `comp_band`,
    `comp_setting`, `comp_focus`, `comp_infusion`, `comp_mix`, `comp_dish`,
    `comp_stock`, `comp_enchant_vessel`, `comp_rune_core`
- **`StatBiases` schema & validation:**
  - Allowed keys (17 canonical keys, matching `affixgen.go:buildBonusWeights`
    natively): the 6 canonical stats (`strength`, `dexterity`, `perception`,
    `vitality`, `willpower`, `charisma`), 6 affix-eligible skills
    (`weapon-combat`, `unarmed-combat`, `skullduggery`, `spellcasting`,
    `rhetoric`, `manifestation`), 2 weapon damage channels
    (`damage_mult_phys`, `damage_mult_both`), and 3 armor mitigations
    (`physical_mitigation`, `magical_mitigation`, `conviction_mitigation`).
  - Allowed values: `0 < weight <= 3.0` (`1.0` neutral; typical slight
    material preference `1.2–1.6`). Optional on purely utilitarian materials
    (`vessel`, `fuel`, `binding_agent`, `salt`, `water`); authored on core
    gear, alchemy, cooking, and enchanting materials.
- **Category slot support & unified matcher (`internal/crafting/crafting.go`):**
  - Add optional `MaterialCategory string` (`yaml:"material_category,omitempty"`)
    on `RecipeIngredient` alongside legacy `ItemTag` (`yaml:"item_tag,omitempty"`).
  - `RecipeSpec.Validate()` enforces:
    1. Exclusively one of `ItemTag` or `MaterialCategory` is set (never both,
       never neither).
    2. If `MaterialCategory != ""`, it must be in the canonical vocabulary.
    3. Max-1-Unique guard applies to both `ItemTag` and `MaterialCategory`.
  - **Semantic quality rank:** Add `items.MaterialQuality.SortRank() int`
    (`QualityPoor -> 0`, `QualityStandard -> 1`, `QualityFine -> 2`) so
    cheapest-first sorting orders by `(MaterialTier ASC, SortRank() ASC,
    EffectiveValue() ASC, ItemId ASC)` — always consuming `Poor` before
    `Standard` before `Fine`.
  - **Single unified slot-assignment matcher** backing `HasIngredients`,
    `selectIngredientPicks`, and `planAgainstStorage`: evaluates exact-tag
    `ItemTag` slots before broader `MaterialCategory` slots (with constrained-
    first ordering / simple backtracking across slots when a multi-category
    item matches >1 slot so valid inventories are never falsely starved), while
    enforcing per-item non-reuse and `MaterialTier == 6` max-1-Unique dedup.
- **`Item.DisplayName()` quality prefix (`internal/items/items.go`):**
  - `QualityPoor`: prefix `"Poor "` (after quest star if any).
  - `QualityFine`: prefix `"Fine "`.
  - `QualityStandard` (`0`): unchanged (zero impact on existing items).

### 6.3 Gathering Quality Rolling (`internal/crafting/quality.go`, `forage`, `salvageCorpse`)
- **Config knobs (`internal/configs/config.balance.go` + `_datafiles/config.yaml`):**
  - `GatherPoorMarginThreshold` (`ConfigFloat`, default `0.25` — positive
    normalized margin threshold on successful contests; narrow wins `< 0.25`
    produce `QualityPoor`)
  - `GatherFineMarginThreshold` (`ConfigFloat`, default `0.85` — strong wins
    `>= 0.85` produce `QualityFine`; `[0.25, 0.85)` produces `QualityStandard`)
  - `RefineInputQualityNudge` (`ConfigFloat`, default `0.35` — margin shift
    applied for `QualityFine` (`+nudge`) or `QualityPoor` (`-nudge`) raw input
    during `refine`)
  - `RefineBaseDifficulty` (`ConfigInt`, default `100`) and
    `RefineTierDifficultyStep` (`ConfigInt`, default `20` per tier above T1)
- **Single pure helper in `internal/crafting/quality.go`:**
  - `NormalizeContestMargin(res contest.Result) float64` (shared with
    `outcome.go`: `res.Margin / (res.AttackRoll.StdDev * math.Sqrt2)`).
  - `RollMaterialQuality(normMargin float64, inputQuality items.MaterialQuality, applyInputNudge bool) items.MaterialQuality`:
    applies input nudge when `applyInputNudge` is true, then compares against
    `GatherPoorMarginThreshold` (`0.25`) and `GatherFineMarginThreshold`
    (`0.85`).
- **Foraging (`internal/forager/forage_core.go`, `internal/actions/forage.go`):**
  - `ForageCore` returns `ContestResult` on `ForageResult`.
  - `actions.Forage` stamps `newItem.MaterialQuality = crafting.RollMaterialQuality(crafting.NormalizeContestMargin(coreResult.ContestResult), items.QualityStandard, false)`
    on found items with `MaterialTier > 0`.
- **Corpse Salvage (`internal/actions/salvage.go`):**
  - Stamp `MaterialQuality` **only** in `salvageCorpse` (passing quality into
    corpse recovery, NOT inside shared `storeRecovered` used by CE-4 item
    salvage!) on recovered materials with `MaterialTier > 0`.

### 6.4 Gathering-Skill Refining (`refine <material>`)
- **Action (`internal/actions/refine.go`):**
  - `actions.Refine(actor Actor, target string) RefineResult`:
    1. Checks `actions.StationSatisfied(char, "station", room.Station)` (any
       room station OR Walking Chrysalis).
    2. Checks clear sight (`actions.TooDarkToCraft(actor)`).
    3. Searches component bag, backpack, and bandolier for a matching raw
       material (`RefinesTo > 0`). Supports optional quality-prefix targeting
       (`refine poor iron ore`, `refine fine iron ore`); bare `refine iron ore`
       picks cheapest grade first via `SortRank()` (`Poor -> Standard -> Fine`).
    4. Computes `score = crafting.CraftScore(perception, searchSkill) * SightMult`
       and `diff = RefineBaseDifficulty + (tier-1)*RefineTierDifficultyStep`.
    5. Runs `contest.RunWithFloors(score, []contest.Entry{{Score: diff}}, CraftFloor)`
       and calls `actor.AwardResolved(res.Success, candidateFor(skills.Search))`.
    6. Consumes 1 unit of the raw material.
    7. **On failure:** raw material is ruined/destroyed; narrates clear failure.
    8. **On success:** mints `items.New(spec.RefinesTo)` with
       `MaterialQuality = crafting.RollMaterialQuality(crafting.NormalizeContestMargin(res), rawItem.MaterialQuality, true)`
       and delivers via `acquire.AcquireOrDrop(..., acquire.AcquireCraft)`.
- **Command (`internal/usercommands/refine.go` + `usercommands.go` + help):**
  - `refine <material>` (plus bare `refine` listing refinable raw materials
    currently carried).
  - Player-facing help file (`_datafiles/world/dogmud/templates/help/refine.template`,
    80-char hard wrap, no raw numbers, no em dashes).

### 6.5 6-Tier Material Catalog Standardization, Raw/Refined Pairs, Drop Alignment & Migration
- **Standardize all `is_component: true` crafting materials in `materials-40000/`:**
  - Re-tier and reprice every crafting material onto the 6 tiers:
    - **T1 Common:** `4–7g` (within `5g ± 2g`; floor of `4g` guarantees all 3
      quality grades round to distinct gold values: `3g/4g/5g` at `4g`,
      `4g/5g/6g` at `5g`, `5g/6g/7g` at `6g`)
    - **T2 Uncommon:** `7–13g` (`10g ± 3g`)
    - **T3 Good:** `20–30g` (`25g ± 5g`)
    - **T4 Rare:** `75–125g` (`100g ± 25g`)
    - **T5 Very Rare:** `400–600g` (`500g ± 100g`) — includes ultra-rare
      zone/storm forageables `40198–40204` (`500g`), Crash Site non-boss
      relics (`40169–40173`), and `40205 Scab-Chitin Plate` (`500g`, kept at T5
      intentionally because it drops from non-boss `9568 A Pale Creeper`,
      preserving the T6 boss-only invariant)
    - **T6 Unique:** `4000–6000g` (`5000g ± 1000g`) — strictly boss-only
      capstone drops (`40190–40197`, `40206–40207`, and `40166/40174/40175`
      only where verified `quantity == 1` in all recipes and `0` shops/non-boss
      mobs).
  - Assign validated `material_categories:` and `stat_biases:` to every
    crafting material.
- **Add missing raw → refined pairs (IDs allocated via `tools/id_inventory.py`) with zero dead-end outputs:**
  - Every new raw material refines directly into an **existing** used refined
    material (so refined items are immediately usable even before CE-6..CE-11!):
    - `iron ore` (T1, `raw_ore`) → `40001 Iron Ingot` (T1, `refined_metal`)
    - `raw hide` (T1, `raw_hide`) → `40002 Leather Strip` (T1, `leather`)
    - `raw flax` (T1, `raw_fiber`) → `40007 Cloth Strip` (T1, `woven_cloth`)
    - `rough timber` (T1, `raw_wood`) → `40003 Wooden Plank` (T1, `refined_wood`)
    - Plus `40069 Basalt-Iron Ore` / `40059 Lake-Iron Nodule` / `40052 Drowned-Hunter Hide` / `40070 Pack-Hide Pelt` / `40055 Cattail Down` / `40049 Ironbark Shaving` / `40025 Raw Gem` wired cleanly where appropriate without stranding legacy recipes that currently consume them by `ComponentTag`.
  - Wire new T1 raw materials into `internal/forager/forage_core.go` biome
    pools and `internal/crafting/corpse_salvage.go`, and audit mob drop tables
    & shops so no T6 Unique material is sold in a shop or dropped by a non-boss
    mob.
- **Legacy Player Material Migration (`internal/users/material_migration.go`):**
  - Invoked idempotently on character load (covering `Items`, `ComponentItems`,
    `Bandolier`, and `Storage` bank slots) — no per-alt marker trap per
    `dogmud-persistence`.
  - Exact eligibility predicate: `item.Spec != nil` AND template has
    `IsComponent && MaterialTier > 0` AND `!item.Affixed && item.CraftedData == nil && item.EnchantType == "" && item.EnchantTier == 0 && len(item.Blob) == 0 && !item.QuestGiven && item.Bauble == ""`.
  - Clears `item.Spec = nil` so the legacy material immediately adopts the new
    standardized template `Value`, `MaterialTier`, `MaterialCategories`, and
    `StatBiases` (and stacks cleanly with newly gathered standard materials),
    while leaving all affixed, crafted, enchanted, and grandfathered gear 100%
    untouched.

## 7. Agent Post-Brainstorm Decisions

- Placed `RefinesTo int` directly on `ItemSpec` and `RollMaterialQuality` in
  `internal/crafting/quality.go` (keeping `internal/items` a leaf package).
- Incorporated Council of Skeptics BAR (`rev_27b3ff9bdba678b2e282813c886be732`)
  fixes: positive reachable `GatherPoorMarginThreshold` (`0.25`) /
  `GatherFineMarginThreshold` (`0.85`) on successful contests, semantic
  `MaterialQuality.SortRank()` (`Poor < Standard < Fine`) so cheapest-first
  sorting never consumes Standard before Poor, unified constrained-first
  slot matcher across `HasIngredients`/`selectIngredientPicks`/`planAgainstStorage`,
  strict single-hop `RefinesTo` post-load validation, `is_component: true`
  world-guard filter (catching untiered materials), `StatBiases` key/range
  validation, T1 floor `4g` so all 3 quality grades have distinct gold values,
  explicit 4-container character-load migration (`Items`, `ComponentItems`,
  `Bandolier`, `Storage`), T6 boss-only / non-shop world guard, corpse-only
  quality stamping, and adding `laminate`/`inlay`/`spice` to the vocabulary.

## 8. Scope / Out of Scope

- **In scope (CE-3):**
  - Generic crafting stations in `actions.StationSatisfied` (including Walking
    Chrysalis) + refusal copy update.
  - `ItemSpec.MaterialCategories`, `ItemSpec.RefinesTo`, `MaterialQuality.SortRank()`,
    `Item.DisplayName()` `Poor`/`Fine` prefix, and `RecipeIngredient.MaterialCategory`
    unified slot matching.
  - `RollMaterialQuality` + config knobs wired into `forage`, `salvageCorpse`,
    and `refine`.
  - `actions.Refine` + `usercommands.Refine` (`refine <material>`) + `help refine`.
  - Re-tiering & repricing all `is_component: true` crafting materials in
    `materials-40000/` onto the 6 tiers (`T1: 4–7g` .. `T6: 4000–6000g`),
    assigning validated `material_categories` and `stat_biases`, adding T1 raw
    → existing-refined pairs + forage/corpse/drop alignment, and T6 boss-only/
    non-shop guard.
  - Idempotent 4-container legacy material migration on character load.
- **Out of scope (deferred to later slices):**
  - Full finished → component → material `salvage` rework (CE-4).
  - Dynamic crafted component/item naming & maker's-mark inspect prose (CE-5).
  - Converting the 127 legacy discipline recipes to generic multi-stage
    category recipes (CE-6..CE-11).
  - Monte Carlo economy & shop buyback tuning (CE-12).

## 9. Testing & Guards (Belt and Suspenders)

- **Guards:**
  - `item_behaviour_guard_test.go`: classify `MaterialCategories` and
    `RefinesTo` in `itemSpecDataFields`.
  - **Material catalog world guard (filters on `is_component: true`, NOT
    `material_tier > 0`):**
    - Every crafting material in `materials-40000/` has `MaterialTier` in
      `1..6` and `Value` inside its tier band (`T1: 4–7g`, `T2: 7–13g`,
      `T3: 20–30g`, `T4: 75–125g`, `T5: 400–600g`, `T6: 4000–6000g`).
    - Every `material_categories` entry is in the canonical vocabulary (at
      least 1 category per crafting material).
    - Every `stat_biases` key is in the 17-key canonical set (6 stats, 6
      skills, 2 weapon damage, 3 armor mitigations) and `0 < w <= 3.0`.
    - Every `RefinesTo > 0` has `MaterialTier > 0`, target exists,
      `target.RefinesTo == 0` (single-hop), and same `MaterialTier`.
    - No T6 Unique material (`MaterialTier == 6`) is sold in any shop or
      dropped by any non-boss mob, and none appears with `quantity > 1` in any
      recipe.
  - **Config presence & range guard:** Verify `GatherPoorMarginThreshold`,
    `GatherFineMarginThreshold` (`0 < poor < fine`), `RefineInputQualityNudge`,
    `RefineBaseDifficulty`, and `RefineTierDifficultyStep` in
    `_datafiles/config.yaml`.
  - Existing `craft_station_test.go` raw-comparison guard stays green.
- **Tests:**
  - Generic station & Walking Chrysalis tests (`StationSatisfied` returns true
    for any non-empty `roomStation` and for `portable-workshop`).
  - `Item.DisplayName()` tests for `QualityPoor`, `QualityStandard`,
    `QualityFine` (including quest star and adjectives).
  - `MaterialQuality.SortRank()` and unified `MaterialCategory` slot-matcher
    tests (Poor consumed before Standard before Fine; multi-category item does
    not starve valid 2-slot recipes; Unique max-1 enforced on category slots;
    zero collision with legacy `stone`/`cloth` tags).
  - `RollMaterialQuality` tests across positive margins (`< 0.25 -> Poor`,
    `[0.25, 0.85) -> Standard`, `>= 0.85 -> Fine`) and input-grade nudges.
  - `Forage` & `salvageCorpse` quality-stamping integration tests (verifying
    item salvage is NOT affected).
  - `Refine` unit & command integration tests: requires station (or Walking
    Chrysalis), requires sight, searches pack/component bag/bandolier, supports
    `poor`/`fine` prefix targeting, destroys on fail, produces refined mat with
    rolled quality on success, awards `search` skill, lists refinable mats when
    called with no args.
  - 4-container legacy material migration tests (`Items`, `ComponentItems`,
    `Bandolier`, `Storage`: clears stale `Spec` on plain materials; preserves
    `Affixed`, `CraftedData`, `EnchantType`, `QuestGiven`, `Bauble`, and `Blob`
    items untouched; idempotent).

## 10. Definition of Done

- [ ] Any crafting station room satisfies any crafting recipe and `refine`,
      and Walking Chrysalis (`portable-workshop`) satisfies both anywhere.
- [ ] Foraging and corpse salvaging produce `Poor` / `Standard` / `Fine`
      materials rendered in `Item.DisplayName()` and stacked cleanly in at most
      3 piles per material (with `Poor` consumed first in crafting).
- [ ] `refine <material>` works end-to-end on the `search` skill at any
      crafting station (or Walking Chrysalis), consuming raw mats (succeed or
      fail) and giving high-skill gatherers a second shot at `Fine` refined
      materials.
- [ ] Every `is_component: true` crafting material in `materials-40000/`
      conforms to the 6-tier valuation table (`T1: 4–7g` .. `T6: 4000–6000g`),
      carries validated `material_categories` and `stat_biases`, and passes the
      world catalog & T6 boss-only/non-shop guards.
- [ ] Legacy player-held (`Items`, `ComponentItems`, `Bandolier`) and
      bank-stored (`Storage`) materials migrate idempotently onto the new
      standardized catalog without altering any grandfathered gear.
