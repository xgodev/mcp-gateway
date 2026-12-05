// Package local lists the catalog from the registrations in the cache.
package local

import (
	"context"
	"sort"

	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/repository/mcpserver"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/query/lister"
)

type service struct {
	repo mcpserver.Repository
}

// New provides the lister.
// @Provide(index=0)
func New(repo mcpserver.Repository) lister.Service {
	return &service{repo: repo}
}

func (s *service) List(ctx context.Context, plugin, domain string) (*entity.Catalog, error) {
	all, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	domains := map[string]bool{}
	var queries []entity.Query
	for _, bs := range all {
		if bs.Plugin != plugin || bs.Type != entity.TypeREST || !bs.Serving() {
			continue
		}
		for _, q := range bs.Queries {
			domains[q.Domain] = true
			if q.Domain == domain {
				queries = append(queries, q)
			}
		}
	}
	if len(domains) == 0 {
		return nil, errors.NotFoundf("plugin %q serves no query", plugin)
	}
	if domain == "" {
		out := make([]string, 0, len(domains))
		for d := range domains {
			out = append(out, d)
		}
		sort.Strings(out)
		return &entity.Catalog{Domains: out}, nil
	}
	if len(queries) == 0 {
		return nil, errors.NotFoundf("plugin %q has no domain %q", plugin, domain)
	}
	sort.Slice(queries, func(i, j int) bool { return queries[i].Name < queries[j].Name })
	return &entity.Catalog{Queries: queries}, nil
}
