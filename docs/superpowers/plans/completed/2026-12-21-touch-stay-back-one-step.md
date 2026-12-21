# Touch: a menu with nothing left goes back one step (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** On the touch deck, when a press empties the menu it was made in (the last potion quaffed, the only torch dropped), the deck shows the menu above it and no longer jumps to the top.

**Architecture:** One change in `buttons.RefreshStay`, the one place a stay level is rebuilt after its press ran. When the rebuild fails, it builds the level `backOf` names (the level Back would open, so rolled-up and skipped levels are passed over) and sends it with the old level's `seq` and `parent`, which the client already takes as a refresh. No provider and no client code changes.

**Tech Stack:** Go, testify; one JS test.

Issue: #779 (touch arc). Found by the review of plan 3b-2c (`docs/superpowers/plans/2026-12-21-touch-command-bar-3b2c-items.md`), which builds on this one. Status: waiting for the owner's approval. Branch: `feature/touch-back-one-step`.

## Owner ruling behind this plan

2026-12-21, asked where the deck should land when an action uses up or moves the last copy, with three options (back one step deck-wide; back one step for Items only; the top, as today): **"Back one step"**, the deck-wide rule: "a menu that stays open and has nothing left goes back one step when that step can still show, else to the top."

## Facts verified against source (master `ead2ad6fa`, 2026-12-21)

| # | Fact | Where |
|---|---|---|
| F1 | `RefreshStay` rebuilds the open stay level after its press ran, with the seq and parent it was opened with. A rebuild that fails answers Reset. A level whose room or state changed is expired and answers Reset | `internal/buttons/level.go` `RefreshStay` |
| F2 | `backOf(ctx, d)` is the level Back opens from `d`: the nearest level above that was shown, passing over one that was rolled up or skipped or would be skipped now. It reports false when none is left | `internal/buttons/rollup.go:87-92` |
| F3 | The client takes a Level as a refresh of the open stay level when its seq and parent match and no Open is pending, and keeps the page it was on | `_datafiles/html/public/static/js/touchdeck.js` `levelIn` (860-873) |
| F4 | gmcp calls `RefreshStay` after a stay press's line ran, and a Reset is sent with no text | `modules/gmcp/gmcp.Buttons.go:478`; `gmcp.ButtonPress.go` `answerReset` |
| F5 | Companions' comment states today's rule: "a stay rebuild that no longer builds resets" | `internal/usercommands/touch_companions.go:139` |
| F6 | Dismiss asks a yes/no question first. A question is its own deck state, so the open level expires when it opens | `internal/buttons/state.go` `StateOf`; `dismiss.go` |

**Dry run.** The diff below is the code that ran in `C:\Users\Calabe Davis\workspace\worktrees\DOGMud-touch-back-step` (local commit `29e852f3e`, not pushed). `go build ./...` was clean and `go test` passed for `internal/buttons`, `internal/usercommands`, `internal/guards` and `modules/gmcp`. Five deliberate breaks each failed a test (Task 3). Not yet run: the whole suite and lint on this branch alone, the isolated boot check, skeptics on the finished work, the hands-on.

## What the player sees

| Where | Today | After |
|---|---|---|
| More > Recover > Quaff, the last potion | The top deck | Recover's menu |
| More > Recover > Eat or drink, the last food | The top deck | Recover's menu |
| Shop > Sell, the last thing you can sell | The top deck | The shop's menu |
| Storage > Put in or Take out, the last one | The top deck | Storage's menu |
| Any menu whose press leaves it something to show | It stays | It stays, unchanged |
| Dismiss a companion | The yes/no question, then the top deck | The same. The question takes the screen, so no menu is open to go back from |

Recover and Companions are tested on the real deck; Sell and Storage follow from the same rule, since every menu that stays open is rebuilt in the one place. A menu above that holds one choice and was passed over on the way in is passed over on the way back, as the Back button passes it.

## Decisions taken without asking

| Decision | Why | If it is wrong |
|---|---|---|
| After Dismiss's question the deck is at the top, as today. My example to the owner ("after Dismiss you land on the Companions list") was wrong | The question is its own state and the level expires with it (F6). Returning to a list after a question is a second mechanism | Build it as its own slice |
| The level above is sent as a refresh of the level that went (same seq and parent) | The client already takes that (F3); no client change and no new message | A new message kind |
| Taps still waiting from the emptied menu do not run against the menu above | They were aimed at buttons that are gone | Carry them |
| The client keeps the page number it was on | Its existing refresh rule; pages wrap | Reset to page one |
| Back's own rule decides the landing, so with two companions and one gone the landing is More, since a list of one is passed over | One rule for Back and for this (F2) | Stop on a list of one |

## Files

| File | Change |
|---|---|
| `internal/buttons/level.go` | `RefreshStay` steps back |
| `internal/buttons/stay_back_test.go` (new) | Six probe tests |
| `internal/usercommands/touch_stay_back_test.go` (new) | Recover, Companions, Dismiss's question |
| `internal/usercommands/touch_companions.go`, `touch_companions_test.go` | The comment of F5; one expectation |
| `tools/jstest/touchdeck-buttons.test.js` | The client takes the level above as a refresh |
| Docs | `PATCH_NOTES.md`, `README.md`, three `context.md` files |

Rules for every task: edit with the Edit and Write tools only; `git add` by path; no stash; commit messages end with the co-author line.

## Task 1: the rule and its probe tests

- [ ] **Step 1: Write the tests** (`internal/buttons/stay_back_test.go`, new)

```go
package buttons

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// stayMenus registers Interact with the levels of m, keyed by their path;
// a level two steps down stays open, as an item's actions do. A level with
// nothing in it does not build.
func stayMenus(t *testing.T, m map[string][]Item) {
	t.Helper()
	menuFunc(t, func(path string) (LevelFace, bool) {
		items, ok := m[path]
		return LevelFace{Items: items, Stay: strings.Contains(path, `/`)}, ok && len(items) > 0
	})
}

// buttonOf is lv's button labelled label.
func buttonOf(t *testing.T, lv Level, label string) Button {
	t.Helper()
	for _, b := range lv.Items {
		if b.Label == label {
			return b
		}
	}
	t.Fatalf("no %q in %v", label, labelsOf(lv))
	return Button{}
}

// stayOpen opens Interact > path... and notes one press in the last level,
// which must stay; it returns the last level.
func stayOpen(t *testing.T, ctx *Context, path ...string) Level {
	t.Helper()
	lv := openInteract(t, ctx, 1)
	for _, step := range path {
		lv = openOn(t, ctx, buttonOf(t, lv, step).Id)
	}
	require.True(t, lv.Stay, "premise: %s stays open", strings.Join(path, ` > `))
	NoteStay(ctx.User.UserId)
	return lv
}

// Owner 2026-12-21 ("Back one step"): a stay level the press left unbuilt
// comes back as the level above it, with the stay level's seq and parent
// (so the client takes it as the refresh) and that level's own Back.
func TestStayBack_AGoneLevelLandsOnTheOneAbove(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`bag`)}, `bag`: {pick(`a`), pick(`b`)},
		`bag/a`: {act(`drop a`)}, `bag/b`: {act(`drop b`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	a := stayOpen(t, ctx, `bag`, `a`)
	delete(m, `bag/a`)
	m[`bag`] = []Item{pick(`b`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, res.Reset, "the level above still builds")
	require.Equal(t, []string{`b`}, labelsOf(res.Level))
	require.Equal(t, a.Seq, res.Level.Seq, "the stay level's seq, so the client takes it")
	require.Equal(t, a.Parent, res.Level.Parent, "and its parent")
	require.NotNil(t, res.Level.Back)
	require.Equal(t, `Back to Interact`, res.Level.Back.Aria)
	require.False(t, res.Level.Stay, "premise: the level above does not stay")
	require.Equal(t, []string{`look`, `bag`}, labelsOf(openOn(t, ctx, res.Level.Back.Id)), "its Back is current")
}

// The level above that does not build either: the top, as before.
func TestStayBack_AGoneLevelWithNothingAboveResets(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`bag`)}, `bag`: {pick(`a`)}, `bag/a`: {act(`drop a`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	stayOpen(t, ctx, `bag`, `a`)
	delete(m, `bag/a`)
	delete(m, `bag`)
	m[``] = []Item{act(`look`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.True(t, res.Reset)
}

// A first level that stays and no longer builds has no level above it: the
// top.
func TestStayBack_AFirstLevelResets(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	items := []Item{act(`quaff`)}
	t.Cleanup(RegisterForTest(FuncProvider{SlotName: RoleInteract,
		FaceFunc: func(*Context) (Face, bool) { return Face{Label: `Interact`, Opens: true}, true },
		LevelFunc: func(*Context, Descriptor) (LevelFace, bool) {
			return LevelFace{Items: items, Stay: true}, len(items) > 0
		}}))
	ctx := ctxFor(viewer, room, upright)
	require.True(t, openInteract(t, ctx, 1).Stay, "premise")
	NoteStay(viewer.UserId)
	items = nil
	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.True(t, res.Reset)
}

// A stay level that still builds is rebuilt in place, as before.
func TestStayBack_ALevelThatStillBuildsIsRebuilt(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`bag`)}, `bag`: {pick(`a`), pick(`b`)},
		`bag/a`: {act(`eat a`), act(`drop a`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	a := stayOpen(t, ctx, `bag`, `a`)
	m[`bag/a`] = []Item{act(`drop a`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, res.Reset)
	require.Equal(t, []string{`drop a`}, labelsOf(res.Level))
	require.Equal(t, a.Seq, res.Level.Seq)
	require.True(t, res.Level.Stay)
	require.Equal(t, `Back to bag`, res.Level.Back.Aria)
}

// A level above that was rolled up (a group of one, never shown) is passed
// over as Back passes it: the landing is the level the player saw.
func TestStayBack_ARolledUpLevelIsPassedOver(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), group(`bag`)}, `bag`: {pick(`a`)}, `bag/a`: {act(`drop a`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	require.Equal(t, []string{`look`, `a`}, labelsOf(openInteract(t, ctx, 1)), "premise: bag rolls up")
	a := stayOpen(t, ctx, `a`)
	require.Equal(t, `Back to Interact`, a.Back.Aria, "premise: Back passes over bag")
	delete(m, `bag/a`)
	m[`bag`] = []Item{pick(`c`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, res.Reset)
	require.Equal(t, []string{`look`, `c`}, labelsOf(res.Level), "Interact, with bag rolled up again")
	require.Nil(t, res.Level.Back, "the first level: Back is the client's own")
}

// The presses still waiting were made in the level that went: none of them
// rebuilds the level above.
func TestStayBack_WaitingPressesDoNotCarryUp(t *testing.T) {
	viewer, room := deckFixture(t, 60)
	m := map[string][]Item{``: {act(`look`), pick(`bag`)}, `bag`: {pick(`a`), pick(`b`)},
		`bag/a`: {act(`drop a`)}, `bag/b`: {act(`drop b`)}}
	stayMenus(t, m)
	ctx := ctxFor(viewer, room, upright)
	stayOpen(t, ctx, `bag`, `a`)
	NoteStay(viewer.UserId)
	delete(m, `bag/a`)
	m[`bag`] = []Item{pick(`b`)}

	res, ok := RefreshStay(ctx.Fresh())
	require.True(t, ok)
	require.False(t, res.Reset, "premise")
	_, ok = RefreshStay(ctx.Fresh())
	require.False(t, ok)
}
```

- [ ] **Step 2: Run** `go test ./internal/buttons/ -run TestStayBack -count=1`. Expected: `AGoneLevelLandsOnTheOneAbove`, `ARolledUpLevelIsPassedOver` and `WaitingPressesDoNotCarryUp` fail (Reset where a level is expected).
- [ ] **Step 3: Apply**

```diff
diff --git a/internal/buttons/level.go b/internal/buttons/level.go
--- a/internal/buttons/level.go
+++ b/internal/buttons/level.go
@@ -436,6 +436,15 @@ func NoteStay(userId int) {
 // events.CmdButtonStay), with the seq and parent it was opened with
 // (P1). ok is false when no noted press is waiting. A level whose room or
 // state has gone is expired and answers Reset.
+//
+// A level the press left unbuilt (Dismiss took the companion it was for, a
+// Quaff the last potion) goes back one step (owner ruling 2026-12-21, "Back
+// one step"): the level Back would open from it (backOf, so a level rolled
+// up or skipped is passed over as Back passes it) comes back with the same
+// seq and parent, which the client takes as this level's refresh. When that
+// level does not build either, or there is none above, the answer is Reset,
+// the top. The presses still waiting were made in the level that went, so
+// none carries to the one above.
 func RefreshStay(ctx *Context) (OpenResult, bool) {
 	uid := ctx.User.UserId
 	mu.Lock()
@@ -456,7 +465,13 @@ func RefreshStay(ctx *Context) (OpenResult, bool) {
 		return resetResult(), true
 	}
 	res := buildLevel(ctx, lv.desc, lv.seq, lv.parent)
-	if !res.Reset && left > 0 {
+	if res.Reset {
+		if up, ok := backOf(ctx, lv.desc); ok {
+			return buildLevel(ctx, up, lv.seq, lv.parent), true
+		}
+		return res, true
+	}
+	if left > 0 {
 		// The rebuilt level is the same level for the presses still waiting.
 		mu.Lock()
 		if h := heldBy[uid]; h != nil && h.level != nil && h.level.stay {
```

- [ ] **Step 4: Run** `go test ./internal/buttons/... -count=1`. Expected: pass.
- [ ] **Step 5: Commit** `feat(touch): a stay level with nothing left goes back one step (#779)`

## Task 2: the real deck, and the client

- [ ] **Step 1: Apply**

```diff
diff --git a/internal/usercommands/touch_companions.go b/internal/usercommands/touch_companions.go
--- a/internal/usercommands/touch_companions.go
+++ b/internal/usercommands/touch_companions.go
@@ -135,8 +135,11 @@ func actionWords(lf buttons.LevelFace) string {
 // key. Dismiss's line opens dismiss's own yes/no question, which the deck
 // shows as choice buttons. The level stays open, so Assist relabels in
 // place; once a dismiss went through, the rebuild finds the list changed,
-// companionAt refuses the path, and the client goes back to the top (a
-// stay rebuild that no longer builds resets).
+// companionAt refuses the path, and the deck goes back one step
+// (buttons.RefreshStay, owner 2026-12-21): to the Companions list, past it
+// to More when it holds one companion, or to the top when none is left. In
+// play Dismiss's question takes the deck first (a state change), so that
+// rebuild only runs when the level outlived the question.
 func companionActions(ci *characters.CompanionInfo, ref, key string, fighting bool) buttons.LevelFace {
 	held := holdsCompanion(key)
 	assist := buttons.Item{Key: `assist on`, Label: `Assist: off`,
diff --git a/internal/usercommands/touch_companions_test.go b/internal/usercommands/touch_companions_test.go
--- a/internal/usercommands/touch_companions_test.go
+++ b/internal/usercommands/touch_companions_test.go
@@ -99,7 +99,9 @@ func TestCompanions_TwinsAStalePressIsRefused(t *testing.T) {
 // A double tap on Dismiss sends one companion away, never its twin: the
 // first press asks (the deck goes to the question, J55); the second press
 // on the old button is refused there; Yes dismisses #1 alone, and the old
-// level does not come back (the rebuild finds the list changed, J42).
+// level does not come back (the rebuild finds the list changed, J42): the
+// deck goes back one step (owner 2026-12-21), past the list of one twin, to
+// More.
 func TestCompanions_DismissTwiceInARowTakesOne(t *testing.T) {
 	user, room := edqScene(t)
 	forgetDeck(t, user)
@@ -117,7 +119,9 @@ func TestCompanions_DismissTwiceInARowTakesOne(t *testing.T) {
 	require.Len(t, user.Character.Companions, 1, "one twin is left")
 	buttons.NoteStay(user.UserId)
 	refreshed, ok := buttons.RefreshStay(ctx.Fresh())
-	require.True(t, !ok || refreshed.Reset, "the old level does not come back")
+	require.True(t, ok)
+	require.False(t, refreshed.Reset, "More still builds")
+	require.Contains(t, levelLabels(refreshed.Level), "Companions", "the old level does not come back: More does")
 }
 
 // B31: a companion's buttons are refused once it is gone, never run on
diff --git a/internal/usercommands/touch_stay_back_test.go b/internal/usercommands/touch_stay_back_test.go
new file mode 100644
--- /dev/null
+++ b/internal/usercommands/touch_stay_back_test.go
@@ -0,0 +1,125 @@
+package usercommands
+
+import (
+	"testing"
+
+	"github.com/GoMudEngine/GoMud/internal/buttons"
+	"github.com/GoMudEngine/GoMud/internal/characters"
+	"github.com/GoMudEngine/GoMud/internal/items"
+	"github.com/stretchr/testify/require"
+)
+
+// stayPress presses the button of lv whose aria starts with aria, as the
+// deck does: the press must be a stay press, it is noted, and its line runs.
+func stayPress(t *testing.T, ctx *buttons.Context, lv buttons.Level, aria string) {
+	t.Helper()
+	res := buttons.Press(ctx.Fresh(), buttonByAria(t, lv, aria).Id, false)
+	require.True(t, res.OK, "%s presses", aria)
+	require.True(t, res.Stay, "premise: %s's level stays open", aria)
+	buttons.NoteStay(ctx.User.UserId)
+	runLine(t, ctx.User, res.Line)
+}
+
+// threeCompanions is a conjured Gravelfist, a summoned Spirit Wolf and a
+// conjured Ember Sprite.
+func threeCompanions() []characters.CompanionInfo {
+	return []characters.CompanionInfo{
+		{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured},
+		{MobId: 9901, Name: "Spirit Wolf", SourceType: characters.CompanionSummoned},
+		{MobId: 9903, Name: "Ember Sprite", SourceType: characters.CompanionConjured},
+	}
+}
+
+// Owner 2026-12-21 ("Back one step"), Recover: Quaff the last potion and the
+// Quaff list, which no longer builds, comes back as Recover, the level
+// above, with the Quaff level's seq so the client takes it.
+func TestStayBack_RecoverQuaffTheLastPotionLandsOnRecover(t *testing.T) {
+	user, room := edqScene(t)
+	forgetDeck(t, user)
+	user.Character.Items = nil
+	user.Character.PotionItems = []items.Item{items.New(edqTonicId)}
+	ctx := interactCtx(user, room)
+	quaff := openPathOn(t, ctx, buttons.RoleMore, "Recover", "Quaff")
+	stayPress(t, ctx, quaff, "Quaff ")
+	require.Empty(t, user.Character.PotionItems, "premise: the last potion is gone")
+
+	res, ok := buttons.RefreshStay(ctx.Fresh())
+	require.True(t, ok)
+	require.False(t, res.Reset, "Recover still builds")
+	require.Equal(t, quaff.Seq, res.Level.Seq)
+	require.Equal(t, quaff.Parent, res.Level.Parent)
+	require.NotNil(t, res.Level.Back)
+	require.Equal(t, "Back to More", res.Level.Back.Aria, "Recover, under More")
+	for _, b := range res.Level.Items {
+		require.NotEqual(t, "Quaff", b.Label, "no potion left to quaff")
+	}
+}
+
+// dismissFrom opens Companions > name (path, the steps the deck shows),
+// presses Dismiss, answers Yes, and returns the stay refresh.
+func dismissFrom(t *testing.T, ctx *buttons.Context, name string, path ...string) (buttons.Level, buttons.OpenResult) {
+	t.Helper()
+	lv := openPathOn(t, ctx, buttons.RoleMore, path...)
+	stayPress(t, ctx, lv, "Dismiss "+name)
+	answerPrompt(t, ctx.User, "1")
+	res, ok := buttons.RefreshStay(ctx.Fresh())
+	require.True(t, ok)
+	return lv, res
+}
+
+// Owner 2026-12-21, Companions: once Dismiss has gone through, the
+// companion's level comes back as the level Back would open from it. With
+// two left that is the Companions list. With one left the list holds one
+// companion, a menu Back passes over (it opens straight to that companion's
+// actions, #1044), so the landing is More. With none left Companions does
+// not build, so the top. The
+// question Dismiss asks is answered before the rebuild here;
+// TestStayBack_DismissAsksFirstSoTheDeckGoesToTheQuestion is the order play
+// takes.
+func TestStayBack_CompanionsDismissLandsOnTheList(t *testing.T) {
+	user, room := edqScene(t)
+	forgetDeck(t, user)
+	withCompanions(t, user, threeCompanions()...)
+	t.Cleanup(user.ClearPrompt)
+	ctx := interactCtx(user, room)
+
+	one, res := dismissFrom(t, ctx, "Gravelfist", "Companions", "Gravelfist")
+	require.Len(t, user.Character.Companions, 2, "premise: Gravelfist is gone")
+	require.False(t, res.Reset, "the list still builds")
+	require.Equal(t, one.Seq, res.Level.Seq)
+	require.Equal(t, one.Parent, res.Level.Parent)
+	require.Equal(t, []string{"Spirit Wolf", "Ember Sprite"}, levelLabels(res.Level))
+	require.Equal(t, "Back to More", res.Level.Back.Aria)
+
+	_, res = dismissFrom(t, ctx, "Spirit Wolf", "Companions", "Spirit Wolf")
+	require.Len(t, user.Character.Companions, 1, "premise")
+	require.False(t, res.Reset)
+	require.Contains(t, levelLabels(res.Level), "Companions", "More, past the list of one")
+	require.Nil(t, res.Level.Back, "More is the first level")
+
+	_, res = dismissFrom(t, ctx, "Ember Sprite", "Companions")
+	require.Empty(t, user.Character.Companions, "premise: none is left")
+	require.True(t, res.Reset, "the level above, Companions, no longer builds: the top")
+}
+
+// In play the stay refresh runs when Dismiss's line has run, and that line
+// opens Dismiss's question: the deck is in the question's state, so the
+// level expires and the deck goes to the question, as before this rule.
+// After the answer no refresh is waiting.
+func TestStayBack_DismissAsksFirstSoTheDeckGoesToTheQuestion(t *testing.T) {
+	user, room := edqScene(t)
+	forgetDeck(t, user)
+	withCompanions(t, user, threeCompanions()...)
+	t.Cleanup(user.ClearPrompt)
+	ctx := interactCtx(user, room)
+	one := openPathOn(t, ctx, buttons.RoleMore, "Companions", "Gravelfist")
+	stayPress(t, ctx, one, "Dismiss Gravelfist")
+	require.Equal(t, buttons.StatePrompt, buttons.StateOf(user), "premise: Dismiss asks")
+
+	res, ok := buttons.RefreshStay(ctx.Fresh())
+	require.True(t, ok)
+	require.True(t, res.Reset, "the level's state has gone")
+	answerPrompt(t, user, "1")
+	_, ok = buttons.RefreshStay(ctx.Fresh())
+	require.False(t, ok, "nothing waits after the answer")
+}
diff --git a/tools/jstest/touchdeck-buttons.test.js b/tools/jstest/touchdeck-buttons.test.js
--- a/tools/jstest/touchdeck-buttons.test.js
+++ b/tools/jstest/touchdeck-buttons.test.js
@@ -102,6 +102,17 @@ check('M2: the refresh ends the wait with its own hold', [refreshed.guardUntil,
 var resetWait = TD.buttonsIn(TD.afterTap(stayLv, stayPress), { state: 'free', top: [], reset: true }, T0 + 2100);
 check('M2: a stale press answered by a reset ends the wait too',
     [resetWait.guardUntil, resetWait.stayUntil], [T0 + 2100 + TD.DOUBLE_TAP_MS, 0]);
+// Owner 2026-12-21 ("Back one step"): a stay level the press left unbuilt is
+// answered by the level above it, with the stay level's seq and parent; the
+// client takes it as the refresh with no change of its own. That level does
+// not stay, so a later Level with the same seq is dropped.
+var above = lv(1, { stay: false, back: { id: 'b00000020', label: 'Back', aria: 'Back to Items', kind: 'back', home: 'fixed' },
+    items: [{ id: 'b00000021', cell: 0, label: 'Bread', aria: 'Bread', kind: 'command', home: 'fixed', opens: true }] });
+var steppedBack = TD.levelIn(TD.afterTap(stayLv, stayPress), above, 5243, T0 + 2100);
+check('back one step: the level above is taken as the refresh',
+    [steppedBack.level, steppedBack.srv.items[0].label, steppedBack.srv.back.id, steppedBack.stayUntil], ['srv', 'Bread', 'b00000020', 0]);
+check('back one step: the level above does not stay, so no later refresh is taken',
+    TD.levelIn(steppedBack, lv(1, { stay: true, items: [] }), 5243, T0 + 2200), steppedBack);
 
 check('a long press on a button without the mark is a tap', TD.tap(st0, INTERACT, T0 + 600, true, {}).open.long, false);
 var longBtn = { kind: 'srv', id: 'b00000002', long: true, longOpens: true };
```

- [ ] **Step 2: Run** `go test ./internal/usercommands/... ./modules/gmcp/... -count=1` and `node tools/jstest/touchdeck-buttons.test.js`. Expected: pass.
- [ ] **Step 3: Commit** `test(touch): back one step on Recover and Companions, and the client's refresh (#779)`

## Task 3: prove the tests can fail

Break one line, see red, undo that line. Each failed in the dry run:

| Break | Fails |
|---|---|
| The back step off | Six tests across `internal/buttons` and `internal/usercommands` |
| The plain parent in place of `backOf` | `TestStayBack_ARolledUpLevelIsPassedOver` |
| Waiting presses carried up | `TestStayBack_WaitingPressesDoNotCarryUp` |
| No state check before the rebuild | `TestStayBack_DismissAsksFirstSoTheDeckGoesToTheQuestion` |
| The client requiring the new level to stay | The new JS check |

- [ ] Every row seen red, then green; `git diff` shows no break left behind.

## Task 4: docs

- [ ] **Step 1: Apply**

```diff
diff --git a/docs/PATCH_NOTES.md b/docs/PATCH_NOTES.md
--- a/docs/PATCH_NOTES.md
+++ b/docs/PATCH_NOTES.md
@@ -1,5 +1,11 @@
 # DOGMud Patch Notes
 
+## 2026-12-21 (touch)
+
+- On the touch controls, when a button uses up the thing its menu was for,
+  you now go back one menu instead of all the way out. Quaff your last
+  potion and you are back at Recover.
+
 ## 2026-12-19 (touch and items)
 
 - On the touch controls, Sell and Appraise at a shop now list what is in your
diff --git a/docs/README.md b/docs/README.md
--- a/docs/README.md
+++ b/docs/README.md
@@ -109,6 +109,8 @@ than reading an old result:
 | [`../internal/usercommands/touch_recover.go`](../internal/usercommands/touch_recover.go) | Touch 3b-1b: More > Recover. The posture row from `postureRow` (`postureOffered`, `postureItem`, `holdsPosture`: none in a fight, where Stand is the Flee cell's), Eat or drink (`eatItem`, `eatLevel`: food and drink `eat` takes, pack first, line `eat` or `drink @pile:<key>`) and Quaff (`quaffItem`, `quaffLevel`: bandolier first). Tested by `touch_recover_test.go` (the row by position, stale and spoiled presses, every listed button taking one copy of its own stack through the real command and every carried stack the command takes being listed, asleep, in a fight). Described in `internal/usercommands/context.md` |
 | [`../internal/usercommands/touch_companions.go`](../internal/usercommands/touch_companions.go) | Touch 3b-1b: More > Companions. One button per companion named as `GetCompanion` finds it (`companionRef`, twins "<Name> #N"), each opening Look, Assist keyed by what its press does (`assist on` / `assist off`) and Dismiss unless `dismissRefused` or a fight; every path and press bound to `companionKey`. Tested by `touch_companions_test.go` (twins, stale presses, a stale Assist after a state change, relabel in place, no Dismiss in a fight or for a driven bonded companion, a twin's ref through the real command). Described in `internal/usercommands/context.md` |
 | [`../internal/buttons/rollup.go`](../internal/buttons/rollup.go) | #1044: a menu that only groups actions (`Item.Group`) and holds one is replaced by it (`rollUp`), one that is the only choice is skipped (`settle`), and where Back goes past them (`backOf`). Tested by `rollup_test.go`. Described in `internal/buttons/context.md` |
+| [`../internal/buttons/stay_back_test.go`](../internal/buttons/stay_back_test.go) | Owner ruling 2026-12-21 ("Back one step"): a stay level a press left unbuilt comes back as the level above it with its own `seq` and `parent` (`RefreshStay`), a rolled-up level is passed over as Back passes it, nothing above or a level above that does not build is the top, and the presses still waiting do not carry up |
+| [`../internal/usercommands/touch_stay_back_test.go`](../internal/usercommands/touch_stay_back_test.go) | The back-one-step rule on the real deck: Quaff the last potion lands on Recover; Dismiss lands on the Companions list, past a list of one on More, and on the top with none left; in play Dismiss's question takes the deck first |
 | [`../internal/usercommands/touch_rollup_test.go`](../internal/usercommands/touch_rollup_test.go) | #1044 on the real deck: each marked menu rolls up, each menu that asks who or what stays with one choice, one lock's actions (a lone Defuse stays behind Open), and the guard `TestRollUp_OnlyTheseMenusAreGroups`, whose `groupRules` names every menu that may be marked |
 | [`../internal/usercommands/dismiss_confirm_test.go`](../internal/usercommands/dismiss_confirm_test.go) | Touch 3b-1b: `dismiss` asks a yes/no question first (the gear wording by case, Yes, No and Enter, a stale Yes refused once the list changed, the deck's choice buttons) and removes the record its name found (`dismiss 2.<name>` with two companions sharing instance id 0) |
 | [`../tools/playtest/goals/2026-12-12-recover-companions.yaml`](../tools/playtest/goals/2026-12-12-recover-companions.yaml) | Touch 3b-1b: More > Recover and Companions' commands typed (profile `early` with bread, tea, a potion moved into a bandolier, and a conjured water elemental): rest, sleep, wake, stand, eat, drink, quaff, the `companion` forms, and `dismiss`'s yes/no question (No, Enter, refused in a fight, Yes). The harness has no `companions` overlay, so the twin case is the Go test `TestDismiss_TheSecondOfTwinsWithNoInstance` |
diff --git a/internal/buttons/context.md b/internal/buttons/context.md
--- a/internal/buttons/context.md
+++ b/internal/buttons/context.md
@@ -394,7 +394,14 @@ text's entries, `TestChoiceTop_ACardsButtonsAreItsTextsEntries`),
   press's line has run (`events.ButtonLineDone`, P1). Only a stay press's
   line carries `events.CmdButtonStay`, and only such a line queues
   `ButtonLineDone`, so a movement or role press queued ahead of it cannot
-  spend the refresh.
+  spend the refresh. A stay level the press left unbuilt goes back one step
+  (owner ruling 2026-12-21, "Back one step"): `RefreshStay` builds the level
+  `backOf` names, so a level rolled up or skipped is passed over as Back
+  passes it, with the stay level's `seq` and `parent`, which the client
+  takes as the refresh with no change of its own. When that level does not
+  build either, or the stay level was the first, the answer is `Reset`. A
+  room or state change still resets first, and the presses still waiting
+  do not carry to the level above. Tested in `stay_back_test.go`.
 - `Walk(ctx, visit)`: every button with its root tree (`RootT` for
   movement), level and item, the `Path` of steps to its level, the levels
   `Shown` so far (less than `Depth` below a menu rolled up or skipped), the
diff --git a/internal/usercommands/context.md b/internal/usercommands/context.md
--- a/internal/usercommands/context.md
+++ b/internal/usercommands/context.md
@@ -1761,7 +1761,8 @@ aria), then Recover (`touch_recover.go`: one posture entry per move,
 `postureOffered`, out of a fight `postureRow` offers it; then Eat or drink,
 `eatItem` and `eatLevel`, and Quaff, `quaffItem` and `quaffLevel`, one
 button per pile with a line `eat`, `drink` or `quaff @pile:<key>`, levels
-that stay open), then Party (`touch_party.go`: `onePartyItem` is Accept,
+that stay open; the last one taken goes back one step to Recover,
+`buttons.RefreshStay`, tested in `touch_stay_back_test.go`), then Party (`touch_party.go`: `onePartyItem` is Accept,
 Decline, Leave, Disband or Split gold, bound to its one party; `inviteLevel`
 by `ruleInvite`; `memberVerb` is Kick or Promote, listing the members the
 command finds, in any room; `lootRules` are the three loot modes' words, and
diff --git a/modules/gmcp/context.md b/modules/gmcp/context.md
--- a/modules/gmcp/context.md
+++ b/modules/gmcp/context.md
@@ -794,6 +794,9 @@ Mudlet and the AI port get nothing new.
 - A `stay` level is rebuilt, with its first `seq`, when
   `events.ButtonLineDone` says a noted press's line has run
   (`buttonLineDoneHandler`, P1); only a `CmdButtonStay` line queues it.
+  One the press left unbuilt answers the level above it with the same
+  `seq` and `parent` (`buttons.RefreshStay`, owner 2026-12-21), sent as an
+  ordinary `Char.Button.Level`, or reset when that does not build either.
 - `buttonsPlayerSpawnHandler` drops the open level and the last-sent record
   on a login or reclaimed session; `forgetSentButtons` and
   `buttonsFailureForget` on despawn (`buttonsDespawnHandler`).
```

- [ ] **Step 2: Commit** `docs(touch): back one step, patch notes and package notes (#779)`

## Task 5: checks and shipping

- [ ] `gofmt -l internal modules`, `go build ./...`, `go vet ./...`, `bash tools/lint.sh`, `go test ./...` (report its own exit code), the JS tests as CI runs them
- [ ] The isolated boot check (`dogmud-shipping` skill)
- [ ] A skeptics review of the finished work (CAR), logged in its feedback file
- [ ] The hands-on below, then the PR ("Part of #779"), merge once green

## Hands-on steps (phone, ordinary play)

Any character with one potion and two pieces of food.

1. More > Recover > Quaff, tap your only potion. You land on Recover's menu (Rest, Sleep, Eat or drink), not the top deck.
2. More > Recover > Eat or drink, eat one of two: the list stays. Eat the last: you land on Recover's menu.
3. At a shop with one thing to sell, Interact > Shop > Sell it: you land on the shop's menu.
