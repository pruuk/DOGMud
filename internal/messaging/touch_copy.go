package messaging

import (
	"fmt"
	"strings"
)

// Inline touch-copy tags (#1040): a single unified markup pair usable across
// Go command replies, templates, periodic tips, dialogue, items, and rooms.
const (
	tagTouchOpen  = `<touch>`
	tagTouchClose = `</touch>`
	tagTypedOpen  = `<typed>`
	tagTypedClose = `</typed>`
)

// hasTouchCopyTag is the zero-allocation fast path: true only when text
// contains any of the four literal touch-copy tag tokens.
func hasTouchCopyTag(text string) bool {
	return strings.Contains(text, tagTouchOpen) ||
		strings.Contains(text, tagTouchClose) ||
		strings.Contains(text, tagTypedOpen) ||
		strings.Contains(text, tagTypedClose)
}

// touchTagKind classifies the next literal touch-copy tag token found in text.
type touchTagKind uint8

const (
	// tagKindNone indicates no touch-copy tag token remains.
	tagKindNone touchTagKind = iota
	// tagKindTouchOpen matches <touch>.
	tagKindTouchOpen
	// tagKindTouchClose matches </touch>.
	tagKindTouchClose
	// tagKindTypedOpen matches <typed>.
	tagKindTypedOpen
	// tagKindTypedClose matches </typed>.
	tagKindTypedClose
)

// nextTouchTag finds the earliest occurrence of any of the four literal tags
// in s, returning its byte offset, byte length, and kind. Returns (-1, 0,
// tagKindNone) when none remain.
func nextTouchTag(s string) (idx, n int, kind touchTagKind) {
	best := -1
	check := func(tok string, k touchTagKind) {
		if i := strings.Index(s, tok); i >= 0 && (best < 0 || i < best) {
			best, n, kind = i, len(tok), k
		}
	}
	check(tagTouchOpen, tagKindTouchOpen)
	check(tagTouchClose, tagKindTouchClose)
	check(tagTypedOpen, tagKindTypedOpen)
	check(tagTypedClose, tagKindTypedClose)
	return best, n, kind
}

// SelectTouchVariant resolves <touch>...</touch> and <typed>...</typed> spans
// for a recipient with (touch=true) or without (touch=false) an active touch
// deck (#1040).
//
// When none of the four literal tags appear, text is returned untouched with
// zero allocations. Nested <ansi> tags inside either branch are preserved.
// On malformed input, SelectTouchVariant never panics and never leaks raw tag
// tokens: orphan closers are stripped, an unclosed opener runs to EOF (kept
// if active mode, dropped if inactive), and nested touch/typed tags inside an
// open span are stripped.
func SelectTouchVariant(text string, touch bool) string {
	if !hasTouchCopyTag(text) {
		return text
	}
	var b strings.Builder
	b.Grow(len(text))

	const (
		statePlain = iota
		stateTouch
		stateTyped
	)
	state := statePlain
	rest := text
	for len(rest) > 0 {
		idx, n, kind := nextTouchTag(rest)
		if idx < 0 {
			if state == statePlain || (state == stateTouch && touch) || (state == stateTyped && !touch) {
				b.WriteString(rest)
			}
			break
		}
		if idx > 0 {
			if state == statePlain || (state == stateTouch && touch) || (state == stateTyped && !touch) {
				b.WriteString(rest[:idx])
			}
		}
		rest = rest[idx+n:]
		switch kind {
		case tagKindTouchOpen:
			if state == statePlain {
				state = stateTouch
			}
		case tagKindTouchClose:
			if state == stateTouch {
				state = statePlain
			}
		case tagKindTypedOpen:
			if state == statePlain {
				state = stateTyped
			}
		case tagKindTypedClose:
			if state == stateTyped {
				state = statePlain
			}
		}
	}
	return b.String()
}

// ValidateTouchVariantTags rejects unclosed, orphan-closing, mismatched, or
// nested <touch>/<typed> tags. Used by repo guards and tips.Validate (#1040).
func ValidateTouchVariantTags(text string) error {
	if !hasTouchCopyTag(text) {
		return nil
	}
	const (
		statePlain = iota
		stateTouch
		stateTyped
	)
	state := statePlain
	rest := text
	for len(rest) > 0 {
		idx, n, kind := nextTouchTag(rest)
		if idx < 0 {
			break
		}
		rest = rest[idx+n:]
		switch kind {
		case tagKindTouchOpen:
			if state != statePlain {
				return fmt.Errorf("nested %s tag", tagTouchOpen)
			}
			state = stateTouch
		case tagKindTouchClose:
			if state != stateTouch {
				return fmt.Errorf("unexpected %s tag", tagTouchClose)
			}
			state = statePlain
		case tagKindTypedOpen:
			if state != statePlain {
				return fmt.Errorf("nested %s tag", tagTypedOpen)
			}
			state = stateTyped
		case tagKindTypedClose:
			if state != stateTyped {
				return fmt.Errorf("unexpected %s tag", tagTypedClose)
			}
			state = statePlain
		}
	}
	switch state {
	case stateTouch:
		return fmt.Errorf("unclosed %s tag", tagTouchOpen)
	case stateTyped:
		return fmt.Errorf("unclosed %s tag", tagTypedOpen)
	}
	return nil
}
