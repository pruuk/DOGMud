#!/usr/bin/env node
/*
 * EXECUTES the real Quests panel & quest-ctx action menu (Stage 4c, #780).
 *
 *   node tools/webclient-tests/quest-panel-menu.js
 *
 * Zero dependencies. Extracts real window.CtxMenu, isTouchActivation,
 * canSendLiveConditionCommand/canSendLivePanelCommand, renderQuests,
 * resetQuestsPanelState, and the quest-ctx IIFE from webclient-pure.html
 * and runs them against a lightweight DOM + fake-timer sandbox.
 */
'use strict';

const fs = require('fs');
const path = require('path');

const HTML = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'webclient-pure.html');
const html = fs.readFileSync(HTML, 'utf8');

function sliceBalanced(src, startIdx, open, close) {
  const s = src.indexOf(open, startIdx);
  let depth = 0;
  for (let i = s; i < src.length; i++) {
    if (src[i] === open) depth++;
    else if (src[i] === close) {
      depth--;
      if (depth === 0) return src.slice(s, i + 1);
    }
  }
  throw new Error('unbalanced ' + open + close);
}

function funcSrc(src, signature) {
  const i = src.indexOf(signature);
  if (i < 0) throw new Error('not found: ' + signature);
  return src.slice(i, i + sliceBalanced(src, i, '{', '}').length + (src.indexOf('{', i) - i));
}

function extractCtxMenu(src) {
  const marker = 'window.CtxMenu = (function()';
  const idx = src.indexOf(marker);
  if (idx < 0) throw new Error('not found: ' + marker);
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

const START = 'Quest right-click context menu';
const END = 'End quest context menu';
const si = html.indexOf(START);
const ei = html.indexOf(END);
const menuSrc = si >= 0 && ei > si ? html.slice(html.indexOf('(function', si), ei) : '';

// ---------------------------------------------------------------- Fake timers
let fakeNow = 1000;
let nextTimerId = 1;
const timers = [];
let clearTimeoutCount = 0;

function fakeSetTimeout(fn, ms) {
  const id = nextTimerId++;
  timers.push({ id, fn, due: fakeNow + (Number(ms) || 0), cleared: false, fired: false });
  return id;
}
function fakeClearTimeout(id) {
  const t = timers.find((x) => x.id === id);
  if (t && !t.cleared && !t.fired) {
    t.cleared = true;
    clearTimeoutCount++;
  }
}
function advanceTimers(ms) {
  fakeNow += ms;
  while (true) {
    const ready = timers.filter((t) => !t.cleared && !t.fired && t.due <= fakeNow);
    if (!ready.length) break;
    ready.sort((a, b) => a.due - b.due || a.id - b.id);
    const t = ready[0];
    t.fired = true;
    t.fn();
  }
}

// ---------------------------------------------------------------- DOM stub
function unescapeAttr(s) {
  return String(s).replace(/&quot;/g, '"').replace(/&amp;/g, '&').replace(/&lt;/g, '<').replace(/&gt;/g, '>');
}

function El(tag) {
  this.tagName = String(tag || 'div').toUpperCase();
  this.className = '';
  this.dataset = {};
  this.children = [];
  this._html = '';
  this._text = '';
  this.style = {};
  this.title = '';
  this.type = '';
  this.tabIndex = this.tagName === 'BUTTON' ? 0 : -1;
  this.listeners = {};
  this.attrs = {};
  this.parent = null;
  this.offsetWidth = 180;
  this.offsetHeight = 140;
  this.scrolledIntoView = 0;
  Object.defineProperty(this, 'firstChild', { get() { return this.children[0] || null; } });
  Object.defineProperty(this, 'classList', {
    get() {
      const self = this;
      return {
        contains(c) { return self.className.split(/\s+/).includes(c); },
        add(c) { if (!this.contains(c)) self.className = (self.className + ' ' + c).trim(); },
        remove(c) { self.className = self.className.split(/\s+/).filter((x) => x && x !== c).join(' '); },
        toggle(c, on) { if (on) this.add(c); else this.remove(c); }
      };
    }
  });
  Object.defineProperty(this, 'innerHTML', {
    get() { return this._html; },
    set(v) {
      this._html = String(v);
      this.children = [];
      parseQuestHostHTML(this, this._html);
    }
  });
  Object.defineProperty(this, 'textContent', {
    get() { return this._text; },
    set(v) { this._text = String(v); }
  });
}

El.prototype.appendChild = function (c) {
  c.parent = this;
  this.children.push(c);
  return c;
};
El.prototype.removeChild = function (c) {
  this.children = this.children.filter((x) => x !== c);
  if (c.parent === this) c.parent = null;
  return c;
};
El.prototype.contains = function (n) {
  for (; n; n = n.parent) if (n === this) return true;
  return false;
};
El.prototype.addEventListener = function (ev, fn) {
  (this.listeners[ev] = this.listeners[ev] || []).push(fn);
};
El.prototype.setAttribute = function (k, v) {
  this.attrs[k] = String(v);
  if (k === 'class') this.className = String(v);
  if (k === 'tabindex') this.tabIndex = Number(v);
};
El.prototype.getAttribute = function (k) {
  return Object.prototype.hasOwnProperty.call(this.attrs, k) ? this.attrs[k] : null;
};
El.prototype.removeAttribute = function (k) {
  delete this.attrs[k];
};
El.prototype.getBoundingClientRect = function () {
  return { left: 30, top: 60, right: 230, bottom: 108, width: 200, height: 48 };
};
El.prototype.focus = function () {
  document.activeElement = this;
};
El.prototype.scrollIntoView = function () {
  this.scrolledIntoView++;
};

function matchesSelector(el, sel) {
  return sel.split(',').some((part) => {
    part = part.trim();
    const m = part.match(/^([a-z]*)?((?:\.[a-z0-9_-]+)*)((?:\[[a-z0-9_-]+(?:="[^"]*")?\])*)$/i);
    if (!m) return false;
    const tag = m[1];
    const classes = m[2] ? m[2].split('.').filter(Boolean) : [];
    const attrStr = m[3] || '';
    if (tag && el.tagName !== tag.toUpperCase()) return false;
    const elClasses = el.className.split(/\s+/).filter(Boolean);
    for (const c of classes) if (!elClasses.includes(c)) return false;
    const reAttr = /\[([a-z0-9_-]+)(?:="([^"]*)")?\]/gi;
    let am;
    while ((am = reAttr.exec(attrStr))) {
      const val = el.getAttribute(am[1]);
      if (val === null) return false;
      if (am[2] !== undefined && val !== am[2]) return false;
    }
    return true;
  });
}

El.prototype.querySelectorAll = function (sel) {
  const out = [];
  const walk = (n) => {
    for (const c of n.children) {
      if (matchesSelector(c, sel)) out.push(c);
      walk(c);
    }
  };
  walk(this);
  return out;
};
El.prototype.querySelector = function (sel) {
  return this.querySelectorAll(sel)[0] || null;
};
El.prototype.closest = function (sel) {
  for (let cur = this; cur; cur = cur.parent) {
    if (matchesSelector(cur, sel)) return cur;
  }
  return null;
};

// Minimal parser for renderQuests() HTML output so querySelectorAll works on real markup.
function parseQuestHostHTML(host, str) {
  const tokenRe = /<button([^>]*)>([\s\S]*?)<\/button>|<div([^>]*)>([\s\S]*?)<\/div>/g;
  let m;
  while ((m = tokenRe.exec(str))) {
    const isBtn = m[1] !== undefined;
    const attrStr = isBtn ? m[1] : m[3];
    const inner = isBtn ? m[2] : m[4];
    const el = new El(isBtn ? 'button' : 'div');
    attrStr.replace(/([a-z0-9_-]+)="([^"]*)"/gi, (_, k, v) => {
      el.setAttribute(k, unescapeAttr(v));
    });
    const nameMatch = /<span class="qname">([^<]*)<\/span>/.exec(inner);
    if (nameMatch) {
      const qn = new El('span');
      qn.className = 'qname';
      qn.textContent = unescapeAttr(nameMatch[1]);
      el.appendChild(qn);
    }
    const moreMatch = /<button([^>]*class="qhint-more"[^>]*)>([^<]*)<\/button>/.exec(inner);
    if (moreMatch) {
      const mb = new El('button');
      moreMatch[1].replace(/([a-z0-9_-]+)="([^"]*)"/gi, (_, k, v) => {
        mb.setAttribute(k, unescapeAttr(v));
      });
      mb.textContent = unescapeAttr(moreMatch[2]);
      el.appendChild(mb);
    }
    host.appendChild(el);
  }
}

const docListeners = {};
const body = new El('body');
const host = new El('div');
host.setAttribute('id', 'quests-list');
body.appendChild(host);

const questTabsBar = new El('div');
questTabsBar.setAttribute('id', 'quest-tabs');
['active', 'repeat', 'done'].forEach((t) => {
  const b = new El('button');
  b.className = 'subtab' + (t === 'active' ? ' active' : '');
  b.setAttribute('data-qtab', t);
  b.setAttribute('aria-pressed', t === 'active' ? 'true' : 'false');
  b.textContent = t;
  questTabsBar.appendChild(b);
});
body.appendChild(questTabsBar);

let coarsePointer = false;
let touchOnlyPointer = false;
let longPressCallback = null;
let mapWhereCalls = 0;
let questMarkerCalls = [];

global.document = {
  body,
  activeElement: null,
  documentElement: { clientWidth: 800, clientHeight: 600 },
  createElement: (t) => new El(t),
  getElementById: (id) => {
    if (id === 'quests-list') return host;
    if (id === 'quest-tabs') return questTabsBar;
    return new El('div');
  },
  querySelector: (sel) => body.querySelector(sel),
  querySelectorAll: (sel) => body.querySelectorAll(sel),
  addEventListener: (ev, fn) => { (docListeners[ev] = docListeners[ev] || []).push(fn); },
  removeEventListener: (ev, fn) => { docListeners[ev] = (docListeners[ev] || []).filter((f) => f !== fn); },
};
global.window = {
  addEventListener: () => {},
  removeEventListener: () => {},
  innerWidth: 800,
  innerHeight: 600,
  matchMedia: (q) => ({
    matches: (q === '(pointer: coarse)' && coarsePointer) ||
             (q === '(hover: none) and (pointer: coarse)' && touchOnlyPointer)
  }),
  QuestTabs: require(path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'static', 'js', 'questtabs.js')),
  LongPress: {
    attach(doc, sel, cb) {
      if (sel === '.qrow[data-quest-id]') longPressCallback = cb;
    }
  }
};
global.LongPress = global.window.LongPress;
global.setTimeout = fakeSetTimeout;
global.clearTimeout = fakeClearTimeout;
global.GMCPStructs = {};
global.gr = { setQuestMarker: (m) => questMarkerCalls.push(m), rooms: new Map() };
global.updateMapWhere = () => { mapWhereCalls++; };
global.companionGlue = null;
global.inGame = true;
global.menuOpen = false;
global.textInput = { type: 'text' };
global.setAsideHeld = false;
global.inputQueueFull = false;

const sent = [];
global.SendGMCP = (mod, payload) => sent.push({ mod, payload });
const noop = () => {};
for (const name of ['appendGameText', 'updateMapPanelTitle']) global[name] = noop;

// eslint-disable-next-line no-eval
(0, eval)([
  extractCtxMenu(html),
  funcSrc(html, 'function escapeHTML('),
  funcSrc(html, 'function isTouchActivation('),
  funcSrc(html, 'function canSendLiveConditionCommand('),
  'var canSendLivePanelCommand = canSendLiveConditionCommand;',
  funcSrc(html, 'function renderQuests('),
  funcSrc(html, 'function writeQuestsHTML('),
  funcSrc(html, 'function updateQuestTabs('),
  funcSrc(html, 'function resetQuestsPanelState('),
].join('\n'));

let fails = 0;
function check(name, cond, detail) {
  if (cond) console.log('  PASS  ' + name);
  else { fails++; console.log('  FAIL  ' + name + '\n          ' + (detail || '')); }
}

// Load quest-ctx IIFE
let loadErr = '';
try {
  if (!menuSrc) throw new Error('quest context menu block markers not found in webclient-pure.html');
  // eslint-disable-next-line no-eval
  (0, eval)(menuSrc);
} catch (err) { loadErr = String(err); }
check('the quest context menu block loads', !loadErr, loadErr);

function fireDoc(evName, ev) {
  (docListeners[evName] || []).slice().forEach((fn) => fn(ev));
}
function menuEl() { return body.children.find((c) => /(^| )quest-ctx( |$)/.test(c.className)) || null; }
function menuRows() {
  const m = menuEl();
  return m ? m.querySelectorAll('button.ctx-row') : [];
}
function menuRow(label) {
  return menuRows().find((c) => c.textContent === label) || null;
}
function rightClick(row) {
  let prevented = false;
  const target = row ? (row.querySelector('.qname') || row) : new El('span');
  const ev = { target, clientX: 50, clientY: 70, preventDefault: () => { prevented = true; } };
  fireDoc('contextmenu', ev);
  return prevented;
}
function clickEl(el, extra) {
  const ev = Object.assign({ stopPropagation: noop, preventDefault: noop, target: el, clientX: 50, clientY: 70, detail: 1 }, extra || {});
  // Simulate capture-phase document click (CtxMenu outside-click) first, then target click.
  fireDoc('click', ev);
  (el.listeners.click || []).slice().forEach((fn) => fn(ev));
}
function keydownEl(el, key, extra) {
  let prevented = false;
  const ev = Object.assign({ key, shiftKey: false, target: el, preventDefault: () => { prevented = true; } }, extra || {});
  fireDoc('keydown', ev);
  (el.listeners.keydown || []).slice().forEach((fn) => fn(ev));
  return prevented;
}

const LONG_HINT = 'A'.repeat(210);
const BASE_QUESTS = () => [
  { id: 42, name: 'The Hunt', abandonable: true, focused: true, hint: LONG_HINT, guide: 'head north' },
  { id: 28, name: 'Waking to Gaius', abandonable: false, focused: false, hint: 'Speak to Gaius.', guide: 'head east' },
  { id: 35, name: 'Quiet Errand', abandonable: true, focused: false, hint: '' },
  { id: 54, name: 'Back to the Forge', repeatable: true, status: 'ready' },
  { id: 61, name: 'The Old Debt', status: 'done' },
];

global.GMCPStructs = { Char: { Quests: BASE_QUESTS() } };
renderQuests();

console.log('SCENARIO 1: semantic <button class="qrow">, menu order, initial focus on Focus, non-abandonable');
const row42 = host.querySelector('.qrow[data-quest-id="42"]');
const row28 = host.querySelector('.qrow[data-quest-id="28"]');
const row35 = host.querySelector('.qrow[data-quest-id="35"]');
check('active row 42 is a semantic <button class="qrow">', row42 && row42.tagName === 'BUTTON', row42 && row42.tagName);
check('active row 42 carries data-abandonable="1"', row42 && row42.getAttribute('data-abandonable') === '1');
check('active row 28 carries data-abandonable="0"', row28 && row28.getAttribute('data-abandonable') === '0');
check('focused .qhint carries data-quest-id="42"', !!host.querySelector('.qhint[data-quest-id="42"]'));

check('right click on focused row 42 is intercepted', rightClick(row42) === true);
const r42 = menuRows();
check('focused quest menu omits redundant Hint and has Abandon, Focus',
  r42.length === 2 && r42[0].textContent === 'Abandon' && r42[1].textContent === 'Focus',
  r42.map((x) => x.textContent).join(', '));
check('initial focus lands on Focus (safe default, not Abandon)', document.activeElement === r42[1], document.activeElement && document.activeElement.textContent);
check('header names the quest safely', menuEl().children[0].textContent === 'The Hunt');
check('menu carries aria-labelledby="quest-ctx-hdr" and separator carries role="separator"',
  menuEl().getAttribute('aria-labelledby') === 'quest-ctx-hdr' &&
  menuEl().children[0].id === 'quest-ctx-hdr' &&
  menuEl().querySelector('.ctx-sep').getAttribute('role') === 'separator');

console.log('SCENARIO 2: armed two-step Abandon & closure single-submit guard');
sent.length = 0;
clickEl(menuRow('Abandon'));
check('clicking Abandon sends nothing yet', sent.length === 0, JSON.stringify(sent));
check('confirm header names the quest', menuEl().children[0].textContent === 'Abandon "The Hunt"?', menuEl().children[0].textContent);
const confirmBtn = menuRow('Confirm abandon');
const cancelBtn = menuRow('Cancel');
check('Confirm abandon is row 1 (top) and Cancel is row 2 (bottom)',
  menuRows()[0] === confirmBtn && menuRows()[1] === cancelBtn);
check('focus moves to Cancel (never Confirm abandon)', document.activeElement === cancelBtn);
check('Cancel carries data-local-action="1"', cancelBtn.getAttribute('data-local-action') === '1');
check('Confirm abandon starts unarmed (ctx-disabled + aria-disabled)',
  confirmBtn.classList.contains('ctx-disabled') && confirmBtn.getAttribute('aria-disabled') === 'true');
clickEl(confirmBtn);
check('immediate double-tap before 350ms sends nothing', sent.length === 0, JSON.stringify(sent));
advanceTimers(349);
clickEl(confirmBtn);
check('tap at 349ms still sends nothing', sent.length === 0, JSON.stringify(sent));
advanceTimers(1);
check('at 350ms Confirm abandon arms (ctx-disabled removed)',
  !confirmBtn.classList.contains('ctx-disabled') && confirmBtn.getAttribute('aria-disabled') === null);
clickEl(confirmBtn);
check('clicking armed Confirm abandon sends Char.Quests.Abandon {id:42}',
  sent.length === 1 && sent[0].mod === 'Char.Quests.Abandon' && sent[0].payload.id === 42, JSON.stringify(sent));
check('menu closes after Confirm abandon', menuEl().style.display === 'none');
clickEl(confirmBtn);
check('second click on stale Confirm abandon reference is ignored (closure confirmed)', sent.length === 1, JSON.stringify(sent));

// Cancel clears arming timer and restores focus
rightClick(row42);
const clearsBefore = clearTimeoutCount;
clickEl(menuRow('Abandon'));
clickEl(menuRow('Cancel'));
check('Cancel clears pending arming timer', clearTimeoutCount > clearsBefore);
check('Cancel sends nothing and restores focus to row 42', sent.length === 1 && document.activeElement === row42);

// Non-abandonable quest
rightClick(row28);
const ab28 = menuRow('Abandon');
check('non-abandonable Abandon carries ctx-disabled & tooltip',
  ab28 && ab28.classList.contains('ctx-disabled') && ab28.title === 'Nobody would take this back from you. It has to be finished.');
sent.length = 0;
clickEl(ab28);
check('clicking disabled Abandon does not enter confirm view or send GMCP', !menuRow('Confirm abandon') && sent.length === 0);
window.CtxMenu.cancelActive({ restoreFocus: false });

console.log('SCENARIO 3: complete Hint / Hide hint state table');
// Empty hint disabled
rightClick(row35);
check('empty hint renders Hint disabled', menuRow('Hint').classList.contains('ctx-disabled'));
clickEl(menuRow('Hint'));
check('clicking disabled Hint does not reveal .qhint for 35', !host.querySelector('.qhint[data-quest-id="35"]'));
window.CtxMenu.cancelActive({ restoreFocus: false });

// Non-focused quest with hint: Hint -> reveals .qhint without destination mark, scrolls into view; re-open -> Hide hint
rightClick(row28);
const r28Rows = menuRows();
check('unfocused quest menu has 3 button rows in order Abandon, Hint, Focus',
  r28Rows.length === 3 && r28Rows[0].textContent === 'Abandon' && r28Rows[1].textContent === 'Hint' && r28Rows[2].textContent === 'Focus',
  r28Rows.map((x) => x.textContent).join(', '));
check('Hint carries data-local-action="1"', r28Rows[1].getAttribute('data-local-action') === '1');
clickEl(menuRow('Hint'));
check('clicking Hint closes menu and renders .qhint[data-quest-id="28"]',
  menuEl().style.display === 'none' && !!host.querySelector('.qhint[data-quest-id="28"]'));
check('non-focused revealed .qhint omits destination mark', host.innerHTML.indexOf('head east') === -1);
check('non-focused revealed .qhint was scrolled into view', host.querySelector('.qhint[data-quest-id="28"]').scrolledIntoView > 0);
rightClick(host.querySelector('.qrow[data-quest-id="28"]'));
check('re-opening menu on hint-shown unfocused quest shows Hide hint', !!menuRow('Hide hint'));
clickEl(menuRow('Hide hint'));
check('Hide hint removes .qhint[data-quest-id="28"]', !host.querySelector('.qhint[data-quest-id="28"]'));

// Focusing clears hintShown[28] and omits Hint from menu
renderQuests.hintShown = { 28: true };
global.GMCPStructs.Char.Quests[0].focused = false;
global.GMCPStructs.Char.Quests[1].focused = true;
renderQuests();
check('focusing quest 28 clears hintShown[28]', !renderQuests.hintShown[28]);

// Restore base quests; focused quest 42 omits Hint because its hint is already inline
global.GMCPStructs = { Char: { Quests: BASE_QUESTS() } };
renderQuests();
rightClick(host.querySelector('.qrow[data-quest-id="42"]'));
check('focused quest omits Hint from action menu', !menuRow('Hint'));
window.CtxMenu.cancelActive({ restoreFocus: false });

console.log('SCENARIO 4: command gating (initial, TOCTOU, transient queue-full)');
global.inGame = false;
rightClick(host.querySelector('.qrow[data-quest-id="42"]'));
check('when inGame=false, Focus and Abandon render disabled',
  menuRow('Focus').classList.contains('ctx-disabled') && menuRow('Abandon').classList.contains('ctx-disabled'));
sent.length = 0;
clickEl(menuRow('Focus'));
clickEl(menuRow('Abandon'));
check('when inGame=false, Focus and Abandon send nothing', sent.length === 0 && !menuRow('Confirm abandon'));
window.CtxMenu.cancelActive({ restoreFocus: false });
global.inGame = true;

// TOCTOU: arm Confirm abandon while live, then set menuOpen=true before clicking
rightClick(host.querySelector('.qrow[data-quest-id="42"]'));
clickEl(menuRow('Abandon'));
advanceTimers(350);
global.menuOpen = true;
sent.length = 0;
clickEl(menuRow('Confirm abandon'));
check('TOCTOU menuOpen=true blocks Confirm abandon at click time', sent.length === 0);
global.menuOpen = false;
window.CtxMenu.cancelActive({ restoreFocus: false });

// Transient inputQueueFull at 350ms arm tick does not deadlock once queue drains,
// AND opening while inputQueueFull=true does not bake static ctx-disabled (CAR A-005).
global.inputQueueFull = true;
rightClick(host.querySelector('.qrow[data-quest-id="42"]'));
check('opening while inputQueueFull=true does not bake static ctx-disabled onto Focus/Abandon',
  !menuRow('Focus').classList.contains('ctx-disabled') && !menuRow('Abandon').classList.contains('ctx-disabled'));
global.inputQueueFull = false;
clickEl(menuRow('Abandon'));
global.inputQueueFull = true;
advanceTimers(350);
sent.length = 0;
clickEl(menuRow('Confirm abandon'));
check('while inputQueueFull=true, Confirm abandon is blocked at click time', sent.length === 0);
global.inputQueueFull = false;
clickEl(menuRow('Confirm abandon'));
check('after transient inputQueueFull drains, Confirm abandon succeeds without deadlock',
  sent.length === 1 && sent[0].mod === 'Char.Quests.Abandon');

// Password prompt (textInput.type === 'password') prevents arming at 350ms (CAR A-005)
rightClick(host.querySelector('.qrow[data-quest-id="42"]'));
clickEl(menuRow('Abandon'));
global.textInput.type = 'password';
advanceTimers(350);
check('textInput.type=password keeps Confirm abandon unarmed and ctx-disabled at 350ms',
  menuRow('Confirm abandon').classList.contains('ctx-disabled'));
global.textInput.type = 'text';
sent.length = 0;
clickEl(menuRow('Confirm abandon'));
check('Confirm abandon that failed to arm at 350ms stays blocked even after password clears', sent.length === 0);
window.CtxMenu.cancelActive({ restoreFocus: false });

console.log('SCENARIO 5: hybrid pointer routing, keyboard Shift+F10/ContextMenu, tap-to-toggle');
const r28 = host.querySelector('.qrow[data-quest-id="28"]');
sent.length = 0;
clickEl(r28, { pointerType: 'mouse', detail: 1 });
check('mouse click sends Char.Quests.Focus immediately',
  sent.length === 1 && sent[0].mod === 'Char.Quests.Focus' && sent[0].payload.id === 28);
sent.length = 0;
clickEl(r28, { pointerType: '', detail: 0 });
check('keyboard click (detail=0) sends Char.Quests.Focus immediately',
  sent.length === 1 && sent[0].mod === 'Char.Quests.Focus' && sent[0].payload.id === 28);

sent.length = 0;
clickEl(r28, { pointerType: 'touch', detail: 1 });
check('touch tap opens quest-ctx instead of sending Focus',
  sent.length === 0 && menuEl().style.display === 'block');
fireDoc('pointerdown', { target: r28 });
clickEl(r28, { pointerType: 'touch', detail: 1 });
check('second touch tap on same row toggles menu closed', menuEl().style.display === 'none');

coarsePointer = true;
clickEl(r28, { pointerType: '', detail: 1 });
check('empty pointerType with detail=1 on coarse pointer opens menu', menuEl().style.display === 'block');
window.CtxMenu.cancelActive({ restoreFocus: false });

// Mobile screen-reader activation (detail=0, clientX/Y=0) on touch-only opens menu anchored to row rect (CAR A-001/A-006)
touchOnlyPointer = true;
clickEl(r28, { pointerType: '', detail: 0, clientX: 0, clientY: 0 });
check('mobile screen-reader detail=0 on touch-only opens quest-ctx anchored to row rect (not 4px, 4px)',
  menuEl().style.display === 'block' && menuEl().style.left === '130px' && menuEl().style.top === '108px',
  menuEl().style.left + ',' + menuEl().style.top);
window.CtxMenu.cancelActive({ restoreFocus: false });
touchOnlyPointer = false;
coarsePointer = false;

// Desktop left-click on triggering row dismisses open quest-ctx (CAR A-004)
rightClick(r28);
check('quest-ctx open before desktop left-click', menuEl().style.display === 'block');
clickEl(r28, { pointerType: 'mouse', detail: 1 });
check('desktop left-click on triggering row dismisses quest-ctx', menuEl().style.display === 'none');

// Keyboard Shift+F10 produces finite coordinates and suppresses paired contextmenu
keydownEl(r28, 'F10', { shiftKey: true });
check('Shift+F10 opens menu with finite coordinates (never NaNpx)',
  menuEl().style.display === 'block' && menuEl().style.left !== 'NaNpx' && menuEl().style.top !== 'NaNpx');
rightClick(r28);
check('paired contextmenu right after Shift+F10 does not toggle-close menu', menuEl().style.display === 'block');
fireDoc('pointerdown', { target: body });
rightClick(r28);
check('repeat desktop right-click keeps menu open (reopens, never toggle-closes)', menuEl().style.display === 'block');
window.CtxMenu.cancelActive({ restoreFocus: false });

console.log('SCENARIO 6: gesture-anchored LongPress suppression');
check('LongPress attached to .qrow[data-quest-id]', typeof longPressCallback === 'function');
longPressCallback(40, 80, r28);
check('LongPress opens quest-ctx', menuEl().style.display === 'block');
advanceTimers(1200); // sustained hold >500ms
rightClick(r28);
clickEl(r28, { pointerType: 'touch', detail: 1 });
check('trailing contextmenu and click after sustained >1s LongPress do not close menu', menuEl().style.display === 'block');
fireDoc('pointerdown', { target: r28 });
clickEl(r28, { pointerType: 'touch', detail: 1 });
check('after next pointerdown, tapping same row toggles menu closed normally', menuEl().style.display === 'none');

console.log('SCENARIO 7: Quest A -> Quest B switch, live re-render sync, CtxMenu isolation');
const r42a = host.querySelector('.qrow[data-quest-id="42"]');
rightClick(r42a);
clickEl(menuRow('Abandon')); // arms timer on Quest 42
const clearsBeforeSwitch = clearTimeoutCount;
rightClick(r28); // direct switch to Quest 28
check('direct Quest A -> Quest B switch clears Quest A arming timer and aria-expanded',
  clearTimeoutCount > clearsBeforeSwitch && r42a.getAttribute('aria-expanded') === null && r28.getAttribute('aria-expanded') === 'true');
check('Quest B menu is open with Quest B header', menuEl().children[0].textContent === 'Waking to Gaius');

// Live re-render with unchanged snapshot keeps menu open and updates trigger
global.GMCPStructs.Char.Quests[1].completion = 50;
renderQuests();
check('live re-render with unchanged snapshot keeps menu open', menuEl().style.display === 'block');
check('live re-render restores aria-expanded on replacement row',
  host.querySelector('.qrow[data-quest-id="28"]').getAttribute('aria-expanded') === 'true');

// Changing hint text cancels stale menu and restores focus when focus was inside menu (CAR A-002)
global.GMCPStructs.Char.Quests[1].hint = 'Updated step hint.';
renderQuests();
check('changing quest hint text cancels stale menu and restores focus to row 28',
  menuEl().style.display === 'none' && document.activeElement && document.activeElement.getAttribute('data-quest-id') === '28');

// Cross-panel isolation: fake inv-ctx open in CtxMenu is not clobbered by renderQuests or resetQuestsPanelState
const fakeInvMenu = new El('div');
fakeInvMenu.className = 'inv-ctx ctx-menu';
body.appendChild(fakeInvMenu);
window.CtxMenu.openMenu(fakeInvMenu, 20, 20, {});
renderQuests();
check('renderQuests does not clobber another panel active in CtxMenu', window.CtxMenu.isActiveMenu(fakeInvMenu) === true);

console.log('SCENARIO 8: focus preservation and resetQuestsPanelState');
window.CtxMenu.cancelActive({ restoreFocus: false });
const focusRow = host.querySelector('.qrow[data-quest-id="28"]');
focusRow.focus();
global.GMCPStructs.Char.Quests[1].completion = 75;
renderQuests();
check('focused .qrow retains focus across renderQuests DOM replacement',
  document.activeElement && document.activeElement.getAttribute('data-quest-id') === '28');

const outsideInput = new El('input');
outsideInput.focus();
global.GMCPStructs.Char.Quests[1].completion = 80;
renderQuests();
check('focus outside #quests-list is never stolen by renderQuests', document.activeElement === outsideInput);

renderQuests.hintShown = { 28: true };
renderQuests.hintOpen = { 42: true };
renderQuests.tab = 'done';
window.CtxMenu.openMenu(fakeInvMenu, 20, 20, {});
const mapWhereBefore = mapWhereCalls;
questMarkerCalls.length = 0;
resetQuestsPanelState();
check('resetQuestsPanelState clears Quests, hintShown, hintOpen, resets tab=active, re-renders empty, and clears map destination/marker (CAR A-003)',
  !global.GMCPStructs.Char.Quests && Object.keys(renderQuests.hintShown).length === 0 &&
  Object.keys(renderQuests.hintOpen).length === 0 && renderQuests.tab === 'active' &&
  host.innerHTML.indexOf('quests-empty') !== -1 &&
  mapWhereCalls > mapWhereBefore && questMarkerCalls.length === 1 && questMarkerCalls[0] === null);
check('resetQuestsPanelState does not clobber another active CtxMenu', window.CtxMenu.isActiveMenu(fakeInvMenu) === true);
window.CtxMenu.cancelActive({ restoreFocus: false });

console.log('SCENARIO 9: Repeat and Completed tabs remain read-only');
global.GMCPStructs = { Char: { Quests: BASE_QUESTS() } };
renderQuests.tab = 'repeat';
renderQuests();
const rep = host.querySelector('.qrepeatrow[data-quest-id="54"]');
check('Repeat row exists and right-click is not intercepted', !!rep && rightClick(rep) === false);
renderQuests.tab = 'done';
renderQuests();
const doneRow = host.querySelector('.qdonerow[data-quest-id="61"]');
check('Completed row exists and right-click is not intercepted', !!doneRow && rightClick(doneRow) === false);

console.log(fails === 0 ? '\nALL CHECKS PASSED' : '\n' + fails + ' CHECK(S) FAILED');
process.exit(fails ? 1 : 0);
