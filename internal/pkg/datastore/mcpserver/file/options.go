package file

import "time"

// Options are the knobs of the file repository.
// @Config
type Options struct {
	Dir    string        `default:"/etc/mcp-gateway" desc:"folder with the McpServer files (yaml, yml or json)"`
	Reload time.Duration `default:"5s" desc:"interval between checks for changed files"`
}
