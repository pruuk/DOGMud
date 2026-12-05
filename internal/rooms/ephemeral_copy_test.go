package rooms

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"gopkg.in/yaml.v2"
)

// O23 (owner, 2026-12-04): a route 1 player who dies in their tutorial copy
// wakes in that copy's Proving. CopyOfIn finds the copy of a template room
// in the copy that holds another room, never another player's copy.
func TestCopyOfIn_FindsTheTemplateInTheSameCopy(t *testing.T) {
	const (
		zoneName   = "Test Copy Zone"
		zoneFolder = "test_copy_zone"
		t1, t2     = 9101, 9102
	)
	tempDir := t.TempDir()
	roomsDir := filepath.Join(tempDir, "rooms", zoneFolder)
	if err := os.MkdirAll(roomsDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for _, id := range []int{t1, t2} {
		data, err := yaml.Marshal(&Room{RoomId: id, Zone: zoneName, Title: "Copy Room",
			Description: "A room used only in tests.", Exits: map[string]exit.RoomExit{}, SpawnInfo: []SpawnInfo{}})
		if err != nil {
			t.Fatalf("yaml.Marshal: %v", err)
		}
		name := filepath.Join(roomsDir, strconv.Itoa(id)+".yaml")
		if err := os.WriteFile(name, data, 0644); err != nil {
			t.Fatalf("write room file: %v", err)
		}
		roomManager.roomIdToFileCache[id] = filepath.Join(zoneFolder, strconv.Itoa(id)+".yaml")
	}
	t.Cleanup(func() {
		delete(roomManager.roomIdToFileCache, t1)
		delete(roomManager.roomIdToFileCache, t2)
	})

	prevDataFiles := configs.GetFilePathsConfig().DataFiles.String()
	if err := configs.AddOverlayOverrides(map[string]any{"FilePaths.DataFiles": tempDir}); err != nil {
		t.Fatalf("AddOverlayOverrides: %v", err)
	}
	t.Cleanup(func() { _ = configs.AddOverlayOverrides(map[string]any{"FilePaths.DataFiles": prevDataFiles}) })

	t.Cleanup(SeedRoomsForTest(map[int]*Room{}, map[string]*ZoneConfig{
		zoneName: {Name: zoneName, RoomIds: map[int]struct{}{t1: {}, t2: {}}},
	}))
	t.Cleanup(func() {
		for i := range ephemeralRoomChunks {
			ephemeralRoomChunks[i] = nil
		}
		originalRoomIdLookups = map[int]int{}
		instanceRegistry = NewInstanceRegistry()
	})

	copyA, err := CreateEphemeralRoomIds(t1, t2)
	if err != nil || len(copyA) != 2 {
		t.Fatalf("copy A: %v %v", copyA, err)
	}
	copyB, err := CreateEphemeralRoomIds(t1, t2)
	if err != nil || len(copyB) != 2 {
		t.Fatalf("copy B: %v %v", copyB, err)
	}
	if copyA[t2] == copyB[t2] {
		t.Fatalf("fixture: the two copies share a room id %d", copyA[t2])
	}

	if got, ok := CopyOfIn(t2, copyA[t1]); !ok || got != copyA[t2] {
		t.Errorf("CopyOfIn(t2, copy A's t1) = %d, %v; want copy A's t2 %d (copy B's is %d)", got, ok, copyA[t2], copyB[t2])
	}
	if got, ok := CopyOfIn(t2, copyB[t1]); !ok || got != copyB[t2] {
		t.Errorf("CopyOfIn(t2, copy B's t1) = %d, %v; want copy B's t2 %d", got, ok, copyB[t2])
	}
	if got, ok := CopyOfIn(t2, t1); ok {
		t.Errorf("CopyOfIn(t2, a template room) = %d, true; want false", got)
	}
}
