# DOGMud Patch Notes

## 2027-01-02 (crafting: interactive material selection menu)

- Crafting recipes that accept generic material categories or have multiple
  valid material variants now open a numbered selection menu showing each
  option's name, quality grade, crafted component details, available count,
  and whether it is carried or in storage.
- Before materials are drawn from storage or consumed, crafting shows a short
  confirmation summary of your chosen items so you never silently spend rare
  materials. Unambiguous legacy recipes with a single material option continue
  to start immediately with no extra prompt.
- Material selection menus work on both desktop and touchscreen decks (with
  numbered tap buttons and a pinned Cancel button) and step aside cleanly if
  you enter another command or enter combat.
- Enchanting recipes now check that you have a valid target item before
  opening the material menu or drawing reagents from storage, and chosen
  materials carry through instant, multi-round, and enchanting crafts.

## 2027-01-01 (gathering: regional materials across Thera)

- Foraging across Thera now reflects each region's ecology, danger, and
  history rather than drawing from a single global list. Safe town districts,
  ferries, and arena hubs no longer offer foraging, while wilderness roads,
  marshes, passes, caverns, and frontier regions yield materials suited to
  their surroundings.
- Regional specialties now stand out where they belong: Basalt-Iron and
  volcanic whetstones in Pothole Coulee, Lake-Iron and river catch around
  Stillwater, Ironbark, silk cocoons, and truffles in The Fernway, Mithril
  and frost-berries along Cascade Pass, Stormfront Residue during Eastern
  Highlands storms, nocturnal herbs in the deep Fernway and New Plymouth
  sewers, mutated Chrysalis stock in The Foldweave, and salvaged old-tech
  materials concentrated inside the Crash Site with sparse fragments along
  the outer highland ridge.
- Players can now forage inside ruined wreckage interiors such as the Crash
  Site as well as across plains, dense forests, riverbanks, sewers, web-bound
  wilds, and planar grounds. Autonomous NPC foragers now follow the same
  regional gathering rules as players.

## 2027-01-01 (crafting & gathering: expanded material lineup and refining chains)

- Expanded the crafting material catalog across all six disciplines with full
  tier progression spanning metals, stones and whetstones, woods and laminates,
  hides and natural armor, fibers and cloths, gems and focus crystals, herbs,
  reagents, essences, parchments, and cooking ingredients.
- Existing regional raw materials such as Basalt-Iron Ore, Lake-iron Nodule,
  Oak Bark, Marsh Willow Bark, Ironbark Shaving, Skitter-shrimp Shell,
  Drowned-hunter Hide, Thick Predator-Pelt, Pack-Hide Pelt, Cattail Down,
  Raw Gem, Ironwood Thorn-Heart, and Scab-Chitin Plate can now be refined at
  crafting stations into their matching refined materials.
- Boss-exclusive capstone cores are now marked drop-only so they remain tied
  to their encounters, and night-only and storm-only materials carry their
  environmental gathering conditions directly.

## 2026-12-30 (gear & crafting: power-level color bands, dynamic names, maker's marks, and inspect prose)

- Combat gear across the game (both crafted pieces and dropped loot) now
  displays in a six-tier power-level color band from grey through white,
  green, cyan, purple, and gold so you can read an item's standing at a glance
  in inventory, look, shops, and combat. Unique items with custom colors keep
  their authored look.
- Staged crafted components and finished items now take concise material-first
  names (such as Adamantium Dagger or Steel Blade) while still answering to
  their base item noun when targeted. Curated capstone items keep their
  signature names and lore intact.
- Crafters now stamp their maker's mark on crafted gear, consumables, and
  components from the very first skill rank instead of waiting for higher
  mastery.
- Looking at, appraising, or identifying a staged crafted item now shows
  natural prose describing its components, materials, and makers across
  `look`, `appraise`, and `cast identify`.

## 2026-12-30 (crafting: salvaging rework for crafted pieces and components)

- Salvaging a multi-stage crafted piece now recovers surviving crafted
  components with wear from salvage while keeping their name, maker mark,
  material biases, and ingredient history so they can be reused in a new
  assembly or broken down further into materials.
- Crafted components can now be salvaged directly from your component bag as
  well as your backpack, and the touch deck's Items menu now offers Salvage
  on crafted components in the component bag while keeping plain raw
  materials and non-crafted loot protected.
- Manual salvaging and failed-craft auto-salvage now share the same recovery
  rules: surviving raw and refined materials may keep their quality grade,
  step down a grade, or be ruined beyond use.
- Spoiled or declining potions, corpse salvaging, quest gear, and legacy
  crafted items continue to work as before.

## 2026-12-30 (crafting: generic stations, material tiers, quality grades, and refining)

- All crafting stations now work generically for any recipe that requires a
  station, so any crafting station satisfies station-required recipes. Walking
  Chrysalis continues to work anywhere without a station.
- Crafting materials are now organized across standardized material tiers with
  consistent categories and stat affinities, and new raw materials (Iron Ore,
  Raw Hide, Raw Flax, and Rough Timber) can now be gathered in the world.
- Foraging and corpse salvaging now stamp gathered crafting materials with
  Poor, Standard, or Fine quality grades based on how cleanly the gathering
  roll went.
- Added the `refine` command (`help refine`) to turn raw gathered materials
  into refined crafting stock at any crafting station (or anywhere with
  Walking Chrysalis). Bare `refine` lists refinable materials in your pack,
  and `refine poor <material>` or `refine fine <material>` targets a specific
  grade.

## 2026-12-29 (webclient: carried and banked gold in Inventory panel)

- The Inventory panel now shows your carried gold and bank balance right below
  the tabs so they stay visible on every Inventory tab.

## 2026-12-29 (bounties: automatic expiry and deleted-character cleanup)

- Timed bounties on players now expire automatically once their duration runs
  out, stopping bounty hunters and clearing them from the bounty board.
- Permanently deleting a character now withdraws its open bounties and clears
  its open crimes, and orphaned bounties for deleted accounts are cleaned up
  on server start.

## 2026-12-28 (touch-aware NPC dialogue: fix raw tag leak in game feed and Comms)

- Fixed starter NPC dialogue (such as Dewey and Pothole Coulee guides) showing
  raw touch/typed wording tags in the game feed and garbled tags in the Comms
  Say tab; NPC speech now resolves cleanly per client while keeping player chat
  unchanged.

## 2026-12-28 (asleep: wake message prints before the action that woke you)

- Acting while asleep (such as eating or drinking) now prints your wake-up
  message before the action's own lines instead of after.

## 2026-12-28 (dismiss: reset confirmation if companion moves rooms)

- If a charmed companion enters or leaves your room while a `dismiss`
  confirmation prompt is open, the prompt now resets and re-asks cleanly with
  the updated warning instead of risking reusing an earlier answer.

## 2026-12-28 (webclient: clear party/companions panel between character logins)

- Switching characters in the web client now clears the previous character's
  party members and companions from the Vitals panel instead of leaving them
  visible until a page refresh.

## 2026-12-28 (touch smoke follow-ups: Equip all, iPad scroll, cooldown border)

- Added an Equip all button at the top of the touch deck's Items menu when your
  backpack holds at least one equippable item out of combat, and made the
  Inventory Backpack Equip all button responsive even while a command is set
  aside (with a toast if the queue is full).
- Fixed iPad game text sometimes stalling instead of auto-scrolling on passive
  incoming events like combat rounds.
- Touch deck buttons now refresh right away when a creature enters, leaves, or
  dies in your room.
- Added a subtle amber inner border on the game window while the shared special
  move and spellcasting recovery cooldown is active.

## 2026-12-28 (touch-aware starter dialogue, items, and Void hints)

- Starter NPC dialogue in the Newcomer Antechamber and Pothole Coulee (Dewey,
  Hadwen, innkeeper, banker, and shopkeeper), The Void idle hints, and starter
  item descriptions (hooded lantern, mosaic map) now show touch button and tab
  instructions when playing on a touch deck while keeping typed wording on
  desktop and telnet.

## 2026-12-28 (touch-aware help, hints, and tips)

- Players using the touch deck now see touch button and panel instructions
  instead of typed commands in hint replies, periodic tips (both scrollback and
  Comms), bank and storage room banners, and help pages (quests, talk, get, go,
  look, spells, healing spells, wards, sit, wake, reservation, and instances).
- Desktop and telnet players keep the existing typed wording unchanged.

## 2026-12-28 (iPad Home Screen tip and fresh web client after updates)

- iPad players opening the web client in a browser now see the once-per-device
  tip to add the page to their Home Screen in Safari so the on-screen keyboard
  does not drop full screen.
- The web client HTML now revalidates on load and automatically reloads
  suspended Home Screen apps once after a server update so players always run
  the current client.

## 2026-12-28 (touch deck login and logout visibility)

- The touch button deck now stays hidden on the login screen, during character
  creation, and after logging out or quitting, and opens as soon as your
  character enters the world (including The Void).

## 2026-12-28 (touch container labels and enchant aria)

- Container buttons in the touch deck (Look, Open, Lock, Unlock, Picklock, Get,
  and Put) now consistently capitalize container names on the button face.
- Screen-reader labels for enchant slot buttons with duplicate item names and
  missing materials now place the item number before the missing-materials note.

## 2026-12-26 (unified word wrapping)

- Room descriptions, look details, whispers, mail, quests, conditions, and
  narrow tables now all use the same word wrapper. Accented words and
  apostrophes after punctuation no longer split mid-word at a line wrap, and
  highlighted text keeps its color cleanly across wrapped lines.

## 2026-12-26 (compact phone prompts and small-screen text cuts)

- Narrow screens now render compact colored vital pips in prompts and fight
  prompts so normal prompts and solo fight prompts fit on a single line on
  phones. Screen-reader accounts keep word vitals, and desktop screens keep
  full bars.
- Brief room mode now applies on first visits as well as revisits while
  walking, and omits movement and zone headers so new rooms fit cleanly on a
  phone screen without paging past exits and creatures. Type look anytime for
  the full room description and zone.
- Small-screen web logins skip the online player list and empty-inbox notices
  (who and inbox still work anytime), and periodic gameplay tips default to
  the Comms tab without repeating in scrollback. Use set tips on|off|auto to
  change this at any time.

## 2026-12-26 (brief rooms and small-screen combat text)

- Phones and narrow screens now automatically use brief room descriptions
  (first sentence of prose plus fixtures, signs, creatures, items, and exits)
  when walking back into rooms you have already visited, and light combat
  verbosity (round summaries) by default.
- Your first visit to any room and typing look (or tapping Interact > Look)
  always show the full room description.
- Added set brief on|off|auto and set combatverbosity auto so any player can
  choose brief or full rooms and combat verbosity on any device without
  overwriting their desktop defaults.

## 2026-12-26 (touch shop list)

- Tapping Interact > Shop > List when a merchant has items in stock now runs
  list and opens the Shop > Buy menu right away so you can see prices and
  start buying without reopening the shop menu.

## 2026-12-24 (touch shop buying)

- Touch controls Interact > Shop > Buy now stays open after each purchase so
  you can buy several items in a row without reopening the shop menu, and tap
  Back to return to Shop when finished.
- Long-pressing any item in Shop > Buy with more than one in stock opens a
  stock-aware quantity picker (x1, x5, x10, x20, x50, and All) so you can buy
  multiples with one tap. Screen-reader connections open the quantity picker
  on tap with x1 first.

## 2026-12-24 (automation panel)

- On phones and tablets, the web client Automation panel now opens in a
  button-forward view showing Quick Actions (macros and aliases) and Triggers
  and Ticks as large touch buttons, with an Advanced button to switch to the
  tabbed Ticks, Triggers, Macros and Aliases screens and + New editor.
- Replaced the tiny tick and trigger switches with proper ON/OFF toggle
  buttons on both desktop and touch screens so turning automations on or off
  is easy to see and tap.
- Tapping a tick or trigger row on touch (or right-clicking or pressing
  Shift+F10 on desktop) opens the shared action menu with Remove, Duplicate,
  Edit, Turn on or off, and Fire now or Test-fire. Remove sits at the top of
  the menu away from the command bar and asks for an in-menu confirmation with
  a brief pause before deleting.

## 2026-12-24 (quests panel)

- Tapping any active quest in the web client Quests panel on phones and tablets
  now opens the shared action menu with Abandon, Hint and Focus, keeping the
  Quests drawer open after actions. Desktop left-click still focuses a quest
  right away, while right-click or Shift+F10 opens the same action menu.
- Selecting Hint on an unfocused quest reveals or hides its current hint right
  inside the Quests panel without changing your focused map destination.
- Abandon now sits at the top of the menu away from the command bar and asks
  for an in-menu confirmation with a brief pause before confirming so an
  accidental double-tap cannot drop a quest. Active quest rows and menu items
  are keyboard-accessible buttons with larger touch targets on touch screens.

## 2026-12-23 (inventory panel)

- Tapping, clicking, right-clicking or activating any item in the web client
  Inventory panel now fetches context-aware actions from the server for that
  container and current room, including Store in storage rooms, Sell and
  Appraise at merchants, Salvage, Throw, Stash, Use, Read, Take out from a
  bandolier or component bag, Hood or Unhood on a worn hooded lantern, and
  Identify when known.
- Added an Equip all button at the top of the Backpack tab whenever your
  backpack holds equippable gear so you can re-equip with one tap.
- Inventory item tiles and action menu rows are now keyboard-accessible
  buttons with larger touch targets on phones and tablets, scrolling menu
  overflow on small screens, and atomic worn-item Drop. The Inventory drawer
  stays open after item actions so you can manage multiple items in a row.

## 2026-12-23 (comms panel)

- Tapping or clicking a player message in the web client Comms panel now
  prefills the command box with the matching reply command and focuses the
  input so you can type and send right away. On phones and tablets, tapping a
  message also closes the Comms drawer so the command box is ready.
- Your own outgoing lines fill the channel command cleanly, whispers reply to
  the other player, and existing drafts you have typed in the command box are
  never overwritten. Broadcasts, creature lines and unseen speakers stay plain
  text.
- The Comms channel tabs now stay on one horizontal scrolling row instead of
  wrapping into multiple rows, keeping more room for messages on narrow screens.

## 2026-12-23 (conditions panel)

- Conditions in the web client Conditions panel are now clickable buttons on
  both desktop and touch. Tapping or clicking any active condition opens an
  inline card showing its description, qualitative duration and contextual
  actions without needing hover or hidden gestures.
- Active renewable spells and rhetoric effects now offer Renew when it drops
  (creating a server-owned auto-renew trigger in Automation), Renew now, New
  trigger and New alias right inside the Conditions panel. Once an auto-renew
  trigger exists, the card shows an inline Auto-renew On or Off toggle and an
  Edit in Automation shortcut.
- Added a Recent tab to the Conditions panel listing recently expired renewable
  effects from the current session so players on desktop and touch can renew
  them or set up auto-renew triggers and aliases even after an effect drops.

## 2026-12-22 (automation and triggers)

- Web client triggers and ticks now share one action queue through the server's
  readiness gate. Queued buffs wait through cooldowns, busy actions, sleep and
  open menus instead of firing early or timing out during busy combat rounds.
- Semicolon command chains in queued triggers now run every command in order,
  one per round, instead of dropping commands after the first semicolon.
- Interrupted casts triggered by automation now re-queue with their full
  original command and target, including player aliases.
- The server now sends structured condition-ended and creature-corpse events
  to web clients so event-based triggers can fire reliably when buffs wear off
  or a fight leaves a corpse, while respecting room sight and keeping secret
  conditions private.
- Touch decks now surface recently ended self-cast spells and rhetoric abilities
  as a renew shortcut (out of combat on sideways phones and wide decks, and at
  the top of combat contextual slots). Tap renews immediately; long press
  creates a server-owned renew trigger (screen readers open a two-item menu
  instead).
- Long-pressing Interact > Corpse now creates a server-owned trigger that looks
  at and assesses every creature corpse left by a fight (screen readers get the
  labelled option inside the Corpse menu).
- Worn hooded lanterns now show Hood or Unhood in the Equipment panel menu.

## 2026-12-22 (touch)

- On tablets and wide touchscreens, the extra columns past the phone deck now
  hold your Character, Companions, Recover, Party, People, Stealth, Help and
  Hint buttons directly on the top row of controls.
- Groups that hold only one or two actions open right onto the wide deck, and
  two-option groups inside menus flatten in place too.
- When everything fits on the wide deck, the More cell stays blank. When only
  some groups fit, More holds only the ones left over.
- During combat on a wide deck, a spare extra cell holds the third contextual
  action when one applies.
- While asleep, only Character, Recover and Help appear in the extra columns,
  and Hint stays in its sleep slot without repeating.

## 2026-12-21 (touch and items)

- The touch controls have an Items button. It lists everything you wear and
  carry: worn gear first, then your bandolier, your component bag and your
  backpack. Tap an item to see what you can do with it: wear or wield it,
  remove it, use, read, eat, drink, quaff or throw it, salvage it, look at
  it, drop it, stash it, or take it out of a bandolier or bag. When you are
  not wearing or carrying anything, the button reads Inv and runs inventory.
- Something you carry in two places, such as tonics in your bandolier and
  your pack, is one button. Its menu holds what you can do with any of them.
- In a storage room each item you could put in storage also has Store.
- Quest gear has no Drop, Stash, Salvage or Store button, since it fades
  when it leaves you. The typed commands still work as before.

## 2026-12-21 (touch)

- On the touch controls, when a button uses up the thing its menu was for,
  you now go back one menu instead of all the way out. Quaff your last
  potion and you are back at Recover.

## 2026-12-19 (touch and items)

- On the touch controls, Sell and Appraise at a shop now list what is in your
  bandolier and component bag as well as your backpack.
- Throw greys out when there is nobody here to hit.
- Looking at something you carry from the inventory panel now says where it
  is in plain words: in your backpack, not just backpack.

## 2026-12-19 (touch and bounties)

- On the touch controls, More now has Character: your status, skills,
  cooldowns, mutations and kill stats, the open bounties and the leaderboard.
- bounty list and bounty show read in plain words and fit a phone. They say
  who pays, what you earn, and whether the bounty stands or will run out.
- You can list one faction's bounties by its name: bounty list thornwall
  guards. Put mob or player first to narrow it further.
- bounty show takes the number with or without its #.
- The leaderboard is no longer empty for the first minutes of a new server.

## 2026-12-19 (party)

- On the touch controls, More now has Party, and the party buttons moved
  there from People. Leaders can kick, promote, set the loot rule and
  disband. Any member can split the party's gold.
- party disband now asks you to confirm.
- The party help page now says that party gold splits the shared gold at once.
- While anyone in the party is fighting, the leader can't kick, promote,
  change the loot rule or disband. You can't leave the party during your
  own fight. A companion's fight counts as its owner's. If you shoot and
  hurt a creature in another room, you count as fighting until it dies or
  forgets you.

## 2026-12-18 (touch)

- More now has People. See your party, invite someone, accept or decline an
  invitation, leave, and turn auto-assist on or off.
- People also lets you follow or stop following someone, join a party
  member's fight, see who is online, and choose whether others can follow you.
- follow stop no longer says you are in a party you were only invited to.
- On the touch controls, if a room has just one other exit, its button now
  shows that exit. One tap takes you through.
- Menus with a single action now show that action straight away. If you know
  one spell of a school, Cast shows the spell where the school was.
- Menus that ask who or what, such as Steal, Give and Sell, still always ask.

## 2026-12-18 (follow)

- If you have sensed someone shadowing you, set followers off now shakes
  them off, and they can't shadow you again until you set followers on.
  Someone you never sensed stays on your trail.
- If you are shadowing someone who has never sensed you and you could not
  move when they left, you now go after them if they stop in the next room.
- When your shadow ends, you read one line saying why, not two.
- Companions and hired helpers now follow you through Thornwall's portal
  back to the Pothole Coulee.
- When the leader of a group of bandits or guards flees, the rest are no
  longer pulled along with it. Caravan guards walk back to their leader
  later, once they have nothing else to do.
- A pack animal you are fighting no longer wanders off with its pack in
  the middle of the fight.

## 2026-12-16 (follow)

- Shadowing now works like following. If you can't see the one you are
  shadowing leave, you lose them and your shadow ends.
- A shadow follows only when your quarry walks out through an exit. If
  they flee or are moved some other way, you stay where you are.
- Your companions now walk in after you through the same exit, a moment
  after you arrive. One that gets left behind walks back to you, or finds
  its way back to you after about half a minute. A recall still brings
  them along at once.
- A companion swept out of a fight now starts walking back to you at once,
  and finds you within about half a minute even if you are still fighting.
- New setting: set followers off. Your party and your followers stay where
  they are when you walk, and no one new can follow you. Your companions
  still come with you. Set followers on and the others walk with you again.
  If you invite someone, or become party leader, with followers off, you are
  told so, and so is anyone who joins your party.

## 2026-12-15 (follow)

- If you fall behind someone you follow, because you were fighting, too
  tired, or could not see them leave, you keep following them. You go
  with them again the next time they leave a room you are in.
- A party change, such as an invite or a new loot rule, no longer stops
  your follow.
- Fleeing or being moved by magic no longer drags anyone who follows you
  along; they stay, and still follow you.
- A party member who cannot move no longer reads "You follow the party
  leader." before being told why.
- In a party, follow stop now reminds you that you still follow the party
  leader until you leave the party, and follow lose tells a leader that
  their party still follows them.
- If you could not go with the leader, because you were fighting or too
  tired, and they stopped in the next room, you now go after them as soon
  as you can walk.
- Being too tired to move, or dead, now says so before any door or exit
  message. If you are fighting, held in place, dead or too tired to move,
  trying to move no longer interrupts your crafting.
- A hired helper now walks with you the way a party member does. If it is
  fighting when you leave, it stays to finish the fight and then comes after
  you, as long as you stopped in the next room. It no longer follows you when
  you flee or are carried somewhere.

## 2026-12-14: Recover and Companions on the buttons

- On a phone or tablet, More now has Recover: Rest, Sleep, Stand or Wake for where you are, Eat or drink, and Quaff. Each food, drink or potion button shows its picture and how many you have. A tap uses one.
- `sleep` while standing now sits you down first, then you fall asleep. `wake` now also gets you up: from sitting at no cost, from the ground for stamina, as `stand` does. When you wake someone who is sitting, they get up too. An NPC who wakes while sitting gets up, however it was woken. Standing, Recover offers Rest and Sleep.
- If you have companions, More has Companions. Each companion has Look, Assist (on or off) and Dismiss.
- `dismiss` now asks you first, typed or on the buttons, and says what happens to the companion's gear. Answer Yes to dismiss; No or Enter keeps your companion. You can no longer dismiss a companion during a fight.
- Fixed: with two companions of the same name, `dismiss 2.<name>` could send away the first one.

## 2026-12-12: More on the buttons, and the tutorial command

- On a phone or tablet, More now opens. It holds Hint and Help, and Stealth (Sneak, Shadow, and Hood or Unhood) when you have them.
- Tap Help for the help index. Hold it to pick a category, then a topic, and read that topic's help.
- While you have a quest, or before your first one, Hint also sits on the bottom row of a phone held sideways. While you sleep, Hint takes the place of Interact.
- Hold Look for Scout, which offers Scan and Track.
- The help category for parties is now called Party, the same as its help page. In More, Help, Party shows the party help on a tap and its other topics on a hold.
- Every button with more buttons under it now shows the little corner mark, whether a tap or a hold opens them. More, Look and the other-exits button show it.
- A hold now takes a little less time on every button and menu.
- The `tutorial` command is gone. Dewey's tutorial is unchanged.
- The `discord` command is gone. DOGMud has no Discord server.
- The first question a new character answers now says that choices 2 and 3 skip the lessons of choice 1 for good, and that choice 3 can still reach the Pothole Coulee on foot or through its portal.

## 2026-12-10: Crafted goods and stacking

- Crafted goods now keep who made them, and potions and food keep their own age, in storage and in your pack. Batches made at different times or by different crafters are listed apart. The list of things on the floor groups items the way your pack does.
- An auction you win now reaches your mail if your pack is too full to take it.
- When a recipe needs parts you made yourself, crafting takes yours from storage and leaves other crafters' parts behind.

## 2026-12-10: Waking up and the first step

- On a phone or tablet, a Wake button takes the place of Other exits while you sleep.
- A new character's first room now has one exit, start. Taking it begins the game, and typing start still works.

## 2026-12-10: Items by touch

- On a phone or tablet, items on the buttons now show their pictures, with a count for a pile. This covers the shop, and the lists of what you carry under Interact.
- Tap a pile again to sell, give or store another one from it. The list stays open until you leave it.
- You can put things into storage and take them out from the buttons. Put in lists what you can store. Take out lists what is in storage.
- The inventory panel now keeps a quest's copy of an item apart from one you bought, and marks it with the Quests icon in the tile's corner (spoiled food gets its own mark). Its menu and tooltip say "quest gear". Dropping the bought copy from its tile leaves the quest copy in your pack. `inventory` reads the same way as the panel.

## 2026-12-09: Quests count what you did early

- In the first lessons and in the Pothole Coulee's training and job quests, a kill or a lesson you do before you were asked now counts when you are asked. The game tells you it counted, and points you to what is left.
- This only counts while you hold the quest. What you did before you took it, or while it was set aside, is not counted.
- When you talk to someone who gives you a quest, they now speak first, and the quest's own lines follow. The last thing you read is what to do next.

## 2026-12-08: Things to look at

- Every thing in a room that you can look at is now highlighted in the room's text, once, where the text first names it. Any highlighted word is one you can `look` at.
- `look` finds the room's thing you name in full, even when you carry an item with that word in its name, or such an item lies on the floor. To look at your own item, type more of its name, such as `look hooded lantern`.
- On a phone or tablet, press and hold Look to see the things in the room, then tap one to look at it. Things you have found by searching join the list too.
- Some rooms were rewritten so that every highlighted word leads somewhere.

## 2026-12-07: Enchanting by touch

- On a phone or tablet, enchanting a ring, bracer, weapon or shield when you wear two now asks which one.

## 2026-12-05: Casting by touch

- On a phone or tablet, the Cast button now works. Press and hold it to see your spell schools. Each school shows the spells you know in it, each with its own small picture over a short word. Tap a spell to cast it.
- A harmful spell's tap aims at your foe in a fight. Out of a fight it aims the way Attack does: at the one creature here that wants a fight, or it shows a list to choose from. A helpful spell's tap lands on you. Press and hold a spell to choose who it lands on. The list only shows those the spell can reach.
- Tap Cast to cast your last spell again, at the same target while it is still here.
- Taunt, Rally and Warcry are under Cast, in Rhetoric, after the spell schools. While your rally or war cry is still going, its button stays where it is but greys out. You can still tap it, and the game tells you it is still going.
- At a crafting bench, tap Craft to make the last thing you started there again. Press and hold Craft for the full list.
- When your footing could break a spell, Cast gets a striped edge. Out of a fight, Stand comes forward with the same stripes while you sit or lie down. In a fight, Flee's Stand gets them when you are knocked down.
- Sitting down can now break a spell you are casting. Standing is still the safe way to cast.
- Conjure spells now show as ready when they are, and wait while their own timer runs. This is the same for the buttons and for triggers.
- If a fight ends while a list of buttons is open, tapping one of them now does what that button does now, instead of telling you the button was out of date. A spell tapped after your foe falls is cast as it would be now; with no one left to aim at, the game tells you it has no target. A button that is no longer there still reads as out of date.
- In pitch dark, outside a fight, spells that strike everyone around you grey out, as single-target harmful spells already do. You can still tap one. If a creature is there, the spell goes off anyway.
- Identify's list now works for things in your component bag. Tap one to identify it. Typing `identify` with a name still looks only in your pack, on you and in your bandolier.
- A name with a hyphen, such as Scab-Hound, no longer shows two hyphens when a button breaks it over two lines.

## 2026-12-04: Fighting by touch

- On a phone or tablet, the Attack button now works. Tap it to attack the one creature here that wants a fight. When there is more than one, or none that is hostile, it shows a list to choose from. Press and hold Attack for your special attacks.
- In a fight, the arrows give way to Flee in the top left and up to four of your special attacks. When you use a special attack, all of them dim until you can use one again. You can still tap a dim one, and the game tells you why it waits.
- A few buttons with a dotted edge come and go as the fight changes: Taunt when someone else is holding your foe, Assist when a party member is fighting something you are not and your auto attack is off, Potion when you carry one that heals, and Cancel while you are casting or busy.
- The Map tab shows Flee in a fight.
- On a phone, the Health tab shows your buttons beside your bars. Out of a fight you get Attack and your special attacks. In a fight you get Flee, your special attacks and the buttons the fight brings forward. With your phone on its side the buttons sit in two rows of four. In a fight the Health tab grows taller on most phones to make room; on the smallest phones the last row still scrolls into view.
- You can't change your password, start picking a lock that is not on your keyring yet, disband a guild or answer any other question in the middle of a fight. You can still pick a lock that is already on your keyring. The game says "You can't do that while fighting." A question you had open is dropped when a fight starts. This is the same whether you tap or type.
- If a fight starts while you are typing your password, the next line you type is set aside and never sent, so your password can't end up said aloud or in a chat. The game tells you when it does this. Pressing a button does not use up the set-aside line. On the web client this lasts only while there is text in your typing box: as soon as the box is empty, the set-aside ends and your triggers keep running.
- While your command box hides what you type, the game's web client pauses its timers and triggers, so they can't send your half-typed password. When the box is shown again it is empty.
- Screen reader users find the special attacks at the end of Attack's list.
- In a fight, when you are knocked down, Flee becomes Stand, on the buttons, the Map tab and the Health tab. Tap it to get up, and Flee comes back. While you are grappled, Flee is dim; tapping it tells you why you can't flee.
- In the tutorial's practice ring, you can't run from the effigy until Dewey asks you to. He tells you to wait.
- If you die during Dewey's tutorial, you wake in the practice ring instead of the Mending Hut. Once Dewey sends you on, you wake at the Mending Hut as before. The `suicide` command is gone.
- The `break` command and Break off in Attack's list are gone. To leave a fight, use Flee.
- In the tutorial, the lessons to look at Dewey, pick up the token, size up the effigy and attack it now count when you use the buttons, and when you name Dewey or the effigy in your own words.

## 2026-12-01: Talking and answering by touch

- On a phone or tablet, talking to someone turns the buttons above the command box into the conversation's choices. Each topic's button shows its number and the same mark as the text, such as 1 [!]. A [!] marks a quest on offer, a [?] marks a quest to hand in, and a [*] marks a topic worth asking about. Topics you have already heard look dimmer.
- Leave ends the conversation from any page of topics. When there are more topics than fit, More shows the rest.
- When someone offers a quest or a sale, the choices read 1. Accept, 2. Topics and 3. Leave, and the buttons use the same words. Topics takes you back to the list, and Leave ends the talk. Typing 2 still takes you back to the list.
- Leaving a conversation now says so, for example "You end your talk with Dewey.", whether you type Leave or tap it.
- A question with choices, such as picking a lock or the question about how much of Gaius you already know, shows its answers as numbered buttons. A question that wants words keeps your buttons in place but greys them, and asks you to type your answer. Menu still works.
- When a long reply waits for you to read on, Next shows the next page and Stop ends it. The last line names the same words as the buttons, such as "Page 1 of 3: Enter Next, q Stop".
- In a conversation, a topic is never cut between two pages. A long answer comes first, page by page. When the list of topics does not fit under the end of the answer, it starts on a page of its own. Type q, or tap Topics, to go straight to the list.
- When an offer runs past one page, type q, or tap Choose, to go straight to its choices.
- If you stop a long list of topics part way with q, press Enter to see the whole list again.
- When a reply has more pages, Enter shows the next one. In a conversation, Enter no longer ends the conversation or turns down an offer. To end it, choose Leave.
- Pages fit your screen, even with your phone on its side, so the top of each page stays in view.
- Typing a number to choose works as before.

## 2026-11-30: Shelter indoors

- Twelve inns, shops and mills no longer show the weather or the season inside: the Crossing Inn and its trading post, both common rooms on the North Road, the Sheaf and Sickle, the Golden Bough, the General Store, the Chandlery, the Quayside Tavern, the Travelers' Inn and both watermills. Their light is unchanged.
- Walking into the Quayside Tavern, the Chandlery, the Watermill in Greenford, the Crossing Inn or its trading post no longer costs the stamina of wading through water.
- On the touch buttons, Consider now reads "Cons" so it fits on one line. Screen readers still say Consider.

## 2026-11-28: Interact by touch

- On a phone or tablet, the Interact button above the command box now works. Tap it to see what you can do here: look, talk, consider, search, take, loot, open a lock, give, shop, bank, craft, forage and more. Each choice shows only where it makes sense.
- When there is only one thing to act on, the choice acts at once: with one person here who has something to say, Talk starts the conversation.
- A small corner mark means a long press does more. Press and hold Look to look at one thing in the room.
- With your phone on its side, the buttons beside the game now come in five rows, so you get the same buttons as upright.
- Screen reader users get every choice by tapping, with no long press needed.
- Sly Tam no longer works the Lake & Ladle's common room. Look for him in the cellar below it: the stair is at the end of the counter.
- Old Mabbot the peddler no longer walks into the Lake & Ladle's common room. He still wanders the road and the yard outside the inn.

## 2026-11-27: Walk from the Map, and more room sideways

- On a phone, the Map tab now has the same walking buttons as the buttons above the command box, beside the map. The exits button opens the room's other ways out there too, and the map stays in view.
- With your phone on its side, the bar at the top and the tab buttons at the bottom fold away, so the game has more room. Tap Menu, the last button beside the game, to bring them back. Pick something or tap anywhere else and they fold away again.

## 2026-11-26: Walk by touch

- On a phone or tablet, buttons above the command box let you walk without typing. Tap an arrow to go that way; the stairs go up or down.
- Only the ways you know light up. A padlock marks a locked door: tapping it tries the door, the same as typing the direction.
- Tap "exits" for the other ways out, such as northeast or a named path. Back returns to the arrows, and so does every step you take.
- A portal that leads into your own instance, or one your party opened, has a button named for its zone.
- In the dark the arrows turn grey and you can still try every way. A cross marks a wall you walked into, and a padlock a locked door you found.
- In a fight the arrows fade: you cannot walk away. Type flee to escape.
- To show the buttons on any screen, or to hide them, open Settings and choose Touch controls.

## 2026-11-26: Your vitals as words on a narrow screen

- On a narrow screen your health, stamina and conviction now show as words in your prompt, such as unhurt, tired or shaken, when the bars would not fit on one line. A wide screen keeps the bars. In a fight, the health of whoever is fighting your foe for you shows the same way.
- A MUD client that reads your prompt for its own gauges, and asks the game to mark where each prompt ends, still gets the bars.

## 2026-11-26: Shorter names for a few ways out

- Named ways out of a room now have short names, so they fit on a button when you play by touch.
- At the old tower above Pothole Coulee, the rim trails are now `tower` and `ledge`. From Clearstone Rise or Eagle's Reach, type `tower` to walk to the Tower Top; from the Tower Top, type `ledge` to walk to Eagle's Reach. `shrine` is unchanged.
- To walk ashore from a ferry once she ties up, type `plank`.
- When a creature tears open a way through to somewhere else, it is now a `rift`.
- To leave the arena or another instance, type `return` at its entrance.

## 2026-11-26: The Windwarden's Dilemma points the way

- Once you choose a side in The Windwarden's Dilemma, the map and quest log now point you to what you were asked to find: Sylara's carved wolf totem in the Kill Ground, or Rhett's windstone samples on the Rocky Shelf. Once it is in your pack, they point you back to whoever asked for it. If you were already partway through, you pick up right where you were.

## 2026-11-25: Secret exits stay secret until you find them

- A secret exit now joins a room's exits, your map and quest directions once you find it with `search`, and it stays there. Walking through it no longer shows it for a few minutes; finding it does. On the web client your map shows it at once.
- Until you find it, a secret exit answers like a wall: going, looking, unlocking, picking or shooting that way tells you nothing.
- Following someone through a secret exit, in a party or with `follow`, teaches it to you. Companions learn it too.
- Seeing someone use a secret exit teaches it to you: walking through it, working its lock or trap, looking or shooting through it. You learn the exit, not the combination of its lock.
- A sound that reaches you through a secret exit you have not found comes "from nearby". Once you find the exit, you see which way the sound came from.
- `track` follows a trail through a secret exit only if you have found that exit.
- `scan` looks through a secret exit once you have found it. In total darkness, or while blinded, `scan` tells you it is too dark to see, as `look` does, and names no exits. Creatures scanning in the dark see nothing either.
- Creatures wander, chase, shoot and run errands only through secret exits they have found. Patrols and daily routes keep their usual ways.
- A door or chest gets a new combination each time it locks again, also when it locks again by itself. A combination you learned before then stops working.
- A door you unlock stays unlocked after everyone leaves the area, until it locks again by itself.
- `go w` and the other short directions now answer just as `w` does.
- On the web client the map no longer jumps back to you while you stay in one room, and it keeps your zoom.

## 2026-11-25: Small fixes

- You can start one flee each round. A second `flee` started in the same round is refused and costs nothing. Monsters follow the same rule.
- A panel you pop out into its own window now fits it: a small Comms window shows the newest message instead of the oldest, even while you resize it.

## 2026-11-25: Commands sent quickly wait their turn

- Commands you send quickly now wait in line and run one after another, a moment apart. Typing fast on telnet used to lose some of them. This covers typed commands, the web client's trigger and tick actions, and every command a macro sends.
- The game holds up to ten of your commands at a time. Past that, a command is not taken and you see "You're already doing as much as you can. Wait a moment." The web client also greys out its trigger, tick, macro and alias buttons until there is room again.
- You can keep up to 50 ticks and 100 triggers, and each of their fields can be up to 1,000 characters long. A tick or trigger past that is not saved, and the game tells you why.
- A macro, a tick and a trigger can each run up to ten commands, the same number the game holds for you. The macro, tick and trigger editors count your commands as you type ("3 of 10 commands") and will not save a longer list. For a long walking route, split it into two. A tick or trigger you saved earlier with more commands is kept and still runs, but only its first ten commands are taken; shorten it the next time you edit it.

## 2026-11-22: Pothole Coulee teachers offer their own trades

- Once you have walked the town with Crier Toke, each trade's teacher in Pothole Coulee offers you that trade's first quest directly: Drillmaster Vorn, Smith Rusk, Herbalist Birna, Scout Tarn, Adept Grieve, Elder Wenna, Marksman Iden and Lamplighter Gethin. Look for the `[!]` beside their name.
- Taking a trade from its teacher starts you on the first real lesson, with any starting gear handed over. Toke still offers every trade you have not started.
- Gear a quest hands you is now quest gear. It shows as "(quest gear)" in your inventory and fades away if it leaves your hands: dropped, given to another player, put away, stored, mailed or auctioned. Shops will not buy it, and salvaging it gives nothing back. Give it to someone who did not ask for it and they hand it back. Keep it and it is yours, even after the quest. If you lose it during the quest, the person who gave it to you will hand you another.
- Items handed to you as a quest's reward are yours to keep, sell or trade.
- When you set a quest aside, the game now names everyone who can give it back to you.

## 2026-11-22: Comms shows the newest message, and paging has a help page

- In the Comms panel, choosing a channel now shows its newest message. A small Comms panel used to show the oldest one. If you make the panel smaller, the newest message stays in view, unless you had scrolled up to read older ones.
- New help page: `help pagination` (or `help page`) explains the "Page 1 of 3" line and how to change it or turn it off with `set pagesize`. `help set` links to it.

## 2026-11-21: More room on a phone

- On a phone the Game window no longer has a title bar, so you see more of the game.
- Comms, Inventory, Quests and Automation keep their buttons in one row that you swipe sideways. The row fades at the edge that has more.
- A phone gets one tip, once: tap the full screen button on Android, or add the game to your Home Screen on an iPhone.
- If your browser shows the game as a desktop site, the game asks for your phone's real width, and tells you how to turn Desktop site off if that does not work.
- Tablets and computers are unchanged.

## 2026-11-21: Typing on a phone gives the game text the room

- On a phone, when you tap the command box to type, an open tab such as Comms steps aside, so you can read the game above the keyboard. Close the keyboard and the tab comes back where you left it, with Comms at its newest message.
- The Automation editors (macros, triggers, ticks and aliases) now fit above a phone's keyboard, so Save stays in reach. Their fields no longer start with a capital letter.

## 2026-11-21: Prompts fit narrow screens

- The line that shows when a long answer comes a page at a time is now short: "Page 1 of 3: Enter, q to stop".
- On a narrow screen, such as a phone, your prompt, that line and questions now break between words instead of in the middle of one.
- Menu headings now wrap to fit your screen.

## 2026-11-21: Open tabs no longer hide the newest game text on phones

- On a phone, opening a tab such as Comms or the Map now moves the game text up to make room, so the newest line, including what you just said, stays in view above the tab. It used to sit hidden behind the tab.
- Settings has a new Touch controls section. Its buttons arrive in a later update; for now, Always shows where they will go.

## 2026-11-19: The web client fills the screen in desktop mode

- On an Android tablet, or a phone with Chrome's "Desktop site" turned on, the web client used only the top third of the screen. It now fills the screen.

## 2026-11-19: Fewer people share a name

Some people in different towns shared a first name, so a hint or a piece of gossip could point you at the wrong one. Five have new names:

- The toller at the north tollgate, who starts The Long Road, is now Toller Bennick.
- The glassblower at the Glass Kiln in New Plymouth is now Fenna Glass.
- The tanner in the New Plymouth Crafting Quarter is now Tobin the Tanner.
- The keeper of the rooming house on the Row in New Plymouth is now Margery.
- The bookseller at the Confluence is now Ossery the Bookseller.

## 2026-11-19: Nothing you make or earn vanishes

- If you finish crafting something, buy it, forage it, salvage it or earn it as a reward while you are carrying too much, it now falls at your feet and you are told so. It used to disappear.
- The end of a craft, and other lines that arrive with the passing of time, are no longer held inside a long answer you are reading a page at a time. They show at once, so typing a new command can no longer skip them.
- A thief who tries to slip an item to someone with no room left now keeps it.

## 2026-11-19: Narrow telnet screens

- If your telnet client tells the game its screen is narrower than your line width, as many phone clients do, all game text now wraps to fit that screen instead of breaking words in half. Wider screens and clients that report no size see no change, and `set linewidth` still works as before.
- A long prompt that wraps onto a second row, such as the "More" line when you read a long answer a page at a time, no longer leaves part of itself behind when new text arrives.

## 2026-11-18: Long answers come a page at a time

- When the answer to a command is longer than your screen, you now see it a page at a time. Press Enter for the next page, or type `q` to stop. Any other command works as usual and skips the rest.
- This covers everything a command prints, such as a long conversation menu with what the speaker says first, or a long help page.
- At a page stop you can still pick a menu choice by its number, even one on a page you have not seen yet.
- Combat and chat are never held back. A fight that starts while you are reading shows you the rest at once, and nothing pages while you are fighting.
- Pages follow the size of your window. On a phone, close the keyboard to read a long answer. Screen reader users get pages of a comfortable listening length.
- `set pagesize` shows your page size. `set pagesize off` turns paging off, `set pagesize auto` follows your screen again, and a number picks your own page length.
- Menus now wrap long choices to fit a narrow screen instead of breaking words in half.
- Logging in still shows the message of the day and your surroundings in one go.

## 2026-11-17: Screen readers in the web client

- The web client can now read the game aloud to screen reader users. When the page opens, your screen reader tells you what to do: type `screen reader on` in the command box and press Enter. The web client remembers this on that device. Type `screen reader off` to stop it.
- With screen reader mode on, your status is spoken in words (for example unhurt, tired, steady), at most once a round and only when it changes.
- When you send a command, its answer is read at once, cutting off anything still being read; other text waits its turn. Press Ctrl to skip what is waiting. The web client reads best with NVDA or JAWS; Windows Narrator may skip or jumble text when a lot arrives at once.
- Screen reader mode is saved with your account. Type `set screenreader on` or `set screenreader off`. This works wherever you play. If you turn it on in the web client, your account keeps it on.
- Turning screen reader mode on sets combat text to light, so your screen reader can keep up. `set combatverbosity full` brings every blow back.
- The combat lesson in Pothole Coulee now names full, medium or light, and suggests light to players who use a screen reader.
- New characters made in the web client are no longer asked whether they use a screen reader. Telnet clients that report their settings to the game (MTTS) are not asked either.

## 2026-11-16: Travel runs on stamina

- Action points are gone. Walking from room to room now costs only stamina, and rough ground such as cliffs, swamps and mountains costs more than a road.
- A heavy load makes every step dearer, so a loaded traveller covers fewer rooms before needing a rest. Your load weighs on every physical action on a smooth curve now: a light pack is barely felt, half your limit costs nearly twice as much, and it climbs steeply from there.
- You get your stamina back faster than before.
- When you are too exhausted to take another step, rest until your stamina returns. Fleeing always works, however tired you are.
- The `{ap}` prompt token no longer shows anything; you can take it out of your prompt. `help encumbrance` explains the new travel costs.

## 2026-11-16: Small fixes

- The list of who is here no longer shows a health percent after each name. Use `consider` to size up a creature before a fight.
- When someone you are shadowing or tracking logs off, you now read that they have retired to their home and can no longer be tracked, instead of being told your focus broke.
- A quest you already have no longer announces itself a second time when something offers it again, and a finished quest no longer pays out twice.
- The Golden Bough and the General Store in Amber Valley are lit inside, so you can talk to Hesper Vane and Goss Harrow at any hour.
- When a foe ripostes your attack, the line now says the counter-strike is against you.
- Venom, Ensnared and Rending Bleed now say who laid them on you. A trap's venom still reaches you from "something".
- When a mutation deepens, the line says how far in words ("now moderate"), and names like Dense Muscles read correctly.
- `status` lists your mutations by name, and `mutations` no longer prints a stray full stop under some of them.
- `quests follow <quest>` now works the same as `quests focus <quest>`, and a word `quests` does not know tells you which words it takes.
- `pets` shows your companions, or your pet. The companions list now ends with how to send one away.
- `cooldowns` and `skills extra` name every timer in words, never a raw code like "skullduggery:steal".
- Eating or drinking the last of something says "You drink the Herbal Tea." instead of "some of".
- "You feel weakened by the brush with death." only appears when a death actually costs you something.
- A thrown item stopped by a shield is called by its own name, not always "firebomb".
- Room text fixes: the Back Yard behind the tavern, the Overflow Chamber and the Escape Shaft under Thornwall now describe the exits they have, and the Tailor's Cottage in Stillwater names Weaver Edda. `help go` lost a typo.
- `help quest` opens the quests page, and every command's short name opens its help the same way (`help inv`, `help mutation`, `help wear`). `help quests` now shows `quests follow`.
- A riposte or sweep now prints after the swing it answers, and a retort to your taunt prints after your taunt.
- Spellcasting creatures vary their attack spells instead of always casting the same one; stronger spells still come up more often. Their healing and shielding still reach for their best spell.
- Breaking free of a grapple right after your opponent reversed you now reads as a quick scramble, not a second clean win.
- The ghostly spirit's description lost a stray fragment, `help title` and `help cooking` read correctly, and Warden Esk no longer tells you to walk through an arch that carries you.

## 2026-11-15: A new logo

- The website has Malia's new logo: a world with three moons on their orbits. It sits on the home page and in the bar at the top of every page, in gold on dark screens and in browns in Light mode.
- The browser tab icon and the icon you get when you add DOGMud to your phone's home screen show the new world and moons too.
- Achievements is no longer in the website menu. The page is still there at dogmud.org/achievements, and `achievements` in game shows your progress.

## 2026-11-15: Sound starts off

- The web client is silent until you turn sound on: open Settings and tick "Sound on". Your own music in another app or tab keeps playing when you open the game.
- This applies to everyone, including players who used the web client before. Your volume levels are kept for when you turn sound on.
- Setting Music to zero now stops the music instead of playing it silently. Raise it again and your area's music comes back.

## 2026-11-14: Clearer panels

- The Map's title names the level you are on, and a line under the map says where you are and where your quest is taking you. The map itself is easier to read with the labels off it.
- Quests has three tabs: Active, Repeat (with how many are ready again) and Completed, a list of everything you have finished.
- The Chat panel is now called Comms. Its Chat channel is unchanged.
- Menus show the item, quest or automation name large at the top, with the actions below it. On a phone, press and hold an item, quest or automation to open its menu; tap an item to open its menu too.
- On a laptop the web client opens full screen, so every panel fits beside the game. If you leave full screen on a small laptop, the other panels move to the round buttons and the Map grows, with Conditions beside it and Health underneath; a large party puts Health beside the Map instead.
- On a phone or tablet, the Legend button in the Map's title bar shows the map's key over the map.

## 2026-11-14: Playing on a phone

- An open tab now takes less of the screen on a phone, so more of the game stays in view.
- The keyboard stays up while you chat, and while you talk to someone or answer a menu. It still closes after other commands, so you can read what happened.
- A new X at the end of the command box closes the keyboard whenever you like.
- Turn your phone sideways and the game suggests holding it upright, once per visit.

## 2026-11-14: Small fixes

- When you name something by part of its name, a whole word now wins over a word that only contains it: `buy pot` at Trader Onna buys the Rusty Pot, not a potion. This works the same everywhere you name an item, a creature or a companion, and numbered picks like `2.pot` now always reach the next one.
- `appraise` at a merchant works on what you are wearing or wielding, and on your bandolier and component bag, not only your backpack.
- `help spell` on its own shows the list of spells instead of one picked at random.
- An item named for a person or a one-of-a-kind creature no longer gets "a" or "an": you receive Edvar's Map-Fragment, not an Edvar's Map-Fragment.
- A closing quote mark no longer ends up alone on its own line when a line of speech wraps.
- Web client: the browser no longer pops its own suggestion box over the command box, and phones no longer autocorrect what you type there.
- Web client: music starts off for new players (turn it up in Settings), the intro music stops when you enter the game, and music stops when you leave or lose the connection.

## 2026-11-14: Passwords stay private

- Changing your password in game no longer shows what you type, and the up arrow no longer brings it back. Telnet and the web client both show stars instead.

## 2026-11-12: The game window fits your screen

- Game text in the web client is now one readable size on every device, and it never shrinks or grows to fit. On a phone the lines fit your screen instead. (If you have raised your browser's minimum text size, the game uses that size.)
- On a computer the game sits on the left at its full width, with the map and your panels to the right. Narrow the window and the panels tuck behind the round buttons; the game itself stays put.
- The map, lockpicking and the colour chart in help redraw themselves to fit a narrow screen. Lockpicking long locks no longer runs off the edge on a desktop either.
- The login screen and its prompts fit a phone too, and so does the goodbye when you leave.
- Zooming the page to 200% now makes the text bigger, as it should.
- The map's legend starts folded, so the map has more room. Press Legend under the map to open it.

## 2026-11-12: Help fits your screen

- Every help page now fits your window, down to the narrowest phone.
  Long lines wrap neatly, and a command is never cut in two.
- Usage lists show each command with what it does on the same line.
- Help pages keep their brackets and plus signs for screen readers, so
  optional parts of a command still read as optional.
- Species help no longer shows empty brackets after a creature's attack.

## 2026-11-11: More screens fit your window

- `craft list` and `craft` now show why a recipe is locked, and where and
  how fast you make it, on a second line under the recipe. Long ingredient
  lists wrap neatly instead of running off the edge.
- `scan`, `macros` and `guild list` wrap long lines to your window. A name,
  a room title or a command is never cut in two when it fits on a line.
- In your mail, long notes wrap under the note instead of past the edge.
- A table too wide for your window, such as a long `history` or a crowded
  `who`, shows each row on two lines: the row's name first, the rest below.
- `who` and the online list now show every name and every zone in full.
  They no longer cut long ones short.
- `skills extra` now says how long each cooldown has left in words, as
  `cooldowns` does.
- A line that ends with a colon no longer gets a stray full stop after it.
- New character names have a slightly shorter limit, so every name fits on
  a phone screen. Names that already exist do not change.
- On a narrow screen, such as a phone, the message of the day, the combat,
  quest, skill and stat banners, auctions, achievements, the channel list
  and every screen above take a narrow layout with nothing left out.

## 2026-11-11: Help fixes

- `help spell` followed by a spell's name shows that spell's page again.
  It used to say no help was found.
- The help page for the Serpent's Edge recipe no longer starts with two
  lines of stray text.

## 2026-11-11: Grapples fixed

- Creatures now fight for the upper hand in a grapple the way players do.
  One that pins you holds you down properly, and one you pin is properly
  held. Grappling creatures are more dangerous than before.
- When a grapple ends, you are no longer treated as held. Before, a hold
  could leave you unable to talk to anyone after the fight was over.

## 2026-11-11: Room alerts and biome info

- The bank and storage notices in a room, and the biome screen, now sit
  between plain lines instead of in a box, and long lines in them wrap to
  fit your screen.

## 2026-11-10: Surrender policy hidden

- The status screen and the settings list no longer show a surrender policy.
  The setting never took effect in a fight, so it is hidden until it does.

## 2026-11-10: Guild screen

- Typing `guild` on its own shows your guild again, the same as `guild info`.
  It used to show nothing.

## 2026-11-10: Tables that fit

- A table too wide for your screen, such as a long history or a crowded
  list of who is online, now shows in a narrower layout instead of running
  off the edge.

## 2026-11-10: One look for the web client

- The web client and the website now share one clear typeface, in one text
  size and one title size, with no italics.
- Room titles, quest names and your own name stand out in bold.
- Text on the side panels is larger and easier to read.
- The game window's text still changes size with your window for now.
- The website's bottom bar no longer repeats the menu from the top bar.
- The Status tab is now called Conditions, so it is not confused with the
  `status` command.

## 2026-11-09: Cleaner line breaks

- Long game messages no longer break in the middle of a word.
- If you have set your own line width with `set linewidth`, it now applies to
  speech, room descriptions, whispers and menus as well.

## 2026-11-07: Clearer for screen readers

- Screen readers now know the web client is in English and announce the
  game window by name.

## 2026-11-07: Automation waits for you to log in

- If your connection drops and the web client goes back to the login prompt,
  the Automation tab no longer loses what you add or change there. It tells
  you to log in first, and a macro or alias is no longer sent to the login
  prompt as if you had typed it. If you were in the middle of an edit, your
  words stay in the window so you can log in and save them.

## 2026-11-07: Bigger buttons with a mouse

- On a laptop or desktop, the fold and pop-out buttons on each panel's title
  bar are bigger and easier to click, and the panel names are a little
  larger to match.
- The "+ New" button in Automation is bigger too, with easier-to-read text.
- Phones and tablets are unchanged.

## 2026-11-07: The status light waits for you to log in

- The light on the Enter Game button stays amber while you are at the login
  prompt, and turns green only once your character is in the game.

## 2026-11-07: Waking up

- Each Chat channel says what it is for until its first message arrives.
  Rest the mouse on a channel's button to read it again.
- Whispers you send now show in your own Whisper tab.
- Shouts show in the Chat tab, from your room and from next door.
- The Broadcasts tab is for game tips and announcements from the staff.
  To talk to everyone, use `chat`, or its shortcut `` ` ``.
- Shopkeepers wake up when you walk in, and stay up while you shop.
- Type `wake` and a name to wake someone who is asleep.

## 2026-11-07: Loose ends

- A mutation without a picture of its own now shows the cocoon picture, as
  it was always meant to, instead of a broken image.
- `rest` and `sit` are the same command for everyone.
- If your character was saved somewhere that no longer exists, you now
  wake up at the start instead of nowhere.

## 2026-11-07: A new look for the website and the web client

- The game has its own logo: three moons, the middle one crowned. You will see
  it on the home page, as D.O.G. in the top bar, and as the moons on your
  browser tab and phone home screen.
- The website now has a teal bar at the top and bottom of every page, with the
  menu repeated at the bottom.
- The web client has a new Settings menu. Choose Dark, Light or Match my
  device for the website and the game panels; the game text window always
  stays dark. Sound on and off has moved into Settings too.
- The side panels have friendlier names: Map, Quests, Health, Inventory, Chat,
  Status and Automation.
- On phones and tablets, the panels open from round brass buttons with simple
  icons. The open one is pressed in, and its name shows above it.
- The tabs inside Chat, Inventory and Automation are bigger, easier to tap and
  easier to read. Every chat channel stays in view on a phone.
- The map's legend and its Fit, Center and zoom buttons now sit under the map
  instead of covering it. The legend folds away when you want more map.
- On a phone, the keyboard closes after each game command so you can read
  what happened. Tap the command box to type again. While you log in or pick
  from a numbered menu, it stays open. Tapping the game text no longer
  opens the keyboard.
- Chat no longer has its own typing box. Talk from the command box instead:
  type `say hello`, or `whisper` and a name and your message. The Chat tab
  shows what everyone says.
- On a phone, an open tab is only as tall as what it holds, and never more
  than half the screen. The command box and some of the game text stay in
  view, so you can read Chat and reply at the same time.
- On a laptop, the command box stays at the bottom of the screen, even when
  you pop the Game window out into its own box.
- In the Quests tab, repeatable quests and the "Repeatable work" list are
  easy to read again. They had faded almost out of sight.
- Full screen in the web client now really is full screen: tap Full screen
  and your browser's address bar goes away too. (iPhones keep their address
  bar; adding the game to your home screen is the way around it there.)
- Add the game to your phone's home screen and it opens straight into the
  game, with no address bar.
- On a phone, the tabs in Chat, Inventory and Automation are smaller, so
  Chat has more room for its messages. Held sideways, Chat needs Full screen
  to have room, and says so.

## 2026-11-06: Word gets around

- Gossips around the world have started talking about a crafter at the Confluence
  who sells secrets nobody else will teach.
- The message of the day is new. Read it for how to talk to people, follow a quest
  and find what is hidden.
- In a fight, your prompt shows who your foe is attacking when it is not you, how
  hurt they are, and whether they are down.
- `look in` a chest or box now shows what is inside, the same as looking at it.
- The Vitalis Bandolier now works as it was always meant to. It takes only potions
  that strengthen you, holds each one at its very best for as long as it stays
  there, and its effects stay put instead of wearing down. The price: a potion
  taken out sours at once, and you cannot drink or sell what it holds.
- Coulee raider archers and the marsh hunter sometimes drop what they carry.
- Gear you lend a companion may be lost if it falls. Lend what you can spare.
- An effect in its final moments no longer claims to be sustained.
- Trader Onna no longer claims to remember what a stranger bought last time, and
  the Courier's Road-Token no longer promises a free bed.

## 2026-11-04: Tidying up

- Cleric Hadwen and Crier Toke still offer their two talks to every new arrival.
  A character already part way through those lessons may miss them.

## 2026-11-04: Hard to put down

- The Bloom Wafer is now out there in the world, for those who go looking for it and
  will pay what it costs. It is not like a potion. It changes you, it is hard to put
  down, and when you stop, the need comes for you. The healer Ysolde in the Common
  Quarter has a harsh cure. Whoever sells it will not sell much of it to any one person.
- Looking, scanning or shooting through a way that would turn you back now stops there
  too.

## 2026-11-04: Older than the city

- The Cooperage Circle, The Gallery Cipher, The Pre-Founding Web and The Tribute are
  now followed by searching: where the trail leads you, type search. The Buried
  Lintel is black dark, so bring a light.
- Scholar Dross keeps your rubbing as well as Lysha's reading when you bring them
  back.
- Orin remembers how the cooperage ended, and says so when you bring him the lintel
  rubbing.
- The Tribute now earns standing with the common folk.
- When you give something to a person waiting for it, a shared word like rubbing
  now finds the one they want, wherever it lies in your pack. Edvar's survey now
  answers to the word survey.

## 2026-11-04: Down on the docks

- Dock Rat and The Street Sweeper's Secret are now followed by searching: where the
  trail leads you, type search.
- The Addict's Plight is a longer walk. Ysolde sends you back to Teels with what they
  need, and Teels points you at the next thread.
- The Bloom Trail's case file is now the lamplighter's own record. The hints on that
  trail tell you who to find and let you find your own way.
- Foreman Hewd keeps his desk for a good reason now: the constable is waiting on a
  warrant.
- A potion carried in your bandolier now counts when an NPC asks you for it.

## 2026-11-04: Website links

- The website handles unusual links more carefully.
- A single line of typing now stops at a generous length. No one should ever reach it.

## 2026-11-04: Fresh from the wilds

- Many of the largest creatures used to appear already hurt, and healed up slowly
  over the next few minutes. They now arrive at full strength, so a fresh one is
  a much harder fight than it was. Arena champions and the guardians of the
  Highlands feel this most.
- Caravan wagons are as sturdy as they were always meant to be.
- NPC speech no longer breaks in the middle of a sentence.
- Item names read properly in lines such as "You show the Folded Page".
- Peddler Malk can now tell you who asks about the pages he sells.
- The talkative folk of the Marches and Thornwall have more to say about strange
  things in the east, if you stop and listen.
- Searching a dead surveyor's camp twice no longer finds the same spare disc twice.

## 2026-11-03: The buried thing

- The road to the Disc-Door is now a trail to follow. Brennan and Reth in Greenford
  start you on it, and it runs north to an abandoned cottage, then east over the
  Cascade Pass. Bring friends for the last of it.
- If you have already finished The Disc, your woken disc still opens the door.
- The Threshold Keeper now wants at least four hundred gold to open the way.
- The oracle-stones are found by searching, and the Keeper offers that road too.
- New achievements for waking the disc, for bringing down the Core Guardian and for
  reading the stones.

## 2026-11-03: Torn pages

- Torn pages of an old account have turned up at booksellers, and some have been
  left lying in places people read. Each is a piece of something larger. An
  achievement waits for anyone who reads them all.

## 2026-11-03: Playing on phones

- On a phone, the web client now opens full screen. The ⛶ button in the session
  bar brings the site header and menu back, and it remembers your choice.
- When the on-screen keyboard opens, the game text and command box shrink to fit
  above it, with the command box right on top of the keyboard.
- On tablets and larger screens, dim text is dim again, so hints and dividers sit
  back behind the game text. Phones keep it bright.
- The Temple marker on the map is visible again.
- Brass buttons and inventory tabs are easier to read.

## 2026-11-03: Web client fixes

- Rotating your phone, opening the keyboard or moving a window no longer wipes most
  of your scrollback.
- Enter Game now waits while the client is connecting, so a second press cannot
  leave you reading Not connected while you are still in the game.
- After an update, your browser now picks up the new look straight away, with no
  mismatched colours or bars.
- The web client now removes stray control characters from what you type.

## 2026-11-02: Veyra's secrets

- Veyra Coil-Tongue now teaches each of her nine secrets herself. Talk to her and
  choose the one you want. If you have the skill in every trade it takes, she names
  her price. If you do not, she tells you where to go and practice.
- She teaches every recipe a secret needs in one sitting, and what you have already
  bought stays yours.
- A search in total darkness no longer counts for a quest. Bring a light.

## 2026-11-02: The Margin's question

- The Margin Notation and The Undercroft are now followed by searching: at each
  record, type search to find what it shows.
- Quist the Elder sends you on to Brother Cael as soon as you bring him the three
  records.

## 2026-11-02: The road north and Stillwater

- Ulla's Silence is now followed by searching: at each place the trail leads,
  type search to find what Elgar left.
- In the barn, a search shows you what Betta's guest left behind.
- Goodwife Pemberton now wants the hedgerow bandit dealt with before the thing in
  the Reach. If you meet the Reach-Touched first, it will still be there.
- The lake-caves bounty counts a drowned hunter once the shrimp are cleared.
- Quests around Ashwick, the north road and Stillwater have shorter hints, and the
  map points the way.
- Several more people a quest sends you to now carry a lantern, so you can find
  them after dark.

## 2026-11-02: Past the arch

- Warden Esk has something to say about what waits on the far side of the arch,
  and he tells you how to wake in Thornwall instead of the Mending Hut if you
  fall out there.
- If you already have what a quest asks for, the quest counts it, and the person
  asking may well notice.
- Harn now lends you his ledger himself, and Clerk Pell hands over the temple's
  copy of the tithe ledger. Neither is lying around any more.
- The purse in the Bandit Hollow is among the stolen goods.
- Torvan's strongbox in The Undertow is a real lockbox: unlock it, or pick it if
  you have the hands for it, then take what is inside.
- Quests around Thornwall, the steppe and the Crossing now ask for one thing at a
  time, and the map points the way on every step.
- Torvan Cresk stays at his table when you walk in. A lookout who spots you now
  warns only those free to move, so shopkeepers, quest givers and bosses hold
  their posts until a real fight starts next door.

## 2026-11-02: Quest givers you can always find

- Seventeen quest givers who stood in dim places now carry a lantern while they
  are awake, so you can make out their faces and talk to them by name at any
  hour. Among them are Hermit Kael, Windwarden Sylara and Geomancer Rhett on the
  Ironwind Steppe, and Constable Drunn in Stillwater.

## 2026-11-01: Clearer directions for new players in Pothole Coulee

- From the Dark and Dace now warn that typing consider spends the same move an
  ambush needs, so sizing up your target just before you strike can leave you
  with no ambush. `help ambush` says so too.
- Dewey and Drillmaster Vorn now explain that consider, spells and special moves
  share one recovery.
- Hold the Wash now tells you when a bandit scout you killed on the way to Garve
  does not count. Its hints also say that more scouts hold Gravel Bend, and they
  give the way to the squatter from wherever you are standing.
- Dewey now teaches that a foe may block your flee, and to type flee again if it
  does.
- Cleric Hadwen no longer says the rite is done until it is.
- The Unquiet Grove now says any way of bringing the creature down counts, with
  a spell or your weapon.
- Hints about sethome now say it wakes you at the Mending Hut, wherever you type
  it.
- Smaller fixes: a free drink nobody offered, a tutor who was not in the School
  Hall, a payment Vorn announced twice, and Garve promising more gear than the
  bandits often leave.

## 2026-11-01: Robbing a creature angers that creature

- Robbing a creature angers that creature, not every one of its kind. Others of
  its kind leave you alone, even in the same room.
- A creature you robbed hunts you only if it has fought you lately, and the same
  goes for creatures of other kinds who saw it happen. Rob one you have not been
  fighting and get away clean, and nothing comes after you.
- Its anger ends when it dies. The next one to take its place does not know you.
- It also ends if you die or leave the game.
- Named people you can talk to remember as they did before. Guards still report
  the crime, and people who cannot fight still run away.

## 2026-11-01: Pothole Coulee, the Shadows line and the way out

- New: the Shadows line, the last of the eight trails from Crier Toke. He
  sends you to Lamplighter Gethin at the Mine Head, and Gethin sends you on
  to Cutpurse Dace at the Reed Jetty. Between them you learn to carry a
  hooded lantern and close its hood in the dark, to hide and move quietly,
  to lift a purse and slip it back, to pick a lock, and to strike a foe
  from hiding before it knows you are there.
- Dace keeps a straw dummy and a small locked box on the jetty for practice.
  The dummy grows a fresh purse in its pocket after a short while, so you
  can try again as often as you like. Dace will also set you the purse job
  again whenever you want to keep your fingers quick.
- A failed try earns a good-natured jeer. Get caught slipping a purse back
  onto the dummy, and Dace or the dummy's bells make fun of you. Strike from
  hiding at a mine crawler or tunnel brute and miss, and it makes fun of you
  too. The step still counts, because the lesson is in trying.
- On the trail's ambush lesson, kill the brute without striking from hiding
  first, and you are told why it did not count and how to try again.
- Only a real theft counts for a theft step. Picking up a purse from the
  floor does not, and neither does getting the same purse a second time.
- A thing you steal that is too heavy to carry now falls at your feet and
  tells you so. Before, it could vanish from the victim's pocket and never
  reach you.
- Warden Esk still opens the arch to Thornwall for anyone who has been
  through the rite at the pool, whenever you like. Crier Toke now offers
  Esk's Road, a short errand to Esk, once you have reported back from all
  eight trails. Crossing the arch no longer finishes it. Tell Esk you were
  sent to him, and he closes it.
- The old mine changed. The Mine Head is safer, since the crawler that
  waited there has gone deeper, and Gethin now keeps the lamps there. The
  deeper galleries hold more of the mine's creatures than before.

## 2026-11-01: A free hand no longer costs you accuracy

- Fighting with a weapon and a free hand no longer costs you accuracy. An
  empty hand is not a second weapon. It still throws a free punch.
- Mobs follow the same rule, so a bandit with a sword and a free hand now
  hits more often too.
- Two real weapons still cost you accuracy, and more weapon-combat skill
  still makes that cost smaller. Fists, claws and shields are unchanged, but
  a fighter with extra arms no longer pays anything for arms left empty.

## 2026-11-01: New colours and a game screen that fits your phone

- The site and the web client have a new set of colours drawn from warm
  golds, olives and creams, chosen so every word is easy to read against
  its background.
- Grey hints and notes in the game text are now as bright as normal text.
- The game text now fits the width of any screen, phones included, so
  boxes, tables and maps no longer break apart. There is no sideways
  scrolling, and the bottom row of panel buttons and the box where you
  type stay on screen.
- The bar above the game stays on one line on phones. Reset layout
  becomes a small arrow button there.
- The box where you type has a green border that brightens while you type.
- In the web client, the Message of the Day appears without its box,
  starting at the left edge.
- The flashing Enter Game button in the middle of the screen is gone. Use
  Enter Game in the bar above the game instead.

## 2026-11-01: Pothole Coulee casting, lore and archery trails

- Crier Toke starts the casting, lore and archery trails. Each one runs
  from Toke to your first teacher, on to the next teacher, and back to
  Toke with the news. The lore trail has one more teacher in the middle.
- Each job on these trails starts by talking to the teacher who gives it,
  and ends by going back and telling them. The repeat jobs, Tending the
  Grove, Reading the Stones and Range Practice, end the same way.
- Adept Grieve, Elder Wenna, Marksman Iden and the other teachers now
  explain their lesson first, so you know why you are being asked to cast,
  type help, or shoot.
- A spell or a shot that misses still counts for its step. The step asks
  you to try, and the fight or the target is a separate step.
- Marksman Iden tells you to ready your sling, and Scout Bryn tells you to
  ready the crossbow he gives you. If the sling is already in your hand,
  take it off first with `remove sling`, and then `equip sling` it again.
- Searching in the Reliquary or in Maren's Cottage no longer says you
  found nothing just before the quest tells you what you found.
- Sullen Garrow now steps back and leaves the green when you taunt him. He
  stamps back a little later, ready for the next student.
- If the practice mote in the Star Chamber is gone, a new one folds out of
  the air soon after, so you only wait a moment.
- Keeper Orrin names all the places to look for a wisp in Tending the Grove,
  and any wisp counts. He also tells you to wait if a wisp or the Unfolded
  is not there, because someone else may have just killed it.
- In First Shot, your shot starts a fight, and you cannot sneak in a fight.
  Iden now tells you to put the butt down first, then type `sneak`.
- The notice board in the School Hall names commands you can type, and
  points you to Elder Wenna for the old stones.
- The grey disc is no longer in the Reliquary. Brennan's quest now sends
  you to Maren's Cottage in Ashwick. Type `search` there, and then
  `cast glow` to wake the disc, and report back to Brennan. If you lose
  the woken disc, search the cottage again and cast glow again to get
  another.

## 2026-11-01: Pothole Coulee trails run teacher to teacher

- Crier Toke starts the fighting, smithing, brewing and tracking trails.
  Each trail leads you to one teacher, then a second, and then back to
  Toke with the news. Each first job begins by talking to the teacher Toke
  names, and each teacher sends you on to the next one.
- Every job on these trails now ends by talking to the person it names,
  the big fights and the repeat jobs included.
- First Brew asks for two healer's roots, and every hint tells you to
  type `buy 2 healer's root`.
- Fenwalker Falv now explains the potion bandolier: once you wear it,
  potions and firebombs you get go into it until it is full, and `quaff`
  draws the oldest potion first.
- In Wade the Marsh, the firebomb only counts when the blast reaches a
  creature.
- The Hunt now asks you to eat the meal you cooked. Any food counts, and
  Trader Onna sells trail rations.
- Selling your first dagger to Smith Rusk is still fine. Talk to her
  afterwards to finish First Heat.
- Drillmaster Vorn explains grappling, shield bashes, kicks and how you
  defend. Trader Onna explains appraise, offer, the identify spell and
  how prices move. The crafters in town each name something you can
  make at their station.
- The enchanter in the Warder's Dugout is now Enchanter Daff.
- Hunter Delk's scab-hide jerkin recipe can be sewn by anyone who earns
  it by breaking the pack. It is not found any other way.

## 2026-11-01: A clearer start in Pothole Coulee

- When you wake, Dewey offers your first quest, Waking to Gaius. Talk to
  him and accept it. At the end of the tutorial, talk to him again and
  choose it to finish, and he sends you up to the Awakening Pool.
- Cleric Hadwen offers The Awakening. When the rite is over, talk to him
  once more to finish it.
- Crier Toke now starts every trade in the coulee. Once you have walked
  the town with him, he can start you on fighting, smithing, brewing,
  tracking, casting, the lore of the folk and archery. Take as many as
  you like.
- The trade teachers send new folk to Toke.
- Ask Cleric Hadwen "Is there another way out?" to hear how to leave the
  coulee through Warden Esk's arch.
- Two Roads, the old signpost quest, is gone. If you still had it, it is
  cleared from your quest log.
- Waking to Gaius and The Awakening can now be set aside like any other
  quest.
- Logging out at the pool before the rite no longer counts as having
  done it. When you come back, Hadwen still has the rite waiting.
- Choosing the Veteran start, "already changed", now really opens you
  up, so the way out of the coulee is not barred to you.

## 2026-11-01: Potions are quaffed, and thieves are about

- Drink a potion with `quaff`, for example `quaff healing salve`. Typing
  `drink` or `eat` at a potion now leaves it in your pack and tells you to
  quaff it.
- `eat` and `drink` now do the same thing, and both take food and cooked
  drinks. Herbal Tea, Spiced Wine and Antidote Broth are drinks now, so
  `drink tea` works, and so does `eat tea`. If you carry a potion with the
  same name, `drink tea` still drinks the tea.
- If a tick or macro of yours drinks potions, change `drink` to `quaff`
  in it.
- Herbal Tea no longer adds to your toxicity. No cooked dish does.
- Stealing needs only the skullduggery every character starts with, so
  anyone can try `steal`. The same goes for thieves in the world: watch
  your purse in Hartcharn's market, on the New Plymouth docks and roads,
  and outside Thornwall.
- `steal` and `plant` do not work on a locked container. Unlock it first.
- Typing a command while a conversation menu is open now tells you which
  conversation it ended.
- `hint`, when you have no quest, shows `talk <name>` correctly instead of
  odd symbols. So do the usage lines for channels, guild chat, `set`
  and `shoot`.
- `consider` reads more naturally against things that are not people,
  and no longer says the same length of fight twice.
- The Straw Effigy now shows that even your best blows leave it no worse.

## 2026-10-31: A clearer web client

- Play in Browser now takes you straight to the login prompt. There is no
  second button to press.
- A button in the bar above the game says Enter Game until you are in the
  world, then Leave Game. Leave Game asks first, then your character
  meditates and leaves the realm safely, the same as typing `quit`.
  Typing any command while you meditate keeps you in the game.
- The box where you type is bigger, easier to tap on a phone, and sits
  right under the game text, so the question and your answer are side by
  side.
- On phones, the row of panel buttons at the bottom no longer covers the
  box where you type.
- New, plainer lettering across the site and the web client, with fewer
  slanted words, so text is easier to read on every screen.

## 2026-10-31: Mastery levels off

- Skill still pays off all the way up to grandmaster. Past grandmaster, each
  extra rank helps less than it did on the way up.
- Critical hits land a little less hard at every level, and they stop
  growing once you reach grandmaster.

## 2026-10-30: A quieter world

- The world is a little quieter. Townsfolk, shopkeepers and guards
  chatter less often, and the weather speaks up less.
- Busy places stay busy: a crowded tavern still feels crowded, but you
  are no longer buried in lines while you stand still.
- When many things want your attention at once, you hear them one at a
  time, a few seconds apart. Conversations between people nearby are
  never cut off halfway.
- A room with only one thing to show you shows it once each time you
  walk in, instead of repeating it.
- A shopkeeper, a room or the weather no longer tells you the same line
  over and over: you hear each one once, then it waits a good while before
  you hear it again.
- Some townsfolk lines that used to stop halfway now show in full.

## 2026-10-28: Set a quest aside, or follow another

- You can set a quest aside. Type `quests abandon <name>`, or right-click
  the quest in the quest panel on the web client and choose Abandon. The
  quest leaves your log, and the person who gave it to you offers it
  again.
- When you take it up again, you pick up where you left off. You do not
  get its starting gear a second time.
- A few quests, like the opening one, have to be finished. Nobody would
  take them back, so they cannot be set aside.
- `quests focus <name>`, or a right-click on the quest and Focus, chooses
  which quest the map and the hints follow.
- `quests all` lists the quests you have set aside, and who to talk to
  to take them up again.

## 2026-10-28: The map shows where your quest leads

- When the place you are looking for is an area, the web map now
  shades it and writes its name. The shading stops at the edge of the
  area, with a dashed outline.
- When you are already inside the area or zone you are looking for,
  the map says "Somewhere in" and its name.
- The quest marker on the map is now brass, so it stands out from the
  rest of the map.
- The quest panel now shows the same where-to-go line as the quest
  log.
- The Unquiet Grove's first step now shades the whole grove on the
  map, since a spell cast anywhere in it counts.
- The Unquiet Grove's hunt points you to the nearest drift-wisp or
  grove revenant, since either one counts.
- Hold the Wash points you to the nearest bandit scout, or to the
  places they keep watch when none is in sight.
- In Hedgerow Toll, the Reach-Touched hides, so the map sends you to
  The Empty Reach and leaves the finding to you.

## 2026-10-28: The quest log says where to head next

- The quest log now tells you where to head next for the quest you are
  following, like "Head north." When you get there, it says so. Some
  steps can be done anywhere, and the log says that too.
- When a step can happen in several places, such as hunting a beast
  that roams a wide area, the map now points to the nearest of them.
- A person you are looking for is only tracked while you could
  actually see them where they stand. If they are hidden or in the
  dark, the map points to where they are usually found instead.

## 2026-10-26: Look and search

- Look and search are now the two ways to deal with things in a room.
  Look closely at the colored words in a room to learn more about them.
  If something looks disturbed, search it. You can also search the
  whole room, but that is slower and less sure.
- Other words typed at a thing in a room, like pry or poke, now point
  you to look and search instead of saying the word is not recognized.
- Searching now shares its recovery time with special moves and spells,
  so you cannot search and bash back to back.
- Fleeing no longer slips past a place a quest has closed to you.
- Quest rewards and other ways of getting items, like salvaging, now
  count for quests that ask you to obtain something.

## 2026-10-26: Bigger bodies, fewer bonds

- Titan Growth now makes you large at its later ranks. A large body
  holds a two-handed weapon in one hand.
- Colossus Form now needs the fullest Titan Growth, and it lets every
  hand wield a two-handed weapon.
- Extra Arms can now grow up to six arms.
- These mutations hold part of your conviction in reserve. A deeply
  grown body can field fewer companions. If a new rank leaves too
  little room, your newest companion is sent away. Mutations that
  would not fit are skipped, and something else grows instead.

## 2026-10-26: Large creatures show both hands

- A large creature holds a two-handed weapon in one hand. When it does,
  the weapon in its other hand now shows in inventory and when you look
  at it, and an empty other hand now throws a punch in combat.

## 2026-10-23: Talking to people is a menu now

- Type talk and a name to start a conversation. The person speaks, then
  a numbered list of things you can say appears under their words. Type
  a number to say it, or press Enter to leave. Any other command ends
  the conversation and runs.
- Marks show who has something for you, in the room and in the list:
  [!] a new quest, [?] a quest you can finish with them, [*] something
  important you have not heard yet. Lines you have already heard are
  grey and can be chosen again.
- Quests are offered with a short card: Accept takes the quest, Leave
  says no for now, and you can ask again later.
- To hand something in, choose the quest's line, or give the item to
  the person. An item they want but cannot take yet is handed back.
- Every person in the world has been rewritten for the new menus, with
  clearer directions and hints, and their own voice.
- Several quests that could get stuck now finish properly, and choices
  that cannot be undone are now made in conversation, after a warning.
- ask now speaks only to your own companion. For anyone else, use talk.
- In a dim place you need more light to talk to someone you can only
  see as a shape.
- Builders: dialogue editing in the web builder is off until the new
  topic editor arrives.

## 2026-10-21: Less background lag

- The server spends much less effort remembering what townsfolk see as
  caravans and foragers pass by. What they notice is now saved with the
  rest of the world at each autosave, so the game should feel smoother,
  especially while the caravan is on the road.

## 2026-10-21: Room features accept singular and plural

- Looking at or searching something in a room now works whether you
  type it in the singular or the plural. If a room describes wardstones,
  both "look wardstone" and "look wardstones" show them.
- Quest steps that wait for you to look at or touch something now count
  either spelling too, so "look pillars" advances a step as well as
  "look pillar".

## 2026-10-21: Smoother travel in the web client

- Walking between areas in the web client no longer stalls the game for
  everyone while your map redraws. The map itself looks the same.

## 2026-10-20: Choices as numbered lists

- Every choice the game offers you is now a numbered list in the same
  layout: your character menu, guild and mail confirmations, renaming,
  auctions, lock picking and the welcome questions. Type the number, or
  press Enter for the choice it names at the bottom.
- Yes or no questions are two numbered lines, and Enter always means no.
  When the action can't be undone, the line says what it does, such as
  "Yes, disband it". You can still type y or n.
- Typing any other command while a choice is open sets the choice aside
  and runs your command. A fight starting, falling asleep or walking
  away also ends the choice, with a line saying why.
- If you are following someone and they leave, you break off what you
  were choosing and follow them, and they see that you did.
- An unsent letter is set aside with a note if you leave the mail
  prompt to do something else.
- In the web client, your ticks and triggers now wait while a choice is
  open and catch up one at a time once it closes. They no longer fire
  while you are typing your name and password.
- Builders: every admin list uses the new layout, a number or the start
  of a name picks an entry, and picking server settings by number now
  works. Typing 0 still finishes a toggle list. Leaving the room ends a
  room edit in progress.

## 2026-10-19: Take a seat

- You can now sit down to rest. Type sit, or rest, which does the same.
  While you sit, your health, stamina and conviction come back faster than
  standing, though not as fast as sleep, and you stay awake.
- Type stand to get up. Getting up from a seat is free. Walking away gets
  you up too.
- If a fight comes to you, you leap to your feet. You can't sit down in a
  fight.
- Everyone in the room can see who is sitting, and if your prompt shows
  your position it now reads "Sitting" while you sit. Creatures sit and
  rest by the same rules.
- You can't sit while asleep (type wake first), or while casting or
  crafting.

## 2026-10-19: Bows wait their turn, and fights read true

- Bows now share the short recovery that bash, trip and the other special
  moves use, for players and creatures alike. Shoot too soon and you are
  told to wait, and the attempt costs you nothing. Companions with a bow
  wait out the recovery instead of trying a shot that won't go.
- The Sentinel now carries its warbow and quiver into the fight: it
  shoots, fights hand to hand while it recovers, then shoots again.
- When gear or a fielded companion holds part of a pool in reserve,
  healing, potions, regeneration and life drain now stop at what you can
  actually hold, so your prompt no longer shows a number that snaps back.
- Every block, dodge, parry, quell and defy line now names who you are
  defending against.
- A blow that is partly turned aside now reads the same to everyone: you,
  your foe and the room all see that it mostly missed but still landed.
  Those lines no longer claim a dodge when you blocked or parried, and the
  firebomb's glancing blast now reads this way too.
- Beasts no longer promise a pounce they cannot make, fumble with their
  own claws as the subject, or let a weapon slip when they have none.

## 2026-10-19: Every creature squares up its own way

- When a fight begins, the first line now shows how your foe gets ready,
  with its own weapon, teeth or claws, and everyone watching reads the same
  moment.
- A creature waiting for an opening now waits in its own way.
- Bears now maul and big cats pounce in their ordinary attacks.
- Each kind of beast now has its own special moves. Wolves can go for the
  throat, rats nip at ankles, and snakes simply bite.
- The smoke elemental can pour itself into your eyes and lungs, blinding and
  choking you for a short time, and its smoke can choke off a spell.

## 2026-10-19: Breathing room

- In Dewey's practice ring, he now waits for your shout and your spell to
  rest before he asks for the next big move, and tells you why.
- First Blood now has you size up the training dummy before you fight it.
- Arriving somewhere by portal, recall or any other magic now counts for a
  quest step that asks you to reach that place, the same as walking in.
- The Vitalis Bandolier's effects now show as sustained and no longer
  announce that they are wearing off.
- A swing from your off hand now lands critical hits as well as that hand
  is trained, rather than borrowing your main hand's skill.
- Torches and oil lanterns cost a little more, so selling one back is no
  longer free light.
- The set screen shows each setting and its value on one line, with no
  stray periods. Long prompts wrap neatly.
- The skills and inventory screens no longer leave a blank line behind
  them, and an empty pack says you are carrying nothing.
- Help pages, status, quests, craft lists, scan, guild and companion
  screens, channels, macros, mail and many other screens no longer end in
  a stray period or a blank line, and what you typed shows as you typed it.
- When a practice dummy, effigy, mote or archery butt is replaced, you see
  a fresh one set out.
- Following a lit leader no longer warns you about losing the light at
  every step.
- Warden Esk's arch now opens before you step through it, and arriving
  through a portal reads as an arrival.
- Item names no longer capitalize their own "a" or "the" mid-sentence.
- cooldowns calls the shared timer "special moves", an empty quest list
  says so, and help lists each command once, with only real skills under
  Skills.
- Small fixes to Toke's and Hadwen's lines and the Drill Yard.
- look now finds the creature you named before your own name, and looking
  at yourself no longer tells you that you are looking at you.
- Each player can study a corpse with assess once.
- In the dark, raise only reaches remains you can make out by name; raise
  corpse still works.
- On the ASCII map, cliffs now show as c, so they no longer look like a way
  down.
- Wraiths and spectres fight poorly once they are grappling up close.
- The sewer slimes' idle lines read more cleanly.
- Nobody stays knocked down for long any more. After a few rounds on the
  ground you get back to your feet on your own, however strong the foe
  holding you down. Creatures follow the same rule, so a slime you have
  knocked over will not stay down forever either. A grapple still has to
  be escaped.
- A creature whose name starts with "A", "An" or "The" now reads with a
  small letter in the middle of a sentence: "You attack a Culvert Slime."
  Its corpse reads "the Culvert Slime corpse", and several of them read
  "2 Culvert Slime corpses".
- When a creature hits you, the line now tells you how badly it hurt, for
  bites, claws and other natural attacks as well as weapons, even when you
  cannot see who hit you.

## 2026-10-17: Clearer in the dim, fairer in the arena

- Foes in the Arena and the Planar Oasis now carry gold in step with what
  you paid to enter. Tougher foes carry more, bosses carry the most, and
  each purse varies a little.
- Arena fighters carry the blades their stories describe, and they no
  longer scatter like a pack when a rival falls.
- In dim light the room shows "a figure", and figure is now the word you
  type to aim at one. Remains answer to "remains" as well as "corpse".
- The tutorial counts a step only when you actually do it, and hint no
  longer points at a quest you cannot see.
- offer now quotes exactly what sell will pay, and a merchant who will not
  buy something tells you why.
- A refused move no longer says you moved, and a refused special move
  tells you when its effort was already spent.
- A blocked blow reads as one line, bleeding stops when the wound you were
  told about stops, and a warcry shouted alone no longer calls on allies.
- ASCII mode now converts every symbol the game sends, maps keep shore and
  deep water apart, and tables no longer end in a stray period.
- help death, help list, help combat and the special move help now say
  what the game actually does.
- Room descriptions and idle lines written for noon now hold true at any
  hour.
- Gold amounts show thousands separators, the weather command speaks in
  words, and craft lists name the ingredients you need.
- Screens such as look, set and craft have their blank lines back.
- Naming something that is not there now answers "You can't find that
  here." in any light.
- NPC lines that were cut off mid-sentence now finish.
- Kael on the Ironwind Steppe greets you by the side you chose, more quest
  givers answer when you ask them about a quest, and a deal you already
  made in Ashwick is no longer offered again.
- Every beginner quest in the Pothole Coulee now asks for one thing at a
  time, and its hint names the command to type. Steps count only when the
  action works, and the directions in them are right.
- Dewey's tutorial now teaches room details you can look at, the skills
  and spells commands, your three pools, and the Chrysalis Glow light
  spell. During the practice fight he speaks to you directly.
- The people of the Pothole Coulee carry lanterns, and its practice
  grounds are lit, so you can find them and train at any hour. Practice
  targets and wild game come back much sooner.
- You can follow someone by their light even if you carry none, and you
  can use follow inside a party. There is a new help follow.
- In a party, everyone in the room gets credit for a kill toward their
  quests and their kill tally.
- A portal in the Thornwall temple leads back to the Pothole Coulee.
- The web client's vitals update as they change, a party no longer shows
  you twice, and actions queued at the front now run.

## 2026-10-16: Creatures fight the way their bodies do

- Elementals of water, air, fire, magma, sand, storm and ice now strike
  with their element, in surges, waves and bursts, instead of a generic
  slam.
- Horses kick, rear and trample; slimes and fungal colonies lash, smother
  and engulf, and no longer swing fists they don't have.
- Earth elementals and automatons still slam, with new lines about heavy
  fists and the weight behind them.
- Smoke elementals now rake with claws made of smoke.

## 2026-10-16: Talking items, and quieter housekeeping

- Items that speak now talk in the colour other characters' speech uses, and
  their longer lines wrap to fit your screen.
- When staff move your party, you now see a flash of light carry you away
  instead of a room number.
- Behind the scenes, usage hints, staff output and party and guild notices
  now each have their own place, so they can be coloured or filtered
  separately later. Nothing else looks different today.

## 2026-10-16: Every refusal reads plainly

- Trying something while you craft, cast or salvage now says you're busy and
  points you to `cancel`, the same way for every command.
- Cooldowns on forage, search, track, assess, sneak and shadow no longer
  count rounds at you; they say what you're waiting to do.
- Dozens of refusals that ran past the screen edge, read awkwardly or showed
  internal error text now read plainly, for example locked doors, guild
  treasury limits, the jail fine and a misspelled spell or recipe.
- Removing a cursed item now says so calmly instead of shouting.
- Using or storing near a container no longer names it unless you named it,
  and a refused steal no longer names a creature you can't see.
- Picking a name that isn't allowed no longer shows the server's name rules;
  every name problem now reads as a plain sentence.
- When something goes wrong on the server's side, you're told plainly and the
  problem is logged for the staff.
- Learning a spell from a quest now names the spell, and a stray debug line
  after dropping a grenade is gone.

## 2026-10-15: Commands ask for what they need the same way

- A command typed without what it needs now asks the same way everywhere
  and shows how to finish it, for example `pet <name>`.
- `lock` no longer asks what to unlock.
- Asking or talking to someone who isn't there now says you don't see them.
- Talking to another player points you to `say`.
- Looking at, following, shadowing, stealing from or planting on something
  that isn't there now says you don't see it.

## 2026-10-15: The most common refusals read the same everywhere

- The most common refusals read the same everywhere. When you name
  something you aren't carrying, the game repeats what you typed and points
  you at your inventory.
- Special moves name what you're waiting to do while you recover.
- Targeting a creature you can't see no longer repeats the name you typed.
- Answering a party invitation you don't have now says so plainly.
- Giving something to someone who can't carry any more now says so plainly.
- Special moves with no target now suggest how to pick one.
- Typing `drop gold` with no amount now asks how much instead of guessing.
- Reading a blank item now says there is nothing written on it.
- Giving zero gold now asks how much you meant to give.
- Giving or showing something to someone who isn't there now says you don't
  see them, as every other command does.

## 2026-10-13: One blow, one story

- Combat lines now always show the attacker, the defender and onlookers the
  same moment, from the opening feint to the fumble; some used to describe a
  different blow to each.
- Onlookers now always see who was hit, not just who swung.
- Wraiths and spectres now fight with a chilling touch that pulls the life out
  of you, and their blows read that way.

## 2026-10-12: Fighting blind, and plainer combat words

- `consider` now tells you what a fight would really cost you, from "they
  won't lay a finger on you" to "you have zero chance", and how long each of
  you would need to beat the other. It weighs both of you as you stand right
  now, buffs, wards and enchantments included. Sizing someone up is now a
  skill: Perception and search against their Charisma and rhetoric, so a
  poor read is muddier, and a dark or dazzling room makes it harder. It uses
  your special-move recovery, and it trains search.
- When you can't size someone up clearly, `consider` no longer guesses at
  how long the fight would last.
- Creatures that are crafting or salvaging now stop when they move or try
  to move, just as you do, and anyone watching sees them stop.
- A companion that follows you, gets pushed out of a boss fight, or heads
  home now keeps casting its spell. The spell lands or fizzles as usual
  instead of vanishing.
- While you craft or salvage, the progress line names what you are making
  and tells you in words how far along you are. Enchanting names the item
  you are enchanting.
- Your crafting lines, and what others see while someone crafts, now wrap
  neatly instead of running off the edge of your screen.
- Creatures fighting someone else no longer describe their attacks as aimed
  at you. Their moves now say they strike at their foe. A few greetings that
  spoke to everyone in the room as "you" read correctly now too, including
  Cleric Hadwen's rite.
- Any attack now interrupts crafting or salvaging, not just an ordinary
  swing: a charge, a kick, a spell or a thrown blade all break your
  concentration on the work.

- Tavern Keeper Marek, Innkeeper Thessa and Innkeeper Tolva can no longer
  be attacked, robbed or harmed by spells, like every shopkeeper already.

- Crafting is no longer silent to the room. When you start, finish or
  ruin a piece of work, anyone watching sees it, and anyone who can make
  out only shapes sees a figure at work on something. In the dark, or
  from someone hidden, the craft is heard instead: a hammer ringing, a
  pot bubbling, then quiet. Creatures that craft follow the same rules.
  If someone stops partway, the room sees them set the work aside.

- When someone starts a spell aimed at you, you now read a line of your own
  telling you so.
- A hidden caster starting a spell nearby is heard but not seen: a faint
  murmur or a prickle in the air, with no name and no hint of the target.
  A hidden caster now stays hidden until a harmful spell lands, and a
  hidden target struck by a harmful spell is revealed.
- Onlookers now see a player's spell take shape round by round, as they
  always have for creatures.

- Beasts and other creatures without a voice now snarl, roar and hiss at
  you instead of trading insults, and answer your taunts the same way. A
  wolf's howl now sounds like a howl, with real variety.
- After a kill, a line tells you the remains are there to search, if you
  can see them.
- More variety when you begin a cast, and when a dodge, parry or block
  only partly saves you.
- A creature starting a craft now says what it is making; parry counters
  fit any weapon, not just blades; gossip about the world reads cleanly.

- When you cannot see at all, combat now tells you what you feel and hear:
  a blow landing, something whooshing past, your own swing finding nothing.
  You no longer read lines about watching your foe's stance. With
  infravision you still see shapes and read the fight as before.
- Creatures and players now share the same wording for special moves, so
  a wolf's pounce and a player's pounce read alike and both have more
  variety. What the room sees always matches what happened.
- Combat text uses plainer words: "barely hits" instead of "clips", "stay
  on your feet" instead of "keep your footing", and similar.
- A creature that throttles a spellcaster now tells the room the spell was
  broken, as a player's throttle already did, and you hear it even when you
  cannot see.
- Room and creature descriptions across the world now use plain
  punctuation instead of long dashes, so they read more easily, and a few
  small typos were fixed along the way.
- When you grapple something you cannot make out, your grapple messages
  no longer give away its name, and the party panel no longer shows where
  you are while you stand in total darkness.
- Players using plain ASCII text no longer see two stray garbled
  characters after their status prompt.
- Opening the smugglers' strongbox in The Undertow, or lifting the disc
  from the Reliquary floor, no longer also tells you that you already
  took what you just found. In the waking tutorial, looking at your guide
  before looking around now counts for both steps.
- Turning tips off with `set tips` now also keeps them out of the web
  client's chat panel.
- The rotating tips are corrected and tidied: `shadow` needs rank 3
  skullduggery (so does `help shadow`), you `sleep` to recover rather
  than rest, Veil Sight is a spell, and only a charmed creature turns on
  you when dismissed. Tips about salvage kits and combat stances, which no
  longer exist, are gone, as are repeated tips.

## 2026-10-10: Boiling blood and fair arrests

- Blood Boil now sets your victim's blood boiling instead of poisoning
  them. They read as bleeding, the spell names who cast it, and a death
  from it reads as bleeding out. Purge Affliction and Cleansing Wave still
  cure it. Any wound that bleeds now shows "bleeding" on whoever has it.
- Guards no longer arrest you out of nowhere. When you break the law, one
  guard tells you you're under arrest. Stay put and you are taken. Walk
  away, or log out, and that call lapses: a guard who sees you later will
  tell you again before hauling you off. When you are taken, you hear the
  guard seize you before the cell door clangs shut.
- Master mappers now see NPCs, players and creatures on their `map`, and
  `map wide` fills your screen, as `help map` has always said.
- Players using plain ASCII text see every map symbol as a single letter
  or mark, so maps line up, and arrows, ellipses and other symbols become
  their plain-text forms. `help map` lists each map symbol in both forms.
- `trade` and `tutorial` now appear in the `help` list.

## 2026-10-10: Wards, heals and who cast them

- There are now three wards, and each says what it stops. Conviction Ward
  turns aside physical blows only. The new Conviction Bulwark also blunts
  spells. Chrysalis Cocoon, the strongest, blunts blows, spells and harsh
  words alike. Type `conditions` to see which ward is on you.
- You hold one ward at a time. Casting a different ward replaces the one
  already there, and you are told which gave way. Potions, armor and
  mutations that protect you still add on top of a ward.
- Every healing spell now works over time, and each has its own pace. Mend
  Flesh is gentle and long. Mend Wounds is strong and short. Of the group
  heals, Mend All is light, Communion of Flesh is steady and the longest,
  and Mass Mend is the strongest. Machines mend each other with Arc-Weld
  Repair. You hold one healing spell at a time, as with wards, so a new
  healing spell replaces Vital Surge or Chrysalis Regeneration; salves,
  potions and food still add on top.
- A spell that lays an effect on someone now gives one clear line to each
  person there: the caster, the target and the room each read their own
  line, written for that effect. When the spell is harmful, the target and
  the people watching are told who cast it.
- A poison or bleed that kills now counts as your kill, even if you have
  walked away, logged out or died since you cast it. It counts for
  reputation, crimes and bounties as any other kill would.
- If you use a trigger that watches for "Your Minor Shield dissipates.",
  change it: that line is now "Your Conviction Ward fades." A web client
  trigger on the status "Minor Shield" should now look for the ward's name.
- Your kills count again. Killing a creature had stopped adding to your
  `killstats` and to the achievements that count kills. New kills are
  counted from now on; kills from before the fix cannot be recovered.
- Armor keeps paying off past the point where it used to stop. The first
  layers of protection count in full. Past that, each extra layer helps
  less, up to a limit, and nothing makes you completely immune.
- Very heavy protection now also softens critical hits. Against lighter
  protection a critical hit lands in full, as before.
- The Defenses part of `status` now describes the protection you really
  have, so a heavily armored character may read one step lower than
  before. `consider`, and how creatures size you up, use the same measure.
- Core Discharge, the Core Guardian's blast that hits the whole room, no
  longer kills a player outright from full health, even one with no armor.
  It still hits very hard, and a rare critical blast can still kill, so
  stop it when you can. It no longer harms the Guardian's own helpers, and
  killing a helper no longer makes the Guardian or Warden-Prime abandon its
  post.
- A wild creature's spell that hits the whole room now spares its own kind
  and kin, so it no longer starts a fight with its own pack.
- The Core Guardian now warns you before its discharge. It gathers its
  power for two rounds, and a flashbang or a disruption spell stops it at
  any point in that time. Its Core Drain now gives the same two-round
  warning.
- Warden-Prime has its own, weaker discharge, Warden Discharge, with the
  same two-round warning. It hurts but does not kill a prepared player, so
  you can practise the interrupt before you face the Core Guardian. See
  `help warden-discharge`.

## 2026-10-10: More loose ends

- `get all lookout corpse` now takes from the lookout's corpse, not
  whichever corpse happens to be first.
- `party list` shows a charmed companion once, not twice.
- When a taunt or a retort lands on you, your line now says it struck
  "your" resolve, not "their".
- `consider` on someone you may not fight, such as a shopkeeper or your own
  companion, now says "You can't fight" them instead of giving odds.
- Creatures no longer eat food that has gone bad.
- The help pages for give, show, sell, storage and bank are corrected and
  now cover the bulk forms, such as `sell all <item>` and `storage remove`
  by slot number, which now works as written. New help pages explain the
  companion courting, boundary and ask commands.
- The bandit fighter no longer drops its sword and vest on every kill.
- Halix no longer tries to walk to a hidden, locked room on its rounds.
- Players using plain ASCII text no longer see stray symbols: decorative
  rules and icons are removed, dashes become hyphens, a quest item's star
  shows as `*`, and creatures on the `map` show as `!`.

## 2026-10-10: Loose ends

- Items whose names start with "Gold", such as Gold Wire, can be picked up
  again, from the floor, from a container or from a corpse. `get gold` on
  its own still means the coins.
- A party invite that goes nowhere, because nobody by that name is here or
  you named yourself, no longer leaves you in an empty party that blocks
  `follow`.
- Extra arms and wrists now have the same names everywhere. Your extra arms
  are arm 3 to arm 6, and your wrists are wrist 1 to wrist 6, whether you
  equip, look or check your equipment.
- `help attack` now explains target switching properly: changing targets in
  the middle of a fight takes skill, and a failed switch costs you a round.
- `status` no longer shows a strange "auto-tap-below 0" surrender policy for
  older characters. They now have the usual default.
- Creatures no longer "look a little confused" with stray words after their
  name.
- Torches and lanterns now restock in shops at the rate their worth
  suggests.
- For admins: `room info` works again, `reload items` names the broken
  file and keeps the old items when a file is malformed, `help <admin
  command>` shows that command's help, and `quests all+` is admin-only.

## 2026-10-07: Light, balanced

- City street lamps are now lit when the light fails and put out once the
  day is bright, like a lamplighter working by eye. They burn all night,
  and on a dim winter morning or evening they stay lit, so faces can still
  be read in the street. They go out only once daylight alone lets you
  read a face there, so a clear morning never leaves a street dim for a
  moment. A storm does not light them. Every street lamp,
  and the lantern on Stillwater's North Gate, changes at the same moment.
  On a bright day a street is lit by the sky alone, so a main street at
  noon no longer dazzles. At night the streets are as bright as before.
- Seeing into the next room needs a little less light. A lamplit street at
  night is still not enough by itself, but carry a candle there, or a
  brighter light anywhere, and you can look and scan through an exit.
- Heat sight now works through an exit. When it is too dark to see that
  way, you still sense the warmth of whoever stands in the next room, as
  figures, never by name.
- No place is darker than a sealed cave unless magic makes it so. A cell
  with a window slit at night is now barely lit, not blacker than stone.
  Faint light at dusk, under thick trees or in a swamp reads a little
  brighter than before.
- Rooms whose descriptions speak of light now have it: the glowing fungi
  and fires of the low tunnels, the oil lamps of the Thornwall
  underground, the Champion's Pit, a drowned court's doorway lamps and
  more. Cave mouths, mine entrances and sewer grates let in daylight.
- Moving through dense forest now costs as much effort as wading through
  snow.
- Two weak lights, or two weak sources of heat sight, now add up to a
  little less than before. Strong ones add up as they always did.
- Shop prices now move gently with supply. A cook or smith who has just
  restocked no longer gives food or gear away, and an empty shelf no
  longer sends the price soaring. Buying and selling both feel steadier
  from one visit to the next.

## 2026-10-06: Clearer in the dark

- When the room is too dark for you, `look` now says so: "It is too dark
  to see. You need light, or eyes that do not need it." If you are blinded,
  it still says "You can't see anything!", since light will not help.
- `who` now lists everyone who is online, the same as `online`. To see who
  is in the room with you, use `look`.
- Fighting in light too bright for your eyes now tells you, once per
  fight, that the glare is weakening your attacks and defense. With combat
  messages set to light, you will not see it.
- When a lantern is hooded, or a light or a darkness runs out, the line
  about it now reaches exactly the people who could see just before it
  changed. You no longer read that a light went out if you could not see
  by it, or that a darkness lifted while it still blinded you.
- Someone standing in the dark who uncovers a lantern now appears out of
  the gloom to those who could not see them a moment before.

## 2026-10-06: Gear that strikes back

- The Blackrazor's life drain, the Aegis of Mockery's shockwave, the
  Thornwall Harness's barbs and the Staff of the Hollow Choir's hunger for
  conviction now run on the same system as talking gear. They work
  exactly as before.

## 2026-10-06: Small fixes

- A disarmed weapon now always goes back into your pack, even when your
  pack is full. It used to vanish if you were carrying too much.
- Watching from the dark, you no longer learn who a companion follows out
  of the room: you see "A figure follows a figure."
- Combat lines no longer tack status tags such as "(dead)" or "(friend)"
  onto names.
- Fixed the unarmed critical-hit line that read "Your fists flies wide".

## 2026-10-06: Talking gear

- The Blackrazor and the Aegis of Mockery now speak up when you put them
  on and when you take them off.
- The Aegis now has something to say about a kill too, not only the
  Blackrazor.
- Everyone nearby hears a talking item, even in the dark. Someone who
  cannot see you hears whose item it is as "Someone's".
- A monster carrying a talking item talks too.
- If several talking items share a room, you hear at most one idle remark
  every little while, so the chatter never piles up.

## 2026-10-05: Lights that keep time

- Some lights now keep their own hours. The lantern on the arch at
  Stillwater's North Gate is lit at dusk and snuffed at first light.
- A shopkeeper's oil lantern goes dark while they sleep and is lit again
  when they wake. So is yours, if you sleep with one in hand.
- A Rift Stone in Thornwall's Rift Chamber pulses with a slow, faint
  light.
- A light that is part of a place is fixed there: nobody can take it or
  steal it. Look around and you will see whether it is lit.
- Enchanter Rane in Stillwater sells the sunstone, a light that drinks the
  sun. It glows by day, keeps a faint glow for a while after dusk, and is
  dark through the night.
- When a light you carry dims, or a second light joins it, the message now
  says so instead of blaming your eyes.

## 2026-10-05: Veyra's secrets

- Veyra Coil-Tongue no longer takes commissions. She now sells the secret
  recipes for the nine Pinnacle works.
- Each secret has one price, paid in full when she shares it. The prices
  are lower than the old total.
- You must carry the full price to buy a secret. If you do not, she tells
  you the price and you keep your gold.
- Buy as many secrets as you can afford. She sells each one only once.
- She still deals only with crafters who first show her a masterwork of
  their own making.
- Talk to her to hear which secrets she knows. Ask her about one by name
  to hear its price, for example `ask veyra blackrazor`. Asking never buys
  anything.
- To buy a secret, ask her to teach it: `ask veyra teach blackrazor`.
- The parts of each secret are now part of the secret too. You learn them
  when you buy it, not by experimenting at a bench. Parts you already
  learned stay yours.
- Gold amounts now show a thousands separator, for example 25,000 gold.

## 2026-10-05: Darkness

- A place can now be darker than any cave. A darkness takes light away,
  and it darkens a place for everyone there, whoever brought it.
- A new spell, Chrysalis Pall, gathers dark spores that drink the light.
  It is found, never taught, once your spellcasting is good enough. Use
  `cancel pall` to end it early.
- A pall, or the rare Umbral Lantern, is darkest when it is new. Each time
  you move, it eases to what your own eyes can still use.
- When a darkness arrives, the lights already there keep their strength.
  A light carried in afterwards still helps.
- Infravision sees through darkness to the warmth of living things.
- The Chitin Throne is black while its master lives, and its master can
  see you there. It sometimes drops the Umbral Lantern.
- Creatures now act on any figure they can make out. In dim light a
  creature no longer needs to see your face to come for you.
- A darkness never gives you away when you sneak.
- In the web client, the Game window's border now shows how well you can
  see. Hover over its title to read what the colour means.
- `help darkness` explains it all.

## 2026-10-01: Secondhand shelves

- A general store or jeweller that buys a trinket of some worth from you
  now puts it on a shelf of secondhand goods instead of throwing it away.
  Cheap trinkets are still thrown away.
- `list` shows each shop's secondhand shelf as its own table, below the
  shop's usual goods. Gear you sold to a shop shows there too, so you no
  longer have to guess its name to buy it back.
- Buy from the shelf by the name `list` shows you. When two things share a
  name, `buy 2.trinket` buys the second one listed.
- Fences keep a shelf too: what a fence buys from you goes on its shelf
  like any shop's, stolen goods included once they have cooled.
- A stolen trinket a shop buys while it is still hot waits out of sight in
  its back room until it has cooled, and only then goes on the shelf. A
  shop with a full back room turns away more hot goods for a while.
- Mind the dot when buying: `buy 2.trinket` buys the second trinket
  listed, while `buy 2 trinket` buys two trinkets.
- A shop keeps up to twelve secondhand pieces on show. When it has too
  many, the one that has been on show longest goes.

## 2026-09-30: Lights in the shops, and seven new shops

- Shopkeepers who trade in the street, at a stall, on a quay or by the
  road now carry a lantern. You can make out their goods after dark, so
  they trade at night whenever they are awake.
- Shops inside a building, such as inns, taverns, mills and the Coulee
  smithy, now keep their own lamps lit. They trade at night too. With a
  roof over them they are a little dimmer at midday than before.
- On a bright summer midday a lantern can make an open-air shop glaring,
  and you haggle a little worse there. Come back in the afternoon.
- Seven people who always talked about their wares now sell them. Try
  `list` with the Market Merchant in Thornwall's market square, the
  Traveling Merchant at the Crossing Inn, Whisper at the Listening Post,
  Haral in the North Road common room, Miller Bram at Stillwater's
  watermill, the Fishmonger at New Plymouth's fish market and Aldith the
  Bookseller in Greenford.
- The Market Merchant and the Traveling Merchant now stay at their posts
  instead of wandering off. So do Sly Tam in the Lake & Ladle, the hawker
  in New Plymouth's Outer Market and the smuggler at the Ford, who used to
  drift into the dark and turn customers away.

## 2026-09-30: Shadows that follow

- A creature that shadows someone now follows them from room to room, the
  same way a player does.
- A creature that is sneaking no longer announces itself as it comes and
  goes, just as a sneaking player never has.
- If you are shadowing someone and anyone in the room spots you when you
  arrive, your shadow ends, and you must wait a little before you can
  shadow again.
- The feeling that someone is following close behind you now comes once
  they have arrived, and it depends on the light where you both stand.
- Every step you take while shadowing trains your skullduggery, whether or
  not your quarry senses you.
- A shadow now follows a quarry who flees, or who is moved to the next room
  by other means.
- Starting to shadow a creature is now a real test of your stealth against
  its eyes, as it is against a player's.

## 2026-09-30: A fairer wait for thieves

- After you steal or plant something, you now wait about a minute before
  you can try again, as intended. The wait was about four minutes.
- The wait only starts when you really try. Being turned away no longer
  starts it: when you are not yet skilled enough, when your mark is gone,
  when you cannot steal from someone's companion, or when there is nothing
  to take.
- What a shop pays you now always rounds up to the next gold coin. A shop
  buying something it does not usually stock used to round down.

## 2026-09-30: Voices in the dark

- In a dark room you now hear who is speaking only as well as you can see
  them. If you can make out shapes, a speaker is "a figure". If you see
  nothing, or you have been blinded, a speaker is "someone". You always hear
  the words.
- This is the same for other players, and for creatures and shopkeepers
  speaking aloud.
- A hidden creature that shouts gives itself away, just as you would.
- When a creature shouts in the next room, you now hear what it shouts.
- A rally or a warcry can be heard in the dark, even when you cannot see who
  let it out.
- Emotes are seen, not heard. If you cannot see, you do not see someone's
  emote, and in the gloom you only see "a figure" do it.

## 2026-09-29: Cursed gear and the dark

- Cursed gear now stays put. Putting on armour, a ring, a bracer or a
  light over a cursed piece fails, and taking everything off leaves your
  cursed pieces on unless your magic is strong enough to lift the curse.
- With every ring or wrist slot full, a new ring or bracer replaces the
  first one that is not cursed.
- Weapons and shields skip a hand held by a cursed item and go to the next
  free hand you can use, on every arm you have.
- A creature with extra arms can now take up a shield beside a two handed
  weapon even with every hand full: the shield swaps out the item in its
  last free hand.
- Equipping into a named arm now checks your strength and your reserves
  like any other equip, and an item it knocks off a full pack lands on the
  floor instead of being lost.
- Monsters now follow your rules. In the dark they cannot pick things up
  or craft, and a monster can no longer look at you while you are hidden.
  A busy monster cannot take its gear off, and a monster's cursed gear
  stays on.
- Picking something up by name that turns out to be stashed now refuses an
  item about to explode, the same as asking for it from your stash by name.

## 2026-09-29: Pockets, companions and trinkets

- Companions can no longer be pickpocketed, whoever they belong to.
- A failed pickpocket is caught even if you walk away before it is over.
  The person you tried to rob still cries "Thief!" and remembers you, if
  they saw you at the time.
- Companions and scavenging creatures no longer pick up the trinkets that
  belong to a household.
- Searching in darkness or in blinding glare finds trinkets a little less
  often than searching in good light.

## 2026-09-29: Creatures walk by your rules now

Creatures now tire as they travel, exactly as you do, and stop to rest
when they are spent instead of pressing on forever. A guard walking into
a room can now notice you hiding there, and if you creep into a room
while something is hiding in it, you have a chance to spot it too.
Walking into a door that turns out to be locked no longer tires you out.
Your own pets and companions never give you away, whether you sneak into
a room beside them or try to hide in front of them.

## 2026-09-29: Monsters flee by your rules now

- Monsters now flee by the same rules you do. A monster that turns to run
  takes a moment to break away, and you get that moment to block it. A
  monster knocked off its feet cannot flee until it stands, running tires it
  out, and a cornered one keeps fighting instead of giving up the fight.
- When a pack animal falls, only its packmates already in the fight, and
  able to run, scatter.
- A monster that runs in the middle of a spell loses the spell, as you do.
- Archers pinned in melee now have to flee to get clear, so they can be
  blocked while they try.

## 2026-09-29: Trinkets that come back

If the server ever has to roll your character back to an earlier save, a
trinket you had already sold can turn up in your pack again. It now keeps
its name and still sells, instead of turning into a nameless Curious
Trinket nobody will buy.

Behind the scenes, the game also tidies away its records of trinkets that
no longer exist anywhere in the world.

## 2026-09-28: Healing and shields, whoever casts them

Creatures now heal and shield you and each other by the same rules you
do. A creature's mending spell or shield cast on you always takes hold,
never turned aside the way an attack can be, and a creature can shield
one of your allies too.

Your area heals now reach your whole party's companions, a bonded
companion included, and no longer patch up a stranger's pet. You can
also cast a healing or warding spell on a party member's companion, not
only your own. A shield
cast on your pet now holds, and a cleansing spell now purges poison
from a companion too.

Casting a harmful spell such as a hex on a townsperson is now an
assault, exactly like any other attack.

## 2026-09-28: Spells are attacks, whoever casts them

Casting a harmful spell at a townsperson now counts as attacking them,
exactly as swinging a sword does. Burn, poison or knock down a citizen
in front of witnesses and it is a crime. The city remembers who did it,
and its guards treat you as they would any other brawler.

Creatures now cast damaging spells by the same rules you do. A poison
a creature casts lingers as long as its own skill and focus allow, its
spells break the same fragile effects damage always breaks, and when
one creature casts a harmful spell at another, everyone in the room
sees it happen. Where fighting other players is allowed, poisoning and
knockdown spells now work on them too.

A knockdown spell can now interrupt a foe who is casting a spell of
their own, shattering their focus and collapsing the cast.

A creature slain by your spell is now counted as your kill, for better
and worse, just as one slain by your blade is.

## 2026-09-28: Server secrets stay secret

The public server settings page no longer lists module settings, and no
page, log or admin listing shows a secret setting any more. Security
settings, such as service keys and where they are sent, can no longer be
changed from inside the game; they change only in the config file.

## 2026-09-28: Healing over time trusts the caster from the first cast

A healing spell that mends you gradually now draws on the caster's skill
and focus from the very first cast, not only when it is renewed. This
also applies to creatures: a companion or other creature's own healing
spell over time works the same way, including one such a creature casts
on you.

## 2026-09-28: Everyone drinks by the same rules

Companions and other creatures now drink potions by the same rules as
players. A potion's toxicity builds up in them too, and a creature that
has had too much refuses the next one. A fresh potion, a well aged one or
one brewed by a skilled hand works on them just as it would on you, and a
spoiled one makes them retch. The special potions, from the purges to the
Bloom Wafer and the remaking draughts, now take their full effect on
whoever drinks them.

Healing or harm that works over time now affects creatures too. A healing
potion you hand your companion mends it round by round, and lingering
harm such as a poisonous cloud now wears a creature down as it would you.

## 2026-09-28: Eyes for the dark

Infravision now does what it promises. It sees the warmth of living
things, not light, so it shows you shapes in any darkness it can reach,
from a faint cellar to a cave no lamp has ever touched. The stronger it
is, the less the dark costs you, and at its strongest the dark costs you
nothing at all. It still never shows you a face, and it does nothing
against glare.

Two new spells can be discovered: Night Vision, which sharpens your eyes
for faint light, and Heat Sight, a harder spell that grants infravision.
Both grow stronger with your willpower and spellcasting.

Alchemists can brew a Pitsense Tincture from the heat-pit of a blind cave
hunter. An aged tincture from a skilled hand sees deeper and lasts longer.

The Purging Draught now clears every potion's effect, including several
older potions it used to miss.

## 2026-09-26: Being dazzled has a price

Light now works against you in everything you do by sight, not only in
whether you can see. The worse the light is for your eyes, the more your
aim, your guard and your eye for detail all suffer. This runs both ways:
light so bright it dazzles you costs you as much as light too dim to see
by, and it grows worse the further you are from what your eyes find
comfortable.

Taunting, demoralizing, rallying, giving a war cry and defying someone
all use your voice, not your eyes, so light does not affect them.

Creatures whose eyes are built for the dark, and anyone under a potion
or ability that sharpens their eyes, are dazzled by ordinary daylight
the same way anyone else is dazzled by staring into the sun.

Shops now expect you to see well enough to deal. Try to list, buy or
sell in light too dim to make out faces and the shopkeeper turns you
away. In light too bright for your eyes you can still trade, but being
dazzled makes you a worse haggler. Bargaining now has the same limit
when you buy as when you sell, so a very skilled bargainer saves a
little less when buying.

## 2026-09-26: Carry your own light

Everyone now has a light slot among their equipment. Equip a candle, an
oil lantern, a torch or a hooded lantern there and it lights your way
until you take it off. A candle is enough to make out shapes in the dark.
A lantern or a torch lets you read faces. The torch and the hooded lantern
are new, and the shopkeepers who sell lanterns now stock both.

A plain lantern or torch always burns at full strength. Under open sky
near a summer noon that is too much, and it will dazzle you.

The hooded lantern turns itself down to suit your eyes each time you walk
into a new room, so it does not dazzle you there. Type `hood` to close its
hood and carry it dark, which also makes you harder to spot, and `unhood`
to open it again.

Items can now have details you can look at, highlighted the same way as
the details in a room description. Look at the hooded lantern and you
will see its hood; type `look hood` to read about it.

The Chrysalis Glow spell now shines brighter and lasts longer the stronger
your willpower and your spellcasting are. Like the hooded lantern, it
turns itself down to suit your eyes when you walk into a new room. Type
`cancel glow` to put it out at once, or cast it again for full strength.

New help topics explain how light works: `help light`, `help seasons` and
`help moons`.

## 2026-09-25: Weather dims the sky

The weather now changes how much of the sky's light reaches you. Fog,
cloud, rain and snow dim it a little. Storms, dust storms and blizzards
dim it a lot.

By day you will barely notice: even under a storm, there is light enough
to read faces. At night it matters. Light cloud still leaves a moonlit
night bright enough to make out shapes, but under a storm or a blizzard
most nights go fully dark, and you will want a light.

Weather never dims a lamp, a torch or your own glow, and it never reaches
inside a building.

## 2026-09-25: Your companion, on your own key

This arrives when talking companions are switched on on this server.

On a server where talking companions are switched on, you can now let your
companion think with your OWN model key instead of the server's. Open the
web client, log in, and press "Companion key". You give the address of the
service (OpenAI's is filled in; OpenRouter, or a model running on your own
computer, work too), paste your key and pick a model. Your key stays in
your browser, in a page of its own that the game cannot read, and it is
never sent to our server. You pay your provider for what your companion
says.

By default the key is forgotten when you close the page. Tick "Remember this
key on this device" and choose a passphrase to keep it, locked, for next
time. Please put a spending limit on the key with your provider, and do not
use a work computer.

When someone else talks to your companion while she thinks on your key,
she still hears them, but answers them only with a few set words of her
own, so they cost you nothing. If you would like her to talk with them
properly, paid for from your key within a daily limit, type
`companion-ai strangers on`; `companion-ai strangers off` turns it back.
On the server's key, passers-by can talk with her properly unless you turn
them off. `companion-ai` on its own tells you who is answering for her
right now.

What she says is yours to answer for. If you cannot speak, neither can she.

If your key's service does not answer, she falls back on a few words of her
own for a moment and tells you once, plainly. Nothing breaks.

Two fixes to companions besides:

- Companions answer "i agree" and "i decline" again. For a while a new
  companion could not hear your answer to her first question and went quiet.
- A companion now refuses to harm anyone or anything you could not harm
  yourself: someone else's companion, a creature that takes no part in
  fighting, a fellow member of your party, or another player where fighting
  players is not allowed.

## 2026-09-25: You notice when the light changes

The game now tells you when the light around you changes enough to change
what you can make out. Walk from a lit street into a dark alley and you
will read that you have stepped into darkness. Stand in a back lane as
evening comes and, the next time you act, you will read that dusk has
settled and faces have blurred into shapes. When someone carrying a light
walks away, you will hear about that too.

You only hear about it when it matters: when you go from reading faces to
seeing only shapes, from shapes to nothing, or back again. Walking into a
brighter room tells you nothing extra, since the room description already
does. In a fight, you learn of the change each round. Asleep or blinded,
you are told nothing, and waking up or getting your sight back does not
count as the light changing.

Very bright light can now hurt. A torch held up under the midsummer sun,
or the lamps of a main street at midsummer noon, can make the glare
painful to look into. A covered lantern or the right spell is the better
choice on those days.

## 2026-09-25: Thornwall, Stillwater, Hartcharn and Kilnreach light up

Thornwall, Stillwater, Hartcharn and the Kilnreach Works now get the same
treatment New Plymouth, the Confluence and Greenford already have. Their
main streets, squares, markets and gates keep their lamps burning all
night, so a face is readable there at any hour. That covers Thornwall's
Main Street and Market Square, Stillwater's Lakefront Square and its lake
promenade, and Hartcharn's market street running from gate to gate.

Step off a main way into a lane or a yard after dark, and the lamps stop
following you. You will still see shapes moving nearby, but not who they
are.

Many shops and homes across all four towns are now proper interiors, lit
the way a building should be rather than the way the street outside is
lit.

The cells beneath Thornwall's guard barracks and Stillwater's
constabulary catch only a thin slit of daylight: shapes by day, nothing
at all after dark. Near Stillwater, the old chapel ruin has lost its roof
and stands open to the sky, taking the weather and the night the way any
roofless place does.

## 2026-09-25: The Confluence and Greenford's lamps find their own streets

The Confluence and Greenford now get the same treatment New Plymouth had.
Their main streets, squares and gates keep their lamps burning all night,
so a face is readable there at any hour. In the Confluence, that means
Tri-Cross Square, the Processional Avenue, the Causeway and the Brenn
Bridge. In Greenford, it means the Market Square, the road up from the
river, and the university's gates and its Quadrangle.

Step off a main way into a lane, a court or a yard after dark, and the
lamps stop following you. You will still see shapes moving near you, but
not who they are.

Many shops, halls, the temple and the college rooms in both towns are now
proper interiors, lit the way a building should be rather than the way
the street outside is lit.

Under the Confluence's temple lies an old crypt, dark since long before
the temple itself was raised above it. If you plan to go down there,
bring your own light. Every character starts out knowing how to make
one: cast glow.

## 2026-09-25: New Plymouth's lamps find their own streets

New Plymouth's main streets, squares, markets and gates now stay lit
through the whole night. The Long Market, Dock Street, the Central Square,
the Processional, Lower Common Way, the City Road and the Temple Gate
Plaza all keep their lamps burning, so you can read a face there at any
hour.

Step off one of those main ways into a lane, an alley, a court or a yard
after dark, and the lamps do not follow you. You will still make out
shapes moving nearby, but not who they are.

Many shops, offices, inns and halls that used to shine as bright as the
street outside their door are now proper interiors, lit the way a
building should be rather than the way the street is.

The buried Old Quarter, and the spaces under the docks, are dark except
where a lamp is actually burning. If you plan to go down there, bring
your own light. Every character starts out knowing how to make one: cast
glow.

Roofless ruins are open to the sky and the weather now, including the old
watchtower and shrine at Pothole Coulee. Like any place with no roof,
expect them dark once the sun goes down.

## 2026-09-23: The night now follows the season and the moon

Until now, night fell the same way every day of the year, and moonlight made
no real difference to what you could see outdoors. Both of those are gone.

Nights grow long in the cold months and short in the warm ones, the way real
nights do. Watch the sky rather than the clock. How dark a given night gets
depends on the season as much as the hour.

Moonlight now matters outdoors. Walk open country under a bright, full sky
and you can still find your footing and read the road ahead. Walk the same
ground under a moonless sky and you will see very little, feeling your way
more than seeing it.

Not every place goes dark the same way. Forests and swamps hold onto shadow
that open fields and roads do not, so a moonlit night that feels safe out in
the open can turn truly black under the trees. Caves keep a darkness of their
own kind entirely: most show you nothing at all without a light source of
your own, whatever the sky above them is doing.

Towns are the exception, though not a complete one. Lamps and lit windows
keep the streets passable all night, so you will not be left groping in a
city the way you would be in open country. What that light will not do is
show you a face. After dark you may well see that someone is standing there,
and still not be able to say who they are.

## 2026-09-23: Deep woods, sewers and a spider's lair

Not every stretch of forest lets the same light through. Deep inside the
thickest stands of trees, in the heart of winter, the canopy blocks enough
of even a bright midday sun that you are left picking out shapes rather than
clear detail. Lighter woods, and the brighter half of the year, still let
plenty of light down.

The sewers beneath New Plymouth have gone properly dark. Once you could make
out at least the outline of the passage down there; now you see nothing at
all, day or night.

The web-choked lair deep in the Foldweave has changed as well. Where you
could once make out a face clearly, you will now only catch a shape moving
in the gloom.

## 2026-09-22: Seeing in the dark now has a price

Abilities and potions that let you see in the dark used to have no limit. Strong
enough night sight let you see a pitch dark room as clearly as a lit one. That
is no longer true. Night sight now has a floor of its own: past a certain point
of true darkness, even the strongest night sight shows you nothing at all, the
same as someone with no night sight would see. If you once saw clearly in the
darkest places, you may find yourself blind there now.

The Cat's Eye Draught still works the way its label promises. Drink it and
your eyes catch every bit of dim light and moonlight, revealing things that
would otherwise stay hidden. What it never claimed to do is let you see
through true darkness. In a room with no light at all, you are still
blind, draught or not.

A few creatures living deep in caves do not rely on their eyes at all.
They hunt by sensing warmth, so a totally dark cave hides nothing from
them even while it blinds you completely. This only matters when the room
is actually dark. Every character starts out knowing a spell that lights a
room, and casting it before trouble finds you erases the advantage
entirely. Treat these creatures as a reason to light your way before you
go looking around an unlit cave, not as caves in general growing harder.

## 2026-09-22: Crime in the dark no longer names you

Committing a crime used to work the same whether you did it in broad
daylight or in a pitch black room. Any faction aligned creature nearby
counted as a full witness and could name you afterward, whether it was
blind, asleep, or standing in total darkness.

Not anymore. What a witness can tell on you now depends on what it can
actually see. A creature that gets a clear look at you still names you,
your reputation still drops, and a bounty can still follow, same as
always. A creature that only makes out a shape and some motion raises
the alarm and knows something happened, but it cannot come hunting you
by name, your reputation holds, and no bounty follows. Either way, the
crime itself is still noticed and recorded somewhere.

This makes darkness a genuine tool for getting away with something,
which is the point of the change and not a side effect. Watch what you
are hiding from, though. A great many wild creatures see in the dark
about as well as they see in daylight, so a shadowed forest can be far
riskier for this than a dim back alley. And a sleeping creature, even in
a fully lit room, now notices nothing at all, which was not true before.

## 2026-09-22: Long lines now fit your screen

Until now the server sent every line at whatever length it was written,
and left your client to deal with it. That works fine in most clients and
badly in some, where a long tip or a wordy spell description could break
in the middle of a word.

Narration now folds to your own line width before it reaches you. Combat,
spells, conditions, weather, loot, NPC speech and tips all follow it. Tips
benefit most: most of them were longer than a standard screen.

You control the width. `set linewidth` on its own tells you your current
setting, and `set linewidth 100` changes it. Anything from 40 to 240
works, and it starts at 80.

Some things are deliberately left alone, because folding them would wreck
them: your character sheet, your inventory, shop and item listings, the
map, the message of the day, room descriptions with a map beside them,
and anything your client already wraps for you, like speech.

Two related fixes. Colour no longer drops out partway through a long line
that had highlighted words in it. And lines containing accented letters no
longer fold early, because the server used to count those letters twice.

## 2026-09-22: The message of the day says MESSAGE again

The banner's title was rendering with a letter missing, reading
`M E S A G E` instead of `M E S S A G E`, and picked up a stray full stop
at the end. The tidy-up pass that fixes doubled words in ordinary prose
was reading the spaced-out title as a repeated word and removing one.

That pass no longer touches the banner, and it no longer touches what you
type in global chat either. If you write in lower case, it stays in lower
case, which is already how speaking and emoting behaved.

## 2026-09-22: The last two names the dark forgot to hide

Two more lines named someone you could not make out. When a creature
stopped hiding and stepped out of the shadows, the line announcing it used
their real name even to a watcher who could only sense a shape. And when a
thrown disruptor cut short a creature's spell, the report of it named that
creature to everyone in the room, including anyone who could see nothing
at all.

Both now follow the same rule as the rest of the game: you read a name
only if you could actually tell who it was.

One line that looks like the same problem is not. When a light someone was
carrying goes out, the line about the glow fading still names them, and
that is correct: the light was there, and you saw it by the light it gave.

## 2026-09-21: One fight, one story

Kicking, draining, goring, mauling, raking, pouncing, and throttling in
combat used to describe the same swing inconsistently: you, your target,
and anyone watching could each read a slightly different version of what
just happened. That mismatch is fixed. All three views of these moves now
describe the same event, so a fight reads as one story instead of three
different ones.

Several of these moves also gained new lines, so you may see wording you
have never read before when one of them lands or misses. A missed kick to
the knee reads a little differently too: your target now turns their body
away, rather than you simply failing to find the angle.

## 2026-09-21: Telling shapes apart from nothing at all

If you can sense heat but not see, the dark now reads differently to you
than it does to someone who cannot see at all. Special moves used against
you in an unlit room used to describe your attacker the same way whether
you could make out a shape or nothing whatsoever. Now sensing warmth tells
you a figure is doing it, and true blindness tells you only that something
is. The move itself reads the same as it always did.

This covers the moves creatures use on you in the dark: kicks, bashes,
charges, trips, gores, mauls, rakes, pounces, throttles, hamstrings,
drains, grapples and shots from another room. Taunts and howls follow the
same rule, including the ones you only hear.

One other thing you may notice: the words standing in for a name are now
coloured like the other names in a fight, so a line about someone you
cannot identify no longer reads as plain text in the middle of a
coloured one.

## 2026-09-20: A few more names hidden in the dark

A few places still named someone you could not see, even after the last
fix to fighting in the dark. Those are cleaned up now. The one you will
notice most is grappling: hold someone in the dark, or be held by someone
in the dark, and you no longer read their name as the hold and the escape
attempts play out. Everything else about those lines is unchanged; only
the name is missing when you cannot see who it is.

## 2026-09-20: What you can't see still happens

Fighting somewhere too dark to see, or too dark for anything but heat, now
reads like the fight it is, not only like the dark. You still read
whether a blow lands, misses, or gets turned aside, in the words you
would read in full light. The only thing missing is a name: whoever you
are fighting, and their pet if one joins the swing, is called something
you cannot place instead of being named outright.

Sensing heat is not the same as seeing nothing. A character who can make
out shapes by warmth alone now fights noticeably better in the dark than
one with no sight at all, though still worse than one who can see
clearly. Blindness overrides both: a blinded fighter gets no benefit from
sensing heat, because blindness shuts out sight altogether.

A few combat lines, mainly the ones naming a block, a parry, a dodge, or
an answering counter, now show the fighters' names in colour all the
time, not only when the fight happens in the dark. Nothing else about
those lines has changed.

## 2026-09-20: A narrow escape reads like one

When you dodge, parry or block a blow in melee, the words you read now
match how close the attack actually came. Turn a blow aside by a hair
and it reads like the narrow escape it was. Shut an attack down
completely and it reads as decisive as it should. Before, the same
words could describe two very different outcomes, because they judged
only how well you personally rolled, never how close the attack came
to landing. Every other kind of defence, such as turning aside a
spell or a taunt, already worked this way. Melee now matches it.

## 2026-09-18: Your counter reads like your defence

When a decisive parry, block or dodge earns you a free answer, the
answer now describes what you did. A parry turns the weapon and cuts back
along it. A block drives in from behind the guard. A dodge steps into
the opening. Before, all three read the same. A working you turn aside
with your mind still reads that way. One you dodge or take on a shield
now reads like the dodge or the block. The words you throw back at a
charm or a taunt have been rewritten so they fit either.

## 2026-09-18: Words are answered with words

Shrug off a charm decisively and you now mock the attempt instead of
swinging at it, the same way a taunt thrown back stings the one who threw
it. The retort wounds their nerve, not their body. And like every other
counter, a retort thrown in the dark names nobody you cannot see.

## 2026-09-18: A room-wide working earns no answer

When a working or a sweep reaches everyone in the room, turning it aside
no longer hands each of you a free strike at the one who made it. A
decisive defence still stops it cold. The answering blow is for an attack
aimed at you alone: a swing, a shot from within reach, or a working sent
at you and nobody else.

## 2026-09-18: Mending your companion no longer picks a fight

Healing or shielding your own companion, and mending an ally beast under an
area cast, used to be resolved as if you were attacking it. The companion
could shrug the mending off, a badly cast one could rebound on you, and a
lucky companion could even answer your kindness with a swing. A cast that
harms nobody is now simply received. Two summoning workings were also being
resolved as if the summoner were attacking themselves; they are received the
same way now. Nothing else about spells has changed.

## 2026-09-18: The Core Guardian's drain is a working, not a swing

The Core Guardian's room-wide drain was being treated as a sweep of its
arms, so a raised blade could turn it aside. It is a working of its cold
fire and is now answered the way a bolt of force is: you get out of its way
or you take it on a shield. Nothing else about the fight has changed.

## 2026-09-18: Nothing you can see, again

Every attack in the game now says, in one place, how it is delivered, what
kind of harm it does, and how many it reaches, and every spell now
describes itself the same three ways. The defences that may answer an
attack are read from one table instead of being spelled out in several
places. Not a word of what you read has changed. What changes is that a new
kind of attack, such as a working that shames a whole room, is one line of
data rather than a change in several places. Not a word of what
you read has changed. What changes is that a new kind of attack, such as a
working that shames a whole room, is one line of data rather than a change
in several places.

## 2026-09-17: Still nothing you can see

Every line the game writes is labelled with who it is meant for: the one
acting, the one it happens to, and everyone else in the room. Those labels
had a different name in each part of the game and now share one set of names
everywhere. Not a word of what you read has changed. What changes is that a
line telling you what just happened can no longer go quietly missing. The
game now refuses to start rather than run with a silent gap where one
belongs.

## 2026-09-17: Nothing you can see

The game's messages are built from templates with blanks where the names go,
and different parts of the game had been filling in those blanks in different
ways. They all share one way now. Not a word of what you read has changed.
The point is the next change rather than this one: a correction to a combat
line, a spell description or a grapple message now happens in one place
instead of several, so it reaches every message it should.

## 2026-09-16: Everyone sees the same blow

When a blow lands, the attacker, the defender and everyone watching are now
told about the same moment. Before this, each of them drew their own line, so
one sword stroke could be described three different ways at once, and nobody
in the room quite agreed on what had happened.

Ranged fighting gets the same treatment across two rooms, where the shooter's
room and the target's room each see their own side of the shot.

## 2026-09-16: More ways to describe a blow

Every weapon has gained new combat descriptions, so a long fight repeats
itself less often. Bows, claws, staves, whips, fangs and the rest all read
with a little more variety now, at every level of skill.

The groundwork also went in for a larger change coming soon: the attacker,
the defender and everyone watching will describe the same blow the same way,
instead of each being told about a different moment.

## 2026-09-15: Hints are now tips

The gameplay advice that appears every few minutes is now called a tip, so it
is no longer confused with a quest hint. Turn tips off or on with set tips.
If you had turned hints off, tips stay off for you. The old set hints still
works.

## 2026-09-15: Your progress shines

When a skill or statistic improves, its announcement now appears in warm
gold instead of plain text, so a moment of progress stands out from the rest
of the scroll. The words have not changed. Crafting reads exactly as before.

## 2026-09-15: Recipes you cannot make yet keep their secrets

When a recipe needs more skill than you have, the crafting message no longer
shows the skill it asks for or the skill you have. It now tells you whether
the recipe is just beyond your skill, and a little more practice should do
it, or still well beyond it.

## 2026-09-14: One name for the effects that come and go

The help files, the game's messages and the web client now call every effect
that comes and goes a condition, the same word the conditions list already
used. Before, some places said buff and others said condition for the same
thing. Nothing about these effects plays differently: only the word changed.
For admins, the command that puts one on a character is now setcondition. The
old buff command is gone.

## 2026-09-14: Wounds pile up, and poison never rests

Wounds from beasts and draining creatures now keep bleeding for longer, and
every new wound bleeds on its own, on top of the ones already open. A long
fight against a pack wears you down, and the bleeding goes on after the fight
until your wounds close. The conditions list and your client show how many
wounds are open. Spell poison now burns every moment it lasts rather than now
and then, so over its whole span it does somewhat more harm than before.
While you are still struggling up off the ground, each weapon manages only a
single attack, for you just as it always did for creatures. A few housekeeping
effects no longer show in the conditions list or in your client at all.

## 2026-09-13: Shields hold as long as they should, and afflictions follow you

A ward used to run out long before it should have while you were fighting, and
it fell silent when it faded out of combat. It now lasts its full span and
always tells you when it goes, and tells the room too, not just you. Poison,
bleeding, a shout's fervor and the rest of the effects that come and go now
live in one place with everything else that affects you, so the conditions
list and your client show each of them once, with the time they truly have
left, and a short absence no longer wipes them away. Lingering harm and
healing from a draught, a trap or a venom now land every time they promise,
including the last one, and a wound or a poison speaks up every time it hits,
right through to the end. When poison or blood loss takes you, the world says
so.

## 2026-09-12: Purge a friend, and poison that finally behaves

Purge Affliction cast at a companion used to cleanse you instead of them. It
now purges whoever you name, friend or self. Venom, spore toxin, the toxic
cloud from a thrown flask and the nausea of a spoiled drink now all count as
poison, so the purge spells clear them and a poisoned creature looks
poisoned. An antidote now clears the toxic cloud as well, which it used to
miss. Stone Stomach keeps its promise: while it lasts, poison cannot take hold
in you. It guards you rather than cures you, so a poison already at work is
not undone by it; an antidote or a purge does that. Savant's Infusion costs
more than Essence of Growth now, as the stronger of the two learning tonics.

## 2026-09-12: Seven consumables now do what they say

Some meals, tonics and brews on the shop shelves promised an effect and then
did nothing at all. The meals now mend, restore or steady you as they say they
do, and they last as long as a potion would rather than fading almost at once.
The two learning tonics quicken how fast your skills come along, and the two
mutagenic brews quicken the change working inside you. The catalyst is the
stronger and the longer lasting of that pair, as its price suggests.

## 2026-09-12: Every potion, meal and affliction now says hello and goodbye

Many effects used to arrive and leave without a word. You would drink a
potion, read that you drank it, and then hear nothing about what it did or
when it stopped. Meals, tonics, draughts and most afflictions were the same.
Every one of them now tells you when it takes hold and when it fades, in its
own words. A few housekeeping effects the game uses behind the scenes no
longer show up in your conditions list at all.

## 2026-09-12: Names are only red when they should be

A name shown in red means that creature is fighting you. For a long while,
almost every name in the room was red whether it was fighting you or not,
and a bystander's name was red to everyone. Now a name turns red only for the
player it is actually attacking. Everyone else sees it in its ordinary colour.

Three combat lines were also still naming people you could not see. If you
struck something in the dark that hurt to hit, you were told exactly what it
was; when the thing you were fighting fell or left and another took its place,
you were told its name; and a foe biding its time between blows was named,
weapon and all, as it watched you. All three now say "something" until you
can see, and while you cannot see, a waiting foe is only something out there,
biding its time.

## 2026-09-11: What you cannot see, you cannot name

In the dark, spells and counterattacks used to tell you exactly who was
involved. If someone healed you, struck you with a spell, or turned your blow
into a sweep while you stood blind, you read their name anyway, and so did
everyone else in the room who could not see either. Now a player who cannot
see reads "something", and one whose eyes only catch warmth reads "a figure".

The same goes for aiming. You can no longer cast a spell at someone you cannot
see. In the dark you can still cast on yourself or on the whole room, and if you
can make out shapes, you can aim at whoever you are fighting or at a shape:
`cast heal shape`, `cast heal 2.shape`. A refused cast costs you nothing.

Hiding means something now. A creature slipping through the shadows is not
listed, and you cannot look at it, talk to it, trade with it or attack it by
name until you find it. Veil Sight, the Cat's Eye Draught and a handful of
mutations were always meant to reveal hidden creatures, and they quietly never
did. Now they do. And a successful search drags whatever you found out of
hiding for everyone.

## 2026-09-11: The dark hides more, and quests say who did what

Some things were being described to you that you had no way of seeing. If a
spell or a lingering effect settled over someone while you stood blind, asleep
or in the dark, you were still told how it looked. You are not anymore. The
same goes for the small moments in quests where you watch another adventurer
search a shelf, read a ledger, or pry something loose. And if your eyes only
catch warmth in the dark, you now see a figure rather than a name.

Those quest moments had a stranger problem too: they never said who was doing
them. You could read "unlocks the strongbox and pulls out a leather journal"
with no one attached to it. They now name the person. One of them showed a
stray scrap of code where a name belonged, and that reads properly now as well.

Casting on yourself reads better. Healing or cleansing yourself used to tell you
about it twice, and told everyone nearby that you had cast the spell on
yourself, naming you twice over. Now you get one line and the room gets one.

A creature suffering from a lingering effect now shows it, the way a person
already did.

And the Cat's Eye Draught finally does what its label says. It was meant to let
you see in the dark, and it quietly never did.

## 2026-09-09: Grappling reads as one fight again

If you have ever grappled someone and found their account of it did not match
yours, that was real. The person on top, the person underneath, and everyone
watching were each told about a different exchange. You might read that you
wrenched an underhook and rode them down, while they read that they felt your
snap-down a moment too late, and the room watched you drag them flat. Three
descriptions of three different things, in the same instant.

They were all written to fit together. Nothing was choosing the matching ones.

Now they match. One exchange, described from wherever you happen to be standing.
It shows up most in the close, technical moments, which are exactly the ones
where the mismatch was hardest to ignore.

The same repair reaches the slow grinding rounds of a held position, and the
moments where a grapple tightens or slips.

## 2026-09-09: Creatures learn to insult you properly

When something taunted you, it always did the same thing. It bellowed a
thunderous challenge, over and over, whoever it was and however well the taunt
landed. Meanwhile a person taunting you could sneer, mock, question your
courage, or ridicule you mercilessly, drawing on a whole book of insults.

Creatures now read from that same book. A taunting beast can find any of the
insults a person could, and when one of them really bites, you will hear that it
bit rather than getting the same flat bellow as always.

You also get told properly when you are the one being taunted. Before, a
creature's taunt described itself to the room in detail and told its actual
target almost nothing.

Two smaller repairs came with it. The name of whoever is being taunted now
carries its proper colour, which it had quietly been missing. And in a dark
room, a taunt you cannot see no longer names the person it was aimed at, which
it had been doing even while correctly hiding the taunter.

## 2026-09-09: A taunt now lands as one moment, not three

When you taunted someone, the three people who heard about it were each told a
different story. You might sneer and see your words cut deep, while your target
felt a biting remark, and everyone else watched you question their courage. All
in the same breath. The insults were drawn separately for each onlooker, so they
almost never agreed.

They agree now. One taunt, one moment, described from three points of view.

Fixing that meant tidying the writing behind it, because several of the lines
had drifted out of step with their partners over time. The onlookers' view was
also short of a few endings, so a taunt could land with the room saying nothing
at all. Those are written now, and the room has a fuller set of reactions to
both a taunt that bites and one that falls flat.

## 2026-09-08: The room sees more of what you do

A handful of things you could do in front of other people happened in silence
as far as they were concerned. If you butchered a corpse for materials, anyone
standing with you saw nothing at all, even though they would have seen a beast
do exactly the same thing. Casting a strengthening spell on someone was
invisible in the same way, while a healing spell was not. Swapping an item off
an extra arm slipped the room's notice, though swapping one off any other slot
did not.

All of those now read the way you would expect. If it happens where people can
see it, they see it.

Two more along the same lines. When your voice carries both a rallying cry and
a warcry in one breath, the allies it reaches are now told so, instead of
quietly picking up the benefit and wondering where it came from. And when you
choke the breath out of someone mid spell, the people watching now see the
spell die, rather than only the two of you knowing.

Some smaller repairs while we were in the area. Materials you recover from
salvaging now read as the items they are rather than as internal names. A
rally or a warcry that fades no longer describes itself as yours when somebody
else was the one who shouted. And salvaging a body now says whose body it was,
in words that suit a person rather than an animal.

## 2026-09-08: Fighting in the dark hides more than it used to

If you cannot see who is attacking you, you are no longer told their name.
That was already true when a beast was the one attacking, and now it is true
when a person is. Darkness that hides an attacker hides them from everyone.

The reverse also holds, and it is the bigger change. Watching a fight you
cannot actually see no longer feeds you a running description of it. If you
are in an unlit room without any way to see in the dark, if you are blinded,
or if you are asleep, you will not be told how someone else turned aside a
blow nearby. You will still be told about anything happening to you.


## 2026-09-07: A block or dodge now tells one story, not three

When you blocked, dodged, or parried a blow in melee, the fight text used to
describe the moment three different ways at once. You might read that you
barely blocked the strike, while the attacker saw you brace and stagger
under it, and anyone watching in the room saw something else again. It read
like three separate close calls instead of one.

That is fixed. Whichever way a block, dodge, or parry plays out, everyone
who sees it now reads the same moment. You, the person you defended
against, and anyone standing nearby all get matching descriptions of the
same save.

## 2026-09-07: Ranged weapons ready themselves now

Shooting used to take two commands. You fired, the weapon went empty, and you
typed reload before you could fire again. In a fight that meant half your
attention went on housekeeping, and the worst of it was that reloading and
setting up an ambush drew from the same well. If you reloaded and then tried to
sneak up on something, the ambush you were setting up quietly refused to happen.
It also worked the other way: land a perfect surprise shot and you could not
reload for a while afterward, which is the exact moment you most wanted to.

Fire is now the whole thing. You shoot, your hands find the next round on their
own, and the weapon is ready. One command. If you run dry the game tells you so
rather than leaving you to find out by pulling the trigger on an empty weapon.

Shooting from cover is worth learning. If you are hidden when you fire, the shot
lands far harder, and no timer can take that away from you any more. It gives
your position away when it lands, and you cannot slip out of sight again while
something is fighting you, so it is one good opening per fight rather than
something you can lean on.

Marksman Iden teaches the new way, and will not send you off reciting the old
one. She has also started teaching the part about cover, which nobody was ever
told before.

Old habits still work: shoot does the same thing fire does.

## 2026-09-07: Creatures carry what they were always meant to

Seventeen creatures and people around the world were supposed to leave
something behind when they died, and none of them did. Hunting a pronghorn gave
you no meat to carry home, which mattered a great deal because one of the first
quests you are given asks you to cook exactly that. Bandits died with empty
pockets. Marsh lurkers kept nothing at all. The pack hounds of the coulee never
yielded a pelt.

All of them now carry what they were meant to, and it comes off them reliably
rather than on a lucky roll that mostly did not land. If you gave up on the hunt
because the meat never appeared, go back and try again.

A roe deer was also carrying hare meat, for reasons nobody can explain. It
carries its own now.

## 2026-09-07: Potions ask something of you now

Drinking potion after potion used to cost you nothing worth noticing. Some of
the older brews were free outright, and even the ones that were not took so
much to build up that most people never saw the mechanic at all. Two potions
that shared a name did not even agree with each other about the price.

Every drinkable now has a cost, and the two same-named pairs agree. How much
you can take before it tells on you now depends mostly on alchemy rather than
on being tough. Working with reagents teaches your body to cope with them, so
practising the skill steadily raises what you can handle, and a seasoned brewer
will out-last a hardier character who has never touched a still.

You can also see it building now. There are two new stages below anything that
actually hurts you, so a faint sourness and an unsettled stomach turn up as a
warning long before your hands start shaking. Neither of them costs you a
thing. They show on your status screen and in your prompt, and the toxicity
help page explains the whole thing, which it was not really doing before.

The purging draught finally works. It was supposed to strip your potion
effects and clear the toxicity that came with them, leaving you weakened for a
while. In practice it did none of that. It does now. Both detox drinks can
also be swallowed when you are already in a bad way, which is the only time
anyone reaches for one.

Dying now clears toxicity as well. Death already strips every potion effect
you were carrying, so keeping the price of effects you no longer have was
charging you twice for the same drink.

## 2026-08-31: Spells stop vanishing, and sleep means sleep

Some spells and taunts simply produced no text at all. The effect landed and
health changed, but nobody was told anything, so whole abilities looked like
they were doing nothing. That happened when a piece of writing was missing
behind the scenes, and the gap silenced the line for everyone in the room rather
than only the part that was actually absent. Missing writing now falls back to a
plain description, so you always find out what happened.

Sleeping also means sleeping now. Room chatter, NPC talk, the comings and goings
of people around you, and the running summary of a fight you are not part of no
longer reach you while you are asleep. Anything loud enough to wake you still
wakes you, you are still told when you stir, and a blow that lands on you while
you sleep is still described to you properly.

## 2026-08-31: The pronghorn always gives up its meat now

Delk sends you out to hunt a pronghorn and cook what you kill. The problem was
that most pronghorns did not actually leave any meat behind, so you could make
a clean kill, walk back to the fire, and find you had nothing to cook and no
idea why. The only way through was to go and kill several more and hope.

Every pronghorn now drops its meat. Hunt one, take the meat, cook it. That is
what the quest always said would happen, and now it does.

## 2026-08-31: The dark keeps its secrets now

If you walked into an unlit room and caught something hiding there, the game
told you exactly what it was by name. In the dark. With nothing to see by. You
could learn what was waiting for you without ever laying eyes on it.

Now you only learn what you can actually see. Catch something in a lit room, or
with nightvision, and you get its name as before. Catch it in the dark and you
know only that something is there, which is the interesting half anyway. The
same is true when you spot another player who is sneaking, and when they are
told that someone has noticed them.

Anyone else in the room watching this happen is held to the same rule.

Ordinary crafting has been pulling missing components out of your storage for a
while. Enchanting never did. It would tell you that you were missing something
while a pile of it sat in storage, which was baffling if you had just watched a
normal recipe help itself.

Enchanting now draws from storage exactly the way crafting does, and the recipe
list tells you the truth about what you can make.

## 2026-08-31: Walking Chrysalis actually works now

The mutation promises you carry the whole craft inside you and can make
anything, anywhere. In practice it did almost nothing. The game would let you
start the craft away from a bench, but the recipe list still showed everything
as locked, the status column still told you that you needed a forge, enchanting
refused outright, and your storage would not hand over components unless you
were standing at the station. Four different things said no, so the one that
said yes was invisible.

All of them agree now. With Walking Chrysalis you can craft, enchant, and draw
components from storage anywhere at all, and the recipe list says so.

## 2026-08-31: Boss abilities are no longer learnable

A few abilities belong to specific monsters and were never meant to be learned
by anyone else. The Core Guardian's draining recharge was one of them. Its own
description said as much, but nothing actually stopped a caster from picking it
up while studying, and at least one did.

Three of these are now properly off limits. Monsters still learn and use them
as they always have. If you already know one, it stays in your book for now and
does nothing useful when cast, since the effect was only ever wired up for the
creature that owns it.

## 2026-08-30: Every hand you have now defends you

If you have grown extra arms, they were not helping you defend. A shield
strapped to a third arm did nothing at all, and a weapon held in one could
never parry. Worse, whatever you held in your FRONT hand decided everything:
fight with claws and your shield was ignored no matter where you carried it,
and hold two weapons and your shield was ignored as well.

Your defences now come from what each hand is actually holding. Every hand with
a weapon in it can parry, and a shield protects you wherever you carry it. If
you paid the price for extra arms, they now do the thing they always looked
like they should.

One related change for everyone, arms or not: fighting with fists or claws
while carrying a shield now lets you block with it. You still cannot parry with
claws, because there is nothing there to turn a blade with. Fighting with two
empty hands is unchanged.

## 2026-08-30: Grappling tells you the truth about why it failed

Every failed grapple gave the same answer: your hands passed right through the
target. That is a fine description of reaching for a ghost. It was nonsense for
the Arena Champion, which refuses grapples because it is far too solid and
heavy to move, which is the opposite problem. You now get told that you took
hold and could not budge it.

Two other cases were being described wrongly too. If your own body is the
reason you cannot grapple, because you have no arms to seize with or your kind
simply does not work that way, the game now says so plainly instead of blaming
the creature in front of you.

## 2026-08-30: Queued trigger actions now actually queue

Setting a trigger to queue an action was not pacing anything unless the action
was a spell or one of the special combat moves. For everything else, a queue of
five actions fired all five at once, which looks exactly like no queue at all.
The queue now releases one action per round, whatever the action is, so putting
something at the back of the queue means it waits its turn.

## 2026-08-30: Queued trigger actions no longer get stuck forever

If you set a trigger to queue an action, the web client asks the server whether
that action can run right now and waits for the answer before releasing the next
one. If that answer ever went missing, the client waited for it forever. Queued
actions piled up in the Triggers panel and none of them ever fired again, for
the rest of the session, with no way out except pressing Clear.

The client now gives up waiting after a few seconds and tries again, and the
server is stricter about always answering. A queue that gets stuck now
un-sticks itself.

## 2026-08-30: Your companion stops announcing itself twice

When a companion joined a fight, the line saying so printed twice. Two separate
systems both tell a companion to help, one of them a beat earlier than the
other, and while the game was correctly ignoring the second order, it was still
announcing it. The order was harmless. The echo was not, because it made every
fight your companion joined look like it had stuttered.

The same echo could come from any creature told to attack something it was
already fighting, so wild animals squabbling with each other were doing it too.
It is quiet now, and a fight only announces itself when it actually begins.

## 2026-08-30: Outmatched fights are less of a slaughter, both ways

When one fighter badly outclassed another, almost every swing was landing, and
far too many of those swings were landing as devastating blows that armour did
nothing to stop. A veteran walking into a beginner zone was flattening things
instantly, and a powerful monster meeting an unprepared player was doing the
same thing in reverse. Neither fight was interesting to be in.

Skill still decides fights. It just no longer decides them on the first swing.
A big advantage now shows up as landing more often and hurting more, rather than
as an unbroken run of critical hits. Armour matters again in those fights,
because it only gets skipped on a genuine critical, and genuine criticals are
now rare enough to feel like something happened.

Alongside that, monsters that specialise (the brawlers and the spellcasters)
spread their talents a little more evenly. A spellcaster was previously so
single minded that it could barely get out of the way of a punch, which made
some of them oddly easy to hit and others oddly hard, with no relation to how
dangerous they were meant to be. They keep their specialities and still lean
hard into them. They are simply no longer helpless outside them.

You will notice this most in the harder zones, where the gaps between you and
what lives there are widest. Monsters already wandering the world keep the
talents they were born with until they are replaced.

## 2026-08-30: A brand new character who dies now comes back

If you made a fresh character with the character command and then died during
that same session, you stayed down. No respawn, no way back, until you logged
out and in again. The game was failing to connect the new character to your
account until your next login, and the part that brings you back to life was
quietly deciding you were not a player at all.

This was old, it was easy to hit, and it was worst for exactly the people least
able to work around it. Sorry. A new character is connected to your account the
moment you make one now.

The same gap could also stop you grappling for that first session. That is
fixed with it.

## 2026-08-30: Put something on the ground and it stays there

Knock an enemy down and stand over it, and it will struggle to get back up.
Until now anything you floored simply rose again on its next breath, however
hard you were pressing it. Holding a downed opponent down is a real advantage
for the first time.

The same rule applies to you, and to your companions. Whoever is on the ground
contests the scramble to their feet against whoever is standing over them, so a
stronger opponent keeps you there longer. Nobody is held forever, and the stand
command still works whenever you ask it, at the usual cost. If you are down and
want out now, stand is the answer.

Fighting your way back up also teaches you something about the struggle, win or
lose, which it never did before.

In practice you will meet this most often from the winning side, because very
little out there can knock you off your feet to begin with. We know. That is a
gap in the world rather than in the rules, and it is on the list.

## 2026-08-30: Companions stop waiting their turn

When something new attacks your companion, it answers straight away instead of
waiting for the fight to come back around to it. You will notice this most when
a second enemy joins a fight already in progress.

## 2026-08-30: The help pages point where they say they point

Several help pages offered to send you somewhere that did not exist. Asking for
one of those topics gave you an error instead of an answer. Every cross
reference in help now leads somewhere real.

The help list itself was showing a duplicate heading for shops, with a single
lonely entry stranded under it, and bury and trash had wandered away from the
sections they belong in. All tidied.

A few pages also quoted exact figures at you. Those are gone, described in
plain words instead, which is how the rest of the game talks about them.

## 2026-08-29: You can run away again

Fleeing was refusing to work. If anything pulled your attention onto a new
foe, and in a busy fight something usually does, the game would tell you it
was not the moment to break away, and it would keep telling you that for as
long as the fight lasted. Running was the one thing you could not do. That is
fixed. You can always try to run.

Being knocked off your feet still stops you from fleeing, which is intended,
but the game used to say the same unhelpful thing there too. Now it tells you
plainly to get up first.

Our apologies. This one was ours, it was recent, and it went out because every
practice fight in testing ended too quickly for anyone to notice.

## 2026-08-29: Quieter plumbing behind your fights

Two small corrections you may notice. Breaking away from a fight now always
costs you what it should, where one rare path let it go free. And an NPC part
way through a spell is treated as busy casting rather than as a fighter with
nobody to fight, which is what it always was.

Everything else here is groundwork you cannot see. The game used to track
who you were fighting, whether you were fleeing, whether you were casting,
and whether your ambush was still coming, all in one place that knew about
none of them properly. Each of those now lives with the part of the game
that actually understands it.
## 2026-08-29: An ambush that trips over itself still reads as an ambush

Rarely, an opening strike from hiding goes wrong for both fighters at once and
the two of you end up on the floor together. That moment was being reported as
an ordinary stumble rather than as the ambush it was, so players running with
reduced combat detail saw no sign the surprise attack had happened at all.

It is reported as the opening strike now. The line itself is unchanged, and it
still only lands on the one swing that carried the ambush.

## 2026-08-29: Groundwork, with nothing to see

Internal only. Every part of the game that needed to know whether you were
fighting, or who you were fighting, used to ask that question in its own way.
They all ask the same way now.

Nothing about combat changes. No number moved, no rule changed, no message
reads differently. This is a step toward retiring some very old plumbing, and
it was done deliberately so that the step itself is invisible.

## 2026-08-29: Fights start only when they are allowed to

The rules about who can be drawn into a fight are now actually enforced.

The game has always had a list of reasons a fight should not start: the target
is already dead, one of you is not a fighter, someone just respawned and is
still protected. Those rules were written down but never consulted, so a fight
could begin anyway and then behave oddly, because half the game thought it had
started and half did not.

They are consulted now. In almost every case you will notice nothing, because
the situations they cover are ones the game already refused for other reasons.

Two related changes come with it. Switching targets while you are still winding
up a blow now works, where before it quietly did nothing until the blow landed.
And fleeing is now a commitment: you cannot be dragged back into a fight you are
running from, though a failed escape still puts you back in it.

One villager in Ashwick was mistakenly marked as a valid target despite being a
crafter and no fighter. She is not any more.

## 2026-08-29: Switching targets now sticks

Change who you are fighting and the game now agrees with you about it.

Until now, switching targets updated the fight itself but not the part of the
game that answers the question "who am I fighting?". Your prompt would keep
naming the previous enemy, and showing that enemy's health, even though your
blows were landing on the new one. Anything else that asked the same question
got the same stale answer, which included creatures deciding whether they were
already fighting you, and companions choosing who to help.

Taunts were affected too, and they are the most common way a fight changes
target, so this was easiest to notice in a group.

Nothing about how quickly you switch has changed. There is still a moment of
repositioning when you turn on someone new, exactly as before.

## 2026-08-29: The rest of the targeting groundwork

The second half of the change described below. Every remaining place in the
game that decides who a fight is aimed at now goes through the same one route,
rather than most of them going through it and a long tail going their own way.

As before, nothing here is meant to be visible while you play. Creatures should
choose the same targets, taunts should hold the same way, companions should
fight the same things, and fleeing, arrest, charm and summoning should all
behave exactly as they did. The value is that a future change to any of it now
happens in one place instead of many, and the game now refuses to build if
anyone adds a new route around it.

If you do notice a creature attacking someone unexpected, or a taunt failing to
hold, please report it. That would be a bug rather than an intended tweak.

## 2026-08-29: Groundwork under how fights find their target

Nothing in this change is meant to be visible while you play, and that is the
point of mentioning it at all.

How the game decides who you are fighting, and who a creature has decided to
fight, had grown into several separate pieces of machinery that had to be kept
in step by hand. Taunts, ambushes, spell casting, a predator sizing up the
weakest thing in the room, and a thief picking a mark without starting a brawl
all took slightly different routes to the same place. When those routes drift
apart, the symptoms are the kind that are painful to track down: a taunt that
quietly fails to hold, or a creature that forgets what it was aiming at.

They now share one route. Behaviour should be identical in every case, and the
work is covered by checks that fail loudly if any path wanders off on its own
again. If you notice any change in who a creature attacks, or in a taunt not
holding the way it used to, that is a bug worth reporting rather than a
deliberate adjustment.

## 2026-08-29: What a hard spell is worth

A spell's difficulty now decides whether you can learn it, rather than how
quickly casting it trains you. Practising a demanding spell no longer teaches
you faster than practising a simple one. Earning your way to it is the reward.

The rule for learning new spells is now the one crafting has always used: you
cannot discover a spell you are not skilled enough to have earned. Until now
that was judged by how long and involved the casting was, which is a different
question, and it went wrong in both directions. Two of the harshest spells in
the game were short to cast and could turn up for someone who had barely begun,
while Charm was long enough that nobody could ever have found it at all. Both
are fixed. Charm is now learnable by a dedicated manifestation practitioner.

When you do discover something, easier spells and recipes surface a little more
readily than punishing ones. The effect is mild on purpose. Your skill is still
what decides what is within reach.

Recipes work the same way, and their side of this is unchanged in practice: the
skill a recipe asks for has always governed what you could learn.

## 2026-08-29: Looking carefully and finding nothing

Searching a room that has someone hidden in it now teaches you something whether
or not you actually spot them, fully when you do and partly when you do not.
Before, only a successful spot counted, so the near misses that make up most of
searching were worth nothing at all. Looking carefully and finding nothing is
still looking carefully. This brings the last stray corner of stealth and
searching in line with how everything else already paid out.

## 2026-08-29: Skill decides more, and luck decides less

A batch of things that were settled by a fixed number now get resolved properly,
the way combat already was. The short version is that being good at something
matters more, and being unlucky matters less at the bottom and more at the top.

Searching, tracking and foraging used to compare your roll against a fixed
target. Now the target pushes back. If you were hopeless at something you are no
longer nearly hopeless, and if you were near-certain you are no longer quite
certain. A weak searcher who almost never found anything will start finding
things. A very skilled one will miss occasionally. Nothing about your character
changed; what changed is that these now behave like every other contest.

Hiding from someone who is searching for you finally works. Until now a searcher
rolled against a fixed number that never once looked at how well you were
hidden, so practising stealth did nothing against them, even though it worked
perfectly well against someone walking into the room. Those two are now the same
thing. If you have put real work into moving unseen, a searcher will usually
walk past you.

Tracking splits into the two things it always was. Reading the trail in a room
is a question about the room, and is treated like searching. Following a
specific creature is now a contest against that creature, so something careful
is genuinely harder to follow than something careless. Before, the quarry had no
say in it at all.

Crafting has a real difficulty for the first time. It used to be a flat chance
based only on how your skill compared to the recipe. Now your aptitude counts
too, and so do the materials you are working with. A smith's strength, an
alchemist's eye and a tailor's hands each drive their own craft. A recipe made
from rarer stuff asks a little more of you, and a recipe made from common stuff
asks a little less. Working at a recipe's stated minimum is still roughly a coin
flip, and advanced recipes take considerably more practice than simple ones
before they become routine.

Taking something apart is now as hard as making it was. A masterwork item
resists being unmade; a simple one gives up its materials easily. Salvage is
kinder than it used to be for anyone still learning, and lands about where it
did for those who have mastered it.

When a recipe can take several kinds of the same material, the cheapest is used
first. So if you want a particular flask used for a potion, carry that one.

## 2026-08-28: How fast you swing, and how fast unarmed fighting improves

Two loose ends from yesterday's change, where each hand started fighting at its
own skill.

Your empty hand was still throwing punches at the SPEED your weapon skill
allowed. So a swordsman with an untrained off hand threw quick, frequent
punches on the strength of their sword training. That is fixed the same way the
rest of it was: how often a hand strikes now follows how well you fight with
what is in it.

Most fighters will not notice. A well trained swordsman was already swinging as
fast as anyone can, so nothing changes for them. The people this reaches are
brawlers who carry a weapon and punch with the other hand, and for them it is a
clear gain, in some cases twice the punches they were getting.

Unarmed fighting also improves more slowly than it did. This is not a
punishment. When we worked out how fast each skill should improve, we measured
unarmed fighting on someone holding a weapon, which is not how anyone who cares
about it actually fights. Someone who fights with both hands free throws far
more strikes per fight and defends every round with the same skill, so unarmed
was improving much faster than intended. Its pace is now set from how a real
bare-handed fighter fights. Fighting with both hands empty is still the fastest
way to train it. Reflexes improve slightly more slowly for the same reason.

## 2026-08-27: Your fists fight at your own skill with them

If you held a weapon in one hand and nothing in the other, the empty hand was
quietly borrowing the weapon's training. A swordsman's punch landed as often,
and hit as hard, as their sword skill said it should, no matter how little they
had ever practised fighting bare-handed.

Each hand now fights at its own skill. If you are a fine swordsman and a poor
brawler, your punches will land less often than they used to and hurt less when
they do. If you are the other way about, and some of you are, your punches just
got better. Bows and unarmed strikes are sorted the same way.

This is a correction rather than a change of direction. Nothing was rebalanced
to make your fists weaker; they were being scored as something they were not.
If you fight with a free hand a lot, it is worth putting some real practice into
fighting unarmed.

## 2026-08-26: Learning from what goes wrong

Until now most skills only improved when you succeeded. A forage that turned
up nothing, a craft that came out wrong, a special move that missed, a search
that found nothing: none of them taught you anything at all. That has changed.
Failing at something now teaches you a little. Succeeding still teaches you
more, so there is never a reason to fail on purpose, but an honest attempt is
no longer wasted effort.

There is one limit worth knowing. You have to have actually tried yourself
against something. Searching a bare room where nothing is hidden still teaches
you nothing, because there was nothing there to test yourself against.

Searching also tells you when it comes up empty now, instead of going quiet on
you. It says the same thing whether the room was bare or whether something was
there and you walked past it, and that is deliberate. If the two read
differently you could stand in a room and learn there was something hidden in it
without ever finding it.

Fighting teaches at a steadier pace now. A round used to reward you once for
every weapon you swung and once for every way you defended yourself, which
quietly meant that how you armed yourself mattered more to how fast you
learned than how hard you fought. A round now teaches you once for attacking
and once for defending, and each goes to whichever skill you did best with
that round. Defending teaches you whether or not you turned the blow aside.

One result is that fighting with a weapon in one hand and nothing in the
other no longer trains you faster than any other way of arming yourself. It
was the quickest way to improve for a long time, without ever looking like
one. Everything now learns at much the same pace, and what changes is which
skill gets the credit.

Strength has moved to where it belongs. It no longer improves simply from
swinging a weapon. It improves from grappling, from bearing a shield against
blows, and from working your way back up after hard exertion has drained you.

Spellcasters get something back as well. Being struck while holding a spell
together now teaches you even when the spell slips away from you, where
before only keeping hold of it counted for anything.

Because so many of these change how often you learn, the difficulty of
improving every skill and stat has been re-worked to match. The intent is
that a determined effort at any one of them gets you along at roughly the
same rate as before. Some will not be quite right yet. Tell us which ones
feel wrong and we will tune them.

## 2026-08-25: Striking from hiding, remade

Attacking out of hiding used to be a sure thing. It is not one any more, and
a good deal else has changed along with it.

Your ambush is one blow, not a whole round of them. Anything else you swing
that round is ordinary fighting. That one blow is called out in the combat
text, so you can see which it was instead of reading several identical lines,
and it is spent whether it lands or not. You get one attempt.

The target now gets to answer. A ready defender may dodge, parry or block
your opening strike, just as with any other attack, and the game names what
they did. If they turn it aside, something still gets through, but less than
an ordinary blow would have done. If it lands cleanly it strikes as a
critical hit, and it bites deeper the better your skullduggery, so a skilled
thief opens a fight far harder than a beginner does. That outcome is new, so
it needed its own words.

You are seen the moment you strike. Hitting or missing makes no difference,
and a shot from cover at something in your own room gives you away the same
way. There is no fighting on from the shadows. A shot from cover tells you so
in plain words. A blow you close in with is marked in the combat text as the
surprise it was, so either way you can see that your cover is spent.

An ambush spends your shared special move recovery, the one bash, trip and
kick all draw on. If it has not come back you have no ambush ready and your
attack goes in as an ordinary one. You are told so now whether you closed in
with a weapon or fired from cover, and you are told when the attempt cost you
your cover for nothing, because striking from hiding gives your position away
whether the ambush was ready or not. Archers should read that twice, since
reloading draws on the same recovery, so loading and then hiding often leaves
you with nothing ready.

Ranged weapons have come down onto the same scale as everything else you can
carry. Bows, crossbows, slings and firearms all strike for a good deal less
per shot than they used to. This reaches weapons you already own, in your
hands, your pack and your bank alike, so a bow you have carried for weeks
will feel different the next time you draw it.

They are paid back somewhere better. A ranged weapon is far more dangerous
when nothing in the room is attacking you, and much weaker when something is,
because you cannot steady an aimed shot while you are fending someone off. An
archer who keeps a companion or a party member between themselves and the
enemy, or who puts a room between them, now shoots harder than before. An
archer standing in the middle of it does not. The game says this once, the
first time it happens in a fight, rather than never or every round.

All of it is written down as well. Type help ambush. It covers setting one
up, what a defender can do about it, why reloading and then hiding so often
leaves you with nothing ready, why a shot into the next room is not an ambush
at all, and why an archer wants to be left alone. Typing help surprise, help
backstab or help sneak attack will find it too, and help hide now answers
instead of shrugging.

## 2026-08-24: Spell help describes spells instead of measuring them

Looking up a spell used to hand you three bare numbers for how long it takes to
cast, what it costs, and how long you wait afterwards. One of them read as a
placeholder rather than an answer.

They now tell you what they mean. A spell takes a moment or is very long to
cast, costs anything from trivial to demanding, and leaves you either instant
or lengthy in recovery. The words match the ones the spell list already used,
so the two agree with each other now.

## 2026-08-24: Charm is a gamble now, not a purchase

Bending a creature to your will used to be permanent, which made it a
straightforward trade: pay the conviction, keep the creature. It is not that
any more.

The hold now ends. How long you keep it depends on how completely you won the
contest of wills, and nothing tells you how long that is. A creature you barely
overpowered can turn on you almost at once, sometimes before the fight you
charmed it for is finished. One you dominated outright will stay with you far
longer. You will not know which you have until it stops.

Catch something asleep and you will hold it longest.

When the hold breaks and you are standing beside it, it comes for you. If you
are somewhere else it simply goes back to being what it was, and the conviction
you spent holding it returns to you either way.

This cuts both ways with everything you invest in one. A charmed creature keeps
the gear you hand it and grows stronger fighting at your side, so the more you
put into it, the worse the moment it remembers itself.

Size is no protection against you and no comfort either. A stubborn mind is
what resists; a big one is simply worse news later. A creature already fighting
is harder to reach, and one already fighting you is hardest of all.

Letting one go is not a peaceful parting. Dismiss a charmed creature while you
are standing next to it and it turns on you at once, so free a slot before you
need one rather than in the middle of a fight.

As before, logging out destroys anything you have charmed along with whatever
it was carrying. Take back anything you lent it before you go.

Two smaller things. Charm now refuses to target other players, which the help
file always claimed it did and which nothing actually enforced. And when any
companion dies, the conviction it was holding now visibly returns to you rather
than appearing stuck until something else happened.

## 2026-08-24: How you improve, written down at last

Type help progression. There is now a proper explanation of how characters
get better, which the game has never actually spelled out anywhere.

The short version: there are no levels and no experience points. Every time
you use an attribute or a skill, you get one chance to improve it. Most of
those chances come to nothing. The further something has already come, the
rarer the chance becomes, and that is the entire difficulty curve.

Two things that do not matter, and never did in the way players assumed.
How many times you have done something does not make the next attempt teach
you less. And gear that raises an attribute does not make that attribute
harder to train.

## 2026-08-24: Long-serving companions have gone as far as they go

Companions improve the same way you do, but only up to a point. Any
companion that has already come a very long way has now reached that point
and will not grow further.

If you have had a companion at your side for a long time, this most likely
means it. Nothing has been taken away from it. It keeps every bit of what it
earned and fights exactly as well as it did yesterday. It has simply arrived
at the end of its road, which is a thing that was always true of companions
and is only now visible.

Anything you bind from here on grows normally, and has a long way to travel
before it gets anywhere near that limit.

## 2026-08-24: Better eyes on how characters grow

Nothing in the game itself changed here. This is housekeeping on the tools we
use to watch whether growth feels fair.

The view we read to answer questions like "is anyone stuck?" had fallen behind
the game. It was still describing the older rules, where how hard something was
to improve depended on how many times you had done it. That has not been true
for a while now, so the view could agree that everything looked healthy while
something was quietly going wrong. It now reads the same numbers the game
itself uses, so what we see is what you are actually playing.

It also gained a warning for the worst case, where a skill or an attribute
becomes so slow to improve that it can no longer improve at all. That fault was
found and fixed earlier in this run of work. The warning is there so it cannot
come back without us noticing.

One older mistake is fixed along the way. Characters who were not logged in
were being read as having no attributes at all, which made a whole section of
that view useless for anyone offline.

## 2026-08-22: An hour spent on any craft should be worth about an hour

How quickly a skill or an attribute improves has been rebalanced around time
spent rather than times used. A swing of a sword and an afternoon at a forge
were counted the same way before, so activities that happen many times a minute
raced ahead of ones that happen a few times an hour. Now an hour of concerted
effort on any path should move you a comparable distance.

Weapon work, spellcraft, oratory, archery and the summoning arts all improve
noticeably faster than they did. Crafting, haggling and salvage improve more
slowly per piece of work, because you get far more chances at them in an hour
than the old numbers assumed.

Sizing up a creature or peering at something no longer sharpens your senses on
its own. It had become the quickest way to train perception by a wide margin,
and it asked nothing of you. Spotting someone or something hidden as you enter a
room now teaches you instead, which is the same instinct actually being tested.

Haggling now rewards the bargain rather than the pile. Selling a stack of forty
identical pelts counts as one piece of trading practice, not forty.

Toughness is now built by being hit. Before, the only ways to harden your body
were to run yourself down to the edge of death or to be struck by a telling
blow, both of which meant risking dying to make progress. Taking a solid hit
now toughens you on its own. A glancing blow you mostly turned aside will not
do it, and neither will standing somewhere nothing can really hurt you, so it
rewards real fights rather than patience.

Wearing yourself out still hardens you too, and rather more readily than
before, so the old road of marching under a heavy load is still worth walking.
It is simply no longer the only one.

Conjured allies keep their own rhythm. Calling up an elemental or a swarm now
takes considerably longer between summonings, so it sits closer to the pace of
raising the dead, which has always had to wait on a body. Charming a creature is
unchanged, and so is raising one.


## 2026-08-22: Difficulty follows what you have built, not what you have done

How hard something is to improve now depends on how far you have already taken
it, rather than on how many times you have used it. Practising a lot no longer
makes the next step harder by itself.

This fixes something that felt unfair and was. If you leaned on one strength for
a long time, it grew more and more reluctant to improve, while a strength you
had barely touched stayed easy. The two are now judged the same way: by what you
have actually gained.

Equipment no longer works against you either. Wearing gear that raises an
attribute used to make that same attribute harder to train, so your best kit
quietly slowed the growth it was helping. It does not any more.

Creatures are judged the same way you are. A large beast is no longer harder to
teach than a small one simply for being written large, and the biggest creatures
in the world, which previously could not improve at all, now can. Creatures that
live a long time and fight constantly can grow further than they used to, which
matters most for a companion you keep at your side. A creature that dies goes
back to what it was.

## 2026-08-22: Practice always counts for something

If you had drilled an ability far enough, it could quietly stop improving
altogether. Not slowly. Not almost never. It simply could not improve again,
no matter how long you kept at it, and there was no way to tell from inside
the game that it had happened. Two of the attributes on one long-serving
character were in that state.

Improvement now always remains possible. Something you have practised for a
very long time still improves very slowly, which is the intent, but the door
never closes. If one of your strongest attributes has felt stuck for a long
while, it was, and it is not any more.

Resting to recover no longer counts a pool you cannot actually refill. If part
of your health, stamina or conviction is held in reserve by your gear or by a
companion, sitting at the top of what you can reach now counts as being full
rather than as being hurt.

## 2026-08-22: Reading the dead

Studying remains tells you more than it used to. Assessing a fallen person
now weighs the whole of who they were rather than only what they had trained
in life, so the essence you sense reads closer to the person you knew. What
you learn from a fallen creature is unchanged.

Assessing a person's remains no longer lists forms of undead they could
sustain. It never could raise them, and saying otherwise only led you into
casting a summons that had to refuse. It now says plainly that the dead of
your own kind lie beyond that craft.

Under the surface, every creature in the world had the way its strength is
written down rebuilt. Nothing about any of them changed: every creature hits,
soaks, and falls exactly as it did before. The change clears the way for work
on how skills and attributes grow.

## 2026-08-21: Holding a spell is a skill

Keeping a spell together while someone hits you is now a real contest, and
your spellcasting training is half of it. A practiced caster holds through
pain that would shatter a novice. Small scrapes no longer threaten your
casting at all. Being wrestled to the ground is still the surest way to
stop a caster, and a beast at your throat now tests your training against
its grip instead of rolling plain luck.

Knocking someone down now has to beat them. A trip or bash measures your
skill against their footwork, so clumsy attackers cannot floor a master by
luck alone, and some moves that almost never took anyone down now can.
Getting back up for free is a contest against whoever is standing over
you. Standing by command still works as it always has: you spend the
effort, you get up. If nobody is on you, you simply rise.

## 2026-08-21: A critical hit now means it

Combat text no longer calls an ordinary hit critical. Before, a solidly
above-average swing could borrow the wording of a critical strike without
being one, so fights read as a stream of shouted criticals with only some of
them marked as the real thing. Now the dramatic wording and the critical
marker always arrive together, and a true critical that lands on heavy armor
no longer borrows the words of a glancing blow.

Critical hits and fumbles also have many more ways to be described, so a
flurry of them no longer repeats the same line over and over. Unarmed
fighters, staff wielders, and casters swinging their implements in
desperation get the most new variety.

## 2026-08-19: Polish from the battle narration review

A line ending in a bracketed or parenthesized note, such as a critical-hit
tag, no longer gains a stray period after the closing bracket. The verdict
you hear when you size up an evenly matched opponent now reads more cleanly.

## 2026-08-19: One fight, one set of rules

Every kind of attack now resolves the same way. A spell, a taunt, an aimed
shot, a thrown blade, a bash, a trip, and a plain sword swing all run through
the same contest of attacker against defender, and your training counts on
both sides of it.

Your skill now defends you against everything. Before this change, a
defender's practice counted fully against some attacks and not at all against
others. Hostile magic in particular tested only your raw resolve, no matter
how deeply you had studied the art of turning it aside. Now the skill behind
each defence weighs in against every kind of attack, in the same way, every
time.

Special moves and shots can be met like any other blow. A bash, a kick, a
thrown weapon, and an aimed shot can now be dodged or blocked just as a plain
swing can. The same moves can also strike true. A perfectly placed special
move or shot now lands as a critical hit, with the words to match. Before,
none of these attacks could ever land a critical, and none of them faced your
full range of defences.

A truly decisive defence now answers back. When you turn an attack aside
completely, you strike back in the same breath, and the answer fits the
insult: turning aside a blow earns a counter-blow, and shrugging off someone's
mockery earns them a barb of your own. An attacker shooting from another room
stays out of reach and cannot be countered, which is exactly why shooting from
another room is worth something.

The conditions that steady or spoil your aim now apply to every kind of
attack. Fighting from the ground weakens your special moves and shots just as
it weakens your swings, exhaustion drags on everything you attempt, and a
sleeping target is helpless against every kind of attack in those first
moments, not just against a blade.

## 2026-08-19: Learning from a fight, on both sides of it

Landing a decisive blow, or making a serious mistake, now teaches you something
about the technique you used and the attribute behind it. Both halves are
awarded together, so a moment of brilliance improves the same things it drew on.
Failure teaches as well as success does. The person on the other side learns
from it too, at a lesser rate, because watching a thing happen to you is worth
less than doing it.

Surviving a punishing hit still toughens you. It now follows the same curve as
every other kind of practice, so it rewards genuine progress rather than
repetition. The same is true of the slow recovery that happens while you rest
and heal: it teaches most while you are still building yourself up, and less
once you have already come a long way. Nothing about early growth changes.

Several places were quietly handing out practice more than once for a single
action. A round of swordplay, a defended flurry, and a spell all counted
themselves twice. They now count once, so what you earn reflects what you did.

Spells that call something into being, or bind a creature to your will, now
train the presence they actually run on rather than the discipline they were
mislabelled with.

Ranged attacks, reloading, physical maneuvers, sneaking, thrown items, and
grapple openings now draw on Stamina. Taunts, rallying cries, and warcries draw
on Conviction. What you carry makes physical effort dearer, while practice in
the skill behind an action makes its price easier to bear.

Actions you choose now refuse cleanly when you cannot pay. A refused shot does
not fire, a refused reload does not take ammunition, and a refused maneuver
does not consume its cooldown or change the fight. The game tells you whether
your body is too spent or your resolve is too thin without exposing its tuning.

The actions that keep you alive remain available in a crisis. Normal attacks,
the defence that actually answers an incoming threat, fleeing, and ongoing
grapple control spend whatever remains and still resolve. When you are short,
instinct and raw effort carry the action without the governing skill. Defence
choices that lose the contest cost nothing and stay silent.

Reloading now counts as physical exertion. Grapples also ask something of both
participants each round, with the fighter in control and the fighter struggling
underneath paying their own upkeep independently.

A few moves are now honest about when they simply do not apply. An aimed shot
needs light, and in the dark you are told so plainly instead of being told your
target cannot be found. Melee is unaffected, so a close fight remains an option.
A target already held in a grapple cannot be seized by a second attacker. A
target already on the ground cannot be tripped or charged, and a beast that
tries it visibly overruns them rather than appearing to do nothing at all.

Breaking away from a fight that someone actively tried to stop now counts as
practice toward the skill behind escaping. Slipping out of a room where nothing
was fighting you does not.

Quell and defy now answer hostile magic and rhetoric with varied narration that
matches how decisively the defence worked. Both spend Conviction, and both stay
possible in a desperate, untrained form when resolve runs short. A successful
defy now replaces the ordinary taunt or howl hit line instead of repeating the
exchange afterward.

Fleeing now closes cleanly when the fight ends before the escape round. A stale
attempt cannot charge you after a target dies, and trying to flee outside a
fight no longer breaks a spell you were still preparing. Cast cancellation
messages also keep the underlying resource accounting out of combat prose.

Clients that negotiate terminal features during login now keep the first typed
line separate from that negotiation. Rapid logins and batched commands no
longer risk losing or merging the first command.

## 2026-08-16: Reading your own bars, honestly

Your health, stamina and conviction bars now show three things instead of
two. The lit part is how much you are carrying of what you can actually
reach, the dark part is what you have spent, and a shaded band fenced off at
the right hand end is the share your gear or your companions are holding in
reserve. The whole bar is still your whole pool, so the band shows you at a
glance how much of yourself is spoken for.

The lit part is measured only against what you can reach, so it can never
overstate you. Before this, the reserved band was drawn in a shade that many
clients cannot show apart from the lit part, and the lit part was measured
against the whole pool, so a badly wounded character could show a bar that
looked completely full. That was the most dangerous kind of wrong, and it is
gone. The band now uses a shade that stays distinct on plain text clients as
well. Your bars and the Vitals panel in the web client now draw the same
three parts in the same places.

The status sheet now reads from the same pool the bar does, so the two can no
longer describe the same wound in two different ways.

The Reserved row on your status sheet now measures against the limit rather
than against the whole pool, which is what it was always meant to tell you.
It will warn you as you approach the ceiling instead of only once you have
already reached it.

Putting on something that draws on you now says so, in plain words, at the
moment you put it on. You will hear which of your pools it takes from and how
much of each is now spoken for, so a refusal later on will never come out of
nowhere.

Taking it off says so too. Before, the game told you when capacity was taken
and never once told you it had come back, which made reservation look like a
door that only opened one way. Now removing something that was holding part
of you says what your gear and bonds are left holding, in the same plain
words. Gear that was never holding anything stays as quiet on the way off as
it does on the way on.

Those plain words are now one set of words. The line you get when you put
something on, the line you get when the game refuses you, and the Reserved
row on your status sheet all describe the same state the same way, and each
one is measured against the limit rather than against your whole pool. Until
now they used three different scales, so the same character could be called
one thing by the sheet and another thing by the line above it. Type
help reservation to see the short words and the longer ones side by side.

The game also names only what is really holding you. If your reservation is
all companions, it talks about your bonds and does not mention gear, and it
offers you the one thing that would actually help rather than a list you
cannot act on. A player wearing nothing at all used to be told that their
gear was the problem.

Releasing a companion now updates the web client straight away. It used to
keep showing the will that companion had been holding, long after the bond
was broken.

## 2026-08-16: What you promise away, and what you keep

Some of what you carry does not simply help you. A Chrysalis enchantment
feeds on its wearer, and a companion draws on your will for as long as it
walks beside you. Until now there was no limit at all on how much of
yourself you could promise away, and it was entirely possible to give away
so much that almost nothing was left to fight with. There is a limit now,
and the game refuses cleanly at it: the item is not worn, the enchantment is
not begun, the creature is not called, and you have lost nothing by asking.

Nothing will ever be taken from you. If you are already past the limit,
everything you have stays exactly where it is, and you will only be told no
when you try to add. You can still trade one burden for another of the same
weight, even while you are at the limit, so nothing forces you to strip.
Type status to see what each of your pools has set aside, in plain words.

There are two quite different reasons the game can tell you no here, and it
now says which one you have run into. Sometimes what you already carry is
simply full, and the way forward is to remove a draining item, disenchant
one, or dismiss a companion. Sometimes the single thing you are reaching for
asks more than the limit allows all by itself, and then putting things down
will not help at all: you need a deeper pool to draw on, or a lesser thing
to bind. A mighty creature can be out of reach as your very first companion
for exactly that reason, and the game used to blame gear you were not even
wearing.

A binding you cannot sustain is also refused before the casting begins,
rather than after it has run its course. Calling a creature draws on your
conviction the whole time you are shaping it, so a refusal that arrived at
the end left you out of pocket for nothing. Both helpfiles promised such a
refusal costs you nothing. Now it does.

An enchantment on your gear can also deepen on its own while you fight. If
deepening would carry you past the limit, it waits instead, and says so. The
work it has already done is not lost, and it will grow the moment you make
room for it.

Summoned and raised creatures have been rebuilt from the ground up. Calling
one is far cheaper than it was, and keeping one costs more, which is the
trade that makes a servant a real choice rather than a formality. The gap
between a weak servant and a strong one is now honest at every level of
remains: a flesh golem is properly the stronger of the two whether you raise
it over a rat or over a warlord, where before the difference all but vanished
once the remains were rich enough. What you pay to keep a creature now
follows how powerful that creature is, so a stable of feeble servants and one
towering one are priced for what they actually are.

Four summoned creatures had been quietly wasting a large share of their turns
and now fight properly. The water elemental, the skeleton and the hive swarm
were standing idle through whole rounds. The fire elemental warded itself
once at the start of a fight and then did nothing at all for the rest of it.
The air and fire elementals were also casting with no training behind them,
unlike every other summon that casts, and now begin trained like their kin.

Skill pays twice, on both halves of this. A practised enchanter binds magic
that asks less of whoever wears it, so the same enchantment sits lighter on
a master's gear than on a novice's. A practised summoner holds more on the
same will, so experience buys room for another bond rather than only a
stronger one. Both are gentle at first and generous later, and a complete
novice pays a small premium on each until they have some craft behind them.

The homunculus is also markedly less demanding to keep than it was, so the
crafters it was built for can actually field it.

## 2026-08-15: A light pack is finally worth carrying

Travelling used to cost the same whether you set out empty-handed or with
your pack two thirds full. The game was rounding every step up to a whole
measure of stamina, so the difference between a light load and a heavy one
had nowhere to show itself, and only a genuinely crushing burden ever
changed the number. Steps are now counted as they really are, and the cost
of a room is carried forward until it adds up. A light traveller now covers
noticeably more ground on the same reserves than a laden one, and an easy
road is genuinely easier than a rough one instead of merely being called so.
Walking while overloaded is correspondingly harder. Refusing a step you
cannot afford still refuses cleanly and costs you nothing.

Breaking off to flee is now priced the way every other physical effort is.
It used to cost a flat amount no matter what you were hauling, so running
for your life with everything you owned on your back was as cheap as running
with nothing. It is not cheap any more. Fleeing is still something you can
always attempt, however spent you are, and it will never be refused for want
of stamina.

Typing flee a second time while the first attempt is still resolving now
tells you so, instead of answering with silence.

## 2026-08-15: Say what you mean, and be told the truth

"Drop all stone" now drops your stones. It used to drop everything you had,
quest items and all, because the game read the word "all" and stopped
reading. "Get all stone" had the matching fault and swept up the whole
floor. Both spellings, with a dot or with a space, now act on the one thing
you named. Asking to drop all your gold when you have none also says so,
instead of quietly emptying your pack.

The stamina helpfile was telling you the opposite of the truth about
defending. It said dodging was the cheapest defence and blocking the
dearest. It is the other way around, and a player who read it and built
around dodging was optimising into the most expensive defence in the game.
It also suggested one incoming blow could charge you for several defences at
once. It cannot: you meet the blow with whichever defence serves you best
and pay for that one alone. Both are corrected, and the file now covers what
attacking costs and how weight and skill move every price.

The encumbrance helpfile described a burden counted in objects. It is
weight, and always was. A pack of feathers and a pack holding an anvil are
not the same load. The file now says so, and explains that weight raises the
price of attacking and defending as well as walking.

Your burden now appears on your status sheet next to your toxicity, so you
no longer have to open your pack or edit your prompt to find out how heavily
you are loaded before a fight.

For those using a client that reads the game's data feed: a resource pool at
rock bottom now reports itself as empty rather than saying nothing at all.
Bars that used to freeze at their last reading when you ran dry will now
show you the truth at the moment it matters most.

## 2026-08-15: Effort has a price, and skill is the discount

Every action you take is now priced by the same rule. What it costs depends
on three things: the action itself, how much you are carrying, and how
practised you are at it. Nothing is free simply because nobody had got
around to charging for it.

Defending costs stamina. It never did, on any melee defence, for the whole
life of the game, which is why a long fight used to leave the person
swinging tired and the person defending fresh. Throwing your whole body out
of the way is the dearest of the three, getting a shield in the way costs
less, and turning a blade with your own weapon is the cheapest of all. Pick
your defence with that in mind.

Attacking is charged for every blow you throw, not once per round. A fighter
with several weapons, or several arms, used to swing a dozen times for the
price of one while the person in front of them paid for every one of those
dozen. Both sides pay for what they actually do now, so a flurry is a real
commitment and a miss still costs you the swing.

What you carry matters. A light pack barely registers, and the price climbs
slowly while you have room to spare, but it rises sharply once you are near
your limit and is punishing at the top. Fighting while hauling a full load
of ore is now a decision, not a free ride. Drop your heavy loot or sell it
before the fight.

Practice pays for itself. A complete beginner pays a little over the going
rate for anything, and a master pays well under half. This applies to
everything with a skill behind it, including defending, so the way to fight
longer is to get better rather than to eat more.

Travelling has changed shape. An ordinary walk with an ordinary pack is a
touch cheaper than it was, but travelling with your carrying limit in sight
is much dearer, and the difference between the two is now something you can
feel over a long road. Walking also very rarely teaches you something about
reading the ground. It is far slower than searching or foraging on purpose,
but a life on the road eventually sharpens your eye, and a sharper eye is
harder to sneak up on.

Turning aside a spell aimed at your mind, or refusing a taunt, draws on
your conviction as before. Neither cares what is in your pack: the weight on
your back has no say in whether you can hold your nerve.

One old cruelty is gone. If your gear or your companions hold back part of
your strength, the game now measures you against the strength you can
actually reach. Before, a character who had given up enough of a pool could
be knocked down and told they were too tired to stand, forever, and no
amount of rest would fix it, because the bar was set above anything they
could ever hold.

That measure runs both ways. Rested is rested: enemies no longer read a
character whose gear holds back part of their health as wounded prey, and
allies no longer fuss over someone who is already as whole as they can be.
Nor does giving up a whole pool make you untouchable. A pool your gear keeps
permanently empty now weighs on you exactly as an empty pool should.

## 2026-08-15: The casters remember their spells

Some enemies were written as spellcasters and never once cast. A mob that
carried both a personal routine and a combat instinct silently lost the
instinct, and the caster pattern itself could stall on a shield it never
managed to finish weaving. Both are fixed: an enemy's personal routine now
handles its own moments and steps aside for its instincts the rest of the
time, and casters choose from the spells they actually know.

You will feel it most around the North Road bandit camp. The lookout still
whistles for help and the camp still fights together, but their caster now
reaches into your mind, shields herself, and mends her own wounds. Your
quell defence finally has real work to do; see help quell. The shamans of
the steppe and the low tunnels, and the queen of the planar oasis, have
likewise found their voices.

A few set-piece guardians had picked up instincts they were never meant to
have, such as an urge to flee a fight they are built to hold. Those keep
fighting exactly as designed. One long-broken enrage also works again: the
windscour wyrm's fury was wired to nothing and now lands.

## 2026-08-15: A good defence turns a blow, a great one stops it

Combat now recognises the glancing blow. A dodge, parry or block that only
just succeeds turns a strike aside rather than erasing it: the blow still
lands, robbed of most of its force. A decisive defence still stops a strike
dead, and an exceptional one still answers back. The same holds when you are
the one swinging, so the attacks you fail to fully stop will sting rather
than crush.

That one rule now covers everything. Spells and taunts are turned aside by
the same kind of contest as a sword swing, and a trip or bash that is
defended can still clip its target without taking them down. The text you
see now tells the truth about it: if it says a blow grazed you, it did, and
your health agrees.

Two defences step into the open. Quell smothers a working aimed at your
mind, and defy is the refusal that robs a taunt of its sting. Both draw on
willpower, and both spend conviction rather than stamina; see help quell and
help defy. Spells that hurl something physical at you are now answered by
dodge and block instead, so a fighter's reflexes finally count for something
against a caster.

One more honest consequence: a hidden shooter stays hidden only while
nothing lands. An arrow that is turned aside but still draws blood gives
the shooter away.

## 2026-08-14: No attempt is ever completely hopeless, or completely certain

Every contested action in the game now shares one rule about luck. Whether you
are casting at something far beyond you, wrestling an opponent who outclasses
you, fleeing, or picking a pocket you have no business picking, you will find an
opening now and then. The reverse holds too: however far you outmatch someone,
they will occasionally slip your grasp.

Outside of straightforward weapon swings, that occasional opening used to be
rarer than it should have been, and rarer for spells and grapples than for
anything else. All of it is on the same footing now, and the odds of the
long shot have improved noticeably.

Two things deliberately keep no such safety net: searching a room, following a
trail and foraging, where there is no opponent to get lucky against, and
concentration, which is being reworked separately.

## 2026-08-14: Enchanting no longer undoes what you paid for

Putting an enchantment on a weapon quietly stripped the extra power it had
earned as instance loot, including the part you bought with the gold you spent
getting in there. The enchantment was then added on top of the bare, unmodified
weapon, so a well earned piece could come out of the process weaker than it went
in, with nothing said about it.

Enchanting now builds on the weapon you actually have. Removing an enchantment
gives you back the weapon you had before it, rather than a plain one.

Anything enchanted before today cannot have its lost power restored, because it
was overwritten rather than set aside. Those pieces will run slightly ahead on
their next tier instead, which is the closest thing to making it right.

## 2026-08-14: Dying costs you something you will actually miss

The skills worn down by death were never chosen at random. Anything you used
regularly was shielded permanently, so the loss fell every single time on the
handful of things you had barely touched, grinding them down to nothing while
the rest of you was untouched. For an experienced character, death had almost
no bite at all.

Now any skill can rust and any attribute can be sapped, chosen fairly. Nothing
is worn below a floor, and anything already resting on that floor is left alone
entirely.

## 2026-08-14: Death lands when the blow lands

Something killed no longer lingers a moment before it falls. The blow that
finishes a fight ends it there and then, instead of waiting for the world to
come around and notice.

The game also knows who did it. Before, anything that died to poison, to a
thrown flask, or to the last exchange of a long fight died to nobody in
particular, and everything downstream of that had to guess. A bounty on a
wanted character is settled correctly now, and so is what the victor walks away
with.

Credit for a kill also goes to whoever actually landed the killing blow. It
used to drift to whoever swung next, which on a busy fight was rarely the same
person.

If you keep swinging at something already falling, your blows still land, they
still count, and they now read as what they are.

## 2026-08-14: Every attack counts as one now

Picking a fight with a kick, a bash, a trip, a grapple, a taunt, a claw or a
grenade went unnoticed by the people who should have noticed. Only a plain
attack or a bow shot was ever recorded as an assault, so anyone who opened with
anything else walked away with no loss of standing, no witnesses who remembered
it, and no bounty, even in front of a whole barracks. Killing was always
counted. Only the attack itself slipped through.

All of it counts now. Every way you can start a fight is treated the same way,
so the same act carries the same consequences whichever move you throw first,
and the creature you attacked remembers who did it.

This does not make you a criminal for fighting. Attacking something that
belongs to no one is no more a crime than it ever was. What changed is that
attacking something with friends is no longer free just because you led with
your boot.

## 2026-08-14: Open a fight with a grenade, and a clearer casting voice

Thrown weapons refused to leave your hand unless you were already trading
blows, which made no sense for the one thing a firebomb is good for. You can
now open with a throw. Anything caught in the blast turns on you, so leading
with a grenade commits you to the fight, as it should.

Casting also reads better while you work. Holding a spell across several folds
used to tell you the spell was beginning again on every single round, and one
of those lines called the spell by its internal name rather than its real one.
The folding now describes itself as the work in progress it is, and calls every
spell by its proper name.

## 2026-08-14: Speedwalks, aliases and pasted commands work now

If your client sends more than one command at a time, the game was quietly
gluing them together into a single line of nonsense and telling you it did not
recognize the command. A speedwalk that should have walked you three rooms east
did nothing at all, and so did any alias or trigger set up to fire a short
series of commands.

The cause was on our side, not your client's. Several commands arriving together
were treated as one, and the line breaks between them were thrown away before
anything looked at them. They are now read one at a time, exactly as if you had
typed each one and pressed enter.

Typing by hand was never fast enough to trigger this, which is why it went
unnoticed for so long. It affected the older and more scriptable clients most,
so if you use one and had given up on speedwalking, try it again. Pasting a
block of commands works now too.

## 2026-08-13: Fighting while worn out

Being out of breath no longer takes you out of the fight. If you are too tired
to pay for a dodge, a parry or a block, you now still get to try it, and you pay
whatever you have left. Before this, an exhausted fighter was dropped out of the
exchange entirely and left with only a small last chance to avoid the blow, and
that chance was always described as a dodge no matter what you were actually
good at. Now the right defence is named, and it can turn into a telling one.

Running away works the same way. You can always break off and flee, no matter
how tired you are. While you are in a fight you cannot simply walk out, so this
is the one way to leave, and it should never be closed to you.

Spellcasting creatures now check that they can pay for a spell before they start
weaving it. One could previously begin a spell it had no hope of finishing.

## 2026-08-13: The shared way of spending and healing is now the only way

The shared system for spending your effort and your resolve, and for taking a
wound or recovering from one, went in a few days ago with nothing using it. Now
almost everything does. Regeneration, poison, bleeding, spell damage, thrown
weapons, lifesteal, grappling upkeep and the rest all go through the one path.

Before this, every one of those places did its own arithmetic and kept its own
idea of the limits, and they did not all agree. Folding them together means a
change to how any of it feels can be made once, in one place, instead of being
missed in a dozen corners.

None of this changes what happens to you. Every number was matched to what it
already was, on purpose, so that the few places we do want to feel different can
be changed on their own later and actually be noticed. The handful of spots that
would have shifted were deliberately left alone for now.

## 2026-08-13: More quiet work behind the curtain

The game now has one shared way of spending your effort and your resolve, and
one shared way of taking a wound or recovering from one. Nothing yet uses it,
and nothing you can see has changed.

The cost of dodging, parrying and blocking also moved out of the code and into
the settings file, at exactly the values it already had. Defending costs what it
has always cost. This only makes it easier to tune later.

## 2026-08-13: Quiet work behind the curtain

Sneaking, stealing, planting something on someone, disarming a trap, shadowing
a traveller and slipping away from a fight now all resolve through the same
shared system the rest of the game already uses.

Nothing about how often any of these succeed has changed, and you should not be
able to tell the difference. This is groundwork for the wider combat rebalance
still to come.

## 2026-08-12: Your spell starts when you tell it to

Beginning a spell used to fail sometimes for no reason you could see, and no
amount of study ever stopped it happening. Even the most accomplished caster in
the world lost roughly one casting in twenty this way, and each time cost them
the moment as well as the effort.

That check is gone. When you begin a spell, it begins.

Nothing protects a caster from being interrupted once they have started, and
that has not changed. Take a hard enough blow while you are working and the
spell still comes apart in your hands. The difference is that the failure now
happens for a reason that occurred in front of you.

## 2026-08-12: A telling blow is worth what your practice makes it

Landing a telling blow used to be worth very little against a lightly protected
foe. All it did was ignore armour, so against something wearing none it was no
better than an ordinary hit. Skill decided how often you landed one, but never
what it was worth when you did.

Now it is worth far more, and the difference comes from practice. A veteran who
has drilled a skill for years hits several times harder on a telling blow than a
novice does, and that gap keeps widening for as long as they keep training. It
never stops paying.

This applies the same way to fighting, to spellcraft, and to a cutting word.
Whichever you have made your life's work is the one that rewards you.

Spellcraft and sharp words have also caught up with the change made to fighting
yesterday. How often you land a telling blow with them now depends on how
decisively you beat the one in front of you, rather than on your own form alone.
Overmatch something and you will land them constantly. Face an equal and they
stay the rare thing they should be. A caster who crushes a weaker foe will
notice this immediately.

The same is true when you shrug one off. Turning a spell or an insult aside
completely now takes beating the sender soundly, not merely a good moment.

One thing softens all of that. However far out of your depth you are, every blow
you do manage to land keeps a small chance of being a telling one, and every
attack you do manage to turn aside keeps a small chance of being turned aside
completely. Being outmatched no longer means those moments are impossible, only
rare. This works in both directions, so the thing hunting you keeps its small
chance against you as well.

## 2026-08-11: Skill counts for much more, and a good position shows it

Practice now matters a great deal more than it did. A character who has put real
work into a fighting skill lands blows far more often, and holds their own
against things that used to shrug them off entirely. The most seasoned fighters
will notice this most, against the hardest opponents.

Landing a telling blow has also changed. It used to depend only on how well you
swung, with no regard for the opponent in front of you. Now it depends on how
decisively you beat them. Outclass something badly and you will cut it to pieces;
face an equal and a telling blow becomes the rare, welcome thing it should be.

Holding someone down or keeping a grip on them now helps the way you would
expect. It used to help less on the ground than standing, which was backwards.

Finally, foes that burn or shock the people striking them are no longer answered
by nothing at all. The protection you carry against heat and storm now blunts
that backlash, and armour blunts the thorned kind. Bring the right protection to
the right enemy.

## 2026-08-11: A long shot stays a long shot, everywhere

When you try something against a much stronger opponent, you keep a small chance
of pulling it off. When you try something against someone far weaker, they keep
a small chance of stopping you. That was already true in a straight fight, and
recent work extended it to sneaking, stealing, traps, spells and grapples.

This change is housekeeping on top of that. The safe behaviour is now the one
the game reaches for on its own, so a contest added later cannot quietly go back
to being a foregone conclusion.

Nothing plays differently than it did yesterday.


## 2026-08-11: The last piece of the save pause is gone

Earlier work moved the slow part of saving out of the way, so the game no longer
holds still while it writes. One piece was left behind: the add-on systems that
keep their own records, such as the auction house, the leaderboards and the
weather. Those were still written the old way, and they had quietly become the
largest remaining part of the pause.

They now go through the same path as everything else. Their records are gathered
in the same instant as everyone's character and every room, which also means an
auction and the gold it moves can never be recorded a moment apart, and the
writing itself happens in the background afterwards.

Nothing about this is visible while you play, which is the point. There is no
longer any part of a save that waits on the disk while the world stands still.


## 2026-08-10: Saving no longer interrupts the game, and is safer

Three pieces of work on how the game saves, which together change it from
something you could feel into something you cannot.

**The pause is gone.** Every so often the server writes everything down: your
character, the rooms, the state of the world. It used to do all of that in one
go, and while it worked the whole game stopped. Nobody could move, fight, or
type. On a large world that pause was long enough to notice, and it grew as the
world grew.

Saving now happens in two parts. First the server takes a single quick picture
of everything worth keeping, which is the only part that has to hold the world
still. Then it writes that picture to disk a little at a time over the
following seconds, while the game carries on around it. A second change removed
most of the remaining cost: the server was re-reading every room's description
from disk each time, to work out what had changed, and since those do not change
while the game runs it now reads them once and remembers them.

The pause is now shorter than a single game round, which means there is no
moment left to notice. The very first save after the server starts is still the
old speed, because nothing has been remembered yet.

**One picture, not many.** This matters more than it sounds. If the server
recorded a room and a character at slightly different moments, an item being
picked up at that instant could end up saved twice, or not at all. One picture
cannot disagree with itself.

**Your character file is written the safe way.** Earlier work made the game
write its files carefully, so a crash or a power cut mid-save can never leave a
half-written file behind. That work missed several records, including the most
important one of all: your character. Characters, alts, pets, warehouses, shops
and caravans, factions, bounties and the authored world all now go through the
same hardened path, and a check runs with every build to stop a new one quietly
going back to the old way.

Two smaller things came with it. The server no longer says a save finished until
it actually has. And if a save cannot be completed, a reboot will refuse to go
ahead rather than quietly discarding what had not been written yet.

## 2026-08-10: The web client works without a mouse, and runs lighter

Three things for anyone playing in a browser.

**Keyboard.** The client used to grab your typing and put it in the command bar
no matter what you were doing. That sounds helpful, and it was, right up until
you tried to use anything else: Tab could not move between controls, and Space
and Enter never reached the button you had selected. If you play without a
mouse, most of the interface was simply out of reach. Typing still jumps to the
command bar as before, but only actual typing, and never when you have
deliberately selected something else. The sound toggle and the mutation popup
can now be reached and used from the keyboard too, and the map buttons finally
say what they do out loud for anyone using a screen reader.

**Speed.** The status, quest and inventory panels used to be thrown away and
rebuilt from scratch every time the server sent an update, which for the status
panel meant every round, whether anything had changed or not. They now only
redraw when something actually changed. A side effect worth having: a tooltip
you are reading, or a spot you have selected in a panel, no longer vanishes out
from under you.

**The map** was also redoing far more work than it needed to on every step you
took, especially in large zones. It now does that work once per move instead of
once per room on the map.

Nothing looks different. It should just feel steadier.

## 2026-08-10: Housekeeping on the safety net

No change to play in this one. It tightens the checks that run before anything
reaches the live game.

Releases and direct updates now go through exactly the same checks that a
proposed change does. Previously the two paths that actually ship were checked
less thoroughly than the ones under review, which is backwards.

A large number of tests turned out to be placeholders that never ran. They
reported themselves as covering behaviour while doing nothing, and several
pointed at files that do not exist. Those are gone, and a new check refuses to
let them come back. Real coverage is unchanged. A handful of combat tests that
quietly gave up when a random roll did not cooperate now fail properly instead.

## 2026-08-10: Web connections can no longer be held open forever

The web server now puts a limit on how long a single visitor may take to send a
request, to finish it, and to sit idle between requests. Before this, someone
could open connections and simply hold them, slowly, for as long as they liked,
at almost no cost to themselves. Enough of those and the server has nothing left
for real players.

Playing through the web client is unaffected. That connection works differently
once it is established, and it was checked against the new limits rather than
assumed safe. The limits can be tuned by whoever runs the server.

Also in this bundle: two pieces of dead code removed, with no change to play.

## 2026-08-10: Protected people are protected from spells too

Some people in the world cannot be attacked. Quest givers, tutorial guides and
guards on duty are meant to stay standing no matter what you try. That
protection covered swords and fists, but it did not cover magic.

Harmful spells now respect it. Aiming one at a protected person is refused with
a message, the same way an attack is. This applies whether you name your
target, let the spell pick up whoever you are already fighting, or fill a whole
room with a spell that hits everyone in it. Chain and area spells enforced
nothing at all before, so a spell that spread from one target to the next could
reach someone a sword could not.

The check is also repeated at the moment the spell lands, not only when you aim
it. Spells take time to gather, and someone can become protected while you are
still casting.

Switching targets in the middle of a fight had the same hole. You could not
start a fight with a protected person, but once you were fighting something
else you could turn your swings onto them. Not any more.

None of this changes who your companions are willing to fight, and monsters
fighting each other are unaffected.

Behind the scenes, the staff dashboards no longer treat names as page markup.
A name written to look like web code was being run by the browser of any staff
member who opened those pages.

## 2026-08-08: Phantom townsfolk no longer haunt their own rooms

Some rooms listed people who were not really there. The same townsperson could
appear twice in the "Also here" line, and neither copy could be looked at,
spoken to, or fought. Looking a second time made them vanish.

Worse, one of these phantoms broke targeting for **everyone else in that room**.
If a room held a phantom, `look` at any real person there also failed. That is
now fixed at the source: a room no longer lists anyone whose presence has
ended, so the phantoms cannot appear and cannot block anything.

Rooms could also, rarely, be built twice at the same moment when several
players arrived together. Each copy then populated its own townsfolk, which is
one way duplicates appeared in the first place. Rooms are now shared properly
instead.

## 2026-08-08: Giving gold, wandering monsters, and vanished messages

Giving gold now hands over the amount you actually typed. Written without a
space, as in `give 50gold bob`, the game read the amount correctly when it
checked whether you could afford it, then handed over a smaller amount. Both
steps now read the same number. Typing the amount with a space always worked
and is unchanged.

Monsters that hunt for loot or for players now walk toward what they are
looking for. They had been picking a direction at random and ignoring what
they found, so the hunting behaviour did nothing at all.

Two crashes are fixed. A character whose species record could not be found
would bring the server down on its next swing. Separately, a rare failure while
formatting a long line of text quietly replaced the whole message with nothing,
so a description or combat line could simply disappear. Text now survives that
failure intact.

Also in this bundle: playtest connection details are no longer stored in the
repository, and a template file shows contributors what to fill in locally.

## 2026-08-08: Ephemeral multi-agent playtests

Local playtesting can now spin a disposable shared server and run several
AI testers in the same world at once — invite to a party, talk on the party
channel, and coordinate a fight — without touching the live game. Single-agent
ephemeral runs and sanitized starter kits for those testers ship in the same
bundle. AI connections may send up to three commands per game round (about
four seconds); extras wait for the next round.

Players on the live server see no change from this work. It is for contributors
running the playtest harness.

## 2026-08-07: Reliable Linux test baseline

Contributors can now run the ordinary Go package suite with the race detector
inside an isolated Linux container. The command reports a fresh, authoritative
result without requiring anyone to weaken Windows antivirus protections.

Docker builds now filter local credentials, player saves, guild state, logs,
and other runtime residue out of reusable image layers. The production server
image remains unchanged.

## 2026-08-04: Dewey sees you all the way out

New players who finished the tutorial could arrive at the last room and find
nothing telling them what to do. Dewey now speaks the moment you get there,
names the command you need, and says it again every half minute or so in case
the first time got lost in the fight you just ran from.

Asking him about your task works properly too. <ansi fg="command">ask dewey
quest</ansi> used to answer that he had nothing for you, even while he was
guiding you through the waking. It now tells you where you are and what comes
next, anywhere in the tutorial.

## 2026-08-04: The browser map keeps its secrets

The map in the browser client was marking secret exits you had not found
yet. The text map has always hidden those until you go through them, and
now the browser map does the same. A secret exit you have already used
still shows up as before.

If you have been using the browser map to spot hidden passages, that will
no longer work. Search for them the same way text players always have.

## 2026-08-04: How the game works inside

There is a new **Architecture** tab on the website with six interactive
diagrams of how the game actually works inside: the engine as a whole, the
daily routines that keep townspeople busy, how a single combat swing is
resolved, how authored world files become live rooms, how the browser map
gets drawn, and how your character grows without experience points or levels.

Each diagram opens full screen. You can zoom in for more detail, click any
part to see what connects to it, search by name, and start a guided tour that
steps through the whole diagram for you. To start the tour, open a diagram and
click <ansi fg="command">Present</ansi>.

These diagrams are for readers curious about how the game is built. They do
not change how you play.

## 2026-08-03: Apostrophes are optional

Typing <ansi fg="command">buy healers root</ansi> now finds the Healer's Root. Every name
match (shops, your pack, the ground) ignores apostrophes, so you never
have to type one.

## 2026-08-03 — Better gear is harder to find on shelves

Every weapon, piece of armor, and consumable now carries a rarity
tier, and merchants restock accordingly: everyday goods refill
constantly, solid mid-tier gear takes hours to reappear, and the
finest pieces return rarely. Finding an upgrade in stock should feel
like luck now, not routine — and buying out a shop's good gear
actually matters for a while.

## 2026-08-03 — The help system tells the truth again

A full audit of every help page against the game as it actually works
today. Ten pages describing skills, commands, and mechanics that no
longer exist (or never did) are gone. Seventeen pages stating wrong
facts are corrected — including recipes you couldn't craft as written,
spell costs off by severalfold, and a page that described the reverse
of its own command. The <ansi fg="command">help</ansi> menu now lists dozens of pages that were
always there but impossible to find (guilds, achievements, petitions,
sleep, and every skill), bartering finally has a page of its own, and
the combat pages explain fighting from grapple positions, casting
under pressure, and what your companions cost to keep.

## 2026-08-03 — Wear, eat, and drink pick the sensible item

When two things in your pack share a name, <ansi fg="command">wear</ansi>, <ansi fg="command">equip</ansi>, <ansi fg="command">eat</ansi>, and
<ansi fg="command">drink</ansi> now reach for the one the command makes sense on — wearing
"stillwater" picks the pearl pendant, not the raw pearl beside it. If
nothing suitable matches, you still get the old playful refusals.

## 2026-08-03 — Crafting takes your full attention

Crafting, salvaging, and spellcasting are focus-required work, and a
number of commands were quietly slipping past that: you could eat,
drink, sleep, swap equipment, forage, search, track, steal, pick
locks, throw things, or trigger mutation abilities in the middle of a
craft. All of these now politely refuse until you finish — or until
something interrupts you. Moving still interrupts your work as before.

## 2026-08-03 — Crafting understands what you mean

Typing a partial recipe name — <ansi fg="command">craft cloak</ansi> instead of the full
hyphenated name — now works the way you'd expect: it picks the recipe
you actually know, asks which one you meant if you know several that
match, and always resolves the same way instead of choosing at random.
Recipes you haven't discovered yet still stay hidden behind the
keep-crafting hint.

## 2026-08-03 — Enchanted armor is appraised by what it actually does

A retired internal armor number has been removed for good. The one
place players could feel it: when an enchanted piece of armor is
re-appraised, its worth now comes from its real protective power —
including magical and conviction protection, which previously counted
for nothing. Shields still count as shields; nothing changes about how
your gear protects you.

## 2026-08-03 — Combat rebalanced around the armor fixes

The recent correctness fixes (armor applying properly everywhere,
spells becoming avoidable) shifted real fight outcomes, so the numbers
have been retuned around them: creatures hit noticeably softer than
they did right after the fixes, your melee swings land a little harder,
and spell damage is up sharply per hit to make up for spells now being
dodgeable. Overall fights should feel close to how they did before the
fixes — just fairer under the hood.

## 2026-08-03 — Companions ask a little less of your conviction

Summoned and raised companions now reserve about a fifth less of your
conviction while they serve. This applies to every summoning spell and
to charmed creatures. Companions you already have keep the price you
paid when you bound them — release and re-summon to get the new rate.

## 2026-08-03 — Assess tells you the cost of a companion before you raise it

A bound companion sets aside part of your conviction pool for as long
as it serves — that has always been true, but nothing warned you before
you summoned. The <ansi fg="command">assess</ansi> command now tells you, for each form a
corpse could sustain, how much of your conviction raising it would set
aside — and warns you when you could not spare that much right now. The
armor line in the classic status layout now reads your real mitigation
too, instead of a retired internal number.

## 2026-08-03 — NPCs no longer hand out quests they failed to hand out items for

If an NPC's dialogue was supposed to give you both an item and a quest,
and you were carrying too much to take the item, you used to get the
quest anyway — with no way to ever get the item, since the NPC then
treated the conversation as finished. Now the whole exchange simply
waits: put something down, ask again, and you receive the item, the
quest, and any other rewards together.

## 2026-08-03 — The Proving teaches sizing up a fight (and leaving one)

The newcomer tutorial's practice ring now teaches two more survival
habits, straight from new-player feedback:

- Dewey now has you **consider** the straw effigy before you swing. Your
  instincts will tell you plainly that this is a fight you cannot win —
  and that read is the whole point of the lesson.
- The **flee** lesson is no longer one easy-to-miss line in the noise of
  combat. Dewey calls back to what your instincts told you, and if you
  keep swinging at the unbreakable effigy anyway, he will keep reminding
  you how to break away until you do.
- The spellcasting step now tells you your spike takes a moment to
  gather, and to trip the effigy once it lands — typing trip mid-cast
  used to be quietly refused.
- Training dummies (the effigy included) no longer mutate mid-fight. A
  bundle of straw on a post should not be growing breathing-slits.

## 2026-08-02 — Armor protects, agility evades

Armor no longer affects whether an attack or spell **hits** you. It only
reduces the damage when something does hit. Dodging is handled by your
agility and your defensive skills.

The idea is simple: a quick, lightly armored fighter is hard to hit but takes
heavy damage when caught. A heavily armored one is easier to hit but shrugs
off much more of each blow.

This corrects a long-standing mistake. A group of spells checked your armor
to decide whether they landed, which made them almost impossible to miss with
against most characters. Those spells are now genuinely avoidable if you are
quick — and if you are slow, expect to be hit more often but to take less
damage. Your armor is doing exactly as much work as before; it is just doing
it in the right place.

## 2026-08-02 — Stability, fairness, and security fixes

A large round of repairs, most of which you should never notice — that is the
point.

**Cheating and unfairness**

- Giving an item to a character who hands it back no longer creates a second
  copy of that item. The item you get back is now the same one you handed
  over, keeping its enchantment and remaining uses.
- Creatures no longer inherit stray mutations from others of their kind. Some
  creature types had been slowly accumulating mutations they were never meant
  to have.
- Merchants no longer share a single pool of stock between them, and a
  restocked merchant starts fresh instead of inheriting an earlier one's empty
  shelves.
- Pets' attacks now respect armor like every other attack. Previously they
  ignored it completely.
- Critical hits land more naturally against armored opponents.

**Quests**

- If you are carrying too much to accept a quest item, the game now tells you
  so and lets you try again after making room. Before, it would say you had
  received the item when you had not, which could leave a quest impossible to
  finish.

**Stability**

- Fixed several faults that could crash or freeze the server, including one
  that could be triggered just by pressing Tab while moving between rooms.
- A character whose save file was damaged is no longer quietly reset to a new
  character. The game now refuses to load it and reports the problem instead.
- One player with a poor connection can no longer stall the game for everyone
  else.
- Web connections that drop before login are now cleaned up properly.
- Disarming a trap on a door now stays disarmed after a restart.
- Room and shop files are now written safely, so a crash at the wrong moment
  cannot corrupt them.

**Security**

- Chat text can no longer be used to imitate server or staff messages.
- Bans now work correctly for players connecting through the web client.
- Various hardening of the web and admin interfaces.

## 2026-08-02 — Bigger health, stamina, and conviction pools

A limit meant to slow down extreme stat growth had a side effect nobody
intended: it was shrinking every character's health, stamina, and conviction
pools by about 40%, for players and monsters alike, long before any stat came
close to the limit itself. That limit is now removed — stats are used at
their true value. Your pools are substantially bigger as a result (a typical
character's health pool grows from around 320 to around 425).

Two of the pool formulas were also corrected to match their intended design:

- **Stamina** no longer depends on Strength. It now comes from **Vitality**
  (primary) and **Willpower** (secondary).
- **Conviction** is now driven mainly by **Charisma**, with **Willpower** as
  a secondary source.

Damage amounts were not changed, so with more health, stamina, and conviction
to get through, fights may take a bit longer than before. Monsters use the
same formulas as players, so the balance between you and what you fight has
not changed — everyone simply has more to work with.

## 2026-08-02 — The rest of the build robots caught up (staff)

The remaining automated build steps — the ones that package the game into a
container, store the compiled programs, check the code for mistakes, and publish
a release — were all several versions behind, some by years. They are now on
current releases. The reason they drifted is that our dependency-update robot
was only ever told to watch the Go libraries, never the build steps themselves;
it now watches both, so this should not silently rot again.

## 2026-08-02 — Build robots moved off a retiring engine (staff)

The service that builds and tests the game after every change warned that the
version of its underlying runtime our build steps ask for is being retired. The
two steps it named — fetching the source and installing Go — are now on current
releases, along with the rest of the places those two steps are used. Nothing
about the game changed; this keeps the automated build from breaking when the
retirement finishes.

## 2026-07-31 — The documentation folder is filed by subject (staff)

Twenty loose files sat at the top of `docs/`. Four front-door documents stay
there — this log, the world design document, the road to 1.0, and the folder
index — and the rest are filed by subject: `guides/`, `audits/`,
`worldbuilding/`, `balance/`, `architecture/`. Older records keep their original
paths on purpose; they describe what was true when they were written. Nothing
the server reads was touched.

## 2026-07-31 — Old friends talk like old friends again

When two townspeople are written as friends, each of them records what kind of
friendship it is — a shared love of old books, years served together. Only one
side of that was being kept: the second was mistaken for a repeat of the first
and dropped. Three pairs in town were affected, and from one direction each of
them had been falling back on ordinary small talk instead of the conversations
written for them. Both sides are now kept.

## 2026-07-31 — Quest steps finish what they start

A quest step is a short list of instructions — take the token, hand over the
coin, remember the choice. If one of those instructions went wrong the rest were
carried out anyway, so a player could be given the reward while the choice that
earned it was never written down, and nothing said so out loud. The instructions
in a step are now treated as one piece of work: if part of it fails the rest is
abandoned and the failure is recorded plainly.

## 2026-07-31 — Timers counted in real days were running short (staff)

Anything measured in real-world days rather than game days was using a day that
was fourteen minutes short, so those waits ended a little early — by about
thirteen minutes for every day of waiting. A day is now a day.

## 2026-07-31 — Townsfolk stop remembering people who are gone (staff)

Every conversation a person had with a townsperson was kept in memory for as
long as the server stayed up, including conversations with townsfolk who had
long since gone. Old, untouched conversations are now cleared out periodically.
Nothing a player would notice; the server simply stops carrying it.

## 2026-07-31 — The project's front page is tidy (staff)

Anyone opening the repository met a wall of loose files: three long roadmaps, a
novel, a shipping log, scattered screenshots and a thirty-megabyte compiled
program that had been committed by accident. The design and planning documents
now live under `docs/` (this file among them, at `docs/PATCH_NOTES.md`), the
novel's finished manuscript sits with its drafts in `novel/`, inherited engine
screenshots moved to `docs/upstream/`, and the stray binary is no longer tracked.
Nothing the server reads was touched, and the game is unchanged.

## 2026-07-30 — A fresh copy of the server can start (staff)

Four folders the server insists on — player saves, the shop economy, NPC goal
state and plugin storage — hold nothing we want to keep in version control, so
their contents were excluded. Git cannot record an empty folder, though, which
meant a brand-new copy of the repository arrived without them and the server
refused to start, before a single room was read. The long-lived machines all
had the folders already, so nothing in service was affected and nobody would
have noticed until the next time someone set up a new one. The folders are now
kept; their contents are still excluded.

## 2026-07-30 — Woken townsfolk stop pretending to snore

Rouse a shopkeeper in the small hours and she would serve you perfectly well
while still murmuring that she was asleep on her cot — she had been handed the
night's supply of sleeping noises and went on using them until dawn. Anyone
woken now drops the sleep-talk until they actually settle again.

## 2026-07-30 — The map keeps track of where you are at a border

Crossing between regions, the map was told which room you had entered a moment
before it had finished drawing that region — so it quietly forgot where you were
standing. Your room went unmarked and the arrow to your next step had no
starting point, so it did not appear at all until you moved again. It now holds
on to where you are and picks it up once the new map is ready.

## 2026-07-30 — The map remembers the road behind you

Step across the line between two regions and the map used to forget everything
you had walked to get there — including the room you had just that moment left.
The boundary is a mapmaker's line, not something you can see from the road, and
the map now treats it that way: cross over, and the ground you already know
stays drawn behind you.

## 2026-07-30 — The quest arrow survives crossing a border

Walking from one region into the next drew a fresh map, and in the moment of
redrawing it the client forgot which room you were standing in — so the arrow
showing your next step had nothing to point away from, and quietly vanished. It
came back only when you moved again. It now waits until it knows where you are
and draws itself then.

## 2026-07-30 — The quest arrow keeps up with you

The arrow showing your next step was worked out from where you were standing
when it was drawn, and then never worked out again until the quest itself
changed. Take one step and it was already describing the journey you had just
made — after a single move it was pointing at the room you had walked into,
which is to say, at your own feet. It is now recalculated every time you change
rooms, and it will never again draw an arrow to where you already are.

## 2026-07-30 — The quest panel stops promising a marker it cannot draw

The map only ever holds the district you are standing in, so when an errand
points somewhere further afield there is no room on it to mark. The quest panel
said "marked on map" regardless, and sent people hunting for a dot that was
never going to appear. It now says that only when the destination really is on
the map in front of you. When it is not, it tells you which way to set off
instead.

## 2026-07-30 — The quest panel remembers what you were already doing

Log in with quests already underway and the browser's quest list claimed you had
none, and the map marked no destination — even though typing `quests` listed
them all. The list and the map only ever woke up when a quest changed: take a
new one, or finish a step, and they would appear. Everything you were already
carrying stayed invisible. They now fill in the moment you connect, along with
the destination marker and the arrow toward it.

## 2026-07-30 — Let sleeping shopkeepers lie

You could hold a full conversation with a sleeping tavern keeper. He would take
your order, hand you a quest and its paperwork, all without opening his eyes.
The guard captain would accept evidence in his sleep. Shops traded at three in
the morning with the keeper snoring in the corner — which is most shops, since
most townsfolk bed down in the room where they work.

Sleeping people are now asleep. Ask, give, buy, sell and list all decline while
their target is out cold, and tell you so. You are not stuck until dawn: noise
wakes people, as it always has. Shout, and whoever you needed will sit up and
deal with you.

That last part turned out not to work at all. Waking a townsperson on a daily
routine woke them for a single moment before their schedule tucked them
straight back in — a cooldown meant to give them a waking hour had never once
applied. It does now, so a sleeper you rouse stays roused, whether you woke
them by shouting, by robbing them badly, or by hitting them.

And a shopkeeper who has gone through to the back room for the night now says
so when you ask what is for sale, instead of the shop claiming no merchant
works there.

## 2026-07-30 — The map knows where you are going

A quest that tells you to see someone should show you where they are. This is
three changes that add up to that.

**More steps point somewhere.** Thirteen quest steps that used to leave the map
blank now mark a destination: the smugglers' stash beneath the Drowning Post,
the barracks you carry the ledger to, the ruined barn holding the peddler's
freight, the forager's camp, the healer's cottage, the tunnel shaman's junction,
and more. One step was pointing the wrong way outright — after you put a shot
across the canyon, the map sent you north toward a scout that had already left
that chamber and was charging you. It now marks the ground you are meant to
hold.

**The map follows people, not furniture.** Townsfolk keep hours. The tavern
keeper serves until late and then sleeps in the room above; the guard captain
walks his ward at midday; the archivist is not at her desk at dawn. Until now
the map marked the room where such a person is *usually* found, which meant
that for part of every day it pointed at an empty chair. Destinations that are
a person now follow that person — if Marek has gone up to bed, the map says so.
Thirty-five steps across twenty-two quests were converted. Where the one you
want cannot be told apart from others of its kind, the map still declines to
guess rather than send you to the wrong one.

**It no longer gives up at the border.** Some errands cross a district or a
county line, and the map used to go blank at the boundary — no destination, no
arrow, nothing to follow, at exactly the moment you were working out which way
was out. It now routes across zones. It will not draw the far room until you
reach that map, but it will keep pointing you toward the way out, boundary
after boundary, until you arrive. The New Plymouth errands that wander between
the docks, the merchant quarter, the noble terraces and the old quarter gain
the most.

## 2026-07-30 — Telling your companions apart

Summon two of the same creature — two earth elementals, say — and the vitals
panel could not keep them straight. Both got a row, but the panel had no way to
tell which was which, so dismissing one left its ghost behind: a second row that
never updated and never went away. Worse, adventurers in a party saw one of them
labelled "Earth Elemental#7" — a bookkeeping number that was never meant to
leave the server. Companions are now tracked by an identity the panel keeps to
itself and shown by the name you actually gave them. Dismiss one and its row
goes with it.

## 2026-07-30 — An honest ledger, and written directions (staff)

Marek's protection notice needed carrying to Guard Captain Velk, and the quest
log told you only that he was "at the barracks" — leaving roughly fifteen rooms
of city to search. The log now spells out the route in words, the way the watch
captain's other errand always did. (Separate from the map marker above; this is
the written hint.)

Behind the scenes, the combat analytics sheet had been quietly lying: every
position hit-rate row read zero, because the recorder wrote down the fighter's
exact stance ("Mount", "Guard") while the tally sheet only had columns for four
broad categories. The two never matched, so nothing was ever counted. Stances
are now filed under the right column, and a test refuses to let a newly-added
stance go uncounted again.

## 2026-07-30 — A tidier front door

The login screen's title art sat hard against the left edge of the screen,
off-balance under its own starfield. It is now centred, and the line that
closes the welcome reads "... The Chrysalis awaits ..." — a pause on
either side of it, the way it was always meant to be said.

## 2026-07-29 — The Chrysalis shows its work

A mutation emerging is one of the biggest moments a character has, and it
used to be a single line of text — or, from some sources, nothing at all.
No longer. When the change comes, terminal players see a full ceremony: a
chrysalis splitting open across the screen, the mutation's name, and what
it means for the body it now inhabits. When an existing change deepens its
hold, a quieter line marks it. In the browser, a small emblem slides into
the corner — every one of the sixty-two mutations now has its own
hand-of-the-artificer brass medallion — and clicking it opens the full
reveal card. Two changes that used to happen in complete silence (the
mutation granted by certain rites and by certain quests) now announce
themselves properly. Bloom users: what the wafer does to you remains as
vague as it ever was. That is on purpose.

## 2026-07-28 — Answering the census-taker (staff)

Some MUD directory crawlers don't speak the telnet status option — they
simply type "mssp-request" at the login prompt and listen. Until now the
server treated that as someone's name and asked it for a password. It now
recognizes the request, answers with the standard plain-text status block
(the same live counts the telnet option serves), and politely closes the
line. Both dialects of the status protocol are now spoken.

## 2026-07-28 — A much shorter held breath

The live restart's pause was running close to a minute, and nearly all of
it turned out to be one over-eager bookkeeper: a boot-time check that no
creature shares a name with a player was re-reading every player's save
file from scratch for every single creature in the world — tens of
thousands of needless readings. It now reads the ledger once and checks
every name against it in an instant. Server restarts of every kind — the
seamless live restart especially — should now pause for seconds, not the
better part of a minute.

## 2026-07-28 — A calmer held breath (web client)

The first live restart on production worked — but the web client narrated
it badly, stammering the same reconnect line and a meaningless error over
and over while the world reloaded. It now says it once — the server is
restarting, you will be reconnected automatically — and waits with a
quiet pulse of dots until the world returns, the connection badge showing
the reconnect underway. Only if the server stays gone for minutes does it
give up and hand the connect button back.

## 2026-07-28 — The world holds its breath (hot restart)

The server can now truly restart without hanging up on anyone. When the
keepers swap in a new build, a telnet session simply pauses — a held
breath, then "Copyover complete." — and you are exactly where you stood,
same connection, nothing dropped. Web sessions are handed a one-time token
and slip back in without seeing the login prompt. This was built some weeks
ago but had never survived an honest trial: tested end to end today under
the same harness production runs in, it turned out the old restart quietly
killed the whole server instead of rebooting it. It does not anymore — the
process now sheds its old skin in place rather than birthing a successor
and dying in front of it.

## 2026-07-28 — The golems collect their due

Bound companions have always been meant to lean on their summoner's
conviction for as long as they stay fielded — and companions bound since
mid-July do. But servants raised before the binding-cost was introduced
slipped through carrying no cost at all, sustained for free forever. On
your next login, every old companion settles its account: the conviction
it would demand if bound today is reserved, reduced as always by your
manifestation skill and mutations. If your will cannot carry everything
you once bound for nothing, dismiss what you can no longer afford.

## 2026-07-28 — Seeing through the fog

Fog and overcast skies were swallowing their own words — whole stretches
of the description dipped to ink-on-ink and vanished on dark terminals.
The grey palette now stays legible from its faintest wisp to its brightest
haze. The same cure reaches everything painted in that grey: the (hidden)
and (asleep) marks beside names, and the dim shimmer of grey portals.

## 2026-07-28 — The ledger of names (staff)

The user index is rebuilt at boot with a single light pass that reads only
what it needs, written to disk in one atomic stroke. A corrupted save file
no longer silently cuts off every account behind it in the ledger — it is
skipped with a warning naming it, and duplicates or misfiled records are
called out rather than quietly obeyed.

## 2026-07-27 — The workshop manual (staff)

The builder's rooms are all furnished, so the workshop finally gets its
manual: one guide covering every bench — what each is for, what to try
first, the rules that hold everywhere (what a red refusal means against an
amber note, why the first save of an old page rewrites it, why hand-written
margin comments do not survive and where such thoughts should live instead)
— and, most usefully, a map of how the benches feed one another, ending
with one small piece of content built end to end across all of them. A Help
button now sits in the workshop's own toolbar, and the old single-bench
pamphlet folds into the manual where it belongs.

## 2026-07-27 — The puppeteer's bench (staff)

The builder's last room opens: **behaviors**. The trees that decide how every
creature fights, flees, forages, and calls for help — the shared archetypes a
whole species leans on, the one-off trees that make a particular warden
herself, and the scripts a room itself runs — can all now be read and
reworked at one bench, as what they are: nested decisions in strict order,
where being first genuinely means being tried first.

The bench refuses nonsense the old way of working could not even see. A
branch listening for a happening the world never announces — until today a
silent, permanent no — is handed back with the real vocabulary attached. The
wagon on the Thornwall road had carried exactly that flaw since it was
built: its dying instruction listened for a word from the wrong language,
and its cargo never once spilled to the victors. It listens correctly now.

Shared archetypes cannot be torn up while creatures still wear them, or
while the mutation currents still pull toward them — every holdout is named.
And a long-silent trap is sprung: renaming a creature used to quietly orphan
its personal tree, the creature slumping back to its archetype with no one
told. The tree now follows the name. As everywhere on this bench, a saved
tree is obeyed immediately — the very next decision that creature makes is
made by the new tree, no rebirth required.

## 2026-07-27 — The taskmaster's desk (staff)

The builder gains its fifth room: **quests**. Everything a task is made of
can now be worked at one desk — its name and the words in the log, the steps
a player walks and where the map's marker points during each, the rewards
paid at the end, the branch-markers it declares, and the whole machinery of
triggers: what the world watches for, what must be true, and the ordered
list of consequences when it fires, from a single line spoken to a full
timed scene with its own aftermath.

The desk knows the registries. Every creature, item, room, buff, spell,
skill, recipe, and faction a task names is checked against what actually
exists, and a reference to nothing is refused with its exact location named.
A branch-marker nobody declared — until now a mistake that took the whole
world down at its next waking — is simply handed back. Lesser troubles pass
with a note attached: a step nothing grants, a speaker with no voice of
their own.

Tasks cannot be torn up while anything still leans on them: if an NPC's
conversation or another task still points at one, the delete names each
holdout and declines. And as with the rest of the desk's work, a saved task
is live the moment it is saved — the world needs no rebirth to honour it.

## 2026-07-27 — One ledger for the tasks (housekeeping)

Every task in the world was, until today, read twice from the same page by
two different clerks — one who paid out the rewards, one who watched for the
deeds that advance them — each keeping their own ledger and each blind to
half of what the other read. They agreed in practice, but nothing *made*
them agree, and the seam between them was where mistakes liked to hide: a
reward written in the wrong dialect of key was simply never paid, and no one
was told.

Now there is one ledger and one clerk. Every field of every task is read
once, checked on reading, and shared. A whole class of silent mistake —
words written in a task file that nothing would ever read — has gone from
"caught months later, maybe" to "cannot be written at all"; the watchman that
guards against such dead words now stands a much shorter wall, with nothing
grandfathered behind it. Twenty-nine lines of dead instruction were swept
out of the task files while the floor was up. Nothing changes for players;
every task reads, advances, and pays exactly as before — that exact sameness
was proven file by file before the old ledgers were burned.

## 2026-07-27 — Words put in mouths (staff)

The mob editor learns to open an NPC's **dialogue** — everything a townsperson
can say now sits behind one button on their page. Their greetings, the phrases
they listen for, and the whole branching tree of a conversation can be read
and reworked in place: what they say, what a visitor might ask next, which
answers hand over a task or a token or an item, and which are kept back until
the right deed is done.

The editor knows the house rules and refuses work that breaks them. A line
that would grant a task without the guard that stops it being granted twice, a
question no player could ever discover how to ask, a branch that must come
first but was written last — each is named plainly and the save is declined
until it is put right. Lesser sins are allowed through with a warning attached
rather than silently kept.

Because conversation is matched in the order it is written, the branches are
shown as an ordered list and can be moved up and down — the order on the
screen is the order that matters. And when a change is saved, the NPC speaks
the new words immediately; there is no waiting for the world to be reborn.

## 2026-07-27 — The world says hello

Walk into an inn, a workshop, an archive, and the keeper looks up. Across the
towns and roads, folk now **greet you when you arrive** — the innkeeper waving
you in out of the weather, the woodworker telling you to mind the shavings,
each in their own words and their own temper. A grump greets you grumpily. You
will be welcomed once, when you are new to them, not hailed like a stranger
every time you cross the same doorway.

They have the sense not to do it badly, too. No one greets you mid-swordfight
or from the depths of sleep, no one interrupts their own conversation to do
it, and if you slip into the room unseen — you remain unseen. A greeting names
you, after all, and some visitors would rather not be named.

The truth of it: these welcomes were written long ago, hundreds of them,
sitting quietly in the town records while everyone made do with stiffer
introductions. A lantern has been carried down into that cellar, and the same
lantern now hangs there permanently — anything else written but unheard will
be found the day it is written, not years later.

## 2026-07-25 — Peopling a room (staff)

The room inspector gains a **Spawns** panel, and with it the last piece of the
builder: what actually lives in a place. Creatures, items and coin can now be
placed into a room from the map you are already looking at — each entry naming
what appears, how long it waits before returning, what the room is told when it
arrives, and, for the strange ones, a drawer of per-spawn overrides that let a
single guard differ from every other guard cut from the same cloth.

Each entry commits to being one thing — a creature, an item, or coin — so the
old possibility of writing an entry that claimed to be two and behaved like
neither is simply gone. Items and coin may be routed into a chest, chosen from
the containers that room actually has rather than typed hopefully. Entries can
be reordered and removed, and they save with the room.

A quiet correction underneath. Respawn timings written as a **cooldown** were
never read by anything — the engine looks for a differently-named setting, and
had been falling back to its own default for as long as those lines have
existed. Fifty-nine of them across the world were removed rather than switched
on: they were written in combat rounds while every working timing is in real
minutes, and honouring them now would have made those creatures markedly
scarcer in exactly the regions newcomers walk through first. Nothing changes
about how often anything returns; the files simply stop claiming otherwise.

## 2026-07-25 — Renaming the map (staff)

A zone can now be **renamed** from the surveyor's drawer. It is a larger act
than it sounds: a region's name is written into the name of every folder that
holds its rooms, its creatures, their conversations, their routes and their
foraging grounds, and again inside each of those files. Renaming carries the
whole estate across in one motion.

It refuses while anyone is standing in the zone, and says who — the ground is
moving under their feet, and that is not a thing to do to a player mid-step.
Before anything is touched it checks that every destination is clear, so a
rename that cannot finish never starts. If a move fails partway it puts back
what it moved, and in the unlikely event it cannot, it says exactly what was
left where rather than reporting a success it did not achieve.

Two cautions worth knowing. A name that merely *looks* different but resolves
to the same folder on disk is refused, since it would land on a living zone's
files. And players' explored-map history is recorded against the old name, so
a renamed region will look unexplored to them again until re-walked — expected,
not a fault.

## 2026-07-25 — The surveyor's drawer (staff)

The builder's table gains a fourth drawer: **Zones**. Every region of the world
is listed with the number of rooms standing in it, and selecting one opens its
settings — the biome its rooms default to, the region it belongs to, the music
that plays there, the idle murmurs it falls back on, and the coordinate space
it occupies. Zones that exist as instances open a further set: where the portal
sets travellers down, how long it holds, whether recall reaches inside, and what
becomes of the dead.

Zones can now be **removed** from the same drawer, but only when they are truly
empty. A zone still holding rooms, creatures, conversations, schedules, caravans
or foraging grounds refuses to go, and says exactly what is holding it — right
down to naming any passage leading in from a neighbouring region, the sort of
thread that is easy to forget and ugly to leave dangling. Anyone standing in the
zone counts too.

One setting is guarded more firmly than the rest. A zone declared non-Cartesian
— a maze, a fold in space, somewhere the compass is not to be trusted — must
occupy its own coordinate space. Left in the overworld's, it quietly persuades
the mapmaker that the whole world is untrustworthy, and the surveying checks
that keep the map honest stop reporting anything at all. The editor now refuses
that combination outright and explains why.

Beneath all this, a long-standing flaw: a newly raised zone never recorded which
of its rooms was the entrance. Zones made through the builder papered over it;
zones raised with the older building command did not, and could never afterwards
be torn down. Now recorded at the source.

## 2026-07-25 — Repairs beneath the floorboards (staff)

Three quiet fixes, none of them visible from the road.

A crafting NPC's trade is now chosen from a list rather than typed. A
misspelling there used to fail in perfect silence: the smith would simply never
work another recipe, and the goods he was willing to buy quietly stopped
matching his trade, with nothing anywhere to say why. The editor now declines a
trade it doesn't recognize and names the ones it does.

The building shorthand that raises a room in a given direction has to invent the
passage back, and it had been inventing inconsistently — roughly half the time
it recorded the return as the mapmaker's blank variety, drawn with no line at
all, so two perfectly joined rooms looked like strangers on the map. It now
works the return out properly and keeps whatever distance the outbound passage
carried. No room in the world had caught the bad guess yet; the cartography is
clean.

Finally, the last timbers of skill-training came out. It belonged to the age of
levels and experience, both long gone from these lands, and no room had used it
in a very long time — but any room that did would still have advised a visitor
to "type train", a word the game no longer answers to. The setting, its marker
on the map, and its corner of the staff editor are all gone.

## 2026-07-23 — The bestiary drawer (staff)

The builder's table grows a third drawer: **Mobs**. Staff can now browse every
creature and townsperson in the world from a searchable, zone-filtered list and
author them whole from the web — name and description, species and stats,
temperament and combat instincts, the emotes they idle with, the loot they
carry, the wares they sell, the schedules they keep, the friends and rivals
they gossip about, right down to the gear on their backs. A collapsible
Advanced drawer holds the strange machinery: behavior archetypes, script
hooks, spawn mutations, corpse overrides, even a talking-profile for the rare
chatty one.

The dangerous references are all picked from lists the server itself supplies —
a schedule, a patrol, a species — so a typo can't brick the next boot; and the
few raw numbers that remain are checked at save with a plain explanation when
they don't resolve. Deleting a mob is guarded the same way items are: if a room
still spawns it, a quest still names it, another mob still gossips about it, or
a dialogue file still answers for it, the delete says so and points at each one.

Best of all, a **test spawn** control drops one live copy of a template into
any zone and room you pick — no need to be logged into the game — so a freshly
authored bruiser can be walked to, looked at, and fought seconds after it's
saved.

## 2026-07-23 — The armory drawer (staff)

The builder's table gains a second drawer. Staff can flip **`/build`** from
Rooms to **Items** and work the whole armory from a searchable list: spin up a
weapon, a suit of armor, a potion, a crafting reagent — each opening the fields
that actually matter for its kind — then tune it and save straight to the world.
Every field carries a plain-language note (a multiplier versus a flat bonus, a
percentage, pounds, a fraction) and quietly shows the range the rest of the
world already uses, so a new blade lands in sensible territory. Delete is
guarded: an item still spoken for by a mob, a quest, a recipe, or a chest says
so rather than leaving a dangling reference. The panels pull wider when the work
needs room.

For the rare and the strange, an **Advanced** drawer folds open on its own when
an item already carries a soul — the on-hit hungers and lifesteals, a sentient
voice, the health it reserves from its bearer, the pull of a taunt. Pinnacle
gear like the Blackrazor can now be forged and re-forged from the table instead
of by hand.

Two traps that used to sink a restart are now sprung at the desk: an item saved
with an off-kilter name, or one put up for sale with no shop to sell it, is
caught and explained on the spot instead of felling the server at its next boot.

## 2026-07-22 — A builder's table (staff)

Behind the curtain, world-building steps out of the text prompts and onto a
proper drawing table. Staff with admin rights can open a new **`/build`** page
and see the world as an editable map: click a room to edit its every field,
click a glowing cross to lay a new room down beside it, and wire exits — plain
compass doors or named portals that reach clear across to another plane — from a
side panel. Everything saves straight to the world and re-draws live, no restart.
Whole new areas can be raised from nothing: name a zone, give it a biome, and a
first room appears on its own fresh stretch of map, ready to grow. Players won't
see the workshop, but they'll walk the rooms that come out of it.

Under the floorboards, rooms now carry their own authored coordinates rather
than having their positions guessed from the exits between them — steadier maps,
and the groundwork the builder stands on.

## 2026-07-21 — The sky puts on a show

Dawn and dusk look the part now. The sunrise and sunset that mark each day have
been redrawn -- a soft, glowing sun over rippled water in place of the old blocky
sketch -- and each of the three moons gets its own moment when it turns full or
new. New to the world besides: the seasons announce themselves. When winter
descends or the wet season breaks, the whole land is told. And when severe
weather rolls in -- a storm, a blizzard, a dust storm -- the sky over that region
makes it plain. Screen-reader users get a clear one-line telling of each event;
everyone else gets the full scene, drawn to fit a terminal or the web client
alike.

If you ever need a real person, the new <ansi fg="command">petition</ansi>
command sends a message straight to the staff -- someone harassing you, a griefer,
a quest you're stuck on, anything a human should look at. It goes into a queue the
staff can review even if none happened to be online when you sent it. Send one at
a time and they'll get to it.

Two quiet fixes rode along: an item that showed its name in two different
capitalizations depending on which copy you were holding now reads the same
everywhere, and a stray tutorial-room marker no longer lingers on your map.

## 2026-07-21 — The map remembers where you're going

Your quest marker now keeps up with you. While you are working a quest, the
minimap shows where to head next -- and as you finish each step, the marker
moves on to the next objective instead of sitting where you started. Every
quest in the world was gone through by hand so the marker points somewhere
useful, or is deliberately left off for the "hunt them down wherever they
roam" sort of task. A few fetch-and-carry quests were split into clearer steps,
so the marker walks you to the thing first and then back to whoever wanted it.

Two quests also got unstuck along the way:

- <ansi fg="command">First Blood</ansi> -- the training-dummy drill no longer
  strands you. The step that asks for a <ansi fg="command">kick</ansi> or a
  <ansi fg="command">trip</ansi> now credits the attempt, so a dummy that drops
  before your special lands cannot leave you swinging at nothing.
- <ansi fg="command">The Warden's Report</ansi> -- this one could be started
  but never finished. It runs end to end now.

And a small polish: handing an item to a townsperson who has no use for it no
longer tells you they handed it back twice.

## 2026-07-21 — Steadier still

A short follow-on to yesterday's stability pass. A rare botched grapple — the kind
of fumble that only turns up a couple of times in a hundred — could, in the wrong
circumstances, trip over its own feet behind the scenes. That path and its close
cousins (fumbled bashes, trips, and takedowns that leave everyone sprawled in a
heap) are now fully shored up. You will not notice anything different in normal
play, which is exactly the point: fewer sharp edges for an unlucky roll to catch.

The rest of the round was housekeeping — bringing the engine's internal maintenance
records in line with work already done. Nothing that touches the game itself.

## 2026-07-20 — A steadier world, and locks that mean it

A large under-the-hood pass this round — most of it you will never see, which is
the point: the server is markedly harder to crash. A single misbehaving mob, quest
script, or bad connection used to be able to take the whole world down with it;
now those failures are caught and contained, and the round keeps ticking.

A few rules also got straightened out where they had drifted:

- <ansi fg="command">Locked chests are locked.</ansi> You could previously
  <ansi fg="command">get</ansi> the gold or items out of a locked container
  without ever opening it. No longer — a locked chest keeps its contents until you
  <ansi fg="command">pick</ansi> the lock or use a key, exactly like a locked door.
- <ansi fg="command">No more hitting your own side.</ansi> Plain
  <ansi fg="command">attack</ansi> already refused to target a charmed companion or
  a member of your own party. Now the special moves —
  <ansi fg="command">bash</ansi>, <ansi fg="command">kick</ansi>,
  <ansi fg="command">grapple</ansi>, <ansi fg="command">trip</ansi> and the rest —
  refuse them too, instead of quietly letting the blow land.
- Opening a fight from stealth is now recorded as the surprise attack it is,
  consistently, whether you are the one striking or the one being ambushed.

## 2026-07-19 — A guide who waits for you

If you are brand new to text MUDs, the opening tutorial now takes you by the hand
one step at a time. The moment you wake, you are given your very first quest — and
the first thing your guide Dewey teaches you is the <ansi fg="command">hint</ansi>
command, so you always have a way to ask "what do I do now?" From there he asks for
exactly one thing at a time — <ansi fg="command">look</ansi>, then
<ansi fg="command">status</ansi>, then a step further — and waits, patiently, for
you to do it before he says another word. No more three-instructions-in-a-breath.
Your <ansi fg="command">quests</ansi> log and the <ansi fg="command">hint</ansi>
command track the whole path, so if you lose the thread you can always find it
again. And the practice dummy in the sparring ring can no longer be knocked to
pieces before the lesson is done.

## 2026-07-19 — The first trails light the way

The seven starter trails out of Pothole Coulee — blade, forge, brew, wild country,
the Folding, old lore, and the bow — now light up the web minimap the way the
larger quests do. Whichever trail you are following, a marker shows where to head
next and an arrow points the way, step by step, so the coulee is a little less of
a maze while you are still learning it.

## 2026-07-18 — A map that knows where you're going

The web client has a new <ansi fg="command">Quests</ansi> panel in the left column. It lists
the quests you are working on, shows how far along each is, and — click any one —
makes it your focus. Your focused quest can now light up on the minimap too: when
it points at a place, a brass marker sits on the destination and a gold arrow
points the next step of the way, turn by turn. The <ansi fg="command">hint</ansi> command,
the panel, and the marker all follow the same focus, so switching quests switches
all three at once. (Completed quests no longer clutter the panel.)

## 2026-07-18 — Clearer first steps

New arrivals are no longer left wondering what to do after the Awakening. Once the
rite is done you are handed a short signpost, <ansi fg="questname">Two Roads</ansi>, that
spells out both paths in plain words — who to find, where, and exactly what to
ask — so nothing you need is buried in passing dialogue. Finding Your Footing now
walks you through buying and wearing your first piece of gear, and finishes by
handing you a starter kit and opening all seven trails at once, pointing you at
the Drill Yard to begin. A new <ansi fg="command">help</ansi> entry explains the difference
between commands, skills, and spells, and your very first achievement comes with a
word about what achievements are.

## 2026-07-18 — Web client comfort

Resetting your dashboard layout no longer disconnects you — it snaps the panels
back to their defaults in place and stays connected, with a small confirmation.
The top-of-page menu has been tidied: dead links removed, and Achievements and
Leaderboards now sit together. The redundant Reconnect button is gone, since the
disconnect banner already offers to reconnect. The Leaderboards page shows its
boards side by side.

## 2026-07-18 — Easier to read, easier to name things

Some text that rendered dark-on-dark — emotes and a couple of combat lines — now
uses warmer, higher-contrast colours that read on a bright screen. And you can
refer to things in a room by their plain name: <ansi fg="command">look notice board</ansi>
works as written, no guessing at hyphens.

## 2026-07-17 — A warmer welcome for first-timers

New to text MUDs? The opening tutorial has been rebuilt from the ground up. A
guide named Dewey meets you the moment you wake and walks you through the
essentials at your side, one at a time and in his own voice: how to
<ansi fg="command">look</ansi> around and examine what catches your eye, how to move on,
how to read yourself with <ansi fg="command">status</ansi>, how to pick things up and check
your <ansi fg="command">inventory</ansi>, how to <ansi fg="command">say</ansi> a word and
<ansi fg="command">ask</ansi> a question — and then, in a safe sparring ring against a straw
effigy that cannot hurt you, how to fight with fist, spell, and shout, how
conditions and the shared cooldown work, and when to <ansi fg="command">flee</ansi>. When
you are ready, Dewey sends you on through to the Awakening Pool with everything
you need to begin. First-timers also start with combat text at a gentler level;
turn it up any time with <ansi fg="command">set combatverbosity full</ansi>.

Also: a long-standing text-wrapping quirk that could split a word like "I'll"
across two lines has been fixed everywhere.

## 2026-07-15 — Guilds: name your ranks

A guild leader can now give their guild's three ranks their own names with
<ansi fg="command">guild title <rank> <name></ansi> — call your officers Lieutenants, your
newest members Initiates, or crown yourself Warden. The custom names show up in
<ansi fg="command">guild</ansi> and when members are promoted or demoted. Omit the name to
put a rank back to its plain title.

## 2026-07-15 — Guilds: a shared treasury and vault

Your guild now has a common purse and a shared strongbox. Any member can
<ansi fg="command">guild deposit</ansi> gold from their bank or
<ansi fg="command">guild donate</ansi> an item into the vault, and everyone can see the holdings
with <ansi fg="command">guild treasury</ansi>. Spending the guild's wealth is the leader's
privilege — <ansi fg="command">guild withdraw</ansi> and <ansi fg="command">guild take</ansi> —
though the leader may share that trust with officers via
<ansi fg="command">guild treasury delegate</ansi>. Build up a war chest for your company, or
stock the vault with gear for the members who need it.

## 2026-07-15 — Guilds: chat and colours

Guilds now have their own private chat — <ansi fg="command">guild chat</ansi> (or just
<ansi fg="command">gc</ansi>) sends a line heard only by your guildmates who are online. And
your guild's tag now shows in brackets beside your name when others see you in a room, so a
guild is something you wear as you travel.

## 2026-07-15 — Guilds: found a company of adventurers

You can now band together in a lasting guild. Found one with <ansi fg="command">guild create</ansi>
(for a founding fee from your bank), invite your friends, and organise them by rank — member,
officer, and leader — each with their own privileges. Officers and leaders can invite and manage
the roster; the leader can promote, hand off leadership, or disband. Set a message of the day
that greets members when they log in, and see your whole roster with <ansi fg="command">guild</ansi>.
Guild chat, a shared treasury, and guild perks are on the way.

## 2026-07-15 — Achievements: accolades to chase

The realm now keeps a tally of your deeds. Land your first kill, amass a fortune, explore far
and wide, master a talent, complete quests, or get your hands on a piece of legendary gear —
and you'll earn an accolade for it, announced the moment you do. The new
<ansi fg="command">achievements</ansi> command shows what you've earned and what's still
waiting, grouped by category with your point total, and the points feed a new achievements
leaderboard so you can measure yourself against the realm. More accolades will be added over
time.

## 2026-07-15 — Send mail to another adventurer

You can now write to another player by name with the new <ansi fg="command">mail</ansi>
command — attach a note, some coin from your purse, and even an item from your pack, and it
will be waiting in their mailbox the next time they read their mail (the coin lands safely in
their bank, the item in their pack). It reaches them whether they are online or away. There is
a short wait between sendings to keep the mailboxes civil, and if someone's pack is too full
for a parcel, it simply waits in the mail rather than being lost.

## 2026-07-15 — Auction house: no more junk on the block

The auction house won't bother with trinkets. Items below a modest worth can no longer
be listed for auction, so the block stays a place for gear and goods people actually want —
which also keeps the town's shopkeepers from restocking their shelves with worthless odds
and ends they won at auction.

## 2026-07-15 — Loot & corpses: three fixes

- **Coin is collected when you make the kill.** A slain creature's gold now comes
  straight to you — into your own purse when you're on your own, or into the shared
  party pool when you're grouped (where it's split evenly among whoever's in the party
  when someone joins, leaves, or calls for a split). Its gear still waits in the corpse
  to be looted as before.
- **`look`/`loot corpse` reads the freshest kill.** With several bodies underfoot, a
  bare "corpse" now refers to the most recent one to fall, not the first — so looting
  by hand (and triggers that watch a corpse) follow the fight instead of lagging behind it.
- **Clearer word when a raising fails.** Trying to raise the dead now tells you *why* it
  won't take — those remains still hold loot (take it first), they were already animated
  once, they're too faint, or you're simply sustaining as many servants as your will can
  hold — instead of a blanket "no suitable remains."

## 2026-07-15 — Auction buyers: the Crown takes an interest

A new bidder watches the auction block: an agent of the Crown who buys up restricted goods —
the strange salvage recovered from the wreck in the wastes among them — and spends freely to
get them off the open market. Bring such a find to auction and you'll usually find a ready
buyer, though a determined bidder can still outbid the Crown for something they mean to keep.

## 2026-07-15 — Auction house: the bank sells what you can't keep

If your bank-storage rent goes unpaid and you don't have the coin to cover it, the bank no
longer simply throws out your goods. Anything genuinely valuable is seized and put up on the
auction block instead — anonymously — where other players and the town's NPC buyers can bid
on it. Whatever it fetches goes to settle what you owed, and any surplus is returned to your
account. Only low-value oddments are disposed of outright, and an item nobody bids on is let
go after its turn on the block. A seized pile of crafting materials worth enough all together
will go up as a single lot.

## 2026-07-14 — Auction buyers: shopkeepers who restock from the block

The town's shopkeepers now watch the auction house too. A merchant will bid on
wares that fit their trade — a smith on arms and armor, an alchemist on
reagents, and so on — spending their shop's own coin, and only up to what they'd
pay for the piece over their counter, so you can always outbid them. When a
shopkeeper wins, the item doesn't vanish: it turns up for sale on their shelves,
so a lot you pass on may reappear in a shop later. Merchants keep back enough
working capital to stay open, so they never bankrupt themselves chasing a lot.

## 2026-07-14 — More auction buyers: crafters and adventurers

Two more kinds of NPC now watch the auction block: a master craftsperson who
buys up worthwhile crafting materials for their workshop, and a wandering
adventurer looking to buy a real gear upgrade. Like the collectors, they bid
only up to what a piece is worth to them — so you can always outbid them for
something you want — and they spend their own limited coin.

## 2026-07-14 — The auction house comes alive: collectors

The auction house now has interested buyers of its own. Wealthy collectors watch
the block and bid on fine equipment they covet — competing with you up to what
they think it's worth, but never beyond, so anything you truly want you can still
win. When a collector does win, the piece disappears into their private collection.
They spend real, limited coin, so they can't buy everything. (More kinds of NPC
buyers — merchants, adventurers, crafters — are coming.)

## 2026-07-14 — Auction house: a real bidding economy

The auction house now handles gold properly. When you bid, the gold is set aside
from your bank; if you're outbid it comes straight back, and the winner actually
pays — no more free gold appearing from a sale. Sellers now set a **buyout**
(buy-it-now) price: pay it to win instantly, and a lot only sells if bids clear a
**reserve** (a quarter of the buyout), with a small house **commission** taken on
the sale. A lot that ends with **no bids is returned to the seller** — into bank
storage, or the mailbox if storage is full — never lost, online or off.

## 2026-07-14 — Hot-reboot (copyover)

The server can now live-restart to deploy updates **without disconnecting
players** — a brief pause and a "Copyover complete." instead of everyone
dropping. Telnet players keep their connection straight through; web clients
reconnect automatically. Admins trigger it with the `copyover` command (Unix
servers only). The living economy (shops, foraging, caravans) is flushed first,
so nothing rewinds.

## 2026-07-14 — Global chat channels

Three tunable, world-wide channels so you can talk to (and hear) everyone online:
**chat** (general), **newbie** (ask for help — everyone's on it by default so
there's always someone to answer), and **trade** (buying and selling). Use `chat`,
`newbie`, or `trade` to talk; type `channels` to see them and toggle any on or off.
Player chat now has its own channels, separate from system announcements.
(`broadcast` still works — it's now the chat channel.)

## 2026-07-14 — MUD listing support (MSSP)

DOGMud now answers the MSSP telnet handshake, so directory sites (TMC,
MudConnect, Grapevine, mudstats, etc.) can read live player count, uptime, world
size, and supported features — the difference between a blank listing and a real
one that people click. Configurable under `Server.MSSP` in config.yaml.

## 2026-07-14 — The Vitalis Bandolier, clarified

Quality-of-life for the pinnacle Vitalis Bandolier's passive potion effects.

- **It tells you what it's doing.** Slot a potion and the bandolier announces
  that it has begun *attuning* to it, then tells you when it *settles into
  resonance* and the effect takes hold. The brief attunement was always there;
  now it reads as intentional instead of looking broken.
- **Adding a potion no longer drops the ones you had.** Attuning a newly-slotted
  potion keeps every already-active effect running — only the new one waits its
  moment. Removing a potion cleanly ends just that one effect.
- **One of each kind.** The bandolier now holds a single potion of any given
  type; a duplicate goes to your pack instead. Identical potions never stacked
  their passive effect anyway, so this only frees the slot for something useful.

The final shaping of the Chrysalis rework before it goes live, plus a round of fixes.

- **You begin unshaped.** The Awakening opens the *capacity* for change but grants
  no mutation — what you become is earned entirely through how you live and fight.
  Your first change emerges naturally in play, drifting toward the path your deeds
  suggest.
- **The rarest powers are earned.** The great shared abilities that bridge two
  paths — extra arms, the living cocoon, and their kin — are now apex-class:
  powerful, singular, and reached only by deep commitment to the paths that share
  them, not stumbled into in your first fight.
- **Change at a satisfying pace.** Mutation comes far faster than the old grind,
  but it is no longer a firehose — each change lands as a discrete, earned moment.
- **Existing heroes, reshaped.** Characters made before this update are carried
  onto the new ring of paths in a one-time reawakening: your old mutations become
  their nearest home on the new map, plus a seed for the path you were walking.

Fixes:
- The Awakening Rite now begins on the very command the pool suggests
  (`ask hadwen begin`) for brand-new arrivals — no more silent dead-end.
- Sparring is sparring: striking a training dummy (or other sanctioned target) no
  longer sends bystanders — including the drillmaster who set up the drill —
  fleeing in alarm.
- Quest notices and letters can be `read` again; quest rewards name the item you
  received; the first-blood special-move lesson reads clearly.
- The Vitalis Bandolier keeps its promise — potions stored in it no longer spoil
  while you are logged out.
- Small cleanups: clearer `consider` feedback, consistent tutorial shop/inn steps,
  no duplicate protection notices, and instance rooms no longer leak phantom nodes
  onto the zone map.

## 2026-07-13 — The change quickens (mutation & progression tuning)

- **Every path is walkable now.** The tank, the trickster, and the weaver-of-
  control grow from how you actually fight — soaking blows, slipping them, or
  binding your foes — so those ways of being are reachable by play, not just in
  theory.
- **Change comes faster.** The Chrysalis reshapes you far more readily than
  before — you'll feel your body turning as you fight, not once in a blue moon.
  You can also carry a deeper set of mutations at once.
- **Each step matters, and mastery is a leap.** Deepening a mutation is a real
  upgrade every rank, and pushing one to its limit is a dramatic jump in power —
  worth the long road. An apex transformation is a true finish line: once you
  become it, you *are* it, complete.
- **You grow quicker.** Your stats climb noticeably faster through use, so your
  character comes into their strength without the old grind.
- *(Under the hood: behavior-based cluster drift for Ironhide/Trickster/Weaver;
  per-mutation rank ceilings — apexes are rank-1; a non-linear deepening curve;
  faster mutation acquisition (dialed back from the first pass) + higher mutation
  cap; ~2.25× stat progression; a magnitude consistency sweep + guard. Final
  values are tuned in live playtest.)*

## 2026-07-12 — The Chrysalis remade: the mutation graph

The single largest change to DOGMud since launch. The Chrysalis is no longer a
grab-bag of scattered mutations you roll at random — it is a living **ring of
nine paths**, and which one you walk grows from how you play.

- **Nine clusters, two poles, one center.** The paths of change:
  - <ansi fg="yellow">Colossus</ansi> (size & smashing might) · <ansi fg="yellow">Ironhide</ansi> (the hide that fights back) ·
    <ansi fg="yellow">Ravener</ansi> (feral unarmed ferocity) · <ansi fg="yellow">Stalker</ansi> (stealth & venom) — the Body pole.
  - <ansi fg="yellow">Ethereal</ansi> (incorporeal & psychic) · <ansi fg="yellow">Manifester</ansi> (brood & summoning) ·
    <ansi fg="yellow">Zealot</ansi> (voice, presence & command) — the Belief pole.
  - <ansi fg="yellow">Weaver</ansi> (control, web & disruption) · <ansi fg="yellow">Trickster</ansi> (illusion & guile) — hybrids.
  - A generalist **Center** everyone begins on, a **Chrysifier** maker's path for
    crafters, and shared **bridge** mutations where neighbouring clusters meet.
- **You drift; you don't pick.** The skills you use pull you toward the clusters
  they suit — swing a sword toward Colossus, strike unarmed toward Ravener, sneak
  or shoot toward Stalker, cast toward Ethereal, sway others toward Zealot, raise
  companions toward Manifester, ply a craft toward the maker. Grow a cluster deep
  enough, along its prerequisite spine, and you earn its single towering **apex**
  transformation — Living Carapace, Colossus Form, Discorporation, Apex Predator,
  Chameleon Skin, Radiant Avatar, Paralytic Field, Translucent Body, Brood Mother.
- **A louder voice.** Those who walk the Zealot path can amplify their rallies and
  war cries, and the rarest can loose more than one battle-shout in a single breath.
- **The world changed with you.** Every creature now carries a mutation kit fitting
  its nature (wraiths are ethereal terrors, golems unmoving colossi, great serpents
  venomous ambushers), the fiercest bosses wear their kind's apex, and machines —
  untouched by a biological plague — mutate not at all. And every existing character
  has been carried across onto the new graph as what their history made them (see the
  entries below).

Type <ansi fg="command">help mutations</ansi> or <ansi fg="command">help dogmud</ansi> to see the ring you now walk.

## 2026-07-12 — The Opened are remade (player mutation migration)

- **Everyone steps onto the new path of change.** With the Chrysalis reshaped into
  its true form — a ring of nine clusters grown through how you live and fight —
  every existing character has been carried across from the old scattered mutations
  onto the new graph.
- **You arrive as what you were becoming.** The Chrysalis reads your history and
  sets you on the cluster your deeds already pointed toward: those who kept a stable
  of companions begin as broodmasters, deep casters as ethereal adepts, unarmed
  fighters as ravening predators, master crafters on the maker's path — and those
  who kept their options open stay adaptable at the Center. No one is handed an apex;
  you arrive *near* your calling and grow the rest through play.
- **A fresh start, honestly given.** The old half-formed mutations are gone; what you
  receive is a true starting point in a system where everything is earned through use.
  Type <ansi fg="command">help mutations</ansi> to see the ring you now walk.
- *(Under the hood: history-based classification of every account into a cluster seed
  (spec §3–5), a versioned, idempotent, backed-up 0.14.0 migration verified end-to-end
  against copies of real accounts; help + README reframed around the graph. Seed ranks
  are provisional, tuned in the balance pass.)*

## 2026-07-12 — Creatures come into their own (NPC mutation kits)

- **The world's monsters have grown into the new order of change.** Undead,
  elementals, and the stranger things that stalk the wilds now carry coherent
  sets of mutations that match what they *are* — a wraith is a truly ethereal
  terror, a golem an unmoving colossus, a great serpent a venomous ambusher.
- **Ghosts are ghosts again.** Wraiths, spectres, and the elementals that drift
  between blows are once more hard to touch and harder to hold, their nature
  written in the mutation graph rather than left to a single trait.
- **Named terrors are properly terrifying.** The apex predators, wardens,
  queens, and the Foldweaver himself now wear their kind's ultimate
  transformation atop their natural gifts — the fights that matter hit back like
  they should.
- **Even ordinary beasts feel true to type.** Wolves rend, cats stalk unseen,
  boars and bears bull through — each carries a small, fitting touch of the graph.
- *(Under the hood: curated cluster kits on ~20 monstrous/magical species +
  bespoke apex overlays on 34 curated bosses; a coherence test locks every kit to
  a live, cluster-anchored mutation. Kit ranks are provisional and will be tuned
  in the balance pass.)*

## 2026-07-12 — The old mutations fade (NPC mutation migration)

- **The Chrysalis stops offering its old, half-formed gifts.** The graph of
  mutations you can grow into is now exactly the designed clusters, bridges, and
  central paths — the scattered legacy mutations that used to surface at random
  have been swept out of the pool entirely, for creatures and characters alike.
- **Beasts and monsters carry sensible traits again.** Every creature that used
  to be born with one of the retired mutations now carries its nearest true
  equivalent (or simply goes without), and the species themselves — from wolves
  to wraiths to elementals — have been re-fitted the same way.
- **Living things still change as they grow.** A creature that mutates in battle
  can still shift the way it fights, but now it drifts toward a role that matches
  the *kind* of power it is growing into — the brute toward the front line, the
  will-touched toward the casting arts.
- *(Under the hood: retired 34 legacy mutations + 6 dead active abilities;
  repointed all mob/species mutation references; re-based the mob archetype-shift
  onto the cluster graph. Part of the 0.14.0 clean-break with the player
  migration.)*

## 2026-07-12 — The ironhide's path: hide, reflect, and carapace

- **The tank has a mutation home now.** Those who would rather endure a blow than
  avoid it can grow a hide that fights back.
- **Thick Hide** — leathery integument that turns aside blows meant for softer
  flesh.
- **Reflect Skin** — a retaliating skin that lashes a share of every blow back
  into whoever struck you. It comes in several forms — barbed, molten, frostbite,
  voltaic — and **which one the Chrysalis grants you is decided by the moons on
  the night it wakes.** You cannot hold two at once, and those who watch the sky
  may learn to time what they become.
- **Regrowth** — torn flesh that knits itself closed even in the thick of a
  fight.
- **Chitin Plating** — overlapping beetle-shell plates and the muscle to carry
  them, at the cost of some quickness.
- **Living Carapace** — the apex: a thick, self-repairing living shell with
  tremendous armor that hurls attackers' blows back at them and draws every
  enemy to strike you first.

## 2026-07-12 — The broodmaster's path: the Manifester

- **Summoning has a mutation home now.** Those who bind creatures to their side
  can grow into true broodmasters as the Chrysalis reshapes them.
- **Sustaining Presence** — the conviction it costs to keep a companion at your
  side eases the deeper this grows, so you can field more of your brood at once.
- **Hive Mind** — a shared nerve-web lets you hold more companions in mind than
  any lone summoner could.
- **Symbiotic Bond** (and the Spirit Tether and Beast Bond bindings) — your vigor
  flows out along the bond; the creatures you keep fight harder and endure longer
  for being yours. (This strengthens them in its own right — it does not simply
  double up the rally and warcry effects your shouts already share with them.)
- **Brood Mother** — the apex of the path: sustaining your brood costs almost
  nothing, you can hold a whole swarm, and should you ever be left with no
  companion at all, your body simply births another. You are never without your
  children.

## 2026-07-11 — The maker's path: the Chrysifier

- **Crafting now shapes what the Chrysalis makes of you.** A new path has opened
  for those who live by the forge, the loom, and the reagent bench — plying your
  crafts now draws you toward mutations of the self-made.
- **Provident Hands** — an uncanny knack for the getting and making of things:
  you turn up more when you forage, recover more from what you salvage, and
  waste fewer materials at the workbench.
- **Walking Chrysalis** — your body becomes its own workshop. You can craft
  anything, anywhere, needing no station and no tools.
- **Faithwrought** — your conviction in your craft becomes a physical force:
  the things you make come out finer, and your reinforced frame hauls far more
  than most could carry.
- **Homunculus** — the final work of the self-made. You forge a living copy of
  yourself — a boss-tier twin whose might grows with how much you've mastered
  your crafts — and it fights at your side. Sustaining it claims nearly all your
  conviction; it is, in truth, the only companion you'll have room for. If it
  falls, you forge it anew.

## 2026-07-11 — New chrysalis powers: venom, cocoon, and wings

- **Venom Coat.** Those whose bodies have turned toward the predator can now
  flush their weapons with their own burning venom on command — for a short
  while every blow you land bites far deeper. Working the venom up draws on the
  same readiness your other special moves share.
- **Cocoon.** A rarer path lets you fold inward and snap a hardened shell shut
  around yourself: for a few rounds the world's blows barely reach you, and
  whatever you were fighting loses sight of you entirely. A powerful way to
  break a bad moment — but sealing yourself away costs you that moment.
- **Winged Flight.** Go light enough — hollow your bones — and grow a tail for
  balance, and great wings may unfurl. Flight is always with you once it comes:
  you strike down at earthbound foes and are far harder for them to touch, you
  break away from fights almost at will, and you glide over terrain so travel
  barely tires you. Against others on the wing, the advantage cancels. Your
  hollowed frame, though, bruises more easily.
- **Fix:** Ironhide-style protective draughts that toughen your hide against
  physical blows now actually do so — a long-standing bug had quietly ignored
  their armor while honoring their other effects.

## 2026-07-11 — Companions cost conviction, not a headcount

- **Summoned and raised companions now draw on your conviction to stay in the
  world.** The old rule — a flat number of pets tied to your manifestation
  skill — is gone. Instead, every creature you bind holds a share of your
  conviction for as long as it lives, and mightier creatures hold more. Since
  conviction is also what fuels your spells, this is a real choice: each pet at
  your side is conviction you can't spend warding, healing, or blasting. A
  menagerie or a spellbook — lean whichever way you like.
- **Deepen the calling to field more.** Raising your manifestation skill eases
  what each companion costs you, and a manifester who has reshaped themselves
  toward the summoner's path pays less still — enough to march a whole brood and
  keep power in reserve. The most devoted can hold a formidable host.
- **The body-bound need not apply.** A warrior who has hardened into pure flesh
  finds their conviction runs shallow, and a brood simply won't fit — the pull
  between raw body and inner conviction is now felt at the summoning circle, not
  just in the spellbook.
- **A stronger corpse still makes a stronger servant** — for the same cost — so
  it pays to raise your undead from the mightiest remains you can find.

## 2026-07-10 — Mutations change how creatures fight

- **A creature that mutates mid-battle may fight differently afterward.** A
  wolf that sprouts extra arms stops circling and starts brawling; something
  that slips partway out of the physical world stops trading blows and starts
  channeling; a beast that shrinks doesn't get meeker — it gets sneakier.
  Watch for the change in its bearing — the fight you started may not be the
  fight you finish.

## 2026-07-10 — The wild wakes back up

- **Hostile creatures attack on sight again.** A bug dating to mid-May had
  quietly left every aggressive creature in the world passive when you walked
  in — wolves, bandits, sewer dwellers, and worse would only fight if provoked
  first. That's fixed. Walking into the wrong room is properly dangerous
  again; travel accordingly.
- **Ambushers ambush, and lookouts think twice.** Lurking predators — adders,
  stalkers, cave lurkers and their kin — now strike from hiding rather than
  charging into the open, and sentries size you up before starting a fight
  they can't win; they'd sooner raise the alarm. Keep your eyes open in
  tight country.

## 2026-07-08 — Newbie zone rebuilt, gear trading, and combat/quest fixes

### The first hour (Pothole Coulee)
- **Quest-givers can talk again.** Seven of the newbie zone's quest-givers — the
  ones running the wash, the mines, the marsh, the hunt, the grove, the standing
  stones, and the canyon — had gone silent and could neither hand out nor close
  their quests. All seven are back. If a spoke seemed impossible to start, try
  again.
- **You are only asked your name once.** Creating a character no longer asks for
  a name a second time (and no longer refuses the name you just chose). Your
  login name is your character name.
- **Looting is taught where you first need it.** After your first real kill in
  the wash, the game tells you to loot the corpse (`loot corpse`, or
  `get all corpse`), and the town explains that a fallen foe's gear rides on the
  body until you take it.
- **A livelier welcome.** The opening "void" is shorter and to the point; the
  town's three orientation stops (school, shop, inn) now react in-character when
  you visit; the tutorial also teaches picking things up (`get`); and the guide,
  trainers, and clerics all read cleaner.

### Help that matches the game
- **New `help conviction`** explains the third resource pool most games do not
  have. **`help stamina`** and **`help health`** were rewritten to match how
  combat actually works now — and to stop claiming you drop your gear when you
  fall (you keep it). **`help death`** is honest that a new character's deaths
  are a grace period that fades. **`help dogmud`** and the crafting guides now
  point to the real world (Pothole Coulee, Thornwall, New Plymouth) instead of
  an old test town.

### Shops & gear
- **Merchants now buy and resell affix-scaled gear.** The stat-boosted gear you
  bring back from instanced zones can finally be sold, and its price scales with
  the power rolled onto it. Shops relist what they buy for other players.
- **Corrected item values.** Dozens of pieces of gear that were priced at zero
  now carry a sensible value, and the pinnacle craftables are priced to match
  what they cost to make.

### Combat & world
- **No more phantom knockdowns.** Trip, bash, kick, gore, and similar moves no
  longer claim to knock a target down when they did not actually land the
  takedown (for example, against something already grappled or prone).
- **Bounty hunters stop multiplying.** Hunters dispatched after you no longer
  pile up into a crowd across server restarts.
- **Fairer first-spoke bosses.** The bandit tower crew and captain that cap the
  first combat spoke were under-strength; they now put up a proper fight.
- **Items read more naturally.** Quoted and multi-word item names, and taking a
  single item out of a multi-word container, now resolve the way you would
  expect.

## 2026-07-08 — Hotfix: looting corpses with `get`

- **`get` now loots corpses the way you'd expect.** `get all corpse` sweeps
  every item and all the gold off a kill, and `get <item> corpse` takes a single
  named item — the same phrasing you already use for bags and containers.
  Previously only `loot corpse` and `get <item> from corpse` worked; the shorter
  forms silently did nothing or claimed they couldn't find the corpse. Those
  older forms are unchanged and still work.

## 2026-07-07 — Banks in every town, one-word spells, and a smoother bench

- **Every proper town now has a bank.** New counting houses open in Greenford,
  the Confluence, Hartcharn, and New Plymouth — deposit gold and store items
  without hauling everything back to Stillwater or Thornwall. Pothole Coulee's
  strongbox now takes item storage too.
- **The starved crafts finally have shops.** Enchanters and jewelers now trade
  in every proper town (they used to be a one-of-a-kind rarity), and Greenford
  and the Confluence have their own smiths at last. Each new shop keeps its
  crafting station on-site, so you buy the materials and work them at the same
  bench. Look for the new artisan rows and market clusters.
- **Cast and craft with a single word.** Every spell and every recipe now
  answers to a short one-word name — no more hyphenated mouthfuls. `cast heal`,
  `craft dagger`. The old full names still work, and the `spells` list shows you
  each short name.
- **A smarter crafting bench.** Bare `craft` now lists only what you can make
  right now, and `craft list` is sorted into Ready / Missing / Locked so you see
  at a glance what you're short on. At a station, crafting pulls the materials it
  needs straight from your storage — and the new `stow` command dumps all your
  crafting components into storage in one go.
- **Two new heights to climb.** Master every profession and you earn the title
  of **Grandmaster**; drive your raw skill total to the very top and you become
  a **Demigod**.
- **The web client shows off your best gear.** The equipment and inventory
  panels now render unique painted icons for the legendary endgame pieces — the
  pinnacle crafts, the Crash Site relics, and the arena and elemental-oasis
  prizes — instead of generic silhouettes.
- **The two hardest instance fights got a fair, graduated ramp,** tuned so a
  well-geared Meirok-and-companions can win them without it feeling like a wall.
- **Fixes.** Items whose names end in a container word (like a "…Bandolier") can
  be picked up again with `get`. Purchased potions carried in a bandolier no
  longer rot, and it attunes faster. A handful of low-tier enemies no longer drop
  their weapon on every single kill. The leaderboard no longer lists practice
  bots.

## 2026-07-06 — The guardians learned to fight back

- **The Crash Site's constructs are no longer stat-sponges.** The
  Warden-Prime and the Core Guardian now fight with intent. Watch the
  Guardian's core: when it flares white-hot, the whole room is about to be
  scoured — and the only thing that stops it is a thrown flashbang or a
  disrupting spell landed in that heartbeat. A plain knockdown will not do
  it; bring the right tools or brace for the blast.
- **It calls for help, and each helper has a job.** A Repair Frame wakes
  from the wall to mend the Guardian — cut it down or the fight never ends.
  A Grapnel Warden seizes one of you in a servo-lock; tear it apart to free
  your ally. A Hull Sweeper hurls your conjured companions clean out of the
  chamber, leaving you to face the thing yourselves.
- **And it feeds.** The Guardian drains the life from everyone in the room
  to recharge its core — telegraphed, and interruptible by the same tools.
  Spend your grenades on the drains, or save them for the discharge; you
  will not have enough for both. This is a fight for a coordinated party
  that reads the tells and plays the mechanics, not a race to out-hit it.

## 2026-07-05 — The pinnacle crafts: nine legends, and the one who makes them

- **Veyra Coil-Tongue keeps a workshop at the Confluence.** She is the
  finest artificer alive — exacting, expensive, and with no time for
  strangers. Show her something you crafted with your own hands, a true
  masterwork, and she will hear a commission. One at a time.
- **Nine works, each the best of its kind.** A sentient blade that hungers
  as it kills; a bandolier that keeps its potions alive against your pulse;
  a bottomless pack; a shield that answers a blocked blow by staggering
  everyone who deserved it; a barbed battle-harness; a necklace of caged,
  seething growth; boots quick as quicksilver; a staff that sings a hollow
  choir; and the Phial of Second Birth — a draught that unmakes your
  mutations and grants a single new one, pruned to the rare, and which you
  may commission again.
- **The price is everything you have.** Each commission wants the rarest
  reagents in the world — foraged in the far zones, torn from endgame
  bosses, or spun in a newly-found cave of folding-space spiders — plus
  components you must craft by your own hand across a half-dozen
  disciplines, assembled at Veyra's stations, and a staged fee in gold that
  would ransom a town. The god-touched might gather all nine; a determined
  master might earn a few. That is the point.

## 2026-07-03 — Boats on the water: ferries, factors, and the living trade

- **The boats are running.** Three vessels now work the waters on regular
  sailings: the *Lakewind Packet* between the Stillwater pier and the New
  Plymouth quays, the *Grey Heron* down the river to the Confluence, and
  the old *Broadbeam* between the Confluence and the capital. Find the
  agent at any of the three docks, ask for passage, and name your landing
  — fair rates, dry benches, no walking. Miss the boat and the agent will
  tell you when she ties up next; the water keeps its own schedule.
- **You will not ride alone.** Trade factors work the same sailings —
  laden handcarts up the gangplank, tally-slips, and vendor rounds at the
  far end. Watch one work a port and you will understand where the goods
  in the market stalls come from.
- **The markets have opened to each other.** Lake goods now turn up on
  capital shelves, river catch travels north, and city steel and glass
  reach the lake town — in honest small quantities, priced by the same
  supply and demand as everything else. Buy where a thing is cheap, sail
  it to where it is dear, and the margin is yours; the factors are
  already doing exactly that.
- **The cities have learned to keep stores.** When shelves fill, surplus
  goes into the warehouses; when someone buys a market bare, the next
  boat and the warehouse between them quietly put it right. Make a run
  on a town's stock and watch how the town answers.

## 2026-07-02 — Beneath the capital: the New Plymouth Sewers

- **Every city has a second city below it.** Three ways down have opened
  around New Plymouth — a pried drain-cap in a tanning yard, a gutter-grate
  on a swept street corner, a loose grate in a dockside alley — for those
  who look closely at the things a city walks over.
- **The working tunnels.** Brick vaults, lamp-niches, a junction where three
  flows meet — and the vermin you would expect, plus a few things the
  Chrysalis has made stranger. A tosher named Tam works these channels and
  will talk to a polite visitor. Ask him about his tunnels. Ask him what he
  has found. Ask him, if you must, about what is below — and notice what he
  will not say.
- **The deep ways.** Past an old stair, the brick stops and something much
  older begins — stonework no colonial hand laid, and things living in the
  dark that have never seen a lamp. The deep is not the tunnels; go carefully,
  and mind anything that sheds scales the length of your hand. Somewhere down
  there, patient explorers may find more than one thing the city above has
  forgotten it was standing on.
- The sewers connect to places you already know in ways you may not expect.
  Water goes somewhere. So does everything else that moves unseen.

## 2026-07-01 — The Eastern Arc: the road to the end of the world

- **A hidden road climbs east into the mountains.** Somewhere past the vale
  south of New Plymouth, a searching eye can find a branch off the known way
  that the maps do not mark — the Cascade Pass Road, a lonely high road for a
  seasoned adventurer, with a lone survivor at its foot who will tell you, if
  you ask, that you should turn back.
- **Beyond the pass lies the Eastern Highlands** — a dead, wrong country where
  something vast and old and *made* has broken up through the ground, and the
  air itself bites at anyone who lingers. Its creatures are no joke, its warden
  is worse, and at the very end of the road stands a sealed door that opens for
  one thing only.
- **The Disc.** A short trail of clues — an old reliquary, a scholar's cottage,
  a marked map — lets you turn a dead relic into the key that door was waiting
  for. Anyone can walk this trail; the disc is yours to earn and yours to keep.
- **The Crash Site — the hardest thing we have ever built.** Past the door lies
  a buried place that was never meant for hands like yours: a true endgame
  dungeon for a coordinated party of fully-realized masters and their
  companions. Pay a scavenger at the threshold to wake it as deep as your coin
  dares; the more you rouse, the deadlier it gets and the richer it keeps. Trap
  corridors, degraded machines that still bite, tanks and wardens of grey metal,
  and two guardians that will end an unready party. And at its heart, an answer
  — to a question the whole world has been asking without knowing it. Come back
  changed. Some do not come back at all.
- **New this arc:** inside the buried place, the gifts of the Chrysalis fall
  quiet — your mutations and your belief-driven power are pressed flat, and you
  fight with your own two hands. Somewhere in the deep, a rare catalyst can
  *unmake* every mutation you carry, back to nothing — and what grows back
  afterward comes back hungrier, with a far better chance at the rarest gifts. A
  true remort for those who chase the perfect loadout. The place also yields the
  first of a new tier of legendary crafting reagents, and relic gear to match.

## 2026-06-30 — The road east: Greenford opens

- **A new road runs east from the Confluence.** Past the temple city's east
  gate, the East Road climbs onto dry wheat plateau, through a waypoint village,
  and down to a river crossing — an open, unhurried leg with its own travelers
  and drovers, wild plums and gleaned grain to forage, and an old waystone at
  the field's edge that no one can quite explain.
- **Greenford — a quiet university town — is now open.** Across the bridge on
  the east bank lies a whole small city to wander: a working riverfront with a
  bridge-warden and a mill, a modest town center with a bookshop and the
  Cartographer's Rest inn, the university and its library up the hill, the
  residential streets behind the college, and the road running on west toward
  New Plymouth. Dozens of townsfolk with their own trades, talk, and small
  lives.
- **New questline — The Surveyor's Report.** A scholar at the university is
  certain a retired surveyor saw something out in the eastern country and buried
  it in a report that says nothing at all. Read the filed survey in the archive,
  earn the scholar's introduction, and seek the surveyor out at the quiet end of
  the residential streets. What he finally tells you points east — into the
  broken highland country, toward a thing he will not name.
- **The world is bigger, and older.** Careful travelers will notice the same
  faint mark recurring on the university's oldest maps, unexplained; and the
  road at the town's western edge gestures on toward the capital, a journey for
  another day.

## 2026-06-29 — Newbie-area fixes (from a final playtest pass)

- **The Awakening rite plays out before it finishes.** Previously the "quest
  complete" message appeared the instant you began the rite, with the whole
  ceremony playing afterward. Now the ceremony runs first — your mutation
  settles in at the moment of change, and the completion lands as the closing
  beat.
- **Your first forged dagger teaches you at the right moment.** The "type
  wield dagger" prompt now appears when the blade is actually finished and in
  your hands, not while it's still on the anvil.
- **Mutations describe their effects correctly.** A few mutations showed their
  upsides backwards (e.g. a stamina-recovery boost reading as "slows your
  stamina", or a health bonus reading as "thins your reserves"). They now read
  in the right direction.

## 2026-06-29 — Login & web-client polish

- **The login screen reads more clearly.** The word **"new"** on the username
  prompt is highlighted in green so first-timers see how to begin, and every
  yes/no prompt now shows **y in green and n in red**.
- **The email step explains itself.** Signing up, the optional email prompt now
  says it's used only to recover your account if you forget your password —
  never shared, never spammed — and that you can press Enter to skip it.
- **Web client snaps back to the newest text when you act.** If you scrolled up
  to re-read something and then moved (or typed any command), the view now jumps
  back down to show the room you just entered instead of leaving you in the
  backlog.

## 2026-06-29 — Newcomer guidance: gear, and a clear "no task" answer

- **You learn to check and ready your gear when it first matters.** After the
  Awakening Rite, Hadwen now prompts you to look at what you carry (`inv`)
  before sending you down the two roads, and the first time you forge a dagger
  for Smith Rusk the game tells you to `wield` it and check your pack before
  reporting back.
- **Asking an NPC for work gives a straight answer.** `ask <someone> quest`
  (or task / job / work) on a townsperson with nothing for you now replies "I
  have no task for you right now." instead of an unrelated line, so you're not
  left wondering whether you missed a hidden quest.

## 2026-06-29 — Newcomer wording polish

Cleric Hadwen now greets newcomers with "new to Gaius?" and names Pothole Coulee
rather than assuming you know the word "coulee", and the commands he points you
to (ask hadwen begin, ask toke footing, ask esk passage, mutations, skills,
status) are highlighted consistently. The Pacifism Aura mutation's description
reads more clearly, too.

## 2026-06-29 — Small fixes: selling, the skills list, and the market stalls

- **Selling is more forgiving.** `sell <merchant> <item>` now works — if you
  include the shopkeeper's name out of habit (the way you do with `give`), it's
  no longer mistaken for part of the item name.
- **The `skills` list now says what each skill does.** A short line under each
  skill spells out its use — and Search's line notes that **foraging** trains it,
  so it's clear there's no separate "foraging" skill to look for.
- **Market Row stalls** now make clear they're an unattended honor-system
  display, and point you to a tended stall (Smith Rusk at the forge) for actual
  buying and selling.

## 2026-06-29 — Web client: the sound menu now closes

The Volume Controls panel (the 🔊 icon) could be opened but not obviously
dismissed, so it sat there blocking the screen. It now has an **× close button**,
**closes when you click anywhere outside it**, and is sized to fit smaller laptop
screens (clicking the 🔊 icon again still toggles it too).

## 2026-06-29 — Clearer feedback: completion banners and mutation effects

- **Quests handled by NPCs now announce themselves.** A few quests that were
  completed for you by an NPC at the end of a scene — most notably the Awakening
  Rite — finished silently, with no "quest complete" banner and (in some cases)
  rewards applied quietly. They now show the same completion banner as every
  other quest.
- **The `mutations` command tells you what your mutations do.** Alongside each
  mutation's description, you'll now see plain-language lines for its actual
  effects — what it grants and what it costs (e.g. "You see clearly in the
  dark.", "Dulls your Charisma.") — so you're not left guessing at the mechanics.

## 2026-06-29 — Choose your way in: a start tailored to how much you already know

Make a new character and Gaius now asks one question — how much of this kind of
game you already know — and shapes your opening around the answer.

- **New to text MUDs?** A short, private tutorial walks you through the basics
  one at a time before anything else is asked of you: looking around, moving,
  reading your stats, using the help system, checking what you carry, and
  talking to someone. Each step waits for you to try it. Then you step into the
  world proper for the Awakening — and once the pool wakes your first mutation,
  the cleric explains what mutations are and the one rule that surprises
  everyone: there are no levels and no experience here. You grow by *doing* —
  use a skill and it sharpens. Out in town, the crier shows you how to talk to
  other real players.
- **New to DOGMud but not to MUDs?** Straight to the glowing pool and the
  Awakening, same as before — no hand-holding you don't need.
- **A veteran?** Skip all of it. You arrive in the city already Awakened, mutation
  and all. (Change your mind? Type `tutorial` to visit the newcomers' pool.)

## 2026-06-29 — Smoother first hours: turn-ins, the way out, and guides who keep their posts

A pass over the new-player experience, driven by playtest feedback — fewer dead
ends, more ways to do the obvious thing.

- **Hand it over and it counts.** When a quest asks you to bring something to
  someone, you can now simply *give* the item to them to complete the step — you
  no longer have to hunt for the exact thing to *say*. (Both work: give the item,
  or ask about it while holding it.) This was missing on the very first forge
  quest, where handing the finished dagger to the smith left the task stuck; that
  and delivery quests across the world now resolve either way.
- **The give command understands full names.** `give dagger to Smith Rusk` now
  works just as well as `give dagger Rusk` — multi-word names no longer trip it
  up.
- **No more silent doorways.** Leaving the starting coulee for the wider world no
  longer drops you into the city with a blank screen — you arrive to a full view
  of where you've landed. And the gate-warden now keeps his post at the arch
  around the clock, so the way out is never closed or unattended.
- **Guides who are actually there.** The town crier now works the square at every
  hour, so newcomers who arrive in the evening or at night always have someone to
  set them on their footing — and he'll point you toward the smithy when you're
  ready for it. The square's notice-post can now be examined by name, too.
- **One completion notice.** Finishing a quest now shows a single "completed"
  banner instead of a doubled one.

## 2026-06-27 — The Confluence complete: the temple, the undercroft, and the road on

The tri-city is finished. Where four districts opened last time, the whole of the
Confluence is now open to walk — the temple at its heart, the deep beneath it, and
the working quarters out to the city's edge.

- **The Processional.** A ceremonial avenue runs from the civic square to the
  water, and a causeway carries you out over the joined rivers to the temple
  island. A historian keeps the Hall of the Founding and the city's official
  account; the symbol cut over the temple doors is older than the doctrine beneath
  it, and a Margin scholar sits at the portico copying it, stroke by stroke.
- **The Temple of Confluence.** The public temple — a nave, side chapels for each
  of the three rivers, a reliquary, and at its heart the great hall built over the
  grate where the three waters become one beneath the floor. The Keepers keep the
  rite here, and they keep the count at three.
- **The Cloisters & Archive.** Beyond the warded door, the inner temple and the
  senior Keepers: Aldric, who has read the building records and made his peace
  with what they say; Brother Cael in the archive, who has not; Prioress Crane,
  who believes with her whole self. Win your way in and the temple's own records
  will show you what it was raised upon.
- **The Undercroft.** And below it all, the deep — levels of pre-Founding stone
  the temple was built over and would not explain, an ancient ward still keeping
  its threshold, and a sealed chamber with a carving of an older sky.

**A new quest — The Undercroft.** The thread from the Margin Notation runs down
into the dark. Earn the leave to descend, pass the ward, and see for yourself what
the founders built upon. What you do with the proof is yours to decide: carry the
truth out to the Margin, or keep the Keepers' confidence. The answer the city has
kept is not a comfortable one — and it points on, north and older, to somewhere
this road has not yet reached.

- **Craftsmen's Row & Residential.** The lived-in working quarter — a craft row,
  a daily market, a baker, ordinary homes. A riverman's wife counting the days
  till her husband is back off the water; a retired toll-clerk who remembers every
  figure the city has forgotten.
- **The East Gate & the Brennside.** A bridge over the eastern river to the far
  bank, a travelers' gate and inn, and the road running on east toward Greenford
  and the wider world — for another day.

The Confluence is whole now: river waterfront, civic heart, scholars, temple,
undercroft, and the gates out — the keystone of a long mystery, and a real second
city to walk.

## 2026-06-26 — The Confluence: a city where three rivers meet

The south road runs on. Past Amber Valley the dry country gives way to **River
Road**, a quiet river-valley leg where the land turns green and a river gathers
itself alongside you — a barge landing, a three-house fishing village, an old
waystone, and a bluff where a second river joins the first below. Pilgrims walk
this road south, and at its end a gate that was long barred has finally opened
onto **the Confluence** itself.

The Confluence is a tri-city: three rivers — the Aldren, the Brenn, and the
Solt — come together here, and a temple-city has grown up around the meeting,
built on the island where the waters join. Four of its districts are open to
walk now, the first of many to come:

- **The Landings.** You arrive at the working river-ward waterfront — barge
  docks (the barge still runs downriver to New Plymouth), a fish market,
  warehouses, a chandler, and an overlook where all three rivers and the temple
  island open out before you. The dock folk are pragmatic river-trade people who
  measure you by whether you're good for the work.
- **The Long Quay.** The prosperous trade waterfront: a long river market, guild
  halls, counting houses, a spice quay where goods come up from the south. And a
  quiet scrivener who keeps the old charts, and has noticed they don't agree.
- **Tri-Cross Square.** The civic heart — the great square, the Three Waters inn
  (with rooms upstairs), the Municipal Hall and its old river-map on the wall.
  Look closely at the city's older stone and you will start to see a strange
  carved mark — the same shape the newer buildings wear as fashionable ornament,
  though no one seems to remember it ever meant anything.
- **The Scholars' Quarter.** The home of the Margin: a quiet community of
  scholars who keep the old records and ask the questions the official account
  would rather were settled.

**A new quest — The Margin Notation.** An old scholar named Quist has spent his
life on a question everyone else considers answered: how many rivers meet at the
Confluence? Everyone says three. The oldest surveys do not agree. Examine the
three disagreeing records he sends you to — a water-damaged chart in a
bookseller's shop, a scrivener's old copies on the quay, the city's own map in
the hall — and bring back what you found. The answer is not a comfortable one,
and it points somewhere deeper: under the temple, into the stone the founders
built upon and would not explain. (The temple and its undercroft are still to
come.)

Plus a polish pass on the new waterfront: clearer directions from the locals, a
few maps and rivers pointing the right way at last, and a dockside tavern that
will finally sell you a mug of ale and a bowl of broth.

## 2026-06-25 — The road south: Amber Valley opens

The signpost at the Ashwick crossroads has always promised a south road to
"Amber Valley, the Confluence." Now the road is actually there. Walk south and
the country warms and dries as you descend — orchard land thinning to scrub, a
waypoint inn, a shepherd who knows everyone's business, the valley opening gold
below you — until you come down into **Amber Valley** itself.

It is a warm farming town, and the first place in the world that does not flinch
at mutation. Here a change in the body — a "Blooming" — is treated as a gift, not
a curse, and celebrated at the Chrysalis Rite. Every soul you meet wears their
own change with quiet pride: glowing freckles, river-stone hands, a third small
deft hand at the bench. It is the home Davan left, and his father still works
wood in a shop with one stool gone empty.

- **A quarrel worth settling.** Two farms at the valley's dry edge are at each
  other's throats over a cut irrigation channel, and the whole town is sick of
  the shouting. Hear both men out, then end it your own way — broker a fair
  compromise, climb to the foothills and restore the water at its fallen source,
  or settle it cold by the letter of the old written water-right. Each path
  leaves the valley a little different.
- **The dry rim.** Past the farms the land breaks into hot scrub and a cave that
  goes down into the cool dark — sun-lizards on the slopes, paler things below,
  and something at the bottom that dens where the light gives out.
- **Gather as you go.** The orchards and wild vines give up windfall fruit and
  grapes to anyone who stops to forage.
- A quiet grove outside town remembers its most remarkable Bloomings in stone —
  and holds one marker older than the faith itself, worn almost flat, that no one
  in the valley can quite explain.

The city was a beautiful place to walk. Now it is a place with things to do. Five
districts that had no quests of their own each get one, and all four new
questlines pull on a single thread buried under the whole city — the suspicion
that New Plymouth's founding date is a lie, and that the ruling bloodline's
charter, courts, and quarterly tribute all rest on it.

- **The Cooperage Circle** (Crafting Quarter) — a bookseller who asks the wrong
  questions, a shuttered cooper's shop that someone still keeps, and a real
  choice: throw in with the quiet people preserving what the city wrote over, or
  hand them to the bloodline's clerk for a heavier purse. The choice sticks, and
  the people you meet later remember which way you went.
- **The Gallery Cipher** (Temple → Noble Quarter) — a scholar nobody important
  will listen to, a cipher worked into the temple's oldest carvings, and a
  gallery keeper who reads what the lamps above the third painting were hung to
  keep you from seeing.
- **The Pre-Founding Web** (Old Quarter) — down past the flood line, a stone
  older than the colony, carved with a symbol that was never supposed to be
  there. Carry the proof back up to the people who can read it — and mind the
  black water on the way down, because something lives in it.
- **The Tribute** (Merchant → Noble Quarter) — a blade-seller bled dry by a levy
  no one will explain, a permit clerk who hides behind the charter, and a private
  gate you cannot argue your way through. You will not break the bloodline. You
  might still buy one honest merchant a little air.

Each quest stands on its own and can be taken in any order, but a traveller who
follows all four watches the same buried truth surface from four directions. And
the people who have something to ask of you now show it when you stop to talk —
no more guessing who has work and who is only passing the time.

## 2026-06-25 — The Bloom: a habit that costs you

The copper-flower drug that shadows the docks is no longer just something people
whisper about — it is a mechanic with teeth, and so is the toxicity that rides
with it. A Bloom wafer gives a real surge across body, stamina, and conviction
all at once; then comes the crash, the craving, a rising sickness in the blood,
and a body that begins rewriting itself faster than nature intended — old
mutations deepening, new ones stirring. Toxicity now shows on your status and in
the prompt, dulls your eye and your hands as it climbs, and at the worst of it
starts doing you real harm. Push too hard and you are an addict; the back-alley
healer in the Common Quarter keeps a purge for it, brutal and fast where going
cold turkey is slower and meaner.

Paired with it: the **Bloom Trail**, a two-quest chain that starts with one
shaking dockhand and a spent wax wrapper, and runs the supply up from a clean
little draper's shop to a name the watch can almost — but not quite — reach.

## 2026-06-24 — New Plymouth: a marketplace that trades

The capital's districts felt lived-in but thinly stocked. Several now actually
sell: a sundries-seller working the Common market, an almoner taking offerings at
the temple gate, and the Carter's Rise flower-seller who used to just stand there
now keeps a real stall. New small goods move through the quarters, and the
city-wide supply runner keeps the vendors fed — so prices breathe with what is in
stock the way the rest of the world's shops already do.

## 2026-06-24 — New Plymouth: the capital is complete — the buried Old Quarter

The seventh and final quarter of the capital is built, and **New Plymouth is now
whole** — you can arrive by sea at the Docks and walk a living city of seven
districts, from the waterfront up the Long Market to the temple steps, north along
the Processional to the watched Noble streets, and down — beneath all of it — into
the **Old Quarter**.

Below the docks, where a bilge channel slips under a low stone arch, the buried
canal city begins. This is the oldest, poorest, deepest part of New Plymouth:
**Lintel Street** running beside a dead, still canal, ducking under a pre-colonial
stone footbridge; drowned courts and half-flooded hovels where the destitute live
close to the water; and the only warm lights in the dark are the ones a
night-adapted **lamplighter** keeps lit on his endless rounds. He sees everything
that passes the iron door at number 215, and says as little as a frightened poor
man can.

For those who have followed the whispers across the whole city — a Merchant
landlord's hint about an old canal address, a terrified Noble servant's slip about
a delivery house, a too-clean Docks draper and his unnamed supplier — the trail
ends here, at **215 Lintel Street**. Past a heavy at the iron door, seven steps
down, a cold stone room holds the truth of the Bloom trade: the apparatus, the
drain, the empty pallet with its worn iron ring. The operator is still here,
exposed and watched, with nothing left to guard and nothing he can be made to
answer for — some powers in this city you can reach, and cannot touch.

And in the deepest flooded chambers, a relic-scavenger who can feel the gray stone
the colony was built on works the silt for fragments of a city that came before.
Beneath a single massive lintel, carved with eight points and concentric rings, the
oldest secret of New Plymouth waits for anyone who has gathered the threads — a
sweeper's collection, a bookseller's forbidden maps, a doubting novice's recurring
symbol, a Noble gallery's suppressed paintings — to look up and understand what the
Founding story was written to bury.

Seven districts, well over a hundred residents who live, work, eat, sleep, and walk
their own lives across the quarters — the capital is finished.

## 2026-06-22 — New Plymouth: the capital takes shape [building toward the capital — not yet on prod]

Four more quarters of the capital are now built and walkable, and the Long
Market — the city's great spine — runs unbroken from the waterfront to the
temple steps. From the Docks you can follow it east through the **Crafting
Quarter**, into the **Merchant Quarter** at the city's heart, and on to the
**Temple Quarter** at its eastern edge; and from the markets the Processional
climbs north into the **Noble Quarter** and the watched streets of the elite.

**The Crafting Quarter** is where the city is made: a blacksmith who handles hot
steel barehanded, an alchemist, a glassblower who remembers people no one else
will name, a tailor, a tanner, a bookseller beside a dead cartographer's
shuttered shop, and a cooper's lad keeping the door of an abandoned workshop
shut on something. The smith walks across the city at midday to eat with his
sister at her Common-quarter cookshop — one of many small lives that cross the
quarters.

**The Merchant Quarter** is the beating heart — the Central Square, the great
market everyone passes through, ringed by the auction house, the moneylender's
Exchange, the arms row, and the high inn where the well-connected drink. It is
also where the city's quiet power keeps its office: a permit-clerk whose tribute
rounds everyone resents, and a handler named Horst you will learn to fear and
cannot touch.

**The Temple Quarter** is faith, the Archive, and the place the dead return to
the world — and you can now make the Grand Temple your home, so that when you
fall you wake beneath its vault. A warden, a desk-keeper, a canon, a healer who
mends in the light, a doubting novice who sees an old symbol everywhere, and an
archivist who guards a collection no supplicant may enter.

**The Noble Quarter** is cold, expensive, and watched — and in its art gallery,
read against the official history the tour guide recites, the city's real and
suppressed past hangs in plain sight on old canvases, if you know how to look.
The Palace gate at the top of the Processional stays closed; some doors in the
capital are not for you, yet.

The city's economy now moves where you can see it. A tireless runner loads
imported goods at the docks warehouse and walks them through the streets to the
artisans and merchants who need them — the supply of the city made visible,
crossing the great market on its daily round.

And a thread runs under all of it. A reagent that goes somewhere it shouldn't, a
property on a canal-district street that is more than it claims, a delivery-house
no servant will look at directly, a symbol that predates the story the city
tells about itself — follow them, quarter to quarter, and they all point the
same way: down, toward the old buried city, which is still being built. One
quarter remains.

## 2026-06-20 — New Plymouth: the first districts come alive [building toward the capital — not yet on prod]

The capital's gates are no longer just the end of the northern road. The first
two districts of New Plymouth are built and walkable: the **Docks**, where
everything the city eats and wears comes ashore, and the **Common Quarter**,
where most of the city actually lives.

These districts are built people-first — the residents and their days came
first, and the streets exist because those people need them. A dock foreman, a
pawnbroker, a back-alley healer, a tenement matron, two tavern-keepers, a
street-sweeper who hears everything through stone — each keeps a real daily
routine. They wake, work their trade, break for a midday meal at the cookshop,
and turn in at night. Step into a quarter at different hours and you find a
different city: markets busy at midday, the healer's clinic open at any hour
because people don't get hurt on a schedule, and — while the rest of the
quarter sleeps — the taverns still lit and working, their keepers behind the
bar deep into the small hours.

Every door leads somewhere you can walk. Step into a tavern, a clinic, or a
cellar with the same plain movement you use everywhere else in the world, and
the people who work those rooms keep their hours there just as the folk on the
street do.

Two questlines give the districts their first hooks: the **Dock Rat** down on
the waterfront, and the **Street Sweeper's Secret** in the Common. More of the
capital — its crafting quarter, markets, temple, the noble heights, and the old
quarter beneath — is still being built. This is where it begins.

## 2026-06-19 — The road to New Plymouth: the Stillwater→capital corridor

The long stretch of road between Stillwater and the capital is now walkable end
to end. Seven new zones carry you north from Stillwater's gate toward the gates
of New Plymouth, roughly 110 rooms of new country, each with its own character:

- **North Road North** — the highway leaves the marches behind; a tollgate, a
  roadside inn, and bandits working the hedgerows.
- **The Empty Reach** — a long, lonely stretch of dry wilds where the road is
  the only sign of people, and something Reach-touched hunts it.
- **Hartcharn** — a coaching town: posting yard, ferry agent, smithy, general
  store, inn, and tavern.
- **Greywater Flats** — grey river country and a toll-ford where the capital's
  authority first makes itself felt; marsh adders lair in the reeds.
- **Kingsbarrow Vale** — the granary belt that feeds the capital: tithe barn,
  watermill, and a country church.
- **Kilnreach Works** — the capital's industry belt of lime kilns, foundry,
  tannery, and brickfields.
- **New Plymouth Outskirts** — the seedy approach pressing up against the
  capital's east gate, where the road finally ends.

The road is alive. Townsfolk, drovers, ferry agents, tollkeepers, millers, and
gate guards keep it, while thieves and beasts prey on travellers. Inns,
smithies, general stores, and taverns along the way now actually sell goods,
including zone-flavoured stock (a coaching town's harness oil, a mill's flour,
a works-tavern's rough spirits).

Three quests give the road purpose:

- **The Long Road** — carry a sealed capital dispatch the length of the road,
  hand to hand up the official post relay, from the northern toll to the gates
  of New Plymouth. The reward is a name that travels ahead of you.
- **Hedgerow Toll** — an innkeeper's trade is bleeding to the bandits working
  the early road. Clear them out and the road north is walkable again.
- **Adders in the Ford** — the ferryman's passengers keep getting struck in the
  reeds. Put the marsh adder down and the crossing is a kinder one.

New Plymouth proper — the capital itself — is still ahead. This is the road
that leads to it.

## 2026-06-19 — Seasonal weather

Weather now turns with the seasons. Each season shifts the prevailing
conditions and the ambient flavour you feel as you travel the world's outdoor
zones, so the same road reads differently in spring meltwater than in the dry
heat of summer or the cold of deep winter. (Seasonal balance is still being
tuned.)

## 2026-06-17 — Smart action queue: queued actions wait their turn automatically [shipped to prod 2026-06-17]

Web-client triggers can queue an action ("queue at back/front") to fire when
you're able. The queue is now smart about *why* you can't act yet: if you're on
cooldown, mid-cast, out of conviction, or your cast just got interrupted, the
queued action waits and fires the moment it can — you no longer hand-build
trigger conditions for any of that. If it stays blocked too long it quietly
gives up rather than firing stale. Out-of-conviction and interrupted casts are
handled silently (no failure spam); an interrupted cast is re-attempted once.
Trigger conditions are now reserved for genuine choices — HP/SP/CP thresholds,
target, captures — not "can I act right now."

## 2026-06-17 — Pre-push polish (equipment drop + sleeping NPCs) [shipped to prod 2026-06-17]

- **Drop equipped gear in one click.** In the web client's equipment panel,
  choosing Drop on a worn item now unequips it and drops it in a single action.
  Previously it silently did nothing, because dropping only ever looked in your
  backpack — you had to remove the item first.
- **Sleeping townsfolk stay asleep.** NPCs in the sleeping segment of their
  daily schedule no longer emote idle flavor, gossip, fuss with their shop, or
  greet you as you walk in while they're abed. They rest quietly until their
  schedule (or a disturbance — damage, a shout, light) wakes them.

## 2026-06-16 — Pothole Coulee onboarding polish (two feel-test fixes) [shipped to prod 2026-06-17]

Found by the parallel newbie/veteran feel-test of the merged Pothole Coulee zone.

- **"Find Your Footing" now credits browsing, not just buying.** The shop step
  ("see what Trader Onna sells") advanced only when you *bought* something —
  typing `list` (which shows exactly what she sells) did nothing, because the
  `list` command never told the quest engine it had run. `list` now notifies the
  quest engine on a successful merchant listing (the way `buy` already did), so
  browsing a merchant's wares counts. Buying still counts too.
- **`track` no longer says "you don't see any tracks" about a creature standing
  right in front of you.** If the thing you name is in the room with you, `track`
  now gives a clean read of its sign before the skill roll (so Scout Tarn's
  "First Sign" tutorial no longer pairs a failure line with its success
  narration). Matching is keyword-based, so `track hare` finds the "Steppe Hare."
  The tutorial's narration was reworded to read naturally alongside it.

## 2026-06-16 — Newbie-area rework: CUTOVER — Pothole Coulee goes live; Sanctum Basin retired [shipped to prod 2026-06-17]

The new newbie experience is complete and connected to the world. New
characters now begin in Pothole Coulee (the Awakening Pool); the old Sanctum
Basin tutorial zone has been retired.

- **C9 Polish (shipped this cutover):**
  - **Repeatable quests** — a new engine capability (`repeatable` + a per-quest
    cooldown). Each spoke's trainer now offers a small repeatable practice loop
    (cull the wash, brew again, run game, and so on) — modest pay, capped by a
    cooldown, with the real reward being the skill you build doing it.
  - **A living hub** — the eight hub folk now keep daily rhythms: working their
    posts by day, gathering at the Drowned Lantern of an evening, and sleeping
    at night. Overheard conversations pass between the regulars. The cleric and
    the trader keep their posts around the clock so newcomers are never stranded.
  - **Reward + discoverability polish** across the new questlines.
- **C10 Cutover:**
  - **The road out** — a long hike-out trail now descends from the western rim
    of the coulee, across open badlands, into the eastern reaches of Ironwind
    Steppe. The coulee is no longer a closed cradle.
  - **Sanctum Basin retired** — the old tutorial zone, its NPCs, and its trial
    quests are gone. Death now returns you to the Mending Hut in the coulee.
  - **The Low Tunnels endure** — the labyrinth (and the Warren Compact) keep a
    new entrance: a crack in the basalt at the edge of the Northern Road.
  - **Returning travelers** are quietly recognized as already Awakened, so the
    coulee's threshold never bars a veteran.



The Pothole Coulee newbie zone now has all seven spokes built and verified.
Branch-local (`feature+newbie-area`); ships to players at the chunk-10 cutover.
The combat crash fix below is prod-relevant and can be cherry-picked ahead of
the cutover.

- **Spoke G (Ranged & Marksmanship) complete** — the final spoke, on the
  wind-scoured bluffs above the coulee. Marksman Iden teaches the ranged loop:
  take up a sling, reload it, and put a stone into a practice butt down-range.
  Scout Bryn teaches the cross-canyon shot — firing into the next chamber, and
  the rule that a shot target charges you — and hands over a hand crossbow. The
  capstone climbs to a raider overlook and brings down a kiting bowmaster who
  fights the way you now can: at range, on the move. Rewards a permanent
  Perception gain, a hunting bow, and an ammunition stockpile. Twenty rooms
  (plus lateral connector trails that close the outer exploration ring), nine
  mobs, and three quests, verified end-to-end. No new items — it reuses the
  existing ranged-weapon gear.
- **Spoke F (Lore & Folk Tradition) complete** — the social/discovery spoke:
  an outlying farmstead, a ring of standing stones, and an old shrine. Quests
  progress by talking, helping, and searching rather than fighting (with one
  light taunt-to-defuse encounter), and the capstone uncovers a hidden relic
  that hints at a wider, stranger world. Twenty-five rooms, eight NPCs, two new
  items.
- **Combat crash fix (prod-relevant).** Fixed a nil-pointer panic that could
  crash the whole server during combat: a kiting archer whose target leaves the
  room (clearing the archer's aggro) could reach the mob-AI decision step with
  no aggro set and dereference nil. This affects any ranged/archer mob, not just
  the new zone — it is independent of the newbie rework. Guarded and
  regression-tested.
- **Quest engine (builder-facing).** The `shoot` and `reload` commands now
  notify the quest engine, so quests can gate a step on firing or reloading a
  ranged weapon (matching the existing forage/drink/throw/cast hooks).

## 2026-06-14 — Newbie-area rework: Spokes C, D & E [branch-local, not yet live]

More build progress on the Pothole Coulee newbie zone. Lives on the
`feature+newbie-area` branch; ships to players at the chunk-10 cutover, not
before. Recorded here as a dated build log.

- **Spoke C (Alchemy) complete** — the herbalism/brewing tutorial spoke,
  descending south into a marsh. Herbalist Birna teaches the brew loop
  (buy or forage herbs, craft a healing salve at the alchemy bench, drink
  it); Fenwalker Falv teaches throwing an alchemical firebomb — and that
  throwing, casting, and special moves all share one cooldown — plus the
  potion bandolier; the capstone wades a poison swamp to break the Spirit
  of the Swamp for a permanent vitality gain, a stocked kit of brewed
  supplies, and an advanced recipe. Eighteen rooms, eight mobs, a capstone
  potion, and three quests, verified end-to-end.
- **Spoke D (Wilderness & Tracking) complete** — the fieldcraft spoke on
  the open steppe. Scout Tarn teaches reading sign (track a hare, forage
  the scrub); Hunter Delk teaches the hunter's loop — bring down a
  pronghorn for meat, rest rough in the field to recover, and cook the kill
  at a campfire; the capstone breaks a predator pack and its alpha for a
  permanent perception gain, a crafted hide garment, and a hunting kit.
  Twenty rooms, eight mobs (a full canine pack), and three quests.
- **Spoke E (The Folding / magic) underway** — the magic spoke is built
  out structurally: a ruined hilltop observatory, a veil-thin meditation
  grove, and reality-torn scabland where an "Unfolded" aberrant waits. It
  will teach casting, the three channels, willpower, and concentration, and
  grant a first area spell and a heal. Rooms in; NPCs and quests next.
- **Two more reusable quest-reward engine features** (builder-facing):
  quests can now grant a stockpile of items in one reward (`item_info`),
  and the `sleep` verb advances "rest in the field" quest steps. These back
  the Alchemy and Wilderness spokes and are open to all future content.

## 2026-06-13 — Newbie-area rework: Spoke B (Forge) [branch-local, not yet live]

Build progress on the Pothole Coulee newbie zone (replaces Sanctum Basin).
This work lives on the `feature+newbie-area` branch and ships to players at
the chunk-10 cutover, not before. Recorded here as a dated build log.

- **Spoke B (Forge) complete** — the smithing/crafting tutorial spoke that
  climbs west from the hub. Smith Rusk teaches the craft loop (buy stock,
  forge an iron dagger); Survivor Ovell sends you up the talus slope to
  clear it, forage basalt-iron, and learn the component bag and salvage;
  the capstone descends a pitch-dark mine (cast your glow to see) to put
  down a stone-blooded beast for a forged blade, a permanent strength gain,
  and an advanced recipe. 18 rooms, 8 mobs, the basalt-iron material/blade,
  and three quests, all verified end-to-end.
- **Newbies are now taught the light spell.** Cleric Hadwen at the hub
  explains the chrysalis-glow spell every character already carries and
  warns that dark caves and mines blind you until you light one. Ovell
  reinforces it at the mine mouth.
- **Two reusable quest-reward engine features** (builder-facing): quests
  can now grant a permanent stat increase (`stat_info` reward /
  `train_stat` action) and teach a crafting recipe (`recipe_info` reward /
  `learn_recipe` action), both persisted to the character. These back the
  Forge spoke's rewards and are available to all future quest content.

## 2026-06-12 — Loaded-weapon ranged combat

Bows, crossbows, pistols, and slings are now fully playable. The
ranged-combat skill has been revived and governs all aimed-shot
work.

- **`shoot <target>` / `shoot <target> <direction>`** — fire a
  loaded ranged weapon at a target in your room or an adjacent
  room. Cross-room fire does not automatically draw you into melee.
- **`reload`** — chamber or nock a fresh round from a matching ammo
  bundle in your pack (arrows for bows, bolts for crossbows, shot
  for slings and pistols). Reloading shares the special-move
  cooldown, so plan your shots.
- **Five new weapons** at the blacksmith: sling, hand crossbow,
  primitive pistol, hunting bow, and arbalest (Strength-gated).
  Matching ammo bundles available at the same vendor.
- **Perception governs ranged shots** — aimed attacks use your
  keen eye, not raw Strength. The ranged-combat skill scales
  both hit chance and damage as it improves.
- **Archers keep their distance.** Ranged-focused mobs with loaded
  weapons prefer to back out of melee range, reload, and fire from
  cover rather than trading blows up close.
- **Meet them in the wild.** A crossbow-armed watchman now holds the
  Thornwall gate ward, and something with a hunting bow stalks the
  deep marsh near the Black Pool. Improvised swings with a ranged
  weapon now read as the desperate clubbing they are.

## 2026-06-10 — Living weather

The world now has weather — real weather that forms, travels, and dies on its
own, shaped by the terrain it moves through.

- **Named fronts ride the world.** Storms, rain, heatwaves, dust, snow, fog,
  and blizzards spawn over the biomes that breed them (open water feeds storms;
  deserts breed dust and heatwaves; mountains bleed fronts dry) and travel
  zone-to-zone along the world's own connections. A front that drifts into
  hostile terrain starves and fades; one that finds friendly ground intensifies.
- **Rooms show it.** Step outside in a storm and the room name, description,
  and ambient lines all reflect it — rain, thunder, howling wind, or the
  oppressive stillness of deep fog. Severe weather dims the light. Step inside
  and you're sheltered: light weather doesn't register through walls, but heavy
  weather is heard and felt in muted form ("rain drums steadily on the roof",
  "the storm rattles the shutters").
- **`weather` command.** Type `weather` for local conditions including the
  dominant front overhead. Admin and moderator subcommands (`weather status`,
  `zones`, `fronts`, `spawn`, `clear`, `graph`, `rebuild`) let staff inspect
  and steer the simulation.
- **New engine flags.** Biomes can now declare `indoor: true` in their YAML
  (used by weather and any future system that cares about shelter). Mutator
  specs support `outdooronly: true` to skip indoor rooms at render time.
- **Ops note.** The weather geography cache and simulation state persist under
  the server's `plugin-data/` directory (gitignored, not deployed). Fresh
  deploys or a wiped data directory rebuild the graph and reseed weather
  automatically on first boot — this is by design and self-heals without
  intervention.

## 2026-06-10 — Combat verbosity: choose how much fight text you see

New `set combatverbosity` option. Pick one of three levels:

- **`full`** — every swing, hit, dodge, and parry. The default, same as
  before.
- **`medium`** — landed hits only. Avoided swings (dodges, parries,
  blocks) are skipped, so a fast duel stays readable without losing the
  hit-by-hit story.
- **`light`** — one compact summary line per round ("You hit the goblin
  3 times, it hit you once") instead of individual swing lines.

Whatever you choose, the floor rules always apply: you always see deaths,
moves that change your footing (knockdowns, grapples, stuns, disarms),
and every blow that lands on you personally. Fights you're just watching
run one step quieter than your own setting, so a crowded room stays
readable.

## 2026-06-09 — Creatures now fight like the creatures they are

A top-to-bottom overhaul of non-human combat. Beasts no longer punch and wrestle
like people:

- **Natural weapons.** Unarmed creatures now strike with what they actually
  have — wolves and rats *bite*, cats and bats *claw*, boars and (antlered) deer
  *gore*, insects *sting* — instead of generic "punches". The flavor of every
  hit reads true to the creature.
- **No more wolves doing jiu-jitsu.** Four-legged beasts can't use human
  technique moves (grappling, shield bashing, submission holds) — those need
  hands and arms. Beasts instead get a logical moveset of their own:
  - **Pounce** — a leaping opener that knocks prey to the ground.
  - **Maul** — a savaging flurry that leaves deep, bleeding wounds (fanged
    hunters like wolves).
  - **Throttle** — a fanged predator clamps the throat: it saps your stamina,
    bleeds you, and has a good chance to choke off a spell you're casting.
  - **Rake** — a clawed slash that draws blood (cats, raptors, bats).
  - **Gore** — a horned charge that knocks you back (boars, deer, antlered
    beasts).
  - **Hamstring** — a low strike to the legs from fanged or clawed hunters.
- **Predators fight to type.** Wolves hunt as a pack of maulers, big cats stalk
  and pounce, boars and bears are bruisers, vermin harry and dart, and snakes
  strike and constrict (no leaping — they've no legs for it).
- **Monsters that *are* humanoid still wrestle.** Goblins, skeletons, and the
  like keep their grapples and weapon work — they have hands — so a feral
  swarm still feels distinct from a wild beast.
- **The hungry dead drain life.** Wraiths and spectres mostly hurl their spells
  but will occasionally leech your vitality to mend themselves; vampires drain
  more readily. Each drain bleeds the victim and heals the drainer.

Targeting, basic attacks, and humanoid combat are unchanged — this only makes the
*creatures* feel right.

## 2026-06-09 — Consistent capitalization for names & titles

Names and titles now use one consistent, polished capitalization everywhere —
NPCs, items, rooms, spells, and your own character title. No more "human
Ascendant master" or a mix of "Temple Priest Olen" and "temple priest olen" on
different screens: it's smart Title Case throughout (with small connecting words
like "of"/"the" kept lowercase, so it reads "Captain of the Guard"). Behind the
scenes a guardrail keeps it that way — new content with sloppy casing is caught
at startup. Targeting is unaffected (you can still `attack temple priest` or
`get iron sword` in any case).

## 2026-06-09 — Bug sweep: sleep, town-square map tiles, salvage message

- **You can sleep again.** The `sleep` command was failing outright (the
  underlying "sleeping" effect was missing from the world data), so it would
  error instead of putting you to rest. Sleeping now works — 5× rest regen, with
  the usual wake-on-anything — and the command no longer spits an internal error
  if something ever does go wrong.
- **Town-square map tiles show their proper symbol.** Rooms authored with a
  custom map symbol/legend (e.g. a Townsquare "T") were being drawn with the
  generic biome glyph instead. Per-room symbols now take priority over the
  biome, matching the zone map.
- **Salvage tells you which corpse vanished.** If a corpse you were salvaging
  disappears before you finish, the message now names it again ("The <creature>
  corpse is no longer here.") instead of a generic line.
- Under the hood: closed a couple of rare server-side data races in the
  text/ANSI rendering path (no visible change in normal play).

## 2026-06-09 — Fix: a merchant who won't buy your item now says so

Trying to `sell` something to a merchant who is present but won't buy it — it's
the wrong sort of goods for them, or they're already overstocked — used to
wrongly report "There's no merchant here." Now the merchant gives the proper
refusal ("I'm not interested in that."), and a merchant who's simply out of gold
still says "I can't afford that right now." A genuinely empty room still reports
no merchant, and "sell all" still quietly skips anything no one will buy.

## 2026-06-08 — CI fixes (round 2): the real -race culprit + a case-sensitivity test bug

The earlier config-getter lock fix was real but was not the race CI was hitting.
The actual `-race` stack pointed elsewhere:

- **Fixed the real data race: `markdown.SetFormatter`.** `processMarkdown`
  re-installed the markdown package's global formatter on every `.md` template
  render, so two concurrent renders (e.g. a `/shutdown` countdown and a `/quit`
  goodbye) raced on that global write. The templates package is the markdown
  package's only consumer and always wants the ANSI-tag formatter, so it is now
  installed once via `sync.Once` — no per-render write, no race.
- **Fixed a Linux-only caravan test failure.** The pickup-test cleanup deleted
  the raw-cased `PickupTestZone` shop directory, but shops save to the
  `ConvertForFilename`-lowercased `pickuptestzone`. On case-insensitive Windows
  these match; on case-sensitive Linux CI the stale file survived and leaked a
  prior test's stock into the next, so the bucket assertion picked up nothing.
  The cleanup now sanitizes the path exactly as the save path does.

## 2026-06-08 — Bug fixes: duplicate warcry/rally conditions + CI data race

- **Warcry and Rally no longer appear twice** in the conditions card and the
  `conditions` command. Each effect existed as both a buff (bookkeeping) and a
  combat condition (mechanics) with the same name; the display now shows it
  once, via a new `condition-mirror` buff flag the buff-display loops skip.
- **Fixed a data race in the config system.** Every config getter validated the
  config (a one-time mutation) while holding only a read lock, so concurrent
  first-use callers could mutate shared state simultaneously — a real
  server-startup race the CI `-race` detector flagged. Validation now runs once
  under a write lock (`ensureConfigValidated`, double-checked), and
  `AddOverlayOverrides` takes the write lock it always needed.
- **Quieted a spurious caravan log error.** Pickup-only vendor stops no longer
  call `SaveThroughput` (which logged a harmless "no cached entry" error every
  time); throughput is only persisted when a delivery actually changes it.

## 2026-06-08 — Web client: item icons in the equipment & inventory card

The equipment/inventory card now shows a small painted **icon** for each item
instead of a plain type glyph — drawn from a community icon pack plus a set of
custom-generated icons filling the gaps (staffs, knuckles, hook-spears,
component bags, and more). Icons pick the best match by equipment slot first,
then material, with a clean SVG fallback when no art exists. The grid is denser
and reflows to fit narrow panels.

## 2026-06-08 — Web client: readability fixes

- **Companion & party names in the Vitals card are legible again.** Their names
  were nearly invisible (light text on the parchment field); they're now dark,
  high-contrast ink, while their bars stay gently dimmed to set them apart from
  your own.
- **The Triggers card no longer cramps when actions are queued.** Adding a queue
  bar used to squeeze the trigger rows; the list now scrolls instead, so the
  rows keep their normal height.
- **The graphical map controls stay out of the way** on small map panels —
  they shrink and fade rather than overlapping the map itself.

## 2026-06-08 — Under the hood: security & stability hardening

Several defensive fixes hand-ported from upstream GoMud: admin-only gating on
the web basic-auth and internal system commands, safer nil-handling when moving
between or saving rooms, and a forced password change for any legacy
plaintext-stored password on next login. No visible change in normal play.

## 2026-06-08 — Fix: trigger action queue now paces on the cooldown

The "Queue this action" trigger option could fire everything at once instead of
releasing one ability per cooldown — especially outside of combat. The web client
now tracks the shared special-move cooldown reliably (the server reports it every
round) and releases exactly one queued action each time the cooldown frees.

## 2026-06-08 — Fix: web-client ticks now fire reliably

Ticks (the automation panel's interval timers) could silently stop firing while
you were actively playing — especially with triggers going off. Their countdowns
were being reset every time your character changed. Ticks now keep running on
schedule regardless of other activity.

## 2026-06-08 — Web client: your buffs are back in the Status panel

The **Status & Conditions** panel now lists your active buffs — Illumination,
Iron Will, shields, and the rest — as teal "status" chips, right alongside your
combat conditions. Stealth effects (Hidden, Empathic Shroud) stay hidden, as
they should.

- The panel now fills in **the moment you log in**, instead of sitting blank
  until something next changed.
- Your **aliases and triggers** also load reliably at login now — they no longer
  occasionally come up empty in the automation panel.

## 2026-06-08 — Web client: vitals show your locked pools

- Each HP/SP/CP bar now fences off the **reserved** (locked-away) portion of the
  pool as a cross-hatched segment, so a pool that's half-reserved no longer looks
  full.
- The bar's **color now tracks your usable pool** — the part you can actually
  spend — instead of the whole pool.
- The in-terminal **prompt bars** were brought in line with the same look: the
  reserved blocks sit to the right in neutral grey, and the colors match the
  vitals window.

## 2026-06-08 — Web client look & feel

- **One console header.** The brand bar and the page-nav bar are now a single
  rounded console plate — a gold wordmark on the left, page chips on the right —
  with a matching footer card. That frees up a row of height for the game cards
  in the middle.
- **The full name.** The site now shows **Delusions of Grandeur** throughout —
  the header, the page titles, and the connect button.
- **No doubled map.** In the web client (which already has the graphical map
  panel), the small ASCII minimap next to room descriptions is now hidden, giving
  room text the full width. Telnet and Mudlet keep their minimap.
- **Readability & focus.** The starfield on the connect splash is visible again;
  the game feed has more line spacing so fast text doesn't blur together; and the
  command bar grabs focus as soon as you type — clicking the map or inventory
  never leaves you unable to move.
- The **known-spells** list (`spells`) was narrowed to fit a standard 80-column
  screen.

## 2026-06-08 — Stealth no longer announces itself

You're no longer told when you're hidden or when you stop being hidden — if you
can't know who spotted you, you can't know you've been spotted. The `conditions`
command no longer lists stealth effects (Hidden, Empathic Shroud), and Empathic
Shroud no longer tells you when it lapses. Others in the room still see you slip
into and out of the shadows.

## 2026-06-08 — Web client automation panel: action queue

Triggers can now feed a shared **action queue** that respects your ability
cooldown — so you can set up a rotation that auto-executes.

- Your special abilities (kick, trip, bash, grapple, taunt, rally, warcry, and
  casting any spell) all share one cooldown. A trigger set to **"Queue this
  action"** drops its command into a queue instead of firing it right away; the
  queue then runs **one ability each time the cooldown frees**, in order.
- Use it to react to several things at once — e.g. a few buffs drop together and
  their re-cast triggers all queue up, then fire one after another as fast as the
  cooldown allows. **Queue at front** lets an urgent action (an emergency heal)
  jump the line.
- The queued triggers are highlighted and float to the top of the Triggers tab
  with their place in line; a **Clear** button empties the queue, and dying (or
  reloading) clears it too.
- **Rally** and **warcry** now announce when they wear off, so a trigger can
  catch it and re-cast.
- See `help triggers` for the details and worked examples.

## 2026-06-07 — Web client automation panel: Triggers

The automation panel's **Triggers** tab is live — the panel's four tabs (Macros,
Aliases, Ticks, Triggers) are now complete.

- **Triggers** watch your game text and run command(s) when a pattern matches.
  Use `*` wildcards to match anything; each `*` is captured as `$1`, `$2`, … for
  use in the commands (e.g. pattern `* tells you '*'` → `reply got it, $1`).
- **Optional if/else condition.** A trigger can branch on one condition:
  your HP/SP/CP **percent** (measured against your *usable* pool), an active
  **status/condition**, a **captured** value, your current **target**, or
  whether your shared **ability cooldown** is ready. Leave a branch blank to do
  nothing.
- **Point-and-click builder** in the Triggers & Timers panel: + New, the if/else
  builder, enable/disable toggle, left-click to test-fire, right-click to
  Edit / Duplicate / Remove. Triggers run in the web client; definitions save to
  your account. A short cooldown prevents a matching line from spamming.
- See `help triggers` (and `help ticks`).

## 2026-06-07 — Web client automation panel: Ticks

The automation panel's **Ticks** tab is now live.

- **Ticks** are timers you set up that automatically run one or more commands
  every few seconds while you're playing in the web client — e.g. "sip a
  healing potion every 30 seconds."
- Manage them in the **Triggers & Timers** panel: **+ New** to add one (name,
  the command(s), and the interval in seconds), an on/off toggle to pause it,
  left-click to run it right now, right-click to Edit / Duplicate / Remove.
- Separate multiple commands with `;`. Minimum interval is 1 second.
- Tick definitions save to your account, but they only *run* in the web client.
- Under the hood: the web client now talks back to the server over GMCP for
  point-and-click editing (a fix also lets the web client send GMCP at all).

## 2026-06-07 — Web client automation panel (Macros & Aliases)

The reserved right-column panel is now a working **Automation panel**.

- **Macros & Aliases tabs.** Your macros and custom aliases appear as compact
  sticker-chips — each shows just its shortcut (an alias like `war=warcry`
  reads `war`; macros read `F1`, `F2`, …), with the full command on hover. They
  populate on login and update instantly when you change one.
- **Click to use, right-click to manage.** Left-click a chip to fire it
  (a macro runs `=N`, an alias runs its expansion). Right-click for
  Edit / Duplicate / Remove, or hit **+ New** to add one — all from the panel,
  no typing required.
- **Ticks & Triggers tabs** are present but show "coming soon" — those land in
  the next phases.
- Macros and aliases still work exactly as before from any client; the panel is
  just a point-and-click front end for them.

## 2026-06-07 — Web client terminal theming

The web client's game terminal now matches the antique tooled-leather UI.

- **Leather color palette.** The terminal's background, text, and the 16 ANSI
  colors were retuned to the warm parchment-and-leather theme — no more cold
  black rectangle clashing with the brass-framed panels. Game colors (room
  titles, exits, combat, gold, prompt) stay clearly readable and distinct.
- **IBM Plex Mono.** The terminal switched from Courier to a self-hosted IBM
  Plex Mono — a warmer, more legible monospace that pairs with the serif chrome
  while keeping the fixed-width grid (room text, prompt bars, and the ASCII map
  stay aligned).
- **Brighter blue.** Blue was lifted so the connect splash and in-game exits
  read clearly on the warm background.
- **Card frames.** The vellum cards (session/reconnect strip, Vitals, Status &
  Conditions, command input) gained a visible thin red frame; they previously
  read as borderless against the dark page.

## 2026-06-07 — Web client inventory & equipment panel

The web client gained a graphical, interactive inventory panel.

- **Tabbed Inventory panel.** A new panel (in the left column) shows your
  gear across four tabs — **Equipped**, **Bandolier**, **Components**, and
  **Backpack** — each as a grid of item tiles with a type icon.
- **Equipped tab.** Lists every slot you're wearing in the same order as the
  `eq` command, including mutation slots (extra arms/wrists, tail) when you
  have them. Only filled slots are shown.
- **Charge meters & stacks.** Items with limited charges show a small vertical
  meter; identical items in your bag/bandolier/component bag collapse into one
  tile with an `xN` count.
- **Right-click to act.** Right-click any item for a context menu — Look,
  Identify, Equip/Remove, Drink/Eat, Drop — which runs the command on that
  exact item (no more grabbing the wrong duplicate). The result appears in
  the game feed.
- **Auto-sizing.** The panel grows to fit a long equipment list (e.g. an
  extra-arms character), borrowing space from the map.
- **Status panel freshness.** The Status & Conditions panel now updates
  immediately when a condition wears off, instead of lagging.
- **Under the hood.** Fixed a couple of latent bugs where gear in the newer
  equipment slots (shoulders, back, wrists, extra arms, tail, component bag,
  second ring) was not counted for worn buffs or gear value.

## 2026-06-06 — In-game web client dashboard

The web client's play screen was rebuilt from a bare terminal with floating
windows into a docked, resizable dashboard.

- **Docked panel layout.** Map, Vitals, Scene (placeholder), the game feed
  + command bar, Comms, Status & Conditions, and Triggers (placeholder) now
  sit in a tidy three-column layout instead of floating windows you had to
  arrange yourself.
- **Resize, rearrange, collapse, pop out.** Drag the dividers between
  columns to resize them; drag a panel's title bar onto another to swap
  their spots; collapse a panel to just its header; or pop any panel out
  into a floating window and dock it back. Your arrangement is remembered
  across reloads, with a "Reset layout" button to start fresh.
- **Fits any screen.** The layout reflows as the window shrinks — three
  columns on desktop, a tabbed side rail on smaller windows, and a bottom
  tab-bar with a slide-up drawer on phones — so the client stays usable on
  any device.
- **Tabbed Comms with its own input.** Say, Whisper, Party, and Broadcasts
  each get a tab, and a chat box sends to the active channel without leaving
  the panel.
- **Status & Conditions panel.** Shows your character and any active
  conditions as at-a-glance chips.
- **Auto-sized game text.** The feed font scales so a full 80 columns
  always fit, keeping room descriptions and the inline map aligned.
- **Themed to match.** The whole client wears the leather/brass look with
  parchment accent cards and a re-themed connect button.

## 2026-06-06 — Warm-dark web site theme

The public web pages were rethemed from the old arcade-pixel look to a
warm-dark cartographer style that matches the leather map.

- **New site theme.** The nav, header, footer, and content panels now use a
  warm-dark palette with brass buttons and a serif typeface, replacing the
  indigo `Press Start 2P` pixel styling.
- **Landing hero.** The home page leads with the MUD name, a tagline, a
  prominent "Play in Browser" button, the telnet connection info, and a live
  count of adventurers online.
- **Themed info pages.** The Who's Online and configuration tables and the
  404 page inherit the new look.

## 2026-06-06 — Tooled-leather web mapper with connection types and party markers

The web map got a full visual overhaul alongside new data from the server.

- **Antique tooled-leather style.** The map now renders on a fixed
  leather-textured SVG surface (the frame) with a nested pannable world
  view. The aesthetic is hand-tooled parchment rather than a flat grid,
  giving the map a world-artifact feel.
- **Per-exit connection styling.** Every connection line is styled by
  exit type: biome-aware roads, trails, and waterways; locked doors;
  secret passages (dimmed/dashed); one-way arrows; gate/barrier exits;
  cross-zone boundary stubs labeled with the destination zone; and
  fog-of-war stubs that hint an unexplored passage continues beyond the
  known edge.
- **Stairs ticks.** Vertical exits (up/down) draw a faint ▲ or ▼ tick
  on the room node — unchanged from the previous pass, but now correctly
  styled against the leather background.
- **Party-member markers.** The server now includes a `party` field in
  the `Zone.Map` GMCP payload (a list of room IDs occupied by party
  members). The client renders small figures on those nodes so you can
  see where your group is on the map at a glance.
- **Raised current-room node.** Your current room is rendered with a
  drop-shadow lift, making it immediately distinguishable from adjacent
  rooms.
- **Server-side snapshot additions.** `SnapshotExit` gained `Locked`,
  `Secret`, `OneWay`, `Gate`, `Stub`, and `ToZone` fields. Unvisited
  and cross-zone exits are now emitted as stub entries (previously
  dropped) so the client can render passage hints without revealing
  unvisited room details. `nodeExit.Gate` is derived from the exit's
  `ExitMessage` field.

## 2026-06-06 — Cartesian map consistency engine

Under-the-hood infrastructure that keeps the world map geometrically
coherent as new zones and rooms are added.

- **Startup consistency pass.** When the server boots, every zone's room
  grid is checked for coordinate collisions (two rooms on the same cell),
  non-reciprocal exits, and exits whose compass direction contradicts the
  actual coordinate delta between the rooms. A long-connector soft warning
  fires when a multi-cell passage's straight span clips another room's
  cell. Behavior is controlled by the new `GamePlay.MapConsistencyEnforce`
  config knob (`off` | `warn` (default) | `panic`); the default logs
  findings without interrupting startup.
- **`cartcheck [zone]` admin command.** Runs the same check on demand and
  prints findings to the admin's console, optionally scoped to a single
  zone. Useful for triaging new content before promoting to production.
- **`oneway: true` exit flag.** Marks an intentional one-way passage (a
  trapdoor, a one-way drop, etc.). Suppresses the reciprocity check for
  that exit while keeping it in the collision scan.
- **`non_cartesian: true` zone flag.** Set in a zone's `zone-config.yaml`
  to declare intentionally toroidal or maze geometry. Skips the three hard
  checks for that zone; the web mapper will render its wrap exits as edge
  stubs rather than misplaced connectors.
- **Phased rollout.** Shipped at `warn`. Triage findings with `cartcheck`
  after each content push, then flip to `panic` once the world is clean.

## 2026-06-06 — Hybrid web mapper with fog of war

The web client now shows an explored-zone map that fills in as you move.

- **Fog of war.** Only rooms you have visited appear on the map. Each
  move marks the destination room in your character's per-zone visited
  list; the map updates immediately on arrival.
- **Hybrid node style.** Each room is a small biome-tinted circle with
  a faint glyph overlay. Biome tints distinguish city, forest, cave,
  water, marsh, and other terrain types at a glance.
- **Wrap edge-stubs.** Toroidal or maze exits (zones declared
  `non_cartesian`) render as teal stubs with outward chevrons rather
  than dangling connectors, keeping the map readable.
- **Up/down ticks.** Vertical exits draw a faint ▲ or ▼ on the room
  node so multi-level areas are visible without cluttering the 2-D grid.
- **Long-exit connectors.** Multi-cell spanning exits render as
  proportionally longer amber lines.
- **Fit, center, and zoom controls.** Overlay buttons let you fit the
  whole explored zone into view, re-center on your current room, or
  step the zoom in and out.

## 2026-06-05 — A world that takes sides

The living-world pass reaches across the whole map. Groups of people (and
creatures) now have their own loyalties, and the back roads and outlying
settlements have started to breathe the way Stillwater and Thornwall do.

- **Friends and enemies between groups.** The town guards, road wardens, caravan
  trains, the merchants' concord, and the village folk now stand together — wrong
  one of them and word travels to all of them. Bandits and the steppe goblins
  stand on the other side of that line. You can earn or lose standing with each,
  and it colors how they treat you.
- **The Warren, reconsidered.** The tunnel-folk of the Warren are no longer
  treated as outlaws. They are an insular people who keep to themselves and are
  more often looked down on than feared — mistrustful of surface-dwellers on
  sight, but not your enemy unless you make them one. Their regard is something
  you earn.
- **Two more places that live.** The farming village of Ashwick and the
  waystation at Watcher's Crossing now keep daily hours, know one another, trade
  short conversations, and gossip their local troubles — the herbalist and the
  wary newcomer she's taken in, the innkeeper and the toll-keeper and their
  good-natured feud over the bridge fee.
- **The wild looks after its own.** Wolf packs, the goblin tribe, and the Warren
  now treat their members as kin — harm one and the others remember it. Out in
  the wilds, a steppe hermit and the wandering foragers will share what they've
  seen if you stop to listen: the goblins growing bolder, the steppe drying, the
  timber wolves ranging closer to the paths.
- **Word on the road.** Travelers, peddlers, the road warden, and the caravan
  master all have something to say about the bandits working the trade roads —
  and the caravans now cross under hired guard, running the gauntlet between
  towns.
- **Crimes get the right witnesses.** Rob or attack someone in town and the
  guards now enforce the law — warn you, move to arrest — instead of chasing a
  personal grudge, while ordinary townsfolk react with alarm and raise the cry
  rather than forming a vigilante mob. Actual fighters who see it will still come
  after you themselves.
- **Shops keep their shelves stocked.** General stores in the trade towns no
  longer run dry — their everyday basics now restock on a steady supply cadence,
  joining the cooks and enchanters whose supply chains were sorted out earlier.
- **Stability.** Fixed a rare crash that could take the server down if two people
  happened to connect at the exact same instant.

## 2026-06-03 — Private cells, taunts that stick, and combat polish

- **Your own holding cell.** Getting arrested no longer drops you into a shared
  room. Each prisoner is now taken to a private cell that only they can enter —
  no cellmates, no one wandering in, no guard following you through the door. You
  walk free by paying your fine or serving your time, and the cell is dismantled
  when you go. Your sentence runs even while you are logged off, so if you
  disconnect mid-sentence you return to a fresh cell with your time still ticking
  down — or, if your term elapsed while you were away, you simply come back free.
- **Taunts actually stick.** A companion or a taunting fighter now holds an
  enemy's attention for a few rounds after a successful taunt, instead of the
  enemy snapping straight back to whoever last hit it. Your golem can finally
  stand in front and take the blows the way a tank should. (Tuning knob:
  `TauntHoldRounds`, default 4.)
- **No more "%s" in the brawl.** Golems and other natural bashers were printing a
  raw placeholder where their attack name should be — they now "slam" with a
  crushing slam, while shield-bearers land a proper shield bash.

## 2026-06-03 — Stillwater comes to life

The lakeside town of Stillwater is the first place where the townsfolk truly
behave like a community rather than fixtures:

- **They keep hours.** The innkeeper and her barmaid open the Pike & Lantern at
  dawn and work it into the night before retiring to the loft; the smith stokes
  his forge by day and nurses a quiet tankard in the evening; the priest holds
  morning and evening rites; the dock master walks the promenade at dusk; the
  apothecary, the miller, and the healer each keep their own working day. Visit
  at different hours and you'll find different people doing different things —
  and the sleepers really are asleep.
- **They know each other.** The town now has a web of ties — kin, employers and
  the people who work for them, an old fisherman and the tradesmen he taught, a
  pair of healers who compare notes, neighbors who look in on one another. Idle
  townsfolk strike up short conversations drawn from those relationships, so the
  square and the tavern feel lived-in.
- **They remember the town's troubles.** The fishermen and the constable speak
  of the failing catch and the things coming out of the caves; the healer and
  the priest carry the older grief of a man the lake took years ago. Gossips —
  the barmaid, the old net-mender, the cottager on the lane, the beggar in the
  square, and a passing pilgrim — carry that news around.

This is a behind-the-scenes pass: no new quests, no map changes. It's the first
full application of the NPC-aliveness systems to a single zone, and a template
for bringing the rest of the world to life.

## 2026-06-03 — Thornwall City wakes up too

The same treatment now reaches the trade city of Thornwall — the second town
brought to life with the NPC-aliveness systems:

- **The market keeps hours.** The market merchant, food vendor, apothecary,
  jeweler, and weaver each work their stalls through the day and close up at
  night; the guard captain walks his rounds. Come back at different hours and
  the market wears a different face.
- **They're connected.** Traders, kin, and rivals across the city now share a
  web of relationships, and idle neighbors trade short remarks drawn from those
  ties — the market square and side streets feel populated rather than staffed.
- **They talk about the city's troubles.** Word of Thornwall's public woes
  passes mouth to mouth, carried by the city's gossips. (Nothing that spoils a
  quest — just the open talk of the streets.)

Like the Stillwater pass, this is content-only: no new quests, no map changes.

## 2026-06-02 — The economy feeds itself (supply chains + market participation)

Shopkeepers no longer run dry. Several merchant types — cooks and enchanters
in particular — had no reliable way to replenish what they sold, so their
shelves stayed bare once the opening stock was gone. The world now supplies
them:

- **Cooks are real cooks.** The tavern cook, the food vendor, and the camp
  cook now prepare their dishes from ingredients, and the meat that feeds them
  comes from the world — foragers haul it in and corpse salvage yields raw
  meat and wild hare meat. Cooked meals restock as they are made.
- **Enchanters draw on alchemy.** Spoiled and salvaged potions break down into
  enchanting materials — cheap potions into binding paste, rarer and
  harder-to-brew potions into higher-tier chrysalis materials. Decayed stock
  from the town apothecaries flows into a shared reserve the enchanter draws
  from, so chrysalis supplies trickle back over time.
- **NPCs buy and sell.** Merchants and the townsfolk around them now take part
  in their own economy — selling surplus, with foragers topping up whichever
  vendors are emptiest from their storage caches.

Alongside the economy work:

- **Bosses wear their loot.** The elemental oasis champions were silently
  dropping nothing because their equipment slots were disabled — the queen
  never wore her crown. Their slots are open now, so their signature gear
  actually drops.
- **Combat in the dark stays dark.** Blinded, or in an unlit room without
  special sight, your prompt no longer reveals the name, health, or stance of
  your foe — information you should not have. (Matches the combat text, which
  already hid this.)
- **Faster growth where it lagged.** Dexterity, vitality, and charisma now
  improve a little more quickly through use.
- **Cleaner web login.** Web-client players no longer see a stray "Mudletmap
  not recognized" line at login.
- **Jails are secure.** Holding-cell doors are now locked — only an arrest
  puts you inside, and serving your time or paying your fine releases you just
  as before. No more wandering townsfolk turning up in the cells.

(Internally: 5.4 NPC market participation — `actions.Sell` lift + overstock
decay + globalized forager-chest backfill; cooking and enchanting supply
chains via crafter conversion, corpse/potion salvage, and a shared
enchanting-mat reserve; elemental species `DisabledSlots` cleared;
fight-prompt visibility gating via `messaging.CanSeeClearly`; per-stat
progression multiplier tuning; holding-cell exit locks.)

## 2026-06-01 — NPCs keep what they earn (goal-progress persistence)

NPC goal pursuit now *sticks*. The engine quietly unloads idle, empty rooms
to save memory and rebuilds them from templates when someone returns — and
until now that wiped whatever a mob had worked toward. A thief who sold
stolen loot to build up gold, or an NPC who saved up and bought better gear,
reverted to its starting state the next time its corner of the map respawned.

Now a mob's **gold, equipment, and in-flight goal plans persist** across that
performance despawn, so an NPC that works toward something keeps the result —
the thief stays richer, the upgrader stays better-armed. Death and
admin-despawn still reset a mob, so a foe you cut down comes back fresh; only
the routine memory-saving despawn preserves progress. (Old save data migrates
transparently — nothing to wipe.)

Two supporting fixes ride along:

- **Named NPCs now actually pursue their goals.** Townspeople and threats that
  run their own behavior scripts previously never reached the strategic-goal
  planner — only generic archetype mobs did — so much of the "NPCs pursue
  their own goals" feature was silently inert for the exact named characters
  it was meant for. They now run the planner like everyone else.
- **No more duplicate guards.** A scheduled guard whose post differs from its
  spawn point could appear twice ("ghost" guards). Fixed — a scheduled mob is
  now listed only in the room it is actually standing in.

(Internally: `MobInstanceData` gains gold/equipment/plan-state with
presence-pointer semantics + save-at-despawn in `removeRoomFromMemory`; the
idle handler dispatches the goal planner for per-mob-tree NPCs; and
`removeRoomFromMemory`/`Prepare` no longer double-list schedule-relocated
spawns. Aliveness 5.3 + goal-pipeline & ghost-guard fixes.)

## 2026-05-30 — Balance & quality-of-life tuning

- **Magic damage up ~30%.** `SpellDamageScale` 1.2 → 1.56. To keep area-effect
  spells from running away with the buff, every AoE damage spell's per-spell
  `damage_multiplier` was cut 20% (conviction-barrage, hemorrhagic-burst,
  hemorrhagic-wave, sparks, veil-rend) — net effect: single-target spells
  ~+30%, AoE only ~+4%.
- **Bigger crafting storage.** Component pouches now hold **3×** their old
  capacity (component pouch 60, artisan's satchel 120, master's component case
  225) and bandoliers **2×** (leather 12, reinforced 24).
- **Two crafting staples are now forageable.** Previously vendor-only,
  **pine pitch** now forages in forest biomes (e.g. the Fernway pines) and
  **hive fragments** forage in cave biomes (e.g. the Ironwind Steppe caves), so
  they no longer depend solely on shop stock. (A broader audit of every
  crafting material's obtain path is queued.)

## 2026-05-30 — Bounty hunters (5.2)

The law no longer waits for you to wander back into town. Rack up a serious
enough bounty — the kind a single heinous crime earns — and a **bounty hunter**
takes the contract. Word reaches you that you're being hunted; then a tough,
well-geared tracker sets out from the wronged town and closes in, room by room,
wherever you run. You can't simply hide.

Your ways out are real choices: turn yourself in and face **justice** (pay the
fine or serve the time — which clears the bounty and calls the hunter off, so
sprinting to a cell to get arrested is a legitimate, if humbling, escape), or
stand and **fight** the hunter. Beating one buys a reprieve, not absolution —
the bounty stands, and another will come. Falling to one settles the debt: your
record with that town is wiped clean, the hard way. A hunter will never strike
you down while you sit in a holding cell.

The hunter scales to how wanted (and how dangerous) you are, and wears gear to
match — gear that, on rare occasions, a victor might claim from the body.

And it cuts both ways: notable threats now carry **standing bounties** you can
collect. Check a bounty board (or `bounty list`) — the **Chrysalis Phantom**,
the bandit **Soren**, and others have prices on their heads, payable to whoever
brings them down.

This is NPC-vs-player pursuit, not PvP — no player ever hunts another player.
(Internally: `internal/bountyhunter` dispatch + a `hunt_bounty_target`
goal/planner + `bounty_hunter` archetype; reuses the 1.5 bounty, 2.8 tracking,
4.x goal, and 5.1 justice substrate.)

## 2026-05-30 — Town justice comes to Stillwater (5.1 rollout)

The watch now reaches a second town. **Constable Drunn** of Stillwater is no
longer just a quest-giver — he's a combat-capable lawman who enforces the law
the way Thornwall's guards do: warn, arrest, and (if you resist) fight. Wanted
characters caught in Stillwater are hauled to a new **holding cell** beneath the
lakeside constabulary, and — fixing a rollout gotcha — prisoners are now released
back into the *town that jailed them* rather than always to Thornwall. Arrest
messages now name the watch properly ("the Stillwater Constabulary") instead of
an internal label.

The town itself feels more aware: Stillwater's townsfolk, its wilderness
foragers, and the Ketil trading family are now recognized **citizens**, so
crimes committed in front of them are witnessed and reported — even out in the
marsh. (Citizens watch and report; only guards enforce.)

**Doing right by a town now pays off.** Completing civic quests in Thornwall and
Stillwater raises your **standing** with the relevant guards or townsfolk —
seven quests across both towns now grant reputation on completion, whether you
finish them through dialogue or by the deed itself.

(Internally: holding-cell and release rooms moved onto faction definitions
(`holding_cell_room` / `release_room`), boot-validated against real rooms, so
future towns are pure data — no code change. New `stillwater_guards` +
`stillwater_citizens` factions. Quest reputation is a new `QuestReward` field
applied in the completion handler. Stale guard warn-stamps are now swept
in-tick. Closes the two Town Justice 5.1 followups.)

## 2026-05-29 — Town justice 5.1c (arrest, jail & fines)

The watch no longer just kills you. Guards now **arrest** wanted characters
instead of cutting them down on sight. How that plays out is up to you: a new
**arrest policy** (`set arrest surrender|resist`, surrender by default) decides
whether you go quietly or fight.

**Surrender** and a guard hauls you off to a holding cell beneath the Thornwall
guard barracks to serve a sentence. You can wait it out, or buy your freedom
early — the cell door shows a **fine** that shrinks the longer you sit (`fine`
to check it, `payfine` to pay, drawn from your pocket first and your bank if you
come up short). Either way, answering for your crime **clears your record** with
that town: the crimes are resolved, any bounty the town posted on you is lifted,
and your standing with the guards *and* their citizenry resets to a wary
neutral. Wrong them again and the cycle starts over.

**Resist** and the guards fight you for real — and, thanks to the guard-combat
work shipping alongside this, that is now a genuine threat. While jailed you're
locked in: you can't walk out, flee, or recall away, and the guards leave you be
in your cell rather than pile on.

Help is in-game: `help justice`, `help arrest`, `help fine`. This is the third
slice of town justice (after guard enforcement and auto-bounties); paying a fine
or serving time now doubles as the way to clear your name. (Internally: an
`Arrest` severity rung in the `internal/justice` verdict; `internal/justice/
arrest.go` for the jail lifecycle; a Jailed buff with `no-go` + `no-aggro-target`;
knobs `ArrestResistGraceRounds`, `JusticeFineDecayPerRound`, `JusticeArrestRepReset`.)

## 2026-05-29 — Combat-capable town guards

Thornwall's guards can finally fight. They were built as non-combatant
quest-and-flavor NPCs, which meant the watch could threaten but never actually
trade blows — attack a guard and the fight would simply stall. The three active
Thornwall enforcers (the city guard, the gate guard, and Guard Captain Velk) are
now proper combatants: they hold the line, call for backup, and hit hard enough
to make crime in town a real risk. Velk keeps his quest-giver duties on top of a
captain's fighting tree. This is the groundwork that makes resisting arrest (and
the watch in general) mean something.

## 2026-05-29 — Town justice 5.1b (crime → auto-bounty)

Towns now put a price on serious offenders' heads. When a character commits an
identified **murder** of a townsperson, or their standing with a town faction
sinks to **hostile**, that faction automatically posts a kill-bounty on them —
scaled to the offender's power and the severity of what they did. The bounty
rides the existing bounty system, so guards treat a marked character as wanted
and other hunters can collect.

Those bounties resolve when the marked character dies: a town guard who lands the
kill funds the watch (the guard pockets the reward to spend on better gear down
the line), a third party who turns them in is paid out and earns faction favor,
and otherwise the bounty simply lapses. A character can't collect a bounty on
their own head. (Internally: `justice.MaybeDeclareBounty` fired from the crime
sites; a `PlayerDeath_BountyResolve` hook for attribution; knobs
`JusticeBountyExpiryRounds`, `JusticeBountyMurderMult`, `JusticeBountyRepMultMax`.)

## 2026-05-29 — Town justice 5.1a (guard enforcement)

The city watch now actually watches. Thornwall guards recognize **wanted**
characters — anyone with bad standing with the guards (or their allied
citizenry), an open faction bounty on their head, or a fresh unresolved crime
against a townsperson — and respond. A merely-disliked offender gets a verbal
warning to move along; ignore it and linger, or show up genuinely hostile or
with a price on your head, and the guards draw steel. Because a crime against a
citizen is recorded the moment it happens, a guard on the beat will turn on a
mugger within moments of the act.

Friendly, in-good-standing characters are treated as citizens and left in
peace, as before. This is the first slice of the larger town-justice system;
auto-bounties for repeat offenders, arrest, and ways to clear your name are
coming in later slices. (Internally: a new `internal/justice` "wanted" verdict
over the existing faction/crime/bounty data, fired by a per-round guard tick;
knobs `GuardWarnGraceRounds` and `JusticeCrimeLookbackRounds`.)

## 2026-05-29 — Mob aliveness 4.6 (goal satisfaction & pruning)

NPCs no longer hoard dead ambitions. The strategic goal layer (chunks
4.1–4.5) gained a cleanup sweep: goals that have been **achieved** (a
revenge target died, a wealth target was reached) or have **expired** are
retired, and goals that have gone permanently **unreachable** — a guardian
whose ward is long dead, a grudge against someone never seen again — are
abandoned once they've sat dormant past a threshold. This keeps NPC
decision-making sharp and stops mobs from fixating on impossible aims.

Internally: a throttled, per-mob prune sweep runs from the goals tick and
keys abandonment off how long a goal's relevance has been zero (tracked per
goal). Two config knobs tune it — `GoalPruneIntervalRounds` (50, sweep
cadence) and `GoalAbandonDormantRounds` (600, dormancy threshold).

## 2026-05-29 — Planar Oasis: all bosses + Elemental Princess

The Planar Oasis instance is bigger and meaner. The procedurally-generated
cube grew from 4×4×4 (64 rooms) to 5×5×5 (125 rooms), and instead of one
randomly-chosen boss per run, **all** of the elemental royalty now appear —
each wandering its own corner of the cube.

A fourth boss joins the king, queen, and prince: the **Elemental Princess**,
a water-form skirmisher who fights with a set of unarmed claws. She drops two
instance-scaled pieces — the **drowned claws** (a clawed weapon that trains
unarmed-combat) and a **tidal torc** for the neck. Like all instance gear,
both scale with the gold paid to open the instance.

## 2026-05-29 — Playtest bug fixes (sell feedback, companion gear, death buffs)

Three fixes from playtesting:

- **Selling to crafter shops no longer fails silently.** Merchant
  refusals ("I'm not interested in that.", "I can't afford that right
  now.", "I'm afraid I don't buy those.") and offer quotes were delivered
  through the merchant's asynchronous command pipeline (`mob.Command`),
  which on busy shopkeepers — scheduled townsfolk and autonomous crafters
  like blacksmith Kerra and apothecary Voss — could defer the line for
  many turns, long enough that the sale appeared to do nothing. The
  refusal path was the lone async outlier; every other sell outcome
  already reported synchronously. Refusals now speak immediately (`sell`
  and `offer` commands).

- **Companions can now wear (and show) a full set of equipment slots.**
  Summoned companions — flesh golem, the elementals (water/earth/air/
  fire/magma), skeleton, zombie, wraith, spectre, vampire, the steppe
  spirit wolf (canine), and the hive swarm (insectoid) — previously had
  most equipment slots disabled at the species level, so gear handed to
  them had nowhere to go and the `look` panel hid the slots. Those 13
  species now enable all standard slots. NOTE: canine and insectoid are
  shared with wild mobs, so wild wolves/dogs/insects now display an empty
  equipment panel when looked at (cosmetic only; they carry no gear). If
  that's undesirable, the spirit wolf / hive swarm can be split into
  dedicated companion species.

- **Potion (and other flagless) buffs now clear on death.** `Buffs.HasFlag`
  skipped any buff that declared no flags, so `CancelBuffsWithFlag(buffs.All)`
  in the death cascade left flagless buffs — pure regen potions like
  Healing Salve (buff 54) and the rest of buffs 54–60 — active across
  death/respawn. `HasFlag` now matches flagless buffs under the `All`
  wildcard.

Known unrelated: enchanting/cooking/general-store restocking under the
living-economy system needs a considered fix (tracked separately, not in
this batch).

## 2026-05-27 — Mob aliveness 4.5 (reactive goal generation)

NPCs now react to world events. Kill an NPC's friend (per chunk 1.6
relationship edges) and that NPC gets a revenge goal targeting you.
Steal from a mob and both the victim and room witnesses seed revenge
goals. Attack a non-hostile mob and the same revenge cascade fires —
plus, if you helped a mob in a fight by attacking another mob it was
fighting, the helped mob warms to you (positive opinion bump). Give
a mob an item it keeps and its opinion of you bumps up by a value-
tiered amount with a per-pair cooldown. Mobs killing other mobs now
bump faction-kill counters that satisfy the chunk-4.3 revenge-faction
predicate.

10 rules in the new internal/seeders/ package; 7 are live and 3 ship
as documented stubs awaiting upstream event-shape extensions (faction-
rep counter, quest-completion opinion, mastery-milestone). Three new
event types added: PlayerAttackedMob (shared by rules 6 and 9 —
multi-consumer payoff of the unified events architecture),
GiftOffered, GiftAccepted. The witness-of-theft and craft-materials
rules use direct-invocation rather than event subscription because
their triggers are action handlers / planner states without clean
world-event analogs.

Permanent-stuck-goal detection (now relevant since 4.5 actively seeds
goals into the world) is deferred to 4.6's prune sweep. Cross-type
goal conflicts still deferred per the 4.3 decision; seeders pre-check
obvious contradictions before seeding.

A documented follow-up: rule 5 (witness-of-theft) currently seeds
revenge into all room witnesses; in a future content pass (after 5.1
Town Justice), guards and civilians will split — some report the
crime instead of pursuing revenge personally.

No schema change. Player-facing impact: NPCs react meaningfully to
your actions in ways the earlier chunks only set up the substrate
for.

---

## 2026-05-27 — Mob aliveness 4.4 (strategic → tactical translation)

NPCs now actually pursue the goals 4.2 selects from 4.3's catalog.
Combat-capable mobs flee when HP drops below the survival threshold.
Thieves wander to vendors and sell loot when seeded with wealth-gold.
Named NPCs path to and attack revenge targets, defend protection
targets, walk among faction members for befriend / protection / revenge
goals. Foragers move toward unvisited zones for visit-zone goals.
Crafters seek stations to produce known recipes.

13 hand-authored per-type planners in the new internal/planners/
package, dispatched via one new behavior-tree action `try_goal_planner`
inserted into 18 non-boss archetype trees at the priority position
each archetype's author chose. Planners are pure Go functions returning
one command + status per tick; intermediate state lives in
mob.Character.MiscData under a `plan:<goal_type>:` key prefix that's
wiped automatically on goal switch.

Boot wiring registers planners.ClearPlanState as a callback into
goals.Recompute (mirrors 4.2's SetWeightsLookup and 4.3's
SetArchetypeDefaultsLookup patterns). Bridges the goals → planners
direction without an import cycle.

Permanent-stuck-goal detection (planner-perpetually-fails) is deferred
to 4.6's pruning sweep; reactive seeding of coexisting goals (e.g.,
craft-item triggers a wealth-item for missing materials) is deferred
to 4.5. Cross-zone pursuit, plan visualization admin command, and
schedule-aware planning are all out of 4.4 scope.

No schema change. Player-facing impact: noticeable NPC liveness.

---

## 2026-05-27 — Mob aliveness 4.3 (goal types catalog)

13 concrete goal types now register with the strategic-layer
substrate: survival, wealth-gold, wealth-item, craft-item,
revenge-mob, revenge-faction, protection-mob, protection-faction,
befriend, befriend-faction, mastery-skill, mastery-equip,
visit-zone. Each has a Predicate (when satisfied), ContextScore
(relevance multiplier), and — where multi-instance makes sense —
an AllowMultiple flag plus DedupKey func so the same mob can
hold goals against multiple targets without collapsing.

Engine deltas: declarative ParamSchema validation at Add time
(rejects malformed goals); AllowMultiple + DedupKey for
multi-instance types; archetype lazy-seed sentinel so default
goals seed once per mob template on first access and survive
admin Clear.

Sparse archetype defaults: every combat-capable archetype defaults
to a survival goal (kicks in when HP drops to ~25%); thieves and
shopkeepers add a generic wealth-gold goal. Mob-specific param
goals (revenge targets, befriend targets) arrive via 4.5 reactive
event hooks.

Substrate-only — chosen goals aren't wired into behavior-tree
execution yet (chunk 4.4). Observable change: `goal current <mob>`
now returns a real current goal for most loaded mobs; the
`goals.switch` debug log fires when survival kicks in during combat.
No player-facing change.

Note: the existing MobIdle gossiper system
(`buildGossipLine` in `NewRound_HandleIdleMobs.go`) is intentionally
untouched. A goal-driven directed-gossip mechanism belongs in a
future gossip-system refinement chunk, not 4.3.

---

## 2026-05-27 — Mob aliveness 4.2 (goal selection)

Adds the strategic-layer selection function over chunk 4.1's goal
substrate. NPCs now pick one current goal from their goal list per
round, weighted by priority, per-archetype multipliers, and an
optional per-type context-score hook. Hysteresis (margin + min-hold)
prevents goal-thrash.

Substrate-only — the chosen goal isn't wired into behavior-tree
execution yet (chunk 4.4's job). Two new admin subcommands surface
the selection state for inspection: `goal current <mob>` and
`goal scores <mob>`. A `goals.switch` debug log line fires per
strategic switch.

Config knobs in `Balance` (defaults conservative): `GoalSelectSwitchMargin`
(5.0), `GoalSelectMinHoldRounds` (100), `GoalSelectTickEnabled` (true).
Archetype YAML can now optionally carry a `goal_weights:` map (4.3
will start using it).

No player-facing change.

---

## 2026-05-26 — Mob aliveness 4.1 (goal representation substrate)

**No change to NPC behavior yet — this is foundations work.** Chunk 4.1
lays the substrate for the strategic layer: a typed goal store that lets
NPCs hold persistent, prioritized goals (revenge, wealth, protection,
survival, etc.) with satisfaction predicates and expiry. The store
persists per-NPC on disk, is concurrent-safe, and resolves conflicts by
priority when the same target receives two goals of the same type.

**Why it matters.** The current behavior tree answers "what do I do
*right now*?" A goal store answers "what do I *want*?" Without it,
NPCs react but never *pursue*. Chunk 4.2 (goal selection) will wire the
store into the behavior tick so NPCs actually act on what they want —
that's when the observable change lands. Chunks 4.3–4.6 build out the
goal-type catalog, strategic-to-tactical translation, reactive goal
generation (NPCs form grudges from world events), and automatic
satisfaction pruning.

**Admin tooling.** `goal list <mob>`, `goal show <mob> <id>`,
`goal add <mob> <type> ...`, `goal remove <mob> <id>`, and
`goal clear <mob>` are available for inspection and testing during
development. Visible only to admins; players have no new UI.

---

## 2026-05-26 — Aliveness 3.8 hotfix (caravan + forager + dashboard)

**Lars stops at every vendor now.** A one-line bug in
`StartOneshotPatrol` initialized the dwell counter to 0, so when
Lars arrived at his first vendor the executor immediately advanced
him to the next waypoint without dwelling or firing the
`caravan_vendor` arrival event. Same bug also made Tova appear to
"vanish" from her first vendor — she'd arrive and walk off without
selling. Fixed.

**Lars actually trades materials with every vendor.** Pre-fix the
cross-city pickup filter only accepted items whose bucket was in
the zone-source list. Iron ingot, steel ingot, coal dust — all
standard crafting materials — were skipped because their bucket is
`base` or `overlap`. Expanded the filter: any item flagged as a
component (and not a finished good — no weapons, armor, potions,
etc.) now qualifies for caravan cross-city distribution. Smith
Brindle's 80 steel ingots no longer sit untouched while Lars
walks past.

**Foragers don't accumulate cargo forever now.** The carry-cap and
fatigue threshold check that triggers a forager's "head back to
town" transition lived inside `actForagerStep`, but the YAML
archetype's inner selector short-circuited on every successful
forage attempt and never reached that code. Foragers in workable
territory therefore never transitioned out of Foraging. Extracted
the check into a new `forager_check_thresholds` btree primitive
that runs first in the foraging selector every tick.

**Forager state-machine integrity.** If a delivery patrol got
interrupted by HP-emergency recall or hit a path-retry budget
without producing a clean `PatrolCompleted`, the mob ended up at
sanctuary with a stale `PatrolId`. The patrol executor would then
read the stale id, see the mob at a terminal-shaped waypoint,
and fire a phantom `PatrolCompleted` from sanctuary. Cleared the
patrol id at every transition into the Recalling state. Also
removed the now-redundant sanctuary-fallback in
`tickForagerDeliveringTown` (the completion listener it was
guarding against being dead is no longer dead).

**Economy dashboard shows forager throughput now.** Two bugs in
`internal/economy/health/`: capture.go read throughput records
under `m.Character.Zone` (current room — mutates as the mob walks)
when the records are written under `m.Zone` (template-stable);
scoring.go compared snake-case territory keys against display-case
shop zone names with a case-sensitive prefix compare that was
always false. The dashboard's `FromForagers` column was always 0
by construction, regardless of actual deliveries. Both fixed.

**Lars walks shorter circuits.** Greedy nearest-neighbor reorder of
the Stillwater and Thornwall runner-circuit waypoints. No
mechanical change, just less zig-zagging.

---

## 2026-05-26 — Mob aliveness 3.8 (one-shot sub-patrols: caravan runner + forager delivery)

**Caravan runs are richer now.** Ketil's caravan rolls into Thornwall
or Stillwater depot, parks the wagon (with Hob and Bran the horses
and Marta the guard), and Lars (Ketil's son) walks the goods out
to each vendor while the rest of the crew rests. The wagon never
gets dragged into an alchemy shop again. What doesn't sell comes
back to the wagon when Lars returns.

**Foragers stop getting hung up on the delivery loop.** Marsh
(Tova) and Steppe (Halix) foragers now use the same patrol-layer
machinery for their vendor circuit — retry-then-home-fallback,
combat-interrupt-and-resume, and standardized waypoint dwell.
Fernway forager (Kessa) keeps her single-stop sealed-crate handoff.

**Under the hood:** new `loop_shape: oneshot` patrol mode, new
`events.PatrolCompleted` event, `mobs.StartOneshotPatrol` /
`ClearOneshotPatrol` runtime helpers. Caravan main route shrinks
from 22 waypoints to 4 (depots + Fernway pickups). Vendor stops
live entirely on Lars's runner-circuit sub-patrols. Lars gains a
strength bump so he can actually carry a wagon's worth of cargo
between depot and vendors.

**Looking ahead:** attacking the caravan crew or wagon will carry
severe consequences once Town Justice (chunk 5.1) lands — massive
Thornwall guard faction rep loss, murder records, the works.
Don't roleplay yourself into a permanent rep hole on the way to
the next bandit ambush.

## 2026-05-26 — Scheduled NPC pacing fix (chunk 3.6 follow-up)

**Townspeople stay where their schedule put them now.** Before this
fix, Kerra paced in and out of the tavern during her evening shift
instead of nursing her tankard, and Dal bounced between the main
floor and the back corner so often she never lingered with the old
men — which made the chunk 3.6 conversation pilot effectively
invisible.

**Root cause.** Two systems both claimed authority over "where this
mob should be" and fought each other every other tick. The schedule
executor (chunk 3.2) force-sets `MaxWander=0` while a schedule is
active to suppress wander. The legacy `MobIdle` displacement guard
then read that as "this mob must never leave home" and queued
`pathto home` whenever the mob's room didn't match its original
placement room — but `HomeRoomId` was set at spawn time and never
moved, while the schedule's segment target shifts hour by hour.
So a scheduled NPC at her current segment target was perpetually
"displaced" in the eyes of the legacy guard.

**Fix.** Scheduled and patrol mobs now opt out of the legacy
displacement guard. Their executors are the movement authority and
already re-path to the correct target on the next tick if displaced
— the legacy `pathto home` was redundant for these mobs and
actively harmful. Non-scheduled, non-patrol mobs (the cases the
guard was originally written for) still get the recovery behavior.

## 2026-05-25 — NPC↔NPC idle conversations (chunk 3.6)

**Townspeople chat with each other now.** Find your way to the back
room of the Thornwall tavern and you'll catch Dal the barmaid trading
small talk with the three old men who hold down the corner table —
Fen, Gobb, and Wrex. They complain about the weather, gripe about
their backs, gossip about wagons and priests, and (if you stick around
long enough) trade pointed jabs about an old argument between Fen and
Wrex. None of it advances any quest. It's just the world being lived in.

**How it works.** Conversations are drawn from a relationship-keyed
library at `_datafiles/world/dogmud/conversations/`. Two NPCs in the
same room with a relationship edge (friend, rival, family, lover,
employer, employee per chunk 1.6) occasionally roll for a 2-4 line
exchange. Each line is one game round. The first line picks A or B at
random and the second NPC takes the next, alternating until done. If
either NPC enters combat, walks out, or falls asleep mid-exchange, the
conversation aborts silently. Both NPCs cool down 50 rounds after a
complete exchange. Walking into a room with two eligible NPCs gives
the trigger a 25% boost — observed worlds are slightly louder than
unobserved ones, which is the point.

**Authoring shape.** Type pools live at `types/<relationship-type>.yaml`
(generic banter per relationship type). Per-pair overrides live at
`pairs/<lower>_<higher>.yaml` and stack on top of the type pool. An
optional `subtypes:` map on a type pool varies flavor by the
relationship's subtype string (`fond`, `estranged`, `professional`,
`bitter`). All three knobs live under `Balance`:
`ConversationBaseChancePct` (default 1.0), `ConversationPlayerArrivalBoostPct`
(default 25), `ConversationCooldownRounds` (default 50). Full schema
in `docs/schemas/conversation.md`.

**Retired: upstream GoMud's old conversation system.** The replaced
system was name-keyed (matching initiator/participant by mob name)
rather than relationship-keyed, lived in the same package path
(`internal/conversations/`), and was dormant in DOGMud — no DOGMud mob
authored conversation files; only 11 small Frostfang sample YAMLs
referenced it (rats squeaking at rats, beggars muttering at beggars).
Those samples are retired. The `converse` mob command is removed.
`MobConverseChance` config knob is removed.

**Architecture note: import cycle.** The replacement package needed to
sit next to `internal/mobs/` without forming a cycle (mobs imports
conversations for the loader). Solved with a small `MobConversant`
interface in conversations + a `internal/conversationadapter/` bridge
package that both `internal/hooks/` and `internal/usercommands/` use.
No production behavior change vs the alternative.

## 2026-05-25 — NPC schedules + sleeping mechanics (chunks 3.2 + 3.3)

**Townspeople have daily routines now.** Blacksmith Kerra, Tavern
Keeper Marek, and Temple Priest Olen in Thornwall City follow
hour-by-hour schedules. Kerra wakes in her new loft above the
forge at 6, hammers at the anvil 9-6 (with active crafting
output), drinks at the tavern 6-10pm, sleeps in the loft 10pm-6am.
Marek opens up at 10am after a slow morning in his quarters above
the tavern, works the long shift, sleeps upstairs. Olen rises
before dawn, runs dawn and afternoon prayers at the temple, joins
the regulars at the tavern for an evening cup, sleeps in his cell.
Three new "above-shop" home rooms added (Kerra's loft above the
forge, Marek's quarters above the tavern, Olen's chamber above
the temple). Find the smith outside of work hours and you'll need
to track her down somewhere else.

**Schedule infrastructure.** New schedule YAML format in
`_datafiles/world/dogmud/schedules/<zone>/<id>.yaml`. Schedules
cover all 24 hours, swap idle commands per segment, steer the
NPC between rooms via existing pathto plumbing, and gate
crafter ticks via per-segment activity. Validators panic at boot
on coverage gaps, unreachable target rooms, or unresolved
references — pre-push boot-test catches authoring drift. Spawn
override places scheduled NPCs at the current segment's target
room on cold start and on respawn, so the world feels "already
in motion" at any hour. New admin command
`mob schedule <instId>` for debugging.

**Sleep is a real mechanic.** Players can `sleep` (no slash) in
any room. While asleep, all pools (health, stamina, conviction)
regenerate **five times faster** than normal. But sleep is
dangerous: the entire first round of attacks against a sleeper
**automatically critical-hits**. Sleeping in hostile territory
is an invitation to assassination. Wake by taking any damage, by
someone failing a steal or pickpocket against you, by a shout in
your room, by a player entering your room carrying a light source,
or by typing `stand`. NPCs follow the same mechanics: scheduled
NPCs at their sleep segments are asleep (visible as `(asleep)`
in the room's "Also here:" line), wake on the same triggers, and
re-sleep automatically after a grace cooldown if the segment is
still active. Crime severity uplift for attacks against sleepers
is deferred to a later chunk (Town Justice) — the data is already
queryable at crime-record time when that lands.

**Combat: damage piping + first-hit-crit.** The damage pipeline
gained a forceCrit parameter that bypasses the normal Z-score
threshold. `handleCombatRound` now snapshots victims with the
Sleeping flag at start-of-round so all attackers in the round
share the crit payoff before the cancel-on-damage flag clears
the buff mid-round. Other future first-hit-crit triggers
(surprise attack, backstab) can hook the same snapshot site
without further pipeline changes.

**Fixed: NPC double-spawn at home rooms.** Pre-existing latent
bug exposed by the new schedule system. When a scheduled NPC
walked away from their home room for hours (Kerra at her loft
overnight), the home room could unload from memory; on reload,
the spawn loop didn't recognize the still-alive scheduled NPC
and spawned a duplicate. The fix adds an orphan check: before
spawning, the engine looks for any live mob already matching
this room's home + mob id, and reattaches the spawn slot
instead of duplicating. Also resolves a related "crafter NPC
emits crafting messages outside their workshop" symptom — the
duplicate NPC had no proper schedule context and would craft
from wherever it was.

**Fixed: `.gitignore` was silently ignoring content.** The bare
`dogmud` pattern was catching every path with `_datafiles/world/dogmud/`
in it, requiring `git add -f` for every world content commit and
risking silent loss of new YAMLs. Anchored to `/dogmud` so it only
matches the binary at repo root, as intended.

## 2026-05-23 — End-of-day hotfix bundle + chunk 3.1

**SECURITY: web client login password no longer mirrored on screen.**
Two-part race condition fixed in the web client login flow. Part one:
the `TEXTMASK` command that switches the input box to password mode
was sent AFTER the password prompt, so anything typed before the
event-loop drained showed as plaintext in the input box. TEXTMASK is
now sent synchronously BEFORE the prompt. Part two: even with a
masked input box, hitting Enter echoed the typed buffer back to the
main MUD scrollback (separate code path from the input-box mask). The
submission-time echo now renders mask characters per byte instead of
the raw password buffer. Telnet clients were never affected (they use
per-character echo + IAC ECHO suppression). Web client users who
played in the last few weeks should consider changing their password.

**Heals no longer help your enemies.** Communion of Flesh and any
other `helparea` spell would heal the mob you were currently fighting
in addition to your allies — the dispatch code populated the player
target list but left the existing aggro-target mob in the heal target
list. Heals now only reach allies (charmed companions) plus players
in the room; hostile mobs are correctly skipped.

**Apex Ironwind drops now respect their declared rarity.** The
Windscour Wyrm and Stone Beetle Queen were dropping their Chrysalis
Core at 100% instead of the intended 5% / 10%. Carried items always
drop at 100% by engine design; per-item dropchance overrides that.
Both apex mobs now carry the core with explicit dropchance values
matching the mob's overall itemdropchance. (9 other mobs world-wide
have similar patterns; logged for content audit, not auto-changed
since some are intentional always-drops.)

**Mob surprise attack now does per-weapon strikes.** When a hidden
mob ambushes you, it now fires a surprise attack PER weapon wielded
— the same mechanic players have always had. Previously mobs only
got the backstab-crit promotion on a single swing. Most stealth mobs
in the world wield a single weapon so the difference is small; rare
multi-weapon stealth mobs got a meaningful damage boost on the
opening round. (Companion mobs benefit too.)

**Companions keep their gear through logout.** Items handed to a
companion, and gear they have equipped, now persist across logout
and login. Previously the gear was attached to the runtime mob
instance which was destroyed at logout. Saved state writes to the
character file alongside the existing companion progression. Note:
the `dismiss` command still destroys companion gear (release is the
explicit "lose the gear" path); only the implicit logout path is
fixed.

**Picking up gear no longer blocked by combat.** You can now `get`
items while fighting. Realism takes a hit (you'd probably keep
swinging, not pause to pick up a sword), but the alternative —
watching wandering mobs walk off with the gear from kills you just
made — felt worse. Other combat-time restrictions (drop, gearup,
equip) are unchanged.

**Sonic shout and toxic bite now respect the right defenses.** Both
mutations previously dealt raw stat-derived damage that ignored
defender mitigation. They now flow through the unified damage
pipeline: sonic shout is gated by Conviction mitigation (mental
resilience), toxic bite's bite damage is gated by Physical mitigation
(armor). High-mitigation targets take less; bare targets take roughly
what they took before. Toxic bite's poison DoT magnitude is
unchanged (DoT pipeline routing is a separate followup).

**Internal cleanup.**
- New `time_of_day` `range:` parameter on the btree condition for
  hour-precise gating (chunk 3.1, foundation for upcoming NPC
  schedules). Existing `period: day` / `period: night` binary form
  unchanged.
- Fold-recall now auto-looks the destination room on arrival (mirrors
  the existing death-respawn auto-look pattern).
- Leaderboards no longer include admin or AI-flagged accounts.
- 36 invalid biome typos fixed across 6 zones (`marsh`/`river`/
  `plains`/`ruins` → registered biome names). 4 warren NPCs in the
  Labyrinth of Low Tunnels reclassified from `aberration` species to
  `human` so they can wear gear properly.
- Orphaned `ForagerForageDwellRounds` + `keyForageTimer` config knobs
  deleted (left over from chunk 2.9's dissolve-cadence-into-YAML
  refactor; future devs tuning them would have seen no effect).
- Surprise-attack lifted to shared `actions.SurpriseAttack` helper so
  player and mob paths can't drift.
- `mobcommands/charge.go` delegates trip resolution to
  `actions.ExecuteTrip` instead of reimplementing the math.
- New `lock` and `unlock` mob verbs (standalone, since player keyring
  logic doesn't apply to mobs).
- New `try_any_active_mutation` btree primitive — mobs and companions
  that evolve new active mutations at runtime can now fire them
  autonomously, preferring rarer ones first.

**Deferred to followup chunks (known gaps):**
- Vendor backfill from forager chests — chests are deposit-only right
  now; the "overflow" promise still needs a chest→vendor flow
  mechanism. Critical.
- Poison DoT magnitude pipeline routing (toxic-bite's DoT half).
- Single-target mutation btree dispatch (`blinding-spit` +
  `toxic-bite` can't yet be fired from `try_mutation_active*`).
- Web client vitals bar doesn't visualize the reserved-pool portion
  yet (server-side reserved-pool getter + GMCP payload + client
  rendering needed).
- 9 other mobs world-wide with carried items + non-100
  `itemdropchance` may have the same drop-rate mismatch as the apex
  Ironwind pair; per-mob triage queued.

## 2026-05-23 — Mob Aliveness 2.10 Followups

**Foragers stash their overflow.** Tova, Halix, and Kessa now bring
their unsold goods home to a locked chest at the end of each vendor
trip — unlocking, depositing, and re-locking before settling in to
rest. Tova gained a new private reedwoven hut deep in Stillwater
Marsh (just north of Spring Pool) where her lockbox lives; Halix
and Kessa use the chests they already had in the steppe alcove and
fernway camp respectively. The chests are real locks: players with
picklock skill or a stolen key can break in, but doing so is theft
and the foragers don't forget.

**Companions and mobs use any mutation they've evolved.** A new
behavior-tree primitive lets mobs autonomously fire whichever
active mutation they currently have, preferring rarer mutations
first. This matters for companions: a companion who evolves a new
active mutation during play will start using it in combat without
requiring their archetype to be hand-edited.

**Sonic shout and toxic bite hit harder against the right defenses.**
Both mutations previously dealt raw stat-derived damage that ignored
target armor. They now flow through the unified damage pipeline:
- Sonic shout (Willpower-driven) is gated by Conviction mitigation —
  resistance comes from mental resilience, not physical armor.
- Toxic bite's bite damage (Strength-driven) is gated by Physical
  mitigation — armor matters now.
- Toxic bite's poison DoT magnitude is unchanged (DoT pipeline
  routing is a separate followup).

Net effect: damage magnitudes shift in both directions depending on
the target's mitigation. High-mitigation targets take less; bare
targets take roughly what they took before.

**Hidden mobs now strike with every weapon, not just one.** Mobs that
ambush from stealth previously got a single backstab-crit-promoted
swing on their opening round. They now fire a full per-weapon burst
from concealment, matching the player path exactly. Most stealth mobs
wield a single weapon so the difference is small; multi-weapon stealth
mobs (rare) get a meaningful burst on their first round.

**Internal cleanup.**
- Surprise attack lifted to `internal/actions/surprise_attack.go` —
  player and mob paths now share one implementation.
- `mobcommands/charge.go` delegates trip resolution to
  `actions.ExecuteTrip` instead of reimplementing the math.
- New `lock` and `unlock` mob verbs (standalone implementations;
  the player keyring concept doesn't apply to mobs).
- New `try_any_active_mutation` and `try_store_excess` btree
  primitives.
- New forager state `StateStoring` inserted between Delivering and
  Recalling for foragers with `storage_chest_room` configured.

**Known limitation flagged for future work:**
- **Forager chests are deposit-only right now.** Items go in but
  don't come back out — there's no chest-to-vendor flow mechanism
  yet. Without that, chests accumulate indefinitely and don't
  actually backfill vendor inventory the way the "overflow cache"
  design promised. A followup chunk will add one of four sketched
  solutions (forager-withdraws-on-next-vendor-trip is the leading
  candidate).

**Deferred to followup chunks:**
- Vendor backfill from forager chests (the missing other half of the
  overflow design — critical, high priority).
- Poison DoT magnitude pipeline routing.
- Single-target mutation btree dispatch
  (`try_mutation_active_at_target`).

## 2026-05-23 — Mob Aliveness 2.10: PvM/MvP/PvP/MvM Parity Audit

**Mobs can now use mutation abilities in combat.** All six active
mutations — blinding flash, blinding spit, healing gel, pacifism aura,
sonic shout, toxic bite — work identically whether a player triggers
them or a mob does. Companions inherit this naturally: any companion
with an evolved active mutation now uses it autonomously per its
archetype's combat AI. Mob archetypes opt in via a new behavior-tree
action `try_mutation_active`, which can list a single preferred mutation
key or an ordered fallback list (first available wins).

**Healing-gel re-balance.** The mutation was secretly using a flat
stat-derived heal (15% of Vitality) instead of the percentage-of-pool
heal the rest of the regen system uses. Corrected to 25% of HealthMax,
which scales with character power rather than just Vitality. For most
characters this is a small buff; for high-HealthMax / low-Vitality
builds it's a noticeable one.

**Sonic shout and toxic bite still bypass the unified damage pipeline.**
Surfaced during the lift but intentionally preserved verbatim — these
will be re-balanced in a future cleanup pass alongside other
pipeline-bypass cases. No observable change to current behavior.

**Sonic shout's "stun" is not actually a stun.** Documented as
prone-knockdown + caster self-deafen (the `ConditionStunned` referenced
in older help text doesn't exist as a code constant). No behavior
change — just naming/help clarity for future updates.

**Surprise attack confirmed to have full parity.** The audit initially
flagged this as a gap; verified that both player and mob paths
implement identical mechanics (per-weapon strikes from hidden state
when the special-move cooldown is available). Unifying the two parallel
implementations into one shared helper is queued as a refactor
followup.

**Companion gear loss reminder.** Heads up — when you dismiss a
companion, any gear they're carrying or wearing is destroyed. Strip
them first if you want to keep it. (Existing behavior; a helpfile
update is queued so this is clearer in-game.)

**Internal cleanup.**
- Six `mutation_*` commands lifted from `internal/usercommands/` into
  the shared `internal/actions/` package (~480 LoC deleted on the
  player side, ~120 LoC added on the mob side, robust shared preamble
  helper).
- Dead `selljunk` mob command deleted — registered but had zero callers
  in any YAML, hook, or AI code. First case study for the new
  "delete divergent verb" parity verdict.
- Full audit of all 119 non-admin player commands and 63 mob commands
  classified against a 6-bucket parity scheme. Tables embedded in the
  chunk spec.
- Runtime parity checker (`AuditCommandParity` startup hook) cleaned
  up: ~40 commands the audit identified as Orthogonal were never added
  to the allowlist; backfilled. 50 startup warnings → 3 (the three
  remaining are deliberate reminders of queued followup chunks).

**Phase 2 of the mob aliveness roadmap is complete** (chunks 2.1–2.10
+ 2.2a, 11 total). Tactical-verb vocabulary substantially closes the
gap between player and mob commands; remaining gaps are tracked as
followup chunks in MEMORY.md.

**Deferred to followup chunks:**
- **Forager locked-chest workflow** — extend forager NPCs to unlock
  their owned storage chest, place/remove goods, re-lock. Bundles the
  `lock` and `unlock` mob verbs.
- **Throwable mobs** — gated on a future "real ranged weapon system"
  design pass so projectile mechanics are designed once for both
  thrown and ranged.
- **Picklock parity** — wontfix. The interactive minigame is intentional
  player-only design; mob lock-bypassing will use a different model when
  needed.
- **Runtime-evolved mutation btree dispatch** — currently a mob (or
  companion) that evolves a new active mutation at runtime won't fire
  it until its archetype's `try_mutation_active` node lists the new
  key. Three fix paths sketched in the followup memory entry.
- **Surprise-attack unification refactor** — extract a shared
  `actions.SurpriseAttack` helper so the player and mob paths can't
  drift.
- **charge.go trip-math duplication** — mob `charge` reimplements trip
  resolution instead of delegating to the shared `actions.ExecuteTrip`.

## 2026-05-22 — Mob Aliveness 2.9: Mob Forage + Salvage

**Foragers join the unified action pipeline.** Tova (Stillwater Marsh),
Halix (Ironwind Steppe), and Kessa (Fernway South) — the three routine
forager NPCs — now run their per-tick forage roll through the same
`actions.Forage` entry point that the player `forage` command uses.
Previously each forager mob had its own per-mob behavior YAML driving
a Go state machine with private foraging logic. Now they share a single
`forager` archetype whose YAML composes `try_forage`, `try_salvage`,
and `wander_territory` btree primitives. The multi-state daily cycle
(Resting → Traveling → Foraging → Delivering → Recalling) stays in
Go via `forager_step`; only the per-tick Foraging loop dissolved into
YAML.

**Salvage is a real verb on the mob side.** The existing mob
`salvage corpse` mobcommand always worked, but its corpse-finding and
yield-rolling logic was its own self-contained code path that didn't
share anything with the player's multi-round Activity-machine version.
Both paths now converge on a new `actions.Salvage` single-tick core.
Player wrapper retains the multi-round CraftingState scheduling (so
the progress UX is unchanged); each per-tick resolve calls into the
shared action. Mob path calls it directly. The `salvage_returns` and
recipe-reverse-lookup yield math is now the same code regardless of
who's salvaging.

**Forage and salvage as btree primitives.** Strategic NPCs can now
compose `try_forage` and `try_salvage` in their archetype trees
without re-implementing the gathering logic. The `try_forage`
primitive returns Success on item found, Failure on miss / cooldown
/ wrong-biome. The `try_salvage` primitive defaults to "first eligible
corpse in room"; an `item_uuid` parameter overrides to specific-item
mode. The `wander_territory` primitive delegates to the existing
forager profile's territory-neighbor logic so a foraging mob still
respects its assigned patrol bounds.

**Latent bug fix bundled in.** The previous mob salvage path emitted a
"The X corpse is no longer here." message when a player's targeted
corpse disappeared between activity start and the final tick. The
initial Task 4 refactor dropped that message; the follow-up restored
a cause-agnostic equivalent ("You can no longer find the corpse you
were working on.") so multi-round salvage activities always close
with player-facing feedback.

**Internal cleanup.** `tickForagerForaging` (~40 lines of Go) and
`npcAttemptForage` (~35 lines) deleted from `behaviortree/actions_forager.go`.
The fatigue counter and carry-cap transition triggers moved to the
top of `actForagerStep` as state-entry guards. Three per-mob behavior
YAMLs removed. ~62 net lines deleted from the state machine code.

**Known deferrals** (logged as followups in MEMORY.md):
- Forager fatigue cadence now ticks only when `forager_step` is
  invoked (full-fallthrough of the YAML foraging selector), not on
  every Foraging-state tick. The 600-round watchdog still prevents
  runaway state. Observable cadence change for foragers in workable
  territories — they may stay in Foraging longer than before. Fixable
  via a dedicated `forager_foraging_tick_bookkeeping` primitive if
  smoke reveals impact.
- The `ForagerForageDwellRounds` config knob and `keyForageTimer`
  constant are now orphaned (written but never read). Mark deprecated
  or remove in a cleanup pass.
- The restored corpse-vanished message is generic — the mob's name
  is no longer threaded through. Wire `SalvageOptions.TargetCorpseName`
  in a follow-up if the specific message matters.

## 2026-05-22 — Mob Aliveness 2.8: Scout / Track / Scan

**Scouts that actually patrol.** Goblin scouts on the Ironwind steppe
now sweep adjacent rooms each idle tick, spot approaching travelers
one room out, and close the distance to engage instead of standing
frozen until you walk onto their tile. The new `scout` archetype runs
a five-branch loop: panic-flee at critical HP, self-defense, search
the current room for hidden threats, scan adjacent rooms for hostiles,
or pursue a fleeing aggro target across room boundaries via active
tracking.

**Three new mob-callable verbs.** `scan`, `track`, and `search` are
now first-class behavior-tree actions — mobs can peek into adjacent
rooms, read visitor trails, or sweep the current room for hidden
entities. The player-side commands lift the same logic into a shared
`internal/actions/` layer, so every behavior is symmetric between
player and mob paths.

**Lookouts get scan-before-ambush.** Bandit lookouts, tunnel watchers,
goblin sentries — any `lookout`-archetype mob — now sees you coming
one room out via `try_scan` and calls for help before you arrive. The
existing `player_enter` ambush still fires; the new branch just lights
up earlier.

**Thieves get silent stealth detection.** A thief that's about to lift
your coin purse first checks the room for hidden rivals via
`try_search`. The detection is **completely silent** — no flee, no
call for help, no behavioral leak — because betraying the detection
would contradict the scout-only-awareness contract. The thief gains
internal soft-target awareness and continues normal thief behavior;
you can't tell from outside whether you've been spotted.

**Leaders chase fleeing aggro targets.** Pack alphas and bandit
chiefs no longer give up at the room threshold. When a target flees
combat, the leader's idle branch runs `try_track` to read the
adjacent-room visitor trail, then `move_toward_tracked` to pursue.

**Active Tracking is a real buff now.** Previously the player `track`
command silently applied buff 26 (Conviction Surge — a +15 strength
combat buff) as a duration token, gifting any player running
forensic recon a free damage bonus. Authored a dedicated buff 86
(Active Tracking, 25-round duration, no statmods) and migrated the
four AddBuff sites + six RemoveBuff sites away from the misuse.

**"Tracking forever" bug fixed.** The room-description renderer in
`roomdetails.go` was gating only on misc-data, never on the buff
itself. When the buff expired or was removed, the misc data persisted
and the "Tracking X… they went north" line kept firing indefinitely.
Added a `HasBuff(86)` outer gate that clears stale misc data on next
room view, plus symmetric cleanup at every existing RemoveBuff site.

**Shadow lifecycle.** Buff 87 (Shadowing) is a sister to buff 86 —
25-round duration, applied on a successful `shadow <target>` and
removed on stop, spotted, or natural expiry. The shadow auto-follow
consumer in `go.go` now gates on `HasBuff(87)` so a stale shadow
state can't drag the player to a phantom destination.

**Mob-target shadow finally works.** Chunk 2.7 added the shadow verb
but only wired auto-follow for player targets — shadow on a mob
applied the buff and set misc data, then went silent when the mob
moved. New `MobRoomChange_ShadowFollow` hook closes the gap: when a
shadowed mob moves, any hidden shadower in the old room auto-moves
with them and gets the same post-move spotted-check as the player-
target path.

**Universal escape gates.** Two new hooks (`MobDeath_TrackingCleanup`
+ `PlayerDespawn_TrackingCleanup`) clear tracking/shadow misc-data
and buffs 86/87 from every character pointing at a dying mob or
leaving player. No more phantom tracking on a corpse or a logged-off
friend.

**Stealth-detection messaging dropped.** When a hidden mob spots
you sneaking into their room, you no longer see "X notices you" —
that message leaked the mob's name when the mob was itself hidden to
you. Same drop for "You no longer feel sneaky" — if you can't see
who spotted you, you can't really know you've been spotted from your
own POV either. The Hidden buff just disappears from your conditions
display. Room observers still see the sneaker visibly emerge.

**Cause-agnostic buff end text.** Buff 86's "The trail grows cold;
your focus slips" and buff 87's "Your quarry slips from view; your
focus breaks" both implied a specific cause (the target got away)
even when fired on timer expiry next to a still-present target. Now
both read "Your focus on the trail/quarry breaks" — fits every
cleanup path (timer, target found, target died, manual stop).

**Thief no longer summons the city guard.** The thief archetype's
`search-before-steal` graft originally called for help on detection,
which for Thornwall mobs resolved via faction allies to the city
gate guard — narratively wrong, since bandits don't summon law
enforcement. The branch is now silent search only.

**Internal cleanup.** `track.go` and `search.go` use the shared
`CalcSearchScore` helper instead of inlining the Perception +
SkillMultiplier formula. The `combat` package import was dropped
from both files as a result.

**Known deferrals** (logged as followups):
- `has_aggro` btree condition doesn't exist; the scout and leader
  archetypes use scan-based detection instead of a direct "do I
  have aggro" gate. Adding the condition would let archetypes
  branch more precisely on combat-state.
- `mob_target_lost` event doesn't exist either; combat-aggro-lost
  is detected indirectly via the scan/track chain on `mob_idle`.
- Faction-rep-based hostile determination on the mob side falls
  back to "any non-charmed player counts as hostile" — proper
  per-faction hostility checking is logged for a future pass.

## 2026-05-20 — Chunk 7: Centralized messaging framework

**Every player-facing line of text now flows through a single
pipeline** (compose → normalize → anonymize → color → wrap →
deliver). The chunk-6 Perception state machine (shipped dormant last
week) is now its consumer. ~2300 broadcast callsites across the
codebase migrated to the categorized API.

**Combat narration colored by weapon and outcome.** Each swing carries
its own color band based on the weapon's damage type. Warhammers and
maces render in warm orange-brown; swords and spears in dusty rose;
claws and bites in dark red-brown; bows in light sky blue; wands and
staves in lavender; fists in sandy brown. Defenses are in greens:
dodge (leaf), parry (lime), block (forest). The 6-armed test
character with four different weapons sees four different colors per
round.

**Spell colors by school.** Cast prep and fold lines render in pale
steel-cyan. Resolves route by the spell's declared school: elemental
in red (fire / ice / lightning damage), enhancement in warm gold
(buffs / shields), mental in lavender (charm / illusion), vital in
sage mint (heal), manifestation in rose pink (summon). Disruptions
and backfires render in warning amber.

**Progression banner.** Skill and stat advancements now render as a
boxed banner — `SKILL ADVANCEMENT` / `STATISTIC INCREASED` centered
on a 64-column rule, with a `from-tier → to-tier` line on the rare
quality-band crossings. Replaces the old `*** You feel your X skills
sharpening! ***` one-liner.

**Style auto-corrects on every broadcast.** "A aggressive" → "an
aggressive", "damage damage" → "damage", missing periods auto-
appended, sentence starts auto-capitalized for combat prose.

**Per-player line wrapping for tabular displays.** `set linewidth N`
(range 40–240, default 80) matches your terminal. The MOTD banner
and inbox separator track this; full table renderers (status,
inventory, who, help) honor it for Go-side widths, with templates
still drawing 80-column boxes.

**Infrared observers see "a figure".** Players using infrared vision
in a dark room now see anonymized red shapes instead of named
characters — names and pet names are stripped from the visual feed
before delivery.

**Username retune.** Username (yellow → cool blue 153), mobname
(cyan → warm tan 180), petname (orange → teal-cyan 108).

**Bug fixes shipped alongside the framework.**
- Companion-name leak: a player's pet name no longer appears in feeds
  of blind or dark-room observers who shouldn't be able to see it.
- Grapple-position name leak (sibling fix): grapplers' names also
  route through the sight gate properly.
- Sneak persistence: stepping into sneak no longer immediately fires
  "You no longer feel sneaky" — buff #9 now persists per the
  Awareness-FSM lifecycle, removed only when the FSM transitions out
  of Hidden.
- Mob corpses + loot drop reliably: a registration-order bug between
  the Death observers caused mob instances to despawn before the loot
  / corpse drop fired. Consolidated into a single observer with
  explicit ordering.
- Room descriptions preserve their side-by-side minimap layout: the
  pipeline's wrap stage no longer wraps pre-laid-out template
  content.

**Internal cleanup.** Duplicate `canSeeInRoom` helpers consolidated.
`sendRoomTextDarknessAware`, the naive byte-count `wrapText`, and
all `SendTextLegacy` / `SendTextVisualLegacy` shims deleted.

**Known deferrals** (logged as followups):
- Tabular templates (status / inventory / who / help boxes) still
  draw 80-column borders even when `set linewidth` is wider.
- Pre-T9 IsQuiet / Deafened filter logic on the `RoomId` events
  branch may be partially bypassed by the per-recipient fan-out;
  affected callers are out of scope for this chunk.
- Standing-combat moves (trip / kick / bash) can fire from grapple
  positions and emit a hit message but no actual state change. Needs
  position-aware variant routing like kick already has (stomp on
  prone, knee on grappled).

The combat-state-machines arc that began with chunk 0 (2026-05-13) is
fully wired up: chunks 0-6 built the substrate (Combat Phase,
Awareness, Life, Activity, Position, Presence, Perception); chunk 7
ties it together and is what the player sees.

## 2026-05-19 — Chunk 6: Perception state machine (dormant)

**Internal-only change.** The engine now tracks every character's
visual state — Sighted or Blinded — as a proper state machine. Today
no gameplay surface uses this; existing dark-room and blindness
handling behaves exactly as before. The primitive is in place for a
future broader messaging-framework upgrade that ties together
color-coded combat text, infrared "red shapes" rendering, line
wrapping, and the long-standing bug where messages can leak through
blindness or darkness with character names visible.

The combat-state-machines arc that began with chunk 0 (2026-05-13)
is now complete — six FSMs (Combat Phase, Awareness, Life, Activity,
Position, Presence, Perception) all shipped. Mob aliveness substrate
work can resume.

## 2026-05-19 — Chunk 5: Presence state machine

**Cleaner AFK and idle handling.** The engine now tracks every
character's "presence" — whether they're actively in the world, idle,
AFK, or disconnected — through a dedicated state machine instead of
scattered checks. Functionally identical for most cases. The one
visible change: an AFK player in a dangerous room can STILL be
attacked (intentional — going AFK in a dangerous place was always a
risk).

**Mob hibernation.** Mobs that have been bored for a while (no players
nearby for a stretch) now go Dormant — they skip their per-round tick
to save engine work. The moment a player enters their room or attacks
them, they wake up to normal Active behavior. Shopkeepers, foragers,
caravan crew, and charmed companions never go Dormant — they're
exempt from idle-out so the living-economy systems keep running
smoothly.

**Quieter sunset.** Legacy ManualAFK, AFKMessage, BoredomCounter, and
PreventIdle fields are gone, along with the MaxMobBoredom config knob.

Chunk 5 closes another step of the combat-state-machines arc; chunk 6
(Perception) is what remains.

## 2026-05-19 — Chunk 4f: Position balance + smoke

**Spell disruption in grapples is now Willpower-mediated.** Previously,
being knocked prone or grappled automatically broke any spell you were
casting. Now, your Willpower mediates a per-round concentration check
— a strong-willed caster can sometimes complete a spell from
underneath, while a distracted one rarely will. The hardest positions
(crucifix, back mount) remain brutal disruptors; the most lenient
(guard from underneath, where your hands are free) gives high-Wil
casters a real fighting chance.

**Comprehensive position-system smoke** across grapple entry,
advancement, dominant-position striking, eat/drink restrictions,
third-party hooks, AI tiebreaker, submission interrupt, and helpfile
language. Followup polish items logged for future chunks.

**Helpfile coverage audit** across grapple, cast, attack, submission,
flee, prone, stand, trip, bash, and related help topics. Removed
mechanical-value leaks (raw formulas, percentage thresholds, cooldown
round counts); tightened language wherever chunk 4f's chance-based
disruption invalidated older wording.

Chunk 4 (Position) is now closed.

## 2026-05-16 — Rich-grapple system live: chunks 4a + 4b + 4c

Three Position-FSM sub-chunks shipped end-to-end on
`feature/mob-aliveness-1.3-crimes` in one day. The 14-state
Position machine + per-round control-axis drift + weapon-reach
utility together make grappling tactically deep: positions
develop over rounds, control shifts based on opposed rolls, and
weapon choice in a grapple actually matters. Branch is merged
to `development`, not yet pushed to prod.

### 4a — Position FSM scaffold (DORMANT)

Built `internal/state/position/` on the chunk-0 framework as the
14-state taxonomy underlying the rich-grapple system. Ships
dormant: zero behavior change, legacy `CombatPosition` enum + all
command writers/readers untouched. 4b cuts over.

- 14 geometric states: Standing / Prone / Supine / Clinch /
  BackStanding / Mount / SideControl / KneeOnBelly / NorthSouth /
  Crucifix / BackGround / HalfGuard / Guard / Turtle. Prone/Supine
  split intentionally — submission paths, recovery difficulty,
  and back-take vulnerability diverge.
- Per-state data: `StandingData` (empty), `ProneData` /
  `SupineData` (Reason + MinRecoveryRounds + KnockdownSource),
  shared `GrappleData` (Reason + Partner + ControlLevel) across
  the 11 grapple states.
- ~75-edge transition graph, 22 trigger constants, 19 Character
  predicates (`IsStanding` / `IsProne` / ... / `IsOnFloor` /
  `IsGrappling` rollup), 10 btree primitives, Life-Dead cascade
  observer (`internal/hooks/Position_Cascades.go`).
- `ControlLevel` enum (Neutral / InControl / LosingControl /
  BecomingControlled / Controlled) reordered so Neutral is
  iota=0 — Go's zero value defaults match the spec (catches
  literals like `GrappleData{Partner: ref}` without explicit
  ControlLevel assignment).
- Behavior Matrix PO-001 through PO-045 PASS or SKIP per
  chunks-0-3 convention.

Spec at `docs/superpowers/specs/completed/2026-05-16-state-chunk-4a-position-fsm-design.md`,
plan at `docs/superpowers/plans/completed/2026-05-16-state-chunk-4a-position-fsm.md`.

### 4b — Position control axis + writer/reader cutover

Lit up the 4a scaffold. Cut over all 11 command-site writers
and ~25 reader sites from the legacy `CombatPosition` enum to
the new FSM, added per-round opposed control rolls with stamina
+ encumbrance penalty curves, threshold-triggered position
transitions, gradient/transition/stamina messaging, 6 new btree
control-axis primitives, and a periodic consistency checker.
Sunset the legacy `CombatPosition` enum + `PositionRoundsMin` +
`GrappleControllerId` + `ConditionGrappleController` +
`internal/characters/combatposition.go` at the end. Net delta:
-169 lines across the sunset commit (`6a9697d5`).

- **Per-round control mechanics:** `Position_GrappleTick.go`
  fires per round for every grappler. Opposed Strength +
  Unarmed-combat roll scaled by stamina + encumbrance penalty
  curves. Margin → control-level delta via `MarginToDelta`
  capped at ±1 per round. Two-consecutive-Controlled gate
  prevents single-round flukes from triggering position
  downgrades.
- **Asymmetric stamina cost:** controller pays less per round
  than controlled side (encourages opportunistic top-control
  play instead of immediate submission attempts).
- **Threshold transitions:** Controlled → `DefaultEscapeTarget`
  (Mount → HalfGuard, etc.). Pair-coordinated via
  `TransitionPair`.
- **Messaging contract** (`Position_Messaging.go`,
  per-grapple-cooldown-gated): gradient messages on control
  shifts, transition messages on position changes, stamina
  warning when resource at risk. YAML config + templates load
  at boot from `_datafiles/world/dogmud/grapple-messages.yaml`.
- **6 new btree control-axis primitives:**
  `mob_is_in_control`, `target_is_being_controlled`,
  `mob_low_grapple_stamina`, `target_low_grapple_stamina`,
  `mob_position_threshold_winning`,
  `mob_position_threshold_losing`. Together with the 10 from
  4a, 16 total position primitives end of 4b.
- **4 formal pair invariants** enforced via `TransitionPair` +
  tested via `ValidateGrapplePair` + backstopped by periodic
  `Position_ConsistencyCheck` observer that scans live grapple
  pairs every N rounds and force-breaks any pair that drifts
  out of invariant.
- **Sunset:** `CombatPosition` field, `PositionRoundsMin`,
  `GrappleControllerId`, `ConditionGrappleController` constant,
  `internal/characters/combatposition.go` (legacy enum +
  `IsGroundPosition` / `IsGrapplePosition` /
  `GetSpeedMultiplier` / `GetPositionColor` / `GetWorstPosition`
  helpers). Per-state data slots (`ProneData.MinRecoveryRounds`,
  `SupineData.MinRecoveryRounds`) replace the legacy fields,
  with a new `Position.ExtendRecoveryRound()` helper for stomp.
  `c.IsController()` derives from `GrappleData.ControlLevel`.
- **Smoke debugging** surfaced a long-standing shared-state-
  machine bug in `mobs.newMobByIdInternal` — `mob := *m`
  shallow-copied the template Character including pointer-typed
  Life / CombatPhase / Position / Awareness / Activity
  machines AND the `combatPhaseWired = true` guard. Every
  spawned instance shared the template's machines; observers
  wired on the template fired with the template's `*Character`
  (`MobInstanceId=0`), so the mob despawn cascade silently
  skipped. Fix: `Character.ResetForMobInstance()` nils the
  machine pointers + clears the guard after the shallow copy,
  so the next `Validate()` builds fresh per-instance machines
  and re-fires `OnCharacterCreated`. Saved as a class-of-bug
  memory (`feedback_shallow_copy_shared_pointers.md`) since
  this pattern is easy to repeat anywhere the codebase clones
  a Character / Mob struct.
- **Mid-flight fixes** during the smoke loop: grapple pair
  atomic break on death, `Character.userId` seeded on
  `LoadUser` and `LoginUser` (was 0, causing `TransitionPair`
  to fail with `ErrPartnerRequired`), prompt `{pos}` token
  sourced from CombatPhase not legacy Aggro, 2-consecutive-
  Controlled gate added, grapple-tick drift capped at 1 per
  round, hidden defenders forced Visible in
  `handleCombatRound`, highwayman idle emotes stripped (were
  breaking stealth on hostile lookouts), silent flee-block /
  cornered paths got messaging, flee blocker resolution
  refactored to shared `combat.ResolveFleeBlockers` helper.
- **Behavior Matrix:** PB-001 through PB-080 across
  `position_test.go` and per-package integration tests. Mix
  of PASS / SKIP. Chunks 0-4a regression clean. 176-test
  position package suite green.

Spec at `docs/superpowers/specs/completed/2026-05-16-state-chunk-4b-position-control-axis-design.md`,
plan at `docs/superpowers/plans/completed/2026-05-16-state-chunk-4b-position-control-axis.md`.

### 4c — Position × Weapon Utility (reach model)

Made weapon choice in a grapple matter. Single `Reach float64`
(meters) field on `ItemSpec` plus a default-by-subtype lookup;
position radius curve in the combat package; `radius / reach`
formula floored at 0.15 wired into the per-swing damage path.
Bladed weapons (Slashing / Cleaving / Stabbing / Shooting) in
grapples render with Bludgeoning vocabulary so the fiction
tracks the damage penalty. Phase-1 YAML migration is zero by
design — every existing weapon inherits its subtype default;
per-item overrides land post-smoke as balance feedback comes in
(`lake-iron-hook-spear` was the first such override — Stabbing
default 0.3m was wrong for a 2.0m spear).

The cheap chunk between heavyweight 4b and the upcoming 4d.
No FSM changes, no new btree primitives, no sunsets. ~12 file
touches, ~400 LOC production code.

- **Reach taxonomy** in `internal/items/reach.go` covers all
  in-engine weapon subtypes. Natural attacks 0.1–0.5m (fist
  0.1, claws/bite 0.15, sting 0.2, slam 0.3, gore 0.4,
  whipping 0.5). Melee: Stabbing 0.3, Cleaving 0.9, Slashing
  1.0, Bludgeoning 0.8. Shooting 1.0 (melee-fallback). Caster:
  wand 0.4, sceptre 0.6, staff 1.5. Authors leave reach empty
  for normal items (subtype default applies); override per-item
  only for outliers.
- **Position radius curve** (`internal/combat/reach.go`):
  Standing / Prone / Supine / Turtle unbounded (no penalty).
  Clinch + BackStanding share standing-grapple radius (0.5m).
  The 8 ground-grapple states share ground-grapple radius
  (0.3m). Three new balance knobs:
  `ReachStandingGrappleRadius`, `ReachGroundGrappleRadius`,
  `ReachUtilityFloor`.
- **Pipeline integration:** `CalcReachAdjustedItemMult(weapon,
  attacker)` composes weapon `damage_multiplier` with the
  reach utility. Single call site in `combat_helpers.go:
  buildWeaponSetup`. Kick variants route through the same
  helper; grapple/trip/bash stay reach-agnostic (force-driven,
  not weapon-driven).
- **Bludgeon narration:** when `ShouldBludgeon(reach, radius)`
  fires for a bladed weapon, the attack-message subtype swaps
  to Bludgeoning at the GetAttackMessage site in
  `buildAttackMessages`. Caster (Wand / Sceptre / Staff) and
  natural-blunt (Fist / Claws / Bite / Sting / Slam / Gore /
  Whipping) subtypes exempt. Existing Bludgeoning templates
  use `{itemname}` interpolation, so "You bash the iron
  longsword's pommel into the bandit" renders without bespoke
  pommel-strike vocabulary.
- **Smoke-verified in production** (twice — first session
  confirmed clinch bludgeon swap; followup with new test
  fixtures confirmed warhammer no-swap + wand/staff caster
  exemption):
  - Longsword standing: full slashing vocab + damage
  - Longsword in Clinch: "CRITICAL BASH... steel longsword"
    (bludgeon swap firing)
  - Warhammer in Clinch: "CRUSHES" — identical vocab to
    standing (Bludgeoning subtype exempt from swap)
  - Wand in Clinch: "CRITICAL ARCANE STRIKE" + "jab... willow
    wand" (caster exemption — vocab preserved)
  - Staff in Clinch: "crash your oak staff" (caster
    exemption, staff channel preserved)

Spec at `docs/superpowers/specs/completed/2026-05-16-state-chunk-4c-position-weapon-utility-design.md`,
plan at `docs/superpowers/plans/completed/2026-05-16-state-chunk-4c-position-weapon-utility.md`.

### Smoke followups (post-chunk-4c)

Three small additions surfaced as the smoke tests played out:

- **`help attack` reach section.** The chunk-4c T9 doc pass
  edited `attack.template`, but `attack.md` (also present in
  the dogmud helpfiles dir) shadows the `.template` in the
  engine's help-lookup order. Edited `attack.md` directly to
  add the reach + grapple paragraph alongside the legacy
  chance-to-hit / crit-chance prose. Grep confirmed `attack`
  was the only chunk-4c-touched helpfile with both `.md` and
  `.template` siblings.
- **`mob heal [instId]` admin command.** Restores a mob's
  Health / Stamina / Conviction to max so testers can run
  sustained combat against an otherwise-killable mob to
  observe multi-round mechanics (grapple drift, weapon-reach
  narration, per-round control cascades). Two forms:
  `mob heal <instId>` heals a specific mob, `mob heal` (no
  id) heals every mob in the room. Permissioned under
  `mob.spawn`. Helpfile updated at
  `_datafiles/.../admincommands/help/command.mob.template`.
- **`training_post` mob (id 9005, Test Arena zone).** Hostile,
  brawler AI, 5000 max HP / 5000 stamina, vit-100, sharp
  stick. Hits back so combat doesn't end early but pulls
  every punch — designed for sustained combat-mechanic
  observation. Spawn with `mob spawn 9005` or
  `mob spawn training post`. Replaces the need to repeatedly
  spawn sparring partners that die in 4-6 rounds against an
  over-leveled smoketester.

### Roadmap status

Chunks 4a, 4b, 4c all Done in `COMBAT_STATE_ROADMAP.md`. Next
sub-chunk in the rich-grapple series is **4d — Submission
rework**: opportunistic submissions gated on (Position,
ControlLevel), submission outcomes (choked, damaged limb, tap,
continue), rework/sunset the current `submit` special-attack
command. Mob aliveness work stays paused for chunks 4d-6.

---

## 2026-05-12 — Phase 2 tactical: chunks 2.4 + 2.5 + 2.6

Three Phase-2 tactical chunks shipped on
`feature/mob-aliveness-1.3-crimes` in one day (14 / 41 done).
Branch carries chunks 1.1–2.6; merged to `development`, not yet
pushed to prod.

### 2.4 — Mob `consider` + threat-aware behaviors

Consolidated the `consider` math via the actor pattern (mirroring
chunk 2.1's `buy` consolidation) so players and mobs share the
same code path. Reframed from the original "covet a player's
gear" half (dropped — players don't drop gear) into reactive
lookout and opportunistic predator patterns.

- New shared function `actions.Consider(actor, target) → ConsiderResult`.
  Player wrapper collapses to ~15 lines (~830 lines deleted);
  `internal/mobcommands/consider.go` is the parallel mob wrapper
  (`MobActor.SendText` no-op so the math runs silently).
- New btree primitives: `target_power_ratio_above` /
  `target_power_ratio_below` (condition) and
  `target_weakest_mob_in_room` (action). Target resolution chain:
  `Event.UserId` → `Aggro.MobInstanceId` → `Aggro.UserId`
  (matches `actions.ResolveAggroTarget`).
- `mob.HatesMob` predicate gates predation — faction/pack
  awareness without coupling to the 1.2 substrate.
- Demo wiring: `lookout` archetype gains `player_enter` ambush
  branch (`target_power_ratio_above: 1.0` — outclass before
  ambushing); new `predator` archetype copies generic_fighter
  + adds a leading `mob_idle` predation branch
  (`ratio_below: 0.85`); 3 ironwind wolves (steppe 205, young
  206, scarred 223) flip to predator. Alpha wolf 215 retained
  `leader` archetype to preserve rally/warcry behavior; future
  `predator_leader` hybrid logged as follow-up.
- PowerScore audit deliverable: new "Power Scoring & Gear
  Contribution" section in `internal/combat/context.md`
  documenting how equipment flows through the existing
  `ValueAdj` / mitigation pipes (no math changes).

Spec at `docs/superpowers/specs/completed/2026-05-12-mob-aliveness-2.4-mob-consider-design.md`,
plan at `docs/superpowers/plans/completed/2026-05-12-mob-aliveness-2.4-mob-consider.md`.

### 2.5 — Mutations on mobs (body-plan gating + intrinsic mutations)

Generalized chunk 2.2a's incorporeal-only mutation support into
a full body-plan gating model. Species declare what body parts
they have; mutations declare what they require. Species can
additionally declare intrinsic mutations that stack additively
with acquired mutations at character init.

- Schema: `Species.BodyParts []string` + `IntrinsicMutations
  map[string]int` (yaml `body_parts:` / `intrinsic_mutations:`).
  Canonical seven-tag set: `arms, hands, legs, eyes, mouth,
  skin, tail`. `MutationSpec.RequiresArms bool` → `RequiresBodyParts
  []string`. Boot-time validation panics on unknown tags or
  unknown mutation ids in intrinsic_mutations.
- New: `Character.ApplyIntrinsicMutations(species)` helper —
  cap-aware additive merge at init time (`MutationMaxRank = 4`,
  chunk-2.2a convention). Called from mob spawn + player creation.
- Gating sites: random-roll pool (`GetWeightedPool` now takes
  `*species.Species`), curated `SpawnMutations` path on mob YAMLs
  (latent bug fix — was applying unconditionally), 4 mid-game
  acquisition sites in user-tick / btree quest action / quest
  engine bridge.
- Migration: all 35 existing species + 4 new elemental species
  (sand, storm, ice, smoke) — total 39 species YAMLs touched.
  17 mutation YAMLs gained `requires_body_parts:` declarations.
  Five `instance_planar_oasis` elemental mobs repointed: king
  kept on magma + new mob-YAML `spawnmutations: [large]` (top-
  level, NOT under a `mutations:` map — caught in smoke); queen
  moved to new ice species (dropped her chunk-2.2a
  `incorporeal:4` override since her crystal/water form is
  corporeal per description); prince moved to new smoke species.
- Cleanup: redundant `mutations: { incorporeal:4 }` overrides
  removed from 4 `summons` mobs (wraith/spectre/fire/air) —
  incorporeal is now intrinsic on the species.

Spec at `docs/superpowers/specs/completed/2026-05-12-mob-aliveness-2.5-mutations-on-mobs-design.md`,
plan at `docs/superpowers/plans/completed/2026-05-12-mob-aliveness-2.5-mutations-on-mobs.md`.

### 2.6 — Sunset legacy tactics engine

Reframed from the original "fix the Edrin priority race"
band-aid into the structural fix: deleted the legacy
`internal/mobai/` tactics engine entirely and migrated all 44
tactic-using mobs to the behavior tree (btree) system. The
Edrin priority-race bug is now structurally impossible (btree
selectors are inherently priority-ordered, no async reaction
queue racing `InitiateCast`).

- ~1,144 net lines of legacy code deleted. `internal/mobai/`
  directory removed entirely (10 files: tactics.go, reactor.go,
  actions.go, types.go, memory.go, triggers.go + tests). The
  `CombatMemory` substrate (grudge tracking across flee /
  re-engage) was preserved at `internal/mobs/combat_memory.go`
  — it was used outside the tactics engine.
- Zero new btree primitives — existing `mob_has_buff` + invert
  decorator covers the legacy `missing_buff:N` trigger.
- 5 existing archetypes (`generic_fighter`, `predator`,
  `leader`, `lookout`, `tank_taunter`) gained a shared
  `mob_hurt + mob_health_below:25 → flee` panic-flee branch as
  FIRST child. tank_taunter additionally gained a
  `mob_hurt + mob_health_below:20 → callforhelp` branch
  (absorbing the `tank` preset). ambusher gained a
  `mob_combat_round + target_is_casting → trip` branch
  (absorbing the `ambusher` preset's third rule).
  Post-smoke fix: panic-flee REMOVED from tank_taunter — flee
  preempted callforhelp at the threshold boundary; tanks
  semantically shouldn't flee.
- 1 new shared archetype `defensive_caster` absorbs 4 mobs
  from the `defensive_caster` and `caster_backline` presets
  (goblin_shaman 219, tunnel_shaman 74, bandit_caster 285,
  elemental_queen 321).
- 5 new per-boss archetypes preserve unique spell rotations:
  `boss_edrin`, `boss_sylara`, `boss_rhett`, `boss_soren`,
  `boss_chrysalis_phantom`.
- 44 mob YAML migrations strip `tactic_preset:`, `tactics:`,
  `reaction_delay:`, `tactical_discipline:`. The
  corresponding 4 `Mob` struct fields removed.
- Known follow-up: Edrin/Sylara's `conviction-ward` opening
  cast has no buff self-gate (conviction-ward is a shield
  spell with no `buff_id`). Bosses re-cast wastefully after
  the shield expires — behavior is not broken, just wasteful.
  Polish item for a future tuning pass.

Spec at `docs/superpowers/specs/completed/2026-05-12-mob-aliveness-2.6-sunset-tactics-engine-design.md`,
plan at `docs/superpowers/plans/completed/2026-05-12-mob-aliveness-2.6-sunset-tactics-engine.md`.

---

## 2026-05-09 — Phase 1 substrate complete (chunks 1.6 + 1.7)

Two more aliveness substrate chunks shipped on `feature/mob-aliveness-1.3-crimes`,
closing out **Phase 1** of the MOB_ALIVENESS_ROADMAP (7 / 40 done).
Branch carries chunks 1.1–1.7; not yet merged to development.

### 1.6 — NPC-to-NPC Relationships

Mob templates now declare a kinship/friendship/rivalry/lover/employer-
employee graph inline in their YAML. Engine builds an in-memory
graph at startup with auto-mirror — symmetric edges (family, friend,
rival, lover) reverse the same type, asymmetric (employer ↔ employee)
flip. Subtype is per-side flavor ("brother," "wife," "drinking-companion").
Permissive validation: bad edges warn-not-panic.

- Public API: `RelationsOf`, `RelationsOfType`, `KinOf`, `AlliesOf`,
  `RivalsOf`, `RelationsBetween`, `AreRelated`, `EmployerOf`,
  `EmployedBy`, `AllRelations`, plus mutation `Add` / `Remove` /
  `ChangeType` (in-memory v1; persistence overlay deferred).
- Admin command `relationship show / between / add / remove / list`
  + helpfile.
- Future consumers: 4.5 reactive goal seeding (revenge), 3.6 NPC↔NPC
  idle conversation.

Spec at `docs/superpowers/specs/completed/2026-05-09-mob-aliveness-1.6-npc-relationships-design.md`,
plan at `docs/superpowers/plans/completed/2026-05-09-mob-aliveness-1.6-npc-relationships.md`.

### 1.7 — World-Model Facts

Standing-fact registry plus per-NPC awareness store. The
`recentGossipEvents` TempData that the gossip pipeline used for
event dedup is now a persistent on-disk awareness file —
`heard_events` (bounded FIFO via `FactsHeardEventsMax`, default 32)
sit alongside `known_facts` in the same `facts.awareness/{mobId}.yaml`.
`buildGossipLine` was migrated; existing event-only output is
preserved, and known facts now mix into the gossip candidate pool
(70% events / 30% facts when both pools are populated).

- Three withdraw signals: manual `Withdraw`, time-based
  `expiry_round` + `PruneExpired` sweep, auto-withdraw via
  `withdraw_on_respawn_of` field on the fact (new RoomChange
  listener fires when the bound mob's instance enters a room).
- Lazy-filter on read for awareness × registry join — withdrawn /
  expired facts are skipped without active cleanup.
- Worldevents got a stable `Id uint64` field (atomic-counter at
  emit time) so awareness can reference events by id.
- Mob YAML extension: `knows_facts: [factId, ...]` for inline
  authoring; seeded into awareness at `mobs.LoadDataFiles`.
- Admin command `fact list / show / declare / withdraw / expire /
  prune-expired / awareness / teach / forget / forget-all` +
  helpfile.
- New `fact-default` gossip template family ("I heard {description}"
  / "Word is, {description}" / "They say {description}").

Spec at `docs/superpowers/specs/completed/2026-05-09-mob-aliveness-1.7-world-facts-design.md`,
plan at `docs/superpowers/plans/completed/2026-05-09-mob-aliveness-1.7-world-facts.md`.

### Backfilled `context.md` for chunks 1.1–1.6

Per a new aliveness-roadmap maintenance rule: every chunk that
creates a new `internal/<package>/` ships a `context.md` in the
established DOGMud style. Chunks 1.1–1.5 missed this; chunk 1.6's
plan included the backfill. Now present:
`internal/{opinions,factions,crimes,knowledge,bounties,relationships,facts}/context.md`.

### Path-doubling fix for chunks 1.4 / 1.5 / 1.7

Chunk 1.7's review caught that knowledge, bounties, and facts
packages all added `world/dogmud` to a `DataFiles` config that
already includes it — runtime data was landing at
`_datafiles/world/dogmud/world/dogmud/{knowledge,bounties.yaml,facts.yaml}`.
Same bug class that chunk 1.2 fixed for opinions/factions originally.
All three packages now use the unwrapped path. No data migration
required since chunks 1.x are feature-branch only and never reached
prod.

## 2026-05-06 — Crafter output routes to shop

Hotfix for a regression where crafter mobs' gear-grade crafts (iron
daggers, bucklers, leather armor — anything with combat stats)
landed in the mob's backpack instead of shop stock. Players saw
only the sub-component crafts (steel ingots, etc.) in the shop list.
Cause: the Priority-1 self-gear-upgrade selector flagged gear-grade
recipes as "upgrades" for the mob whenever an equipment slot was
empty, which is most slots on a shopkeeper crafter like Kerra. The
craft success path then routed to `mob.Character.StoreItem` rather
than `shopInv.AddStockAtRound`. Fix: all crafted output now lands
in shop stock regardless of craft selection priority. Priority-1
still triggers gear-grade crafts even when narrowly unprofitable
(so shops carry actual weapons/armor, not just intermediates).

## 2026-05-05 — Economy Scoring Refactor

Five-axis economy health scoring replacing the single weighted-fill score
on the admin dashboard. Spec at
`docs/superpowers/specs/completed/2026-05-05-economy-scoring-refactor-design.md`,
plan at `docs/superpowers/plans/completed/2026-05-05-economy-scoring-refactor.md`.

### What changed

- **Five score axes** — Stock, Throughput, Input Rate, Logistics Health,
  Shop Gold — each answering a different question. Old `PerShopScore` is
  retained as `StockScore` (just renamed in the dashboard).
- **Throughput score** measures Time-to-Refill (TtR): the player-facing
  "how long does iron ore stay out of stock" experience, weighted heavily
  toward common materials so crafting-grind viability drives the score.
- **Input rate score** measures items entering the supply per game-day
  (forager deliveries + restock cycles), per zone, against an
  auto-derived target.
- **Logistics health** for caravans and foragers is now a composite of
  cycle rate and cargo flow with hard multipliers for stuck (×0.4) and
  despawned (×0). Halix-despawning and Kessa-stuck failure modes now
  read near-zero on the dashboard instead of moderate.
- **Shop gold score** surfaces merchant liquidity: a merchant with no
  gold can't buy from players, which was previously invisible.
- **Per-rarity-tier restock cadence** replaces the single global ticker.
  Commons (tier 50) refill every 1 game-hour; rares (tier 10) every 5
  game-days as a slow backstop above forager/sale input.

### Data layer

- New persistent counters on `ShopInventory`: `SalesCount`, `BuysCount`,
  `RestockCount`, `StockEvents` (rolling 7-game-day window),
  `CurrentDepletion`. Drives TtR scoring.
- `LbsDelivered` cumulative counter on caravans and foragers. Drives
  logistics cargo-flow scoring.
- All zero-default; existing shop YAMLs and snapshots load cleanly with
  no migration step.

### Dashboard

- 5-card top row: Overall, Stock, Input, Throughput, Shop Gold.
- New Throughput table: per-shop TtR by tier band, per-window medians.
- New Input Rate table: per-zone rate with source breakdown
  (forager / restock) and tier mix.
- Logistics panels gain Multiplier and Lbs Delivered columns.
- Stock table relabeled and gold-score column added; noisy
  per-window stock-score-delta cells removed.

### Configuration

New `Balance` knobs (all overridable in `_datafiles/config.yaml`):
`RestockCadenceTier{50,40,30,20}Hours`, `RestockCadenceTier10Days`,
`TtRTargetTier{50,40,30}Hours`, `TtRTargetTier{20,10}Days`,
`TtRWindowGameDays`, `LogisticsStuckRounds`, `LogisticsStuckMultiplier`,
`ScoreWeight{Stock,Input,Throughput,ShopGold}`. Defaults set in code so
old config files continue to load.

### Smoke-test follow-ups

Same-day fixes that surfaced once the new dashboard had eyes on
zone-by-zone health:

- **Eager-spawn shop-bearing rooms at boot.** Shopkeeper mobs in zones
  without players were never instantiated — only the explicit
  `systemNPCAnchorRooms` list (foragers + caravan) got pre-spawned.
  Result: Stillwater, Sanctum Basin, Watchers Crossing showed flat
  zero on the input rate dashboard because no `MobIdle` ticks ever
  fired for their shopkeepers. `main.go` now scans every loaded room
  at boot and `Prepare()`s any with `HasShop()` spawninfo.
  `IsEssential()` extended so shop-bearing rooms aren't unloaded by
  `RoomMaintenance`.

- **Crafter consumption tracking.** Crafter mobs now use round-aware
  `RemoveStockAtRound` / `AddStockAtRound` so their consumption
  marks `CurrentDepletion` and refills push `StockEvent`s — the
  TtR throughput score sees crafter-caused depletions instead of
  only player buys. New `ConsumedByCrafterCount` counter on
  `ShopInventory` captures per-shop crafter outflow. `SaveShop` is
  called after successful crafts (and salvage) so freshly-crafted
  output items survive server restart.

- **Per-ingredient stock-reserve floor.** Crafter mobs no longer
  drain their own ingredient stock to a single unit. New
  `CrafterIngredientReservePct` config knob (default 0.25) keeps
  at least 25% of `MaxStock` of each ingredient available for
  player purchase. Per-ingredient check, hard floor of 1 for tiny
  `MaxStock` cases.

- **Unrated-item tier-50 fallback.** 145 of 213 weapons / armor /
  consumables predate the rarity_tier system and have no tier
  field — they were invisible to the new per-tier `RestockTier`
  ticker. `RestockTier` now defaults `RarityTier == 0` to 50
  (commons, hourly cadence). Tutorial NPCs (Adela's tutorial gear)
  restock again. Per-tier audit + tagging tracked as a follow-up.

- **Forager fixes.**
  - Halix marked `non_combatant: true` so hostile steppe mobs can't
    aggro. He was dying mid-cast-fold-recall to goblin/wolf hits;
    death calls `Suicide` which permanently destroys the instance.
  - Kessa & Tova got a direct-teleport recall replacing
    `cast fold-recall`. The fold-cast machinery only advances
    inside the combat loop, so foragers recalling outside combat
    set `CastingState` and froze forever. Direct teleport bypasses
    the cast system entirely.
  - `ForagerRestDurationRounds` exposed as a config knob (default
    40 rounds, down from a hardcoded 120) for cycle-pacing tuning.

- **Prewarm zone-key fix.** `prewarmThroughputFromPersistedFiles`
  for both forager and caravan keyed the cache by snake_case
  directory name while runtime callers use display-name zone via
  `mob.Zone`. Result: phantom duplicate cache entries and
  `SaveAllThroughputs: no cached entry` errors on every shutdown.
  Prewarm now keys by the YAML's `zone:` field (display form) so
  prewarmed and runtime entries share a key.

- **Validator fix for shared component tags.** `ValidateRecipeIngredientTags`
  picked one arbitrary item per `ComponentTag` for validation.
  Map iteration is randomized in Go, so when multiple items shared
  a tag (four bottles all tagged `bottle`), boot intermittently
  panicked if the chosen item lacked the recipe's discipline.
  Validator now checks "at least one item with this tag has the
  discipline" — eliminates the boot-roulette panic.

- **Stillwater bank.** Town tier-1 settlement now has a counting
  house bank with NPC clerk (mob 356, room 5100). Tutorial-style
  bank flavor matching the existing Thornwall bank pattern.

- **Multi-quantity sell** (`sell 5 iron-ore`, `sell all iron-ore`,
  `sell all.iron-ore`) mirroring the existing multi-buy parser.
  Bare `sell all` with no item rejected as too easy to fat-finger.

- **Bank storage stacking.** Stackable items (components, food,
  drink, potions, grenades, ammo) now consume one slot per stack
  in the player's bank instead of one slot per unit. Lazy on-load
  migration of legacy `Items []Item` into the new `Slots
  []StorageSlot` shape. Storage fees billed per slot. No flag day.

## 2026-05-04 — Vendor Polish Hotfix

Two post-merge fixes caught during smoke testing the same day.

### Bug fixes

- **Shopkeepers re-seeding at 500g instead of YAML values.** Three
  layers of bug:
  - `RegisterMobShop` hardcoded `startingGold = 500`, ignoring
    `mob.Character.Gold` from the YAML — Phase 7's bumps to 1000g
    specialist / 5000g general never flowed through.
  - `PrewarmShopForSpawnPlacement` (which runs at boot for every shop
    placement before real mobs spawn) built a synthetic Mob without
    forwarding `Gold`, so even after the first fix the prewarm path
    re-floored everything to 500g.
  - Persisted shop YAMLs from the buggy boot survived a server
    restart; only a fresh wipe of `_datafiles/world/dogmud/shops/`
    forces re-seed from the (now-correct) seeding code.

  Specialists now correctly seed at 1000g, generals at 5000g.

- **Vendors rejecting tagged items they should buy** (Maren refusing
  cattail cloak, Kerra refusing arena tower shield). `EvaluateBuyRules`
  was pricing items not in the vendor's stock list at the 5× scarcity
  ceiling (`current=0, restock=1` → ratio 0 → `PriceCeiling = 5.0`),
  pushing the buy offer above the gold-reserve floor and self-rejecting.
  Now: stocked items still get full dynamic scarcity pricing; unstocked
  items use flat `value × BuyRatio`. Opportunistic vendor buys work
  regardless of whether the shop normally stocks the item.

### Deploy step

Wipe the shop save directory on prod **before restarting** so the
gold reseeds from the new code path:

```bash
./tools/economy/wipe_shop_state.sh
```

Players' personal gold and inventories are untouched.

## 2026-05-04 — Vendor Types & Economy Polish

Big economy overhaul. Buy rule rewrite, per-vendor audit, tier-50/40
baseline restock layered onto caravan/forager flow, forager stuck-state
watchdog, dashboard rework with stock-score-delta + per-rarity-tier
throughput bars.

### Vendor system overhaul

- **Item-side `vendor_categories` tag.** Every salable item now carries
  one or more discipline tags (`alchemy`, `blacksmithing`, `cooking`,
  `enchanting`, `jewelcrafting`, `tailoring`). Cross-cutting mats like
  iron ingot are multi-tagged (`[blacksmithing, jewelcrafting,
  tailoring]`). Lore / flavor / removed-from-game items get
  `not_salable: true` instead of relying on value gymnastics.

- **New buy rule.** Single-rule tag-overlap replaces the old 5-rule
  chain (quest / craft-material recipe-walk / gear-upgrade / potion /
  general-fallback). Reject conditions in order: quest item, declining
  potion, untagged item, vendor's `craft_support` doesn't match any of
  the item's tags, vendor at MaxStock, or buying drops below gold
  reserve. Removes ~80 lines of rule-helper code.

- **No more gear-upgrade purchases.** Specialist shopkeepers no longer
  buy random equipment — they're non-combatants who never wore what
  they bought anyway. The behavior was vestigial.

- **Apothecary Ilsa now buys all alchemy mats.** Previously the
  recipe-walk gating rejected mats not in her specific recipe list.
  The new tag-overlap rule accepts every alchemy-tagged item.

### Per-vendor audit

- **6 NPCs reframed as questgivers / flavor mobs:**
  Korvath (52), Yenna (53), Sigrid (333), Haral (278), Whisper (273),
  Bram (348). Stripped `crafter` / `crafterskill` /
  `crafterrecipeids` / `crafterrestockmaterials` / `craft_support` /
  `shop` fields. Korvath + Yenna keep `non_combatant: true` for
  questline integrity. Bram drops the `noncombat_shopkeeper`
  archetype entirely.

- **Specialist shopkeeper gold bumped to 1000g** (was 200/300/500
  variable). 12 NPCs: Kerra, Voss, Thornwall food vendor, Tess, Vael,
  Maren, Brynn, Tov Brann, Brindle, Ilsa, Edda, Kess.

- **General store gold bumped to 5000g** (was 400/500). 4 NPCs:
  Adela, Brecca, Siv (fence), Wulf.

### Restock pacing

- **Tier-50 and tier-40 mats now refill at every shop** on the
  existing crafter tick. Caravan-served zones (Stillwater, Thornwall)
  used to fully suppress that path, leaving common mats reliant on
  caravan/forager throughput. Now baseline tier-50/40 supply layers
  on top, while rarer tiers (30/20/10) still flow through caravan +
  forager exclusively.

### Forager reliability

- **Stuck-state watchdog.** Foragers wedged in any state for more
  than `ForagerStuckThresholdRounds` (default 600) get force-reset
  to Recalling — they head home, dump satchel into the lockbox, and
  re-cycle. Logs a `Warn` on every reset. Should end the periodic
  Halix "(not active)" mystery.

- **Dashboard distinguishes despawned vs idle.** A forager whose
  mob isn't currently spawned shows `(despawned)`; a live mob with
  empty BTreeState shows `(idle, no state)` plus a structured Warn
  log. Adds `StuckRounds` field for at-a-glance stuck detection.

### Dashboard rework

- **Stock-score-delta replaces gold-delta** in the per-window
  columns (1h/6h/1d/3d/1w). Each shop's `StockScore` is
  `sum(Current) / sum(MaxStock)`; the column shows the change in
  percentage points between snapshots. Gold value still visible as a
  static column.

- **Tier-color bars replace bucket-color bars.** Five tier classes:
  50 (grey), 40 (green), 30 (blue), 20 (purple), 10 (gold). Applied
  to shop stock bars and to new caravan/forager throughput rows.

- **Per-rarity-tier throughput bars** for caravan + forager. Each
  delivery to a destination shop bumps a per-tier counter on the
  corresponding mob; dashboard renders the window-delta as a
  proportion-stacked tier bar. Caravan pickups don't count — only
  destination drop-offs.

- **Names work for un-spawned shopkeepers.** When the NPC isn't
  currently in the world, the dashboard now falls back to the mob
  template's name instead of showing `#<mobId>`.

### Persistence

- **Two new gitignored runtime directories:**
  `_datafiles/world/dogmud/foragers/<zone>/<mobId>.yaml` and
  `_datafiles/world/dogmud/caravans/<zone>/<mobId>.yaml`. Track
  cumulative `DeliveriesByTier` counters across reboots. Boot
  prewarm + graceful-shutdown save mirror the shops/ pattern.

- **`NotSalable bool` field on ItemSpec.** Replaces the brittle
  "Value <= 0" skip in the vendor validator with an explicit opt-out.
  38 lore / flavor / legacy items got `not_salable: true`.

### Manual deploy step

⚠️ **Before starting the new server on prod**, wipe the persisted
shop save state so shops re-seed fresh from the new mob templates:

```bash
./tools/economy/wipe_shop_state.sh
```

Or directly: `rm -rf _datafiles/world/dogmud/shops/`. Players' personal
gold and inventories are untouched — only NPC shop state (gold drift,
current stock levels, last-restock round) is reset.

### Migrations

- **Recipe discipline shuffle.** `master-lockpicks` moved from
  jewelcrafting → blacksmithing; `reinforced-disarm-kit` moved from
  blacksmithing → jewelcrafting. Players who learned either recipe
  under the OLD discipline get their NEW-discipline skill bumped to
  the recipe's minimum (20 for master-lockpicks, 15 for
  reinforced-disarm-kit) so they don't lose craft access. One-shot,
  gated by misc-data key.

### Validators

- **`items.ValidateVendorCategories`** — boot-time check that every
  salable item carries a valid `vendor_categories` value. Cold boot
  panics on offending items; reload logs structured Error.

- **`crafting.ValidateRecipeIngredientTags`** — ensures every recipe
  ingredient resolves to an item carrying the recipe's discipline.
  Catches typos like `item_tag: lake-mintt` at boot.

## 2026-05-02 — Forager + Caravan Followup

Five fixes in the now-shipped forager + caravan stack, plus a caravan-cadence
tweak.

### Bug fixes
- **Whisper off the caravan rotation.** Room 507 (The Listening Post) is
  Whisper's quest-only spot in the locked, trapped, phantom-guarded section
  of Thornwall — never a standard merchant. Previously the caravan tried to
  restock her on every Thornwall pass. She's now removed from
  `thornwallVendorRooms`.
- **System NPCs spawn at boot.** Caravan master (room 4042) and the three
  foragers (Tova/4123, Halix/3040, Kessa/4197) now have `room.Prepare(false)`
  fired against their anchor rooms during the boot data-file load. Previously
  these mobs only spawned the first time a player walked into the room — and
  forager anchors are wilderness, so they could go offline indefinitely. The
  `/admin/economy/` dashboard's "(not active)" forager rows are gone after a
  clean boot.
- **Foragers no longer deadlock at sanctuary.** Stage 3.4's carry-ratio
  rest-extension would park a forager forever if vendors were saturated and
  her satchel never drained. Foragers now dump satchel surplus into a new
  per-sanctuary lockbox container on Recall arrival, so the satchel always
  empties between cycles. The carry-ratio gate is retained as a backstop for
  the lockbox-full case.
- **Kessa actually delivers to the caravan.** The previous mechanism required
  Kessa and the caravan to coincide at North Road 4038 in the same dwell
  window, which never happened reliably. New mechanism: Kessa drops her
  fernway-bucket items into a persistent **shipping crate** at 4038 and
  heads home; the caravan drains the crate into its wagon on its next
  pass. No timing dependency. The flag-based `caravan_load` mechanism is
  deleted entirely — real items now move through the wagon (Stage 3.4
  vendor-restock path).

### Content
- **Sanctuary lockboxes** at the three forager anchor rooms (4123 Stillwater
  Temple, 3040 Ironwind Steppe, 4197 Forager's Camp). Difficulty-10 lock,
  500-item capacity, fresh combination each forager cycle (the lock's
  `RotationSeed` bumps on every dump, invalidating any cached keyring
  entries). Players who pick the lockbox get the forager's surplus
  materials but must redo the picklock minigame each cycle.
- **Roadside shipping crate** at North Road 4038 (`crates/4038-fernway_shipment.yaml`).
  Visible to players as a noun, but every interaction (`get`, `look in`,
  `put`, `picklock`, `lock`) returns flavor text — only the caravan and
  Kessa modify it via state-machine code.

### Tuning
- **`CaravanDepotDwellRounds: 720 → 360`.** Halved. Foragers now run from
  boot and never deadlock, so they dominate day-to-day throughput regardless
  of caravan cadence. Halving the depot dwell roughly doubles caravan
  visibility in each town — event-style deliveries beat once-per-day realism
  here.
- **New config knob `ForagerLockboxCapacity` (default 500).** Caps the
  per-forager sanctuary lockbox; if a player goes a long time without
  picking a forager's lockbox open, the box can saturate and the forager
  reverts to rest-extension behavior until space opens up.

### Engine
- **`gamelock.Lock.RotationSeed`** added. `SetLocked()` bumps it. When >0,
  it's mixed into the `util.GetLockSequence` hash so a re-locked container
  produces a new combination — invalidating any cached keyring entry.
  Default 0 keeps every existing lock's combination unchanged.
- **New package `internal/sealedcrate/`.** Player-untouchable, room-bound,
  capacity-bounded delivery container. Persists at
  `_datafiles/world/dogmud/crates/<roomid>-<label>.yaml`. Mutated only by
  forager + caravan tick functions; all player commands short-circuit.
- **`Room.SealedCrate`** field + `Room.AttachSealedCrate` + boot loader at
  `main.go` end of `loadAllDataFiles`.

## 2026-05-01 — Mob Aliveness Roadmap (planning)

**Note:** Planning doc only — no engine, content, or config changes.

- **`MOB_ALIVENESS_ROADMAP.md`** added at project root. Long-term plan
  for making NPCs feel alive: persistent disposition memory, factions,
  citizenship/justice, NPC schedules, motivations/goals, equipment-
  awareness, bounty hunting, and mob/player command parity.
- 39 chunks across 6 phases — Substrate, Tactical fill-in, Routine
  layer, Strategic layer, Cross-cutting features, Audit & polish — with
  a progress tracker at the top. Living doc; status updates as chunks
  ship. Each chunk gets its own spec/plan when picked up.
- Five MEMORY-tracked items absorbed into the roadmap: peacefulquest →
  faction system, Companion Phase 5 (mutations), tactics-cast
  preemption gap, PvM/MvP/PvP/MvM parity gaps, Stillwater town-flavor
  pass.

## 2026-05-01 — Economy Health Dashboard

**Note:** New `/admin/economy/` web dashboard for monitoring NPC
supply chain health. Backend-only release — no in-game commands or
content changes. Player-facing change is one config bump (idle
timeout).

### Dashboard
- **`/admin/economy/`** — five score cards (Economy / Shops / Caravans
  / Foragers / last snapshot), per-discipline rollup of shops grouped
  by `craft_support:` tag (blacksmithing, alchemy, tailoring, cooking,
  jewelcrafting, enchanting, general), per-shop detail with stock bars
  colored by supply bucket, caravan + forager tables with cargo bars
  in pounds. Auto-refresh 30s/60s/2m. Manual "Snapshot Now" button for
  ad-hoc before/after comparisons.
- **All tables sort alphabetically** (discipline name, shop name,
  caravan name, forager name) for predictable row order.
- **Scores:** 0-100 colored red <40 / yellow 40-70 / green >70.
  Per-shop score weights item fills by `RestockQty`; per-discipline
  score is the mean of shops in that bucket; caravan/forager scores
  count Thornwall→Thornwall and Resting→Resting cycles across the
  last 168 hourly snapshots with a stuck-penalty if a state has been
  held >5000 rounds. Overall economy score is weighted 0.6/0.2/0.2
  (shops/caravans/foragers) with renormalization for components with
  insufficient history.
- **Hourly snapshot ticker** writes to
  `_datafiles/economy/snapshots/{unix_ts}.yaml` (gitignored runtime
  state). Auto-snapshots pruned past 30 days; manual snapshots never
  pruned.
- **Delta columns** at 1h / 6h / 1d / 3d / 1w show gold deltas per
  shop and per discipline against the closest historical snapshot
  within ±50% tolerance.
- **Boot prewarm** populates the shop cache eagerly: every persisted
  shop YAML loads on startup, AND every shop-bearing mob's spawn
  placement (from room `spawninfo` blocks) is pre-registered without
  spawning the actual mob. Result: dashboard shows the full set of
  shops + foragers at boot, not just ones in zones a player has
  visited. Inactive forager profiles render as `(not active)` rows
  so the dashboard always shows all 3 (Tova / Halix / Kessa).

### Schema additions
- **`craft_support:` field** on every shop-bearing mob YAML (22
  files). One-of-7 valid values: `blacksmithing`, `alchemy`,
  `tailoring`, `cooking`, `jewelcrafting`, `enchanting`, `general`.
  Source of truth for the dashboard's discipline rollup.
- **Startup validator** (`shops.ValidateShopMobTags`) panics if any
  shop-bearing mob is missing or has an invalid `craft_support:` tag.
  Server refuses to boot until every shop is categorized. On
  `/reload` the validator logs a structured Error with remediation
  hint instead of panicking, so the running server stays up while
  you fix the listed mob YAMLs.
- **Persisted shop YAMLs auto-migrate** from the mob template's
  `craft_support:` value on next boot — no manual edits to the 7
  existing runtime files in `_datafiles/world/dogmud/shops/`.
- **Cargo metrics in pounds** — caravan + forager `cargo_weight` /
  `cargo_capacity` use real carry weight (5000 lbs for the wagon).
  Forager cargo capture also walks ComponentItems + PotionItems for
  foragers that equip a component bag or bandolier (Halix's spear
  case). Wagons unchanged — they don't equip.

### Config knobs (Balance section)
- `EconomySnapshotIntervalHours` (default 1)
- `EconomySnapshotRetentionDays` (default 30)
- `EconomyScoreWeightShop / Caravan / Forager` (defaults 0.6 / 0.2 / 0.2)

### Player QoL
- **`MaxIdleSeconds` 1800 → 18000** (30 min → 5 hours). Players being
  kicked after 30 min of idle was friction for roleplay sessions.
  10x bump. AfkSeconds and ZombieSeconds unchanged — only the hard
  kick.

### Runbook
- See `docs/economy/dashboard-runbook.md` for what each card means,
  how snapshots work, troubleshooting, and the process for adding a
  new vendor discipline.

## 2026-04-30 (evening) — Stage 3.4 Hardening + Pricing Pass (dev only)

**Note:** Smoke-test fixes and late-day polish on the Stage 3.4 economy stack. Promotes to `master` with the rest of the economy stack.

### Forager fixes
- **Halix anchor moved** from Thornwall Temple Interior (468) to Sheltered Ridge Alcove (3040) where Hermit Kael also camps. The original anchor put a Steppe forager in city center with forage range one zone away — round-trip walks blew through state-machine timeouts. The Steppe-side anchor matches Tova's and Kessa's pattern (anchor near forage range; walk into town only to deliver).
- **Forager Vella renamed to Tova** (mob 371, Stillwater Marsh). Disambiguates `look vella` from the long-running Mistress Vella Thorne (mob 355, Stillwater town).
- **Forager state machine no longer re-issues `fold-recall`** while already casting — was resetting cast progress every idle tick.

### Caravan hardening
- **Auto-reset watchdog at the top of every caravan tick.** If the caravan has been stuck in a single state longer than 5× the configured dwell (floor 300 rounds), state resets to `ThornwallDwell` with a `mudlog.Warn` entry. Recovers from orphaned-state corruption after restarts or unusual party deaths without admin intervention.
- **New admin command `caravan reset [<instanceId>]`** — manual reset for one caravan leader (numeric arg) or every caravan leader (no arg).
- **Party-aware hostile check** stops the caravan from abandoning members. Previously the leader's `hostilesInRoom` only checked the leader's room — a follower fighting alone in a different room got left behind. The new `partyHostilesNearby` walks every party member's room.
- **Shop persistence after caravan + forager visits.** Stock changes now persist to disk inside `VisitVendorsInRoom` (was in-memory only — a panic lost an in-flight cycle's deliveries).
- **Wagon equipment slots suppressed.** New `hide_equipment_slots: true` flag on the Mob struct hides the empty Equipment block in `look mob` for entities like the wagon that don't wear gear.
- **Boot panic fix:** wagon name shortened to match its YAML filename per the engine's `ConvertForFilename(name)` convention.

### Pricing + accessibility
- **Pricing pass on 26 mat YAMLs (Approach B)** — rarity-tier-aligned base values. The dynamic shop multiplier already does most rarity work via scarcity (0.25×–5.0× swing); base values now sit at band midpoints rather than encoding rarity twice. Bands: tier-50 = 1–3g (commodities), tier-40 = 5–25g (standard), tier-30 = 25–75g (regional), tier-20 = 80–500g (uncommon). Biggest corrections: Hive Fragment 500→25g (was tier-20-priced but tier-40-tagged), chrysalis_shard 6→80g, gold_wire 8→80g, mutation_catalyst 10→100g, ironbark_shaving 4→25g, raw_gem 5→25g. Stillwater pearl + Chrysalis Core unchanged at 400/500.
- **Starting player gold bumped 25 → 250.** With the new mat prices, a fresh character couldn't afford even one mid-tier craft attempt; 250g lets them try.

### Other small fixes
- **Companion spawn stamina:** previous spawn path set Health and Conviction to max but never set Stamina, so companions spawned at 0 SP and were immediately stamina-broken.
- **Steal gate ordering:** `skullduggery.steal` skill-rank check moved AFTER target validation. Stealing from a `player_attack_immune` mob now surfaces the immune rebuff first instead of the misleading "not advanced enough" rebuff.
- **Mob.Cast diagnostics:** surfaces `InitiateCast`'s silent early-exit reasons (AlreadyCasting / OnCooldown / InvalidSpell / NoTarget) at debug level. Caught by smoke test as a tactics-cast preemption gap (logged as followup).
- **Follow auto-timer removed.** The 10-min auto-expiry in `modules/follow` dropped follow with no in-fiction reason. Teleport drops, death drops, and explicit `follow stop` still apply.

### Developer docs
- `internal/items/context.md` gains three new sections (Rarity Tiers, Pricing Bands, Supply Pipeline) so the items package's developer doc reflects the post-3.4 economy.

## 2026-04-30 — Stage 3.4: Real Item Transfer (dev only)

**Note:** Final stage of the caravan/economy effort. Once this lands
on `development`, the entire economy stack (Stages 3.0b through 3.4)
promotes to `master` as a coherent update.

- The caravan now physically hauls items: a new wagon mob (374) with
  ~5000 carry capacity rides with the caravan party. `look wagon`
  shows the actual cargo. Two draft horses (Hob 375, Bran 376) pull
  it. All three are player_attack_immune.
- Wagon dies if the caravan is wiped at the bandit camp; cargo
  distributes to bandit inventories (round-robin, capped per bandit's
  carry capacity), with leftovers as wreckage corpse loot. Players
  who kill the bandits afterward get the cargo. Wagon corpse renders
  as "splintered wagon wreckage" with custom description.
- Vendor stock caps now derive from item `rarity_tier` × shopkeeper
  `stock_multiplier` (default 1.0). 51 mat YAMLs got rarity_tier set:
  15 tier-50 (common), 17 tier-40 (standard), 14 tier-30 (regional),
  5 tier-20 (uncommon — pearl, gold wire, chrysalis core/shard/
  catalyst). Tier 10 reserved for future ultra-rare content.
  Future big-city shops can set stock_multiplier > 1.0 for
  proportionally larger stock.
- Foragers now physically deliver items from their satchels to vendor
  inventories (no more abstract RestockBuckets). Items that don't fit
  stay in the satchel for next vendor / next cycle.
- New forager rest extension: when carry > 50% on return home,
  forager stays at sanctuary instead of cycling back out. Prevents
  futile loops in saturated economies — foragers wait at sanctuary
  until players consume from vendors and re-open delivery space.
- Caravan vendor stops are now BIDIRECTIONAL — caravan delivers
  items it brought AND picks up items the local vendors produce in
  abundance, hauling them across town. Pickup is gated by `Current
  >= MaxStock/2` so the caravan doesn't extract from a struggling
  vendor. Pays off the "wholesalers seeking arbitrage between
  regions" worldbuilding from the Stage 2 caravan.
- Chrysalis Core (40010) re-sourced: removed from Aberrant Chrysalis
  in Sanctum Basin tutorial. Now drops 10% from stone beetle queen
  (228) and 5% from windscour wyrm (229) in Ironwind Steppe.
- 6 new mob override fields: carry_capacity, health_max, stamina_max,
  corpse_name, corpse_description, stock_multiplier.
- New btree action `distribute_cargo_to_hostiles` for the wagon's
  death handler.
- New config knob `ForagerRestCarryThreshold` (default 0.5) for the
  rest extension.
- ItemSpec gains `rarity_tier` field. Mob struct gains 6 spawn-time
  override fields. Corpse rendering honors mob's CorpseName +
  CorpseDescription overrides.

## 2026-04-30 — Stage 3.1: Forager NPCs (dev only)

**Note:** Dev-only landing. The full economy stack ships to prod (`master`)
as a coherent update once Stage 3.4 lands.

- Three new forager NPCs feed the supply pipeline that 3.0b wired up:
  - **Vella, the Marsh Forager** (mob 371) anchored to Stillwater
    Temple Interior (4123). Wanders Stillwater Marsh (rooms
    4177-4196), engages prey wildlife (marsh rats, dragonfly
    swarms), salvages corpses, delivers Stillwater + base + overlap
    mats to the 8 Stillwater vendors directly.
  - **Halix, the Steppe Forager** (mob 243) anchored to Thornwall
    Temple Interior (468). Walks the safe northern half of Ironwind
    Steppe, delivers base + overlap mats to the 9 Thornwall vendors.
    Statpool 225 (Ironwind is more dangerous than the marsh).
  - **Kessa, the Fernway Forager** (mob 366) anchored to a new
    Forager's Camp (room 4197, attached west of 4170 Tangled
    Bracken). Walks up to North Road 4038 to meet the caravan; the
    caravan distributes Fernway mats to both towns symmetrically.
- All three are `player_attack_immune: true` (rebuff like
  shopkeepers). They engage prey wildlife on a per-forager
  whitelist, drink a healing salve at HP < 75%, and cast fold-recall
  at HP < 50%. Each carries a thematic 1H weapon (gaff hook,
  hunting spear, hand axe) and a leather bandolier with healing
  salves.
- New behavior tree primitive `forager_step` drives the per-forager
  state machine (resting → traveling → foraging → delivering →
  recalling → loop). Three new conditions support it:
  `mob_can_safely_engage`, `mob_inventory_at_threshold`,
  `mob_hp_below_recall_threshold`.
- New `internal/economy` package mirrors the 3.0b mat-audit-matrix
  as a Go map. New `RestockBuckets([]string)` shop method gates
  vendor refills by supply bucket. Foragers and the caravan both
  use it; only slots whose item-id matches a carried bucket get
  topped up.
- **Caravan changes:**
  - Cycle slowed from ~900 to ~1620 rounds (~2 game days) by
    bumping `CaravanDepotDwellRounds` from 360 to 720. Foragers
    are now the day-to-day reliable supply; the caravan feels
    like a delivery-day event.
  - Two new substates inside each transit leg
    (`outbound_fernway_pickup`, `inbound_fernway_pickup`): the
    caravan dwells briefly at North Road 4038, detects the Fernway
    forager, and acquires the `fernway` bucket flag.
  - `caravan_load` MobState tracks which buckets the caravan
    currently carries. `VisitVendorsInRoom` consumes it, so a
    Stillwater-only caravan run won't restock Fernway slots.
- New room mutator `sanctuary` standardizes the "high-regen room"
  mechanic. Replaces the hardcoded `roomRegenMultiplier` switch in
  the auto-heal hook. `MutatorSpec` gains a `regenmultiplier float64`
  field; multipliers stack multiplicatively.
- Sanctuary mutator wired on:
  - Thornwall Temple Interior (468) — preserves prior 5x regen
  - Sanctum Basin tutorial zone (rooms 101-120) — preserves prior
    5x regen
  - Stillwater Temple of Stillwater (4123) — gains 5x regen for
    the first time, supports Vella's recall destination
  - Forager's Camp (4197) — gains 5x regen, becomes a known safe
    rest stop in Fernway South
- Three new low-tier 1H weapons: marsh gaff hook (10033), steppe
  hunting spear (10034), Fernway handaxe (10035).
- Six new balance config knobs gate forager behaviour:
  `FernwayPickupDwellRounds` (6), `ForagerForageDwellRounds` (8),
  `ForagerCarryThresholdPct` (0.75), `ForagerHPRecallThresholdPct`
  (0.50), `ForagerHealPotionThresholdPct` (0.75),
  `ForagerWaitTimeoutRounds` (150).
- The temple-regen hint generalizes to reference the sanctuary
  class — temples + camps + tutorial all read as one mechanic.
- `ForageCore` (Task 6 originally) consolidated to `internal/forager`
  package so both the player Forage command and the NPC forager
  routine share one yield-table source of truth.

## 2026-04-28 — Stage 3.0a: Stillwater Marsh Zone (dev only)

**Note:** Dev-only landing. The full economy stack ships to prod (`master`)
as a coherent update once Stage 3.4 lands.

- New 20-room wetland zone west of Stillwater, themed as marsh
  giving way to upland steppe at the southern terminus. Connects
  from Mill Creek Footbridge (4133) via a new west exit; terminates
  at Far Bog Heart (4195, biome: plains) with a one-way view of
  the Dustwalk beyond.
- Five new wildlife mobs (366-370): river otter, marsh rat,
  dragonfly swarm, snapping turtle, bog adder. **Only the bog
  adder is hostile to players** AND it `hates: [rodent]` — it
  hunts the marsh-rats in adjacent rooms (mirror of 3.0c's
  wolf-hates-boar dynamic, but combined with the only-hostile-to-
  player role into one mob).
- The river otter is the **first non-badger consumer of the
  mustelid species** (24) added in Stage 3.0c — validates the
  species investment.
- All 6 existing Stillwater forage mats (lake-iron, marsh willow
  bark, lake mint, freshwater clam, skitter-shrimp shell,
  Stillwater black pearl) get fresh territory to spawn in. No
  new mats added.
- Stage 3.0a is the territory groundwork for Stage 3.1 forager
  NPCs — the marsh is now big enough for a Stillwater-anchored
  forager to wander, gather, and recall to depot when injured.
- Coord map gains 48 Stillwater catch-up rows (the doc was
  missing all of Stillwater) plus 20 new Stillwater Marsh rows.

## 2026-04-28 — Stage 3.0c: Fernway South Zone (dev only)

**Note:** Dev-only landing. The full economy stack ships to prod (`master`)
as a coherent update once Stage 3.4 lands.

- New 20-room zone south of the existing Fernway, themed as deep
  forest tapering to the steppe edge. Connects from Fox Den (4156)
  via a new south exit; terminates at Steppe Edge (4175, biome:
  plains) with a one-way view of the Dustwalk beyond.
- New mustelid species (24) — fills a real gap in the species set
  (we had rodent and canine but nothing for badgers, weasels,
  otters). First consumer is the forest badger; future zones with
  otters or weasels reuse immediately.
- Six new wildlife mobs (360-365): wild hare, roe deer, honey bees,
  feral boar, timber wolf, forest badger. Only the badger is
  hostile to players — the rest are atmosphere or forage support.
  Wolf is `hostile: false` but `hates: [boar]` — emergent
  intra-zone hunt dynamic where the wolf may engage boars without
  threatening the player.
- The 6 existing Fernway forage mats (oak bark, shadowcap mushroom,
  wild hare meat, beeswax, blood-moss, pine pitch from 3.0b) gain
  fresh territory to spawn in. No new mats added.
- Stage 3.0c is the territory groundwork for Stage 3.1 forager
  NPCs — the forest is now big enough for a Fernway-based forager
  to wander, gather, and recall to depot when injured.

## 2026-04-28 — Stage 3.0d: NPC Fold-Recall (dev only)

**Note:** Dev-only landing. The full economy stack ships to prod (`master`)
as a coherent update once Stage 3.4 lands.

- `fold-anchor` and `fold-recall` resolvers now accept `actions.Actor`
  rather than `*users.UserRecord`. Mobs can cast both spells via the
  existing tactics dispatcher and the new Go-hook switch in
  `resolveMobSpell`. Player behavior is unchanged.
- New mob YAML field `fold_anchor_room: <roomId>` pre-stamps a mob's
  fold-recall anchor at spawn. The runtime is then identical to a
  player who already cast `fold-anchor`.
- Old Edrin (mob 275) gets `fold-recall` as a panic spell at
  `health_below:30` priority above his existing flee — he recalls to
  the cluttered back room (4037) when injured. Useful smoke-test rig
  for the new pipeline.
- Caravan crew Ketil/Marta/Lars (mobs 357-359) get the same treatment
  with anchor at the Thornwall Market Square depot (465). Wipe
  insurance for the bandit camp ambush — if their HP drops they
  recall instead of dying, keeping the restock service running.
- Stage 3.0d does NOT add forager NPCs or logistic recall triggers
  (e.g., `inventory_full → cast fold-recall`). Those are Stage 3.1's
  job. Caravan recall is individual, not group-aware: each crew
  member recalls on their own panic threshold.

## 2026-04-28 — Stage 3.0e: Corpse Salvage (dev only)

**Note:** Dev-only landing. The full economy stack ships to prod (`master`)
as a coherent update once Stage 3.4 lands.

- `salvage <corpse>` now works on room-resident corpses, not just
  inventory items. Animal-group mobs yield leather strip + sinew;
  humanoid-group mobs yield cloth strip + leather strip. Each material
  rolls independently against the salvage skill curve. Salvage kit
  required (sold by Fence Dealer Siv, 1g).
- The corpse is consumed on completion (mirrors tagged-item salvage
  behavior — the activity has cost regardless of roll outcome). If the
  activity is interrupted (combat, movement) the corpse stays untouched.
- Added **sinew** (40068), a tough animal-tendon mat sourced from
  corpse salvage on animals. Wired into 2 existing recipes: tailoring's
  Artisan's Satchel (heavy-duty seam binding) and blacksmithing's
  Lake-Iron Hook-Spear (haft lashing).
- 40002 leather strip and 40007 cloth strip reclassified in the audit
  matrix from "Defer to 3.0e" → "Mid-tier overlap (corpse-salvage
  sourced)". Source pipeline now decided. Vendor inventories continue
  to NOT stock these mats — corpse salvage is the v1 source.

## 2026-04-28 — Stage 3.0b: Material Region Split (dev only)

**Note:** This is a dev-only landing. The full economy stack (Stages
3.0b through 3.4) sits unmerged on the `development` branch and ships
to prod (`master`) as a coherent update once Stage 3.4 lands.

- Added 6 new Fernway forest materials: oak bark (40062), shadowcap
  mushroom (40063), wild hare meat (40064), beeswax (40065), blood-moss
  (40066), pine pitch (40067). Each consumed in 1-2 mid/high-tier
  recipes spanning at least 2 craft schools, giving forager-gathered
  Fernway mats real demand once Stage 3.1 ships. (Beeswax tailoring
  recipe wiring deferred to Stage 3.0e corpse salvage.)
- New audit matrix at `docs/economy/mat-audit-matrix.md` classifies
  all 67 raw materials into regional supply buckets (Stillwater,
  Thornwall, Fernway, base, mid-tier overlap, deferred-to-3.0e,
  quest/specialty). This is the durable artifact that subsequent
  stages (foragers, corpse salvage, real item transfer) consume.
- Reshaped vendor inventories across the 17 caravan-served vendors
  into mirrored same-craft pairs. Same-craft Stillwater + Thornwall
  vendors now stock the same mat slot lists, with regional pricing
  asymmetry reflecting the caravan markup (e.g., lake mint 10g at
  Stillwater Apothecary Ilsa, 15g at Thornwall Apothecary Voss).
  Cloth/leather/cord/sinew slots dropped pending Stage 3.0e (corpse
  salvage); the audit matrix flags them for 3.0e to wire properly.
- ~12 mid/high-tier recipes updated to wire demand for the new
  Fernway mats. No new recipes invented; existing recipe corpus
  expanded with one new ingredient slot each.

## 2026-04-27 — Stage 2: Thornwall ↔ Stillwater Caravan System

- Added the **Thornwall ↔ Stillwater caravan**: a three-NPC delivery
  crew (Ketil, Marta, Lars) that runs a continuous loop visiting every
  vendor in both towns and triggering restock on arrival. Cycle takes
  roughly **one in-game day** (~1 hour real time). The caravan rests at
  the Thornwall Market Square depot, departs for Stillwater, visits
  each Stillwater vendor in order, rests at Stillwater's North Square,
  returns to Thornwall, visits each Thornwall vendor, then loops.
- Vendor mobs in caravan-served zones (Stillwater, Thornwall City) **no
  longer auto-restock** on a per-mob timer — they restock only when the
  caravan visits. Vendors in non-served zones (Watchers Crossing,
  Sanctum Basin, etc.) keep the legacy auto-restock unchanged. Both the
  non-crafter merchant tick and the crafter material tick respect the
  served-zone gate.
- The caravan crew can be examined and talked to but **cannot be
  attacked by players** — same rebuff as a shopkeeper. Wired into
  attack/bash/grapple/kick/shoot/taunt/throw/trip and steal commands
  via a new `Mob.PlayerAttackImmune` flag. Caravan crew will fight
  bandits along the road and have been statted to win.
- **Bandit pack at the North Road camp** (lookout, fighter, caster,
  Soren) detuned by ~25–30% across the board so the road is challenging
  but passable for solo and small-group players. The pack also picks
  up `hates: caravan` so they engage the caravan when it passes through
  4052 — every cycle the brawl plays out, the bandits respawn for the
  next pass.
- **New `caravan_step` btree action** drives the cycle (`internal/caravan`
  package owns route data + state machine; `actions_caravan.go` wires
  it into the behavior tree).
- **New config knobs** (`Balance.CaravanServedZones`,
  `Balance.CaravanDepotDwellRounds`) so cadence and zone coverage are
  tunable live.
- **`lookfortrouble` mob command extended** to scan for hostile mobs by
  group hate (in addition to the existing player + species-hate scans).
  Bandits with `hates: [caravan]` aggro on caravan-group mobs in their
  room.

## 2026-04-25 (late evening) — Stillwater Zone + Two Quests + Town Flavor + Engine Polish

### New Zone — Stillwater (Zone 2.2)

- **47 new rooms** opening north of Ashwick via a 10-room interlude
  (the Fernway road). Town spine: gate, lakefront square, Pike &
  Lantern inn, Brindle's smithy, constabulary, north square. Lake
  quarter: docks, Crab-Trap Beach, the Reedy Foreshore, boat pier,
  cave mouth, and a 4-room cave dungeon ending at the Hollow Sump.
  West quarter: cooper's lane, healer's cottage, Ulla's parlor +
  her late husband's untouched workshop, cemetery, sluice pond,
  watermill, tailor's cottage, travelers' camp, the old chapel
  ruin, the wardstone circle, and a boat-builder's yard.
- **22 named NPCs.** Innkeeper Sigrid, weaver Edda, smith Brindle,
  apothecary Ilsa, pearl-carver Kess, storekeeper Wulf, fishmonger
  Tov Brann, dock master Arn, constable Drunn, temple priest Seren,
  miller Bram, old fisherman Hodder, old cottager Gyda, Ulla, the
  child Pip, the caravan crew (Ketil + Marta + Lars), and assorted
  others. Each carries dialogue with cross-references to other
  townsfolk; gossipers (Hodder, Gyda, the barmaid Neva) broadcast
  world-event news on the engine's gossip system.
- **All seven crafting stations on-site:** forge (Brindle's smithy),
  alchemy bench (healer's cottage), loom (tailor's), cooking fire
  (Pike & Lantern + bakehouse), jeweler bench (pearl-carver's
  garret), enchanting circle (wardstone), watermill grain.
- **Sethome anchor:** `set home stillwater` respawns at the Temple
  of Stillwater (room 4123).

### Two New Quests

- **Quest 19 — The Lake-Caves Bounty** (combat / bounty). Constable
  Drunn posts an escalating bounty on the cave creatures spilling
  into the shallows. Five steps with multiple completion paths:
  partial reward (150g) for clearing the shrimp + drowned hunters,
  full reward (500g) for bringing back a leviathan tooth from the
  sump dweller boss. Both Drunn and dock master Arn will accept
  the tooth. Dialogue acknowledges your choice.
- **Quest 20 — Ulla's Silence** (lore / investigation). Ulla
  finally asks someone to look through her late husband Elgar's
  things in the workshop above her parlor. The trail leads through
  six spiral-marked sites across town and the western ruins — a
  pre-Chrysalis breadcrumb that Elgar was researching when he went
  into the deep. Smith Brindle was supposed to descend with him
  and didn't, and has been finishing the spear Elgar ordered ever
  since. The kingfisher Vella buried at the cemetery is for
  whoever knows enough to look. Eleven steps, single zone, with a
  flag-tracked ending choice (whole truth vs partial). Players
  who completed Quest 19 with the full path receive an extra
  acknowledgment from Ulla.

### Crafting & Items

- **Forage extension.** New `water` biome added to the foraging
  system; swamp + water yields extended with five new materials:
  cattail-down (40055), marsh-willow bark (40056), lake mint
  (40057), freshwater clams (40058), lake-iron nodules (40059).
- **Four new craftable recipes:** Lake-Iron Hook-Spear
  (blacksmithing), Lake-Tonic of Steady Hand (alchemy → buff 82
  Steady Hand), Cattail-Down Cloak (tailoring), Stillwater Lake
  Chowder (cooking). Plus three quest-related craftables:
  Hunter-Eel Scale Vest (skullduggery affix), Stillwater Pearl
  Pendant, and the Drowned-Veil enchantment (back-slot, conviction
  reservoir).
- **New cave drops:** skitter-shrimp shell, drowned-hunter hide,
  Stillwater black pearl (boss-drop, 15% chance), leviathan tooth
  trophy (boss-drop, 100% chance — the proof for the bounty).

### Engine & Balance

- **Vitality progression rebalanced.** `StatProgressionMultipliers.
  vitality` bumped from 1.0 to 4.0. Vitality has no high-frequency
  caller (no skill primaries it), so its actual call count was
  ~4-5x lower than other 1.0-multiplier stats — players who
  weren't tank-styled (taking constant damage to trigger the
  regen-progression curve) saw vitality lag behind every other
  stat. The 4x multiplier brings effective progression rate in line.
- **Per-item drop chance.** New `Item.DropChance` field plus
  `ShouldDrop()` helper. Mob suicide refactored so equipped and
  carried items use the same drop-gating helper. Lets boss
  signature drops (Stillwater black pearl) ride a 15% roll
  instead of always dropping.
- **Skill-affix progression patch.** `Character.GetSkillLevel()`
  now includes StatMod contribution — fixes the orphaned skill-
  affix path so item statmods like `skullduggery: +7` actually
  count toward the player's effective skill level. Volcanic plate
  and similar instance-loot skill bonuses now work as intended.
- **Mapper cache reload.** New `mapcache` argument to admin
  `reload` command flushes the per-zone mapper cache without a
  server restart — useful after editing room mapsymbol/maplegend
  fields.
- **Quest engine SOP hardening** (sketch-quest skill). New
  required gates: player-POV walkthrough per step, trigger-
  mechanic ranking table (★★★★ ask-quest down to ☆ unguessable
  magic words), thousand-mudder test, narrator-overreach guard,
  and the `consume_item` requirement on every quest-engine
  item_give trigger to suppress give.go's behavior-tree
  fallthrough (which was firing the noncombat archetype's
  "declines politely" emote AFTER quest acceptance).

### Story / World

- **"What the Moons Keep" — V3 polish pass.** The novel went
  through a multi-round adversarial review pass: Section 1-3
  critical/HIGH severity fixes, Round 2 voice consistency fixes,
  Round 3 verbal-tic sweep, V3 aggregate review, V3 polish
  pre-DE pass. ~270 lines added, ~300 lines removed across the
  full ~735KB manuscript.
- **Stillwater carries a quiet unsolved mystery.** The pre-
  Chrysalis spiral motif appears at five sites the player can
  find, plus a sixth in Elgar's workshop. The Voss family quest
  reveals what Elgar was researching, but not the deeper question
  of WHAT the symbol meant or WHO carved them. Sealed for future
  content.

## 2026-04-25 — Player Rename + Account Delete + Name Collision Prevention

### Gameplay

- **Players can now rename their character.** Use `rename <newname>` to
  request a new name. Rename is cooldown-gated (default 7 days, configurable
  via `Balance.CharacterRenameCooldownHours`). You'll see a yes/no confirmation
  (default no) before the change takes effect.
- **Players can permanently delete their character and free the username.**
  Use `deletecharacter` for a two-stage confirmation: first yes/no (default no),
  then type your exact character name to confirm. The deletion is immediate
  and irreversible — your user file is removed and the name becomes available
  for a new character.
- **Companion naming now correctly prevents mob-template collisions.**
  When naming a companion or pet, the system now checks that the name doesn't
  match any mob template in the world — previously this check was missing,
  allowing companions to shadow core NPCs or monsters.

### Engine & Balance

- **Centralized name validation.** All player, companion, character, and pet
  name checks now flow through `users.ValidateActorName()`, ensuring consistent
  rules across the game.
- **Boot-time name collision audit.** On server startup, if any mob template
  name matches an existing player character, the server logs a warning. This
  helps catch and prevent collisions in production without blocking startup.
- **Admin command rename → renameitem.** The admin `rename` command for items
  moved to `renameitem` to free up the `rename` verb for player use.

## 2026-04-24 (late night) — World Mob Audit Complete + Engine Polish

### Gameplay

- **Every zone now uses the behavior archetype system.** North Road,
  Thornwall City, Marches Spur Road, Ashwick, Watchers Crossing,
  Thornwall Outskirts, Dustwalk Road, and the Labyrinth of Low Tunnels
  joined Sanctum Basin and Ironwind Steppe in the migration. Mobs in
  these zones now react consistently — fighters pile on, lookouts
  call for help, leaders rally their packs, shopkeepers and questgivers
  decline politely instead of fighting back.
- **Pack reactions across the world.** New routines connect mobs that
  belong together: bandit packs on Marches Spur Road, the smuggler
  ring beneath Thornwall City, and the chrysalis-touched mobs in the
  lower district. Hit one and the rest hear it.
- **Thornwall City has its own ambusher.** The chrysalis skulker
  joins the cave's pale lurker and blind stalker as hit-and-fade
  predators — strike from hidden, flee on hurt, slip into shadow,
  strike again.
- **Wilderness now has prey.** Hares, grouse, sparrows, squirrels,
  toads, mice, chickens, and similar small wildlife flee instead of
  fighting. They're still attackable for food and reagents — they
  just don't stand and die anymore.
- **Sylara of the steppe now speaks naturally.** Her dialogue was
  written with third-person stage directions ("Sylara inclines her
  head...") that the engine spoke aloud. Rewritten to first-person
  speech with stage directions moved into the bracketed narrator
  hints where they belong.

### Fixes

- **Hidden-tag no longer lingers mid-combat.** Three fixes layered:
  (1) `CancelCombatBuffs` now strips permabuff entries with the
  cancel-on-combat flag — previously the active buff was expired but
  Validate re-applied it from the permabuff list. (2) The `camo-skin`
  mutation switched from granting a permanent `hidden` flag to a
  proper `stealth_bonus` (matches `chameleon-skin`'s pattern) —
  mutations no longer leak the hidden tag into combat text.
  (3) The buff system suppresses start text when refreshing an
  already-active buff, so ambusher idle ticks don't spam "{mob}
  disappears into the shadows" every round.
- **Surprise strikes now show their dedicated text.** The btree's
  `actAttack` was always setting `DefaultAttack` aggro — even when
  the attacking mob was hidden. Mobs now properly promote to
  `SurpriseAttack` when striking from hidden, triggering the
  `*[SURPRISE ATTACK]*` prefix and the backstab crit bonus that
  ambushers were supposed to get all along.
- **Ambushers attack proactively when a player is in their room.**
  Previous design only fired on `player_enter`; if a player came
  back to a room where an ambusher had re-hid, the ambusher just
  sat there. Now they fire surprise strikes whenever they find
  themselves idle, hidden, and with a player present.

### Behind the scenes

- Dead startland and tutorial zones removed (players couldn't reach
  them; default `StartRoom: 113` lives in Sanctum Basin). Mob IDs
  1–5, 57, 58 freed for reuse.
- Effective archetype coverage: 100% of stock-combat mobs across
  every zone. The handful of skips (Old Edrin, Olen, Phantom, Sable,
  Pell, Dal, loot goblin) all have custom per-mob behavior trees
  that override archetype anyway.

## 2026-04-24 (late evening) — Ironwind Steppe Audit + Boss Behaviors

### Gameplay

- **Cave stalkers now ambush from the dark.** Pale lurkers and blind
  stalkers spawn hidden, open with a surprise strike when a player
  enters their room, then flee the moment they take damage and
  re-hide in an adjacent room. Maximum-nuisance hit-and-fade cycle.
- **Stone Beetle Queen calls her swarm.** Boss behavior: when wounded
  or when one of her brood is hurt, she calls for help — pulling
  cave beetles from adjacent rooms. Vitality bumped to match her
  tank role.
- **Windscour Wyrm goes two-phase.** Above 50% HP the wyrm fights
  its slow, devastating baseline rotation. Below 50% HP it rages —
  tail-sweep knockdown rotations on every round. Vitality bumped to
  support the pacing.
- **Prey animals flee when hit.** Hares, grouse, lizards, squirrels,
  toads, moths, tumble beetles, and dry creek crayfish now retreat
  to an adjacent room when attacked instead of standing and dying.
  They remain attackable for hunting.

### Behind the scenes

- Two new behavior archetypes: `ambusher` and `prey`.
- Custom per-mob btrees for the Stone Beetle Queen (228) and
  Windscour Wyrm (229).
- Ironwind Steppe now has 43/43 archetype coverage.
- No engine changes — all behaviors reuse existing primitives.

## 2026-04-24 (evening) — Sanctum Basin Mob Audit + Tutorial Content

### Gameplay

- **Sanctum Basin NPCs now offer tutorial guidance for newer gameplay
  systems.** Each of the nine non-combat NPCs covers a curated set of
  topics through their dialogue: ask Korvath about salvage or
  enchanting, ask Yenna about potion aging or the bandolier, ask Saris
  about spell discovery or manifestation, ask the Combat Trainer about
  rally/warcry or companions, ask Fen about tracking or packs, ask the
  Warden about respawn grace or aggro, ask the Scholar about mutations,
  ask the Chrysalis Priest about the Awakening, ask Merchant Adela about
  bartering or encumbrance.
- **Non-combatants now react when you try to attack them.** Trying to
  attack (or target with a harmful spell) an NPC who cannot be attacked
  now triggers an in-character emote from that NPC — a raised eyebrow
  from a questgiver, a step back from a shopkeeper. Rate-limited to one
  reaction per NPC per round so companion and party auto-assist cannot
  spam it.

### Behind the scenes

- Four new behavior archetypes: `noncombat_questgiver`,
  `noncombat_shopkeeper`, `noncombat_passive`, `combat_passive`. Every
  Sanctum Basin mob is now tagged with a `behavior_archetype` value.
  This is the first zone in a larger migration to the archetype system.
- New btree event `player_attack_rejected` fired from attack.go and
  from HarmSingle spell rejection in cast.go.
- All tutorial content is delivered via dialogue YAML `patterns`, which
  is deterministic and prod-safe (no LLM dependency).

## 2026-04-24 — Discovery Rate Stat Offset

### Gameplay

- **Spell and recipe discovery now scales with Perception + skill.**
  The decay that slows discovery as you learn more spells/recipes
  is now partially offset by your Perception stat and the relevant
  skill (Spellcasting for traditional spells, Manifestation for
  manifestation-school spells, or the specific crafting skill for
  each recipe). A newbie discovers at the current rate; a seasoned
  character with invested Per + skill discovers roughly 1.8× faster
  at 20 known — closing the late-game discovery drought without
  flooding new characters with learn-messages.
- **Offset mechanic:** Per contribution reaches 1.0 at Per=300,
  skill contribution reaches 1.0 at rank 100, combined via
  `1 - (1 - per)(1 - skill)` and capped at 0.8 (effective decay
  floor = 20% of base). Either Per or skill alone gives a partial
  benefit; the combination unlocks the full cap.
- **Mobs benefit too.** Caster mobs with high Per + Spellcasting
  will expand their spell repertoire faster than before — a
  battle-hardened mob learning from repeated casts.

### Config

- New `Balance` knobs: `DiscoveryPerceptionScale` (default 200),
  `DiscoverySkillScale` (default 100), `DiscoveryMaxDecayOffset`
  (default 0.8). Set `DiscoveryMaxDecayOffset: 0` to disable the
  offset mechanic entirely and revert to the prior flat-chance
  formula.

## 2026-04-22 (evening) — Pack Tactics Revamp + QOL Batch

### Gameplay

- **Priests and unrelated civilians no longer aggro you after fighting
  bandits.** The old group-hostility system flagged every mob sharing
  any group tag (including taxonomic ones like `humanoid`) as hostile
  when you hurt a bandit. Bandits and temple priests both have
  `humanoid`, so attacking bandits made Olen the priest swing at you
  on sight. Replaced with a routine-scoped pack-reaction system:
  packmates now have to share a specific `routine` string
  (`bandit_camp_guard`, `wolf_pack_ironwind`, etc.) to react to each
  other being attacked. Priests, merchants, guards, and wildlife
  unrelated to your fight stay peaceful.
- **Packs coordinate via behavior trees now.** A bandit fighter,
  caster, lookout, and leader in the same camp respond to one of
  them being attacked the way their role suggests. Fighters pile in.
  Casters shield the tank, then heal the most-wounded packmate, then
  engage. Leaders open with rally + warcry self-buffs, then engage.
  Lookouts yell for help, then engage.
- **Pack cries carry to adjacent rooms.** Mobs in neighboring rooms
  whose routine matches the caller's now move toward the commotion.
  Previously each room's mobs stayed oblivious to a fight next door.
- **Charmed wild creatures no longer snitch on their pack.** A
  charmed mob counts as your companion, not a packmate, so the
  pack doesn't react when you fight its former brothers.

### Fixes

- **`lookfortrouble` now respects the respawn grace buff.** Mobs
  scanning for targets when you arrive in a new room will skip a
  grace-protected player entirely instead of picking you as the
  "best" target and attacking through the grace check in the combat
  pipeline. Closes the Duard prod repro where mobs started on a
  respawning player inside the 3-round grace window.
- **Thornwall — Rift Chamber no longer overlaps Records Office.**
  The Rift Chamber was geographically beneath the Temple District
  but was authored with east-exit adjacency to the Records Office,
  putting both rooms at the same coordinate on the mapper. Rift
  Chamber is now reached by `down` from the Temple District.
- **North Road — Bandit Camp no longer overlaps the Inn's common
  room.** The Camp Approach intermediate room had been bent south
  to dodge one overlap and ended up dropped on top of another.
  Removed the Approach entirely; the bandit camp now hangs off the
  main road at a single exit.

### Quality of Life

- **`craft` listing shows the enchant target slot.** Enchanting
  recipes now print `(targets: weapon)`, `(targets: body armor)`,
  etc. so you know which slot an enchantment will land on before
  you spend materials.
- **Companion roster shows mutations.** `companions` now lists each
  mutation your companion has acquired underneath its name, stats,
  and status line. `companions <name>` shows the full set in the
  detail view.
- **Progression dashboard shows exact rank and grandmaster tier.**
  The player overview on the skill progression web page now shows
  the raw rank next to the tier description, and skills above 75
  display as "Grandmaster" instead of falling off the top of the
  previous tier chart.
- **`identify` is in the starter spellbook.** New characters can
  identify unidentified items without waiting for a scroll drop or
  shop purchase.

## 2026-04-22 — Combat Bug Fixes + Novel Canon Correction

### Fixes

- **Two-handed weapons no longer grant a spurious fist attack.** When
  you equip a 2H weapon, the pair-partner slot (offhand for the main
  hand, extra arm 2 for extra arm 1, extra arm 4 for extra arm 3) is
  cleared to an empty-item marker. The attack-collection code read
  that as "empty arm → generate fist" and produced a bonus unarmed
  swing from the arm physically occupied by the 2H weapon. Most
  visible on a 2H + extra-arm-shield loadout: the bogus fist then
  swung 3–4× per round via the normal swing-count formula, producing
  noticeable extra unarmed hits every round. That arm is now
  correctly treated as occupied.
- **Flee now actually flees.** The flee command sets aggro to a
  Flee-type state with no target so the combat loop can run the
  escape attempt on the next round. The round-start aggro validator
  was invalidating that no-target aggro (only SpellCast was in the
  allowlist), and the fallback then grabbed a new target before the
  flee attempt could run — silently losing you a round of attacks
  and keeping you in combat. Flee is now on the allowlist alongside
  SpellCast.

### Novel

- **Bloom-harvest canon consistency fix in "What the Moons Keep"
  (Chapters 18 and 22).** The scenes showing the captive woman on
  the pallet described her as "heavily mutated" with elongated
  limbs and frond-fingers — contradicting the book's rule that
  *hollow* means the absence of the Chrysalis change, and that
  Bloom is produced from hollow people by definition. Rewritten to
  show her unchanged but in visible reaction to something her
  captors introduced: puncture marks at both elbows and the hollow
  of the throat, skin flushed and faintly raised at each site,
  sweat despite the cold stone. Vane's spoken summary to Maren and
  her Ch 22 return-visit observations updated to match. Two parallel
  audit agents (Ch 1-17 and Ch 19-30) found no other instances of
  the same contradiction.

## 2026-04-21 — Tank Companions, Death Cleanup, and Two Instance-Save Fixes

### Gameplay

- **Tank companions (flesh golem, earth elemental, magma elemental)
  now actually hold aggro.** Previously their taunts missed ~70% of
  the time because their stat distribution and base charisma were
  tuned for general brawlers, not front-liners. Two changes stack:
  - A new "tank" stat archetype allocates 25% Charisma and 20%
    Vitality out of the stat pool (up from ~7% Charisma under the
    old "fighting" archetype).
  - Species base Charisma raised on all three: flesh golem 5→115
    (top-tier raised pet), earth elemental 5→70, magma elemental 5→80.
    These are imposing, otherworldly creatures; low-single-digit
    Charisma was a default that never got tuned.
- **Tank + generic fighter companion AI archetypes.** Flesh golem,
  earth elemental, and magma elemental run a tank routine:
  interrupt-on-cast, taunt-if-not-holding-aggro, bonus-damage kick
  when the target's prone or clinched, rally + warcry self-buffs,
  then a bash/grapple/trip knockdown cascade. Steppe spirit wolf and
  zombie run a simpler generic CC rotation. Tank archetype uses the
  new generic "bellows a thunderous challenge" taunt text instead
  of the wolf-themed howl.
- **Death no longer kills you twice.** Three long-standing respawn
  bugs fixed together:
  - **Poison, bleeding, and other conditions now clear on death.**
    Previously a poisoned player respawned at 5% HP still poisoned —
    the next DoT tick killed them again. Now the Conditions slice
    wipes alongside buffs.
  - **Inbound aggro clears on death.** Every mob in your combat room
    that was targeting you ends aggro when you die, and your
    companions' aggro clears too. Respawn arrives in a clean slate.
  - **3-round grace period post-respawn.** New `Respawn Grace` buff
    (id 81, NoAggroTarget flag) prevents mobs from acquiring aggro
    on you for 3 rounds after respawn. Configurable via
    `Death.RespawnGraceRounds` (default 3; 0 disables). PvP
    griefers: you can no longer chain-kill a respawning player.
- **Single combat hit no longer applies stacked penalties.** A
  pre-existing bug: the combat loop could queue the death-processing
  `suicide` command multiple times in the same round, applying two
  (or more) separate stat-decay + skill-rust rolls from one death
  event. A round-based dedupe flag (`Character.LastSuicideRound`) now
  guards against this.
- **Crafting blocks all 7 combat commands consistently.** Previously
  only rally and warcry checked `IsCrafting`; bash / trip / grapple /
  kick / taunt would let you swing your way out of a craft. All 7
  now universally reject with a friendly "focused on your work" message.
- **Tank companion rally/warcry don't burn cooldowns re-casting.**
  The behavior tree now skips rally/warcry when the buff is already
  active on the companion; they move on to other moves in the
  priority list instead.

### Fixes

- **Sable portal and other room-exit routes no longer break
  randomly.** An asymmetric bug in the room instance-save system:
  the save side correctly skipped structural fields (exits,
  description, nouns, etc.) via `instance:"skip"` struct tags, but
  the load side used raw `yaml.Unmarshal` which doesn't see the tag.
  Pre-fix corrupt files kept overwriting the template on every
  load. `LoadRoomInstance` now restores skip-tagged fields from a
  fresh template copy after the overlay unmarshal.
- **Summoned companions always start fresh.** The old
  `mobs.instances/summons/` file-based persistence was keyed by
  room, not by owner, and leaked progression across
  summon-dismiss-resummon cycles and across players. Removed the
  file layer entirely; companions now persist only via
  `CompanionInfo` on the owner's user YAML.

### Under the hood

- **`actions.CommandIsReady` is the single source of truth for
  combat-command gating.** New btree action `command_best_of` used
  by the archetypes queries CommandIsReady before issuing; a drift-
  detection test enforces that CommandIsReady and each Execute*
  agree on readiness. Signature flipped from `*mobs.Mob` → `Actor`.
- **New "tank" stat archetype** (internal/mobs/mobs.go) — 25% Cha,
  20% Vit, 15% each Str/Dex/Wil, 10% Per. Joins the existing
  "fighting" and "casting" archetypes.
- **`NoAggroTarget` buff flag + `characters.SetUserUntargetableCheck`
  callback.** Avoids the users↔characters import cycle; follows the
  same pattern as `rooms.SetCompanionTransport` and
  `rooms.SetBTreeStateEvictor`.
- **Tank-taunt aggro-pull now works for mob taunters.** Was
  previously gated on `attackerUserId > 0` (player-only); now also
  handles the mob-taunter path via `actor.GetMobInstanceId()`, so
  companion tanks' taunts actually switch the target's aggro.

## 2026-04-20 — Companion AI Overhaul (Two Archetypes + Follow + Regen)

### Gameplay

- **Summoned companions now fight intelligently.** Two new AI
  archetypes cover the five mage-crafted summons:
  - **Melee self-buffers** (vampire, fire elemental): maintain
    offensive + defensive self-buffs, then attack with bite /
    flavor moves between casts. A fresh vampire's first combat
    sequence casts conviction-surge, then iron-will, then
    conviction-ward across the first ~10 rounds.
  - **Pure casters** (wraith, spectre, air elemental): emergency-
    heal when HP drops below 40%, maintain defense, cast AoE
    damage when enemies are grouped, else single-target harm.
    Watch for heal, sparks, conviction-barrage, mind-spike,
    conviction-spike, and nerve-disruption depending on the mob
    and situation.
- **Air elemental reclassified as a caster.** Its stats (dex 20,
  perception 20, willpower 10) were always caster-shaped; this
  update gives it the spellbook and archetype to match.
- **Companions now follow their summoner through every movement
  path** — walking, recall, portal, fold-recall, sable, admin
  teleport. Mid-cast wind-ups abort cleanly to keep up (conviction
  spent during a cancelled cast is forfeit, same as a player
  self-interrupt). Aggro on a target no longer in the new room
  ends automatically.
- **Thornwall Temple (and other sanctuary rooms) now heal your
  companions too.** The 5x regen boost in the temple previously
  only applied to players; your pet sitting next to you at Olen's
  altar got normal regen. Now it matches yours. Same fix extends
  to the Sanctum Basin tutorial rooms and the testing arena.

### Under the hood

- **Behavior-tree archetypes are now a first-class concept.** Mob
  YAML gains a `behavior_archetype: <name>` field that resolves to a
  shared tree file at `behaviors/archetypes/<name>.yaml`. Resolution
  order: per-mob btree file wins, then archetype, then legacy. This
  unlocks future work where NPCs can switch archetypes at runtime
  (e.g., a caravan guard taking up banditry).
- **Spells carry `categories:` tags.** Free-form strings used by
  archetype AI to filter a mob's spellbook by purpose:
  `self_defense`, `self_offense`, `self_heal`, `harm_single`,
  `harm_multi`. Applied to 12 existing spells.
- **New btree action `cast_best_in_category`** picks the
  highest-scoring (`base_folds × cost`) spell in a category from the
  mob's spellbook, skipping already-active buffs, components,
  summons, and insufficient CP. Self-gates on the shared
  special-move cooldown, so mobs naturally alternate between cast
  rounds and attack rounds.
- **New event `mob_combat_round`** fires per mob combatant BEFORE
  legacy AI, so archetypes are authoritative for mobs that declare
  one. Legacy `preferredSpell` (shield-first priority) no longer
  preempts the archetype.
- **`multiple_enemies` btree condition is now perspective-aware.**
  A summoned caster no longer treats its summoner and fellow
  companions as "enemies" when deciding AoE vs single-target. Wild
  mobs (like bandit_leader) preserve original behavior.

### Latent engine fixes surfaced by this work

- **`applyMobSelfEffect` now handles `buff` effect_type.** Used to
  only handle heal and shield — buff-type spells (conviction-surge,
  iron-will) fell through silently when mobs self-cast them. Now
  they correctly apply, including per-buff tick snapshots.
- **Shield-active detection uses `ConditionShield`** instead of the
  equipment-layer `HasShield()` helper. The magical shield a spell
  applies is tracked as a condition, not as worn equipment.

## 2026-04-18 — Combat unification, target resolution, bleedout removal, lots of fixes

### Gameplay

- **Bleedout removed.** Health <= 0 = dead, for both players and mobs.
  No more "downed" two-tier rule, no PlayerDrop event, no
  CoupDeGraceRounds. One-shot kills and DoT kills are now possible.
  ~270 lines of bleedout-specific code removed.
- **Death respawn at 5% of max pools (was 100% since the shadow-realm
  removal).** Restores the "death run brake" that was unintentionally
  dropped during the JS Audit Phase 4c. Respawning weakened means you
  have to recover before your next attempt at whatever killed you.
  Configurable via new `Death.RespawnPoolFraction` knob; per-pool
  minimum of 1 so respawn doesn't immediately re-trigger the death
  check. Operators who want full restore can set 1.0.
- **PvP combat gains parity with PvE.** As part of the
  combat-quadrant unification (see below), PvP now correctly applies:
  - Adrenaline buff (low-HP stamina boost)
  - Return damage (thorns / spikes / spell deflection feedback)
  - Lifesteal (vampiric weapon enchant)
  - Moon-mod stat shifts on mutated combatants
  These were all missing from the legacy PvP-only handler.

### Combat & AI Fixes

- **MvM (mob vs mob) parity gaps closed:**
  - Defender mobs now receive `OnCritReceived` on crit hits (PvM/MvP/PvP
    already did).
  - Attacker mobs now fire `OnCriticalSuccess` / `OnCriticalFailure`
    callbacks on crit rolls (was only firing OnSkillUse).
  - Attacker mobs now emit room-visible stat-gain messages when
    `OnStatUse` returns true (was discarding the bool).
- **PvM defender `combat_start` AI signal preserved.** Previously
  emitted in a function that the unification was about to delete; now
  in the unified resolver, gated to PvM only. Reactive AI for first-
  round mob deaths no longer silently breaks.
- **Legacy MvP ConditionShield double-dip removed.** Player defenders
  with Minor Shield were getting magnitude/2 reduction applied on top
  of the magnitude already counted by the mitigation layer. Stage 11.4
  leftover from before mitigation was unified. Single application now.
- **Crit feedback on PvM/MvP no longer drops attacker text.** The
  return-damage room broadcast in PvM correctly excludes the
  attacking player from the third-person message.
- **Edrin engages after his revelation.** Was firing `combat_start`
  once and then sitting idle while you fought his elementals. Now has
  a `single_target` fallback tactic.
- **Behavior tree `hostile` param is now a real bool** (was string
  `"true"`). Backward compatible via `getBoolParam` helper that
  accepts both forms.
- **Knuckles only progress unarmed-combat.** Dual-wielding knuckles
  was incorrectly triggering weapon-combat progression alongside
  unarmed-combat. Extracted `isDualWieldingWeaponCombat` helper that
  checks at least one weapon routes to weapon-combat before granting
  its progression.
- **Dismiss is peaceful for crafted companions.** Mage-crafted
  companions (Summoned, Conjured, Raised) dissolve immediately
  instead of going hostile and lingering for 5 minutes. Charmed wild
  creatures keep the betrayal-turns-hostile behavior (thematically
  correct).

### Spell Fixes

- **Summon spells check their component before casting.** Previously
  summon-steppe-spirit / raise-* / conjure-* validated only their
  ComponentTag, missing SummonComponentId. The full cast animation
  ran and consumed conviction before failing at resolution with
  "You lack the required component." Now caught at cast init.
- **Fumbled spells no longer succeed.** Summon, charm, fold-anchor,
  fold-recall, and purge-affliction used to run their primary effect
  even on a fumbled cast (you took backfire damage AND got the
  summon). Now the fumble cleanly aborts the effect; component
  consumption stays unconditional (failed binding ate the catalyst).
  Covers 13 summon spells + charm + 3 Go hooks.
- **`ConditionRegen` heal-tick text** now emits per-tick "wounds knit
  closed" feedback while the regen is active.

### Commands

- **`rally` and `warcry` no longer slip through during crafting.**
  Both now check `IsCrafting()` and refuse with a thematic message,
  matching the `craft.go` re-entry pattern. (Broader audit of other
  active commands tracked as future work.)

### Refactor: Combat-quadrant unification

- **Four parallel `handle{P,M}vs{P,M}` combat handlers collapsed into
  a single `handleCombatRound(atk, def actions.Actor, ...)`** in
  `internal/hooks/NewRound_DoCombat_unified.go`. Eight named phase
  helpers (target resolve, wait round, attack roll, damage bonuses,
  crit + messaging, progression, behavior trigger, aggro + assist,
  round resolution). Routing strategy: `IsPlayer()` checks at leaf
  sites where divergence is required; no Quadrant enum.
- Future parity gaps are now structurally impossible — any new
  combat logic added to the unified handler applies to all four
  quadrants by default. Quadrant divergence requires explicit
  `IsPlayer()` gating + reason comment.
- New cross-package test harness:
  `behaviortree.SetMobTreeForTest`,
  `items.SeedAttackMessagesForTest`. Structural routing test drives
  all four quadrant pairs (UU / UM / MU / MM) through
  `handleCombatRound` end-to-end.

### Refactor: Target resolution

- **`actions.ResolveTargetActor(room, name, opts...) (Actor, error)`**
  consolidates the `room.FindByName + GetInstance + nil-check` chain
  that was reimplemented ~37 times across user/mob commands with
  subtle variations. Sentinel errors (`ErrTargetNotFound`,
  `ErrTargetVanished`) let callers give precise error messages.
- New `actions.NewUserActor` / `NewMobActor` /
  `NewUserActorInRoom` / `NewMobActorInRoom` constructors.
- Closes the latent-nil-crash class (e.g., `attack.go:27` was
  derefing a nil mob via `m.Character.Aggro` unguarded).
- Two minor UX wins fall out: `ask <player>` now errors cleanly
  ("You can't ask another player.") instead of silently
  fall-through; `party invite <mob>` errors cleanly ("You can only
  invite players to your party.") instead of "Something went wrong."

### Refactor: Rooms package

- **`AddTemporaryExit` now correctly enforces no-overwrite contract**
  while explicitly allowing the legitimate ephemeral-portal →
  ephemeral-portal overwrite case. Closes a long-standing failing
  test from the Stage 1.5 audit.
- **Instance cleanup chain consolidated in `CheckPortalTimers`** —
  TTL-triggered chain (boot players → Remove ephemeral rooms →
  EvictRoomBTreeState via callback → TryEphemeralCleanup) replaces
  the deleted CleanupEmptyInstances. Resolves the catch-22 where
  ephemeral rooms couldn't garbage-collect while their instance
  stayed registered.
- **`behaviortree.EvictRoomBTreeState` wired up via callback in
  `main.go`**, avoiding the rooms→behaviortree import cycle.

## 2026-04-17 — Code Cleanup Stage 1 complete (1.2a, 1.5, 1.6, 1.8)

**Stage 1 of the code cleanup roadmap is now complete (substages
1.1–1.8).** Four substages this day; see prior notes for 1.1 / 1.2b
/ 1.2c / 1.3 / 1.4 / 1.7.

### Stage 1.2a — Combat + Spell god-function refactor

- `handlePlayerVsMob` 286 → 39 lines.
- `handleMobVsPlayer` 236 → 82 lines.
- `applyMobEffect` 246 → 26 lines.
- New `internal/hooks/NewRound_DoCombat_resolution.go` holds combat
  phase helpers; spell case helpers inlined.
- Includes parity fix: PvM return-damage room broadcast now excludes
  the attacker (MvP already did).
- Removed dead "tame" EffectType (superseded by charm).

### Stage 1.5 — Error Handling Audit

- Audited code paths added after Phase 37.3a/b sweep.
- 3 Critical fixed: `spell_purgeaffliction` nil guard, two unsafe
  type assertions in `NewRound_BroadcastHints` and
  `RedrawPrompt_SendRedraw`.
- `mudlog.SetupLogger` panics → `log.Fatalf` (only intentional
  behavior change — the panic was uncatchable).
- Sable portal refund paths + admin dashboard nil-checks +
  behaviortree codebase all verified clean.

### Stage 1.6 — Test Coverage for New Systems

- 24 additive Go unit tests across 4 files: 6 room btree engine,
  7 Phase 4c conditions, 9 Phase 4c actions, 1 actSummonCompanion
  hostile, 1 give.go quest-engine vs btree handoff regression.
- Zero production code change.

### Stage 1.8 — Behavior Tree Engine Robustness

- **Panic-safe `DrainQueue`** via `safeExecuteDelayed` wrapper.
  Panics in delayed-action closures (typically caused by closures
  over destroyed mobs/rooms/users) are now recovered and logged
  at `mudlog.Error` instead of crashing the engine round tick.
- **`EvictRoomBTreeState(roomId)` API** with no-op-on-missing
  semantics. Wired up via callback in 2026-04-18's rooms-package
  pass.
- Negative-cache hot-reload assumption documented with
  `TODO(hot-reload)` marker. (No hot-reload exists today, so the
  cache is correct; comment for future-you when it's added.)

## 2026-04-16 — Code Cleanup 1.7: Performance Pass + Bug Fixes

### Performance (Stage 1.7)
- **Zone-activity lane split:** mobs in zones with zero players skip
  combat, progression, mutation acquisition, charm-state, and crafting
  every round. Idle mobs still tick cooldowns, buff/condition durations,
  charm duration, combat-memory expiry, and death checks so timers and
  DoTs keep working. Active-zone behavior is unchanged.
- **Registry mutexes:** `internal/mobs` and `internal/users` global maps
  now use `sync.RWMutex`. Closes a latent race between the HTTP admin
  dashboard and the main game loop.
- **PruneVisitors fast path:** empty-map early return on room cleanup.

### Bug Fixes
- **Companions no longer pack-scatter with wild mobs** — the prior
  partial fix only guarded the death-triggered flee. Per-round pack
  membership now skips charmed/summoned mobs entirely, so your pet
  elemental stays put when a wild pack alpha dies nearby.
- **Merchants can no longer be killed via group hostility** — when you
  attacked a combat mob that shares a faction group with a merchant
  (e.g., both in "townfolk"), the merchant was picking up aggro on
  their next room entry or behavior-tree tick. Non-combatants now
  ignore group hostility entirely, matching the direct-attack guard
  that was already in place.
- **Vitality progression farm via HP reservation closed** — regen-based
  stat progression used the full HealthMax as its denominator, but
  Chrysalis-enchantment HP reservation clamps current HP to a lower
  effective cap. Result: a player at "effective full" HP still
  counted as depleted and rolled vitality progression every 3 rounds
  forever. The regen calculation now subtracts reservation from the
  max, so at effective cap you hit the proper short-circuit.

## 2026-04-15 — Bugfixes & QOL (Hotfix 2)

### Bug Fixes
- **Companions can no longer be targeted by other players** — taunt,
  attack, target, and throw now block ALL companions, not just your
  own.
- **Mobs no longer sit downed for minutes** — dead mobs at 0 HP are
  now swept every combat round. Fixes dismissed companions and DOT
  kills lingering in downed state.
- **Buff text tokens fixed** — meditating, illumination, stunned,
  blinded, hidden now show character names instead of raw
  `{sourcename}` tokens.

### Security
- **Bcrypt password hashing** — ported from upstream GoMud. Replaces
  unsalted SHA256. Existing players migrate transparently on login.
  Plaintext and hash-of-hash bypasses removed. File permissions
  tightened (0777 to 0600).

## 2026-04-15 — Bugfixes & QOL

### Bug Fixes
- **Spell typos no longer waste cooldown** — casting at an invalid
  target or misspelling a spell name no longer triggers the special
  move cooldown timer.
- **Assess without corpse no longer wastes cooldown** — same fix
  for the assess command.
- **Companion autoassist toggle now works** — `companion <name>
  assist off` actually prevents the companion from joining combat.
  Fixed in all three engagement paths (player attacks, mob attacks
  player, PvP).
- **Tutorial NPCs are now non-combatant** — 8 Sanctum Basin quest
  NPCs (priest, trainer, korvath, yenna, fen, saris, warden,
  scholar) can no longer be attacked or stolen from.

### Balance
- Skill progression multipliers increased:
  weapon-combat and unarmed-combat +25%, spellcasting +25%,
  manifestation +25%, rhetoric +15%.

### Admin Tools
- **Player stats table** added to the progression dashboard's
  Player Overview tab (base+training values, color-coded).
- **File-based logging** — new `Logging` config section in
  config.yaml. Logs to both terminal and rotating file when enabled.

## 2026-04-15 — JS Audit Complete (Phases 4-5)

### Death System Simplified
- **Death no longer sends you to the Shadow Realm.** When you die,
  you respawn directly at your home location with full health,
  stamina, and conviction. Stat decay and skill rust penalties
  still apply.
- Type `sethome` to set your respawn location.
- Type `help death` for updated details.

### Mob AI: Behavior Trees
- **7 mob scripts migrated** to YAML-based behavior trees with
  perception-scaled reaction delays. Smarter mobs react faster.
- **Old Edrin upgraded** — multi-phase caster boss with elemental
  summons, reveal sequence, and tactical combat AI.
- **Chrysalis Phantom upgraded** — hit-and-run assassin with
  surprise strikes, flee-and-rehide loop, and target tracking.
- **Barmaid Dal** now heckles back at tavern patrons with 4
  randomized NPC-NPC interaction sequences.

### Room Behavior Trees (New System)
- **14 room scripts migrated** to room behavior trees — a new
  first-class system for room-level AI and event handling.
- **Sanctum Basin tutorial** fully converted — all 9 tutorial rooms
  now use room behavior trees for quest progression, command
  detection, and the Awakening Rite ceremony.
- Room behavior trees support command interception, timed NPC
  dialogue sequences, and room-scoped state.

### Spell & Buff Migration
- **Fold-anchor and fold-recall** moved to native Go hooks.
- **Purge-affliction** moved to native Go hook.
- **Chrysalis-aid removed** — vestigial resurrect spell (death
  system handles respawn). Pruned from spellbooks automatically.
- **Buff flavor text** (illumination, stunned, blinded, hidden,
  meditating) moved to YAML text fields.

### Sable Portal Vendor
- **Sable migrated** from JS to behavior tree with a new
  `open_instance_portal` action for creating instanced zones.

### JS Scripting Bridge Removed
- **The entire JavaScript scripting system has been removed.**
  The goja JS engine, all 152 JS files, and the Go/JS bridge
  code are gone. All game logic now runs natively in Go via
  behavior trees, Go hooks, quest engine triggers, and YAML.
- Admin `mob create` and `spell create` commands removed (content
  is hand-authored as YAML files).

### Bug Fixes
- Fixed quest NPC item delivery — quest engine triggers now
  properly grant rewards without behavior tree interference.
- Fixed inventory stacking by base item instead of enchant state.
- Fixed enchanting preservation of instanced zone affix bonuses.
- Fixed instance portal replacement for difficulty upgrades.
- Fixed deep copy of item slices in NewMobById (prevents shared
  state corruption between mob instances).
- Fixed raise spells accepting generic corpse targeting words.
- Fixed visual room broadcasts routing through darkness filter.

### Balance
- Mob reaction delay curve tuned — base 2.0s, max 2.0s (was 3.0s
  base, 4.0s max). Perception 100 yields ~1s delay.

## 2026-04-11 — JS Audit Phases 1-3

### Phase 3: Item Cleanup + Charm Migration
- **11 dead default item JS files deleted** — all shadowed by DOGMud
  items at the same ID or completely unused.
- **Herbalism recipe page** migrated to YAML `on_use_train_skill` field.
- **Charm spell ported to Go** — opposed roll with charisma+manifestation
  vs willpower+statpool, aggro penalties, companion registration. The
  last non-mob/room spell JS file eliminated.
- Net: 13 JS files deleted, ~380 lines removed.

### Phase 2: Companion Consolidation + Config-Driven Buff Ticks
- **13 companion spell JS files replaced** by one Go function with YAML
  config (summon_mob_id, summon_base_pool, etc.). Conjure, raise, and
  summon spells all use the same code path now.
- **~10 healing/DoT buff JS files replaced** with YAML tick config
  (tick_pool, tick_percent, tick_variance). Buff tick magnitude now
  scales with caster spellcasting skill for spell-cast buffs.
- **Chrysalis-construct spell deleted** (redundant, undiscovered).
- **Minor antidote** migrated via `start_remove_buffs` field.

## 2026-04-11 — JS Audit Phase 1: YAML Text Fields

### Code Cleanup: Spell & Buff Text Migration
- **60 JS files deleted** — flavor-only spell and buff scripts replaced
  by YAML text fields on the data definitions. No gameplay changes;
  same messages, same colors, now driven by data instead of scripts.
- **13 stub room scripts deleted** — empty JS files that did nothing.
- **20 complex spell/buff scripts slimmed** — flavor text extracted to
  YAML, logic (companion spawning, charm, teleport, healing ticks)
  remains in JS.
- **New `textutil` package** — centralized token substitution
  (`{source}`, `{target}`) and text dispatch for spell/buff messaging.
  Sets the stage for ANSI-aware line wrapping in a future pass.
- **Schema docs updated** — spell and buff schemas now document YAML
  text fields. JS files are optional for flavor-only spells/buffs.
- Net result: 185 files changed, ~60 fewer lines of code, 60 fewer
  files to maintain.

## 2026-04-10 — Instanced Zones: Arena, Planar Oasis, Randomized Loot

### Zone 2.1b: North Road — River Approach
- **10 new rooms** extending the North Road northward through river
  country toward Stillwater. Stone bridge, river ford, woodcutter's
  camp, travelers' rest, and the first glimpse of Stillwater on
  the horizon.
- **Woodcutter Hagen** — NPC at the camp with dialogue about
  Stillwater, the road, and bloodline agents seen heading north.
- **Lone Traveler** — NPC at the rest stop who foreshadows Maren's
  trail and describes Stillwater.
- **River rats** and **wild dogs** as ambient hostile wildlife.
- Milestone at Wide Bend reads "Stillwater — 2 leagues."

### Hot Fixes
- **Server crash fix**: `look` command on a mob with a stale instance
  reference no longer crashes the server. Added nil checks to
  consider, locate, and mob-look commands as well.
- **Taunt exploit fix**: can no longer taunt your own companions.
- **Crafting vendors** now know all recipes in their profession
  (Voss buys moonpetal/veilbloom, Kerra buys steel, etc.).
- **Taunt exploit fix**: can no longer taunt your own companions.

### New: Instanced Zones
- Pay the **Riftkeeper Sable** (Rift Chamber, east of Temple District)
  to open a private portal to a dangerous zone. More gold = tougher
  enemies = better loot. Party up before purchasing — only current
  party members can enter.
- Portals last 30 minutes. Instances persist until all players leave.
- **`help instances`**, **`help arena`**, **`help oasis`** for details.

### New: The Arena (Instance Zone)
- A linear gauntlet of pit fighters. Push through trash mobs,
  veterans, and the Arena Champion.
- **Death ends your run.** No recall. No re-entry.
- Enemies respawn in waves — how far can you get before they
  grind you down?
- Veterans and the Champion drop unique weapons and armor.

### New: The Planar Oasis (Instance Zone)
- A 4x4x4 wrapping cube of elemental terrain — 64 rooms where
  every direction wraps around. Navigation is the challenge.
- Elementals wander the maze. Two elite elementals and one
  elemental lord (king, queen, or prince) roam randomly.
- **Death allows re-entry.** Recall works. Guardians don't respawn
  — clear the cube methodically.
- Oasis gear is stronger than Arena gear.

### New: Randomized Loot System
- Tougher instance mobs spawn wearing randomly-generated equipment.
  The gear makes them harder to fight AND drops when they die.
- **Point budget system**: gold invested determines a bonus pool that
  is randomly distributed across damage, mitigation, stats, and skills.
- Items are prefixed by their dominant bonus: Keen (damage), Warding
  (mitigation), Empowered (stats), Masterwork (skills).
- Every item is unique — two runs at the same gold level produce
  different gear.
- Weapons favor damage bonuses, armor favors mitigation. A snowball
  effect creates focused items rather than thin spreads.

### New: Rift Chamber
- New room in Thornwall (east of Temple District) housing the
  Riftkeeper NPC and the rift archway.

### Balance
- Mob regen and companion scaling changes from 2026-04-09 are
  included (mob SP/CP regen 2%/tick, companion stat factor 150).

### Instance Framework
- Party-scoped access control — only authorized players can enter.
- Death policy per zone: ejected (arena) or rejoin (oasis).
- Recall blocking per zone (arena blocks, oasis allows).
- Difficulty scales linearly with gold (stat pools = gold * template
  multiplier).
- Instance cleanup when all players leave.
- Portal timer warnings at 5 minutes and 1 minute remaining.

---

## 2026-04-09 — QOL Batch, Grenades, Rhetoric Shouts

### New: Grenade System
- **Three throwable grenades** crafted via Alchemy:
  - **Flashbang** (Alchemy 35) — AoE stun + blind
  - **Firebomb** (Alchemy 25) — AoE physical damage
  - **Toxic Flask** (Alchemy 20) — AoE poison DoT
- New `throw` command: AoE opposed roll (Dex+Skullduggery vs
  Dex+Perception). Fumbles hit the thrower. Shares special move
  cooldown. Progresses Skullduggery and Dexterity.
- **Grenade aging**: grenades grow more potent over time, then
  decline and eventually spoil. Spoiled grenades in the bandolier
  are safely ejected to the ground. Spoiled grenades in your
  backpack have a chance to detonate when you check inventory!
- New material: **Putrid Residue** — salvaged from spoiled food.

### New: Rhetoric Shouts
- **Warcry** — AoE offense buff. Boosts physical damage for you,
  companions, and party members in the room. Scales with Rhetoric
  and Charisma (5-20%).
- **Rally** — AoE defense buff. Boosts dodge, parry, and block for
  all allies in the room. Same scaling curve.
- Both share the special move cooldown. Can be used before combat
  to pre-buff your group. Progress Rhetoric and Charisma.

### New: Tank Taunt
- Successful taunt now **forces the target to switch aggro** to the
  taunter. Essential for protecting companions and party members.
- Flesh Golem companion now taunts in combat — the "tank pet."
- New flavor text for aggro pulls.

### QOL Improvements
- **Sort** now moves potions AND grenades into the bandolier.
- **Sell** searches bandolier and component bag as fallbacks.
- **Auto-eject**: spoiled potions move to backpack, spoiled grenades
  drop safely to the ground.
- **Food spoiling**: crafted food now ages and can spoil. Spoiled
  food cannot be eaten but can be salvaged for putrid residue.
- **Inventory** label changed from "Potions:" to "Bandolier:".

### Balance
- **Mob regen**: stamina and conviction regen doubled (1% → 2% per
  tick) to match player rates. Reduces chip-away tactics on tough
  mobs and helps companion sustainability.
- **Companion stat scaling**: Charisma factor improved (divisor 500
  → 150). Companions get meaningfully larger stat pools.

### Bug Fixes
- Companions can no longer be ordered via `ask`. They respond with
  a blank stare instead. Companion help updated accordingly.
- Farmer and bloodline agent now wander the North Road as intended.
- Rhetoric help file now lists warcry and rally.

---

## 2026-04-08 — North Road Zone, Progression Balance, Bug Fixes

### New Zone: North Road — Southern Stretch
- **15 new rooms** west of Ashwick Crossroads: farmland road,
  crossroads village with tavern, Betta's farmstead, bandit camp.
- **Quest: The Caravan Guard** — deal with a bandit crew
  threatening the road. Kill their leader Soren and bring his
  iron pin back to the caravan master for a reward and a trade
  contact in Stillwater.
- **Quest: Betta's Silence** — discover a trace of a recent
  traveler in a farmstead barn. Betta asks you to keep quiet
  when a bloodline agent comes asking questions. Your choice
  has consequences.
- **12 new NPCs**: Corvin (whittler boy), Betta (taciturn farm
  wife), Haral (tavern-keeper with shop), Old Dessa (gossiper),
  Tam (loud farmhand), Caravan Master, ambient farmer, 4 bandits
  (coordinated group fight), roaming bloodline agent.
- **New loot**: Soren's Ironbound Buckler (mid-tier shield),
  bandit longsword, leather vest, lockpick set.
- Bandits fight as a coordinated unit (no pack scatter).
- Bandit lookout spawns hidden — high Perception detects on entry.

### Engine Improvements
- **pack_flee_immune** mob flag: mobs hold their ground when
  packmates die instead of scattering.
- **Dialogue root variants** now support grantsQuest, givesItem,
  and setsQuestFlag — quests can complete on NPC greeting.
- **Mob death quest notifications** moved to dedicated listener
  (was buried inside PackFlee handler).
- **2H weapon + shield equip bug fixed**: shields could be equipped
  in offhand alongside 2-handed weapons, applying invisible stats.
- **Level 4 mutation display**: now shows "extreme" instead of
  "unknown" for max-level mutations like Extra Arms.

### Difficulty-Scaled Skill Progression
- Spell and crafting skill progression now scales with difficulty.
  Harder spells and higher-tier recipes give proportionally more
  skill growth. Utility spells like Identify still progress skills,
  just slower than combat spells.
- Self-cast buff spells give reduced progression (50% by default).
- AoE spells cast in empty rooms no longer give progression.
- Spells no longer fire progression twice (was triggering at both
  cast start and spell resolution).
- Three new config knobs: `SpellDifficultyProgressionScale`,
  `CraftDifficultyProgressionScale`, `SelfCastProgressionMultiplier`.

### Spell Difficulty Pass
- All spells now have meaningful difficulty values (0-75 range).
  Previously most spells had difficulty 0.
- Removed Empathic Bond spell (redundant with Charm).
- `spells` command now shows Difficulty instead of Familiarity.
- Spell list sorted by category (utility → heals → buffs → damage
  → summon), then target scope, then difficulty.
- Neutral-type spells (conjure, raise, identify) now show "Self"
  instead of "Unknown" for target type.

### Bug Fixes
- **Companion corpse re-raise exploit**: dismissed companions can
  no longer be killed and re-raised via necromancy.
- **Condition duration display**: recasting a spell now correctly
  shows refreshed duration instead of stale "fading" text.
- **Multi-buy progression**: buying multiple items now triggers
  charisma and bartering progression for each item purchased,
  matching individual buy behavior.
- **Bartering skill**: bartering now actually progresses during
  buy and sell transactions (was never triggered before).

### Balance Tuning
- Vitality progression: crit-received base chance increased from
  5% to 25%. Regen progression base doubled (0.005 → 0.01).
- Weapon-combat and unarmed-combat skill progression multipliers
  increased ~20% (0.15 → 0.18).

---

## 2026-04-07 — Spell Deflection, Bank, Mutation Tuning, Mob AI

### Spell Deflection & Stoic Resolve
- **Spell Deflection**: high-Willpower characters have a chance to
  deflect incoming spells entirely (Willpower-based opposed roll).
  Mobs that deflect show attacker-facing messages.
- **Stoic Resolve**: high-Willpower characters have a chance to
  resist taunts and rhetoric attacks entirely.
- Both are percentage-based avoidance layers checked before damage
  resolution.

### Thornwall Bank
- New **bank room** in Thornwall with a bank clerk NPC.
- **Unlimited storage** with monthly per-item fees. Forfeiture
  warnings sent via inbox when fees are due.
- Room-level `StorageCapacity` field replaces hardcoded 20-item
  limit. Bank room has uncapped storage.
- Updated bank and storage help files.

### Mutation Discovery Tuning
- Mutations now **prefer deepening** existing mutations (70/30
  coin flip) over discovering new ones.
- **Rarity uplift**: higher-level characters are more likely to
  discover rare mutations (weighted pool scales with avg level).
- New config knob: `MutationDeepenChance` (default 0.70).

### Reactive Tactical AI
- Mobs can now have **tactical AI** that reacts to combat events
  in real time. Configured via YAML with triggers, actions, and
  discipline settings.
- **4 presets**: aggressive_melee, defensive_caster, ambusher, tank.
  Mobs can also define custom tactics that merge with presets.
- **19 mobs configured** across warren tunnels, Ironwind Steppe
  caves, bandits, named NPCs, and Thornwall enemies.
- Ambusher mobs (stalkers, lurkers, skulkers) flee after engaging,
  then re-hide for another surprise strike cycle.
- Caster mobs (shamans, Sylara) self-buff, heal, and interrupt.
- Tank mobs (beetle queen, sentries, Velk) call for help and
  protect allies.

### Combat Targeting
- Hostile mobs now **prefer player targets** over companions when
  choosing who to attack. Companions only get targeted when no
  eligible players are in the room.
- Mid-fight retargeting also prefers players over companions,
  keeping aggro on the player consistently.

### Cleanup
- Removed dead skills: `cast`, `ranged-combat`, `first-aid`.
- Player feedback files now persist across container restarts.

### Bug Fixes
- Fixed non-crafter merchant shops not restocking inventory.
- Fixed tutorial items having missing gold values (broke shop
  pricing).
- Fixed missing space in `assess` corpse essence message.
- Fixed mobs that die in round 1 never receiving their AI signal
  (combat_start now emits before the player's attack resolves).
- Fixed per-round triggers (health_below, etc.) never firing —
  added combat_round signal emission every round tick.
- Fixed ambusher preset trying to hide mid-combat instead of
  after fleeing.
- Restored backed-up tutorial room scripts.

---

## 2026-04-06 (evening) — Foraging, Salvage, Progression Dashboard

### Foraging
- **Iron ingots** now forageable in caves (common) and mountains
  (uncommon). Previously only available from merchants.

### Salvage
- **Spoiled/declining potions** can now be salvaged for binding
  paste (1-2 depending on salvage skill). Previously spoiled
  potions were useless.

### Economy
- Enchanter Vael's binding paste restock increased from 5 to 15.

### Admin
- **Progression Dashboard**: new admin tab with system-level health
  metrics for the use-based progression system.
  - Skill health scores (expected curve deviation, stall detection,
    clustering)
  - Population distribution charts (skill tiers + stat values)
  - Discovery health (spell/recipe flags: too_hidden, too_easy)
  - Player overview with tier badges and activity totals
  - Auto-refreshes every 30 seconds

---

## 2026-04-06 — Enchanting Rework, Multi-Arm Equip, Aggro Fix

### Enchanting System Rework
- Enchanting now targets **equipped items by slot**, not inventory.
  Use `craft <recipe>` for auto-targeting or `craft <recipe> weapon#2`
  / `craft <recipe> 2.ring` for specific slots.
- **18 enchantments** covering all equipment slots (was 10).
  New: Chitin Brace (wrist), Rootbind (belt), Rootwalker (feet),
  Chrysalis Bond (ring), Spore Mantle (shoulders), Thornguard
  (shield), Venomgrip (gloves), Shadowweave (back).
- **Mitigation coverage**: physical (body/wrist/feet), magical
  (shoulders/back), conviction (neck/ring).
- **Lifesteal**: Hungering Touch now heals on hit instead of
  flat damage bonus.
- **Thornguard**: shield enchant that deals return damage.
- **Two-handed weapons** get doubled enchantment effects and
  doubled reserve costs.
- All enchantments rebalanced to 5 tiers with standard reserve
  curve (1%/2%/4%/6%/8%).
- Existing enchanted items are automatically migrated on login.
- Help files updated for all 18 recipes.

### Multi-Arm Equipment Rework
- Arms are now grouped into **pairs**: (1+2), (3+4), (5+6).
  Two-handed weapons occupy a full pair. One-handed weapons and
  shields fill individual slots.
- Arm 1 is weapon-only; arms 2-6 hold weapons or shields.
  Maximum turtle build: 1 weapon + 5 shields.
- Equip syntax: `equip sword arm#3`, `equip shield 2.arm`.
  Two-handed weapons must target odd-numbered arms (1, 3, 5).
- Odd extra-arm counts (1 or 3) create a half-pair that holds
  one-handed items only.
- **Defense scores fixed**: parry and block now use the best
  rating across all equipped weapons/shields, not just main hand.
- **Gearup** (`wear all`) now fills extra arm slots, best items
  first.
- Inventory hides the partner slot when a 2H weapon occupies
  the pair (no more "Offhand: -nothing-").

### Companion Naming
- Use `companion <name> name <nickname>` to give your companion
  a personal name. Displays as "Nickname the Type" (e.g.,
  "Fred the Spirit Wolf") in room text, combat, and vitals.
- Names must be unique — no duplicates across companions or
  player characters. New characters also can't take a name
  that belongs to an active companion.
- Creature-type words (skeleton, wraith, elemental, etc.)
  added to the banned names list.
- Companion disambiguation now supports `2.earth` / `earth#2`
  syntax for targeting specific companions of the same type.
- Nicknames persist across logout/login.

### Skill Progression Overhaul
- **Ceiling fix**: combat skills (weapon-combat, unarmed-combat,
  ranged-combat) could never advance past ~apprentice due to an
  asymptotic ceiling in the progression formula. Now all skills
  can reach soft cap regardless of their progression multiplier.
- **Per-weapon progression**: each weapon in a multi-arm setup
  independently trains weapon-combat skill. Extra arm weapons
  now contribute to skill growth, not just the main hand.
- **Defender progression**: dodging trains unarmed-combat + dex,
  parrying trains weapon-combat + dex + str, blocking trains
  weapon-combat + str. Defense type is tracked per-round.
- **Manifestation multiplier**: bumped from 0.3 to 0.5, matching
  spellcasting progression rate.

### Unarmed Combat Rework
- **Both hands attack**: every empty hand is a fist. Bare-handed
  fighters get 2 fist attacks. With extra arms mutation, up to 6.
- **Mixed setups**: sword in one hand + empty offhand? The free
  hand still punches. Works with all arm slots.
- **Fist/claws weapons**: train unarmed-combat skill, not weapon.
- **No parry**: unarmed-style fighters (fists, claws, bare hands)
  can only dodge. You can't deflect a blade with your knuckles.
- **Speed bonus**: unarmed attack speed increased (1.4 → 1.8) to
  compensate for dodge-only defense.
- **No dual-wield penalty**: natural weapons fight penalty-free.

### Defense Crit Rework
- **Parry crit → RIPOSTE**: free counter-attack at half weapon
  damage. Replaces the old disarm-on-parry mechanic.
- **Dodge crit → SWEEP**: automatic trip attempt that ignores
  the special move cooldown. Can knock the attacker prone.
- **Block crit → SHIELD SLAM**: automatic bash attempt that
  ignores the special move cooldown. Can knock them down.
- All three use distinctive cyan-bold messages to stand out in
  the combat scroll.
- **Disarm reworked**: disarmed weapons now go to inventory
  instead of dropping on the ground (grapple disarm still exists).

### Balance
- Assess command now has a 6-round cooldown.
- Companion corpses can no longer be re-raised.
- Healing potion durations halved.
- Equipped items now encumber 50% less.
- Shop restock rate tripled (6 hours → 2 hours).

### Bug Fixes
- **Aggro cleanup on mob flee**: players no longer get stuck
  "in combat" after all enemies flee the room.
- **Staff combat messages**: removed all "two-handed" and
  "both hands" references. Staves can be equipped one-handed
  in extra arm slots.
- **Extra arm attack messages**: weapons in extra arms now show
  their own name in combat text instead of the main hand weapon.
- **Surprise attack arms 5-6**: surprise strike now swings all
  equipped weapons, including extra arms 3 and 4.
- **Merchant kill exploit**: non-combatant NPCs (merchants, quest
  givers) no longer flee from pack scatter, can't enter the combat
  loop, and can't be provoked into fighting.
- **Companion auto-assist aggro**: player now properly engages when
  their companion is attacked. Previously a dummy aggro with no
  target was set, leaving the player stuck swinging at nothing.
- **Target switch on dead targets**: switching targets when your
  current target is dead is now free — no skill roll, no round
  penalty.
- **Fold-recall clears combat**: casting fold-recall now ends combat
  before teleporting. New `EndCombat()` scripting API for spells.
- **Wooden shield price**: fixed inflated auto-value (was ~430g from
  legacy DamageReduction formula, now 8g).
- **Chrysalis cores**: Apothecary Voss and Alchemist Yenna now buy
  chrysalis cores.

## 2026-04-04 — Living Economy, Gear Upgrades, Spell & PvP Fixes

### Bug Fixes (Round 2)
- **Tail slot no longer shows** when the character lacks the tail
  mutation. Was caused by EnableAll() resetting the disabled state
  before the tail check ran.
- **Companions no longer despawn** from the idle boredom timer.
  Wolf spirits and other charmed companions now persist properly,
  fixing missing vitals bars in the web client.
- **Mobs targeting your companions now show red** in the look
  command, same as mobs targeting you directly.
- **Duplicate companion vitals fixed** — same-name companions
  (e.g., two skeletons) now show separate health bars.
- **Gossip quality improved** — NPCs now use different phrasing
  for local vs. distant events, and each gossiper tracks recently
  mentioned events to avoid repetition.

### Living Economy
- Merchants now track finite stock and gold. Prices rise when
  stock runs low and drop when overstocked.
- Crafter NPCs restock materials periodically (with flavor
  text) and craft items to sell — prioritizing self-gear
  upgrades, then profitable crafts, then salvage.
- Merchants will buy craft materials matching their trade,
  potions (unless they craft that potion themselves), and gear
  that upgrades their own equipment — including paired slots
  like rings and wrists. Specialists won't buy materials from
  other professions.
- Shopkeepers are now non-combatant — they cannot be attacked,
  stolen from, or targeted by harmful spells.
- Bartering skill now affects buy and sell prices at shops.

### Under the Hood
- Mobs now advance stats and skills from basic attacks, special
  moves, and spellcasting — same progression system as players.
- Combat commands (bash, kick, trip, grapple, cast) now handle
  skill progression in the shared action layer rather than
  separately for players and mobs.
- Mob howl and player taunt now share the same underlying
  conviction-damage mechanics. (Also fixed howl not applying
  the skill-weight multiplier to rhetoric.)
- Bite and hamstring are now shared actions, ready for future
  player species-gated abilities.

### Bug Fixes
- **Area harm spells no longer damage the caster's companions.**
  This was caused by the spell resolution step overwriting the
  companion-exclusion filter from cast initiation.
- Single-target harm spells now prevent targeting your own
  companion ("You can't target your own companion with a
  harmful spell.").
- Charmed mob casters no longer hit their owner or the owner's
  other companions with area spells.
- Casting an area spell with no valid targets now gives feedback
  ("Your spell erupts outward but finds no targets.") instead
  of silently consuming conviction.
- PvP is now properly blocked across all combat entry points
  (attack, bash, kick, trip, grapple, taunt, shoot, spells).
- Fixed enchanting craft command parsing for hyphenated recipe
  names (e.g. "craft honed-edge knuckles" no longer fails).
- Shop listing now shows correct finite stock and dynamic
  prices instead of infinite legacy quantities.

### Cleanup
- Removed deprecated mob commands: roar, throw, backstab.
- Renamed mob `alchemy` command to `selljunk` (converts
  inventory to gold — not related to player alchemy).

---

## 2026-04-03 — Manifestation, Companions, Necromancy, Elementals, New Zones

### New Content
- New hidden areas have been added to the world. Sharp-eyed
  adventurers may discover passages others have overlooked.
- A reclusive figure lives off the beaten path. Not everything
  is as it appears — tread carefully.
- Lockpicks and disarm kits now available from certain merchants.
- Crafters can forge superior tools at high skill levels.
- Powerful caster equipment can be found by those who earn it.

### New Mechanics
- **Defuse command** — disarm traps on locks before picking.
  Requires a disarm kit. Higher tier kits improve success.
- **Flee rework** — flee is now an opposed roll (Dex+skullduggery
  vs Dex+unarmed-combat). Rogues are better at escaping.
  Can't flee while grappled. Prone halves flee chance.
- **Fist weapons** — new weapon subtype using unarmed-combat skill.

### Quality of Life
- `idea` is now an alias for `suggest`.
- `disarm` is now an alias for `defuse`.
- `lockpick` and `pick` are aliases for `picklock`.
- Companions prevent sneaking — dismiss before stealth.
- Companion corpses cannot be raised by necromancy.

### Bug Fixes
- AOE harm spells no longer damage the caster or their companions.

### New System: Manifestation Skill
A new charisma-based skill governing summoning, conjuring, charming,
and raising undead companions. Manifestation spells use Charisma
instead of Willpower for fold rate and discovery.

### New System: Unified Companions
Pets, summoned creatures, conjured elementals, charmed mobs, and
raised undead all share a unified companion system. Summoned,
conjured, and raised companions persist across restarts. Charmed
companions are temporary — they don't survive server restarts.
All companions show in the vitals panel, respond to autoassist,
and can be buffed with help spells.

- `companion` / `companions` — view companion vitals and stats
- `dismiss` — release a companion (warning: full betrayal)
- `assess` — study a corpse for necromantic potential
- `{pet_hp}`, `{pet_sp}`, `{pet_cp}` prompt tokens

### Necromancy (6 undead types)
Raise undead from corpses. Stronger corpses support more powerful
types. Power scales 50/50 from caster stats and corpse strength.
- Skeleton, Zombie, Wraith (caster), Spectre (conviction caster),
  Vampire (life drain bite), Flesh Golem (absorbs corpses)

### Conjure Elementals (5 types)
Conjure elemental companions from nothing. Very high conviction
cost — conjuring a magma elemental drains nearly your entire pool.
- Water (tank), Earth (bash), Air (evasive), Fire (return damage),
  Magma (bash + return damage, skill gate 60)

### Charm Spell
Opposed roll (Charisma+manifestation vs Willpower+statpool%) to
convert hostile mobs into companions. Harder against targets in
combat. Duration-based with diminishing re-rolls — your hold
gradually weakens until it breaks or you reassert control.

### New Combat Mechanics
- **Return damage** — fire/magma elementals reflect melee damage.
  Also available via equipment and buffs (battlerager armor, etc.)
- **Natural bash** — earth/magma elementals bash without shields
  ("crushing slam" instead of "shield bash")
- **Grapple immunity** — wraiths, spectres, air and fire elementals
  can't be grappled or grapple others
- **Vampire bite** — life drain special attack

### Aggro Rework
Centralized aggro state management fixes multiple companion combat
bugs. Players now properly retarget when companions kill their
target, when targets flee, and when new threats appear.

### Bug Fixes
- Enchanting target search broken by multi-word recipe names
- Conditions display showed total duration instead of remaining
- Infinite gold exploit — merchants pay from own gold pool
- Companion duplication on browser refresh
- Summon species corrections (were using rodent stats)
- Pack flee excludes companions
- Stale aggro from companion kills
- Web client vitals panel resizes with companion rows

### Balance
- Melee skill progression 0.20 → 0.15 (auto-attack now works)
- Spell damage scale 1.6 → 1.2 (progression provides natural scaling)
- Merchant stats buffed (85-150 statpool, 50-300g gold)
- Corpse decay 1 hour → 4 hours (for necromancy)

## 2026-04-02 — Command Unification + Bug Fixes

### Command Unification (feature/command-unification)
Major architectural rework unifying player and mob command systems
through shared core logic. Both sides now call the same underlying
actions for all major game commands.

**Shared Actor System:**
- Actor interface in `internal/actions/` abstracts over players
  and mobs. Shared actions operate on either actor type.
- Atomic transfer primitives (TransferItem, TransferGold) with
  rollback prevent item duplication and loss.
- Registry audit at startup warns about unintentional command gaps.

**Unified Commands:** say, emote, drop, remove, equip, get, give,
go, bash, kick, trip, grapple, shoot, attack, cast, sneak, craft.

**Combat Parity:**
- Kick now selects stomp/knee variants for mobs (position-aware).
- Trip uses tailsweep for mobs with tail mutation.
- Shared combat helpers (target resolution, cooldowns, analytics).

**Progression Parity:**
- Mobs now advance stats and skills from combat, casting, crafting.
- Player auto-attack melee progression was broken (never fired) —
  now works correctly.
- Caster mobs discover new spells as spellcasting skill increases.
- Mob sneak uses opposed rolls instead of auto-succeeding.

**Mob Crafting:**
- Mobs can now craft items via the shared craft system.
- Crafting completion fires skill progression for mobs.

### Fixes
- **Hidden mob perma-stealth:** Root cause found — permabuff system
  re-added Hidden buff after every Validate(). Fixed with
  RemovePermaBuff + proper combat loop integration.
- **Hidden mob surprise attacks:** Mobs properly get [SURPRISE ATTACK]
  when ambushing from stealth. Hidden buff clears after first strike.
- **Duplicate "prepares to fight" message:** Suppressed when mob
  re-attacks the same target.
- **Sneak in combat:** Blocked for both players and mobs — sneaking
  mid-combat doesn't make sense and caused perma-hidden bug.
- **Conditions duration display:** Was showing total duration instead
  of remaining rounds (swapped return values).
- **Infinite gold exploit:** Merchants now pay from their own gold
  pool when buying items. Refuse if they can't afford it.
- **Defense hint:** Now points to `help defense` instead of a
  nonexistent `defense` command.

### Balance
- Melee skill progression reduced from 0.20 to 0.15 — the bump
  was compensating for broken auto-attack progression (now fixed).
- Spell damage scale reduced 25% (1.6 → 1.2) — progression now
  provides natural scaling.
- Merchants buffed: higher stats (85-150 statpool), gold reserves
  (50-300g), Siv armed with a dagger.

## 2026-04-02 — Bug Fixes & Polish

### Fixes
- **Enchantment idle bug:** Chrysalis enchantments (honed edge, etc.)
  no longer progress while idle. They now only tick during combat.
- **Web client side panels:** Map, Communications, and Vitals
  windows now resize and reposition dynamically when the browser
  window is resized (both horizontally and vertically). Vitals
  no longer gets cut off on smaller screens like laptops.
- **Small screen support:** Side panels are hidden entirely on
  very small screens (phones/small tablets under 768px) to keep
  the terminal usable.

### Content
- **help equipment:** New help file covering all equipment slots,
  back slot trade-off (cloaks vs backpacks), belt slot trade-off
  (belts vs bandoliers), and the component bag system.

## 2026-04-01 — Quest Engine

### New System: Quest Engine
A complete YAML-driven quest engine that replaces JavaScript
scripts for all quest logic. Quests are now defined entirely in
data files with declarative triggers and conditions.

- **9 event types:** room_enter, room_interact, item_gain,
  item_give, mob_death, skill_use, command, dialogue,
  quest_granted (for chaining steps automatically).
- **Trigger actions:** grant quest tokens, give/consume items,
  send text, NPC dialogue sequences, teleport, spawn mobs,
  teach spells, apply buffs, set quest flags.
- **Quest flags:** branching quests track which path the player
  chose. Flag-gated dialogue shows different content per path.
  Undeclared flags panic at startup to catch typos early.
- **hint command:** type `hint` for guidance on your current
  quest step. Hints give explicit directions and next actions.
- **Verbose quest debugging:** admins can enable per-player
  quest debug logging with `questdebug <player>`.

### All Quests Ported (1-16)
Every quest in the game now runs through the quest engine:
- **Quest 1 (Sanctum Trials)** — full tutorial with ceremony
  sequences, mutation grant, shopping/equip/combat/magic steps.
- **Quest 2 (Warren Compact)** — salve delivery to tunnel shaman.
  Mobs become peaceful after quest completion.
- **Quest 3 (Scholar's Collection)** — dual-item delivery with
  flag tracking for partial completion.
- **Quests 4-7** — item delivery and combat quests across
  Dustwalk Road, Watchers Crossing, and Thornwall Outskirts.
- **Quest 8 (Missing Person)** — investigation quest in Thornwall.
- **Quest 9 (Tithe Audit)** — ledger delivery to Priest Olen.
- **Quest 10 (Drowning Post)** — protection notice to Velk.
- **Quest 11 (Windwarden's Dilemma)** — opposed branching quest
  with quest flags. Choose Sylara or Rhett; the other dismisses
  you. Flag-gated followup quests (12 or 13).
- **Quests 12-13** — path-exclusive followup quests (Covenant
  vs Extraction) gated by Q11 branch flag.
- **Quest 14 (The Undertow)** — 6-step dungeon crawl with cellar
  gate, tally stick discovery, strongbox key/open interaction,
  and bribe ledger delivery. Full room_interact support.
- **Quest 15 (Peddler's Freight)** — crate delivery with combat
  or diplomacy paths.
- **Quest 16 (Herbalist's Shortage)** — dual-path herb delivery
  with bypass for players who explore first.
- **Quest 17 (Empty Cottage)** — converted to lore discovery
  (no longer a tracked quest).

### Bug Fixes
- **Quest re-grant prevention** — fixed 18 dialogue nodes across
  15 files where completed quests could be re-offered. Added
  runtime validation that warns if a quest-granting node is
  missing its end-token exclusion.
- **Quest hints improved** — all quests now give explicit
  step-by-step directions with cardinal directions and counts.
- **Dialogue hints** now display as narrator text, not NPC speech.
- **Branching quest dismissals** — wrong-path players get clear
  rejection instead of confusing keyword matches.
- **Shadow Realm combat trap** — fixed a bug where players could
  get stuck in the Shadow Realm with stale combat state after
  the warden-bandit alliance fight.
- **False skill-up messages** — skill progression messages no
  longer fire on critical failures or first mob kills when no
  real skill gain occurred.
- **Alchemy recipe cleanup** — removed legacy duplicate starter
  recipes that confused new players in the tutorial. Tutorial
  now uses healing salve instead of removed healing poultice.

### Balance
- **Moon phase effects doubled** — full/new moon bonuses and
  penalties are now more noticeable.

### Migration
- Players on removed quest steps are automatically reset to
  "start" on server startup. Quest 17 progress removed entirely.
- Quest 11 branch flags inferred from Q12/Q13 progress for
  existing players.
- Legacy healing poultice and stamina draught auto-converted to
  new alchemy equivalents.

---

## 2026-03-31 — Salvage System

### New Feature: Salvage
Break down crafted items and tagged salvageable items to recover
crafting materials with the new `salvage` command.

- **New skill: Salvage** — standalone Perception-based skill in
  the "scavenger" profession alongside Search. Recovery chance
  scales with skill via a sqrt curve (15% at novice, up to 85%
  at master). Each ingredient is rolled independently.
- **Recipe reverse-lookup** — any item produced by a crafting
  recipe can be salvaged at the matching station for free.
- **Salvage kit** — sold by Fence Dealer Siv in Thornwall's back
  alleys for 1g. Allows salvaging anywhere without a station.
  Consumed on each use.
- **Tagged items** — non-crafted items can be marked salvageable
  with `salvage_returns` on their item spec. Always requires a
  salvage kit.
- **Multi-round activity** — salvage duration scales with
  ingredient value (1-5 rounds). Interrupted by combat.
- **Item always consumed** — even if no materials are recovered,
  the item is destroyed.
- Type `help salvage` in-game for full details.

---

## 2026-03-31 — Bug Fixes & QoL

### Features
- **ASCII Charset Mode:** `set charset` toggles between UTF-8 and ASCII
  display. Legacy clients (zMUD etc.) that show garbled box-drawing
  characters can switch to clean ASCII mode. Persists across sessions.
- **Mutation Help Files:** All 40 mutations now have individual help
  pages (`help healing-gel`, `help extra-arms`, etc.).

### Bug Fixes
- **Skill progression messages fixed:** Critical hit "technique improves"
  messages were firing on every crit regardless of whether the skill
  actually advanced. Now only shows when a real gain occurs.
- **Harm spell exploit closed:** Casting harm spells with no target no
  longer grants free spellcasting progression.
- **Harmful buffs trigger aggro:** Spells like Nerve Disruption that
  apply debuffs now properly start combat, matching damage/dot/knockdown
  behavior.
- **Tutorial directions corrected:** Directions to the Training Yard
  now correctly say north-then-east (was "northeast").
- **Removed misleading combat-end message:** The generic "rage subsides"
  text no longer appears after every kill.

### Balance
- **Combat skill progression bumped:** Weapon-combat and unarmed-combat
  progression rate increased from 0.12 to 0.20. These skills were
  advancing too slowly relative to other skills.

---

## 2026-03-30 — Alchemy Rework (Phase 1-3)

### Alchemy Overhaul
- **Potion Aging:** Potions now age through five phases (Fresh →
  Fermented → Peak → Declining → Spoiled). Peak potions are 30% more
  potent. Spoiled potions cause nausea and triple toxicity.
- **Bottle Tiers:** Four bottle types control aging speed. Clay flask
  (ages 3x faster, cheap), glass vial (baseline), sealed phial (half
  speed, jewelcrafting), crystalline decanter (quarter speed, advanced
  jewelcrafting).
- **Toxicity System:** Every potion adds toxicity. Exceed your limit
  and your body rejects the brew. High toxicity causes stat penalties.
  Toxicity decays naturally over time.
- **Craft Skill Matters:** Higher alchemy skill at brew time means
  stronger, longer-lasting potions that age slower.
- **Skill-Based Detection:** Examining potions reveals aging info
  based on your alchemy skill. Novices can't tell fresh from spoiled.

### New Potions (21 recipes)
- **Pool Regen (7):** Healing salve, stamina tonic, conviction
  draught, warrior's brew, preacher's tincture, windrunner draught,
  elixir of renewal.
- **Combat/Utility (10):** Ironhide brew, mindshield elixir,
  veilguard tonic, stone stomach, cat's eye draught, swiftfoot
  essence, berserker elixir, silver tongue oil, battle trance,
  purging draught.
- **Progression (4):** Essence of growth, savant's infusion, mutagen
  brew, chrysalis catalyst. These accelerate character development
  but reserve portions of your resource pools.

### Potion Bandolier
- New belt-slot item that auto-routes potions and reduces their
  weight. Two tiers: leather (6 slots, 30% weight reduction) and
  reinforced (12 slots, 40% weight reduction). Craft via tailoring.

### New Materials
- **Moonpetal** — rare forage, night only.
- **Veilbloom Petal** — very rare forage on the steppe.
- **Serpent Venom Sac** — drops from river lurkers and blind stalkers.
- **Ironbark Shaving** — uncommon forest forage.
- Clay flask sold by Apothecary Voss.

### Consumption Rework
- Drinking a potion now checks toxicity before consuming. If you'd
  exceed your maximum, the potion is rejected.
- Aging phase affects potency: peak potions last 30% longer, declining
  potions are weaker, spoiled potions cause nausea + 3x toxicity.
- Craft skill at brew time scales potion duration (skill 20 = +20%).
- Bottle type is stamped on the potion at craft time, determining its
  aging speed for its entire lifecycle.

### Maker's Mark
- Skilled crafters (skill 30+) now leave their name on items they
  craft. Examine a crafted weapon, potion, or piece of armor to see
  "Made by {name}." Purely cosmetic — does not affect stacking.

### QoL
- Spoiled potions display as "(turned)" in inventory for alchemists.
- Potions in bandolier show in a dedicated "Potions:" section.
- Drink command pulls from bandolier first (oldest potion).
- Five new alchemy-related gameplay tips in the hints rotation.
- Old potions and recipe knowledge auto-migrate on login.

### Bug Fixes
- **Velk bribe ledger quest:** Fixed quest getting stuck at 83%.
  The dialogue was still asking for the ledger after it had been
  given. Players with the stuck quest should now be able to complete
  it by talking to Velk.
- **Sylara spirit fetish spell:** Fixed "You need a spirit fetish"
  error when the fetish was in the component bag. Spirit fetishes
  now stay in the regular backpack where the spell can find them.
- **Text wrapping:** Say, shout, whisper, emote, and party chat
  now wrap the full message (including speaker name) at 80 chars
  instead of wrapping text alone at 65 then prepending the name.
- **zMUD compatibility:** Fixed display flashing for legacy MUD
  clients that don't support GMCP. The server no longer sends GMCP
  data to clients that haven't completed the GMCP handshake.
- **Description wrapping:** Player and NPC descriptions no longer
  double-wrap with orphaned words. Descriptions are stored raw and
  wrapped once at display time. Existing player descriptions are
  auto-migrated on login.
- **Floor item stacking:** Identical items on the ground now display
  with (xN) count instead of separate lines.
- **Vendor room clutter:** Removed crafting materials baked into
  7 vendor/crafter room templates that respawned every restart.
- **Drop all:** No longer drops your gold. Use "drop N gold" to
  drop gold explicitly.

---

## 2026-03-30 — Mutations, Balance, Documentation & QoL

### New Mutations
- **Chameleon Skin** (rarity 7) — +30 stealth bonus, +10 dodge.
  Costs charisma and natural armor. Conflicts with thick-hide.
- **Tail** (rarity 8) — Adds Tail equipment slot, disables Legs
  slot. Reskins trip to tailsweep (better damage and knockdown).
  Three tail attachments: weighted cap, spiked band, bladed sheath.

### Stealth Improvements
- Characters emitting light have their sneak score halved.
- Moving while sneaking costs 50% more stamina.
- Hidden mobs now get surprise attack on their first strike.

### Spell Duration Scaling
- All spell durations now scale with fold count, spellcasting
  skill, and willpower via universal formula.
- Higher-fold spells naturally last longer. Investing in willpower
  and spellcasting extends everything.

### PowerScore Rework
- Skills are now a major factor (sqrt of total ranks × 25).
- All three resource pools count (HP + SP×0.5 + CP×0.5).
- Mutations contribute 20 points per level.
- KD ratio replaces raw kill count (kills/deaths × 10, cap 50).
- Magic/conviction offense normalized against physical.
- Defense weighted 3× more heavily.

### Defense Balance
- Dodge effectiveness 0.97→0.95, Parry 1.0→0.97, Block 1.02→1.05.
- New clinch defense penalties: dodge 0.80, parry 0.83, block 0.85.
- New grounded defense penalties: dodge 0.75, parry 0.77, block 0.80.
- Prone dodge/parry penalties 0.95→0.93.

### New Commands
- **afk** — Manual AFK toggle with optional message. Shows (AFK)
  next to your name in the room. Auto-clears on any input.
- **setdesc** — Set your own character description.

### Crafting
- Craft list now shows recipe completion tier per skill and overall.
- Subcomponent recipe thresholds lowered (steel ingot, chain links,
  chrysalis setting).

### Documentation
- Help files for all 39 spells, 47 recipes, and 4 combat skills.
- Completeness tests ensure new content always has help files.
- 15 new gameplay tips added to the hint rotation.

---

## 2026-03-29 — Combat, Stealth & Spell Balance

### Kick Rework
- **Kick** is now a powerful unarmed strike (damage doubled from 0.40 to
  0.80). Three automatic variants based on combat position:
  - **Kick** (standing target): 35% knockdown chance.
  - **Stomp** (prone target): 1.20x damage, bypasses half armor,
    extends prone duration. The payoff for knocking someone down.
  - **Knee** (grapple, in control): 1.0x damage, works in clinch/ground.
- `stomp` and `knee` are command aliases for `kick`.

### Opening Fights with Special Moves
- Kick, bash, trip, grapple, and taunt can now initiate combat by
  naming a target (e.g., `kick bandit`). No longer requires attacking
  first.

### Stealth System
- Players now detect hidden mobs when entering a room via opposed
  Perception+Search vs Dex+Skullduggery roll.
- Rogue NPCs added: Blind Stalker, Pale Lurker, Warren Scout, Tunnel
  Lookout, and Goblin Scout spawn hidden and ambush on entry.
- Thornwall Highwayman, Smuggler Runner, and Torvan Cresk use tactical
  combat stealth.

### Caster NPCs
- Elder Saris, Priest Olen, Geomancer Rhett, and Windwarden Sylara now
  have spellbooks and cast buff spells while idle. Attack them and
  they fight back with appropriate magic.

### Buff/Ward Spell Rework
- **Shield spells** now scale by spell magnitude. Conviction Ward is
  75% strength (quick/cheap). Chrysalis Cocoon is 125% strength and
  grants magical/conviction mitigation. Both last 2.5x longer.
- **Iron Will** now provides magical and conviction damage mitigation
  alongside the willpower boost. Lasts 50 rounds (was 8). Costs more.
- **Chrysalis Haste** costs more but lasts twice as long.
- **Vital Surge** regen lasts 3x longer.
- **Empathic Shroud** no longer cancels on entering combat.
- **Veil Sight** now grants see-hidden (was incorrectly giving light).
- **Skill Attunement** and **Mutation Catalyst** last 10x longer but
  cost 3x more conviction.
- All debuffs (Nerve Disruption, Mind Fog, Sensory Overload, Psychic
  Anchor) last 50% longer.

### New Commands
- **reply** — Whisper back to the last person who whispered to you.
- **rep/report** — Broadcast your vital bars to the room, party, or
  a specific player.
- **setdesc** — Set your own character description.

### Stat Progression
- Taking a critical hit now triggers stat progression: physical crits
  improve vitality, magical crits improve willpower, rhetoric crits
  improve charisma.

### Balance
- Taunt damage +50% (RhetoricDamageScale 2.0 → 3.0).
- Spell damage -14% (SpellDamageScale 1.85 → 1.6).
- Subcomponent recipe discovery thresholds lowered: Steel Ingot 10→4,
  Chain Links 15→7, Chrysalis Setting 15→7.

### Other
- Spells list now sorted by fold count (simplest first).
- Leaderboard expanded from 10 to 20 entries.
- 4 new tailoring recipes: Leather Backpack, Reinforced Travel Pack,
  Artisan's Satchel, Master's Component Case.
- Component bag capacities increased (20/40/75).
- Apothecary Voss now sells alchemy ingredients.

---

## 2026-03-29 — Equipment Slot Expansion + Component Bags

### New Equipment Slots
- **Wrist** (x2) — Bracelets and bracers now have their own slots
  instead of using the ring slot. Existing bracelet items have been
  updated.
- **Shoulders** — Pauldrons, mantles, and shoulder armor.
- **Back** — Cloaks for stats, or backpacks that reduce the effective
  weight of your carried items. Choose wisely.
- **Second Ring** — Two ring slots instead of one.
- **Component Bag** — A dedicated bag for crafting materials. Materials
  auto-sort into it on pickup. Use `sort` to migrate existing
  materials. Buy a starter pouch from Weaver Maren in Thornwall.

### Extra Arms Mutation — Levels 3-4
- The Extra Arms mutation can now reach levels 3 and 4, granting up
  to four additional arms (six total weapon slots).
- Each extra arm comes with an extra wrist slot for bracelets.
- Higher levels impose steeper charisma penalties and aggro, with
  diminishing dexterity returns.
- Combat hit penalties scale: +20 per arm beyond your offhand.

### Component Bag System
- Crafting materials with the `is_component` flag auto-route to your
  component bag on pickup and purchase.
- The `sort` command moves existing materials from your backpack into
  the bag.
- Crafting consumes from the component bag first, then your backpack.
- Component bags reduce the effective weight of their contents.

### Bug Fixes
- Extra arm weapons now correctly count toward carried weight.
- Bracelet items correctly equip to wrist slots instead of ring.
- Cloaks moved from neck slot to back slot (automatic migration
  on login for existing characters).

---

## 2026-03-29 — Combat, Spell & Crafting Fixes

### Spell Fixes
- **Sparks** now correctly hits all enemies in the room (was only
  hitting one target despite being an area spell).
- **Mend All** now actually heals (was missing effect type data).
- **Hemorrhagic Wave** rebalanced: folds 10→20, magnitude 300→225.
  Still powerful AoE but no longer trivializes encounters.
- **Healing spells can now target downed players**, enabling
  revive-style healing like Chrysalis Aid. Harm spells skip
  downed players.
- **Self-targeting blocked** for harm spells — Conviction Spike
  and Nerve Disruption can no longer be cast on yourself.
- **Player-targeted harm spells** now deal damage and trigger
  reciprocal aggro (previously did nothing).
- Pet damage messages no longer duplicate in same-room combat.

### Crafting Fixes
- **Skill level-up messages** no longer repeat on every successful
  craft. The "Your X skill reaches Y!" message only appears when
  your skill tier actually increases.
- **Recipe discovery** now filters by the skill you're currently
  crafting. No more learning enchanting recipes while blacksmithing.
- **Casting and sneaking blocked while crafting.** Moving to another
  room cancels the active craft.

### Other Fixes
- **Title command** no longer shows raw numbers. Mutation load and
  skill progress use descriptive labels (fledgling/seasoned/etc).
- **Apothecary Voss** now sells alchemy ingredients instead of
  enchanting binding paste.

---

## 2026-03-29 — Critical Fixes + Inventory Rework

### Critical Bug Fixes
- **Death loop fix**: Players can no longer get permanently stuck
  in the Shadow Realm with stale combat state. Root cause fixed
  (mobs could re-aggro dead players), plus safety net and escape
  hatch so the portal always works.
- **Spell scripts now work for players**: Fold Anchor, Chrysalis
  Aid, Summon Steppe Spirit, and other script-based spells were
  silently broken — onMagic/onCast/onWait callbacks never fired
  for player casts. All three hooks are now wired into the cast
  pipeline.
- **Fold Anchor split**: Now two spells — `fold-anchor` (set) and
  `fold-recall` (teleport back). Players who knew fold-anchor
  automatically receive fold-recall on login.
- **Quest spell rewards**: Quests can now teach spells on
  completion. The Warden's Covenant (quest 12) now properly
  grants Summon Steppe Spirit.
- **Fetish gating**: Windwarden Sylara no longer gives unlimited
  spirit fetishes. If you already have one, she refuses.

### Inventory Rework
- **Diku-style disambiguation**: Use `3.dagger` or `dagger#3` to
  target a specific item when you have duplicates. Use `all.item`
  with get/drop to affect all matching items (e.g., `drop all.potion`).
- **Inventory stacking**: Identical items now group together with a
  count, e.g., `iron ingot (x5)`. Items with different enchantments
  remain separate.
- **Equipped item targeting**: `look` and `identify` now search
  your backpack and equipment as a single pool. You can examine a
  wielded weapon without unequipping it — use `look 2.dagger` to
  reach the equipped one when a duplicate is in your pack.
- **Encumbrance display**: Carrying capacity has been rebalanced.
  The inventory command now shows a colored encumbrance tier
  (light / moderate / heavy / overburdened / crushed) instead of
  raw weight numbers. Add `{enc}` to your prompt to track it at
  a glance (`help set prompt`).
- **Multi-buy**: `buy 5 iron ingot` purchases multiple copies in
  one command. Stops early if you run out of gold or can't carry
  any more.
- **Enchanting targeting**: `craft <recipe> <item-name>` lets you
  choose which item to enchant. Works on equipped items too. Shows
  a numbered list when multiple targets match.
- **Look direction fix**: `look n` no longer matches inventory
  items when no north exit exists.

### Balance
- Carry capacity reduced ~78% (now Strength × 0.65, configurable).
  Being overweight costs more stamina to move and reduces combat
  swings.

## 2026-03-18 — Skullduggery Skill + Tutorial Fix

### New Skill: Skullduggery
The old `stealth` skill has been consolidated into **skullduggery**,
a full rogue toolkit with seven sub-commands:

- **sneak** — hide using opposed rolls (Dex+skill vs observers'
  Perception+search). Empty rooms auto-succeed. Party excluded.
- **steal** — take gold/items from NPCs or containers. Being hidden
  improves your chances. Replaces the old pickpocket command.
- **plant** — slip items onto NPCs or into containers unnoticed.
- **shadow** — tail a target between rooms while hidden (rank 2+).
  Room-entry detection checks on each transition.
- **surprise attack** — automatic extra crit hit when attacking from
  stealth. Swings all weapons with stacking hit penalties. Party
  auto-assist triggers coordinated ambushes.
- **picklock** — existing minigame, now gated behind skullduggery
  rank 1.
- **defuse** — trap disabling stub for future content (rank 3+).

### Stealth Detection Rework
- Hidden players are now rolled against when entering rooms
- New arrivals roll to spot hidden occupants in the room
- Party members excluded from all detection checks

### Stealth & Movement Improvements
- Hidden players skip room onEnter scripts (NPCs no longer greet
  you when they can't see you)
- Sneak buff now applies immediately (no tick delay before moving)
- Per-weapon surprise attack messaging shows each weapon's hit
  and damage individually

### Quality of Life
- MOTD now displays in a visible bordered box on login
- Skill-gated commands show "You aren't advanced enough at
  skullduggery for that" instead of "command not found"
- Updated help files for steal and plant with clear syntax and
  examples
- Added missing alchemy_bench station to Apothecary Lane (room 471)
- Added hidden buff (ID 9) to dogmud world buffs (was missing)

### Bug Fixes
- Tutorial casting step now accepts spell ID shortcuts and aliases
  (e.g., `conviction-spike echo` works, not just
  `cast conviction-spike echo`)
- Existing characters auto-migrate stealth skill to skullduggery
  on login

## 2026-03-17 — Bug Fixes, Hidden Object Discovery, Identify Spell

### Legacy Stat Scaling Fixes
- Map command perception thresholds rescaled for 100-baseline
  stats (was 25/50/75, now 110/135/175). New characters start
  at tier 1 zoom instead of getting max zoom immediately.

### New Spell: Identify
The old `inspect` command has been removed and replaced with
the **Identify** spell (Mental school).

- Cast `identify <item>` to reveal an item's properties using
  descriptive language (no raw numbers shown to players)
- Works on items in your backpack or currently equipped
- Costs 20 conviction, 3 folds to cast, 30-round cooldown
- Merchants still offer `appraise` as a non-magical alternative

### Appraise Rework
- Appraise now shows full item details (previously capped at
  tier 3). All output uses descriptive language instead of raw
  numbers.

## 2026-03-17 — Bug Fix Day + Hidden Object Discovery System

### Bug Fixes (9 issues from playtesting)
- Conviction regen bumped to 2% per tick (matches health/stamina)
- Removed legacy tame-on-kill messages (taming now uses spells)
- Fixed disarm crit triggering on unarmed/disabled-slot targets
- Fixed misspelled commands showing "can't do that in combat"
  instead of "command not recognized"
- Fixed 2H weapon + extra arms exploit (extra arm slots now
  cleared when equipping a two-handed weapon)
- Fixed fold-anchor recall failing due to type mismatch
- Fixed gossip system — NPCs now report mob kills and player
  mutations (event buffer was starving for events)
- Fixed bleedout test to match current rate (2 per tick)
- Added `{attack}` token for defense messages (resolves to
  "strike" when attacker is unarmed)

### New Feature: Hidden Object Discovery
Rooms can now contain hidden nouns and hidden containers that
players must actively discover using the search command.

- **Hidden nouns** — invisible until found via search. Once
  discovered, they appear in the room description and respond
  to `look <noun>` permanently for that character.
- **Hidden containers** — function like normal containers but
  are invisible until discovered. Locks still apply after
  discovery.
- Discoveries persist permanently per-character.

### Skill Consolidation: Search
The tracking and foraging skills have been merged into a single
**Search** skill governed by Perception.

- `search`, `track`, and `forage` all progress the Search skill
- All three commands now use gaussian dice rolls (Perception +
  Search skill bonus) instead of hard stat thresholds
- Forage difficulty varies by biome (farmland is easiest,
  cliffs are hardest)
- Existing players: Search rank = max(tracking, foraging).
  No progression is lost.

### Balance
- Extra-arms mutation restricted to species with arm slots
  (no more wolves with extra arms)
- Search skill progression only fires when there's something
  undiscovered to roll against (prevents AFK botting)

## 2026-03-14 — Zone Expansion, Spell Merge, Coordinate System

### New Zone: Marches Spur Road
A new 15-room zone connecting Watchers Crossing south to the Ashwick
Crossroads — the first road into the wider Windward Marches.

- **15 rooms** from scrubland through farmland to a waypoint inn and
  crossroads junction
- **The Broken Yoke Inn** — social hub with gossiper NPCs relaying
  world events
- **Peddler Malk** — road merchant and quest giver at a camp along
  the spur
- **Quest: The Peddler's Overdue Freight** — find a stolen freight
  crate. Solve it through combat (clear the bandit barn) or diplomacy
  (negotiate a toll with the bandit leader). Multiple breadcrumbs and
  elephant-path coverage.
- **Bandit Leader encounter** — non-hostile with a 5-round dialogue
  window before she attacks. Talk fast or fight.
- **Wildlife**: scrub coyotes, feral hogs, field sparrows, farm cats

### New Zone: Ashwick
Maren's home hamlet from the novel, 20 rooms east of the Ashwick
Crossroads. A quiet farming village with secrets beneath the surface.

- **20 rooms** — hamlet proper (central green, chapel, farmstead,
  ritual circle, well, Delia's cottage) plus forest outskirts
  leading into deep woods
- **Delia the herbalist** — quest giver and alchemy crafting station
- **Deacon Ferris** — lore NPC with quest-gated deeper dialogue
- **The Forager (Sev)** — a hollow person hiding in the woods,
  mirroring the novel's themes of identity and concealment
- **Quest: The Herbalist's Shortage** — someone is harvesting
  Delia's herbs. Negotiate with the forager or find an alternate
  source in a hidden Chrysalis-touched grove.
- **Quest: The Empty Cottage** — explore Maren's abandoned family
  home. Push a loose hearthstone to find a hidden letter mentioning
  "the hill" and "Voss in New Plymouth." Study a recipe page from
  the bedside table to advance your foraging skill.
- **Novel breadcrumbs** throughout — scorch mark on the ritual
  circle, inner orbit symbol at the well and chapel, the cottage's
  empty shelves and cold hearth. Layered discovery rewards
  attentive players without frontloading spoilers.
- **Wildlife**: timber wolves, briar hawks, forest foxes, village
  chickens, a cottage mouse

### Spell Changes
- **Fold Anchor + Fold Recall merged** into a single toggle spell.
  Cast once to set an anchor, cast again from elsewhere to teleport
  back. No more needing to learn two spells for one mechanic. Existing
  players with Fold Anchor gain recall automatically.
- New dedicated help template for Fold Anchor explaining both modes.

### Cartesian Coordinate System
- All 224 existing rooms now have hidden `coord` fields (x, y, z)
  for spatial validation
- Full coordinate map at `docs/coordinate_map.md`
- **3 geometry overlaps fixed** in Sanctum Basin and Ironwind Steppe
  where rooms occupied the same coordinate
- Cartesian consistency rules added to zone expansion standards

### Bug Fixes
- Fixed steppe rooms 3032/3082: replaced JS quest item scripts with
  native container-based spawns
- Removed extra mob spawn from goblin camp room 3070
- Deleted stale instance saves that were overriding template edits

### Infrastructure
- Zone expansion plan (ZONE_EXPANSION.md): 22 zones, ~600 rooms
  planned across the Windward Marches
- Geography aligned to novel canon (What the Moons Keep)
- AI player default host updated to dogmud.org

---

## 2026-03-05 — Ironwind Steppe Rebuild, Quests & Ecosystem AI

### Ironwind Steppe Zone Rebuild
The entire Ironwind Steppe zone was rebuilt from scratch on a clean
cardinal grid with proper reciprocal exits throughout.

- **Rebuilt entry area** (rooms 3000-3009) on a clean cardinal grid
- **Sagebrush Flats** expansion (3010-3015, 3018) with ambient wildlife
- **Northern wolf/hawk territory** (3019-3023) with predator encounters
- **Hollow and boar/viper area** (3024-3028) with burrowing wildlife
- **Ironwind Ridge column** and northern steppe edge (3029-3033)
- **Upper ridge** — nesting ledge to summit (3034-3038)
- **East ridge descent** — alcove to overlook (3039-3043)
- **Dry creek system** and ridge descent (3044-3048)
- **Creek basin depths** — undercut bank to boar wallows (3049-3053)
- **Lower creek basin** — junction to basin south end (3054-3058)
- **Basalt coulee system** east of creek basin (3059-3063)
- **Deep coulee goblin territory** (3064-3068)
- **Goblin camp interior** and coulee south exit (3069-3073)
- **Wolf Run** and eastern coulee edge (3074-3078)
- **Deep Wolf Run** and wolf ravine east column (3079-3083)
- **Lower wolf territory** (3084-3088)
- **Boar wallow column** and eastern grassland (3089-3093)
- **Mudflat/boar territory** and drinking pool (3094-3098)
- **Cave system** entrance through deepest chambers (3099-3114)

### Quests
- **Quest 12 audit** — Sylara now grants quest start directly,
  removed unnecessary Kael checkpoint that could brick progression
- **Quest 14: The Undertow** — new smuggler tunnel quest beneath
  the Drowning Post tavern in Thornwall City

### Ecosystem AI
- **Species-based pack behavior** — mobs now ally and flee based on
  shared species (SpeciesId) instead of broad group tags. Wolves pack
  with wolves, not with squirrels that happen to share a group tag.
- **Predator-prey combat** — `HatesMob()` rewritten to use species
  names. Added natural predator-prey hatred across the ecosystem:
  - Canines (wolves, foxes, dogs) hunt rodents and boars
  - Raptors (hawks, eagles) hunt rodents and serpents
  - Felines hunt rodents and insects
  - Serpents hunt rodents and insects
  - Arachnids (spiders, scorpions) hunt insects
  - Boars defensively attack canines
  - Trolls attack most wildlife species

### Balance
- Bumped player conviction regen from 1% to 1.5% per tick

### Bug Fixes
- Fixed broken ANSI tag in Old Citadel Plaza board noun
- Fixed scrubland dog species (was reptile, now canine)

---

## 2026-03-04 — Quest Fixes, Balance Tuning & Zone Repairs

### Quest Fixes
- **Velk/Elara quest** — made dialogue discoverable and unbrickable
- **Harn/Pell delivery quest (Quest 6)** — unbricked progression
- **Removed `requires` + `expiryPeriod` quest brick** from all
  dialogue files across the game. These combinations could silently
  brick quests when player memory expired.

### Balance Tuning
- Reduced `GlobalDamageMultiplier` from 1.75 to 1.25 for less swingy
  combat
- Potion buff improvements and helpfile additions
- Temple regen and hint system improvements
- Faster bleedout timer for downed players

### Zone Fixes
- Resolved 74 broken reciprocal exits across the Ironwind Steppe zone
- Fixed spatial inconsistency in Watchers Crossing river lurker loop
- Disconnected Ironwind Steppe from Thornwall temporarily until zone
  rebuild was complete

### Features
- **Player PvE death gossip** — tavern gossip system now broadcasts
  player deaths to the gossip channel (global, not just local)
- **setmotd admin command** — admins can now set the message of the
  day in-game

### Bug Fixes
- Fixed `FindRecipeByName` to prefer exact match, preventing wrong
  recipe selection when names overlap
- Removed Area field from status template to prevent zone name
  misalignment
- Aligned status template columns with consistent 12+13 char widths
- Added missing admin commands to help list with helpfiles

---

## 2026-03-03 — Launch Day Fixes

### Major Fixes
- **ANSI tag crash fix** — prevented nested ANSI tags in noun
  highlighting that caused client crashes. Root cause fix in
  `roomdetails.go` to skip nouns already inside ANSI tags.
- **Tinymap panic fix** — used `VisibleWidth()` instead of `len()`
  for tinymap padding, preventing panics from ANSI escape sequences
  in map rendering.
- **Instance save override fix** — added `instance:"skip"` tag to
  structural room fields (exits, nouns, signs) so instance saves
  can no longer silently override template data for these fields.

### Quest & Item Fixes
- Scholar quest now accepts totem and spore sac in either order
- Added `givesItem` field to dialogue engine for NPC item handoffs
- Fixed Watchers Crossing quest items using new `givesItem` system
- Replaced removed skulduggery quest reward
- Fixed `get all <container>` command support
- Fixed leaderboard stale stats and scholar `onGive` handler

### Combat & Mob Fixes
- Made mob commands darkness-aware (mobs no longer act normally in
  pitch-dark rooms)
- Enabled wolf vs boar predator/prey combat on the steppe
- Fixed web client auto-scroll behavior

### UI & Display Fixes
- Reorganized status template into logical sections
- Fixed per-player buy/equip tracking with purchase debug logging
- Renamed 'back corner' room noun to 'alcove' to fix room 472 crash
- Removed ANSI tags from descriptions where the word is also a noun
  key
- Removed long-range exits from Thornwall City templates
- Fixed Thornwall cardinality, Brecca shop inventory, copper ring
  naming
- Web portal "Who's Online" now uses Title instead of removed
  Profession field

### Documentation
- Added deployment troubleshooting guide for git sync and Docker
  cache issues
- Added compose file warnings and port conflict troubleshooting
