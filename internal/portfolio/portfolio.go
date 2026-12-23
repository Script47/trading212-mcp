package portfolio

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
	accountSummaryEndpoint = "equity/account/summary"
	positionsEndpoint      = "equity/positions"
)

type accountSummary struct {
	Cash struct {
		AvailableToTrade  float64 `json:"availableToTrade"`
		InPies            float64 `json:"inPies"`
		ReservedForOrders float64 `json:"reservedForOrders"`
	} `json:"cash"`
	Investments struct {
		CurrentValue         float64 `json:"currentValue"`
		RealizedProfitLoss   float64 `json:"realizedProfitLoss"`
		UnrealizedProfitLoss float64 `json:"unrealizedProfitLoss"`
		TotalCost            float64 `json:"totalCost"`
	} `json:"investments"`
	TotalValue float64 `json:"totalValue"`
	Currency   string  `json:"currency"`
}

type position struct {
	Instrument                  trading212.Instrument `json:"instrument"`
	Quantity                    float64               `json:"quantity"`
	CurrentPrice                float64               `json:"currentPrice"`
	AveragePricePaid            float64               `json:"averagePricePaid"`
	QuantityAvailableForTrading float64               `json:"quantityAvailableForTrading"`
	WalletImpact                struct {
		CurrentValue         float64 `json:"currentValue"`
		TotalCost            float64 `json:"totalCost"`
		UnrealizedProfitLoss float64 `json:"unrealizedProfitLoss"`
		FXImpact             float64 `json:"fxImpact"`
		Currency             string  `json:"currency"`
	} `json:"walletImpact"`
	CreatedAt string `json:"createdAt"`
}

type portfolio struct {
	AccountSummary accountSummary `json:"accountSummary"`
	Positions      []position     `json:"positions"`
}

type getInput struct{}

var Get = mcpkit.Tool[getInput, *portfolio]{
	Def: &mcp.Tool{
		Name:        "get-portfolio",
		Description: "Get the account summary and positions.",
	},
	TransformSchema: func(inputSchema *jsonschema.Schema, outputSchema *jsonschema.Schema) {
		positions := outputSchema.Properties["positions"]
		positions.Type = "array"
		positions.Types = nil
	},
	Handler: func(ctx context.Context, req *mcp.CallToolRequest, _ getInput) (*mcp.CallToolResult, *portfolio, error) {
		cfg, err := config.Load()

		if err != nil {
			return nil, nil, fmt.Errorf("Get: %w", err)
		}

		creds, err := credentials.Get(cfg.Account)

		if err != nil {
			return nil, nil, fmt.Errorf("Get: %w", err)
		}

		accountSummaryRes, err := request.Send[accountSummary](ctx, request.Config{
			Method: http.MethodGet,
			URL:    fmt.Sprintf("%s/%s", cfg.BaseURL(), accountSummaryEndpoint),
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

			return nil, nil, fmt.Errorf("Get: %w", err)
		}

		positionsRes, err := request.Send[[]position](ctx, request.Config{
			Method: http.MethodGet,
			URL:    fmt.Sprintf("%s/%s", cfg.BaseURL(), positionsEndpoint),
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

			return nil, nil, fmt.Errorf("Get: %w", err)
		}

		return nil, &portfolio{
			AccountSummary: accountSummaryRes,
			Positions:      positionsRes,
		}, nil
	},
}
