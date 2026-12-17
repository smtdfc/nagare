package message

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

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

func SearchableText(msg Message) (string, bool) {
	switch t := msg.(type) {
	case *TextMessage:
		return t.Content, t.Content != ""
	case *FileMessage:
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
