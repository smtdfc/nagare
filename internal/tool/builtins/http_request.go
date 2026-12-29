package builtins

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/nagare-agent/nagare/v2/internal/hil"
	"github.com/nagare-agent/nagare/v2/internal/tool/base"
)

const maxHTTPResponse = 1 << 20

type HTTPRequestInput struct {
	URL    string `json:"url" jsonschema_description:"Target address, for example https://example.com"`
	Method string `json:"method" jsonschema_description:"HTTP verb, GET when empty"`
	Body   string `json:"body" jsonschema_description:"Request body, empty for GET requests"`
}

type HTTPRequestOutput struct {
	Status int    `json:"status"`
	Body   string `json:"body"`
}

var HTTPRequestTool = DefineTool(
	"http_request",
	"Sends an HTTP request; non-GET methods require human approval",
	func(ctx context.Context, input *HTTPRequestInput) (HTTPRequestOutput, error) {
		method := strings.ToUpper(input.Method)
		if method == "" {
			method = http.MethodGet
		}
		if method != http.MethodGet {
			if _, err := hil.Request(ctx, fmt.Sprintf("Send %s request to %s?", method, input.URL)); err != nil {
				return HTTPRequestOutput{}, err
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, input.URL, strings.NewReader(input.Body))
		if err != nil {
			return HTTPRequestOutput{}, err
		}

		client := &http.Client{Timeout: 15 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return HTTPRequestOutput{}, err
		}
		defer func() { _ = resp.Body.Close() }()

		data, err := io.ReadAll(io.LimitReader(resp.Body, maxHTTPResponse))
		if err != nil {
			return HTTPRequestOutput{}, err
		}

		return HTTPRequestOutput{
			Status: resp.StatusCode,
			Body:   string(data),
		}, nil
	},
	[]base.ToolCategory{base.Network},
)
