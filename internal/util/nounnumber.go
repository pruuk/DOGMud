package util

import "slices"

import "strings"

// NounNumberVariants lists the other singular/plural spellings of a typed
// noun, in the order callers should try them (the exact spelling is the
// caller's first try): "-es" removed or added, "-ies" to "-y", then plain "-s"
// removed or added, then "-y" to "-ies". A word already ending in "s" never
// gains an "s" and a word ending in "ss" never loses one, so "mos" does not
// reach "moss". Only the end of the string changes, so a multi-word phrase
// varies in its last word. The input is used as given; lower-case it first.
//
// Room noun lookup (rooms.FindNoun) and quest trigger noun filters
// (questengine) both use this, so a noun a player can look at is a noun a
// quest trigger can see.
func NounNumberVariants(word string) []string {
	var out []string
	if before, ok := strings.CutSuffix(word, "es"); ok {
		out = append(out, before)
	} else {
		out = append(out, word+"es")
	}
	if before, ok := strings.CutSuffix(word, "ies"); ok {
		out = append(out, before+"y")
	}
	if before, ok := strings.CutSuffix(word, "s"); ok {
		if !strings.HasSuffix(word, "ss") {
			out = append(out, before)
		}
	} else {
		out = append(out, word+"s")
	}
	if before, ok := strings.CutSuffix(word, "y"); ok {
		out = append(out, before+"ies")
	}
	return out
}

// NounHyphenFold treats a hyphen as a space. Room text highlights a noun as
// `nave-lamps` while its key is `nave lamps`, so noun matching (rooms.FindNoun,
// rooms.Room.NounNamedBy, quest trigger nouns) folds both the typed text and
// the keys through this before comparing.
func NounHyphenFold(s string) string {
	return strings.ReplaceAll(s, "-", " ")
}

// NounFold is the one form the noun finder and the name comparisons build
// on: lower case, a hyphen read as a space (NounHyphenFold), any run of white
// space as one space, trimmed. The noun finder looks for a key in this form,
// so a form never holds two spaces in a row (3n).
func NounFold(s string) string {
	return strings.Join(strings.Fields(NounHyphenFold(strings.ToLower(s))), " ")
}

// NounNameForm is NounFold with apostrophes dropped (NormalizeForMatch): the
// form two names are compared in when a player names a thing in full, since
// players never type an apostrophe ("potters wheel" names "potter's wheel").
func NounNameForm(s string) string {
	return NounFold(NormalizeForMatch(s))
}

// NounsDifferOnlyByNumber reports whether a and b are different spellings of
// one noun's number: b is one of a's NounNumberVariants or the reverse.
func NounsDifferOnlyByNumber(a, b string) bool {
	if a == "" || b == "" || a == b {
		return false
	}
	if slices.Contains(NounNumberVariants(a), b) {
		return true
	}
	return slices.Contains(NounNumberVariants(b), a)
}
