package app

import (
	"encoding/json"
	"github.com/golang-jwt/jwt/v5"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestJWTFlow(t *testing.T) {
	h, e := New([]byte("test-secret-at-least-32-bytes-long"), 15*time.Minute)
	if e != nil {
		t.Fatal(e)
	}
	call := func(method, path, body, token string, want int) map[string]any {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		var out map[string]any
		json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	call("GET", "/api/v1/me", "", "", 401)
	call("POST", "/api/v1/login", `{"email":"user@example.com","password":"wrong"}`, "", 401)
	u := call("POST", "/api/v1/login", `{"email":"user@example.com","password":"secret123"}`, "", 200)
	access := u["access"].(string)
	refresh := u["refresh"].(string)
	call("GET", "/api/v1/me", "", access, 200)
	call("GET", "/api/v1/admin/stats", "", access, 403)
	call("GET", "/api/v1/users/2", "", access, 200)
	call("GET", "/api/v1/users/1", "", access, 403)
	call("GET", "/api/v1/me", "", refresh, 401)
	call("POST", "/api/v1/refresh", `{"refresh":"`+access+`"}`, "", 401)
	pair := call("POST", "/api/v1/refresh", `{"refresh":"`+refresh+`"}`, "", 200)
	if pair["refresh"] == refresh {
		t.Fatal("refresh not rotated")
	}
	call("POST", "/api/v1/refresh", `{"refresh":"`+refresh+`"}`, "", 401)
	a := call("POST", "/api/v1/login", `{"email":"admin@example.com","password":"secret123"}`, "", 200)
	call("GET", "/api/v1/admin/stats", "", a["access"].(string), 200)
	call("GET", "/api/v1/users/2", "", a["access"].(string), 200)
	for _, claims := range []jwt.MapClaims{{"sub": "2", "role": "user", "exp": time.Now().Add(-time.Hour).Unix(), "kind": "access"}, {"sub": "2", "role": "user", "kind": "access"}} {
		token, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("test-secret-at-least-32-bytes-long"))
		call("GET", "/api/v1/me", "", token, 401)
	}
	call("GET", "/api/v1/me", "", access+"x", 401)
}
