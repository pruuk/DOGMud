# Spec: CE-5 — Dynamic Naming, Power-Level Color Bands, Maker's Marks & Inspect Prose

- **Issue / Epic:** `#1131` (Parent: `#1126`)
- **Status:** `Approved` (Revised after Council of Skeptics BAR `rev_df5ea9399d050740e663f9be87efc0d1` + owner color-band & description rulings)
- **Roadmap:** `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`
- **Depends on:** CE-1 (`#1127`, PR `#1140`), CE-2 (`#1128`, PR `#1141`), CE-3 (`#1129`, PRs `#1143` & `#1144`), CE-4 (`#1130`, PR `#1145`)

## 1. Intent

Give all gear (both crafted and instance drops) an at-a-glance **power-level
color band** driven by `EffectiveValue()` and configurable gold thresholds in
`_datafiles/config.yaml`; give staged crafted components and finished items
punchy `<PrimaryMaterial> <BaseName>` names (`Adamantium Dagger`, zero quality
clutter in the name); always stamp the crafter's maker's mark on gear,
consumables, and components; and generate natural component/material/maker
prose that **replaces** generic template descriptions on regular staged crafts
across `look`, `appraise`, and `cast identify` — while keeping curated
capstones (`StageCapstone`) intact and omitting salvaged-wear labels entirely.

## 2. Verified Facts

- `internal/crafting/complete.go:190-330` — `CompleteCraft` is the single pure
  completion seam shared by all 4 crafting call sites (player instant, player
  timed, mob timed, shopkeeper autonomous). It already stamps `CraftedData`
  (`CraftStage`, `RollMultiplier`, `BatchSize`, `Inputs` with `ItemId`, `Name`,
  `CraftStage`, `MakerName`, `Quality`, `Value`, `Quantity`, `SubInputs`) and
  calls `stampCraftedOutput` → `ShouldStampMakerName`.
- `internal/crafting/crafting.go:959-971` — `ShouldStampMakerName(craftSkill, spec)`
  currently requires `craftSkill >= 30` and `spec.Type != items.Object || spec.IsComponent`.
  `internal/characters/masterwork.go:9` checks `itm.CraftSkill >= skillMin`
  independently of `ShouldStampMakerName`.
- `internal/items/affixgen.go:99-108` — `isGearType(t ItemType) bool` already
  defines the canonical set of combat gear slots (`Weapon`, `Offhand`, `Head`,
  `Neck`, `Body`, `Belt`, `Gloves`, `Ring`, `Wrist`, `Back`, `Shoulders`,
  `Legs`, `Feet`, `Tail`).
- `internal/items/items.go:242-326,515-580` — `GetLongDescription()` /
  `longDescriptionFrom(iSpec)` renders item descriptions for `look <item>`, and
  `displayNameFrom(spec)` renders item display names (supporting `:colorpattern`
  and custom `spec.DisplayName` overrides).
- `_datafiles/world/dogmud/templates/descriptions/identify.template` — Shared
  template rendered by BOTH `appraise <item>` (`internal/usercommands/appraise.go:129`)
  and `cast identify <item>`, receiving `.Item` (`*items.Item`) and `.ItemSpec`
  (`*items.ItemSpec`).
- `internal/items/stack_identity.go:86` — `MakerName` is already part of
  `stackIdentity`.

## 3. Prior Art & Unification Plan

- **Single Gear Power-Level Color Helper (`internal/items/gear_color.go`):**
  Pure helper `GearColorBand(item *Item, spec ItemSpec) (fg string, label string)`
  reusing `isGearType(spec.Type)`, `item.EffectiveValue()`, and 5 configurable
  thresholds in `configs.GetBalanceConfig()`. Applied in `displayNameFrom`
  (when `spec.DisplayName == ""` so curated `:colorpattern` / authored display
  names are preserved) and exposed for plain-text/colorblind labeling in
  `identify.template` if desired.
- **Single Shared Material-Root Helper (`internal/items/crafted_prose.go`):**
  Export `items.MaterialRootName(rawName string) string` in leaf package
  `internal/items` so BOTH `internal/crafting/naming.go` (`DynamicCraftName`)
  and `internal/items/crafted_prose.go` (`CraftedDescription`) share ONE
  canonical suffix-stripping and article-stripping implementation.
- **Single Dynamic Naming Helper (`internal/crafting/naming.go`):**
  Pure function `DynamicCraftName(baseSpec items.ItemSpec, stage string, inputs []items.CraftInputRecord) string`
  called once inside `CompleteCraft` across all 4 craft completion sites.
- **Single Crafted Description Helper (`internal/items/crafted_prose.go`):**
  Method `(*Item).CraftedDescription() string` (and `EffectiveDescription(spec ItemSpec) string`)
  shared by ALL THREE inspection surfaces:
  1. `look <item>` (`internal/items/items.go:longDescriptionFrom`)
  2. `appraise <item>` (`_datafiles/world/dogmud/templates/descriptions/identify.template`)
  3. `cast identify <item>` (same `identify.template`)
- **Single Maker's Mark Predicate (`internal/crafting/crafting.go:ShouldStampMakerName`):**
  Remove the `craftSkill < 30` gate in this one shared function.

## 4. User Rulings

- **Q1 (Naming Format & Capstone Material Omission):**
  - Regular staged items (`StageComponent`, `StageSingle`, `StageAssembly`):
    punchy `<PrimaryMaterial> <BaseName>` with **no quality prefix in the
    name** (e.g., `Adamantium Dagger`, `Steel Blade`).
  - Capstones (`StageCapstone`): keep curated template names and descriptions
    untouched and **omit material lists**; still show maker's mark.
  → **Ruling:** Confirmed.
- **Q2 (Salvaged-Wear Labeling):**
  - Cut salvaged-wear labels completely from item names and inspect prose.
  → **Ruling:** Confirmed.
- **Q3 (Maker's Mark Always Shown):**
  - Always stamp and display the maker's mark in the description (removing the
    skill-30 gate in `ShouldStampMakerName`, while keeping `Type != Object || IsComponent`).
  → **Ruling:** Confirmed.
- **Q4 (Gear Power-Level Color Bands & Crafted Description Replacement):**
  - Color-band **all gear** (both crafted and instance drops) into 6 power
    tiers (`grey → white → green → cyan → purple → gold`) driven by
    `EffectiveValue()` with configurable gold thresholds in
    `_datafiles/config.yaml` (preserving authored `:colorpattern` / custom
    `DisplayName` on curated items).
  - For regular staged crafted items (`StageComponent`, `StageSingle`,
    `StageAssembly`), the generated component/material/quality/maker blurb
    **replaces** the generic template description across `look`, `appraise`,
    and `identify` (no separate `Workmanship: <Word>` line — the color band
    conveys overall power level).
  → **Ruling:** Confirmed.

## 5. What the User Gets

- **At-a-glance gear power color across the whole game:** Every piece of gear
  (crafted or dropped) renders in its power-level color band (`grey` starter →
  `white` common → `green` good → `cyan` rare → `purple` epic/Crashed Ship →
  `gold` legendary/capstone) based on configurable `EffectiveValue()` thresholds.
- **Punchy, unmistakable crafted names:** Crafted gear and components are named
  `<PrimaryMaterial> <BaseName>` (`Adamantium Dagger`, `Steel Blade`) with zero
  quality clutter, while curated capstones (`Blackrazor`, `Aegis of Mockery`)
  keep their iconic names and lore.
- **Generated crafted descriptions replacing drop boilerplate across `look`, `appraise`, and `identify`:**
  - Assembly example: *"This dagger has a blade of Fine Adamantium and a handle
    of Fine Pearl with Ruby. The blade was made by Meirok and the handle by
    Duard. Assembled by Sera."*
  - Component / single-stage example: *"Crafted from Fine Adamantium and
    Whetstone. Made by Meirok."*
  - Capstone example: Curated lore description + *"Made by Sera."* (no material list).
- **Maker's marks from day one** and **zero salvaged-wear clutter**.

## 6. Design Outline

### 6.1 Gear Power-Level Color Bands (`internal/configs`, `_datafiles/config.yaml`, `internal/items/gear_color.go`)
- Add 5 strictly ascending integer thresholds to `Balance` and `_datafiles/config.yaml`:
  - `GearColorCommonMin` (`ConfigInt`, shipped `25`) — `< 25g` → `black-bold` (grey)
  - `GearColorGoodMin` (`ConfigInt`, shipped `100`) — `[25, 100)` → default/white (no extra color override)
  - `GearColorRareMin` (`ConfigInt`, shipped `300`) — `[100, 300)` → `green`
  - `GearColorEpicMin` (`ConfigInt`, shipped `750`) — `[300, 750)` → `cyan`
  - `GearColorLegendaryMin` (`ConfigInt`, shipped `2000`) — `[750, 2000)` → `magenta-bold` (purple); `>= 2000` → `yellow-bold` (gold)
- Validation in `validateShops()`: enforce `0 < Common < Good < Rare < Epic < Legendary` (resetting to defaults if invalid/out-of-order, with strict unit tests and shipped-config guard).
- `GearColorTag(item *Item, spec ItemSpec) string` in `internal/items/gear_color.go`:
  - Returns `""` for non-gear (`!isGearType(spec.Type)`), worthless items (`spec.Worthless`), or items with an explicit authored `spec.DisplayName != ""` (preserving `:colorpattern` and curated display names).
  - Computes `val := item.EffectiveValue()` and returns the matching ANSI `fg` color name (`"black-bold"`, `""` for common/default, `"green"`, `"cyan"`, `"magenta-bold"`, `"yellow-bold"`).
- Applied in `displayNameFrom` (`internal/items/items.go`): wraps the base name in `<ansi fg="<color>">...</ansi>` when `GearColorTag` returns a non-empty color (so it overrides any outer `<ansi fg="itemname">` cleanly across `inventory`, `look`, combat, shops, and touch buttons).

### 6.2 Maker's Mark Stamping (`internal/crafting/crafting.go`)
- Update `ShouldStampMakerName(craftSkill int, spec items.ItemSpec) bool` to
  return `spec.Type != items.Object || spec.IsComponent` (removing `craftSkill < 30`).

### 6.3 Dynamic Naming (`internal/crafting/naming.go`, wired in `CompleteCraft`)
- Pure helper `DynamicCraftName(baseSpec items.ItemSpec, stage string, inputs []items.CraftInputRecord) string`:
  - Returns `""` for `StageLegacy` and `StageCapstone`.
  - Recursively picks `<PrimaryMaterial>` (bounded by `items.MaxCraftInputDepth`):
    - Assemblies/nested components: highest-`Value` component (tie-break: highest `MaterialTier`, then first declared) → recurse into `SubInputs` (fallback `items.MaterialRootName(comp.Name)`).
    - Leaf materials: highest-`Value` non-utilitarian material (skipping items whose `MaterialCategories` are exclusively `vessel`, `fuel`, `binding_agent`, `whetstone` when a structural material exists) → `items.MaterialRootName(matName)`.
  - Combines `<PrimaryMaterial> <BaseName>` without doubling an already-present leading material word, and with **no quality prefix**.
- Wired once in `CompleteCraft`: sets `out.Spec.Name = dynamicName`, clears literal (non-`:`) `out.Spec.DisplayName` if present, and preserves `out.Spec.NameSimple` as the base template noun.

### 6.4 Generated Crafted Descriptions (`internal/items/crafted_prose.go`)
- Shared `MaterialRootName(rawName string) string` in `internal/items/crafted_prose.go`.
- Pure method `(*Item).CraftedDescription() string` and `(*Item).EffectiveDescription(spec ItemSpec) string`:
  - **No salvaged-wear prose** (`WasSalvaged`/`UsedSalvagedParts` never rendered), **no raw numbers**, **no em dashes**.
  - **Regular staged crafts (`StageComponent`, `StageSingle`, `StageAssembly` with `len(Inputs) > 0`):**
    - `CraftedDescription()` builds the full natural blurb that **replaces** `spec.Description` in `EffectiveDescription(spec)`:
      - `StageAssembly`: resolves component role nouns from template `GetItemSpec(rec.ItemId).NameSimple`/`Name` (lowercased, never doubled), renders `"This <baseNoun> has <a/an role of mat1 [with mat2]> and ... . The <role1> was made by <Maker1> and the <role2> by <Maker2>. Assembled by <Assembler>."` (collapsing to `"Crafted and assembled by <Maker>."` when all makers match; omitting quality descriptor for `Standard`, showing `Poor`/`Fine`).
      - `StageComponent` / `StageSingle`: `"Crafted from <mat1>, <mat2>, and <mat3>. Made by <Maker>."`
  - **`StageCapstone`:** `EffectiveDescription(spec)` keeps the curated `spec.Description` (no material list!), and `longDescriptionFrom` / `identify.template` shows `Made by <MakerName>`.
  - **`StageLegacy` / `CraftedData == nil`:** `EffectiveDescription(spec)` keeps `spec.Description`, and `longDescriptionFrom` / `identify.template` shows `Made by <MakerName>` when `MakerName != ""`.
- **Unified across all 3 inspect surfaces:**
  - `look <item>` (`internal/items/items.go:longDescriptionFrom`): writes `i.EffectiveDescription(iSpec)` instead of raw `iSpec.Description` (skipping the duplicate `- Made by <Name>` footer when `CraftedDescription()` already replaced the description and credited the maker!).
  - `appraise <item>` & `cast identify <item>` (`_datafiles/world/dogmud/templates/descriptions/identify.template`): renders `$item.EffectiveDescription $spec` for `Description:` (and shows `Maker: <Name>` for legacy/capstone items whose `EffectiveDescription` didn't embed the maker).
- **Roadmap update:** Record owner rulings Q1–Q4 in `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`.

## 7. Agent Post-Brainstorm Decisions

- Incorporated Council of Skeptics BAR (`rev_df5ea9399d050740e663f9be87efc0d1`)
  fixes + owner's gear power-level color band and description-replacement
  rulings.

## 8. Scope / Out of Scope

- **In scope (CE-5):**
  - 5 configurable gear color-band thresholds in `Balance` + `_datafiles/config.yaml`
    and `GearColorTag` applied across all gear in `displayNameFrom`.
  - Removing the skill-30 gate in `ShouldStampMakerName`.
  - Shared `items.MaterialRootName` + pure `DynamicCraftName` wired into `CompleteCraft`.
  - `(*Item).CraftedDescription()` / `EffectiveDescription(spec)` replacing
    generic template descriptions on regular staged crafts across `look`,
    `appraise`, and `cast identify` (preserving curated capstone lore and
    omitting salvaged-wear labels).
  - Docs updates (`CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`, `PATCH_NOTES.md`,
    `CURRENT_BACKLOG.md`, `docs/README.md`, touched `context.md`).
- **Out of scope (deferred to later slices):**
  - Converting the 127 legacy recipes to staged generic recipes (CE-6..CE-11).
  - Salvaged-wear labels (explicitly cut by owner).

## 9. Testing & Guards (Belt and Suspenders)

- **Guards:**
  - Config guard (`internal/configs/config.balance_test.go`): verifies shipped
    `_datafiles/config.yaml` declares all 5 `GearColor*Min` keys and `Validate()`
    rejects non-ascending/zero/negative thresholds.
  - Prose guard test: asserts `CraftedDescription()` contains zero em dashes,
    zero raw balance numbers, and zero `"salvaged"` text even when
    `WasSalvaged == true` and `UsedSalvagedParts == true`.
  - `bauble_sweep_guard_test.go`, `item_walker_guard_test.go`, and
    `tools/context_md_audit.py` stay green.
- **Tests:**
  - `GearColorTag` & `DisplayName()`: verifies all 6 color bands across gear
    `EffectiveValue()`, non-gear items stay uncolored, worthless items stay
    uncolored, and authored `:colorpattern` / literal `DisplayName` overrides
    stay untouched.
  - `ShouldStampMakerName`: verifies skill 0, 15, 30, 100 all stamp gear,
    consumables, and `IsComponent` objects, while non-component `Object` stays
    false.
  - `MaterialRootName`, `DynamicCraftName`, `CompleteCraft`, and `stackIdentity`
    tests (including nested 3-stage components, utilitarian skipping, no
    doubled prefixes, capstone/legacy preservation).
  - `CraftedDescription` / `EffectiveDescription` + `look` (`GetLongDescription`)
    + `identify.template` rendering tests (assembly, same-maker collapse,
    single/component, capstone curated lore preservation, `StageLegacy`,
    zero salvaged text).

## 10. Definition of Done

- [ ] All gear (crafted and dropped) renders in its configured 6-tier
      power-level color band (`grey → white → green → cyan → purple → gold`)
      from `EffectiveValue()`, while preserving authored `:colorpattern` /
      custom `DisplayName` overrides.
- [ ] `ShouldStampMakerName` stamps `MakerName` at all skill levels on gear,
      consumables, and components.
- [ ] `CompleteCraft` assigns punchy `<PrimaryMaterial> <BaseName>` names (no
      quality prefix) to `StageComponent`, `StageSingle`, and `StageAssembly`
      outputs while preserving `StageCapstone` and `StageLegacy` names.
- [ ] `look`, `appraise`, and `cast identify` render `EffectiveDescription` —
      replacing generic drop descriptions on regular staged crafts with natural
      component/material/quality/maker prose, preserving curated capstone lore,
      and omitting salvaged-wear labels everywhere.
- [ ] Detached-worktree boot check (`C:/tmp/dogmud-boot-check/boot-check.exe`)
      passes with `Server Ready` and `0` panics (SOP #5).
- [ ] In-game playtest via `source-command-playtest` (SOP #6) verifies gear
      color bands, maker's mark stamping below skill 30, and `look` / `appraise`
      / `cast identify` rendering cleanly.
- [ ] `docs/roadmaps/CRAFTING_ECONOMY_UNIFICATION_ROADMAP.md`,
      `docs/PATCH_NOTES.md`, `docs/roadmaps/CURRENT_BACKLOG.md`, `docs/README.md`,
      and all touched `context.md` files are updated and pass
      `tools/context_md_audit.py`.
