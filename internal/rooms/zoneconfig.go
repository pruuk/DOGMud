package rooms

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/mutators"
	"github.com/GoMudEngine/GoMud/internal/util"
)

// ZoneGatheringConfig declares data-driven foraging/gathering rules for a zone
// (CE-M1/CE-M3). When nil on ZoneConfig, foraging is disabled in the zone (and
// shipped zones are required to declare a non-nil block by Guard 7).
type ZoneGatheringConfig struct {
	Enabled       bool               `yaml:"enabled"`
	AllowInterior bool               `yaml:"allow_interior,omitempty"`
	MaxTier       int                `yaml:"max_tier,omitempty"`
	Categories    []string           `yaml:"categories,omitempty"`
	Leans         map[string]float64 `yaml:"leans,omitempty"`
	NightLeans    map[string]float64 `yaml:"night_leans,omitempty"`
	StormLeans    map[string]float64 `yaml:"storm_leans,omitempty"`
	T6Allowlist   []string           `yaml:"t6_allowlist,omitempty"`
}

// Validate checks structural invariants of a zone's gathering configuration.
// Cross-catalog checks (verifying component_tags exist and T6 allowlist targets
// are tier-6 non-drop_only items) run in ValidateZoneConfigsGathering once
// items have loaded.
func (g *ZoneGatheringConfig) Validate(zoneName string) error {
	if g == nil {
		return nil
	}

	if g.MaxTier < 0 || g.MaxTier > items.MaterialTierUnique {
		return fmt.Errorf("zone %q: gathering.max_tier must be between 0 and %d, got %d", zoneName, items.MaterialTierUnique, g.MaxTier)
	}

	if g.Enabled {
		if g.MaxTier < 1 {
			return fmt.Errorf("zone %q: gathering.max_tier must be at least 1 when gathering.enabled is true, got %d", zoneName, g.MaxTier)
		}
		if len(g.Categories) == 0 {
			return fmt.Errorf("zone %q: gathering.categories must be non-empty when gathering.enabled is true", zoneName)
		}
	}

	seenCategories := make(map[string]struct{}, len(g.Categories))
	for _, cat := range g.Categories {
		if strings.TrimSpace(cat) == "" {
			return fmt.Errorf("zone %q: gathering.categories contains a blank entry", zoneName)
		}
		if !items.IsGatherableCategory(cat) {
			return fmt.Errorf("zone %q: gathering.categories contains non-gatherable or unknown category %q", zoneName, cat)
		}
		if _, dup := seenCategories[cat]; dup {
			return fmt.Errorf("zone %q: gathering.categories contains duplicate category %q", zoneName, cat)
		}
		seenCategories[cat] = struct{}{}
	}

	if err := validateZoneGatherLeans(zoneName, "leans", g.Leans); err != nil {
		return err
	}
	if err := validateZoneGatherLeans(zoneName, "night_leans", g.NightLeans); err != nil {
		return err
	}
	if err := validateZoneGatherLeans(zoneName, "storm_leans", g.StormLeans); err != nil {
		return err
	}

	if g.MaxTier < items.MaterialTierUnique && len(g.T6Allowlist) > 0 {
		return fmt.Errorf("zone %q: gathering.t6_allowlist must be empty when gathering.max_tier is %d (< %d)", zoneName, g.MaxTier, items.MaterialTierUnique)
	}
	if g.Enabled && g.MaxTier == items.MaterialTierUnique && len(g.T6Allowlist) == 0 {
		return fmt.Errorf("zone %q: gathering.t6_allowlist must be non-empty when gathering.enabled is true and gathering.max_tier is %d", zoneName, items.MaterialTierUnique)
	}

	seenT6 := make(map[string]struct{}, len(g.T6Allowlist))
	for _, tag := range g.T6Allowlist {
		if strings.TrimSpace(tag) == "" {
			return fmt.Errorf("zone %q: gathering.t6_allowlist contains a blank entry", zoneName)
		}
		if _, dup := seenT6[tag]; dup {
			return fmt.Errorf("zone %q: gathering.t6_allowlist contains duplicate tag %q", zoneName, tag)
		}
		seenT6[tag] = struct{}{}
	}

	return nil
}

// validateZoneGatherLeans checks that every lean map key is non-blank and every
// weight is finite and non-negative.
func validateZoneGatherLeans(zoneName, field string, leans map[string]float64) error {
	if len(leans) == 0 {
		return nil
	}
	keys := make([]string, 0, len(leans))
	for k := range leans {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if strings.TrimSpace(k) == "" {
			return fmt.Errorf("zone %q: gathering.%s contains a blank tag key", zoneName, field)
		}
		w := leans[k]
		if math.IsNaN(w) || math.IsInf(w, 0) || w < 0 {
			return fmt.Errorf("zone %q: gathering.%s[%q] must be finite and >= 0, got %v", zoneName, field, k, w)
		}
	}
	return nil
}

// ValidateZoneConfigsGathering validates every zone's Gathering config against
// the item catalog specs. Fails closed if specs is empty so a misordered boot
// cannot silently pass.
func ValidateZoneConfigsGathering(zones []*ZoneConfig, specs []items.ItemSpec) error {
	if len(specs) == 0 {
		return fmt.Errorf("zone gathering validation: item catalog is empty")
	}

	knownTags := make(map[string]struct{}, len(specs))
	validT6Tags := make(map[string]struct{})
	for _, spec := range specs {
		if spec.ComponentTag == "" {
			continue
		}
		knownTags[spec.ComponentTag] = struct{}{}
		if spec.MaterialTier == items.MaterialTierUnique && !spec.DropOnly {
			validT6Tags[spec.ComponentTag] = struct{}{}
		}
	}

	ordered := make([]*ZoneConfig, 0, len(zones))
	for _, z := range zones {
		if z != nil && z.Gathering != nil {
			ordered = append(ordered, z)
		}
	}
	slices.SortFunc(ordered, func(a, b *ZoneConfig) int {
		return cmp.Compare(a.Name, b.Name)
	})

	for _, z := range ordered {
		if err := z.Gathering.Validate(z.Name); err != nil {
			return err
		}

		for _, tag := range z.Gathering.T6Allowlist {
			if _, ok := validT6Tags[tag]; !ok {
				if _, exists := knownTags[tag]; !exists {
					return fmt.Errorf("zone %q: gathering.t6_allowlist references unknown component_tag %q", z.Name, tag)
				}
				return fmt.Errorf("zone %q: gathering.t6_allowlist tag %q does not match any non-drop_only tier 6 item", z.Name, tag)
			}
		}

		if err := validateZoneGatherLeanTags(z.Name, "leans", z.Gathering.Leans, knownTags); err != nil {
			return err
		}
		if err := validateZoneGatherLeanTags(z.Name, "night_leans", z.Gathering.NightLeans, knownTags); err != nil {
			return err
		}
		if err := validateZoneGatherLeanTags(z.Name, "storm_leans", z.Gathering.StormLeans, knownTags); err != nil {
			return err
		}
	}

	return nil
}

// validateZoneGatherLeanTags verifies that every tag key in leans exists in
// the item catalog's known ComponentTag set.
func validateZoneGatherLeanTags(zoneName, field string, leans map[string]float64, knownTags map[string]struct{}) error {
	if len(leans) == 0 {
		return nil
	}
	keys := make([]string, 0, len(leans))
	for k := range leans {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, tag := range keys {
		if _, ok := knownTags[tag]; !ok {
			return fmt.Errorf("zone %q: gathering.%s references unknown component_tag %q", zoneName, field, tag)
		}
	}
	return nil
}

// ValidateZoneGatheringAgainstCatalog validates all loaded zoneConfigs against
// the provided item catalog specs. Called at server boot after both rooms and
// items finish loading.
func ValidateZoneGatheringAgainstCatalog(specs []items.ItemSpec) error {
	zones := make([]*ZoneConfig, 0, len(roomManager.zones))
	for _, z := range roomManager.zones {
		zones = append(zones, z)
	}
	return ValidateZoneConfigsGathering(zones, specs)
}

// ZoneGatheringConfigs returns a deep-copied snapshot of every loaded zone's
// ZoneGatheringConfig, excluding zones where Gathering is nil. Callers may
// freely inspect or mutate returned slices and maps without affecting
// roomManager's internal state.
func ZoneGatheringConfigs() map[string]ZoneGatheringConfig {
	out := make(map[string]ZoneGatheringConfig)
	for name, z := range roomManager.zones {
		if z == nil || z.Gathering == nil {
			continue
		}
		g := z.Gathering
		out[name] = ZoneGatheringConfig{
			Enabled:       g.Enabled,
			AllowInterior: g.AllowInterior,
			MaxTier:       g.MaxTier,
			Categories:    slices.Clone(g.Categories),
			Leans:         maps.Clone(g.Leans),
			NightLeans:    maps.Clone(g.NightLeans),
			StormLeans:    maps.Clone(g.StormLeans),
			T6Allowlist:   slices.Clone(g.T6Allowlist),
		}
	}
	return out
}

type ZoneConfig struct {
	Name           string               `yaml:"name,omitempty"`
	RoomId         int                  `yaml:"roomid,omitempty"`
	Mutators       mutators.MutatorList `yaml:"mutators,omitempty"`        // mutators defined here apply to entire zone
	IdleMessages   []string             `yaml:"idlemessages,omitempty"`    // list of messages that can be displayed to players in the zone, assuming a room has none defined
	MusicFile      string               `yaml:"musicfile,omitempty"`       // background music to play when in this zone
	DefaultBiome   string               `yaml:"defaultbiome,omitempty"`    // city, swamp etc. see biomes.go
	Region         string               `yaml:"region,omitempty"`          // Geographic region for world event filtering (e.g. "Thornwall Region")
	Instanced      bool                 `yaml:"instanced,omitempty"`       // true = this zone is an instance template
	DeathPolicy    string               `yaml:"death_policy,omitempty"`    // "rejoin" (default) or "ejected"
	PortalDuration string               `yaml:"portal_duration,omitempty"` // e.g. "30m", "1h"
	EntryRoom      int                  `yaml:"entry_room,omitempty"`      // room ID where portal drops players
	AllowRecall    bool                 `yaml:"allow_recall,omitempty"`    // whether recall works inside (default true)
	InstanceGold   bool                 `yaml:"instance_gold,omitempty"`   // true = mobs in a paid instance of this zone carry gold scaled by the entry (InstanceMobGold); false keeps template gold
	NonCartesian   bool                 `yaml:"non_cartesian,omitempty"`   // true = zone is intentionally non-Euclidean (toroidal/maze); skip Cartesian consistency checks and render wrap exits as edge stubs
	DefaultPlane   int                  `yaml:"default_plane,omitempty"`   // builder convenience: default plane for new rooms in this zone (rooms' own plane is authoritative)
	// AmbientMultiplier scales this zone's idle mob chatter roll and room
	// idle chance and divides the ambient budget window (#317): 1.5 is
	// livelier, 0.5 hushed. WanderMultiplier scales idle mob movement here.
	// Pointers: unset (nil) is 1.0 and 0 is never.
	AmbientMultiplier *float64             `yaml:"ambientmultiplier,omitempty"`
	WanderMultiplier  *float64             `yaml:"wandermultiplier,omitempty"`
	Gathering         *ZoneGatheringConfig `yaml:"gathering,omitempty"`
	RoomIds           map[int]struct{}     `yaml:"-"` // Does not get written. Built dyanmically when rooms are loaded.
}

func (z *ZoneConfig) Id() string {
	return z.Name
}

func (z *ZoneConfig) Validate() error {
	if z.RoomIds == nil {
		z.RoomIds = make(map[int]struct{})
	}

	if z.DeathPolicy == "" {
		z.DeathPolicy = "rejoin"
	}

	if z.Instanced && z.PortalDuration == "" {
		z.PortalDuration = "30 real minutes"
	}

	if z.AmbientMultiplier != nil && *z.AmbientMultiplier < 0 {
		return fmt.Errorf("zone %q: ambientmultiplier must be 0 or more, got %v", z.Name, *z.AmbientMultiplier)
	}
	if z.WanderMultiplier != nil && *z.WanderMultiplier < 0 {
		return fmt.Errorf("zone %q: wandermultiplier must be 0 or more, got %v", z.Name, *z.WanderMultiplier)
	}

	if z.Gathering != nil {
		if err := z.Gathering.Validate(z.Name); err != nil {
			return err
		}
	}

	return nil
}

// ZoneAmbientMultiplier is zone's ambientmultiplier, 1.0 when the zone or
// the field is unset (#317). An instance clone keeps its template room's
// Zone, so a paid instance reads its template zone's value.
func ZoneAmbientMultiplier(zone string) float64 {
	if z := GetZoneConfig(zone); z != nil && z.AmbientMultiplier != nil {
		return *z.AmbientMultiplier
	}
	return 1.0
}

// ZoneWanderMultiplier is zone's wandermultiplier, 1.0 when unset (#317).
func ZoneWanderMultiplier(zone string) float64 {
	if z := GetZoneConfig(zone); z != nil && z.WanderMultiplier != nil {
		return *z.WanderMultiplier
	}
	return 1.0
}

func (z *ZoneConfig) Filename() string {
	return "zone-config.yaml"
}

func (z *ZoneConfig) Filepath() string {
	zone := ZoneNameSanitize(z.Name)
	return util.FilePath(zone, `/`, z.Filename())
}

func NewZoneConfig(zName string) *ZoneConfig {
	return &ZoneConfig{
		Name:        zName,
		RoomIds:     map[int]struct{}{},
		DeathPolicy: "rejoin",
		AllowRecall: true,
	}
}
