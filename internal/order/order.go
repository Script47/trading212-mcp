package order

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"trading212-mcp/internal/credentials"
	"trading212-mcp/internal/request"
	"trading212-mcp/internal/trading212"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit"
)

const (
	marketOrderEndpoint = "equity/orders/market"
)

type marketInput struct {
	Quantity      float32 `json:"quantity"`
	Ticker        string  `json:"ticker"`
	ExtendedHours bool    `json:"extendedHours"`
}

type order struct {
	Id             int64                 `json:"id"`
	Value          float64               `json:"value"`
	Quantity       float64               `json:"quantity"`
	FilledQuantity float64               `json:"filledQuantity"`
	FilledValue    float64               `json:"filledValue"`
	Instrument     trading212.Instrument `json:"instrument"`
	CreatedAt      string                `json:"createdAt"`
}

var (
	PlaceMarket = mcpkit.Tool[marketInput, *order]{
		Def: &mcp.Tool{
			Name:        "place-market-order",
			Description: `Place a market order. Warning: Market orders can be subject to price slippage, where the final execution price may differ from the price at the time of order placement. Important: In this beta version, this endpoint is not idempotent. Sending the same request multiple times may result in duplicate orders.`,
		},
		Handler: func(ctx context.Context, req *mcp.CallToolRequest, input marketInput) (*mcp.CallToolResult, *order, error) {
			creds, err := credentials.Get("t212-demo")

			if err != nil {
				return nil, nil, fmt.Errorf("place market: %w", err)
			}

			jsonBytes, err := json.Marshal(&input)

			if err != nil {
				return nil, nil, fmt.Errorf("place market: %w", err)
			}

			body := bytes.NewBuffer(jsonBytes)

			res, err := request.Send[order](ctx, request.Config{
				Method: http.MethodPost,
				URL:    trading212.DemoURL + "/" + marketOrderEndpoint,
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
				} else {
					return nil, nil, fmt.Errorf("place market: %w", err)
				}
			}

			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf("market order placed with the ID: %d", res.Id),
					},
				},
			}, &res, nil
		},
	}
)
