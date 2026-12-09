# conversation: Package Documentation

## Purpose

`internal/conversation` is the game side of talking to NPCs (quest arc #375
phase 1). It turns a player's `talk`, a topic choice, a `give` and a bonded
companion's question into `internal/dialogue` calls, speaks the lines, and
opens the menus through `internal/users`. `internal/dialogue` stays pure; this
package owns everything that needs a user, a room or a mob.

## Files

| File | What it holds |
|---|---|
| `playerstate.go` | `PlayerState(user)`: the `dialogue.PlayerState` callbacks over a character; `removeBackpackItem(user, itemId, prefer)` takes one item, the `prefer` instance when the player holds it (the one a `give` named) or else the first match. `takeableItems` is what a topic can take: the backpack, then the bandolier, where a potion lands by itself; `HasItem` (`requiresItem`) and `removeBackpackItem` both read it, so a hand-in reaches a potion the player never moved. `CarriesItem` (`carriesItem`) already reads the whole character. The component pouch stays out, since a quest item is never `is_component` |
| `marker.go` | `TopicsFor(mob)`: the mob's dialogue file when it has something to say, nil for no mob, no file or a charmed NPC; the one rule `Marker`, `Talk` and the touch deck's Talk button (`usercommands/touch_interact.go`) read. `Marker(viewerUserId, mob)`: the viewer's talk marker (`[?]`, `[!]`, `[*]` or empty), empty for a charmed NPC; installed as `rooms.NpcMarker` explicitly at boot by `wireConversationHooks` (`conversation_wiring.go` in `main`) and also by this package's `init`; the room roster and the GMCP `Room.Info` NPC list call it. `RefreshMarkers(userId)` queues `events.NpcMarkersChanged` (unique per player) so a GMCP client re-reads its NPC list |
| `give.go` | `Give(user, room, mob, itm) bool`: `give <item> <npc>` resolved against the NPC's topics before any transfer (R8). A topic wants the item through `requiresItem` (taken) or `carriesItem` (shown, never taken, so no handover line and the item stays with the player); the first eligible one in authored order runs through `resolve`, the same path as a menu choice (an offer shows its card and takes the item only on Accept), and takes the instance the player named (`give 2.purse`); a wanted item with no eligible topic is handed back by `handBack`, which first offers the give to the mob's tree as a `player_give` hand-back (`behaviortree.GiveHandBack`) so an authored refusal written for that item plays ("See Drunn first, then come back."), crediting nothing, and prints the generic "looks at the X and hands it back." line when no branch ran `return_item`; the item never moves; false (nothing changed) when no topic wants it or the NPC is charmed. `WantsItem(user, mob, itemId)` is the same test with nothing played, open topic or not: `usercommands/give.go` asks it before reaching into the bandolier |
| `companion.go` | `CompanionTopic(user, mob, what)`: resolves the owner's `companion-ask` words to one eligible info topic key (key, or the one label holding every word; never an offer, a hand-in or a `behavior` topic) plus the info labels for the refusal line; `AskForOwner(ownerId, mobInstanceId, key, authorized)`: plays that info topic as the owner choosing it, with no owner line and no menu; this package's `init` installs it as the companion NPC asker (`companionai.SetNpcAsker`), so the module's `sayto` reaches it through `companionai.AskNpc`; `modules/aicompanion` imports this package (as `talkflow`) only for `CompanionTopic` |
| `card.go` | `offerCardBody(t, q, names, lastRun)` is `cardBody` with the offer topic's `objective` (tier 1) replacing the first line; `cardBody(q, names, lastRun)`: the offer card's body (phase 2 spec 3, 4.3), the first step's description, `"Reward: " + quests.RewardSummary`, and for a repeatable the repeat line (the last-time line when `lastRun`); `talk.go`'s `offerCard` sets it as the card's `Body` with `cardNames(character)`, which is `questworld.Names()` plus `SkillMet` from the character's skill levels, so a repeat run's card leaves out training already met |
| `nextoffer.go` | `queueRedraw` brings the talk back after any choice that granted a quest token, on the event queue behind the grant: `events.TalkNextOffer` after a hand-in, `events.TalkMenuAgain` after anything else (an accepted offer). `HandleTalkNextOffer` (registered in `internal/hooks/hooks.go`) computes `nextOffers` once the final token has landed and pitches the one offer gated on it as if chosen (phase 2 spec 4.1), else re-shows the talk menu; `HandleTalkMenuAgain` re-shows the menu. Both say and open nothing while a menu gate holds or a prompt is open, so an offer waits in the talk menu with its `[!]` |
| `talk.go` | `Talk(user, room, mob)`: the approach line, opener and breadcrumbs, then the private talk menu (refused first with `TalkSightLine` when the player cannot see the NPC by name, `seesByName`); info and hand-in choices (player line, handover line, NPC reply; a choice that granted a quest token then has the talk menu redrawn from the event queue by `queueRedraw`, `nextoffer.go`), the offer pitch and its Accept / Topics / Leave card, and `player_topic` for `behavior` topics (a behavior topic whose effects landed closes the menu instead of re-showing it, R18). `cardMenu(label)` builds both cards (`offerCard`, `saleCard`): `menu.Confirm(label, "Accept", "Topics")` with `NoEnter`, entry `no` (Topics) marked `Back`, and the menu's own `Leave: "Leave"`, so every client reads `1. Accept`, `2. Topics`, `3. Leave` and the touch deck draws the same entries with the same words (plan 3f C100, below). `session` sets every talk menu's `Session.Topic` to "talk with <name>", which names the talk in its close lines |

## Sales

A `sale` topic (`dialogue.KindSale`) goes through `resolve` before the offer
branch. The player's line plays first. Without the skill for every recipe
(`dialogue.SaleReady`) the NPC says `notReadyText`, no card opens and the talk
menu returns. With it the NPC says the pitch and `saleCard` opens Accept /
Topics / Leave with the body `Price: N gold.`. Accept runs `acceptSale`, which re-checks
eligibility and readiness, applies the topic through `applyWithHandover` (an
unaffordable price prints "You don't have enough gold for that." and teaches
nothing), says `paidText`, and the menu reopens without the line once every
recipe is known. `PlayerState` wires `KnowsRecipe` to `Character.HasRecipe`,
`RecipeSkillMet` to the craft command's test (the recipe's skill at its
`SkillMinimum`) and `LearnRecipe` to `questengine.LearnRecipeWithNotice`, the
same learned line `GameBridge.LearnRecipe` prints.

## Rules

- `PlayerState` wires `Shelved` to `Character.IsShelved` (#375 phase 5), so
  `dialogue.Apply` can tell a resume of a set-aside quest from a first accept
  (no charge, no valued item again); see `internal/dialogue`.
- The offer card carries a `Body` (`card.go`): the first step's description,
  the reward line, and for a repeatable the "again" line (and a last-time line
  when `Character.LastRepeat`). An offer on cooldown or at its cap is not
  eligible (`dialogue.PlayerState.QuestOpen`), so it shows no `[!]` and no card.
- A choice that granted a quest token never redraws the talk menu itself:
  `queueRedraw` queues the redraw at `events.TalkNextOfferPriority` (45),
  after the grant (priority 0, queued by `GiveQuest`) and before a menu shown
  last (priority 50). The quest engine lands the token, prints the banner and
  rewards, and runs the step start (Hook 1) and any `quest_granted` trigger
  that moves the step (a trainer's own offer skips the arrival talk, #940), all
  before the redraw, so the menu reads the character as it then stands.
- A hand-in queues `events.TalkNextOffer` with its final token. When exactly
  one offer on this NPC is gated on that token and eligible,
  `HandleTalkNextOffer` pitches it, so the player reads completion, then the
  next pitch and card. Several next offers, or none, re-show the menu (the
  offers wait with their `[!]`).
- An accepted offer (the offer card's callback in `talk.go`), or any other
  grant, queues `events.TalkMenuAgain`; `HandleTalkMenuAgain` re-shows the
  talk menu, with a hand-in the step start opened on it.
- Both handlers say and open nothing while a menu gate holds or a prompt is
  open. `offerCardBody` builds the offer card's body with the topic's
  `objective`.
- Observers see a conversation, never a menu: the player's line and the NPC's
  answer go to the room through `actions.Say`; menus, cards and hints go to the
  player only.
- Every choice re-checks eligibility right before it acts. `StillValid` (the
  NPC in the same room, the room at full sight, the NPC perceived) runs
  before every choice; a failed check closes the menu with the context-lost
  line.
- Quest grants are queued (`events.Quest`), which is why the redraw after a
  grant waits behind it (above): drawn at once, the menu would still list an
  offer the player just accepted. The `[*]` objective marker
  (`PlayerState.Objective`, a `WouldFire` dry run over a
  `questengine.GameBridge`) then sees the landed token, so the new quest's
  next topic is marked on that menu.
- Every played topic raises the quest engine's `topic_heard`
  (`questengine.NotifyTopicHeard`) from `after`, once the topic's own effects
  landed and after the NPC's reply and hint: a menu choice, an accepted offer,
  a sale, and a companion's ask, which raises it for the owner. A refused
  apply raises nothing. So the quest lines a topic starts follow what the NPC
  said (owner ruling 2026-12-09; `TestPlayQuestLinesFollowTheReplyAndHint`).
- A behavior topic (a timed scene) closes the talk menu once its effects
  landed, whether chosen directly or accepted from an offer card; a refused
  behavior topic still re-shows the menu. The player talks again afterwards.
- An NPC with no eligible topic left opens no menu: once the last topic is
  used up the conversation simply ends.
- `Talk` checks `users.(*UserRecord).MenuBlockedReason` before anyone speaks:
  a gate rule or an open prompt gets one private refusal line and the room
  hears nothing. So does an NPC the player cannot see by name (spec 4 item
  1). At shapes sight every talk aim gets `TalkShapesLine` ("You need more
  light ..."), never the shared aim hint "Try talk figure", which would only
  refuse again: `usercommands.Talk` and `ask`'s redirect call
  `RefusedAtShapes` before resolving any name, and `Talk` itself sends
  `SightRefusal` (`TalkShapesLine` at shapes, otherwise `TalkSightLine`,
  which names no one) before the approach line or the opener. At full sight
  a sleeping NPC's refusal (`usercommands.Talk`, before `Talk`) comes first.
- The talk menu and the Accept / Topics / Leave card open with `Session.ShowLast`
  (shown after the choice's lines, quest banner and rewards included) and
  `Session.MobInstanceId` (the menu closes, with a line, the moment the NPC
  leaves the room or dies).
- Enter never leaves a talk (owner ruling 2026-11-30): the talk list
  (`dialogue.DialogueFile.Menu`) and both cards are `menu.Menu.NoEnter`, so
  Enter answers nothing there and the footer reads "Type a number."; the
  cards set it too (plan 3f C40), so a stray Enter after the last page never
  declines an offer. Leaving takes Leave. `cardMenu` keeps `Confirm`'s
  `Default: "no"`, which `NoEnter` makes unused. Pinned by
  `TestGameMenusSetNoEnter` and `TestOpenMenuCallersAreOnlyTalkGo`
  (`noenter_guard_test.go`).
- A card is three real entries on every client (plan 3f C100, owner
  2026-12-01, superseding D29's hidden farewell): `1. Accept` takes the
  offer, `2. Topics` returns to the talk list (the deck draws it in its
  back slot), and `3. Leave` is the menu's own Leave, so it never reaches
  the choose handlers: `users.RouteMenuInput` closes the card with
  `menu.CloseLeft` and the talk ends. The deck's buttons carry the text's
  words, so there is one set of words to keep.
  `TestCardMenu_IsAcceptTopicsLeaveWithTheNoEnterFooter` here;
  `TestOffer_CardLeaveEndsTheTalkWithALine` and
  `TestSale_CardLeaveEndsTheTalkAndChargesNothing` in
  `internal/usercommands`.
- Leave, on the talk list or a card, typed or tapped, prints one line:
  "You end your talk with <name>." (`menu.InterruptLine` for `CloseLeft`
  with this package's `Session.Topic`, plan 3f C102;
  `TestTalk_LeaveOnTheListEndsTheTalkWithALine`).
- A fight closes an open talk at once ("You break off your talk with X as
  the fight begins", the busy push through `users`' `menuGate`), and the
  deck then shows the fight (owner ruling 3, 2026-11-30;
  `TestTouchGuard_AFightClosesTheTalkOnTheDeckToo` in
  `internal/usercommands`).
- During a choice the PlayerState callbacks' private lines (delivery, gold
  received or paid, refusals) are buffered (`talkState`, `lineBuffer`) and
  flushed after the handover line and before the NPC reply, also when Apply
  refuses. The handover line names the item the effects actually took
  (`lineBuffer.taken`), and a give's named instance rides along as
  `lineBuffer.prefer`, through an offer's Accept card too. `PlayerState(user)` itself still sends at once for other callers.
  A price the player cannot pay says so in the talk flow only.
- Every choice whose effects landed (info, hand-in, accepted offer, give
  resolution, behavior topic) calls `RefreshMarkers` once, from `after`; a
  pitch, a refused choice or an item handed back does not.
- Charmed NPCs offer no topics: `Talk` gives the approach line and a nod,
  `Give` returns false, and `Marker` is empty.
- `Give` does not check `MenuBlockedReason`: give is a plain command with its
  own refusals in `give.go`. The menu it re-shows afterwards is withheld by
  `OpenMenu` itself while a gate rule holds or a prompt is open.
- `RemoveItem` queues `events.ItemOwnership{Gained: false}` for the taken
  item, as `give.go` does for a consumed hand-in.
- `GiveItem` acquires through `acquire.AcquireItem` with
  `acquire.AcquireTopic` (#375 phase 3a), which raises the gain event only
  when the item lands; a refused store returns false and raises nothing.
  `GiveRewardItem` is the same helper (`giveDialogueItem`) with
  `acquire.AcquireReward`: it delivers the item of a `kind: handin` topic,
  which is a reward and is not marked quest gear (owner ruling 2026-11-22).
