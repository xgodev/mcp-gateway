package local

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

var t0 = time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)

func bs(name, plugin, url string, age int, nomes ...string) *entity.McpServer {
	b := &entity.McpServer{Namespace: "bus", Name: name, Generation: 3, CreatedAt: t0.Add(time.Duration(age) * time.Minute), Plugin: plugin, URL: url, Type: entity.TypeREST,
		Domain: "stock", Description: "what each store has"}
	for _, n := range nomes {
		b.Queries = append(b.Queries, entity.Query{Name: n})
	}
	return b
}

// mcp is a registration of type mcp; queries, if any, are an error.
func mcp(name, plugin, url string, age int, nomes ...string) *entity.McpServer {
	b := bs(name, plugin, url, age, nomes...)
	b.Type = entity.TypeMCP
	return b
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		all  []*entity.McpServer
		want map[string]entity.Reason
	}{
		{
			name: "valid registration is ready",
			all:  []*entity.McpServer{bs("a", "sales", "http://srv-a.bus.svc", 0, "stock")},
			want: map[string]entity.Reason{"bus/a": entity.ReasonRegistered},
		},
		{
			name: "url without scheme or host is invalid",
			all: []*entity.McpServer{
				bs("a", "p-a", "srv-a.bus.svc", 0, "x"),
				bs("b", "p-b", "ftp://srv-b", 1, "y"),
				bs("c", "p-c", "http://", 2, "z"),
			},
			want: map[string]entity.Reason{"bus/a": entity.ReasonInvalidURL, "bus/b": entity.ReasonInvalidURL, "bus/c": entity.ReasonInvalidURL},
		},
		{
			name: "empty catalog or name repeated inside one registration is invalid",
			all: []*entity.McpServer{
				bs("a", "p-a", "http://a", 0),
				bs("b", "p-b", "http://b", 1, "x", "x"),
				bs("c", "", "http://c", 2, "y"),
			},
			want: map[string]entity.Reason{"bus/a": entity.ReasonInvalidCatalog, "bus/b": entity.ReasonInvalidCatalog, "bus/c": entity.ReasonInvalidCatalog},
		},
		{
			name: "type rest says its domain and what it has",
			all: func() []*entity.McpServer {
				a, b := bs("a", "p", "http://a", 0, "x"), bs("b", "p", "http://b", 1, "y")
				a.Domain, b.Description = "", ""
				return []*entity.McpServer{a, b}
			}(),
			want: map[string]entity.Reason{"bus/a": entity.ReasonInvalidCatalog, "bus/b": entity.ReasonInvalidCatalog},
		},
		{
			name: "type mcp needs no queries and refuses them",
			all: []*entity.McpServer{
				mcp("a", "docs", "http://srv-docs/mcp", 0),
				mcp("b", "wiki", "http://srv-wiki/mcp", 1, "x"),
			},
			want: map[string]entity.Reason{"bus/a": entity.ReasonRegistered, "bus/b": entity.ReasonInvalidCatalog},
		},
		{
			name: "unknown type is invalid",
			all: func() []*entity.McpServer {
				b := bs("a", "p-a", "http://a", 0, "x")
				b.Type = "grpc"
				return []*entity.McpServer{b}
			}(),
			want: map[string]entity.Reason{"bus/a": entity.ReasonInvalidCatalog},
		},
		{
			name: "plugin of a type rest registration is taken for a later type mcp",
			all: []*entity.McpServer{
				mcp("new", "sales", "http://new/mcp", 5),
				bs("old", "sales", "http://old", 0, "stock"),
			},
			want: map[string]entity.Reason{"bus/old": entity.ReasonRegistered, "bus/new": entity.ReasonDuplicatePlugin},
		},
		{
			name: "query repeated in a later registration loses",
			all: []*entity.McpServer{
				bs("new", "p-new", "http://new", 5, "stock"),
				bs("old", "p-old", "http://old", 0, "stock"),
			},
			want: map[string]entity.Reason{"bus/old": entity.ReasonRegistered, "bus/new": entity.ReasonDuplicateQuery},
		},
		{
			name: "type rest registrations share a plugin",
			all: []*entity.McpServer{
				bs("old", "p", "http://old", 0, "a"),
				bs("new", "p", "http://new", 5, "b"),
			},
			want: map[string]entity.Reason{"bus/old": entity.ReasonRegistered, "bus/new": entity.ReasonRegistered},
		},
		{
			name: "query repeated in a registration of the same plugin loses",
			all: []*entity.McpServer{
				bs("old", "p", "http://old", 0, "a"),
				bs("new", "p", "http://new", 5, "a"),
			},
			want: map[string]entity.Reason{"bus/old": entity.ReasonRegistered, "bus/new": entity.ReasonDuplicateQuery},
		},
		{
			name: "plugin of a type mcp registration is taken for any later one",
			all: []*entity.McpServer{
				mcp("old", "p", "http://old/mcp", 0),
				bs("rest", "p", "http://rest", 5, "b"),
				mcp("new", "p", "http://new/mcp", 6),
			},
			want: map[string]entity.Reason{"bus/old": entity.ReasonRegistered, "bus/rest": entity.ReasonDuplicatePlugin, "bus/new": entity.ReasonDuplicatePlugin},
		},
		{
			name: "an invalid older registration does not block a valid later one",
			all: []*entity.McpServer{
				bs("old", "p", "bad", 0, "a"),
				bs("new", "p", "http://new", 5, "a"),
			},
			want: map[string]entity.Reason{"bus/old": entity.ReasonInvalidURL, "bus/new": entity.ReasonRegistered},
		},
		{
			name: "same age falls back to key order",
			all: []*entity.McpServer{
				bs("b", "p-b", "http://b", 0, "a"),
				bs("a", "p-a", "http://a", 0, "a"),
			},
			want: map[string]entity.Reason{"bus/a": entity.ReasonRegistered, "bus/b": entity.ReasonDuplicateQuery},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := New().Validate(context.Background(), tt.all)
			assert.Len(t, got, len(tt.want))
			for key, reason := range tt.want {
				st := got[key]
				assert.Equal(t, reason, st.Reason, key)
				assert.Equal(t, reason == entity.ReasonRegistered, st.Ready, key)
				assert.Equal(t, int64(3), st.ObservedGeneration, key)
				assert.NotEmpty(t, st.Message, key)
			}
		})
	}
}

// withRoute is a type rest registration whose only query has method, path and params.
func withRoute(method, path string, params ...entity.Param) *entity.McpServer {
	b := bs("a", "price", "http://price-api", 0, "current_price")
	b.Queries[0].Method = method
	b.Queries[0].Path = path
	b.Queries[0].Params = params
	return b
}

func pathParam(name string) entity.Param {
	return entity.Param{Name: name, Type: "string", Required: true, In: entity.LocationPath}
}

func TestValidateRoute(t *testing.T) {
	invalid := []struct {
		name string
		bs   *entity.McpServer
	}{
		{"unknown method", withRoute("FETCH", "")},
		{"path without leading slash", withRoute("GET", "v1/x")},
		{"unclosed brace", withRoute("GET", "/v1/{item", pathParam("item"))},
		{"stray closing brace", withRoute("GET", "/v1/item}")},
		{"empty placeholder", withRoute("GET", "/v1/{}")},
		{"placeholder without param", withRoute("GET", "/v1/{item}")},
		{"placeholder of a query param", withRoute("GET", "/v1/{item}", entity.Param{Name: "item", Required: true, In: entity.LocationQuery})},
		{"path param not in the path", withRoute("GET", "/v1/x", pathParam("item"))},
		{"path param not required", withRoute("GET", "/v1/{item}", entity.Param{Name: "item", In: entity.LocationPath})},
		{"body param with GET", withRoute("GET", "/v1/x", entity.Param{Name: "qty"})},
		{"body param with DELETE", withRoute("DELETE", "/v1/x", entity.Param{Name: "qty", In: entity.LocationBody})},
		{"repeated as in the same place", withRoute("GET", "/v1/x",
			entity.Param{Name: "a", In: entity.LocationQuery, As: "ref"},
			entity.Param{Name: "b", In: entity.LocationQuery, As: "ref"})},
		{"as repeating another param's name", withRoute("POST", "/v1/x",
			entity.Param{Name: "a", As: "b"},
			entity.Param{Name: "b"})},
		{"unknown location", withRoute("GET", "/v1/x", entity.Param{Name: "a", In: "cookie"})},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			st := New().Validate(context.Background(), []*entity.McpServer{tc.bs})["bus/a"]
			assert.Equal(t, entity.ReasonInvalidRoute, st.Reason)
			assert.False(t, st.Ready)
			assert.Contains(t, st.Message, `query "current_price"`)
		})
	}

	valid := []*entity.McpServer{
		withRoute("", ""),
		withRoute("GET", "/v1/stores/{store}/items/{item}/price",
			pathParam("item"),
			entity.Param{Name: "store", Type: "string", Required: true, In: entity.LocationPath, As: "storeId"},
			entity.Param{Name: "date", Type: "date", In: entity.LocationQuery, As: "refDate"},
			entity.Param{Name: "channel", In: entity.LocationHeader, As: "X-Channel"}),
		withRoute("PATCH", "/v1/{item}", pathParam("item"), entity.Param{Name: "qty", As: "item"}),
	}
	for i, b := range valid {
		st := New().Validate(context.Background(), []*entity.McpServer{b})["bus/a"]
		assert.Equal(t, entity.ReasonRegistered, st.Reason, "valid case %d: %s", i, st.Message)
	}
}
