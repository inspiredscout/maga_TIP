package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	var v struct {
		Status string
		Time   string
	}
	if json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Status != "ok" || w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if _, err := time.Parse(time.RFC3339, v.Time); err != nil {
		t.Fatal(err)
	}
	t.Logf("GET /health -> %d %s", w.Code, w.Body.String())
}
