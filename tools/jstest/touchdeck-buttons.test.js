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
// Owner 2026-12-21 ("Back one step"): a stay level the press left unbuilt is
// answered by the level above it, with the stay level's seq and parent; the
// client takes it as the refresh with no change of its own. That level does
// not stay, so a later Level with the same seq is dropped.
var above = lv(1, { stay: false, back: { id: 'b00000020', label: 'Back', aria: 'Back to Items', kind: 'back', home: 'fixed' },
    items: [{ id: 'b00000021', cell: 0, label: 'Bread', aria: 'Bread', kind: 'command', home: 'fixed', opens: true }] });
var steppedBack = TD.levelIn(TD.afterTap(stayLv, stayPress), above, 5243, T0 + 2100);
check('back one step: the level above is taken as the refresh',
    [steppedBack.level, steppedBack.srv.items[0].label, steppedBack.srv.back.id, steppedBack.stayUntil], ['srv', 'Bread', 'b00000020', 0]);
check('back one step: the level above does not stay, so no later refresh is taken',
    TD.levelIn(steppedBack, lv(1, { stay: true, items: [] }), 5243, T0 + 2200), steppedBack);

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

// --- server cells (P4, P5, P8, P11) -------------------------------------------

var MOVES = { north: 'm1', south: 'm2', east: 'm3', west: 'm4', up: 'm5', down: 'm6' };
function room(v2) { return { num: 5243, dark: false, exitsv2: v2, moves: MOVES, darkmarks: {} }; }
function ex(kind, id) { return { num: 1, dx: 0, dy: 0, dz: 0, details: [], kind: kind, id: id }; }
var tower = TD.moves(room({ west: ex('compass', 'm4'), shrine: ex('named', 'x1'), ledge: ex('named', 'x2') }), '');
function kinds(list) { return list.map(function (c) { return c.kind === 'move' ? c.dir : c.kind; }); }

var free = TD.deckCells(tower, PHONE, st0);
check('the top: 2b\'s T and exits, Interact in cell 5, empty role cells',
    kinds(free), ['up', 'north', 'down', 'other', 'empty', 'srv', 'west', 'south', 'east', 'empty', 'empty', 'empty']);
check('the server\'s button keeps its label lines and aria', [free[5].label, free[5].aria, free[5].opens], ['Inter-\nact', 'Interact', true]);
check('before any Char.Buttons the deck is 2b\'s', kinds(TD.deckCells(tower, PHONE, TD.deckStart()))[5], 'empty');
var asleep = TD.deckCells(tower, PHONE, TD.buttonsIn(TD.deckStart(), { state: 'asleep', top: TOP.top, reset: false }, 0));
check('asleep: no other-exits cell when the server sends nothing there', asleep[3].kind, 'empty');
// Plan 3b-0b: asleep the server sends Wake in the other-exits cell's place
// (the stand cell), and the deck draws it over the blank.
var wakeTop = TOP.top.concat([{ id: 'b00000030', cell: 3, label: 'Wake', aria: 'Wake up', kind: 'command', home: 'shortcut' }]);
var asleepWake = TD.deckCells(tower, PHONE, TD.buttonsIn(TD.deckStart(), { state: 'asleep', top: wakeTop, reset: false }, 0));
check('asleep: the server\'s Wake is drawn in the other-exits cell', [asleepWake[3].kind, asleepWake[3].label, asleepWake[3].aria], ['srv', 'Wake', 'Wake up']);
var promptSt = TD.buttonsIn(TD.deckStart(), { state: 'prompt', reset: false,
    top: [{ id: 'b00000020', cell: 1, label: '1', aria: '1. Yes', kind: 'command', home: 'fixed' }] }, 0);
check('a prompt: its choices replace the T on the deck (plan 3f C15)', kinds(TD.deckCells(tower, PHONE, promptSt)).indexOf('west'), -1);
var typedSt = TD.buttonsIn(TD.deckStart(), { state: 'prompt', top: [], reset: false }, 0);
check('a prompt with no choices greys the T instead (plan 3f C103)',
    TD.deckCells(tower, PHONE, typedSt).filter(function (c) { return c.kind === 'move'; }).every(function (c) { return c.held; }), true);
var prompt = TD.mapCells(tower, TD.mapShape(PHONE, false), promptSt);
check('a prompt: the Map tab\'s T held (D31)', prompt.filter(function (c) { return c.kind === 'move'; }).every(function (c) { return c.held; }), true);
var combat = TD.deckCells(tower, PHONE, TD.buttonsIn(TD.deckStart(), { state: 'combat', top: TOP.top, reset: false }, 0));
check('combat: no arrow and no exits button where the server sends none (plan 3c K1), the roles live',
    [kinds(combat).slice(0, 4), kinds(combat).slice(6, 9), combat[5].kind], [['empty', 'empty', 'empty', 'empty'], ['empty', 'empty', 'empty'], 'srv']);

var sideTop = { state: 'free', reset: false, top: [
    { id: 'b00000001', cell: 8, label: 'Inter-\nact', kind: 'command', home: 'fixed', opens: true },
    { id: 'b00000009', cell: 12, label: 'Hint', kind: 'command', home: 'shortcut' }] };
var side = TD.deckCells(tower, SIDE, TD.buttonsIn(TD.deckStart(), sideTop, 0));
check('P8: sideways row 5\'s shortcut cell, dotted', [side[12].kind, side[12].home], ['srv', 'shortcut']);
check('sideways Menu keeps the last cell', side[14].kind, 'menu');

function items(n) { var a = []; for (var i = 0; i < n; i++) a.push({ id: 'b' + (100 + i), cell: i, label: 'i' + i, kind: 'command', home: 'fixed' }); return a; }
var eleven = TD.levelCells({ seq: 1, back: null, items: items(11) }, PHONE, 0);
check('P4: a first level\'s Back is the client\'s, cell 0', [eleven[0].kind, eleven[0].id], ['back', '']);
check('eleven items fill the eleven cells beside Back: no More', kinds(eleven).indexOf('page'), -1);
var twelve = items(12);
var p0 = TD.levelCells({ seq: 1, back: null, items: twelve }, PHONE, 0);
check('P5: twelve items: Back, ten, More', kinds(p0), ['back'].concat(Array(10).fill('srv'), ['page']));
var p1 = TD.levelCells({ seq: 1, back: null, items: twelve }, PHONE, 1);
check('page two: Back, the last two, empty, More', kinds(p1), ['back', 'srv', 'srv'].concat(Array(8).fill('empty'), ['page']));
check('the page cycles back to one', kinds(TD.levelCells({ seq: 1, back: null, items: twelve }, PHONE, 2))[1], 'srv');
var gap = twelve.filter(function (b) { return b.cell !== 3; });
var g1 = TD.levelCells({ seq: 1, back: null, items: gap }, PHONE, 1);
check('P28: an item leaving keeps the others in their cells across the page boundary', g1[1].id, 'b110');
var srvBack = TD.levelCells({ seq: 1, back: { id: 'b00000020', label: 'Inter-\nact', aria: 'Back to Interact' }, items: items(2) }, PHONE, 0);
check('a second level\'s Back is the server\'s', [srvBack[0].id, srvBack[0].aria], ['b00000020', 'Back to Interact']);
var sideLevel = TD.levelCells({ seq: 1, back: null, items: items(14) }, SIDE, 0);
check('sideways level: Menu last, More beside it (spec section 5)', [sideLevel[14].kind, sideLevel[13].kind], ['menu', 'page']);
var lvl = TD.deckCells(tower, PHONE, st2);
check('an open level is drawn instead of the top', [lvl[0].kind, lvl[1].label], ['back', 'Look']);
check('P11: the Map tab\'s T sends the deck\'s own ids',
    TD.cells(tower, TD.mapShape(PHONE, false), 'top', 0).filter(function (c) { return c.kind === 'move'; }).map(function (c) { return c.id; }),
    free.filter(function (c) { return c.kind === 'move'; }).map(function (c) { return c.id; }));
// More choices (a server level's page cell) and More exits (2b's list) turn
// the page the same way, one hold after.
check('More choices and More exits both turn the page with a hold',
    [TD.tap(st2, { kind: 'page' }, T0 + 2000, false, {}), TD.tap(exitsOpen, { kind: 'more' }, T0 + 2000, false, {})]
        .map(function (r) { return [r.page, r.guardUntil]; }),
    [[1, T0 + 2000 + TD.DOUBLE_TAP_MS], [1, T0 + 2000 + TD.DOUBLE_TAP_MS]]);

// --- drawing ---------------------------------------------------------------------

function El(tag) { this.tagName = tag.toUpperCase(); this.children = []; this.attrs = {}; this.className = ''; this.textContent = ''; this.disabled = false; }
El.prototype.appendChild = function (c) { this.children.push(c); c.parentNode = this; return c; };
El.prototype.removeChild = function (c) { this.children.splice(this.children.indexOf(c), 1); return c; };
El.prototype.replaceChild = function (n, o) { this.children[this.children.indexOf(o)] = n; n.parentNode = this; return o; };
El.prototype.setAttribute = function (k, v) { this.attrs[k] = String(v); };
El.prototype.getAttribute = function (k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; };
El.prototype.removeAttribute = function (k) { delete this.attrs[k]; };
Object.defineProperty(El.prototype, 'firstChild', { get: function () { return this.children[0] || null; } });
var fakeDoc = { createElement: function (t) { return new El(t); }, createElementNS: function (ns, t) { return new El(t); } };

var deckEl = new El('div');
var longCell = { kind: 'srv', id: 'b1', label: 'Look', aria: 'Look around the room', long: true, longOpens: true, dim: true, home: 'shortcut' };
TD.render(deckEl, [longCell, { kind: 'page' }], fakeDoc);
var drawn = deckEl.children[0];
check('a server button: its aria, the long attribute, its classes', [drawn.getAttribute('aria-label'), drawn.getAttribute('data-long'),
    /deck-srv/.test(drawn.className), /deck-long/.test(drawn.className), /deck-shortcut/.test(drawn.className), /deck-dim/.test(drawn.className), drawn.disabled],
    ['Look around the room', '1', true, true, true, true, false]);
// The nested mark (owner 2026-12-12): one class, deck-nest, for every button
// with items under it, whether its tap or its long press opens them; a
// plain press and the unlit other-exits cell do not wear it.
function nestOf(cell) {
    var d = new El('div');
    TD.render(d, [cell], fakeDoc);
    return /(^| )deck-nest( |$)/.test(d.children[0].className);
}
check('the nested mark: a long-opens, a tap-opens, a long-press button wear it',
    [nestOf(longCell), nestOf({ kind: 'srv', id: 'b2', label: 'More', opens: true }),
        nestOf({ kind: 'srv', id: 'b3', label: 'Cast', opens: true, long: true, longOpens: true }),
        nestOf({ kind: 'srv', id: 'b4', label: 'Look', long: true }), nestOf({ kind: 'other', lit: true })],
    [true, true, true, true, true]);
check('the nested mark: a plain press, an unlit other-exits cell and a move do not',
    [nestOf({ kind: 'srv', id: 'b5', label: 'Stand' }), nestOf({ kind: 'other', lit: false }),
        nestOf({ kind: 'move', dir: 'north', id: 'e1', lit: true }), nestOf({ kind: 'back', id: '' })],
    [false, false, false, false]);
check('its label in one element of up to two lines', [drawn.children[0].className, drawn.children[0].textContent], ['deck-label', 'Look']);
check('the page cell says More', [deckEl.children[1].getAttribute('aria-label'), deckEl.children[1].children[0].textContent], ['More choices', TD.MORE_LABEL]);

// D12: a finger down patches the cells in place: each button keeps its
// element, so the touch is not lost, and shows the new content. What the
// press then sends is the id the finger went down on, recorded at
// touchstart (dashboard.js _deckFingerDown, Task 18, review I3), never the
// patched content's: the patch only draws.
var before = deckEl.children[0];
TD.patch(deckEl, [{ kind: 'srv', id: 'b2', label: 'Talk', aria: 'Talk to Ana' }, { kind: 'page' }], fakeDoc);
check('D12: the button under the finger is the same element', deckEl.children[0] === before, true);
check('it is drawn with the new content (the press is Task 18\'s)', [deckEl.children[0].getAttribute('aria-label'), deckEl.children[0].getAttribute('data-long')], ['Talk to Ana', null]);
check('the patched button wears the new content\'s classes, not the old', deckEl.children[0].className, 'deck-btn brass deck-srv');

// D31: a held T takes no tap; a patch to a live button lets it press again.
var heldEl = new El('div');
TD.render(heldEl, [prompt.filter(function (c) { return c.dir === 'west'; })[0]], fakeDoc);
var heldBtn = heldEl.children[0];
check('a held T is drawn disabled', [heldBtn.disabled, /deck-held/.test(heldBtn.className)], [true, true]);
TD.patch(heldEl, [free[5]], fakeDoc);
check('a patch from the held T to a live button: same element, enabled, its classes',
    [heldEl.children[0] === heldBtn, heldEl.children[0].disabled, heldEl.children[0].className],
    [true, false, 'deck-btn brass deck-srv deck-opens deck-nest']);

// A server icon this client does not know draws no icon: the label alone,
// never a broken deck.
var oddEl = new El('div');
var oddDrawn = (function () {
    try { TD.render(oddEl, [{ kind: 'srv', id: 'b3', label: 'Pray', icon: 'no-such-icon' }], fakeDoc); return oddEl.children[0]; }
    catch (e) { return { threw: String(e) }; }
}());
check('an unknown icon name draws the label alone',
    oddDrawn.children ? oddDrawn.children.map(function (k) { return k.className; }) : oddDrawn, ['deck-label']);

// Plan 3e E2, M5: art:<set>/<name> draws /static/images/<set>/<name>.png
// above the label, hidden from screen readers; the label keeps to one line.
var artEl = new El('div');
TD.render(artEl, [{ kind: 'srv', id: 'b4', label: 'Spike', aria: 'Conviction Spike', icon: 'art:spells/conviction-spike' }], fakeDoc);
var artBtn = artEl.children[0];
check('an art icon: an img above the label',
    artBtn.children.map(function (k) { return [k.tagName, k.className]; }), [['IMG', 'deck-art'], ['SPAN', 'deck-label']]);
var artImg = artBtn.children[0], artLabel = artBtn.children[artBtn.children.length - 1];
check('its src and an empty alt', [artImg.getAttribute('src'), artImg.getAttribute('alt')],
    ['/static/images/spells/conviction-spike.png', '']);
check('the label is still there, the button marked for one line', [artLabel.textContent, /deck-has-art/.test(artBtn.className)], ['Spike', true]);
if (typeof artImg.onerror === 'function') artImg.onerror();
check('a file that fails to load leaves the label alone', artBtn.children.map(function (k) { return k.className; }), ['deck-label']);
var badArt = new El('div');
TD.render(badArt, [{ kind: 'srv', id: 'b5', label: 'Odd', icon: 'art:../../secret' }], fakeDoc);
check('an art name that is not one set and one file draws the label alone',
    [badArt.children[0].children.map(function (k) { return k.className; }), /deck-has-art/.test(badArt.children[0].className)], [['deck-label'], false]);

// Plan 3e E8, Q2: warn draws the hazard edge; no warn, no edge.
var warnEl = new El('div');
TD.render(warnEl, [{ kind: 'srv', id: 'b6', label: 'Cast', warn: 'position', long: true },
                   { kind: 'srv', id: 'b7', label: 'Look' }], fakeDoc);
check('warn "position" wears deck-warn, beside the long mark',
    [/(^| )deck-warn( |$)/.test(warnEl.children[0].className), /deck-long/.test(warnEl.children[0].className)], [true, true]);
check('no warn, no deck-warn', /deck-warn/.test(warnEl.children[1].className), false);
var warnLv = TD.levelCells({ seq: 1, parent: 'b1', back: null, more: false, stay: false, state: 'free', room: 5243,
    items: [{ id: 'b8', cell: 0, label: 'Stand', kind: 'command', home: 'shortcut', warn: 'position' },
            { id: 'b9', cell: 1, label: 'Rest', kind: 'command', home: 'fixed' }] }, PHONE, 0, null)
    .filter(function (c) { return c.kind === 'srv'; });
check('the wire\'s warn reaches the cell; an absent one is empty', warnLv.map(function (c) { return c.warn; }), ['position', '']);

process.exit(failures ? 1 : 0);
