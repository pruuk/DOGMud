# CE-M2: All-Disciplines T1–T5 Material Lineup & Boss `drop_only` Tagging — Implementation Plan

**Issue:** `#1150` (Parent Epic `#1126`)
**Approved Spec:** `docs/superpowers/specs/completed/2027-01-01-ce-m2-material-lineup-design.md`
**Branch:** `feature/1150-ce-m2-material-lineup`
**Date:** 2027-01-01

---

## Overview & Stage Breakdown

This plan delivers the cohesive T1–T5 all-disciplines material catalog (**126 new YAMLs** in `_datafiles/world/dogmud/items/materials-40000/` allocated contiguously in `40234–40359`, plus **25 surgical updates** to existing materials) in **4 discrete Red/Green/Refactor stages**, with **subtested world guards written first** and **no Go engine changes**:

1. **Stage 1 — Subtested World Guards First (Red) & Existing Material Metadata Updates**
   - Add `TestMaterialCatalog_CEM2LineupCompleteness` (with 7 independent `t.Run` subtests) in `internal/guards/material_catalog_guard_test.go` (Red).
   - Tag 10 boss-exclusive T6 cores `drop_only: true` (`40174`, `40175`, `40190`–`40197`), tag `40046 Moonpetal` (`gather_condition: night`) and `40204 Stormfront Residue` (`gather_condition: storm`), and wire `40055 Cattail Down -> 40132 Bolt of River-Cloth`.
2. **Stage 2 — Metals, Stones/Whetstones, Woods/Laminates & Gems (`40234–40307`, 74 new items)**
   - Metals (`40234–40257`, 24 items, including `inlay` on Silver/Gold Ingots), Stones & Whetstones (`40258–40271`, 14 items), Woods & Laminates (`40272–40286`, 15 items), and Gems & Focus Crystals (`40287–40307`, 21 items), plus `refines_to` wiring on 7 existing raw items (`40069`, `40059`, `40062`, `40056`, `40049`, `40200`, `40025`).
   - Immediately verify existing metadata/value/tag/prefix guards (`internal/guards`) on all 74 new items before moving to Stage 3.
3. **Stage 3 — Hides/Leathers, Fibers/Cloths, Herbs/Reagents/Essences/Parchments & Cooking (`40308–40359`, 52 new items)**
   - Hides & Natural Armor (`40308–40325`, 18 items), Fibers & Cloths (`40326–40341`, 16 items, `gather_condition: night` on `Moonweave Fiber`), Herbs/Reagents/Essences/Parchments (`40342–40350`, 9 items, `gather_condition: night` on `Ghost-Orchid`), and Cooking (`40351–40359`, 9 items), plus `refines_to` wiring on 5 existing raw hides (`40051`, `40052`, `40070`, `40163`, `40205`).
   - All 7 subtests of `TestMaterialCatalog_CEM2LineupCompleteness` turn Green.
4. **Stage 4 — Docs, Detached-Worktree Boot Check, SOP #6 Live `refine` Playtest, CAR & Ship**
   - `docs/PATCH_NOTES.md`, `docs/README.md`, `docs/roadmaps/CURRENT_BACKLOG.md`, `internal/guards/context.md`, detached-worktree boot check (with full cleanup), mandatory SOP #6 live `refine` playtest, Council of Skeptics CAR, PR (`--repo pruuk/DOGMud --base master`), CI green, merge (`--merge --delete-branch`), and `refs/tags/master` check.

---

## Pre-Allocated Contiguous ID Blocks (`materials-40000/`, Gap `40234–40499`)

All new items use strict `{itemid}-{ConvertForFilename(name)}.yaml` filenames (verified via `tools/id_inventory.py` and real server boot) and non-overlapping pre-allocated blocks:

| Block | Stage | Family | Count | Existing Items Wired (`refines_to` / flags) |
|---|---|---|---:|---|
| `40234–40257` | 2 | Metals (`raw_ore` & `refined_metal`; `inlay` on Silver/Gold Ingots) | 24 | `40069 -> Basalt-Iron Ingot`, `40059 -> Lake-Iron Ingot` |
| `40258–40271` | 2 | Stones & Whetstones (`raw_stone`, `carving_stone`, `whetstone`) | 14 | `Raw Soapstone -> 40024` |
| `40272–40286` | 2 | Woods & Laminates (`raw_wood`, `refined_wood`, `laminate`) | 15 | `40062`, `40056`, `40049`, `40200` |
| `40287–40307` | 2 | Gems & Focus Crystals (`raw_gem`, `cut_gem`) | 21 | `40025 -> Cut Amethyst` |
| `40308–40325` | 3 | Hides & Natural Armor (`raw_hide`, `leather`) | 18 | `40051`, `40052`, `40070`, `40163`, `40205` |
| `40326–40341` | 3 | Fibers & Cloths (`raw_fiber`, `woven_cloth`) | 16 | `40055 -> 40132` (Stage 1) |
| `40342–40350` | 3 | Herbs, Reagents, Essences & Parchments | 9 | `40046` (`night`), `40204` (`storm`) (Stage 1) |
| `40351–40359` | 3 | Cooking (`raw_meat`, `raw_produce`, `spice`) | 9 | — |

Total: **130 new items** (`40234–40363`, including `40360–40362` gem overflow and `40363 Wild Berries` for T2 `raw_produce`) + **25 modified existing items** = **381 total** `materials-40000/` items, leaving `40364–40499` (136 IDs) free for future discipline components (`CE-6c..CE-11`).

---

## Stage 1 — Subtested World Guards First (Red) & Existing Material Metadata Updates

**Files:**
- `internal/guards/material_catalog_guard_test.go`
- `_datafiles/world/dogmud/items/materials-40000/40174-*.yaml`, `40175-*.yaml`, `40190-*.yaml`..`40197-*.yaml` (10 T6 boss cores -> `drop_only: true`)
- `_datafiles/world/dogmud/items/materials-40000/40046-moonpetal.yaml` (`gather_condition: night`)
- `_datafiles/world/dogmud/items/materials-40000/40204-stormfront_residue.yaml` (`gather_condition: storm`)
- `_datafiles/world/dogmud/items/materials-40000/40055-cattail_down.yaml` (`refines_to: 40132`)

### Red (Guards First)
1. Add `TestMaterialCatalog_CEM2LineupCompleteness` to `internal/guards/material_catalog_guard_test.go` with 7 `t.Run` subtests:
   - **`GatherableT1ToT5` (8a):** Every tiered gatherable category (all `items.IsGatherableCategory` categories excluding utilitarian `fuel`: `raw_ore`, `raw_stone`, `whetstone`, `raw_wood`, `raw_hide`, `raw_fiber`, `raw_gem`, `raw_herb`, `raw_reagent`, `raw_essence`, `raw_meat`, `raw_produce`, `spice`) has `>= 1` item with `!DropOnly && GatherCondition == ""` at every tier `1..5`.
   - **`RefinedT1ToT5` (8b):** `refined_metal`, `carving_stone`, `refined_wood`, `leather`, `woven_cloth`, `cut_gem`, `parchment` each have `>= 1` item at every tier `1..5`; `laminate` has `>= 1` item at every tier `2..5`; `inlay` has `>= 1` item at `T2..T4`.
   - **`RefinesToChains` (8c):** Every T1–T5 raw item in `{raw_ore -> refined_metal, raw_stone -> carving_stone, raw_wood -> refined_wood, raw_hide -> leather, raw_fiber -> woven_cloth, raw_gem -> cut_gem}` has `RefinesTo > 0`, and its target exists, carries the expected refined category, and matches `MaterialTier`.
   - **`UniqueComponentTags` (8d):** Every new CE-M2 item (`ItemId >= 40234 && ItemId <= 40359`) has a non-empty `ComponentTag` unique across the entire item catalog (no collision with any other item), AND no two non-`DropOnly` gatherable items (`MaterialTier >= 1`, `IsGatherableCategory`) share the same `ComponentTag`.
   - **`NoQualityPrefixes` (8e):** No `materials-40000/` item's `Name` starts with `"Poor "`, `"Standard "`, or `"Fine "` (case-insensitive).
   - **`T6DropOnlyPins` (8f):** Each pinned boss-core ID (`40174`, `40175`, `40190`–`40197`) exists with `MaterialTier == 6 && DropOnly == true`; each pinned regional T6 ID (`40166`, `40206`, `40207`) exists with `MaterialTier == 6 && DropOnly == false` (per-ID pin, not a closed-world cap against future T6 items).
   - **`GatherConditions` (8g):** `40046` (Moonpetal), `Moonweave Fiber`, and `Ghost-Orchid` carry `GatherCondition == "night"`; `40204` (Stormfront Residue) carries `GatherCondition == "storm"`.
2. Run `go test -count=1 ./internal/guards -run TestMaterialCatalog_CEM2LineupCompleteness` -> confirm Red.

### Break / Stress Verification
- Confirm `T6DropOnlyPins` fails before tagging the 10 boss cores, and `GatherConditions` fails before tagging `40046` and `40204`.

### Green (Stage 1 Subset)
- Update the 10 T6 boss-core YAMLs (`drop_only: true`), `40046-moonpetal.yaml` (`gather_condition: night`), `40204-stormfront_residue.yaml` (`gather_condition: storm`), and `40055-cattail_down.yaml` (`refines_to: 40132`).
- Run `go test -count=1 ./internal/guards -run 'TestMaterialCatalog_CEM2LineupCompleteness/(NoQualityPrefixes|T6DropOnlyPins|UniqueComponentTags)'` -> confirm Green.

---

## Stage 2 — Metals, Stones/Whetstones, Woods/Laminates & Gems (`40234–40307`)

**Files:**
- 74 new YAML files in `_datafiles/world/dogmud/items/materials-40000/` (`40234–40307`)
- 7 existing YAML updates for `refines_to` (`40069`, `40059`, `40062`, `40056`, `40049`, `40200`, `40025`)

### Authoring Rules & Immediate Stage-2 Verification
- Every item follows DOGMud's standard `materials-40000/` YAML schema:
  - `itemid`, `name` (Title Case, no `"Poor "`/`"Standard "`/`"Fine "` prefix), `namesimple`, `description` (<=80-char wrapped, no em dashes, no unquoted colons), `type: object`, `subtype: mundane`, `value` (within tier band), `is_component: true`, `component_tag` (globally unique kebab-case), `material_tier` (`1..5`), `material_categories` (including `inlay` on Silver/Gold Ingots, and both `refined_wood` + `laminate` on T2–T5 laminates), `stat_biases` (1–3 canonical keys, weights `1.2–1.8`), `vendor_categories`, and `refines_to` on raw items.
- Any one-off generator script lives in the session scratchpad (`<appDataDir>/brain/<id>/scratch/`) — never committed to the repo — and uses Go's exact `ConvertForFilename(name)` rule.
- Immediately after Stage 2 authoring, run:
  - `python tools/id_inventory.py --type items` (0 collisions)
  - `go test -count=1 ./internal/items/...` (`TestShippedWorldItemsPassValidateMaterialCatalog`)
  - `go test -count=1 ./internal/guards -run 'TestMaterialCatalog_(MetadataValid|TierValueBands|PoorStandardFine|UniqueTierExclusivity)|TestMaterialCatalog_CEM2LineupCompleteness/(UniqueComponentTags|NoQualityPrefixes|T6DropOnlyPins)'` -> all MUST PASS GREEN on the 74 new items before starting Stage 3!

---

## Stage 3 — Hides/Leathers, Fibers/Cloths, Herbs/Reagents/Essences/Parchments & Cooking (`40308–40359`)

**Files:**
- 52 new YAML files in `_datafiles/world/dogmud/items/materials-40000/` (`40308–40359`)
- 5 existing YAML updates for `refines_to` (`40051`, `40052`, `40070`, `40163`, `40205`)

### Green (Full Catalog)
- Author all 52 items using the same strict schema, `ConvertForFilename(name)` filenames, `gather_condition: night` on `Moonweave Fiber` and `Ghost-Orchid`, 3-key `stat_biases` on `Chrysalis-Carapace Leather`, and `refines_to` wiring on all raw hides/fibers.
- Run `go test -count=1 ./internal/guards -run 'TestMaterialCatalog|TestZoneGathering'` -> ALL guards (including all 7 subtests of `TestMaterialCatalog_CEM2LineupCompleteness`) MUST PASS GREEN!

### Break / Stress Verification
- Temporarily mutate one new raw ore's `refines_to` to a wrong-tier item -> confirm `RefinesToChains` fails; restore.
- Temporarily duplicate a new item's `component_tag` -> confirm `UniqueComponentTags` fails; restore.
- Temporarily remove `gather_condition: night` from `Moonweave Fiber` -> confirm `GatherConditions` fails; restore.

---

## Stage 4 — Docs, Boot Check, SOP #6 Live `refine` Playtest, CAR & Ship

**Files:**
- `docs/PATCH_NOTES.md` (SOP #3: dated, player-facing entry — no raw numbers, no em dashes)
- `docs/README.md` (index CE-M2 spec & plan)
- `docs/roadmaps/CURRENT_BACKLOG.md` (update CE-M2 status)
- `internal/guards/context.md` (document Guard 8 `TestMaterialCatalog_CEM2LineupCompleteness`)

### End-of-Plan Verification & Shipping
1. `python tools/id_inventory.py --type items` -> 0 collisions.
2. `gofmt -l internal/ modules/` -> prints nothing.
3. `go build ./...` and `go test ./internal/items/... ./internal/guards/...`.
4. `& "C:\Program Files\Git\bin\bash.exe" tools/lint.sh` -> `0 issues`.
5. `python tools/context_md_audit.py` -> `0` phantom symbols.
6. Confirm `Logging.LogToFile: false` in `_datafiles/config.yaml`.
7. Detached-worktree real server boot check (`C:/tmp/dogmud-boot-check/boot-check.exe`): confirm `ready=True`, `readies=1`, `panics=0`, then remove and prune the worktree.
8. **Mandatory SOP #6 `source-command-playtest`:** Spawn an ephemeral local playtest session, acquire newly wired existing raw materials (`Basalt-Iron Ore`, `Oak Bark`, `Skitter-shrimp Shell`), run `refine` at a crafting station, inspect the resulting `Basalt-Iron Ingot`, `Seasoned Oak Plank`, and `Chitin-Lined Leather` (verifying display names, quality prefixes, descriptions, and stacking), and confirm `0` defects.
9. Run Council of Skeptics CAR (`mode: "car"`, `diff: "origin/master..HEAD"`), resolve any actionable findings, push, open PR (`gh pr create --repo pruuk/DOGMud --base master`), verify all CI checks green (`gh pr checks <n> --repo pruuk/DOGMud --watch`), merge with `gh pr merge <n> --repo pruuk/DOGMud --merge --delete-branch`, sync `master`, check/remove stray `refs/tags/master`, and close `#1150`.
