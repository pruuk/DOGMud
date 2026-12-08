// Command noun_tag_convert removes the hand colour tags from room text (touch
// slice 3n, Task 11: the noun finder is the only highlighter now, so a tag an
// author wrote around a word gives way to it).
//
//	go run ./tools/noun_tag_convert -data _datafiles/world/dogmud -out <scratch> -report <tsv>
//	go run ./tools/noun_tag_convert -data _datafiles/world/dogmud -check
//
// It reads each room file boot loads (a base name matching
// rooms.RoomFilePattern) as text and never re-marshals it. In the top-level
// description:, nouns: and idlemessages: blocks it removes every
// <ansi fg="X">text</ansi> tag except those rooms.IsKeptRoomTextTag names
// (mobname, command), leaving the text. The open tag and its text may run
// over line breaks, so the tags are found on the whole block, never line by
// line. Where removing a tag that opened on one line and closed its fg= on the
// next joins two lines of a folded (>) description, the paragraph is re-folded
// with rooms.WrapProse at the width a room save uses.
//
// Each changed file is written under -out, mirroring the zone folders; the
// caller copies them over the room files. -report is a TSV of every removed
// tag: zone, room, field, colour, text, whether the finder places a noun over
// exactly that text (noun), part of it (partial) or none (not a noun), a mark
// for the review, and its sentence. -check reads the room files in place and
// fails on any tag but the kept ones in the three fields.
//
// Every converted file is proved to differ from its source only by the
// removed tags: it is parsed back and compared field by field, and a file
// that needed no re-fold is compared byte for byte with the source stripped
// of the same tags by a second, stack based pass.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/devtools"
	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
	"gopkg.in/yaml.v2"
)

var (
	// tagRe is one hand colour tag; (?s) lets the open tag and its text run
	// over line breaks.
	tagRe = regexp.MustCompile(`(?s)<ansi\s+fg="([^"]+)">(.*?)</ansi>`)
	// keyLine is a top-level key: a line starting with a lower case word and a colon.
	keyLine = regexp.MustCompile(`(?m)^[a-z_]+:`)
	// spaces is a run of spaces, which the proof reads as one space.
	spaces = regexp.MustCompile(` +`)

	// fields are the three blocks the conversion reads.
	fields = []string{`description:`, `nouns:`, `idlemessages:`}
)

// main reads the flags and runs the conversion or the check.
func main() {
	data := flag.String("data", "_datafiles/world/dogmud", "data root (rooms/, mobs/, items/)")
	out := flag.String("out", "", "folder the converted files are written to, mirroring the zone folders")
	report := flag.String("report", "", "TSV of every removed tag")
	check := flag.Bool("check", false, "check the room files in place: only kept tags may remain in the three fields")
	flag.Parse()
	if err := run(*data, *out, *report, *check); err != nil {
		fmt.Fprintln(os.Stderr, "noun_tag_convert:", err)
		os.Exit(1)
	}
}

// setDataFiles points FilePaths.DataFiles at dir in memory only, as
// cmd/dialoguecheck does, and checks it took.
func setDataFiles(dir string) error {
	if err := configs.AddOverlayOverrides(map[string]any{"FilePaths.DataFiles": dir}); err != nil {
		return err
	}
	if got := string(configs.GetFilePathsConfig().DataFiles); got != dir {
		return fmt.Errorf("could not point FilePaths.DataFiles at %s (it reads %s; does config-overrides.yaml set it?)", dir, got)
	}
	return nil
}

// roomFile is one boot room file: its zone folder and path under rooms/.
type roomFile struct {
	zone, rel, path string
}

// bootRoomFiles lists the files boot loads under <data>/rooms, by the same
// pattern boot uses (rooms.RoomFilePattern on the base name).
func bootRoomFiles(data string) ([]roomFile, error) {
	root := filepath.Join(data, `rooms`)
	var files []roomFile
	err := util.WalkDirTolerant(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if ok, _ := filepath.Match(rooms.RoomFilePattern, d.Name()); !ok {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		files = append(files, roomFile{zone: strings.SplitN(rel, `/`, 2)[0], rel: rel, path: p})
		return nil
	})
	slices.SortFunc(files, func(a, b roomFile) int { return strings.Compare(a.rel, b.rel) })
	return files, err
}

// run sets the world as cmd/dialoguecheck does, then checks the room files in
// place (check) or converts every boot room file into outDir and writes the
// report.
func run(data, outDir, reportPath string, check bool) error {
	absData, err := filepath.Abs(data)
	if err != nil {
		return err
	}
	data = filepath.ToSlash(absData)

	mudlog.SetupLogger(nil, "LOW", "", false)
	if _, err := os.Stat(filepath.Join("_datafiles", "config.yaml")); err == nil {
		if err := configs.ReloadConfig(); err != nil {
			return err
		}
	}
	if err := setDataFiles(data); err != nil {
		return err
	}
	files, err := bootRoomFiles(data)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("no room files found; check -data")
	}

	if check {
		return runCheck(files)
	}
	if outDir == "" || reportPath == "" {
		return errors.New("-out and -report are required (or -check)")
	}

	restore, err := devtools.LoadNounWorldData(data)
	if err != nil {
		return err
	}
	defer restore()

	// Boot's loader, one zone folder at a time, for each room's finder context.
	world := map[int]*rooms.Room{}
	zones := []string{}
	for _, f := range files {
		if !slices.Contains(zones, f.zone) {
			zones = append(zones, f.zone)
		}
	}
	for _, z := range zones {
		dir := filepath.Join(data, `rooms`, z)
		loaded, err := fileloader.LoadAllFlatFiles[int, *rooms.Room](dir, rooms.RoomFilePattern)
		if err != nil {
			return fmt.Errorf("loading %s: %w", dir, err)
		}
		n := 0
		for _, f := range files {
			if f.zone == z {
				n++
			}
		}
		if len(loaded) != n {
			return fmt.Errorf("zone %s: boot's loader read %d rooms, %d room files match the pattern on disk", z, len(loaded), n)
		}
		maps.Copy(world, loaded)
	}

	var rows []reportRow
	idle := map[int][]convertedText{} // idle lines of a room that held tags, converted
	changedZones := map[string]bool{}
	changedFiles, removed := 0, 0
	for _, f := range files {
		src, err := os.ReadFile(f.path)
		if err != nil {
			return err
		}
		res, err := convertFile(src)
		if err != nil {
			return fmt.Errorf("%s: %w", f.rel, err)
		}
		if len(res.outside) > 0 {
			fmt.Printf("LEFT ALONE %s: tags outside the three fields: %s\n", f.rel, strings.Join(res.outside, `, `))
		}
		var oldRoom rooms.Room
		if err := yaml.Unmarshal(src, &oldRoom); err != nil {
			return fmt.Errorf("%s: %w", f.rel, err)
		}
		r := world[oldRoom.RoomId]
		if r == nil {
			return fmt.Errorf("%s: room %d is not in boot's load", f.rel, oldRoom.RoomId)
		}
		texts := roomTexts(&oldRoom)
		conv, n, err := convertTexts(texts)
		if err != nil {
			return fmt.Errorf("%s: %w", f.rel, err)
		}
		if n != res.removed {
			return fmt.Errorf("%s: the file text lost %d tags, its parsed strings %d", f.rel, res.removed, n)
		}
		if res.removed == 0 {
			continue
		}
		if err := proveOnlyTagsChanged(src, res, &oldRoom); err != nil {
			return fmt.Errorf("%s: %w", f.rel, err)
		}
		dst := filepath.Join(outDir, filepath.FromSlash(f.rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, res.out, 0o644); err != nil {
			return err
		}
		changedFiles++
		removed += res.removed
		changedZones[f.zone] = true
		for _, c := range conv {
			if strings.HasPrefix(c.field, `idlemessages`) {
				idle[oldRoom.RoomId] = append(idle[oldRoom.RoomId], c)
			}
			rows = append(rows, rowsFor(f.zone, r, c.field, c)...)
		}
	}

	// An idle line set borrowed by a room whose first line is a room id is
	// judged with the borrowing room's nouns, once per borrower.
	for _, id := range slices.Sorted(maps.Keys(world)) {
		b := world[id]
		if len(b.IdleMessages) == 0 {
			continue
		}
		src, err := strconv.Atoi(b.IdleMessages[0])
		if err != nil || src == id {
			continue
		}
		for _, c := range idle[src] {
			rows = append(rows, rowsFor(b.Zone, b, fmt.Sprintf("%s (borrowed from %d)", c.field, src), c)...)
		}
	}

	if err := writeReport(reportPath, rows); err != nil {
		return err
	}
	fmt.Printf("converted %d files, removed %d tags; %d report rows\n", changedFiles, removed, len(rows))
	fmt.Printf("changed zones (%d): %s\n", len(changedZones), strings.Join(slices.Sorted(maps.Keys(changedZones)), ` `))
	return nil
}

// runCheck is the -check mode: every tag in the three fields of every boot
// room file, other than the kept ones, is a problem; tags in other fields are
// listed.
func runCheck(files []roomFile) error {
	problems := 0
	kept := 0
	for _, f := range files {
		src, err := os.ReadFile(f.path)
		if err != nil {
			return err
		}
		text := string(src)
		for _, b := range topBlocks(text) {
			blk := text[b.start:b.end]
			if !slices.Contains(fields, b.key) {
				if strings.Contains(blk, `<ansi`) {
					fmt.Printf("OUTSIDE %s: %s holds %d tags (left alone)\n", f.rel, b.key, strings.Count(blk, `<ansi`))
				}
				continue
			}
			covered := 0
			for _, m := range tagRe.FindAllStringSubmatch(blk, -1) {
				covered++
				if rooms.IsKeptRoomTextTag(m[1]) {
					kept++
					continue
				}
				problems++
				fmt.Printf("TAG %s: %s still holds fg=%q around %q\n", f.rel, b.key, m[1], clip(m[2]))
			}
			if open := strings.Count(blk, `<ansi`); open != covered {
				problems++
				fmt.Printf("TAG %s: %s holds %d open tags, %d complete ones\n", f.rel, b.key, open, covered)
			}
		}
	}
	fmt.Printf("checked %d room files: %d problems, %d kept tags\n", len(files), problems, kept)
	if problems > 0 {
		return fmt.Errorf("%d tags other than the kept ones remain", problems)
	}
	return nil
}

// clip is s on one line, cut to 60 bytes, for a message.
func clip(s string) string {
	s = strings.Join(strings.Fields(s), ` `)
	if len(s) > 60 {
		return s[:60] + `...`
	}
	return s
}

// block is one top-level key's byte range in a file's text.
type block struct {
	key        string
	start, end int
}

// topBlocks splits text at its top-level keys.
func topBlocks(text string) []block {
	locs := keyLine.FindAllStringIndex(text, -1)
	var out []block
	for i, l := range locs {
		end := len(text)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		out = append(out, block{key: text[l[0]:l[1]], start: l[0], end: end})
	}
	return out
}

// fileResult is what convertFile made of one file.
type fileResult struct {
	out      []byte
	removed  int      // tags removed
	refolded bool     // a paragraph was re-folded
	outside  []string // tags left alone in other fields
}

// convertFile removes the non-kept tags from the three blocks of src.
func convertFile(src []byte) (fileResult, error) {
	text := string(src)
	var res fileResult
	var sb strings.Builder
	last := 0
	for _, b := range topBlocks(text) {
		blk := text[b.start:b.end]
		if !slices.Contains(fields, b.key) {
			if n := strings.Count(blk, `<ansi`); n > 0 {
				res.outside = append(res.outside, fmt.Sprintf("%s%d", b.key, n))
			}
			continue
		}
		nb, n, refolded, err := convertBlock(b.key, blk)
		if err != nil {
			return res, fmt.Errorf("%s %w", b.key, err)
		}
		sb.WriteString(text[last:b.start])
		sb.WriteString(nb)
		last = b.end
		res.removed += n
		res.refolded = res.refolded || refolded
	}
	sb.WriteString(text[last:])
	res.out = []byte(sb.String())
	return res, nil
}

// convertBlock removes the non-kept tags from one block, re-folding the
// paragraphs of a folded description where a tag's open tag ran over a line
// break. It reports how many tags it removed.
func convertBlock(key, blk string) (string, int, bool, error) {
	var sb strings.Builder
	last, removed, keptTags := 0, 0, 0
	var joins []int // offsets in the new block where an open tag's line break was removed
	for _, m := range tagRe.FindAllStringSubmatchIndex(blk, -1) {
		colour := blk[m[2]:m[3]]
		inner := blk[m[4]:m[5]]
		if strings.Contains(inner, `<ansi`) {
			return ``, 0, false, fmt.Errorf("a tag is nested inside another (fg=%q around %q): not guessed at", colour, clip(inner))
		}
		if rooms.IsKeptRoomTextTag(colour) {
			keptTags++
			sb.WriteString(blk[last:m[1]])
			last = m[1]
			continue
		}
		sb.WriteString(blk[last:m[0]])
		// In a folded description any tag over a line break can leave a line
		// joined, empty or indented past its paragraph (a close tag that
		// began a line): re-fold. In the plain scalars of nouns and idle
		// lines a continuation line's indent is ignored, so only an open tag
		// over a break (none shipped) is refused below.
		if key == `description:` && strings.Contains(blk[m[0]:m[1]], "\n") {
			joins = append(joins, sb.Len())
		} else if strings.Contains(blk[m[0]:m[4]], "\n") {
			return ``, 0, false, fmt.Errorf("an open tag spans lines in %s, which is not a folded description: not guessed at", key)
		}
		sb.WriteString(inner)
		if key == `description:` && strings.Contains(blk[m[0]:m[1]], "\n") {
			joins = append(joins, sb.Len()) // the close tag's end, in a paragraph of its own if the text crossed a break
		}
		last = m[1]
		removed++
	}
	sb.WriteString(blk[last:])
	nb := sb.String()
	if got := strings.Count(nb, `<ansi`); got != keptTags {
		return ``, 0, false, fmt.Errorf("holds %d unmatched or odd open tags after the conversion (%d kept)", got-keptTags, keptTags)
	}
	if removed == 0 || len(joins) == 0 {
		return nb, removed, false, nil
	}

	// A tag's open tag ran over a line break and the break is gone: re-fold.
	lines := strings.SplitAfter(nb, "\n")
	header := strings.TrimRight(lines[0], "\r\n")
	switch {
	case strings.HasSuffix(header, `|`) || strings.HasSuffix(header, `|-`) || strings.HasSuffix(header, `|+`):
		return nb, removed, false, nil // a literal scalar keeps its line breaks
	case !(strings.HasSuffix(header, `>`) || strings.HasSuffix(header, `>-`) || strings.HasSuffix(header, `>+`)) || key != `description:`:
		return ``, 0, false, fmt.Errorf("an open tag spans lines in %q, which is not a folded description: not guessed at", header)
	}
	// A line the source indents past its paragraph keeps its break: refuse.
	// (The conversion itself can indent one, a close tag that began a line, so
	// this reads the source block, not the new one.)
	oldLines := strings.SplitAfter(blk, "\n")
	baseIndent := -1
	for _, l := range oldLines[1:] {
		if strings.TrimSpace(l) == `` {
			continue
		}
		ind := len(l) - len(strings.TrimLeft(l, ` `))
		if baseIndent < 0 {
			baseIndent = ind
		}
		if ind != baseIndent {
			return ``, 0, false, fmt.Errorf("a line is indented unlike its paragraph (it keeps its break): %q", strings.TrimRight(l, "\r\n"))
		}
	}
	refolded, err := refold(lines, joins)
	if err != nil {
		return ``, 0, false, err
	}
	return refolded, removed, true, nil
}

// refold re-folds each paragraph of a folded block that holds one of the
// join offsets (offsets into the joined text of lines), as the folder room
// saves use: per paragraph, never folding a paragraph break into a space.
func refold(lines []string, joins []int) (string, error) {
	var sb strings.Builder
	sb.WriteString(lines[0])
	body := lines[1:]
	offset := len(lines[0])
	eol := "\n" // the file's own line ending (a Windows checkout holds CRLF)
	if strings.HasSuffix(lines[0], "\r\n") {
		eol = "\r\n"
	}
	indent := ``
	for _, l := range body {
		if strings.TrimSpace(l) != `` {
			indent = l[:len(l)-len(strings.TrimLeft(l, ` `))]
			break
		}
	}
	if indent == `` {
		return ``, errors.New(`a folded block with no indented text`)
	}
	width := rooms.ProseWrapWidth - len(indent)

	i := 0
	for i < len(body) {
		if strings.TrimSpace(body[i]) == `` {
			sb.WriteString(body[i])
			offset += len(body[i])
			i++
			continue
		}
		j := i
		runStart, runLen := offset, 0
		for j < len(body) && strings.TrimSpace(body[j]) != `` {
			runLen += len(body[j])
			j++
		}
		run := body[i:j]
		affected := false
		for _, o := range joins {
			if o >= runStart && o <= runStart+runLen {
				affected = true
			}
		}
		if !affected {
			for _, l := range run {
				sb.WriteString(l)
			}
		} else {
			words := make([]string, 0, len(run))
			for _, l := range run {
				words = append(words, strings.TrimSpace(l))
			}
			para := strings.Join(words, ` `)
			if strings.Contains(para, `  `) {
				return ``, fmt.Errorf("WrapProse refuses a double space in %q", clip(para))
			}
			var folded []string
			if len(para) <= width {
				folded = []string{para}
			} else {
				var ok bool
				folded, ok = rooms.WrapProse(para, width)
				if !ok {
					return ``, fmt.Errorf("WrapProse refused %q (a word wider than the line)", clip(para))
				}
			}
			for _, l := range folded {
				sb.WriteString(indent + l + eol)
			}
		}
		offset += runLen
		i = j
	}
	return sb.String(), nil
}

// ---- the proof ----

// proveOnlyTagsChanged parses the new file back and compares it, field by
// field, with the old file's strings stripped of the same tags (runs of spaces
// folded to one, line breaks kept distinct); a file with no re-fold must also
// equal the old text stripped by a second, stack based pass byte for byte.
func proveOnlyTagsChanged(src []byte, res fileResult, oldRoom *rooms.Room) error {
	var newRoom rooms.Room
	if err := yaml.Unmarshal(res.out, &newRoom); err != nil {
		return fmt.Errorf("the converted file does not parse: %w", err)
	}
	want := *oldRoom
	want.Description = foldSpaces(stripTags(oldRoom.Description))
	want.Nouns = map[string]string{}
	for k, v := range oldRoom.Nouns {
		want.Nouns[k] = foldSpaces(stripTags(v))
	}
	want.IdleMessages = nil
	for _, m := range oldRoom.IdleMessages {
		want.IdleMessages = append(want.IdleMessages, foldSpaces(stripTags(m)))
	}
	got := newRoom
	got.Description = foldSpaces(newRoom.Description)
	got.Nouns = map[string]string{}
	for k, v := range newRoom.Nouns {
		got.Nouns[k] = foldSpaces(v)
	}
	got.IdleMessages = nil
	for _, m := range newRoom.IdleMessages {
		got.IdleMessages = append(got.IdleMessages, foldSpaces(m))
	}
	if len(oldRoom.Nouns) == 0 {
		want.Nouns, got.Nouns = nil, nil
	}
	if !reflect.DeepEqual(want, got) {
		return fmt.Errorf("the converted file differs from the source beyond the removed tags:\n%s", firstDifference(want, got))
	}
	if res.refolded {
		return nil
	}
	text := string(src)
	var sb strings.Builder
	last := 0
	for _, b := range topBlocks(text) {
		if !slices.Contains(fields, b.key) {
			continue
		}
		sb.WriteString(text[last:b.start])
		sb.WriteString(stackStrip(text[b.start:b.end]))
		last = b.end
	}
	sb.WriteString(text[last:])
	if sb.String() != string(res.out) {
		return errors.New("the converted file is not the source with exactly those tags stripped (stack pass)")
	}
	return nil
}

// firstDifference names the first of the three fields where want and got differ.
func firstDifference(want, got rooms.Room) string {
	if want.Description != got.Description {
		return fmt.Sprintf("description:\n want %q\n got  %q", want.Description, got.Description)
	}
	if !reflect.DeepEqual(want.Nouns, got.Nouns) {
		return fmt.Sprintf("nouns:\n want %q\n got  %q", want.Nouns, got.Nouns)
	}
	if !reflect.DeepEqual(want.IdleMessages, got.IdleMessages) {
		return fmt.Sprintf("idlemessages:\n want %q\n got  %q", want.IdleMessages, got.IdleMessages)
	}
	return `another field`
}

// stripTags is s without its non-kept tags, by the same pattern the
// conversion uses.
func stripTags(s string) string {
	return tagRe.ReplaceAllStringFunc(s, func(m string) string {
		sm := tagRe.FindStringSubmatch(m)
		if rooms.IsKeptRoomTextTag(sm[1]) {
			return m
		}
		return sm[2]
	})
}

// foldSpaces is s with each run of spaces as one space; a line break stays.
func foldSpaces(s string) string { return spaces.ReplaceAllString(s, ` `) }

// tagToken is one open tag (with its colour) or a close tag, for stackStrip.
var tagToken = regexp.MustCompile(`<ansi\s+fg="([^"]+)">|</ansi>`)

// stackStrip is blk with each non-kept tag's open and close tokens dropped,
// found by walking the tokens with a stack (no pattern of tag and text): a
// second way to the same bytes as convertBlock, for the proof.
func stackStrip(blk string) string {
	var sb strings.Builder
	var stack []bool // per open tag: dropped
	last := 0
	for _, m := range tagToken.FindAllStringSubmatchIndex(blk, -1) {
		sb.WriteString(blk[last:m[0]])
		last = m[1]
		tok := blk[m[0]:m[1]]
		if tok == `</ansi>` {
			drop := false
			if len(stack) > 0 {
				drop = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
			}
			if !drop {
				sb.WriteString(tok)
			}
			continue
		}
		drop := !rooms.IsKeptRoomTextTag(blk[m[2]:m[3]])
		stack = append(stack, drop)
		if !drop {
			sb.WriteString(tok)
		}
	}
	sb.WriteString(blk[last:])
	return sb.String()
}

// ---- the report ----

// namedText is one string of a room's three fields.
type namedText struct {
	field, text string
}

// roomTexts is the strings of a room's three fields, in file order.
func roomTexts(r *rooms.Room) []namedText {
	out := []namedText{{`description`, r.Description}}
	for _, k := range slices.Sorted(maps.Keys(r.Nouns)) {
		out = append(out, namedText{`nouns:` + k, r.Nouns[k]})
	}
	for i, m := range r.IdleMessages {
		out = append(out, namedText{fmt.Sprintf(`idlemessages[%d]`, i), m})
	}
	return out
}

// removedTag is one tag taken out of a converted text: its colour, and where
// its text sits in the converted string.
type removedTag struct {
	colour     string
	start, end int
}

// convertedText is one string after its tags were removed.
type convertedText struct {
	field string
	text  string
	tags  []removedTag
}

// convertTexts strips each text's non-kept tags, recording where each tag's
// text lands, and counts the tags. A tag nested in another is an error.
func convertTexts(texts []namedText) ([]convertedText, int, error) {
	var out []convertedText
	total := 0
	for _, t := range texts {
		var sb strings.Builder
		var tags []removedTag
		last := 0
		for _, m := range tagRe.FindAllStringSubmatchIndex(t.text, -1) {
			colour := t.text[m[2]:m[3]]
			inner := t.text[m[4]:m[5]]
			if strings.Contains(inner, `<ansi`) {
				return nil, 0, fmt.Errorf("%s: a tag is nested inside another (fg=%q)", t.field, colour)
			}
			if rooms.IsKeptRoomTextTag(colour) {
				sb.WriteString(t.text[last:m[1]])
				last = m[1]
				continue
			}
			sb.WriteString(t.text[last:m[0]])
			start := sb.Len()
			sb.WriteString(inner)
			tags = append(tags, removedTag{colour: colour, start: start, end: sb.Len()})
			last = m[1]
		}
		sb.WriteString(t.text[last:])
		total += len(tags)
		if len(tags) > 0 {
			out = append(out, convertedText{field: t.field, text: sb.String(), tags: tags})
		}
	}
	return out, total, nil
}

// reportRow is one line of the report.
type reportRow struct {
	zone     string
	room     int
	field    string
	colour   string
	text     string
	placed   string
	mark     string
	sentence string
}

// rowsFor judges each removed tag of c with room r's nouns.
func rowsFor(zone string, r *rooms.Room, field string, c convertedText) []reportRow {
	spans := rooms.FindNounSpans(c.text, r.Nouns)
	var rows []reportRow
	for _, t := range c.tags {
		placed := `not a noun`
		for _, s := range spans {
			if s.Start == t.start && s.End == t.end {
				placed = `noun`
				break
			}
			if s.Start < t.end && t.start < s.End {
				placed = `partial`
			}
		}
		x := strings.Join(strings.Fields(c.text[t.start:t.end]), ` `)
		mark := ``
		if placed != `noun` {
			mark = markFor(r, x)
		}
		rows = append(rows, reportRow{zone, r.RoomId, field, t.colour, x, placed, mark, sentenceAround(c.text, t.start, t.end)})
	}
	return rows
}

// markFor is the review hint for a tagged word the finder does not place
// whole (Decisions: Task 11's marks): never a noun (look already reaches it as
// an exit, container or creature) or text fix (a spelling or a part of a noun
// the room already has).
func markFor(r *rooms.Room, x string) string {
	if r.LookObjectBeforeNouns(nil, x).Kind != rooms.LookNoObject {
		return `never a noun`
	}
	xf := rooms.NameForm(x)
	for _, name := range r.SpawnedMobNames() {
		nf := rooms.NameForm(name)
		if xf != `` && (nf == xf || strings.HasSuffix(nf, ` `+xf)) {
			return `never a noun`
		}
	}
	keys := slices.Collect(maps.Keys(r.Nouns))
	keys = append(keys, slices.Collect(maps.Keys(r.HiddenNouns))...)
	for _, k := range keys {
		kf := rooms.NameForm(k)
		if util.NounsDifferOnlyByNumber(util.NounFold(x), util.NounFold(k)) ||
			util.NounFold(x) == util.NounFold(k) ||
			(xf != `` && slices.Contains(strings.Fields(kf), xf)) {
			return `text fix`
		}
	}
	return ``
}

// sentenceAround is the sentence of text holding [start, end), on one line.
func sentenceAround(text string, start, end int) string {
	a := start
	for a > 0 {
		if strings.ContainsRune(`.!?`, rune(text[a-1])) && (a == len(text) || text[a] == ' ' || text[a] == '\n') {
			break
		}
		a--
	}
	b := end
	for b < len(text) {
		if strings.ContainsRune(`.!?`, rune(text[b])) {
			b++
			break
		}
		b++
	}
	return strings.Join(strings.Fields(text[a:b]), ` `)
}

// writeReport writes rows as a TSV with a header line.
func writeReport(path string, rows []reportRow) error {
	var sb strings.Builder
	sb.WriteString("zone\troom\tfield\tcolour\ttext\tplaced\tmark\tsentence\n")
	clean := func(s string) string { return strings.NewReplacer("\t", ` `, "\n", ` `).Replace(s) }
	for _, r := range rows {
		fmt.Fprintf(&sb, "%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\n", r.zone, r.room, clean(r.field), r.colour, clean(r.text), r.placed, r.mark, clean(r.sentence))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(sb.String()), 0o644)
}
