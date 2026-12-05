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

func reg(name, plugin string, typ entity.Type, ready bool) *entity.McpServer {
	return &entity.McpServer{Namespace: "ai", Name: name, Generation: 2, Plugin: plugin, URL: "http://" + name, Type: typ,
		Status: entity.Status{Ready: ready, ObservedGeneration: 2}}
}

func TestFindReturnsTheServingRegistration(t *testing.T) {
	repo := fake.New(reg("old", "docs", entity.TypeMCP, false), reg("srv-docs", "docs", entity.TypeMCP, true), reg("srv-stock", "stock", entity.TypeREST, true))
	got, err := New(repo).Find(context.Background(), "docs")
	require.NoError(t, err)
	assert.Equal(t, "ai/srv-docs", got.Key())
}

func TestFindWithoutAServingRegistrationIsNotFound(t *testing.T) {
	repo := fake.New(reg("old", "docs", entity.TypeMCP, false))
	_, err := New(repo).Find(context.Background(), "docs")
	assert.True(t, errors.IsNotFound(err), "%v", err)
}

func TestFindPassesListErrors(t *testing.T) {
	repo := fake.New()
	repo.SetListErr(errors.Internalf("cache down"))
	_, err := New(repo).Find(context.Background(), "docs")
	assert.True(t, errors.IsInternal(err), "%v", err)
}
