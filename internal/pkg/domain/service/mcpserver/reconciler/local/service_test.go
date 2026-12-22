package local

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/repository/mcpserver/fake"
	validator "github.com/xgodev/mcp-gateway/internal/pkg/domain/service/mcpserver/validator/local"
)

func reg(name, url string) *entity.McpServer {
	return &entity.McpServer{Namespace: "bus", Name: name, Generation: 1, Plugin: name, Domain: "stock", Description: "what each store has", URL: url, Type: entity.TypeREST, Queries: []entity.Query{{Name: name}}}
}

func next(t *testing.T, ch <-chan *entity.McpServer) *entity.McpServer {
	t.Helper()
	select {
	case bs := <-ch:
		return bs
	case <-time.After(5 * time.Second):
		t.Fatal("no status update")
		return nil
	}
}

func TestRunWritesStatusOnStartAndOnChange(t *testing.T) {
	repo := fake.New(reg("a", "http://a"))
	svc := New(repo, validator.New(), &Options{Resync: time.Hour})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()

	got := next(t, repo.Updates)
	assert.Equal(t, "bus/a", got.Key())
	assert.True(t, got.Status.Ready)
	assert.Equal(t, entity.ReasonRegistered, got.Status.Reason)

	repo.Put(reg("b", "bad"))
	got = next(t, repo.Updates)
	assert.Equal(t, "bus/b", got.Key())
	assert.Equal(t, entity.ReasonInvalidURL, got.Status.Reason)

	cancel()
	require.NoError(t, <-done)
	assert.Empty(t, repo.Updates, "a status already current is not written again")
}

func TestRunResyncsAndSurvivesListErrors(t *testing.T) {
	repo := fake.New(reg("a", "http://a"))
	repo.SetListErr(errors.Internalf("api down"))
	svc := New(repo, validator.New(), &Options{Resync: 10 * time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- svc.Run(ctx) }()

	time.Sleep(50 * time.Millisecond)
	assert.Empty(t, repo.Updates)
	repo.SetListErr(nil) // no change signal: only the resync can pick it up
	got := next(t, repo.Updates)
	assert.True(t, got.Status.Ready)
	cancel()
	require.NoError(t, <-done)
}
