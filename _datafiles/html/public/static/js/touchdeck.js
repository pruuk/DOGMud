// touchdeck.js: the touch controls deck (touch arc spec 1, plan 1a;
// docs/superpowers/specs/completed/2026-11-21-touch-frame-design.md).
//
// The deck is a block of buttons above the command box. On a phone it sits
// in the slot under the game text, which holds the deck or the open tab
// (dashboard.js). Buttons only ever come from the server (the roadmap's sync
// rule): plan 2b draws the movement buttons from Room.Info and sends back
// only their ids (Char.Button.Press); the command slots stay empty until
// spec 3.
//
// Pure functions, loaded by the page and by node for the tests:
//   readPref / writePref  the Touch controls setting on this device
//   deckOn                whether the deck shows
//   shape                 rows, columns and sizes for the room it has
//   slotShows             what the slot under the game text holds
//   fieldOf               where the player is typing (plan 1b)
//   rowFade / scrollLeftToShow  a phone's sideways-scrolling sub-tab row (plan 1c)
//   moves / cells / levelAfter / tap / render / focusAfter  moving by touch (plan 2b)
//   lineIcon              a stroke-path icon (the deck and dashboard.js's tab bar)
//   mapShape / barsState / barsStayAfterPick  the Map tab's buttons and the sideways bars (plan 2c)
//   choiceCells / mapCells  the prompt, pages and dialogue states, and the Map tab per state (plan 3f)
//   deckCells in a fight / fleeOf  the combat top (special attacks drawn plain) and the Map
//                         tab in a fight (plan 3c)
//   healthShape / healthCells  the Health tab's buttons beside the bars, each at the slot
//                         the server names (plan 3c)
// Tested by tools/jstest/touchdeck.test.js, touchdeck-moves.test.js, touchdeck-menu-map.test.js,
// touchdeck-buttons.test.js, touchdeck-choices.test.js, touchdeck-combat.test.js and touch-targets.test.js.

(function (root, factory) {
    var api = factory();
    if (typeof module === 'object' && module.exports) {
        module.exports = api;       // node, for the tests
    } else {
        root.TouchDeck = api;       // browser
    }
}(typeof self !== 'undefined' ? self : this, function () {
    'use strict';

    // The setting: Automatic, Always or Never, on this device (like Sound
    // and Appearance).
    var KEY = 'dogmud.touchControls';
    var PREFS = { auto: true, always: true, never: true };

    // Automatic shows the deck on a touch screen once the deck has buttons
    // (owner ruling 2026-11-21): plan 2b's movement buttons (spec 2,
    // "Turning it on").
    var AUTOMATIC_SHOWS = true;

    function readPref(storage) {
        try {
            var v = storage ? storage.getItem(KEY) : null;
            return PREFS[v] === true ? v : 'auto';
        } catch (e) {
            return 'auto';
        }
    }

    function writePref(storage, value) {
        var v = PREFS[value] === true ? value : 'auto';
        try { storage.setItem(KEY, v); } catch (e) { /* blocked: this visit only */ }
        return v;
    }

    // coarse: touch is the main input (pointer: coarse).
    function deckOn(pref, coarse) {
        if (pref === 'always') return true;
        if (pref === 'never') return false;
        return AUTOMATIC_SHOWS && !!coarse;
    }

    // Sizes (roadmap fat-finger rules; spec ruling 3 for the small size).
    var BTN = 48, GAP = 8, SMALL_BTN = 44, SMALL_GAP = 5, PAD = 8;
    // R19: the sideways side column is five rows of three, the upright
    // phone's buttons plus row 5 (two shortcut cells and Menu).
    var ROWS = 2, PHONE_COLS = 6, SIDE_ROWS = 5, SIDE_COLS = 3;
    // D37: the side column's fit counts the deck's 2px top rule and the
    // slot's two 1px borders (dashboard.css), which the fit once left out.
    var SIDE_EDGES = 4;
    // The small size's letter spacing (dashboard.css .deck-grid.deck-small
    // .deck-name); touch-targets.test.js checks the two agree.
    var SMALL_SPACING = -0.5;

    // The length n buttons take in a line, with the deck's padding.
    function span(n, btn, gap) { return n * btn + (n - 1) * gap + 2 * PAD; }

    // pad: the grid's own padding, PAD unless given (the Map tab's grid sits
    // in a card body that has its own).
    function make(rows, cols, btn, gap, side, menu, pad) {
        var p = pad === undefined ? PAD : pad;
        return {
            rows: rows, cols: cols, button: btn, gap: gap, pad: p, side: side, menu: !!menu,
            width: cols * btn + (cols - 1) * gap + 2 * p, height: rows * btn + (rows - 1) * gap + 2 * p
        };
    }

    // The deck's shape for the room it has. boxW, boxH: that room in CSS px,
    // inside the slot's side borders. phone: an upright phone (six columns,
    // so a button keeps its slot on every phone). sideways: a phone on its
    // side (a side column beside the game, five rows of three (R19), whose
    // last slot is Menu: the session bar and tab bar fold away there, #938).
    function shape(boxW, boxH, phone, sideways) {
        if (sideways) {
            // 48px with 8px gaps where they fit, else 44px with 5px (D37);
            // never smaller: below that the column scrolls (dashboard.css).
            var tall = span(SIDE_ROWS, BTN, GAP) + SIDE_EDGES <= boxH;
            return make(SIDE_ROWS, SIDE_COLS, tall ? BTN : SMALL_BTN, tall ? GAP : SMALL_GAP, true, true);
        }
        var fit = Math.floor((boxW - 2 * PAD + GAP) / (BTN + GAP));
        if (phone || fit < PHONE_COLS) {
            var wide = span(PHONE_COLS, BTN, GAP) <= boxW;
            return make(ROWS, PHONE_COLS, wide ? BTN : SMALL_BTN, wide ? GAP : SMALL_GAP, false, false);
        }
        return make(ROWS, fit, BTN, GAP, false, false);
    }

    // The Map tab's buttons beside the map (plan 2c, spec 2c, mockup frame
    // 7), at the deck's own button size (one size rule, guard 6). Upright:
    // three rows of three, the exits button under the T (160px wide at
    // 48px). Sideways: the Map card is too short for three rows, so two
    // rows of four, the exits button beside the T. No padding of its own:
    // the Map card's body has some (160px wide upright, 104px tall sideways).
    function mapShape(deck, sideways) {
        return sideways ? make(2, 4, deck.button, deck.gap, false, false, 0)
                        : make(3, 3, deck.button, deck.gap, false, false, 0);
    }

    // What the slot under the game text holds: 'tab', 'deck' or 'empty'.
    // o.phone: the phone layout, where an open tab lives in the slot.
    // o.tabOpen, o.deckOn, o.keyboard: the on-screen keyboard is up.
    // o.field: where the player is typing (fieldOf). Typing in the command
    // box sets the tab aside so the game text gets the room (plan 1b, ruled
    // 2026-11-19); typing in another field (the Automation dialog) moves
    // nothing. The keyboard covers the deck either way.
    // o.hasButtons: whether the player has received in-world buttons yet
    // (defaults to true when omitted; false at login/char-creation and after
    // logout so empty frames stay hidden, #988).
    function slotShows(o) {
        if (o.phone && o.tabOpen) {
            return o.keyboard && o.field === 'command' ? 'empty' : 'tab';
        }
        if (o.deckOn && o.hasButtons !== false && !o.keyboard) return 'deck';
        return 'empty';
    }

    // Where the player is typing: 'command' for the command box, 'other' for
    // any other text field, null when nothing that takes text has focus.
    // activeId: document.activeElement's id. editable: ViewportFit.
    // editableFocused(document), the page's one test for a text field.
    var COMMAND_ID = 'command-input';
    function fieldOf(activeId, editable) {
        if (!editable) return null;
        return activeId === COMMAND_ID ? 'command' : 'other';
    }

    // A sub-tab row that scrolls sideways on a phone (plan 1c) fades at each
    // edge with more to scroll. Measures from the row element; a pixel of
    // rounding is not more.
    function rowFade(scrollLeft, clientWidth, scrollWidth) {
        return {
            left: scrollLeft > 1,
            right: scrollLeft + clientWidth < scrollWidth - 1
        };
    }

    // The row's scrollLeft that shows an item: itemLeft and itemWidth in the
    // row's scroll coordinates. Unchanged when it is already in view; an item
    // wider than the row shows its start.
    function scrollLeftToShow(itemLeft, itemWidth, scrollLeft, rowWidth) {
        if (itemLeft < scrollLeft || itemWidth >= rowWidth) return itemLeft;
        if (itemLeft + itemWidth > scrollLeft + rowWidth) return itemLeft + itemWidth - rowWidth;
        return scrollLeft;
    }

    // ---- Moving by touch (plan 2b, #781) ---------------------------------
    // Spec docs/superpowers/specs/completed/2026-11-22-moving-by-touch-design.md;
    // mockup docs/roadmaps/touch-arc-mocks/s21-moving-by-touch.html. The
    // server builds every button (Room.Info exitsv2, moves, darkmarks and
    // dark, plan 2a); the client lays them out and sends back only an id
    // (Char.Button.Press).

    function own(o, k) { return !!o && Object.prototype.hasOwnProperty.call(o, k); }

    // The inverted T: each direction's row and column in the T block.
    var T_DIRS = ['up', 'north', 'down', 'west', 'south', 'east'];
    var T_PLACE = { up: [0, 0], north: [0, 1], down: [0, 2], west: [1, 0], south: [1, 1], east: [1, 2] };

    // Ruling 10: an arrow with its letter for compass and diagonal exits;
    // up and down draw the stairs pictogram (ICONS).
    var ARROWS = {
        north: ['↑', 'N'], south: ['↓', 'S'], east: ['→', 'E'], west: ['←', 'W'],
        northeast: ['↗', 'NE'], southeast: ['↘', 'SE'],
        southwest: ['↙', 'SW'], northwest: ['↖', 'NW']
    };
    var STAIRS = { up: 'stairs-up', down: 'stairs-down' };

    // Other exits come in a fixed order: the diagonals clockwise from
    // northeast, then every other exit A to Z by its label. The server sorts
    // the same way (rooms.exitOrder, internal/rooms/known_exits.go), but
    // Room.Info sends exitsv2 as a JSON object, which keeps no order, so the
    // client sorts again; touchdeck-moves.test.js fails if the two part.
    var DIAGONALS = ['northeast', 'southeast', 'southwest', 'northwest'];

    // The longest exit name, exit.MaxNameLetters (owner ruling 18);
    // internal/guards checks the two agree, and touch-targets.test.js that a
    // name this long fits a button at both sizes.
    var NAME_LETTERS = 6;

    function hasDetail(e, d) { return !!(e && e.details && e.details.indexOf(d) !== -1); }

    function diagonalRank(name) {
        var i = DIAGONALS.indexOf(name);
        return i < 0 ? DIAGONALS.length : i;
    }
    function otherCompare(a, b) {
        var r = diagonalRank(a.name) - diagonalRank(b.name);
        if (r) return r;
        var la = a.label.toLowerCase(), lb = b.label.toLowerCase();
        if (la !== lb) return la < lb ? -1 : 1;
        // Two portals to one zone share a label: the player's own first
        // (plan 2b D3), then by key.
        if (a.own !== b.own) return a.own ? -1 : 1;
        return a.name < b.name ? -1 : (a.name > b.name ? 1 : 0);
    }

    // The deck's view of one Room.Info (null before the first). mode:
    // Commands.State's mode ('exploration', 'combat', 'dead').
    //   ready   a Room.Info has come
    //   dark    the player sees nothing here: all six T buttons tappable
    //   combat  movement dims (the server refuses it anyway)
    //   t       per T direction: id (its fixed id), lit (an exit you know
    //           that way), locked (locked now), mark ('wall' or 'locked',
    //           in the dark only)
    //   others  the other exits that have a button, in order: name (what
    //           the server runs), id, label, arrow (diagonals), locked,
    //           own (the player's own instance portal, detail own_portal)
    function moves(info, mode) {
        var m = { ready: !!info, dark: !!(info && info.dark), combat: mode === 'combat', t: {}, others: [] };
        var v2 = (info && info.exitsv2) || {}, ids = (info && info.moves) || {}, marks = (info && info.darkmarks) || {};
        T_DIRS.forEach(function (dir) {
            var e = own(v2, dir) ? v2[dir] : null;
            m.t[dir] = {
                id: own(ids, dir) ? ids[dir] : '',
                lit: !m.dark && !!e,
                locked: !m.dark && hasDetail(e, 'locked'),
                mark: m.dark && own(marks, dir) ? marks[dir] : ''
            };
        });
        if (m.dark) return m;
        Object.keys(v2).forEach(function (name) {
            var e = v2[name];
            if (own(T_PLACE, name) || !e || !e.id) return;
            var a = own(ARROWS, name) ? ARROWS[name] : null;
            m.others.push({
                name: name,
                id: e.id,
                label: a ? a[1] : (e.label || name),
                arrow: a ? a[0] : '',
                locked: hasDetail(e, 'locked'),
                own: hasDetail(e, 'own_portal')
            });
        });
        m.others.sort(otherCompare);
        return m;
    }

    // The hold after a tap that changes what is under the finger (roadmap
    // fat-finger rules, plan 2b D11). A tap on the exits button, Back or
    // More, or on an exit that sends, redraws the deck or moves the player,
    // so a different button lands under the finger: every tap in the next
    // DOUBLE_TAP_MS is ignored. A T tap sets no hold, so a fast double tap
    // on the T walks twice, like typing (owner ruling 8).
    var DOUBLE_TAP_MS = 500;

    // The Dark tile types this, and the server answers with its own
    // no-sight line (actions.NoSightLine), worded and wrapped there (owner
    // ruling 2026-11-26: the client writes no text of its own for the deck).
    var DARK_COMMAND = 'look';

    // The deck's cells for one model, in slot order (row by row), for a
    // shape from shape(). level: 'top' (the T) or 'exits' (the other-exits
    // list, which replaces the whole deck: Back top-left, More in the last
    // slot only when the list does not fit; on the side column that is the
    // slot before Menu). page: which page of the list.
    // kind: 'empty', 'move', 'other', 'dark', 'back', 'exit', 'more' or
    // 'menu' (the side column's last slot, when s.menu). The server's
    // buttons add 'srv' and a level's 'page' (deckCells, levelCells).
    function cells(model, s, level, page) {
        var n = s.rows * s.cols, room = s.menu ? n - 1 : n, out = [], i;
        for (i = 0; i < n; i++) out.push({ kind: 'empty' });
        // Menu keeps the side column's last slot in every state (plan 2c
        // D3): Leave Game and Settings stay in reach before the first
        // Room.Info, in the dark and in the exits list.
        if (s.menu) out[n - 1] = { kind: 'menu' };
        if (!model || !model.ready) return out;
        if (level === 'exits' && !model.dark && model.others.length) {
            var more = model.others.length > room - 1;
            var per = more ? room - 2 : room - 1;
            var pages = Math.ceil(model.others.length / per);
            var p = (((page || 0) % pages) + pages) % pages;
            out[0] = { kind: 'back' };
            model.others.slice(p * per, p * per + per).forEach(function (o, k) {
                out[1 + k] = exitCell(o, model.combat, false);
            });
            if (more) out[room - 1] = { kind: 'more' };
            return out;
        }
        T_DIRS.forEach(function (dir) {
            var t = model.t[dir], at = T_PLACE[dir], a = own(ARROWS, dir) ? ARROWS[dir] : null;
            out[at[0] * s.cols + at[1]] = {
                kind: 'move', dir: dir, id: t.id,
                arrow: a ? a[0] : '', label: a ? a[1] : '', icon: a ? '' : STAIRS[dir],
                lit: t.lit, locked: t.locked, mark: t.mark, dark: model.dark, combat: model.combat
            };
        });
        // The other-exits slot: beside the T on a two-row deck, under it in
        // a sideways phone's three-column side column (mockup frame 9).
        var slot = s.cols >= 4 ? 3 : 2 * s.cols;
        // With exactly one other exit that exit takes the button's place
        // (#1044): one tap goes, with no list between.
        out[slot] = model.dark ? { kind: 'dark' }
            : model.others.length === 1 ? exitCell(model.others[0], model.combat, true)
            : { kind: 'other', lit: model.others.length > 0, combat: model.combat };
        return out;
    }

    // One other exit as a deck cell: in the exits list, or (slot) in the
    // other-exits button's own place when it is the only one (#1044).
    function exitCell(o, combat, slot) {
        return {
            kind: 'exit', id: o.id, name: o.name, label: o.label, arrow: o.arrow,
            locked: o.locked, own: o.own, combat: combat, slot: !!slot
        };
    }

    // The cell in the other-exits place: the button, or the one exit it
    // would list. It shows, holds and blanks as the button does.
    function inExitsSlot(c) { return c.kind === 'other' || (c.kind === 'exit' && !!c.slot); }

    // The level after a Room.Info: the T after a move (another room), in
    // the dark, or once the room has no other exits; otherwise as it was,
    // so a door unlocking while the list is open keeps it open.
    function levelAfter(level, lastNum, num, model) {
        if (lastNum !== num) return 'top';
        if (level === 'srv') return 'srv';          // the server resets it when it expires (P2)
        if (level !== 'exits') return 'top';
        if (!model.ready || model.dark || !model.others.length) return 'top';
        return 'exits';
    }

    // What a tap on cell c does. st: { level, page, guardUntil }; now in ms.
    // Returns the next state with send (an id for Char.Button.Press, or '')
    // typed (a command to send as if typed, or '') and menu (true: show or
    // fold the bars, #938). A tap before guardUntil is ignored
    // (DOUBLE_TAP_MS).
    // long: a long press (plan 3a-2; a long press on a button without the
    // mark is a tap). o: { queueFull, dead }: with the server's queue full
    // an Open, Back, More and Menu still work and a press is refused (spec
    // 2c); under mode dead nothing but Menu does (P6). Server buttons add
    // open ({id, seq, long} for Char.Button.Open), long (the press's), and
    // the srv, pending and seq of the state (afterTap).
    function tap(st, c, now, long, o) {
        var r = { level: st.level, page: st.page, guardUntil: st.guardUntil || 0, send: '', typed: '', menu: false,
                  open: null, long: false, srv: own(st, 'srv') ? st.srv : null,
                  pending: own(st, 'pending') ? st.pending : null, seq: st.seq || 0, stayUntil: st.stayUntil || 0 };
        o = o || {};
        // The stay wait (review M2) holds the cells a refresh may move; Menu
        // and Back never move, so they skip it (review M12).
        var waits = now < r.stayUntil && c && c.kind !== 'menu' && c.kind !== 'back';
        // A held cell (the Map tab's T under a prompt, D31) takes no tap even
        // if a click reaches it: the Dark tile's look would answer the
        // question as text (plan 3f C24).
        if (!c || c.held || now < r.guardUntil || waits || (o.dead && c.kind !== 'menu')) return r;
        function openIt(id, lng) {
            if (r.pending) return;                  // one Open outstanding (section 6)
            r.seq += 1;
            r.open = { id: id, seq: r.seq, long: !!lng };
            r.pending = { id: id, seq: r.seq, at: now };
        }
        // P3: any press other than the pending one stops waiting for the
        // Open, so its Level, when it comes, matches nothing and is dropped
        // (levelIn). The server has already handled the Open by then (it
        // reads messages in order) and its new level replaced the one this
        // press was drawn from, so a press on an item of that older level is
        // refused as stale and answered with a reset; a role, shortcut or
        // move keeps its id across levels and runs. A tap that does nothing
        // (an unlit move, an empty slot, a refused press) is no press; Menu
        // only folds the bars, so the Open stands.
        function pressed() { r.pending = null; }
        switch (c.kind) {
        case 'srv':
            if (long && !c.long) long = false;
            if ((!long && c.opens) || (long && c.longOpens)) { openIt(c.id, long); break; }
            if (o.queueFull) break;
            r.send = c.id;
            r.long = !!long;
            pressed();
            if (st.level === 'srv' && !(r.srv && r.srv.stay)) {
                r.level = 'top'; r.page = 0; r.srv = null; r.guardUntil = now + DOUBLE_TAP_MS;
            } else if (st.level === 'srv') {
                // A stay level: hold every tap but Menu and Back until the
                // server's refresh (P1) or a reset arrives, each of which
                // clears the wait and sets its own hold; at most
                // OPEN_TIMEOUT_MS if neither comes (review M2), so a second
                // tap never lands on a cell the refresh is moving.
                r.stayUntil = now + OPEN_TIMEOUT_MS;
            } else if (c.choice) {
                // Plan 3f C19: a choice changes what the deck shows (the
                // card, the next question, the next page, a talk's list), so
                // every tap but Menu and Back waits for that deck, as a stay
                // press does; the new deck's hold (buttonsIn) ends the wait,
                // at most OPEN_TIMEOUT_MS when nothing new comes. One tap,
                // one answer.
                r.stayUntil = now + OPEN_TIMEOUT_MS;
            }
            break;
        case 'move':
            if ((c.lit || c.dark) && c.id) { r.send = c.id; pressed(); }
            break;
        case 'exit':
            if (!c.id || (c.slot && now < (st.slotUntil || 0))) break;   // slotHold
            r.send = c.id;
            r.guardUntil = now + DOUBLE_TAP_MS;
            pressed();
            break;
        case 'other':
            if (c.lit) { r.level = 'exits'; r.page = 0; r.guardUntil = now + DOUBLE_TAP_MS; pressed(); }
            break;
        case 'back':
            // From a server level's second level, the server's Back (P4);
            // from the first, or from 2b's exits list, the client's own.
            if (c.id) { openIt(c.id, false); break; }
            r.level = 'top';
            r.page = 0;
            r.srv = null;
            pressed();
            r.stayUntil = 0;
            r.guardUntil = now + DOUBLE_TAP_MS;
            break;
        case 'more':    // 2b's exits list (More exits)
        case 'page':    // a server level (More choices, levelCells)
            r.page = (st.page || 0) + 1;
            r.guardUntil = now + DOUBLE_TAP_MS;
            pressed();
            break;
        case 'menu':
            // The bars (#938): dashboard.js shows or folds them. No hold
            // (plan 2c D10): nothing new lands under the finger in the deck.
            r.menu = true;
            break;
        case 'dark':
            r.typed = DARK_COMMAND;
            pressed();
            break;
        }
        return r;
    }

    var SVG_NS = 'http://www.w3.org/2000/svg';

    // Line icons as stroke paths, like the tab bar's (dashboard.js
    // PANEL_TABS), never emoji (brand). Drawn from the approved mockup: the
    // ISO 7001 style stairs (ruling 10), the padlock (ruling 3) and the
    // closed eye of the Dark tile (ruling 11), and Menu's three lines (plan
    // 2c D12).
    var ICONS = {
        'stairs-up': { box: 26, paths: ['M3 22h5v-5h5v-5h5V7h5', 'M16 4h6v6'] },
        'stairs-down': { box: 26, paths: ['M3 7h5v5h5v5h5v5h5', 'M22 16v6h-6'] },
        lock: { box: 12, paths: ['M3 5.5h6a1 1 0 0 1 1 1v3.5a1 1 0 0 1-1 1H3a1 1 0 0 1-1-1V6.5a1 1 0 0 1 1-1z',
                                 'M4 5.5V4a2 2 0 0 1 4 0v1.5'] },
        eye: { box: 26, paths: ['M3 12c3 4 7 6 10 6s7-2 10-6', 'M6 16l-2 3M10 18l-1 3.5M16 18l1 3.5M20 16l2 3'] },
        menu: { box: 26, paths: ['M5 8h16', 'M5 13h16', 'M5 18h16'] }
    };

    // One line icon: stroke paths in a box-wide square, hidden from screen
    // readers (its button carries the words). The client's one builder for
    // them: the deck's icons and the tab bar's round tabs (dashboard.js
    // makeTabBar) both draw through it. cls is optional.
    function lineIcon(doc, box, paths, cls) {
        var svg = doc.createElementNS(SVG_NS, 'svg');
        svg.setAttribute('viewBox', '0 0 ' + box + ' ' + box);
        if (cls) svg.setAttribute('class', cls);
        svg.setAttribute('aria-hidden', 'true');
        svg.setAttribute('focusable', 'false');
        paths.forEach(function (p) {
            var path = doc.createElementNS(SVG_NS, 'path');
            path.setAttribute('d', p);
            svg.appendChild(path);
        });
        return svg;
    }

    // A named deck icon, or null for a name this client does not draw (a
    // server icon newer than the client): its button shows the label alone.
    function svgIcon(doc, name, cls) {
        if (!own(ICONS, name)) return null;
        var d = ICONS[name];
        return lineIcon(doc, d.box, d.paths, cls);
    }

    // A raster icon the server names as art:<set>/<name> (plan 3e M5, E2):
    // /static/images/<set>/<name>.png, hidden from screen readers (alt "",
    // the button carries the words). Null for any other name, or a name that
    // is not one set and one file. A file that fails to load removes itself,
    // so the button shows its label alone.
    var ART_NAME = /^art:([A-Za-z0-9_-]+\/[A-Za-z0-9_-]+)$/;
    function artIcon(doc, name) {
        var m = ART_NAME.exec(name || '');
        if (!m) return null;
        var img = doc.createElement('img');
        img.className = 'deck-art';
        img.setAttribute('alt', '');
        img.onerror = function () {
            if (img.parentNode) img.parentNode.removeChild(img);
        };
        img.setAttribute('src', '/static/images/' + m[1] + '.png');
        return img;
    }

    // An item's picture, as the inventory panel draws it (webclient-pure
    // renderTileIcon): the painted icon from itemIconURL, else the outline
    // glyph by type. Hidden from screen readers; the button carries the words.
    // The helpers load after this file, so they are looked up at draw time.
    function itemIcon(doc, item) {
        var w = (typeof window !== 'undefined') ? window : null;
        var url = (w && typeof w.itemIconURL === 'function') ? w.itemIconURL(item) : null;
        var glyph = function () {
            var svg = (w && typeof w.itemIconSVG === 'function') ? w.itemIconSVG(item.type, item.subtype) : '';
            if (!svg) return null;
            var s = doc.createElement('span');
            s.className = 'deck-art deck-art-glyph';
            s.setAttribute('aria-hidden', 'true');
            s.innerHTML = svg; // our own static SVG table, no item text in it
            return s;
        };
        if (!url) return glyph();
        var img = doc.createElement('img');
        img.className = 'deck-art';
        img.setAttribute('alt', '');
        img.onerror = function () {
            var g = glyph();
            if (img.parentNode) {
                if (g) img.parentNode.replaceChild(g, img); else img.parentNode.removeChild(img);
            }
        };
        img.setAttribute('src', url);
        return img;
    }

    function textEl(doc, cls, text) {
        var e = doc.createElement('span');
        e.className = cls;
        e.textContent = text;
        return e;
    }

    // Kinds are told apart by shape, edge and marks (CSS), never by colour
    // alone. Every button but the pitch-dark ones wears the site's brass
    // (.brass, gomud.css; owner ruling R1 on plan 2b).
    function classOf(c) {
        var k = ['deck-btn'];
        if (!c.dark && c.kind !== 'dark') k.push('brass');
        if (c.kind === 'move') {
            k.push('deck-move');
            if (c.dark) k.push('deck-blind'); else if (!c.lit) k.push('deck-dim');
            if (c.mark === 'wall') k.push('deck-mark-wall');
            if (c.combat && !c.dark) k.push('deck-combat');
        } else if (c.kind === 'other') {
            k.push('deck-other');
            if (!c.lit) k.push('deck-dim');
            if (c.combat) k.push('deck-combat');
        } else if (c.kind === 'exit') {
            k.push('deck-exit');
            if (c.combat) k.push('deck-combat');
        } else if (c.kind === 'dark') {
            k.push('deck-darktile');
        } else if (c.kind === 'back') {
            k.push('deck-back');
        } else if (c.kind === 'more') {
            k.push('deck-more');
        } else if (c.kind === 'menu') {
            k.push('deck-menu');
        } else if (c.kind === 'srv') {
            // The server's buttons (plan 3a-2): dimmed still presses (P6);
            // a shortcut's dotted edge and the long mark as the mockup. A
            // special attack is a shortcut drawn plain (plan 3c O6, K21).
            k.push('deck-srv');
            if (c.dim) k.push('deck-dim');
            if (c.home === 'shortcut' && !c.plain) k.push('deck-shortcut');
            if (c.long) k.push('deck-long');
            // The hazard edge (plan 3e E8): the server names why in warn
            // ("position": a cast at risk); stripes, never a colour alone.
            if (c.warn) k.push('deck-warn');
            if (c.opens || c.longOpens) k.push('deck-opens');
            if (c.pending) k.push('deck-pending');
            // A card's Topics (plan 3f, D29): Back's ring on a press, never
            // .deck-back, which a full queue leaves live (C21). A page stop's
            // Topics (owner ruling 4) is a plain choice and has no ring.
            if (c.backShape) k.push('deck-choice-back');
        } else if (c.kind === 'page') {
            k.push('deck-page');
        }
        // The one nested mark (owner 2026-12-12): a button with items under
        // it, opened by its tap or by its long press, wears the corner mark;
        // a plain press does not. The other-exits cell opens its list on a
        // tap when it has exits (kind 'other', client-side).
        if ((c.kind === 'srv' && (c.long || c.opens || c.longOpens)) || (c.kind === 'other' && c.lit)) k.push('deck-nest');
        if (c.held) k.push('deck-held');
        return k.join(' ');
    }

    // A screen reader's words for a button, plain (dogmud-player-copy).
    function ariaOf(c) {
        switch (c.kind) {
        case 'move':
            if (!c.dark && !c.lit) return 'No way ' + c.dir;
            if (c.mark === 'wall') return 'Go ' + c.dir + ' (you hit a wall there)';
            if (c.locked || c.mark === 'locked') return 'Go ' + c.dir + ' (locked)';
            return 'Go ' + c.dir;
        case 'other': return c.lit ? 'Other exits' : 'No other exits';
        case 'exit': return 'Go ' + (c.arrow ? c.name : c.label) + (c.own ? ' (yours)' : '') + (c.locked ? ' (locked)' : '');
        case 'dark': return 'Too dark to see the exits';
        case 'back': return c.aria || 'Back to the directions';
        case 'more': return 'More exits';
        case 'page': return 'More choices';
        case 'srv': return c.aria || c.label;
        case 'menu': return 'Menu';
        }
        return '';
    }

    // A lit room's arrow with no exit that way, an arrow with no id (a tap
    // would send nothing), and the exits button with no other exits take no
    // tap. In the dark all six arrows do (ruling 4).
    function disabledOf(c) {
        return (c.kind === 'move' && ((!c.lit && !c.dark) || !c.id)) || (c.kind === 'other' && !c.lit) || !!c.held;
    }

    // Back's and More's words; touch-targets.test.js checks they fit their
    // heavy-edged buttons at both sizes.
    // No space beside the arrow (Malia, S21 check 2026-11-26): in the
    // monospaced deck font a space is a whole letter wide.
    var BACK_LABEL = '‹Back', MORE_LABEL = 'More›';

    // Draws cells into the deck element, replacing what it held. Text goes
    // in as textContent, never as markup (an exit name is server data). Each
    // button carries its cell's index in data-cell for the click handler
    // (dashboard.js).
    function render(deck, list, doc) {
        while (deck.firstChild) deck.removeChild(deck.firstChild);
        list.forEach(function (c, i) {
            if (c.kind === 'empty') {
                // A held slot greys with the deck under a free-text question (D28).
                deck.appendChild(textEl(doc, c.held ? 'deck-slot deck-held' : 'deck-slot', ''));
                return;
            }
            if (c.kind === 'note') {
                // The deck's note (plan 3f C13, C14, C22): words across span
                // cells, never a button, so it carries no data-cell.
                var note = doc.createElement('p');
                note.className = 'deck-note';
                note.textContent = c.text;
                note.style.setProperty('grid-column', 'span ' + c.span);
                deck.appendChild(note);
                return;
            }
            var b = doc.createElement('button');
            b.type = 'button';
            b.className = classOf(c);
            b.setAttribute('data-cell', String(i));
            b.setAttribute('aria-label', ariaOf(c));
            if (disabledOf(c)) b.disabled = true;
            // A picture (an item's icon, or a server art: icon) or else a
            // line icon. Which one is known from where it came, never read
            // back from the element: an <svg>'s className is an object in a
            // browser, not a string.
            var art = c.item ? itemIcon(doc, c.item) : (c.icon ? artIcon(doc, c.icon) : null);
            var icon = art || (!c.item && c.icon ? svgIcon(doc, c.icon, 'deck-icon') : null);
            if (icon) b.appendChild(icon);
            // With a picture above it, the label keeps to one line (E2).
            if (art) b.className += ' deck-has-art';
            if (c.item) b.className += ' deck-has-item';
            if (c.arrow) {
                b.appendChild(textEl(doc, 'deck-arrow', c.arrow));
                b.appendChild(textEl(doc, 'deck-letter', c.label));
            } else if (c.kind === 'exit') {
                b.appendChild(textEl(doc, 'deck-name', c.label));
            }
            if (c.kind === 'other') {
                b.appendChild(textEl(doc, 'deck-name', '⋯'));
                b.appendChild(textEl(doc, 'deck-name', 'exits'));
            } else if (c.kind === 'dark') {
                b.appendChild(svgIcon(doc, 'eye', 'deck-icon'));
                b.appendChild(textEl(doc, 'deck-name', 'Dark'));
            } else if (c.kind === 'back') {
                b.appendChild(textEl(doc, 'deck-name', BACK_LABEL));
            } else if (c.kind === 'more' || c.kind === 'page') {
                b.appendChild(textEl(doc, 'deck-name', MORE_LABEL));
            } else if (c.kind === 'srv') {
                // The server's short label, up to two lines (P18).
                if (c.long) b.setAttribute('data-long', '1');
                b.appendChild(textEl(doc, 'deck-label', c.label));
                // A stack's count, in the corner (the panel's .inv-qty).
                if (c.item && c.item.count > 1) b.appendChild(textEl(doc, 'deck-badge', '×' + c.item.count));
            } else if (c.kind === 'menu') {
                b.appendChild(svgIcon(doc, 'menu', 'deck-icon'));
                b.appendChild(textEl(doc, 'deck-name', 'Menu'));
                // What it opens. It is drawn closed; dashboard.js updates
                // aria-expanded in place on this button after drawing, so the
                // deck is not rebuilt (#938).
                b.setAttribute('aria-controls', 'dash-session dash-tabbar');
                b.setAttribute('aria-expanded', 'false');
            }
            if (c.locked || c.mark === 'locked') b.appendChild(svgIcon(doc, 'lock', 'deck-lock'));
            deck.appendChild(b);
        });
    }

    // Which cell takes the focus after a redraw, when the focus was on cell
    // `cell` inside the deck (render rebuilds every button, so the focused
    // one is gone; keyboard and screen reader users would land on the page
    // body). Opening the list focuses Back, closing it the exits button;
    // otherwise the same cell while it is still a live button, else the
    // first live button. The focus is never handed to a room's one other
    // exit (#1044), which Enter would walk through: when a level closes
    // beside it, or it takes the place of the server button that had the
    // focus (was: the cell drawn there before), the first live server button
    // takes the focus. -1 when no button may.
    function focusAfter(list, cell, levelWas, level, was) {
        function live(i) { var c = list[i]; return !!c && c.kind !== 'empty' && c.kind !== 'note' && !disabledOf(c); }
        function loneExit(i) { return live(i) && list[i].kind === 'exit' && !!list[i].slot; }
        function first(ok) { for (var i = 0; i < list.length; i++) if (ok(i)) return i; return -1; }
        var want = cell, closed = levelWas !== level && level === 'top' && first(loneExit) >= 0;
        if (closed || (was && was.kind === 'srv' && loneExit(cell))) {
            return first(function (i) { return list[i].kind === 'srv' && live(i); });
        }
        if (levelWas !== level) {
            var kind = level === 'exits' ? 'back' : 'other';
            var at = first(function (i) { return list[i].kind === kind; });
            if (at >= 0) want = at;
        }
        if (live(want)) return want;
        return first(function (i) { return live(i) && !loneExit(i); });
    }

    // st after a redraw of a grid from the cells was to list: a server
    // button (Stand, Cancel, a choice) that gave way to the room's one other
    // exit holds that exit for DOUBLE_TAP_MS, so a second tap meant for the
    // button never walks the player out (#1044). Only that exit: the T still
    // takes a fast tap.
    function slotHold(st, was, list, now) {
        var took = !!was && list.some(function (c, i) {
            return c.kind === 'exit' && c.slot && !!was[i] && was[i].kind === 'srv';
        });
        return took ? stateWith(st, { slotUntil: now + DOUBLE_TAP_MS }) : st;
    }

    // ---- The sideways bars (#938, plan 2c) --------------------------------
    // A sideways phone with the deck on folds the session bar and the tab
    // bar away; Menu brings both back over the game. folds: the deck shows
    // Menu now. shown: Menu brought them back. 'folded', 'shown', or '' for
    // the bars as always (dashboard.js sets it as #dashboard's data-bars).
    function barsState(folds, shown) {
        if (!folds) return '';
        return shown ? 'shown' : 'folded';
    }

    // After a click on a button in the bars: they fold again once the player
    // has picked something, unless the pick left one of the bars' own
    // dialogs open: the Settings menu, or Leave Game's question (plan 2c D5).
    function barsStayAfterPick(settingsOpen, confirmOpen) {
        return !!(settingsOpen || confirmOpen);
    }

    // ---- The server's buttons (touch arc spec 3, plan 3a-2, #779) -------
    // Spec docs/superpowers/specs/completed/2026-11-27-touch-command-bar-design.md,
    // section 6; approved mockup final-review.html (R20). The server builds
    // every button for the grid this client reports (deckReport): the top
    // level in Char.Buttons, a level in Char.Button.Level when asked
    // (Char.Button.Open). The client lays them out and sends back only ids.

    // Characters that fit one line of a button btn px wide (P18):
    // JetBrains Mono's letters are 0.6em of labelPx, plus spacing, inside a
    // 1px edge each side (touch-targets.test.js measures the same way).
    function cellCharsFor(btn, labelPx, spacing) {
        if (!(labelPx > 0)) return 0;
        return Math.max(0, Math.floor((btn - 2) / (0.6 * labelPx + (spacing || 0))));
    }

    // The deck report (Client.Display deck, section 6): the grid, the cells
    // the client keeps (the sideways Menu), whether the controls show (the
    // setting, never the moment: a keyboard or a tab does not change it,
    // plan 3a-2 decision B24) and the characters a cell line holds.
    function deckReport(s, touch, cellChars) {
        return {
            rows: s.rows, cols: s.cols,
            reserved: s.menu ? [s.rows * s.cols - 1] : [],
            touch: !!touch,
            cellChars: cellChars
        };
    }

    // Section 6: an Open with no Level after this long sends the deck back
    // to the top (P3). A protocol limit, not a balance number (plan 3a-2
    // decision B28).
    var OPEN_TIMEOUT_MS = 2000;

    // The deck's state: level 'top', 'exits' (2b's client list) or 'srv'
    // (a server Level, in srv); page; guardUntil (the hold); stayUntil (the
    // wait after a press in a stay level, which Menu and Back skip, review
    // M12); top (the last Char.Buttons); before (the last Char.Buttons
    // outside the choice states, which a question that wants typing greys,
    // plan 3f C103); pending ({id, seq, at}: the one Open outstanding); seq
    // (the last Open's number).
    function deckStart() {
        return { level: 'top', page: 0, guardUntil: 0, stayUntil: 0, top: null, before: null, srv: null, pending: null, seq: 0 };
    }

    // st with the fields of over replaced; st itself is never changed.
    function stateWith(st, over) {
        var r = {}, k;
        for (k in st) if (own(st, k)) r[k] = st[k];
        for (k in over) if (own(over, k)) r[k] = over[k];
        return r;
    }

    // Back to the top level: a deck replacement, so every cell holds.
    function toTop(st, now) {
        return stateWith(st, { level: 'top', page: 0, srv: null, pending: null, guardUntil: now + DOUBLE_TAP_MS, stayUntil: 0 });
    }

    // Char.Buttons arrived (null: the connection closed). A reset or a new
    // state goes to the top; otherwise an open level stays (section 6). In
    // a choice state another set of choices is a deck replacement too (plan
    // 3f C20): the card over the talk list, the next question and the next
    // page each hold every cell and end a choice's wait, so a quick second
    // tap on "1" never accepts the card it opened. A list re-shown with as
    // many choices (a heard topic now dim) keeps its page; any other starts
    // at page one. A message outside the choice states is also kept as the
    // deck before any question (C103).
    function buttonsIn(st, msg, now) {
        if (!msg || !msg.state) return stateWith(toTop(st, now), { top: null, before: null });
        var before = choiceState(msg) ? (st.before || null) : msg;
        if (msg.reset || !st.top || st.top.state !== msg.state) return stateWith(toTop(st, now), { top: msg, before: before });
        if (choiceState(msg) && choiceKey(st.top) !== choiceKey(msg)) {
            var page = splitChoices(st.top).list.length === splitChoices(msg).list.length ? st.page : 0;
            return stateWith(toTop(st, now), { top: msg, before: before, page: page });
        }
        return stateWith(st, { top: msg, before: before });
    }

    // The deck's grid changed shape (a rotation, P7). An open level or a
    // choice list goes back to the top at page one (the page split follows
    // the grid, plan 3f C38); the server resets for the new grid on the new
    // report. The deck before a question (C103) is dropped: its cells are
    // the old grid's, and only the server can lay them out again, which it
    // does when the question ends; until then the greyed deck is the T and
    // the exits button alone.
    function rotated(st) {
        var r = stateWith(st, { before: null });
        if (st.level !== 'top' || choiceState(st.top)) r = stateWith(r, { level: 'top', page: 0, srv: null, pending: null });
        return r;
    }

    // A Level arrived. Taken when it answers the Open outstanding (its seq)
    // or refreshes the open stay level (its first seq and parent, P1), and
    // only while the deck is in the state and room it was built for (P2);
    // a mismatched one sends the deck to the top, anything else is dropped.
    function levelIn(st, lv, roomNum, now) {
        if (!lv || !st.top) return st;
        var answers = !!st.pending && lv.seq === st.pending.seq;
        var refresh = !st.pending && st.level === 'srv' && !!st.srv && st.srv.stay &&
            lv.seq === st.srv.seq && lv.parent === st.srv.parent;
        if (!answers && !refresh) return st;
        if (lv.state !== st.top.state || lv.room !== roomNum) return toTop(st, now);
        return stateWith(st, { level: 'srv', srv: lv, page: refresh ? st.page : 0, pending: null, guardUntil: now + DOUBLE_TAP_MS, stayUntil: 0 });
    }

    // The Open outstanding had no Level in time (P3): back to the top; a
    // Level for it that comes later matches nothing and is dropped.
    function openTimedOut(st, now) {
        if (!st.pending || now - st.pending.at < OPEN_TIMEOUT_MS) return st;
        return toTop(st, now);
    }

    // The state after a tap's result r.
    function afterTap(st, r) {
        return stateWith(st, { level: r.level, page: r.page, guardUntil: r.guardUntil, stayUntil: r.stayUntil, srv: r.srv, pending: r.pending, seq: r.seq });
    }

    // A Room.Info arrived for room num (lastNum the room before): levelAfter
    // decides the level, and leaving any level for the top is a deck
    // replacement, so it goes through toTop and its 500 ms hold, clearing
    // the srv level and an Open in flight (review I4). Every caller that
    // reacts to a room change (dashboard.js setMoves) uses this, never
    // stateWith with levelAfter's answer.
    function roomIn(st, lastNum, num, model, now) {
        var level = levelAfter(st.level, lastNum, num, model);
        if (level === st.level) return st;
        return level === 'top' ? toTop(st, now) : stateWith(st, { level: level });
    }

    // A server button as a deck cell. plain: a special attack, drawn
    // without the shortcut's dotted edge (plan 3c O6). health: its slot on
    // the Health tab's grid, 0 when not there (healthCells). warn: why the
    // hazard edge is drawn, '' for none (plan 3e E8).
    function srvCell(b, pending) {
        return {
            kind: 'srv', id: b.id, label: b.label || '', aria: b.aria || b.label || '', icon: b.icon || '', item: b.item || null,
            dim: !!b.dim, long: !!b.long, opens: !!b.opens, longOpens: !!b.longOpens, home: b.home || 'fixed',
            plain: !!b.plain, health: b.health || 0, warn: typeof b.warn === 'string' ? b.warn : '', pending: !!pending && pending.id === b.id
        };
    }

    // The cells a level or a choice list owns on grid s: every cell empty
    // but Menu, kept in the sideways column's last cell, and slots, every
    // cell but the first (Back's) and Menu's, in order.
    function levelFrame(s) {
        var n = s.rows * s.cols, out = [], slots = [], i;
        for (i = 0; i < n; i++) out.push({ kind: 'empty' });
        for (i = 1; i < n; i++) if (!(s.menu && i === n - 1)) slots.push(i);
        if (s.menu) out[n - 1] = { kind: 'menu' };
        return { out: out, slots: slots };
    }

    // How count items page over owned slots with pins of them kept in place
    // on every page (plan 3f C3): one page when the items and pins fit;
    // otherwise More takes the last slot, the pins the slots before it and
    // per items the rest. p is page wrapped into the pages, so More cycles.
    // The one page split: levelCells and choiceCells both page through it.
    function pageSplit(count, owned, pins, page) {
        var more = count + pins > owned;
        var per = Math.max(1, owned - pins - (more ? 1 : 0));
        var pages = Math.max(1, Math.ceil(count / per));
        return { more: more, per: per, pages: pages, p: (((page || 0) % pages) + pages) % pages };
    }

    // A server level on the deck (P4, P5): Back in the first cell (the
    // server's from the second level, the client's own on the first), the
    // items laid by their list cell onto pages of the cells the level owns
    // (every cell but Back's and the reserved Menu), More last on a page
    // when the list runs past one (the server's More counts the same, plan
    // 3a-2 decision B6); Menu keeps the sideways column's last cell.
    function levelCells(lv, s, page, pending) {
        var f = levelFrame(s), out = f.out, slots = f.slots;
        out[0] = lv.back ? { kind: 'back', id: lv.back.id, aria: lv.back.aria || 'Back' }
                         : { kind: 'back', id: '', aria: 'Back to the main buttons' };
        var list = lv.items || [], last = -1;
        list.forEach(function (b) { if (b.cell > last) last = b.cell; });
        var g = pageSplit(last + 1, slots.length, 0, page);
        list.forEach(function (b) {
            if (b.cell >= g.p * g.per && b.cell < (g.p + 1) * g.per) out[slots[b.cell - g.p * g.per]] = srvCell(b, pending);
        });
        if (g.more) out[slots[slots.length - 1]] = { kind: 'page' };
        return out;
    }

    // ---- The choice states (plan 3f, touch arc spec 3 section 8) ---------
    // A prompt question's answers, a long reply's Next and Stop (or Next and
    // Topics, or Choose for a card, while a talk's reply pages: owner ruling
    // 4, C71, C99), a talk's topics or a card come in Char.Buttons' top, never as
    // a level: no Open and no level ids (C2). The server sends every choice
    // with its place in the list (cell from 1), its label as the deck shows
    // it (the server picks number or words, owner ruling 1; the client never
    // re-fits it), a kind back choice for the first cell (the card's Topics)
    // and pinned entries (a menu's or a card's Leave); the client lays them
    // out and pages them as it pages a level.
    var CHOICE_STATES = { prompt: true, pages: true, dialogue: true };

    // Whether a Char.Buttons message is in a choice state.
    function choiceState(top) { return !!top && own(CHOICE_STATES, top.state); }

    // A choice message's buttons by role: back (the first kind back
    // choice, or null), list (the commands that page, in cell order; a gap
    // closes up, C23) and pins (the commands kept in one cell, C3).
    function splitChoices(top) {
        var r = { back: null, list: [], pins: [] };
        (top.top || []).forEach(function (b) {
            if (b.kind === 'back') { if (!r.back) r.back = b; return; }
            if (b.kind !== 'command') return;
            (b.pin ? r.pins : r.list).push(b);
        });
        r.list.sort(function (a, b) { return a.cell - b.cell; });
        return r;
    }

    // What makes one choice deck another (C20): its ids, which the server
    // issues anew for each menu, question or page (C10), and its note.
    function choiceKey(top) {
        return (top.top || []).map(function (b) { return b.id; }).join(' ') + '|' + (top.note || '');
    }

    // A choice as a deck cell: a server cell (so a full queue and mode
    // dead refuse it as a press) marked as a choice; back draws Back's ring.
    function choiceCell(b, back) {
        return stateWith(srvCell(b, null), { choice: true, backShape: !!back });
    }

    // The note (C13, C14, C22) in the empty cells after the last button,
    // to the end of that row, as one cell spanning them; the list is then
    // shorter than the grid by span - 1, and render, the taps and
    // focusAfter all index the list. No empty cell after the last button:
    // no note (the game text says the same).
    function withNote(out, cols, text) {
        var last = -1, i, span = 0;
        for (i = 0; i < out.length; i++) if (out[i].kind !== 'empty' && out[i].kind !== 'menu') last = i;
        var start = last + 1;
        while (start + span < out.length && out[start + span].kind === 'empty' && (span === 0 || (start + span) % cols !== 0)) span++;
        if (!span) return out;
        var r = out.slice();
        r.splice(start, span, { kind: 'note', text: text, span: span });
        return r;
    }

    // A choice state on grid s at page: the back choice in the first cell
    // (else that cell stays empty, the mockup's empty Back slot), the list
    // from the second cell, each pinned entry right after the last choice
    // when the list fits one page and in the cell before More on every page
    // when it does not (guard 4), More in the last cell the list owns, Menu
    // kept; the note goes after the buttons. A choice state with no choices
    // at all is greyedCells', never drawn here.
    function choiceCells(top, s, page) {
        var f = levelFrame(s), out = f.out, slots = f.slots, c = splitChoices(top);
        if (c.back) out[0] = choiceCell(c.back, true);
        var g = pageSplit(c.list.length, slots.length, c.pins.length, page);
        c.list.slice(g.p * g.per, (g.p + 1) * g.per).forEach(function (b, k) { out[slots[k]] = choiceCell(b, false); });
        var at = g.more ? slots.length - 1 - c.pins.length : c.list.length;
        c.pins.forEach(function (b, k) { out[slots[at + k]] = choiceCell(b, false); });
        if (g.more) out[slots[slots.length - 1]] = { kind: 'page' };
        return top.note ? withNote(out, s.cols, top.note) : out;
    }

    // Whether a choice message has no choice to draw: a question that wants
    // typing (D28, C13), or a prompt with nothing asked yet.
    function noChoices(top) {
        var c = splitChoices(top);
        return !c.back && !c.list.length && !c.pins.length;
    }

    // A choice state with nothing to press (plan 3f C103, owner 2026-12-01:
    // Malia's S21 check found "an empty grid of missing buttons rather than
    // greyed out buttons"): the deck the player had before the question
    // (st.before, drawn as deckCells draws it; 2b's T alone when the page
    // has no deck before, just loaded), every cell held as the Map tab's T
    // is under a prompt (D31, C24), so nothing presses but Menu; the note
    // goes in the empty cells after the last button (withNote), and with no
    // empty cell there is no note (the game text asks the question too).
    function greyedCells(model, s, st) {
        var under = stateWith(st, { top: st.before || null, level: 'top', page: 0, srv: null, pending: null });
        var out = deckCells(model, s, under).map(function (c) { return c.kind === 'menu' ? c : stateWith(c, { held: true }); });
        return st.top.note ? withNote(out, s.cols, st.top.note) : out;
    }

    // The deck's Flee for the Map tab (plan 3c K17): the button the server
    // marks flee (Button.Flee, sent only in a fight); null when there is
    // none. The client never works it out from a cell or a name.
    function fleeOf(top) {
        var r = null;
        ((top && top.top) || []).forEach(function (b) { if (!r && b.kind === 'command' && b.flee) r = b; });
        return r;
    }

    // The Map tab's cells (plan 2c; D31, plan 3f C15, plan 3c K17): 2b's T
    // and exits from Room.Info, never a server level or the choices (plan
    // 3a-2 decision B23). Under a prompt the arrows, the exits button and
    // the Dark tile hold (the server refuses a press until the question is
    // answered); while pages wait or a talk is open they stay live (a move
    // ends the paging or breaks off the talk, as typing does). In a fight
    // the arrows dim and still press (the game refuses them with the
    // fight's line, S35), the exits button holds (the deck has none in a
    // fight, K1) and the T's first cell (the up arrow's, on both Map grids)
    // is the deck's Flee, live, with the deck's id (P11). The page of 2b's
    // exits list is the deck's only while the level is shared.
    function mapCells(model, ms, st) {
        var level = st.level === 'srv' ? 'top' : st.level;
        var out = cells(model, ms, level, level === st.level ? st.page : 0);
        var top = st.top;
        if (!top) return out;
        if (top.state === 'combat') {
            out = out.map(function (c) {
                if (c.kind === 'move') return stateWith(c, { combat: true });
                return inExitsSlot(c) ? stateWith(c, { held: true }) : c;
            });
        } else if (top.state === 'prompt') {
            out = out.map(function (c) {
                return c.kind === 'move' || inExitsSlot(c) || c.kind === 'dark' ? stateWith(c, { held: true }) : c;
            });
        }
        var flee = fleeOf(top);
        if (flee && level === 'top' && out.length) out[0] = srvCell(flee, st.pending);
        return out;
    }

    // The deck's cells with the server's buttons: a choice state (prompt,
    // pages, dialogue) is drawn from its choices alone, which replace the T
    // (plan 3f C2, C15); an open server level is drawn whole; at the top,
    // 2b's T and exits cells from Room.Info (plan 3a-1 decision A2) as the
    // state shows them (none in a fight, plan 3c K1), then Char.Buttons'
    // role and shortcut buttons in their cells (plan 3a-2 decisions B23,
    // B27). Before any Char.Buttons it is 2b's deck. A choice state with no
    // choices greys the deck before it (greyedCells, C103).
    function deckCells(model, s, st) {
        if (choiceState(st.top) && noChoices(st.top)) return greyedCells(model, s, st);
        if (choiceState(st.top)) return choiceCells(st.top, s, st.page);
        if (st.level === 'srv' && st.srv) return levelCells(st.srv, s, st.page, st.pending);
        var out = cells(model, s, st.level === 'srv' ? 'top' : st.level, st.page);
        var top = st.top;
        if (!top || st.level === 'exits') return out;
        out.forEach(function (c, i) {
            if (top.state === 'combat' && (c.kind === 'move' || inExitsSlot(c) || c.kind === 'dark')) {
                // Flee, the special attacks and the contextual cells take
                // these places (plan 3c K1); a place the server leaves empty
                // stays empty.
                out[i] = { kind: 'empty' };
            } else if ((inExitsSlot(c) || c.kind === 'dark') && top.state !== 'free') {
                // Other exits is the free state's only. Asleep the server sends
                // Wake in this place (plan 3b-0b) and the loop below draws it
                // over the blank; with no button there the blank is right.
                out[i] = { kind: 'empty' };
            }
        });
        (top.top || []).forEach(function (b) {
            if (b.kind !== 'command' || b.cell < 0 || b.cell >= out.length || out[b.cell].kind === 'menu') return;
            out[b.cell] = srvCell(b, st.pending);
        });
        return out;
    }

    // ---- The Health tab's buttons (plan 3c, owner rulings O3 to O5) -------
    // On a phone an open tab takes the deck's place, so the Health tab
    // carries buttons of its own beside the bars, always while it is open:
    // four rows of two (layout B, O5), the deck's own buttons with the
    // deck's ids (P11), tapped and long pressed through the deck's path
    // (dashboard.js _deckTap, grid "vitals").

    // The Health tab's grid at the deck's button size (one size rule, guard
    // 6). Upright: four rows of two, 2 * 48 + 8 + 2 * 8 = 120px wide at
    // 48px. Sideways (owner ruling O8, 2026-12-02): two rows of four, as
    // the Map tab's grid (mapShape), with a 4px pad, so its 2 * 48 + 8 +
    // 2 * 4 = 112px fit the Map's card floor in a fight (dashboard.css, the
    // phone block's #dash-drawer cap; touch-targets.test.js MAP_CARD_MIN).
    // The slots (Button.Health 1 to 8) are laid row by row either way.
    var HEALTH_SIDE_PAD = 4;
    function healthShape(deck, sideways) {
        return sideways ? make(2, 4, deck.button, deck.gap, false, false, HEALTH_SIDE_PAD)
                        : make(4, 2, deck.button, deck.gap, false, false);
    }

    // The Health tab's cells for the deck's state st, laid on hs
    // (healthShape). A server level open (Attack's pick, a special attack's
    // pick) is drawn whole, as the deck draws it, so a button that opens
    // works here as there. Otherwise each button of the top and of Top.Side
    // (the special attacks out of a fight, K29) sits at the slot the server
    // names, its health (Button.Health, from internal/buttons layout.go
    // healthSlots): the client keeps no copy of the deck's places. A button
    // with no slot is not drawn here; a slot with no button stays empty, so
    // the others keep their places.
    function healthCells(st, hs) {
        if (st.level === 'srv' && st.srv) return levelCells(st.srv, hs, st.page, st.pending);
        var n = hs.rows * hs.cols, out = [], i, top = st.top;
        for (i = 0; i < n; i++) out.push({ kind: 'empty' });
        if (!top) return out;
        (top.top || []).concat(top.side || []).forEach(function (b) {
            if (b.kind !== 'command') return;
            var c = srvCell(b, st.pending);
            if (c.health >= 1 && c.health <= n) out[c.health - 1] = c;
        });
        return out;
    }

    // Draws list into deck keeping each button's element where the kind of
    // element is unchanged (D12: a finger down on a button must not lose it
    // to a rebuild). A list of another length is drawn afresh.
    function patch(deck, list, doc) {
        if (deck.children.length !== list.length) { render(deck, list, doc); return; }
        var fresh = doc.createElement('div');
        render(fresh, list, doc);
        var made = Array.prototype.slice.call(fresh.children);
        var have = Array.prototype.slice.call(deck.children);
        made.forEach(function (nu, i) {
            var old = have[i];
            // A note is words, never under a finger: it is swapped whole, so
            // its span (a style this patch does not copy) is always its own.
            if (old.tagName !== nu.tagName || /^p$/i.test(nu.tagName)) { deck.replaceChild(nu, old); return; }
            old.className = nu.className;
            ['aria-label', 'data-cell', 'data-long', 'aria-controls', 'aria-expanded'].forEach(function (k) {
                var v = nu.getAttribute(k);
                if (v === null) old.removeAttribute(k); else old.setAttribute(k, v);
            });
            old.disabled = nu.disabled;
            while (old.firstChild) old.removeChild(old.firstChild);
            while (nu.firstChild) { var ch = nu.firstChild; nu.removeChild(ch); old.appendChild(ch); }
        });
    }

    return {
        KEY: KEY, AUTOMATIC_SHOWS: AUTOMATIC_SHOWS,
        readPref: readPref, writePref: writePref, deckOn: deckOn,
        shape: shape, slotShows: slotShows, fieldOf: fieldOf,
        rowFade: rowFade, scrollLeftToShow: scrollLeftToShow,
        moves: moves, T_DIRS: T_DIRS, DIAGONALS: DIAGONALS, NAME_LETTERS: NAME_LETTERS,
        cells: cells, levelAfter: levelAfter, tap: tap, DOUBLE_TAP_MS: DOUBLE_TAP_MS,
        render: render, lineIcon: lineIcon, focusAfter: focusAfter, slotHold: slotHold, BACK_LABEL: BACK_LABEL, MORE_LABEL: MORE_LABEL,
        mapShape: mapShape, barsState: barsState, barsStayAfterPick: barsStayAfterPick,
        cellCharsFor: cellCharsFor, deckReport: deckReport,
        OPEN_TIMEOUT_MS: OPEN_TIMEOUT_MS, deckStart: deckStart, stateWith: stateWith, buttonsIn: buttonsIn, rotated: rotated, levelIn: levelIn,
        openTimedOut: openTimedOut, afterTap: afterTap, roomIn: roomIn,
        levelCells: levelCells, deckCells: deckCells, patch: patch,
        choiceCells: choiceCells, mapCells: mapCells, choiceState: choiceState,
        healthShape: healthShape, healthCells: healthCells,
        BTN: BTN, GAP: GAP, SMALL_BTN: SMALL_BTN, SMALL_GAP: SMALL_GAP, PAD: PAD, SIDE_EDGES: SIDE_EDGES, SMALL_SPACING: SMALL_SPACING
    };
}));
