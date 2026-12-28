# Touch Arc 5b: Small-Screen Text Cuts & Compact Pip Prompt — Implementation Plan (`#782`)

**Spec:** `docs/superpowers/specs/2026-12-26-touch-5b-small-screen-text-cuts-design.md` (owner-approved 2026-12-26)
**Issue:** `#782` (under Epic `#783`, Touchscreen Arc Stage 5)
**Branch:** `feature/touch-5b-small-screen-cuts` (from `master`)

---

## Stage 1: Single-Glyph Colored Pip Prompt (`internal/util`, `internal/users`)

### Goal
Replace the narrow-screen word-form fallback (`< 80` cols when 10-block bars overflow) with single-glyph colored pips (`●` / `◕` / `◐` / `◔` + `:` reserve marker), sharing one `vitalPoolPct` helper across bars, words, and pips, while keeping `ScreenReader` on words and desktop (≥80 cols) / Go-Ahead / AI on 10-block bars.

### Red (Tests & Guards First)
1. Add `internal/users/prompt_pips_test.go` testing:
   - `vitalPoolPct`: float64 precision at boundaries (e.g. `601/1000` → green `71`, `600/1000` → gold `221`, `301/1000` → gold `221`, `300/1000` → red `203`, reserved pool shifts `effectiveMax`).
   - `renderVitalPip`: 4 shape buckets (`●` ≥75%, `◕` 50–74%, `◐` 25–49%, `◔` <25%), 3 color bands (`71`/`221`/`203`), dim `:` appended iff `reserved > 0`, and `util.ConvertToAscii` produces 4 distinct 1-column glyphs (`o`, `O`, `/`, `.`) none colliding with `:`.
   - `CommandPromptBody`:
     - At 38 and 30 cols (non-SR, human, non-GoAhead): default prompt uses pips and fits on **1 line** (`!strings.Contains(got, "\n")`).
     - Solo fight prompt at 38 cols: fits on **1 line** (`[☀ HP:● SP:● CP:●] » Steppe Wolf[●]:` ≤ 38 cols).
     - Tanked fight prompt at 38 cols: `{tankbar}` renders ` <pip>` without `Thp:`, total ≤ 2 lines (down from 3).
     - `ScreenReader: true` at 38 and 80 cols: still uses words (`unhurt`, `fresh`, `strong`), never pips.
     - Desktop (80 cols), AI port, Telnet Go-Ahead, and narrow screens wide enough for 10-block bars: still use 10-block bars unchanged.
2. Update `internal/users/prompt_narrow_words_test.go` and `internal/users/prompt_wrap_test.go` where they previously asserted narrow non-SR screens used `vitalWord`, pinning pips for non-SR narrow overflow and words for `ScreenReader: true`.
3. Run `go test ./internal/util/... ./internal/users/...` → confirm new tests fail (Red).

### Break / Stress Verification
- Temporarily omit `'◐'` from `unicodeToAscii` and run `go test ./internal/util -run TestAscii` + `TestRenderVitalPip_AsciiDistinct` → confirm tests fail loudly.
- Temporarily drop the `!u.ScreenReader` guard in `CommandPromptBody` → confirm screen-reader word test fails.
- Temporarily drop the `reserved > 0` `:` suffix → confirm reservation visibility test fails.

### Green (Implementation)
1. `internal/util/util.go`: add `'◕': "O"`, `'◐': "/"`, `'◔': "."` to `unicodeToAscii` (keeping existing `'●': "o"` intact).
2. `internal/users/userrecord.prompt.go`:
```go
type promptVitalStyle uint8

const (
	promptVitalBars promptVitalStyle = iota
	promptVitalWords
	promptVitalPips
)

// vitalPoolState clamps current/maxValue/reserved, computes effectiveMax and
// float64 effective percentage, and picks the 256-color band matching the web
// Vitals panel (71 green >60%, 221 gold >30%, 203 red <=30%). Shared by
// renderVitalBar, vitalWord, and renderVitalPip (#782).
func vitalPoolState(current, maxValue, reserved int) (effectiveMax, clamped int, pct float64, color string) {
	if maxValue <= 0 {
		maxValue = 1
	}
	if reserved < 0 {
		reserved = 0
	}
	effectiveMax = max(maxValue-reserved, 1)
	clamped = min(max(current, 0), effectiveMax)
	pct = float64(clamped) / float64(effectiveMax) * 100.0
	switch {
	case pct > 60:
		color = "71"
	case pct > 30:
		color = "221"
	default:
		color = "203"
	}
	return effectiveMax, clamped, pct, color
}

// vitalTier maps an effective pool percentage to the 4-tier bucket index
// (0: >=75%, 1: 50-74%, 2: 25-49%, 3: <25%) shared by vitalWord and renderVitalPip.
func vitalTier(pct float64) int {
	switch {
	case pct >= 75:
		return 0
	case pct >= 50:
		return 1
	case pct >= 25:
		return 2
	default:
		return 3
	}
}

var vitalPipGlyphs = [4]string{`●`, `◕`, `◐`, `◔`}

// renderVitalPip renders a single-column colored shape pip (●/◕/◐/◔) for narrow
// non-screen-reader prompts, plus a dim ':' when reserved > 0 (#782).
func renderVitalPip(current, maxValue, reserved int) string {
	_, _, pct, color := vitalPoolState(current, maxValue, reserved)
	out := fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, color, vitalPipGlyphs[vitalTier(pct)])
	if reserved > 0 {
		out += `<ansi fg="black-bold">:</ansi>`
	}
	return out
}
```
- Refactor `vitalWord` and `renderVitalBar` to reuse `vitalPoolState` (and `vitalTier` in `vitalWord`), eliminating duplicated clamping and threshold logic.
- Change `processPromptString(promptStr string, style promptVitalStyle)`:
  - `{hpbar}`, `{stbar}`, `{cvbar}` switch on `style`.
  - `{tankbar}`: in `promptVitalPips`, writes `` ` ` + renderVitalPip(...) `` (omitting `Thp:`); in `promptVitalWords` / `promptVitalBars`, preserves ` Thp:` + word/bar.
  - `{targethealth}`: in `promptVitalPips`, writes `renderVitalPip(tHealth, tMax, 0)`; otherwise preserves `targetHealthDesc`.
- In `CommandPromptBody`:
  - `style := promptVitalBars`; if `u.ScreenReader` → `style = promptVitalWords`.
  - If `wraps && !u.ScreenReader && width < MaxAutoWrapWidth && util.WidestLine(promptOut) > width`, re-render with `promptVitalPips`.

### Refactor
- Verify all exported and unexported new functions have Go doc comments (`godoclint`).
- Run `go test ./internal/util/... ./internal/users/...`.

---

## Stage 2: Brief Mode on First Visit + Per-Move Chrome Trimming (`internal/rooms`, `internal/usercommands`, `internal/users`, help templates)

### Goal
When `user.IsBriefMode()` is true, walking into ANY room (first visit or revisit) shows brief prose, omits `[Zone Name]` from the room title line, and omits `>>> You head towards the <dir> exit.` while keeping `You sneak`, party-follow, room broadcasts, `MarkRoomMappedIfSeen`, and full `look` intact.

### Red (Tests & Guards First)
1. `internal/rooms/brief_test.go`: add `TestGetDetailsBrief_OmitsZoneWhileGetDetailsKeepsZone` asserting `GetDetailsBrief(...).Zone == ""` and `GetDetails(...).Zone == room.Zone`.
2. `internal/usercommands/look_brief_test.go`:
   - Update/add first-visit walk test: walking into an unmapped room with `IsBriefMode() == true` renders brief prose, omits `[Zone]`, omits `You head ...`, AND still marks the room mapped (`IsRoomMapped` == true).
   - Add test confirming `You sneak ...` and `You follow the party leader.` still print when `IsBriefMode() == true`, and room observers still receive `<name> leaves <dir>.`.
   - Confirm explicit `look` still renders full prose + `[Zone]`, and `set brief off` restores full first-visit + revisit prose + `You head ...` + `[Zone]`.
3. Run `go test ./internal/rooms/... ./internal/usercommands/... -run "Brief|Look|Go"` → confirm new assertions fail (Red).

### Break / Stress Verification
- Temporarily clear `Zone` unconditionally in `getDetails` (ignoring `brief`) → confirm `TestGetDetailsBrief_OmitsZoneWhileGetDetailsKeepsZone` fails on full `GetDetails`.
- Temporarily suppress `You sneak ...` under `IsBriefMode()` → confirm sneak test fails.

### Green (Implementation)
1. `internal/rooms/roomdetails.go`: in `getDetails`, set `Zone: r.Zone` only when `!brief` (empty `""` when `brief == true`).
2. `internal/usercommands/go.go`:
   - Line 381: wrap only the non-sneak self-echo (`You head ...`) in `if !user.IsBriefMode() { ... }`; leave `room.SendTextVisualWithAudioToSnapshot(...)`, `LearnSecretExitWatching`, `isSneaking`, and `CmdPartyStep` untouched.
   - Line 648: change `lookWithBrief("", user, destRoom, events.CmdSecretly, !newlyMapped && user.IsBriefMode())` to `lookWithBrief("", user, destRoom, events.CmdSecretly, user.IsBriefMode())`.
3. Update prose:
   - `internal/usercommands/set.go`: `cmdSetBrief` option hint (`first sentence when walking` instead of `on revisit`).
   - `internal/users/small_screen.go`: notice line (`brief room descriptions are active when walking`).
   - `_datafiles/world/default/templates/help/brief.template` and `set.template`.

### Refactor
- Run `go test ./internal/rooms/... ./internal/usercommands/... ./internal/users/... ./internal/guards/...`.

---

## Stage 3: Compact Small-Screen Web Login (`internal/users`, `internal/hooks`)

### Goal
Add `UserRecord.IsCompactSmallScreenWeb()` and filter `Server.OnLoginCommands` inside `HandleJoin` so compact small-screen web logins skip `online`, skip `inbox check` when unread == 0, and collapse orphaned `print` blank lines — leaving `inbox.go`, `_datafiles/config.yaml`, desktop, telnet, Mudlet, AI, and screen-reader logins unchanged.

### Red (Tests & Guards First)
1. `internal/users/small_screen_settings_test.go`: add `TestIsCompactSmallScreenWeb` verifying:
   - Small-screen websocket, `ScreenReader: false` → `true`.
   - Small-screen websocket, `ScreenReader: true` → `false`.
   - Small-screen telnet (non-websocket) → `false`.
   - Desktop (80-col) websocket → `false`.
   - `nil` user → `false`.
2. `internal/hooks/PlayerSpawn_compact_login_test.go`:
   - Table-driven `TestFilterLoginCommands`:
     - `compactWeb: false` → returns exact slice unchanged.
     - `compactWeb: true, unreadMail: 0` on shipped `OnLoginCommands` (loaded from `_datafiles/config.yaml` as a config-backed drift guard) → drops `online`, drops `inbox check`, drops orphaned `print` spacers after skipped commands (no dangling `print` before `mudletmap`), keeps `emote ...`, `motd`, `mudletmap`, `checkclient`.
     - `compactWeb: true, unreadMail: 2` → drops `online`, **keeps** `inbox check`, collapses double `print`.
     - Explicit edge cases: leading `print`, trailing `print`, consecutive `print`, and irregular whitespace/casing (`"  ONLINE "`, `"Inbox   Check"`).
   - Hook integration test `TestHandleJoin_CompactSmallScreenWebFiltersLoginCommands`: calls `HandleJoin(events.PlayerSpawn{...})` for a compact small-screen web user (0 unread vs >0 unread) and a desktop/telnet/SR user, verifying the actual queued `events.Input` commands match `filterLoginCommands`.
3. Run `go test ./internal/users/... ./internal/hooks/... -run "Compact|FilterLogin|HandleJoin"` → confirm Red.

### Break / Stress Verification
- Temporarily drop the `!u.ScreenReader` check in `IsCompactSmallScreenWeb` → confirm `TestIsCompactSmallScreenWeb` fails.
- Temporarily bypass `filterLoginCommands` in `HandleJoin` → confirm `TestHandleJoin_CompactSmallScreenWebFiltersLoginCommands` fails.
- Temporarily drop orphaned-`print` collapsing in `filterLoginCommands` → confirm `TestFilterLoginCommands` catches dangling/adjacent `print` commands.

### Green (Implementation)
1. `internal/users/userrecord.go`:
```go
// IsCompactSmallScreenWeb reports whether u is on a small-screen websocket
// connection with screen-reader mode off, eligible for compact web-only text
// trims such as omitting GMCP-duplicated login output and scrollback tips (#782).
func (u *UserRecord) IsCompactSmallScreenWeb() bool {
	if u == nil || u.ScreenReader {
		return false
	}
	return u.IsSmallScreen() && connections.IsWebsocket(u.ConnectionId())
}
```
2. `internal/hooks/PlayerSpawn_HandleJoin.go`:
```go
// normalizeLoginCmd collapses case and internal whitespace for login command
// matching (e.g. "  Inbox  Check " -> "inbox check").
func normalizeLoginCmd(raw string) string {
	return strings.Join(strings.Fields(strings.ToLower(raw)), ` `)
}

// filterLoginCommands trims redundant login commands (online, zero-unread
// inbox check, and orphaned print spacers) for compact small-screen web
// sessions while leaving desktop, telnet, and screen-reader logins intact (#782).
func filterLoginCommands(cmds []string, compactWeb bool, unreadMail int) []string {
	if !compactWeb {
		return cmds
	}
	out := make([]string, 0, len(cmds))
	justSkipped := false
	for _, raw := range cmds {
		norm := normalizeLoginCmd(raw)
		if norm == `online` || (norm == `inbox check` && unreadMail == 0) {
			// Also drop the immediately preceding spacer if one was queued just
			// before this skipped section, and ignore any spacer right after it.
			if len(out) > 0 && normalizeLoginCmd(out[len(out)-1]) == `print` {
				out = out[:len(out)-1]
			}
			justSkipped = true
			continue
		}
		if norm == `print` {
			if justSkipped || len(out) == 0 || normalizeLoginCmd(out[len(out)-1]) == `print` {
				continue
			}
			out = append(out, raw)
			continue
		}
		justSkipped = false
		out = append(out, raw)
	}
	for len(out) > 0 && normalizeLoginCmd(out[len(out)-1]) == `print` {
		out = out[:len(out)-1]
	}
	return out
}
```
- Call `filterLoginCommands(loginCmds, user.IsCompactSmallScreenWeb(), user.Inbox.CountUnread())` inside `HandleJoin`.

### Refactor
- Run `go test ./internal/users/... ./internal/hooks/...`.

---

## Stage 4: Device-Aware `set tips`, Docs & End-to-End Verification (`internal/users`, `internal/usercommands`, `internal/hooks`, templates, docs)

### Goal
Make `set tips` device-aware (`on|off|auto` + deterministic bare toggle), route `auto` tips on compact small-screen web clients to Comms/Broadcasts only (skipping duplicate scrollback), update help templates, `PATCH_NOTES.md`, and `context.md`, and verify with full tests + live 38×20 re-capture + manual smoke.

### Red (Tests & Guards First)
1. `internal/users/small_screen_settings_test.go`: add `TestTipsAutoAndOverrides` testing `IsTipsAuto`, `TipsInScrollback`, `TipsInComms`, `TipsLabel` across:
   - `nil` (`auto`) on compact small-screen web → `Scrollback: false`, `Comms: true`, `Label: "comms only (auto)"`.
   - `nil` (`auto`) on desktop web, small-screen telnet, and small-screen SR web → `Scrollback: true`, `Comms: true`, `Label: "on (auto)"`.
   - Explicit `bool(true)` on small-screen web → `Scrollback: true`, `Comms: true`, `Label: "on"`.
   - Explicit `bool(false)` anywhere → `Scrollback: false`, `Comms: false`, `Label: "off"`.
2. `internal/hooks/broadcast_tips_test.go`: add `TestBroadcastTips_CompactSmallScreenWebAutoCommsOnly` verifying:
   - Compact small-screen web (`auto`) receives NO `CategoryTip` scrollback message AND DOES receive the `events.Communication` (`CommType: "broadcast"`, `Name: "Tip"`) event.
   - Explicit `set tips on` on small-screen web receives both.
   - Explicit `set tips off` receives neither.
   - Desktop / telnet / screen-reader (`auto`) receives both.
3. `internal/usercommands/set_brief_test.go` (or `set_tips_test.go`): test `set tips on`, `set tips off`, `set tips auto`, invalid arg refusal, and bare `set tips` toggle (from `comms only (auto)` → explicit `on`; from `on (auto)` → explicit `off`), plus `set` display showing `TipsLabel()`.
4. Run `go test ./internal/users/... ./internal/hooks/... ./internal/usercommands/... -run "Tips"` → confirm Red.

### Break / Stress Verification
- Temporarily gate `events.Communication` on `TipsInScrollback()` instead of `TipsInComms()` → confirm `TestBroadcastTips_CompactSmallScreenWebAutoCommsOnly` fails.
- Temporarily ignore `auto` in `cmdSetTips` → confirm `set tips auto` test fails.

### Green (Implementation)
1. `internal/users/userrecord.go`: add one shared internal helper `tipsSetting() (explicit bool, val bool)` decoding `GetConfigOption("tips")`, used by `IsTipsAuto()`, `TipsInScrollback()`, `TipsInComms()`, and `TipsLabel()`.
2. `internal/hooks/NewRound_BroadcastTips.go`:
```go
	for _, u := range users.GetAllActiveUsers() {
		if u.TipsInScrollback() {
			u.SendText(messaging.CategoryTip, fullText)
		}
		if u.TipsInComms() {
			events.AddToQueue(events.Communication{
				TargetUserId: u.UserId,
				CommType:     "broadcast",
				Name:         "Tip",
				Message:      tip,
			})
		}
	}
```
3. `internal/usercommands/set.go`:
   - Route `case "tips", "hints":` to `cmdSetTips(user, args)` (accepts `on`, `off`, `auto`, or bare toggle `!user.TipsInScrollback()`, using `user.SetConfigOption("tips", nil)` for `auto`).
   - In `set` status display, replace `boolSetting("tips")` with `tipsColor := "green"; if !user.TipsInComms() { tipsColor = "red" }; row("tips", fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, tipsColor, user.TipsLabel()))`.
4. Update `_datafiles/world/default/templates/help/set.template`, `docs/PATCH_NOTES.md` (LF endings, no raw numbers, no em dashes), and touched `context.md` files (`internal/util`, `internal/users`, `internal/rooms`, `internal/usercommands`, `internal/hooks`).

### Refactor & End-of-Plan Verification
1. `gofmt -l internal/ modules/` prints nothing; `Logging.LogToFile: false` in `_datafiles/config.yaml`.
2. `python tools/context_md_audit.py` passes with 0 phantom symbols.
3. `go build ./...` and full tests pass for all touched packages + `internal/guards/...`.
4. Run CAR review (`skeptics_start_review`, `mode: "car"`) on the completed branch diff and resolve any actionable findings.
5. Boot `C:/tmp/dogmud-boot-check/boot-check.exe` (clear only `{rooms,mobs}.instances`), confirm `Server Ready` with zero panics, and re-run the 38×20 live phone capture script to confirm:
   - Standard first-visit rooms no longer trigger `Page 1 of 2` and show brief prose + mobs + exits immediately without `You head ...` or `[Zone Name]`.
   - Prompts render with colored pips (`[☀ HP:● SP:● CP:●]:`) on 1 line.
   - Login drops `online` and zero-unread `inbox check`.
6. Keep local smoke server running on port 8090 for the owner's quick phone/desktop smoke check before PR & merge.
