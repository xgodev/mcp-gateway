// Package local lists the catalog from the registrations in the cache.
package local

import (
	"context"
	"slices"
	"sort"
	"strings"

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

func (s *service) Domains(ctx context.Context, plugin string) ([]entity.Domain, error) {
	served, err := s.served(ctx, plugin)
	if err != nil {
		return nil, err
	}
	texts := map[string][]string{}
	for _, ms := range served {
		if !slices.Contains(texts[ms.Domain], ms.Description) {
			texts[ms.Domain] = append(texts[ms.Domain], ms.Description)
		}
	}
	out := make([]entity.Domain, 0, len(texts))
	for name, t := range texts {
		sort.Strings(t)
		out = append(out, entity.Domain{Name: name, Description: strings.Join(t, "; ")})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s *service) List(ctx context.Context, plugin, domain string) ([]entity.Query, error) {
	if domain == "" {
		return nil, errors.BadRequestf("domain is required; the domains are in the description of list_queries")
	}
	served, err := s.served(ctx, plugin)
	if err != nil {
		return nil, err
	}
	var out []entity.Query
	for _, ms := range served {
		if ms.Domain == domain {
			out = append(out, ms.Queries...)
		}
	}
	if len(out) == 0 {
		return nil, errors.NotFoundf("plugin %q has no domain %q", plugin, domain)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// served returns the type rest registrations gw-mcp serves for plugin, or a
// NotFound when they have no query.
func (s *service) served(ctx context.Context, plugin string) ([]*entity.McpServer, error) {
	all, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []*entity.McpServer
	for _, ms := range all {
		if ms.Plugin == plugin && ms.Type == entity.TypeREST && ms.Serving() && len(ms.Queries) > 0 {
			out = append(out, ms)
		}
	}
	if len(out) == 0 {
		return nil, errors.NotFoundf("plugin %q serves no query", plugin)
	}
	return out, nil
}
