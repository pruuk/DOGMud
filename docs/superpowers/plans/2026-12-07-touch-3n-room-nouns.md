# Touch slice 3n: room nouns on the deck, one noun highlighter: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Room nouns join Look's long press with short labels that fit a deck cell, and every
room, noun and item text highlights its nouns through one finder that uses the typed matcher's
rules.

**Architecture:** A noun finder in `internal/rooms` (`noun_find.go`) places each noun in a text
(article dropped, case ignored, hyphen as space, singular/plural, last word as fallback,
whole words, outside tag markup) and is the only highlighter: the room description, a
noun's own text and an item's text all call it. The room gains `noun_labels:` and a cached
reading order; 3d's selector lists nouns in Look's rule (`tkLookable`). Content work (labels,
text edits, the item-name tag conversion) runs zone by zone under a guard, reviewed by the
owner whole or by sample.

**Tech Stack:** Go 1.25, YAML room files, `internal/buttons` labels, the 3d target selector.

**Spec:** `docs/superpowers/specs/2026-12-07-touch-room-nouns-design.md` (owner-approved
2026-12-07). Issue #779.

---

## Starting point

- Builds after PR #1009 (plan 3d) merges. Worktree: `git worktree add C:/tmp/dogmud-touch-3n
  -b feature/touch-3n-room-nouns origin/master` (after `git fetch`). Name it in the day's
  handoff so the EOD sweep keeps it.
- Every line number below was read on master `90c2e357c` or the 3d branch `85e166314`;
  after 3d merges, re-read each before editing (they move).
- Rules for every agent: edit with Edit/Write only (no `sed -i`, no `>` into tracked files,
  no Python writes); a generated file is written to the session scratchpad and `cp`'d in;
  `git add <paths>` by name; never stash; never `--no-verify`; no em or en dashes in
  prose or comments; every new or changed symbol named in a `context.md` must exist.
- Gate before each commit: `go build ./...`, `gofmt -l` on touched files empty, the
  task's tests, `tools/lint.sh` at the end of each task. `-race` runs on CI only (no gcc
  here).

## Facts verified against source

| Fact | Where |
|---|---|
| `Room.Nouns map[string]string`, `Room.HiddenNouns map[string]HiddenNoun`, `instance:"skip"` | `internal/rooms/rooms.go:121-122` |
| `HiddenNoun{Description, HiddenDescription, On}` | `internal/rooms/rooms.go:79-83` |
| `Room.Validate()` | `internal/rooms/rooms.go:3319` |
| Typed matcher family: `FindHiddenNoun` 2606, `foldedNouns` 2650, `FindNoun` 2671, `findNounIn` 2686, `NounNamedBy` 2798 | `internal/rooms/rooms.go` |
| `util.NounNumberVariants(word) []string` (last word's other spellings; input lower case); `util.NounHyphenFold(s)` | `internal/util/nounnumber.go:18`, `45` |
| Room description: `GetDetails` takes `nouns := r.Nouns` (129) and calls `wrapDescriptionParts(descParts, width, nouns)` at 141, 146, 160; `wrapDescriptionParts` 626 wraps with `util.SplitString` then `highlightNouns` per line then `colorpatterns.ApplyColorPattern` | `internal/rooms/roomdetails.go` |
| `highlightNouns(line, nouns)` exact, case-sensitive, no word boundary, longest first, skips tag markup and `>noun</ansi>` | `internal/rooms/roomdetails.go:643-720`; test `TestHighlightNouns_LongerNounFirst` in `roomdetails_noun_highlight_test.go:112` |
| `Room.GetDescriptionFormatted` no production caller; tests `rooms_test.go:1423`, `2151`, `roomdetails_wrap_width_test.go:41-50` | `internal/rooms/rooms.go:2162-2173` |
| `util.SplitString` is tag-aware (zero-width tags, glued closing punctuation) | `internal/util/util.go:256` |
| Look at an item: item nouns highlighted with `strings.Replace(..., 1)` | `internal/usercommands/look.go:396-397` (`ItemSpec.Nouns map[string]string`, `internal/items/itemspec.go:276`) |
| Look at a room noun: other room nouns highlighted in its text with `strings.Replace(..., 1)` | `internal/usercommands/look.go:474-477` |
| `fg="noun"` built in Go today | `actions/search.go:235,630,671,675,682`; `actions/search_feature.go:193`; `items/bauble_placement.go:57`; `mobcommands/look.go:105`; `rooms/roomdetails.go:712`; `rooms/rooms.go:2168`; `usercommands/admin.room.dispatcher.go:75,93`; `usercommands/get.go:719`; `usercommands/look.go:362,397,459,476,481` |
| Only runtime writers of `room.Nouns`: the admin `room noun` command | `internal/usercommands/admin.room.dispatcher.go:72` (set), `:83` (delete) |
| `look` order: `ResolveLook` (gear by touch, blind and dark refusals, creatures, exits), `floorItemNamedInFull` before room nouns, then found hidden nouns | `internal/usercommands/look.go:63-73`, `436-451`; `internal/actions/look.go:34-42`, `85-101` |
| `Visible.Sight == messaging.SightNone` exactly when look refuses for blindness or dark | `internal/actions/visible_here.go:89-93`; `internal/actions/look.go:94-100` |
| `Character.HasDiscovery(roomId, key)` is a `slices.Contains`, no allocation | `internal/characters/character.go:711-716` |
| 3d selector: `targetKind` consts (`tkLookable` 67), `targetRule` 101, `candidate` 115, `holdsCheck` consts and `holds()`, `ruleLook` 219 (`kind: tkLookable`, `deflt: dfSelf`, `line: look <ref>`), `seen()` 450, `roomCandidate` 663, `eachCandidate` 670 (`tkLookable` case 787), `targetLabel` 939, `targetItem` 952, `selPickItems` 983, `selPickLevel` 1035 | `internal/usercommands/touch_targets.go` (3d branch) |
| Look's face and level read `selectFor(ruleLook)` | `internal/usercommands/touch_interact.go:160-173` (3d branch) |
| `buttons.ShortLabel(label, cellChars)`; `ShortLabel("ban- ners", 6) == "ban-\nners"`, `ShortLabel("ban-ners", 6) == "ban-n-\ners"` (probe 2026-12-07) | `internal/buttons/label.go:38` |
| Every device reports `cellChars` 6 (`--deck-label: 12px`, buttons 48/44 px) | `_datafiles/html/public/static/css/gomud.css:171`; `touchdeck.js:72`, `704` |
| Golden: `touchScenes` (`touchScene{name, setup, succeed, offers, sr}`) | `internal/usercommands/touch_interact_guard_test.go:34-48`; `TestTouchDeck_Golden` `touch_deck_golden_test.go:382`; regenerate with `UPDATE_TOUCH_GOLDEN=1` |
| Cost guard: `costCases` map, `costSides` (deck at `CellChars = 6`) | `modules/gmcp/gmcp.ButtonsCost_test.go:273`, `396`, `433` |
| World guards live in `internal/guards` (e.g. `exit_name_length_guard_test.go`) | `internal/guards/` |
| Item-name tags in room files: 1,530 = `description:` 1,391, `idlemessages:` 137, `nouns:` 2; none in item files. Of the 137 idle tags, 130 name a noun `look` reaches in that room, 7 do not (5201 pot, 5216 song, 5245 tongs, 5247 forge, 5265 bottles, 5282 grass, 4105 bell) | awk and a `FindNoun` probe over `_datafiles/world/dogmud/rooms`, 2026-12-07 |
| Idle messages leave through one function, `sendRoomIdleLine(room, msg, singleLine)`, which keys the ambient line on `msg` and sends with `sendVisualRoomText`; the room's set, else its zone's, a first line holding a room id borrows that room's set | `internal/hooks/NewRound_RoomIdle.go:27-43`; `internal/hooks/NewRound_UserRoundTick.go:173-215`; test `internal/hooks/room_idle_ambient_test.go` |
| 48 zone folders under `_datafiles/world/dogmud/rooms` | `ls` |
| Noun audit (spec): 3,109 nouns, groups 1 to 5 = 2,037 / 663 / 271 / 136 / 2, clashes in rooms 6088, 6378, 4136; 751 not word for word in their description; 10 hidden nouns, 3 needing a label | spec, "The content, measured" |

## Decisions taken without asking (this plan)

| Decision | Why | If wrong |
|---|---|---|
| An idle message is highlighted with the nouns of the room that shows it, after the ambient line key is taken from the raw text | A borrowed set (a first line holding a room id) is shown in the borrowing room, where only that room's nouns can be looked at; the key stays the authored text so the once-per-visit rule is unchanged | Highlight with the lending room's nouns (lit words the player cannot look at) |
| The finder requires whole words (a letter or digit on either side blocks a match) | Today's highlighter lights "ford" inside "afford"; the typed matcher works on words | Drop the boundary check |
| An author's existing `fg="noun"` tag is no longer special | No room file has one; after conversion no description carries tags | Restore the `>noun</ansi>` skip |
| Reading order is cached on the room (`nounOrder`), keyed by the description string and a generation the room's noun setters bump | The round build has no allocation room (cost guard ratio 1.83 of 2.0 today) | Compute per build and raise nothing: the cost guard would fail |
| The admin `room noun` command writes through new `Room.SetNoun` / `Room.DeleteNoun`; a guard forbids other writes to `.Nouns[` | The cache must hear every change | None |
| Review tables are written untracked to the main checkout's root folder `3n-review/` (as `touch-3d-punchlist.md` was) and opened from there | The owner never opens worktree folders; tables are throwaway | Commit them under `docs/` instead |
| The noun label guard carries a shrinking `pendingZones` list | 1,072 labels land zone by zone; the guard is on from Task 9 and fails on a listed zone that has become clean | None |

---

## Task 1: The noun finder

**Files:**
- Create: `internal/rooms/noun_find.go`
- Test: `internal/rooms/noun_find_test.go`

- [ ] **Step 1: Write the failing table test**

```go
package rooms

import "testing"

func TestHighlightNouns_FindsNounsAsTheMatcherDoes(t *testing.T) {
	tag := func(s string) string { return `<ansi fg="noun">` + s + `</ansi>` }
	cases := []struct {
		name  string
		text  string
		nouns map[string]string
		want  string
	}{
		{"article dropped, case ignored", "Stalls ring the space.", map[string]string{"the stalls": "x"}, tag("Stalls") + " ring the space."},
		{"hyphen matches space", "a low well-trough catches", map[string]string{"the well trough": "x"}, "a low " + tag("well-trough") + " catches"},
		{"space matches hyphen", "the nave lamps glow", map[string]string{"nave-lamps": "x"}, "the " + tag("nave lamps") + " glow"},
		{"plural of the key", "two old barrels", map[string]string{"barrel": "x"}, "two old " + tag("barrels")},
		{"singular of the key", "one barrel", map[string]string{"barrels": "x"}, "one " + tag("barrel")},
		{"last word fallback", "two grizzled farmers argue", map[string]string{"the feuding farmers": "x"}, "two grizzled " + tag("farmers") + " argue"},
		{"full form beats fallback", "the old market cross and a cross", map[string]string{"the market cross": "x"}, "the old " + tag("market cross") + " and a cross"},
		{"whole words only", "you cannot afford it", map[string]string{"ford": "x"}, "you cannot afford it"},
		{"longest first", "Still deep water here, and water.", map[string]string{"water": "", "deep water": ""}, "Still " + tag("deep water") + " here, and " + tag("water") + "."},
		{"first occurrence only", "a stone, a stone", map[string]string{"stone": "x"}, "a " + tag("stone") + ", a stone"},
		{"never inside markup", `<ansi fg="map-deep-water">~</ansi> water`, map[string]string{"water": "x"}, `<ansi fg="map-deep-water">~</ansi> ` + tag("water")},
		{"a key and a longer key ending in it", "a bench and a patient bench", map[string]string{"bench": "x", "patient bench": "y"}, "a " + tag("bench") + " and a " + tag("patient bench")},
		{"alias keys are found too", "a floor board creaks", map[string]string{"floorboard": "x", "floor board": ":floorboard"}, "a " + tag("floor board") + " creaks"},
		{"nothing to find", "plain text", map[string]string{"cave": "x"}, "plain text"},
	}
	for _, c := range cases {
		if got := HighlightNouns(c.text, c.nouns); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestNounSpans_AreSortedAndKeyed(t *testing.T) {
	spans := FindNounSpans("Stalls ring the old market cross.", map[string]string{"the stalls": "", "the market cross": ""})
	if len(spans) != 2 || spans[0].Key != "the stalls" || spans[1].Key != "the market cross" || spans[0].Start != 0 {
		t.Fatalf("spans = %+v", spans)
	}
}

func TestStripNounArticle(t *testing.T) {
	for in, want := range map[string]string{"the gate": "gate", "The Gate": "Gate", "a cache": "cache", "an urn": "urn", "the": "the", "theatre": "theatre", "gate": "gate"} {
		if got := StripNounArticle(in); got != want {
			t.Errorf("StripNounArticle(%q) = %q, want %q", in, got, want)
		}
	}
}
```

- [ ] **Step 2: Run it to see it fail**

Run: `go test ./internal/rooms/ -run 'TestHighlightNouns_FindsNounsAsTheMatcherDoes|TestNounSpans|TestStripNounArticle' -count=1`
Expected: FAIL, `undefined: HighlightNouns` (and the other two names).

- [ ] **Step 3: Write the finder**

```go
package rooms

import (
	"sort"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/util"
)

// nounArticles are the leading words a noun key may carry that the text
// need not repeat: the key "the stalls" is found as "Stalls".
var nounArticles = [...]string{`the `, `a `, `an `}

// StripNounArticle is key without a leading "the", "a" or "an" (any case).
// A key that is only an article is kept whole.
func StripNounArticle(key string) string {
	for _, a := range nounArticles {
		if len(key) > len(a) && strings.EqualFold(key[:len(a)], a) {
			return key[len(a):]
		}
	}
	return key
}

// NounSpan is one noun found in a text: bytes [Start, End) of the text, and
// the noun key that found it.
type NounSpan struct {
	Start, End int
	Key        string
}

// nounForm is one spelling the finder looks for, lower case and
// hyphen-folded, and its rank among its key's spellings (0 best).
type nounForm struct {
	form string
	key  string
	rank int
}

// nounForms is every spelling of key the finder looks for, best first: the
// key, the key without its article, each with its last word's singular and
// plural spellings (util.NounNumberVariants), then, for a key of more than
// one word, its last word alone and that word's spellings. The typed
// matcher (findNounIn) accepts each of these for the key, so what is lit
// is what `look` reaches.
func nounForms(key string) []nounForm {
	base := util.NounHyphenFold(strings.ToLower(strings.TrimSpace(key)))
	out := []nounForm{}
	seen := map[string]bool{}
	add := func(f string, rank int) {
		f = strings.TrimSpace(f)
		if f == `` || seen[f] {
			return
		}
		seen[f] = true
		out = append(out, nounForm{form: f, key: key, rank: rank})
	}
	stripped := strings.ToLower(StripNounArticle(base))
	for _, whole := range []string{base, stripped} {
		add(whole, 0)
		for _, v := range util.NounNumberVariants(whole) {
			add(v, 1)
		}
	}
	if words := strings.Fields(stripped); len(words) > 1 {
		last := words[len(words)-1]
		add(last, 2)
		for _, v := range util.NounNumberVariants(last) {
			add(v, 3)
		}
	}
	return out
}

// foldForSearch is text lower-cased (ASCII only, so byte offsets hold) with
// each hyphen read as a space, the folding nounForms applies to keys.
func foldForSearch(text string) []byte {
	b := []byte(text)
	for i, c := range b {
		switch {
		case c >= 'A' && c <= 'Z':
			b[i] = c + ('a' - 'A')
		case c == '-':
			b[i] = ' '
		}
	}
	return b
}

// wordByte reports whether c continues a word: a letter, a digit or any
// byte of a multi-byte character. A match must not touch one on either side.
func wordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80
}

// FindNounSpans places each noun of nouns in text: one span per key, at the
// first free occurrence of its best spelling (nounForms), whole words only,
// never inside tag markup ("<...>"). Longer spellings claim first, so "deep
// water" is not split by "water", and a key's full spelling beats another
// key's last-word fallback of the same length. Alias entries (":target") are
// found under their own key, as the typed matcher accepts them. The spans
// come back in text order.
func FindNounSpans(text string, nouns map[string]string) []NounSpan {
	if len(nouns) == 0 || text == `` {
		return nil
	}
	low := foldForSearch(text)
	blocked := make([]bool, len(text))
	inTag := false
	for i := 0; i < len(text); i++ {
		if text[i] == '<' {
			inTag = true
		}
		blocked[i] = inTag
		if text[i] == '>' {
			inTag = false
		}
	}
	forms := []nounForm{}
	for key := range nouns {
		forms = append(forms, nounForms(key)...)
	}
	sort.Slice(forms, func(a, b int) bool {
		fa, fb := forms[a], forms[b]
		if len(fa.form) != len(fb.form) {
			return len(fa.form) > len(fb.form)
		}
		if fa.rank != fb.rank {
			return fa.rank < fb.rank
		}
		if fa.key != fb.key {
			return fa.key < fb.key
		}
		return fa.form < fb.form
	})
	claimed := map[string]bool{}
	spans := []NounSpan{}
	for _, f := range forms {
		if claimed[f.key] {
			continue
		}
		for from := 0; from+len(f.form) <= len(low); {
			idx := strings.Index(string(low[from:]), f.form)
			if idx < 0 {
				break
			}
			start, end := from+idx, from+idx+len(f.form)
			free := (start == 0 || !wordByte(low[start-1])) && (end == len(low) || !wordByte(low[end]))
			for j := start; free && j < end; j++ {
				free = !blocked[j]
			}
			if free {
				for j := start; j < end; j++ {
					blocked[j] = true
				}
				claimed[f.key] = true
				spans = append(spans, NounSpan{Start: start, End: end, Key: f.key})
				break
			}
			from = start + 1
		}
	}
	sort.Slice(spans, func(a, b int) bool { return spans[a].Start < spans[b].Start })
	return spans
}

// HighlightNouns is text with each noun FindNounSpans places wrapped in the
// noun colour, as the text spells it. It is the game's one noun highlighter:
// the room description, a room noun's own text and an item's text all use it.
func HighlightNouns(text string, nouns map[string]string) string {
	spans := FindNounSpans(text, nouns)
	if len(spans) == 0 {
		return text
	}
	var b strings.Builder
	last := 0
	for _, s := range spans {
		b.WriteString(text[last:s.Start])
		b.WriteString(`<ansi fg="noun">`)
		b.WriteString(text[s.Start:s.End])
		b.WriteString(`</ansi>`)
		last = s.End
	}
	b.WriteString(text[last:])
	return b.String()
}
```

Note on `strings.Index(string(low[from:]), ...)`: the conversion copies. If Task 7's cost
case shows the finder on the round path, it is not: the deck reads the cached order
(Task 5). Keep it simple here.

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/rooms/ -run 'TestHighlightNouns_FindsNounsAsTheMatcherDoes|TestNounSpans|TestStripNounArticle' -count=1`
Expected: PASS. Then break one rule at a time (drop the boundary check; drop the article
strip; drop the hyphen fold; sort shortest first) and see the matching case fail each time;
restore. Record the four in the task report.

- [ ] **Step 5: Commit**

```bash
git add internal/rooms/noun_find.go internal/rooms/noun_find_test.go
git commit -F - <<'EOF'
feat(rooms): one noun finder with the typed matcher's rules (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 2: The room description highlights through the finder, before the wrap

**Files:**
- Modify: `internal/rooms/roomdetails.go` (`wrapDescriptionParts` 626-633; delete `highlightNouns` 637-720 and its doc comment)
- Modify: `internal/rooms/rooms.go` (delete `GetDescriptionFormatted` 2162-2173)
- Modify: `internal/rooms/roomdetails_noun_highlight_test.go` (drop `TestHighlightNouns_LongerNounFirst`, now covered by Task 1's "longest first")
- Modify: `internal/rooms/rooms_test.go` (delete `TestRoom_GetDescriptionFormatted` 1421-1440 and `TestRoom_GetDescriptionFormatted_NoNouns` 2149-2160)
- Modify: `internal/rooms/roomdetails_wrap_width_test.go` (its width test at 40-52 moves to `GetDetails`: see Step 1)

- [ ] **Step 1: Write the failing tests** in `roomdetails_noun_highlight_test.go`:

```go
// A noun that the wrap would split over two lines is still lit: the
// description is highlighted before it is wrapped (3n).
func TestGetDetails_ANounAcrossTheWrapIsLit(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Description = strings.Repeat("x ", 36) + "the market cross stands here."
	r.Nouns = map[string]string{"the market cross": "A cross."}
	desc := r.GetDetails(viewer, nil).Description
	if !strings.Contains(desc, `<ansi fg="noun">market`) {
		t.Fatalf("the noun across the wrap is not lit: %q", desc)
	}
	for line := range strings.SplitSeq(desc, "\n") {
		if util.VisibleWidth(line) > viewer.WrapWidth() {
			t.Errorf("line over the wrap width: %q", line)
		}
	}
}

// The Market Square's keys ("the stalls", "the well trough") are found in
// its text ("Stalls", "well-trough"), which the old exact match never did.
func TestGetDetails_KeysWithArticlesAndHyphensAreLit(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Description = "Stalls ring the square, and a low well-trough catches water."
	r.Nouns = map[string]string{"the stalls": "x", "the well trough": "y"}
	desc := r.GetDetails(viewer, nil).Description
	for _, want := range []string{`<ansi fg="noun">Stalls</ansi>`, `<ansi fg="noun">well-trough</ansi>`} {
		if !strings.Contains(desc, want) {
			t.Errorf("missing %s in %q", want, desc)
		}
	}
}
```

Read `GetDetails`'s signature first (`grep -n "func (r \*Room) GetDetails" internal/rooms/roomdetails.go`) and pass what it takes; `nounHighlightRoom` is at the top of this file. Add `"github.com/GoMudEngine/GoMud/internal/util"` to the imports. Move `TestGetDescriptionFormatted_UsesTheWidthItIsGiven`'s check onto `GetDetails` with a viewer whose wrap width is 40, then 72 (`roomdetails_wrap_width_test.go` shows how a width is set for a viewer).

- [ ] **Step 2: Run them to see them fail**

Run: `go test ./internal/rooms/ -run 'TestGetDetails_ANounAcrossTheWrapIsLit|TestGetDetails_KeysWithArticlesAndHyphensAreLit' -count=1`
Expected: FAIL (no tag around `market`; no tag around `Stalls`).

- [ ] **Step 3: Highlight before the wrap**

Replace `wrapDescriptionParts`'s loop body so each part is lit whole, then wrapped, then
coloured line by line:

```go
func wrapDescriptionParts(parts []descriptionPart, width int, nouns map[string]string) []string {
	var lines []string
	for _, p := range parts {
		for _, line := range util.SplitString(HighlightNouns(p.text, nouns), width) {
			lines = append(lines, colorpatterns.ApplyColorPattern(line, p.colorPattern))
		}
	}
	return lines
}
```

Rewrite its doc comment: the noun tags are placed on the part's unwrapped text by the
finder, `util.SplitString` treats tags as zero width, and `ApplyColorPattern` leaves noun
tags alone (#455). Delete `highlightNouns` and `GetDescriptionFormatted` and the tests named
above.

- [ ] **Step 4: Check the coloured-modifier case still holds**

`TestGetDetails_NounsHighlightUnderARecolourModifier` and
`TestGetDetails_NounsHighlightInsideAColouredModifier` (same file) pin #455. A noun tag that
now spans a line break inside a coloured part is new: add

```go
func TestGetDetails_ANounAcrossTheWrapInAColouredModifierStaysWhole(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Nouns = map[string]string{"the market cross": "A cross."}
	desc := descriptionUnderColouredModifier(t, r, viewer, strings.Repeat("y ", 36)+"the market cross.")
	if tagInsideTag.MatchString(desc) || strings.Count(desc, `<ansi fg="noun">`) != 1 {
		t.Fatalf("broken or missing noun tag: %q", desc)
	}
}
```

where `descriptionUnderColouredModifier` is the setup `TestGetDetails_NounsHighlightInsideAColouredModifier` already does, pulled into a helper in this file. If `ApplyColorPattern` splits or drops a tag that spans lines, fix it in `colorpatterns` so a noun tag passes through untouched on each line (read `ApplyColorPattern` first: it already skips noun tags it finds), and add that case to its own tests.

- [ ] **Step 5: Run the package**

Run: `go test ./internal/rooms/ -count=1`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/rooms/roomdetails.go internal/rooms/rooms.go internal/rooms/roomdetails_noun_highlight_test.go internal/rooms/rooms_test.go internal/rooms/roomdetails_wrap_width_test.go
git commit -F - <<'EOF'
feat(rooms): room text lights nouns through the finder, before the wrap (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 3: A noun's text and an item's text use the finder

**Files:**
- Modify: `internal/usercommands/look.go:390-399` (item) and `:472-478` (room noun)
- Test: `internal/usercommands/look_noun_highlight_test.go` (create)

- [ ] **Step 1: Write the failing tests**

```go
package usercommands

import (
	"strings"
	"testing"
)

// Looking at a room noun lights the room's other nouns in its text by the
// finder's rules: "the well trough" is lit as "well-trough" (3n).
func TestLook_ANounsTextLightsOtherNounsLoosely(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	old := room.Nouns
	room.Nouns = map[string]string{"the market cross": "Water runs from the well-trough at its foot.", "the well trough": "A trough."}
	t.Cleanup(func() { room.Nouns = old })
	out := runLook(t, user, room, "market cross")
	if !strings.Contains(out, `<ansi fg="noun">well-trough</ansi>`) {
		t.Fatalf("the trough is not lit: %q", out)
	}
}
```

Read the package's existing look tests (`grep -ln "func Test.*Look" internal/usercommands/*_test.go`) for how a test captures what `look` sends, and name that helper in place of `runLook`. Add the same test for an item whose spec has `Nouns: {"the hood": ...}` and whose description says "Hood": it must be lit.

- [ ] **Step 2: Run to see them fail**

Run: `go test ./internal/usercommands/ -run 'TestLook_ANounsTextLightsOtherNounsLoosely|TestLook_AnItemsTextLightsItsNounsLoosely' -count=1`
Expected: FAIL.

- [ ] **Step 3: Replace both loops**

At `look.go:396-398`:

```go
		itemDesc := rooms.HighlightNouns(lookItem.LongDescriptionFor(user.UserId), lookItem.GetSpec().Nouns)
```

At `look.go:474-478`:

```go
			if renderNouns && len(room.Nouns) > 0 {
				foundDesc = rooms.HighlightNouns(foundDesc, room.Nouns)
			}
```

Keep the comments above each, reworded to say the finder places the nouns (one highlighter,
`internal/rooms/noun_find.go`).

- [ ] **Step 4: Run** the two tests and `go test ./internal/usercommands/ -run Look -count=1`. Expected: PASS.

- [ ] **Step 5: Idle messages.** In `internal/hooks/room_idle_ambient_test.go` (read it for how a test captures what `sendRoomIdleLine` sends) add a failing test: a room with `Nouns: {"the notice board": "x"}` sending "Wind rattles the notice-board." delivers `<ansi fg="noun">notice-board</ansi>`. Run it: FAIL. Then in `sendRoomIdleLine` (`internal/hooks/NewRound_RoomIdle.go:27-43`) keep `Key: ambient.LineKey(`room`, room.RoomId, msg)` on the raw text and send the lit text:

```go
	sendVisualRoomText(room, messaging.CategoryRoomIdle, rooms.HighlightNouns(msg, room.Nouns), plan.Exclude...)
```

with a comment: idle text is room text, lit by the one finder with the nouns of the room
that shows it (a borrowed set included), so a lit word is one the player can look at here
(3n). Run `go test ./internal/hooks/ -count=1`: PASS.

- [ ] **Step 6: Commit** (`look.go`, `NewRound_RoomIdle.go`, the two test files), message `feat: noun, item and idle text light nouns through the finder (#779 3n)`.

## Task 4: Guards: one highlighter, one writer of room nouns

**Files:**
- Create: `internal/guards/noun_highlight_guard_test.go`

- [ ] **Step 1: Write the guard**

```go
package guards

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// nounTagPins is how many times each Go file may write the noun colour
// tag. Each wraps a noun's key in a message ("You look at the <noun>",
// "is examining the <noun>", search finds), never description text:
// description text is lit only by rooms.HighlightNouns (noun_find.go, 3n).
// A new tag around description text must go through the finder instead.
var nounTagPins = map[string]int{
	"internal/actions/search.go":                        5,
	"internal/actions/search_feature.go":                1,
	"internal/items/bauble_placement.go":                1,
	"internal/mobcommands/look.go":                      1,
	"internal/rooms/noun_find.go":                       1,
	"internal/usercommands/admin.room.dispatcher.go":    2,
	"internal/usercommands/get.go":                      1,
	"internal/usercommands/look.go":                     3,
}

var nounTag = regexp.MustCompile(`fg=\\?"noun\\?"`)

// nounsWrite is an assignment into or a delete from a room's Nouns map.
var nounsWrite = regexp.MustCompile(`\.Nouns\[[^\]]+\]\s*=[^=]|delete\([^,]*\.Nouns\s*,`)

func TestNounHighlight_OneHighlighterOneWriter(t *testing.T) {
	root := repoRoot(t)
	seen := map[string]int{}
	for _, dir := range []string{"internal", "modules"} {
		filepath.WalkDir(filepath.Join(root, dir), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
				return nil
			}
			b, _ := os.ReadFile(p)
			rel := filepath.ToSlash(strings.TrimPrefix(p, root+string(filepath.Separator)))
			if n := len(nounTag.FindAll(b, -1)); n > 0 {
				seen[rel] = n
			}
			if !strings.HasPrefix(rel, "internal/rooms/") && nounsWrite.Match(b) {
				t.Errorf("%s writes a room's Nouns map: use Room.SetNoun or Room.DeleteNoun (the reading-order cache must hear it)", rel)
			}
			return nil
		})
	}
	for f, n := range seen {
		if nounTagPins[f] != n {
			t.Errorf("%s writes the noun tag %d times, pinned at %d: description text is lit only by rooms.HighlightNouns", f, n, nounTagPins[f])
		}
	}
	for f, n := range nounTagPins {
		if seen[f] == 0 {
			t.Errorf("%s is pinned at %d noun tags and has none: drop the pin", f, n)
		}
	}
}
```

Use the package's existing root helper (`grep -n "func repoRoot\|func moduleRoot" internal/guards/*_test.go`) in place of `repoRoot` if it has another name. Count the real tags per file after Task 3 (`grep -c 'fg="noun"\|fg=\\"noun' <file>`) and set each pin to that count; the counts above are the expected ones.

- [ ] **Step 2: Run** `go test ./internal/guards/ -run TestNounHighlight -count=1`. Expected: FAIL on `admin.room.dispatcher.go` writing `.Nouns[` (Task 5 fixes it). Every pin otherwise matches.

- [ ] **Step 3: Seen red once.** Add a `strings.Replace(x, n, "<ansi fg=\"noun\">"+n+"</ansi>", 1)` to `look.go`; the pin fails; remove it.

- [ ] **Step 4: Commit** together with Task 5, which makes it pass (Task 5 Step 7). Never skip or weaken the writer check to commit earlier.

## Task 5: The room's labels, reading order and noun setters

**Files:**
- Modify: `internal/rooms/rooms.go` (struct fields beside `Nouns` 121; methods beside `FindNoun`)
- Create: `internal/rooms/noun_order.go`
- Test: `internal/rooms/noun_order_test.go`
- Modify: `internal/usercommands/admin.room.dispatcher.go:68-84`

- [ ] **Step 1: Write the failing tests**

```go
package rooms

import (
	"slices"
	"testing"
)

func TestNounReadingOrder_FollowsTheTextThenTheAlphabet(t *testing.T) {
	r := &Room{
		Description: "Stalls ring the old market cross; a low well-trough catches water.",
		Nouns: map[string]string{
			"the market cross": "x", "the stalls": "x", "the well trough": "x",
			"the sky": "x", "awnings": "x", "floor board": ":the stalls",
		},
	}
	want := []string{"the stalls", "the market cross", "the well trough", "awnings", "the sky"}
	if got := r.NounReadingOrder(); !slices.Equal(got, want) {
		t.Fatalf("order = %q, want %q", got, want)
	}
}

func TestNounReadingOrder_HearsEveryChange(t *testing.T) {
	r := &Room{Description: "A cave and a pool.", Nouns: map[string]string{"pool": "x"}}
	_ = r.NounReadingOrder()
	r.SetNoun("cave", "y")
	if got := r.NounReadingOrder(); !slices.Equal(got, []string{"cave", "pool"}) {
		t.Fatalf("after SetNoun: %q", got)
	}
	r.DeleteNoun("pool")
	if got := r.NounReadingOrder(); !slices.Equal(got, []string{"cave"}) {
		t.Fatalf("after DeleteNoun: %q", got)
	}
	r.Description = "A pool, then a cave."
	r.SetNoun("pool", "x")
	if got := r.NounReadingOrder(); !slices.Equal(got, []string{"pool", "cave"}) {
		t.Fatalf("after a description change: %q", got)
	}
}

func TestNounReadingOrder_AllocatesNothingOnceBuilt(t *testing.T) {
	r := &Room{Description: "Stalls and a cross.", Nouns: map[string]string{"the stalls": "x", "cross": "y"}}
	_ = r.NounReadingOrder()
	if n := testing.AllocsPerRun(50, func() { _ = r.NounReadingOrder(); _ = r.HiddenNounKeys() }); n != 0 {
		t.Fatalf("allocs = %v, want 0", n)
	}
}

func TestHiddenNounKeys_Sorted(t *testing.T) {
	r := &Room{HiddenNouns: map[string]HiddenNoun{"root-gap": {}, "cache": {}}}
	if got := r.HiddenNounKeys(); !slices.Equal(got, []string{"cache", "root-gap"}) {
		t.Fatalf("hidden = %q", got)
	}
}

func TestNounButtonText_WrittenLabelElseTheKeyWithoutItsArticle(t *testing.T) {
	r := &Room{NounLabels: map[string]string{"the banners": "ban- ners"}}
	for key, want := range map[string]string{"the banners": "ban- ners", "the gate": "gate", "cache": "cache"} {
		if got := r.NounButtonText(key); got != want {
			t.Errorf("NounButtonText(%q) = %q, want %q", key, got, want)
		}
	}
}
```

- [ ] **Step 2: Run to see them fail** (`go test ./internal/rooms/ -run 'NounReadingOrder|HiddenNounKeys|NounButtonText' -count=1`): undefined names.

- [ ] **Step 3: Add the fields** beside `HiddenNouns` in the `Room` struct:

```go
	NounLabels        map[string]string                 `yaml:"noun_labels,omitempty" instance:"skip"`  // A noun's or hidden noun's deck button text when its key minus "the/a/an" does not fit a cell on whole words (3n). A space is the line break: "ban- ners".
	nounOrder         *nounOrderCache                   // NounReadingOrder's cache; nil until read, dropped by SetNoun and DeleteNoun
	nounGen           uint64                            // bumped by SetNoun and DeleteNoun
```

- [ ] **Step 4: Write `noun_order.go`**

```go
package rooms

import (
	"sort"
	"strings"
)

// nounOrderCache is a room's noun reading order as computed from desc at
// generation gen. It is never changed once built, so a Room copy may share it.
type nounOrderCache struct {
	desc   string
	gen    uint64
	order  []string
	hidden []string
}

// NounReadingOrder is the room's noun keys, alias entries left out, in the
// order the noun finder places them in the room description, then those it
// does not place, alphabetically (3n: Look's long press lists them so). It
// is cached; SetNoun, DeleteNoun and a changed description rebuild it, so a
// read allocates nothing (the round build's cost guard).
func (r *Room) NounReadingOrder() []string { return r.nounCache().order }

// HiddenNounKeys is the room's hidden noun keys, sorted, cached with
// NounReadingOrder.
func (r *Room) HiddenNounKeys() []string { return r.nounCache().hidden }

func (r *Room) nounCache() *nounOrderCache {
	if c := r.nounOrder; c != nil && c.gen == r.nounGen && c.desc == r.Description {
		return c
	}
	c := &nounOrderCache{desc: r.Description, gen: r.nounGen}
	placed := map[string]bool{}
	for _, s := range FindNounSpans(r.Description, r.Nouns) {
		// An alias placed in the text places the noun it names.
		key := s.Key
		if v := r.Nouns[key]; strings.HasPrefix(v, `:`) {
			key = v[1:]
		}
		if v, ok := r.Nouns[key]; !ok || strings.HasPrefix(v, `:`) || placed[key] {
			continue
		}
		placed[key] = true
		c.order = append(c.order, key)
	}
	rest := []string{}
	for k, v := range r.Nouns {
		if !placed[k] && !strings.HasPrefix(v, `:`) {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	c.order = append(c.order, rest...)
	for k := range r.HiddenNouns {
		c.hidden = append(c.hidden, k)
	}
	sort.Strings(c.hidden)
	r.nounOrder = c
	return c
}

// NounButtonText is the deck's text for noun key: its written label
// (noun_labels), else the key without a leading "the", "a" or "an". The deck
// shortens it to the cell (buttons.ShortLabel); the guard in
// internal/guards/noun_label_guard_test.go holds that every shipped room's
// text fits on whole words.
func (r *Room) NounButtonText(key string) string {
	if l, ok := r.NounLabels[key]; ok && l != `` {
		return l
	}
	return StripNounArticle(key)
}

// SetNoun sets noun key's description, as the admin `room noun` command
// does. Every runtime change to Nouns goes through here or DeleteNoun, so
// the reading-order cache hears it (guard: internal/guards
// noun_highlight_guard_test.go).
func (r *Room) SetNoun(key, description string) {
	if r.Nouns == nil {
		r.Nouns = map[string]string{}
	}
	r.Nouns[key] = description
	r.nounGen++
}

// DeleteNoun removes noun key and reports whether it was there.
func (r *Room) DeleteNoun(key string) bool {
	if _, ok := r.Nouns[key]; !ok {
		return false
	}
	delete(r.Nouns, key)
	r.nounGen++
	return true
}
```

Add a case to the first test: `Nouns: {"floorboard": "x", "floor board": ":floorboard"}`
with text "a floor board creaks" gives the order `["floorboard"]` (the alias places its
target; the alias itself is never listed).

- [ ] **Step 5: Switch the admin command** (`admin.room.dispatcher.go:68-84`):

```go
	if len(args) > 2 {
		noun := args[1]
		description := strings.Join(args[2:], ` `)
		room.SetNoun(noun, description)
		...
	}

	if len(args) == 2 || (len(args) == 3 && len(args[2]) == 0) {
		if room.DeleteNoun(args[1]) {
			user.SendText(messaging.CategoryAdmin, `Noun deleted.`)
		} else {
			user.SendText(messaging.CategoryAdmin, `Noun not found.`)
		}
		return true, nil
	}
```

- [ ] **Step 6: Run** `go test ./internal/rooms/ ./internal/guards/ ./internal/usercommands/ -run 'Noun|Admin' -count=1`. Expected: PASS, Task 4's guard included. `go vet ./internal/rooms/` clean (no lock copied: the cache is a plain pointer).

- [ ] **Step 7: Commit** Task 4 and Task 5 files together: `feat(rooms): noun labels, cached reading order, one noun writer; guards (#779 3n)`.

## Task 6: Nouns in Look's long press

**Files:**
- Modify: `internal/usercommands/touch_targets.go` (`candidate` 115, `holdsCheck` consts and `holds()`, `eachCandidate`'s `tkLookable` case 787, `targetItem` 952, `tkLookable`'s comment 67)
- Modify: `internal/usercommands/touch_interact.go:155-173` (comments only)
- Test: `internal/usercommands/touch_nouns_test.go` (create)
- Modify: `internal/usercommands/touch_interact_guard_test.go` (a scene)
- Modify: `internal/usercommands/testdata/touch_deck_golden.txt` (regenerated)

- [ ] **Step 1: Write the failing tests**

```go
package usercommands

import (
	"slices"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
)

// nounRoom gives the test room the Market Square's nouns and one hidden
// noun, restored when t ends.
func nounRoom(t *testing.T) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	desc, nouns, hidden, labels := room.Description, room.Nouns, room.HiddenNouns, room.NounLabels
	room.Description = "Stalls ring the old market cross, and a low well-trough catches water."
	room.Nouns = map[string]string{"the market cross": "A cross.", "the stalls": "Stalls.", "the well trough": "A trough.", "the feuding farmers": "Two farmers."}
	room.HiddenNouns = map[string]rooms.HiddenNoun{"loose stone": {Description: "A stone.", HiddenDescription: "You find a loose stone."}}
	room.NounLabels = map[string]string{"the feuding farmers": "farm- ers"}
	t.Cleanup(func() { room.Description, room.Nouns, room.HiddenNouns, room.NounLabels = desc, nouns, hidden, labels })
	return user, room
}

func lookLevelItems(t *testing.T, user *users.UserRecord, room *rooms.Room) []buttons.Item {
	t.Helper()
	buttons.Forget(user.UserId)
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	lv, ok := buttons.BuildLevel(ctx, []string{`look`})
	if !ok {
		t.Fatalf("Look's level does not apply")
	}
	return lv.Items
}

func TestNouns_LookListsThemInReadingOrderAfterThePeople(t *testing.T) {
	user, room := nounRoom(t)
	items := lookLevelItems(t, user, room)
	var lines []string
	for _, it := range items {
		lines = append(lines, it.Line)
	}
	want := []string{"look the stalls", "look the market cross", "look the well trough", "look the feuding farmers"}
	if got := lines[len(lines)-len(want):]; !slices.Equal(got, want) {
		t.Fatalf("lines end %q, want %q (all: %q)", got, want, lines)
	}
	// people and things first: the room's creature (mob 100) leads
	if lines[0] != "look #100" {
		t.Errorf("first line %q, want the creature", lines[0])
	}
}

func TestNouns_LabelsAriasAndKeys(t *testing.T) {
	user, room := nounRoom(t)
	for _, it := range lookLevelItems(t, user, room) {
		switch it.Line {
		case "look the feuding farmers":
			if it.Label != "farm-\ners" || it.Aria != "Look at the feuding farmers" || it.Key != "noun:the feuding farmers" {
				t.Errorf("farmers item = %+v", it)
			}
		case "look the market cross":
			if it.Label != "market\ncross" || it.Aria != "Look at the market cross" {
				t.Errorf("cross item = %+v", it)
			}
		}
	}
}

func TestNouns_AHiddenNounJoinsOnceFound(t *testing.T) {
	user, room := nounRoom(t)
	has := func() bool {
		for _, it := range lookLevelItems(t, user, room) {
			if it.Line == "look loose stone" {
				return true
			}
		}
		return false
	}
	if has() {
		t.Fatal("listed before it is found")
	}
	user.Character.AddDiscovery(room.RoomId, "loose stone")
	if !has() {
		t.Fatal("not listed once found")
	}
}

func TestNouns_NoneInPitchDark(t *testing.T) {
	user, room := nounRoom(t)
	pitchDark(t, user, room)
	buttons.Forget(user.UserId)
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateOf(user), Deck: uprightDeck}
	if _, ok := buttons.BuildLevel(ctx, []string{`look`}); ok {
		t.Fatal("Look's level applies in pitch dark")
	}
}
```

Read before writing: the package's pitch-dark fixture (the 3d tests' "pitch dark" subtest in
`touch_attack_test.go` names it), how a level is built in tests (`grep -n "BuildLevel\|buildLevel" internal/usercommands/*_test.go | head`), and the label `ShortLabel` gives `"market cross"` at 6 (`"market\ncross"`). Use the real helper names.

- [ ] **Step 2: Run to see them fail**: `go test ./internal/usercommands/ -run TestNouns_ -count=1`. Expected: FAIL (no noun lines).

- [ ] **Step 3: Nouns as candidates.** In `candidate` add:

```go
	noun     bool                    // a room noun or found hidden noun (3n): ref is its key, name its button text, ariaName its key; its cell key is "noun:" + ref, made only when an item is (targetItem)
```

Add a press check:

```go
	holdsNoun                          // hasNoun(ref): the room still has the noun, or the found hidden noun
```

with, in `holds()`:

```go
	case holdsNoun:
		return hasNoun(c.ref)
```

and the builder beside `wornHolds`:

```go
// hasNoun is a noun item's press-time check: the player's room still has
// the noun, or the hidden noun and the player has found it, so a press after
// a room change or an admin `room noun` delete is stale.
func hasNoun(key string) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool {
		if _, ok := ctx.Room.Nouns[key]; ok {
			return true
		}
		_, hidden := ctx.Room.HiddenNouns[key]
		return hidden && ctx.User.Character.HasDiscovery(ctx.Room.RoomId, key)
	}
}
```

In `eachCandidate`'s `tkLookable` case, after the things loop:

```go
		// Then the room's nouns in reading order and the hidden nouns this
		// player has found (3n), as typed look reaches them: none when look
		// refuses (blind, pitch dark).
		if s.seen().Sight == messaging.SightNone {
			return
		}
		for _, key := range s.room.NounReadingOrder() {
			if !yield(candidate{ref: key, name: s.room.NounButtonText(key), ariaName: key, noun: true, check: holdsNoun}) {
				return
			}
		}
		for _, key := range s.room.HiddenNounKeys() {
			if !s.user.Character.HasDiscovery(s.room.RoomId, key) {
				continue
			}
			if !yield(candidate{ref: key, name: s.room.NounButtonText(key), ariaName: key, noun: true, check: holdsNoun}) {
				return
			}
		}
```

In `targetItem`'s key switch, before `default`:

```go
	case t.noun:
		key = `noun:` + t.ref
```

Update `tkLookable`'s comment: "figures by name, corpses at a shape, floor items, containers; then the room's nouns in reading order and found hidden nouns (3n), none when look refuses". Update `lookItem`'s comment in `touch_interact.go` (its mark now shows in nearly every room).

- [ ] **Step 4: Run** `go test ./internal/usercommands/ -run 'TestNouns_|TestTargets_|Touch' -count=1`. Expected: PASS except the golden (Step 6). `TestTargets_FaceCounts` must pass unchanged.

- [ ] **Step 5: A guard scene.** Add to `touchScenes`:

```go
	// 3n: a room of nouns and a found hidden noun; Look's long press lists
	// them and each noun's line runs as typed.
	{name: "a room of nouns", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		nounScene(t, u, r)
	}, succeed: []string{"look the market cross", "look the stalls", "look loose stone"}, offers: []string{"look the market cross", "look loose stone"}},
```

with `nounScene` doing `nounRoom`'s setup on the scene's room (and `AddDiscovery` for the
hidden noun), restored on cleanup.

- [ ] **Step 6: Regenerate the golden and read the diff**

Run: `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`, then `git diff --stat internal/usercommands/testdata/` and read the diff: only Look's levels change (noun items added where the scene's room has nouns; the new scene added). Any other change is a defect: stop and report.

- [ ] **Step 7: Shuffle the touch tests**: `go test ./internal/usercommands/ -run 'Touch|Targets|Nouns' -shuffle=on -count=1`. Expected: PASS.

- [ ] **Step 8: Commit** (`touch_targets.go`, `touch_interact.go`, `touch_nouns_test.go`, `touch_interact_guard_test.go`, the golden): `feat(touch): room nouns in Look's long press (#779 3n)`.

## Task 7: The cost guard covers a room of eleven nouns

**Files:**
- Modify: `modules/gmcp/gmcp.ButtonsCost_test.go` (`costCases` 273, a new sides function beside `costSides` 396)

- [ ] **Step 1: Add the case**

```go
	// 3n: the free top in a room of eleven nouns (the most any room has) and
	// a found hidden noun: Look's mark reads the list every round.
	"the free top in a room of eleven nouns": nounCostSides,
```

```go
func nounCostSides(t *testing.T) (check, build func()) {
	t.Helper()
	check, build = costSides(t)
	viewer, room := deckViewer(t, 60)
	desc, nouns, hidden := room.Description, room.Nouns, room.HiddenNouns
	room.Description = "Stalls ring the old market cross; a well-trough, banners, a dais, carvings, a hearth, sacks, vines, a slope and tracks."
	room.Nouns = map[string]string{}
	for _, k := range []string{"the stalls", "the market cross", "the well trough", "the banners", "the dais", "the carvings", "the hearth", "the sacks", "the vines", "the slope", "the tracks"} {
		room.Nouns[k] = "x"
	}
	room.HiddenNouns = map[string]rooms.HiddenNoun{"loose stone": {Description: "x"}}
	viewer.Character.AddDiscovery(room.RoomId, "loose stone")
	t.Cleanup(func() { room.Description, room.Nouns, room.HiddenNouns = desc, nouns, hidden })
	return check, build
}
```

Read `deckViewer` and `costSides` first: if `costSides` makes its own viewer and room, build
this case the way `costSides` does (same viewer, same room) and set the nouns before
`BuildTop` runs; do not make a second viewer.

- [ ] **Step 2: Run** `go test ./modules/gmcp/ -run TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck -count=1 -v`. Expected: PASS for every case; log the new case's allocs, bytes and ratio. The bound is never raised. If the new case fails, find the allocation on the round path (`go test -run ... -memprofile`) and remove it; the reading order and button text must already allocate nothing (Task 5).

- [ ] **Step 3: Seen red once.** Make `NounReadingOrder` skip the cache (`r.nounOrder = nil` before return) and confirm the case's allocations rise (and `TestNounReadingOrder_AllocatesNothingOnceBuilt` fails); restore.

- [ ] **Step 4: Commit**: `test(gmcp): the round build's cost in a room of eleven nouns (#779 3n)`.

## Task 8: Every noun button's line reaches its noun (spec N1)

**Files:**
- Create: `internal/usercommands/touch_noun_lines_world_test.go`

- [ ] **Step 1: Read what `look` tries before nouns**: `actions.ResolveLook` (`internal/actions/look.go`) and `floorItemNamedInFull` (`internal/usercommands/look.go:629`). List each match it makes on `lookAt` (exit names, creatures by name, gear, floor items named in full).

- [ ] **Step 2: Write the world test.** Load every room file under `_datafiles/world/dogmud/rooms` (unmarshal into `rooms.Room` as `internal/rooms/prose_wrap_test.go` reads a file). For each noun and hidden noun key, check the line `look <key>` against the things `look` tries first that a room file fixes: its exit names (including secret exits), its containers, and the names of the mobs and items its `spawninfo` places (look each up in the mob and item YAML by id). Use the same matching `ResolveLook` uses (call the exported matcher it calls where there is one; do not write a second matcher). Collect every collision as `room <id>: "look <key>" reaches <what>`.

- [ ] **Step 3: Run it.** If there are no collisions, the test passes and asserts none. If there are, the test fails listing them; stop and report the list to the controller. The controller brings it to the owner (spec N1: a new typed form of `look` is his call; a content rename is a zone-review item). Do not change `look`.

- [ ] **Step 4: Commit** the test (passing, or with the owner's ruling applied).

## Task 9: The noun label guard

**Files:**
- Create: `internal/guards/noun_label_guard_test.go`

- [ ] **Step 1: Write the guard**

```go
package guards

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"gopkg.in/yaml.v2"
)

// nounLabelCellChars is what every device reports a deck cell line holds
// (gomud.css --deck-label 12px, owner ruling 18).
const nounLabelCellChars = 6

// pendingZones are zone folders whose labels and text fixes have not landed
// yet (3n's writing pass, Task 12). The guard skips them and fails on one
// that has become clean, so the list only shrinks. Empty when 3n merges.
var pendingZones = map[string]bool{
	// filled in Step 2 with every zone folder that fails today
}

// fitsAsWritten reports whether text shows on a deck button exactly as
// written: ShortLabel breaks it only at its own spaces and cuts nothing.
func fitsAsWritten(text string) bool {
	short := buttons.ShortLabel(text, nounLabelCellChars)
	return !strings.Contains(short, `…`) && strings.ReplaceAll(short, "\n", " ") == strings.Join(strings.Fields(text), " ")
}

func TestNounLabels_EveryNounFitsAndIsNamed(t *testing.T) {
	root := filepath.Join(repoRoot(t), "_datafiles", "world", "dogmud", "rooms")
	zones, _ := os.ReadDir(root)
	for _, z := range zones {
		if !z.IsDir() {
			continue
		}
		problems := zoneNounProblems(t, filepath.Join(root, z.Name()))
		switch {
		case pendingZones[z.Name()] && len(problems) == 0:
			t.Errorf("zone %s is clean: remove it from pendingZones", z.Name())
		case !pendingZones[z.Name()]:
			for _, p := range problems {
				t.Error(p)
			}
		}
	}
}

func zoneNounProblems(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	files, _ := filepath.Glob(filepath.Join(dir, "*.yaml"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var r rooms.Room
		if err := yaml.Unmarshal(b, &r); err != nil {
			continue // not a room file; other guards own parse errors
		}
		shown := map[string]string{}
		// Nouns the finder places in the description, an alias counting for
		// the noun it names.
		placed := map[string]bool{}
		for _, s := range rooms.FindNounSpans(r.Description, r.Nouns) {
			key := s.Key
			if v := r.Nouns[key]; strings.HasPrefix(v, ":") {
				key = v[1:]
			}
			placed[key] = true
		}
		check := func(key string, hidden bool) {
			text := r.NounButtonText(key)
			if !fitsAsWritten(text) {
				out = append(out, fmt.Sprintf("room %d: %q shows %q, which does not fit two lines of %d on its own breaks: add or fix its noun_labels entry", r.RoomId, key, text, nounLabelCellChars))
			}
			if other, ok := shown[text]; ok {
				out = append(out, fmt.Sprintf("room %d: %q and %q both show %q", r.RoomId, other, key, text))
			}
			shown[text] = key
			if !hidden && !placed[key] {
				out = append(out, fmt.Sprintf("room %d: %q is not found in the room description, so it is never lit: name it in the text or rename it", r.RoomId, key))
			}
		}
		for key, v := range r.Nouns {
			if !strings.HasPrefix(v, ":") {
				check(key, false)
			}
		}
		for key := range r.HiddenNouns {
			check(key, true)
		}
		for key := range r.NounLabels {
			_, n := r.Nouns[key]
			_, h := r.HiddenNouns[key]
			if !n && !h {
				out = append(out, fmt.Sprintf("room %d: noun_labels key %q is not a noun or hidden noun here", r.RoomId, key))
			}
		}
		// One highlight in room text, and it means "you can look at this":
		// no hand tag in the description, noun text or idle messages.
		texts := append([]string{r.Description}, r.IdleMessages...)
		for _, v := range r.Nouns {
			texts = append(texts, v)
		}
		for _, s := range texts {
			if strings.Contains(s, `fg="itemname"`) {
				out = append(out, fmt.Sprintf("room %d: a hand-tagged item-name highlight in its text: remove the tag; the noun finder lights nouns, and a word worth lighting is made a noun", r.RoomId))
				break
			}
		}
	}
	return out
}
```

Use the package's root helper name, as in Task 4.

- [ ] **Step 2: Fill `pendingZones`.** Run the guard with the map empty, collect every zone it reports, and list them in the map, one per line, sorted. Run again: PASS.

- [ ] **Step 3: Seen red once.** Add `noun_labels: {the gate: "far too long a label"}` to a scratch copy of one room in a clean zone (if no zone is clean, take a test fixture directory under `t.TempDir()` with one room and call `zoneNounProblems` on it in a small extra test that stays: one room per rule, each expected problem asserted). Prefer the extra test: it pins each rule.

- [ ] **Step 4: Commit**: `test(guards): every room noun fits a deck cell and is named in its text (#779 3n)`.

## Task 10: The item-name tag conversion

**Files:**
- Create: `tools/noun_tag_convert/main.go`
- Modify: room files under `_datafiles/world/dogmud/rooms` (generated, then copied in)

- [ ] **Step 1: Write the tool.** It reads every room file as text (never YAML-remarshals it), finds the line ranges of the top-level `description:`, `nouns:` and `idlemessages:` blocks (a top-level key is a line matching `^[a-z_]+:`), removes each `<ansi fg="itemname">X</ansi>` inside those ranges leaving `X`, and writes each changed file to an output directory given as `-out` (the session scratchpad), mirroring the zone folders. It also writes `-report` (a TSV): zone, room id, field, the tagged text `X`, whether `rooms.FindNounSpans` on the converted text with that room's nouns places a noun over exactly that text (`noun`), over part of it (`partial`), or not at all (`not a noun`), and the sentence it sits in. For an idle message in a borrowed set (a room whose first idle line is a room id), report the word once for each room that borrows the set: it must be a noun in each. Tags in any other field are left alone.

- [ ] **Step 2: Run it** into the scratchpad, `cp` the converted files over the room files, and check: `grep -rc 'fg="itemname"' _datafiles/world/dogmud/rooms | awk -F: '{s+=$2} END {print s}'` prints the count of tags outside those three fields (expected 0; any other is listed and left alone), and `go test ./internal/rooms/ ./internal/guards/ -count=1` passes (the prose wrap test included).

- [ ] **Step 3: Keep the report** in the scratchpad for Task 12 (its `not a noun` and `partial` rows go to the review's section 4).

- [ ] **Step 4: Commit** the tool and the room files: `content(rooms): item-name tags in room text give way to the noun finder (#779 3n)`.

## Task 11: The measurements the review needs (spec N3, N4, N5)

**Files:**
- Create: `tools/noun_review_report/main.go`

- [ ] **Step 1: Write the report tool.** For every room file it writes, per zone, a TSV of:
  1. every noun with group (1 to 5 by rule A, as the spec's table defines them), rule A's text, `buttons.ShortLabel` of it at 6, and the clash flag;
  2. every noun the finder places only by its last-word fallback, with the word it lit and that word's sentence (N3);
  3. every noun the finder does not place at all (the guard's "not found" rows);
  4. from Task 10's report, the `not a noun` and `partial` tagged words, and each description whose last paragraph's sentences are all tagged-word sentences (N5 candidates).
  And one item-wide file: every item whose description gains a highlight under the finder that the old exact match did not give (N4), with the item id, noun and sentence.

- [ ] **Step 2: Run it** into the scratchpad. Report the counts per list to the controller.

- [ ] **Step 3: Commit** the tool: `tools: noun review report for 3n's writing pass (#779)`.

## Task 12: The writing pass, zone by zone

Controller-run, one subagent per zone (48 zones), Sonnet for drafting, the controller merging.
Each zone's subagent gets: the zone's report rows (Task 11), the spec's section 4 brief
(quoted in full in the dispatch), `docs/worldbuilding/noun-label-rulings.md` once it exists,
the `dogmud-player-copy` and `dogmud-authoring-content` skills, and the Edit/Write rule.

- [ ] **Step 1: Per zone, the drafter**
  - writes `noun_labels:` entries for every noun in groups 2 to 5 and every clash: break at syllables with a space after the hyphen ("chan- nels"); keep the head noun; add a modifier only where it fits and the head alone would mislead in that room; for a noun that cannot fit, a short plain word or an abbreviation, case by case, each flagged;
  - fixes each "not found" noun by naming it in the room text in plain player copy, or proposes a rename (new key, its words in the text, every quest `noun:` trigger, hidden noun `on:` and `:` alias moved with it; `grep -rn "noun: <old>" _datafiles/world/dogmud/quests` and `grep -rn "on: <old>" _datafiles/world/dogmud/rooms` find them);
  - flags each last-word fallback that lights the wrong word (N3) with a text fix;
  - makes each `not a noun` tagged word a noun of every room that shows it (owner 2026-12-07: the highlight means you can look at it), with a one or two sentence description in plain player copy; a `partial` word gets the text or key fix that makes the finder light the whole word; for each N5 paragraph, proposes cutting or keeping it;
  - removes the zone from `pendingZones`, runs `go test ./internal/guards/ ./internal/rooms/ ./internal/questengine/ -count=1`, and commits the zone: `content(<zone>): noun labels and text for the deck (#779 3n)`.
  - writes its review rows to the scratchpad as `<zone>.tsv`: section (1 breaks only, 2 word choice, 3 renames and text edits, 4 new nouns for tagged words), room, noun, rule A's text, the written text, its sentence, a flag column.

- [ ] **Step 2: After all zones,** the controller merges the rows into four tables, one per section, written untracked to the main checkout's `3n-review/` (`1-breaks.md`, `2-word-choice.md`, `3-renames-and-text.md`, `4-new-nouns.md`), each with its row count at the top, and opens them with `code "C:/Users/Calabe Davis/workspace/DOGMud" "<file>"`.

## Task 13: The owner's review (gate)

- [ ] **Step 1: Ask, per section, whole or sample** (one AskUserQuestion with the four sections, each naming its row count). For a sampled section, the controller draws the sample: at least two rows of each kind of case the section holds (short word, compound, possessive, plural, clash, abbreviation against plain word, rename), across zones, about 25 to 40 rows, written as `3n-review/<n>-sample.md`.
- [ ] **Step 2: Record the rulings.** The owner's answers and reasons go into `docs/worldbuilding/noun-label-rulings.md` as principles, each with its examples, quoted where he wrote words; add a line pointing to it in `.claude/skills/dogmud-authoring-content/SKILL.md` and an entry in `docs/README.md`.
- [ ] **Step 3: Re-apply.** One subagent per affected zone re-applies the rulings to its rows and lists each row the rulings leave open; only those come back to the owner, item by item. Apply his answers; guard and tests pass; commit per zone.
- [ ] **Step 4: Whole-read sections**: apply his marks directly.

## Task 14: Docs

- [ ] `internal/rooms/context.md`: the noun finder (`FindNounSpans`, `HighlightNouns`, `StripNounArticle`), `NounLabels`, `NounReadingOrder`, `HiddenNounKeys`, `NounButtonText`, `SetNoun`, `DeleteNoun`; that `highlightNouns` and `GetDescriptionFormatted` are gone; the one-highlighter guard.
- [ ] `internal/usercommands/context.md` "Targets: start here": `tkLookable` lists nouns and found hidden nouns; `holdsNoun`/`hasNoun`; the noun cell key.
- [ ] `.claude/skills/dogmud-authoring-content/SKILL.md`: a new noun must be named in its room text and fit a deck cell, else carry a `noun_labels:` entry (a space is the line break); point to the rulings file. Replace the `feedback_ansi_plural_inside_tag` paragraph's advice: room text (description, noun text, idle messages) is never hand-tagged; the finder lights nouns, a highlight means "you can look at this", and a word worth lighting is made a noun (owner 2026-12-07; the label guard enforces it).
- [ ] `docs/PATCH_NOTES.md`: a dated entry in player words: room text now highlights every noun you can look at; on a phone or tablet, hold Look to tap one.
- [ ] `docs/roadmaps/TOUCH_ARC_ROADMAP.md` row 3: add "3n room nouns on the deck and one noun highlighter (spec `2026-12-07-touch-room-nouns-design.md`)" after 3d (spec N6).
- [ ] `docs/README.md`: the plan, the tools, the rulings file.
- [ ] Run `python tools/context_md_audit.py` and fix what it names. Commit: `docs: 3n room nouns (#779)`.

## Task 15: Ship

- [ ] Gate: `go build ./...`, `go test ./... -count=1` (the usercommands package unshuffled; touch tests shuffled), `tools/lint.sh`, `gofmt -l .` empty.
- [ ] A local server on a private port from the worktree (dogmud-playtesting: kill only by PID), screenshots at phone width of: Market Square's text (typed client), Look's long press there, a room with a found hidden noun, a room with eleven nouns (two pages). Files land in the main checkout's root as `3n-*.png`.
- [ ] A punchlist for the owner and Malia, ordinary player steps only (real character creation, no admin): walk to the Market Square, read the highlights, hold Look, tap each noun; search for a hidden noun and find it in the list; a dark room shows no nouns. Written untracked to the main checkout root as `touch-3n-punchlist.md`.
- [ ] Push, open the PR with `gh pr create --repo pruuk/DOGMud` (body: what players get, the review counts, no closing keyword for #779), wait for green CI, run the hands-on device pass, then merge.

## Self-review against the spec

| Spec part | Task |
|---|---|
| One finder in `internal/rooms`, its rules, before the wrap | 1, 2 |
| Its callers: room text, noun text, item text, idle messages, reading order | 2, 3, 5 |
| No hand tag in room text; non-noun tagged words become nouns | 9, 10, 12 |
| `GetDescriptionFormatted` deleted; highlight guard | 2, 4 |
| Found hidden nouns unhighlighted in text | 5 (hidden keys only feed the deck) |
| Look's list: order, hidden once found, sight, line, aria, label, mark, selector home | 6 |
| `noun_labels:`, space as the break, guard rules, authoring skill line | 5, 9, 14 |
| Writing pass, renames with references, tag conversion | 10, 11, 12 |
| Review whole or by sample, rulings file, leftovers only | 13 |
| Tests: guard, finder table, golden, cost, hands-on | 1, 6, 7, 9, 15 |
| N1 line reach; N2 cost; N3 fallback list; N4 items; N5 tag-only sentences; N6 roadmap | 8; 7; 11; 11; 11; 14 |
