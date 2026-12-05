// Package validator judges the McpServer registrations as a whole.
package validator

import (
	"context"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// Service validates every registration against the others.
type Service interface {
	// Validate returns the status of each registration, keyed by Key(). The
	// oldest valid registration keeps a plugin or a query name; a later
	// one that repeats it is not ready.
	Validate(ctx context.Context, all []*entity.McpServer) map[string]entity.Status
}
