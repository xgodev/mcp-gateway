package local

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/repository/mcpserver/fake"
)

func serving(name, plugin string, queries ...entity.Query) *entity.McpServer {
	return &entity.McpServer{Namespace: "bus", Name: name, Generation: 3, Plugin: plugin, URL: "http://" + name, Type: entity.TypeREST, Queries: queries,
		Status: entity.Status{Ready: true, Reason: entity.ReasonRegistered, ObservedGeneration: 3}}
}

func repo() *fake.Repository {
	stale := serving("stale", "stock", entity.Query{Name: "old", Domain: "legacy"})
	stale.Status.ObservedGeneration = 2
	invalid := serving("invalid", "stock", entity.Query{Name: "bad", Domain: "broken"})
	invalid.Status.Ready = false
	return fake.New(
		serving("levels", "stock", entity.Query{Name: "stock_level", Domain: "stock"}, entity.Query{Name: "stock_moves", Domain: "moves"}),
		serving("ruptures", "stock", entity.Query{Name: "ruptures", Domain: "stock"}),
		serving("prices", "price", entity.Query{Name: "price_of", Domain: "price"}),
		stale, invalid,
	)
}

func TestListDomainsOfAPlugin(t *testing.T) {
	got, err := New(repo()).List(context.Background(), "stock", "")
	require.NoError(t, err)
	assert.Equal(t, &entity.Catalog{Domains: []string{"moves", "stock"}}, got)
}

func TestListQueriesOfADomain(t *testing.T) {
	got, err := New(repo()).List(context.Background(), "stock", "stock")
	require.NoError(t, err)
	assert.Equal(t, &entity.Catalog{Queries: []entity.Query{{Name: "ruptures", Domain: "stock"}, {Name: "stock_level", Domain: "stock"}}}, got)
}

func TestListNotFound(t *testing.T) {
	_, err := New(repo()).List(context.Background(), "finance", "")
	assert.True(t, errors.IsNotFound(err), "unknown plugin: %v", err)
	_, err = New(repo()).List(context.Background(), "stock", "legacy")
	assert.True(t, errors.IsNotFound(err), "domain only in a stale registration: %v", err)
}

func TestListIgnoresAnMcpRegistration(t *testing.T) {
	docs := serving("docs", "docs", entity.Query{Name: "search", Domain: "docs"})
	docs.Type = entity.TypeMCP
	_, err := New(fake.New(docs)).List(context.Background(), "docs", "")
	assert.True(t, errors.IsNotFound(err), "%v", err)
}
