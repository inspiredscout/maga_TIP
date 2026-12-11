package app

import (
	"bytes"
	"log"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestID(t *testing.T) {
	for _, id := range []string{"", "demo-123"} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/ping", nil)
		r.Header.Set("X-Request-Id", id)
		NewHandler().ServeHTTP(w, r)
		got := w.Header().Get("X-Request-Id")
		if got == "" || (id != "" && got != id) || (id == "" && len(got) != 16) {
			t.Fatalf("request id %q", got)
		}
		t.Logf("GET /ping X-Request-Id=%q -> %q", id, got)
	}
}
func TestFail(t *testing.T) {
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, httptest.NewRequest("GET", "/fail", nil))
	if w.Code != 400 || !strings.Contains(w.Body.String(), `"error":"bad_request_example"`) {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	t.Logf("GET /fail -> %d %s", w.Code, w.Body.String())
}
func TestRequestLog(t *testing.T) {
	var b bytes.Buffer
	old := log.Writer()
	log.SetOutput(&b)
	defer log.SetOutput(old)
	r := httptest.NewRequest("GET", "/ping", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	NewHandler().ServeHTTP(httptest.NewRecorder(), r)
	for _, v := range []string{"GET", "/ping", "127.0.0.1:1234"} {
		if !strings.Contains(b.String(), v) {
			t.Fatalf("missing %s: %s", v, b.String())
		}
	}
	t.Log(b.String())
}
