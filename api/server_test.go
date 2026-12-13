package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPIPing(t *testing.T) {
	mux := NewMux(nil)
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if body["success"] != true || body["message"] != "pong" {
		t.Fatalf("unexpected /ping body: %#v", body)
	}
}

func TestAPIInfo(t *testing.T) {
	mux := NewMux(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/info", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body struct {
		BotName       string `json:"bot_name"`
		TotalModules  int    `json:"total_modules"`
		TotalCommands int    `json:"total_commands"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if body.TotalModules == 0 || body.TotalCommands == 0 {
		t.Fatalf("expected non-zero modules/commands, got %+v", body)
	}
}

func TestAPIGroupSettingsValidation(t *testing.T) {
	mux := NewMux(nil)

	cases := []struct {
		method string
		url    string
		body   string
		want   int
	}{
		{http.MethodGet, "/api/group-settings", "", http.StatusBadRequest},
		{http.MethodGet, "/api/group-settings?chat_id=abc", "", http.StatusBadRequest},
		{http.MethodPut, "/api/group-settings?chat_id=-100123", "", http.StatusMethodNotAllowed},
		{http.MethodPost, "/api/group-settings?chat_id=-100123", `{"key":"unknown_key","value":true}`, http.StatusBadRequest},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.url, strings.NewReader(tc.body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s: expected %d, got %d", tc.method, tc.url, tc.want, rec.Code)
		}
	}
}

func TestAPIIsAdminValidation(t *testing.T) {
	mux := NewMux(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/is-admin", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func BenchmarkAPIPing(b *testing.B) {
	mux := NewMux(nil)
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
	}
}

func BenchmarkAPIInfo(b *testing.B) {
	mux := NewMux(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/info", nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
	}
}
