// webclient-automation-pause.test.js: ticks and triggers queue while a menu
// is open, release paced after it closes, and never fire during login (#375).
//
// Run:  node tools/jstest/webclient-automation-pause.test.js
'use strict';

var fs = require('fs');
var path = require('path');
var HTML = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'webclient-pure.html');
var html = fs.readFileSync(HTML, 'utf8');
function extract(a, b) {
    var s = html.indexOf(a); if (s < 0) throw new Error('marker not found: ' + a);
    var e = html.indexOf(b, s + 1); if (e < 0) throw new Error('end marker not found: ' + b);
    return html.slice(s, e);
}

var BANNER = '/////////////////////////////////////////////';
var queueCode = extract('var actionQueue = [];', 'function runTriggers(');
var triggerCode = extract('function runTriggers(', '// Left-click on an auto-chip');
// stripAnsi through fireTriggerCommands, including the page's own
// triggerLastFire and TRIGGER_MIN_INTERVAL_MS.
var helpers = extract('function stripAnsi(', BANNER);
var tickCode = extract('function rebuildTickTimers() {', BANNER);
var renderCode = extract('function renderAutomation() {', 'function rebuildTickTimers() {')
    .replace('function renderAutomation() {', 'function __renderAutomationReal() {');
function lift(name) {
    return extract('"' + name + '": function() {', '\n            },')
        .replace('"' + name + '": function() {', 'function __' + name.replace(/\./g, '_') + '() {') + '\n}\n';
}

// Interval stub: clearInterval nulls the timer's slot, so the disconnect
// checks can see directly that every timer was cleared. The tick callback's
// own automationReady check is proven separately, by calling a callback
// captured before the disconnect.
var sentData = [], sentGMCP = [], intervals = [];
global.GMCPStructs = { Char: {} };
global.renderAutomation = function () {};
global.SendData = function (d) { sentData.push(d); return true; };
global.SendGMCP = function (pkg, body) { sentGMCP.push({ pkg: pkg, body: body }); };
global.setInterval = function (fn, ms) { intervals.push(fn); return intervals.length; };
global.clearInterval = function (id) { if (id >= 1 && id <= intervals.length) intervals[id - 1] = null; };
global.tickTimers = {}; global.tickTimersSig = '';
// The command box: a password field while the server masks the input.
global.textInput = { type: 'text', value: '' };
global.debugLog = function () {};
global.autoActiveTab = 'triggers';
(0, eval)(helpers + queueCode + triggerCode + tickCode + renderCode
    + lift('Char.Menu') + lift('Char.Automation') + lift('Char.Action.Result'));

var failures = 0;
function check(name, ok, detail) { if (ok) { console.log('ok   ' + name); } else { failures++; console.log('FAIL ' + name + '\n  ' + detail); } }
function setMenu(open) { GMCPStructs.Char.Menu = { open: open }; __Char_Menu(); }
function automation(a) { GMCPStructs.Char.Automation = a; __Char_Automation(); }
function fireTicks() { intervals.forEach(function (fn) { if (fn) fn(); }); }
function newRound() { (0, eval)('queueFiredThisRound = false; drainQueue();'); }
function q() { return (0, eval)('actionQueue'); }
function qnames() { return q().map(function (e) { return e.name; }); }
function reply(id, status) { GMCPStructs.Char.Action = { Result: { id: id, status: status } }; __Char_Action_Result(); }
var MIN_GAP = (0, eval)('TRIGGER_MIN_INTERVAL_MS');
var clock = Date.now();
function later() { clock += MIN_GAP + 1; return clock; }

// Login: nothing before the first Char.Automation.
(0, eval)('queueLoginSettled = true;');
GMCPStructs.Char.Automation = { ticks: [], triggers: [{ id: 1, enabled: true, pattern: 'You are hungry*', thenCmds: 'eat bread' }] };
runTriggers('You are hungry.', later());
check('no trigger fires before the session automation push', sentData.length === 0, JSON.stringify(sentData));

automation({ ticks: [{ id: 5, enabled: true, intervalSec: 10, commands: 'score;look' }], triggers: [{ id: 1, enabled: true, pattern: 'You are hungry*', thenCmds: 'eat bread' }] });
fireTicks();
check('ticks send after the automation push', JSON.stringify(sentData) === '["score","look"]', JSON.stringify(sentData));
sentData = [];

// Menu open: ticks and immediate triggers queue.
setMenu(true);
fireTicks();
runTriggers('You are hungry.', later());
check('nothing is sent while a menu is open', sentData.length === 0 && sentGMCP.length === 0, JSON.stringify([sentData, sentGMCP]));
check('the tick and the trigger are queued', q().length === 2, JSON.stringify(q()));
fireTicks();
check('a tick queues once (dedup)', q().length === 2, String(q().length));

// The drain itself is gated: a queue-mode trigger and a direct drain call
// send nothing while the menu is open.
GMCPStructs.Char.Automation.triggers.push({ id: 2, enabled: true, pattern: 'You feel weak*', thenCmds: 'kick', queueMode: 'back' });
runTriggers('You feel weak.', later());
(0, eval)('drainQueue();');
check('drainQueue sends nothing while a menu is open', sentData.length === 0 && sentGMCP.length === 0, JSON.stringify([sentData, sentGMCP]));
check('the back-mode trigger queues behind the direct entries', q().length === 3 && q()[2].triggerId === 2 && !q()[2].direct, JSON.stringify(q()));

// Close: paced release, one per round, every command of the entry.
setMenu(false);
check('first entry released on close', JSON.stringify(sentData) === '["score","look"]', JSON.stringify(sentData));
(0, eval)('drainQueue();');
check('a second drain in the same round sends nothing more', JSON.stringify(sentData) === '["score","look"]' && sentGMCP.length === 0, JSON.stringify([sentData, sentGMCP]));
newRound();
check('second entry released next round', JSON.stringify(sentData) === '["score","look","eat bread"]', JSON.stringify(sentData));
newRound();
check('the back-mode entry goes out as a Try the round after', sentGMCP.length === 1 && sentGMCP[0].pkg === 'Char.Action.Try' && sentGMCP[0].body.id === 2 && sentGMCP[0].body.cmd === 'kick', JSON.stringify(sentGMCP));
reply(2, 'fired');

// Socket close: everything stops and resets.
sentData = []; sentGMCP = [];
setMenu(true);
var liveTicks = intervals.filter(function (fn) { return fn; });
var capturedTick = liveTicks[liveTicks.length - 1];
check('a tick timer is running before the disconnect', liveTicks.length >= 1, String(liveTicks.length));
(0, eval)('stopAutomation();');
check('disconnect clears every tick timer', intervals.every(function (fn) { return fn === null; }), JSON.stringify(intervals.map(function (fn) { return fn ? 'live' : null; })));
capturedTick();
check('a tick callback that outlives the disconnect sends nothing', sentData.length === 0 && q().length === 0, JSON.stringify([sentData, q()]));
fireTicks();
runTriggers('You are hungry.', later());
check('nothing fires after a disconnect', sentData.length === 0 && sentGMCP.length === 0, JSON.stringify([sentData, sentGMCP]));
check('queue emptied on disconnect', q().length === 0, JSON.stringify(q()));
check('menuOpen reset on disconnect', (0, eval)('menuOpen') === false, String((0, eval)('menuOpen')));
check('queueLoginSettled reset on disconnect', (0, eval)('queueLoginSettled') === false, String((0, eval)('queueLoginSettled')));

// Source check: socket.onclose calls stopAutomation() as its first statement.
var onclose = extract('socket.onclose = function(event) {', '\n            };');
var firstStmt = onclose.split('\n')[1].trim();
check('socket.onclose calls stopAutomation() first', /^stopAutomation\(\);/.test(firstStmt), firstStmt);

// ---- Mixed queue: direct entries and Try entries share one pacing ----
function freshSession() {
    (0, eval)('stopAutomation(); queueLoginSettled = true;');
    automation({ ticks: [{ id: 5, enabled: true, intervalSec: 10, commands: 'score;look' }], triggers: [] });
    sentData = []; sentGMCP = [];
}

// M1. A direct entry behind an in-flight Try waits for the reply AND the next round.
freshSession();
enqueueTriggerAction({ id: 7, name: 'B', queueMode: 'back' }, 'kick');
check('M1 the Try entry is in flight', sentGMCP.length === 1 && sentGMCP[0].body.id === 7, JSON.stringify(sentGMCP));
setMenu(true);
fireTicks();
setMenu(false);
check('M1 the direct entry waits while the Try is in flight', sentData.length === 0, JSON.stringify(sentData));
reply(7, 'fired');
check('M1 the direct entry waits for the next round after the reply', sentData.length === 0, JSON.stringify(sentData));
newRound();
check('M1 the next round sends the direct entry', JSON.stringify(sentData) === '["score","look"]', JSON.stringify(sentData));

// M2. A front Try entry arriving while a direct entry is queued goes ahead of it.
freshSession();
setMenu(true);
fireTicks();
enqueueTriggerAction({ id: 8, name: 'F', queueMode: 'front' }, 'bash');
check('M2 the front entry sits ahead of the direct entry', JSON.stringify(qnames()) === '["F","tick: 5"]', JSON.stringify(qnames()));
check('M2 nothing sent while the menu is open', sentData.length === 0 && sentGMCP.length === 0, JSON.stringify([sentData, sentGMCP]));
setMenu(false);
check('M2 close sends the front Try first', sentGMCP.length === 1 && sentGMCP[0].body.id === 8 && sentData.length === 0, JSON.stringify([sentData, sentGMCP]));
reply(8, 'fired');
newRound();
check('M2 then the direct entry next round', JSON.stringify(sentData) === '["score","look"]', JSON.stringify(sentData));

// ---- Plan 3c K31: the command box masked holds automation as a menu does ----
// While the box is a password field, a fight may have dropped the password
// question and the server sets the next typed line aside. A tick or trigger
// line sent then would take that set-aside, and the half-typed password
// would run as a command. So they wait in the menu's own queue.
(0, eval)(extract('function handleWebclientCommand(cmdString) {', '// Copyover:'));
function textmask(on) { return handleWebclientCommand('TEXTMASK:' + on); }

// K1. Masked: ticks and immediate triggers queue; nothing is sent.
freshSession();
GMCPStructs.Char.Automation.triggers = [{ id: 1, enabled: true, pattern: 'You are hungry*', thenCmds: 'eat bread' }];
textmask(true);
textInput.value = 'hunt';
fireTicks();
runTriggers('You are hungry.', later());
(0, eval)('drainQueue();');
check('K1 nothing is sent while the command box is masked', sentData.length === 0 && sentGMCP.length === 0, JSON.stringify([sentData, sentGMCP]));
check('K1 the tick and the trigger wait in the queue', q().length === 2 && q().every(function (e) { return e.direct; }), JSON.stringify(q()));

// K2. Unmasked: the half-typed secret is emptied out of the box, and the
// held queue is released, paced, as when a menu closes.
textmask(false);
check('K2 unmasking empties the command box', textInput.type === 'text' && textInput.value === '', JSON.stringify(textInput));
check('K2 unmasking releases the first held entry', JSON.stringify(sentData) === '["score","look"]', JSON.stringify(sentData));
newRound();
check('K2 the next entry goes the round after', JSON.stringify(sentData) === '["score","look","eat bread"]', JSON.stringify(sentData));

// K3. A menu still open keeps holding after the box unmasks.
freshSession();
setMenu(true);
textmask(true);
fireTicks();
textmask(false);
check('K3 an open menu still holds after the box unmasks', sentData.length === 0 && q().length === 1, JSON.stringify([sentData, q()]));
setMenu(false);
check('K3 the menu closing releases it', JSON.stringify(sentData) === '["score","look"]', JSON.stringify(sentData));

// K4. TEXTMASK:false with the box already text leaves what is typed there.
textInput.value = 'look';
textmask(false);
check('K4 an unmask that changes nothing keeps the typed text', textInput.value === 'look', JSON.stringify(textInput));
textInput.value = '';

// ---- Plan 3c O9: the set-aside holds only while the box has text ----
// The server says SETASIDE:true when a fight dropped a masked question. An
// empty box has no secret to protect, so the client reports it
// (Char.Input.Cleared) and the server ends the set-aside and unmasks.
function setaside(on) { return handleWebclientCommand('SETASIDE:' + on); }
// The page's window and its line count, which SETASIDE:true reads (O13).
// No hotinput.js until K14, so nothing is inferred before then.
global.window = global.window || {};
(0, eval)('var linesSent = 0;');
function cleared() { return sentGMCP.filter(function (g) { return g.pkg === 'Char.Input.Cleared'; }).length; }
function typed(v) { textInput.value = v; reportBoxClearedIfEmpty(); } // an input event

// K5. SETASIDE:true with an empty box reports it once.
freshSession();
textmask(true);
textInput.value = '';
check('K5 SETASIDE is a web client command', setaside(true) === true, 'handleWebclientCommand returned false');
check('K5 an empty box at SETASIDE:true sends one Char.Input.Cleared', cleared() === 1 && sentData.length === 0, JSON.stringify([sentData, sentGMCP]));
typed('');
check('K5 a second empty input sends no second report', cleared() === 1, JSON.stringify(sentGMCP));

// K6. After the report, Enter in the still-masked box sends nothing until
// the unmask: a password typed in that moment would run as a command.
textInput.value = 'hunter2';
check('K6 Enter is held after the report while the box is masked', setAsideHoldsEnter() === true, 'not held');

// K7. The unmask ends it; the next set-aside reports again.
textmask(false);
setaside(false);
check('K7 the unmask empties the box', textInput.value === '' && textInput.type === 'text', JSON.stringify(textInput));
check('K7 Enter is not held after SETASIDE:false', setAsideHoldsEnter() === false, 'still held');
textmask(true);
setaside(true);
check('K7 a new set-aside reports again', cleared() === 2, JSON.stringify(sentGMCP));
textmask(false);
setaside(false);

// K8. Text in the box at SETASIDE:true: nothing is sent and Enter is not
// held (the line is set aside as before). Emptying the box by hand reports
// it, once.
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

// K9. A box the client empties itself (after sending the line, which takes
// the set-aside on its own) fires no input event and sends nothing.
freshSession();
textmask(true);
textInput.value = 'hunter2';
setaside(true);
textInput.value = ''; // the Enter path's own clear: an assignment
check('K9 a box the client empties sends nothing', cleared() === 0, JSON.stringify(sentGMCP));
typed('x');
check('K9 with no set-aside, input never reports', (setaside(false), typed(''), cleared() === 0), JSON.stringify(sentGMCP));
textmask(false);

// K10. Source checks: an input listener reports an emptied box, and a
// closed socket forgets the set-aside (a new connection starts with none).
check('K10 an input listener reports an emptied box', /textInput\.addEventListener\('input', reportBoxClearedIfEmpty\)/.test(html), 'no input listener');
check('K10 socket.onclose forgets the set-aside', /endSetAside\(\);/.test(onclose), 'onclose does not call endSetAside');

// The page's own send path from here on: the real keydown handler, the
// real playerSend and the real SendData, on a fake open socket that
// records each text frame in sentData. The stub goes back after K13.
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

// K11. Enter, driven through the real handler. Without a set-aside it sends
// the line (the harness can see a send); after a report, in the still-masked
// box, it returns before sending anything.
freshSession();
textInput.type = 'text';
textInput.value = 'look';
enter();
check('K11 the harness sees an ordinary Enter send', JSON.stringify(sentData) === '["look"]', JSON.stringify(sentData));
sentData = [];
textmask(true);
textInput.value = '';
setaside(true); // empty box: the report goes
textInput.value = 'hunter2';
check('K11 Enter after the report is prevented', enter() === true, 'not prevented');
check('K11 Enter after the report sends nothing', sentData.length === 0 && cleared() === 1, JSON.stringify([sentData, sentGMCP]));
textmask(false);
setaside(false);

// K12. O12: any line that goes out while a set-aside holds takes it, so
// Enter is held after it as after a report, and no report follows.
// An F-key macro (playerSend), with text still in the box:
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
// A typed Enter: the line goes, the box empties by assignment, then the
// next Enter is held and no report goes.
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

// K13. SETASIDE:false on its own resets the state: with the box still a
// password field (no TEXTMASK:false), Enter is no longer held.
freshSession();
textmask(true);
textInput.value = '';
setaside(true);
check('K13 premise: Enter held after the report', setAsideHoldsEnter() === true, 'not held');
setaside(false);
check('K13 SETASIDE:false alone releases Enter', textInput.type === 'password' && setAsideHoldsEnter() === false, JSON.stringify(textInput));
textmask(false);

// ---- O12 for a line already on its way, with O13's 2-second release ----
// A line the client sent that Char.Input.Done has not answered when
// SETASIDE:true arrives may be the one the server sets aside, so Enter is
// held and no report goes. That line's Done, with no SETASIDE:false first,
// undoes it (the line was handled before the drop), and so does the phone
// keyboard's own ceiling (hotinput.js MENU_WAIT_CEILING_MS) when no Done
// comes at all (a line refused at the queue cap gets none). The real
// hotinput.js gives the page its ceiling; timers are captured here.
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
// inFlight: a fresh session, the box masked, every earlier line answered,
// then one line sent (Enter) that is not answered yet. Returns its seq.
function inFlight() {
    freshSession();
    timers = [];
    textmask(true);
    done(lines());
    textInput.value = 'hunter2';
    enter();
    return lines();
}

// K14. In flight, then SETASIDE:true with text in the box: Enter is held,
// no report goes, and the ceiling's timer is armed with hotinput's value.
var seq14 = inFlight();
textInput.value = 'flee';
setaside(true);
check('K14 a line in flight at SETASIDE:true holds Enter', setAsideHoldsEnter() === true, 'not held');
check('K14 no report goes', cleared() === 0, JSON.stringify(sentGMCP));
check('K14 one timer at the keyboard ceiling', liveTimers().length === 1 && liveTimers()[0].ms === HotInput.MENU_WAIT_CEILING_MS, JSON.stringify(timers));
enter();
check('K14 the held Enter sends nothing', JSON.stringify(sentData) === '["hunter2"]', JSON.stringify(sentData));
// The line took the set-aside: SETASIDE:false comes before its Done.
textmask(false);
setaside(false);
check('K14 the unmask and SETASIDE:false release Enter and the timer', setAsideHoldsEnter() === false && liveTimers().length === 0, JSON.stringify(timers));
done(seq14);
check('K14 the line\'s later Done changes nothing', cleared() === 0 && setAsideHoldsEnter() === false, JSON.stringify(sentGMCP));

// K15. In flight, SETASIDE:true, then that line's Done with no
// SETASIDE:false: the line was handled before the drop, so the inferred
// spend is undone. With text in the box Enter works again; with an empty
// box the report goes at once.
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

// K16. No Done at all (a line refused at the queue cap): the ceiling undoes
// the inferred hold, and an empty box then reports.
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

// K17. A spend from O12 proper (a line sent while the set-aside holds) is
// never undone: not by the timer, nor by the earlier line's Done.
var seq17 = inFlight();
textInput.value = 'flee';
setaside(true);
playerSend('=2'); // a macro while the set-aside holds: it takes it
check('K17 the line sent while held clears the timer', liveTimers().length === 0, JSON.stringify(timers));
done(seq17);
fireTimers();
check('K17 the O12 hold survives the earlier line\'s Done and the ceiling', setAsideHoldsEnter() === true, 'released');
textmask(false);
setaside(false);

// K18. No line in flight: as before. Text in the box holds nothing and
// arms no timer.
freshSession();
timers = [];
textmask(true);
done(lines());
textInput.value = 'flee';
setaside(true);
check('K18 nothing in flight: Enter is not held and no timer is armed', setAsideHoldsEnter() === false && liveTimers().length === 0, JSON.stringify(timers));
textmask(false);
setaside(false);

// K19. The timer is cleared by SETASIDE:false, by the unmask, and by a
// closed socket (endSetAside, which onclose calls: K10).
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

// K20. A reconnect: the real head of socket.onopen (its counter resets, up
// to the room it centres on) runs after lines were sent and answered on the
// old socket. The new socket's first line, unanswered at SETASIDE:true, is
// in flight against the fresh counts: Enter is held, and its Done releases.
(0, eval)(extract('socket.onopen = function() {', '// A new connection centres on its first room')
    .replace('socket.onopen = function() {', 'function __onopenHead() {') + '}');
inFlight();
textInput.value = 'look';
enter();
done(lines()); // the old socket: three lines sent, all answered
check('K20 premise: the old socket answered its lines', lines() >= 2, String(lines()));
textmask(false);
__onopenHead();
textmask(true);
timers = [];
textInput.value = 'hunter2';
enter(); // the new socket's line 1, unanswered
textInput.value = 'flee';
setaside(true);
check('K20 after a reconnect a line in flight holds Enter', setAsideHoldsEnter() === true, 'not held: the old Done count hid the line');
done(1);
check('K20 the new socket\'s Done 1 releases it', setAsideHoldsEnter() === false && liveTimers().length === 0, JSON.stringify(timers));
textmask(false);
setaside(false);

// K21. Two lines in flight at SETASIDE:true: either may be the one the
// server sets aside, so the first one's Done does not release the hold;
// the second one's does.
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

// ---- Display: a queued tick renders under its own name, unwired ----
function fakeEl(tag) {
    return {
        tagName: tag, className: '', textContent: '', dataset: {}, children: [],
        get firstChild() { return this.children[0] || null; },
        appendChild: function (c) { this.children.push(c); return c; },
        removeChild: function (c) { this.children.splice(this.children.indexOf(c), 1); return c; },
        addEventListener: function () {}
    };
}
var autoList = fakeEl('div');
global.document = { getElementById: function (id) { return id === 'auto-list' ? autoList : null; }, createElement: fakeEl };
function rowText(row) { return row.children.map(function (c) { return c.textContent; }).join(' | '); }

// D1. With a trigger configured.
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

// D2. With no triggers configured, the queued tick still shows.
GMCPStructs.Char.Automation.triggers = [];
__renderAutomationReal();
var rows2 = autoList.children.filter(function (c) { return /auto-row/.test(c.className); });
var empty2 = autoList.children.filter(function (c) { return c.className === 'auto-empty'; });
check('D2 queued tick shows when no triggers are configured', rows2.length === 1 && empty2.length === 1, autoList.children.map(function (c) { return c.className; }).join(','));

// E. Logged out, Automation sends nothing and says why (#819). While logged
// in (automationReady), the helper stays out of the way.
var termLines = [];
global.term = { write: function (s) { termLines.push(s); }, writeln: function (s) { termLines.push(s + '\r\n'); } };
// The message goes out through the page's own gameLine, which also feeds the
// screen reader log (static/js/screenreader.js); a stand-in records that.
var srWrites = [];
global.screenReader = { write: function (t) { srWrites.push(t); } };
(0, eval)(extract('function gameLine(text) {', '// Called by the Char GMCP handler'));
// Ends at the next comment, not at a newline marker: a Windows checkout has
// \r\n line endings, which a '\n        }\n' marker never matches.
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
// Every way Automation sends asks the helper first.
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
