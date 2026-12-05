package mcp

import (
	"net/http"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/xgodev/boost/model/errors"
)

// called builds the request a tool gets when the boost MCP handler served path.
func called(path string) *sdk.CallToolRequest {
	h := http.Header{}
	h.Set("X-Boost-Mcp-Request-Path", path)
	return &sdk.CallToolRequest{Extra: &sdk.RequestExtra{Header: h}}
}

func TestPluginComesFromThePath(t *testing.T) {
	plugin, err := Plugin(called("/mcp/sales"))
	assert.NoError(t, err)
	assert.Equal(t, "sales", plugin)
}

func TestPluginOutsideMcpPluginIsBadRequest(t *testing.T) {
	for _, path := range []string{"", "/mcp", "/mcp/", "/mcp/Bad_Name", "/other/sales"} {
		_, err := Plugin(called(path))
		assert.True(t, errors.IsBadRequest(err), "%q: got %v", path, err)
	}
	_, err := Plugin(nil)
	assert.True(t, errors.IsBadRequest(err))
}
