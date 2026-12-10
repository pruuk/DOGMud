// inv-stack.test.js: the inventory panel stacks by the server's rule (touch
// 3b-0a). Char.Inventory gives each pack, bandolier and bag item a `stack`
// key from items.Stacks, so a quest's copy and a bought copy of one item are
// two tiles, and a tile's menu acts on its own stack's first copy. The mark
// (inventory's own words) shows under the tile and in its title.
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
global.window = { innerWidth: 1000, innerHeight: 1000 };
global.document = {
    body: new FakeEl('body'),
    documentElement: { clientWidth: 1000, clientHeight: 1000 },
    createElement: function (tag) { return new FakeEl(tag); },
    addEventListener: function (ev, fn) { (docListeners[ev] = docListeners[ev] || []).push(fn); },
    removeEventListener: function () {},
};
var sent = [];
global.playerSend = function (line) { sent.push(line); };
global.renderTileIcon = function () {};     // icons are not under test
global.appendChargeMeter = function () {};

(0, eval)(extract('        function invStackItems(rawItems) {', '        // Tab switching'));
(0, eval)(extract('        // ── Inventory right-click context menu', '        // ── End inventory context menu'));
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
check('the quest tile shows its mark under it',
    find(cells[1], 'inv-mark') && find(cells[1], 'inv-mark').textContent === 'quest gear', JSON.stringify(cells[1].children.map(function (c) { return c.className; })));
check('the bought tile has no mark', !find(cells[0], 'inv-mark'), 'found an inv-mark');
check('the quest tile title names its mark', questTile.title === 'Brass Lantern (quest gear)', questTile.title);
check('the bought tile title is the plain name', boughtTile.title === 'Brass Lantern', boughtTile.title);

// Drop through the tile menu's own path: a click on the tile opens its menu,
// and the Drop row sends the line.
function dropFrom(tile) {
    sent = [];
    tileClick({ target: tile });
    var menu = document.body.children[0];
    var row = menu.children.filter(function (r) { return r.textContent === 'Drop'; })[0];
    if (!row) return 'no Drop row';
    row.listeners.click[0]();
    return sent.join(' | ');
}
var boughtDrop = dropFrom(boughtTile);
check('Drop on the bought tile names the bought copy', boughtDrop === 'drop @u-bought-1', boughtDrop);
var questDrop = dropFrom(questTile);
check('Drop on the quest tile names the quest copy', questDrop === 'drop @u-quest-1', questDrop);

if (failures) { console.log('\n' + failures + ' failure(s)'); process.exit(1); }
console.log('\nall inv-stack checks passed');
