package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestQueryDefaults(t *testing.T) {
	q := Query{Name: "stock_level"}
	assert.Equal(t, "POST", q.HTTPMethod())
	assert.Equal(t, "/queries/stock_level", q.HTTPPath())
	q = Query{Name: "x", Method: "GET", Path: "/v1/x"}
	assert.Equal(t, "GET", q.HTTPMethod())
	assert.Equal(t, "/v1/x", q.HTTPPath())
}

func TestParamDefaults(t *testing.T) {
	assert.Equal(t, LocationBody, Param{Name: "sku"}.Location())
	assert.Equal(t, "sku", Param{Name: "sku"}.Key())
	p := Param{Name: "store", In: LocationPath, As: "storeId"}
	assert.Equal(t, LocationPath, p.Location())
	assert.Equal(t, "storeId", p.Key())
}
