# Touch 3b-1c-2: More > People, first half (implementation plan)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A phone player can see their party, invite, accept, decline, leave, switch auto-assist, follow, unfollow, assist, see who is online and turn followers on or off, all from More > People.

**Architecture:** People is one more group in `moreTop` (`touch_more.go`), built in a new file `touch_people.go`. Each button sends a typed command that exists today; no command changes what it does. The two lists (Invite, Follow) are rules in the one target home (`touch_targets.go`).

**Tech Stack:** Go, testify. No client change.

Issue: #779 (touch arc). Spec: `docs/superpowers/specs/2026-12-09-touch-3b-more-items-design.md` section 2, with its 2026-12-12 amendment. Followers: `docs/superpowers/specs/2026-12-14-follow-unification-design.md` section 2. Drawing: `docs/roadmaps/touch-arc-mocks/s21-people.html`. Status: approved by the owner 2026-12-18.

**The split:** this plan is the player's own side. The leader's tools (Kick, Promote, Loot rule, Disband) and Split gold, which any member may use while the pool holds gold (`party.go`, `cmdPartyGold`), are plan 3b-1c-3.

## Facts verified against source (master `02ca7ebcd`, 2026-12-18)

| # | Fact | Where |
|---|---|---|
| F1 | `parties.Get` returns a party the player is only invited to, as well as one they belong to; `IsMember` and `Invited` tell them apart | `internal/parties/parties.go` `InvitePlayer` sets `partyMap[userId]` |
| F2 | `party invite` refuses a non-leader, a non-player, the player, and anyone with `parties.Get(id) != nil`; it makes the party only when the invite is sent | `internal/usercommands/party.go:178` on |
| F3 | While invited, every party command but list, accept and decline answers "You haven't accepted an invitation to the party."; `party` (list) prints the list and then that line | `party.go:72-81` |
| F4 | `party autoattack on` and `off` write the character setting `autoattack`; only `off` disables | `party.go:472` on |
| F5 | `set followers on` and `off` write `Character.FollowersOff`, read through `FollowersAreOff()` | `set.go:243`, `characters/followers.go` |
| F6 | `follow <name>` resolves through `AimBySight`, which admits `@id` and `#id` at shapes; `follow stop` ends a `follow` link only, never a party membership | `internal/follow/follow.go` `FollowUser`, `internal/actions/sight_aim.go` `aimAtSight` |
| F7 | `followLeader(w)` is whom `w` follows by `follow`. `LeaderOf` lists party before follow, so it cannot say whether a party member also has a `follow` link | `internal/follow/who.go:67`, `kinds.go` `LeaderOf` |
| F8 | A bare `assist` helps the leader, or for the leader the first member fighting in the same room | `assist.go:30-47` |
| F9 | In a fight the registry allows `party`, `set`, `online` and `assist`, and not `follow` | `usercommands.go:75, 172, 174, 218, 229` |
| F10 | Asleep, the layout already hides People | `internal/buttons/layout.go` `moreGroupShown` |
| F11 | An upright phone's menu has 12 cells, the first for Back, so 11 buttons; sideways 15 cells less Back and Menu, so 13 | `touchdeck.js` `levelFrame`, `levelCells` |
| F12 | `MaxDepth` is 3. A Party menu inside People would put Invite's list at 4 | `internal/buttons/provider.go:17` |
| F13 | At six characters a line, `Auto-assist: on` is cut to `Auto- / assis…` and `Followers: on` to `Follo- / wers:…`: both lose the on or off. Measured with `buttons.ShortLabel` | `internal/buttons/label.go` |
| F14 | `SightFull` is 0, so a rule with no `need` asks for clear sight, and `tkPerson` is read by one rule today (`ruleRecipient`, Give) | `messaging/pipeline.go:37`, `touch_targets.go:273, 798` |
| F15 | A group must be named in `groupRules`, a press check's builder in `knownHoldsBuilders`, an item that names nobody in `unboundItems`, a scene's cost in the top-build table | `touch_rollup_test.go`, `touch_targets_guard_test.go` |
| F16 | `touchPlans` holds `3b-1c`; eight coverage rows wait on it | `touch_coverage_guard_test.go:36`, `coverage.yaml` |
| F18 | `assist` runs `attack`, which refuses to aim in a room too dark to see, and at a foe the player does not perceive | `assist.go:67-78`, `attack.go:105`, `sight_aim.go` `aimAtSight` |
| F19 | With Followers off, companions still walk along (owner 2026-12-16) | `internal/follow/step.go:111-118` |
| F17 | The drawings approved 2026-12-09 show the People button and never its menu | `.superpowers/brainstorm/677905-1796854453/content/more-items-mockups.html` |

**Dry run.** Every code block below was applied to a scratch worktree at `02ca7ebcd` on 2026-12-18. `go test` passed for `internal/usercommands`, `internal/follow`, `internal/buttons`, `internal/guards` and `modules/gmcp`. Seven deliberate breaks (Task 2 Step 7) each failed a `TestPeople_` test. The recorded buttons changed only in More's menus, and no existing scene's top build got dearer. Not yet run: the whole test suite, lint, the boot check, the real page.

## What the player sees

| Button | Shown | Sends |
|---|---|---|
| Party list | in a party | `party` |
| Invite (list) | in no party, or leading one, with a player in clear sight who has no party and no invitation | `party invite @id` |
| Accept, Decline | invited; an old button never answers a newer invitation | `party accept`, `party decline` |
| Leave party | in a party | `party leave` |
| Auto: on / off | in a party | `party autoattack off` / `on` |
| Follow (list) | someone here can be made out, and no fight | `follow @id` or `#id` |
| Unfollow | following someone by `follow` | `follow stop` |
| Assist | the member a bare `assist` helps is fighting here, the player can make out the foe, and is not already on it | `assist` |
| Who's online | always | `online` |
| Fol: on / off | always | `set followers off` / `on` |

A leader with everything going on has nine buttons: one page either way up.

## Decisions taken without asking

| Decision | Why | If it is wrong |
|---|---|---|
| People is flat, with no Party menu inside | F12, and the spec's row lists them side by side | a fourth level, as Help has |
| The order is the spec's row, then Followers | the owner approved that row | reorder `moreTop` |
| Party list is not shown while only invited | F3: it would end in a refusal; owner 2026-12-18, question 3: A | drop to `parties.Get != nil` |
| Invite leaves out players who have a party or an invitation | the command refuses them | drop `canInvite`'s last test |
| Invite needs clear sight; Follow takes shapes | a shape does not say who is a player; the owner's ruling on Follow is "as typed `follow` accepts" | change the rule's `need` |
| Figures in dim light are listed in Consider's order | a typed `follow 2.figure` counts by it, so "Figure #2" is one figure everywhere (B40) | change the order for every list at once |
| Assist is one button, for whoever a bare `assist` helps | the spec's row gives lists to Invite and Follow only | a list of fighting members |
| Leave party runs on one tap | typed `party leave` does; pooled gold is paid out first | a yes/no question, as `dismiss` has |
| Follow still lists someone already followed | the command answers "You're already following" | filter the list |

## Files

- Create: `internal/usercommands/touch_people.go`, `internal/usercommands/touch_people_test.go`
- Modify: `internal/follow/{who,follow,kinds}.go` and their tests (a rename), `internal/usercommands/{assist,party,touch_more,touch_targets}.go`, `internal/buttons/{coverage.yaml,layout.go}`
- Tests and guards: `internal/usercommands/{touch_more,touch_rollup,touch_targets,touch_targets_guard,touch_interact_guard}_test.go`, `internal/guards/touch_coverage_guard_test.go`, `testdata/touch_deck_golden.txt`
- Docs: `internal/usercommands/context.md`, `internal/follow/context.md`, `docs/PATCH_NOTES.md`, `docs/README.md`, the 3b spec

Blocks marked `diff` are applied as they stand. Edit files with the Edit and Write tools.

---

### Task 1: One follow lookup, one assist pick

`followLeader` becomes the exported `Following`, and the pick inside `Assist` becomes `assistDefault`, so the buttons read the commands' own rules. No behaviour changes.

- [ ] **Step 1: Rename `followLeader` to `Following`**

```diff
diff --git a/internal/follow/who.go b/internal/follow/who.go
index 4f67bb79b..e63dfc705 100644
--- a/internal/follow/who.go
+++ b/internal/follow/who.go
@@ -62,9 +62,9 @@ func isFollowing(w Who) bool {
 	return ok
 }
 
-// followLeader is the leader w follows by `follow`, dropping a link to a mob
+// Following is the leader w follows by `follow`, dropping a link to a mob
 // that vanished.
-func followLeader(w Who) (Who, bool) {
+func Following(w Who) (Who, bool) {
 	l, ok := followers[w]
 	if !ok {
 		return Who{}, false
@@ -77,7 +77,7 @@ func followLeader(w Who) (Who, bool) {
 }
 
 // getFollowers is a copy of who follows leader by `follow`, dropping a
-// follower mob that vanished as followLeader does for a vanished leader.
+// follower mob that vanished as Following does for a vanished leader.
 func getFollowers(leader Who) []Who {
 	all := append([]Who(nil), followed[leader]...)
 	out := make([]Who, 0, len(all))
diff --git a/internal/follow/follow.go b/internal/follow/follow.go
index 317497b9a..41de30bb9 100644
--- a/internal/follow/follow.go
+++ b/internal/follow/follow.go
@@ -27,7 +27,7 @@ func alreadyFollows(source, target Who) bool {
 	if target == (Who{}) {
 		return false
 	}
-	if current, ok := followLeader(source); ok && current == target {
+	if current, ok := Following(source); ok && current == target {
 		return true
 	}
 	if source.UserId > 0 && target.UserId > 0 {
diff --git a/internal/follow/kinds.go b/internal/follow/kinds.go
index ce83071cb..f4a4e6456 100644
--- a/internal/follow/kinds.go
+++ b/internal/follow/kinds.go
@@ -98,7 +98,7 @@ func kindOf(w, leader Who) (Kind, bool) {
 			return KindCharmed, true
 		}
 	}
-	if l, ok := followLeader(w); ok && l == leader {
+	if l, ok := Following(w); ok && l == leader {
 		return KindFollow, true
 	}
 	if m := w.Mob(); m != nil && leader.MobInstanceId > 0 {
@@ -166,7 +166,7 @@ func LeaderOf(w Who) (Who, Kind, bool) {
 		}
 		return owner, KindCharmed, true
 	}
-	if l, ok := followLeader(w); ok {
+	if l, ok := Following(w); ok {
 		return l, KindFollow, true
 	}
 	if m := w.Mob(); m != nil {
diff --git a/internal/follow/kinds_test.go b/internal/follow/kinds_test.go
index 5e32b7888..48e298183 100644
--- a/internal/follow/kinds_test.go
+++ b/internal/follow/kinds_test.go
@@ -116,7 +116,7 @@ func TestFollowersOf_PackmatesFollowTheirAlpha(t *testing.T) {
 func TestFollowLeader_DropsALinkToAVanishedMob(t *testing.T) {
 	kindsScene(t)
 	startFollow(Who{MobInstanceId: 999}, Who{UserId: 2}, 0)
-	_, ok := followLeader(Who{UserId: 2})
+	_, ok := Following(Who{UserId: 2})
 	require.False(t, ok)
 	require.False(t, isFollowing(Who{UserId: 2}), "the stale link is dropped on read")
 }
diff --git a/internal/follow/who_test.go b/internal/follow/who_test.go
index 7e2439c1f..2e2a65fe0 100644
--- a/internal/follow/who_test.go
+++ b/internal/follow/who_test.go
@@ -7,7 +7,7 @@ import (
 )
 
 // A follower mob that despawned has no instance: getFollowers drops it and
-// ends its link, as followLeader does for a vanished leader.
+// ends its link, as Following does for a vanished leader.
 func TestGetFollowers_DropsAVanishedFollowerMob(t *testing.T) {
 	t.Cleanup(ResetForTest())
 	leader := Who{UserId: 1}
```

- [ ] **Step 2: Lift out `assistDefault`**

```diff
diff --git a/internal/usercommands/assist.go b/internal/usercommands/assist.go
index 3fefa80b3..ed822de7e 100644
--- a/internal/usercommands/assist.go
+++ b/internal/usercommands/assist.go
@@ -28,23 +28,7 @@ func Assist(rest string, user *users.UserRecord, room *rooms.Room, flags events.
 	var assistTarget *users.UserRecord
 
 	if rest == `` {
-		// Default: assist party leader
-		if partyInfo.IsLeader(user.UserId) {
-			// Leader with no argument: assist first party member who is fighting
-			for _, memberId := range partyInfo.UserIds {
-				if memberId == user.UserId {
-					continue
-				}
-				if member := users.GetByUserId(memberId); member != nil {
-					if member.Character.IsInCombat() && member.Character.RoomId == user.Character.RoomId {
-						assistTarget = member
-						break
-					}
-				}
-			}
-		} else {
-			assistTarget = users.GetByUserId(partyInfo.LeaderUserId)
-		}
+		assistTarget = assistDefault(partyInfo, user)
 	} else {
 		assistTarget = assistMemberNamed(partyInfo, user.UserId, rest)
 	}
@@ -81,6 +65,24 @@ func Assist(rest string, user *users.UserRecord, room *rooms.Room, flags events.
 	return true, nil
 }
 
+// assistDefault is whom a bare assist helps: the party leader, or for the
+// leader the first member fighting in the same room; nil when none. The
+// touch deck's More > People > Assist reads it too (plan 3b-1c-2).
+func assistDefault(partyInfo *parties.Party, user *users.UserRecord) *users.UserRecord {
+	if !partyInfo.IsLeader(user.UserId) {
+		return users.GetByUserId(partyInfo.LeaderUserId)
+	}
+	for _, memberId := range partyInfo.UserIds {
+		if memberId == user.UserId {
+			continue
+		}
+		if member := users.GetByUserId(memberId); member != nil && member.Character.IsInCombat() && member.Character.RoomId == user.Character.RoomId {
+			return member
+		}
+	}
+	return nil
+}
+
 // assistMemberNamed is the party member "assist <name>" assists: the first
 // member but the player, in party order, whose name starts with name
 // (matchesName); nil when none does. The touch deck's Assist slot reads it
```

- [ ] **Step 3: Run** `go test ./internal/follow ./internal/usercommands -run 'Follow|Assist'`. Expected: ok, with no test edited but for the rename.

- [ ] **Step 4: Commit**

```bash
git add internal/follow/who.go internal/follow/follow.go internal/follow/kinds.go internal/follow/kinds_test.go internal/follow/who_test.go internal/usercommands/assist.go
git commit -F - <<'EOF'
refactor(follow): the touch buttons can read who you follow and whom assist helps

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

### Task 2: The People menu

- [ ] **Step 1: Write the tests**, `internal/usercommands/touch_people_test.go`:

```go
package usercommands

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/state/combatphase"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/stretchr/testify/require"
)

// peopleScene is the fixture room (the player, Bobrick, the Skeleton) with
// no party, no follow and the switches as a new character has them.
func peopleScene(t *testing.T) (*users.UserRecord, *rooms.Room) {
	t.Helper()
	t.Cleanup(seedAllRegistries())
	user, room := getTestUserAndRoom(t)
	forgetDeck(t, user)
	clean := func() {
		for _, id := range []int{1, 2, 3} {
			if p := parties.Get(id); p != nil {
				p.Disband()
			}
		}
		user.Character.SetSetting("autoattack", "")
		user.Character.FollowersOff = false
	}
	clean()
	t.Cleanup(clean)
	t.Cleanup(follow.ResetForTest())
	return user, room
}

// partyOf seats member in a party leader leads.
func partyOf(t *testing.T, leader, member int) *parties.Party {
	t.Helper()
	p := parties.New(leader)
	require.NotNil(t, p)
	require.True(t, p.InvitePlayer(member))
	require.True(t, p.AcceptInvite(member))
	return p
}

// peopleItem is the People button keyed key, zero when it is not offered.
func peopleItem(t *testing.T, ctx *buttons.Context, key string) buttons.Item {
	t.Helper()
	for _, it := range moreLevel(t, ctx, buttons.GroupPeople) {
		if it.Key == key {
			return it
		}
	}
	return buttons.Item{}
}

// peopleLines is the lines of the People list path opens.
func peopleLines(t *testing.T, ctx *buttons.Context, path string) []string {
	t.Helper()
	out := []string{}
	for _, it := range moreLevel(t, ctx, buttons.GroupPeople, path) {
		out = append(out, it.Line)
	}
	return out
}

func TestPeople_AloneInvitedMemberLeader(t *testing.T) {
	user, room := peopleScene(t)
	keys := func() []string { return moreKeys(t, user, room, buttons.GroupPeople) }
	require.Equal(t, []string{"invite", "follow", "online", "followers off"}, keys(), "no party")

	p := parties.New(2)
	require.True(t, p.InvitePlayer(user.UserId))
	require.Equal(t, []string{"accept:@2", "decline:@2", "follow", "online", "followers off"}, keys(), "invited: not yet a member")

	require.True(t, p.AcceptInvite(user.UserId))
	addPlayer(t, room)
	require.Equal(t, []string{"party", "leave", "auto off", "follow", "online", "followers off"}, keys(), "a member may not invite")

	p.Disband()
	partyOf(t, user.UserId, 2)
	require.Equal(t, []string{"party", "invite", "leave", "auto off", "follow", "online", "followers off"}, keys(), "the leader invites Cordelia")
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupPeople) {
		require.NotEmpty(t, it.Aria, it.Key)
	}
}

// Each button sends its own line; a swap of two would pass every other test.
func TestPeople_EachButtonSendsItsLine(t *testing.T) {
	user, room := peopleScene(t)
	line := func(key string) string { return peopleItem(t, interactCtx(user, room), key).Line }
	require.Equal(t, "online", line("online"))
	p := parties.New(2)
	require.True(t, p.InvitePlayer(user.UserId))
	require.Equal(t, "party accept", line("accept:@2"))
	require.Equal(t, "party decline", line("decline:@2"))
	require.True(t, p.AcceptInvite(user.UserId))
	require.Equal(t, "party", line("party"))
	require.Equal(t, "party leave", line("leave"))
}

// An old Accept never answers a newer invitation, in the same state or
// after the state changed.
func TestPeople_AcceptAnswersItsOwnInvitation(t *testing.T) {
	user, room := peopleScene(t)
	p := parties.New(2)
	require.True(t, p.InvitePlayer(user.UserId))
	old := peopleItem(t, interactCtx(user, room), "accept:@2")
	require.True(t, old.Holds(interactCtx(user, room)))
	p.Disband()
	require.True(t, parties.New(3).InvitePlayer(user.UserId))
	require.False(t, old.Holds(interactCtx(user, room)), "Cordelia's invitation is another one")
	require.Empty(t, peopleItem(t, interactCtx(user, room), "accept:@2").Key, "and another button")
}

// People's own spoken words say the shortened switches whole.
func TestPeople_TheGroupSpeaksWholeWords(t *testing.T) {
	user, room := peopleScene(t)
	partyOf(t, user.UserId, 2)
	for _, it := range moreLevel(t, interactCtx(user, room)) {
		if it.Key == buttons.GroupPeople {
			require.Equal(t, "People: party list, leave party, auto-assist on, follow, who's online, followers on", it.Aria)
			return
		}
	}
	t.Fatal("no People")
}

// Every label is whole on the narrowest phone, the switch's state included.
func TestPeople_LabelsFitAPhone(t *testing.T) {
	for _, acts := range [][]personAct{partyListAct, partyLeaveAct, autoAssistActs, unfollowAct, onlineAct, followersAct} {
		for _, a := range acts {
			require.NotContains(t, buttons.ShortLabel(a.label, buttons.NarrowestCellChars), buttons.LabelEllipsis, a.label)
		}
	}
}

func TestPeople_InviteListsWhoCanJoin(t *testing.T) {
	user, room := peopleScene(t)
	addPlayer(t, room)
	require.Equal(t, []string{"party invite @2", "party invite @3"}, peopleLines(t, interactCtx(user, room), "invite"), "players only")
	other := parties.New(3)
	t.Cleanup(func() { other.Disband() })
	require.Equal(t, []string{"party invite @2"}, peopleLines(t, interactCtx(user, room), "invite"), "Cordelia has a party")

	_, err := Party("invite @2", user, room, 0)
	require.NoError(t, err)
	require.True(t, parties.Get(2).Invited(2), "the button's line invites Bobrick")
	require.Empty(t, peopleItem(t, interactCtx(user, room), "invite").Key, "nobody left to invite")

	setLamp(t, user, room, 30, messaging.SightShapes)
	parties.Get(2).Disband()
	require.Empty(t, peopleItem(t, interactCtx(user, room), "invite").Key, "a shape does not say who is a player")
}

func TestPeople_FollowListsEveryoneSeen(t *testing.T) {
	user, room := peopleScene(t)
	require.Equal(t, []string{"follow #100", "follow @2"}, peopleLines(t, interactCtx(user, room), "follow"))
	require.Empty(t, peopleItem(t, interactCtx(user, room), "unfollow").Key)

	_, err := Follow("@2", user, room, 0)
	require.NoError(t, err)
	un := peopleItem(t, interactCtx(user, room), "unfollow")
	require.Equal(t, "follow stop", un.Line)
	_, err = Follow("stop", user, room, 0)
	require.NoError(t, err)
	require.False(t, un.Holds(interactCtx(user, room)), "nobody followed now: the old press is refused")

	setLamp(t, user, room, 30, messaging.SightShapes)
	// Consider's order, so a figure has one number on every list.
	var consider []string
	for _, c := range interactScanOf(interactCtx(user, room)).candidatesOf(ruleConsider) {
		consider = append(consider, "follow "+c.ref)
	}
	require.Len(t, consider, 2, "premise: both are figures")
	require.Equal(t, consider, peopleLines(t, interactCtx(user, room), "follow"))
	for _, it := range moreLevel(t, interactCtx(user, room), buttons.GroupPeople, "follow") {
		require.True(t, strings.HasPrefix(it.Label, "Figure"), it.Label)
	}

	setLamp(t, user, room, 0, messaging.SightNone)
	require.Empty(t, peopleItem(t, interactCtx(user, room), "follow").Key, "pitch dark: nobody to pick")
}

func TestPeople_SwitchesShowTheirState(t *testing.T) {
	user, room := peopleScene(t)
	partyOf(t, user.UserId, 2)
	for _, sw := range []struct{ on, off, lineOff, lineOn string }{
		{"auto off", "auto on", "party autoattack off", "party autoattack on"},
		{"followers off", "followers on", "set followers off", "set followers on"},
	} {
		run := func(line string) {
			verb, rest, _ := strings.Cut(line, " ")
			_, err := userCommands[verb].Func(rest, user, room, 0)
			require.NoError(t, err)
		}
		was := peopleItem(t, interactCtx(user, room), sw.on)
		require.Equal(t, sw.lineOff, was.Line)
		require.True(t, strings.HasSuffix(was.Label, ": on"))
		run(was.Line)
		require.False(t, was.Holds(interactCtx(user, room)), "a late tap never flips it back")
		now := peopleItem(t, interactCtx(user, room), sw.off)
		require.Equal(t, sw.lineOn, now.Line)
		require.True(t, strings.HasSuffix(now.Label, ": off"))
		run(now.Line)
		require.Equal(t, sw.lineOff, peopleItem(t, interactCtx(user, room), sw.on).Line)
	}
}

func TestPeople_AssistJoinsAFightHere(t *testing.T) {
	user, room := peopleScene(t)
	bob := users.GetByUserId(2)
	p := partyOf(t, 2, user.UserId)
	require.Empty(t, peopleItem(t, interactCtx(user, room), "assist:@2").Key, "Bobrick is not fighting")
	engageMob(t, bob, 100)
	it := peopleItem(t, interactCtx(user, room), "assist:@2")
	require.Equal(t, "assist", it.Line)
	require.Equal(t, "Assist Bobrick", it.Aria)
	require.Same(t, bob, assistDefault(p, user), "what the typed command picks")
	p.Disband()
	require.False(t, it.Holds(interactCtx(user, room)), "no party: refused")

	p = parties.New(2)
	require.True(t, p.InvitePlayer(user.UserId))
	require.Nil(t, assistNow(interactCtx(user, room)), "an invitation is not membership")
}

// Assist hides whenever the typed assist would refuse, or would change
// nothing, and an old press never joins another member's fight.
func TestPeople_AssistHidesWhenItWouldNotHelp(t *testing.T) {
	scene := func(t *testing.T) (*users.UserRecord, *rooms.Room, *users.UserRecord) {
		user, room := peopleScene(t)
		bob := users.GetByUserId(2)
		partyOf(t, user.UserId, 2)
		engageMob(t, bob, 100)
		require.Same(t, bob, assistNow(interactCtx(user, room)), "premise: offered")
		return user, room, bob
	}
	t.Run("too dark to aim", func(t *testing.T) {
		user, room, _ := scene(t)
		setLamp(t, user, room, 0, messaging.SightNone)
		require.Nil(t, assistNow(interactCtx(user, room)))
	})
	t.Run("the foe is hidden", func(t *testing.T) {
		user, room, _ := scene(t)
		concealChar(t, &mobOf("#100").Character)
		require.Nil(t, assistNow(interactCtx(user, room)))
	})
	t.Run("the foe has left", func(t *testing.T) {
		user, room, _ := scene(t)
		room.RemoveMob(100)
		t.Cleanup(func() { room.AddMob(100) })
		require.Nil(t, assistNow(interactCtx(user, room)))
	})
	t.Run("the player is on that foe, then on another", func(t *testing.T) {
		user, room, bob := scene(t)
		addSkeleton(t, room, 101)
		fight(t, user)
		require.Nil(t, assistNow(interactCtx(user, room)))
		engageMob(t, bob, 101)
		require.Same(t, bob, assistNow(interactCtx(user, room)))
	})
	t.Run("the member is in another room", func(t *testing.T) {
		user, room, bob := scene(t)
		was := bob.Character.RoomId
		t.Cleanup(func() { bob.Character.RoomId = was })
		bob.Character.RoomId = was + 1
		require.Nil(t, assistNow(interactCtx(user, room)))
	})
	t.Run("another member's fight", func(t *testing.T) {
		user, room, bob := scene(t)
		addPlayer(t, room)
		p := parties.Get(user.UserId)
		require.True(t, p.InvitePlayer(3))
		require.True(t, p.AcceptInvite(3))
		old := peopleItem(t, interactCtx(user, room), "assist:@2")
		engageMob(t, users.GetByUserId(3), 100)
		bob.Character.CombatPhase = combatphase.NewMachine()
		require.Equal(t, 3, assistNow(interactCtx(user, room)).UserId, "premise: Cordelia now")
		require.False(t, old.Holds(interactCtx(user, room)))
	})
}

func TestPeople_InAFightFollowIsGone(t *testing.T) {
	user, room := peopleScene(t)
	partyOf(t, user.UserId, 2)
	fight(t, user)
	ctx := &buttons.Context{User: user, Room: room, State: buttons.StateCombat, Deck: uprightDeck}
	keys := []string{}
	for _, it := range moreLevel(t, ctx, buttons.GroupPeople) {
		keys = append(keys, it.Key)
	}
	require.Equal(t, []string{"party", "leave", "auto off", "online", "followers off"}, keys)
}
```

- [ ] **Step 2: Run** `go test ./internal/usercommands -run TestPeople_`. Expected: a build failure, `undefined: personAct`.

- [ ] **Step 3: The two lists** in `touch_targets.go`. `tkPerson` now honours its rule's `need`; Give's rule asks for clear sight, so it lists what it did.

```diff
diff --git a/internal/usercommands/touch_targets.go b/internal/usercommands/touch_targets.go
index 7e4b45bbe..b7575d189 100644
--- a/internal/usercommands/touch_targets.go
+++ b/internal/usercommands/touch_targets.go
@@ -64,7 +64,7 @@ const (
 	tkFoe              targetKind = iota // Attack's list (B40): every shape; at full sight creatures CheckPlayerHarm allows, hostile first; never a player at full sight
 	tkAlly                               // the player ("You"), then every shape, every player seen, creatures HelpSingleMobAllowed allows (M12)
 	tkCreature                           // creatures seen at the rule's need
-	tkPerson                             // creatures, then players, seen clearly (give)
+	tkPerson                             // creatures, then players, seen clearly (give, invite); then, for a need that takes shapes, every figure (follow)
 	tkConsider                           // creatures at any sight, players only as shapes (B40)
 	tkLookable                           // figures by name, corpses at a shape, floor items, containers; each with its own need; then the room's nouns in reading order and found hidden nouns (3n), none when look refuses
 	tkCorpse                             // corpses made out at least as shapes, as Corpse and Loot list them today (a serial-0 corpse included: only the raise rule refuses an empty ref, U19)
@@ -117,7 +117,7 @@ type targetRule struct {
 	verb  string // the aria's start: "Talk to", "Conviction Spike at"
 	kind  targetKind
 	param string                  // tkContainerContent: the container; tkWornSlot: the target type
-	need  messaging.SightDecision // tkFoe, tkAlly, tkCreature, tkConsider: candidates seen at need or better; other kinds fix their own
+	need  messaging.SightDecision // tkFoe, tkAlly, tkCreature, tkPerson, tkConsider: candidates seen at need or better; other kinds fix their own
 	legal func(s *interactScan, c candidate) bool
 	deflt defaultRule
 	line  func(ref string) string // the typed line; ref "" is the bare line; nil when the caller builds lines (Give, Plant, the shop) or the pick opens a level instead (Corpse, Container, Lock, Recipient)
@@ -278,6 +278,13 @@ var (
 	// seen, at a shape too, since Shadow aims by sight and admits an id
 	// there (AimBySight); never a default, a shadow is chosen.
 	ruleShadow = &targetRule{name: `shadow`, verb: `Shadow`, kind: tkCreature, need: messaging.SightShapes, deflt: dfNone, line: lineFor(`shadow`)}
+	// ruleFollow is whom Follow may follow (plan 3b-1c-2; owner 2026-12-12,
+	// "Players and creatures"): everyone made out, at a shape too, since
+	// follow aims by sight and admits an id there (AimBySight).
+	ruleFollow = &targetRule{name: `follow`, verb: `Follow`, kind: tkPerson, need: messaging.SightShapes, deflt: dfNone, line: lineFor(`follow`)}
+	// ruleInvite is whom Invite may ask: players seen clearly, since a shape
+	// does not say who is a player.
+	ruleInvite = &targetRule{name: `invite`, verb: `Invite`, kind: tkPerson, legal: canInvite, deflt: dfNone, line: lineFor(`party invite`)}
 	// ruleDisenchant is the carried items holding an enchantment disenchant
 	// strips (P12).
 	ruleDisenchant = &targetRule{name: `disenchant`, verb: `Strip the enchantment from`, kind: tkCarried, legal: enchantedTarget, deflt: dfNone, line: lineFor(`disenchant`)}
@@ -802,11 +809,23 @@ func (s *interactScan) eachCandidate(k candKey, yield func(candidate) bool) {
 				if things[i].Kind != kind || things[i].Sight > messaging.SightFull {
 					continue
 				}
-				if !yield(roomCandidate(&things[i], messaging.SightFull)) {
+				if !yield(roomCandidate(&things[i], k.need)) {
 					return
 				}
 			}
 		}
+		// Then, for a rule that takes shapes (Follow), every figure in
+		// VisibleHere's order, the one Consider and a typed "2.figure" count
+		// by, so "Figure #2" is the same figure everywhere (B40).
+		for i := range things {
+			th := &things[i]
+			if !th.Shape() || th.Sight > k.need || (th.Kind != actions.VisibleCreature && th.Kind != actions.VisiblePlayer) {
+				continue
+			}
+			if !yield(roomCandidate(th, k.need)) {
+				return
+			}
+		}
 	case tkConsider:
 		// Consider aims by sight (F42): at clear sight the creatures, as
 		// spec 7.1 says; below it every figure, players included, in
```

- [ ] **Step 4: Create** `internal/usercommands/touch_people.go`:

```go
package usercommands

import (
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/actions"
	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/follow"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/parties"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// More > People (spec 3b section 2 and its 2026-12-12 amendment, plan
// 3b-1c-2): the party, following, and who is online. Each button sends the
// typed command and shows only while that command would do something for the
// player, which a button that names nobody checks again at the press
// (stillOffers). The people Invite and Follow list are bound by their ref and
// sight, as Shadow's are, and the command checks the rest. Split gold and the
// leader's tools are plan 3b-1c-3. Asleep the group is hidden
// (moreGroupShown).

// personAct is one People button that names nobody: a switch is two of
// them, keyed by what the press does, as Hood and Unhood are.
type personAct struct {
	key, label, aria, line string
	when                   func(u *users.UserRecord) bool
}

// People's buttons that name nobody, in deck order within their entry.
var (
	partyListAct  = []personAct{{`party`, `Party list`, `Who is in your party`, `party`, inParty}}
	partyLeaveAct = []personAct{{`leave`, `Leave party`, `Leave your party`, `party leave`, inParty}}
	// The short words fit a phone's button (guard 7); the aria says it whole.
	autoAssistActs = []personAct{
		{`auto on`, `Auto: off`, `Party auto-assist is off. Turn it on`, `party autoattack on`, func(u *users.UserRecord) bool { return inParty(u) && !autoAssists(u) }},
		{`auto off`, `Auto: on`, `Party auto-assist is on. Turn it off`, `party autoattack off`, func(u *users.UserRecord) bool { return inParty(u) && autoAssists(u) }},
	}
	unfollowAct  = []personAct{{`unfollow`, `Unfollow`, `Stop following`, `follow stop`, followsSomeone}}
	onlineAct    = []personAct{{`online`, `Who's online`, `Who's online`, `online`, func(*users.UserRecord) bool { return true }}}
	followersAct = []personAct{
		{`followers on`, `Fol: off`, `Followers are off: others cannot follow you, your companions still do. Turn them on`, `set followers on`, func(u *users.UserRecord) bool { return u.Character.FollowersAreOff() }},
		{`followers off`, `Fol: on`, `Followers are on: others can follow you. Turn them off`, `set followers off`, func(u *users.UserRecord) bool { return !u.Character.FollowersAreOff() }},
	}
)

// spokenSwitches says a shortened switch whole, for People's own aria.
var spokenSwitches = strings.NewReplacer(`fol:`, `followers`, `auto:`, `auto-assist`)

// inParty reports whether u belongs to a party. parties.Get also returns a
// party u is only invited to, which is not one.
func inParty(u *users.UserRecord) bool {
	p := parties.Get(u.UserId)
	return p != nil && p.IsMember(u.UserId)
}

// answerItem is Accept or Decline while an invitation waits. It answers that
// party's invitation only: its key names the party's leader and its press
// check holds the party, so a tap never answers another one that came since.
func answerItem(word string) func(*interactScan) (buttons.Item, bool) {
	return func(s *interactScan) (buttons.Item, bool) {
		p := parties.Get(s.user.UserId)
		if p == nil || !p.Invited(s.user.UserId) {
			return buttons.Item{}, false
		}
		return buttons.Item{Key: word + `:@` + strconv.Itoa(p.LeaderUserId), Label: messaging.CapitalizeStart(word),
			Aria: messaging.CapitalizeStart(word) + ` the party invitation`, Line: `party ` + word,
			Holds: stillOffers(func(ctx *buttons.Context) bool {
				id := ctx.User.UserId
				return parties.Get(id) == p && p.Invited(id)
			})}, true
	}
}

// autoAssists reads the setting party autoattack writes: on unless "off".
func autoAssists(u *users.UserRecord) bool { return u.Character.GetSetting(`autoattack`) != `off` }

// followsSomeone reports whether `follow stop` would end a follow.
func followsSomeone(u *users.UserRecord) bool {
	_, ok := follow.Following(follow.Who{UserId: u.UserId})
	return ok
}

// personItem is the first of acts offered now.
func personItem(acts []personAct) func(*interactScan) (buttons.Item, bool) {
	return func(s *interactScan) (buttons.Item, bool) {
		for _, a := range acts {
			if a.when(s.user) {
				return buttons.Item{Key: a.key, Label: a.label, Aria: a.aria, Line: a.line,
					Holds: stillOffers(func(ctx *buttons.Context) bool { return a.when(ctx.User) })}, true
			}
		}
		return buttons.Item{}, false
	}
}

// stillOffers is a People button's press check (B31): what showed it holds.
func stillOffers(when func(*buttons.Context) bool) func(*buttons.Context) bool {
	return func(ctx *buttons.Context) bool { return when(ctx) }
}

// canInvite is whom Invite lists: a player in no party and with no
// invitation waiting, as party invite requires.
func canInvite(_ *interactScan, c candidate) bool {
	id, player, ok := actions.FigureRef(c.ref)
	return ok && player && parties.Get(id) == nil
}

// inviteItem opens Invite for a party's leader, or a player in no party,
// while someone here can be invited.
func inviteItem(s *interactScan) (buttons.Item, bool) {
	p := parties.Get(s.user.UserId)
	if (p != nil && !p.IsLeader(s.user.UserId)) || len(s.selectFor(ruleInvite).list) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Invite`, Aria: `Invite someone to your party`, Opens: true, Sub: `invite`}, true
}

// inviteLevel picks whom to invite.
func inviteLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleInvite), ruleInvite.verb)
}

// followItem opens Follow while someone here can be made out.
func followItem(s *interactScan) (buttons.Item, bool) {
	if s.countOf(ruleFollow.key()) == 0 {
		return buttons.Item{}, false
	}
	return buttons.Item{Label: `Follow`, Aria: `Follow someone`, Opens: true, Sub: `follow`}, true
}

// followLevel picks whom to follow.
func followLevel(s *interactScan, rest []string) (buttons.LevelFace, bool) {
	return s.selPickLevel(rest, s.selectFor(ruleFollow), ruleFollow.verb)
}

// assistItem is Assist while a bare assist would join a fight here: it
// names the member assist picks, and its press is refused once that is
// someone else.
func assistItem(s *interactScan) (buttons.Item, bool) {
	m := assistNow(s.ctx)
	if m == nil {
		return buttons.Item{}, false
	}
	id := m.UserId
	return buttons.Item{Key: `assist:@` + strconv.Itoa(id), Label: `Assist`, Aria: `Assist ` + m.Character.Name, Line: `assist`,
		Holds: stillOffers(func(ctx *buttons.Context) bool {
			now := assistNow(ctx)
			return now != nil && now.UserId == id
		})}, true
}

// assistNow is the party member a bare assist would help in this room, nil
// when assist would refuse (the foe gone, hidden, or the room too dark for
// attack to aim) or the player fights that foe already.
func assistNow(ctx *buttons.Context) *users.UserRecord {
	u := ctx.User
	if !inParty(u) {
		return nil
	}
	m := assistDefault(parties.Get(u.UserId), u)
	if m == nil || !m.Character.IsInCombat() || m.Character.RoomId != u.Character.RoomId {
		return nil
	}
	foe := m.Character.EngagedTarget()
	if foe.IsZero() || foe == u.Character.CurrentCombatTarget() {
		return nil
	}
	ref := `#` + strconv.Itoa(foe.MobInstanceId)
	if foe.IsPlayer() {
		ref = `@` + strconv.Itoa(foe.UserId)
	}
	if !ctx.Visible().Sees(ref, messaging.SightShapes) {
		return nil
	}
	return m
}
```

- [ ] **Step 5: Add the group** to `moreTop`, say its switches whole in its own aria, and let `party autoattack` read the same default:

```diff
diff --git a/internal/usercommands/touch_more.go b/internal/usercommands/touch_more.go
index 6b0e5dcc1..22aaf098f 100644
--- a/internal/usercommands/touch_more.go
+++ b/internal/usercommands/touch_more.go
@@ -65,6 +65,19 @@ var moreTop = []moreEntry{
 		{key: `eat`, verbs: []string{`eat`, `drink`}, item: eatItem, level: eatLevel},
 		{key: `quaff`, verbs: []string{`quaff`}, item: quaffItem, level: quaffLevel},
 	}},
+	{key: buttons.GroupPeople, label: `People`, group: []moreEntry{
+		{key: `party`, verbs: []string{`party`}, item: personItem(partyListAct)},
+		{key: `invite`, verbs: []string{`party`}, item: inviteItem, level: inviteLevel},
+		{key: `accept`, verbs: []string{`party`}, item: answerItem(`accept`)},
+		{key: `decline`, verbs: []string{`party`}, item: answerItem(`decline`)},
+		{key: `leave`, verbs: []string{`party`}, item: personItem(partyLeaveAct)},
+		{key: `auto`, verbs: []string{`party`}, item: personItem(autoAssistActs)},
+		{key: `follow`, verbs: []string{`follow`}, item: followItem, level: followLevel},
+		{key: `unfollow`, verbs: []string{`follow`}, item: personItem(unfollowAct)},
+		{key: `assist`, verbs: []string{`assist`}, item: assistItem},
+		{key: `online`, verbs: []string{`online`}, item: personItem(onlineAct)},
+		{key: `followers`, verbs: []string{`set`}, item: personItem(followersAct)},
+	}},
 	{key: buttons.GroupStealth, label: `Stealth`, group: []moreEntry{
 		{key: `sneak`, verbs: []string{`sneak`}, item: sneakItem},
 		{key: `shadow`, verbs: []string{`shadow`}, item: shadowItem, level: shadowLevel},
@@ -158,7 +171,7 @@ func (e moreEntry) groupItems(s *interactScan) []buttons.Item {
 func (e moreEntry) groupAria(shown []buttons.Item) string {
 	names := make([]string, 0, len(shown))
 	for _, it := range shown {
-		names = append(names, strings.ToLower(it.Label))
+		names = append(names, spokenSwitches.Replace(strings.ToLower(it.Label)))
 	}
 	return e.label + `: ` + strings.Join(names, `, `)
 }
diff --git a/internal/usercommands/party.go b/internal/usercommands/party.go
index 4c8664366..414143784 100644
--- a/internal/usercommands/party.go
+++ b/internal/usercommands/party.go
@@ -471,7 +471,7 @@ func cmdPartyList(user *users.UserRecord, currentParty *parties.Party) {
 
 func cmdPartyAutoattack(user *users.UserRecord, currentParty *parties.Party, rest string) {
 	// Default is on — only "off" disables it
-	wasOn := user.Character.GetSetting("autoattack") != "off"
+	wasOn := autoAssists(user)
 
 	if rest == `on` {
 		user.Character.SetSetting("autoattack", "")
```

In the same file's header comment, replace `3b-1c` / `People` with `3b-1c-2 and 3b-1c-3 People`. In `internal/buttons/layout.go`, the comment `3b-1b Companions, Recover and People` becomes `3b-1b Companions and Recover, 3b-1c-2 People`.

- [ ] **Step 6: Run** `go test ./internal/usercommands -run TestPeople_`. Expected: ok.

- [ ] **Step 7: Break it seven ways**, one at a time, undoing each exact line after. Each must fail a `TestPeople_` test:
  1. `inParty` returns `p != nil`.
  2. `stillOffers` returns a func that is always true.
  3. `canInvite` drops `parties.Get(id) == nil`.
  4. `tkPerson`'s first loop tests `things[i].Sight > k.need`, and its second loop is removed.
  5. `assistNow` drops the `Sees` check.
  6. `assistItem`'s press check drops `now.UserId == id`.
  7. `answerItem`'s press check takes any invitation.

Commit with Task 3: the older guards fail until then.

### Task 3: Guards, scenes and the recorded buttons

- [ ] **Step 1: Teach the tests and guards**

```diff
diff --git a/internal/usercommands/touch_targets_test.go b/internal/usercommands/touch_targets_test.go
index 01105b5d6..4f4e0c4ed 100644
--- a/internal/usercommands/touch_targets_test.go
+++ b/internal/usercommands/touch_targets_test.go
@@ -314,6 +314,8 @@ func declaredRules() []*targetRule {
 		// Interact's rows (Task 4).
 		ruleTalk, ruleConsider, ruleLook, ruleGet, ruleLoot, ruleCorpse, ruleContainer, ruleLock,
 		ruleRecipient, ruleMark, ruleShadow, ruleDisenchant,
+		// More > People (plan 3b-1c-2).
+		ruleFollow, ruleInvite,
 		// Attack, Taunt's level and the moves (Task 5).
 		ruleAttack, ruleSwitch, ruleTaunt,
 		// The enchant slot pick (Task 9), for two recipes.
diff --git a/internal/usercommands/touch_more_test.go b/internal/usercommands/touch_more_test.go
index a24d24be7..35caa700b 100644
--- a/internal/usercommands/touch_more_test.go
+++ b/internal/usercommands/touch_more_test.go
@@ -44,23 +44,23 @@ func moreKeys(t *testing.T, user *users.UserRecord, room *rooms.Room, path ...st
 
 // Spec 3b section 2, plan 3b-1a M2: More's level is its groups with
 // something in them, then Hint and Help, always; with no skill and no
-// lantern, a standing player has Recover (Rest, Sleep), Hint and Help. Every item
+// lantern, a standing player has Recover (Rest, Sleep), People, Hint and Help. Every item
 // speaks.
 func TestMore_HintAndHelpAlwaysStealthWhenItApplies(t *testing.T) {
 	t.Cleanup(seedAllRegistries())
 	user, room := getTestUserAndRoom(t)
 	user.Character.QuestProgress = map[int]string{44: "start"}
-	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
+	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
 	user.Character.QuestProgress = map[int]string{44: "end"}
-	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room), "Hint's fixed home stays with no quest")
+	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room), "Hint's fixed home stays with no quest")
 	top := moreLevel(t, interactCtx(user, room))
-	require.Equal(t, "hint", top[1].Line, "Hint runs hint")
-	require.False(t, top[1].Opens)
-	require.Equal(t, "help", top[2].Line, "a tap on Help runs help")
-	require.Equal(t, buttons.GroupHelp, top[2].LongSub, "a long press on Help opens its categories")
+	require.Equal(t, "hint", top[2].Line, "Hint runs hint")
+	require.False(t, top[2].Opens)
+	require.Equal(t, "help", top[3].Line, "a tap on Help runs help")
+	require.Equal(t, buttons.GroupHelp, top[3].LongSub, "a long press on Help opens its categories")
 
 	user.Character.SetSkill(string(skills.Skullduggery), 1)
-	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
+	require.Equal(t, []string{buttons.GroupRecover, buttons.GroupPeople, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, moreKeys(t, user, room))
 	require.Equal(t, []string{"sneak"}, moreKeys(t, user, room, buttons.GroupStealth), "rank 1: no Shadow")
 
 	user.Character.SetSkill(string(skills.Skullduggery), 3)
@@ -75,8 +75,8 @@ func TestMore_HintAndHelpAlwaysStealthWhenItApplies(t *testing.T) {
 	}
 }
 
-// In a fight, More offers what the registry allows there (H14): Hint and Help,
-// Stealth without Sneak and Shadow, so with no lantern no Stealth at all,
+// In a fight, More offers what the registry allows there (H14): People, Hint and
+// Help, Stealth without Sneak and Shadow, so with no lantern no Stealth at all,
 // and with a worn hooded lantern Stealth holds the hood face alone (hood is
 // allowed in a fight, not when downed, so the test tells the two flags apart).
 func TestMore_AFightOffersWhatTheRegistryAllows(t *testing.T) {
@@ -90,12 +90,12 @@ func TestMore_AFightOffersWhatTheRegistryAllows(t *testing.T) {
 		}
 		return out
 	}
-	require.Equal(t, []string{buttons.GroupHint, buttons.GroupHelp}, keys())
+	require.Equal(t, []string{buttons.GroupPeople, buttons.GroupHint, buttons.GroupHelp}, keys())
 	require.Nil(t, moreLevel(t, fight, buttons.GroupStealth, "shadow"), "Shadow's pick does not open in a fight")
 
 	_, worn, why := user.Character.Wear(items.New(hoodTestLanternItem))
 	require.True(t, worn, why)
-	require.Equal(t, []string{buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, keys())
+	require.Equal(t, []string{buttons.GroupPeople, buttons.GroupStealth, buttons.GroupHint, buttons.GroupHelp}, keys())
 	require.Equal(t, []string{"hood"}, keys(buttons.GroupStealth), "Sneak and Shadow are not allowed in a fight; Hood is")
 }
 
@@ -137,7 +137,7 @@ func TestMore_EveryVerbIsACommand(t *testing.T) {
 		require.Contains(t, e.verbs, verb, "%s's line runs one of its verbs", e.key)
 		checked++
 	}
-	require.Equal(t, 6, checked, "premise: rest, sleep, sneak, hood, hint and help each built a line")
+	require.Equal(t, 8, checked, "premise: rest, sleep, online, followers, sneak, hood, hint and help each built a line")
 }
 
 // helpTopicsFixture loads the shipped keywords.yaml and the dogmud help
diff --git a/internal/usercommands/touch_rollup_test.go b/internal/usercommands/touch_rollup_test.go
index d1dea1b84..6c8edfa89 100644
--- a/internal/usercommands/touch_rollup_test.go
+++ b/internal/usercommands/touch_rollup_test.go
@@ -227,7 +227,7 @@ func TestRollUp_MoreGroups(t *testing.T) {
 	t.Run("Stealth holding Sneak alone", func(t *testing.T) {
 		ctx := sceneCtx(t, sneakOnlyScene)
 		lv := openPathOn(t, ctx, buttons.RoleMore)
-		require.Equal(t, []string{"Recover", "Sneak", "Hint", "Help"}, levelLabels(lv), "Sneak in Stealth's place; Recover holds two")
+		require.Equal(t, []string{"Recover", "People", "Sneak", "Hint", "Help"}, levelLabels(lv), "Sneak in Stealth's place; Recover holds two")
 		require.Equal(t, "sneak", buttons.Press(ctx.Fresh(), labelled(t, lv, "Sneak").Id, false).Line)
 		require.Equal(t, []string{"Rest", "Sleep"}, levelLabels(openPathOn(t, ctx, buttons.RoleMore, "Recover")))
 	})
@@ -260,6 +260,7 @@ func TestRollUp_AMenuThatAsksWhichStays(t *testing.T) {
 		{thief, buttons.RoleInteract, []string{"Steal"}},
 		{thief, buttons.RoleInteract, []string{"Plant"}},
 		{thief, buttons.RoleMore, []string{"Stealth", "Shadow"}},
+		{sceneNamed(t, "an NPC room"), buttons.RoleMore, []string{"People", "Invite"}},
 		{shop, buttons.RoleInteract, []string{"Give"}},
 		{shop, buttons.RoleInteract, []string{"Shop", "Sell"}},
 		{shop, buttons.RoleInteract, []string{"Shop", "Buy"}},
@@ -305,6 +306,7 @@ var groupRules = func() []groupRule {
 	isLockAction := allOf(`unlock`, `picklock`, `lock`, `defuse`)
 	rules := []groupRule{
 		{root: buttons.RoleMore, key: buttons.GroupRecover, why: `Recover sorts the player's own actions`},
+		{root: buttons.RoleMore, key: buttons.GroupPeople, why: `People sorts the party, following and who is online`},
 		{root: buttons.RoleMore, key: buttons.GroupStealth, why: `Stealth sorts the player's own actions`},
 		{root: buttons.RoleMore, path: []string{buttons.GroupCompanions}, key: `companion:*`, why: `a companion's menu is what it can be told`,
 			only: func(keys []string) bool { return slices.Contains(keys, `look`) }},
diff --git a/internal/usercommands/touch_targets_guard_test.go b/internal/usercommands/touch_targets_guard_test.go
index b5adf04cb..441b993cd 100644
--- a/internal/usercommands/touch_targets_guard_test.go
+++ b/internal/usercommands/touch_targets_guard_test.go
@@ -59,6 +59,8 @@ var knownHoldsBuilders = map[string]string{
 	`quaffsPile`:     `quaff still finds a copy of the pile it takes, bandolier then pack`,
 	`holdsCompanion`: `the companion list is as built, so the ref finds the same record`,
 	`assistIs`:       `the companion list is as built, and auto-assist is unchanged`,
+	// Plan 3b-1c-2: More > People.
+	`stillOffers`: `the party, follow or switch that showed the button is unchanged`,
 }
 
 // unboundItems are the pressable level items that name no object a test
@@ -91,6 +93,16 @@ var unboundItems = map[string]string{
 	`sleep`: `the player's own posture: holdsPosture checks the position still offers it`,
 	`stand`: `the player's own posture: holdsPosture checks the position still offers it`,
 	`wake`:  `the player's own posture: holdsPosture checks the position still offers it`,
+	// Plan 3b-1c-2, More > People: the player's own party, follow and
+	// switches (stillOffers checks each; TestPeople_* take each away).
+	`party`:                `the player's own party`,
+	`party accept`:         `the player's own invitation`,
+	`party decline`:        `the player's own invitation`,
+	`party leave`:          `the player's own party`,
+	`party autoattack off`: `the player's own switch`,
+	`follow stop`:          `the player's own follow`,
+	`online`:               `everyone online`,
+	`set followers off`:    `the player's own switch`,
 	// U16: Rally and Warcry check the move (rhetoricHolds), no object.
 	`rally`:  `a Rhetoric shout names no object: rhetoricHolds checks the move is still listed`,
 	`warcry`: `a Rhetoric shout names no object: rhetoricHolds checks the move is still listed`,
@@ -713,6 +725,12 @@ var topBuildCosts = map[string]topCost{
 	// nothing (More's face reads none of them).
 	"a companion and a meal / upright":  {2, 1, 0},
 	"a companion and a meal / sideways": {2, 1, 0},
+	// Plan 3b-1c-2: People is read only when More opens, so a party adds
+	// nothing; the third player here is the third scan.
+	"a party leader who follows a creature / upright":  {3, 1, 0},
+	"a party leader who follows a creature / sideways": {3, 1, 0},
+	"a party invitation / upright":                     {2, 1, 0},
+	"a party invitation / sideways":                    {2, 1, 0},
 }
 
 // topBuildCostOf is topCost for one BuildTop of sc on deck.
diff --git a/internal/usercommands/touch_interact_guard_test.go b/internal/usercommands/touch_interact_guard_test.go
index 315a3c25a..d09cb3941 100644
--- a/internal/usercommands/touch_interact_guard_test.go
+++ b/internal/usercommands/touch_interact_guard_test.go
@@ -15,10 +15,12 @@ import (
 	"github.com/GoMudEngine/GoMud/internal/crafting"
 	"github.com/GoMudEngine/GoMud/internal/events"
 	"github.com/GoMudEngine/GoMud/internal/exit"
+	"github.com/GoMudEngine/GoMud/internal/follow"
 	"github.com/GoMudEngine/GoMud/internal/gamelock"
 	"github.com/GoMudEngine/GoMud/internal/items"
 	"github.com/GoMudEngine/GoMud/internal/messaging"
 	"github.com/GoMudEngine/GoMud/internal/mutations"
+	"github.com/GoMudEngine/GoMud/internal/parties"
 	"github.com/GoMudEngine/GoMud/internal/rooms"
 	"github.com/GoMudEngine/GoMud/internal/skills"
 	"github.com/GoMudEngine/GoMud/internal/spells"
@@ -310,6 +312,21 @@ var touchScenes = []touchScene{
 		u.Character.PotionItems = append(slices.Clone(wasB), items.New(testTonicId))
 		withCompanions(t, u, characters.CompanionInfo{MobId: 9902, Name: "Gravelfist", SourceType: characters.CompanionConjured})
 	}},
+	// Plan 3b-1c-2: More > People for a party's leader who follows someone,
+	// and for a player with an invitation waiting.
+	{name: "a party leader who follows a creature", setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
+		addPlayer(t, r)
+		p := partyOf(t, u.UserId, 2)
+		t.Cleanup(func() { p.Disband() })
+		t.Cleanup(follow.ResetForTest())
+		follow.StartFollowForTest(follow.Who{MobInstanceId: 100}, follow.Who{UserId: u.UserId})
+	}},
+	{name: "a party invitation", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
+		p := parties.New(2)
+		require.NotNil(t, p)
+		t.Cleanup(func() { p.Disband() })
+		require.True(t, p.InvitePlayer(u.UserId))
+	}},
 }
 
 // raiserScene is the caster scene with the last cast Raise Skeleton at the
```

- [ ] **Step 2: The coverage table.** The plan id splits in two, eight rows stop waiting, and the rows the spec added on 2026-12-12 go in.

```diff
diff --git a/internal/buttons/coverage.yaml b/internal/buttons/coverage.yaml
index 42b3a8ccf..34b04f78f 100644
--- a/internal/buttons/coverage.yaml
+++ b/internal/buttons/coverage.yaml
@@ -26,7 +26,6 @@ commands:
     home: "Interact > Corpse > Assess"
   - verb: assist
     home: "More > People > Assist"
-    plan: "3b-1c"
   - verb: attack
     home: "Attack"
   - verb: auction
@@ -119,7 +118,8 @@ commands:
     home: "Combat: Flee"
   - verb: follow
     home: "More > People > Follow"
-    plan: "3b-1c"
+  - verb: follow stop
+    home: "More > People > Unfollow"
   - verb: forage
     home: "Interact > Forage"
   - verb: gc
@@ -196,24 +196,35 @@ commands:
     home: "Interact > Shop > Offer"
   - verb: online
     home: "More > People > Who's online"
-    plan: "3b-1c"
   - verb: party
     home: "More > People"
-    plan: "3b-1c"
   - verb: party accept
     home: "More > People > Accept"
-    plan: "3b-1c"
   - verb: party autoattack
     home: "More > People > Auto-assist"
-    plan: "3b-1c"
   - verb: party chat
     typed: "say and the channels (spec 7.5)"
+  - verb: party decline
+    home: "More > People > Decline"
+  - verb: party disband
+    home: "More > People > Disband"
+    plan: "3b-1c-3"
+  - verb: party gold
+    home: "More > People > Split gold"
+    plan: "3b-1c-3"
   - verb: party invite
     home: "More > People > Invite"
-    plan: "3b-1c"
+  - verb: party kick
+    home: "More > People > Kick"
+    plan: "3b-1c-3"
   - verb: party leave
     home: "More > People > Leave party"
-    plan: "3b-1c"
+  - verb: party loot
+    home: "More > People > Loot rule"
+    plan: "3b-1c-3"
+  - verb: party promote
+    home: "More > People > Promote"
+    plan: "3b-1c-3"
   - verb: party say
     typed: "say and the channels (spec 7.5)"
   - verb: password
@@ -282,6 +293,8 @@ commands:
     home: "Interact > Shop > Sell"
   - verb: set
     typed: "spec 7.5"
+  - verb: set followers
+    home: "More > People > Followers"
   - verb: setdesc
     typed: "spec 7.5"
   - verb: sethome
diff --git a/internal/guards/touch_coverage_guard_test.go b/internal/guards/touch_coverage_guard_test.go
index f6cf360c0..9a2b30eb2 100644
--- a/internal/guards/touch_coverage_guard_test.go
+++ b/internal/guards/touch_coverage_guard_test.go
@@ -33,7 +33,7 @@ type touchCoverageRow struct {
 }
 
 var (
-	touchPlans  = map[string]bool{`3a-2`: true, `3b-0a`: true, `3b-0b`: true, `3b-1a`: true, `3b-1b`: true, `3b-1c`: true, `3b-2`: true, `3b-3`: true, `3c`: true, `3d`: true, `3e`: true, `3f`: true, `3g`: true}
+	touchPlans  = map[string]bool{`3a-2`: true, `3b-0a`: true, `3b-0b`: true, `3b-1a`: true, `3b-1b`: true, `3b-1c-2`: true, `3b-1c-3`: true, `3b-2`: true, `3b-3`: true, `3c`: true, `3d`: true, `3e`: true, `3f`: true, `3g`: true}
 	touchPanels = map[string]bool{`4a`: true, `4b`: true, `4c`: true, `4d`: true, `4e`: true}
 )
 
@@ -199,7 +199,7 @@ func TestTouchCoverage_CanFail(t *testing.T) {
 // day does after the merge; this list fails in the plan's own branch, so a
 // row left pending never reaches master. Each touch plan's guard task adds
 // its plan here (3c: plan 3c Task 10).
-var touchPlansBuilt = []string{`3a-2`, `3f`, `3c`, `3e`, `3b-0a`, `3b-0b`, `3b-1a`, `3b-1b`}
+var touchPlansBuilt = []string{`3a-2`, `3f`, `3c`, `3e`, `3b-0a`, `3b-0b`, `3b-1a`, `3b-1b`, `3b-1c-2`}
 
 // builtPlanRows names each row still waiting on a plan in built.
 func builtPlanRows(rows []touchCoverageRow, built []string) []string {
```

- [ ] **Step 3: Record the buttons again**

Run: `UPDATE_TOUCH_GOLDEN=1 go test ./internal/usercommands -run 'TestTouchDeck_Golden$'`
Then read `git diff -U0 internal/usercommands/testdata/touch_deck_golden.txt | grep '^-[^-]'`. Expected: every removed line is under `root="more"`, at depth 1 (Hint, Help and Stealth move one place; the count line grows by one). Anything else is a fault: stop. Read the added `root="more"` rows too: each key beside the line it sends.

- [ ] **Step 4: Run** `go test ./internal/usercommands ./internal/follow ./internal/buttons ./internal/guards ./modules/gmcp`. Expected: five ok.

- [ ] **Step 5: Commit**

```bash
git add internal/usercommands/touch_people.go internal/usercommands/touch_people_test.go internal/usercommands/touch_targets.go internal/usercommands/touch_more.go internal/usercommands/party.go internal/usercommands/touch_targets_test.go internal/buttons/layout.go internal/usercommands/touch_more_test.go internal/usercommands/touch_rollup_test.go internal/usercommands/touch_targets_guard_test.go internal/usercommands/touch_interact_guard_test.go internal/buttons/coverage.yaml internal/guards/touch_coverage_guard_test.go internal/usercommands/testdata/touch_deck_golden.txt
git commit -F - <<'EOF'
feat(touch): More > People: party, follow, assist, who's online, followers (#779)

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
EOF
```

### Task 4: Docs

- [ ] **Step 1: `internal/usercommands/context.md`.** In "More and Hint", add `touch_people.go`, plan 3b-1c-2 to the heading, and after Recover's description add: "then People (`touch_people.go`: `personAct` rows, each a typed command shown while its `when` holds and pressed through `stillOffers`; `answerItem` is Accept or Decline, bound to the party that invited; a switch is two rows keyed by what the press does; `inviteLevel` by `ruleInvite` and `followLevel` by `ruleFollow`; `assistItem` while `assistNow` finds the member a bare assist helps, by `assistDefault`). `spokenSwitches` says a shortened switch whole in the group's aria. `inParty` tells a member from someone only invited, which `parties.Get` does not." In "Targets: start here", add `ruleFollow` and `ruleInvite` to the list of rules, and make `tkPerson`'s line: "creatures, then players, seen clearly (Give, Invite); for a rule whose `need` takes shapes, then every figure in the room's order (Follow)."
- [ ] **Step 2: `internal/follow/context.md`.** Name `Following` (whom a character follows by `follow`) among the readers beside `LeaderOf`, with why both exist (F7).
- [ ] **Step 3: The 3b spec.** Under the 2026-12-12 amendment add: "**Plan 3b-1c was built as 3b-1c-2 (the player's side) and 3b-1c-3 (the leader's tools, and Split gold for any member).** On the buttons, Auto-assist reads `Auto: on` and Followers reads `Fol: on` (owner 2026-12-18), since the full words lose their on or off at six characters a line."
- [ ] **Step 4: `docs/PATCH_NOTES.md`**, a new entry at the top with the merge date:

```markdown
## <merge date> (touch)

- More now has People. See your party, invite someone, accept or decline an
  invitation, leave, and turn auto-assist on or off.
- People also lets you follow or stop following someone, join a party
  member's fight, see who is online, and choose whether others can follow you.
```

- [ ] **Step 5: `docs/README.md`.** Add a row for this plan and one for `roadmaps/touch-arc-mocks/s21-people.html`.
- [ ] **Step 6: Run** `python tools/context_md_audit.py`; expect no new finding. Commit the five files by name: `docs(touch): the People menu (#779)`.

### Task 5: Checks, the hands-on test and the merge

- [ ] **Step 1: Gates** (skill `dogmud-shipping`): `gofmt -l internal/ modules/`, `go build ./...`, `go vet ./...`, `bash tools/lint.sh`, `go test ./...`, the isolated boot check.
- [ ] **Step 2: Skeptics** in CAR mode on the branch; verify each finding against source; add the field-feedback entry.
- [ ] **Step 3: Dry-run the hands-on steps** in the real page at 360 x 800 with two new characters, and take a screenshot of People alone, invited and leading.
- [ ] **Step 4: Hands-on** (owner and Malia, or one person with a phone and a computer). Two characters made with `new`, in the same room:
  1. On the phone: More > People > Invite > the other player. The other reads the invitation.
  2. On the phone: More > People > Party list shows the other as Invited.
  3. Swap: the other invites the phone's player instead (leave first). The phone shows Accept and Decline; Accept joins.
  4. People now shows Party list, Leave party and Auto: on. Tap Auto; open People again: Auto: off.
  5. Leave party. Follow > the other player. The other walks off: the phone's player goes along. Unfollow stops it.
  6. Tap Fol: on. The other types `follow <name>` and is refused. Tap it again to allow it.
  7. Who's online lists both.
- [ ] **Step 5:** PR with `--repo pruuk/DOGMud`, body "Part of #779"; merge with `--merge` once CI is green and the hands-on is approved. Comment on #779: People's first half landed, the leader's tools are next.

## Interim (P24)

Until 3b-1c-3, Kick, Promote, Loot rule, Disband and Split gold stay typed. An invitation does not bring a button forward on the main buttons: the invited player opens More > People.

## Review record

**Skeptics, plan review against the repo, 2026-12-18:** 11 findings (1 medium, 10 low) and 3 observations. Each was checked against source. The code blocks above already hold the fixes, and the five touched packages were run again after them.

| Finding | Answer |
|---|---|
| A-001 Assist showed when the foe could not be seen or was gone | Fixed: `assistNow` asks `Visible.Sees`; tests for dark, hidden and left |
| A-002 Split gold filed as a leader's tool | Fixed: any member may split |
| A-003 no test of which line each button sends | Fixed: `TestPeople_EachButtonSendsItsLine` |
| A-004 three Assist rules untested | Fixed: `TestPeople_AssistHidesWhenItWouldNotHelp` |
| A-005 the file header promised more than Invite's list does | Header corrected; `party invite` refuses safely |
| A-006 an old Accept could answer a newer invitation | Fixed: bound to the party, in the key and at the press |
| A-007 People's spoken label read the short forms aloud | Fixed: `spokenSwitches` |
| A-008 "nobody can walk with you" was wrong for companions | Reworded |
| A-009 an invited player's menu does not say who invited them | Owner question 3 |
| A-010 the claim about the order of figures was false | Reworded: it is Consider's order |
| A-011 the new rules were not in `declaredRules` | Added |
| A-012 a second copy of the auto-assist default | `party autoattack` reads `autoAssists` |
| A-013 a stale comment on `need` | Corrected |
| A-014 "Auto" differs from the companion's "Assist" | Stated in owner question 2 |

## Questions for the owner

All answered 2026-12-18; the plan was approved with them. None open.

1. **The Followers button's word.** "Followers: on" is cut on a phone before the on or off. Offered: "Flwrs: on", or a word of the owner's. **Answered: "Fol: on".**
2. **The People menu as drawn**, "Auto: on" for auto-assist included (the companion switch says "Assist: on"; here a plain Assist button sits in the same menu). **Answered: "looks fine".**
3. **Should someone who is only invited see Party list?** A: no, the invitation names who asked unless it was too dark. B: yes, with the game's "You haven't accepted" line under the list. **Answered: A.**

**Skeptics, review of the build, 2026-12-18 (CAR):** 5 findings, 1 concern and 4 observations, all low. The branch holds the fixes; the code blocks above are the plan as approved, so read the branch for the final text.

| Finding | Answer |
|---|---|
| A-001 an old Assist press could join the member's next fight | The press check holds the foe too |
| A-002 Assist's spoken label named a member the player cannot make out | "Assist your party" unless seen clearly |
| A-003 Assist was offered against a foe attack refuses | `attackTurnsDown`, asked at full sight only (B40) |
| A-004 an old Leave could leave a newer party | `onePartyItem` binds Accept, Decline and Leave. Unfollow ends whatever follow there is, as its label says |
| A-005 the invited step could not catch a wrong Invite | Cordelia is there from the start |
| A-006 "Auto: on" does not cover a leader attacking a player | Dormant: PvP ships disabled, and nothing calls `SetAutoAttack`, so typed play has the same gap |
| A-007 attack kept its own copy of the auto-assist default | `attack` reads `autoAssists` |
| A-008 typed `assist` works for someone only invited; the button does not show | Kept: an invitation is not membership |
| A-009 the guard's words on `stillOffers` were too broad | Reworded |
| A-010 Follow lists someone whose followers are off | Kept, as the spec lists everyone seen; the command says why it refuses. Tested |

## Deploy notes

None. No config, no save change. No deploy until the touch arc is finished (owner 2026-12-09).
