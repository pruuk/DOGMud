package forager

import (
	"maps"
	"slices"

	"github.com/GoMudEngine/GoMud/internal/rooms"
)

// ProjectZoneGatherConfig converts a rooms.ZoneGatheringConfig into the pure
// forager.ZoneGatherConfig value struct, cloning all slices and maps so callers
// share one projection path without aliasing room-registry state.
func ProjectZoneGatherConfig(cfg rooms.ZoneGatheringConfig) ZoneGatherConfig {
	return ZoneGatherConfig{
		Enabled:       cfg.Enabled,
		AllowInterior: cfg.AllowInterior,
		MaxTier:       cfg.MaxTier,
		Categories:    slices.Clone(cfg.Categories),
		Leans:         maps.Clone(cfg.Leans),
		NightLeans:    maps.Clone(cfg.NightLeans),
		StormLeans:    maps.Clone(cfg.StormLeans),
		T6Allowlist:   slices.Clone(cfg.T6Allowlist),
	}
}
