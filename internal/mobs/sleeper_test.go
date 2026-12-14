package mobs

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/util"
)

func TestOnSleeperWoken_StampsWakeRoundOnScheduledMob(t *testing.T) {
	util.SetRoundCountForTest(1000)
	defer util.SetRoundCountForTest(0)

	registerScheduleForTest(&Schedule{
		Id: "sleeper_test_sched",
		Segments: []ScheduleSegment{
			{Start: 0, End: 24, TargetRoom: 1, IdleCommands: []string{"x"}},
		},
	})
	defer unregisterScheduleForTest("sleeper_test_sched")

	mob := &Mob{InstanceId: 99999, ScheduleId: "sleeper_test_sched"}
	mob.Character.IsMob = true
	mob.Character.MobInstanceId = 99999
	SetInstanceForTest(99999, mob)
	defer SetInstanceForTest(99999, nil)

	OnSleeperWoken(&mob.Character)

	got := mob.Character.GetMiscData("schedule_wake_round")
	if got == nil {
		t.Fatalf("expected schedule_wake_round to be stamped, got nil")
	}
	if got.(uint64) != 1000 {
		t.Errorf("expected stamp value 1000, got %v", got)
	}
}

func TestOnSleeperWoken_NoOpForUnscheduledMob(t *testing.T) {
	util.SetRoundCountForTest(1000)
	defer util.SetRoundCountForTest(0)

	mob := &Mob{InstanceId: 99998, ScheduleId: ""}
	mob.Character.IsMob = true
	mob.Character.MobInstanceId = 99998
	SetInstanceForTest(99998, mob)
	defer SetInstanceForTest(99998, nil)

	OnSleeperWoken(&mob.Character)

	if mob.Character.GetMiscData("schedule_wake_round") != nil {
		t.Errorf("expected no stamp for unscheduled mob")
	}
}

func TestOnSleeperWoken_NoOpForPlayer(t *testing.T) {
	util.SetRoundCountForTest(1000)
	defer util.SetRoundCountForTest(0)

	var playerChar characters.Character
	playerChar.IsMob = false

	// Should not panic or stamp anything.
	OnSleeperWoken(&playerChar)
}

// Addendum B (owner 2026-12-14): the hook runs the registered stander for a
// seated mob, scheduled or not, and for no one else.
func TestOnSleeperWoken_StandsOnlyASeatedMob(t *testing.T) {
	var stood []int
	SetWokenSitterStander(func(m *Mob) { stood = append(stood, m.InstanceId) })
	defer SetWokenSitterStander(nil)

	r := state.TransitionReason{Trigger: "test"}
	for id, seat := range map[int]func(*position.Machine) error{
		99990: func(p *position.Machine) error { return p.TransitionToSitting(r) },
		99991: func(p *position.Machine) error { return p.TransitionToProne(position.ProneData{}, r) },
		99992: func(p *position.Machine) error { return nil }, // standing
	} {
		mob := &Mob{InstanceId: id}
		mob.Character.IsMob = true
		mob.Character.MobInstanceId = id
		mob.Character.Health = 10
		mob.Character.Position = position.NewMachine()
		if err := seat(mob.Character.Position); err != nil {
			t.Fatal(err)
		}
		SetInstanceForTest(id, mob)
		defer SetInstanceForTest(id, nil)
		OnSleeperWoken(&mob.Character)
	}
	var player characters.Character
	player.Position = position.NewMachine()
	_ = player.Position.TransitionToSitting(r)
	OnSleeperWoken(&player)

	if len(stood) != 1 || stood[0] != 99990 {
		t.Errorf("stander ran for %v, want only the seated mob 99990", stood)
	}

	// A seated mob whose death is queued, or at no health, is never stood.
	for i, kill := range []func(c *characters.Character){
		func(c *characters.Character) { c.DeathQueued = true },
		func(c *characters.Character) { c.Health = 0 },
	} {
		id := 99993 + i
		mob := &Mob{InstanceId: id}
		mob.Character.IsMob, mob.Character.MobInstanceId, mob.Character.Health = true, id, 10
		mob.Character.Position = position.NewMachine()
		_ = mob.Character.Position.TransitionToSitting(r)
		kill(&mob.Character)
		SetInstanceForTest(id, mob)
		defer SetInstanceForTest(id, nil)
		OnSleeperWoken(&mob.Character)
	}
	if len(stood) != 1 {
		t.Errorf("stander ran for a dying mob: %v", stood)
	}
}
