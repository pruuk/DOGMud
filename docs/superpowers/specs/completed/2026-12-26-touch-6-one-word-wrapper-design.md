# Touch Arc 6: One Word Wrapper — Fold `util.SplitString` into `messaging.WrapAnsi` (`#1012`)

**Issue:** `#1012` (under Epic `#783`, Touchscreen Arc Stage 6 — final slice of the arc)
**Date:** 2026-12-26
**Status:** Revised after BAR review (pending owner approval)

## Intent

DOGMud currently maintains two independent word wrappers: `messaging.WrapAnsi` (the canonical pipeline wrapper) and `util.SplitString` / `util.SplitStringNL` (legacy regex-based wrapper used across 11 non-test Go files and 23 template lines via `{{ splitstring ... }}`). Maintaining two wrappers forced ~250 lines of repair workarounds in `internal/rooms/noun_find.go` (`WrapLitText`, `BalanceNounTags`, `HoldNounContractions`, `ReleaseNounContractions`), left 3 `SplitString`-era wrapper exceptions in `internal/guards/one_word_wrapper_guard_test.go`, and caused word-boundary bugs on apostrophes after punctuation (`candlemaker's (shop)`) and non-ASCII words (`café`).

This slice captures a before-migration rendering snapshot across affected screens, folds all remaining `util.SplitString`, `util.SplitStringNL`, and `{{ splitstring ... }}` callers onto `messaging.WrapAnsi` / `messaging.WrapAnsiPrefix`, deletes the legacy wrapper and its room-noun repair chain, tightens the wrapper guards, and reviews the before/after snapshot diff of every affected screen.

## Verified Facts

- **Canonical wrapper** (`internal/messaging/wrap.go`):
  - `WrapAnsi(text string, maxWidth int) string` splits only on `' '` and `'\n'` (keeping `<ansi fg="noun">lake</ansi>'s`, `hold.</ansi>"`, `candlemaker's (shop)`, and non-ASCII words like `café` intact), counts Unicode display columns via `runewidth`, copies fitting lines byte-for-byte, rejoins folded lines with single spaces, and closes/reopens nested `<ansi>` tags across both soft folds (`flushWord`) and explicit newlines (`hardBreak`, `wrap.go:196`, even on fitting lines).
  - `WrapPrompt(text string, maxWidth int) string` preserves trailing spaces on prompts.
- **Package imports:** `internal/rooms`, `internal/templates`, `internal/usercommands`, and `internal/mobcommands` all already import `internal/messaging` (zero new import edges or cycles).
- **Template wrapper** (`internal/templates/templatesfunctions.go:135, 497`):
  - `wrapText(s string, width int, prefix ...string) string` already wraps via `messaging.WrapAnsi(s, width)` and applies `prefix` to continuation lines (`strings.ReplaceAll(..., "\n", "\n"+pad)`).
  - `"splitstring": util.SplitStringNL` is registered alongside `"wraptext": wrapText` and used in 23 template lines across `_datafiles/world/{default,dogmud}/templates/` (`roominfo`, `conditions`, `description`, `description-corpse`, `quests`, `biome`, `species`, `identify`, `mail/message`, `generic/splash/mutation_reveal`, and `tables/{generic,shoplist}.{w30,w40}`). `status`, `inventory`, `equipment`, and ASCII-art splash screens do not use `splitstring`.
- **Complete non-test Go file inventory (11 files):**
  - `internal/util/util.go` (`SplitString`, `SplitStringNL`, plus `wordRegex`, `punctuationRegex`, `startsWithPunctuation`, `ansiCloseTag`).
  - `internal/rooms/noun_find.go` (`WrapLitText`, `BalanceNounTags`, `HoldNounContractions`, `ReleaseNounContractions`) and `internal/rooms/roomdetails.go` (`wrapDescriptionParts`).
  - `internal/templates/templatesfunctions.go` (`"splitstring"` registration, `wrapText`).
  - `internal/mobcommands/whisper.go:53`.
  - `internal/usercommands/admin.server.go:92`, `look.go:357, 404, 429, 480, 664`, `mutations.go:35`, `reply.go:38`, `set.go:140, 363, 367, 383, 385`, `whisper.go:57`.
- **Guards referencing `SplitString` / `SplitStringNL` / `WrapLitText`:**
  - `internal/guards/one_word_wrapper_guard_test.go`: `oneWrapperAllowed` lists `internal/util.SplitString`, `internal/util.SplitStringNL`, `internal/rooms.WrapLitText`, `internal/rooms.wrapDescriptionParts`, plus 3 out-of-scope helpers (`usercommands.wrapPrompt`, `rooms.WrapProse` [YAML file serializer], `templates.wrapBreak` [over-long word splitter]).
  - `internal/guards/wrap_once_guard_test.go`: lists `SplitString`, `SplitStringNL`, `WrapAnsi` in `wrapOnceFuncs`.
  - `internal/guards/wrap_width_guard_test.go`: checks width args for `SplitString`, `SplitStringNL`, `WrapAnsi`, `WrapPrompt`.
  - `internal/guards/messaging_surface_guard_test.go`: allowlist keys for `reply.go` and `whisper.go` include `util.SplitStringNL(...)`.
  - `internal/guards/wrap_live_render_golden_test.go`: verifies live rendered outputs survive the pipeline.

## Prior Art & Unification Plan

- **Single new helper in `internal/messaging`:** Add `messaging.WrapAnsiPrefix(text string, maxWidth int, nlPrefix string) string` (clean non-variadic `nlPrefix string`: calls `WrapAnsi(text, maxWidth)` and, when `nlPrefix != ""`, replaces `"\n"` with `"\n" + nlPrefix`). Keep `templates.wrapText(s string, width int, prefix ...string) string` as the thin variadic template adapter delegating directly to `messaging.WrapAnsiPrefix`.
- **Avoid single-caller API sprawl:** Do not add `WrapAnsiLines` to `internal/messaging`; `rooms.wrapDescriptionParts` is the only caller needing `[]string` lines and can directly split `messaging.WrapAnsi(r.HighlightText(p.text), width)` on `"\n"` (returning no lines for empty `""`).
- **Delete the legacy wrapper and repair chain outright (Principle 3):**
  - Delete `util.SplitString`, `util.SplitStringNL`, and any now-unused helpers (`startsWithPunctuation`, `wordRegex`, `punctuationRegex`, `ansiCloseTag` — verified via compiler/grep).
  - Delete `rooms.WrapLitText`, `rooms.BalanceNounTags`, `rooms.HoldNounContractions`, `rooms.ReleaseNounContractions`, and their helper regexes from `internal/rooms/noun_find.go`.
  - Switch all 23 `{{ splitstring ... }}` template calls to `{{ wraptext ... }}` and delete the `"splitstring"` template function alias.
- **Honest guard updates (no name-evasion):**
  - Keep `rooms.wrapDescriptionParts` with its existing name (do NOT rename it to evade `one_word_wrapper_guard_test.go`). Remove the 3 deleted `SplitString` wrappers (`internal/util.SplitString`, `internal/util.SplitStringNL`, `internal/rooms.WrapLitText`) from `oneWrapperAllowed`, and update `internal/rooms.wrapDescriptionParts`'s allowlist note to state it calls `messaging.WrapAnsi` directly and only loops over `parts` to apply per-part `ColorPattern`.
  - Remove `SplitString` and `SplitStringNL` from `wrapOnceFuncs` (`wrap_once_guard_test.go`) and `wrapWidthFuncs` (`wrap_width_guard_test.go`), adding `WrapAnsiPrefix` (width arg index `1`) to both and to `oneWrapperShared` (`one_word_wrapper_guard_test.go`), and update the guard self-tests to use `messaging.WrapAnsi` / `messaging.WrapAnsiPrefix`.

## User Rulings

1. **Schedule & scope (owner, 2026-12-08, `#1012`):** Fold `util.SplitString` and `util.SplitStringNL` into `messaging.WrapAnsi`, retire `rooms.BalanceNounTags` / `rooms.WrapLitText` / contraction-hold helpers, and shrink `one_word_wrapper_guard_test.go`.
2. **Template unification (owner, 2026-12-26):** Switch all 23 `{{ splitstring ... }}` template calls to `{{ wraptext ... }}` and delete the `"splitstring"` template function alias (one name, one wrapper).
3. **Snapshot review (owner, 2026-12-26):** Capture and review a before/after diff of rendered screens (rooms, look, conditions, quests, descriptions, mail, whisper, `set` / `set fprompt`, `mutations`, `admin.server`, narrow tables `w30`/`w40`, and `mutation_reveal`) at both 80 and 38 cols so any visible wrap changes are inspected before shipping.

## What the User Gets

- **One word wrapper across the entire game:** Room descriptions, `look` details, whispers, mutations, `set` status, `admin.server`, conditions, quests, mail, `mutation_reveal`, and narrow tables all wrap with the exact same ANSI-aware, Unicode-aware rules (`messaging.WrapAnsi`).
- **Two word-boundary bugs fixed:** Apostrophe words after punctuation (`dust, candlemaker's (shop) stands.`) and accented/non-ASCII words (`café`) no longer split mid-word at a fold.
- **Zero tag leaks on wrapped room nouns or colored descriptions:** `WrapAnsi` natively closes and reopens nested `<ansi>` tags across both soft folds and explicit newlines, eliminating ~250 lines of room-only repair code.
- **Tighter architecture guard:** All 3 legacy `SplitString` wrapper entries (`util.SplitString`, `util.SplitStringNL`, `rooms.WrapLitText`) are permanently removed from `one_word_wrapper_guard_test.go`.

## Design Outline

### 1. Capture Pre-Migration Snapshot Baseline
- Before modifying any wrapper or caller, run a temporary capture script/test producing rendered outputs at 80 and 38 cols for: shipped sample rooms (full, brief, minimap, highlighted nouns), `look` (item, room noun, player/corpse), `conditions`, `quests`, `mail/message`, `biome`, `identify`, `species`, `mutation_reveal`, `set` / `set fprompt`, `mutations`, `whisper`/`reply`, `admin.server`, and narrow tables (`w30`/`w40`). Save to scratch for post-migration diffing.

### 2. Add `WrapAnsiPrefix` in `internal/messaging`
- In `internal/messaging/wrap.go`:
  - Add `WrapAnsiPrefix(text string, maxWidth int, nlPrefix string) string`: wraps via `WrapAnsi(text, maxWidth)` and, when `nlPrefix != ""`, replaces `"\n"` with `"\n" + nlPrefix`. (Preserves `WrapAnsi` semantics for `maxWidth <= 0`, empty input, and ANSI closing/reopening across both soft folds and explicit newlines.)
- Port essential edge-case tests from `internal/util/ansi_wrap_test.go` and `internal/util/closing_punct_wrap_test.go` into `internal/messaging/wrap_test.go`, plus new tests pinning:
  - `<ansi fg="noun">lake</ansi>'s`, `hold.</ansi>"`, `dust, candlemaker's (shop) stands.`, `café`, over-long words, nested `<ansi>` across explicit newlines on fitting lines, and `WrapAnsiPrefix` with empty/non-empty prefix.

### 3. Migrate All Callers & Delete Legacy Wrapper + Noun Repair Chain
- `internal/templates/templatesfunctions.go`:
  - Update `wrapText(s string, width int, prefix ...string)` to unpack `prefix` and call `messaging.WrapAnsiPrefix(s, width, pad)`.
  - Remove `"splitstring"` from the template func map.
- `_datafiles/`:
  - Replace all 23 `{{ splitstring ... }}` calls with `{{ wraptext ... }}` and verify repo-wide grep for `splitstring` in `_datafiles/` returns 0 hits.
- `internal/rooms/`:
  - Delete `WrapLitText`, `BalanceNounTags`, `HoldNounContractions`, `ReleaseNounContractions`, and their helper regexes/types from `internal/rooms/noun_find.go`.
  - In `internal/rooms/roomdetails.go` (`wrapDescriptionParts`), wrap `r.HighlightText(p.text)` via `messaging.WrapAnsi(..., width)` and split on `"\n"` (skipping `""`), then apply `colorpatterns.ApplyColorPattern`.
- Remaining Go callers:
  - `internal/usercommands/look.go` (`:357, :404, :429, :480, :664`), `reply.go:38`, `whisper.go:57`, `internal/mobcommands/whisper.go:53`: replace `util.SplitStringNL` / `rooms.WrapLitText` with `messaging.WrapAnsi`.
  - `internal/usercommands/{admin.server,mutations,set}.go`: replace `util.SplitStringNL` with `messaging.WrapAnsiPrefix` (or `messaging.WrapAnsi` when no prefix).
- `internal/util/util.go`:
  - Delete `SplitString`, `SplitStringNL`, and any unreferenced helpers (`startsWithPunctuation`, `wordRegex`, `punctuationRegex`, `ansiCloseTag`).

### 4. Update Guards & Tests
- `internal/guards/one_word_wrapper_guard_test.go`:
  - Add `WrapAnsiPrefix` to `oneWrapperShared`.
  - Remove `internal/util.SplitString`, `internal/util.SplitStringNL`, and `internal/rooms.WrapLitText` from `oneWrapperAllowed`. Update `internal/rooms.wrapDescriptionParts`'s note to reflect direct `messaging.WrapAnsi` delegation + per-part `ColorPattern` loop.
- `internal/guards/wrap_once_guard_test.go` & `internal/guards/wrap_width_guard_test.go`:
  - Remove `SplitString` and `SplitStringNL` from the checked function maps; add `WrapAnsiPrefix` (width arg index `1`) and update self-tests to use `messaging.WrapAnsi` / `messaging.WrapAnsiPrefix`.
- `internal/guards/messaging_surface_guard_test.go`:
  - Update the 2 allowlist keys for `usercommands/reply.go` and `usercommands/whisper.go` to `messaging.WrapAnsi(...)`.
- Update/retire legacy `SplitString` tests (`internal/util/{ansi_wrap_test,closing_punct_wrap_test,util_test}.go`, `internal/rooms/noun_find_test.go`, `internal/actions/{emote_wrap_test,wrap_golden_test}.go`, `internal/rooms/roomdetails_noun_highlight_test.go`, `internal/rooms/roomdetails_noun_wrap_world_test.go`).

### 5. Post-Migration Snapshot Diff, Docs & Patch Notes
- Re-run the snapshot capture on the migrated code and diff against the pre-migration baseline; inspect every changed line (checking boxes, indents, ANSI balance, punctuation, and narrow `w30`/`w40`/38-col output) and present a concise summary to the owner.
- Update `docs/PATCH_NOTES.md` (LF endings, no raw numbers, no em dashes).
- Update touched `context.md` files (`internal/messaging`, `internal/util`, `internal/rooms`, `internal/templates`, `internal/usercommands`, `internal/mobcommands`, `internal/guards`, `internal/mapper`) and verify with `tools/context_md_audit.py`.

## Agent Post-Brainstorm Decisions

- Kept `rooms.wrapDescriptionParts` with its existing name (updating its `oneWrapperAllowed` note) rather than renaming it to evade `one_word_wrapper_guard_test.go`'s name rule.
- Chose non-variadic `messaging.WrapAnsiPrefix(text string, maxWidth int, nlPrefix string) string` and inlined the single `strings.Split` in `rooms.wrapDescriptionParts` so `internal/messaging` gains only one clean, minimal exported helper.
- Sequenced the pre-migration snapshot baseline as Step 1 (before deleting `util.SplitString`) so the before/after diff is reproducible and exact.

## Scope / Out of Scope

**In scope:**
- `messaging.WrapAnsiPrefix`.
- Migrating all 11 non-test Go files and 23 template calls (`splitstring` → `wraptext`) onto `messaging.WrapAnsi` / `messaging.WrapAnsiPrefix`.
- Deleting `util.SplitString`, `util.SplitStringNL`, `"splitstring"` template func, and `rooms.{WrapLitText,BalanceNounTags,HoldNounContractions,ReleaseNounContractions}`.
- Updating guards (`one_word_wrapper`, `wrap_once`, `wrap_width`, `messaging_surface`) and tests.
- Before/after snapshot diff across affected screens at 80 and 38 cols + docs/`context.md` updates.

**Out of scope:**
- The 3 non-prose / file-format helpers (`usercommands.wrapPrompt`, `rooms.WrapProse` [YAML serializer], `templates.wrapBreak`) and `rooms.wrapDescriptionParts`'s per-part color-pattern loop.
- Changing `WrapAnsi`'s existing single-space fold semantics or `WrapPrompt`.
- Any unrelated template layout redesigns.

## Testing & Guards

- **Unit & regression tests:**
  - `internal/messaging`: `WrapAnsiPrefix` (empty/non-empty prefix, `maxWidth <= 0`, empty input), plus ported and new edge cases (`hold.</ansi>"`, `<ansi fg="noun">lake</ansi>'s`, `dust, candlemaker's (shop) stands.`, `café`, over-long words, nested `<ansi>` tags across explicit newlines on fitting lines).
  - `internal/rooms/roomdetails_noun_wrap_world_test.go`: passes across all 1,300+ shipped rooms with lit-vs-unlit fold parity and balanced `<ansi>` tags.
  - `internal/templates`: verifies `wraptext` works with and without prefix, `"splitstring"` is no longer registered, and every shipped template across `default/` and `dogmud/` parses cleanly.
- **Guards:**
  - `internal/guards/one_word_wrapper_guard_test.go`: passes with `util.SplitString`, `util.SplitStringNL`, and `rooms.WrapLitText` permanently removed.
  - `internal/guards/wrap_once_guard_test.go`, `wrap_width_guard_test.go`, `messaging_surface_guard_test.go`, `wrap_live_render_golden_test.go`: all pass with `WrapAnsiPrefix` covered and `SplitString`/`SplitStringNL` removed.
  - `tools/context_md_audit.py`: 0 phantom symbols in any touched package.
- **Snapshot review & boot check:**
  - Before/after snapshot diff at 80 and 38 cols reviewed clean; real server boots (`Server Ready`, zero panics).

## Definition of Done

- `util.SplitString`, `util.SplitStringNL`, the `"splitstring"` template func, and `rooms.{WrapLitText,BalanceNounTags,HoldNounContractions,ReleaseNounContractions}` no longer exist anywhere in the codebase (including guard allowlists and template files).
- `internal/guards/one_word_wrapper_guard_test.go` passes with all 3 legacy `SplitString` wrapper entries removed.
- All 23 template sites use `{{ wraptext ... }}` and every shipped template across `_datafiles/` parses and renders cleanly.
- Both `#1012` word-boundary bugs (`candlemaker's (shop)` and `café`) and explicit-newline ANSI tag balancing are pinned by tests in `internal/messaging`.
- Before/after snapshot diff across affected screens at 80 and 38 cols is reviewed with no visual regressions, and full tests, guards, and server boot pass.
