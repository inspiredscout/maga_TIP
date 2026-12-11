package api

import (
	"strings"
	"testing"
)

func TestPatchDelete(t *testing.T) {
	h := NewRouter()
	request(h, "POST", "/tasks", `{"title":"Учить Go"}`)
	w := request(h, "PATCH", "/tasks/1", `{"done":true}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"done":true`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("PATCH /tasks/1 -> %d %s", w.Code, w.Body.String())
	w = request(h, "DELETE", "/tasks/1", "")
	if w.Code != 204 || w.Body.Len() != 0 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("DELETE /tasks/1 -> %d empty body", w.Code)
	w = request(h, "GET", "/tasks/1", "")
	if w.Code != 404 {
		t.Fatalf("%d", w.Code)
	}
	w = request(h, "OPTIONS", "/tasks", "")
	if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("cors: %d %v", w.Code, w.Header())
	}
}
