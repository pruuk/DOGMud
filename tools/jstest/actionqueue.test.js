"use strict";

const { describe, it } = require("node:test");
const assert = require("node:assert/strict");
const path = require("node:path");

const AQ = require(path.join(__dirname, "..", "..", "_datafiles", "html", "public", "static", "js", "actionqueue.js"));

function makeHarness(overrides = {}) {
    let clock = 10000;
    const sent = [];
    let held = false;
    let queueFull = false;
    let changes = 0;
    const timers = new Map();
    const intervals = new Map();
    let nextTimerId = 1;

    const q = AQ.createActionQueue({
        sendTry: (payload) => sent.push(payload),
        onChange: () => { changes++; },
        isHeld: () => held,
        isInputQueueFull: () => queueFull,
        now: () => clock,
        setTimer: (fn, ms) => { const id = nextTimerId++; timers.set(id, { fn, at: clock + ms }); return id; },
        clearTimer: (id) => { timers.delete(id); },
        setIntervalFn: (fn, ms) => { const id = nextTimerId++; intervals.set(id, { fn, ms }); return id; },
        clearIntervalFn: (id) => { intervals.delete(id); },
        ...overrides,
    });

    return {
        q,
        sent,
        timers,
        intervals,
        getChanges: () => changes,
        setHeld: (v) => { held = v; },
        setQueueFull: (v) => { queueFull = v; },
        advanceMs: (ms) => { clock += ms; },
        fireIntervals: () => { for (const { fn } of intervals.values()) fn(); },
        settle: (round = 100) => q.onCommandsState({ mode: "exploration", round }),
    };
}

describe("ActionQueue (plan 3g-1)", () => {
    it("routes fire-now (''), front, back, and ticks through one Char.Action.Try queue", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({
            triggerWindowRounds: 20,
            triggers: [
                { id: 1, name: "Back", pattern: "back", thenCmds: "say back", enabled: true, queueMode: "back" },
                { id: 2, name: "FireNow", pattern: "now", thenCmds: "say now", enabled: true, queueMode: "" },
            ],
            ticks: [
                { id: 5, name: "Keepup", commands: "look", intervalSec: 10, enabled: true },
            ],
        });

        // Hold draining while enqueueing so we can assert ordering.
        h.setHeld(true);
        h.q.runTriggers("back", 1000);
        h.q.runTriggers("now", 1000);
        h.fireIntervals();
        assert.deepEqual(
            h.q.getQueue().map((e) => e.triggerId),
            [2, 1, -5],
            "fire-now goes to front, back and tick go to back"
        );

        // Release hold -> only the head fires via Char.Action.Try.
        h.setHeld(false);
        h.q.drain();
        assert.equal(h.sent.length, 1);
        assert.equal(h.sent[0].cmd, "say now");
    });

    it("enforces client-side P22 guard: sourced triggers and empty patterns never fire on text", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({
            triggers: [
                { id: 1, name: "SourcedEmpty", pattern: "", source: "corpse", thenCmds: "look", enabled: true },
                { id: 2, name: "SourcedWithPattern", pattern: "hello", source: "condition-ended", thenCmds: "cast ward self", enabled: true },
                { id: 3, name: "EmptyPattern", pattern: "", thenCmds: "look", enabled: true },
            ],
        });
        h.q.runTriggers("hello world", 1000);
        assert.equal(h.q.getQueue().length, 0);
        assert.equal(h.sent.length, 0);
    });

    it("skips empty resolved commands without stamping cooldown or enqueueing", () => {
        let condResult = false;
        const h = makeHarness({ evalCondition: () => condResult });
        h.settle(10);
        h.q.syncAutomation({
            triggers: [
                { id: 1, name: "Cond", pattern: "hit", condition: { op: "eq" }, thenCmds: "cast ward self", elseCmds: "", enabled: true, queueMode: "back" },
            ],
        });
        // Condition false -> empty elseCmds -> must NOT stamp cooldown or enqueue.
        h.q.runTriggers("hit", 1000);
        assert.equal(h.sent.length, 0);
        assert.equal(h.q.getQueue().length, 0);

        // 50ms later condition becomes true -> must fire immediately (cooldown wasn't burned).
        condResult = true;
        h.q.runTriggers("hit", 1050);
        assert.equal(h.sent.length, 1);
        assert.equal(h.sent[0].cmd, "cast ward self");
    });

    it("deduplicates on (triggerId, ref) and runs semicolon chains one command per round with headRounds reset", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({ triggerWindowRounds: 4, triggers: [] });

        const trig = { id: 9, name: "Corpse", thenCmds: "look $1;assess $1", enabled: true, queueMode: "back" };
        assert.equal(h.q.enqueueEventTrigger(trig, "corpse!1", ["", "corpse!1"]), true);
        assert.equal(h.q.enqueueEventTrigger(trig, "corpse!1", ["", "corpse!1"]), false, "same (id, ref) dedups");
        assert.equal(h.q.enqueueEventTrigger(trig, "corpse!2", ["", "corpse!2"]), true, "different ref enqueues");

        assert.equal(h.sent.length, 1);
        assert.equal(h.sent[0].cmd, "look corpse!1");

        // Defer cmd 0 for 3 rounds (just under window 4), then fire -> headRounds must reset for cmd 1!
        for (let r = 11; r <= 13; r++) {
            h.q.onActionResult({ id: 9, seq: h.sent[h.sent.length - 1].seq, status: "deferred", reason: "busy" });
            h.q.onCommandsState({ mode: "exploration", round: r });
        }
        h.q.onActionResult({ id: 9, seq: h.sent[h.sent.length - 1].seq, status: "fired" });

        // Next round -> sends cmd 1 ("assess corpse!1") with fresh headRounds == 0.
        h.q.onCommandsState({ mode: "exploration", round: 14 });
        assert.equal(h.sent[h.sent.length - 1].cmd, "assess corpse!1");

        // Defer cmd 1 for 3 rounds -> still alive because headRounds reset on cmdIdx++!
        for (let r = 15; r <= 17; r++) {
            h.q.onActionResult({ id: 9, seq: h.sent[h.sent.length - 1].seq, status: "deferred", reason: "assess cooldown" });
            h.q.onCommandsState({ mode: "exploration", round: r });
        }
        assert.equal(h.q.getQueue().length, 2, "cmd 1 got its own full staleness window");
        h.q.onActionResult({ id: 9, seq: h.sent[h.sent.length - 1].seq, status: "fired" });

        // Next round -> corpse!2 begins.
        h.q.onCommandsState({ mode: "exploration", round: 18 });
        assert.equal(h.sent[h.sent.length - 1].cmd, "look corpse!2");
    });

    it("binds in-flight seq to exact entry so front preemption never corrupts queue", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({ triggers: [] });

        h.q.enqueue({ triggerId: 1, name: "Back", cmds: ["say back"], front: false });
        assert.equal(h.sent.length, 1);
        const seq1 = h.sent[0].seq;

        // While entry 1 is in flight, front entry 2 preempts index 0.
        h.q.enqueue({ triggerId: 2, name: "Front", cmds: ["say front"], front: true });
        assert.equal(h.q.getQueue()[0].triggerId, 2);

        // Result for seq1 arrives -> removes entry 1 (NOT entry 2!).
        h.q.onActionResult({ id: 1, seq: seq1, status: "fired" });
        assert.deepEqual(h.q.getQueue().map((e) => e.triggerId), [2]);

        // Next round drains entry 2.
        h.q.onCommandsState({ mode: "exploration", round: 11 });
        assert.equal(h.sent[1].cmd, "say front");
    });

    it("ignores mid-round Commands.State pushes and does not burn staleness or re-spam Try", () => {
        const h = makeHarness();
        h.settle(50);
        h.q.syncAutomation({ triggerWindowRounds: 3, triggers: [] });

        h.q.enqueue({ triggerId: 1, name: "Ward", cmds: ["cast ward self"], front: false });
        assert.equal(h.sent.length, 1);
        h.q.onActionResult({ id: 1, seq: h.sent[0].seq, status: "deferred", reason: "special-move cooldown" });

        // 5 mid-round vitals/combat pushes with the SAME round 50 must NOT re-send Try or drop entry!
        for (let i = 0; i < 5; i++) {
            h.q.onCommandsState({ mode: "combat", round: 50 });
        }
        assert.equal(h.sent.length, 1, "mid-round pushes must not re-send Try");
        assert.equal(h.q.getQueue().length, 1, "mid-round pushes must not expire entry");
    });

    it("pauses staleness on pauseStaleness and while asleep, and handles server restart round reset", () => {
        const h = makeHarness();
        h.settle(500);
        h.q.syncAutomation({ triggerWindowRounds: 2, triggers: [] });

        h.q.enqueue({ triggerId: 1, name: "Ward", cmds: ["cast ward self"], front: false });
        // Server defers with pauseStaleness (e.g. menu open / queue full) across 5 rounds -> must NEVER drop.
        for (let r = 501; r <= 505; r++) {
            h.q.onActionResult({ id: 1, seq: h.sent[h.sent.length - 1].seq, status: "deferred", reason: "menu open", pauseStaleness: true });
            h.q.onCommandsState({ mode: "exploration", round: r });
        }
        assert.equal(h.q.getQueue().length, 1);

        // Asleep via Commands.State: drain pauses without sending doomed Try calls.
        const sentBeforeSleep = h.sent.length;
        h.q.onActionResult({ id: 1, seq: h.sent[h.sent.length - 1].seq, status: "deferred", reason: "asleep", pauseStaleness: true });
        for (let r = 506; r <= 510; r++) {
            h.q.onCommandsState({ mode: "exploration", round: r, asleep: true });
        }
        assert.equal(h.sent.length, sentBeforeSleep, "must not send Try while asleep");
        assert.equal(h.q.getQueue().length, 1);

        // Server restart: round drops from 510 to 1 and wakes up -> drains cleanly without deadlock (BAR A-009).
        h.q.onCommandsState({ mode: "exploration", round: 1, asleep: false });
        assert.equal(h.sent.length, sentBeforeSleep + 1);
    });

    it("re-arms interrupted casts preserving full target, aliases, and semicolon chains without false re-arming non-casts", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({ triggerWindowRounds: 5, triggers: [] });

        // Non-cast command fires -> server sends no spell -> unrelated interrupt must NOT re-arm it.
        h.q.enqueue({ triggerId: 1, name: "Look", cmds: ["look"], front: false });
        h.q.onActionResult({ id: 1, seq: h.sent[0].seq, status: "fired" });
        h.q.onInterrupted({ spell: "ward" });
        assert.equal(h.q.getQueue().length, 0, "non-cast must never re-arm");

        // Aliased cast in a ; chain: "w;assess corpse!1" fires "w", server returns spell: "ward".
        h.q.onCommandsState({ mode: "combat", round: 11 });
        h.q.enqueue({ triggerId: 2, ref: "corpse!1", name: "WardAndAssess", cmds: ["w", "assess corpse!1"], front: false });
        const seqW = h.sent[h.sent.length - 1].seq;
        assert.equal(h.sent[h.sent.length - 1].cmd, "w");
        h.q.onActionResult({ id: 2, seq: seqW, status: "fired", spell: "ward" });
        assert.equal(h.q.getQueue().length, 1);
        assert.equal(h.q.getQueue()[0].cmdIdx, 1);

        // Interrupt arrives -> rewinds cmdIdx to 0 and promotes to front without dedup collision!
        h.q.onInterrupted({ spell: "ward" });
        assert.equal(h.q.getQueue().length, 1);
        assert.equal(h.q.getQueue()[0].cmdIdx, 0);
        assert.equal(h.q.getQueue()[0].front, true);

        // Next round re-sends exact alias "w" (preserving original command).
        h.q.onCommandsState({ mode: "combat", round: 12 });
        assert.equal(h.sent[h.sent.length - 1].cmd, "w");
    });

    it("drops rejected entries immediately (aborting ; chain) and drains next entry", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({ triggers: [] });

        h.setHeld(true);
        h.q.enqueue({ triggerId: 1, name: "Bad", cmds: ["cast bogus", "look"], front: false });
        h.q.enqueue({ triggerId: 2, name: "Good", cmds: ["say ok"], front: false });
        h.setHeld(false);
        h.q.drain();
        assert.equal(h.sent[0].cmd, "cast bogus");

        h.q.onActionResult({ id: 1, seq: h.sent[0].seq, status: "rejected", reason: "unknown spell" });
        assert.equal(h.sent.length, 2, "rejected entry does not burn the round; next entry drains immediately");
        assert.equal(h.sent[1].cmd, "say ok");
    });

    it("ignores late Char.Action.Result with stale seq after timeout and cleans up timers on destroy()", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({
            triggerWindowRounds: 5,
            triggers: [],
            ticks: [{ id: 1, name: "T", commands: "look", intervalSec: 5, enabled: true }],
        });
        assert.equal(h.intervals.size, 1);

        h.q.enqueue({ triggerId: 1, name: "Look", cmds: ["look"], front: false });
        const staleSeq = h.sent[0].seq;

        // Timeout after 5s -> retries with seq 2.
        h.advanceMs(5100);
        h.q.drain();
        assert.equal(h.sent.length, 2);
        assert.notEqual(h.sent[1].seq, staleSeq);

        // Late reply for staleSeq must be ignored.
        h.q.onActionResult({ id: 1, seq: staleSeq, status: "fired" });
        assert.equal(h.q.isInFlight(), true, "stale seq must not clear current inFlight");

        // destroy() tears down tick intervals and resets state.
        h.q.destroy();
        assert.equal(h.intervals.size, 0);
        assert.equal(h.q.getQueue().length, 0);
        assert.equal(h.q.isReady(), false);
    });
});

describe("ActionQueue CAR regressions (A-002 through A-006)", () => {
    it("prevents command injection when wildcard captures contain semicolons (CAR A-002)", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({
            triggers: [
                { id: 1, name: "Reply", pattern: "* tells you '*'", thenCmds: "reply $2", enabled: true, queueMode: "back" },
            ],
        });
        h.q.runTriggers("Attacker tells you 'hi;drop all;quit'", 1000);
        assert.equal(h.q.getQueue().length, 1);
        assert.deepEqual(h.q.getQueue()[0].cmds, ["reply hi;drop all;quit"],
            "semicolons inside $2 capture must NOT split into extra commands");
    });

    it("handles onInterrupted while next ; step is inFlight without clobbering or double-dispatching (CAR A-003)", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({ triggerWindowRounds: 5, triggers: [] });

        h.q.enqueue({ triggerId: 2, ref: "corpse!1", name: "Chain", cmds: ["w", "assess corpse!1"], front: false });
        h.q.onActionResult({ id: 2, seq: h.sent[0].seq, status: "fired", spell: "ward" });

        // Round 11: step 1 ("assess corpse!1") goes inFlight.
        h.q.onCommandsState({ mode: "combat", round: 11 });
        assert.equal(h.sent.length, 2);
        const seqStep1 = h.sent[1].seq;

        // Interrupt arrives while step 1 is inFlight -> rewinds cmdIdx to 0, marks inFlight superseded, does NOT double-dispatch.
        h.q.onInterrupted({ spell: "ward" });
        assert.equal(h.sent.length, 2, "must not double-dispatch in same round while old Try is in flight");
        assert.equal(h.q.getQueue().length, 1);
        assert.equal(h.q.getQueue()[0].cmdIdx, 0);

        // Old step 1 result arrives ("fired") -> superseded, so entry stays at cmdIdx 0 and is NOT removed!
        h.q.onActionResult({ id: 2, seq: seqStep1, status: "fired" });
        assert.equal(h.q.getQueue().length, 1);
        assert.equal(h.q.getQueue()[0].cmdIdx, 0);

        // Next round re-sends "w".
        h.q.onCommandsState({ mode: "combat", round: 12 });
        assert.equal(h.sent[2].cmd, "w");
    });

    it("does not arm login-settle timer on an empty idle queue, and settles via 2.5s timer when queued (CAR A-005)", () => {
        const h = makeHarness();
        h.q.drain();
        assert.equal(h.timers.size, 0, "empty idle queue must NOT arm settleTimer");
        assert.equal(h.q.isLoginSettled(), false);

        // Once an entry is enqueued before Commands.State, settleTimer arms and fires after 2.5s.
        h.q.enqueue({ triggerId: 1, name: "Ward", cmds: ["cast ward self"], front: false });
        assert.equal(h.sent.length, 0, "held until login settles");
        assert.equal(h.timers.size, 1);
        for (const { fn } of h.timers.values()) fn();
        assert.equal(h.q.isLoginSettled(), true);
        assert.equal(h.sent.length, 1);
    });

    it("enforces QUEUE_CAP, clears on mode===dead, and expires at headRounds>=triggerWindowRounds (CAR A-004)", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({ triggerWindowRounds: 2, triggers: [] });
        h.setHeld(true);
        for (let i = 1; i <= 12; i++) {
            h.q.enqueue({ triggerId: i, name: "T" + i, cmds: ["look"], front: false });
        }
        assert.equal(h.q.getQueue().length, AQ.QUEUE_CAP, "queue capped at QUEUE_CAP");

        // Death clears queue.
        h.q.onCommandsState({ mode: "dead", round: 11 });
        assert.equal(h.q.getQueue().length, 0);

        // Staleness expiry at triggerWindowRounds == 2.
        h.setHeld(false);
        h.q.onCommandsState({ mode: "exploration", round: 12 });
        h.q.enqueue({ triggerId: 99, name: "Slow", cmds: ["cast ward self"], front: false });
        h.q.onActionResult({ id: 99, seq: h.sent[h.sent.length - 1].seq, status: "deferred", reason: "cooldown" });
        assert.equal(h.q.getQueue().length, 1);
        h.q.onCommandsState({ mode: "exploration", round: 13 });
        h.q.onActionResult({ id: 99, seq: h.sent[h.sent.length - 1].seq, status: "deferred", reason: "cooldown" });
        assert.equal(h.q.getQueue().length, 0, "dropped after 2 deferred rounds");
    });

    it("uses single case-sensitive (.*?) wildcard compiler matching edge-of-line patterns (CAR A-006)", () => {
        const re = AQ.compileTriggerPattern("*You are hungry*");
        assert.ok(re.test("You are hungry"), "leading/trailing * matches 0 chars");
        assert.equal(re.test("you are hungry"), false, "case-sensitive match");
    });

    it("onCharEvent dispatches condition-ended by key, allows repeat expiry, and guards empty ref/key (plan 3g-2)", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({
            triggerWindowRounds: 20,
            triggers: [
                { id: 10, name: "Renew Ward", source: "condition-ended", key: "79", thenCmds: "cast ward", enabled: true },
                { id: 11, name: "Renew Other", source: "condition-ended", key: "80", thenCmds: "cast other", enabled: true },
                { id: 12, name: "Bad Empty Key", source: "condition-ended", key: "", thenCmds: "say bad", enabled: true },
                { id: 13, name: "Disabled", source: "condition-ended", key: "79", thenCmds: "say off", enabled: false },
            ],
        });

        // Empty / missing ref is ignored even with empty-key trigger present (A-006).
        h.q.onCharEvent({ kind: "condition-ended", ref: "", name: "Ward" });
        h.q.onCharEvent({ kind: "condition-ended", name: "Ward" });
        assert.equal(h.sent.length, 0);

        // Matching key "79" fires only trigger 10.
        h.q.onCharEvent({ kind: "condition-ended", ref: "79", name: "Ward" });
        assert.equal(h.sent.length, 1);
        assert.equal(h.sent[0].id, 10);
        assert.equal(h.sent[0].cmd, "cast ward");

        // Drain the first queued action.
        h.q.onActionResult({ id: 10, seq: h.sent[0].seq, status: "fired" });
        assert.equal(h.q.getQueue().length, 0);

        // Next round: same condition "79" expires again -> enqueues again (A-008).
        h.q.onCommandsState({ mode: "exploration", round: 11 });
        h.q.onCharEvent({ kind: "condition-ended", ref: "79", name: "Ward" });
        assert.equal(h.sent.length, 2);
        assert.equal(h.sent[1].id, 10);
        assert.equal(h.sent[1].cmd, "cast ward");
    });

    it("onCharEvent dispatches same-round corpses with distinct refs without dedup collision (plan 3g-2)", () => {
        const h = makeHarness();
        h.settle(10);
        h.q.syncAutomation({
            triggerWindowRounds: 20,
            triggers: [
                { id: 20, name: "Corpse", source: "corpse", thenCmds: "look $1;assess $1", enabled: true, queueMode: "back" },
            ],
        });

        h.setHeld(true);
        h.q.onCharEvent({ kind: "corpse", ref: "corpse!1", name: "Goblin" });
        h.q.onCharEvent({ kind: "corpse", ref: "corpse!2", name: "Goblin" });
        // Duplicate of corpse!1 while still queued is deduped.
        h.q.onCharEvent({ kind: "corpse", ref: "corpse!1", name: "Goblin" });

        const q = h.q.getQueue();
        assert.equal(q.length, 2);
        assert.deepEqual(q[0].cmds, ["look corpse!1", "assess corpse!1"]);
        assert.deepEqual(q[1].cmds, ["look corpse!2", "assess corpse!2"]);
    });
});
