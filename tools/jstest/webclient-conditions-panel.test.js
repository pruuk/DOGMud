'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const PAGE = fs.readFileSync(
    path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'webclient-pure.html'),
    'utf8'
);

function funcSrc(name) {
    const start = PAGE.indexOf('function ' + name + '(');
    if (start < 0) throw new Error('not found in webclient-pure.html: function ' + name);
    let depth = 0;
    for (let i = PAGE.indexOf('{', start); i < PAGE.length; i++) {
        if (PAGE[i] === '{') depth++;
        else if (PAGE[i] === '}' && --depth === 0) return PAGE.slice(start, i + 1);
    }
    throw new Error('unbalanced braces for function ' + name);
}

// Parse <button ...> tags out of rendered HTML into lightweight mock nodes
// with dataset, attributes, and focus() tracking.
function parseButtons(html, container) {
    const btns = [];
    const re = /<button\b([^>]*)>([\s\S]*?)<\/button>/g;
    let m;
    while ((m = re.exec(html)) !== null) {
        const attrStr = m[1];
        const inner = m[2];
        const attrs = {};
        const dataset = {};
        const attrRe = /([a-zA-Z0-9_-]+)="([^"]*)"/g;
        let am;
        while ((am = attrRe.exec(attrStr)) !== null) {
            const k = am[1];
            const v = am[2]
                .replace(/&quot;/g, '"')
                .replace(/&#39;/g, "'")
                .replace(/&lt;/g, '<')
                .replace(/&gt;/g, '>')
                .replace(/&amp;/g, '&');
            attrs[k] = v;
            if (k.startsWith('data-')) {
                const camel = k.slice(5).replace(/-([a-z])/g, (_, c) => c.toUpperCase());
                dataset[camel] = v;
            }
        }
        const btn = {
            tagName: 'BUTTON',
            attrs,
            dataset,
            innerHTML: inner,
            className: attrs.class || '',
            closest(sel) {
                if (sel === '[data-cond-tab]' && 'condTab' in dataset) return btn;
                if (sel === '[data-cond-key]' && 'condKey' in dataset) return btn;
                if (sel === '[data-cond-action]' && 'condAction' in dataset) return btn;
                return null;
            },
            focus() { container._doc.activeElement = btn; }
        };
        btns.push(btn);
    }
    return btns;
}

function makeHarness(gmcp, opts = {}) {
    const sentGMCP = [];
    const sentCmds = [];
    const openedTriggers = [];
    const openedAliases = [];
    const toggledTriggers = [];

    const doc = {
        activeElement: null,
        getElementById(id) {
            return id === 'status-conditions' ? container : null;
        }
    };

    const container = {
        id: 'status-conditions',
        _doc: doc,
        _html: '',
        _buttons: [],
        get innerHTML() { return this._html; },
        set innerHTML(v) {
            this._html = String(v);
            this._buttons = parseButtons(this._html, this);
        },
        contains(el) {
            return el === this || this._buttons.includes(el);
        },
        querySelectorAll(sel) {
            if (sel === 'button') return this._buttons;
            return [];
        },
        focus() { doc.activeElement = this; }
    };

    const createdTriggers = [];
    const win = {
        AutomationBridge: {
            findConditionRenewTrigger(cond) {
                if (!cond || !cond.renewable || !(cond.id > 0)) return null;
                const list = ((gmcp.Char || {}).Automation || {}).triggers || [];
                const key = String(cond.id);
                for (let i = 0; i < list.length; i++) {
                    if (list[i] && list[i].source === 'condition-ended' && list[i].key === key) {
                        return list[i];
                    }
                }
                return null;
            },
            createConditionRenewTrigger(condId) { createdTriggers.push(condId); },
            toggleTriggerEnabled(id) { toggledTriggers.push(id); },
            openTrigger(o) { openedTriggers.push(o); },
            openAlias(o) { openedAliases.push(o); }
        }
    };

    let inputQueueFull = !!opts.inputQueueFull;
    const factory = new Function(
        'document', 'window', 'GMCPStructs', 'SendGMCP', 'playerSend',
        [
            'var inputQueueFull = false;',
            'var inGame = true;',
            'var textInput = { type: "text" };',
            'var setAsideHeld = false;',
            funcSrc('escapeHTML'),
            funcSrc('charDisplayName'),
            funcSrc('conditionsViewItems'),
            funcSrc('renderConditionsPanel'),
            funcSrc('canSendLiveConditionCommand'),
            funcSrc('resetConditionsPanelState'),
            funcSrc('handleConditionsPanelClick'),
            funcSrc('updateStatusPanel'),
            'return { setQueueFull: function(v){ inputQueueFull = !!v; }, setInGame: function(v){ inGame = !!v; }, setPasswordMode: function(v){ textInput.type = v ? "password" : "text"; }, setSetAside: function(v){ setAsideHeld = !!v; }, conditionsViewItems, renderConditionsPanel, resetConditionsPanelState, handleConditionsPanelClick, updateStatusPanel };'
        ].join('\n')
    );

    const fns = factory(
        doc, win, gmcp,
        (mod, payload) => sentGMCP.push({ mod, payload }),
        (line) => { sentCmds.push(line); return true; }
    );
    fns.setQueueFull(inputQueueFull);

    return {
        doc, container, win, fns,
        sentGMCP, sentCmds, createdTriggers, openedTriggers, openedAliases, toggledTriggers,
        clickButton(pred) {
            const btn = container._buttons.find(pred);
            assert.ok(btn, 'expected button to exist in rendered panel');
            doc.activeElement = btn;
            fns.handleConditionsPanelClick({ target: btn });
            return btn;
        }
    };
}

test('Active tab: renewable condition without trigger, collapse, and tab ARIA/focus', () => {
    const gmcp = {
        Char: {
            Info: { name: 'Aldric', race: 'Human', class: 'Cleric' },
            Conditions: {
                Ward: {
                    id: 119, name: 'Ward', description: 'Steadfast shield.',
                    duration: 'extended', duration_cur: 48, duration_max: 60,
                    affects: { armor: 15 }, renewable: true, renew_cmd: 'cast ward'
                }
            },
            Automation: { triggers: [] }
        }
    };
    const h = makeHarness(gmcp);
    h.fns.updateStatusPanel();

    // Tab ARIA roles and collapsed chip omits aria-controls (BAR A-004).
    assert.match(h.container.innerHTML, /role="tablist"/);
    const activeTab = h.container._buttons.find(b => b.dataset.condTab === 'active');
    const recentTab = h.container._buttons.find(b => b.dataset.condTab === 'recent');
    assert.equal(activeTab.attrs.role, 'tab');
    assert.equal(activeTab.attrs['aria-selected'], 'true');
    assert.equal(recentTab.attrs['aria-selected'], 'false');

    const chip = h.container._buttons.find(b => b.dataset.condKey === 'Ward');
    assert.equal(chip.attrs['aria-expanded'], 'false');
    assert.equal(chip.attrs['aria-controls'], undefined);

    // Clicking chip expands .cond-detail with all renewable actions.
    h.clickButton(b => b.dataset.condKey === 'Ward');
    const expandedChip = h.container._buttons.find(b => b.dataset.condKey === 'Ward');
    assert.equal(expandedChip.attrs['aria-expanded'], 'true');
    assert.equal(expandedChip.attrs['aria-controls'], 'cond-detail-card');
    assert.match(h.container.innerHTML, /Steadfast shield\./);
    assert.match(h.container.innerHTML, /extended/);
    // Zero raw numeric leaks (duration_cur 48, duration_max 60, affects 15, id 119).
    const detailHtml = h.container.innerHTML.slice(h.container.innerHTML.indexOf('id="cond-detail-card"'));
    const detailText = detailHtml.replace(/<[^>]+>/g, ' ');
    assert.doesNotMatch(detailText, /\b(48|60|15|119)\b/);

    // Renew when it drops -> routes through AutomationBridge.createConditionRenewTrigger (CAR A-004).
    h.clickButton(b => b.dataset.condAction === 'renew-create');
    assert.deepEqual(h.createdTriggers, [119]);

    // Renew now -> sends command; blocked when inputQueueFull, !inGame, password prompt, or setAsideHeld (CAR A-004).
    h.clickButton(b => b.dataset.condAction === 'renew-now');
    assert.deepEqual(h.sentCmds, ['cast ward']);
    h.fns.setQueueFull(true);
    h.clickButton(b => b.dataset.condAction === 'renew-now');
    assert.deepEqual(h.sentCmds, ['cast ward']);
    h.fns.setQueueFull(false);
    h.fns.setInGame(false);
    h.clickButton(b => b.dataset.condAction === 'renew-now');
    assert.deepEqual(h.sentCmds, ['cast ward']);
    h.fns.setInGame(true);
    h.fns.setPasswordMode(true);
    h.clickButton(b => b.dataset.condAction === 'renew-now');
    assert.deepEqual(h.sentCmds, ['cast ward']);
    h.fns.setPasswordMode(false);
    h.fns.setSetAside(true);
    h.clickButton(b => b.dataset.condAction === 'renew-now');
    assert.deepEqual(h.sentCmds, ['cast ward']);
    h.fns.setSetAside(false);

    // New alias... -> prefills renew_cmd.
    h.clickButton(b => b.dataset.condAction === 'new-alias');
    assert.deepEqual(h.openedAliases, [{ name: '', cmd: 'cast ward' }]);

    // New trigger... -> status / include / Ward with empty thenCmds (R2, BAR A-003).
    h.clickButton(b => b.dataset.condAction === 'new-trigger');
    assert.equal(h.openedTriggers.length, 1);
    assert.deepEqual(h.openedTriggers[0].condition, { sourceKind: 'status', op: 'include', values: ['Ward'] });
    assert.equal(h.openedTriggers[0].thenCmds, '');

    // Clicking selected chip again collapses .cond-detail (R1).
    h.clickButton(b => b.dataset.condKey === 'Ward');
    assert.equal(h.container.innerHTML.indexOf('id="cond-detail-card"'), -1);
    const collapsedChip = h.container._buttons.find(b => b.dataset.condKey === 'Ward');
    assert.equal(collapsedChip.attrs['aria-expanded'], 'false');
    assert.equal(collapsedChip.attrs['aria-controls'], undefined);
});

test('Active tab: enabled vs disabled auto-renew trigger, chip/detail parity, and focus restore', () => {
    const gmcp = {
        Char: {
            Conditions: {
                Ward: { id: 119, name: 'Ward', description: 'Shield.', duration: 'extended', renewable: true, renew_cmd: 'cast ward' },
                GearWard: { id: 119, name: 'Gear Ward', description: 'Worn.', duration: 'sustained', renewable: false },
                'Bleeding#1': { id: 0, name: 'Bleeding (2)', description: 'Losing blood.', duration: 'briefly', renewable: false }
            },
            Automation: {
                triggers: [
                    { id: 7, source: 'condition-ended', key: '119', name: 'Renew Ward', thenCmds: 'cast ward', enabled: true, queueMode: 'back' }
                ]
            }
        }
    };
    const h = makeHarness(gmcp);
    h.fns.renderConditionsPanel();

    // Enabled trigger: renewable chip has cond-autorenew + sr-only; non-renewable sharing ID has neither.
    const wardChip = h.container._buttons.find(b => b.dataset.condKey === 'Ward');
    const gearChip = h.container._buttons.find(b => b.dataset.condKey === 'GearWard');
    assert.match(wardChip.className, /\bcond-autorenew\b/);
    assert.match(wardChip.innerHTML, /visually-hidden.*auto-renew on/);
    assert.doesNotMatch(gearChip.className, /\bcond-autorenew\b/);
    assert.doesNotMatch(gearChip.innerHTML, /auto-renew on/);

    // Select Ward -> Auto-renew: On (aria-pressed="true") + Edit in Automation.
    h.clickButton(b => b.dataset.condKey === 'Ward');
    const tog = h.container._buttons.find(b => b.dataset.condAction === 'renew-toggle');
    assert.equal(tog.attrs['aria-pressed'], 'true');
    assert.match(tog.innerHTML, /Auto-renew: On/);
    h.clickButton(b => b.dataset.condAction === 'renew-toggle');
    assert.deepEqual(h.toggledTriggers, [7]);

    h.clickButton(b => b.dataset.condAction === 'renew-edit');
    assert.equal(h.openedTriggers[0].id, 7);
    assert.equal(h.openedTriggers[0].source, 'condition-ended');

    // Simulate trigger disabled (enabled: false, BAR A-005): chip loses badge, detail shows Auto-renew: Off.
    gmcp.Char.Automation.triggers[0].enabled = false;
    h.doc.activeElement = h.container._buttons.find(b => b.dataset.condAction === 'renew-toggle');
    h.fns.renderConditionsPanel();
    const wardChipOff = h.container._buttons.find(b => b.dataset.condKey === 'Ward');
    assert.doesNotMatch(wardChipOff.className, /\bcond-autorenew\b/);
    assert.doesNotMatch(wardChipOff.innerHTML, /auto-renew on/);
    const togOff = h.container._buttons.find(b => b.dataset.condAction === 'renew-toggle');
    assert.equal(togOff.attrs['aria-pressed'], 'false');
    assert.match(togOff.innerHTML, /Auto-renew: Off/);
    // Focus stayed on the renew-toggle button across innerHTML rewrite.
    assert.equal(h.doc.activeElement, togOff);

    // Non-renewable stacked condition strips #1 for New trigger... and shows no renew actions.
    h.clickButton(b => b.dataset.condKey === 'Bleeding#1');
    assert.equal(h.container._buttons.find(b => b.dataset.condAction === 'renew-create'), undefined);
    assert.equal(h.container._buttons.find(b => b.dataset.condAction === 'renew-toggle'), undefined);
    assert.equal(h.container._buttons.find(b => b.dataset.condAction === 'new-alias'), undefined);
    h.clickButton(b => b.dataset.condAction === 'new-trigger');
    assert.deepEqual(h.openedTriggers[1].condition, { sourceKind: 'status', op: 'include', values: ['Bleeding'] });

    // Background push when focus is outside #status-conditions never steals focus.
    const externalInput = { id: 'command' };
    h.doc.activeElement = externalInput;
    delete gmcp.Char.Conditions['Bleeding#1'];
    h.fns.renderConditionsPanel();
    assert.equal(h.doc.activeElement, externalInput);
    assert.equal(h.container.innerHTML.indexOf('id="cond-detail-card"'), -1);
});

test('Recent tab: exact {id, name, description, renew_cmd} wire shape, focus restore, and exclude trigger (BAR A-001/A-004)', () => {
    const gmcp = {
        Char: {
            Conditions: {},
            RecentConditions: [
                { id: 80, name: 'Rallied', description: 'Steeled for battle.', renew_cmd: 'rally' }
            ],
            Automation: {
                triggers: [
                    { id: 9, source: 'condition-ended', key: '80', name: 'Renew Rallied', thenCmds: 'rally', enabled: true, queueMode: 'back' }
                ]
            }
        }
    };
    const h = makeHarness(gmcp);
    h.fns.renderConditionsPanel();

    // Switch to Recent tab; focus stays on the Recent tab button (BAR A-004).
    h.clickButton(b => b.dataset.condTab === 'recent');
    const recentTabAfter = h.container._buttons.find(b => b.dataset.condTab === 'recent');
    assert.equal(recentTabAfter.attrs['aria-selected'], 'true');
    assert.equal(h.doc.activeElement, recentTabAfter);

    // Recent item without wire 'renewable' property still gets cond-autorenew + Auto-renew: On (BAR A-001).
    const rChip = h.container._buttons.find(b => b.dataset.condKey === '80');
    assert.ok(rChip);
    assert.match(rChip.className, /\bcond-autorenew\b/);
    h.clickButton(b => b.dataset.condKey === '80');
    assert.match(h.container.innerHTML, /recently expired/);
    assert.ok(h.container._buttons.find(b => b.dataset.condAction === 'renew-toggle'));
    assert.ok(h.container._buttons.find(b => b.dataset.condAction === 'renew-edit'));

    // Renew now and New trigger (status / exclude) on Recent tab.
    h.clickButton(b => b.dataset.condAction === 'renew-now');
    assert.deepEqual(h.sentCmds, ['rally']);
    h.clickButton(b => b.dataset.condAction === 'new-trigger');
    assert.deepEqual(h.openedTriggers[0].condition, { sourceKind: 'status', op: 'exclude', values: ['Rallied'] });
    assert.equal(h.openedTriggers[0].thenCmds, '');

    // Empty RecentConditions renders empty state.
    gmcp.Char.RecentConditions = [];
    h.fns.renderConditionsPanel();
    assert.match(h.container.innerHTML, /No recently expired effects\./);

    // resetConditionsPanelState clears stale Conditions, RecentConditions, and selection (CAR A-004).
    gmcp.Char.Conditions = { Ward: { id: 119, name: 'Ward', description: 'Shield.', duration: 'extended', renewable: true, renew_cmd: 'cast ward' } };
    gmcp.Char.RecentConditions = [{ id: 80, name: 'Rallied', description: 'Steeled.', renew_cmd: 'rally' }];
    h.fns.resetConditionsPanelState();
    assert.equal(gmcp.Char.Conditions, undefined);
    assert.equal(gmcp.Char.RecentConditions, undefined);
    assert.match(h.container.innerHTML, /No active effects\./);
});
