package api

import (
	"bytes"
	"log"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInvalidTask(t *testing.T) {
	h := NewRouter()
	for _, v := range []struct {
		body string
		code int
	}{{`{`, 400}, {`{}`, 400}, {`{"title":"   "}`, 400}, {`{"title":"ab"}`, 422}, {`{"title":"` + strings.Repeat("я", 141) + `"}`, 422}, {`{"title":"valid"} {}`, 400}, {`{"title":"valid","extra":1}`, 400}} {
		w := request(h, "POST", "/tasks", v.body)
		if w.Code != v.code || !strings.Contains(w.Body.String(), `"error":`) {
			t.Fatalf("%s: %d %s", v.body, w.Code, w.Body.String())
		}
		t.Logf("POST /tasks %s -> %d %s", v.body, w.Code, w.Body.String())
	}
	r := httptest.NewRequest("POST", "/tasks", strings.NewReader(`{"title":"valid"}`))
	r.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 400 {
		t.Fatalf("content type: %d", w.Code)
	}
}
func TestLogging(t *testing.T) {
	var b bytes.Buffer
	old := log.Writer()
	log.SetOutput(&b)
	defer log.SetOutput(old)
	request(NewRouter(), "GET", "/tasks/999", "")
	if !strings.Contains(b.String(), "GET /tasks/999 404") || !strings.Contains(b.String(), "duration=") {
		t.Fatal(b.String())
	}
	t.Log(b.String())
}
