package order

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"trading212-mcp/internal/config"
	"trading212-mcp/internal/credentials"
	"trading212-mcp/internal/request"
	"trading212-mcp/internal/trading212"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit"
)

const (
	getAllPendingEndpoint = "equity/orders"
	getPendingEndpoint    = "equity/orders"
)

type getAllPendingInput struct{}

var GetAllPending = mcpkit.Tool[getAllPendingInput, []trading212.Order]{
	Def: &mcp.Tool{
		Name:        "get-all-pending-orders",
		Description: "Retrieves a list of all orders that are currently active (i.e., not yet filled, cancelled, or expired).",
	},
	TransformSchema: func(inputSchema *jsonschema.Schema, outputSchema *jsonschema.Schema) {
		outputSchema.Type = "array"
		outputSchema.Types = nil
	},
	Handler: func(ctx context.Context, req *mcp.CallToolRequest, input getAllPendingInput) (result *mcp.CallToolResult, output []trading212.Order, _ error) {
		cfg, err := config.Load()

		if err != nil {
			return nil, nil, fmt.Errorf("GetAllPending: %w", err)
		}

		creds, err := credentials.Get(cfg.Account)

		if err != nil {
			return nil, nil, fmt.Errorf("GetAllPending: %w", err)
		}

		orders, err := request.Send[[]trading212.Order](ctx, request.Config{
			Method: http.MethodGet,
			URL:    fmt.Sprintf("%s/%s", cfg.BaseURL(), getAllPendingEndpoint),
			BasicAuth: &request.BasicAuth{
				Username: creds.Username,
				Password: creds.Password,
			},
		})

		if err != nil {
			httpError, found := errors.AsType[request.HTTPError](err)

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

			return nil, nil, fmt.Errorf("GetAllPending: %w", err)
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("%d pending orders returned.", len(orders)),
				},
			},
		}, orders, nil
	},
}

type getPendingInput struct {
	ID int64 `json:"id" jsonschema:"The unique identifier of the order."`
}

var GetPending = mcpkit.Tool[getPendingInput, *trading212.Order]{
	Def: &mcp.Tool{
		Name:        "get-pending-order",
		Description: "Retrieves a single pending order using its unique numerical ID.",
	},
	Handler: func(ctx context.Context, req *mcp.CallToolRequest, input getPendingInput) (result *mcp.CallToolResult, output *trading212.Order, _ error) {
		cfg, err := config.Load()

		if err != nil {
			return nil, nil, fmt.Errorf("GetPending: %w", err)
		}

		creds, err := credentials.Get(cfg.Account)

		if err != nil {
			return nil, nil, fmt.Errorf("GetPending: %w", err)
		}

		orderRes, err := request.Send[*trading212.Order](ctx, request.Config{
			Method: http.MethodGet,
			URL:    fmt.Sprintf("%s/%s/%d", cfg.BaseURL(), getPendingEndpoint, input.ID),
			BasicAuth: &request.BasicAuth{
				Username: creds.Username,
				Password: creds.Password,
			},
		})

		if err != nil {
			httpError, found := errors.AsType[request.HTTPError](err)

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

			return nil, nil, fmt.Errorf("GetPending: %w", err)
		}

		return nil, orderRes, nil
	},
}
