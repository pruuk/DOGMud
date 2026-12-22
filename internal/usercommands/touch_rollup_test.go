package usercommands

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/gamelock"
	"github.com/GoMudEngine/GoMud/internal/items"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/skills"
	"github.com/GoMudEngine/GoMud/internal/users"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/stretchr/testify/require"
)

// Menus of one option (#1044) on the real deck: a menu that only groups
// actions rolls up (buttons.Item.Group), a menu that asks who or what never
// does, even with one choice (owner 2026-12-18: "Each is a real decision").
// internal/buttons/rollup_test.go holds the rule itself.

// levelLabels are lv's button labels in cell order.
func levelLabels(lv buttons.Level) []string {
	out := []string{}
	for _, b := range lv.Items {
		out = append(out, b.Label)
	}
	return out
}

// labelled is lv's button reading label.
func labelled(t *testing.T, lv buttons.Level, label string) buttons.Button {
	t.Helper()
	i := slices.IndexFunc(lv.Items, func(b buttons.Button) bool { return b.Label == label })
	require.GreaterOrEqual(t, i, 0, "%q is offered, got %q", label, levelLabels(lv))
	return lv.Items[i]
}

// sceneCtx starts sc and is its deck context, with no cell width reported,
// so every label is whole.
func sceneCtx(t *testing.T, sc touchScene) *buttons.Context {
	t.Helper()
	user, room := startScene(t, sc)
	ctx := interactCtx(user, room)
	ctx.ScreenReader = sc.sr
	return ctx
}

// fireOnlyScene is a screen reader in a fight with two foes whose only move
// is Fire, so Attack's pick ends with a Special attacks menu of one.
var fireOnlyScene = touchScene{name: "a screen reader whose only move is Fire", sr: true,
	setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		addSkeleton(t, r, 101)
		fight(t, u)
		engageFoe(t, u, 100)
		engageFoe(t, u, 101)
		holdLoadedBow(t, u)
	}}

// Each real menu that only groups actions, holding one thing to do, shows
// that thing in its place, and one that is the only choice is skipped.
func TestRollUp_RealMenus(t *testing.T) {
	for _, row := range []struct {
		name  string
		scene touchScene
		role  string
		long  bool
		steps []string          // labels opened below role
		all   []string          // the level's labels, in cell order; nil when only shows matters
		shows []string          // labels it holds
		gone  []string          // labels it does not
		back  string            // Back's label, empty for none
		press map[string]string // label to the start of the line its tap runs
	}{
		{name: "Cast with no spell opens the Rhetoric moves", scene: sceneNamed(t, "an NPC room"), role: buttons.RoleCast,
			all: []string{"Taunt", "Rally", "Warcry"}, press: map[string]string{"Rally": "rally"}},
		// Stage 3g-3: Corpse carries an active LongTrigger on non-screen-reader
		// decks, so it stays visible instead of rolling up to Assess.
		{name: "a corpse you can only assess keeps Corpse for LongTrigger", scene: sceneNamed(t, "a player corpse"), role: buttons.RoleInteract,
			shows: []string{"Corpse"}, gone: []string{"Assess"}},
		{name: "one companion", scene: sceneNamed(t, "a companion and a meal"), role: buttons.RoleMore, steps: []string{"Companions"},
			all: []string{"Look", "Assist: off", "Dismiss"}, back: "More", press: map[string]string{"Dismiss": "dismiss Gravelfist"}},
		// Enhancement (Iron Will), Mental (Identify) and Vital (Mend Flesh)
		// hold one spell each; Elemental and Manifestation hold two.
		{name: "a school of one spell", scene: sceneNamed(t, "a caster"), role: buttons.RoleCast, long: true,
			all: []string{"Elem", "Will", "Manif", "Ident", "Mend", "Rhetor"}, press: map[string]string{"Will": "cast iron-will"}},
		{name: "an enchanting circle and no recipe", scene: sceneNamed(t, "an enchanting circle"), role: buttons.RoleInteract,
			shows: []string{"Disenchant"}, gone: []string{"Craft"}},
		{name: "Disenchant still asks which item", scene: sceneNamed(t, "an enchanting circle"), role: buttons.RoleInteract, steps: []string{"Disenchant"},
			all: []string{"Iron Sword"}, back: "Interact", press: map[string]string{"Iron Sword": "disenchant !"}},
		{name: "a screen reader's one special attack", scene: fireOnlyScene, role: buttons.RoleAttack,
			all: []string{"Skeleton #1", "Skeleton #2", "Fire"}, press: map[string]string{"Fire": "fire #100"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			ctx := sceneCtx(t, row.scene)
			lv := openPathFrom(t, ctx, row.role, row.long, row.steps...)
			got := levelLabels(lv)
			if row.all != nil {
				require.Equal(t, row.all, got)
			}
			for _, l := range row.shows {
				require.Contains(t, got, l)
			}
			for _, l := range row.gone {
				require.NotContains(t, got, l)
			}
			if row.back == `` {
				require.Nil(t, lv.Back, "the first level shown: Back is the client's")
			} else {
				require.NotNil(t, lv.Back)
				require.Equal(t, row.back, lv.Back.Label)
			}
			for label, line := range row.press {
				res := buttons.Press(ctx.Fresh(), labelled(t, lv, label).Id, false)
				require.True(t, res.OK, "%q presses", label)
				require.True(t, strings.HasPrefix(res.Line, line), "%q runs %q, want %q", label, res.Line, line)
			}
		})
	}
	// Look's list opens on a long press, which openPathFrom's steps do not.
	t.Run("Look held in the dark opens Scan and Track", func(t *testing.T) {
		ctx := sceneCtx(t, sceneNamed(t, "a pitch-dark room"))
		top := openPath(t, ctx)
		res := buttons.Open(ctx.Fresh(), labelled(t, top, "Look").Id, 2, true)
		require.False(t, res.Reset)
		require.Equal(t, []string{"Scan", "Track"}, levelLabels(res.Level))
		require.Equal(t, "Interact", res.Level.Back.Label)
	})
}

// lockKit is what a one-lock scene's player holds.
type lockKit struct {
	key, picks, kit bool
	rank            int
	open            bool // the chest is unlocked
}

// lockScene is a room whose one lock is an iron chest's.
func lockScene(name string, k lockKit) touchScene {
	return touchScene{name: name, setup: func(t *testing.T, u *users.UserRecord, r *rooms.Room) {
		lock := gamelock.Lock{Difficulty: 5}
		if k.open {
			// Opened in a round still ahead ("a key holder" says why).
			lock.UnlockedRound = util.GetRoundCount() + 1000
		}
		require.Equal(t, !k.open, lock.IsLocked(), "premise: the lock's state")
		orig := r.Containers
		t.Cleanup(func() { r.Containers = orig })
		r.Containers = map[string]rooms.Container{"iron chest": {Lock: lock}}
		if k.key {
			u.Character.SetKey("key-1-iron chest", "1")
			t.Cleanup(func() { u.Character.SetKey("key-1-iron chest", "") })
		}
		u.Character.SetSkill(string(skills.Skullduggery), k.rank)
		t.Cleanup(func() { u.Character.SetSkill(string(skills.Skullduggery), 0) })
		if k.picks {
			carry(t, u, items.Item{ItemId: 90001, Spec: &items.ItemSpec{ItemId: 90001, Name: "lockpicks", Type: items.Lockpicks}})
		}
		if k.kit {
			carry(t, u, items.Item{ItemId: 90002, Spec: &items.ItemSpec{ItemId: 90002, Name: "Basic Disarm Kit", Type: items.Object}})
		}
	}}
}

// loneDefuseScene is a lock whose one action is Defuse.
var loneDefuseScene = lockScene("one lock, Defuse alone", lockKit{rank: 3, kit: true})

// lockScenes are the one-lock rooms: touchScenes' rooms with locks hold two.
var lockScenes = []touchScene{
	lockScene("one lock and its key", lockKit{key: true}),
	lockScene("one open lock and its key", lockKit{key: true, open: true}),
	lockScene("one lock and lockpicks", lockKit{rank: 1, picks: true}),
	loneDefuseScene,
	lockScene("one lock, its key and lockpicks", lockKit{key: true, rank: 1, picks: true}),
}

// One lock: Open says the one thing to be done (Unlock, Lock, Pick lock,
// which opens its own mini-game first), except a lone Defuse, which can
// spring the trap on one tap, so Open stays in front of it. Two things to do
// keep Open too.
func TestRollUp_OneLock(t *testing.T) {
	for i, want := range []struct {
		label, line string   // the button in Open's place and its line
		opens       []string // or the labels Open's level holds
	}{
		{label: "Unlock", line: `unlock "iron chest"`},
		{label: "Lock", line: `lock "iron chest"`},
		{label: "Pick lock", line: `picklock "iron chest"`},
		{label: "Open", opens: []string{"Defuse"}},
		{label: "Open", opens: []string{"Unlock", "Pick lock"}},
	} {
		sc := lockScenes[i]
		t.Run(sc.name, func(t *testing.T) {
			ctx := sceneCtx(t, sc)
			lv := openPath(t, ctx)
			got := levelLabels(lv)
			for _, l := range []string{"Open", "Unlock", "Lock", "Pick lock", "Defuse"} {
				if l != want.label {
					require.NotContains(t, got, l)
				}
			}
			b := labelled(t, lv, want.label)
			require.Equal(t, want.opens != nil, b.Opens)
			if want.opens != nil {
				require.Equal(t, want.opens, levelLabels(openPath(t, ctx, want.label)))
				return
			}
			res := buttons.Press(ctx.Fresh(), b.Id, false)
			require.True(t, res.OK)
			require.Equal(t, want.line, res.Line)
		})
	}
}

// sneakOnlyScene is a player whose Stealth holds Sneak alone: Shadow needs
// rank 3, Hood a lantern.
var sneakOnlyScene = touchScene{name: "a novice thief", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) {
	u.Character.SetSkill(string(skills.Skullduggery), 1)
	t.Cleanup(func() { u.Character.SetSkill(string(skills.Skullduggery), 0) })
}}

// More's groups: Stealth holding one action is that action, in More, and so
// is Recover (asleep it holds Wake alone); holding two or more each keeps
// its name.
func TestRollUp_MoreGroups(t *testing.T) {
	t.Run("Stealth holding Sneak alone", func(t *testing.T) {
		ctx := sceneCtx(t, sneakOnlyScene)
		lv := openPathOn(t, ctx, buttons.RoleMore)
		require.Equal(t, []string{"Character", "Recover", "Invite", "People", "Sneak", "Hint", "Help"}, levelLabels(lv), "Sneak in Stealth's place, Invite in Party's; Recover holds two")
		require.Equal(t, "sneak", buttons.Press(ctx.Fresh(), labelled(t, lv, "Sneak").Id, false).Line)
		require.Equal(t, []string{"Rest", "Sleep"}, levelLabels(openPathOn(t, ctx, buttons.RoleMore, "Recover")))
	})
	t.Run("Recover holding Wake alone", func(t *testing.T) {
		ctx := sceneCtx(t, touchScene{name: "a sleeper", setup: func(t *testing.T, u *users.UserRecord, _ *rooms.Room) { putAsleep(t, u) }})
		lv := openPathOn(t, ctx, buttons.RoleMore)
		require.Equal(t, []string{"Character", "Wake", "Hint", "Help"}, levelLabels(lv))
		require.Equal(t, "wake", buttons.Press(ctx.Fresh(), labelled(t, lv, "Wake").Id, false).Line)
	})
	t.Run("Stealth holding two", func(t *testing.T) {
		ctx := sceneCtx(t, sceneNamed(t, "a thief"))
		require.Equal(t, []string{"Sneak", "Shadow"}, levelLabels(openPathOn(t, ctx, buttons.RoleMore, "Stealth")))
	})
}

// A menu that asks who or what keeps its word and opens, with one choice.
func TestRollUp_AMenuThatAsksWhichStays(t *testing.T) {
	emptyChest := touchScene{name: "an empty open chest", setup: func(t *testing.T, _ *users.UserRecord, r *rooms.Room) {
		orig := r.Containers
		t.Cleanup(func() { r.Containers = orig })
		r.Containers = map[string]rooms.Container{"wooden chest": {}}
	}}
	thief, shop, meal := sceneNamed(t, "a thief"), sceneNamed(t, "a shop"), sceneNamed(t, "a companion and a meal")
	store := sceneNamed(t, "a storage room")
	for _, row := range []struct {
		scene touchScene
		role  string
		steps []string // the last is the menu that asks
	}{
		{thief, buttons.RoleInteract, []string{"Steal"}},
		{thief, buttons.RoleInteract, []string{"Plant"}},
		{thief, buttons.RoleMore, []string{"Stealth", "Shadow"}},
		{sceneNamed(t, "an NPC room"), buttons.RoleMore, []string{"Invite"}},
		{shop, buttons.RoleInteract, []string{"Give"}},
		{shop, buttons.RoleInteract, []string{"Shop", "Sell"}},
		{shop, buttons.RoleInteract, []string{"Shop", "Buy"}},
		{meal, buttons.RoleMore, []string{"Recover", "Eat or drink"}},
		{meal, buttons.RoleMore, []string{"Recover", "Quaff"}},
		{store, buttons.RoleInteract, []string{"Storage", "Put in"}},
		{store, buttons.RoleInteract, []string{"Storage", "Take out"}},
		{sceneNamed(t, "a forge"), buttons.RoleInteract, []string{"Craft"}},
		{emptyChest, buttons.RoleInteract, []string{"Wooden chest"}},
	} {
		t.Run(strings.Join(row.steps, " "), func(t *testing.T) {
			ctx := sceneCtx(t, row.scene)
			last := len(row.steps) - 1
			b := labelled(t, openPathOn(t, ctx, row.role, row.steps[:last]...), row.steps[last])
			require.True(t, b.Opens, "%q opens its list", b.Label)
			require.Len(t, openPathOn(t, ctx, row.role, row.steps...).Items, 1, "premise: one choice")
		})
	}
}

// groupRule is one menu that may be marked buttons.Item.Group, with why it
// asks for nothing. only is the condition on the keys its level holds, for a
// menu that is a group in some rooms and a pick in others.
type groupRule struct {
	root string
	path []string
	key  string // the item's key, or with a trailing "*" its start
	why  string
	only func(keys []string) bool
}

// allOf reports whether every key is one of these.
func allOf(these ...string) func([]string) bool {
	return func(keys []string) bool {
		return !slices.ContainsFunc(keys, func(k string) bool { return !slices.Contains(these, k) })
	}
}

// groupRules is every menu that may be marked. A new mark is named here with
// its reason before it ships: a mark on a menu that asks who or what would
// run that choice unasked.
var groupRules = func() []groupRule {
	isLockAction := allOf(`unlock`, `picklock`, `lock`, `defuse`)
	rules := []groupRule{
		{root: buttons.RoleMore, key: buttons.GroupCharacter, why: `Character sorts the player's own screens`},
		{root: buttons.RoleMore, key: buttons.GroupRecover, why: `Recover sorts the player's own actions`},
		{root: buttons.RoleMore, key: buttons.GroupParty, why: `Party sorts what the player may do with the party`},
		{root: buttons.RoleMore, key: buttons.GroupPeople, why: `People sorts following and who is online`},
		{root: buttons.RoleMore, key: buttons.GroupStealth, why: `Stealth sorts the player's own actions`},
		{root: buttons.RoleMore, path: []string{buttons.GroupCompanions}, key: `companion:*`, why: `a companion's menu is what it can be told`,
			only: func(keys []string) bool { return slices.Contains(keys, `look`) }},
		{root: buttons.RoleInteract, path: []string{`look`}, key: lookAroundStep, why: `Scout is Scan and Track`, only: allOf(`scan`, `track`)},
		{root: buttons.RoleAttack, key: movesStep, why: `a screen reader's Special attacks are the moves`},
		{root: buttons.RoleInteract, key: `corpse`, why: `one corpse: what can be done to it, never which`, only: allOf(`assess`, `salvage`)},
		{root: buttons.RoleInteract, key: `open`, why: `one lock: what can be done to it, never which, and never a lone Defuse`,
			only: func(keys []string) bool { return isLockAction(keys) && !slices.Equal(keys, []string{`defuse`}) }},
		{root: buttons.RoleInteract, key: `craft`, why: `no recipe to pick: Disenchant alone`,
			only: func(keys []string) bool { return slices.Equal(keys, []string{`disenchant`}) }},
	}
	for _, sc := range append(slices.Clone(castSchools), rhetoricSchool) {
		rules = append(rules, groupRule{root: buttons.RoleCast, key: sc.id, why: `a school sorts the casts`})
	}
	return rules
}()

// ruleFor is the index in groupRules of the rule naming key at root's path,
// -1 for none.
func ruleFor(root string, path []string, key string) int {
	return slices.IndexFunc(groupRules, func(r groupRule) bool {
		start, open := strings.CutSuffix(r.key, `*`)
		return r.root == root && slices.Equal(r.path, path) && (key == r.key || (open && strings.HasPrefix(key, start)))
	})
}

// groupViolations reads every provider's own levels in sc, tap and long
// press, and names each marked item groupRules does not allow; met counts
// the rules each allowed mark met, by index. It reads the providers and
// never Walk's items: rollUp has already put a wrongly marked menu of one
// out of sight by the time Walk sees the level.
func groupViolations(t *testing.T, sc touchScene, met map[int]int) []string {
	t.Helper()
	var out []string
	t.Run(sc.name, func(t *testing.T) {
		ctx := sceneCtx(t, sc)
		providers := buttons.Providers()
		for _, slot := range slices.Sorted(maps.Keys(providers)) {
			p := providers[slot]
			face, _ := p.Face(ctx)
			var read func(long bool, path []string)
			read = func(long bool, path []string) {
				at := func(path []string) (buttons.LevelFace, bool) {
					return p.Level(ctx, buttons.Descriptor{Slot: slot, Key: face.Key, Long: long, Path: path})
				}
				lf, ok := at(path)
				if !ok {
					return
				}
				for _, it := range lf.Items {
					step := it.LongSub
					if it.Opens {
						step = it.Sub
					}
					below := append(slices.Clone(path), step)
					if it.Group {
						bad := func(why string) {
							out = append(out, fmt.Sprintf(`%s: %s %q %q is marked Group: %s`, sc.name, slot, path, it.Key, why))
						}
						level, _ := at(below)
						i := ruleFor(slot, path, it.Key)
						switch {
						case i < 0:
							bad(`no rule allows it`)
						case groupRules[i].only != nil && !groupRules[i].only(keysIn(level.Items)):
							bad(fmt.Sprintf(`its level holds %q`, keysIn(level.Items)))
						case level.Stay && len(level.Items) == 1:
							bad(`its level of one stays open after a press, which a rolled-up action does not`)
						default:
							met[i]++
						}
					}
					if step != `` && len(below) < buttons.MaxDepth {
						read(long, below)
					}
				}
			}
			read(false, nil)
			read(true, nil)
		}
	})
	return out
}

// Only the menus of groupRules are marked as groups, in every scene. The
// sweep is held to have met every rule, so a rule no scene reaches fails.
func TestRollUp_OnlyTheseMenusAreGroups(t *testing.T) {
	met := map[int]int{}
	for _, sc := range append(append(slices.Clone(touchScenes), lockScenes...), sneakOnlyScene, fireOnlyScene) {
		require.Empty(t, groupViolations(t, sc, met))
	}
	for i, r := range groupRules {
		require.Positive(t, met[i], "premise: a scene has a marked %s %q (%s)", r.root, r.key, r.why)
	}
}

// markProbe is the real Interact with the item keyed key marked as a group
// wherever it opens a level.
type markProbe struct {
	interactProvider
	key string
}

func (p markProbe) Level(ctx *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
	lf, ok := p.interactProvider.Level(ctx, d)
	for i := range lf.Items {
		if lf.Items[i].Key == p.key && lf.Items[i].Opens {
			lf.Items[i].Group = true
		}
	}
	return lf, ok
}

// The mark guard can fail: a menu no rule names, each conditional rule with
// its condition broken, and a marked level of one that stays open. The first
// is the owner's case, Steal with one Skeleton here, which the walked deck
// hides: there the Steal button is already the theft.
func TestRollUp_TheGroupGuardCanFail(t *testing.T) {
	for _, probe := range []struct {
		key   string
		scene touchScene
		want  string
	}{
		{`steal`, sceneNamed(t, "a thief"), `no rule allows it`},
		{`corpse`, sceneNamed(t, "two same-stem corpses, one removed"), `its level holds`},
		{`open`, sceneNamed(t, "a thief"), `its level holds`},
		{`open`, loneDefuseScene, `its level holds ["defuse"]`},
		{`craft`, sceneNamed(t, "a forge"), `its level holds ["t-bar"]`},
	} {
		t.Run(probe.key+` in `+probe.scene.name, func(t *testing.T) {
			t.Cleanup(buttons.RegisterForTest(markProbe{key: probe.key}))
			bad := groupViolations(t, probe.scene, map[int]int{})
			require.Len(t, bad, 1)
			require.Contains(t, bad[0], fmt.Sprintf(`%q is marked Group`, probe.key))
			require.Contains(t, bad[0], probe.want)
		})
	}
	t.Run("a level of one that stays open", func(t *testing.T) {
		t.Cleanup(buttons.RegisterForTest(buttons.FuncProvider{SlotName: buttons.RoleMore,
			FaceFunc: func(*buttons.Context) (buttons.Face, bool) { return buttons.Face{Label: `More`, Opens: true}, true },
			LevelFunc: func(_ *buttons.Context, d buttons.Descriptor) (buttons.LevelFace, bool) {
				if len(d.Path) == 0 {
					return buttons.LevelFace{Items: []buttons.Item{{Key: buttons.GroupRecover, Label: `Recover`, Opens: true, Sub: buttons.GroupRecover, Group: true}}}, !d.Long
				}
				return buttons.LevelFace{Stay: true, Items: []buttons.Item{{Key: `eat`, Label: `Bread`, Line: `eat bread`}}}, true
			}}))
		bad := groupViolations(t, touchScene{name: "any room"}, map[int]int{})
		require.Len(t, bad, 1)
		require.Contains(t, bad[0], `stays open after a press`)
	})
}
