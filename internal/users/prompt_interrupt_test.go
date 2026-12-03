package users

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/prompt"
	"github.com/GoMudEngine/GoMud/internal/state"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/state/position"
)

// #375 phase 0, Task 15 review: a player may open a non-modal prompt while
// already sitting (mail while resting). It closes only on a NEW interrupt,
// not on any push while the same rule holds. A fight is different: no
// question opens in one, and one starting drops any question (plan 3c O1).

func sitDown(t *testing.T, u *UserRecord) {
	t.Helper()
	if err := u.Character.Position.Inner().TransitionTo(position.Sitting, state.TransitionReason{}); err != nil {
		t.Fatalf("transition to Sitting: %v", err)
	}
}

func standUp(t *testing.T, u *UserRecord) {
	t.Helper()
	if err := u.Character.Position.Inner().TransitionTo(position.Standing, state.TransitionReason{}); err != nil {
		t.Fatalf("transition to Standing: %v", err)
	}
}

func startCombat(t *testing.T, u *UserRecord) {
	t.Helper()
	if err := u.Character.CombatPhase.TransitionToEngaging(combatphase.EngagingData{Target: state.ActorRef{MobInstanceId: 7}}, state.TransitionReason{}); err != nil {
		t.Fatalf("transition to Engaging: %v", err)
	}
	if !u.Character.IsInCombat() {
		t.Fatal("fixture not in combat")
	}
}

func nonModalPrompt(u *UserRecord) {
	p, _ := u.StartPrompt("mail", "Bob")
	p.NonModal = true
	p.SetAsideLine = "You set your unsent mail aside."
	p.AskConfirm("Send?", "Yes, send it", "No")
}

func TestNonModalPrompt_OpenedSittingSurvivesAPushWhileStillSitting(t *testing.T) {
	u := menuUser()
	sitDown(t, u)
	nonModalPrompt(u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() == nil {
		t.Fatal("a prompt opened while sitting closed on an unrelated push")
	}
}

func TestNonModalPrompt_OpenedSittingClosesWhenCombatStarts(t *testing.T) {
	u := menuUser()
	sitDown(t, u)
	nonModalPrompt(u)
	events.DrainQueuedMessagesForTest(u.UserId)
	startCombat(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() != nil {
		t.Fatal("combat is a new interrupt and must close the prompt")
	}
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	if !strings.Contains(out, "You set your unsent mail aside.") {
		t.Fatalf("interrupt close did not speak the set-aside line: %q", out)
	}
}

// Owner ruling 2026-10-20: off their feet is not a gate for audio
// interactions, so sitting down never closes a prompt.
func TestNonModalPrompt_OpenedStandingSurvivesSitting(t *testing.T) {
	u := menuUser()
	nonModalPrompt(u)
	sitDown(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() == nil {
		t.Fatal("sitting is not an interrupt")
	}
}

func TestNonModalPrompt_StandAndSitAgainIsNotAnInterrupt(t *testing.T) {
	u := menuUser()
	sitDown(t, u)
	nonModalPrompt(u)
	standUp(t, u)
	u.CheckMenuInterrupts()
	sitDown(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() == nil {
		t.Fatal("sitting down again after standing is not an interrupt")
	}
}

func TestNonModalPrompt_RoomChangeAlwaysCloses(t *testing.T) {
	u := menuUser()
	sitDown(t, u)
	nonModalPrompt(u)
	u.CloseMenusForRoomChange()
	if u.GetPrompt() != nil {
		t.Fatal("a room change must close a non-modal prompt")
	}
}

func TestRoutePromptInput_NonAnswerSpeaksTheSetAsideLineFirst(t *testing.T) {
	u := menuUser()
	nonModalPrompt(u)
	events.DrainQueuedMessagesForTest(u.UserId)
	next, had := u.RoutePromptInput("north", true)
	if next != "north" || !had || u.GetPrompt() != nil {
		t.Fatalf("next %q had %v prompt %v", next, had, u.GetPrompt())
	}
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	if !strings.Contains(out, "You set your unsent mail aside.") {
		t.Fatalf("set-aside line missing: %q", out)
	}
}

func TestRoutePromptInput_NoSetAsideLineSaysNothing(t *testing.T) {
	u := menuUser()
	p, _ := u.StartPrompt("guild", "disband")
	p.NonModal = true
	p.AskMenu(menu.Confirm("Disband?", "Yes, disband it", "No, keep it"))
	events.DrainQueuedMessagesForTest(u.UserId)
	u.RoutePromptInput("north", true)
	if out := events.DrainQueuedMessagesForTest(u.UserId); len(out) != 0 {
		t.Fatalf("expected silence, got %q", out)
	}
}

// Plan 3c O1, K23: StartPrompt refuses in a fight with the line every
// combat refusal says, opens nothing and signals nothing.
func TestStartPrompt_RefusedInAFight(t *testing.T) {
	u := menuUser()
	startCombat(t, u)
	events.DrainQueuedMessagesForTest(u.UserId)
	events.DrainQueuedMenuChangedForTest(u.UserId)
	p, isNew := u.StartPrompt("password", "")
	if p != nil || isNew {
		t.Fatalf("a question opened in a fight: %v, %v", p, isNew)
	}
	if u.GetPrompt() != nil {
		t.Fatal("a prompt is open after the refusal")
	}
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	if !strings.Contains(out, "You can't do that while fighting.") {
		t.Fatalf("the refusal line is missing: %q", out)
	}
	if n := len(events.DrainQueuedMenuChangedForTest(u.UserId)); n != 0 {
		t.Fatalf("a refusal signalled the deck %d times", n)
	}
}

// Plan 3c O1, K26: a fight drops a modal question too, with the close's own
// line; nothing of it is left to answer.
func TestModalPrompt_ClosesWhenCombatStarts(t *testing.T) {
	u := menuUser()
	p, _ := u.StartPrompt("password", "")
	p.Ask("Enter your new password:", []string{})
	events.DrainQueuedMessagesForTest(u.UserId)
	startCombat(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() != nil {
		t.Fatal("a modal question survived a fight starting")
	}
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	if !strings.Contains(out, "You break off as the fight begins.") {
		t.Fatalf("the break-off line is missing: %q", out)
	}
	if next, had := u.RoutePromptInput("hunter2", true); had || next != "hunter2" {
		t.Fatalf("the dropped question took an answer: %q, %v", next, had)
	}
}

// Plan 3c O1: nothing changes out of a fight. A modal question still
// survives being busy (characterisation: green before and after).
func TestModalPrompt_SurvivesBusyOutOfAFight(t *testing.T) {
	u := menuUser()
	p, _ := u.StartPrompt("password", "")
	p.Ask("Enter your new password:", []string{})
	startCrafting(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() == nil {
		t.Fatal("busy closed a modal question out of a fight")
	}
}

// maskedPassword opens password's first question, masked as password.go
// asks it, and syncs the mask as processInput's deferred call does.
func maskedPassword(t *testing.T, u *UserRecord) {
	t.Helper()
	p, _ := u.StartPrompt("password", "")
	p.Ask("What is your current password?", []string{}).MaskInput()
	u.SyncTextMask()
	if !u.InputMasked() {
		t.Fatal("premise: the password question masks the input")
	}
}

// Plan 3c K23: a prompt still open in a fight (no busy push dropped it) is
// dropped when its own answer re-runs the command; StartPrompt never hands
// it back, so it cannot refuse its answers for good. Its answer was the
// line in flight, so nothing is set aside (K31).
func TestStartPrompt_InAFightDropsAPromptThatOutlivedTheStart(t *testing.T) {
	u := menuUser()
	maskedPassword(t, u)
	startCombat(t, u) // no CheckMenuInterrupts: the prompt outlives the start
	events.DrainQueuedMessagesForTest(u.UserId)
	if again, _ := u.StartPrompt("password", ""); again != nil {
		t.Fatal("the open prompt was handed back in a fight")
	}
	if u.GetPrompt() != nil {
		t.Fatal("the prompt is still open, so every answer would be refused")
	}
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	for _, want := range []string{"You break off as the fight begins.", "You can't do that while fighting."} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q: %q", want, out)
		}
	}
	if u.InputMasked() {
		t.Fatal("the drop under its own answer left the input masked")
	}
	if u.DiscardSecretLine() {
		t.Fatal("the drop under its own answer set the next line aside")
	}
}

// Plan 3c K23, K31: StartPrompt's own in-fight drop clears only a flag its
// own close set. A set-aside already pending from an earlier drop (the
// password still half typed in the box) survives it.
func TestStartPrompt_InAFightLeavesAnEarlierSetAsidePending(t *testing.T) {
	u := menuUser()
	maskedPassword(t, u)
	startCombat(t, u)
	u.CheckMenuInterrupts() // the fight drops the password: a set-aside is pending
	if !u.InputMasked() {
		t.Fatal("premise: the set-aside keeps the input masked")
	}
	// A question that outlived the fight's start (no busy push dropped it).
	u.sessionMu.Lock()
	u.activePrompt = prompt.New("guild", "disband")
	u.sessionMu.Unlock()
	if again, _ := u.StartPrompt("guild", "disband"); again != nil {
		t.Fatal("premise: StartPrompt refuses in a fight")
	}
	if !u.DiscardSecretLine() {
		t.Fatal("StartPrompt's drop cleared a set-aside an earlier drop left pending")
	}
}

// Plan 3c K23, K31: StartPrompt's in-fight drop ends the set-aside only when
// the line in hand answers the open prompt, which then re-runs the same
// command. A different command reaching StartPrompt (an engine re-run, not a
// typed line) did not consume the half-typed password, so the set-aside its
// close starts stays pending and the input stays masked.
func TestStartPrompt_InAFightADifferentPromptKeepsTheSetAside(t *testing.T) {
	u := menuUser()
	maskedPassword(t, u)
	startCombat(t, u) // no CheckMenuInterrupts: the prompt outlives the start
	if again, _ := u.StartPrompt("guild", "disband"); again != nil {
		t.Fatal("premise: StartPrompt refuses in a fight")
	}
	if u.GetPrompt() != nil {
		t.Fatal("premise: the open password question was dropped")
	}
	if !u.InputMasked() {
		t.Fatal("a different prompt's refusal unmasked the half-typed password")
	}
	if !u.DiscardSecretLine() {
		t.Fatal("a different prompt's refusal ended the set-aside")
	}
}

// Plan 3c K31: a fight dropping a masked question sets the next typed line
// aside, once, and keeps the input masked until it arrives.
func TestModalPrompt_AMaskedDropSetsTheNextTypedLineAside(t *testing.T) {
	u := menuUser()
	maskedPassword(t, u)
	startCombat(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() != nil {
		t.Fatal("premise: the fight dropped the question")
	}
	if !u.InputMasked() {
		t.Fatal("the input unmasked before the line in flight arrived")
	}
	events.DrainQueuedMessagesForTest(u.UserId)
	if !u.DiscardSecretLine() {
		t.Fatal("the next typed line was not set aside")
	}
	out := strings.Join(events.DrainQueuedMessagesForTest(u.UserId), "\n")
	if !strings.Contains(out, SecretLineAsideLine) {
		t.Fatalf("the set-aside line is missing: %q", out)
	}
	u.SyncTextMask()
	if u.InputMasked() {
		t.Fatal("the input stayed masked after the line was set aside")
	}
	if u.DiscardSecretLine() {
		t.Fatal("a second line was set aside")
	}
}

// Plan 3c K31: telnet redraws the prompt after every line it receives (a
// combat line, say), with what the player has typed so far after it. While
// the input is masked (a password question, or a set-aside pending after a
// fight dropped one) that text is drawn as the echo draws it, one * a
// letter, and no completion is suggested from it.
func TestCommandPromptBody_MaskedUnsentTextStaysMasked(t *testing.T) {
	u := menuUser()
	maskedPassword(t, u)
	u.SetUnsentText("hunter2", "hunter22")
	body := u.CommandPromptBody()
	if strings.Contains(body, "hunter2") {
		t.Fatalf("the half-typed password was redrawn in clear: %q", body)
	}
	if !strings.Contains(body, "*******") {
		t.Fatalf("the half-typed password is not drawn masked: %q", body)
	}

	startCombat(t, u)
	u.CheckMenuInterrupts() // the fight drops the question; the set-aside keeps the mask
	if body := u.CommandPromptBody(); strings.Contains(body, "hunter2") {
		t.Fatalf("after the drop the half-typed password was redrawn in clear: %q", body)
	}

	u.DiscardSecretLine()
	u.SyncTextMask()
	u.SetUnsentText("look", "")
	if body := u.CommandPromptBody(); !strings.Contains(body, "look") {
		t.Fatalf("unmasked, the typed text is drawn as typed: %q", body)
	}
}

// Plan 3c K31: a fight dropping a question that was not masked sets nothing
// aside: the next line runs as K27 says.
func TestNonModalPrompt_AnUnmaskedDropSetsNothingAside(t *testing.T) {
	u := menuUser()
	nonModalPrompt(u)
	u.SyncTextMask()
	startCombat(t, u)
	u.CheckMenuInterrupts()
	if u.GetPrompt() != nil {
		t.Fatal("premise: the fight dropped the question")
	}
	if u.DiscardSecretLine() {
		t.Fatal("an unmasked question's drop set a line aside")
	}
}
