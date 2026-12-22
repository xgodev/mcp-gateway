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

// serving is a registration gw-mcp serves, with one query per name.
func serving(name, plugin, domain, description string, queries ...string) *entity.McpServer {
	ms := &entity.McpServer{Namespace: "bus", Name: name, Generation: 3, Plugin: plugin, Domain: domain, Description: description,
		URL: "http://" + name, Type: entity.TypeREST,
		Status: entity.Status{Ready: true, Reason: entity.ReasonRegistered, ObservedGeneration: 3}}
	for _, q := range queries {
		ms.Queries = append(ms.Queries, entity.Query{Name: q})
	}
	return ms
}

func repo() *fake.Repository {
	stale := serving("stale", "shop", "legacy", "old things", "old")
	stale.Status.ObservedGeneration = 2
	invalid := serving("invalid", "shop", "broken", "bad things", "bad")
	invalid.Status.Ready = false
	return fake.New(
		serving("levels", "shop", "stock", "how much each store has", "stock_level"),
		serving("ruptures", "shop", "stock", "what ran out", "ruptures"),
		serving("moves", "shop", "moves", "what came in and went out", "stock_moves"),
		serving("prices", "price", "price", "price of a product", "price_of"),
		stale, invalid,
	)
}

func TestDomainsTellWhatEachHas(t *testing.T) {
	got, err := New(repo()).Domains(context.Background(), "shop")
	require.NoError(t, err)
	assert.Equal(t, []entity.Domain{
		{Name: "moves", Description: "what came in and went out"},
		{Name: "stock", Description: "how much each store has; what ran out"},
	}, got)
}

func TestListQueriesOfADomain(t *testing.T) {
	got, err := New(repo()).List(context.Background(), "shop", "stock")
	require.NoError(t, err)
	assert.Equal(t, []entity.Query{{Name: "ruptures"}, {Name: "stock_level"}}, got)
}

func TestListWithoutADomainIsBadRequest(t *testing.T) {
	_, err := New(repo()).List(context.Background(), "shop", "")
	assert.True(t, errors.IsBadRequest(err), "%v", err)
}

func TestNotFound(t *testing.T) {
	_, err := New(repo()).Domains(context.Background(), "finance")
	assert.True(t, errors.IsNotFound(err), "unknown plugin: %v", err)
	_, err = New(repo()).List(context.Background(), "shop", "legacy")
	assert.True(t, errors.IsNotFound(err), "domain only in a stale registration: %v", err)
}

func TestAnMcpRegistrationHasNoDomains(t *testing.T) {
	docs := serving("docs", "docs", "docs", "the docs", "search")
	docs.Type = entity.TypeMCP
	_, err := New(fake.New(docs)).Domains(context.Background(), "docs")
	assert.True(t, errors.IsNotFound(err), "%v", err)
}
