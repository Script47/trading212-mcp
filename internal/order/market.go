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
	"trading212-mcp/internal/instruments"
	"trading212-mcp/internal/request"
	"trading212-mcp/internal/trading212"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit"
)

const (
	placeMarketEndpoint = "equity/orders/market"
)

type placeMarketInput struct {
	Quantity float64 `json:"quantity" jsonschema:"To place a buy order, use a positive quantity. To place a sell order, use a negative quantity."`
	// Get from the /instruments endpoint
	Ticker        string `json:"ticker" jsonschema:"Unique instrument identifier e.g. AAPL_US_EQ."`
	ExtendedHours bool   `json:"extendedHours,omitempty" jsonschema:"If true, the order is eligible for execution outside regular trading hours."`
}

var PlaceMarket = mcpkit.Tool[placeMarketInput, *trading212.Order]{
	Def: &mcp.Tool{
		Name:        "place-market-order",
		Description: fmt.Sprintf("Place a market order. Find the ticker with %s. Warning: Market orders can be subject to price slippage, where the final execution price may differ from the price at the time of order placement. Important: In this beta version, this endpoint is not idempotent. Sending the same request multiple times may result in duplicate orders.", instruments.SearchInstrumentsToolName),
	},
	TransformSchema: func(inputSchema *jsonschema.Schema, outputSchema *jsonschema.Schema) {
		extendedHours := inputSchema.Properties["extendedHours"]
		extendedHours.Default = json.RawMessage(jsontext.False.String())
	},
	Handler: func(ctx context.Context, req *mcp.CallToolRequest, input placeMarketInput) (*mcp.CallToolResult, *trading212.Order, error) {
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

		res, err := request.Send[trading212.Order](ctx, request.Config{
			Method: http.MethodPost,
			URL:    cfg.BaseURL() + "/" + placeMarketEndpoint,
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

			return nil, nil, fmt.Errorf("PlaceMarket: %w", err)
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("market order placed with the ID: \"%d\"", res.ID),
				},
			},
		}, &res, nil
	},
}
