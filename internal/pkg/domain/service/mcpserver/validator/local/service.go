// Package local validates the registrations in process.
package local

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/mcpserver/validator"
)

type service struct{}

// New provides the in-process validator.
// @Provide(index=0)
func New() validator.Service { return &service{} }

func (s *service) Validate(_ context.Context, all []*entity.McpServer) map[string]entity.Status {
	ordered := slices.Clone(all)
	slices.SortFunc(ordered, func(a, b *entity.McpServer) int {
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return strings.Compare(a.Key(), b.Key())
	})

	plugins := map[string]*entity.McpServer{}
	queries := map[string]string{}
	out := make(map[string]entity.Status, len(ordered))
	for _, bs := range ordered {
		reason, msg := judge(bs, plugins, queries)
		if reason == entity.ReasonRegistered {
			plugins[bs.Plugin] = bs
			for _, q := range bs.Queries {
				queries[q.Name] = bs.Key()
			}
		}
		out[bs.Key()] = entity.Status{
			Ready:              reason == entity.ReasonRegistered,
			Reason:             reason,
			Message:            msg,
			ObservedGeneration: bs.Generation,
		}
	}
	return out
}

func judge(bs *entity.McpServer, plugins map[string]*entity.McpServer, queries map[string]string) (entity.Reason, string) {
	if u, err := url.Parse(bs.URL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return entity.ReasonInvalidURL, fmt.Sprintf("url %q is not an http(s) URL with a host", bs.URL)
	}
	if msg := catalogProblem(bs); msg != "" {
		return entity.ReasonInvalidCatalog, msg
	}
	if bs.Type == entity.TypeREST {
		for _, q := range bs.Queries {
			if msg := routeProblem(q); msg != "" {
				return entity.ReasonInvalidRoute, fmt.Sprintf("query %q: %s", q.Name, msg)
			}
		}
	}
	// Only type rest registrations share a plugin: their catalogs add up, a type mcp one is proxied whole.
	if owner, ok := plugins[bs.Plugin]; ok && (bs.Type != entity.TypeREST || owner.Type != entity.TypeREST) {
		return entity.ReasonDuplicatePlugin, fmt.Sprintf("plugin %q is already registered by %s", bs.Plugin, owner.Key())
	}
	for _, q := range bs.Queries {
		if owner, ok := queries[q.Name]; ok {
			return entity.ReasonDuplicateQuery, fmt.Sprintf("query %q is already registered by %s", q.Name, owner)
		}
	}
	if bs.Type == entity.TypeMCP {
		return entity.ReasonRegistered, fmt.Sprintf("proxying plugin %q to %s", bs.Plugin, bs.URL)
	}
	return entity.ReasonRegistered, fmt.Sprintf("serving %d queries of plugin %q", len(bs.Queries), bs.Plugin)
}

func catalogProblem(bs *entity.McpServer) string {
	if bs.Plugin == "" {
		return "plugin is empty"
	}
	switch bs.Type {
	case entity.TypeMCP:
		if len(bs.Queries) > 0 {
			return "type mcp takes no queries: the service lists its own tools"
		}
		return ""
	case entity.TypeREST:
	default:
		return fmt.Sprintf("type %q is neither mcp nor rest", bs.Type)
	}
	if bs.Domain == "" {
		return "domain is empty"
	}
	if bs.Description == "" {
		return "description is empty: it is how a client learns what the domain has"
	}
	if len(bs.Queries) == 0 {
		return "no queries"
	}
	seen := map[string]bool{}
	for _, q := range bs.Queries {
		if q.Name == "" {
			return "a query has no name"
		}
		if seen[q.Name] {
			return fmt.Sprintf("query %q appears twice", q.Name)
		}
		seen[q.Name] = true
		params := map[string]bool{}
		for _, p := range q.Params {
			if p.Name == "" || params[p.Name] {
				return fmt.Sprintf("query %q has an empty or repeated param name", q.Name)
			}
			params[p.Name] = true
		}
	}
	return ""
}

// placeholder is a {param} in a query path.
var placeholder = regexp.MustCompile(`\{([^{}/]*)\}`)

// methods are the HTTP methods a query may use.
var methods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

// locations are where a param may go.
var locations = []entity.Location{entity.LocationPath, entity.LocationQuery, entity.LocationBody, entity.LocationHeader}

// routeProblem tells why q's method, path and params do not make a valid
// call; empty when they do.
func routeProblem(q entity.Query) string {
	method, path := q.HTTPMethod(), q.HTTPPath()
	if !slices.Contains(methods, method) {
		return fmt.Sprintf("method %q is not one of %v", method, methods)
	}
	if !strings.HasPrefix(path, "/") {
		return fmt.Sprintf("path %q does not start with /", path)
	}
	if strings.ContainsAny(placeholder.ReplaceAllString(path, ""), "{}") {
		return fmt.Sprintf("path %q has an unbalanced brace", path)
	}
	inPath := map[string]bool{}
	for _, m := range placeholder.FindAllStringSubmatch(path, -1) {
		if m[1] == "" {
			return fmt.Sprintf("path %q has an empty {}", path)
		}
		inPath[m[1]] = true
	}
	params := map[string]entity.Param{}
	for _, p := range q.Params {
		params[p.Name] = p
	}
	for name := range inPath {
		if p, ok := params[name]; !ok || p.Location() != entity.LocationPath {
			return fmt.Sprintf("path takes {%s} but no param %q has in: path", name, name)
		}
	}
	keys := map[entity.Location]map[string]bool{}
	for _, p := range q.Params {
		where := p.Location()
		if !slices.Contains(locations, where) {
			return fmt.Sprintf("param %q: in %q is not one of %v", p.Name, where, locations)
		}
		if where == entity.LocationPath && !inPath[p.Name] {
			return fmt.Sprintf("param %q has in: path but the path has no {%s}", p.Name, p.Name)
		}
		if where == entity.LocationPath && !p.Required {
			return fmt.Sprintf("param %q has in: path and must be required", p.Name)
		}
		if where == entity.LocationBody && (method == "GET" || method == "DELETE") {
			return fmt.Sprintf("param %q goes in the body, which %s does not send", p.Name, method)
		}
		if keys[where] == nil {
			keys[where] = map[string]bool{}
		}
		if keys[where][p.Key()] {
			return fmt.Sprintf("two params go in %s as %q", where, p.Key())
		}
		keys[where][p.Key()] = true
	}
	return ""
}
