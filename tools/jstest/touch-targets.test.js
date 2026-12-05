// touch-targets.test.js: guard 6 of the touch arc roadmap
// (docs/roadmaps/TOUCH_ARC_ROADMAP.md, "Tests and guards"). At every size in
// the test matrix, every deck slot is at least 48px with 8px gaps. The only
// exception is 44px with 5px gaps where 48px cannot fit (spec ruling 3,
// 2026-11-21). The deck must also fit its box (no sideways scroll), and the
// stylesheet must size it from touchdeck.js, never from numbers of its own.
//
// Run:  node tools/jstest/touch-targets.test.js
'use strict';

var path = require('path');
var fs = require('fs');
var js = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js');
var TD = require(path.join(js, 'touchdeck.js'));
var LayoutPick = require(path.join(js, 'layoutpick.js'));
var css = fs.readFileSync(path.join(js, '..', 'css', 'dashboard.css'), 'utf8');

var failures = 0;
function check(name, ok) {
    if (ok) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name);
}

var PAD = LayoutPick.PAD;          // #dashboard padding (layoutpick.test.js ties it to the CSS)
var BORDER = 2;                    // the slot's side borders (dashboard.css #touch-slot)
var SESSION = 64, TABBAR = 64;     // the session bar with its gap; the tab bar's room on touch (--tabbar-h)
// The Map card's chrome (title bar and borders) under its height. Measured:
// the 160px card at 800x360 has a 118px body, so 42px. The card is the
// drawer cap less 2px (dashboard.css #dash-drawer #panel-map), the cap being
// 45% of the height for the Map (dashboard.css, :has(#panel-map)).
var MAP_TITLE = 42;
var CARD_CUT = 2;
var MAP_TOP = 8;      // the space above the Map tab's buttons (dashboard.css #map-deck padding-top)
var MAP_RIGHT = 8;    // the space right of them, to the card's border (padding-right)
var MAP_MIN = 120;    // the narrowest the map may get beside its buttons
// The Map card never drops below the Map tab's two rows at 48px, plus the
// space above them, its title bar and the cut (dashboard.css, the phone
// block's #dash-drawer:has(#panel-map) cap): 2*48 + 8 + 8 + 42 + 2.
var MAP_CARD_MIN = 156;
// The 4px gap between the Health tab's bars and its buttons (dashboard.css
// #panel-vitals .dash-panel-body:has(...) gap).
var HEALTH_GAP = 4;
// The narrowest the bars may get beside the Health grid, as MAP_MIN is for
// the map: plan 3c DD5 says each bar row's HP, SP and CP composite needs
// about 136px (it gives no separate sideways number).
var HEALTH_BARS_MIN = 136;
// Where the Health tab's four rows of two do not fit even the Map's 45% in
// a fight: the small iPhone's 548px gives a 202px body for a 232px grid,
// so the last row scrolls into view. Reported to the owner 2026-12-02 after
// ruling O8; not ruled; listed as an open question in the PR.
var HEALTH_SCROLLS = { 'small iPhone in Safari': 'reported with O8, not ruled' };
var HEALTH_SCROLLS_PX = { 'small iPhone in Safari': 30 };
var GAME_W = LayoutPick.GAME_W_DEFAULT;   // the game column outside phone mode

function span(n, b, g) { return n * b + (n - 1) * g + 2 * TD.PAD; }

// What is wrong with one deck shape in its box: a list, empty when it passes.
function problems(s, boxW, boxH) {
    var out = [];
    var big = s.button >= TD.BTN && s.gap >= TD.GAP;
    var small = s.button >= TD.SMALL_BTN && s.gap >= TD.SMALL_GAP;
    // D37: the side column's fit counts the deck's 2px rule and the slot's
    // two 1px borders. A missing export would make every comparison below
    // false (NaN) and pass, so it is a problem of its own.
    var edges = s.side ? TD.SIDE_EDGES : 0;
    if (!Number.isFinite(edges)) { out.push('TD.SIDE_EDGES is not a number'); return out; }
    var bigFits = s.side ? span(s.rows, TD.BTN, TD.GAP) + edges <= boxH : span(s.cols, TD.BTN, TD.GAP) <= boxW;
    if (!big && !(small && !bigFits)) out.push(s.button + 'px buttons with ' + s.gap + 'px gaps');
    if (!s.side && s.width > boxW) out.push(s.width + 'px wide in a ' + boxW + 'px box');
    if (s.side && s.height + edges > boxH) out.push((s.height + edges) + 'px tall in a ' + boxH + 'px box');
    return out;
}

// The size matrix (roadmap "How we test"), plus the WCAG reflow width.
var MATRIX = [
    ['small iPhone in Safari', 375, 548],
    ['Galaxy S21', 360, 800],
    ['Pixel 8', 412, 915],
    ['WCAG reflow width', 320, 640],
    ['phone on its side', 800, 360],
    ['phone on its side, 304px tall', 800, 304],
    ['Samsung on its side with Chrome bars (F41)', 780, 304],
    ['iPad upright', 820, 1180],
    ['iPad sideways', 1180, 820],
    ['open foldable', 690, 840],
    ['laptop', 1366, 768]
];
MATRIX.forEach(function (m) {
    var w = m[1], h = m[2];
    var phone = Math.min(w, h) < 600;
    var sideways = phone && w > h;
    var mode = LayoutPick.pick(w, GAME_W, phone, h);
    var colW = mode === 'phone' ? w - 2 * PAD : GAME_W;
    var boxW = colW - BORDER;
    // A sideways phone with the deck on folds the session bar and tab bar
    // away (#938, plan 2c), so its side column has their height too.
    var boxH = h - 2 * PAD - (sideways ? 0 : SESSION + TABBAR);
    var s = TD.shape(boxW, boxH, phone && !sideways, sideways);
    var p = problems(s, boxW, boxH);
    check(m[0] + ' ' + w + 'x' + h + ': ' + s.rows + 'x' + s.cols + ' at ' + s.button + 'px' +
          (p.length ? ' (' + p.join('; ') + ')' : ''), p.length === 0);
    // The Map tab's buttons (plan 2c): the deck's size (D11), inside the
    // Map card (45% of the screen, F19) under its title bar. The Map grid has
    // no padding, so the upright column is 160px.
    if (phone) {
        var ms = TD.mapShape(s, sideways);
        var cardBody = Math.max(Math.floor(0.45 * h), MAP_CARD_MIN) - CARD_CUT - MAP_TITLE;
        var mp = problems(ms, ms.width, cardBody);
        if (ms.height + MAP_TOP > cardBody) mp.push((ms.height + MAP_TOP) + 'px tall in a ' + cardBody + 'px Map card');
        if (ms.width + MAP_RIGHT > boxW - MAP_MIN) mp.push('leaves the map ' + (boxW - ms.width - MAP_RIGHT) + 'px');
        check(m[0] + ' Map tab: ' + ms.rows + 'x' + ms.cols + ' at ' + ms.button + 'px' + (mp.length ? ' (' + mp.join('; ') + ')' : ''), mp.length === 0);
        // The Health tab's buttons in a fight (owner ruling O8, 2026-12-02):
        // the Health card takes the Map's cap and floor then, so its grid
        // fits the same card body as the Map's, beside the bars. The Health
        // card's title bar is the Map's (the same 30px close and collapse
        // buttons), so MAP_TITLE holds for it.
        var hs = TD.healthShape(s, sideways);
        var hp = problems(hs, hs.width, cardBody);
        if (hs.height > cardBody) hp.push(hs.height + 'px tall in a ' + cardBody + 'px Health card');
        var bars = boxW - 2 - hs.width - HEALTH_GAP;
        if (bars < HEALTH_BARS_MIN) hp.push('leaves the bars ' + bars + 'px');
        var name = m[0] + ' Health tab in a fight: ' + hs.rows + 'x' + hs.cols + ' at ' + hs.button + 'px';
        if (HEALTH_SCROLLS[m[0]]) {
            // Known and reported, not ruled: the grid overflows by this much.
            check(name + ' scrolls by ' + (hs.height - cardBody) + 'px (known: ' + HEALTH_SCROLLS[m[0]] + ')',
                hs.height - cardBody === HEALTH_SCROLLS_PX[m[0]]);
        } else {
            check(name + (hp.length ? ' (' + hp.join('; ') + ')' : ''), hp.length === 0);
        }
    }
});

// The guard can fail.
check('the guard fails a 47px slot',
    problems({ rows: 2, cols: 6, button: 47, gap: 8, side: false, width: 338, height: 118 }, 346, 600).length > 0);
check('the guard fails 44px where 48px fits',
    problems({ rows: 2, cols: 6, button: 44, gap: 5, side: false, width: 305, height: 109 }, 346, 600).length > 0);
check('the guard fails a deck wider than its box',
    problems({ rows: 2, cols: 6, button: 48, gap: 8, side: false, width: 344, height: 120 }, 300, 600).length > 0);
check('the guard fails a side column taller than its box with the edges',
    problems({ rows: 5, cols: 3, button: 48, gap: 8, side: true, width: 160, height: 288 }, 0, 291).length > 0);

// TD.SIDE_EDGES is the stylesheet's: the deck's top rule (#touch-deck) plus
// the sideways slot's two borders (the sideways media block's #touch-slot).
var deckRuleTop = Number((/#touch-deck \{[^}]*border-top:\s*(\d+)px/.exec(css) || [])[1]);
var sideBorder = Number((/> #touch-slot \{[^}]*border-width:\s*(\d+)px/.exec(css) || [])[1]);
check('TD.SIDE_EDGES is the deck\'s rule plus the sideways slot\'s two borders (' +
      deckRuleTop + ' + 2 x ' + sideBorder + ')',
    deckRuleTop > 0 && sideBorder > 0 && deckRuleTop + 2 * sideBorder === TD.SIDE_EDGES);

check('MAP_TOP is the space dashboard.css puts above the Map tab buttons',
    new RegExp('> #map-deck \\{[^}]*padding-top: ' + MAP_TOP + 'px').test(css));
check('MAP_RIGHT is the space dashboard.css puts right of the Map tab buttons',
    new RegExp('> #map-deck \\{[^}]*padding-right: ' + MAP_RIGHT + 'px').test(css));
// Both lines: the 45vh one and the 45dvh one under @supports.
check('MAP_CARD_MIN is the floor dashboard.css gives the Map card (vh and dvh)',
    (css.match(new RegExp('#dash-drawer:has\\(#panel-map\\) \\{ --drawer-cap: max\\(80px, 45d?vh, ' + MAP_CARD_MIN + 'px\\)', 'g')) || []).length === 2);
// Owner ruling O8 (2026-12-02): in a fight the Health card takes the Map's
// cap, in the same rule (one copy of the numbers), with the same guards,
// only while the tab card carries deck-fight (dashboard.js applyDeck, from
// Char.Buttons' state).
check('the Health card in a fight shares the Map card\'s cap rule (vh and dvh)',
    (css.match(new RegExp('html:not\\(\\.layout-column\\):not\\(\\.keyboard-open\\) #dash-drawer\\.deck-fight:has\\(#panel-vitals\\),\\s*' +
        'html:not\\(\\.layout-column\\):not\\(\\.keyboard-open\\) #dash-drawer:has\\(#panel-map\\) \\{ --drawer-cap: max\\(80px, 45d?vh, ' +
        MAP_CARD_MIN + 'px\\)', 'g')) || []).length === 2);
check('no other rule gives the Health card a cap of its own',
    (css.match(/#panel-vitals\)[^{]*\{[^}]*--drawer-cap/g) || []).length === 2);
check('the Health guard fails four rows of two in a sideways card',
    TD.healthShape(TD.shape(0, 300, true, true), false).height > MAP_CARD_MIN - CARD_CUT - MAP_TITLE);
check('the Map guard fails three rows in a sideways card',
    TD.mapShape(TD.shape(0, 300, true, true), false).height > Math.floor(0.45 * 360) - CARD_CUT - MAP_TITLE);

// The stylesheet sizes the deck from touchdeck.js (dashboard.js sets the
// variables), never with numbers of its own.
var deckRule = (/\.deck-grid \{[^}]*\}/.exec(css) || [''])[0];
check('the deck grid takes its button size from --deck-btn', /var\(--deck-btn/.test(deckRule));
check('the deck grid takes its gap from --deck-gap', /var\(--deck-gap/.test(deckRule));
var slotRule = (/\.deck-slot \{[^}]*\}/.exec(css) || [''])[0];
check('a deck slot is styled', slotRule !== '');
check('a deck slot sets no size of its own', !/(^|[;{\s])(width|height|min-width|min-height)\s*:/.test(slotRule));

// Plan 2b: a deck button fills its grid cell and sets no size of its own.
var btnRule = (/\.deck-btn \{[^}]*\}/.exec(css) || [''])[0];
check('a deck button is styled', btnRule !== '');
check('a deck button sets no size of its own', btnRule !== '' && !/(^|[;{\s])(width|height|min-width|min-height)\s*:/.test(btnRule));

// Owner ruling 18: the longest exit name fits its button at both sizes.
// JetBrains Mono's letters are 0.6em wide; every deck button keeps .brass's
// 1px edge, and the heavy edges (Back, More, a shortcut) are drawn outside
// it, taking no label width (plan 3a-2 Task 17). Task 11 of plan 2b
// measures it in the browser too.
var gomud = fs.readFileSync(path.join(js, '..', 'css', 'gomud.css'), 'utf8');
var labelPx = Number((/--deck-label:\s*(\d+)px;/.exec(gomud) || [])[1]);
// The bodies of every top-level rule in sheet whose selector list holds
// sel exactly, joined in sheet order, or '' when none does.
function ruleOf(sheet, sel) {
    var re = /([^{}]+)\{([^}]*)\}/g, m, out = [];
    while ((m = re.exec(sheet))) {
        var sels = m[1].replace(/\/\*[\s\S]*?\*\//g, '').split(',').map(function (x) { return x.trim(); });
        if (sels.indexOf(sel) !== -1) out.push(m[2]);
    }
    return out.join(';');
}
// The last match's first group in body (the declaration that wins), as a
// number, or NaN when nothing matches.
function lastOf(body, re) {
    var g = new RegExp(re.source, 'g'), m, v;
    while ((m = g.exec(body))) v = m[1];
    return Number(v);
}
function pxIn(body, re) { return lastOf(body, re); }
var SPACING = /letter-spacing:\s*(-?[\d.]+)px/;
var tight = pxIn(ruleOf(css, '.deck-grid.deck-small .deck-name'), SPACING);
check('touchdeck.js SMALL_SPACING is the stylesheet\'s small letter spacing', TD.SMALL_SPACING === tight);
// P18: at 44px the client reports the characters cellCharsFor counts with
// SMALL_SPACING, so the server's labels are drawn with it too.
check('a server label takes the small spacing at 44px (cellCharsFor counts it)',
    TD.SMALL_SPACING === pxIn(ruleOf(css, '.deck-grid.deck-small .deck-label'), SPACING));
// The 1px edge each side a label sits inside: .brass's border, which no
// deck kind a label can sit in may widen.
var brassEdge = pxIn(ruleOf(gomud, '.brass'), /border:\s*(\d+)px/);
check('.brass\'s edge is read', brassEdge > 0);
function edgeOf(sel) {
    var w = pxIn(ruleOf(css, sel), /border(?:-width)?:\s*(\d+)px/);
    return isNaN(w) ? brassEdge : w;
}
var LETTER = 0.6 * labelPx, EDGES = 2 * brassEdge;
// Whether a label of n letters, with spacing px between letters, fits
// inside a button btn px wide with edges px of border in all.
function fits(n, spacing, btn, edges) { return !isNaN(spacing) && !isNaN(edges) && n * (LETTER + spacing) <= btn - edges; }
check('the deck name size is read from --deck-label', labelPx > 0);
check('a ' + TD.NAME_LETTERS + '-letter name fits a ' + TD.BTN + 'px button', fits(TD.NAME_LETTERS, 0, TD.BTN, EDGES));
check('a ' + TD.NAME_LETTERS + '-letter name fits a ' + TD.SMALL_BTN + 'px button with the small spacing',
    fits(TD.NAME_LETTERS, tight, TD.SMALL_BTN, EDGES));
check('the fit check can fail: seven letters do not fit at the small size', !fits(7, tight, TD.SMALL_BTN, EDGES));
// Every kind of button a server label or Back and More sit in: the
// server's plain button, its shortcut, the Back of a level, More.
var LABELLED = ['.deck-srv', '.deck-shortcut', '.deck-back', '.deck-more', '.deck-page'];
LABELLED.forEach(function (sel) {
    var edges = 2 * edgeOf(sel);
    check(sel + ' keeps a ' + brassEdge + 'px edge in layout', edges === EDGES);
    check('six characters (cellChars at 44px) fit ' + sel + ' at ' + TD.SMALL_BTN + 'px with the small spacing',
        fits(TD.cellCharsFor(TD.SMALL_BTN, labelPx, TD.SMALL_SPACING), tight, TD.SMALL_BTN, edges) &&
        TD.cellCharsFor(TD.SMALL_BTN, labelPx, TD.SMALL_SPACING) === 6);
});
check('the edge check can fail: a 2px border leaves no room for six characters at 44px',
    !fits(6, tight, TD.SMALL_BTN, 2 * pxIn('border: 2px dotted', /border(?:-width)?:\s*(\d+)px/)));
// The heavier edges are still drawn, outside the 1px one: Back, More and
// More choices solid, a shortcut dotted (mockup .ctx).
[['.deck-back::before', 'solid'], ['.deck-more::before', 'solid'], ['.deck-page::before', 'solid'], ['.deck-choice-back::before', 'solid'], ['.deck-shortcut::before', 'dotted']]
    .forEach(function (row) {
        var body = ruleOf(css, row[0]);
        var styles = body.match(/border(?:-style)?:[^;]*?\b(solid|dotted|dashed)\b/g) || [];
        var style = (/(solid|dotted|dashed)/.exec(styles[styles.length - 1] || '') || [])[1];
        check(row[0] + ' draws a 2px ' + row[1] + ' edge outside the button',
            /position:\s*absolute/.test(body) && /inset:\s*-2px/.test(body) &&
            pxIn(body, /border(?:-width)?:\s*(\d+)px/) === 2 && style === row[1]);
    });
[TD.BACK_LABEL, TD.MORE_LABEL].forEach(function (label) {
    check('"' + label + '" fits its ' + TD.BTN + 'px button', fits(label.length, 0, TD.BTN, 2 * edgeOf('.deck-back')));
    check('"' + label + '" fits its ' + TD.SMALL_BTN + 'px button with the small spacing',
        fits(label.length, tight, TD.SMALL_BTN, 2 * edgeOf('.deck-more')));
});
// The Open waiting for its level is drawn pressed even under the finger:
// its filter outranks .brass:hover's (gomud.css), sticky on a phone after
// a tap. Specificity as ids, classes and pseudo-classes, elements ignored.
function specificity(sel) {
    var s = sel.replace(/::[\w-]+/g, '');
    return 100 * (s.match(/#[\w-]+/g) || []).length + (s.match(/\.[\w-]+|:[\w-]+/g) || []).length;
}
var hoverFilter = /filter:/.test(ruleOf(gomud, '.brass:hover')) ? specificity('.brass:hover') : NaN;
var pendingSels = [];
css.replace(/([^{}]+)\{([^}]*)\}/g, function (all, sels, body) {
    if (!/filter:/.test(body)) return all;
    sels.replace(/\/\*[\s\S]*?\*\//g, '').split(',').forEach(function (x) {
        x = x.trim();
        if (/\.deck-pending\b/.test(x) && /:hover\b/.test(x)) pendingSels.push(x);
    });
    return all;
});
check('.brass:hover sets a filter (the rule the pending press must beat)', hoverFilter > 0);
check('a pending press keeps its filter under hover (' + pendingSels.join(', ') + ' over .brass:hover)',
    pendingSels.some(function (x) { return specificity(x) > hoverFilter; }));
check('the specificity check can fail: .deck-pending alone loses to .brass:hover',
    !(specificity('.deck-pending') > hoverFilter));
check('Back and More have no space before or after the arrow (Malia, S21 check)',
    [TD.BACK_LABEL, TD.MORE_LABEL].every(function (l) { return l.indexOf(' ') === -1; }));

process.exit(failures ? 1 : 0);
