# Stage 5a: Brief Room Descriptions & Small-Screen Combat Verbosity (#777)

**Date:** 2026-12-26  
**Epic:** `#783` (Phone, tablet and touchscreen play) — Stage 5 (`docs/roadmaps/TOUCH_ARC_ROADMAP.md`)  
**Issue:** `#777` (Brief room descriptions and lightest combat text on small screens)  
**Follow-up:** `#782` (Phone session measurement and remaining text-volume cuts, separate PR)  
**Review:** Blind BAR completed (`A-001`–`A-007` incorporated below)

---

## Intent

Moving and fighting on a phone currently floods a ~20-row portrait viewport (and ~9-row landscape/Map viewport) with 15–25 lines of repeated room prose on every step and full per-blow combat narration on every round.

Players on small screens should automatically get:
1. **Brief room descriptions** (first sentence of room prose plus fixtures, discovered hidden nouns, signs, roster, floor items, and exits) when walking back into a room they have already seen, while always seeing full prose on first visit and on explicit `look`.
2. **`light` combat verbosity** (round summaries) by default on small screens without overwriting their desktop preference.

Both defaults must be **device-aware (per-connection)** when the player has not explicitly set a preference, must never override an explicit `set brief` or `set combatverbosity` choice, and must tell the player once how to get full text back.

---

## Verified Facts

- **Prompt narrowing is already shipped:** `internal/users/prompt_narrow_words_test.go` switches vital bars to compact words below 80 columns whenever bars do not fit, and wraps between words. No prompt work is needed in this slice.
- **Visited-room tracking & `Look()` callers:** In `internal/usercommands/go.go:362`, `newlyMapped := actions.MarkRoomMappedIfSeen(user.Character, destRoom)` runs immediately before `Look("", user, destRoom, events.CmdSecretly)` (`go.go:648-650`), returning `true` on the player's first seen visit to a room (and remaining `false` if they walked through in pitch darkness before, so their first lit arrival still gets `newlyMapped == true`). An exhaustive audit of all non-test `Look()` callers in `internal/usercommands/` shows only `go.go` (which also serves `follow`) is revisit-arrival movement; `start.go` is new-character start (first visit), `admin.teleport.go` is admin teleport, and `default.go`/`read.go` are explicit look/read.
- **Room description pipeline:** `internal/rooms/roomdetails.go:61` (`GetDetails`) builds `details.Description` via `descriptionWithModifiers(r, details.Description)` and `wrapDescriptionParts(descParts, width, r)` (highlighting room nouns before wrapping, and supporting `tinymap` side-by-side or above-prose layout). `internal/usercommands/look.go:770-870` then outputs room title, `descriptions/room` (prose + `RoomAlerts` + `TrackingString`), fixtures (`fixtureLines`), discovered hidden nouns, private/public signs, roster (`actions.RenderRoster`), containers/gold/floor items, and exits.
- **Combat verbosity already exists:** `UserRecord.CombatVerbosity` (`yaml:"combatverbosity,omitempty"`) is read by `UserRecord.GetCombatVerbosity()` (`internal/users/userrecord.go:696`). Currently `cmdSetCombatVerbosity` (`internal/usercommands/set.go:668`) clears `user.CombatVerbosity = ""` when the player chooses `full` — which would collide with a device-aware `auto` default unless `full` is stored explicitly and `auto` clears to `""`.
- **Screen-reader auto-default precedent:** `internal/users/screenreader.go` sets `u.CombatVerbosity = "light"` explicitly when screen-reader mode turns on and emits a short under-80-col notice with the undo command (`Type set combatverbosity full to see every blow.`).
- **Phone vs tablet/desktop classification:** `internal/connections/clientsettings.go` stores `ClientSettings.Display` (`ScreenWidth`, `ScreenHeight`, defaulting to `80` / `DefaultScreenHeight` when `0`) and `ClientSettings.Deck` (`DeckReport{Reported, Rows, Cols, Touch, ...}`). `internal/buttons/layout.go:158` (`GridOf`) defines upright phones as `2x6` (`GridUpright`), sideways phones as `5x3` (`GridSideways`), and tablets as `2x(>6)` (`GridWide`).

---

## Prior Art & Unification Plan

- **Single phone-grid & small-screen predicate (`internal/connections`):** Define `DeckReport.IsPhoneGrid() bool` (`Reported && Touch && ((Rows == 2 && Cols == 6) || (Rows == 5 && Cols == 3))`) and `ClientSettings.IsSmallScreen() bool` (`Deck.IsPhoneGrid() || (Display.ScreenWidth > 0 && Display.ScreenWidth < 60)`) in `internal/connections/clientsettings.go`, called by `UserRecord.IsSmallScreen()`. Avoids duplicating phone deck geometry across packages (BAR `A-007`).
- **Single room-rendering pipeline (`internal/rooms/roomdetails.go`):** Refactor `GetDetails` to delegate to an unexported `getDetails(r, user, brief bool, tinymap ...[]string)` and expose `GetDetailsBrief(r, user, tinymap ...[]string)` (BAR `A-003`). Both full and brief modes share `LightRoomNouns`, `wrapDescriptionParts`, `tinymap` layout, `RoomAlerts`, `TrackingString`, and ANSI tag balancing.
- **Zero `EventFlag` sprawl (`internal/usercommands`):** Because `go.go` is the sole revisit-arrival `Look` caller, do NOT add a global `EventFlag` (`CmdArrivalLook`); instead have `Look` and `go.go` share an unexported `lookRoom(user, room, flags, brief bool)` helper in `internal/usercommands/look.go` (BAR `A-004`, `A-006`).
- **Single visited-room source of truth:** `go.go` passes `brief = !newlyMapped && user.IsBriefMode()` using the existing `newlyMapped` from `actions.MarkRoomMappedIfSeen` (BAR `A-004`).
- **Unified `set` setting pattern:** Follow `cmdSetCombatVerbosity` (`internal/usercommands/set.go`) for `cmdSetBrief`, emitting `events.UserSettingChanged{UserId, Name: "brief"}` and showing `(auto)` in `set` / `set brief` / `set combatverbosity` whenever the account setting is unset.

---

## User Rulings

1. **Brief room format (2026-12-26, 1B — verified via 10-room phone-width mock):** Show the **first sentence** of the room description plus fixtures, discovered hidden nouns, signs, roster, floor items, and exits. First visit to any room and explicit `look` always show the full room description.
2. **Per-connection / device-aware defaults (2026-12-26, 2A):** When a player has not explicitly set a preference (`""` / `auto`), small-screen connections automatically use brief room mode and `light` combat verbosity; switching back to desktop on the same character automatically uses full rooms and `full` combat verbosity. An explicit `set brief on|off` or `set combatverbosity full|medium|light` overrides the device default everywhere until reset to `auto`.
3. **Phone default combat verbosity (2026-12-26, 2):** `light` (round summaries).
4. **Slice split (2026-12-26, 3A):** Ship `#777` (brief rooms + small-screen combat verbosity) as its own PR first, followed by `#782` (phone session measurement and remaining noise cuts) as a separate slice.

---

## What the User Gets

- **On a phone (upright or sideways) or narrow screen (`< 60` cols), with default settings:**
  - Walking into a room for the **first time** (first seen visit) shows the full room description so lore, clues, and room nouns are never missed.
  - Walking back into a **previously visited** room shows the room title, the **first sentence** of the room description (with any room nouns in that sentence highlighted), plus fixtures, discovered hidden nouns, signs, mobs/players, floor items, and exits.
  - Typing `look` (or tapping `Interact > Look`) **always** shows the full room description.
  - Combat text automatically uses **`light`** verbosity (round summaries, with `AlwaysShow` lines intact).
  - Once per small-screen session (when at least one of brief or combat verbosity is active via `auto`), the player sees a concise notice explaining that brief room descriptions and/or light combat text are active for their small screen, that `look` shows full rooms, and how to change either via `set brief` / `set combatverbosity`.
- **On a desktop or tablet (`GridWide`, width ≥ 60), with default settings:**
  - Zero behavior change: full room descriptions and `full` combat verbosity.
- **On any device, via `set`:**
  - `set brief on|off|auto` lets any player force brief mode on (even on desktop), force full rooms (even on a phone), or return to device-aware `auto`.
  - `set combatverbosity full|medium|light|auto` stores explicit `full` (so phone players can opt into full combat text permanently without being overridden), `medium`, `light`, or clears back to device-aware `auto`.
  - `set` lists both `brief` and `combatverbosity` with their effective value and `(auto)` when device-driven.

---

## Design Outline

### 1. Small-Screen Detection & Atomic Notice Claim (`internal/connections` & `internal/users`)
- Add `DeckReport.IsPhoneGrid() bool` and `ClientSettings.IsSmallScreen() bool` in `internal/connections/clientsettings.go`:
  - `IsPhoneGrid()` is true for upright phone (`2x6`) or sideways phone (`5x3`) touch decks.
  - `IsSmallScreen()` is true when `Deck.IsPhoneGrid()` OR (`Display.ScreenWidth > 0 && Display.ScreenWidth < 60`).
  - Returns `false` for desktop, tablets (`GridWide` with width ≥ 60), AI ports, and unreported/default-width connections (`ScreenWidth == 0` → default 80).
- Add `ClientSettings.SmallScreenNoticed bool` (in-memory only, never persisted) and an atomic `connections.ClaimSmallScreenNotice(id ConnectionId) bool` helper that checks-and-sets `SmallScreenNoticed` under `UpdateClientSettings`'s lock (BAR `A-005`).
- Add `UserRecord.IsSmallScreen() bool` delegating to `connections.GetClientSettings(u.ConnectionId()).IsSmallScreen()` (false for nil user or connectionId 0).

### 2. Account Settings & Resolution (`internal/users` & `internal/usercommands/set.go`)
- **Brief mode:**
  - Add `BriefMode string` (`yaml:"briefmode,omitempty"`) to `UserRecord` (`""` = `auto`, `"on"`, `"off"`).
  - Add `UserRecord.IsBriefMode() bool`: `"on"` → `true`, `"off"` → `false`, else `u.IsSmallScreen()`.
  - Add `UserRecord.BriefModeLabel() string` (`"on"`, `"off"`, `"on (auto)"`, `"off (auto)"`) for `set` display.
  - Add `set brief [on|off|auto]` in `internal/usercommands/set.go`, firing `events.UserSettingChanged{UserId, Name: "brief"}`, plus `help brief` and an updated `help set`.
- **Combat verbosity:**
  - Update `cmdSetCombatVerbosity` (`internal/usercommands/set.go`): accept `full`, `medium`, `light`, and `auto`.
  - Storing `full` writes `user.CombatVerbosity = "full"` explicitly (no longer cleared to `""`); storing `auto` clears `user.CombatVerbosity = ""`.
  - Update `UserRecord.GetCombatVerbosity()` (`internal/users/userrecord.go`): when `u.CombatVerbosity == ""`, return `messaging.VerbosityLight` if `u.IsSmallScreen()`, else `messaging.VerbosityFull`. Explicit `"full"`, `"medium"`, `"light"` always return their parsed value regardless of screen size.
  - Add `UserRecord.CombatVerbosityLabel() string` showing `(auto)` when `u.CombatVerbosity == ""`, and update `help combatverbosity`.
  - Existing `screenreader.go` (`TurnOnScreenReader`) checks `u.CombatVerbosity == messaging.VerbosityLight.String()` (raw persisted field, not effective `GetCombatVerbosity()`) so turning on screen reader on a phone still persists `"light"` to the account as before.

### 3. Brief Room Extraction & Rendering (`internal/rooms` & `internal/usercommands`)
- **First-sentence helper (`internal/rooms/brief.go`):**
  - Add a pure helper `FirstSentence(text string) string` that extracts the first sentence from the first non-empty paragraph of `text`.
  - **Inline ANSI tag safety (BAR `A-002`):** While scanning runes/bytes for sentence terminators (`.`, `!`, `?`, plus optional closing quotes/parens `."`, `.)`, `.'`), skip over `<ansi ...>` and `</ansi>` tags so punctuation inside tag attributes never splits a sentence. After cutting at the sentence boundary, close any unclosed `<ansi ...>` tags opened before the cut so the output is always ANSI-balanced.
  - **Abbreviation & ellipsis safety:** Do not split on common abbreviations (`Mr.`, `Mrs.`, `Ms.`, `Dr.`, `St.`, `Capt.`, `Sgt.`, `Lt.`, `Prof.`, `etc.`) or ellipses (`...`). Fall back to the full first paragraph if no sentence boundary is found; return `""` for empty input.
- **Unified `GetDetails` & Mutator Contract (`internal/rooms/roomdetails.go`, BAR `A-003`):**
  - Factor `GetDetails` into an unexported `getDetails(r, user, brief bool, tinymap ...[]string)` shared by `GetDetails` (`brief = false`) and `GetDetailsBrief` (`brief = true`).
  - When `brief == true`: apply any `TextReplace` description mutator first, then take `FirstSentence` of that description (omitting `TextPrepend`/`TextAppend` prose modifiers so brief revisits stay concise; full `look` shows them), then pass the single-part slice through the exact same `wrapDescriptionParts` (`LightRoomNouns` + wrap + `tinymap` layout) pipeline. `NameModifier`, `AlertModifier` (`RoomAlerts`), and `TrackingString` are preserved identically in both modes.
- **Look & Movement Integration (`internal/usercommands/look.go` & `go.go`, BAR `A-004`, `A-006`):**
  - Extract an unexported `lookRoom(user *users.UserRecord, room *rooms.Room, flags events.EventFlag, brief bool) (bool, error)` helper in `look.go`.
  - `Look` calls `lookRoom(user, room, flags, false)` (explicit `look`, login `look`, `start.go`, `admin.teleport.go` always render full).
  - `go.go` calls `lookRoom(user, destRoom, events.CmdSecretly, !newlyMapped && user.IsBriefMode())` (first seen visit `newlyMapped == true` always renders full; revisit renders brief when `user.IsBriefMode()` is true; darkness/no-sight short-circuits before `GetDetailsBrief` as today).

### 4. One-Time Small-Screen Notice (`internal/hooks`, `modules/gmcp`, `internal/connections`, BAR `A-001`, `A-005`)
- Add a shared `MaybeSendSmallScreenNotice(u *users.UserRecord)` helper (on `MainWorker`):
  - Pre-check (before claiming): return immediately if `u == nil`, `!u.IsSmallScreen()`, or neither `BriefMode == ""` nor `CombatVerbosity == ""` is `auto`.
  - Atomically claim via `connections.ClaimSmallScreenNotice(u.ConnectionId())`; if already claimed, return.
  - Send one concise, under-80-col `CategorySystem` notice naming only the active `auto` default(s) and how to override (`look` for full rooms, `set brief`, `set combatverbosity`).
- Call `MaybeSendSmallScreenNotice` on every post-login path where a connection can be or become small-screen (never pre-login):
  1. `PlayerSpawn` (`internal/hooks/PlayerSpawn_HandleJoin.go`) — covers `/ws?cols=...` and pre-login Telnet NAWS.
  2. `Client.Display` (`modules/gmcp`) — covers both display width/height updates AND `deck` reports (touch controls toggled on or phone orientation change).
  3. Telnet NAWS resize update (when a logged-in telnet user resizes their terminal below 60 cols).

---

## Agent Post-Brainstorm Decisions

- Added `auto` option to both `set brief` and `set combatverbosity` and changed `set combatverbosity full` to persist `"full"` instead of `""`, so phone players who explicitly run `set combatverbosity full` are not overridden back to `light`.
- Dropped `events.CmdArrivalLook` in favor of an unexported `lookRoom(..., brief bool)` helper in `internal/usercommands/look.go` after verifying `go.go` is the sole revisit-arrival `Look` caller (BAR `A-004`, `A-006`).
- Added atomic `connections.ClaimSmallScreenNotice` and unified `DeckReport.IsPhoneGrid()` to eliminate notice races and duplicated deck dimensions (BAR `A-005`, `A-007`).

---

## Scope / Out of Scope

- **In Scope:**
  - `DeckReport.IsPhoneGrid()`, `ClientSettings.IsSmallScreen()`, `connections.ClaimSmallScreenNotice()`, `UserRecord.IsSmallScreen()`
  - `UserRecord.BriefMode` + `set brief on|off|auto` + `help brief` / `help set`
  - Device-aware `UserRecord.GetCombatVerbosity()` + `set combatverbosity full|medium|light|auto` + `help combatverbosity`
  - `rooms.FirstSentence` (ANSI-safe) + `rooms.GetDetailsBrief` + `go.go` revisit-brief integration
  - One-time per-connection small-screen notice across `PlayerSpawn`, `Client.Display` (including `deck`), and Telnet NAWS
- **Out of Scope (deferred to `#782`):**
  - Phone session line-count measurement script / report
  - Cutting login `who` table, ambient/idle lines, arrival/departure messages, or tips
  - Authored `brief:` YAML field on the 1,354 room files
  - Prompt changes (already shipped)

---

## Testing & Guards

- **Unit tests:**
  - `internal/connections`: `IsPhoneGrid()`, `IsSmallScreen()` across upright phone (`2x6`), sideways phone (`5x3`), tablet (`2x12`), narrow non-touch (`< 60`), desktop (`80` / `0`), and telnet NAWS widths; `ClaimSmallScreenNotice()` returns true once and false thereafter.
  - `internal/rooms`: `FirstSentence()` across multi-paragraph rooms, inline `<ansi>` tags (including periods inside tags and unclosed tags at cut point), abbreviations (`Mr.`, `St.`, `Dr.`), ellipses (`...`), quoted sentences (`."`), single-sentence rooms, empty strings; `GetDetailsBrief` noun highlighting, mutator `TextReplace` vs `TextPrepend`/`TextAppend`, `RoomAlerts`, and `tinymap` layout.
  - `internal/users`: `IsBriefMode()` and `GetCombatVerbosity()` matrix across (`auto`/`on`/`off` and `auto`/`full`/`medium`/`light`) × (small screen vs desktop), plus `TurnOnScreenReader()` persisting `"light"` even on a phone.
  - `internal/usercommands`: `set brief` / `set combatverbosity` round-trip (including `full` persisting explicitly and `auto` clearing to `""`), `go` first-visit (full) vs revisit (brief) vs explicit `look` (full), and dark-then-lit first seen visit (full).
  - `internal/hooks` / `modules/gmcp`: one-time small-screen notice on `PlayerSpawn`, `Client.Display` (display resize and phone deck report), and NAWS resize; suppressed when both settings are explicitly overridden; never claimed pre-login; never sent twice on one connection.
- **Content / Shipped-Data Guard:**
  - A test walking all shipped room YAML descriptions through `FirstSentence()` asserting every non-empty room description produces a non-empty brief string with balanced `<ansi>` tags.

---

## Definition of Done

1. Walking through previously visited rooms on a phone (upright or sideways) displays the room title, first sentence of prose (with highlighted nouns and balanced ANSI tags), fixtures/signs/hidden nouns, roster, floor items, and exits; first visit to any room and explicit `look` display the full room description.
2. Fighting on a phone with default settings uses `light` combat verbosity; logging into the same character on desktop uses full room descriptions and `full` combat verbosity.
3. Explicitly running `set brief off` or `set combatverbosity full` on a phone persists and overrides the phone default until reset with `auto`.
4. The small-screen notice appears once per phone session when auto defaults are active (across initial connect, `Client.Display`/deck report, and NAWS resize), is clear and under 80 columns, and is verified live on phone-sized viewport and desktop.
