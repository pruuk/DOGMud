package items

import (
	"regexp"
	"strings"
)

// ArticlePrefix returns what a line puts before one item's name, trailing
// space included, so a caller writes `"You find %s%s"` with no space of its
// own: "some " for a name that reads as plural ("Iron Lockpicks", "Leather
// Boots"), otherwise "an " before a vowel and "a " before anything else, the
// letter rule the messaging normalizer applies. A sale line once read "You
// sell an Iron Lockpicks".
//
// A name that already starts with an article ("A Sheaf of Gleaned Grain",
// "An", "The", "Some") gets nothing: a forage line once read "You find an A
// Sheaf of Gleaned Grain." (2026-10-17).
//
// A name reads as plural when its last word ends in "s" but not "ss", "us"
// or "is" (Cutlass, Abacus and Aegis stay singular). Item data has no plural
// field; every shipped name this rule calls plural is one (2026-10-17).
//
// The rule reads the name as it shows: colour tags are skipped, and so is
// the star a quest item's DisplayName opens with, so "★An Old Key" gets
// nothing and "★Old Key" gets "an " (a recipe line once read "To receive a
// ★An Old Key", review of plan 3b-3).
func ArticlePrefix(name string) string {
	_, rest := nameLead(name)
	words := strings.Fields(nameTag.ReplaceAllString(rest, ``))
	if len(words) == 0 {
		return `a `
	}
	if len(words) > 1 {
		switch strings.ToLower(words[0]) {
		case `a`, `an`, `the`, `some`:
			return ``
		}
	}
	last := strings.ToLower(words[len(words)-1])
	if strings.HasSuffix(last, `s`) && !strings.HasSuffix(last, `ss`) &&
		!strings.HasSuffix(last, `us`) && !strings.HasSuffix(last, `is`) {
		return `some `
	}
	switch strings.ToLower(words[0])[0] {
	case 'a', 'e', 'i', 'o', 'u':
		return `an `
	}
	return `a `
}

// ArticleFor is ArticlePrefix for the item template itemId: "" when the
// template is marked proper_name (its name opens with one person's
// possessive, "Edvar's Map-Fragment"), otherwise ArticlePrefix(name). Every
// line that puts an article before an item's name calls this one, with the
// id of the item the name belongs to, so a flagged item reads the same in
// every line (#799). An id with no template gets the plain rule.
func ArticleFor(itemId int, name string) string {
	if spec := GetItemSpec(itemId); spec != nil && spec.ProperName {
		return ``
	}
	return ArticlePrefix(name)
}

// IsProperName reports whether name, as a line shows it, is the name of a
// proper_name item ("Edvar's Map-Fragment"). It reads the snapshot built
// whenever the item specs change, so the messaging normalizer can ask by
// name alone, where it has no item id. Colour tags, a quest star and
// trailing space are ignored, and case is not significant.
func IsProperName(name string) bool {
	snap := authored.Load()
	if snap == nil {
		return false
	}
	_, rest := nameLead(name)
	return snap.proper[normalizeItemName(nameTag.ReplaceAllString(rest, ``))]
}

// MidSentenceName returns name as it reads after ArticlePrefix: a name that
// opens with its own article ("A Sheaf of Gleaned Grain") has that article
// lowercased, so the line reads "You find a Sheaf of Gleaned Grain." rather
// than "You find A Sheaf..." (2026-10-17 newbie-duo playtest, #620). Only
// the article words ArticlePrefix recognises change; every other capital may
// be part of a proper name and stays. Callers pair it with ArticlePrefix:
// `"You find %s%s", ArticlePrefix(n), MidSentenceName(n)`. The article is
// looked for after any colour tags and quest star the name opens with
// (nameLead), which stay in front: "★An Old Key" reads "★an Old Key".
func MidSentenceName(name string) string {
	lead, body := nameLead(name)
	if first, rest, ok := leadingArticle(body); ok {
		return lead + strings.ToLower(first) + ` ` + rest
	}
	return name
}

// nameTag matches one colour tag, opening or closing.
var nameTag = regexp.MustCompile(`</?ansi[^>]*>`)

// nameLeadRE matches what a name shows before its first word: colour tags
// and the star a quest item's DisplayName opens with.
var nameLeadRE = regexp.MustCompile(`^(?:</?ansi[^>]*>|★)*`)

// nameLead splits name into what comes before its first word (colour tags,
// the quest star) and the rest.
func nameLead(name string) (lead, rest string) {
	// The pattern is anchored and opens with '<' or the star, so a name that
	// opens with neither has no lead; skip the regexp (VisibleHere names each
	// corpse here on every deck build, guard 9).
	if !strings.HasPrefix(name, `<`) && !strings.HasPrefix(name, `★`) {
		return ``, name
	}
	n := len(nameLeadRE.FindString(name))
	return name[:n], name[n:]
}

// NameWithoutArticle returns name with its own leading article dropped, for a
// compound noun that brings its own article or count: a corpse reads "the
// Culvert Slime corpse" and "4 Culvert Slime corpses", never "the A Culvert
// Slime corpse" (#572). The article words are MidSentenceName's.
func NameWithoutArticle(name string) string {
	lead, body := nameLead(name)
	if _, rest, ok := leadingArticle(body); ok {
		return lead + rest
	}
	return name
}

// leadingArticle splits off the article a name opens with, if any. A name
// that is nothing but the word ("A", "The") has no article to split.
func leadingArticle(name string) (first, rest string, ok bool) {
	first, rest, ok = strings.Cut(name, ` `)
	if !ok || strings.TrimSpace(rest) == `` {
		return ``, ``, false
	}
	switch strings.ToLower(first) {
	case `a`, `an`, `the`, `some`:
		return first, rest, true
	}
	return ``, ``, false
}
