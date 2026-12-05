// Package reconciler keeps the status of every McpServer current.
package reconciler

import "context"

// Service reconciles the status of the registrations.
type Service interface {
	// Run reconciles now, then after every change of the registrations and
	// every resync, until ctx ends; it returns nil when ctx ends.
	Run(ctx context.Context) error
}
