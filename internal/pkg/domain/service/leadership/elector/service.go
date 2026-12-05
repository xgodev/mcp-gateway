// Package elector makes one replica of a controller the active one.
package elector

import "context"

// Service runs work only while this replica holds the leadership.
type Service interface {
	// Lead blocks until this replica is the leader, then runs run with a
	// context that ends when the leadership is lost or ctx ends. It returns
	// run's error, nil when ctx ends or run returns nil while leading, and
	// an Internal error when the leadership is lost
	// while ctx is alive, so the replica restarts and campaigns again.
	Lead(ctx context.Context, run func(context.Context) error) error
}
