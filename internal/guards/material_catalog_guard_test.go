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

// t1StarterMaterialIDs are the four baseline T1 raw materials (iron ore, raw
// hide, raw flax, rough timber) that must remain reachable in max_tier <= 2 zones.
var t1StarterMaterialIDs = []int{40079, 40080, 40081, 40082}

// regionalGatherableT6IDs are the three non-drop_only regional T6 materials
// reachable via explicit t6_allowlist in max_tier == 6 zones.
var regionalGatherableT6IDs = []int{40166, 40206, 40207}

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

// Guard 7 (CE-M1 / CE-M3): World-level zone gathering invariants:
//  1. 100% zone coverage: every _datafiles/world/dogmud/rooms/*/zone-config.yaml
//     declares a non-nil Gathering block, passes ZoneConfig.Validate(), and passes
//     rooms.ValidateZoneConfigsGathering against the full item catalog.
//  2. T1 starter reachability: 40079 (Iron Ore), 40080 (Raw Hide), 40081
//     (Raw Flax), and 40082 (Rough Timber) are reachable in max_tier <= 2 zones.
//  3. 100% gatherable T1-T6 reachability: every non-DropOnly item with
//     MaterialTier >= 1 and at least one items.IsGatherableCategory (plus the 3
//     non-DropOnly T6 items 40166, 40206, 40207) is reachable in at least one
//     enabled zone via forager.ReachableItemsForZone.
//  4. Exclusivity: no drop_only item appears in legacy forager pools or any
//     zone's ReachableItemsForZone, and no T6 item appears outside a max_tier == 6
//     zone's t6_allowlist across all 4 weather/night states.
//  5. Old-tech T5 isolation: none of the 7 old-tech T5 tags is reachable in any
//     zone other than Crash Site Interior (all 7) and Eastern Highlands
//     (titanium-ore, raw-reactor-glass, raw-coldlight-crystal only).
//  6. Enabled-zone biome sanity: every enabled zone has >= 1 room whose effective
//     biome passes forager.ForageBiomeDifficulty(biome, zc.Gathering.AllowInterior).
//  7. Legacy quest-forage parity: 40069 (Basalt-Iron Ore) is reachable in Pothole
//     Coulee and 40059 (Lake-iron Nodule) is reachable in Stillwater.
//  8. Every non-DropOnly item with MaterialTier >= 1 and at least one
//     items.IsGatherableCategory has a non-empty ComponentTag.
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

	// 7b. Every zone directory under rooms/ has a zone-config.yaml that parses,
	// declares non-nil Gathering, passes ZoneConfig.Validate(), and passes
	// rooms.ValidateZoneConfigsGathering.
	roomsRoot := filepath.Join(worldRoot, "rooms")
	roomEntries, err := os.ReadDir(roomsRoot)
	if err != nil {
		t.Fatalf("reading rooms directory %s: %v", roomsRoot, err)
	}
	var zoneConfigPaths []string
	for _, entry := range roomEntries {
		if !entry.IsDir() {
			continue
		}
		cfgPath := filepath.Join(roomsRoot, entry.Name(), "zone-config.yaml")
		if _, statErr := os.Stat(cfgPath); statErr != nil {
			t.Errorf("zone directory %s is missing zone-config.yaml: %v", entry.Name(), statErr)
			continue
		}
		zoneConfigPaths = append(zoneConfigPaths, cfgPath)
	}
	slices.Sort(zoneConfigPaths)

	type loadedZone struct {
		dir string
		zc  *rooms.ZoneConfig
	}
	loadedZones := make([]loadedZone, 0, len(zoneConfigPaths))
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
		if zc.Gathering == nil {
			t.Errorf("zone-config %s (%q) is missing required gathering: block", path, zc.Name)
		}
		if valErr := zc.Validate(); valErr != nil {
			t.Errorf("zone-config %s failed Validate(): %v", path, valErr)
		}
		loadedZones = append(loadedZones, loadedZone{dir: filepath.Dir(path), zc: &zc})
		zones = append(zones, &zc)
	}
	if len(zones) < 48 {
		t.Fatalf("scanned only %d zone-config.yaml files, want >= 48", len(zones))
	}

	allSpecsSlice := make([]items.ItemSpec, 0, len(allSpecs))
	for _, id := range sortedSpecIDs(allSpecs) {
		allSpecsSlice = append(allSpecsSlice, *allSpecs[id])
	}
	if err := rooms.ValidateZoneConfigsGathering(zones, allSpecsSlice); err != nil {
		t.Errorf("ValidateZoneConfigsGathering failed: %v", err)
	}

	// Project catalog once and compute 4-state reachability for every zone.
	catalog := forager.ProjectCatalogSpecs(allSpecs)
	reachableByZone := make(map[string]map[int]bool, len(loadedZones))
	globalReachable := make(map[int]bool)
	starterReachable := make(map[int]bool)

	for _, lz := range loadedZones {
		zc := lz.zc
		if zc.Gathering == nil {
			continue
		}
		cfg := forager.ProjectZoneGatherConfig(*zc.Gathering)
		reach := forager.ReachableItemsForZone(cfg, catalog)
		reachableByZone[zc.Name] = reach

		if !zc.Gathering.Enabled {
			if len(reach) > 0 {
				t.Errorf("disabled zone %q unexpectedly reaches %d items", zc.Name, len(reach))
			}
			continue
		}

		t6Allow := make(map[string]bool, len(zc.Gathering.T6Allowlist))
		for _, tag := range zc.Gathering.T6Allowlist {
			t6Allow[tag] = true
		}
		for id := range reach {
			globalReachable[id] = true
			if zc.Gathering.MaxTier <= 2 {
				starterReachable[id] = true
			}
			sp := allSpecs[id]
			if sp == nil {
				t.Errorf("zone %q reaches unknown item %d", zc.Name, id)
				continue
			}
			// 7d. drop_only and T6 exclusivity across all 48 zones.
			if sp.DropOnly {
				t.Errorf("drop_only item %d (%q) is reachable in zone %q", id, sp.Name, zc.Name)
			}
			if sp.MaterialTier == items.MaterialTierUnique {
				if zc.Gathering.MaxTier != items.MaterialTierUnique || !t6Allow[sp.ComponentTag] {
					t.Errorf("T6 item %d (%q, tag=%q) is reachable in zone %q outside max_tier==6 t6_allowlist",
						id, sp.Name, sp.ComponentTag, zc.Name)
				}
			}
		}
	}

	// 7c. T1 starter reachability (40079, 40080, 40081, 40082 in max_tier <= 2 zones).
	for _, starterID := range t1StarterMaterialIDs {
		if !starterReachable[starterID] {
			name := ""
			if sp := allSpecs[starterID]; sp != nil {
				name = sp.Name
			}
			t.Errorf("T1 starter material %d (%q) is not reachable in any max_tier <= 2 enabled zone", starterID, name)
		}
	}

	// 7e. 100% gatherable T1-T6 reachability (all non-DropOnly items with
	// MaterialTier >= 1 and >= 1 IsGatherableCategory, plus the 3 non-DropOnly T6 items).
	requiredT6IDs := make(map[int]bool, len(regionalGatherableT6IDs))
	for _, id := range regionalGatherableT6IDs {
		requiredT6IDs[id] = true
	}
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
		if gatherable || requiredT6IDs[id] {
			if !globalReachable[id] {
				t.Errorf("gatherable material %d (%q, tier=%d, tag=%q, categories=%v) is not reachable in any enabled zone",
					sp.ItemId, sp.Name, sp.MaterialTier, sp.ComponentTag, sp.MaterialCategories)
			}
		}
	}

	// 7f. Old-tech T5 isolation: all 7 tags only in Crash Site Interior,
	// plus sparse surface crash-ridge debris (3 tags) on Eastern Highlands.
	oldTechTags := []string{
		"titanium-ore",
		"raw-reactor-glass",
		"raw-carbon-composite",
		"ballistic-polymer-hide",
		"aramid-filament",
		"raw-coldlight-crystal",
		"cryo-ration-concentrate",
	}
	oldTechSet := make(map[string]bool, len(oldTechTags))
	for _, tag := range oldTechTags {
		oldTechSet[tag] = true
	}
	easternHighlandsAllowedOldTech := map[string]bool{
		"titanium-ore":          true,
		"raw-reactor-glass":     true,
		"raw-coldlight-crystal": true,
	}

	crashReachedTags := make(map[string]bool)
	highlandsReachedTags := make(map[string]bool)
	for _, lz := range loadedZones {
		zc := lz.zc
		for id := range reachableByZone[zc.Name] {
			sp := allSpecs[id]
			if sp == nil || !oldTechSet[sp.ComponentTag] {
				continue
			}
			switch zc.Name {
			case "Crash Site Interior":
				crashReachedTags[sp.ComponentTag] = true
			case "Eastern Highlands":
				if !easternHighlandsAllowedOldTech[sp.ComponentTag] {
					t.Errorf("interior-only old-tech tag %q (item %d %q) leaked into Eastern Highlands",
						sp.ComponentTag, id, sp.Name)
				}
				highlandsReachedTags[sp.ComponentTag] = true
			default:
				t.Errorf("old-tech T5 tag %q (item %d %q) leaked into disallowed zone %q",
					sp.ComponentTag, id, sp.Name, zc.Name)
			}
		}
	}
	for _, tag := range oldTechTags {
		if !crashReachedTags[tag] {
			t.Errorf("old-tech T5 tag %q is not reachable in Crash Site Interior", tag)
		}
	}
	for tag := range easternHighlandsAllowedOldTech {
		if !highlandsReachedTags[tag] {
			t.Errorf("surface crash-ridge old-tech tag %q is not reachable in Eastern Highlands", tag)
		}
	}

	// 7g. Enabled-zone biome sanity: every enabled zone has >= 1 room whose
	// effective biome passes forager.ForageBiomeDifficulty(biome, AllowInterior).
	type roomBiomeStub struct {
		RoomId int    `yaml:"roomid"`
		Biome  string `yaml:"biome"`
	}
	for _, lz := range loadedZones {
		zc := lz.zc
		if zc.Gathering == nil || !zc.Gathering.Enabled {
			continue
		}
		roomFiles, globErr := filepath.Glob(filepath.Join(lz.dir, rooms.RoomFilePattern))
		if globErr != nil {
			t.Fatalf("globbing rooms in %s: %v", lz.dir, globErr)
		}
		hasForageableRoom := false
		for _, rf := range roomFiles {
			raw, readErr := os.ReadFile(rf)
			if readErr != nil {
				t.Fatalf("reading room %s: %v", rf, readErr)
			}
			var stub roomBiomeStub
			if unmarshalErr := yaml.Unmarshal(raw, &stub); unmarshalErr != nil {
				t.Fatalf("unmarshaling room %s: %v", rf, unmarshalErr)
			}
			if stub.RoomId == 0 {
				continue
			}
			biome := stub.Biome
			if biome == "" {
				biome = zc.DefaultBiome
			}
			if _, ok := forager.ForageBiomeDifficulty(biome, zc.Gathering.AllowInterior); ok {
				hasForageableRoom = true
				break
			}
		}
		if !hasForageableRoom {
			t.Errorf("enabled zone %q (%s) has 0 rooms with a forageable biome (allow_interior=%v, defaultbiome=%q)",
				zc.Name, lz.dir, zc.Gathering.AllowInterior, zc.DefaultBiome)
		}
	}

	// 7h. Legacy quest-forage parity: Basalt-Iron Ore (40069) in Pothole Coulee
	// and Lake-iron Nodule (40059) in Stillwater.
	if !reachableByZone["Pothole Coulee"][40069] {
		t.Errorf("quest-forage item 40069 (Basalt-Iron Ore) is not reachable in Pothole Coulee")
	}
	if !reachableByZone["Stillwater"][40059] {
		t.Errorf("quest-forage item 40059 (Lake-iron Nodule) is not reachable in Stillwater")
	}
}

// Guard 8 (CE-M2): All-disciplines T1-T5 material lineup completeness,
// refines_to chains, unique component tags, no quality-grade name prefixes,
// T6 boss-core drop_only pins, and environmental gather_condition pins.
func TestMaterialCatalog_CEM2LineupCompleteness(t *testing.T) {
	allSpecs, matSpecs := loadWorldItemSpecsForGuard(t)
	allIDs := sortedSpecIDs(allSpecs)
	matIDs := sortedSpecIDs(matSpecs)

	// 8a. Every tiered gatherable category (all items.GatherableCategories()
	// except utilitarian fuel) has >= 1 unconditional, non-DropOnly item at T1..T5.
	t.Run("GatherableT1ToT5", func(t *testing.T) {
		for _, cat := range items.GatherableCategories() {
			if cat == "fuel" {
				continue
			}
			for tier := 1; tier <= 5; tier++ {
				found := false
				for _, id := range allIDs {
					sp := allSpecs[id]
					if sp.MaterialTier != tier || sp.DropOnly || sp.GatherCondition != "" {
						continue
					}
					if slices.Contains(sp.MaterialCategories, cat) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("gatherable category %q at T%d has 0 unconditional (!drop_only, gather_condition==\"\") items", cat, tier)
				}
			}
		}
	})

	// 8b. Refined gear/enchanting families cover T1..T5 (laminate T2..T5, inlay T2..T4).
	t.Run("RefinedT1ToT5", func(t *testing.T) {
		type tierRange struct {
			cat     string
			minTier int
			maxTier int
		}
		requiredRefined := []tierRange{
			{cat: "refined_metal", minTier: 1, maxTier: 5},
			{cat: "carving_stone", minTier: 1, maxTier: 5},
			{cat: "refined_wood", minTier: 1, maxTier: 5},
			{cat: "leather", minTier: 1, maxTier: 5},
			{cat: "woven_cloth", minTier: 1, maxTier: 5},
			{cat: "cut_gem", minTier: 1, maxTier: 5},
			{cat: "parchment", minTier: 1, maxTier: 5},
			{cat: "laminate", minTier: 2, maxTier: 5},
			{cat: "inlay", minTier: 2, maxTier: 4},
		}
		for _, req := range requiredRefined {
			for tier := req.minTier; tier <= req.maxTier; tier++ {
				found := false
				for _, id := range allIDs {
					sp := allSpecs[id]
					if sp.MaterialTier != tier {
						continue
					}
					if slices.Contains(sp.MaterialCategories, req.cat) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("refined category %q at T%d has 0 items", req.cat, tier)
				}
			}
		}
	})

	// 8c. Every T1-T5 raw item in the 6 refinable raw categories (excluding
	// pre-existing temple/capstone specialty items used raw as-is) declares a
	// valid refines_to target in the matching refined category and tier with
	// non-decreasing gold value.
	t.Run("RefinesToChains", func(t *testing.T) {
		rawToRefined := map[string]string{
			"raw_ore":   "refined_metal",
			"raw_stone": "carving_stone",
			"raw_wood":  "refined_wood",
			"raw_hide":  "leather",
			"raw_fiber": "woven_cloth",
			"raw_gem":   "cut_gem",
		}
		// Pre-existing specialty raw items used directly as temple offerings or
		// named capstone assembly ingredients (not generic refinable raw stock).
		nonRefinableSpecialty := map[int]bool{
			40140: true, // A River-Reed Wreath (Confluence temple offering)
			40199: true, // Mockingbird Amber (Aegis of Mockery capstone ingredient)
			40201: true, // Bloom-Saturated Geode (Seething Prism capstone ingredient)
		}
		for _, id := range allIDs {
			sp := allSpecs[id]
			if sp.MaterialTier < 1 || sp.MaterialTier > 5 || nonRefinableSpecialty[sp.ItemId] {
				continue
			}
			for _, cat := range sp.MaterialCategories {
				wantRefinedCat, ok := rawToRefined[cat]
				if !ok {
					continue
				}
				if sp.RefinesTo <= 0 {
					t.Errorf("T%d %s item %d (%q) missing refines_to (expected target in %q)",
						sp.MaterialTier, cat, sp.ItemId, sp.Name, wantRefinedCat)
					continue
				}
				target := allSpecs[sp.RefinesTo]
				if target == nil {
					t.Errorf("T%d %s item %d (%q) refines_to %d does not exist",
						sp.MaterialTier, cat, sp.ItemId, sp.Name, sp.RefinesTo)
					continue
				}
				if !slices.Contains(target.MaterialCategories, wantRefinedCat) {
					t.Errorf("T%d %s item %d (%q) refines_to %d (%q) has categories %v, want %q",
						sp.MaterialTier, cat, sp.ItemId, sp.Name, target.ItemId, target.Name, target.MaterialCategories, wantRefinedCat)
				}
				if target.MaterialTier != sp.MaterialTier {
					t.Errorf("T%d %s item %d (%q) refines_to %d (%q) has tier %d, want %d",
						sp.MaterialTier, cat, sp.ItemId, sp.Name, target.ItemId, target.Name, target.MaterialTier, sp.MaterialTier)
				}
				if target.Value < sp.Value {
					t.Errorf("T%d %s item %d (%q, %dg) refines_to %d (%q, %dg) loses gold value on refine",
						sp.MaterialTier, cat, sp.ItemId, sp.Name, sp.Value, target.ItemId, target.Name, target.Value)
				}
			}
		}
	})

	// 8d. Every CE-M2 item (40234..40363) has a non-empty ComponentTag unique
	// across the entire item catalog, and no two non-DropOnly gatherable items
	// (MaterialTier >= 1, IsGatherableCategory) share the same ComponentTag.
	t.Run("UniqueComponentTags", func(t *testing.T) {
		tagToIDs := make(map[string][]int)
		gatherableTagToIDs := make(map[string][]int)

		for _, id := range allIDs {
			sp := allSpecs[id]
			tag := strings.TrimSpace(sp.ComponentTag)
			if tag != "" {
				tagToIDs[tag] = append(tagToIDs[tag], id)
			}
			if !sp.DropOnly && sp.MaterialTier >= 1 && slices.ContainsFunc(sp.MaterialCategories, items.IsGatherableCategory) {
				if tag != "" {
					gatherableTagToIDs[tag] = append(gatherableTagToIDs[tag], id)
				}
			}
		}

		for _, id := range allIDs {
			if id < 40234 || id > 40363 {
				continue
			}
			sp := allSpecs[id]
			tag := strings.TrimSpace(sp.ComponentTag)
			if tag == "" {
				t.Errorf("CE-M2 item %d (%q) has empty component_tag", id, sp.Name)
				continue
			}
			if ids := tagToIDs[tag]; len(ids) > 1 {
				t.Errorf("CE-M2 item %d (%q) component_tag %q collides with items %v", id, sp.Name, tag, ids)
			}
		}

		gatherTags := make([]string, 0, len(gatherableTagToIDs))
		for tag := range gatherableTagToIDs {
			gatherTags = append(gatherTags, tag)
		}
		slices.Sort(gatherTags)
		for _, tag := range gatherTags {
			if ids := gatherableTagToIDs[tag]; len(ids) > 1 {
				t.Errorf("non-drop_only gatherable items %v share component_tag %q", ids, tag)
			}
		}
	})

	// 8e. No materials-40000/ item Name starts with "Poor ", "Standard ", or "Fine ".
	t.Run("NoQualityPrefixes", func(t *testing.T) {
		forbiddenPrefixes := []string{"poor ", "standard ", "fine "}
		for _, id := range matIDs {
			sp := matSpecs[id]
			lower := strings.ToLower(strings.TrimSpace(sp.Name))
			for _, prefix := range forbiddenPrefixes {
				if strings.HasPrefix(lower, prefix) {
					t.Errorf("material %d (%q) embeds quality prefix %q in name", id, sp.Name, strings.TrimSpace(prefix))
				}
			}
		}
	})

	// 8f. Pinned T6 boss cores carry drop_only: true; pinned regional T6 items carry drop_only: false.
	t.Run("T6DropOnlyPins", func(t *testing.T) {
		bossCoreIDs := []int{40174, 40175, 40190, 40191, 40192, 40193, 40194, 40195, 40196, 40197}
		for _, id := range bossCoreIDs {
			sp := allSpecs[id]
			if sp == nil {
				t.Errorf("pinned T6 boss-core item %d not found in catalog", id)
				continue
			}
			if sp.MaterialTier != items.MaterialTierUnique {
				t.Errorf("pinned T6 boss-core item %d (%q) has material_tier %d, want %d", id, sp.Name, sp.MaterialTier, items.MaterialTierUnique)
			}
			if !sp.DropOnly {
				t.Errorf("pinned T6 boss-core item %d (%q) has drop_only=false, want true", id, sp.Name)
			}
		}

		for _, id := range regionalGatherableT6IDs {
			sp := allSpecs[id]
			if sp == nil {
				t.Errorf("pinned regional T6 item %d not found in catalog", id)
				continue
			}
			if sp.MaterialTier != items.MaterialTierUnique {
				t.Errorf("pinned regional T6 item %d (%q) has material_tier %d, want %d", id, sp.Name, sp.MaterialTier, items.MaterialTierUnique)
			}
			if sp.DropOnly {
				t.Errorf("pinned regional T6 item %d (%q) has drop_only=true, want false", id, sp.Name)
			}
		}
	})

	// 8g. Environmental gather_condition pins: night on 40046, moonweave-fiber,
	// ghost-orchid; storm on 40204.
	t.Run("GatherConditions", func(t *testing.T) {
		checkByID := func(id int, wantCond string) {
			sp := allSpecs[id]
			if sp == nil {
				t.Errorf("gather_condition pinned item %d not found in catalog", id)
				return
			}
			if sp.GatherCondition != wantCond {
				t.Errorf("item %d (%q) has gather_condition %q, want %q", id, sp.Name, sp.GatherCondition, wantCond)
			}
		}
		checkByID(40046, "night")
		checkByID(40204, "storm")

		byTag := make(map[string][]*items.ItemSpec)
		for _, id := range allIDs {
			sp := allSpecs[id]
			if sp.ComponentTag != "" {
				byTag[sp.ComponentTag] = append(byTag[sp.ComponentTag], sp)
			}
		}
		for _, tag := range []string{"moonweave-fiber", "ghost-orchid"} {
			matches := byTag[tag]
			if len(matches) == 0 {
				t.Errorf("gather_condition pinned tag %q not found in catalog", tag)
				continue
			}
			for _, sp := range matches {
				if sp.GatherCondition != "night" {
					t.Errorf("item %d (%q, tag=%q) has gather_condition %q, want \"night\"",
						sp.ItemId, sp.Name, tag, sp.GatherCondition)
				}
			}
		}
	})
}
