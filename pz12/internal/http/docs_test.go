package httpx

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDocs(t *testing.T) {
	h := New()
	for _, tc := range []struct{ path, text string }{{"/docs", "SwaggerUIBundle"}, {"/docs/openapi.yaml", "openapi:"}, {"/docs/swagger-ui-bundle.js", "SwaggerUIBundle"}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), tc.text) {
			t.Fatalf("%s: %d", tc.path, w.Code)
		}
	}
}
