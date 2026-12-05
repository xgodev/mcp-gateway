package local

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

// currentPrice is the query of docs/rest-mapping/README.md.
func currentPrice(method string, extra ...entity.Param) entity.Query {
	return entity.Query{Name: "current_price", Method: method, Path: "/v1/stores/{store}/items/{item}/price",
		Params: append([]entity.Param{
			{Name: "item", Required: true, In: entity.LocationPath},
			{Name: "store", Required: true, In: entity.LocationPath, As: "storeId"},
			{Name: "date", In: entity.LocationQuery, As: "refDate"},
			{Name: "channel", In: entity.LocationHeader, As: "X-Channel"},
		}, extra...)}
}

func TestBuildDefaultsToPostQueries(t *testing.T) {
	got := build("http://srv-stock/", entity.Query{Name: "stock_level", Params: []entity.Param{{Name: "sku"}}}, map[string]any{"sku": "123"})
	assert.Equal(t, entity.Call{Method: "POST", URL: "http://srv-stock/queries/stock_level", Header: map[string]string{}, Body: map[string]any{"sku": "123"}}, got)
}

func TestBuildWithoutParamsPostsEmptyBody(t *testing.T) {
	got := build("http://srv-stock", entity.Query{Name: "ruptures"}, nil)
	assert.Equal(t, map[string]any{}, got.Body)
	assert.NotNil(t, got.Body)
}

func TestBuildMapsEachParam(t *testing.T) {
	params := map[string]any{"item": "123", "store": "45", "date": "2026-12-03", "channel": "app"}
	got := build("http://price-api", currentPrice("GET"), params)
	assert.Equal(t, entity.Call{Method: "GET", URL: "http://price-api/v1/stores/45/items/123/price?refDate=2026-12-03",
		Header: map[string]string{"X-Channel": "app"}}, got)
	assert.Nil(t, got.Body)

	params["qty"] = 2
	got = build("http://price-api", currentPrice("POST", entity.Param{Name: "qty", As: "quantity"}), params)
	assert.Equal(t, "POST", got.Method)
	assert.Equal(t, map[string]any{"quantity": 2}, got.Body)
}

func TestBuildEscapesPathValues(t *testing.T) {
	got := build("http://price-api", currentPrice("GET"), map[string]any{"item": "A/B 1?x", "store": "45"})
	assert.Equal(t, "http://price-api/v1/stores/45/items/A%2FB%201%3Fx/price", got.URL)
}

func TestBuildSkipsMissingOptionalParams(t *testing.T) {
	got := build("http://price-api", currentPrice("GET"), map[string]any{"item": "1", "store": "2"})
	assert.Equal(t, "http://price-api/v1/stores/2/items/1/price", got.URL)
	assert.Empty(t, got.Header)
}

func TestBuildStringifiesNonStrings(t *testing.T) {
	q := currentPrice("POST", entity.Param{Name: "flag", In: entity.LocationQuery}, entity.Param{Name: "qty"})
	got := build("http://price-api", q, map[string]any{"item": "1", "store": 45, "flag": true, "channel": 7, "qty": 2})
	assert.Equal(t, "http://price-api/v1/stores/45/items/1/price?flag=true", got.URL)
	assert.Equal(t, map[string]string{"X-Channel": "7"}, got.Header)
	assert.Equal(t, map[string]any{"qty": 2}, got.Body)
}
