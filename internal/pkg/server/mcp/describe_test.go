package mcp

import (
	"context"
	"net/http/httptest"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	mcpserver "github.com/xgodev/boost/factory/contrib/modelcontextprotocol/go-sdk/v1/server"
	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// catalogs answers the domains of each plugin.
type catalogs map[string][]entity.Domain

func (c catalogs) Domains(_ context.Context, plugin string) ([]entity.Domain, error) {
	if d, ok := c[plugin]; ok {
		return d, nil
	}
	return nil, errors.NotFoundf("plugin %q", plugin)
}

func (c catalogs) List(context.Context, string, string) ([]entity.Query, error) { return nil, nil }

// connect serves two tools described by c and connects a client to path.
func connect(t *testing.T, url, path string) *sdk.ClientSession {
	t.Helper()
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "0"}, nil).
		Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: url + path, DisableStandaloneSSE: true}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func serve(t *testing.T, c catalogs) string {
	t.Helper()
	srv, err := mcpserver.NewServerWithOptions(context.Background(), &mcpserver.Options{Name: "gw", Version: "0", Transport: mcpserver.TransportHTTP, Stateless: true})
	require.NoError(t, err)
	noop := func(context.Context, *sdk.CallToolRequest, struct{}) (*sdk.CallToolResult, struct{}, error) {
		return nil, struct{}{}, nil
	}
	sdk.AddTool(srv.Instance(), &sdk.Tool{Name: ListQueriesTool, Description: "Lists the queries."}, noop)
	sdk.AddTool(srv.Instance(), &sdk.Tool{Name: "run_query", Description: "Runs one query."}, noop)
	srv.Instance().AddReceivingMiddleware(Describe(c))
	hs := httptest.NewServer(srv.Handler())
	t.Cleanup(hs.Close)
	return hs.URL
}

func descriptions(t *testing.T, cs *sdk.ClientSession) map[string]string {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	require.NoError(t, err)
	out := map[string]string{}
	for _, tool := range res.Tools {
		out[tool.Name] = tool.Description
	}
	return out
}

func TestConnectingTellsWhatThePluginHas(t *testing.T) {
	url := serve(t, catalogs{
		"shop":    {{Name: "orders", Description: "customer orders and their status"}, {Name: "price", Description: "price of a product"}},
		"finance": {{Name: "bills", Description: "bills to pay"}},
	})
	shop := connect(t, url, "/shop")
	finance := connect(t, url, "/finance")

	const inShop = "- orders: customer orders and their status\n- price: price of a product"
	assert.Contains(t, shop.InitializeResult().Instructions, inShop)
	assert.NotContains(t, shop.InitializeResult().Instructions, "bills")
	assert.Contains(t, finance.InitializeResult().Instructions, "- bills: bills to pay")

	for range 2 { // a second listing must not pile the text up
		got := descriptions(t, shop)
		assert.Equal(t, "Lists the queries.\nDomains:\n"+inShop, got[ListQueriesTool])
		assert.Equal(t, "Runs one query.", got["run_query"])
	}
	assert.Equal(t, "Lists the queries.\nDomains:\n- bills: bills to pay", descriptions(t, finance)[ListQueriesTool])
}
