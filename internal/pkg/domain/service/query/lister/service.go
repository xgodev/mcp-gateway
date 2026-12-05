// Package lister tells what a plugin can be asked.
package lister

import (
	"context"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// Service lists the catalog of a plugin.
type Service interface {
	// List returns the domains of plugin when domain is empty, else the
	// queries of that domain. A plugin or domain with nothing served is a
	// NotFound.
	List(ctx context.Context, plugin, domain string) (*entity.Catalog, error)
}
