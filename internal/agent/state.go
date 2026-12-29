package agent

import (
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

type pendingUsageRecord struct {
	message *message.TokenUsageMessage
}

type State struct {
	CurrentMessage []message.Message
	PendingMessage []message.Message
	ToolCalls      []message.ToolCallMessage
	UsageRecords   []pendingUsageRecord
	loopCount      int

	AppendHook func(msg message.Message)
}

func (s *State) AppendMessages(inputs []message.Message) {
	s.PendingMessage = append(s.PendingMessage, inputs...)
	if s.AppendHook != nil {
		for _, input := range inputs {
			s.AppendHook(input)
		}
	}
}

func (s *State) Capture() []message.Message {
	list := make([]message.Message, 0,
		len(s.PendingMessage)+len(s.CurrentMessage),
	)

	list = append(list, s.CurrentMessage...)
	list = append(list, s.PendingMessage...)

	return list
}

func (s *State) CaptureUsage() []*message.TokenUsageMessage {
	records := make([]*message.TokenUsageMessage, len(s.UsageRecords))
	for i, record := range s.UsageRecords {
		records[i] = record.message
	}

	return records
}

func (s *State) PrepareNextTurn() {
	s.CurrentMessage = append(s.CurrentMessage, s.PendingMessage...)
	s.PendingMessage = make([]message.Message, 0)
	s.ToolCalls = make([]message.ToolCallMessage, 0)
}

func NewState() *State {
	return &State{
		CurrentMessage: make([]message.Message, 0),
		PendingMessage: make([]message.Message, 0),
		ToolCalls:      make([]message.ToolCallMessage, 0),
		loopCount:      0,
	}
}
