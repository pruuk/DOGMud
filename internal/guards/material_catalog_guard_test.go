package guards

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/forager"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/util"
	"gopkg.in/yaml.v2"
)

type materialTierBand struct {
	min int
	max int
}

var materialTierValueBands = map[int]materialTierBand{
	1:                        {min: 4, max: 7},
	2:                        {min: 7, max: 13},
	3:                        {min: 20, max: 30},
	4:                        {min: 75, max: 125},
	5:                        {min: 400, max: 600},
	items.MaterialTierUnique: {min: 4000, max: 6000},
}

// utilitarianCategories are canonical material categories whose items are
// purely structural/utilitarian and therefore exempt from requiring stat_biases.
var utilitarianCategories = map[string]bool{
	"vessel":        true,
	"fuel":          true,
	"binding_agent": true,
}

// utilitarianComponentTags are plain pantry/utility items (salt, water) that
// are exempt from requiring stat_biases even if categorized as spice/reagent.
var utilitarianComponentTags = map[string]bool{
	"salt-pouch":   true,
	"cooking-salt": true,
	"water-flask":  true,
}

func loadWorldItemSpecsForGuard(t *testing.T) (allSpecs map[int]*items.ItemSpec, matSpecs map[int]*items.ItemSpec) {
	t.Helper()
	itemsRoot := filepath.Join(repoRoot(t), "_datafiles", "world", "dogmud", "items")
	materialsDir := filepath.Clean(filepath.Join(itemsRoot, "materials-40000"))

	allSpecs = make(map[int]*items.ItemSpec)
	matSpecs = make(map[int]*items.ItemSpec)

	err := util.WalkDirTolerant(itemsRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return nil
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		var spec items.ItemSpec
		if unmarshalErr := yaml.Unmarshal(raw, &spec); unmarshalErr != nil {
			return fmt.Errorf("unmarshal %s: %w", path, unmarshalErr)
		}
		if spec.ItemId == 0 {
			return nil
		}
		specCopy := spec
		allSpecs[specCopy.ItemId] = &specCopy
		if filepath.Clean(filepath.Dir(path)) == materialsDir && specCopy.IsComponent {
			matSpecs[specCopy.ItemId] = &specCopy
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", itemsRoot, err)
	}
	if len(allSpecs) == 0 {
		t.Fatalf("loaded 0 item specs from %s", itemsRoot)
	}
	if len(matSpecs) == 0 {
		t.Fatalf("loaded 0 is_component crafting materials from %s", materialsDir)
	}
	return allSpecs, matSpecs
}

func sortedSpecIDs(specs map[int]*items.ItemSpec) []int {
	ids := make([]int, 0, len(specs))
	for id := range specs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// Guard 1: Every loaded item spec passes items.ValidateMaterialCatalog
// (RefinesTo single-hop/same-tier, canonical MaterialCategories, 17-key StatBiases).
func TestMaterialCatalog_MetadataValid(t *testing.T) {
	allSpecs, _ := loadWorldItemSpecsForGuard(t)
	if err := items.ValidateMaterialCatalog(allSpecs); err != nil {
		t.Fatalf("ValidateMaterialCatalog failed: %v", err)
	}
}

// Guard 2: Every is_component: true crafting material in materials-40000/ has
// MaterialTier in 1..6 and Value inside its canonical tier band.
func TestMaterialCatalog_TierAndValueBands(t *testing.T) {
	_, matSpecs := loadWorldItemSpecsForGuard(t)
	for _, id := range sortedSpecIDs(matSpecs) {
		spec := matSpecs[id]
		band, ok := materialTierValueBands[spec.MaterialTier]
		if !ok {
			t.Errorf("material %d (%q): invalid material_tier %d (must be 1..6)", id, spec.Name, spec.MaterialTier)
			continue
		}
		if spec.Value < band.min || spec.Value > band.max {
			t.Errorf("material %d (%q): T%d value %dg outside tier band [%d, %d]",
				id, spec.Name, spec.MaterialTier, spec.Value, band.min, band.max)
		}
	}
}

func isUtilitarianMaterial(spec *items.ItemSpec) bool {
	if utilitarianComponentTags[spec.ComponentTag] {
		return true
	}
	if len(spec.MaterialCategories) == 0 {
		return false
	}
	for _, cat := range spec.MaterialCategories {
		if !utilitarianCategories[cat] {
			return false
		}
	}
	return true
}

// Guard 3: Every is_component: true crafting material in materials-40000/ has
// at least one canonical MaterialCategory, and every non-utilitarian material
// has at least one StatBias entry.
func TestMaterialCatalog_Completeness(t *testing.T) {
	_, matSpecs := loadWorldItemSpecsForGuard(t)
	for _, id := range sortedSpecIDs(matSpecs) {
		spec := matSpecs[id]
		if len(spec.MaterialCategories) == 0 {
			t.Errorf("material %d (%q): missing material_categories (need >= 1)", id, spec.Name)
		}
		if !isUtilitarianMaterial(spec) && len(spec.StatBiases) == 0 {
			t.Errorf("material %d (%q, categories=%v): missing stat_biases (need >= 1 for non-utilitarian material)",
				id, spec.Name, spec.MaterialCategories)
		}
	}
}

// Guard 4: Every crafting material's EffectiveValue() rounds to strictly
// distinct gold values across Poor < Standard < Fine under shipped balance config.
func TestMaterialCatalog_DistinctQualityRounding(t *testing.T) {
	mudlog.SetupLogger(nil, "LOW", "", false)
	configs.SetConfigForTest(t, configs.GetConfig())
	if err := configs.ReloadConfigForTest(t); err != nil {
		t.Fatalf("ReloadConfigForTest: %v", err)
	}

	allSpecs, matSpecs := loadWorldItemSpecsForGuard(t)
	t.Cleanup(items.SeedItemsForTest(allSpecs))

	for _, id := range sortedSpecIDs(matSpecs) {
		spec := matSpecs[id]
		poor := items.Item{ItemId: id, MaterialQuality: items.QualityPoor}
		std := items.Item{ItemId: id, MaterialQuality: items.QualityStandard}
		fine := items.Item{ItemId: id, MaterialQuality: items.QualityFine}

		vPoor, vStd, vFine := poor.EffectiveValue(), std.EffectiveValue(), fine.EffectiveValue()
		if !(vPoor < vStd && vStd < vFine) {
			t.Errorf("material %d (%q, value=%dg): non-monotonic quality values Poor=%d Standard=%d Fine=%d",
				id, spec.Name, spec.Value, vPoor, vStd, vFine)
		}
	}
}

type guardShopFile struct {
	Stock []struct {
		ItemId int `yaml:"itemid"`
	} `yaml:"stock"`
}

type guardMobExclusivity struct {
	MobId             int    `yaml:"mobid"`
	BehaviorArchetype string `yaml:"behavior_archetype"`
	SubmissionPolicy  string `yaml:"submission_policy"`
	SurrenderPolicy   string `yaml:"surrender_policy"`
	LootPool          []int  `yaml:"loot_pool"`
	Character         struct {
		Name string `yaml:"name"`
		Shop []struct {
			ItemId int `yaml:"itemid"`
		} `yaml:"shop"`
		Items []struct {
			ItemId int `yaml:"itemid"`
		} `yaml:"items"`
		Equipment map[string]struct {
			ItemId int `yaml:"itemid"`
		} `yaml:"equipment"`
	} `yaml:"character"`
}

type guardRecipeFile struct {
	Id          string `yaml:"id"`
	Ingredients []struct {
		ItemTag          string `yaml:"item_tag"`
		MaterialCategory string `yaml:"material_category"`
		Quantity         int    `yaml:"quantity"`
	} `yaml:"ingredients"`
}

// Guard 5: No MaterialTier == 6 (Unique) item appears in any shop stock/catalog,
// any forager pool, any non-boss mob's drops/loot_pool/carried items, or with
// quantity > 1 in any recipe.
func TestMaterialCatalog_UniqueTierExclusivity(t *testing.T) {
	allSpecs, _ := loadWorldItemSpecsForGuard(t)
	worldRoot := filepath.Join(repoRoot(t), "_datafiles", "world", "dogmud")

	uniqueSpecs := make(map[int]*items.ItemSpec)
	uniqueTags := make(map[string]*items.ItemSpec)
	for id, spec := range allSpecs {
		if spec.MaterialTier == items.MaterialTierUnique {
			uniqueSpecs[id] = spec
			if spec.ComponentTag != "" {
				uniqueTags[spec.ComponentTag] = spec
			}
		}
	}
	if len(uniqueSpecs) == 0 {
		t.Fatal("found 0 MaterialTier == 6 (Unique) items; expected boss-only capstones at T6")
	}

	// 5a. Shop files under _datafiles/world/dogmud/shops/
	shopsRoot := filepath.Join(worldRoot, "shops")
	if err := util.WalkDirTolerant(shopsRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return walkErr
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var sf guardShopFile
		if err := yaml.Unmarshal(raw, &sf); err != nil {
			return nil
		}
		for _, entry := range sf.Stock {
			if sp, isU := uniqueSpecs[entry.ItemId]; isU {
				t.Errorf("T6 Unique item %d (%q) appears in shop stock file %s", entry.ItemId, sp.Name, path)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walking shops: %v", err)
	}

	// 5b. Forager pools (ForageYields, NightForageYields, ZoneForageYields, StormForageYields)
	checkPoolMap := func(poolName string, pools map[string][]int) {
		for key, ids := range pools {
			for _, id := range ids {
				if sp, isU := uniqueSpecs[id]; isU {
					t.Errorf("T6 Unique item %d (%q) appears in forager.%s[%q]", id, sp.Name, poolName, key)
				}
			}
		}
	}
	checkPoolMap("ForageYields", forager.ForageYields)
	checkPoolMap("NightForageYields", forager.NightForageYields)
	checkPoolMap("ZoneForageYields", forager.ZoneForageYields)
	checkPoolMap("StormForageYields", forager.StormForageYields)

	// Collect mob IDs that own a dedicated per-mob behavior tree (used for tuned boss fights).
	dedicatedBehaviorMobIDs := make(map[int]bool)
	behaviorsRoot := filepath.Join(worldRoot, "behaviors")
	if err := util.WalkDirTolerant(behaviorsRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return walkErr
		}
		base := d.Name()
		if idx := strings.IndexByte(base, '-'); idx > 0 {
			if mid, err := strconv.Atoi(base[:idx]); err == nil && mid > 0 {
				dedicatedBehaviorMobIDs[mid] = true
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walking behaviors: %v", err)
	}

	isBossMob := func(m guardMobExclusivity) bool {
		if m.SurrenderPolicy == "never" && m.SubmissionPolicy == "lethal" {
			return true
		}
		if m.BehaviorArchetype == "" && dedicatedBehaviorMobIDs[m.MobId] {
			return true
		}
		return false
	}

	// 5c. Mob vendor shops & non-boss drops/loot_pool/carried/equipped items
	mobsRoot := filepath.Join(worldRoot, "mobs")
	if err := util.WalkDirTolerant(mobsRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return walkErr
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var m guardMobExclusivity
		if err := yaml.Unmarshal(raw, &m); err != nil {
			return nil
		}
		for _, si := range m.Character.Shop {
			if sp, isU := uniqueSpecs[si.ItemId]; isU {
				t.Errorf("T6 Unique item %d (%q) appears in mob %d (%q) vendor shop", si.ItemId, sp.Name, m.MobId, m.Character.Name)
			}
		}
		if isBossMob(m) {
			return nil
		}
		for _, it := range m.Character.Items {
			if sp, isU := uniqueSpecs[it.ItemId]; isU {
				t.Errorf("T6 Unique item %d (%q) appears in non-boss mob %d (%q) character.items (%s)",
					it.ItemId, sp.Name, m.MobId, m.Character.Name, filepath.Base(path))
			}
		}
		for slot, eq := range m.Character.Equipment {
			if sp, isU := uniqueSpecs[eq.ItemId]; isU {
				t.Errorf("T6 Unique item %d (%q) appears in non-boss mob %d (%q) equipment.%s (%s)",
					eq.ItemId, sp.Name, m.MobId, m.Character.Name, slot, filepath.Base(path))
			}
		}
		for _, lid := range m.LootPool {
			if sp, isU := uniqueSpecs[lid]; isU {
				t.Errorf("T6 Unique item %d (%q) appears in non-boss mob %d (%q) loot_pool (%s)",
					lid, sp.Name, m.MobId, m.Character.Name, filepath.Base(path))
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walking mobs: %v", err)
	}

	// 5d. Recipes: no T6 item with quantity > 1
	recipesRoot := filepath.Join(worldRoot, "recipes")
	if err := util.WalkDirTolerant(recipesRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return walkErr
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var rec guardRecipeFile
		if err := yaml.Unmarshal(raw, &rec); err != nil {
			return fmt.Errorf("unmarshal recipe %s: %w", path, err)
		}
		for _, ing := range rec.Ingredients {
			if ing.ItemTag == "" {
				continue
			}
			if sp, isU := uniqueTags[ing.ItemTag]; isU && ing.Quantity > 1 {
				t.Errorf("recipe %q (%s) requires quantity %d of T6 Unique tag %q (item %d %q); max is 1",
					rec.Id, filepath.Base(path), ing.Quantity, ing.ItemTag, sp.ItemId, sp.Name)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walking recipes: %v", err)
	}
}

// Guard 6: All 4 new T1 raw materials (iron ore, raw hide, raw flax, rough
// timber) exist, refine into T1 materials, and are reachable in forager or
// corpse_salvage pools; and every existing ComponentTag recipe remains 100%
// satisfiable by the world item catalog.
func TestMaterialCatalog_T1RawReachabilityAndLegacyRecipes(t *testing.T) {
	allSpecs, matSpecs := loadWorldItemSpecsForGuard(t)
	worldRoot := filepath.Join(repoRoot(t), "_datafiles", "world", "dogmud")

	// Build reachable sets from forager pools and corpse_salvage groups.
	forageReachableIDs := make(map[int]bool)
	addPool := func(pools map[string][]int) {
		for _, ids := range pools {
			for _, id := range ids {
				forageReachableIDs[id] = true
			}
		}
	}
	addPool(forager.ForageYields)
	addPool(forager.NightForageYields)
	addPool(forager.ZoneForageYields)
	addPool(forager.StormForageYields)

	corpseReachableTags := make(map[string]bool)
	for _, group := range []string{"rodent", "animal", "humanoid"} {
		for _, ret := range crafting.LookupCorpseSalvage([]string{group}) {
			corpseReachableTags[ret.ItemTag] = true
		}
	}

	requiredT1Raw := []struct {
		tag           string
		wantRefinesTo int
	}{
		{tag: "iron-ore", wantRefinesTo: 40001},
		{tag: "raw-hide", wantRefinesTo: 40002},
		{tag: "raw-flax", wantRefinesTo: 40007},
		{tag: "rough-timber", wantRefinesTo: 40003},
	}

	byTag := make(map[string][]*items.ItemSpec)
	for _, sp := range allSpecs {
		if sp.ComponentTag != "" {
			byTag[sp.ComponentTag] = append(byTag[sp.ComponentTag], sp)
		}
	}

	for _, req := range requiredT1Raw {
		matches := byTag[req.tag]
		if len(matches) == 0 {
			t.Errorf("required T1 raw material tag %q not found in world items", req.tag)
			continue
		}
		var rawSpec *items.ItemSpec
		for _, sp := range matches {
			if matSpecs[sp.ItemId] != nil {
				rawSpec = sp
				break
			}
		}
		if rawSpec == nil {
			t.Errorf("required T1 raw material tag %q is not an is_component item in materials-40000/", req.tag)
			continue
		}
		if rawSpec.MaterialTier != 1 {
			t.Errorf("T1 raw material %d (%q) has material_tier %d, want 1", rawSpec.ItemId, rawSpec.Name, rawSpec.MaterialTier)
		}
		if rawSpec.RefinesTo != req.wantRefinesTo {
			t.Errorf("T1 raw material %d (%q) has refines_to %d, want %d", rawSpec.ItemId, rawSpec.Name, rawSpec.RefinesTo, req.wantRefinesTo)
		}
		if !forageReachableIDs[rawSpec.ItemId] && !corpseReachableTags[rawSpec.ComponentTag] {
			t.Errorf("T1 raw material %d (%q, tag=%q) is not reachable in forager or corpse_salvage pools",
				rawSpec.ItemId, rawSpec.Name, rawSpec.ComponentTag)
		}
	}

	// Every ComponentTag referenced in any shipped recipe must have at least one
	// matching item in the catalog.
	recipesRoot := filepath.Join(worldRoot, "recipes")
	checkedRecipes := 0
	if err := util.WalkDirTolerant(recipesRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return walkErr
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var rec guardRecipeFile
		if err := yaml.Unmarshal(raw, &rec); err != nil {
			return fmt.Errorf("unmarshal recipe %s: %w", path, err)
		}
		checkedRecipes++
		for _, ing := range rec.Ingredients {
			if ing.ItemTag == "" {
				continue
			}
			if len(byTag[ing.ItemTag]) == 0 {
				t.Errorf("recipe %q (%s) references item_tag %q which has 0 matching items in catalog",
					rec.Id, filepath.Base(path), ing.ItemTag)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walking recipes: %v", err)
	}
	if checkedRecipes == 0 {
		t.Fatal("checked 0 recipes; guard is not seeing world recipe files")
	}
}
