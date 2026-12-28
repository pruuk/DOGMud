/* dashboard.js: Dashboard controller and the layout ladder (owner 2026-11-12).
 * The game window is on the left, exactly as wide as 80 columns
 * (setGameWidth, from termfit.js). The side panels take the room right of
 * it, in #dash-panels, and layoutpick.js picks one of four modes from that
 * room:
 *   wide   : Layout D, every side panel open (spec ruling 9), when its
 *            square Map would be at least 300px (owner 2026-11-15)
 *   column : Map, Health and Conditions open; the other four on the tab bar
 *   slim   : Health and Conditions open; the other five on the tab bar
 *   phone  : every side panel on the tab bar under the game
 * One tab bar and slide-up drawer serve column, slim and phone; the CSS
 * hides the buttons of the panels a mode keeps open. Pop-out windows are a
 * wide-only feature.
 *
 * Touch frame (plan 1a, 2026-11-21): on a phone the tab card moves into the
 * touch slot under the game text (_placeDrawer), so an open tab pushes the
 * game up instead of covering its newest lines. applyDeck shows the controls
 * deck in the same slot when the Touch controls setting turns it on
 * (touchdeck.js).
 */
"use strict";

(function () {

  var SIDE_PANELS = ["map", "quests", "vitals", "art", "chat", "status", "trig"];

  // The game column is termfit's 80-column width plus the Game panel's
  // border (1px each side, dashboard.css .dash-panel) and 4px of slack: a
  // page zoomed below 100% snaps the border to a device pixel and the fit
  // addon rounds a pixel away, which gave 79 columns without it (plan 5,
  // Task 7 step 2). termfit caps the terminal at 80, so the slack is harmless.
  var FEED_BORDER = 2, SLACK = 4;

  // The modes whose side panels open from the tab bar, and each mode's
  // enter and exit.
  var TABBED = { column: true, slim: true, phone: true };
  var ENTER = { wide: "_enterWide", column: "_enterColumn", slim: "_enterSlim", phone: "_enterPhone" };
  var EXIT = { column: "_exitColumn", slim: "_exitSlim", phone: "_exitPhone" };

  // Saved layout: folded and popped-out panels and the pop-out windows'
  // sizes and places. v1 also held a column arrangement and widths, which
  // the ladder replaced; restoreLayout carries the rest over once.
  var LAYOUT_KEY = "dogmud.dashboard.layout.v2";
  var OLD_LAYOUT_KEY = "dogmud.dashboard.layout.v1";

  // Game tab names and line icons, used by the one tab bar.
  // Names are client-only labels (2026-11-01); the panel ids stay as they
  // are. Icons are 24x24 stroke paths so they look the same on every device,
  // unlike emoji.
  var PANEL_TABS = {
    map:    { label: "Map",        icon: ["M3 6l6-2 6 2 6-2v14l-6 2-6-2-6 2z", "M9 4v14M15 6v14"] },
    quests: { label: "Quests",     icon: ["M7 3h10a2 2 0 0 1 2 2v14l-3-2-3 2-3-2-3 2V5a2 2 0 0 1 2-2z", "M9 8h6M9 12h4"] },
    vitals: { label: "Health",     icon: ["M12 20s-7-4.4-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.6-7 10-7 10z", "M7 12h3l1.5-2 2 4 1.5-2H17"] },
    art:    { label: "Inventory",  icon: ["M6 8h12l-1 12H7z", "M9 8V6a3 3 0 0 1 6 0v2", "M9 13h6"] },
    chat:   { label: "Comms",      icon: ["M4 5h16v10H9l-5 4z", "M8 9h8M8 12h5"] },
    status: { label: "Conditions",   icon: ["M12 3l7 3v5c0 5-3 8-7 10-4-2-7-5-7-10V6z", "M9 12l2 2 4-4"] },
    trig:   { label: "Automation", icon: ["M12 6a7 7 0 1 0 0 14a7 7 0 1 0 0-14z", "M12 9v4l3 2M9 3h6"] },
  };

  // One round-icon tab bar with a single name pill (design 2026-11-01).
  // The pill rests on the open tab and slides to a hovered or keyboard-focused
  // circle as a preview, then slides back. Touch has no hover, so on touch the
  // pill moves only when a tap opens a tab. onPick(name) runs on click.
  function makeTabBar(extraClass, onPick) {
    var bar = document.createElement("div");
    bar.className = "gtabs " + extraClass;
    bar.setAttribute("role", "group");
    bar.setAttribute("aria-label", "Game panels");

    var pill = document.createElement("span");
    pill.className = "gtab-pill";
    pill.setAttribute("aria-hidden", "true");
    bar.appendChild(pill);

    SIDE_PANELS.forEach(function (name) {
      var tab = PANEL_TABS[name];
      var btn = document.createElement("button");
      btn.type = "button";
      btn.className = "gtab";
      btn.dataset.panel = name;
      btn.setAttribute("aria-label", tab.label);
      btn.setAttribute("aria-pressed", "false");
      // The client's one line-icon builder (touchdeck.js, which the page
      // loads before this file).
      if (window.TouchDeck) btn.appendChild(window.TouchDeck.lineIcon(document, 24, tab.icon));
      btn.addEventListener("click", function () { onPick(name); });
      bar.appendChild(btn);
    });

    var openName = null;

    function place(btn, preview) {
      if (!btn) { pill.classList.remove("shown"); return; }
      // Phone bar with no panel open: there is no strip above the bar for the
      // name, so a hover preview would sit over the command box. Skip it.
      if (preview && !openName && extraClass === "gtabs-phone") { pill.classList.remove("shown"); return; }
      pill.textContent = PANEL_TABS[btn.dataset.panel].label;
      pill.classList.toggle("preview", !!preview);
      pill.classList.add("shown");
      var centre = btn.offsetLeft + btn.offsetWidth / 2;
      var w = pill.offsetWidth;
      // Clamp so an end name never leaves the bar (or the screen).
      var x = Math.max(0, Math.min(centre - w / 2, bar.clientWidth - w));
      pill.style.transform = "translateX(" + Math.round(x) + "px)";
    }
    function openBtn() {
      return openName ? bar.querySelector('.gtab[data-panel="' + openName + '"]') : null;
    }
    function rest() { place(openBtn(), false); }

    bar.addEventListener("pointerover", function (e) {
      if (e.pointerType === "touch") return;
      var t = e.target.closest(".gtab");
      if (t) place(t, t.dataset.panel !== openName);
    });
    bar.addEventListener("pointerleave", function () {
      // A keyboard user's focused circle keeps its preview; otherwise go home.
      var f = document.activeElement;
      if (f && bar.contains(f) && f.matches(":focus-visible")) place(f, f.dataset.panel !== openName);
      else rest();
    });
    bar.addEventListener("focusin", function (e) {
      var t = e.target.closest(".gtab");
      if (t && t.matches(":focus-visible")) place(t, t.dataset.panel !== openName);
    });
    bar.addEventListener("focusout", function (e) {
      if (!bar.contains(e.relatedTarget)) rest();
    });

    return {
      el: bar,
      // Mark a tab open (or none with null) and rest the pill on it.
      setOpen: function (name) {
        openName = name;
        bar.querySelectorAll(".gtab").forEach(function (btn) {
          var on = btn.dataset.panel === name;
          btn.classList.toggle("open", on);
          // Screen readers hear which tab is open (#731).
          btn.setAttribute("aria-pressed", on ? "true" : "false");
        });
        rest();
      },
      // Re-measure after the bar is shown or resized (offsets are 0 while hidden).
      relayout: rest,
      // The open tab's button, null with none open.
      openBtn: openBtn,
    };
  }

  var Dashboard = {
    mode: null,         // current mode: "wide" | "column" | "slim" | "phone"
    gameW: null,        // the measured game column's width in px, or null before termfit measures it (the layout then uses LayoutPick.GAME_W_DEFAULT)
    ready: false,       // init has run: setGameWidth may be called

    // DOM refs created once
    _phoneTabs: null,   // makeTabBar() handle
    _tabbar: null,
    _drawer: null,
    _drawerBody: null,
    _drawerClose: null, // the phone card's ✕ button
    _slot: null,        // #touch-slot, under the game text (touch frame plan 1a)
    _deck: null,        // #touch-deck, inside the slot
    // Moving by touch (plan 2b): the last Room.Info and Commands.State mode,
    // the deck's level and tap memory (touchdeck.js tap), the cells each grid
    // drew, and the page's senders (setDeckSender).
    _moves: null,
    _movesNum: null,
    _deckMode: "",
    // The deck's protocol state (touchdeck.js deckStart, plan 3a-2).
    _deckState: { level: "top", page: 0, guardUntil: 0, stayUntil: 0, top: null, before: null, srv: null, pending: null, seq: 0 },
    // A finger is down on a grid (D12), the server's queue is full (spec
    // 2c), and the shape last drawn, to see a rotation (P7).
    _fingerDown: false,
    // The cell the finger went down on ({which, i, cell}): the press sends
    // that cell's id, never what a patch drew there since (review I3).
    _fingerCell: null,
    _queueFull: false,
    _deckShapeKey: "",
    // What each grid last drew (cells, their JSON, the level): the deck in
    // the slot, and the Map tab's buttons (plan 2c), which share
    // _deckState, the model and the senders (D2).
    _deckMemo: { sig: "", cells: [], level: "top" },
    _mapDeck: null,     // #map-deck, beside the map (plan 2c)
    _mapMemo: { sig: "", cells: [], level: "top" },
    _gridInView: "deck", // "map" or "vitals" while that tab's buttons show, else "deck"
    // The Health tab's buttons (touch arc plan 3c, O3 to O5): their grid
    // beside the bars (#vitals-deck) and what it last drew.
    _vitalsDeck: null,
    _vitalsMemo: { sig: "", cells: [], level: "top" },
    // The sideways bars (#938, plan 2c): whether Menu brought them back.
    _barsShown: false,
    // The deck report (touch arc spec 3, plan 3a-2): the sender, the JSON
    // last sent, and the last shape drawn (reported with touch off too).
    _deckReport: null,
    _deckReported: "",
    _lastShape: null,

    // folds: the deck shows Menu now (a sideways phone with the deck on).
    // Sets data-bars on #dashboard (never on the root, which the keyboard
    // watch observes), and forgets a shown state once nothing folds.
    _setBars: function (folds) {
      var TD = window.TouchDeck, dash = document.getElementById("dashboard");
      if (!folds) this._barsShown = false;
      if (!TD || !dash || !dash.dataset) return;
      var state = TD.barsState(!!folds, this._barsShown);
      if ((dash.dataset.bars || "") === state) return;
      if (state) dash.dataset.bars = state; else delete dash.dataset.bars;
    },

    // The bars Menu brought back (#938) fold again when the player picks
    // something in them, unless the pick left one of their own dialogs
    // open (Settings, Leave Game's question; plan 2c D5), or taps anywhere
    // else. Escape folds them and hands the focus back to Menu (D7).
    _wireBars: function () {
      var self = this;
      // A live deck button is left to its own tap (_deckTap folds the bars);
      // a gap in the deck, or a disabled slot, is a tap elsewhere.
      document.addEventListener("pointerdown", function (e) {
        if (!self._barsShown) return;
        var t = e.target;
        if (t && t.closest && t.closest("#dash-session, #dash-tabbar, .deck-menu, .deck-grid button[data-cell]:not(:disabled)")) return;
        self._foldBars(false);
      }, true);
      document.addEventListener("click", function (e) {
        if (!self._barsShown) return;
        var t = e.target;
        if (!(t && t.closest && t.closest("#dash-session button, #dash-tabbar button"))) return;
        // After the page's own handler has opened or closed its dialog.
        setTimeout(function () {
          if (!self._barsShown) return;
          var menu = document.getElementById("settings-menu");
          var confirm = document.getElementById("sess-confirm");
          if (window.TouchDeck.barsStayAfterPick(!!menu && !menu.hidden,
              !!confirm && confirm.style.display !== "none")) return;
          self._foldBars(false);
        }, 0);
      });
      // Capture phase: the page's own Escape handlers (Settings) run after
      // this, so a dialog still open here is the one this Escape belongs to.
      // The bars stay for it; the next Escape folds them (D7).
      document.addEventListener("keydown", function (e) {
        if (e.key !== "Escape" || !self._barsShown) return;
        var menu = document.getElementById("settings-menu");
        var confirm = document.getElementById("sess-confirm");
        if (window.TouchDeck.barsStayAfterPick(!!menu && !menu.hidden,
            !!confirm && confirm.style.display !== "none")) return;
        self._foldBars(true);
      }, true);
    },

    // Folds the bars Menu brought back. The focus goes to Menu when it was
    // inside the bars (they are display:none once folded) or when force says
    // so (Escape), so a keyboard player is never left on nothing.
    _foldBars: function (force) {
      var a = document.activeElement;
      var inBars = !!a && ["dash-session", "dash-tabbar"].some(function (id) {
        var bar = document.getElementById(id);
        return !!bar && !!bar.contains && bar.contains(a);
      });
      this._showBars(false);
      if (!force && !inBars) return;
      var menuBtn = document.querySelector(".deck-menu");
      if (menuBtn) menuBtn.focus();
    },

    // Menu shows the bars, or folds them again.
    _showBars: function (on) {
      this._barsShown = !!on;
      this.applyDeck();
    },
    _deckPress: null,
    _deckType: null,

    // ---------------------------------------------------------------
    // Public entry point
    // ---------------------------------------------------------------
    init: function () {
      // Record each side panel's home column so we can restore later.
      // Order within each col is preserved by the original DOM order.
      // Every panel, not only the side ones: redock() needs the Game
      // panel's home too, or a docked Game window lands under the command
      // box (BAR finding, 2026-11-02).
      document.querySelectorAll("#dashboard .dash-panel").forEach(function (panel) {
        var col = panel.closest(".dash-col");
        if (col) panel.dataset.homeCol = col.id;
      });

      // Build tab-bar and drawer (OUTSIDE #dashboard, appended to body
      // parent so position:fixed is not clipped by the grid container)
      this._buildPhone();

      // The touch slot and its deck (plan 1a). Absent in a page without them.
      this._slot = document.getElementById("touch-slot");
      this._deck = document.getElementById("touch-deck");
      this._mapDeck = document.getElementById("map-deck");
      this._vitalsDeck = document.getElementById("vitals-deck");
      // One click handler per button grid (plan 2b, 2c, 3c). A disabled
      // button gets no click.
      var deckOwner = this;
      [[this._deck, "deck"], [this._mapDeck, "map"], [this._vitalsDeck, "vitals"]].forEach(function (g) {
        if (!g[0]) return;
        g[0].addEventListener("click", function (e) {
          var b = e.target && e.target.closest ? e.target.closest("button[data-cell]") : null;
          if (b && !b.disabled) deckOwner._deckTap(Number(b.getAttribute("data-cell")), g[1]);
        });
        // While a finger is down a redraw patches in place (D12), and the
        // cell under it is remembered so the press names what the finger
        // went down on (review I3).
        g[0].addEventListener("touchstart", function (e) {
          var b = e.target && e.target.closest ? e.target.closest("button[data-cell]") : null;
          deckOwner._deckFingerDown(b ? Number(b.getAttribute("data-cell")) : -1, g[1]);
        }, { passive: true });
        g[0].addEventListener("touchend", function () { deckOwner._deckFingerEnd(); }, { passive: true });
        g[0].addEventListener("touchcancel", function () { deckOwner._deckFingerUp(); }, { passive: true });
      });

      // Apply the first mode, from the page's game width (pageGameWidth).
      this.setGameWidth(this.pageGameWidth());
      this.ready = true;

      // Window resize listener
      var self = this;
      window.addEventListener("resize", function () {
        self._apply();
        self._relayoutTabs();
      });
      // The laptop column follows Health (a member joins or leaves) and the
      // panel area (the tab name pill changes its padding) as well as the
      // window (plan 7c).
      if (window.ResizeObserver) {
        var arrange = new ResizeObserver(function () {
          // Next frame: a swap resizes Health inside this callback, which
          // the browser reports as a ResizeObserver loop (review 2026-11-15).
          if (self._arrangeQueued) return;
          self._arrangeQueued = true;
          requestAnimationFrame(function () { self._arrangeQueued = false; self._arrangeColumn(); });
        });
        if (document.getElementById("vitals-bars")) arrange.observe(document.getElementById("vitals-bars"));
        if (document.getElementById("dash-panels")) arrange.observe(document.getElementById("dash-panels"));
      }
      this._watchComms();
      // The name pill is measured in pixels: measure again once the web font lands.
      if (document.fonts && document.fonts.ready) {
        document.fonts.ready.then(function () { self._relayoutTabs(); });
      }

      // The on-screen keyboard covers the deck (webclient.html sets
      // keyboard-open on this page's root). Act only on a change of that
      // class; applyDeck never touches the root's classes, so this cannot loop.
      if (window.MutationObserver) {
        var kbd = document.documentElement.classList.contains("keyboard-open");
        new MutationObserver(function () {
          var now = document.documentElement.classList.contains("keyboard-open");
          if (now === kbd) return;
          kbd = now;
          self.applyDeck();
        }).observe(document.documentElement, { attributes: true, attributeFilter: ["class"] });
      }
      // Plan 1b: what steps aside depends on which field is being typed in,
      // and focus can move between fields (the command box, the Automation
      // dialog) while the keyboard stays up, which the class watch above
      // does not see.
      var onFocusMove = function () {
        if (document.documentElement.classList.contains("keyboard-open")) self.applyDeck();
      };
      document.addEventListener("focusin", onFocusMove);
      document.addEventListener("focusout", onFocusMove);
      this._wireBars();

      // Folding, pop-out and the saved layout
      this.initCollapse   && this.initCollapse();
      this.initPopout     && this.initPopout();
      this.restoreLayout  && this.restoreLayout();
      // The sideways phone note (plan 6).
      this._watchSideways && this._watchSideways();
      this._watchSubtabRows();
    },

    // The game window's width at 80 columns (termfit.js widthFor80), or
    // null before it is measured. The game column is that plus the Game
    // panel's border and the slack; the CSS reads it as --game-w on the
    // root (not #dashboard: the tab bar and drawer live outside it). Until
    // termfit measures, the column is LayoutPick.GAME_W_DEFAULT, so a
    // desktop never gets the phone layout only for lack of a width. The
    // wide, column and slim grids use var(--game-w) with no fallback, so
    // it is always set.
    // The game width the page has for the layout now (webclient-pure.html,
    // plan 5 Task 8). termfit reports before this script sets itself up,
    // so the page keeps its numbers on window. Until the web font is in
    // (window.dogmudFontReady), a width measured in the fallback font is
    // about 80px narrow, so the layout takes the width the font will give
    // (window.dogmudPredictGameWidth), and nothing moves when it lands.
    // Null when the page has neither: the default column holds.
    pageGameWidth: function () {
      if (window.dogmudFontReady) return window.dogmudGameWidth || null;
      return typeof window.dogmudPredictGameWidth === "function" ?
        window.dogmudPredictGameWidth() || null : null;
    },

    setGameWidth: function (px) {
      this.gameW = px ? px + FEED_BORDER + SLACK : null;
      document.documentElement.style.setProperty("--game-w",
        (this.gameW || LayoutPick.GAME_W_DEFAULT) + "px");
      this._apply();
    },

    // ---------------------------------------------------------------
    // Reset layout
    // ---------------------------------------------------------------
    // Reset the dashboard to its default arrangement IN PLACE — no page reload,
    // so the websocket (and the player's session) stays connected. Falls back to
    // the old hard reload only if something unexpected throws.
    resetLayout: function () {
      var self = this;
      try {
        // 1. Dock any popped-out panels (closing the WinBox re-docks via onclose).
        if (this._popped) {
          Object.keys(this._popped).forEach(function (name) {
            var wb = self._popped[name];
            if (wb && typeof wb.close === "function") wb.close();
            else if (self.redock) self.redock(name);
          });
        }
        // 2. Un-collapse every panel.
        document.querySelectorAll(".dash-panel.collapsed").forEach(function (p) {
          p.classList.remove("collapsed");
        });
        // 3. Re-home panels in their page order by entering the current
        //    mode again, whichever of the four it is.
        this._poppedWhileNarrow = null;
        this._boxGeom = null;
        document.querySelectorAll(".dash-panel").forEach(function (p) { p.style.display = ""; });
        if (this.mode && ENTER[this.mode]) this[ENTER[this.mode]]();
        // 4. Forget the persisted layout so a later reload also starts clean.
        try { localStorage.removeItem(LAYOUT_KEY); } catch (e) {}
        // 5. Confirm — no disconnect this time.
        this._toast("Layout reset to default.");
      } catch (e) {
        // Anything unexpected: fall back so the button always does *something*.
        try { localStorage.removeItem(LAYOUT_KEY); } catch (e2) {}
        location.reload();
      }
    },

    _relayoutTabs: function () {
      if (TABBED[this.mode] && this._phoneTabs) this._phoneTabs.relayout();
    },

    // Brief, self-dismissing notification (bottom-center, leather-styled).
    // opts: { ms } how long it shows (2.6s by default); { lifted } sits it
    // above the command box and tab bar, for phones (plan 6).
    _toast: function (msg, opts) {
      opts = opts || {};
      var t = document.createElement("div");
      t.className = "dash-toast" + (opts.lifted ? " lifted" : "");
      t.setAttribute("role", "status");
      document.body.appendChild(t);
      // Text goes in after the live region is in the page, so a screen
      // reader announces it (VoiceOver skips text inserted with the element).
      requestAnimationFrame(function () { t.textContent = msg; t.classList.add("show"); });
      setTimeout(function () {
        t.classList.remove("show");
        setTimeout(function () { if (t.parentNode) t.parentNode.removeChild(t); }, 400);
      }, opts.ms || 2600);
    },

    // A phone turned sideways gets one note per browser tab (layout spec
    // ruling 15, plan 6), at load or when it turns.
    _sidewaysMemo: {},
    _watchSideways: function () {
      var self = this;
      var VF = window.ViewportFit;
      if (!VF) return;
      function check() {
        var coarse = !!(window.matchMedia && window.matchMedia("(pointer: coarse)").matches);
        if (!VF.isSidewaysPhone(screen.width, screen.height, VF.orientationType(window), coarse)) return;
        var store = null;
        try { store = window.sessionStorage; } catch (e) { /* blocked: memo alone */ }
        if (!VF.takeSidewaysToast(store, self._sidewaysMemo)) return;
        self._toast(VF.SIDEWAYS_TOAST, { ms: 4000, lifted: true });
        // Shown once: stop watching.
        window.removeEventListener("orientationchange", check);
        window.removeEventListener("resize", check);
      }
      check();
      window.addEventListener("orientationchange", check);
      window.addEventListener("resize", check);
    },

    // A phone's sub-tab rows scroll sideways (plan 1c): each fades at the
    // edge with more (touchdeck.js rowFade). Off a phone the classes are set
    // too but the stylesheet only draws them on a phone.
    _fadeRow: function (row) {
      var TD = window.TouchDeck;
      if (!TD || !row) return;
      var f = TD.rowFade(row.scrollLeft, row.clientWidth, row.scrollWidth);
      row.classList.toggle("fade-left", f.left);
      row.classList.toggle("fade-right", f.right);
    },
    _watchSubtabRows: function () {
      var self = this;
      var rows = document.querySelectorAll(".subtabs");
      rows.forEach(function (row) {
        row.addEventListener("scroll", function () { self._fadeRow(row); }, { passive: true });
        self._fadeRow(row);
      });
      window.addEventListener("resize", function () { rows.forEach(function (r) { self._fadeRow(r); }); });
    },
    // The open sub-tab in a panel's row scrolls into view (plan 1c).
    _showOpenSubtab: function (panel) {
      var TD = window.TouchDeck;
      var row = panel ? panel.querySelector(".subtabs") : null;
      var item = row ? row.querySelector(".subtab.active") : null;
      if (!TD || !row) return;
      if (item) {
        var left = item.getBoundingClientRect().left - row.getBoundingClientRect().left + row.scrollLeft;
        row.scrollLeft = TD.scrollLeftToShow(left, item.offsetWidth, row.scrollLeft, row.clientWidth);
      }
      this._fadeRow(row);
    },

    // The phone tips (plan 1c): once per device each, a few seconds after a
    // character enters the world, so the Enter Game tap's full screen has
    // taken hold first. Called by webclient-pure.html markInGame. The outer
    // page (webclient.html WebclientFrame) knows full screen and Desktop
    // site; opened on its own this page shows no tip.
    _tipMemo: {},
    maybePhoneTip: function () {
      var self = this;
      var VF = window.ViewportFit;
      if (!VF) return;
      setTimeout(function () {
        var outer = null, win = null;
        try {
          win = window.parent !== window ? window.parent : null;
          outer = win ? win.WebclientFrame : null;
        } catch (e) { return; }
        if (!outer || !outer.desktopSite) return;
        var coarse = !!(window.matchMedia && window.matchMedia("(pointer: coarse)").matches);
        var standalone = !!((win.matchMedia && win.matchMedia("(display-mode: standalone)").matches) ||
                            win.navigator.standalone === true);
        var kind = VF.phoneTip({
          phone: VF.isPhone(screen.width, screen.height) && coarse,
          ipad: VF.isIPad(win.navigator),
          desktopSite: outer.desktopSite(),
          standalone: standalone,
          turnedOff: outer.turnedOff(),
          canFullScreen: outer.canFullScreen(),
          fullScreenOn: outer.isFullScreen()
        });
        if (!kind) return;
        var store = null;
        try { store = window.localStorage; } catch (e) { /* blocked: memo alone */ }
        if (!VF.takeOnce(store, VF.TIP_KEY_PREFIX + kind, self._tipMemo)) return;
        self._toast(VF.TIPS[kind], { ms: 6000, lifted: true });
      }, 3000);
    },

    // ---------------------------------------------------------------
    // Mode application
    // ---------------------------------------------------------------
    // A phone always gets the phone layout: a touch screen whose short side
    // is under 600px. The touch test keeps a zoomed-in desktop on a small
    // screen (1280x720 at 125% has a short side under 600) on the ladder.
    _computeMode: function () {
      var w = document.getElementById("dashboard").clientWidth;
      var phone = ViewportFit.isPhone(screen.width, screen.height) &&
                  matchMedia("(pointer: coarse)").matches;
      // The Map floor reads the frame's height (plan 7b). The on-screen
      // keyboard shrinks the frame on every touch screen (webclient.html
      // fitFrameHeight), so while it is up the height from before it opened
      // is kept: a large tablet must not drop from wide to column, and dock
      // its pop-outs, each time the player types.
      var keyboard = document.documentElement.classList.contains("keyboard-open");
      if (!keyboard || !this._layoutH) this._layoutH = window.innerHeight;
      return LayoutPick.pick(w, this.gameW || LayoutPick.GAME_W_DEFAULT, phone, this._layoutH);
    },

    // The panel area's width, for the column mode's tab bar and drawer.
    // It changes on every resize within a mode too.
    _measurePanels: function () {
      var panels = document.getElementById("dash-panels");
      if (!panels) return;
      document.documentElement.style.setProperty("--panels-w",
        Math.round(panels.getBoundingClientRect().width) + "px");
    },

    _apply: function () {
      this._measurePanels();
      var newMode = this._computeMode();
      // Unchanged mode: a resize within column still changes its room.
      if (newMode === this.mode) { this._arrangeColumn(); this.applyDeck(); return; }

      var prev = this.mode;
      this.mode = newMode;

      // Tear down previous mode before setting up new one. Wide has nothing
      // to tear down; its pop-outs are docked just below.
      if (prev && EXIT[prev]) this[EXIT[prev]]();

      // Pop-out windows are a wide-screen feature: dock them when the screen
      // narrows (a floating Game window covered a phone) and pop them out
      // again on the way back to wide.
      if (newMode !== "wide") this._dockPoppedForNarrow();

      document.getElementById("dashboard").dataset.mode = newMode;
      // For the CSS that hides tab bar buttons and places the bar and drawer.
      var rootClasses = document.documentElement.classList;
      rootClasses.toggle("layout-column", newMode === "column");
      rootClasses.toggle("layout-slim", newMode === "slim");

      this[ENTER[newMode]]();
      // The panel area has just changed shape.
      this._measurePanels();

      if (newMode === "wide") this._repopAfterNarrow();
      this._arrangeColumn();
      this.applyDeck();
    },

    // The laptop column (plan 7c): Conditions beside a larger Map with
    // Health below, Health and Conditions swapped once Health passes a third
    // of the column, or the stack where that gives the larger Map
    // (LayoutPick.columnArrangement). Sets data-column and --col-map on
    // #dashboard; clears both in every other mode. While the on-screen
    // keyboard is up the arrangement is kept (as the ladder keeps its
    // height) and only the Map's size follows the smaller room.
    _arrangeColumn: function () {
      var dash = document.getElementById("dashboard");
      if (!dash) return;
      if (this.mode !== "column") {
        delete dash.dataset.column;
        dash.style.removeProperty("--col-map");
        return;
      }
      var panels = document.getElementById("dash-panels");
      var vitals = document.getElementById("panel-vitals");
      var bars = document.getElementById("vitals-bars");
      if (!panels || !vitals || !bars) return;
      var cs = getComputedStyle(panels);
      var w = panels.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
      var h = panels.clientHeight - parseFloat(cs.paddingTop) - parseFloat(cs.paddingBottom);
      // Health's natural height: its frame and title bar plus its rows, not
      // the cell it was given (the body scrolls when the cell is smaller).
      // Measured from its parts: a folded Health beside the Map stretches to
      // the Map's row, so the panel's own height would keep it there (review
      // 2026-11-15), and a scrollbar in its body would count as height.
      var head = vitals.querySelector(".dash-panel-head");
      var vitalsH = head.offsetHeight + (vitals.offsetHeight - vitals.clientHeight) +
                    (vitals.classList.contains("collapsed") ? 0 : bars.offsetHeight);
      var keyboard = document.documentElement.classList.contains("keyboard-open");
      var arrangement, map;
      if (keyboard && dash.dataset.column) {
        arrangement = dash.dataset.column;
        // The stacked floor, so a short frame never clips the Map's title bar.
        map = Math.max(LayoutPick.STACKED_MAP_MIN, LayoutPick.columnMap(arrangement, w, h, vitalsH));
      } else {
        var pick = LayoutPick.columnArrangement(w, h, vitalsH);
        arrangement = pick.arrangement;
        map = pick.map;
      }
      if (dash.dataset.column !== arrangement) dash.dataset.column = arrangement;
      dash.style.setProperty("--col-map", Math.max(0, map) + "px");
    },

    // Panels docked only because the screen is narrow; popped out again in wide.
    _poppedWhileNarrow: null,

    _dockPoppedForNarrow: function () {
      var self = this;
      var names = Object.keys(this._popped || {});
      if (!names.length) return;
      this._poppedWhileNarrow = (this._poppedWhileNarrow || []).concat(names);
      // The saved layout keeps these as popped: they come back in wide.
      this._suspendSave = true;
      try {
        names.forEach(function (name) {
          var wb = self._popped[name];
          if (wb && typeof wb.close === "function") wb.close();
          else self.redock(name);
        });
      } finally {
        // Always resume saving, even if a window throws while closing.
        this._suspendSave = false;
      }
    },

    _repopAfterNarrow: function () {
      var self = this;
      var names = this._poppedWhileNarrow || [];
      this._poppedWhileNarrow = null;
      names.forEach(function (name) {
        if (!(self._popped && self._popped[name])) self.popout(name);
      });
    },

    // ---------------------------------------------------------------
    // Wide mode
    // ---------------------------------------------------------------
    _enterWide: function () {
      // Every side panel back in its home column, in the page's order
      // (map/quests/vitals/art left, chat/status/trig right). The columns
      // are display: contents in #dash-panels, so the CSS grid areas place
      // each panel in Layout D.
      SIDE_PANELS.forEach(function (name) {
        var panel = document.getElementById("panel-" + name);
        if (!panel) return;
        if (panel.dataset.popped === "1") return; // skip popped-out panels
        var homeId = panel.dataset.homeCol;
        if (!homeId) return;
        var col = document.getElementById(homeId);
        if (col) col.appendChild(panel);
        panel.style.display = "";
      });

      // Hide tabbar, drawer
      if (this._tabbar) this._tabbar.style.display  = "none";
      if (this._drawer) {
        this._drawer.classList.remove("open");
        this._drawer.style.display = "none";
      }
    },

    // ---------------------------------------------------------------
    // Column, slim and phone modes: one tab bar and drawer. The CSS
    // decides which panels stay open in #dash-panels, which tab bar
    // buttons show, and where the bar and the drawer sit.
    // ---------------------------------------------------------------
    _enterColumn: function () { this._enterTabbed(); },
    _exitColumn:  function () { this._exitTabbed(); },
    _enterSlim:   function () { this._enterTabbed(); },
    _exitSlim:    function () { this._exitTabbed(); },
    _enterPhone:  function () { this._enterTabbed(); this._placeDrawer(true); },
    _exitPhone:   function () { this._exitTabbed(); this._placeDrawer(false); },

    // The phone's tab card lives in the touch slot, under the game text, so
    // it pushes the game up (plan 1a); column and slim float it from the
    // page's body as before. Moving the element keeps every #dash-drawer
    // rule and the panel inside it.
    _placeDrawer: function (inSlot) {
      var drawer = this._drawer;
      if (!drawer) return;
      var dash = document.getElementById("dashboard");
      var home = inSlot && this._slot ? this._slot : (dash && dash.parentNode);
      if (home && drawer.parentNode !== home) home.appendChild(drawer);
    },

    // What the touch slot shows and the deck's shape (touchdeck.js). Runs on
    // every layout pass, tab open or close, keyboard change and Settings
    // change. Never touches the root element's classes (the keyboard watch
    // in init observes them).
    applyDeck: function () {
      var TD = window.TouchDeck, VF = window.ViewportFit;
      var slot = this._slot, deck = this._deck;
      if (!TD || !slot || !deck) return;
      var coarse = !!(window.matchMedia && window.matchMedia("(pointer: coarse)").matches);
      var store = null;
      try { store = window.localStorage; } catch (e) { /* blocked */ }
      var on = TD.deckOn(TD.readPref(store), coarse);
      var top = this._deckState.top;
      // #988: hide the button rack before login (and during char creation) and
      // after logout/quit, while still reporting Client.Display so the server
      // knows this client's grid when the player spawns (including The Void).
      var hasButtons = !!top || !!this._moves;
      var keyboard = document.documentElement.classList.contains("keyboard-open");
      var active = document.activeElement;
      var field = TD.fieldOf(active ? active.id : "", !!(VF && VF.editableFocused(document)));
      var shows = TD.slotShows({
        phone: this.mode === "phone",
        tabOpen: !!this._drawerActive,
        deckOn: on,
        hasButtons: hasButtons,
        keyboard: keyboard,
        field: field
      });
      var was = slot.dataset.shows;
      if (slot.dataset.shows !== shows) slot.dataset.shows = shows;
      slot.hidden = shows === "empty";
      // Back in the slot (plan 1b): a tab that stepped aside for the keyboard
      // keeps its own scroll place, since hiding the slot does not reset it
      // (measured 2026-11-21); Comms goes to its newest message, as when a
      // tab opens, so a line just sent shows.
      if (shows === "tab" && was !== "tab") {
        this._scrollChatToNewest(document.getElementById("panel-" + this._drawerActive));
      }
      slot.classList.toggle("deck-on", on && hasButtons);
      // In a fight the Health card takes the Map card's taller cap (owner
      // ruling O8, 2026-12-02; dashboard.css, #dash-drawer.deck-fight). The
      // client learns the fight from the server's Char.Buttons state, never
      // decides it: any other state, no Char.Buttons (a closed connection
      // sends null) or touch controls off drops it.
      if (this._drawer) this._drawer.classList.toggle("deck-fight", on && hasButtons && !!top && top.state === "combat");
      if (!on) {
        this._reportDeck(TD.deckReport(this._lastShape || { rows: 2, cols: 6, menu: false }, false, 0));
        if (this._mapDeck) this._mapDeck.hidden = true;
        if (this._vitalsDeck) this._vitalsDeck.hidden = true;
        this._gridInView = "deck";
        this._setBars(false);
        return;
      }

      // The Map tab's buttons show where the deck would (no keyboard) and
      // only on a phone with the Map tab open (spec 2c, D9).
      var showMap = hasButtons && !!this._mapDeck && !keyboard && this.mode === "phone" && this._drawerActive === "map";
      // The Health tab's buttons likewise, with the Health tab open (plan
      // 3c, O3): the keyboard hides them as it hides the Map tab's.
      var showHealth = hasButtons && !!this._vitalsDeck && !keyboard && this.mode === "phone" && this._drawerActive === "vitals";
      // The grids page differently (the Map's holds fewer exits, Health's
      // fewer items), so a page number means nothing to another grid: a
      // change of grid starts at page 0. The level stays shared (D2).
      var inView = showMap ? "map" : (showHealth ? "vitals" : "deck");
      if (inView !== this._gridInView) {
        this._gridInView = inView;
        if (this._deckState.page !== 0) {
          this._deckState = TD.stateWith(this._deckState, { page: 0 });
        }
      }

      var sw = window.screen ? screen.width : 0, sh = window.screen ? screen.height : 0;
      var phone = !!(VF && VF.isPhone(sw, sh)) && coarse;
      var sideways = !!(VF && VF.isSidewaysPhone(sw, sh, VF.orientationType(window), coarse));
      var col = document.getElementById("dash-col-center");
      var boxW = (col ? col.clientWidth : window.innerWidth) - 2;   // the slot's side borders
      var boxH = col ? col.clientHeight : window.innerHeight;
      var s = TD.shape(boxW, boxH, phone && !sideways, sideways);
      this._lastShape = s;
      this._reportDeck(TD.deckReport(s, true,
        TD.cellCharsFor(s.button, this._labelPx(), s.button < TD.BTN ? TD.SMALL_SPACING : 0)));
      this._sizeDeck(deck, s);
      // The deck's height with its 2px top rule: a short tab keeps it.
      slot.style.setProperty("--deck-h", (s.height + 2) + "px");
      // The bars fold while the side column carries Menu (#938, plan 2c),
      // only while the deck is actually showing (#988).
      this._setBars(hasButtons && s.menu);
      // The buttons (plan 2b): touchdeck.js lays the last Room.Info out in
      // this shape and draws it, again only when a cell changes.
      var model = TD.moves(this._moves, this._deckMode);
      // A rotation (P7): touchdeck.js rotated sends an open level or a
      // choice list back to the top (plan 3f C38) and drops the deck kept
      // from before a question, whose cells are the old grid's (C103).
      var shapeKey = s.rows + "x" + s.cols + (s.menu ? "m" : "");
      if (this._deckShapeKey && shapeKey !== this._deckShapeKey) {
        this._deckState = TD.rotated(this._deckState);
      }
      this._deckShapeKey = shapeKey;
      var st = this._deckState, bars = this._barsShown;
      var cells = TD.deckCells(model, s, st);
      deck.classList.toggle("deck-dark", model.dark);
      deck.classList.toggle("deck-dead", this._deckMode === "dead");
      this._drawDeck(deck, this._deckMemo, cells, active);
      // Whether Menu is open is set on its button in place, never through the
      // cells: a change of cells rebuilds every button, and a rebuild while a
      // finger is down on one loses that tap.
      for (var mi = 0; mi < cells.length; mi++) {
        if (cells[mi].kind === "menu" && deck.children[mi] && deck.children[mi].setAttribute) {
          deck.children[mi].setAttribute("aria-expanded", bars ? "true" : "false");
        }
      }

      // The Health tab's buttons (plan 3c, O3 to O5): on a phone with the
      // Health tab open, four rows of two beside the bars (two rows of four
      // sideways), in a fight and
      // out of one, from the same state (touchdeck.js healthCells). Column,
      // slim and wide keep Health beside the deck and draw none.
      var vitalsDeck = this._vitalsDeck;
      if (vitalsDeck) {
        vitalsDeck.hidden = !showHealth;
        if (showHealth) {
          var hs = TD.healthShape(s, sideways);
          this._sizeDeck(vitalsDeck, hs);
          vitalsDeck.classList.toggle("deck-dead", this._deckMode === "dead");
          this._drawDeck(vitalsDeck, this._vitalsMemo, TD.healthCells(st, hs), active);
        }
      }

      // The Map tab's buttons (plan 2c): on a phone an open tab takes the
      // deck's place, so the Map tab carries the same T beside the map,
      // from the same model and state (D2), in phone mode only (D9).
      var mapDeck = this._mapDeck;
      if (!mapDeck) return;
      mapDeck.hidden = !showMap;
      if (!showMap) return;
      var ms = TD.mapShape(s, sideways);
      this._sizeDeck(mapDeck, ms);
      mapDeck.classList.toggle("deck-dark", model.dark);
      // Dead, nothing presses but Menu, as on the deck (P6).
      mapDeck.classList.toggle("deck-dead", this._deckMode === "dead");
      // The Map tab shows the T while a server level or a choice state is
      // open: it has no role cells and no choices (plan 3a-2 decision B23;
      // P11: the same move ids); under a prompt its T holds (D31, plan 3f
      // C15); in a fight its first cell is the deck's Flee (plan 3c K17).
      // touchdeck.js mapCells decides all three.
      this._drawDeck(mapDeck, this._mapMemo, TD.mapCells(model, ms, st), active);
    },

    // A grid's size from its shape (touchdeck.js shape or mapShape).
    _sizeDeck: function (el, s) {
      el.style.setProperty("--deck-cols", String(s.cols));
      el.style.setProperty("--deck-btn", s.button + "px");
      el.style.setProperty("--deck-gap", s.gap + "px");
      el.style.setProperty("--deck-pad", s.pad + "px");
      el.classList.toggle("deck-small", s.button < window.TouchDeck.BTN);
    },

    // Draws cells into a grid when they changed since memo. render rebuilds
    // every button, so a focused one would drop the keyboard and screen
    // reader focus to the page: hand it on (touchdeck.js focusAfter).
    _drawDeck: function (el, memo, cells, active) {
      var TD = window.TouchDeck;
      var sig = JSON.stringify(cells);
      if (sig === memo.sig && el.childElementCount === cells.length) return;
      var had = active && active !== el && el.contains(active) && active.getAttribute
        ? active.getAttribute("data-cell") : null;
      var levelWas = memo.level, cellsWas = memo.cells;
      memo.sig = sig;
      memo.cells = cells;
      memo.level = this._deckState.level;
      this._deckState = TD.slotHold(this._deckState, cellsWas, cells, this._now());
      if (this._fingerDown && el.childElementCount === cells.length) {
        // D12: a finger is down; keep every button's element.
        TD.patch(el, cells, document);
        return;
      }
      TD.render(el, cells, document);
      if (had !== null) {
        var to = el.children[TD.focusAfter(cells, Number(had), levelWas, this._deckState.level,
          cellsWas && cellsWas[Number(had)])];
        // No button here may take it (the Map tab has no role buttons): the
        // open tab's own button does, so it never falls to the page.
        if (!to && this._phoneTabs) to = this._phoneTabs.openBtn();
        if (to && to.focus) to.focus();
      }
    },

    // The page hands over how the deck sends (plan 2b): press(id) sends a
    // Char.Button.Press, type(line) sends a command as if typed (the Dark
    // tile's look).
    // open(o) sends a Char.Button.Open (plan 3a-2) and report(rep) a
    // Client.Display deck report; both optional.
    setDeckSender: function (press, type, open, report) {
      this._deckPress = press;
      this._deckType = type;
      this._deckOpen = open || null;
      this._deckReport = report || null;
    },

    // Sends the deck report when it changed since the last one sent (D40).
    _reportDeck: function (rep) {
      if (!this._deckReport) return;
      var j = JSON.stringify(rep);
      if (j === this._deckReported) return;
      if (this._deckReport(rep) !== false) this._deckReported = j;
    },

    // A new socket: the server starts the connection with no deck, so the
    // report goes again at once, before any Char.Buttons can come (D40).
    deckConnected: function () {
      this._deckReported = "";
      this.applyDeck();
    },

    // --deck-label in px, read once (12 when the page cannot say).
    _labelPx: function () {
      if (this._labelPxRead) return this._labelPxRead;
      var px = 0;
      try {
        px = parseFloat(window.getComputedStyle(document.documentElement).getPropertyValue("--deck-label"));
      } catch (e) { px = 0; }
      this._labelPxRead = px > 0 ? px : 12;
      return this._labelPxRead;
    },

    // A Room.Info arrived, or null when the connection closed. After a move
    // the deck returns to the T (touchdeck.js levelAfter).
    setMoves: function (info) {
      var TD = window.TouchDeck;
      if (!TD) return;
      var num = info ? info.num : null;
      // A room change leaves any level through toTop, with its 500 ms hold
      // (touchdeck.js roomIn; review I4).
      this._deckState = TD.roomIn(this._deckState, this._movesNum, num, TD.moves(info, this._deckMode), this._now());
      this._moves = info;
      this._movesNum = num;
      this.applyDeck();
    },

    // Commands.State's mode: in a fight the movement buttons dim.
    setDeckMode: function (mode) {
      var m = mode || "";
      if (m === this._deckMode) return;
      this._deckMode = m;
      this.applyDeck();
    },

    // The clock the deck's holds and timeouts read (a test replaces it).
    // A monotonic clock where the browser has one, so a wall clock step
    // (a time sync, a manual change) never strands the Open timeout or a
    // hold; Date.now only where performance.now is missing.
    _now: function () {
      var p = window.performance;
      return p && typeof p.now === "function" ? p.now() : Date.now();
    },

    // How long after the finger lifts its click may still use the cell it
    // went down on. A browser fires the click at once; a touch that ended
    // with no click (slid off, a disabled button) leaves a record that a
    // later keyboard or mouse click must not use (review of Task 18).
    FINGER_CLICK_MS: 1000,

    // The grid a tap came from and what it drew: "deck" (the slot), "map"
    // (the Map tab's buttons, plan 2c) or "vitals" (the Health tab's
    // buttons, plan 3c).
    _memoOf: function (which) {
      if (which === "map") return this._mapMemo;
      if (which === "vitals") return this._vitalsMemo;
      return this._deckMemo;
    },

    // A finger went down on cell i of a grid (-1: not on a button).
    _deckFingerDown: function (i, which) {
      var memo = this._memoOf(which);
      this._fingerDown = true;
      this._fingerCell = i >= 0 && memo.cells && memo.cells[i] ? { which: which, i: i, cell: memo.cells[i] } : null;
    },

    // The finger lifted: a redraw rebuilds again, and the cell it went down
    // on is kept only for the click that follows at once (FINGER_CLICK_MS).
    _deckFingerEnd: function () {
      this._fingerDown = false;
      if (this._fingerCell) {
        var f = this._fingerCell;
        this._fingerCell = { which: f.which, i: f.i, cell: f.cell, endedAt: this._now() };
      }
    },

    // The touch was cancelled (a scroll, the system took it): no press comes.
    _deckFingerUp: function () {
      this._fingerDown = false;
      this._fingerCell = null;
    },

    // Char.Buttons arrived, or null / empty state when the connection closed
    // or the player logged out (#988, plan 3a-2).
    setButtons: function (msg) {
      var TD = window.TouchDeck;
      if (!TD) return;
      if (!msg || !msg.state) this._moves = null;
      this._deckState = TD.buttonsIn(this._deckState, msg, this._now());
      this.applyDeck();
    },

    // Char.Button.Level arrived: taken only if it answers the Open waiting,
    // in this room and state (touchdeck.js levelIn).
    setLevel: function (lv) {
      var TD = window.TouchDeck;
      if (!TD) return;
      this._deckState = TD.levelIn(this._deckState, lv, this._movesNum, this._now());
      this.applyDeck();
    },

    // A long press on a deck button (longpress.js, D12), in whichever grid
    // holds it.
    deckLongPress: function (el) {
      if (!el || !el.getAttribute) return;
      var p = el.parentNode;
      var which = p === this._mapDeck ? "map" : (p && p === this._vitalsDeck ? "vitals" : "deck");
      this._deckTap(Number(el.getAttribute("data-cell")), which, true);
    },

    // The server's queue is full, or has room (Char.Input.Queue).
    setDeckQueueFull: function (full) {
      this._queueFull = !!full;
    },

    // A tap on cell i of a grid: "deck" (the slot), "map" (the Map tab's
    // buttons, plan 2c) or "vitals" (the Health tab's buttons, plan 3c).
    // touchdeck.js tap decides what it does. long: a long press
    // (deckLongPress, plan 3a-2).
    _deckTap: function (i, which, long) {
      var TD = window.TouchDeck;
      var memo = this._memoOf(which);
      var c = memo.cells[i];
      // The finger went down on this cell: press what it showed then. A
      // patch since (D12) may have drawn another button here; its old id
      // reaches the server, which refuses it as stale and resets, so the
      // press never runs a button the player did not touch (review I3).
      // A record whose finger lifted too long ago is from a touch that
      // never clicked; this tap is a keyboard's or a mouse's (review of
      // Task 18).
      var now = this._now();
      var f = this._fingerCell;
      this._fingerCell = null;
      var fresh = f && (f.endedAt === undefined || now - f.endedAt <= this.FINGER_CLICK_MS);
      if (fresh && f.which === which && f.i === i && f.cell) c = f.cell;
      if (!TD || !c) return;
      var r = TD.tap(this._deckState, c, now, !!long, { queueFull: this._queueFull, dead: this._deckMode === "dead" });
      this._deckState = TD.afterTap(this._deckState, r);
      if (r.open && this._deckOpen) {
        this._deckOpen(r.open);
        // An Open with no Level in time heals (P3): openTimedOut sends the
        // deck to the top only if that Open is still the one outstanding.
        var self = this;
        setTimeout(function () {
          self._deckState = TD.openTimedOut(self._deckState, self._now());
          self.applyDeck();
        }, TD.OPEN_TIMEOUT_MS);
      }
      if (r.send && this._deckPress) this._deckPress(r.send, r.long);
      if (r.typed && this._deckType) this._deckType(r.typed);
      if (r.menu) { this._showBars(!this._barsShown); return; }
      // A tap on any other deck button is a pick: the bars Menu brought back
      // fold (D5). Done here, after the tap, not on the finger going down,
      // which would redraw under it.
      this._barsShown = false;
      this.applyDeck();
    },

    _buildPhone: function () {
      var self = this;
      var parent = document.getElementById("dashboard").parentNode;

      // Tab-bar
      var tabs = makeTabBar("gtabs-phone", function (name) {
        // Toggle: if drawer is open for same panel, close it
        if (self._drawer.classList.contains("open") &&
            self._drawerActive === name) {
          self._closeDrawer();
        } else {
          self._openDrawer(name);
        }
      });
      var tabbar = document.createElement("div");
      tabbar.id = "dash-tabbar";
      tabbar.style.display = "none";
      tabbar.appendChild(tabs.el);

      parent.appendChild(tabbar);
      this._tabbar = tabbar;
      this._phoneTabs = tabs;

      // Drawer
      var drawer = document.createElement("div");
      drawer.id = "dash-drawer";

      // The ✕ that closes the open tab: a square button, the same as the
      // phone's Settings square. It sits in the open tab's own title bar, to
      // the right of its ▾ button (see _openDrawer), so the card needs no
      // extra strip just for it and the game keeps that room.
      var closeBtn = document.createElement("button");
      closeBtn.type = "button";
      closeBtn.className = "brass drawer-close";
      closeBtn.textContent = "✕︎";
      closeBtn.title = "Close";
      closeBtn.setAttribute("aria-label", "Close");
      closeBtn.addEventListener("click", function (ev) {
        ev.stopPropagation();
        self._closeDrawer();
      });

      var drawerBody = document.createElement("div");
      drawerBody.className = "drawer-body";
      drawer.appendChild(drawerBody);

      parent.appendChild(drawer);
      this._drawer     = drawer;
      this._drawerClose = closeBtn;
      this._drawerBody = drawerBody;
      this._drawerActive = null;
    },

    _enterTabbed: function () {
      // Show tab-bar
      if (this._tabbar) this._tabbar.style.display = "";

      // Ensure all side panels are in their home cols (the CSS hides those
      // the mode puts on the tab bar)
      var self = this;
      SIDE_PANELS.forEach(function (name) {
        var panel = document.getElementById("panel-" + name);
        if (!panel) return;
        if (panel.dataset.popped === "1") return; // skip popped-out panels
        // If it's in drawer, move it home
        if (self._drawerBody && self._drawerBody.contains(panel)) {
          self._drawerBody.removeChild(panel);
        }
        var homeId = panel.dataset.homeCol;
        if (homeId) {
          var col = document.getElementById(homeId);
          if (col && !col.contains(panel)) col.appendChild(panel);
        }
        panel.style.display = "";
      });

      // Close drawer if open
      if (this._drawer) {
        this._drawer.classList.remove("open");
        this._drawerActive = null;
      }

      this._updateTabbarActive(null);
    },

    _exitTabbed: function () {
      // Return any drawer panel to its home col
      this._closeDrawer();

      if (this._tabbar) this._tabbar.style.display = "none";
      if (this._drawer) this._drawer.style.display  = "none";
    },

    _openDrawer: function (name) {
      // Cancel any active floating CtxMenu when switching drawer panels (CAR A-005).
      if (this._drawerActive && this._drawerActive !== name) {
        if (window.CtxMenu && window.CtxMenu.cancelActive) {
          window.CtxMenu.cancelActive({ restoreFocus: false });
        }
        var prev = document.getElementById("panel-" + this._drawerActive);
        if (prev && this._drawerBody.contains(prev)) {
          this._drawerBody.removeChild(prev);
          var prevHomeId = prev.dataset.homeCol;
          if (prevHomeId) {
            var prevCol = document.getElementById(prevHomeId);
            if (prevCol) prevCol.appendChild(prev);
          }
        }
      }

      var panel = document.getElementById("panel-" + name);
      if (!panel) return;

      // Move panel into drawer body
      this._drawerBody.appendChild(panel);
      panel.style.display = "";

      // Put the ✕ in this tab's title bar, after its ▾ button, and name it
      // for screen readers ("Close Comms","Close Map" and so on).
      var btns = panel.querySelector(".ph-btns");
      if (btns && this._drawerClose) {
        btns.appendChild(this._drawerClose);
        var label = "Close " + (PANEL_TABS[name] ? PANEL_TABS[name].label : name);
        this._drawerClose.title = label;
        this._drawerClose.setAttribute("aria-label", label);
      }

      this._drawerActive = name;
      this._drawer.style.display = "";
      // Force reflow so CSS transition fires
      this._drawer.getBoundingClientRect();
      this._drawer.classList.add("open");

      // Moving a tab into the card scrolls it back to the top. For Comms that
      // would show the oldest messages, so once the card is open, jump back
      // to the newest one.
      this._scrollChatToNewest(panel);

      this._updateTabbarActive(name);
      this.applyDeck();
      // After applyDeck: on a phone the card is in the slot, which is hidden
      // until applyDeck shows it, and a hidden row measures 0 wide (plan 1c).
      this._showOpenSubtab(panel);
    },

    // Show the newest Chat messages. Hiding a panel's body (a fold, a move
    // into the phone card) loses its scroll place and it comes back at the
    // oldest message. Panels without a chat window are left alone.
    _scrollChatToNewest: function (panel) {
      var chatMessages = panel ? panel.querySelector(".chat-window.active") : null;
      if (chatMessages) chatMessages.scrollTop = chatMessages.scrollHeight;
    },

    // Comms opens each channel at its newest message (#942). Lines that
    // arrive while another channel shows land in a hidden box, which keeps
    // its scroll place at the top, so choosing that channel showed its
    // oldest line. A channel made smaller keeps its scroll place too, so the
    // newest lines slid under the bottom edge. A channel the player has
    // scrolled up to read stays where it is when the panel changes size.
    _watchComms: function () {
      var out = document.getElementById("comm-output");
      if (!out) return;
      var self = this;
      var atNewest = true;
      // The active channel's scroll place at its last scroll event.
      var lastTop = 0;
      // Runs after the page's own handler on the button, which has already
      // made the chosen channel active.
      out.addEventListener("click", function (e) {
        if (!e.target.closest || !e.target.closest(".subtab")) return;
        atNewest = true;
        self._scrollChatToNewest(out);
        var shown = out.querySelector(".chat-window.active");
        lastTop = shown ? shown.scrollTop : 0;
      });
      if (!window.ResizeObserver) return;
      // Scroll does not bubble: listen in the capture phase. Only a move up
      // means the reader left the newest line. A scroll event arrives a
      // frame late, so while the panel keeps shrinking (dragging a window's
      // edge, or its own animation) our own jump to the newest line is
      // measured against a box already smaller again and looks short of the
      // bottom; it moved down, so the reader is still following (#942).
      out.addEventListener("scroll", function (e) {
        var w = e.target;
        if (!w.classList || !w.classList.contains("chat-window") || !w.classList.contains("active")) return;
        if (w.scrollHeight - w.scrollTop - w.clientHeight < 8) atNewest = true;
        else if (w.scrollTop < lastTop) atNewest = false;
        lastTop = w.scrollTop;
      }, true);
      var resized = new ResizeObserver(function () {
        if (atNewest) self._scrollChatToNewest(out);
      });
      out.querySelectorAll(".chat-window").forEach(function (w) { resized.observe(w); });
    },

    // opts.restoreFocus (default true when future focus restoration is added)
    // lets callers like Comms tap-to-reply suppress drawer focus restoration
    // when transferring focus straight to #command (CAR A-005).
    _closeDrawer: function (opts) {
      if (!this._drawerActive) return;
      if (window.CtxMenu && window.CtxMenu.cancelActive) {
        window.CtxMenu.cancelActive({ restoreFocus: false });
      }

      var panel = document.getElementById("panel-" + this._drawerActive);
      if (panel && this._drawerBody && this._drawerBody.contains(panel)) {
        this._drawerBody.removeChild(panel);
        var homeId = panel.dataset.homeCol;
        if (homeId) {
          var col = document.getElementById(homeId);
          if (col) col.appendChild(panel);
        }
        panel.style.display = "";
      }

      this._drawerActive = null;
      if (this._drawer) {
        this._drawer.classList.remove("open");
      }
      this._updateTabbarActive(null);
      this.applyDeck();
    },

    closeDrawerIfActive: function (name, opts) {
      if (this._drawerActive === name) this._closeDrawer(opts);
    },

    _updateTabbarActive: function (activeName) {
      // Open a strip for the name pill only while a panel is open.
      if (this._tabbar) this._tabbar.classList.toggle("named", !!activeName);
      if (this._phoneTabs) this._phoneTabs.setOpen(activeName);
    },

    // ---------------------------------------------------------------
    // Layout persistence (localStorage key: LAYOUT_KEY, v2)
    // ---------------------------------------------------------------

    saveLayout: function () {
      if (this._suspendSave) return;
      try {
        // Collapsed panels (class survives mode changes — always safe)
        var collapsed = [];
        document.querySelectorAll(".dash-panel.collapsed").forEach(function (p) {
          if (p.dataset.panel) collapsed.push(p.dataset.panel);
        });

        // Popped panels (always safe)
        // Include panels docked only for a narrow screen, so they pop out again.
        var popped = Object.keys(this._popped || {}).concat(this._poppedWhileNarrow || []);

        // No arrangement or column widths: panels always sit in the page's
        // order, and the ladder places them. A popped panel docks back
        // before its anchor (redock), which is its place in that order
        // (#768 review item 14).
        var payload = { collapsed: collapsed, popped: popped };
        if (this._boxGeom && Object.keys(this._boxGeom).length) payload.boxes = this._boxGeom;

        localStorage.setItem(LAYOUT_KEY, JSON.stringify(payload));
      } catch (e) {
        // localStorage may be unavailable (private browsing, quota, etc.) — ignore
      }
    },

    // The saved layout, or null. An old v1 entry with no v2 is carried over
    // once: its folded panels, popped-out panels and window places move to
    // v2, its column arrangement and widths are dropped, and v1 goes.
    _readLayout: function () {
      try {
        if (localStorage.getItem(LAYOUT_KEY) === null) {
          var old = localStorage.getItem(OLD_LAYOUT_KEY);
          if (old !== null) {
            // v1 goes only once v2 holds what it carried (or v1 held
            // nothing to carry), so a failed write keeps it for next time.
            try {
              var o = JSON.parse(old);
              if (o && typeof o === "object") {
                var carried = {};
                if (Array.isArray(o.collapsed)) carried.collapsed = o.collapsed;
                if (Array.isArray(o.popped)) carried.popped = o.popped;
                if (o.boxes && typeof o.boxes === "object") carried.boxes = o.boxes;
                localStorage.setItem(LAYOUT_KEY, JSON.stringify(carried));
              }
              localStorage.removeItem(OLD_LAYOUT_KEY);
            } catch (e) {
              // A v1 that is not JSON can never be carried: drop it.
              if (e instanceof SyntaxError) {
                try { localStorage.removeItem(OLD_LAYOUT_KEY); } catch (e2) {}
              }
            }
          }
        }
        var raw = localStorage.getItem(LAYOUT_KEY);
        if (!raw) return null;
        var data = JSON.parse(raw);
        return data && typeof data === "object" ? data : null;
      } catch (e) {
        return null;
      }
    },

    // Pop-out window size and place per panel, kept while the window is
    // moved or resized and when it closes or docks, and used again on the
    // next pop-out so a window comes back where the player left it.
    _boxGeom: null,

    _rememberBox: function (name, wb) {
      if (!wb) return;
      var g = { x: wb.x, y: wb.y, width: wb.width, height: wb.height };
      if (!isFinite(g.x) || !isFinite(g.y) || !(g.width > 0) || !(g.height > 0)) return;
      this._boxGeom = this._boxGeom || {};
      this._boxGeom[name] = g;
    },

    // Moving a window fires many times a second: save once it settles.
    _saveSoon: function () {
      var self = this;
      if (this._saveTimer) clearTimeout(this._saveTimer);
      this._saveTimer = setTimeout(function () {
        self._saveTimer = null;
        self.saveLayout && self.saveLayout();
      }, 300);
    },

    restoreLayout: function () {
      var self = this;
      var data = this._readLayout();
      if (!data) return;

      // 1. Pop-out window sizes and places, before any panel pops out below.
      try {
        if (data.boxes && typeof data.boxes === "object") {
          Object.keys(data.boxes).forEach(function (name) {
            self._rememberBox(name, data.boxes[name]);
          });
        }
      } catch (e) {}

      // 2. Collapsed panels
      try {
        if (Array.isArray(data.collapsed)) {
          data.collapsed.forEach(function (name) {
            var panel = document.getElementById("panel-" + name);
            if (panel) panel.classList.add("collapsed");
          });
        }
      } catch (e) {}

      // 3. Popped panels, LAST (depends on panels being in place)
      try {
        if (Array.isArray(data.popped)) {
          data.popped.forEach(function (name) {
            // Not wide: keep it docked until the screen is wide again.
            if (self.mode !== "wide") {
              self._poppedWhileNarrow = (self._poppedWhileNarrow || []).concat(name);
            } else {
              self.popout && self.popout(name);
            }
          });
        }
      } catch (e) {}
    },

    // ---------------------------------------------------------------
    // Pop-out panels into floating WinBox windows
    // ---------------------------------------------------------------
    initPopout: function () {
      var self = this;
      this._popped = this._popped || {};
      this._dockAnchor = this._dockAnchor || {};

      // Wire every pop-out button (side panels AND the game feed)
      document.querySelectorAll("#dashboard .ph-popout").forEach(function (btn) {
        var panel = btn.closest(".dash-panel");
        if (!panel) return;
        btn.addEventListener("click", function (ev) {
          ev.stopPropagation();
          self.popout(panel.dataset.panel);
        });
      });
    },

    popout: function (name) {
      var self = this;
      // Toggle: the ⧉ now lives in the floating window, so a second press re-docks.
      if (this._popped[name]) { this._popped[name].close(); return; }
      if (this.mode !== "wide") return; // wide-screen feature; the ⧉ is hidden elsewhere

      var panel = document.getElementById("panel-" + name);
      if (!panel) return;

      // Remember the slot so we can re-dock in the SAME position (not the bottom).
      this._dockAnchor[name] = panel.nextElementSibling || null;

      // Mark before creating the WinBox so reflow guards see it immediately
      panel.dataset.popped = "1";

      var titleEl = panel.querySelector(".ph-title");
      var title = titleEl ? titleEl.textContent.trim() : name;

      var opts = {
        title: title,
        mount: panel,
        class: "dash-winbox",
        width: 360,
        height: 300,
        onmove: function () { self._rememberBox(name, this); self._saveSoon(); },
        onresize: function () { self._rememberBox(name, this); self._saveSoon(); },
        onclose: function () {
          // Keep the size and place for the next pop-out, whether the player
          // closed it or a narrow screen docked it.
          self._rememberBox(name, this);
          self.redock(name);
          // return undefined → WinBox proceeds with close normally
        }
      };
      // Come back at the size and place it had last time, kept on screen.
      var geom = this._boxGeom && this._boxGeom[name];
      if (geom) {
        var vw = window.innerWidth || geom.x + geom.width;
        var vh = window.innerHeight || geom.y + geom.height;
        opts.width = Math.min(geom.width, vw);
        opts.height = Math.min(geom.height, vh);
        opts.x = Math.max(0, Math.min(geom.x, vw - opts.width));
        opts.y = Math.max(0, Math.min(geom.y, vh - opts.height));
      }
      var wb = new WinBox(opts);

      this._popped[name] = wb;
      this.saveLayout && this.saveLayout();
    },

    redock: function (name) {
      var panel = document.getElementById("panel-" + name);
      if (panel) {
        panel.removeAttribute("style");      // drop WinBox inline sizing → CSS flex governs again
        panel.removeAttribute("data-popped");
        var homeId = panel.dataset.homeCol;
        var col = homeId ? document.getElementById(homeId) : null;
        if (col) {
          var anchor = this._dockAnchor ? this._dockAnchor[name] : null;
          // The anchor may itself be popped out: dock before its anchor.
          var hops = 0;
          while (anchor && anchor.parentNode !== col && anchor.dataset &&
                 anchor.dataset.popped === "1" && hops++ < 20) {
            anchor = this._dockAnchor[anchor.dataset.panel] || null;
          }
          if (anchor && anchor.parentNode === col) col.insertBefore(panel, anchor);
          else col.appendChild(panel);
        }
      }
      if (this._dockAnchor) delete this._dockAnchor[name];
      delete this._popped[name];
      this.saveLayout && this.saveLayout();
    },

    // ---------------------------------------------------------------
    // Fold toggle (the ▾ button), in every mode
    // ---------------------------------------------------------------
    initCollapse: function () {
      var self = this;
      document.querySelectorAll(".dash-panel").forEach(function (panel) {
        var head = panel.querySelector(".dash-panel-head");
        if (!head) return;
        var collapseBtn = head.querySelector(".ph-collapse");
        if (collapseBtn) {
          collapseBtn.addEventListener("click", function (ev) {
            ev.stopPropagation();
            panel.classList.toggle("collapsed");
            // Unfolded: back to the newest Chat message, not the oldest.
            if (!panel.classList.contains("collapsed")) self._scrollChatToNewest(panel);
            self.saveLayout && self.saveLayout();
          });
        }
      });
    },
  };

  // A panel tab's 24x24 line icon paths, or null: for the client's other
  // pictures of the same thing (the inventory tile's quest gear mark is the
  // Quests tab's icon, owner 2026-12-10).
  Dashboard.panelIcon = function (name) {
    return Object.prototype.hasOwnProperty.call(PANEL_TABS, name) ? PANEL_TABS[name].icon : null;
  };

  window.Dashboard = Dashboard;

  document.addEventListener("DOMContentLoaded", function () {
    Dashboard.init();
  });

})();
