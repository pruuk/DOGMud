package util

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"math"
	"math/bits"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"crypto/md5"

	"github.com/GoMudEngine/GoMud/internal/dice"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/term"
	"github.com/mattn/go-runewidth"
)

var (
	// turnCount and roundCount are atomic because they cross goroutine
	// boundaries. Review finding 4: the world loop increments them while
	// asynchronous consumers read them with no synchronization at all, most
	// visibly internal/llm/cache.go, which drives cache expiry off
	// GetRoundCount from its own goroutines. That is a data race, so under
	// the Go memory model a reader could see a stale or torn value and expire
	// a cache entry early, late, or never.
	//
	// Every one of the ~213 call sites goes through the accessors below, so
	// the atomics are an internal detail. Do NOT reintroduce a plain uint64
	// here; the race is not theoretical and -race will fail on it in CI.
	turnCount    atomic.Uint64
	roundCount   atomic.Uint64
	timeTrackers        = map[string]*Accumulator{}
	serverAddr   string = `Unknown`

	strippablePrepositions = []string{
		`onto`,
		`into`,
		`over`,
		`to`,
		`toward`,
		`towards`,
		`from`,
		`in`,
		`under`,
		`upon`,
		`with`,
		`the`, // also strip this because it's unnecessary
		`my`,  // also strip this because it's unnecessary
	}

	colorShortTagRegex = regexp.MustCompile(`\{(\d*)(?::)?(\d*)?\}`)

	// One CJK character, punctuation, and symbol is one word.
	// \p{Han}: chinese
	// \p{Hiragana}: Japanese
	// \p{Katakana}: Japanese
	// \p{Hangul}: Korean
	// \w: alphanumeric
	// \p{P}: punctuation
	// \p{S}: symbol
	// \w+(?:['’]\w+)* keeps apostrophe contractions ("I'll", "don't", "you're")
	// as a single token so word-wrapping never splits them across a line break
	// (both straight and curly apostrophes). A trailing/leading apostrophe with
	// no adjacent word char (e.g. a quote, or a plural possessive "dogs'") is
	// still handled by the punctuation alternative, unchanged.
	wordRegex        = regexp.MustCompile(`(</?ansi[^>]*>|[\p{Han}\p{Hiragana}\p{Katakana}\p{Hangul}]|\w+(?:['’]\w+)*|[^\w<\p{Han}\p{Hiragana}\p{Katakana}\p{Hangul}]+|<)`)
	punctuationRegex = regexp.MustCompile(`[\p{P}]+`)
	ansiTagRegex     = regexp.MustCompile(`</?ansi[^>]*>`)

	mudLock = sync.RWMutex{}
)

const (
	// start at 1314000 (approx. 4 years in the future) to avoid complexities of
	// delta comparisons and to allow for date adjustments.
	RoundCountMinimum  = 1314000
	RoundCountFilename = `.roundcount`
)

// Mutex lock intended for synchronizing at a high level between
// components that may asyncronously access game data
func LockMud() {
	mudLock.Lock()
}

func UnlockMud() {
	mudLock.Unlock()
}

func RLockMud() {
	mudLock.RLock()
}

func RUnlockMud() {
	mudLock.RUnlock()
}

//
// End Mutex
//

func SetServerAddress(addr string) {
	serverAddr = addr
}

func GetServerAddress() string {
	return serverAddr
}

// init seeds roundCount, because atomic.Uint64's zero value is 0 and the
// round counter must never start below RoundCountMinimum.
func init() {
	roundCount.Store(RoundCountMinimum)
}

func SetRoundCount(newRoundCount uint64) {
	roundCount.Store(newRoundCount)
}

func IncrementTurnCount() uint64 {
	return turnCount.Add(1)
}

func GetTurnCount() uint64 {
	return turnCount.Load()
}

func IncrementRoundCount() uint64 {
	return roundCount.Add(1)
}

func GetRoundCount() uint64 {
	return roundCount.Load()
}

// SetRoundCountForTest overrides the round count for test use.
func SetRoundCountForTest(r uint64) {
	roundCount.Store(r)
}

// ResetRoundCountForTest resets the round count to RoundCountMinimum.
func ResetRoundCountForTest() {
	roundCount.Store(RoundCountMinimum)
}

func TrackTime(name string, timePassed float64) {
	if _, ok := timeTrackers[name]; !ok {
		timeTrackers[name] = &Accumulator{
			Name:  name,
			Start: time.Now()}
	}
	timeTrackers[name].Record(timePassed)
}

func GetTimeTrackers() []Accumulator {

	result := []Accumulator{}
	for _, t := range timeTrackers {
		result = append(result, *t)
	}

	return result
}

type Accumulator struct {
	Name    string
	Total   float64
	Lowest  float64
	Highest float64
	Count   float64
	Start   time.Time
}

func (t *Accumulator) Stats() (lowest float64, highest float64, average float64, count float64) {
	return t.Lowest, t.Highest, t.Average(), t.Count
}

func (t *Accumulator) Average() float64 {
	return t.Total / t.Count
}

func (t *Accumulator) Record(nextValue float64) {
	t.Count++
	t.Total += nextValue
	if nextValue < t.Lowest || t.Lowest == 0 {
		t.Lowest = nextValue
	}
	if nextValue > t.Highest {
		t.Highest = nextValue
	}
}

// Rand returns a uniform int in [0, maxInt), or 0 when maxInt < 1. It draws
// from the dice source (internal/dice/source.go): the math/rand global in
// production, or the seeded generator a test installed with SetRandForTest.
func Rand(maxInt int) int {
	if maxInt < 1 {
		return 0
	}
	return dice.Intn(maxInt)
}

// SetRandForTest seeds the one random source that Rand AND every dice roll
// draw from (dice.SetRandForTest), so a test can replay every random draw a
// run makes (item behaviour slice 2, spec X19; #576, #524). Returns a
// restore func. Draws are mutex-guarded, so concurrent draws are race-free,
// but only a single-goroutine test replays the same sequence every time.
func SetRandForTest(seed int64) func() {
	return dice.SetRandForTest(seed)
}

func LogRoll(name string, rollResult int, targetNumber int) {
	success := rollResult < targetNumber
	mudlog.Debug(`Rand Result`, `Name`, name, `Result`, fmt.Sprintf(`%d < %d`, rollResult, targetNumber), `Success`, success)
}

// VisibleWidth returns the display width of a string, ignoring <ansi> markup tags.
func VisibleWidth(s string) int {
	return runewidth.StringWidth(ansiTagRegex.ReplaceAllString(s, ``))
}

// WidestLine is the display width of the longest line in s, colour tags
// not counted (VisibleWidth per line). templates.WidestLine is this; it
// lives here so internal/users, which templates imports, can measure too.
func WidestLine(s string) int {
	widest := 0
	for line := range strings.SplitSeq(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		widest = max(widest, VisibleWidth(line))
	}
	return widest
}

const ansiCloseTag = `</ansi>`

// startsWithPunctuation reports whether the token's first rune is punctuation
// (not a space), so a token like ` "` that opens a new phrase is not glued.
func startsWithPunctuation(tok string) bool {
	r, _ := utf8.DecodeRuneInString(tok)
	return r != utf8.RuneError && unicode.IsPunct(r)
}

func SplitString(input string, lineWidth int) []string {
	var result []string
	var currentLine string
	currentLen := 0

	parts := strings.SplitSeq(input, "\n")

	for textLine := range parts {
		words := wordRegex.FindAllString(textLine, -1)

		l := len(words)

		// True from an over-long word until the next visible text, which must
		// start its line without the space that followed the word.
		afterLongWord := false

		skipCount := 0
		for idx, word := range words {
			if skipCount > 0 {
				skipCount--
				continue
			}

			wordLen := VisibleWidth(word)

			// Trailing punctuation rides on the word before it, and so does
			// any closing punctuation that follows closing tags: the quote in
			// `hold.</ansi>"` must not wrap onto a line of its own (#603).
			glued := 0
			if idx < l-1 && punctuationRegex.MatchString(words[idx+1]) {
				glued = 1
			}
			for {
				next := idx + 1 + glued
				for next < l && words[next] == ansiCloseTag {
					next++
				}
				if next >= l || !startsWithPunctuation(words[next]) {
					break
				}
				glued = next - idx
			}
			for g := 1; g <= glued; g++ {
				wordLen += VisibleWidth(words[idx+g])
				word += words[idx+g]
			}
			skipCount = glued

			if afterLongWord {
				word = strings.TrimLeft(word, " ")
				if word == "" {
					continue
				}
				wordLen = VisibleWidth(word)
				afterLongWord = wordLen == 0
			}

			if wordLen > lineWidth {
				// The sentence so far goes first, so the word keeps its place.
				// Anything invisible held back (a color tag) rides on the word
				// rather than printing as an empty line.
				if VisibleWidth(strings.TrimRight(currentLine, " ")) > 0 {
					result = append(result, strings.TrimRight(currentLine, " "))
					currentLine = ""
				}
				result = append(result, strings.TrimRight(currentLine+word, " "))
				currentLine = ""
				currentLen = 0
				afterLongWord = true
				continue
			}

			if currentLen+wordLen > lineWidth {
				if currentLine != "" {
					result = append(result, strings.TrimRight(currentLine, " "))
				}
				// clear spaces at the beginning of the line
				currentLine = strings.TrimLeft(word, " ")
				currentLen = VisibleWidth(currentLine)
			} else {
				currentLine += word
				currentLen += wordLen
			}
		}

		if currentLine != "" {
			if afterLongWord {
				// Only tags since the over-long word: they belong on its line.
				result[len(result)-1] += currentLine
			} else {
				result = append(result, currentLine)
			}
			currentLine = ""
			currentLen = 0
		}
	}

	return result
}

// Splits a string by adding line breaks at the end of each line
func SplitStringNL(input string, lineWidth int, nlPrefix ...string) string {
	lines := SplitString(input, lineWidth)

	linePrefix := ""
	if len(nlPrefix) > 0 {
		linePrefix = nlPrefix[0]
	}

	return strings.Join(lines, term.CRLFStr+linePrefix)
}

func SplitButRespectQuotes(s string) []string {

	// This regex matches either a quoted string (with either single or double quotes) or a non-space sequence.
	// For example, for the input: `hello "my name" is 'Sammy'`
	// It matches: [`hello", ""my name"", "is", "'Sammy'`]
	re := regexp.MustCompile(`("[^"]*")|('[^']*')|\S+`)
	matches := re.FindAllString(s, -1)
	finalMatches := make([]string, 0, 1)

	// Remove quotes around the matches, if they exist
	for _, match := range matches {

		match = strings.TrimSpace(match)

		if strings.HasPrefix(match, `"`) && strings.HasSuffix(match, `"`) ||
			strings.HasPrefix(match, `'`) && strings.HasSuffix(match, `'`) {
			str := strings.TrimSpace(match[1 : len(match)-1])
			finalMatches = append(finalMatches, str)
		} else {
			finalMatches = append(finalMatches, match)
		}
	}

	return finalMatches
}

// GetMatchNumber accepts an input and extracts a match number.
// Supports three formats:
//   - "N.item"   (diku-style) → ("item", N)
//   - "all.item"              → ("item", -1)  sentinel for "all matches"
//   - "item#N"   (existing)   → ("item", N)
//   - plain "item"            → ("item", 1)
func GetMatchNumber(input string) (string, int) {
	input = strings.TrimSpace(strings.ToLower(input))

	// Check for N.item or all.item prefix
	if dotIdx := strings.IndexByte(input, '.'); dotIdx > 0 {
		prefix := input[:dotIdx]
		rest := input[dotIdx+1:]
		if len(rest) > 0 {
			if prefix == "all" {
				return rest, -1
			}
			if n, err := strconv.Atoi(prefix); err == nil && n >= 1 {
				return rest, n
			}
		}
	}

	// Check for item#N suffix (existing logic)
	if strings.Contains(input, "#") {
		parts := strings.Split(input, "#")
		input = parts[0]
		inputNumber, _ := strconv.Atoi(strings.Join(parts[1:], "#"))
		if inputNumber < 1 {
			inputNumber = 1
		}
		return input, inputNumber
	}

	return input, 1
}

// FindMatchIn returns the full match and the close match for searchName
// among items, by name: FindMatchIndexIn's answer, named. Either is "" when
// there is none.
func FindMatchIn(searchName string, items ...string) (match string, closeMatch string) {
	matchIdx, closeIdx := FindMatchIndexIn(searchName, items...)
	if matchIdx >= 0 {
		match = items[matchIdx]
	}
	if closeIdx >= 0 {
		closeMatch = items[closeIdx]
	}
	return match, closeMatch
}

// FindMatchIndexIn is the one matching algorithm, by position: the index in
// items of the full match and of the close match, -1 for none. Two entries
// with the same name are told apart this way (`buy 2.trinket` takes the
// second of two trinkets, baubles slice D). FindMatchIn wraps it.
func FindMatchIndexIn(searchName string, items ...string) (match int, closeMatch int) {
	match, closeMatch = -1, -1
	if searchName == `` {
		return match, closeMatch // No match
	}

	searchName, searchNumber := GetMatchNumber(searchName)

	matchCt, closeMatchCt := 0, 0

	for idx, i := range items {

		part, full := stringMatch(searchName, i, false)

		if part {
			closeMatchCt++
			if closeMatchCt == searchNumber {
				closeMatch = idx
			}
		}

		if full {
			matchCt++
			if matchCt == searchNumber {
				match = idx
				break
			}
		}

	}

	// If no "starts with" or "exact" matches are found, fall back to items that
	// contain the supplied name anywhere. These are ranked (#865): see
	// FallbackOrder. "2.pot" is the second candidate in that one order.
	// Note: Can't have an exact match if there was never a close match
	if closeMatch < 0 {
		isPrefix := make([]bool, len(items))
		ranks := make([]int, len(items))
		for idx, i := range items {
			isPrefix[idx], _ = stringMatch(searchName, i, false)
			ranks[idx] = -1
			if part, _ := stringMatch(searchName, i, true); part {
				ranks[idx] = ContainsRank(searchName, i)
			}
		}
		if order := FallbackOrder(isPrefix, ranks); searchNumber >= 1 && searchNumber <= len(order) {
			closeMatch = order[searchNumber-1]
		}
	}

	return match, closeMatch
}

// FallbackOrder is the one order in which name matches are numbered (`2.pot`)
// once no exact match answers (#865); items.FindMatchIn uses it too. Input is
// per item: isPrefix (its name starts with the typed text) and rank
// (ContainsRank, or -1 when the name does not contain the text). Output is
// item indices: every starts-with hit first, in list order, then the other
// contains hits by rank (whole word, word start, mid-word), list order within
// a rank. No index appears twice.
func FallbackOrder(isPrefix []bool, ranks []int) []int {
	var order []int
	var tiers [3][]int
	for idx := range ranks {
		switch {
		case isPrefix[idx]:
			order = append(order, idx)
		case ranks[idx] >= 0:
			tiers[ranks[idx]] = append(tiers[ranks[idx]], idx)
		}
	}
	for _, tier := range tiers {
		order = append(order, tier...)
	}
	return order
}

// ContainsRank ranks how well searchFor (already known to be contained in
// searchIn) sits in searchIn: 0 whole word(s), 1 starts a word, 2 mid-word.
// Both are normalized as stringMatch does (lowercase, apostrophes removed), so
// "edvar" in "Edvar's Ring" reads as "edvars ring" and ranks as a word start.
// A word is a run of letters and digits.
func ContainsRank(searchFor, searchIn string) int {
	searchFor = NormalizeForMatch(searchFor)
	searchIn = NormalizeForMatch(searchIn)
	isWordChar := func(b byte) bool {
		return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 0x80
	}
	best := 2
	for from := 0; from <= len(searchIn)-len(searchFor); {
		at := strings.Index(searchIn[from:], searchFor)
		if at < 0 {
			break
		}
		start := from + at
		end := start + len(searchFor)
		if start == 0 || !isWordChar(searchIn[start-1]) {
			if end == len(searchIn) || !isWordChar(searchIn[end]) {
				return 0
			}
			best = 1
		}
		from = start + 1
	}
	return best
}

// Searches for a partial or full match of a string
// If allowContains is true, the match can appear anywhere in the string.
// Otherwise it must start with the searchFor string
// NormalizeForMatch prepares a name for player-input comparison: lowercase
// with apostrophes (straight and typographic) removed, so "healers root"
// matches "Healer's Root". Mirrors ConvertForFilename's apostrophe-dropping
// and the test-player-phrasing convention — players never have to type an
// apostrophe (2026-08-03 prepush sweep finding).
func NormalizeForMatch(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, `'`, ``)
	s = strings.ReplaceAll(s, `’`, ``)
	return s
}

func stringMatch(searchFor string, searchIn string, allowContains bool) (partialMatch bool, fullMatch bool) {

	searchFor = NormalizeForMatch(searchFor)
	searchIn = NormalizeForMatch(searchIn)

	if allowContains {
		if strings.Contains(searchIn, searchFor) {
			if searchIn == searchFor {
				return true, true
			}
			return true, false
		}
	}

	if strings.HasPrefix(searchIn, searchFor) {
		if searchIn == searchFor {
			return true, true
		}
		return true, false
	}

	return false, false
}

func Hash(input string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(input)))
}

func Md5Bytes(input []byte) []byte {
	hasher := md5.New()
	hasher.Write([]byte(input))
	return hasher.Sum(nil)
}

// GetLockSequence derives the U/D pin sequence for a lock from a
// stable identifier, difficulty, server seed, and an optional
// rotation seed. When `rotation` is 0 the rotation suffix is not
// included in the hash input — this preserves the pre-rotation
// output so existing keyring entries continue to work. Callers that
// want fresh combinations (e.g. forager lockboxes that re-lock
// each cycle) pass the lock's bumping `RotationSeed`.
func GetLockSequence(lockIdentifier string, difficulty int, seed string, rotation uint64) string {

	// Clamp difficulty between [2..32]
	if difficulty < 2 {
		difficulty = 2
	} else if difficulty > 32 {
		difficulty = 32
	}

	// Generate the hash. Rotation 0 keeps the original input, so
	// existing locks keep their existing sequence.
	//
	// Invariant: lockIdentifier must not contain ':'. Current IDs
	// are "<roomId>-<containerOrExitName>" (e.g. "4038-lockbox");
	// names come from YAML keys which use [a-z0-9_-]. The ':'
	// delimiter for rotation is collision-safe under that invariant.
	hashInput := strings.ToLower(lockIdentifier + seed)
	if rotation > 0 {
		hashInput = hashInput + ":" + strconv.FormatUint(rotation, 10)
	}
	hash := Md5Bytes([]byte(hashInput))
	for len(hash) < difficulty {
		hash = append(hash, Md5Bytes([]byte(hashInput+strconv.Itoa(len(hash))))...)
	}

	seq := make([]byte, difficulty)
	for i := 0; i < difficulty; i++ {
		if hash[i]%2 == 0 {
			seq[i] = 'U'
		} else {
			seq[i] = 'D'
		}
	}

	return string(seq)
}

func Compress(input []byte) []byte {
	var b bytes.Buffer
	// Create a new gzip writer
	gz := gzip.NewWriter(&b)
	// Write the input data to the gzip writer
	if _, err := gz.Write(input); err != nil {
		return []byte{}
	}
	if err := gz.Close(); err != nil {
		return []byte{}
	}
	return b.Bytes()
}

func Decompress(input []byte) []byte {

	// Create a buffer to read from the compressed data
	b := bytes.NewBuffer(input)
	// Create a new gzip reader
	gr, err := gzip.NewReader(b)
	if err != nil {
		return []byte{}
	}
	defer gr.Close()

	// Read the uncompressed data from the gzip reader
	uncompressedData, err := io.ReadAll(gr)
	if err != nil {
		return []byte{}
	}

	return uncompressedData
}

func Encode(blobdata []byte) string {
	// base64 encode the bytes
	return base64.StdEncoding.EncodeToString(blobdata)
}

func Decode(base64str string) []byte {
	// base64 encode the bytes
	b, _ := base64.StdEncoding.DecodeString(base64str)
	return b
}

func ProgressBar(complete float64, maxBarSize int, barParts ...string) (fullBar string, emptyBar string) {
	fullBarPiece := `█`
	emptyBarPiece := `░`

	if len(barParts) >= 2 {
		fullBarPiece = barParts[0]
		emptyBarPiece = barParts[1]
	}

	fullBars := int(math.Floor(float64(maxBarSize) * complete))
	return strings.Repeat(fullBarPiece, fullBars), strings.Repeat(emptyBarPiece, maxBarSize-fullBars)
}

// Returns X dice rolled with Y sides
func RollDice(dice int, sides int) int {
	var total int

	invert := dice < 0

	if invert {
		dice *= -1
	}

	if sides < 0 {
		sides *= -1
	}

	for i := 0; i < dice; i++ {
		total += Rand(sides) + 1
	}

	if invert {
		return total * -1
	}

	return total
}

// Gets the specifics of the item damage
// Format:
// 2@1d3+2#1,2,3
func ParseDiceRoll(dRoll string) (attacks int, dCount int, dSides int, bonus int, conditionOnCrit []int) {

	attacks = 1

	var dice []string

	// After # is a list of conditionId's separated by commas
	if strings.Contains(dRoll, `#`) {
		parts := strings.Split(dRoll, `#`)
		dRoll = parts[0]

		conditionIds := strings.SplitSeq(parts[1], `,`)
		for conditionId := range conditionIds {
			conditionId = strings.TrimSpace(conditionId)
			conditionIdInt, _ := strconv.Atoi(conditionId)
			if conditionIdInt != 0 {
				conditionOnCrit = append(conditionOnCrit, conditionIdInt)
			}
		}
	}

	invertCount := 1
	if dRoll[0] == '-' {
		dRoll = strings.TrimLeft(dRoll, `-`)
		invertCount = -1
	}

	// 1d3+2, 1d3-1, etc
	// Determine if the bonus is negative or positive
	bonusFactor := 1
	if strings.Contains(dRoll, `+`) {
		dice = strings.Split(dRoll, `+`)
	} else if strings.Contains(dRoll, `-`) {
		bonusFactor = -1 // Invert the bonus
		dice = strings.Split(dRoll, `-`)
	} else {
		dice = []string{dRoll}
	}

	// Apply bonus
	if len(dice) == 2 {
		dice[1] = strings.TrimSpace(dice[1])
		bonus, _ = strconv.Atoi(dice[1])
		bonus *= bonusFactor
	}

	// Parse the dice details
	die := dice[0]

	// How many times does this dice roll get?
	// Only override attacks if we have a valid attack argument provided
	// 2@1d3+2 etc
	attackParts := strings.Split(die, `@`)
	if len(attackParts) == 2 {
		attacks, _ = strconv.Atoi(attackParts[0])
		die = attackParts[1]
	}

	// 2d4 etc.
	dieParts := strings.Split(die, `d`)
	if len(dieParts) == 2 {

		dieParts[0] = strings.TrimSpace(dieParts[0])
		dieParts[1] = strings.TrimSpace(dieParts[1])

		dCount, _ = strconv.Atoi(dieParts[0])
		dSides, _ = strconv.Atoi(dieParts[1])
	}

	return attacks, invertCount * dCount, dSides, bonus, conditionOnCrit
}

func FormatDiceRoll(attacks int, dCount int, dSides int, bonus int, conditionOnCrit []int) string {

	dRoll := ``

	// 2@
	if attacks != 1 {
		dRoll = fmt.Sprintf(`%d@`, attacks)
	}

	// 2d6
	dRoll += fmt.Sprintf(`%dd%d`, dCount, dSides)

	// +2
	if bonus != 0 {
		if bonus > 0 {
			dRoll += fmt.Sprintf(`+%d`, bonus)
		} else {
			dRoll += fmt.Sprintf(`-%d`, bonus*-1)
		}
	}

	// #9,11,30
	if len(conditionOnCrit) > 0 {
		dRoll += `#`
		for _, conditionId := range conditionOnCrit {
			dRoll = fmt.Sprintf(`%s%d,`, dRoll, conditionId)
		}
		dRoll = strings.TrimRight(dRoll, `,`)
	}

	return dRoll
}

// SafeSave writes to a sibling temp file, flushes it to disk, then renames it
// over the target. A rename within a directory is atomic, so a reader sees
// either the whole old file or the whole new one, never a mixture.
//
// The fsync is the part that makes this durable rather than merely atomic.
// Without it the rename can be recorded while the file's data is still sitting
// in the page cache, and a power loss leaves an atomically-renamed EMPTY or
// partial file — the exact corruption the temp-and-rename dance is meant to
// prevent. Added 2026-08-10 with the living-state persistence contract
// (roadmap chunk 2.1); before that this function promised more than it
// delivered.
//
// The temp file is removed if anything fails, so a failed save cannot leave
// `.new` litter behind for the next reader to trip over.
//
// See internal/util/livingstate.go for the read half of the contract.
func SafeSave(path string, data []byte) error {

	path = filepath.FromSlash(path)

	safePath := path + `.new`

	if err := writeAndSync(safePath, data); err != nil {
		// Best effort: the save already failed, and a cleanup failure must not
		// mask the real error being returned.
		_ = os.Remove(safePath)
		return err
	}

	//
	// Once the file is written, rename it to remove the .new suffix and overwrite the old file
	//
	if err := renameReplacing(safePath, path); err != nil {
		_ = os.Remove(safePath)
		return err
	}

	SyncDir(filepath.Dir(path))

	return nil
}

// renameRetries is how many more times renameReplacing tries on Windows,
// waiting 10, 20, 30, 40 then 50 ms (150 ms in all).
const renameRetries = 5

// renameReplacing is os.Rename with a short bounded retry on Windows. There
// a rename onto a file fails while any other handle has it open without
// FILE_SHARE_DELETE, which is how Go's os.Open and os.ReadFile open files:
// the bauble catalog sweep reading every save file can make a save's
// rename fail for a moment. Linux renames over an open file freely, so
// there this is one plain os.Rename.
func renameReplacing(src, dst string) error {
	err := os.Rename(src, dst)
	if err == nil || runtime.GOOS != `windows` {
		return err
	}
	for i := 1; i <= renameRetries; i++ {
		time.Sleep(time.Duration(i) * 10 * time.Millisecond)
		if err = os.Rename(src, dst); err == nil {
			return nil
		}
	}
	return err
}

// writeAndSync writes data to path and flushes it to the storage device before
// returning. 0644 rather than the historical 0777: a data file has no business
// being executable.
func writeAndSync(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		// The write error is the one worth reporting; a close failure on an
		// already-doomed file adds nothing.
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// SyncDir flushes a directory entry so a completed rename survives power loss.
//
// Best effort on purpose. It is meaningful on Linux (the droplet), where the
// rename itself is only durable once the directory is synced. Windows cannot
// open a directory for syncing this way and returns an error, which is not a
// failure of the save — the file data is already flushed by that point — so the
// error is deliberately ignored rather than failing a save that succeeded.
func SyncDir(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	_ = d.Sync()
	_ = d.Close()
}

// Save writes data to path.
//
// It is SAFE BY DEFAULT: with no third argument it routes through SafeSave,
// which writes a temp file and renames it, so an interrupted write cannot
// truncate the existing file. Pass false to opt out and write directly, which
// is faster but can leave a half-written file behind if the process dies
// mid-write.
//
// The default was the other way round until 2026-07-31 — a new caller got the
// risky path by omission, which is the wrong way for a default to fail.
func Save(path string, data []byte, doSafe ...bool) error {

	path = filepath.FromSlash(path)

	if len(doSafe) > 0 && !doSafe[0] {
		if err := os.WriteFile(path, data, 0777); err != nil {
			return err
		}
		return nil
	}

	return SafeSave(path, data)
}

func FilePath(pathParts ...string) string {
	if len(pathParts) == 1 {
		return filepath.FromSlash(pathParts[0])
	}
	return filepath.FromSlash(strings.Join(pathParts, ``))
}

func BreakIntoParts(full string) []string {
	result := []string{full}

	parts := strings.Split(full, ` `)
	partCt := len(parts)
	for i := 1; i < partCt; i++ {
		result = append(result, strings.Join(parts[i:], ` `))
	}

	return result
}

func HealthClass(health int, maxHealth int) string {

	if health <= 0 {
		return `health-dead`
	}
	// quantize to 10s
	healthPercent := int(math.Floor(float64(health)/float64(maxHealth)*10)) * 10

	return fmt.Sprintf(`health-%d`, healthPercent)
}

// Creates a percentage and quantizes it to the nearest 10
func QuantizeTens(value int, max int) int {
	return int(math.Floor(float64(value)/float64(max)*10)) * 10
}

// Strips out common prepositions from a string
func StripPrepositions(input string) string {

	if input == `` {
		return input
	}

	for _, prep := range strippablePrepositions {
		prepLen := len(prep)

		if len(input) > prepLen && input[0:len(prep)+1] == prep+` ` {
			input = input[len(prep)+1:]
		}
		input = strings.ReplaceAll(input, ` `+prep+` `, ` `)
	}

	return input
}

func ConvertColorShortTags(input string) string {

	colorShortTagRegex = regexp.MustCompile(`\{(\d*)(?::)?(\d*)?\}`)
	if colorShortTagRegex.MatchString(input) {
		input = `<ansi>` + colorShortTagRegex.ReplaceAllString(input, `</ansi><ansi fg="$1" bg="$2">`) + `</ansi>`

		input = strings.ReplaceAll(input, ` bg=""`, ``)
		input = strings.ReplaceAll(input, ` fg=""`, ``)
		input = strings.ReplaceAll(input, `<ansi></ansi>`, ``)
		input = strings.ReplaceAll(input, `</ansi></ansi>`, ``)
	}

	return input
}

// Make everything lowercase
// Convert anything that isn't a-z, 0-9 into _
func ConvertForFilename(input string) string {

	s := []byte(strings.ToLower(input))

	pos := 0
	for _, b := range s {
		if b == '\'' { // skip apostrophes
			continue
		} else if ('a' <= b && b <= 'z') || ('0' <= b && b <= '9') {
			s[pos] = b
		} else {
			s[pos] = '_' // If not in the allowed range, convert to underscore
		}
		pos++
	}

	return string(s[0:pos])
}

func StringWildcardMatch(stringToSearch string, patternToSearch string) bool {

	if stringToSearch == patternToSearch {
		return true
	}

	startsWith := false
	endsWith := false

	if patternToSearch[0] == '*' {
		endsWith = true
		patternToSearch = patternToSearch[1:]
	}

	if len(patternToSearch) > 1 && patternToSearch[len(patternToSearch)-1] == '*' {
		startsWith = true
		patternToSearch = patternToSearch[0 : len(patternToSearch)-1]
	}

	if startsWith && !endsWith { // if it starts with
		return strings.HasPrefix(stringToSearch, patternToSearch)
	} else if endsWith && !startsWith { // if it ends with
		return strings.HasSuffix(stringToSearch, patternToSearch)
	} else if startsWith && endsWith {
		return strings.Contains(stringToSearch, patternToSearch)
	}

	return stringToSearch == patternToSearch
}

func ValidateWorldFiles(exampleWorldPath string, worldPath string) error {

	entries, err := os.ReadDir(exampleWorldPath)
	if err != nil {
		return fmt.Errorf("unable to read directory %s: %w", exampleWorldPath, err)
	}

	var subfolders []string
	// Filter out only directories
	for _, entry := range entries {
		if entry.IsDir() {
			subfolders = append(subfolders, entry.Name())
		}
	}

	// Check each source subfolder in the target directory
	for _, folder := range subfolders {
		testPath := filepath.Join(worldPath, folder)

		info, err := os.Stat(testPath)
		if err != nil {
			return fmt.Errorf("'%s' missing folder '%s': %w", worldPath, folder, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("'%s' exists but is not a directory", testPath)
		}
	}

	return nil
}

// SaveRoundCount deliberately does NOT route through Save (chunk 2.8).
//
// It is called every 10 seconds from world.go WITH THE WORLD LOCK HELD, and an
// fsync measured at ~3.5ms in chunk 3.6a — so the hardened path would add a
// recurring lock-held cost for a payload of about ten bytes, which fits in a
// single sector and cannot realistically tear. LoadRoundCount already degrades
// safely on an unreadable file. A future sweep should leave this one alone.
func SaveRoundCount(fpath string) {

	err := os.WriteFile(fpath, []byte(strconv.FormatUint(roundCount.Load(), 10)), 0644)
	if err != nil {
		mudlog.Error("SaveRoundCount()", "error", err)
	}

}

func LoadRoundCount(fpath string) uint64 {

	roundCountData, err := os.ReadFile(fpath)
	if err != nil {
		roundCount.Store(RoundCountMinimum)
		mudlog.Warn("LoadRoundCount()", "error", err, "message", "Trying to create... (First time running?)")
		SaveRoundCount(fpath)
		roundCountData = []byte(strconv.FormatUint(roundCount.Load(), 10))
	}

	roundCountUint64, err := strconv.ParseUint(string(roundCountData), 10, 64)
	if err != nil {
		mudlog.Warn("LoadRoundCount()", "error", err, "file-contents", string(roundCountData))
	} else {
		roundCount.Store(roundCountUint64)
	}

	if roundCount.Load() < RoundCountMinimum {
		roundCount.Store(RoundCountMinimum)
	}

	return roundCount.Load()
}

func StripANSI(str string) string {
	ansi := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	return ansi.ReplaceAllString(str, "")
}

func FormatNumber(n int) string {
	in := strconv.Itoa(n)
	numOfDigits := len(in)
	if n < 0 {
		numOfDigits-- // First character is the - sign (not a digit)
	}
	numOfCommas := (numOfDigits - 1) / 3

	out := make([]byte, len(in)+numOfCommas)
	if n < 0 {
		in, out[0] = in[1:], '-'
	}

	for i, j, k := len(in)-1, len(out)-1, 0; ; i, j = i-1, j-1 {
		out[j] = in[i]
		if i == 0 {
			return string(out)
		}
		if k++; k == 3 {
			j, k = j-1, 0
			out[j] = ','
		}
	}
}

func StripCharsForScreenReaders(s string) string {

	// leave [ and ; off this list, it's special for ansi escape codes.
	toReplace := "┌─┐└┘╔═╗╚╝│─•]╒═╕█░╲╱+"

	// Create a lookup map for constant-time rune checks
	replaceSet := make(map[rune]struct{}, len(toReplace))
	for _, r := range toReplace {
		replaceSet[r] = struct{}{}
	}

	strLen := len(s)
	var b strings.Builder
	b.Grow(strLen) // Pre-allocate some memory

	ignoreNext := 0
	for pos, r := range s {

		if ignoreNext > 0 {
			ignoreNext--
			continue
		}

		if r == '[' && (pos == 0 || s[pos-1] != 27) {
			b.WriteRune(' ')
			continue
		}

		if r == '.' && pos < strLen-1 && s[pos+1] == ':' {
			b.WriteRune(' ')
			b.WriteRune(' ')
			ignoreNext = 1
			continue
		}

		if _, found := replaceSet[r]; found {
			b.WriteRune(' ')
		} else {
			b.WriteRune(r)
		}
	}

	return b.String()
}

// ConvertToAscii replaces UTF-8 box-drawing, block element, and other
// decorative Unicode characters with ASCII visual equivalents.
// ANSI escape sequences pass through unchanged.
// Glyphs the table maps to nothing (heavy rules, markers) are dropped along
// with the one space each strands: a space right after the drop at a line
// start or after another space, and trailing spaces at a line end.
// Fast-paths when input contains no bytes >= 0x80.
func ConvertToAscii(s string) string {
	// Fast path: if no high bytes, nothing to convert
	hasHighByte := false
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			hasHighByte = true
			break
		}
	}
	if !hasHighByte {
		return s
	}

	buf := make([]byte, 0, len(s))

	// justDropped is true from a dropped glyph until the next visible
	// non-space rune; skipSpace is true until the one stranded space has been
	// skipped. atBoundary is true when the last visible output was a space or
	// a newline (or nothing yet). ANSI escapes are invisible to all three.
	justDropped := false
	skipSpace := false
	atBoundary := true
	inEsc := false

	// trim removes trailing spaces, stepping over trailing CSI sequences
	// (ESC [ ... letter) so a colour reset after the spaces does not hide
	// them, then restores those sequences.
	trim := func() {
		end := len(buf)
		for end > 0 {
			c := buf[end-1]
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
				break
			}
			i := end - 2
			for i >= 0 && (buf[i] == ';' || buf[i] == '[' || (buf[i] >= '0' && buf[i] <= '9')) {
				i--
			}
			if i < 0 || buf[i] != '\x1b' || i+1 >= end-1 || buf[i+1] != '[' {
				break
			}
			end = i
		}
		tail := append([]byte(nil), buf[end:]...)
		buf = buf[:end]
		for len(buf) > 0 && buf[len(buf)-1] == ' ' {
			buf = buf[:len(buf)-1]
		}
		buf = append(buf, tail...)
	}

	// emit writes one visible rune's output, applying the stranded-space rules.
	emit := func(r rune, repl string) {
		if justDropped {
			switch {
			case r == '\n' || r == '\r':
				trim()
				justDropped, skipSpace = false, false
			case repl == " ":
				if atBoundary && skipSpace {
					skipSpace = false
					return
				}
			default:
				justDropped, skipSpace = false, false
			}
		}
		buf = append(buf, repl...)
		last := repl[len(repl)-1]
		atBoundary = last == ' ' || last == '\n'
	}

	for i, r := range s {
		// A byte that is not UTF-8 passes through as it is: the prompt goes
		// out with telnet IAC GA (0xFF 0xF9) in the same write, and range
		// reads each such byte as U+FFFD (#502).
		if r == utf8.RuneError {
			if _, size := utf8.DecodeRuneInString(s[i:]); size == 1 {
				buf = append(buf, s[i])
				continue
			}
		}
		if inEsc {
			buf = utf8.AppendRune(buf, r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEsc = false
			}
			continue
		}
		if r == '\x1b' {
			inEsc = true
			buf = utf8.AppendRune(buf, r)
			continue
		}

		// Plain ASCII never needs the table lookup.
		if r < utf8.RuneSelf {
			emit(r, string(r))
			continue
		}

		repl, ok := unicodeToAscii[r]
		if !ok {
			repl = asciiFallback(r)
		}

		if repl == "" {
			if r != '\uFE0F' && r != '\uFE0E' { // selectors trail their glyph; not a drop
				justDropped, skipSpace = true, true
			}
			continue
		}
		emit(r, repl)
	}
	if justDropped {
		trim()
	}
	return string(buf)
}

// asciiFallback converts a rune the table does not name. Braille cells (the
// goodbye art) become a shade by how many dots they set; any other box-drawing
// piece becomes "+". Every other rune passes through unchanged: the table is
// the list of glyphs the game emits, and TestAsciiModeCoversEveryShippedGlyph
// fails when a template, config string or Go literal brings in one it lacks.
func asciiFallback(r rune) string {
	switch {
	case r >= 0x2800 && r <= 0x28FF:
		switch dots := bits.OnesCount8(uint8(r - 0x2800)); {
		case dots == 0:
			return " "
		case dots <= 2:
			return "."
		case dots <= 5:
			return ":"
		default:
			return "#"
		}
	case r >= 0x2500 && r <= 0x257F:
		return "+"
	}
	return string(r)
}

// unicodeToAscii maps decorative Unicode runes to ASCII string equivalents.
// String values (not bytes) so a rune can drop to "" (e.g. variation selectors)
// or expand to multiple chars. Applied per-recipient in AsciiMode (see
// ConvertToAscii); never alters output for UTF-8-capable clients.
var unicodeToAscii = map[rune]string{
	// Box-drawing: light
	'─': "-", '│': "|",
	'┌': "+", '┐': "+", '└': "+", '┘': "+",
	'├': "+", '┤': "+", '┬': "+", '┴': "+", '┼': "+",
	// Box-drawing: double
	'═': "=", '║': "|",
	'╔': "+", '╗': "+", '╚': "+", '╝': "+",
	'╠': "+", '╣': "+", '╦': "+", '╩': "+", '╬': "+",
	// Box-drawing: mixed single/double
	'╒': "+", '╕': "+", '╘': "+", '╛': "+",
	'╞': "+", '╡': "+", '╤': "+", '╧': "+", '╪': "+",
	'╓': "+", '╖': "+", '╙': "+", '╜': "+",
	'╟': "+", '╢': "+", '╥': "+", '╨': "+", '╫': "+",
	// Box-drawing: the half strokes and mixed-weight pieces the splash art
	// uses (spring's sprouts are ╿).
	'╿': "|", '╽': "|", '╼': "-", '╾': "-",
	// Block elements
	'█': "#", '▓': "#", '▒': ":", '░': ".",
	'▄': "-", '▀': "_", '▌': "|", '▐': "|",
	// Block elements: the eighth-height bars that draw the sunrise, sunset and
	// season wave lines (▂▃▄▅▆▇), rising low to high, and the eighth-width bars.
	'▁': "_", '▂': "_", '▃': "-", '▅': "=", '▆': "=", '▇': "#",
	'▉': "#", '▊': "#", '▋': "|", '▍': "|", '▎': "|", '▏': "|",
	'▔': "-", '▕': "|",
	// Block elements: quadrants (the season splash ground lines). A lone low
	// quadrant is a dot, a lone high one a tick, three quadrants are solid,
	// and the two diagonal pairs lean the way they are drawn.
	'▖': ".", '▗': ".", '▘': "'", '▝': "'",
	'▙': "#", '▛': "#", '▜': "#", '▟': "#",
	'▚': "\\", '▞': "/",
	// Small dots: the star fields in the sunrise, sunset, moon and mutation
	// banners.
	'·': ".", '˙': "'",
	// Flowers and sparkles in the season and weather splashes.
	'❀': "*", '❁': "*", '✿': "*", '☘': "*", '✳': "*",
	// The combat prompt's target pointer.
	'»': ">", '«': "<",
	// The shield-slam and block-crit lines (combat and help combat): dropped,
	// the words SHIELD SLAM beside it say it.
	'🛡': "",
	// The storm splash's lightning stroke.
	'⟍': "\\",
	// Map help legend: the storage marker.
	'▢': "#",
	// Text glyphs in admin and help text.
	'←': "<-", '↔': "<->", '⇒': "=>", '≥': ">=", '≤': "<=", '−': "-",
	'∈': "in", '’': "'", '‘': "'", '“': "\"", '”': "\"", 'σ': "s",
	'【': "[", '】': "]", '§': "S",
	// Bullet / misc
	'•': "*",
	// Diagonal lines
	'╲': "\\", '╱': "/",
	// Sun / moon / weather (prompt + splash glyphs)
	'☀': "*", '☾': "(", '☽': ")",
	'\uFE0F': "", // emoji variation selector — drop (the "trailing bytes" leak)
	'\uFE0E': "", // text-presentation selector — drop too, for safety
	'⚡':      "!", '❄': "*", '✦': "*", '✧': "*", '❆': "*", '❅': "*",
	// Map / directional
	'▲': "^", '▼': "v", '△': "^", '▽': "v",
	'≈': "~", '⌂': "#", '◆': "*", '●': "o", '○': "o",
	// Narrow-prompt vital pips (#782): 4 distinct 1-col ASCII forms, none colliding with ':' (reserved marker).
	'◕': "O", '◐': "/", '◔': ".",
	// Map markers that carry meaning (#253 follow-up): one letter each, so a
	// cell keeps its width. P and K, not @ and L: @ is You and L is the
	// Loom's room symbol (owner call 2026-10-10).
	'☺': "P", '☹': "&", '⚷': "K",
	// Biome glyphs (#253 follow-up, owner approved 2026-10-10): one letter
	// each, none shared with a room mapsymbol, a map marker or a legend
	// override. Cave, Dense Forest, Forest, Ether, Mountains, Plains, River,
	// Sewer, Spiderweb, Swamp. ≋ also draws water in the splash art.
	'⌬': "O", '♠': "F", '♣': "f", '∴': ":", '⩕': "M",
	'⁖': ".", '≋': "=", '⌇': "s", '🕸': "X", '♨': "w",
	// Text glyphs that carry meaning (#253 follow-up): the skill banner and
	// admin arrows, truncation ellipses, a weapon's damage spread, admin
	// multipliers, and the lock grid's up and down pins.
	'→': "->", '…': "...", '±': "+/-", '×': "x", '↑': "^", '↓': "v",
	// Heavy box rules (#253): dropped, not drawn. Only ━ ships in server
	// text (help section rules, the banner rule and the aicompanion module
	// headers); the rest of the heavy family is here so a new template cannot bring one back unconverted.
	'━': "", '┃': "", '┅': "", '┇': "", '┉': "", '┋': "", '╍': "", '╏': "",
	'┏': "", '┓': "", '┗': "", '┛': "",
	'┣': "", '┫': "", '┳': "", '┻': "", '╋': "",
	'╸': "", '╹': "", '╺': "", '╻': "",
	// Pet, companion, death and counter markers, and the warning and check
	// marks (#253): dropped; the word beside each still says it.
	'♥': "", '♦': "", '☠': "", '⚔': "", '⚠': "", '✓': "", '✗': "", '✕': "",
	// The quest-item star is the only flag that item carries, so it stays
	// visible as a '*' (#253).
	'★': "*",
	// Em and en dash: a hyphen, not nothing, so the words either side stay
	// apart (#253).
	'—': "-", '–': "-",
	// No-break space: the crit banner close is glued to the line's last word
	// with one (combat_helpers.go); an ASCII client gets a plain space.
	' ': " ",
}

// Server start time, stamped once from main() so MSSP (and anything else) can
// report uptime without threading it through call sites.
var serverStartTime time.Time

// SetServerStart records when the server started.
func SetServerStart(t time.Time) { serverStartTime = t }

// GetServerStartUnix returns the unix timestamp the server started (0 if unset).
func GetServerStartUnix() int64 { return serverStartTime.Unix() }

// JoinAnd renders a list as plain English: "a", "a and b", "a, b and c".
func JoinAnd(parts []string) string {
	return joinWith(parts, ` and `)
}

// JoinOr is JoinAnd for a list of alternatives: "a", "a or b", "a, b or c".
func JoinOr(parts []string) string {
	return joinWith(parts, ` or `)
}

// joinWith is the shared body of JoinAnd and JoinOr.
func joinWith(parts []string, conjunction string) string {
	switch len(parts) {
	case 0:
		return ``
	case 1:
		return parts[0]
	case 2:
		return parts[0] + conjunction + parts[1]
	}
	return strings.Join(parts[:len(parts)-1], `, `) + conjunction + parts[len(parts)-1]
}
