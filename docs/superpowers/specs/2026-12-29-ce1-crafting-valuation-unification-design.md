# Spec: CE-1 — Audit & Unify Crafting, Valuation, and AffixGen Pipeline

- **Issue / Epic:** `#1127` (Parent: `#1126`)
- **Status:** `Approved` (Revised after Council of Skeptics BAR `rev_e7f33b1677c8d8104657e76a6a4c8f0e`)
- **Roadmap:** `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`

## 1. Intent

Unify DOGMud's fragmented crafting, item valuation, and affix/stat generation
paths into a single, config-driven engine foundation before any instance-loot
rebalance (CE-2), material tiers & refining (CE-3), salvage rework (CE-4),
naming prose (CE-5), or per-discipline recipe reworks (CE-6..CE-11) are built
on top of it.

Today, crafting has four divergent completion paths that disagree on contest
rolls, output quantities, and metadata stamping; `Item.CraftSkill` does not
scale weapon/armor stats or gold value; `internal/enchantments` silently wipes
`AffixValue` by calling `AutoCalculateValue()`; and `affixgen.go` balance knobs
(`LootBudgetScalar`, `GoldPerAffixPoint`) are missing from `_datafiles/config.yaml`.

CE-1 establishes the single shared math, data model, and completion seam so
every later slice in Epic `#1126` builds on one source of truth with zero
duplication and zero import cycles, while keeping all existing player-owned
items grandfathered as-is.

## 2. Verified Facts

- `internal/items/affixgen.go:56-249` — Instance loot computes bonus budget via
  `CalcLootBudget(goldPaid, scalar) = floor(scalar * sqrt(goldPaid))`, spends
  points across weighted `allBonusTypes` (weapon/armor/stat/skill), and stamps
  `specCopy.Value = AffixValue(specCopy, baseSpec, goldPerPoint)`.
- `internal/items/items.go:43-74` — `items.Item` carries `CraftSkill`,
  `CraftedRound`, `BottleMultiplier`, `MakerName`, `Spec *ItemSpec`, `Affixed`,
  `Adjectives`, and `EnchantBaseline *SpecBaseline`. `GetSpec()` returns
  `*i.Spec` when non-nil.
- `internal/items/itemspec.go:245-363` — `items.ItemSpec` already carries
  `MaterialTier int` (currently 1–5, 0 = neutral/non-material), `ComponentTag`,
  `IsComponent`, and `Value`.
- `internal/items/stack_identity.go:42-75` — `stackIdentity` reflection-walks
  every exported field on `items.Item` except `stackIgnored`. Distinct non-nil
  `*ItemSpec` pointers never stack unless shared via `SplitCopy()`; plain items
  with discrete exported fields stack automatically by value.
- `internal/crafting/difficulty.go:26-145` — `CraftScore`, `CraftPrimaryStat`,
  `CraftDifficulty`, and `RunCraftContest` (`contest.RunWithFloors`) already
  compute unified crafting contests.
- Four divergent craft completion paths exist today:
  1. `internal/actions/craft.go:226-245` + `internal/usercommands/craft.go:162-186`
     (player instant: no contest roll, ignores `Output.Quantity`, no `CraftedRound`).
  2. `internal/hooks/NewRound_UserRoundTick.go:511-687` (player timed: contest
     roll, ignores `Output.Quantity`, stamps `CraftSkill`/`MakerName`/`CraftedRound`/`BottleMultiplier`).
  3. `internal/hooks/NewRound_MobRoundTick.go:582-650` (mob timed: contest roll,
     ignores `Output.Quantity`, stamps none of `CraftSkill`/`MakerName`/`CraftedRound`).
  4. `internal/mobs/crafter.go:467-627` (shopkeeper autonomous: contest roll,
     respects `Output.Quantity`, stocks template IDs only).
- `internal/enchantments/enchantments.go:205,247` — Calls `AutoCalculateValue()`
  on enchant apply/remove, which ignores `DamageMultiplier` and
  `SpellDamageMultiplier`, overwriting `AffixValue` on affixed gear.
- `internal/configs/config.balance.go:1059-1060` vs `_datafiles/config.yaml` —
  `LootBudgetScalar` (7.0), `GoldPerAffixPoint` (3.0), and
  `BountyHunterGearGoldDivisor` (5) are absent from `_datafiles/config.yaml`
  (running on Go defaults). Seven retired crafting/salvage knobs remain in
  `_datafiles/config.yaml` (`CraftingBaseSuccessChance`, `SkillBonusPerLevel`,
  `Min`, `Max`; `SalvageMinChance`, `MaxChance`, `SoftCap`).
- Verified import graph: `internal/items` is the leaf beneath `crafting`,
  `enchantments`, `shops`, `characters`, `itemvalue`, `mobs`, `rooms`, and
  `actions`. `internal/crafting` is imported by `characters`, `shops`, `mobs`,
  and `actions`.

## 3. Prior Art & Unification Plan

- **`internal/items/affixgen.go` (`CalcLootBudget`, `GenerateAffixedItem`, `AffixValue`, `affixPoints`)**:
  Extend in place into the single unified stat-budget and gold-valuation core
  used by BOTH instance loot and crafted gear:
  - Keep `internal/items` strictly a leaf package (no crafting policy leaks).
  - Add continuous, cliff-free value-budget delta computation built directly on
    `CalcLootBudget` (`CalcLootBudget(finalValue, scalar) - CalcLootBudget(baseValue, scalar)`),
    material stat-bias weights, and clamped negative-stat rolls.
  - Dispatch by item class so gear receives affix stat rolls while consumables
    (Alchemy/Cooking) and tradeable enchant items (Enchanting) receive
    calibrated `Spec.Value` + `CraftedData` scaling hooks without forcing gear
    affixes onto potions or food.
  - Add a single live-value accessor `Item.EffectiveValue()` so shops, salvage,
    crafting, and enchantments never disagree on an item's gold value.
- **`internal/items/spec_baseline.go` + `internal/enchantments/enchantments.go`**:
  Record `PreEnchantValue` on `SpecBaseline` (which already snapshots pre-enchant
  combat stats). Replace `AutoCalculateValue()` in `enchantments.go` with
  baseline preservation + explicit enchant value delta so affix and crafted
  values are never clobbered on enchant apply or remove.
- **`internal/crafting/difficulty.go` + new pure completion module**:
  Add `ResolveCraftOutcome` (contest-margin -> multiplier curve with reachable
  below-floor failure), failed-craft auto-salvage reusing `RunSalvageContest`,
  and one pure `CompleteCraft` entry point called by all 4 craft completion
  sites.
- **Retire dead knobs:** Remove the 7 dead crafting/salvage knobs (after
  verifying zero live callers) and explicitly surface `LootBudgetScalar`,
  `GoldPerAffixPoint`, and `BountyHunterGearGoldDivisor` in
  `_datafiles/config.yaml`.

## 4. User Rulings

- **Q1 (Contest-backed multiplier roll):** Use `crafting.RunCraftContest` margin
  mapped onto the multiplier curve so primary stat, weighted skill, sight
  penalty, and recipe difficulty stay unified with DOGMud's contest engine and
  progression?
  → **Ruling:** Yes.
- **Q2 (Failed craft outcome):** Below-floor rolls (`< 0.5x` component, `< 0.75x`
  assembly) auto-salvage in one cohesive outcome from the craft command (e.g.
  *"You craft a Bronze hilt, but the mold breaks. You salvage what you can..."*)
  instead of leaving a separate junk item to manually salvage?
  → **Ruling:** Yes.
- **Q3 (`items.Item` metadata):** Add `MaterialQuality` (`0=standard`, `1=poor`,
  `2=fine`, mapping to `-15%` / `base` / `+15%` value, automatic 3-grade
  stacking) and `CraftedData *CraftedMeta` (`omitempty`, `nil` on grandfathered
  items) holding provenance and salvage-wear flags?
  → **Ruling:** Yes.
- **Q4 (Negative-stat floor & clamps):** Support clamped negative-stat rolls
  when `finalValue < baseSpec.Value` (`DamageMultiplier >= 0.50`,
  `SpellDamageMultiplier >= 0.50`, mitigations `>= 0`, per-stat floor `-5`),
  with config-driven option to treat negative-delta crafts as ruined and
  auto-salvaged?
  → **Ruling:** Yes.
- **Roadmap Rulings (2026-12-29):**
  - Component multiplier: `0.5x` floor to `~1.5x` at skill 100, softly
    asymptotic above 100 (~5% higher ceiling at skill 125).
  - Assembly multiplier: `0.75x` floor to `~1.25x` at skill 100, softly
    asymptotic above 100 (~5% higher ceiling at skill 125).
  - Max 1 of any particular Unique-tier material item per recipe.
  - All existing player-owned items (including capstones like Blackrazor) stay
    grandfathered as-is.

## 5. What the User Gets

- One consistent crafting and item-valuation engine across players, mobs,
  shopkeepers, enchanting, and instance loot — no more silent valuation
  clobbering when enchanting affixed gear, and no more drift between instant,
  timed, mob, and shopkeeper craft paths.
- Config-driven asymptotic crafting multiplier curves, single-flow failure
  auto-salvage, 3-grade stackable material quality support, and crafted
  provenance metadata ready for CE-2 through CE-11 to plug into immediately.
- Zero disruption to existing characters, inventories, shops, or legacy recipes
  during the transition.

## 6. Design Outline

### 6.1 Data Model & Single Value Authority (`internal/items`)
- **`MaterialQuality` enum** on `items.Item` (`yaml:"material_quality,omitempty"`):
  - `0 = QualityStandard` (1.00x; zero-value grandfathers all existing items).
  - `1 = QualityPoor` (config-driven, default `0.85x`).
  - `2 = QualityFine` (config-driven, default `1.15x`).
  - Automatic 3-grade stack identity via `stack_identity.go`.
- **Single live-value accessor `Item.EffectiveValue() int`:**
  - If `i.Spec != nil`, returns `i.Spec.Value` (the single source of truth for
    all affixed, crafted, enchanted, and salvaged items).
  - Else returns `round(baseSpec.Value * qualityMult(i.MaterialQuality))`
    (min 1 unless `baseSpec.Worthless`).
  - All consumers (crafting input sum, salvage valuation, shops, enchantments)
    read `EffectiveValue()`, eliminating dual-field drift.
- **`ItemSpec` extensions (`internal/items/itemspec.go`):**
  - Extend existing `MaterialTier int` range from `1–5` to **`1–6`**
    (`1=Common, 2=Uncommon, 3=Good, 4=Rare, 5=VeryRare, 6=Unique`; `0=neutral`).
    `MaterialTierMultiplier` handles 1–6 cleanly.
  - Add `StatBiases map[string]float64` (`yaml:"stat_biases,omitempty"`) to
    carry per-material stat-roll bias weights (e.g. `strength: 1.5`).
- **`CraftedMeta` struct** (`CraftedData *CraftedMeta` on `items.Item`,
  `yaml:"crafted_data,omitempty"`):
  - Holds **provenance only** (never a duplicate gold-value field; live gold
    value lives solely on `Spec.Value`):
    - `CraftStage string` — `"component"`, `"single"`, `"assembly"`, `"capstone"`.
    - `RollMultiplier float64` — achieved contest multiplier (also read by
      CE-9/CE-10/CE-11 for consumable/enchant potency scaling).
    - `BatchSize int` — output quantity of the craft that produced this unit
      (`>= 1`; used by CE-4 salvage to prevent `Output.Quantity > 1` material
      duplication).
    - `WasSalvaged bool` — true if this component was recovered by salvaging a
      finished piece or failed craft.
    - `UsedSalvagedParts bool` — true if any input component had `WasSalvaged == true`
      (feeds CE-5 inspection prose).
    - `Inputs []CraftInputRecord` — consumed input snapshots (`ItemId`, `Name`,
      `ComponentTag`, `Quality`, `Value`, `Quantity`, `StatBiases`, `WasSalvaged`).
  - **Stacking & `SplitCopy()` contract:**
    - `SplitCopy()` deep-copies `CraftedData` (including `Inputs` and
      `StatBiases`) so split copies never share mutable slices/maps.
    - `stack_identity.go` hashes `CraftedData` by **canonical value** (not
      pointer address), and identical units produced in the same batch craft
      (`Output.Quantity > 1`) share identical `Spec` / `CraftedData` values so
      stackable outputs (e.g. arrows, rivets, potions) still stack cleanly while
      distinct rolls stay separate.
- **`SpecBaseline` extension (`internal/items/spec_baseline.go`):**
  - Add `PreEnchantValue int` (`yaml:"pre_enchant_value,omitempty"`) so
    enchant apply/remove preserves affixed and crafted gold values.

### 6.2 Unified Stat-Budget & Valuation Pipeline (`internal/items/affixgen.go`)
- **Continuous, cliff-free budget delta:**
  - Built directly on `CalcLootBudget(gold, scalar) = floor(scalar * sqrt(gold))`:
    - When `finalValue >= baseSpec.Value`:
      `positiveBudget = CalcLootBudget(finalValue, scalar) - CalcLootBudget(baseSpec.Value, scalar)`
      (0 at `finalValue == baseSpec.Value`, rising smoothly with zero jump at
      `delta = 1`).
    - When `finalValue < baseSpec.Value`:
      `negativeBudget = CalcLootBudget(baseSpec.Value, scalar) - CalcLootBudget(finalValue, scalar)`
      (symmetric, continuous from 0).
- **Pure leaf function `ApplyValueStats(baseItem Item, finalValue int, opts ValueStatOptions) Item`:**
  - No crafting policy flags (`RuinOnNegative` lives in `internal/crafting`,
    never in `internal/items`).
  - Dispatches by item class:
    - **Gear** (weapons, armor, shields, jewelry): applies positive affixes
      weighted by `opts.StatBiases` (empty = neutral instance-loot weights), or
      clamped negative affixes respecting hard safety floors
      (`DamageMultiplier >= 0.50`, `SpellDamageMultiplier >= 0.50`,
      mitigations `>= 0`, per-stat penalty floor `-5`).
    - **Consumables & tradeable enchant items** (`Potion`, `Food`, `Drink`,
      scrolls/runes): skips gear affix rolling, stamps `specCopy.Value = finalValue`,
      and leaves potency/duration scaling to CE-9/CE-10/CE-11 via
      `CraftedData.RollMultiplier` and `EffectiveValue()`.
  - Always stamps `specCopy.Value = max(finalValue, 1)` (unless `Worthless`).
  - Existing `GenerateAffixedItem` continues to work identically for instance
    loot and bounty hunters (with CE-2 calibrating exact Crashed Ship numbers).
- **Enchantment valuation fix (`internal/enchantments/enchantments.go`):**
  - On apply: snapshot `PreEnchantValue = item.EffectiveValue()` in
    `SpecBaseline` (if not already set), set `newSpec.Value = PreEnchantValue + enchantValueDelta(enchant, tier)`
    instead of calling `AutoCalculateValue()`.
  - On remove: restore `newSpec.Value = baseline.PreEnchantValue` instead of
    calling `AutoCalculateValue()`.

### 6.3 Unified Crafting Multiplier & Completion Seam (`internal/crafting`)
- **Recipe schema (`internal/crafting/crafting.go`):**
  - Add optional `Stage string` (`yaml:"stage,omitempty"`):
    - `""` — legacy passthrough (preserves existing behavior for unmigrated
      recipes).
    - `"component"` — component multiplier curve (`0.50` floor, `1.50` at skill
      100); sets `Spec.Value = perUnitValue` and stamps `CraftedData`; **does
      not roll gear affixes**.
    - `"single"` — single-stage finished craft; uses **component multiplier
      curve** (`0.50` floor, `1.50` at skill 100), rolls final stats via
      `items.ApplyValueStats`, stamps `CraftedData`.
    - `"assembly"` — multi-component finished craft; uses **assembly multiplier
      curve** (`0.75` floor, `1.25` at skill 100), rolls final stats via
      `items.ApplyValueStats`, stamps `CraftedData`.
    - `"capstone"` — multi-component unique capstone; uses **assembly
      multiplier curve** (`0.75` floor, `1.25` at skill 100) while preserving
      curated capstone fields (`Reserve*Pct`, `PreservesContents`, etc.) on the
      template spec.
    - Any other non-empty value is rejected by `RecipeSpec.Validate()`.
  - **Unique-material limit (belt & suspenders):**
    1. `RecipeSpec.Validate()` rejects any recipe requiring `Quantity > 1` of a
       Unique-tier (`MaterialTier == 6`) ingredient or listing the same Unique
       item twice.
    2. Craft-time selection (`SelectIngredients` / `CompleteCraft`) rejects any
       consumed set containing `> 1` unit of the same `MaterialTier == 6`
       `ItemId` (closing category-tag bypasses).
- **Asymptotic ceiling curve `SkillCeiling(skill int, at100, gainAt125 float64) float64`:**
  - Smooth, strictly increasing, bounded function calibrated so:
    - `skill == 100` -> exact `at100` (`1.50` component/single, `1.25` assembly/capstone).
    - `skill == 125` -> `at100 * (1 + gainAt125)` (~5% gain: `1.575` / `1.3125`).
    - `skill > 125` -> smoothly approaches a finite asymptote (`at100 * (1 + 2*gainAt125)` or configured ceiling) so unbounded skill never breaks the economy.
    - `skill < 100` -> smoothly interpolates down toward `1.0x`.
- **Outcome resolver `ResolveCraftOutcome(stage, skill, contestResult, totalInputValue, baseOutputValue, outputQty) CraftOutcome`:**
  - Maps `RunCraftContest` margin `z` (centered at `0.0` for break-even) onto
    an unclamped curve:
    - `z >= 0`: rises smoothly from `1.0` toward `SkillCeiling(skill)` using
      config knob `CraftMarginGainSlope`.
    - `z < 0`: drops smoothly from `1.0` toward `0.0` using config knob
      `CraftMarginLossSlope`, so poor rolls **genuinely fall below** the stage
      floor (`0.50` component/single, `0.75` assembly/capstone) and trigger
      `Failed = true`.
  - Computes total rolled value `totalRolled = round(totalInputValue * mult)`
    and **per-unit value** `perUnitValue = max(round(totalRolled / outputQty), 1)`
    (preventing `Output.Quantity > 1` gold/stat multiplication).
  - Policy check: if `CraftRuinBelowBaseValue` is enabled (config knob, default
    `false`) and `perUnitValue < baseOutputValue`, routes to `Failed = true`
    (auto-salvage) instead of emitting a negative-stat item.
- **In-flow auto-salvage on failed craft (`SalvageFailedCraft`):**
  - Reuses `RunSalvageContest` / shared salvage recovery primitives with
    explicit config knobs (`CraftFailSalvageRecoveryChance`,
    `CraftFailComponentValueDecay`).
  - Surviving components get `Spec.Value = max(round(prevValue * decay), 1)`
    and `CraftedData.WasSalvaged = true`.
  - Surviving raw materials return at their `MaterialQuality` (or stepped down
    one grade when configured).
  - Returns surviving items so the caller emits one combined narration block
    (failure + recovered parts).
- **Pure shared completion entry point `CompleteCraft(req CraftCompletionRequest) CraftCompletionResult`:**
  - Lives in `internal/crafting` (no `actions`/`users`/`rooms` imports).
  - Wired into all 4 completion sites:
    1. Player instant (`actions/craft.go` + `usercommands/craft.go`): preserves
       no-contest legacy instant behavior when `Stage == ""` and `TimeRounds <= 0`;
       routes staged recipes through `CompleteCraft`.
    2. Player timed (`hooks/NewRound_UserRoundTick.go`): routes through
       `CompleteCraft`; preserves `BottleMultiplier` on legacy & staged alchemy;
       honors `Output.Quantity`.
    3. Mob timed (`hooks/NewRound_MobRoundTick.go`): routes through
       `CompleteCraft`; stamps `CraftSkill`/`MakerName`/`CraftedRound`
       consistently and honors `Output.Quantity`.
    4. Shopkeeper autonomous (`mobs/crafter.go`): routes through
       `CompleteCraft`; legacy recipes (`Stage == ""`) keep stocking template
       `ItemId`, while staged recipes (`Stage != ""`) stock produced instances
       in `ShopInventory.AffixedStock`.

### 6.4 Config Hygiene (`internal/configs`, `_datafiles/config.yaml`)
- Explicitly surface in `_datafiles/config.yaml`: `LootBudgetScalar` (7.0),
  `GoldPerAffixPoint` (3.0), `BountyHunterGearGoldDivisor` (5).
- Add explicit balance knobs (Go defaults + `_datafiles/config.yaml`) for:
  - `MaterialQualityPoorMult` (`0.85`), `MaterialQualityFineMult` (`1.15`).
  - `CraftComponentFloor` (`0.50`), `CraftComponentCeiling100` (`1.50`),
    `CraftComponentGain125` (`0.05`).
  - `CraftAssemblyFloor` (`0.75`), `CraftAssemblyCeiling100` (`1.25`),
    `CraftAssemblyGain125` (`0.05`).
  - `CraftMarginGainSlope`, `CraftMarginLossSlope`.
  - `CraftRuinBelowBaseValue` (`false`).
  - `CraftFailSalvageRecoveryChance` (`0.35`), `CraftFailComponentValueDecay` (`0.75`).
  - `CraftMinDamageMultiplier` (`0.50`), `CraftMinSpellDamageMultiplier` (`0.50`),
    `CraftMaxStatPenalty` (`-5`).
  - `EnchantValueBonusPerTier` (config knob replacing `AutoCalculateValue()`).
- Remove the 7 retired dead crafting/salvage knobs after verifying zero callers.

## 7. Agent Post-Brainstorm Decisions

- Surfaced `LootBudgetScalar`, `GoldPerAffixPoint`, and
  `BountyHunterGearGoldDivisor` in `_datafiles/config.yaml` and removed 7
  retired dead knobs discovered during audit.
- Included the `internal/enchantments` `AutoCalculateValue()` valuation fix in
  CE-1 via `SpecBaseline.PreEnchantValue`.
- Incorporated Council of Skeptics BAR (`rev_e7f33b1677c8d8104657e76a6a4c8f0e`)
  fixes: per-unit value division & `BatchSize` for `Output.Quantity > 1`,
  cliff-free `CalcLootBudget(final) - CalcLootBudget(base)` delta budget,
  single live-value authority `Item.EffectiveValue()` (dropping duplicate
  `CraftedMeta.CraftedValue`), moving `CraftRuinBelowBaseValue` policy out of
  leaf `internal/items` into `internal/crafting`, reachable below-floor
  contest-margin mapping, explicit `Stage` contract for all 5 variants,
  `WasSalvaged` on `CraftedMeta`, value-hashed `CraftedData` stacking +
  `SplitCopy()` deep-copy, item-class dispatch seam for consumables/enchanting,
  and explicit `mobs/crafter.go` staged-item stocking via `AffixedStock`.

## 8. Scope / Out of Scope

- **In scope (CE-1):**
  - `MaterialQuality`, `Item.EffectiveValue()`, `ItemSpec.MaterialTier` (1–6)
    & `StatBiases`, `CraftedMeta` (provenance + `BatchSize` + `WasSalvaged`),
    `SpecBaseline.PreEnchantValue`, `SplitCopy()` deep-copy, and value-hashed
    stacking in `internal/items`.
  - Continuous `ApplyValueStats` (positive stat-biased + clamped negative +
    consumable/enchant class dispatch) in `internal/items/affixgen.go` +
    `internal/enchantments` valuation preservation fix.
  - `RecipeSpec.Stage`, Unique-tier validation (load-time + craft-time),
    asymptotic `SkillCeiling`, `ResolveCraftOutcome`, `SalvageFailedCraft`, and
    pure `CompleteCraft` wired into all 4 craft completion sites.
  - All new balance knobs in `internal/configs` + `_datafiles/config.yaml`,
    explicit surfacing of affixgen knobs, and removal of 7 retired dead knobs.
- **Out of scope (deferred to later slices):**
  - Tuning Crashed Ship / instanced zone loot tables (CE-2).
  - Authoring the 6-tier material catalog, gathering/foraging drops, and
    gathering-skill refining commands (CE-3).
  - Full finished->component->material `salvage` command UX & decay tuning (CE-4).
  - Dynamic item/component naming prose & `look` display formatting (CE-5).
  - Converting discipline recipes from material-specific to generic (CE-6..CE-11).
  - Monte Carlo economy balance simulation (CE-12).

## 9. Testing & Guards (Belt and Suspenders)

- **Compile-time & architecture guards:**
  - Package dependency guard: `internal/items` imports none of `crafting`,
    `enchantments`, `shops`, `rooms`, `actions`.
  - Guard test verifying `internal/enchantments` never calls
    `AutoCalculateValue()`.
  - Guard test verifying every new crafting/valuation/affixgen balance knob is
    explicitly present in `_datafiles/config.yaml`.
  - Dual Unique-material guards: recipe `Validate()` rejects >1 Unique material
    AND craft-time ingredient selection rejects >1 unit of any `MaterialTier == 6`
    item.
  - Recipe `Validate()` rejects unknown `Stage` strings.
- **Unit & integration tests:**
  - `MaterialQuality` stacking & `EffectiveValue()` tests (`poor`/`standard`/`fine`
    group separately, zero-value grandfathers existing items).
  - `CraftedMeta` YAML round-trip, `SplitCopy()` deep-copy isolation, and
    batch-craft stackability tests.
  - Asymptotic `SkillCeiling` & `ResolveCraftOutcome` tests: monotonic with
    skill, exact skill-100 anchor (`1.50` / `1.25`), ~5% gain at skill 125,
    bounded asymptote at skill 500+, negative contest margins genuinely hitting
    `< floor` failure and triggering auto-salvage.
  - `Output.Quantity > 1` batch tests: per-unit value is divided by `Quantity`
    (no gold/stat multiplication) and `BatchSize` is stamped on `CraftedMeta`.
  - `ApplyValueStats` tests: cliff-free continuity around `finalValue == baseSpec.Value`,
    material `StatBiases` shift positive roll distribution, negative shortfall
    respects all safety clamps, consumables/scrolls skip gear affixes while
    stamping `Spec.Value`, and instance loot (`GenerateAffixedItem`) invariants
    hold.
  - Enchantment apply/remove test proving `AffixValue` and crafted `Spec.Value`
    are preserved across apply + remove.
  - `CompleteCraft` integration tests across all 4 call sites (player instant,
    player timed with `BottleMultiplier`, mob timed, shopkeeper `AffixedStock`)
    plus failed-craft auto-salvage (verifying value decay + `WasSalvaged = true`
    on recovered components).
  - Full regression pass over existing legacy recipes (`Stage == ""`).

## 10. Definition of Done

- [ ] A single unified valuation (`Item.EffectiveValue()`) and cliff-free
      stat-budget pipeline (`ApplyValueStats`) in `internal/items` serves both
      instance loot and crafted items, with material stat-bias weights, clamped
      negative-stat handling, and non-gear scaling hooks.
- [ ] Enchanting an affixed or crafted item preserves its rolled value on both
      apply and remove via `SpecBaseline.PreEnchantValue` instead of resetting
      it via `AutoCalculateValue()`.
- [ ] All 4 craft completion paths route through one pure `CompleteCraft` seam
      using contest-backed asymptotic multiplier curves (`0.5x–1.5x` component/
      single, `0.75x–1.25x` assembly/capstone, ~5% gain 100->125), per-unit
      batch value division, reachable below-floor auto-salvage with component
      decay/wear, and preserved `BottleMultiplier`.
- [ ] `MaterialQuality` (3 stackable grades) and `CraftedData` provenance
      round-trip cleanly through YAML persistence, `SplitCopy()`, and
      `stack_identity.go` without altering any existing grandfathered item.
- [ ] The max-1-Unique-material rule is enforced at both recipe load/validation
      time and craft execution time.
- [ ] All crafting, valuation, salvage-failure, and affixgen knobs are
      explicitly configured in `_datafiles/config.yaml`, and the 7 retired dead
      knobs are removed.
