package notes

import (
	"context"
	dbpkg "example.com/pz8/internal/db"
	"fmt"
	"os"
	"testing"
	"time"
)

func setup(t *testing.T) *Repo {
	t.Helper()
	uri := os.Getenv("MONGO_URI")
	if uri == "" {
		t.Skip("MONGO_URI is not set")
	}
	ctx := context.Background()
	d, e := dbpkg.ConnectMongo(ctx, uri, fmt.Sprint("pz08_test_", time.Now().UnixNano()))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { d.Database.Drop(ctx); d.Client.Disconnect(ctx) })
	r, e := NewRepo(d.Database)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestCRUD(t *testing.T) {
	r := setup(t)
	ctx := context.Background()
	n, e := r.Create(ctx, "First note", "Original")
	if e != nil {
		t.Fatal(e)
	}
	_, e = r.Create(ctx, "Second note", "Other")
	if e != nil {
		t.Fatal(e)
	}
	items, e := r.List(ctx, "FIRST", 1, 0)
	if e != nil || len(items) != 1 || items[0].ID != n.ID {
		t.Fatalf("%+v %v", items, e)
	}
	content := ""
	got, e := r.Update(ctx, n.ID.Hex(), nil, &content)
	if e != nil || got.Title != n.Title || got.Content != "" {
		t.Fatalf("%+v %v", got, e)
	}
	if e = r.Delete(ctx, n.ID.Hex()); e != nil {
		t.Fatal(e)
	}
	if _, e = r.ByID(ctx, n.ID.Hex()); e == nil {
		t.Fatal("deleted document remains")
	}
	if e = r.Delete(ctx, "bad"); e == nil {
		t.Fatal("invalid id accepted")
	}
}
func TestCreateGet(t *testing.T) {
	r := setup(t)
	ctx := context.Background()
	n, e := r.Create(ctx, "Первая", "Текст")
	if e != nil {
		t.Fatal(e)
	}
	got, e := r.ByID(ctx, n.ID.Hex())
	if e != nil || got.Title != n.Title || got.Content != n.Content || got.CreatedAt.IsZero() {
		t.Fatalf("%+v %v", got, e)
	}
	if _, e = r.Create(ctx, "Первая", "duplicate"); e == nil {
		t.Fatal("unique index missing")
	}
}
