package main

import (
	"encoding/json"
	"net/http/httptest"
	"regexp"
	"testing"
)

func TestUser(t *testing.T) {
	ids := map[string]bool{}
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		newHandler().ServeHTTP(w, httptest.NewRequest("GET", "/user", nil))
		var u struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
		if json.Unmarshal(w.Body.Bytes(), &u) != nil || w.Code != 200 || u.Name != "Gopher" || !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(u.ID) || ids[u.ID] || w.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		ids[u.ID] = true
		t.Logf("GET /user -> %d %s", w.Code, w.Body.String())
	}
}
func TestHello(t *testing.T) {
	w := httptest.NewRecorder()
	newHandler().ServeHTTP(w, httptest.NewRequest("GET", "/hello", nil))
	if w.Code != 200 || w.Body.String() != "Hello, world!\n" {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("GET /hello -> %d %q", w.Code, w.Body.String())
}
