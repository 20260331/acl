package httpapi_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/acl/internal/core"
	"example.com/acl/internal/httpapi"
)

func TestHealth(t *testing.T) {
	response := serve(t, http.MethodGet, "/healthz", "")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Body.String(), "{\"status\":\"ok\"}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestEvaluateJSONContract(t *testing.T) {
	response := serve(t, http.MethodPost, "/v1/evaluate", `{"rule":"admin*","resource":"administrator/reports"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Body.String(), "{\"allowed\":false}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
	if got, want := response.Header().Get("Content-Type"), "application/json"; got != want {
		t.Fatalf("Content-Type = %q, want %q", got, want)
	}
}

func TestEvaluateRejectsInvalidJSON(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "unknown field", body: `{"rule":"*","resource":"reports","extra":true}`},
		{name: "multiple values", body: `{"rule":"*","resource":"reports"} {}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := serve(t, http.MethodPost, "/v1/evaluate", tt.body)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
			if got, want := response.Body.String(), "{\"error\":\"invalid request\"}\n"; got != want {
				t.Fatalf("body = %q, want %q", got, want)
			}
		})
	}
}

func TestTargetBehavior(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := httpapi.New(core.New(), logger)

	first := httptest.NewRecorder()
	handler.ServeHTTP(first, httptest.NewRequest(
		http.MethodPost,
		"/v1/evaluate",
		strings.NewReader(`{"rule":"admin*","resource":"admin/users"}`),
	))
	if got, want := first.Body.String(), "{\"allowed\":true}\n"; got != want {
		t.Fatalf("first body = %q, want %q", got, want)
	}

	second := httptest.NewRecorder()
	handler.ServeHTTP(second, httptest.NewRequest(
		http.MethodPost,
		"/v1/evaluate",
		strings.NewReader(`{"resource":"admin/users"}`),
	))
	if second.Code != http.StatusBadRequest {
		t.Fatalf("second status = %d, want %d; body = %q", second.Code, http.StatusBadRequest, second.Body.String())
	}
	if got, want := second.Body.String(), "{\"error\":\"invalid request\"}\n"; got != want {
		t.Fatalf("second body = %q, want %q", got, want)
	}
}

func TestEvaluateRejectsMissingFields(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "missing rule", body: `{"resource":"admin/users"}`},
		{name: "missing resource", body: `{"rule":"admin*"}`},
		{name: "empty rule", body: `{"rule":"","resource":"admin/users"}`},
		{name: "empty resource", body: `{"rule":"admin*","resource":""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := serve(t, http.MethodPost, "/v1/evaluate", tt.body)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusBadRequest, response.Body.String())
			}
			if got, want := response.Body.String(), "{\"error\":\"invalid request\"}\n"; got != want {
				t.Fatalf("body = %q, want %q", got, want)
			}
		})
	}
}

func serve(t *testing.T, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	response := httptest.NewRecorder()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	httpapi.New(core.New(), logger).ServeHTTP(response, request)
	return response
}
