package config

import (
	"context"
	"errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit"
)

type configureInput struct {
}

var (
	Configure = mcpkit.Tool[configureInput, *Configuration]{
		Def: &mcp.Tool{
			Name:        "configure",
			Description: "Allow the user to set app config via elicitation.",
		},
		Handler: func(ctx context.Context, req *mcp.CallToolRequest, input configureInput) (*mcp.CallToolResult, *Configuration, error) {
			configureResponse := req.Params.InputResponses["configure"]

			if configureResponse == nil {
				return &mcp.CallToolResult{
					InputRequests: mcp.InputRequestMap{
						"configure": &mcp.ElicitParams{
							Mode:    "form",
							Message: "Enter the maximum spend limit.",
							RequestedSchema: map[string]any{
								"type": "object",
								"properties": map[string]any{
									"spend_limit": map[string]any{
										"type":        "number",
										"title":       "Spend Limit",
										"description": "The maximum spend limit.",
										"minimum":     1,
									},
								},
								"required": []string{"spend_limit"},
							},
						},
					},
				}, nil, nil
			}

			cfg, err := Load()

			if err != nil && !errors.Is(err, ErrNotConfigured) {
				return nil, nil, fmt.Errorf("failed to load config: %w", err)
			}

			configureElicitResult, asserted := configureResponse.(*mcp.ElicitResult)

			if !asserted {
				return nil, cfg, fmt.Errorf("failed to assert to elicitation result")
			}

			if configureElicitResult.Action != "accept" {
				return &mcp.CallToolResult{
					Content: []mcp.Content{
						&mcp.TextContent{
							Text: fmt.Sprintf("elicitation expected 'accept' received '%s'", configureElicitResult.Action),
						},
					},
				}, cfg, nil
			}

			cfg.SpendLimit = int(configureElicitResult.Content["spend_limit"].(float64) * 100)

			err = save(cfg)

			if err != nil {
				return nil, cfg, err
			}

			return nil, cfg, nil
		},
	}
)
