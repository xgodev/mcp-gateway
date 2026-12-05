package resty

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-resty/resty/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xgodev/boost/model/errors"

	"github.com/xgodev/mcp-gateway/internal/pkg/domain/model/entity"
)

func TestForwardPostsParamsAndReturnsTheBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/queries/stock_level", r.URL.Path)
		var got map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&got))
		assert.Equal(t, map[string]any{"sku": "123"}, got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"quantity":3}`)
	}))
	defer srv.Close()
	body, err := New(resty.New()).Forward(context.Background(), "stock_level",
		entity.Call{Method: "POST", URL: srv.URL + "/queries/stock_level", Body: map[string]any{"sku": "123"}})
	require.NoError(t, err)
	assert.JSONEq(t, `{"quantity":3}`, string(body))
}

func TestForwardSendsAnEmptyObjectWithoutParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		assert.JSONEq(t, `{}`, string(raw))
		_, _ = io.WriteString(w, `[]`)
	}))
	defer srv.Close()
	_, err := New(resty.New()).Forward(context.Background(), "ruptures",
		entity.Call{Method: "POST", URL: srv.URL + "/queries/ruptures", Body: map[string]any{}})
	require.NoError(t, err)
}

func TestForwardMapsErrors(t *testing.T) {
	cases := []struct {
		status int
		is     func(error) bool
	}{
		{http.StatusNotFound, errors.IsNotFound},
		{http.StatusBadRequest, errors.IsBadRequest},
		{http.StatusUnprocessableEntity, errors.IsBadRequest},
		{http.StatusInternalServerError, errors.IsInternal},
	}
	for _, tc := range cases {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, `{"message":"why"}`)
			}))
			defer srv.Close()
			_, err := New(resty.New()).Forward(context.Background(), "q", entity.Call{Method: "POST", URL: srv.URL + "/queries/q", Body: map[string]any{}})
			assert.True(t, tc.is(err), "got %v", err)
			assert.Contains(t, err.Error(), "why")
		})
	}
}

func TestForwardGetSendsNoBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/v1/x", r.URL.Path)
		assert.Equal(t, "2026-12-03", r.URL.Query().Get("refDate"))
		assert.Equal(t, "45", r.Header.Get("X-Store"))
		assert.Empty(t, r.Header.Get("Content-Type"))
		raw, _ := io.ReadAll(r.Body)
		assert.Empty(t, raw)
		_, _ = io.WriteString(w, `{"price":9.9}`)
	}))
	defer srv.Close()
	body, err := New(resty.New()).Forward(context.Background(), "current_price",
		entity.Call{Method: "GET", URL: srv.URL + "/v1/x?refDate=2026-12-03", Header: map[string]string{"X-Store": "45"}})
	require.NoError(t, err)
	assert.JSONEq(t, `{"price":9.9}`, string(body))
}

func TestForwardUsesTheMethod(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		raw, _ := io.ReadAll(r.Body)
		assert.JSONEq(t, `{"qty":2}`, string(raw))
		_, _ = io.WriteString(w, `{}`)
	}))
	defer srv.Close()
	_, err := New(resty.New()).Forward(context.Background(), "set_qty",
		entity.Call{Method: "PUT", URL: srv.URL + "/v1/qty", Body: map[string]any{"qty": 2}})
	require.NoError(t, err)
}

func TestForwardFailsWhenUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	_, err := New(resty.New()).Forward(context.Background(), "q", entity.Call{Method: "GET", URL: srv.URL + "/v1/x"})
	assert.True(t, errors.IsInternal(err), "got %v", err)
}
