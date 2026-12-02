#!/usr/bin/env node
/*
 * Guards the touch frame's page wiring and stylesheet (touch frame plan 1a,
 * docs/superpowers/specs/completed/2026-11-21-touch-frame-design.md).
 *
 *   node tools/webclient-tests/touch-frame.js
 *
 * Zero dependencies. Static analysis of webclient-pure.html, dashboard.css
 * and dashboard.js; it does not run the UI.
 */
'use strict';

const fs = require('fs');
const path = require('path');

const root = path.join(__dirname, '..', '..', '_datafiles', 'html', 'public');
const html = fs.readFileSync(path.join(root, 'webclient-pure.html'), 'utf8');
const css = fs.readFileSync(path.join(root, 'static', 'css', 'dashboard.css'), 'utf8');
const dash = fs.readFileSync(path.join(root, 'static', 'js', 'dashboard.js'), 'utf8');

let fails = 0;
function check(ok, what) {
  console.log((ok ? '  OK        ' : '  FAIL      ') + what);
  if (!ok) fails++;
}

// The page.
const feedAt = html.indexOf('id="panel-feed"');
const slotAt = html.indexOf('id="touch-slot"');
const deckAt = html.indexOf('id="touch-deck"');
const cmdAt = html.indexOf('id="panel-cmd"');
check(feedAt > 0 && slotAt > feedAt && cmdAt > slotAt, 'the slot sits between the game text and the command box');
check(deckAt > slotAt && deckAt < cmdAt, 'the deck is inside the slot');
check(/<div id="touch-slot" hidden>/.test(html), 'the slot starts hidden');
check(/<div id="touch-deck" class="deck-grid" role="group" aria-label="Touch controls"><\/div>/.test(html), 'the deck starts empty and is one labelled group of buttons (plan 2b), styled as a deck grid (plan 2c), named for all its controls now it holds Interact too (plan 3a-2)');
check(/<div id="map-deck" class="deck-grid" role="group" aria-label="Movement" hidden><\/div>/.test(html), 'the Map tab has its own movement buttons, hidden until the Map tab opens on a phone (plan 2c)');
check(html.indexOf('id="map-render"') >= 0 && html.indexOf('id="map-deck"') > html.indexOf('id="map-render"') &&
      html.indexOf('id="map-deck"') < html.indexOf('id="map-controls"'), 'the Map tab buttons sit right after the map');
const scriptAt = html.indexOf('/static/js/touchdeck.js');
const wiringAt = html.indexOf("querySelectorAll('input[name=\"touch-controls\"]')");
check(scriptAt > 0 && wiringAt > scriptAt, 'touchdeck.js loads before the Settings code reads it');
check(/<fieldset id="settings-touch" aria-describedby="touch-note">/.test(html), 'Touch controls is its own Settings section');
['auto', 'always', 'never'].forEach(function (v) {
  check(html.indexOf('<input type="radio" name="touch-controls" value="' + v + '">') > 0, 'Settings offers ' + v);
});

// The stylesheet.
check(/#panel-feed:has\(~ #panel-cmd\)/.test(css), 'the game window joins the command box with the slot between them');
check(!/#panel-feed(\.sight-\w+)?\s*\+\s*#panel-cmd/.test(css), 'no rule still needs the command box right after the game window');
['dark', 'shapes', 'faces', 'dazzled'].forEach(function (b) {
  check(new RegExp('#panel-feed\\.sight-' + b + '\\s*~ #touch-slot \\{ border-color: var\\(--sight-' + b + '\\); \\}').test(css),
    'the slot takes the ' + b + ' sight colour');
});
check(/#touch-slot\[hidden\] \{ display: none; \}/.test(css), 'an empty slot takes no room');
check(/\.deck-grid\[hidden\] \{ display: none; \}/.test(css), 'a hidden deck grid stays hidden although .deck-grid sets display (plan 2c)');
check(/#touch-deck \{ border-top: 2px solid var\(--gold-rule\); \}/.test(css), 'the deck in the slot keeps the rule above it, the Map tab buttons do not (plan 2c)');
check(/#panel-map \.map-body:has\(> #map-deck:not\(\[hidden\]\)\) \{[^}]*display: grid;[^}]*grid-template-rows: minmax\(0, 1fr\);/.test(css), 'the Map body is a grid with the map in a row of the remaining height while the Map tab buttons show (plan 2c)');
check(/#touch-slot #dash-drawer \{[^}]*position: static;/.test(css), 'an open tab in the slot is part of the stack, not floating');
check(/#touch-slot #dash-drawer:not\(\.open\) \{ display: none; \}/.test(css), 'a closed tab takes no room in the slot');
check(/#touch-slot\[data-shows="tab"\] #touch-deck \{ display: none; \}/.test(css), 'an open tab takes the deck\'s place');
check(/#dashboard:not\(\[data-bars\]\) #touch-slot\.deck-on #dash-drawer\.open \{ min-height: var\(--deck-h\); \}/.test(css), 'a short tab keeps the deck\'s height, except sideways where the deck is a side column and the height would be an empty band');
check(!/(^|\n)#touch-slot\.deck-on #dash-drawer\.open \{ min-height/.test(css), 'no unscoped min-height rule for a tab over the deck remains');

// dashboard.js.
check(/_placeDrawer\(true\)/.test(dash) && /_placeDrawer\(false\)/.test(dash), 'a phone moves its tab card into the slot and back out');
check(/applyDeck: function/.test(dash), 'dashboard.js applies the deck');

// Plan 1b: the keyboard rule.
check(/slotShows\(\{[\s\S]{0,300}field:/.test(dash), 'applyDeck passes the field being typed in to slotShows');
check(/TD\.fieldOf\(/.test(dash) && /editableFocused\(document\)/.test(dash), 'the field comes from fieldOf and ViewportFit.editableFocused');
// The page-wide watch: the tab bar's own focusin/focusout listeners (the
// roving tab stop) must not satisfy this check.
check(/document\.addEventListener\("focusin", onFocusMove\)/.test(dash) && /document\.addEventListener\("focusout", onFocusMove\)/.test(dash), 'a focus watch reruns applyDeck when focus moves');
check(/if \(shows === "tab" && was !== "tab"\) \{\s*this\._scrollChatToNewest\(/.test(dash), 'a tab back in the slot puts Comms at its newest message');

// The Automation dialog with a phone keyboard up (found in the plan 1b
// device check, 2026-11-21): it never grows past the page, its body scrolls,
// so Save stays on screen; and its fields take commands, so no capitals.
check(/\.auto-modal \{[^}]*max-height: calc\(100% - 16px\)/.test(css), 'the Automation dialog is never taller than the page');
check(/\.auto-modal-body \{[^}]*overflow-y: auto/.test(css) && /\.auto-modal-body \{[^}]*min-height: 0/.test(css), 'the Automation dialog body scrolls, so Cancel and Save stay on screen');
check(/window\.openAutoModal\s*=\s*function[\s\S]{0,900}setAttribute\("autocapitalize", "off"\)/.test(html), 'the Automation dialog turns off automatic capitals on its fields');

// Plan 1c: phone polish.
const outer = fs.readFileSync(path.join(root, 'webclient.html'), 'utf8');
// Phones only: the rule must sit inside the phone media query, because an
// upright tablet is in phone mode too and keeps its title bar.
const phoneBlock = (css.match(/@media \(pointer: coarse\) and \(max-width: 599px\), \(pointer: coarse\) and \(max-height: 500px\) \{[\s\S]*?\n\}/) || [''])[0];
check(/#dashboard\[data-mode="phone"\] #panel-feed > \.dash-panel-head \{ display: none; \}/.test(phoneBlock), 'no Game title bar on a phone, inside the phone media query');
check(!/^#dashboard\[data-mode="phone"\] #panel-feed > \.dash-panel-head/m.test(css), 'the title bar rule is not outside the phone media query (tablets keep it)');
check(/\.subtabs \{[^}]*flex-wrap: nowrap;[^}]*overflow-x: auto;/.test(css), 'a phone keeps sub-tabs in one sideways-scrolling row');
check(/\.subtabs\.fade-left/.test(css) && /\.subtabs\.fade-right/.test(css), 'the row fades at the edge with more to scroll');
check(/TD\.rowFade\(/.test(dash) && /TD\.scrollLeftToShow\(/.test(dash), 'dashboard.js wires the row fades and scrolls the open sub-tab into view');
check(/maybePhoneTip: function/.test(dash) && /VF\.takeOnce\(/.test(dash) && /VF\.phoneTip\(/.test(dash), 'dashboard.js shows a phone tip once per device');
check(/Dashboard\.maybePhoneTip\(\)/.test(html), 'entering the world asks for the phone tip');
check(/ViewportFit\.isDesktopSite\(/.test(outer) && /setAttribute\('content', 'width=' \+ screen\.width/.test(outer), 'the outer page undoes Desktop site where it can');
check(/if \(!ViewportFit\.isPhone\(screen\.width, screen\.height\)\) return;\s*if \(!ViewportFit\.isDesktopSite\(/.test(outer), 'only a phone undoes Desktop site (tablets keep today\'s layout)');
check(/desktopSite: function/.test(outer) && /turnedOff: function/.test(outer) && /canFullScreen: browserCan/.test(outer), 'the outer page tells the game what the tip needs');
check(!/so every\s+Chat channel stays in sight on a phone/.test(css), 'the 2026-11-07 wrap comment is rewritten');

// Plan 2b: moving by touch.
const roomAt = html.indexOf('"Room": function() {');
const movesAt = html.indexOf('Dashboard.setMoves(obj.Info)');
const coordsAt = html.indexOf('var coords = obj.Info.coords.split(",");');
check(roomAt > 0 && movesAt > roomAt && movesAt < coordsAt, 'Room.Info reaches the deck before the map code runs');
check(/Dashboard\.setDeckSender\(sendButtonPress, playerSend, sendButtonOpen, sendDeckReport\)/.test(html), 'a deck button sends through sendButtonPress (its id as Char.Button.Press; webclient-input-queue.test.js runs it), the Dark tile types look through playerSend, the typed command path, an Open goes through sendButtonOpen and the deck report through sendDeckReport (plan 3a-2)');
check(/function sendButtonPress\(id, long\) \{[\s\S]{0,400}SendGMCP\("Char\.Button\.Press", \{ id: id, long: !!long \}\)/.test(html), 'sendButtonPress sends the id and whether it was a long press, nothing else (plan 3a-2)');
check(/function sendButtonOpen\(o\) \{[\s\S]{0,200}SendGMCP\("Char\.Button\.Open", \{ id: o\.id, seq: o\.seq, long: !!o\.long \}\)/.test(html), 'sendButtonOpen sends the id, the seq and the long flag as Char.Button.Open (plan 3a-2)');
// The body of the block that opens at the first "{" after marker, by brace
// count ('' when the marker is missing). The page's handlers hold no braces
// in strings, so a plain count is enough.
function blockAfter(src, marker) {
  const at = src.indexOf(marker);
  if (at < 0) return '';
  const open = src.indexOf('{', at + marker.length - 1);
  let depth = 0;
  for (let i = open; i < src.length; i++) {
    if (src[i] === '{') depth++;
    else if (src[i] === '}' && --depth === 0) return src.slice(open + 1, i);
  }
  return '';
}
// Plan 3a-2: the server's buttons. An Open runs no command, so a full queue
// never stops it (spec 2c): sendButtonOpen must not read inputQueueFull.
const openBody = blockAfter(html, 'function sendButtonOpen(o) {');
check(openBody !== '' && !/inputQueueFull/.test(openBody), 'sendButtonOpen never reads inputQueueFull: an Open goes with the queue full (plan 3a-2, spec 2c)');
const reportBody = blockAfter(html, 'function sendDeckReport(rep) {');
check(/^\s*return SendGMCP\("Client\.Display", \{ deck: rep \}\);\s*$/.test(reportBody), 'sendDeckReport sends the report as Client.Display {deck: rep} and nothing else (plan 3a-2)');
const buttonsBody = blockAfter(html, '"Char.Buttons": function() {');
check(/\(GMCPStructs\["Char"\] \|\| \{\}\)\.Buttons;/.test(buttonsBody) && /Dashboard\.setButtons\(b \|\| null\)/.test(buttonsBody), 'Char.Buttons reaches Dashboard.setButtons (plan 3a-2)');
const levelBody = blockAfter(html, '"Char.Button.Level": function() {');
check(/\(\(\(GMCPStructs\["Char"\] \|\| \{\}\)\.Button\) \|\| \{\}\)\.Level;/.test(levelBody) && /Dashboard\.setLevel\(lv \|\| null\)/.test(levelBody), 'Char.Button.Level reaches Dashboard.setLevel (plan 3a-2)');
const onopenBody = blockAfter(html, 'socket.onopen = function() {');
check(/if \(window\.Dashboard && Dashboard\.deckConnected\) Dashboard\.deckConnected\(\);/.test(onopenBody), 'every new socket reports the deck again (Dashboard.deckConnected in onopen, D40)');
check(/<div id="vitals-bars"><\/div><div id="vitals-deck" class="deck-grid" role="group" aria-label="Fight buttons" hidden><\/div>/.test(html), 'the Health tab has its own deck grid right after the bars, hidden until Health opens on a phone (plan 3c, O3 to O5)');
check(/#panel-vitals \.dash-panel-body:has\(> #vitals-deck:not\(\[hidden\]\)\) \{ display: flex;/.test(css) &&
      /> #vitals-bars \{ flex: 1 1 auto; min-width: 0; \}/.test(css) && /#vitals-deck \{ flex: 0 0 auto;/.test(css),
      'while Health\'s buttons show they sit to the right of the bars, which narrow to fit (layout B, O5)');
check(/TD\.healthCells\(st, s, hs\)/.test(dash), 'applyDeck draws Health\'s buttons from touchdeck.js healthCells (plan 3c)');
const oncloseBody = blockAfter(html, 'socket.onclose = function(event) {');
check(/if \(window\.Dashboard && Dashboard\.setButtons\) Dashboard\.setButtons\(null\);/.test(oncloseBody), 'a closed socket forgets the server\'s buttons (setButtons(null) in onclose, plan 3a-2)');
check(/window\.LongPress\.attach\(document, '\.deck-grid button\[data-long\]', function \(x, y, el\) \{ Dashboard\.deckLongPress\(el\); \}\);/.test(html), 'a long press reaches the deck only on a button with the long mark (data-long, D12)');
check(/"Commands": function\(\) \{[^}]*syncDeckMode\(\);/.test(html) &&/"Commands\.State": function\(\) \{\s*checkDeathClearsQueue\(\);\s*syncDeckMode\(\);/.test(html), 'Commands.State\'s mode reaches the deck');
check(/socket\.onclose = function\(event\) \{[\s\S]{0,300}if \(window\.Dashboard && Dashboard\.setMoves\) Dashboard\.setMoves\(null\);/.test(html), 'a closed connection clears the buttons');
check(/TD\.deckCells\(model, s, st\)/.test(dash) && /TD\.mapCells\(model, ms, st\)/.test(dash) && /TD\.render\(el, cells, document\)/.test(dash), 'applyDeck draws the cells touchdeck.js lays out, in both grids: the deck with the server\'s buttons, levels and choices (deckCells), the Map tab with the T only, held under a prompt (mapCells; plan 3a-2 B23, plan 3f C15)');
check(/closest\("button\[data-cell\]"\)/.test(dash), 'one click handler serves every deck button');
check(dash.indexOf('deck-slot') === -1, 'dashboard.js draws no empty slots of its own (touchdeck.js render draws every cell)');
check(/\.deck-btn \{[^}]*touch-action: manipulation;/.test(css), 'a quick second tap is a tap, not a zoom');
const tdScriptAt = html.indexOf('/static/js/touchdeck.js');
const dashScriptAt = html.indexOf('/static/js/dashboard.js');
check(tdScriptAt > 0 && dashScriptAt > tdScriptAt, 'touchdeck.js loads before dashboard.js (the tab bar draws its icons with TouchDeck.lineIcon)');

check(html.indexOf('<p class="settings-note" id="touch-note">Buttons above the command box for walking. Automatic shows them on phones and tablets. Always shows them on every screen. Never hides them.</p>') > 0, 'the Touch controls note says what each choice does now (plan 2b)');

check(/#dashboard\[data-bars="folded"\] #dash-session \{ display: none; \}/.test(css), 'folded: no session bar (#938)');
check(/html:has\(#dashboard\[data-bars="folded"\]\) #dash-tabbar \{ display: none !important; \}/.test(css), 'folded: no tab bar (#938)');
// Review of 7deb3afa4: a tab open sets #dash-tabbar.named, whose rule
// (html:not(.keyboard-open):has(#dash-tabbar.named) #dashboard[data-mode="phone"],
// specificity 2,3,1) put the tab bar's padding back under a folded bar. The
// data-bars rule is a plain #dashboard[data-bars] that wins by source order,
// and the two rules that outrank it by specificity step aside with :not([data-bars]).
check(/\n#dashboard\[data-bars\] \{[^}]*padding-bottom: 6px;[^}]*grid-template-rows: minmax\(0, 1fr\);[^}]*grid-template-areas: "center";/.test(css), 'data-bars: no tab bar padding, one grid row, a plain rule');
check(!/#dashboard#dashboard/.test(css), 'no repeated-id selector');
check(css.indexOf('\n#dashboard[data-bars] {') > css.indexOf('\n#dashboard[data-mode="phone"] {'), 'the data-bars rule comes after the phone rule it overrides');
check(/html:not\(\.keyboard-open\):has\(#dash-tabbar\.named\) #dashboard\[data-mode="phone"\]:not\(\[data-bars\]\) \{/.test(css), 'a tab open: its tab bar padding rule steps aside for data-bars');
check(/html\.phone #dashboard:not\(\[data-mode\]\):not\(\[data-bars\]\) \{/.test(css), 'before a mode is set: the phone default steps aside for data-bars');
check(/menu\.style\.top = \(\(getComputedStyle\(strip\)\.position === 'fixed' \? 0 : strip\.offsetTop\) \+ strip\.offsetHeight \+ 4\) \+ 'px';/.test(html), 'the Settings menu sits 4px under a fixed session bar, not 6px lower (offsetTop counted twice)');
check(/#dashboard\[data-bars="shown"\] #dash-session \{[^}]*position: fixed;/.test(css), 'shown: the session bar over the game (#938, D6)');

console.log(fails === 0 ? '\nALL CHECKS PASSED' : '\n' + fails + ' CHECK(S) FAILED');
process.exit(fails === 0 ? 0 : 1);
