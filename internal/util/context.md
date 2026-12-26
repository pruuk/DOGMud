# Util Context

## Purpose

`internal/util` is the engine's foundation layer: the global round/turn
counters and the MUD-wide lock, plus string, file, encoding, and memory
helpers. Almost every other package imports it, so it imports almost nothing —
keep it that way.

Most of the surface is in **util.go**. Smaller files hold one job each, among
them **memory.go** (memory reporting), **copyover.go** (round-count survival
across a hot restart), **lockseed.go** (lock sequences) and **walk.go** (tree
walks that tolerate entries removed mid-walk).

## The global clock

```go
func GetRoundCount() uint64
func IncrementRoundCount() uint64
func SetRoundCount(newRoundCount uint64)
func GetTurnCount() uint64
func IncrementTurnCount() uint64
func SaveRoundCount(fpath string)
func LoadRoundCount(fpath string) uint64
func SetRoundCountForTest(r uint64)
func ResetRoundCountForTest()
```

`GetRoundCount()` is the single time source for the whole game. Schedules,
mutator decay, ferry position, condition expiry, and shop restock are all functions
of it. **Rounds and turns are not the same thing** — a round is the gameplay
tick; turns are finer-grained.

The `*ForTest` setters exist because so much behaviour is round-derived that
tests must be able to place themselves in time. They are global — restore what
you change.

## The MUD lock

```go
func LockMud()
func UnlockMud()
func RLockMud()
func RUnlockMud()
```

A process-wide RWMutex guarding world state. Take the read lock for inspection,
the write lock for mutation, and hold neither longer than necessary — this is
the engine's single biggest contention point.

## String handling

```go
func VisibleWidth(s string) int
func SplitString(input string, lineWidth int) []string
func SplitStringNL(input string, lineWidth int, nlPrefix ...string) string
func SplitButRespectQuotes(s string) []string
func BreakIntoParts(full string) []string
func StripPrepositions(input string) string
func StripANSI(str string) string
func EscapeAnsiTags(s string) string
func ConvertColorShortTags(input string) string
func StripCharsForScreenReaders(s string) string
func ConvertToAscii(s string) string
func FormatNumber(n int) string
func StringWildcardMatch(stringToSearch, patternToSearch string) bool
```

**`VisibleWidth` is not `len`.** Colour tags and multi-byte runes mean the byte
length of a MUD string bears no relation to how wide it prints. Every wrapping
and alignment decision must use `VisibleWidth`, and `SplitString` already does.

`SplitString` keeps trailing punctuation on the word before it, including
punctuation that follows `</ansi>` tags (`hold.</ansi>"` stays one unit), so a
closing quote is never left alone on a line (#603).

`ConvertToAscii` (backed by the `unicodeToAscii` table) and
`StripCharsForScreenReaders` serve the accessibility and
limited-client paths — a client that has not converged on UTF-8 gets readable
text rather than mojibake. Any non-ASCII rune player text carries on
purpose needs a row there, as the no-break space (U+00A0) of the crit
banners has.
Heavy box rules (`━` and family) and the `♥ ♦ ☠ ⚔ ⚠ ✓ ✗ ✕` markers map to
nothing, because the words beside them carry the meaning (`★`, the only
quest-item flag, maps to `*`); `ConvertToAscii`
also takes the one space a dropped glyph strands (after a line start or
another space) and trailing spaces at line end, even behind a colour reset.
A symbol that must stay visible (the mob cell on `map`) needs an ASCII
variant chosen at the source, as `mobMapSymbol` does. Em and en dashes map to `-`, because
dropping them would glue two words together (#253).
Glyphs that carry meaning get a visible form (#253 follow-up): the map
markers `☺ ☹ ⚷` become `P & K`, `→` becomes `->`, `…` `...`, `±` `+/-`,
`×` `x`, and `↑ ↓` `^ v`. A map cell must convert to exactly one ASCII
character or its row shifts; `internal/mapper`'s
`TestMapGlyphsConvertToOneAsciiCharacter` holds every biome and mapper glyph
to that.
The splash and banner art has rows too: the star-field dots `· ˙`, the wave
bars `▁▂▃▅▆▇`, the quadrants, flowers and sparkles, the prompt pointer `»`
(`>`), the narrow-prompt vital pips (`●`→`o`, `◕`→`O`, `◐`→`/`, `◔`→`.`, `#782`),
and the shield emoji (dropped, the words SHIELD SLAM say it). Runes
the table does not name go through `asciiFallback`: a Braille cell (the
goodbye art) becomes a shade by its dot count, any other box-drawing piece
becomes `+`, and anything else passes through. `TestAsciiModeCoversEveryShippedGlyph`
scans the live world's templates and YAML, `config.yaml` and every non-test
Go string and rune literal (comments and `localize/` are not read) and fails
on any rune that converts to non-ASCII, so a new glyph needs its row in the
same change.

**`StripANSI` and `EscapeAnsiTags` are unrelated.** `StripANSI` removes raw
terminal escape sequences (`\x1b[...m`) from already-rendered output.
`EscapeAnsiTags` neutralises the *markup* `<ansi ...>` / `</ansi>` in untrusted
text so it can be safely interpolated into a template that
`templates.AnsiParse` will later render.

**Apply `EscapeAnsiTags` to the player-supplied SUBSTRING, never to an assembled
message.** Server-authored markup — dialogue YAML, emote aliases, merchant
lines, template chrome — is legitimate and must keep working. It escapes only
the two byte sequences the parser recognises (inserting a space after a `<` that
begins `<ansi` or `</ansi`), leaves every other `<` alone so `<3` and `a < b`
still read naturally, and is idempotent so persisted fields can be escaped both
on write and on render.

**`JoinAnd` / `JoinOr` render a list as plain English** (`util.go`): "a", "a and
b", "a, b and c" (and the same with "or" for a list of alternatives). Use them
rather than a local joiner.

## Matching

```go
func FindMatchIn(searchName string, items ...string) (match, closeMatch string)
func FindMatchIndexIn(searchName string, items ...string) (match, closeMatch int) // -1 for none
func GetMatchNumber(input string) (string, int)
func ConvertForFilename(input string) string
```

`FindMatchIn` returns **two** results: an exact match and a near match. Callers
that only read the first silently lose fuzzy matching — this is the routine
behind most "why doesn't `get lake iron nodule` work" questions, and it matches
whole multi-word phrases already.

Matching order: exact, then starts-with, then a contains fallback. The fallback
is ranked (#865): the text as whole word(s) ("pot" in "Rusty Pot"), then at the
start of a word ("Potion"), then mid-word ("Spotted"); ties keep list order and
`2.pot` takes the second candidate in that ranked order.

`FindMatchIndexIn` is the same algorithm by position (`FindMatchIn` wraps it);
use it when two entries can share a name and the caller must know which one
matched, as `buy` does for shelf rows.

`NounNumberVariants(word)` lists the other singular/plural spellings of a
lower-cased noun (`es`, `ies`/`y`, plain `s`), in try order, and
`NounsDifferOnlyByNumber(a, b)` is the yes/no form. `rooms.FindNoun` and the
quest engine's `noun:` trigger filter both use them, so a noun a player can
look at is a noun a quest trigger sees. A word ending in `ss` never loses its
`s`, and one ending in `s` never gains one (`mos` does not reach `moss`).

The noun folds live beside them in `nounnumber.go`. `NounHyphenFold(s)` reads
a hyphen as a space, so `nave-lamps` in room text matches the key `nave
lamps`. `NounFold(s)` (3n) is the one form the room noun finder and the name
comparisons build on: lower case, hyphen as space, any run of white space as
one space, trimmed. `NounNameForm(s)` is `NounFold` with apostrophes dropped
(`NormalizeForMatch`), the form two names are compared in when a player names
a thing in full ("potters wheel" names "potter's wheel"); `rooms.NameForm`
wraps it. The finder keeps `NounFold`, so "we'll" never reads as "well".

`GetMatchNumber` parses the disambiguation forms (`2.sword`, `sword#2`).

**`ConvertForFilename` is load-bearing.** Data-file names are derived from
display names through it: lowercase, keep `a-z0-9`, drop apostrophes, every
other character becomes `_`. A mismatch between a `name:` field and its
filename is a startup panic. It must also be applied to *lookup input* so a
space-form query matches the underscore filename form.

## Dice (legacy)

```go
func Rand(maxInt int) int
func SetRandForTest(seed int64) func() // tests only: Rand AND every dice draw use one seeded source until restore
func LogRoll(name string, rollResult, targetNumber int)
func RollDice(dice, sides int) int
func ParseDiceRoll(dRoll string) (attacks, dCount, dSides, bonus int, conditionOnCrit []int)
func FormatDiceRoll(attacks, dCount, dSides, bonus int, conditionOnCrit []int) string
```

**`Rand` and `LogRoll` are NOT used for hit or attack checks.** A single
uncontested stat roll goes through `dice.RollStat`; an opposed contest goes
through `internal/contest`, reached via `combat.RunContest` in
`internal/combat/run_contest.go` (U6 collapsed the three per-channel floor-pair
wrappers into that one entry point). `dice.OpposedRollStat` is deprecated and
has no production callers as of U4. What remains here is
authored `2d6+3` notation parsing and non-combat randomness.

`Rand` draws from the dice source (`internal/dice/source.go`), and
`SetRandForTest` is `dice.SetRandForTest`: one seed pins `Rand` and every
contest roll together, in call order (#576, #524).

## Files, hashing, encoding

```go
func FilePath(pathParts ...string) string
func Save(path string, data []byte, doSafe ...bool) error
func SafeSave(path string, data []byte) error
func ValidateWorldFiles(exampleWorldPath, worldPath string) error

func Hash(input string) string
func Md5Bytes(input []byte) []byte
func Compress(input []byte) []byte
func Decompress(input []byte) []byte
func Encode(blobdata []byte) string
func Decode(base64str string) []byte
func GetLockSequence(lockIdentifier string, difficulty int, seed string, rotation uint64) string
```

`SafeSave` writes via a temporary file and renames, so an interrupted save
cannot truncate a player's character. Prefer it for anything that would hurt to
lose. On Windows only, the final rename retries for up to 150ms
(`renameReplacing`): Go opens files there without `FILE_SHARE_DELETE`, so a
rename onto a file another process has open for reading (the bauble catalog
sweep reading save files, say) can fail for a moment. Linux, where
production runs, renames over an open file freely, so there it is one plain
`os.Rename`.

**`ValidateWorldFiles` hard-errors at boot when the live world is missing any
subfolder present in the example world.** This is why folders whose *contents*
are gitignored must still ship a tracked `.gitkeep` — git cannot store an empty
directory, and a fresh clone otherwise dies before loading a room.

`GetLockSequence` derives a deterministic lockpicking sequence, so the same lock
presents the same puzzle until its rotation changes. Game code never calls it
directly: it calls `LockSequence(lockId, difficulty, rotation)` (`lockseed.go`),
which uses a secret seed made at random once per process and never written.
A lock solution is therefore good only until a restart (owner ruling
2026-11-18), and `BootID()` names the current seed so a character's keyring
can drop older solutions (`characters.DropStaleLockSolutions`).
`RebootLocksForTest` simulates a restart. `RebootLocksUntilDistinctForTest`
reboots until each named lock has a different sequence at every given
rotation, since a short lock can rotate onto the same sequence by chance (a
3-pin lock has 8); a test of what a rotation changes uses it. It panics when
given the same rotation twice. `RebootLocksUntilRotatedForTest` is it for
rotations 0 and 1. Game code never calls `LockSequence` directly: a lock's
combination is `gamelock.Lock.Sequence` (guarded in `internal/guards`).
`Server.Seed` is never a lock seed: it is in the shipped config and drives
the zodiac calendar (guarded in `internal/guards`).

```go
func LockSequence(lockIdentifier string, difficulty int, rotation uint64) string
func BootID() string
func RebootLocksForTest() (restore func())
func RebootLocksUntilRotatedForTest(difficulty int, lockIds ...string) (restore func())
func RebootLocksUntilDistinctForTest(difficulty int, lockIds []string, rotations ...uint64) (restore func())
func RandomHex(n int) string
```

`RandomHex(n)` is `n` bytes from `crypto/rand` as hex, panicking if the
system has no randomness. It makes the lock seed and boot id, the touch
buttons' per-room ids (`internal/buttons`) and the playtest harness's
usernames and passwords (`internal/playtestprofiles`); reach for it before
writing another random-hex helper.

### Walking a tree that may change underneath (walk.go)

```go
func WalkDirTolerant(root string, fn fs.WalkDirFunc) error
func WalkTolerant(root string, fn filepath.WalkFunc) error
```

`filepath.WalkDir` and `filepath.Walk` with one extra rule: an entry other
than root that is removed after its folder was listed is skipped. The walk's
own error for it is dropped (fn never sees it), and so is an error fn returns
for it once the path no longer exists (an `os.ReadFile` of a file removed
mid-walk). Every other error reaches the caller, and a missing root is an
error. Packages test in parallel and some tests create and remove temp
folders under the repo, so every test that walks a tree uses these (#953);
`internal/guards/tolerant_walk_guard_test.go` refuses a bare
`filepath.Walk` or `filepath.WalkDir` in any `_test.go` file.

## Display helpers

```go
func ProgressBar(complete float64, maxBarSize int, barParts ...string) (fullBar, emptyBar string)
func HealthClass(health, maxHealth int) string
func QuantizeTens(value, max int) int
```

`HealthClass` and `QuantizeTens` are how numeric state becomes a descriptive
band — the project never shows players raw values.

## Instrumentation

```go
func TrackTime(name string, timePassed float64)
func GetTimeTrackers() []Accumulator
type Accumulator struct{ /* … */ }
func (t *Accumulator) Record(nextValue float64)
func (t *Accumulator) Stats() (lowest, highest, average, count float64)
func (t *Accumulator) Average() float64

type MemReport func() map[string]MemoryResult
func AddMemoryReporter(name string, reporter MemReport)
func GetMemoryReport() (names []string, trackedResults []map[string]MemoryResult)
func ServerGetMemoryUsage() map[string]MemoryResult
func MemoryUsage(i interface{}) uint64
func FormatBytes(bytes uint64) string
```

`MemoryUsage` walks a value reflectively (`sizeOf`) — it is an approximation
for the admin memory report, not an allocator statistic, and it is **not
cheap**. Do not call it on a hot path.

## Server identity

```go
func SetServerAddress(addr string)
func GetServerAddress() string
func SetServerStart(t time.Time)
func GetServerStartUnix() int64
func CopyoverContributor() copyover.Contributor
```

The copyover contributor persists the round and turn counters across a hot
restart, which is what stops every timed thing in the world jumping when the
server reloads.

## Gotchas

- **Everything here is global.** Counters, trackers, the lock, the server
  address. Tests that mutate them must restore them.
- **`VisibleWidth`, not `len`.** Repeated because it is the most common bug
  this package causes.
- **`FindMatchIn` returns two values.** Ignoring the second disables fuzzy
  matching.
- **`Save` is safe by default** as of 2026-07-31: with no third argument it
  routes through `SafeSave`. Pass `false` to opt out and write directly. The
  default was the other way round, so a new caller inherited the risky path by
  omission.
- **Keep the import list tiny.** This package sits beneath nearly everything;
  importing a game package from here creates a cycle that is painful to unpick.

## Dependencies

`copyover`, `dice` (the shared random source behind `Rand`), `mudlog`,
`term`, `go-runewidth`, and the standard library. Nothing else.

## Consumers

Effectively every package in `internal/` and `modules/`.
