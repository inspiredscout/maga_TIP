package httpx

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFilteredPagination(t *testing.T) {
	h := New()
	for _, title := range []string{"Alpha", "Beta", "Alphabet"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/notes", strings.NewReader(`{"title":"`+title+`"}`)))
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/notes?q=alpha&page=2&limit=1", nil))
	var list []map[string]any
	json.Unmarshal(w.Body.Bytes(), &list)
	if w.Code != 200 || w.Header().Get("X-Total-Count") != "2" || len(list) != 1 || list[0]["title"] != "Alphabet" {
		t.Fatal(w.Code, w.Header(), w.Body.String())
	}
	for _, q := range []string{"page=0", "limit=0", "page=bad", "limit=101"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/notes?"+q, nil))
		if w.Code != 400 {
			t.Fatalf("%s: %d", q, w.Code)
		}
	}
}
