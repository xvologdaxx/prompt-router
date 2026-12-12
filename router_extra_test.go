package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRouteHandlerRejectsEmptyPromptExtra(t *testing.T) {
	router, err := NewRouter([]Rule{{Prefix: "/code", Handler: "code_handler"}})
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	handler := routeHandler(router, log.New(io.Discard, "", 0))
	req := httptest.NewRequest(http.MethodPost, "/route", strings.NewReader(`{"prompt":"   "}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", rec.Code)
	}
}

func TestRouteHandlerRejectsGETExtra(t *testing.T) {
	router, err := NewRouter([]Rule{{Prefix: "/code", Handler: "code_handler"}})
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	handler := routeHandler(router, log.New(io.Discard, "", 0))
	req := httptest.NewRequest(http.MethodGet, "/route", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := rec.Header().Get("Allow"); got != http.MethodPost {
		t.Fatalf("allow = %q", got)
	}
}
