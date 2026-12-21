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
