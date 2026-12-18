// touchdeck-combat.test.js: the deck in a fight (touch arc spec 3, plan
// 3c, #779): the combat top drawn from Char.Buttons alone (K1), the
// special attacks drawn plain (O6, K21) and the Map tab per state (K17).
// Pure functions of touchdeck.js.
//
// Run:  node tools/jstest/touchdeck-combat.test.js
'use strict';

var path = require('path');
var TD = require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'touchdeck.js'));

var failures = 0;
function check(name, got, want) {
    var g = JSON.stringify(got), w = JSON.stringify(want);
    // A value that never arrived (undefined) never passes.
    if (g !== undefined && g === w) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  got ' + g + ', want ' + w);
}

var PHONE = TD.shape(344, 600, true, false);   // 2 by 6 at 48px
var SIDE = TD.shape(0, 300, true, true);       // 5 by 3, Menu in cell 14
var T0 = 10000;
var MOVES = { north: 'm1', south: 'm2', east: 'm3', west: 'm4', up: 'm5', down: 'm6' };
function ex(kind, id) { return { num: 1, dx: 0, dy: 0, dz: 0, details: [], kind: kind, id: id }; }
var tower = TD.moves({ num: 5243, dark: false, exitsv2: { west: ex('compass', 'm4'), shrine: ex('named', 'x1'), ledge: ex('named', 'x2') }, moves: MOVES, darkmarks: {} }, '');
// One other exit (#1044): the exit itself takes the exits button's place.
var lone = TD.moves({ num: 5244, dark: false, exitsv2: { west: ex('compass', 'm4'), start: ex('named', 'xs') }, moves: MOVES, darkmarks: {} }, '');
var pitch = TD.moves({ num: 6418, dark: true, exitsv2: {}, moves: MOVES, darkmarks: {} }, '');

// A button as Char.Buttons sends it (internal/buttons Button). Its id is
// the server's and opaque to the client.
function btn(id, cell, label, extra) {
    var b = { id: id, cell: cell, label: label, aria: label, icon: '', kind: 'command', home: 'fixed',
              dim: false, long: false, opens: false, longOpens: false, pin: false };
    if (extra) Object.keys(extra).forEach(function (k) { b[k] = extra[k]; });
    return b;
}
// A special attack (K2: a shortcut, home shortcut kept, drawn plain, O6
// and K21; dimmed while the shared cooldown runs, K7) and a contextual
// cell (a shortcut with the dotted edge). health is the button's slot on
// the Health tab's grid, as the server names it (Button.Health, layout.go
// healthSlots): in a fight Flee 1, context 1 2, the moves 3 to 6, context
// 2 7, context 3 8; out of a fight Attack 1, the moves 3 to 6.
function move(id, cell, label, health) { return btn(id, cell, label, { home: 'shortcut', plain: true, dim: true, health: health }); }
function ctx(id, cell, label, health) { return btn(id, cell, label, { home: 'shortcut', health: health }); }
var FLEE = btn('b00000030', 0, 'Flee', { health: 1, flee: true });
var INTERACT_UP = btn('b00000001', 5, 'Inter-\nact', { aria: 'Interact', opens: true });
var INTERACT_SIDE = btn('b00000001', 8, 'Inter-\nact', { aria: 'Interact', opens: true });
// The approved mockup's fight (final-review.html, S45). Upright: Flee 0,
// moves 1, 2, 6, 7, Taunt 3, Renew 8.
var COMBAT = { state: 'combat', reset: false, top: [FLEE,
    move('b00000041', 1, 'Bash', 3), move('b00000042', 2, 'Trip', 4), ctx('b00000051', 3, 'Taunt', 2), INTERACT_UP,
    move('b00000043', 6, 'Kick', 5), move('b00000044', 7, 'Grap-\nple', 6), ctx('b00000052', 8, 'Re-\nnew', 7)] };
// Sideways: Flee 0, moves 1 to 4, Taunt 5, Renew 6, Potion 12 (row 5's first cell).
var COMBAT_SIDE = { state: 'combat', reset: false, top: [FLEE,
    move('b00000041', 1, 'Bash', 3), move('b00000042', 2, 'Trip', 4), move('b00000043', 3, 'Kick', 5), move('b00000044', 4, 'Grap-\nple', 6),
    ctx('b00000051', 5, 'Taunt', 2), ctx('b00000052', 6, 'Re-\nnew', 7), INTERACT_SIDE, ctx('b00000053', 12, 'Potion', 8)] };
var FREE = { state: 'free', reset: false, top: [INTERACT_UP] };

// The deck holding msg at page, as dashboard.js applyDeck draws it.
function at(msg, page) { return TD.stateWith(TD.buttonsIn(TD.deckStart(), msg, T0), { page: page || 0 }); }
function draw(msg, s, model) { return TD.deckCells(model || tower, s, at(msg)); }
function labels(list) { return list.map(function (c) { return c.kind === 'srv' ? c.label : c.kind; }); }
function kinds(list) { return list.map(function (c) { return c.kind === 'move' ? c.dir : c.kind; }); }
function E(n) { return Array(n).fill('empty'); }

// --- the combat top (K1) -----------------------------------------------------

check('upright: Flee, four moves and two contextual cells take the T and the exits cell (the mockup)',
    labels(draw(COMBAT, PHONE)), ['Flee', 'Bash', 'Trip', 'Taunt', 'empty', 'Inter-\nact', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty', 'empty', 'empty']);
check('sideways: Flee, four moves, Taunt and Renew, Potion in row 5, Menu kept',
    labels(draw(COMBAT_SIDE, SIDE)),
    ['Flee', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Taunt', 'Re-\nnew', 'empty', 'Inter-\nact', 'empty', 'empty', 'empty', 'Potion', 'empty', 'menu']);
check('a place the server leaves empty in a fight stays empty: no dimmed arrow, no exits button',
    kinds(draw({ state: 'combat', reset: false, top: [FLEE, INTERACT_UP] }, PHONE)),
    ['srv', 'empty', 'empty', 'empty', 'empty', 'srv', 'empty', 'empty', 'empty', 'empty', 'empty', 'empty']);
check('a pitch-dark fight: no dark arrow and no Dark tile either',
    kinds(draw({ state: 'combat', reset: false, top: [FLEE] }, PHONE, pitch)).filter(function (k) { return k !== 'empty' && k !== 'srv'; }), []);
var c = draw(COMBAT, PHONE);
check('the cells keep the server\'s fields: Flee fixed and live, a move a dimmed plain shortcut, Taunt a live dotted shortcut',
    [[c[0].home, c[0].dim, c[0].plain], [c[1].home, c[1].dim, c[1].plain], [c[3].home, c[3].dim, c[3].plain]],
    [['fixed', false, false], ['shortcut', true, true], ['shortcut', false, false]]);
var cst = at(COMBAT);
check('Flee presses its id', TD.tap(cst, c[0], T0 + 600, false, {}).send, 'b00000030');
check('a dimmed move still presses (P6: the game says it is not ready)', TD.tap(cst, c[1], T0 + 600, false, {}).send, 'b00000041');
check('mode dead: Flee does not press (P6)', TD.tap(cst, c[0], T0 + 600, false, { dead: true }).send, '');
check('before any Char.Buttons a fight (Commands.State) still dims 2b\'s T, as before',
    TD.deckCells(TD.moves({ num: 5243, dark: false, exitsv2: { west: ex('compass', 'm4') }, moves: MOVES, darkmarks: {} }, 'combat'), PHONE, TD.deckStart())[6].combat, true);
check('out of a fight the T is 2b\'s, as before', kinds(draw(FREE, PHONE)).slice(0, 4), ['up', 'north', 'down', 'other']);

// --- drawing -----------------------------------------------------------------

function El(tag) { this.tagName = tag.toUpperCase(); this.children = []; this.attrs = {}; this.className = ''; this.textContent = ''; this.disabled = false; }
El.prototype.appendChild = function (k) { this.children.push(k); k.parentNode = this; return k; };
El.prototype.removeChild = function (k) { this.children.splice(this.children.indexOf(k), 1); return k; };
El.prototype.replaceChild = function (n, o) { this.children[this.children.indexOf(o)] = n; n.parentNode = this; return o; };
El.prototype.setAttribute = function (k, v) { this.attrs[k] = String(v); };
El.prototype.getAttribute = function (k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; };
El.prototype.removeAttribute = function (k) { delete this.attrs[k]; };
Object.defineProperty(El.prototype, 'firstChild', { get: function () { return this.children[0] || null; } });
var fakeDoc = { createElement: function (t) { return new El(t); }, createElementNS: function (ns, t) { return new El(t); } };
function cls(el) { return el.className.split(' '); }

var deckEl = new El('div');
TD.render(deckEl, c, fakeDoc);
var fleeEl = deckEl.children[0], bashEl = deckEl.children[1], tauntEl = deckEl.children[3];
check('Flee: a plain server button, no dotted ring, no corner mark, not dim',
    [cls(fleeEl).indexOf('deck-srv') >= 0, cls(fleeEl).indexOf('deck-shortcut'), cls(fleeEl).indexOf('deck-long'), cls(fleeEl).indexOf('deck-dim'), fleeEl.disabled],
    [true, -1, -1, -1, false]);
check('a special attack: dimmed, drawn plain with no dotted ring (O6), still a live button',
    [cls(bashEl).indexOf('deck-dim') >= 0, cls(bashEl).indexOf('deck-shortcut'), bashEl.disabled], [true, -1, false]);
check('a contextual slot keeps the shortcut\'s dotted ring (Taunt)',
    [cls(tauntEl).indexOf('deck-srv') >= 0, cls(tauntEl).indexOf('deck-shortcut') >= 0], [true, true]);
check('an empty place in a fight is a slot, not a button', [deckEl.children[4].tagName, deckEl.children[4].className], ['SPAN', 'deck-slot']);

// --- the Map tab per state (K17, D31) ----------------------------------------

var mapS = TD.mapShape(PHONE, false), mapSide = TD.mapShape(PHONE, true);
function mapAt(msg, ms) { return TD.mapCells(tower, ms || mapS, at(msg)); }
var mc = mapAt(COMBAT);
check('in a fight the Map\'s T gives its first cell to the deck\'s Flee, same id (P11)',
    [kinds(mc), mc[0].id], [['srv', 'north', 'down', 'west', 'south', 'east', 'other', 'empty', 'empty'], 'b00000030']);
check('the other arrows dim and still press (the game refuses them with the fight\'s line, S35)',
    [mc.filter(function (x) { return x.kind === 'move'; }).every(function (x) { return x.combat === true && !x.held; }),
     TD.tap(at(COMBAT), mc[3], T0 + 600, false, {}).send],
    [true, 'm4']);
check('the exits button holds in a fight (the deck has none, K1)', [mc[6].held, TD.tap(at(COMBAT), mc[6], T0 + 600, false, {}).level], [true, 'top']);
var marked = mapAt({ state: 'combat', reset: false, top: [btn('b00000097', 0, 'Not\nFlee'), btn('b00000030', 4, 'Flee', { flee: true })] });
check('the Map finds Flee by the server\'s mark (Button.Flee), never by its deck cell',
    [marked[0].kind, marked[0].id], ['srv', 'b00000030']);
check('Flee on the Map presses its id',TD.tap(at(COMBAT), mc[0], T0 + 600, false, {}).send, 'b00000030');
var ms2 = mapAt(COMBAT_SIDE, mapSide);
check('two rows of four (a sideways phone): Flee takes the up arrow\'s cell too', [kinds(ms2)[0], ms2[0].id], ['srv', 'b00000030']);
var plainQ = mapAt({ state: 'prompt', reset: false, top: [btn('b00003001', 1, '1')] });
check('a question outside a fight: the up arrow, held, as before', [plainQ[0].kind, plainQ[0].held], ['move', true]);
check('free: no Flee on the Map', kinds(mapAt(FREE))[0], 'up');
var talkMap = mapAt({ state: 'dialogue', reset: false, top: [btn('b00005001', 1, '1')] });
check('a talk: the Map\'s T live, no Flee', [kinds(talkMap)[0], talkMap.some(function (x) { return !!x.held; })], ['up', false]);
var sleepMap = mapAt({ state: 'asleep', reset: false, top: [INTERACT_UP] });
check('asleep: the Map\'s T live, no Flee', [kinds(sleepMap)[0], sleepMap.some(function (x) { return !!x.held; })], ['up', false]);

// --- one other exit holds and blanks as the exits button does (#1044) ---------

var loneAsleep = { state: 'asleep', reset: false, top: [INTERACT_UP] };
check('free: the lone exit is drawn in the exits slot on the deck',
    [kinds(TD.deckCells(lone, PHONE, at(FREE))).slice(0, 4), TD.deckCells(lone, PHONE, at(FREE))[3].slot], [['up', 'north', 'down', 'exit'], true]);
check('in a fight the deck blanks the lone exit\'s place, as the exits button\'s',
    kinds(TD.deckCells(lone, PHONE, at(COMBAT)))[3], 'srv');
check('in a fight the deck leaves the place empty when the server sends nothing there',
    kinds(TD.deckCells(lone, PHONE, at({ state: 'combat', reset: false, top: [FLEE] })))[3], 'empty');
check('asleep the deck blanks the lone exit\'s place',
    kinds(TD.deckCells(lone, PHONE, at(loneAsleep)))[3], 'empty');
var loneFight = TD.mapCells(lone, mapS, at(COMBAT));
check('in a fight the Map holds the lone exit: held, disabled, no tap',
    [loneFight[6].kind, loneFight[6].held, TD.tap(at(COMBAT), loneFight[6], T0 + 600, false, {}).send], ['exit', true, '']);
var lonePrompt = TD.mapCells(lone, mapS, at({ state: 'prompt', reset: false, top: [btn('b00003001', 1, '1')] }));
check('under a prompt the Map holds the lone exit',
    [lonePrompt[6].kind, lonePrompt[6].held, TD.tap(at({ state: 'prompt', reset: false, top: [btn('b00003001', 1, '1')] }), lonePrompt[6], T0 + 600, false, {}).send], ['exit', true, '']);
var loneHeldEl = new El('div');
TD.render(loneHeldEl, loneFight, fakeDoc);
check('a held lone exit is a disabled button with no corner mark',
    [loneHeldEl.children[6].disabled, cls(loneHeldEl.children[6]).indexOf('deck-held') >= 0, cls(loneHeldEl.children[6]).indexOf('deck-nest')], [true, true, -1]);
check('asleep: the Map\'s lone exit stays live',
    [TD.mapCells(lone, mapS, at(loneAsleep))[6].kind, !!TD.mapCells(lone, mapS, at(loneAsleep))[6].held], ['exit', false]);
check('a greyed deck (a question with nothing to pick) holds the lone exit',
    TD.deckCells(lone, PHONE, at({ state: 'prompt', reset: false, top: [] }))[3].held, true);

// --- the Health tab's buttons (plan 3c, O3 to O5) --------------------------------

var HS = TD.healthShape(PHONE, false);
check('Health: four rows of two at the deck\'s size, 120px wide (2 * 48 + 8 + 2 * 8)',
    [HS.rows, HS.cols, HS.button, HS.gap, HS.width], [4, 2, 48, 8, 120]);
check('Health: 44px when the deck is small', TD.healthShape(TD.shape(330, 600, true, false), false).button, 44);
// Sideways (owner ruling O8, 2026-12-02): two rows of four, as the Map
// tab's grid, 112px tall (2 * 48 + 8 + 2 * 4), so they fit the Map's card
// floor (touch-targets.test.js MAP_CARD_MIN).
var HSS = TD.healthShape(SIDE, true);
check('Health sideways (O8): two rows of four at the deck\'s size, 112px tall (2 * 48 + 8 + 2 * 4)',
    [HSS.rows, HSS.cols, HSS.button, HSS.gap, HSS.pad, HSS.height], [2, 4, 48, 8, 4, 112]);
check('Health in a fight, upright: [Flee, context 1], [move 1, move 2], [move 3, move 4], [context 2, context 3]',
    labels(TD.healthCells(at(COMBAT), HS)), ['Flee', 'Taunt', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty']);
check('Health in a fight, sideways: Potion (row 5\'s first cell) is the third contextual slot',
    labels(TD.healthCells(at(COMBAT_SIDE), HSS)), ['Flee', 'Taunt', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Re-\nnew', 'Potion']);
var sideRows = TD.healthCells(at(COMBAT_SIDE), HSS);
check('Health in a fight, sideways (O8): the slots laid row by row, [Flee, context 1, move 1, move 2] over [move 3, move 4, context 2, context 3]',
    [labels(sideRows.slice(0, HSS.cols)), labels(sideRows.slice(HSS.cols))],
    [['Flee', 'Taunt', 'Bash', 'Trip'], ['Kick', 'Grap-\nple', 'Re-\nnew', 'Potion']]);
check('Health: each button sits at the slot the server names (Button.Health), never at a place the client works out from its deck cell',
    labels(TD.healthCells(at({ state: 'combat', reset: false, top: [btn('b00000099', 11, 'Odd', { health: 2 }), btn('b00000098', 0, 'No\nslot')] }), HS)),
    ['empty', 'Odd', 'empty', 'empty', 'empty', 'empty', 'empty', 'empty']);
var noTaunt ={ state: 'combat', reset: false, top: COMBAT.top.filter(function (b) { return b.cell !== 3; }) };
check('Health: a slot the server leaves empty keeps the others in their places',
    labels(TD.healthCells(at(noTaunt), HS)), ['Flee', 'empty', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'Re-\nnew', 'empty']);
check('Health in a fight: the deck\'s ids (P11), never a role (Interact stays on the deck)',
    TD.healthCells(at(COMBAT), HS).slice(0, 7).map(function (x) { return x.id; }),
    [0, 3, 1, 2, 6, 7, 8].map(function (i) { return draw(COMBAT, PHONE)[i].id; }));
// Out of a fight: Attack from the top (Health slot 1), the special attacks
// from Top.Side (slots 3 to 6), each at its slot whatever its deck cell.
var ATTACK = btn('b00000002', 9, 'Attack', { long: true, opens: true, longOpens: true, health: 1 });
function side(cells) {
    return [move('b00000061', cells[0], 'Bash', 3), move('b00000062', cells[1], 'Trip', 4),
            move('b00000063', cells[2], 'Kick', 5), move('b00000064', cells[3], 'Grap-\nple', 6)].map(function (b) {
        return TD.stateWith(b, { dim: false, opens: true });
    });
}
var FREE_SIDE = { state: 'free', reset: false, top: [INTERACT_UP, ATTACK], side: side([1, 2, 6, 7]) };
var hf = TD.healthCells(at(FREE_SIDE), HS);
check('Health out of a fight: [Attack, empty], the special attacks from Top.Side, [empty, empty]',
    labels(hf), ['Attack', 'empty', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'empty', 'empty']);
check('Health out of a fight, sideways: the same places from the side column\'s cells',
    labels(TD.healthCells(at({ state: 'free', reset: false, top: [INTERACT_SIDE, ATTACK], side: side([1, 2, 3, 4]) }), HSS)),
    ['Attack', 'empty', 'Bash', 'Trip', 'Kick', 'Grap-\nple', 'empty', 'empty']);
check('Health out of a fight: a special attack not sent leaves its place empty',
    labels(TD.healthCells(at({ state: 'free', reset: false, top: [ATTACK], side: [side([1, 2, 6, 7])[0], side([1, 2, 6, 7])[2]] }), HS)),
    ['Attack', 'empty', 'Bash', 'empty', 'Kick', 'empty', 'empty', 'empty']);
check('Health asleep: Attack and the special attacks as when free',
    labels(TD.healthCells(at({ state: 'asleep', reset: false, top: [ATTACK], side: side([1, 2, 6, 7]) }), HS)).slice(0, 4),
    ['Attack', 'empty', 'Bash', 'Trip']);
var hst = at(FREE_SIDE);
check('Health: a special attack opens its pick as the deck\'s would (same id), and is drawn plain',
    [TD.tap(hst, hf[2], T0 + 600, false, {}).open, hf[2].plain], [{ id: 'b00000061', seq: 1, long: false }, true]);
check('Health: Attack\'s long press opens its long level (same id)', TD.tap(hst, hf[0], T0 + 600, true, {}).open, { id: 'b00000002', seq: 1, long: true });
var pick = TD.stateWith(hst, { level: 'srv', srv: { seq: 1, state: 'free', room: 5243, back: null,
    items: [btn('b00007001', 0, 'Straw\nEffigy'), btn('b00007002', 1, 'Rat')] } });
check('Health: an open level (Attack\'s pick) is drawn whole on Health\'s grid, Back first',
    labels(TD.healthCells(pick, HS)), ['back', 'Straw\nEffigy', 'Rat', 'empty', 'empty', 'empty', 'empty', 'empty']);
check('Health: a question (never in a fight, O1) or no Char.Buttons yet: eight empty slots',
    [labels(TD.healthCells(at({ state: 'prompt', reset: false, top: [btn('b00003001', 1, '1')] }), HS)), labels(TD.healthCells(TD.deckStart(), HS))],
    [E(8), E(8)]);

process.exit(failures ? 1 : 0);
