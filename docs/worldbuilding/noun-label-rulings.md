# Room nouns and their deck labels: the owner's rulings

The rules for writing a room noun (the `nouns:` and `hidden_nouns:` entries of a room file) and
its short deck label (`noun_labels:`), as the owner ruled them during touch slice 3n (#779,
2026-12-07 and 2026-12-08). Each rule is a principle; the rooms named are examples, not a closed
list. The slice's spec, `docs/superpowers/specs/completed/2026-12-07-touch-room-nouns-design.md`, holds the
full record of every call and its reasoning.

Most of these rules are enforced by a test. The test is named after each rule; a rule with no test
is marked "review only".

## What a noun is

**A noun is a notable thing in the room, never the room itself.** Owner, 2026-12-08: "Why would
square be a room noun for The Market Square? That isn't a notable thing IN the room, that is part
of the description OF the room." Drop the noun when it is the place the player is standing in;
keep it when it is a thing in that place.
- No noun: "the square" in The Market Square (6288), "the lane" in The Guild Lane (6294), the
  road, path or trail the player walks, the clearing or hollow they stand in.
- A noun: "well" in Old Well (4026), "cairn" in The Cairn (402), "the bridge" in The Greenford
  Bridge (6277). A landmark the room is named after is something you walk up to and look at. A
  road seen far off from a hilltop is a thing in view, too.
- Review only: no test can tell the two kinds apart.

**A room has at most 5 nouns; 3 at most is encouraged, for a really interesting room, and most
rooms want fewer.** Owner, 2026-12-08, of The Pike & Lantern (4103) with its 11: "11 nouns is
waaaaaaaaaay too many for a room... Maybe 3 tops, for a really interesting room." Then: "Let's make
the limit 5 and just put guidance in the writing guide for rooms that a max of 3 is encouraged. Trim
the 25 that have 6 or more instead". A noun is a real `nouns:` entry: an alias (`box: ":strongbox"`)
and a hidden noun do not count. Keep the things a player most wants to look at; a plain fixture (a
door, a stair, a bench, a bucket) is named in the description and needs no button. The facts of a
noun you leave out still go into the description (see "Dropping a noun" below). Test (the 5):
`internal/guards/noun_count_guard_test.go`; the 3 is review only.

**A noun never takes the name of an exit or a container of its own room.** Owner, 2026-12-08:
"exits and containers should never be room nouns". `look` reaches the exit or the container first,
so the noun's text could never be read. If the thing needs words, they go in the room
description. Test: `internal/guards/noun_shadow_guard_test.go`.

**A noun never stands for a creature the room spawns.** Owner, 2026-12-07: "We don't need a room
noun for a mob that may or may not be there anyways." Dewey's nouns, the tutorial "dummy" (5227)
and the gate "guards" (446) went. Test: `internal/guards/noun_lines_world_test.go`.

**A noun's key is never an item's full name.** Owner, 2026-12-08, "renamed them": a carried item
named exactly wins over a room noun, so the button would show the item. Name the room's own thing:
"watercress bed" (4148), "mint patch" (4114), "flower buckets" (5603). An item's short name may
match a noun ("Noun wins": `look lantern` reaches the room's lantern). Test:
`internal/guards/noun_lines_world_test.go`.

**One thing, one noun.** Owner, 2026-12-08, "Merge into one": two nouns for the same thing (a
singular and its plural, two names on one text, one text saying "see" the other) become one noun
and an alias, so the deck shows one button and `look` answers to either word:
`reeds: ":reed"`. Review only.

**A hidden noun's key is renamed only with the owner's yes** (owner 2026-12-07, "Both"): quests
and `search` find it by that key. 6435's "fold-seam" became "seam" at his request (2026-12-08,
"pick something else that isn't a hyphenated name please"). A hidden noun is always tucked into a
visible noun of its room (`on:`, #375 rulings 6 and 7; test
`internal/guards/hidden_noun_on_guard_test.go`), so when its anchor is dropped as the room itself,
it moves to a real thing in the room: 6435's shelf went, and the seam now sits in the "underlip"
(owner, "A works fine").

**Dropping a noun never drops what the room says.** Owner, 2026-12-08: "Just because we're
removing the word from the list of room nouns doesn't mean we should be removing it from the
description." Taking a noun out removes its highlight, its button and its `look` paragraph,
nothing else. The word stays in the description, and every fact its text held (where a portal
leads, whose a lockbox is) moves into the description or a kept noun's text. Example: 468's
"portal" noun went, and the description now says the ring leads back to the old arch where
Warden Esk keeps watch. Review only.

## Where a noun is named

**Full names only.** A noun is highlighted only where the room text spells its full name (case
ignored, a leading "the", "a", "an" or "some" optional, a hyphen or a space between its words).
Owner, after asking "Why would we ever light a partial word?": "Full names only". Never inside a
hyphenated compound ("lake" is not highlighted in "lake-wind"), never across a line break or a
paragraph break. Each noun is highlighted once, at its first mention ("Whole words, once"). So a
noun's key is written the way the text writes the thing: "quenching trough", not
"quench-trough".

**A noun is named in the room description or in another noun's text.** An idle line alone does
not place it (owner 2026-12-08, "Neither of those are great outcomes. Add both please"). The other
noun must itself be placed, so two nouns that only name each other place neither. Test:
`internal/guards/noun_label_guard_test.go`.

**The highlight means you can look at it, in all room text** (owner 2026-12-07, "make them
nouns"). A word coloured as a noun in a description, a noun text or an idle line is a noun of
that room. Room text carries no hand colour tags except creature names and commands ("Keep
creature names"). Test: `internal/guards/noun_label_guard_test.go`.

**Watch for the same word meaning something else.** The first full-name match is the one
highlighted, so a sentence that uses the noun's word for another thing earlier steals the
highlight: "sell out well before midday" lit the well (5602); "The Drowned Lantern" (an inn's
name) lit the lantern (5205). Reword the earlier sentence. A capitalised name that is the thing
itself ("the Old Citadel" for the citadel) is fine. Review only.

## The deck label

**A label says what the noun is called.** Owner, 2026-12-08, the same call. Typing the button's
words, a syllable break joined ("Ban- ners" is typed "banners"), reaches the noun, and they are
the words of the noun's key (or one alias) in order with words left out, keeping the last word:
"Stone" for "the welcome stone" (6055), "Pipe rack" for "iron pipe rack" (5713). Not "Old" for "old well", not
"Bucket" for "old well". A word that is not a word of the key needs an alias, so the room answers
to it: "Box" for "strongbox" comes with `box: ":strongbox"`. Test:
`internal/guards/noun_label_guard_test.go`.

**A label fits a deck cell: two lines of six characters.** The line break is written as a space:
`ban- ners` shows "ban-" over "ners". Break at a syllable; a one-syllable word too long to break
("shelves", "strongbox", "freight") takes a plain word the room's text already uses, with an
alias ("Shelf", "Box", "Goods"). Owner, 2026-12-07: "It's just going to depend. We may even have
a few we'll want to just rewrite the room and room noun copy for." Labels start with a capital
letter ("Capitalise first letter"). No two nouns of a room show the same label. Test:
`internal/guards/noun_label_guard_test.go`.

**A noun that fits as it is needs no label** ("Accepted as-is": the deck's own break, on whole
words, is the label).

## Naming a noun to a player

The button's screen-reader text and look's lines name a noun as "the <key>", leaving "the" off a
key that already starts with an article or with a capital letter ("You look at Elgar's grave:").
A possessive common noun takes "the" ("You look at the jeweler's bench:"; owner 2026-12-08, "yes,
drop that rule for the possessive").
