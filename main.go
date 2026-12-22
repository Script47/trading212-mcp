package main

import (
	"log"
	"trading212-mcp/internal/config"
	"trading212-mcp/internal/history"
	"trading212-mcp/internal/order"
	"trading212-mcp/internal/portfolio"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit"
)

var (
	version = "dev"
)

func main() {
	kit := mcpkit.Kit{
		Server: mcpkit.ServerConfig{
			Implementation: &mcp.Implementation{
				Name:    "trading212-mcp",
				Version: version,
			},
			Options: &mcp.ServerOptions{},
		},

		Tools: []mcpkit.Registrar{
			config.Configure,
			portfolio.Get,
			order.GetAllPending,
			order.GetPending,
			order.PlaceMarket,
			order.PlaceLimit,
			order.CancelPending,
			history.GetOrders,
		},
	}

	err := kit.Run()

	if err != nil {
		log.Fatalln(err)
	}
}
