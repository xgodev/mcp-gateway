// Package forwarder calls the service that owns a query.
package forwarder

import (
	"context"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// Service forwards a query to its service.
type Service interface {
	// Forward makes call, the HTTP request that answers the query name, and
	// returns the JSON body of a 2xx answer. A nil call.Body sends no body.
	// A 404 is a NotFound, a 400 or 422 a BadRequest, anything else an
	// Internal error; name only goes into the error messages.
	Forward(ctx context.Context, name string, call entity.Call) ([]byte, error)
}
