package prompt

var CompactionPromptTemplate = MustNewPromptTemplate("compaction", compactionPromptContent)

func BuildCompactionPrompt() (string, error) {
	return CompactionPromptTemplate.Build(nil)
}

const compactionPromptContent = `Summarize the conversation below so the assistant can continue seamlessly after compaction. Preserve goals, facts, decisions, file paths, commands, tool outcomes, open tasks, and user preferences. Be concise but complete, and do not add information that is not in the conversation.`
