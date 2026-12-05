package guards

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/spells"
)

// Touch plan 3e (owner 2026-12-05, E2): the engraved glyph icons under
// _datafiles/html/public/static/images. One per spell school and one for
// Rhetoric (schools/), one per Rhetoric verb (rhetoric/), one per player
// spell (spells/). Each is 64x64, and no stray PNG sits beside them.

const spellArtSize = 64

var rhetoricVerbs = []string{"taunt", "rally", "warcry"}

// spellArtWant is the set of PNG paths (relative to the images folder, slash
// separated) the shipped game needs.
func spellArtWant(all map[string]*spells.SpellData) []string {
	want := []string{}
	for _, s := range []string{
		spells.SchoolElemental, spells.SchoolEnhancement, spells.SchoolManifestation,
		spells.SchoolMental, spells.SchoolVital, "rhetoric",
	} {
		want = append(want, "schools/"+s+".png")
	}
	for _, v := range rhetoricVerbs {
		want = append(want, "rhetoric/"+v+".png")
	}
	for id, s := range all {
		if !s.MobOnly {
			want = append(want, "spells/"+id+".png")
		}
	}
	sort.Strings(want)
	return want
}

// spellArtProblems compares the PNGs under dir (the images folder) with want:
// each wanted file exists and is 64x64, and each PNG in schools/, spells/ and
// rhetoric/ is wanted.
func spellArtProblems(dir string, want []string) []string {
	var problems []string
	wanted := map[string]bool{}
	for _, w := range want {
		wanted[w] = true
		f, err := os.Open(filepath.Join(dir, filepath.FromSlash(w)))
		if err != nil {
			problems = append(problems, w+": missing")
			continue
		}
		cfg, _, err := image.DecodeConfig(f)
		f.Close()
		switch {
		case err != nil:
			problems = append(problems, w+": not a readable PNG: "+err.Error())
		case cfg.Width != spellArtSize || cfg.Height != spellArtSize:
			problems = append(problems, w+": not 64x64")
		}
	}
	for _, sub := range []string{"schools", "spells", "rhetoric"} {
		entries, _ := os.ReadDir(filepath.Join(dir, sub))
		for _, e := range entries {
			rel := sub + "/" + e.Name()
			if !wanted[rel] {
				problems = append(problems, rel+": stray, names no school, verb or player spell")
			}
		}
	}
	return problems
}

func TestSpellArt_ShippedIconsMatchTheSet(t *testing.T) {
	dir := filepath.Join(repoRoot(t), "_datafiles", "html", "public", "static", "images")
	want := spellArtWant(shippedSpells(t))
	if len(want) < 10 {
		t.Fatalf("only %d icons wanted: the walk found too few spells", len(want))
	}
	if p := spellArtProblems(dir, want); len(p) > 0 {
		t.Fatalf("%d spell art problems:\n%s", len(p), strings.Join(p, "\n"))
	}
}

func TestSpellArt_CanFail(t *testing.T) {
	dir := t.TempDir()
	write := func(rel string, w, h int) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, image.NewNRGBA(image.Rect(0, 0, w, h))); err != nil {
			t.Fatal(err)
		}
	}
	write("spells/heal.png", spellArtSize, spellArtSize)
	want := []string{"spells/heal.png"}
	if p := spellArtProblems(dir, want); len(p) != 0 {
		t.Fatalf("clean set reported problems: %v", p)
	}
	if p := spellArtProblems(dir, append(want, "spells/mend.png")); len(p) != 1 {
		t.Errorf("missing icon: want 1 problem, got %v", p)
	}
	write("spells/stray.png", spellArtSize, spellArtSize)
	if p := spellArtProblems(dir, want); len(p) != 1 {
		t.Errorf("stray icon: want 1 problem, got %v", p)
	}
	write("spells/heal.png", 32, 32)
	if p := spellArtProblems(dir, []string{"spells/heal.png", "spells/stray.png"}); len(p) != 1 {
		t.Errorf("wrong size: want 1 problem, got %v", p)
	}
}
