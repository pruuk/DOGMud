# CE-M3: World Zone Gathering Distribution, Regional Leans & Legacy `ForageYields` Removal — Implementation Plan

**Issue:** `#1151` (Parent Epic `#1126`)
**Approved Spec:** `docs/superpowers/specs/completed/2027-01-01-ce-m3-zone-gathering-distribution-design.md`
**Date:** 2027-01-01

---

## Three-PR Execution Plan (Strict Engine vs. Content Separation)

Per `AGENTS.md`, CE-M3 ships as **three cleanly sequenced, single-concern PRs** off `master` (never mixing Go engine changes with 48-zone content edits):

- **PR 1 (`feature/1151-ce-m3-engine-prep`) — Engine Prep (Stages 1–2):**
  - `AllowInterior` on `rooms.ZoneGatheringConfig` & `forager.ZoneGatherConfig`, 6 new biomes in `ForageDifficulty`, single shared `forager.ForageBiomeDifficulty`, `forager.ProjectCatalogSpecs`, `forager.ReachableItemsForZone`, deep-copied `rooms.ZoneGatheringConfigs()`, and `internal/questworld/sources.go` migration. Legacy `ForageYields` fallback stays intact so unconfigured zones behave identically until PR 2.
- **PR 2 (`feature/1151-ce-m3-zone-distribution`) — 48-Zone Content, Worldbuilding Guide & Guards (Stages 3–4):**
  - Populate `gathering:` across all 48 `zone-config.yaml` files per Spec §6.2; author `docs/worldbuilding/GATHERING_AND_TRADE_GUIDE.md` (grounded in *What the Moons Keep* v1.1) and link it from `ZONE_EXPANSION.md`, `internal/rooms/context.md`, `internal/forager/context.md`, and `docs/README.md`; add all 7 upgraded world guards in `internal/guards/material_catalog_guard_test.go`; update `docs/PATCH_NOTES.md`; run detached-worktree boot check + mandatory SOP #6 live playtest across disabled/T3/T5/T6 zones.
- **PR 3 (`feature/1151-ce-m3-retire-legacy-forage`) — Legacy `ForageYields` Deletion (Stage 5):**
  - Delete `ForageYields`, `NightForageYields`, `ZoneForageYields`, `StormForageYields`, `buildForagePool`, and `ForageAttempt.DropOnlyFilter`; add `ForageResult.Unconfigured`; remove legacy fallback from `actions.Forage`, `actions.ForageableBiome`, and `questworld/sources.go`; migrate legacy unit tests; close `#1151`.

---

## PR 1 — Stage 1: `AllowInterior`, Biomes, Shared Helpers & Deep-Copy Accessor

**Files:**
- `internal/rooms/zoneconfig.go`, `internal/rooms/zone_gathering_test.go`, `internal/rooms/context.md`
- `internal/forager/forage_core.go`, `internal/forager/zone_gathering.go`, `internal/forager/zone_gathering_test.go`, `internal/forager/context.md`
- `internal/actions/forage.go`, `internal/actions/forage_test.go`, `internal/actions/context.md`

### Red (Tests First)
1. `internal/forager/zone_gathering_test.go`:
   - `TestForageBiomeDifficulty`: all 15 biomes return `(diff > 0, true)`; `"interior"` returns `(0, false)` when `allowInterior == false` and `(140, true)` when `allowInterior == true`; unknown biome returns `(0, false)`.
   - `TestProjectCatalogSpecs`: filters out `nil` and `MaterialTier < 1` specs while preserving `DropOnly` so `BuildZoneGatherPool` remains the single authoritative `DropOnly` gate.
   - `TestProjectZoneGatherConfig_AllFieldsCopiedAndCloned`: reflection-verifies every field of `rooms.ZoneGatheringConfig` is faithfully projected and deep-copied into `forager.ZoneGatherConfig`.
   - `TestReachableItemsForZone`: 4-state union (day/calm, night/calm, day/storm, night/storm) returns unconditional, night-only, storm-only, night+storm cross-lean, and allowlisted T6 items while excluding `DropOnly` and `leans: 0` items.
   - `TestForageCore_AllowInterior`: `ForageCore` succeeds on `"interior"` biome iff `ZoneGather.Config.AllowInterior == true`.
2. `internal/rooms/zone_gathering_test.go`:
   - `TestZoneGatheringConfigs_DeepCopiesAndExcludesNil`: excludes zones with `Gathering == nil`, and mutating returned slices/maps (`Categories`, `T6Allowlist`, `Leans`, `NightLeans`, `StormLeans`) does not mutate `roomManager.zones`.
3. `internal/actions/forage_test.go`:
   - `TestForageableBiome_AllowInteriorAndLegacyFallback`: `"interior"` returns `false` normally, `true` when `Gathering.Enabled && Gathering.AllowInterior`; unconfigured (`Gathering == nil`) zones still gate on legacy `ForageYields[biome]` during PR 1 so the 6 new biomes aren't exposed prematurely before PR 2.
   - `TestZoneGatherConfigFieldParity` confirms `AllowInterior` stays in lockstep.

### Break / Stress Verification
- Temporarily omit `AllowInterior` from `buildZoneGatherInput` -> confirm projection test fails; restore.
- Temporarily shallow-copy `Leans` in `ZoneGatheringConfigs()` -> confirm `TestZoneGatheringConfigs_DeepCopiesAndExcludesNil` fails; restore.

### Green & Refactor
- Implement `AllowInterior`, 6 new biomes in `ForageDifficulty`, `ForageBiomeDifficulty`, `ProjectCatalogSpecs`, `ReachableItemsForZone`, deep-copied `rooms.ZoneGatheringConfigs()`, and wire into `ForageCore`, `actions.ForageableBiome`, and `actions.buildZoneGatherInput` (reusing `ProjectCatalogSpecs`).

---

## PR 1 — Stage 2: `questworld/sources.go` Migration & PR 1 Ship

**Files:**
- `internal/questworld/sources.go`, `internal/questworld/sources_test.go`

### Red / Green / Ship
- Add unit test in `internal/questworld` proving gatherable quest-item discovery reads from `rooms.ZoneGatheringConfigs()` via `forager.ProjectCatalogSpecs` + `forager.ReachableItemsForZone` (while keeping legacy map fallback for unconfigured zones during PR 1).
- Verify: `gofmt -l internal/ modules/`, `go build ./...`, `go test ./internal/rooms/... ./internal/forager/... ./internal/actions/... ./internal/questworld/... ./internal/guards/...`, `tools/lint.sh` (`0 issues`), `tools/context_md_audit.py` (`0` phantom symbols), `Logging.LogToFile: false`, detached-worktree boot check (with worktree cleanup), Council of Skeptics CAR.
- Ship PR 1: `git push -u origin feature/1151-ce-m3-engine-prep`, `gh pr create --repo pruuk/DOGMud --base master`, verify all CI checks green, `gh pr merge <n> --repo pruuk/DOGMud --merge --delete-branch`, sync `master`, check/remove `refs/tags/master`.

---

## PR 2 — Stage 3: Populate All 48 `zone-config.yaml` Files & Upgraded World Guards

**Files:**
- All 48 `_datafiles/world/dogmud/rooms/*/zone-config.yaml` files
- `internal/guards/material_catalog_guard_test.go`, `internal/guards/context.md`

### Red / Green / Break-Stress
1. Populate `gathering:` on all 48 `zone-config.yaml` files per Spec §6.2 (17 disabled, 31 enabled across T1–T6; `Crash Site Interior` `allow_interior: true` + all 7 old-tech tags at `5.0x`; `Eastern Highlands` sparse surface crash-ridge debris `titanium-ore: 0.5`, `raw-reactor-glass: 0.4`, `raw-coldlight-crystal: 0.4` + `t6_allowlist: [grey-relic]` + `storm_leans: {stormfront-residue: 4.0}`; `Ironwind Steppe` `t6_allowlist: [gale-sinew-steppe]`; `The Foldweave` `t6_allowlist: [folded-space-silk]` + Chrysalis leans; non-crash T5/T6 zones set all 7 old-tech tags to `0`).
2. Upgrade `TestZoneGatheringWorldGuard` (reusing `forager.ProjectCatalogSpecs` + `forager.ReachableItemsForZone` + `forager.ForageBiomeDifficulty`) to enforce all 7 Spec §6.3 invariants:
   - 100% 48-zone coverage (`zc.Gathering != nil`), `Validate()`, and `ValidateZoneConfigsGathering()`.
   - T1 starter reachability (`40079`, `40080`, `40081`, `40082`) in `max_tier <= 2` zones.
   - 100% gatherable T1–T6 reachability (all non-`drop_only` gatherable items + `40166`, `40206`, `40207`).
   - `drop_only` & T6 exclusivity across all 48 zones (day/night/storm).
   - Old-tech T5 isolation (all 7 only in `Crash Site Interior`, plus sparse surface `titanium-ore`, `raw-reactor-glass`, `raw-coldlight-crystal` in `Eastern Highlands`).
   - Enabled-zone biome sanity (every enabled zone has >= 1 forageable room via `ForageBiomeDifficulty`).
   - Legacy quest-forage parity (`40069` in `Pothole Coulee`, `40059` in `Stillwater`).
3. **Break/Stress:** Temporarily set `titanium-ore: 1.0` in `The Foldweave` -> confirm old-tech isolation guard fails; restore. Temporarily omit `gathering:` on one zone -> confirm 48-zone coverage guard fails; restore.

---

## PR 2 — Stage 4: Worldbuilding Guide, Docs, Boot Check, SOP #6 Playtest & Ship

**Files:**
- `docs/worldbuilding/GATHERING_AND_TRADE_GUIDE.md` (new — grounded in *What the Moons Keep* v1.1: 3 material forces, T1–T6 tiering rubric, regional lean rules, ecological isolation, NPC gatherer + caravan expansion blueprint referencing `#1156`)
- `docs/worldbuilding/ZONE_EXPANSION.md`, `internal/rooms/context.md`, `internal/forager/context.md` (link to `GATHERING_AND_TRADE_GUIDE.md`)
- `docs/PATCH_NOTES.md`, `docs/README.md`, `docs/roadmaps/CURRENT_BACKLOG.md`

### Verification & Ship
1. `gofmt -l internal/ modules/`, `go build ./...`, `go test ./internal/guards/... ./internal/questworld/... ./internal/behaviortree/...`, `tools/lint.sh` (`0 issues`), `tools/context_md_audit.py` (`0` phantom symbols), `Logging.LogToFile: false`.
2. Detached-worktree real server boot check (`C:/tmp/dogmud-boot-check/boot-check.exe`): `ready=True readies=1 panics=0`, then remove & prune worktree.
3. **Mandatory SOP #6 `source-command-playtest`:** Live telnet verification across:
   - Disabled city zone (`New Plymouth Common`, `enabled: false`) refuses `forage` without burning cooldown.
   - `Pothole Coulee` (T3) forages T1–T3 materials cleanly.
   - `Crash Site Interior` (T5 `allow_interior: true`) forages inside interior rooms.
   - `The Foldweave` (T6 `spiderweb`) forages cleanly.
4. Council of Skeptics CAR (`mode: "car"`, `diff: "origin/master..HEAD"`), resolve actionable findings, push, open PR 2 (`--repo pruuk/DOGMud --base master`), verify CI green, merge (`--merge --delete-branch`), sync `master`, check `refs/tags/master`.

---

## PR 3 — Stage 5: Retire Legacy `ForageYields` Go Maps & Fallbacks

**Files:**
- `internal/forager/forage_core.go`, `internal/forager/forage_core_test.go`, `internal/forager/forage_overlay_test.go`, `internal/forager/zone_gathering_test.go`, `internal/forager/context.md`
- `internal/actions/forage.go`, `internal/actions/forage_test.go`, `internal/actions/context.md`
- `internal/questworld/sources.go`
- `internal/guards/material_catalog_guard_test.go`

### Red / Green / Ship
- Delete `ForageYields`, `NightForageYields`, `ZoneForageYields`, `StormForageYields`, `buildForagePool`, and `ForageAttempt.DropOnlyFilter` (compiler enumerates every caller).
- Add `ForageResult.Unconfigured bool` in `ForageCore` when `a.ZoneGather == nil || !a.ZoneGather.Config.Enabled` (with unit test proving `Unconfigured == true` vs RNG miss).
- Update BOTH `actions.Forage` AND `actions.ForageableBiome(room)` to require `zc != nil && zc.Gathering != nil && zc.Gathering.Enabled` (with unit tests for nil `Gathering` refusal on both).
- Remove legacy fallback from `internal/questworld/sources.go` and migrate remaining legacy unit tests to `ZoneGatherInput` / `ZoneGatheringConfig`.
- Verify `gofmt`, `go build ./...`, full touched tests, `tools/lint.sh` (`0 issues`), `tools/context_md_audit.py` (`0` phantom symbols), detached-worktree boot check (with cleanup), CAR, push, open PR 3 (`--repo pruuk/DOGMud --base master`), verify CI green, merge (`--merge --delete-branch`), sync `master`, check `refs/tags/master`, and close `#1151`.
