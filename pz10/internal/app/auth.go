package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type claimsKey struct{}
type user struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
	Hash  []byte `json:"-"`
}
type server struct {
	secret  []byte
	ttl     time.Duration
	users   map[string]user
	mu      sync.Mutex
	revoked map[string]int64
}

func New(secret []byte, ttl time.Duration) (http.Handler, error) {
	if len(secret) < 32 || ttl <= 0 {
		return nil, errors.New("JWT_SECRET >=32 bytes, JWT_TTL >0 required")
	}
	s := &server{secret: secret, ttl: ttl, users: map[string]user{}, revoked: map[string]int64{}}
	for i, role := range []string{"admin", "user"} {
		hash, e := bcrypt.GenerateFromPassword([]byte("secret123"), 10)
		if e != nil {
			return nil, e
		}
		email := role + "@example.com"
		s.users[email] = user{strconv.Itoa(i + 1), email, role, hash}
	}
	m := http.NewServeMux()
	m.HandleFunc("POST /api/v1/login", s.login)
	m.HandleFunc("POST /api/v1/refresh", s.refresh)
	m.Handle("GET /api/v1/me", s.auth(s.roles(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := r.Context().Value(claimsKey{}).(jwt.MapClaims)
		reply(w, 200, map[string]any{"id": c["sub"], "email": c["email"], "role": c["role"]})
	}), "admin", "user")))
	m.Handle("GET /api/v1/admin/stats", s.auth(s.roles(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"users": len(s.users), "version": "1.0"})
	}), "admin")))
	m.Handle("GET /api/v1/users/{id}", s.auth(s.roles(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := r.Context().Value(claimsKey{}).(jwt.MapClaims)
		if c["role"] == "user" && c["sub"] != r.PathValue("id") {
			reply(w, 403, map[string]string{"error": "forbidden"})
			return
		}
		for _, u := range s.users {
			if u.ID == r.PathValue("id") {
				reply(w, 200, u)
				return
			}
		}
		reply(w, 404, map[string]string{"error": "not_found"})
	}), "admin", "user")))
	return m, nil
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		reply(w, 400, map[string]string{"error": "invalid_json"})
		return false
	}
	return true
}
func (s *server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	if in.Email == "" || in.Password == "" {
		reply(w, 400, map[string]string{"error": "invalid_credentials"})
		return
	}
	u, ok := s.users[strings.ToLower(strings.TrimSpace(in.Email))]
	hash := u.Hash
	if !ok {
		hash = s.users["user@example.com"].Hash
	}
	valid := bcrypt.CompareHashAndPassword(hash, []byte(in.Password)) == nil
	if !ok || !valid {
		reply(w, 401, map[string]string{"error": "invalid_credentials"})
		return
	}
	s.pair(w, u)
}
func (s *server) sign(u user, kind string, ttl time.Duration) (string, error) {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": u.ID, "email": u.Email, "role": u.Role, "kind": kind, "iat": now.Unix(), "exp": now.Add(ttl).Unix(), "iss": "pz10-auth", "aud": "pz10-clients", "jti": hex.EncodeToString(b)}).SignedString(s.secret)
}
func (s *server) pair(w http.ResponseWriter, u user) {
	a, e := s.sign(u, "access", s.ttl)
	if e != nil {
		reply(w, 500, map[string]string{"error": "token_error"})
		return
	}
	r, e := s.sign(u, "refresh", 7*24*time.Hour)
	if e != nil {
		reply(w, 500, map[string]string{"error": "token_error"})
		return
	}
	reply(w, 200, map[string]any{"token": a, "access": a, "refresh": r, "expires_in": int(s.ttl.Seconds())})
}
func (s *server) parse(raw, kind string) (jwt.MapClaims, error) {
	t, e := jwt.Parse(raw, func(t *jwt.Token) (any, error) { return s.secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithIssuer("pz10-auth"), jwt.WithAudience("pz10-clients"))
	if e != nil {
		return nil, e
	}
	c, ok := t.Claims.(jwt.MapClaims)
	if !ok || !t.Valid || c["kind"] != kind {
		return nil, errors.New("invalid token")
	}
	sub, _ := c["sub"].(string)
	id, _ := c["jti"].(string)
	email, _ := c["email"].(string)
	role, _ := c["role"].(string)
	if sub == "" || id == "" || email == "" || role == "" {
		return nil, errors.New("missing claims")
	}
	return c, nil
}
func (s *server) refresh(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Refresh string `json:"refresh"`
	}
	if !decode(w, r, &in) {
		return
	}
	c, e := s.parse(in.Refresh, "refresh")
	if e != nil {
		reply(w, 401, map[string]string{"error": "unauthorized"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().Unix()
	for id, exp := range s.revoked {
		if exp <= now {
			delete(s.revoked, id)
		}
	}
	id := c["jti"].(string)
	if _, ok := s.revoked[id]; ok {
		reply(w, 401, map[string]string{"error": "unauthorized"})
		return
	}
	u, ok := s.users[c["email"].(string)]
	if !ok {
		reply(w, 401, map[string]string{"error": "unauthorized"})
		return
	}
	exp, _ := c.GetExpirationTime()
	s.revoked[id] = exp.Unix()
	s.pair(w, u)
}
func (s *server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			reply(w, 401, map[string]string{"error": "unauthorized"})
			return
		}
		c, e := s.parse(parts[1], "access")
		if e != nil {
			reply(w, 401, map[string]string{"error": "unauthorized"})
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, c)))
	})
}
func (s *server) roles(next http.Handler, roles ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := r.Context().Value(claimsKey{}).(jwt.MapClaims)
		for _, role := range roles {
			if c["role"] == role {
				next.ServeHTTP(w, r)
				return
			}
		}
		reply(w, 403, map[string]string{"error": "forbidden"})
	})
}
func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
