# Touch slice 3n: room nouns on the deck, and one noun highlighter

Issue: #779 (touch arc, command bar). Status: owner-approved 2026-12-08 (written 2026-12-07).
Builds after plan 3d (PR #1009) merges and before plan 3b.

## What a player gets

- On a phone or tablet, holding Look lists the room's nouns after the people and things
  here, so "the welcome stone" or "the market cross" is one tap away. Each button shows
  a short label that fits a deck cell; the screen reader hears the full noun.
- In every client, typed or touch, the room text highlights every noun the room has.
  Today about a quarter of nouns are never highlighted (848 of 3,109), so players cannot
  tell they are there. The Market Square, for one, highlights none of its four.
- Room text, idle messages included, has one highlight, and it means one thing: you can
  look at this. The item-name colour that authors hand-tagged onto 1,530 words in 685
  room files gives way to the noun colour; a tagged word that names nothing to look at
  becomes a noun.

## Facts verified against source (2026-12-07, master `90c2e357c`, 3d branch `85e166314`)

| Fact | Where |
|---|---|
| `Room.Nouns map[string]string` (`nouns:`), `Room.HiddenNouns map[string]HiddenNoun` (`hidden_nouns:`), both `instance:"skip"` | `internal/rooms/rooms.go:121-122` |
| `HiddenNoun{Description, HiddenDescription, On}` | `internal/rooms/rooms.go:79-83` |
| A noun value starting with `:` is an alias for another noun | `internal/rooms/rooms.go:2659`, `2723-2739` |
| Typed matching is one family: `FindHiddenNoun`, `foldedNouns`, `FindNoun` (hyphen fold, singular/plural, any word of a multi-word key, aliases), `findNounIn`, `NounNamedBy` (quest triggers) | `internal/rooms/rooms.go:2606`, `2650`, `2671`, `2686`, `2798` |
| Room description highlighter: `highlightNouns`, exact case-sensitive substring of the key, first occurrence, longest key first, run per wrapped line by `wrapDescriptionParts` | `internal/rooms/roomdetails.go:626-633`, `643-720`; callers `141`, `146`, `160`, nouns from `r.Nouns` at `129` |
| Look at a room noun: other room nouns in its text highlighted by `strings.Replace(..., 1)`, exact | `internal/usercommands/look.go:474-477` |
| Look at an item: the item's nouns in its text highlighted the same way, exact | `internal/usercommands/look.go:396-397` |
| `Room.GetDescriptionFormatted` highlights with `strings.ReplaceAll`; no production caller, only tests (`rooms_test.go:1423`, `2151`, `roomdetails_wrap_width_test.go:41`) | `internal/rooms/rooms.go:2162-2173` |
| Wearable nouns: `Character.FindItemNoun`, exact | `internal/characters/itemnouns.go:13`; used at `look.go:360` |
| `look` refuses blind (`LookBlind`) or in pitch dark (`LookTooDark`) before any noun lookup (`NoSightLine`) | `internal/usercommands/look.go:69`; `internal/actions/look.go:34-42` |
| `look` order: `ResolveLook` (creatures, exits, gear), floor item named in full (`floorItemNamedInFull`, `look.go:629`) before room nouns (`look.go:436-444`), then found hidden nouns (`look.go:446-451`) | `internal/usercommands/look.go` |
| Hidden nouns are found per character: `Character.HasDiscovery(roomId, key)` / `AddDiscovery` | `internal/characters/character.go:711`, `718`; set in `internal/actions/search.go:581-587` |
| Colours: `itemname: 2`, `noun: 115` | `_datafiles/world/dogmud/ansi-aliases.yaml:76`, `163` |
| Deck labels: `buttons.ShortLabel(label, cellChars)`, two lines (`labelLines = 2`), ellipsis past that, word breaks by `messaging.PackUnitsHyphenated` / `breakWord` (column count only, no syllables) | `internal/buttons/label.go:16`, `38`; `internal/messaging/pack.go:44`, `breakWord` |
| Every device reports 6 characters a cell line: `--deck-label: 12px` (owner ruling 18), buttons 48 or 44 px, `cellCharsFor` | `_datafiles/html/public/static/css/gomud.css:171`; `_datafiles/html/public/static/js/touchdeck.js:72`, `704` |
| A written hyphen alone does not steer the break: `ShortLabel("ban-ners", 6)` is `"ban-n-\ners"`; `ShortLabel("ban- ners", 6)` is `"ban-\nners"` | probe, 2026-12-07 |
| 3d: Look's tap and long level read `selectFor(ruleLook)`; `ruleLook`'s kind is `tkLookable` (figures by name, corpses at a shape, floor items, containers) | 3d branch `internal/usercommands/touch_interact.go:160-173`, `touch_targets.go:67` |
| Quest triggers naming a noun: 19 `noun:` lines in 8 quest files; hidden nouns tied by `on:`: 10 | `_datafiles/world/dogmud/quests/`, `rooms/` |
| Hand tags in room files: 1,530 `fg="itemname"` in 685 files (description 1,391, idle messages 137, noun text 2); no `fg="noun"` | `_datafiles/world/dogmud/rooms/` |
| Idle messages (the room's, else its zone's; a first line holding a room id borrows that room's set) are sent at one place, `sendRoomIdleLine(room, msg, ...)` | `internal/hooks/NewRound_UserRoundTick.go:173-215` |
| Of the 137 idle tags, 130 name something `look` reaches in that room (`FindNoun`, `FindHiddenNoun`); 7 do not | probe, 2026-12-07 |

### The content, measured (probe over every room file, `ShortLabel` at 6)

- 1,356 YAML files under `rooms/`: 1,308 rooms and 48 `zone-config.yaml`; 1,177 rooms
  with nouns; 3,109 nouns (6 alias entries not counted); 10 hidden nouns.
- Nouns per file: 0: 179 (the 48 zone configs included, so 131 rooms), 1: 106, 2: 564,
  3: 297, 4: 123, 5: 51, 6: 26, 7+: 10 (max 11).
- 848 nouns do not appear word for word in their room description (the exact,
  case-sensitive match the highlighter needs; 751 with case ignored). With the finder of
  section 1 in (full names only, case ignored, article optional, hyphen or space, never
  inside a hyphenated compound), 166 stay unplaced by the description and the room's own idle lines (BAR round 8,
  2026-12-07, after "Full names only"; remeasured by the label guard 2026-12-08 over
  every zone with every noun counted, left-out nouns included: 164 listed plus 2
  left-out, matched by the Tasks 9/10 reviewer's independent count; the earlier
  170 was a single probe on another basis, and 125, 84 and 91 counted last-word and
  plural lights). Under the owner's idle rule (2026-12-08, section 3: an idle line alone
  does not place a noun) 180 stay unplaced by the description and other nouns' text:
  179 listed plus 1 left-out, 45 named only in an idle line out and 31 named only in
  another noun's text in (label guard and a second probe, 2026-12-08). With placement
  a walk from the description (Task 10c), 2 of those 31 are named only in an unplaced
  noun's text (4004 "grassland", 6135 "the foundation stone"), so 182 stay unplaced:
  181 listed plus 1 left-out (label guard and the Task 12 report, 2026-12-08).

Rule A: drop a leading "the", "a", "an" or "some"; show the rest if it fits two lines of
six on whole words. (No shipped noun key opens with "some", so the counts below hold.)

| Group | Rule A gives | Nouns | Examples |
|---|---|---|---|
| 1 | whole words, fits | 2,046 | "the gate" → "gate"; "the market cross" → "market / cross" |
| 2 | one word broken by the breaker | 654 | "the channels" → "chann- / els" |
| 3 | fits only as the last word, whole | 271 | "the welcome stone" → "stone" |
| 4 | fits only as the last word, broken | 136 | "the feuding farmers" → "farme- / rs" |
| 5 | cut even then | 2 | "the correspondence", "exoskeletons" |
| clash | two nouns in one room alike | 3 rooms | 5904 "cloister bench" and "cloister columns" |

Basis for the counts (fits as written, `buttons.FitsAsWritten` at six, measured 2026-12-08 by
the Task 12 report): groups 1 and 2 moved by nine, the "lean-to" nouns (3005, 4031, 4059,
4197, 5228, 5236, 5395, 5723, 6365), which break straight after the hyphen they write
("Lean- / to") and so fit as written; the first count had them in group 2. The clash column
is the report's drafter hint (two nouns whose cut button text is alike); the label guard
compares the uncut text and reports none.

Hidden nouns: "old ruts", "loose stone", "buried marker", "cache", "root-gap",
"brood-cache", "fold-seam" fit; "coopers mark", "loose driftwood", "disturbance" need a
label.

## Owner rulings (2026-12-07, quoted)

- Its own slice: "I'd say we need to do it as a small slice of its own. There are going
  to be calls on what goes in the buttons because we're going to need to truncate the
  text heavily in order to make it fit on a button"
- Labels: "I think C, but first we do an audit pass and find the easy ones that A works
  perfectly for, just accept those as-is, then do actual writing/decision making on the
  rest" (C: a written short label in the room file, rule A as the fallback.)
- Accepted as-is: "1" (group 1 only).
- Group 2: "1" (hand-written labels with the break placed by hand, not a deck-wide
  syllable breaker).
- Placement: "1" (one list: nouns after the people and things in Look's long press).
- Order: "Reading order" (the order the nouns appear in the room text; nouns not in the
  text last, alphabetically).
- Hidden nouns: "Show once found" (typed `look` already accepts found ones).
- Label home and guard: "lgtm".
- Nouns that cannot fit: "I'd like to pick 1 or 2, but I think 3 is the right call. It's
  just going to depend. We may even have a few we'll want to just rewrite the room and
  room noun copy for (i.e. we can make it short, still flavorful, still conveying the
  same feel, but with shorter room nouns)." (3: a plain short word or an abbreviation,
  case by case, each flagged.)
- Highlighter: "yes, we very much want to fix the highlighter in this slice."
- Hand tags and code: "1. yes convert them and consolidate the code"
- Behaviour, tests and order: "lgtm, write the spec"
- Review by sample: see section 4.
- Words highlighted in idle messages that name nothing to look at (130 of the 137 idle
  tags name a noun; 7 do not): "Do those idle message have something for the player to
  actually look at? If not, they should probably highlight in a different color/manner
  than the room nouns"; then, offered "make them nouns" or "a second style": "1" (make
  them nouns). The rule: the noun colour means you can look at it, in all room text.
- After BAR round 1 (2026-12-07), four calls:
  - The noun matcher: "#1 for now" (the whole phrase first, section 1.1), with "please do
    a quick audit" of the game's name matchers and the unifying issue checked (#403);
    "out of scope for this slice obviously".
  - "the the": "Fix it" (section 1.2).
  - Highlights: "Whole words, once".
  - Label case: "Capitalise first letter".
  - Screen readers taking a second step to look at the room: "accept it" (section 2).
- After BAR round 2 (2026-12-07), four calls, each the recommended option:
  - Own items against room nouns: "Noun in full wins" (section 1.1).
  - Other hand colours in room text: "Keep creature names" (section 4).
  - Hidden nouns: "Both": their keys are never renamed, and a found one named in full
    beats a word of a visible noun (section 1.1).
  - A noun that shares a container's or exit's name: "Leave the noun out" (section 2).
- After BAR round 3 (2026-12-07), two calls, each the recommended option:
  - Creatures and players against room nouns: "Same rule as items" (section 1.1).
  - A hint that the player also carries an item the noun passed over: "No hint".
- After BAR round 4 (2026-12-07), on the creature rule taking the usual word for 11
  creatures (5227 Training Dummy, 6262 Straw Effigy among them): "keep the rule, remove
  the dupes. We don't need a room noun for a mob that may or may not be there anyways."
  A room noun never stands for a creature the room spawns (section 3 guard, section 4).
- After BAR round 5 (2026-12-07), on Dewey's newcomer nouns ("guide" in 6258, which quest
  28's look lesson uses, and "dewey" in 6259, 6262, 6467): "Drop all, move the lesson".
  No exception to the rule: every Dewey noun goes, and quest 28's look step, its hint, its
  description, Dewey's "What is a command?" line and the quest test move to a scenery
  noun of 6258 (section 4).
- After the skeptics BAR (2026-12-07, owner's Docker review tool) found a lit last word
  sending `look` to a carried item or a present player, the owner asked "Why would we
  ever light a partial word?" (the last-word fallback was a decision taken without asking,
  never a ruling), then chose "Full names only": a noun is lit only where the text spells
  its full name (case ignored, a leading "the"/"a"/"an"/"some" optional, a hyphen or space
  between words). No last word, no plural or singular spelling. What is lit is always
  what a player can type. 166 of 3,109 nouns then need their text or key fixed in
  the writing pass (BAR round 8, with a noun never lit inside a hyphenated compound; the
  basis corrected 2026-12-08: every noun counted, left-out ones included, 166 being 164
  listed plus 2 left-out, measured by the label guard 2026-12-08; 180 under the owner's
  2026-12-08 idle rule, below). Pets: "Same rule", as for creatures and players; look already resolves a
  pet after room nouns, so this holds today and the plan pins it (BAR round 8).
- Never inside a hyphenated compound, never across a paragraph break (added while
  applying BAR round 7, then shown to the owner): "The change you made, however, I don't
  have any issues with." Coined hyphenated names game-wide are #1010.
- After BAR round 8 found 106 nouns a carried item takes by its short name (`NameSimple`:
  Hooded Lantern is "lantern"; herbs, stone in 6258, notice, ledger), not 9 as counted
  by full names: "Noun wins". Only an item's full name counts as named exactly; a
  short-name or part match gives way to a room noun named in full (section 1.1).
  (Recounted 2026-12-08 in the plan's one name form: 97 nouns match an item's short name
  and no item's full name, and 10 match an item's full name; the ruling stands.)
- After the skeptics review was verified against source (2026-12-08), seven calls:
  - A room noun whose key is an item's full name (10 by the recount: watercress in 4148,
    4164 and 4179, lake mint in 4114 and 4178, cattail down in 4178, blood moss in 4166,
    oak bark in 4171, spent wax wrapper in 5521, cut flowers in 5603), where a carried
    item named exactly wins and the deck button would show the item: "renamed them". The
    writing pass gives each a new key ("watercress bed"), reviewed by the owner, and the
    world test fails any noun or hidden noun key that is an item's full name (section 3).
  - A noun split by a line break in a literal (`|`) text: "that seems like a small cost.
    Pay it". A noun is never lit across any line break in the text (section 1); the
    writing pass rewords the three such texts (6411, 4179, 4169).
  - A floor item against a room noun: "Seems fine". Only the item's full name, typed
    exactly, beats a room noun; a short name ("lamp oil" for the Clay Bottle of Lamp Oil
    in 6293, beside the noun "the lamp oil") reaches the noun, and the item is still
    reached by its short name when no noun takes it (section 1.1).
  - Apostrophes: "As long as both reach the name (both with and without the
    apostrophe)". `look potter's wheel` and `look potters wheel` both reach "the potter's
    wheel", and an item's full name is reached either way (section 1.1).
  - The mob look trims "at", "in", "inside" and "the" in any case, as the player look
    does: "ok, sure".
  - The noun highlight keeps its own per-line tag repair (`BalanceNounTags`) beside
    `util.SplitString`: "that seems fine". It goes with #1012, the one-word-wrapper slice
    (touch arc roadmap slice 6), which folds `SplitString` into `messaging.WrapAnsi`.
  - A noun button's screen-reader text: "seems good" to "Look at the <key>", with "the"
    left off a key that already starts with an article (the, a, an, some), starts with a
    capital letter, or is possessive (holds 's or s') (section 2).
    - Later in the build the possessive clause was dropped: "yes, drop that rule for the
      possessive" (owner 2026-12-08). A possessive common noun takes "the" ("Look at the
      jeweler's bench", "the cooper's yard"); "Elgar's grave" still takes none, by its
      capital letter.
  - During the build (2026-12-08), four more calls:
    - The look and search lines name a noun by the same rule as the button: "yes". Look's
      "You look at the <key>:", the onlooker's "is examining the <key>." and search's lines
      leave "the" off where the screen-reader text does (room 4140's "Elgar's grave" reads
      "You look at Elgar's grave:"). One helper decides it for every place a noun is named.
      - The possessive clause is dropped here too, as for the button ("yes, drop that rule
        for the possessive", owner 2026-12-08): "You look at the jeweler's bench:".
    - The lit-text wrap chain (hold the contraction, `util.SplitString`, release, balance) is
      one helper, `rooms.WrapLitText`, allowed by the one-wrapper guard until #1012 retires
      it with `BalanceNounTags`: "yes, please do". Room descriptions and look's noun and item
      texts call it; no inline copy.
    - After the Tasks 9 and 10 review showed a label could pass the guard while naming
      another noun or nothing ("old well" labelled "bucket"), and a noun could be placed
      by an idle line alone, both were put to the owner: "Neither of those are great
      outcomes. Add both please". So:
      - **A label says what the noun is called.** Typing a noun's written label, a
        syllable break written at its line break joined ("ban- ners" is typed
        "banners"), reaches that noun through look's resolver. A label word that is not
        a word of the key needs an alias entry, so typing the button's word reaches the
        noun ("letters" for "the correspondence" comes with
        `letters: ":the correspondence"`). Section 3.
      - **An idle line alone does not place a noun.** A noun is named in the room
        description or in another noun's text (a room noun's text, or a hidden noun's
        look text); the "noun made from an idle word" exception is gone. A lit idle word
        stays lit. 45 nouns named today only in an idle line need a mention there
        (section 4). Section 3.

## 1. One noun finder, one highlighter

**One home: `internal/rooms`**, beside `FindNoun`. A new function finds where a noun's
full name occurs in a text, so what is highlighted is always what a player can type
(owner 2026-12-07, "Full names only"):

- the key with a leading "the", "a", "an" or "some" dropped (the game's one article
  stripper, `items.NameWithoutArticle`), and only that form: the article is never lit
  ("the stalls" lights "stalls");
- case ignored;
- a hyphen and a space between words match each other (`util.NounHyphenFold`), so
  "well-trough" lights "well trough" and the reverse; a line break in the text (a
  literal `|` text's line end, or a paragraph break) is never crossed (owner
  2026-12-08, "Pay it");
- nothing else: no singular or plural spelling, and never one word of a longer name.
  "The feuding farmers" is lit only where the text says "feuding farmers"; a room whose
  text says "two grizzled farmers" gets a text or key fix in the writing pass (section
  4). Since a lit word is the noun's name in full, `look <lit word>` reaches the noun by
  the owner's "Noun in full wins" and "Same rule as items" (section 1.1);
- an alias entry (`":target"`) is found under its own words but lit as its target, so a
  noun with aliases is still lit once;
- the text inside a kept `command` or `mobname` tag is never lit;
- whole words only: "ford" is not lit inside "afford" (owner 2026-12-07), nor "lake"
  inside the compound "lake-wind", and no noun spans a paragraph break (owner, after BAR
  round 7);
- each noun lit once per text, at its first mention (owner 2026-12-07: "Whole words,
  once"); today it is lit on every wrapped line that names it;
- longest match claims its span first ("deep water" before "water"), never inside tag
  markup (today's rules, kept).

**It runs on the unwrapped text**, then the text is wrapped, so a noun across a line
break the wrap makes still lights. A noun tag the wrap splits is closed at the line's end and reopened
at the next line's start, so every line carries balanced tags: the colour wrapper
(`colorpatterns.ApplyColorPattern`) shields only whole tags, and the minimap is appended
to each line beside the text (`roomdetails.go:143-156`).

**Its callers:**
- the room description (`wrapDescriptionParts`), replacing `highlightNouns`;
- a room noun's own text under `look <noun>` (`look.go:474-477`), sneaking or not
  (today a sneaking looker sees it unlit);
- an item's text and its nouns (`look.go:396-397`); item nouns are a map like room nouns,
  so the same finder takes them, lighting only text that is the key exactly as written,
  case ignored (`Character.FindItemNoun` matches the typed word exactly, so "chain mail"
  would not reach a key "chain-mail", and a key starting with "the" is never reached;
  #403 may move it onto the shared matcher);
- a room's idle message, with the nouns of the room it is shown in, at its one send
  (`sendRoomIdleLine`, `internal/hooks/NewRound_RoomIdle.go`); this covers room
  and zone idle messages and a room that borrows another room's set, and is the one
  caller on the round path (an idle line fires at `RoomIdleChancePct`, 3% a round per
  occupied room);
- the deck's reading order (section 2).

`Room.GetDescriptionFormatted` is deleted with its tests. A guard test fails if any
other Go code builds a noun-colour tag around room or item description text; the plan
lists the existing one-word tags that name a noun in a message (search lines, "is
examining the") as allowed, since they wrap a key, not description text.

Found hidden nouns stay unhighlighted in room text, as today.

### 1.1 The typed matcher tries the whole phrase first

Today `findNounIn` (`internal/rooms/rooms.go:2686`) tries each typed word before the whole
phrase, and registers each word of a multi-word key as an alias of whichever key Go's map
order reaches first. So `look hearth marks` in room 4023 reaches "hearth", and `look market
stalls` in room 5440 reaches either market noun at random: 63 keys are affected, and a
deck button sends the full key. Owner 2026-12-07: "#1 for now" (whole phrase first), with
the matcher's wider unification left to #403. The change: a typed phrase that is a key,
with or without its article, hyphen-folded, or a singular/plural spelling of one, wins
before any single word is tried; a word shared by two keys resolves the same way every
time (first the key whose last word it is, so "oak" in 4171 stays "old oak"; then the key
sorted first). `NounNamedBy` (quest triggers) goes through `FindNoun` and
gains the same order. Keys with an apostrophe ("the potter's wheel") take the same path.

The same principle across `look`'s chain (owner 2026-12-07, after BAR round 2):
- **Own items:** `look` checks the player's own items before room nouns, and an item
  matches on any part of its name (`util.stringMatch`), so `look stone` shows a carried
  sunstone instead of the room's stone (558 of 3,109 keys could collide). "Noun in full
  wins": an item whose name is typed exactly still wins; a room noun named in full beats
  an item matched only by part of its name. After BAR round 8, "Noun wins": only the
  item's full name (`Item.Name()`) counts as named exactly, so a short name
  (`NameSimple`, the Hooded Lantern's "lantern") gives way too; `Item.NameMatch`'s full
  match, which counts the short name, does not decide.
  "No hint": nothing tells the player an item was passed over; typing more of its name
  reaches it (551 keys share a word with some item, quest pages, ledgers and maps among
  them). No room noun's key is an item's full name (owner 2026-12-08, "renamed them":
  the 10 that were are renamed in the writing pass), so a noun button never reaches a
  carried item.
- **Creatures and players:** "Same rule as items": a noun named in full beats a creature
  or player matched only by part of its name (`look bar` shows the bar, not Neva the
  barmaid; 37 shipped nouns collide with a creature their room spawns, and any player's
  name could). A creature or player named exactly still wins, and the deck then leaves
  the noun out, as for a container (a player named "Well" in a room with a noun "well").
  A noun that stands for a creature the room spawns is removed; the world test finds one
  whose key is the creature's name or the last word of it, in any spelling, hyphens
  folded ("dummy" beside the Training Dummy, "warden prime" beside Warden-Prime), and the
  review lists one that names its creature by a title ("foreman" beside Camp-Foreman
  Bertt) (owner, after BAR
  round 4: "We don't need a room noun for a mob that may or may not be there anyways").
- Exits keep their place before nouns. A floor item keeps it only when its full name
  (`Item.Name()`) is typed exactly, in more than one word (owner 2026-12-08, "Seems
  fine"): `look lamp oil` in 6293 reaches the noun "the lamp oil", not the Clay Bottle
  of Lamp Oil on the floor, which a player reaches by its full name, or by its short
  name when no noun takes it. The plan's world test (N1) lists any noun one of them
  reaches first, as a content row.
- **One matcher:** the named-in-full step lives inside `findNounIn`, so `look`, search,
  get, the mob look, the parser and quest events (`NounNamedBy`) all agree on which noun
  a phrase names. A key counts as named in full by its own words (article optional, case
  and apostrophes ignored as the game's other name matches ignore them, as typed or
  hyphen-folded: "potter's wheel" and "potters wheel" both reach "the potter's wheel",
  owner 2026-12-08); a singular or plural
  spelling counts only when the phrase is not a word of another key, so `look grave` in
  4140 still reaches "Elgar's grave", where quest 20 sends players, not "graves". One
  comparison decides "named in full" everywhere: the matcher, the item and creature
  give-way, the deck's left-out rule and the creature-noun rule all call it (plan,
  `rooms.NameForm` and `rooms.NamedExactly`).
- **Found hidden nouns:** "Both": a found hidden noun named in full ("root-gap") beats a
  word of a visible noun ("root tangle"), so its deck button reaches it.
- **One resolver:** `look`, `search` and an unknown verb's noun fallback (`read` too)
  resolve "a room noun or a hidden noun this player has found" through one function, so
  they agree on every phrase (room 4161's "root-gap" disagreed before, BAR round 8), and
  "has this player found it" is one check. The fallback for an unknown verb still needs
  every typed word to name the noun, since it reads a whole sentence.

### 1.2 "You look at the the market cross"

Looking at a noun whose key starts with an article prints "You look at the the market
cross:" and tells the room "X is examining the the market cross" (`look.go:459-481`).
Owner 2026-12-07: "Fix it". Both lines use the key without its article, and so does
every other line that prints "the " before a noun key (396 keys start with an article):
the mob look's emote, `get` ("You can't get the"), search's lines (`search.go:235`,
`:237`, `:675`, `:682`, `search_feature.go:193`) and the wearable-noun header
(`look.go:362`). The ruling is applied as its
principle; the owner may narrow it. It is fixed in one place where the game already
drops a doubled article before an item name (`messaging.DropDoubledItemArticles`,
which every line to a player passes through): it now does the same before a noun's
highlight. Two lines print a noun with no highlight (`search.go:237`, and the spot a
search names, "on the <noun>") and drop the article where they build the text.

## 2. Nouns in Look's long press

- **Order:** people and things first (today's list), then the room's nouns in reading
  order, then the hidden nouns this character has found (`HasDiscovery`).
- **Reading order:** each noun's position is where the noun finder first places it in
  the room description; nouns it does not place go last, alphabetically by the text
  their buttons show.
- **Sight:** nouns follow typed `look`: listed unless the player is in pitch dark or
  blind (`NoSightLine`), at any sight above that.
- **A tap** sends `look <full noun key>`. The aria reads "Look at the <full noun key>",
  with "the" left off a key that starts with an article (the, a, an, some) or a capital
  letter: "Look at the loose stone", "Look at a cache", "Look at Elgar's grave", "Look
  at the market cross", "Look at the jeweler's bench" (owner 2026-12-08, "seems good";
  the possessive clause dropped later that day, "yes, drop that rule for the
  possessive").
- **Label:** the written `noun_labels` entry when there is one; else rule A; its first
  letter capitalised, as containers already are ("Gate", "Market / cross"; owner
  2026-12-07).
- **A noun that shares a listed container's or exit's name** is left out: its line
  would reach the container or exit, which the list already shows (17 today by BAR
  round 8, e.g. lockbox in 3040, "north" in 6433, "table" in 4023, which "bedside
  table" takes; 24 left out with the creature names below). Owner 2026-12-07: "Leave the noun out". The check
  uses what typed `look` uses for this player (visible containers, known exits), so a
  secret exit is never hinted at. A noun named exactly like a creature or player here
  is left out the same way (section 1.1). Any other clash with a thing takes the deck's
  usual " #N" numbering.
- **Long press mark:** Look's corner mark shows whenever the list has anything, nouns
  included, so it shows in nearly every room.
- **Screen reader:** a screen reader has no long press, so a button with a list opens it
  on a tap, its first entry being the tap's own action (D30, approved): "Look at the
  room" is then one step further in nearly every room, as it already is in any room
  with a creature or an item. Owner 2026-12-07, offered this or a screen-reader exception
  for Look: "accept it".
- **Where the cost falls:** Look is a row of Interact's level, built when Interact is
  opened; no per-round build reads it (the Interact face reads nothing). The list is
  computed per level build; no cache.
- **Home:** nouns are candidates of 3d's selector (`touch_targets.go`), in Look's rule;
  no second list. Paging, clash numbering (" #N") and the stale-press checks are the
  selector's, unchanged.

## 3. Short labels in the room file

```yaml
nouns:
  the welcome stone: >
    A flat slab of valley limestone...
  the banners: >
    ...
noun_labels:
  the welcome stone: stone
  the banners: ban- ners
```

- `noun_labels:` is an optional map on the room, `instance:"skip"`; a key is a noun or
  hidden noun key of the same room, the value is the button text.
- **A line break is written as a space.** The deck lays a label out with `ShortLabel`,
  which breaks at spaces, so "ban- ners" shows "ban-" over "ners" exactly as written. A
  hyphen with no space after it does not steer the break (facts table).
- The screen reader and the sent line never use the label.

### The guard (one test over every room file)

It fails when:
- a noun or found-able hidden noun that rule A does not fit on whole words has no label;
- a label does not fit, i.e. `ShortLabel(label, 6)` is not the label with its spaces and
  written hyphens as the only breaks (an ellipsis, or a break the writer did not write;
  "Root-gap" showing "Root-" over "gap" fits);
- two nouns in one room show the same label (rule A or written);
- a `noun_labels` key is not a noun or hidden noun of that room, or is an alias entry
  (an alias has no button);
- a label is blank or holds markup;
- a shown noun's written label, typed, does not reach that noun (owner 2026-12-08,
  "Neither of those are great outcomes. Add both please"). The label as typed (a
  syllable break written at its line break joined, lower-cased) must do both: (a) reach
  that noun through look's resolver for a player who has found every hidden noun, and
  (b) be whole words of the noun's names, each word a word of its key or of one of its
  aliases, or a singular or plural spelling of one (`NounNamedBy`'s word test,
  `rooms.WordsOfNames`; for a hidden noun, of its key), and keeps the head noun, in the
  key's word order: the label as typed, with no look filler stripped, is the words of
  the key or of one alias key in order with words left out, and keeps that name's last
  word (Task 10d, owner 2026-12-08: a label says what the noun is called;
  `rooms.ShortensName`). Part (b) refuses the fragments look's lenient fallbacks still
  reach ("ell" or "w" for "old well", "R" for the hidden "root-gap"), an adjective
  alone ("Old", "Market"), words out of order or repeated ("Well old", "Well well") and
  filler look strips ("In well", "At the well"), and an article alone ("The") names
  nothing; the verdict does not depend on the label's case. A label word that is not a
  word of the key ("letters" for "the correspondence") therefore needs an alias entry
  (`letters: ":the correspondence"`), so the word on the button is a word the room
  answers to;
- a room's description, noun text, hidden noun text or idle messages carry a hand
  colour tag (any `<ansi ...>` open tag, whatever its attributes) whose fg is other than
  `mobname` or `command` (section 4);
- a noun is not found by the noun finder in its own room description or in another
  noun's text (a room noun's text other than its own, or a hidden noun's look text):
  an idle line alone does not place a noun (owner 2026-12-08, the same call), so every
  noun is highlighted somewhere a player reads by choice, never only in a line that shows
  at random (hidden nouns excepted). A lit idle word stays lit. The other noun must
  itself be placed: placement is a walk from the description and the hidden nouns'
  look texts through the texts of nouns already placed (`Room.PlacedNouns`, Task 10c),
  so two nouns that only name each other place neither, and a noun named only in an
  unplaced noun's text is unplaced (4004 "grassland", named only by "horizon"; 6135
  "the foundation stone", named only by "the mark");
- (world test) a noun's key is a creature's whole name or the last word of it, in any
  spelling, for a creature the room spawns;
- (world test) a noun or hidden noun key is an item's full name, or an item's noun key
  (owner 2026-12-08, "renamed them").

`dogmud-authoring-content` gains the rule: a new noun must be named in its room
description or another noun's text and fit a deck cell, or carry a label whose words
reach it.

## 4. The writing pass

Done by agents zone by zone on the slice's branch, the guard run on each zone.

**What gets written:**
- labels for groups 2 to 5 (1,063 nouns), the clashes, and the three hidden nouns that
  do not fit;
- the room text or key fixes for the nouns whose full name the description and other
  nouns' text never spell (180 measured by the label guard 2026-12-08 under the owner's
  idle rule, 182 once placement walks from the description, Task 10c; on the basis "The
  content, measured" gives; 45 of them are named today only in an idle line): name the
  noun in full in the description or another noun's text, or rename the visible noun to
  the words the text uses ("the feuding farmers" where the text says "two grizzled
  farmers");
- new keys for the 10 nouns named exactly like an item ("watercress bed" for
  "watercress"), each a section 3 row (owner 2026-12-08, "renamed them");
- rewording of the three literal texts where a noun runs across a line break, so the
  noun sits on one line (6411's "grate" text for "knotted rope", 4179's "shallow creek"
  text for "flat stone", 4169's "mineral seep" text for "mineral seep"; owner 2026-12-08,
  "Pay it");
- the hand-tag conversion: every `fg="itemname"` tag in a room file's description, noun
  text and idle messages is removed (1,391, 2 and 137); a tagged word that is a noun is
  then lit by the finder; a tagged word that is not a noun becomes one, with a short
  description, in every room that shows the text (7 idle words today: 5201 pot, 5216
  song, 5245 tongs, 5247 forge, 5265 bottles, 5282 grass, 4105 bell; the description
  list comes from the conversion), and an idle word made a noun is also named in the
  room description or another noun's text (owner 2026-12-08, section 3). The guard then
  fails on any `fg="itemname"` tag in those fields;
- the other hand colours in the same fields go the same way (owner 2026-12-07, "Keep
  creature names"): 145 plain colour tags in idle lines (cyan 111, yellow 24, white 7,
  and a few others) and 6 invented-colour tags in descriptions (5469 to 5471) are removed
  and their words reviewed like item-name words; `mobname` tags (11 idle, 3
  description), which mean a creature, stay, as do `command` tags.

**Hidden noun keys are never renamed** (owner 2026-12-07, "Both"): a found hidden noun is
stored by key in each player's save (`Character.Discoveries`), so a rename would lose the
find. A label fixes its button text instead.

**Nouns that stand for a creature go** (owner 2026-12-07: "keep the rule, remove the
dupes"; "Drop all, move the lesson"). The drafter removes each one the world test fails and
each the review lists by title. In the newcomer antechamber that is every Dewey noun:
"guide" and "dewey" in 6258, "dewey" in 6259, 6260, 6261, 6262 and 6467 (the question named
four; BAR round 6 found 6260 and 6261 hold one too). Quest 28's look lesson moves
to a scenery noun of 6258. The plan proposes "hands" ("Even your own hands look only
half-there", already lit in the description, and not the "stone" the next step uses); the
owner sees it as a section 3 row.

**The drafter's brief:**
- break at syllables ("chan- nels", "work- bench");
- keep the head noun; add a modifier only where it fits and the head alone would mislead
  in that room;
- for a noun that cannot fit, choose case by case between a short plain word ("letters"
  for "the correspondence") and an abbreviation, and flag each;
- a label says what the noun is called (owner 2026-12-08, section 3): typed, it reaches
  the noun, so a plain word or an abbreviation that is not a word of the key comes with
  an alias entry (`letters: ":the correspondence"`);
- where a shorter noun would read as well, propose a rename: the new key, its new words
  in the room text, and every reference moved with it (quest `noun:` triggers, hidden
  noun `on:`, `:` aliases), following `dogmud-player-copy`.

**The owner's review** is one table per section across all zones (each row names its
zone and room, with an owner column to mark), opened in VS Code:
1. breaks only (the word kept, the break placed);
2. word choice (a word dropped or swapped, abbreviations, clashes);
3. renames and room text edits;
4. new nouns for tagged words that named nothing to look at, and the words of removed
   colour tags;
5. wrong lights (N3): a noun's full name lit where the text means something else (a
   proper name, "The Drowned Lantern" lit as the lantern), in descriptions, noun text
   and idle lines.

The owner marks changes; they are applied before the zone is final.

**Review by sample when a section is long.** Owner, 2026-12-07: "The choices could mean
a lot of reviewing for me. If the words need review are too long, I may ask for a lit to
sample, give my answers, and have the writers try to apply the reasoning rather than
reviewing 1000 items individually." So any section too long to read item by item is
handled in three steps, and the owner picks for each section whether to read it whole
or sample it:

1. **Sample.** A short list drawn to cover the section's kinds of case (short words,
   compounds, possessives, plurals, clashes, abbreviation against plain word, a rename),
   across zones, each with the drafter's choice and the noun's room text.
2. **Rulings.** The owner's answers, with his reasons, are written as principles in
   `docs/worldbuilding/noun-label-rulings.md` (today's items as the examples), so they
   stay enforced for later rooms too, and the drafters re-apply them across the section.
3. **What the rulings do not decide.** The drafters list every item the rulings leave
   open; only that list comes back to the owner, item by item. Nothing else in a
   sampled section needs his review.

## 5. Tests and checks

- The guard in section 3.
- Noun finder table test: key forms (article, case, hyphen, longest first, tag markup
  skipped) and what is never lit (a plural spelling, one word of a longer name, a noun
  across a line break in the text), each seen red once.
- The highlight guard in section 1.
- Deck: the golden record gains noun cells; Look's list order (people, nouns in reading
  order, found hidden nouns); a hidden noun absent before `AddDiscovery` and present
  after; nothing in pitch dark; each noun's line resolved by `look` to that noun.
- The round-build cost guard keeps its bound (never raised).
- Hands-on device pass by the owner and Malia before merge (rooms with many nouns, a
  hidden noun found by search, Market Square's highlights).

## 6. What the plan must settle

| # | Must settle |
|---|---|
| N1 | Each noun's line reaches the noun. Section 1.1 fixes the noun matcher's order; besides it, `look` tries the player's own gear and pack, creatures, exits and a floor item named in full before room nouns. The plan runs the real chain for every shipped noun key (repeated past Go's map order) and asserts it reaches that key; content collisions go to the zone review. If the only fix is a new typed form of `look`, it goes back to the owner first. |
| N2 | The finder's cost: it runs on every room look, every build of Interact's level, and each idle line sent (the one round-path caller, at 3% a round per occupied room). The plan measures allocations of `GetDetails`, of Interact's and Look's levels in the busiest room, and of lighting an idle line, and records them in the PR. |
| N3 | Whether a noun's full name is lit where the text means something else: every capitalised word lit mid-sentence, which may be a proper name ("The Drowned Lantern", an inn, lit as the lantern), for the zone review. (Last-word and plural lights, which BAR round 3 counted at 1,644, are gone with "Full names only".) |
| N4 | The item description highlight: item nouns follow the same finder; the plan lists items whose text gains a highlight it did not have. |
| N5 | Where the hand-tag removal leaves a sentence that only existed to show the tag (Market Square's last sentence); those go to the review table as text edits. |
| N6 | Where the slice sits in the roadmap's table, as an entry under spec 3. |

## Decisions taken without asking

| Decision | Why | If wrong |
|---|---|---|
| The slice is called 3n | 3h was used by the old split the roadmap says section 14 replaced | Rename in the roadmap and plan; nothing else changes |
| Look, search and an unknown verb's noun fallback share one resolver; the fallback keeps its every-word rule | They disagreed on room 4161's "root-gap" (BAR round 8); the fallback reads whole sentences, so a loose match there would act on chatter | Keep three resolvers and accept that search and look can name different things |
| The field is `noun_labels:`, a map beside `nouns:`, holding hidden noun labels too | One place per room; no change to the noun map or the `:` alias convention | A different name is a rename across the written labels |
| A label's line break is written as a space ("ban- ners") | `ShortLabel` already breaks at spaces; a hyphen alone does not steer it (probe) | A different marker needs a layout rule of its own in `internal/buttons` |
| The guard requires every noun to be found in its room text | The owner wants every noun highlighted; a noun the text never names cannot be | Drop that one check; the 180 text or key fixes go (166 before the owner's 2026-12-08 idle rule) |
| ~~The last-word fallback is part of the finder~~ | Overruled 2026-12-07: "Full names only" (rulings list) | |
| Found hidden nouns stay unhighlighted in room text | Unchanged behaviour; the slice does not widen it | Add them to the finder's input per viewer |
| Item descriptions move to the same finder | "Consolidate the code" names one highlighter; item nouns are the same shape | Keep the item highlight exact and list it as the one exception |
| Sampled rulings live in `docs/worldbuilding/noun-label-rulings.md`, and the authoring skill points to it | A ruling is recorded where it is used: the drafters read it, and so does anyone writing a new room | Move them into the authoring skill itself |
| The build waits for 3d to merge | The nouns join 3d's selector | None (3d merged 2026-12-07, `7cd8d645d`) |
| Unplaced nouns sort by their button text, not their key | The player reads the button ("sky", not "the sky") | Sort by key |
| ~~A noun made from an idle word must be found in an idle line the room shows, not in its description~~ | Overruled 2026-12-08: "Neither of those are great outcomes. Add both please" (rulings list): an idle line alone does not place a noun | |
| "Another noun's text" is a room noun's text other than the noun's own, and a hidden noun's look text (`description`); a hidden noun's found line (`hidden_description`) does not place a noun | Both texts counted are lit by the finder when looked at; the found line is sent unlit (`search.go:594`), and a noun's own text is reached only through the noun | Count the found line too, once it is lit; or count a noun's own text |
| The label rule is checked only for a shown noun whose label fits; a label that does not fit is fixed first. "Typing the label" joins a syllable break written at the line break (`buttons.TypedLabel`, beside `FitsAsWritten`) and drops look's leading filler (`TrimLookFiller`) | A left-out noun has no button; an unfitting label has no settled line break to join; one helper beside the fit check keeps the break form in one place | Check every written label, and report the fit and the name together |
| An alias is lit as its target, once | "Whole words, once" applies per noun, not per alias | Light each alias separately |

## Owner exception: `noun_labels` writers (2026-12-08)

The web builder and admin `room noun` cannot set or prune `noun_labels`, and stay so in
this slice. Owner, 2026-12-08: "The web builder stuff can wait until we fix the web
builder... I am the only admin, so can we make that work out of scope for this plan, but
add it to the existing issue for fixing all of the web builder issues&reworking it". The
work is recorded on #377 (Web builder rework arc). Until then a noun either writer adds,
renames or deletes can leave the label guard red in CI.
