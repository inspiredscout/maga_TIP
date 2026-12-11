package httpx

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestCRUD(t *testing.T) {
	h := New()
	call := func(method, path, body string, want int) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	if strings.TrimSpace(call("GET", "/api/v1/notes", "", 200)) != "[]" {
		t.Fatal("empty list")
	}
	out := call("POST", "/api/v1/notes", `{"title":"Title","content":"Body"}`, 201)
	var n map[string]any
	json.Unmarshal([]byte(out), &n)
	if n["id"] != float64(1) || n["createdAt"] == nil {
		t.Fatal(out)
	}
	call("GET", "/api/v1/notes/1", "", 200)
	out = call("PATCH", "/api/v1/notes/1", `{"content":"changed"}`, 200)
	if !strings.Contains(out, "Title") || !strings.Contains(out, "updatedAt") {
		t.Fatal(out)
	}
	call("DELETE", "/api/v1/notes/1", "", 204)
	call("GET", "/api/v1/notes/1", "", 404)
	call("PATCH", "/api/v1/notes/1", `{"title":"ok"}`, 404)
	call("DELETE", "/api/v1/notes/1", "", 404)
	call("GET", "/api/v1/notes/bad", "", 400)
	for _, b := range []string{`{`, `{"title":" "}`, `{"title":"ok","unknown":1}`, `{"title":"ok"} {}`} {
		call("POST", "/api/v1/notes", b, 400)
	}
	call("POST", "/api/v1/notes", `{"title":"ok"}`, 201)
	call("PATCH", "/api/v1/notes/2", `{}`, 400)
	call("PATCH", "/api/v1/notes/2", `{"title":" "}`, 400)
}
func TestConcurrentRequests(t *testing.T) {
	h := New()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/notes", strings.NewReader(`{"title":"parallel"}`)))
			if w.Code != 201 {
				t.Error(w.Code)
			}
		}()
	}
	wg.Wait()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/notes", nil))
	var list []any
	if json.Unmarshal(w.Body.Bytes(), &list) != nil || len(list) != 20 {
		t.Fatal(w.Body.String())
	}
}
