'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const ROOT = path.join(__dirname, '..', '..');
const PAGE = fs.readFileSync(path.join(ROOT, '_datafiles', 'html', 'public', 'webclient-pure.html'), 'utf8');
const CSS = fs.readFileSync(path.join(ROOT, '_datafiles', 'html', 'public', 'static', 'css', 'dashboard.css'), 'utf8');

function extractFunc(src, sig) {
    const idx = src.indexOf(sig);
    if (idx < 0) throw new Error('function not found: ' + sig);
    const start = src.indexOf('{', idx);
    let depth = 0;
    for (let i = start; i < src.length; i++) {
        if (src[i] === '{') depth++;
        else if (src[i] === '}') {
            depth--;
            if (depth === 0) return src.slice(idx, i + 1);
        }
    }
    throw new Error('unbalanced braces for: ' + sig);
}

function makeEl(tag, doc) {
    const el = {
        tagName: tag.toUpperCase(),
        id: '',
        type: '',
        className: '',
        textContent: '',
        title: '',
        hidden: false,
        disabled: false,
        tabIndex: tag.toLowerCase() === 'button' ? 0 : -1,
        dataset: {},
        attrs: {},
        style: {},
        children: [],
        parentNode: null,
        listeners: {},
        offsetWidth: 180,
        offsetHeight: 160,
        get isConnected() {
            let cur = this;
            while (cur) {
                if (cur === doc.body) return true;
                cur = cur.parentNode;
            }
            return false;
        },
        get firstChild() { return this.children[0] || null; },
        get classList() {
            const self = this;
            return {
                contains(c) { return self.className.split(/\s+/).includes(c); },
                add(c) { if (!this.contains(c)) self.className = (self.className + ' ' + c).trim(); },
                remove(c) { self.className = self.className.split(/\s+/).filter(x => x && x !== c).join(' '); },
                toggle(c, on) { if (on) this.add(c); else this.remove(c); }
            };
        },
        setAttribute(k, v) {
            this.attrs[k] = String(v);
            if (k === 'id') this.id = String(v);
            if (k === 'class') this.className = String(v);
            if (k === 'tabindex') this.tabIndex = Number(v);
        },
        getAttribute(k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; },
        removeAttribute(k) { delete this.attrs[k]; },
        appendChild(child) {
            if (child.parentNode) child.parentNode.removeChild(child);
            child.parentNode = this;
            this.children.push(child);
            return child;
        },
        removeChild(child) {
            const idx = this.children.indexOf(child);
            if (idx >= 0) this.children.splice(idx, 1);
            if (child.parentNode === this) child.parentNode = null;
            return child;
        },
        contains(other) {
            let cur = other;
            while (cur) {
                if (cur === this) return true;
                cur = cur.parentNode;
            }
            return false;
        },
        addEventListener(type, fn) { (this.listeners[type] = this.listeners[type] || []).push(fn); },
        dispatchEvent(type, ev) {
            for (const fn of (this.listeners[type] || []).slice()) fn(ev);
        },
        getBoundingClientRect() { return { left: 40, top: 80, right: 240, bottom: 128, width: 200, height: 48 }; },
        querySelectorAll(sel) {
            const out = [];
            const walk = (n) => {
                for (const c of n.children) {
                    if (matches(c, sel)) out.push(c);
                    walk(c);
                }
            };
            walk(this);
            return out;
        },
        querySelector(sel) { return this.querySelectorAll(sel)[0] || null; },
        closest(sel) {
            for (let cur = this; cur; cur = cur.parentNode) {
                if (cur.tagName && matches(cur, sel)) return cur;
            }
            return null;
        },
        focus() { doc.activeElement = this; }
    };
    return el;
}

function matches(el, sel) {
    return sel.split(',').some(part => {
        part = part.trim();
        const m = part.match(/^([a-z]*)?(#([a-z0-9_-]+))?((?:\.[a-z0-9_-]+)*)((?:\[[a-z0-9_-]+(?:="[^"]*")?\])*)$/i);
        if (!m) return false;
        const tag = m[1];
        const id = m[3];
        const classes = m[4] ? m[4].split('.').filter(Boolean) : [];
        const attrStr = m[5] || '';
        if (tag && el.tagName !== tag.toUpperCase()) return false;
        if (id && el.id !== id) return false;
        const elClasses = el.className.split(/\s+/).filter(Boolean);
        for (const c of classes) if (!elClasses.includes(c)) return false;
        const reAttr = /\[([a-z0-9_-]+)(?:="([^"]*)")?\]/gi;
        let am;
        while ((am = reAttr.exec(attrStr))) {
            const attrName = am[1];
            let val = el.getAttribute(attrName);
            if (val === null && attrName.startsWith('data-')) {
                const camel = attrName.slice(5).replace(/-([a-z])/g, (_, ch) => ch.toUpperCase());
                if (el.dataset && el.dataset[camel] !== undefined) val = String(el.dataset[camel]);
            }
            if (val === null) return false;
            if (am[2] !== undefined && val !== am[2]) return false;
        }
        return true;
    });
}

test('Stage 1 static markup & CSS guards: #730 ON/OFF switch, mode toggle, tokens, queue-full scoping', () => {
    assert.match(PAGE, /<button type="button" id="auto-mode-btn" class="auto-mode-btn"/, '#auto-mode-btn must be a semantic button');
    assert.doesNotMatch(PAGE, /id="auto-mode-btn"[^>]*aria-pressed/, '#auto-mode-btn must omit aria-pressed (BAR A-005)');
    assert.match(PAGE, /<button type="button" class="auto-add"/, '+ New must be a semantic button');

    // #730: no tiny 28x13 .auto-tog switch left anywhere.
    assert.doesNotMatch(CSS, /\.auto-tog\s*\{[^}]*height:\s*13px;/, 'legacy 13px .auto-tog switch must be replaced (#730)');
    assert.match(CSS, /\.auto-tog\s*\{[^}]*min-height:\s*28px;/, 'desktop .auto-tog must be >= 28px (#730)');
    assert.match(CSS, /@media \(pointer: coarse\)\s*\{[\s\S]*?\.auto-tog\s*\{[^}]*min-width:\s*52px;[^}]*min-height:\s*48px;/, 'coarse .auto-tog must be 52x48px');

    // Explicit button resets / focus-visible / typography tokens on all Automation buttons.
    for (const cls of ['.auto-tog', '.auto-row-body', '.auto-chip', '.auto-add', '.auto-mode-btn', '.auto-empty-adv', '.auto-qclear']) {
        assert.ok(CSS.includes(cls + ':focus-visible'), cls + ':focus-visible required');
    }

    // Full-queue dimming targets .auto-row .auto-row-body (not parent .auto-row opacity) and resets on touch-only.
    assert.match(CSS, /body\.input-queue-full \.auto-row \.auto-row-body/, 'queue-full dimming must target .auto-row .auto-row-body');
    assert.doesNotMatch(CSS, /body\.input-queue-full \.auto-row\s*,/, 'must not dim parent .auto-row (would dim sibling .auto-tog)');
    assert.match(CSS, /@media \(hover: none\) and \(pointer: coarse\)\s*\{[\s\S]*?body\.input-queue-full \.auto-row \.auto-row-body\s*\{[^}]*opacity:\s*1;/, 'touch-only .auto-row-body stays visually active when queue is full');

    // No standalone .auto-ctx CSS rules; [hidden] overrides display:flex; Light-mode OFF contrast; no orphaned ::after.
    assert.doesNotMatch(CSS, /(^|\n)\s*\.auto-ctx\s*\{/, 'no standalone .auto-ctx CSS rules');
    assert.match(CSS, /\.subtabs\[hidden\],\s*\.auto-addbar\[hidden\]\s*\{\s*display:\s*none;\s*\}/, '[hidden] must override display:flex (CAR A-001)');
    assert.match(CSS, /:root\[data-theme="light"\]\[data-client\] \.auto-tog:not\(\.on\)/, 'Light mode OFF .auto-tog must restore light-on-dark text token (CAR A-007)');
    assert.doesNotMatch(CSS, /\.auto-tog(?:\.on)?::after/, 'orphaned .auto-tog::after rules must be deleted (CAR A-003)');
    assert.match(CSS, /\.auto-row-simple \.auto-row-body \.name,\s*\.auto-row-simple \.auto-row-body \.sum\s*\{[^}]*flex:\s*0 0 auto;/, 'simple two-line .sum must not collapse under flex: 1 1 0 in column flex');
    assert.doesNotMatch(PAGE, /enableTog\.className = "auto-tog"[\s\S]{0,60}document\.createElement\("span"\)/, 'modal editors must not use blank span .auto-tog');
});

test('Stage 1 runtime renderAutomation: simple Button-forward vs advanced Tabs, queued ticks, and empty state', () => {
    const doc = {
        body: null,
        activeElement: null,
        createElement(t) { return makeEl(t, this); },
        getElementById(id) { return this.body.querySelector('#' + id); },
        querySelector(sel) { return this.body.querySelector(sel); }
    };
    doc.body = makeEl('body', doc);

    const modeBtn = makeEl('button', doc); modeBtn.setAttribute('id', 'auto-mode-btn'); modeBtn.className = 'auto-mode-btn';
    const tabsBar = makeEl('div', doc); tabsBar.className = 'auto-tabs subtabs';
    const addBar = makeEl('div', doc); addBar.className = 'auto-addbar';
    const list = makeEl('div', doc); list.setAttribute('id', 'auto-list'); list.className = 'auto-list';
    doc.body.appendChild(modeBtn);
    doc.body.appendChild(tabsBar);
    doc.body.appendChild(addBar);
    doc.body.appendChild(list);

    let liveQueue = [{ triggerId: -5, name: 'tick: 5', cmds: ['look'], cmdIdx: 0 }, { triggerId: 10, name: 'Shield', cmds: ['cast shield'], cmdIdx: 0 }];
    const GMCPStructs = {
        Char: {
            Automation: {
                macros: [{ key: '=1', commands: 'cast heal' }],
                aliases: [{ name: 'war', command: 'warcry' }],
                ticks: [{ id: 1, name: 'Lantern', commands: 'light lantern', intervalSec: 60, enabled: true }],
                triggers: [{ id: 10, name: 'Shield', pattern: '', source: 'condition-ended', key: '5', thenCmds: 'cast shield', enabled: true }]
            }
        }
    };

    const renderSrc = extractFunc(PAGE, 'function renderAutomation()');
    const env = new Function(
        'document', 'window', 'GMCPStructs', 'actionQueueCtrl', 'clearActionQueue',
        'var automationReady = true;\n' +
        'var autoActiveTab = "triggers";\n' +
        'var autoViewMode = "simple";\n' +
        renderSrc + '\n' +
        'return { renderAutomation, setMode(m){ autoViewMode = m; }, getMode(){ return autoViewMode; }, setTab(t){ autoActiveTab = t; } };'
    )(doc, { matchMedia: () => ({ matches: true }) }, GMCPStructs, { getQueue: () => liveQueue, isInFlight: () => false }, () => { liveQueue = []; });

    // Simple mode: hides tabs/addbar, renders queue bar, passive queued tick, Quick Actions chips, and 2A rows (each once).
    env.renderAutomation();
    assert.equal(tabsBar.hidden, true);
    assert.equal(addBar.hidden, true);
    assert.equal(modeBtn.textContent, 'Advanced');
    assert.equal(modeBtn.getAttribute('aria-pressed'), null);

    const chips = list.querySelectorAll('button.auto-chip');
    assert.equal(chips.length, 2, 'simple mode renders macro + alias chips as semantic buttons');
    const interactiveRows = list.querySelectorAll('.auto-row[data-auto-type]');
    assert.equal(interactiveRows.length, 2, 'simple mode renders each trigger and tick once (no duplicate queued row)');
    const passiveRows = list.children.filter(c => c.classList.contains('auto-row') && !c.dataset.autoType);
    assert.equal(passiveRows.length, 1, 'simple mode renders unwired queued tick (triggerId < 0) via passive row');

    const togBtns = list.querySelectorAll('button.auto-tog');
    assert.equal(togBtns.length, 2);
    assert.equal(togBtns[0].getAttribute('role'), 'switch');
    assert.equal(togBtns[0].getAttribute('aria-checked'), 'true');
    assert.equal(togBtns[0].getAttribute('aria-label'), 'Shield');
    assert.equal(togBtns[0].children[0].textContent, 'ON');
    assert.equal(togBtns[0].children[0].getAttribute('aria-hidden'), 'true');

    // Empty saved lists in simple mode STILL render .auto-empty-adv even when liveQueue is non-empty (BAR A-004).
    GMCPStructs.Char.Automation = { macros: [], aliases: [], ticks: [], triggers: [] };
    env.renderAutomation();
    const emptyBtn = list.querySelector('button.auto-empty-adv');
    assert.ok(emptyBtn, 'empty simple mode must show Open Advanced button even when liveQueue is non-empty');
    emptyBtn.dispatchEvent('click', { preventDefault() {} });
    assert.equal(env.getMode(), 'advanced');
    assert.equal(tabsBar.hidden, false);
    assert.equal(addBar.hidden, false);
    assert.equal(modeBtn.textContent, '‹ Buttons');
});

function extractCtxMenu(src) {
    const marker = 'window.CtxMenu = (function()';
    const idx = src.indexOf(marker);
    if (idx < 0) throw new Error('CtxMenu not found');
    const start = src.indexOf('{', idx);
    let depth = 0;
    for (let i = start; i < src.length; i++) {
        if (src[i] === '{') depth++;
        else if (src[i] === '}') {
            depth--;
            if (depth === 0) {
                const semi = src.indexOf(';', i);
                return src.slice(idx, semi >= 0 ? semi + 1 : i + 1);
            }
        }
    }
    throw new Error('unbalanced CtxMenu');
}

function extractBetween(src, startMarker, endMarker) {
    const s = src.indexOf(startMarker);
    const e = src.indexOf(endMarker, s);
    if (s < 0 || e < 0) throw new Error('markers not found: ' + startMarker + ' .. ' + endMarker);
    return src.slice(s, e);
}

test('Stage 2 runtime: unified helpers, hybrid routing, auto-ctx CtxMenu, armed Remove, live sync, and reset', () => {
    let fakeNow = 1000;
    let nextTimerId = 1;
    const timers = [];
    let clearCount = 0;
    const fakeSetTimeout = (fn, ms) => { const id = nextTimerId++; timers.push({ id, fn, due: fakeNow + (Number(ms) || 0), cleared: false, fired: false }); return id; };
    const fakeClearTimeout = (id) => { const t = timers.find(x => x.id === id); if (t && !t.cleared && !t.fired) { t.cleared = true; clearCount++; } };
    const advanceTimers = (ms) => {
        fakeNow += ms;
        while (true) {
            const ready = timers.filter(t => !t.cleared && !t.fired && t.due <= fakeNow);
            if (!ready.length) break;
            ready.sort((a, b) => a.due - b.due || a.id - b.id);
            ready[0].fired = true;
            ready[0].fn();
        }
    };

    const docListeners = {};
    const doc = {
        body: null,
        activeElement: null,
        documentElement: { clientWidth: 800, clientHeight: 600 },
        createElement(t) { return makeEl(t, this); },
        getElementById(id) { return this.body.querySelector('#' + id); },
        querySelector(sel) { return this.body.querySelector(sel); },
        querySelectorAll(sel) { return this.body.querySelectorAll(sel); },
        addEventListener(ev, fn) { (docListeners[ev] = docListeners[ev] || []).push(fn); },
        removeEventListener(ev, fn) { docListeners[ev] = (docListeners[ev] || []).filter(f => f !== fn); }
    };
    doc.body = makeEl('body', doc);

    const modeBtn = makeEl('button', doc); modeBtn.setAttribute('id', 'auto-mode-btn'); modeBtn.className = 'auto-mode-btn';
    const tabsBar = makeEl('div', doc); tabsBar.className = 'auto-tabs subtabs';
    const addBar = makeEl('div', doc); addBar.className = 'auto-addbar';
    const list = makeEl('div', doc); list.setAttribute('id', 'auto-list'); list.className = 'auto-list';
    doc.body.appendChild(modeBtn);
    doc.body.appendChild(tabsBar);
    doc.body.appendChild(addBar);
    doc.body.appendChild(list);

    let coarse = false;
    let touchOnly = false;
    let longPressCb = null;
    const win = {
        innerWidth: 800,
        innerHeight: 600,
        addEventListener() {},
        removeEventListener() {},
        matchMedia: (q) => ({
            matches: (q === '(pointer: coarse)' && coarse) || (q === '(hover: none) and (pointer: coarse)' && touchOnly)
        }),
        LongPress: {
            attach(_doc, sel, cb) {
                if (sel === '.auto-chip[data-auto-type], .auto-row-body') longPressCb = cb;
            }
        }
    };

    const sentGMCP = [];
    const sentPlayer = [];
    const testFired = [];
    const edited = [];
    const duplicated = [];
    const removed = [];
    const toggledTrigs = [];
    let clearedQueue = 0;
    let liveQueue = [{ triggerId: -5, name: 'tick: 5', cmds: ['look'], cmdIdx: 0 }];

    win.autoEditRow = (t, k, c) => edited.push({ t, k, c });
    win.autoDuplicateRow = (t, k, c) => duplicated.push({ t, k, c });
    win.autoRemoveRow = (t, k) => removed.push({ t, k });
    win.AutomationBridge = { toggleTriggerEnabled: (id) => toggledTrigs.push(id) };

    const GMCPStructs = {
        Char: {
            Automation: {
                macros: [{ key: '=1', commands: 'cast heal' }],
                aliases: [{ name: 'war', command: 'warcry' }],
                ticks: [{ id: 7, name: '', commands: 'light lantern', intervalSec: 45, enabled: true }],
                triggers: [
                    { id: 10, name: 'Shield Renew', pattern: '', source: 'condition-ended', key: '5', thenCmds: 'cast shield', enabled: true },
                    { id: 11, name: 'Capture Trig', pattern: '', source: 'room-enter', key: '', thenCmds: 'look $1', enabled: true }
                ]
            }
        }
    };

    let needsLogin = false;
    let inGameState = true;
    let inputQueueFullState = false;
    let menuOpenState = false;

    const listClickSrc = extractBetween(PAGE, '// Shared automation mutation & fire helpers', '// Mode switching (Button-forward <-> Advanced)');
    const autoCtxSrc = extractBetween(PAGE, 'var openAutoMenuFromEl = null;', '// ── End automation context menu');

    const sandbox = new Function(
        'window', 'document', 'LongPress', 'setTimeout', 'clearTimeout',
        'GMCPStructs', 'actionQueueCtrl', 'clearActionQueue', 'SendGMCP', 'playerSend',
        'automationNeedsLogin', 'getInGame', 'getQueueFull', 'getMenuOpen',
        'var automationReady = true;\n' +
        'var autoActiveTab = "triggers";\n' +
        'var autoViewMode = "simple";\n' +
        'var textInput = { type: "text" };\n' +
        'var setAsideHeld = false;\n' +
        'Object.defineProperty(globalThis, "__stage4e_noop", { value: 1, configurable: true });\n' +
        'var inGame, inputQueueFull, menuOpen;\n' +
        'function syncFlags(){ inGame = getInGame(); inputQueueFull = getQueueFull(); menuOpen = getMenuOpen(); }\n' +
        'syncFlags();\n' +
        extractCtxMenu(PAGE) + '\n' +
        extractFunc(PAGE, 'function isTouchActivation(') + '\n' +
        extractFunc(PAGE, 'function canSendLiveConditionCommand(') + '\n' +
        'var canSendLivePanelCommand = canSendLiveConditionCommand;\n' +
        extractFunc(PAGE, 'function renderAutomation()') + '\n' +
        extractFunc(PAGE, 'function resetAutomationPanelState()') + '\n' +
        listClickSrc + '\n' +
        autoCtxSrc + '\n' +
        'return { renderAutomation, resetAutomationPanelState, canMutateAutomation, syncFlags, CtxMenu: window.CtxMenu, hooks: () => ({ openAutoMenuFromEl, syncAutoMenuAfterRender, closeAutoMenuIfActive }), setMode(m){ autoViewMode = m; }, setTab(t){ autoActiveTab = t; } };'
    )(
        win, doc, win.LongPress, fakeSetTimeout, fakeClearTimeout,
        GMCPStructs,
        { getQueue: () => liveQueue, isInFlight: () => false, testFireTrigger: (tr) => testFired.push(tr.id) },
        () => { clearedQueue++; liveQueue = []; },
        (mod, payload) => sentGMCP.push({ mod, payload }),
        (cmd) => sentPlayer.push(cmd),
        () => needsLogin,
        () => inGameState,
        () => inputQueueFullState,
        () => menuOpenState
    );

    const setState = (patch) => {
        if ('needsLogin' in patch) needsLogin = patch.needsLogin;
        if ('inGame' in patch) inGameState = patch.inGame;
        if ('inputQueueFull' in patch) inputQueueFullState = patch.inputQueueFull;
        if ('menuOpen' in patch) menuOpenState = patch.menuOpen;
        sandbox.syncFlags();
    };
    const fireDoc = (evName, ev) => { (docListeners[evName] || []).slice().forEach(fn => fn(ev)); };
    const clickEl = (el, extra) => {
        const ev = Object.assign({ target: el, clientX: 60, clientY: 90, detail: 1, preventDefault() {}, stopPropagation() {} }, extra || {});
        fireDoc('click', ev);
        // Bubble from el up to list
        let cur = el;
        while (cur) {
            cur.dispatchEvent('click', ev);
            cur = cur.parentNode;
        }
    };
    const rightClickEl = (el) => {
        let prevented = false;
        const ev = { target: el, clientX: 60, clientY: 90, preventDefault() { prevented = true; } };
        fireDoc('contextmenu', ev);
        return prevented;
    };
    const menuEl = () => doc.body.children.find(c => c.classList.contains('auto-ctx')) || null;
    const menuRows = () => { const m = menuEl(); return m ? m.querySelectorAll('button.ctx-row') : []; };
    const menuRow = (lbl) => menuRows().find(r => r.textContent === lbl) || null;

    // 1. Hooks bound & fail-closed canMutateAutomation
    const hooks = sandbox.hooks();
    assert.equal(typeof hooks.openAutoMenuFromEl, 'function');
    assert.equal(typeof hooks.syncAutoMenuAfterRender, 'function');
    assert.equal(typeof hooks.closeAutoMenuIfActive, 'function');
    setState({ inGame: undefined });
    assert.equal(sandbox.canMutateAutomation(), false, 'canMutateAutomation must fail closed when inGame is undefined');
    setState({ inGame: true });
    assert.equal(sandbox.canMutateAutomation(), true);

    sandbox.renderAutomation();

    // 2. Desktop right-click on macro chip & unnamed tick row-body (nested .name span), non-numeric headers, ARIA, initial focus
    const macroChip = list.querySelector('button.auto-chip[data-auto-type="macro"]');
    assert.equal(rightClickEl(macroChip), true);
    assert.equal(menuEl().getAttribute('aria-labelledby'), 'auto-ctx-hdr');
    assert.equal(menuEl().children[0].textContent, 'F1');
    assert.deepEqual(menuRows().map(r => r.textContent), ['Remove', 'Duplicate', 'Edit']);
    assert.equal(doc.activeElement, menuRow('Edit'), 'macro initial focus must land on safe Edit');
    assert.equal(menuEl().querySelector('.ctx-sep').getAttribute('role'), 'separator');

    const tickRow = list.querySelector('.auto-row[data-auto-type="tick"]');
    const tickBody = tickRow.querySelector('.auto-row-body');
    const tickNameSpan = tickBody.querySelector('.name');
    assert.equal(rightClickEl(tickNameSpan), true, 'desktop right-click on nested .name span opens auto-ctx');
    assert.notEqual(menuEl().children[0].textContent, '7', 'unnamed tick header must never be raw numeric ID');
    assert.equal(menuEl().children[0].textContent, 'light lantern');
    assert.equal(doc.activeElement, menuRow('Fire now'), 'tick initial focus lands on Fire now');

    // 3. Armed two-step Remove + timer teardown + post-delete surviving focus + mid-menu logout guard
    clickEl(menuRow('Remove'));
    assert.equal(menuEl().children[0].textContent, 'Remove "light lantern"?');
    const confirmBtn = menuRow('Confirm remove');
    const cancelBtn = menuRow('Cancel');
    assert.equal(doc.activeElement, cancelBtn, 'confirm view focuses Cancel');
    assert.equal(confirmBtn.classList.contains('ctx-disabled'), true);
    clickEl(confirmBtn);
    assert.equal(removed.length, 0, 'double-tap before 350ms sends nothing');
    advanceTimers(350);
    assert.equal(confirmBtn.classList.contains('ctx-disabled'), false);
    clickEl(confirmBtn);
    assert.equal(removed.length, 1);
    assert.deepEqual(removed[0], { t: 'tick', k: '7' });
    assert.equal(doc.activeElement.isConnected, true, 'post-delete focus must remain on a connected live control');
    clickEl(confirmBtn);
    assert.equal(removed.length, 1, 'stale button second click is ignored');

    // Cancel clears arming timer
    rightClickEl(macroChip);
    const clearsBefore = clearCount;
    clickEl(menuRow('Remove'));
    clickEl(menuRow('Cancel'));
    assert.ok(clearCount > clearsBefore, 'Cancel must clear pending arming timer');

    // Mid-menu logout blocks Duplicate, Edit, Remove
    rightClickEl(macroChip);
    setState({ inGame: false });
    clickEl(menuRow('Duplicate'));
    clickEl(menuRow('Edit'));
    clickEl(menuRow('Remove'));
    assert.equal(duplicated.length, 0);
    assert.equal(edited.length, 0);
    assert.equal(menuRow('Confirm remove'), null);
    setState({ inGame: true });
    sandbox.CtxMenu.cancelActive({ restoreFocus: false });

    // 4. Sourced trigger: Duplicate disabled; $1 capture trigger: Test-fire disabled, initial focus falls back to Turn off
    const capRow = list.querySelector('.auto-row[data-auto-id="11"]');
    rightClickEl(capRow.querySelector('.auto-row-body'));
    assert.equal(menuRow('Duplicate').classList.contains('ctx-disabled'), true, 'event-sourced trigger cannot be duplicated');
    assert.equal(menuRow('Test-fire').classList.contains('ctx-disabled'), true, '$1 capture trigger disables Test-fire');
    assert.equal(doc.activeElement, menuRow('Turn off'), 'initial focus falls back to Turn off when Test-fire is disabled');
    sandbox.CtxMenu.cancelActive({ restoreFocus: false });

    // 5. inputQueueFull: .auto-tog still works; .auto-chip & desktop .auto-row-body blocked; touch .auto-row-body still opens auto-ctx
    setState({ inputQueueFull: true });
    clickEl(tickRow.querySelector('.auto-tog'));
    assert.equal(sentGMCP.length, 1, '.auto-tog works while inputQueueFull');
    assert.equal(sentGMCP[0].payload.intervalSec, 45, 'live tick intervalSec preserved');
    clickEl(macroChip);
    assert.equal(sentPlayer.length, 0, '.auto-chip blocked while inputQueueFull');
    clickEl(tickBody, { pointerType: 'mouse', detail: 1 });
    assert.equal(sentPlayer.length, 0, 'desktop .auto-row-body fire blocked while inputQueueFull');
    clickEl(tickBody, { pointerType: 'touch', detail: 1 });
    assert.equal(menuEl().style.display, 'block', 'touch .auto-row-body tap opens auto-ctx even when inputQueueFull');
    assert.equal(menuRow('Fire now').getAttribute('data-local-action'), null, 'Fire now is NOT data-local-action so CSS dims it');
    clickEl(menuRow('Fire now'));
    assert.equal(sentPlayer.length, 0, 'in-menu Fire now blocked while inputQueueFull');
    setState({ inputQueueFull: false });
    sandbox.CtxMenu.cancelActive({ restoreFocus: false });

    // 6. .auto-tog & passive unwired row ignore LongPress / contextmenu; LongPress suppression survives >1s hold
    const tickTog = tickRow.querySelector('.auto-tog');
    assert.equal(rightClickEl(tickTog), false, 'contextmenu on .auto-tog ignored');
    const passiveRow = list.children.find(c => c.classList.contains('auto-row') && !c.dataset.autoType);
    assert.ok(passiveRow);
    assert.equal(rightClickEl(passiveRow), false, 'contextmenu on unwired passive row ignored');
    longPressCb(50, 80, passiveRow);
    assert.equal(sandbox.CtxMenu.isOpen(), false, 'LongPress on unwired passive row is a no-op');

    longPressCb(50, 80, tickRow);
    assert.equal(menuEl().style.display, 'block');
    advanceTimers(1200);
    rightClickEl(tickBody);
    clickEl(tickBody, { pointerType: 'touch', detail: 1 });
    assert.equal(menuEl().style.display, 'block', 'trailing contextmenu & click after >1s LongPress suppressed');
    fireDoc('pointerdown', { target: tickBody });
    clickEl(tickBody, { pointerType: 'touch', detail: 1 });
    assert.equal(menuEl().style.display, 'none', 'subsequent touch tap toggles closed');

    // 7. Live re-render sync (connected focus on mutation & removal) + CtxMenu isolation + resetAutomationPanelState
    rightClickEl(tickBody);
    GMCPStructs.Char.Automation.ticks[0].intervalSec = 90;
    sandbox.renderAutomation();
    assert.equal(menuEl().style.display, 'none', 'changing tick intervalSec cancels stale auto-ctx');
    assert.equal(doc.activeElement.isConnected, true, 'focus restored to connected replacement button');

    // Macro Remove respects menuOpen / inputQueueFull (raw SendData, CAR A-002)
    setState({ menuOpen: true });
    rightClickEl(macroChip);
    assert.equal(menuRow('Remove').classList.contains('ctx-disabled'), true, 'macro Remove disabled when menuOpen');
    assert.equal(menuRow('Remove').getAttribute('data-local-action'), null, 'macro Remove is NOT localAction');
    setState({ menuOpen: false });
    sandbox.CtxMenu.cancelActive({ restoreFocus: false });

    // Focus preserved across renderAutomation() when CtxMenu is closed (CAR A-004)
    const liveTickTog = list.querySelector('.auto-row[data-auto-type="tick"]').querySelector('button.auto-tog');
    liveTickTog.focus();
    sandbox.renderAutomation();
    assert.equal(doc.activeElement.isConnected, true, 'focused .auto-tog survives renderAutomation');
    assert.equal(doc.activeElement.classList.contains('auto-tog'), true);

    const fakeInv = makeEl('div', doc); fakeInv.className = 'inv-ctx ctx-menu';
    doc.body.appendChild(fakeInv);
    sandbox.CtxMenu.openMenu(fakeInv, 10, 10, {});
    sandbox.resetAutomationPanelState();
    assert.equal(sandbox.CtxMenu.isActiveMenu(fakeInv), true, 'resetAutomationPanelState never clobbers another CtxMenu');
    assert.equal(GMCPStructs.Char.Automation, undefined);
    assert.ok(clearedQueue > 0, 'resetAutomationPanelState clears liveQueue');
    assert.ok(list.querySelector('.auto-empty-adv'), 'resetAutomationPanelState re-renders empty');
});
