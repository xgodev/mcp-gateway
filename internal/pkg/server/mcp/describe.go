package mcp

import (
	"context"
	"slices"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	mcpserver "github.com/xgodev/boost/factory/contrib/modelcontextprotocol/go-sdk/v1/server"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/query/lister"
)

// ListQueriesTool is the tool whose description carries the domains.
const ListQueriesTool = "list_queries"

// Describe tells whoever connects to /<plugin> every domain it has: in the
// server's instructions and in the description of list_queries, since clients
// differ in which of the two they show the model.
func Describe(l lister.Service) sdk.Middleware {
	return func(next sdk.MethodHandler) sdk.MethodHandler {
		return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
			res, err := next(ctx, method, req)
			if err != nil {
				return res, err
			}
			switch r := res.(type) {
			case *sdk.InitializeResult:
				r.Instructions, err = instructions(ctx, l, req)
			case *sdk.DiscoverResult:
				r.Instructions, err = instructions(ctx, l, req)
			case *sdk.ListToolsResult:
				err = describeTools(ctx, l, req, r)
			}
			if err != nil {
				return nil, err
			}
			return res, nil
		}
	}
}

func instructions(ctx context.Context, l lister.Service, req sdk.Request) (string, error) {
	text, err := domains(ctx, l, req)
	if err != nil {
		return "", err
	}
	return "Answers business questions. Pick the domain of the question, call list_queries with it, then run_query.\n" + text, nil
}

// describeTools adds the domains to list_queries, on a copy: the server hands
// the same *Tool to every request.
func describeTools(ctx context.Context, l lister.Service, req sdk.Request, res *sdk.ListToolsResult) error {
	i := slices.IndexFunc(res.Tools, func(t *sdk.Tool) bool { return t.Name == ListQueriesTool })
	if i < 0 {
		return nil
	}
	text, err := domains(ctx, l, req)
	if err != nil {
		return err
	}
	tool := *res.Tools[i]
	tool.Description += "\n" + text
	res.Tools = slices.Clone(res.Tools)
	res.Tools[i] = &tool
	return nil
}

func domains(ctx context.Context, l lister.Service, req sdk.Request) (string, error) {
	plugin, err := pluginOf(mcpserver.RequestPath(req))
	if err != nil {
		return "", err
	}
	all, err := l.Domains(ctx, plugin)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("Domains:")
	for _, d := range all {
		b.WriteString("\n- " + d.Name + ": " + d.Description)
	}
	return b.String(), nil
}
