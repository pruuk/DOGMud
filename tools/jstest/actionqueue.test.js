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
