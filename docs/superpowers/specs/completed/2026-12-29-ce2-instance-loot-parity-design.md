# Spec: CE-2 — Instance Loot Generation & Crashed Ship (1500g) Parity

- **Issue / Epic:** `#1128` (Parent: `#1126`)
- **Status:** `Approved` (Revised after Council of Skeptics BAR `rev_5245bfb11ab30450cfa44325b5264f3a` and owner progression-ladder sanity check)
- **Roadmap:** `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`
- **Depends on:** CE-1 (`#1127`, merged in PR `#1140`)

## 1. Intent

Unify instanced-zone loot generation (`internal/items/affixgen.go`) onto CE-1's
cliff-free `ApplyValueStats` stat-budget pipeline and re-baseline Crash Site
Interior's `loot_pool` templates so a **1500g Crash Site entry** lands in true
statistical parity with a top-roll skill-100 non-capstone craft (~1500g final
value), without turning paid instances into a risk-free vendor gold printer or
weakening bounty hunters or capstones.

Today, `GenerateAffixedItem` ignores `baseSpec.Value` and adds the full
`CalcLootBudget(goldPaid, 7.0)` points *on top of* Crash Site's already-massive
`750–1200g` templates (double-dipping to ~450–510 effective stat points at
1500g entry, equivalent to a ~4,000–5,300g craft), while stamping resale values
via linear `GoldPerAffixPoint` that diverge sharply between Arena/Oasis
(`~863g`) and Crash Site (`~1713g`).

## 2. Verified Facts

- `internal/rooms/instances.go:474,487` — Paid instances (`instance_arena` min
  `100g`, `instance_planar_oasis` min `100g`, `crash_site_interior` min `400g`)
  stamp `gold_paid` on ephemeral rooms. `internal/rooms/rooms.go:1250-1277`
  (`SpawnMob`) calls `items.GenerateAffixedItem` for each item in `mob.LootPool`.
- `_datafiles/world/dogmud/items/` — Arena/Oasis `loot_pool` templates have
  `baseSpec.Value = 20–90g`. Crash Site Interior's 8 `loot_pool` templates
  (`10047`, `10048`, `10049`, `20091`, `20092`, `20093`, `20094`, `20095`)
  have `baseSpec.Value = 750–1200g` with endgame base stats (`Hull-Plate
  Cuirass`: `1200g`, mit `16/8/5`, `vit +8, str +4`; `Relic Sidearm`: `950g`,
  `DM 2.20`).
- `internal/items/affixgen.go:153-231` — CE-1 introduced `CalcValueBudgetDelta`
  and `ApplyValueStats`, which spend `CalcLootBudget(finalValue, scalar) -
  CalcLootBudget(baseSpec.Value, scalar)` points. `GenerateAffixedItem` still
  spends `CalcLootBudget(goldPaid, scalar)` directly (ignoring `baseSpec.Value`)
  and stamps `AffixValue(specCopy, baseSpec, goldPerPoint)`.
- `internal/bountyhunter/bountyhunter.go:41-46,89` — Computes
  `statpool = clamp(250 + bountyGold*0.25, 300, 500)`, `gg = statpool /
  BountyHunterGearGoldDivisor` (`60–100g` at divisor `5`), and calls
  `GenerateAffixedItem` on 8 templates (`10037`, `20080–20086`, base `5–15g`).
- `_datafiles/world/dogmud/items/materials-40000/40181–40189` — All 9 Veyra
  capstones (including The Blackrazor `40183` and Aegis of Mockery `40185`) are
  crafted `learn_only` / `require_own_components` / `not_salable` items, not
  direct `loot_pool` drops.
- `internal/configs/config.balance.go` vs `_datafiles/config.yaml` —
  `LootBudgetScalar` (`7.0`), `GoldPerAffixPoint` (`3.0`), and
  `BountyHunterGearGoldDivisor` (`5`) are shipped in `_datafiles/config.yaml`;
  `InstanceStatPoolCap` (`50000`) is currently absent from `_datafiles/config.yaml`.

## 3. Prior Art & Unification Plan

- **Single `GenerateAffixedItem` entry point (`internal/items/affixgen.go`):**
  Update `GenerateAffixedItem(baseItemId int, goldPaid int, scalar float64, valueRatio float64) Item`
  in place (no dual wrapper sprawl) to route directly through `ApplyValueStats`
  + `CalcValueBudgetDelta`. Both instance loot and CE-1 crafted gear then share
  the exact same delta-budget and affix-rolling core. Keep `AffixValue` intact
  as a standalone helper for `internal/enchantments` pre-CE-1 fallback.
- **Explicit resale ratio per caller (`InstanceLootValueRatio` vs `1.0`):**
  - Paid instanced zones (`internal/rooms/rooms.go:1264`) pass
    `InstanceLootValueRatio` (config knob, default `0.55`, shipped `0.55` in
    `_datafiles/config.yaml`) to decouple instance-drop resale value from stat
    budget and curb vendor farming.
  - Bounty hunters (`internal/bountyhunter/bountyhunter.go:89`) are NOT paid
    portal instances and pass `valueRatio = 1.0`, preserving their drop values
    while tuning `BountyHunterGearGoldDivisor` from `5` to `3` to preserve
    their ~43–75 delta-point combat strength.
- **Crash Site `loot_pool` templates (`10047–10049`, `20091–20095`):**
  Re-baseline their template `Value` to `300–400g` (at or below Crash Site's
  `400g` minimum entry) with proportionate base stats, eliminating the
  ~190–240-point double-dip while keeping Crash Site gear stronger than
  Arena/Oasis at low entries.

## 4. User Rulings

- **Q1 (Unifying `GenerateAffixedItem` + Crash Site templates):** Route
  `GenerateAffixedItem` through `ApplyValueStats` AND re-baseline Crash Site's
  8 `loot_pool` templates to ~`300–400g` base value (matching Crash Site's
  `400g` min entry) with proportionate base stats?
  → **Ruling:** Yes (Option A).
- **Q2 (Instance drop resale value vs. vendor-farm risk):** Decouple stat-budget
  parity from resale value on instance drops via a config-driven ratio
  (`InstanceLootValueRatio`) so a 1500g instance drop has 100% stat parity with
  a 1500g craft without turning paid instances into a gold printer?
  → **Ruling:** Yes (Option A).
- **Q3 (Bounty hunter gear parity):** Adjust `BountyHunterGearGoldDivisor` from
  `5` to `3` in `_datafiles/config.yaml` so bounty hunters stay equally
  dangerous under delta-budgeting?
  → **Ruling:** Yes.
- **Grandfathering (Roadmap Ruling + 2026-12-29 Sanity Check):** Existing
  player-owned items (including Meirok's prod double-dipped Crash Site gear,
  which becomes legacy unobtainium, and all capstones like Blackrazor) stay
  grandfathered as-is.

## 4.1 Progression Sanity-Check Summary (2026-12-29 Mockup)

Verified across a visual progression ladder comparing CE-1 crafting (Bad /
Decent / Good / Great rolls across Early/Mid/Advanced/Endgame/Capstone),
CE-2 instance loot (Arena, Planar Oasis, Crash Site), and Meirok's prod gear
(`_datafiles/world/dogmud/users/3.yaml`):

- **1500g Parity:** Great-roll skill-100 endgame craft (`800g` mats × `1.875x`
  = `1500g`, **~262 total pts**) lands in tight parity with a `1500g` Crash
  Site drop (**227–239 total pts** on re-baselined `300–400g` templates, down
  from the old double-dipped `408–452` pts).
- **Midgame Un-bloat:** `300g` Oasis drops land at **~140 total pts** (matching
  Mid/Advanced crafting) and `600g` Oasis drops at **~190 total pts**, cleanly
  below `1500g` endgame crafting & Crash Site (and below Meirok's old
  double-dipped ~325–670g Oasis gear at `189–223` pts).
- **Vendor Faucet:** `1500g` Crash Site drop stamps `825g` (`0.55x`) → `~412g`
  shop buyback; `1500g` craft stamps `1500g` → `~750g` buyback (below `800g`
  raw mat cost).
- **Carry-Forward Note for CE-6..CE-8:** Generic starter gear templates should
  use low base values (`~10–15g`) so Common-tier (`5g`) crafts roll cleanly
  around `0` to `+15` pts rather than going negative against a `50g` template.

## 5. What the User Gets

- **True 1500g crafting vs. Crash Site parity:** A top-roll skill-100
  non-capstone craft (~1500g final value) and a 1500g Crash Site entry drop
  both land on the same `CalcLootBudget(1500, 7.0) = 271`-point total power
  curve — neither strictly dominates the other.
- **Smooth scaling across every instanced zone:** Arena (`100g+`), Planar Oasis
  (`100g+`), and Crash Site (`400g+`) scale continuously from their minimum
  entry fees with zero double-dipping and zero affix dead zones.
- **Curbed vendor-farming & intact bounty hunters:** Paid instance drops carry
  `InstanceLootValueRatio` (`0.55`) resale valuation across the entire entry
  range (retuned with drop rates in CE-12), while bounty hunters keep both
  their combat strength and drop values.
- **Zero disruption to existing gear:** All persisted affixed/enchanted
  player-owned items and all 9 Veyra capstones remain untouched.

## 6. Design Outline

### 6.1 Unified `GenerateAffixedItem` Flow (`internal/items/affixgen.go`)
- Single signature:
  `GenerateAffixedItem(baseItemId int, goldPaid int, scalar float64, valueRatio float64) Item`
- When `goldPaid <= 0`:
  - Returns plain `items.New(baseItemId)` (`Affixed: false`, `Spec: nil`).
- When `goldPaid > 0`:
  1. Roll Gaussian variance on the target value:
     `rolledTarget := max(round(dice.RollStat(float64(goldPaid)).Value), 1)`.
  2. Floor at template base so low entry fees never apply negative penalties to
     instance drops: `statTarget := max(rolledTarget, baseSpec.Value)`.
  3. Compute `deltaBudget := CalcValueBudgetDelta(statTarget, baseSpec.Value, scalar)`.
  4. If `deltaBudget <= 0`: return plain `items.New(baseItemId)` (`Affixed: false`,
     `Spec: nil`).
  5. Call `ApplyValueStats(item, statTarget, ValueStatOptions{Scalar: scalar})`
     to spend `deltaBudget` positive affix points through the exact same shared
     loop as CE-1 crafting.
  6. **Actual-affix guard & monotonic resale:** Verify
     `item.Spec != nil && affixPoints(*item.Spec, baseSpec) > 0`. If
     `deltaBudget` was zero or too small to purchase even the cheapest affix
     (e.g. `< 3` pts), keep `Affixed: false` and add no prefix adjective —
     never emit a phantom `Affixed: true` item with zero bonuses — while still
     applying `ratio < 1.0` to `Spec.Value` on paid instance drops so resale
     value stays strictly monotonic across `400g–726g` Crash Site runs (no
     value cliff where a weaker plain drop sells for more than a stronger
     affixed drop).
  7. **Resale value scaling:** Clamp `ratio := valueRatio` to `(0, 1.0]`
     (defaulting to `1.0` if `<= 0` or `> 1.0`) and stamp:
     `item.Spec.Value = max(1, round(float64(statTarget) * ratio))`
     (no `baseSpec.Value` floor override, so `InstanceLootValueRatio` applies
     smoothly across 400g–1500g Crash Site runs alike). Note that `Spec.Value`
     is the item's live gold value for shops and salvage; stat power is already
     baked into the rolled `Spec` fields.
  8. Mark `item.Affixed = true` and append the dominant prefix from
     `getAffixPrefix(*item.Spec, baseSpec)` to `item.Adjectives`.
- Callers:
  - `internal/rooms/rooms.go:1264` passes `float64(bal.InstanceLootValueRatio)`.
  - `internal/bountyhunter/bountyhunter.go:89` passes `1.0`.

### 6.2 Crash Site Interior `loot_pool` Template Re-Baseline
Re-baseline the 8 Crash Site `loot_pool` item YAMLs (`_datafiles/world/dogmud/items/`)
so base `Value` sits in `300–400g` (at or below Crash Site's `400g` minimum
entry) with proportionate base stats (~85–110 base stat points, matching
`CalcLootBudget(300..400, 7.0) = 121..140` pts minus slot/flavor allowance):

| ItemId | Name | Slot / Type | Old Value / Stats | New Value / Stats |
|---|---|---|---|---|
| `10047` | Warden's Lash | `weapon/bludgeoning` | `900g`, `DM 1.20` | `350g`, `DM 1.05` |
| `10048` | Coldlight Lance | `weapon/staff` | `950g`, `DM 0.80 / SpellDM 1.60` | `375g`, `DM 0.70 / SpellDM 1.35` |
| `10049` | Relic Sidearm | `weapon/shooting` | `950g`, `DM 2.20` | `375g`, `DM 1.45` |
| `20091` | Hull-Plate Cuirass | `body/wearable` | `1200g`, mit `(16,8,5)`, `vit+8 str+4` | `400g`, mit `(10,5,3)`, `vit+4 str+2` |
| `20092` | Grey Warden Helm | `head/wearable` | `800g`, mit `(10,6,4)`, `per+6 wil+4` | `325g`, mit `(6,4,2)`, `per+3 wil+2` |
| `20093` | Filament Weave Gloves | `gloves/wearable` | `750g`, mit `(8,5,3)`, `dex+6 str+3` | `300g`, mit `(5,3,2)`, `dex+3 str+2` |
| `20094` | Coldlight Mantle | `back/wearable` | `900g`, mit `(6,9,6)`, `wil+8 cha+4` | `350g`, mit `(4,6,4)`, `wil+4 cha+2` |
| `20095` | Warden-Step Greaves | `legs/wearable` | `850g`, mit `(12,6,4)`, `dex+6 vit+5` | `325g`, mit `(7,4,2)`, `dex+3 vit+3` |

- Verify during implementation that none of these 8 IDs are sold by shops or
  dropped outside Crash Site Interior `loot_pool` mobs. All persisted affixed
  or enchanted player-owned copies carry their own `Spec` snapshot and remain
  untouched; all 9 Veyra capstones (`40181–40189`) are untouched.

### 6.3 Config Updates (`internal/configs`, `_datafiles/config.yaml`)
- Add `InstanceLootValueRatio` (`ConfigFloat`, default `0.55`, validated to
  `(0, 1.0]`, shipped `0.55` in `_datafiles/config.yaml`).
- Explicitly surface `InstanceStatPoolCap` (`50000`) in `_datafiles/config.yaml`.
- Update `BountyHunterGearGoldDivisor` from `5` to `3` in `_datafiles/config.yaml`
  and `internal/configs/config.balance.misc.go`.

## 7. Agent Post-Brainstorm Decisions

- Surfaced `InstanceStatPoolCap` (`50000`) explicitly in `_datafiles/config.yaml`.
- Kept `AffixValue` intact for `internal/enchantments` pre-CE-1 fallback.
- Incorporated Council of Skeptics BAR (`rev_5245bfb11ab30450cfa44325b5264f3a`)
  fixes: single `GenerateAffixedItem(..., valueRatio)` entry point (no wrapper
  sprawl), cross-template total-power parity test (non-tautological), dynamic
  world guard across ALL `instanced: true` zones + Arena/Oasis regression tests,
  removing the `baseSpec.Value` floor override on `InstanceLootValueRatio`,
  passing `valueRatio = 1.0` for bounty hunters with exact `[43, 75]` delta-point
  test bounds, and guarding against phantom `Affixed = true` when `affixPoints == 0`.

## 8. Scope / Out of Scope

- **In scope (CE-2):**
  - Unifying `GenerateAffixedItem` onto `ApplyValueStats` + `CalcValueBudgetDelta`
    with `valueRatio` resale scaling and zero-affix guard.
  - Re-baselining the 8 Crash Site Interior `loot_pool` item YAMLs (`10047–10049`,
    `20091–20095`) to `300–400g` with proportionate base stats (after verifying
    no shop/non-instance drop sources).
  - Updating `BountyHunterGearGoldDivisor` (`5 -> 3`), adding
    `InstanceLootValueRatio` (`0.55`), and surfacing `InstanceStatPoolCap`
    (`50000`) in `internal/configs` and `_datafiles/config.yaml`.
  - Cross-template 1500g parity tests, Arena/Oasis tests, Bounty Hunter tests,
    and dynamic instanced-zone world guards.
- **Out of scope (deferred to later slices):**
  - Migrating Crash Site material drops (`40169–40196`) onto the 6-tier
    material catalog (CE-3).
  - Tuning Core Guardian or mob `LootPool` drop rates / mob counts and full
    multi-mob vendor-payout economics (CE-12 Monte Carlo pass).
  - Reworking Veyra capstone recipes or stats (CE-6..CE-11).
  - Modifying existing grandfathered player-owned items.

## 9. Testing & Guards (Belt and Suspenders)

- **Guards:**
  - Config presence & range guard verifying `InstanceLootValueRatio` (`0 < x <= 1.0`),
    `InstanceStatPoolCap` (`> 0`), and `BountyHunterGearGoldDivisor` (`> 0`)
    are explicitly present in `_datafiles/config.yaml` and validate cleanly.
  - **Data-driven instanced-zone `loot_pool` guard:** Scans EVERY mob in EVERY
    `instanced: true` zone (`instance_arena`, `instance_planar_oasis`,
    `crash_site_interior`) and verifies every `loot_pool` item's template
    `Value` is `<=` that zone's minimum entry fee (`100g` Arena/Oasis, `400g`
    Crash Site), preventing future double-dipping regressions automatically.
- **Tests:**
  - **Cross-Template 1500g Parity Test:** Compares mean total effective stat
    points (base stats above zero + rolled delta affixes) across N=200 runs of
    a 1500g Crash Site drop (`20091` Hull-Plate Cuirass, base `400g`) against a
    1500g CE-1 crafted piece on a humble armor template (base `50g`), verifying
    true total-power parity (no double-dipping).
  - **Arena & Planar Oasis Regression Tests:** Verify Arena (`100g`, `400g`)
    and Oasis (`100g`, `600g`) `loot_pool` drops roll positive delta budgets,
    apply `InstanceLootValueRatio` (`0.55`), and set `Affixed = true` with valid
    prefixes.
  - **Zero-Affix & Small-Delta Safety Tests:** `goldPaid <= 0`,
    `rolledTarget <= baseSpec.Value`, and tiny positive deltas (`< 3` pts,
    insufficient for any affix) all return plain non-affixed items (`Affixed == false`,
    `Spec == nil`).
  - **Resale Ratio Test:** Across `400g`, `800g`, and `1500g`, verify
    `item.Spec.Value == max(1, round(statTarget * 0.55))` (no `baseSpec.Value`
    floor override) and `<= statTarget`.
  - **Bounty Hunter Calibration Test:** Verify `bountyhunter` with divisor `3`
    and `valueRatio = 1.0` produces `gg` in `[100, 166]`, delta affix budgets in
    `[43, 75]` pts across the `5–15g` bounty hunter templates, and un-discounted
    resale values.
  - **Regression:** Update `affixgen_test.go` for the unified contract; verify
    `internal/configs`, `internal/items`, `internal/rooms`,
    `internal/bountyhunter`, `internal/actions`, `internal/enchantments`, and
    `internal/guards` all pass.

## 10. Definition of Done

- [ ] `GenerateAffixedItem` runs through `ApplyValueStats` +
      `CalcValueBudgetDelta` with zero double-dipping and zero phantom
      zero-affix items.
- [ ] Cross-template testing proves a 1500g Crash Site entry drop and a 1500g
      CE-1 crafted item land in statistical total-power parity.
- [ ] Crash Site's 8 `loot_pool` templates (`10047–10049`, `20091–20095`) are
      re-baselined to `300–400g` with proportionate base stats, protected by a
      data-driven world guard covering all `instanced: true` zones.
- [ ] Paid instance drops apply `InstanceLootValueRatio` (`0.55` in
      `_datafiles/config.yaml`) smoothly across all entry tiers, while bounty
      hunters pass `1.0` with `BountyHunterGearGoldDivisor: 3` to retain their
      combat strength and drop values.
- [ ] All existing persisted player-owned items and all 9 Veyra capstones
      remain untouched.
