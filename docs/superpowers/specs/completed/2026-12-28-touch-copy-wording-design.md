# Touch-Aware Command Copy (`#1040`) — Design Spec

**Date:** 2026-12-28
**Issue:** `pruuk/DOGMud#1040` (parent epic `#783`, Touchscreen Arc)
**Status:** Revised after BAR review (`rev_4bbccf38206532feab8c7f01d5ff05ba`), awaiting owner approval

## Intent

Players on the touch deck currently receive in-game instructions telling them to
type commands (e.g. `Type talk <name>`, `Type list`, `Type conditions`,
`Type hood`) even when a touch button or web panel tab performs the exact same
action. That sends phone and tablet players unnecessarily to the on-screen
keyboard.

This slice gives DOGMud one unified, device-aware wording mechanism so players
with an active touch deck see button/tab wording wherever a touch control
exists, while desktop, telnet, Mudlet, and screen-reader-without-deck players
keep the existing typed wording unchanged. Commands with no touch equivalent
(`password`, `rename`, `deletecharacter`, `ask`, `set fprompt`, admin commands)
keep typed wording for everyone.

## Verified Facts

- **Deck detection:** `connections.ClientSettings.Deck` (`internal/connections/clientsettings.go`)
  stores `DeckReport{Reported, Rows, Cols, Reserved, Touch, CellChars}`, populated
  from `Client.Display`. `buttons.GridOf` (`internal/buttons/layout.go:158`) classifies
  a deck as `GridUpright` (`2x6`), `GridWide` (`2x>6`), `GridSideways` (`5x3`),
  or `GridNone` when `!Reported || !Touch` or unknown dimensions.
- **Single message delivery choke point:** Almost all player-facing text routes
  through `messaging.RenderForRecipient(messaging.RenderInput)` (`internal/messaging/pipeline.go`),
  called from only two production packages: `internal/users/userrecord.go` (`queueText`)
  and `internal/rooms/rooms.go` (6 sites, each with the recipient `UserRecord`).
  `internal/guards/raw_events_message_guard_test.go` prevents raw `events.Message`
  sends from bypassing this pipeline.
- **Player-chat trust boundary:** `internal/messaging/normalize.go:39` already
  identifies player-authored chat categories (`CategorySpeech`, `CategoryWhisper`,
  `CategoryShout`, `CategoryEmote`, `CategoryBroadcast`) that must never be
  rewritten by server prose transforms.
- **Leaf package dependency check:** `internal/messaging` imports only stdlib
  plus `internal/util` and `internal/ansitags`; `internal/templates`,
  `internal/tips`, `internal/users`, `internal/rooms`, `internal/hooks`, and
  `modules/gmcp` all already import `internal/messaging` with zero import cycles.
- **Additional text paths outside `RenderForRecipient`:**
  1. `templates.ProcessHelp` (`internal/templates/helplayout.go`) lays out and
     word-wraps help templates via `LayoutHelp` *before* returning the string to
     `user.SendText`. Touch/typed selection must run *before* `LayoutHelp` so
     line widths and paragraph wrapping measure only the chosen variant.
  2. `hooks.BroadcastTips` (`internal/hooks/NewRound_BroadcastTips.go`) sends
     periodic tips to `events.Communication` (`CommType: "broadcast"`) for the
     web client Comms tab without going through `RenderForRecipient`.
  3. `gmcp.Char` (`modules/gmcp/gmcp.Char.go:754`) sends quest `step.Hint` over
     GMCP to the web Quests panel.
- **Zero tag collision:** Grep across `internal/`, `modules/`, and `_datafiles/`
  confirms zero existing occurrences of `<touch>`, `</touch>`, `<typed>`, or
  `</typed>`.
- **Footprint:** ~100 real player-facing `Type <command>` strings across Go
  command replies, `tips.yaml`, help and non-help templates (`templates/`), and
  ~10 starter/tutorial `dialogue/`, `items/`, and `rooms/` YAML files.

## Prior Art & Unification Plan

- **Reuse the existing inline-markup model (`<ansi fg="...">...</ansi>`):**
  Every surface in DOGMud (Go strings, `.template` files, `tips.yaml`,
  `dialogue/*.yaml`, `items/*.yaml`, `rooms/*.yaml`) already carries inline
  `<ansi>` tags resolved in `internal/messaging` / `internal/templates`.
- **Single pure resolver (`internal/messaging/touch_copy.go`):**
  Instead of building separate mechanisms per surface, add ONE inline paired-tag
  convention resolved by ONE pure function `messaging.SelectTouchVariant(text string, touch bool) string`:
  - `<touch>...</touch>` — kept when `touch == true`, dropped when `touch == false`.
  - `<typed>...</typed>` — kept when `touch == false`, dropped when `touch == true`.
  - Nested `<ansi>` tags work inside either branch without attribute escaping.
- **Single deck-grid classifier (`internal/connections` -> `internal/buttons`):**
  Move `DeckGrid` (`DeckGridNone`, `DeckGridUpright`, `DeckGridSideways`,
  `DeckGridWide`) and `DeckReport.Grid() DeckGrid` into
  `internal/connections/clientsettings.go`. `DeckReport.HasTouchDeck() bool` is
  `d.Grid() != DeckGridNone`, and `buttons.GridOf(d)` delegates directly to
  `d.Grid()` (with `buttons.Grid` aliased or mapped from `connections.DeckGrid`).
  This eliminates layout-rule duplication between `connections` and `buttons`.
- **Reuse player-chat skip predicate (`internal/messaging`):**
  Extract a shared `isPlayerChatCategory(cat Category) bool` helper in
  `internal/messaging` used by both `Normalize` (`normalize.go:39`) and
  `RenderForRecipient`'s Stage 0 touch-variant selection so player-typed chat
  can never spoof `<touch>`/`<typed>` markup.

## User Rulings

1. **Wording strategy (2026-12-28):** Device-aware swap (Option A) — active touch
   deck sees touch-native button/tab wording; desktop/telnet keeps typed wording;
   typed-only commands keep typed wording for everyone.
2. **Content scope (2026-12-28):** Include starter/tutorial `dialogue/`, `items/`,
   and `rooms/` YAML files (~10 files) alongside system text (Go replies,
   `tips.yaml`, and `templates/`).
3. **PR split (2026-12-28):** Split into two PRs per `AGENTS.md`:
   - **PR 1 (Engine + system text):** `DeckReport.Grid()` / `HasTouchDeck()`,
     `SelectTouchVariant()`, pipeline/help/tips/GMCP wiring, guards/tests, plus
     Go command replies, `tips.yaml`, and `_datafiles/world/dogmud/templates/`.
   - **PR 2 (World content):** Starter/tutorial `dialogue/`, `items/`, and
     `rooms/` YAML files, verified with guards and in-game playtest.

## What the User Gets

- **Phone / tablet player (touch deck active):**
  - Tapping `Hint` with no quest reads *"Tap Interact > Talk to speak with them."*
    instead of *"Type talk \<name\>"*.
  - Periodic tips in both scrollback and the Comms tab say to tap `Hint` / open
    the Quests tab instead of typing `hint`.
  - Help pages (`help quests`, `help get`, `help look`, `help healing-spells`,
    `help enchanting`, etc.) and non-help templates name the real deck path or
    web panel tab (`Tap Interact > Talk`, `Open the Conditions tab`,
    `Long-press Look`, etc.) and wrap cleanly to narrow phone widths.
  - Starter/tutorial NPCs (Pothole Coulee shopkeeper, etc.), items (hooded
    lantern, mosaic map), and rooms describe the touch actions (`Tap Interact >
    Shop > List`, `Tap your lantern in Inventory or Interact > Hood`) instead of
    telling touch players to type commands.
- **Desktop / telnet / Mudlet player (no active touch deck):**
  - Exact same typed wording as before, zero visual noise, zero raw tag leaks.
- **Screen-reader player:**
  - If they are on a touch deck, button names in touch copy match the deck's
    actual visible/accessible labels; if they are on desktop/telnet without a
    deck, they keep typed wording.

## Design Outline

### 1. Single Deck-Grid Classifier & User Predicate
- In `internal/connections/clientsettings.go`:
  - Define `DeckGrid` (`DeckGridNone`, `DeckGridUpright`, `DeckGridSideways`,
    `DeckGridWide`) and `func (d DeckReport) Grid() DeckGrid` with the exact
    rules currently in `buttons.GridOf`.
  - Define `func (d DeckReport) HasTouchDeck() bool` returning
    `d.Grid() != DeckGridNone`.
- In `internal/buttons/layout.go`:
  - Delegate `GridOf(d)` to `d.Grid()` so there is one source of truth.
- In `internal/users/userrecord.go`:
  - Add `func (u *UserRecord) HasTouchDeck() bool`: returns `false` when
    `u == nil` or `u.ConnectionId() == 0`; otherwise returns
    `connections.GetClientSettings(u.ConnectionId()).Deck.HasTouchDeck()`.

### 2. Inline Tag Resolver & Validator (`internal/messaging/touch_copy.go`)
- Add `SelectTouchVariant(text string, touch bool) string` and
  `ValidateTouchVariantTags(text string) error`.
- **Fast path:** Check for any of the four literal tags (`<touch>`, `</touch>`,
  `<typed>`, `</typed>`). If none are present, return `text` unchanged with zero
  allocations.
- **Well-formed parsing:** Scan sequentially for `<touch>...</touch>` and
  `<typed>...</typed>`:
  - `touch == true`: emit `<touch>` inner text, omit `<typed>` span.
  - `touch == false`: emit `<typed>` inner text, omit `<touch>` span.
- **Malformed input handling (runtime safety vs static rejection):**
  - `ValidateTouchVariantTags` rejects unclosed tags, stray/orphan closing tags,
    mismatched closing tags, and nested `<touch>`/`<typed>` tags (enforced by
    guards and `tips.Validate`).
  - At runtime, `SelectTouchVariant` never panics and never leaks raw tags:
    orphan closing tags are stripped; an unclosed opening tag runs to end of
    string (kept if active mode, dropped if inactive); any nested tag inside an
    open span is stripped rather than leaked.
- **Idempotency:** Already-resolved text contains none of the four literal tags,
  so a second pass hits the fast path with zero allocations.

### 3. Pipeline, Trust Boundary & Delivery Wiring
- **Trust boundary:** `messaging.RenderForRecipient` skips `SelectTouchVariant`
  when `isPlayerChatCategory(in.Category)` is true (`CategorySpeech`,
  `CategoryWhisper`, `CategoryShout`, `CategoryEmote`, `CategoryBroadcast`), so
  player-typed chat cannot spoof `<touch>`/`<typed>` markup.
- **`messaging.RenderInput`** gains `TouchDeck bool`.
- **`messaging.RenderForRecipient`** runs `SelectTouchVariant(in.Text, in.TouchDeck)`
  at Stage 0 (when `!isPlayerChatCategory(in.Category)`), before anonymization,
  coloring, and word wrapping.
- **`users.UserRecord.queueText`** passes `TouchDeck: u.HasTouchDeck()`.
- **`rooms` (`internal/rooms/rooms.go`)** passes `TouchDeck: u.HasTouchDeck()`
  at every `RenderForRecipient` site where a recipient `UserRecord` is present
  (verified by unit test/guard).
- **`templates.ProcessHelp(fname string, data any, width int, touch bool)`**:
  Make `touch bool` an explicit required parameter (compile-time guard: no
  caller can silently forget it). Resolve `messaging.SelectTouchVariant(out, touch)`
  *before* `LayoutHelp(out, width)`. Update all callers (`internal/usercommands/help.go`,
  `renameself.go`, `admin.bounty.go`, and tests/guards) to pass `user.HasTouchDeck()`
  (or explicit `false`/`true` in tests).
- **`hooks.BroadcastTips`** resolves `messaging.SelectTouchVariant(tip, u.HasTouchDeck())`
  for the `events.Communication` payload sent to the Comms tab (scrollback
  already routes through `u.SendText`).
- **`modules/gmcp/gmcp.Char.go`** resolves `messaging.SelectTouchVariant(step.Hint, user.HasTouchDeck())`
  when populating `questPayload.Hint` (so any future quest hint using
  `<touch>`/`<typed>` renders cleanly in the web Quests panel too).
- **`tips.Validate`** calls `messaging.ValidateTouchVariantTags` on every tip at
  boot so malformed tags fail fast.

### 4. Copy Audit, Content Conversion & Required SOP Gates
- **Only convert commands that have a real touch control or web tab.** Verify
  every touch path against `internal/usercommands/touch_*.go` and `dashboard.js`
  (including screen-reader folded labels where applicable).
- **Keep typed wording for typed-only commands** (`password`, `rename`,
  `deletecharacter`, `ask`, `set fprompt`, `devtool`, Sable's spoken entry
  keywords, admin commands).
- **Player copy rules (`dogmud-player-copy`):** No raw balance numbers, no em
  dashes, ESL-clear phrasing, 80-char hard wrap. Keep `<typed>` variants
  byte-for-byte compatible with existing wording wherever possible.
- **Two-PR delivery & `AGENTS.md` SOP gates:**
  - **PR 1 (Engine + system text):**
    - Engine changes (`connections`, `buttons`, `messaging`, `users`, `rooms`,
      `templates`, `tips`, `hooks`, `gmcp`), guards/tests, Go command replies,
      `tips.yaml` (and `tips.golden` update if changed), and
      `_datafiles/world/dogmud/templates/` (help and non-help templates).
    - Update `docs/PATCH_NOTES.md`, `docs/roadmaps/CURRENT_BACKLOG.md`,
      `docs/README.md` (index this spec), and touched package `context.md` files
      (verified with `tools/context_md_audit.py`).
    - Run detached-worktree boot check (`C:/tmp/dogmud-boot-check/boot-check.exe`)
      and an in-game playtest (`source-command-playtest`) exercising `help` and
      `hint` prose (per `AGENTS.md` SOP #5 and #6).
  - **PR 2 (World content):**
    - Audited starter/tutorial `dialogue/*.yaml`, `items/*.yaml`, and
      `rooms/*.yaml`.
    - Update `docs/PATCH_NOTES.md` and `docs/roadmaps/CURRENT_BACKLOG.md`.
    - Run detached-worktree boot check and in-game playtest
      (`source-command-playtest`) exercising Pothole Coulee shop/tutorial
      dialogue, items, and room descriptions.

## Agent Post-Brainstorm Decisions

- Added explicit trust boundary skipping `<touch>`/`<typed>` resolution on
  player-authored chat categories (`isPlayerChatCategory`), moved `DeckGrid`
  into `internal/connections` to avoid duplicating `buttons.GridOf`, and made
  `touch bool` an explicit required parameter on `templates.ProcessHelp`
  (all from BAR review findings A-002, A-003, A-005, A-008).

## Scope / Out of Scope

**In scope:**
- Unified `DeckReport.Grid()` / `HasTouchDeck()`, `SelectTouchVariant()`, and
  `ValidateTouchVariantTags()`.
- Wiring across `RenderForRecipient` (users + rooms, excluding player chat),
  `ProcessHelp`, `BroadcastTips` (Comms), and `gmcp.Char` (quest hints).
- Auditing and updating Go command replies, `tips.yaml`, help and non-help
  templates (PR 1), and starter/tutorial `dialogue/`, `items/`, `rooms/` YAML
  (PR 2).
- Repo-wide tag-validity, leak-prevention, and `rooms.go` wiring guards.

**Out of scope:**
- Adding new touch buttons for commands that are currently typed-only.
- Rewriting admin-only commands/help or developer tools.
- Auditing every non-starter quest YAML file unless it contains `Type <command>`
  (quest hint wiring in `gmcp.Char` is defensive so future quest hints work
  automatically without leaking).

## Testing & Guards

- **Unit tests:**
  - `internal/messaging/touch_copy_test.go`: `touch=true/false`, nested `<ansi>`,
    multiple pairs, zero-alloc fast path, orphan closing tags, unclosed tags,
    nested tag rejection in `ValidateTouchVariantTags`, safe non-panicking
    runtime fallback, and player-chat trust boundary (`CategorySpeech`,
    `CategoryWhisper`, `CategoryShout`, `CategoryEmote`, `CategoryBroadcast`
    leave literal `<touch>`/`<typed>` untouched).
  - `internal/buttons/` & `internal/connections/`: pin `DeckReport.Grid()`,
    `HasTouchDeck()`, and `buttons.GridOf(d)` agreement across upright, sideways,
    wide, touch-off, and unreported decks.
  - `internal/templates/`: `ProcessHelp` wrapping with `touch=false` vs
    `touch=true` at widths 42 and 80.
  - `internal/rooms/`: verify `Room.SendText*` resolves `<touch>` vs `<typed>`
    per recipient's `HasTouchDeck()`.
  - `internal/hooks/broadcast_tips_test.go`: Comms-tab `events.Communication`
    receives resolved touch wording for a deck user and typed wording for a
    non-deck user.
  - `modules/gmcp/`: verify `questPayload.Hint` resolves `<touch>`/`<typed>` per
    recipient's `HasTouchDeck()`.
  - `internal/usercommands/hint_test.go` (and touched command tests): verify
    deck user gets touch wording and desktop user gets typed wording.
- **Guards (`internal/guards/`):**
  - New `touch_copy_guard_test.go`:
    1. Scans all `_datafiles/world/dogmud/templates/` (help and non-help),
       `tips.yaml`, `dialogue/`, `items/`, `rooms/`, `quests/`, and Go source
       string literals with `messaging.ValidateTouchVariantTags` (zero
       malformed/unclosed/nested tags).
    2. Verifies every `messaging.RenderForRecipient` call in `internal/rooms/rooms.go`
       and `internal/users/userrecord.go` sets `TouchDeck:`.
  - Extend `help_render_guard_test.go` to render every help template in BOTH
    `touch=false` and `touch=true` modes at width 42 and width 80, asserting
    zero leaked `<touch>`/`<typed>` tags and zero width overflow.

## Definition of Done

1. A player on a touch deck tapping `Hint` (no quest), reading `help` pages or
   non-help templates, receiving periodic tips (scrollback or Comms), talking to
   starter tutorial/shop NPCs, or inspecting starter items/rooms sees accurate
   button/tab instructions rather than `Type <command>` whenever a touch control
   exists.
2. A player on desktop/telnet (no touch deck) sees the exact typed wording with
   no raw `<touch>` or `<typed>` markup ever leaking, and player-typed chat
   cannot spoof `<touch>`/`<typed>` markup.
3. Repo-wide guards prove every authored `<touch>`/`<typed>` tag across
   templates, tips, quests, dialogue, items, rooms, and Go literals is
   well-formed, every help template fits width 42 and width 80 in both modes,
   and every `RenderForRecipient` delivery site wires `TouchDeck`.
4. Both PR 1 (engine + system text) and PR 2 (world content) pass CI, boot-check
   cleanly in detached worktrees, pass in-game playtests, update `PATCH_NOTES.md`,
   `CURRENT_BACKLOG.md`, `docs/README.md`, and package `context.md` files, and
   merge cleanly to `master`.
