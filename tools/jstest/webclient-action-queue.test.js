// webclient-action-queue.test.js: queue ordering, front preemption, dedup,
// and wiring checks for static/js/actionqueue.js in webclient-pure.html.
//
// Run:  node tools/jstest/webclient-action-queue.test.js
'use strict';

var fs = require('fs');
var path = require('path');

var HTML = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'webclient-pure.html');
var html = fs.readFileSync(HTML, 'utf8');
var AQ = require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'actionqueue.js'));

var sent = [];
var round = 1;
var q = AQ.createActionQueue({
    sendTry: function (body) { sent.push({ pkg: 'Char.Action.Try', body: body }); },
    onChange: function () {},
});

var failures = 0, checks = 0;
function check(name, ok, detail) {
    checks++;
    if (ok) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  ' + detail);
}
function reset() {
    q.clearQueue();
    round++;
    q.onCommandsState({ mode: 'exploration', round: round });
    sent = [];
}
function names() { return q.getQueue().map(function (e) { return e.name; }); }
function reply(id, status) {
    var last = sent[sent.length - 1];
    q.onActionResult({ id: id, seq: last ? last.body.seq : 0, status: status });
}
function enqueue(id, name, mode, cmd) {
    q.enqueue({ triggerId: id, name: name, commands: cmd, front: mode !== 'back' });
}
function newRound() {
    round++;
    q.onCommandsState({ mode: 'exploration', round: round });
}

check('webclient-pure.html loads actionqueue.js', html.indexOf('/static/js/actionqueue.js') >= 0, 'missing script tag');
check('webclient-pure.html creates actionQueueCtrl', html.indexOf('ActionQueue.createActionQueue(') >= 0, 'missing createActionQueue');

// 1. A front entry arriving while a back entry is in flight is not lost.
reset();
enqueue(1, 'B', 'back', 'kick');
check('back entry is sent at once', sent.length === 1 && sent[0].body.id === 1, JSON.stringify(sent));
enqueue(2, 'F', 'front', 'bash');
check('front entry queues ahead of it', JSON.stringify(names()) === '["F","B"]', JSON.stringify(names()));
reply(1, 'fired');
check('the fired entry B leaves the queue, F stays', JSON.stringify(names()) === '["F"]', JSON.stringify(names()));
newRound();
check('next round sends F', sent.length === 2 && sent[1].body.id === 2 && sent[1].body.cmd === 'bash', JSON.stringify(sent));
reply(2, 'fired');
check('queue empties', names().length === 0, JSON.stringify(names()));

// 2. The same with a rejected in-flight entry.
reset();
enqueue(1, 'B', 'back', 'kick');
enqueue(2, 'F', 'front', 'bash');
reply(1, 'rejected');
check('rejected: F survives, B is gone', JSON.stringify(names()) === '["F"]', JSON.stringify(names()));

// 3. A deferred in-flight entry stays queued, behind the front entry.
reset();
enqueue(1, 'B', 'back', 'kick');
enqueue(2, 'F', 'front', 'bash');
reply(1, 'deferred');
check('deferred: both stay, front first', JSON.stringify(names()) === '["F","B"]', JSON.stringify(names()));
newRound();
check('deferred: next round sends F, not B', sent[sent.length - 1].body.id === 2, JSON.stringify(sent));

// 4. Back mode is unchanged: FIFO.
reset();
enqueue(1, 'B1', 'back', 'kick');
enqueue(3, 'B2', 'back', 'trip');
reply(1, 'fired');
check('back: B2 remains after B1 fires', JSON.stringify(names()) === '["B2"]', JSON.stringify(names()));

// A2. Front after front: both ahead of back, in arrival order.
reset();
enqueue(10, 'B', 'back', 'kick');
enqueue(11, 'F1', 'front', 'bash');
enqueue(12, 'F2', 'front', 'trip');
check('A2 front entries keep arrival order ahead of back', JSON.stringify(names()) === '["F1","F2","B"]', JSON.stringify(names()));

// A3. Front arriving while a FRONT entry is in flight.
reset();
enqueue(20, 'F1', 'front', 'bash');
enqueue(21, 'F2', 'front', 'trip');
reply(20, 'fired');
check('A3 F1 leaves, F2 stays', JSON.stringify(names()) === '["F2"]', JSON.stringify(names()));

if (failures > 0) {
    console.error(failures + ' of ' + checks + ' checks failed');
    process.exit(1);
}
console.log('all ' + checks + ' checks passed');
