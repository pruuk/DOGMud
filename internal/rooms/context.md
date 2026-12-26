# Rooms Package Context

## Overview
The `internal/rooms` package is the core world management system for GoMud, handling all aspects of game world rooms, zones, and spatial relationships. It provides comprehensive room functionality including dynamic loading/unloading, ephemeral room creation, biome management, and complex room state tracking.

## Key Components

### Core Room Structure (`rooms.go`)
- **Room struct**: The main room entity containing all room data and state
- **Room properties**: Title, description, exits, items, NPCs, players, and environmental settings
- **Special room types**: Banks, storage rooms, character creation rooms, PvP areas
- **Dynamic state**: Player/mob tracking, visitor history, temporary data storage
- **Room features**: Containers, signs, skill training areas, spawn points
- **Room text by channel**: `SendText` is the audio channel and is never
  sight-gated. `SendTextVisual` gates each recipient by
  `messaging.CanSeeClearly` / `CanSeeShapes` and anonymizes for infrared-only
  observers. `SendTextVisualWithAudio` gives the unsighted an audio variant.
  `SendTextUnsighted(cat, txt, excludeUserIds...)` is that audio half on its
  own, for a caller whose visual half travels separately
  (`messaging.SendTrio`'s `ObserverSound`, the spell-disruption senders in
  `internal/hooks`); `txt` must name nobody.
  `VisualSnapshot()` returns a `VisualSnapshot` (user id to
  `messaging.SightDecision`) of what every player in the room can see now
  (`MobVisualSnapshot()` is the same decision for the NPCs, by instance id:
  the senders reach players only, and `actions.LearnSecretExitWatching` reads
  it to act on what an NPC onlooker saw, #781 ruling 14);
  `SendTextVisualToSnapshot(snap, cat, txt, names, excludeUserIds...)`
  delivers a line to exactly the players in the room now who were in the
  snapshot, each at their recorded decision, names hidden at shapes. That
  reader filter is `SnapshotReaders(snap, excludeUserIds...)`, an
  `iter.Seq2` of user and decision, with `MobSnapshotReaders(snap)` its NPC
  twin; both ToSnapshot senders and `actions.LearnSecretExitWatching` range
  over it. Owner
  rule (2026-10-05): a line announcing a change to the room's light lands
  with the state everyone was in BEFORE the change, so take the snapshot
  first, make the change, then send. Its sound twin,
  `SendTextVisualWithAudioToSnapshot(snap, cat, visualTxt, audioTxt,
  excludeUserIds...)`, is `SendTextVisualWithAudio` judged against a
  snapshot: a reader recorded at `SightNone` hears `audioTxt`. The departure
  lines use it (#456, owner ruling 2026-10-09: a mover is seen by the light
  they carry on their own way out; arrivals stay judged after the move). Both
  visual-with-audio senders share one per-reader body,
  `deliverVisualElseAudio`. Lighting plan 5d uses `SendTextVisualToSnapshot` for a
  darkness's start line, #447 for every equip and remove room line; #220
  added `hood` and the end line of a light or darkness that runs out or is
  cancelled. Those end lines go out at the next prune, after the record has stopped counting, so the
  snapshot is kept in this package's end-line store
  (`end_line_snapshot.go`): `KeepEndLineSnapshot(rec, roomId, snap)` keeps
  one for a record (the hooks round ticks call it just before the Trigger the
  record runs out on, with `Room.EndLineRoundSnapshot()`, the one snapshot
  of that room per round, taken before any light or darkness in it has run
  out that round and shared by every record that runs out there that round),
  `KeepEndLineSnapshotsBeforeRemoval(c, conditionId)`
  snapshots the holder's room for a record about to be removed early
  (`usercommands` cancel calls it), `TakeEndLineSnapshot(rec, roomId)` hands
  it to the prune (nil when none was kept or the holder is now in another
  room), and `ClearEndLineSnapshots()` drops the rest (and the round's room
  snapshots) at the end of the prune. A watcher's decision is frozen from
  the snapshot until the line is sent. The store's doc comment lists the
  removal paths that keep no snapshot and why.
  The two as-lit senders this replaced, which judged every reader against a
  stand-in lit room, are deleted. All the
  visual senders share one per-recipient body, `deliverVisual`.
  `SendTextVisualHidingNames` is `SendTextVisual` for a line that names an
  event's parties: a shapes-only observer reads each name as "a figure". It is
  the observer half of `messaging.SendTrio`; `ParticipantSight(userId)` is the
  other half.
  `SendTextHidingNames(cat, txt, names, hide messaging.NameHider,
  excludeUserIds...)` is an AUDIO-channel sender for an authored line that
  names who made it (a rally, a howl, NPC speech): heard by everyone whatever
  they can see, with each of `names` rewritten per listener by `hide` at that
  listener's `messaging.ParticipantSight`. `hide` is `messaging.HideNames` for
  a sound ("Something lets out a roar!") and `messaging.HideSpeakerNames` for
  speech ("Someone says, ..."). There is no lit-room shortcut, which is how
  the deleted `mobcommands.sendAudioRoomText` named a speaker to a blinded
  listener; never deafen-filtered, because NPC lines are authored content
  (owner ruling 6, sight gates slice 5b).
  `SendCommunicationHidingNames(cat, txt, names, excludeUserIds...)` is a
  player's speech to the room: every listener hears the words, the speaker's
  name hidden by `messaging.HideSpeakerNames`, and every message marked
  `IsCommunication` so the Deafened moderation filter still applies.
  `SendVisualCommunicationHidingNames(cat, txt, names, excludeUserIds...)` is
  `SendTextVisualHidingNames` for a player's free-form text that is seen
  rather than heard (a free-form emote): the same sight gate and name hiding,
  also marked `IsCommunication` so a deafened player is still spared. Only
  the shared bodies in `internal/actions` call these three
  (`speech_wrapper_guard_test.go`, internal/guards).
  `SendTextCommunication` keeps two callers now: `actions.Shout`'s adjacent-
  room line (a player shouting next door) and the AI companion's `ask` line
  (`modules/aicompanion/listeners.go`); NPC speech never uses it, going
  through `SendTextHidingNames` unfiltered instead so a moderated player
  still hears quest content.
  `SendTextToExits(txt, isQuiet, excludeUserIds...)` queues one RoomId
  message, prefixed `(From <exit>) `, into every neighbouring room with an
  exit back, all sharing one exclude list. It delegates to
  `SendTextToExitsExcluding(txt, isQuiet, exclude func(tgt *Room) []int)`,
  which asks `exclude` once per such neighbour and puts its answer on that
  room's messages only; an ambient say's echo uses it to leave out each
  neighbour's over-budget listeners (#317, `actions.MobActor.EchoExclude`).
  The neighbours and their exit back come from `ForEachAdjacentRoom`, whose
  callback gets the `ExitTo` (key, printed name, secret flag). A quiet line
  skips a neighbour where no player hears quiet lines
  (`Character.HearsQuiet`, the delivery hook's rule) before any split. The
  lines are `HeardLines(back, named, nearby, exclude)` (#781, owner ruling
  16): through a secret exit back, the named line addressed to the players
  there who know it (`events.Message.OnlyUserIds`, #781 D43, so a stranger
  who walks in before delivery cannot read it) and `(From nearby) ` to
  everyone else (excluding the knowers), each only when someone reads it.
  `SendTextCommunicationTo(txt, onlyUserIds, excludeUserIds...)` is
  `SendTextCommunication` with that allow-list (a player's shout next door
  naming a secret exit). An ordinary exit costs one `IsSecretExit` lookup and
  sends one named line, as before. Hearing teaches nothing.
- **Naming a creature**: `FindByNameSeenBy(viewer, name, flags...)` skips
  every creature `viewer` does not perceive (`characters.Character.Perceives`)
  before matching, so a hidden creature cannot be named and does not count
  toward `2.name`. `FindByName` is the unfiltered form for staff tools and mob
  callers. `PerceivedMobOrdinals(viewer) map[int]int` numbers twins among the
  mobs `viewer` perceives that stand here, in room order (#779 D19); `look`'s
  roster and the touch deck's labels both read it. `GetMobDuplicateIndex`
  counts every mob, hidden ones included (combat and narration lines call it).
  A listed player or mob carries one posture suffix: `(asleep)` for
  the Sleeping flag, else `(sitting)` for `position.Sitting` (#637).
  Why a character moved rides the `RoomChange` event as `Cause`
  (`events.MoveCause`: `CauseOther`, the zero value, `CauseWalk`, `CauseFlee`).
  `MoveToRoom` and `AddMob` pass `CauseOther`; `MoveToRoomBy(userId, toRoomId,
  cause)` and `Room.AddMobBy(mobInstanceId, cause)` name it. Only `Go` and a
  player's flee should name `CauseWalk` or `CauseFlee`, and `actions.RelocateMob`
  passes its caller's cause to `AddMobBy` (the fork guard pins the files that
  name `CauseWalk` and `CauseFlee`, not who calls these functions).
  `internal/follow` steps followers only after a `CauseWalk`.
  Nobody arrives seated: `MoveToRoom` (every player move) and `AddMob` (every
  mob room entry) call `Character.StandForMove`, which stands a sitter
  silently, so every move path, present or future, is covered there.
  Entering the world (`MoveToRoom` with `isSpawn` true) into a room that no
  longer exists lands the player at the start room, with a WARN, instead of
  nowhere: the login path does not check `MoveToRoom`'s error (2026-11-07,
  when the Shadow Realm's unreachable room 75 was deleted and The Void, -1,
  became that zone's root).
  The boot's "No Entrance" check (`loadAllRoomZones`) warns about any room
  no exit leads into, except those in `noEntranceByDesign`, each listed with
  how players reach it (the tutorial room, an instance template, the
  ferries). `RoomsWithoutEntrance()` returns what the last load warned
  about; `internal/guards/no_entrance_guard_test.go` holds the shipped world
  to none.
  `RemoveMob` (every way a mob leaves a room: a move, a despawn, a death)
  calls `users.(*UserRecord).CloseMenuWithMob` for each player in the room,
  so a talk menu with that NPC closes at once (#375 phase 1 playtest).
  The "Also here" listing (`roomdetails.go`) reads the same
  `Perceives` rule, with no pet requirement, and then the viewer's
  `messaging.ParticipantSight` in the room (lighting plan 5c): at shapes every
  entry, players, mobs and pet alike, is `messaging.UnseenFigure(SightShapes)`
  with no adjective, all in `VisiblePlayers` so the template's mob color
  cannot sort them; at none both lists are empty. `VisibleCorpses` (the
  "On the Ground" corpses) follows the same sight (#428, #276): at shapes one
  entry per corpse, mob or player, reading `Corpse.NameAt(SightShapes)`
  ("corpse of a figure"), with no corpse-kind color and no count by name; at
  none no corpses.
- **Corpse names by sight** (`corpse.go`): `Corpse.NameAt(d)` is a corpse's
  name in a line written for one reader: `DisplayName()` at clear sight, else
  "corpse of" plus `messaging.HideNames` of the dead one's name, for every
  kind of corpse. `Corpse.ObservedName()` is the form for a line a per-reader
  name hider rewrites (`SendTextVisualHidingNames`, `messaging.SendTrio`)
  with `Character.Name` among the hidden names: "corpse of <name>", or the
  special `CorpseName`. A mob-corpse or user-corpse tag is not an identity
  tag, so `Anonymize` never hides a corpse name; pass the name. A name with
  its own article (#572): `DisplayName()`, the ground listing and
  `FindCorpseIndex` share `corpseStem`, which drops it ("2 Culvert Slime
  corpses"); `ObservedName()` lowercases it ("corpse of a Culvert Slime"),
  which the name hiders also match.
- **Corpse matching by sight (#435):** `FindCorpseIndex(searchName, viewer)`
  and its value-copy twin `FindCorpse(searchName, viewer)` match at the
  viewer's `ParticipantSight` in the room. At clear sight (or a nil viewer, a
  system lookup) by name, newest first, as before. Below it every corpse, mob
  or player, answers only to the word "corpse", newest first and countable
  (`2.corpse`), so typing a name cannot confirm whose corpse it is. At every
  sight the word the corpse line shows, `RemainsWord` ("remains", `corpse.go`),
  stands for "corpse" (`look remains`, `2.remains`; `corpseSearchName`
  rewrites it), so the word a player reads reaches the corpse. A room noun
  named `remains` (room 5300) still wins in `look`, which checks nouns first.
- **Corpse serials (#779 D16):** `AddCorpse` gives each corpse the next
  `Corpse.Serial` from a process-wide counter (never saved, as corpses are
  not). `Corpse.ShorthandId()` is the id form `corpse!<serial>`
  (`CorpseRefPrefix`), which `FindCorpseIndex` reads first: one corpse in this
  room or none, at every sight, through another corpse's removal by slice
  index. `RemoveCorpse` of a numbered corpse matches by serial. Any text
  starting `corpse!` is the id form; a bad serial names nothing.
  `Corpse.Listed()` is the one rule for which corpses `look`'s ground listing
  (and `actions.VisibleHere`) shows.
- **Corpse methods take a pointer.** A `Corpse` holds a whole `Character`
  (about 10 KB), and the touch deck asks each corpse for `Listed`,
  `ShorthandId` and `NameAt` on every build (guard 9), so every `Corpse`
  method has a pointer receiver. Loop over `r.Corpses` by index
  (`c := &r.Corpses[i]`), not `for _, c := range`, which copies each one.
- **One assess per player (#617):** `Corpse.AssessedBy` lists the user ids
  that have assessed a corpse; `WasAssessedBy(userId)` and
  `MarkAssessedBy(userId)` read and set it. `usercommands.Assess` refuses a
  repeat, because each reading trains Manifestation. Mark through
  `r.Corpses[idx]`, never a `FindCorpse` copy.
- **Corpse decay line (#276):** "The corpse of <name> crumbles to dust." goes
  out through `SendTextVisualHidingNames` with `ObservedName()` and the dead
  one's name hidden, the same shape as every other corpse line: a shapes
  reader reads "The corpse of a figure crumbles to dust.", a reader who sees
  nothing reads nothing.

### Room Management System (`roommanager.go`)
- **RoomManager**: Singleton manager for all room operations and caching
- **Memory management**: Automatic loading/unloading of rooms based on occupancy
- **Zone management**: Organizing rooms into logical zones with metadata
- **Zone creation**: `CreateZone` refuses any name `ValidateZoneName` refuses
  (letters, numbers, spaces and underscores only) before it touches the
  disk, since the zone's folders are named after it; `build zone` and GMCP
  `Build.Zone.Create` both reach it. `RenameZone` checks the new name the
  same way.
- **File system integration**: Room data persistence and template loading
- **Cache optimization**: Room file path caching and efficient lookups
- **Template room zones** (`template_zones.go`, #375 3b): `TemplateRoomZone(id)`
  and `TemplateRoomZones()` read every template room's zone from boot.
  `ZoneConfig.RoomIds` holds only rooms in memory (rooms load lazily), so use
  these, never `GetAllZoneRoomsIds`, for "which zone is this room in". Built in
  `loadAllRoomZones`, kept current by `addRoomToMemory`, `MoveToZone`,
  `RenameZone` and `DeleteRoomTemplate`; ephemeral ids are never indexed. `areas.LoadDataFiles` and the quest engine's `zone:` filter
  read it.

### Room Details and Presentation (`roomdetails.go`)
- **RoomTemplateDetails**: Rich room information for client rendering
- **Dynamic content**: Visible players, mobs, corpses, and exits
- **Environmental context**: Day/night cycles, lighting, biome effects
- **User-specific views**: Personalized room information based on character state
- **Room alerts**: Special notifications for banks, storage, character rooms,
  the start room (`AlertBank`, `AlertStorage`, `AlertCharacterRoom`,
  `AlertStart`) and each active mutator's `AlertModifier` text. They are bare
  text, never padded: `descriptions/room` centres each between two rules as
  wide as the reader's screen (`centerlines`, owner 2026-11-10).
- **NPC talk marker** (`npcmarker.go`): `rooms.NpcMarker func(viewerUserId int,
  mob *mobs.Mob) string` is a hook installed at boot (`wireConversationHooks`
  in the root package, and by `internal/conversation`'s init). `GetDetails`
  prefixes a mob's name with the result (`FormattedName.Marker`), only when the
  viewer's `ParticipantSight` is `SightFull`; at Shapes or None the roster is
  figures or empty. It replaced the unused `Mob.QuestFlags` star (#375 R9).
- **Description modifiers**: `descriptionWithModifiers` applies each active
  mutator's prepend, append or replace text BEFORE the wrap, and
  `wrapDescriptionParts` lights each part's nouns, wraps it, balances the
  noun tags per line, then colours each line, so a long modifier (the
  sanctuary line) wraps with the description and beside the minimap (#455).
- **Naming a noun in a line**: `NounWithThe(key)` is the one "the" rule
  wherever a noun is named (owner 2026-12-08, "yes"): the key as written when
  it has its own article (`items.NameWithoutArticle`) or opens with a capital
  letter, else "the " + key; a possessive common noun takes "the" ("the
  jeweler's bench"; owner 2026-12-08, "yes, drop that rule for the
  possessive").
  `NounWithTheLit(key)` is the same phrase with the name in the noun tag and
  the article outside it. Look's header and room line, the mob look, `get`'s
  refusal, every search line and the companion's fixture emote call them.
- **Noun highlighting** (`noun_find.go`, 3n): `FindNounSpans(text, nouns)`
  is the one answer to "where is this noun lit" (`NounSpan{Start, End,
  Key}`, in text order); the highlighter, the deck's reading order, the
  label guard and the report tools all read it, a room through
  `Room.TextNounSpans`. Full names only (owner 2026-12-07, "Full names
  only"): the key less a leading "the", "a", "an" or "some", case ignored,
  a hyphen and a space matching each other, whole words, never inside a
  hyphenated compound and never across a line break; longer names claim
  first, and an alias entry is found by its own words but lights its
  target, so each noun is lit once. `HighlightNouns` wraps those spans in
  the noun colour and is the game's one noun highlighter for room text;
  `HighlightItemNouns` lights an item's nouns only where the text is the
  key as written (`Character.FindItemNoun` matches exactly). The old
  per-line `highlightNouns` and `GetDescriptionFormatted` are gone.
  `Room.HighlightText` (the finder,
  `FindNounSpans`, through `HighlightNouns`) lights each noun once, at its
  first full-name mention in a part's unwrapped text, never inside tag
  markup nor inside a kept tag (`KeptRoomTextTags`: `command`, `mobname`;
  `IsKeptRoomTextTag(name)` is the test the finder, the label guard and
  `tools/noun_tag_convert` share).
  `ColourTags(text)` is the one reading of an `<ansi ...>` open tag and its
  fg value, attributes in any order: the finder blocks a kept one through
  its close, and the label guard fails any other in room text. `BalanceNounTags` then closes a noun tag the wrap split at the
  line's end and reopens it on the next line, so every line holds whole
  tags before any modifier colour pattern (which leaves whole tags alone)
  and before the minimap joins the line: nouns stay highlighted under a
  recolour (wildfire), inside a coloured modifier, and never rewrite a map
  tag's attribute (#455). Before the wrap, `HoldNounContractions` moves a
  noun's close tag past a contraction straight after it ("lake's"), which
  `util.SplitString` would otherwise break as "lake'" and "s", or past a
  run of spaces and punctuation it glues to the word unlit ("saplings (",
  room 4160), and
  `ReleaseNounContractions` puts it back after (trimming a held run's
  trailing space only at a fold, never at a paragraph's end, as
  `util.SplitString` does; `WrapLitText` wraps each paragraph on its own so
  release knows the last line), so lighting never moves a
  fold (`TestShippedRooms_LitDescriptionsWrapAsUnlit` holds it over the
  shipped rooms). `WrapLitText(text, width)` is the one chain (hold,
  `util.SplitString`, release, balance) for any lit text:
  `wrapDescriptionParts` and look's noun and item texts call it, and the
  one-wrapper guard allows it by name (owner 2026-12-08, "yes, please do").
  It and all three helpers go when #1012 folds `util.SplitString` into
  `messaging.WrapAnsi`, which reopens tags itself; #1012 checks that
  `WrapAnsi` keeps such a contraction whole.
- **Naming in full**: `NameForm(s)` is the one form two names are compared
  in when a player names a thing in full: `items.NameWithoutArticle`, then
  `util.NounNameForm` (lower case, hyphen as space, one space, apostrophes
  dropped). The finder itself folds with `util.NounFold`, which keeps
  apostrophes so "we'll" never reads as "well". `NamedExactly(name,
  typed)` is the one full-name comparison (typed less a `#N` or `N.`
  instance mark, both sides in `NameForm`): look's own-item, floor-item and
  creature steps, the deck's figure check (`NounLeftOffDeck`) and the
  noun line world test call it.
- **Noun lookup**: `FindNoun` resolves what a player typed to a noun key
  and description: exact key, data alias (`board: ":floorboard"`), a word
  of a multi-word name, singular/plural spellings; it is lenient for `look`
  and settles for any one word it recognises. `NounNamedBy` returns the key
  only when every typed word is a word of one of that noun's names, so a
  sentence that mentions a noun names nothing. Its words compare in
  `NameForm` (a leading article optional, case and apostrophes ignored), so
  `potters wheel` and `potter's wheel` both name `the potter's wheel`, as
  look's `FindLookNoun` reaches it. Its word test is `WordsOfNames(phrase,
  names...)`, which the 3n label guard also runs over a hidden noun's key;
  a noun's names are `NounNames(key)` (the key and its alias keys). The
  label guard also holds a label to `ShortensName(phrase, names...)`: one
  name's words in order with words left out, keeping the head noun (its
  last word), so "Old" or "Well old" is no label for "old well" (Task 10d).
  Quest triggers match on it
  (`questengine.EventDetails.RoomNoun`), so a quest written with the room's
  noun key accepts every name the room accepts.
  A hyphen matches a space on both sides (`util.NounHyphenFold`): the room
  text may show `nave-lamps` for the key `nave lamps`, and `look nave-lamps`
  finds it; a key typed exactly as authored (`bench-vise`) is taken as is
  first. `FindNoun` folds the keys and alias targets (`foldedNouns`), runs
  the lookup (`findNounIn`) and maps the result back to the authored key;
  `NounNamedBy` and the hidden-noun match (`findHiddenNounIn`, over the
  found keys only, in `FindLookNoun`) fold the same way.
- **The whole phrase first** (3n, spec section 1.1): `findNounIn` tries
  `namedInFull` before any single word, so "hearth marks" is the hearth
  marks, never the hearth by its first word. `namedInFull` takes a key equal
  to the phrase as typed (an exact `bench-vise` beats `bench vise`), then a
  key whose `NameForm` is the phrase's, then a singular or plural spelling
  of a key unless the phrase is a word of another key ("grave" reaches
  "Elgar's grave", not "graves"); an alias names its target, and keys are
  tried sorted so a tie resolves the same way every time.
  `Room.NounNamedInFull(char, phrase)` runs it over the visible nouns, then
  over the hidden nouns `char` has found (`hidden` reports which): a noun
  named in full beats an own item, creature or player not named in full
  (owner 2026-12-07, "Noun in full wins"; "Noun wins" for an item's short
  name), and a found hidden noun named in full beats a word of a visible
  noun ("Both"). `Room.FindLookNoun(char, phrase)` is what `look <phrase>`
  reaches among the nouns: `NounNamedInFull`, then `FindNoun`, then the
  fuzzy hidden match over the found keys only, so an unfound key never
  shadows a found one. Look, search (`actions.FindSearchFeature`), the
  deck's line check and the noun guards resolve through `FindLookNoun`;
  the unknown-verb nudge (`usercommands.featureNamedBy`) takes
  `NounNamedInFull` and then the strict `NounNamedBy`, so a sentence names
  nothing.
- **Look's chain and the deck's nouns** (`noun_order.go`, 3n):
  `TrimLookFiller` is the one look trim (a leading `at`/`in`/`inside`, then
  `the`; the player look, the mob look and the `look_at` event call it).
  `LookObjectBeforeNouns(char, phrase) LookObject` is the one statement of
  look's steps between the creatures and the nouns (sealed crate, visible
  container, known exit, its direction alias); `actions.ResolveLook` calls
  it. `NounShadowed` runs it on `TrimLookFiller(key)` and again on that
  without its article (`items.NameWithoutArticle`, so "a lockbox" beside
  the container "lockbox" is shadowed), and
  `NounLeftOffDeck(char, key, figures)` adds a figure named exactly the key
  (`NamedExactly`); `SpawnedMobNames` gives data-only checks their figures.
  `LookObjectOfKey(char, key)` is the `LookObject` behind a `NounShadowed`
  answer (which container or exit takes the noun's name, for the Task 12
  report), and `NounStandsForCreature(key, creature)` is the owner's creature
  rule (the creature's whole name or last word, either number) the world test
  and the report share. `Room.PlacedNouns()` (`noun_find.go`) is each noun the
  finder places by a walk from the description and the hidden nouns' look
  texts through the texts of nouns already placed (an idle line alone does
  not place one, and two nouns naming only each other are placed by
  neither), read by the label guard and the report.
  `NounReadingOrder` lists the noun keys (aliases out) in the order the
  finder places them in the description, then the rest by
  `NounButtonText` (the `noun_labels:` entry, `Room.NounLabels`, else the
  key without its article; a label that trims to nothing counts as none). `HiddenNounKeys` is the one sorted hidden list
  (look, search and `hiddenNounKeysKnownTo` walk it), and
  `HiddenNounKnownTo` the one found check (look, search, the nudge and the
  touch deck call it).
- **What a room noun may be** follows the owner's rulings in
  `docs/worldbuilding/noun-label-rulings.md`, the authority on them: a noun
  is a thing in the room, never the room itself; never the name of an exit
  or container of its own room (owner 2026-12-08); never a creature the room
  spawns nor an item's full name; two nouns for one thing become one noun
  and an alias; and dropping a noun never drops what the room says. The
  guards in `internal/guards` hold the testable ones:
  `noun_count_guard_test.go` (at most five nouns a room, counted by
  `NounReadingOrder`),
  `noun_shadow_guard_test.go` (exits and containers, by `LookObjectOfKey`),
  `noun_lines_world_test.go` (every noun button's line reaches its noun;
  creature and item names), `noun_label_guard_test.go` (placement, label
  fit and words, no hand colour tag) and `noun_highlight_guard_test.go`
  (`noun_find.go` is the one writer of the noun tag around room text).
  This package's own `roomdetails_noun_wrap_world_test.go` holds that
  lighting never moves a fold of a shipped room.
- **Shared with the tools**: `RoomFilePattern` (`save_and_load.go`,
  `[0-9]*.yaml`) is the room files boot loads; the 3n world checks,
  `internal/devtools` and both noun tools read rooms with it.
  `WrapProse(body, width)` and `ProseWrapWidth` (`prose_wrap.go`) are
  exported for `tools/noun_tag_convert`, which re-folds a description
  paragraph at the width a room save uses; the one-wrapper guard allows
  `internal/rooms.WrapProse` by name, as a file-format fold, not text sent
  to a player.

### Biome System (`biomes.go`)
- **BiomeInfo**: Environmental definitions affecting room behavior
- **Lighting system**: Dark areas, lit areas, and visibility mechanics
- **Environmental effects**: Symbols, descriptions, and special properties
- **Item requirements**: Biomes that require specific items to navigate safely
- **Dynamic loading**: File-based biome definitions with validation

### Room Lighting (`lighting.go`, `light_trim.go`, graded scale, plans 1 through 6 of the lighting arc)

`Room.LightLevel() int` is the light accessor every consumer reads. It
reports light on a continuous -100 to 100 scale, composed from three kinds
of term on one operator, the sum of linear brightness
(`internal/lightscale.Combine`, rebuilt by lighting plan 6 so no sum or
fraction of real light can read below 0):

1. **The sky**: `internal/gametime.CelestialLight()` (sun plus moons, one
   value for the whole world per round), attenuated by this room's sky
   fraction and then by `mutatorSkyFilter()`, the product of every active
   mutator's `SkyLight` fraction (1 when clear; weather multiplies it down).
   A room with no sky gets a term of 0, which adds nothing.
2. **The room's own lamp**, if it has one, as it burns at this hour
   (`lampValue(lampsLit)`). A room's `lamp:` override burns at all hours. A
   biome lamp burns at all hours unless the biome sets `streetlamp: true`
   (`BiomeInfo.StreetLamp`, `BiomeInfo.LampAt(lampsLit)`; lighting plan 6,
   owner ruling O4 as amended): then it joins only while
   `gametime.LampsLit()`, which is night OR the clear-sky
   `CelestialLight()`, attenuated by the dimmest street-lamp biome's sky
   fraction, rounding to a level below `LightDimBelow`, a lamplighter
   working by eye, so a midwinter 08:00 (day, sky about 40) keeps its lamps
   and a street never reads below faces for the round its lamps go out.
   `LoadBiomeDataFiles` and `SeedBiomesForTest` register that fraction with
   `gametime.SetStreetLampSkyFraction` (`registerStreetLampSky`; the
   smallest `SkyLightFraction` among biomes with `StreetLamp` and a lamp, 1
   when there is none). Weather never
   enters it, so every street lamp lights and goes out in the same round,
   and the North Gate arch lantern's `dusk_to_dawn` tree reads the same
   test (`time_of_day period: lamplit`). `city_thoroughfare` (52) and
   `city_backstreet` (35) set it; `interior`, `ether` and `spiderweb` do
   not. Once its sky shows faces a street reads its daylight alone.
3. **Every light anyone present carries, one term each** (lighting plan 5a).
   `carriedTerms(exclude)` makes one pass over `r.mobs` and `r.players`,
   reading each bearer's `Conditions.LightAndDarknessSources()` through
   `Condition.LightNow`, so a hooded or trimmed-off source adds nothing and
   two torches are a little under one doubling step brighter than one.
   Before 5a any light lifted the room to a flat `DimBelow`; the
   `FindHasLight` find flag that test used is DELETED.

**The floor (lighting plan 6, owner ruling O3).** The combined light of any
real light (above 0) reads at least `LightRealMinimum` (3) before darkness
is subtracted, so a sliver of starlight through a crack never rounds to the
same 0 as a sealed cave. `LightTerms.Light` carries the floored value. A room
with no light at all reads exactly 0; the old `-Inf` branch that turned "no
light" into 0 is gone, because a combine of nothing already reads 0.

4. **Every darkness anyone present carries** (lighting plan 5d), from the
   same pass. Darknesses combine among themselves on the same sum (two of 50
   take 58) and the combined darkness is SUBTRACTED from the combined light
   in points. That subtraction is the only way a room reads below 0 (owner
   ruling O1), down to the -100 clamp. The guard
   `lighting_no_natural_negative_test.go` (internal/guards) holds every shipped room at 0 or
   above at every sampled hour, season, moon and weather with no darkness
   present.

The composition is layered so a trim can leave one source out, and both
clock reads (the celestial light and `gametime.LampsLit()`) are injected so a
test needs no global clock: `composeLight(cfg, celestial, lampsLit,
skyFilter)` calls `composeLightExcluding(cfg, celestial, lampsLit, skyFilter,
exclude)`, which calls `composeWithFixtures(cfg, celestial, lampsLit,
skyFilter, carried, dark, fixtureLight, fixtureDark)`. `composeWith(cfg,
celestial, skyFilter, carried, dark)` is the fixture-free test core and
composes with every street lamp lit. `LightTermsAtForTest(celestial,
lampsLit, skyFilter)` (`test_helpers.go`) exposes the composition to a
cross-package golden, whose caller works out `lampsLit` with
`gametime.LampsLitAt(night, celestial, gametime.StreetLampSkyFraction(), cfg)`
on its own sample.

**Trimming (`light_trim.go`, plan 5a; darkness plan 5d).** `(*Room).TrimLightFor(c)`
trims every adjustable, unhooded light AND darkness record `c` holds to `c`'s
own eyes. A light takes the least cut from full strength that keeps the room
under `messaging.LightTrimTarget(c.NightVisionStrength(), cfg.DazzleAbove)`,
solved by `lightscale.Trim` against `LightTerms.Light` with the target raised
by `LightTerms.Dark` (a light in a darkened room may run brighter before it
dazzles, ruling D3). A darkness takes the least cut that keeps the room at or
above `messaging.DarknessTrimTarget(strength, InfraReach(), cfg.BlindBelow)`,
solved by `lightscale.TrimDarkness` against the light and the other darkness
(ruling D2). A fresh cast or equip is full strength until the next move.
Sources trim in held order, whatever their kind, after a pre-pass sets them
all off. It is the ONLY
trim trigger: `MoveToRoom` (`roommanager.go`) and `AddMob` (`rooms.go`) call it
once the mover is in the room. Nobody already present re-trims when someone
arrives, and nothing re-trims on a round tick, so a room that brightens or
darkens around a standing bearer leaves their light as it was.

Plan 4 deleted the old `-2..2` `LightMod` bridge entirely; a mutator now
only ever dims the sky, never adds a light of its own. Every weather
mutator is `outdooronly`, and `ActiveMutators` skips those in an indoor
biome, so weather never dims a roofed room. Of the indoor biomes only
`fort` and `interior` have any sky at all, plus two `dungeon` rooms that set
their own (`stillwater/5106` and `thornwall_city/5105`, `skylight: 0.1`), so
they are the only rooms this choice affects.

`Room.IsLit() bool` reports whether a normal observer can see anything at
all here (`LightLevel() >= cfg.BlindBelow`). It reads `configs.Lighting`
via `configs.GetLightingConfig()` rather than `GetBalanceConfig()` on
purpose: sixteen hand-rolled call sites used to copy the whole 424-field
`Balance` struct to check one threshold, and `IsLit` collapsed all of them
onto itself.

**`(*Room) LightTerms() LightTerms`**, added by lighting plan 3d, reports the
same light broken into the terms `LightLevel` combines, for a caller that
needs to know WHY the light is what it is: `Level` (identical to
`LightLevel()`, both come from the shared `composeLight`), `Sky` (the sky
term after fraction and the weather filter, 0 when the room has no sky),
`SkyFilter` (the product of the active mutators' `SkyLight` fractions, 1
when clear), `Lamp`/`HasLamp` (the lamp as it burns now: a street lamp is
`HasLamp` false while `gametime.LampsLit()` is false, a day whose sky
shows faces on every lamplit street), `Carried`, and (plan 5a) `Raw`. Since lighting plan
5d `Raw` is the NET light `Level` rounds (`Light` minus `Dark`), and three
fields carry the parts: `Light` (the combined light after the plan 6 floor,
0 when nothing lights the room; both trims solve against it), `Dark` (the
combined darkness, 0 when nobody carries one) and `Darkened` (someone
carries a darkness, as `Carried` means someone carries a light). Since plan
6 no `LightTerms` field is ever `-Inf`.
`internal/lightnotice` is the one consumer: it compares two `LightTerms`
snapshots to name which term moved and so which cause to report for a band
change. `LightTerms` and `LightLevel` share one computation
(`composeLight`), so a caller reading both never risks the two disagreeing.

**`(*Room) DepartureSight(observer, mover *characters.Character)
messaging.SightDecision`** (2026-10-17) is what `observer`, standing in the
room, makes out of `mover` leaving it: `messaging.ParticipantSight` against
the room lit as if `mover` still stood in it (their carried lights and
darknesses counted once, whether or not the move has already taken them
out of the occupant list). It is the follow gate (owner ruling 2026-10-17):
`internal/follow`'s one step rule moves a party member or a `follow <name>`
follower only when it is not `SightNone`, so an
unlit follower follows a lit leader and nobody follows an unlit leader in
true darkness. The mover's light counts on their way out, as the
departure-line ruling of 2026-10-09 has it.

**`(*Room) DepartureSnapshot(mover *characters.Character) VisualSnapshot`**
(#375 phase 0) is `VisualSnapshot` with `mover`'s own carried light counted in
the room, whether or not `mover` has already left it: what each player here
makes out of `mover` leaving, the room-wide twin of `DepartureSight`. Deliver
a line with `SendTextVisualToSnapshot`. `actions.BreakOffMenuToFollow` uses it
for the line to the room a follower leaves.

**Sky fraction and lamp are both `*float64`/`*int` POINTERS, on both
`Room` and `BiomeInfo`, because zero is meaningful for both.** A cave's sky
fraction is genuinely `0` (no sky reaches it at all) and must be
distinguishable from "unset," which reads as a fully open sky (`1.0`). The
YAML keys are `skylight` and `lamp`:

- `BiomeInfo.SkyLight *float64` / `BiomeInfo.Lamp *int` are the biome
  default, read through `SkyLightFraction()` / `LampValue()` (`biomes.go`).
- `Room.SkyLight *float64` / `Room.Lamp *int` (`rooms.go`) **override** the
  room's biome when set. Both carry `instance:"skip"`, matching `Biome`, so
  an ephemeral instance of a room inherits its template's lighting rather
  than persisting its own. `Room.Validate` holds them to the biome's rules
  (`BiomeInfo.Validate`): a sky fraction is 0 to 1 and a lamp 0 to 100,
  because a lamp is light and below 0 is magical darkness only (lighting
  plan 6, owner ruling O1); a negative lamp would silently read as unlit, so
  it fails the load. `lighting_no_natural_negative_test.go` pins the shipped
  data too.
- **Exit names fit a button** (owner ruling 18, 2026-11-26).
  `Room.Validate` refuses a named exit longer than `exit.MaxNameLetters`
  (6 letters; compass words exempt) through `checkExitNames`, so a long name
  fails the boot with the room and exit named, and `SaveRoomTemplate` refuses
  it before writing, so no builder save reaches disk with one
  (`exit_name_length_test.go`).

  Plan 3b gave the world a wider biome vocabulary instead of reaching for
  this override in most of the cases that once seemed to need it: a brick
  sewer vault, a wrecked ship's interior and a web-choked lair each got
  their own biome (`sewer`, `interior`, `spiderweb`) rather than a
  room-level number. **The `lamp` override ships on fifty-two rooms**
  (grep `^lamp:` under `_datafiles/world/dogmud/rooms`): the thirteen
  indoor rooms of the merchants slice and #708 described below, the
  fourteen "rooms that promise light" of lighting plan 6 (below), the
  nine of the 2026-10 fixes below, and sixteen older ones.
  The sixteen older rooms are the three-room Planar
  Oasis (`instance_planar_oasis/500{3,4,5}.yaml`), which first set
  `lamp: 38` against `ether`'s biome lamp of `60` because its room text
  reads "Shapes move in the heat haze, some are mirages, some are not," so
  a fully lit oasis would contradict its own description, and since
  2026-10-09 sets `lamp: 52`, dim twilight (owner); ten rooms from plan 3c-1
  carrying the same `lamp: 38` against a biome that otherwise ships none:
  seven `dungeon` rooms in New Plymouth's buried Old Quarter
  (`new_plymouth_old_quarter/60{21,26,27,30,31,33,35}.yaml`), one `sewer`
  room under the docks (`new_plymouth_docks/5509.yaml`, the chandlery's
  lamp-glow reaching down the stair), and two `road` rooms on the
  riverside track (`new_plymouth_outskirts/54{78,80}.yaml`, security lamps
  where the track meets the wall and the docks); and three more rooms from
  plan 3c-2, each carrying `lamp: 38` where its own text names something
  other than a burning lamp: 6250 The Greenford Road
  (`the_confluence/6250.yaml`, `road` biome, a security lamp just outside
  the Confluence's East Gate, the owner's wall-lamp ruling), 5000 The Rift
  Chamber (`thornwall_city/5000.yaml`, `dungeon` biome, pulsing wall
  runes) and 6443 The Chrysalis Workshop (`stillwater/6443.yaml`,
  `dungeon` biome, pale green shard glow), the last two by the owner's
  3c-2 ruling that a steady glow someone works by counts as light. Each is
  a room whose own text names a light source; every other room in the Old
  Quarter, the sewer pocket and the two new `dungeon` rooms' neighbours is
  dark (all three biomes ship `skylight: 0.0`). The riverside track is the
  exception: `road` and `river` both ship `skylight: 1.0`, so 5478 and
  5480 (the lamped rooms) and 5479 the Ford (plain `river`, no lamp) are
  all open to the sky by day; the lamp on 5478 and 5480 only matters after
  dark.

  **Rooms that promise light (lighting plan 6, owner ruling O7).** Rooms
  that are structurally dark but whose text names a light got one, as the
  owner's review page approved: fourteen room lamps at all hours (3109 35,
  310 35, 503 45, 488 30, 317 50, 314 40, 6032 45, 204 60, 497 60, 498 64,
  493 30, 6200 30, 301 28, 496 28) and nine sky fractions for openings that
  let daylight in (3101 0.50, 5255 0.50, 6403 0.35, 6411 0.25, 490 0.25,
  4127 0.25, 3102 0.20, 6407 0.15, 6404 0.10). The test
  `lighting_promised_light_rooms_test.go` (internal/guards) pins every value.

  **The 2026-10 fixes.** The three holding cells (`thornwall_city/5105`,
  `stillwater/5106`, `instance_jail_cell/5107`) carry `lamp: 35` so a
  prisoner can see (#298). Six Pothole Coulee rooms the newbie quests send a
  player to practise in carry `lamp: 50` so the practice works at night:
  5289 Thornbrake, 5291 Carrion Flat, 5305 Star Chamber, 5354 Echoing
  Narrows, 5356 The Sounding Floor, and 5351 The Long Terrace, which also
  sets `skylight: 0.7`.

  **The `skylight` override ships on twenty-five rooms** (grep `^skylight:`
  under `_datafiles/world/dogmud/rooms`): the nine of plan 6 above, the Long
  Terrace, the two Amber Valley rooms of #708, and thirteen more: two
  holding cells and the eleven merchants-slice shop rooms below. The cells,
  new in plan 3c-2,
  are the holding cells beneath Thornwall's guard barracks
  (`thornwall_city/5105.yaml`) and Stillwater's constabulary
  (`stillwater/5106.yaml`), both `dungeon` biome (`skylight: 0.0` by
  default) set to `skylight: 0.1`. Each cell's own text names a window slit
  admitting a bar of daylight; the owner's ruling was a room-level fraction
  rather than new code, since the existing sky-tracking math already reads
  it as shapes by day and dark at night.

  **Shop rooms inside buildings (merchants slice, 2026-09-30; #973,
  2026-11-30).** The merchants slice found eleven shops in inns, taverns,
  mills, a smithy, a chandlery and a trading post authored with an outdoor
  biome, so the lighting 5b shop sight gate refused their keepers at night,
  and gave each room the `interior` biome's light as overrides
  (`skylight: 0.15`, `lamp: 50`) while leaving `biome:` alone; #708 did the
  same for Amber Valley's 6061 and 6062. That left them printing outdoor
  weather and the season line by the hearth (and the quayside rooms on
  `water` cost a swim to cross). Owner ruling 2026-11-30 (#973): a room
  inside a building takes no weather. So all twelve outdoor-biome ones are
  now `biome: interior` with no overrides: 423, 424 (`watchers_crossing`),
  4045 (`north_road`), 5378 (`north_road_north`), 5448, 5449
  (`kingsbarrow_vale`), 6061, 6062 (`amber_valley`), 6114, 6116, 6252
  (`the_confluence`) and 6280 (`greenford`). The guard
  `indoor_rooms_take_no_weather_test.go` fails any room lit at or below
  interior's sky on a biome that is not indoor. Street and stall keepers
  carry an Oil Lantern instead, which is mob content, not a room override.
  The guard `shop_night_trade_guard_test.go` (internal/guards) asserts
  every shop keeper can trade at night while awake, so a new dark shop
  fails the build.

  `fort`'s old granularity gap, sharing one sky fraction between
  an open yard and a buried vault, is gone: plan 3c-1 moved fort's open
  portions (the burst-open watch room, the roofless shrine, the cracked
  dome) out to `ruins`, so the eight rooms still biomed `fort` are all
  fully enclosed. One of them, 5245 The Coulee Smithy, carries the shop
  room override above, since `fort` ships no lamp.

### The shipped biome vocabulary (plan 3b)

Every room's `biome:` field names one of the biomes below (`biomes.go`
loads each `_datafiles/world/dogmud/biomes/*.yaml` file). `skylight` is the
sky attenuation fraction `SkyLightFraction()` applies (`0.0` blocks the sky
entirely, `1.0` lets it straight through); `lamp`, where a biome sets one,
is a flat light floor from `LampValue()`, independent of the sky. A biome
with no listed lamp has none: its light is sky alone (plus whatever a
carried light or the room adds).

| Biome | skylight | lamp | Meaning |
|---|---|---|---|
| `sewer` | `0.0` | none | A brick vault under a city; no sky and no fixture of its own. Ships with New Plymouth Sewers |
| `interior` | `0.15` | `50` | A built structure with its own light: a house, a wrecked ship's cabins, a temple's interior rooms, a crafting hall, an arena's vaulted chambers |
| `dense_forest` | `0.25` | none | Canopy thick enough to matter, split out of `forest`'s rooms |
| `plains` | `1.0` | none | Open grassland, fully open sky |
| `river` | `1.0` | none | Flowing water, fully open sky |
| `ether` | `0.0` | `60` | Outside the world; time-invariant. Character creation, the shadow realm, the planar oasis |
| `spiderweb` | `0.0` | `45` | A web-choked lair. Declared before plan 3b but held zero rooms until this plan gave it the Foldweave |
| `city_thoroughfare` | `0.95` | `52` | A city's main streets, squares, markets and gates. Street lamps (`streetlamp: true`, lit at night and while its clear sky is too dim for faces) hold it in the faces band at any hour in clear weather, day or night: the lamps go out only once its daylight alone reads faces (`lighting_street_lamp_no_dip_test.go`). Added by plan 3c-1 |
| `city_backstreet` | `0.95` | `35` | A city's lanes, alleys, courts and yards off the main ways. No main-street lamp reaches them; their own dim street lamps (`streetlamp: true`, lit with the main streets') leave a normal eye reading shapes, not faces, after dark. Added by plan 3c-1 |
| `ruins` | `0.75` | none | A roofless building: takes weather and sky like open ground, a little shaded by whatever walls still stand, dark at night. `movementcost: 1.0` for the rubble underfoot. Added by plan 3c-1 |

**`city` is gone from the dogmud world.** Plan 3c-1 split New Plymouth's
156 `city` rooms and plan 3c-2 (in two PRs, 3c-2a and 3c-2b) sorted the
remaining 268 across `the_confluence`, `greenford`, `thornwall_city`,
`stillwater`, `hartcharn`, `kilnreach_works` and `pothole_coulee` into
`city_thoroughfare`, `city_backstreet`, `interior`, `dungeon`, `road` or
`ruins`. `city_thoroughfare` and `city_backstreet` are the vocabulary now:
a thoroughfare reads faces at any hour in clear weather (its street lamp
while the lamps are lit, its own daylight once they are out), a backstreet
has none and reads shapes after dark. `biomes/city.yaml`,
`weather/climate/city.yaml` and the `city:` emote pool key are all deleted
from `_datafiles/world/dogmud`, and all 12 zone-configs that defaulted an
unauthored room to `city` now default to `city_backstreet`.
`internal/rooms/no_city_biome_test.go` guards the deletion: it fails if
any dogmud room file still reads `biome: city` or any zone-config still
reads `defaultbiome: city`. The upstream `default` world is untouched and
keeps its own `city` biome and climate key; `default` ships no weather
data folder of its own, so it falls back to the built-in `"city"` profile
in `modules/weather/sim/climate.go`, which plan 3c-2 deliberately left in
place for exactly that reason.

**`house` is deleted.** Plan 3b folded its rooms into `interior` along with
every other room that was really an indoor space wearing an outdoor biome:
the Crash Site's interior rooms (previously `cave`), the temple's interior
rooms and `new_plymouth_crafting`'s rooms (both previously `city`), and
`instance_arena`'s rooms (previously no biome at all, falling through to
the synthetic default). `house.yaml` and its climate file no longer exist;
a reference to either describes deleted content.

**`GetVisibility()` and `legacyVisibility()` are GONE.** Plan 1 shipped
`GetVisibility` as a call-through to the old three-value (0/1/2) model, kept
as `legacyVisibility` while `LightLevel` bridged onto it with three fixed
constants (`LightDark`/`LightRoomOnly`/`LightFull`). Plan 3a deleted all of
it: `LightLevel` now composes light from the sky, lamp and carried
sources directly, with no bridge and no three-value model underneath. If
you find a reference to `GetVisibility`, `legacyVisibility`,
`LightDark`, `LightRoomOnly` or `LightFull`, it describes deleted code.
Every consumer, including `internal/messaging`'s `RoomVisibility`
interface, reads `LightLevel()` (or `IsLit()` for a plain lit/dark
question).

### Spawn Management (`spawninfo.go`)
- **SpawnInfo**: Comprehensive mob and item spawning system
- **Spawn configuration**: Mob templates, items, gold, and containers
- **Respawn mechanics**: Time-based respawning with configurable rates
- **Message**: a mob entry's `message` is sent (`SendTextVisual`,
  `CategoryRoomEntry`) when that mob RESPAWNS in `Prepare` with players in
  the room, ONLY if the entry sets `narraterespawn: true` (owner, #620: most
  shipped messages were written as scenery; opt each in once it reads as an
  arrival); a first spawn, a mob placed elsewhere by its schedule, and a
  hidden spawn stay quiet. Item and gold entries never send it. Until #620
  the field was parsed and read by nothing.
- **Spawn customization**: Level modifications, hostility, scripting overrides
- **InstanceTier** (`yaml:"-" json:"-"`): the authored stat-pool multiplier
  kept by `ScaleSpawnStatPools`; picks a paid-instance mob's gold rate
- **Quest integration**: Quest flags and condition assignments for spawned entities
- **Spawn index** (`spawn_rooms.go`, #375 phase 4): `SpawnRooms(mobId)` lists
  the template rooms whose spawninfo place a mob template, sorted, nil when
  none does. A quest destination falls back to it when no live copy of the NPC
  is perceived. Built in `loadAllRoomZones`, replaced for a room by
  `SaveRoomTemplate`, dropped by `DeleteRoomTemplate`; ephemeral rooms are
  never indexed. The slice is shared: do not change it (slices are replaced,
  never edited in place, so a reader's copy stays valid).

### Container System (`container.go`)
- **Container**: In-room storage with locking mechanisms
- **Item management**: Adding, removing, and searching container contents
- **Lock system**: Difficulty-based locks requiring skills to open
- **Recipe system**: Crafting recipes that trigger when ingredients are present
- **Temporary containers**: Time-limited containers that despawn automatically
- **Hidden containers**: Optional `Hidden` bool field hides container until discovered via search
- **Discovery tracking**: Per-player tracking of which containers have been discovered

### Ephemeral Rooms (`ephemeral.go`)
- **Dynamic room creation**: Runtime creation of temporary room copies
- **Chunk management**: Efficient allocation of ephemeral room ID ranges
- **Memory optimization**: Automatic cleanup when rooms are no longer needed
- **Zone duplication**: Creating temporary copies of entire zones
- **ID mapping**: Tracking relationships between original and ephemeral rooms
- **Same copy**: `SameEphemeralCopy(a, b)` is true when both rooms are
  ephemeral and in one chunk (one `CreateEphemeralRoomIds` call, so one zone
  instance); quest guidance uses it to count an NPC standing in an instance
  only for a player in that instance
- **Copy of a template**: `CopyOfIn(template, near)` returns the copy of
  room `template` in the same copy as the ephemeral room `near`, and false
  when `near` is not ephemeral or that copy holds no such room; the respawn
  hook uses it to wake a route 1 player in their own tutorial copy's
  Proving (plan 3c O23)

### Zone Instance Options (`instances.go`)

`CreateZoneInstance` (legacy, existing callers unchanged) now delegates to:

```go
func CreateZoneInstanceWithOpts(
    zoneName      string,
    goldPaid      int,
    ownerUserId   int,
    authorizedUsers []int,
    overworldRoomId int,
    opts          ZoneInstanceOpts,
) (*ZoneInstance, error)
```

- Returns the registered `*ZoneInstance` (its `EntryRoomId` is the
  ephemeral entry room) or an error.
- `ZoneInstanceOpts{SuppressReturnPortal bool}` — when `true`, the
  auto-added `return` exit (`instanceReturnExitName`, at most
  `exit.MaxNameLetters` letters by owner ruling 18, 2026-11-26; it was
  "return portal") is **not** created. Use this for
  confinement instances (e.g. instanced jail cells) where the occupant
  must not be able to walk out; lifetime is controlled by explicit
  teardown rather than portal expiry.
- `CreateZoneInstance(zoneName, goldPaid, ownerUserId, authorizedUsers, overworldRoomId)`
  passes a zero-value `ZoneInstanceOpts` (i.e. portal created as before),
  so all existing callers are unaffected.

**Gold-paid scaling (`ScaleSpawnStatPools`, `InstanceMobGold`):**
Every ephemeral room of an instance (cloned zones and the Planar Oasis cube
from `GenerateOasisCube` alike) goes through `ScaleSpawnStatPools`, which
REPLACES each spawn's `StatPool` (authored as a tier multiplier: 1 regular,
2 tough, 4 boss) with `goldPaid * mult`, capped at `InstanceStatPoolCap`, and
keeps the multiplier on the runtime-only `SpawnInfo.InstanceTier`. Each room
is then stamped with `gold_paid` and `instance_gold` temp data, the latter
copied from the zone-config's opt-in `InstanceGold` (`instance_gold: true`,
set today on `instance_arena` and `instance_planar_oasis` only). At spawn,
`Room.Prepare` sees `gold_paid > 0` with `instance_gold` true and sets the
mob's gold to `InstanceMobGold(goldPaid, InstanceTier)`, replacing template
gold and any gold a mob instance save restored: `InstanceGoldPer100Regular/Tough/Boss` gold per 100 paid (tier 1 or
less, 2-3, 4+), with the entry clamped to `InstanceStatPoolCap / tier`,
rolled within `+-InstanceGoldVariancePct` via `util.Rand` (so
`util.SetRandForTest` replays it), never below 1 when the base is at least 1.
Rooms without `gold_paid`, and paid rooms of a zone that does not opt in
(Crash Site Interior, the jail cell), keep template gold. The opt-in is not
on the GMCP zone editor form; `buildZoneUpdate` copies the loaded config
before applying form fields, so a save keeps it.

**Confinement zones and `CheckPortalTimers`:**
A zone whose YAML sets `portal_duration: none` is **skipped** by
`CheckPortalTimers` — no TTL eviction and no "portal collapsing" warning
messages. This is the explicit "no-TTL" sentinel. Note that an **empty**
`portal_duration` field is auto-filled to `"30 real minutes"` by
`ZoneConfig.Validate()`, so omitting the field does NOT disable TTL —
you must set it to `none` explicitly. Such zones must be torn down
explicitly (e.g. via `TryEphemeralCleanup` called from the owning
subsystem's release/despawn path). The `instance_jail_cell` zone template
uses this pattern: its lifetime is owned entirely by `internal/justice`
(arrest creates, release or player-despawn destroys).

## Hidden Object Discovery System

### Overview
Rooms can contain hidden objects (containers, nouns) that are invisible until players discover them via the `search` skill. This system supports world-building secrets, optional exploration, and discovery-based puzzle elements.

### HiddenNoun Structure
```go
type HiddenNoun struct {
    Description       string // What `look <noun>` shows after discovery
    HiddenDescription string // Text appended to room description for discoverers
    On                string // Optional room feature this secret is tucked into (yaml `on`)
}
```

**Field meanings:**
- `Description` — Rich text shown when player runs `look <noun>` after finding it
- `HiddenDescription` — Flavor text appended to the room description when a discoverer enters the room (e.g., "You notice strange scratchmarks on the wall here.")
- No formal parent link; references to parent objects are pure prose (e.g., "gouged into the wooden wall")
- `On` (yaml `on`, #375 phase 3a) names the room feature the secret is tucked into. `search <feature>` rolls only the secrets whose `On` names it, at the easier feature difficulty; a plain `search` rolls every hidden noun at the room difficulty. `hidden_noun_on_guard_test.go` (internal/guards) checks that each `on` names a real feature.
- `Room.GetRandomExitWhere(keep)` is `GetRandomExit` restricted to exits `keep` accepts (secret and locked exits are still excluded first); flee passes the quest gate check through it (#588).
- `SetOriginalRoomIdForTest(roomId, templateId)` registers an instance copy for cross-package tests of template-room matching and returns a cleanup func.
- Hidden nouns are stored on `Room.HiddenNouns map[string]*HiddenNoun`
- Marked `instance:"skip"` in the YAML schema — always loaded from template, never overridden by instance saves

### Container Hidden Field
```go
type Container struct {
    // ... other fields ...
    Hidden bool // If true, container is invisible until discovered
}
```

**Behavior:**
- When `Hidden` is `true`, the container doesn't appear in room descriptions or `look` output
- After a character discovers it via `search`, that character sees it; others
  still do not until they find it themselves
- Discovery is tracked per character in the character's discovery map
- **The rule lives in one place (#442):** `Room.ContainerVisibleTo(char, name)`
  (exists, and not hidden or discovered by `char` in this room; a nil `char`
  sees no hidden container) and `Room.FindVisibleContainerByName(char, input)`
  (`FindContainerByName` limited to those). Every command, the GMCP room view
  and search's "still to find" loop call them; the guard
  `TestHiddenContainerRuleIsWrittenOnce` fails on a hand-written copy
- The container noun in the room description should be subtly highlighted with `<ansi fg="itemname">noun</ansi>` for discoverability hints

### Authoring Convention
When writing hidden noun descriptions:
1. Reference parent objects in prose, not via formal links — e.g., "You see strange markings gouged into the **wooden wall**" rather than `parent: wall`
2. Keep `description` focused on the hidden object itself
3. Keep `hidden_description` brief (1-2 sentences) for room ambiance
4. Template-driven design: hidden nouns come from `rooms/zone/roomid.yaml`, not instance saves

## Key Features

### Dynamic World Management
- **Memory efficiency**: Rooms load/unload based on player presence
- **Visitor tracking**: History of who has visited rooms and when
- **State persistence**: Automatic saving of room changes and contents
- **Zone organization**: Logical grouping of related rooms

### Environmental Systems
- **Biome integration**: Environmental effects on room behavior and appearance
- **Day/night cycles**: Time-based lighting and atmospheric changes
- **Weather integration**: Biome-based weather effects and descriptions
- **Lighting mechanics**: Dark rooms, light sources, and visibility

### Interactive Elements
- **Containers**: Lockable storage with crafting recipe support
- **Signs**: Player-created messages and room annotations
- **Skill training**: Designated areas for character skill development
- **Special services**: Banking, storage, and character management rooms

### Spawn and Population
- **Flexible spawning**: Mobs, items, and gold with complex configuration
- **Respawn timing**: Configurable respawn rates and conditions
- **Population limits**: Preventing overcrowding through spawn management
- **Per-mob stat pools**: Mob difficulty set via `statpool` in mob YAML or per-spawn `statpool`/`statpoolmod` in room spawn info (zone-level autoscaling was removed in Phase 21)

### Performance Optimization
- **Chunk-based ephemeral rooms**: Efficient temporary room management
- **Lazy loading**: Rooms load only when needed
- **Memory cleanup**: Automatic removal of unused rooms and data
- **Cache management**: File path caching and lookup optimization

## Files

| File | Purpose |
|------|---------|
| `rooms.go` | The `Room` type and its core behaviour |
| `roommanager.go` | The room registry, load/unload, and lookup |
| `end_line_snapshot.go` | The end-line snapshot store (#220): a `VisualSnapshot` kept per light or darkness record that ran out or was cancelled, for its end line at the prune |
| `lighting.go` | `Room.LightLevel()`, `Room.IsLit()`, `Room.LightTerms()` (plan 3d), and the sky/lamp/mutator/carried-light and carried-darkness composition (`composeLight`, `composeLightExcluding`, `composeWith`, `carriedTerms`; darkness plan 5d) |
| `light_trim.go` | `Room.TrimLightFor` (lighting plan 5a, darkness 5d): trims an arrival's adjustable lights and darknesses to their eyes; called from `MoveToRoom` and `AddMob` only |
| `save_and_load.go` | Room YAML + instance-save persistence, `restoreSkipTaggedFields` |
| `prose_wrap.go` | Re-folds long prose into wrapped `>` block scalars on template save; `WrapProse` and `ProseWrapWidth` exported for `tools/noun_tag_convert` |
| `noun_find.go` | The noun finder and one highlighter (3n): `FindNounSpans`, `HighlightNouns`, `HighlightItemNouns`, `Room.HighlightText`, `Room.PlacedNouns`, `NameForm`, `NamedExactly`, `NounWithThe`/`NounWithTheLit`, `KeptRoomTextTags`, `ColourTags`, and the lit-text wrap chain (`WrapLitText`, `HoldNounContractions`, `ReleaseNounContractions`, `BalanceNounTags`) |
| `noun_order.go` | The deck's nouns and look's steps before them (3n): `NounReadingOrder`, `NounButtonText`, `TrimLookFiller`, `LookObjectBeforeNouns`, `NounShadowed`, `LookObjectOfKey`, `NounLeftOffDeck`, `NounStandsForCreature`, `SpawnedMobNames` |
| `roomdetails.go` | Assembled per-look detail payload |
| `known_exits.go` | `KnownExits` and the known-exit filters: the one rule for the exits a character knows (#781) |
| `npcmarker.go` | The `NpcMarker` hook: the viewer's talk marker before an NPC's name (#375) |
| `zoneconfig.go` | Per-zone `zone-config.yaml` (including `non_cartesian` and the `instance_gold` opt-in) |
| `zone_lifecycle.go` | Zone create/delete lifecycle |
| `zone_rename.go` | Zone renaming and the reference rewrites it implies |
| `zone_activity.go` | Per-zone activity/occupancy tracking |
| `planes.go` / `instance_planes.go` | Plane coordinate handling |
| `placement.go` | Coordinate placement helpers |
| `adjacency.go` | Room adjacency queries |
| `biomes.go` | Biome definitions and lookup |
| `exit`-adjacent: `sign.go` | Room signs |
| `container.go` | Room containers |
| `lock_memory.go` | Exit and container lock state kept in memory across an unload within one boot, and `ExitLockAt` (#781) |
| `corpse.go` / `corpse_roundrobin.go` | Corpses and fair-share corpse looting |
| `baubles_untaken.go` | Found baubles left lying untaken for `BaubleUntakenHours` (24) vanish: `removeUntakenBaubles`, run from `RoundTick` (rooms with players) and `Prepare` (before a visitor sees the floor); records `baubles.MarkVanished` |
| `spawninfo.go` / `spawninfo_validate.go` | Room spawn lists and their validation |
| `spawn_rooms.go` | The mob spawn index: `SpawnRooms(mobId)`, the template rooms that place a mob (#375 phase 4) |
| `instances.go` / `ephemeral.go` | Instanced and ephemeral rooms |
| `cubegen.go` | Generated cube/maze room structures |
| `memory.go` | Memory reporting for the admin report |
| `test_helpers.go` | Test fixtures (`SeedRoomsForTest`, `SeedBiomesForTest`, `UnloadRoomForTest` for a cold room without the unload save (it remembers lock state as the real unload does), `ForgetRoomsLoadedDuringTest(t)` so a test that looks up an unindexed room such as -1 does not grow `GetAllRoomIds` for later tests) |

### An indoor biome must be classified for weather prose

`BiomeInfo.Indoor` (`biomes.go`) is read by the weather module to pick a prose
class, not just to gate outdoor-only mutators. A biome with `indoor: true`
must appear in exactly one of the two classification maps in
`modules/weather/content/emotes.go` (`undergroundBiomes` or
`surfaceIndoorBiomes`), or it silently serves prose about roofs and
windowpanes inside a cave. `modules/weather/content/biome_coupling_test.go`
fails the build on a miss, but it lives in that package, so a rooms-only test
run will not catch it. See `modules/weather/content/context.md` for the full
three-class design.

### Prose folding on template save

`SaveRoomTemplate` marshals through `marshalRoomTemplate` (`prose_wrap.go`), not
`yaml.Marshal` directly. Authored rooms wrap prose in folded (`>`) block
scalars; loading one joins its lines with spaces, so the in-memory value is a
single long line and yaml.v2 re-emits it as a literal (`|`) block holding one
enormous line. `marshalRoomTemplate` re-folds `description`, `nouns`,
`hidden_nouns` and `idlemessages` at 78 columns.

The binding constraint is round-trip fidelity: `load(save(room))` must return
the prose byte for byte. Only a folded scalar does that, and only with the right
chomping (`>` when the value carries a trailing newline, `>-` when it does not).
The code refuses to fold anything it cannot prove safe (interior newlines, runs
of spaces, tabs, leading/trailing spaces, tokens wider than the line) and
verifies the finished document by parsing it back, falling through to plain
yaml.v2 output on any doubt. It deliberately does NOT switch the whole marshal
to yaml.v3, which would re-indent every sequence in all 1386 room files.

### Instance saves vs. `instance:"skip"`

Room instance data in `rooms.instances/` **overlays** the YAML template on
load, so a stale instance save shadows template edits. The exception is fields
tagged `instance:"skip"`: `SaveRoomInstance` does not write them, and
`restoreSkipTaggedFields` (`save_and_load.go`) copies them back from the
template after the overlay is applied.

**`Room.SpawnInfo` is in that skip category** — a spawn-list edit takes effect
on the next room load with no wipe needed. Check the struct tag before assuming
a field is shadowed.

### Instance saves are two-phase (chunk 3.6b-1)

`SaveRoomInstance` no longer writes the file itself. It is now the synchronous
composition of two halves, and the split is what lets autosave stop freezing the
world:

- **`PrepareInstanceWrite(r Room) (savequeue.PendingWrite, error)`** does
  everything that reads live state: load the template, run the reflection diff,
  marshal. Returns immutable BYTES. Caller must hold the world lock.
- **`savequeue.Commit(p)`** does the durable write, or the delete when
  `p.Data == nil`. Touches nothing but the bytes and the path, so it can happen
  later, on a different tick.

3.6a measured the write as 95.3% of a dirty room's save cost, which is why the
split is worth having: only prepare stays under the lock. Measured after:
1000 fully-dirty rooms went from 5980 ms to 120 ms of lock-held cost.

`SaveRoomInstance` still exists and still means "save this room NOW and tell me
if it failed", because unload, the builder, shutdown and copyover all need that.

**A prepared write must be CANCELLED by anything that takes ownership of the
file** (guard G2), and that set is larger than "everything that calls
`SaveRoomInstance`". These three delete room data directly and each cancels:

| Path | Why it bypasses the save function |
|---|---|
| `ClearRoomCache` | drops the room from memory with no save at all |
| `DeleteRoomTemplate` | `os.Remove`s the template |
| `DeleteZone` | `os.RemoveAll`s `rooms.instances/<zone>/` wholesale |

`DeleteZone` cancels from its `doomed` list BEFORE the removal, for the same
reason that list exists: once the directories are gone, `LoadRoomTemplate` reads
from disk and returns nil for every one of those rooms.

**`LoadRoomTemplate` is uncached** — a disk read and YAML parse per call, and
`PrepareInstanceWrite` calls it per room per autosave cycle. That is roughly
64% of what prepare costs. Template caching is a known separate slice; until it
lands, prepare cost tracks file I/O rather than CPU.

### `Room.DefusedExits` — persisting a disarm without shadowing

`Room.Exits` is skip-tagged, which meant a player disarming an exit lock trap
saw the trap return on the next restart (`Room.Containers` is *not*
skip-tagged, so the container branch of the same `defuse` command persisted
correctly — two branches of one command with opposite guarantees).

`DefusedExits []string` is the narrow escape hatch: a list of exit **names**
only, not skip-tagged, so it round-trips through the instance save.
`(*Room).MarkExitTrapDefused(name)` clears the live trap and records the name;
`(*Room).applyDefusedExits()` re-clears them in `LoadRoomInstance` **after**
`restoreSkipTaggedFields` has rebuilt `Exits` from the template.

This cannot reintroduce shadowing: every exit property — destination, lock
difficulty, exit message, oneway/secret — is still sourced wholly from the
template on each load. The instance file cannot add, remove or redirect an
exit; its only power is to clear `Lock.TrapConditionIds` on an exit the template
already defines, and a name that no longer matches an authored exit is a
silent no-op. Do **not** "simplify" this by removing the `instance:"skip"` tag
from `Exits`.

### Lock state across an unload (`lock_memory.go`, #781)

Every relock gets a new combination (owner ruling 2026-11-25), and a lock's
combination comes from its `RotationSeed` and `UnlockedRound`
(`gamelock.Lock.Rotation`). Neither survives an unload by itself: `Exits` is
skip-tagged, so a reloaded exit lock comes back at the template's seed, and
`UnlockedRound` is never saved, so an open exit or container comes back
locked at the rotation it was opened at. Either would bring back a retired
combination.

`rememberLocks` records the `Lock` of every exit and container that has a
lock, open or not, when a room leaves memory (`removeRoomFromMemory`,
`ClearRoomCache`, so also every forced `addRoomToMemory` from `BuildRoom`,
`ConnectRoom` and `SaveRoomTemplate`, and `UnloadRoomForTest`);
`restoreLocks`, called from `addRoomToMemory`, takes the record back and puts
`RotationSeed` and `UnlockedRound` onto the lock of the same name, leaving
difficulty, traps and interval as loaded. Ephemeral rooms are skipped.

This is session state, not living state: lock solutions die at a restart
(the boot-rerolled seed, `util.LockSequence`), so the record lives in memory
only and is never written to disk. `ExitLockAt(roomId, exit, difficulty)`
reads an exit's lock and never touches disk: the live room, else the record,
else a lock of the caller's difficulty at rotation 0, which is the template's
because no template sets `rotationseed` on an exit
(`internal/guards/exit_rotationseed_guard_test.go`). The mapper uses it
(`knowsExitLock`). `SaveRoomTemplate` keeps that true: builders save the live
room, so it writes the file from `templateLocksAtRest`, a copy with every exit
lock at `RotationSeed` 0 (the `Exits` map is shared with the live room, which
keeps its rotation).

## Dependencies
- `internal/characters`: Character and mob management
- `internal/items`: Item system integration
- `internal/mobs`: NPC spawning and management
- `internal/exit`: Room connection and movement system
- `internal/gametime`: Time-based mechanics and scheduling
- `internal/mutators`: Room effect modifiers
- `internal/conditions`: Status effects in rooms
- `internal/configs`: Configuration management
- `internal/lightscale`: The graded light scale's combine/attenuate arithmetic
- `internal/fileloader`: Data file loading system
- `internal/baubles`: `UntakenLimit` and `MarkVanished` for the untaken sweep (baubles imports only configs, items, mudlog and util, so there is no cycle)

## Usage Patterns
- Room loading through manager functions with automatic caching
- Player/mob tracking through room occupancy methods
- Dynamic content through spawn system and container management
- Environmental effects through biome integration
- Temporary content through ephemeral room system

## Testing
Comprehensive test coverage in `*_test.go` files covering:
- Room loading and caching mechanisms
- Spawn system functionality
- Container and lock mechanics
- Ephemeral room creation and cleanup
- Visitor tracking and room state management

## Width

Every sender passes `UserRecord.WrapWidth()` as the pipeline's width.
`GetDetails` wraps the description to the viewer's `WrapWidth()`, and to
that less the minimap's 7 columns beside a minimap. `GetDetailsBrief` shares
the same pipeline (`getDetails`), applying `TextReplace` mutators and
extracting the first sentence via `FirstSentence` (ANSI-tag-safe and
abbreviation-aware, `#777`) while omitting `TextPrepend`/`TextAppend` prose
modifiers and clearing `Zone` (`#782`, omitting `[Zone]` from the title line)
while preserving `NameModifier`, `RoomAlerts`, `TrackingString`,
room-noun highlighting, and minimap layout. A viewer 42 columns wide
or narrower (`minimapAboveWidth`) gets the minimap above the prose instead,
and the prose takes the whole width.

## Special Considerations
- **Memory management**: Rooms automatically unload when empty to conserve memory
- **Ephemeral limits**: Maximum of 100 chunks with 250 rooms each for temporary content
- **Thread safety**: Room operations are designed for concurrent access
- **Data persistence**: Room changes are automatically saved to maintain world state

This package serves as the foundation for the entire game world, providing a rich and dynamic environment system that supports complex gameplay mechanics while maintaining optimal performance through intelligent memory management.

## WalkItems, LoadedRooms, and untaken finds on load

`(*Room).WalkItems` (walk_items.go) walks the floor, the stash, every
container, every corpse (the dead character's gear and its loot) and the
sealed crate. `LoadedRooms()` returns every room in memory, ephemeral ones
included; the caller holds the mud lock. `LoadRoomInstance` removes finds
left untaken past `baubles.UntakenLimit()` from the floor as soon as a room
is loaded from its instance file, because the bauble sweep no longer counts
floor finds that old and may prune their records. At boot,
`factions.ValidateHoldingCells` loads some rooms before `baubles.Load`; a
find removed then is not marked vanished (no record is loaded yet) and the
sweep prunes its record later as lost.
## Fixtures and the item index (lighting 5e)

- **Composition.** `composeLightExcluding` reads the room's fixture outputs
  from `internal/itemlight` (`Terms(r.RoomId)`) and composes through
  `composeWithFixtures(cfg, celestial, skyFilter, carried, dark,
  fixtureLight, fixtureDark)`; `composeWith` is the same with no fixtures,
  so every older test reads the same terms. A lit light fixture is one term
  in the light combine, a darkness fixture one in the darkness combine.
  Fixtures never trim; a carried adjustable light trims against them.
- **`LightTerms.Fixture`** is the combine of the lit light fixtures (Absent
  when none) and never sets `Carried`; **`LightTerms.CarriedLight`** is the
  combine of carried light alone (Absent when none). `Darkened` still means a
  CARRIED darkness; a darkness fixture moves `Dark`. `internal/lightnotice`
  reads all three to name a cause.
- **The item index.** A room joins `items`' holder index when a treed item
  lands on its floor (`AddItem`, Prepare's spawn append), when it loads into
  memory holding one (`addRoomToMemory`), and at boot through
  `IndexTreedFloors()` for rooms loaded before item specs. It leaves on
  unload (`removeRoomFromMemory`, which also clears its fixture outputs).
  `RemoveItem` clears the removed item's fixture output. Stashed items are
  never visited and never index a room.

## Room id allocation

`Server.NextRoomId` is a hint, not the authority. `allocateRoomId()` (used by
`NewRoom` and `SaveRoomTemplate` for a zero id) skips any id that already has
a template in the file-path cache or a room in memory, then advances the
counter. `loadAllRoomZones` raises the counter above the highest template on
disk and logs once when it had to. Both guards matter on a host where
`/mud-config` is read-only and the counter cannot persist across restarts.

## Known exits (#781)

`KnownExits(room, char) KnownExitList` is the one answer to which exits a
character knows in a room (owner ruling 6). It covers `Exits`, active
mutator exits (the first active mutator with a name takes the place of the
room exit, `GetExitInfo`'s rule) and `ExitsTemp`; a secret exit is listed
once `char.KnowsSecretExit` (ruling 1). Each `KnownExit` carries `Name`,
`Kind` (`ExitCompass`, `ExitVertical`, `ExitDiagonal`, `ExitNamed`,
`ExitTemporary`, see `ExitKindOf`), `LockedNow` (`Lock.IsLocked()`, ruling
3), `RoomId` and the `Exit` or `Temp` record. At no sight it is `Dark` and
empty. Order: north, east, south, west, up, down, the diagonals clockwise
from northeast, then A to Z. `ForDeck(known, userId)` is the part the touch
deck offers, with each button's label (owner ruling 18): every exit under its
own name, except a player's instance portal, labelled with its zone; any
temporary exit into an instance (a portal, or a rift) is offered only when
`MayEnterInstance`, so a party member's portal is offered beside the player's
own. `IsOwnPortal(ke, userId)` names the player's own. `known` is left whole
for the exits line. `MayEnterInstance(userId, roomId)` is the one instance
access rule; `MoveToRoom` refuses on it.

`IsSecretExit(name)` reports whether a room or mutator exit is secret
(`GetExitInfo`); a caller asks it before paying for work only a secret exit
needs (the ruling 14 and 15 snapshots).

A sound heard through a secret exit (#781, owner ruling 16) names it only to
a listener who has found it; any other reads `HeardFromNearby`, "nearby".
`HeardThroughExit(way ExitTo)` returns `(knowers, strangers []int, secret
bool)` over the players in the room, splitting on the exit's own secret flag
(never on a printed name); `secret` false means nothing is split and no
listener was looked at. `HeardLines(way, named, nearby, exclude)` turns it
into the lines to send (`HeardLine{Text, Only, Exclude}`), the one split of
every heard sender (`SendTextToExitsExcluding`, `actions.Shout`); the GMCP
shout sender reads `HeardThroughExit` once per room. `FirstExitTo(roomId)`
is the first of `ExitsTo` as an `ExitTo` (with `FindExitTo`'s fast path);
`FindExitTo` prints its name.

The room render's tracking line ("Tracking X... They went <exit>",
`GetDetails` `TrackingString`) reads the trail through `findMobExit` and
`findUserExit`, which take the viewer as the tracker and look only among the
exits it knows (`PermanentExitsKnownTo`, #781 owner ruling 17): a secret exit
it found carries the trail, one it has not loses it. `findUserExit` reads the
player visitors of the rooms next door; `findMobExit` reads the mob visitors.

`ExitsTo(roomId)` is every exit leading to a room, ranked: plain room or
mutator exit, then temporary, then secret, A to Z by key within each, as
`ExitTo{Key, Name, Secret, Temporary}` (`Name` is a temporary exit's title).
It is the one ranking of "the way from here to there": `FindExitTo` prints
the first (every line naming the exit back: arrive lines, the far side of a
peer or a shot, `ForEachAdjacentRoom` and so the heard lines),
`FindKnownExitTo` answers the first a character knows by key, and
`actions.FollowExitTo` picks by the leader's knowledge. Before the ranking
`FindExitTo` walked the maps in random order and could name, and teach, a
secret exit while a plain one also led back. `FindExitTo` runs on every mob
step, so it first tries `plainExitTo`: when only plain room exits lead there
(no secret one, no temporary exit there, no active mutator with exits) it
answers the first A to Z with no list and no allocation, the same answer
`ExitsTo` gives; otherwise `ExitsTo` decides.

The filters on the same rule: `ExitKnownTo(char, name)`,
`FindKnownExitByName(char, search)` (every player path that names an exit;
`internal/guards/exit_lookup_guard_test.go` registers the unfiltered
`FindExitByName` callers), `FindKnownExitTo(char, roomId)`,
`GetRandomKnownExit(char)` and `PermanentExitsKnownTo(char)` (NPC choice
points, ruling 13). `PermanentExitsKnownTo` is an `iter.Seq2[string,
exit.RoomExit]` over the room and mutator exits char knows, mutators resolved
once per call; an NPC loop that used to range over `r.Exits` (wandering, a
walk-away, a forager's roam, the survival planner's flee) ranges over it
instead. `FindKnownExitTo` is built on `ExitsTo` and answers a
temporary exit by its key, the word `go` and `shoot` match, because every
caller puts the answer in a command (`FindExitTo` still answers the title,
which its callers print). Each resolves a
name through `permanentExits` (or `GetExitInfo`, the same rule) before
`exitKnown` judges it, so a secret mutator exit over a plain room exit of the
same name is hidden from all of them alike. The unfiltered `FindExitByName`,
`FindExitTo` and `GetRandomExit` keep their old answers for mob moves,
scripted routes and flee; `FindExitByName` and `GetRandomExit` share the
merge, so a mutator exit takes the place of the room exit there too.

`GetDetails` fills `VisibleExits` and `TemporaryExits` from `KnownExitsAt`
(`KnownExits` with the sight `GetDetails` already read for the roster; the
gmcp `Room.Info` builder calls it the same way), so
the exits line follows the same rule. At no sight both are empty and
`ExitsDark` is set, so no exits line reads "None": `exits` gives look's
no-sight line and `lookRoom` leaves the line out.

## AddCorpse serial return (touch plan 3g-2)

`Room.AddCorpse(c Corpse) uint64` assigns `c.Serial` and returns it so callers
such as `Death_MobLoot` can emit `events.CorpseCreated` with the exact serial.
