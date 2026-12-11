package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	for _, c := range []struct {
		path   string
		status int
		body   string
	}{{"/work?n=10", 200, "55\n"}, {"/work?n=10&mode=slow", 200, "55\n"}, {"/work?n=bad", 400, ""}, {"/work?n=41", 400, ""}, {"/work?n=-1", 400, ""}, {"/debug/pprof/", 200, ""}} {
		t.Run(c.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			New().ServeHTTP(w, httptest.NewRequest("GET", c.path, nil))
			if w.Code != c.status {
				t.Fatalf("got %d want %d", w.Code, c.status)
			}
			if c.body != "" && w.Body.String() != c.body {
				t.Fatalf("body=%q", w.Body.String())
			}
		})
	}
}
