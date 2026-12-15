package adapters

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/responses"
	apperrors "github.com/smtdfc/nagare/core/errors"
	messageutils "github.com/smtdfc/nagare/core/messageutils"
	"github.com/smtdfc/nagare/core/tool/base"
	"github.com/smtdfc/nagare/pkgs/helpers"

	"github.com/smtdfc/nagare/pkgs/logger"
	"github.com/smtdfc/nagare/pkgs/message"
)

type OpenAIAdapter struct {
	logger *logger.Logger
	client *openai.Client
}

// GetModels implements [Adapter].
func (o *OpenAIAdapter) GetModels(ctx context.Context) ([]string, error) {
	res, err := o.client.Models.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]string, 0, len(res.Data))
	for _, model := range res.Data {
		result = append(result, model.ID)
	}

	return result, nil
}

func inputTextItem(role, text string) responses.ResponseInputItemUnionParam {
	return responses.ResponseInputItemUnionParam{
		OfInputMessage: &responses.ResponseInputItemMessageParam{
			Type: "message",
			Role: role,
			Content: responses.ResponseInputMessageContentListParam{
				responses.ResponseInputContentUnionParam{
					OfInputText: &responses.ResponseInputTextParam{
						Text: text,
					},
				},
			},
		},
	}
}

func (o *OpenAIAdapter) toProviderMessage(msg message.Message) responses.ResponseInputItemUnionParam {
	switch t := msg.(type) {
	case *message.TextMessage:
		switch t.Role {
		case message.User:
			return inputTextItem("user", t.Content)

		case message.System:
			return inputTextItem("system", t.Content)
		case message.Agent:
			return responses.ResponseInputItemUnionParam{
				OfOutputMessage: &responses.ResponseOutputMessageParam{
					Content: []responses.ResponseOutputMessageContentUnionParam{
						{
							OfOutputText: &responses.ResponseOutputTextParam{
								Text: t.Content,
							},
						},
					},
				},
			}
		}

	case *message.CronJobTriggerMessage:
		return inputTextItem("user", t.Prompt)

	case *message.ToolCallMessage:
		return responses.ResponseInputItemUnionParam{
			OfFunctionCall: &responses.ResponseFunctionToolCallParam{
				CallID:    t.CallID,
				Name:      t.Name,
				Arguments: t.RawArguments,
			},
		}

	case *message.ToolCallResultMessage:
		return responses.ResponseInputItemUnionParam{
			OfFunctionCallOutput: &responses.ResponseInputItemFunctionCallOutputParam{
				Output: responses.ResponseInputItemFunctionCallOutputOutputUnionParam{
					OfString: param.NewOpt(t.Result),
				},
				CallID: param.NewOpt(t.CallID),
				Name:   param.NewOpt(t.Name),
			},
		}
	}

	return responses.ResponseInputItemUnionParam{}
}

func isEmptyInputItem(item responses.ResponseInputItemUnionParam) bool {
	return item.OfInputMessage == nil &&
		item.OfOutputMessage == nil &&
		item.OfFunctionCall == nil &&
		item.OfFunctionCallOutput == nil
}

// The SDK's Error() intentionally returns only a safe summary such as
// "OpenAI API error: 400 Bad Request"; the provider's code and message
// live on the structured error instead.
func apiErrorDetail(err error) (int, string) {
	var apiErr *openai.Error
	if !stderrors.As(err, &apiErr) {
		return 0, err.Error()
	}

	parts := make([]string, 0, 3)
	if apiErr.Code != "" {
		parts = append(parts, "code="+apiErr.Code)
	}
	if apiErr.Message != "" {
		parts = append(parts, apiErr.Message)
	}
	if len(parts) == 0 {
		parts = append(parts, apiErr.RawJSON())
	}

	detail := strings.Join(parts, ": ")
	if len(detail) > 1000 {
		detail = detail[:1000]
	}
	return apiErr.StatusCode, detail
}

// isModelInput reports whether a message belongs in the provider request.
// Promotion, notice and reasoning messages only exist for the client.
func isModelInput(msg message.Message) bool {
	switch msg.(type) {
	case *message.ToolPromoteMessage, *message.CronJobCreatedMessage, *message.ReasoningMessage, *message.TokenUsageMessage:
		return false
	default:
		return true
	}
}

func usageFromResponse(resp responses.Response, status, fallbackModel string) (message.TokenUsageData, bool) {
	if !resp.JSON.Usage.Valid() || !resp.Usage.JSON.TotalTokens.Valid() || resp.Usage.TotalTokens == 0 {
		return message.TokenUsageData{}, false
	}

	model := resp.Model
	if model == "" {
		model = fallbackModel
	}

	usage := resp.Usage
	return message.TokenUsageData{
		Model:            model,
		Status:           status,
		InputTokens:      usage.InputTokens,
		CachedTokens:     usage.InputTokensDetails.CachedTokens,
		CacheWriteTokens: usage.InputTokensDetails.CacheWriteTokens,
		OutputTokens:     usage.OutputTokens,
		ReasoningTokens:  usage.OutputTokensDetails.ReasoningTokens,
		TotalTokens:      usage.TotalTokens,
	}, true
}

func (o *OpenAIAdapter) TransformToolDeclarations(tools []base.ITool[any, any]) ([]responses.ToolUnionParam, error) {
	toolParams := make([]responses.ToolUnionParam, len(tools))

	for i, t := range tools {
		params, err := helpers.UnmarshalJson[map[string]any](t.GetArgSchema())

		if err != nil {
			return nil, apperrors.ErrToolArgsSchemaMalformed
		}

		toolParams[i] = responses.ToolUnionParam{
			OfFunction: &responses.FunctionToolParam{
				Name:        t.GetName(),
				Description: openai.String(t.GetDescription()),
				Parameters:  *params,
			},
		}
	}
	return toolParams, nil
}

func reasoningItemText(item responses.ResponseOutputItemUnion) string {
	reasoning := item.AsReasoning()

	var builder strings.Builder
	for _, part := range reasoning.Summary {
		builder.WriteString(part.Text)
	}
	if builder.Len() == 0 {
		for _, part := range reasoning.Content {
			builder.WriteString(part.Text)
		}
	}

	return builder.String()
}

// Invoke implements [Adapter].
func (o *OpenAIAdapter) Invoke(ctx context.Context, inputs []message.Message, config *InvokeConfig) (messageutils.MessageChannel, error) {
	outputChannel := make(chan message.Message)
	var listTool = make([]responses.ToolUnionParam, 0)
	if config.Tools != nil {
		t, err := o.TransformToolDeclarations(config.Tools)
		if err != nil {
			o.logger.Error("TransformToolDeclarations error", "error", err)
			return nil, err
		}

		listTool = t
	}

	messages := make([]responses.ResponseInputItemUnionParam, 0, len(inputs))
	for _, msg := range inputs {
		if !isModelInput(msg) {
			continue
		}

		t := o.toProviderMessage(msg)
		if isEmptyInputItem(t) {
			continue
		}

		messages = append(messages, t)
	}

	go (func() {
		defer close(outputChannel)
		stream := o.client.Responses.NewStreaming(ctx, responses.ResponseNewParams{
			Model: config.Model,
			Input: responses.ResponseNewParamsInputUnion{
				OfInputItemList: messages,
			},
			Tools:       listTool,
			Temperature: param.NewOpt(0.1),
			TopP:        param.NewOpt(0.9),
		})

		seenReasoning := make(map[int64]bool)

		emitUsage := func(resp responses.Response, status string) {
			usage, ok := usageFromResponse(resp, status, config.Model)
			if !ok {
				if status != message.TokenUsageStatusFailed {
					o.logger.Warn("provider response without usage", "status", status, "model", resp.Model)
				}
				return
			}
			outputChannel <- message.NewTokenUsageMessage(usage)
		}

		for stream.Next() {
			event := stream.Current()
			switch event.Type {
			case "response.completed":
				emitUsage(event.AsResponseCompleted().Response, message.TokenUsageStatusCompleted)
			case "response.incomplete":
				emitUsage(event.AsResponseIncomplete().Response, message.TokenUsageStatusIncomplete)
			case "response.failed":
				resp := event.AsResponseFailed().Response
				emitUsage(resp, message.TokenUsageStatusFailed)
				err := resp.Error
				// usage := resp.Usage
				// cb(&messages.ResponseStatsMessage{
				// 	InputTokens:     usage.InputTokens,
				// 	OutputTokens:    usage.OutputTokens,
				// 	ReasoningTokens: usage.OutputTokensDetails.ReasoningTokens,
				// 	TotalTokens:     usage.TotalTokens,
				// })
				outputChannel <- message.NewResponseFailedMessage(err.Message)
			case "response.output_item.done":
				done := event.AsResponseOutputItemDone()
				item := done.Item
				switch item.Type {
				case "function_call":
					outputChannel <- message.NewToolCallMessage(
						item.CallID,
						item.Name,
						item.Arguments.OfString,
					)
				case "reasoning":
					if !seenReasoning[done.OutputIndex] {
						if text := reasoningItemText(item); text != "" {
							outputChannel <- message.NewReasoningMessage(text)
						}
					}
				}

			case "response.output_text.delta":
				if event.Delta != "" {
					outputChannel <- message.NewTextMessage(
						event.Delta,
						message.Agent,
					)
				}

			case "response.reasoning_text.delta",
				"response.reasoning_summary_text.delta":
				if event.Delta != "" {
					seenReasoning[event.OutputIndex] = true
					outputChannel <- message.NewReasoningMessage(
						event.Delta,
					)
				}
			}
		}

		if err := stream.Err(); err != nil {
			if stderrors.Is(ctx.Err(), context.Canceled) || stderrors.Is(err, context.Canceled) {
				return
			}
			statusCode, detail := apiErrorDetail(err)
			o.logger.Error("stream error", "error", err, "status", statusCode, "detail", detail)
			switch statusCode {
			case http.StatusNotFound:
				outputChannel <- message.NewResponseFailedMessage(
					fmt.Sprintf("%s: %s", apperrors.ErrModelNotFound.Error(), detail),
				)
			case http.StatusTooManyRequests:
				outputChannel <- message.NewResponseFailedMessage(
					fmt.Sprintf("%s: %s", apperrors.ErrModelQuotaExceed.Error(), detail),
				)
			case http.StatusPaymentRequired:
				outputChannel <- message.NewResponseFailedMessage(
					fmt.Sprintf("Payment required: %s", detail),
				)
			default:
				outputChannel <- message.NewResponseFailedMessage(
					fmt.Sprintf("%s: %s", apperrors.ErrModelProviderResponse.Error(), detail),
				)
			}
		}
	})()

	return outputChannel, nil
}

func NewOpenAIAdapter(
	baseURL string,
	apiKey string,
	logger *logger.Logger,
) *OpenAIAdapter {
	client := openai.NewClient(option.WithAPIKey(apiKey), option.WithBaseURL(baseURL))
	return &OpenAIAdapter{
		client: &client,
		logger: logger,
	}
}
