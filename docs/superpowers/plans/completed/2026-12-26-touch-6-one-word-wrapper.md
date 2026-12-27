# Touch Arc 6: One Word Wrapper — Implementation Plan (`#1012`)

**Spec:** `docs/superpowers/specs/2026-12-26-touch-6-one-word-wrapper-design.md` (owner-approved 2026-12-26)
**Issue:** `#1012` (under Epic `#783`, Touchscreen Arc Stage 6 — final slice of the arc)
**Branch:** `feature/touch-6-one-word-wrapper` (from `master`)

---

## Stage 1: Pre-Migration Snapshot Baseline & `messaging.WrapAnsiPrefix`

### Goal
Capture a reproducible before-migration rendering snapshot across all affected screens (80 and 38 cols) while `util.SplitString` / `SplitStringNL` still exist, then add `messaging.WrapAnsiPrefix` and port/add full word-boundary & ANSI-balance tests in `internal/messaging`.

### Red (Baseline + Tests First)
1. Temporarily run a scratch snapshot test (`internal/usercommands/wrap_snap_tmp_test.go`, deleted immediately after capturing) writing to `C:/tmp/dogmud-boot-check/wrap-snap-before.txt` at **80** and **38** cols for:
   - Shipped sample rooms (full, brief, minimap, highlighted nouns, contraction after noun).
   - `look` (item, room noun, player/corpse), `conditions`, `quests`, `mail/message`, `biome`, `identify`, `species`, `mutation_reveal`, `set` / `set fprompt`, `mutations`, `whisper`/`reply`, `admin.server`, and narrow tables (`w30`/`w40`).
   - Delete the temporary `wrap_snap_tmp_test.go` file right after saving the baseline so it never lingers in the tree.
2. Port all non-redundant edge-case tests from `internal/util/ansi_wrap_test.go` and `internal/util/closing_punct_wrap_test.go` into `internal/messaging/wrap_test.go`, and add new tests for:
   - `WrapAnsiPrefix(text, maxWidth, nlPrefix)`: empty string → `""`, `maxWidth <= 0` → preserves text while still prefixing explicit `\n` lines (matching `templates.wrapText`), empty `nlPrefix` → identical to `WrapAnsi`, non-empty `nlPrefix` → prepended after every `\n` (both soft folds and explicit newlines), nested `<ansi>` tags closed before `\n` and reopened after `nlPrefix`.
   - Word-boundary & ANSI regressions:
     - `hold.</ansi>"` (closing quote after `</ansi>` never strands on its own line).
     - `<ansi fg="noun">lake</ansi>'s` (contraction after `</ansi>` stays glued to its word).
     - `dust, candlemaker's (shop) stands.` at width 20 (fixes `#1012` comment 2 case 1: never folds `candlemaker's (` / `shop)`).
     - `café` at tight widths (fixes `#1012` comment 2 case 2: never splits `caf` / `é`).
     - Nested `<ansi>` across explicit `\n` on a fitting line (`hardBreak` closes and reopens cleanly).
     - Over-long single word wider than `maxWidth` (lands on its own line cleanly without dropping text).
3. Run `go test ./internal/messaging -run "TestWrapAnsiPrefix|TestWrapAnsi_WordBoundaries"` → confirm Red (`WrapAnsiPrefix` undefined).

### Break / Stress Verification
- Temporarily omit the `nlPrefix != ""` replacement in `WrapAnsiPrefix` → confirm prefix tests fail.
- Temporarily short-circuit `maxWidth <= 0` before applying `nlPrefix` → confirm explicit-newline prefix test fails.

### Green (Implementation)
1. In `internal/messaging/wrap.go`:
```go
// WrapAnsiPrefix wraps text at maxWidth display columns via WrapAnsi and
// inserts nlPrefix at the start of every continuation line after a newline.
// maxWidth is the content-column budget passed to WrapAnsi (callers wanting
// continuation lines inside a total screen width pass width - len(nlPrefix),
// matching templates.wrapText). When nlPrefix is empty, it returns WrapAnsi
// unchanged (#1012).
func WrapAnsiPrefix(text string, maxWidth int, nlPrefix string) string {
	wrapped := WrapAnsi(text, maxWidth)
	if nlPrefix == "" {
		return wrapped
	}
	return strings.ReplaceAll(wrapped, "\n", "\n"+nlPrefix)
}
```
2. Co-locate guard registration for the new helper: add `"WrapAnsiPrefix"` to `oneWrapperShared` (`one_word_wrapper_guard_test.go`), `wrapOnceFuncs` (`wrap_once_guard_test.go`), and `wrapWidthFuncs` (`wrap_width_guard_test.go`, width arg index `1`) so Stages 2–3 stay continuously guard-green.

### Refactor
- Run `go test ./internal/messaging/...`.

---

## Stage 2: Migrate Templates & All Go Callers onto `messaging.WrapAnsi` / `WrapAnsiPrefix`

### Goal
Switch every non-test Go caller and all 23 `{{ splitstring ... }}` template calls onto `messaging.WrapAnsi` / `messaging.WrapAnsiPrefix` / `{{ wraptext ... }}` and remove the `"splitstring"` template func alias.

### Red (Tests & Guards First)
1. Add/update a test in `internal/templates/` verifying:
   - `wraptext` works with 2 args (`{{ wraptext .Text 40 }}`) and 3 args (`{{ wraptext .Text 40 "  " }}`).
   - `"splitstring"` is no longer registered in the template function map.
   - Every shipped `.template` file under `_datafiles/world/default/templates/` and `_datafiles/world/dogmud/templates/` parses cleanly with zero unknown-function errors.
2. Run `go test ./internal/templates -run TestSplitstringRemoved` → confirm Red (still registered).

### Break / Stress Verification
- Temporarily leave one template calling `splitstring` after deleting the func map entry → confirm the all-templates parse test fails immediately.

### Green (Implementation)
1. `internal/templates/templatesfunctions.go`:
   - Change `wrapText`:
```go
func wrapText(s string, width int, prefix ...string) string {
	pad := ""
	if len(prefix) > 0 {
		pad = prefix[0]
	}
	return messaging.WrapAnsiPrefix(s, width, pad)
}
```
   - Remove `"splitstring": util.SplitStringNL,` from the template func map.
2. `_datafiles/world/{default,dogmud}/templates/**`:
   - Replace all 23 occurrences of `{{ splitstring ` with `{{ wraptext `.
   - Confirm `git grep -n "splitstring" _datafiles/` returns 0 hits.
3. `internal/rooms/roomdetails.go`:
   - Update `wrapDescriptionParts`:
```go
// wrapDescriptionParts lights each part's nouns on its unwrapped text
// (r.HighlightText), wraps it via messaging.WrapAnsi (which closes and
// reopens nested <ansi> tags across folds and keeps contractions/accents
// intact, #1012), then applies each part's ColorPattern per line.
func wrapDescriptionParts(parts []descriptionPart, width int, r *Room) []string {
	var lines []string
	for _, p := range parts {
		wrapped := messaging.WrapAnsi(r.HighlightText(p.text), width)
		if wrapped == "" {
			continue
		}
		for line := range strings.SplitSeq(wrapped, "\n") {
			lines = append(lines, colorpatterns.ApplyColorPattern(line, p.colorPattern))
		}
	}
	return lines
}
```
4. Remaining Go callers:
   - `internal/mobcommands/whisper.go:53`: `messaging.WrapAnsi(line, toUser.WrapWidth())`.
   - `internal/usercommands/reply.go:38`: `messaging.WrapAnsi(replyMsg, targetUser.WrapWidth())`.
   - `internal/usercommands/whisper.go:57`: `messaging.WrapAnsi(whisperMsg, toUser.WrapWidth())`.
   - `internal/usercommands/look.go`:
     - `:357`: `messaging.WrapAnsi(desc, user.WrapWidth())`
     - `:404`: `messaging.WrapAnsi(itemDesc, user.WrapWidth())`
     - `:429`: `messaging.WrapAnsi(actions.QuestGearLookLine, user.WrapWidth())`
     - `:480`: `messaging.WrapAnsi(foundDesc, user.WrapWidth())`
     - `:664`: `messaging.WrapAnsi(floorItem.LongDescriptionFor(user.UserId), user.WrapWidth())`
   - `internal/usercommands/admin.server.go:92`: `messaging.WrapAnsiPrefix(fmt.Sprintf("%v", cfgData[k]), lineLength, strings.Repeat(" ", longestKey+2))`.
   - `internal/usercommands/mutations.go:35`: `indent + messaging.WrapAnsiPrefix(text, width-len(indent), indent)`.
   - `internal/usercommands/set.go`:
     - `:140`: `messaging.WrapAnsi(user.Character.Description, width)`
     - `:363`: `messaging.WrapAnsiPrefix("  <ansi fg=\"8\">[system default - toggle-driven]</ansi>", width, "  ")`
     - `:367`: `messaging.WrapAnsi("<ansi fg=\"yellow\">Toggle Settings</ansi> <ansi fg=\"8\">(set fprompt tog <name> to change):</ansi>", width)`
     - `:383`: `messaging.WrapAnsiPrefix(fmt.Sprintf("  <ansi fg=\"magenta\">%-14s</ansi> %s %s", t.name, state, t.desc), width, "    ")`
     - `:385`: `messaging.WrapAnsi("Type <ansi fg=\"command\">help set-prompt</ansi> for more info on customizing prompts.", width)`

### Refactor
- Update `internal/guards/messaging_surface_guard_test.go` allowlist keys for `usercommands/reply.go` and `usercommands/whisper.go` to `messaging.WrapAnsi(...)` so the surface guard stays green immediately.
- Remove any now-unused imports (`util` or `term` if no longer referenced in migrated files).
- Run `go test ./internal/templates/... ./internal/rooms/... ./internal/mobcommands/... ./internal/usercommands/...`.

---

## Stage 3: Delete Legacy Wrapper & Noun Repair Chain (`internal/util`, `internal/rooms`, legacy tests)

### Goal
Delete `util.SplitString`, `util.SplitStringNL`, their dead regex helpers, and `rooms.{WrapLitText,BalanceNounTags,HoldNounContractions,ReleaseNounContractions}`, letting the Go compiler enumerate any remaining reference (`dogmud-refactoring`).

### Red / Green (Delete First, Let Compiler Verify Zero Callers)
1. `internal/rooms/noun_find.go`: delete `WrapLitText`, `BalanceNounTags`, `HoldNounContractions`, `ReleaseNounContractions`, `contractionAfterNoun`, `heldNounClose`, `runAfterNoun`, and unused imports (`util`, `regexp` if unused).
2. `internal/util/util.go`: delete `SplitString`, `SplitStringNL`, `startsWithPunctuation`, `ansiCloseTag`, and check `wordRegex` / `punctuationRegex` for any other callers before deleting them.
3. Run `go test ./...` on affected packages to surface every remaining test reference:
   - `internal/rooms/noun_find_test.go`, `internal/rooms/roomdetails_noun_highlight_test.go`, `internal/rooms/roomdetails_noun_wrap_world_test.go`: remove tests of deleted `BalanceNounTags` / `HoldNounContractions` / `ReleaseNounContractions` / `WrapLitText`; update any remaining test calls to `messaging.WrapAnsi`; verify `roomdetails_noun_wrap_world_test.go` passes across all 1,300+ shipped rooms with lit-vs-unlit fold parity.
   - `internal/util/ansi_wrap_test.go`, `internal/util/closing_punct_wrap_test.go`, `internal/util/util_test.go`: remove tests exclusively exercising deleted `util.SplitString` / `SplitStringNL` (already ported to `internal/messaging/wrap_test.go` in Stage 1).
   - `internal/actions/emote_wrap_test.go` and `internal/actions/wrap_golden_test.go`: replace historical `util.SplitStringNL` reference calls with `messaging.WrapAnsi` / direct expected golden lines.
4. Run `go test ./internal/util/... ./internal/rooms/... ./internal/actions/... ./internal/messaging/...`.

---

## Stage 4: Tighten Guards & Update Docs (`internal/guards`, `docs/`, `context.md`)

### Goal
Remove the 3 retired `SplitString` wrappers from `one_word_wrapper_guard_test.go`, drop `SplitString`/`SplitStringNL` from `wrap_once` and `wrap_width` guards, verify zero remaining references repo-wide, and update `PATCH_NOTES.md` + `context.md`.

### Red / Break Verification
1. Update `internal/guards/one_word_wrapper_guard_test.go`:
   - Remove `"internal/util.SplitString"`, `"internal/util.SplitStringNL"`, and `"internal/rooms.WrapLitText"` from `oneWrapperAllowed`.
   - Update `"internal/rooms.wrapDescriptionParts"`'s comment to state it delegates to `messaging.WrapAnsi` and loops only to apply per-part `ColorPattern`.
2. Update `internal/guards/wrap_once_guard_test.go`:
   - Remove `"SplitString"` and `"SplitStringNL"` from `wrapOnceFuncs` (leaving `WrapAnsi` and `WrapAnsiPrefix`).
   - Update synthetic test cases from `util.SplitStringNL` to `messaging.WrapAnsi` / `messaging.WrapAnsiPrefix`.
3. Update `internal/guards/wrap_width_guard_test.go`:
   - Remove `"SplitString"` and `"SplitStringNL"` from `wrapWidthFuncs` (keeping `"WrapAnsiPrefix": 1` added in Stage 1).
   - Update synthetic test cases from `util.SplitStringNL` to `messaging.WrapAnsi` / `messaging.WrapAnsiPrefix`.
4. **Break check:** temporarily add a fixed-width `messaging.WrapAnsiPrefix(s, 80, "  ")` call → confirm `wrap_width_guard_test.go` catches it; restore clean state.
5. Update `docs/PATCH_NOTES.md` (LF endings, no raw numbers, no em dashes; concise player-facing note for consistent word wrapping on accented/apostrophe words and highlighted room text) and touched `context.md` files (`internal/messaging`, `internal/util`, `internal/rooms`, `internal/templates`, `internal/usercommands`, `internal/mobcommands`, `internal/guards`, `internal/mapper`, preserving LF endings).

### Green
- Run repo-wide grep confirming zero non-historical-doc hits for `SplitString`, `SplitStringNL`, `splitstring`, `WrapLitText`, `BalanceNounTags`, `HoldNounContractions`, `ReleaseNounContractions`.
- Run `go test ./internal/guards/...` and `python tools/context_md_audit.py`.

---

## Stage 5: Post-Migration Snapshot Diff, CAR Review & End-of-Plan Verification

1. Re-run the temporary snapshot test (`internal/usercommands/wrap_snap_tmp_test.go`, deleted immediately after!) writing to `C:/tmp/dogmud-boot-check/wrap-snap-after.txt` and produce a unified diff against `wrap-snap-before.txt`.
2. Inspect every diff hunk (rooms, `look`, `conditions`, `quests`, `mail`, `biome`, `identify`, `species`, `mutation_reveal`, `set`/`fprompt`, `mutations`, `whisper`/`reply`, `admin.server`, `w30`/`w40` tables at 80 and 38 cols) for:
   - Balanced `<ansi>` tags, intact boxes/borders, intact hanging indents, no mid-word splits, and no broken narrow tables.
3. Confirm `wrap_snap_tmp_test.go` is deleted, then run `gofmt -l internal/ modules/`, `go build ./...`, `go vet ./...`, and `go test ./internal/messaging/... ./internal/util/... ./internal/rooms/... ./internal/templates/... ./internal/actions/... ./internal/mobcommands/... ./internal/usercommands/... ./internal/guards/...`.
4. Run CAR review (`skeptics_start_review`, `mode: "car"`, `diff: "working"`) and resolve any actionable findings.
5. Boot `C:/tmp/dogmud-boot-check/boot-check.exe` (clear only `{rooms,mobs}.instances`), confirm `Server Ready` with zero panics, and present the snapshot diff summary + short manual smoke check to the owner before PR & merge.
