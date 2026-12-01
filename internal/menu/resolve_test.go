package menu

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolve(t *testing.T) {
	m := talkMenu()
	cases := []struct {
		name  string
		input string
		kind  ResultKind
		id    string
	}{
		{"number", "2", Chosen, "pass"},
		{"number with spaces", "  1 ", Chosen, "feud"},
		{"leave by number", "4", Leave, ""},
		{"out of range high", "5", NoSuchNumber, ""},
		{"zero", "0", NoSuchNumber, ""},
		{"enter leaves", "", Leave, ""},
		{"exact label", "what do you carve?", Chosen, "carve"},
		{"exact id", "feud", Chosen, "feud"},
		{"exact leave label", "leave", Leave, ""},
		{"prefix is not an answer in a game menu", "how", NotAnAnswer, ""},
		{"a command is not an answer", "north", NotAnAnswer, ""},
		{"l is look, not leave", "l", NotAnAnswer, ""},
	}
	for _, c := range cases {
		r := Resolve(m, c.input)
		if r.Kind != c.kind {
			t.Errorf("%s: kind %v, want %v", c.name, r.Kind, c.kind)
			continue
		}
		if c.kind == Leave && r.Entry != nil {
			t.Errorf("%s: Leave result carries entry %+v", c.name, r.Entry)
		}
		if c.id != "" && (r.Entry == nil || r.Entry.Id != c.id) {
			t.Errorf("%s: entry %+v, want id %q", c.name, r.Entry, c.id)
		}
	}
}

func TestResolve_PrefixInBuilderMenus(t *testing.T) {
	m := Menu{Prefix: true, Entries: []Entry{{Id: "weapon", Label: "weapon"}, {Id: "wearable", Label: "wearable"}, {Id: "food", Label: "food"}}}
	if r := Resolve(m, "fo"); r.Kind != Chosen || r.Entry.Id != "food" {
		t.Fatalf("unique prefix: %+v", r)
	}
	r := Resolve(m, "we")
	if r.Kind != Ambiguous || len(r.Matches) != 2 {
		t.Fatalf("ambiguous prefix: %+v", r)
	}
}

func TestResolve_PrefixMatchingEntryAndLeaveListsBoth(t *testing.T) {
	m := Menu{Prefix: true, Entries: []Entry{{Id: "cancel", Label: "cancel order"}}, Leave: "Cancel"}
	r := Resolve(m, "can")
	if r.Kind != Ambiguous || len(r.Matches) != 2 {
		t.Fatalf("want ambiguous with 2 matches: %+v", r)
	}
	if r.Matches[1].Label != "Cancel" {
		t.Fatalf("leave not listed: %+v", r.Matches)
	}
}

func TestResolve_LeaveAliasBeatsTheNumberCheck(t *testing.T) {
	m := Menu{Entries: []Entry{{Id: "a", Label: "alpha"}}, Leave: "Done", LeaveAliases: []string{"0"}}
	if r := Resolve(m, " 0 "); r.Kind != Leave {
		t.Fatalf(`"0" with a leave alias: %+v`, r)
	}
	if r := Resolve(m, "1"); r.Kind != Chosen || r.Entry.Id != "a" {
		t.Fatalf("numbers still choose: %+v", r)
	}
	m.LeaveAliases = nil
	if r := Resolve(m, "0"); r.Kind != NoSuchNumber {
		t.Fatalf(`"0" without the alias: %+v`, r)
	}
	noLeave := Menu{Entries: []Entry{{Id: "a", Label: "alpha"}}, LeaveAliases: []string{"0"}}
	if r := Resolve(noLeave, "0"); r.Kind != NoSuchNumber {
		t.Fatalf("an alias without a Leave entry must not leave: %+v", r)
	}
}

func TestResolve_NumberEdgeCases(t *testing.T) {
	m := talkMenu()
	if r := Resolve(m, "99999999999999999999999"); r.Kind != NoSuchNumber {
		t.Errorf("overflow: %+v", r)
	}
	if r := Resolve(m, "+2"); r.Kind != NotAnAnswer {
		t.Errorf("+2 must not choose: %+v", r)
	}
	if r := Resolve(m, "-1"); r.Kind != NotAnAnswer {
		t.Errorf("-1: %+v", r)
	}
}

func TestResolve_EnterPicksDefaultBeforeLeave(t *testing.T) {
	m := Menu{Entries: []Entry{{Id: "a", Label: "A"}, {Id: "b", Label: "B"}}, Default: "b", Leave: "Cancel"}
	if r := Resolve(m, ""); r.Kind != Chosen || r.Entry.Id != "b" {
		t.Fatalf("enter with default: %+v", r)
	}
	if r := Resolve(Menu{Entries: []Entry{{Id: "a", Label: "A"}}}, ""); r.Kind != Empty {
		t.Fatalf("enter with neither: %+v", r)
	}
}

func TestResolve_AcceptText(t *testing.T) {
	m := Menu{AcceptText: true, Entries: []Entry{{Id: "server", Label: "server"}}}
	if r := Resolve(m, "server.motd"); r.Kind != Text || r.Text != "server.motd" {
		t.Fatalf("free text: %+v", r)
	}
	if r := Resolve(m, "1"); r.Kind != Chosen {
		t.Fatalf("number still chooses: %+v", r)
	}
}

func TestConfirm(t *testing.T) {
	m := Confirm(`Disband "Iron Wolves"? This cannot be undone.`, "Yes, disband it", "No, keep it")
	for in, want := range map[string]string{"1": "yes", "2": "no", "": "no", "y": "yes", "yes": "yes", "n": "no", "no": "no", "Yes, disband it": "yes"} {
		r := Resolve(m, in)
		if r.Kind != Chosen || r.Entry.Id != want {
			t.Errorf("confirm %q: %+v, want %s", in, r, want)
		}
	}
	if r := Resolve(m, "north"); r.Kind != NotAnAnswer {
		t.Errorf("confirm north: %+v", r)
	}
	if m.Leave != "" {
		t.Errorf("a confirm has no Leave entry")
	}
	if plain(renderAt80(m)) != "Disband \"Iron Wolves\"? This cannot be undone.\n\n  1.     Yes, disband it\n  2.     No, keep it\n\nType a number, or press Enter for 2." {
		t.Errorf("confirm render: %q", plain(renderAt80(m)))
	}
}

// D29: a hidden entry is matched only by its exact Id, in any case; never by
// a number, its label, an alias or a prefix. The visible entries and Enter
// resolve as they do on Confirm's card.
func TestResolve_AHiddenEntryIsMatchedOnlyByItsId(t *testing.T) {
	m := deckCard()
	m.Entries[2].Label = "Say goodbye"
	m.Entries[2].Aliases = []string{"bye"}
	for in, want := range map[string]string{"1": "yes", "2": "no", "": "no", "leave": "no", "farewell": "farewell", " FAREWELL ": "farewell"} {
		r := Resolve(m, in)
		require.Equal(t, Chosen, r.Kind, "%q", in)
		require.Equal(t, want, r.Entry.Id, "%q", in)
	}
	require.Equal(t, NoSuchNumber, Resolve(m, "3").Kind, "a hidden entry has no number")
	require.Equal(t, NotAnAnswer, Resolve(m, "Say goodbye").Kind, "not by its label")
	require.Equal(t, NotAnAnswer, Resolve(m, "bye").Kind, "not by its alias")

	pm := Menu{Prefix: true, Entries: []Entry{{Id: "fold", Label: "fold"}, {Id: "farewell", Hidden: true}}}
	r := Resolve(pm, "f")
	require.Equal(t, Chosen, r.Kind, "a prefix never reaches a hidden entry")
	require.Equal(t, "fold", r.Entry.Id)
}

// Numbers count only what the text shows.
func TestResolve_NumbersSkipAHiddenEntry(t *testing.T) {
	m := Menu{Entries: []Entry{{Id: "a", Label: "Alpha"}, {Id: "h", Hidden: true}, {Id: "b", Label: "Beta"}}, Leave: "Leave"}
	r := Resolve(m, "2")
	require.Equal(t, Chosen, r.Kind)
	require.Equal(t, "b", r.Entry.Id)
	require.Equal(t, Leave, Resolve(m, "3").Kind)
	require.Equal(t, NoSuchNumber, Resolve(m, "4").Kind)
}

// Ruling 5 (owner 2026-11-30): on a NoEnter menu a blank line is Empty, read
// before Default and Leave, so Enter neither leaves a talk list nor picks a
// card's default. Every other answer resolves as before.
func TestResolve_NoEnterAnswersNothingOnEnter(t *testing.T) {
	require.Equal(t, Leave, Resolve(talkMenu(), "").Kind, "premise: today Enter leaves the talk list")
	require.Equal(t, "no", Resolve(Confirm("Secret of X", "Accept", "Leave"), "").Entry.Id, "premise: today Enter picks the card's default")

	talk := talkMenu()
	talk.NoEnter = true
	card := deckCard()
	card.NoEnter = true
	for _, m := range []Menu{talk, card} {
		for _, in := range []string{"", "   ", "\t"} {
			require.Equal(t, Empty, Resolve(m, in).Kind, "%q on %q", in, m.Heading)
		}
	}
	require.Equal(t, Leave, Resolve(talk, "4").Kind, "Leave by its number")
	require.Equal(t, Leave, Resolve(talk, "leave").Kind, "Leave by its word")
	for in, want := range map[string]string{"1": "yes", "y": "yes", "2": "no", "n": "no", "farewell": "farewell"} {
		r := Resolve(card, in)
		require.Equal(t, Chosen, r.Kind, "%q", in)
		require.Equal(t, want, r.Entry.Id, "%q", in)
	}
}
