package adapters

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"

	apperrors "github.com/nagare-agent/nagare/v2/internal/errors"
	messageutils "github.com/nagare-agent/nagare/v2/internal/messageutils"
	"github.com/nagare-agent/nagare/v2/pkgs/logger"
	"github.com/nagare-agent/nagare/v2/pkgs/message"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/responses"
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

		t, err := o.toProviderMessage(ctx, msg)
		if err != nil {
			return nil, err
		}
		if isEmptyInputItem(t) {
			continue
		}

		messages = append(messages, t)
	}

	maxOutputTokens := config.MaxOutputTokens
	if maxOutputTokens <= 0 {
		maxOutputTokens = DefaultMaxOutputTokens
	}

	go (func() {
		defer close(outputChannel)
		stream := o.client.Responses.NewStreaming(ctx, responses.ResponseNewParams{
			Model: config.Model,
			Input: responses.ResponseNewParamsInputUnion{
				OfInputItemList: messages,
			},
			Tools:           listTool,
			Temperature:     param.NewOpt(0.1),
			TopP:            param.NewOpt(0.9),
			MaxOutputTokens: param.NewOpt(int64(maxOutputTokens)),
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
