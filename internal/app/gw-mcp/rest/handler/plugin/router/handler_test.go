package router

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// finds answers from a map of plugin to registration.
type finds map[string]*entity.McpServer

func (f finds) Find(_ context.Context, plugin string) (*entity.McpServer, error) {
	if ms, ok := f[plugin]; ok {
		return ms, nil
	}
	return nil, errors.NotFoundf("plugin %q", plugin)
}

// local stands for gw-mcp's own MCP server: records the path and answers 202.
type local struct{ seen string }

func (l *local) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	l.seen = r.URL.Path
	w.WriteHeader(http.StatusAccepted)
}

func serve(t *testing.T, f finds, req *http.Request) (*httptest.ResponseRecorder, *local) {
	t.Helper()
	l := &local{}
	h := newHandler(l, f)
	e := echo.New()
	e.Any("/:plugin", h.Serve)
	e.Any("/mcp/:plugin", h.Serve)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec, l
}

func TestServeHandsARestPluginToTheLocalServer(t *testing.T) {
	f := finds{"sales": {Plugin: "sales", Type: entity.TypeREST}}
	for _, path := range []string{"/sales", "/mcp/sales"} {
		rec, l := serve(t, f, httptest.NewRequest(http.MethodPost, path, nil))
		require.Equal(t, http.StatusAccepted, rec.Code, path)
		assert.Equal(t, path, l.seen)
	}
}

func TestServeProxiesAnMcpPluginToItsEndpoint(t *testing.T) {
	var gotPath, gotSession, gotBody string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotSession = r.URL.Path, r.Header.Get("Mcp-Session-Id")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Mcp-Session-Id", "s-2")
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {}\n\n")
	}))
	t.Cleanup(upstream.Close)

	f := finds{"docs": {Plugin: "docs", Type: entity.TypeMCP, URL: upstream.URL + "/mcp"}}
	req := httptest.NewRequest(http.MethodPost, "/docs", strings.NewReader(`{"jsonrpc":"2.0"}`))
	req.Header.Set("Mcp-Session-Id", "s-1")
	rec, l := serve(t, f, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "/mcp", gotPath, "the service's endpoint, not /docs")
	assert.Equal(t, "s-1", gotSession)
	assert.Equal(t, `{"jsonrpc":"2.0"}`, gotBody)
	assert.Equal(t, "s-2", rec.Header().Get("Mcp-Session-Id"))
	assert.Equal(t, "data: {}\n\n", rec.Body.String())
	assert.Empty(t, l.seen, "the local server never sees an mcp plugin")
}

func TestServeAnswersNotFoundForAnUnregisteredPlugin(t *testing.T) {
	rec, l := serve(t, finds{}, httptest.NewRequest(http.MethodPost, "/docs", nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Empty(t, l.seen)
}

func TestServeRefusesAnInvalidPlugin(t *testing.T) {
	rec, l := serve(t, finds{}, httptest.NewRequest(http.MethodPost, "/Bad_Name", nil))
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Empty(t, l.seen)
}
