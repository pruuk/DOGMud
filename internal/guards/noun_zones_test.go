package guards

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/devtools"
	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// The shared plumbing of the two 3n world checks (noun_lines_world_test.go
// and noun_label_guard_test.go): which zones they skip, which one zone a
// drafter asked for, the room files, and the game data they need.

// nounPendingZones reads the zones whose 3n writing pass has not landed:
// testdata/noun_pending_zones.txt, or the file NOUN_PENDING_FILE names (a
// scratch copy, for a full measurement without touching the tracked list).
func nounPendingZones(t *testing.T) map[string]bool {
	t.Helper()
	path := testdataPath(`noun_pending_zones.txt`)
	if p := os.Getenv(`NOUN_PENDING_FILE`); p != `` {
		path = p
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for line := range strings.SplitSeq(string(b), "\n") {
		if z := strings.TrimSpace(line); z != `` && !strings.HasPrefix(z, `#`) {
			out[z] = true
		}
	}
	return out
}

// nounZonesToCheck is each zone folder a 3n world check reads, with whether
// it is checked: NOUN_GUARD_ZONE=<zone> checks that one zone whatever the
// list says (a drafter's check of its own folder); otherwise every zone not
// pending. The zones are the folders under <DataFiles>/rooms, sorted.
func nounZonesToCheck(t *testing.T) (zones []string, checked map[string]bool) {
	t.Helper()
	dir := filepath.Join(configs.GetFilePathsConfig().DataFiles.String(), `rooms`)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("listing %s: %v", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			zones = append(zones, e.Name())
		}
	}
	slices.Sort(zones)
	if len(zones) == 0 {
		t.Fatalf("no zone folders under %s: the check would read nothing", dir)
	}

	checked = map[string]bool{}
	if only := os.Getenv(`NOUN_GUARD_ZONE`); only != `` {
		if !slices.Contains(zones, only) {
			t.Fatalf("NOUN_GUARD_ZONE=%q is not a zone folder under %s", only, dir)
		}
		checked[only] = true
		return zones, checked
	}
	pending := nounPendingZones(t)
	for z := range pending {
		if !slices.Contains(zones, z) {
			t.Errorf("the pending list names %q, which is not a zone folder under %s", z, dir)
		}
	}
	for _, z := range zones {
		if !pending[z] {
			checked[z] = true
		}
	}
	return zones, checked
}

// nounRoomFiles loads zone's rooms with boot's own loader
// (fileloader.LoadAllFlatFiles over the zone folder, rooms.RoomFilePattern: it
// parses, checks Filepath, runs Validate and refuses a duplicate id), sorted
// by id, and counts the files on disk that match the same pattern by a walk
// of its own (util.WalkDirTolerant), so a file the loader skipped shows as a
// difference, never as a hard-coded total gone stale. A room loaded so has
// no sealed crate: crates are gitignored runtime state (.gitignore:31),
// attached at boot only, and Task 6 pins the crate case in memory.
func nounRoomFiles(t *testing.T, zone string) (rs []*rooms.Room, onDisk int) {
	t.Helper()
	dir := filepath.Join(configs.GetFilePathsConfig().DataFiles.String(), `rooms`, zone)
	loaded, err := fileloader.LoadAllFlatFiles[int, *rooms.Room](dir, rooms.RoomFilePattern)
	if err != nil {
		t.Fatalf("loading %s: %v", dir, err)
	}
	for _, id := range slices.Sorted(maps.Keys(loaded)) {
		rs = append(rs, loaded[id])
	}
	err = util.WalkDirTolerant(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			if ok, _ := filepath.Match(rooms.RoomFilePattern, d.Name()); ok {
				onDisk++
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("counting %s: %v", dir, err)
	}
	return rs, onDisk
}

// TestNounPendingZones_NoneIsClean fails on a pending zone that both world
// checks pass, so the list only shrinks. A drafter's run
// (NOUN_GUARD_ZONE set) skips it: the drafter's own zone stays on the list
// until the controller takes it off (BAR round 5).
func TestNounPendingZones_NoneIsClean(t *testing.T) {
	if os.Getenv(`NOUN_GUARD_ZONE`) != `` {
		t.Skip(`a drafter's one-zone run`)
	}
	loadNounWorldData(t)
	for z := range nounPendingZones(t) {
		labels, _, _ := zoneNounProblems(t, z)
		lines := zoneNounLineProblems(t, z)
		if len(labels) == 0 && len(lines) == 0 {
			t.Errorf("zone %s is clean: remove it from testdata/noun_pending_zones.txt", z)
		}
	}
}

// loadNounWorldData loads, for this test only, what the world checks call
// into, from the shipped dogmud world, through devtools.LoadNounWorldData
// (keywords, item specs, mob specs: the loader Tasks 11 and 12's tools call
// too). The guards' default DataFiles is _datafiles/world/default, whose own
// mobs and keywords.yaml load without error and would test the wrong world
// (BAR round 5): pin the dogmud world, as rank_feature_hidden_test.go:21-25
// does. Its cleanups put everything back when the test ends (the restore
// first, then the config), so no later test inherits it and none runs
// without it.
func loadNounWorldData(t *testing.T) {
	t.Helper()
	cfg := configs.GetConfig() // SetConfigForTest registers its own restore
	cfg.FilePaths.DataFiles = configs.ConfigString(dogmudDataFilesRoot)
	configs.SetConfigForTest(t, cfg)
	restore, err := devtools.LoadNounWorldData(dogmudDataFilesRoot)
	if err != nil {
		t.Fatalf("loading the noun world data: %v", err)
	}
	t.Cleanup(restore)
}
