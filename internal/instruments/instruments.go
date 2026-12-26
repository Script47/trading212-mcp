package instruments

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"trading212-mcp/internal/config"
	"trading212-mcp/internal/credentials"
	"trading212-mcp/internal/request"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit"
)

const (
	SearchInstrumentsToolName = "search-instruments"

	getInstrumentsEndpoint       = "equity/metadata/instruments"
	getExchangesMetadataEndpoint = "equity/metadata/exchanges"
	metadataFileName             = "metadata.json"

	maxInstruments = 50
	maxTimeEvents  = 5
)

type instrument struct {
	WorkingScheduleID int64    `json:"workingScheduleId"`
	Type              string   `json:"type"`
	Name              string   `json:"name"`
	ShortName         string   `json:"shortName"`
	Ticker            string   `json:"ticker"`
	ISIN              string   `json:"isin"`
	MaxOpenQuantity   float64  `json:"maxOpenQuantity"`
	CurrencyCode      string   `json:"currencyCode"`
	ExtendedHours     bool     `json:"extendedHours"`
	AddedOn           string   `json:"addedOn"`
	Exchange          exchange `json:"exchange,omitzero"`
}

type timeEvent struct {
	Type string    `json:"type"`
	Date time.Time `json:"date"`
}

type workingSchedule struct {
	ID         int64       `json:"id"`
	TimeEvents []timeEvent `json:"timeEvents"`
}

type exchange struct {
	ID               int64             `json:"id"`
	Name             string            `json:"name"`
	WorkingSchedules []workingSchedule `json:"workingSchedules"`
}

type meta struct {
	CreatedAt time.Time `json:"createdAt"`
}

type data struct {
	Exchanges   []exchange   `json:"exchanges"`
	Instruments []instrument `json:"instruments"`
}

type metadataFile struct {
	Meta meta `json:"meta"`
	Data data `json:"data"`
}

type searchInstrumentsInput struct {
	Query      string `json:"query" jsonschema:"A symbol (AAPL), ticker (AAPL_US_EQ), or ISIN (US0378331005) to match exactly, or part of a name. Case-insensitive."`
	ExactMatch bool   `json:"exactMatch,omitempty" jsonschema:"Only exact matches on symbol, ticker, or ISIN. Set it when the query is one of those."`
}

type searchInstrumentsOutput struct {
	Instruments []instrument `json:"instruments"`
	Total       int          `json:"total" jsonschema:"Total rows returned before being trimmed"`
	FromCache   bool         `json:"fromCache"`
}

var Search = mcpkit.Tool[searchInstrumentsInput, *searchInstrumentsOutput]{
	Def: &mcp.Tool{
		Name:        SearchInstrumentsToolName,
		Description: fmt.Sprintf("Search tradable instruments. Exact matches come first. Returns up to %d; if total is higher, narrow the query. Each result shows %d of its market's events, from the latest one before now, with times. The list can be up to a day old.", maxInstruments, maxTimeEvents),
	},
	TransformSchema: func(inputSchema *jsonschema.Schema, outputSchema *jsonschema.Schema) {
		query := inputSchema.Properties["query"]
		query.MinLength = new(1)

		exactMatch := inputSchema.Properties["exactMatch"]
		exactMatch.Default = json.RawMessage(jsontext.False.String())

		instr := outputSchema.Properties["instruments"]
		instr.Type = "array"
		instr.Types = nil

		ex := instr.Items.Properties["exchange"]

		ws := ex.Properties["workingSchedules"]
		ws.Type = "array"
		ws.Types = nil

		te := ws.Items.Properties["timeEvents"]
		te.Type = "array"
		te.Types = nil
	},
	Handler: func(ctx context.Context, req *mcp.CallToolRequest, input searchInstrumentsInput) (*mcp.CallToolResult, *searchInstrumentsOutput, error) {
		query := strings.ToLower(input.Query)
		fromCache := false
		var instrFile metadataFile
		cfg, err := config.Load()

		if err != nil {
			return nil, nil, fmt.Errorf("Search: %w", err)
		}

		path, err := os.UserConfigDir()

		if err != nil {
			return nil, nil, fmt.Errorf("Search: %w", err)
		}

		path = filepath.Join(path, config.Dirname, metadataFileName)

		stat, err := os.Stat(path)

		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, nil, fmt.Errorf("Search: %w", err)
		}

		if err == nil {
			isStale := time.Since(stat.ModTime()) >= 24*time.Hour

			if !isStale {
				file, err := os.ReadFile(path)

				if err != nil {
					return nil, nil, fmt.Errorf("Search: %w", err)
				}

				err = json.Unmarshal(file, &instrFile)

				if err != nil {
					return nil, nil, fmt.Errorf("Search: %w", err)
				}

				fromCache = true
			}
		}

		if len(instrFile.Data.Instruments) == 0 {
			creds, err := credentials.Get(cfg.Account)

			if err != nil {
				return nil, nil, fmt.Errorf("Search: %w", err)
			}

			instrumentsRes, err := request.Send[[]instrument](ctx, request.Config{
				Method: http.MethodGet,
				URL:    fmt.Sprintf("%s/%s", cfg.BaseURL(), getInstrumentsEndpoint),
				BasicAuth: &request.BasicAuth{
					Username: creds.Username,
					Password: creds.Password,
				},
				Timeout: 10 * time.Second,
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

				return nil, nil, fmt.Errorf("Search: %w", err)
			}

			exchangesRes, err := request.Send[[]exchange](ctx, request.Config{
				Method: http.MethodGet,
				URL:    fmt.Sprintf("%s/%s", cfg.BaseURL(), getExchangesMetadataEndpoint),
				BasicAuth: &request.BasicAuth{
					Username: creds.Username,
					Password: creds.Password,
				},
				Timeout: 10 * time.Second,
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

				return nil, nil, fmt.Errorf("Search: %w", err)
			}

			instrFile = metadataFile{
				Meta: meta{
					CreatedAt: time.Now(),
				},
				Data: data{
					Exchanges:   exchangesRes,
					Instruments: instrumentsRes,
				},
			}

			bytes, err := json.MarshalIndent(instrFile, "", "  ")

			if err != nil {
				return nil, nil, fmt.Errorf("Search: %w", err)
			}

			err = os.WriteFile(path, bytes, 0600)

			if err != nil {
				return nil, nil, fmt.Errorf("Search: %w", err)
			}
		}

		exactMatches := []instrument{}
		partialMatches := []instrument{}

		for _, inst := range instrFile.Data.Instruments {
			if strings.ToLower(inst.ISIN) == query || strings.ToLower(inst.ShortName) == query || strings.ToLower(inst.Ticker) == query {
				exactMatches = append(exactMatches, enrichOutput(inst, instrFile.Data.Exchanges))
			} else if !input.ExactMatch && strings.Contains(strings.ToLower(inst.Name), query) {
				partialMatches = append(partialMatches, enrichOutput(inst, instrFile.Data.Exchanges))
			}
		}

		mergedMatches := append(exactMatches, partialMatches...)

		return nil, &searchInstrumentsOutput{
			Instruments: mergedMatches[0:min(maxInstruments, len(mergedMatches))],
			Total:       len(mergedMatches),
			FromCache:   fromCache,
		}, nil
	},
}

func enrichOutput(inst instrument, exchanges []exchange) instrument {
	now := time.Now()

	for _, ex := range exchanges {
		for _, ws := range ex.WorkingSchedules {
			timeEvents := []timeEvent{}

			if inst.WorkingScheduleID == ws.ID {
				for teIndex, te := range ws.TimeEvents {
					if te.Date.After(now) {
						if teIndex > 0 && len(timeEvents) == 0 {
							timeEvents = append(timeEvents, ws.TimeEvents[teIndex-1])
						}

						timeEvents = append(timeEvents, te)
					}

					if len(timeEvents) >= maxTimeEvents {
						break
					}
				}

				ws.TimeEvents = timeEvents
				ex.WorkingSchedules = []workingSchedule{ws}
				inst.Exchange = ex

				return inst
			}
		}
	}

	return inst
}
