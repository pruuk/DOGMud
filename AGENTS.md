# DOGMud - Agent Project Instructions

DOGMud (Delusions of Grandeur) is a MUD built on the GoMud engine.
Always-loaded project instructions stay intentionally lean here; subsystem
procedures live on-demand in `.agents/skills/` and package contracts live in
`internal/*/context.md` and `modules/*/context.md`.

## Source Routing

- World and tone: `docs/world.md`
- Compact cross-roadmap backlog: `docs/roadmaps/CURRENT_BACKLOG.md`
- Active roadmaps: `docs/roadmaps/TOUCH_ARC_ROADMAP.md`, `DEVELOPMENT_PLAN.md`,
  `ADVERSARIAL_REVIEW_REMEDIATION_ROADMAP.md`, `UNIFIED_RESOLUTION_ROADMAP.md`,
  `MOB_ALIVENESS_ROADMAP.md`, `COMBAT_STATE_ROADMAP.md`
- Content schemas: `docs/schemas/`
- Git procedure: `docs/guides/github_guide.md`

Before planning new work, read `docs/roadmaps/CURRENT_BACKLOG.md` and the
relevant roadmap. Merged code and explicit tracker status outrank plan/spec
filenames or unchecked boxes. Update `CURRENT_BACKLOG.md` when work starts,
ships, is parked, or is invalidated.

## Working Style (DOGMud-Specific)

- Split big work into separate plans and PRs up front when it spans unrelated
  subsystems, mixes engine and content, or runs past ~8-10 tasks.
- A flaw found mid-task widens scope; do not cut scope or revert delivered work
  to hide it. Finish sibling code paths you made inconsistent instead of filing
  your own inconsistency as a follow-up.
- The owner runs all production deploys; prepare and merge PRs, never deploy.
- Known bugs and planned work live in GitHub issues on `pruuk/DOGMud`. Search
  before filing; keep live exploit-class bugs out of public issues.
- New docs/files: state the full path and index new docs in `docs/README.md`.
- Every package under `internal/` and `modules/` carries an accurate
  `context.md`. Verify every documented symbol exists (`tools/context_md_audit.py`
  or grep/tests) when creating a package or reshaping its API/files.

## Tripwires

- **GitHub fork safety:** `origin` is `pruuk/DOGMud`; `master` is integration
  and production. **Never interact with `GoMudEngine/GoMud` upstream** (no
  pushes, PRs, issues, or comments). Every `gh` command MUST pass
  `--repo pruuk/DOGMud` (bare `gh` defaults to the fork parent).
- **Branches & PRs:** Ship via PR with merge commits (`--merge`), not squash.
  Use `feature/...`, `fix/...`, `chore/...`, `docs/...` and conventional commits.
  After merge, remove stray `refs/tags/master` if it reseeds on origin.
- **Owner's live server:** The owner may have a local server running. Never kill
  unrelated processes; run test servers on private ports and kill by PID.
- **Config files:** `_datafiles/config.yaml` is a normal tracked file. Never put
  local-only settings (dev port, log level) in it; those belong in the gitignored
  `_datafiles/world/dogmud/config-overrides.yaml`. Confirm `Logging.LogToFile: false`
  in `_datafiles/config.yaml` before pushing.
- **Balance numbers:** Live values come from `_datafiles/config.yaml`, never Go
  defaults. Read `dogmud-balance-config` before touching or quoting any knob.
- **Instance saves:** Before local smoke tests, clear only
  `_datafiles/world/dogmud/{rooms,mobs}.instances`. Never wipe `shops/`,
  `guilds/`, or `moderation/` (persistent living state).

## Required Pre-Push SOP

Run checks proportional to the change before pushing:

1. `gofmt -l internal/ modules/` prints nothing.
2. `go build ./...` and tests pass for every touched package.
3. Update `docs/PATCH_NOTES.md` with a dated, player-facing entry (no raw balance
   numbers, no em dashes in player-facing prose) for player-visible changes.
4. Confirm `Logging.LogToFile: false` in `_datafiles/config.yaml`.
5. For engine/data changes, boot the real server in an isolated detached worktree
   using the fixed binary path `C:/tmp/dogmud-boot-check/boot-check.exe` (never
   `go run .`, which triggers Windows Firewall prompts). Confirm one
   `Server Ready` and no `^panic:`/runtime crash, then clean up the worktree.
6. For player-facing content (rooms, mobs, items, quests, dialogue, tutorials,
   help prose), complete an in-game playtest via `source-command-playtest` before
   claiming done. Never commit or display `tools/playtest/targets.yaml`.
7. Push, open a PR (`--repo pruuk/DOGMud --base master`), and inspect actual CI
   runs (`gh pr checks <n> --repo pruuk/DOGMud`).

## On-Demand Skills

Detailed procedures for shipping, deploying, content/quest authoring, player
copy, tests, playtesting, persistence, refactoring, combat, progression, balance
config, and EOD wrap-up live in `.agents/skills/`. Read the matching `SKILL.md`
before working in any of those areas.
