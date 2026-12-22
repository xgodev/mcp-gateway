// Package lister tells what a plugin can be asked.
package lister

import (
	"context"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// Service lists what a plugin serves.
type Service interface {
	// Domains returns every domain of plugin with what it has, by name. A
	// plugin that serves nothing is a NotFound.
	Domains(ctx context.Context, plugin string) ([]entity.Domain, error)
	// List returns the queries of a domain of plugin, by name. A plugin or
	// domain with nothing served is a NotFound, and no domain a BadRequest.
	List(ctx context.Context, plugin, domain string) ([]entity.Query, error)
}
