package adapters

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/openai/openai-go/v3/responses"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database"
	"github.com/nagare-agent/nagare/v2/internal/datastore/database/repositories"
	"github.com/nagare-agent/nagare/v2/internal/datastore/filesystem"
	"github.com/nagare-agent/nagare/v2/internal/domains"
	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	"github.com/nagare-agent/nagare/v2/internal/execution"
	messageutils "github.com/nagare-agent/nagare/v2/internal/messageutils"
	"github.com/nagare-agent/nagare/v2/internal/resource"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubTool struct {
	name        string
	description string
	argSchema   string
}

func (s *stubTool) GetName() string                    { return s.name }
func (s *stubTool) GetDescription() string             { return s.description }
func (s *stubTool) GetArgSchema() string               { return s.argSchema }
func (s *stubTool) GetCategories() []base.ToolCategory { return nil }
func (s *stubTool) Execute(context.Context, string) (string, error) {
	return "{}", nil
}

func TestNewOpenAIAdapter(t *testing.T) {
	logger := logger.NewLogger()
	adp := NewOpenAIAdapter("", "", logger)
	assert.NotNil(t, adp)
	assert.NotNil(t, adp.client)
	assert.NotNil(t, adp.logger)
	assert.Equal(t, logger, adp.logger)
}

func TestOpenAIAdapter_toProviderMessage(t *testing.T) {
	adp := NewOpenAIAdapter("", "", logger.NewLogger())

	t.Run("user text becomes input message", func(t *testing.T) {
		out, err := adp.toProviderMessage(context.Background(), message.NewTextMessage("Hello", message.User))
		require.NoError(t, err)
		require.NotNil(t, out.OfInputMessage)
		assert.Equal(t, "user", out.OfInputMessage.Role)
		require.Len(t, out.OfInputMessage.Content, 1)
		assert.Equal(t, "Hello", out.OfInputMessage.Content[0].OfInputText.Text)
	})

	t.Run("system text becomes input message", func(t *testing.T) {
		out, err := adp.toProviderMessage(context.Background(), message.NewTextMessage("Rules", message.System))
		require.NoError(t, err)
		require.NotNil(t, out.OfInputMessage)
		assert.Equal(t, "system", out.OfInputMessage.Role)
	})

	t.Run("agent text becomes output message", func(t *testing.T) {
		out, err := adp.toProviderMessage(context.Background(), message.NewTextMessage("Answer", message.Agent))
		require.NoError(t, err)
		require.NotNil(t, out.OfOutputMessage)
		require.Len(t, out.OfOutputMessage.Content, 1)
		assert.Equal(t, "Answer", out.OfOutputMessage.Content[0].OfOutputText.Text)
	})

	t.Run("tool call becomes function call", func(t *testing.T) {
		out, err := adp.toProviderMessage(context.Background(), message.NewToolCallMessage("call-1", "lookup", `{"q":"x"}`))
		require.NoError(t, err)
		require.NotNil(t, out.OfFunctionCall)
		assert.Equal(t, "call-1", out.OfFunctionCall.CallID)
		assert.Equal(t, "lookup", out.OfFunctionCall.Name)
		assert.Equal(t, `{"q":"x"}`, out.OfFunctionCall.Arguments)
	})

	t.Run("cronjob trigger becomes user input message", func(t *testing.T) {
		out, err := adp.toProviderMessage(context.Background(), message.NewCronJobTriggerMessage("run the report"))
		require.NoError(t, err)
		require.NotNil(t, out.OfInputMessage)
		assert.Equal(t, "user", out.OfInputMessage.Role)
		require.Len(t, out.OfInputMessage.Content, 1)
		assert.Equal(t, "run the report", out.OfInputMessage.Content[0].OfInputText.Text)
	})

	t.Run("client-only messages stay out of provider input", func(t *testing.T) {
		assert.False(t, isModelInput(message.NewCronJobCreatedMessage("Ping", "* * * * *", nil)))
		assert.False(t, isModelInput(message.NewToolPromoteMessage(nil)))
		assert.False(t, isModelInput(message.NewReasoningMessage("thinking")))
		assert.True(t, isModelInput(message.NewTextMessage("Hello", message.User)))
	})

	t.Run("unsupported message becomes empty item", func(t *testing.T) {
		out, err := adp.toProviderMessage(context.Background(), message.NewAgentStartedMessage())
		require.NoError(t, err)
		assert.Equal(t, responses.ResponseInputItemUnionParam{}, out)
	})

	t.Run("tool result becomes function call output", func(t *testing.T) {
		out, err := adp.toProviderMessage(context.Background(), message.NewToolCallResultMessage("call-1", "lookup", `{"answer":"42"}`, false))
		require.NoError(t, err)
		require.NotNil(t, out.OfFunctionCallOutput, "tool call result must map to a function_call_output item")
		assert.Equal(t, "call-1", out.OfFunctionCallOutput.CallID.Value)
		assert.Equal(t, `{"answer":"42"}`, out.OfFunctionCallOutput.Output.OfString.Value)
	})
}

func TestOpenAIAdapter_Invoke_StreamsEvents(t *testing.T) {
	events := []string{
		`{"type":"response.output_text.delta","delta":"Hel"}`,
		`{"type":"response.output_text.delta","delta":"lo"}`,
		`{"type":"response.output_text.delta","delta":""}`,
		`{"type":"response.reasoning_text.delta","delta":"thinking"}`,
		`{"type":"response.output_item.done","item":{"type":"function_call","call_id":"call-1","name":"lookup","arguments":"{}"}}`,
	}
	server := newSSEServer(t, http.StatusOK, events)
	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())

	channel, err := adp.Invoke(
		context.Background(),
		[]message.Message{message.NewTextMessage("question", message.User)},
		&InvokeConfig{Model: "test-model"},
	)
	require.NoError(t, err)
	require.NotNil(t, channel)

	got := make([]message.Message, 0)
	for msg := range channel {
		got = append(got, msg)
	}

	require.Len(t, got, 4)
	assert.Equal(t, message.Text, got[0].GetType())
	assert.Equal(t, "Hel", got[0].(*message.TextMessage).Content)
	assert.Equal(t, message.Text, got[1].GetType())
	assert.Equal(t, "lo", got[1].(*message.TextMessage).Content)
	assert.Equal(t, message.Reasoning, got[2].GetType())
	assert.Equal(t, "thinking", got[2].(*message.ReasoningMessage).Content)
	assert.Equal(t, message.ToolCall, got[3].GetType())
	toolCall := got[3].(*message.ToolCallMessage)
	assert.Equal(t, "call-1", toolCall.CallID)
	assert.Equal(t, "lookup", toolCall.Name)
	assert.Equal(t, "{}", toolCall.RawArguments)
}

func TestOpenAIAdapter_Invoke_ReasoningSummaryDeltas(t *testing.T) {
	events := []string{
		`{"type":"response.reasoning_summary_text.delta","output_index":0,"delta":"Plan "}`,
		`{"type":"response.reasoning_summary_text.delta","output_index":0,"delta":"steps"}`,
		`{"type":"response.output_item.done","output_index":0,"item":{"type":"reasoning","id":"rs_1","summary":[{"type":"summary_text","text":"Plan steps"}]}}`,
		`{"type":"response.output_text.delta","delta":"done"}`,
	}
	server := newSSEServer(t, http.StatusOK, events)
	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())

	channel, err := adp.Invoke(
		context.Background(),
		[]message.Message{message.NewTextMessage("question", message.User)},
		&InvokeConfig{Model: "test-model"},
	)
	require.NoError(t, err)

	got := make([]message.Message, 0)
	for msg := range channel {
		got = append(got, msg)
	}

	require.Len(t, got, 3)
	assert.Equal(t, message.Reasoning, got[0].GetType())
	assert.Equal(t, "Plan ", got[0].(*message.ReasoningMessage).Content)
	assert.Equal(t, "steps", got[1].(*message.ReasoningMessage).Content)
	assert.Equal(t, "done", got[2].(*message.TextMessage).Content)
}

func TestOpenAIAdapter_Invoke_ReasoningItemDoneFallback(t *testing.T) {
	events := []string{
		`{"type":"response.output_item.done","output_index":0,"item":{"type":"reasoning","id":"rs_1","summary":[{"type":"summary_text","text":"full thinking"}]}}`,
		`{"type":"response.output_text.delta","delta":"done"}`,
	}
	server := newSSEServer(t, http.StatusOK, events)
	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())

	channel, err := adp.Invoke(
		context.Background(),
		[]message.Message{message.NewTextMessage("question", message.User)},
		&InvokeConfig{Model: "test-model"},
	)
	require.NoError(t, err)

	got := make([]message.Message, 0)
	for msg := range channel {
		got = append(got, msg)
	}

	require.Len(t, got, 2)
	assert.Equal(t, message.Reasoning, got[0].GetType())
	assert.Equal(t, "full thinking", got[0].(*message.ReasoningMessage).Content)
	assert.Equal(t, "done", got[1].(*message.TextMessage).Content)
}

func TestOpenAIAdapter_Invoke_ResponseFailedEvent(t *testing.T) {
	events := []string{
		`{"type":"response.failed","response":{"error":{"code":"server_error","message":"provider failed"}}}`,
	}
	server := newSSEServer(t, http.StatusOK, events)
	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())

	channel, err := adp.Invoke(
		context.Background(),
		nil,
		&InvokeConfig{Model: "test-model"},
	)
	require.NoError(t, err)

	got := make([]message.Message, 0)
	for msg := range channel {
		got = append(got, msg)
	}

	require.Len(t, got, 1)
	assert.Equal(t, message.ResponseFailed, got[0].GetType())
	assert.Equal(t, "provider failed", got[0].(*message.ResponseFailedMessage).Error)
}

func TestOpenAIAdapter_Invoke_NotFoundError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"message":"model not found"}}`))
	}))
	t.Cleanup(server.Close)

	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())
	channel, err := adp.Invoke(
		context.Background(),
		nil,
		&InvokeConfig{Model: "missing-model"},
	)
	require.NoError(t, err)

	got := make([]message.Message, 0)
	for msg := range channel {
		got = append(got, msg)
	}

	require.Len(t, got, 1)
	assert.Equal(t, message.ResponseFailed, got[0].GetType())
	assert.Contains(t, got[0].(*message.ResponseFailedMessage).Error, apperrors.ErrModelNotFound.Error())
	assert.Contains(t, got[0].(*message.ResponseFailedMessage).Error, "model not found")
}

func TestOpenAIAdapter_Invoke_BadRequestDetail(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":"context_length_exceeded","message":"too many tokens","type":"invalid_request_error"}}`))
	}))
	t.Cleanup(server.Close)

	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())
	channel, err := adp.Invoke(
		context.Background(),
		[]message.Message{message.NewTextMessage("question", message.User)},
		&InvokeConfig{Model: "test-model"},
	)
	require.NoError(t, err)

	got := make([]message.Message, 0)
	for msg := range channel {
		got = append(got, msg)
	}

	require.Len(t, got, 1)
	assert.Equal(t, message.ResponseFailed, got[0].GetType())
	failed := got[0].(*message.ResponseFailedMessage).Error
	assert.Contains(t, failed, "context_length_exceeded")
	assert.Contains(t, failed, "too many tokens")
}

const usageJSON = `"usage":{"input_tokens":11,"input_tokens_details":{"cached_tokens":3,"cache_write_tokens":1},"output_tokens":7,"output_tokens_details":{"reasoning_tokens":2},"total_tokens":18}`

func collectAdapterMessages(t *testing.T, channel messageutils.MessageChannel) []message.Message {
	t.Helper()
	got := make([]message.Message, 0)
	for msg := range channel {
		got = append(got, msg)
	}
	return got
}

func TestOpenAIAdapter_Invoke_CompletedUsage(t *testing.T) {
	events := []string{
		`{"type":"response.output_text.delta","delta":"hi"}`,
		`{"type":"response.completed","response":{"id":"resp_1","object":"response","model":"test-model","status":"completed","output":[]` + `,` + usageJSON + `}}`,
	}
	server := newSSEServer(t, http.StatusOK, events)
	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())

	channel, err := adp.Invoke(context.Background(), []message.Message{message.NewTextMessage("question", message.User)}, &InvokeConfig{Model: "test-model"})
	require.NoError(t, err)
	got := collectAdapterMessages(t, channel)

	require.Len(t, got, 2)
	usageMsg, ok := got[1].(*message.TokenUsageMessage)
	require.True(t, ok)
	assert.Equal(t, "test-model", usageMsg.Usage.Model)
	assert.Equal(t, message.TokenUsageStatusCompleted, usageMsg.Usage.Status)
	assert.Equal(t, int64(11), usageMsg.Usage.InputTokens)
	assert.Equal(t, int64(3), usageMsg.Usage.CachedTokens)
	assert.Equal(t, int64(1), usageMsg.Usage.CacheWriteTokens)
	assert.Equal(t, int64(7), usageMsg.Usage.OutputTokens)
	assert.Equal(t, int64(2), usageMsg.Usage.ReasoningTokens)
	assert.Equal(t, int64(18), usageMsg.Usage.TotalTokens)
}

func TestOpenAIAdapter_Invoke_IncompleteUsage(t *testing.T) {
	events := []string{
		`{"type":"response.incomplete","response":{"id":"resp_1","object":"response","model":"test-model","status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},"output":[]` + `,` + usageJSON + `}}`,
	}
	server := newSSEServer(t, http.StatusOK, events)
	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())

	channel, err := adp.Invoke(context.Background(), nil, &InvokeConfig{Model: "test-model"})
	require.NoError(t, err)
	got := collectAdapterMessages(t, channel)

	require.Len(t, got, 1)
	usageMsg, ok := got[0].(*message.TokenUsageMessage)
	require.True(t, ok)
	assert.Equal(t, message.TokenUsageStatusIncomplete, usageMsg.Usage.Status)
	assert.Equal(t, int64(18), usageMsg.Usage.TotalTokens)
}

func TestOpenAIAdapter_Invoke_FailedWithoutUsage(t *testing.T) {
	events := []string{
		`{"type":"response.failed","response":{"id":"resp_1","object":"response","model":"test-model","status":"failed","output":[],"error":{"code":"server_error","message":"provider failed"}}}`,
	}
	server := newSSEServer(t, http.StatusOK, events)
	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())

	channel, err := adp.Invoke(context.Background(), nil, &InvokeConfig{Model: "test-model"})
	require.NoError(t, err)
	got := collectAdapterMessages(t, channel)

	require.Len(t, got, 1)
	assert.Equal(t, message.ResponseFailed, got[0].GetType())
}

func TestOpenAIAdapter_Invoke_FailedWithUsage(t *testing.T) {
	events := []string{
		`{"type":"response.failed","response":{"id":"resp_1","object":"response","model":"test-model","status":"failed","output":[],"error":{"code":"server_error","message":"provider failed"},` + usageJSON + `}}`,
	}
	server := newSSEServer(t, http.StatusOK, events)
	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())

	channel, err := adp.Invoke(context.Background(), nil, &InvokeConfig{Model: "test-model"})
	require.NoError(t, err)
	got := collectAdapterMessages(t, channel)

	require.Len(t, got, 2)
	usageMsg, ok := got[0].(*message.TokenUsageMessage)
	require.True(t, ok)
	assert.Equal(t, message.TokenUsageStatusFailed, usageMsg.Usage.Status)
	assert.Equal(t, message.ResponseFailed, got[1].GetType())
}

func TestOpenAIAdapter_TransformToolDeclarations(t *testing.T) {
	adp := NewOpenAIAdapter("", "", logger.NewLogger())

	params, err := adp.TransformToolDeclarations([]base.ITool[any, any]{
		&stubTool{name: "lookup", description: "find things", argSchema: `{"type":"object","properties":{"q":{"type":"string"}}}`},
	})
	require.NoError(t, err)
	require.Len(t, params, 1)

	fn := params[0].OfFunction
	require.NotNil(t, fn)
	assert.Equal(t, "lookup", fn.Name)
	assert.Equal(t, "find things", fn.Description.Value)
	assert.Equal(t, "object", fn.Parameters["type"])
	assert.Contains(t, fn.Parameters, "properties")
}

func TestOpenAIAdapter_TransformToolDeclarations_MalformedSchema(t *testing.T) {
	adp := NewOpenAIAdapter("", "", logger.NewLogger())

	_, err := adp.TransformToolDeclarations([]base.ITool[any, any]{
		&stubTool{name: "lookup", description: "find things", argSchema: `not-json`},
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrToolArgsSchemaMalformed)
}

func TestOpenAIAdapter_Invoke_SendsToolDeclarations(t *testing.T) {
	seenRequest := make(chan map[string]any, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() { _ = r.Body.Close() }()
		body := make(map[string]any)
		_ = json.NewDecoder(r.Body).Decode(&body)
		seenRequest <- body
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, `data: {"type":"response.output_text.delta","delta":"done"}

`)
		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}))
	t.Cleanup(server.Close)

	adp := NewOpenAIAdapter(server.URL, "test-key", logger.NewLogger())
	tools := []base.ITool[any, any]{
		&stubTool{name: "lookup", description: "find things", argSchema: `{"type":"object"}`},
	}

	channel, err := adp.Invoke(
		context.Background(),
		[]message.Message{message.NewTextMessage("question", message.User)},
		&InvokeConfig{Model: "test-model", Tools: tools},
	)
	require.NoError(t, err)
	for range channel {
	}

	var toolsInRequest []map[string]any
	select {
	case req := <-seenRequest:
		raw, _ := json.Marshal(req["tools"])
		require.NoError(t, json.Unmarshal(raw, &toolsInRequest))
	default:
		t.Fatal("did not observe the provider request")
	}
	require.Len(t, toolsInRequest, 1)
	assert.Equal(t, "lookup", toolsInRequest[0]["name"])
}

func newSSEServer(t *testing.T, status int, events []string) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(status)
		flusher, _ := w.(http.Flusher)

		for _, event := range events {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", event)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	t.Cleanup(server.Close)

	return server
}

type fakeImageResolver struct {
	data []byte
}

func (f fakeImageResolver) ReadImage(_ context.Context, _ string) (*domains.Resource, []byte, error) {
	return &domains.Resource{ID: "res-1", Kind: domains.ResourceKindImage, MimeType: "image/png"}, f.data, nil
}

type fakeResourceContext struct {
	context.Context
	resolver *fakeImageResolver
}

func (c fakeResourceContext) GetResourceResolver() execution.ResourceResolver {
	if c.resolver == nil {
		return nil
	}
	return *c.resolver
}

func TestOpenAIAdapter_FileMessageImage(t *testing.T) {
	adp := NewOpenAIAdapter("", "", logger.NewLogger())
	ctx := fakeResourceContext{
		Context:  context.Background(),
		resolver: &fakeImageResolver{data: []byte{0x89, 0x50, 0x4e, 0x47}},
	}

	msg := message.NewFileMessage("look at this", message.User, []message.FileAttachment{
		{ResourceID: "res-1", Kind: domains.ResourceKindImage, MimeType: "image/png"},
	})
	out, err := adp.toProviderMessage(ctx, msg)
	require.NoError(t, err)
	require.NotNil(t, out.OfInputMessage)
	require.Len(t, out.OfInputMessage.Content, 2)
	assert.Equal(t, "look at this", out.OfInputMessage.Content[0].OfInputText.Text)
	require.NotNil(t, out.OfInputMessage.Content[1].OfInputImage)
	assert.Contains(t, out.OfInputMessage.Content[1].OfInputImage.ImageURL.Value, "data:image/png;base64,")
}

func TestOpenAIAdapter_FileMessageImageViaExecutionContext(t *testing.T) {
	dir := t.TempDir()
	db, err := database.InitDatabase(&filesystem.DataPaths{
		MainDatabaseFile: filepath.Join(dir, "main.db"),
		ResourcesDir:     filepath.Join(dir, "resources"),
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	log := logger.NewLogger()
	mgr := resource.NewManager(
		repositories.NewResourceRepository(db),
		&filesystem.DataPaths{ResourcesDir: filepath.Join(dir, "resources")},
		log,
	)

	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))

	entity, err := mgr.SaveUpload(context.Background(), &buf, "shot.png")
	require.NoError(t, err)

	adp := NewOpenAIAdapter("", "", log)
	ctx := execution.NewContext(context.Background()).WithResourceManager(mgr)

	msg := message.NewFileMessage("look", message.User, []message.FileAttachment{
		{ResourceID: entity.ID, Kind: domains.ResourceKindImage, MimeType: entity.MimeType},
	})
	out, err := adp.toProviderMessage(ctx, msg)
	require.NoError(t, err)
	require.NotNil(t, out.OfInputMessage)
	require.Len(t, out.OfInputMessage.Content, 2)
	require.NotNil(t, out.OfInputMessage.Content[1].OfInputImage)
	assert.Contains(t, out.OfInputMessage.Content[1].OfInputImage.ImageURL.Value, "data:image/png;base64,")
}
