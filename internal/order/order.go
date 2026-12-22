package order

import "trading212-mcp/internal/trading212"

type order struct {
	Id             int64                 `json:"id"`
	Type           string                `json:"type"`
	Value          float64               `json:"value"`
	Quantity       float64               `json:"quantity"`
	FilledQuantity float64               `json:"filledQuantity"`
	Status         string                `json:"status"`
	Side           string                `json:"side"`
	Instrument     trading212.Instrument `json:"instrument"`
	LimitPrice     float64               `json:"limitPrice,omitempty" jsonschema:"Applicable to LIMIT and STOP_LIMIT orders."`
	StopPrice      float64               `json:"stopPrice,omitempty"`
	TimeInForce    string                `json:"timeInForce"`
	CreatedAt      string                `json:"createdAt"`
}
