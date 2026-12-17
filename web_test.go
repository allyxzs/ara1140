package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1140"`) || !strings.Contains(rec.Body.String(), `"porta":11400`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndAnalyze(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Live music rehearsal") {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	body := `{"entries":[{"date":"2026-12-17","activity":"Workshop","minutes":240,"estimatedDb":88}],"hearingAidCare":{"cleaned":true,"batteryChecked":true,"protectionUsed":true,"quietBreaks":true,"dryStorage":true}}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"maxDailyDosePct":100`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ara1140-lang") {
		t.Fatal("page")
	}
}
