// Package reconciler is the only door of app gw-controller: a job that runs
// until SIGTERM, reconciling while this replica leads.
package reconciler

import (
	"context"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/leadership/elector"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/mcpserver/reconciler"
)

// Handler runs the reconciler under leader election.
type Handler struct {
	elector    elector.Service
	reconciler reconciler.Service
}

// New provides the handler.
// @Provide(index=0)
func New(e elector.Service, r reconciler.Service) *Handler {
	return &Handler{elector: e, reconciler: r}
}

// Run reconciles the McpServer status while this replica leads; it
// returns nil on SIGTERM and an error when the leadership is lost, so the pod
// restarts and campaigns again.
// @Job(app=gw-controller)
func (h *Handler) Run(ctx context.Context) error {
	return h.elector.Lead(ctx, h.reconciler.Run)
}
