package cache

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHTTP(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR is not set")
	}
	c := New(addr)
	defer c.Close()
	h := Router(c)
	for _, tc := range []struct {
		path   string
		status int
		body   string
	}{{"/set?key=http-test&value=hello", 200, "OK:"}, {"/get?key=http-test", 200, "hello"}, {"/ttl?key=http-test", 200, "TTL"}, {"/get?key=missing-http-test", 404, "not found"}, {"/get", 400, "key required"}, {"/set?key=x", 400, "required"}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) {
			t.Fatalf("%s %d %s", tc.path, w.Code, w.Body)
		}
	}
}
