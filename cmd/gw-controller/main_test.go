package main

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xgodev/boost"
	"go.uber.org/fx"

	app "github.com/xgodev/mcp-gateway/gen/builder/gw-controller"
)

func TestMain(m *testing.M) {
	boost.Start()
	os.Exit(m.Run())
}

// TestGraph checks that every dependency of app gw-controller has a provider,
// without building any of them (no cluster needed).
func TestGraph(t *testing.T) {
	require.NoError(t, fx.ValidateApp(append(app.Modules(), fx.NopLogger)...))
}
