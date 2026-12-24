// webclient-automation-pause.test.js: ticks and triggers queue while a menu
// or password prompt is open, release paced through Char.Action.Try after it
// closes, and never fire during login or after disconnect (#375, plan 3g-1 R21),
// plus K1-K21 (TEXTMASK/SETASIDE), D1-D2 (renderAutomation), and E1-E3 (#819).
//
// Run:  node tools/jstest/webclient-automation-pause.test.js
'use strict';

var fs = require('fs');
var path = require('path');
var HTML = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'webclient-pure.html');
var html = fs.readFileSync(HTML, 'utf8');
var AQ = require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'actionqueue.js'));

function extract(a, b) {
    var s = html.indexOf(a); if (s < 0) throw new Error('marker not found: ' + a);
    var e = html.indexOf(b, s + 1); if (e < 0) throw new Error('end marker not found: ' + b);
    return html.slice(s, e);
}

var BANNER = '/////////////////////////////////////////////';
var helpers = extract('function stripAnsi(', BANNER);
var queueCode = extract('var menuOpen = false;', '// Left-click on an auto-chip');
var renderCode = extract('function renderAutomation() {', '// Tick timers are managed inside actionQueueCtrl')
    .replace('function renderAutomation() {', 'function __renderAutomationReal() {');
function lift(name) {
    return extract('"' + name + '": function() {', '\n            },')
        .replace('"' + name + '": function() {', 'function __' + name.replace(/\./g, '_') + '() {') + '\n}\n';
}

var sentData = [], sentGMCP = [], intervals = [];
global.window = {};
global.ActionQueue = AQ;
global.GMCPStructs = { Char: {} };
global.renderAutomation = function () {};
global.SendData = function (d) { sentData.push(d); return true; };
global.SendGMCP = function (pkg, body) { sentGMCP.push({ pkg: pkg, body: body }); };
global.setInterval = function (fn, ms) { intervals.push(fn); return intervals.length; };
global.clearInterval = function (id) { if (id >= 1 && id <= intervals.length) intervals[id - 1] = null; };
global.textInput = { type: 'text', value: '' };
global.debugLog = function () {};
global.autoActiveTab = 'triggers';
(0, eval)(helpers + queueCode + renderCode
    + lift('Char.Menu') + lift('Char.Automation') + lift('Char.Action.Result') + lift('Commands.State'));

var failures = 0;
function check(name, ok, detail) { if (ok) { console.log('ok   ' + name); } else { failures++; console.log('FAIL ' + name + '\n  ' + detail); } }
function setMenu(open) { GMCPStructs.Char.Menu = { open: open }; __Char_Menu(); }
function automation(a) { GMCPStructs.Char.Automation = a; __Char_Automation(); }
function fireTicks() { intervals.forEach(function (fn) { if (fn) fn(); }); }
var round = 10;
function newRound() {
    round++;
    GMCPStructs.Commands = { State: { mode: 'exploration', round: round } };
    __Commands_State();
}
function q() { return (0, eval)('actionQueueCtrl.getQueue()'); }
function qnames() { return q().map(function (e) { return e.name; }); }
function replyLast(status) {
    var last = sentGMCP[sentGMCP.length - 1];
    GMCPStructs.Char.Action = { Result: { id: last.body.id, seq: last.body.seq, status: status } };
    __Char_Action_Result();
}
var clock = Date.now();
function later() { clock += 1500; return clock; }

// Page-load sanity: no orphaned rebuildTickTimers() call (CAR A-001).
check('no orphaned rebuildTickTimers() call in webclient-pure.html', html.indexOf('rebuildTickTimers(') < 0, 'found rebuildTickTimers(');

// Login: nothing before the first Char.Automation.
GMCPStructs.Commands = { State: { mode: 'exploration', round: round } };
__Commands_State();
GMCPStructs.Char.Automation = { ticks: [], triggers: [{ id: 1, enabled: true, pattern: 'You are hungry*', thenCmds: 'eat bread' }] };
runTriggers('You are hungry.', later());
check('no trigger fires before the session automation push', sentGMCP.length === 0, JSON.stringify(sentGMCP));

automation({ ticks: [{ id: 5, enabled: true, intervalSec: 10, commands: 'score;look' }], triggers: [{ id: 1, enabled: true, pattern: 'You are hungry*', thenCmds: 'eat bread' }] });
fireTicks();
check('ticks send first command via Char.Action.Try after automation push',
    sentGMCP.length === 1 && sentGMCP[0].pkg === 'Char.Action.Try' && sentGMCP[0].body.cmd === 'score', JSON.stringify(sentGMCP));
replyLast('fired');
newRound();
check('tick second command sends next round',
    sentGMCP.length === 2 && sentGMCP[1].body.cmd === 'look', JSON.stringify(sentGMCP));
replyLast('fired');
sentGMCP = [];

// Menu open: ticks and triggers queue.
setMenu(true);
newRound();
fireTicks();
runTriggers('You are hungry.', later());
check('nothing is sent while a menu is open', sentData.length === 0 && sentGMCP.length === 0, JSON.stringify([sentData, sentGMCP]));
check('the tick and the trigger are queued', q().length === 2, JSON.stringify(q()));
fireTicks();
check('a tick queues once (dedup)', q().length === 2, String(q().length));

// Close: paced release, one per round, through Char.Action.Try.
setMenu(false);
check('first entry released on close', sentGMCP.length === 1 && sentGMCP[0].body.cmd === 'eat bread', JSON.stringify(sentGMCP));
replyLast('fired');
(0, eval)('drainQueue();');
check('a second drain in the same round sends nothing more', sentGMCP.length === 1, JSON.stringify(sentGMCP));
newRound();
check('second entry (tick) released next round via Try', sentGMCP.length === 2 && sentGMCP[1].body.cmd === 'score', JSON.stringify(sentGMCP));
replyLast('fired');

// Socket close: everything stops and resets (and clears GMCPStructs.Commands, CAR A-007).
sentData = []; sentGMCP = [];
setMenu(true);
var liveTicks = intervals.filter(function (fn) { return fn; });
var capturedTick = liveTicks[liveTicks.length - 1];
check('a tick timer is running before the disconnect', liveTicks.length >= 1, String(liveTicks.length));
(0, eval)('stopAutomation();');
check('disconnect clears every tick timer', intervals.every(function (fn) { return fn === null; }), JSON.stringify(intervals.map(function (fn) { return fn ? 'live' : null; })));
check('disconnect clears GMCPStructs.Commands', GMCPStructs.Commands === undefined, JSON.stringify(GMCPStructs.Commands));
capturedTick();
check('a tick callback that outlives the disconnect sends nothing', sentGMCP.length === 0 && q().length === 0, JSON.stringify([sentGMCP, q()]));
fireTicks();
runTriggers('You are hungry.', later());
check('nothing fires after a disconnect', sentData.length === 0 && sentGMCP.length === 0, JSON.stringify([sentData, sentGMCP]));
check('queue emptied on disconnect', q().length === 0, JSON.stringify(q()));
check('menuOpen reset on disconnect', (0, eval)('menuOpen') === false, String((0, eval)('menuOpen')));
check('loginSettled reset on disconnect', (0, eval)('actionQueueCtrl.isLoginSettled()') === false, 'still settled');

// Source check: socket.onclose calls stopAutomation() as its first statement.
var onclose = extract('socket.onclose = function(event) {', '\n            };');
check('socket.onclose calls stopAutomation()', onclose.indexOf('stopAutomation();') >= 0, onclose);

function freshSession() {
    (0, eval)('stopAutomation();');
    newRound();
    automation({ ticks: [{ id: 5, enabled: true, intervalSec: 10, commands: 'score;look' }], triggers: [] });
    sentData = []; sentGMCP = [];
}

// ---- Plan 3c K31: the command box masked holds automation as a menu does ----
(0, eval)(extract('function handleWebclientCommand(cmdString) {', '// Copyover:'));
function textmask(on) { return handleWebclientCommand('TEXTMASK:' + on); }

// K1. Masked: ticks and triggers queue; nothing is sent.
freshSession();
automation({
    ticks: [{ id: 5, enabled: true, intervalSec: 10, commands: 'score;look' }],
    triggers: [{ id: 1, enabled: true, pattern: 'You are hungry*', thenCmds: 'eat bread' }],
});
textmask(true);
textInput.value = 'hunt';
fireTicks();
runTriggers('You are hungry.', later());
(0, eval)('drainQueue();');
check('K1 nothing is sent while the command box is masked', sentData.length === 0 && sentGMCP.length === 0, JSON.stringify([sentData, sentGMCP]));
check('K1 the tick and the trigger wait in the queue', q().length === 2, JSON.stringify(q()));

// K2. Unmasked: the half-typed secret is emptied out of the box, and the held queue is released.
textmask(false);
check('K2 unmasking empties the command box', textInput.type === 'text' && textInput.value === '', JSON.stringify(textInput));
check('K2 unmasking releases the first held entry via Try', sentGMCP.length === 1 && sentGMCP[0].body.cmd === 'eat bread', JSON.stringify(sentGMCP));
replyLast('fired');
newRound();
check('K2 the next entry goes the round after', sentGMCP.length === 2 && sentGMCP[1].body.cmd === 'score', JSON.stringify(sentGMCP));
replyLast('fired');

// K3. A menu still open keeps holding after the box unmasks.
freshSession();
setMenu(true);
textmask(true);
fireTicks();
textmask(false);
check('K3 an open menu still holds after the box unmasks', sentGMCP.length === 0 && q().length === 1, JSON.stringify([sentGMCP, q()]));
setMenu(false);
check('K3 the menu closing releases it', sentGMCP.length === 1 && sentGMCP[0].body.cmd === 'score', JSON.stringify(sentGMCP));

// K4. TEXTMASK:false with the box already text leaves what is typed there.
textInput.value = 'look';
textmask(false);
check('K4 an unmask that changes nothing keeps the typed text', textInput.value === 'look', JSON.stringify(textInput));
textInput.value = '';

// ---- Plan 3c O9: the set-aside holds only while the box has text ----
function setaside(on) { return handleWebclientCommand('SETASIDE:' + on); }
global.window = global.window || {};
(0, eval)('var linesSent = 0;');
function cleared() { return sentGMCP.filter(function (g) { return g.pkg === 'Char.Input.Cleared'; }).length; }
function typed(v) { textInput.value = v; reportBoxClearedIfEmpty(); }

// K5-K9
freshSession();
textmask(true);
textInput.value = '';
check('K5 SETASIDE is a web client command', setaside(true) === true, 'handleWebclientCommand returned false');
check('K5 an empty box at SETASIDE:true sends one Char.Input.Cleared', cleared() === 1 && sentData.length === 0, JSON.stringify([sentData, sentGMCP]));
typed('');
check('K5 a second empty input sends no second report', cleared() === 1, JSON.stringify(sentGMCP));
textInput.value = 'hunter2';
check('K6 Enter is held after the report while the box is masked', setAsideHoldsEnter() === true, 'not held');
textmask(false);
setaside(false);
check('K7 the unmask empties the box', textInput.value === '' && textInput.type === 'text', JSON.stringify(textInput));
check('K7 Enter is not held after SETASIDE:false', setAsideHoldsEnter() === false, 'still held');
textmask(true);
setaside(true);
check('K7 a new set-aside reports again', cleared() === 2, JSON.stringify(sentGMCP));
textmask(false);
setaside(false);

freshSession();
textmask(true);
textInput.value = 'hunt';
setaside(true);
check('K8 text in the box at SETASIDE:true sends nothing', cleared() === 0 && sentData.length === 0, JSON.stringify([sentData, sentGMCP]));
check('K8 Enter is not held while the box has text and no report went', setAsideHoldsEnter() === false, 'held');
typed('hun');
check('K8 an input that leaves text sends nothing', cleared() === 0, JSON.stringify(sentGMCP));
typed('');
check('K8 emptying the box by hand sends one Char.Input.Cleared', cleared() === 1, JSON.stringify(sentGMCP));
typed('');
check('K8 only once', cleared() === 1, JSON.stringify(sentGMCP));
textmask(false);
setaside(false);

freshSession();
textmask(true);
textInput.value = 'hunter2';
setaside(true);
textInput.value = '';
check('K9 a box the client empties sends nothing', cleared() === 0, JSON.stringify(sentGMCP));
typed('x');
check('K9 with no set-aside, input never reports', (setaside(false), typed(''), cleared() === 0), JSON.stringify(sentGMCP));
textmask(false);

// K10
check('K10 an input listener reports an emptied box', /textInput\.addEventListener\('input', reportBoxClearedIfEmpty\)/.test(html), 'no input listener');
check('K10 socket.onclose forgets the set-aside', /endSetAside\(\);/.test(onclose), 'onclose does not call endSetAside');

// K11-K21
var stubSendData = global.SendData;
global.WebSocket = { OPEN: 1 };
global.socket = { readyState: 1, send: function (d) { sentData.push(d); } };
global.screenReader = { sent: function () {}, lineSent: function () {}, phrase: function () {}, write: function () {} };
global.playerActed = function () {};
global.gameLine = function () {};
global.printNetStats = function () {};
global.window = global.window || {};
global.window.ScreenReader = { matchPhrase: function () { return null; } };
global.codeShortcuts = {};
(0, eval)('var payloadsSent = 0, totalBytesSent = 0, linesSent = 0, inGame = true, sendWait = null;'
    + 'var commandHistory = [], historyPosition = 0, commandHistoryMaxLength = 30;'
    + extract('function playerSend(line) {', '// Called by the Char GMCP handler')
    + extract('function SendData(dataToSend) {', '// Send a client->server GMCP frame'));
(0, eval)(extract("textInput.addEventListener('keydown', ", '// What the page does once a player action is sent')
    .replace("textInput.addEventListener('keydown', ", 'var __keydown = ('));
function enter() {
    var prevented = false;
    __keydown({ key: 'Enter', code: 'Enter', target: textInput, preventDefault: function () { prevented = true; } });
    return prevented;
}

freshSession();
textInput.type = 'text';
textInput.value = 'look';
enter();
check('K11 the harness sees an ordinary Enter send', JSON.stringify(sentData) === '["look"]', JSON.stringify(sentData));
sentData = [];
textmask(true);
textInput.value = '';
setaside(true);
textInput.value = 'hunter2';
check('K11 Enter after the report is prevented', enter() === true, 'not prevented');
check('K11 Enter after the report sends nothing', sentData.length === 0 && cleared() === 1, JSON.stringify([sentData, sentGMCP]));
textmask(false);
setaside(false);

freshSession();
textmask(true);
textInput.value = 'hunt';
setaside(true);
playerSend('=1');
check('K12 the macro line goes out', JSON.stringify(sentData) === '["=1"]', JSON.stringify(sentData));
check('K12 after a line went out Enter is held', setAsideHoldsEnter() === true, 'not held');
sentData = [];
enter();
check('K12 the held Enter sends nothing', sentData.length === 0, JSON.stringify(sentData));
typed('');
check('K12 emptying the box after the line sends no report', cleared() === 0, JSON.stringify(sentGMCP));
textmask(false);
setaside(false);

freshSession();
textmask(true);
textInput.value = 'hunter2';
setaside(true);
enter();
check('K12 the typed line goes out', JSON.stringify(sentData) === '["hunter2"]' && textInput.value === '', JSON.stringify([sentData, textInput]));
textInput.value = 'hunter3';
enter();
check('K12 Enter after a typed line is held until the unmask', JSON.stringify(sentData) === '["hunter2"]', JSON.stringify(sentData));
typed('');
check('K12 no report after a typed line', cleared() === 0, JSON.stringify(sentGMCP));
textmask(false);
setaside(false);
textInput.value = 'look';
enter();
check('K12 after the unmask Enter sends again', JSON.stringify(sentData) === '["hunter2","look"]', JSON.stringify(sentData));

freshSession();
textmask(true);
textInput.value = '';
setaside(true);
check('K13 premise: Enter held after the report', setAsideHoldsEnter() === true, 'not held');
setaside(false);
check('K13 SETASIDE:false alone releases Enter', textInput.type === 'password' && setAsideHoldsEnter() === false, JSON.stringify(textInput));
textmask(false);

var HotInput = require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'hotinput.js'));
global.window.HotInput = HotInput;
var timers = [], realSetTimeout = global.setTimeout, realClearTimeout = global.clearTimeout;
global.setTimeout = function (fn, ms) { timers.push({ fn: fn, ms: ms, live: true }); return timers.length; };
global.clearTimeout = function (id) { if (id >= 1 && id <= timers.length) timers[id - 1].live = false; };
function liveTimers() { return timers.filter(function (x) { return x.live; }); }
function fireTimers() { liveTimers().forEach(function (x) { x.live = false; x.fn(); }); }
global.screenReader.done = function () {};
(0, eval)(lift('Char.Input.Done'));
function done(seq) { GMCPStructs.Char.Input = { Done: { seq: seq, menu: false } }; __Char_Input_Done(); }
function lines() { return (0, eval)('linesSent'); }
function inFlight() {
    freshSession();
    timers = [];
    textmask(true);
    done(lines());
    textInput.value = 'hunter2';
    enter();
    return lines();
}

var seq14 = inFlight();
textInput.value = 'flee';
setaside(true);
check('K14 a line in flight at SETASIDE:true holds Enter', setAsideHoldsEnter() === true, 'not held');
check('K14 no report goes', cleared() === 0, JSON.stringify(sentGMCP));
check('K14 one timer at the keyboard ceiling', liveTimers().length === 1 && liveTimers()[0].ms === HotInput.MENU_WAIT_CEILING_MS, JSON.stringify(timers));
enter();
check('K14 the held Enter sends nothing', JSON.stringify(sentData) === '["hunter2"]', JSON.stringify(sentData));
textmask(false);
setaside(false);
check('K14 the unmask and SETASIDE:false release Enter and the timer', setAsideHoldsEnter() === false && liveTimers().length === 0, JSON.stringify(timers));
done(seq14);
check('K14 the line\'s later Done changes nothing', cleared() === 0 && setAsideHoldsEnter() === false, JSON.stringify(sentGMCP));

var seq15 = inFlight();
textInput.value = 'flee';
setaside(true);
done(seq15);
check('K15 the line\'s Done undoes the inferred hold', setAsideHoldsEnter() === false && liveTimers().length === 0, JSON.stringify(timers));
textInput.value = 'flee';
enter();
check('K15 Enter works again', JSON.stringify(sentData) === '["hunter2","flee"]', JSON.stringify(sentData));
textmask(false);
setaside(false);
seq15 = inFlight();
textInput.value = '';
setaside(true);
check('K15 premise: no report while the line is in flight', cleared() === 0, JSON.stringify(sentGMCP));
done(seq15);
check('K15 after the undo an empty box reports at once', cleared() === 1, JSON.stringify(sentGMCP));
textmask(false);
setaside(false);

inFlight();
textInput.value = 'flee';
setaside(true);
fireTimers();
check('K16 the ceiling undoes the inferred hold', setAsideHoldsEnter() === false, 'still held');
check('K16 with text in the box no report goes', cleared() === 0, JSON.stringify(sentGMCP));
textmask(false);
setaside(false);
inFlight();
textInput.value = '';
setaside(true);
fireTimers();
check('K16 at the ceiling an empty box reports', cleared() === 1, JSON.stringify(sentGMCP));
textmask(false);
setaside(false);

var seq17 = inFlight();
textInput.value = 'flee';
setaside(true);
playerSend('=2');
check('K17 the line sent while held clears the timer', liveTimers().length === 0, JSON.stringify(timers));
done(seq17);
fireTimers();
check('K17 the O12 hold survives the earlier line\'s Done and the ceiling', setAsideHoldsEnter() === true, 'released');
textmask(false);
setaside(false);

freshSession();
timers = [];
textmask(true);
done(lines());
textInput.value = 'flee';
setaside(true);
check('K18 nothing in flight: Enter is not held and no timer is armed', setAsideHoldsEnter() === false && liveTimers().length === 0, JSON.stringify(timers));
textmask(false);
setaside(false);

inFlight(); textInput.value = 'flee'; setaside(true);
setaside(false);
check('K19 SETASIDE:false clears the timer', liveTimers().length === 0, JSON.stringify(timers));
textmask(false);
inFlight(); textInput.value = 'flee'; setaside(true);
textmask(false);
check('K19 the unmask clears the timer', liveTimers().length === 0, JSON.stringify(timers));
setaside(false);
inFlight(); textInput.value = 'flee'; setaside(true);
endSetAside();
check('K19 a closed socket clears the timer', liveTimers().length === 0, JSON.stringify(timers));
textmask(false);

(0, eval)(extract('socket.onopen = function() {', '// A new connection centres on its first room')
    .replace('socket.onopen = function() {', 'function __onopenHead() {') + '}');
inFlight();
textInput.value = 'look';
enter();
done(lines());
check('K20 premise: the old socket answered its lines', lines() >= 2, String(lines()));
textmask(false);
__onopenHead();
textmask(true);
timers = [];
textInput.value = 'hunter2';
enter();
textInput.value = 'flee';
setaside(true);
check('K20 after a reconnect a line in flight holds Enter', setAsideHoldsEnter() === true, 'not held: the old Done count hid the line');
done(1);
check('K20 the new socket\'s Done 1 releases it', setAsideHoldsEnter() === false && liveTimers().length === 0, JSON.stringify(timers));
textmask(false);
setaside(false);

var first21 = inFlight();
textInput.value = 'look';
enter();
var second21 = lines();
textInput.value = 'flee';
setaside(true);
check('K21 premise: two lines in flight hold Enter', second21 === first21 + 1 && setAsideHoldsEnter() === true, String([first21, second21]));
done(first21);
check('K21 the first line\'s Done keeps the hold', setAsideHoldsEnter() === true && liveTimers().length === 1, JSON.stringify(timers));
done(second21);
check('K21 the second line\'s Done releases it', setAsideHoldsEnter() === false && liveTimers().length === 0, JSON.stringify(timers));
textmask(false);
setaside(false);

global.setTimeout = realSetTimeout;
global.clearTimeout = realClearTimeout;
global.SendData = stubSendData;

// ---- Display: D1-D2 (renderAutomation queued tick + pendingCmds) ----
function fakeEl(tag) {
    return {
        tagName: tag, className: '', textContent: '', dataset: {}, attrs: {}, children: [],
        get firstChild() { return this.children[0] || null; },
        get classList() {
            var self = this;
            return {
                contains: function (c) { return self.className.split(/\s+/).indexOf(c) !== -1; },
                add: function (c) { if (!this.contains(c)) self.className = (self.className + ' ' + c).trim(); },
                remove: function (c) { self.className = self.className.split(/\s+/).filter(function (x) { return x && x !== c; }).join(' '); },
                toggle: function (c, on) { if (on) this.add(c); else this.remove(c); }
            };
        },
        setAttribute: function (k, v) { this.attrs[k] = String(v); },
        removeAttribute: function (k) { delete this.attrs[k]; },
        appendChild: function (c) { this.children.push(c); return c; },
        removeChild: function (c) { this.children.splice(this.children.indexOf(c), 1); return c; },
        addEventListener: function () {}
    };
}
global.autoViewMode = 'advanced';
var autoList = fakeEl('div');
global.document = { getElementById: function (id) { return id === 'auto-list' ? autoList : null; }, createElement: fakeEl };
function rowText(row) { return row.children.map(function (c) { return c.textContent; }).join(' | '); }

freshSession();
GMCPStructs.Char.Automation.triggers = [{ id: 1, enabled: true, pattern: 'You are hungry*', thenCmds: 'eat bread', name: 'Hunger' }];
setMenu(true);
fireTicks();
__renderAutomationReal();
var rows = autoList.children.filter(function (c) { return /auto-row/.test(c.className); });
var tickRow = rows[0];
check('D1 the queued tick row shows its own name', !!tickRow && tickRow.children.some(function (c) { return c.className === 'name' && c.textContent === 'tick: 5'; }), tickRow ? rowText(tickRow) : 'no row');
check('D1 the queued tick row is unwired', !!tickRow && tickRow.dataset.autoType === undefined && tickRow.dataset.autoId === undefined && tickRow.dataset.autoKey === undefined, tickRow ? JSON.stringify(tickRow.dataset) : 'no row');
check('D1 the configured trigger still renders as a trigger row', rows.length === 2 && rows[1].dataset.autoType === 'trigger' && rows[1].dataset.autoId === '1', JSON.stringify(rows.map(function (r) { return r.dataset; })));

GMCPStructs.Char.Automation.triggers = [];
__renderAutomationReal();
var rows2 = autoList.children.filter(function (c) { return /auto-row/.test(c.className); });
var empty2 = autoList.children.filter(function (c) { return c.className === 'auto-empty'; });
check('D2 queued tick shows when no triggers are configured', rows2.length === 1 && empty2.length === 1, autoList.children.map(function (c) { return c.className; }).join(','));

// ---- E1-E3: #819 logged-out Automation guards ----
var termLines = [];
global.term = { write: function (s) { termLines.push(s); }, writeln: function (s) { termLines.push(s + '\r\n'); } };
var srWrites = [];
global.screenReader = { write: function (t) { srWrites.push(t); } };
(0, eval)(extract('function gameLine(text) {', '// Called by the Char GMCP handler'));
(0, eval)(extract('const AUTOMATION_LOGIN_MESSAGE', '// quit is not instant')
    .replace('const AUTOMATION_LOGIN_MESSAGE', 'var AUTOMATION_LOGIN_MESSAGE'));
(0, eval)('stopAutomation();');
check('E1 logged out: the helper stops the action', automationNeedsLogin() === true, 'returned false');
check('E1 logged out: the player is told why, on a line of its own',
    termLines.join('').indexOf('\r\n' + AUTOMATION_LOGIN_MESSAGE + '\r\n') >= 0, JSON.stringify(termLines));
check('E1 logged out: the screen reader log gets the message too',
    srWrites.join('').indexOf(AUTOMATION_LOGIN_MESSAGE) >= 0, JSON.stringify(srWrites));
termLines = [];
(0, eval)('automationReady = true;');
check('E2 logged in: the helper lets the action through', automationNeedsLogin() === false, 'returned true');
check('E2 logged in: no message', termLines.length === 0, JSON.stringify(termLines));
check('E3 opening an editor (+ New, Edit) checks first',
    /window\.openAutoModal\s+= function\(title, bodyEl, onSave\) \{[\s\S]{0,200}if \(automationNeedsLogin\(\)\) return;/.test(html), 'not wired');
check('E3 Save in an open editor checks first and keeps the editor open',
    /function doSave\(\) \{[\s\S]{0,300}if \(!automationReady\) \{[\s\S]{0,200}return;\s*\}/.test(html), 'not wired');
check('E3 switches, chips and test-fires check first',
    /getElementById\("auto-list"\)\.addEventListener\("click", function\(e\) \{[\s\S]{0,400}automationNeedsLogin\(\)/.test(html), 'not wired');
check('E3 deletes check first',
    /window\.autoRemoveRow = function\(type, key\) \{[\s\S]{0,150}if \(automationNeedsLogin\(\)\) return;/.test(html), 'not wired');

(0, eval)('stopAutomation();');
console.log(failures ? failures + ' FAILED' : 'all ok');
process.exit(failures ? 1 : 0);
