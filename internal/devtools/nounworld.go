package devtools

import (
	"fmt"
	"slices"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/keywords"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
)

// LoadNounWorldData loads what the 3n world checks and tools call into from
// the world at dataFiles: the keyword table (findExitByName calls
// keywords.TryDirectionAlias, which panics on an unloaded table), the item
// specs, and the mob specs alone (mobs.LoadDataFiles would also build
// relationships, facts and conversations). The caller points the config at
// dataFiles first (the item and keyword loaders read it): the guard with
// configs.SetConfigForTest, a tool as cmd/dialoguecheck does. A dataFiles
// the config does not name is refused, loading nothing. restore puts back
// what each load replaced, in reverse; on an error part way, what was
// already replaced is put back before it returns.
func LoadNounWorldData(dataFiles string) (restore func(), err error) {
	if got := configs.GetFilePathsConfig().DataFiles.String(); got != dataFiles {
		return func() {}, fmt.Errorf("LoadNounWorldData(%q): the config names %q; set FilePaths.DataFiles first", dataFiles, got)
	}
	mudlog.SetupLogger(nil, `LOW`, ``, false) // the loaders log

	var restores []func()
	restore = func() {
		for _, undo := range slices.Backward(restores) {
			undo()
		}
	}
	fail := func(e error) (func(), error) {
		restore()
		return func() {}, e
	}

	restores = append(restores, keywords.SeedKeywordsForTest())
	if e := loadAliases(); e != nil {
		return fail(e)
	}

	restores = append(restores, items.SeedItemsForTest(nil))
	if e := items.LoadDataFilesE(); e != nil {
		return fail(fmt.Errorf("item specs: %w", e))
	}

	templates, e := fileloader.LoadAllFlatFiles[int, *mobs.Mob](dataFiles + `/mobs`)
	if e != nil {
		return fail(fmt.Errorf("mob specs: %w", e))
	}
	restores = append(restores, mobs.SeedMobsForTest(templates, map[int]*mobs.Mob{}))

	return restore, nil
}

// loadAliases is keywords.LoadAliases with its panic on a load error
// returned as an error.
func loadAliases() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("keywords: %v", r)
		}
	}()
	keywords.LoadAliases()
	return nil
}
