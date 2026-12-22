// webclient-automation-pause.test.js: ticks and triggers queue while a menu
// or password prompt is open, release paced through Char.Action.Try after it
// closes, and never fire during login or after disconnect (#375, plan 3g-1 R21).
//
// Run:  node tools/jstest/webclient-automation-pause.test.js
'use strict';

var fs = require('fs');
var path = require('path');
var HTML = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'webclient-pure.html');
var html = fs.readFileSync(HTML, 'utf8');
var AQ = require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'actionqueue.js'));

var sentGMCP = [];
var intervals = [];
var menuOpen = false;
var passwordMasked = false;
var round = 10;
var clock = 10000;

var q = AQ.createActionQueue({
    sendTry: function (body) { sentGMCP.push({ pkg: 'Char.Action.Try', body: body }); },
    onChange: function () {},
    isHeld: function () { return menuOpen || passwordMasked; },
    now: function () { return clock; },
    setIntervalFn: function (fn) { intervals.push(fn); return intervals.length; },
    clearIntervalFn: function (id) { if (id >= 1 && id <= intervals.length) intervals[id - 1] = null; },
});

var failures = 0, checks = 0;
function check(name, ok, detail) {
    checks++;
    if (ok) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  ' + detail);
}
function setMenu(open) {
    var was = menuOpen;
    menuOpen = open;
    if (was && !open) q.drain();
}
function fireTicks() { intervals.forEach(function (fn) { if (fn) fn(); }); }
function newRound() { round++; q.onCommandsState({ mode: 'exploration', round: round }); }
function replyLast(status) {
    var last = sentGMCP[sentGMCP.length - 1];
    q.onActionResult({ id: last.body.id, seq: last.body.seq, status: status });
}
function later() { clock += 1500; return clock; }

// Login: nothing before the first Char.Automation.
q.onCommandsState({ mode: 'exploration', round: round });
q.runTriggers('You are hungry.', later());
check('no trigger fires before the session automation push', sentGMCP.length === 0, JSON.stringify(sentGMCP));

// After Char.Automation: ticks and triggers route through Char.Action.Try (R21).
q.syncAutomation({
    triggerWindowRounds: 20,
    ticks: [{ id: 5, enabled: true, intervalSec: 10, commands: 'score;look' }],
    triggers: [{ id: 1, enabled: true, pattern: 'You are hungry*', thenCmds: 'eat bread' }],
});
fireTicks();
check('ticks send first command via Char.Action.Try after automation push',
    sentGMCP.length === 1 && sentGMCP[0].body.cmd === 'score', JSON.stringify(sentGMCP));
replyLast('fired');
newRound();
check('tick second command sends next round',
    sentGMCP.length === 2 && sentGMCP[1].body.cmd === 'look', JSON.stringify(sentGMCP));
replyLast('fired');
sentGMCP = [];

// Menu open: ticks and triggers queue without sending.
setMenu(true);
newRound();
fireTicks();
q.runTriggers('You are hungry.', later());
check('nothing is sent while a menu is open', sentGMCP.length === 0, JSON.stringify(sentGMCP));
check('the tick and the trigger are queued', q.getQueue().length === 2, JSON.stringify(q.getQueue()));
fireTicks();
check('a tick queues once (dedup)', q.getQueue().length === 2, String(q.getQueue().length));

// Close menu: paced release through Char.Action.Try (fire-now trigger at front, tick behind).
setMenu(false);
check('first entry released on close', sentGMCP.length === 1 && sentGMCP[0].body.cmd === 'eat bread', JSON.stringify(sentGMCP));
replyLast('fired');
q.drain();
check('a second drain in the same round sends nothing more', sentGMCP.length === 1, JSON.stringify(sentGMCP));
newRound();
check('tick releases next round via Char.Action.Try', sentGMCP.length === 2 && sentGMCP[1].body.cmd === 'score', JSON.stringify(sentGMCP));
replyLast('fired');

// Password box masked: holds draining (plan 3c K31).
passwordMasked = true;
newRound();
check('nothing drains while password box is masked', sentGMCP.length === 2, JSON.stringify(sentGMCP));
passwordMasked = false;
q.drain();
check('drains once password box unmasks', sentGMCP.length === 3 && sentGMCP[2].body.cmd === 'look', JSON.stringify(sentGMCP));
replyLast('fired');

// Disconnect (reset): stops every tick timer, clears queue and readiness.
sentGMCP = [];
var liveTicks = intervals.filter(function (fn) { return fn; });
var capturedTick = liveTicks[liveTicks.length - 1];
check('a tick timer is running before disconnect', liveTicks.length >= 1, String(liveTicks.length));
q.reset();
check('disconnect clears every tick timer', intervals.every(function (fn) { return fn === null; }), JSON.stringify(intervals));
capturedTick();
q.runTriggers('You are hungry.', later());
check('nothing fires after disconnect', sentGMCP.length === 0 && q.getQueue().length === 0, JSON.stringify(sentGMCP));

// Source wiring check: socket.onclose calls stopAutomation().
var oncloseIdx = html.indexOf('socket.onclose = function(event) {');
var oncloseBody = html.slice(oncloseIdx, html.indexOf('\n            };', oncloseIdx));
check('socket.onclose calls stopAutomation()', oncloseBody.indexOf('stopAutomation();') >= 0, oncloseBody);

if (failures > 0) {
    console.error(failures + ' of ' + checks + ' checks failed');
    process.exit(1);
}
console.log('all ' + checks + ' checks passed');
