package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/intamyuto/http-service/internal/domain"
	"github.com/intamyuto/http-service/internal/service"
)

func TestUserLifecycle(t *testing.T) {
	router := newRouter(service.NewUsers())

	tests := []struct{ name, path, body string }{
		{"health", "/healthz", "ok"},
		{"empty users", "/users", "[]\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			response := request(t, router, "GET", tc.path, "", http.StatusOK)
			assert.Equal(t, tc.body, response.Body.String())
		})
	}

	created := request(t, router, "POST", "/users", `{"name":" Alice ","age":30}`, http.StatusOK)
	var user domain.User
	decode(t, created, &user)
	require.Len(t, user.ID, 36)
	assert.Equal(t, byte('7'), user.ID[14])

	path := "/users/" + user.ID
	want := domain.User{ID: user.ID, Name: "Alice", Age: 30}
	decode(t, request(t, router, "GET", path, "", http.StatusOK), &user)
	assert.Equal(t, want, user)

	var users []domain.User
	decode(t, request(t, router, "GET", "/users", "", http.StatusOK), &users)
	assert.Equal(t, []domain.User{want}, users)

	request(t, router, "PUT", path, `{"name":"Bob","age":0}`, http.StatusNoContent)
	decode(t, request(t, router, "GET", path, "", http.StatusOK), &user)
	want.Name, want.Age = "Bob", 0
	assert.Equal(t, want, user)

	request(t, router, "DELETE", path, "", http.StatusNoContent)
	request(t, router, "GET", path, "", http.StatusNotFound)
	request(t, router, "PUT", path, `{"name":"Bob","age":0}`, http.StatusNotFound)
	request(t, router, "DELETE", path, "", http.StatusNotFound)
}

func TestInvalidUser(t *testing.T) {
	router := newRouter(service.NewUsers())
	tests := []struct{ name, body string }{
		{"invalid JSON", `{"name":`},
		{"blank name", `{"name":" ","age":30}`},
		{"missing age", `{"name":"Alice"}`},
		{"negative age", `{"name":"Alice","age":-1}`},
		{"trailing JSON", `{"name":"Alice","age":30}{}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			request(t, router, "POST", "/users", tc.body, http.StatusBadRequest)
			request(t, router, "PUT", "/users/unknown", tc.body, http.StatusBadRequest)
		})
	}
}

func request(t *testing.T, router http.Handler, method, path, body string, wantStatus int) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
	require.Equal(t, wantStatus, response.Code, "%s %s: %s", method, path, response.Body.String())
	return response
}

func decode(t *testing.T, response *httptest.ResponseRecorder, target any) {
	t.Helper()
	require.NoError(t, json.NewDecoder(response.Body).Decode(target))
}
