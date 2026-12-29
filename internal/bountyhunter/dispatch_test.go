package bountyhunter

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/bounties"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/knowledge"
	"github.com/GoMudEngine/GoMud/internal/util"
)

func TestShouldDispatch(t *testing.T) {
	// (maxBountyGold, threshold, hasActive, lastKilledRound, nowRound, cooldown)
	if !shouldDispatch(600, 500, false, 0, 1000, 500) {
		t.Fatalf("expected dispatch when over threshold, idle, off cooldown")
	}
	if shouldDispatch(400, 500, false, 0, 1000, 500) {
		t.Fatalf("below threshold must not dispatch")
	}
	if shouldDispatch(600, 500, true, 0, 1000, 500) {
		t.Fatalf("active hunt must not double-dispatch")
	}
	if shouldDispatch(600, 500, false, 800, 1000, 500) {
		t.Fatalf("within redispatch cooldown (200<500) must not dispatch")
	}
	if !shouldDispatch(600, 500, false, 400, 1000, 500) {
		t.Fatalf("past cooldown (600>=500) should dispatch")
	}
}

// #1082: RunDispatchSweep prunes expired bounties before Phase 1/2 so an
// expired bounty is closed and no hunter is dispatched for it.
func TestRunDispatchSweep_PrunesExpiredBounty(t *testing.T) {
	cfg := configs.GetConfig()
	tmpDir := t.TempDir()
	cfg.FilePaths.DataFiles = configs.ConfigString(tmpDir)
	configs.SetConfigForTest(t, cfg)
	t.Cleanup(func() {
		os.Remove(filepath.Join(tmpDir, "bounties.yaml"))
		bounties.ClearCache()
	})
	bounties.ClearCache()

	prevRound := util.GetRoundCount()
	t.Cleanup(func() { util.SetRoundCountForTest(prevRound) })

	util.SetRoundCountForTest(100)
	id, err := bounties.Declare(
		bounties.FactionIssuer("thornwall_guards"),
		knowledge.PlayerSubject(777),
		bounties.ConditionKill,
		50, // expires at round 150
		bounties.DeclareOpts{GoldOverride: 1000},
	)
	if err != nil {
		t.Fatalf("Declare: %v", err)
	}

	// Advance past expiry to a prune-interval round (multiple of 10).
	util.SetRoundCountForTest(200)
	RunDispatchSweep(200)

	got := bounties.Get(id)
	if got == nil || got.Status != bounties.StatusExpired {
		t.Fatalf("bounty status = %v, want expired", got)
	}
	if _, hunted := activeHunts[777]; hunted {
		t.Fatalf("no hunter should be dispatched for an expired bounty")
	}
}
