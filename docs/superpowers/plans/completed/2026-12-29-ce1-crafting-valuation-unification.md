# Plan: CE-1 — Audit & Unify Crafting, Valuation, and AffixGen Pipeline

- **Spec:** `docs/superpowers/specs/2026-12-29-ce1-crafting-valuation-unification-design.md`
- **Issue / Epic:** `#1127` (Parent: `#1126`)
- **Status:** `Approved` (Revised after Council of Skeptics BAR `rev_d6ba3b52969e11525f00a29382314334`)

## Overview & Unification Targets

This plan implements CE-1 in **5 discrete Red/Green/Refactor stages**, keeping
`internal/items` strictly a leaf package, preserving 100% backward compatibility
for existing grandfathered items and legacy recipes (`Stage == ""`), and wiring
every crafting and valuation path onto one shared foundation.

- **Shared helpers/modules reused or unified:**
  - `internal/items/affixgen.go`: `CalcLootBudget`, `GenerateAffixedItem`, `AffixValue`, `allBonusTypes` -> extended with cliff-free `ApplyValueStats` and `Item.EffectiveValue()`.
  - `Item.EffectiveValue()` wired into `internal/shops/buyrules.go`, `internal/actions/sell.go`, `internal/crafting/salvage.go`, and `internal/enchantments/enchantments.go`.
  - `internal/items/spec_baseline.go` + `internal/enchantments/enchantments.go`: `SpecBaseline.PreEnchantValue` (with grandfathered `== 0` fallback) replaces `AutoCalculateValue()` clobbering.
  - `internal/items/stack_identity.go` + `internal/items/material_tier.go`: `MaterialQuality` auto-stacking, canonical value hashing for stackable crafted items (`CraftedData` + `Spec`), `MaterialTier` 1–6 (`6 = Unique`).
  - `internal/crafting/difficulty.go` + `internal/crafting/salvage.go`: `RunCraftContest` and `RunSalvageContest` reused inside `ResolveCraftOutcome`, `SalvageFailedCraft`, and pure `CompleteCraft`.
  - Four craft completion callers (`internal/actions/craft.go`, `internal/hooks/NewRound_UserRoundTick.go`, `internal/hooks/NewRound_MobRoundTick.go`, `internal/mobs/crafter.go`) unified through `crafting.CompleteCraft`.

---

## Stage 1: Config Knobs & Dead-Knob Cleanup

**Files touched:**
- `internal/configs/config.balance.go`
- `internal/configs/config.balance_crafting.go` (or existing balance subfile)
- `_datafiles/config.yaml`
- `internal/configs/ce1_balance_guard_test.go` (new)

1. **Red (Tests & Guards First)**
   - Add `internal/configs/ce1_balance_guard_test.go`:
     - Guard test verifying every CE-1 crafting/valuation/affixgen knob (`LootBudgetScalar`, `GoldPerAffixPoint`, `BountyHunterGearGoldDivisor`, `MaterialQualityPoorMult`, `MaterialQualityFineMult`, `CraftComponentFloor`, `CraftComponentCeiling100`, `CraftComponentGain125`, `CraftAssemblyFloor`, `CraftAssemblyCeiling100`, `CraftAssemblyGain125`, `CraftMarginGainSlope`, `CraftMarginLossSlope`, `CraftRuinBelowBaseValue`, `CraftFailSalvageRecoveryChance`, `CraftFailComponentValueDecay`, `CraftMinDamageMultiplier`, `CraftMinSpellDamageMultiplier`, `CraftMaxStatPenalty`, `EnchantValueBonusPerTier`) is explicitly declared in `_datafiles/config.yaml` (not silently falling back to Go defaults).
     - Guard test verifying the 7 retired dead knobs (`CraftingBaseSuccessChance`, `CraftingSkillBonusPerLevel`, `CraftingMinSuccessChance`, `CraftingMaxSuccessChance`, `SalvageMinChance`, `SalvageMaxChance`, `SalvageSoftCap`) are absent from `config.balance.go` and `_datafiles/config.yaml`, and have zero references in `internal/` or `modules/`.
   - Key interface / pseudocode:
     ```text
     Balance struct additions:
       MaterialQualityPoorMult        ConfigFloat  (default 0.85)
       MaterialQualityFineMult        ConfigFloat  (default 1.15)
       CraftComponentFloor            ConfigFloat  (default 0.50)
       CraftComponentCeiling100       ConfigFloat  (default 1.50)
       CraftComponentGain125          ConfigFloat  (default 0.05)
       CraftAssemblyFloor             ConfigFloat  (default 0.75)
       CraftAssemblyCeiling100        ConfigFloat  (default 1.25)
       CraftAssemblyGain125           ConfigFloat  (default 0.05)
       CraftMarginGainSlope           ConfigFloat  (default 0.35)
       CraftMarginLossSlope           ConfigFloat  (default 0.25)
       CraftRuinBelowBaseValue        ConfigBool   (default false)
       CraftFailSalvageRecoveryChance ConfigFloat  (default 0.35)
       CraftFailComponentValueDecay   ConfigFloat  (default 0.75)
       CraftMinDamageMultiplier       ConfigFloat  (default 0.50)
       CraftMinSpellDamageMultiplier  ConfigFloat  (default 0.50)
       CraftMaxStatPenalty            ConfigInt    (default -5)
       EnchantValueBonusPerTier       ConfigInt    (default 25)
     ```

2. **Deliberate Break / Stress Check**
   - Temporarily omit `LootBudgetScalar` from `_datafiles/config.yaml` in a test fixture and verify the config-presence guard fails naming the missing key.
   - Verify `go build ./...` fails if any hidden caller still referenced one of the 7 deleted dead knobs.

3. **Green (Minimal Implementation)**
   - Add the new knobs to `internal/configs/config.balance.go` (with Go defaults and validation clamps; `0` stays legal where meaningful).
   - Add all new knobs + `LootBudgetScalar: 7.0`, `GoldPerAffixPoint: 3.0`, `BountyHunterGearGoldDivisor: 5` to `_datafiles/config.yaml`.
   - Remove the 7 retired dead knobs from `internal/configs/` and `_datafiles/config.yaml` (and any dead references in config tests).
   - Run `go test -count=1 ./internal/configs/... ./internal/guards/...`.

4. **Refactor & Stage Exit**
   - Confirm `Logging.LogToFile: false` in `_datafiles/config.yaml`.
   - Update `internal/configs/context.md`.

---

## Stage 2: Item Data Model, Single Value Authority & Enchantment Preservation

**Files touched:**
- `internal/items/items.go`
- `internal/items/itemspec.go`
- `internal/items/material_tier.go`
- `internal/items/crafted_meta.go` (new)
- `internal/items/stack_identity.go`
- `internal/items/spec_baseline.go`
- `internal/items/crafted_meta_test.go` (new)
- `internal/items/leaf_package_guard_test.go` (new)
- `internal/enchantments/enchantments.go`
- `internal/enchantments/value_preservation_test.go` (new)
- `internal/shops/buyrules.go` (wire `EffectiveValue()`)
- `internal/actions/sell.go` (wire `EffectiveValue()`)
- `internal/crafting/salvage.go` (wire `EffectiveValue()`)

1. **Red (Tests & Guards First)**
   - `internal/items/leaf_package_guard_test.go`:
     - Automated `go/parser` import guard verifying no non-test `.go` file in `internal/items/` imports `crafting`, `enchantments`, `shops`, `rooms`, or `actions`.
   - `internal/items/crafted_meta_test.go`:
     - `MaterialQuality` stacking: `poor`, `standard`, and `fine` copies of the same material do NOT stack with each other; identical `(ItemId, MaterialQuality)` copies DO stack; zero-value (`0`) equals `QualityStandard` (grandfathers existing items).
     - `Item.EffectiveValue()`: returns `Spec.Value` when `Spec != nil`; returns `round(baseSpec.Value * qualityMult)` when `Spec == nil` (min 1 unless `Worthless`).
     - `MaterialTierMultiplier(6)` returns the top bucket (`MaterialTierMultiplierMax`), and `MaterialTierUnique == 6`.
     - `CraftedMeta` YAML marshal/unmarshal round-trip (`CraftStage`, `RollMultiplier`, `BatchSize`, `WasSalvaged`, `UsedSalvagedParts`, `Inputs`).
     - `SplitCopy()` deep-copy isolation: mutating `Inputs` or `StatBiases` on a split copy does not mutate the original.
     - **Stackable crafted items & YAML reload stacking:** two stackable crafted items (`IsStackable() == true`, e.g. components/potions/food/ammo) with distinct `*ItemSpec` pointers (including after YAML marshal/unmarshal) but identical `Spec` value/stats and identical `CraftedData` produce the **same** `StackKey` and `SameStack == true`; non-stackable gear (`IsStackable() == false`) with distinct `*ItemSpec` pointers remains non-stacking.
   - `internal/enchantments/value_preservation_test.go`:
     - Applying an enchant to an affixed item (`DamageMultiplier: 1.25`, `Spec.Value: 450`) records `PreEnchantValue: 450` on `SpecBaseline` and sets `Spec.Value = 450 + tier*EnchantValueBonusPerTier`.
     - Stripping the enchant restores `Spec.Value == 450`.
     - Same verification for a crafted item (`CraftedData != nil`, `Spec.Value: 800`).
     - **Grandfathered pre-CE-1 enchanted item fallback:** stripping or re-tiering an existing enchanted item whose `EnchantBaseline != nil && EnchantBaseline.PreEnchantValue == 0` falls back cleanly to `base.Value` (or `AffixValue` if `item.Affixed`) rather than setting `Spec.Value = 0`.
     - Automated `go/parser` guard walking **all** non-test `.go` files in `internal/enchantments/` verifying zero calls to `AutoCalculateValue()`.
   - Key interface / pseudocode:
     ```text
     type MaterialQuality uint8
     const (
       QualityStandard MaterialQuality = 0
       QualityPoor     MaterialQuality = 1
       QualityFine     MaterialQuality = 2
     )
     const MaterialTierUnique = 6

     type CraftInputRecord struct {
       ItemId       int                `yaml:"item_id"`
       Name         string             `yaml:"name,omitempty"`
       ComponentTag string             `yaml:"component_tag,omitempty"`
       Quality      MaterialQuality    `yaml:"quality,omitempty"`
       Value        int                `yaml:"value,omitempty"`
       Quantity     int                `yaml:"quantity,omitempty"`
       StatBiases   map[string]float64 `yaml:"stat_biases,omitempty"`
       WasSalvaged  bool               `yaml:"was_salvaged,omitempty"`
     }

     type CraftedMeta struct {
       CraftStage        string             `yaml:"craft_stage,omitempty"`
       RollMultiplier    float64            `yaml:"roll_multiplier,omitempty"`
       BatchSize         int                `yaml:"batch_size,omitempty"`
       WasSalvaged       bool               `yaml:"was_salvaged,omitempty"`
       UsedSalvagedParts bool               `yaml:"used_salvaged_parts,omitempty"`
       Inputs            []CraftInputRecord `yaml:"inputs,omitempty"`
     }

     func (i Item) EffectiveValue() int
     func (m *CraftedMeta) Clone() *CraftedMeta
     ```

2. **Deliberate Break / Stress Check**
   - Temporarily restore `newSpec.AutoCalculateValue()` in `enchantments.go` and confirm both the runtime value-preservation test AND the package-wide AST guard fail.
   - Temporarily skip deep-copying `CraftedData` in `SplitCopy()` and confirm the isolation test fails.
   - Temporarily keep pointer hashing for stackable crafted `Spec` and confirm the YAML-reload batch stacking test fails.

3. **Green (Minimal Implementation)**
   - Add `MaterialQuality` and `CraftedData *CraftedMeta` to `items.Item`; implement `EffectiveValue()`, `CraftedMeta.Clone()`, deep-copy in `SplitCopy()`, and canonical value encoding in `stack_identity.go` (for `CraftedData`, and for `Spec` when `it.CraftedData != nil && it.GetSpec().IsStackable()`).
   - Add `StatBiases map[string]float64` to `items.ItemSpec`; extend `MaterialTierMultiplier` to 6 buckets (`MaterialTierUnique = 6`).
   - Add `PreEnchantValue int` to `SpecBaseline`; update `CaptureSpecBaseline`, `RestoreInto`, and `enchantments.go` (`ApplyTier` and `StripEnchantment`, including the `PreEnchantValue == 0` fallback for grandfathered pre-CE-1 enchanted items).
   - Wire `Item.EffectiveValue()` into `internal/shops/buyrules.go`, `internal/actions/sell.go`, and `internal/crafting/salvage.go` wherever an `items.Item` instance's gold value is read.
   - Run `go test -count=1 ./internal/items/... ./internal/enchantments/... ./internal/shops/... ./internal/actions/... ./internal/crafting/...`.

4. **Refactor & Stage Exit**
   - Confirm `leaf_package_guard_test.go` passes.
   - Update `internal/items/context.md` and `internal/enchantments/context.md`.

---

## Stage 3: Unified Cliff-Free Stat-Budget Pipeline

**Files touched:**
- `internal/items/affixgen.go`
- `internal/items/affixgen_unified_test.go` (new)

1. **Red (Tests & Guards First)**
   - `internal/items/affixgen_unified_test.go`:
     - **Continuity / no-cliff test:** `CalcValueBudgetDelta(baseVal, baseVal, scalar) == 0`; `CalcValueBudgetDelta(baseVal+1, baseVal, scalar)` increases smoothly (no jump from `0` to `7` at `delta=1` when `baseVal > 0`).
     - **Positive stat-bias test:** over N=500 seeded runs with `StatBiases: {"strength": 5.0}`, `strength` stat mods appear at a significantly higher rate than unweighted runs.
     - **Negative shortfall + safety clamps test:** when `finalValue < baseSpec.Value`, stats are subtracted from eligible fields, and even with extreme shortfall (`finalValue = 1` vs `baseSpec.Value = 5000`), `DamageMultiplier >= opts.MinDamageMultiplier` (`0.50`), `SpellDamageMultiplier >= opts.MinSpellDamageMultiplier` (`0.50`), mitigations `>= 0`, and every `StatMods` entry `>= opts.MaxStatPenalty` (`-5`).
     - **Item-class dispatch tests:** `ApplyValueStats` on `Potion`, `Food`, `Drink`, AND `Scroll` (tradeable enchant scroll/rune) skips weapon/armor affixes, stamps `Spec.Value = finalValue`, and preserves base fields.
     - **Instance loot invariance:** `GenerateAffixedItem` with neutral biases still passes every existing `affixgen_test.go` assertion.
   - Key interface / pseudocode:
     ```text
     type ValueStatOptions struct {
       Scalar                   float64
       StatBiases               map[string]float64
       MinDamageMultiplier      float64 // defaults to 0.50 if <= 0
       MinSpellDamageMultiplier float64 // defaults to 0.50 if <= 0
       MaxStatPenalty           int     // defaults to -5 if >= 0
     }

     func CalcValueBudgetDelta(finalValue, baseValue int, scalar float64) int {
       // Continuous across finalValue == baseValue:
       //   CalcLootBudget(finalValue, scalar) - CalcLootBudget(baseValue, scalar)
     }

     func ApplyValueStats(baseItem Item, finalValue int, opts ValueStatOptions) Item {
       // Pure leaf function: reads only opts + baseItem (no crafting-policy globals).
       // 1. Copy baseSpec + StatMods.
       // 2. Set specCopy.Value = max(finalValue, 1) (unless Worthless).
       // 3. If !isGearType(baseSpec.Type): stamp Spec = &specCopy and return.
       // 4. budget := CalcValueBudgetDelta(finalValue, baseSpec.Value, opts.Scalar)
       // 5. If budget > 0: shared weighted positive affix loop (weight *= StatBiases[stat] if > 0).
       // 6. If budget < 0: subtract from eligible pool clamped by opts.MinDamageMultiplier /
       //    opts.MinSpellDamageMultiplier / mitigations >= 0 / opts.MaxStatPenalty.
       // 7. Set item.Spec = &specCopy and return item.
     }
     ```

2. **Deliberate Break / Stress Check**
   - Temporarily remove the `DamageMultiplier >= minDM` clamp and run the extreme-shortfall test to prove the clamp guard catches `DamageMultiplier <= 0`.
   - Temporarily ignore `opts.StatBiases` and confirm the bias-distribution test fails.

3. **Green (Minimal Implementation)**
   - Implement `CalcValueBudgetDelta`, `isGearType`, negative-affix subtraction with `opts` clamps, and `ApplyValueStats` in `internal/items/affixgen.go`.
   - Share the weighted bonus-selection helper between `GenerateAffixedItem` and `ApplyValueStats` (zero duplicated affix-application loops).
   - Run `go test -count=1 ./internal/items/...`.

4. **Refactor & Stage Exit**
   - Confirm `affixgen.go` reads zero crafting-specific config fields (`CraftRuinBelowBaseValue` stays in `internal/crafting`).
   - Update `internal/items/context.md`.

---

## Stage 4: Asymptotic Multiplier Curves, Outcome Resolver & Failed-Craft Auto-Salvage

**Files touched:**
- `internal/crafting/crafting.go`
- `internal/crafting/difficulty.go`
- `internal/crafting/outcome.go` (new)
- `internal/crafting/outcome_test.go` (new)
- `internal/crafting/package_boundary_guard_test.go` (new)

1. **Red (Tests & Guards First)**
   - `internal/crafting/package_boundary_guard_test.go`:
     - Automated `go/parser` import guard verifying `internal/crafting` imports none of `actions`, `characters`, `itemvalue`, `mobs`, `rooms`, `shops`, `users`, or `hooks`.
   - `internal/crafting/outcome_test.go`:
     - **Stage validation guard:** `RecipeSpec.Validate()` accepts `""`, `"component"`, `"single"`, `"assembly"`, `"capstone"` and rejects any other value (e.g. `"legendary"`).
     - **Dual Unique-material guards:**
       - `RecipeSpec.Validate()` rejects a recipe with `Quantity > 1` of a Unique-tier (`MaterialTier == 6`) ingredient or two slots referencing the same Unique item.
       - **`SelectIngredients` craft-time guard:** when a recipe slot uses a broad category tag and the player holds 2 copies of the same `MaterialTier == 6` item, `SelectIngredients` never picks >1 unit of that Unique `ItemId` (falls back to another eligible item or reports missing).
       - `ValidateConsumedUniqueMaterials(consumed []items.Item)` rejects any consumed slice containing `> 1` unit of the same `MaterialTier == 6` `ItemId`.
     - **Asymptotic `SkillCeiling` tests:**
       - Monotonic across skills `0, 25, 50, 100, 125, 200, 500`.
       - At skill `100`: exact `1.50` (component/single) and `1.25` (assembly/capstone).
       - At skill `125`: within `±0.005` of `1.50 * 1.05 = 1.575` and `1.25 * 1.05 = 1.3125`.
       - At skill `1000`: strictly bounded below hard asymptote (`at100 * (1 + 2*gain125)`).
     - **`ResolveCraftOutcome` reachability, batch division & `Output.Quantity <= 0` tests:**
       - Positive contest margin `z > 0` approaches `SkillCeiling(skill)`.
       - Break-even margin `z == 0` yields `1.0x`.
       - Negative contest margin `z < 0` drops smoothly below `0.50` (component/single) / `0.75` (assembly/capstone) and returns `Failed: true`.
       - `Output.Quantity = 5` divides total rolled value by `5` (`perUnitValue = round(totalRolled / 5)`).
       - `Output.Quantity = 0` is safely clamped to `1` (never panics with divide-by-zero).
       - When `CraftRuinBelowBaseValue == true` and `perUnitValue < baseOutputValue`, returns `Failed: true`.
     - **`SalvageFailedCraft` deterministic recovery tests:**
       - Exact rule: each consumed input unit survives iff `roll < CraftFailSalvageRecoveryChance` AND (`salvageScore <= 0 || RunSalvageContest(salvageScore, salvageDiff).Won`). High salvage skill improves survival within the `CraftFailSalvageRecoveryChance` cap; zero-chance config yields 0 items.
       - Recovered components have `Spec.Value == max(round(prev * CraftFailComponentValueDecay), 1)` and `CraftedData.WasSalvaged == true`.
       - Recovered raw materials retain their `ItemId` and `MaterialQuality`.
   - Key interface / pseudocode:
     ```text
     const (
       StageLegacy    = ""
       StageComponent = "component"
       StageSingle    = "single"
       StageAssembly  = "assembly"
       StageCapstone  = "capstone"
     )

     func SkillCeiling(skill int, at100, gain125 float64) float64 {
       // Below 100: smooth ramp from 1.0 toward at100
       // At/above 100: at100 * (1 + 2*gain125 * (1 - 1 / (1 + float64(skill-100)/25.0)))
       //   skill=100  -> at100
       //   skill=125  -> at100 * (1 + gain125)   [EXACT +5%]
       //   skill->inf -> at100 * (1 + 2*gain125) [bounded asymptote]
     }

     func MultiplierFromMargin(margin float64, ceiling, gainSlope, lossSlope float64) float64 {
       // margin >= 0: 1.0 + (ceiling - 1.0) * (1 - exp(-gainSlope * margin))
       // margin <  0: exp(lossSlope * margin)
     }
     ```

2. **Deliberate Break / Stress Check**
   - Feed `margin = -10.0` and verify `ResolveCraftOutcome` returns `Failed: true`; temporarily clamp multiplier to `floor` and prove the reachability test catches it.
   - Feed `Output.Quantity = 0` and `Output.Quantity = 10` to prove zero-clamp and no 10x gold inflation.
   - Pass 2 copies of the same `MaterialTier == 6` item into `SelectIngredients` for a 2-unit category slot and prove the selection guard rejects using both.

3. **Green (Minimal Implementation)**
   - Add `Stage` to `RecipeSpec`, validation checks in `crafting.go`, and Unique-material dedup in `selectIngredientPicks` (`SelectIngredients`).
   - Implement `SkillCeiling`, `MultiplierFromMargin`, `ResolveCraftOutcome`, `ValidateConsumedUniqueMaterials`, and `SalvageFailedCraft` in `internal/crafting/outcome.go`.
   - Run `go test -count=1 ./internal/crafting/...`.

4. **Refactor & Stage Exit**
   - Confirm `package_boundary_guard_test.go` passes.
   - Update `internal/crafting/context.md`.

---

## Stage 5: Pure `CompleteCraft` Seam Wired Into All 4 Completion Call Sites

**Files touched:**
- `internal/crafting/complete.go` (new)
- `internal/crafting/complete_test.go` (new)
- `internal/actions/craft.go`
- `internal/usercommands/craft.go`
- `internal/hooks/NewRound_UserRoundTick.go`
- `internal/hooks/NewRound_MobRoundTick.go`
- `internal/mobs/crafter.go`
- `internal/hooks/craft_complete_integration_test.go` (new)

*(Verified codebase fact: timed crafts in `NewRound_UserRoundTick.go` and
`NewRound_MobRoundTick.go` consume ingredients at completion time when the
timer fires, not at craft start, so `ConsumedItems` is already available in
memory at completion with no cross-round pending-craft serialization required.)*

1. **Red (Tests & Guards First)**
   - `internal/crafting/complete_test.go`:
     - **Legacy (`Stage == ""`) success & failure:**
       - `HasContest && !ContestResult.Won` -> `Succeeded: false, Outputs: nil, Salvaged: nil` (exact legacy failure).
       - `HasContest == false` (legacy instant `TimeRounds <= 0`) -> unconditional success.
       - Returns `max(Output.Quantity, 1)` copies with `CraftSkill`, `CraftedRound`, `BottleMultiplier` (from consumed bottles), and `MakerName` stamped (when `ShouldStampMakerName`); no `CraftedData` mutation.
     - **Staged `"component"`:** computes per-unit value, sets `Spec.Value = perUnitValue`, stamps `CraftedData` (`CraftStage: "component"`, `Inputs`, `BatchSize`, `UsedSalvagedParts`), does **not** roll gear affixes.
     - **Staged `"single"` / `"assembly"`:** aggregates `StatBiases` via **value-weighted average** across consumed raw materials and nested component `CraftedData.Inputs`, rolls final stats via `items.ApplyValueStats` (passing config clamp fields in `ValueStatOptions`), stamps `CraftedData`, `CraftSkill`, `CraftedRound`, `BottleMultiplier`, `MakerName`.
     - **Staged `"capstone"`:** applies assembly multiplier curve + `ApplyValueStats` while preserving curated capstone fields (`ReserveHealthPct`, `PreservesContents`, `AmbientPotions`, etc.) on the output spec.
     - **Failed staged craft:** returns `Succeeded: false, Outputs: nil, Salvaged: [...]` from `SalvageFailedCraft` in one call.
     - **Unique-material belt-and-suspenders:** passing >1 unit of the same `MaterialTier == 6` `ItemId` returns an explicit error.
   - `internal/hooks/craft_complete_integration_test.go`:
     - **Player instant** (`actions/craft.go` + `usercommands/craft.go`): legacy instant succeeds without contest; staged instant (`Stage != "" && TimeRounds <= 0`) runs `RunCraftContest` and routes through `CompleteCraft` (including auto-salvage on failure).
     - **Player timed** (`NewRound_UserRoundTick.go`): legacy alchemy preserves `BottleMultiplier`; staged failure delivers `res.Salvaged` via `AcquireItemOrDrop` with one combined failure+salvage narration block.
     - **Mob timed** (`NewRound_MobRoundTick.go`): stamps `CraftSkill`/`MakerName`/`CraftedRound`; on staged failure stores `res.Salvaged` on `mob.Character` (or drops to room if full).
     - **Shopkeeper autonomous** (`mobs/crafter.go`): legacy recipe stocks template `ItemId`; staged recipe stocks produced instances in `ShopInventory.AffixedStock`; on staged failure returns `res.Salvaged` back into `ShopInventory` (plain mats to template stock, salvaged components to `AffixedStock`).
   - Key interface / pseudocode:
     ```text
     type CraftCompletionRequest struct {
       Recipe        *RecipeSpec
       CraftSkill    int
       MakerName     string
       CraftedRound  uint64
       ConsumedItems []items.Item
       ContestResult contest.Result
       HasContest    bool // false ONLY for legacy instant crafts (Stage=="" && TimeRounds<=0)
       SalvageScore  float64
       SalvageDiff   float64
     }

     type CraftCompletionResult struct {
       Succeeded    bool
       Outputs      []items.Item
       Salvaged     []items.Item
       Multiplier   float64
       PerUnitValue int
     }

     // AggregateStatBiases computes the value-weighted average of StatBiases across
     // consumed raw materials (ItemSpec.StatBiases) and nested component Inputs.
     func AggregateStatBiases(consumed []items.Item) map[string]float64

     func CompleteCraft(req CraftCompletionRequest) (CraftCompletionResult, error)
     ```

2. **Deliberate Break / Stress Check**
   - Temporarily drop `BottleMultiplier` propagation in `CompleteCraft` and confirm the legacy alchemy integration test fails.
   - Temporarily route a staged shopkeeper craft to template `AddStockAtRound` instead of `AffixedStock` and confirm the shopkeeper test fails.
   - Temporarily bypass `RunCraftContest` for a staged instant craft and confirm the staged-instant test fails.

3. **Green (Minimal Implementation)**
   - Implement `AggregateStatBiases` and `CompleteCraft` in `internal/crafting/complete.go`.
   - Refactor all 4 completion sites (`actions/craft.go` + `usercommands/craft.go`, `hooks/NewRound_UserRoundTick.go`, `hooks/NewRound_MobRoundTick.go`, `mobs/crafter.go`) to call `crafting.CompleteCraft` and handle `res.Outputs` / `res.Salvaged` + combined failure-salvage narration cleanly.
   - Run `go test -count=1 ./internal/crafting/... ./internal/actions/... ./internal/usercommands/... ./internal/hooks/... ./internal/mobs/... ./internal/shops/...`.

4. **Refactor & Stage Exit**
   - Confirm zero duplicated item-creation/stamping blocks remain across the 4 craft callers.
   - Update `internal/crafting/context.md`, `internal/actions/context.md`, `internal/hooks/context.md`, `internal/mobs/context.md`.

---

## Final Verification & Smoke Plan

- **Build & Test:**
  - `gofmt -l internal/ modules/` prints nothing.
  - `go build ./...`
  - `go test -race -count=1 ./internal/configs/... ./internal/items/... ./internal/enchantments/... ./internal/crafting/... ./internal/actions/... ./internal/usercommands/... ./internal/hooks/... ./internal/mobs/... ./internal/shops/... ./internal/guards/...`
- **Boot Check (detached worktree per SOP):**
  - Build `C:/tmp/dogmud-boot-check/boot-check.exe` in a detached worktree, confirm one `Server Ready` and zero panics/runtime crashes, then clean up worktree.
- **Manual Smoke Check (intermediate engine slice):**
  - Verify legacy crafting, enchanting an affixed item (value preserved on apply & strip), and existing inventories load cleanly with zero regressions.
- **CI & Ship:**
  - Branch `feat/1127-ce1-crafting-valuation-unification`, commit stage-by-stage, push, open PR (`--repo pruuk/DOGMud --base master`), verify all GitHub CI checks pass (`gh pr checks <n> --repo pruuk/DOGMud --watch`).
  - Run end-of-milestone **CAR** (`mode: "car"`) via `skeptics` before merging.
- **Expected `context.md` Updates:**
  - `internal/configs/context.md`
  - `internal/items/context.md`
  - `internal/enchantments/context.md`
  - `internal/crafting/context.md`
  - `internal/actions/context.md`
  - `internal/hooks/context.md`
  - `internal/mobs/context.md`

## Adversarial Review Log

Reviewed via Council of Skeptics BAR (`rev_d6ba3b52969e11525f00a29382314334`, 3 charters: `ruleset-compliance`, `intent-requirements`, `architecture-anti-sprawl`).

- **Findings & Concerns addressed (all 13):**
  - `A-001`: Explicitly wired `Item.EffectiveValue()` into `internal/shops/buyrules.go`, `internal/actions/sell.go`, `internal/crafting/salvage.go`, and `internal/enchantments/enchantments.go` in Stage 2.
  - `A-002`: Updated `stack_identity.go` plan so stackable crafted items (`CraftedData != nil && IsStackable()`) hash `Spec` by canonical value (preserving batch stacking and YAML-reload stacking) while non-stackable gear stays distinct.
  - `A-003`: Added explicit `PreEnchantValue == 0` fallback + regression test for grandfathered pre-CE-1 enchanted items in Stage 2.
  - `A-004`: Added craft-time Unique-material dedup in `SelectIngredients` (`selectIngredientPicks`) in Stage 4 alongside `ValidateConsumedUniqueMaterials` in Stage 5.
  - `A-005`: Specified legacy failure (`Stage == ""`), staged-instant contest execution, `BottleMultiplier` propagation, and player-instant integration tests in Stage 5.
  - `A-006`: Removed unused `ApplyVariance` from `ValueStatOptions` and passed clamp values via `ValueStatOptions` so leaf `internal/items/affixgen.go` reads zero crafting-policy globals.
  - `A-007`: Defined exact `SalvageFailedCraft` recovery rule (`roll < CraftFailSalvageRecoveryChance && (salvageScore <= 0 || RunSalvageContest(...).Won)`).
  - `A-008`: Replaced manual package-boundary checks with automated `go/parser` import guards (`leaf_package_guard_test.go`, `package_boundary_guard_test.go`) and made the `AutoCalculateValue()` guard walk all non-test `.go` files in `internal/enchantments/`.
  - `A-009`: Added explicit `Scroll` dispatch test in Stage 3 and curated capstone field-preservation test in Stage 5.
  - `A-010`: Clamped `Output.Quantity <= 0` to `1` in both `ResolveCraftOutcome` and `CompleteCraft`.
  - `A-011`: Verified and documented that timed crafts consume ingredients at completion time (no cross-round `ConsumedItems` persistence needed).
  - `A-012`: Defined `res.Salvaged` ownership for timed mobs (`mob.Character.StoreItem` / room drop) and shopkeepers (return to `ShopInventory` / `AffixedStock`).
  - `A-013`: Defined `AggregateStatBiases` as the value-weighted average across consumed raw materials and nested component `Inputs`.
- **Findings disputed:** None.
