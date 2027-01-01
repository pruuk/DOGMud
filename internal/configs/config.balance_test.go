package configs

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v2"
)

func TestBalanceConfig_DefaultPricingBaselineQty(t *testing.T) {
	cfg := &Balance{}
	cfg.Validate()
	if int(cfg.DefaultPricingBaselineQty) != 3 {
		t.Errorf("DefaultPricingBaselineQty default = %d, want 3", int(cfg.DefaultPricingBaselineQty))
	}
}

// Rally and war cry last 25 rounds each: the shipped config.yaml says so, and
// an absent or non-positive key defaults to it (it was a Go literal before).
func TestBalance_ShoutDurationsShipAndDefaultAt25(t *testing.T) {
	cfg := &Balance{}
	cfg.Validate()
	if cfg.RallyDurationRounds != 25 || cfg.WarcryDurationRounds != 25 {
		t.Errorf("defaults: rally %d, warcry %d, want 25 each", cfg.RallyDurationRounds, cfg.WarcryDurationRounds)
	}
	cfg = &Balance{RallyDurationRounds: -3, WarcryDurationRounds: -3}
	cfg.Validate()
	if cfg.RallyDurationRounds != 25 || cfg.WarcryDurationRounds != 25 {
		t.Errorf("negative: rally %d, warcry %d, want 25 each", cfg.RallyDurationRounds, cfg.WarcryDurationRounds)
	}
	data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "config.yaml"))
	if err != nil {
		t.Fatalf("read shipped config: %v", err)
	}
	var shipped Config
	if err := yaml.Unmarshal(data, &shipped); err != nil {
		t.Fatalf("decode shipped config: %v", err)
	}
	if shipped.Balance.RallyDurationRounds != 25 || shipped.Balance.WarcryDurationRounds != 25 {
		t.Errorf("shipped: rally %d, warcry %d, want 25 each", shipped.Balance.RallyDurationRounds, shipped.Balance.WarcryDurationRounds)
	}
}

func TestBalanceConfig_CaravanDefaults(t *testing.T) {
	cfg := &Balance{}
	cfg.Validate()
	if cfg.CaravanDepotDwellRounds != 360 {
		t.Errorf("CaravanDepotDwellRounds default = %d, want 360", cfg.CaravanDepotDwellRounds)
	}
	if len(cfg.CaravanServedZones) == 0 {
		t.Error("CaravanServedZones default should not be empty")
	}
	expected := map[string]bool{"Stillwater": true, "Thornwall City": true}
	for _, z := range cfg.CaravanServedZones {
		if !expected[z] {
			t.Errorf("unexpected zone in default CaravanServedZones: %q", z)
		}
		delete(expected, z)
	}
	if len(expected) > 0 {
		t.Errorf("missing default zones: %v", expected)
	}
}

func TestBalance_BossInterruptDefaults(t *testing.T) {
	cfg := &Balance{}
	cfg.Validate()

	if !cfg.IsBossInterruptItem(30057) {
		t.Error("expected flashbang (30057) to be a configured boss-interrupt item")
	}
	if cfg.IsBossInterruptItem(99999) {
		t.Error("unexpected item id reported as a boss-interrupt item")
	}

	for _, spellId := range []string{"neural-stun", "sensory-overload", "kinetic-shove"} {
		if !cfg.IsBossInterruptSpell(spellId) {
			t.Errorf("expected %q to be a configured boss-interrupt spell", spellId)
		}
	}
	if cfg.IsBossInterruptSpell("fireball") {
		t.Error("unexpected spell id reported as a boss-interrupt spell")
	}
}

func TestBalance_BountyHunterDefaults(t *testing.T) {
	b := &Balance{}
	b.validateMisc()
	if b.BountyHunterGoldThreshold != 500 {
		t.Fatalf("BountyHunterGoldThreshold = %d, want 500", int(b.BountyHunterGoldThreshold))
	}
	if b.BountyHunterBaseStatpool != 250 {
		t.Fatalf("BountyHunterBaseStatpool = %d, want 250", int(b.BountyHunterBaseStatpool))
	}
	if b.BountyHunterStatpoolPerGold != 0.25 {
		t.Fatalf("BountyHunterStatpoolPerGold = %v, want 0.25", float64(b.BountyHunterStatpoolPerGold))
	}
	if b.BountyHunterMinStatpool != 300 || b.BountyHunterMaxStatpool != 500 {
		t.Fatalf("min/max statpool = %d/%d, want 300/500", int(b.BountyHunterMinStatpool), int(b.BountyHunterMaxStatpool))
	}
	if b.BountyHunterRedispatchCooldown != 500 {
		t.Fatalf("BountyHunterRedispatchCooldown = %d, want 500", int(b.BountyHunterRedispatchCooldown))
	}
	if b.BountyHunterGearGoldDivisor != 3 {
		t.Fatalf("BountyHunterGearGoldDivisor = %d, want 3", int(b.BountyHunterGearGoldDivisor))
	}
}

func TestBalance_MobUpgradeDefaults(t *testing.T) {
	b := &Balance{}
	b.validateMisc()
	if int(b.MobUpgradeGoldReserve) != 50 {
		t.Fatalf("MobUpgradeGoldReserve = %d, want 50", int(b.MobUpgradeGoldReserve))
	}
	if float64(b.MobUpgradeMinDelta) != 1.0 {
		t.Fatalf("MobUpgradeMinDelta = %v, want 1.0", float64(b.MobUpgradeMinDelta))
	}
}

func TestBalance_RangedDefaults(t *testing.T) {
	b := &Balance{}
	b.validateCombat()
	if b.RangedShotScale != 1.0 {
		t.Errorf("RangedShotScale default = %v, want 1.0", float64(b.RangedShotScale))
	}
	// The flat ranged shield-bonus knob was deleted by U6b Task 8: a shield
	// now enters the ranged contest as a real block entry, not a score addend.
}

func TestBalance_ActionCostBaseDefaultsRejectMissingAndInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		bad  ConfigFloat
	}{
		{"missing", 0},
		{"negative", -1},
		{"nan", ConfigFloat(math.NaN())},
		{"positive infinity", ConfigFloat(math.Inf(1))},
		{"negative infinity", ConfigFloat(math.Inf(-1))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &Balance{
				ShootBaseStaminaCost:             tt.bad,
				ReloadBaseStaminaCost:            tt.bad,
				SpecialMoveBaseStaminaCost:       tt.bad,
				SneakBaseStaminaCost:             tt.bad,
				RhetoricActionBaseConvictionCost: tt.bad,
				GrappleStaminaCostPerRound:       tt.bad,
			}
			b.validateCombat()

			got := []ConfigFloat{
				b.ShootBaseStaminaCost,
				b.ReloadBaseStaminaCost,
				b.SpecialMoveBaseStaminaCost,
				b.SneakBaseStaminaCost,
				b.RhetoricActionBaseConvictionCost,
				b.GrappleStaminaCostPerRound,
			}
			want := []ConfigFloat{2, 1, 4, 2.5, 4, 2}
			for i := range want {
				if got[i] != want[i] {
					t.Errorf("base %d = %v, want %v", i, float64(got[i]), float64(want[i]))
				}
			}
		})
	}
}

func TestBalance_ShippedActionCostBasesMatchModelEvidence(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "config.yaml"))
	if err != nil {
		t.Fatalf("read shipped config: %v", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		t.Fatalf("decode shipped config: %v", err)
	}

	got := []ConfigFloat{
		cfg.Balance.ShootBaseStaminaCost,
		cfg.Balance.ReloadBaseStaminaCost,
		cfg.Balance.SpecialMoveBaseStaminaCost,
		cfg.Balance.SneakBaseStaminaCost,
		cfg.Balance.RhetoricActionBaseConvictionCost,
		cfg.Balance.GrappleStaminaCostPerRound,
	}
	want := []ConfigFloat{2, 1, 4, 2.5, 4, 2}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("shipped base %d = %v, want %v", i, float64(got[i]), float64(want[i]))
		}
	}
}

func TestBalance_SneakFailCooldownDistinguishesAbsentFromInvalid(t *testing.T) {
	tests := []struct {
		name  string
		input ConfigInt
		want  ConfigInt
	}{
		{"absent remains effective zero", 0, 0},
		{"negative uses historical fallback", -1, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := &Balance{SneakFailCooldown: tt.input}
			b.validateCombat()
			if b.SneakFailCooldown != tt.want {
				t.Fatalf("SneakFailCooldown = %d, want %d", int(b.SneakFailCooldown), int(tt.want))
			}
		})
	}
}

func TestBalanceConfig_ForagerDefaults(t *testing.T) {
	cfg := &Balance{}
	cfg.Validate()

	cases := []struct {
		name string
		got  any
		want any
	}{
		{"FernwayPickupDwellRounds", cfg.FernwayPickupDwellRounds, ConfigInt(6)},
		{"ForagerCarryThresholdPct", cfg.ForagerCarryThresholdPct, ConfigFloat(0.75)},
		{"ForagerHPRecallThresholdPct", cfg.ForagerHPRecallThresholdPct, ConfigFloat(0.50)},
		{"ForagerHealPotionThresholdPct", cfg.ForagerHealPotionThresholdPct, ConfigFloat(0.75)},
		{"ForagerWaitTimeoutRounds", cfg.ForagerWaitTimeoutRounds, ConfigInt(150)},
		{"ForagerRestCarryThreshold", cfg.ForagerRestCarryThreshold, ConfigFloat(0.5)},
		{"ForagerLockboxCapacity", cfg.ForagerLockboxCapacity, ConfigInt(500)},
		{"ChestBackpressureResumePct", cfg.ChestBackpressureResumePct, ConfigFloat(0.9)},
		{"ForagerStuckThresholdRounds", cfg.ForagerStuckThresholdRounds, ConfigInt(600)},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s default = %v, want %v", c.name, c.got, c.want)
		}
	}
}

// ProgressionChanceFloor is a SAFETY default, so its validator uses `<= 0`:
// a config that omits the key, or sets it to 0, gets the default back. The
// `< 0` idiom used by the deliberate off-switches (CritProgressionBonus,
// ObservedCritProgressionBonus) would leave an omitted key at zero, which is
// precisely the failure this knob exists to prevent — a chance that can reach
// zero and seal a stat forever.
func TestProgressionChanceFloor_AbsentOrZeroGetsTheDefault(t *testing.T) {
	for _, in := range []float64{0, -1, -0.5} {
		cfg := &Balance{ProgressionChanceFloor: ConfigFloat(in)}
		cfg.Validate()
		if float64(cfg.ProgressionChanceFloor) != 1e-5 {
			t.Errorf("ProgressionChanceFloor %v validated to %v, want 1e-05",
				in, float64(cfg.ProgressionChanceFloor))
		}
	}
}

func TestProgressionChanceFloor_ExplicitValueSurvives(t *testing.T) {
	cfg := &Balance{ProgressionChanceFloor: ConfigFloat(2e-4)}
	cfg.Validate()
	if float64(cfg.ProgressionChanceFloor) != 2e-4 {
		t.Errorf("an explicit floor was overwritten: got %v, want 0.0002",
			float64(cfg.ProgressionChanceFloor))
	}
}

func TestCE3GatheringAndRefiningKnobs_PresentInShippedConfig(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "config.yaml"))
	if err != nil {
		t.Fatalf("read shipped config.yaml: %v", err)
	}
	balMap := shippedBalanceYAMLMap(t, data)

	rawExpected := []struct {
		key  string
		want float64
	}{
		{"GatherPoorMarginThreshold", 0.25},
		{"GatherFineMarginThreshold", 0.85},
		{"RefineInputQualityNudge", 0.35},
		{"RefineBaseDifficulty", 100},
		{"RefineTierDifficultyStep", 20},
	}
	for _, tc := range rawExpected {
		rawVal, exists := balMap[tc.key]
		if !exists {
			t.Errorf("_datafiles/config.yaml Balance section is missing required CE-3 knob %s", tc.key)
			continue
		}
		got, ok := rawYAMLFloat(rawVal)
		if !ok || got != tc.want {
			t.Errorf("_datafiles/config.yaml Balance.%s = %v, want %v", tc.key, rawVal, tc.want)
		}
	}

	var shipped Config
	if err := yaml.Unmarshal(data, &shipped); err != nil {
		t.Fatalf("decode shipped config.yaml: %v", err)
	}
	if float64(shipped.Balance.GatherPoorMarginThreshold) != 0.25 {
		t.Errorf("shipped GatherPoorMarginThreshold = %v, want 0.25", shipped.Balance.GatherPoorMarginThreshold)
	}
	if float64(shipped.Balance.GatherFineMarginThreshold) != 0.85 {
		t.Errorf("shipped GatherFineMarginThreshold = %v, want 0.85", shipped.Balance.GatherFineMarginThreshold)
	}
	if float64(shipped.Balance.RefineInputQualityNudge) != 0.35 {
		t.Errorf("shipped RefineInputQualityNudge = %v, want 0.35", shipped.Balance.RefineInputQualityNudge)
	}
	if int(shipped.Balance.RefineBaseDifficulty) != 100 {
		t.Errorf("shipped RefineBaseDifficulty = %d, want 100", shipped.Balance.RefineBaseDifficulty)
	}
	if int(shipped.Balance.RefineTierDifficultyStep) != 20 {
		t.Errorf("shipped RefineTierDifficultyStep = %d, want 20", shipped.Balance.RefineTierDifficultyStep)
	}
}

func TestCE3GatheringAndRefiningKnobs_DefaultsAndValidation(t *testing.T) {
	t.Run("absent keys load defaults", func(t *testing.T) {
		cfg, err := loadConfig([]byte("Balance: {}\n"))
		if err != nil {
			t.Fatalf("loadConfig empty balance: %v", err)
		}
		cfg.Validate()
		if float64(cfg.Balance.GatherPoorMarginThreshold) != 0.25 {
			t.Errorf("GatherPoorMarginThreshold default = %v, want 0.25", cfg.Balance.GatherPoorMarginThreshold)
		}
		if float64(cfg.Balance.GatherFineMarginThreshold) != 0.85 {
			t.Errorf("GatherFineMarginThreshold default = %v, want 0.85", cfg.Balance.GatherFineMarginThreshold)
		}
		if float64(cfg.Balance.RefineInputQualityNudge) != 0.35 {
			t.Errorf("RefineInputQualityNudge default = %v, want 0.35", cfg.Balance.RefineInputQualityNudge)
		}
		if int(cfg.Balance.RefineBaseDifficulty) != 100 {
			t.Errorf("RefineBaseDifficulty default = %d, want 100", cfg.Balance.RefineBaseDifficulty)
		}
		if int(cfg.Balance.RefineTierDifficultyStep) != 20 {
			t.Errorf("RefineTierDifficultyStep default = %d, want 20", cfg.Balance.RefineTierDifficultyStep)
		}
	})

	t.Run("GatherPoorMarginThreshold rejects non-positive and non-finite", func(t *testing.T) {
		for _, bad := range []float64{0, -0.25, math.NaN(), math.Inf(1), math.Inf(-1)} {
			b := &Balance{
				GatherPoorMarginThreshold: ConfigFloat(bad),
				GatherFineMarginThreshold: 0.85,
			}
			b.Validate()
			if float64(b.GatherPoorMarginThreshold) != 0.25 || float64(b.GatherFineMarginThreshold) != 0.85 {
				t.Errorf("poor=%v => (%v, %v), want (0.25, 0.85)", bad, b.GatherPoorMarginThreshold, b.GatherFineMarginThreshold)
			}
		}
	})

	t.Run("GatherFineMarginThreshold rejects <= GatherPoorMarginThreshold", func(t *testing.T) {
		cases := []struct {
			name string
			poor float64
			fine float64
		}{
			{"poor_above_fine_0_90_vs_0_85", 0.90, 0.85},
			{"equal_thresholds", 0.50, 0.50},
			{"fine_zero", 0.25, 0},
			{"fine_negative", 0.25, -0.5},
			{"fine_nan", 0.25, math.NaN()},
			{"fine_inf", 0.25, math.Inf(1)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				b := &Balance{
					GatherPoorMarginThreshold: ConfigFloat(tc.poor),
					GatherFineMarginThreshold: ConfigFloat(tc.fine),
				}
				b.Validate()
				if float64(b.GatherPoorMarginThreshold) != 0.25 || float64(b.GatherFineMarginThreshold) != 0.85 {
					t.Errorf("(%v, %v) => (%v, %v), want (0.25, 0.85)",
						tc.poor, tc.fine, b.GatherPoorMarginThreshold, b.GatherFineMarginThreshold)
				}
			})
		}
	})

	t.Run("valid custom gather thresholds survive", func(t *testing.T) {
		b := &Balance{
			GatherPoorMarginThreshold: 0.30,
			GatherFineMarginThreshold: 0.95,
		}
		b.Validate()
		if float64(b.GatherPoorMarginThreshold) != 0.30 || float64(b.GatherFineMarginThreshold) != 0.95 {
			t.Errorf("valid thresholds overwritten: (%v, %v)", b.GatherPoorMarginThreshold, b.GatherFineMarginThreshold)
		}
	})

	t.Run("RefineInputQualityNudge rejects < 0 or > 2.0 and preserves [0, 2.0]", func(t *testing.T) {
		for _, bad := range []float64{-0.01, -1.0, 2.01, 5.0, math.NaN(), math.Inf(1), math.Inf(-1)} {
			b := &Balance{RefineInputQualityNudge: ConfigFloat(bad)}
			b.Validate()
			if float64(b.RefineInputQualityNudge) != 0.35 {
				t.Errorf("nudge=%v => %v, want 0.35", bad, b.RefineInputQualityNudge)
			}
		}
		for _, good := range []float64{0, 0.5, 2.0} {
			b := &Balance{RefineInputQualityNudge: ConfigFloat(good)}
			b.Validate()
			if float64(b.RefineInputQualityNudge) != good {
				t.Errorf("valid nudge=%v overwritten to %v", good, b.RefineInputQualityNudge)
			}
		}
	})

	t.Run("RefineBaseDifficulty rejects <= 0 and preserves positive", func(t *testing.T) {
		for _, bad := range []ConfigInt{0, -1, -100} {
			b := &Balance{RefineBaseDifficulty: bad}
			b.Validate()
			if int(b.RefineBaseDifficulty) != 100 {
				t.Errorf("RefineBaseDifficulty=%d => %d, want 100", bad, b.RefineBaseDifficulty)
			}
		}
		b := &Balance{RefineBaseDifficulty: 120}
		b.Validate()
		if int(b.RefineBaseDifficulty) != 120 {
			t.Errorf("valid RefineBaseDifficulty=120 overwritten to %d", b.RefineBaseDifficulty)
		}
	})

	t.Run("RefineTierDifficultyStep rejects <= 0 and preserves positive", func(t *testing.T) {
		for _, bad := range []ConfigInt{0, -1, -20} {
			b := &Balance{RefineTierDifficultyStep: bad}
			b.Validate()
			if int(b.RefineTierDifficultyStep) != 20 {
				t.Errorf("RefineTierDifficultyStep=%d => %d, want 20", bad, b.RefineTierDifficultyStep)
			}
		}
		b := &Balance{RefineTierDifficultyStep: 25}
		b.Validate()
		if int(b.RefineTierDifficultyStep) != 25 {
			t.Errorf("valid RefineTierDifficultyStep=25 overwritten to %d", b.RefineTierDifficultyStep)
		}
	})
}

func TestCE4SalvageMaterialChances_PresentInShippedConfig(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "config.yaml"))
	if err != nil {
		t.Fatalf("read shipped config.yaml: %v", err)
	}
	balMap := shippedBalanceYAMLMap(t, data)

	rawExpected := []struct {
		key  string
		want float64
	}{
		{"SalvageMaterialRetainChance", 0.50},
		{"SalvageMaterialDowngradeChance", 0.25},
		{"SalvageMaterialBrickChance", 0.25},
	}
	for _, tc := range rawExpected {
		rawVal, exists := balMap[tc.key]
		if !exists {
			t.Errorf("_datafiles/config.yaml Balance section is missing required CE-4 knob %s", tc.key)
			continue
		}
		got, ok := rawYAMLFloat(rawVal)
		if !ok || got != tc.want {
			t.Errorf("_datafiles/config.yaml Balance.%s = %v, want %v", tc.key, rawVal, tc.want)
		}
	}

	shipped, err := loadConfig(data)
	if err != nil {
		t.Fatalf("decode shipped config.yaml: %v", err)
	}
	if float64(shipped.Balance.SalvageMaterialRetainChance) != 0.50 {
		t.Errorf("shipped SalvageMaterialRetainChance = %v, want 0.50", shipped.Balance.SalvageMaterialRetainChance)
	}
	if float64(shipped.Balance.SalvageMaterialDowngradeChance) != 0.25 {
		t.Errorf("shipped SalvageMaterialDowngradeChance = %v, want 0.25", shipped.Balance.SalvageMaterialDowngradeChance)
	}
	if float64(shipped.Balance.SalvageMaterialBrickChance) != 0.25 {
		t.Errorf("shipped SalvageMaterialBrickChance = %v, want 0.25", shipped.Balance.SalvageMaterialBrickChance)
	}
	if bool(shipped.Logging.LogToFile) {
		t.Errorf("shipped Logging.LogToFile = true, want false")
	}
	if err := ValidateSalvageMaterialChances(
		float64(shipped.Balance.SalvageMaterialRetainChance),
		float64(shipped.Balance.SalvageMaterialDowngradeChance),
		float64(shipped.Balance.SalvageMaterialBrickChance),
	); err != nil {
		t.Errorf("shipped salvage material chances failed validation: %v", err)
	}
}

func TestCE4SalvageMaterialChances_DefaultsAndValidation(t *testing.T) {
	t.Run("all 3 unset sentinels default to 0.50 / 0.25 / 0.25", func(t *testing.T) {
		cfg, err := loadConfig([]byte("Balance: {}\n"))
		if err != nil {
			t.Fatalf("loadConfig empty balance: %v", err)
		}
		if float64(cfg.Balance.SalvageMaterialRetainChance) != -1 ||
			float64(cfg.Balance.SalvageMaterialDowngradeChance) != -1 ||
			float64(cfg.Balance.SalvageMaterialBrickChance) != -1 {
			t.Fatalf("expected -1 sentinels before Validate(), got (%v, %v, %v)",
				cfg.Balance.SalvageMaterialRetainChance,
				cfg.Balance.SalvageMaterialDowngradeChance,
				cfg.Balance.SalvageMaterialBrickChance)
		}
		cfg.Validate()
		if float64(cfg.Balance.SalvageMaterialRetainChance) != 0.50 ||
			float64(cfg.Balance.SalvageMaterialDowngradeChance) != 0.25 ||
			float64(cfg.Balance.SalvageMaterialBrickChance) != 0.25 {
			t.Errorf("defaults = (%v, %v, %v), want (0.50, 0.25, 0.25)",
				cfg.Balance.SalvageMaterialRetainChance,
				cfg.Balance.SalvageMaterialDowngradeChance,
				cfg.Balance.SalvageMaterialBrickChance)
		}
	})

	t.Run("legal explicit-zero triples survive loadConfig and Validate", func(t *testing.T) {
		cases := []struct {
			name      string
			yamlDoc   string
			retain    float64
			downgrade float64
			brick     float64
		}{
			{
				name: "1.0 / 0.0 / 0.0",
				yamlDoc: "Balance:\n" +
					"  SalvageMaterialRetainChance: 1.0\n" +
					"  SalvageMaterialDowngradeChance: 0.0\n" +
					"  SalvageMaterialBrickChance: 0.0\n",
				retain: 1.0, downgrade: 0.0, brick: 0.0,
			},
			{
				name: "0.50 / 0.50 / 0.0",
				yamlDoc: "Balance:\n" +
					"  SalvageMaterialRetainChance: 0.50\n" +
					"  SalvageMaterialDowngradeChance: 0.50\n" +
					"  SalvageMaterialBrickChance: 0.0\n",
				retain: 0.50, downgrade: 0.50, brick: 0.0,
			},
			{
				name: "0.0 / 0.0 / 1.0",
				yamlDoc: "Balance:\n" +
					"  SalvageMaterialRetainChance: 0.0\n" +
					"  SalvageMaterialDowngradeChance: 0.0\n" +
					"  SalvageMaterialBrickChance: 1.0\n",
				retain: 0.0, downgrade: 0.0, brick: 1.0,
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if err := ValidateSalvageMaterialChances(tc.retain, tc.downgrade, tc.brick); err != nil {
					t.Errorf("ValidateSalvageMaterialChances(%v, %v, %v) = %v, want nil",
						tc.retain, tc.downgrade, tc.brick, err)
				}
				cfg, err := loadConfig([]byte(tc.yamlDoc))
				if err != nil {
					t.Fatalf("loadConfig: %v", err)
				}
				cfg.Validate()
				if float64(cfg.Balance.SalvageMaterialRetainChance) != tc.retain ||
					float64(cfg.Balance.SalvageMaterialDowngradeChance) != tc.downgrade ||
					float64(cfg.Balance.SalvageMaterialBrickChance) != tc.brick {
					t.Errorf("got (%v, %v, %v), want (%v, %v, %v)",
						cfg.Balance.SalvageMaterialRetainChance,
						cfg.Balance.SalvageMaterialDowngradeChance,
						cfg.Balance.SalvageMaterialBrickChance,
						tc.retain, tc.downgrade, tc.brick)
				}
			})
		}
	})

	t.Run("invalid triples are rejected and reset to defaults", func(t *testing.T) {
		cases := []struct {
			name      string
			retain    float64
			downgrade float64
			brick     float64
		}{
			{"negative_retain", -0.1, 0.6, 0.5},
			{"negative_downgrade", 0.6, -0.1, 0.5},
			{"negative_brick", 0.6, 0.5, -0.1},
			{"nan_retain", math.NaN(), 0.5, 0.5},
			{"nan_downgrade", 0.5, math.NaN(), 0.5},
			{"nan_brick", 0.5, 0.5, math.NaN()},
			{"pos_inf", math.Inf(1), 0.0, 0.0},
			{"neg_inf", math.Inf(-1), 0.5, 0.5},
			{"partial_unset_sentinels", 0.50, -1, -1},
			{"sum_over_1_0", 0.50, 0.30, 0.30},
			{"sum_under_1_0", 0.40, 0.25, 0.25},
			{"all_zero", 0.0, 0.0, 0.0},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if err := ValidateSalvageMaterialChances(tc.retain, tc.downgrade, tc.brick); err == nil {
					t.Errorf("ValidateSalvageMaterialChances(%v, %v, %v) = nil, want error",
						tc.retain, tc.downgrade, tc.brick)
				}
				b := &Balance{
					SalvageMaterialRetainChance:    ConfigFloat(tc.retain),
					SalvageMaterialDowngradeChance: ConfigFloat(tc.downgrade),
					SalvageMaterialBrickChance:     ConfigFloat(tc.brick),
				}
				b.Validate()
				if float64(b.SalvageMaterialRetainChance) != 0.50 ||
					float64(b.SalvageMaterialDowngradeChance) != 0.25 ||
					float64(b.SalvageMaterialBrickChance) != 0.25 {
					t.Errorf("invalid (%v, %v, %v) => (%v, %v, %v), want (0.50, 0.25, 0.25)",
						tc.retain, tc.downgrade, tc.brick,
						b.SalvageMaterialRetainChance,
						b.SalvageMaterialDowngradeChance,
						b.SalvageMaterialBrickChance)
				}
			})
		}
	})

	t.Run("7-decimal thirds within 1e-6 tolerance are accepted", func(t *testing.T) {
		if err := ValidateSalvageMaterialChances(0.3333333, 0.3333333, 0.3333333); err != nil {
			t.Fatalf("expected 0.3333333*3 (delta 1e-7) to pass within 1e-6 tolerance, got %v", err)
		}
		if err := ValidateSalvageMaterialChances(0.33333, 0.33333, 0.33333); err == nil {
			t.Fatalf("expected 0.33333*3 (delta 1e-5) to fail 1e-6 tolerance")
		}
	})

	t.Run("partial YAML unset resets to defaults", func(t *testing.T) {
		cfg, err := loadConfig([]byte("Balance:\n  SalvageMaterialRetainChance: 0.50\n"))
		if err != nil {
			t.Fatalf("loadConfig: %v", err)
		}
		cfg.Validate()
		if float64(cfg.Balance.SalvageMaterialRetainChance) != 0.50 ||
			float64(cfg.Balance.SalvageMaterialDowngradeChance) != 0.25 ||
			float64(cfg.Balance.SalvageMaterialBrickChance) != 0.25 {
			t.Errorf("partial unset => (%v, %v, %v), want (0.50, 0.25, 0.25)",
				cfg.Balance.SalvageMaterialRetainChance,
				cfg.Balance.SalvageMaterialDowngradeChance,
				cfg.Balance.SalvageMaterialBrickChance)
		}
	})
}

func TestCE5GearColorThresholds_PresentInShippedConfig(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "config.yaml"))
	if err != nil {
		t.Fatalf("read shipped config.yaml: %v", err)
	}
	balMap := shippedBalanceYAMLMap(t, data)

	rawExpected := []struct {
		key  string
		want float64
	}{
		{"GearColorCommonMin", 25},
		{"GearColorGoodMin", 100},
		{"GearColorRareMin", 300},
		{"GearColorEpicMin", 750},
		{"GearColorLegendaryMin", 2000},
	}
	for _, tc := range rawExpected {
		rawVal, exists := balMap[tc.key]
		if !exists {
			t.Errorf("_datafiles/config.yaml Balance section is missing required CE-5 knob %s", tc.key)
			continue
		}
		got, ok := rawYAMLFloat(rawVal)
		if !ok || got != tc.want {
			t.Errorf("_datafiles/config.yaml Balance.%s = %v, want %v", tc.key, rawVal, tc.want)
		}
	}

	shipped, err := loadConfig(data)
	if err != nil {
		t.Fatalf("decode shipped config.yaml: %v", err)
	}
	if int(shipped.Balance.GearColorCommonMin) != 25 ||
		int(shipped.Balance.GearColorGoodMin) != 100 ||
		int(shipped.Balance.GearColorRareMin) != 300 ||
		int(shipped.Balance.GearColorEpicMin) != 750 ||
		int(shipped.Balance.GearColorLegendaryMin) != 2000 {
		t.Errorf("shipped GearColor*Min = (%d, %d, %d, %d, %d), want (25, 100, 300, 750, 2000)",
			shipped.Balance.GearColorCommonMin,
			shipped.Balance.GearColorGoodMin,
			shipped.Balance.GearColorRareMin,
			shipped.Balance.GearColorEpicMin,
			shipped.Balance.GearColorLegendaryMin)
	}
	if bool(shipped.Logging.LogToFile) {
		t.Errorf("shipped Logging.LogToFile = true, want false")
	}
}

func TestCE5GearColorThresholds_DefaultsAndValidation(t *testing.T) {
	t.Run("unset or zero defaults to 25 / 100 / 300 / 750 / 2000", func(t *testing.T) {
		cfg, err := loadConfig([]byte("Balance: {}\n"))
		if err != nil {
			t.Fatalf("loadConfig empty balance: %v", err)
		}
		cfg.Validate()
		if int(cfg.Balance.GearColorCommonMin) != 25 ||
			int(cfg.Balance.GearColorGoodMin) != 100 ||
			int(cfg.Balance.GearColorRareMin) != 300 ||
			int(cfg.Balance.GearColorEpicMin) != 750 ||
			int(cfg.Balance.GearColorLegendaryMin) != 2000 {
			t.Errorf("defaults = (%d, %d, %d, %d, %d), want (25, 100, 300, 750, 2000)",
				cfg.Balance.GearColorCommonMin,
				cfg.Balance.GearColorGoodMin,
				cfg.Balance.GearColorRareMin,
				cfg.Balance.GearColorEpicMin,
				cfg.Balance.GearColorLegendaryMin)
		}
	})

	t.Run("invalid non-ascending, zero, or negative sequences reset to defaults", func(t *testing.T) {
		cases := []struct {
			name                               string
			common, good, rare, epic, legendry ConfigInt
		}{
			{"zero_common", 0, 100, 300, 750, 2000},
			{"negative_common", -10, 100, 300, 750, 2000},
			{"negative_all", -5, -4, -3, -2, -1},
			{"equal_common_good", 100, 100, 300, 750, 2000},
			{"inverted_good_rare", 25, 300, 100, 750, 2000},
			{"equal_rare_epic", 25, 100, 300, 300, 2000},
			{"inverted_epic_legendary", 25, 100, 300, 2500, 2000},
			{"partial_unset", 25, 100, 0, 750, 2000},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				b := &Balance{
					GearColorCommonMin:    tc.common,
					GearColorGoodMin:      tc.good,
					GearColorRareMin:      tc.rare,
					GearColorEpicMin:      tc.epic,
					GearColorLegendaryMin: tc.legendry,
				}
				b.Validate()
				if int(b.GearColorCommonMin) != 25 ||
					int(b.GearColorGoodMin) != 100 ||
					int(b.GearColorRareMin) != 300 ||
					int(b.GearColorEpicMin) != 750 ||
					int(b.GearColorLegendaryMin) != 2000 {
					t.Errorf("invalid (%d, %d, %d, %d, %d) => (%d, %d, %d, %d, %d), want (25, 100, 300, 750, 2000)",
						tc.common, tc.good, tc.rare, tc.epic, tc.legendry,
						b.GearColorCommonMin, b.GearColorGoodMin, b.GearColorRareMin, b.GearColorEpicMin, b.GearColorLegendaryMin)
				}
			})
		}
	})

	t.Run("valid custom ascending thresholds survive Validate", func(t *testing.T) {
		b := &Balance{
			GearColorCommonMin:    10,
			GearColorGoodMin:      50,
			GearColorRareMin:      200,
			GearColorEpicMin:      500,
			GearColorLegendaryMin: 1500,
		}
		b.Validate()
		if int(b.GearColorCommonMin) != 10 ||
			int(b.GearColorGoodMin) != 50 ||
			int(b.GearColorRareMin) != 200 ||
			int(b.GearColorEpicMin) != 500 ||
			int(b.GearColorLegendaryMin) != 1500 {
			t.Errorf("valid custom thresholds overwritten: (%d, %d, %d, %d, %d), want (10, 50, 200, 500, 1500)",
				b.GearColorCommonMin, b.GearColorGoodMin, b.GearColorRareMin, b.GearColorEpicMin, b.GearColorLegendaryMin)
		}
	})
}

func TestBalance_ZoneGatheringDefaultsAndValidation(t *testing.T) {
	t.Run("zero-value defaults", func(t *testing.T) {
		b := &Balance{}
		b.Validate()
		if b.GatherTierRarityBase != 3.0 {
			t.Errorf("GatherTierRarityBase default = %v, want 3.0", b.GatherTierRarityBase)
		}
		if b.GatherSharedMaterialWeight != 2.0 {
			t.Errorf("GatherSharedMaterialWeight default = %v, want 2.0", b.GatherSharedMaterialWeight)
		}
		if b.GatherSpecificMaterialWeight != 1.0 {
			t.Errorf("GatherSpecificMaterialWeight default = %v, want 1.0", b.GatherSpecificMaterialWeight)
		}
	})

	t.Run("invalid values reset to defaults", func(t *testing.T) {
		badValues := []struct {
			name string
			val  ConfigFloat
		}{
			{"zero", 0},
			{"negative", -5},
			{"nan", ConfigFloat(math.NaN())},
			{"pos_inf", ConfigFloat(math.Inf(1))},
			{"neg_inf", ConfigFloat(math.Inf(-1))},
		}
		for _, tc := range badValues {
			t.Run(tc.name, func(t *testing.T) {
				b := &Balance{
					GatherTierRarityBase:         tc.val,
					GatherSharedMaterialWeight:   tc.val,
					GatherSpecificMaterialWeight: tc.val,
				}
				b.Validate()
				if b.GatherTierRarityBase != 3.0 {
					t.Errorf("GatherTierRarityBase(%s) = %v, want 3.0", tc.name, b.GatherTierRarityBase)
				}
				if b.GatherSharedMaterialWeight != 2.0 {
					t.Errorf("GatherSharedMaterialWeight(%s) = %v, want 2.0", tc.name, b.GatherSharedMaterialWeight)
				}
				if b.GatherSpecificMaterialWeight != 1.0 {
					t.Errorf("GatherSpecificMaterialWeight(%s) = %v, want 1.0", tc.name, b.GatherSpecificMaterialWeight)
				}
			})
		}

		// GatherTierRarityBase == 1.0 is also invalid (must be strictly > 1.0).
		b := &Balance{GatherTierRarityBase: 1.0}
		b.Validate()
		if b.GatherTierRarityBase != 3.0 {
			t.Errorf("GatherTierRarityBase(1.0) = %v, want 3.0", b.GatherTierRarityBase)
		}
	})

	t.Run("upper clamps", func(t *testing.T) {
		b := &Balance{
			GatherTierRarityBase:         50.0,
			GatherSharedMaterialWeight:   5000.0,
			GatherSpecificMaterialWeight: 1000.5,
		}
		b.Validate()
		if b.GatherTierRarityBase != 20.0 {
			t.Errorf("GatherTierRarityBase(50.0) = %v, want 20.0", b.GatherTierRarityBase)
		}
		if b.GatherSharedMaterialWeight != 1000.0 {
			t.Errorf("GatherSharedMaterialWeight(5000.0) = %v, want 1000.0", b.GatherSharedMaterialWeight)
		}
		if b.GatherSpecificMaterialWeight != 1000.0 {
			t.Errorf("GatherSpecificMaterialWeight(1000.5) = %v, want 1000.0", b.GatherSpecificMaterialWeight)
		}
	})

	t.Run("valid custom values survive Validate", func(t *testing.T) {
		b := &Balance{
			GatherTierRarityBase:         4.5,
			GatherSharedMaterialWeight:   3.5,
			GatherSpecificMaterialWeight: 0.5,
		}
		b.Validate()
		if b.GatherTierRarityBase != 4.5 || b.GatherSharedMaterialWeight != 3.5 || b.GatherSpecificMaterialWeight != 0.5 {
			t.Errorf("valid custom values overwritten: (%v, %v, %v)",
				b.GatherTierRarityBase, b.GatherSharedMaterialWeight, b.GatherSpecificMaterialWeight)
		}
	})

	t.Run("shipped config.yaml declares all three knobs", func(t *testing.T) {
		data, err := os.ReadFile(filepath.Join("..", "..", "_datafiles", "config.yaml"))
		if err != nil {
			t.Fatalf("read shipped config.yaml: %v", err)
		}
		balMap := shippedBalanceYAMLMap(t, data)

		rawExpected := []struct {
			key  string
			want float64
		}{
			{"GatherTierRarityBase", 3.0},
			{"GatherSharedMaterialWeight", 2.0},
			{"GatherSpecificMaterialWeight", 1.0},
		}
		for _, tc := range rawExpected {
			rawVal, exists := balMap[tc.key]
			if !exists {
				t.Errorf("_datafiles/config.yaml Balance section is missing required CE-M1 knob %s", tc.key)
				continue
			}
			got, ok := rawYAMLFloat(rawVal)
			if !ok || got != tc.want {
				t.Errorf("_datafiles/config.yaml Balance.%s = %v, want %v", tc.key, rawVal, tc.want)
			}
		}

		shipped, err := loadConfig(data)
		if err != nil {
			t.Fatalf("decode shipped config.yaml: %v", err)
		}
		if shipped.Balance.GatherTierRarityBase != 3.0 ||
			shipped.Balance.GatherSharedMaterialWeight != 2.0 ||
			shipped.Balance.GatherSpecificMaterialWeight != 1.0 {
			t.Errorf("shipped Gather* = (%v, %v, %v), want (3.0, 2.0, 1.0)",
				shipped.Balance.GatherTierRarityBase,
				shipped.Balance.GatherSharedMaterialWeight,
				shipped.Balance.GatherSpecificMaterialWeight)
		}
		if bool(shipped.Logging.LogToFile) {
			t.Errorf("shipped Logging.LogToFile = true, want false")
		}
	})
}
