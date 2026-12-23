package server

import (
	"context"
	"errors"
	"fmt"
	"trading212-mcp/internal/config"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit"
)

var Version = "dev"

type getServerInfoInput struct {
}

type getServerInfoOutput struct {
	Configuration *config.Configuration `json:"configuration,omitzero"`
	Version       string                `json:"version" jsonschema:"MCP server version"`
}

var GetInfo = mcpkit.Tool[getServerInfoInput, *getServerInfoOutput]{
	Def: &mcp.Tool{
		Name:        "get-server-info",
		Description: fmt.Sprintf("Get the user configuration and MCP server version. If %q has not been run %q will be omitted. %q is in pence.", config.ConfigureToolName, "configuration", "configuration.spend_limit_amount"),
	},
	Handler: func(_ context.Context, req *mcp.CallToolRequest, input getServerInfoInput) (result *mcp.CallToolResult, output *getServerInfoOutput, _ error) {
		cfg, err := config.Load()

		if err != nil {
			if !errors.Is(err, config.ErrNotConfigured) {
				return nil, nil, err
			}
		}

		return nil, &getServerInfoOutput{
			Configuration: cfg,
			Version:       Version,
		}, nil
	},
}
