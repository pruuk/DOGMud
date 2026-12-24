// webclient-input-queue.test.js: while the server holds as many of the
// player's commands as it will (GMCP Char.Input.Queue full), the controls that
// send commands grey out and their clicks send nothing; a free frame or a new
// connection undoes it (owner ruling 2026-11-25).
//
// Run:  node tools/jstest/webclient-input-queue.test.js
'use strict';

var fs = require('fs');
var path = require('path');
var ROOT = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public');
var html = fs.readFileSync(path.join(ROOT, 'webclient-pure.html'), 'utf8');
var css = fs.readFileSync(path.join(ROOT, 'static', 'css', 'dashboard.css'), 'utf8');

function extract(a, b) {
    var s = html.indexOf(a); if (s < 0) throw new Error('marker not found: ' + a);
    var e = html.indexOf(b, s + 1); if (e < 0) throw new Error('end marker not found: ' + b);
    return html.slice(s, e);
}

var failures = 0;
function check(name, ok, detail) { if (ok) { console.log('ok   ' + name); } else { failures++; console.log('FAIL ' + name + '\n  ' + detail); } }

// A body whose classList records toggles.
var classes = {};
global.document = { body: { classList: { toggle: function (c, on) { if (on) classes[c] = true; else delete classes[c]; } } } };
global.GMCPStructs = { Char: {} };

// Markers avoid line endings, which differ by checkout.
// The setter runs whole, through its forward to the touch deck (plan 3a-2),
// so the deck's own queue state is the page's.
var deckFull = [];
global.Dashboard = { setDeckQueueFull: function (f) { deckFull.push(f); } };
global.window = { Dashboard: global.Dashboard };
var SET_END = 'Dashboard.setDeckQueueFull(inputQueueFull);';
var setter = extract('function setInputQueueFull(', SET_END) + SET_END + '\n}\n';
var HANDLER_END = 'setInputQueueFull(q.full === true);';
var handler = extract('"Char.Input.Queue": function() {', HANDLER_END)
    .replace('"Char.Input.Queue": function() {', 'function __Char_Input_Queue() {') + HANDLER_END + '\n}\n';
(0, eval)('var inputQueueFull = false;\n' + setter + handler);

function frame(q) { GMCPStructs.Char.Input = { Queue: q }; __Char_Input_Queue(); }
function full() { return (0, eval)('inputQueueFull'); }

frame({ depth: 10, full: true });
check('a full frame marks the queue full', full() === true, String(full()));
check('a full frame greys the controls', classes['input-queue-full'] === true, JSON.stringify(classes));

frame({ depth: 9, full: false });
check('a free frame clears it', full() === false && !classes['input-queue-full'], JSON.stringify(classes));
check('each frame reaches the touch deck (Dashboard.setDeckQueueFull, plan 3a-2)',
    JSON.stringify(deckFull) === JSON.stringify([true, false]), JSON.stringify(deckFull));

frame({ depth: 10, full: true });
frame({});
check('a frame without full reads as not full', full() === false, String(full()));

// The fire helper on the automation list refuses command-firing while full
// (via canSendLivePanelCommand), while toggleAutomationItem leaves .auto-tog
// working (Stage 4e).
var autoHelpers = extract('// Shared automation mutation & fire helpers', '// Mode switching (Button-forward <-> Advanced)');
check('fireAutomationItem checks canSendLivePanelCommand (inputQueueFull) while toggleAutomationItem stays independent',
    /function fireAutomationItem\([^)]*\)\s*\{\s*if \(!canMutateAutomation\(\) \|\| !canSendLivePanelCommand\(\)\) return;/.test(autoHelpers) &&
    /function toggleAutomationItem\([^)]*\)\s*\{\s*if \(!canMutateAutomation\(\)\) return;/.test(autoHelpers),
    autoHelpers.slice(0, 260));

// A dropped connection starts the next one empty.
var onclose = extract('socket.onclose = function(event) {', 'if (pendingReconnectToken)');
check('a closed socket clears the full state', onclose.indexOf('setInputQueueFull(false)') >= 0, onclose);

// The grey-out covers the touch deck, the trigger and tick rows and the
// macro and alias chips.
['.auto-chip', '.auto-row', '.deck-grid'].forEach(function (sel) {
    check('dashboard.css greys ' + sel, css.indexOf('body.input-queue-full ' + sel) >= 0, sel);
});

// Menu keeps its slot in every state and sends nothing (D3), so the grey-out
// and the click block apply to the other cells, never to the grid itself (a
// child cannot undo its parent's opacity or filter).
var gridRules = css.split('}').filter(function (r) { return /body\.input-queue-full \.deck-grid/.test(r); }).join('}');
check('the deck grey-out skips Menu', /\.deck-grid\s*>\s*:not\(\.deck-menu\)/.test(gridRules), gridRules);
check('no rule greys the whole grid', !/body\.input-queue-full \.deck-grid\s*[,{]/.test(gridRules), gridRules);

// The cells touchdeck.js tap lets through with the queue full (spec 3
// section 6: they run no command) stay live in the stylesheet too: neither
// grey nor unclickable. Each kind is tapped with queueFull to prove tap
// acts on it, then both deck rules must skip its class.
var TD = require(path.join(ROOT, 'static', 'js', 'touchdeck.js'));
var LIVE = [
    ['deck-menu', { kind: 'menu' }, function (r) { return r.menu; }],
    ['deck-opens', { kind: 'srv', id: 'b1', opens: true }, function (r) { return !!r.open; }],
    ['deck-back', { kind: 'back', id: '' }, function (r) { return r.level === 'top'; }],
    ['deck-more', { kind: 'more' }, function (r) { return r.page === 1; }],
    ['deck-page', { kind: 'page' }, function (r) { return r.page === 1; }]
];
var deckRules = css.split('}').filter(function (r) { return /body\.input-queue-full \.deck-grid > /.test(r); })
    .map(function (r) { return (r.match(/body\.input-queue-full \.deck-grid > [^{,]*/) || [''])[0]; });
check('(two deck rules: the grey-out and the click block)', deckRules.length === 2, JSON.stringify(deckRules));
LIVE.forEach(function (l) {
    var st = { level: 'exits', page: 0, guardUntil: 0, stayUntil: 0, top: null, srv: null, pending: null, seq: 0 };
    var acts = l[2](TD.tap(st, l[1], 1000, false, { queueFull: true }));
    check('with the queue full tap acts on ' + l[0] + ', and the stylesheet keeps it live',
        acts && deckRules.length === 2 && deckRules.every(function (r) { return r.indexOf(':not(.' + l[0] + ')') >= 0; }),
        l[0] + ' acts=' + acts + ' ' + JSON.stringify(deckRules));
});

// A touch deck press (plan 2b) is a player action like a typed command: it
// sends nothing while the queue is full (the deck's grey-out is only CSS, so
// Enter, Space or a screen reader would still activate a button), and once
// sent it leaves "Leaving..." and snaps the view to the newest output, the
// same code SendData runs (playerActed).
var ACTED_END = 'function SendData(';
var acted = extract('function playerActed(', ACTED_END);
var PRESS_END = 'playerActed(false);';
var press = extract('function sendButtonPress(', PRESS_END) + PRESS_END + '\n    return true;\n}\n';
var log = [];
var probe = {
    leavingGame: true,
    setSessionState: function (s) { log.push('state ' + s); probe.leavingGame = false; },
    term: { scrollToBottom: function () { log.push('scroll'); } },
    SendGMCP: function (pkg, obj) { log.push('gmcp ' + pkg + ' ' + JSON.stringify(obj)); return probe.open; },
    open: true
};
global.__probe = probe;
(0, eval)('var __pressScope = (function () {\n' +
    'var p = __probe;\n' +
    'function setSessionState(s) { p.setSessionState(s); }\n' +
    'function SendGMCP(a, b) { return p.SendGMCP(a, b); }\n' +
    'var term = p.term;\n' +
    acted.replace(/\bleavingGame\b/g, 'p.leavingGame') + press +
    'return { press: sendButtonPress };\n}).call({});');
var sendPress = (0, eval)('__pressScope.press');
frame({ depth: 10, full: true });
log = [];
check('a deck press while the queue is full sends nothing', sendPress('m1') === false && log.length === 0, JSON.stringify(log));
frame({ depth: 0, full: false });
log = [];
var sent = sendPress('m1');
check('a deck press sends its id and long false as Char.Button.Press, then leaves "Leaving..." and scrolls to the newest output',
    sent === true && JSON.stringify(log) === JSON.stringify(['gmcp Char.Button.Press {"id":"m1","long":false}', 'state connected', 'scroll']), JSON.stringify(log));
log = [];
sendPress('b00000010', true);
check('a long press says so (plan 3a-2)', log[0] === 'gmcp Char.Button.Press {"id":"b00000010","long":true}', JSON.stringify(log));
probe.open = false; probe.leavingGame = true; log = [];
check('a press on a closed socket changes nothing on the page', sendPress('m1') === false && JSON.stringify(log) === JSON.stringify(['gmcp Char.Button.Press {"id":"m1","long":false}']), JSON.stringify(log));
var sendData = extract('function SendData(', 'function SendGMCP(');
check('SendData runs the same after-send code', /playerActed\(dataToSend === 'quit'\);/.test(sendData) && !/scrollToBottom/.test(sendData) && !/setSessionState/.test(sendData), sendData);

if (failures) { console.log(failures + ' failure(s)'); process.exit(1); }
console.log('all passed');
