package agent

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/nagare-agent/nagare/v2/internal/execution"
	messageutils "github.com/nagare-agent/nagare/v2/internal/messageutils"
	"github.com/nagare-agent/nagare/v2/internal/modelprovider/adapters"
	"github.com/nagare-agent/nagare/v2/internal/tool"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/internal/tool/builtins"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testingAdapter struct {
	testTypes []string
}

func (t testingAdapter) GetModels(context.Context) ([]string, error) {
	return nil, nil
}

func (t testingAdapter) Invoke(_ context.Context, _ []message.Message, _ *adapters.InvokeConfig) (messageutils.MessageChannel, error) {
	channel := make(messageutils.MessageChannel)

	go func() {
		defer close(channel)
		if slices.Contains(t.testTypes, "text") {
			for i := range 3 {
				channel <- message.NewTextMessage(fmt.Sprintf("hello world %d", i), message.Agent)
			}
		}

		if slices.Contains(t.testTypes, "tool") {
			channel <- message.NewToolCallMessage("1234", "abc", "{}")
		}
	}()

	return channel, nil
}

func TestExecutor_WithAdapter(t *testing.T) {
	var ctx = execution.NewContext(context.Background())
	e := NewExecutor(ctx, logger.NewLogger())
	assert.Nil(t, e.adapter)
	e.WithAdapter(&testingAdapter{})
	assert.NotNil(t, e.adapter)
}

func TestExecutor_WithState(t *testing.T) {
	var ctx = execution.NewContext(context.Background())
	e := NewExecutor(ctx, logger.NewLogger())
	state := NewState()
	assert.Nil(t, e.state)
	e.WithState(state)
	assert.NotNil(t, e.state)
}

func TestExecutor_WithChannel(t *testing.T) {
	var ctx = execution.NewContext(context.Background())
	channel := make(messageutils.MessageChannel)
	e := NewExecutor(ctx, logger.NewLogger())
	assert.Nil(t, e.outputChan)
	e.WithChannel(channel)
	assert.NotNil(t, e.outputChan)
}

func TestExecutor_WithConfig(t *testing.T) {
	var ctx = execution.NewContext(context.Background())
	config := &InvokeConfig{}
	e := NewExecutor(ctx, logger.NewLogger())
	assert.Nil(t, e.config)
	e.WithConfig(config)
	assert.NotNil(t, e.config)
}

func TestExecutor_Start_Stream(t *testing.T) {
	var ctx = execution.NewContext(context.Background())
	state := NewState()
	adapter := &testingAdapter{
		testTypes: []string{"text"},
	}
	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(ctx, logger.NewLogger())
	e.WithAdapter(adapter)
	e.WithState(state)
	e.WithConfig(&InvokeConfig{})
	e.WithChannel(outputChan)
	go e.Start()
	messages := make([]message.Message, 0)
	for msg := range outputChan {
		messages = append(messages, msg)
	}

	fmt.Println(messages)
	assert.Len(t, messages, 5)
	assert.Equal(t, message.Text, messages[1].GetType())
	assert.Equal(t, message.Text, messages[3].GetType())
	assert.Equal(t, message.AgentEnded, messages[4].GetType())
	fmt.Println("Capture: ", state.Capture())
	assert.Len(t, state.Capture(), 1)
}

func TestExecutor_Start_PersistsAggregatedReasoning(t *testing.T) {
	state := NewState()
	adapter := &fakeAdapter{
		turns: [][]message.Message{
			{
				message.NewReasoningMessage("Let me "),
				message.NewReasoningMessage("think."),
				message.NewTextMessage("42", message.Agent),
			},
		},
	}
	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(execution.NewContext(context.Background()), logger.NewLogger()).
		WithAdapter(adapter).
		WithState(state).
		WithConfig(&InvokeConfig{Model: "test-model"}).
		WithChannel(outputChan)

	go e.Start()
	messages := make([]message.Message, 0)
	for msg := range outputChan {
		messages = append(messages, msg)
	}

	require.Len(t, messages, 5)
	assert.Equal(t, message.Reasoning, messages[1].GetType())
	assert.Equal(t, "Let me ", messages[1].(*message.ReasoningMessage).Content)
	assert.Equal(t, "think.", messages[2].(*message.ReasoningMessage).Content)

	captured := state.Capture()
	require.Len(t, captured, 2)
	assert.Equal(t, message.Reasoning, captured[0].GetType())
	assert.Equal(t, "Let me think.", captured[0].(*message.ReasoningMessage).Content)
	assert.Equal(t, "42", captured[1].(*message.TextMessage).Content)
}

func TestNewExecutor(t *testing.T) {
	var ctx = execution.NewContext(context.Background())
	e := NewExecutor(ctx, logger.NewLogger())
	assert.NotNil(t, e)
	assert.NotNil(t, e.ctx)
	assert.NotNil(t, e.logger)
}

func TestNewExecutor_DefaultLogger(t *testing.T) {
	e := NewExecutor(execution.NewContext(context.Background()), nil)
	assert.NotNil(t, e.logger)
}

func TestExecutor_Start_ContinuesAfterToolCall(t *testing.T) {
	state := NewState()
	adapter := &fakeAdapter{
		turns: [][]message.Message{
			{
				message.NewTextMessage("thinking", message.Agent),
				message.NewToolCallMessage("call-1", "lookup", "{}"),
			},
			{message.NewTextMessage("final", message.Agent)},
		},
	}
	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(execution.NewContext(context.Background()), logger.NewLogger()).
		WithAdapter(adapter).
		WithState(state).
		WithConfig(&InvokeConfig{Model: "test-model"}).
		WithChannel(outputChan)

	go e.Start()
	for range outputChan {
	}

	calls := adapter.CallInputs()
	require.Len(t, calls, 2, "a tool call must trigger a second model turn")
	assert.Empty(t, calls[0])
	require.Len(t, calls[1], 2)
	assert.Equal(t, message.Text, calls[1][0].GetType())
	assert.Equal(t, message.ToolCall, calls[1][1].GetType())
	assert.Len(t, state.Capture(), 3)
}

func TestExecutor_Start_ExecutesToolCall(t *testing.T) {
	toolMgr := tool.NewToolManager()
	toolMgr.GetRegistry().Register(
		&stubTool{
			name:          "lookup",
			executeResult: `{"answer":"42"}`,
		},
		false,
	)

	state := NewState()
	adapter := &fakeAdapter{
		turns: [][]message.Message{
			{
				message.NewTextMessage("thinking", message.Agent),
				message.NewToolCallMessage("call-1", "lookup", `{"q":"x"}`),
			},
			{message.NewTextMessage("final", message.Agent)},
		},
	}
	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(execution.NewContext(context.Background()).WithToolManager(toolMgr), logger.NewLogger()).
		WithAdapter(adapter).
		WithState(state).
		WithConfig(&InvokeConfig{Model: "test-model"}).
		WithChannel(outputChan)

	go e.Start()
	for range outputChan {
	}

	calls := adapter.CallInputs()
	require.Len(t, calls, 2, "a tool call must trigger a second model turn")
	// The second turn must carry the recorded tool call plus its result.
	require.Len(t, calls[1], 3)
	assert.Equal(t, message.Text, calls[1][0].GetType())
	assert.Equal(t, message.ToolCall, calls[1][1].GetType())
	result, ok := calls[1][2].(*message.ToolCallResultMessage)
	require.True(t, ok, "tool result must be recorded before the next turn")
	assert.Equal(t, "call-1", result.CallID)
	assert.Equal(t, "lookup", result.Name)
	assert.Equal(t, `{"answer":"42"}`, result.Result)
	assert.False(t, result.IsError)
}

func TestExecutor_Start_ExecutesUnknownToolCall(t *testing.T) {
	state := NewState()
	adapter := &fakeAdapter{
		turns: [][]message.Message{
			{
				message.NewToolCallMessage("call-1", "missing-tool", "{}"),
			},
			{message.NewTextMessage("final", message.Agent)},
		},
	}
	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(execution.NewContext(context.Background()).WithToolManager(tool.NewToolManager()), logger.NewLogger()).
		WithAdapter(adapter).
		WithState(state).
		WithConfig(&InvokeConfig{Model: "test-model"}).
		WithChannel(outputChan)

	go e.Start()
	for range outputChan {
	}

	calls := adapter.CallInputs()
	require.Len(t, calls, 2)
	require.Len(t, calls[1], 2)
	result, ok := calls[1][1].(*message.ToolCallResultMessage)
	require.True(t, ok, "an unresolvable tool call must still yield a result message")
	assert.True(t, result.IsError)
	assert.NotEmpty(t, result.Result)
}

func TestExecutor_PassesToolsToAdapter(t *testing.T) {
	state := NewState()
	adapter := &toolRecordingAdapter{
		turns: [][]message.Message{{message.NewTextMessage("final", message.Agent)}},
	}
	toolMgr := tool.NewToolManager()
	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(execution.NewContext(context.Background()).WithToolManager(toolMgr), logger.NewLogger()).
		WithAdapter(adapter).
		WithState(state).
		WithConfig(&InvokeConfig{Model: "test-model"}).
		WithChannel(outputChan)

	go e.Start()
	for range outputChan {
	}

	require.Len(t, adapter.seenTools, 1)
	assert.NotNil(t, adapter.seenTools[0])
}

func TestExecutor_Start_PrependsSystemPrompt(t *testing.T) {
	state := NewState()
	adapter := &fakeAdapter{
		turns: [][]message.Message{{message.NewTextMessage("final", message.Agent)}},
	}
	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(execution.NewContext(context.Background()), logger.NewLogger()).
		WithAdapter(adapter).
		WithState(state).
		WithConfig(&InvokeConfig{Model: "test-model", SystemPrompt: "you are nagare"}).
		WithChannel(outputChan)

	go e.Start()
	for range outputChan {
	}

	calls := adapter.CallInputs()
	require.Len(t, calls, 1)
	require.NotEmpty(t, calls[0])
	system, ok := calls[0][0].(*message.TextMessage)
	require.True(t, ok, "first input must be the system prompt")
	assert.Equal(t, message.System, system.Role)
	assert.Equal(t, "you are nagare", system.Content)
}

func TestExecutor_Start_PromotesSearchedTools(t *testing.T) {
	toolMgr := tool.NewToolManager()
	toolMgr.GetRegistry().Register(
		&stubTool{
			name:          builtins.FindToolsName,
			executeResult: `{"tools":[{"name":"stat_file","description":"","categories":[]}]}`,
		},
		false,
	)

	state := NewState()
	adapter := &toolRecordingAdapter{
		turns: [][]message.Message{
			{message.NewToolCallMessage("call-1", builtins.FindToolsName, `{"categories":["filesystem"]}`)},
			{message.NewTextMessage("final", message.Agent)},
		},
	}
	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(execution.NewContext(context.Background()).WithToolManager(toolMgr), logger.NewLogger()).
		WithAdapter(adapter).
		WithState(state).
		WithConfig(&InvokeConfig{Model: "test-model", EnableToolPromotion: true}).
		WithChannel(outputChan)

	go e.Start()
	emitted := make([]message.Message, 0)
	for msg := range outputChan {
		emitted = append(emitted, msg)
	}

	toolNames := func(list []base.ITool[any, any]) []string {
		names := make([]string, 0, len(list))
		for _, item := range list {
			names = append(names, item.GetName())
		}
		return names
	}

	require.Len(t, adapter.seenTools, 2)
	assert.Contains(t, toolNames(adapter.seenTools[0]), builtins.FindToolsName)
	assert.NotContains(t, toolNames(adapter.seenTools[0]), "stat_file")
	assert.Contains(t, toolNames(adapter.seenTools[1]), "stat_file")

	var promoted *message.ToolPromoteMessage
	for _, msg := range emitted {
		if promote, ok := msg.(*message.ToolPromoteMessage); ok {
			promoted = promote
		}
	}
	require.NotNil(t, promoted, "search_tool must emit a promotion message")
	assert.Equal(t, []string{"stat_file"}, promoted.Tools)
}

func TestExecutor_Start_DoesNotPromoteWhenDisabled(t *testing.T) {
	toolMgr := tool.NewToolManager()
	toolMgr.GetRegistry().Register(
		&stubTool{
			name:          builtins.FindToolsName,
			executeResult: `{"tools":[{"name":"stat_file","description":"","categories":[],"input_schema":{"type":"object"}}]}`,
		},
		false,
	)

	state := NewState()
	adapter := &toolRecordingAdapter{
		turns: [][]message.Message{
			{message.NewToolCallMessage("call-1", builtins.FindToolsName, `{"categories":["tool:fs-read"]}`)},
			{message.NewTextMessage("final", message.Agent)},
		},
	}
	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(execution.NewContext(context.Background()).WithToolManager(toolMgr), logger.NewLogger()).
		WithAdapter(adapter).
		WithState(state).
		WithConfig(&InvokeConfig{Model: "test-model"}).
		WithChannel(outputChan)

	go e.Start()
	emitted := make([]message.Message, 0)
	for msg := range outputChan {
		emitted = append(emitted, msg)
	}

	toolNames := func(list []base.ITool[any, any]) []string {
		names := make([]string, 0, len(list))
		for _, item := range list {
			names = append(names, item.GetName())
		}
		return names
	}

	require.Len(t, adapter.seenTools, 2)
	assert.NotContains(t, toolNames(adapter.seenTools[0]), "stat_file")
	assert.NotContains(t, toolNames(adapter.seenTools[1]), "stat_file")

	for _, msg := range emitted {
		_, isPromote := msg.(*message.ToolPromoteMessage)
		assert.False(t, isPromote, "search_tool must not emit ToolPromoteMessage when promotion is disabled")
	}
}

func TestExecutor_Start_AdapterError(t *testing.T) {
	state := NewState()
	adapter := &fakeAdapter{err: errors.New("boom")}
	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(execution.NewContext(context.Background()), logger.NewLogger()).
		WithAdapter(adapter).
		WithState(state).
		WithConfig(&InvokeConfig{Model: "test-model"}).
		WithChannel(outputChan)

	go e.Start()

	messages := make([]message.Message, 0)
	for msg := range outputChan {
		messages = append(messages, msg)
	}

	require.Len(t, messages, 2)
	assert.Equal(t, message.AgentStarted, messages[0].GetType())
	ended, ok := messages[1].(*message.AgentEndedMessage)
	require.True(t, ok)
	assert.False(t, ended.IsSuccess)
	assert.Equal(t, "boom", ended.Error)
	assert.Empty(t, state.Capture())
}

func TestExecutor_AccumulatesUsageAcrossTurns(t *testing.T) {
	ctx := execution.NewContext(context.Background()).WithSession("session-1", "invoke-1")
	state := NewState()
	adapter := &fakeAdapter{turns: [][]message.Message{
		{
			message.NewTokenUsageMessage(message.TokenUsageData{Model: "m", Status: message.TokenUsageStatusCompleted, TotalTokens: 10}),
			message.NewToolCallMessage("call-1", "lookup", "{}"),
		},
		{
			message.NewTokenUsageMessage(message.TokenUsageData{Model: "m", Status: message.TokenUsageStatusCompleted, TotalTokens: 20}),
			message.NewTextMessage("done", message.Agent),
		},
	}}

	outputChan := make(messageutils.MessageChannel)
	e := NewExecutor(ctx, logger.NewLogger())
	e.WithAdapter(adapter)
	e.WithState(state)
	e.WithConfig(&InvokeConfig{})
	e.WithChannel(outputChan)
	go e.Start()
	for range outputChan {
	}

	records := state.CaptureUsage()
	require.Len(t, records, 2)
	assert.Equal(t, int64(10), records[0].Usage.TotalTokens)
	assert.Equal(t, int64(20), records[1].Usage.TotalTokens)
	for _, record := range records {
		assert.Equal(t, "invoke-1", record.InvokeID)
		assert.Equal(t, "session-1", record.SessionID)
	}

	for _, msg := range state.Capture() {
		_, isUsage := msg.(*message.TokenUsageMessage)
		assert.False(t, isUsage, "usage must not enter conversation history")
	}

	calls := adapter.CallInputs()
	require.Len(t, calls, 2)
	for _, msg := range calls[1] {
		_, isUsage := msg.(*message.TokenUsageMessage)
		assert.False(t, isUsage, "usage must not be sent back to the model")
	}
}
