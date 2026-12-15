package message

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// FoldSearchText strips diacritics so accented and unaccented queries match
// the same index entries. SQLite's unicode61 remove_diacritics does not
// cover Vietnamese stacked tone marks, so folding happens here instead.
func FoldSearchText(s string) string {
	transformer := transform.Chain(
		norm.NFD,
		runes.Remove(runes.In(unicode.Mn)),
		norm.NFC,
	)
	folded, _, err := transform.String(transformer, s)
	if err != nil {
		return s
	}

	folded = strings.ReplaceAll(folded, "đ", "d")
	folded = strings.ReplaceAll(folded, "Đ", "D")
	return folded
}

// SearchableText returns the plain text indexed for full-text recall.
// Only messages carrying conversation content are searchable; reasoning,
// promotion and notice messages are excluded.
func SearchableText(msg Message) (string, bool) {
	switch t := msg.(type) {
	case *TextMessage:
		return t.Content, t.Content != ""
	case *ToolCallMessage:
		return t.Name + " " + t.RawArguments, true
	case *ToolCallResultMessage:
		return t.Result, t.Result != ""
	case *CronJobTriggerMessage:
		return t.Prompt, t.Prompt != ""
	}

	return "", false
}
