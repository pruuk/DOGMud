package spells

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/GoMudEngine/GoMud/internal/casing"
	"github.com/GoMudEngine/GoMud/internal/combatvocab"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/fileloader"
	"github.com/GoMudEngine/GoMud/internal/mudlog"
	"github.com/GoMudEngine/GoMud/internal/stats"
	"github.com/GoMudEngine/GoMud/internal/textutil"
	"github.com/GoMudEngine/GoMud/internal/util"
)

type SpellData struct {
	SpellId     string   `yaml:"spellid,omitempty"`
	Name        string   `yaml:"name,omitempty"`
	Aliases     []string `yaml:"aliases,omitempty"` // short single-word invocation forms (primary first)
	Description string   `yaml:"description,omitempty"`

	// Button is the touch deck's one-line word under the spell's icon: one
	// word, at most six columns, unique in its school (plan 3e, owner
	// 2026-12-05). Required for every spell that is not MobOnly (guarded).
	Button string `yaml:"button,omitempty"`

	// The three authored axes (messaging M4b-2). All required; validated
	// against the combatvocab eligibility table at load (validateAxes), so a
	// pair the table does not know fails the boot. attack_type none pairs
	// with damage_type non_harm
	// and is the uncontested cast (a heal is not an attack). targeting self
	// means NO target is resolved and the argument passes through (summons,
	// identify); single defaults to the caster.
	AttackType combatvocab.AttackType `yaml:"attack_type,omitempty"`
	DamageType combatvocab.DamageType `yaml:"damage_type,omitempty"`
	Targeting  combatvocab.Targeting  `yaml:"targeting,omitempty"`

	Schools            []string `yaml:"schools,omitempty"`    // Can have multiple school tags
	Categories         []string `yaml:"categories,omitempty"` // AI categorization: self_defense, self_offense, etc. Free-form strings.
	Cost               int      `yaml:"cost,omitempty"`       // Conviction cost
	HealthCost         int      `yaml:"healthcost,omitempty"` // Optional Health cost for life-force magic
	WaitRounds         int      `yaml:"waitrounds,omitempty"`
	Difficulty         int      `yaml:"difficulty,omitempty"`           // Augments final success chance by this %
	PrimaryStat        string   `yaml:"primarystat,omitempty"`          // Stat used for spell rolls and progression
	BaseFolds          int      `yaml:"base_folds,omitempty"`           // 0 = default to 4
	ComponentTag       string   `yaml:"component_tag,omitempty"`        // Required item component tag (e.g. "stone")
	EffectType         string   `yaml:"effect_type,omitempty"`          // "damage"|"heal"|"condition"|"shield"|"dot"|"knockdown"|"charm"|"drain_area" (mob-cast only: area life-drain + self-heal, see resolveMobDrainArea)
	EffectMagnitude    int      `yaml:"effect_magnitude,omitempty"`     // Legacy: base damage/heal amount
	DamageMultiplier   float64  `yaml:"damage_multiplier,omitempty"`    // Spell damage multiplier for new pipeline (Stage 34)
	EffectDuration     int      `yaml:"effect_duration,omitempty"`      // DoT tick count (default 0 = use 3)
	ConditionIds       []int    `yaml:"condition_ids,omitempty"`        // Condition IDs to apply: every id for "condition", the one ward or heal for "shield"/"heal", the one record for "dot"
	QuestRequired      string   `yaml:"quest_required,omitempty"`       // Quest token required before spell can be discovered
	MobOnly            bool     `yaml:"mob_only,omitempty"`             // Boss/NPC signature ability: players may never DISCOVER it. See GetEligibleSpells.
	NoDamageInterrupt  bool     `yaml:"no_damage_interrupt,omitempty"`  // Telegraphed casts: skip damage/position concentration-break (still interrupted by the disruptor system)
	IgnoreMoveCooldown bool     `yaml:"ignore_move_cooldown,omitempty"` // Scripted boss abilities: bypass the shared special-move cast cooldown (btree controls cadence)

	// MinCastRounds (#480) holds a MOB's fold-cast open for at least this
	// many fold steps, whatever its fold rate, so a telegraphed boss ability
	// gives the room a real windup to interrupt. Each held step shows the
	// spell's wait_observer line in place of the generic weave. 0 (absent)
	// changes nothing. A player's cast ignores it, so it is valid only on a
	// mob_only spell (Validate).
	MinCastRounds int `yaml:"min_cast_rounds,omitempty"`

	// Companion summoning fields: replaces JS onMagic for summon spells
	SummonMobId int `yaml:"summon_mob_id,omitempty"`
	// SummonPetMultiplier is the single dial for this pet's tier. It scales the
	// caster's own power into the companion's stat pool (see
	// characters.CalcCompanionPool), and multiplies CompanionReserveDefault to
	// give the ongoing Conviction the companion reserves.
	//
	// It replaced summon_base_pool in U7b. Under the old shape the pet's base
	// pool MULTIPLIED the caster's power and the corpse was averaged in
	// afterwards, so the corpse's share grew until it swamped the pet choice: at
	// a 1000-pool corpse a skeleton fielded 587 and a golem 675, meaning five
	// times the price bought 15% more pet. Applying the multiplier AFTER the
	// average keeps every tier proportionally separated at every corpse size.
	SummonPetMultiplier  float64 `yaml:"summon_pet_multiplier,omitempty"`
	SummonComponentId    int     `yaml:"summon_component_id,omitempty"`
	SummonRequiresCorpse bool    `yaml:"summon_requires_corpse,omitempty"`
	SummonMinCorpsePool  int     `yaml:"summon_min_corpse_pool,omitempty"`

	// YAML text fields: flavor text sent by the engine (replaces JS messaging).
	//
	// The authored keys name the PHASE and then the AUDIENCE, in the canonical
	// role vocabulary every narration store shares since M4b-1. A spell's
	// caster is the `actor`, the opposite of the conditions store, where the
	// holder a condition happens to is the `actee`.
	CastUserText string `yaml:"cast_actor,omitempty"`
	CastRoomText string `yaml:"cast_observer,omitempty"`
	// CastActeeText is the target's own line when the cast begins (messaging
	// M6 slice 4): a player the spell is aimed at reads it instead of
	// cast_observer. A self-cast and a mob target read nothing from it.
	CastActeeText string `yaml:"cast_actee,omitempty"`
	WaitUserText  string `yaml:"wait_actor,omitempty"`
	WaitRoomText  string `yaml:"wait_observer,omitempty"`
	MagicUserText string `yaml:"magic_actor,omitempty"`
	MagicRoomText string `yaml:"magic_observer,omitempty"`
}

const (
	WaitRoundsDefault = 3

	// DOG Spell Schools
	SchoolElemental     = "elemental"     // Fire, ice, lightning, earth, wind - offensive elemental magic
	SchoolEnhancement   = "enhancement"   // Conditions, shields, enchantments - augmentation magic
	SchoolMental        = "mental"        // Illusions, charms, telepathy - mind-affecting magic (Psionics skill)
	SchoolVital         = "vital"         // Healing, curing, life/death manipulation - vital force magic
	SchoolManifestation = "manifestation" // Companion summoning, charming, binding - uses Charisma+manifestation
)

var (
	allSpells     = map[string]*SpellData{}
	spellsByAlias = map[string]*SpellData{}
)

// Finds a match for a spell by name or id
func FindSpell(spellName string) string {
	if sd, ok := allSpells[spellName]; ok {
		return sd.SpellId
	}
	for _, spellInfo := range allSpells {
		if strings.ToLower(spellInfo.Name) == spellName {
			return spellInfo.SpellId
		}
	}
	return ``
}

func GetSpell(spellId string) *SpellData {
	if sd, ok := allSpells[spellId]; ok {
		return sd
	}
	return nil
}

func FindSpellByName(spellName string) *SpellData {

	var closestMatch *SpellData = nil

	spellName = strings.ToLower(spellName)
	for _, spellData := range allSpells {

		testName := strings.ToLower(spellData.Name)

		if testName == spellName {
			return spellData
		}

		if closestMatch == nil && strings.HasPrefix(strings.ToLower(spellData.Name), spellName) {
			closestMatch = spellData
		}

	}
	return closestMatch
}

// buildSpellAliasIndex (re)builds the alias→spell index from allSpells, panicking
// on a duplicate alias or an alias that collides with a spellid.
func buildSpellAliasIndex() {
	spellsByAlias = make(map[string]*SpellData, len(allSpells))
	for _, s := range allSpells {
		for _, a := range s.Aliases {
			a = strings.ToLower(strings.TrimSpace(a))
			if a == "" || a == s.SpellId {
				continue // blank, or a redundant self-alias (already resolves via the id)
			}
			if _, clash := allSpells[a]; clash {
				panic(fmt.Sprintf("spell alias %q (on %s) collides with a spellid", a, s.SpellId))
			}
			if other, dup := spellsByAlias[a]; dup {
				panic(fmt.Sprintf("duplicate spell alias %q on %s and %s", a, other.SpellId, s.SpellId))
			}
			spellsByAlias[a] = s
		}
	}
}

// ResolveSpell resolves a token to a spell by canonical id, then alias, then
// full display name (case-insensitive). Returns nil if none match.
func ResolveSpell(token string) *SpellData {
	token = strings.ToLower(strings.TrimSpace(token))
	if sd, ok := allSpells[token]; ok {
		return sd
	}
	if sd, ok := spellsByAlias[token]; ok {
		return sd
	}
	return FindSpellByName(token)
}

// ResolveSpellId returns the canonical spellid for a token (id/alias/name), or "".
func ResolveSpellId(token string) string {
	if sd := ResolveSpell(token); sd != nil {
		return sd.SpellId
	}
	return ""
}

// ResolveSpellGreedy performs the greedy longest-match resolution the cast
// command uses to parse "<spell> [target]": try the whole string as a spell
// (canonical id, alias, or full multi-word display name — see ResolveSpell),
// then drop the last word and retry. The words dropped by a successful match
// are returned as extra (typically a target name); a token that never
// matches returns a nil spell and an empty extra.
//
// Both the live cast path (usercommands.Cast) and the read-only
// cast-readiness probe reached from the client action queue (actions'
// castReadiness) call this so the two cannot drift apart on which spell
// names resolve — that drift once meant an alias or a multi-word name
// resolved for a real cast but was rejected (and dropped from the retry
// queue) by the readiness probe.
func ResolveSpellGreedy(rest string) (spellInfo *SpellData, extra string) {
	words := strings.Fields(rest)
	for n := len(words); n >= 1; n-- {
		if sd := ResolveSpell(strings.Join(words[:n], " ")); sd != nil {
			return sd, strings.TrimSpace(strings.Join(words[n:], " "))
		}
	}
	return nil, ""
}

func GetAllSpells() map[string]*SpellData {
	retSpellBook := make(map[string]*SpellData)
	maps.Copy(retSpellBook, allSpells)
	return retSpellBook
}

func (s *SpellData) Id() string {
	return s.SpellId
}

// SpellData implements the Filepath method from the Loadable interface.
func (s *SpellData) Filepath() string {
	return util.FilePath(fmt.Sprintf("%s.yaml", s.SpellId))
}

// validStats is the closed set a spell's primarystat may name.
var validStats = map[string]struct{}{
	"strength": {}, "dexterity": {}, "perception": {},
	"vitality": {}, "willpower": {}, "charisma": {},
}

// U9 made primarystat load-bearing: it drives both the caster-side stat in
// spell resolution and the stat the cast trains. A typo must therefore fail at
// boot rather than falling back to a default, which is how the field spent its
// whole life describing an intent nothing implemented.
func (s *SpellData) validatePrimaryStat() error {
	if s.PrimaryStat == "" {
		return fmt.Errorf("spell %q: primarystat is required", s.SpellId)
	}
	if _, ok := validStats[s.PrimaryStat]; !ok {
		return fmt.Errorf("spell %q: primarystat %q is not one of the six stats", s.SpellId, s.PrimaryStat)
	}
	return nil
}

// CasterStatValue returns the caster-side stat value this spell's rolls,
// duration and shield strength are built from.
//
// CASTER SIDE ONLY. The DEFENDER's stat is owned by the U6 defence set --
// spell_resolution.go's quell read and charm's target resist both stay on
// Willpower by design, and routing them through here would silently move quell
// off the stat U6 designed it around.
func (s *SpellData) CasterStatValue(stats stats.Statistics) int {
	switch s.PrimaryStat {
	case "strength":
		return stats.Strength.ValueAdj
	case "dexterity":
		return stats.Dexterity.ValueAdj
	case "perception":
		return stats.Perception.ValueAdj
	case "vitality":
		return stats.Vitality.ValueAdj
	case "charisma":
		return stats.Charisma.ValueAdj
	default:
		return stats.Willpower.ValueAdj
	}
}

func (s *SpellData) Validate() error {

	if err := s.validatePrimaryStat(); err != nil {
		return err
	}

	if err := s.validateAxes(); err != nil {
		return err
	}

	if s.MinCastRounds < 0 {
		return fmt.Errorf("spell %q: min_cast_rounds %d is negative", s.SpellId, s.MinCastRounds)
	}
	if s.MinCastRounds > 0 && !s.MobOnly {
		return fmt.Errorf("spell %q: min_cast_rounds holds only a mob's cast, so it needs mob_only: true", s.SpellId)
	}

	if s.Difficulty < 0 {
		s.Difficulty = 0
	} else if s.Difficulty > 100 {
		s.Difficulty = 100
	}

	// Validate YAML text tokens. An unknown token fails the load rather than
	// warning (messaging arc M4a): the loader turns this error into a boot
	// panic, so a typo cannot reach a player as raw text. Ambient stores
	// (weather, gossip, tips) keep warning until M4b sets the two-tier policy.
	for _, text := range []string{
		s.CastUserText, s.CastRoomText,
		s.WaitUserText, s.WaitRoomText,
		s.MagicUserText, s.MagicRoomText,
	} {
		if w := textutil.ValidateTokens(text); len(w) > 0 {
			return fmt.Errorf("spell %q: %s", s.SpellId, strings.Join(w, "; "))
		}
	}

	if err := s.validateNarration(); err != nil {
		return err
	}

	// Validate summon fields
	if s.SummonMobId > 0 && s.SummonPetMultiplier <= 0 {
		mudlog.Warn("Spell.Validate", "spellId", s.SpellId, "warning", "summon_mob_id set but summon_pet_multiplier is 0 or missing")
	}
	if s.SummonRequiresCorpse && s.SummonMinCorpsePool == 0 {
		mudlog.Warn("Spell.Validate", "spellId", s.SpellId, "warning", "summon_requires_corpse set but summon_min_corpse_pool is 0")
	}

	return nil
}

func (s *SpellData) GetDifficulty() int {
	return s.Difficulty
}

// HasSchool returns true if the spell belongs to the given school.
func (s *SpellData) HasSchool(school string) bool {
	return slices.Contains(s.Schools, school)
}

// GetSchoolsString returns a comma-separated string of spell schools
func (s *SpellData) GetSchoolsString() string {
	if len(s.Schools) == 0 {
		return "Unknown"
	}
	return strings.Join(s.Schools, ", ")
}

// GetTotalConvictionCost returns the conviction cost, optionally scaled by a multiplier
func (s *SpellData) GetTotalConvictionCost(multiplier float64) int {
	if multiplier <= 0 {
		multiplier = 1.0
	}
	return int(float64(s.Cost) * multiplier)
}

// GetTotalHealthCost returns the health cost, optionally scaled by a multiplier
func (s *SpellData) GetTotalHealthCost(multiplier float64) int {
	if multiplier <= 0 {
		multiplier = 1.0
	}
	return int(float64(s.HealthCost) * multiplier)
}

// RequiredSkillFor is a spell's skill minimum for DISCOVERY, derived from its
// authored difficulty. It is the spell-side equivalent of a recipe's
// skill_minimum, which crafting has gated on all along
// (crafting.GetEligibleRecipes).
//
// U10b-3 REPLACED A FOLD GATE WITH THIS. Discovery used to compare a spell's
// base_folds against a MaxFoldsForSkill ladder, which conflated two unrelated
// things: folds measure how long and involved a cast is, not how hard the spell
// is to learn. The two only loosely correlate in the authored content, and
// where they diverged the gate did the wrong thing in both directions:
//
//	Core Discharge / Core Drain -- difficulty 45, base_folds 2, so the old
//	ladder let a spellcasting-0 NOVICE discover both.
//	Charm -- difficulty 60, base_folds 36, against a ladder that topped out at
//	32, so it was UNDISCOVERABLE at any skill by anyone. No quest grants it and
//	no item teaches it, which made it unobtainable outright.
//
// base_folds still does its real jobs elsewhere (cast duration via
// calcSpellDuration, AI spell scoring, telegraph/interruptibility). It just no
// longer decides what you are allowed to learn.
//
// The ratio is a config knob so this stays a tuning edit. At the shipped 1.0 a
// spell's difficulty IS its required skill, which is the whole point: the
// number authors already write is the number that gates it.
func RequiredSkillFor(difficulty int) int {
	if difficulty <= 0 {
		return 0
	}
	ratio := float64(configs.GetBalanceConfig().SpellDiscoverySkillPerDifficulty)
	if ratio <= 0 {
		return 0 // off-switch: difficulty gates nothing
	}
	return int(math.Ceil(float64(difficulty) * ratio))
}

// GetEligibleSpells returns spell IDs the player could discover (not in spellBook, within fold threshold).
// When schools are provided, only spells belonging to at least one of those schools are returned.
// When schools is empty, all non-manifestation spells are returned (backward compat).
// Spells with QuestRequired set are never returned by discovery.
// GetEligibleSpells returns what a PLAYER may organically discover.
//
// ⚠️ MOB-ONLY SPELLS ARE EXCLUDED HERE, and the default is deliberately the
// safe one: a mob caller must opt in via GetEligibleSpellsForMob. Owner found
// Meirok had learned `core-drain` in play — the Core Guardian's signature
// recharge, whose own description reads "Mob-castable only ... not a spell any
// living caster could learn". That was prose; nothing enforced it.
//
// The three self-declared mob-only spells carry three DIFFERENT effect types
// (core-discharge damage, core-drain drain_area, repair-pulse heal), so there
// was no incidental property to filter on — hence the explicit MobOnly flag.
// repair-pulse is difficulty 10, so it was reachable by a near-novice.
//
// ⚠️ This is NOT a U10b-3 regression. RequiredSkillFor's own comment already
// names Core Discharge and Core Drain as spells the OLD fold ladder let a
// spellcasting-0 novice discover. U10b-3 raised the bar from 0 to 45 and
// narrowed the exposure; it never closed it. Meirok at spellcasting 51 walked
// straight over the new bar.
func GetEligibleSpells(spellBook map[string]int, skillLevel int, schools ...string) []string {
	return eligibleSpells(spellBook, skillLevel, false, schools)
}

// GetEligibleSpellsForMob is the same pool with mob-only spells ALLOWED. Mobs
// learn organically through the same seam (NewRound_DoCombat_helpers.go), and
// excluding these would stop a Core Guardian ever learning its own ability.
func GetEligibleSpellsForMob(spellBook map[string]int, skillLevel int, schools ...string) []string {
	return eligibleSpells(spellBook, skillLevel, true, schools)
}

func eligibleSpells(spellBook map[string]int, skillLevel int, allowMobOnly bool, schools []string) []string {
	var eligible []string
	for id, sp := range allSpells {
		if _, known := spellBook[id]; known {
			continue
		}
		// Boss/NPC signature abilities are never discovered by players.
		if sp.MobOnly && !allowMobOnly {
			continue
		}
		// Quest-gated spells are never discovered organically.
		if sp.QuestRequired != "" {
			continue
		}
		// School filtering.
		if len(schools) > 0 {
			matched := slices.ContainsFunc(schools, sp.HasSchool)
			if !matched {
				continue
			}
		} else {
			// Backward compat: no school filter means all non-manifestation spells.
			if sp.HasSchool(SchoolManifestation) {
				continue
			}
		}
		// The skill gate, mirroring crafting's skill_minimum check. base_folds
		// used to decide this; see RequiredSkillFor for why it no longer does.
		if skillLevel >= RequiredSkillFor(sp.Difficulty) {
			eligible = append(eligible, id)
		}
	}
	return eligible
}

func LoadSpellFiles() {

	start := time.Now()

	dataPath := string(configs.GetFilePathsConfig().DataFiles) + `/spells`
	tmpAllSpells, err := fileloader.LoadAllFlatFiles[string, *SpellData](dataPath)
	if err != nil {
		panic(fmt.Errorf("filepath: %s: %w", dataPath, err))
	}

	for _, s := range tmpAllSpells {
		if s.Name != "" {
			casing.AssertCanonical(s.Name, "spell", s.SpellId)
		}
	}

	allSpells = tmpAllSpells

	buildSpellAliasIndex()

	mudlog.Info("spells.loadAllSpells()", "loadedCount", len(allSpells), "Time Taken", time.Since(start))

}

// DifficultiesFor returns the authored difficulty of each spell id, parallel to
// the input slice, for configs.WeightedDiscoveryPick. An unknown id contributes
// 0 (treated as easiest) rather than dropping out, so the returned slice always
// lines up with the caller's candidate slice -- a length mismatch there would
// silently pick the wrong spell.
func DifficultiesFor(spellIds []string) []int {
	out := make([]int, len(spellIds))
	for i, id := range spellIds {
		if sp := GetSpell(id); sp != nil {
			out[i] = sp.Difficulty
		}
	}
	return out
}
