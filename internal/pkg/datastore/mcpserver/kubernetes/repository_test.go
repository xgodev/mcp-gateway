package kubernetes

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xgodev/boost/model/errors"
	"go.uber.org/fx/fxtest"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	dynamicfake "k8s.io/client-go/dynamic/fake"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

const itemA = `{"apiVersion":"gateway.xgodev.io/v1alpha1","kind":"McpServer",
 "metadata":{"namespace":"bus","name":"a","generation":2,"creationTimestamp":"2026-11-01T10:00:00Z"},
 "spec":{"plugin":"stock","url":"http://srv-stock","queries":[{"name":"stock_level","question":"how much?","params":[{"name":"sku","type":"string","required":true}]}]},
 "status":{"conditions":[{"type":"Ready","status":"True","reason":"Registered","message":"ok","observedGeneration":2,"lastTransitionTime":"2026-11-01T10:00:01Z"}]}}`

const itemB = `{"apiVersion":"gateway.xgodev.io/v1alpha1","kind":"McpServer",
 "metadata":{"namespace":"bus","name":"b","generation":1,"creationTimestamp":"2026-11-02T10:00:00Z"},
 "spec":{"plugin":"price","url":"http://srv-price","queries":[{"name":"price_of"}]}}`

func obj(t *testing.T, raw string) *unstructured.Unstructured {
	t.Helper()
	u := &unstructured.Unstructured{}
	require.NoError(t, json.Unmarshal([]byte(raw), &u.Object))
	return u
}

func start(t *testing.T) (*dynamicfake.FakeDynamicClient, *repository) {
	t.Helper()
	client := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{gvr: "McpServerList"}, obj(t, itemA))
	lc := fxtest.NewLifecycle(t)
	repo := New(lc, client).(*repository)
	lc.RequireStart()
	t.Cleanup(lc.RequireStop)
	return client, repo
}

func TestListMapsTheCache(t *testing.T) {
	_, repo := start(t)
	all, err := repo.List(context.Background())
	require.NoError(t, err)
	require.Len(t, all, 1)
	all[0].CreatedAt = all[0].CreatedAt.UTC()
	assert.Equal(t, &entity.McpServer{
		Namespace: "bus", Name: "a", Generation: 2,
		CreatedAt: time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC),
		Plugin:    "stock", URL: "http://srv-stock", Type: entity.TypeREST,
		Queries: []entity.Query{{Name: "stock_level", Question: "how much?",
			Params: []entity.Param{{Name: "sku", Type: "string", Required: true}}}},
		Status: entity.Status{Ready: true, Reason: entity.ReasonRegistered, Message: "ok", ObservedGeneration: 2},
	}, all[0])
}

func TestWatchSignalsChanges(t *testing.T) {
	client, repo := start(t)
	_, err := client.Resource(gvr).Namespace("bus").Create(context.Background(), obj(t, itemB), metav1.CreateOptions{})
	require.NoError(t, err)
	select {
	case <-repo.Changes():
	case <-time.After(5 * time.Second):
		t.Fatal("no change signal")
	}
	assert.Eventually(t, func() bool {
		all, _ := repo.List(context.Background())
		return len(all) == 2
	}, 5*time.Second, 10*time.Millisecond)
}

func TestUpdateStatusPatchesTheReadyCondition(t *testing.T) {
	client, repo := start(t)
	all, err := repo.List(context.Background())
	require.NoError(t, err)
	bs := all[0]
	bs.Status = entity.Status{Ready: false, Reason: entity.ReasonDuplicateQuery, Message: "taken", ObservedGeneration: 2}
	require.NoError(t, repo.UpdateStatus(context.Background(), bs))

	got, err := client.Resource(gvr).Namespace("bus").Get(context.Background(), "a", metav1.GetOptions{})
	require.NoError(t, err)
	conds, _, _ := unstructured.NestedSlice(got.Object, "status", "conditions")
	require.Len(t, conds, 1)
	c := conds[0].(map[string]any)
	assert.Equal(t, "Ready", c["type"])
	assert.Equal(t, "False", c["status"])
	assert.Equal(t, "DuplicateQuery", c["reason"])
	assert.Equal(t, "taken", c["message"])
	assert.EqualValues(t, 2, c["observedGeneration"])
	assert.NotEqual(t, "2026-11-01T10:00:01Z", c["lastTransitionTime"], "the status changed, so the transition time moves")
	var patched bool
	for _, a := range client.Actions() {
		if a.GetVerb() == "patch" && a.GetSubresource() == "status" {
			patched = true
		}
	}
	assert.True(t, patched, "a patch on the status subresource")
}

func TestUpdateStatusOfAMissingRegistrationIsNotFound(t *testing.T) {
	_, repo := start(t)
	err := repo.UpdateStatus(context.Background(), &entity.McpServer{Namespace: "bus", Name: "gone"})
	assert.True(t, errors.IsNotFound(err), "got %v", err)
}

func TestToEntityReadsTheType(t *testing.T) {
	mcp := `{"apiVersion":"gateway.xgodev.io/v1alpha1","kind":"McpServer",
 "metadata":{"namespace":"ai","name":"c"},
 "spec":{"plugin":"docs","url":"http://srv-docs/mcp","type":"mcp"}}`
	o, err := decode(obj(t, mcp))
	require.NoError(t, err)
	assert.Equal(t, entity.TypeMCP, toEntity(o).Type)

	o, err = decode(obj(t, itemB))
	require.NoError(t, err)
	assert.Equal(t, entity.TypeREST, toEntity(o).Type, "no type is rest, as the CRD default")
}

func TestToEntityReadsTheDescriptionAndTheRoute(t *testing.T) {
	raw := `{"apiVersion":"gateway.xgodev.io/v1alpha1","kind":"McpServer",
 "metadata":{"namespace":"ai","name":"p"},
 "spec":{"plugin":"price","domain":"price","description":"prices of each product","url":"http://price-api","queries":[{"name":"current_price","question":"q",
  "method":"GET","path":"/v1/stores/{store}/price",
  "params":[{"name":"store","type":"string","required":true,"in":"path","as":"storeId"}]}]}}`
	o, err := decode(obj(t, raw))
	require.NoError(t, err)
	assert.Equal(t, "price", toEntity(o).Domain)
	assert.Equal(t, "prices of each product", toEntity(o).Description)
	q := toEntity(o).Queries[0]
	assert.Equal(t, "GET", q.Method)
	assert.Equal(t, "/v1/stores/{store}/price", q.Path)
	assert.Equal(t, entity.LocationPath, q.Params[0].In)
	assert.Equal(t, "storeId", q.Params[0].As)
}
