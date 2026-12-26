package users

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/configs"
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/gametime"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/mobs"
	"github.com/GoMudEngine/GoMud/internal/spells"
	"github.com/GoMudEngine/GoMud/internal/state/position"
	"github.com/GoMudEngine/GoMud/internal/term"
	"github.com/GoMudEngine/GoMud/internal/util"
	"github.com/GoMudEngine/ansitags"
)

//
// This file contains vars/receiver methods for the UserRecord struct dealing with the prmopt.
// This just makes it easier to find and make adjustments to. It got annoying searching userrecord.go
// NOTE: NOT to be confused with an interactive question/answer prompt.
//
// Prompt Helpfile: templates/help/set-prompt.template
//

var (
	promptDefaultCompiled      = ``
	fightPromptDefaultCompiled = ``
	promptColorRegex           = regexp.MustCompile(`\{(\d*)(?::)?(\d*)?\}`)
	promptFindTagsRegex        = regexp.MustCompile(`\{[a-zA-Z%:\-]+\}`)
)

// promptSightFn reports the sight decision a character reads the room they
// occupy at (messaging.ReaderSight: blindness, sleep, room light, night
// sight and heat sight). Registered at boot from main.go, which can import
// rooms/ + messaging/ (users/ cannot import rooms/, an import cycle). nil
// means full sight (the boot- and test-safe default). Follows the same
// callback pattern as characters.SetUserUntargetableCheck.
//
// The fight prompt uses this to hide the combat target's identity, health
// and position below full sight, matching the combat-text darkness gating
// in NewRound_DoCombat, and to name the target as those lines do: "a
// figure" at shapes, "something" with no sight (#455).
var promptSightFn func(c *characters.Character) messaging.SightDecision

// SetPromptSightCheck registers the prompt sight check. Repeated
// registrations overwrite; pass nil to disable (tests).
func SetPromptSightCheck(fn func(c *characters.Character) messaging.SightDecision) {
	promptSightFn = fn
}

// promptTargetSight returns the sight decision the fight prompt renders the
// combat target at. SightFull when no check is registered (boot, tests).
func (u *UserRecord) promptTargetSight() messaging.SightDecision {
	if promptSightFn == nil {
		return messaging.SightFull
	}
	return promptSightFn(u.Character)
}

// promptTank returns who is tanking the player's current target: the
// character that mob is attacking, when that is not the player, plus the
// colour its name is drawn in. A player tank is drawn as a username, a mob
// tank (a companion, say) as a mob name. Nil when the target is not a mob,
// is fighting the player, or is fighting no one.
//
// Sourced from the mob's aggro since 84087767c (2026-02-28), which replaced
// the party "front rank" lookup the tokens first shipped with (c7ec255ae).
func (u *UserRecord) promptTank() (*characters.Character, string) {
	tRef := u.Character.CurrentCombatTarget()
	if tRef.MobInstanceId <= 0 {
		return nil, ``
	}
	m := mobs.GetInstance(tRef.MobInstanceId)
	if m == nil {
		return nil, ``
	}
	mRef := m.Character.CurrentCombatTarget()
	if mRef.UserId > 0 && mRef.UserId != u.UserId {
		if tankUser := GetByUserId(mRef.UserId); tankUser != nil && tankUser.Character != nil {
			return tankUser.Character, `username`
		}
	}
	if mRef.MobInstanceId > 0 && mRef.MobInstanceId != tRef.MobInstanceId {
		if tankMob := mobs.GetInstance(mRef.MobInstanceId); tankMob != nil {
			return &tankMob.Character, `mobname`
		}
	}
	return nil, ``
}

// vitalWords are the four words a screen reader account hears for a pool in
// place of its bar, best first, for 75% and up, 50 to 74, 25 to 49 and below
// 25 (owner, 2026-11-17).
var vitalWords = map[string][4]string{
	`hp`: {`unhurt`, `hurt`, `badly hurt`, `near death`},
	`sp`: {`fresh`, `tired`, `very tired`, `exhausted`},
	`cp`: {`strong`, `steady`, `shaken`, `broken`},
}

// promptVitalStyle selects how vital gauges render in processPromptString.
type promptVitalStyle uint8

const (
	// promptVitalBars renders 10-block vital bars (desktop, Go-Ahead, AI, wide-enough screens).
	promptVitalBars promptVitalStyle = iota
	// promptVitalWords renders screen-reader vital words (unhurt/fresh/strong).
	promptVitalWords
	// promptVitalPips renders single-column colored vital pips on narrow non-SR screens (#782).
	promptVitalPips
)

// vitalPoolState clamps current/maxValue/reserved, computes effectiveMax and
// float64 effective percentage, and selects the 256-color band matching the
// web Vitals panel (71 green >60%, 221 gold >30%, 203 red <=30%). Shared by
// renderVitalBar, vitalWord, and renderVitalPip (#782).
func vitalPoolState(current, maxValue, reserved int) (effectiveMax, clamped int, pct float64, color string) {
	if maxValue <= 0 {
		maxValue = 1
	}
	if reserved < 0 {
		reserved = 0
	}
	effectiveMax = max(maxValue-reserved, 1)
	clamped = min(max(current, 0), effectiveMax)
	pct = float64(clamped) / float64(effectiveMax) * 100.0
	switch {
	case pct > 60:
		color = "71" // green ≈ vitals #4caf50
	case pct > 30:
		color = "221" // gold/yellow ≈ vitals #ffeb3b
	default:
		color = "203" // red ≈ vitals #f44336
	}
	return effectiveMax, clamped, pct, color
}

// vitalTier maps an effective pool percentage to the 4-tier bucket index
// (0: >=75%, 1: 50-74%, 2: 25-49%, 3: <25%) shared by vitalWord and renderVitalPip.
func vitalTier(pct float64) int {
	switch {
	case pct >= 75:
		return 0
	case pct >= 50:
		return 1
	case pct >= 25:
		return 2
	default:
		return 3
	}
}

// vitalPipGlyphs are the 4 single-column pip glyphs matching vitalTier buckets.
var vitalPipGlyphs = [4]string{`●`, `◕`, `◐`, `◔`}

// renderVitalPip renders a single-column colored shape pip (●/◕/◐/◔) for narrow
// non-screen-reader prompts, appending a dim ':' when reserved > 0 (#782).
func renderVitalPip(current, maxValue, reserved int) string {
	_, _, pct, color := vitalPoolState(current, maxValue, reserved)
	out := fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, color, vitalPipGlyphs[vitalTier(pct)])
	if reserved > 0 {
		out += `<ansi fg="black-bold">:</ansi>`
	}
	return out
}

// vitalWord is a pool's bucket word, measured against the reachable pool
// (maxValue less reserved) as renderVitalBar measures its colour.
func vitalWord(pool string, current, maxValue, reserved int) string {
	words := vitalWords[pool]
	_, _, pct, _ := vitalPoolState(current, maxValue, reserved)
	return words[vitalTier(pct)]
}

// RenderVitalBar is the exported version of renderVitalBar.
func RenderVitalBar(current, max, reserved int) string {
	return renderVitalBar(current, max, reserved)
}

// renderVitalBar returns a 10-block ANSI progress bar for a vital stat.
// Color breakpoints match the web client vitals window gradient:
//
//	>60% → green, >30% → gold, ≤30% → red
//
// THE TEN BLOCKS SPAN THE RAW MAXIMUM, AND THE RESERVED SHARE TAKES ITS OWN
// PROPORTIONAL SLICE AT THE RIGHT-HAND END. The bar's whole length still means
// "your whole pool"; the band fenced off at the end means "this part is spoken
// for and is not coming back while it is spoken for"; and the blocks to the
// left of the band are the reachable pool, filled from current / (max -
// reserved). That is the same three-region model webclient-pure.html draws
// (buildVitalsSeg: a usable region sized to the unreserved fraction, a dark
// drain masking its spent part, a crosshatched reserved block after it), so
// the prompt and the web Vitals panel now say the same thing about the same
// character at the same moment.
//
// TWO BUGS ARE BEING HELD OFF AT ONCE HERE, AND THEY PULL IN OPPOSITE
// DIRECTIONS. Both were found in play, a day apart.
//
//	Over-report (2026-08-15). The bar once scaled its filled count against the
//	RAW max and drew the reserved share as a ▓ band. internal/util's ASCII
//	downgrade table maps BOTH '█' and '▓' to '#' (unicodeToAscii in util.go),
//	so at 272 of 440 health with 176 reserved a player on an ASCII client saw
//	########## and read a full bar while bleeding, and at 101 of 440 saw seven
//	of ten segments lit at 23% health. A player could bleed out reading a
//	healthy gauge.
//
//	Under-report (2026-08-16). The first fix dropped the band entirely and
//	measured the ten blocks against the reachable pool. That is honest about
//	damage but silent about reservation: a player fielding two flesh golems saw
//	three completely full bars in the prompt and a clearly banded set in the web
//	Vitals panel, with nothing on screen to explain why companions were being
//	refused. Correct under its own model, and disagreeing with the other
//	surface.
//
// The glyph table is what makes having both possible. '█' → '#', '░' → '.',
// and '▒' → ':' are three DISTINCT ASCII characters, so the three regions stay
// three regions after the downgrade. '▓' is the one shade that must never be
// used for this, because it collapses onto filled. The ASCII split is pinned by
// a test that runs the real util.ConvertToAscii, not a local approximation,
// because a silent collapse in that table is exactly how the over-report shipped.
//
// ROUNDING, AND THE TENSION IN IT:
//
//   - The FILLED count floors, so ten filled blocks means exactly full and
//     nothing else. Rounding would show a full bar from 95% upward, which is a
//     smaller version of the over-report.
//   - The filled count is measured against the USABLE blocks, not against ten,
//     so widening or narrowing the band by a rounding step can never steal the
//     last filled block from someone at genuinely full reachable health: at
//     current == effectiveMax, filled == usable exactly, whatever the band did.
//   - The BAND rounds to nearest, then is clamped to at least one block whenever
//     reserved > 0, so a real reservation is never a zero-width band. A tiny
//     reservation therefore reads slightly larger than it is. That is the
//     deliberate trade: a band that is a shade too wide costs nothing, a band
//     that vanishes is the bug this function exists to fix.
//   - The band is also capped at nine blocks so the gauge itself never
//     disappears. A near-totally reserved character keeps one block that still
//     empties as they take damage.
//
// Color stays measured against the reachable pool, matching the status sheet's
// vitals row (characters.EffectivePoolMaxNamed) so the two agree on how hurt
// the player is.
func renderVitalBar(current, max, reserved int) string {
	if max <= 0 {
		max = 1
	}
	if reserved < 0 {
		reserved = 0
	}
	effectiveMax, clamped, _, barColor := vitalPoolState(current, max, reserved)

	// The reserved band: proportional slice of the whole bar, never zero-width
	// when a real reservation exists, never wide enough to swallow the gauge.
	reservedBlocks := 0
	if reserved > 0 {
		reservedBlocks = int(math.Round(float64(reserved) / float64(max) * 10.0))
		if reservedBlocks < 1 {
			reservedBlocks = 1
		}
		if reservedBlocks > 9 {
			reservedBlocks = 9
		}
	}
	usableBlocks := 10 - reservedBlocks

	filledBlocks := min(int(math.Floor(float64(clamped)/float64(effectiveMax)*float64(usableBlocks))), usableBlocks)
	if filledBlocks < 0 {
		filledBlocks = 0
	}
	emptyBlocks := usableBlocks - filledBlocks

	result := ``
	if filledBlocks > 0 {
		result += fmt.Sprintf(`<ansi fg="%s">%s</ansi>`,
			barColor,
			strings.Repeat("█", filledBlocks))
	}

	if emptyBlocks > 0 {
		result += fmt.Sprintf(`<ansi fg="238">%s</ansi>`,
			strings.Repeat("░", emptyBlocks))
	}

	if reservedBlocks > 0 {
		// Mid grey, deliberately lighter than the near-black empty blocks, so the
		// band reads as a distinct fenced-off region rather than more emptiness.
		// This mirrors the web panel, where the reserved block carries a lighter
		// crosshatch over a dark ground.
		result += fmt.Sprintf(`<ansi fg="244">%s</ansi>`,
			strings.Repeat("▒", reservedBlocks))
	}

	return result
}

// getPromptToggle returns the toggle state for a fight prompt element.
// Returns true (on) by default when not explicitly set.
func (u *UserRecord) getPromptToggle(key string) bool {
	val := u.GetConfigOption(`fprompt-tog-` + key)
	if val == nil {
		return true
	}
	if b, ok := val.(bool); ok {
		return b
	}
	return true
}

// targetHealthDesc returns a descriptive label and color class for a target's health percentage.
func targetHealthDesc(health, maxHealth int) (string, string) {
	if maxHealth <= 0 {
		maxHealth = 1
	}
	if health <= 0 {
		return "dead", "health-0"
	}
	pct := int(float64(health) / float64(maxHealth) * 100.0)
	switch {
	case pct >= 80:
		return "healthy", "health-100"
	case pct >= 60:
		return "bruised", "health-60"
	case pct >= 40:
		return "wounded", "health-40"
	case pct >= 20:
		return "badly wounded", "health-20"
	default:
		return "near death", "health-10"
	}
}

// BuildFightPromptTemplate assembles the fight prompt template string from enabled toggles.
// It is exported so that usercommands/set.go can rebuild and cache it when a toggle changes.
func (u *UserRecord) BuildFightPromptTemplate() string {
	var b strings.Builder
	b.WriteString(`{8}[{t}`)
	if u.getPromptToggle(`bars`) {
		b.WriteString(` {255}HP:{hpbar} SP:{stbar} CP:{cvbar}`)
	}
	if u.getPromptToggle(`pos`) {
		b.WriteString(`{pos}`)
	}
	b.WriteString(`{8}]`)
	if u.getPromptToggle(`target`) {
		b.WriteString(` {255}» {target}`)
	}
	showTargetHealth := u.getPromptToggle(`targethealth`)
	showTargetPos := u.getPromptToggle(`targetpos`)
	if showTargetPos || showTargetHealth {
		b.WriteString(`{8}[`)
		if showTargetPos {
			b.WriteString(`{targetpos}`)
		}
		if showTargetPos && showTargetHealth {
			b.WriteString(`{8}|`)
		}
		if showTargetHealth {
			b.WriteString(`{targethealth}`)
		}
		b.WriteString(`{8}]`)
	}
	if u.getPromptToggle(`tank`) {
		b.WriteString(`{tank}{tankpos}{tankbar}`)
	}
	b.WriteString(`{casting}`)
	b.WriteString(`{239}{h}{8}:`)
	return b.String()
}

// compiledFightTemplates memoizes util.ConvertColorShortTags over the toggle
// built fight prompt templates. Six toggles give at most 64 templates.
var compiledFightTemplates sync.Map // template string -> compiled string

func compiledFightTemplate(tmpl string) string {
	if v, ok := compiledFightTemplates.Load(tmpl); ok {
		return v.(string)
	}
	compiled := util.ConvertColorShortTags(tmpl)
	compiledFightTemplates.Store(tmpl, compiled)
	return compiled
}

// SendReplacingPrompt writes b (ready to send) over the prompt on screen
// (connections.SendReplacingPrompt), which erases every row of it, an open
// question included. So it also forgets the question the redraw last drew
// (PromptDrawnTempKey): the redraw that follows must draw it again, not skip
// it as unchanged. Every write of text over a player's prompt goes through
// here.
func (u *UserRecord) SendReplacingPrompt(b []byte) {
	connections.SendReplacingPrompt(u.connectionId, b)
	u.sessionMu.Lock()
	delete(u.tempDataStore, PromptDrawnTempKey)
	u.sessionMu.Unlock()
}

// SendCommandPrompt draws prompt (a CommandPromptBody, tags still in it) as
// sent, already parsed or not as the connection takes it, over the prompt
// on screen (connections.SendPrompt). For callers outside the world lock,
// who build the body under it and send after.
func SendCommandPrompt(connId uint64, prompt string, sent string) {
	connections.SendPrompt(connId, []byte(sent), PromptCols(prompt))
}

// PromptCols is the fewest columns the last line of prompt (a
// CommandPromptBody, which may be wrapped onto several lines) can fill
// (connections.MinCols): its tags, escape sequences and telnet go-ahead take
// none. connections.SendPrompt counts the lines above it from the line
// breaks it writes.
func PromptCols(prompt string) int {
	visible := ansitags.Parse(strings.TrimSuffix(prompt, term.TelnetGoAhead.String()), ansitags.StripTags)
	return connections.MinCols(visible[strings.LastIndexByte(visible, '\n')+1:])
}

// CommandPromptBody is the prompt to draw now: an open question, else the
// pager's stop line, else the player's prompt, word wrapped to WrapWidth,
// then what they have typed and a telnet go-ahead when the client asks for
// one. It clears nothing; the sender clears the old prompt.
func (u *UserRecord) CommandPromptBody() string {

	promptOut := ``

	if u.activePrompt != nil {

		if activeQuestion := u.activePrompt.GetNextQuestion(); activeQuestion != nil {
			promptOut = activeQuestion.String()
		}
	}

	// #842: while a reply's pages wait, the stop line is the prompt, so every
	// redraw (after a combat line, say) puts it back under the text. An open
	// question shows instead (the pages keep waiting), since the typed line
	// answers it.
	if !u.questionOpen() {
		if stop := u.pagerStopLine(); stop != `` {
			promptOut = stop
		}
	}

	goAhead := ``
	if connections.GetClientSettings(u.ConnectionId()).SendTelnetGoAhead {
		goAhead = term.TelnetGoAhead.String()
	}

	// The prompt is wrapped below for every reader but two (see there).
	wraps := !u.onAIPort() && goAhead == ``
	width := u.WrapWidth()

	if len(promptOut) == 0 {

		if promptDefaultCompiled == `` {
			promptDefaultCompiled = util.ConvertColorShortTags(configs.GetTextFormatsConfig().Prompt.String())
		}

		var customPrompt any = nil
		// Use IsInCombat() (CombatPhase-aware) instead of the raw
		// Aggro field — the prompt should render the fight format
		// whenever the player is engaged, even if the legacy Aggro
		// pointer happens to be transiently nil between rounds.
		// IsInCombat falls back to Aggro for legacy code paths that
		// haven't wired CombatPhase yet.
		var inCombat bool = u.Character.IsInCombat()

		if inCombat {
			customPrompt = u.GetConfigOption(`fprompt-compiled`)
			if customPrompt == nil {
				// Toggle-driven cache (kept current by set.go when a toggle changes)
				cached := u.GetConfigOption(`fprompt-default-compiled`)
				if cached == nil {
					// No toggle customizations — use the server config default
					if fightPromptDefaultCompiled == `` {
						fightPromptDefaultCompiled = util.ConvertColorShortTags(configs.GetTextFormatsConfig().FightPrompt.String())
					}
					customPrompt = fightPromptDefaultCompiled
				} else {
					// The saved copy only marks "this player has toggled
					// something". Render from today's template, so a save
					// compiled by an older build (one whose {tank} block
					// lacked {tankpos}{tankbar}, #591) cannot pin the
					// player to stale tokens. set.go rewrites the saved
					// copy on the next toggle; the render path writes
					// nothing, so it adds no map write to a shared read.
					customPrompt = compiledFightTemplate(u.BuildFightPromptTemplate())
				}
			}
		}

		// No other custom prompts? try the default setting
		if customPrompt == nil {
			customPrompt = u.GetConfigOption(`prompt-compiled`)
		}

		render := func(style promptVitalStyle) string {
			out := ``
			if ansiPrompt, ok := customPrompt.(string); ok {
				out = u.processPromptString(ansiPrompt, style)
			}
			// Still nothing? Default to ... default
			if len(out) == 0 {
				out = u.processPromptString(promptDefaultCompiled, style)
			}
			return out
		}

		// A prompt whose health, stamina and conviction bars make a line of
		// it wider than the screen is drawn with single-glyph colored pips
		// (renderVitalPip, #782, owner 2026-12-26) so a phone fits the prompt
		// on one line. Only where the prompt wraps: a go-ahead client and an
		// AI port connection get it whole and unchanged, bars and all. A screen
		// reader account always hears words (vitalWord). Only below
		// MaxAutoWrapWidth columns too: a desktop screen keeps the bars and
		// lets a long line (the fight prompt with its tank block) wrap.
		baseStyle := promptVitalBars
		if u.ScreenReader {
			baseStyle = promptVitalWords
		}
		promptOut = render(baseStyle)
		if wraps && !u.ScreenReader && width < MaxAutoWrapWidth && util.WidestLine(promptOut) > width {
			promptOut = render(promptVitalPips)
		}

	}

	// Every prompt is word wrapped here, at the width game text uses, by the
	// one prompt wrapper (messaging.WrapPrompt): a long one breaks between
	// words, not mid-word or mid-bar, and a prompt that fits is unchanged.
	// What the player has typed follows on the last line. Two readers get the
	// prompt whole, as before prompts wrapped: a connection on the AI port
	// (no screen; an agent reads the prompt as one line, as the pager leaves
	// its replies whole), and a client that asked for the telnet go-ahead (a
	// MUD client finds the prompt by that signal, wraps the line itself, and
	// its triggers and gauges read it as one line; owner, 2026-11-21).
	if wraps {
		promptOut = messaging.WrapPrompt(promptOut, width)
	}

	unsent, suggested := u.GetUnsentText()
	// A secret answer half typed (a password, or a line set aside after a
	// fight dropped one, plan 3c K31) is redrawn as its echo was drawn, one *
	// a letter (term.MaskEcho), and nothing is suggested from it.
	if u.InputMasked() {
		unsent, suggested = string(term.MaskEcho([]byte(unsent))), ``
	}
	if len(suggested) > 0 {
		suggested = `<ansi fg="suggested-text">` + suggested + `</ansi>`
	}
	return promptOut + unsent + suggested + goAhead

}

// ProcessPromptString renders promptStr for this player: the vitals as bars,
// or as words for a screen reader account.
func (u *UserRecord) ProcessPromptString(promptStr string) string {
	style := promptVitalBars
	if u.ScreenReader {
		style = promptVitalWords
	}
	return u.processPromptString(promptStr, style)
}

// processPromptString renders promptStr, drawing {hpbar} {stbar} {cvbar},
// {tankbar}, and {targethealth} according to style: 10-block bars
// (promptVitalBars), screen-reader words (promptVitalWords), or single-glyph
// colored pips (promptVitalPips, #782).
func (u *UserRecord) processPromptString(promptStr string, style promptVitalStyle) string {

	promptOut := strings.Builder{}

	var hpPct, mpPct int = -1, -1
	var hpClass, mpClass string

	// Lazily resolve whether the player can see their target (blindness /
	// dark room without special vision). Computed at most once per render
	// and only when a target-derived token is actually present, so the
	// out-of-combat default prompt pays no room-lookup cost.
	sightChecked := false
	targetSight := messaging.SightFull
	sight := func() messaging.SightDecision {
		if !sightChecked {
			targetSight = u.promptTargetSight()
			sightChecked = true
		}
		return targetSight
	}
	sees := func() bool { return sight() == messaging.SightFull }

	// The tank, resolved at most once per render and only when a tank
	// token is present. Nil when the player can't see the fight: who the
	// target is hitting is information they don't have.
	tankChecked := false
	var tank *characters.Character
	var tankColor string
	tankOf := func() (*characters.Character, string) {
		if !tankChecked {
			tankChecked = true
			if sees() {
				tank, tankColor = u.promptTank()
			}
		}
		return tank, tankColor
	}

	promptLen := len(promptStr)
	tagStartPos := -1

	for i := range promptLen {
		if promptStr[i] == '{' {
			tagStartPos = i
			continue
		}
		if promptStr[i] == '}' {

			switch promptStr[tagStartPos : i+1] {

			case `{\n}`:
				promptOut.WriteString("\n")

			case `{hp}`:
				if len(hpClass) == 0 {
					hpClass = fmt.Sprintf(`health-%d`, util.QuantizeTens(u.Character.DisplayHealth(), u.Character.HealthMax.Value))
				}
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d</ansi>`, hpClass, u.Character.DisplayHealth()))

			case `{hp:-}`:
				promptOut.WriteString(strconv.Itoa(u.Character.DisplayHealth()))
			case `{HP}`:
				if len(hpClass) == 0 {
					hpClass = fmt.Sprintf(`health-%d`, util.QuantizeTens(u.Character.DisplayHealth(), u.Character.HealthMax.Value))
				}
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d</ansi>`, hpClass, u.Character.HealthMax.Value))
			case `{HP:-}`:
				promptOut.WriteString(strconv.Itoa(u.Character.HealthMax.Value))
			case `{hp%}`:
				if hpPct == -1 {
					hpPct = int(math.Floor(float64(u.Character.DisplayHealth()) / float64(u.Character.HealthMax.Value) * 100))
				}
				if len(hpClass) == 0 {
					hpClass = fmt.Sprintf(`health-%d`, util.QuantizeTens(u.Character.DisplayHealth(), u.Character.HealthMax.Value))
				}
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d%%</ansi>`, hpClass, hpPct))

			case `{hp%:-}`:
				if hpPct == -1 {
					hpPct = int(math.Floor(float64(u.Character.DisplayHealth()) / float64(u.Character.HealthMax.Value) * 100))
				}
				promptOut.WriteString(strconv.Itoa(hpPct))
				promptOut.WriteString(`%`)

			case `{mp}`:
				if len(mpClass) == 0 {
					mpClass = fmt.Sprintf(`mana-%d`, util.QuantizeTens(u.Character.Conviction, u.Character.ConvictionMax.Value))
				}
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d</ansi>`, mpClass, u.Character.Conviction))

			case `{mp:-}`:
				promptOut.WriteString(strconv.Itoa(u.Character.Conviction))

			case `{MP}`:
				if len(mpClass) == 0 {
					mpClass = fmt.Sprintf(`mana-%d`, util.QuantizeTens(u.Character.Conviction, u.Character.ConvictionMax.Value))
				}
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d</ansi>`, mpClass, u.Character.ConvictionMax.Value))

			case `{MP:-}`:
				promptOut.WriteString(strconv.Itoa(u.Character.ConvictionMax.Value))

			case `{mp%}`:
				if mpPct == -1 {
					mpPct = int(math.Floor(float64(u.Character.Conviction) / float64(u.Character.ConvictionMax.Value) * 100))
				}
				if len(mpClass) == 0 {
					mpClass = fmt.Sprintf(`mana-%d`, util.QuantizeTens(u.Character.Conviction, u.Character.ConvictionMax.Value))
				}
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d%%</ansi>`, mpClass, mpPct))

			case `{mp%:-}`:
				if mpPct == -1 {
					mpPct = int(math.Floor(float64(u.Character.Conviction) / float64(u.Character.ConvictionMax.Value) * 100))
				}
				promptOut.WriteString(strconv.Itoa(mpPct))
				promptOut.WriteString(`%`)

			case `{st}`:
				stClass := fmt.Sprintf(`health-%d`, util.QuantizeTens(u.Character.Stamina, u.Character.StaminaMax.Value))
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d</ansi>`, stClass, u.Character.Stamina))

			case `{st:-}`:
				promptOut.WriteString(strconv.Itoa(u.Character.Stamina))

			case `{ST}`:
				stClass := fmt.Sprintf(`health-%d`, util.QuantizeTens(u.Character.Stamina, u.Character.StaminaMax.Value))
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d</ansi>`, stClass, u.Character.StaminaMax.Value))

			case `{ST:-}`:
				promptOut.WriteString(strconv.Itoa(u.Character.StaminaMax.Value))

			case `{cv}`:
				cvClass := fmt.Sprintf(`mana-%d`, util.QuantizeTens(u.Character.Conviction, u.Character.ConvictionMax.Value))
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d</ansi>`, cvClass, u.Character.Conviction))

			case `{cv:-}`:
				promptOut.WriteString(strconv.Itoa(u.Character.Conviction))

			case `{CV}`:
				cvClass := fmt.Sprintf(`mana-%d`, util.QuantizeTens(u.Character.Conviction, u.Character.ConvictionMax.Value))
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d</ansi>`, cvClass, u.Character.ConvictionMax.Value))

			case `{CV:-}`:
				promptOut.WriteString(strconv.Itoa(u.Character.ConvictionMax.Value))

			case `{hpbar}`:
				reservedHP := u.Character.GetPoolReservation("health", u.Character.HealthMax.Value)
				switch style {
				case promptVitalWords:
					promptOut.WriteString(vitalWord(`hp`, u.Character.Health, u.Character.HealthMax.Value, reservedHP))
				case promptVitalPips:
					promptOut.WriteString(renderVitalPip(u.Character.Health, u.Character.HealthMax.Value, reservedHP))
				default:
					promptOut.WriteString(renderVitalBar(u.Character.Health, u.Character.HealthMax.Value, reservedHP))
				}

			case `{stbar}`:
				reservedSP := u.Character.GetPoolReservation("stamina", u.Character.StaminaMax.Value)
				switch style {
				case promptVitalWords:
					promptOut.WriteString(vitalWord(`sp`, u.Character.Stamina, u.Character.StaminaMax.Value, reservedSP))
				case promptVitalPips:
					promptOut.WriteString(renderVitalPip(u.Character.Stamina, u.Character.StaminaMax.Value, reservedSP))
				default:
					promptOut.WriteString(renderVitalBar(u.Character.Stamina, u.Character.StaminaMax.Value, reservedSP))
				}

			case `{cvbar}`:
				reservedCP := u.Character.GetPoolReservation("conviction", u.Character.ConvictionMax.Value)
				switch style {
				case promptVitalWords:
					promptOut.WriteString(vitalWord(`cp`, u.Character.Conviction, u.Character.ConvictionMax.Value, reservedCP))
				case promptVitalPips:
					promptOut.WriteString(renderVitalPip(u.Character.Conviction, u.Character.ConvictionMax.Value, reservedCP))
				default:
					promptOut.WriteString(renderVitalBar(u.Character.Conviction, u.Character.ConvictionMax.Value, reservedCP))
				}

			case `{pet_hp}`:
				if len(u.Character.Companions) > 0 && u.Character.Companions[0].InstanceId > 0 {
					if pet := mobs.GetInstance(u.Character.Companions[0].InstanceId); pet != nil && pet.Character.HealthMax.Value > 0 {
						petClass := fmt.Sprintf(`health-%d`, util.QuantizeTens(pet.Character.DisplayHealth(), pet.Character.HealthMax.Value))
						pct := int(math.Floor(float64(pet.Character.DisplayHealth()) / float64(pet.Character.HealthMax.Value) * 100))
						promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d%%</ansi>`, petClass, pct))
					}
				}

			case `{pet_sp}`:
				if len(u.Character.Companions) > 0 && u.Character.Companions[0].InstanceId > 0 {
					if pet := mobs.GetInstance(u.Character.Companions[0].InstanceId); pet != nil && pet.Character.StaminaMax.Value > 0 {
						petClass := fmt.Sprintf(`health-%d`, util.QuantizeTens(pet.Character.Stamina, pet.Character.StaminaMax.Value))
						pct := int(math.Floor(float64(pet.Character.Stamina) / float64(pet.Character.StaminaMax.Value) * 100))
						promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d%%</ansi>`, petClass, pct))
					}
				}

			case `{pet_cp}`:
				if len(u.Character.Companions) > 0 && u.Character.Companions[0].InstanceId > 0 {
					if pet := mobs.GetInstance(u.Character.Companions[0].InstanceId); pet != nil && pet.Character.ConvictionMax.Value > 0 {
						petClass := fmt.Sprintf(`mana-%d`, util.QuantizeTens(pet.Character.Conviction, pet.Character.ConvictionMax.Value))
						pct := int(math.Floor(float64(pet.Character.Conviction) / float64(pet.Character.ConvictionMax.Value) * 100))
						promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%d%%</ansi>`, petClass, pct))
					}
				}

			case `{target}`:
				// Source target from CombatPhase (canonical) with
				// fallback to legacy Aggro inside CurrentCombatTarget.
				// Robust against transient Aggro=nil between rounds.
				//
				// Hide the target's identity when the player can't see it
				// clearly: the name is info they don't have. The target is
				// what the combat lines call it at this sight, "a figure" or
				// "something", in the same colour (#455).
				if !sees() {
					promptOut.WriteString(messaging.UnseenFigure(sight()))
				} else {
					tRef := u.Character.CurrentCombatTarget()
					if tRef.MobInstanceId > 0 {
						if m := mobs.GetInstance(tRef.MobInstanceId); m != nil {
							promptOut.WriteString(fmt.Sprintf(`<ansi fg="mobname">%s</ansi>`, m.Character.Name))
						}
					} else if tRef.UserId > 0 {
						if target := GetByUserId(tRef.UserId); target != nil {
							promptOut.WriteString(fmt.Sprintf(`<ansi fg="username">%s</ansi>`, target.Character.Name))
						}
					}
				}

			case `{targethealth}`:
				if !sees() {
					break // can't see the target — no health read
				}
				tRef := u.Character.CurrentCombatTarget()
				var tHealth, tMax int
				if tRef.MobInstanceId > 0 {
					if m := mobs.GetInstance(tRef.MobInstanceId); m != nil {
						tHealth, tMax = m.Character.Health, m.Character.HealthMax.Value
					}
				} else if tRef.UserId > 0 {
					if target := GetByUserId(tRef.UserId); target != nil {
						tHealth, tMax = target.Character.Health, target.Character.HealthMax.Value
					}
				}
				if tMax > 0 {
					if style == promptVitalPips {
						promptOut.WriteString(renderVitalPip(tHealth, tMax, 0))
					} else {
						desc, color := targetHealthDesc(tHealth, tMax)
						promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, color, desc))
					}
				}

			case `{targetpos}`:
				if !sees() {
					break // can't see the target — no position read
				}
				// FSM-driven: same color/abbrev helpers used by {pos}.
				tRef := u.Character.CurrentCombatTarget()
				var tPos position.State
				var tPosFound bool
				if tRef.MobInstanceId > 0 {
					if m := mobs.GetInstance(tRef.MobInstanceId); m != nil && m.Character.Position != nil {
						tPos = m.Character.Position.State()
						tPosFound = true
					}
				} else if tRef.UserId > 0 {
					if target := GetByUserId(tRef.UserId); target != nil && target.Character.Position != nil {
						tPos = target.Character.Position.State()
						tPosFound = true
					}
				}
				if tPosFound && tPos != position.Standing {
					promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%s</ansi>`,
						positionPromptColor(tPos), positionPromptAbbrev(tPos)))
				}

			// The tank block: {tank}{tankpos}{tankbar} show who the
			// player's target is attacking, when that is someone else.
			// Each token carries its own label and leading space, because
			// each renders nothing when nobody else is tanking (or the
			// player can't see the fight), and a label written into the
			// prompt string would then dangle.
			case `{tank}`:
				if tank, color := tankOf(); tank != nil {
					promptOut.WriteString(fmt.Sprintf(
						` <ansi fg="255">T:</ansi><ansi fg="%s">%s</ansi>`, color, tank.Name))
				}

			case `{tankpos}`:
				// Same rule as {pos} and {targetpos}: FSM-driven, shown
				// only when off Standing.
				if tank, _ := tankOf(); tank != nil && tank.Position != nil {
					if s := tank.Position.State(); s != position.Standing {
						promptOut.WriteString(fmt.Sprintf(` <ansi fg="%s">%s</ansi>`,
							positionPromptColor(s), positionPromptAbbrev(s)))
					}
				}

			case `{tankbar}`:
				if tank, _ := tankOf(); tank != nil {
					reservedTank := tank.GetPoolReservation("health", tank.HealthMax.Value)
					switch style {
					case promptVitalPips:
						promptOut.WriteString(` ` + renderVitalPip(tank.Health, tank.HealthMax.Value, reservedTank))
					case promptVitalWords:
						promptOut.WriteString(` <ansi fg="255">Thp:</ansi>` + vitalWord(`hp`, tank.Health, tank.HealthMax.Value, reservedTank))
					default:
						promptOut.WriteString(` <ansi fg="255">Thp:</ansi>` + renderVitalBar(tank.Health, tank.HealthMax.Value, reservedTank))
					}
				}

			case `{ap}`:
				// Action points were removed (#401). A prompt saved with the
				// token shows nothing in its place rather than "{ap}".

			case `{h}`:
				hiddenFlag := ``
				if u.Character.IsHidden() {
					hiddenFlag = `H`
				}
				promptOut.WriteString(hiddenFlag)

			case `{pos}`:
				// Position prompt. Chunk 4b R6: FSM-driven (15 states:
				// Standing, Prone, Supine, 11 grapples, and Sitting, which
				// shows as "Sitting" in white, #637). Hidden when
				// Standing to keep the prompt short. The token carries its own
				// leading space, so it never glues to the bar before it
				// ("CP:##########Prone") and a standing player gets no gap.
				if !u.Character.IsStanding() && u.Character.Position != nil {
					s := u.Character.Position.State()
					promptOut.WriteString(fmt.Sprintf(
						` <ansi fg="%s">%s</ansi>`,
						positionPromptColor(s),
						positionPromptAbbrev(s),
					))
				}

			case `{casting}`:
				if u.Character.Activity != nil {
					if cs, ok := u.Character.Activity.CastingData(); ok {
						spellName := cs.SpellId
						if sd := spells.GetSpell(cs.SpellId); sd != nil {
							spellName = sd.Name
						}
						promptOut.WriteString(fmt.Sprintf(
							`<ansi fg="cyan"> [%s %d/%d]</ansi>`,
							spellName, cs.FoldsAccumulated, cs.FoldsNeeded))
					}
				}

			case `{g}`:
				promptOut.WriteString(strconv.Itoa(u.Character.Gold))

			case `{enc}`:
				weight := u.Character.GetCarriedWeight()
				capacity := u.Character.CarryCapacity()
				var encLabel, encColor string
				if capacity <= 0 {
					encLabel, encColor = "crushed", "magenta-bold"
				} else {
					ratio := weight / capacity
					switch {
					case ratio <= 0.25:
						encLabel, encColor = "light", "green"
					case ratio <= 0.50:
						encLabel, encColor = "moderate", "yellow"
					case ratio <= 0.75:
						encLabel, encColor = "heavy", "red"
					case ratio <= 1.00:
						encLabel, encColor = "overburdened", "red-bold"
					default:
						encLabel, encColor = "crushed", "magenta-bold"
					}
				}
				promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, encColor, encLabel))

			case `{tox}`:
				// Toxicity band tier word, colored by severity. Blank at band 0
				// so a default prompt stays quiet for an unaffected player. The
				// two lowest bands are warnings that carry no penalty, so they
				// get muted colors -- visible, but not alarming.
				band := u.Character.ToxicityBand()
				if band > 0 {
					bandName := u.Character.ToxicityBandName()
					var toxColor string
					switch band {
					case 1:
						toxColor = "black-bold" // sour -- barely there
					case 2:
						toxColor = "white" // unsettled -- noticeable, harmless
					case 3:
						toxColor = "yellow" // queasy -- first band that costs you
					case 4:
						toxColor = "red"
					default:
						toxColor = "red-bold"
					}
					promptOut.WriteString(fmt.Sprintf(`<ansi fg="%s">%s</ansi>`, toxColor, bandName))
				}

			case `{i}`:
				promptOut.WriteString(strconv.Itoa(len(u.Character.Items)))

			case `{I}`:
				promptOut.WriteString(strconv.Itoa(int(u.Character.CarryCapacity())))

			case `{w}`:
				if u.Character.CombatPhase != nil {
					promptOut.WriteString(strconv.Itoa(u.Character.RoundsWaiting()))
				} else {
					promptOut.WriteString(`0`)
				}

			case `{t}`:
				gd := gametime.GetDate()
				promptOut.WriteString(gd.String(true))

			case `{T}`:
				gd := gametime.GetDate()
				promptOut.WriteString(gd.String())

			}
			tagStartPos = -1
			continue
		}

		if tagStartPos == -1 {
			promptOut.WriteByte(promptStr[i])
		}
	}

	return collapseEmptyPromptSlots(promptOut.String())
}

var (
	// promptTagsExpr matches any run of ansi tags, which carry no visible
	// width, between a bracket and a slot separator.
	promptTagsExpr       = `((?:</?ansi[^>]*>)*)`
	promptEmptyLeftSlot  = regexp.MustCompile(`\[` + promptTagsExpr + `\|`)
	promptEmptyRightSlot = regexp.MustCompile(`\|` + promptTagsExpr + `\]`)
	promptEmptyGroup     = regexp.MustCompile(`\[` + promptTagsExpr + `\]`)
)

// collapseEmptyPromptSlots tidies a rendered prompt's `[a|b]` groups when a
// token in them rendered nothing: `[|bruised]` (a standing target has no
// position) reads `[bruised]`, `[Prone|]` reads `[Prone]`, and a group with
// both slots empty (a target the player cannot see) is dropped. The colour
// tags around the slots are kept. This runs on the rendered text, so it
// covers the shipped fight prompt, the toggle-built one and a player's own.
func collapseEmptyPromptSlots(s string) string {
	if !strings.Contains(s, "|") && !strings.Contains(s, "[") {
		return s
	}
	s = promptEmptyLeftSlot.ReplaceAllString(s, `[$1`)
	s = promptEmptyRightSlot.ReplaceAllString(s, `$1]`)
	return promptEmptyGroup.ReplaceAllString(s, `$1`)
}

// positionPromptColor returns the ANSI color name for the {pos}
// prompt token, replacing the legacy
// CombatPosition.GetPositionColor (sunset in chunk 4b S5).
func positionPromptColor(s position.State) string {
	switch s {
	case position.Standing, position.Sitting: // Sitting is a chosen rest (#637), not a danger
		return "white"
	case position.Prone, position.Supine:
		return "yellow"
	case position.Clinch, position.BackStanding:
		return "orange"
	default: // all 9 ground-grapple states
		return "red"
	}
}

// positionPromptAbbrev keeps the {pos} token narrow. State names
// longer than ~5 chars get an abbreviated form; the full names are
// available via Position.State().String() for any caller that
// needs them.
func positionPromptAbbrev(s position.State) string {
	switch s {
	case position.BackStanding:
		return "B.Std"
	case position.BackGround:
		return "B.Gnd"
	case position.SideControl:
		return "SC"
	case position.KneeOnBelly:
		return "KOB"
	case position.NorthSouth:
		return "N-S"
	case position.HalfGuard:
		return "H.Gd"
	default:
		return s.String()
	}
}
