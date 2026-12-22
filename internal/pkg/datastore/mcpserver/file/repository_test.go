package file

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
	validatorlocal "github.com/xgodev/mcp-gateway/internal/pkg/domain/service/mcpserver/validator/local"
)

const sales = `apiVersion: gateway.xgodev.io/v1alpha1
kind: McpServer
metadata:
  name: srv-sales
spec:
  plugin: sales
  domain: sales
  description: what sales has
  url: http://sales:8080
  queries:
    - name: current_price
      params:
        - {name: product, type: string, required: true}
---
apiVersion: v1
kind: ConfigMap
metadata:
  name: not-a-registration
---
apiVersion: gateway.xgodev.io/v1alpha1
kind: McpServer
metadata:
  name: docs
  namespace: shop
spec:
  plugin: docs
  url: http://docs:8080/mcp
  type: mcp
`

func write(t *testing.T, dir, name, body string, mod time.Time) {
	t.Helper()
	p := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
	require.NoError(t, os.Chtimes(p, mod, mod))
}

func byKey(t *testing.T, r *repository) map[string]*entity.McpServer {
	t.Helper()
	all, err := r.List(context.Background())
	require.NoError(t, err)
	out := map[string]*entity.McpServer{}
	for _, it := range all {
		out[it.Key()] = it
	}
	return out
}

func TestLoadServesValidRegistrationsOfEveryFile(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sales.yaml", sales, time.Now())
	write(t, dir, "notes.txt", "ignored", time.Now())

	r := newRepository(dir, validatorlocal.New())
	require.NoError(t, r.load(context.Background()))

	got := byKey(t, r)
	require.Len(t, got, 2, "the ConfigMap and the .txt file are skipped")
	s := got["default/srv-sales"]
	require.NotNil(t, s, "no namespace is default")
	assert.True(t, s.Serving())
	assert.Equal(t, entity.TypeREST, s.Type, "no type is rest")
	assert.Equal(t, "current_price", s.Queries[0].Name)
	assert.True(t, got["shop/docs"].Serving())
	assert.Equal(t, entity.TypeMCP, got["shop/docs"].Type)
}

func TestOlderFileKeepsTheDuplicatePlugin(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	reg := func(name string) string {
		return "kind: McpServer\nmetadata: {name: " + name + "}\nspec: {plugin: docs, url: 'http://x', type: mcp}\n"
	}
	write(t, dir, "b.yaml", reg("old"), now.Add(-time.Hour))
	write(t, dir, "a.yaml", reg("new"), now)

	r := newRepository(dir, validatorlocal.New())
	require.NoError(t, r.load(context.Background()))

	got := byKey(t, r)
	assert.True(t, got["default/old"].Serving())
	assert.False(t, got["default/new"].Serving())
	assert.Equal(t, entity.ReasonDuplicatePlugin, got["default/new"].Status.Reason)
}

func TestReloadPicksUpChangesAndKeepsTheLastGoodCatalog(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "sales.yaml", sales, time.Now().Add(-time.Minute))
	r := newRepository(dir, validatorlocal.New())
	require.NoError(t, r.load(context.Background()))
	<-r.Changes()

	require.NoError(t, r.reload(context.Background()))
	select {
	case <-r.Changes():
		t.Fatal("nothing changed, no signal expected")
	default:
	}

	write(t, dir, "orders.yml", "kind: McpServer\nmetadata: {name: orders}\nspec: {plugin: orders, url: 'http://o', type: mcp}\n", time.Now())
	require.NoError(t, r.reload(context.Background()))
	<-r.Changes()
	assert.Len(t, byKey(t, r), 3)

	write(t, dir, "broken.yaml", "kind: McpServer\nspec: [", time.Now())
	require.Error(t, r.reload(context.Background()))
	assert.Len(t, byKey(t, r), 3, "a malformed file keeps the previous catalog")
}

func TestLoadFails(t *testing.T) {
	t.Run("malformed file", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, "broken.yaml", "kind: McpServer\nspec: [", time.Now())
		assert.True(t, errors.IsNotValid(newRepository(dir, validatorlocal.New()).load(context.Background())))
	})
	t.Run("missing folder", func(t *testing.T) {
		assert.Error(t, newRepository(filepath.Join(t.TempDir(), "nope"), validatorlocal.New()).load(context.Background()))
	})
	t.Run("same registration in two files", func(t *testing.T) {
		dir := t.TempDir()
		reg := "kind: McpServer\nmetadata: {name: x}\nspec: {plugin: x, url: 'http://x', type: mcp}\n"
		write(t, dir, "a.yaml", reg, time.Now())
		write(t, dir, "b.yaml", reg, time.Now())
		assert.True(t, errors.IsNotValid(newRepository(dir, validatorlocal.New()).load(context.Background())))
	})
	t.Run("no name", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, "a.yaml", "kind: McpServer\nspec: {plugin: x, url: 'http://x', type: mcp}\n", time.Now())
		assert.True(t, errors.IsNotValid(newRepository(dir, validatorlocal.New()).load(context.Background())))
	})
}

func TestUpdateStatusOfAMissingRegistrationIsNotFound(t *testing.T) {
	r := newRepository(t.TempDir(), validatorlocal.New())
	err := r.UpdateStatus(context.Background(), &entity.McpServer{Namespace: "a", Name: "b"})
	assert.True(t, errors.IsNotFound(err))
}
