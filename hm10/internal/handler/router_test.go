package handler_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/order-service/internal/handler"
	"example.com/order-service/internal/repository/memory"
	"example.com/order-service/internal/service"
	"github.com/stretchr/testify/require"
)

func TestOrderAPI(t *testing.T) {
	router := handler.NewRouter(service.NewOrderService(memory.NewOrderRepository()), slog.New(slog.NewTextHandler(io.Discard, nil)))
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
		code   string
	}{
		{"health", "GET", "/health", "", 200, ""},
		{"empty list", "GET", "/api/v1/orders", "", 200, ""},
		{"invalid JSON", "POST", "/api/v1/orders", "{", 400, "INVALID_JSON"},
		{"invalid order", "POST", "/api/v1/orders", `{"items":[]}`, 400, "INVALID_ORDER"},
		{"create", "POST", "/api/v1/orders", `{"items":[{"name":"Keyboard","quantity":2,"price":500}]}`, 201, ""},
		{"list", "GET", "/api/v1/orders", "", 200, ""},
		{"get", "GET", "/api/v1/orders/1", "", 200, ""},
		{"missing", "GET", "/api/v1/orders/99", "", 404, "ORDER_NOT_FOUND"},
		{"invalid ID", "GET", "/api/v1/orders/abc", "", 400, "INVALID_ID"},
		{"invalid status", "PATCH", "/api/v1/orders/1/status", `{"status":"other"}`, 400, "INVALID_STATUS"},
		{"invalid transition", "PATCH", "/api/v1/orders/1/status", `{"status":"completed"}`, 409, "INVALID_STATUS_TRANSITION"},
		{"processing", "PATCH", "/api/v1/orders/1/status", `{"status":"processing"}`, 200, ""},
		{"complete", "PATCH", "/api/v1/orders/1/status", `{"status":"completed"}`, 200, ""},
		{"terminal", "PATCH", "/api/v1/orders/1/status", `{"status":"cancelled"}`, 409, "INVALID_STATUS_TRANSITION"},
		{"history", "GET", "/api/v1/orders/1/history", "", 200, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			require.Equal(t, tt.status, res.Code, res.Body.String())
			require.NotEmpty(t, res.Header().Get("X-Request-ID"))
			require.Equal(t, "application/json", res.Header().Get("Content-Type"))
			if tt.code != "" {
				var failure map[string]string
				require.NoError(t, json.Unmarshal(res.Body.Bytes(), &failure))
				require.Equal(t, tt.code, failure["code"])
				require.NotEmpty(t, failure["error"])
			}
			switch tt.name {
			case "create":
				require.Contains(t, res.Body.String(), `"total_price":1000`)
			case "empty list":
				require.JSONEq(t, "[]", res.Body.String())
			case "history":
				var history []struct {
					Status string `json:"status"`
				}
				require.NoError(t, json.Unmarshal(res.Body.Bytes(), &history))
				require.Len(t, history, 3)
				require.Equal(t, "new", history[0].Status)
				require.Equal(t, "processing", history[1].Status)
				require.Equal(t, "completed", history[2].Status)
			}
		})
	}
}

func TestSwagger(t *testing.T) {
	router := handler.NewRouter(service.NewOrderService(memory.NewOrderRepository()), slog.New(slog.NewTextHandler(io.Discard, nil)))
	for _, path := range []string{"/swagger/index.html", "/swagger/openapi.json", "/swagger/assets/swagger-ui.css", "/swagger/assets/swagger-ui-bundle.js"} {
		t.Run(path, func(t *testing.T) {
			res := httptest.NewRecorder()
			router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
			require.Equal(t, http.StatusOK, res.Code)
			require.NotEmpty(t, res.Body.Bytes())
		})
	}
}

func TestRecovery(t *testing.T) {
	// A nil service deliberately causes a panic on the order endpoint.
	router := handler.NewRouter(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil))
	require.Equal(t, http.StatusInternalServerError, res.Code)
	require.JSONEq(t, `{"error":"internal server error","code":"INTERNAL_ERROR"}`, res.Body.String())
	res = httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/health", nil))
	require.Equal(t, http.StatusOK, res.Code)
}
