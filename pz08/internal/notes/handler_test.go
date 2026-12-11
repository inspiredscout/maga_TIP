package notes

import (
	"encoding/json"

	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPCRUD(t *testing.T) {
	h := NewHandler(setup(t)).Routes()
	call := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		t.Logf("%s %s => %d %s", method, path, w.Code, w.Body.String())
		return w
	}
	w := call("POST", "/api/v1/notes", `{"title":"First","content":"Body"}`)
	if w.Code != 201 {
		t.Fatal(w.Code)
	}
	var n Note
	if e := json.Unmarshal(w.Body.Bytes(), &n); e != nil {
		t.Fatal(e)
	}
	path := "/api/v1/notes/" + n.ID.Hex()
	for _, tc := range []struct {
		method, path, body string
		code               int
	}{{"GET", path, "", 200}, {"GET", "/api/v1/notes?q=first&limit=1&skip=0", "", 200}, {"PATCH", path, `{"content":""}`, 200}, {"POST", "/api/v1/notes", `{"title":"First"}`, 409}, {"PATCH", path, `{"title":""}`, 400}, {"POST", "/api/v1/notes", `{}`, 400}, {"DELETE", path, "", 204}, {"GET", path, "", 404}, {"DELETE", path, "", 404}, {"GET", "/api/v1/notes/bad", "", 404}, {"GET", "/health", "", 200}} {
		if w = call(tc.method, tc.path, tc.body); w.Code != tc.code {
			t.Fatalf("want %d", tc.code)
		}
	}
	if w = call("GET", "/api/v1/notes", ""); w.Body.String() != "[]\n" {
		t.Fatal(w.Body.String())
	}

}
