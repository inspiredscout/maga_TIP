package httpapi

import (
	"context"
	"net/http/httptest"
	"os"
	"testing"
	"tip/pz14/internal/notes"
)

func TestEndpoints(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("set DB_DSN")
	}
	db, err := notes.Open(context.Background(), dsn, 4)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := notes.Store{DB: db}
	if err = s.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	h := New(s)
	for _, path := range []string{"/notes?limit=5", "/notes?before=1&limit=5", "/batch?ids=1,2", "/batch?ids=1,2&mode=slow"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	for _, path := range []string{"/batch?ids=bad", "/notes?limit=0", "/notes?before=bad"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 400 {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
}
