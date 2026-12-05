// Package fake is an in-memory mcpserver.Repository for tests.
package fake

import (
	"context"
	"sync"

	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// Repository keeps registrations in memory and records status writes.
type Repository struct {
	mu      sync.Mutex
	items   map[string]*entity.McpServer
	changes chan struct{}
	// Updates receives each registration whose status was written.
	Updates chan *entity.McpServer
	listErr error
}

// SetListErr makes List fail with err until it is set to nil.
func (r *Repository) SetListErr(err error) {
	r.mu.Lock()
	r.listErr = err
	r.mu.Unlock()
}

// New returns a repository holding items.
func New(items ...*entity.McpServer) *Repository {
	r := &Repository{items: map[string]*entity.McpServer{}, changes: make(chan struct{}, 1), Updates: make(chan *entity.McpServer, 64)}
	for _, it := range items {
		r.items[it.Key()] = it
	}
	return r
}

// Put stores bs and signals a change.
func (r *Repository) Put(bs *entity.McpServer) {
	r.mu.Lock()
	r.items[bs.Key()] = bs
	r.mu.Unlock()
	select {
	case r.changes <- struct{}{}:
	default:
	}
}

// List returns copies of the stored registrations.
func (r *Repository) List(context.Context) ([]*entity.McpServer, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.listErr != nil {
		return nil, r.listErr
	}
	out := make([]*entity.McpServer, 0, len(r.items))
	for _, it := range r.items {
		c := *it
		out = append(out, &c)
	}
	return out, nil
}

// UpdateStatus stores bs.Status; a missing registration is a NotFound.
func (r *Repository) UpdateStatus(_ context.Context, bs *entity.McpServer) error {
	r.mu.Lock()
	it, ok := r.items[bs.Key()]
	if ok {
		it.Status = bs.Status
	}
	r.mu.Unlock()
	if !ok {
		return errors.NotFoundf("mcpserver %s", bs.Key())
	}
	c := *bs
	r.Updates <- &c
	return nil
}

// Changes signals after Put.
func (r *Repository) Changes() <-chan struct{} { return r.changes }
