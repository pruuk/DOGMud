package main

import (
	"testing"

	"github.com/GoMudEngine/GoMud/internal/questengine"
)

// Actions done early (spec 2026-12-09), through the game's own doors: the
// quest door, the bridge, the saved character and the ring's room tree.

// ringFlee asks The Proving's room tree about a flee; true means refused.
// The same probe as TestSmoke_FleeInTheRingWaitsForTheLesson.
func ringFlee(w *spineWalk) bool {
	w.npc(spineDewey)
	w.npc(9614)
	return w.fleeRefusedInTheRing()
}

// Malia's case: a trip done while Dewey asks for the attack (two lessons
// early) waits through the attack, counts the moment the spike lands, and
// the ring then lets the flee through.
func TestSmoke_Quest28TripDoneDuringTheAttackLesson(t *testing.T) {
	w := newSpineWalk(t)
	w.npc(spineDewey)
	w.offer(spineDewey, "waking_offer", "28-start")
	w.lessonsTo("considered")

	w.succeeded("trip")
	w.step(28, "considered", "a trip before the attack")
	if !w.user.Character.RemembersEarly("28-tripped") {
		t.Fatalf("the early trip is not remembered: %v", w.user.Character.QuestEarly)
	}
	if !ringFlee(w) {
		t.Fatal("premise: the ring lets a flee through before the trip counts")
	}

	w.npc(9614)
	w.typed("attack", "effigy")
	w.step(28, "attacked", "the attack, with the trip remembered")
	if !w.user.Character.RemembersEarly("28-tripped") {
		t.Fatal("the trip was dropped before its step opened")
	}

	w.succeeded("cast", questengine.Target{Noun: "conviction-spike"})
	w.step(28, "tripped", "the spike, with the trip done early")
	if w.user.Character.RemembersEarly("28-tripped") {
		t.Fatal("the trip is still remembered after it counted")
	}
	if ringFlee(w) {
		t.Fatal("the ring refused the flee after the early trip counted")
	}
}

// The worst case: every Proving lesson after the consider done early, in
// reverse, then the consider. One step start counts the attack, the spike
// and the trip, and the flee goes through.
func TestSmoke_Quest28EveryProvingLessonDoneEarly(t *testing.T) {
	w := newSpineWalk(t)
	w.npc(spineDewey)
	w.offer(spineDewey, "waking_offer", "28-start")
	w.lessonsTo("asked")

	w.succeeded("warcry")
	w.issued("conditions", "")
	w.issued("cooldowns", "")
	w.step(28, "asked", "three Proving lessons before the ring")

	w.walkTo(6262)
	w.step(28, "checked_cooldowns", "walking into The Proving")
	if !ringFlee(w) {
		t.Fatal("premise: the ring lets a flee through before the lessons")
	}

	w.succeeded("trip")
	w.succeeded("cast", questengine.Target{Noun: "conviction-spike"})
	w.npc(9614)
	w.typed("attack", "effigy")
	w.step(28, "checked_cooldowns", "the trip, spike and attack done early")
	for _, tok := range []string{"28-attacked", "28-cast_spike", "28-tripped"} {
		if !w.user.Character.RemembersEarly(tok) {
			t.Fatalf("remembered %v, want the attack, the spike and the trip", w.user.Character.QuestEarly)
		}
	}
	if got := len(w.user.Character.QuestEarly); got != 3 {
		t.Fatalf("remembered %v, want only the attack, the spike and the trip", w.user.Character.QuestEarly)
	}

	w.npc(9614)
	w.typed("consider", "effigy")
	w.step(28, "tripped", "the consider, with the rest done early")
	if len(w.user.Character.QuestEarly) != 0 {
		t.Fatalf("remembered after counting: %v", w.user.Character.QuestEarly)
	}
	if ringFlee(w) {
		t.Fatal("the ring refused the flee after the burst")
	}
}

// look hands typed before the bare look, through the real look command: one
// look counts the look lesson and the hands lesson.
func TestSmoke_Quest28LookHandsBeforeTheBareLook(t *testing.T) {
	w := newSpineWalk(t)
	w.npc(spineDewey)
	w.offer(spineDewey, "waking_offer", "28-start")
	w.lessonsTo("hinted")

	w.typed("look", "hands")
	w.step(28, "examined", "look hands before a bare look")
	if len(w.user.Character.QuestEarly) != 0 {
		t.Fatalf("remembered after counting: %v", w.user.Character.QuestEarly)
	}
}

// A say before the speaking room counts as the player walks in.
func TestSmoke_Quest28SayBeforeTheSpeakingRoom(t *testing.T) {
	w := newSpineWalk(t)
	w.npc(spineDewey)
	w.offer(spineDewey, "waking_offer", "28-start")
	w.lessonsTo("helped")

	w.succeeded("say")
	w.step(28, "helped", "a say before the speaking room")
	if !w.user.Character.RemembersEarly("28-said") {
		t.Fatalf("the early say is not remembered: %v", w.user.Character.QuestEarly)
	}
	w.walkTo(6261)
	w.step(28, "said", "walking into the speaking room")
	if len(w.user.Character.QuestEarly) != 0 {
		t.Fatalf("remembered after counting: %v", w.user.Character.QuestEarly)
	}
}
