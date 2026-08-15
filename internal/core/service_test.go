package core_test

import (
	"context"
	"testing"

	"example.com/acl/internal/core"
)

func TestServiceRun(t *testing.T) {
	tests := []struct {
		name     string
		rule     string
		resource string
		allowed  bool
	}{
		{name: "exact match", rule: "reports/daily", resource: "reports/daily", allowed: true},
		{name: "exact mismatch", rule: "reports/daily", resource: "reports/monthly"},
		{name: "global wildcard", rule: "*", resource: "reports/daily", allowed: true},
		{name: "segment wildcard matches root", rule: "admin*", resource: "admin", allowed: true},
		{name: "segment wildcard matches child", rule: "admin*", resource: "admin/users", allowed: true},
		{name: "segment wildcard rejects longer segment", rule: "admin*", resource: "administrator/reports"},
		{name: "segment wildcard rejects punctuation suffix", rule: "admin*", resource: "admin-public"},
		{name: "directory wildcard matches child", rule: "admin/*", resource: "admin/users", allowed: true},
		{name: "directory wildcard does not match root", rule: "admin/*", resource: "admin"},
	}

	service := core.New()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := service.Run(context.Background(), core.Request{Rule: tt.rule, Resource: tt.resource})
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}
			if res.Allowed != tt.allowed {
				t.Fatalf("Run() allowed = %v, want %v", res.Allowed, tt.allowed)
			}
		})
	}
}

func TestServiceRunCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	res, err := core.New().Run(ctx, core.Request{Rule: "*", Resource: "admin/users"})
	if err != context.Canceled {
		t.Fatalf("Run() error = %v, want %v", err, context.Canceled)
	}
	if res != (core.Response{}) {
		t.Fatalf("Run() response = %#v, want zero value", res)
	}
}

func TestDecisionCacheReturnsStableResult(t *testing.T) {
	service := core.New()
	request := core.Request{Rule: "reports*", Resource: "reports/daily"}

	first, err := service.Run(context.Background(), request)
	if err != nil {
		t.Fatalf("first Run() error = %v", err)
	}
	second, err := service.Run(context.Background(), request)
	if err != nil {
		t.Fatalf("second Run() error = %v", err)
	}
	if first != second || !second.Allowed {
		t.Fatalf("responses = (%#v, %#v), want identical allowed decisions", first, second)
	}
}
