package guards

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/devtools"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// maxRoomNouns is the most nouns a room may have. Owner, 2026-12-08: "Let's
// make the limit 5 and just put guidance in the writing guide for rooms that
// a max of 3 is encouraged. Trim the 25 that have 6 or more instead". A
// noun is a real `nouns:` entry: an alias (a value starting with ":") is
// another name for one of them and shows no button, and a hidden noun is
// not counted.
const maxRoomNouns = 5

// TestNounCount_NoRoomHasMoreThanFiveNouns holds the owner's cap
// (maxRoomNouns) in every zone; the pending list does not apply to a ruling.
func TestNounCount_NoRoomHasMoreThanFiveNouns(t *testing.T) {
	loadNounWorldData(t)
	dataFiles := configs.GetFilePathsConfig().DataFiles.String()
	zones, err := devtools.NounWorldZones(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	if len(zones) == 0 {
		t.Fatalf("no zone folders under %s: the check would read nothing", dataFiles)
	}
	var problems []string
	roomsChecked := 0
	for _, zone := range zones {
		rs, onDisk := nounRoomFiles(t, zone)
		if len(rs) != onDisk {
			t.Errorf("zone %s: boot's loader read %d rooms of %d files matching %q", zone, len(rs), onDisk, rooms.RoomFilePattern)
		}
		for _, r := range rs {
			if p := roomNounCountProblem(zone, r); p != `` {
				problems = append(problems, p)
			}
			roomsChecked++
		}
	}
	t.Logf("checked %d zones, %d rooms; %d over %d nouns", len(zones), roomsChecked, len(problems), maxRoomNouns)
	for _, p := range problems {
		t.Error(p)
	}
}

// roomNounCountProblem is the problem when r has more than maxRoomNouns
// nouns, else "". Its nouns are Room.NounReadingOrder: the noun keys, alias
// entries left out, the list look's long press shows.
func roomNounCountProblem(zone string, r *rooms.Room) string {
	keys := r.NounReadingOrder()
	if len(keys) <= maxRoomNouns {
		return ``
	}
	return fmt.Sprintf("%s room %d has %d nouns (%s): at most %d, and 3 is encouraged (owner 2026-12-08); drop the plain fixtures and keep their facts in the description", zone, r.RoomId, len(keys), strings.Join(keys, `, `), maxRoomNouns)
}

// TestNounCount_TheCheckCanFail proves the world check can find what it
// looks for: six nouns fail; five nouns with an alias and a hidden noun
// pass, since neither of those counts.
func TestNounCount_TheCheckCanFail(t *testing.T) {
	loadNounWorldData(t)
	six := &rooms.Room{RoomId: 1, Description: `An anvil, a forge, a bench, a barrel, a rack and a stool.`,
		Nouns: map[string]string{`anvil`: `A.`, `forge`: `F.`, `bench`: `B.`, `barrel`: `B.`, `rack`: `R.`, `stool`: `S.`}}
	if p := roomNounCountProblem(`test`, six); !strings.Contains(p, `room 1 has 6 nouns`) {
		t.Errorf("six nouns: want a problem naming 6 nouns, got %q", p)
	}
	five := &rooms.Room{RoomId: 2, Description: `An anvil, a forge, a bench, a barrel and a rack.`,
		Nouns:       map[string]string{`anvil`: `A.`, `forge`: `F.`, `bench`: `B.`, `barrel`: `B.`, `rack`: `R.`, `cask`: `:barrel`},
		HiddenNouns: map[string]rooms.HiddenNoun{`crack`: {Description: `A crack.`}}}
	if p := roomNounCountProblem(`test`, five); p != `` {
		t.Errorf("five nouns, an alias and a hidden noun: want no problem, got %q", p)
	}
}
