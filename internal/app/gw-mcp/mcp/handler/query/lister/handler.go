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
	Domain string `json:"domain,omitempty" jsonschema:"domain whose queries to list; empty lists the domains"`
}

// Output is the domains, or the queries of one domain.
type Output struct {
	Domains []string `json:"domains,omitempty" jsonschema:"domains of this plugin; call again with one of them"`
	Queries []Query  `json:"queries,omitempty" jsonschema:"queries of the domain; run one with run_query"`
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

// ListQueries lists the business domains of this plugin; with a domain, the queries of that domain, with what each answers and its params.
// @MCP(name=list_queries, app=gw-mcp)
func (h *Handler) ListQueries(ctx context.Context, req *sdk.CallToolRequest, in Input) (*sdk.CallToolResult, Output, error) {
	plugin, err := mcp.Plugin(req)
	if err != nil {
		return nil, Output{}, err
	}
	cat, err := h.lister.List(ctx, plugin, in.Domain)
	if err != nil {
		return nil, Output{}, err
	}
	out := Output{Domains: cat.Domains}
	for _, q := range cat.Queries {
		oq := Query{Name: q.Name, Question: q.Question}
		for _, p := range q.Params {
			oq.Params = append(oq.Params, Param{Name: p.Name, Type: p.Type, Required: p.Required})
		}
		out.Queries = append(out.Queries, oq)
	}
	return nil, out, nil
}
