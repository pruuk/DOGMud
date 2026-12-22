package conditions

import "github.com/GoMudEngine/GoMud/internal/state"

// Stamp records who applied a held record, from what, and which spell landed
// it, after an add door landed it (messaging M6 slice 1, section 1; touch plan
// 3g-2, D5). The newest application owns the record: a re-application by a
// different caster takes it over, and a re-application with a zero caster or
// empty spellId (a potion re-applying a spell's record) clears them. NoRenew
// is reset to false so a re-applied record is eligible for natural expiry. A
// record not held is left alone.
func (bs *Conditions) Stamp(conditionId int, source string, spellId string, caster state.ActorRef) {
	idx, ok := bs.conditionIds[conditionId]
	if !ok {
		return
	}
	bs.List[idx].Source = source
	bs.List[idx].SpellId = spellId
	bs.List[idx].Caster = caster
	bs.List[idx].NoRenew = false
}

// plainCondition is Condition without its YAML methods, so MarshalYAML and
// UnmarshalYAML can hand the struct to the encoder without recursing.
type plainCondition Condition

// MarshalYAML writes a record with its caster's player half only. A mob's
// InstanceId is runtime only (mobs.Mob.InstanceId is `yaml:"-"`), so after a
// restart the same number names a different creature, or none: a saved mob
// caster would credit a stranger. A record whose caster was a mob is saved
// with no caster.
func (b Condition) MarshalYAML() (any, error) {
	p := plainCondition(b)
	p.Caster.MobInstanceId = 0
	return p, nil
}

// UnmarshalYAML loads a record and drops any mob caster it carries, for a
// save written before MarshalYAML stripped it. The yaml.v2 form, which
// yaml.v3 also honours.
func (b *Condition) UnmarshalYAML(unmarshal func(any) error) error {
	var p plainCondition
	if err := unmarshal(&p); err != nil {
		return err
	}
	*b = Condition(p)
	b.Caster.MobInstanceId = 0
	// Any already-expired record loaded from disk belongs to a prior session
	// (e.g. saved after a NoRenew removal before prune) and must not emit a
	// stale ConditionsEnded or dropped-buff offer on the first post-login turn.
	if b.Expired() {
		b.NoRenew = true
	}
	return nil
}
