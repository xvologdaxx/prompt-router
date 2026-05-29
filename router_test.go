package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseRulesSortsLongestPrefix(t *testing.T) {
	router, err := ParseRules(strings.NewReader("# sample\n/code=code_handler\n/code/review=review_handler\n/chat=chat_handler\n"))
	if err != nil {
		t.Fatalf("ParseRules: %v", err)
	}
	rule, ok := router.Match("/code/review this")
	if !ok {
		t.Fatal("expected match")
	}
	if rule.Handler != "review_handler" {
		t.Fatalf("handler = %q", rule.Handler)
	}
}

func TestParseRulesRejectsDuplicatePrefix(t *testing.T) {
	_, err := ParseRules(strings.NewReader("/code=one\n/code=two\n"))
	if err == nil {
		t.Fatal("expected duplicate error")
	}
	if !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseRulesRejectsBadLine(t *testing.T) {
	_, err := ParseRules(strings.NewReader("/code\n"))
	if err == nil {
		t.Fatal("expected format error")
	}
}

func TestMatchFallsBackToShorterPrefix(t *testing.T) {
	router, err := NewRouter([]Rule{{Prefix: "/code", Handler: "code"}, {Prefix: "/chat", Handler: "chat"}})
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	rule, ok := router.Match("/chat hello")
	if !ok || rule.Handler != "chat" {
		t.Fatalf("match = %#v, %v", rule, ok)
	}
}

func TestRulesReturnsCopy(t *testing.T) {
	router, err := NewRouter([]Rule{{Prefix: "/code", Handler: "code"}})
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	rules := router.Rules()
	rules[0].Handler = "changed"
	if got := router.Rules()[0].Handler; got != "code" {
		t.Fatalf("handler = %q", got)
	}
}

func TestRouteHandler(t *testing.T) {
	router, err := NewRouter([]Rule{{Prefix: "/code", Handler: "code_handler"}})
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	logger := log.New(io.Discard, "", 0)
	handler := routeHandler(router, logger)
	req := httptest.NewRequest(http.MethodPost, "/route", strings.NewReader(`{"prompt":"/code write fizzbuzz"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body = %s", rec.Code, rec.Body.String())
	}
	var resp routeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Handler != "code_handler" {
		t.Fatalf("handler = %q", resp.Handler)
	}
}
