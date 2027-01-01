# Crafting & Economy Unification Roadmap

Epic #1126. Written 2026-12-29 from owner design rulings.
This is a **roadmap, not a spec**: it locks down the economic model, design
rulings, invariants, and slice breakdown (WBS). Each slice below authors its
own spec and staged implementation plan before code changes land.

## Problem & Player Outcome

Today, crafting recipes are material-specific (`iron dagger`, `steel dagger`),
raw materials lack a standardized tier/valuation ladder, enchanting has no
tradeable/auctionable output, and crafted gear uses a separate progression path
from instanced-zone loot (`internal/items/affixgen.go`).

When this arc ships:
- Every raw material sits in a **standardized 6-tier economy** with discrete
  3-grade quality (`poor` / `standard` / `fine`) that stacks cleanly.
- **Gathering and refining** reward high-skill gatherers with better grades and
  a second shot at `fine` mats.
- **All 6 crafting disciplines** (`blacksmithing`, `tailoring`,
  `jewelcrafting`, `alchemy`, `cooking`, `enchanting`) share one multi-stage
  component -> assembly -> final-value stat/naming pipeline.
- **Crafted gear and instance loot share one stat-budget curve** (`sqrt(value)`),
  bringing a great skill-100 top non-capstone craft into parity with a **1500g
  Crashed Ship instance entry**, while preserving unique capstones (Blackrazor,
  Aegis of Mockery, etc.) at the pinnacle.
- **Enchanting** gains sellable/tradeable/auctionable products (scrolls, gems,
  runes), **Alchemy** gains standalone infusions -> assembled potions, and
  **Cooking** gains standalone dishes -> assembled meals/bento boxes.
- **Salvaging** closes the loop: finished pieces -> reusable (value-decayed)
  components -> raw materials, with meaningful ruin/loss risk.

## Verified Codebase Baseline (2026-12-29)

| Fact | Where |
|---|---|
| Instance loot uses `CalcLootBudget(goldPaid, scalar) = floor(scalar * sqrt(goldPaid))` and spends points on weighted weapon/armor/stat/skill affixes | `internal/items/affixgen.go` |
| Existing crafting covers 6 disciplines: `alchemy` (37), `enchanting` (24), `tailoring` (20), `blacksmithing` (19), `jewelcrafting` (18), `cooking` (9) | `_datafiles/world/dogmud/recipes/*/` |
| Existing crafting engine handles recipe lookup, own-component checks, maker's marks, difficulty, narration, salvage, and corpse salvage | `internal/crafting/` |
| Gathering/foraging and item scoring live in sibling packages | `internal/forager/`, `internal/itemvalue/`, `internal/economy/` |
| DOGMud has no player skill cap; stats/skills center on 100 | `dogmud-progression-model` |

## Owner Design Rulings (Locked 2026-12-29)

### 1. Standardized Material Tiers & Discrete Quality Grades
Materials belong to 6 tiers with standardized median gold values and **3 discrete
quality grades** (`poor` = -15%, `standard` = base, `fine` = +15%) so materials
always stack cleanly (at most 3 stacks per material in packs, warehouses, shops,
and touchscreen trays):

| Tier | Median Value | Tier Range (guide) | Poor (-15%) | Standard | Fine (+15%) | Recipe Limit |
|---|---:|---:|---:|---:|---:|---|
| Common | 5g | 5g ± 2g | ~4g | 5g | ~6g | Unrestricted |
| Uncommon | 10g | 10g ± 3g | ~8g | 10g | ~12g | Unrestricted |
| Good | 25g | 25g ± 5g | ~21g | 25g | ~29g | Unrestricted |
| Rare | 100g | 100g ± 25g | 85g | 100g | 115g | Unrestricted |
| Very Rare | 500g | 500g ± 100g | 425g | 500g | 575g | Unrestricted |
| Unique | 5000g | 5000g ± 1000g | 4250g | 5000g | 5750g | **Max 1 of any particular Unique material item per recipe** |

- Exact rounding and per-material median nudges within each tier's guide range
  are defined in **CE-3** and tuned via config knobs.
- Every material carries:
  - **Material categories/tags** (e.g., `raw_ore`, `refined_metal`, `whetstone`,
    `wood`, `laminate`, `stone`, `gem`, `leather`, `cloth`, `herb`, `reagent`,
    `produce`, `meat`, `parchment`, etc.) so generic recipes accept any valid
    material of the right category (no silk dagger blades).
  - **Stat-bias weights** (where applicable) that give a slight preference to
    matching stats, skills, weapon damage (`damage_mult_phys`,
    `damage_mult_both`), or armor mitigations (`physical_mitigation`,
    `magical_mitigation`, `conviction_mitigation`) in the value-added stat
    roller.
  - **Regional/Zone Affinity & Future Extensibility:** Material drop and
    foraging tables (`ZoneForageYields`, biome pools, regional mob drops) are
    kept open-ended so specific materials can be weighted toward specific zones
    (e.g., richer iron veins in caves west of Frankenville), grounding the
    world, giving caravans and ferries real trade utility, and leaving clean
    room for future materials and zones.

### 2. Gathering, Zone-Configured Regional Distribution & Refining
- Gathering produces raw materials in `poor` / `standard` / `fine` quality
  driven by gatherer skill.
- **Zone-configured gathering (2027-01-01 rulings):**
  - Each zone's `zone-config.yaml` declares its own `gathering:` block
    (`enabled`, `max_tier` `1..6`, allowed `categories`, per-material `leans`,
    optional `night_leans` / `storm_leans`, and an explicit `t6_allowlist` for
    `max_tier: 6` zones).
  - **3x geometric tier rarity ladder:** Configurable `GatherTierRarityBase`
    (default `3.0` -> `1 : 3 : 9 : 27 : 81 : 243` across active tiers
    `1..max_tier`). A T2 zone drops only T1–T2; a T4 zone drops T1–T4; a T6
    zone drops T1–T6 with T6 restricted strictly to `t6_allowlist`.
  - **Shared vs. discipline-specific weights:** Multi-discipline materials
    (metals, woods, hides, gems, essences) carry a higher base gather weight
    than single-discipline materials (whetstones, fibers, herbs, reagents,
    food, parchments), configurable via balance knobs.
  - **`drop_only` item flag:** Creators/gods can mark boss/mob-exclusive items
    (e.g., Blackrazor cores) `drop_only: true` so they never appear in any
    gathering pool regardless of tier or category.
  - **Unified zone-side gating:** Both players and autonomous NPC foragers use
    the same zone `gathering:` config (no duplicate NPC-only tier cap).
- **Refining** (e.g., raw ore -> bars/blanks, raw hide -> leather, raw wood ->
  timber/laminates) is a **gathering-skill** action:
  - Binary **succeed / fail** (no value multiplier stage).
  - On success, rolls the material's quality grade using the gatherer's skill,
    giving high-skill gatherers a **second shot at upgrading mats to `fine`**.

### 3. Multi-Stage Crafting & Asymptotic Skill Multipliers
Recipe complexity scales cleanly across the full progression ladder:

`simple components` -> `single-stage crafts` -> `higher-end components` ->
`medium assembly crafts` -> `ultra-difficult components` ->
`multi-component difficult assemblies` -> `unique capstones (Blackrazor, Aegis of Mockery, etc.)`

- **Component craft roll:**
  - Floor: **`0.5x`** (rolls below `0.5x` fail and produce salvageable junk).
  - Skill 100 great roll: **`~1.5x`**.
  - Above skill 100: **softly asymptotic** (~5% higher ceiling at skill 125 than
    skill 100; diminishing returns thereafter).
- **Assembly craft roll:**
  - Floor: **`0.75x`** (rolls below `0.75x` fail and produce salvageable junk).
  - Skill 100 great roll: **`~1.25x`**.
  - Above skill 100: **softly asymptotic** (~5% higher ceiling at skill 125 than
    skill 100).
- **Single-stage crafts** skip assembly (the component stage IS the finished
  item).
- **Component naming & value:** Derived from the materials used + the component
  crafting roll.
- **Finished item naming, value, and stats:** Computed **only once the final
  value of the assembled piece is known** (`sum(component values) * assembly
  roll`). Stats are rolled through the unified `affixgen` `sqrt(value)` budget:
  - **Template base value** is the zero-bonus baseline.
  - Final value **above** template base adds positive stats (biased by the
    materials' stat weights).
  - Final value **below** template base subtracts stats ("really shit pieces").

### 4. Instance Loot & Capstone Parity
- **1500g Crashed Ship entry** is the parity anchor: a tremendously good roll on
  component crafts and assembly by a skill-100 crafter on a top-end non-capstone
  recipe lands in rough statistical parity with gear rolled from a 1500g
  Crashed Ship instance entry.
- **Capstones** (Blackrazor, Aegis of Mockery, etc.) remain meaningfully
  stronger than Crashed Ship gear and require very low drop-rate Unique mats.
- **Grandfathering:** All existing player-owned items (including existing
  capstones like Blackrazor) remain grandfathered as-is.

### 5. Salvaging
- **Finished piece -> components:** High likelihood of ruining components;
  recovered components lose value (value decay) but remain reusable in new
  assemblies.
- **Component / failed-craft junk -> materials:** High likelihood of losing most
  materials or ruining them.

### 6. Discipline Rollout Model
Every discipline uses the same multi-stage pipeline and ships as its own slice:
- **Gear (`blacksmithing`, `tailoring`, `jewelcrafting`):** Generic slot
  recipes built from category-constrained components (e.g., dagger = blade +
  hilt; blade = refined metal + whetstone; hilt = wood/laminate/stone + gem).
- **Alchemy:** Infusions/mixes (usable standalone at lower potency) -> assembled
  potions/elixirs/poisons scaled by final value.
- **Cooking:** Standalone dishes (edible on their own) -> assembled meals /
  bento boxes scaled by final value.
- **Enchanting:** Self-use enchants + binding/inscribing onto scrolls/gems/runes
  so enchants become sellable, tradeable, and auctionable.

### 7. Naming, Gear Power-Level Color Bands, Maker's Marks & Inspect Prose (CE-5 Rulings, 2026-12-30)
- **Dynamic naming:** Regular staged outputs (`component`, `single`, `assembly`)
  receive punchy `<PrimaryMaterial> <BaseName>` names (e.g., `Adamantium Dagger`,
  `Steel Blade`) with **no quality prefix** (`Poor`/`Fine`/`Masterwork`) in the
  item name. Capstones (`capstone`) keep curated template names and descriptions
  untouched and omit material lists.
- **Gear power-level color bands:** All combat gear (crafted and dropped) is
  color-banded into 6 tiers (`grey` -> `white` -> `green` -> `cyan` -> `purple`
  -> `gold`) driven by `EffectiveValue()` and configurable `GearColor*Min` gold
  thresholds in `_datafiles/config.yaml`, preserving authored `:colorpattern`
  and custom `DisplayName` overrides.
- **Generated inspect prose:** On regular staged crafts, generated natural
  component/material/quality/maker prose replaces generic template descriptions
  across `look`, `appraise`, and `cast identify`.
- **No salvaged-wear labels:** Salvaged-wear text is omitted from item names
  and inspect prose.
- **Maker's marks always shown:** `ShouldStampMakerName` stamps `MakerName` at
  all skill levels on gear, consumables, and crafted components (removing the
  old skill-30 gate).

## Work Breakdown Structure (12 Slices)

### Foundation Slices (CE-1 to CE-5)

| Slice | Issue | Scope | Dependencies |
|---|---|---|---|
| **CE-1** | #1127 | **Audit & Core Unification:** Audit crafting, materials, salvage, and `affixgen`; unify valuation, asymptotic skill-multiplier curves, failure->junk threshold, template-base negative-stat floor, and material stat-bias weighting into one shared engine pipeline. | None |
| **CE-2** | #1128 | **Instance Loot Parity:** Align `affixgen` and instanced-zone loot tables so 1500g Crashed Ship entry sets the parity benchmark for top non-capstone crafts; preserve capstone tier and grandfather existing items. | CE-1 |
| **CE-3** | #1129 | **Gathering, Refining & Material Taxonomy:** Define all 6 tiers, `poor`/`standard`/`fine` grades, categories, shared vs. discipline-specific mats, stat-bias weights, and gathering-skill refining (succeed/fail + second shot at `fine`); migrate gathering/foraging/drop tables. | CE-1 |
| **CE-4** | #1130 | **Salvaging Rework:** Unify finished -> reusable value-decayed components and component/junk -> materials salvage with ruin/loss curves; unify corpse/item salvage paths. | CE-1, CE-3 |
| **CE-5** | #1131 | **Naming, Power-Level Color Bands, Maker's Marks & Inspect Prose:** 6-tier `EffectiveValue()` gear color bands, punchy `<PrimaryMaterial> <BaseName>` dynamic naming (no quality prefix), always-on maker's marks, and generated inspect prose replacing generic descriptions on regular staged crafts (preserving capstones; no salvaged-wear labels). | CE-1, CE-3 |

### Material Lineup & Regional Gathering Sub-Program (CE-M1 to CE-M3)

Inserted before the per-discipline slices (owner ruling 2027-01-01) so all 6
disciplines land onto one cohesive T1–T6 material economy and zone-configured
gathering system:

| Slice | Issue | Scope | Dependencies |
|---|---|---|---|
| **CE-M1** | #1149 | **Zone-Configured Gathering Engine:** `zone-config.yaml` `gathering:` block (`enabled`, `max_tier`, `categories`, `leans`, `night_leans`, `storm_leans`, `t6_allowlist`), `ItemSpec.DropOnly`, `GatherTierRarityBase` (`3x` geometric ladder `1/3/9/27/81/243`), shared vs. specific gather weights, unified player/NPC zone gating, legacy fallback until CE-M3. | CE-1..CE-5 |
| **CE-M2** | #1150 | **All-Disciplines T1–T5 Material Lineup:** Cohesive world-wide material catalog blending real-world, classic fantasy, and Gaius Chrysalis/old-tech flavor across all 6 disciplines, `refines_to` chains, `stat_biases`, shared vs. specific mix, and `drop_only` tags on boss-exclusive capstone cores. | CE-M1 |
| **CE-M3** | #1151 | **World Zone Distribution & Legacy Removal:** Populate `gathering:` on all 48 `zone-config.yaml` files (tier caps by zone danger, categories, regional leans, T6 allowlists), align mob drops/vendor stock, retire hardcoded `ForageYields`/`ZoneForageYields` Go maps, and update world guards. | CE-M1, CE-M2 |

### Per-Discipline Slices (CE-6b/6c to CE-11)

Each discipline is its own spec, plan, PR, and playtest slice (migrating
affected quests, shops, and NPC crafter planners as it lands):

| Slice | Issue | Discipline | Multi-Stage Shape | Dependencies |
|---|---|---|---|---|
| **CE-6b** | #1152 | **Crafting Engine (Targeting & NPC Shops)** | Optional `craft <recipe> with <mat1>[, <mat2>...]` targeting + `shops.FindStockedIngredient` / `mobs/crafter.go` `MaterialCategory` support for all disciplines | CE-M1..CE-M3 |
| **CE-6c** | #1132 | **Blacksmithing & Pothole Coulee Quests** | Refined metals + whetstones/woods/gems -> blades, hilts, plates, bosses -> generic weapons, metal armor, shields, tools -> capstones; rework Pothole Coulee Quests 35–37 to teach gathering -> refining -> components -> assembly | CE-6b |
| **CE-7** | #1133 | **Tailoring** | Refined hides/fibers/cloths -> panels, linings, straps -> generic cloth/leather armor, cloaks, packs -> capstones | CE-6b |
| **CE-8** | #1134 | **Jewelcrafting** | Refined metals + cut gems -> bands, settings, inlays -> generic rings, amulets, foci -> capstones | CE-6b |
| **CE-9** | #1135 | **Alchemy** | Herbs/reagents -> standalone infusions/mixes (usable at lower potency) -> assembled potions/elixirs/poisons | CE-6b |
| **CE-10** | #1136 | **Cooking** | Produce/meats/spices -> standalone edible dishes -> assembled meals / bento boxes | CE-6b |
| **CE-11** | #1137 | **Enchanting** | Essences/reagents + parchments/gems -> self-use enchants + tradeable/auctionable scrolls, runes, and enchant gems | CE-6b |

### Final Parity, Balance & Ops Dashboard (CE-12 to CE-13)

| Slice | Issue | Scope | Dependencies |
|---|---|---|---|
| **CE-12** | #1138 | **Cross-Discipline Parity & Economy Simulation:** Monte Carlo sim across all 6 disciplines, gathering/refining, salvaging loops, instance entrance tiers (including 1500g Crashed Ship parity), and shop/vendor arbitrage checks; retune config knobs so every discipline matters without any single discipline being overpowered. | CE-6c..CE-11 |
| **CE-13** | #1153 | **Admin Dashboard Zone Gathering Table:** Extend the existing admin dashboard Zone section to display live gathering config read from `zone-config.yaml` (enabled, max tier, computed tier drop rates via `forager.ComputeTierProbabilities`, categories, material leans, T6 allowlists). | CE-M3 |

## Guardrails & Verification Standards

- **Config-driven tuning:** Every multiplier ceiling, floor, asymptotic slope,
  quality grade delta, salvage ruin rate, and value decay factor lives in
  `internal/configs/config.balance.go` and `_datafiles/config.yaml` (never
  hardcoded magic numbers).
- **Vendor-arbitrage guard:** Shop buyback multipliers and material pricing must
  be verified in CE-12 so buying vendor mats, crafting, and selling back never
  creates a risk-free gold faucet.
- **No stacking regression:** Material quality grades stay strictly discrete
  (`poor` / `standard` / `fine`) so inventories, warehouses, shops, and
  touchscreen trays remain clean.
- **Content playtest gate:** Every discipline slice (CE-6..CE-11) ends with an
  in-game playtest covering gathering -> refining -> component -> assembly ->
  inspect -> salvage.
