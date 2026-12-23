package history

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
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
	historicalOrdersURL = "equity/history/orders"
)

type getOrdersInput struct {
	Ticker string `json:"ticker" jsonschema:"Only orders for this instrument. Unique instrument identifier e.g. AAPL_US_EQ"`
	Cursor int64  `json:"cursor" jsonschema:"The cursor for the next page. Leave it out for the first page"`
	Limit  int32  `json:"limit" jsonschema:"How many orders to return on one page. Trading 212 sometimes returns a few more"`
}

type fill struct {
	ID            int64                   `json:"id"`
	Type          string                  `json:"type"`
	Price         float64                 `json:"price"`
	Quantity      float64                 `json:"quantity"`
	TradingMethod string                  `json:"tradingMethod"`
	WalletImpact  trading212.WalletImpact `json:"walletImpact"`
	FilledAt      string                  `json:"filledAt"`
}

type item struct {
	Fill  fill             `json:"fill,omitzero"`
	Order trading212.Order `json:"order"`
}

type orderHistory struct {
	Items        []item `json:"items"`
	NextPagePath string `json:"nextPagePath,omitempty"`
}

type getOrdersOutput struct {
	Items  []item `json:"items"`
	Cursor int64  `json:"cursor,omitzero"`
	Limit  int32  `json:"limit,omitzero"`
}

var GetOrders = mcpkit.Tool[getOrdersInput, *getOrdersOutput]{
	Def: &mcp.Tool{
		Name:        "get-order-history",
		Description: fmt.Sprintf("Get the account's past orders, newest first. To filter by instrument, find its ticker with %s. A result with a cursor has more pages: call again with that cursor and the same ticker and limit. A result without one is the last page. Limited to 20 calls a minute.", instruments.SearchInstrumentsToolName),
	},
	TransformSchema: func(inputSchema *jsonschema.Schema, outputSchema *jsonschema.Schema) {
		inputSchema.Required = []string{}

		inputLimit := inputSchema.Properties["limit"]
		inputLimit.Default = json.RawMessage("50")
		inputLimit.Minimum = new(float64(1))
		inputLimit.Maximum = new(float64(50))

		items := outputSchema.Properties["items"]
		items.Type = "array"
		items.Types = nil

		outputFill := items.Items.Properties["fill"]
		walletImpact := outputFill.Properties["walletImpact"]
		taxes := walletImpact.Properties["taxes"]
		taxes.Type = "array"
		taxes.Types = nil
	},
	Handler: func(ctx context.Context, req *mcp.CallToolRequest, input getOrdersInput) (result *mcp.CallToolResult, output *getOrdersOutput, _ error) {
		cfg, err := config.Load()

		if err != nil {
			return nil, nil, fmt.Errorf("GetOrders: %w", err)
		}

		creds, err := credentials.Get(cfg.Account)

		if err != nil {
			return nil, nil, fmt.Errorf("GetOrders: %w", err)
		}

		queryParams := url.Values{}
		queryParams["limit"] = []string{fmt.Sprintf("%d", input.Limit)}

		if strings.TrimSpace(input.Ticker) != "" {
			queryParams["ticker"] = []string{input.Ticker}
		}

		if input.Cursor > 0 {
			queryParams["cursor"] = []string{fmt.Sprintf("%d", input.Cursor)}
		}

		res, err := request.Send[orderHistory](ctx, request.Config{
			Method:      http.MethodGet,
			URL:         cfg.BaseURL() + "/" + historicalOrdersURL,
			QueryParams: queryParams,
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

			return nil, nil, fmt.Errorf("GetOrders: %w", err)
		}

		ordersOutput := &getOrdersOutput{
			Items: res.Items,
			Limit: input.Limit,
		}

		if res.NextPagePath != "" {
			parsedURL, err := url.Parse(res.NextPagePath)

			if err != nil {
				return nil, nil, fmt.Errorf("GetOrders: %w", err)
			}

			qs := parsedURL.Query()

			cursor, err := strconv.ParseInt(qs.Get("cursor"), 10, 64)

			if err != nil {
				return nil, nil, fmt.Errorf("GetOrders (cursor): %w", err)
			}

			ordersOutput.Cursor = cursor
		}

		return nil, ordersOutput, nil
	},
}
