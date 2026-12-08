package devtools

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// PointWorldAt points FilePaths.DataFiles at dataFiles in memory only (no
// config-overrides.yaml write, unlike configs.SetVal), after loading the
// shipped config when the working directory holds one, and checks it took.
// The 3n tools and cmd/dialoguecheck call it before loading the world.
func PointWorldAt(dataFiles string) error {
	if _, err := os.Stat(filepath.Join("_datafiles", "config.yaml")); err == nil {
		if err := configs.ReloadConfig(); err != nil {
			return err
		}
	}
	return PointDataFilesAt(dataFiles)
}

// PointDataFilesAt is PointWorldAt without the config reload: it points
// FilePaths.DataFiles at dataFiles in memory only and checks it took. A tool
// that moves between data roots after PointWorldAt (cmd/dialoguecheck reads
// the dialogue folder, then the world) calls it for each move.
func PointDataFilesAt(dataFiles string) error {
	if err := configs.AddOverlayOverrides(map[string]any{"FilePaths.DataFiles": dataFiles}); err != nil {
		return err
	}
	if got := configs.GetFilePathsConfig().DataFiles.String(); got != dataFiles {
		return fmt.Errorf("could not point FilePaths.DataFiles at %s (it reads %s; does config-overrides.yaml set it?)", dataFiles, got)
	}
	return nil
}

// SentenceAround is the sentence of text holding [start, end), on one line
// (the 3n tools show each hit in its sentence). A sentence ends at ".", "!"
// or "?"; a text with none is one sentence.
func SentenceAround(text string, start, end int) string {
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

// NounWorldZones is the zone folders under <dataFiles>/rooms, sorted.
func NounWorldZones(dataFiles string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(dataFiles, `rooms`))
	if err != nil {
		return nil, err
	}
	var zones []string
	for _, e := range entries {
		if e.IsDir() {
			zones = append(zones, e.Name())
		}
	}
	slices.Sort(zones)
	return zones, nil
}

// LoadNounZoneRooms reads one zone folder's rooms with boot's own loader
// (fileloader.LoadAllFlatFiles and rooms.RoomFilePattern, boot's pattern),
// and counts the files on disk that match that pattern independently, so a
// caller can fail when the loader skipped one (the 3n world checks and tools
// both do). The caller has loaded the game data first (LoadNounWorldData).
func LoadNounZoneRooms(dataFiles, zone string) (loaded map[int]*rooms.Room, onDisk int, err error) {
	dir := filepath.Join(dataFiles, `rooms`, zone)
	loaded, err = fileloader.LoadAllFlatFiles[int, *rooms.Room](dir, rooms.RoomFilePattern)
	if err != nil {
		return nil, 0, fmt.Errorf("loading %s: %w", dir, err)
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
		return nil, 0, fmt.Errorf("counting %s: %w", dir, err)
	}
	return loaded, onDisk, nil
}
