'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const PAGE = fs.readFileSync(
    path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'webclient-pure.html'),
    'utf8'
);
const CSS = fs.readFileSync(
    path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'css', 'dashboard.css'),
    'utf8'
);
const DASH = fs.readFileSync(
    path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'dashboard.js'),
    'utf8'
);

function funcSrc(src, name) {
    const start = src.indexOf('function ' + name + '(');
    if (start < 0) throw new Error('not found: function ' + name);
    let depth = 0;
    for (let i = src.indexOf('{', start); i < src.length; i++) {
        if (src[i] === '{') depth++;
        else if (src[i] === '}' && --depth === 0) return src.slice(start, i + 1);
    }
    throw new Error('unbalanced braces for function ' + name);
}

// Lightweight DOM node for testing buildCommMessageElement,
// enforceCommTabindexAndTrim, handleCommReplyClick, and handleCommKeydown.
function makeEl(tag, doc) {
    const el = {
        tagName: tag.toUpperCase(),
        className: '',
        dataset: {},
        attrs: {},
        children: [],
        childNodes: [],
        parentNode: null,
        textContent: '',
        tabIndex: undefined,
        title: '',
        type: '',
        setAttribute(k, v) {
            this.attrs[k] = String(v);
            if (k === 'tabindex') this.tabIndex = Number(v);
        },
        getAttribute(k) {
            if (k === 'tabindex' && this.tabIndex !== undefined) return String(this.tabIndex);
            return this.attrs[k];
        },
        appendChild(child) {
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
        get childElementCount() { return this.children.length; },
        get firstElementChild() { return this.children[0] || null; },
        contains(other) {
            let cur = other;
            while (cur) {
                if (cur === this) return true;
                cur = cur.parentNode;
            }
            return false;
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
        querySelector(sel) {
            return this.querySelectorAll(sel)[0] || null;
        },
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
        if (part === 'button.comm-reply-btn[tabindex="0"]') {
            return el.tagName === 'BUTTON' && el.className.split(/\s+/).includes('comm-reply-btn') && el.tabIndex === 0;
        }
        if (part === 'button.comm-reply-btn[data-reply]') {
            return el.tagName === 'BUTTON' && el.className.split(/\s+/).includes('comm-reply-btn') && !!el.dataset.reply;
        }
        if (part === 'button.comm-reply-btn') {
            return el.tagName === 'BUTTON' && el.className.split(/\s+/).includes('comm-reply-btn');
        }
        if (part === 'p.comm-replyable[data-reply]') {
            return el.tagName === 'P' && el.className.split(/\s+/).includes('comm-replyable') && !!el.dataset.reply;
        }
        if (part === '.chat-window') {
            return el.className.split(/\s+/).includes('chat-window');
        }
        return false;
    });
}

function makeHarness(opts = {}) {
    const eventsLog = [];
    const doc = {
        activeElement: null,
        createElement(tag) { return makeEl(tag, doc); },
        createTextNode(t) { return { nodeType: 3, textContent: String(t), parentNode: null }; },
        getElementById(id) { return id === 'comm-output' ? commOutput : null; }
    };
    const commOutput = makeEl('div', doc);
    commOutput.id = 'comm-output';
    const panel = makeEl('div', doc);
    panel.className = 'chat-window active';
    commOutput.appendChild(panel);

    const textInput = {
        id: 'command',
        type: 'text',
        value: '',
        disabled: false,
        readOnly: false,
        focus() {
            doc.activeElement = textInput;
            eventsLog.push('focus');
        },
        setSelectionRange(a, b) {
            eventsLog.push('sel:' + a + ':' + b);
        }
    };

    const drawerCalls = [];
    const win = {
        Dashboard: {
            closeDrawerIfActive(name, o) {
                drawerCalls.push({ name, opts: o });
                eventsLog.push('closeDrawer:' + name);
            }
        },
        getSelection() { return opts.selection || { isCollapsed: true }; }
    };

    const factory = new Function(
        'document', 'window', 'textInput',
        [
            'var inGame = true;',
            'var lastCommsReplyPrefix = "";',
            funcSrc(PAGE, 'buildCommMessageElement'),
            funcSrc(PAGE, 'enforceCommTabindexAndTrim'),
            funcSrc(PAGE, 'handleCommReplyClick'),
            funcSrc(PAGE, 'handleCommKeydown'),
            'return { setInGame: function(v){ inGame = !!v; }, getLastPrefix: function(){ return lastCommsReplyPrefix; }, resetLastPrefix: function(){ lastCommsReplyPrefix = ""; }, buildCommMessageElement, enforceCommTabindexAndTrim, handleCommReplyClick, handleCommKeydown };'
        ].join('\n')
    );

    const fns = factory(doc, win, textInput);
    return { doc, commOutput, panel, textInput, win, fns, eventsLog, drawerCalls };
}

test('Rendering, button attributes, conditional aria-label, and XSS safety (BAR A-003)', () => {
    const h = makeHarness();

    // Incoming player message -> p.comm-replyable + sender button.comm-reply-btn + selectable bodySpan.
    const p1 = h.fns.buildCommMessageElement('say', '<img onerror=x>', 'player', '<b>hello</b>', 'say @Kesh ');
    assert.equal(p1.tagName, 'P');
    assert.match(p1.className, /\bcomm-replyable\b/);
    assert.equal(p1.dataset.reply, 'say @Kesh ');
    const btn = p1.querySelector('button.comm-reply-btn');
    assert.ok(btn);
    assert.equal(btn.tabIndex, -1);
    assert.equal(btn.dataset.reply, 'say @Kesh ');
    assert.equal(btn.title, 'Reply');
    assert.equal(btn.attrs['aria-label'], 'Reply to <img onerror=x>');
    assert.equal(btn.children[0].textContent, '<img onerror=x>');
    // bodySpan is a sibling OUTSIDE <button> for desktop copy-paste.
    assert.equal(p1.children[1].tagName, 'SPAN');
    assert.equal(p1.children[1].textContent, '<b>hello</b>');

    // Own public line -> aria-label "Reply on <channel>".
    const pOwn = h.fns.buildCommMessageElement('party', 'Kesh', 'player', 'pull', 'party say ');
    const btnOwn = pOwn.querySelector('button.comm-reply-btn');
    assert.equal(btnOwn.attrs['aria-label'], 'Reply on party');

    // Outgoing whisper echo -> aria-label "Reply to <peer>", never "Reply to You (to <peer>)" (CAR A-002).
    const pEcho = h.fns.buildCommMessageElement('whisper', 'You (to Ana)', 'player', 'hi', 'whisper Ana ');
    const btnEcho = pEcho.querySelector('button.comm-reply-btn');
    assert.equal(btnEcho.attrs['aria-label'], 'Reply to Ana');

    // Non-replyable (broadcast/mob/unseen) -> plain <p>, no button or data-reply.
    const pPlain = h.fns.buildCommMessageElement('broadcast', 'System', '', 'tip', '');
    assert.equal(pPlain.dataset.reply, undefined);
    assert.equal(pPlain.querySelector('button.comm-reply-btn'), null);
});

test('Click ordering (closeDrawer -> focus -> setSelectionRange), draft protection, selection & input guards', () => {
    const h = makeHarness();
    const p1 = h.fns.buildCommMessageElement('whisper', 'Kesh', 'player', 'hi', 'whisper Kesh ');
    const p2 = h.fns.buildCommMessageElement('say', 'Ana', 'player', 'yo', 'say @Ana ');
    h.panel.appendChild(p1);
    h.panel.appendChild(p2);
    h.fns.enforceCommTabindexAndTrim(h.panel);

    // Click p1 -> closeDrawerIfActive('chat', { restoreFocus: false }), value set, focus BEFORE setSelectionRange.
    h.fns.handleCommReplyClick({ target: p1.children[1] });
    assert.deepEqual(h.drawerCalls, [{ name: 'chat', opts: { restoreFocus: false } }]);
    assert.equal(h.textInput.value, 'whisper Kesh ');
    assert.deepEqual(h.eventsLog, ['closeDrawer:chat', 'focus', 'sel:13:13']);

    // Clicking p2 while #command holds only bare lastCommsReplyPrefix swaps cleanly (R4).
    h.fns.handleCommReplyClick({ target: p2.children[1] });
    assert.equal(h.textInput.value, 'say @Ana ');

    // User-edited draft is NEVER overwritten (BAR A-002).
    h.textInput.value = 'look north';
    h.fns.handleCommReplyClick({ target: p1.children[1] });
    assert.equal(h.textInput.value, 'look north');

    // Guards: !inGame, password, disabled, readOnly are all no-ops (BAR A-006).
    h.textInput.value = '';
    h.drawerCalls.length = 0;
    h.fns.setInGame(false);
    h.fns.handleCommReplyClick({ target: p1.children[1] });
    assert.equal(h.textInput.value, '');
    assert.equal(h.drawerCalls.length, 0);
    h.fns.setInGame(true);

    h.textInput.type = 'password';
    h.fns.handleCommReplyClick({ target: p1.children[1] });
    assert.equal(h.textInput.value, '');
    h.textInput.type = 'text';

    h.textInput.disabled = true;
    h.fns.handleCommReplyClick({ target: p1.children[1] });
    assert.equal(h.textInput.value, '');
    h.textInput.disabled = false;

    h.textInput.readOnly = true;
    h.fns.handleCommReplyClick({ target: p1.children[1] });
    assert.equal(h.textInput.value, '');
    h.textInput.readOnly = false;

    // Non-collapsed selection inside #comm-output suppresses row click, while button click still works (BAR A-004).
    const hSel = makeHarness({ selection: { isCollapsed: false, anchorNode: p1.children[1] } });
    const sp1 = hSel.fns.buildCommMessageElement('say', 'Ana', 'player', 'copy me', 'say @Ana ');
    hSel.panel.appendChild(sp1);
    hSel.win.getSelection = () => ({ isCollapsed: false, anchorNode: sp1.children[1] });
    hSel.fns.handleCommReplyClick({ target: sp1.children[1] });
    assert.equal(hSel.textInput.value, '');
    hSel.fns.handleCommReplyClick({ target: sp1.querySelector('button.comm-reply-btn') });
    assert.equal(hSel.textInput.value, 'say @Ana ');
});

test('Roving tabindex, ArrowUp/ArrowDown, and 200-line trim eviction focus handoff (BAR A-002/A-003/A-005)', () => {
    const h = makeHarness();

    // Line #1 is replyable (gets tabIndex=0); lines #2..#200 are non-replyable.
    const first = h.fns.buildCommMessageElement('say', 'Kesh', 'player', 'first', 'say @Kesh ');
    h.panel.appendChild(first);
    h.fns.enforceCommTabindexAndTrim(h.panel);
    const firstBtn = first.querySelector('button.comm-reply-btn');
    assert.equal(firstBtn.tabIndex, 0);

    for (let i = 2; i <= 200; i++) {
        h.panel.appendChild(h.fns.buildCommMessageElement('say', 'Someone', '', 'noise ' + i, ''));
        h.fns.enforceCommTabindexAndTrim(h.panel);
    }
    assert.equal(h.panel.childElementCount, 200);

    // Focus the #1 reply button, then append replyable #201 -> #1 evicted, #201 gets tabIndex=0 AND focus!
    firstBtn.focus();
    const msg201 = h.fns.buildCommMessageElement('say', 'Ana', 'player', 'newest', 'say @Ana ');
    h.panel.appendChild(msg201);
    h.fns.enforceCommTabindexAndTrim(h.panel);
    assert.equal(h.panel.childElementCount, 200);
    const btn201 = msg201.querySelector('button.comm-reply-btn');
    assert.equal(btn201.tabIndex, 0);
    assert.equal(h.doc.activeElement, btn201);

    // Append another replyable line (#202); strictly 1 button has tabIndex=0; ArrowDown moves tabIndex and focus.
    const msg202 = h.fns.buildCommMessageElement('say', 'Corin', 'player', 'next', 'say @Corin ');
    h.panel.appendChild(msg202);
    h.fns.enforceCommTabindexAndTrim(h.panel);
    const btn202 = msg202.querySelector('button.comm-reply-btn');
    assert.equal(btn201.tabIndex, 0);
    assert.equal(btn202.tabIndex, -1);

    let prevented = false;
    h.fns.handleCommKeydown({ key: 'ArrowDown', target: btn201, preventDefault() { prevented = true; } });
    assert.equal(prevented, true);
    assert.equal(btn201.tabIndex, -1);
    assert.equal(btn202.tabIndex, 0);
    assert.equal(h.doc.activeElement, btn202);

    // Evicting while focus is on #command NEVER steals focus.
    h.textInput.focus();
    for (let i = 0; i < 200; i++) {
        h.panel.appendChild(h.fns.buildCommMessageElement('say', 'Kesh', 'player', 'flood ' + i, 'say @Kesh '));
        h.fns.enforceCommTabindexAndTrim(h.panel);
    }
    assert.equal(h.doc.activeElement, h.textInput);
    assert.equal(h.panel.querySelectorAll('button.comm-reply-btn[tabindex="0"]').length, 1);

    // ArrowDown from a pointer-focused tabindex="-1" button leaves strictly ONE tabindex="0" (CAR A-003).
    const h2 = makeHarness();
    const mA = h2.fns.buildCommMessageElement('say', 'A', 'player', '1', 'say @A ');
    const mB = h2.fns.buildCommMessageElement('say', 'B', 'player', '2', 'say @B ');
    const mC = h2.fns.buildCommMessageElement('say', 'C', 'player', '3', 'say @C ');
    [mA, mB, mC].forEach(m => { h2.panel.appendChild(m); h2.fns.enforceCommTabindexAndTrim(h2.panel); });
    const bB = mB.querySelector('button.comm-reply-btn');
    const bC = mC.querySelector('button.comm-reply-btn');
    bB.focus(); // pointer-focused while bA holds tabIndex=0
    h2.fns.handleCommKeydown({ key: 'ArrowDown', target: bB, preventDefault() {} });
    assert.equal(h2.doc.activeElement, bC);
    assert.equal(h2.panel.querySelectorAll('button.comm-reply-btn[tabindex="0"]').length, 1);

    // Trim eviction when zero replyable lines survive keeps focus on panel (CAR A-003).
    const h3 = makeHarness();
    const sole = h3.fns.buildCommMessageElement('say', 'Kesh', 'player', 'only', 'say @Kesh ');
    h3.panel.appendChild(sole);
    h3.fns.enforceCommTabindexAndTrim(h3.panel);
    for (let i = 2; i <= 200; i++) {
        h3.panel.appendChild(h3.fns.buildCommMessageElement('say', 'Someone', '', 'noise ' + i, ''));
        h3.fns.enforceCommTabindexAndTrim(h3.panel);
    }
    sole.querySelector('button.comm-reply-btn').focus();
    h3.panel.appendChild(h3.fns.buildCommMessageElement('say', 'Someone', '', 'noise 201', ''));
    h3.fns.enforceCommTabindexAndTrim(h3.panel);
    assert.equal(h3.panel.tabIndex, -1);
    assert.equal(h3.doc.activeElement, h3.panel);
});

test('Dashboard.closeDrawerIfActive seam, scoped tab scrollIntoView, and CSS guards (BAR A-001/A-006/A-009, CAR A-001)', () => {
    // dashboard.js exposes closeDrawerIfActive(name, opts) forwarding opts to _closeDrawer(opts).
    assert.match(DASH, /closeDrawerIfActive:\s*function\s*\(\s*name\s*,\s*opts\s*\)/);
    assert.match(DASH, /if\s*\(\s*this\._drawerActive\s*===\s*name\s*\)\s*this\._closeDrawer\(\s*opts\s*\)/);

    // webclient-pure.html scopes scrollIntoView strictly to #comm-output .subtabs.
    assert.match(PAGE, /btn\.closest\(['"]#comm-output \.subtabs['"]\)[\s\S]{0,80}scrollIntoView\(\{\s*inline:\s*['"]nearest['"],\s*block:\s*['"]nearest['"]\s*\}\)/);

    // CSS guards in dashboard.css: :where(#comm-output) keeps specificity (0,1,0) so phone @media .subtabs wins (CAR A-001).
    assert.match(CSS, /:where\(#comm-output\) \.subtabs\s*\{[^}]*flex-wrap:\s*nowrap[^}]*overflow-x:\s*auto/);
    assert.match(CSS, /:where\(#comm-output\) \.subtabs::after\s*\{\s*display:\s*none;\s*\}/);
    assert.match(CSS, /:where\(#comm-output\) \.subtab\s*\{[^}]*flex:\s*0 0 auto[^}]*white-space:\s*nowrap/);
    assert.doesNotMatch(CSS, /(^|\n)\s*#comm-output \.subtabs\b/, 'unwrapped #comm-output .subtabs outranks phone @media .subtabs (CAR A-001)');
    assert.match(CSS, /\.comm-reply-btn:focus-visible\s*\{[^}]*outline:\s*2px solid var\(--focus-ring\)/);
    const touchReplyRule = CSS.match(/p\.comm-replyable\s*\{[^}]*min-height:\s*48px[^}]*\}/);
    assert.ok(touchReplyRule, 'touch p.comm-replyable must set min-height: 48px');
    assert.doesNotMatch(touchReplyRule[0], /display:\s*flex/, 'touch p.comm-replyable must NOT use display: flex (BAR A-001)');
    assert.match(CSS, /#comm-output \.chat-window p \+ p\s*\{\s*margin-top:\s*8px;\s*\}/);
});
