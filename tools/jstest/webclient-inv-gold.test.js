// webclient-inv-gold.test.js: Inventory panel displays carried and banked gold
// from GMCP Char.Worth across all Inventory tabs (#832).
//
// Run:  node tools/jstest/webclient-inv-gold.test.js
'use strict';

var fs = require('fs');
var path = require('path');

var HTML = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public', 'webclient-pure.html');
var html = fs.readFileSync(HTML, 'utf8');

function extract(startMarker, endMarker) {
    var s = html.indexOf(startMarker);
    if (s < 0) throw new Error('marker not found: ' + startMarker);
    var e = html.indexOf(endMarker, s + 1);
    if (e < 0) throw new Error('end marker not found: ' + endMarker);
    return html.slice(s, e);
}

var code = extract('function renderInventoryGold()', 'function resetQuestsPanelState()');

var bar = { hidden: true };
var carryEl = { textContent: '' };
var bankEl = { textContent: '' };

global.document = {
    getElementById: function (id) {
        if (id === 'inv-gold-bar') return bar;
        if (id === 'inv-gold-carry') return carryEl;
        if (id === 'inv-gold-bank') return bankEl;
        return null;
    }
};
global.GMCPStructs = {};
global.renderInventory = function () {};
(0, eval)(code);

var failures = 0, checks = 0;
function check(name, ok, detail) {
    checks++;
    if (ok) { console.log('ok   ' + name); return; }
    failures++;
    console.log('FAIL ' + name + '\n  ' + detail);
}

renderInventoryGold(); // eslint-disable-line no-undef
check('hidden before Char.Worth arrives', bar.hidden === true, 'bar.hidden=' + bar.hidden);

GMCPStructs.Char = { Worth: { gold_carry: 1250, gold_bank: 4000 } };
renderInventoryGold(); // eslint-disable-line no-undef
check('visible once Char.Worth arrives', bar.hidden === false, 'bar.hidden=' + bar.hidden);
check('carried gold formatted', carryEl.textContent === (1250).toLocaleString(), 'got ' + carryEl.textContent);
check('bank gold formatted', bankEl.textContent === (4000).toLocaleString(), 'got ' + bankEl.textContent);

GMCPStructs.Char.Worth = { gold_carry: 0, gold_bank: 0 };
renderInventoryGold(); // eslint-disable-line no-undef
check('zero balances render as 0', carryEl.textContent === '0' && bankEl.textContent === '0',
    carryEl.textContent + '/' + bankEl.textContent);

resetInventoryPanelState(); // eslint-disable-line no-undef
check('reset clears Char.Worth and hides bar', GMCPStructs.Char.Worth === undefined && bar.hidden === true,
    'worth=' + GMCPStructs.Char.Worth + ' hidden=' + bar.hidden);

check('Char.Worth handler registered', html.indexOf('"Char.Worth": function()') >= 0, 'missing handler');
check('inv-gold-bar sits below inv-tabs', html.indexOf('id="inv-tabs"') < html.indexOf('id="inv-gold-bar"'), 'bad order');

console.log((failures ? failures + ' of ' : 'all ') + checks + ' checks ' + (failures ? 'FAILED' : 'passed'));
process.exit(failures ? 1 : 0);
