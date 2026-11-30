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
    if (g === w) { console.log('ok   ' + name); return; }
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

process.exit(failures ? 1 : 0);
