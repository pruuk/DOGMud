# Touch slice 3n: room nouns on the deck, one noun highlighter: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Room nouns join Look's long press with short labels that fit a deck cell; every
room, noun, item and idle text highlights its nouns through one finder that follows the
typed matcher's rules; and the typed noun matcher tries the whole phrase before single
words, so each noun button reaches its own noun.

**Architecture:** A noun finder in `internal/rooms` (`noun_find.go`) places each noun in a
text (article never lit, case ignored, hyphen as space, singular/plural, last word as
fallback, whole words, once per text, outside tag markup) and is the only highlighter. The
room description is lit before it is wrapped, with noun tags balanced per wrapped line.
`findNounIn` tries the whole phrase first and resolves shared words in a fixed order; `look`
reaches a found hidden noun named in full before a word of a visible noun. The room gains
`noun_labels:` and a reading order computed per call; 3d's selector lists nouns in Look's
rule (`tkLookable`). Content (labels, text fixes, the item-name tag conversion, new nouns)
lands zone by zone under a guard, reviewed by the owner whole or by sample.

**Tech Stack:** Go 1.25, YAML room files, `internal/buttons` labels, the 3d target selector.

**Spec:** `docs/superpowers/specs/2026-12-07-touch-room-nouns-design.md` (owner-approved
2026-12-07, revised after BAR round 1 with the owner's four calls). Issue #779; the
matcher's wider unification stays with #403.

---

## Starting point

- Plan 3d merged 2026-12-07 (`7cd8d645d`). Worktree: `git fetch origin && git worktree add
  C:/tmp/dogmud-touch-3n -b feature/touch-3n-room-nouns origin/master`. Name it in the
  day's handoff so the EOD sweep keeps it.
- Line numbers below were read on master `7cd8d645d`; re-read each before editing.
- Rules for every agent: edit with Edit/Write only (no `sed -i`, no `>` into tracked files,
  no Python writes); a generated file is written to the session scratchpad and `cp`'d in;
  `git add <paths>` by name; never stash; never `--no-verify`; no em or en dashes in prose
  or comments; every symbol a `context.md` names must exist.
- Gate before each commit: `go build ./...`, `gofmt -l` on touched files empty, the task's
  tests, and `go test ./internal/guards/ ./internal/narration/ -count=1` whenever room text
  rendering changes (their goldens render room screens). `tools/lint.sh` at the end of each
  task. `-race` runs on CI only (no gcc here).
- Between Task 2 and Task 11 the branch's room text can carry a noun tag inside an
  authored item-name tag (the old `>noun</ansi>` skip is gone and the tags are converted in
  Task 11). That state exists only on the branch; every commit still passes its tests.

## Facts verified against source (master `7cd8d645d`)

| Fact | Where |
|---|---|
| `Room.Nouns map[string]string`, `Room.HiddenNouns map[string]HiddenNoun`, `IdleMessages []string`, all `instance:"skip"` | `internal/rooms/rooms.go:121-122`, `129` |
| `HiddenNoun{Description, HiddenDescription, On}` | `internal/rooms/rooms.go:79-83` |
| `FindNoun` (2671): exact key, else hyphen-folded copy through `foldedNouns` (2650), then `findNounIn` (2686) | `internal/rooms/rooms.go` |
| `findNounIn`: registers each word of a multi-word key as an alias of the first key the map loop reaches (2688-2701); candidates are `util.SplitButRespectQuotes(noun)`, then each word, then the whole phrase LAST (2706-2716); then exact/plural per candidate, a substring fallback over multi-word keys (2747), a single-word fallback (2768); every loop ranges a map | `internal/rooms/rooms.go:2686-2786` |
| `FindHiddenNoun(search)`: exact key, else `util.FindMatchIn` over the keys | `internal/rooms/rooms.go:2606-2630` |
| `FindExitByName` 2834, `FindContainerByName` 2557 | `internal/rooms/rooms.go` |
| `NounNamedBy` (2798) resolves through `FindNoun`; quest `look_at`/`RoomNoun` use it | `internal/rooms/rooms.go:2788-2830`; `internal/usercommands/usercommands.go:396,549,611`; `read.go:62` |
| `util.NounNumberVariants(word)`, `util.NounHyphenFold(s)` | `internal/util/nounnumber.go:18`, `45` |
| `util.FindMatchIn` returns `(match, closeMatch)` | `internal/util/util.go:434` |
| `GetDetails(r *Room, user *users.UserRecord, tinymap ...[]string) RoomTemplateDetails` (package function) | `internal/rooms/roomdetails.go:62` |
| `GetDetails` takes `nouns := r.Nouns` (129) and calls `wrapDescriptionParts(descParts, width, nouns)` at 141 (minimap above), 146 (minimap beside: map glyphs appended to each line, 150-153), 160 (no map) | `internal/rooms/roomdetails.go` |
| `wrapDescriptionParts` (626): `util.SplitString` per part, `highlightNouns` per line, `colorpatterns.ApplyColorPattern` per line | `internal/rooms/roomdetails.go:626-633` |
| `highlightNouns` (643-720) exact, case-sensitive, no word boundary, per line; `sort` is imported only for it (667, 707) | `internal/rooms/roomdetails.go` |
| `ApplyColors` shields only complete `<ansi ...>...</ansi>` pairs; a tag split across lines is coloured rune by rune | `internal/colorpatterns/colorpatterns.go:79` |
| `util.SplitString` treats tags as zero width; it does not close or reopen tags at line ends | `internal/util/util.go:256` |
| `Room.GetDescriptionFormatted` has no production caller; tests `rooms_test.go:1421-1440`, `2149-2160`, `roomdetails_wrap_width_test.go:40-52` | `internal/rooms/rooms.go:2162-2173` |
| `internal/mapper/context.md:181` names `rooms.highlightNouns` | |
| Look: `trimLookFiller` drops a leading `at `/`inside `/`in ` then `the ` (35-46); `ResolveLook` (63); gear by touch; `FindItemNoun` exact (360); floor item named in full (436, `floorItemNamedInFull` 629); room noun (444); found hidden noun only when no room noun (446-451) | `internal/usercommands/look.go` |
| Noun header `You look at the <noun>:` (459), room nouns lit in the noun's text (474-477), emote `is examining the <noun>` (480-481); the mob look's emote | `internal/usercommands/look.go`; `internal/mobcommands/look.go:102-105` |
| Item nouns lit in an item's text with `strings.Replace(..., 1)` | `internal/usercommands/look.go:396-397`; `ItemSpec.Nouns map[string]string` `internal/items/itemspec.go:276` |
| Idle messages: chosen in `NewRound_UserRoundTick.go:173-215` (room set, else zone's; a first line holding a room id borrows that room's set); sent by `sendRoomIdleLine(room, msg, singleLine)`, which keys the ambient line on `msg` and sends with `sendVisualRoomText` | `internal/hooks/NewRound_RoomIdle.go:27-43`; test `internal/hooks/room_idle_ambient_test.go` |
| `Visible.Sight == messaging.SightNone` exactly when look refuses (blind or dark) | `internal/actions/visible_here.go:89-93`; `internal/actions/look.go:85-101` |
| `Character.HasDiscovery(roomId, key)` is a `slices.Contains` | `internal/characters/character.go:711-716` |
| Interact's face reads nothing (31-36); Look is a row of Interact's level (`interactActions`, 80); `lookItem` reads `selectFor(ruleLook)` on each build of that level (160-166); `lookLevel` (171-173). No per-round build reads Look | `internal/usercommands/touch_interact.go` |
| 3d selector: `tkLookable` (67), `candidate` (115), `holdsCheck` and `holds()`, `ruleLook` (219), `seen()` (450), `eachCandidate` (670; `tkLookable` case 787), `targetLabel` (939), `targetItem` (952), `selPickItems` (983), `selPickLevel` (1035); containers named `messaging.CapitalizeStart(th.Ref)` (747) | `internal/usercommands/touch_targets.go` |
| `Item.Label` is the raw text; `buildLevel` shortens labels with `ShortLabel` through `distinctLabels` and numbers clashes " #N" | `internal/buttons/level.go:116`, `150`; `internal/buttons/label.go:38`, `76-81` |
| `ShortLabel("ban- ners", 6) == "ban-\nners"`, `ShortLabel("ban-ners", 6) == "ban-n-\ners"`, `ShortLabel("market cross", 6) == "market\ncross"` | probes 2026-12-07 |
| Every device reports `cellChars` 6 (`--deck-label: 12px`, owner ruling 18) | `_datafiles/html/public/static/css/gomud.css:171` |
| Test helpers: `interactCtx(user, room)`, `interactItems(t, user, room, path...)` (map by key), `keysOf` | `internal/usercommands/touch_interact_test.go:26-45` |
| `setLamp(t, user, room, lamp, want)`; pitch dark is `setLamp(t, user, room, 0, messaging.SightNone)` | `internal/usercommands/touch_interact_guard_test.go:990-998` |
| The seeded test room lists Bobrick (`@2`) then mob `#100` first in Look's list | BAR round 1 probe |
| Look tests: `events.DrainQueuedMessagesForTest(user.UserId)`, `Look(rest, user, room, 0)`, drain again | `internal/usercommands/look_item_noun_test.go:47-53` |
| `touchScenes` (`touchScene{name, setup, succeed, offers, sr}`) | `internal/usercommands/touch_interact_guard_test.go:34-48`; golden `TestTouchDeck_Golden` (`touch_deck_golden_test.go:382`), `UPDATE_TOUCH_GOLDEN=1` |
| `internal/guards` has `repoRoot(t testing.TB)` and may import `rooms` and `buttons` | BAR round 1 |
| 1,356 YAML files under `rooms/`: 1,308 rooms, 48 `zone-config.yaml` | `ls` |
| Item-name tags: 1,530 `fg="itemname"` (description 1,391, idle 137, nouns 2); 1,499 with the whole open tag on one line; 31 with `<ansi` and `fg="itemname">` on different lines (e.g. `new_plymouth_docks/5506.yaml:16-17`); 47 whose tagged text runs onto the next line | grep and BAR round 1 probe |
| 130 of the 137 idle tags name a noun `look` reaches; 7 do not (5201 pot, 5216 song, 5245 tongs, 5247 forge, 5265 bottles, 5282 grass, 4105 bell) | probe 2026-12-07 |
| 63 noun keys whose first typed word is another noun, or a word of another noun, in the same room (e.g. 4023 "hearth marks"/"hearth"; 5440 "market cross"/"market stalls"; 4161 hidden "root-gap" against "root tangle") | BAR round 1 probe |
| Runtime writers of `Room.Nouns`: admin `room noun` (`admin.room.dispatcher.go:72`, `83`); the web builder (`modules/gmcp/gmcp.Build.go:722`, whole map); `prose_wrap.go:165` | grep |

## Decisions taken without asking (this plan)

| Decision | Why | If wrong |
|---|---|---|
| No cache: `NounReadingOrder` computes per call | No per-round build reads Look (facts table); runtime writers replace `Nouns` wholesale, which a cache would have to hear | Add a cache if Task 8's measurement shows the Interact level too slow |
| A noun tag split by the wrap is closed at the line's end and reopened on the next line | `ApplyColors` shields only whole tags and the minimap is appended per line | None found |
| A found hidden noun named in full wins over a word of a visible noun (`Room.FindLookNoun`) | The whole-phrase-first ruling applied to the found hidden noun the deck lists: "root-gap" must reach "root-gap", not "root tangle" | Keep hidden nouns after every visible match; the deck would omit them |
| Shared words resolve to the key sorted first | Owner ruling: "whole phrase first" keeps single words; their map-order randomness must go for the guard to pin anything | Another fixed order (shortest key first) |
| The mob look's "is examining the X" gets the same article fix | One emote text for players and mobs | Leave the mob emote |
| Review tables are written untracked to the main checkout's `3n-review/` and opened from there | The owner never opens worktree folders; tables are throwaway | Commit them under `docs/` |
| The label guard carries a shrinking `pendingZones` list, edited only by the controller | 1,072 labels land zone by zone; parallel zone agents would collide on one list | None |
| Rename sweeps grep the old word across `quests/`, `dialogue/`, `conversations/`, `templates/` and help, not only `noun:`/`on:` | Quest hints and help text tell players what to look at (`TestQuest28_LookLessonIsAHighlightedNoun`) | None |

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
		{"the article is never lit", "Walk past the stalls.", map[string]string{"the stalls": "x"}, "Walk past the " + tag("stalls") + "."},
		{"hyphen matches space", "a low well-trough catches", map[string]string{"the well trough": "x"}, "a low " + tag("well-trough") + " catches"},
		{"space matches hyphen", "the nave lamps glow", map[string]string{"nave-lamps": "x"}, "the " + tag("nave lamps") + " glow"},
		{"plural of the key", "two old barrels", map[string]string{"barrel": "x"}, "two old " + tag("barrels")},
		{"singular of the key", "one barrel", map[string]string{"barrels": "x"}, "one " + tag("barrel")},
		{"last word fallback", "two grizzled farmers argue", map[string]string{"the feuding farmers": "x"}, "two grizzled " + tag("farmers") + " argue"},
		{"full form beats fallback", "the old market cross and a cross", map[string]string{"the market cross": "x"}, "the old " + tag("market cross") + " and a cross"},
		{"whole words only", "you cannot afford it", map[string]string{"ford": "x"}, "you cannot afford it"},
		{"longest first", "Still deep water here, and water.", map[string]string{"water": "", "deep water": ""}, "Still " + tag("deep water") + " here, and " + tag("water") + "."},
		{"lit once per text", "a stone, a stone", map[string]string{"stone": "x"}, "a " + tag("stone") + ", a stone"},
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

- [ ] **Step 2: Run to see it fail**

Run: `go test ./internal/rooms/ -run 'TestHighlightNouns_FindsNounsAsTheMatcherDoes|TestNounSpans|TestStripNounArticle' -count=1`
Expected: FAIL, `undefined: HighlightNouns` (and the other two).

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
// key without its leading article (the article is never lit, spec 3n
// section 1) and its last word's singular and plural spellings
// (util.NounNumberVariants), then, for a key of more than one word, its last
// word alone and that word's spellings. The typed matcher accepts each of
// these for the key, so what is lit is what `look` reaches.
func nounForms(key string) []nounForm {
	whole := util.NounHyphenFold(strings.ToLower(strings.TrimSpace(StripNounArticle(strings.TrimSpace(key)))))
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
	add(whole, 0)
	for _, v := range util.NounNumberVariants(whole) {
		add(v, 1)
	}
	if words := strings.Fields(whole); len(words) > 1 {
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
func foldForSearch(text string) string {
	b := []byte(text)
	for i, c := range b {
		switch {
		case c >= 'A' && c <= 'Z':
			b[i] = c + ('a' - 'A')
		case c == '-':
			b[i] = ' '
		}
	}
	return string(b)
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
			idx := strings.Index(low[from:], f.form)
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
// noun colour, as the text spells it: each noun once, at its first mention.
// It is the game's one noun highlighter: the room description, a room
// noun's own text, an item's text and a room's idle messages all use it.
func HighlightNouns(text string, nouns map[string]string) string {
	spans := FindNounSpans(text, nouns)
	if len(spans) == 0 {
		return text
	}
	var b strings.Builder
	last := 0
	for _, s := range spans {
		b.WriteString(text[last:s.Start])
		b.WriteString(nounTagOpen)
		b.WriteString(text[s.Start:s.End])
		b.WriteString(nounTagClose)
		last = s.End
	}
	b.WriteString(text[last:])
	return b.String()
}

// The noun tag HighlightNouns writes and BalanceNounTags repairs.
const (
	nounTagOpen  = `<ansi fg="noun">`
	nounTagClose = `</ansi>`
)
```

- [ ] **Step 4: Run the tests**

Run: `go test ./internal/rooms/ -run 'TestHighlightNouns_FindsNounsAsTheMatcherDoes|TestNounSpans|TestStripNounArticle' -count=1`
Expected: PASS. Then break one rule at a time (drop the boundary check; search the key with its article; drop the hyphen fold; sort shortest first) and see the matching case fail each time; restore. Report the four.

- [ ] **Step 5: Commit**

```bash
git add internal/rooms/noun_find.go internal/rooms/noun_find_test.go
git commit -F - <<'EOF'
feat(rooms): one noun finder with the typed matcher's rules (#779 3n)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

## Task 2: Room text lit before the wrap, tags balanced per line

**Files:**
- Modify: `internal/rooms/noun_find.go` (add `BalanceNounTags`)
- Modify: `internal/rooms/roomdetails.go` (`wrapDescriptionParts` 618-633; delete `highlightNouns` and its doc comment 635-720; drop the `sort` import if nothing else uses it)
- Modify: `internal/rooms/rooms.go` (delete `GetDescriptionFormatted` 2162-2173)
- Modify: `internal/rooms/roomdetails_noun_highlight_test.go` (drop `TestHighlightNouns_LongerNounFirst`, covered by Task 1)
- Modify: `internal/rooms/rooms_test.go` (delete the two `GetDescriptionFormatted` tests, 1421-1440 and 2149-2160)
- Modify: `internal/rooms/roomdetails_wrap_width_test.go` (its width test 40-52 moves onto `GetDetails`)
- Modify: `internal/mapper/context.md:181` (it names `rooms.highlightNouns`)

- [ ] **Step 1: Write the failing tests** in `roomdetails_noun_highlight_test.go` (add `"github.com/GoMudEngine/GoMud/internal/util"` to its imports):

```go
// Every line of a lit description holds whole noun tags: a noun the wrap
// splits is closed at the line's end and reopened on the next (3n).
func assertBalancedNounTags(t *testing.T, desc string) {
	t.Helper()
	for line := range strings.SplitSeq(desc, "\n") {
		if o, c := strings.Count(line, `<ansi fg="noun">`), strings.Count(line, `</ansi>`); o > c {
			t.Errorf("unbalanced noun tag on line %q", line)
		}
		if tagInsideTag.MatchString(line) {
			t.Errorf("tag inside a tag on line %q", line)
		}
	}
}

func TestGetDetails_ANounAcrossTheWrapIsLitOnBothLines(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Description = strings.Repeat("x ", 36) + "the market cross stands here."
	r.Nouns = map[string]string{"the market cross": "A cross."}
	desc := GetDetails(r, viewer).Description
	if !strings.Contains(desc, `<ansi fg="noun">market`) || !strings.Contains(desc, `<ansi fg="noun">cross</ansi>`) {
		t.Fatalf("the noun across the wrap is not lit on both lines: %q", desc)
	}
	if strings.Contains(desc, `<ansi fg="noun">the`) {
		t.Errorf("the article is lit: %q", desc)
	}
	assertBalancedNounTags(t, desc)
	for line := range strings.SplitSeq(desc, "\n") {
		if util.VisibleWidth(line) > viewer.WrapWidth() {
			t.Errorf("line over the wrap width: %q", line)
		}
	}
}

func TestGetDetails_KeysWithArticlesAndHyphensAreLit(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Description = "Stalls ring the square, and a low well-trough catches water."
	r.Nouns = map[string]string{"the stalls": "x", "the well trough": "y"}
	desc := GetDetails(r, viewer).Description
	for _, want := range []string{`<ansi fg="noun">Stalls</ansi>`, `<ansi fg="noun">well-trough</ansi>`} {
		if !strings.Contains(desc, want) {
			t.Errorf("missing %s in %q", want, desc)
		}
	}
}

func TestGetDetails_ANounAcrossTheWrapBesideAndAboveTheMinimap(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Description = strings.Repeat("x ", 33) + "the market cross stands here."
	r.Nouns = map[string]string{"the market cross": "A cross."}
	row := mapTile("deep-water", "~") + mapTile("cave", "C") + mapTile("deep-water", "~")
	assertBalancedNounTags(t, GetDetails(r, viewer, []string{row, row, row}).Description)
	// The minimap above the text: a viewer at or under minimapAboveWidth.
	narrowViewer(t, viewer)
	assertBalancedNounTags(t, GetDetails(r, viewer, []string{row, row, row}).Description)
}

func TestGetDetails_ANounAcrossTheWrapInAColouredModifierStaysWhole(t *testing.T) {
	r, viewer := nounHighlightRoom(t)
	r.Nouns = map[string]string{"the market cross": "A cross."}
	desc := descriptionUnderColouredModifier(t, r, viewer, strings.Repeat("y ", 36)+"the market cross.")
	assertBalancedNounTags(t, desc)
	if !strings.Contains(desc, `<ansi fg="noun">market`) {
		t.Fatalf("missing noun tag: %q", desc)
	}
}
```

`mapTile` and `tagInsideTag` exist in this file. Write `narrowViewer` (set the viewer's wrap width to `minimapAboveWidth` or less, as `roomdetails_wrap_width_test.go` sets a width) and `descriptionUnderColouredModifier` (the setup `TestGetDetails_NounsHighlightInsideAColouredModifier` does, pulled into a helper that both tests use). Move `TestGetDescriptionFormatted_UsesTheWidthItIsGiven`'s check onto `GetDetails` at widths 40 and 72.

- [ ] **Step 2: Run to see them fail**

Run: `go test ./internal/rooms/ -run 'TestGetDetails_ANoun|TestGetDetails_KeysWith' -count=1`
Expected: FAIL (no tag on "Stalls"; unbalanced or missing tags across the wrap).

- [ ] **Step 3: Add `BalanceNounTags`** to `noun_find.go`:

```go
// BalanceNounTags closes a noun tag the wrap left open at a line's end and
// reopens it at the next line's start, so every line holds whole tags: the
// colour wrapper shields only whole tags (colorpatterns.ApplyColors) and the
// minimap is appended to each line beside the text. A noun span never holds
// "<" (FindNounSpans skips markup), so the first close after an open is its
// own.
func BalanceNounTags(lines []string) []string {
	carry := false
	for i, l := range lines {
		if carry {
			l = nounTagOpen + l
		}
		o := strings.LastIndex(l, nounTagOpen)
		carry = o >= 0 && !strings.Contains(l[o+len(nounTagOpen):], nounTagClose)
		if carry {
			l += nounTagClose
		}
		lines[i] = l
	}
	return lines
}
```

Add a table test for it beside Task 1's: a tag opened on line 1 and closed on line 3 gives three balanced lines; lines with no tag are unchanged.

- [ ] **Step 4: Light before the wrap**

```go
// wrapDescriptionParts lights each part's nouns on its unwrapped text
// (HighlightNouns, the one highlighter), wraps it (util.SplitString treats
// tags as zero width), balances any noun tag the wrap split
// (BalanceNounTags), then colours each line. ApplyColorPattern leaves whole
// noun tags alone, so a noun keeps its highlight in the description and in
// any modifier, coloured or not (#455).
func wrapDescriptionParts(parts []descriptionPart, width int, nouns map[string]string) []string {
	var lines []string
	for _, p := range parts {
		for _, line := range BalanceNounTags(util.SplitString(HighlightNouns(p.text, nouns), width)) {
			lines = append(lines, colorpatterns.ApplyColorPattern(line, p.colorPattern))
		}
	}
	return lines
}
```

Delete `highlightNouns`, `GetDescriptionFormatted` and the tests named above; fix `internal/mapper/context.md:181` to name `rooms.HighlightNouns` (lit on the unwrapped text, tags balanced per line, before the minimap joins).

- [ ] **Step 5: Run**

Run: `go test ./internal/rooms/ ./internal/mapper/ ./internal/guards/ ./internal/narration/ -count=1`
Expected: PASS. If a golden under `internal/guards/testdata` or the narration snapshot changes, regenerate it only after reading the diff: the only allowed changes are noun tags (more nouns lit, the article no longer lit, a split noun tagged on both lines). Anything else: stop and report.

- [ ] **Step 6: Commit** (every file above): `feat(rooms): room text lights nouns through the finder before the wrap (#779 3n)`.

## Task 3: Noun, item and idle text through the finder; "the the"

**Files:**
- Modify: `internal/usercommands/look.go` (396-398 item text; 459 header; 474-478 noun text; 480-481 emote)
- Modify: `internal/mobcommands/look.go:102-105` (emote)
- Modify: `internal/hooks/NewRound_RoomIdle.go:27-43`
- Test: `internal/usercommands/look_noun_highlight_test.go` (create); `internal/hooks/room_idle_ambient_test.go`

- [ ] **Step 1: Write the failing tests**

```go
package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/stretchr/testify/require"
)

func lookOutput(t *testing.T, user *users.UserRecord, room *rooms.Room, rest string) string {
	t.Helper()
	events.DrainQueuedMessagesForTest(user.UserId)
	handled, err := Look(rest, user, room, 0)
	require.True(t, handled)
	require.NoError(t, err)
	return strings.Join(events.DrainQueuedMessagesForTest(user.UserId), "\n")
}

// Looking at a room noun lights the room's other nouns in its text by the
// finder's rules, and names the noun once with its article (3n).
func TestLook_ANounsTextLightsOtherNounsAndNamesItOnce(t *testing.T) {
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	old := room.Nouns
	room.Nouns = map[string]string{"the market cross": "Water runs from the well-trough at its foot.", "the well trough": "A trough."}
	t.Cleanup(func() { room.Nouns = old })
	out := lookOutput(t, user, room, "the market cross")
	require.Contains(t, out, `<ansi fg="noun">well-trough</ansi>`)
	require.Contains(t, out, `You look at the <ansi fg="noun">market cross</ansi>:`)
	require.NotContains(t, out, `the the`)
}
```

Add `users` and `rooms` imports. Add the item case (an item spec with `Nouns: {"the hood": ...}` whose description says "Hood": lit), following `look_item_noun_test.go`'s fixture. For the emote, follow how the package's tests read what the room hears (grep `SendTextVisualHidingNames` in `internal/usercommands/*_test.go` for a capture), and assert "is examining the <ansi fg=\"noun\">market cross</ansi>." with no "the the". In `room_idle_ambient_test.go` add: a room with `Nouns: {"the notice board": "x"}` sending "Wind rattles the notice-board." delivers `<ansi fg="noun">notice-board</ansi>` and leaves the ambient key on the raw text (read the file for how it captures a send).

- [ ] **Step 2: Run to see them fail**: `go test ./internal/usercommands/ ./internal/hooks/ -run 'TestLook_ANounsText|TestLook_AnItemsText|Idle' -count=1`.

- [ ] **Step 3: Change the code**

`look.go:396-398`:

```go
		itemDesc := rooms.HighlightNouns(lookItem.LongDescriptionFor(user.UserId), lookItem.GetSpec().Nouns)
```

`look.go:459`:

```go
			fmt.Sprintf(`You look at the <ansi fg="noun">%s</ansi>:`, rooms.StripNounArticle(foundNoun)),
```

`look.go:474-478`:

```go
			if renderNouns && len(room.Nouns) > 0 {
				foundDesc = rooms.HighlightNouns(foundDesc, room.Nouns)
			}
```

`look.go:480-481` and `mobcommands/look.go:105`: the same `rooms.StripNounArticle(foundNoun)` in the "is examining the" line.

`NewRound_RoomIdle.go:39`:

```go
	// Idle text is room text: lit by the one finder with the nouns of the
	// room that shows it (a borrowed set included), so a lit word is one the
	// player can look at here (3n). The ambient key stays the authored text.
	sendVisualRoomText(room, messaging.CategoryRoomIdle, rooms.HighlightNouns(msg, room.Nouns), plan.Exclude...)
```

Keep each comment above the changed lines, reworded to name the one finder.

- [ ] **Step 4: Run** the tests above and `go test ./internal/usercommands/ -run Look -count=1`, `go test ./internal/hooks/ ./internal/mobcommands/ -count=1`. Expected: PASS.

- [ ] **Step 5: Commit**: `feat: noun, item and idle text light nouns through the finder; one article (#779 3n)`.

## Task 4: The typed matcher tries the whole phrase first

**Files:**
- Modify: `internal/rooms/rooms.go` (`findNounIn` 2686-2786; a new `FindLookNoun` beside `FindNoun`)
- Modify: `internal/usercommands/look.go:444-451`
- Test: `internal/rooms/noun_whole_phrase_test.go` (create)

- [ ] **Step 1: Write the failing tests**

```go
package rooms

import "testing"

func TestFindNoun_TheWholePhraseWinsOverAWord(t *testing.T) {
	r := &Room{Nouns: map[string]string{"hearth": "a", "hearth marks": "b", "market cross": "c", "market stalls": "d", "the old well": "e"}}
	for typed, want := range map[string]string{
		"hearth marks":  "hearth marks",
		"hearth":        "hearth",
		"market stalls": "market stalls",
		"market cross":  "market cross",
		"old well":      "the old well", // the key with its article, typed without
		"hearth-marks":  "hearth marks",
	} {
		for range 30 { // past Go's map order
			if got, _ := r.FindNoun(typed); got != want {
				t.Fatalf("FindNoun(%q) = %q, want %q", typed, got, want)
			}
		}
	}
}

func TestFindNoun_ASharedWordResolvesTheSameEveryTime(t *testing.T) {
	r := &Room{Nouns: map[string]string{"market cross": "c", "market stalls": "d"}}
	first, _ := r.FindNoun("market")
	for range 50 {
		if got, _ := r.FindNoun("market"); got != first {
			t.Fatalf("FindNoun(market) = %q then %q", first, got)
		}
	}
	if first != "market cross" {
		t.Errorf("a shared word resolves to %q, want the key sorted first", first)
	}
}

func TestFindLookNoun_AFoundHiddenNounNamedInFullBeatsAWord(t *testing.T) {
	r := &Room{
		Nouns:       map[string]string{"root tangle": "a"},
		HiddenNouns: map[string]HiddenNoun{"root-gap": {Description: "b"}},
	}
	found := func(k string) bool { return k == "root-gap" }
	for range 30 {
		if key, _, hidden := r.FindLookNoun("root-gap", found); key != "root-gap" || !hidden {
			t.Fatalf("FindLookNoun(root-gap) = %q hidden=%v", key, hidden)
		}
	}
	if key, _, _ := r.FindLookNoun("root-gap", func(string) bool { return false }); key != "root tangle" {
		t.Errorf("before it is found, %q", key)
	}
}
```

- [ ] **Step 2: Run to see them fail**: `go test ./internal/rooms/ -run 'TestFindNoun_TheWhole|TestFindNoun_ASharedWord|TestFindLookNoun' -count=1`.

- [ ] **Step 3: Change `findNounIn`**

- Build the word aliases from the keys in sorted order (`slices.Sorted(maps.Keys(nouns))`), so a shared word belongs to the key sorted first, every time.
- Before the candidate list, try the whole phrase:

```go
	// The whole typed phrase first (3n; owner 2026-12-07, "#1 for now"): a
	// phrase of more than one word that is a key, with or without a leading
	// article, or a singular/plural spelling of one, wins before any single
	// word is tried. The wider unification of the game's matchers is #403.
	if whole := strings.ToLower(strings.TrimSpace(noun)); strings.Contains(whole, ` `) && !strings.ContainsAny(whole, `"'`) {
		for _, cand := range wholePhraseForms(whole) {
			if key, desc, ok := resolveNounName(roomNouns, cand); ok {
				return key, desc
			}
		}
	}
```

- Pull the repeated "direct match or single-level alias" block into `resolveNounName(roomNouns map[string]string, name string) (key, desc string, ok bool)` and use it in the word loop too.
- `wholePhraseForms(p)` is `p`, `StripNounArticle(p)`, and "the "/"a "/"an " + `StripNounArticle(p)`, each followed by its `util.NounNumberVariants`.
- Range the two fallback loops (2747, 2768) over the sorted keys too.

- [ ] **Step 4: `FindLookNoun`** beside `FindNoun`:

```go
// FindLookNoun is what `look <phrase>` reaches among the room's nouns and
// the hidden nouns found says the looker has found: a key named in full
// (FindNoun's whole-phrase forms) of either kind first, then FindNoun's
// word matching over the visible nouns, then FindHiddenNoun over the found
// ones. hidden reports a hidden noun. The deck lists found hidden nouns by
// key (3n), so the key must reach its noun even when one of its words is a
// word of a visible noun ("root-gap" and "root tangle").
func (r *Room) FindLookNoun(phrase string, found func(key string) bool) (key, desc string, hidden bool)
```

Implement it from `FindNoun`, `wholePhraseForms` and `FindHiddenNoun`; a hidden key counts only when `found(key)`. In `look.go:444-451` replace `FindNoun` plus the hidden fallback with one call:

```go
	foundNoun, foundDesc, hiddenNoun := room.FindLookNoun(lookAt, func(k string) bool { return user.Character.HasDiscovery(room.RoomId, k) })
	if hiddenNoun {
		foundDesc = room.HiddenNouns[foundNoun].Description
	}
```

(read the current branch first; keep its behaviour for every case these tests do not change).

- [ ] **Step 5: Run** `go test ./internal/rooms/ ./internal/usercommands/ ./internal/questengine/ ./internal/actions/ -count=1`. Expected: PASS (quest noun triggers go through `FindNoun` and must keep passing). `NounNamedBy`'s own tests (`noun_named_by_test.go`, `noun_hyphen_test.go`) must pass unchanged.

- [ ] **Step 6: Commit**: `fix(rooms): look tries the whole phrase before single words; shared words resolve the same way (#779 3n)`.

## Task 5: One highlighter guard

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
// description, noun, item and idle text are lit only by
// rooms.HighlightNouns (noun_find.go, 3n). A new tag around such text must
// go through the finder.
var nounTagPins = map[string]int{
	"internal/actions/search.go":                     5,
	"internal/actions/search_feature.go":             1,
	"internal/items/bauble_placement.go":             1,
	"internal/mobcommands/look.go":                   1,
	"internal/rooms/noun_find.go":                    1,
	"internal/usercommands/admin.room.dispatcher.go": 2,
	"internal/usercommands/get.go":                   1,
	"internal/usercommands/look.go":                  3,
}

var nounTag = regexp.MustCompile(`fg=\\?"noun\\?"`)

func TestNounHighlight_OneHighlighter(t *testing.T) {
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
			return nil
		})
	}
	for f, n := range seen {
		if nounTagPins[f] != n {
			t.Errorf("%s writes the noun tag %d times, pinned at %d: room, noun, item and idle text are lit only by rooms.HighlightNouns", f, n, nounTagPins[f])
		}
	}
	for f, n := range nounTagPins {
		if seen[f] == 0 {
			t.Errorf("%s is pinned at %d noun tags and has none: drop the pin", f, n)
		}
	}
}
```

Count the real tags per file after Task 3 (`grep -c 'fg="noun"\|fg=\\"noun' <file>`; `noun_find.go` writes it once, in `nounTagOpen`) and set each pin; run `gofmt -w` on the new file through the editor's formatting, not a shell rewrite (or write it already aligned).

- [ ] **Step 2: Run** `go test ./internal/guards/ -run TestNounHighlight -count=1`: PASS. **Seen red once:** add a `strings.Replace(x, n, "<ansi fg=\"noun\">"+n+"</ansi>", 1)` to `look.go`; the pin fails; remove it.

- [ ] **Step 3: Commit**: `test(guards): room text has one noun highlighter (#779 3n)`.

## Task 6: The room's labels and reading order

**Files:**
- Modify: `internal/rooms/rooms.go` (a field beside `HiddenNouns` 122)
- Create: `internal/rooms/noun_order.go`
- Test: `internal/rooms/noun_order_test.go`

- [ ] **Step 1: Write the failing tests**

```go
package rooms

import (
	"slices"
	"testing"
)

func TestNounReadingOrder_FollowsTheTextThenTheButtonText(t *testing.T) {
	r := &Room{
		Description: "Stalls ring the old market cross; a low well-trough catches water.",
		Nouns: map[string]string{
			"the market cross": "x", "the stalls": "x", "the well trough": "x",
			"the sky": "x", "awnings": "x", "floor board": ":the stalls",
		},
	}
	// unplaced nouns sort by the text their buttons show: "awnings", "sky"
	want := []string{"the stalls", "the market cross", "the well trough", "awnings", "the sky"}
	if got := r.NounReadingOrder(); !slices.Equal(got, want) {
		t.Fatalf("order = %q, want %q", got, want)
	}
}

func TestNounReadingOrder_AnAliasPlacesItsNoun(t *testing.T) {
	r := &Room{Description: "a floor board creaks", Nouns: map[string]string{"floorboard": "x", "floor board": ":floorboard"}}
	if got := r.NounReadingOrder(); !slices.Equal(got, []string{"floorboard"}) {
		t.Fatalf("order = %q", got)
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

- [ ] **Step 2: Run to see them fail** (`go test ./internal/rooms/ -run 'NounReadingOrder|HiddenNounKeys|NounButtonText' -count=1`).

- [ ] **Step 3: Add the field** beside `HiddenNouns`:

```go
	NounLabels        map[string]string                 `yaml:"noun_labels,omitempty" instance:"skip"` // A noun's or hidden noun's deck button text when its key minus "the/a/an" does not fit a cell on whole words (3n). A space is the line break: "ban- ners".
```

- [ ] **Step 4: Write `noun_order.go`**

```go
package rooms

import (
	"slices"
	"sort"
	"strings"
)

// NounReadingOrder is the room's noun keys, alias entries left out, in the
// order the noun finder places them in the room description (an alias
// placed in the text places the noun it names), then those it does not
// place, alphabetically by the text their buttons show (NounButtonText).
// Look's long press lists them so (3n). It is computed on each call: only a
// build of Interact's level reads it, never the per-round build.
func (r *Room) NounReadingOrder() []string {
	order := []string{}
	placed := map[string]bool{}
	for _, s := range FindNounSpans(r.Description, r.Nouns) {
		key := s.Key
		if v := r.Nouns[key]; strings.HasPrefix(v, `:`) {
			key = v[1:]
		}
		if v, ok := r.Nouns[key]; !ok || strings.HasPrefix(v, `:`) || placed[key] {
			continue
		}
		placed[key] = true
		order = append(order, key)
	}
	rest := []string{}
	for k, v := range r.Nouns {
		if !placed[k] && !strings.HasPrefix(v, `:`) {
			rest = append(rest, k)
		}
	}
	sort.Slice(rest, func(a, b int) bool {
		ta, tb := strings.ToLower(r.NounButtonText(rest[a])), strings.ToLower(r.NounButtonText(rest[b]))
		if ta != tb {
			return ta < tb
		}
		return rest[a] < rest[b]
	})
	return append(order, rest...)
}

// HiddenNounKeys is the room's hidden noun keys, sorted.
func (r *Room) HiddenNounKeys() []string {
	keys := make([]string, 0, len(r.HiddenNouns))
	for k := range r.HiddenNouns {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// NounButtonText is the deck's text for noun key, as written: its
// noun_labels entry, else the key without a leading "the", "a" or "an". The
// deck capitalises its first letter and shortens it to the cell
// (buttons.ShortLabel); internal/guards/noun_label_guard_test.go holds that
// every shipped room's text fits on its own breaks.
func (r *Room) NounButtonText(key string) string {
	if l, ok := r.NounLabels[key]; ok && l != `` {
		return l
	}
	return StripNounArticle(key)
}
```

- [ ] **Step 5: Run** the tests: PASS. `go vet ./internal/rooms/` clean.

- [ ] **Step 6: Commit**: `feat(rooms): noun labels and reading order (#779 3n)`.

## Task 7: Nouns in Look's long press

**Files:**
- Modify: `internal/usercommands/touch_targets.go` (`candidate` 115, the `holdsCheck` consts and `holds()`, `eachCandidate`'s `tkLookable` case 787, `targetItem` 952, `tkLookable`'s comment 67; a `hasNoun` builder beside `wornHolds`)
- Modify: `internal/usercommands/touch_interact.go:155-173` (comments)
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
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// nounRoom gives the test room the Market Square's nouns and one hidden
// noun, restored when t ends.
func nounRoom(t *testing.T) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	setNouns(t, room)
	return user, room
}

// setNouns sets the Market Square's nouns, a hidden noun and one label on
// room, restored when t ends (nounScene uses it too).
func setNouns(t *testing.T, room *rooms.Room) {
	t.Helper()
	desc, nouns, hidden, labels := room.Description, room.Nouns, room.HiddenNouns, room.NounLabels
	room.Description = "Stalls ring the old market cross, and a low well-trough catches water."
	room.Nouns = map[string]string{"the market cross": "A cross.", "the stalls": "Stalls.", "the well trough": "A trough.", "the feuding farmers": "Two farmers."}
	room.HiddenNouns = map[string]rooms.HiddenNoun{"loose stone": {Description: "A stone.", HiddenDescription: "You find a loose stone."}}
	room.NounLabels = map[string]string{"the feuding farmers": "farm- ers"}
	t.Cleanup(func() { room.Description, room.Nouns, room.HiddenNouns, room.NounLabels = desc, nouns, hidden, labels })
}

func lookItems(t *testing.T, user *users.UserRecord, room *rooms.Room) []buttons.Item {
	t.Helper()
	lf, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{`look`}})
	require.True(t, ok, "Look's level applies")
	return lf.Items
}

func TestNouns_LookListsThemInReadingOrderAfterThePeople(t *testing.T) {
	user, room := nounRoom(t)
	var lines []string
	for _, it := range lookItems(t, user, room) {
		lines = append(lines, it.Line)
	}
	want := []string{"look @2", "look #100", "look the stalls", "look the market cross", "look the well trough", "look the feuding farmers"}
	require.Equal(t, want, lines)
}

func TestNouns_LabelsAriasAndKeys(t *testing.T) {
	user, room := nounRoom(t)
	got := map[string]buttons.Item{}
	for _, it := range lookItems(t, user, room) {
		got[it.Line] = it
	}
	farmers, cross := got["look the feuding farmers"], got["look the market cross"]
	require.Equal(t, "Farm- ers", farmers.Label)
	require.Equal(t, "Farm-\ners", buttons.ShortLabel(farmers.Label, 6))
	require.Equal(t, "Look at the feuding farmers", farmers.Aria)
	require.Equal(t, "noun:the feuding farmers", farmers.Key)
	require.Equal(t, "Market cross", cross.Label)
	require.Equal(t, "Market\ncross", buttons.ShortLabel(cross.Label, 6))
	require.Equal(t, "Look at the market cross", cross.Aria)
}

func TestNouns_AHiddenNounJoinsOnceFound(t *testing.T) {
	user, room := nounRoom(t)
	has := func() bool {
		for _, it := range lookItems(t, user, room) {
			if it.Line == "look loose stone" {
				return true
			}
		}
		return false
	}
	require.False(t, has(), "listed before it is found")
	user.Character.AddDiscovery(room.RoomId, "loose stone")
	require.True(t, has(), "listed once found")
}

func TestNouns_NoneInPitchDark(t *testing.T) {
	user, room := nounRoom(t)
	setLamp(t, user, room, 0, messaging.SightNone)
	_, ok := interactProvider{}.Level(interactCtx(user, room), buttons.Descriptor{Slot: buttons.RoleInteract, Path: []string{`look`}})
	require.False(t, ok, "Look's level applies in pitch dark")
}

func TestNouns_ANounPressIsStaleOnceTheNounIsGone(t *testing.T) {
	user, room := nounRoom(t)
	var stall buttons.Item
	for _, it := range lookItems(t, user, room) {
		if it.Line == "look the stalls" {
			stall = it
		}
	}
	require.NotNil(t, stall.Holds)
	ctx := interactCtx(user, room)
	require.True(t, stall.Holds(ctx))
	delete(room.Nouns, "the stalls")
	require.False(t, stall.Holds(ctx))
}
```

Read the seeded room first: if the first two lines are not `look @2` and `look #100`, use what the room lists (the BAR probe saw these two).

- [ ] **Step 2: Run to see them fail**: `go test ./internal/usercommands/ -run TestNouns_ -count=1`.

- [ ] **Step 3: Nouns as candidates.** In `candidate`:

```go
	noun     bool                    // a room noun or found hidden noun (3n): ref is its key, name its button text, ariaName its key; its cell key "noun:" + ref is made only when an item is (targetItem)
```

A press check, after `holdsWorn`:

```go
	holdsNoun                          // hasNoun(ref): the room still has the noun, or the found hidden noun
```

with, in `holds()`:

```go
	case holdsNoun:
		return hasNoun(c.ref)
```

and beside `wornHolds`:

```go
// hasNoun is a noun item's press-time check: the player's room still has
// the noun, or the hidden noun and the player has found it, so a press after
// a room change or a noun's removal is stale.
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
		// player has found (3n), as typed look reaches them (FindLookNoun):
		// none when look refuses (blind, pitch dark). The label is the
		// button text, first letter capitalised as containers' are.
		if s.seen().Sight == messaging.SightNone {
			return
		}
		for _, key := range s.room.NounReadingOrder() {
			if !yield(nounCandidate(s.room, key)) {
				return
			}
		}
		for _, key := range s.room.HiddenNounKeys() {
			if !s.user.Character.HasDiscovery(s.room.RoomId, key) {
				continue
			}
			if !yield(nounCandidate(s.room, key)) {
				return
			}
		}
```

```go
// nounCandidate is room's noun key as a Look candidate (3n).
func nounCandidate(room *rooms.Room, key string) candidate {
	return candidate{ref: key, name: messaging.CapitalizeStart(room.NounButtonText(key)), ariaName: key, noun: true, check: holdsNoun}
}
```

In `targetItem`'s key switch, before `default`:

```go
	case t.noun:
		key = `noun:` + t.ref
```

Update `tkLookable`'s comment ("...; then the room's nouns in reading order and found hidden nouns (3n), none when look refuses") and `lookItem`'s (its mark now shows in nearly every room; for a screen reader its tap opens the list, "Look at the room" first, D30, owner 2026-12-07 "accept it").

- [ ] **Step 4: Run** `go test ./internal/usercommands/ -run 'TestNouns_|TestTargets_|Touch|TestInteract_' -count=1`: PASS except the golden. `TestTargets_FaceCounts` passes unchanged.

- [ ] **Step 5: A guard scene.** Add to `touchScenes`:

```go
	// 3n: a room of nouns and a found hidden noun; Look's long press lists
	// them and each noun's line runs as typed.
	{name: "a room of nouns", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		setNouns(t, r)
		u.Character.AddDiscovery(r.RoomId, "loose stone")
	}, succeed: []string{"look the market cross", "look the stalls", "look loose stone"}, offers: []string{"look the market cross", "look loose stone"}},
```

Read how scene setups restore the user (Discoveries): add a cleanup that removes the discovery if no fixture resets it.

- [ ] **Step 6: Regenerate the golden and read the diff**

Run: `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands/ -run TestTouchDeck_Golden -count=1`, then read `git diff internal/usercommands/testdata/`. Allowed changes: in scenes whose room has nouns, Interact's level shows Look with its long-press mark and Look's level gains the noun items; the new scene. Any other change: stop and report.

- [ ] **Step 7: Shuffle the touch tests**: `go test ./internal/usercommands/ -run 'Touch|Targets|Nouns|Interact' -shuffle=on -count=1`. PASS.

- [ ] **Step 8: Commit**: `feat(touch): room nouns in Look's long press (#779 3n)`.

## Task 8: Measure the cost (spec N2)

**Files:**
- Create: `internal/usercommands/touch_nouns_cost_test.go`

- [ ] **Step 1: Write a measurement test** that logs (never fails on) the allocations and bytes of: `rooms.GetDetails` for a viewer in an eleven-noun room (the eleven nouns below, a description naming each), and `interactProvider{}.Level` for `[]string{}` (Interact's level, whose Look row reads the list) and `[]string{"look"}` in that room with a found hidden noun, each against the same room with no nouns:

```go
var elevenNouns = []string{"the stalls", "the market cross", "the well trough", "the banners", "the dais", "the carvings", "the hearth", "the sacks", "the vines", "the slope", "the tracks"}
```

Use `testing.AllocsPerRun(100, ...)` and `testing.Benchmark` for bytes; `t.Logf` each pair and the difference.

- [ ] **Step 2: Run** with `-v`, record the numbers in the task report and, at Task 16, in the PR body. The per-round cost guard (`modules/gmcp`, `TestButtonsWatch_TheRoundBuildAllocatesAtMostTwiceTheRoomInfoCheck`) must still pass unchanged: run it.

- [ ] **Step 3: Commit**: `test(touch): measure the noun list's cost (#779 3n)`.

## Task 9: Every noun button's line reaches its noun (spec N1)

**Files:**
- Create: `internal/usercommands/touch_noun_lines_world_test.go`

- [ ] **Step 1: Read** `actions.ResolveLook` (`internal/actions/look.go`) and `floorItemNamedInFull` (`look.go:629`) and list what `look` tries before nouns that a room file fixes: exit names (`Room.FindExitByName`), containers (`Room.FindContainerByName`), and the names of mobs and items its `spawninfo` places.

- [ ] **Step 2: Write the world test.** Load every room file under `_datafiles/world/dogmud/rooms` whose name is a number (skip `zone-config.yaml`), unmarshalled into `rooms.Room`. For each noun key and hidden noun key:
  - `lookAt := trimLookFiller(key)`;
  - 30 times (past Go's map order): `got, _, _ := room.FindLookNoun(lookAt, func(string) bool { return true })`; assert `got == key`;
  - assert `room.FindExitByName(lookAt)` and `room.FindContainerByName(lookAt)` find nothing, and that no spawned mob or item name (read from its YAML by id; match with `util.FindMatchIn` as `ResolveLook`'s creature lookup does) matches `lookAt`.
  Collect every failure as `room <id>: "look <key>" reaches <what>`.

- [ ] **Step 3: Run it.** With Task 4 in, matcher failures should be gone; any left, and every exit, container or spawn collision, are listed. If the list is empty, commit. If not, stop and report the list to the controller: content collisions become zone-review rows (Task 13: rename the noun); a collision only a new typed form of `look` could fix goes to the owner. The test stays, failing, only on a branch commit marked WIP until the content lands; it must pass before Task 16.

- [ ] **Step 4: Commit** the test.

## Task 10: The noun label guard

**Files:**
- Create: `internal/guards/noun_label_guard_test.go`

- [ ] **Step 1: Write the guard**

```go
package guards

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"gopkg.in/yaml.v2"
)

// nounLabelCellChars is what every device reports a deck cell line holds
// (gomud.css --deck-label 12px, owner ruling 18).
const nounLabelCellChars = 6

// pendingZones are zone folders whose labels and text fixes have not landed
// yet (3n's writing pass, Task 13). The guard skips them and fails on one
// that has become clean, so the list only shrinks; only the controller edits
// it. Empty when 3n merges.
var pendingZones = map[string]bool{
	// filled in Step 2
}

var roomFileName = regexp.MustCompile(`^\d+\.yaml$`)

// fitsAsWritten reports whether text shows on a deck button exactly as
// written: ShortLabel breaks it only at its own spaces and cuts nothing.
func fitsAsWritten(text string) bool {
	short := buttons.ShortLabel(text, nounLabelCellChars)
	return !strings.Contains(short, `…`) && strings.ReplaceAll(short, "\n", " ") == strings.Join(strings.Fields(text), " ")
}

func TestNounLabels_EveryNounFitsIsNamedAndIsTheOnlyHighlight(t *testing.T) {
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
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !roomFileName.MatchString(e.Name()) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		var r rooms.Room
		if err := yaml.Unmarshal(b, &r); err != nil {
			continue // other guards own parse errors
		}
		out = append(out, roomNounProblems(&r)...)
	}
	return out
}

// roomNounProblems is every 3n rule r breaks.
func roomNounProblems(r *rooms.Room) []string {
	var out []string
	placed := map[string]bool{}
	for _, s := range rooms.FindNounSpans(r.Description, r.Nouns) {
		key := s.Key
		if v := r.Nouns[key]; strings.HasPrefix(v, ":") {
			key = v[1:]
		}
		placed[key] = true
	}
	shown := map[string]string{}
	check := func(key string, hidden bool) {
		text := messaging.CapitalizeStart(r.NounButtonText(key))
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
	return out
}
```

- [ ] **Step 2: Fill `pendingZones`**: run with the map empty, list every zone reported, sorted, one per line. Run again: PASS.

- [ ] **Step 3: Pin each rule** with a small table test calling `roomNounProblems` on hand-built rooms: one room per rule (a label that does not fit; a hyphen that the label did not write; two nouns showing the same text; a noun not named in its text; a stray `noun_labels` key; an item-name tag in an idle message), each asserting its one problem, and a clean room asserting none.

- [ ] **Step 4: Commit**: `test(guards): room nouns fit a deck cell, are named, and are the only highlight (#779 3n)`.

## Task 11: The item-name tag conversion

**Files:**
- Create: `tools/noun_tag_convert/main.go`
- Modify: room files under `_datafiles/world/dogmud/rooms` (generated, then copied in)

- [ ] **Step 1: Write the tool.** It reads each numbered room file as text (never YAML-remarshals it), finds the byte ranges of the top-level `description:`, `nouns:` and `idlemessages:` blocks (a top-level key is a line matching `^[a-z_]+:`), and inside those ranges removes every `<ansi fg="itemname">X</ansi>` leaving `X`, where the open tag and the text may run across line breaks: match with `(?s)<ansi\s+fg="itemname">(.*?)</ansi>` on the block text, never line by line. It writes each changed file to `-out` (the session scratchpad), mirroring the zone folders, and writes `-report` (TSV): zone, room id, field, `X`, whether `rooms.FindNounSpans` on the converted text with that room's nouns places a noun over exactly that text (`noun`), part of it (`partial`) or none (`not a noun`), and its sentence. An idle tag in a borrowed set (a room whose first idle line is a room id) is reported once per borrowing room, judged with that room's nouns. Tags in other fields are left alone and listed.

- [ ] **Step 2: Run it**, `cp` the converted files over the room files, and check: `grep -rc 'fg="itemname"' _datafiles/world/dogmud/rooms` counts only tags outside the three fields (list them; expected 0), and `go test ./internal/rooms/ ./internal/guards/ -count=1` passes (the prose wrap test included; the label guard's zones stay pending). Wrap check: no converted line exceeds 80 columns (`internal/rooms/prose_wrap_test.go` and the repo's wrap guard).

- [ ] **Step 3: Keep the report** in the scratchpad for Task 13.

- [ ] **Step 4: Commit** the tool and the room files: `content(rooms): item-name tags in room text give way to the noun finder (#779 3n)`.

## Task 12: The measurements the review needs (spec N3, N4, N5)

**Files:**
- Create: `tools/noun_review_report/main.go`

- [ ] **Step 1: Write the report tool.** Per zone, TSV rows of:
  1. every noun with its group (1 to 5 by rule A, as the spec's table defines them), rule A's text, `buttons.ShortLabel` of its capitalised text at 6, and a clash flag;
  2. every noun the finder places only by its last-word fallback, the word it lit and that sentence (N3);
  3. every noun the finder does not place at all;
  4. from Task 11's report, the `not a noun` and `partial` tagged words, and each description whose last paragraph's sentences each exist to show a tagged word (N5);
  5. every Task 9 collision.
  And one item-wide file: every item whose description gains a highlight under the finder that the old exact match did not give (N4).

- [ ] **Step 2: Run it** into the scratchpad and report the counts per list.

- [ ] **Step 3: Commit** the tool: `tools: noun review report for 3n's writing pass (#779)`.

## Task 13: The writing pass, zone by zone

Controller-run, one subagent per zone (48 zones, Sonnet for drafting); the controller
commits each zone and alone edits `pendingZones`. Each zone's subagent gets the zone's
report rows, the spec's section 4 brief quoted in full, `docs/worldbuilding/noun-label-rulings.md`
once it exists, the `dogmud-player-copy` and `dogmud-authoring-content` skills, and the
Edit/Write rule.

- [ ] **Step 1: Per zone, the drafter**
  - writes `noun_labels:` for each noun in groups 2 to 5 and each clash: break at syllables with a space after the hyphen ("chan- nels"); keep the head noun; add a modifier only where it fits and the head alone would mislead in that room; for a noun that cannot fit, a short plain word or an abbreviation, case by case, each flagged;
  - fixes each noun the finder does not place by naming it in the room text in plain player copy, or proposes a rename: the new key, its words in the text, and every reference moved: `grep -rn "<old>" _datafiles/world/dogmud/quests _datafiles/world/dogmud/dialogue _datafiles/world/dogmud/conversations _datafiles/world/dogmud/templates` and the room files (hidden noun `on:`, `:` aliases), plus `grep -rn "<old>" internal --include=*_test.go` for tests pinning the word; a quest `noun:` that names a container, not a room noun, stays;
  - flags each last-word fallback that lights the wrong word (N3) with a text fix;
  - makes each `not a noun` tagged word a noun of every room that shows it (owner 2026-12-07: the highlight means you can look at it), with a one or two sentence description in plain player copy; fixes each `partial` word so the finder lights the whole word; for each N5 paragraph, proposes cutting or keeping it;
  - resolves each Task 9 collision with a rename (as above);
  - runs `go test ./internal/guards/ ./internal/rooms/ ./internal/questengine/ ./internal/usercommands/ -run 'Noun|Quest|Look' -count=1` with its zone removed from a scratch copy of `pendingZones` and reports the result; the controller applies the zone's files, removes it from `pendingZones`, runs the same tests and commits: `content(<zone>): noun labels and text for the deck (#779 3n)`;
  - writes its review rows to the scratchpad as `<zone>.tsv`: section (1 breaks only, 2 word choice, 3 renames and text edits, 4 new nouns for tagged words), room, noun, rule A's text, the written text, its sentence, a flag column.

- [ ] **Step 2: After all zones,** the controller merges the rows into four tables, written untracked to the main checkout's `3n-review/` (`1-breaks.md`, `2-word-choice.md`, `3-renames-and-text.md`, `4-new-nouns.md`), each with its row count at the top, and opens them with `code "C:/Users/Calabe Davis/workspace/DOGMud" "<file>"`.

## Task 14: The owner's review (gate)

- [ ] **Step 1: Ask, per section, whole or sample** (one AskUserQuestion naming each section's row count). For a sampled section the controller draws about 25 to 40 rows covering each kind of case it holds (short word, compound, possessive, plural, clash, abbreviation against plain word, rename, new noun), across zones, as `3n-review/<n>-sample.md`.
- [ ] **Step 2: Record the rulings** as principles in `docs/worldbuilding/noun-label-rulings.md`, each with its examples and the owner's words quoted; point to it from `.claude/skills/dogmud-authoring-content/SKILL.md`; add it to `docs/README.md`.
- [ ] **Step 3: Re-apply.** One subagent per affected zone re-applies the rulings and lists each row they leave open; only those go back to the owner, item by item. Apply his answers; tests pass; commit per zone.
- [ ] **Step 4: Whole-read sections:** apply his marks directly.

## Task 15: Docs

- [ ] `internal/rooms/context.md`: the noun finder (`FindNounSpans`, `HighlightNouns`, `BalanceNounTags`, `StripNounArticle`), the matcher's whole-phrase order and `FindLookNoun`, `NounLabels`, `NounReadingOrder`, `HiddenNounKeys`, `NounButtonText`; `highlightNouns` and `GetDescriptionFormatted` gone; the guards.
- [ ] `internal/usercommands/context.md` "Targets: start here": `tkLookable` lists nouns and found hidden nouns; `nounCandidate`, `holdsNoun`/`hasNoun`; the `noun:` cell key; look's `FindLookNoun` and the one-article header.
- [ ] `.claude/skills/dogmud-authoring-content/SKILL.md`: a new noun must be named in its room text and fit a deck cell, else carry a `noun_labels:` entry (a space is the line break); room text (description, noun text, idle messages) is never hand-tagged: the finder lights nouns, a highlight means "you can look at this", and a word worth lighting is made a noun (owner 2026-12-07); replace the `feedback_ansi_plural_inside_tag` paragraph accordingly; point to the rulings file.
- [ ] `docs/PATCH_NOTES.md`: a dated entry in player words: room text now highlights every thing you can look at, once each; `look` finds the thing you name in full; on a phone or tablet, hold Look to tap one.
- [ ] `docs/roadmaps/TOUCH_ARC_ROADMAP.md` row 3: add "3n room nouns on the deck and one noun highlighter (spec `2026-12-07-touch-room-nouns-design.md`)" after 3d (spec N6).
- [ ] `docs/README.md`: the two tools and the rulings file.
- [ ] A follow-up issue (search first): the web builder and admin `room noun` cannot set `noun_labels`.
- [ ] Run `python tools/context_md_audit.py`; fix what it names. Commit: `docs: 3n room nouns (#779)`.

## Task 16: Ship

- [ ] Gate: `go build ./...`, `go test ./... -count=1` (usercommands unshuffled; touch tests shuffled), `tools/lint.sh`, `gofmt -l .` empty, `pendingZones` empty, Task 9's world test passing.
- [ ] A local server on a private port from the worktree (dogmud-playtesting: kill only by PID). Screenshots at phone width: the Market Square's text (typed client), Look's long press there, a room with a found hidden noun, the eleven-noun room (two pages). Saved in the main checkout's root as `3n-*.png`.
- [ ] A punchlist for the owner and Malia, ordinary player steps only (a new character, no admin): the Market Square's highlights, hold Look and tap each noun, `look hearth marks`-style names in full, search for a hidden noun then find it in the list, a dark room shows none, an idle message's highlight. Untracked in the main checkout's root as `touch-3n-punchlist.md`.
- [ ] Push, open the PR with `gh pr create --repo pruuk/DOGMud` (what players get, the review counts, Task 8's numbers, no closing keyword for #779 or #403), wait for green CI, run the hands-on device pass, then merge.

## Self-review against the spec

| Spec part | Task |
|---|---|
| One finder, its rules (article never lit, whole words, once), before the wrap, tags balanced | 1, 2 |
| Callers: room text, noun text, item text, idle messages, reading order | 2, 3, 6 |
| 1.1 whole phrase first; 1.2 one article | 4, 3 |
| `GetDescriptionFormatted` deleted; one-highlighter guard | 2, 5 |
| Found hidden nouns unhighlighted in text; listed once found; reached by their key | 6, 7, 4 |
| Look's list: order, sight, line, aria, capitalised label, mark, screen reader, selector home, cost | 7, 8 |
| `noun_labels:`, space as the break, guard rules, no hand tags, authoring skill | 6, 10, 15 |
| Writing pass, renames with references, tag conversion, new nouns | 11, 12, 13 |
| Review whole or by sample, rulings file, leftovers only | 14 |
| Tests and hands-on | 1 to 10, 16 |
| N1 to N6 | 9; 8; 12; 12; 12; 15 |
