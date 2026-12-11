package app

import (
	"github.com/golang-jwt/jwt/v5"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRefreshRejectsMissingEmail(t *testing.T) {
	secret := []byte("test-secret-at-least-32-bytes-long")
	h, e := New(secret, 15*time.Minute)
	if e != nil {
		t.Fatal(e)
	}
	c := jwt.MapClaims{"sub": "2", "role": "user", "kind": "refresh", "jti": "test-id", "iat": time.Now().Unix(), "exp": time.Now().Add(time.Hour).Unix(), "iss": "pz10-auth", "aud": "pz10-clients"}
	token, e := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(secret)
	if e != nil {
		t.Fatal(e)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/refresh", strings.NewReader(`{"refresh":"`+token+`"}`)))
	if w.Code != 401 {
		t.Fatal(w.Code, w.Body.String())
	}
}
