package utils

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
)

func NewID16() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
func LogRequest(r *http.Request) {
	log.Printf("%s %s %s request_id=%s", r.RemoteAddr, r.Method, r.URL.Path, r.Header.Get("X-Request-Id"))
}
func LogInfo(msg string)  { log.Printf("[INFO] %s", msg) }
func LogError(msg string) { log.Printf("[ERROR] %s", msg) }
