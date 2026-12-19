package order

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/json/jsontext"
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
	marketOrderEndpoint        = "equity/orders/market"
	cancelPendingOrderEndpoint = "equity/orders"
)

type order struct {
	Id             int64                 `json:"id"`
	Value          float64               `json:"value"`
	Quantity       float64               `json:"quantity"`
	FilledQuantity float64               `json:"filledQuantity"`
	Status         string                `json:"status"`
	Side           string                `json:"side"`
	Instrument     trading212.Instrument `json:"instrument"`
	CreatedAt      string                `json:"createdAt"`
}

type placeMarketInput struct {
	Quantity float64 `json:"quantity" jsonschema:"To place a buy order, use a positive quantity. To place a sell order, use a negative quantity."`
	// Get from the /instruments endpoint
	Ticker        string `json:"ticker" jsonschema:"Unique instrument identifier."`
	ExtendedHours bool   `json:"extendedHours,omitempty" jsonschema:"If true, the order is eligible for execution outside regular trading hours."`
}

var PlaceMarket = mcpkit.Tool[placeMarketInput, *order]{
	Def: &mcp.Tool{
		Name:        "place-market-order",
		Description: `Place a market order. Warning: Market orders can be subject to price slippage, where the final execution price may differ from the price at the time of order placement. Important: In this beta version, this endpoint is not idempotent. Sending the same request multiple times may result in duplicate orders.`,
	},
	TransformSchema: func(inputSchema *jsonschema.Schema, outputSchema *jsonschema.Schema) {
		extendedHours := inputSchema.Properties["extendedHours"]
		extendedHours.Default = json.RawMessage(jsontext.False.String())

		outputSchema.Type = "object"
		outputSchema.Types = nil
	},
	Handler: func(ctx context.Context, req *mcp.CallToolRequest, input placeMarketInput) (*mcp.CallToolResult, *order, error) {
		cfg, err := config.Load()

		if err != nil {
			return nil, nil, fmt.Errorf("PlaceMarket: %w", err)
		}

		creds, err := credentials.Get(cfg.Account)

		if err != nil {
			return nil, nil, fmt.Errorf("PlaceMarket: %w", err)
		}

		jsonBytes, err := json.Marshal(&input)

		if err != nil {
			return nil, nil, fmt.Errorf("PlaceMarket: %w", err)
		}

		body := bytes.NewBuffer(jsonBytes)

		res, err := request.Send[order](ctx, request.Config{
			Method: http.MethodPost,
			URL:    cfg.BaseURL() + "/" + marketOrderEndpoint,
			Body:   body,
			BasicAuth: &request.BasicAuth{
				Username: creds.Username,
				Password: creds.Password,
			},
			Headers: http.Header{
				"Content-Type": []string{"application/json"},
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

			return nil, nil, fmt.Errorf("PlaceMarket: %w", err)
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("market order placed with the ID: \"%d\"", res.Id),
				},
			},
		}, &res, nil
	},
}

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
