# Touch Arc 5b: Small-Screen Text Cuts & Compact Pip Prompt (`#782`)

**Issue:** `#782` (under Epic `#783`, Touchscreen Arc Stage 5)
**Date:** 2026-12-26
**Status:** Revised after BAR review (pending owner approval)

## Intent

On a 38×20 phone screen (Galaxy S21 portrait with the touch deck open), every extra line pushes combat, exits, and NPC dialogue off screen or triggers `Page 1 of 2`. Stage 5a (`#777`) cut revisit room prose and defaulted small screens to `light` combat verbosity, but a live 38×20 phone WebSocket session capture (26 rooms, 944 rendered rows) showed four major remaining line-burners:

1. **First-visit room prose** (482 rows / 51.1% of the capture) triggered `Page 1 of 2` on **16 of 20 new rooms**, hiding hostile mobs, NPCs, and exits on Page 2.
2. **Per-move chrome** (`>>> You head towards the <dir> exit.` + wrapped `[Zone Name]` on the room title) consumed 3–4 rows on every step before room text began.
3. **Narrow word prompts** wrapped to 2 lines out of combat when injured/tired and **2–3 lines every combat round** (`[☾ HP:unhurt SP:fresh CP:strong] »\nSteppe Wolf[healthy] T:Tanker\nThp:badly hurt:`).
4. **Login burst & redundant scrollback tips** added `online` (4 lines/player, already sent in GMCP `Game.Who`), `inbox check` (`0 unread messages` when empty), redundant `print` spacers, and periodic `[Tip]` lines duplicated in both scrollback and the web client's Comms/Broadcasts tab.

This slice eliminates those measured line-burners on small screens while keeping desktop (≥ 80 cols), telnet Go-Ahead (Mudlet), AI, and screen-reader output unchanged and preserving explicit ways to get every cut line back.

## Verified Facts

- **Live 38×20 WebSocket capture** on `master` (`6b4cf9c69`, `Client.Display cols=38, rows=20, deck=6x2`):
  - `rooms=26`, `total_rows=944`, `16/20` first-visit rooms hit `Page 1 of 2` and buried exits/mobs on Page 2.
  - Brief revisits (`#777`) were 4–7 rows and never paged.
  - Login emitted 55 rows: 4-line small-screen notice, 24-line MOTD, 4 lines/player for `online`, 2–3 lines for `inbox check` (`0 unread`), plus `print` blank lines.
- **Prompt rendering** (`internal/users/userrecord.prompt.go`):
  - `CommandPromptBody` renders `render(u.ScreenReader)`; when `wraps && !u.ScreenReader && width < MaxAutoWrapWidth && util.WidestLine(promptOut) > width`, it currently re-renders with `words=true` (`vitalWord`).
  - `renderVitalBar` uses 256-color bands: `71` (green, >60%), `221` (gold, >30%), `203` (red, ≤30%), measured in `float64` against `effectiveMax = max(maxValue - max(reserved, 0), 1)`.
  - `internal/util/util.go` (`unicodeToAscii`) already maps `'●': "o"` and `'○': "o"`; `'◕'`, `'◐'`, `'◔'` are not yet in `unicodeToAscii` (and `internal/util/ascii_coverage_test.go` guards every shipped Unicode glyph).
  - Existing tests `internal/users/prompt_narrow_words_test.go` and `internal/users/prompt_wrap_test.go` pin the 2026-11-26 word-form fallback on narrow screens.
- **First-visit vs revisit look** (`internal/usercommands/go.go:648`):
  - Currently calls `lookWithBrief("", user, destRoom, events.CmdSecretly, !newlyMapped && user.IsBriefMode())`.
  - `go.go:381-386` unconditionally sends `fmt.Sprintf(string(c.ExitRoomMessageWrapper), fmt.Sprintf("You head %s.", exit.DeparturePhrase(exitName)))` to the moving player (sneak uses a separate `You sneak ...` branch).
- **Room title template** (`_datafiles/world/default/templates/descriptions/room-title.template`):
  - Renders `.: [sym] Title [Zone] [PK Area]` from `rooms.RoomTemplateDetails` (`Zone` is already omitted when `""`).
- **Login commands** (`_datafiles/config.yaml:71-81`, `internal/hooks/PlayerSpawn_HandleJoin.go:312-323`):
  - `OnLoginCommands` queues `emote ...`, `print`, `motd`, `print`, `online`, `print`, `inbox check`, `print`, `mudletmap`, `checkclient`.
  - `internal/usercommands/inbox.go:20-23` unconditionally prints `Inbox.UnreadMessageWithCheck` even when `CountUnread() == 0 && CountRead() == 0`.
- **Periodic tips** (`internal/hooks/NewRound_BroadcastTips.go`, `internal/usercommands/set.go:44-45`):
  - `BroadcastTips` checks `u.GetConfigOption("tips")` (`nil` = on, `false` = off) and sends both `CategoryTip` (scrollback) and `events.Communication{CommType: "broadcast", Name: "Tip"}` (Comms tab).

## Prior Art & Unification Plan

- **Single compact small-screen web predicate:** Add one helper on `UserRecord`: `IsCompactSmallScreenWeb() bool` returning `u != nil && !u.ScreenReader && u.IsSmallScreen() && connections.IsWebsocket(u.ConnectionId())`. Reuse it for both compact login (§3) and `tips` scrollback suppression (§4) so screen-reader and non-websocket clients are uniformly exempted in one place.
- **Single vital-pool math helper:** Extract an internal `vitalPoolPct(current, maxValue, reserved int) (pct float64, color string)` helper in `internal/users/userrecord.prompt.go` shared by `renderVitalBar`, `vitalWord`, and `renderVitalPip` so `effectiveMax`, clamping, float64 percentage, and the `71`/`221`/`203` color breakpoints live in one place.
- **Unified prompt pipeline:** Replace the `words bool` parameter on `UserRecord.processPromptString` with a 3-state `promptVitalStyle` enum (`promptVitalBars`, `promptVitalWords`, `promptVitalPips`) so desktop bars, screen-reader words, and narrow pips share one token-substitution pipeline.
- **Unified login filter:** Perform all small-screen web login trimming (`online`, zero-unread `inbox check`, and redundant `print` spacers) in one filter helper inside `internal/hooks/PlayerSpawn_HandleJoin.go`, leaving `internal/usercommands/inbox.go` and `_datafiles/config.yaml` untouched.
- **Device-aware `auto` setting pattern:** Follow the exact `on|off|auto` pattern established by `set brief` and `set combatverbosity` in `#777` for `set tips` (`nil` = `auto`, `bool(true)` = explicit `on`, `bool(false)` = explicit `off`).
- **Room title zone omission:** Reuse the existing `{{ if ne .Zone "" }}` guard already in `room-title.template` by clearing `details.Zone` inside `rooms.GetDetailsBrief` (`brief == true`) — zero template branching or duplicate templates.

## User Rulings

1. **Compact prompt style (owner, 2026-12-26):** Replace the narrow-screen word-form fallback (`< 80` cols when 10-block bars overflow) with single-glyph colored pips (Option C: `●` / `◕` / `◐` / `◔` colored by vital band). Screen-reader accounts keep words (`vitalWord`); desktop (`≥ 80` cols), Go-Ahead (Mudlet), AI connections, and narrow screens where 10-block bars still fit keep 10-block bars unchanged.
2. **Brief on first visit + per-move chrome (owner, 2026-12-26):** When `user.IsBriefMode()` is true, walking arrivals show brief prose on **both first visit and revisits**, omit `>>> You head towards the <dir> exit.`, and omit `[Zone Name]` from the room title line. Explicit `look` still shows full room prose and `[Zone Name]`, and `set brief off` restores full walking output anywhere.
3. **Compact login & device-aware tips (owner, 2026-12-26):**
   - On compact small-screen web logins (`IsCompactSmallScreenWeb()`), skip `online` (already in GMCP `Game.Who`), skip `inbox check` when unread count is 0 (still shown when unread > 0 or on explicit `inbox` / `inbox check`), and collapse redundant `print` spacers.
   - On compact small-screen web connections with `tips` on `auto`, keep tips in Comms/Broadcasts and suppress the redundant scrollback `[Tip]` line; `set tips on|off|auto` lets players override or restore.
4. **Device-aware `auto` contract (owner, 2026-12-26):** Every automatic cut activates via `auto` on small screens (`< 60` cols / phone deck; prompt pips reuse the existing `< 80` bar-overflow rule), leaves desktop, telnet Go-Ahead, AI, and screen-reader clients untouched, and provides an explicit command (`look`, `who`/`online`, `inbox`, `set brief off`, `set tips on`, `set prompt`) to restore or inspect any trimmed output.

## What the User Gets

- **Single-line prompts on phones:** Normal prompt shrinks from `[☀ HP:unhurt SP:fresh CP:strong]:` (33–42 cols) to `[☀ HP:● SP:● CP:●]:` (19 cols, 1 line even at 30 cols). Solo fight prompt fits **1 line at 38 cols** (`[☀ HP:● SP:● CP:●] » Steppe Wolf[●]:`), and tanked fight prompt drops from 3 lines to 1–2 lines. Companion/pool reservations remain visible via a 1-char `:` marker beside the pip when `reserved > 0`.
- **No more `Page 1 of 2` hiding mobs and exits in new rooms:** Walking into any room in brief mode shows the room title (without wrapping `[Zone Name]`), first sentence, fixtures, mobs, items, and exits immediately on one phone screen; tapping/typing `look` shows the full room prose and `[Zone Name]`.
- **Cleaner movement:** Walking in brief mode skips the redundant `>>> You head towards the <dir> exit.` echo (sneak and party-follow messages stay because they carry tactical state).
- **Trimmer phone login:** Small-screen web logins drop the multi-line `online` list (4 lines per online player, already in GMCP), drop the zero-unread `inbox check` lines, and collapse redundant blank lines while keeping MOTD and the one-time small-screen notice.
- **No duplicate `[Tip]` scrollback on phone web clients:** Tips still appear in the Comms/Broadcasts tab by default (`comms only (auto)`), and `set tips on` (or bare `set tips`) restores scrollback tips anytime.

## Design Outline

### 1. Single-Glyph Colored Pip Prompt (`internal/users`, `internal/util`)
- Add 1-column ASCII fallbacks in `internal/util/util.go` (`unicodeToAscii`), keeping existing `'●': "o"` untouched and avoiding `:` (the reserved-pool marker):
  - `'●': "o"` (≥75%, existing)
  - `'◕': "O"` (50–74%)
  - `'◐': "/"` (25–49%)
  - `'◔': "."` (<25%)
- Extract internal `vitalPoolPct(current, maxValue, reserved int) (pct float64, color string)` in `internal/users/userrecord.prompt.go` using floating-point math (`float64(current) / float64(effectiveMax) * 100.0`) and the existing `71` (>60%), `221` (>30%), `203` (≤30%) color bands; reuse it across `renderVitalBar`, `vitalWord`, and `renderVitalPip`.
- Introduce `promptVitalStyle` (`promptVitalBars`, `promptVitalWords`, `promptVitalPips`) in `internal/users/userrecord.prompt.go`.
- Add helper `renderVitalPip(current, maxValue, reserved int) string`:
  - Calls `vitalPoolPct(current, maxValue, reserved)`.
  - Picks shape by 4 buckets (matching `vitalWord`, so shape alone carries meaning without relying on color alone): `●` (≥75%), `◕` (50–74%), `◐` (25–49%), `◔` (<25%).
  - Wraps the glyph in `<ansi fg="<color>"><glyph></ansi>`.
  - When `reserved > 0`, appends `<ansi fg="black-bold">:</ansi>` (1 col, ASCII-safe, distinct from all 4 ASCII pip fallbacks) so reserved pools are never silently hidden.
- In `processPromptString(promptStr string, style promptVitalStyle)`:
  - `{hpbar}`, `{stbar}`, `{cvbar}`: bars in `promptVitalBars`, words in `promptVitalWords`, `renderVitalPip` in `promptVitalPips`.
  - `{tankbar}`: in `promptVitalPips`, renders ` ` + `renderVitalPip(...)` (dropping the verbose `Thp:` prefix to save columns).
  - `{targethealth}`: in `promptVitalPips`, renders `renderVitalPip(tHealth, tMax, 0)` (replacing 6–10 char health words like `badly hurt` with 1 col).
- In `CommandPromptBody`:
  - Keep `u.ScreenReader` → `promptVitalWords`.
  - Keep `!wraps` (AI port / Go-Ahead) and `width >= MaxAutoWrapWidth` → `promptVitalBars`.
  - Preserve the existing narrow-screen overflow trigger (`wraps && !u.ScreenReader && width < MaxAutoWrapWidth && util.WidestLine(promptOut) > width`), switching its fallback from `promptVitalWords` to `promptVitalPips`. (If 10-block bars already fit within `width`, bars stay unchanged.)
- Update `prompt_narrow_words_test.go` and `prompt_wrap_test.go` to pin the new owner ruling (pips on narrow non-SR overflow, words pinned for `ScreenReader: true`, bars pinned for 80+ cols / AI / Go-Ahead / narrow screens where bars fit).

### 2. Brief Mode on First Visit + Per-Move Chrome Trimming (`internal/usercommands/go.go`, `internal/rooms/roomdetails.go`)
- In `internal/usercommands/go.go`:
  - Change arrival look from `!newlyMapped && user.IsBriefMode()` to `user.IsBriefMode()`. (`MarkRoomMappedIfSeen` and `NotifyRoomMapped` remain unchanged so mapping and exploration quests still fire on first visit.)
  - Suppress the non-sneak self-echo `You head <dir>.` when `user.IsBriefMode()` is true. Keep `You sneak <dir>.`, `You follow the party leader.`, and all room-broadcast leave/arrive lines to other players/mobs unchanged (including `LearnSecretExitWatching`).
  - Note: explicit `set brief on` on any device opts into this same unified brief walking mode; desktop/tablet/telnet/Mudlet users on default `auto` have `IsBriefMode() == false` and are unchanged; `set brief off` restores full walking output anywhere.
- In `internal/rooms/roomdetails.go`:
  - When `brief == true` in `getDetails`, leave `details.Zone` empty (`""`) so `room-title.template` omits `[Zone Name]` on brief arrivals without altering the template. Explicit `look` (`GetDetails`, `brief == false`) still includes `[Zone Name]`.
- Update help prose (`brief.template`, `set.template`) and small-screen notice (`internal/users/small_screen.go`) to accurately state that brief mode applies when walking (not only "on revisits") and `look` shows full room descriptions.

### 3. Compact Small-Screen Web Login (`internal/users`, `internal/hooks/PlayerSpawn_HandleJoin.go`)
- Add `IsCompactSmallScreenWeb() bool` on `UserRecord` (`u != nil && !u.ScreenReader && u.IsSmallScreen() && connections.IsWebsocket(u.ConnectionId())`).
- Extract a pure filter helper `filterLoginCommands(cmds []string, compactWeb bool, unreadMail int) []string` in `internal/hooks/PlayerSpawn_HandleJoin.go`:
  - When `compactWeb` is false, returns `cmds` unchanged.
  - When `compactWeb` is true, drops `online` and drops `inbox check` if `unreadMail == 0`, then collapses consecutive `print` commands and drops any leading/trailing `print` orphaned by skipped entries.
- `internal/usercommands/inbox.go` and `_datafiles/config.yaml` remain completely unchanged, so explicit `inbox check`, desktop, telnet, Mudlet, and screen-reader logins behave identically to before.

### 4. Device-Aware `set tips` (`internal/users`, `internal/usercommands/set.go`, `internal/hooks/NewRound_BroadcastTips.go`)
- Add helper methods on `UserRecord` (matching `BriefMode` / `CombatVerbosity` in `#777`):
  - `IsTipsAuto() bool`: true when `GetConfigOption("tips") == nil`.
  - `TipsInScrollback() bool`: explicit `bool` if set; when `nil` (`auto`), `!u.IsCompactSmallScreenWeb()`.
  - `TipsInComms() bool`: false only when explicitly set to `bool(false)`; true for `bool(true)` and `nil` (`auto`).
  - `TipsLabel() string`: `"on"` (explicit true), `"off"` (explicit false), `"comms only (auto)"` (when `nil` and `u.IsCompactSmallScreenWeb()`), or `"on (auto)"` (when `nil` otherwise).
- In `internal/hooks/NewRound_BroadcastTips.go`:
  - Send `CategoryTip` scrollback line only when `u.TipsInScrollback()`.
  - Send `events.Communication` (`CommType: "broadcast"`, `Name: "Tip"`) when `u.TipsInComms()`.
- In `internal/usercommands/set.go`:
  - Upgrade `case "tips", "hints"` to accept `on`, `off`, `auto` (explicit `true`, explicit `false`, or clear key to `nil`).
  - Bare `set tips` (no args) toggles based on `!u.TipsInScrollback()`: on a small-screen web client in `auto` (`comms only (auto)`), bare `set tips` explicitly turns scrollback `on` (`true`); on desktop in `auto` (`on (auto)`), bare `set tips` explicitly turns tips `off` (`false`).
  - Display `u.TipsLabel()` in `set` status output.
  - Update `set.template` help text.

### 5. Docs & Patch Notes
- Update `docs/PATCH_NOTES.md` (player-facing, no raw numbers, no em dashes, LF endings).
- Update touched package `context.md` files (`internal/users`, `internal/rooms`, `internal/usercommands`, `internal/hooks`, `internal/util`) and verify with `tools/context_md_audit.py`.

## Agent Post-Brainstorm Decisions

- Added a 1-character dim `:` reserved-pool indicator on `renderVitalPip` when `reserved > 0`, preserving DOGMud's existing three-region reservation contract so companion-heavy players don't lose visibility into reserved pools when switching from bars to pips.
- Unified all small-screen web login trimming (`online`, zero-unread `inbox check`, and redundant `print` spacers) in `filterLoginCommands` inside `PlayerSpawn_HandleJoin.go` rather than modifying `inbox.go` or `_datafiles/config.yaml`, keeping explicit `inbox check` and non-web/desktop logins untouched.
- Added `UserRecord.IsCompactSmallScreenWeb()` (`!ScreenReader && IsSmallScreen() && IsWebsocket`) so screen-reader accounts on phones are uniformly exempted from web-compact login and tip cuts.

## Scope / Out of Scope

**In scope:**
- Single-glyph colored pip prompt (`●`/`◕`/`◐`/`◔` + `:` reserve marker) on narrow non-screen-reader overflow, shared `vitalPoolPct` helper, and 1-column ASCII fallback table entries.
- Brief mode on first visit as well as revisits when walking; omitting `You head <dir>.` and `[Zone Name]` on brief arrivals.
- Filtering `online`, zero-unread `inbox check`, and redundant `print` spacers on compact small-screen web logins inside `HandleJoin`.
- Device-aware `set tips on|off|auto` (with deterministic bare `set tips` toggle and `TipsLabel()`).
- Help templates, `PATCH_NOTES.md`, `context.md`, unit/guard tests, and post-change 38×20 live capture verification.

**Out of scope:**
- Shop `list` card layout redesign (touch `Shop > Buy` grid already provides compact shopping).
- Global ambient / idle chatter rate changes (already quiet in live measurement: 10 rows / 40s).
- MOTD shortening or web-client HTML/CSS changes.
- Word-wrapper consolidation (`#1012`, Stage 6).

## Testing & Guards

- **Unit tests:**
  - `internal/users`: `vitalPoolPct` & `renderVitalPip` (4 shape buckets, 3 color bands, float64 precision near thresholds, reserved `:` marker, ASCII downgrade produces 4 distinct 1-col glyphs not colliding with `:`), `CommandPromptBody` (pips on narrow non-SR overflow, words on `ScreenReader: true`, bars on 80+ / AI / Go-Ahead / narrow screens where bars fit, solo fight prompt fits 1 line at 38 cols), `IsCompactSmallScreenWeb` (false for SR, telnet, desktop), `TipsInScrollback`/`TipsInComms`/`TipsLabel` across `auto`/explicit `on`/`off`.
  - `internal/rooms`: `GetDetailsBrief` clears `Zone`, `GetDetails` keeps `Zone`.
  - `internal/usercommands`: walking in brief mode gives brief prose on first visit AND omits `You head <dir>.` while keeping `You sneak`, party-follow, room broadcasts, and `MarkRoomMappedIfSeen`; explicit `look` still shows full prose + `[Zone]`; `set tips on|off|auto` + bare toggle from `comms only (auto)` and `on (auto)`.
  - `internal/hooks`: `filterLoginCommands` & `HandleJoin` (skips `online`, zero-unread `inbox check`, and collapses `print` spacers for compact small-screen web; keeps `inbox check` when unread > 0; unchanged for desktop, telnet, and screen-reader); `BroadcastTips` sends Comms-only for compact small-screen web `auto`, both for explicit `on`/desktop/SR/telnet, neither for explicit `off`.
- **Guards:**
  - Existing `internal/util/ascii_coverage_test.go` verifies all new pip runes have ASCII mappings.
  - Existing `internal/guards/...` and `tools/context_md_audit.py`.
- **Live 38×20 re-measurement & smoke test:**
  - Re-run the 38×20 phone capture script against a local server to verify standard first-visit rooms no longer page, prompts fit 1 line solo, login drops `online` and zero-unread `inbox check`, and manual phone/desktop smoke passes.

## Definition of Done

- On a 38×20 phone WebSocket session, walking into new and revisited rooms displays the room title (without `[Zone Name]`), first sentence, fixtures, mobs, items, and exits without triggering `Page 1 of 2` on standard rooms, and without `You head <dir>.` chrome.
- Normal prompts and solo fight prompts render on a single line at 38 columns using colored shape pips (`●`/`◕`/`◐`/`◔`) with `:` reserved-pool visibility, while screen-reader accounts still receive words and desktop (≥80 cols), telnet Go-Ahead, AI, and wide-enough narrow screens still receive 10-block bars.
- Compact small-screen web logins omit `online`, zero-unread `inbox check`, and orphaned `print` blank lines, and periodic tips route to Comms/Broadcasts (`comms only (auto)`) without duplicating into scrollback unless overridden with `set tips on` or bare `set tips`.
- Explicit `look`, `who`/`online`, `inbox` / `inbox check`, `set brief off`, and `set tips on` restore any trimmed information on demand.
- Desktop (≥80 cols), telnet Go-Ahead (Mudlet), AI, and screen-reader behavior is unchanged.
