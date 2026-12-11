package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUpdateDelete(t *testing.T) {
	h := newRouter()
	created := request(h, "POST", "/api/tasks", `{"title":"Выучить chi"}`)
	var a map[string]any
	json.Unmarshal(created.Body.Bytes(), &a)
	w := request(h, "PUT", "/api/tasks/1", `{"title":"Готово","done":true}`)
	var b map[string]any
	json.Unmarshal(w.Body.Bytes(), &b)
	if w.Code != 200 || b["done"] != true || b["title"] != "Готово" || a["created_at"] != b["created_at"] {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("PUT /api/tasks/1 -> %d %s", w.Code, w.Body.String())
	w = request(h, "GET", "/api/tasks/1", "")
	if !strings.Contains(w.Body.String(), `"done":true`) {
		t.Fatal(w.Body.String())
	}
	w = request(h, "DELETE", "/api/tasks/1", "")
	if w.Code != 204 || w.Body.Len() != 0 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("DELETE /api/tasks/1 -> %d empty body", w.Code)
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		body := ""
		if method == "PUT" {
			body = `{"title":"Готово"}`
		}
		w = request(h, method, "/api/tasks/1", body)
		if w.Code != 404 {
			t.Fatalf("%s: %d %s", method, w.Code, w.Body.String())
		}
		t.Logf("%s /api/tasks/1 after delete -> %d %s", method, w.Code, w.Body.String())
	}
}
