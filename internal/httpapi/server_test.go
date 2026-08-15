package httpapi_test

import (
	"context"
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

func TestEvaluateCanceledContextKeepsExistingProtocol(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	request := httptest.NewRequest(http.MethodPost, "/v1/evaluate", strings.NewReader(`{"rule":"*","resource":"reports"}`)).WithContext(ctx)
	response := httptest.NewRecorder()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	httpapi.New(core.New(), logger).ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnprocessableEntity)
	}
	if got, want := response.Body.String(), "{\"error\":\"context canceled\"}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestBatchEvaluate(t *testing.T) {
	body := `{"requests":[{"rule":"reports*","resource":"reports/daily"},{"rule":"admin*","resource":"administrator"}]}`
	response := serve(t, http.MethodPost, "/v1/evaluate/batch", body)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got, want := response.Body.String(), "{\"results\":[{\"allowed\":true},{\"allowed\":false}]}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestTargetBehavior(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	body := `{"requests":[{"rule":"reports*","resource":"reports/daily"}]}`
	request := httptest.NewRequest(http.MethodPost, "/v1/evaluate/batch", strings.NewReader(body)).WithContext(ctx)
	response := httptest.NewRecorder()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	httpapi.New(core.New(), logger).ServeHTTP(response, request)

	if response.Code != http.StatusRequestTimeout {
		t.Fatalf("status = %d, want %d; body = %q", response.Code, http.StatusRequestTimeout, response.Body.String())
	}
	if got, want := response.Body.String(), "{\"error\":\"request canceled\"}\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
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
