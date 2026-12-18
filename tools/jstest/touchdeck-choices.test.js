// touchdeck-choices.test.js: the deck's choice states (touch arc spec 3
// section 8, plan 3f, #779, #976): a prompt question's answers, a long
// reply's Next and Stop, a talk's answer paging (Next and Topics, owner
// ruling 4), a talk's topics and a card, drawn from Char.Buttons alone;
// guard 8's rows for them, guard 4's "paging keeps Leave's cell", and the
// Map tab per state (D31, C15). Pure functions of touchdeck.js.
//
// Run:  node tools/jstest/touchdeck-choices.test.js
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

// A choice as Char.Buttons sends it in a choice state (plan 3f Task 5):
// cell is its place in the list from 1; a kind back choice takes cell 0.
// Every fixture below is what Task 5's choiceTop sends under owner ruling 1
// (a card's choices as words, a pinned Leave as its word, every other choice
// as its number then its text's marker, "1 [!]", C104; the words in the
// aria): the card is
// TestChoiceTop_ACardHasTopicsInTheBackSlotAndAPinnedLeave's top (Topics 0,
// Accept 1, Leave 2: the gap closed, C23; arias per C29); the page stop is
// TestChoiceTop_PagesShowNextAndStop's (Stop is not pinned); the talk's
// page stop is TestChoiceTop_PagesBeforeTheTopicsShowNextAndTopics's (Topics
// a plain command in cell 2, its line the pager's q); a card's page stop
// carries Choose in that cell instead (C71, C99:
// TestChoiceTop_PagesBeforeACardShowNextAndChoose). Check the two Task 5
// test names against the revised Task 5 before pasting.
function choice(id, cell, label, extra) {
    var b = { id: id, cell: cell, label: label, aria: label, kind: 'command', home: 'fixed', dim: false, pin: false };
    if (extra) Object.keys(extra).forEach(function (k) { b[k] = extra[k]; });
    return b;
}
// A talk list of n numbered topics and its Leave, pinned (C3); ids from base.
function talk(n, base) {
    var top = [], i;
    for (i = 1; i <= n; i++) top.push(choice('b' + (base + i), i, String(i), { aria: i + '. Topic ' + i }));
    top.push(choice('b' + (base + 99), n + 1, 'Leave', { pin: true, aria: (n + 1) + '. Leave' }));
    return { state: 'dialogue', top: top, reset: false };
}
var CARD = { state: 'dialogue', reset: false, top: [
    choice('b2001', 0, 'Topics', { kind: 'back', aria: '2. Topics' }),
    choice('b2002', 1, 'Accept', { aria: '1. Accept' }),
    choice('b2003', 2, 'Leave', { pin: true, aria: '3. Leave' })] };
var YESNO = { state: 'prompt', reset: false, top: [choice('b3001', 1, '1', { aria: '1. Yes' }), choice('b3002', 2, '2', { aria: '2. No' })] };
var TYPE = { state: 'prompt', reset: false, top: [], note: 'Type your answer' };
var PAGES = { state: 'pages', reset: false, note: 'Page 1 of 3', top: [
    choice('b4001', 1, 'Next', { aria: 'Next page' }), choice('b4002', 2, 'Stop', { aria: 'Stop reading' })] };
var PAGES_TALK = { state: 'pages', reset: false, note: 'Page 1 of 3', top: [
    choice('b4101', 1, 'Next', { aria: 'Next page' }), choice('b4102', 2, 'Topics', { aria: 'Skip to the topics' })] };
var PAGES_CARD = { state: 'pages', reset: false, note: 'Page 1 of 2', top: [
    choice('b4201', 1, 'Next', { aria: 'Next page' }), choice('b4202', 2, 'Choose', { aria: 'Skip to the choices' })] };

// The deck holding msg at page, as dashboard.js applyDeck draws it.
function at(msg, page) { return TD.stateWith(TD.buttonsIn(TD.deckStart(), msg, 0), { page: page || 0 }); }
function draw(msg, s, page) { return TD.deckCells(tower, s, at(msg, page)); }
function labels(list) { return list.map(function (c) { return c.kind === 'srv' ? c.label : c.kind; }); }
function isLeave(c) { return c.kind === 'srv' && c.label === 'Leave'; }
function E(n) { return Array(n).fill('empty'); }
function nums(a, b) { var r = [], i; for (i = a; i <= b; i++) r.push(String(i)); return r; }

// --- the talk list (section 5; the approved mockup's option A) ---------------

check('a talk of three: Back\'s cell empty, the numbers, Leave right after them',
    labels(draw(talk(3, 1000), PHONE)), ['empty', '1', '2', '3', 'Leave'].concat(E(7)));
var marked = { state: 'dialogue', reset: false, top: [
    choice('b1', 1, '1 [!]', { aria: '1. The wolf totem, a quest offered' }), choice('b2', 2, '2 [?]', { aria: '2. The lost purse, a quest to hand in' }),
    choice('b3', 3, '3', { dim: true, aria: '3. Why do your bones rattle?' }), choice('b4', 4, 'Leave', { pin: true, aria: '4. Leave' })] };
var mc = draw(marked, PHONE);
check('C104: the marked number as the server sends it (number, then the text\'s marker), the words in aria',
    [mc[1].label, mc[1].aria, mc[2].label], ['1 [!]', '1. The wolf totem, a quest offered', '2 [?]']);
check('C5: a heard topic is drawn dim and still presses', [mc[3].dim, TD.tap(at(marked), mc[3], T0, false, {}).send], [true, 'b3']);
check('the T and the exits button are gone: the choices replace them (C15)',
    draw(talk(3, 1000), PHONE).some(function (c) { return c.kind === 'move' || c.kind === 'other'; }), false);

// --- guard 4: paging keeps Leave's cell (C3) ---------------------------------

check('the guard can fail: ten topics and Leave fill the eleven cells, no More, Leave last',
    labels(draw(talk(10, 1000), PHONE)), ['empty'].concat(nums(1, 10), ['Leave']));
var long0 = draw(talk(14, 1000), PHONE, 0), long1 = draw(talk(14, 1000), PHONE, 1);
check('fourteen topics upright, page one: nine numbers, Leave, More',
    labels(long0), ['empty'].concat(nums(1, 9), ['Leave', 'page']));
check('page two: the last five, empty cells, Leave, More',
    labels(long1), ['empty'].concat(nums(10, 14), E(4), ['Leave', 'page']));
check('guard 4: Leave keeps its cell on every page', [long0.findIndex(isLeave), long1.findIndex(isLeave)], [10, 10]);
check('More cycles back to page one', labels(draw(talk(14, 1000), PHONE, 2))[1], '1');
var side0 = draw(talk(14, 1000), SIDE, 0), side1 = draw(talk(14, 1000), SIDE, 1);
check('sideways: Leave beside More, More beside Menu (section 5)',
    [side0[12].label, side0[13].kind, side0[14].kind, side1[12].label], ['Leave', 'page', 'menu', 'Leave']);
check('sideways page two: the last three', labels(side1).slice(1, 4), ['12', '13', '14']);
check('twelve topics and Leave fill the side column up to Menu, never over it',
    labels(draw(talk(12, 1000), SIDE)).slice(12), ['12', 'Leave', 'menu']);

// --- the card (C100) and a prompt with choices -------------------------------

var card = draw(CARD, PHONE);
check('a card: Topics in Back\'s cell, Accept, Leave (the mockup)', labels(card), ['Topics', 'Accept', 'Leave'].concat(E(9)));
check('Topics wears Back\'s shape but is a press, never the client\'s Back',
    [card[0].kind, card[0].backShape, card[0].id, card[0].aria], ['srv', true, 'b2001', '2. Topics']);
var yn = draw(YESNO, PHONE);
check('ruling 1: a yes or no question shows its numbers after the empty first cell, no Back (section 5)',
    labels(yn), ['empty', '1', '2'].concat(E(9)));
check('ruling 1: the answers\' words are in the aria', [yn[1].aria, yn[2].aria], ['1. Yes', '2. No']);

// --- free text (D28, C13, C103) and the pager's stop (#976, C14) -------------

// C103 (owner 2026-12-01, "step 10, yes fix both"; Malia: "it just shows an
// empty grid of missing buttons rather than greyed out buttons"): a question
// that wants typing keeps the deck the player had before it, every button
// greyed and unpressable but Menu, with the note after the last button.
// FREE is the free top with Interact in its upright cell (5), FREE_SIDE in
// its sideways one (8).
var FREE = { state: 'free', reset: false, top: [choice('r1', 5, 'Inter-\nact', { aria: 'Interact' })] };
var FREE_SIDE = { state: 'free', reset: false, top: [choice('r1', 8, 'Inter-\nact', { aria: 'Interact' })] };
// The deck after first, then msg arriving a second later.
function after(first, msg) { return TD.buttonsIn(TD.buttonsIn(TD.deckStart(), first, T0), msg, T0 + 1000); }
function kinds(list) { return list.map(function (c) { return c.kind; }); }
function allHeld(list) { return list.every(function (c) { return c.held === true; }); }
var freeDeck = TD.deckCells(tower, PHONE, TD.buttonsIn(TD.deckStart(), FREE, T0));
var typingSt = after(FREE, TYPE);
var typing = TD.deckCells(tower, PHONE, typingSt);
check('C103: premise, the free deck is the T, the exits button and Interact, nothing after East',
    [kinds(freeDeck).slice(0, 9), freeDeck[5].id, kinds(freeDeck).slice(9)], [['move', 'move', 'move', 'other', 'empty', 'srv', 'move', 'move', 'move'], 'r1', E(3)]);
check('C103: a free-text question keeps those buttons, each one greyed',
    [kinds(typing).slice(0, 9), typing[5].id, allHeld(typing.slice(0, 9))], [kinds(freeDeck).slice(0, 9), 'r1', true]);
check('C103: the note in the empty cells after the last button',
    [typing.length, typing[9]], [10, { kind: 'note', text: 'Type your answer', span: 3 }]);
var pressedOnGrey = typing.slice(0, 9).map(function (c) {
    var r = TD.tap(typingSt, c, T0 + 5000, false, {});
    return [r.send, r.typed, r.level, !!r.open];
});
check('C103: a press on any greyed button does nothing (no id, no typed line, no list)',
    pressedOnGrey.every(function (r) { return r[0] === '' && r[1] === '' && r[2] === 'top' && !r[3]; }), true);
var typingSide = TD.deckCells(tower, SIDE, after(FREE_SIDE, TYPE));
var sideMenu = typingSide[typingSide.length - 1];
check('C103 sideways: Interact greyed in its cell, the note in row four, Menu last and live',
    [typingSide[8].id, typingSide[8].held, typingSide[9].kind, typingSide[9].span, typingSide.length, sideMenu.kind, !!sideMenu.held],
    ['r1', true, 'note', 3, 13, 'menu', false]);
check('C103 sideways: Menu still works', TD.tap(after(FREE_SIDE, TYPE), sideMenu, T0 + 5000, false, {}).menu, true);
var answered = TD.deckCells(tower, PHONE, TD.buttonsIn(typingSt, FREE, T0 + 9000));
check('C103: when the question ends the deck is as before, nothing greyed', [kinds(answered), answered.some(function (c) { return c.held; })], [kinds(freeDeck), false]);
var afterTalk = TD.deckCells(tower, PHONE, TD.buttonsIn(after(FREE, talk(3, 1000)), TYPE, T0 + 2000));
check('C103: a talk in between is not what greys: the deck before the talk does',
    [kinds(afterTalk).slice(0, 9), afterTalk[5].id, allHeld(afterTalk.slice(0, 9))], [kinds(freeDeck).slice(0, 9), 'r1', true]);
var turned = TD.deckCells(tower, SIDE, TD.buttonsIn(TD.rotated(typingSt), TD.stateWith(TYPE, { reset: true }), T0 + 2000));
check('C103: rotated under the question, the upright Interact (cell 5) is not drawn on the side grid, where 5 is East',
    [turned.findIndex(function (c) { return c.id === 'r1'; }), turned[5].kind, turned[5].held, allHeld(turned.slice(0, 7)), turned[7].kind], [-1, 'move', true, true, 'note']);
var turnedFree = TD.rotated(TD.buttonsIn(TD.deckStart(), FREE, T0));
check('C38 kept: a rotation at the top of the free deck changes no level or page', [turnedFree.level, turnedFree.page, turnedFree.top === FREE], ['top', 0, true]);
var noBefore = draw(TYPE, PHONE);
check('C103: with no deck before (the page just loaded), the T and the exits button greyed, then the note',
    [kinds(noBefore).slice(0, 4), allHeld(noBefore.slice(0, 9)), noBefore[9].kind], [['move', 'move', 'move', 'other'], true, 'note']);
var waitingQ = TD.deckCells(tower, PHONE, after(FREE, { state: 'prompt', reset: false, top: [] }));
check('a prompt with nothing pending: the deck before, greyed, no note',
    [waitingQ.length, waitingQ[5].id, allHeld(waitingQ)], [12, 'r1', true]);
var pg = draw(PAGES, PHONE);
check('pages: Next, Stop, then the page count to the end of the row',
    [labels(pg).slice(0, 3), pg[3], pg.length], [['empty', 'Next', 'Stop'], { kind: 'note', text: 'Page 1 of 3', span: 3 }, 10]);
check('pages: the cells after the note are plain empty cells, not greyed', pg.slice(4).every(function (c) { return c.kind === 'empty' && !c.held; }), true);
check('pages sideways: the count takes row two', [draw(PAGES, SIDE)[3].kind, draw(PAGES, SIDE)[3].span], ['note', 3]);

// --- a talk's answer paging (owner ruling 4, option A) -----------------------

var pt = draw(PAGES_TALK, PHONE);
check('ruling 4: a talk\'s answer pages with Next, Topics, then the page count',
    [labels(pt).slice(0, 3), pt[3], pt.length], [['empty', 'Next', 'Topics'], { kind: 'note', text: 'Page 1 of 3', span: 3 }, 10]);
check('ruling 4: Topics here is an ordinary choice in cell 2: no Back ring, its words in the aria',
    [pt[2].kind, pt[2].backShape, pt[2].choice, pt[2].aria, pt[0].kind], ['srv', false, true, 'Skip to the topics', 'empty']);
var ptSt = TD.buttonsIn(TD.deckStart(), PAGES_TALK, T0);
var toList = TD.tap(ptSt, TD.deckCells(tower, PHONE, ptSt)[2], T0 + 600, false, {});
check('ruling 4: Topics sends its id and waits for the next deck (C19)',
    [toList.send, toList.stayUntil], ['b4102', T0 + 600 + TD.OPEN_TIMEOUT_MS]);
var listIn = TD.buttonsIn(TD.afterTap(ptSt, toList), talk(3, 1000), T0 + 900);
check('ruling 4: the list arriving (a state change) holds every cell and ends the wait',
    [listIn.level, listIn.page, listIn.stayUntil, listIn.guardUntil], ['top', 0, 0, T0 + 900 + TD.DOUBLE_TAP_MS]);
check('ruling 4: so a quick second tap never lands on topic 2',
    TD.tap(listIn, TD.deckCells(tower, PHONE, listIn)[2], T0 + 1000, false, {}).send, '');
var pc = draw(PAGES_CARD, PHONE);
check('C71, C99: a card\'s pitch pages with Next, Choose, then the page count',
    [labels(pc).slice(0, 3), pc[3]], [['empty', 'Next', 'Choose'], { kind: 'note', text: 'Page 1 of 2', span: 3 }]);
check('C71: Choose is an ordinary choice too: no Back ring, its words in the aria',
    [pc[2].kind, pc[2].backShape, pc[2].choice, pc[2].aria], ['srv', false, true, 'Skip to the choices']);
var pcSt = TD.buttonsIn(TD.deckStart(), PAGES_CARD, T0);
var toCard = TD.tap(pcSt, TD.deckCells(tower, PHONE, pcSt)[2], T0 + 600, false, {});
var cardAfterSkip = TD.buttonsIn(TD.afterTap(pcSt, toCard), CARD, T0 + 900);
check('C71: Choose sends its id; the card arriving holds every cell, so a quick tap never accepts',
    [toCard.send, TD.tap(cardAfterSkip, TD.deckCells(tower, PHONE, cardAfterSkip)[1], T0 + 1000, false, {}).send], ['b4202', '']);

// --- guard 8: the protocol in a choice state (section 6, C19, C20) -----------

var st = TD.buttonsIn(TD.deckStart(), talk(3, 1000), T0);
var one = TD.deckCells(tower, PHONE, st)[1];
check('the talk arrives: the top, the hold', [st.level, st.guardUntil], ['top', T0 + TD.DOUBLE_TAP_MS]);
check('a tap inside the hold does nothing', TD.tap(st, one, T0 + 100, false, {}).send, '');
var press = TD.tap(st, one, T0 + 600, false, {});
check('C19: a choice sends its id, opens nothing, and waits for the next deck',
    [press.send, press.level, press.open, press.stayUntil], ['b1001', 'top', null, T0 + 600 + TD.OPEN_TIMEOUT_MS]);
var waiting = TD.afterTap(st, press);
check('C19: a second tap before the next deck sends nothing (one tap, one answer)', TD.tap(waiting, one, T0 + 700, false, {}).send, '');
check('C19: Menu still works during the wait', TD.tap(waiting, { kind: 'menu' }, T0 + 700, false, {}).menu, true);
var cardIn = TD.buttonsIn(waiting, CARD, T0 + 800);
check('C20: the card replacing the list is a deck replacement: the hold, page one, the wait over',
    [cardIn.guardUntil, cardIn.page, cardIn.stayUntil], [T0 + 800 + TD.DOUBLE_TAP_MS, 0, 0]);
var accept = TD.deckCells(tower, PHONE, cardIn)[1];
check('C20: so a quick second tap on 1 never accepts the card', TD.tap(cardIn, accept, T0 + 900, false, {}).send, '');
check('after the hold Accept presses', TD.tap(cardIn, accept, T0 + 1400, false, {}).send, 'b2002');
// C20's hold alone: cardIn above came over a press's wait (C19), which
// refuses a quick tap by itself. A card arriving over a list nobody pressed
// (st, no stay wait) leaves only the hold to refuse it.
var cardOverSt = TD.buttonsIn(st, CARD, T0 + 800);
check('C20 alone: the card holds every cell with no choice wait in play',
    [cardOverSt.guardUntil, cardOverSt.stayUntil], [T0 + 800 + TD.DOUBLE_TAP_MS, 0]);
check('C20 alone: a tap on 1 inside that hold accepts nothing',
    TD.tap(cardOverSt, TD.deckCells(tower, PHONE, cardOverSt)[1], T0 + 900, false, {}).send, '');
var paged = TD.stateWith(TD.buttonsIn(TD.deckStart(), talk(14, 1000), T0), { page: 1 });
var resent = TD.buttonsIn(paged, talk(14, 1000), T0 + 3000);
check('C20: the same choices again (an idle re-send) keep the page and set no hold', [resent.page, resent.guardUntil], [1, T0 + TD.DOUBLE_TAP_MS]);
var reshown = TD.buttonsIn(paged, talk(14, 6000), T0 + 3000);
check('C20: a list re-shown with as many choices (new ids) holds and keeps its page', [reshown.page, reshown.guardUntil], [1, T0 + 3000 + TD.DOUBLE_TAP_MS]);
check('C20: a list of another length starts at page one', TD.buttonsIn(paged, talk(13, 6000), T0 + 3000).page, 0);
check('C20: the next page of a reply (a new note) is a new deck too',
    TD.buttonsIn(TD.buttonsIn(TD.deckStart(), PAGES, T0), TD.stateWith(PAGES, { note: 'Page 2 of 3' }), T0 + 3000).guardUntil, T0 + 3000 + TD.DOUBLE_TAP_MS);
check('C20: a talk\'s next page, Topics still offered, is a new deck too',
    TD.buttonsIn(TD.buttonsIn(TD.deckStart(), PAGES_TALK, T0), TD.stateWith(PAGES_TALK, { note: 'Page 2 of 3' }), T0 + 3000).guardUntil, T0 + 3000 + TD.DOUBLE_TAP_MS);
var freed = TD.buttonsIn(waiting, { state: 'free', top: [], reset: false }, T0 + 900);
check('leaving the talk (a state change) goes to the top and ends the wait', [freed.level, freed.stayUntil, freed.guardUntil], ['top', 0, T0 + 900 + TD.DOUBLE_TAP_MS]);

var many = at(talk(14, 1000));
check('More turns the page with a hold', [TD.tap(many, { kind: 'page' }, T0, false, {}).page, TD.tap(many, { kind: 'page' }, T0, false, {}).guardUntil], [1, T0 + TD.DOUBLE_TAP_MS]);
check('queue full: More still turns the page (it sends nothing)', TD.tap(many, { kind: 'page' }, T0, false, { queueFull: true }).page, 1);
check('queue full: a choice is a press, refused', TD.tap(st, one, T0 + 600, false, { queueFull: true }).send, '');
check('queue full: Topics is a press too, refused', TD.tap(cardIn, TD.deckCells(tower, PHONE, cardIn)[0], T0 + 1400, false, { queueFull: true }).send, '');
check('queue full: a talk\'s Topics at a page stop is refused as well', TD.tap(ptSt, TD.deckCells(tower, PHONE, ptSt)[2], T0 + 600, false, { queueFull: true }).send, '');
check('mode dead: no choice presses (P6)', TD.tap(st, one, T0 + 600, false, { dead: true }).send, '');
check('mode dead: Menu still works', TD.tap(st, { kind: 'menu' }, T0 + 600, false, { dead: true }).menu, true);
var held = TD.tap(st, one, T0 + 600, true, {});
check('a long press on a choice is a tap', [held.send, held.long], ['b1001', false]);

// --- drawing -----------------------------------------------------------------

function El(tag) {
    var props = {};
    this.tagName = tag.toUpperCase(); this.children = []; this.attrs = {}; this.className = ''; this.textContent = ''; this.disabled = false;
    this.style = { setProperty: function (k, v) { props[k] = v; }, getPropertyValue: function (k) { return props[k] || ''; } };
}
El.prototype.appendChild = function (c) { this.children.push(c); c.parentNode = this; return c; };
El.prototype.removeChild = function (c) { this.children.splice(this.children.indexOf(c), 1); return c; };
El.prototype.replaceChild = function (n, o) { this.children[this.children.indexOf(o)] = n; n.parentNode = this; return o; };
El.prototype.setAttribute = function (k, v) { this.attrs[k] = String(v); };
El.prototype.getAttribute = function (k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; };
El.prototype.removeAttribute = function (k) { delete this.attrs[k]; };
Object.defineProperty(El.prototype, 'firstChild', { get: function () { return this.children[0] || null; } });
var fakeDoc = { createElement: function (t) { return new El(t); }, createElementNS: function (ns, t) { return new El(t); } };

var cardEl = new El('div');
TD.render(cardEl, card, fakeDoc);
var topicsCls = cardEl.children[0].className.split(' ');
check('Topics: Back\'s ring as a press (deck-choice-back, never deck-back, so a full queue greys it)',
    [topicsCls.indexOf('deck-choice-back') >= 0, topicsCls.indexOf('deck-back'), cardEl.children[0].getAttribute('aria-label'), cardEl.children[0].disabled],
    [true, -1, '2. Topics', false]);
check('its label is the server\'s word (the corner mark is CSS)', cardEl.children[0].children[0].textContent, 'Topics');
var ptEl = new El('div');
TD.render(ptEl, pt, fakeDoc);
check('ruling 4: a page stop\'s Topics is drawn as a plain choice, no Back ring',
    [ptEl.children[2].className.split(' ').indexOf('deck-choice-back'), ptEl.children[2].getAttribute('aria-label'), ptEl.children[2].children[0].textContent],
    [-1, 'Skip to the topics', 'Topics']);
var noteEl = new El('div');
TD.render(noteEl, typing, fakeDoc);
var noteP = noteEl.children[9];
check('the note is words across its span, not a button',
    [noteEl.children.length, noteP.tagName, noteP.className, noteP.textContent, noteP.style.getPropertyValue('grid-column'), noteP.getAttribute('data-cell')],
    [10, 'P', 'deck-note', 'Type your answer', 'span 3', null]);
check('C103: a greyed empty cell is a held slot', noteEl.children[4].className, 'deck-slot deck-held');
var greyBtns = noteEl.children.slice(0, 9).filter(function (el) { return el.tagName === 'BUTTON'; });
check('C103: every greyed button is drawn held and disabled, Interact too',
    [greyBtns.length, greyBtns.every(function (el) { return el.disabled && el.className.split(' ').indexOf('deck-held') >= 0; })], [8, true]);
check('C103: focus finds no live button on a greyed deck', TD.focusAfter(typing, 5, 'top', 'top'), -1);
check('focus never lands on the note: the first live button takes it', TD.focusAfter(pg, 3, 'top', 'top'), 1);
var pgEl = new El('div');
TD.render(pgEl, pg, fakeDoc);
var nextEl = pgEl.children[1], note1 = pgEl.children[3];
TD.patch(pgEl, draw(TD.stateWith(PAGES, { note: 'Page 2 of 3' }), PHONE), fakeDoc);
check('D12: a patch keeps Next\'s element and swaps the note whole, span and all',
    [pgEl.children[1] === nextEl, pgEl.children[3] === note1, pgEl.children[3].textContent, pgEl.children[3].style.getPropertyValue('grid-column')],
    [true, false, 'Page 2 of 3', 'span 3']);

// --- the Map tab per state (D31, C15) -----------------------------------------

var mapS = TD.mapShape(PHONE, false);
function mapAt(msg) { return TD.mapCells(tower, mapS, at(msg)); }
function ways(list) { return list.filter(function (c) { return c.kind === 'move' || c.kind === 'other' || c.kind === 'dark'; }); }
function heldAll(list) { return ways(list).length > 0 && ways(list).every(function (c) { return c.held === true; }); }
function heldAny(list) { return ways(list).some(function (c) { return !!c.held; }); }
check('C15: under a free-text question the Map tab\'s T and exits button hold', heldAll(mapAt(TYPE)), true);
check('C15: under a question with choices too', heldAll(mapAt(YESNO)), true);
check('C15: while pages wait the T is live (a move ends the paging, as typing does)', heldAny(mapAt(PAGES)), false);
check('C15: while a talk\'s answer pages the T is live too', heldAny(mapAt(PAGES_TALK)), false);
check('C15: in a talk the T is live (a move breaks off the talk, as typing does)', heldAny(mapAt(talk(3, 1000))), false);
check('C15: free, as before', heldAny(mapAt({ state: 'free', top: [], reset: false })), false);
check('the Map tab never draws the choices', mapAt(talk(3, 1000)).some(function (c) { return c.kind === 'srv' || c.kind === 'note'; }), false);
var heldWest = mapAt(TYPE).filter(function (c) { return c.dir === 'west'; })[0];
check('C24: a held arrow takes no tap', TD.tap(at(TYPE), heldWest, T0, false, {}).send, '');
check('C24: nor does a held Dark tile (its look would answer the question)', TD.tap(at(TYPE), { kind: 'dark', held: true }, T0, false, {}).typed, '');
check('the hold check can fail: the same arrow in a talk walks',
    TD.tap(at(talk(3, 1000)), mapAt(talk(3, 1000)).filter(function (c) { return c.dir === 'west'; })[0], T0, false, {}).send, 'm4');

process.exit(failures ? 1 : 0);
