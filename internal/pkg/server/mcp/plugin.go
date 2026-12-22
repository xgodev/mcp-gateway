package mcp

import (
	"regexp"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	mcpserver "github.com/xgodev/boost/factory/contrib/modelcontextprotocol/go-sdk/v1/server"
	"github.com/xgodev/boost/model/errors"
)

// legacyPrefix is the older path of a plugin's MCP, /mcp/<plugin>, still served next to /<plugin>.
const legacyPrefix = "/mcp/"

var pluginName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// ValidPlugin tells whether name can be a plugin of the marketplace.
func ValidPlugin(name string) bool { return len(name) <= 63 && pluginName.MatchString(name) }

// Plugin returns the plugin of req, from the path it was called on.
func Plugin(req *sdk.CallToolRequest) (string, error) {
	var path string
	if req != nil {
		path = mcpserver.RequestPath(req)
	}
	return pluginOf(path)
}

func pluginOf(path string) (string, error) {
	plugin, ok := strings.CutPrefix(path, legacyPrefix)
	if !ok {
		plugin, ok = strings.CutPrefix(path, "/")
	}
	if !ok || !ValidPlugin(plugin) {
		return "", errors.BadRequestf("no plugin in the request; connect to /<plugin>")
	}
	return plugin, nil
}
