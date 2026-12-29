# Touch-Aware Command Copy (`#1040`) — PR 1 Implementation Plan (Engine + System Text)

**Date:** 2026-12-28
**Spec:** [2026-12-28-touch-copy-wording-design.md](../../specs/completed/2026-12-28-touch-copy-wording-design.md)
**Issue:** `pruuk/DOGMud#1040` (parent epic `#783`, Touchscreen Arc)
**Branch:** `feature/touch-copy-engine` (from `master`)
**Status:** Revised after BAR review (`rev_7ffe5319672126a861a6a6c3d9fbb94f`), awaiting owner approval

> PR 2 (world content: starter/tutorial `dialogue/`, `items/`, and `rooms/` YAML
> files) will follow as a separate PR once PR 1 merges, per `AGENTS.md` and
> owner ruling 3 (2026-12-28).

---

## Stage 1: Single Deck-Grid Classifier & `UserRecord.HasTouchDeck()`

**Files:**
- `internal/connections/clientsettings.go`
- `internal/connections/deck_grid_test.go` (new)
- `internal/buttons/layout.go`
- `internal/buttons/buttons_test.go`
- `internal/users/userrecord.go`
- `internal/users/userrecord_test.go`

### Pseudocode / Interfaces

```go
// internal/connections/clientsettings.go
type DeckGrid int

const (
	DeckGridNone DeckGrid = iota
	DeckGridUpright
	DeckGridSideways
	DeckGridWide
)

// Grid classifies d into a known deck layout, or DeckGridNone when unreported,
// hidden (Touch == false), or of an unsupported shape.
func (d DeckReport) Grid() DeckGrid {
	switch {
	case !d.Reported || !d.Touch:
		return DeckGridNone
	case d.Rows == 2 && d.Cols == 6:
		return DeckGridUpright
	case d.Rows == 2 && d.Cols > 6:
		return DeckGridWide
	case d.Rows == 5 && d.Cols == 3:
		return DeckGridSideways
	}
	return DeckGridNone
}

// HasTouchDeck reports whether this deck is active and uses a supported layout.
func (d DeckReport) HasTouchDeck() bool {
	return d.Grid() != DeckGridNone
}
```

```go
// internal/buttons/layout.go
// Keep buttons.Grid as its own type (preserves any methods on Grid) and
// delegate classification directly to connections.DeckReport.Grid() so layout
// rules live in one place.
func GridOf(d connections.DeckReport) Grid {
	switch d.Grid() {
	case connections.DeckGridUpright:
		return GridUpright
	case connections.DeckGridSideways:
		return GridSideways
	case connections.DeckGridWide:
		return GridWide
	default:
		return GridNone
	}
}
```

```go
// internal/users/userrecord.go
// HasTouchDeck reports whether the user's connection has an active touch deck.
func (u *UserRecord) HasTouchDeck() bool {
	if u == nil || u.ConnectionId() == 0 {
		return false
	}
	return connections.GetClientSettings(u.ConnectionId()).Deck.HasTouchDeck()
}
```

### Red
- Write table-driven tests in `internal/connections/deck_grid_test.go` covering
  `DeckReport.Grid()` and `HasTouchDeck()` across upright (`2x6`), sideways
  (`5x3`), wide (`2x10`), unsupported (`1x4`), `Touch: false`, and
  `Reported: false`.
- Write a test in `internal/buttons/` pinning `GridOf(d)` agreement with
  `d.Grid()` and `(GridOf(d) != GridNone) == d.HasTouchDeck()`.
- Write a test in `internal/users/` verifying `HasTouchDeck()` for `nil` user,
  `ConnectionId() == 0`, desktop connection, and active touch-deck connection.

### Break / Stress Verification
- Temporarily return `false` from `HasTouchDeck()` (or drop `DeckGridSideways`
  from `Grid()`) and verify both `connections` and `buttons` tests fail.

### Green
- Implement `DeckGrid`, `DeckReport.Grid()`, `DeckReport.HasTouchDeck()`,
  delegate `buttons.GridOf`, and implement `UserRecord.HasTouchDeck()`.

### Refactor
- Verify `internal/connections/context.md`, `internal/buttons/context.md`, and
  `internal/users/context.md`. Re-run tests for all three packages.

---

## Stage 2: Inline `<touch>` / `<typed>` Resolver, Validator & Chat Trust Boundary

**Files:**
- `internal/messaging/touch_copy.go` (new)
- `internal/messaging/touch_copy_test.go` (new)
- `internal/messaging/normalize.go`
- `internal/messaging/pipeline.go`

### Pseudocode / Interfaces

```go
// internal/messaging/touch_copy.go
const (
	tagTouchOpen  = "<touch>"
	tagTouchClose = "</touch>"
	tagTypedOpen  = "<typed>"
	tagTypedClose = "</typed>"
)

// SelectTouchVariant resolves <touch>...</touch> and <typed>...</typed> spans
// for a recipient with (touch=true) or without (touch=false) an active touch
// deck. Zero-allocation fast path when none of the four literal tags appear.
// Runtime semantics on malformed input: never panics and never leaks raw tags
// (orphan closers stripped; unclosed opener runs to EOF — kept if active mode,
// dropped if inactive; nested tags inside an open span stripped).
func SelectTouchVariant(text string, touch bool) string

// ValidateTouchVariantTags rejects unclosed, orphan-closing, mismatched, or
// nested <touch>/<typed> tags. Called by guards and tips.Validate.
func ValidateTouchVariantTags(text string) error
```

```go
// internal/messaging/normalize.go
// isPlayerChatCategory reports whether cat carries player-authored chat text
// that must never be rewritten by server prose transforms or touch-copy tags.
func isPlayerChatCategory(cat Category) bool {
	switch cat {
	case CategorySpeech, CategoryWhisper, CategoryShout, CategoryEmote, CategoryBroadcast:
		return true
	}
	return false
}
```

```go
// internal/messaging/pipeline.go
type RenderInput struct {
	...
	TouchDeck bool
}

func RenderForRecipient(in RenderInput) string {
	text := in.Text
	if !isPlayerChatCategory(in.Category) {
		text = SelectTouchVariant(text, in.TouchDeck)
	}
	// existing stages: anonymize, normalize, color, wrap...
}
```

### Red
- Write `internal/messaging/touch_copy_test.go`:
  - `touch=true` keeps `<touch>` inner text and drops `<typed>` span (and vice versa).
  - Nested `<ansi fg="command">...</ansi>` inside either branch is preserved intact.
  - Multiple pairs in one string.
  - Fast path: `testing.AllocsPerRun` asserts `0` allocations on plain strings.
  - Idempotency: calling `SelectTouchVariant` twice produces identical output with 0 allocs on the second call.
  - `ValidateTouchVariantTags` rejects: unclosed `<touch>`, unclosed `<typed>`, orphan `</touch>`, orphan `</typed>`, mismatched `<touch>...</typed>`, nested `<touch><touch>...</touch></touch>`, nested `<touch><typed>...</typed></touch>`.
  - Exact runtime output assertions for every malformed case:
    - Unclosed `<touch>abc`: `touch=true` -> `"abc"`, `touch=false` -> `""`.
    - Unclosed `<typed>abc`: `touch=true` -> `""`, `touch=false` -> `"abc"`.
    - Orphan `foo</touch>bar`: both modes -> `"foobar"`.
    - Nested `<touch>a<typed>b</typed>c</touch>`: no raw tags leaked in either mode.
  - Trust boundary: `RenderForRecipient` with `CategorySpeech`, `CategoryWhisper`, `CategoryShout`, `CategoryEmote`, and `CategoryBroadcast` leaves literal `<touch>hi</touch><typed>bye</typed>` untouched in both `TouchDeck: true` and `TouchDeck: false`.
  - Wrapping: `RenderForRecipient` with a long `<typed>` and short `<touch>` wraps at `LineWidth` based ONLY on the chosen variant.

### Break / Stress Verification
- Temporarily remove the `!isPlayerChatCategory(in.Category)` check in
  `RenderForRecipient` and confirm the player-chat trust-boundary test fails.
- Temporarily remove `</touch>` from the fast-path check and confirm the
  orphan-closer test fails.

### Green
- Implement `internal/messaging/touch_copy.go`, extract `isPlayerChatCategory`
  in `normalize.go`, and wire `RenderInput.TouchDeck` + Stage 0 in `pipeline.go`.

### Refactor
- Update `internal/messaging/context.md`. Run `go test -race ./internal/messaging/...`.

---

## Stage 3: Delivery Wiring & Repo-Wide Guards

**Files:**
- `internal/users/userrecord.go`
- `internal/rooms/rooms.go`, `internal/rooms/touch_copy_test.go` (new)
- `internal/templates/helplayout.go`, `internal/templates/helplayout_test.go`
- `internal/usercommands/help.go`, `renameself.go`, `admin.bounty.go`
- `internal/tips/tips.go`, `internal/tips/tips_test.go`
- `internal/hooks/NewRound_BroadcastTips.go`, `internal/hooks/broadcast_tips_test.go`
- `modules/gmcp/gmcp.Char.go`, `modules/gmcp/gmcp_touch_copy_test.go` (new)
- `internal/guards/touch_copy_guard_test.go` (new)
- `internal/guards/help_render_guard_test.go`

### Pseudocode / Interfaces

```go
// internal/templates/helplayout.go
// ProcessHelp renders a help template for a reader whose screen is width
// columns wide, resolving <touch>/<typed> variants before LayoutHelp wraps
// lines (#1040).
func ProcessHelp(fname string, data any, width int, touch bool) (string, error) {
	out, err := ProcessForWidth(fname, data, false, width)
	if err != nil {
		return out, err
	}
	out = messaging.SelectTouchVariant(out, touch)
	return LayoutHelp(out, width), nil
}
```

```go
// internal/hooks/NewRound_BroadcastTips.go
// Scrollback routes through u.SendText(messaging.CategoryTip, ...) which runs
// RenderForRecipient (CategoryTip is not a player-chat category).
// Comms tab bypasses RenderForRecipient so it resolves explicitly:
if u.TipsInComms() {
	events.AddToQueue(events.Communication{
		TargetUserId: u.UserId,
		CommType:     "broadcast",
		Name:         "Tip",
		Message:      messaging.SelectTouchVariant(tip, u.HasTouchDeck()),
	})
}
```

```go
// modules/gmcp/gmcp.Char.go
questPayload.Hint = messaging.SelectTouchVariant(step.Hint, user.HasTouchDeck())
```

### Red
- Write failing tests for:
  - `rooms.SendText` / `SendTextVisual` resolving `<touch>` vs `<typed>` per recipient's `HasTouchDeck()`.
  - `templates.ProcessHelp(fname, data, width, true/false)` wrapping the chosen variant cleanly at widths 42 and 80.
  - `usercommands.Help` passing `user.HasTouchDeck()` through `ProcessHelp` (touch user gets touch wording; desktop user gets typed wording).
  - `tips.Validate` rejecting a tip with unclosed `<touch>`.
  - `hooks.BroadcastTips` testing BOTH scrollback (`CategoryTip` via `u.SendText`) AND Comms tab (`events.Communication`) for deck vs non-deck users.
  - `gmcp.Char` resolving `step.Hint` per `user.HasTouchDeck()`.
- Write `internal/guards/touch_copy_guard_test.go`:
  1. Validates every template file under `_datafiles/world/dogmud/templates/`, every YAML scalar string in `tips.yaml`, `dialogue/`, `items/`, `rooms/`, and `quests/` (parsed per YAML string node so cross-entry tag pairing cannot hide bugs), and every Go string literal under `internal/` and `modules/` (non-test, excluding `internal/messaging/touch_copy.go`'s 4 tag-token constants) using `messaging.ValidateTouchVariantTags`.
  2. Parses all non-test `.go` files under `internal/` and `modules/` via `go/ast` to assert every `messaging.RenderInput{...}` composite literal sets `TouchDeck:`.
- Extend `internal/guards/help_render_guard_test.go` to render every help template in BOTH `touch=false` and `touch=true` at width 42 and width 80, asserting zero leaked tags and zero width overflow.

### Break / Stress Verification
- Omit `TouchDeck:` from one `rooms.go` `RenderInput` literal and confirm the AST guard fails.
- Put an unclosed `<touch>` in entry 1 and a stray `</touch>` in entry 2 of a test YAML list and confirm per-scalar validation rejects both.

### Green
- Wire `TouchDeck: u.HasTouchDeck()` in `userrecord.go` and all 6 `rooms.go` sites; update `ProcessHelp` signature and all callers (`help.go`, `renameself.go`, `admin.bounty.go`, tests/guards); wire `BroadcastTips`, `gmcp.Char`, and `tips.Validate`.

### Refactor
- Run `go build ./...` and `go test ./internal/users/... ./internal/rooms/... ./internal/templates/... ./internal/tips/... ./internal/hooks/... ./modules/gmcp/... ./internal/guards/...`.

---

## Stage 4: System Copy Sweep (Go Replies, `tips.yaml`, `templates/`)

**Audit & Conversion Rules:**
- Verify every touch button path against `internal/usercommands/touch_*.go` and every web panel tab name against `_datafiles/html/public/static/js/dashboard.js`.
- Follow `dogmud-player-copy`: no raw balance numbers, no em dashes, ESL-clear phrasing, 80-char hard wrap.
- Preserve `<typed>` text byte-for-byte with existing copy wherever possible so desktop parity and existing narrow-form goldens stay green.
- **Targets (only where a verified touch control or web tab exists):**
  - **Go command replies (`internal/usercommands/`):** `hint.go` (`hintNoQuestText`), `quests.go`, `macros.go`, `set.go` (automation/macro references only; typed-only `set` subcommands stay typed), `party.go` / `companion.go` (only where verified touch buttons exist).
  - **Periodic tips (`_datafiles/world/dogmud/tips.yaml`):** `hint` tip (line 208) + audit all other tips; update `internal/narration/testdata/stores/tips.golden` if changed and inspect diff line by line.
  - **Help templates (`_datafiles/world/dogmud/templates/help/`):** `quests`, `get`, `go`, `healing-spells` (`Type conditions` -> Open the Conditions tab), `wards` (`Type conditions` -> Open the Conditions tab), `enchanting`, `help`, `instances`, `arena`, `oasis`, `look`, `reservation`, `sit`, `spells`, `stash`, `storage`, `talk`, `wake`. Keep typed-only templates (`password`, `rename`, `deletecharacter`, `ask`, `devtool`, `set-prompt`, `set`, `defy`, `quell`, `species`) unchanged.
  - **Non-help templates (`_datafiles/world/dogmud/templates/descriptions/`):** bank and storage room banners (`Interact > Bank`, `Interact > Storage`).

### Red
- Add tests in `internal/usercommands/hint_test.go`, `internal/usercommands/help_test.go`, and room-view tests verifying BOTH `touch=true` (accurate button/tab wording, zero raw tags) and `touch=false` (exact desktop parity) for `hint`, `help`, and bank/storage room banners.

### Break / Stress Verification
- Temporarily put a 60-char unbreakable token or unclosed `<touch>` in a help template and verify `help_render_guard_test.go` / `touch_copy_guard_test.go` catches it.

### Green
- Apply all audited `<touch>` / `<typed>` edits across Go replies, `tips.yaml`, and `templates/`.

### Refactor
- Verify all existing narrow-form goldens (`internal/usercommands/testdata/narrow_forms_80/`) and `help_render_guard_test.go` (both `touch=false` and `touch=true` at widths 42 and 80) pass cleanly.

---

## Stage 5: Docs, Boot Check, In-Game Playtest & Ship

1. Update `docs/PATCH_NOTES.md` (dated, player-facing, no raw balance numbers, no em dashes, LF endings).
2. Update `docs/roadmaps/CURRENT_BACKLOG.md` and index both the spec and this plan in `docs/README.md`.
3. Update all touched package `context.md` files (`connections`, `buttons`, `messaging`, `users`, `rooms`, `templates`, `tips`, `hooks`, `usercommands`, `gmcp`) and run `python tools/context_md_audit.py`.
4. Confirm `gofmt -l internal/ modules/` is empty, `go build ./...` succeeds, and `Logging.LogToFile: false` in `_datafiles/config.yaml`.
5. Run full Go tests on all touched packages + `internal/guards/...` + `internal/narration/...`.
6. Boot the real server in an isolated detached worktree using `C:/tmp/dogmud-boot-check/boot-check.exe`, confirm one `Server Ready` and no panics, then clean up the worktree.
7. Complete an in-game playtest (`source-command-playtest`) checking `hint` and `help` prose (never committing or displaying `tools/playtest/targets.yaml`).
8. Push `feature/touch-copy-engine`, open PR 1 (`gh pr create --repo pruuk/DOGMud --base master`), verify all CI checks pass (`gh pr checks <n> --repo pruuk/DOGMud`), merge with `--merge --delete-branch`, and remove stray `refs/tags/master` if reseeded.
