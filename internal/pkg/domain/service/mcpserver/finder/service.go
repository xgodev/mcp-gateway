// Package finder finds the registration that serves a plugin.
package finder

import (
	"context"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// Service finds the registration gw-mcp serves for a plugin.
type Service interface {
	// Find returns the serving registration of plugin; none is a NotFound.
	Find(ctx context.Context, plugin string) (*entity.McpServer, error)
}
