// Package mcpserver holds the contract of the McpServer store.
package mcpserver

import (
	"context"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// Repository reads the McpServer registrations from a cache kept in
// sync with the cluster, and writes their status.
type Repository interface {
	// List returns every registration in the cache, ready or not.
	List(ctx context.Context) ([]*entity.McpServer, error)
	// UpdateStatus writes bs.Status on the registration bs.Key(); a
	// registration that no longer exists is a NotFound.
	UpdateStatus(ctx context.Context, bs *entity.McpServer) error
	// Changes receives a signal after the cache changes; signals coalesce,
	// so a reader re-lists instead of counting them.
	Changes() <-chan struct{}
}
