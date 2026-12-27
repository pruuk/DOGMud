# Implementation Plan: Stage 5a — Brief Room Descriptions & Small-Screen Combat Verbosity (#777)

**Date:** 2026-12-26  
**Spec:** `docs/superpowers/specs/2026-12-26-touch-5a-brief-rooms-and-combat-verbosity-design.md` (approved 2026-12-26)  
**Branch:** `feature/touch-5a-brief-rooms` (from `master` `f0f8ea41f`)  
**Epic / Issue:** `#783` / `#777`  
**Review:** Blind BAR completed (`A-001`–`A-007` incorporated below)

---

## Stage Overview

1. **Stage 1 — Small-screen detection & atomic notice claim (`internal/connections`)**
   - `DeckReport.IsPhoneGrid()`, `ClientSettings.IsSmallScreen()`, `ClientSettings.SmallScreenNoticed`, and atomic `ClaimSmallScreenNotice(id)`.
2. **Stage 2 — Account settings & device-aware resolution (`internal/users`, `internal/usercommands/set.go`)**
   - `UserRecord.BriefMode`, `IsSmallScreen()`, `IsBriefAuto()`, `IsBriefMode()`, `BriefModeLabel()`, `IsCombatVerbosityAuto()`, device-aware `GetCombatVerbosity()`, `CombatVerbosityLabel()`, `screenreader.go` persistence fix, `set brief on|off|auto`, `set combatverbosity full|medium|light|auto`, and help files.
3. **Stage 3 — ANSI-safe `FirstSentence` & unified `GetDetailsBrief` (`internal/rooms`)**
   - `rooms.FirstSentence(text)` with read-only tag lookahead, `<ansi>` balancing on both cut and fallback, abbreviation/ellipsis handling, unified `getDetails(..., brief bool, ...)`, and shipped-data content guard over all room YAMLs.
4. **Stage 4 — Revisit-arrival brief `lookRoom` integration (`internal/usercommands/look.go`, `go.go`)**
   - Unexported `lookRoom(user, room, flags, brief)` including sight/darkness resolution at its entry, shared by `Look` (`brief = false`) and `go.go` (`brief = !newlyMapped && user.IsBriefMode()`).
5. **Stage 5 — One-time small-screen notice across `PlayerSpawn`, `Client.Display`, and Telnet NAWS (`internal/events`, `internal/users`, `internal/hooks`, `modules/gmcp`, `internal/inputhandlers`)**
   - `MaybeSendSmallScreenNotice(u)` on `MainWorker`, wired to `HandleJoin`, `clientDisplayHandler`, and `events.ScreenSizeChanged` emitted unconditionally on width change by Telnet NAWS / ANSI resize handlers.

---

## Stage 1: Small-Screen Detection & Atomic Notice Claim (`internal/connections`)

### Red (Tests & Guards First)
- Create `internal/connections/small_screen_test.go`:
  - `TestDeckReport_IsPhoneGrid`: verifies `2x6` upright (`Touch: true, Reported: true`) and `5x3` sideways (`Touch: true, Reported: true`) return `true`; `2x12` wide tablet, `Touch: false`, `Reported: false`, and `0x0` return `false`.
  - `TestClientSettings_IsSmallScreen`: verifies phone deck (even with `ScreenWidth: 64`), narrow web/telnet (`ScreenWidth: 38`, `59`), and boundary (`ScreenWidth: 60` → `false`, `ScreenWidth: 0` default → `false`, tablet `2x12` at `ScreenWidth: 80` → `false`).
  - `TestClaimSmallScreenNotice_AtomicOncePerConnection`: registers a test connection, asserts first `ClaimSmallScreenNotice(id)` returns `true`, second returns `false`, and unknown connection ID returns `false`.

### Break / Stress Verification
- Temporarily change `< SmallScreenMaxWidth` to `<= SmallScreenMaxWidth` and confirm `TestClientSettings_IsSmallScreen` fails at width 60.
- Temporarily omit `cs.SmallScreenNoticed = true` in `ClaimSmallScreenNotice` and confirm the second call fails the once-only assertion.

### Green (Implementation Pseudocode)
In `internal/connections/clientsettings.go`:
```go
// SmallScreenMaxWidth is the exclusive column threshold below which a
// connection is treated as a small screen (phones, narrow panes).
const SmallScreenMaxWidth = 60

// ClientSettings addition:
SmallScreenNoticed bool // in-memory only; true once the small-screen auto-default notice was sent

// IsPhoneGrid reports whether d describes an upright (2x6) or sideways (5x3)
// phone touch deck.
func (d DeckReport) IsPhoneGrid() bool {
    if !d.Reported || !d.Touch {
        return false
    }
    return (d.Rows == 2 && d.Cols == 6) || (d.Rows == 5 && d.Cols == 3)
}

// IsSmallScreen reports whether this connection is a phone or narrow screen
// (< SmallScreenMaxWidth cols, or a phone touch deck in either orientation).
func (c ClientSettings) IsSmallScreen() bool {
    if c.Deck.IsPhoneGrid() {
        return true
    }
    return c.Display.ScreenWidth > 0 && int(c.Display.ScreenWidth) < SmallScreenMaxWidth
}

// ClaimSmallScreenNotice atomically marks SmallScreenNoticed on id and
// returns true only on the first call for that connection.
func ClaimSmallScreenNotice(id ConnectionId) bool {
    claimed := false
    UpdateClientSettings(id, func(cs *ClientSettings) {
        if !cs.SmallScreenNoticed {
            cs.SmallScreenNoticed = true
            claimed = true
        }
    })
    return claimed
}
```
Verify `UpdateClientSettings` is a no-op when `id` is not registered so unknown IDs return `false`.

### Refactor
- Update `internal/connections/context.md` with `DeckReport.IsPhoneGrid`, `ClientSettings.IsSmallScreen`, `SmallScreenMaxWidth`, and `ClaimSmallScreenNotice`.
- Run `go test ./internal/connections/...`.

---

## Stage 2: Account Settings & Device-Aware Resolution (`internal/users`, `internal/usercommands/set.go`)

### Red (Tests & Guards First)
- Create `internal/users/small_screen_settings_test.go`:
  - `TestUserRecord_IsBriefMode_Matrix`: tests `BriefMode` in `{"", "on", "off"}` × `{desktop conn, phone deck conn, narrow 38-col conn, nil user}`, `IsBriefAuto()`, and `BriefModeLabel()`.
  - `TestUserRecord_GetCombatVerbosity_Matrix`: tests `CombatVerbosity` in `{"", "full", "medium", "light"}` × `{desktop conn, phone deck conn, narrow 38-col conn, nil user}`, `IsCombatVerbosityAuto()`, and `CombatVerbosityLabel()`.
  - `TestTurnOnScreenReader_OnPhoneStillPersistsLight`: connects user on a 38-col phone (so `GetCombatVerbosity()` is already `VerbosityLight` via `auto`, while `u.CombatVerbosity == ""`), calls `u.TurnOnScreenReader()`, asserts it returns `true`, persists `u.CombatVerbosity == "light"`, and fires `UserSettingChanged{Name: "combatverbosity"}`.
- Create `internal/usercommands/set_brief_test.go`:
  - `set brief` (no args) displays effective value with `(auto)` when unset and lists `on`, `off`, `auto`.
  - `set brief on` / `off` / `auto` updates `user.BriefMode` (`"on"`, `"off"`, `""`), fires `UserSettingChanged{Name: "brief"}`, and rejects invalid values with a refusal naming `on`, `off`, `auto`.
  - `set combatverbosity` (no args) displays `CombatVerbosityLabel()` (showing `(auto)` when unset) and lists `full`, `medium`, `light`, `auto`; invalid arg refuses listing all four.
  - `set combatverbosity full` persists `"full"` (not `""`) so on a phone `GetCombatVerbosity()` returns `VerbosityFull`; `set combatverbosity auto` clears `user.CombatVerbosity = ""` so on a phone it returns `VerbosityLight`.
  - `set` summary lists both `brief` and `combatverbosity`.

### Break / Stress Verification
- Temporarily leave `if choice == "full" { user.CombatVerbosity = "" }` in `cmdSetCombatVerbosity` and verify the phone-override test fails (`GetCombatVerbosity()` falls back to `light` instead of `full`).
- Temporarily leave `u.GetCombatVerbosity() == messaging.VerbosityLight` in `TurnOnScreenReader` and verify `TestTurnOnScreenReader_OnPhoneStillPersistsLight` fails.

### Green (Implementation Pseudocode)
In `internal/users/userrecord.go`:
```go
BriefMode string `yaml:"briefmode,omitempty"` // Room brief mode: "" (auto), "on", "off"

func (u *UserRecord) IsSmallScreen() bool {
    if u == nil || u.connectionId == 0 {
        return false
    }
    return connections.GetClientSettings(u.connectionId).IsSmallScreen()
}

func (u *UserRecord) IsBriefAuto() bool {
    return u != nil && strings.TrimSpace(u.BriefMode) == ``
}

func (u *UserRecord) IsBriefMode() bool {
    if u == nil {
        return false
    }
    switch strings.ToLower(strings.TrimSpace(u.BriefMode)) {
    case `on`:
        return true
    case `off`:
        return false
    default:
        return u.IsSmallScreen()
    }
}

func (u *UserRecord) BriefModeLabel() string {
    state := `off`
    if u.IsBriefMode() {
        state = `on`
    }
    if u.IsBriefAuto() {
        return state + ` (auto)`
    }
    return state
}

func (u *UserRecord) IsCombatVerbosityAuto() bool {
    return u != nil && strings.TrimSpace(u.CombatVerbosity) == ``
}

func (u *UserRecord) GetCombatVerbosity() messaging.Verbosity {
    if u == nil {
        return messaging.VerbosityFull
    }
    if u.IsCombatVerbosityAuto() {
        if u.IsSmallScreen() {
            return messaging.VerbosityLight
        }
        return messaging.VerbosityFull
    }
    return messaging.ParseVerbosity(u.CombatVerbosity)
}

func (u *UserRecord) CombatVerbosityLabel() string {
    v := u.GetCombatVerbosity().String()
    if u.IsCombatVerbosityAuto() {
        return v + ` (auto)`
    }
    return v
}
```
In `internal/users/screenreader.go`:
- Check `strings.EqualFold(strings.TrimSpace(u.CombatVerbosity), messaging.VerbosityLight.String())` (persisted field, not effective `GetCombatVerbosity()`).

In `internal/usercommands/set.go`:
- Wire `case "brief": return cmdSetBrief(user, args)` and add `brief` row (`user.BriefModeLabel()`) to `set` listing; update `combatverbosity` row to use `user.CombatVerbosityLabel()`.
- `cmdSetBrief(user, args)`:
  - `len(args) < 1`: sends current `user.BriefModeLabel()` + options (`on`, `off`, `auto`) and `help brief`.
  - Validates `choice` in `{"on", "off", "auto"}`; refuses otherwise naming `on`, `off`, `auto`.
  - Sets `user.BriefMode = ""` for `"auto"`, else `choice`; confirms and queues `events.UserSettingChanged{UserId: user.UserId, Name: "brief"}`.
- `cmdSetCombatVerbosity(user, args)`:
  - `len(args) < 1`: sends `user.CombatVerbosityLabel()` + options (`full`, `medium`, `light`, `auto`).
  - Validates `choice` in `{"full", "medium", "light", "auto"}`; refuses otherwise naming all four.
  - Sets `user.CombatVerbosity = ""` for `"auto"`, else `choice` (storing `"full"` explicitly!).
- Update help templates (`_datafiles/world/default/templates/help/set.template` and DOGMud `combatverbosity` / `brief` help files, ≤ 80 chars, no em dashes).

### Refactor
- Update `internal/users/context.md` and `internal/usercommands/context.md`.
- Run `go test ./internal/users/... ./internal/usercommands/... -run "TestUserRecord|TestTurnOn|TestSet"`.

---

## Stage 3: ANSI-Safe `FirstSentence` & Unified `GetDetailsBrief` (`internal/rooms`)

### Red (Tests & Guards First)
- Create `internal/rooms/brief_test.go`:
  - `TestFirstSentence`:
    - Multi-sentence paragraph → stops at first `.`, `!`, or `?` (including closing `."`, `.)`, `.'`).
    - Multi-paragraph text → scans first non-empty paragraph only.
    - Abbreviations (`Mr. Vance`, `Dr. Kael`, `St. Jude`, `Capt. Rourke`, `etc.`) → does NOT split on abbreviation period.
    - Ellipsis (`The road fades... into mist.`) → does NOT split on `...`.
    - Inline `<ansi fg="red">Warning. Danger</ansi> ahead.` → skips punctuation inside `<ansi ...>` attributes, cuts after `Warning.`, and closes open `</ansi>`.
    - Tag-boundary lookahead: `<ansi fg="red">Hello.</ansi> Next sentence.` cuts cleanly after `Hello.</ansi>` (read-only lookahead skips `</ansi>` to see the space without double-decrementing `openAnsi`), while `<ansi fg="red">v1.</ansi>2 is here.` does NOT split on `v1.2`.
    - Fallback balancing: multi-paragraph `<ansi fg="blue">Line one without period\nLine two.</ansi>` falls back to paragraph 1 and closes `</ansi>` so ANSI tags remain balanced!
    - Single sentence with no terminal punctuation → returns full first paragraph.
    - Empty / whitespace-only → returns `""`.
  - `TestGetDetailsBrief_UnifiesNounsMutatorsAlertsAndMinimap`:
    - Verifies `GetDetailsBrief` highlights room nouns in the first sentence via `wrapDescriptionParts`, preserves `RoomAlerts`, `TrackingString`, `NameModifier`, and `tinymap` layout (both beside and above at narrow width).
    - Verifies `TextReplace` mutator replaces prose before `FirstSentence`, while `TextPrepend`/`TextAppend` prose modifiers are omitted in brief mode (still present in `GetDetails`).
  - **Shipped-Data Content Guard (`TestShippedRooms_FirstSentenceIsNonEmptyAndAnsiBalanced`):**
    - Walks every shipped room YAML in `_datafiles/world/dogmud/rooms/` with non-empty `Description`; asserts `FirstSentence(desc)` is non-empty and has balanced `<ansi ...>` / `</ansi>` tags.

### Break / Stress Verification
- Temporarily remove `closeOpenAnsi` on both the cut branch AND the fallback branch in `FirstSentence`, and verify both the inline-ANSI cut test and the multi-paragraph fallback test fail on unbalanced tags.
- Temporarily remove abbreviation skipping and verify `Mr. Vance` splits prematurely and fails `TestFirstSentence`.

### Green (Implementation Pseudocode)
Create `internal/rooms/brief.go`:
```go
var briefAbbreviations = map[string]bool{
    "mr": true, "mrs": true, "ms": true, "dr": true, "st": true,
    "capt": true, "sgt": true, "lt": true, "prof": true, "etc": true,
}

// FirstSentence extracts the first sentence from the first non-empty
// paragraph of text, skipping inline <ansi ...>/</ansi> tags when scanning
// for boundaries and closing any unclosed <ansi> tags on both cut and fallback.
func FirstSentence(text string) string {
    para := firstNonEmptyParagraph(text)
    if para == `` {
        return ``
    }
    openAnsi := 0
    for i := 0; i < len(para); {
        if tagEnd, delta, ok := scanAnsiTag(para, i); ok {
            openAnsi = max(openAnsi+delta, 0)
            i = tagEnd
            continue
        }
        ch := para[i]
        if ch == '.' || ch == '!' || ch == '?' {
            // Skip ellipses ("..." / "..")
            if ch == '.' && i+1 < len(para) && para[i+1] == '.' {
                for i < len(para) && para[i] == '.' {
                    i++
                }
                continue
            }
            // Skip known abbreviations ("Mr.", "St.", etc.)
            if ch == '.' && isPrecededByAbbreviation(para, i) {
                i++
                continue
            }
            // Advance past punctuation and optional closing quotes/brackets.
            cut := i + 1
            for cut < len(para) && (para[cut] == '"' || para[cut] == '\'' || para[cut] == ')' || para[cut] == ']') {
                cut++
            }
            // Read-only lookahead: skip any immediately following </ansi> tags
            // to check if sentence ends at EOS or whitespace (without mutating openAnsi).
            if endIdx, closedTags, ok := lookaheadSentenceEnd(para, cut); ok {
                remaining := max(openAnsi-closedTags, 0)
                return strings.TrimSpace(para[:endIdx]) + strings.Repeat(`</ansi>`, remaining)
            }
            i = cut
            continue
        }
        i++
    }
    // Fallback: whole first paragraph, still closing any <ansi> tags left open across paragraphs.
    return strings.TrimSpace(para) + strings.Repeat(`</ansi>`, openAnsi)
}
```
In `internal/rooms/roomdetails.go`:
- Refactor `GetDetails(r, user, tinymap...)` to call `getDetails(r, user, false, tinymap...)`.
- Add `GetDetailsBrief(r, user, tinymap...)` calling `getDetails(r, user, true, tinymap...)`.
- Inside `getDetails`: when `brief` is true, apply any `TextReplace` mutator first, call `FirstSentence(...)`, and build a single-element `descParts` slice (omitting `TextPrepend`/`TextAppend` prose modifiers) before running the exact same `wrapDescriptionParts` + `tinymap` code path.

### Refactor
- Update `internal/rooms/context.md` with `FirstSentence` and `GetDetailsBrief`.
- Run `go test ./internal/rooms/...`.

---

## Stage 4: Revisit-Arrival Brief `lookRoom` Integration (`internal/usercommands`)

### Red (Tests & Guards First)
- Create `internal/usercommands/look_brief_test.go`:
  - `TestGo_FirstVisitShowsFullAndRevisitShowsBrief`:
    - Player with `BriefMode = "on"` (and separately `BriefMode = ""` on a 38-col small-screen connection) walks into an unvisited multi-sentence room → output contains sentence 2 (full prose).
    - Player walks out and back into that same room → output contains sentence 1, room title, fixtures, roster, exits, and does NOT contain sentence 2 (brief).
    - Player explicitly runs `Look("", user, room, 0)` → output contains sentence 2 (full prose).
  - `TestGo_DarkFirstVisitThenLitVisitShowsFull`:
    - Player walks into a pitch-dark room (`MarkRoomMappedIfSeen` returns `false`, room not mapped); lights a lantern, walks out and back in → `newlyMapped == true` → full prose shown.
  - `TestGo_DarkRevisitStillShowsDarkRefusal` (BAR `A-001`):
    - Player who previously visited a room with light walks back into it in pitch darkness with `BriefMode = "on"` → `lookRoom` runs sight resolution first and shows the dark refusal line (never leaks brief prose!).
  - `TestGo_BriefOffOnPhoneShowsFull`:
    - Player on a 38-col phone with `BriefMode = "off"` revisits a room → full prose shown.

### Break / Stress Verification
- Temporarily pass `brief = user.IsBriefMode()` (ignoring `newlyMapped`) in `go.go` and verify `TestGo_FirstVisitShowsFullAndRevisitShowsBrief` fails on first visit.
- Temporarily skip `actions.ResolveLook` in `lookRoom` and verify `TestGo_DarkRevisitStillShowsDarkRefusal` fails.
- Temporarily pass `brief = true` in `Look` and verify explicit `look` test fails.

### Green (Implementation Pseudocode)
In `internal/usercommands/look.go`:
- Extract `func lookRoom(user *users.UserRecord, room *rooms.Room, flags events.EventFlag, brief bool) (bool, error)` **starting at `actions.ResolveLook(&actions.UserActor{User: user, Room: room}, "")`** (BAR `A-001`), so darkness, blindness, and shapes sight refusals run identically for both `Look` and `go.go`!
  - In the normal-sight branch, when `brief` is true, call `rooms.GetDetailsBrief(room, user, ...)` instead of `rooms.GetDetails(room, user, ...)`.
  - Keep fixtures, discovered hidden nouns, signs, roster, containers/gold/floor items, and exits identical.
- `Look("", user, room, flags)` calls `lookRoom(user, room, flags, false)` when `lookAt == ""`.

In `internal/usercommands/go.go`:
- Replace the duplicate `if isSneaking { Look(...) } else { Look(...) }` at lines 647–651 with:
  ```go
  lookRoom(user, destRoom, events.CmdSecretly, !newlyMapped && user.IsBriefMode())
  ```

### Refactor
- Update `internal/usercommands/context.md`.
- Run `go test ./internal/usercommands/... -run "TestGo|TestLook|TestTouch"`.

---

## Stage 5: One-Time Small-Screen Notice (`internal/events`, `internal/users`, `internal/hooks`, `modules/gmcp`, `internal/inputhandlers`)

### Red (Tests & Guards First)
- Add `TestScreenSizeChanged_Type` in `internal/events/screen_size_test.go`.
- Add `TestMaybeSendSmallScreenNotice` in `internal/users/small_screen_settings_test.go`:
  - Phone connection with both `IsBriefAuto()` and `IsCombatVerbosityAuto()` → sends one under-80-col notice mentioning both brief rooms and light combat text; second call sends nothing.
  - Phone connection with `BriefMode == "off"` and `IsCombatVerbosityAuto()` → mentions only light combat text.
  - Phone connection with `IsBriefAuto()` and `CombatVerbosity == "full"` → mentions only brief rooms.
  - Phone connection with both explicitly overridden → sends nothing and does NOT claim `SmallScreenNoticed`.
  - Desktop connection (`ScreenWidth: 80`) → sends nothing and does NOT claim `SmallScreenNoticed`, so if the same connection later resizes below 60 cols it still gets the notice once.
- Add tests in `modules/gmcp/gmcp.ClientDisplay_test.go`:
  - Logged-in user receiving `Client.Display {"cols": 38}` or `{"deck": {"rows": 2, "cols": 6, "touch": true}}` receives the small-screen notice once.
  - Pre-login connection (`UserId == 0`) receiving `Client.Display {"cols": 38}` does NOT claim `SmallScreenNoticed`, so `HandleJoin` (`PlayerSpawn`) still delivers the notice once after login.
- Add tests in `internal/inputhandlers/` verifying NAWS (`term_iac.go`) and ANSI cursor report (`term_ansi.go`) queue `events.ScreenSizeChanged{ConnectionId: id}` on width update without reading `users` or `SmallScreenMaxWidth` on the connection goroutine (BAR `A-002`, `A-005`).
- Add tests in `internal/hooks/` verifying `HandleJoin` (`PlayerSpawn`) and `ScreenSizeChangedHandler` (`events.ScreenSizeChanged`) deliver the notice once on `MainWorker`.

### Break / Stress Verification
- Temporarily call `ClaimSmallScreenNotice` on a pre-login `Client.Display` and verify the post-login `HandleJoin` notice test fails.
- Temporarily remove the `ClaimSmallScreenNotice` guard and verify a second `Client.Display` emits a duplicate notice and fails the test.
- Temporarily stop queueing `events.ScreenSizeChanged` in `term_iac.go` and verify the NAWS test fails.

### Green (Implementation Pseudocode)
In `internal/events/screen_size.go`:
```go
// ScreenSizeChanged notifies MainWorker that a telnet connection's screen
// dimensions were updated (NAWS or ANSI cursor report), so MainWorker can
// deliver a one-time small-screen defaults notice if a user is logged in.
type ScreenSizeChanged struct {
    ConnectionId uint64
}

func (s ScreenSizeChanged) Type() string { return `ScreenSizeChanged` }
```
In `internal/users/small_screen.go`:
```go
// MaybeSendSmallScreenNotice sends a one-time, under-80-col notice on u's
// connection when u is on a small screen and at least one of brief mode or
// combat verbosity is active via auto. Must be called on MainWorker for a
// logged-in user.
func (u *UserRecord) MaybeSendSmallScreenNotice() bool {
    if u == nil || u.UserId == 0 || !u.IsSmallScreen() {
        return false
    }
    briefAuto := u.IsBriefAuto()
    combatAuto := u.IsCombatVerbosityAuto()
    if !briefAuto && !combatAuto {
        return false
    }
    if !connections.ClaimSmallScreenNotice(u.ConnectionId()) {
        return false
    }
    // Send concise <= 80-col CategorySystem lines naming only the active auto
    // default(s) and how to get full text back (`look`, `set brief`, `set combatverbosity`).
    ...
    return true
}
```
Wiring:
1. `internal/hooks/PlayerSpawn_HandleJoin.go`: call `user.MaybeSendSmallScreenNotice()` after join setup.
2. `modules/gmcp/gmcp.ClientDisplay.go`: after storing `deck` / `cols`, if `u := users.GetByConnectionId(evt.ConnectionId); u != nil`, call `u.MaybeSendSmallScreenNotice()`.
3. `internal/inputhandlers/term_iac.go` & `term_ansi.go`: when `ScreenWidth` actually changes, queue `events.AddToQueue(events.ScreenSizeChanged{ConnectionId: id})` (no width threshold or user lookup on the connection goroutine!).
4. `internal/hooks/hooks.go` + `ScreenSizeChanged_Notice.go`: register `events.RegisterListener(events.ScreenSizeChanged{}, ScreenSizeChangedNotice)` on `MainWorker`, calling `users.GetByConnectionId(evt.ConnectionId).MaybeSendSmallScreenNotice()`.

### Refactor
- Update `internal/events/context.md`, `internal/inputhandlers/context.md`, `internal/hooks/context.md`, and `modules/gmcp/context.md`.
- Run `go test ./internal/connections/... ./internal/events/... ./internal/users/... ./internal/rooms/... ./internal/inputhandlers/... ./internal/usercommands/... ./internal/hooks/... ./modules/gmcp/... ./internal/guards/...`.

---

## End-of-Plan Verification

1. **Automated checks:**
   - `gofmt -l internal/ modules/` prints nothing.
   - `go build ./...` and `go test ./internal/connections/... ./internal/events/... ./internal/users/... ./internal/rooms/... ./internal/inputhandlers/... ./internal/usercommands/... ./internal/hooks/... ./modules/gmcp/... ./internal/guards/...` all pass.
   - `python tools/context_md_audit.py` passes on every touched `context.md`.
   - Confirm `Logging.LogToFile: false` in `_datafiles/config.yaml`.
   - Update `docs/PATCH_NOTES.md` (player-facing, LF endings, no raw balance numbers, no em dashes).
2. **CAR review:** Run `skeptics_start_review` (`mode: "car"`, `diff: "working"`, `max_reviewers: 3`) and resolve all actionable findings.
3. **Live smoke test (`http://192.168.0.8:8090`, clear `rooms.instances` & `mobs.instances` only):**
   - Phone viewport (`38 cols` / touch deck): verify one-time small-screen notice on login; walk into an unvisited room (full prose), step out and back in (first sentence + fixtures/mobs/exits), tap `Interact > Look` (full prose); verify `set` shows `brief: on (auto)` and `combatverbosity: light (auto)`; run `set brief off` and `set combatverbosity full` and verify they override the phone default; run `auto` to restore.
   - Desktop viewport (`80 cols`): verify full rooms and `full` combat verbosity by default with no small-screen notice.
