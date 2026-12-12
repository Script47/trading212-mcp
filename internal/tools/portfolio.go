package tools

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"strings"
// 	"trading212-mcp/internal/credentials"
// 	"trading212-mcp/internal/request"
// 	"trading212-mcp/internal/trading212"

// 	"github.com/google/jsonschema-go/jsonschema"
// 	"github.com/modelcontextprotocol/go-sdk/mcp"
// )

// type account string

// const (
// 	trading212Invest account = "t212-invest"
// 	trading212ISA    account = "t212-isa"
// 	all              account = "all"
// )

// func accountsList() []string {
// 	return []string{string(trading212Invest), string(trading212ISA), string(all)}
// }

// type getPortfolioInput struct {
// 	Account account `json:"account"`
// }

// type Portfolio struct{}

// func (p Portfolio) Definition() ([]*mcp.Tool, error) {
// 	inputSchema, err := jsonschema.For[getPortfolioInput](nil)
// 	if err != nil {
// 		return nil, err
// 	}
// 	inputSchema.Properties["account"].Description = "Which account's portfolio to fetch from."

// 	accounts := []any{}

// 	for _, a := range accountsList() {
// 		accounts = append(accounts, any(a))
// 	}

// 	inputSchema.Properties["account"].Enum = accounts

// 	return []*mcp.Tool{
// 		{
// 			Name:        "get-portfolio",
// 			Description: "Get the portfolio for specified or all linked accounts.",
// 			InputSchema: inputSchema,
// 		},
// 	}, nil
// }

// func (p Portfolio) Register(server *mcp.Server) error {
// 	defs, err := p.Definition()

// 	if err != nil {
// 		return err
// 	}

// 	for _, def := range defs {
// 		mcp.AddTool(server, def, p.handle)
// 	}

// 	return nil
// }

// func (p Portfolio) handle(ctx context.Context, req *mcp.CallToolRequest, input getPortfolioInput) (*mcp.CallToolResult, any, error) {
// 	var resp any

// 	if input.Account == all {
// 		combinedPortfolio := map[string]any{}

// 		for _, a := range []account{trading212Invest, trading212ISA} {
// 			out, err := getPortfolio(ctx, a)

// 			if err != nil {
// 				combinedPortfolio[string(a)] = err.Error()
// 			} else {
// 				combinedPortfolio[string(a)] = out
// 			}
// 		}

// 		resp = combinedPortfolio
// 	} else {
// 		portfolioResp, err := getPortfolio(ctx, input.Account)

// 		if err != nil {
// 			return nil, nil, err
// 		}

// 		resp = portfolioResp
// 	}

// 	jsonResp, err := json.Marshal(resp)

// 	if err != nil {
// 		return nil, nil, fmt.Errorf("failed to marshal response: %w", err)
// 	}

// 	return &mcp.CallToolResult{
// 		Content: []mcp.Content{
// 			&mcp.TextContent{Text: string(jsonResp)},
// 		},
// 	}, nil, nil
// }

// func getPortfolio(ctx context.Context, account account) (trading212.Portfolio, error) {
// 	switch account {
// 	case trading212Invest, trading212ISA:
// 		creds, err := credentials.Get(string(account))

// 		if err != nil {
// 			return trading212.Portfolio{}, err
// 		}

// 		p, err := trading212.GetPortfolio(ctx, request.BasicAuth{
// 			Username: creds.Username,
// 			Password: creds.Password,
// 		})

// 		if err != nil {
// 			return trading212.Portfolio{}, fmt.Errorf(
// 				"failed to fetch portfolio: %w",
// 				err,
// 			)
// 		}

// 		return p, nil

// 	default:
// 		return trading212.Portfolio{}, fmt.Errorf(
// 			"unsupported account type: %s. expected one of %s",
// 			account,
// 			strings.Join(accountsList(), ","),
// 		)
// 	}
// }
