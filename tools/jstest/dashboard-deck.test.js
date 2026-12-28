// dashboard-deck.test.js: dashboard.js keeps the deck's movement state,
// draws it and sends a tap's id (touch arc plan 2b, #781).
//
// Run:  node tools/jstest/dashboard-deck.test.js
//
// Loads the real static/js/dashboard.js and touchdeck.js and runs the real
// applyDeck against a small fake DOM: the deck redraws only when a cell
// changes, takes the small and dark classes, and keeps the keyboard focus
// across a redraw. What each cell looks like is touchdeck.js render's job
// (touchdeck-moves.test.js). Dependency free, exits non-zero on failure.
'use strict';

var fs = require('fs');
var path = require('path');
var vm = require('vm');

var JS = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js');
var TD = require(path.join(JS, 'touchdeck.js'));
var SRC = fs.readFileSync(path.join(JS, 'dashboard.js'), 'utf8');

var failures = 0;
function check(name, got, want) {
    var g = JSON.stringify(got), w = JSON.stringify(want);
    if (g === w) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  got ' + g + ', want ' + w);
}

// --- a small fake DOM -------------------------------------------------------

var doc;
function FakeEl(tag, ns) {
    var self = this;
    this.tagName = tag; this.ns = ns || ''; this.children = []; this.attrs = {};
    this.dataset = {}; this.className = ''; this.textContent = ''; this.disabled = false; this.type = '';
    this.parentNode = null; this.hidden = false;
    var props = {};
    this.style = { setProperty: function (k, v) { props[k] = v; }, getPropertyValue: function (k) { return props[k] || ''; } };
    var cls = {};
    this.classList = {
        add: function (c) { cls[c] = true; }, remove: function (c) { delete cls[c]; },
        toggle: function (c, on) { if (on === undefined ? !cls[c] : on) cls[c] = true; else delete cls[c]; },
        contains: function (c) { return !!cls[c]; }
    };
    this.focus = function () { doc.activeElement = self; };
}
FakeEl.prototype.appendChild = function (c) { c.parentNode = this; this.children.push(c); return c; };
FakeEl.prototype.removeChild = function (c) {
    this.children.splice(this.children.indexOf(c), 1);
    c.parentNode = null;
    if (doc.activeElement === c || (doc.activeElement && c.contains(doc.activeElement))) doc.activeElement = doc.body;
    return c;
};
FakeEl.prototype.contains = function (el) { for (var e = el; e; e = e.parentNode) if (e === this) return true; return false; };
FakeEl.prototype.setAttribute = function (k, v) { this.attrs[k] = String(v); };
FakeEl.prototype.removeAttribute = function (k) { delete this.attrs[k]; };
// TD.patch swaps a button whose tag changed (plan 3a-2).
FakeEl.prototype.replaceChild = function (nu, old) {
    var i = this.children.indexOf(old);
    if (nu.parentNode) nu.parentNode.removeChild(nu);
    this.children[i] = nu;
    nu.parentNode = this;
    old.parentNode = null;
    return old;
};
FakeEl.prototype.getAttribute = function (k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; };
FakeEl.prototype.addEventListener = function () {};
Object.defineProperty(FakeEl.prototype, 'firstChild', { get: function () { return this.children[0] || null; } });
Object.defineProperty(FakeEl.prototype, 'childElementCount', { get: function () { return this.children.length; } });

var parent = new FakeEl('main');
var dash = new FakeEl('div'); dash.parentNode = parent;
var col = new FakeEl('div');
col.clientWidth = 346;   // 344 inside the slot's borders: six 48px columns
col.clientHeight = 600;
var other = new FakeEl('input');   // focus somewhere else on the page
doc = {
    body: new FakeEl('body'),
    activeElement: null,
    documentElement: new FakeEl('html'),
    getElementById: function (id) {
        if (id === 'dashboard') return dash;
        if (id === 'dash-col-center') return col;
        if (id === 'dash-session') return sess;
        if (id === 'settings-menu') return settingsMenu;
        if (id === 'sess-confirm') return confirmEl;
        return null;
    },
    createElement: function (t) { return new FakeEl(t); },
    createElementNS: function (ns, t) { return new FakeEl(t, ns); },
    // Document listeners are recorded so a test can fire an event at them
    // (init's bars listeners: dispatch below); the real init is not run.
    addEventListener: function (type, fn, capture) { listeners.push({ type: type, fn: fn, capture: capture === true }); },
    querySelector: function (sel) {
        if (sel !== '.deck-menu') return null;
        return D._deck.children.filter(function (b) { return /deck-menu/.test(b.className); })[0] || null;
    },
    querySelectorAll: function () { return []; }
};
var listeners = [];
// The session bar and the two dialogs the bars keep open (plan 2c D5).
var sess = new FakeEl('div');
var settingsMenu = new FakeEl('div'); settingsMenu.hidden = true;
var confirmEl = new FakeEl('span'); confirmEl.style = { display: 'none' };
// A document event: fire(type, target needles) reaches every listener. A
// target answers closest(sel) when sel names one of its needles.
function fire(type, needles, extra) {
    var ev = { type: type, key: extra && extra.key, target: {
        closest: function (sel) {
            var self = this;
            return (needles || []).some(function (n) { return sel.indexOf(n) >= 0; }) ? self : null;
        } } };
    // The browser's order: capture listeners, then bubble ones, each in
    // registration order.
    [true, false].forEach(function (cap) {
        listeners.forEach(function (l) { if (l.type === type && l.capture === cap) l.fn(ev); });
    });
}
var timers = [];
function flushTimers() { var t = timers; timers = []; t.forEach(function (f) { f(); }); }
doc.activeElement = doc.body;

// Count real renders: the deck redraws only when a cell changes.
var renders = 0;
var TDwin = Object.create(TD);
TDwin.render = function (deck, cells, d) { renders++; return TD.render(deck, cells, d); };
var win = {
    TouchDeck: TDwin,
    matchMedia: function () { return { matches: true }; },          // a touch screen
    localStorage: { getItem: function () { return 'always'; }, setItem: function () {} },
    innerWidth: 360, innerHeight: 800
};
var sandbox = { window: win, document: doc, console: console, setTimeout: function (f) { timers.push(f); } };
vm.createContext(sandbox);
vm.runInContext(SRC, sandbox, { filename: 'dashboard.js' });
var D = win.Dashboard;

var deck = new FakeEl('div');
var slot = new FakeEl('div');
slot.appendChild(deck);
D._slot = slot;
D._deck = deck;
var mapDeck = new FakeEl('div');
mapDeck.hidden = true;
D._mapDeck = mapDeck;

var pressed = [], typed = [];
D.setDeckSender(function (id) { pressed.push(id); }, function (line) { typed.push(line); });

var MOVES = { north: 'm1', south: 'm2', east: 'm3', west: 'm4', up: 'm5', down: 'm6' };
function room(num, v2, extra) {
    var r = { num: num, dark: false, exitsv2: v2, moves: MOVES, darkmarks: {} };
    if (extra) Object.keys(extra).forEach(function (k) { r[k] = extra[k]; });
    return r;
}
function e(kind, id) { return { num: 1, dx: 0, dy: 0, dz: 0, details: [], kind: kind, id: id }; }
function at(kind, pred) {
    return D._deckMemo.cells.findIndex(function (c) { return c.kind === kind && (!pred || pred(c)); });
}
function focused() { return deck.contains(doc.activeElement) ? doc.activeElement.getAttribute('data-cell') : 'outside'; }
var tower = room(5243, { west: e('compass', 'm4'), shrine: e('named', 'xaaaa0001'), ledge: e('named', 'xaaaa0002') });
var WEST = function (c) { return c.dir === 'west'; };

// --- the real applyDeck ------------------------------------------------------

D.setMoves(tower);
check('the deck shows and draws one child per cell', [slot.dataset.shows, deck.children.length, renders], ['deck', 12, 1]);
check('a 48px deck is not small, a lit room not dark', [deck.classList.contains('deck-small'), deck.classList.contains('deck-dark')], [false, false]);
D.applyDeck();
check('nothing changed: no redraw', renders, 1);
col.clientWidth = 330;   // too narrow for six 48px buttons
D.applyDeck();
check('44px buttons: the deck takes deck-small', deck.classList.contains('deck-small'), true);
col.clientWidth = 346;
D.applyDeck();
check('48px again: deck-small goes', deck.classList.contains('deck-small'), false);

// --- taps and the level ------------------------------------------------------

D._deckTap(at('move', WEST));
D._deckTap(at('move', WEST));
check('a lit arrow sends its fixed id, and a quick second tap sends again (ruling 8)', pressed, ['m4', 'm4']);

// Focus survives a redraw (keyboard and screen reader users).
deck.children[at('move', WEST)].focus();
D.setDeckMode('combat');
check('a redraw keeps the focus on the same button', focused(), String(at('move', WEST)));
D.setDeckMode('');
doc.activeElement = other;
D.setDeckMode('combat');
check('a redraw takes no focus from outside the deck', doc.activeElement === other, true);
D.setDeckMode('');

deck.children[at('other')].focus();
D._deckTap(at('other'));
check('the exits button opens the list', D._deckState.level, 'exits');
check('opening the list focuses Back', focused(), String(at('back')));
D._deckState.guardUntil = 0;   // the list's hold (D11) is touchdeck-moves.test.js's; tap the list now
D._deckTap(at('exit', function (c) { return c.label === 'shrine'; }));
D._deckTap(at('exit', function (c) { return c.label === 'shrine'; }));
check('an exit sends its id once for a quick double tap', pressed.slice(2), ['xaaaa0001']);
D.setMoves(tower);
check('Room.Info again in the same room keeps the list open', D._deckState.level, 'exits');
D.setMoves(room(5346, { north: e('compass', 'm1'), gate: e('named', 'xbbbb0001'), vault: e('named', 'xbbbb0002') }));
check('after a move the deck returns to the T', D._deckState.level, 'top');
check('returning to the T focuses the exits button', focused(), String(at('other')));
D._deckTap(at('move', function (c) { return c.dir === 'north'; }));
check('the exit\'s hold survives the move: a second tap now walks nowhere (plan 2b D11)', pressed.slice(3), []);
D._deckState.guardUntil = 0;
D._deckTap(at('move', function (c) { return c.dir === 'north'; }));
check('once the hold ends the arrow walks', pressed.slice(3), ['m1']);

deck.children[at('move', function (c) { return c.dir === 'north'; })].focus();
D.setMoves(room(5347, { up: e('vertical', 'm5') }));
check('a button that is gone hands the focus to the first button', focused(), String(at('move', function (c) { return c.dir === 'up'; })));

D.setDeckMode('combat');
check('combat reaches the cells', D._deckMemo.cells[1].combat, true);
D.setMoves(room(6418, {}, { dark: true, darkmarks: { north: 'wall' } }));
check('a pitch-dark room: the deck takes deck-dark', deck.classList.contains('deck-dark'), true);
D._deckTap(at('dark'));
check('the Dark tile types look through the page, and presses nothing', [typed, pressed.length], [['look'], 4]);
D.setMoves(null);
check('a closed connection leaves only empty slots', D._deckMemo.cells.every(function (c) { return c.kind === 'empty'; }), true);
check('and the deck is light again', deck.classList.contains('deck-dark'), false);

// --- the Map tab's buttons (plan 2c) -------------------------------------------

D.mode = 'phone';   // the Map tab's buttons are a phone's (D9)
D.setDeckMode('');
D.setMoves(tower);
check('Map tab closed: its buttons stay hidden', mapDeck.hidden, true);
D._drawerActive = 'map';
D.applyDeck();
check('Map tab open on a phone: its buttons show, 3 by 3 at the deck size (D1, D11)',
    [mapDeck.hidden, mapDeck.children.length, mapDeck.style.getPropertyValue('--deck-cols'), mapDeck.style.getPropertyValue('--deck-btn')],
    [false, 9, '3', '48px']);
function atMap(kind, pred) {
    return D._mapMemo.cells.findIndex(function (c) { return c.kind === kind && (!pred || pred(c)); });
}
var sent = pressed.length;
D._deckTap(atMap('move', WEST), 'map');
check('a Map tab arrow sends the same fixed id as the deck', pressed.slice(sent), ['m4']);
D._deckTap(atMap('other'), 'map');
check('the Map tab exits button opens the list, shared with the deck (D2)', [D._deckState.level, D._mapMemo.cells[0].kind], ['exits', 'back']);
check('and the deck draws the same list, Back first', D._deckMemo.cells[0].kind, 'back');
D._deckState.guardUntil = 0;
D._deckTap(atMap('back'), 'map');
check('Back returns both to the T', [D._deckState.level, D._deckMemo.cells[0].kind, D._mapMemo.cells[0].kind, atMap('other') >= 0, at('other') >= 0],
    ['top', 'move', 'move', true, true]);

// Different pages per grid (review point 1): the Map tab holds fewer exits per
// page, so its page number means nothing to the deck.
var many = {};
for (var n = 0; n < 15; n++) many['x' + n] = e('named', 'xcccc00' + (10 + n));
D.setMoves(room(7001, many));
D._deckState.guardUntil = 0;
D._deckTap(atMap('other'), 'map');
D._deckState.guardUntil = 0;
D._deckTap(atMap('more'), 'map');
check('the Map tab is on page 1 of a long list', D._deckState.page, 1);
D._drawerActive = null;
D.applyDeck();
check('closing the tab: the deck shows page 0, not the map\'s page', D._deckState.page, 0);
check('and the level is kept (D2)', D._deckState.level, 'exits');
D._deckState.guardUntil = 0;
D._deckTap(at('back'));
D._drawerActive = 'map';
D.applyDeck();
D._deckState.guardUntil = 0;

// The keyboard (review point 2): the deck would not show, so neither does the Map grid.
doc.documentElement.classList.add('keyboard-open');
D.applyDeck();
check('keyboard up for another field: the Map tab buttons hide', mapDeck.hidden, true);
doc.documentElement.classList.remove('keyboard-open');
D.applyDeck();
check('keyboard down: they show again', mapDeck.hidden, false);
D.setMoves(tower);
D.setMoves(room(6418, {}, { dark: true }));
check('a pitch-dark room: the Map tab buttons go dark too', mapDeck.classList.contains('deck-dark'), true);
D.mode = 'column';
D.applyDeck();
check('outside phone mode the Map tab buttons hide (D9)', mapDeck.hidden, true);
D.mode = 'phone';
D._drawerActive = null;
D.applyDeck();
check('Map tab closed again: hidden', mapDeck.hidden, true);
D.setMoves(null);

// --- the sideways bars (#938, plan 2c) -------------------------------------------

// A phone on its side: viewportfit's isSidewaysPhone reads the screen.
win.screen = { width: 800, height: 360 };
win.ViewportFit = {
    isPhone: function () { return true; },
    isSidewaysPhone: function () { return true; },
    orientationType: function () { return 'landscape-primary'; },
    editableFocused: function () { return false; }
};
sandbox.screen = win.screen;
D._drawerActive = null;
D.setMoves(tower);
check('sideways with the deck on: the bars fold', dash.dataset.bars, 'folded');
var menuAt = D._deckMemo.cells.findIndex(function (c) { return c.kind === 'menu'; });
check('Menu is the side column\'s last slot (fifteen cells, R19)', menuAt, 14);
D._deckState.guardUntil = 0;   // Back's hold from the Map section above
// The page's own Settings Escape handler (webclient-pure.html), registered
// BEFORE the bars' listeners, in the bubble phase, closing Settings.
doc.addEventListener('keydown', function (e) {
    if (e.key === 'Escape' && !settingsMenu.hidden) settingsMenu.hidden = true;
});
D._wireBars();
var menuBtn = deck.children[menuAt];
D._deckTap(menuAt);
check('Menu shows the bars', [dash.dataset.bars, menuBtn.getAttribute('aria-expanded')], ['shown', 'true']);
check('showing the bars does not rebuild the deck: Menu is the same button', deck.children[menuAt] === menuBtn, true);
D._deckTap(menuAt);
check('Menu again folds them', [dash.dataset.bars, menuBtn.getAttribute('aria-expanded')], ['folded', 'false']);
check('folding them does not rebuild the deck either', deck.children[menuAt] === menuBtn, true);

// Review of 7deb3afa4, Important 1: a deck tap while the bars show is a pick.
D._deckTap(menuAt);
var sentBefore = pressed.length, rendersBefore = renders;
fire('pointerdown', ['.deck-grid button']);
check('a finger down on a deck button leaves the bars alone (its click is still to come)', dash.dataset.bars, 'shown');
D._deckState.guardUntil = 0;
D._deckTap(at('move', WEST));
check('the tap walks, and the pick folds the bars', [pressed.slice(sentBefore), dash.dataset.bars], [['m4'], 'folded']);
check('without one rebuild of the deck', renders, rendersBefore);
D._deckTap(menuAt);
fire('pointerdown', []);
check('a tap in a gap of the deck is a tap outside: it folds', dash.dataset.bars, 'folded');

// The three listeners of _wireBars.
D._deckTap(menuAt);
fire('pointerdown', ['#dash-tabbar']);
check('a finger down in the tab bar keeps the bars', dash.dataset.bars, 'shown');
fire('pointerdown', ['.deck-menu']);
check('and so does Menu itself', dash.dataset.bars, 'shown');
fire('pointerdown', []);
check('a tap elsewhere folds them', dash.dataset.bars, 'folded');

D._deckTap(menuAt);
fire('click', ['#dash-session']); flushTimers();
check('a pick in the session bar folds them', dash.dataset.bars, 'folded');
D._deckTap(menuAt);
settingsMenu.hidden = false;
fire('click', ['#dash-session']); flushTimers();
check('Settings left open: the bars stay (D5)', dash.dataset.bars, 'shown');
settingsMenu.hidden = true;
confirmEl.style.display = 'inline-flex';
fire('click', ['#dash-session']); flushTimers();
check('Leave Game\'s question left open: the bars stay (D5)', dash.dataset.bars, 'shown');
confirmEl.style.display = 'none';
fire('click', ['#dash-tabbar']); flushTimers();
check('a pick in the tab bar folds them', dash.dataset.bars, 'folded');

// Focus after a pick: the bars it was in are display:none now.
D._deckTap(menuAt);
var inBar = new FakeEl('button'); sess.appendChild(inBar); inBar.focus();
fire('click', ['#dash-session']); flushTimers();
check('a pick that folds the bars moves the focus from them to Menu', [dash.dataset.bars, doc.activeElement === menuBtn], ['folded', true]);
doc.activeElement = other;
D._deckTap(menuAt);
fire('click', ['#dash-session']); flushTimers();
check('a pick with the focus elsewhere leaves it there', doc.activeElement === other, true);
doc.activeElement = doc.body;

// Escape: layered over the page's own Escape handlers (Settings), which run after.
D._deckTap(menuAt);
settingsMenu.hidden = false;
fire('keydown', [], { key: 'Escape' });
check('Escape with Settings open closes Settings and leaves the bars (the capture listener sees it open)', [settingsMenu.hidden, dash.dataset.bars], [true, 'shown']);
fire('keydown', [], { key: 'Escape' });
check('the next Escape folds them and focuses Menu', [dash.dataset.bars, doc.activeElement === menuBtn], ['folded', true]);
D._deckTap(menuAt);
confirmEl.style.display = 'inline-flex';
fire('keydown', [], { key: 'Escape' });
check('Escape with Leave Game\'s question open leaves the bars', dash.dataset.bars, 'shown');
confirmEl.style.display = 'none';
fire('keydown', [], { key: 'a' });
check('another key does nothing', dash.dataset.bars, 'shown');

// Turn the phone upright from a shown state: the bars are as always, and Menu is forgotten.
win.screen = { width: 360, height: 800 };
sandbox.screen = win.screen;
win.ViewportFit.isSidewaysPhone = function () { return false; };
check('(from a shown sideways state)', [dash.dataset.bars, D._barsShown], ['shown', true]);
D.applyDeck();
check('upright again: the bars as always, and not shown behind the player\'s back', [dash.dataset.bars, D._barsShown], [undefined, false]);
win.screen = { width: 800, height: 360 };
sandbox.screen = win.screen;
win.ViewportFit.isSidewaysPhone = function () { return true; };
D.applyDeck();
check('sideways again: folded, not shown', dash.dataset.bars, 'folded');
D._showBars(true);
win.localStorage = { getItem: function () { return 'never'; }, setItem: function () {} };
D.applyDeck();
check('Touch controls on Never: no deck, no Menu, the bars as always (D4)', [dash.dataset.bars, D._barsShown], [undefined, false]);
win.localStorage = { getItem: function () { return 'always'; }, setItem: function () {} };
// --- the server's buttons, wired (plan 3a-2) ---------------------------------

// The cases below are upright (Interact is cell 5 of the 2x6 grid); the
// section above left the phone sideways.
win.screen = { width: 360, height: 800 };
sandbox.screen = win.screen;
win.ViewportFit.isSidewaysPhone = function () { return false; };
D.applyDeck();

var opens = [], presses = [];
D.setDeckSender(function (id, long) { presses.push([id, !!long]); }, function (line) { typed.push(line); },
    function (o) { opens.push(o); return true; }, function () { return true; });
// The page's own clock is monotonic where the browser has one, so a wall
// clock step cannot strand the Open timeout (review of Task 18); Date.now
// only where performance.now is missing.
var realNow = D._now;
win.performance = { now: function () { return 42.5; } };
check('the deck clock reads performance.now', realNow.call(D), 42.5);
delete win.performance;
var fallback = realNow.call(D);
check('and falls back to Date.now without it', typeof fallback === 'number' && isFinite(fallback) && Math.abs(fallback - Date.now()) < 5000, true);
var clock = 100000;
D._now = function () { return clock; };
D.setMoves(tower);
D.setButtons({ state: 'free', reset: false, top: [{ id: 'b00000001', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }] });
check('Char.Buttons draws Interact in its cell', D._deckMemo.cells[5].kind, 'srv');
clock += 600;
D._deckTap(5, 'deck');
check('a tap on Interact sends an Open', opens, [{ id: 'b00000001', seq: 1, long: false }]);
D._deckTap(5, 'deck');
check('one Open outstanding', opens.length, 1);
D.setLevel({ seq: 1, parent: 'b00000001', back: null, items: [{ id: 'b00000010', cell: 0, label: 'Look', aria: 'Look', kind: 'command', home: 'fixed' }],
    more: false, stay: false, state: 'free', room: 5243 });
check('the Level replaces the deck', [D._deckState.level, D._deckMemo.cells[1].label], ['srv', 'Look']);
clock += 600;
D._deckTap(1, 'deck');
check('an item press sends its id, a tap', presses, [['b00000010', false]]);
check('and the deck goes back to the top', D._deckState.level, 'top');

clock += 600;
D._deckTap(5, 'deck');
clock += TD.OPEN_TIMEOUT_MS;
flushTimers();
check('no Level within 2 s: back to the top', [D._deckState.level, D._deckState.pending], ['top', null]);

D.setDeckQueueFull(true);
clock += 600;
D._deckTap(5, 'deck');
check('with the queue full an Open still goes', opens.length, 3);
D.setDeckQueueFull(false);
clock += TD.OPEN_TIMEOUT_MS;
flushTimers();

// A stay level with Look in its first item cell (cell 1, after Back).
function openStay(items) {
    clock += 600;
    D._deckTap(5, 'deck');
    var seq = opens[opens.length - 1].seq;
    D.setLevel({ seq: seq, parent: 'b00000001', back: null, items: items, more: false, stay: true, state: 'free', room: 5243 });
    return seq;
}

// Review I3, D12: the finger went down on Look; before it came up a
// refresh patched that cell to Talk. The press sends Look's id, which the
// server refuses as stale, never Talk's.
var sseq = openStay([{ id: 'b00000010', cell: 0, label: 'Look', aria: 'Look', kind: 'command', home: 'fixed' }]);
check('premise: the stay level is open with Look in cell 1', [D._deckState.level, D._deckMemo.cells[1].id], ['srv', 'b00000010']);
D._deckFingerDown(1, 'deck');
clock += 600;
D.setLevel({ seq: sseq, parent: 'b00000001', back: null, items: [{ id: 'b00000011', cell: 0, label: 'Talk', aria: 'Talk', kind: 'command', home: 'fixed' }],
    more: false, stay: true, state: 'free', room: 5243 });
check('premise: the refresh drew Talk there', D._deckMemo.cells[1].id, 'b00000011');
clock += 600;
D._deckTap(1, 'deck');
check('I3: the press names what the finger went down on', presses[presses.length - 1], ['b00000010', false]);
check('I3: the finger record is used once', D._fingerCell, null);

// Review I8, P7: a rotation with a level open goes back to the top and
// clears the Open outstanding. The shape switches as the section above does
// it (win.screen and win.ViewportFit.isSidewaysPhone); flip it the other
// way here and restore.
D._deckFingerUp();
// The server's answer to that stale press: a reset to the top.
D.setButtons({ state: 'free', reset: true, top: [{ id: 'b00000001', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }] });
openStay([{ id: 'b00000012', cell: 0, label: 'Talk', aria: 'Talk', kind: 'command', home: 'fixed', opens: true }]);
clock += 600;
D._deckTap(1, 'deck');
check('premise: an Open is outstanding inside the level', [D._deckState.level, !!D._deckState.pending], ['srv', true]);
var wasSideways = win.ViewportFit.isSidewaysPhone;
win.ViewportFit.isSidewaysPhone = function () { return !wasSideways(); };
win.screen = { width: win.screen.height, height: win.screen.width };
sandbox.screen = win.screen;
D.applyDeck();
check('I8: a rotation goes back to the top with no Open outstanding', [D._deckState.level, D._deckState.pending], ['top', null]);
win.ViewportFit.isSidewaysPhone = wasSideways;
win.screen = { width: win.screen.height, height: win.screen.width };
sandbox.screen = win.screen;
D.applyDeck();

D.setButtons(null);
check('a closed connection forgets the buttons', D._deckState.top, null);

// The finger-down patch (D12) keeps every element: TD.patch, through the
// fake DOM's replaceChild and removeAttribute.
D.setButtons({ state: 'free', reset: true, top: [{ id: 'b00000001', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }] });
var kept = deck.children.slice();
D._deckFingerDown(5, 'deck');
D.setButtons({ state: 'free', reset: false, top: [{ id: 'b00000002', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }] });
check('D12: a redraw with a finger down keeps each button element', deck.children.every(function (c, i) { return c === kept[i]; }), true);

// The finger lifts (touchend): the click that follows at once still presses
// what the finger went down on (b00000001, patched to b00000002 since).
clock += 600;   // past the reset's hold
D._deckFingerEnd();
check('a lifted finger ends the patching', D._fingerDown, false);
clock += 50;
D._deckTap(5, 'deck');
check('the click right after the finger lifts presses what it went down on', opens[opens.length - 1].id, 'b00000001');
clock += TD.OPEN_TIMEOUT_MS;
flushTimers();
// A touch that ended with no click (slid off, a disabled button) leaves its
// record; a keyboard or mouse click later presses what the cell shows now
// (review of Task 18).
clock += 600;
D._deckFingerDown(5, 'deck');
D.setButtons({ state: 'free', reset: false, top: [{ id: 'b00000003', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }] });
D._deckFingerEnd();
clock += D.FINGER_CLICK_MS + 1;
D._deckTap(5, 'deck');
check('a click long after the finger lifted presses the cell as it is now', opens[opens.length - 1].id, 'b00000003');
clock += TD.OPEN_TIMEOUT_MS;
flushTimers();
D._deckFingerUp();
D.setButtons(null);

// --- the choice states, wired (plan 3f) ----------------------------------------

function choice(id, cell, label, extra) {
    var b = { id: id, cell: cell, label: label, aria: label, kind: 'command', home: 'fixed', dim: false, pin: false };
    if (extra) Object.keys(extra).forEach(function (k) { b[k] = extra[k]; });
    return b;
}
function talkTop(n, base) {
    var top = [], i;
    for (i = 1; i <= n; i++) top.push(choice('b' + (base + i), i, String(i), { aria: i + '. Topic ' + i }));
    top.push(choice('b' + (base + 99), n + 1, 'Leave', { pin: true, aria: (n + 1) + '. Leave' }));
    return { state: 'dialogue', top: top, reset: false };
}
function labelsNow() { return D._deckMemo.cells.map(function (c) { return c.kind === 'srv' ? c.label : c.kind; }); }
D.setMoves(tower);
clock += 600;
D.setButtons(talkTop(3, 5000));
check('3f: a talk draws its choices on the deck, the T gone',
    labelsNow(), ['empty', '1', '2', '3', 'Leave', 'empty', 'empty', 'empty', 'empty', 'empty', 'empty', 'empty']);
clock += 600;
var before3f = presses.length;
D._deckTap(1, 'deck');
check('3f: a choice sends its id as a press', presses.slice(before3f), [['b5001', false]]);
clock += 100;
D._deckTap(2, 'deck');
check('3f: a second tap before the next deck sends nothing', presses.length, before3f + 1);
clock += 100;
D.setButtons({ state: 'dialogue', reset: false, top: [
    choice('b5101', 0, 'Topics', { kind: 'back', aria: '2. Topics' }),
    choice('b5102', 1, 'Accept', { aria: '1. Accept' }),
    choice('b5103', 2, 'Leave', { pin: true, aria: '3. Leave' })] });
check('3f: the card replaces the list', labelsNow().slice(0, 3), ['Topics', 'Accept', 'Leave']);
check('3f: Topics is drawn with Back\'s ring as a press', deck.children[0].className.split(' ').indexOf('deck-choice-back') >= 0, true);
clock += 100;
D._deckTap(1, 'deck');
check('3f: a tap inside the card\'s hold accepts nothing', presses.length, before3f + 1);
clock += TD.DOUBLE_TAP_MS;
D._deckTap(1, 'deck');
check('3f: after the hold Accept presses', presses[presses.length - 1], ['b5102', false]);

// The keyboard rule (B25) with a talk open: the keyboard hides the deck,
// and when it folds the talk is back on the page the player left.
clock += 600;
D.setButtons(talkTop(14, 6000));
clock += 600;
D._deckTap(11, 'deck');
check('3f: More turns the talk\'s page', [D._deckState.page, D._deckMemo.cells[1].label], [1, '10']);
doc.documentElement.classList.add('keyboard-open');
D.applyDeck();
check('3f: the keyboard up hides the deck', slot.dataset.shows, 'empty');
doc.documentElement.classList.remove('keyboard-open');
D.applyDeck();
check('3f, the keyboard rule: the talk and its page come back as they were',
    [slot.dataset.shows, D._deckState.page, D._deckMemo.cells[1].label, D._deckMemo.cells[10].label], ['deck', 1, '10', 'Leave']);

// C38: a rotation in a choice state starts the choice list at page one, as a
// rotation with a level open goes back to the top (P7): the page split
// follows the grid, so page two upright is another slice sideways. The
// shape flips as the I8 rows above flip it, then back.
var wasSideways3f = win.ViewportFit.isSidewaysPhone;
win.ViewportFit.isSidewaysPhone = function () { return !wasSideways3f(); };
win.screen = { width: win.screen.height, height: win.screen.width };
sandbox.screen = win.screen;
D.applyDeck();
check('3f, C38: a rotation in a talk starts its list at page one', [D._deckState.level, D._deckState.page], ['top', 0]);
win.ViewportFit.isSidewaysPhone = wasSideways3f;
win.screen = { width: win.screen.height, height: win.screen.width };
sandbox.screen = win.screen;
D.applyDeck();

// C78: opening the Map tab and closing it again starts a paged talk list at
// page one, as it does for a level and the exits list (dashboard.js:787-793:
// the two grids page differently, so a page number means nothing across
// them). Kept on purpose; this row pins it.
clock += 600;
D._deckTap(11, 'deck');
check('3f, C78: premise, More turns the talk to page two', D._deckState.page, 1);
D._drawerActive = 'map';
D.applyDeck();
D._drawerActive = null;
D.applyDeck();
check('3f, C78: the Map tab and back start the talk list at page one', [D._deckState.page, D._deckMemo.cells[1].label], [0, '1']);

// The Map tab per state (D31, plan 3f C15), drawn by touchdeck.js mapCells.
D._drawerActive = 'map';
clock += 600;
D.setButtons({ state: 'free', reset: false, top: [{ id: 'b00000004', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true }] });
clock += 600;
D.setButtons({ state: 'prompt', reset: false, top: [], note: 'Type your answer' });
function mapWays() { return D._mapMemo.cells.filter(function (c) { return c.kind === 'move' || c.kind === 'other'; }); }
function mapWest() { return D._mapMemo.cells.findIndex(function (c) { return c.dir === 'west'; }); }
var noteAt = Array.prototype.findIndex.call(deck.children, function (el) { return el.className === 'deck-note'; });
check('3f, C103: a free-text question draws the note on the deck', noteAt >= 0 && deck.children[noteAt].textContent, 'Type your answer');
check('3f, C103: Interact, from the deck before the question, is drawn greyed and disabled',
    [deck.children[5].getAttribute('aria-label'), deck.children[5].disabled, deck.children[5].className.split(' ').indexOf('deck-held') >= 0],
    ['Interact', true, true]);
var beforeGrey = [presses.length, opens.length];
clock += 600;
D._deckTap(5, 'deck');
D._deckTap(0, 'deck');
check('3f, C103: a tap on a greyed button sends nothing', [presses.length, opens.length], beforeGrey);
// C103 review: the deck before the question carries the old grid's cells
// (Interact upright at 5), so a rotation with the question open must not
// draw it on the new grid, where cell 5 is East's (sideways).
var wasSidewaysGrey = win.ViewportFit.isSidewaysPhone;
win.ViewportFit.isSidewaysPhone = function () { return !wasSidewaysGrey(); };
win.screen = { width: win.screen.height, height: win.screen.width };
sandbox.screen = win.screen;
D.applyDeck();
var rotGrey = D._deckMemo.cells;
check('3f, C103: rotated under the question, the old grid\'s Interact is not drawn, cell 5 is a greyed arrow',
    [rotGrey.length > 12, rotGrey.findIndex(function (c) { return c.id === 'b00000004'; }), rotGrey[5].kind, rotGrey[5].held],
    [true, -1, 'move', true]);
win.ViewportFit.isSidewaysPhone = wasSidewaysGrey;
win.screen = { width: win.screen.height, height: win.screen.width };
sandbox.screen = win.screen;
D.applyDeck();
check('3f, C15: a prompt holds the Map tab\'s T and exits button',
    [mapWays().length > 0, mapWays().every(function (c) { return c.held === true; })], [true, true]);
var beforeMap = presses.length;
clock += 600;
D._deckTap(mapWest(), 'map');
check('3f: a held arrow on the Map tab sends nothing', presses.length, beforeMap);
clock += 600;
D.setButtons(talkTop(3, 7000));
check('3f, C15: in a talk the Map tab\'s T is live', mapWays().some(function (c) { return !!c.held; }), false);
clock += 600;
D._deckTap(mapWest(), 'map');
check('3f: and its arrow walks (breaking off the talk, as typing does)', presses[presses.length - 1], ['m4', false]);
D._drawerActive = null;
D.applyDeck();
D.setButtons(null);

// --- a fight, wired (plan 3c, K1, K17, O6) -------------------------------------

var FIGHT = { state: 'combat', reset: false, top: [
    choice('b00000030', 0, 'Flee', { health: 1, flee: true }),
    choice('b00000041', 1, 'Bash', { home: 'shortcut', plain: true, dim: true, health: 3 }), choice('b00000042', 2, 'Trip', { home: 'shortcut', plain: true, dim: true, health: 4 }),
    choice('b00000051', 3, 'Taunt', { home: 'shortcut', health: 2 }),
    choice('b00000001', 5, 'Inter-\nact', { aria: 'Interact', opens: true }),
    choice('b00000043', 6, 'Kick', { home: 'shortcut', plain: true, dim: true, health: 5 }), choice('b00000044', 7, 'Grap-\nple', { home: 'shortcut', plain: true, dim: true, health: 6 }),
    choice('b00000052', 8, 'Re-\nnew', { home: 'shortcut', health: 7 })] };
D._drawerActive = null;
D.setMoves(tower);
clock += 600;
D.setButtons(FIGHT);
check('3c: a fight draws the server\'s cells on the deck, no arrow left',
    labelsNow(), ['Flee', 'Bash', 'Trip', 'Taunt', 'empty', 'Inter-\nact', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty', 'empty', 'empty']);
check('3c: a dimmed special attack is drawn dim and plain (O6) and stays a live button',
    [deck.children[1].className.split(' ').indexOf('deck-dim') >= 0, deck.children[1].className.split(' ').indexOf('deck-shortcut'), deck.children[1].disabled],
    [true, -1, false]);
clock += 600;
var before3c = presses.length;
D._deckTap(1, 'deck');
check('3c: and presses its id', presses.slice(before3c), [['b00000041', false]]);
D._drawerActive = 'map';
D.applyDeck();
check('3c, K17: the Map tab\'s first cell is the deck\'s Flee', [D._mapMemo.cells[0].kind, D._mapMemo.cells[0].id], ['srv', 'b00000030']);
clock += 600;
D._deckTap(0, 'map');
check('3c, K17: Flee on the Map tab presses the same id', presses[presses.length - 1], ['b00000030', false]);
D.setDeckMode('dead');
check('3c: dead, the Map tab\'s grid takes deck-dead as the deck does',
    [deck.classList.contains('deck-dead'), mapDeck.classList.contains('deck-dead')], [true, true]);
D.setDeckMode('');
check('3c: and drops it on respawn', mapDeck.classList.contains('deck-dead'), false);
D._drawerActive = null;
D.applyDeck();
D.setButtons(null);

// --- the Health tab's buttons, wired (plan 3c, O3 to O5) -------------------------

var vitalsDeck = new FakeEl('div');
vitalsDeck.hidden = true;
D._vitalsDeck = vitalsDeck;
// The tab card (#dash-drawer): in a fight it takes deck-fight, which gives
// the Health card the Map's taller cap (owner ruling O8, dashboard.css).
var drawer3c = new FakeEl('div');
D._drawer = drawer3c;
function fightCard() { return drawer3c.classList.contains('deck-fight'); }
function healthLabels() { return D._vitalsMemo.cells.map(function (c) { return c.kind === 'srv' ? c.label : c.kind; }); }
var FREE3c = { state: 'free', reset: false, top: [
    choice('b00000001', 5, 'Inter-\nact', { aria: 'Interact', opens: true }),
    choice('b00000002', 9, 'Attack', { long: true, opens: true, longOpens: true, health: 1 })], side: [
    choice('b00000061', 1, 'Bash', { home: 'shortcut', plain: true, opens: true, health: 3 }),
    choice('b00000062', 2, 'Trip', { home: 'shortcut', plain: true, opens: true, health: 4 }),
    choice('b00000063', 6, 'Venom\ncoat', { home: 'shortcut', plain: true, health: 5 })] };
D._drawerActive = null;
D.setMoves(tower);
clock += 600;
D.setButtons(FREE3c);
check('3c: Health closed: its buttons stay hidden', vitalsDeck.hidden, true);
D._drawerActive = 'vitals';
D.applyDeck();
check('3c, O3, O5: Health open out of a fight: Attack and the special attacks, four rows of two at the deck\'s size',
    [vitalsDeck.hidden, healthLabels(), vitalsDeck.style.getPropertyValue('--deck-cols'), vitalsDeck.style.getPropertyValue('--deck-btn')],
    [false, ['Attack', 'empty', 'Bash', 'Trip', 'Venom\ncoat', 'empty', 'empty', 'empty'], '2', '48px']);
check('O8: out of a fight the card keeps the 30% cap (no deck-fight)', fightCard(), false);
clock += 600;
var beforeH = presses.length;
D._deckTap(4, 'vitals');
check('3c, O3: a special attack there presses its id, as on the deck', presses.slice(beforeH), [['b00000063', false]]);
clock += 600;
var beforeOpen = opens.length;
D._deckTap(0, 'vitals');
check('3c, O3: Attack there opens its pick (Char.Button.Open, the same id)',
    opens.slice(beforeOpen).map(function (o) { return [o.id, o.long]; }), [['b00000002', false]]);
D.setLevel({ seq: opens[opens.length - 1].seq, parent: 'b00000002', state: 'free', room: 5243, back: null, stay: false,
    items: [choice('b00007001', 0, 'Straw\nEffigy'), choice('b00007002', 1, 'Rat')] });
check('3c: the pick is drawn on Health\'s grid, Back first', healthLabels().slice(0, 3), ['back', 'Straw\nEffigy', 'Rat']);
clock += 600;
D._deckTap(1, 'vitals');
check('3c: a pick there presses its id, and Health shows its buttons again',
    [presses[presses.length - 1], healthLabels()[0]], [['b00007001', false], 'Attack']);
flushTimers();
clock += 600;
D.setButtons(FIGHT);
check('3c, O3: in a fight Health shows Flee, the special attacks and the contextual slots',
    healthLabels(), ['Flee', 'Taunt', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty']);
check('O8: Char.Buttons in state combat: the card takes deck-fight (the Map\'s taller cap)', fightCard(), true);
// Sideways (O8): two rows of four, the slots laid row by row.
var wasSidewaysO8 = win.ViewportFit.isSidewaysPhone;
win.ViewportFit.isSidewaysPhone = function () { return true; };
win.screen = { width: 800, height: 360 };
sandbox.screen = win.screen;
D.applyDeck();
check('O8: sideways, Health is two rows of four, Flee, context 1 and moves 1 and 2 on the first',
    [vitalsDeck.style.getPropertyValue('--deck-cols'), vitalsDeck.style.getPropertyValue('--deck-pad'), healthLabels()],
    ['4', '4px', ['Flee', 'Taunt', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty']]);
win.ViewportFit.isSidewaysPhone = wasSidewaysO8;
win.screen = { width: 360, height: 800 };
sandbox.screen = win.screen;
D.applyDeck();
check('O8: upright again, four rows of two', vitalsDeck.style.getPropertyValue('--deck-cols'), '2');
check('3c: the same ids as the deck (P11)', D._vitalsMemo.cells.slice(0, 7).map(function (c) { return c.id; }),
    [0, 3, 1, 2, 6, 7, 8].map(function (i) { return D._deckMemo.cells[i].id; }));
clock += 600;
var beforeF = presses.length;
D._deckTap(0, 'vitals');
check('3c: Flee there presses its id', presses.slice(beforeF), [['b00000030', false]]);
clock += 600;
D.deckLongPress(vitalsDeck.children[4]);
check('3c: a long press in Health\'s grid is that grid\'s (Kick, where the deck\'s cell 4 is empty)',
    presses[presses.length - 1], ['b00000043', false]);
D._deckFingerDown(4, 'vitals');
check('3c: a finger down there remembers that grid\'s cell', [D._fingerCell.which, D._fingerCell.cell.label], ['vitals', 'Kick']);
D._deckFingerUp();
D.setDeckMode('dead');
check('3c: dead, Health\'s grid takes deck-dead', vitalsDeck.classList.contains('deck-dead'), true);
D.setDeckMode('');
doc.documentElement.classList.add('keyboard-open');
D.applyDeck();
check('3c: the keyboard up hides Health\'s buttons, as it hides the Map tab\'s', vitalsDeck.hidden, true);
doc.documentElement.classList.remove('keyboard-open');
D.applyDeck();
check('3c: keyboard down: they show again', vitalsDeck.hidden, false);
var store3c = win.localStorage;
win.localStorage = { getItem: function () { return 'never'; }, setItem: function () {} };
D.applyDeck();
check('3c: touch controls Never: no buttons on Health', vitalsDeck.hidden, true);
check('O8: touch controls Never: the card drops deck-fight', fightCard(), false);
win.localStorage = store3c;
D.applyDeck();
check('3c: touch controls back on: they show again', vitalsDeck.hidden, false);
check('O8: touch controls back on in the fight: deck-fight again', fightCard(), true);
clock += 600;
D.setButtons(FREE3c);
check('O8: Char.Buttons in any other state: the card drops deck-fight', fightCard(), false);
clock += 600;
D.setButtons(FIGHT);
D.setButtons(null);
check('O8: disconnected (Char.Buttons null): the card drops deck-fight', fightCard(), false);
clock += 600;
D.setButtons(FIGHT);
['column', 'slim', 'wide'].forEach(function (m) {
    D.mode = m;
    D.applyDeck();
    check('3c: ' + m + ' mode (desktop or tablet): no buttons on Health', vitalsDeck.hidden, true);
});
D.mode = 'phone';
D._drawerActive = null;
D.applyDeck();
check('3c: Health closed: hidden', vitalsDeck.hidden, true);
D.setButtons(null);
D._vitalsDeck = null;
D._drawer = null;

delete win.ViewportFit;
win.screen = undefined;
D.setMoves(null);

// --- the tab bar draws its icons with touchdeck.js lineIcon -----------------
// One stroke-path icon builder for the client (unify rule): the phone tab
// bar's round tabs (makeTabBar) and the deck's icons share TouchDeck.lineIcon.

D._buildPhone();
var bar = D._phoneTabs.el;
var tabs = bar.children.filter(function (c) { return c.tagName === 'button'; });
// The tab icons as dashboard.js PANEL_TABS writes them.
var want = {};
SRC.replace(/^\s*(\w+):\s*\{ label: "[^"]+",\s*icon: \[([^\]]*)\] \}/mg, function (_, name, list) {
    want[name] = list.split(',').map(function (s) { return s.trim().replace(/^"|"$/g, ''); });
});
check('the tab bar has a tab per panel (PANEL_TABS read)', tabs.map(function (t) { return t.dataset.panel; }), Object.keys(want));
check('PANEL_TABS was read', Object.keys(want).length > 0, true);
check('every tab draws one line icon: a 24 box SVG, hidden from screen readers, its own paths',
    tabs.map(function (t) {
        var svg = t.children[0];
        return [t.children.length, svg.tagName, svg.ns, svg.attrs.viewBox, svg.attrs['aria-hidden'], svg.attrs.focusable,
            svg.attrs['class'] === undefined, svg.children.map(function (p) { return p.attrs.d; })];
    }),
    tabs.map(function (t) {
        return [1, 'svg', 'http://www.w3.org/2000/svg', '0 0 24 24', 'true', 'false', true, want[t.dataset.panel]];
    }));
check('dashboard.js keeps no stroke-path loop of its own', /createElementNS/.test(SRC), false);

// --- the deck report (plan 3a-2, D40) ----------------------------------------

var reports = [];
D.setDeckSender(function (id) { pressed.push(id); }, function (line) { typed.push(line); }, null,
    function (rep) { reports.push(rep); return true; });
D.deckConnected();
check('a new connection reports the deck at once', reports, [{ rows: 2, cols: 6, reserved: [], touch: true, cellChars: 6 }]);
D.applyDeck();
check('the same deck is not reported twice', reports.length, 1);
col.clientWidth = 330;
D.applyDeck();
check('(the deck drew 44px buttons)', deck.classList.contains('deck-small'), true);
check('44px buttons still fit six characters: no new report', reports.length, 1);
col.clientWidth = 346;
D.deckConnected();
check('a reconnect reports again (D40)', reports.length, 2);

// cellChars follows the page's --deck-label (P18): at 8px a 48px button
// holds floor(46 / 4.8) = 9 characters, never the 12px fallback's 6.
win.getComputedStyle = function () {
    return { getPropertyValue: function (k) { return k === '--deck-label' ? ' 8px' : ''; } };
};
D._labelPxRead = 0;
D.deckConnected();
check('cellChars comes from --deck-label', reports[reports.length - 1].cellChars, 9);
delete win.getComputedStyle;
D._labelPxRead = 0;
D.deckConnected();
check('(back to the 12px fallback)', reports[reports.length - 1].cellChars, 6);

// The controls switched off are reported too: the last shape, touch off.
win.localStorage = { getItem: function () { return 'never'; }, setItem: function () {} };
var before = reports.length;
D.applyDeck();
check('Touch controls on Never reports the deck off',
    [reports.length - before, reports[reports.length - 1]],
    [1, { rows: 2, cols: 6, reserved: [], touch: false, cellChars: 0 }]);
win.localStorage = { getItem: function () { return 'always'; }, setItem: function () {} };
D.applyDeck();
check('on again reports the deck on', reports[reports.length - 1].touch, true);

// A send that failed (the sender returned false) is not remembered, so the
// same report goes again on the next pass.
var refused = [];
D.setDeckSender(function (id) { pressed.push(id); }, function (line) { typed.push(line); }, null,
    function (rep) { refused.push(rep); return false; });
D.deckConnected();
D.applyDeck();
check('a refused report is sent again', refused.length, 2);
D.setDeckSender(function (id) { pressed.push(id); }, function (line) { typed.push(line); });

// --- the one other exit where Stand was (#1044) -------------------------------

var realNow = D._now, clock = 100000;
D._now = function () { return clock; };
var ROLE = { id: 'b0000000a', cell: 5, label: 'Inter-\nact', aria: 'Interact', kind: 'command', home: 'fixed', opens: true };
D.setMoves(room(5400, { gate: e('named', 'xcccc0001') }));
D.setButtons({ state: 'free', reset: true, top: [{ id: 'b0000000b', cell: 3, label: 'Stand', aria: 'Stand', kind: 'command', home: 'shortcut' }, ROLE] });
clock += 1000;
var sentBefore = pressed.length;
deck.children[3].focus();
D._deckTap(3);
check('Stand is pressed', pressed.slice(sentBefore), ['b0000000b']);
D.setButtons({ state: 'free', reset: false, top: [ROLE] });
check('(the one other exit takes its place)', [D._deckMemo.cells[3].kind, D._deckMemo.cells[3].slot], ['exit', true]);
check('the focus goes on to the first server button', focused(), '5');
clock += 250;
D._deckTap(3);
check('a second tap on Stand never walks out', pressed.slice(sentBefore), ['b0000000b']);
clock += 250;
D._deckTap(3);
check('half a second later the exit goes', pressed.slice(sentBefore), ['b0000000b', 'xcccc0001']);
D._now = realNow;

// The inventory tile's quest gear mark draws the Quests tab's own icon.
check('panelIcon gives a tab\'s icon paths, null for no tab',
    [Array.isArray(D.panelIcon('quests')) && D.panelIcon('quests').length > 0, D.panelIcon('nope')], [true, null]);

// --- #988: hide the deck before login and after logout/quit ------------------
D.setButtons(null);
check('#988: before login (no buttons), slot is hidden and empty', [slot.hidden, slot.dataset.shows, slot.classList.contains('deck-on')], [true, 'empty', false]);
D.setMoves({ num: 0, exitsv2: {} });
D.setButtons({ state: 'free', top: [{ id: 'r1', cell: 0, label: 'Interact', aria: 'Interact', kind: 'command', home: 'fixed' }] });
check('#988: in The Void (buttons arrived), slot shows deck', [slot.hidden, slot.dataset.shows, slot.classList.contains('deck-on')], [false, 'deck', true]);
D.setButtons({ state: '', top: null, reset: true });
check('#988: server clear on quit hides deck and clears stale moves', [slot.hidden, slot.dataset.shows, slot.classList.contains('deck-on'), D._moves], [true, 'empty', false, null]);

process.exit(failures ? 1 : 0);
