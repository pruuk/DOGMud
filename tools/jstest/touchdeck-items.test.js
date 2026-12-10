// touchdeck-items.test.js: plan 3b-0a Task 5. A server button that carries an
// item draws the inventory panel's picture (itemIconURL, else the itemIconSVG
// glyph) and, for a stack, a count badge.
//
// Run:  node tools/jstest/touchdeck-items.test.js
'use strict';

var path = require('path');
var JS = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js');
// The page loads these as browser scripts that attach to window.
globalThis.window = globalThis;
require(path.join(JS, 'item-icons.js'));
require(path.join(JS, 'item-icon-map.js'));
var TD = require(path.join(JS, 'touchdeck.js'));

var failures = 0;
function check(name, got, want) {
    var g = JSON.stringify(got), w = JSON.stringify(want);
    if (g !== undefined && g === w) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  got ' + g + ', want ' + w);
}

function El(tag) { this.tagName = tag.toUpperCase(); this.children = []; this.attrs = {}; this.className = ''; this.textContent = ''; this.innerHTML = ''; this.disabled = false; }
El.prototype.appendChild = function (c) { this.children.push(c); c.parentNode = this; return c; };
El.prototype.removeChild = function (c) { this.children.splice(this.children.indexOf(c), 1); return c; };
El.prototype.replaceChild = function (n, o) { this.children[this.children.indexOf(o)] = n; n.parentNode = this; return o; };
El.prototype.setAttribute = function (k, v) { this.attrs[k] = String(v); };
El.prototype.getAttribute = function (k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; };
El.prototype.removeAttribute = function (k) { delete this.attrs[k]; };
Object.defineProperty(El.prototype, 'firstChild', { get: function () { return this.children[0] || null; } });
var doc = { createElement: function (t) { return new El(t); }, createElementNS: function (ns, t) { return new El(t); } };

function draw(cell) {
    var deck = new El('div');
    TD.render(deck, [cell], doc);
    return deck.children[0];
}
function kinds(btn) { return btn.children.map(function (k) { return k.className; }); }

// A name the panel maps to a painted icon.
var petal = { name: 'Veilbloom Petal', type: 'object', subtype: '', count: 97 };
var url = window.itemIconURL(petal);
check('the fixture name maps to a painted icon', typeof url, 'string');
var b = draw({ kind: 'srv', id: 'b1', label: 'Veilbloom Petal', aria: 'Veilbloom Petal', item: petal });
check('a stack: picture, label, badge', kinds(b), ['deck-art', 'deck-label', 'deck-badge']);
check('the img: the panel\'s URL and an empty alt', [b.children[0].tagName, b.children[0].getAttribute('src'), b.children[0].getAttribute('alt')], ['IMG', url, '']);
check('the badge reads x97', b.children[2].textContent, '×97');
check('the label is still there', b.children[1].textContent, 'Veilbloom Petal');
check('item buttons are marked for art and for item type', [/deck-has-art/.test(b.className), /deck-has-item/.test(b.className)], [true, true]);

// A picture that fails to load becomes the type glyph.
b.children[0].onerror();
check('a failed image is replaced by the glyph', kinds(b), ['deck-art deck-art-glyph', 'deck-label', 'deck-badge']);
check('the glyph is the panel\'s SVG, hidden from readers', [b.children[0].innerHTML === window.itemIconSVG('object', ''), b.children[0].getAttribute('aria-hidden')], [true, 'true']);

// A name with no painted icon draws the glyph straight away; a lone item has no badge.
var odd = { name: 'Zzz Thing', type: '', subtype: '', count: 1 };
check('the unmapped fixture has no icon URL', window.itemIconURL(odd), null);
var g = draw({ kind: 'srv', id: 'b2', label: 'Zzz Thing', item: odd });
check('glyph, label, no badge at count 1', kinds(g), ['deck-art deck-art-glyph', 'deck-label']);
check('the glyph button is marked for art', /deck-has-art/.test(g.className), true);

// No item: as before.
var plain = draw({ kind: 'srv', id: 'b3', label: 'Look' });
check('no item: the label alone, no item class', [kinds(plain), /deck-has-item/.test(plain.className)], [['deck-label'], false]);

// The client copies the server's item into its cell.
var PHONE = TD.shape(344, 600, true, false);
var lvl = TD.levelCells({ seq: 1, back: null, items: [
    { id: 'b00000010', cell: 0, label: 'Veilbloom Petal', aria: 'Veilbloom Petal', kind: 'command', home: 'fixed', item: petal },
    { id: 'b00000011', cell: 1, label: 'Look', aria: 'Look', kind: 'command', home: 'fixed' }] }, PHONE, 0);
var carried = lvl.filter(function (c) { return c.kind === 'srv'; });
check('a level cell carries the server\'s item, or null', carried.map(function (c) { return c.item; }), [petal, null]);

// A line icon is an <svg>, whose className in a browser is an
// SVGAnimatedString object, not a string. The draw must not treat it as a
// string: an iPad drew an empty deck when it did (hands-on test 2026-12-10).
function SvgEl(tag) { El.call(this, tag); this.className = { baseVal: '', animVal: '' }; }
SvgEl.prototype = Object.create(El.prototype);
var browserDoc = { createElement: function (t) { return new El(t); }, createElementNS: function (ns, t) { return new SvgEl(t); } };
var svgDeck = new El('div');
var svgThrew = null;
try {
    TD.render(svgDeck, [{ kind: 'srv', id: 'b4', label: 'Menu', icon: 'menu' }, { kind: 'srv', id: 'b5', label: 'Look' }], browserDoc);
} catch (e) { svgThrew = String(e); }
check('a line icon button draws in a browser DOM, and so does the next button',
    [svgThrew, svgDeck.children.length, svgDeck.children[0] && svgDeck.children[0].children[0].tagName,
        /deck-has-art/.test(svgDeck.children[0] ? svgDeck.children[0].className : '')],
    [null, 2, 'SVG', false]);

if (failures) { console.log(failures + ' failed'); process.exit(1); }
console.log('all passed');
