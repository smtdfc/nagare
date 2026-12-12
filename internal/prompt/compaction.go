package prompt

import (
	"fmt"
	"strings"

	"github.com/smtdfc/nagare/pkgs/message"
)

const (
	maxTranscriptTextRunes = 2000
	maxTranscriptToolRunes = 500
)

var CompactionPromptTemplate = MustNewPromptTemplate("compaction", compactionPromptContent)

func BuildCompactionPrompt(transcript string) (string, error) {
	return CompactionPromptTemplate.Build(struct {
		Transcript string
	}{
		Transcript: transcript,
	})
}

const compactionPromptContent = `Summarize the conversation below so the assistant can continue seamlessly after compaction. Preserve goals, facts, decisions, file paths, commands, tool outcomes, open tasks, and user preferences. Be concise but complete, and do not add information that is not in the conversation.

{{.Transcript}}`

func truncateRunes(s string, limit int) string {
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}

	return string(runes[:limit]) + "..."
}

func RenderTranscript(messages []message.Message) string {
	var builder strings.Builder
	for _, msg := range messages {
		var line string
		switch v := msg.(type) {
		case *message.TextMessage:
			line = fmt.Sprintf("%s: %s", v.Role, truncateRunes(v.Content, maxTranscriptTextRunes))
		case *message.ToolCallMessage:
			line = fmt.Sprintf("tool call: %s(%s)", v.Name, truncateRunes(v.RawArguments, maxTranscriptToolRunes))
		case *message.ToolCallResultMessage:
			line = fmt.Sprintf("tool result %s: %s", v.Name, truncateRunes(v.Result, maxTranscriptTextRunes))
		case *message.CronJobTriggerMessage:
			line = fmt.Sprintf("cron job: %s", truncateRunes(v.Prompt, maxTranscriptToolRunes))
		default:
			continue
		}
		builder.WriteString(line)
		builder.WriteString("\n\n")
	}

	return strings.TrimSpace(builder.String())
}
