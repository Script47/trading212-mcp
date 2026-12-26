package main

import (
	"log"
	"trading212-mcp/internal/config"
	"trading212-mcp/internal/history"
	"trading212-mcp/internal/instruments"
	"trading212-mcp/internal/order"
	"trading212-mcp/internal/portfolio"
	"trading212-mcp/internal/server"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/script47/mcpkit"
)

func main() {
	kit := mcpkit.Kit{
		Server: mcpkit.ServerConfig{
			Implementation: &mcp.Implementation{
				Name:    "trading212-mcp",
				Version: server.Version,
			},
			Options: &mcp.ServerOptions{},
		},

		Tools: []mcpkit.Registrar{
			server.GetInfo,
			config.Configure,
			portfolio.Get,
			order.GetAllPending,
			order.GetPending,
			order.PlaceMarket,
			order.PlaceLimit,
			order.PlaceStop,
			order.PlaceStopLimit,
			order.CancelPending,
			history.GetOrders,
			instruments.Search,
		},
	}

	err := kit.Run()

	if err != nil {
		log.Fatalln(err)
	}
}
