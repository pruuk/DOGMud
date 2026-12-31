# Plan: CE-5 — Dynamic Naming, Power-Level Color Bands, Maker's Marks & Inspect Prose

- **Spec:** `docs/superpowers/specs/2026-12-30-ce5-dynamic-naming-makers-marks-inspect-design.md` (`Approved`)
- **Issue / Epic:** `#1131` (Parent: `#1126`)
- **Status:** `Approved` (Revised after Council of Skeptics BAR `rev_0ade96b68fe2684c5d08b8b89a64d948`)

## Overview & Unification Targets

CE-5 ships as **one cohesive PR** (`feature/1131-ce5-naming-colors-inspect`) across **4 tight, focused Red/Green/Refactor stages**:

1. **Stage 1:** 5 configurable gear power-level color thresholds (`GearColorCommonMin: 25`, `GearColorGoodMin: 100`, `GearColorRareMin: 300`, `GearColorEpicMin: 750`, `GearColorLegendaryMin: 2000`) with strict ascending validation in `internal/configs` + `_datafiles/config.yaml`.
2. **Stage 2a:** Gear power-level color helper (`internal/items/gear_color.go`) wired into `Item.displayNameFrom` and `usercommands/inventory.go` `Carrying:` (idempotent, zero double-wrapping, preserving authored `:colorpattern` / custom `DisplayName`).
3. **Stage 2b:** Shared `items.MaterialRootName` + `(*Item).CraftedDescription(spec)` / `EffectiveDescription(spec)` / `HasEmbeddedMaker(spec)` (`internal/items/crafted_prose.go`) wired into `longDescriptionFrom` (`look`) and `identify.template` (`appraise` & `cast identify`).
4. **Stage 3:** Maker's mark always stamped (`ShouldStampMakerName` removing `< 30` gate), pure `DynamicCraftName` (`internal/crafting/naming.go`, covering `StageComponent`, `StageSingle`, `StageAssembly` while preserving `StageCapstone` & `StageLegacy`) wired once in `CompleteCraft`, `stackIdentity` verification, and docs updates.

### Shared Helpers Reused / Unified
- `items.GearColorTag` & `items.WrapGearColor` (`internal/items/gear_color.go`) — single idempotent power-level color resolver reusing `isGearType` and `EffectiveValue()`, shared by `displayNameFrom` and `inventory.go` `Carrying:`.
- `items.MaterialRootName` (`internal/items/crafted_prose.go`) — single quality-prefix/article/suffix stripper shared by `CraftedDescription` (`internal/items`) and `DynamicCraftName` (`internal/crafting`).
- `(*Item).EffectiveDescription(spec)` & `(*Item).HasEmbeddedMaker(spec)` (`internal/items/crafted_prose.go`) — single description & maker-gating pair shared by `look` (`longDescriptionFrom`), `appraise`, and `cast identify` (`identify.template`).
- `crafting.ShouldStampMakerName` & `crafting.DynamicCraftName` — applied once inside `CompleteCraft` across all 4 craft completion sites.

---

## Stage 1: Gear Power-Level Color Band Config Knobs + Guards

**Files touched:**
- `internal/configs/config.balance.go`
- `internal/configs/config.balance.shops.go`
- `internal/configs/config.balance_test.go`
- `internal/configs/context.md`
- `_datafiles/config.yaml`

### 1. Red (Tests & Guards First)
- Add unit & shipped-config tests in `internal/configs/config.balance_test.go`:
  - Verify `_datafiles/config.yaml` explicitly declares `GearColorCommonMin: 25`, `GearColorGoodMin: 100`, `GearColorRareMin: 300`, `GearColorEpicMin: 750`, `GearColorLegendaryMin: 2000` (and `Logging.LogToFile: false`).
  - Verify `Validate()` enforces strictly ascending positive thresholds (`0 < Common < Good < Rare < Epic < Legendary`): defaults when unset/zero, resets any non-ascending/negative/zero sequence to defaults, and preserves valid custom ascending thresholds.

### 2. Deliberate Break / Stress Check
- Temporarily omit the ascending check (`Good=300, Rare=100`) → confirm test fails loudly; restore clean state.

### 3. Green (Minimal Implementation)
- Add the 5 fields with doc comments (`godoclint`), add ascending validation in `validateShops()`, and declare all 5 keys in `_datafiles/config.yaml`.
- Run: `go test ./internal/configs/...`

### 4. Refactor & Stage Exit
- `gofmt -l internal/configs/`, `go vet ./internal/configs/...`, update `internal/configs/context.md`.

---

## Stage 2a: Gear Power-Level Color Bands (`items` & `inventory`)

**Files touched:**
- `internal/items/gear_color.go`, `internal/items/gear_color_test.go`
- `internal/items/items.go`, `internal/items/items_test.go`, `internal/items/context.md`
- `internal/usercommands/inventory.go`, `internal/usercommands/inventory_golden_test.go`, `internal/usercommands/context.md`

### 1. Red (Tests & Guards First)
- **`internal/items/gear_color_test.go`:**
  - Verify `GearColorTag(item, spec)` returns `"black-bold"` (`< 25g`), `""` (`25–99g`), `"green"` (`100–299g`), `"cyan"` (`300–749g`), `"magenta-bold"` (`750–1999g`), `"yellow-bold"` (`>= 2000g`) for all combat gear types (`isGearType`).
  - Verify non-gear items (`Object`, `Potion`, `Key`, `Food`, etc.), `Worthless: true` gear, and items with authored `spec.DisplayName != ""` (including `:colorpattern`) return `""`.
  - Verify `WrapGearColor(item, spec, text)` is **idempotent** (returns `text` unchanged if `text` already contains `<ansi fg=` or `GearColorTag` returns `""` — zero double-wrapping).
  - Verify `DisplayName()` wraps plain gear names in `<ansi fg="<color>">...</ansi>` while keeping quest star and adjectives outside the inner color tag.
- **`internal/usercommands/inventory_golden_test.go`:**
  - Verify `inventory.go` `Carrying:` applies `items.WrapGearColor` to gear (with zero nested duplicate `<ansi fg=` tags), while leaving non-gear and `Poor`/`Fine` materials unchanged.

### 2. Deliberate Break / Stress Check
- Temporarily ignore `spec.DisplayName != ""` in `GearColorTag` → confirm authored `:colorpattern` preservation test fails loudly; restore clean state.

### 3. Green (Minimal Implementation)
- Implement `internal/items/gear_color.go`, wire `WrapGearColor` into `displayNameFrom` (`internal/items/items.go`) and `Carrying:` (`internal/usercommands/inventory.go`), and update any existing gear golden assertions intentionally affected by the new power-level color tags.
- Run: `go test ./internal/items/... ./internal/usercommands/...`

### 4. Refactor & Stage Exit
- `gofmt -l internal/items/ internal/usercommands/`, `go vet`, update `internal/items/context.md` and `internal/usercommands/context.md`.

---

## Stage 2b: Shared `MaterialRootName` & Crafted Description Prose (`look`, `appraise`, `identify`)

**Files touched:**
- `internal/items/crafted_prose.go`, `internal/items/crafted_prose_test.go`
- `internal/items/items.go`, `internal/items/context.md`
- `_datafiles/world/dogmud/templates/descriptions/identify.template`
- `internal/usercommands/appraise_test.go` (or identify template rendering test)

### 1. Red (Tests & Guards First)
- **`internal/items/crafted_prose_test.go`:**
  - `MaterialRootName(rawName string) string`: strips leading articles (`"a "`, `"an "`), leading quality prefixes (`"poor "`, `"fine "`, `"standard "`), and trailing material-form suffixes (`" Ingot"`, `" Bar"`, `" Ore"`, `" Plank"`, `" Timber"`, `" Strip"`, `" Hide"`, `" Pelt"`, `" Cloth"`, `" Thread"`, `" Spool"`, `" Dust"`, `" Shaving"`, `" Nodule"`, `" Vial"`, `" Flask"`), Title-casing cleanly (`"Fine Adamantium Ingot"` → `"Adamantium"`, `"a rough iron ore"` → `"Rough Iron"`).
  - `(*Item).CraftedDescription(spec ItemSpec) string`, `(*Item).EffectiveDescription(spec ItemSpec) string`, and `(*Item).HasEmbeddedMaker(spec ItemSpec) bool`:
    - **Assembly (`StageAssembly`):** Resolves component role nouns from template `GetItemSpec(rec.ItemId).NameSimple`/`Name` (lowercased, falling back to `rec.Name` if template missing — never panics, never doubles `"adamantium blade of Fine Adamantium"`), renders `"This dagger has a blade of Fine Adamantium and a handle of Fine Pearl with Ruby. The blade was made by Meirok and the handle by Duard. Assembled by Sera."`
    - **Same-maker assembly:** Collapses cleanly (`"Crafted and assembled by Meirok."`).
    - **Empty `MakerName` / empty `SubInputs` / empty `Inputs` guards:** Empty `MakerName` omits maker clauses cleanly with no dangling punctuation; empty `SubInputs` renders component gracefully without empty `"of "` clauses; empty `Inputs` falls back to `spec.Description` (`HasEmbeddedMaker == false`).
    - **Component / Single-stage (`StageComponent`, `StageSingle`):** `"Crafted from Fine Adamantium and Whetstone. Made by Meirok."` (omits descriptor for `Standard`, shows `Poor`/`Fine`).
    - **Capstone (`StageCapstone`):** `EffectiveDescription(spec)` preserves curated `spec.Description` (no material list!); `HasEmbeddedMaker == false` so `longDescriptionFrom` and `identify.template` render `Made by <MakerName>`.
    - **Legacy (`StageLegacy` / `CraftedData == nil`):** Preserves `spec.Description`, `HasEmbeddedMaker == false`.
    - **Prose guard:** Zero em dashes (`—`), zero raw balance numbers/multipliers, and zero `"salvaged"` text even when `WasSalvaged == true` and `UsedSalvagedParts == true`.
  - **`look` (`GetLongDescription`) & `identify.template` integration tests:**
    - Verify `GetLongDescription()` uses `EffectiveDescription(iSpec)` and skips duplicate `- Made by <Name>` iff `HasEmbeddedMaker(iSpec)` is true.
    - Verify `templates.Process("descriptions/identify", ...)` renders `$item.EffectiveDescription $spec` cleanly inside `Basic Info`, and renders a `Maker:` row iff `and (ne $item.MakerName "") (not ($item.HasEmbeddedMaker $spec))`.

### 2. Deliberate Break / Stress Check
- Temporarily read `rec.Name` instead of template `GetItemSpec(rec.ItemId)` for component role nouns → confirm no-doubled-material assembly prose test fails loudly.
- Temporarily include `"salvaged"` in `CraftedDescription` → confirm prose guard test fails loudly.
- Restore clean state.

### 3. Green (Minimal Implementation)
- Implement `internal/items/crafted_prose.go`, wire `EffectiveDescription` + `HasEmbeddedMaker` into `longDescriptionFrom` (`internal/items/items.go`) and `_datafiles/world/dogmud/templates/descriptions/identify.template`.
- Run: `go test ./internal/items/... ./internal/usercommands/...`

### 4. Refactor & Stage Exit
- `gofmt -l internal/items/`, `go vet ./internal/items/...`, update `internal/items/context.md`.

---

## Stage 3: Always-On Maker's Mark, `DynamicCraftName` in `CompleteCraft` & Docs

**Files touched:**
- `internal/crafting/crafting.go`, `internal/crafting/makername_stamp_test.go`
- `internal/crafting/naming.go`, `internal/crafting/naming_test.go`
- `internal/crafting/complete.go`, `internal/crafting/complete_test.go`
- `internal/crafting/context.md`
- `internal/items/stack_identity_test.go`
- `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`
- `docs/PATCH_NOTES.md`, `docs/roadmaps/CURRENT_BACKLOG.md`, `docs/README.md`

### 1. Red (Tests & Guards First)
- **`internal/crafting/makername_stamp_test.go`:**
  - Verify `ShouldStampMakerName` returns `true` for skill `0`, `15`, `30`, `100` on gear, consumables, and `IsComponent` objects, and `false` only for ordinary non-component `Object` items.
- **`internal/crafting/naming_test.go`:**
  - `DynamicCraftName`:
    - `StageComponent` (`Fine Adamantium Ingot` + `Whetstone` → `"Adamantium Blade"`, skipping utilitarian `whetstone`, NO `"Fine"` in name).
    - `StageSingle` (`Fine Adamantium Ingot` + `Whetstone` → `"Adamantium Dagger"`).
    - `StageAssembly` & nested 3-stage component chain (`Adamantium Blade` + `Pearl Hilt` → `"Adamantium Dagger"`, picking highest-`Value` then highest-`MaterialTier` then first-declared component recursively, falling back to `rec.Name` if template missing).
    - Utilitarian-only fallback (when ALL inputs are utilitarian, picks highest-`Value` input rather than returning `""`).
    - No doubled material prefix (`"Iron Dagger"` stays `"Iron Dagger"`).
    - `StageCapstone` and `StageLegacy` return `""`.
- **`internal/crafting/complete_test.go`:**
  - Verify `CompleteCraft` stamps `out.Spec.Name = dynamicName` for `StageComponent`/`StageSingle`/`StageAssembly`, clears literal non-`:` `out.Spec.DisplayName` while preserving `:colorpattern` `DisplayName`, preserves `out.Spec.NameSimple` as base noun, leaves `StageCapstone` and `StageLegacy` names & descriptions untouched, and stamps `out.MakerName` at skill 0.
- **`internal/items/stack_identity_test.go`:**
  - Verify two identically crafted `Adamantium Daggers` by the same crafter share `stackIdentity`, while `Iron Dagger` vs `Adamantium Dagger` stay distinct.

### 2. Deliberate Break / Stress Check
- Temporarily include `"Fine "` in `DynamicCraftName` → confirm no-quality-in-name test fails loudly.
- Temporarily rename `StageCapstone` outputs → confirm capstone preservation test fails loudly.
- Restore clean state.

### 3. Green (Minimal Implementation)
- Update `ShouldStampMakerName` in `internal/crafting/crafting.go` (remove `if craftSkill < 30`).
- Implement `internal/crafting/naming.go` (`DynamicCraftName`) reusing `items.MaterialRootName` and wire it once into `CompleteCraft` (`internal/crafting/complete.go`).
- Update `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md` (record Q1–Q4 rulings), `docs/PATCH_NOTES.md` (dated entry, no raw numbers, no em dashes), `docs/roadmaps/CURRENT_BACKLOG.md` (mark CE-5 `#1131` Done), `docs/README.md` (index CE-5 spec & plan), and `internal/crafting/context.md`.
- Run: `go test ./internal/crafting/... ./internal/items/... ./internal/hooks/... ./internal/actions/... ./internal/usercommands/...`

### 4. Refactor & Stage Exit
- Verify zero duplicated suffix stripping or description logic across `items` and `crafting`.

---

## Final Verification & Smoke Plan

- **Build & Test:**
  - `gofmt -l internal/ modules/` (empty)
  - `go build ./...`
  - `go test ./internal/configs/... ./internal/items/... ./internal/crafting/... ./internal/actions/... ./internal/hooks/... ./internal/usercommands/... ./internal/guards/...`
  - `go test . -run "TestEveryItemHolderIsASweepRootOrTransient|TestItemWalkersVisitEveryItemField"`
  - `& "C:\Program Files\Git\bin\bash.exe" tools/lint.sh` (`0 issues`)
  - `python tools/context_md_audit.py`
- **Boot Check (SOP #5):**
  - Confirm `Logging.LogToFile: false` in `_datafiles/config.yaml`.
  - Detached-worktree boot check (`C:/tmp/dogmud-boot-check/boot-check.exe`) confirming `Server Ready` and `0` panics, then clean up worktree.
- **Mandatory Playtest Gate (SOP #6):**
  - *(If running any local non-ephemeral smoke test, clear only `_datafiles/world/dogmud/{rooms,mobs}.instances`, never `shops/`/`guilds/`/`moderation/`.)*
  - Run `source-command-playtest` against local `--checkout` verifying gear power-level color bands in `inventory`/`look`, maker's mark stamping below skill 30 on a crafted item, and `look` / `appraise` / `cast identify` rendering cleanly with zero template errors. Never commit or display `tools/playtest/targets.yaml`.
- **End-of-Slice CAR:**
  - Run Council of Skeptics CAR (`skeptics_start_review`, `mode: "car"`, `diff: "master..HEAD"`) before pushing PR.
- **CI & Ship:**
  - Push `feature/1131-ce5-naming-colors-inspect`, open PR (`gh pr create --repo pruuk/DOGMud --base master`), verify all GitHub CI checks pass (`gh pr checks <n> --repo pruuk/DOGMud --watch`), merge (`gh pr merge <n> --repo pruuk/DOGMud --merge --delete-branch`), check/remove stray `refs/tags/master` on `origin`, verify `#1131` closed (`gh issue view 1131 --repo pruuk/DOGMud`).
- **Expected `context.md` Updates:**
  - `internal/configs/context.md`, `internal/items/context.md`, `internal/crafting/context.md`, `internal/usercommands/context.md`.

## Adversarial Review Log (`rev_0ade96b68fe2684c5d08b8b89a64d948`)
- **Findings addressed (6/6):**
  - `A-001`: Made `items.MaterialRootName` strip leading quality prefixes (`poor`/`fine`/`standard`) as well as articles and material-form suffixes.
  - `A-002`: Added Stage 3 Red tests for `StageSingle` naming, tie-breaking, utilitarian-only fallback, and `CompleteCraft` capstone/legacy guards.
  - `A-003`: Added nil-template fallbacks (`GetItemSpec(rec.ItemId) == nil` → `rec.Name`) and explicit `spec` parameter on `CraftedDescription(spec)`.
  - `A-004`: Added empty-`Inputs`/`MakerName`/`SubInputs` guards and single shared `(*Item).HasEmbeddedMaker(spec)` helper across `longDescriptionFrom` and `identify.template`.
  - `A-005`: Split Stage 2 into Stage 2a (gear color bands) and Stage 2b (crafted description prose).
  - `A-006`: Added explicit `CURRENT_BACKLOG.md` updates and instance-save wipe reminder.
- **Concerns addressed (1/1):**
  - `A-007`: Made `WrapGearColor` idempotent (zero double-wrapping when text already carries `<ansi fg=`) with golden test coverage.
- **Observations noted (1/1):**
  - `A-008`: Kept `GearColor*Min` validation in `validateShops()` alongside all other CE-1/CE-3/CE-4 balance knobs per existing codebase convention.
