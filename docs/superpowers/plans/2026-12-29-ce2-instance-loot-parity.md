# Plan: CE-2 — Instance Loot Generation & Crashed Ship (1500g) Parity

- **Spec:** `docs/superpowers/specs/2026-12-29-ce2-instance-loot-parity-design.md`
- **Issue / Epic:** `#1128` (Parent: `#1126`)
- **Status:** `Approved` (Revised after Council of Skeptics BAR `rev_46f3dc96ad6a39a3c76aedc811bd95fa`)

## Overview & Unification Targets

CE-2 unifies instance loot generation onto CE-1's cliff-free `ApplyValueStats`
+ `CalcValueBudgetDelta` pipeline in **3 discrete Red/Green/Refactor stages**,
re-baselines Crash Site Interior's 8 `loot_pool` templates (`300–400g`), adds
`InstanceLootValueRatio` (`0.55`) monotonic resale scaling, and recalibrates
Bounty Hunters (`BountyHunterGearGoldDivisor: 3`, `valueRatio = 1.0`).

- **Shared helpers/modules reused or unified:**
  - `internal/items/affixgen.go`: `GenerateAffixedItem` refactored onto an unexported deterministic core `generateAffixedItemForTarget` calling `ApplyValueStats` + `CalcValueBudgetDelta`; `AffixValue` preserved for `internal/enchantments` pre-CE-1 fallback.
  - `internal/rooms/rooms.go:1264` (`SpawnMob`) and `internal/bountyhunter/bountyhunter.go:89` (`spawnHunter`): updated to pass `valueRatio` (`bal.InstanceLootValueRatio` vs `1.0`).
  - `internal/configs/config.balance.go` + `_datafiles/config.yaml`: `InstanceLootValueRatio`, `InstanceStatPoolCap`, `BountyHunterGearGoldDivisor`.

---

## Stage 1: Config Knobs & Raw-YAML Bounds Guards

**Files touched:**
- `internal/configs/config.balance.go`
- `internal/configs/config.balance.misc.go`
- `_datafiles/config.yaml`
- `internal/configs/ce1_balance_guard_test.go` (extend with CE-2 knobs, avoiding milestone-file sprawl)
- `internal/configs/context.md`

*(Note: `BountyHunterGearGoldDivisor` stays at `5` in Stage 1 and switches to
`3` atomically in Stage 2 right alongside the `GenerateAffixedItem`
delta-budget change, so every intermediate stage keeps bountyhunter tests green.)*

1. **Red (Tests & Guards First)**
   - Extend `internal/configs/ce1_balance_guard_test.go`:
     - **Raw-YAML presence & range guard:** Parse `_datafiles/config.yaml` directly BEFORE `Balance.Validate()` runs, verifying `InstanceLootValueRatio` is explicitly present and satisfies `0 < x <= 1.0` (`0.55`), `InstanceStatPoolCap` is present and `> 0` (`50000`), and `BountyHunterGearGoldDivisor` is present and `> 0`.
     - **NaN/Inf & bounds validation test:** Verify `Balance.Validate()` clamps `0`, `-0.2`, `1.5`, `math.NaN()`, and `math.Inf(1)` on `InstanceLootValueRatio` back to `0.55`, and preserves valid `0.75`.
   - Key interface / pseudocode:
     ```text
     Balance struct addition:
       InstanceLootValueRatio ConfigFloat // default 0.55, valid (0, 1.0]

     config.balance.misc.go:
       v := float64(b.InstanceLootValueRatio)
       if !(v > 0 && v <= 1.0) || math.IsInf(v, 0) {
         b.InstanceLootValueRatio = 0.55
       }
     ```

2. **Deliberate Break / Stress Check**
   - Pass `math.NaN()` and `1.5` to `Validate()` and verify both clamp to `0.55`.
   - Temporarily set `InstanceLootValueRatio: 2.0` in a raw-YAML fixture and verify the raw-YAML bounds guard fails (not masked by `Validate()`).

3. **Green (Minimal Implementation)**
   - Add `InstanceLootValueRatio` to `config.balance.go` and NaN/Inf-safe validator to `config.balance.misc.go`.
   - Add `InstanceLootValueRatio: 0.55` and `InstanceStatPoolCap: 50000` to `_datafiles/config.yaml`.
   - Run `go test -count=1 ./internal/configs/...`.

4. **Refactor & Stage Exit**
   - Confirm `Logging.LogToFile: false` in `_datafiles/config.yaml`.
   - Update `internal/configs/context.md`.

---

## Stage 2: Unified `GenerateAffixedItem`, Callers & Bounty Hunter Recalibration

**Files touched:**
- `internal/items/affixgen.go`
- `internal/items/affixgen_test.go`
- `internal/rooms/rooms.go`
- `internal/rooms/instance_loot_ratio_test.go` (new)
- `internal/bountyhunter/bountyhunter.go`
- `internal/bountyhunter/bountyhunter_test.go`
- `internal/configs/config.balance.misc.go` + `_datafiles/config.yaml` (`BountyHunterGearGoldDivisor: 5 -> 3`)
- `internal/items/context.md`

1. **Red (Tests & Guards First)**
   - Extend `internal/items/affixgen_test.go`:
     - **Deterministic boundary & monotonic resale tests** (via unexported `generateAffixedItemForTarget`):
       - `goldPaid <= 0` returns plain untouched `items.New(baseItemId)` (`Affixed == false`, `Spec == nil`).
       - Monotonic resale across `rolledTarget = 380, 400, 430, 800, 1500` on a `400g` template with `valueRatio = 0.55`: resale value is strictly non-decreasing (`220 -> 220 -> 237 -> 440 -> 825`), eliminating any 400g–726g cliff!
       - Tiny positive delta (`< 3` pts, insufficient to buy any affix): `Affixed == false`, zero prefix adjectives (no phantom affixed item), while `Spec.Value` still applies `valueRatio` when `ratio < 1.0`.
       - `valueRatio = 1.0`, `NaN`, `<= 0`, or `> 1.0` cleanly defaults/clamps to `1.0` (`Spec.Value == statTarget`).
     - **No Double-Dipping test:** high-base template (`baseSpec.Value = 400`) at `rolledTarget = 1500` receives `CalcLootBudget(1500, 7.0) - CalcLootBudget(400, 7.0)` (`131` pts), never `271` pts.
     - **Arena & Planar Oasis regression tests:** Arena (`100g`, `400g`) and Oasis (`100g`, `600g`) templates produce positive delta affixes, `Affixed == true`, valid prefix, and `0.55x` resale value.
   - `internal/rooms/instance_loot_ratio_test.go`:
     - Verifies `SpawnMob` in a room with `gold_paid = 1500` equips `LootPool` items using `bal.InstanceLootValueRatio` (`0.55`), producing `Affixed == true` items with `EffectiveValue()` scaled by `0.55`.
   - `internal/bountyhunter/bountyhunter_test.go`:
     - With `BountyHunterGearGoldDivisor = 3` and `valueRatio = 1.0`, verifies `gg` is in `[100, 166]` across `statpool = 300..500`, delta affix budgets on `5–15g` templates fall in `[43, 75]` pts, and resale value is un-discounted (`valueRatio = 1.0`).
   - Key interface / pseudocode:
     ```text
     func GenerateAffixedItem(baseItemId int, goldPaid int, scalar float64, valueRatio float64) Item {
       if goldPaid <= 0 || !(scalar > 0) || math.IsInf(scalar, 0) {
         return New(baseItemId)
       }
       rolledTarget := max(int(math.Round(dice.RollStat(float64(goldPaid)).Value)), 1)
       return generateAffixedItemForTarget(baseItemId, rolledTarget, scalar, valueRatio)
     }

     func generateAffixedItemForTarget(baseItemId, rolledTarget int, scalar, valueRatio float64) Item {
       item := New(baseItemId)
       if rolledTarget <= 0 || !(scalar > 0) || math.IsInf(scalar, 0) {
         return item
       }
       baseSpec := item.GetSpec()
       statTarget := max(rolledTarget, baseSpec.Value)
       ratio := valueRatio
       if !(ratio > 0 && ratio <= 1.0) || math.IsInf(ratio, 0) {
         ratio = 1.0
       }
       resaleVal := max(int(math.Round(float64(statTarget)*ratio)), 1)

       if CalcValueBudgetDelta(statTarget, baseSpec.Value, scalar) > 0 {
         styled := ApplyValueStats(item, statTarget, ValueStatOptions{Scalar: scalar})
         if styled.Spec != nil && affixPoints(*styled.Spec, baseSpec) > 0 {
           styled.Spec.Value = resaleVal
           styled.Affixed = true
           if prefix := getAffixPrefix(*styled.Spec, baseSpec); prefix != "" {
             styled.Adjectives = append(styled.Adjectives, prefix)
           }
           return styled
         }
       }
       // Zero affixes applied (rolledTarget <= base or delta < cheapest affix):
       // keep Affixed=false and no prefix, but still apply ratio < 1.0 for
       // strictly monotonic resale across 400g-726g Crash Site drops.
       if ratio < 1.0 && !baseSpec.Worthless {
         specCopy := cloneItemSpec(baseSpec)
         specCopy.Value = resaleVal
         item.Spec = &specCopy
       }
       return item
     }
     ```

2. **Deliberate Break / Stress Check**
   - Temporarily remove the `affixPoints(*styled.Spec, baseSpec) > 0` check and feed a tiny delta (`< 3` pts) -> confirm phantom-affix test fails. Restore.
   - Temporarily pass `1.0` instead of `bal.InstanceLootValueRatio` in `internal/rooms/rooms.go:1264` -> confirm `instance_loot_ratio_test.go` fails. Restore.
   - Temporarily pass `bal.InstanceLootValueRatio` instead of `1.0` in `internal/bountyhunter/bountyhunter.go:89` -> confirm bounty hunter test fails. Restore.

3. **Green (Minimal Implementation)**
   - Implement `generateAffixedItemForTarget` and update `GenerateAffixedItem` in `internal/items/affixgen.go`.
   - Update `internal/rooms/rooms.go:1264` (`float64(bal.InstanceLootValueRatio)`), `internal/bountyhunter/bountyhunter.go:89` (`1.0`), `BountyHunterGearGoldDivisor: 3` in `config.balance.misc.go` + `_datafiles/config.yaml`, and existing test callers.
   - Run `go test -count=1 ./internal/configs/... ./internal/items/... ./internal/rooms/... ./internal/bountyhunter/... ./internal/actions/... ./internal/enchantments/...`.

4. **Refactor & Stage Exit**
   - Confirm zero duplicated affix loops remain in `affixgen.go`.
   - Update `internal/items/context.md`.

---

## Stage 3: Crash Site 8-Template Re-Baseline, Fail-Closed World Guard & Cross-Template Parity Tests

**Files touched:**
- 8 Crash Site `loot_pool` item YAMLs (`10047–10049`, `20091–20095`, exact filenames verified before editing)
- `internal/guards/instance_loot_pool_guard_test.go` (new)
- `internal/items/affixgen_test.go` (add cross-template 1500g armor & weapon parity + 400g/800g scaling tests)

1. **Red (Tests & Guards First)**
   - First grep `_datafiles/world/dogmud/` to verify none of `10047–10049` or `20091–20095` are sold in shops or dropped outside Crash Site `loot_pool` mobs.
   - Add `internal/guards/instance_loot_pool_guard_test.go`:
     - **Fail-closed, data-driven world guard:** Walks all `_datafiles/world/dogmud/rooms/*/zone-config.yaml` with `instanced: true` and all mobs in those zones carrying `loot_pool:`; parses each zone's minimum entry fee from its portal behavior (or fails closed if any `instanced: true` zone with `loot_pool` mobs has no mapped entry fee), and asserts every `loot_pool` item's template `Value <= zoneMinEntry`.
     - Confirm it FAILS immediately against the current `750–1200g` Crash Site templates (Red!).
   - Add cross-template parity tests in `internal/items/affixgen_test.go`:
     - **1500g Armor & Weapon Cross-Template Parity:** Across N=200 runs, compare mean total effective stat points (base stats above zero + rolled delta affixes) of `1500g` Crash Site drops (`20091` Hull-Plate Cuirass AND `10047` Warden's Lash) against `1500g` CE-1 crafted pieces on humble `50g` armor/weapon templates, asserting total power parity within ±15%.
     - **400g & 800g Crash Site Scaling:** Verify `400g` produces clean baseline + small positive rolls (monotonic resale) and `800g` produces solid mid-tier affixes (`~57` delta pts on `20091`).

2. **Deliberate Break / Stress Check**
   - Temporarily bump `20091` `value:` to `500` -> confirm `instance_loot_pool_guard_test.go` fails naming `20091` and `crash_site_interior`. Restore to `400`.

3. **Green (Minimal Implementation)**
   - Update the 8 Crash Site `loot_pool` item YAMLs to Spec Section 6.2's `300–400g` values and proportionate base stats (leaving all 9 Veyra capstones `40181–40189` untouched).
   - Run `go test -count=1 ./internal/items/... ./internal/guards/...`.

4. **Refactor & Stage Exit**
   - Verify `gofmt -l internal/ modules/` is clean and `go build ./...` passes.

---

## Final Verification & Smoke Plan

- **Build & Test:**
  - `gofmt -l internal/ modules/` prints nothing.
  - `go build ./...`
  - `go test -count=1 ./internal/configs/... ./internal/items/... ./internal/rooms/... ./internal/bountyhunter/... ./internal/actions/... ./internal/enchantments/... ./internal/guards/...`
- **Boot Check (detached worktree per SOP):**
  - Build `C:/tmp/dogmud-boot-check/boot-check.exe` in a detached worktree, confirm `Server Ready` and zero panics, clean up worktree.
- **CI & Ship:**
  - Branch `feat/1128-ce2-instance-loot-parity`, commit stage-by-stage, run end-of-slice **CAR** (`mode: "car"`) via `skeptics`, address any findings, push, open PR (`--repo pruuk/DOGMud --base master`), and watch all GitHub CI checks pass before merging.
- **Expected `context.md` Updates:**
  - `internal/configs/context.md`
  - `internal/items/context.md`

## Adversarial Review Log

Reviewed via Council of Skeptics BAR (`rev_46f3dc96ad6a39a3c76aedc811bd95fa`, 3 charters: `ruleset-compliance`, `intent-requirements`, `architecture-anti-sprawl`).

- **Findings & Concerns addressed (all 7 + 1 observation):**
  - `A-001`: Fixed the 400g–726g non-monotonic resale cliff by applying `valueRatio < 1.0` uniformly to zero-affix paid instance drops too (keeping `Affixed = false` and no prefix, so `380g -> 400g -> 430g` resale is strictly non-decreasing `220g -> 220g -> 237g`).
  - `A-002`: Added raw-YAML pre-validation bounds check and NaN/Inf-safe `!(v > 0 && v <= 1.0)` validation in Stage 1 & Stage 2.
  - `A-003`: Added `internal/rooms/instance_loot_ratio_test.go` + deliberate break check verifying `SpawnMob` passes `bal.InstanceLootValueRatio`.
  - `A-004`: Extracted deterministic unexported `generateAffixedItemForTarget` for flake-free boundary and resale tests.
  - `A-005`: Added both armor (`20091`) and weapon (`10047`) cross-template 1500g parity tests plus `400g` and `800g` Crash Site scaling tests in Stage 3.
  - `A-006`: Made `instance_loot_pool_guard_test.go` fail-closed across every `instanced: true` zone with `loot_pool` mobs.
  - `A-007`: Moved `BountyHunterGearGoldDivisor: 5 -> 3` into Stage 2 atomically with `GenerateAffixedItem` delta-budgeting so every stage keeps `bountyhunter` tests green.
  - `A-008`: Consolidated new tests into existing `ce1_balance_guard_test.go` and `affixgen_test.go` rather than creating extra milestone-named test files.
- **Findings disputed:** None.
