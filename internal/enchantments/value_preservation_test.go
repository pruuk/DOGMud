package enchantments

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// TestApplyAndStripPreservesAffixedValue verifies that enchanting an affixed
// item records PreEnchantValue on SpecBaseline, adds tier*EnchantValueBonusPerTier,
// and restores the exact pre-enchant value on strip.
func TestApplyAndStripPreservesAffixedValue(t *testing.T) {
	def := &EnchantmentDef{
		EnchantId: "test-value-edge",
		Tiers: []TierDef{
			{Tier: 0, Effects: map[string]int{"damage_multiplier_bonus": 6}, Adjective: "keen-t0"},
			{Tier: 1, Effects: map[string]int{"damage_multiplier_bonus": 12}, Adjective: "keen-t1"},
			{Tier: 2, Effects: map[string]int{"damage_multiplier_bonus": 18}, Adjective: "keen-t2"},
		},
	}

	base := items.ItemSpec{ItemId: 9201, Name: "Iron Blade", Type: items.Weapon, Value: 100, DamageMultiplier: 1.00}
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{9201: &base})
	defer restore()

	affixed := base
	affixed.DamageMultiplier = 1.25
	affixed.Value = 450
	item := items.Item{ItemId: 9201, Spec: &affixed, Affixed: true}

	bonusPerTier := int(configs.GetBalanceConfig().EnchantValueBonusPerTier)

	ApplyTier(&item, def, 1)
	require.NotNil(t, item.EnchantBaseline)
	assert.Equal(t, 450, item.EnchantBaseline.PreEnchantValue)
	assert.Equal(t, 450+1*bonusPerTier, item.Spec.Value)

	// Re-tiering to tier 2 uses the same PreEnchantValue baseline (no stacking).
	ApplyTier(&item, def, 2)
	assert.Equal(t, 450, item.EnchantBaseline.PreEnchantValue)
	assert.Equal(t, 450+2*bonusPerTier, item.Spec.Value)

	// Stripping restores exact pre-enchant value.
	StripEnchantment(&item)
	require.NotNil(t, item.Spec)
	assert.Equal(t, 450, item.Spec.Value)
	assert.InDelta(t, 1.25, item.Spec.DamageMultiplier, 1e-4)
}

// TestApplyAndStripPreservesCraftedValue verifies that enchanting and stripping
// a crafted item (CraftedData != nil) preserves its crafted Spec.Value.
func TestApplyAndStripPreservesCraftedValue(t *testing.T) {
	def := &EnchantmentDef{
		EnchantId: "test-value-crafted",
		Tiers: []TierDef{
			{Tier: 0, Effects: map[string]int{"physical_mitigation_bonus": 2}, Adjective: "warded-t0"},
			{Tier: 1, Effects: map[string]int{"physical_mitigation_bonus": 4}, Adjective: "warded-t1"},
		},
	}

	base := items.ItemSpec{ItemId: 9202, Name: "Steel Cuirass", Type: items.Body, Value: 200, PhysicalMitigation: 10}
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{9202: &base})
	defer restore()

	craftedSpec := base
	craftedSpec.PhysicalMitigation = 14
	craftedSpec.Value = 800
	item := items.Item{
		ItemId: 9202,
		Spec:   &craftedSpec,
		CraftedData: &items.CraftedMeta{
			CraftStage:     "assembly",
			RollMultiplier: 1.20,
			BatchSize:      1,
		},
	}

	bonusPerTier := int(configs.GetBalanceConfig().EnchantValueBonusPerTier)

	ApplyTier(&item, def, 1)
	require.NotNil(t, item.EnchantBaseline)
	assert.Equal(t, 800, item.EnchantBaseline.PreEnchantValue)
	assert.Equal(t, 800+1*bonusPerTier, item.Spec.Value)

	StripEnchantment(&item)
	require.NotNil(t, item.Spec)
	assert.Equal(t, 800, item.Spec.Value)
	assert.Equal(t, 14, item.Spec.PhysicalMitigation)
}

// TestGrandfatheredPreCE1EnchantedItemFallback verifies that stripping or
// re-tiering an existing enchanted item whose EnchantBaseline has
// PreEnchantValue == 0 falls back cleanly to base.Value (or AffixValue if
// item.Affixed) rather than zeroing Spec.Value.
func TestGrandfatheredPreCE1EnchantedItemFallback(t *testing.T) {
	def := &EnchantmentDef{
		EnchantId: "test-grandfathered",
		Tiers: []TierDef{
			{Tier: 0, Effects: map[string]int{"damage_multiplier_bonus": 5}, Adjective: "old-t0"},
			{Tier: 1, Effects: map[string]int{"damage_multiplier_bonus": 10}, Adjective: "old-t1"},
		},
	}

	base := items.ItemSpec{ItemId: 9203, Name: "Steel Longsword", Type: items.Weapon, Value: 150, DamageMultiplier: 1.00}
	restore := items.SeedItemsForTest(map[int]*items.ItemSpec{9203: &base})
	defer restore()

	bonusPerTier := int(configs.GetBalanceConfig().EnchantValueBonusPerTier)
	goldPerPoint := float64(configs.GetBalanceConfig().GoldPerAffixPoint)

	t.Run("plain grandfathered item re-tier and strip", func(t *testing.T) {
		spec := base
		spec.DamageMultiplier = 1.05
		item := items.Item{
			ItemId:      9203,
			Spec:        &spec,
			EnchantType: "test-grandfathered",
			EnchantTier: 0,
			EnchantBaseline: &items.SpecBaseline{
				DamageMultiplier: 1.00,
				PreEnchantValue:  0, // pre-CE-1 saved item
			},
		}

		ApplyTier(&item, def, 1)
		assert.Equal(t, 150+1*bonusPerTier, item.Spec.Value, "re-tiering grandfathered item must fall back to base.Value")

		StripEnchantment(&item)
		require.NotNil(t, item.Spec)
		assert.Equal(t, 150, item.Spec.Value, "stripping grandfathered item must restore base.Value, not 0")
	})

	t.Run("affixed grandfathered item re-tier and strip", func(t *testing.T) {
		spec := base
		spec.DamageMultiplier = 1.30
		preSpec := base
		preSpec.DamageMultiplier = 1.25
		wantAffixVal := items.AffixValue(preSpec, base, goldPerPoint)
		require.Greater(t, wantAffixVal, base.Value)

		item := items.Item{
			ItemId:      9203,
			Spec:        &spec,
			Affixed:     true,
			EnchantType: "test-grandfathered",
			EnchantTier: 0,
			EnchantBaseline: &items.SpecBaseline{
				DamageMultiplier: 1.25,
				PreEnchantValue:  0, // pre-CE-1 saved item
			},
		}

		ApplyTier(&item, def, 1)
		assert.Equal(t, wantAffixVal+1*bonusPerTier, item.Spec.Value, "re-tiering grandfathered affixed item must fall back to AffixValue")

		StripEnchantment(&item)
		require.NotNil(t, item.Spec)
		assert.Equal(t, wantAffixVal, item.Spec.Value, "stripping grandfathered affixed item must restore AffixValue, not 0")
	})
}

// TestNoAutoCalculateValueCallsInEnchantments walks all non-test .go files in
// internal/enchantments and verifies zero calls to AutoCalculateValue().
func TestNoAutoCalculateValueCallsInEnchantments(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed; cannot locate internal/enchantments directory")
	}
	dir := filepath.Dir(thisFile)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}

	fset := token.NewFileSet()
	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		checked++
		fullPath := filepath.Join(dir, name)
		parsed, err := parser.ParseFile(fset, fullPath, nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", name, err)
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				if fn.Sel != nil && fn.Sel.Name == "AutoCalculateValue" {
					pos := fset.Position(call.Pos())
					t.Errorf("%s:%d calls AutoCalculateValue(); internal/enchantments must preserve PreEnchantValue instead", name, pos.Line)
				}
			case *ast.Ident:
				if fn.Name == "AutoCalculateValue" {
					pos := fset.Position(call.Pos())
					t.Errorf("%s:%d calls AutoCalculateValue(); internal/enchantments must preserve PreEnchantValue instead", name, pos.Line)
				}
			}
			return true
		})
	}

	if checked == 0 {
		t.Fatal("AutoCalculateValue guard checked 0 files; scan is broken")
	}
}
