// Package fake is a forwarder.Service for tests.
package fake

import (
	"context"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// Call is one forwarded query.
type Call struct {
	Name string
	Call entity.Call
}

// Service records the calls and answers Body, Err.
type Service struct {
	Calls []Call
	Body  []byte
	Err   error
}

// Forward records the call.
func (s *Service) Forward(_ context.Context, name string, call entity.Call) ([]byte, error) {
	s.Calls = append(s.Calls, Call{Name: name, Call: call})
	return s.Body, s.Err
}
