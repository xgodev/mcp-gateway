// Package router serves /<plugin> (and the older /mcp/<plugin>): gw-mcp's own MCP server for a type rest plugin,
// a proxy to the service's endpoint for a type mcp plugin.
package router

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/labstack/echo/v4"
	mcpserver "github.com/xgodev/boost/factory/contrib/modelcontextprotocol/go-sdk/v1/server"
	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/mcpserver/finder"
	"github.com/xgodev/mcp-gateway/internal/pkg/domain/service/query/lister"
	"github.com/xgodev/mcp-gateway/internal/pkg/server/mcp"
)

// Handler routes /<plugin> by the type of its registration.
type Handler struct {
	mcp    http.Handler
	finder finder.Service
}

// New provides the handler.
// @Provide(index=0)
func New(srv *mcpserver.Server, f finder.Service, l lister.Service) *Handler {
	srv.Instance().AddReceivingMiddleware(mcp.Describe(l))
	return newHandler(srv.Handler(), f)
}

func newHandler(h http.Handler, f finder.Service) *Handler { return &Handler{mcp: h, finder: f} }

// Serve serves the request as MCP.
// @REST(method=GET, path=/:plugin, app=gw-mcp)
// @REST(method=POST, path=/:plugin, app=gw-mcp)
// @REST(method=DELETE, path=/:plugin, app=gw-mcp)
// @REST(method=GET, path=/mcp/:plugin, app=gw-mcp)
// @REST(method=POST, path=/mcp/:plugin, app=gw-mcp)
// @REST(method=DELETE, path=/mcp/:plugin, app=gw-mcp)
func (h *Handler) Serve(c echo.Context) error {
	plugin := c.Param("plugin")
	if !mcp.ValidPlugin(plugin) {
		return echo.NewHTTPError(http.StatusNotFound, "unknown plugin")
	}
	ms, err := h.finder.Find(c.Request().Context(), plugin)
	if errors.IsNotFound(err) {
		return echo.NewHTTPError(http.StatusNotFound, "unknown plugin")
	}
	if err != nil {
		return err
	}
	if ms.Type != entity.TypeMCP {
		h.mcp.ServeHTTP(c.Response(), c.Request())
		return nil
	}
	target, err := url.Parse(ms.URL)
	if err != nil {
		return err
	}
	proxy(target).ServeHTTP(c.Response(), c.Request())
	return nil
}

// proxy sends the request to the service's own endpoint, keeping headers such as
// Mcp-Session-Id, and flushes at once so SSE streams pass through.
func proxy(target *url.URL) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.URL.Path, pr.Out.URL.RawPath = target.Path, target.RawPath
			pr.Out.Host = target.Host
		},
		FlushInterval: -1,
	}
}
