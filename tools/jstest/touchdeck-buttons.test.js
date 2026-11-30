// touchdeck-buttons.test.js: guard 8 of touch arc spec 3 (#779, plan
// 3a-2): the deck report, the protocol state of section 6, the server's
// cells and levels, paging and the finger-down patch. Pure functions of
// touchdeck.js.
//
// Run:  node tools/jstest/touchdeck-buttons.test.js
'use strict';

var path = require('path');
var TD = require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'touchdeck.js'));

var failures = 0;
function check(name, got, want) {
    var g = JSON.stringify(got), w = JSON.stringify(want);
    // A value that never arrived (undefined) never passes, even against
    // another undefined: the protocol checks compare two computed values.
    if (g !== undefined && g === w) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  got ' + g + ', want ' + w);
}

var PHONE = TD.shape(344, 600, true, false);
var SIDE = TD.shape(0, 300, true, true);

// --- the deck report (section 6, P18, D40) ------------------------------------

check('P18: six characters a line at 48px and 12px labels', TD.cellCharsFor(48, 12, 0), 6);
check('P18: six at 44px with the small spacing', TD.cellCharsFor(44, 12, TD.SMALL_SPACING), 6);
check('no label size read: 0, the server sends labels whole', TD.cellCharsFor(48, 0, 0), 0);
check('upright report', TD.deckReport(PHONE, true, 6), { rows: 2, cols: 6, reserved: [], touch: true, cellChars: 6 });
check('sideways report keeps Menu\'s cell', TD.deckReport(SIDE, true, 6), { rows: 5, cols: 3, reserved: [14], touch: true, cellChars: 6 });
check('the controls off', TD.deckReport(PHONE, false, 0).touch, false);

// --- the protocol state (section 6's table; guard 8) -------------------------

var T0 = 10000;
var INTERACT = { kind: 'srv', id: 'b00000001', label: 'Interact', opens: true };
var TOP = { state: 'free', top: [{ id: 'b00000001', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }], reset: false };
function lv(seq, extra) {
    var l = { seq: seq, parent: 'b00000001', back: null, items: [{ id: 'b00000010', cell: 0, label: 'Look', aria: 'Look', kind: 'command', home: 'fixed' }],
              more: false, stay: false, state: 'free', room: 5243 };
    if (extra) Object.keys(extra).forEach(function (k) { l[k] = extra[k]; });
    return l;
}
var st0 = TD.buttonsIn(TD.deckStart(), TOP, T0);
check('the first Char.Buttons: the top, with a hold', [st0.level, st0.guardUntil], ['top', T0 + TD.DOUBLE_TAP_MS]);

var t1 = TD.tap(st0, INTERACT, T0 + 600, false, {});
check('Open sent: id, seq 1, a tap', t1.open, { id: 'b00000001', seq: 1, long: false });
var st1 = TD.afterTap(st0, t1);
check('one Open outstanding', st1.pending.seq, 1);
check('a second Open is ignored', TD.tap(st1, INTERACT, T0 + 700, false, {}).open, null);

check('a Level for another seq is dropped', TD.levelIn(st1, lv(7), 5243, T0 + 800).level, 'top');
var st2 = TD.levelIn(st1, lv(1), 5243, T0 + 800);
check('the matching Level replaces the deck', [st2.level, st2.pending, st2.srv.seq], ['srv', null, 1]);
check('a deck replacement holds every cell 500 ms', st2.guardUntil, T0 + 800 + TD.DOUBLE_TAP_MS);
check('a tap inside the hold does nothing', TD.tap(st2, { kind: 'srv', id: 'b00000010' }, T0 + 900, false, {}).send, '');

check('P2: a Level for another room is dropped, back to the top', TD.levelIn(st1, lv(1, { room: 1 }), 5243, T0 + 800).level, 'top');
check('P2: a Level for another state is dropped', TD.levelIn(st1, lv(1, { state: 'combat' }), 5243, T0 + 800).level, 'top');

var late = TD.openTimedOut(st1, T0 + 600 + TD.OPEN_TIMEOUT_MS);
check('P3: no Level within 2 s: back to the top, the seq cleared', [late.level, late.pending], ['top', null]);
check('a Level for that Open after the timeout is dropped', TD.levelIn(late, lv(1), 5243, T0 + 5000).level, 'top');
check('the timeout before 2 s does nothing', TD.openTimedOut(st1, T0 + 600 + TD.OPEN_TIMEOUT_MS - 1).pending.seq, 1);

var kept = TD.buttonsIn(st2, TOP, T0 + 2000);
check('Char.Buttons while a level is open: the level stays', kept.level, 'srv');
check('a reset sends it to the top and clears the Open', TD.buttonsIn(st1, { state: 'free', top: [], reset: true }, T0 + 2000).pending, null);
check('a state change sends it to the top', TD.buttonsIn(st2, { state: 'combat', top: [], reset: false }, T0 + 2000).level, 'top');

var look = { kind: 'srv', id: 'b00000010', label: 'Look' };
var pressed = TD.tap(st2, look, T0 + 2000, false, {});
check('an item pressed sends its id and goes back to the top', [pressed.send, pressed.level], ['b00000010', 'top']);
var stayLv = TD.levelIn(st1, lv(1, { stay: true }), 5243, T0 + 800);
var stayPress = TD.tap(stayLv, look, T0 + 2000, false, {});
check('in a stay level the level stays', stayPress.level, 'srv');
// Review M2: after a press in a stay level every tap waits for the refresh
// (the server rebuilds the level once the line has run, P1), at most the
// Open timeout; then the refresh's own 500 ms hold applies.
check('M2: a stay press holds taps until the refresh', stayPress.stayUntil, T0 + 2000 + TD.OPEN_TIMEOUT_MS);
check('M2: a second tap before the refresh does nothing', TD.tap(TD.afterTap(stayLv, stayPress), look, T0 + 2050, false, {}).send, '');
// Review M12: Menu and Back never move, so the stay wait does not hold them.
var waiting = TD.afterTap(stayLv, stayPress);
var backOut = TD.tap(waiting, { kind: 'back', id: '' }, T0 + 2050, false, {});
check('M12: Back works during the stay wait, and ends it', [backOut.level, backOut.stayUntil], ['top', 0]);
check('M12: Menu works during the stay wait', TD.tap(waiting, { kind: 'menu' }, T0 + 2050, false, {}).menu, true);
var refreshed = TD.levelIn(TD.afterTap(stayLv, stayPress), lv(1, { stay: true, items: [] }), 5243, T0 + 2100);
check('P1: the refresh with the first seq is taken', [refreshed.level, refreshed.srv.items.length], ['srv', 0]);
// P1's refresh is only the open stay level's own: its seq, its parent, and
// a level that stays; it keeps the page the player is on.
var stayOpen = TD.stateWith(stayLv, { page: 1 });
var paged = TD.levelIn(stayOpen, lv(1, { stay: true }), 5243, T0 + 2100);
check('P1: the refresh keeps the page', [paged.level, paged.page, paged.guardUntil], ['srv', 1, T0 + 2100 + TD.DOUBLE_TAP_MS]);
check('P1: a Level with the seq but another parent is dropped',
    TD.levelIn(stayOpen, lv(1, { stay: true, parent: 'b00000009', items: [] }), 5243, T0 + 2100), stayOpen);
var plainOpen = TD.stateWith(st2, { page: 1 });
check('P1: a level that does not stay takes no refresh',
    TD.levelIn(plainOpen, lv(1, { items: [] }), 5243, T0 + 2100), plainOpen);
check('M2: the refresh ends the wait with its own hold', [refreshed.guardUntil, refreshed.stayUntil], [T0 + 2100 + TD.DOUBLE_TAP_MS, 0]);
var resetWait = TD.buttonsIn(TD.afterTap(stayLv, stayPress), { state: 'free', top: [], reset: true }, T0 + 2100);
check('M2: a stale press answered by a reset ends the wait too',
    [resetWait.guardUntil, resetWait.stayUntil], [T0 + 2100 + TD.DOUBLE_TAP_MS, 0]);

check('a long press on a button without the mark is a tap', TD.tap(st0, INTERACT, T0 + 600, true, {}).open.long, false);
var longBtn = { kind: 'srv', id: 'b00000002', long: true, longOpens: true };
check('a long press on a long button opens long', TD.tap(st0, longBtn, T0 + 600, true, {}).open.long, true);

check('queue full: an Open still goes', TD.tap(st0, INTERACT, T0 + 600, false, { queueFull: true }).open.seq, 1);
check('queue full: a press is refused', TD.tap(st2, look, T0 + 2000, false, { queueFull: true }).send, '');
check('P6: a dimmed button still presses', TD.tap(st2, { kind: 'srv', id: 'b00000010', dim: true }, T0 + 2000, false, {}).send, 'b00000010');
check('P6: under mode dead nothing presses', TD.tap(st2, look, T0 + 2000, false, { dead: true }).send, '');
var cancelled = TD.afterTap(st1, TD.tap(st1, { kind: 'srv', id: 'b00000003' }, T0 + 700, false, {}));
check('P3: another press cancels the Open', cancelled.pending, null);
check('then its Level is dropped', TD.levelIn(cancelled, lv(1), 5243, T0 + 800).level, 'top');
// P3 for every cell a press can land on while the Open waits: each acting
// press clears it, so the late Level is dropped. st1 holds the Open from
// the top level; the exits list's cells are pressed from an exits state
// that holds the same Open.
var exitsOpen = TD.stateWith(st1, { level: 'exits' });
[
    ['a move', st1, { kind: 'move', id: 'e1', lit: true }],
    ['a dark move', st1, { kind: 'move', id: 'e1', dark: true }],
    ['the other exits', st1, { kind: 'other', lit: true }],
    ['the Dark tile', st1, { kind: 'dark' }],
    ['an exit in the list', exitsOpen, { kind: 'exit', id: 'e2' }],
    ['More exits', exitsOpen, { kind: 'more' }],
    ['the list\'s Back', exitsOpen, { kind: 'back', id: '' }],
    ['More choices', st1, { kind: 'page' }]
].forEach(function (row) {
    var after = TD.afterTap(row[1], TD.tap(row[1], row[2], T0 + 700, false, {}));
    check('P3: ' + row[0] + ' cancels the Open', [after.pending, TD.levelIn(after, lv(1), 5243, T0 + 800).srv], [null, null]);
});
// A tap that does nothing is no press, and Menu only folds the bars: the
// Open stands and its Level is still taken.
[
    ['an unlit move', { kind: 'move', id: 'e1', lit: false }],
    ['an unlit other exits', { kind: 'other', lit: false }],
    ['an empty slot', { kind: 'empty' }],
    ['Menu', { kind: 'menu' }]
].forEach(function (row) {
    var after = TD.afterTap(st1, TD.tap(st1, row[1], T0 + 700, false, {}));
    check('P3: ' + row[0] + ' keeps the Open', [after.pending && after.pending.seq, TD.levelIn(after, lv(1), 5243, T0 + 800).level], [1, 'srv']);
});
check('P3: a press refused with the queue full keeps the Open',
    (TD.afterTap(st1, TD.tap(st1, { kind: 'srv', id: 'b00000003' }, T0 + 700, false, { queueFull: true })).pending || {}).seq, 1);

check('a Back at the first level is the client\'s own', TD.tap(st2, { kind: 'back', id: '' }, T0 + 2000, false, {}).level, 'top');
check('a Back from the second level asks the server', TD.tap(st2, { kind: 'back', id: 'b00000020' }, T0 + 2000, false, {}).open.id, 'b00000020');
check('a Back still works with the queue full', TD.tap(st2, { kind: 'back', id: '' }, T0 + 2000, false, { queueFull: true }).level, 'top');
check('the room changing ends a server level', TD.levelAfter('srv', 5243, 5346, TD.moves(null, '')), 'top');
check('a Room.Info in the same room keeps it', TD.levelAfter('srv', 5243, 5243, TD.moves(null, '')), 'srv');
// Review I4: leaving a level on a room change is a deck replacement, so it
// goes through toTop: the 500 ms hold, no srv, the Open cleared.
var moved = TD.roomIn(TD.afterTap(st2, TD.tap(st2, INTERACT, T0 + 2000, false, {})), 5243, 5346, TD.moves(null, ''), T0 + 3000);
check('I4: a room change leaves the level with the hold', [moved.level, moved.srv, moved.pending, moved.guardUntil],
    ['top', null, null, T0 + 3000 + TD.DOUBLE_TAP_MS]);
check('I4: the same room keeps the level as it was', TD.roomIn(st2, 5243, 5243, TD.moves(null, ''), T0 + 3000), st2);

// The keyboard rule (B25): the keyboard hides the deck, and the report,
// computed as dashboard.js applyDeck computes it (Task 15 Step 4), is the
// same at the keyboard's height, so the server keeps any open level. The
// label size is gomud.css's --deck-label, 12px (F69).
function reportAt(boxW, boxH, phone, sideways) {
    var s = TD.shape(boxW, boxH, phone && !sideways, sideways);
    return TD.deckReport(s, true, TD.cellCharsFor(s.button, 12, s.button < TD.BTN ? TD.SMALL_SPACING : 0));
}
check('keyboard up: the slot holds nothing', TD.slotShows({ phone: true, tabOpen: false, deckOn: true, keyboard: true, field: 'command' }), 'empty');
check('keyboard up, upright: the report is the same', reportAt(346, 260, true, false), reportAt(346, 600, true, false));
check('keyboard up, sideways: the report is the same though the buttons shrink to 44px',
    reportAt(0, 150, true, true), reportAt(0, 292, true, true));
check('the keyboard check can fail: turning the phone does change the report',
    JSON.stringify(reportAt(346, 600, true, false)) === JSON.stringify(reportAt(0, 292, true, true)), false);

process.exit(failures ? 1 : 0);
