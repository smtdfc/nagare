package agent

import (
	"context"
	"sync"

	messageutils "github.com/nagare-agent/nagare/v2/internal/messageutils"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider/adapters"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
)

// toolRecordingAdapter captures the tools each Invoke call receives, replying
// with one scripted text turn.
type toolRecordingAdapter struct {
	mu        sync.Mutex
	turns     [][]message.Message
	seenTools [][]base.ITool[any, any]
}

func (f *toolRecordingAdapter) GetModels(context.Context) ([]string, error) {
	return nil, nil
}

func (f *toolRecordingAdapter) Invoke(ctx context.Context, _ []message.Message, config *adapters.InvokeConfig) (messageutils.MessageChannel, error) {
	f.mu.Lock()
	var reply []message.Message
	if len(f.turns) > 0 {
		reply = f.turns[0]
		f.turns = f.turns[1:]
	}
	f.seenTools = append(f.seenTools, config.Tools)
	f.mu.Unlock()

	channel := make(messageutils.MessageChannel)
	go func() {
		defer close(channel)
		for _, msg := range reply {
			select {
			case channel <- msg:
			case <-ctx.Done():
				return
			}
		}
	}()

	return channel, nil
}

type stubTool struct {
	name          string
	description   string
	argSchema     string
	executeResult string
	executeError  error
}

func (s *stubTool) GetName() string                    { return s.name }
func (s *stubTool) GetDescription() string             { return s.description }
func (s *stubTool) GetArgSchema() string               { return s.argSchema }
func (s *stubTool) GetCategories() []base.ToolCategory { return nil }
func (s *stubTool) Execute(context.Context, string) (string, error) {
	if s.executeResult == "" {
		s.executeResult = "{}"
	}
	return s.executeResult, s.executeError
}

// fakeAdapter replies with one scripted turn per Invoke call and records the
// inputs it received. When the script is exhausted it replies with an empty
// stream.
type fakeAdapter struct {
	mu    sync.Mutex
	turns [][]message.Message
	calls [][]message.Message
	err   error
}

func (f *fakeAdapter) GetModels(context.Context) ([]string, error) {
	return nil, nil
}

func (f *fakeAdapter) Invoke(ctx context.Context, inputs []message.Message, _ *adapters.InvokeConfig) (messageutils.MessageChannel, error) {
	f.mu.Lock()
	if f.err != nil {
		err := f.err
		f.mu.Unlock()
		return nil, err
	}
	var reply []message.Message
	if len(f.turns) > 0 {
		reply = f.turns[0]
		f.turns = f.turns[1:]
	}
	f.calls = append(f.calls, append([]message.Message(nil), inputs...))
	f.mu.Unlock()

	channel := make(messageutils.MessageChannel)
	go func() {
		defer close(channel)
		for _, msg := range reply {
			select {
			case channel <- msg:
			case <-ctx.Done():
				return
			}
		}
	}()

	return channel, nil
}

func (f *fakeAdapter) CallInputs() [][]message.Message {
	f.mu.Lock()
	defer f.mu.Unlock()

	calls := make([][]message.Message, len(f.calls))
	copy(calls, f.calls)
	return calls
}
