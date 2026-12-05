package configs

import "testing"

type castDisruptionRow struct {
	name string
	got  *ConfigInt
	want ConfigInt
}

// castDisruptionTable pairs each cast-disruption knob with its shipped default
// (plan 3e, owner rulings E9 and E10, 2026-12-05).
func castDisruptionTable(b *Balance) []castDisruptionRow {
	return []castDisruptionRow{
		{"CastDisruptionSitting", &b.CastDisruptionSitting, 9},
		{"CastDisruptionProne", &b.CastDisruptionProne, 30},
		{"CastDisruptionSupine", &b.CastDisruptionSupine, 25},
		{"CastDisruptionClinch", &b.CastDisruptionClinch, 40},
		{"CastDisruptionBackStandingHolding", &b.CastDisruptionBackStandingHolding, 35},
		{"CastDisruptionBackStandingHeld", &b.CastDisruptionBackStandingHeld, 50},
		{"CastDisruptionMountHolding", &b.CastDisruptionMountHolding, 35},
		{"CastDisruptionMountHeld", &b.CastDisruptionMountHeld, 60},
		{"CastDisruptionSideControlHolding", &b.CastDisruptionSideControlHolding, 30},
		{"CastDisruptionSideControlHeld", &b.CastDisruptionSideControlHeld, 55},
		{"CastDisruptionKneeOnBellyHolding", &b.CastDisruptionKneeOnBellyHolding, 30},
		{"CastDisruptionKneeOnBellyHeld", &b.CastDisruptionKneeOnBellyHeld, 50},
		{"CastDisruptionNorthSouthHolding", &b.CastDisruptionNorthSouthHolding, 30},
		{"CastDisruptionNorthSouthHeld", &b.CastDisruptionNorthSouthHeld, 45},
		{"CastDisruptionCrucifixHolding", &b.CastDisruptionCrucifixHolding, 35},
		{"CastDisruptionCrucifixHeld", &b.CastDisruptionCrucifixHeld, 70},
		{"CastDisruptionBackGroundHolding", &b.CastDisruptionBackGroundHolding, 35},
		{"CastDisruptionBackGroundHeld", &b.CastDisruptionBackGroundHeld, 65},
		{"CastDisruptionHalfGuardHolding", &b.CastDisruptionHalfGuardHolding, 30},
		{"CastDisruptionHalfGuardHeld", &b.CastDisruptionHalfGuardHeld, 40},
		{"CastDisruptionGuardHolding", &b.CastDisruptionGuardHolding, 25},
		{"CastDisruptionGuardHeld", &b.CastDisruptionGuardHeld, 40},
		{"CastDisruptionTurtleHolding", &b.CastDisruptionTurtleHolding, 35},
		{"CastDisruptionTurtleHeld", &b.CastDisruptionTurtleHeld, 45},
	}
}

func TestCastDisruptionDefaults(t *testing.T) {
	b := Balance{}
	b.Validate()
	rows := castDisruptionTable(&b)
	if len(rows) != 24 {
		t.Fatalf("table has %d rows, want 24", len(rows))
	}
	for _, r := range rows {
		if *r.got != r.want {
			t.Errorf("%s default = %d, want %d", r.name, *r.got, r.want)
		}
	}
}

// Zero is not allowed: a deleted key must never turn a roll off.
func TestCastDisruptionZeroAndNegativeRevertToDefault(t *testing.T) {
	for _, bad := range []ConfigInt{0, -5} {
		b := Balance{}
		for _, r := range castDisruptionTable(&b) {
			*r.got = bad
		}
		b.Validate()
		for _, r := range castDisruptionTable(&b) {
			if *r.got != r.want {
				t.Errorf("%s set to %d = %d after Validate, want default %d", r.name, bad, *r.got, r.want)
			}
		}
	}
}

func TestCastDisruptionKeepsAnOverride(t *testing.T) {
	b := Balance{CastDisruptionSitting: 12}
	b.Validate()
	if b.CastDisruptionSitting != 12 {
		t.Errorf("CastDisruptionSitting = %d, want the configured 12", b.CastDisruptionSitting)
	}
}
