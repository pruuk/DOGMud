package guards

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/devtools"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// TestNounShadow_NoNounIsNamedForAnExitOrContainer holds the owner's ruling
// (2026-12-08, "yes, exits and containers should never be room nouns"): no
// room noun takes the name of an exit or a container of its own room.
// `look <word>` reaches the exit or container before the room's nouns, so
// such a noun's text can never be read.
//
// "Takes the name" is look's own rule, never a second matcher: the check is
// Room.LookObjectOfKey, the call NounShadowed, the deck and the Task 12
// report (tools/noun_review_report) make. It runs for a character who has
// found every hidden noun, every hidden container and every secret exit of
// the room (knowerOfAll), because the ruling says never: a noun a secret
// exit takes once found is as unreadable as one a plain exit takes.
//
// Every key is checked, in every zone (the pending list does not apply to a
// ruling): the room's noun keys, aliases included (an alias key look never
// reaches is dead too), and its hidden noun keys. A loaded room has no
// sealed crate (runtime state), so the crate case is pinned in memory by
// internal/rooms/noun_order_test.go.
func TestNounShadow_NoNounIsNamedForAnExitOrContainer(t *testing.T) {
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
	roomsChecked, keysChecked := 0, 0
	for _, zone := range zones {
		rs, onDisk := nounRoomFiles(t, zone)
		if len(rs) != onDisk {
			t.Errorf("zone %s: boot's loader read %d rooms of %d files matching %q", zone, len(rs), onDisk, rooms.RoomFilePattern)
		}
		for _, r := range rs {
			p, n := roomShadowedNouns(zone, r)
			problems = append(problems, p...)
			roomsChecked++
			keysChecked += n
		}
	}
	t.Logf("checked %d zones, %d rooms, %d noun keys; %d shadowed", len(zones), roomsChecked, keysChecked, len(problems))
	for _, p := range problems {
		t.Error(p)
	}
}

// roomShadowedNouns is one room's check: a problem per noun key look would
// not reach because an exit or container of the room takes its name, and
// how many keys it checked.
func roomShadowedNouns(zone string, r *rooms.Room) (problems []string, keys int) {
	knower := knowerOfAll(r)
	check := func(key, kind string) {
		keys++
		obj := r.LookObjectOfKey(knower, key)
		what := ``
		switch obj.Kind {
		case rooms.LookNoObject:
			return
		case rooms.LookSealedCrateAt:
			what = `the sealed crate`
		case rooms.LookContainerAt:
			what = fmt.Sprintf("the container %q", obj.Name)
		case rooms.LookExitAt:
			what = fmt.Sprintf("the exit %q", obj.Name)
		}
		problems = append(problems, fmt.Sprintf("%s room %d: %s %q is shadowed by %s: `look %s` reaches it first, so remove the noun (owner 2026-12-08)", zone, r.RoomId, kind, key, what, rooms.TrimLookFiller(key)))
	}
	for _, k := range slices.Sorted(maps.Keys(r.Nouns)) {
		check(k, `noun`)
	}
	for _, k := range r.HiddenNounKeys() {
		check(k, `hidden noun`)
	}
	return problems, keys
}

// knowerOfAll is seerWhoFoundAll (every hidden noun found) who has also
// found every hidden container and every secret exit of r.
func knowerOfAll(r *rooms.Room) *characters.Character {
	c := seerWhoFoundAll(r)
	for name, ctr := range r.Containers {
		if ctr.Hidden {
			c.AddDiscovery(r.RoomId, name)
		}
	}
	for name, ex := range r.Exits {
		if ex.Secret {
			c.LearnSecretExit(r.RoomId, name)
		}
	}
	return c
}

// TestNounShadow_TheCheckCanFail proves the world check can find what it
// looks for: a noun named for a container, a hidden container, an exit (by
// name and by direction alias) and a secret exit each fail, and a noun no
// exit or container takes passes.
func TestNounShadow_TheCheckCanFail(t *testing.T) {
	loadNounWorldData(t) // the keyword table: the direction alias lookups need it
	r := &rooms.Room{
		RoomId: 1,
		Nouns: map[string]string{
			`table`: `A table.`, `brick`: `A brick.`, `north`: `North.`,
			`n`: `:north`, `hatch`: `A hatch.`, `old well`: `A well.`,
		},
		Containers: map[string]rooms.Container{
			`bedside table`: {},
			`loose brick`:   {Hidden: true},
		},
		Exits: map[string]exit.RoomExit{
			`north`: {RoomId: 2},
			`hatch`: {RoomId: 3, Secret: true},
		},
	}
	problems, keys := roomShadowedNouns(`test`, r)
	if keys != 6 {
		t.Errorf("checked %d keys, want 6", keys)
	}
	for _, want := range []string{
		`noun "table" is shadowed by the container "bedside table"`,
		`noun "brick" is shadowed by the container "loose brick"`,
		`noun "north" is shadowed by the exit "north"`,
		`noun "n" is shadowed by the exit "north"`,
		`noun "hatch" is shadowed by the exit "hatch"`,
	} {
		if !hasProblem(problems, want) {
			t.Errorf("no problem %q in %q", want, problems)
		}
	}
	if hasProblem(problems, `"old well"`) {
		t.Errorf("old well is no exit or container, yet: %q", problems)
	}
	if len(problems) != 5 {
		t.Errorf("%d problems, want 5: %q", len(problems), problems)
	}
}
