package trading212

import (
	"context"
	"fmt"
	"trading212-mcp/internal/request"
)

const (
	DemoURL                = "https://demo.trading212.com/api/v0"
	liveURL                = "https://live.trading212.com/api/v0"
	accountSummaryEndpoint = "/equity/account/summary"
	positionsEndpoint      = "/equity/positions"
)

type accountSummaryResponse struct {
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

type Instrument struct {
	Name     string `json:"name"`
	Ticker   string `json:"ticker"`
	ISIN     string `json:"isin"`
	Currency string `json:"currency"`
}

type positionsResponse struct {
	Instrument struct {
		Name   string `json:"name"`
		Ticker string `json:"ticker"`
		ISIN   string `json:"isin"`
	} `json:"instrument"`
	Quantity         float64 `json:"quantity"`
	CurrentPrice     float64 `json:"currentPrice"`
	AveragePricePaid float64 `json:"averagePricePaid"`
	WalletImpact     struct {
		CurrentValue         float64 `json:"currentValue"`
		TotalCost            float64 `json:"totalCost"`
		UnrealizedProfitLoss float64 `json:"unrealizedProfitLoss"`
		FXImpact             float64 `json:"fxImpact"`
		Currency             string  `json:"currency"`
	} `json:"walletImpact"`
	CreatedAt string `json:"createdAt"`
}

type Portfolio struct {
	AccountSummary accountSummaryResponse `json:"accountSummary"`
	Positions      []positionsResponse    `json:"positions"`
}

func GetPortfolio(ctx context.Context, auth request.BasicAuth) (Portfolio, error) {
	accountSummaryResp, err := request.Send[accountSummaryResponse](ctx, newAccountSummaryRequest(auth))

	if err != nil {
		return Portfolio{}, fmt.Errorf(
			"failed to fetch account summary: %w",
			err,
		)
	}

	positionsResp, err := request.Send[[]positionsResponse](ctx, newPositionsRequest(auth))

	if err != nil {
		return Portfolio{}, fmt.Errorf(
			"failed to fetch positions: %w",
			err,
		)
	}

	return Portfolio{
		AccountSummary: accountSummaryResp,
		Positions:      positionsResp,
	}, nil
}

func newAccountSummaryRequest(auth request.BasicAuth) request.Config {
	return request.Config{
		URL:       liveURL + accountSummaryEndpoint,
		BasicAuth: &auth,
	}
}

func newPositionsRequest(auth request.BasicAuth) request.Config {
	return request.Config{
		URL:       liveURL + positionsEndpoint,
		BasicAuth: &auth,
	}
}
