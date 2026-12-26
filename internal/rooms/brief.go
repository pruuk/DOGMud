package rooms

import (
	"strings"
	"unicode"
)

// briefAbbreviations are common title/reference abbreviations whose trailing
// period must not end a brief room sentence (#777).
var briefAbbreviations = map[string]bool{
	`mr`:   true,
	`mrs`:  true,
	`ms`:   true,
	`dr`:   true,
	`st`:   true,
	`capt`: true,
	`sgt`:  true,
	`lt`:   true,
	`prof`: true,
	`etc`:  true,
}

// FirstSentence extracts the first sentence from the first non-empty paragraph
// of text for brief room descriptions (#777). It skips inline <ansi ...> and
// </ansi> tags when scanning for boundaries, avoids splitting on ellipses or
// common abbreviations, uses read-only lookahead across closing </ansi> tags,
// and closes any unclosed <ansi> tags on both the sentence-cut and fallback
// paths so output is always ANSI-balanced.
func FirstSentence(text string) string {
	para := firstNonEmptyParagraph(text)
	if para == `` {
		return ``
	}
	openAnsi := 0
	for i := 0; i < len(para); {
		if tagEnd, delta, ok := scanAnsiTag(para, i); ok {
			openAnsi = max(openAnsi+delta, 0)
			i = tagEnd
			continue
		}
		ch := para[i]
		if ch == '.' || ch == '!' || ch == '?' {
			// Skip ellipses ("..." / "..") so dramatic pauses do not truncate early.
			if ch == '.' && i+1 < len(para) && para[i+1] == '.' {
				for i < len(para) && para[i] == '.' {
					i++
				}
				continue
			}
			// Skip known abbreviations ("Mr.", "St.", etc.).
			if ch == '.' && isPrecededByAbbreviation(para, i) {
				i++
				continue
			}
			// Include optional closing quotes/brackets immediately after punctuation.
			cut := i + 1
			for cut < len(para) && (para[cut] == '"' || para[cut] == '\'' || para[cut] == ')' || para[cut] == ']') {
				cut++
			}
			if endIdx, closedTags, ok := lookaheadSentenceEnd(para, cut); ok {
				remaining := max(openAnsi-closedTags, 0)
				return strings.TrimSpace(para[:endIdx]) + strings.Repeat(`</ansi>`, remaining)
			}
			i = cut
			continue
		}
		i++
	}
	return strings.TrimSpace(para) + strings.Repeat(`</ansi>`, openAnsi)
}

// firstNonEmptyParagraph returns the first non-whitespace line/paragraph of s.
func firstNonEmptyParagraph(s string) string {
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != `` {
			return trimmed
		}
	}
	return ``
}

// scanAnsiTag checks whether s[i:] begins with an <ansi ...> opening tag or a
// </ansi> closing tag. It returns the byte index immediately after '>', the
// nesting delta (+1 for open, -1 for close), and ok=true on match.
func scanAnsiTag(s string, i int) (end int, delta int, ok bool) {
	if i >= len(s) || s[i] != '<' {
		return 0, 0, false
	}
	rest := s[i:]
	if len(rest) >= 7 && strings.EqualFold(rest[:7], `</ansi>`) {
		return i + 7, -1, true
	}
	if len(rest) >= 5 && strings.EqualFold(rest[:5], `<ansi`) && (len(rest) == 5 || rest[5] == ' ' || rest[5] == '>') {
		if gt := strings.IndexByte(rest, '>'); gt >= 0 {
			return i + gt + 1, 1, true
		}
	}
	return 0, 0, false
}

// lookaheadSentenceEnd inspects s[cut:] without mutating caller state: it
// advances past any immediately following </ansi> closing tags and checks
// whether the sentence ends at EOS or whitespace. When true, endIdx includes
// those closing tags and closedTags counts how many were consumed.
func lookaheadSentenceEnd(s string, cut int) (endIdx int, closedTags int, ok bool) {
	j := cut
	for j < len(s) {
		if tagEnd, delta, isTag := scanAnsiTag(s, j); isTag && delta == -1 {
			j = tagEnd
			closedTags++
			continue
		}
		if s[j] == '"' || s[j] == '\'' || s[j] == ')' || s[j] == ']' {
			j++
			continue
		}
		break
	}
	if j >= len(s) || unicode.IsSpace(rune(s[j])) {
		return j, closedTags, true
	}
	return 0, 0, false
}

// isPrecededByAbbreviation reports whether the period at s[dotIdx] immediately
// follows a known abbreviation word in briefAbbreviations.
func isPrecededByAbbreviation(s string, dotIdx int) bool {
	start := dotIdx
	for start > 0 && ((s[start-1] >= 'a' && s[start-1] <= 'z') || (s[start-1] >= 'A' && s[start-1] <= 'Z')) {
		start--
	}
	if start == dotIdx {
		return false
	}
	// Ensure the token is preceded by start-of-string, whitespace, or punctuation (not mid-word).
	if start > 0 {
		prev := s[start-1]
		if (prev >= 'a' && prev <= 'z') || (prev >= 'A' && prev <= 'Z') || (prev >= '0' && prev <= '9') {
			return false
		}
	}
	return briefAbbreviations[strings.ToLower(s[start:dotIdx])]
}
