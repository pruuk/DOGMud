# Crafting Package Context

## Overview

The `internal/crafting` package implements the data-driven recipe and
crafting framework (Stage 13.1), the corpse-salvage lookup table
(cooking supply chain, chunk 5.4), and the enchanting-mat salvage
mapping (enchanting supply chain, chunk 5.4). It is a pure-logic
package: it owns no persistent state and emits no side effects —
callers in `internal/usercommands/` and `internal/hooks/` drive the
actual item transfers and player messaging.

Three distinct systems live here:

1. **Recipe crafting** — players and NPC crafters combine tagged
   ingredients at optional stations to produce output items.
2. **Corpse salvage** — salvaging a mob corpse yields materials
   determined by the mob's group membership (rodent → wild-hare-meat,
   raw-hide, leather-strip; animal → raw-meat, raw-hide, leather-strip,
   sinew; humanoid → cloth-strip, leather-strip).
3. **Enchant salvage mapping** — salvaging a spoiled/decayed potion
   yields enchanting materials; the tier of materials is keyed by the
   source potion's alchemy-recipe `skill_minimum`.

The corpse-salvage system feeds the cooking supply chain: foragers
salvage animal/rodent corpses, the yielded meat flows into forager
lockboxes, and `BackfillVendorFromChests` (in `internal/forager/`)
drains those chests into cook-vendor stock.

## Key Components

### Core Files

- **crafting.go** — `RecipeSpec` struct + `fileloader.Loadable`
  implementation (including `Stage` constants `StageLegacy` / `StageComponent`
  / `StageSingle` / `StageAssembly` / `StageCapstone`, stage validation, and
  load-time/craft-time Unique-tier material deduplication); `LoadRecipeFiles`,
  `GetRecipe`, `GetAllForSkill`, `IsCraftableComponent`, ingredient/output
  access helpers, and the unified constrained slot solver
  (`solveIngredientSlots`, `matchIngredientSlots`).
- **selection.go** — CE-6b Stage 1 constrained slot selection and interactive
  option enumeration: `IngredientChoiceKey` (`ChoiceKeyForItem`, `IsZero`,
  `Matches`, `Encode`, `DecodeChoiceKey`), `SlotOption`, `TotalRecipeUnits`,
  `SlotMetaForOrigPos`, `RecipeHasMaterialCategory`, `EnumerateSlotOptions`,
  `HasIngredientsWithChoices`, `HasIngredientsWithStorageAndChoices`,
  `SelectIngredientsWithChoices`, `ConsumeIngredientsWithChoices`,
  `PlanStoragePullWithChoices`, `CheckOwnComponentsWithChoices`, and
  `CheckOwnComponentsWithStorage`.
- **selection_test.go** — unit tests for `IngredientChoiceKey` round-trip and
  `ItemUuid` disambiguation, `slot.origPos` indexing under MRV reordering,
  dead-end pruning / max-1 Unique cap / `RequireOwnComponents` in
  `EnumerateSlotOptions`, chosen-item storage pull, non-mutating failure in
  `ConsumeIngredientsWithChoices`, `CheckOwnComponentsWithStorage`, and prefix
  `HasIngredientsWithStorageAndChoices`.
- **outcome.go** — CE-1 Stage 4 / CE-4 asymptotic multiplier curves & unified
  salvage core: `CraftOutcome`, `SkillCeiling`, `MultiplierFromMargin`,
  `ResolveCraftOutcome`, `ValidateConsumedUniqueMaterials`,
  `SalvageInputsParams`, `SalvageInputsWith`, `SalvageInputs`,
  `SalvageFailedCraft`, `ReconstructCraftInputs`, `SalvageCraftedItem`.
- **complete.go** — CE-1 Stage 5 / CE-5 Stage 3 pure shared completion seam:
  `CraftCompletionRequest`, `CraftCompletionResult`, `AggregateStatBiases`,
  `CompleteCraft` (wiring `DynamicCraftName` for regular staged crafts and
  always-on `ShouldStampMakerName`), and `FormatCraftFailureWithSalvage`.
- **naming.go** — CE-5 Stage 3 pure dynamic naming helper:
  `DynamicCraftName(baseSpec, stage, inputs)` reusing `items.MaterialRootName`
  to build `<PrimaryMaterial> <BaseName>` names without quality prefixes or
  doubled leading material words while leaving `StageCapstone` and
  `StageLegacy` untouched.
- **naming_test.go** — unit tests for `DynamicCraftName` (component, single,
  assembly, 3-stage nested chain, Value/MaterialTier/first-declared
  tie-breaking, utilitarian skipping + utilitarian-only fallback, nil-template
  fallback, no doubled prefix, capstone/legacy empty return).
- **complete_test.go** — unit tests for `CompleteCraft` (legacy pass/fail,
  staged `"component"` / `"single"` / `"assembly"` / `"capstone"`,
  `AggregateStatBiases` value-weighted averaging + nested component inputs,
  3-stage provenance with depth-2 preservation and depth-3 truncation,
  failed-craft auto-salvage, and duplicate Unique-material error).
- **outcome_test.go** — unit tests for stage validation, dual Unique-material
  guards, asymptotic `SkillCeiling`, `ResolveCraftOutcome`, `SalvageInputsWith`,
  `ReconstructCraftInputs`, and multi-hop `SalvageCraftedItem`.
- **package_boundary_guard_test.go** — `go/parser` import guard ensuring
  `internal/crafting` never imports `actions`, `characters`, `itemvalue`,
  `mobs`, `rooms`, `shops`, `users`, or `hooks`.
- **validation.go** — `ValidateRecipe` checks ingredient tags against
  the item registry; called at load time and by integration tests.
- **difficulty.go** — the craft/salvage CONTEST (U10b-1b): `CraftScore`,
  `CraftDifficulty`, `CraftPrimaryStat`, `DearestMaterialTier`,
  `SalvageDifficulty`, `FallbackSalvageDifficulty`, and the two floor
  seams `RunCraftContest` / `RunSalvageContest`.
- **quality.go** — CE-3 Stage 3a gathering/refining quality roller:
  `NormalizeContestMargin` (shared with `outcome.go`) and
  `RollMaterialQuality` (maps normalized contest margin + optional
  `RefineInputQualityNudge` onto `QualityPoor` / `QualityStandard` /
  `QualityFine` via `GatherPoorMarginThreshold` and
  `GatherFineMarginThreshold`).
- **quality_test.go** — unit tests for `NormalizeContestMargin` and
  `RollMaterialQuality` (with and without input nudge).
- **salvage.go** — `CalcSalvageRounds` (duration from ingredient gold
  value), `RollSalvageReturns` / `RollSalvageReturnsFromSpec` /
  `RollSalvageReturnsWithMargins` + `SalvageRecoveredUnit` (per-unit
  CONTEST over an ingredient list, with normalized margins for corpse
  quality stamping), and CE-4 crafted-item helpers `IsSalvageableCraftedItem`,
  `SalvageDifficultyForItem`, `SalvageTotalGoldValue`.
- **corpse_salvage.go** — static `corpseSalvageTable` + public
  `LookupCorpseSalvage(groups []string) []items.SalvageReturn`.
- **enchant_salvage_map.go** — `EnchantSalvageYield` /
  `EnchantSalvageYieldWith`; tiered potion→enchanting-mat mapping
  keyed by recipe `skill_minimum` (see below).
- **crafting_test.go** — recipe-load + GetRecipe unit tests.
- **salvage_test.go** — CalcSalvageRounds / RollSalvageReturns unit tests.
- **difficulty_test.go** — the anchor, the mastery curve against the
  spec's table, tier determinism, and the SkillWeight/CraftSkillMinWeight
  coupling guard.
- **corpse_salvage_test.go** — LookupCorpseSalvage unit tests
  covering each table entry + no-match + first-entry-wins ordering.
- **enchant_salvage_map_test.go** — `EnchantSalvageYieldWith` table-
  driven tests covering each band boundary, roll hits/misses, the
  band-4 all-miss binding-paste floor, and the `qtyBonus` path.
- **validation_test.go** — ValidateRecipe unit tests.
- **integration_crafting_test.go** — end-to-end recipe-load
  integration test (loads YAML from disk).
- **test_main_test.go** — test-binary setup (data-file path
  initialization).

## Key Functions

### Recipe Crafting

- **`LoadRecipes(dir string) error`** — walks `dir` recursively,
  loads all `*.yaml` recipe files, validates each, populates the
  in-process registry. Called from `main.go` at startup.
- **`GetRecipe(id string) (*RecipeSpec, bool)`** — look up a recipe
  by its string id.
- **`GetAllForSkill(skill string) []*RecipeSpec`**: return all
  recipes belonging to a skill tag (e.g., `"cooking"`), sorted by
  name for stable UI ordering.
- **`IsIngredientForSkill(item items.Item, skill string) bool`**: whether
  the item's component tag is an ingredient of any recipe of that skill
  (`componentTagOf`, as `HasIngredients` matches). `eat` asks it for
  `cooking`, so raw meat says "Cook it first." instead of a bare refusal.

#### The three ingredient questions, and which one to ask

All three share one unified bounded slot matcher (`matchIngredientSlots`,
backed by `solveIngredientSlots` and `itemMatchesIngredient`) and answer in
recipe order, so they never disagree about WHICH slot is short. Each
`RecipeIngredient` sets exclusively one of `ItemTag` or `MaterialCategory`
(validated against `items.ValidMaterialCategory` in `RecipeSpec.Validate()`),
with `Label()` returning whichever is set.

`matchIngredientSlots` enforces four invariants:
1. **Carried-only fast path:** Always tries carried pools (`component bag ->
   backpack`) alone first; only appends `storage` (respecting
   `RequireOwnComponents`) when carried pools cannot satisfy the full recipe.
2. **Exact-tag priority & MRV ordering:** Evaluates `ItemTag` slots before
   `MaterialCategory` slots, ordered by fewest matching candidates first, with
   a hard `maxBacktrackSteps = 4096` search bound.
3. **Cheapest-first ordering:** Candidates are sorted by
   `items.CompareCheapestMaterial` (consuming `Poor` before `Standard` before
   `Fine`, lowest tier first).
4. **Runtime max-1 Unique cap:** At most **1** unit of any particular
   `MaterialTierUnique` (tier 6) `ItemId` is permitted per recipe across and
   within all slots (matching `RecipeSpec.Validate` and
   `ValidateConsumedUniqueMaterials`).

- **`HasIngredients(inv, componentInv, recipe) (bool, string)`** counts
  only what the actor CARRIES. This is what `actions.InitiateCraft` asks,
  and it has to be: `InitiateCraft` is shared with mobs, which have no
  storage. Its `MissingTag` is therefore a carried-only answer and must not
  be printed to a player as-is.
- **`PlanStoragePull(recipe, inv, componentInv, storage, crafterName) ([]items.Item, bool)`**
  gives the exact storage items to pull, and whether pulling them makes the
  recipe craftable. **All-or-nothing by owner ruling**: if storage cannot
  cover the whole shortfall it returns `(nil, false)` and nothing moves,
  including the part it could have covered. Do not change that.
- **`HasIngredientsWithStorage(inv, componentInv, storage, recipe, crafterName) (bool, string)`**
  is `HasIngredients` with storage counted too, returning the first ingredient
  label in RECIPE order that neither the actor nor storage can supply. 🐛
  **Every player-facing "you are missing X" must come from this one.** `craft
  setting` shipped to prod saying "You are missing: copper-wire." to a
  player with 39 in the bank, because the all-or-nothing pull moved nothing
  and the refusal fell back to the carried-only answer, whose first short
  tag was the one they had. Player command paths recompute with it in
  `internal/usercommands/craft.go` (`storageAwareMissingTag`,
  `recipeStatus`), which is where `user.ItemStorage` is known.

`planAgainstStorage` delegates directly to `matchIngredientSlots` for both
`PlanStoragePull` and `HasIngredientsWithStorage`, so shortfall and selection
never drift.

**Own components and storage (owner 2026-12-10).** Exported
`IsCraftableComponent(item items.Item) bool` is the single predicate deciding
whether an item is a crafted sub-assembly subject to `RequireOwnComponents`:
`item.GetSpec().IsComponent` AND any of `isCraftableComponentTag`,
`GetRecipeByOutputItemId(item.ItemId) != nil`, or `item.CraftedData != nil`
(bulk materials and drop/forage reagents are exempt). Both
`isForeignCraftedComponent(item, crafterName)` and
`internal/shops/ingredient_lookup.go` call `IsCraftableComponent`. For a
recipe with `RequireOwnComponents`, `planAgainstStorage` skips a STORAGE item
that `isForeignCraftedComponent(item, crafterName)` reports (made by someone
other than the crafter). So the pull takes the crafter's own, or reports the
part as missing. `CheckOwnComponents` asks the same function, so the rule
lives in one place. The pack and the component bag are counted as before: a
foreign part carried there still counts toward the plan, and
`CheckOwnComponents` refuses the craft over it. Callers pass the character's
name, the same value they pass to `CheckOwnComponents`.
Tested by `crafting_storage_own_components_test.go`.

**Constrained slot selection & option enumeration (CE-6b Stage 1, `selection.go`).**
`solveIngredientSlots` accepts optional `constraints []IngredientChoiceKey`
indexed strictly by `slot.origPos` (original recipe unit-slot order, never
post-MRV `slotIdx`), supporting both prefix and full choice slices.
`IngredientChoiceKey` collapses homogeneous materials (`CraftedData == nil &&
Spec == nil`, `ItemUuid == ""`) and disambiguates crafted/affixed items by
`ItemUuid`. `EnumerateSlotOptions` enumerates only non-dead-end options for a
slot (verifying suffix satisfiability, max-1 Unique cap, and
`RequireOwnComponents` across carried + storage) and subtracts already-committed
`priorChoices` from `CarriedCount`/`StorageCount`. All zero-choice helpers
(`HasIngredients`, `SelectIngredients`, `ConsumeIngredients`,
`PlanStoragePull`, `HasIngredientsWithStorage`) delegate through the `*WithChoices`
APIs with `nil` constraints.

### Staged Outcome Curves & Failed-Craft Auto-Salvage (CE-1 Stage 4)

- **Recipe stages (`crafting.go`):** `RecipeSpec.Stage` accepts `StageLegacy`
  (`""`), `StageComponent` (`"component"`), `StageSingle` (`"single"`),
  `StageAssembly` (`"assembly"`), and `StageCapstone` (`"capstone"`).
  `RecipeSpec.Validate()` rejects any other value.
- **Dual Unique-material guards:** at most one unit of any particular
  Unique-tier (`items.MaterialTierUnique == 6`) item is allowed per craft:
  1. `RecipeSpec.Validate()` rejects `Quantity > 1` on a Unique-tier tag or
     two slots resolving to the same Unique `ItemId`.
  2. `SelectIngredients` / `SelectIngredientsWithChoices` and `HasIngredients`
     never pick or count more than 1 unit of the same Unique `ItemId` even under
     a broad category tag.
  3. `ValidateConsumedUniqueMaterials(consumed []items.Item)` rejects any
     consumed slice containing `> 1` unit of the same Unique `ItemId`.
- **`SkillCeiling(skill int, at100, gain125 float64) float64`** — monotonic
  ceiling curve: ramps smoothly from `1.0` to `at100` below skill 100, lands
  at exact `at100` at skill 100, exact `at100*(1+gain125)` at skill 125, and
  approaches `at100*(1+2*gain125)` asymptotically above 125.
- **`MultiplierFromMargin(margin, ceiling, gainSlope, lossSlope float64) float64`**
  — unclamped curve centered at `1.0` for break-even margin `0`; rises toward
  `ceiling` for `margin >= 0` and decays toward `0` for `margin < 0` so poor
  rolls genuinely fall below stage floors.
- **`ResolveCraftOutcome(stage, skill, contestResult, totalInputValue, baseOutputValue, outputQty) CraftOutcome`**
  — normalizes `contestResult.Margin` by `AttackRoll.StdDev * math.Sqrt2`
  (falling back to raw `Margin` when `StdDev <= 0`), applies the stage curve
  (`CraftComponent*` vs `CraftAssembly*`), clamps `outputQty < 1` to `1`,
  computes `PerUnitValue = max(round(TotalValue / outputQty), 1)`, and marks
  `Failed` when `Multiplier < Floor` or (`CraftRuinBelowBaseValue` and
  `PerUnitValue < baseOutputValue`).
- **`SalvageInputsWith` / `SalvageInputs` / `SalvageFailedCraft` / `ReconstructCraftInputs` / `SalvageCraftedItem`** (CE-4 unified salvage core) —
  single salvage engine shared by failed-craft auto-salvage and manual
  salvaging of staged crafted items:
  - When `SalvageInputsParams.UseContest` is true, every unit must win
    `RunSalvageContest(SalvageScore, SalvageDiff)` (never bypassed when
    `SalvageScore == 0`).
  - Crafted components (`CraftedData != nil`) must also pass
    `roll() < ComponentRecoveryChance` (`CraftFailSalvageRecoveryChance`);
    survivors get a cloned `Spec` with
    `Value = max(round(EffectiveValue * ComponentValueDecay), 1)` and
    `CraftedData.WasSalvaged = true`.
  - Raw/refined materials (`CraftedData == nil`) roll directly against
    `MaterialRetainChance` / `MaterialDowngradeChance` / complement brick
    (no `ComponentRecoveryChance` cap); downgrading `QualityPoor` bricks it.
  - `ReconstructCraftInputs` expands `CraftedMeta.Inputs` (`max(Quantity, 1)`
    units) back into concrete `items.Item` values (preserving `Name`,
    `StatBiases`, `MakerName`, `CraftStage`, `SubInputs`, and pre-CE-4
    component fallback), and `SalvageCraftedItem` feeds them into
    `SalvageInputs`.

### Pure Completion Seam (CE-1 Stage 5)

- **`CompleteCraft(req CraftCompletionRequest) (CraftCompletionResult, error)`**
  — single pure completion entry point wired into all 4 crafting call sites
  (`actions/craft.go` + `usercommands/craft.go`,
  `hooks/NewRound_UserRoundTick.go`, `hooks/NewRound_MobRoundTick.go`, and
  `mobs/crafter.go`). Enforces `ValidateConsumedUniqueMaterials`, clamps
  `Output.Quantity < 1` to `1`, propagates max `BottleAgingMultiplier` from
  consumed bottles, and stamps `CraftSkill`, `CraftedRound`,
  `BottleMultiplier`, and conditional `MakerName`.
  - Legacy (`Stage == ""`): `HasContest == false` succeeds unconditionally
    (legacy instant); `HasContest && !ContestResult.Success` fails with no
    salvage; no `CraftedData` mutation.
  - Staged `"component"`: stamps `Spec.Value = PerUnitValue`, dynamic name via
    `DynamicCraftName`, and `CraftedData` without rolling gear affixes.
  - Staged `"single"` / `"assembly"` / `"capstone"`: aggregates material
    `StatBiases` via `AggregateStatBiases` (value-weighted average across raw
    materials and nested component `CraftedData.Inputs`), rolls final stats via
    `items.ApplyValueStats` (passing config clamp knobs in `ValueStatOptions`),
    applies `DynamicCraftName` on `"single"` and `"assembly"` (clearing literal
    non-`:` `DisplayName` while preserving `:colorpattern` and keeping
    `NameSimple` as the base template noun), and preserves curated template
    fields/names on capstones.
  - **Maker's marks (`ShouldStampMakerName`):** stamps `MakerName` at all
    skill levels for gear, consumables, and `IsComponent` objects (leaving
    only ordinary non-component `Object` items unstamped).
  - Failed staged craft: returns `Succeeded: false, Salvaged: [...]` from
    `SalvageFailedCraft` in one call.
- **`FormatCraftFailureWithSalvage(failureLine, salvaged)`** — builds a single
  combined failure + auto-salvage narration line when `len(salvaged) > 0`.

### Salvage Math

🔴 **`CalcSalvageChance` and `CalcSuccessChance` were DELETED by U10b-1b.**
Craft and salvage are contests now, not flat percentages. The knobs that
fed them (`SalvageMinChance`, `SalvageMaxChance`, `SalvageSoftCap`,
`CraftingBaseSuccessChance`, `CraftingSkillBonusPerLevel`,
`CraftingMin/MaxSuccessChance`) still exist in config and are still
validated, but **decide nothing** — do not pin them in a test expecting
an outcome.

- **`CraftScore(stat, skillLevel)`** — `stat + skill × SkillWeight`, the
  standard composition. `stat` is the DISCIPLINE'S primary, which varies:
  blacksmithing STRENGTH, alchemy/cooking/enchanting PERCEPTION,
  tailoring/jewelcrafting DEXTERITY. Use `CraftPrimaryStat(recipe)`.
- **`CraftDifficulty(skillMinimum, materialTierMult)`** —
  `(CraftBaseDifficulty + skillMinimum × CraftSkillMinWeight) × tierMult`.
  ⚠️ The 50/50 anchor holds only while `SkillWeight == CraftSkillMinWeight`;
  there is a guard test for that coupling.
- **`DearestMaterialTier(consumed []items.Item)`** — max `MaterialTier`
  over the CONCRETE items being spent. 🔴 Never resolve by
  `component_tag`: `items.FindSpecByComponentTag` iterates a Go map and
  four items share the tag `bottle`.
- **`SelectIngredients(inv, componentInv, recipe)`** (crafting.go) — the
  items `ConsumeIngredients` would take, in the same order (component bag
  first). That ordering IS the bottle tiebreak.
- **`RunCraftContest` / `RunSalvageContest`** — the ONLY readers of
  `CraftFloor` / `SalvageFloor`. Call these, never `contest.RunWithFloors`
  directly, so a site cannot be handed the wrong floor. `SalvageFloor`
  ships at 0.15 in `_datafiles/config.yaml`, matching its Go default
  (`config.balance.shops.go`'s validator self-heals any `<= 0` value back
  to 0.15). This is the ONE knob that actually tunes salvage's mercy
  band today; see the Gotchas section below for the three that do not.
- **`SalvageDifficulty(itemId, tierMult)`** — the item's own craft
  difficulty, read from the recipe that PRODUCED the item being taken
  apart (`GetRecipeByOutputItemId`); `ok=false` when it has no recipe.
  The live caller (`actions.salvageItem`) always passes `tierMult=1.0`
  (neutral), deliberately: the material tier would have to come from the
  recipe's own ingredients, which do not exist yet at salvage time.
- **`FallbackSalvageDifficulty()`**: prices something with no recipe at
  all, a corpse, or an item carrying `salvage_returns`. Returns
  `CraftBaseDifficulty` untouched. Deliberately untuned; the corpse path
  is the only one that is reachable today (see `SalvageReturns` gotcha
  below).
- **`IsSalvageableCraftedItem(it)`** — single predicate reporting whether
  `it.CraftedData != nil && len(it.CraftedData.Inputs) > 0`.
- **`SalvageDifficultyForItem(it)`** — resolves craft-matched salvage
  difficulty for `it`: traverses `CraftedData.Inputs` and `SubInputs`
  recursively for max `MaterialTier` (`items.MaterialTierMultiplier`) when
  `CraftedData` has inputs, uses neutral `1.0` for legacy items, and falls back
  to `FallbackSalvageDifficulty()` when no recipe produces `it.ItemId`.
- **`SalvageTotalGoldValue(it, isSpoiledPotion)`** — gold value for
  `CalcSalvageRounds`: `1` for spoiled potions, `max(it.EffectiveValue(), 1)`
  for `IsSalvageableCraftedItem`, else legacy recipe ingredient sum or
  `SalvageReturns` sum.
- **`CalcSalvageRounds(totalGoldValue, goldPerRound, maxRounds)`** —
  duration = `max(1, min(maxRounds, goldValue / goldPerRound))`.
- **`RollSalvageReturns(ingredients, score, difficulty)`** /
  **`RollSalvageReturnsFromSpec(returns, score, difficulty)`** /
  **`RollSalvageReturnsWithMargins(returns, score, difficulty)`** — one
  `RunSalvageContest` per unit of every ingredient (or every tagged
  `SalvageReturn`); returns only recovered items. `RollSalvageReturnsWithMargins`
  returns per-unit `SalvageRecoveredUnit{ItemTag, NormMargin}` using
  `NormalizeContestMargin`, and `RollSalvageReturnsFromSpec` delegates to it
  so `salvageCorpse` can stamp material quality per recovered unit without
  polluting shared `storeRecovered`.

**How a salvage actually resolves (`internal/actions/salvage.go`).**
`usercommands.Salvage` (player `salvage <item>` command) starts a
multi-round `activity.Salvaging` state and resolves the roll on the final
tick by calling `actions.Salvage(actor, opts)`, the single entry point
both the player path and mob idle-salvage paths share. It composes the
salvager's SCORE once, up front: `CraftScore(perception,
salvageSkillLevel)` (salvage's primary stat is perception, per
`skills.SkillPrimaryStats`), scaled by the Provident Hands mutation via
`salvageScoreWithMutations`. It then dispatches to `salvageItem` (by
item UUID) or `salvageCorpse` (room corpse), each of which resolves its
own DIFFICULTY (`SalvageDifficulty` for a recipe-backed item,
`FallbackSalvageDifficulty` for a corpse or a `salvage_returns` item) and
rolls `RunSalvageContest(score, difficulty)` once per unit via
`RollSalvageReturns` / `RollSalvageReturnsFromSpec`. `storeRecovered`
then creates and stores whatever came back. A spoiled or declining
potion is a separate branch entirely: it skips the contest and calls
`EnchantSalvageYield` instead (see Enchant Salvage Mapping below).

### Enchant Salvage Mapping

- **`EnchantSalvageYieldWith(skillMin int, roll func() float64, qtyBonus int, b EnchantSalvageBands) []RecipeIngredient`**
  — pure, testable core. Maps a potion's recipe `skill_minimum` to a
  slice of `RecipeIngredient` (item tags + quantities) using four
  bands:

  | Band | `skillMin` threshold | Guaranteed output | Possible extras |
  |------|----------------------|-------------------|-----------------|
  | 1    | < `Band2Min` (10)    | binding-paste ×(1+bonus) | — |
  | 2    | ≥ 10                 | binding-paste ×(1+bonus) | chrysalis-setting (25%) |
  | 3    | ≥ 18                 | binding-paste ×(1+bonus) | chrysalis-setting (35%), mutation-catalyst (12%) |
  | 4    | ≥ 28                 | binding-paste fallback if all miss | mutation-catalyst (40%), chrysalis-setting (30%), chrysalis-core (8%) |

  Band 4 rolls each rare mat independently; if every roll misses the
  function still returns one binding-paste (the guaranteed floor).
  `qtyBonus` (0+) increases the binding-paste quantity in bands 1-3;
  pass 0 when the NPC decay path calls it, non-zero for a skilled
  player salvage bonus.

- **`EnchantSalvageYield(potionItemId int, roll func() float64, qtyBonus int) []RecipeIngredient`**
  — live wrapper. Resolves the potion item ID to its alchemy-recipe
  `skill_minimum` via `GetRecipeByOutputItemId`; falls back to 0
  (band 1) for unknown/no-recipe potions. Reads band thresholds and
  percentages from `configs.GetBalanceConfig()`. Delegates to
  `EnchantSalvageYieldWith`.

  Config knobs (all in `Balance`, with defaults):
  - `EnchantSalvageBand2Min` (10), `Band3Min` (18), `Band4Min` (28)
  - `EnchantSalvageBand2SettingPct` (25)
  - `EnchantSalvageBand3SettingPct` (35), `Band3CatalystPct` (12)
  - `EnchantSalvageBand4CatalystPct` (40), `Band4SettingPct` (30),
    `Band4CorePct` (8)

  **Shared callers.** The same function drives two paths:
  1. *Player spoiled-potion salvage* — `usercommands/salvage.go` calls
     it when the target corpse is a potion item.
  2. *NPC alchemy-decay loop* — the shop restock hook
     (`hooks/MobIdle_HandleIdleMobs.go`) iterates `DecayedUnit` slices
     returned by `shops.TickOverstockDecay`; for each decayed potion
     it calls `EnchantSalvageYield` and routes the resulting mats into
     the `shops.AddToReserve` global pool. Enchanters then draw from
     that pool on their idle tick via `shops.SelectStockTransfers`.

### Corpse Salvage

- **`LookupCorpseSalvage(groups []string) []items.SalvageReturn`** —
  scans `corpseSalvageTable` in declaration order; returns the
  `Returns` slice of the first entry whose `Group` string appears in
  the mob's groups list. Returns `nil` when no entry matches (e.g.,
  elementals, chrysalis mobs).

  Table order (specific before broad):

  | Group | Yields |
  |-------|--------|
  | `rodent` | wild-hare-meat ×1, leather-strip ×1 |
  | `animal` | raw-meat ×1, leather-strip ×2, sinew ×1 |
  | `humanoid` | cloth-strip ×2, leather-strip ×1 |

  To add a new mob category, prepend its entry before `animal` if it
  should take priority over the generic-animal row, or append after
  `humanoid` for unmatchable fallbacks. The `rodent` entry sits before
  `animal` so small-game mobs with both groups match the narrow row.

## Narration (M3 item 6)

A recipe is a narration store. Read its text only through the door in
`narration.go`; `store_text_fields_guard_test.go` fails on a read of
`SuccessMessage`, `FailureMessage`, `SuccessRoomMessage` or
`FailureRoomMessage` anywhere else.

- `Phase`: `PhaseSuccess`, `PhaseFailure`.
- `(*RecipeSpec).Narration(p) narration.Variants`: `success_actor` /
  `failure_actor` are the Actor (the crafter); `success_observer` /
  `failure_observer` are the Observer (the room). No Actee: a craft has no
  second party. Enchanting another player's gear would add one. M4b-1 renamed
  all four from `success_message` / `success_room_message` and their failure
  siblings: the outcome half stays, the role half is now the canonical
  vocabulary every narration store shares.
- `(*RecipeSpec).Narrate(p, textutil.TokenContext) narration.Roles`: renders
  through `textutil.Narrate`, crafter as the actor (`{actor}`,
  `{actor_plain}`).
- `(RecipeSpec).ValidateNarrationTokens() []string`: unknown `{token}`
  spellings across all four narration fields, via `textutil.ValidateTokens`.
- `Validate` refuses: an empty `success_actor` or `failure_actor`; a
  whitespace-only line; a room message without `{actor}`; an unknown token
  (M4a, matching conditions and spells). The loader panics on the error, so a
  typo cannot ship and render raw to the player.

Since M6 row 7 the per-recipe `success_observer` / `failure_observer` are
unread: no shipped recipe sets them, and the room line comes from
`actions.NarrateCraftPhase` and the store below. They stay in the schema, and
the validator still checks any that get authored, until the crafting rework
decides their fate.

## Room lines (crafting-messages.yaml)

`messages.go` loads `_datafiles/world/dogmud/crafting-messages.yaml`: one
block per recipe skill (six shipped), six pools each. Only the dogmud world
ships it; the default world has no `recipes/` and does not boot today.

- `SkillPools`: `start_observer`, `success_observer`, `failure_observer`,
  `cancel_observer` (seen lines, `{actor}` required, `{item}` allowed in start
  and success only) and `start_heard`, `finish_heard` (sound lines naming
  nobody). `finish_heard` serves success, failure and cancel alike so a sound
  never gives the outcome away.
- `CraftingMessages`: skill to `SkillPools`. `Validate` needs every pool at
  least 3 deep, the token rules above, and a block for every skill a loaded
  recipe uses; an unknown skill block is an error.
- `LoadCraftingMessages()`: called from `main.go` after `LoadRecipeFiles`;
  panics on a missing, unparseable or invalid file. `RecipeSkills()` lists the
  skills the cross-check uses.
- `TokenItem` (`{item}`): this store's own event token; the store puts it in
  the token map it hands `narration.Render`. It reads "something" when the
  reader cannot make the item out or the recipe makes no item.
- `PhaseStart` and `PhaseCancel` join `PhaseSuccess` and `PhaseFailure`. They
  have no recipe text. `PhaseCancel` is a craft that ended unfinished (R4); its
  seen line is `cancel_observer`, sent by the hook in
  `internal/hooks/Activity_CraftEnded.go`.
- `CraftRoomLines(skill, phase, ctx, item, picker...)` returns the seen line
  twice from one variant (`full` names the item, `vague` says "something").
  `CraftHeardLine(skill, phase, picker...)` returns the sound line.
- `SeedCraftingMessagesForTest(cm)` installs a store and returns the restore
  func.

Call these only through `actions.NarrateCraftPhase`; a guard in `internal/guards` enforces it.

## Global State

- **`recipeRegistry map[string]*RecipeSpec`** — in-process map keyed
  by `RecipeSpec.RecipeId`; populated at startup by `LoadRecipes`.
  Read-only after load; no mutex needed.
- **`corpseSalvageTable []corpseSalvageEntry`** — package-level
  slice; declared statically in `corpse_salvage.go`, never mutated
  at runtime.
- **`EnchantSalvageBands`** — plain Go struct (no package-level
  state); constructed on each call to `EnchantSalvageYield` from the
  live balance config. No mutex needed; all state is stack-local.

## Data Structure Design

### RecipeSpec (YAML)

```yaml
id: grilled-meat
name: Grilled Meat
skill: cooking
skill_minimum: 0
station: ""          # "" = no station required
time_rounds: 2
ingredients:
  - item_tag: raw-meat
    quantity: 1
output:
  item_id: 40060
  quantity: 1
success_actor: "You grill the meat over the fire."
failure_actor: ""
```

Optional enchanting fields: `target_type`, `enchant_type`.

### corpseSalvageEntry (Go struct, not YAML)

```go
type corpseSalvageEntry struct {
    Group   string
    Returns []items.SalvageReturn  // {ItemTag string, Quantity int}
}
```

## Gotchas

- **`SalvageMinChance`, `SalvageMaxChance`, `SalvageSoftCap` are DEAD
  knobs.** They are declared in `config.balance.go`, defaulted in
  `config.balance.misc.go`, shipped in `_datafiles/config.yaml`
  (0.15 / 0.85 / 50), and read by NOTHING else in the tree: grep the repo
  for any of the three names outside those two `config.balance.*.go`
  files and it comes back empty. U10b-1b replaced the sqrt-curve chance
  they fed with the `RunSalvageContest` contest above, and the knobs were
  left behind rather than deleted. Tuning any of the three has zero
  effect on live salvage; the one knob that does anything is
  `SalvageFloor` (see Salvage Math above). This is the same shape as the
  `MobStatCap` / `MobSkillCap` trap documented in the
  `dogmud-progression-model` skill: a legacy knob that is still declared,
  still validated, and still looks plausible to a reader, but enforces
  nothing.
- **The item (or corpse) is consumed whether or not anything is
  recovered.** `salvageItem` calls `char.RemoveItem(targetItem)`
  unconditionally, before checking whether `recovered` is non-empty
  (`internal/actions/salvage.go`, "Always destroy the item"); `salvageCorpse`
  calls `room.RemoveCorpse(target)` the same way. The comment at the
  corpse site puts it plainly: destruction is the COST of the attempt,
  not its outcome. A salvage that returns nothing still trains the skill
  (one `AwardResolved` per command, win or lose) and still destroys the
  target.
- **`salvage_returns` entries silently do nothing if `item_tag` does not
  match a real `component_tag`.** Recovery resolves the tag through
  `items.FindSpecByComponentTag`; `storeRecovered` skips a `nil` spec
  with no warning. A typo'd tag is a content bug that produces no error,
  only a player who recovers less than the recipe promised.
- **The `salvage_returns` item path is UNREACHABLE today, not merely
  untested.** Zero items in `_datafiles/world/dogmud/items/` carry
  `salvage_returns`, so `SalvageDifficulty`'s `ok=false` branch (an item
  with no recipe) and `salvageItem`'s `RollSalvageReturnsFromSpec` call
  never actually fire; every live item salvage goes through the
  recipe-reverse-lookup branch instead. This is content-shaped, not
  code-shaped: the corpse path already exercises
  `RollSalvageReturnsFromSpec` and `FallbackSalvageDifficulty` every day
  via `LookupCorpseSalvage`, so only the item-tagged variant is dormant,
  waiting for content to give it something to do.

## Integration Notes

**Consumers of recipe crafting:**
- `internal/usercommands/craft.go` — player `craft` command; calls
  `GetRecipe`, resolves ingredients from backpack + equipped items,
  drives the multi-round activity, calls `RollSalvageReturns` for
  salvage recipes.
- `internal/shops/ingredient_lookup.go` — shop crafter ingredient resolution
  (`ResolveRecipeIngredients`); calls `IsCraftableComponent` to enforce
  `RequireOwnComponents` maker-mark checks across `Stock` and `AffixedStock`.
- `internal/hooks/TickMobCraft*.go` — NPC crafter tick; calls
  `GetRecipesForSkill` to pick recipes, manufactures items into the
  NPC's shop stock.

**Consumers of corpse salvage:**
- `internal/usercommands/salvage.go` — player `salvage <corpse>`
  command; calls `LookupCorpseSalvage(mob.Groups)`, then
  `RollSalvageReturns`.
- `internal/actions/salvage.go` — shared `actions.Salvage` called by
  both player and mob salvage paths; same lookup chain.

**Consumers of enchant salvage mapping:**
- `internal/usercommands/salvage.go` — when the salvaged target is a
  potion item, calls `EnchantSalvageYield` to determine mat returns.
- `internal/hooks/MobIdle_HandleIdleMobs.go` — the shop restock hook
  iterates `[]shops.DecayedUnit` returned by `shops.TickOverstockDecay`
  for alchemy-vendor mobs (Ilsa's, Voss's); for each decayed potion it
  calls `EnchantSalvageYield` and feeds results into
  `shops.AddToReserve`.

**Upstream dependencies:**
- `internal/items` — `SalvageReturn`, `ItemSpec`, `component_tag`
  resolution.
- `internal/fileloader` — generic YAML walker used by `LoadRecipes`.
- `internal/configs` — balance knobs read by callers (not by this
  package directly).

## Testing Notes

- All pure-math functions (`CalcSalvageRounds`, the difficulty.go helpers,
  `RollSalvageReturns`) are covered by table-driven unit tests in
  `salvage_test.go`.
- `LookupCorpseSalvage` tests in `corpse_salvage_test.go` cover each
  table row, the no-match case, nil/empty input, and the
  first-entry-wins ordering guarantee (a mob with both `animal` and
  `humanoid` groups gets the `animal` row; a mob with both `rodent`
  and `animal` groups gets the `rodent` row).
- `integration_crafting_test.go` loads YAML from disk — requires
  the test binary to be run from the repo root or with the data path
  initialized by `test_main_test.go`.
- Adding a new `corpseSalvageTable` entry requires a matching test
  case in `corpse_salvage_test.go`.
- `enchant_salvage_map_test.go` covers all four band boundaries, roll
  hit vs miss for each probabilistic mat, the band-4 all-miss
  binding-paste floor, and `qtyBonus` stacking. Use
  `EnchantSalvageYieldWith` (inject a deterministic roll) for new
  tests; never call the live `EnchantSalvageYield` in unit tests
  (requires a loaded balance config).
