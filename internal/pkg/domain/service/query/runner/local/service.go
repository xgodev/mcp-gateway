// Package local runs a query found in the registrations in the cache.
package local

import (
	"context"

	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/repository/mcpserver"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/query/forwarder"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/query/runner"
)

type service struct {
	repo      mcpserver.Repository
	forwarder forwarder.Service
}

// New provides the runner.
// @Provide(index=0)
func New(repo mcpserver.Repository, fw forwarder.Service) runner.Service {
	return &service{repo: repo, forwarder: fw}
}

func (s *service) Run(ctx context.Context, plugin, name string, params map[string]any) ([]byte, error) {
	all, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, bs := range all {
		if bs.Plugin != plugin || bs.Type != entity.TypeREST || !bs.Serving() {
			continue
		}
		for _, q := range bs.Queries {
			if q.Name != name {
				continue
			}
			if err := check(q, params); err != nil {
				return nil, err
			}
			return s.forwarder.Forward(ctx, name, build(bs.URL, q, params))
		}
	}
	return nil, errors.NotFoundf("plugin %q has no query %q; call list_queries", plugin, name)
}

// check refuses a missing required param and a param the query does not take.
func check(q entity.Query, params map[string]any) error {
	known := map[string]bool{}
	for _, p := range q.Params {
		known[p.Name] = true
		if _, ok := params[p.Name]; p.Required && !ok {
			return errors.BadRequestf("query %q needs param %q", q.Name, p.Name)
		}
	}
	for k := range params {
		if !known[k] {
			return errors.BadRequestf("query %q takes no param %q", q.Name, k)
		}
	}
	return nil
}
