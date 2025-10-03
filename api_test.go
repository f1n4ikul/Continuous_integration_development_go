package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Интеграционный тест: проверяет, что /health возвращает 200 и {"status":"OK"}
func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	healthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	expected := `{"status":"OK"}`
	if w.Body.String() != expected+"\n" {
		t.Errorf("Expected body %q, got %q", expected, w.Body.String())
	}
}