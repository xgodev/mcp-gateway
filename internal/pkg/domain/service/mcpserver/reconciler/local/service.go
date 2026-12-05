// Package local reconciles the registrations in process.
package local

import (
	"context"
	"time"

	"github.com/xgodev/boost/model/errors"
	"github.com/xgodev/boost/wrapper/log"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/repository/mcpserver"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/mcpserver/reconciler"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/mcpserver/validator"
)

type service struct {
	repo      mcpserver.Repository
	validator validator.Service
	resync    time.Duration
}

// New provides the in-process reconciler.
// @Provide(index=0)
func New(repo mcpserver.Repository, v validator.Service, o *Options) reconciler.Service {
	resync := o.Resync
	if resync <= 0 {
		resync = 5 * time.Minute
	}
	return &service{repo: repo, validator: v, resync: resync}
}

func (s *service) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.resync)
	defer ticker.Stop()
	for {
		s.reconcile(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-s.repo.Changes():
		case <-ticker.C:
		}
	}
}

// reconcile writes every status that differs from the validator's verdict.
// Failures are logged and retried on the next change or resync.
func (s *service) reconcile(ctx context.Context) {
	logger := log.FromContext(ctx)
	all, err := s.repo.List(ctx)
	if err != nil {
		logger.Errorf("listing mcpservers: %v", err)
		return
	}
	verdicts := s.validator.Validate(ctx, all)
	for _, bs := range all {
		want, ok := verdicts[bs.Key()]
		if !ok || want == bs.Status {
			continue
		}
		bs.Status = want
		if err := s.repo.UpdateStatus(ctx, bs); err != nil && !errors.IsNotFound(err) {
			logger.Errorf("updating status of mcpserver %s: %v", bs.Key(), err)
		}
	}
}
