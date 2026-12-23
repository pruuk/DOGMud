// inv-stack.test.js: the inventory panel stacks by the server's rule (touch
// 3b-0a). Char.Inventory gives each pack, bandolier and bag item a `stack`
// key from items.Stacks, so a quest's copy and a bought copy of one item are
// two tiles, and a tile's menu acts on its own stack's first copy. The mark
// (inventory's own words) is a corner shape per word on the tile, and its
// words are in the tile's title, label and menu header.
//
// Run:  node tools/jstest/inv-stack.test.js
//
// Parses the real stacking, tile and tile-menu code out of
// webclient-pure.html rather than copying it. Dependency-free and exits
// non-zero on failure.

'use strict';

var fs = require('fs');
var path = require('path');

var HTML = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'webclient-pure.html');
var html = fs.readFileSync(HTML, 'utf8');

function extract(startMarker, endMarker) {
    var s = html.indexOf(startMarker);
    if (s < 0) throw new Error('marker not found in webclient-pure.html: ' + startMarker);
    var e = html.indexOf(endMarker, s + 1);
    if (e < 0) throw new Error('end marker not found in webclient-pure.html: ' + endMarker);
    return html.slice(s, e);
}

var failures = 0;
function check(name, ok, detail) {
    if (ok) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  ' + detail);
}

// A small fake DOM: enough for the tile builder and the tile menu.
function FakeEl(tag) {
    this.tagName = tag;
    this.children = [];
    this.dataset = {};
    this.style = {};
    this.className = '';
    this.textContent = '';
    this.title = '';
    this.listeners = {};
    this.offsetWidth = 100;
    this.offsetHeight = 100;
}
FakeEl.prototype.setAttribute = function (k, v) { this.attrs = this.attrs || {}; this.attrs[k] = String(v); if (k === 'class') this.className = String(v); };
FakeEl.prototype.getAttribute = function (k) { return this.attrs && Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; };
FakeEl.prototype.appendChild = function (c) { this.children.push(c); c.parentNode = this; return c; };
FakeEl.prototype.removeChild = function (c) { this.children.splice(this.children.indexOf(c), 1); return c; };
Object.defineProperty(FakeEl.prototype, 'firstChild', { get: function () { return this.children[0] || null; } });
FakeEl.prototype.addEventListener = function (ev, fn) { (this.listeners[ev] = this.listeners[ev] || []).push(fn); };
FakeEl.prototype.contains = function () { return false; };
FakeEl.prototype.getBoundingClientRect = function () { return { left: 0, bottom: 0, width: 10 }; };
FakeEl.prototype.closest = function (sel) {
    // The menu's delegation asks for ".inv-tile[data-handle]".
    for (var el = this; el; el = el.parentNode) {
        if (sel === '.inv-tile[data-handle]' && /(^| )inv-tile( |$)/.test(el.className) && el.dataset.handle) return el;
    }
    return null;
};
function find(el, cls) {
    if (new RegExp('(^| )' + cls + '( |$)').test(el.className)) return el;
    for (var i = 0; i < el.children.length; i++) {
        var f = find(el.children[i], cls);
        if (f) return f;
    }
    return null;
}

var docListeners = {};
// The corner marks draw through the deck's one line-icon builder; quest
// gear wears the Quests tab's icon, read here from dashboard.js's own table
// (dashboard-deck.test.js checks Dashboard.panelIcon itself).
var DASH = fs.readFileSync(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'dashboard.js'), 'utf8');
var questsTabIcon = JSON.parse(/quests:\s*\{[^}]*icon:\s*(\[[^\]]*\])/.exec(DASH)[1]);
global.window = { innerWidth: 1000, innerHeight: 1000,
    TouchDeck: require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'touchdeck.js')),
    Dashboard: { panelIcon: function (n) { return n === 'quests' ? questsTabIcon : null; } } };
global.document = {
    body: new FakeEl('body'),
    documentElement: { clientWidth: 1000, clientHeight: 1000 },
    createElement: function (tag) { return new FakeEl(tag); },
    createElementNS: function (ns, tag) { return new FakeEl(tag); },
    addEventListener: function (ev, fn) { (docListeners[ev] = docListeners[ev] || []).push(fn); },
    removeEventListener: function () {},
};
var sent = [];
var gmcpReqs = [];
global.playerSend = function (line) { sent.push(line); };
global.SendGMCP = function (mod, payload) { gmcpReqs.push({ mod: mod, payload: payload }); };
global.inputQueueFull = false;
global.invActiveTab = 'backpack';
global.renderTileIcon = function () {};     // icons are not under test
global.appendChargeMeter = function () {};
document.getElementById = function () { return null; };
document.querySelector = function () { return null; };

(0, eval)(extract('        function invStackItems(rawItems) {', '        // Tab switching'));
(0, eval)(extract('        // ── Shared CtxMenu', '        // ── End inventory context menu'));
// The menu's tap delegation; an open menu adds its own close listeners later.
var tileClick = docListeners.click[docListeners.click.length - 1];

// A pack as Char.Inventory sends it: a bought Brass Lantern, a quest's copy
// (stack key its own handle, mark "quest gear"), and a second bought one.
var pack = [
    { handle: 'u-bought-1', name: 'Brass Lantern', type: 'object', subtype: 'mundane', uses: 0, stack: 'u-bought-1' },
    { handle: 'u-quest-1', name: 'Brass Lantern', type: 'object', subtype: 'mundane', uses: 0, stack: 'u-quest-1', mark: 'quest gear' },
    { handle: 'u-bought-2', name: 'Brass Lantern', type: 'object', subtype: 'mundane', uses: 0, stack: 'u-bought-1' },
];
var tiles = invStackItems(pack); // eslint-disable-line no-undef
check('a bought and a quest copy of one name make two tiles', tiles.length === 2, JSON.stringify(tiles));
check('the bought tile counts its own two copies', tiles[0] && tiles[0].count === 2, JSON.stringify(tiles[0]));
check('each tile acts on the first of its own stack',
    tiles[0] && tiles[0].item.handle === 'u-bought-1' && tiles[1] && tiles[1].item.handle === 'u-quest-1',
    JSON.stringify(tiles.map(function (t) { return t.item.handle; })));

// An older server's payload has no stack key: name + uses still stacks.
var old = invStackItems([{ handle: 'a', name: 'Salve', uses: 1 }, { handle: 'b', name: 'Salve', uses: 1 }]); // eslint-disable-line no-undef
check('no stack key falls back to name + uses', old.length === 1 && old[0].count === 2, JSON.stringify(old));

if (tiles.length !== 2) { console.log('\nstacking failed; the tile checks need two tiles'); process.exit(1); }

// The tiles, built by the page's own builder.
var cells = tiles.map(function (t) { return invContainerCell(t, 'backpack'); }); // eslint-disable-line no-undef
var boughtTile = find(cells[0], 'inv-tile'), questTile = find(cells[1], 'inv-tile');
// The mark is a corner shape inside the tile, so the cell holds the tile
// alone and a marked row is no taller (owner 2026-12-10).
var questFlags = find(questTile, 'inv-flags');
check('the quest tile wears one corner mark, inside the tile',
    questFlags && questFlags.children.length === 1 && questFlags.getAttribute('aria-hidden') === 'true' && cells[1].children.length === 1,
    JSON.stringify(cells[1].children.map(function (c) { return c.className; })));
check('the bought tile has no corner mark', !find(cells[0], 'inv-flags'), 'found inv-flags');
check('the quest tile title and label name its mark',
    questTile.title === 'Brass Lantern (quest gear)' && questTile.getAttribute('aria-label') === 'Brass Lantern (quest gear)', questTile.title);
check('the bought tile title is the plain name, its label the count',
    boughtTile.title === 'Brass Lantern' && boughtTile.getAttribute('aria-label') === 'Brass Lantern, 2', boughtTile.getAttribute('aria-label'));

// Each word has its own shape; a word this client does not know gets the dot.
function shapeOf(mark) {
    var f = invMarkFlags(mark); // eslint-disable-line no-undef
    return f ? f.children.map(function (s) { return s.children.map(function (p) { return p.attrs.d; }).join(' '); }) : [];
}
var quest = shapeOf('quest gear'), turned = shapeOf('turned'), both = shapeOf('turned, quest gear'), odd = shapeOf('cursed');
check('quest gear and turned have different shapes, and both show for a stack that is both',
    quest.length === 1 && turned.length === 1 && quest[0] !== turned[0] && both.length === 2 && both[0] === turned[0] && both[1] === quest[0],
    JSON.stringify([quest, turned, both]));
check('quest gear is the Quests tab\'s icon', quest[0] === questsTabIcon.join(' '), JSON.stringify(quest));
check('an unknown word gets a plain dot, not nothing', odd.length === 1 && odd[0] !== quest[0] && odd[0] !== turned[0], JSON.stringify(odd));
check('no mark, no corner', invMarkFlags('') === null && invMarkFlags(undefined) === null, 'drew a corner for no mark'); // eslint-disable-line no-undef

// Action through the tile menu's async Stage 4b path: clicking a tile requests
// Char.Inventory.Actions for that stack's handle, and the server response
// populates the menu with its marked header and handle-scoped command.
var invGridEl = document.createElement('div');
invGridEl.id = 'inv-grid';
invGridEl.appendChild(cells[0]);
invGridEl.appendChild(cells[1]);
document.getElementById = function (id) { return id === 'inv-grid' ? invGridEl : null; };
document.querySelector = function () { return null; };
invGridEl.querySelectorAll = function (sel) {
    if (sel === '.inv-tile[data-handle]' || sel === '.inv-tile') return [boughtTile, questTile];
    return [];
};

function runFrom(tile, label, cmd) {
    sent = [];
    gmcpReqs = [];
    tileClick({ target: tile });
    var req = gmcpReqs[gmcpReqs.length - 1];
    if (!req || req.mod !== 'Char.Inventory.Actions') return 'no request';
    window.handleInventoryActionsResponse({
        seq: req.payload.seq,
        handle: req.payload.handle,
        collection: req.payload.collection,
        name: tile.dataset.name,
        actions: [{ label: label, group: 'inspect', command: cmd, default: true }]
    });
    var menu = document.body.children[0];
    var row = menu.children.filter(function (r) { return r.textContent === label; })[0];
    if (!row) return 'no ' + label + ' row';
    row.listeners.click[0]();
    return sent.join(' | ');
}
var boughtDrop = runFrom(boughtTile, 'Drop', 'drop @u-bought-1');
check('Drop on the bought tile names the bought copy', boughtDrop === 'drop @u-bought-1', boughtDrop);
var questLook = runFrom(questTile, 'Look', 'look @u-quest-1');
check('Look on the quest tile names the quest copy', questLook === 'look @u-quest-1', questLook);
var hdr = document.body.children[0].children[0];
check('the quest tile menu header names its mark', hdr.textContent === 'Brass Lantern (quest gear)', hdr.textContent);

if (failures) { console.log('\n' + failures + ' failure(s)'); process.exit(1); }
console.log('\nall inv-stack checks passed');
