(function (root, factory) {
    if (typeof module === "object" && module.exports) {
        module.exports = factory();
    } else {
        root.ActionQueue = factory();
    }
}(typeof self !== "undefined" ? self : this, function () {
    "use strict";

    var QUEUE_CAP = 10;
    var DEFAULT_TRIGGER_WINDOW_ROUNDS = 20;
    var TRIGGER_MIN_INTERVAL_MS = 1000;
    var ROUND_FALLBACK_MS = 6000;
    var INFLIGHT_TIMEOUT_MS = 5000;
    var LOGIN_SETTLE_MS = 2500;

    function substituteCaptures(cmd, caps) {
        caps = caps || [];
        return String(cmd || "").replace(/\$([0-9])/g, function (_, d) {
            return caps[parseInt(d, 10)] || "";
        });
    }

    function parseCommands(str) {
        var raw = String(str || "").split(";");
        var out = [];
        for (var i = 0; i < raw.length; i++) {
            var c = raw[i].trim();
            if (c) out.push(c);
        }
        return out;
    }

    // Split rawCmds on ';' FIRST, then substitute $0..$9 captures per command
    // so untrusted captures containing ';' can never inject extra commands (CAR A-002).
    function resolveTriggerCommands(rawCmds, caps) {
        var parts = parseCommands(rawCmds);
        var out = [];
        for (var i = 0; i < parts.length; i++) {
            var resolved = substituteCaptures(parts[i], caps).trim();
            if (resolved) out.push(resolved);
        }
        return out;
    }

    // Compile a "*"-wildcard pattern to a regex with capture groups.
    // Escape every regex metacharacter EXCEPT "*", then turn "*" into a
    // non-greedy capture group (0+ chars, case-sensitive — single source of truth, CAR A-006).
    function compileTriggerPattern(pattern) {
        if (!pattern) return null;
        var escaped = String(pattern)
            .replace(/[.+?^${}()|[\]\\]/g, "\\$&")
            .replace(/\*/g, "(.*?)");
        try {
            return new RegExp(escaped);
        } catch (e) {
            return null;
        }
    }

    function createActionQueue(opts) {
        opts = opts || {};
        var sendTry = opts.sendTry || function () {};
        var onChange = opts.onChange || function () {};
        var isHeld = opts.isHeld || function () { return false; };
        var isInputQueueFull = opts.isInputQueueFull || function () { return false; };
        var evalCondition = opts.evalCondition || function () { return true; };
        var now = opts.now || function () { return Date.now(); };
        var setTimer = opts.setTimer || function (fn, ms) { return setTimeout(fn, ms); };
        var clearTimer = opts.clearTimer || function (id) { clearTimeout(id); };
        var setIntervalFn = opts.setIntervalFn || function (fn, ms) { return setInterval(fn, ms); };
        var clearIntervalFn = opts.clearIntervalFn || function (id) { clearInterval(id); };

        var queue = [];
        var inFlight = null;          // { seq, entry, cmdIdx, sentAt, superseded }
        var nextSeq = 0;
        var firedThisRound = false;
        var firedAt = 0;
        var lastRound = null;
        var lastMode = "";
        var asleep = false;
        var loginSettled = false;
        var settleTimer = null;
        var automationReady = false;
        var triggerWindowRounds = DEFAULT_TRIGGER_WINDOW_ROUNDS;
        var triggers = [];
        var triggerLastFire = {};
        var rearm = null;             // { entry, triggerId, ref, name, spell, cmds, failedIdx, age }
        var tickTimers = {};
        var tickTimersSig = "";

        function removeEntry(entry) {
            var idx = queue.indexOf(entry);
            if (idx >= 0) queue.splice(idx, 1);
        }

        function findEntry(triggerId, ref) {
            for (var i = 0; i < queue.length; i++) {
                if (queue[i].triggerId === triggerId && queue[i].ref === ref) {
                    return queue[i];
                }
            }
            return null;
        }

        function clearTickTimers() {
            for (var id in tickTimers) {
                if (Object.prototype.hasOwnProperty.call(tickTimers, id)) {
                    clearIntervalFn(tickTimers[id]);
                }
            }
            tickTimers = {};
            tickTimersSig = "";
        }

        function syncTickTimers(ticks) {
            ticks = Array.isArray(ticks) ? ticks : [];
            var sig = ticks
                .filter(function (t) { return t.enabled && t.intervalSec >= 1; })
                .map(function (t) { return t.id + ":" + t.intervalSec + ":" + (t.commands || ""); })
                .join("|");
            if (sig === tickTimersSig) return;
            clearTickTimers();
            tickTimersSig = sig;
            ticks.forEach(function (t) {
                if (!t.enabled || !t.intervalSec || t.intervalSec < 1) return;
                var cmds = parseCommands(t.commands);
                if (!cmds.length) return;
                tickTimers[t.id] = setIntervalFn(function () {
                    if (!automationReady) return;
                    enqueue({
                        triggerId: -t.id,
                        ref: "",
                        name: "tick: " + (t.name || t.id),
                        cmds: cmds.slice(),
                        front: false,
                    });
                }, t.intervalSec * 1000);
            });
        }

        function syncAutomation(payload) {
            payload = payload || {};
            automationReady = true;
            if (typeof payload.triggerWindowRounds === "number" && payload.triggerWindowRounds > 0) {
                triggerWindowRounds = payload.triggerWindowRounds;
            } else {
                triggerWindowRounds = DEFAULT_TRIGGER_WINDOW_ROUNDS;
            }
            triggers = Array.isArray(payload.triggers) ? payload.triggers : [];
            syncTickTimers(payload.ticks);
            onChange();
        }

        function enqueue(spec) {
            if (!spec) return false;
            var cmds = Array.isArray(spec.cmds) ? spec.cmds.filter(Boolean) : parseCommands(spec.commands);
            if (!cmds.length) return false;
            var ref = spec.ref ? String(spec.ref) : "";
            if (findEntry(spec.triggerId, ref)) return false;
            if (queue.length >= QUEUE_CAP) return false;
            var entry = {
                triggerId: spec.triggerId,
                ref: ref,
                name: spec.name || "",
                cmds: cmds.slice(),
                cmdIdx: 0,
                front: !!spec.front,
                headRounds: 0,
                lastStaleRound: null,
            };
            if (entry.front) {
                var insertAt = 0;
                while (insertAt < queue.length && queue[insertAt].front) insertAt++;
                queue.splice(insertAt, 0, entry);
            } else {
                queue.push(entry);
            }
            onChange();
            drain();
            return true;
        }

        function runTriggers(line, nowMs) {
            if (!automationReady || !triggers.length) return;
            var ts = typeof nowMs === "number" ? nowMs : now();
            for (var i = 0; i < triggers.length; i++) {
                var t = triggers[i];
                // P22: sourced triggers never fire on text, and empty patterns never match.
                if (!t.enabled || t.source || !t.pattern) continue;
                var re = compileTriggerPattern(t.pattern);
                if (!re) continue;
                var m = re.exec(line);
                if (!m) continue;
                var ok = evalCondition(t.condition, m);
                var cmds = resolveTriggerCommands(ok ? t.thenCmds : t.elseCmds, m);
                // Do not stamp cooldown or enqueue when resolved commands are empty.
                if (!cmds.length) continue;
                if (triggerLastFire[t.id] && (ts - triggerLastFire[t.id]) < TRIGGER_MIN_INTERVAL_MS) continue;
                triggerLastFire[t.id] = ts;
                enqueue({
                    triggerId: t.id,
                    ref: "",
                    name: t.name,
                    cmds: cmds,
                    front: t.queueMode !== "back",
                });
            }
        }

        function enqueueEventTrigger(t, ref, caps) {
            if (!automationReady || !t || !t.enabled) return false;
            var ok = evalCondition(t.condition, caps || []);
            var cmds = resolveTriggerCommands(ok ? t.thenCmds : t.elseCmds, caps || []);
            if (!cmds.length) return false;
            return enqueue({
                triggerId: t.id,
                ref: ref || "",
                name: t.name,
                cmds: cmds,
                front: t.queueMode !== "back",
            });
        }

        function onCharEvent(ev) {
            if (!automationReady || !ev || !ev.kind) return;
            var ref = (ev.ref !== undefined && ev.ref !== null) ? String(ev.ref) : "";
            if (!ref) return;
            var name = (ev.name !== undefined && ev.name !== null) ? String(ev.name) : "";
            for (var i = 0; i < triggers.length; i++) {
                var t = triggers[i];
                if (!t.enabled || t.source !== ev.kind) continue;
                if (ev.kind === "condition-ended") {
                    if (!t.key || String(t.key) !== ref) continue;
                }
                enqueueEventTrigger(t, ref, ["", ref, name]);
            }
        }

        function testFireTrigger(t) {
            if (!t) return false;
            var ok = evalCondition(t.condition, []);
            var cmds = resolveTriggerCommands(ok ? t.thenCmds : t.elseCmds, []);
            if (!cmds.length) return false;
            return enqueue({
                triggerId: t.id,
                ref: "",
                name: t.name,
                cmds: cmds,
                front: true,
            });
        }

        function drain() {
            // Do not arm the login-settle timer on an empty idle queue (CAR A-005).
            if (!queue.length) return;
            if (!loginSettled) {
                if (!settleTimer) {
                    settleTimer = setTimer(function () {
                        loginSettled = true;
                        settleTimer = null;
                        drain();
                    }, LOGIN_SETTLE_MS);
                }
                return;
            }
            if (isHeld() || asleep || isInputQueueFull()) return;
            if (firedThisRound && (now() - firedAt) < ROUND_FALLBACK_MS) return;

            if (inFlight) {
                if ((now() - inFlight.sentAt) < INFLIGHT_TIMEOUT_MS) return;
                var timedOut = inFlight;
                inFlight = null;
                if (!timedOut.superseded) {
                    timedOut.entry.headRounds++;
                    if (timedOut.entry.headRounds >= triggerWindowRounds) {
                        removeEntry(timedOut.entry);
                    }
                }
                onChange();
            }

            if (!queue.length) return;
            var entry = queue[0];
            var cmd = entry.cmds[entry.cmdIdx];
            if (!cmd) {
                removeEntry(entry);
                onChange();
                drain();
                return;
            }
            var seq = ++nextSeq;
            inFlight = { seq: seq, entry: entry, cmdIdx: entry.cmdIdx, sentAt: now(), superseded: false };
            sendTry({ id: entry.triggerId, seq: seq, cmd: cmd });
        }

        function onActionResult(r) {
            r = r || {};
            if (!inFlight) return;
            if (r.seq !== undefined && r.seq !== null && r.seq !== 0) {
                if (r.seq !== inFlight.seq) return;
            } else if (r.id !== inFlight.entry.triggerId) {
                return;
            }
            var entry = inFlight.entry;
            var cmdIdx = inFlight.cmdIdx;
            var superseded = inFlight.superseded;
            inFlight = null;

            // If onInterrupted rewound this entry while its next step was in flight,
            // preserve round pacing without mutating or removing the rewound entry (CAR A-003).
            if (superseded) {
                if (r.status === "fired" || r.status !== "rejected") {
                    firedThisRound = true;
                    firedAt = now();
                } else {
                    drain();
                }
                onChange();
                return;
            }

            if (r.status === "fired") {
                firedThisRound = true;
                firedAt = now();
                if (r.spell) {
                    rearm = {
                        entry: entry,
                        triggerId: entry.triggerId,
                        ref: entry.ref,
                        name: entry.name,
                        spell: String(r.spell),
                        cmds: entry.cmds.slice(),
                        failedIdx: cmdIdx,
                        age: 0,
                    };
                }
                entry.cmdIdx = cmdIdx + 1;
                entry.headRounds = 0;
                entry.lastStaleRound = null;
                if (entry.cmdIdx >= entry.cmds.length) {
                    removeEntry(entry);
                }
                onChange();
                drain();
            } else if (r.status === "rejected") {
                removeEntry(entry);
                onChange();
                drain();
            } else {
                // "deferred": consume this round's slot; advance staleness at most once per distinct round
                // unless server flagged pauseStaleness (menu open, asleep, queue full).
                firedThisRound = true;
                firedAt = now();
                if (!r.pauseStaleness && (lastRound === null || entry.lastStaleRound !== lastRound)) {
                    entry.headRounds++;
                    entry.lastStaleRound = lastRound;
                    if (entry.headRounds >= triggerWindowRounds) {
                        removeEntry(entry);
                    }
                }
                onChange();
            }
        }

        function onCommandsState(state) {
            state = state || {};
            loginSettled = true;
            if (settleTimer) {
                clearTimer(settleTimer);
                settleTimer = null;
            }
            var wasAsleep = asleep;
            asleep = state.asleep === true;

            var mode = state.mode || "";
            if (mode === "dead" && lastMode !== "dead") {
                clearQueue();
            }
            lastMode = mode;

            if (typeof state.round === "number") {
                if (lastRound === null || state.round < lastRound) {
                    // Initial push or server restart counter reset: unblock pacing without burning staleness.
                    lastRound = state.round;
                    firedThisRound = false;
                } else if (state.round > lastRound) {
                    // Genuine new server round.
                    lastRound = state.round;
                    firedThisRound = false;
                    if (rearm) {
                        rearm.age++;
                        if (rearm.age >= triggerWindowRounds) {
                            rearm = null;
                        }
                    }
                }
                // state.round === lastRound: mid-round push (vitals/combat change) -> do NOT reset pacing or burn staleness.
            } else if (wasAsleep && !asleep) {
                firedThisRound = false;
            }
            drain();
        }

        function onInterrupted(inp) {
            inp = inp || {};
            if (!rearm || !inp.spell) return;
            if (String(inp.spell).toLowerCase() !== String(rearm.spell).toLowerCase()) return;
            if (rearm.age >= triggerWindowRounds) {
                rearm = null;
                return;
            }
            // Match by object identity (never findEntry) so sibling trigger invocations are never clobbered (CAR A-003).
            if (rearm.entry && queue.indexOf(rearm.entry) >= 0) {
                var existing = rearm.entry;
                if (inFlight && inFlight.entry === existing) {
                    inFlight.superseded = true;
                }
                removeEntry(existing);
                existing.cmdIdx = rearm.failedIdx;
                existing.headRounds = 0;
                existing.lastStaleRound = null;
                existing.front = true;
                queue.unshift(existing);
            } else {
                queue.unshift({
                    triggerId: rearm.triggerId,
                    ref: rearm.ref,
                    name: rearm.name,
                    cmds: rearm.cmds.slice(rearm.failedIdx),
                    cmdIdx: 0,
                    front: true,
                    headRounds: 0,
                    lastStaleRound: null,
                });
            }
            rearm = null;
            onChange();
            drain();
        }

        function clearQueue() {
            queue = [];
            inFlight = null;
            firedThisRound = false;
            rearm = null;
            onChange();
        }

        function reset() {
            clearTickTimers();
            if (settleTimer) {
                clearTimer(settleTimer);
                settleTimer = null;
            }
            queue = [];
            inFlight = null;
            firedThisRound = false;
            firedAt = 0;
            lastRound = null;
            lastMode = "";
            asleep = false;
            loginSettled = false;
            automationReady = false;
            triggers = [];
            triggerLastFire = {};
            rearm = null;
            onChange();
        }

        return {
            syncAutomation: syncAutomation,
            enqueue: enqueue,
            runTriggers: runTriggers,
            enqueueEventTrigger: enqueueEventTrigger,
            onCharEvent: onCharEvent,
            testFireTrigger: testFireTrigger,
            drain: drain,
            onActionResult: onActionResult,
            onCommandsState: onCommandsState,
            onInterrupted: onInterrupted,
            clearQueue: clearQueue,
            reset: reset,
            destroy: reset,
            getQueue: function () { return queue; },
            isInFlight: function () { return inFlight !== null; },
            isReady: function () { return automationReady; },
            isLoginSettled: function () { return loginSettled; },
            getTriggerWindowRounds: function () { return triggerWindowRounds; },
        };
    }

    return {
        createActionQueue: createActionQueue,
        compileTriggerPattern: compileTriggerPattern,
        substituteCaptures: substituteCaptures,
        parseCommands: parseCommands,
        resolveTriggerCommands: resolveTriggerCommands,
        DEFAULT_TRIGGER_WINDOW_ROUNDS: DEFAULT_TRIGGER_WINDOW_ROUNDS,
        QUEUE_CAP: QUEUE_CAP,
        LOGIN_SETTLE_MS: LOGIN_SETTLE_MS,
    };
}));
