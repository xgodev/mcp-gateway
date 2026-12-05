// Package runner serves the run_query tool.
package runner

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/query/runner"
	"github.com/xgodev/mcp-gateway/internal/pkg/server/mcp"
)

// Handler serves run_query.
type Handler struct {
	runner runner.Service
}

// New provides the handler.
// @Provide(index=0)
func New(r runner.Service) *Handler { return &Handler{runner: r} }

// Input names the query and its params.
type Input struct {
	Name   string         `json:"name" jsonschema:"query name, as list_queries gives it"`
	Params map[string]any `json:"params,omitempty" jsonschema:"query params, as list_queries describes them"`
}

// RunQuery runs one query of this plugin and returns the service's JSON answer.
// @MCP(name=run_query, app=gw-mcp)
func (h *Handler) RunQuery(ctx context.Context, req *sdk.CallToolRequest, in Input) (*sdk.CallToolResult, any, error) {
	plugin, err := mcp.Plugin(req)
	if err != nil {
		return nil, nil, err
	}
	body, err := h.runner.Run(ctx, plugin, in.Name, in.Params)
	if err != nil {
		return nil, nil, err
	}
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: string(body)}}}, nil, nil
}
