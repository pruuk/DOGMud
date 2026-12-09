package main

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"gopkg.in/yaml.v2"
)

// convertRoom is src converted and proved, as run does for a file.
func convertRoom(t *testing.T, src string) (string, fileResult) {
	t.Helper()
	res, err := convertFile([]byte(src))
	if err != nil {
		t.Fatalf("convertFile: %v", err)
	}
	var old rooms.Room
	if err := yaml.Unmarshal([]byte(src), &old); err != nil {
		t.Fatal(err)
	}
	if res.removed > 0 {
		if err := proveOnlyTagsChanged([]byte(src), res, &old); err != nil {
			t.Fatalf("proof: %v", err)
		}
	}
	return string(res.out), res
}

func TestConvert_PlainTagsGoAndKeptTagsStay(t *testing.T) {
	src := "roomid: 1\ndescription: >\n  A <ansi fg=\"itemname\">cart</ansi> and a <ansi fg=\"mobname\">guard</ansi>\n  by the <ansi fg=\"command\">gate</ansi>.\nidlemessages:\n- A <ansi fg=\"cyan\">bell\n  rings</ansi> twice.\nhidden_nouns:\n  x:\n    description: <ansi fg=\"red\">y</ansi>\n"
	got, res := convertRoom(t, src)
	want := "roomid: 1\ndescription: >\n  A cart and a <ansi fg=\"mobname\">guard</ansi>\n  by the <ansi fg=\"command\">gate</ansi>.\nidlemessages:\n- A bell\n  rings twice.\nhidden_nouns:\n  x:\n    description: <ansi fg=\"red\">y</ansi>\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if res.removed != 2 || res.refolded {
		t.Errorf("removed %d, refolded %v", res.removed, res.refolded)
	}
	if len(res.outside) != 1 {
		t.Errorf("a tag outside the three fields must be listed, got %v", res.outside)
	}
}

func TestConvert_AnOpenTagOverALineBreakRefoldsItsParagraph(t *testing.T) {
	long := strings.Repeat("word ", 12)
	src := "description: >\n  " + long + "the <ansi\n  fg=\"itemname\">loading dock</ansi> proper runs the depot's\n  west side.\n\n  Second paragraph stays apart\n  from the first.\n"
	got, res := convertRoom(t, src)
	if !res.refolded {
		t.Fatal("expected a re-fold")
	}
	for l := range strings.SplitSeq(got, "\n") {
		if len(l) > rooms.ProseWrapWidth {
			t.Errorf("line over the width: %q", l)
		}
	}
	if !strings.Contains(got, "\n\n  Second paragraph stays apart\n  from the first.\n") {
		t.Errorf("the second paragraph must stay as written, and apart:\n%s", got)
	}
	if strings.Contains(got, "<ansi") {
		t.Errorf("a tag remains:\n%s", got)
	}
}

func TestConvert_ACloseTagThatBeganALineDoesNotIndentTheNextWords(t *testing.T) {
	src := "description: >\n  one of <ansi fg=\"itemname\">marks\n  </ansi> is different and runs on for a good while so that\n  the paragraph is long enough to need two lines when joined up.\n"
	got, _ := convertRoom(t, src)
	for _, l := range strings.Split(got, "\n")[1:] {
		if strings.HasPrefix(l, "   ") {
			t.Errorf("a line is indented past its paragraph: %q", l)
		}
	}
}

func TestConvert_CRLFStaysCRLF(t *testing.T) {
	src := "description: >\r\n  a <ansi\r\n  fg=\"itemname\">cart</ansi> stands here\r\n"
	got, _ := convertRoom(t, src)
	if strings.Count(got, "\r\n") != strings.Count(got, "\n") {
		t.Errorf("mixed line endings: %q", got)
	}
}

func TestConvert_ANestedTagIsAnErrorNotAGuess(t *testing.T) {
	src := "description: >\n  a <ansi fg=\"cyan\">big <ansi fg=\"itemname\">cart</ansi> here</ansi>\n"
	if _, err := convertFile([]byte(src)); err == nil {
		t.Fatal("a nested tag must stop the run")
	}
}

// judge converts one description holding hand tags and returns the report
// rows for a room whose nouns are nouns.
func judge(t *testing.T, nouns map[string]string, desc string) []reportRow {
	t.Helper()
	defer keywords.SeedKeywordsForTest()()
	conv, _, err := convertTexts([]namedText{{`description`, desc}})
	if err != nil {
		t.Fatal(err)
	}
	if len(conv) != 1 {
		t.Fatalf("want one converted text, got %d", len(conv))
	}
	r := &rooms.Room{RoomId: 1, Nouns: nouns}
	return rowsFor(`zone`, r, `description`, conv[0])
}

func TestReport_ALaterMentionOfALitNounIsLitElsewhere(t *testing.T) {
	rows := judge(t, map[string]string{`market cross`: `x`},
		`The <ansi fg="itemname">market cross</ansi> rises. Beside the <ansi fg="itemname">market cross</ansi> a stall.`)
	if len(rows) != 2 || rows[0].placed != `noun` || rows[0].mark != `` {
		t.Fatalf("first mention: %+v", rows)
	}
	if rows[1].placed != `lit elsewhere` || rows[1].mark != `lit elsewhere` {
		t.Errorf("later mention: placed %q mark %q, want lit elsewhere for both", rows[1].placed, rows[1].mark)
	}
}

func TestReport_ALeadingArticleOrSpaceInTheTagIsNotPartial(t *testing.T) {
	for _, tag := range []string{`the welcome stone`, ` welcome stone `, `A welcome stone`} {
		rows := judge(t, map[string]string{`welcome stone`: `x`}, `Beside the gate, <ansi fg="itemname">`+tag+`</ansi> leans.`)
		if len(rows) != 1 || rows[0].placed != `noun` || rows[0].mark != `` {
			t.Errorf("tag %q: %+v, want placed noun and no mark", tag, rows)
		}
	}
}

func TestReport_APartOfANounTheFinderDoesNotLightIsATextFix(t *testing.T) {
	rows := judge(t, map[string]string{`blood moss`: `x`},
		`Thick <ansi fg="itemname">moss</ansi> hangs. Blood moss grows lower down.`)
	if len(rows) != 1 || rows[0].placed != `not a noun` || rows[0].mark != `text fix` {
		t.Errorf("got %+v, want not a noun / text fix", rows)
	}
}

func TestConvert_ALiteralBlockKeepsItsBreaks(t *testing.T) {
	src := "description: |\n  a <ansi\n  fg=\"itemname\">cart</ansi> here\n  next line\n"
	res, err := convertFile([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if res.refolded || strings.Count(string(res.out), "\n") != 3 {
		t.Errorf("a literal scalar must keep its lines: %q", res.out)
	}
}
