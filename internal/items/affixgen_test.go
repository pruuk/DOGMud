package items

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/statmods"
	"gopkg.in/yaml.v2"
)

func TestAffixValue(t *testing.T) {
	base := ItemSpec{Value: 100}

	tests := []struct {
		name    string
		affixed ItemSpec
		gpp     float64
		want    int
	}{
		{"no affixes", ItemSpec{Value: 100}, 3.0, 100},
		{"stat +3 strength", ItemSpec{Value: 100, StatMods: statmods.StatMods{"strength": 3}}, 3.0, 100 + 9*3},
		{"skill +1 weapon-combat", ItemSpec{Value: 100, StatMods: statmods.StatMods{"weapon-combat": 1}}, 3.0, 100 + 12*3},
		{"phys mit +5", ItemSpec{Value: 100, PhysicalMitigation: 5}, 3.0, 100 + 25*3},
		{"damage phys +0.10", ItemSpec{Value: 100, DamageMultiplier: 0.10}, 3.0, 100 + 16*3},
		{"damage both +0.05", ItemSpec{Value: 100, DamageMultiplier: 0.05, SpellDamageMultiplier: 0.05}, 3.0, 100 + 12*3},
		{"gpp scales linearly", ItemSpec{Value: 100, StatMods: statmods.StatMods{"strength": 3}}, 2.0, 100 + 9*2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AffixValue(tt.affixed, base, tt.gpp)
			if got != tt.want {
				t.Errorf("AffixValue(%s) = %d; want %d", tt.name, got, tt.want)
			}
		})
	}
}

// A base with its own damage/stats must only count the POSITIVE delta above base.
func TestAffixValue_OnlyCountsDeltaAboveBase(t *testing.T) {
	base := ItemSpec{Value: 80, DamageMultiplier: 1.0, StatMods: statmods.StatMods{"strength": 2}}
	affixed := ItemSpec{Value: 80, DamageMultiplier: 1.10, StatMods: statmods.StatMods{"strength": 5}}
	want := 80 + 25*3 // damage +0.10 = 16pts, strength +3 = 9pts, total 25 * gpp 3
	if got := AffixValue(affixed, base, 3.0); got != want {
		t.Errorf("AffixValue delta = %d; want %d", got, want)
	}
}

func TestGenerateAffixedItem_SetsAffixedMarker(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9100: {ItemId: 9100, Name: "Test Torc", Type: Neck, Value: 85},
	})
	defer cleanup()

	it := GenerateAffixedItem(9100, 200, 7.0, 0.55)
	if !it.Affixed {
		t.Error("expected Affixed=true on a budgeted affixed item")
	}

	// A zero-budget generation returns a plain item — not marked affixed.
	plain := GenerateAffixedItem(9100, 0, 7.0, 0.55)
	if plain.Affixed {
		t.Error("expected Affixed=false when no affixes were applied (goldPaid 0)")
	}
	if plain.Spec != nil {
		t.Error("expected Spec=nil when goldPaid <= 0")
	}
}

// TestGenerateAffixedItem_StampsValue proves the generated instance's Value
// applies valueRatio to statTarget under the unified CE-2 contract.
func TestGenerateAffixedItem_StampsValue(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9100: {ItemId: 9100, Name: "Test Torc", Type: Neck, Value: 85},
	})
	defer cleanup()

	// Deterministic check via generateAffixedItemForTarget:
	// rolledTarget=400, base=85, ratio=0.55 -> Value = round(400 * 0.55) = 220.
	item := generateAffixedItemForTarget(9100, 400, 7.0, 0.55)
	if item.Spec == nil {
		t.Fatal("expected a per-instance spec on an affixed item")
	}
	if !item.Affixed {
		t.Fatal("expected Affixed=true for rolledTarget=400 on 85g base")
	}
	if item.Spec.Value != 220 {
		t.Errorf("stamped Value = %d; want 220 (round(400 * 0.55))", item.Spec.Value)
	}
}

// ---------------------------------------------------------------------------
// CalcLootBudget
// ---------------------------------------------------------------------------

func TestCalcLootBudget(t *testing.T) {
	tests := []struct {
		name     string
		gold     int
		scalar   float64
		expected int
	}{
		{"goldPaid=200 scalar=7.0", 200, 7.0, 98},
		{"goldPaid=1000 scalar=7.0", 1000, 7.0, 221},
		{"goldPaid=0 returns 0", 0, 7.0, 0},
		{"goldPaid negative returns 0", -50, 7.0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalcLootBudget(tt.gold, tt.scalar)
			if got != tt.expected {
				t.Errorf("CalcLootBudget(%d, %.1f) = %d; want %d",
					tt.gold, tt.scalar, got, tt.expected)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// GetEligibleBonuses
// ---------------------------------------------------------------------------

func TestGetEligibleBonuses_Weapon(t *testing.T) {
	eligible := GetEligibleBonuses(true, false)

	assertContains := func(name string) {
		t.Helper()
		for _, b := range eligible {
			if b.Name == name {
				return
			}
		}
		t.Errorf("expected bonus %q to be eligible for non-caster weapon", name)
	}
	assertAbsent := func(name string) {
		t.Helper()
		for _, b := range eligible {
			if b.Name == name {
				t.Errorf("bonus %q should NOT be eligible for non-caster weapon", name)
				return
			}
		}
	}

	// Physical weapon should have the physical damage mult
	assertContains("damage_mult_phys")
	// But NOT the caster one
	assertAbsent("damage_mult_both")
	// Should NOT have armor mitigations
	assertAbsent("physical_mitigation")
	assertAbsent("magical_mitigation")
	assertAbsent("conviction_mitigation")
	// Should have universal stats and skills
	assertContains("stat_strength")
	assertContains("stat_willpower")
	assertContains("skill_weapon-combat")
	assertContains("skill_spellcasting")
}

func TestGetEligibleBonuses_CasterWeapon(t *testing.T) {
	eligible := GetEligibleBonuses(true, true)

	assertContains := func(name string) {
		t.Helper()
		for _, b := range eligible {
			if b.Name == name {
				return
			}
		}
		t.Errorf("expected bonus %q to be eligible for caster weapon", name)
	}
	assertAbsent := func(name string) {
		t.Helper()
		for _, b := range eligible {
			if b.Name == name {
				t.Errorf("bonus %q should NOT be eligible for caster weapon", name)
				return
			}
		}
	}

	// Caster weapon gets the combined damage mult
	assertContains("damage_mult_both")
	// But NOT the physical-only one
	assertAbsent("damage_mult_phys")
	// No armor mitigations
	assertAbsent("physical_mitigation")
	// Stats and skills are universal
	assertContains("stat_charisma")
	assertContains("skill_manifestation")
}

func TestGetEligibleBonuses_Armor(t *testing.T) {
	eligible := GetEligibleBonuses(false, false)

	assertContains := func(name string) {
		t.Helper()
		for _, b := range eligible {
			if b.Name == name {
				return
			}
		}
		t.Errorf("expected bonus %q to be eligible for armor", name)
	}
	assertAbsent := func(name string) {
		t.Helper()
		for _, b := range eligible {
			if b.Name == name {
				t.Errorf("bonus %q should NOT be eligible for armor", name)
				return
			}
		}
	}

	// Armor should have all three mitigation types
	assertContains("physical_mitigation")
	assertContains("magical_mitigation")
	assertContains("conviction_mitigation")
	// But not weapon affixes
	assertAbsent("damage_mult_phys")
	assertAbsent("damage_mult_both")
	// Stats and skills are universal
	assertContains("stat_vitality")
	assertContains("skill_rhetoric")
}

func TestGetEligibleBonuses_AllHaveStatsAndSkills(t *testing.T) {
	configs := []struct {
		name   string
		weapon bool
		caster bool
	}{
		{"weapon", true, false},
		{"caster weapon", true, true},
		{"armor", false, false},
	}

	statNames := []string{
		"stat_strength", "stat_dexterity", "stat_perception",
		"stat_vitality", "stat_willpower", "stat_charisma",
	}
	skillNames := []string{
		"skill_weapon-combat", "skill_unarmed-combat", "skill_skullduggery",
		"skill_spellcasting", "skill_rhetoric", "skill_manifestation",
	}

	for _, cfg := range configs {
		eligible := GetEligibleBonuses(cfg.weapon, cfg.caster)
		index := make(map[string]bool, len(eligible))
		for _, b := range eligible {
			index[b.Name] = true
		}

		for _, stat := range statNames {
			if !index[stat] {
				t.Errorf("[%s] expected stat bonus %q to be present", cfg.name, stat)
			}
		}
		for _, skill := range skillNames {
			if !index[skill] {
				t.Errorf("[%s] expected skill bonus %q to be present", cfg.name, skill)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// CE-2 Unified GenerateAffixedItem Deterministic & Regression Tests
// ---------------------------------------------------------------------------

func TestGenerateAffixedItem_ZeroOrNegativeGoldReturnsPlain(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9150: {ItemId: 9150, Name: "Crash Cuirass", Type: Body, Value: 400, PhysicalMitigation: 10},
	})
	defer cleanup()

	for _, goldPaid := range []int{0, -1, -500} {
		it := GenerateAffixedItem(9150, goldPaid, 7.0, 0.55)
		if it.Affixed {
			t.Errorf("goldPaid=%d: expected Affixed=false", goldPaid)
		}
		if it.Spec != nil {
			t.Errorf("goldPaid=%d: expected Spec=nil, got %+v", goldPaid, it.Spec)
		}
		if len(it.Adjectives) != 0 {
			t.Errorf("goldPaid=%d: expected no adjectives, got %v", goldPaid, it.Adjectives)
		}
	}
}

func TestGenerateAffixedItemForTarget_MonotonicResale(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9151: {ItemId: 9151, Name: "Crash Cuirass", Type: Body, Value: 400, PhysicalMitigation: 10},
	})
	defer cleanup()

	cases := []struct {
		rolledTarget int
		wantValue    int
		wantAffixed  bool
	}{
		{380, 220, false}, // statTarget=400 -> round(400*0.55)=220, zero delta
		{400, 220, false}, // statTarget=400 -> round(400*0.55)=220, zero delta
		{430, 237, true},  // statTarget=430 -> delta=5 pts, round(430*0.55)=237
		{800, 440, true},  // statTarget=800 -> round(800*0.55)=440
		{1500, 825, true}, // statTarget=1500 -> round(1500*0.55)=825
	}

	prevVal := 0
	for _, tc := range cases {
		it := generateAffixedItemForTarget(9151, tc.rolledTarget, 7.0, 0.55)
		gotVal := it.EffectiveValue()
		if gotVal != tc.wantValue {
			t.Errorf("rolledTarget=%d: EffectiveValue() = %d, want %d", tc.rolledTarget, gotVal, tc.wantValue)
		}
		if it.Affixed != tc.wantAffixed {
			t.Errorf("rolledTarget=%d: Affixed = %v, want %v", tc.rolledTarget, it.Affixed, tc.wantAffixed)
		}
		if gotVal < prevVal {
			t.Errorf("non-monotonic resale cliff at rolledTarget=%d: %d < prev %d", tc.rolledTarget, gotVal, prevVal)
		}
		if !tc.wantAffixed && len(it.Adjectives) != 0 {
			t.Errorf("rolledTarget=%d: zero-affix item must have no prefix adjectives, got %v", tc.rolledTarget, it.Adjectives)
		}
		if tc.wantAffixed && len(it.Adjectives) == 0 {
			t.Errorf("rolledTarget=%d: affixed item should carry a prefix adjective", tc.rolledTarget)
		}
		prevVal = gotVal
	}
}

func TestGenerateAffixedItemForTarget_TinyPositiveDeltaNoPhantomAffix(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9152: {ItemId: 9152, Name: "Crash Cuirass", Type: Body, Value: 400, PhysicalMitigation: 10},
	})
	defer cleanup()

	// CalcLootBudget(410, 7.0) = 141 vs CalcLootBudget(400, 7.0) = 140 -> delta = 1 pt (< 3 cheapest affix).
	// CalcLootBudget(415, 7.0) = 142 -> delta = 2 pts (< 3 cheapest affix).
	for _, rolledTarget := range []int{410, 415} {
		delta := CalcValueBudgetDelta(rolledTarget, 400, 7.0)
		if delta <= 0 || delta >= 3 {
			t.Fatalf("test setup broken: CalcValueBudgetDelta(%d, 400, 7.0) = %d, want 1 or 2", rolledTarget, delta)
		}

		// With valueRatio < 1.0: Affixed=false, no prefix, but Spec.Value still applies valueRatio.
		it := generateAffixedItemForTarget(9152, rolledTarget, 7.0, 0.55)
		if it.Affixed {
			t.Errorf("rolledTarget=%d (delta=%d): phantom Affixed=true when no affix could be bought", rolledTarget, delta)
		}
		if len(it.Adjectives) != 0 {
			t.Errorf("rolledTarget=%d: expected zero prefix adjectives, got %v", rolledTarget, it.Adjectives)
		}
		wantResale := int(math.Round(float64(rolledTarget) * 0.55))
		if it.EffectiveValue() != wantResale {
			t.Errorf("rolledTarget=%d: EffectiveValue() = %d, want %d", rolledTarget, it.EffectiveValue(), wantResale)
		}

		// With valueRatio == 1.0: plain item untouched (Spec == nil, Affixed == false).
		plain := generateAffixedItemForTarget(9152, rolledTarget, 7.0, 1.0)
		if plain.Affixed {
			t.Errorf("rolledTarget=%d (ratio 1.0): phantom Affixed=true", rolledTarget)
		}
		if plain.Spec != nil {
			t.Errorf("rolledTarget=%d (ratio 1.0): expected Spec=nil when no affixes applied and ratio=1.0", rolledTarget)
		}
	}
}

func TestGenerateAffixedItemForTarget_ValueRatioClamping(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9153: {ItemId: 9153, Name: "Crash Cuirass", Type: Body, Value: 400, PhysicalMitigation: 10},
	})
	defer cleanup()

	const target = 800
	ratios := []float64{1.0, math.NaN(), 0, -0.5, 1.5, math.Inf(1), math.Inf(-1)}
	for _, r := range ratios {
		it := generateAffixedItemForTarget(9153, target, 7.0, r)
		if !it.Affixed || it.Spec == nil {
			t.Fatalf("ratio=%v: expected Affixed=true and non-nil Spec", r)
		}
		if it.Spec.Value != target {
			t.Errorf("ratio=%v: Spec.Value = %d, want %d (clamped/defaulted to 1.0)", r, it.Spec.Value, target)
		}
	}
}

func TestGenerateAffixedItemForTarget_NoDoubleDipping(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9154: {ItemId: 9154, Name: "High Base Cuirass", Type: Body, Value: 400, PhysicalMitigation: 10},
	})
	defer cleanup()

	baseItem := New(9154)
	baseSpec := baseItem.GetSpec()
	wantBudget := CalcLootBudget(1500, 7.0) - CalcLootBudget(400, 7.0) // 271 - 140 = 131
	if wantBudget != 131 {
		t.Fatalf("expected delta budget 131, got %d", wantBudget)
	}

	for range 50 {
		it := generateAffixedItemForTarget(9154, 1500, 7.0, 0.55)
		if !it.Affixed || it.Spec == nil {
			t.Fatal("expected Affixed=true and non-nil Spec at rolledTarget=1500")
		}
		spent := affixPoints(*it.Spec, baseSpec)
		// Cheapest affix costs 3 pts, so spent must be in [wantBudget-2, wantBudget].
		if spent < wantBudget-2 || spent > wantBudget {
			t.Fatalf("affixPoints spent = %d, want in [%d, %d] (never double-dipped 271)", spent, wantBudget-2, wantBudget)
		}
	}
}

func TestGenerateAffixedItemForTarget_ArenaAndOasisRegression(t *testing.T) {
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		9155: {ItemId: 9155, Name: "Arena Blade", Type: Weapon, Subtype: Slashing, Value: 40, DamageMultiplier: 1.0},
		9156: {ItemId: 9156, Name: "Oasis Vest", Type: Body, Value: 60, PhysicalMitigation: 2},
	})
	defer cleanup()

	cases := []struct {
		name   string
		itemId int
		target int
	}{
		{"Arena 100g", 9155, 100},
		{"Arena 400g", 9155, 400},
		{"Oasis 100g", 9156, 100},
		{"Oasis 600g", 9156, 600},
	}

	validPrefixes := map[string]bool{
		"Keen":       true,
		"Warding":    true,
		"Empowered":  true,
		"Masterwork": true,
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			baseItem := New(tc.itemId)
			baseSpec := baseItem.GetSpec()
			it := generateAffixedItemForTarget(tc.itemId, tc.target, 7.0, 0.55)
			if !it.Affixed || it.Spec == nil {
				t.Fatalf("expected Affixed=true and non-nil Spec")
			}
			if pts := affixPoints(*it.Spec, baseSpec); pts <= 0 {
				t.Errorf("expected positive delta affixPoints, got %d", pts)
			}
			if len(it.Adjectives) == 0 || !validPrefixes[it.Adjectives[len(it.Adjectives)-1]] {
				t.Errorf("expected valid affix prefix in Adjectives, got %v", it.Adjectives)
			}
			wantVal := int(math.Round(float64(tc.target) * 0.55))
			if it.EffectiveValue() != wantVal {
				t.Errorf("EffectiveValue() = %d, want %d (0.55x of %d)", it.EffectiveValue(), wantVal, tc.target)
			}
		})
	}
}

func loadWorldItemSpecForTest(t *testing.T, relPath string) *ItemSpec {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(here), "..", ".."))
	fullPath := filepath.Join(repoRoot, "_datafiles", "world", "dogmud", "items", relPath)
	raw, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatalf("reading %s: %v", fullPath, err)
	}
	var spec ItemSpec
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("unmarshaling %s: %v", fullPath, err)
	}
	return &spec
}

// TestGenerateAffixedItem_CrossTemplate1500gParity verifies CE-2's headline
// user outcome: across N=200 runs, a 1500g Crash Site drop on the real
// re-baselined armor (20091 Hull-Plate Cuirass) and weapon (10047 Warden's
// Lash) templates lands within +/-15% mean total effective stat points
// (base stats above zero + rolled delta affixes) of a 1500g CE-1 craft on
// humble 50g armor (mit 2/0/0) and weapon (DM 0.55) templates.
func TestGenerateAffixedItem_CrossTemplate1500gParity(t *testing.T) {
	crashArmor := loadWorldItemSpecForTest(t, filepath.Join("armor-20000", "body", "20091-hull_plate_cuirass.yaml"))
	crashWeapon := loadWorldItemSpecForTest(t, filepath.Join("weapons-10000", "10047-wardens_lash.yaml"))

	humbleArmor := &ItemSpec{
		ItemId:             9201,
		Name:               "Humble Jerkin",
		Type:               Body,
		Subtype:            Wearable,
		Value:              50,
		PhysicalMitigation: 2,
	}
	humbleWeapon := &ItemSpec{
		ItemId:           9202,
		Name:             "Humble Club",
		Type:             Weapon,
		Subtype:          Bludgeoning,
		Value:            50,
		DamageMultiplier: 0.55,
	}

	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		crashArmor.ItemId:   crashArmor,
		crashWeapon.ItemId:  crashWeapon,
		humbleArmor.ItemId:  humbleArmor,
		humbleWeapon.ItemId: humbleWeapon,
	})
	defer cleanup()

	const (
		runs       = 200
		targetGold = 1500
		scalar     = 7.0
		valueRatio = 0.55
		tolerance  = 0.15
	)
	zeroSpec := ItemSpec{}

	cases := []struct {
		name     string
		crashID  int
		humbleID int
	}{
		{"Armor (20091 Hull-Plate Cuirass vs 50g craft)", crashArmor.ItemId, humbleArmor.ItemId},
		{"Weapon (10047 Warden's Lash vs 50g craft)", crashWeapon.ItemId, humbleWeapon.ItemId},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var crashTotal, craftTotal float64
			for range runs {
				drop := GenerateAffixedItem(tc.crashID, targetGold, scalar, valueRatio)
				crashTotal += float64(affixPoints(drop.GetSpec(), zeroSpec))

				crafted := ApplyValueStats(New(tc.humbleID), targetGold, ValueStatOptions{Scalar: scalar})
				craftTotal += float64(affixPoints(crafted.GetSpec(), zeroSpec))
			}

			crashMean := crashTotal / runs
			craftMean := craftTotal / runs
			diffRatio := math.Abs(crashMean-craftMean) / craftMean
			if diffRatio > tolerance {
				t.Errorf("1500g total-power parity failed: crash mean = %.1f pts, craft mean = %.1f pts (diff = %.1f%%, want <= %.0f%%)",
					crashMean, craftMean, diffRatio*100, tolerance*100)
			}
		})
	}
}

// TestGenerateAffixedItem_CrashSite400gAnd800gScaling verifies that the real
// re-baselined 20091 Hull-Plate Cuirass (400g base) scales smoothly from Crash
// Site's 400g minimum entry (clean baseline + monotonic resale, small positive
// rolls above 400g) through 800g mid-tier runs (~57 delta pts).
func TestGenerateAffixedItem_CrashSite400gAnd800gScaling(t *testing.T) {
	crashArmor := loadWorldItemSpecForTest(t, filepath.Join("armor-20000", "body", "20091-hull_plate_cuirass.yaml"))
	cleanup := SeedItemsForTest(map[int]*ItemSpec{
		crashArmor.ItemId: crashArmor,
	})
	defer cleanup()

	baseItem := New(crashArmor.ItemId)
	baseSpec := baseItem.GetSpec()

	// 400g exact target: clean baseline (zero delta, Affixed=false) with monotonic 0.55x resale (220g).
	at400 := generateAffixedItemForTarget(crashArmor.ItemId, 400, 7.0, 0.55)
	if at400.Affixed {
		t.Errorf("400g exact on 20091: expected Affixed=false (clean baseline), got true")
	}
	if at400.EffectiveValue() != 220 {
		t.Errorf("400g exact on 20091: EffectiveValue() = %d, want 220", at400.EffectiveValue())
	}

	// Small positive roll above 400g (450g): Affixed=true with small positive delta and monotonic resale.
	at450 := generateAffixedItemForTarget(crashArmor.ItemId, 450, 7.0, 0.55)
	if !at450.Affixed || at450.Spec == nil {
		t.Fatalf("450g on 20091: expected Affixed=true with small positive delta")
	}
	if pts := affixPoints(*at450.Spec, baseSpec); pts <= 0 {
		t.Errorf("450g on 20091: expected positive delta points, got %d", pts)
	}
	if at450.EffectiveValue() < at400.EffectiveValue() {
		t.Errorf("non-monotonic resale: 450g value %d < 400g value %d", at450.EffectiveValue(), at400.EffectiveValue())
	}

	// 800g mid-tier target: CalcLootBudget(800, 7.0) - CalcLootBudget(400, 7.0) = 197 - 140 = 57 delta pts.
	const want800Budget = 57
	at800 := generateAffixedItemForTarget(crashArmor.ItemId, 800, 7.0, 0.55)
	if !at800.Affixed || at800.Spec == nil {
		t.Fatalf("800g on 20091: expected Affixed=true and non-nil Spec")
	}
	spent800 := affixPoints(*at800.Spec, baseSpec)
	if spent800 < want800Budget-2 || spent800 > want800Budget {
		t.Errorf("800g on 20091: delta affixPoints = %d, want in [%d, %d] (~57 pts)", spent800, want800Budget-2, want800Budget)
	}
	if at800.EffectiveValue() != 440 {
		t.Errorf("800g on 20091: EffectiveValue() = %d, want 440", at800.EffectiveValue())
	}
}
