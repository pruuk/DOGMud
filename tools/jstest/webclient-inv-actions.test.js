'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const ROOT = path.join(__dirname, '..', '..');
const PAGE = fs.readFileSync(path.join(ROOT, '_datafiles', 'html', 'public', 'webclient-pure.html'), 'utf8');
const CSS = fs.readFileSync(path.join(ROOT, '_datafiles', 'html', 'public', 'static', 'css', 'dashboard.css'), 'utf8');
const DASH = fs.readFileSync(path.join(ROOT, '_datafiles', 'html', 'public', 'static', 'js', 'dashboard.js'), 'utf8');
const SHADOW = fs.readFileSync(path.join(ROOT, 'tools', 'webclient-tests', 'char-handler-shadowing.js'), 'utf8');

function extractBlock(src, marker) {
    const idx = src.indexOf(marker);
    if (idx < 0) throw new Error('marker not found: ' + marker);
    const fnIdx = src.indexOf('(function()', idx);
    if (fnIdx < 0) throw new Error('(function() not found after: ' + marker);
    const start = src.indexOf('{', fnIdx);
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
    throw new Error('unbalanced braces for: ' + marker);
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
        childNodes: [],
        parentNode: null,
        listeners: {},
        offsetWidth: 180,
        offsetHeight: 200,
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
            if (k === 'tabindex') this.tabIndex = Number(v);
        },
        getAttribute(k) { return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null; },
        appendChild(child) {
            if (child.parentNode) child.parentNode.removeChild(child);
            child.parentNode = this;
            this.childNodes.push(child);
            if (child.tagName) this.children.push(child);
            return child;
        },
        removeChild(child) {
            const ci = this.children.indexOf(child);
            if (ci >= 0) this.children.splice(ci, 1);
            const ni = this.childNodes.indexOf(child);
            if (ni >= 0) this.childNodes.splice(ni, 1);
            child.parentNode = null;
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
        addEventListener(type, fn) {
            if (!this.listeners[type]) this.listeners[type] = [];
            this.listeners[type].push(fn);
        },
        dispatchEvent(type, ev) {
            const list = this.listeners[type] || [];
            for (const fn of list.slice()) fn(ev);
        },
        getBoundingClientRect() {
            return { left: 40, top: 80, right: 90, bottom: 130, width: 50, height: 50 };
        },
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
            let cur = this;
            while (cur) {
                if (cur.tagName && matches(cur, sel)) return cur;
                cur = cur.parentNode;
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
        if (part === '.inv-tile[data-handle]') {
            return el.className.split(/\s+/).includes('inv-tile') && !!el.dataset.handle;
        }
        const mHandle = part.match(/^\.inv-tile\[data-handle="([^"]+)"\]$/);
        if (mHandle) {
            return el.className.split(/\s+/).includes('inv-tile') && el.dataset.handle === mHandle[1];
        }
        if (part === '.inv-tile') return el.className.split(/\s+/).includes('inv-tile');
        if (part === '.inv-tab.active') return el.className.split(/\s+/).includes('inv-tab') && el.className.split(/\s+/).includes('active');
        if (part === 'button.ctx-row' || part === '.ctx-row') return el.className.split(/\s+/).includes('ctx-row');
        return false;
    });
}

test('Stage 3 static & CSS guards: legacy deletion, char-handler-shadowing, drawer hook, and specificity (BAR A-008/A-009/A-011)', () => {
    // Legacy client heuristics deleted outright.
    assert.doesNotMatch(PAGE, /\bEQUIPPABLE_TYPES\b/, 'legacy EQUIPPABLE_TYPES must be deleted');
    assert.doesNotMatch(PAGE, /\bfunction consumeVerb\b/, 'legacy consumeVerb must be deleted');

    // Char.InventoryActions registered in EVENT_ONLY of char-handler-shadowing.js.
    assert.match(SHADOW, /'Char\.InventoryActions'\s*:/);

    // Dashboard._closeDrawer cancels active CtxMenu without inventory-specific globals.
    assert.match(DASH, /CtxMenu\.cancelActive\(\{\s*restoreFocus:\s*false\s*\}\)/);

    // #inv-actionbar / #inv-equip-all present in markup.
    assert.match(PAGE, /id="inv-actionbar"/);
    assert.match(PAGE, /id="inv-equip-all"/);

    // CSS specificity & typography guard compliance.
    assert.match(CSS, /\.ctx-menu \.ctx-row\s*\{[^}]*box-sizing:\s*border-box/);
    assert.match(CSS, /\.ctx-menu \.ctx-row\s*\{[^}]*padding:\s*8px 10px 8px 24px/);
    assert.match(CSS, /\.ctx-menu\s*\{[^}]*max-height:[^}]*overflow-y:\s*auto/);
    assert.match(CSS, /\.ctx-menu button\.ctx-row\s*\{[^}]*font-family:\s*var\(--font-body\)/);
    assert.match(CSS, /\.ctx-menu button\.ctx-row:focus-visible\s*\{[^}]*outline:\s*2px solid var\(--focus-ring\)/);
    assert.match(CSS, /@media\s*\(pointer:\s*coarse\)\s*\{[\s\S]*?\.ctx-menu button\.ctx-row\s*\{[^}]*min-height:\s*48px[^}]*padding:\s*12px 14px 12px 20px/);
    assert.match(CSS, /\.inv-equip-all\s*\{[^}]*font-family:\s*var\(--font-body\)/);
    assert.match(CSS, /\.inv-equip-all:focus-visible\s*\{[^}]*outline:\s*2px solid var\(--focus-ring\)/);
    assert.match(CSS, /\.inv-tile:focus-visible\s*\{[^}]*outline:\s*2px solid var\(--focus-ring\)/);
});

test('Stage 3 runtime: window.CtxMenu + async Char.InventoryActions lifecycle, stale seq, XSS, Equip all, keyboard & focus reconciliation', () => {
    const ctxBlock = extractBlock(PAGE, '// ── Shared CtxMenu');
    const invBlock = extractBlock(PAGE, '// ── Inventory async action menu');

    const sentGMCP = [];
    const sentCmds = [];
    const docListeners = {};
    const timers = [];
    let nextTimerId = 1;

    const doc = {
        activeElement: null,
        body: null,
        documentElement: { clientWidth: 360, clientHeight: 640 },
        createElement(tag) { return makeEl(tag, doc); },
        getElementById(id) {
            return {
                'inv-grid': invGrid,
                'inv-tabs': invTabs,
                'inv-actionbar': invActionbar,
                'inv-equip-all': invEquipAll
            }[id] || null;
        },
        addEventListener(type, fn, cap) {
            if (!docListeners[type]) docListeners[type] = [];
            docListeners[type].push({ fn, cap: !!cap });
        },
        removeEventListener(type, fn, cap) {
            if (!docListeners[type]) return;
            docListeners[type] = docListeners[type].filter(x => !(x.fn === fn && x.cap === !!cap));
        },
        fire(type, ev) {
            for (const x of (docListeners[type] || []).slice()) x.fn(ev);
        }
    };
    doc.body = makeEl('body', doc);

    const invTabs = makeEl('div', doc);
    invTabs.id = 'inv-tabs';
    const tabPack = makeEl('button', doc);
    tabPack.className = 'inv-tab active';
    tabPack.dataset.tab = 'backpack';
    invTabs.appendChild(tabPack);

    const invActionbar = makeEl('div', doc);
    invActionbar.id = 'inv-actionbar';
    const invEquipAll = makeEl('button', doc);
    invEquipAll.id = 'inv-equip-all';
    invActionbar.appendChild(invEquipAll);

    const invGrid = makeEl('div', doc);
    invGrid.id = 'inv-grid';

    const tileA = makeEl('button', doc);
    tileA.className = 'inv-tile';
    tileA.dataset.handle = 'h-sword';
    tileA.dataset.collection = 'backpack';
    tileA.dataset.name = 'Sword';
    tileA.setAttribute('aria-haspopup', 'menu');
    tileA.setAttribute('aria-expanded', 'false');
    invGrid.appendChild(tileA);

    const tileB = makeEl('button', doc);
    tileB.className = 'inv-tile';
    tileB.dataset.handle = 'h-helm';
    tileB.dataset.collection = 'backpack';
    tileB.dataset.name = 'Helm';
    tileB.setAttribute('aria-haspopup', 'menu');
    tileB.setAttribute('aria-expanded', 'false');
    invGrid.appendChild(tileB);

    doc.body.appendChild(invTabs);
    doc.body.appendChild(invActionbar);
    doc.body.appendChild(invGrid);

    const win = {
        innerWidth: 360,
        innerHeight: 640,
        Dashboard: { closeDrawerIfActive() { throw new Error('drawer must NOT close on item action'); } },
        LongPress: null
    };

    let queueFull = false;
    const factory = new Function(
        'document', 'window', 'SendGMCP', 'playerSend', 'setTimeout', 'clearTimeout', 'getQueueFull',
        [
            'var invActiveTab = "backpack";',
            'var inputQueueFull = false;',
            'Object.defineProperty(window, "__setQueueFull", { value: function(v){ inputQueueFull = !!v; } });',
            ctxBlock,
            invBlock,
            'return { CtxMenu: window.CtxMenu, handleResp: window.handleInventoryActionsResponse, reconcile: window.reconcileInvMenuAfterRender };'
        ].join('\n')
    );

    const api = factory(
        doc,
        win,
        (mod, payload) => sentGMCP.push({ mod, payload }),
        (cmd) => sentCmds.push(cmd),
        (fn, ms) => { const id = nextTimerId++; timers.push({ id, fn, ms, cleared: false }); return id; },
        (id) => { const t = timers.find(x => x.id === id); if (t) t.cleared = true; },
        () => queueFull
    );

    // 1. Rapid tap Tile A (seq=1) -> Tile B (seq=2); stale seq=1 arrival must be a strict NO-OP (BAR A-002).
    doc.fire('click', { target: tileA, clientX: 0, clientY: 0 });
    assert.equal(sentGMCP.length, 1);
    assert.equal(sentGMCP[0].mod, 'Char.Inventory.Actions');
    assert.equal(sentGMCP[0].payload.seq, 1);

    doc.fire('click', { target: tileB, clientX: 60, clientY: 100 });
    assert.equal(sentGMCP.length, 2);
    assert.equal(sentGMCP[1].payload.seq, 2);

    // Stale seq=1 arrives -> ignored, pending(2) remains intact!
    api.handleResp({ seq: 1, handle: 'h-sword', collection: 'backpack', name: 'Sword', actions: [{ label: 'Look', group: 'inspect', command: 'look @h-sword', default: true }] });
    assert.equal(api.CtxMenu.isOpen(), false);

    // Active seq=2 arrives -> opens menu with XSS-safe textContent header, grouped buttons, aria-expanded="true", focuses first row.
    api.handleResp({
        seq: 2,
        handle: 'h-helm',
        collection: 'backpack',
        name: '<img onerror=x>',
        actions: [
            { label: 'Look', group: 'inspect', command: 'look @h-helm', default: true },
            { label: 'Wear', group: 'use', command: 'equip @h-helm' },
            { label: 'Drop', group: 'dispose', op: 'drop_worn' }
        ]
    });
    const menu = doc.body.children.find(c => c.classList.contains('inv-ctx'));
    assert.ok(menu);
    assert.equal(menu.style.display, 'block');
    assert.equal(menu.getAttribute('role'), 'menu');
    assert.equal(tileB.getAttribute('aria-expanded'), 'true');
    const rows = menu.querySelectorAll('button.ctx-row');
    assert.equal(rows.length, 3);
    assert.equal(doc.activeElement, rows[0]);
    assert.equal(menu.children[0].textContent, '<img onerror=x>');

    // ArrowDown moves focus to row 1; queue-full row click is a no-op leaving menu open.
    doc.fire('keydown', { key: 'ArrowDown', preventDefault() {} });
    assert.equal(doc.activeElement, rows[1]);
    win.__setQueueFull(true);
    rows[1].dispatchEvent('click', { target: rows[1] });
    assert.equal(sentCmds.length, 0);
    assert.equal(menu.style.display, 'block');
    win.__setQueueFull(false);

    // Clicking op:"drop_worn" sends GMCP Char.Inventory.DropWorn, closes menu, restores focus to tileB, NEVER closes drawer.
    rows[2].dispatchEvent('click', { target: rows[2] });
    assert.equal(sentGMCP[2].mod, 'Char.Inventory.DropWorn');
    assert.deepEqual(sentGMCP[2].payload, { handle: 'h-helm' });
    assert.equal(menu.style.display, 'none');
    assert.equal(tileB.getAttribute('aria-expanded'), 'false');
    assert.equal(doc.activeElement, tileB);

    // Empty actions:[] on active seq resets cleanly to idle without throwing.
    doc.fire('click', { target: tileA, clientX: 50, clientY: 90 });
    const seqEmpty = sentGMCP[sentGMCP.length - 1].payload.seq;
    api.handleResp({ seq: seqEmpty, handle: 'h-sword', collection: 'backpack', actions: [] });
    assert.equal(menu.style.display, 'none');

    // Equip all click cancels pending menu (restoreFocus: false) and sends "equip all".
    doc.fire('click', { target: tileA, clientX: 50, clientY: 90 });
    invEquipAll.dispatchEvent('click', { target: invEquipAll });
    assert.deepEqual(sentCmds, ['equip all']);
});

test('Stage 4c CtxMenu extensions: initialFocus, finite coords, isActiveMenu, reposition', () => {
    const doc = {
        body: null,
        documentElement: { clientWidth: 400, clientHeight: 600 },
        activeElement: null,
        listeners: {},
        createElement(tag) { return makeEl(tag, this); },
        addEventListener(type, fn) { (this.listeners[type] = this.listeners[type] || []).push(fn); },
        removeEventListener(type, fn) { this.listeners[type] = (this.listeners[type] || []).filter(f => f !== fn); }
    };
    doc.body = makeEl('body', doc);
    const win = { innerWidth: 400, innerHeight: 600, addEventListener() {}, removeEventListener() {} };
    const ctxSrc = extractBlock(PAGE, 'window.CtxMenu = (function()');
    const CtxMenu = new Function('window', 'document', ctxSrc + '\nreturn window.CtxMenu;')(win, doc);

    const menuA = makeEl('div', doc);
    const menuB = makeEl('div', doc);
    const trigger = makeEl('button', doc);
    const row1 = makeEl('button', doc); row1.className = 'ctx-row';
    const row2 = makeEl('button', doc); row2.className = 'ctx-row';
    let row1Focused = 0;
    row1.focus = () => { row1Focused++; doc.activeElement = row1; };
    menuA.appendChild(row1);
    menuA.appendChild(row2);
    doc.body.appendChild(menuA);
    doc.body.appendChild(menuB);

    // 1. isActiveMenu tracks pending -> open -> closed without matching other menus.
    assert.equal(typeof CtxMenu.isActiveMenu, 'function');
    assert.equal(CtxMenu.isActiveMenu(menuA), false);
    CtxMenu.startPending({ menuEl: menuA, triggerEl: trigger });
    assert.equal(CtxMenu.isActiveMenu(menuA), true);
    assert.equal(CtxMenu.isActiveMenu(menuB), false);

    // 2. openMenu with non-finite coords falls back to triggerEl.getBoundingClientRect() and respects initialFocus.
    CtxMenu.openMenu(menuA, undefined, undefined, { triggerEl: trigger, initialFocus: row2 });
    assert.equal(CtxMenu.isActiveMenu(menuA), true);
    assert.equal(CtxMenu.isActiveMenu(menuB), false);
    assert.equal(row1Focused, 0, 'initialFocus must prevent focusing row 1 first');
    assert.equal(doc.activeElement, row2);
    assert.notEqual(menuA.style.left, 'NaNpx');
    assert.notEqual(menuA.style.top, 'NaNpx');
    assert.equal(menuA.style.left, '65px'); // trigger rect left=40, width=50 -> x=65
    assert.equal(menuA.style.top, '130px'); // trigger rect bottom=130

    // 3. reposition clamps inside viewport, focuses requested element, and ignores inactive menus.
    assert.equal(typeof CtxMenu.reposition, 'function');
    CtxMenu.reposition(menuB, 10, 10, row1);
    assert.equal(doc.activeElement, row2, 'reposition on inactive menu must be a no-op');
    CtxMenu.reposition(menuA, 999, 999, row1);
    assert.equal(menuA.style.left, '216px'); // 400 - 180 - 4
    assert.equal(menuA.style.top, '396px');  // 600 - 200 - 4
    assert.equal(doc.activeElement, row1);

    // 4. cancelActive clears isActiveMenu.
    CtxMenu.cancelActive({ restoreFocus: false });
    assert.equal(CtxMenu.isActiveMenu(menuA), false);
});
