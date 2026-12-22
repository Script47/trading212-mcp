package trading212

const (
	DemoURL = "https://demo.trading212.com/api/v0"
	liveURL = "https://live.trading212.com/api/v0"
)

type Instrument struct {
	Name     string `json:"name"`
	Ticker   string `json:"ticker"`
	ISIN     string `json:"isin"`
	Currency string `json:"currency"`
}

type Order struct {
	Id             int64      `json:"id"`
	Type           string     `json:"type"`
	Value          float64    `json:"value,omitzero"`
	Quantity       float64    `json:"quantity"`
	FilledQuantity float64    `json:"filledQuantity"`
	Status         string     `json:"status"`
	Side           string     `json:"side"`
	Instrument     Instrument `json:"instrument"`
	LimitPrice     float64    `json:"limitPrice,omitempty" jsonschema:"Applicable to LIMIT and STOP_LIMIT orders."`
	StopPrice      float64    `json:"stopPrice,omitempty"`
	TimeInForce    string     `json:"timeInForce,omitempty"`
	CreatedAt      string     `json:"createdAt"`
}

type Tax struct {
	Name      string  `json:"name"`
	Quantity  float64 `json:"quantity"`
	Currency  string  `json:"currency"`
	ChargedAt string  `json:"chargedAt"`
}

type WalletImpact struct {
	NetValue           float64 `json:"netValue"`
	FXRate             float64 `json:"fxRate"`
	RealisedProfitLoss float64 `json:"realisedProfitLoss"`
	Taxes              []Tax   `json:"taxes,omitzero"`
	Currency           string  `json:"currency"`
}
