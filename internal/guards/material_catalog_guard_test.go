package guards

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/crafting"
	"github.com/GoMudEngine/GoMud/internal/forager"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/shops"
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

// bossT6DropAllowlist is the explicitly audited set of boss mob IDs permitted
// to carry or drop MaterialTier == 6 (Unique) capstones. Any new boss dropping
// a T6 capstone must be reviewed and added here; ordinary NPCs with per-mob
// behavior files are never silently exempted.
var bossT6DropAllowlist = map[mobs.MobId]string{
	229:  "Windscour Wyrm",
	9552: "The Sentinel",
	9561: "Warden Prime",
	9562: "The Core Guardian",
	9570: "The Old White",
	9583: "The Foldweaver",
}

// Guard 5: No MaterialTier == 6 (Unique) item appears in any shop stock/catalog,
// any forager pool, any non-boss mob's drops/loot_pool/carried items/restock
// materials, or with total quantity > 1 for any T6 ItemTag across a recipe.
func TestMaterialCatalog_UniqueTierExclusivity(t *testing.T) {
	allSpecs, _ := loadWorldItemSpecsForGuard(t)
	worldRoot := filepath.Join(repoRoot(t), "_datafiles", "world", "dogmud")

	uniqueSpecs := make(map[int]*items.ItemSpec)
	uniqueTags := make(map[string][]*items.ItemSpec)
	for _, id := range sortedSpecIDs(allSpecs) {
		spec := allSpecs[id]
		if spec.MaterialTier == items.MaterialTierUnique {
			uniqueSpecs[id] = spec
			if spec.ComponentTag != "" {
				uniqueTags[spec.ComponentTag] = append(uniqueTags[spec.ComponentTag], spec)
			}
		}
	}
	if len(uniqueSpecs) == 0 {
		t.Fatal("found 0 MaterialTier == 6 (Unique) items; expected boss-only capstones at T6")
	}

	// 5a. Runtime shop files under _datafiles/world/dogmud/shops/ (gitignored living
	// state: 0 files on fresh CI checkouts, populated locally; validate any present).
	shopsRoot := filepath.Join(worldRoot, "shops")
	shopsScanned := 0
	shopEntriesScanned := 0
	if err := util.WalkDirTolerant(shopsRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return walkErr
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var sf shops.ShopInventory
		if err := yaml.Unmarshal(raw, &sf); err != nil {
			return fmt.Errorf("unmarshal shop %s: %w", path, err)
		}
		shopsScanned++
		for _, entry := range sf.Stock {
			shopEntriesScanned++
			if sp, isU := uniqueSpecs[entry.ItemId]; isU {
				t.Errorf("T6 Unique item %d (%q) appears in shop stock file %s", entry.ItemId, sp.Name, path)
			}
		}
		sf.WalkItems(func(it *items.Item) {
			shopEntriesScanned++
			if sp, isU := uniqueSpecs[it.ItemId]; isU {
				t.Errorf("T6 Unique item %d (%q) appears in shop affixed stock file %s", it.ItemId, sp.Name, path)
			}
		})
		return nil
	}); err != nil {
		t.Fatalf("walking shops: %v", err)
	}
	if shopsScanned > 0 && shopEntriesScanned == 0 {
		t.Fatalf("scanned 0 shop stock entries across %d shop files under %s", shopsScanned, shopsRoot)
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

	// 5c. Mob vendor shops, crafter restock materials, & non-boss drops/loot_pool/carried/equipped items
	mobsRoot := filepath.Join(worldRoot, "mobs")
	mobsScanned := 0
	vendorShopEntriesScanned := 0
	seenBossAllowlist := make(map[mobs.MobId]bool)
	if err := util.WalkDirTolerant(mobsRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return walkErr
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var m mobs.Mob
		if err := yaml.Unmarshal(raw, &m); err != nil {
			return fmt.Errorf("unmarshal mob %s: %w", path, err)
		}
		mobsScanned++
		for _, si := range m.Character.Shop {
			vendorShopEntriesScanned++
			if sp, isU := uniqueSpecs[si.ItemId]; isU {
				t.Errorf("T6 Unique item %d (%q) appears in mob %d (%q) vendor shop", si.ItemId, sp.Name, m.MobId, m.Character.Name)
			}
		}
		for _, restockId := range m.CrafterRestockMaterials {
			if sp, isU := uniqueSpecs[restockId]; isU {
				t.Errorf("T6 Unique item %d (%q) appears in mob %d (%q) crafterrestockmaterials (%s)",
					restockId, sp.Name, m.MobId, m.Character.Name, filepath.Base(path))
			}
		}
		if _, isBoss := bossT6DropAllowlist[m.MobId]; isBoss {
			seenBossAllowlist[m.MobId] = true
			return nil
		}
		m.WalkItems(func(it *items.Item) {
			if sp, isU := uniqueSpecs[it.ItemId]; isU {
				t.Errorf("T6 Unique item %d (%q) appears in non-boss mob %d (%q) inventory/equipment (%s)",
					it.ItemId, sp.Name, m.MobId, m.Character.Name, filepath.Base(path))
			}
		})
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
	if mobsScanned == 0 {
		t.Fatalf("scanned 0 mob YAML files under %s", mobsRoot)
	}
	if vendorShopEntriesScanned == 0 {
		t.Fatalf("scanned 0 authored vendor shop entries across %d mobs under %s", mobsScanned, mobsRoot)
	}
	for bossID, bossName := range bossT6DropAllowlist {
		if !seenBossAllowlist[bossID] {
			t.Errorf("bossT6DropAllowlist contains mob %d (%q) which was not found under %s", bossID, bossName, mobsRoot)
		}
	}

	// 5d. Recipes: no T6 ItemTag with total quantity > 1 across all rows of a recipe
	recipesRoot := filepath.Join(worldRoot, "recipes")
	recipesScanned := 0
	if err := util.WalkDirTolerant(recipesRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".yaml") {
			return walkErr
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var rec crafting.RecipeSpec
		if err := yaml.Unmarshal(raw, &rec); err != nil {
			return fmt.Errorf("unmarshal recipe %s: %w", path, err)
		}
		recipesScanned++
		qtyByT6Tag := make(map[string]int)
		for _, ing := range rec.Ingredients {
			if ing.ItemTag == "" {
				continue
			}
			if len(uniqueTags[ing.ItemTag]) > 0 {
				qtyByT6Tag[ing.ItemTag] += ing.Quantity
			}
		}
		for tag, totalQty := range qtyByT6Tag {
			if totalQty > 1 {
				specs := uniqueTags[tag]
				ids := make([]int, 0, len(specs))
				for _, sp := range specs {
					ids = append(ids, sp.ItemId)
				}
				t.Errorf("recipe %q (%s) requires total quantity %d of T6 Unique tag %q (items %v); max is 1",
					rec.Id(), filepath.Base(path), totalQty, tag, ids)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walking recipes: %v", err)
	}
	if recipesScanned == 0 {
		t.Fatalf("scanned 0 recipe YAML files under %s", recipesRoot)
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
		var rec crafting.RecipeSpec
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
					rec.Id(), filepath.Base(path), ing.ItemTag)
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

// Guard 7 (CE-M1): World-level zone gathering invariants:
//  1. No drop_only: true item appears in legacy ForageYields, NightForageYields,
//     ZoneForageYields, or StormForageYields.
//  2. Every _datafiles/world/dogmud/rooms/*/zone-config.yaml parses cleanly,
//     passes ZoneConfig.Validate(), and passes rooms.ValidateZoneConfigsGathering.
//  3. Every non-DropOnly item with MaterialTier >= 1 and at least one
//     items.IsGatherableCategory has a non-empty ComponentTag so zone leans
//     and t6_allowlist can always address it.
func TestZoneGatheringWorldGuard(t *testing.T) {
	allSpecs, _ := loadWorldItemSpecsForGuard(t)
	worldRoot := filepath.Join(repoRoot(t), "_datafiles", "world", "dogmud")

	// 7a. No drop_only: true item in legacy forager pools.
	checkDropOnlyPool := func(poolName string, pools map[string][]int) {
		for key, ids := range pools {
			for _, id := range ids {
				if sp := allSpecs[id]; sp != nil && sp.DropOnly {
					t.Errorf("drop_only item %d (%q) appears in forager.%s[%q]", id, sp.Name, poolName, key)
				}
			}
		}
	}
	checkDropOnlyPool("ForageYields", forager.ForageYields)
	checkDropOnlyPool("NightForageYields", forager.NightForageYields)
	checkDropOnlyPool("ZoneForageYields", forager.ZoneForageYields)
	checkDropOnlyPool("StormForageYields", forager.StormForageYields)

	// 7b. Every zone-config.yaml parses, passes ZoneConfig.Validate(), and
	// passes rooms.ValidateZoneConfigsGathering against the full item catalog.
	zoneConfigPaths, err := filepath.Glob(filepath.Join(worldRoot, "rooms", "*", "zone-config.yaml"))
	if err != nil {
		t.Fatalf("globbing zone-config.yaml: %v", err)
	}
	slices.Sort(zoneConfigPaths)

	zones := make([]*rooms.ZoneConfig, 0, len(zoneConfigPaths))
	for _, path := range zoneConfigPaths {
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Fatalf("reading %s: %v", path, readErr)
		}
		var zc rooms.ZoneConfig
		if unmarshalErr := yaml.Unmarshal(raw, &zc); unmarshalErr != nil {
			t.Fatalf("unmarshaling %s: %v", path, unmarshalErr)
		}
		if valErr := zc.Validate(); valErr != nil {
			t.Errorf("zone-config %s failed Validate(): %v", path, valErr)
		}
		zones = append(zones, &zc)
	}
	if len(zones) < 40 {
		t.Fatalf("scanned only %d zone-config.yaml files, want >= 40", len(zones))
	}

	allSpecsSlice := make([]items.ItemSpec, 0, len(allSpecs))
	for _, id := range sortedSpecIDs(allSpecs) {
		allSpecsSlice = append(allSpecsSlice, *allSpecs[id])
	}
	if err := rooms.ValidateZoneConfigsGathering(zones, allSpecsSlice); err != nil {
		t.Errorf("ValidateZoneConfigsGathering failed: %v", err)
	}

	// 7c. Every non-DropOnly item with MaterialTier >= 1 and at least one
	// gatherable category has a non-empty ComponentTag.
	for _, id := range sortedSpecIDs(allSpecs) {
		sp := allSpecs[id]
		if sp.DropOnly || sp.MaterialTier < 1 {
			continue
		}
		gatherable := slices.ContainsFunc(sp.MaterialCategories, items.IsGatherableCategory)
		if gatherable && strings.TrimSpace(sp.ComponentTag) == "" {
			t.Errorf("gatherable material %d (%q, tier=%d, categories=%v) has empty component_tag",
				sp.ItemId, sp.Name, sp.MaterialTier, sp.MaterialCategories)
		}
	}
}
