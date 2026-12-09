package users

import "testing"

// A stat gain rebuilds every stat from its base (Character.IncreaseStat ->
// Validate -> RecalculateStats), and a use-based gain is a random roll on
// commands such as consider. The fixture's stats must survive that rebuild,
// or a test fails only when the roll lands: #1014, where Strength fell to 0,
// carry capacity with it, and the spine walk's cotton shirt was refused.
func TestNewTestUser_StatsSurviveARebuild(t *testing.T) {
	u := NewTestUser(1, "rebuild", "Rebuilda", 0)
	u.Character.RecalculateStats()
	s := u.Character.Stats
	for name, got := range map[string]int{
		"strength": s.Strength.ValueAdj, "dexterity": s.Dexterity.ValueAdj,
		"perception": s.Perception.ValueAdj, "vitality": s.Vitality.ValueAdj,
		"willpower": s.Willpower.ValueAdj, "charisma": s.Charisma.ValueAdj,
	} {
		if got != 100 {
			t.Errorf("%s is %d after a rebuild, want the fixture's 100", name, got)
		}
	}
}
