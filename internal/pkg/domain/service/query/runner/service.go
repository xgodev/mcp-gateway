// Package runner answers a query of a plugin.
package runner

import "context"

// Service runs one query.
type Service interface {
	// Run checks name and params against the plugin's catalog and returns
	// the JSON answer of the service that owns the query. A query the plugin
	// does not serve is a NotFound; a missing or unknown param is a BadRequest.
	Run(ctx context.Context, plugin, name string, params map[string]any) ([]byte, error)
}
