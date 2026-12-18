package hooks

import (
	"fmt"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/contest"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/exit"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/mutators"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/awareness"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// Room layout: the quarry leaves shadowRoomA for shadowRoomB by "north", or
// for shadowRoomTemp by the temporary exit "crack" (titled "a narrow crack",
// so the key and the title differ), or for shadowRoomMut by "veil", an exit
// that exists only while shadowMutatorId is active on shadowRoomA. shadowRoomFar
// has no exit from A: a move there is a teleport. Every character id is
// unique to this file.
const (
	shadowRoomA    = 71010
	shadowRoomB    = 71011
	shadowRoomFar  = 71012
	shadowRoomTemp = 71013
	shadowRoomMut  = 71014

	shadowQuarryUser = 7101
	shadowSlyUser    = 7102
	shadowQuarryMob  = 71101
	shadowSlyMob     = 71102
	shadowNobody     = 71199 // a target id no character in the scene has

	shadowMutatorId = "shadow-test-mutator"
)

// shadowSensedText is the sense line actions.ShadowSenseRoll sends a player
// quarry (unexported there).
const shadowSensedText = "You sense someone following close behind you."

// shadowScene is one fresh world per case: four rooms, a quarry and a
// shadower of each kind, condition 87 seeded.
type shadowScene struct {
	t                   *testing.T
	quarryUser, slyUser *users.UserRecord
	quarryMob, slyMob   *mobs.Mob
	roomB, roomFar      *rooms.Room
}

func newShadowScene(t *testing.T) *shadowScene {
	t.Helper()
	t.Cleanup(follow.ResetForTest())
	t.Cleanup(conditions.SeedConditionsForTest(map[int]*conditions.ConditionSpec{
		actions.ShadowingConditionId: {ConditionId: actions.ShadowingConditionId, Name: "Shadowing", TriggerRate: "1 round", RoundInterval: 1, TriggerCount: 25},
	}))
	// shadowMutatorId's exit is registered globally and activated on
	// shadowRoomA (a zero-value Mutator is live: DespawnedRound == 0), giving
	// A a route to shadowRoomMut that exists only through ActiveMutators. A
	// zone config entry for "test" is required: Room.ActiveMutators only
	// consults a room's Mutators field once GetZoneConfig(r.Zone) is non-nil.
	t.Cleanup(mutators.SeedSpecsForTest(mutators.MutatorSpec{
		MutatorId: shadowMutatorId,
		Exits:     map[string]exit.RoomExit{"veil": {RoomId: shadowRoomMut}},
	}))
	t.Cleanup(rooms.SeedRoomsForTest(map[int]*rooms.Room{
		shadowRoomA: {RoomId: shadowRoomA, Zone: "test", Lamp: rooms.LampPtr(60),
			Exits:     map[string]exit.RoomExit{"north": {RoomId: shadowRoomB}},
			ExitsTemp: map[string]exit.TemporaryRoomExit{"crack": {RoomId: shadowRoomTemp, Title: "a narrow crack"}},
			Mutators:  mutators.MutatorList{{MutatorId: shadowMutatorId}}},
		shadowRoomB:    {RoomId: shadowRoomB, Zone: "test", Exits: map[string]exit.RoomExit{"south": {RoomId: shadowRoomA}}},
		shadowRoomFar:  {RoomId: shadowRoomFar, Zone: "test", Exits: map[string]exit.RoomExit{}},
		shadowRoomTemp: {RoomId: shadowRoomTemp, Zone: "test", Exits: map[string]exit.RoomExit{}},
		shadowRoomMut:  {RoomId: shadowRoomMut, Zone: "test", Exits: map[string]exit.RoomExit{}},
	}, map[string]*rooms.ZoneConfig{"test": {Name: "test"}}))

	s := &shadowScene{
		t:          t,
		quarryUser: users.NewTestUser(shadowQuarryUser, "quarry", "Quarry", 0),
		slyUser:    users.NewTestUser(shadowSlyUser, "sly", "Sly", 0),
		quarryMob:  &mobs.Mob{InstanceId: shadowQuarryMob, Character: *characters.New()},
		slyMob:     &mobs.Mob{InstanceId: shadowSlyMob, Character: *characters.New()},
		roomB:      rooms.LoadRoom(shadowRoomB),
		roomFar:    rooms.LoadRoom(shadowRoomFar),
	}
	s.quarryMob.Character.Name = "Stag"
	s.slyMob.Character.Name = "Lurker"
	t.Cleanup(users.SeedUsersForTest(map[int]*users.UserRecord{
		shadowQuarryUser: s.quarryUser, shadowSlyUser: s.slyUser,
	}))
	t.Cleanup(mobs.SeedMobsForTest(map[int]*mobs.Mob{}, map[int]*mobs.Mob{
		shadowQuarryMob: s.quarryMob, shadowSlyMob: s.slyMob,
	}))

	// s.place, below, calls Room.AddMob for a mob quarry or shadower, which
	// queues a RoomChange as a side effect. Nothing in this file ever calls
	// events.ProcessEvents to drain it, so left alone it would sit in the
	// shared global queue and leak into whatever test runs next.
	t.Cleanup(func() { events.DrainAllQueuedEventsForTest() })

	// Leftovers from an earlier test must not count.
	events.DrainQueuedUserInputsForTest(shadowSlyUser)
	events.DrainQueuedUserInputsForTest(shadowQuarryUser)
	events.DrainQueuedInputsForTest(shadowSlyMob)
	events.DrainQueuedInputsForTest(shadowQuarryMob)
	events.DrainQueuedMessagesForTest(shadowSlyUser)
	events.DrainQueuedMessagesForTest(shadowQuarryUser)
	return s
}

// darkenShadowRoomA makes shadowRoomA pitch dark, so a player there cannot see
// anyone leave (S14).
func darkenShadowRoomA(t *testing.T) {
	t.Helper()
	t.Cleanup(rooms.SeedBiomesForTest(map[string]*rooms.BiomeInfo{
		"default": {BiomeId: "default", Name: "Default", Symbol: ".", MovementCost: 1.0, SkyLight: rooms.SkyLightPtr(0.0)},
	}))
	a := rooms.LoadRoom(shadowRoomA)
	a.Biome = "default"
	a.SkyLight, a.Lamp = rooms.SkyLightPtr(0), rooms.LampPtr(0)
	require.Equal(t, 0, a.LightLevel(), "fixture: room A is pitch dark")
}

// shadowKind names a side of the table: "player" or "mob".
type shadowKind string

const (
	shadowPlayer shadowKind = "player"
	shadowMob    shadowKind = "mob"
)

var shadowKinds = []shadowKind{shadowPlayer, shadowMob}

// sly is the shadower of kind k.
func (s *shadowScene) sly(k shadowKind) *characters.Character {
	if k == shadowPlayer {
		return s.slyUser.Character
	}
	return &s.slyMob.Character
}

// place puts the quarry (quarry=true) or the shadower of kind k in room.
func (s *shadowScene) place(k shadowKind, quarry bool, room *rooms.Room) {
	switch {
	case k == shadowPlayer && quarry:
		room.AddPlayer(shadowQuarryUser)
		s.quarryUser.Character.RoomId = room.RoomId
	case k == shadowPlayer:
		room.AddPlayer(shadowSlyUser)
		s.slyUser.Character.RoomId = room.RoomId
	case quarry:
		room.AddMob(shadowQuarryMob)
	default:
		room.AddMob(shadowSlyMob)
	}
}

// shadowTarget sets c's shadow on the quarry of kind k (or on nobody), with
// condition 87 when live, and hides c when hidden.
func (s *shadowScene) shadowTarget(c *characters.Character, k shadowKind, nobody, live, hidden bool) {
	s.t.Helper()
	switch {
	case nobody:
		c.SetMiscData("shadow-target-mob", shadowNobody)
	case k == shadowPlayer:
		c.SetMiscData("shadow-target-user", shadowQuarryUser)
	default:
		c.SetMiscData("shadow-target-mob", shadowQuarryMob)
	}
	if live {
		if err := c.AddCondition(actions.ShadowingConditionId, false); err != nil {
			s.t.Fatalf("add condition 87: %v", err)
		}
	}
	if hidden {
		r := state.TransitionReason{Trigger: "test"}
		c.Awareness.ForceVisible(r)
		_ = c.Awareness.TransitionToConcealing(awareness.ConcealingData{}, r)
		c.Awareness.ResolveConcealment(true, r)
		if !c.IsHidden() {
			s.t.Fatal("fixture: the shadower did not become hidden")
		}
	}
}

// moveEvent is the RoomChange of the character of kind k (quarry or shadower).
func moveEvent(k shadowKind, quarry bool, from, to int) events.RoomChange {
	evt := events.RoomChange{FromRoomId: from, ToRoomId: to}
	switch {
	case k == shadowPlayer && quarry:
		evt.UserId = shadowQuarryUser
	case k == shadowPlayer:
		evt.UserId = shadowSlyUser
	case quarry:
		evt.MobInstanceId = shadowQuarryMob
	default:
		evt.MobInstanceId = shadowSlyMob
	}
	return evt
}

// walkEvent is moveEvent with cause walk: the engine steps followers after a
// walk only (spec 1.3 step 1).
func walkEvent(k shadowKind, quarry bool, from, to int) events.RoomChange {
	evt := moveEvent(k, quarry, from, to)
	evt.Cause = events.CauseWalk
	return evt
}

// queued drains what the shadower of kind k has queued.
func (s *shadowScene) queued(k shadowKind) []string {
	if k == shadowPlayer {
		return events.DrainQueuedUserInputsForTest(shadowSlyUser)
	}
	return events.DrainQueuedInputsForTest(shadowSlyMob)
}

// shadowEnded reports whether c's shadow is gone: no target, and condition 87
// gone once the turn's prune runs (RemoveCondition only expires it).
func shadowEnded(c *characters.Character) bool {
	c.Conditions.Prune()
	userId, mobInstanceId := actions.ShadowTargetOf(c)
	return userId == 0 && mobInstanceId == 0 && !c.HasCondition(actions.ShadowingConditionId)
}

func shadowCooldown(c *characters.Character) int {
	return c.GetCooldown(skills.Skullduggery.String("shadow"))
}

// The follow pass, for every mover and shadower kind.
func TestFollowShadow_FollowPass(t *testing.T) {
	cases := []struct {
		name                   string
		live, hidden, nobody   bool
		shadowerRoom, toRoomId int
		want                   []string
		cleared                bool
	}{
		{name: "hidden, live, on the mover, in the old room: follows", live: true, hidden: true, shadowerRoom: shadowRoomA, toRoomId: shadowRoomB, want: []string{"north"}},
		{name: "not hidden: stays", live: true, shadowerRoom: shadowRoomA, toRoomId: shadowRoomB},
		{name: "in another room: stays", live: true, hidden: true, shadowerRoom: shadowRoomFar, toRoomId: shadowRoomB},
		{name: "shadowing someone else: stays", live: true, hidden: true, nobody: true, shadowerRoom: shadowRoomA, toRoomId: shadowRoomB},
		{name: "stale (no condition 87): stays and is cleared", hidden: true, shadowerRoom: shadowRoomA, toRoomId: shadowRoomB, cleared: true},
		{name: "teleport: no exit, stays", live: true, hidden: true, shadowerRoom: shadowRoomA, toRoomId: shadowRoomFar},
		{name: "temp exit: the key is queued, not the title", live: true, hidden: true, shadowerRoom: shadowRoomA, toRoomId: shadowRoomTemp, want: []string{"crack"}},
		{name: "mutator exit: the only route is an active mutator's exit", live: true, hidden: true, shadowerRoom: shadowRoomA, toRoomId: shadowRoomMut, want: []string{"veil"}},
	}
	for _, mover := range shadowKinds {
		for _, shadower := range shadowKinds {
			for _, tc := range cases {
				t.Run(string(mover)+" mover, "+string(shadower)+" shadower: "+tc.name, func(t *testing.T) {
					s := newShadowScene(t)
					s.place(mover, true, rooms.LoadRoom(tc.toRoomId))
					s.place(shadower, false, rooms.LoadRoom(tc.shadowerRoom))
					c := s.sly(shadower)
					s.shadowTarget(c, mover, tc.nobody, tc.live, tc.hidden)

					follow.OnRoomChange(walkEvent(mover, true, shadowRoomA, tc.toRoomId))

					got := s.queued(shadower)
					want := tc.want
					if shadower != shadowPlayer {
						// A mob's step is `go <exit>`; a player types the bare exit.
						want = nil
						for _, w := range tc.want {
							want = append(want, "go "+w)
						}
					}
					if strings.Join(got, ";") != strings.Join(want, ";") {
						t.Fatalf("queued %q, want %q", got, want)
					}
					userId, mobInstanceId := actions.ShadowTargetOf(c)
					stillSet := userId != 0 || mobInstanceId != 0
					if tc.cleared && stillSet {
						t.Errorf("stale state kept: ShadowTargetOf = (%d, %d)", userId, mobInstanceId)
					}
					if !tc.cleared && !stillSet {
						t.Error("the shadow target was cleared, but only stale state may be")
					}
					if got := shadowCooldown(c); got != 0 {
						t.Errorf("the follow pass started a %d round cooldown", got)
					}
				})
			}
		}
	}
}

// arrivalCauses are the causes the arrival check runs under: it runs on every
// move, so a walk (a step landing), a flee and any other move all reach it.
var arrivalCauses = []events.MoveCause{events.CauseWalk, events.CauseFlee, events.CauseOther}

// causeName names a cause for a subtest.
func causeName(c events.MoveCause) string {
	switch c {
	case events.CauseWalk:
		return "walk"
	case events.CauseFlee:
		return "flee"
	}
	return "other"
}

// arrivalEvent is the shadower's own move from A to B under the given cause.
func arrivalEvent(cause events.MoveCause, k shadowKind) events.RoomChange {
	evt := moveEvent(k, false, shadowRoomA, shadowRoomB)
	evt.Cause = cause
	return evt
}

// Arrival not hidden: the shadow ends with the cooldown, and a player
// shadower reads the spotted line.
func TestFollowShadow_ArrivalSpottedEndsTheShadow(t *testing.T) {
	for _, cause := range arrivalCauses {
		for _, shadower := range shadowKinds {
			for _, quarry := range shadowKinds {
				t.Run(fmt.Sprintf("cause=%s, %s shadower, %s quarry", causeName(cause), shadower, quarry), func(t *testing.T) {
					s := newShadowScene(t)
					s.place(quarry, true, s.roomB)
					s.place(shadower, false, s.roomB)
					c := s.sly(shadower)
					s.shadowTarget(c, quarry, false, true, false) // live, NOT hidden

					follow.OnRoomChange(arrivalEvent(cause, shadower))

					if !shadowEnded(c) {
						t.Error("the spotted shadow did not end")
					}
					if shadowCooldown(c) <= 0 {
						t.Error("the spotted end started no cooldown")
					}
					spotted := 0
					for _, msg := range events.DrainQueuedMessagesForTest(shadowSlyUser) {
						if strings.Contains(msg, follow.ShadowSpottedLine) {
							spotted++
						}
					}
					want := 0
					if shadower == shadowPlayer {
						want = 1
					}
					if spotted != want {
						t.Errorf("spotted line sent %d times, want %d", spotted, want)
					}
				})
			}
		}
	}
}

// Section 2: a sensed shadower, player or mob, is shaken off at `set
// followers off`, and by the quarry's next walk if it was missed then. It is
// not stepped.
func TestFollowShadow_FollowersOffShakesOffEachSensedKind(t *testing.T) {
	for _, atOff := range []bool{true, false} {
		for _, shadower := range shadowKinds {
			t.Run(fmt.Sprintf("atOff=%v, %s shadower", atOff, shadower), func(t *testing.T) {
				s := newShadowScene(t)
				t.Cleanup(func() { actions.ForgetSensedShadower(shadowSlyMob) })
				t.Cleanup(actions.SetShadowSenseContestForTest(func(float64, []contest.Entry) contest.Result {
					return contest.Result{Success: true}
				}))
				s.roomB.Lamp = rooms.LampPtr(60) // lit, so lost sight cannot be what ends the shadow
				s.place(shadowPlayer, true, s.roomB)
				s.place(shadower, false, s.roomB)
				c := s.sly(shadower)
				s.shadowTarget(c, shadowPlayer, false, true, true)
				follow.OnRoomChange(arrivalEvent(events.CauseWalk, shadower)) // sensed, followers on
				require.False(t, shadowEnded(c), "fixture: followers on, the shadow carries on")

				s.quarryUser.Character.FollowersOff = true
				if atOff {
					follow.FollowersSet(s.quarryUser)
				} else {
					follow.OnRoomChange(walkEvent(shadowPlayer, true, shadowRoomB, shadowRoomA))
				}

				require.True(t, shadowEnded(c))
				require.Positive(t, shadowCooldown(c))
				require.Empty(t, s.queued(shadower), "not stepped after the quarry")
				if shadower == shadowPlayer {
					require.Contains(t, strings.Join(events.DrainQueuedMessagesForTest(shadowSlyUser), ""), "Your quarry shakes you off.")
				}
			})
		}
	}
}

// Section 2: a shadower sensed on arrival while its quarry's followers are
// off is shaken off there and then. Followers on, or unsensed, it carries on.
func TestFollowShadow_ArrivalSensedUnderFollowersOffEndsTheShadow(t *testing.T) {
	for _, tc := range []struct{ off, sensed bool }{{true, true}, {true, false}, {false, true}} {
		for _, shadower := range shadowKinds {
			t.Run(fmt.Sprintf("off=%v, sensed=%v, %s shadower", tc.off, tc.sensed, shadower), func(t *testing.T) {
				s := newShadowScene(t)
				t.Cleanup(func() { actions.ForgetSensedShadower(shadowSlyMob) })
				t.Cleanup(actions.SetShadowSenseContestForTest(func(float64, []contest.Entry) contest.Result {
					return contest.Result{Success: tc.sensed}
				}))
				s.quarryUser.Character.FollowersOff = tc.off
				s.place(shadowPlayer, true, s.roomB)
				s.place(shadower, false, s.roomB)
				c := s.sly(shadower)
				s.shadowTarget(c, shadowPlayer, false, true, true)

				follow.OnRoomChange(arrivalEvent(events.CauseWalk, shadower))

				ends := tc.off && tc.sensed
				require.Equal(t, ends, shadowEnded(c))
				require.Equal(t, ends, shadowCooldown(c) > 0)
			})
		}
	}
}

// Arrival must read IsHidden live, not evt.Unseen: entry detection can reveal
// a shadower in the gap between the RoomChange being stamped and it being
// dispatched. An event stamped Unseen (hidden at queue time) whose shadower
// is no longer hidden by dispatch time still ends the shadow. A listener
// that read evt.Unseen instead of live IsHidden would see Unseen == true and
// wrongly treat the shadower as still hidden, rolling the sense check
// instead of ending the shadow.
func TestFollowShadow_ArrivalReadsHiddenLiveNotEventUnseen(t *testing.T) {
	for _, cause := range arrivalCauses {
		for _, shadower := range shadowKinds {
			for _, quarry := range shadowKinds {
				t.Run(fmt.Sprintf("cause=%s, %s shadower, %s quarry", causeName(cause), shadower, quarry), func(t *testing.T) {
					s := newShadowScene(t)
					s.place(quarry, true, s.roomB)
					s.place(shadower, false, s.roomB)
					c := s.sly(shadower)
					s.shadowTarget(c, quarry, false, true, false) // live, NOT hidden (revealed since the event was stamped)

					evt := arrivalEvent(cause, shadower)
					evt.Unseen = true // stale: was hidden when queued, no longer hidden now

					follow.OnRoomChange(evt)

					if !shadowEnded(c) {
						t.Error("a stale Unseen=true event kept the shadow alive; the arrival check must read IsHidden live, not evt.Unseen")
					}
					if shadowCooldown(c) <= 0 {
						t.Error("the spotted end started no cooldown")
					}
				})
			}
		}
	}
}

// Arrival still hidden: the quarry makes the sense roll on every arrival, the
// shadower trains Skullduggery on every roll, and only a player quarry reads
// a line. 200 arrivals, so the contest floor guarantees both outcomes (see
// the shadow sense tests in internal/actions).
func TestFollowShadow_ArrivalHiddenRollsTheSense(t *testing.T) {
	const arrivals = 200
	for _, cause := range arrivalCauses {
		for _, shadower := range shadowKinds {
			for _, quarry := range shadowKinds {
				t.Run(fmt.Sprintf("cause=%s, %s shadower, %s quarry", causeName(cause), shadower, quarry), func(t *testing.T) {
					s := newShadowScene(t)
					s.place(quarry, true, s.roomB)
					s.place(shadower, false, s.roomB)
					c := s.sly(shadower)
					s.shadowTarget(c, quarry, false, true, true)
					before := c.GetSkillUseCount(string(skills.Skullduggery))

					for range arrivals {
						follow.OnRoomChange(arrivalEvent(cause, shadower))
					}

					if got := c.GetSkillUseCount(string(skills.Skullduggery)) - before; got != arrivals {
						t.Errorf("Skullduggery used %d times over %d arrivals, want one per roll on both outcomes", got, arrivals)
					}
					if shadowEnded(c) {
						t.Fatal("a hidden arrival ended the shadow")
					}
					sensed := 0
					for _, msg := range events.DrainQueuedMessagesForTest(shadowQuarryUser) {
						if strings.Contains(msg, shadowSensedText) {
							sensed++
						}
					}
					if quarry == shadowPlayer && (sensed == 0 || sensed == arrivals) {
						t.Errorf("player quarry sensed %d of %d arrivals: both outcomes must occur", sensed, arrivals)
					}
					if quarry == shadowMob && sensed != 0 {
						t.Errorf("a mob quarry's roll sent %d lines to a player", sensed)
					}
					if got := len(events.DrainQueuedMessagesForTest(shadowSlyUser)); got != 0 {
						t.Errorf("the shadower read %d lines on a hidden arrival", got)
					}
				})
			}
		}
	}
}

// D4: a shadower that arrives in a room its quarry has already left gets no
// check, and a stale shadower (no condition 87) arriving gets none either.
func TestFollowShadow_ArrivalNeedsTheQuarryAndALiveShadow(t *testing.T) {
	for _, cause := range arrivalCauses {
		for _, shadower := range shadowKinds {
			t.Run(fmt.Sprintf("cause=%s, %s shadower, quarry gone", causeName(cause), shadower), func(t *testing.T) {
				s := newShadowScene(t)
				s.place(shadowPlayer, true, s.roomFar)
				s.place(shadower, false, s.roomB)
				c := s.sly(shadower)
				s.shadowTarget(c, shadowPlayer, false, true, false) // not hidden: would be spotted

				follow.OnRoomChange(arrivalEvent(cause, shadower))

				if shadowEnded(c) || shadowCooldown(c) != 0 {
					t.Error("an arrival without the quarry ended the shadow")
				}
			})
			t.Run(fmt.Sprintf("cause=%s, %s shadower, stale", causeName(cause), shadower), func(t *testing.T) {
				s := newShadowScene(t)
				s.place(shadowPlayer, true, s.roomB)
				s.place(shadower, false, s.roomB)
				c := s.sly(shadower)
				s.shadowTarget(c, shadowPlayer, false, false, false)

				follow.OnRoomChange(arrivalEvent(cause, shadower))

				if shadowCooldown(c) != 0 {
					t.Error("a stale arrival started the spotted cooldown")
				}
				if userId, _ := actions.ShadowTargetOf(c); userId != shadowQuarryUser {
					t.Error("the arrival check touched a stale shadow; only a quarry leaving by an exit clears one")
				}
			})
		}
	}
}

// Answer 3 and answer 12: a player shadower who cannot see its quarry leave
// loses the shadow, with the line and the cooldown; the quarry reads nothing.
func TestFollowShadow_APlayerShadowerThatCannotSeeTheQuarryGoLosesTheShadow(t *testing.T) {
	for _, quarry := range shadowKinds {
		t.Run(string(quarry)+" quarry", func(t *testing.T) {
			s := newShadowScene(t)
			darkenShadowRoomA(t)
			s.place(quarry, true, s.roomB)
			s.place(shadowPlayer, false, rooms.LoadRoom(shadowRoomA))
			c := s.sly(shadowPlayer)
			s.shadowTarget(c, quarry, false, true, true)
			events.DrainQueuedMessagesForTest(shadowSlyUser)
			events.DrainQueuedMessagesForTest(shadowQuarryUser)

			follow.OnRoomChange(walkEvent(quarry, true, shadowRoomA, shadowRoomB))

			require.Empty(t, s.queued(shadowPlayer), "no step")
			require.True(t, shadowEnded(c), "the shadow ended")
			require.Positive(t, shadowCooldown(c), "answer 12: the cooldown")
			lost := 0
			for _, msg := range events.DrainQueuedMessagesForTest(shadowSlyUser) {
				if strings.Contains(msg, follow.ShadowLostSightLine) {
					lost++
				}
				// The ordinary lost-follow line (sendLostLine) must not also reach it.
				require.NotContains(t, msg, "so you stay here", "no ordinary lost-follow line")
			}
			require.Equal(t, 1, lost, "the line once")
			require.Empty(t, events.DrainQueuedMessagesForTest(shadowQuarryUser), "the quarry reads nothing")
		})
	}
}

// Answer 3 is about a player shadower; a mob shadower is not sight-gated, as
// mob followers are not (spec decisions table).
func TestFollowShadow_AMobShadowerInTheDarkStillSteps(t *testing.T) {
	s := newShadowScene(t)
	darkenShadowRoomA(t)
	s.place(shadowPlayer, true, s.roomB)
	s.place(shadowMob, false, rooms.LoadRoom(shadowRoomA))
	c := s.sly(shadowMob)
	s.shadowTarget(c, shadowPlayer, false, true, true)

	follow.OnRoomChange(walkEvent(shadowPlayer, true, shadowRoomA, shadowRoomB))

	require.Equal(t, []string{"go north"}, s.queued(shadowMob))
	require.False(t, shadowEnded(c))
}

// Spec 4.2 F3: a party member shadowing the leader with a menu open steps with
// no break-off; the menu stays open (spec 1.3 step 6).
func TestFollowShadow_AShadowingPartyMemberWithAMenuOpenIsNotBrokenOff(t *testing.T) {
	s := newShadowScene(t)
	roomA := rooms.LoadRoom(shadowRoomA)
	s.place(shadowPlayer, true, s.roomB)
	s.place(shadowPlayer, false, roomA)
	p := parties.New(shadowQuarryUser)
	require.True(t, p.InvitePlayer(shadowSlyUser))
	require.True(t, p.AcceptInvite(shadowSlyUser))
	t.Cleanup(p.Disband)
	s.shadowTarget(s.sly(shadowPlayer), shadowPlayer, false, true, true)
	_, ok := s.slyUser.OpenMenu(menu.Menu{Entries: []menu.Entry{{Id: "a", Label: "A"}}}, menu.Session{})
	require.True(t, ok, "fixture: a menu is open")

	follow.OnRoomChange(walkEvent(shadowPlayer, true, shadowRoomA, shadowRoomB))

	require.Equal(t, []string{"north"}, s.queued(shadowPlayer))
	require.True(t, s.slyUser.HasOpenMenu(), "no break-off for a shadower")
}

// Spec 1.3 step 1 and 1.6: a shadower steps after a walk only. A flee or a
// move that is not a walk leaves it where it is, shadow kept, no cooldown.
func TestFollowShadow_AFleeOrAMoveThatIsNotAWalkStepsNoShadower(t *testing.T) {
	for _, cause := range []events.MoveCause{events.CauseFlee, events.CauseOther} {
		for _, mover := range shadowKinds {
			for _, shadower := range shadowKinds {
				t.Run(fmt.Sprintf("cause %v, %s mover, %s shadower", cause, mover, shadower), func(t *testing.T) {
					s := newShadowScene(t)
					s.place(mover, true, s.roomB)
					s.place(shadower, false, rooms.LoadRoom(shadowRoomA))
					c := s.sly(shadower)
					s.shadowTarget(c, mover, false, true, true)
					evt := moveEvent(mover, true, shadowRoomA, shadowRoomB)
					evt.Cause = cause

					follow.OnRoomChange(evt)

					require.Empty(t, s.queued(shadower), "no step")
					require.False(t, shadowEnded(c), "the shadow is kept")
					require.Zero(t, shadowCooldown(c))
				})
			}
		}
	}
}

// Decisions table: a stale shadow on the mover (condition gone) is cleared
// when a walk or a flee leaves by an exit, and kept by a move that is not a
// walk. A player mover, so the flee reaches the exit lookup.
func TestFollowShadow_AStaleShadowIsClearedByAWalkOrAFleeOnly(t *testing.T) {
	for _, tc := range []struct {
		cause   events.MoveCause
		cleared bool
	}{{events.CauseWalk, true}, {events.CauseFlee, true}, {events.CauseOther, false}} {
		for _, shadower := range shadowKinds {
			t.Run(fmt.Sprintf("cause %v, %s shadower", tc.cause, shadower), func(t *testing.T) {
				s := newShadowScene(t)
				s.place(shadowPlayer, true, s.roomB)
				s.place(shadower, false, rooms.LoadRoom(shadowRoomA))
				c := s.sly(shadower)
				s.shadowTarget(c, shadowPlayer, false, false, true) // stale: no condition 87
				evt := moveEvent(shadowPlayer, true, shadowRoomA, shadowRoomB)
				evt.Cause = tc.cause

				follow.OnRoomChange(evt)

				userId, _ := actions.ShadowTargetOf(c)
				require.Equal(t, tc.cleared, userId == 0, "cleared")
				require.Empty(t, s.queued(shadower), "a stale shadower never steps")
			})
		}
	}
}
