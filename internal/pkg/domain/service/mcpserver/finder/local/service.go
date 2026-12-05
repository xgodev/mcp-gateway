// Package local finds the serving registration in the cache.
package local

import (
	"context"

	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/repository/mcpserver"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/mcpserver/finder"
)

type service struct {
	repo mcpserver.Repository
}

// New provides the finder.
// @Provide(index=0)
func New(repo mcpserver.Repository) finder.Service {
	return &service{repo: repo}
}

func (s *service) Find(ctx context.Context, plugin string) (*entity.McpServer, error) {
	all, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, ms := range all {
		if ms.Plugin == plugin && ms.Serving() {
			return ms, nil
		}
	}
	return nil, errors.NotFoundf("plugin %q is not registered", plugin)
}
