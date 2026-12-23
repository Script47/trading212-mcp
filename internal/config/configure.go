package config

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit"
	"github.com/script47/mcpkit/elicit"
)

const (
	ConfigureToolName = "configure"
)

type configureInput struct {
}

type configureAnswer struct {
	Configuration
	SpendLimitAmount float64 `json:"spend_limit_amount"`
}

var (
	Configure = mcpkit.Tool[configureInput, *Configuration]{
		Def: &mcp.Tool{
			Name:        ConfigureToolName,
			Description: "Allow the user to set app config via elicitation.",
		},
		Handler: func(ctx context.Context, req *mcp.CallToolRequest, input configureInput) (*mcp.CallToolResult, *Configuration, error) {
			cfg, err := Load()

			if err != nil {
				if errors.Is(err, ErrNotConfigured) {
					cfg = New()
				} else {
					return nil, nil, fmt.Errorf("Configure: %w", err)
				}
			}

			form := elicit.Form{
				ID:      "configure",
				Message: "Configure your trading settings",
				Fields: []elicit.Field{
					{
						Name: "account",
						Def: elicit.Select{
							Title:       "Account",
							Description: "The account to trade with.",
							Options: []elicit.Option{
								{
									Label: "Demo",
									Value: accountDemo,
								},
							},
							Default: accountDemo,
						},
						Required: true,
					},
					{
						Name: "spend_limit_amount",
						Def: elicit.Float{
							Title:       "Spend Limit",
							Description: "The maximum spend limit.",
							Min:         new(1.0),
							Max:         new(50000.00),
							Default:     new(float64(cfg.SpendLimitAmount) / 100),
						},
						Required: true,
					},
					{
						Name: "spend_limit_enabled",
						Def: elicit.Boolean{
							Title:   "Enable Spend Limit",
							Default: cfg.SpendLimitEnabled,
						},
						Required: true,
					},
				},
			}

			configureResponse := req.Params.InputResponses[form.ID]

			// no response so prompt them with the form
			if configureResponse == nil {
				ask, err := form.Ask()

				if err != nil {
					return nil, nil, fmt.Errorf("Configure: %w", err)
				}

				return &mcp.CallToolResult{
					InputRequests: ask,
				}, nil, nil
			}

			answer, err := form.Answer[configureAnswer](configureResponse)

			if err != nil {
				if errors.Is(err, elicit.ErrInvalidAnswer) {
					return &mcp.CallToolResult{
						Content: []mcp.Content{
							&mcp.TextContent{
								Text: err.Error(),
							},
						},
						IsError: true,
					}, nil, nil
				} else if errors.Is(err, elicit.ErrUnexpectedAction) {
					return &mcp.CallToolResult{
						Content: []mcp.Content{
							&mcp.TextContent{
								Text: err.Error(),
							},
						},
						IsError: true,
					}, nil, nil
				}

				return nil, nil, fmt.Errorf("Configure: %w", err)
			}

			cfg.Account = answer.Account
			cfg.SpendLimitAmount = int(math.Round(answer.SpendLimitAmount * 100))
			cfg.SpendLimitEnabled = answer.SpendLimitEnabled

			err = cfg.Save()

			if err != nil {
				return nil, cfg, err
			}

			return nil, cfg, nil
		},
	}
)
