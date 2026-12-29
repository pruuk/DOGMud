package configs

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/util"
	"gopkg.in/yaml.v2"
)

// ce1RequiredBalanceKnobs lists every CE-1 crafting, valuation, and affixgen
// balance knob that MUST be explicitly declared in _datafiles/config.yaml
// (never silently falling back to Go defaults).
var ce1RequiredBalanceKnobs = []struct {
	name          string
	allowZeroBool bool
}{
	{name: "LootBudgetScalar"},
	{name: "GoldPerAffixPoint"},
	{name: "BountyHunterGearGoldDivisor"},
	{name: "MaterialQualityPoorMult"},
	{name: "MaterialQualityFineMult"},
	{name: "CraftComponentFloor"},
	{name: "CraftComponentCeiling100"},
	{name: "CraftComponentGain125"},
	{name: "CraftAssemblyFloor"},
	{name: "CraftAssemblyCeiling100"},
	{name: "CraftAssemblyGain125"},
	{name: "CraftMarginGainSlope"},
	{name: "CraftMarginLossSlope"},
	{name: "CraftRuinBelowBaseValue", allowZeroBool: true},
	{name: "CraftFailSalvageRecoveryChance"},
	{name: "CraftFailComponentValueDecay"},
	{name: "CraftMinDamageMultiplier"},
	{name: "CraftMinSpellDamageMultiplier"},
	{name: "CraftMaxStatPenalty"},
	{name: "EnchantValueBonusPerTier"},
}

// ce1RetiredDeadKnobs lists the 7 legacy crafting/salvage percentage knobs
// retired by CE-1. None may exist in Balance, _datafiles/config.yaml, or any
// non-test Go file under internal/ or modules/.
var ce1RetiredDeadKnobs = []string{
	"CraftingBaseSuccessChance",
	"CraftingSkillBonusPerLevel",
	"CraftingMinSuccessChance",
	"CraftingMaxSuccessChance",
	"SalvageMinChance",
	"SalvageMaxChance",
	"SalvageSoftCap",
}

func shippedBalanceYAMLMap(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		t.Fatalf("unmarshal raw config.yaml: %v", err)
	}
	balRaw, ok := raw["Balance"]
	if !ok {
		t.Fatalf("config.yaml missing top-level Balance section")
	}
	balMap := make(map[string]any)
	switch m := balRaw.(type) {
	case map[any]any:
		for k, v := range m {
			if ks, ok := k.(string); ok {
				balMap[ks] = v
			}
		}
	case map[string]any:
		balMap = m
	default:
		t.Fatalf("unexpected Balance YAML node type %T", balRaw)
	}
	return balMap
}

func checkCE1BalanceKnobsInYAML(data []byte) []string {
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return []string{"unmarshal raw config.yaml: " + err.Error()}
	}
	balRaw, ok := raw["Balance"]
	if !ok {
		return []string{"config.yaml missing top-level Balance section"}
	}
	balMap := make(map[string]any)
	switch m := balRaw.(type) {
	case map[any]any:
		for k, v := range m {
			if ks, ok := k.(string); ok {
				balMap[ks] = v
			}
		}
	case map[string]any:
		balMap = m
	default:
		return []string{"unexpected Balance YAML node type"}
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return []string{"unmarshal shipped config.yaml into Config: " + err.Error()}
	}
	balVal := reflect.ValueOf(cfg.Balance)

	var errs []string
	for _, knob := range ce1RequiredBalanceKnobs {
		if _, exists := balMap[knob.name]; !exists {
			errs = append(errs, "_datafiles/config.yaml Balance section is missing required CE-1 knob "+knob.name)
		}
		field := balVal.FieldByName(knob.name)
		if !field.IsValid() {
			errs = append(errs, "configs.Balance struct is missing required CE-1 field "+knob.name)
			continue
		}
		if knob.allowZeroBool {
			continue
		}
		if field.IsZero() {
			errs = append(errs, "configs.Balance."+knob.name+" loaded as zero from _datafiles/config.yaml; expected explicit non-zero value")
		}
	}
	return errs
}

func TestCE1BalanceKnobs_PresentInShippedConfig(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "config.yaml"))
	if err != nil {
		t.Fatalf("read shipped config.yaml: %v", err)
	}
	for _, msg := range checkCE1BalanceKnobsInYAML(data) {
		t.Error(msg)
	}
}

func TestCE1BalanceKnobs_Defaults(t *testing.T) {
	b := Balance{}
	b.Validate()

	floatChecks := []struct {
		name string
		got  ConfigFloat
		want float64
	}{
		{"LootBudgetScalar", b.LootBudgetScalar, 7.0},
		{"GoldPerAffixPoint", b.GoldPerAffixPoint, 3.0},
		{"MaterialQualityPoorMult", b.MaterialQualityPoorMult, 0.85},
		{"MaterialQualityFineMult", b.MaterialQualityFineMult, 1.15},
		{"CraftComponentFloor", b.CraftComponentFloor, 0.50},
		{"CraftComponentCeiling100", b.CraftComponentCeiling100, 1.50},
		{"CraftComponentGain125", b.CraftComponentGain125, 0.05},
		{"CraftAssemblyFloor", b.CraftAssemblyFloor, 0.75},
		{"CraftAssemblyCeiling100", b.CraftAssemblyCeiling100, 1.25},
		{"CraftAssemblyGain125", b.CraftAssemblyGain125, 0.05},
		{"CraftMarginGainSlope", b.CraftMarginGainSlope, 0.35},
		{"CraftMarginLossSlope", b.CraftMarginLossSlope, 0.25},
		{"CraftFailSalvageRecoveryChance", b.CraftFailSalvageRecoveryChance, 0.35},
		{"CraftFailComponentValueDecay", b.CraftFailComponentValueDecay, 0.75},
		{"CraftMinDamageMultiplier", b.CraftMinDamageMultiplier, 0.50},
		{"CraftMinSpellDamageMultiplier", b.CraftMinSpellDamageMultiplier, 0.50},
	}
	for _, tc := range floatChecks {
		if float64(tc.got) != tc.want {
			t.Errorf("%s default = %v, want %v", tc.name, float64(tc.got), tc.want)
		}
	}

	if int(b.BountyHunterGearGoldDivisor) != 5 {
		t.Errorf("BountyHunterGearGoldDivisor default = %d, want 5", int(b.BountyHunterGearGoldDivisor))
	}
	if bool(b.CraftRuinBelowBaseValue) != false {
		t.Errorf("CraftRuinBelowBaseValue default = %v, want false", bool(b.CraftRuinBelowBaseValue))
	}
	if int(b.CraftMaxStatPenalty) != -5 {
		t.Errorf("CraftMaxStatPenalty default = %d, want -5", int(b.CraftMaxStatPenalty))
	}
	if int(b.EnchantValueBonusPerTier) != 25 {
		t.Errorf("EnchantValueBonusPerTier default = %d, want 25", int(b.EnchantValueBonusPerTier))
	}

	// Verify CraftMaxStatPenalty corrects positive values to -5 and preserves negative values.
	bPos := Balance{CraftMaxStatPenalty: 3}
	bPos.Validate()
	if int(bPos.CraftMaxStatPenalty) != -5 {
		t.Errorf("CraftMaxStatPenalty(3) after Validate = %d, want -5", int(bPos.CraftMaxStatPenalty))
	}
	bNeg := Balance{CraftMaxStatPenalty: -10}
	bNeg.Validate()
	if int(bNeg.CraftMaxStatPenalty) != -10 {
		t.Errorf("CraftMaxStatPenalty(-10) after Validate = %d, want -10", int(bNeg.CraftMaxStatPenalty))
	}
}

func TestCE1BalanceKnobs_GuardCatchesMissingKey(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "config.yaml"))
	if err != nil {
		t.Fatalf("read shipped config.yaml: %v", err)
	}
	// Strip LootBudgetScalar from an in-memory copy to prove the guard catches absence.
	mutated := strings.Replace(string(data), "LootBudgetScalar:", "LootBudgetScalar_OMITTED:", 1)
	errs := checkCE1BalanceKnobsInYAML([]byte(mutated))
	if len(errs) == 0 {
		t.Fatal("expected guard to fail when LootBudgetScalar is omitted from config.yaml, but it passed")
	}
	found := false
	for _, e := range errs {
		if strings.Contains(e, "LootBudgetScalar") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected guard failure naming LootBudgetScalar, got: %v", errs)
	}
}

func TestCE1DeadKnobs_AbsentFromCodeAndConfig(t *testing.T) {
	deadSet := make(map[string]bool, len(ce1RetiredDeadKnobs))
	for _, k := range ce1RetiredDeadKnobs {
		deadSet[k] = true
	}

	// 1. Absent from _datafiles/config.yaml
	data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "config.yaml"))
	if err != nil {
		t.Fatalf("read shipped config.yaml: %v", err)
	}
	balMap := shippedBalanceYAMLMap(t, data)
	for _, k := range ce1RetiredDeadKnobs {
		if _, exists := balMap[k]; exists {
			t.Errorf("retired dead knob %q still present in _datafiles/config.yaml", k)
		}
	}

	// 2. Absent from Balance struct
	balType := reflect.TypeFor[Balance]()
	for _, k := range ce1RetiredDeadKnobs {
		if _, exists := balType.FieldByName(k); exists {
			t.Errorf("retired dead knob %q still declared on configs.Balance", k)
		}
	}

	// 3. Zero identifier references in non-test Go files under internal/ and modules/
	repoRoot := filepath.Join("..", "..")
	fset := token.NewFileSet()
	for _, root := range []string{"internal", "modules"} {
		dir := filepath.Join(repoRoot, root)
		if _, statErr := os.Stat(dir); statErr != nil {
			continue
		}
		walkErr := util.WalkDirTolerant(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			file, parseErr := parser.ParseFile(fset, path, nil, 0)
			if parseErr != nil {
				t.Errorf("parse %s: %v", path, parseErr)
				return nil
			}
			ast.Inspect(file, func(n ast.Node) bool {
				if ident, ok := n.(*ast.Ident); ok && deadSet[ident.Name] {
					pos := fset.Position(ident.Pos())
					t.Errorf("retired dead knob %q referenced at %s:%d", ident.Name, path, pos.Line)
				}
				return true
			})
			return nil
		})
		if walkErr != nil {
			t.Fatalf("walk %s: %v", dir, walkErr)
		}
	}
}
