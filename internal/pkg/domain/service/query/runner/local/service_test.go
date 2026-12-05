package local

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/repository/mcpserver/fake"
	fwfake "github.com/xgodev/mcp-gateway/internal/pkg/domain/service/query/forwarder/fake"
)

func repo() *fake.Repository {
	levels := &entity.McpServer{Namespace: "bus", Name: "levels", Generation: 1, Plugin: "stock", URL: "http://srv-stock", Type: entity.TypeREST,
		Queries: []entity.Query{{Name: "stock_level", Domain: "stock", Params: []entity.Param{{Name: "sku", Type: "string", Required: true}, {Name: "store", Type: "string"}}}},
		Status:  entity.Status{Ready: true, ObservedGeneration: 1}}
	prices := &entity.McpServer{Namespace: "bus", Name: "prices", Generation: 1, Plugin: "price", URL: "http://srv-price", Type: entity.TypeREST,
		Queries: []entity.Query{{Name: "price_of", Domain: "price"}}, Status: entity.Status{Ready: true, ObservedGeneration: 1}}
	return fake.New(levels, prices)
}

func TestRunForwardsToTheOwner(t *testing.T) {
	fw := &fwfake.Service{Body: []byte(`{"quantity":3}`)}
	got, err := New(repo(), fw).Run(context.Background(), "stock", "stock_level", map[string]any{"sku": "123"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"quantity":3}`, string(got))
	assert.Equal(t, []fwfake.Call{{Name: "stock_level", Call: entity.Call{Method: "POST", URL: "http://srv-stock/queries/stock_level",
		Header: map[string]string{}, Body: map[string]any{"sku": "123"}}}}, fw.Calls)
}

func TestRunRejects(t *testing.T) {
	cases := []struct {
		name, plugin, query string
		params              map[string]any
		is                  func(error) bool
	}{
		{"query of another plugin", "stock", "price_of", nil, errors.IsNotFound},
		{"unknown query", "stock", "nope", nil, errors.IsNotFound},
		{"missing required param", "stock", "stock_level", map[string]any{"store": "1"}, errors.IsBadRequest},
		{"unknown param", "stock", "stock_level", map[string]any{"sku": "1", "color": "red"}, errors.IsBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fw := &fwfake.Service{}
			_, err := New(repo(), fw).Run(context.Background(), tc.plugin, tc.query, tc.params)
			assert.True(t, tc.is(err), "got %v", err)
			assert.Empty(t, fw.Calls)
		})
	}
}

func TestRunIgnoresAnMcpRegistration(t *testing.T) {
	docs := &entity.McpServer{Namespace: "ai", Name: "docs", Generation: 1, Plugin: "docs", URL: "http://srv-docs/mcp", Type: entity.TypeMCP,
		Queries: []entity.Query{{Name: "search", Domain: "docs"}}, Status: entity.Status{Ready: true, ObservedGeneration: 1}}
	fw := &fwfake.Service{}
	_, err := New(fake.New(docs), fw).Run(context.Background(), "docs", "search", nil)
	assert.True(t, errors.IsNotFound(err), "%v", err)
	assert.Empty(t, fw.Calls)
}
