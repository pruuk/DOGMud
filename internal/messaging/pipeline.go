package messaging

import "strings"

// Channel discriminates the broadcast path. Audio bypasses the sight
// gate and the anonymizer; visual runs the full per-recipient
// pipeline. Both channels run style normalization, color, and wrap.
type Channel int

const (
	ChannelAudio Channel = iota
	ChannelVisual
)

// RenderInput bundles the parameters for one recipient's pipeline
// pass. The caller (Room/UserRecord Send helpers) constructs one of
// these per recipient and invokes RenderForRecipient.
//
// SightDecision is computed by the caller using the predicates in
// predicates.go BEFORE entering the pipeline; the pipeline trusts it.
// CanSeeClearly + ChannelVisual → full visual text.
// CanSeeShapes only + ChannelVisual → anonymized text.
// Neither + ChannelVisual → empty return ("don't deliver").
// ChannelAudio ignores SightDecision entirely.
type RenderInput struct {
	Category       Category
	Text           string
	Channel        Channel
	SightDecision  SightDecision
	LineWidth      int
	TouchDeck      bool
	TrustTouchTags bool // server-authored content on chat categories (e.g. NPC speech)
}

// SightDecision is the precomputed visibility verdict for one recipient.
type SightDecision int

const (
	SightFull   SightDecision = iota // CanSeeClearly
	SightShapes                      // !CanSeeClearly && CanSeeShapes (infrared in dark)
	SightNone                        // can't see at all
)

// RenderForRecipient runs the pipeline for one recipient and returns
// the final delivery string. Empty return means "don't deliver".
//
// Stage order:
//  1. Compose (caller-provided in.Text)
//  2. Normalize (normalize.go — wired in T8)
//  3. Sight gate (visual channel only)
//  4. Anonymize (infrared-only path; anonymize.go — wired in T6)
//  5. Color (color.go — wired in T2 alongside this stub)
//  6. Wrap (wrap.go — wired in T5)
//  7. Deliver (caller does this; pipeline returns the string)
//
// Each stub stage is a no-op until its task lands. Order is locked.
func RenderForRecipient(in RenderInput) string {
	// Stage 1b: a message carries no trailing line break. Every deliverer
	// (UserRecord.SendText, the Room sends) ends the message with its own
	// "\n", so a text that already ended in one (a template's last line,
	// 466 help pages among them) printed a stray blank line after it
	// (#614). A blank line is sent on purpose with SendBlankLine or not at
	// all (#610). A text of nothing but line breaks comes out empty and is
	// not delivered.
	text := strings.TrimRight(in.Text, "\r\n")
	if text == "" {
		return ""
	}

	// Stage 0: resolve <touch>/<typed> variants before normalization and
	// wrapping (#1040). Player-authored chat categories are skipped unless
	// TrustTouchTags is set (server-authored NPC speech), so typed player
	// chat can never spoof touch/typed markup.
	if in.TrustTouchTags || !isPlayerChatCategory(in.Category) {
		text = SelectTouchVariant(text, in.TouchDeck)
		text = strings.TrimRight(text, "\r\n")
		if text == "" {
			return ""
		}
	}

	// Stage 2: normalize (stubbed; T8 lands the implementation).
	text = normalize(in.Category, text)

	// Stage 3: sight gate (visual channel only).
	if in.Channel == ChannelVisual {
		switch in.SightDecision {
		case SightNone:
			return ""
		case SightShapes:
			// Stage 4: anonymize (stubbed; T6 lands the implementation).
			text = anonymize(text)
			// A shapes-only spectator of a fight sees no weapon's name
			// (ruling R8). Every spectator combat line reaches here: the
			// spectator drain and the Trio observer seats both render
			// through this stage.
			if isCombatNarration(in.Category) {
				text = HideWeapons(text, SightShapes)
			}
		}
	}

	// Stage 5: color (stubbed; T2 lands a no-op, T4 wires data).
	text = applyCategoryColor(in.Category, text)

	// Stage 6: wrap, for the categories shouldWrap admits. Layouts that
	// must never fold (banners, ASCII art, side-by-side templates, screens)
	// are excluded by category; see shouldWrap for the full list and the
	// reason for each exclusion. WrapAnsi also remains callable directly by
	// a layout that wraps its own inner column, such as motd.go's
	// box-bordered banner, whose finished lines fit the reader and pass
	// this stage unchanged.
	if shouldWrap(in.Category) {
		text = wrap(text, in.LineWidth)
	}

	return text
}

// shouldWrap controls whether the pipeline's wrap stage fires, by
// Category. It is an explicit ALLOWLIST and the default is false, so a
// category nobody has classified keeps today's behavior. That is the
// fail-safe direction: a narration category missing from this list ships
// slightly ugly, where a table category wrongly added to it ships
// mangled.
//
// Shape follows skipStages in normalize.go, this package's established
// idiom for per-Category policy.
//
// DELIBERATELY ABSENT, and each one has a reason:
//
//   - CategoryAdmin is staff tooling, read on a wide screen and laid out to
//     it: the admin config dump alone runs to 158 columns.
//   - CategoryScreen is a laid-out screen (help, the map, the achievements
//     list, menus) that fits itself to the reader where it needs to.
//   - CategoryRoomDescription renders a side-by-side block, prose left
//     and minimap right. TestRoomDescriptionSkipsWrap pins it.
//   - CategorySplash is rendered ASCII art.
//   - CategorySkillProgress is a banner with its own formatting, and
//     skipStages already excludes it for the same reason.
//   - CategoryWhisper goes to one known reader, so each sender wraps it
//     itself to that reader's WrapWidth (usercommands/whisper.go, reply.go,
//     mobcommands/whisper.go). Adding it here would wrap the same text
//     twice.
//   - CategoryDefault is the fail-safe itself.
//   - GrappleHigh, Login, OOC and Toxin have zero production senders, so
//     any policy here would be unreachable.
//
// A category that also carries tables can still be admitted (System,
// Broadcast): WrapAnsi copies a line that fits unchanged, padding included,
// so a table narrower than the reader passes untouched. A row wider than
// the reader folds, which is what the reader's screen would do to it anyway.
func shouldWrap(cat Category) bool {
	switch cat {
	// Combat — hits.
	case CategoryHitMelee, CategoryHitBlunt, CategoryHitNaturalSharp,
		CategoryHitRanged, CategoryHitCaster, CategoryHitUnarmed,
		// Combat — defense.
		CategoryDodge, CategoryParry, CategoryBlock,
		// Combat — grapple.
		CategoryGrappleFlow,
		// Combat — outcome.
		CategorySubmission, CategoryDeath, CategoryCombatSummary,
		CategoryCombatBlindWarning,
		// Combat — special moves.
		CategorySurpriseAttack, CategoryKick, CategoryTrip, CategoryBash,
		CategoryRally, CategoryWarcry, CategoryTauntSuccess,
		CategoryTauntResist, CategoryTauntFailure,
		// Spells.
		CategorySpellFold, CategorySpellDisruption, CategorySpellElemental,
		CategorySpellEnhancement, CategorySpellMental, CategorySpellVital,
		CategorySpellManifestation,
		// NPC and ambient prose.
		CategoryNPCDialogue, CategoryDialogueHint, CategoryMobIdle,
		CategoryMobEmote, CategoryRoomEntry, CategoryRoomExit,
		CategoryWeather, CategoryTimeOfDay, CategoryLight, CategoryRoomIdle,
		// Sent to a whole room, so each reader's own width applies. No sender
		// may wrap these first.
		CategorySpeech, CategoryShout, CategoryEmote,
		// Other narration plus tips.
		CategoryLoot, CategoryEquipment, CategoryConditionApply,
		CategoryConditionExpire, CategoryMutation, CategoryTip,
		// The quit line (#449): one sentence of narration to the room.
		CategoryLogout,
		// The crafter's own work lines (#515): recipe prose runs long.
		CategoryCraft,
		// The room's lines about a crafter (owner ruling C).
		CategoryCraftSeen,
		// Output a player reads as sentences. Each can also carry a table or a
		// box, and WrapAnsi leaves a line that fits exactly as it came, so
		// only a line wider than the reader folds. No sender may wrap these
		// first.
		CategorySystem, CategoryWarning, CategoryError, CategoryRefusal,
		CategoryUsage, CategoryGroup, CategoryBroadcast:
		return true
	}
	return false
}

// Stub implementations — each task replaces its stub.
// Keeping them in pipeline.go for now; T5/T6/T8 move them to their
// own files.

func normalize(cat Category, text string) string {
	return Normalize(cat, text)
}
func anonymize(text string) string {
	return Anonymize(text)
}
func applyCategoryColor(cat Category, text string) string {
	if cat == CategoryDefault || text == "" {
		return text
	}
	return `<ansi fg="` + cat.String() + `">` + text + `</ansi>`
}
func wrap(text string, maxWidth int) string {
	return WrapAnsi(text, maxWidth)
}
