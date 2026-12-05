// Package gateway is one MCP endpoint in front of many services. App gw-controller
// validates the McpServer registrations and writes their status; app
// gw-mcp serves the two MCP tools (list_queries and run_query) per plugin and
// forwards each query to the service that owns it.
//
// Regenerate gen/ and cmd/ with:
//
//	go generate ./...
package gateway

//go:generate go run github.com/xgodev/boost/builder/cmd/builder --boost.builder.output=gen
