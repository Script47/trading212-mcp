package order

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"trading212-mcp/internal/config"
	"trading212-mcp/internal/credentials"
	"trading212-mcp/internal/request"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit"
)

const (
	cancelPendingOrderEndpoint = "equity/orders"
)

type cancelPendingInput struct {
	Id int64 `json:"id" jsonschema:"The unique identifier of the order."`
}

type cancelPendingOutput struct {
	Id int64 `json:"id" jsonschema:"The unique identifier of the order."`
}

var CancelPending = mcpkit.Tool[cancelPendingInput, *cancelPendingOutput]{
	Def: &mcp.Tool{
		Name:        "cancel-pending-order",
		Description: "Attempts to cancel an active, unfilled order by its unique ID. Cancellation is not guaranteed if the order is already in the process of being filled. A successful response indicates the cancellation request was accepted.",
	},
	Handler: func(ctx context.Context, req *mcp.CallToolRequest, input cancelPendingInput) (*mcp.CallToolResult, *cancelPendingOutput, error) {
		cfg, err := config.Load()

		if err != nil {
			return nil, nil, fmt.Errorf("CancelPending: %w", err)
		}

		creds, err := credentials.Get(cfg.Account)

		if err != nil {
			return nil, nil, fmt.Errorf("CancelPending: %w", err)
		}

		_, err = request.Send[any](ctx, request.Config{
			Method: http.MethodDelete,
			URL:    fmt.Sprintf("%s/%s/%d", cfg.BaseURL(), cancelPendingOrderEndpoint, input.Id),
			BasicAuth: &request.BasicAuth{
				Username: creds.Username,
				Password: creds.Password,
			},
		})

		if err != nil {
			httpError, found := errors.AsType[request.HttpError](err)

			if found {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						&mcp.TextContent{
							Text: httpError.Error(),
						},
					},
					IsError: true,
				}, nil, nil
			}

			return nil, nil, fmt.Errorf("CancelPending: %w", err)
		}

		return nil, &cancelPendingOutput{
			Id: input.Id,
		}, nil
	},
}
