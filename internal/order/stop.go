package order

import (
	"bytes"
	"context"
	"encoding/json"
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
	placeStopEndpoint = "equity/orders/stop"
)

type placeStopInput struct {
	StopPrice    float64      `json:"stopPrice"`
	Quantity     float64      `json:"quantity" jsonschema:"To place a buy order, use a positive quantity. To place a sell order, use a negative quantity."`
	Ticker       string       `json:"ticker" jsonschema:"Unique instrument identifier e.g. AAPL_US_EQ"`
	TimeValidity TimeValidity `json:"timeValidity" jsonschema:"Expiration of the order. One of \"DAY\" or \"GOOD_TILL_CANCEL\""`
}

var PlaceStop = mcpkit.Tool[placeStopInput, *trading212.Order]{
	Def: &mcp.Tool{
		Name:        "place-stop-order",
		Description: fmt.Sprintf("Place a stop order. Find the ticker with %s. Execution Logic: 1. During regular trading hours, when the ask reaches or rises above stopPrice (buy), or the bid reaches or falls below stopPrice (sell), the order is triggered. 2. A Market order is then placed. Important: In this beta version, this endpoint is not idempotent. Sending the same request multiple times may result in duplicate orders.", instruments.SearchInstrumentsToolName),
	},
	TransformSchema: func(inputSchema *jsonschema.Schema, outputSchema *jsonschema.Schema) {
		expiry := inputSchema.Properties["timeValidity"]
		expiry.Enum = []any{TimeValidityDay, TimeValidityGoodTillCancel}
	},
	Handler: func(ctx context.Context, req *mcp.CallToolRequest, input placeStopInput) (*mcp.CallToolResult, *trading212.Order, error) {
		cfg, err := config.Load()

		if err != nil {
			return nil, nil, fmt.Errorf("PlaceStop: %w", err)
		}

		creds, err := credentials.Get(cfg.Account)

		if err != nil {
			return nil, nil, fmt.Errorf("PlaceStop: %w", err)
		}

		jsonBytes, err := json.Marshal(&input)

		if err != nil {
			return nil, nil, fmt.Errorf("PlaceStop: %w", err)
		}

		body := bytes.NewBuffer(jsonBytes)

		res, err := request.Send[trading212.Order](ctx, request.Config{
			Method: http.MethodPost,
			URL:    cfg.BaseURL() + "/" + placeStopEndpoint,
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

			return nil, nil, fmt.Errorf("PlaceStop: %w", err)
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("stop order placed with the ID: \"%d\"", res.ID),
				},
			},
		}, &res, nil
	},
}
