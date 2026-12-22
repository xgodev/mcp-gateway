// Package lister serves the list_queries tool.
package lister

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/query/lister"
	"github.com/xgodev/mcp-gateway/internal/pkg/server/mcp"
)

// Handler serves list_queries.
type Handler struct {
	lister lister.Service
}

// New provides the handler.
// @Provide(index=0)
func New(l lister.Service) *Handler { return &Handler{lister: l} }

// Input picks what to list.
type Input struct {
	Domain string `json:"domain" jsonschema:"domain whose queries to list, one of those in the description of this tool"`
}

// Output is the queries of the domain.
type Output struct {
	Queries []Query `json:"queries,omitempty" jsonschema:"queries of the domain; run one with run_query"`
}

// Query is one business question.
type Query struct {
	Name     string  `json:"name"`
	Question string  `json:"question,omitempty"`
	Params   []Param `json:"params,omitempty"`
}

// Param is one input of a query.
type Param struct {
	Name     string `json:"name"`
	Type     string `json:"type,omitempty"`
	Required bool   `json:"required,omitempty"`
}

// ListQueries lists the queries of one domain: what each answers and its params, to run with run_query.
// @MCP(name=list_queries, app=gw-mcp)
func (h *Handler) ListQueries(ctx context.Context, req *sdk.CallToolRequest, in Input) (*sdk.CallToolResult, Output, error) {
	plugin, err := mcp.Plugin(req)
	if err != nil {
		return nil, Output{}, err
	}
	queries, err := h.lister.List(ctx, plugin, in.Domain)
	if err != nil {
		return nil, Output{}, err
	}
	var out Output
	for _, q := range queries {
		oq := Query{Name: q.Name, Question: q.Question}
		for _, p := range q.Params {
			oq.Params = append(oq.Params, Param{Name: p.Name, Type: p.Type, Required: p.Required})
		}
		out.Queries = append(out.Queries, oq)
	}
	return nil, out, nil
}
